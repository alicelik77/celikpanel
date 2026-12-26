package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

const (
	systemUpdateStateVersion   = 1
	systemUpdateQueued         = "queued"
	systemUpdateRunning        = "running"
	systemUpdateSucceeded      = "succeeded"
	systemUpdateFailed         = "failed"
	systemUpdateAbandonedError = transport.SystemUpdateAbandonedError
	systemUpdateLaunchGrace    = 30 * time.Second
	// The transient worker and its OnFailure recovery service are independently
	// bounded to 15 minutes. Keep the reviewed request active across both
	// windows, then fail it instead of leaving an unbounded running record.
	systemUpdateRecoveryGrace = 31 * time.Minute
)

var errSystemUpdateNotFound = errors.New("system update request was not found")

type systemUpdateState struct {
	Version                int    `json:"version"`
	RequestID              string `json:"request_id"`
	Status                 string `json:"status"`
	TargetVersion          string `json:"target_version"`
	TargetCommit           string `json:"target_commit"`
	TargetSequence         string `json:"target_sequence"`
	TargetOS               string `json:"target_os"`
	TargetArch             string `json:"target_arch"`
	TargetArchiveSHA256    string `json:"target_archive_sha256"`
	TargetArchiveSize      string `json:"target_archive_size"`
	ExpectedCurrentVersion string `json:"expected_current_version"`
	ExpectedCurrentCommit  string `json:"expected_current_commit"`
	CreatedAt              string `json:"created_at"`
	UpdatedAt              string `json:"updated_at"`
	Error                  string `json:"error,omitempty"`
}

func (state *systemUpdateState) active() bool {
	return state != nil && (state.Status == systemUpdateQueued || state.Status == systemUpdateRunning)
}

func validateSystemUpdateState(state *systemUpdateState) error {
	if state == nil || state.Version != systemUpdateStateVersion || !systemUpdateRequestRE.MatchString(state.RequestID) {
		return errors.New("system update state identity is invalid")
	}
	if state.Status != systemUpdateQueued && state.Status != systemUpdateRunning && state.Status != systemUpdateSucceeded && state.Status != systemUpdateFailed {
		return errors.New("system update state status is invalid")
	}
	request := transport.SystemUpdateStartRequest{
		RequestID: state.RequestID, TargetVersion: state.TargetVersion, TargetCommit: state.TargetCommit,
		TargetSequence: state.TargetSequence, TargetOS: state.TargetOS, TargetArch: state.TargetArch,
		TargetArchiveSHA256: state.TargetArchiveSHA256, TargetArchiveSize: state.TargetArchiveSize,
		ExpectedCurrentVersion: state.ExpectedCurrentVersion, ExpectedCurrentCommit: state.ExpectedCurrentCommit,
	}
	if err := validateSystemUpdateStartRequest(&request); err != nil {
		return err
	}
	created, err := time.Parse(time.RFC3339Nano, state.CreatedAt)
	if err != nil || created.UTC().Format(time.RFC3339Nano) != state.CreatedAt {
		return errors.New("system update creation time is invalid")
	}
	updated, err := time.Parse(time.RFC3339Nano, state.UpdatedAt)
	if err != nil || updated.UTC().Format(time.RFC3339Nano) != state.UpdatedAt || updated.Before(created) {
		return errors.New("system update modification time is invalid")
	}
	if state.Status == systemUpdateFailed {
		if state.Error == "" || len(state.Error) > systemUpdateMaxErrorSize {
			return errors.New("failed system update lacks a bounded error")
		}
	} else if state.Error != "" {
		return errors.New("non-failed system update carries an error")
	}
	return nil
}

func validateSystemUpdateStartRequest(request *transport.SystemUpdateStartRequest) error {
	if request == nil || !systemUpdateRequestRE.MatchString(request.RequestID) {
		return errors.New("request_id must be 32 lowercase hexadecimal characters")
	}
	manifest := systemUpdateManifest{
		Sequence: request.TargetSequence, Version: request.TargetVersion, Commit: request.TargetCommit,
		PublishedAt: "2000-01-01T00:00:00Z", OS: request.TargetOS, Arch: request.TargetArch,
		Archive:       "celikpanel-" + request.TargetVersion + "-" + request.TargetOS + "-" + request.TargetArch + ".tar.gz",
		ArchiveSHA256: request.TargetArchiveSHA256, ArchiveSize: request.TargetArchiveSize,
	}
	if err := validateSystemUpdateManifest(manifest); err != nil {
		return fmt.Errorf("invalid requested target: %w", err)
	}
	if _, err := parseSystemUpdateSemver(request.ExpectedCurrentVersion); err != nil {
		return errors.New("expected current version is not a release build")
	}
	if !systemUpdateCommitRE.MatchString(request.ExpectedCurrentCommit) {
		return errors.New("expected current commit is invalid")
	}
	return nil
}

func sanitizedSystemUpdateError(err error) string {
	if err == nil {
		return ""
	}
	raw := strings.ReplaceAll(err.Error(), "\r\n", "\n")
	raw = strings.ReplaceAll(raw, "\r", "\n")
	value := ""
	lines := strings.Split(raw, "\n")
	for index := len(lines) - 1; index >= 0; index-- {
		var cleaned strings.Builder
		for _, char := range strings.TrimSpace(lines[index]) {
			if char >= 0x20 && char <= 0x7e {
				cleaned.WriteRune(char)
			}
		}
		candidate := strings.TrimSpace(cleaned.String())
		if candidate != "" {
			value = candidate
			break
		}
	}
	if value == "" {
		value = "system update failed"
	}
	if len(value) > systemUpdateMaxErrorSize {
		value = value[:systemUpdateMaxErrorSize]
	}
	return value
}

type systemUpdateBackend interface {
	ReadFloor() (*systemUpdateFloor, error)
	Abandon(context.Context, *systemUpdateState) (*systemUpdateState, error)
	QueueAndLaunch(context.Context, *systemUpdateState) (*systemUpdateState, error)
	Status(context.Context, string) (*systemUpdateState, error)
	RunWorker(context.Context, string, systemUpdateManifestFetcher) error
	Reconcile(context.Context) error
}

type systemUpdateService struct {
	fetcher         systemUpdateManifestFetcher
	backend         systemUpdateBackend
	now             func() time.Time
	os              string
	arch            string
	hostPolicyCheck func() error
}

func newSystemUpdateService(fetcher systemUpdateManifestFetcher, backend systemUpdateBackend, platformOS, platformArch string) *systemUpdateService {
	return &systemUpdateService{fetcher: fetcher, backend: backend, now: func() time.Time { return time.Now().UTC() }, os: platformOS, arch: platformArch}
}

// Host readiness is an observation, not a property of the cached RPC service.
// Probe once at each admission boundary; never memoize either success or failure.
func (service *systemUpdateService) supportError() error {
	if err := service.structuralSupportError(); err != nil {
		return err
	}
	if service.hostPolicyCheck != nil {
		return service.hostPolicyCheck()
	}
	return nil
}

// structuralSupportError is the part of supportError that does not observe
// the host: a service with its parts, on Linux amd64 or arm64.
func (service *systemUpdateService) structuralSupportError() error {
	if service == nil || service.fetcher == nil || service.backend == nil || service.os != "linux" || (service.arch != "amd64" && service.arch != "arm64") {
		return errors.New("system updates are supported only on Linux amd64 and arm64")
	}
	return nil
}

func (service *systemUpdateService) supported() bool { return service.supportError() == nil }

func (service *systemUpdateService) check(ctx context.Context) (transport.SystemUpdateCheckResponse, error) {
	response := transport.SystemUpdateCheckResponse{CurrentVersion: buildVersion, CurrentCommit: buildCommit}
	if err := service.supportError(); err != nil {
		return response, err
	}
	response.Supported = true
	version, err := service.fetcher.Discover(ctx)
	if err != nil {
		return response, err
	}
	manifest, err := service.fetcher.Fetch(ctx, version, service.os, service.arch)
	if err != nil {
		return response, err
	}
	floor, err := service.backend.ReadFloor()
	if err != nil {
		return response, err
	}
	if err := systemUpdateFloorAllows(floor, manifest); err != nil {
		return response, err
	}
	response.TargetVersion = manifest.Version
	response.TargetCommit = manifest.Commit
	response.TargetSequence = manifest.Sequence
	response.TargetOS = manifest.OS
	response.TargetArch = manifest.Arch
	response.TargetArchiveSHA256 = manifest.ArchiveSHA256
	response.TargetArchiveSize = manifest.ArchiveSize
	response.PublishedAt = manifest.PublishedAt
	compared, err := compareSystemUpdateSemver(manifest.Version, buildVersion)
	if err != nil || !systemUpdateCommitRE.MatchString(buildCommit) {
		return response, errors.New("current agent is not an identifiable release build")
	}
	response.Available = compared > 0 && manifest.Commit != buildCommit
	return response, nil
}

func (service *systemUpdateService) start(ctx context.Context, request *transport.SystemUpdateStartRequest) (transport.SystemUpdateStartResponse, error) {
	if err := service.supportError(); err != nil {
		return transport.SystemUpdateStartResponse{}, err
	}
	if err := validateSystemUpdateStartRequest(request); err != nil {
		return transport.SystemUpdateStartResponse{}, err
	}
	existing, statusErr := service.backend.Status(ctx, request.RequestID)
	if statusErr == nil && existing != nil {
		if !systemUpdateStateMatchesRequest(existing, request) {
			return transport.SystemUpdateStartResponse{}, errors.New("request_id belongs to another system update")
		}
		if systemUpdateStateIsAbandonReceipt(existing) {
			return transport.SystemUpdateStartResponse{Status: existing.Status}, errors.New(systemUpdateAbandonedError)
		}
		// An exact retry identifies the already durable operation before
		// comparing the now-installed build. This keeps Start idempotent after
		// an agent restart has successfully installed the requested target.
		return transport.SystemUpdateStartResponse{Accepted: true, Status: existing.Status}, nil
	}
	if statusErr != nil && !errors.Is(statusErr, errSystemUpdateNotFound) {
		return transport.SystemUpdateStartResponse{}, statusErr
	}
	if request.ExpectedCurrentVersion != buildVersion || request.ExpectedCurrentCommit != buildCommit {
		return transport.SystemUpdateStartResponse{}, errors.New("installed build changed after update discovery")
	}
	compared, err := compareSystemUpdateSemver(request.TargetVersion, buildVersion)
	if err != nil || !systemUpdateCommitRE.MatchString(buildCommit) {
		return transport.SystemUpdateStartResponse{}, errors.New("current agent is not an identifiable release build")
	}
	if compared <= 0 || request.TargetCommit == buildCommit {
		return transport.SystemUpdateStartResponse{}, errors.New("requested target is not newer than the installed build")
	}
	manifest, err := service.fetcher.Fetch(ctx, request.TargetVersion, service.os, service.arch)
	if err != nil {
		return transport.SystemUpdateStartResponse{}, err
	}
	if !systemUpdateRequestMatchesManifest(request, manifest) {
		return transport.SystemUpdateStartResponse{}, errors.New("requested target does not match the freshly verified manifest")
	}
	floor, err := service.backend.ReadFloor()
	if err != nil {
		return transport.SystemUpdateStartResponse{}, err
	}
	if err := systemUpdateFloorAllows(floor, manifest); err != nil {
		return transport.SystemUpdateStartResponse{}, err
	}
	now := service.now().UTC().Format(time.RFC3339Nano)
	state := &systemUpdateState{
		Version: systemUpdateStateVersion, RequestID: request.RequestID, Status: systemUpdateQueued,
		TargetVersion: request.TargetVersion, TargetCommit: request.TargetCommit, TargetSequence: request.TargetSequence,
		TargetOS: request.TargetOS, TargetArch: request.TargetArch, TargetArchiveSHA256: request.TargetArchiveSHA256,
		TargetArchiveSize: request.TargetArchiveSize, ExpectedCurrentVersion: request.ExpectedCurrentVersion,
		ExpectedCurrentCommit: request.ExpectedCurrentCommit, CreatedAt: now, UpdatedAt: now,
	}
	queued, err := service.backend.QueueAndLaunch(ctx, state)
	if err != nil {
		return transport.SystemUpdateStartResponse{}, err
	}
	if settler, ok := service.backend.(systemUpdateAttemptSettler); ok {
		go followSystemUpdateAttempt(settler, queued.RequestID, time.Now().Add(systemUpdateSettleWindow), time.Now, time.Sleep)
	}
	return transport.SystemUpdateStartResponse{Accepted: true, Status: queued.Status}, nil
}

// abandon checks only the structural support, not the host policy (alpha.150
// fifth fix round): the negative receipt is a record in this Agent's own
// request store that starts nothing and touches nothing of the host; it only
// fences this one request id. A start refused while the host is still starting
// or its package-manager policy cannot be verified can then still be closed by
// its receipt, so the page that sent it is not held until the host changes.
// check and start keep the host policy check. An attempt that exists is still
// returned unchanged, under the same store locks.
// Vazgeçme makbuzu yalnız Agent'ın kendi kaydıdır; sunucu politikasına bakmaz.
func (service *systemUpdateService) abandon(ctx context.Context, request *transport.SystemUpdateAbandonRequest) (transport.SystemUpdateStatusResponse, error) {
	if err := service.structuralSupportError(); err != nil {
		return transport.SystemUpdateStatusResponse{}, err
	}
	if err := validateSystemUpdateStartRequest(request); err != nil {
		return transport.SystemUpdateStatusResponse{}, err
	}
	now := service.now().UTC().Format(time.RFC3339Nano)
	state := &systemUpdateState{
		Version: systemUpdateStateVersion, RequestID: request.RequestID, Status: systemUpdateFailed,
		TargetVersion: request.TargetVersion, TargetCommit: request.TargetCommit, TargetSequence: request.TargetSequence,
		TargetOS: request.TargetOS, TargetArch: request.TargetArch, TargetArchiveSHA256: request.TargetArchiveSHA256,
		TargetArchiveSize: request.TargetArchiveSize, ExpectedCurrentVersion: request.ExpectedCurrentVersion,
		ExpectedCurrentCommit: request.ExpectedCurrentCommit, CreatedAt: now, UpdatedAt: now,
		Error: systemUpdateAbandonedError,
	}
	receipt, err := service.backend.Abandon(ctx, state)
	if err != nil {
		return transport.SystemUpdateStatusResponse{}, err
	}
	if !systemUpdateStateMatchesRequest(receipt, request) {
		return transport.SystemUpdateStatusResponse{}, errors.New("request_id belongs to another system update")
	}
	return systemUpdateStatusResponse(receipt), nil
}

func systemUpdateStateMatchesRequest(state *systemUpdateState, request *transport.SystemUpdateStartRequest) bool {
	if state == nil || request == nil {
		return false
	}
	return state.RequestID == request.RequestID &&
		state.TargetVersion == request.TargetVersion &&
		state.TargetCommit == request.TargetCommit &&
		state.TargetSequence == request.TargetSequence &&
		state.TargetOS == request.TargetOS &&
		state.TargetArch == request.TargetArch &&
		state.TargetArchiveSHA256 == request.TargetArchiveSHA256 &&
		state.TargetArchiveSize == request.TargetArchiveSize &&
		state.ExpectedCurrentVersion == request.ExpectedCurrentVersion &&
		state.ExpectedCurrentCommit == request.ExpectedCurrentCommit
}

func systemUpdateStateIsAbandonReceipt(state *systemUpdateState) bool {
	return state != nil && state.Status == systemUpdateFailed && state.Error == systemUpdateAbandonedError
}

func systemUpdateStatusResponse(state *systemUpdateState) transport.SystemUpdateStatusResponse {
	if state == nil {
		return transport.SystemUpdateStatusResponse{}
	}
	return transport.SystemUpdateStatusResponse{
		Found: true, RequestID: state.RequestID, Status: state.Status, TargetVersion: state.TargetVersion,
		TargetCommit: state.TargetCommit, TargetSequence: state.TargetSequence, TargetOS: state.TargetOS,
		TargetArch: state.TargetArch, TargetArchiveSHA256: state.TargetArchiveSHA256,
		TargetArchiveSize: state.TargetArchiveSize, CreatedAt: state.CreatedAt, UpdatedAt: state.UpdatedAt, Error: state.Error,
	}
}

// systemUpdateProgress is where the reviewed updater is, read from what it
// already writes (owner design 2026-10-16: the update page draws one bar per
// step). It is best effort and read-only, and never an input to admission,
// recovery or the record's status. A value that cannot be read exactly is
// left out; the Panel's plan then names fewer finished steps, never more than
// this evidence shows.
// Guncelleyicinin zaten yazdiklarindan okunan ilerleme; salt-okur, karar
// girdisi degildir; tam okunamayan deger birakilir.
type systemUpdateProgress struct {
	DownloadedBytes uint64
	HaveBytes       bool
	DownloadedAt    time.Time
	VerifiedAt      time.Time
}

// systemUpdateProgressReader is optional: a backend that cannot observe the
// updater's own files reports nothing.
type systemUpdateProgressReader interface {
	Progress(*systemUpdateState) systemUpdateProgress
}

// systemUpdateOpenReader is optional: a backend that can prove that nothing
// follows a failed request (transport.SystemUpdateStatusResponse.NothingOpen).
type systemUpdateOpenReader interface {
	NothingOpen(context.Context, *systemUpdateState) bool
}

func applySystemUpdateProgress(reply *transport.SystemUpdateStatusResponse, progress systemUpdateProgress) {
	if reply == nil || !reply.Found {
		return
	}
	if progress.HaveBytes {
		reply.DownloadedBytes = strconv.FormatUint(progress.DownloadedBytes, 10)
	}
	if !progress.DownloadedAt.IsZero() {
		reply.DownloadedAt = progress.DownloadedAt.UTC().Format(time.RFC3339)
	}
	if !progress.VerifiedAt.IsZero() {
		reply.VerifiedAt = progress.VerifiedAt.UTC().Format(time.RFC3339)
	}
}

var (
	globalSystemUpdateMu       sync.Mutex
	globalSystemUpdateService  *systemUpdateService
	globalSystemUpdateErr      error
	systemUpdateServiceFactory = newPlatformSystemUpdateService
)

func agentSystemUpdateService() (*systemUpdateService, error) {
	globalSystemUpdateMu.Lock()
	defer globalSystemUpdateMu.Unlock()
	if globalSystemUpdateService == nil && globalSystemUpdateErr == nil {
		globalSystemUpdateService, globalSystemUpdateErr = systemUpdateServiceFactory()
	}
	return globalSystemUpdateService, globalSystemUpdateErr
}

// systemUpdateCheckLimit bounds one check: a busy systemd may take half a
// minute to answer (internal/hostplatform), and the release server keeps its
// own half minute after that. The Panel waits two minutes.
const systemUpdateCheckLimit = 70 * time.Second

func (a *Agent) CheckSystemUpdate(_ *transport.Empty, reply *transport.SystemUpdateCheckResponse) error {
	if reply == nil {
		return errors.New("system update check response is required")
	}
	*reply = transport.SystemUpdateCheckResponse{CurrentVersion: buildVersion, CurrentCommit: buildCommit}
	service, err := agentSystemUpdateService()
	if err == nil {
		ctx, cancel := context.WithTimeout(context.Background(), systemUpdateCheckLimit)
		defer cancel()
		*reply, err = service.check(ctx)
	}
	if err != nil {
		reply.Error = sanitizedSystemUpdateError(err)
		reply.ErrorReason = systemUpdateCheckErrorReason(err)
	}
	return nil
}

func (a *Agent) StartSystemUpdate(request *transport.SystemUpdateStartRequest, reply *transport.SystemUpdateStartResponse) error {
	if reply == nil {
		return errors.New("system update start response is required")
	}
	*reply = transport.SystemUpdateStartResponse{}
	// alpha.149 (lab D5): never while a site's programs are being moved into
	// their limits: the update would stop this Agent in the middle of the
	// move. The panel refuses it first; this is the server's own refusal.
	// Fix round (F5): only a move in flight refuses it (its own flag, never
	// the lock status reads take); the gate (F6) keeps a move from starting
	// while this admission runs, and a move started after it sees the update.
	siteMoveUpdateGate.Lock()
	defer siteMoveUpdateGate.Unlock()
	if siteMoveInFlight.Load() {
		// alpha.150 fix round: the claim is also held while a site's scheduled
		// tasks are moved, put back or their task file rebuilt.
		reply.Error = "a site is being moved into its limits or its scheduled tasks are being changed; the update was not started. Wait until that has finished, then press the update again"
		reply.Reason = transport.HostMutationReasonSiteMove
		return nil
	}
	service, err := agentSystemUpdateService()
	if err == nil {
		ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
		defer cancel()
		*reply, err = service.start(ctx, request)
	}
	if err != nil {
		reply.Error = sanitizedSystemUpdateError(err)
		// The typed host cause, so the Panel can name it (upd9 F2, D-024).
		if reason, ok := serviceMutationReadinessReason(err); ok {
			reply.Reason = reason
		}
	}
	return nil
}

func (a *Agent) AbandonSystemUpdate(request *transport.SystemUpdateAbandonRequest, reply *transport.SystemUpdateStatusResponse) error {
	if reply == nil {
		return errors.New("system update abandon response is required")
	}
	*reply = transport.SystemUpdateStatusResponse{}
	service, err := agentSystemUpdateService()
	if err == nil {
		ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
		defer cancel()
		*reply, err = service.abandon(ctx, request)
	}
	if err != nil {
		reply.Error = sanitizedSystemUpdateError(err)
	}
	return nil
}

func (a *Agent) SystemUpdateStatus(request *transport.SystemUpdateStatusRequest, reply *transport.SystemUpdateStatusResponse) error {
	if reply == nil {
		return errors.New("system update status response is required")
	}
	*reply = transport.SystemUpdateStatusResponse{}
	if request == nil || !systemUpdateRequestRE.MatchString(request.RequestID) {
		reply.Error = "request_id must be 32 lowercase hexadecimal characters"
		return nil
	}
	service, err := agentSystemUpdateService()
	if err == nil && service != nil && service.backend != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
		defer cancel()
		var state *systemUpdateState
		state, err = service.backend.Status(ctx, request.RequestID)
		if errors.Is(err, errSystemUpdateNotFound) {
			err = nil
		} else if err == nil {
			*reply = systemUpdateStatusResponse(state)
			if reader, ok := service.backend.(systemUpdateProgressReader); ok {
				applySystemUpdateProgress(reply, reader.Progress(state))
			}
			if reader, ok := service.backend.(systemUpdateOpenReader); ok {
				reply.NothingOpen = reader.NothingOpen(ctx, state)
			}
		}
	} else if err == nil {
		err = errors.New("system update status storage is unavailable on this platform")
	}
	if err != nil {
		reply.Error = sanitizedSystemUpdateError(err)
	}
	return nil
}

func reconcileSystemUpdatesAtStartup() error {
	service, err := agentSystemUpdateService()
	if err != nil || service == nil || service.backend == nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if err := service.backend.Reconcile(ctx); err != nil {
		return err
	}
	if pending, ok := service.backend.(systemUpdateRecoveryFollower); ok && pending.RecoveryPromotionPending() {
		log.Printf("self-update: a failed update attempt already has its target installed and waits for release recovery; the Agent reads it again every %s until recovery finishes", systemUpdateRecoveryFollowInterval)
		go followSystemUpdateRecovery(service.backend, pending, time.Now().Add(systemUpdateRecoveryGrace), time.Now, time.Sleep)
	}
	return nil
}

// systemUpdateRecoveryFollower is the backend that can say a failed attempt
// waits only for release recovery's final proof.
type systemUpdateRecoveryFollower interface {
	RecoveryPromotionPending() bool
}

var systemUpdateRecoveryFollowInterval = 15 * time.Second

// followSystemUpdateRecovery re-runs the same start-time Reconcile while an
// attempt waits for release recovery, bounded by the recovery window. It
// only reads the attempt records and the installed release, promotes an
// attempt whose recovery finished and clears that attempt's failed unit mark
// (the existing rule); it never starts or repeats an update.
// Kurtarma bekleyen girişimi kurtarma penceresi boyunca yeniden okur; güncelleme başlatmaz.
func followSystemUpdateRecovery(backend systemUpdateBackend, pending systemUpdateRecoveryFollower, deadline time.Time, now func() time.Time, sleep func(time.Duration)) {
	reported := false
	for now().Before(deadline) {
		sleep(systemUpdateRecoveryFollowInterval)
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		err := backend.Reconcile(ctx)
		cancel()
		if err != nil {
			if !reported {
				reported = true
				log.Printf("self-update: reading the attempt that waits for release recovery failed; the Agent keeps trying: %s", sanitizedSystemUpdateError(err))
			}
			continue
		}
		if !pending.RecoveryPromotionPending() {
			log.Printf("self-update: the attempt that waited for release recovery is reconciled")
			return
		}
	}
	log.Printf("self-update: release recovery did not finish within its window; the attempt stays failed until recovery completes and the Agent next starts")
}

// systemUpdateAttemptSettler is the backend that can clear the unit of an
// attempt that stopped before changing anything once its worker has ended.
type systemUpdateAttemptSettler interface {
	SettleStoppedAttempt(context.Context, string) (bool, error)
}

var systemUpdateSettleInterval = 3 * time.Second

// The worker unit is bounded to 15 minutes (RuntimeMaxSec) plus its stop
// timeout; the follow-up never outlives that.
const systemUpdateSettleWindow = 16 * time.Minute

// followSystemUpdateAttempt reads the attempt this Agent just launched until
// its worker has ended (alpha.133 lab, 13 Nov 2026: a press refused on a busy
// package manager left celikpanel-self-update-<id>.service under systemctl
// --failed, because only a later successful update cleared it). An attempt
// that stopped before changing anything gets its own unit's failed mark
// cleared; any other outcome ends the follow-up and keeps the existing rules.
// A successful update restarts this Agent, which ends the follow-up with it.
// It reads only and never starts, repeats or abandons an update.
// Bu Agent'in baslattigi girisimi iscisi bitene kadar okur; hicbir seyi
// degistirmeden duran girisimin kendi biriminin hata isaretini temizler.
func followSystemUpdateAttempt(settler systemUpdateAttemptSettler, requestID string, deadline time.Time, now func() time.Time, sleep func(time.Duration)) {
	reported := false
	for now().Before(deadline) {
		sleep(systemUpdateSettleInterval)
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		done, err := settler.SettleStoppedAttempt(ctx, requestID)
		cancel()
		if err != nil && !reported {
			reported = true
			log.Printf("self-update: reading the attempt %s after its start failed; the Agent keeps trying: %s", requestID, sanitizedSystemUpdateError(err))
		}
		if done {
			return
		}
	}
}

func runtimeSystemUpdatePlatform() (string, string) { return runtime.GOOS, runtime.GOARCH }
