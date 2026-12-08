package services

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/alicelik/celikpanel/internal/transport"
)

// The second step of D-031 (2026-10-11): the site files the Panel writes
// outside nginx, the PHP-FPM pool (kind php_pool) and the application unit
// (kind app_unit), follow the vhost's rule. Each starts with the render header
// in its format's comment form, is classified before every write, is replaced
// only when it is CelikPanel's unchanged text (identical bytes are not
// rewritten and nothing is reloaded for them), and is otherwise kept with the
// Panel's text held beside it in <file>.celikpanel-pending. "Take
// CelikPanel's" keeps a dated copy of the owner's file first. Writes go
// through a temporary file and one rename, keep the file's mode, owner and
// group, and never follow a symlink.
//
// D-031'in ikinci adımı: Panel'in nginx dışında yazdığı site dosyaları (PHP-FPM
// havuzu ve uygulama birimi) vhost ile aynı kurala uyar: biçimin yorum
// biçiminde başlık, her yazmadan önce sınıflandırma, yalnız Panel'in
// değişmemiş metninin değiştirilmesi, aksi hâlde korunması ve Panel'in metninin
// yanına bekleyen dosya olarak bırakılması.

// ManagedHeaderPrefixINI is the render header of an INI file (a PHP-FPM pool):
// a ";" comment line. nginx files and systemd units use "# ".
const ManagedHeaderPrefixINI = "; celikpanel-render v2 sha256="

// ManagedHeaderPrefixHash is the render header in "#" comment form (nginx,
// systemd units).
const ManagedHeaderPrefixHash = managedRenderHeaderPrefix

// ManagedSiteFile is one site file outside nginx and the evidence that
// decides its render. The caller holds the lock that serializes writes of
// the file (the pool's managedConfigMutationMu, the unit's per-site lock).
type ManagedSiteFile struct {
	Kind         string
	Path         string
	HeaderPrefix string
	// Body is the Panel's text without the header.
	Body    string
	Trigger string
	// RecordedSHA256 is the body digest the Panel's ledger last recorded.
	RecordedSHA256       string
	ExpectedFileSHA256   string
	ExpectedRenderSHA256 string
	// Legacy renders the frozen earlier releases' texts for a headerless
	// file; nil when no earlier text applies.
	Legacy func() ([]LegacyVhostRender, error)
	// IncludeDir names the owner's supported extension point for the file
	// (a systemd drop-in directory), "" when the format has none.
	IncludeDir string

	// After a put-back (set12 cell RP1). ServiceActive reads whether the
	// file's service runs ("true", "false", "unknown"); it is read before the
	// write and after the operation; nil: not known. RestoreCheck is the
	// service's own check of the put-back configuration (nil: validate);
	// ErrServiceCheckUnavailable when it cannot be run. RestoreReload, when
	// set, is the service's reload after the put-back and activate then runs
	// unconditionally first (a unit: daemon-reload is harmless, try-restart is
	// the reload); when nil, activate is that reload.
	ServiceActive func() string
	RestoreCheck  func() error
	RestoreReload func() error

	// NewGroupID, when positive, is the group of a file this write creates
	// (owner root): a site's own PHP service's configuration is root:<the
	// site's group> 0640, so its master, which runs as the site's account,
	// reads it and no other site's account does (R3a). A file that was there
	// keeps its own owner and group.
	NewGroupID int
}

// restoreService decides what happens to the service after the previous file
// was put back: a service that was not running before is left alone; the
// check runs on the put-back configuration and, when it refuses it, the
// service is not reloaded (it keeps the configuration it loaded before); only
// a passed check reloads it. It returns the reload's error (or activate's,
// for a RestoreReload file), which leaves the restore unconfirmed.
func (f ManagedSiteFile) restoreService(result *transport.SiteFileResult, before string, validate, activate func() error) error {
	reload := activate
	if f.RestoreReload != nil {
		if activate != nil {
			if err := activate(); err != nil {
				result.Service = transport.SiteFileServiceReloadFailed
				return err
			}
		}
		reload = f.RestoreReload
	}
	if reload == nil {
		return nil
	}
	if before == transport.SiteFileServiceActiveFalse {
		result.Service = transport.SiteFileServiceNotRunning
		return nil
	}
	check := f.RestoreCheck
	if check == nil {
		check = validate
	}
	if check != nil {
		if err := check(); err != nil {
			result.Service = transport.SiteFileServiceNotReloaded
			if errors.Is(err, ErrServiceCheckUnavailable) {
				result.ServiceReason = transport.SiteFileServiceReasonCheckUnavailable
			} else {
				result.ServiceReason = transport.SiteFileServiceReasonConfigRefusedElsewhere
				result.ServiceCheck = SiteFileCheckLine(err)
			}
			return nil
		}
	}
	if err := reload(); err != nil {
		result.Service = transport.SiteFileServiceReloadFailed
		return err
	}
	result.Service = transport.SiteFileServiceReloaded
	return nil
}

// serviceActive reads ServiceActive, "unknown" without one.
func (f ManagedSiteFile) serviceActive() string {
	if f.ServiceActive == nil {
		return transport.SiteFileServiceActiveUnknown
	}
	return f.ServiceActive()
}

// verifyRestoredSiteFile reads the put-back file again: it must be the
// previous bytes (or absent, when there was none).
func verifyRestoredSiteFile(path string, inspected siteFileInspection) error {
	if !inspected.exists {
		if _, err := os.Lstat(path); err == nil {
			return fmt.Errorf("%s is present after the put-back", path)
		}
		return nil
	}
	current, err := readManagedConfig(path)
	if err != nil {
		return fmt.Errorf("read %s after the put-back: %w", path, err)
	}
	if !bytes.Equal(current, inspected.content) {
		return fmt.Errorf("%s is not the previous bytes after the put-back", path)
	}
	return nil
}

func (f ManagedSiteFile) sealed() []byte {
	return []byte(SealManagedTextWith(f.HeaderPrefix, f.Body))
}

func (f ManagedSiteFile) inspect() siteFileInspection {
	return inspectSiteFileWith(f.Path, f.HeaderPrefix, f.Legacy, f.RecordedSHA256)
}

func (f ManagedSiteFile) result(inspected siteFileInspection) transport.SiteFileResult {
	return transport.SiteFileResult{
		Kind:         f.Kind,
		Path:         f.Path,
		State:        inspected.state,
		Reason:       inspected.reason,
		Detail:       inspected.detail,
		AdoptedFrom:  inspected.adoptedFrom,
		RenderSHA256: sha256Hex([]byte(f.Body)),
		FileSHA256:   inspected.fileSHA,
		IncludeDir:   f.IncludeDir,
	}
}

// SiteFileHeldError is an operation on a pool the render rule did not let
// write. Its text starts with SiteFileHeldErrorPrefix and names the kind,
// state and outcome as tokens, so a Panel that only receives the RPC error's
// text (the older pool RPCs) still answers a typed refusal.
type SiteFileHeldError struct {
	File transport.SiteFileResult
}

// SiteFileHeldErrorPrefix starts SiteFileHeldError's text.
const SiteFileHeldErrorPrefix = "site_file_held"

func (e *SiteFileHeldError) Error() string {
	return fmt.Sprintf("%s kind=%s state=%s outcome=%s reason=%s: %s was not changed",
		SiteFileHeldErrorPrefix, e.File.Kind, e.File.State, e.File.Outcome, e.File.Reason, e.File.Path)
}

// ParseSiteFileHeldError reads SiteFileHeldError's tokens back from its text.
func ParseSiteFileHeldError(text string) (transport.SiteFileResult, bool) {
	text = strings.TrimSpace(text)
	if !strings.HasPrefix(text, SiteFileHeldErrorPrefix+" ") {
		return transport.SiteFileResult{}, false
	}
	head, _, _ := strings.Cut(text[len(SiteFileHeldErrorPrefix)+1:], ":")
	var file transport.SiteFileResult
	for _, field := range strings.Fields(head) {
		key, value, ok := strings.Cut(field, "=")
		if !ok {
			continue
		}
		switch key {
		case "kind":
			file.Kind = value
		case "state":
			file.State = value
		case "outcome":
			file.Outcome = value
		case "reason":
			file.Reason = value
		}
	}
	if file.Kind == "" || file.Outcome == "" {
		return transport.SiteFileResult{}, false
	}
	return file, true
}

// SiteFileApplied says whether an outcome left the Panel's text in place.
func SiteFileApplied(outcome string) bool {
	switch outcome {
	case transport.SiteFileOutcomeWritten, transport.SiteFileOutcomeUnchanged,
		transport.SiteFileOutcomeRecreated, transport.SiteFileOutcomeTaken:
		return true
	}
	return false
}

// ApplyManagedSiteFile classifies the file and writes only what the render
// rule allows:
//   - CelikPanel's unchanged text: replaced; identical bytes are left and
//     nothing is validated or activated;
//   - absent: written only on create and recreate, otherwise "missing";
//   - owner-edited, foreign, unknown origin: kept, with the Panel's text in
//     <file>.celikpanel-pending, except "take" bound to the digests the owner
//     was shown, which keeps a dated copy first;
//   - unreadable (a symlink, not a regular file, too large, not read): refused.
//
// After a write, validate (the service's own check) and activate (its reload)
// run; when either fails, the previous bytes (or no file) are put back with
// their mode and owner and read back; the service's check then runs on the
// put-back configuration and only a passed check reloads it (restoreService;
// set12 cell RP1: a reload after a refused check left PHP-FPM failed). A
// service that was not running before is not reloaded. A refused replacement (an
// immutable file) keeps the Panel's text in the pending file too.
//
// ApplyManagedSiteFile dosyayı sınıflandırır ve yalnız kuralın izin verdiğini
// yazar; doğrulama ya da etkinleştirme başarısız olursa önceki baytları geri
// koyar.
func ApplyManagedSiteFile(f ManagedSiteFile, validate, activate func() error) (transport.SiteFileResult, error) {
	sealed := f.sealed()
	inspected := f.inspect()
	result := f.result(inspected)
	trigger := normalizedSiteFileTrigger(f.Trigger)
	outcome := transport.SiteFileOutcomeWritten
	backup := false
	switch inspected.state {
	case transport.SiteFileManagedUnchanged:
		if bytes.Equal(inspected.content, sealed) {
			result.Outcome = transport.SiteFileOutcomeUnchanged
			result.WrittenSHA256 = result.RenderSHA256
			removeStalePending(f.Path)
			return result, nil
		}
		if trigger == transport.SiteFileTriggerTake {
			outcome = transport.SiteFileOutcomeTaken
		}
	case transport.SiteFileAbsent:
		switch trigger {
		case transport.SiteFileTriggerCreate:
		case transport.SiteFileTriggerRecreate:
			outcome = transport.SiteFileOutcomeRecreated
		default:
			result.Outcome = transport.SiteFileOutcomeMissing
			return result, nil
		}
	case transport.SiteFileOwnerEdited, transport.SiteFileForeign, transport.SiteFileUnknownOrigin:
		if trigger != transport.SiteFileTriggerTake {
			result.Outcome = transport.SiteFileOutcomeKept
			holdPendingSiteFile(&result, f.Path, sealed)
			return result, nil
		}
		if f.ExpectedFileSHA256 == "" || f.ExpectedFileSHA256 != inspected.fileSHA ||
			(f.ExpectedRenderSHA256 != "" && f.ExpectedRenderSHA256 != result.RenderSHA256) {
			result.Outcome = transport.SiteFileOutcomeRefused
			result.Reason = transport.SiteFileReasonChanged
			return result, nil
		}
		outcome = transport.SiteFileOutcomeTaken
		backup = true
	default: // unreadable
		result.Outcome = transport.SiteFileOutcomeRefused
		return result, nil
	}

	if backup {
		if refuseProtectedTake(&result, f.Path) {
			if _, _, pendingErr := writePendingSiteFile(f.Path, sealed); pendingErr == nil {
				result.PendingPath, result.PendingSHA256 = existingPending(f.Path)
			}
			return result, nil
		}
		name, err := writeSiteFileBackup(f.Path, inspected)
		if err != nil {
			result.Outcome = transport.SiteFileOutcomeRefused
			result.Reason = transport.SiteFileReasonWriteRefused
			result.Detail = boundedSiteFileDetail("keep a copy of the file: " + err.Error())
			return result, nil
		}
		result.BackupPath = name
	}
	// Whether the service ran before this write decides what follows a
	// put-back (a service that was not running is not reloaded or started).
	before := f.serviceActive()
	if err := writeManagedSiteFileWithMode(f.Path, sealed, inspected, f.newFileMode(), rootGroupFileOwnership(f.NewGroupID)); err != nil {
		result.Outcome = transport.SiteFileOutcomeRefused
		if errors.Is(err, errSiteFileChanged) {
			result.Reason = transport.SiteFileReasonChanged
			return result, nil
		}
		result.Reason = transport.SiteFileReasonWriteRefused
		result.Detail = boundedSiteFileDetail(err.Error())
		result.SystemError = siteFileErrnoName(err)
		var measuredError string
		result.Protection, measuredError = siteFileProtectionOf(f.Path)
		if result.SystemError == "" {
			result.SystemError = measuredError
		}
		dropRefusedTakeBackup(&result)
		if _, _, pendingErr := writePendingSiteFile(f.Path, sealed); pendingErr == nil {
			result.PendingPath, result.PendingSHA256 = existingPending(f.Path)
		}
		return result, nil
	}
	fail := func(reason string, cause error) (transport.SiteFileResult, error) {
		restoreErr := restoreManagedSiteFile(f.Path, inspected)
		if restoreErr == nil {
			restoreErr = verifyRestoredSiteFile(f.Path, inspected)
		}
		result.Outcome = transport.SiteFileOutcomeFailed
		result.Reason = reason
		result.Detail = boundedSiteFileDetail(cause.Error())
		var activateErr error
		if restoreErr != nil {
			// The previous file is not known to be back: the reload runs as
			// it always did; the restore stays unconfirmed.
			if activate != nil {
				activateErr = activate()
			}
		} else {
			activateErr = f.restoreService(&result, before, validate, activate)
		}
		if f.ServiceActive != nil {
			result.ServiceActive = f.ServiceActive()
		}
		if restoreErr != nil || activateErr != nil {
			result.Restore = transport.SiteFileRestoreUnconfirmed
			return result, fmt.Errorf("%w; rollback incomplete: %v", cause, errors.Join(restoreErr, activateErr))
		}
		result.Restore = transport.SiteFileRestoreConfirmed
		return result, nil
	}
	if validate != nil {
		if err := validate(); err != nil {
			return fail(transport.SiteFileReasonConfigRefused, err)
		}
	}
	if activate != nil {
		if err := activate(); err != nil {
			return fail(transport.SiteFileReasonReloadFailed, err)
		}
	}
	result.Outcome = outcome
	result.WrittenSHA256 = result.RenderSHA256
	result.FileSHA256 = sha256Hex(sealed)
	result.Reloaded = activate != nil
	removeStalePending(f.Path)
	return result, nil
}

// holdPendingSiteFile writes the Panel's text beside a kept file.
func holdPendingSiteFile(result *transport.SiteFileResult, path string, sealed []byte) {
	pendingPath, pendingSHA, err := writePendingSiteFile(path, sealed)
	if err != nil {
		result.Reason = transport.SiteFileReasonPendingNotSet
		result.Detail = boundedSiteFileDetail(err.Error())
		return
	}
	result.PendingPath, result.PendingSHA256 = pendingPath, pendingSHA
}

// restoreManagedSiteFile puts back exactly what was there: the previous bytes
// with their mode and owner, or no file.
func restoreManagedSiteFile(path string, inspected siteFileInspection) error {
	if inspected.exists {
		return atomicWriteSiteFile(path, inspected.content, inspected.mode, inspected.ownership)
	}
	if info, err := os.Lstat(path); err == nil && info.Mode().IsRegular() {
		return os.Remove(path)
	}
	return nil
}

// InspectManagedSiteFile classifies the file and computes the difference
// between it and the Panel's text. It writes nothing.
func InspectManagedSiteFile(f ManagedSiteFile) (transport.SiteFileResult, string, bool) {
	inspected := f.inspect()
	result := f.result(inspected)
	result.Outcome = transport.SiteFileOutcomeInspected
	if inspected.state == transport.SiteFileManagedUnchanged && inspected.adoptedFrom == "" {
		if declared, _, ok := splitManagedHeaderWith(f.HeaderPrefix, inspected.content); ok {
			result.WrittenSHA256 = declared
		}
	}
	if inspected.exists && inspected.state != transport.SiteFileUnreadable {
		result.Protection, result.SystemError = siteFileProtectionOf(f.Path)
	}
	result.PendingPath, result.PendingSHA256 = existingPending(f.Path)
	sealed := f.sealed()
	if !inspected.exists || inspected.state == transport.SiteFileUnreadable || bytes.Equal(inspected.content, sealed) {
		return result, "", false
	}
	diff, truncated := UnifiedSiteFileDiff(
		f.Path+" (on this server)", "CelikPanel's text",
		stripManagedHeaderWith(f.HeaderPrefix, inspected.content), stripManagedHeaderWith(f.HeaderPrefix, sealed),
	)
	return result, diff, truncated
}

// refuseProtectedTake measures, before "take CelikPanel's" makes the dated
// copy of the owner's file, whether the replacement would be refused (an
// immutable or append-only file or directory, a read-only file system;
// set11 cell B4, 2026-10-11). When it would, the take is refused with
// nothing written: no dated copy is left beside a file that stays the
// owner's. A protection that cannot be measured does not refuse; the write
// then decides, and dropRefusedTakeBackup removes the copy.
func refuseProtectedTake(result *transport.SiteFileResult, path string) bool {
	protection, systemError := siteFileProtectionOf(path)
	if protection == "" || protection == transport.SiteFileProtectionNone {
		return false
	}
	result.Outcome = transport.SiteFileOutcomeRefused
	result.Reason = transport.SiteFileReasonWriteRefused
	result.Detail = boundedSiteFileDetail("not attempted: the file is protected (" + protection + ")")
	result.Protection, result.SystemError = protection, systemError
	return true
}

// dropRefusedTakeBackup removes the dated copy a take made when the
// replacement was then refused (a protection set after the measurement):
// the owner's file was not replaced, so the copy only repeats it. A copy
// that cannot be removed stays named in the result.
func dropRefusedTakeBackup(result *transport.SiteFileResult) {
	if result.BackupPath == "" {
		return
	}
	if err := os.Remove(result.BackupPath); err == nil || errors.Is(err, os.ErrNotExist) {
		result.BackupPath = ""
	}
}

// BackupUnlessManaged keeps a dated copy of a file that is about to be removed
// (the site is deleted, the application type changed) when it is not
// CelikPanel's unchanged text. It returns the copy's path ("" when none was
// needed). An unreadable file is not copied; its removal decides on its own.
func BackupUnlessManaged(path, headerPrefix string, legacy func() ([]LegacyVhostRender, error)) (string, error) {
	inspected := inspectSiteFileWith(path, headerPrefix, legacy, "")
	if !inspected.exists || inspected.state == transport.SiteFileUnreadable ||
		inspected.state == transport.SiteFileManagedUnchanged {
		return "", nil
	}
	return writeSiteFileBackup(path, inspected)
}

// RemoveSiteFilePending removes the Panel's pending file of a removed file.
func RemoveSiteFilePending(path string) {
	removeStalePending(path)
}

// HeldPendingBody returns the body of the Panel's pending text beside path
// when its header verifies (it is the Panel's own held text), "" otherwise.
func HeldPendingBody(path, headerPrefix string) (string, bool) {
	pending := path + SiteFilePendingSuffix
	info, err := os.Lstat(pending)
	if err != nil || !info.Mode().IsRegular() || info.Size() > maxManagedSiteFileBytes {
		return "", false
	}
	content, err := readManagedConfig(pending)
	if err != nil {
		return "", false
	}
	declared, body, ok := splitManagedHeaderWith(headerPrefix, content)
	if !ok || sha256Hex(body) != declared {
		return "", false
	}
	return string(body), true
}

// newFileMode is the mode of the file when CelikPanel creates it: a PHP-FPM
// pool is 0640 (20 Nov 2026: site accounts do not read other sites' pools;
// PHP-FPM's master reads it as root); a systemd unit and the sandbox's files
// stay 0644 (systemd tells every local user a unit's settings anyway).
//
// A site's task files (S4 R2b: its task file, command files and settings,
// kinds starting with "site_task") are 0640 too: they hold the site's own
// commands, which a crontab keeps from every other account.
//
// R4a fix round: the reach table's file (kind "sandbox_reach") is 0600: it
// names every site's account and its programs' ports; root loads it.
func (f ManagedSiteFile) newFileMode() os.FileMode {
	if f.Kind == "sandbox_reach" {
		return 0o600
	}
	if f.Kind == transport.SiteFileKindPHPPool || strings.HasPrefix(f.Kind, "site_task") {
		return managedSiteFileNewMode
	}
	return 0o644
}
