package sitesandbox

import (
	"reflect"
	"sort"
	"strings"
	"testing"
)

// The database tool's sandbox kind (docs/DBMANAGER-JOIN-DESIGN.md §D.1–§D.3).

const dbmTestMemory = 256

var (
	dbmMariaDBOnly    = DBManagerNetwork{}
	dbmPGUnproven     = DBManagerNetwork{PostgreSQL: true}
	dbmPGRulesEnforce = DBManagerNetwork{PostgreSQL: true, AddressRules: true}
)

func dbmLines(t *testing.T, c Caps, n DBManagerNetwork) []string {
	t.Helper()
	lines, err := Directives(DBManagerProfile(dbmTestMemory, n), c)
	if err != nil {
		t.Fatalf("%+v %+v: %v", c, n, err)
	}
	return lines
}

// dbmCommon are the lines every form shares, in the render's order, up to
// RestrictAddressFamilies=.
var dbmHead = []string{
	"Slice=celikpanel_dbmanager.slice",
	"NoNewPrivileges=yes",
	"ProtectSystem=strict",
	"ProtectHome=yes",
	"PrivateTmp=yes",
	"PrivateDevices=yes",
	"ProtectKernelTunables=yes",
	"ProtectKernelModules=yes",
	"ProtectKernelLogs=yes",
	"ProtectClock=yes",
	"ProtectHostname=yes",
	"ProtectProc=invisible",
	"PrivateIPC=yes",
	"RestrictSUIDSGID=yes",
	"RestrictRealtime=yes",
	"RestrictNamespaces=yes",
	"LockPersonality=yes",
	"RemoveIPC=yes",
	"CapabilityBoundingSet=",
	"AmbientCapabilities=",
	"SystemCallArchitectures=native",
	"SystemCallFilter=@system-service",
	"SystemCallFilter=~@debug @mount @raw-io @reboot @swap @module @cpu-emulation @obsolete @keyring process_vm_readv process_vm_writev",
	// Fix round 4 (12 December 2026): the kind's own deny line, the groups
	// the tool's release denies besides the family's.
	"SystemCallFilter=~@privileged @resources @clock",
	"SystemCallErrorNumber=EPERM",
}

const dbmHidden = "InaccessiblePaths=-/run/celikpanel -/run/php -/run/php-fpm -/etc/celikpanel -/var/lib/celikpanel -/var/lib/celikpanel-agent -/var/lib/celikpanel-agent-private -/var/log/celikpanel -/root -/opt/celikpanel/toolchains -/var/spool/postfix -/var/backups/celikpanel -/var/www/celikpanel -/run/dbus"

var dbmLimits = []string{
	"LogRateLimitIntervalSec=30s",
	"LogRateLimitBurst=1000",
	"MemoryMax=256M",
	"MemorySwapMax=0",
	"CPUQuota=100%",
	"TasksMax=64",
	"LimitNOFILE=8192",
	"LimitCORE=0",
	"ProcSubset=pid",
}

var dbmExec = []string{
	"MemoryDenyWriteExecute=yes",
	"NoExecPaths=/",
	"ExecPaths=/opt/celikpanel/bin/celikdbmanager",
}

func joinLines(parts ...[]string) []string {
	out := []string{}
	for _, p := range parts {
		out = append(out, p...)
	}
	return out
}

// TestDBManagerRenderTables is the render table: the whole sandbox block for
// Debian 13 (systemd 257 with the BPF framework) and Ubuntu 24.04 (systemd
// 255 without it), each with MariaDB only, PostgreSQL with the address rules
// not proven, and PostgreSQL with the rules proven by the probe.
func TestDBManagerRenderTables(t *testing.T) {
	debian13 := Caps{SystemdVersion: 257, BPFFramework: true, CgroupV2: true, NFTSocketCgroup: true}
	ubuntu2404 := Caps{SystemdVersion: 255, BPFFramework: false, CgroupV2: true, NFTSocketCgroup: true}
	rules := []string{"IPAddressDeny=169.254.0.0/16 fe80::/10 fd00:ec2::254/128 100.100.100.200/32", "IPAddressDeny=any", "IPAddressAllow=localhost"}
	cases := []struct {
		name string
		caps Caps
		net  DBManagerNetwork
		want []string
	}{
		{"debian13 mariadb only", debian13, dbmMariaDBOnly, joinLines(dbmHead,
			[]string{"RestrictAddressFamilies=AF_UNIX", "UMask=0077", dbmHidden, "PrivateNetwork=yes"},
			dbmLimits, []string{"SocketBindDeny=any"}, dbmExec, []string{"PrivatePIDs=yes", "ProtectControlGroups=strict"})},
		// Not proven: the family's metadata deny stays on the program kind's
		// own condition (fix round 1, A2), the address block's: the unified
		// hierarchy and no name server inside the refused addresses.
		{"debian13 postgresql unproven", debian13, dbmPGUnproven, joinLines(dbmHead,
			[]string{"RestrictAddressFamilies=AF_INET AF_INET6 AF_UNIX", "UMask=0077", dbmHidden}, rules[:1],
			dbmLimits, []string{"SocketBindDeny=any"}, dbmExec, []string{"PrivatePIDs=yes", "ProtectControlGroups=strict"})},
		{"debian13 postgresql proven", debian13, dbmPGRulesEnforce, joinLines(dbmHead,
			[]string{"RestrictAddressFamilies=AF_INET AF_INET6 AF_UNIX", "UMask=0077", dbmHidden}, rules,
			dbmLimits, []string{"SocketBindDeny=any"}, dbmExec, []string{"PrivatePIDs=yes", "ProtectControlGroups=strict"})},
		{"ubuntu2404 mariadb only", ubuntu2404, dbmMariaDBOnly, joinLines(dbmHead,
			[]string{"RestrictAddressFamilies=AF_UNIX", "UMask=0077", dbmHidden, "PrivateNetwork=yes"},
			dbmLimits, dbmExec, []string{"ProtectControlGroups=yes"})},
		// Without the BPF framework the program kind carries the block too
		// (the address block's condition), so the tool does.
		{"ubuntu2404 postgresql unproven", ubuntu2404, dbmPGUnproven, joinLines(dbmHead,
			[]string{"RestrictAddressFamilies=AF_INET AF_INET6 AF_UNIX", "UMask=0077", dbmHidden}, rules[:1],
			dbmLimits, dbmExec, []string{"ProtectControlGroups=yes"})},
		// The address rules follow the probe, not the BPF-framework flag
		// (§D.3): Ubuntu 24.04 has no framework, yet a proven verdict
		// renders them. SocketBindDeny= stays with the flag.
		{"ubuntu2404 postgresql proven", ubuntu2404, dbmPGRulesEnforce, joinLines(dbmHead,
			[]string{"RestrictAddressFamilies=AF_INET AF_INET6 AF_UNIX", "UMask=0077", dbmHidden}, rules,
			dbmLimits, dbmExec, []string{"ProtectControlGroups=yes"})},
	}
	for _, tc := range cases {
		got := dbmLines(t, tc.caps, tc.net)
		if !reflect.DeepEqual(got, tc.want) {
			t.Fatalf("%s:\ngot  %q\nwant %q", tc.name, got, tc.want)
		}
	}
}

// TestDBManagerRenderPerSystemd: on every supported systemd the kind gets
// only directives that systemd has, its slice first, never AF_NETLINK, and
// PrivatePIDs= with ProtectControlGroups=strict exactly from 257.
func TestDBManagerRenderPerSystemd(t *testing.T) {
	for _, c := range jitCapsMatrix() {
		for _, n := range []DBManagerNetwork{dbmMariaDBOnly, dbmPGUnproven, dbmPGRulesEnforce} {
			lines := dbmLines(t, c, n)
			if lines[0] != "Slice="+DBManagerSlice {
				t.Fatalf("%+v %+v: first line %q", c, n, lines[0])
			}
			for _, line := range lines {
				if strings.Contains(line, "AF_NETLINK") || strings.Contains(line, "%") && line != "CPUQuota=100%" {
					t.Fatalf("%+v %+v: %q", c, n, line)
				}
			}
			for _, forbidden := range []string{"SendSIGKILL=", "KillMode=", "PrivateUsers=", "BindPaths=", "TemporaryFileSystem=", "SocketBindAllow=", "User=", "Group="} {
				if has(lines, forbidden) {
					t.Fatalf("%+v %+v: %s rendered", c, n, forbidden)
				}
			}
			if has(lines, "PrivatePIDs=yes") != (c.SystemdVersion >= 257) || has(lines, "ProtectControlGroups=strict") != (c.SystemdVersion >= 257) {
				t.Fatalf("%+v: PrivatePIDs/strict control groups wrong: %q", c, lines)
			}
			if has(lines, "SocketBindDeny=any") != c.socketBindEnforced() {
				t.Fatalf("%+v: SocketBindDeny follows the BPF framework: %q", c, lines)
			}
			if has(lines, "PrivateNetwork=yes") != !n.PostgreSQL {
				t.Fatalf("%+v %+v: PrivateNetwork= only where PostgreSQL is not installed", c, n)
			}
			if has(lines, "IPAddressAllow=localhost") != (n.PostgreSQL && n.AddressRules) || has(lines, "IPAddressDeny=any") != (n.PostgreSQL && n.AddressRules) {
				t.Fatalf("%+v %+v: address rules only where PostgreSQL is installed and the probe proved them: %q", c, n, lines)
			}
			// The metadata deny: never less than the program kind on the same
			// host (fix round 1, A2). With a network it is there wherever the
			// program kind has it, and with the rules the probe proved.
			metadata := has(lines, "IPAddressDeny=169.254.0.0/16")
			if n.PostgreSQL && metadata != (n.AddressRules || c.AddressBlockEnforced()) || !n.PostgreSQL && metadata {
				t.Fatalf("%+v %+v: the metadata deny: %q", c, n, lines)
			}
			for _, line := range lines {
				name, _, _ := strings.Cut(line, "=")
				if minimum, ok := DirectiveMinimums[name]; ok && c.SystemdVersion < minimum {
					t.Fatalf("%+v: %s needs systemd %d", c, name, minimum)
				}
			}
		}
	}
}

// dbmNamedDifferences are the differences against the program kind that
// §D.2 names, each with its row. A line is matched by its exact text or, for
// a line that names the program's own folder or port, by its prefix.
var dbmNamedDifferences = []struct {
	only   string // "program" or "dbmanager"
	line   string
	prefix bool
	reason string
}{
	{"program", "Slice=system.slice", false, "D.2: the kind's own slice instead"},
	{"dbmanager", "Slice=celikpanel_dbmanager.slice", false, "D.1/D.2: the kind's own slice with fixed limits"},
	{"program", "RestrictAddressFamilies=AF_INET AF_INET6 AF_UNIX AF_NETLINK", false, "D.2: AF_NETLINK not needed"},
	{"dbmanager", "RestrictAddressFamilies=AF_INET AF_INET6 AF_UNIX", false, "D.2: AF_NETLINK not needed (PostgreSQL installed)"},
	{"dbmanager", "RestrictAddressFamilies=AF_UNIX", false, "D.2/D.3: MariaDB without PostgreSQL: AF_UNIX only"},
	{"program", "TemporaryFileSystem=/var/www/celikpanel:ro", false, "D.2: no folder of its own; the hosting base is hidden instead"},
	{"program", "BindPaths=", true, "D.2: no folder of its own"},
	{"program", "InaccessiblePaths=", true, "D.2: the family's hidden paths, which the kind extends"},
	{"program", "BindReadOnlyPaths=/etc/celikpanel-passwd/", true, "R4b: a site account's filtered account files; the tool's dynamic account is no site's"},
	{"dbmanager", dbmHidden, false, "D.2 adds: the family's paths plus /var/backups/celikpanel, the hosting base and /run/dbus"},
	{"program", "IPAddressDeny=169.254.0.0/16 fe80::/10 fd00:ec2::254/128 100.100.100.200/32", false, "D.2/D.3: MariaDB without PostgreSQL has a private network, which no address reaches"},
	{"dbmanager", "IPAddressDeny=169.254.0.0/16 fe80::/10 fd00:ec2::254/128 100.100.100.200/32", false, "D.2 keeps the metadata deny; with the rules the probe proved, also where the program kind's address block is not written (D.3)"},
	{"dbmanager", "IPAddressDeny=any", false, "D.2 adds where PostgreSQL is installed and the probe proves it (D.3)"},
	{"dbmanager", "IPAddressAllow=localhost", false, "D.2 adds where PostgreSQL is installed and the probe proves it (D.3)"},
	{"dbmanager", "PrivateNetwork=yes", false, "D.2/D.3: MariaDB without PostgreSQL"},
	{"program", "SocketBindAllow=tcp:", true, "D.2: it listens on nothing of its own"},
	{"program", "ExecPaths=" + appDir + " ", true, "D.2: a static program"},
	{"dbmanager", "ExecPaths=/opt/celikpanel/bin/celikdbmanager", false, "D.2: ExecPaths= names the program only"},
	{"dbmanager", "SystemCallFilter=~@privileged @resources @clock", false, "D.2 adds (fix round 4): the groups the tool's release denies in its own unit"},
	{"program", "SystemCallFilter=~io_uring_setup io_uring_enter io_uring_register", false, "R5a: a site's code gets no io_uring; the tool's instance runs CelikPanel's own program"},
}

func dbmNamed(only, line string) bool {
	for _, d := range dbmNamedDifferences {
		if d.only == only && (d.line == line || d.prefix && strings.HasPrefix(line, d.line)) {
			return true
		}
	}
	return false
}

// TestDBManagerDiffAgainstProgramIsNamed: on every supported systemd, with
// and without the BPF framework, for every engine set, each line in which
// the kind differs from the uploaded programs' kind (with the same limits)
// is one §D.2 names; and every named difference occurs somewhere, so the
// table cannot keep a name that no longer applies.
func TestDBManagerDiffAgainstProgramIsNamed(t *testing.T) {
	seen := map[string]bool{}
	// Each form also with a name server inside the refused addresses, where
	// the program kind's address block is not written (v0.1.0-alpha.163).
	matrix := jitCapsMatrix()
	for _, c := range jitCapsMatrix() {
		c.ResolverInBlock = "169.254.169.254"
		matrix = append(matrix, c)
	}
	for _, c := range matrix {
		program := programProfile()
		program.Limits = Limits{MemoryMB: dbmTestMemory, CPUPercent: DBManagerCPUPercent, Tasks: DBManagerTasks}
		programLines, err := Directives(program, c)
		if err != nil {
			t.Fatal(err)
		}
		for _, n := range []DBManagerNetwork{dbmMariaDBOnly, dbmPGUnproven, dbmPGRulesEnforce} {
			dbLines := dbmLines(t, c, n)
			inDB, inProgram := map[string]bool{}, map[string]bool{}
			for _, l := range dbLines {
				inDB[l] = true
			}
			for _, l := range programLines {
				inProgram[l] = true
			}
			for _, l := range programLines {
				if !inDB[l] {
					if !dbmNamed("program", l) {
						t.Fatalf("%+v %+v: the program kind's line %q is missing from the database tool's and §D.2 does not name it", c, n, l)
					}
					seen["program "+l] = true
				}
			}
			for _, l := range dbLines {
				if !inProgram[l] {
					if !dbmNamed("dbmanager", l) {
						t.Fatalf("%+v %+v: the database tool's line %q is not the program kind's and §D.2 does not name it", c, n, l)
					}
					seen["dbmanager "+l] = true
				}
			}
		}
	}
	for _, d := range dbmNamedDifferences {
		found := false
		for key := range seen {
			only, line, _ := strings.Cut(key, " ")
			found = found || only == d.only && (line == d.line || d.prefix && strings.HasPrefix(line, d.line))
		}
		if !found {
			t.Fatalf("the named difference %s %q never occurs", d.only, d.line)
		}
	}
	// The kept lines §D.2 names explicitly are present in both kinds.
	for _, kept := range []string{"NoNewPrivileges=yes", "SystemCallFilter=@system-service", "SystemCallFilter=" + SyscallDeny, "SystemCallErrorNumber=EPERM", "MemoryDenyWriteExecute=yes", "NoExecPaths=/", "ProcSubset=pid", "CPUQuota=100%", "TasksMax=64", "MemorySwapMax=0", "LimitCORE=0", "UMask=0077"} {
		if !has(dbmLines(t, fullCaps(257), dbmPGUnproven), kept) {
			t.Fatalf("the kind lost %s", kept)
		}
	}
}

func TestDBManagerProfileValidation(t *testing.T) {
	good := DBManagerProfile(dbmTestMemory, dbmMariaDBOnly)
	if err := good.Validate(); err != nil {
		t.Fatal(err)
	}
	bad := []func(*Profile){
		func(p *Profile) { p.Unit = "celikrt-5.service" },
		func(p *Profile) { p.User = "celikpanel" },
		func(p *Profile) { p.Group = "celikpanel" },
		func(p *Profile) { p.AppDir = appDir },
		func(p *Profile) { p.Port = 30010 },
		func(p *Profile) { p.SiteID, p.InSlice = 7, true },
		func(p *Profile) { p.WriteExecute = true },
		func(p *Profile) { p.RuntimeDir = RuntimesBase + "/node/22" },
		func(p *Profile) { p.ReadOnlyPaths = []string{"/usr/share"} },
		func(p *Profile) { p.Limits.CPUPercent = 200 },
		func(p *Profile) { p.Limits.Tasks = 128 },
		func(p *Profile) { p.Limits.MemoryMB = 32 },
		func(p *Profile) { p.Limits.NOFILE = 10 },
	}
	for i, change := range bad {
		p := good
		change(&p)
		if err := p.Validate(); err == nil {
			t.Fatalf("case %d: %+v accepted", i, p)
		}
	}
	// Only the database tool carries a network of its own.
	program := programProfile()
	program.DBManager = dbmPGRulesEnforce
	if err := program.Validate(); err == nil {
		t.Fatal("a program profile with the database tool's network was accepted")
	}
}

// TestDBManagerSliceFigures are §D.1's worked figures.
func TestDBManagerSliceFigures(t *testing.T) {
	for _, tc := range []struct{ mem, instance, high, max int }{
		{2048, 256, 276, 307},
		{8192, 256, 1106, 1229},
		{1024, 256, 230, 256}, // 15 % is below one instance: the instance's figure
		{4096, 300, 553, 614},
	} {
		high, max := DBManagerSliceFigures(tc.mem, tc.instance)
		if high != tc.high || max != tc.max {
			t.Fatalf("%d MiB with %d MiB per instance: MemoryHigh=%d MemoryMax=%d, want %d %d", tc.mem, tc.instance, high, max, tc.high, tc.max)
		}
	}
	text, err := DBManagerSliceText(2048, 256)
	if err != nil {
		t.Fatal(err)
	}
	want := "[Unit]\nDescription=CelikPanel database tool instances\nBefore=slices.target\n\n[Slice]\nMemoryHigh=276M\nMemoryMax=307M\nMemorySwapMax=0\nTasksMax=512\n"
	if !strings.HasSuffix(text, want) {
		t.Fatalf("slice text:\n%s", text)
	}
	if _, err := DBManagerSliceText(0, 256); err == nil {
		t.Fatal("a slice without the server's memory was written")
	}
}

// unitSections reads a unit text's non-comment lines.
func unitSections(text string) []string {
	out := []string{}
	for _, line := range strings.Split(text, "\n") {
		if line != "" && !strings.HasPrefix(line, "#") {
			out = append(out, line)
		}
	}
	return out
}

// dbmEgressLines are the SMTP block's two helper lines (part D) as the
// template writes them: systemd expands %i to the subscription's number.
var dbmEgressLines = []string{
	"ExecStartPre=+/usr/lib/celikpanel-sandbox/sandbox-helper egress-add --unit=celikpanel-dbmanager@%i.service",
	"ExecStopPost=-+/usr/lib/celikpanel-sandbox/sandbox-helper egress-remove --unit=celikpanel-dbmanager@%i.service",
}

// TestDBManagerServiceTemplateText is the whole template per case. Part D
// (11 December 2026): where PostgreSQL gives the instances a network and the
// host holds the SMTP block (Caps.EgressEnforced), the helper's two lines
// follow Environment=, in the program kind's form; MariaDB alone (a private
// network) or a host without the block has none.
func TestDBManagerServiceTemplateText(t *testing.T) {
	for _, c := range []Caps{fullCaps(257), {SystemdVersion: 255, CgroupV2: true, NFTSocketCgroup: true}, {SystemdVersion: 255, CgroupV2: true},
		{SystemdVersion: 257, BPFFramework: true, NFTSocketCgroup: true}} {
		for _, n := range []DBManagerNetwork{dbmMariaDBOnly, dbmPGUnproven, dbmPGRulesEnforce} {
			text, err := DBManagerServiceText(c, 2, dbmTestMemory, n)
			if err != nil {
				t.Fatal(err)
			}
			lines := unitSections(text)
			head := []string{
				"[Unit]",
				"Description=CelikPanel database tool of subscription %i",
				"Requires=celikpanel-dbmanager-http@%i.socket celikpanel-dbmanager-control@%i.socket",
				"After=celikpanel-dbmanager-http@%i.socket celikpanel-dbmanager-control@%i.socket",
				"StartLimitIntervalSec=60",
				"StartLimitBurst=5",
				"[Service]",
				"Type=exec",
				"ExecStart=/opt/celikpanel/bin/celikdbmanager -panel -panel-user celikpanel -large-answers 2",
				"Sockets=celikpanel-dbmanager-http@%i.socket celikpanel-dbmanager-control@%i.socket",
				"Restart=no",
				"DynamicUser=yes",
				"User=celikpanel-dbm-%i",
				"Environment=GOMEMLIMIT=204MiB GOMAXPROCS=1",
			}
			sandbox := dbmLines(t, c, n)
			var egress []string
			if n.PostgreSQL && c.NFTSocketCgroup && c.CgroupV2 {
				egress = dbmEgressLines
			}
			if got := DBManagerEgressLines(c, n); !reflect.DeepEqual(got, egress) {
				t.Fatalf("%+v %+v: egress lines %q", c, n, got)
			}
			if !reflect.DeepEqual(lines, joinLines(head, egress, sandbox)) {
				t.Fatalf("%+v %+v: template\n%s", c, n, text)
			}
			// "%i" only in the lines the template writer writes.
			for _, line := range sandbox {
				if strings.Contains(line, "%i") {
					t.Fatalf("a sandbox line carries %%i: %s", line)
				}
			}
			for _, forbidden := range []string{"[Install]", "SendSIGKILL", "KillMode", "PrivateUsers", "WantedBy", "PartOf"} {
				if strings.Contains(text, forbidden) {
					t.Fatalf("the template has %s", forbidden)
				}
			}
		}
	}
	if _, err := DBManagerServiceText(fullCaps(257), 8, dbmTestMemory, dbmMariaDBOnly); err == nil {
		t.Fatal("a bound of eight large answers was accepted")
	}
	if _, err := DBManagerServiceText(fullCaps(257), 2, 32, dbmMariaDBOnly); err == nil {
		t.Fatal("a memory figure below the family's range was accepted")
	}
}

func TestDBManagerSocketTemplateTexts(t *testing.T) {
	for _, which := range []string{"http", "control"} {
		text, err := DBManagerSocketText(which)
		if err != nil {
			t.Fatal(err)
		}
		label := map[string]string{"http": "web socket", "control": "control socket"}[which]
		want := []string{
			"[Unit]",
			"Description=CelikPanel database tool, " + label + " of subscription %i",
			"[Socket]",
			"ListenStream=/run/celikpanel-dbmanager/%i-" + which + ".sock",
			"FileDescriptorName=" + which,
			"Service=celikpanel-dbmanager@%i.service",
			"SocketUser=celikpanel",
			"SocketGroup=celikpanel",
			"SocketMode=0600",
			"DirectoryMode=0711",
			"RemoveOnStop=yes",
			"Accept=no",
		}
		if got := unitSections(text); !reflect.DeepEqual(got, want) {
			t.Fatalf("%s socket:\ngot  %q\nwant %q", which, got, want)
		}
		for _, forbidden := range []string{"[Install]", "PartOf", "WantedBy"} {
			if strings.Contains(text, forbidden) {
				t.Fatalf("%s socket has %s", which, forbidden)
			}
		}
	}
	if _, err := DBManagerSocketText("other"); err == nil {
		t.Fatal("a third socket was rendered")
	}
}

// TestFamilyRenderUnchangedByTheKind: the kinds that existed before render
// exactly what they rendered (the same lines in the same order); the kind's
// cases only add branches.
func TestFamilyRenderUnchangedByTheKind(t *testing.T) {
	lines, err := Directives(programProfile(), fullCaps(257))
	if err != nil {
		t.Fatal(err)
	}
	names := make([]string, len(lines))
	for i, l := range lines {
		names[i], _, _ = strings.Cut(l, "=")
	}
	want := []string{"Slice", "NoNewPrivileges", "ProtectSystem", "ProtectHome", "PrivateTmp", "PrivateDevices",
		"ProtectKernelTunables", "ProtectKernelModules", "ProtectKernelLogs", "ProtectClock", "ProtectHostname",
		"ProtectProc", "PrivateIPC", "RestrictSUIDSGID", "RestrictRealtime", "RestrictNamespaces", "LockPersonality",
		"RemoveIPC", "CapabilityBoundingSet", "AmbientCapabilities", "SystemCallArchitectures", "SystemCallFilter",
		"SystemCallFilter", "SystemCallFilter", "SystemCallErrorNumber", "RestrictAddressFamilies", "UMask", "TemporaryFileSystem",
		"BindPaths", "BindReadOnlyPaths", "InaccessiblePaths", "IPAddressDeny", "LogRateLimitIntervalSec", "LogRateLimitBurst", "MemoryMax",
		"MemorySwapMax", "CPUQuota", "TasksMax", "LimitNOFILE", "LimitCORE", "ProcSubset", "SocketBindAllow",
		"SocketBindDeny", "MemoryDenyWriteExecute", "NoExecPaths", "ExecPaths", "PrivatePIDs", "ProtectControlGroups"}
	if !reflect.DeepEqual(names, want) {
		t.Fatalf("the program kind's render changed:\n%q", names)
	}
	if !has(lines, "RestrictAddressFamilies=AF_INET AF_INET6 AF_UNIX AF_NETLINK") || !has(lines, "InaccessiblePaths=-/run/celikpanel ") {
		t.Fatalf("the program kind's values changed: %q", lines)
	}
	// The kind's own slice is only the kind's.
	sorted := append([]string{}, lines...)
	sort.Strings(sorted)
	for _, l := range sorted {
		if strings.Contains(l, DBManagerSlice) || strings.Contains(l, "/var/backups/celikpanel") || l == "PrivateNetwork=yes" {
			t.Fatalf("the program kind got the database tool's line %q", l)
		}
	}
}
