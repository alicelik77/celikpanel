package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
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
)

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
	// perSitePHPRuntimeRoot holds the services' runtime folders (systemd's
	// RuntimeDirectory=celikphp/<id>; a test seam).
	perSitePHPRuntimeRoot = services.PerSitePHPSocketRoot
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
	if code, why := perSitePHPHostRefusal(ctx, req.Version); code != "" {
		return &perSitePHPError{Code: code, Detail: why, Undone: true}
	}
	caps := perSitePHPCaps(ctx)
	account, err := serviceAppLookupAccountByName(req.Username, req.Home)
	if err != nil {
		return &perSitePHPError{Code: PerSitePHPAccount, Detail: err.Error(), Undone: true}
	}
	service := perSitePHPServiceFor(req, account, caps)
	unitText, err := services.RenderPerSitePHPUnit(service)
	if err != nil {
		return &perSitePHPError{Code: PerSitePHPHostCannot, Detail: err.Error(), Undone: true}
	}
	if err := perSitePHPPrepareSandbox(caps); err != nil {
		return &perSitePHPError{Code: PerSitePHPPrepare, Detail: err.Error(), Undone: true}
	}
	if err := ensurePerSitePHPConfigDir(); err != nil {
		return &perSitePHPError{Code: PerSitePHPPrepare, Detail: err.Error(), Undone: true}
	}
	if code, detail := sandboxFolderRefusal(account.Home, account.UID); code != "" {
		return &perSitePHPError{Code: code, Detail: detail, Undone: true}
	}
	if req.Slice == nil || req.Slice.SiteID != req.SiteID {
		return &perSitePHPError{Code: PerSitePHPPrepare, Detail: "the site's limits were not sent with the request", Undone: true}
	}
	if err := perSitePHPEnsureSlice(req.Slice); err != nil {
		return &perSitePHPError{Code: PerSitePHPPrepare, Detail: "the site's limits file: " + err.Error(), Undone: true}
	}
	if err := perSitePHPSessions(account); err != nil {
		return &perSitePHPError{Code: PerSitePHPPrepare, Detail: "the sessions folder: " + err.Error(), Undone: true}
	}

	var written perSitePHPWritten
	fail := func(code, detail string) error {
		undoErr := perSitePHPUndo(req.SiteID, written)
		e := &perSitePHPError{Code: code, Detail: detail, Undone: undoErr == nil}
		if undoErr != nil {
			e.Detail += "; what this attempt wrote could not all be taken back: " + undoErr.Error()
		}
		return e
	}

	config := services.PerSitePHPConfigFileForService(transport.SitePoolRequest{
		SiteID: req.SiteID, Username: account.Name, PHPVersion: req.Version,
		Operation: transport.SitePoolOperationCreate, PHPLimits: req.Limits,
	}, account.Home, account.GID)
	result, err := services.ApplyManagedSiteFile(config, func() error {
		return perSitePHPConfigTest(account, services.PerSitePHPProgramPath(req.Version), config.Path)
	}, nil)
	if err != nil || !services.SiteFileApplied(result.Outcome) {
		if result.Outcome == transport.SiteFileOutcomeFailed {
			return fail(PerSitePHPConfigRefused, boundedDetail(result.Detail, err))
		}
		return fail(PerSitePHPFileKept, perSitePHPKeptDetail(result, err))
	}
	written.config = result.Outcome != transport.SiteFileOutcomeUnchanged
	written.configSHA = result.FileSHA256
	recordPerSitePHPLedger(config.Path, perSitePHPConfigLedgerKind, result.RenderSHA256)

	unitFile := perSitePHPUnitFile(req.SiteID)
	unitResult, err := services.ApplyManagedSiteFile(services.ManagedSiteFile{
		Kind: perSitePHPUnitLedgerKind, Path: unitFile, HeaderPrefix: services.ManagedHeaderPrefixHash, Body: unitText,
		Trigger: transport.SiteFileTriggerCreate, RecordedSHA256: readSandboxLedger()[unitFile].RenderSHA256,
		IncludeDir: unitFile + ".d",
	}, nil, nil)
	if err != nil || !services.SiteFileApplied(unitResult.Outcome) {
		return fail(PerSitePHPFileKept, perSitePHPKeptDetail(unitResult, err))
	}
	written.unit = unitResult.Outcome != transport.SiteFileOutcomeUnchanged
	written.unitSHA = unitResult.FileSHA256
	recordPerSitePHPLedger(unitFile, perSitePHPUnitLedgerKind, unitResult.RenderSHA256)

	unit := services.PerSitePHPUnit(req.SiteID)
	// R3a part 4: a service that already ran (its version applied again)
	// was not started by this operation; a failure below leaves it running
	// as it was and takes back only the files written here.
	ranBefore := nodeSiteActive(unit) == "active"
	if out, err := appUnitSystemctl(systemctlArgs("daemon-reload")...); err != nil {
		return fail(PerSitePHPNotStarted, "systemctl daemon-reload: "+strings.TrimSpace(string(out)))
	}
	written.started = !ranBefore
	if out, err := appUnitSystemctl(systemctlArgs("enable", "--now", unit)...); err != nil {
		return fail(PerSitePHPNotStarted, "systemctl enable --now "+unit+": "+strings.TrimSpace(string(out))+
			" (journalctl -u "+strings.TrimSuffix(unit, ".service")+" says why)")
	}
	if proof := perSitePHPProve(ctx, service.Profile(), caps); !proof.OK {
		return fail(PerSitePHPProofFailed, proof.Code+": "+proof.Detail)
	}
	if err := perSitePHPAnswers(req.SiteID, account.UID); err != nil {
		var unsafe *perSitePHPError
		if errors.As(err, &unsafe) {
			return fail(unsafe.Code, unsafe.Detail)
		}
		return fail(PerSitePHPPingFailed, err.Error())
	}
	return nil
}

// perSitePHPCallTimeout bounds one host check or one write of a site's own PHP
// service from a site's creation (the Panel's creation waits two minutes).
const perSitePHPCallTimeout = 90 * time.Second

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
		return
	}
	reply.ErrorDetail = boundedDetail(PerSitePHPNotStarted+": "+cause.Error(), nil)
}

// perSitePHPAnswers waits up to perSitePHPSettle for the FPM ping through the
// site's socket. R3a fix round (A-B1): before every connection, the socket
// folder is checked without following a link (root's, 0711; php.sock a
// socket of the site's account uid); a failed check is its own cause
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

// perSitePHPWritten is what one operation wrote (the undo takes back only
// that).
type perSitePHPWritten struct {
	config, unit       bool
	configSHA, unitSHA string
	started            bool
}

// perSitePHPUndo takes back what one operation wrote: the unit stopped and
// disabled, the files it wrote removed while they are still those bytes,
// daemon-reload, their ledger rows. It goes on after a failure and reports
// every one.
func perSitePHPUndo(siteID int, written perSitePHPWritten) error {
	var errs []error
	unit := services.PerSitePHPUnit(siteID)
	if written.started {
		if out, err := appUnitSystemctl(systemctlArgs("disable", "--now", unit)...); err != nil {
			errs = append(errs, fmt.Errorf("systemctl disable --now %s: %v: %s", unit, err, strings.TrimSpace(string(out))))
		}
	}
	if written.unit {
		errs = append(errs, removePerSitePHPFileIf(perSitePHPUnitFile(siteID), written.unitSHA))
	}
	if written.config {
		errs = append(errs, removePerSitePHPFileIf(services.PerSitePHPConfigPath(siteID), written.configSHA))
	}
	if written.unit || written.started {
		if out, err := appUnitSystemctl(systemctlArgs("daemon-reload")...); err != nil {
			errs = append(errs, fmt.Errorf("systemctl daemon-reload: %v: %s", err, strings.TrimSpace(string(out))))
		}
	}
	return errors.Join(errs...)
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
// loaded again), the owner's drop-in folder moved aside too; the runtime
// folder; daemon-reload; the ledger rows. It returns what was moved aside.
func removePerSitePHPService(siteID int) ([]string, error) {
	if siteID < 1 {
		return nil, nil
	}
	unitFile := perSitePHPUnitFile(siteID)
	config := services.PerSitePHPConfigPath(siteID)
	there := perSitePHPServiceFiles(siteID)
	_, dropIns := os.Lstat(unitFile + ".d")
	if !there.UnitFile && !there.ConfigFile && dropIns != nil {
		return nil, nil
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
	runtime := filepath.Join(perSitePHPRuntimeRoot, strconv.Itoa(siteID))
	if info, err := os.Lstat(runtime); err == nil && info.IsDir() {
		errs = append(errs, os.RemoveAll(runtime))
	}
	if out, err := appUnitSystemctl(systemctlArgs("daemon-reload")...); err != nil {
		errs = append(errs, fmt.Errorf("systemctl daemon-reload: %v: %s", err, strings.TrimSpace(string(out))))
	}
	_, _ = appUnitSystemctl(systemctlArgs("reset-failed", unit)...)
	for _, name := range aside {
		log.Printf("site PHP service: the deleted site %d's %s was changed on this server; it is kept as %s (systemd does not load it)", siteID, filepath.Base(name), name)
	}
	return aside, errors.Join(errs...)
}
