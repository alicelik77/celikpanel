package sitesandbox

import (
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/alicelik/celikpanel/internal/hostingpath"
)

// InaccessiblePaths are hidden from every sandboxed program: the Agent's
// socket, every PHP-FPM socket (other sites' pools), CelikPanel's
// configuration, state and logs, root's home, the administrator's
// toolchains and the mail spool (with it the sendmail drop). The "-" prefix
// skips a path that does not exist on this system.
var InaccessiblePaths = []string{
	"/run/celikpanel",
	"/run/php",
	"/run/php-fpm",
	"/etc/celikpanel",
	"/var/lib/celikpanel",
	"/var/lib/celikpanel-agent",
	"/var/lib/celikpanel-agent-private",
	"/var/log/celikpanel",
	"/root",
	"/opt/celikpanel/toolchains",
	"/var/spool/postfix",
}

// PHPHiddenBus is hidden from a site's own PHP service and its tool steps
// besides InaccessiblePaths (R3a fix round, A-M5): the system bus. Through it
// every local account can read the properties of every unit (a step's
// command line among them), and nothing PHP-FPM, a site's PHP code or a step
// needs goes through it: account lookups read /etc/passwd or systemd's
// userdb (varlink under /run/systemd/userdb), name lookups /etc/resolv.conf
// or resolved's varlink socket (/run/systemd/resolve), the start's readiness
// the notify socket (/run/systemd/notify), mail the sendmail program; none
// of these lies under /run/dbus. Since R4b (16 December 2026) every kind that
// runs a site's code hides it (NameHiddenPaths).
const PHPHiddenBus = "/run/dbus"

// LoginJailsHidden (13 December 2026) is hidden from every kind that runs a
// site's code or a step with the site's account: the closed-in folders of the
// sites' additional FTP/SFTP logins (fileaccess.LoginJailRoot, pinned by
// sandboxbind's TestTheHiddenLoginJailsAreTheLoginsRoot). A login's folder
// /run/celikpanel-ftp/<login> is root:<site group> 0750 and the folder the
// site gave the login, the whole site home for "/", is bound onto its "files":
// without this line a program of the same site, whose unit runs with the
// site's group, reached that folder there, past the empty hosting tree that
// shows it only its own folder. Nothing a site's program or step needs lies
// there: only the sandbox helper (as root, in the host's namespace) makes and
// removes it, and only sshd and vsftpd read it. It is the last word of the
// line. The bind step before every start makes the folder (Helper.Start), so
// the "-" of a missing
// path never leaves it visible to a unit started before the first login. The
// database tool's kind does not get it: its list is its own (§D.2), and its
// instance runs as an account of its own that is in no site's group.
const LoginJailsHidden = "/run/celikpanel-ftp"

// NameHiddenPaths (R4b, 16 December 2026; design addendum §6.2) are hidden from
// every kind that runs a site's code or a step with the site's account, besides
// InaccessiblePaths: the places where a site's account could read the names of
// the server's other customers (their domains, accounts, mailboxes, forwarding
// targets and units). Nothing a site's program, task, PHP service or step needs
// lies there; docs/SITE-SANDBOX.md §2.3 says, path by path, why. Each carries the
// "-" of a path that may be missing on a system (BIND or PowerDNS, Debian or
// Arch), so a missing one never fails a unit.
//
//   - the web server's, the mail services', the certificates' and the DNS
//     servers' configuration and data: /etc/nginx, /etc/postfix (the mailbox and
//     forwarding maps), /etc/postfwd, /etc/dovecot, /etc/opendkim, /var/mail (the
//     mailboxes' folders, one per domain), /etc/letsencrypt, /etc/bind,
//     /var/cache/bind (the zone files, one per domain), /etc/named.conf and
//     /var/named (Arch's BIND), /etc/powerdns, /var/lib/powerdns;
//   - every log: /var/log (per-domain web logs, the mail log);
//   - the units and the service manager: /etc/systemd/system (every site's unit
//     files), /run/systemd/transient (the tool steps' units name the site's
//     folder), /run/systemd/userdb (systemd's account lookup service, which can
//     list every account of /etc/passwd), /run/dbus (the system bus, through
//     which every unit and its description can be listed: PHPHiddenBus, now for
//     every kind);
//   - account lists outside /etc/passwd: the SSH and FTP sign-in rules
//     (/etc/ssh/sshd_config.d, /etc/vsftpd), /etc/cron.allow and /etc/at.allow,
//     the backup copies /etc/passwd- and /etc/group- and /var/backups (the
//     distribution's daily copies), and the subordinate id lists /etc/subuid and
//     /etc/subgid (with their backups);
//   - CelikPanel's own stores that name domains or mailboxes and that only the
//     Agent or a mail service reads: the reach table's files (/etc/celikpanel-reach,
//     /run/celikpanel-reach), /var/cache/celikpanel, and /var/lib/celikpanel-dkim,
//     -site-certificates, -acme, -postfwd, -quota-warning, -mail-renewal,
//     -imports and -webmail;
//   - (R4b correction round, 16 December 2026) systemd's run-time lists that
//     name accounts: /run/systemd/units (one entry per started unit, the file
//     access and logins' units named by account), /run/systemd/sessions,
//     /run/systemd/users and /run/utmp (the customers signed in by SSH or SFTP);
//     only systemd, journald and logind read them, outside every site unit;
//   - the copies of custom and mail certificates, one folder per domain
//     (/etc/ssl/celikpanel): nginx, Postfix, Dovecot and vsftpd read them as
//     root, and no renderer gives a site's unit a path there;
//   - the file-access views' root (fileaccess.AccessRoot, /var/www/celikpanel/access):
//     one mount per account with file access, its mount point named after the
//     domain. Hiding it unmounts those mounts in the unit's own namespace, so a
//     task's mount table no longer lists them (programs and PHP already have the
//     empty hosting tree there). Since R4c (17 December 2026) the root is a
//     mount point of its own, shared in a peer group of its own, while a view
//     exists (sandboxbind's rootmount.go): hiding it unmounts the unit's copy
//     of that mount, so a view mounted while a unit runs no longer reaches its
//     table either;
//   - (R4c, 17 December 2026) the sandbox helper's root, MountRoot
//     (/run/celikpanel-sandbox): one bind per running site unit, its source
//     the site's folder, so its domain. Hiding it unmounts, in the unit's own
//     view at its start, the binds of every other unit that runs then; the
//     root is a mount point of its own, shared in a peer group of its own (the
//     helper makes it so before every bind), and hiding it unmounts the unit's
//     copy of that mount, so a bind made after the unit started has nothing
//     to land on in its view and never reaches it. The
//     unit's own BindPaths= source lies below it and still works: systemd
//     resolves a bind's source on the host's tree, not in the view it builds
//     (measured on systemd 257, read in systemd 249's namespace.c). Nothing a
//     site's program, PHP, task or step needs lies there;
//   - (H1, 19 December 2026) the other web server's and mail server's own
//     folders (D-055), under their names on every family: /etc/apache2 and
//     /etc/httpd (every site's virtual host names its domain), /etc/exim4,
//     /etc/exim and /etc/mail (the mail routing and its lists; /etc/mail is
//     Exim's on Arch, absent on Debian and Ubuntu, where /etc/mailname and
//     /etc/mail.rc are files beside it and stay), /var/lib/exim4 (the running
//     configuration Debian builds from /etc/exim4) and /var/spool/exim4 and
//     /var/spool/exim (Exim's queue: the messages and their addresses). Each
//     is skipped where it does not exist. Apache and Exim read them as root
//     or as their own accounts; a site's code reaches Apache over the network
//     and sends mail only by SMTP with a mailbox's login (D-046), never by
//     their files.
//
// The rule for this list (H1): a published release's line is frozen text. The
// site view step (SiteViewForm) brings a unit to this release's line only from
// a line a published release wrote (publishedHiddenLines in siteview.go), so a
// release that is published with a changed list must have its line frozen
// there by its release record; TestTheNewestPublishedHiddenLineIsFrozen fails
// until it is (docs/OPERATIONS.md §3).
//
// Not in it, on purpose: /etc/celikpanel-cron (a task's own shell reads its
// script there, inside the task's view; the folder names sites only by number
// and each site's folder is closed to the others by its group), and
// /etc/celikpanel-php (a site's own PHP master reads its configuration there as
// the site's account; the same holds). The filtered /etc/passwd and /etc/group
// (AccountViewLine) show only the system's accounts and the site's own.
var NameHiddenPaths = []string{
	"/etc/nginx", "/etc/apache2", "/etc/httpd", "/var/log",
	"/etc/postfix", "/etc/exim4", "/var/spool/exim4", "/var/lib/exim4", "/etc/exim", "/etc/mail", "/var/spool/exim", "/etc/postfwd", "/etc/dovecot", "/etc/opendkim", "/var/mail", "/etc/letsencrypt",
	"/etc/bind", "/var/cache/bind", "/etc/named.conf", "/var/named", "/etc/powerdns", "/var/lib/powerdns",
	"/etc/systemd/system", "/run/systemd/transient", "/run/systemd/userdb", PHPHiddenBus,
	"/etc/ssh/sshd_config.d", "/etc/vsftpd", "/etc/cron.allow", "/etc/at.allow",
	"/etc/passwd-", "/etc/group-", "/var/backups", "/etc/subuid", "/etc/subuid-", "/etc/subgid", "/etc/subgid-",
	"/etc/celikpanel-reach", "/run/celikpanel-reach", "/var/cache/celikpanel",
	"/var/lib/celikpanel-dkim", "/var/lib/celikpanel-site-certificates", "/var/lib/celikpanel-acme",
	"/var/lib/celikpanel-postfwd", "/var/lib/celikpanel-quota-warning", "/var/lib/celikpanel-mail-renewal",
	"/var/lib/celikpanel-imports", "/var/lib/celikpanel-webmail",
	"/run/systemd/units", "/run/systemd/sessions", "/run/systemd/users", "/run/utmp",
	"/etc/ssl/celikpanel",
	hostingpath.HostingBase() + "/access",
	MountRoot,
}

// SiteHiddenPaths is the ONE hidden-paths list of every kind that runs a site's
// code or a step with the site's account (R4b): its programs, Python apps,
// service apps and Node.js sites, their install and build steps, a site's own
// PHP service and its tool steps, and its scheduled tasks. It is
// InaccessiblePaths, then NameHiddenPaths, then LoginJailsHidden as the last
// word. The database tool's kind keeps its own list (§D.2).
func SiteHiddenPaths() []string {
	out := append(append([]string{}, InaccessiblePaths...), NameHiddenPaths...)
	return append(out, LoginJailsHidden)
}

// SiteHiddenPathsLine is the InaccessiblePaths= line SiteHiddenPaths renders.
func SiteHiddenPathsLine() string { return "InaccessiblePaths=" + withOptional(SiteHiddenPaths()) }

// The filtered account files (R4b, design addendum §6.2): for each site
// account, root's copy of /etc/passwd and /etc/group that holds the system's
// accounts and groups and the site's own account and group, and nothing of any
// other site. Every unit of the site binds them read-only over /etc/passwd and
// /etc/group (AccountViewLine), so its programs, tasks and PHP list no other
// customer's account (an owner of another site's file shows as a number). The
// Agent writes them (cmd/agent/site_account_view.go): before any unit that binds
// them is written or started by it, at each start, and when a site's account is
// created or deleted. The folder is root's own (0700): no other account lists it
// or reads another site's files; systemd binds them as root before the unit's
// account takes over. The files are 0644 root:root, as /etc/passwd itself.
//
// The bind carries no "-": a missing file fails the unit's start (systemd's
// 226/NAMESPACE) instead of leaving the real /etc/passwd in view, and the Agent
// refuses to write a unit whose files it could not write (PrepareAccountView).
const AccountViewRoot = "/etc/celikpanel-passwd"

// AccountViewDir is one account's folder of filtered files.
func AccountViewDir(account string) string { return AccountViewRoot + "/" + account }

// AccountViewPasswd and AccountViewGroup are one account's filtered files.
func AccountViewPasswd(account string) string { return AccountViewDir(account) + "/passwd" }
func AccountViewGroup(account string) string  { return AccountViewDir(account) + "/group" }

// AccountViewLine is the one line every site unit carries: the site account's
// filtered files bound read-only over /etc/passwd and /etc/group.
func AccountViewLine(account string) string {
	return "BindReadOnlyPaths=" + AccountViewPasswd(account) + ":/etc/passwd " + AccountViewGroup(account) + ":/etc/group"
}

// PrepareAccountView, when set (the Agent sets it at its start), writes or
// confirms an account's filtered files before a unit that binds them is
// rendered; an error refuses the unit plainly (never a unit that binds nothing
// or the real file). Nil in every other process (the Panel renders nothing it
// starts) and in component tests.
var PrepareAccountView func(account string) error

// TaskDirectives are the sandbox lines of a site's scheduled task's unit
// (celikcron-<site>-<n>.service, sitecron.ServiceText). A task has no file
// system sandbox of the programs' kind (docs/SITE-SANDBOX.md §9.2: a cron job
// never had one, and the programs' view would stop tasks that write the site's
// files; the design's Decision 8 keeps that until after the beta). Since R4b
// (16 December 2026) it hides what every other kind hides, so a task sees no
// other customer either:
//
//   - ProtectProc=invisible: only its own account's processes in /proc (no
//     other site's command lines);
//   - the site account's filtered /etc/passwd and /etc/group (AccountViewLine);
//   - the one hidden-paths list (SiteHiddenPathsLine), whose last word is the
//     logins' closed-in folders (lab fix round of 15 December 2026);
//   - where systemd enforces it (socketBind: Caps.SocketBindEnforced), no port
//     at all: SocketBindDeny=any. A task has no port of its own (its unit is
//     like a step that listens on nothing), so it gets no SocketBindAllow=; a
//     server's or CelikPanel's port can then never be held by a task while
//     that service restarts. It also refuses an explicit bind of a local port
//     for an outgoing connection (port 0 included); a Unix socket is not a
//     port and stays allowed;
//   - PrivateTmp=yes (R4b correction round, the security review's S4): a
//     /tmp and /var/tmp of its own for each run, as every other kind that
//     runs a site's code has (render), so another site's task does not read
//     what a task leaves there (UMask=0002). systemd removes them when the run
//     ends; a program a task leaves running loses them then (a program that
//     must keep running belongs under the site's Programs). /dev/shm stays
//     shared (docs/SITE-SANDBOX.md §9).
//
// None of these changes what a task may write in the site's folder: no
// ProtectSystem=, no hosting tree of its own. No bind step runs before a task:
// where the logins' folder is missing when a task starts, systemd skips the
// path (the "-"). Since R4c (17 December 2026) the one list names the sandbox
// helper's root too, and that root, the logins' and the views' are mount
// points of their own, each shared in a peer group of its own, so a task's
// mount table names no other site's folder, neither one bound before its run
// nor one bound during it.
func TaskDirectives(account string, socketBind bool) []string {
	lines := []string{"PrivateTmp=yes", "ProtectProc=invisible", AccountViewLine(account), SiteHiddenPathsLine()}
	if socketBind {
		lines = append(lines, "SocketBindDeny=any")
	}
	return lines
}

// inaccessiblePathsOf is the kind's hidden paths.
func inaccessiblePathsOf(k Kind) []string {
	if k == KindDBManager {
		return dbManagerHiddenPaths()
	}
	return SiteHiddenPaths()
}

// DeniedAddresses are never reachable from a sandboxed program: link-local
// (the cloud metadata service at 169.254.169.254) and the metadata
// addresses some providers put elsewhere.
var DeniedAddresses = []string{
	"169.254.0.0/16",
	"fe80::/10",
	"fd00:ec2::254/128",
	"100.100.100.200/32",
}

// AddressBlockLine is the one IPAddressDeny= line every sandboxed unit
// carries where AddressBlockEnforced holds (a scheduled task's unit and the
// step that adds it to units written before it included).
func AddressBlockLine() string { return "IPAddressDeny=" + strings.Join(DeniedAddresses, " ") }

// SyscallDeny is subtracted from @system-service: the plan's groups and the
// kernel keyring (escape matrix item 15; @system-service includes @keyring)
// and reading or writing another process's memory (item 5).
const SyscallDeny = "~@debug @mount @raw-io @reboot @swap @module @cpu-emulation @obsolete @keyring process_vm_readv process_vm_writev"

// directive is one line and the conditions it needs.
type directive struct {
	line string
	// min is the oldest systemd that knows the directive (or this value).
	min int
	// bpf: enforced only with systemd's BPF framework; left out without it
	// (it would be accepted and silently not enforced).
	bpf bool
	// cgroup: enforced wherever the unified hierarchy is mounted
	// (AddressBlockEnforced), BPF framework or not.
	cgroup bool
	// transient: the systemd-run --property form when it differs from the
	// unit-file line (TransientDirectives). systemd 257's systemd-run parses
	// ProtectControlGroups= as a boolean only ("Failed to parse
	// ProtectControlGroups: strict", alpha.119 lab round 2) and takes
	// strict through ProtectControlGroupsEx=.
	transient string
}

// DirectiveMinimums is the table the gating follows, for the documentation
// and the tests: directive name -> the oldest systemd that has it. A
// directive missing here is older than every supported system (249).
var DirectiveMinimums = map[string]int{
	"ProtectProc":                 247,
	"ProcSubset":                  247,
	"PrivateIPC":                  248,
	"ExecPaths":                   248,
	"NoExecPaths":                 248,
	"SocketBindAllow":             249,
	"SocketBindDeny":              249,
	"PrivatePIDs":                 257,
	"ProtectControlGroups=strict": 257,
}

func (p Profile) ports() []int {
	if p.Port == 0 {
		return nil
	}
	out := append([]int{p.Port}, p.ExtraPorts...)
	sort.Ints(out)
	return out
}

func withOptional(paths []string) string {
	parts := make([]string, len(paths))
	for i, p := range paths {
		parts[i] = "-" + p
	}
	return strings.Join(parts, " ")
}

// Directives are the [Service] lines of a sandboxed unit (or the
// --property values of a transient one) for this profile on a host with
// these capabilities. A directive the host's systemd does not have is never
// written; a BPF directive is left out where it would not be enforced (the
// Assessment names that gap). The profile is validated first: an invalid
// profile renders nothing and returns the reason.
func Directives(p Profile, c Caps) ([]string, error) {
	return render(p, c, false)
}

// TransientDirectives are the same settings as Directives in the form
// systemd-run's --property parser accepts on this host's systemd (a
// transient unit: the Python build, a service app's install). The values and
// their effect are the same; only the property name can differ
// (ProtectControlGroupsEx=strict on systemd 257+). Every name it renders is
// in TransientPropertyMinimums, which the tests pin per systemd version.
func TransientDirectives(p Profile, c Caps) ([]string, error) {
	return render(p, c, true)
}

func render(p Profile, c Caps, transient bool) ([]string, error) {
	if err := p.Validate(); err != nil {
		return nil, err
	}
	if p.Kind != KindDBManager && PrepareAccountView != nil {
		if err := PrepareAccountView(p.User); err != nil {
			return nil, fmt.Errorf("account_view_unwritten: the filtered account files of %s (%s) could not be written, so its unit is not written: %w",
				p.User, AccountViewDir(p.User), err)
		}
	}
	nofile := p.Limits.NOFILE
	if nofile == 0 {
		nofile = 8192
	}
	list := []directive{
		// The site's slice (S4 R2a) or, for a unit not moved yet, the
		// system slice. Either way the unit's cgroup is at depth two
		// (/<slice>/<unit>), which the SMTP block's set matches.
		{line: "Slice=" + p.SliceUnit()},
		{line: "NoNewPrivileges=yes"},
		{line: "ProtectSystem=strict"},
		{line: "ProtectHome=yes"},
		{line: "PrivateTmp=yes"},
		{line: "PrivateDevices=yes"},
		{line: "ProtectKernelTunables=yes"},
		{line: "ProtectKernelModules=yes"},
		{line: "ProtectKernelLogs=yes"},
		{line: "ProtectClock=yes"},
		{line: "ProtectHostname=yes"},
		{line: "ProtectProc=invisible", min: 247},
		{line: "PrivateIPC=yes", min: 248},
	}
	if p.Kind != KindPHP {
		// alpha.157 ninth fix round (the lab's finding, 4 Dec 2026): not for a
		// site's own PHP service nor, through this render, its tool steps. A
		// site's document folders are set-group-ID (the web server's group)
		// and PHP applications make new folders with their parent's mode
		// (WordPress's uploads), which this line's filter refuses.
		// Without it the site's PHP can set set-ID bits on the site's own files, as the shared
		// service's PHP always could, and the account through SFTP or SSH where the owner gave file
		// access (FTP cannot: vsftpd keeps only the permission bits). What still holds:
		// NoNewPrivileges=yes makes a set-ID program gain nothing in every unit of the site; the
		// account holds no capability and cannot give a file to another account or a group it is
		// not a member of.
		list = append(list, directive{line: "RestrictSUIDSGID=yes"})
	}
	list = append(list, []directive{
		{line: "RestrictRealtime=yes"},
		{line: "RestrictNamespaces=yes"},
		{line: "LockPersonality=yes"},
		{line: "RemoveIPC=yes"},
		{line: "CapabilityBoundingSet="},
		{line: "AmbientCapabilities="},
		{line: "SystemCallArchitectures=native"},
		{line: "SystemCallFilter=@system-service"},
		{line: "SystemCallFilter=" + SyscallDeny},
	}...)
	if p.Kind == KindDBManager {
		// The database tool's instance denies the three groups its own
		// release's unit denies besides the family's (docs/DBMANAGER-JOIN-DESIGN.md
		// §D.2, fix round 4 of 12 December 2026). systemd joins the deny lines.
		list = append(list, directive{line: "SystemCallFilter=" + DBManagerSyscallDeny})
	} else {
		// R5a (17 December 2026): no io_uring for a site's code (NoIOURingCalls).
		// @system-service allows them (through @aio). The database tool's
		// instance runs CelikPanel's own program and keeps its lines.
		list = append(list, directive{line: NoIOURingLine})
	}
	list = append(list, []directive{
		{line: "SystemCallErrorNumber=" + DeniedCallErrorNumber},
		{line: "RestrictAddressFamilies=" + addressFamiliesOf(p)},
		{line: "UMask=" + kindUMask(p.Kind)},
	}...)
	if p.Kind != KindDBManager {
		list = append(list, []directive{
			// Every other site and subscription disappears: an empty read-only
			// hosting tree with only this program's folder bound into it. The
			// source is the helper's root-owned mount point, never the folder's
			// name in the site home: systemd resolves a source as root and
			// follows links (helper.go). The destination is created by systemd
			// inside the empty tmpfs, so nothing of the customer's lies on its
			// way. A BindPaths= mount is writable; no ReadWritePaths= is needed
			// (systemd drops one at the same path as a duplicate of the bind).
			// The database tool has no folder of its own: its render hides the
			// whole hosting tree instead (docs/DBMANAGER-JOIN-DESIGN.md §D.2).
			{line: "TemporaryFileSystem=" + hostingpath.HostingBase() + ":ro"},
			{line: "BindPaths=" + BindSource(p.Unit) + ":" + p.AppDir},
		}...)
	}
	if p.Kind != KindDBManager {
		// R4b: the site account's filtered /etc/passwd and /etc/group, right
		// before the hidden paths (the step that brings units written before
		// R4b to this form places it there too, cmd/agent/site_view_step.go).
		list = append(list, directive{line: AccountViewLine(p.User)})
	}
	list = append(list, directive{line: "InaccessiblePaths=" + withOptional(inaccessiblePathsOf(p.Kind))})
	if p.Kind == KindDBManager {
		// The database tool's network (docs/DBMANAGER-JOIN-DESIGN.md §D.3):
		// a private network where only MariaDB is installed, otherwise the
		// address rules only where the probe proved them enforced.
		list = append(list, dbManagerNetworkDirectives(p.DBManager)...)
	} else {
		list = append(list, directive{line: AddressBlockLine(), cgroup: true})
	}
	list = append(list, []directive{
		{line: "LogRateLimitIntervalSec=30s"},
		{line: "LogRateLimitBurst=1000"},
	}...)
	if p.Kind != KindPHP {
		// A site's PHP service has no limits of its own: the site's slice
		// holds its memory, tasks and processor share (R3a: "the slice's
		// default; nothing new").
		list = append(list,
			directive{line: "MemoryMax=" + strconv.Itoa(p.Limits.MemoryMB) + "M"},
			directive{line: "MemorySwapMax=0"},
			directive{line: "CPUQuota=" + strconv.Itoa(p.Limits.CPUPercent) + "%"},
			directive{line: "TasksMax=" + strconv.Itoa(p.Limits.Tasks)},
		)
	}
	list = append(list,
		directive{line: "LimitNOFILE=" + strconv.Itoa(nofile)},
		directive{line: "LimitCORE=0"},
	)
	if len(p.ReadOnlyPaths) > 0 {
		list = append(list, directive{line: "ReadOnlyPaths=" + strings.Join(p.ReadOnlyPaths, " ")})
	}
	// One runtime only (a Node.js site, alpha.127): the runtimes tree is an
	// empty read-only tmpfs and the chosen version is bound back in
	// read-only, so a version the site's plan does not allow cannot be
	// started by its full path. The source is root's (not in the hosting
	// tree), so no link of the customer's lies on its way.
	if p.RuntimeDir != "" {
		list = append(list,
			directive{line: "TemporaryFileSystem=" + RuntimesBase + ":ro"},
			directive{line: "BindReadOnlyPaths=" + p.RuntimeDir},
		)
	}
	// /proc shows only processes for Python apps and uploaded programs.
	// The service apps and Node.js sites keep the full view: Node.js reads
	// /proc/cpuinfo and /proc/meminfo for os.cpus() and os.totalmem(),
	// and code that sizes worker pools from them would see zero CPUs.
	// ProtectProc=invisible still hides every other account's processes.
	if ProcSubsetPID(p.Kind) {
		list = append(list, directive{line: "ProcSubset=pid", min: 247})
	}
	// Binding: only the program's own loopback ports; port 0, any other
	// port and every UDP port are refused by the kernel.
	for _, port := range p.ports() {
		list = append(list, directive{line: "SocketBindAllow=tcp:" + strconv.Itoa(port), min: 249, bpf: true})
	}
	list = append(list, directive{line: "SocketBindDeny=any", min: 249, bpf: true})
	if p.Kind == KindDBManager {
		// The carried program is static: it executes only its own file
		// (§D.2; ExecPaths= may name a single file, systemd.exec(5)).
		list = append(list,
			directive{line: "MemoryDenyWriteExecute=yes"},
			directive{line: "NoExecPaths=/", min: 248},
			directive{line: "ExecPaths=" + DBManagerProgram, min: 248},
		)
	}
	if p.Kind == KindProgram {
		// Defence in depth, not the boundary: an uploaded program cannot
		// map writable memory executable, and executes only from its own
		// folder and the shared libraries (so /bin/sh, python3 and
		// "ld.so /usr/bin/python3" fail). A program whose record says it
		// compiles code while it runs (D-049) keeps everything but the first
		// line: its runtime needs memory that is writable and executable.
		if !p.WriteExecute {
			list = append(list, directive{line: "MemoryDenyWriteExecute=yes"})
		}
		list = append(list,
			directive{line: "NoExecPaths=/", min: 248},
			directive{line: "ExecPaths=" + p.AppDir + " " + withOptional([]string{"/usr/lib", "/usr/lib64", "/lib", "/lib64"}), min: 248},
		)
	}
	if c.SystemdVersion >= 257 {
		if PrivatePIDs(p.Kind) {
			list = append(list, directive{line: "PrivatePIDs=yes", min: 257})
		}
		list = append(list,
			directive{line: "ProtectControlGroups=strict", min: 257, transient: "ProtectControlGroupsEx=strict"},
		)
	} else {
		list = append(list, directive{line: "ProtectControlGroups=yes"})
	}
	out := make([]string, 0, len(list))
	for _, d := range list {
		if d.min > 0 && c.SystemdVersion < d.min {
			continue
		}
		if d.bpf && !c.socketBindEnforced() {
			continue
		}
		if d.cgroup && !c.AddressBlockEnforced() {
			continue
		}
		line := d.line
		if transient && d.transient != "" {
			line = d.transient
		}
		if err := checkLine(line); err != nil {
			return nil, err
		}
		out = append(out, line)
	}
	return out, nil
}

// ProcSubsetPID reports whether a kind gets ProcSubset=pid. A site's PHP
// keeps the full /proc view, as Node.js sites do: WordPress reads
// /proc/loadavg and /proc/meminfo (sys_getloadavg()); ProtectProc=invisible
// still hides every other account's processes.
func ProcSubsetPID(k Kind) bool { return k == KindPython || k == KindProgram || k == KindDBManager }

// addressFamiliesOf is RestrictAddressFamilies= of the profile: the family's
// set, or the database tool's (§D.2: never AF_NETLINK).
func addressFamiliesOf(p Profile) string {
	if p.Kind == KindDBManager {
		return dbManagerAddressFamilies(p.DBManager)
	}
	return "AF_INET AF_INET6 AF_UNIX AF_NETLINK"
}

// PrivatePIDs reports whether a kind gets PrivatePIDs=yes (systemd 257+). A
// site's PHP service does not (R3a decision): php-fpm's master as PID 1 of its
// own namespace under Type=notify was not established.
func PrivatePIDs(k Kind) bool { return k != KindPHP }

// kindUMask is the unit's UMask=. A site's PHP keeps the 0022 php-fpm has
// always run with (systemd's default; the distribution's unit does not change
// it), and it is load-bearing: move_uploaded_file() chmods an upload to
// 0666 & ~umask, so under 0077 every uploaded file would be 0600 and the web
// server could no longer serve it (R3 design §2.3). The site home's 0750 keeps
// other accounts out.
func kindUMask(k Kind) string {
	if k == KindPHP {
		return "0022"
	}
	return "0077"
}

// checkLine refuses a rendered line systemd would expand: the only "%" is
// CPUQuota's own unit and there is never a "$".
func checkLine(line string) error {
	name, value, ok := strings.Cut(line, "=")
	if !ok || name == "" {
		return fmt.Errorf("malformed sandbox directive %q", line)
	}
	if strings.ContainsAny(line, "$\\\"'\n\r\t") {
		return fmt.Errorf("the sandbox directive %s has characters systemd would expand", name)
	}
	if strings.Contains(value, "%") && !(name == "CPUQuota" && strings.Count(value, "%") == 1 && strings.HasSuffix(value, "%")) {
		return fmt.Errorf("the sandbox directive %s has a specifier character", name)
	}
	return nil
}

// UnitDirectives are the [Unit] lines: a program that keeps crashing stops
// being restarted after five starts in five minutes.
func UnitDirectives() []string {
	return []string{"StartLimitIntervalSec=300", "StartLimitBurst=5"}
}

// PHPStartLimitIntervalSec and PHPStartLimitBurst are a site's own PHP
// service's start limit (R3a third fix round, S1): ten starts in ten minutes.
// Every restart or start of the version's shared PHP-FPM service (the owner,
// a package step, the panel's Restarts card) reaches the site's service
// through PartOf= and WantedBy= and counts against its limit, so five in five
// minutes could stop every site of a version. Ten shared restarts in ten
// minutes do not happen in ordinary operation, and a service whose own start
// keeps failing is still stopped by it (one refused at once, RestartSec=3
// apart, after about half a minute). CelikPanel's own restarts clear the
// count first (the Agent's resetPerSitePHPStartCount). The other kinds keep
// UnitDirectives.
const (
	PHPStartLimitIntervalSec = 600
	PHPStartLimitBurst       = 10
)

// PHPUnitDirectives are the [Unit] lines of a site's own PHP service.
func PHPUnitDirectives() []string {
	return []string{
		"StartLimitIntervalSec=" + strconv.Itoa(PHPStartLimitIntervalSec),
		"StartLimitBurst=" + strconv.Itoa(PHPStartLimitBurst),
	}
}

// Permit refuses a profile the host cannot hold at its accepted level: a
// unit accepted at "full" is not written on a host that assesses reduced.
func Permit(p Profile, c Caps) error {
	a := Assess(c)
	if a.Level == LevelReduced && p.Level != LevelReduced {
		gaps := make([]string, len(a.Gaps))
		for i, g := range a.Gaps {
			gaps[i] = string(g)
		}
		return fmt.Errorf("sandbox_reduced: this server does not enforce the full sandbox (%s)", strings.Join(gaps, ", "))
	}
	if c.SystemdVersion == 0 {
		return errors.New("sandbox_unknown: the systemd version of this server could not be read")
	}
	return nil
}
