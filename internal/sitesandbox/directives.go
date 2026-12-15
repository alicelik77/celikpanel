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
// of these lies under /run/dbus. The other kinds are unchanged in this round.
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

// TaskDirectives are the sandbox lines of a site's scheduled task's unit
// (celikcron-<site>-<n>.service, sitecron.ServiceText; lab fix round of 15
// December 2026, P9/F8). A task has no file system sandbox (docs/SITE-SANDBOX.md
// §9.2: a cron job never had one, and the programs' view would stop tasks that
// write the site's files), so it reached the logins' closed-in folders with the
// site's group. It hides them as every other kind does, as the last word of its
// one InaccessiblePaths= line, and nothing else. No bind step runs before a
// task: where the folder is missing when a task starts, systemd skips the path
// (the "-") and a login made while that run still goes would show in its view.
func TaskDirectives() []string {
	return []string{"InaccessiblePaths=" + withOptional([]string{LoginJailsHidden})}
}

// inaccessiblePathsOf is the kind's hidden paths.
func inaccessiblePathsOf(k Kind) []string {
	if k == KindPHP {
		return append(append([]string{}, InaccessiblePaths...), PHPHiddenBus, LoginJailsHidden)
	}
	if k == KindDBManager {
		return dbManagerHiddenPaths()
	}
	return append(append([]string{}, InaccessiblePaths...), LoginJailsHidden)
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
	}
	list = append(list, []directive{
		{line: "SystemCallErrorNumber=EPERM"},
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
