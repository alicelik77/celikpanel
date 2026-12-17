package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/alicelik/celikpanel/internal/fileaccess"
	"github.com/alicelik/celikpanel/internal/hostingpath"
	"github.com/alicelik/celikpanel/internal/transport"
)

// File access per hosting account (alpha.117; D-022, D-024, D-025).
//
// The account is the site's own system user: files uploaded over FTP or SFTP
// get the owner the site's PHP-FPM pool and Node unit run as, so nothing has
// to be re-owned. The account is closed into a root of its own where the
// site's folder carries the domain's name (13 December 2026,
// file_access_view.go, docs/FILE-ACCESS-VIEW.md):
//
//   - SFTP: an sshd drop-in Match block per account with ChrootDirectory and
//     ForceCommand internal-sftp. Keys come only from a root-owned file per
//     account. Every other hosting account (group celikpanel-site) is denied
//     SSH sign-in, tunnels included.
//   - SSH (with the ssh right): the same root without ForceCommand, and a
//     small jail in it (bash and basic file tools copied in, no setuid, no
//     /proc).
//   - FTP: vsftpd with TLS required for login and data, the same root, only
//     listed accounts, its own PAM service.
//
// The drop-in's own entry lines are the record of who has access; there is
// no other copy. Every file carries a sealed header; a file edited by the
// owner is reported and kept. A change is verified (sshd -t, sshd -T for the
// account, an FTP TLS handshake) and the previous file is put back when the
// check fails.
//
// Site başına dosya erişimi. Hesap sitenin kendi kullanıcısıdır; kök, hesabın
// kendi köküdür. Kayıt, sshd ekinin kendi satırlarıdır.

var fileAccessMu sync.Mutex

const fileAccessTimeout = 3 * time.Minute

// fileAccessSSHDir is /etc/ssh: every file the Agent writes below it (the
// sshd drop-in, the accounts' key files) is published root:root, like every
// file sshd reads. The unit runs the Agent as User=root Group=celikpanel, so
// a file written without an owner took the group celikpanel, and the pinned
// reader of the SSH settings (security_audit_linux.go) rightly refuses a
// file whose group is not root: the Security page could no longer say
// whether passwords can sign in once a site's file access was opened (16 Dec
// 2026). A rewrite also puts an earlier file's group right. Tests point it
// elsewhere.
//
// /etc/ssh altına yazılan her dosya root:root olur; Agent'ın grubu
// devralınmaz, okuyucu grubu root olmayan dosyayı reddeder.
var fileAccessSSHDir = "/etc/ssh"

// fileAccessRootOwned reports whether path is below fileAccessSSHDir.
func fileAccessRootOwned(path string) bool {
	return strings.HasPrefix(filepath.Clean(path), filepath.Clean(fileAccessSSHDir)+string(filepath.Separator))
}

// writeFileAccessFileOnDisk is fileAccessWriteFile in production.
func writeFileAccessFileOnDisk(path string, content []byte, mode os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if filepath.Dir(path) == fileaccess.KeysDir {
		if err := prepareFileAccessKeysDir(fileaccess.KeysDir); err != nil {
			return err
		}
	}
	if fileAccessRootOwned(path) {
		return secureWriteConfigOwnedBy(path, content, mode, 0, 0)
	}
	return secureWriteConfig(path, content, mode)
}

// Seams: production values, replaced by component tests.
var (
	fileAccessReadFile = func(path string) ([]byte, bool, error) {
		content, err := secureReadConfig(path)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				return nil, false, nil
			}
			return nil, false, err
		}
		return content, true, nil
	}
	fileAccessWriteFile  = writeFileAccessFileOnDisk
	fileAccessRemoveFile = func(path string) error {
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return nil
	}
	fileAccessRun           = runFileAccessCommand
	fileAccessLookupAccount = lookupFileAccessAccount
	fileAccessListAccounts  = listFileAccessSiteAccounts
	fileAccessStatChain     = statFileAccessChain
	fileAccessEnsureJail    = ensureFileAccessJail
	// fileAccessJailMissing names the jail tools the host lacks (alpha.118).
	fileAccessJailMissing    = missingJailCommands
	fileAccessFamily         = detectPkgFamily
	fileAccessCommandPresent = func(name string) bool {
		_, err := fileAccessCommandPath(name)
		return err == nil
	}
	fileAccessUnitActive = func(ctx context.Context, unit string) bool {
		out, err := fileAccessRun(ctx, nil, "systemctl", "is-active", unit)
		return err == nil && strings.TrimSpace(string(out)) == "active"
	}
	fileAccessProbeFTP    = probeFileAccessFTP
	fileAccessCertificate = chooseFileAccessCertificate
	fileAccessEnsureDir   = func(path string, mode os.FileMode) error { return os.MkdirAll(path, mode) }
	// fileAccessEnsureLogFile makes vsftpd's log, which the Fail2ban jail
	// reads, before either service starts (root-only, 0600).
	fileAccessEnsureLogFile = func() {
		if _, err := os.Stat(fileaccess.VsftpdLogPath); errors.Is(err, os.ErrNotExist) {
			if file, err := os.OpenFile(fileaccess.VsftpdLogPath, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0o600); err == nil {
				_ = file.Close()
			}
		}
	}
	fileAccessSleep = time.Sleep

	// fileAccessReadHomeMark reads a site home's root-only mark (D-053).
	fileAccessReadHomeMark = readSiteHomeMark
)

// fileAccessCommands are the only programs this feature runs, each from a
// trusted root-owned path.
var fileAccessCommands = map[string][]string{
	"sshd":            trustedSSHDExecutablePaths,
	"usermod":         {"/usr/sbin/usermod", "/usr/bin/usermod"},
	"groupadd":        {"/usr/sbin/groupadd", "/usr/bin/groupadd"},
	"chpasswd":        {"/usr/sbin/chpasswd", "/usr/bin/chpasswd"},
	"systemctl":       {"/usr/bin/systemctl", "/bin/systemctl"},
	"fail2ban-client": {"/usr/bin/fail2ban-client"},
	"vsftpd":          {"/usr/sbin/vsftpd", "/usr/bin/vsftpd"},
	// util-linux, for the file access view (file_access_view.go): the unit
	// names mount and umount under flock of the views' root (R4c), the Agent
	// runs umount when a view goes.
	"mount":  {"/usr/bin/mount", "/bin/mount"},
	"umount": {"/usr/bin/umount", "/bin/umount"},
	"flock":  {"/usr/bin/flock", "/bin/flock"},
	// The package manager's record of vsftpd's own files, read only
	// (file_access_package.go, 16 Dec 2026).
	"dpkg-query": {"/usr/bin/dpkg-query", "/usr/sbin/dpkg-query"},
	"pacman":     {"/usr/bin/pacman"},
}

func fileAccessCommandPath(name string) (string, error) {
	candidates, ok := fileAccessCommands[name]
	if !ok {
		return "", fmt.Errorf("command %q is not allowed", name)
	}
	return firstTrustedExecutable(candidates, name)
}

func runFileAccessCommand(ctx context.Context, stdin []byte, name string, args ...string) ([]byte, error) {
	path, err := fileAccessCommandPath(name)
	if err != nil {
		return nil, err
	}
	cmd := serviceMutationCommand(ctx, path, args...)
	cmd.Env = []string{"PATH=/usr/sbin:/usr/bin:/sbin:/bin", "LC_ALL=C"}
	if stdin != nil {
		cmd.Stdin = bytes.NewReader(stdin)
	}
	return cmd.CombinedOutput()
}

// fileAccessAccount is one local account as /etc/passwd, /etc/group and
// /etc/shadow have it. The password hash is never kept, only its state.
type fileAccessAccount struct {
	Name        string
	UID, GID    int
	Group       string
	Home        string
	Shell       string
	Password    fileaccess.PasswordState
	InSiteGroup bool
}

var errFileAccessNoAccount = errors.New("no such account")

// sshUnits are the OpenSSH server units, Debian/Ubuntu first.
var fileAccessSSHUnits = []string{"ssh.service", "sshd.service"}

// ---------------------------------------------------------------------------
// RPCs

// FileAccessStateV1 reads one account and the server side (read only).
func (a *Agent) FileAccessStateV1(req *transport.FileAccessStateRequest, resp *transport.FileAccessStateResponse) error {
	if req == nil || resp == nil {
		return errors.New("file access state request and response are required")
	}
	// D-053 (review MINOR 8): the state read the transfer and the screen make
	// proves the site first; nothing of the account is read for a home that
	// is not this domain's.
	release, err := proveSiteStep(req.Site.Domain, req.Site.DomainID)
	if err != nil {
		return err
	}
	defer release()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	*resp = readFileAccessState(ctx, req.Site)
	return nil
}

// FileAccessPreviewV1 says what an apply would change (read only).
func (a *Agent) FileAccessPreviewV1(req *transport.FileAccessPreviewRequest, resp *transport.ApplyFileAccessResponse) error {
	if req == nil || resp == nil {
		return errors.New("file access preview request and response are required")
	}
	*resp = transport.ApplyFileAccessResponse{}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	plan, refusal := buildFileAccessPlan(ctx, req.Change)
	if refusal != nil {
		resp.Refusal, resp.Detail = refusal.code, refusal.detail
	} else {
		resp.Changes = plan.changes
		resp.Warnings = plan.warnings
	}
	resp.State = readFileAccessState(ctx, req.Change.Site)
	return nil
}

// ApplyFileAccessV1 brings one account to the requested setting.
func (a *Agent) ApplyFileAccessV1(req *transport.ApplyFileAccessRequest, resp *transport.ApplyFileAccessResponse) error {
	if req == nil || resp == nil {
		return errors.New("file access request and response are required")
	}
	*resp = transport.ApplyFileAccessResponse{}
	if err := requireExpectedBuildCommit(req.ExpectedBuildCommit, "changing file access"); err != nil {
		return err
	}
	fileAccessMu.Lock()
	defer fileAccessMu.Unlock()
	if fileAccessGoing[req.Site.Username] > 0 {
		// A site's deletion is removing this account (review A-M2 b); it has
		// its own reason (review MINOR 4), not "the account is missing".
		resp.Refusal = transport.FileAccessRefusedSiteGoing
		resp.Detail = fmt.Sprintf("the site of %s is being deleted", req.Site.Username)
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), fileAccessTimeout)
	defer cancel()
	plan, refusal := buildFileAccessPlan(ctx, *req)
	if refusal == nil {
		// A transfer's revocation of the additional FTP logins' passwords is
		// a step of the plan, before the sessions end.
		refusal = executeFileAccessPlan(ctx, plan)
		rememberFileAccessRefusal(req.Site.Username, refusal)
	}
	switch {
	case refusal != nil:
		resp.Refusal, resp.Detail = refusal.code, refusal.detail
	case plan.incomplete != "":
		resp.Incomplete, resp.IncompleteClosed, resp.Detail = plan.incomplete, plan.incompleteClosed, plan.incompleteDetail
	default:
		resp.Applied = true
	}
	if plan != nil {
		resp.Changes = plan.changes
		resp.Warnings = plan.warnings
		resp.FTPTakenOver = plan.ftpTakenOver
	}
	resp.State = readFileAccessState(ctx, req.Site)
	return nil
}

// fileAccessRefused holds, per account, the reason of its last change that the
// server refused while it was being made, until a later change of it goes
// through or the Agent starts again (the real-system check of 14 December
// 2026, F6 part 2): the state answer carries it, so the administrator's page
// says it also when the customer pressed.
var (
	fileAccessRefusedMu sync.Mutex
	fileAccessRefused   = map[string]string{}
)

func rememberFileAccessRefusal(username string, refusal *fileAccessRefusal) {
	fileAccessRefusedMu.Lock()
	defer fileAccessRefusedMu.Unlock()
	if refusal == nil {
		delete(fileAccessRefused, username)
		return
	}
	fileAccessRefused[username] = refusal.code
}

func fileAccessLastRefusal(username string) string {
	fileAccessRefusedMu.Lock()
	defer fileAccessRefusedMu.Unlock()
	return fileAccessRefused[username]
}

// ---------------------------------------------------------------------------
// Plan

type fileAccessRefusal struct {
	code   string
	detail string
}

func refuseFileAccess(code, format string, args ...any) *fileAccessRefusal {
	return &fileAccessRefusal{code: code, detail: fmt.Sprintf(format, args...)}
}

type fileAccessFileWrite struct {
	path    string
	content string
	mode    os.FileMode
	before  []byte
	existed bool
	remove  bool
	// packageOriginal: before is the package's proven original
	// (file_access_package.go), kept once beside the file before it is
	// replaced.
	packageOriginal bool
}

type fileAccessAccountChange struct {
	name  string
	shell string // empty: unchanged
	// before is the login shell the account has now (set with shell), put
	// back when a later step of the same change refuses.
	before string
	// restrict runs before the drop-in: "lock" or "clear" (an empty
	// password becomes no password). grant runs after sshd proved the
	// confinement: "set", "unlock" or "star" (keys only).
	restrict string
	grant    string
	addGroup bool
}

type fileAccessPlan struct {
	req     transport.ApplyFileAccessRequest
	entry   fileaccess.Entry
	entries []fileaccess.Entry
	// logins are the additional FTP/SFTP logins (alpha.128); every drop-in
	// and FTP list this plan writes carries them.
	logins   []fileaccess.Login
	dropIn   *fileAccessFileWrite
	keys     *fileAccessFileWrite
	accounts []fileAccessAccountChange
	// The account's own root (file_access_view.go) is made and proved before
	// the drop-in names it (viewNew: this change makes it, so a put-back
	// takes it away); viewJail is its command line's jail; viewRemove takes
	// the root away after the drop-in no longer names it (access off);
	// viewDropJail takes the jail out of it (command line off). viewGone are
	// accounts that no longer exist (their site was deleted): they leave the
	// record, and their unit and root are taken away after the drop-in no
	// longer names them (review A-M2 a).
	viewAccount  fileAccessAccount
	viewNew      bool
	viewJail     *fileAccessJailPlan
	viewRemove   bool
	viewDropJail bool
	viewGone     []string
	// restricted is what the restricting step changed (a login shell, a
	// lock), put back in reverse when a later step of the same change refuses
	// (the real-system check of 14 December 2026, F6 part 2).
	restricted []fileAccessRestricted
	ftp        []*fileAccessFileWrite
	ftpRestart bool
	ftpManaged bool
	ftpFailed  bool
	// ftpTakenOver: this change replaced the vsftpd package's own
	// vsftpd.conf and vsftpd answers with CelikPanel's; the Panel then opens
	// FTP's ports (cmd/panel/file_access_ftp_firewall.go), whichever path
	// made the change.
	ftpTakenOver bool
	fail2ban     *fileAccessFileWrite
	changes      []transport.FileAccessChange
	warnings     []string
	// incomplete, incompleteClosed and incompleteDetail: new sign-ins were
	// closed but an open session could not be ended (transport's
	// FileAccessIncomplete* and FileAccessClosed*).
	incomplete       string
	incompleteClosed string
	incompleteDetail string
}

// fileAccessRestricted is one account's restricting changes that were made:
// the shell it had before (empty: not changed) and whether it was locked.
type fileAccessRestricted struct {
	name   string
	shell  string
	locked bool
}

type fileAccessJailPlan struct {
	chroot string
	users  []fileaccess.JailUser
}

func (p *fileAccessPlan) note(kind, target, action, detail string) {
	p.changes = append(p.changes, transport.FileAccessChange{Kind: kind, Target: target, Action: action, Detail: detail})
}

func (p *fileAccessPlan) warn(code string) {
	for _, existing := range p.warnings {
		if existing == code {
			return
		}
	}
	p.warnings = append(p.warnings, code)
}

// planFileWrite records a managed file's next content and what it is now.
// An owner's file is never part of a plan: the caller decides what that
// means (a refusal or a warning).
func planFileWrite(path, content string, mode os.FileMode) (*fileAccessFileWrite, fileaccess.ManagedState, error) {
	before, exists, err := fileAccessReadFile(path)
	if err != nil {
		return nil, "", err
	}
	write, state := planFileWriteOver(path, content, mode, before, exists)
	return write, state, nil
}

// planFileWriteOver is planFileWrite for the bytes already read from path.
func planFileWriteOver(path, content string, mode os.FileMode, before []byte, exists bool) (*fileAccessFileWrite, fileaccess.ManagedState) {
	state, _ := fileaccess.Classify(before, exists)
	if state == fileaccess.FileOwner {
		return nil, state
	}
	if exists && string(before) == content {
		return nil, state
	}
	return &fileAccessFileWrite{path: path, content: content, mode: mode, before: before, existed: exists}, state
}

func planFileRemove(path string) (*fileAccessFileWrite, error) {
	before, exists, err := fileAccessReadFile(path)
	if err != nil || !exists {
		return nil, err
	}
	if state, _ := fileaccess.Classify(before, exists); state != fileaccess.FileManaged {
		return nil, nil
	}
	return &fileAccessFileWrite{path: path, before: before, existed: true, remove: true}, nil
}

func fileWriteAction(write *fileAccessFileWrite) string {
	switch {
	case write.remove:
		return "remove"
	case write.existed:
		return "update"
	default:
		return "create"
	}
}

// verifiedFileAccessAccount proves an account is the hosting account of the
// named site: it exists, is not a system account and its home is the site's.
func verifiedFileAccessAccount(site transport.FileAccessSite) (fileAccessAccount, *fileAccessRefusal) {
	// The site's home is named after its canonical domain name, so every
	// action (closing access too) needs the name; one that is not already
	// canonical is refused, never repaired.
	if !fileaccess.ValidUsername(site.Username) {
		return fileAccessAccount{}, refuseFileAccess(transport.FileAccessRefusedInvalid, "invalid account name %q", site.Username)
	}
	if site.SubscriptionID <= 0 || site.DomainID <= 0 {
		return fileAccessAccount{}, refuseFileAccess(transport.FileAccessRefusedInvalid, "subscription and domain identities must be positive")
	}
	home, homeErr := hostingpath.SiteHome(site.Domain)
	if homeErr != nil {
		return fileAccessAccount{}, refuseFileAccess(transport.FileAccessRefusedViewName, "the domain name %q cannot name the site's folder", site.Domain)
	}
	account, err := fileAccessLookupAccount(site.Username)
	if errors.Is(err, errFileAccessNoAccount) {
		return fileAccessAccount{}, refuseFileAccess(transport.FileAccessRefusedNoAccount,
			"the site's system account %s does not exist on this server", site.Username)
	}
	if err != nil {
		// Review SF4: an account list that cannot be read is not "no
		// account"; a step that closes access must not take it as done.
		return fileAccessAccount{}, refuseFileAccess(transport.FileAccessRefusedAccountUnreadable, "read the account %s: %v", site.Username, err)
	}
	if account.UID < 1000 || filepath.Clean(account.Home) != home {
		return fileAccessAccount{}, refuseFileAccess(transport.FileAccessRefusedAccountMismatch,
			"the account %s is not this site's hosting account (its home is %s)", site.Username, account.Home)
	}
	// D-053 (14 December 2026): the home is named after the domain, so a
	// later site of the same name has the same home. Its root-only mark
	// (site_home_mark.go) must hold this request's domain id: a request for
	// another id is refused and changes nothing.
	mark, err := fileAccessReadHomeMark(home)
	if err != nil {
		return fileAccessAccount{}, refuseFileAccess(transport.FileAccessRefusedHomeNotProved,
			"the folder %s is not proved this site's: %v", home, err)
	}
	if mark.DomainID != site.DomainID {
		return fileAccessAccount{}, refuseFileAccess(transport.FileAccessRefusedHomeNotProved,
			"the folder %s belongs to another site of the same name (domain %d, not %d)", home, mark.DomainID, site.DomainID)
	}
	return account, nil
}

// readFileAccessEntries reads the drop-in's records: the site accounts with
// access and the additional logins (alpha.128). Both are always rendered
// back together.
func readFileAccessEntries() ([]fileaccess.Entry, []fileaccess.Login, fileaccess.ManagedState, []byte, bool, error) {
	before, exists, err := fileAccessReadFile(fileaccess.SSHDropInPath)
	if err != nil {
		return nil, nil, "", nil, false, err
	}
	state, body := fileaccess.Classify(before, exists)
	if state != fileaccess.FileManaged {
		return nil, nil, state, before, exists, nil
	}
	entries, logins, err := fileaccess.ParseSSHDropIn(body)
	return entries, logins, state, before, exists, err
}

func buildFileAccessPlan(ctx context.Context, req transport.ApplyFileAccessRequest) (*fileAccessPlan, *fileAccessRefusal) {
	plan := &fileAccessPlan{req: req}
	site := req.Site
	account, refusal := verifiedFileAccessAccount(site)
	if refusal != nil {
		return plan, refusal
	}
	ssh := req.Enabled && req.SSH
	plan.entry = fileaccess.Entry{Username: site.Username, SubscriptionID: site.SubscriptionID, DomainID: site.DomainID, SSH: ssh, ReadOnly: req.ReadOnly}
	// Revoking credentials closes access; it never sets a password or a key.
	if req.RevokeCredentials && (req.Enabled || req.Password != "" || len(req.AddKeys) > 0) {
		return plan, refuseFileAccess(transport.FileAccessRefusedInvalid, "revoking credentials closes access; it sets no password or key")
	}
	if req.Password != "" {
		if err := fileaccess.ValidatePassword(req.Password); err != nil {
			return plan, refuseFileAccess(transport.FileAccessRefusedInvalid, "%v", err)
		}
	}
	var added []fileaccess.Key
	for _, text := range req.AddKeys {
		key, err := fileaccess.ParsePublicKey(text)
		if err != nil {
			return plan, refuseFileAccess(transport.FileAccessRefusedInvalid, "%v", err)
		}
		added = append(added, key)
	}

	sshdPresent := fileAccessCommandPresent("sshd")
	if req.Enabled && !sshdPresent {
		return plan, refuseFileAccess(transport.FileAccessRefusedNoSSHD,
			"this server has no OpenSSH server, which SFTP needs; install it with the operating system's package manager (openssh-server, or openssh on Arch)")
	}

	// The drop-in and its record of every account with access.
	entries, logins, state, before, exists, err := readFileAccessEntries()
	plan.logins = logins
	switch {
	case err != nil:
		return plan, refuseFileAccess(transport.FileAccessRefusedSSHDOwner, "read %s: %v", fileaccess.SSHDropInPath, err)
	case state == fileaccess.FileOwner:
		return plan, refuseFileAccess(transport.FileAccessRefusedSSHDOwner,
			"%s was changed by hand; CelikPanel keeps it and changes nothing. Remove it or put CelikPanel's version back to manage access here", fileaccess.SSHDropInPath)
	}
	// The account's own root (docs/FILE-ACCESS-VIEW.md), the only layout:
	// what would stop it is refused here, before anything changes.
	prior, hadPrior := fileaccess.FindEntry(entries, site.Username)
	// The record's ids bind it to one site (D-053): opening, changing,
	// closing and revoking an access whose record names another site are all
	// refused and change nothing.
	if hadPrior && (prior.SubscriptionID != site.SubscriptionID || prior.DomainID != site.DomainID || prior.Domain != site.Domain) {
		return plan, refuseFileAccess(transport.FileAccessRefusedAccountMismatch,
			"the access record names %s for another site (%s, domain %d); nothing was changed", site.Username, prior.Domain, prior.DomainID)
	}
	if req.Enabled {
		if refusal := fileAccessOwnRootRefusal(site, account, prior, hadPrior); refusal != nil {
			return plan, refusal
		}
		plan.entry.Domain = site.Domain
	}
	plan.viewAccount = account
	plan.viewNew = req.Enabled && !hadPrior
	// A root or unit left by an earlier end that could not finish (a session
	// that could not be ended, something still attached) is taken away by
	// the next close, so what is left stays for the next attempt.
	plan.viewRemove = !req.Enabled && (hadPrior || fileAccessViewLeft(site.Username))
	// The jail goes when the command line is turned off, and also when an
	// earlier turning off wrote the drop-in but a session stopped the jail's
	// removal: the next save takes it away.
	plan.viewDropJail = req.Enabled && !ssh && hadPrior && (prior.SSH || fileAccessJailLeft(fileaccess.ViewRoot(site.Username)))
	// alpha.118 (owner: what SSH needs is installed before SSH is turned
	// on): the command line is not turned on while the server lacks some of
	// its tools. An account that already has it keeps it; FTP and SFTP are
	// not affected.
	if ssh {
		if current, has := fileaccess.FindEntry(entries, site.Username); !has || !current.SSH {
			if refusal := refuseMissingJailTools(); refusal != nil {
				return plan, refusal
			}
		}
	}
	// Accounts that are gone (a deleted site) leave the record.
	var kept []fileaccess.Entry
	for _, e := range entries {
		other, lookupErr := fileAccessLookupAccount(e.Username)
		otherHome, homeErr := hostingpath.SiteHome(e.Domain)
		gone := errors.Is(lookupErr, errFileAccessNoAccount)
		if e.Username != site.Username && lookupErr != nil && !gone {
			// Review MINOR 2: whether the account is there could not be read;
			// nothing of it changes, and the change list says it is not known.
			plan.note("account", e.Username, "unknown", "whether the account still exists could not be read; its access is kept as it is")
			kept = append(kept, e)
			continue
		}
		if e.Username != site.Username && (gone || homeErr != nil || filepath.Clean(other.Home) != otherHome) {
			plan.note("account", e.Username, "remove", "the account no longer exists; its access is removed")
			// Only an account that is gone takes its root and unit with it:
			// an account of that name with another home is not this record's,
			// and nothing of it is touched.
			if gone && fileaccess.ValidUsername(e.Username) {
				plan.viewGone = append(plan.viewGone, e.Username)
				plan.note("view", fileaccess.ViewRoot(e.Username), "remove", "the account's own root and "+fileaccess.ViewUnitName(e.Username))
			}
			continue
		}
		kept = append(kept, e)
	}
	plan.entries = fileaccess.MergeEntry(kept, plan.entry, req.Enabled)
	// alpha.118 (D-044): read-only is the subscription's state, for every
	// account of it.
	for i := range plan.entries {
		if plan.entries[i].SubscriptionID == site.SubscriptionID {
			plan.entries[i].ReadOnly = req.ReadOnly
		}
	}
	for i := range plan.logins {
		if plan.logins[i].SubscriptionID == site.SubscriptionID {
			plan.logins[i].ReadOnly = req.ReadOnly
		}
	}
	if req.Enabled {
		// The folders below it (access/, the account's root) are made by the
		// Agent, root's and not writable by group or others.
		chroot := hostingpath.HostingBase()
		chain, statErr := fileAccessStatChain(fileaccess.ChrootChain(chroot))
		if statErr != nil {
			return plan, refuseFileAccess(transport.FileAccessRefusedChrootUnsafe, "inspect %s: %v", chroot, statErr)
		}
		if dir, reason := fileaccess.UnsafeChrootComponent(chain); dir != "" {
			return plan, refuseFileAccess(transport.FileAccessRefusedChrootUnsafe,
				"%s is %s, so OpenSSH and vsftpd cannot close accounts into %s; make it root-owned and not group/other writable (chown root:root %s; chmod go-w %s)",
				dir, reason, chroot, dir, dir)
		}
	}
	if sshdPresent {
		text, renderErr := fileaccess.RenderSSHDropIn(plan.entries, plan.logins)
		if renderErr != nil {
			return plan, refuseFileAccess(transport.FileAccessRefusedInvalid, "%v", renderErr)
		}
		if !exists || string(before) != text {
			plan.dropIn = &fileAccessFileWrite{path: fileaccess.SSHDropInPath, content: text, mode: 0o644, before: before, existed: exists}
			plan.note("file", fileaccess.SSHDropInPath, fileWriteAction(plan.dropIn), "OpenSSH: SFTP and SSH confinement")
		}
	}

	// Keys: a root-owned file per account.
	keysPath := filepath.Join(fileaccess.KeysDir, site.Username)
	keysBefore, keysExist, err := fileAccessReadFile(keysPath)
	if err != nil {
		return plan, refuseFileAccess(transport.FileAccessRefusedKeysOwner, "read %s: %v", keysPath, err)
	}
	keysState, keysBody := fileaccess.Classify(keysBefore, keysExist)
	if keysState == fileaccess.FileOwner {
		return plan, refuseFileAccess(transport.FileAccessRefusedKeysOwner,
			"%s was changed by hand; CelikPanel keeps it. Remove it or put CelikPanel's version back to manage keys here", keysPath)
	}
	keys, err := fileaccess.ParseKeysFile(keysBody)
	if err != nil {
		return plan, refuseFileAccess(transport.FileAccessRefusedKeysOwner, "read %s: %v", keysPath, err)
	}
	keys = mergeFileAccessKeys(keys, added, req.RemoveKeys)
	if req.RevokeCredentials {
		keys = nil
	}
	if len(keys) > fileaccess.MaxKeys {
		return plan, refuseFileAccess(transport.FileAccessRefusedInvalid, "at most %d keys per account", fileaccess.MaxKeys)
	}
	if len(keys) == 0 {
		if keysExist {
			plan.keys = &fileAccessFileWrite{path: keysPath, before: keysBefore, existed: true, remove: true}
		}
	} else if text := fileaccess.RenderKeysFile(keys, ssh); !keysExist || string(keysBefore) != text {
		plan.keys = &fileAccessFileWrite{path: keysPath, content: text, mode: 0o644, before: keysBefore, existed: keysExist}
	}
	if plan.keys != nil {
		plan.note("file", keysPath, fileWriteAction(plan.keys), fmt.Sprintf("%d SSH key(s)", len(keys)))
	}

	// The account itself.
	change := fileAccessAccountChange{name: account.Name, addGroup: !account.InSiteGroup}
	if shell := fileaccess.ShellFor(req.Enabled, ssh); account.Shell != shell {
		change.shell, change.before = shell, account.Shell
	}
	switch {
	case req.RevokeCredentials && (account.Password == fileaccess.PasswordSet || account.Password == fileaccess.PasswordLocked):
		// A locked hash would come back with a later unlock: replace it.
		change.restrict = "revoke"
	case !req.Enabled && account.Password == fileaccess.PasswordSet:
		change.restrict = "lock"
	case account.Password == fileaccess.PasswordEmpty:
		change.restrict = "clear"
	}
	switch {
	case !req.Enabled:
	case req.Password != "":
		change.grant = "set"
	case account.Password == fileaccess.PasswordLocked:
		change.grant = "unlock"
	case account.Password == fileaccess.PasswordDisabled:
		// Keys must work whatever UsePAM says: "*" is "no password",
		// "!" is "locked account".
		change.grant = "star"
	}
	plan.addAccountChange(change)

	// The subscription's other accounts: no command line without the right.
	for _, other := range req.Reconcile {
		if other.Username == site.Username || other.SubscriptionID != site.SubscriptionID {
			continue
		}
		otherAccount, otherRefusal := verifiedFileAccessAccount(other)
		if otherRefusal != nil {
			plan.note("account", other.Username, "keep", otherRefusal.detail)
			continue
		}
		existing, has := fileaccess.FindEntry(plan.entries, other.Username)
		reconcile := fileAccessAccountChange{name: otherAccount.Name, addGroup: !otherAccount.InSiteGroup}
		if shell := fileaccess.ShellFor(has, has && existing.SSH); otherAccount.Shell != shell {
			reconcile.shell, reconcile.before = shell, otherAccount.Shell
		}
		if otherAccount.Password == fileaccess.PasswordEmpty {
			reconcile.restrict = "clear"
		}
		plan.addAccountChange(reconcile)
	}

	// The account's own root and, with the command line, its jail in it.
	if req.Enabled {
		root := fileaccess.ViewRoot(site.Username)
		action := "update"
		if plan.viewNew {
			action = "create"
		}
		plan.note("view", root, action, "the account's own root; the site's folder attached as "+fileaccess.StartDirFor(plan.entry)+
			" by "+fileaccess.ViewUnitName(site.Username))
		if ssh {
			plan.viewJail = &fileAccessJailPlan{chroot: root, users: []fileaccess.JailUser{{Name: site.Username, UID: account.UID, GID: account.GID,
				Group: account.Group, Home: fileaccess.StartDirFor(plan.entry)}}}
			plan.note("jail", root, "update", "command-line tools for this account")
		}
	}
	if plan.viewRemove {
		plan.note("view", fileaccess.ViewRoot(site.Username), "remove", "the account's own root and "+fileaccess.ViewUnitName(site.Username))
	}
	if plan.viewDropJail {
		plan.note("jail", fileaccess.ViewRoot(site.Username), "remove", "command-line tools of this account")
	}

	planFileAccessFTP(ctx, plan)
	planFileAccessFail2ban(plan)
	return plan, nil
}

func (p *fileAccessPlan) addAccountChange(change fileAccessAccountChange) {
	if change.addGroup {
		p.note("account", change.name, "set", "group "+fileaccess.SiteGroup)
	}
	if change.shell != "" {
		p.note("account", change.name, "set", "login shell "+change.shell)
	}
	for _, op := range []string{change.restrict, change.grant} {
		switch op {
		case "set":
			p.note("account", change.name, "set", "new password")
		case "lock":
			p.note("account", change.name, "set", "password locked")
		case "unlock":
			p.note("account", change.name, "set", "password unlocked")
		case "clear":
			p.note("account", change.name, "set", "empty password replaced by no password")
		case "revoke":
			p.note("account", change.name, "set", "password removed (a new one is set when access is opened again)")
		case "star":
			p.note("account", change.name, "set", "locked account opened for keys only")
		}
	}
	if change.addGroup || change.shell != "" || change.restrict != "" || change.grant != "" {
		p.accounts = append(p.accounts, change)
	}
}

func mergeFileAccessKeys(current, added []fileaccess.Key, removeFingerprints []string) []fileaccess.Key {
	remove := map[string]bool{}
	for _, fingerprint := range removeFingerprints {
		remove[strings.TrimSpace(fingerprint)] = true
	}
	seen := map[string]bool{}
	var out []fileaccess.Key
	for _, key := range append(append([]fileaccess.Key(nil), current...), added...) {
		if remove[key.Fingerprint] || seen[key.Fingerprint] {
			continue
		}
		seen[key.Fingerprint] = true
		out = append(out, key)
	}
	return out
}

// planFileAccessFTP manages vsftpd only when its configuration is
// CelikPanel's (written when CelikPanel installed it), absent, or the vsftpd
// package's proven original (16 Dec 2026, beta bag: file_access_package.go).
// An owner's vsftpd.conf stays as it is; FTP is then reported, SFTP still
// works.
func planFileAccessFTP(ctx context.Context, plan *fileAccessPlan) {
	if !fileAccessCommandPresent("vsftpd") {
		plan.warn(transport.FileAccessWarnFTPNotInstalled)
		return
	}
	conf, _, err := renderFileAccessVsftpd(ctx, len(plan.logins) > 0)
	if err != nil {
		plan.warn(transport.FileAccessWarnFTPRejected)
		plan.note("service", "vsftpd", "keep", err.Error())
		return
	}
	confWrite, confState, confErr := planPackageFileWrite(ctx, fileaccess.VsftpdConfPath, conf, 0o600)
	if confErr == nil && confState == fileaccess.FileOwner {
		plan.warn(transport.FileAccessWarnFTPOwnerConfig)
		return
	}
	plan.ftpManaged = true
	if cert, _, _ := fileAccessCertificate(false); cert == transport.FileAccessCertSelfSigned {
		plan.warn(transport.FileAccessWarnFTPSelfSigned)
	}
	add := func(write *fileAccessFileWrite, restart bool, what string) {
		if write == nil {
			return
		}
		plan.ftp = append(plan.ftp, write)
		plan.ftpRestart = plan.ftpRestart || restart
		plan.note("file", write.path, fileWriteAction(write), what)
	}
	if confErr == nil {
		add(confWrite, true, "vsftpd: FTP over TLS")
	}
	if write, state, err := planPackageFileWrite(ctx, fileaccess.VsftpdPAMPath, fileaccess.RenderVsftpdPAM(fileAccessFamily()), 0o644); err == nil {
		if state == fileaccess.FileOwner {
			plan.warn(transport.FileAccessWarnFTPOwnerConfig)
		}
		add(write, true, "PAM: FTP sign-in")
	}
	list, err := fileaccess.RenderVsftpdUserList(plan.entries, plan.logins)
	if err == nil {
		if write, _, err := planFileWrite(fileaccess.VsftpdUserList, list, 0o600); err == nil {
			add(write, false, "FTP accounts")
		}
	}
	wanted := map[string]bool{}
	for _, e := range plan.entries {
		path := filepath.Join(fileaccess.VsftpdUserConfDir, e.Username)
		wanted[path] = true
		text, renderErr := fileaccess.RenderVsftpdUserConf(e)
		if renderErr != nil {
			continue
		}
		if write, _, err := planFileWrite(path, text, 0o600); err == nil {
			add(write, false, "FTP folder of "+e.Username)
		}
	}
	for _, l := range plan.logins {
		path := filepath.Join(fileaccess.VsftpdUserConfDir, l.Login)
		wanted[path] = true
		text, renderErr := fileaccess.RenderVsftpdLoginConf(l)
		if renderErr != nil {
			continue
		}
		if write, _, err := planFileWrite(path, text, 0o600); err == nil {
			add(write, false, "FTP login "+l.Login)
		}
	}
	if names, err := os.ReadDir(fileaccess.VsftpdUserConfDir); err == nil {
		for _, name := range names {
			path := filepath.Join(fileaccess.VsftpdUserConfDir, name.Name())
			if wanted[path] {
				continue
			}
			if write, err := planFileRemove(path); err == nil {
				add(write, false, "FTP folder of a removed account")
			}
		}
	}
}

func renderFileAccessVsftpd(ctx context.Context, logins bool) (string, fileaccess.ManagedState, error) {
	before, exists, err := fileAccessReadFile(fileaccess.VsftpdConfPath)
	if err != nil {
		return "", "", err
	}
	state, _ := fileaccess.Classify(before, exists)
	_, certFile, keyFile := fileAccessCertificate(false)
	if certFile == "" {
		// No certificate yet: the self-signed one is made at apply time.
		certFile, keyFile = fileaccess.SelfSignedCert, fileaccess.SelfSignedKey
	}
	conf, err := fileaccess.RenderVsftpdConf(fileaccess.VsftpdParams{
		CertFile: certFile, KeyFile: keyFile, SecureChrootDir: fileaccess.SecureChrootDirFor(fileAccessFamily()),
		Logins: logins, NoSeccomp: fileaccess.VsftpdNeedsNoSeccomp(fileAccessFamily()),
	})
	return conf, state, err
}

func planFileAccessFail2ban(plan *fileAccessPlan) {
	if !fileAccessCommandPresent("fail2ban-client") {
		plan.warn(transport.FileAccessWarnFail2banMissing)
		return
	}
	if !plan.ftpManaged {
		return
	}
	write, state, err := planFileWrite(fileaccess.Fail2banJailPath, fileaccess.RenderFail2banJail(), 0o644)
	if err != nil || state == fileaccess.FileOwner {
		plan.warn(transport.FileAccessWarnFail2banOwner)
		return
	}
	if write != nil {
		plan.fail2ban = write
		plan.note("file", write.path, fileWriteAction(write), "Fail2ban: ban repeated FTP sign-in failures")
	}
}

// ---------------------------------------------------------------------------
// Apply

func writeFileAccessFile(write *fileAccessFileWrite) error {
	if write.remove {
		return fileAccessRemoveFile(write.path)
	}
	return fileAccessWriteFile(write.path, []byte(write.content), write.mode)
}

func restoreFileAccessFile(write *fileAccessFileWrite) error {
	if write == nil {
		return nil
	}
	if !write.existed {
		return fileAccessRemoveFile(write.path)
	}
	return fileAccessWriteFile(write.path, write.before, write.mode|0o600)
}

func executeFileAccessPlan(ctx context.Context, plan *fileAccessPlan) *fileAccessRefusal {
	if needGroup(plan.accounts) {
		if out, err := fileAccessRun(ctx, nil, "groupadd", "-r", "-f", fileaccess.SiteGroup); err != nil {
			return refuseFileAccess(transport.FileAccessRefusedAccountChange, "create group %s: %s", fileaccess.SiteGroup, firstLine(string(out)))
		}
	}
	// What takes a way in away (group, no-login shell, lock) comes before
	// the drop-in; what opens one (password, command line) only after sshd
	// has proved the confinement. An account is never open outside its jail.
	if refusal := applyFileAccessAccounts(ctx, plan, false); refusal != nil {
		return putBackFileAccessAccounts(ctx, plan, refusal)
	}
	// The account's own root, made and proved before anything names it
	// (file_access_view.go). A failure takes a root this change made away
	// again; the account's access is not opened. A refusal from here to the
	// drop-in's proof also takes away a command-line jail this change made in
	// a root that stays, and puts the accounts back (putBackFileAccessAccounts):
	// a refused change leaves everything as it was.
	jailNew := false
	putBackView := func(refusal *fileAccessRefusal) *fileAccessRefusal {
		if jailNew {
			if err := removeFileAccessJailTop(plan.viewJail.chroot); err != nil {
				refusal.detail += "; taking the new command-line tools away failed: " + err.Error()
			}
		}
		if plan.viewNew {
			if err := detachFileAccessView(ctx, plan.entry.Username); err != nil {
				refusal.detail += "; taking the new root away failed: " + err.Error()
			}
		}
		return putBackFileAccessAccounts(ctx, plan, refusal)
	}
	if plan.req.Enabled {
		if err := fileAccessViewPrepare(plan.entry, plan.viewAccount.GID); err != nil {
			return putBackView(refuseFileAccess(transport.FileAccessRefusedView, "prepare %s: %v", fileaccess.ViewRoot(plan.entry.Username), err))
		}
		if _, err := attachFileAccessView(ctx, plan.entry); err != nil {
			code := transport.FileAccessRefusedView
			if errors.Is(err, errFileAccessViewUnitOwner) {
				code = transport.FileAccessRefusedViewUnitOwner
			}
			return putBackView(refuseFileAccess(code, "attach the site's folder: %v", err))
		}
	}
	if jail := plan.viewJail; jail != nil {
		jailNew = !plan.viewNew && !fileAccessJailLeft(jail.chroot)
		missing, noDevices, err := fileAccessEnsureJail(jail.chroot, jail.users)
		if err != nil {
			return putBackView(refuseFileAccess(transport.FileAccessRefusedJail, "prepare the command-line jail in %s: %v", jail.chroot, err))
		}
		if len(missing) > 0 {
			plan.warn(transport.FileAccessWarnJailMissing)
			plan.note("jail", jail.chroot, "keep", "not on this server: "+strings.Join(missing, ", "))
		}
		if noDevices {
			plan.warn(transport.FileAccessWarnJailNoDevices)
		}
	}
	if plan.keys != nil {
		if err := writeFileAccessFile(plan.keys); err != nil {
			return putBackView(refuseFileAccess(transport.FileAccessRefusedKeysOwner, "write %s: %v", plan.keys.path, err))
		}
	}
	if plan.dropIn != nil {
		if refusal := applyFileAccessDropIn(ctx, plan); refusal != nil {
			if restoreErr := restoreFileAccessFile(plan.keys); restoreErr != nil {
				log.Printf("file access: put the keys file back: %v", restoreErr)
			}
			return putBackView(refusal)
		}
	}
	// The account's open sign-in sessions end before its folder is detached
	// or anything of its root is removed (file_access_sessions.go): access
	// off, the command line off, and a transfer's revocation. Every step that
	// closes NEW sign-ins comes first (D-053, 14 December 2026): the lock and
	// the shell and the keys file above, the drop-in and its reload above,
	// then FTP's own files and, for a transfer, the additional FTP logins'
	// passwords here. The site's own programs keep running. A session that
	// cannot be ended makes the change incomplete, not refused: new sign-ins
	// are closed, the folder stays attached until it ends, nothing of the
	// root is removed, and a repeated save goes on.
	closing := plan.viewRemove || plan.viewDropJail || plan.req.RevokeCredentials
	var loginsErr error
	if closing {
		applyFileAccessFTP(ctx, plan)
		if plan.req.RevokeCredentials {
			// alpha.128: after a transfer the site's additional FTP logins
			// lose their passwords too (the new owner sets new ones or
			// removes them).
			loginsErr = revokeFTPLoginsOfSite(ctx, plan.entry.Username)
		}
		if err := fileAccessEndSessions(ctx, plan.entry.Username); err != nil {
			plan.incomplete = transport.FileAccessIncompleteSessionsOpen
			switch {
			case plan.req.RevokeCredentials:
				plan.incompleteClosed = transport.FileAccessClosedCredentials
			case plan.viewRemove:
				plan.incompleteClosed = transport.FileAccessClosedSignIn
			default:
				plan.incompleteClosed = transport.FileAccessClosedCommandLine
			}
			plan.incompleteDetail = err.Error() + "; new sign-ins are closed; the account's folder stays attached and nothing of its root was removed until the session ends"
			plan.note("view", fileaccess.ViewRoot(plan.entry.Username), "keep", plan.incompleteDetail)
			// What the change opens beside the closing (a new password while
			// only the command line goes) is still given.
			if refusal := applyFileAccessAccounts(ctx, plan, true); refusal != nil {
				return refusal
			}
			applyFileAccessFail2ban(ctx, plan)
			if loginsErr != nil {
				return refuseFileAccess(transport.FileAccessRefusedAccountChange, "%v", loginsErr)
			}
			return nil
		}
	}
	// The drop-in no longer names what goes now.
	// A root or a jail that could not be removed yet (something of the
	// account still runs in it or keeps changing it, or it holds more than
	// one walk goes through) is said as such: sign-in is already closed, and
	// a repeated save goes on from where this one stopped.
	if plan.viewRemove {
		if err := detachFileAccessView(ctx, plan.entry.Username); err != nil {
			log.Printf("file access: take the root of %s away: %v", plan.entry.Username, err)
			plan.note("view", fileaccess.ViewRoot(plan.entry.Username), "keep", err.Error())
			plan.warn(transport.FileAccessWarnRootLeft)
		}
	}
	if plan.viewDropJail {
		if err := removeFileAccessJailTop(fileaccess.ViewRoot(plan.entry.Username)); err != nil {
			log.Printf("file access: take the command-line tools out of the root of %s: %v", plan.entry.Username, err)
			plan.note("view", fileaccess.ViewRoot(plan.entry.Username), "keep", err.Error())
			plan.warn(transport.FileAccessWarnRootLeft)
		}
	}
	// Accounts that are gone have no session left to end; their unit and
	// root go by the same rule (review A-M2 a). What cannot go now is noted
	// and tried again at the next save.
	for _, gone := range plan.viewGone {
		if err := detachFileAccessView(ctx, gone); err != nil {
			log.Printf("file access: take the root of the gone account %s away: %v", gone, err)
			plan.note("view", fileaccess.ViewRoot(gone), "keep", err.Error())
		}
	}
	if refusal := applyFileAccessAccounts(ctx, plan, true); refusal != nil {
		return refusal
	}
	if plan.req.Enabled {
		if out, err := fileAccessRun(ctx, nil, "sshd", "-T", "-C", sshdConnectionSpec(plan.entry.Username)); err == nil &&
			effectiveSSHDValue(string(out), "passwordauthentication") == "no" {
			plan.warn(transport.FileAccessWarnPasswordAuthOff)
		}
	}
	if !closing {
		applyFileAccessFTP(ctx, plan)
	}
	applyFileAccessFail2ban(ctx, plan)
	if loginsErr != nil {
		return refuseFileAccess(transport.FileAccessRefusedAccountChange, "%v", loginsErr)
	}
	return nil
}

func needGroup(changes []fileAccessAccountChange) bool {
	for _, change := range changes {
		if change.addGroup {
			return true
		}
	}
	return false
}

// applyFileAccessAccounts runs the restricting changes (grant=false) or the
// granting ones (grant=true) of every account in the plan.
func applyFileAccessAccounts(ctx context.Context, plan *fileAccessPlan, grant bool) *fileAccessRefusal {
	for _, change := range plan.accounts {
		if change.addGroup && !grant {
			if out, err := fileAccessRun(ctx, nil, "usermod", "-a", "-G", fileaccess.SiteGroup, change.name); err != nil {
				return refuseFileAccess(transport.FileAccessRefusedAccountChange, "add %s to %s: %s", change.name, fileaccess.SiteGroup, firstLine(string(out)))
			}
		}
		if change.shell != "" && (change.shell != fileaccess.NoLoginShell) == grant {
			if out, err := fileAccessRun(ctx, nil, "usermod", "-s", change.shell, change.name); err != nil {
				return refuseFileAccess(transport.FileAccessRefusedAccountChange, "set the login shell of %s: %s", change.name, firstLine(string(out)))
			}
			if !grant && change.before != "" {
				plan.restricted = append(plan.restricted, fileAccessRestricted{name: change.name, shell: change.before})
			}
		}
		var out []byte
		var err error
		op := change.restrict
		if grant {
			op = change.grant
		}
		switch op {
		case "set":
			// chpasswd hashes with the system's own method (yescrypt or
			// SHA-512). The password reaches it on stdin only.
			out, err = fileAccessRun(ctx, []byte(change.name+":"+plan.req.Password+"\n"), "chpasswd")
		case "unlock":
			out, err = fileAccessRun(ctx, nil, "usermod", "-U", change.name)
		case "lock":
			out, err = fileAccessRun(ctx, nil, "usermod", "-L", change.name)
		case "star", "clear", "revoke":
			out, err = fileAccessRun(ctx, nil, "usermod", "-p", "*", change.name)
		}
		if err != nil {
			// chpasswd output never carries the password; keep one line.
			return refuseFileAccess(transport.FileAccessRefusedAccountChange, "change the password state of %s: %s", change.name, firstLine(string(out)))
		}
		if op == "lock" && !grant {
			plan.restricted = append(plan.restricted, fileAccessRestricted{name: change.name, locked: true})
		}
	}
	return nil
}

// putBackFileAccessAccounts puts back, in reverse, what the restricting step
// of a refused change made (the real-system check of 14 December 2026, F6
// part 2: a refused SSH configuration left the account with no shell while
// every page said "Access is open"): the login shell it had, and the
// password a lock closed (usermod -U takes off exactly the "!" usermod -L
// put on). Two restricting steps stay, as they only close: the membership
// of the site group, which SSH refuses outside the drop-in's own blocks, and
// an empty password replaced by no password (or a transfer's revocation).
// What could not be put back is added to the refusal's detail.
func putBackFileAccessAccounts(ctx context.Context, plan *fileAccessPlan, refusal *fileAccessRefusal) *fileAccessRefusal {
	if len(plan.restricted) == 0 {
		return refusal
	}
	failed := false
	for i := len(plan.restricted) - 1; i >= 0; i-- {
		r := plan.restricted[i]
		var out []byte
		var err error
		if r.locked {
			out, err = fileAccessRun(ctx, nil, "usermod", "-U", r.name)
		} else {
			out, err = fileAccessRun(ctx, nil, "usermod", "-s", r.shell, r.name)
		}
		if err != nil {
			failed = true
			refusal.detail += fmt.Sprintf("; putting back the account %s failed: %s", r.name, firstLine(string(out)))
		}
	}
	plan.restricted = nil
	if !failed {
		refusal.detail += "; the accounts' login shells and passwords are as they were"
	}
	return refusal
}

func sshdConnectionSpec(username string) string {
	return "user=" + username + ",host=localhost,addr=127.0.0.1"
}

func effectiveSSHDValue(output, key string) string {
	for _, line := range strings.Split(output, "\n") {
		name, value, ok := strings.Cut(strings.TrimSpace(line), " ")
		if ok && strings.EqualFold(name, key) {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

// applyFileAccessDropIn writes the drop-in, proves sshd accepts it and
// applies it to the account, and reloads sshd. Any failed proof puts the
// previous file back.
func applyFileAccessDropIn(ctx context.Context, plan *fileAccessPlan) *fileAccessRefusal {
	return applySSHDropInWrite(ctx, plan, plan.entry.Username, fileaccess.ExpectedSSHDEffective(plan.entry, plan.req.Enabled))
}

// applySSHDropInWrite writes plan.dropIn, proves sshd accepts it and applies
// want to the named account, and reloads sshd. Any failed proof puts the
// previous file back.
func applySSHDropInWrite(ctx context.Context, plan *fileAccessPlan, username string, want map[string]string) *fileAccessRefusal {
	write := plan.dropIn
	if err := writeFileAccessFile(write); err != nil {
		return refuseFileAccess(transport.FileAccessRefusedSSHDRejected, "write %s: %v", write.path, err)
	}
	restore := func(code, format string, args ...any) *fileAccessRefusal {
		refusal := refuseFileAccess(code, format, args...)
		if err := restoreFileAccessFile(write); err != nil {
			refusal.detail += fmt.Sprintf("; putting the previous %s back failed: %v (check it with sshd -t)", write.path, err)
		} else if out, err := fileAccessRun(ctx, nil, "sshd", "-t"); err != nil {
			refusal.detail += "; the previous file is back but sshd -t still reports: " + firstLine(string(out))
		} else {
			refusal.detail += "; the previous file is back and sshd accepts it"
		}
		return refusal
	}
	if out, err := fileAccessRun(ctx, nil, "sshd", "-t"); err != nil {
		return restore(transport.FileAccessRefusedSSHDRejected, "sshd refused the configuration: %s", firstLine(string(out)))
	}
	out, err := fileAccessRun(ctx, nil, "sshd", "-T", "-C", sshdConnectionSpec(username))
	if err != nil {
		return restore(transport.FileAccessRefusedSSHDRejected, "sshd could not show its effective configuration: %s", firstLine(string(out)))
	}
	if err := fileaccess.CheckSSHDEffective(string(out), want); err != nil {
		return restore(transport.FileAccessRefusedSSHDInclude,
			"%v. The server's /etc/ssh/sshd_config must read the drop-in folder: add the line \"Include /etc/ssh/sshd_config.d/*.conf\" at its top", err)
	}
	for _, unit := range fileAccessSSHUnits {
		if !fileAccessUnitActive(ctx, unit) {
			continue
		}
		if out, err := fileAccessRun(ctx, nil, "systemctl", "reload", unit); err != nil {
			return restore(transport.FileAccessRefusedSSHDRejected, "reload %s: %s", unit, firstLine(string(out)))
		}
		plan.note("service", unit, "reload", "")
	}
	return nil
}

func applyFileAccessFTP(ctx context.Context, plan *fileAccessPlan) {
	if !plan.ftpManaged || len(plan.ftp) == 0 {
		return
	}
	if _, certFile, _ := fileAccessCertificate(true); certFile == "" {
		plan.ftpFailed = true
		plan.warn(transport.FileAccessWarnFTPRejected)
		plan.note("service", "vsftpd", "keep", "no certificate for FTP over TLS could be prepared")
		return
	}
	_ = fileAccessEnsureDir(fileaccess.SecureChrootDirFor(fileAccessFamily()), 0o755)
	_ = fileAccessEnsureDir(fileaccess.VsftpdUserConfDir, 0o755)
	fileAccessEnsureLogFile()
	var written []*fileAccessFileWrite
	takesOver := false
	rollback := func(reason string) {
		plan.ftpFailed = true
		for i := len(written) - 1; i >= 0; i-- {
			if err := restoreFileAccessFile(written[i]); err != nil {
				log.Printf("file access: put %s back: %v", written[i].path, err)
			}
		}
		if plan.ftpRestart {
			_, _ = fileAccessRun(ctx, nil, "systemctl", "try-restart", "vsftpd.service")
		}
		plan.warn(transport.FileAccessWarnFTPRejected)
		plan.note("service", "vsftpd", "keep", reason+"; the previous FTP configuration is back")
	}
	for _, write := range plan.ftp {
		if write.packageOriginal {
			held, err := keepFileAccessPackageOriginal(write.path, write.before, write.mode)
			if err != nil {
				rollback(vsftpdPackageOriginalNotKeptNote(write.path, err))
				return
			}
			log.Printf("file access: %s", vsftpdPackageOriginalKeptNote(write.path, held))
			takesOver = takesOver || write.path == fileaccess.VsftpdConfPath
		}
		if err := writeFileAccessFile(write); err != nil {
			rollback(fmt.Sprintf("write %s: %v", write.path, err))
			return
		}
		written = append(written, write)
	}
	if !plan.ftpRestart {
		return
	}
	if out, err := fileAccessRun(ctx, nil, "systemctl", "enable", "vsftpd.service"); err != nil {
		log.Printf("file access: enable vsftpd: %s", firstLine(string(out)))
	}
	if out, err := fileAccessRun(ctx, nil, "systemctl", "restart", "vsftpd.service"); err != nil {
		rollback("vsftpd did not start with the new configuration: " + firstLine(string(out)))
		return
	}
	if err := fileAccessProbeFTP(ctx); err != nil {
		rollback("vsftpd did not answer FTP over TLS: " + err.Error())
		return
	}
	plan.note("service", "vsftpd.service", "restart", "answers FTP over TLS")
	plan.ftpTakenOver = takesOver
}

func applyFileAccessFail2ban(ctx context.Context, plan *fileAccessPlan) {
	// A jail for an FTP service that was just put back would watch nothing.
	if plan.fail2ban == nil || plan.ftpFailed {
		return
	}
	if err := writeFileAccessFile(plan.fail2ban); err != nil {
		plan.warn(transport.FileAccessWarnFail2banFailed)
		return
	}
	if out, err := fileAccessRun(ctx, nil, "fail2ban-client", "-t"); err != nil {
		_ = restoreFileAccessFile(plan.fail2ban)
		plan.warn(transport.FileAccessWarnFail2banFailed)
		plan.note("service", "fail2ban", "keep", "fail2ban refused the jail: "+firstLine(string(out)))
		return
	}
	if fileAccessUnitActive(ctx, "fail2ban.service") {
		if out, err := fileAccessRun(ctx, nil, "fail2ban-client", "reload"); err != nil {
			_ = restoreFileAccessFile(plan.fail2ban)
			_, _ = fileAccessRun(ctx, nil, "fail2ban-client", "reload")
			plan.warn(transport.FileAccessWarnFail2banFailed)
			plan.note("service", "fail2ban", "keep", "fail2ban did not reload: "+firstLine(string(out)))
			return
		}
		plan.note("service", "fail2ban.service", "reload", "")
	}
}

// probeFileAccessFTP proves vsftpd answers and upgrades the connection to
// TLS: 220 greeting, AUTH TLS -> 234, then a TLS handshake.
func probeFileAccessFTP(ctx context.Context) error {
	var last error
	for attempt := 0; attempt < 5; attempt++ {
		if attempt > 0 {
			fileAccessSleep(time.Second)
		}
		if last = probeFileAccessFTPOnce(ctx); last == nil {
			return nil
		}
	}
	return last
}

func probeFileAccessFTPOnce(ctx context.Context) error {
	dialer := net.Dialer{Timeout: 5 * time.Second}
	conn, err := dialer.DialContext(ctx, "tcp", "127.0.0.1:21")
	if err != nil {
		return err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(10 * time.Second))
	reader := bufio.NewReader(conn)
	if line, err := readFTPReply(reader); err != nil || !strings.HasPrefix(line, "220") {
		return fmt.Errorf("no FTP greeting (%q, %v)", line, err)
	}
	if _, err := conn.Write([]byte("AUTH TLS\r\n")); err != nil {
		return err
	}
	if line, err := readFTPReply(reader); err != nil || !strings.HasPrefix(line, "234") {
		return fmt.Errorf("AUTH TLS was not accepted (%q, %v)", line, err)
	}
	// Only the handshake is proved here; the certificate's name is checked
	// by the client, which knows the host name it connects to.
	client := tls.Client(conn, &tls.Config{InsecureSkipVerify: true, MinVersion: tls.VersionTLS12}) //nolint:gosec
	if err := client.HandshakeContext(ctx); err != nil {
		return fmt.Errorf("TLS handshake: %w", err)
	}
	_, _ = client.Write([]byte("QUIT\r\n"))
	return nil
}

func readFTPReply(reader *bufio.Reader) (string, error) {
	line, err := reader.ReadString('\n')
	if err != nil {
		return line, err
	}
	// A multi-line reply ("220-...") ends with "220 ...".
	if len(line) >= 4 && line[3] == '-' {
		code := line[:3]
		for {
			next, err := reader.ReadString('\n')
			if err != nil {
				return next, err
			}
			if strings.HasPrefix(next, code+" ") {
				return next, nil
			}
		}
	}
	return line, nil
}

// ---------------------------------------------------------------------------
// State

// fileAccessClosingLeft says which closing is not finished on the server: an
// account without access whose root is still there (sign_in), or an account
// with access but without the command line whose root still holds the
// command line's folders (command_line).
func fileAccessClosingLeft(username string, enabled, ssh bool) string {
	if !fileaccess.ValidUsername(username) {
		return ""
	}
	switch {
	case !enabled:
		if fileAccessViewLeft(username) {
			return transport.FileAccessClosedSignIn
		}
	case !ssh:
		if fileAccessJailLeft(fileaccess.ViewRoot(username)) {
			return transport.FileAccessClosedCommandLine
		}
	}
	return ""
}

func readFileAccessState(ctx context.Context, site transport.FileAccessSite) transport.FileAccessStateResponse {
	var resp transport.FileAccessStateResponse
	account := transport.FileAccessAccount{
		Username: site.Username,
		Password: string(fileaccess.PasswordNone),
		KeysFile: transport.FileAccessFileAbsent,
		Keys:     []transport.FileAccessKey{},
	}
	if fileaccess.ValidDomainName(site.Domain) {
		// Access opened now starts in the account's own root.
		account.ChrootDir, account.StartDir = fileaccess.ViewRoot(site.Username), "/"+site.Domain
	}
	entries, _, dropInState, _, _, entriesErr := readFileAccessEntries()
	host, hostErr := fileAccessLookupAccount(site.Username)
	if err := hostErr; err == nil {
		account.Exists = true
		siteHome, homeErr := hostingpath.SiteHome(site.Domain)
		account.HomeMatches = homeErr == nil && filepath.Clean(host.Home) == siteHome
		account.ShellUsable = fileaccess.UsableShell(host.Shell)
		account.Password = string(host.Password)
		account.InSiteGroup = host.InSiteGroup
	} else if !errors.Is(err, errFileAccessNoAccount) {
		// Review SF4: not known, never "no account".
		account.Unreadable = true
		resp.Error = err.Error()
	}
	if entry, ok := fileaccess.FindEntry(entries, site.Username); ok && entry.SubscriptionID == site.SubscriptionID && entry.DomainID == site.DomainID {
		account.Enabled = true
		account.SSH = entry.SSH
		// What the host has, not what the Panel thinks (docs/FILE-ACCESS-VIEW.md).
		account.ChrootDir = fileaccess.ChrootFor(entry)
		account.StartDir = fileaccess.StartDirFor(entry)
		account.Layout = fileAccessLayoutOf(entry)
	}
	// D-053 (14 December 2026): a closing that is not finished is read from
	// the server, so the screen shows access neither as open nor as fully
	// closed.
	account.Closing = fileAccessClosingLeft(site.Username, account.Enabled, account.SSH)
	account.LastRefused = fileAccessLastRefusal(site.Username)
	keysBefore, keysExist, err := fileAccessReadFile(filepath.Join(fileaccess.KeysDir, site.Username))
	if err != nil {
		account.KeysFile = transport.FileAccessFileUnreadable
	} else {
		state, body := fileaccess.Classify(keysBefore, keysExist)
		account.KeysFile = string(state)
		if keys, err := fileaccess.ParseKeysFile(body); err == nil {
			for _, key := range keys {
				account.Keys = append(account.Keys, transport.FileAccessKey{Type: key.Type, Fingerprint: key.Fingerprint, Comment: key.Comment})
			}
		}
	}
	resp.Account = account

	server := transport.FileAccessServer{
		SSHDropIn:              string(dropInState),
		PasswordAuthentication: "unknown",
		FTPConfig:              transport.FileAccessFileAbsent,
		FTPCertificate:         transport.FileAccessCertNone,
		FTPPassiveMin:          fileaccess.PassiveMin,
		FTPPassiveMax:          fileaccess.PassiveMax,
	}
	if entriesErr != nil {
		server.SSHDropIn = transport.FileAccessFileUnreadable
	}
	server.SSHDPresent = fileAccessCommandPresent("sshd")
	if server.SSHDPresent {
		if out, err := fileAccessRun(ctx, nil, "sshd", "-T", "-C", sshdConnectionSpec(site.Username)); err == nil {
			if value := effectiveSSHDValue(string(out), "passwordauthentication"); value != "" {
				server.PasswordAuthentication = value
			}
			for _, line := range strings.Split(string(out), "\n") {
				var port int
				if _, err := fmt.Sscanf(strings.ToLower(strings.TrimSpace(line)), "port %d", &port); err == nil && port > 0 {
					server.SSHPorts = append(server.SSHPorts, port)
				}
			}
		}
	}
	server.JailChecked = true
	server.JailMissing = fileAccessJailMissing()
	server.PackageFamily = fileAccessFamily()
	server.JailPackages, server.JailUnknown = fileaccess.JailPackagesFor(server.PackageFamily, server.JailMissing)
	server.FTPInstalled = fileAccessCommandPresent("vsftpd")
	if server.FTPInstalled {
		server.FTPConfig = fileAccessFTPConfig(ctx)
		server.FTPActive = fileAccessUnitActive(ctx, "vsftpd.service")
		if server.FTPConfig == transport.FileAccessFileManaged {
			kind, certFile, _ := fileAccessCertificate(false)
			server.FTPCertificate = kind
			if certFile != "" {
				server.FTPCertificateName, server.FTPCertificateSHA256 = describeFileAccessCertificate(certFile)
			}
		}
	}
	server.Fail2banInstalled = fileAccessCommandPresent("fail2ban-client")
	if server.Fail2banInstalled && fileAccessUnitActive(ctx, "fail2ban.service") {
		_, err := fileAccessRun(ctx, nil, "fail2ban-client", "status", "sshd")
		server.Fail2banSSHD = err == nil
		_, err = fileAccessRun(ctx, nil, "fail2ban-client", "status", "vsftpd")
		server.Fail2banFTP = err == nil
	}
	if accounts, err := fileAccessListAccounts(); err == nil {
		sshAccounts := map[string]bool{}
		for _, e := range entries {
			if e.SSH {
				sshAccounts[e.Username] = true
			}
		}
		for _, a := range accounts {
			server.SiteUsersTotal++
			if fileaccess.UsableShell(a.Shell) && !sshAccounts[a.Name] {
				server.SiteUsersWithShell++
			}
			if !a.InSiteGroup {
				server.SiteUsersOutsideGroup++
			}
		}
	}
	resp.Server = server
	return resp
}

// isFileAccessSiteHome: an account belongs to hosting when its home lies in
// the sites tree (a site's home is <sites>/<domain>).
func isFileAccessSiteHome(home string) bool {
	return hostingpath.InSitesTree(filepath.Clean(home))
}

// ---------------------------------------------------------------------------
// Site deletion and vsftpd installation

// forgetFileAccessAccount removes a deleted site's account from the access
// record and its key and FTP files once more after the account is gone. Best
// effort: the deletion took the line away before it ended the account's
// processes (forgetFileAccessAccountLine), and the next change of any account
// removes a stale entry too.
func forgetFileAccessAccount(username string) {
	if err := forgetFileAccessAccountLine(username); err != nil {
		log.Printf("file access: %v", err)
	}
}

// forgetFileAccessAccountLine takes the account's line out of the file
// access record: its keys file, its FTP file, its SSH line and its line in
// the FTP user list (14 December 2026, review S6: a site's deletion does it
// before it ends the account's processes, so no new session starts). A
// record the server owner changed by hand is theirs and is left; the
// account's lock closes its sign-in all the same.
func forgetFileAccessAccountLine(username string) error {
	if !fileaccess.ValidUsername(username) {
		return nil
	}
	fileAccessMu.Lock()
	defer fileAccessMu.Unlock()
	return forgetFileAccessAccountLineLocked(username)
}

// forgetFileAccessAccountLineLocked is forgetFileAccessAccountLine for a
// caller that holds fileAccessMu.
func forgetFileAccessAccountLineLocked(username string) error {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	for _, path := range []string{filepath.Join(fileaccess.KeysDir, username), filepath.Join(fileaccess.VsftpdUserConfDir, username)} {
		write, err := planFileRemove(path)
		if err != nil {
			return fmt.Errorf("remove %s: %w", path, err)
		}
		if write != nil {
			if err := writeFileAccessFile(write); err != nil {
				return fmt.Errorf("remove %s: %w", path, err)
			}
		}
	}
	entries, logins, state, before, exists, err := readFileAccessEntries()
	if err != nil {
		return fmt.Errorf("read the file access record: %w", err)
	}
	if state != fileaccess.FileManaged {
		if exists {
			log.Printf("file access: %s was changed by hand; the line of %s is left in it (the account is locked)", fileaccess.SSHDropInPath, username)
		}
		return nil
	}
	if _, ok := fileaccess.FindEntry(entries, username); !ok {
		return nil
	}
	remaining := fileaccess.MergeEntry(entries, fileaccess.Entry{Username: username}, false)
	text, err := fileaccess.RenderSSHDropIn(remaining, logins)
	if err != nil {
		return fmt.Errorf("write the file access record without %s: %w", username, err)
	}
	write := &fileAccessFileWrite{path: fileaccess.SSHDropInPath, content: text, mode: 0o644, before: before, existed: exists}
	if err := writeFileAccessFile(write); err != nil {
		return fmt.Errorf("remove %s from %s: %w", username, write.path, err)
	}
	if out, err := fileAccessRun(ctx, nil, "sshd", "-t"); err != nil {
		_ = restoreFileAccessFile(write)
		return fmt.Errorf("sshd refused the drop-in without %s (%s); the previous file is put back", username, firstLine(string(out)))
	}
	list, err := fileaccess.RenderVsftpdUserList(remaining, logins)
	if err != nil {
		return fmt.Errorf("write the FTP user list without %s: %w", username, err)
	}
	listWrite, _, err := planFileWrite(fileaccess.VsftpdUserList, list, 0o600)
	if err != nil {
		return fmt.Errorf("write the FTP user list without %s: %w", username, err)
	}
	if listWrite != nil {
		if err := writeFileAccessFile(listWrite); err != nil {
			return fmt.Errorf("write the FTP user list without %s: %w", username, err)
		}
	}
	for _, unit := range fileAccessSSHUnits {
		if fileAccessUnitActive(ctx, unit) {
			_, _ = fileAccessRun(ctx, nil, "systemctl", "reload", unit)
		}
	}
	return nil
}

// prepareInstalledVsftpd adopts vsftpd right after CelikPanel installed it:
// the package's own configuration (plain FTP, every local account) is
// replaced by CelikPanel's (TLS only, nobody listed yet) before the
// firewall opens port 21, and a running daemon is restarted with it. The
// distro file is kept next to it. held: the package start guard keeps the
// unit masked and stopped, so there is nothing to restart.
//
// vsftpd that was there before (16 Dec 2026, beta bag): its configuration is
// adopted the same way only when the package manager's record proves it is
// the package's untouched original (file_access_package.go); the original of
// each file replaced is kept once as <file>.package-original. A file that is
// not proven stays the owner's: an unproven vsftpd.conf keeps everything as
// it is (the Access tab says so), an unproven PAM file is kept on its own.
func prepareInstalledVsftpd(ctx context.Context, freshInstall, held bool) error {
	before, exists, err := fileAccessReadFile(fileaccess.VsftpdConfPath)
	if err != nil {
		return fmt.Errorf("read %s: %w", fileaccess.VsftpdConfPath, err)
	}
	state, _ := fileaccess.Classify(before, exists)
	adopting := state == fileaccess.FileOwner && !freshInstall
	if adopting && !fileAccessPackageOriginal(ctx, fileaccess.VsftpdConfPath, before) {
		// vsftpd was there before CelikPanel installed anything: the
		// owner's configuration is kept; the Access tab says so.
		return nil
	}
	if state == fileaccess.FileOwner && freshInstall {
		backup := fileaccess.VsftpdConfPath + ".distro"
		if err := fileAccessWriteFile(backup, before, 0o600); err != nil {
			return fmt.Errorf("keep the distro's vsftpd.conf as %s: %w", backup, err)
		}
	}
	if _, certFile, _ := fileAccessCertificate(true); certFile == "" {
		return errors.New("no certificate for FTP over TLS could be prepared")
	}
	entries, logins, _, _, _, _ := readFileAccessEntries()
	conf, _, err := renderFileAccessVsftpd(ctx, len(logins) > 0)
	if err != nil {
		return err
	}
	list, err := fileaccess.RenderVsftpdUserList(entries, logins)
	if err != nil {
		return err
	}
	_ = fileAccessEnsureDir(fileaccess.SecureChrootDirFor(fileAccessFamily()), 0o755)
	_ = fileAccessEnsureDir(fileaccess.VsftpdUserConfDir, 0o755)
	for _, write := range []struct {
		path, content string
		mode          os.FileMode
	}{
		{fileaccess.VsftpdUserList, list, 0o600},
		{fileaccess.VsftpdPAMPath, fileaccess.RenderVsftpdPAM(fileAccessFamily()), 0o644},
		{fileaccess.VsftpdConfPath, conf, 0o600},
	} {
		if adopting {
			plan, planState, err := planPackageFileWrite(ctx, write.path, write.content, write.mode)
			if err != nil {
				return fmt.Errorf("read %s: %w", write.path, err)
			}
			if planState == fileaccess.FileOwner || plan == nil {
				// The owner's own file (not proven) stays; one already
				// CelikPanel's text needs no write.
				continue
			}
			if plan.packageOriginal {
				kept, err := keepFileAccessPackageOriginal(plan.path, plan.before, plan.mode)
				if err != nil {
					return errors.New(vsftpdPackageOriginalNotKeptNote(plan.path, err))
				}
				log.Printf("file access: %s", vsftpdPackageOriginalKeptNote(plan.path, kept))
			}
		}
		if err := fileAccessWriteFile(write.path, []byte(write.content), write.mode); err != nil {
			return fmt.Errorf("write %s: %w", write.path, err)
		}
	}
	for _, e := range entries {
		if text, err := fileaccess.RenderVsftpdUserConf(e); err == nil {
			_ = fileAccessWriteFile(filepath.Join(fileaccess.VsftpdUserConfDir, e.Username), []byte(text), 0o600)
		}
	}
	for _, l := range logins {
		if text, err := fileaccess.RenderVsftpdLoginConf(l); err == nil {
			_ = fileAccessWriteFile(filepath.Join(fileaccess.VsftpdUserConfDir, l.Login), []byte(text), 0o600)
		}
	}
	fileAccessEnsureLogFile()
	if held {
		return nil
	}
	// A vsftpd started before the guard existed (or by the owner) is
	// restarted with CelikPanel's configuration. Arch's package does not
	// start it.
	if out, err := fileAccessRun(ctx, nil, "systemctl", "try-restart", "vsftpd.service"); err != nil {
		return fmt.Errorf("restart vsftpd with the TLS-only configuration: %s", firstLine(string(out)))
	}
	return nil
}

// sortedFileAccessNames is a small helper for stable logs and tests.
func sortedFileAccessNames(accounts []fileAccessAccount) []string {
	names := make([]string, 0, len(accounts))
	for _, a := range accounts {
		names = append(names, a.Name)
	}
	sort.Strings(names)
	return names
}

// prepareFileAccessKeysDir makes the keys directory root-owned and 0711.
// sshd reads AuthorizedKeysFile as the account itself, so the account must be
// able to pass through the directory; 0711 lets it open its own file by name
// without listing the others. The Agent runs with group celikpanel and umask
// 027, which made the directory 0750 root:celikpanel and key login
// impossible (lab run 1 of alpha.117).
func prepareFileAccessKeysDir(dir string) error {
	if err := os.Chmod(dir, 0o711); err != nil {
		return err
	}
	if os.Geteuid() == 0 {
		return os.Chown(dir, 0, 0)
	}
	return nil
}

// SetFileAccessReadOnlyV1 closes (or opens again) new uploads over FTP and
// SFTP for every account of one subscription: its disk is full (alpha.118,
// D-044). The sshd drop-in's own entry lines record the state, so it holds
// without the Panel; the change is proved with sshd -t and sshd -T and put
// back when sshd refuses it, like every file access change. An owner's
// drop-in is kept; an account with a command line keeps it.
//
// SetFileAccessReadOnlyV1, bir aboneliğin bütün hesaplarında FTP ve SFTP
// ile yüklemeyi kapatır ya da yeniden açar.
func (a *Agent) SetFileAccessReadOnlyV1(req *transport.SetFileAccessReadOnlyRequest, resp *transport.SetFileAccessReadOnlyResponse) error {
	if req == nil || resp == nil {
		return errors.New("file access read-only request and response are required")
	}
	*resp = transport.SetFileAccessReadOnlyResponse{}
	if err := requireExpectedBuildCommit(req.ExpectedBuildCommit, "changing file access"); err != nil {
		resp.Error = err.Error()
		return nil
	}
	if req.SubscriptionID <= 0 {
		resp.Error = "a subscription is required"
		return nil
	}
	fileAccessMu.Lock()
	defer fileAccessMu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), fileAccessTimeout)
	defer cancel()
	entries, logins, state, before, exists, err := readFileAccessEntries()
	switch {
	case err != nil:
		resp.Error = fmt.Sprintf("read %s: %v; nothing was changed", fileaccess.SSHDropInPath, err)
		return nil
	case !exists:
		// No account has file access on this server: nothing to close.
		resp.Applied = true
		return nil
	case state == fileaccess.FileOwner:
		resp.Kept = true
		resp.Detail = fileaccess.SSHDropInPath + " was changed by hand, so CelikPanel left it as it is and could not close uploads over FTP and SFTP. " +
			"The server administrator removes the file or puts CelikPanel's version back."
		return nil
	}
	changed := false
	var target fileaccess.Entry
	for i := range entries {
		if entries[i].SubscriptionID != req.SubscriptionID {
			continue
		}
		target = entries[i]
		if entries[i].SSH {
			resp.SSHAccounts = append(resp.SSHAccounts, entries[i].Username)
		}
		if entries[i].ReadOnly != req.ReadOnly {
			entries[i].ReadOnly = req.ReadOnly
			changed = true
		}
	}
	// alpha.128: the subscription's additional logins follow it.
	var loginProof *fileaccess.Login
	for i := range logins {
		if logins[i].SubscriptionID != req.SubscriptionID {
			continue
		}
		if loginProof == nil {
			proof := logins[i]
			loginProof = &proof
		}
		if logins[i].ReadOnly != req.ReadOnly {
			logins[i].ReadOnly = req.ReadOnly
			changed = true
		}
	}
	if !changed {
		resp.Applied = true
		return nil
	}
	target.ReadOnly = req.ReadOnly
	plan := &fileAccessPlan{req: transport.ApplyFileAccessRequest{Enabled: true, ReadOnly: req.ReadOnly}, entry: target, entries: entries, logins: logins}
	if fileAccessCommandPresent("sshd") {
		text, renderErr := fileaccess.RenderSSHDropIn(entries, logins)
		if renderErr != nil {
			resp.Error = renderErr.Error() + "; nothing was changed"
			return nil
		}
		plan.dropIn = &fileAccessFileWrite{path: fileaccess.SSHDropInPath, content: text, mode: 0o644, before: before, existed: true}
		var refusal *fileAccessRefusal
		if target.Username == "" && loginProof != nil {
			// Only logins of this subscription have access: prove one.
			proof := *loginProof
			proof.ReadOnly = req.ReadOnly
			refusal = applySSHDropInWrite(ctx, plan, proof.Login, fileaccess.ExpectedLoginSSHDEffective(proof))
		} else {
			refusal = applyFileAccessDropIn(ctx, plan)
		}
		if refusal != nil {
			resp.Error = refusal.detail
			return nil
		}
	}
	planFileAccessFTP(ctx, plan)
	applyFileAccessFTP(ctx, plan)
	resp.Warnings, resp.FTPTakenOver = plan.warnings, plan.ftpTakenOver
	if plan.ftpFailed {
		resp.Changed = true
		resp.Error = "SFTP is changed, but the FTP configuration could not be changed; the previous FTP configuration is back"
		return nil
	}
	resp.Applied, resp.Changed = true, true
	return nil
}
