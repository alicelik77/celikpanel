package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/alicelik/celikpanel/internal/sandboxbind"
	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/sitesandbox"
	"github.com/alicelik/celikpanel/internal/transport"
)

// A site's own PHP service, written by the Agent (R3a, 2 Dec 2026; R3 design
// addendum §2.2 A, §5.2; docs/SITE-SANDBOX.md "The PHP service").
//
// One recoverable operation for one site (D-024, D-025):
//
//  1. preconditions, nothing changed: the host holds a site's limits, its
//     systemd version is known and allows the sandbox, the version's FPM
//     program is there, the account is the site's (its home is the site home),
//     the helper and the SMTP table are in place and the helper accepts the
//     site home (the same checks a program's unit gets: fail closed), the
//     site's limits file is there;
//  2. the sessions folder <home>/.php/sessions, made by the site's account
//     itself (never by root in a folder the account owns);
//  3. the configuration /etc/celikpanel-php/<id>.conf (D-031: sealed, atomic,
//     root:<site group> 0640, an owner's change kept), checked with the FPM
//     program's own -t run as the account;
//  4. the unit /etc/systemd/system/celikphp-<id>.service (D-031, 0644);
//  5. daemon-reload, enable, start (its bind unit starts with it);
//  6. proof: what systemd loaded matches the profile and its cgroup is in the
//     SMTP set, and the FPM ping through the socket answers "pong".
//
// Only then may a vhost name the socket: the caller writes the vhost after
// this returns. Any failure after step 2 undoes what this operation wrote
// (perSitePHPUndo): stopped, disabled, its files removed only while they are
// still the bytes it wrote, daemon-reload, ledger rows gone. An owner's file
// in the way is never replaced: the operation stops before anything else.
//
// Sitenin kendi PHP hizmeti tek bir geri alınabilir işlemle kurulur; soket
// ancak hizmet yanıt verdikten sonra web sunucusuna verilir.

// Ledger kinds of a site's own PHP service's files (the Agent's sandbox
// ledger). The Panel's managed site files ledger records the configuration as
// the site's php_pool row (its path is the per-site one, as R3-0 reads it).
const (
	perSitePHPUnitLedgerKind   = "php_service_unit"
	perSitePHPConfigLedgerKind = "php_service_config"
)

// Codes of a refused or failed write of a site's own PHP service (the
// Panel words them; D-024).
const (
	// PerSitePHPHostCannot: this host cannot hold a site's limits at all (no
	// unified cgroup hierarchy or one of its memory, pids, cpu controllers;
	// or a development Agent). A new PHP site there keeps the shared form, as
	// every site has had (CreateSite); it is the host's lasting state, which
	// the site limits page already names.
	PerSitePHPHostCannot = "php_service_host"
	// PerSitePHPHostUnknown: the systemd version could not be read just now.
	// A new PHP site is refused (fail closed, try again), never given the
	// shared form on a host that may well hold its own service.
	PerSitePHPHostUnknown   = "php_service_host_unknown"
	PerSitePHPProgramAbsent = "php_service_program_missing"
	PerSitePHPAccount       = "php_service_account"
	PerSitePHPPrepare       = "php_service_prepare"
	PerSitePHPFileKept      = "php_service_file_kept"
	PerSitePHPConfigRefused = "php_service_config_refused"
	PerSitePHPNotStarted    = "php_service_not_started"
	PerSitePHPProofFailed   = "php_service_proof_failed"
	PerSitePHPPingFailed    = "php_service_ping_failed"
	// PerSitePHPSocketUnsafe (R3a fix round, A-B1): the socket folder is not
	// root's with the master's own socket in it, so nothing connected to it.
	PerSitePHPSocketUnsafe = "php_service_socket_unsafe"
	// PerSitePHPIdentity (R3a third fix round, MINOR-2): the site number's
	// unit file is already on the server and runs another account or binds
	// another home, so nothing was written or started (the code a change of
	// an existing service has answered with since M-2).
	PerSitePHPIdentity = transport.SiteFileReasonPerSitePHPIdentity
	// PerSitePHPStepRefused (R4c6, N3): the server refused to run a step as
	// the site's account (the sessions folder, PHP-FPM's own check of the
	// configuration) before anything ran; the detail is the step's whole
	// line, the administrator's to correct.
	PerSitePHPStepRefused = "php_service_step_refused"
)

// perSitePHPStepRefusal is the error of a site's PHP service whose step as
// the site's account was refused (R4c6, N3), or nil for any other error.
func perSitePHPStepRefusal(err error) *perSitePHPError {
	refusal, ok := siteAccountRefusalOf(err)
	if !ok {
		return nil
	}
	return &perSitePHPError{Code: PerSitePHPStepRefused, Detail: refusal.Error(), Undone: true}
}

// perSitePHPError is a refusal or failure with its code; Undone says the
// operation's own writes were taken back (false: something may be left, the
// detail says what).
type perSitePHPError struct {
	Code   string
	Detail string
	Undone bool
}

func (e *perSitePHPError) Error() string { return e.Code + ": " + e.Detail }

// perSitePHPRequest is one site's own PHP service to write.
type perSitePHPRequest struct {
	SiteID   int
	Username string
	Version  string
	Home     string
	Limits   transport.SitePHPLimits
	Slice    *transport.SiteSlice
	// KeepOwnerFiles (R3a fix round, L-S2): the same version applied again
	// to a site whose service is there. A file the owner changed is kept
	// (D-031) and the service is started from it and proven to answer,
	// instead of the whole operation being refused. A site's creation never
	// sets it: a file in the way of a new site is refused.
	KeepOwnerFiles bool
}

// perSitePHPOutcome is what a write that succeeded left (R3a fix round,
// L-S2): the files of the owner's it kept, and why the sandbox proof could
// not confirm the site's limits on a service that runs from such a file (it
// is then not stopped: the server is the owner's).
type perSitePHPOutcome struct {
	Kept              []string
	LimitsUnconfirmed string
	// DropIn (R3a third fix round, S4): the owner's drop-ins of the unit
	// (fourth fix round, minor 4: systemd's DropInPaths, joined; also in
	// Kept), when the sandbox proof could not confirm the site's limits with
	// them; "" otherwise.
	DropIn string
	// Restarted (R3a third fix round, S3 and SF-2): the service ran, but its
	// published socket failed the check every root reader makes (missing, or
	// not this service's), so it was restarted once and checked again; the
	// check's reason. "" when it was not restarted for that.
	Restarted string
	// OwnerLinks (R3a fifth fix round, SF-a): the links the server's owner
	// had added by hand that could not be put back after the enable, with
	// the command the owner runs; "" when none.
	OwnerLinks string
}

// Seams (tests replace them).
var (
	perSitePHPCaps           = func(ctx context.Context) sitesandbox.Caps { return sandboxCaps(ctx) }
	perSitePHPProgramPresent = func(program string) bool {
		info, err := os.Stat(program)
		return err == nil && info.Mode().IsRegular() && info.Mode().Perm()&0o111 != 0
	}
	perSitePHPPrepareSandbox = func(caps sitesandbox.Caps) error {
		if err := ensureSandboxHelper(); err != nil {
			return fmt.Errorf("the sandbox helper: %v", err)
		}
		if err := ensureSandboxEgress(caps); err != nil {
			return fmt.Errorf("the SMTP block: %v", err)
		}
		return nil
	}
	perSitePHPEnsureSlice = ensureSiteSliceStrict
	perSitePHPSessions    = func(account serviceAppAccount) error {
		_, err := runServiceAppAsUser(account, nil, `umask 077 && mkdir -p -- "$1/.php/sessions"`, account.Home)
		return err
	}
	perSitePHPConfigTest = func(account serviceAppAccount, program, config string) error {
		_, err := runServiceAppAsUser(account, nil, `exec "$1" -t -y "$2"`, program, config)
		return err
	}
	perSitePHPProve = func(ctx context.Context, profile sitesandbox.Profile, caps sitesandbox.Caps) sitesandbox.ProofResult {
		return sandboxProof(ctx, profile.Unit, profile, caps, nil)
	}
	perSitePHPPingSocket = fastCGIPing
	// perSitePHPSocketCheck is every root reader's check before it connects
	// (R3a fix round, A-B1).
	perSitePHPSocketCheck = func(siteID, uid int) error {
		if uid < 1 {
			return errors.New("the site's account is unknown")
		}
		return sandboxbind.CheckPHPSocket(perSitePHPRuntimeRoot, siteID, uint32(uid))
	}
	// perSitePHPSettle bounds the wait for a started service to answer.
	perSitePHPSettle = 15 * time.Second
	// perSitePHPRuntimeRoot holds the services' socket folders (root's
	// <id> with the published <id>/php.sock and the account's listening
	// folder <id>/fpm, both made by the unit's root prepare step; a test
	// seam).
	perSitePHPRuntimeRoot = services.PerSitePHPSocketRoot
	// perSitePHPRemoveSocketFolder removes a stopped service's socket folder
	// under a runtime root, by descriptors and within a bound (alpha.157
	// eighth fix round); it says what it left (a test seam).
	perSitePHPRemoveSocketFolder = sandboxbind.RemovePHPSocketFolder
)

// perSitePHPConfigDirOwner is the configuration folder's owner and group:
// root's (a test seam).
var perSitePHPConfigDirOwner = [2]int{0, 0}

// perSitePHPConfigDirMode lets every account pass through the folder to its
// own file (the site's master and its -t check open <id>.conf by name) and
// nobody list it; each file keeps others out by its own mode (root:<site
// group> 0640).
const perSitePHPConfigDirMode = 0o711

// ensurePerSitePHPConfigDir makes /etc/celikpanel-php root:root 0711, or
// repairs the mode and group of a folder that is root's (R3a fix round, L-B1
// and A-M7). The Agent runs with UMask=0027 and Group=celikpanel, so the
// earlier MkdirAll(0755) made it root:celikpanel 0750, which no site account
// can pass: every new PHP site was refused at its -t check. The mode is set
// explicitly, never left to the umask; no link is followed (Lstat, and the
// folder's parent /etc is root's). A folder that is not root's, or not a
// folder, is refused with its reason and nothing is written in it.
func ensurePerSitePHPConfigDir() error {
	dir := services.PerSitePHPConfigDir()
	if err := os.Mkdir(dir, perSitePHPConfigDirMode); err != nil && !errors.Is(err, os.ErrExist) {
		return fmt.Errorf("make %s: %v", dir, err)
	}
	info, err := os.Lstat(dir)
	if err != nil {
		return fmt.Errorf("%s: %v", dir, err)
	}
	uid, gid, _, ok := ownerAndType(info)
	if !info.IsDir() || !ok {
		return fmt.Errorf("%s is not a folder; the administrator moves it aside, then tries again", dir)
	}
	if uid != perSitePHPConfigDirOwner[0] {
		return fmt.Errorf("%s does not belong to root; the administrator gives it back to root (chown root:root %s), then tries again", dir, dir)
	}
	if gid != perSitePHPConfigDirOwner[1] {
		if err := os.Lchown(dir, perSitePHPConfigDirOwner[0], perSitePHPConfigDirOwner[1]); err != nil {
			return fmt.Errorf("give %s to root's group: %v", dir, err)
		}
	}
	if info.Mode().Perm() != perSitePHPConfigDirMode || info.Mode()&(os.ModeSetuid|os.ModeSetgid|os.ModeSticky) != 0 {
		if err := os.Chmod(dir, perSitePHPConfigDirMode); err != nil {
			return fmt.Errorf("set the mode of %s: %v", dir, err)
		}
	}
	return nil
}

// perSitePHPServiceFor is the render input of a request on this host.
func perSitePHPServiceFor(req perSitePHPRequest, account serviceAppAccount, caps sitesandbox.Caps) services.PerSitePHPService {
	return services.PerSitePHPService{SiteID: req.SiteID, Version: req.Version, User: account.Name, Group: account.Group, Home: account.Home, Caps: caps}
}

// perSitePHPHostRefusal says why this host cannot give a site its own PHP
// service ("" when it can); it reads only. A host that cannot is refused
// before anything changes; the caller decides what that means (a new site
// keeps the shared form there, CreateSite).
func perSitePHPHostRefusal(ctx context.Context, version string) (string, string) {
	if systemdUserMode {
		return PerSitePHPHostCannot, "a development Agent runs user units"
	}
	if why := siteSliceHostSupport(); why != "" {
		return PerSitePHPHostCannot, "this server cannot hold a site's limits (" + why + ")"
	}
	caps := perSitePHPCaps(ctx)
	if caps.SystemdVersion == 0 {
		return PerSitePHPHostUnknown, "the systemd version of this server could not be read"
	}
	if err := services.ValidatePHPVersion(version); err != nil {
		return PerSitePHPHostCannot, err.Error()
	}
	if program := services.PerSitePHPProgramPath(version); !perSitePHPProgramPresent(program) {
		return PerSitePHPProgramAbsent, program + " is not on this server"
	}
	return "", ""
}

// perSitePHPUnitFile is the unit's file on this host.
func perSitePHPUnitFile(siteID int) string {
	return filepath.Join(perSitePHPUnitDir, services.PerSitePHPUnit(siteID))
}

// writePerSitePHPService is the operation (steps 1-6). On success the site's
// service runs and answers on its socket; on any error nothing this call
// wrote is left (the error says so when the undo could not finish).
func writePerSitePHPService(ctx context.Context, req perSitePHPRequest) error {
	_, err := writePerSitePHPServiceKeeping(ctx, req)
	return err
}

// createPerSitePHPService is a new site's own PHP service: the creation's
// entry (CreateSite, through siteLifecycleOps.writePerSitePHP). R3a sixth fix
// round (SF-1): it holds the security emergency lock's mutex for the whole
// write (the writer enables and starts the service), so a lock of the
// version cannot run between the creation's checks and that start; a version
// the lock holds is refused under it before anything is prepared or written
// (Undone: the creation's rollback removes what the creation made before).
func createPerSitePHPService(req perSitePHPRequest) error {
	defer lockEmergencyForSitePHP()()
	// R3a sixth fix round (SF-3): the deadline starts once the mutex is held.
	ctx, cancel := perSitePHPDeadline()
	defer cancel()
	if code, why := perSitePHPLockedVersionRefusal(req.Version); code != "" {
		detail := why + ", so the new site's own PHP service was not written or started; nothing of it was made"
		log.Printf("site %d: its own PHP service was refused at creation: %s", req.SiteID, detail)
		return &perSitePHPError{Code: code, Detail: boundedDetail(detail, nil), Undone: true}
	}
	return writePerSitePHPService(ctx, req)
}

// writePerSitePHPServiceKeeping is the operation with what it left (R3a fix
// round). It reads the unit's active and enabled states before it acts and
// its undo takes back only what this call did (L-S1): it stops only what it
// started, disables only what it enabled, removes only the files it created
// and puts back the bytes of a file it replaced; the error then says the
// state the service was left in. A service it starts has its failed state
// and start count cleared first (L-M7: Apply after the start limit). A
// service that ran before and whose configuration this call changed is
// reloaded, gracefully (L-M5); an unchanged one reloads nothing. With
// KeepOwnerFiles an owner's file is kept and used (L-S2).
func writePerSitePHPServiceKeeping(ctx context.Context, req perSitePHPRequest) (perSitePHPOutcome, error) {
	var outcome perSitePHPOutcome
	if code, why := perSitePHPHostRefusal(ctx, req.Version); code != "" {
		return outcome, &perSitePHPError{Code: code, Detail: why, Undone: true}
	}
	caps := perSitePHPCaps(ctx)
	account, err := serviceAppLookupAccountByName(req.Username, req.Home)
	if err != nil {
		return outcome, &perSitePHPError{Code: PerSitePHPAccount, Detail: err.Error(), Undone: true}
	}
	// R3a third fix round (MINOR-2): a unit file already there for this site
	// number (a panel database restored beside units left on the server) must
	// run this account and bind this home, as for every change of an existing
	// service (M-2); otherwise nothing is written or started.
	if _, err := os.Lstat(perSitePHPUnitFile(req.SiteID)); err == nil {
		if why := perSitePHPUnitIdentityMismatch(req.SiteID, account); why != "" {
			return outcome, &perSitePHPError{Code: PerSitePHPIdentity, Detail: why, Undone: true}
		}
	}
	service := perSitePHPServiceFor(req, account, caps)
	unitText, err := services.RenderPerSitePHPUnit(service)
	if err != nil {
		return outcome, &perSitePHPError{Code: PerSitePHPHostCannot, Detail: err.Error(), Undone: true}
	}
	if err := perSitePHPPrepareSandbox(caps); err != nil {
		return outcome, &perSitePHPError{Code: PerSitePHPPrepare, Detail: err.Error(), Undone: true}
	}
	if err := ensurePerSitePHPConfigDir(); err != nil {
		return outcome, &perSitePHPError{Code: PerSitePHPPrepare, Detail: err.Error(), Undone: true}
	}
	if code, detail := sandboxFolderRefusal(account.Home, account.UID); code != "" {
		return outcome, &perSitePHPError{Code: code, Detail: detail, Undone: true}
	}
	if req.Slice == nil || req.Slice.SiteID != req.SiteID {
		return outcome, &perSitePHPError{Code: PerSitePHPPrepare, Detail: "the site's limits were not sent with the request", Undone: true}
	}
	if err := perSitePHPEnsureSlice(req.Slice); err != nil {
		return outcome, &perSitePHPError{Code: PerSitePHPPrepare, Detail: "the site's limits file: " + err.Error(), Undone: true}
	}
	if err := perSitePHPSessions(account); err != nil {
		if refused := perSitePHPStepRefusal(err); refused != nil {
			return outcome, refused
		}
		return outcome, &perSitePHPError{Code: PerSitePHPPrepare, Detail: "the sessions folder: " + err.Error(), Undone: true}
	}

	// R3a fix round (L-S1): the service's states before this call acts; the
	// undo takes back only what this call changed.
	unit := services.PerSitePHPUnit(req.SiteID)
	ranBefore := nodeSiteActive(unit) == "active"
	enabledBefore := perSitePHPUnitFileState(unit) == "enabled"
	// R3a second fix round (N-B1): a configuration an earlier build of this
	// release wrote listens at the published path. The new listening folder is
	// made only when the service starts, so a reload cannot take the new
	// file: a running service is restarted once instead.
	earlierSocket := ranBefore && perSitePHPListensEarlier(req.SiteID)
	// R3a third fix round (S3, SF-2): a running service whose published
	// socket fails the check every root reader makes (missing, or not this
	// service's) serves no PHP page: the web server reaches nothing through
	// it. Only a new start publishes the socket again, after the unit's root
	// step has checked it, so Apply restarts such a service (a reload would
	// keep the master as it is) and checks it again. A running service whose
	// socket passes is not restarted: a second press changes nothing. This is
	// a check, never a start: only Apply acts on it, no reading does.
	socketFailed := ""
	if ranBefore {
		if err := perSitePHPSocketCheck(req.SiteID, account.UID); err != nil {
			socketFailed = err.Error()
		}
	}

	written := perSitePHPWritten{wasActive: ranBefore, version: req.Version}
	fail := func(code, detail string) error {
		undoErr := perSitePHPUndo(req.SiteID, written)
		e := &perSitePHPError{Code: code, Detail: detail, Undone: undoErr == nil}
		if undoErr != nil {
			e.Detail += "; what this attempt wrote could not all be taken back: " + undoErr.Error()
		}
		e.Detail += "; " + perSitePHPLeftState(unit)
		return e
	}
	// keep: an owner's file in the way (L-S2: only with KeepOwnerFiles).
	keep := func(result transport.SiteFileResult) bool {
		return req.KeepOwnerFiles && result.Outcome == transport.SiteFileOutcomeKept
	}

	config := services.PerSitePHPConfigFileForService(transport.SitePoolRequest{
		SiteID: req.SiteID, Username: account.Name, PHPVersion: req.Version,
		Operation: transport.SitePoolOperationCreate, PHPLimits: req.Limits,
	}, account.Home, account.GID)
	// R4c6 (N3): a refused run of the check as the site's account is the
	// administrator's prerequisite, kept whole, not the configuration's fault.
	var checkRefused *perSitePHPError
	checkConfig := func() error {
		err := perSitePHPConfigTest(account, services.PerSitePHPProgramPath(req.Version), config.Path)
		if refused := perSitePHPStepRefusal(err); refused != nil {
			checkRefused = refused
		}
		return err
	}
	written.configBefore = perSitePHPPreviousFile(config.Path)
	result, err := services.ApplyManagedSiteFile(config, checkConfig, nil)
	switch {
	case err == nil && services.SiteFileApplied(result.Outcome):
		written.config = result.Outcome != transport.SiteFileOutcomeUnchanged
		written.configSHA = result.FileSHA256
		recordPerSitePHPLedger(config.Path, perSitePHPConfigLedgerKind, result.RenderSHA256)
	case result.Outcome == transport.SiteFileOutcomeFailed && checkRefused != nil:
		return outcome, fail(PerSitePHPStepRefused, checkRefused.Detail)
	case result.Outcome == transport.SiteFileOutcomeFailed:
		return outcome, fail(PerSitePHPConfigRefused, boundedDetail(result.Detail, err))
	case err == nil && keep(result):
		// The owner's configuration is kept and the service runs from it; the
		// version's own check must still accept it (the master would refuse
		// it at its start).
		if err := checkConfig(); err != nil {
			if checkRefused != nil {
				return outcome, fail(PerSitePHPStepRefused, checkRefused.Detail)
			}
			return outcome, fail(PerSitePHPConfigRefused, boundedDetail("the configuration changed on the server: "+err.Error(), nil))
		}
		outcome.Kept = append(outcome.Kept, config.Path)
	default:
		return outcome, fail(PerSitePHPFileKept, perSitePHPKeptDetail(result, err))
	}

	unitFile := perSitePHPUnitFile(req.SiteID)
	written.unitBefore = perSitePHPPreviousFile(unitFile)
	unitResult, err := services.ApplyManagedSiteFile(services.ManagedSiteFile{
		Kind: perSitePHPUnitLedgerKind, Path: unitFile, HeaderPrefix: services.ManagedHeaderPrefixHash, Body: unitText,
		Trigger: transport.SiteFileTriggerCreate, RecordedSHA256: readSandboxLedger()[unitFile].RenderSHA256,
		IncludeDir: unitFile + ".d",
	}, nil, nil)
	switch {
	case err == nil && services.SiteFileApplied(unitResult.Outcome):
		written.unit = unitResult.Outcome != transport.SiteFileOutcomeUnchanged
		written.unitSHA = unitResult.FileSHA256
		recordPerSitePHPLedger(unitFile, perSitePHPUnitLedgerKind, unitResult.RenderSHA256)
	case err == nil && keep(unitResult):
		outcome.Kept = append(outcome.Kept, unitFile)
	default:
		return outcome, fail(PerSitePHPFileKept, perSitePHPKeptDetail(unitResult, err))
	}

	// R3a fourth fix round (SF-1): a version switch cut short can leave this
	// unit's link in an earlier version's shared service's .wants folder, which
	// enable never removes (that version's start would start this service too).
	// Only that link of CelikPanel's own is removed; every other link to the
	// unit (an owner's add-wants, a link in another target) is the owner's and
	// stays. Never reenable: its disable removes every link to the unit.
	removePerSitePHPStaleVersionLinks(req.SiteID, req.Version)
	if out, err := appUnitSystemctl(systemctlArgs("daemon-reload")...); err != nil {
		return outcome, fail(PerSitePHPNotStarted, "systemctl daemon-reload: "+strings.TrimSpace(string(out)))
	}
	if !ranBefore {
		// L-M7: a service stopped by its start limit (or failed) starts
		// again at Apply; its failed state and start count are cleared first.
		// The unit's limit itself stays.
		_, _ = appUnitSystemctl(systemctlArgs("reset-failed", unit)...)
	}
	// Then enable (the unit's own [Install] links; nothing else is touched)
	// and start (a running service is left as it runs).
	written.enabled = !enabledBefore
	if out, err := appUnitSystemctl(systemctlArgs("enable", unit)...); err != nil {
		return outcome, fail(PerSitePHPNotStarted, "systemctl enable "+unit+": "+strings.TrimSpace(string(out)))
	}
	// R3a fifth fix round (SF-a): the links its server's owner had added by
	// hand, recorded before an earlier disable (the emergency's lock, a
	// switch put back), are put back after this enable; systemd reads them
	// at one daemon-reload (none follows on this path). A link that cannot
	// be put back is named in the answer and the journal.
	if made, note := perSitePHPPutBackOwnerLinks(req.SiteID); made || note != "" {
		outcome.OwnerLinks = note
		if made {
			if out, err := appUnitSystemctl(systemctlArgs("daemon-reload")...); err != nil {
				outcome.OwnerLinks = joinNotes(note, "systemctl daemon-reload after the server owner's links were put back: "+strings.TrimSpace(string(out)))
			}
		}
	}
	written.started = !ranBefore
	if out, err := appUnitSystemctl(systemctlArgs("start", unit)...); err != nil {
		if perSitePHPSocketStepRefused(unit) {
			return outcome, fail(PerSitePHPSocketUnsafe, perSitePHPSocketStepRefusedDetail(unit))
		}
		return outcome, fail(PerSitePHPNotStarted, "systemctl start "+unit+": "+strings.TrimSpace(string(out))+
			" (journalctl -u "+strings.TrimSuffix(unit, ".service")+" says why)")
	}
	switch {
	case ranBefore && (socketFailed != "" || (written.config && earlierSocket)):
		// S3: a running service whose socket failed the check, and (N-B1) one
		// whose changed configuration moves its socket, restarts once.
		written.reloaded = written.config
		resetPerSitePHPStartCount(unit) // S1
		if out, err := appUnitSystemctl(systemctlArgs("restart", unit)...); err != nil {
			if perSitePHPSocketStepRefused(unit) {
				return outcome, fail(PerSitePHPSocketUnsafe, perSitePHPSocketStepRefusedDetail(unit))
			}
			return outcome, fail(PerSitePHPNotStarted, "systemctl restart "+unit+": "+strings.TrimSpace(string(out))+
				" (journalctl -u "+strings.TrimSuffix(unit, ".service")+" says why)")
		}
		if socketFailed != "" {
			outcome.Restarted = boundedDetail(socketFailed, nil)
			log.Printf("site %d: its own PHP service ran, but the socket the web server uses failed the check (%s); Apply restarted it once and checks it again", req.SiteID, outcome.Restarted)
		}
	case ranBefore && written.config:
		// L-M5: a running service whose configuration this call changed
		// takes it by a graceful reload; nothing changed, nothing reloads.
		written.reloaded = true
		if err := reloadPerSitePHPService(req.SiteID); err != nil {
			return outcome, fail(PerSitePHPNotStarted, err.Error())
		}
	}
	if proof := perSitePHPProve(ctx, service.Profile(), caps); !proof.OK {
		// R3a third fix round (S4): the owner's drop-ins of the unit are the
		// owner's files like an edited unit: on Apply the service runs with
		// them and is not stopped for them; the answer names them. Fourth fix
		// round (minor 4): systemd's own list of them (DropInPaths), wherever
		// they are; an empty folder is nothing.
		if dropIns := perSitePHPOwnerDropIns(unit); len(dropIns) > 0 && req.KeepOwnerFiles {
			outcome.Kept = append(outcome.Kept, dropIns...)
			outcome.DropIn = strings.Join(dropIns, ", ")
		}
		if len(outcome.Kept) == 0 {
			return outcome, fail(PerSitePHPProofFailed, proof.Code+": "+proof.Detail)
		}
		// L-S2: a service that runs from the owner's own file is not stopped
		// for it (the server is the owner's); the answer and the log say
		// that its limits are not confirmed.
		outcome.LimitsUnconfirmed = boundedDetail(proof.Code+": "+proof.Detail, nil)
		log.Printf("site %d: its own PHP service runs from a file changed on the server, or with the owner's settings beside it (%s); the site's limits and protection could not be confirmed in it (%s); it was not stopped", req.SiteID, strings.Join(outcome.Kept, ", "), outcome.LimitsUnconfirmed)
	}
	if err := perSitePHPAnswers(req.SiteID, account.UID); err != nil {
		var unsafe *perSitePHPError
		if errors.As(err, &unsafe) {
			return outcome, fail(unsafe.Code, unsafe.Detail)
		}
		return outcome, fail(PerSitePHPPingFailed, err.Error())
	}
	if len(outcome.Kept) > 0 {
		log.Printf("site %d: its own PHP service was applied again with the file(s) changed on the server kept: %s", req.SiteID, strings.Join(outcome.Kept, ", "))
	}
	return outcome, nil
}

// perSitePHPSocketStepRefused says whether the unit's last socket step
// (ExecStartPost=+… php-socket-lock) exited with the step's own refusal
// status (R3a third fix round, M6): it found something in the service's
// socket folder that is not the service's own socket, or a folder above it
// that only root changes not as it must be (fourth fix round, minor 2: only
// those), and published nothing.
// One systemctl show of the unit's result, read after a start or restart
// failed; nothing else is read or changed. An unreadable result is no
// refusal (the start's own failure stands).
func perSitePHPSocketStepRefused(unit string) bool {
	out, err := appUnitSystemctl(systemctlArgs("show", unit, "--property=ExecStartPost")...)
	if err != nil {
		return false
	}
	status, ok := perSitePHPStepStatus(string(out), "php-socket-lock")
	return ok && status == sandboxbind.PHPSocketRefusedStatus
}

// perSitePHPStepStatus finds, in systemctl show's Exec property, the entry
// whose argv holds `step` and returns its exit status when it exited
// ("code=exited ; status=N"); ok is false otherwise (not run yet, still
// running, killed by a signal, or absent).
func perSitePHPStepStatus(show, step string) (int, bool) {
	for _, entry := range strings.Split(show, "{") {
		entry, _, _ = strings.Cut(entry, "}")
		if !strings.Contains(entry, "argv[]=") || !strings.Contains(entry, " "+step+" ") {
			continue
		}
		fields := map[string]string{}
		for _, field := range strings.Split(entry, ";") {
			if key, value, found := strings.Cut(strings.TrimSpace(field), "="); found {
				fields[key] = value
			}
		}
		if fields["code"] != "exited" {
			return 0, false
		}
		digits := fields["status"]
		if i := strings.IndexFunc(digits, func(r rune) bool { return r < '0' || r > '9' }); i >= 0 {
			digits = digits[:i]
		}
		status, err := strconv.Atoi(digits)
		return status, err == nil
	}
	return 0, false
}

// perSitePHPSocketStepRefusedDetail is the administrator's line of such a
// refusal (the customer is told only that the server refused, and who acts).
func perSitePHPSocketStepRefusedDetail(unit string) string {
	name := strings.TrimSuffix(unit, ".service")
	return fmt.Sprintf("the root step that publishes the socket of %s refused it (exit status %d): the service's socket folder did not hold only the service's own socket, or a folder above it that only root changes was not as it must be, so nothing was published and the web server reaches no PHP through it; the step's line in journalctl -u %s names what it found", name, sandboxbind.PHPSocketRefusedStatus, name)
}

// perSitePHPOwnerDropIns is the unit's drop-ins as systemd loaded them (R3a
// fourth fix round, minor 4): its DropInPaths, read once by systemctl show
// (the launch the socket step's result is read with). That is every drop-in
// systemd applies, wherever it is (celikphp-<id>.service.d, the prefix folder
// celikphp-.service.d, a top-level service.d, /run/systemd/system,
// /etc/systemd/system.control from systemctl set-property); a folder with
// nothing in it is no drop-in. CelikPanel writes none of them and reads none
// of their text. nil when there are none, or when the list cannot be read
// (then nothing is the owner's: the caller's refusal stands). The one reading
// both Apply and a version switch (perSitePHPTake) use after the sandbox proof
// refused the service (third fix round S4, fourth round minor 5).
func perSitePHPOwnerDropIns(unit string) []string {
	out, err := appUnitSystemctl(systemctlArgs("show", unit, "--property=DropInPaths")...)
	if err != nil {
		return nil
	}
	return perSitePHPDropInPaths(string(out))
}

// perSitePHPDropInPaths reads DropInPaths=... out of systemctl show's answer
// (absolute paths, space-separated; at most 32 are taken).
func perSitePHPDropInPaths(show string) []string {
	var paths []string
	for _, line := range strings.Split(show, "\n") {
		value, ok := strings.CutPrefix(strings.TrimSpace(line), "DropInPaths=")
		if !ok {
			continue
		}
		for _, path := range strings.Fields(value) {
			if filepath.IsAbs(path) && len(paths) < 32 {
				paths = append(paths, path)
			}
		}
	}
	return paths
}

// perSitePHPSharedWantsRe is the .wants folder of a versioned shared PHP-FPM
// service (php<version>-fpm.service.wants).
var perSitePHPSharedWantsRe = regexp.MustCompile(`^php([0-9]{1,2}\.[0-9]{1,2})-fpm\.service\.wants$`)

// removePerSitePHPStaleVersionLinks removes CelikPanel's own stale link of
// site siteID's own PHP service (R3a fourth fix round, SF-1): the entry
// celikphp-<id>.service in the .wants folder of the shared PHP-FPM service of
// a version OTHER than the unit's present one, and only when that entry is a
// symbolic link to this unit's own file (the link systemctl enable made when
// the unit named that version). Anything else at that name (a regular file, a
// link to something else) is left as it is and named in the Agent's journal;
// no other folder is read or changed. A file operation of the Agent's (no
// launch); the caller's daemon-reload follows.
func removePerSitePHPStaleVersionLinks(siteID int, version string) {
	unit := services.PerSitePHPUnit(siteID)
	unitFile := perSitePHPUnitFile(siteID)
	present := services.PerSitePHPSharedUnit(version) + ".wants"
	entries, err := os.ReadDir(perSitePHPUnitDir)
	if err != nil {
		log.Printf("site %d: the links of its own PHP service could not be read (%v); a link left in another PHP version's folder stays", siteID, err)
		return
	}
	for _, entry := range entries {
		name := entry.Name()
		match := perSitePHPSharedWantsRe.FindStringSubmatch(name)
		if name == present || match == nil || !entry.IsDir() || services.PerSitePHPSharedUnit(match[1])+".wants" != name {
			continue
		}
		link := filepath.Join(perSitePHPUnitDir, name, unit)
		info, err := os.Lstat(link)
		if err != nil {
			if !errors.Is(err, os.ErrNotExist) {
				log.Printf("site %d: %s could not be read (%v); it is left as it is", siteID, link, err)
			}
			continue
		}
		target := ""
		if info.Mode()&os.ModeSymlink != 0 {
			target, _ = os.Readlink(link)
			if target != "" && !filepath.IsAbs(target) {
				target = filepath.Join(filepath.Dir(link), target)
			}
		}
		if target == "" || filepath.Clean(target) != unitFile {
			log.Printf("site %d: %s is not CelikPanel's link to %s (the server owner's entry); it is left as it is, so a start of %s may start this site's PHP service too", siteID, link, unitFile, strings.TrimSuffix(name, ".wants"))
			continue
		}
		if err := os.Remove(link); err != nil && !errors.Is(err, os.ErrNotExist) {
			log.Printf("site %d: the stale link %s could not be removed (%v); a start of %s may start this site's PHP service too", siteID, link, err, strings.TrimSuffix(name, ".wants"))
			continue
		}
		log.Printf("site %d: removed the stale link %s, left by an earlier PHP version of its own PHP service", siteID, link)
	}
}

// perSitePHPLeftState says the state a failed write left the service in (a
// read; R3a fix round, L-S1).
func perSitePHPLeftState(unit string) string {
	active, enabled := nodeSiteActive(unit), perSitePHPUnitFileState(unit)
	if enabled == "" {
		enabled = "unknown"
	}
	return "the service " + strings.TrimSuffix(unit, ".service") + " is left " + active + " and " + enabled
}

// perSitePHPPrevious is a file's bytes, mode and owner before a write
// replaces it (nil when there was no regular file).
type perSitePHPPrevious struct {
	content  []byte
	mode     os.FileMode
	uid, gid int
	// ledgerRender is the file's ledger row before the write.
	ledgerRender string
}

func perSitePHPPreviousFile(path string) *perSitePHPPrevious {
	previous := perSitePHPPreviousBytes(path)
	if previous != nil {
		previous.ledgerRender = readSandboxLedger()[path].RenderSHA256
	}
	return previous
}

func perSitePHPPreviousBytes(path string) *perSitePHPPrevious {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() {
		return nil
	}
	content, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	uid, gid, _, ok := ownerAndType(info)
	if !ok {
		return nil
	}
	return &perSitePHPPrevious{content: content, mode: info.Mode().Perm(), uid: uid, gid: gid}
}

// putBackPerSitePHPFile writes a replaced file's previous bytes back, with
// its mode and owner, while the file is still the bytes this operation wrote
// (sha); atomically, by a rename in the same folder.
func putBackPerSitePHPFile(path, sha string, previous *perSitePHPPrevious) error {
	current, err := sandboxFileSHA256(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err == nil && current != sha {
		return fmt.Errorf("%s changed since it was written; it is left as it is", path)
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".back-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)
	if _, err := tmp.Write(previous.content); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(name, previous.mode); err != nil {
		return err
	}
	if err := os.Lchown(name, previous.uid, previous.gid); err != nil {
		return err
	}
	return os.Rename(name, path)
}

// perSitePHPCallTimeout bounds one host check or one write of a site's own PHP
// service from a site's creation (the Panel's creation waits two minutes).
const perSitePHPCallTimeout = 90 * time.Second

// perSitePHPNow is the clock a write's or a switch's deadline starts from (a
// test seam: R3a sixth fix round, SF-3).
var perSitePHPNow = time.Now

// perSitePHPDeadline is the deadline of one write or switch of a site's own
// PHP service: perSitePHPCallTimeout from now.
func perSitePHPDeadline() (context.Context, context.CancelFunc) {
	return context.WithDeadline(context.Background(), perSitePHPNow().Add(perSitePHPCallTimeout))
}

// createSitePHPForm decides, before anything of a new site is made, whether
// its PHP gets a service of its own (R3a): every PHP site on a host that can
// hold one does; vhostReq is then given that service's socket. A host that
// cannot hold a site's limits at all (PerSitePHPHostCannot: no unified cgroup
// hierarchy or one of its controllers, or a development Agent) keeps the
// shared form, as every site of it has had, logged with the reason. Any other
// refusal (the systemd version unread just now, the version's FPM program
// absent) refuses the site: it is never quietly given the shared form on a
// host that may hold its own service. It reads only.
func createSitePHPForm(ops siteLifecycleOps, req transport.CreateSiteRequest, vhostReq *ApplyVhostRequest) (bool, error) {
	if req.ProjectType != "php" || ops.perSitePHPHost == nil || ops.writePerSitePHP == nil {
		return false, nil
	}
	code, detail := ops.perSitePHPHost(req.PHPVersion)
	switch code {
	case "":
		vhostReq.PHPSocket = services.PerSitePHPSocketPath(req.SiteID)
		return true, nil
	case PerSitePHPHostCannot:
		log.Printf("CreateSite %s: %s, so the site's PHP runs in the shared PHP-FPM service of PHP %s, as every site's on this server", req.Domain, detail, req.PHPVersion)
		return false, nil
	}
	return false, &perSitePHPError{Code: code, Detail: detail, Undone: true}
}

// refuseCreateSitePHPService answers a creation whose PHP service step was
// refused or failed (transport.SitePHPServiceFailed): the Agent's code is the
// reason the screens word, the bounded detail an administrator's line.
func refuseCreateSitePHPService(reply *transport.CreateSiteResponse, domain, stage string, cause error, rollbackFailures []siteLifecycleFailure) {
	failCreateSite(reply, domain, stage, cause, rollbackFailures)
	reply.ErrorCode = transport.SitePHPServiceFailed
	var failed *perSitePHPError
	if errors.As(cause, &failed) {
		reply.ErrorDetail = boundedDetail(failed.Code+": "+failed.Detail, nil)
		if failed.Code == PerSitePHPStepRefused {
			// R4c6 (N3): the refused step's whole line, never cut (the
			// refusal itself bounds it).
			reply.ErrorDetail = failed.Code + ": " + failed.Detail
		}
		return
	}
	reply.ErrorDetail = boundedDetail(PerSitePHPNotStarted+": "+cause.Error(), nil)
}

// perSitePHPAnswers waits up to perSitePHPSettle for the FPM ping through the
// site's socket. R3a fix round (A-B1; N-B1: the published path): before
// every connection, the socket's folder is checked without following a link
// (root's, writable by nobody else; php.sock a socket of the site's account
// uid); a failed check is its own cause
// (PerSitePHPSocketUnsafe), never "not answering", and nothing connects.
func perSitePHPAnswers(siteID, uid int) error {
	deadline := time.Now().Add(perSitePHPSettle)
	for {
		if err := perSitePHPSocketCheck(siteID, uid); err != nil {
			if _, refused := sandboxbind.AsPHPSocketRefusal(err); refused || time.Now().After(deadline) {
				return &perSitePHPError{Code: PerSitePHPSocketUnsafe, Detail: err.Error()}
			}
			time.Sleep(250 * time.Millisecond)
			continue
		}
		err := perSitePHPPingSocket(services.PerSitePHPSocketPath(siteID), services.PerSitePHPPingPath)
		if err == nil || time.Now().After(deadline) {
			return err
		}
		time.Sleep(250 * time.Millisecond)
	}
}

// perSitePHPWritten is what one operation did (the undo takes back only
// that). R3a fix round (L-S1): started and enabled are kept apart (a service
// that was enabled before is never disabled by the undo, one that ran before
// is never stopped), and a file that existed before is put back, not removed.
type perSitePHPWritten struct {
	config, unit               bool
	configSHA, unitSHA         string
	configBefore, unitBefore   *perSitePHPPrevious
	started, enabled, reloaded bool
	wasActive                  bool
	// version is the PHP version the operation wrote the unit for (its
	// [Install] folders: R3a fifth fix round, SF-a).
	version string
}

// perSitePHPUndo takes back what one operation did: what it started is
// stopped, what it enabled is disabled, a file it created is removed and a
// file it replaced gets its previous bytes back, each only while it is still
// the bytes this operation wrote; daemon-reload; a service that ran before
// and was reloaded is reloaded again on the bytes put back; ledger rows of
// removed files; the socket folder of a service it started and stopped again.
// It goes on after a failure and reports every one.
func perSitePHPUndo(siteID int, written perSitePHPWritten) error {
	var errs []error
	unit := services.PerSitePHPUnit(siteID)
	var undo []string
	switch {
	case written.started && written.enabled:
		undo = []string{"disable", "--now", unit}
	case written.started:
		undo = []string{"stop", unit}
	case written.enabled:
		undo = []string{"disable", unit}
	}
	if undo != nil {
		if written.enabled {
			// R3a fifth fix round (SF-a): the owner's links are recorded before
			// the disable removes them; the next enable puts them back.
			_ = perSitePHPRememberOwnerLinks(siteID, written.version)
		}
		out, err := appUnitSystemctl(systemctlArgs(undo...)...)
		if err != nil {
			errs = append(errs, fmt.Errorf("systemctl %s: %v: %s", strings.Join(undo, " "), err, strings.TrimSpace(string(out))))
		} else if written.started {
			// alpha.157 seventh fix round (the lab's D2): a service this call
			// started, now stopped (the stop waited for its stop steps), leaves
			// no socket folder; systemd no longer removes any of it. A service
			// whose stop failed keeps it.
			errs = append(errs, removePerSitePHPSocketFolder(siteID))
		}
	}
	takeBack := func(path, kind, sha string, before *perSitePHPPrevious) error {
		if before == nil {
			return removePerSitePHPFileIf(path, sha)
		}
		if err := putBackPerSitePHPFile(path, sha, before); err != nil {
			return err
		}
		if before.ledgerRender != "" {
			recordPerSitePHPLedger(path, kind, before.ledgerRender)
		}
		return nil
	}
	if written.unit {
		errs = append(errs, takeBack(perSitePHPUnitFile(siteID), perSitePHPUnitLedgerKind, written.unitSHA, written.unitBefore))
	}
	if written.config {
		errs = append(errs, takeBack(services.PerSitePHPConfigPath(siteID), perSitePHPConfigLedgerKind, written.configSHA, written.configBefore))
	}
	if written.unit || written.started || written.enabled {
		if out, err := appUnitSystemctl(systemctlArgs("daemon-reload")...); err != nil {
			errs = append(errs, fmt.Errorf("systemctl daemon-reload: %v: %s", err, strings.TrimSpace(string(out))))
		}
	}
	if written.reloaded && written.wasActive && written.config {
		errs = append(errs, reloadPerSitePHPService(siteID))
	}
	return errors.Join(errs...)
}

// removePerSitePHPSocketFolder removes a stopped site service's socket folder
// /run/celikphp/<id> with everything in it: its published name and its
// listening folder fpm, root's or the account's, with whatever the account's
// programs put there (alpha.157 seventh fix round: systemd no longer removes
// any of it). alpha.157 eighth fix round: the site's account may still have
// programs running here (a deletion stops them later; an undo runs on a site
// that keeps them), and one whose current folder or open descriptor is inside
// fpm can keep adding entries. The removal is sandboxbind's
// (RemovePHPSocketFolder): by descriptors, never following a link, fpm taken
// by root and closed first, and bounded (1024 entries and 4 levels of folders
// in all, each folder read once). A folder left past the bound or changed
// meanwhile (tenth fix round: below fpm any failure is a change the account
// made, never an error) is root's and closed to the account; one that is not
// root's alone is left untouched. Either is named in one log line and fails
// nothing: a deletion or an undo is never failed or held by what the account
// put there or does.
// Absent is fine.
func removePerSitePHPSocketFolder(siteID int) error {
	left, err := perSitePHPRemoveSocketFolder(perSitePHPRuntimeRoot, siteID)
	if err != nil {
		return fmt.Errorf("remove the socket folder %s: %v", filepath.Join(perSitePHPRuntimeRoot, strconv.Itoa(siteID)), err)
	}
	if left != "" {
		log.Printf("site %d: its own PHP service's socket folder was not removed whole: %s", siteID, left)
	}
	return nil
}

// removePerSitePHPFileIf removes path only while it is the bytes with digest
// sha (what this operation wrote), and its ledger row.
func removePerSitePHPFileIf(path, sha string) error {
	current, err := sandboxFileSHA256(path)
	if errors.Is(err, os.ErrNotExist) {
		forgetPerSitePHPLedger(path)
		return nil
	}
	if err != nil {
		return err
	}
	if current != sha {
		return fmt.Errorf("%s changed since it was written; it is left as it is", path)
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	forgetPerSitePHPLedger(path)
	return nil
}

// sandboxFileSHA256 is the digest of a regular file (never through a link).
func sandboxFileSHA256(path string) (string, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("%s is not a regular file", path)
	}
	return fileSHA256(path)
}

func recordPerSitePHPLedger(path, kind, digest string) {
	if err := setSandboxLedgerEntry(path, kind, digest); err != nil {
		log.Printf("site PHP service: record %s: %v", path, err)
	}
}

func forgetPerSitePHPLedger(path string) {
	if err := updateSandboxLedger(func(l map[string]sandboxLedgerEntry) bool {
		if _, ok := l[path]; !ok {
			return false
		}
		delete(l, path)
		return true
	}); err != nil {
		log.Printf("site PHP service: forget %s: %v", path, err)
	}
}

func perSitePHPKeptDetail(result transport.SiteFileResult, err error) string {
	if err != nil {
		return err.Error()
	}
	detail := result.Path + " is not CelikPanel's (" + result.State + ") and was kept"
	if result.PendingPath != "" {
		detail += "; CelikPanel's text is in " + result.PendingPath
	}
	return detail
}

func boundedDetail(detail string, err error) string {
	if err != nil {
		detail += "; " + err.Error()
	}
	if len(detail) > 600 {
		detail = detail[:600]
	}
	return detail
}

// removePerSitePHPService is a site deletion's step for the site's own PHP
// service (R3a): a deletion never leaves celikphp-<id> running. It reads first
// and does nothing at all where neither the unit file nor the configuration
// is there (every site of the shared form: no systemctl call). Otherwise: stop
// and disable the unit (graceful, within its TimeoutStopSec), then its files:
// CelikPanel's unchanged text removed, anything else moved aside (kept, never
// loaded again), the owner's drop-in folder moved aside too; the socket
// folder with what is in it (removePerSitePHPSocketFolder); daemon-reload;
// the ledger rows. Where neither file is there, a socket folder left by a
// creation's undo is still removed while the service does not run. It
// returns what was moved aside.
//
// username and home are the site's account and immutable home (alpha.157
// thirteenth fix round, the lab's B-H1): a unit file at the site's number
// that runs as another account and does not bind this site's home is
// another site's (a
// panel database restored beside the units of sites made after its backup)
// and is left as it is with its service, configuration and socket folder
// (perSitePHPUnitOfAnotherSite): D-022, a hosted workload is never stopped;
// D-025, an undo takes back only what its operation made. A unit that names
// no account is not proved to be another site's and is removed as before.
func removePerSitePHPService(siteID int, username, home string) ([]string, error) {
	if siteID < 1 {
		return nil, nil
	}
	unitFile := perSitePHPUnitFile(siteID)
	config := services.PerSitePHPConfigPath(siteID)
	there := perSitePHPServiceFiles(siteID)
	if there.UnitFile {
		if strings.TrimSpace(username) == "" || strings.TrimSpace(home) == "" {
			return nil, errors.New("the site's account and home are required to remove its own PHP service; nothing was changed")
		}
		if perSitePHPUnitOfAnotherSite(siteID, username, home) {
			return nil, nil
		}
	}
	_, dropIns := os.Lstat(unitFile + ".d")
	if !there.UnitFile && !there.ConfigFile && dropIns != nil {
		forgetPerSitePHPOwnerLinks(siteID)
		// alpha.157 seventh fix round (the lab's D2): a creation whose undo
		// already took the files back can still leave the socket folder.
		// Only when it is there is the unit's state read (a site of the
		// shared form has none: still no systemctl call), and it is removed
		// only while the service does not run.
		if _, err := os.Lstat(filepath.Join(perSitePHPRuntimeRoot, strconv.Itoa(siteID))); err != nil {
			return nil, nil
		}
		unit := services.PerSitePHPUnit(siteID)
		if active := nodeSiteActive(unit); active == "active" || active == "activating" || active == "reloading" || active == "deactivating" {
			return nil, fmt.Errorf("%s is still %s; its socket folder is kept until it stops", unit, active)
		}
		return nil, removePerSitePHPSocketFolder(siteID)
	}
	ledger, err := loadSandboxLedger()
	if err != nil {
		return nil, err // nothing is stopped or removed on that reading
	}
	var errs []error
	var aside []string
	unit := services.PerSitePHPUnit(siteID)
	if out, err := appUnitSystemctl(systemctlArgs("disable", "--now", unit)...); err != nil && !strings.Contains(string(out), "not loaded") && !strings.Contains(string(out), "does not exist") {
		errs = append(errs, fmt.Errorf("systemctl disable --now %s: %v: %s", unit, err, strings.TrimSpace(string(out))))
	}
	if active := nodeSiteActive(unit); active == "active" || active == "activating" || active == "reloading" || active == "deactivating" {
		// A deletion never leaves the service running: its files stay until
		// it has stopped, so the next attempt finds and stops it again.
		errs = append(errs, fmt.Errorf("%s is still %s; its files are kept until it stops", unit, active))
		return aside, errors.Join(errs...)
	}
	for _, f := range []struct{ path, kind, prefix string }{
		{unitFile, perSitePHPUnitLedgerKind, services.ManagedHeaderPrefixHash},
		{config, perSitePHPConfigLedgerKind, services.ManagedHeaderPrefixINI},
	} {
		result, _, _ := services.InspectManagedSiteFile(services.ManagedSiteFile{Kind: f.kind, Path: f.path, HeaderPrefix: f.prefix, RecordedSHA256: ledger[f.path].RenderSHA256})
		switch result.State {
		case transport.SiteFileAbsent:
		case transport.SiteFileManagedUnchanged:
			if err := os.Remove(f.path); err != nil && !errors.Is(err, os.ErrNotExist) {
				errs = append(errs, err)
				continue
			}
		case transport.SiteFileUnreadable:
			errs = append(errs, fmt.Errorf("%s could not be read; it is left as it is", f.path))
			continue
		default:
			moved, err := moveSliceFileAside(f.path)
			if err != nil {
				errs = append(errs, err)
				continue
			}
			aside = append(aside, moved)
		}
		_ = os.Remove(f.path + services.SiteFilePendingSuffix)
		forgetPerSitePHPLedger(f.path)
	}
	if info, err := os.Lstat(unitFile + ".d"); err == nil && info.IsDir() {
		moved, err := moveSliceFileAside(unitFile + ".d")
		if err != nil {
			errs = append(errs, err)
		} else {
			aside = append(aside, moved)
		}
	}
	errs = append(errs, removePerSitePHPSocketFolder(siteID))
	if out, err := appUnitSystemctl(systemctlArgs("daemon-reload")...); err != nil {
		errs = append(errs, fmt.Errorf("systemctl daemon-reload: %v: %s", err, strings.TrimSpace(string(out))))
	}
	_, _ = appUnitSystemctl(systemctlArgs("reset-failed", unit)...)
	// R3a fifth fix round (SF-a): the record of the links its server's owner
	// had added by hand goes with the service.
	forgetPerSitePHPOwnerLinks(siteID)
	for _, name := range aside {
		log.Printf("site PHP service: the deleted site %d's %s was changed on this server; it is kept as %s (systemd does not load it)", siteID, filepath.Base(name), name)
	}
	return aside, errors.Join(errs...)
}

// perSitePHPUnitOfAnotherSite says whether the site number's unit file,
// read (perSitePHPUnitUsersAndHomes), runs as none of this site's account and
// binds none of its home: then it belongs to another site, and the removal
// leaves it, its service, configuration, drop-ins, records and socket folder
// as they are, with one line in the Agent's log. A unit file that cannot be
// read, that names no account (it is not proved to be another site's), or
// that names this account or this home (either one), is not another site's:
// it is removed as before (a deletion never leaves a service running as this
// account or in this home).
func perSitePHPUnitOfAnotherSite(siteID int, username, home string) bool {
	users, homes, why := perSitePHPUnitUsersAndHomes(siteID)
	if why != "" || len(users) == 0 {
		return false
	}
	for _, user := range users {
		if user == username {
			return false
		}
	}
	for _, bound := range homes {
		if filepath.Clean(bound) == filepath.Clean(home) {
			return false
		}
	}
	binds := "binds no home of this number"
	if len(homes) > 0 {
		binds = "binds " + strings.Join(homes, ", ")
	}
	log.Printf("site %d: the unit file %s runs as %s and %s, not this site's account %s and home %s: it belongs to another site and was left as it is, with its service, configuration and socket folder",
		siteID, perSitePHPUnitFile(siteID), strings.Join(users, ", "), binds, username, home)
	return true
}
