//go:build linux

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/alicelik/celikpanel/internal/hostplatform"
	"github.com/alicelik/celikpanel/internal/recoveryobs"
	"github.com/alicelik/celikpanel/internal/transport"
	"golang.org/x/sys/unix"
)

const systemUpdateStateMaxSize = 16 * 1024

const systemUpdateTestPathPrefix = "/tmp/celikpanel-system-update-test-"

var systemUpdateStageRE = regexp.MustCompile(`^\.state-[0-9a-f]{32}-[0-9]+$`)

type systemUpdateUnitState uint8

const (
	systemUpdateUnitAmbiguous systemUpdateUnitState = iota
	systemUpdateUnitActive
	systemUpdateUnitInactive
)

type linuxSystemUpdateBackend struct {
	mu             sync.Mutex
	stateRoot      string
	floorPath      string
	downloadRoot   string
	checkIdle      func() error
	acquireIdle    func() (systemUpdateIdleLease, error)
	launch         func(context.Context, string) error
	unitState      func(context.Context, string) (systemUpdateUnitState, error)
	installedBuild func(context.Context) (string, string, error)
	finalProof     func(context.Context, *systemUpdateState) error
	runInstaller   func(context.Context, *systemUpdateState, string) error
	now            func() time.Time
	writeFault     func(string) error
	observe        func(*systemUpdateState, string, string, string)
	// ownRecovery reads one request's own native recovery record
	// (alpha.151, D14): a failed request is promoted only by evidence of its
	// own. nil, or an unavailable record, keeps the earlier rule.
	ownRecovery func(string) recoveryobs.Status
	// resetFailedUnit clears systemd's failed mark of one finished
	// attempt's own transient unit (alpha.124); nil does nothing.
	resetFailedUnit func(context.Context, string) error
	// clearedAfter is the successful attempt whose resolved units this
	// process already cleared from Status, so a status poll clears once.
	clearedAfter string
	// awaitingRecovery is set by the last Reconcile when a failed attempt
	// already shows its exact target installed and waits only for release
	// recovery's final proof (alpha.125; see RecoveryPromotionPending).
	awaitingRecovery bool
}

type systemUpdateIdleLease interface{ Close() error }

type systemUpdateStateLock struct{ file *os.File }

func acquireSystemUpdateStateLock(ctx context.Context, root string) (*systemUpdateStateLock, error) {
	lock, err := acquireSystemUpdateNamedLock(ctx, root, ".lock")
	if err != nil {
		return nil, err
	}
	if err := recoverSystemUpdateStagingFiles(root); err != nil {
		return nil, errors.Join(err, lock.Close())
	}
	return lock, nil
}

func acquireSystemUpdateNamedLock(ctx context.Context, root, name string) (*systemUpdateStateLock, error) {
	if name != ".lock" && name != ".worker.lock" {
		return nil, errors.New("invalid system update lock name")
	}
	if err := ensureSystemUpdateRoot(root); err != nil {
		return nil, err
	}
	path := filepath.Join(root, name)
	created := false
	fd, err := unix.Open(path, unix.O_RDWR|unix.O_CREAT|unix.O_EXCL|unix.O_CLOEXEC|unix.O_NOFOLLOW, 0o600)
	if err == nil {
		created = true
	} else if errors.Is(err, unix.EEXIST) {
		fd, err = unix.Open(path, unix.O_RDWR|unix.O_CLOEXEC|unix.O_NOFOLLOW, 0)
	}
	if err != nil {
		return nil, err
	}
	file := os.NewFile(uintptr(fd), path)
	if file == nil {
		unix.Close(fd)
		return nil, errors.New("open system update lock handle")
	}
	keep := false
	defer func() {
		if !keep {
			file.Close()
		}
	}()
	var stat unix.Stat_t
	if err := unix.Fstat(fd, &stat); err != nil {
		return nil, err
	}
	if stat.Mode&unix.S_IFMT != unix.S_IFREG || stat.Mode&0o7777 != 0o600 || stat.Nlink != 1 || stat.Size != 0 {
		return nil, errors.New("system update lock has unsafe metadata")
	}
	targetUID, targetGID := systemUpdateExpectedOwner(root)
	normalize := created
	if created {
		if stat.Uid != uint32(os.Geteuid()) || stat.Gid != uint32(os.Getegid()) ||
			(!systemUpdateIsTestPath(root) && os.Geteuid() != 0) {
			return nil, errors.New("new system update lock has an unsafe creator")
		}
	} else if stat.Uid != targetUID || stat.Gid != targetGID || stat.Mode&0o7777 != 0o600 {
		// A root process can crash between O_EXCL creation and Fchown(0, 0).
		// The trusted 0700 parent excludes the service group; normalize only
		// that exact creator-owned, empty, 0600 bootstrap artifact.
		if systemUpdateIsTestPath(root) || stat.Uid != 0 || stat.Gid != uint32(os.Getegid()) || stat.Mode&0o7777 != 0o600 || os.Geteuid() != 0 {
			return nil, errors.New("system update lock has unsafe ownership or permissions")
		}
		normalize = true
	}
	if normalize {
		if stat.Uid != targetUID || stat.Gid != targetGID {
			if err := unix.Fchown(fd, int(targetUID), int(targetGID)); err != nil {
				return nil, err
			}
		}
		if err := unix.Fchmod(fd, 0o600); err != nil {
			return nil, err
		}
		if err := file.Sync(); err != nil {
			return nil, err
		}
		if err := syncSystemUpdateDirectory(root); err != nil {
			return nil, err
		}
	}
	for {
		if err := unix.Flock(fd, unix.LOCK_EX|unix.LOCK_NB); err == nil {
			keep = true
			return &systemUpdateStateLock{file: file}, nil
		} else if !errors.Is(err, unix.EWOULDBLOCK) && !errors.Is(err, unix.EAGAIN) {
			return nil, err
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(10 * time.Millisecond):
		}
	}
}

func (lock *systemUpdateStateLock) Close() error {
	if lock == nil || lock.file == nil {
		return nil
	}
	fd := int(lock.file.Fd())
	unlockErr := unix.Flock(fd, unix.LOCK_UN)
	closeErr := lock.file.Close()
	lock.file = nil
	if unlockErr != nil {
		return unlockErr
	}
	return closeErr
}

func newLinuxSystemUpdateBackend() *linuxSystemUpdateBackend {
	backend := &linuxSystemUpdateBackend{
		stateRoot: systemUpdateStateRoot, floorPath: systemUpdateFloorPath, downloadRoot: systemUpdateDownloadRoot,
		checkIdle:   func() error { return checkServiceMutationIdle("", "") },
		acquireIdle: func() (systemUpdateIdleLease, error) { return acquireSystemUpdateServiceMutationIdleLock() },
		now:         func() time.Time { return time.Now().UTC() },
	}
	backend.launch = backend.launchWorker
	backend.unitState = backend.probeWorkerUnit
	backend.resetFailedUnit = backend.resetFailedWorkerUnit
	backend.installedBuild = inspectInstalledSystemUpdateBuild
	backend.finalProof = proveSystemUpdateRecoveryFinalState
	backend.runInstaller = runSystemUpdateInstaller
	backend.observe = func(state *systemUpdateState, phase, proof, reason string) {
		if backend.stateRoot == systemUpdateStateRoot {
			writeSystemUpdateObservation(state, phase, proof, reason, backend.now())
		}
	}
	backend.ownRecovery = func(requestID string) recoveryobs.Status {
		if backend.stateRoot != systemUpdateStateRoot {
			return recoveryobs.Status{}
		}
		return recoveryobs.Read(requestID)
	}
	return backend
}

// acquireSystemUpdateServiceMutationIdleLock closes the check-then-launch
// race: it owns the same host -> ledger-publication composite lease as every
// service mutation while validating the canonical ledger and package-manager
// state. The caller keeps the returned lock until systemd has accepted the
// transient worker.
func acquireSystemUpdateServiceMutationIdleLock() (*serviceMutationFileLock, error) {
	stateDir := filepath.Clean(serviceMutationStateDirectory())
	lockPath := filepath.Clean(serviceMutationLockFile())
	if !filepath.IsAbs(stateDir) || !filepath.IsAbs(lockPath) {
		return nil, errors.New("service mutation paths are not absolute")
	}
	lock, err := acquireServiceMutationHostAndPublicationLocks(lockPath)
	if err != nil {
		return nil, fmt.Errorf("acquire global service mutation lock: %w", err)
	}
	fail := func(cause error) (*serviceMutationFileLock, error) {
		return nil, errors.Join(cause, lock.Close())
	}
	info, err := os.Lstat(stateDir)
	if err != nil {
		return fail(fmt.Errorf("inspect service mutation state: %w", err))
	}
	if err := secureServiceMutationStateDirectoryStat(stateDir, info); err != nil {
		return fail(err)
	}
	raw, exists, err := readSecureServiceMutationLedger(filepath.Join(stateDir, serviceMutationLedgerFileName), serviceMutationLedgerMaxSize)
	if err != nil {
		return fail(err)
	}
	if !exists {
		return fail(errors.New("service mutation ledger is not initialized"))
	}
	ledger, err := decodeServiceMutationLedger(raw)
	if err != nil {
		return fail(err)
	}
	if ledger.ActiveRequestID != "" {
		return fail(errors.New("a privileged service mutation is active"))
	}
	for requestID, job := range ledger.Jobs {
		if job == nil || job.RequestID != requestID || serviceMutationStatusActive(job.Status) {
			return fail(errors.New("service mutation ledger is not idle"))
		}
	}
	busy, err := packageManagerMutationBusy()
	if err != nil {
		return fail(fmt.Errorf("inspect package manager activity: %w", err))
	}
	if busy {
		// Same sentence as before, now with the typed reason the start
		// response carries to the Panel (upd9 F2).
		return fail(markServiceMutationNotIdle(
			transport.HostMutationReasonPackageManager,
			errors.New("the host package manager is active"),
		))
	}
	return lock, nil
}

func newPlatformSystemUpdateService() (*systemUpdateService, error) {
	platformOS, platformArch := runtimeSystemUpdatePlatform()
	backend := newLinuxSystemUpdateBackend()
	service := newSystemUpdateService(newHTTPSystemUpdateManifestFetcher(), backend, platformOS, platformArch)
	service.hostPolicyCheck = verifySystemUpdateHostPolicy
	return service, nil
}

func verifySystemUpdateHostPolicy() error {
	profile, err := verifiedHostProfileForAnyFamily()
	if err != nil {
		if hostplatform.NoAnswer(err) {
			return fmt.Errorf("%w; check for updates again in a few minutes", err)
		}
		if hostplatform.StillStarting(err) {
			return fmt.Errorf("host is still starting; check for updates again after startup completes: %w", err)
		}
		return fmt.Errorf("host package-manager policy could not be verified; the server owner must resolve the reported host check and check for updates again: %w", err)
	}
	switch profile.PackageManager {
	case hostplatform.PackageManagerAPT, hostplatform.PackageManagerPacman:
		return nil
	case hostplatform.PackageManagerDNF:
		return errors.New("system updates are not enabled for the dnf package-manager family")
	default:
		return errors.New("system updates are not enabled for this package-manager family")
	}
}

func systemUpdateStatePath(root, requestID string) string {
	return filepath.Join(root, requestID+".json")
}

func systemUpdateIsTestPath(path string) bool {
	clean := filepath.Clean(path)
	return strings.HasPrefix(clean, systemUpdateTestPathPrefix)
}

func systemUpdateExpectedOwner(path string) (uint32, uint32) {
	if systemUpdateIsTestPath(path) {
		return uint32(os.Geteuid()), uint32(os.Getegid())
	}
	return 0, 0
}

func recoverSystemUpdateStagingFiles(root string) error {
	entries, err := os.ReadDir(root)
	if err != nil {
		return err
	}
	removed := false
	expectedUID, expectedGID := systemUpdateExpectedOwner(root)
	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasPrefix(name, ".state-") {
			continue
		}
		if !systemUpdateStageRE.MatchString(name) {
			return fmt.Errorf("unexpected system update staging entry %s", name)
		}
		path := filepath.Join(root, name)
		info, err := os.Lstat(path)
		if err != nil {
			return err
		}
		stat, ok := info.Sys().(*syscall.Stat_t)
		if !ok {
			return fmt.Errorf("system update staging entry %s has unsafe metadata", name)
		}
		safeOwner := systemUpdateStagingOwnerAllowed(
			systemUpdateIsTestPath(root),
			uint32(os.Geteuid()), uint32(os.Getegid()),
			expectedUID, expectedGID, stat.Uid, stat.Gid,
		)
		if !info.Mode().IsRegular() || stat.Mode&0o7777 != 0o600 ||
			!safeOwner || stat.Nlink != 1 ||
			stat.Size < 0 || stat.Size > systemUpdateStateMaxSize {
			return fmt.Errorf("system update staging entry %s has unsafe metadata", name)
		}
		if err := os.Remove(path); err != nil {
			return err
		}
		removed = true
	}
	if removed {
		return syncSystemUpdateDirectory(root)
	}
	return nil
}

func systemUpdateStagingOwnerAllowed(testPath bool, effectiveUID, effectiveGID, expectedUID, expectedGID, actualUID, actualGID uint32) bool {
	if actualUID == expectedUID && actualGID == expectedGID {
		return true
	}
	// Production os.CreateTemp runs as root with the service's effective group.
	// A crash before Chown(0, 0) can leave exactly that creator-owned artifact
	// inside the already trusted root:root 0700 state directory.
	return !testPath && effectiveUID == 0 && actualUID == 0 && actualGID == effectiveGID
}

func ensureSystemUpdateRoot(root string) error {
	clean := filepath.Clean(root)
	if !filepath.IsAbs(clean) || (clean != systemUpdateStateRoot && !systemUpdateIsTestPath(clean)) {
		return errors.New("system update state root is outside the trusted boundary")
	}
	parent := filepath.Dir(clean)
	if clean == systemUpdateStateRoot {
		exists, err := validateOrRecoverSystemUpdateReleaseRoot()
		if err != nil {
			return err
		}
		if !exists {
			return errors.New("trusted release state root is unavailable")
		}
	}
	info, err := os.Lstat(clean)
	if os.IsNotExist(err) {
		if clean == systemUpdateStateRoot {
			if err := os.Mkdir(clean, 0o700); err != nil {
				return err
			}
			if err := normalizeCreatedSystemUpdateDirectory(clean); err != nil {
				return err
			}
			if err := syncSystemUpdateDirectory(parent); err != nil {
				return err
			}
			info, err = os.Lstat(clean)
		} else {
			if err := os.MkdirAll(clean, 0o700); err != nil {
				return err
			}
			info, err = os.Lstat(clean)
		}
	}
	if err != nil {
		return err
	}
	if clean == systemUpdateStateRoot {
		info, err = recoverSystemUpdateDirectoryCreatorArtifact(
			clean, info, uint32(os.Geteuid()), uint32(os.Getegid()),
		)
		if err != nil {
			return err
		}
	}
	return validateRootOwnedStateDirectory(clean, info)
}

func normalizeCreatedSystemUpdateDirectory(path string) error {
	return normalizeCreatedSystemUpdateDirectoryForOwner(path, uint32(os.Geteuid()), uint32(os.Getegid()))
}

func normalizeCreatedSystemUpdateDirectoryForOwner(path string, creatorUID, creatorGID uint32) error {
	fd, err := unix.Open(path, unix.O_RDONLY|unix.O_DIRECTORY|unix.O_CLOEXEC|unix.O_NOFOLLOW, 0)
	if err != nil {
		return err
	}
	defer unix.Close(fd)
	var stat unix.Stat_t
	if err := unix.Fstat(fd, &stat); err != nil {
		return err
	}
	if stat.Mode&unix.S_IFMT != unix.S_IFDIR || stat.Uid != creatorUID ||
		(stat.Gid != 0 && stat.Gid != creatorGID) || stat.Mode&0o7777 != 0o700 ||
		creatorUID != 0 || os.Geteuid() != 0 {
		return errors.New("new system update directory has an unsafe creator")
	}
	if stat.Gid != 0 {
		if err := unix.Fchown(fd, 0, 0); err != nil {
			return err
		}
	}
	if err := unix.Fchmod(fd, 0o700); err != nil {
		return err
	}
	if err := unix.Fsync(fd); err != nil {
		return err
	}
	return nil
}

func recoverSystemUpdateDirectoryCreatorArtifact(path string, info os.FileInfo, creatorUID, creatorGID uint32) (os.FileInfo, error) {
	if info == nil {
		return nil, errors.New("system update directory metadata is unavailable")
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return info, nil
	}
	exactMode := info.IsDir() && info.Mode().Perm() == 0o700 &&
		info.Mode()&(os.ModeSetuid|os.ModeSetgid|os.ModeSticky) == 0
	if exactMode && creatorUID == 0 && os.Geteuid() == 0 && stat.Uid == 0 &&
		stat.Gid == creatorGID && stat.Gid != 0 {
		if err := normalizeCreatedSystemUpdateDirectoryForOwner(path, creatorUID, creatorGID); err != nil {
			return nil, err
		}
		return os.Lstat(path)
	}
	return info, nil
}

func validateOrRecoverSystemUpdateReleaseRoot() (bool, error) {
	if err := validateRootOwnedDirectoryChain(filepath.Dir(systemUpdateReleaseRoot)); err != nil {
		return false, err
	}
	info, err := os.Lstat(systemUpdateReleaseRoot)
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	info, err = recoverSystemUpdateDirectoryCreatorArtifact(
		systemUpdateReleaseRoot, info, uint32(os.Geteuid()), uint32(os.Getegid()),
	)
	if err != nil {
		return false, err
	}
	if err := validateRootOwnedDirectoryChain(systemUpdateReleaseRoot); err != nil {
		return false, err
	}
	if err := validateRootOwnedStateDirectory(systemUpdateReleaseRoot, info); err != nil {
		return false, err
	}
	return true, nil
}

func validateRootOwnedDirectoryChain(path string) error {
	clean := filepath.Clean(path)
	if !filepath.IsAbs(clean) {
		return errors.New("trusted directory path is not absolute")
	}
	parts := strings.Split(strings.TrimPrefix(clean, "/"), "/")
	fd, err := unix.Open("/", unix.O_RDONLY|unix.O_DIRECTORY|unix.O_CLOEXEC|unix.O_NOFOLLOW, 0)
	if err != nil {
		return err
	}
	defer func() { _ = unix.Close(fd) }()
	for _, part := range parts {
		if part == "" || part == "." || part == ".." {
			return errors.New("trusted directory path is invalid")
		}
		next, err := unix.Openat(fd, part, unix.O_RDONLY|unix.O_DIRECTORY|unix.O_CLOEXEC|unix.O_NOFOLLOW, 0)
		if err != nil {
			return err
		}
		var stat unix.Stat_t
		if err := unix.Fstat(next, &stat); err != nil || stat.Mode&unix.S_IFMT != unix.S_IFDIR || stat.Uid != 0 || stat.Gid != 0 || stat.Mode&0o022 != 0 {
			unix.Close(next)
			if err != nil {
				return err
			}
			return fmt.Errorf("trusted directory %s has unsafe metadata", part)
		}
		unix.Close(fd)
		fd = next
	}
	return nil
}

func validateRootOwnedStateDirectory(path string, info os.FileInfo) error {
	if info == nil || !info.IsDir() || info.Mode().Perm() != 0o700 ||
		info.Mode()&(os.ModeSetuid|os.ModeSetgid|os.ModeSticky) != 0 {
		return fmt.Errorf("%s must be a real 0700 directory", path)
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	expectedUID, expectedGID := systemUpdateExpectedOwner(path)
	if !ok || stat.Uid != expectedUID || stat.Gid != expectedGID {
		return fmt.Errorf("%s must be root-owned", path)
	}
	return nil
}

func syncSystemUpdateDirectory(path string) error {
	fd, err := unix.Open(path, unix.O_RDONLY|unix.O_DIRECTORY|unix.O_CLOEXEC|unix.O_NOFOLLOW, 0)
	if err != nil {
		return err
	}
	directory := os.NewFile(uintptr(fd), path)
	if directory == nil {
		unix.Close(fd)
		return errors.New("open system update directory")
	}
	defer directory.Close()
	return directory.Sync()
}

func canonicalSystemUpdateState(state *systemUpdateState) ([]byte, error) {
	if err := validateSystemUpdateState(state); err != nil {
		return nil, err
	}
	raw, err := json.Marshal(state)
	if err != nil {
		return nil, err
	}
	return raw, nil
}

func decodeCanonicalSystemUpdateState(raw []byte) (*systemUpdateState, error) {
	var state systemUpdateState
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&state); err != nil {
		return nil, err
	}
	var extra json.RawMessage
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return nil, errors.New("system update state has trailing data")
	}
	canonical, err := canonicalSystemUpdateState(&state)
	if err != nil {
		return nil, err
	}
	if !bytes.Equal(raw, canonical) {
		return nil, errors.New("system update state is not canonical")
	}
	return &state, nil
}

func readSystemUpdateState(root, requestID string) (*systemUpdateState, error) {
	if !systemUpdateRequestRE.MatchString(requestID) {
		return nil, errors.New("invalid system update request identity")
	}
	if err := ensureSystemUpdateRoot(root); err != nil {
		return nil, err
	}
	path := systemUpdateStatePath(root, requestID)
	raw, err := readRootOwnedSystemUpdateFile(path, systemUpdateStateMaxSize, false)
	if os.IsNotExist(err) {
		return nil, errSystemUpdateNotFound
	}
	if err != nil {
		return nil, err
	}
	return decodeCanonicalSystemUpdateState(raw)
}

func writeSystemUpdateState(root string, state *systemUpdateState, fault func(string) error) error {
	if err := ensureSystemUpdateRoot(root); err != nil {
		return err
	}
	raw, err := canonicalSystemUpdateState(state)
	if err != nil {
		return err
	}
	finalPath := systemUpdateStatePath(root, state.RequestID)
	stage, err := os.CreateTemp(root, ".state-"+state.RequestID+"-*")
	if err != nil {
		return err
	}
	stagePath := stage.Name()
	defer func() { stage.Close(); os.Remove(stagePath) }()
	expectedUID, expectedGID := systemUpdateExpectedOwner(root)
	if !systemUpdateIsTestPath(root) {
		if err := stage.Chown(int(expectedUID), int(expectedGID)); err != nil {
			return err
		}
	}
	if err := stage.Chmod(0o600); err != nil {
		return err
	}
	if _, err := stage.Write(raw); err != nil {
		return err
	}
	if err := stage.Sync(); err != nil {
		return err
	}
	if err := stage.Close(); err != nil {
		return err
	}
	if fault != nil {
		if err := fault("before_rename"); err != nil {
			return err
		}
	}
	if info, err := os.Lstat(finalPath); err == nil {
		stat, ok := info.Sys().(*syscall.Stat_t)
		if !ok || !info.Mode().IsRegular() || stat.Mode&0o7777 != 0o600 ||
			stat.Uid != expectedUID || stat.Gid != expectedGID || stat.Nlink != 1 {
			return errors.New("existing system update state has unsafe metadata")
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	if err := os.Rename(stagePath, finalPath); err != nil {
		return err
	}
	if fault != nil {
		if err := fault("after_rename"); err != nil {
			return err
		}
	}
	if err := syncSystemUpdateDirectory(root); err != nil {
		return err
	}
	return nil
}

func (backend *linuxSystemUpdateBackend) ReadFloor() (*systemUpdateFloor, error) {
	if filepath.Clean(backend.floorPath) == systemUpdateFloorPath {
		exists, err := validateOrRecoverSystemUpdateReleaseRoot()
		if err != nil {
			return nil, err
		}
		if !exists {
			return nil, nil
		}
	}
	raw, err := readRootOwnedSystemUpdateFile(backend.floorPath, 1024, false)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	floor, err := parseCanonicalSystemUpdateFloor(raw)
	if err != nil {
		return nil, err
	}
	return &floor, nil
}

func (backend *linuxSystemUpdateBackend) Abandon(ctx context.Context, state *systemUpdateState) (*systemUpdateState, error) {
	backend.mu.Lock()
	defer backend.mu.Unlock()
	stateLock, err := acquireSystemUpdateStateLock(ctx, backend.stateRoot)
	if err != nil {
		return nil, err
	}
	defer stateLock.Close()
	if err := validateSystemUpdateState(state); err != nil {
		return nil, err
	}
	if !systemUpdateStateIsAbandonReceipt(state) {
		return nil, errors.New("system update abandon receipt is invalid")
	}
	existing, err := readSystemUpdateState(backend.stateRoot, state.RequestID)
	if err == nil {
		if !stateIdentityMatches(existing, state) {
			return nil, errors.New("request_id belongs to another system update")
		}
		return existing, nil
	}
	if !errors.Is(err, errSystemUpdateNotFound) {
		return nil, err
	}
	if err := writeSystemUpdateState(backend.stateRoot, state, backend.writeFault); err != nil {
		return nil, err
	}
	return state, nil
}

func stateIdentityMatches(left, right *systemUpdateState) bool {
	return left != nil && right != nil && left.RequestID == right.RequestID && left.TargetVersion == right.TargetVersion &&
		left.TargetCommit == right.TargetCommit && left.TargetSequence == right.TargetSequence && left.TargetOS == right.TargetOS &&
		left.TargetArch == right.TargetArch && left.TargetArchiveSHA256 == right.TargetArchiveSHA256 &&
		left.TargetArchiveSize == right.TargetArchiveSize && left.ExpectedCurrentVersion == right.ExpectedCurrentVersion &&
		left.ExpectedCurrentCommit == right.ExpectedCurrentCommit
}

func (backend *linuxSystemUpdateBackend) QueueAndLaunch(ctx context.Context, state *systemUpdateState) (*systemUpdateState, error) {
	backend.mu.Lock()
	defer backend.mu.Unlock()
	stateLock, err := acquireSystemUpdateStateLock(ctx, backend.stateRoot)
	if err != nil {
		return nil, err
	}
	defer stateLock.Close()
	if err := validateSystemUpdateState(state); err != nil {
		return nil, err
	}
	if err := ensureSystemUpdateRoot(backend.stateRoot); err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(backend.stateRoot)
	if err != nil {
		return nil, err
	}
	var existingForRequest *systemUpdateState
	var active []*systemUpdateState
	for _, entry := range entries {
		name := entry.Name()
		if name == ".lock" || name == ".worker.lock" {
			continue
		}
		if !strings.HasSuffix(name, ".json") {
			return nil, fmt.Errorf("unexpected system update state entry %s", name)
		}
		requestID := strings.TrimSuffix(name, ".json")
		existing, err := readSystemUpdateState(backend.stateRoot, requestID)
		if err != nil {
			return nil, err
		}
		if requestID == state.RequestID {
			if !stateIdentityMatches(existing, state) {
				return nil, errors.New("request_id belongs to another system update")
			}
			existingForRequest = existing
		}
		if existing.active() {
			active = append(active, existing)
		}
	}
	if len(active) > 1 {
		return nil, errors.New("multiple active system update requests are ambiguous")
	}
	if len(active) == 1 {
		reconciled, err := backend.reconcileStateLocked(ctx, active[0])
		if err != nil {
			return nil, err
		}
		if existingForRequest != nil && existingForRequest.RequestID == reconciled.RequestID {
			existingForRequest = reconciled
		}
		if reconciled.active() {
			if reconciled.RequestID == state.RequestID {
				return reconciled, nil
			}
			return reconciled, errors.New("another system update request is active")
		}
	}
	if existingForRequest != nil {
		if systemUpdateStateIsAbandonReceipt(existingForRequest) {
			return existingForRequest, errors.New(systemUpdateAbandonedError)
		}
		return existingForRequest, errors.New("system update request_id was already consumed")
	}
	// The strict idle proof runs immediately before durable queue publication.
	// systemd-run starts only after that publication and while this process-local
	// gate excludes another updater RPC.
	var idleLock systemUpdateIdleLease
	if backend.acquireIdle != nil {
		idleLock, err = backend.acquireIdle()
		if err != nil {
			return nil, fmt.Errorf("global service mutation state is not idle: %w", err)
		}
		defer idleLock.Close()
	} else if backend.checkIdle == nil || backend.checkIdle() != nil {
		return nil, errors.New("global service mutation state is not idle")
	}
	if err := writeSystemUpdateState(backend.stateRoot, state, backend.writeFault); err != nil {
		return nil, err
	}
	if backend.observe != nil {
		backend.observe(state, "accepted", "none", "operation_accepted")
	}
	if backend.launch == nil {
		return nil, backend.failStateLocked(state, errors.New("system-update worker launcher is unavailable"))
	}
	if err := backend.launch(ctx, state.RequestID); err != nil {
		return nil, backend.failStateLocked(state, fmt.Errorf("launch system-update worker: %w", err))
	}
	return state, nil
}

func (backend *linuxSystemUpdateBackend) failStateLocked(state *systemUpdateState, cause error) error {
	failed := *state
	failed.Status = systemUpdateFailed
	failed.Error = sanitizedSystemUpdateError(cause)
	failed.UpdatedAt = backend.now().UTC().Format(time.RFC3339Nano)
	if err := writeSystemUpdateState(backend.stateRoot, &failed, backend.writeFault); err != nil {
		return errors.Join(cause, err)
	}
	if backend.observe != nil {
		backend.observe(&failed, "failed", "none", "update_failed")
	}
	return cause
}

func (backend *linuxSystemUpdateBackend) Status(ctx context.Context, requestID string) (*systemUpdateState, error) {
	backend.mu.Lock()
	defer backend.mu.Unlock()
	stateLock, err := acquireSystemUpdateStateLock(ctx, backend.stateRoot)
	if err != nil {
		return nil, err
	}
	defer stateLock.Close()
	entries, err := os.ReadDir(backend.stateRoot)
	if err != nil {
		return nil, err
	}
	active := 0
	var others []*systemUpdateState
	for _, entry := range entries {
		if entry.Name() == ".lock" || entry.Name() == ".worker.lock" {
			continue
		}
		if !strings.HasSuffix(entry.Name(), ".json") {
			return nil, fmt.Errorf("unexpected system update state entry %s", entry.Name())
		}
		candidate, err := readSystemUpdateState(backend.stateRoot, strings.TrimSuffix(entry.Name(), ".json"))
		if err != nil {
			return nil, err
		}
		if candidate.active() {
			active++
		}
		if candidate.RequestID != requestID {
			others = append(others, candidate)
		}
	}
	if active > 1 {
		return nil, errors.New("multiple active system update requests are ambiguous")
	}
	state, err := readSystemUpdateState(backend.stateRoot, requestID)
	if err != nil {
		return nil, err
	}
	if state.active() || state.Status == systemUpdateFailed {
		state, err = backend.reconcileStateLocked(ctx, state)
	} else if state.Status == systemUpdateSucceeded {
		backend.observePreviouslySucceeded(ctx, state)
	}
	if err == nil {
		backend.clearAfterSuccessLocked(ctx, state, others)
		// An attempt that stopped before changing anything has no later
		// step; reading it clears its own unit's failed mark (alpha.133).
		// resetFailedUnit acts only on a unit systemd reports as failed.
		if systemUpdateStoppedUnchanged(state) && backend.resetFailedUnit != nil {
			if resetErr := backend.resetFailedUnit(ctx, state.RequestID); resetErr != nil {
				log.Printf("self-update: the attempt %s that stopped before changing anything keeps its failed unit mark: %s", state.RequestID, sanitizedSystemUpdateError(resetErr))
			}
		}
	}
	return state, err
}

// clearAfterSuccessLocked clears the resolved attempts' units once this
// attempt is known to have succeeded (alpha.124 lab, 123 -> 124 update): the
// start-time Reconcile runs while the attempt that restarted the Agent is
// still active and returns before clearing, so the earlier failed units
// stayed under systemctl --failed after a successful update. The status the
// update screen reads after the restart is the first point where this
// process sees the success; it clears once per successful attempt and only
// when no other attempt is active (the same rule as Reconcile).
func (backend *linuxSystemUpdateBackend) clearAfterSuccessLocked(ctx context.Context, state *systemUpdateState, others []*systemUpdateState) {
	if state == nil || state.Status != systemUpdateSucceeded || backend.clearedAfter == state.RequestID {
		return
	}
	finished := []*systemUpdateState{state}
	for _, other := range others {
		if other.active() {
			return
		}
		finished = append(finished, other)
	}
	backend.clearedAfter = state.RequestID
	backend.clearFinishedWorkerUnits(ctx, finished)
}

// RecoveryPromotionPending reports whether the last Reconcile left a failed
// attempt whose exact target is installed and whose final proof waits for
// release recovery. alpha.124 Boston (123 -> 124): recovery started the new
// Agent at 16:48:08 and finalized the update forward at 16:48:28; the start-time
// Reconcile ran in between, nothing reconciled again, so the attempt stayed
// "failed" and its unit stayed under systemctl --failed. The Agent re-reads
// such an attempt until recovery's proof promotes it (and clears its unit).
func (backend *linuxSystemUpdateBackend) RecoveryPromotionPending() bool {
	backend.mu.Lock()
	defer backend.mu.Unlock()
	return backend.awaitingRecovery
}

func (backend *linuxSystemUpdateBackend) Reconcile(ctx context.Context) error {
	backend.mu.Lock()
	defer backend.mu.Unlock()
	backend.awaitingRecovery = false
	exists, err := systemUpdateRootExistsForReconcile(backend.stateRoot)
	if err != nil || !exists {
		return err
	}
	stateLock, err := acquireSystemUpdateStateLock(ctx, backend.stateRoot)
	if err != nil {
		return err
	}
	defer stateLock.Close()
	if err := ensureSystemUpdateRoot(backend.stateRoot); err != nil {
		return err
	}
	entries, err := os.ReadDir(backend.stateRoot)
	if err != nil {
		return err
	}
	var active, failed, succeeded []*systemUpdateState
	for _, entry := range entries {
		if entry.Name() == ".lock" || entry.Name() == ".worker.lock" {
			continue
		}
		if !strings.HasSuffix(entry.Name(), ".json") {
			return fmt.Errorf("unexpected system update state entry %s", entry.Name())
		}
		state, err := readSystemUpdateState(backend.stateRoot, strings.TrimSuffix(entry.Name(), ".json"))
		if err != nil {
			return err
		}
		if state.active() {
			active = append(active, state)
		} else if state.Status == systemUpdateFailed {
			failed = append(failed, state)
		} else if state.Status == systemUpdateSucceeded {
			succeeded = append(succeeded, state)
		}
	}
	if len(active) > 1 {
		return errors.New("multiple active system update requests are ambiguous")
	}
	if len(active) == 1 {
		_, err := backend.reconcileStateLocked(ctx, active[0])
		return err
	}
	finished := append([]*systemUpdateState(nil), succeeded...)
	for _, state := range failed {
		reconciled, err := backend.reconcileStateLocked(ctx, state)
		if err != nil {
			return err
		}
		finished = append(finished, reconciled)
	}
	for _, state := range succeeded {
		backend.observePreviouslySucceeded(ctx, state)
	}
	backend.clearFinishedWorkerUnits(ctx, finished)
	return nil
}

// clearFinishedWorkerUnits removes systemd's failed mark from the transient
// units of finished self-update attempts (alpha.124; both real servers
// listed celikpanel-self-update-<id>.service under systemctl --failed after
// an attempt that stopped before changing anything or that failed and was
// later retried successfully).
//
// Only when no attempt is active (Reconcile returns before this otherwise),
// and only the units of attempts that a later successful update resolved
// (the successful attempt itself and every earlier failed one) or that
// stopped before changing anything (systemUpdateStoppedUnchanged, alpha.133).
// Any other failed attempt with no later success is unresolved and keeps its
// unit as it is. The unit names come from this Agent's own attempt records,
// never from a listing, so no other unit is touched. Each attempt's record
// under the state root is kept: it is the evidence, and the journal keeps the
// unit's log.
func (backend *linuxSystemUpdateBackend) clearFinishedWorkerUnits(ctx context.Context, states []*systemUpdateState) {
	if backend.resetFailedUnit == nil {
		return
	}
	for _, requestID := range systemUpdateClearableAttempts(states) {
		if err := backend.resetFailedUnit(ctx, requestID); err != nil {
			log.Printf("self-update: the finished attempt %s keeps its failed unit mark: %s", requestID, sanitizedSystemUpdateError(err))
		}
	}
}

// systemUpdateResolvedAttempts is the request ids whose units may be cleared:
// the latest successful attempt and every attempt created before it (each
// succeeded or failed; none is active when this is asked).
func systemUpdateResolvedAttempts(states []*systemUpdateState) []string {
	var latest time.Time
	found := false
	for _, state := range states {
		if state == nil || state.Status != systemUpdateSucceeded {
			continue
		}
		created, err := time.Parse(time.RFC3339Nano, state.CreatedAt)
		if err != nil {
			continue
		}
		if !found || created.After(latest) {
			latest, found = created, true
		}
	}
	if !found {
		return nil
	}
	var ids []string
	for _, state := range states {
		// An abandon receipt is not an attempt: no worker unit was ever
		// launched for its id, so there is no unit to ask systemd about
		// (alpha.150 fifth fix round, review finding 4).
		if state == nil || state.active() || systemUpdateStateIsAbandonReceipt(state) || !systemUpdateRequestRE.MatchString(state.RequestID) {
			continue
		}
		created, err := time.Parse(time.RFC3339Nano, state.CreatedAt)
		if err != nil || created.After(latest) {
			continue
		}
		if state.Status == systemUpdateSucceeded || state.Status == systemUpdateFailed {
			ids = append(ids, state.RequestID)
		}
	}
	sort.Strings(ids)
	return ids
}

// systemUpdateUnchangedLineRE is the reviewed updater's own last line for an
// attempt that stopped before its host-mutation boundary; the Panel reads the
// same line (cmd/panel/system_update_handlers.go, panelUpdateFailureLine).
var systemUpdateUnchangedLineRE = regexp.MustCompile(`(?:^|: )!! CELIKPANEL_UPDATE_FAILURE code=[a-z_]{1,64} state=unchanged reason=`)

// systemUpdateStoppedUnchanged reports whether an attempt's own record says
// the reviewed updater refused before changing anything, for example on a
// busy package manager (alpha.133 lab, 13 Nov 2026: the refused press's unit
// stayed under systemctl --failed). Such an attempt is final: nothing follows
// it for its request, release recovery has no transaction of it to restore
// (it works from its own transaction root, never from the worker unit), and
// the owner starts a new request. Its record and the unit's journal keep the
// result; only systemd's failed mark of its own unit may be cleared.
// Kayit, guncelleyicinin hicbir seyi degistirmeden durdugunu soyluyorsa girisim
// sondur; yalniz kendi biriminin hata isareti temizlenebilir.
func systemUpdateStoppedUnchanged(state *systemUpdateState) bool {
	return state != nil && state.Status == systemUpdateFailed && !systemUpdateStateIsAbandonReceipt(state) &&
		systemUpdateRequestRE.MatchString(state.RequestID) &&
		(systemUpdateUnchangedLineRE.MatchString(state.Error) || systemUpdatePreparationUnconfirmedLineRE.MatchString(state.Error))
}

// systemUpdatePreparationUnconfirmedLineRE is the updater's own untyped stop
// when the recovery tool could not confirm its preparation (update.sh). It
// comes before any release transaction and any service stop, so release
// recovery has nothing of it either; what is left of the kit's preparation is
// the recovery tool's own (recovery runtime-status), not this unit's. Only the
// unit's failed mark is cleared; the record keeps the line (alpha.137 lab:
// the refused press's unit stayed under systemctl --failed).
// Hazırlığı doğrulanamayan duruş da işlemden önce gelir; yalnız birim işareti temizlenir.
var systemUpdatePreparationUnconfirmedLineRE = regexp.MustCompile(`(?:^|: )!! independent recovery runtime preparation is unconfirmed; panel services have not been stopped(?:;|$)`)

// systemUpdateClearableAttempts is the request ids whose units may be cleared
// when no attempt is active: those a later success resolved and those that
// stopped before changing anything.
func systemUpdateClearableAttempts(states []*systemUpdateState) []string {
	ids := systemUpdateResolvedAttempts(states)
	seen := make(map[string]bool, len(ids))
	for _, id := range ids {
		seen[id] = true
	}
	for _, state := range states {
		if systemUpdateStoppedUnchanged(state) && !seen[state.RequestID] {
			seen[state.RequestID] = true
			ids = append(ids, state.RequestID)
		}
	}
	sort.Strings(ids)
	return ids
}

// SettleStoppedAttempt clears the failed mark of one attempt's own unit once
// its record says it stopped before changing anything and systemd says its
// worker has ended (alpha.133). done is true when nothing more is to be done
// for this attempt: it was settled now, it succeeded, or it failed in a way
// that keeps its unit (the existing rules then apply). It is false while the
// attempt or its worker is still running, so the caller reads again. Reads the
// record and the unit; the only change is reset-failed of that exact unit.
// Hicbir seyi degistirmeden duran girisimin kendi biriminin hata isaretini,
// isci bittikten sonra temizler; baska bir sey degistirmez.
func (backend *linuxSystemUpdateBackend) SettleStoppedAttempt(ctx context.Context, requestID string) (bool, error) {
	backend.mu.Lock()
	defer backend.mu.Unlock()
	stateLock, err := acquireSystemUpdateStateLock(ctx, backend.stateRoot)
	if err != nil {
		return false, err
	}
	defer stateLock.Close()
	state, err := readSystemUpdateState(backend.stateRoot, requestID)
	if errors.Is(err, errSystemUpdateNotFound) {
		return true, nil
	}
	if err != nil {
		return false, err
	}
	if state.active() {
		return false, nil
	}
	if !systemUpdateStoppedUnchanged(state) {
		return true, nil
	}
	if backend.unitState != nil {
		unit, err := backend.unitState(ctx, requestID)
		if err != nil || unit != systemUpdateUnitInactive {
			return false, err
		}
	}
	if backend.resetFailedUnit != nil {
		if err := backend.resetFailedUnit(ctx, requestID); err != nil {
			return false, err
		}
	}
	return true, nil
}

// Startup reconciliation must not provision update trust/state on a host that
// has never enrolled in signed self-updates. A truly absent canonical parent
// or child is therefore an empty state, while any existing alias or unsafe
// metadata remains fatal.
func systemUpdateRootExistsForReconcile(root string) (bool, error) {
	clean := filepath.Clean(root)
	if clean != systemUpdateStateRoot {
		if !systemUpdateIsTestPath(clean) {
			return false, errors.New("system update state root is outside the trusted boundary")
		}
		info, err := os.Lstat(clean)
		if os.IsNotExist(err) {
			return false, nil
		}
		if err != nil {
			return false, err
		}
		return true, validateRootOwnedStateDirectory(clean, info)
	}
	parentExists, err := validateOrRecoverSystemUpdateReleaseRoot()
	if err != nil || !parentExists {
		return false, err
	}
	info, err := os.Lstat(clean)
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	info, err = recoverSystemUpdateDirectoryCreatorArtifact(
		clean, info, uint32(os.Geteuid()), uint32(os.Getegid()),
	)
	if err != nil {
		return false, err
	}
	return true, validateRootOwnedStateDirectory(clean, info)
}

// failedAttemptEnded reports whether the installed target of a failed
// request may NOT be taken as this request's own result (alpha.151, D14; fix
// round, review finding 2), so its record stays as it is:
//
//   - another request for the same exact target (version, commit, sequence)
//     is in the store and succeeded, or is queued or running: that request
//     explains the installed target. The store keeps every request's record
//     (only an abandon receipt is not a request) and admits one active
//     request at a time, but it cannot order two requests with certainty
//     (created_at is the Agent's wall clock), so the rule does not order
//     them: any such request is enough. One case it gives up: a request for
//     a target that was installed before by an earlier request and left
//     again (the owner went back) whose own install is proven only after its
//     grace keeps "failed" (it never becomes "succeeded" wrongly);
//   - or this request ended by its own evidence: its updater stopped before
//     changing anything; its recovery returned the server (recovered); or
//     the native recovery itself gave up (recovery_required written by the
//     recovery runner: recovery_failed without a scheduled automatic retry,
//     or recovery_incomplete with the pause at its retry limit). These hold
//     only while the record says so: a retry the owner authorizes that
//     finishes this request forward publishes recovering and succeeded for
//     it, and it is then promoted.
//
// The Agent's own recovery_required/recovery_incomplete (no automatic hint:
// written by reconcileStateLocked when this request's exact target was
// installed while it was active but its final proof did not pass within the
// grace) is not an end: this request installed that target, and when its
// own proof passes later it is promoted, as before alpha.151. A recovery
// that is still running, a scheduled automatic retry and a record that is
// unavailable keep the earlier rule as well (alpha.124: OnFailure recovery
// may finish this exact request forward).
// Kurulu hedefi başka bir istek açıklıyorsa ya da istek kendi kaydına göre
// bittiyse başarısız istek yeniden yazılmaz.
func (backend *linuxSystemUpdateBackend) failedAttemptEnded(state *systemUpdateState) bool {
	if state == nil || state.Status != systemUpdateFailed {
		return false
	}
	if systemUpdateStoppedUnchanged(state) {
		return true
	}
	if backend.otherRequestForTarget(state) {
		return true
	}
	if backend.ownRecovery == nil {
		return false
	}
	return systemUpdateRecoveryEnded(backend.ownRecovery(state.RequestID), state.RequestID)
}

// systemUpdateRecoveryEnded reads one request's own recovery record: true
// when the server was returned or the native recovery itself gave up.
func systemUpdateRecoveryEnded(record recoveryobs.Status, requestID string) bool {
	if record.Observation != "known" || record.RequestID != requestID {
		return false
	}
	switch record.Phase {
	case "recovered":
		return true
	case "recovery_required":
		switch record.Reason {
		case "recovery_failed":
			// The recovery runner's verified failure; with retry_scheduled
			// its timer admits another automatic attempt, which may still
			// finish this request forward.
			return record.AutomaticRecovery != "retry_scheduled"
		case "recovery_incomplete":
			// Only the runner's pause at its retry limit carries this hint;
			// the Agent's own recovery_incomplete carries none.
			return record.AutomaticRecovery == "paused_retry_limit"
		}
	}
	return false
}

// otherRequestForTarget reports whether the store holds another request for
// the same exact target that succeeded or is queued or running. The caller
// holds the store's lock. A store that cannot be read answers true: the
// request is then left as it is (persisted evidence is not rewritten on
// what cannot be read).
func (backend *linuxSystemUpdateBackend) otherRequestForTarget(state *systemUpdateState) bool {
	entries, err := os.ReadDir(backend.stateRoot)
	if err != nil {
		return true
	}
	for _, entry := range entries {
		name := entry.Name()
		if name == ".lock" || name == ".worker.lock" {
			continue
		}
		requestID, ok := strings.CutSuffix(name, ".json")
		if !ok {
			return true
		}
		if requestID == state.RequestID {
			continue
		}
		other, err := readSystemUpdateState(backend.stateRoot, requestID)
		if err != nil {
			return true
		}
		if systemUpdateStateIsAbandonReceipt(other) || other.TargetVersion != state.TargetVersion ||
			other.TargetCommit != state.TargetCommit || other.TargetSequence != state.TargetSequence {
			continue
		}
		if other.Status == systemUpdateSucceeded || other.active() {
			return true
		}
	}
	return false
}

// systemUpdateInterruptedUnchangedLine is the record of an attempt whose worker
// was cut off (power, restart, a kill) before anything was changed. It has the
// reviewed updater's own form, so it is final like any other unchanged stop.
const systemUpdateInterruptedUnchangedLine = "!! CELIKPANEL_UPDATE_FAILURE code=update_interrupted state=unchanged reason=the update was interrupted before anything was changed detail="

// interruptedUnchanged proves that a worker that is gone had changed nothing:
// the server runs exactly the release the request started from, no release
// transaction is open, and the request's own record never left the worker, so
// no recovery took it over either. Anything unread or different is not proof.
// The caller has proven the worker inactive and read the installed build.
// Kesilen işçinin hiçbir şeyi değiştirmediği yalnız bu üç kanıtla söylenir.
func (backend *linuxSystemUpdateBackend) interruptedUnchanged(state *systemUpdateState, version, commit string) bool {
	if version != state.ExpectedCurrentVersion || commit != state.ExpectedCurrentCommit || backend.ownRecovery == nil {
		return false
	}
	if present, err := systemUpdateReleaseTransactionPresent(); err != nil || present {
		return false
	}
	record := backend.ownRecovery(state.RequestID)
	return record.Observation == "known" && record.RequestID == state.RequestID &&
		(record.Phase == "accepted" || record.Phase == "running")
}

// NothingOpen proves that nothing follows a failed request, whatever its own
// last line said when it exited: its worker has ended, no release transaction
// exists (release recovery works only from one) and its own record never left
// the worker. Real-system re-check of 26 Dec 2026: a line that said recovery
// was required after everything had been undone kept the update page locked.
// Read only; anything unread is not proof.
// Başarısız isteği hiçbir şeyin sürdürmediği yalnız bu üç kanıtla söylenir.
func (backend *linuxSystemUpdateBackend) NothingOpen(ctx context.Context, state *systemUpdateState) bool {
	if state == nil || state.Status != systemUpdateFailed || backend.unitState == nil || backend.ownRecovery == nil {
		return false
	}
	if unit, err := backend.unitState(ctx, state.RequestID); err != nil || unit != systemUpdateUnitInactive {
		return false
	}
	record := backend.ownRecovery(state.RequestID)
	if record.Observation != "known" || record.RequestID != state.RequestID ||
		record.Phase != "failed" || record.Reason != "update_failed" {
		return false
	}
	present, err := systemUpdateReleaseTransactionPresent()
	return err == nil && !present
}

func (backend *linuxSystemUpdateBackend) reconcileStateLocked(ctx context.Context, state *systemUpdateState) (*systemUpdateState, error) {
	if systemUpdateStateIsAbandonReceipt(state) {
		return state, nil
	}
	if backend.unitState == nil {
		return state, nil
	}
	created, _ := time.Parse(time.RFC3339Nano, state.CreatedAt)
	now := backend.now().UTC()
	age := now.Sub(created)
	reconciledAt := now
	if reconciledAt.Before(created) {
		// A backward wall-clock adjustment must not make a terminal state
		// non-canonical or extend an ambiguous worker forever.
		reconciledAt = created
	}
	unit, err := backend.unitState(ctx, state.RequestID)
	if unit == systemUpdateUnitActive {
		return state, nil
	}
	withinRecoveryGrace := age >= 0 && age < systemUpdateRecoveryGrace
	if (err != nil || unit == systemUpdateUnitAmbiguous) && state.active() && withinRecoveryGrace {
		// A transient D-Bus/probe failure is not evidence that the worker died.
		// Keep a recent reviewed request active across both the worker and its
		// OnFailure recovery window, but never allow ambiguity to persist forever.
		return state, nil
	}
	if state.Status == systemUpdateQueued && age >= 0 && age < systemUpdateLaunchGrace {
		return state, nil
	}
	version, commit, identityErr := backend.installedBuild(ctx)
	floor, floorErr := backend.ReadFloor()
	exactTarget := identityErr == nil && floorErr == nil &&
		version == state.TargetVersion && commit == state.TargetCommit &&
		floor != nil && floor.Sequence == state.TargetSequence && floor.Version == state.TargetVersion
	if exactTarget && backend.failedAttemptEnded(state) {
		// alpha.151 (alpha.150 lab D14; fix round, review finding 2): the
		// installed target is not this request's result - another request
		// for it succeeded or is active, or this request ended by its own
		// evidence (its recovery returned the server, the native recovery
		// gave up, or the updater stopped before changing anything). Its own
		// result stays as it is (persisted evidence, D-025). Nothing is
		// written, and its recovery is not waited for.
		return state, nil
	}
	if exactTarget {
		// Target bytes and the monotonic floor are visible before the updater has
		// removed its durable marker and proved the recovery foundation and both
		// coordinators. Never terminalize success in that intermediate window.
		proofErr := errors.New("release recovery final proof is unavailable")
		if backend.finalProof != nil {
			proofErr = backend.finalProof(ctx, state)
		}
		if proofErr != nil {
			if state.Status == systemUpdateFailed {
				// OnFailure recovery may still complete and promote this exact
				// reviewed target on a later reconciliation.
				backend.awaitingRecovery = true
				return state, nil
			}
			if withinRecoveryGrace {
				// The bounded recovery timer may still own this exact target.
				return state, nil
			}
			failed := *state
			failed.Status = systemUpdateFailed
			failed.Error = "system update recovery final proof failed: " +
				sanitizedSystemUpdateError(proofErr)
			failed.UpdatedAt = reconciledAt.Format(time.RFC3339Nano)
			if err := writeSystemUpdateState(backend.stateRoot, &failed, backend.writeFault); err != nil {
				return nil, err
			}
			if backend.observe != nil {
				backend.observe(&failed, "recovery_required", "none", "recovery_incomplete")
			}
			return &failed, nil
		}
		reconciled := *state
		reconciled.Status = systemUpdateSucceeded
		reconciled.Error = ""
		reconciled.UpdatedAt = reconciledAt.Format(time.RFC3339Nano)
		if err := writeSystemUpdateState(backend.stateRoot, &reconciled, backend.writeFault); err != nil {
			return nil, err
		}
		if backend.observe != nil {
			backend.observe(&reconciled, "succeeded", "update_verified", "update_verified")
		}
		return &reconciled, nil
	}
	if state.Status == systemUpdateFailed {
		// OnFailure recovery may later prove this exact target and promote it.
		// Until then preserve the original reviewed failure instead of replacing
		// it with a weaker reconciliation message.
		return state, nil
	}
	failed := *state
	failed.Status = systemUpdateFailed
	failed.Error = "system update worker stopped before proving the target build"
	if err == nil && unit == systemUpdateUnitInactive && identityErr == nil && backend.interruptedUnchanged(state, version, commit) {
		failed.Error = systemUpdateInterruptedUnchangedLine
	}
	failed.UpdatedAt = reconciledAt.Format(time.RFC3339Nano)
	if err := writeSystemUpdateState(backend.stateRoot, &failed, backend.writeFault); err != nil {
		return nil, err
	}
	// Only a definite inactive worker plus readable non-target identity proves
	// that this attempt stopped. Probe errors remain an unavailable observation.
	if backend.observe != nil && err == nil && unit == systemUpdateUnitInactive && identityErr == nil && floorErr == nil && (version != state.TargetVersion || commit != state.TargetCommit) {
		backend.observe(&failed, "failed", "none", "update_failed")
	}
	return &failed, nil
}
