package sitesandbox

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/alicelik/celikpanel/internal/hostingpath"
)

// The database tool's sandbox kind (docs/DBMANAGER-JOIN-DESIGN.md §D.2):
// CelikDBManager, the program CelikPanel carries in place of the two PHP
// database tools, runs one instance per subscription from the template
// celikpanel-dbmanager@.service. Its sandbox block is rendered by the same
// render as the uploaded programs' (Directives), so a protection added to the
// family reaches it too. Every line in which it differs from the program kind
// is one §D.2 names; TestDBManagerDiffAgainstProgramIsNamed holds that.
//
// Veritabanı aracının koruma türü: araç, yüklenen programlarla aynı
// çizimden çıkar; programdan her farkı tasarımın D.2 bölümünde adı geçen bir
// farktır.

// KindDBManager is the database tool's instance (one per subscription).
const KindDBManager Kind = "dbmanager"

// DBManagerSlice is the slice every instance runs in (§D.1). It has no dash:
// systemd reads a dash in a slice's name as nesting, so the instances sit at
// /celikpanel_dbmanager.slice/<unit>, depth two, as the site slices do.
const DBManagerSlice = "celikpanel_dbmanager.slice"

// DBManagerProgram is the carried program; ExecPaths= names this one file.
const DBManagerProgram = "/opt/celikpanel/bin/celikdbmanager"

// DBManagerServiceTemplate is the instances' template unit.
const DBManagerServiceTemplate = "celikpanel-dbmanager@.service"

// DBManagerSyscallDeny is the kind's own system-call deny line, besides the
// family's (SyscallDeny): the groups the tool's release denies in its own
// unit (release/systemd/celikdbmanager-panel.service of the other project)
// and the family does not: @privileged, @resources and @clock. The tool's
// program ran under that stricter filter in the other project's own proof.
// ProtectClock=yes already filters the calls that set the clock; the line
// names the group as the release does (§D.2, fix round 4 of 12 December 2026).
const DBManagerSyscallDeny = "~@privileged @resources @clock"

// DBManagerBackups is hidden from the instances besides the family's paths.
const DBManagerBackups = "/var/backups/celikpanel"

// DBManagerCPUPercent and DBManagerTasks are the instance's fixed limits:
// one processor (GOMAXPROCS=1 in the unit keeps Go's threads to it) and 64
// tasks (§D.2).
const (
	DBManagerCPUPercent = 100
	DBManagerTasks      = 64
)

// DBManagerNetwork is what the instance's network lines follow (§D.3).
type DBManagerNetwork struct {
	// PostgreSQL: PostgreSQL is installed on this server, so the instance
	// needs AF_INET and AF_INET6 to reach its loopback port. Without it
	// (MariaDB only, or no engine yet) the instance gets AF_UNIX only and a
	// private network namespace.
	PostgreSQL bool
	// AddressRules: the address-rule probe proved IPAddressDeny= and
	// IPAddressAllow= enforced on this host (the last proven verdict). Only
	// then are the address rules rendered; a rule systemd accepts but does
	// not apply would only look like protection.
	AddressRules bool
}

// dbManagerHiddenPaths are hidden from the instance besides the family's:
// CelikPanel's backups, the whole hosting tree (the tool has no folder of its
// own) and the system bus (it shows every unit's command line).
func dbManagerHiddenPaths() []string {
	out := append([]string{}, InaccessiblePaths...)
	return append(out, DBManagerBackups, hostingpath.HostingBase(), PHPHiddenBus)
}

// validateDBManager checks a dbmanager profile: no account (DynamicUser= is
// written by the template, outside the render), no folder, runtime or port,
// the fixed processor and task limits and a memory figure in the family's
// range. No sandbox line of this kind carries "%i".
func (p Profile) validateDBManager() error {
	if p.Unit != DBManagerServiceTemplate {
		return errors.New("the database tool's sandbox is rendered for its template unit only")
	}
	if p.User != "" || p.Group != "" || p.AppDir != "" || len(p.ReadOnlyPaths) > 0 || p.RuntimeDir != "" ||
		p.Port != 0 || len(p.ExtraPorts) > 0 || p.SiteID != 0 || p.InSlice || p.WriteExecute {
		return errors.New("the database tool's instance has no account, folder, runtime, port or site of its own")
	}
	l := p.Limits
	if l.MemoryMB < 64 || l.MemoryMB > 65536 || l.CPUPercent != DBManagerCPUPercent || l.Tasks != DBManagerTasks {
		return errors.New("the database tool's limits are one processor, 64 tasks and 64 to 65536 MB of memory")
	}
	if l.NOFILE != 0 && (l.NOFILE < 256 || l.NOFILE > 65536) {
		return errors.New("the open-file limit is outside the sandbox range")
	}
	return nil
}

// DBManagerProfile is the instance's profile for a host with these engines
// and this proven address-rule verdict. memoryMiB is the pin's
// memory_max_mib (§E.3).
func DBManagerProfile(memoryMiB int, network DBManagerNetwork) Profile {
	return Profile{
		Kind:      KindDBManager,
		Unit:      DBManagerServiceTemplate,
		Limits:    Limits{MemoryMB: memoryMiB, CPUPercent: DBManagerCPUPercent, Tasks: DBManagerTasks},
		Level:     LevelFull,
		DBManager: network,
	}
}

// dbManagerAddressFamilies is RestrictAddressFamilies= of the kind (§D.2,
// §D.3): never AF_NETLINK; AF_INET and AF_INET6 only where PostgreSQL is.
func dbManagerAddressFamilies(n DBManagerNetwork) string {
	if n.PostgreSQL {
		return "AF_INET AF_INET6 AF_UNIX"
	}
	return "AF_UNIX"
}

// DBManagerSliceFigures are the slice's limits (§D.1): MemoryMax= is the
// larger of one instance's figure and 15 % of the server's memory, rounded to
// the nearest MiB; MemoryHigh= is 90 % of it.
func DBManagerSliceFigures(memTotalMiB, instanceMiB int) (high, max int) {
	max = (memTotalMiB*15 + 50) / 100
	if max < instanceMiB {
		max = instanceMiB
	}
	high = (max*9 + 5) / 10
	return high, max
}

// DBManagerSliceTasks is the slice's TasksMax= (§D.1): eight instances at
// their own limit of 64.
const DBManagerSliceTasks = 512

// dbManagerNetworkDirectives are the kind's network lines, placed where the
// family's metadata deny (the address block) stands for the other kinds
// (§D.2, §D.3).
func dbManagerNetworkDirectives(n DBManagerNetwork) []directive {
	if !n.PostgreSQL {
		// §D.3: MariaDB without PostgreSQL. No IP and no abstract socket
		// of the host is reachable; the MariaDB socket is a file and stays
		// reachable. No address rule is needed, so none is rendered.
		return []directive{{line: "PrivateNetwork=yes"}}
	}
	if !n.AddressRules {
		// §D.3: not enforced, or never proven. IPAddressDeny=any and
		// IPAddressAllow=localhost are left out, and the Agent's Prepare and
		// State answer DBM_REDUCED_PROTECTION or DBM_PROTECTION_UNKNOWN. The
		// family's metadata deny stays on the program kind's own condition,
		// whatever the probe says: the tool never has less than the program
		// kind on the same host (fix round 1, A2). That condition is the
		// address block's own (AddressBlockEnforced: the unified hierarchy,
		// and no name server of the server inside the refused addresses),
		// the same line every other kind carries.
		return []directive{{line: AddressBlockLine(), cgroup: true}}
	}
	// §D.3: proven enforced by the probe, not by a flag of the host. The
	// family's metadata deny is kept (§D.2 "keeps"); here the probe proved
	// the rules enforced, so it is written without any condition.
	return []directive{
		{line: AddressBlockLine()},
		{line: "IPAddressDeny=any"},
		{line: "IPAddressAllow=localhost"},
	}
}

// DBManagerServiceText is the service template's text (§D.1) with the
// rendered sandbox block. largeAnswers is the pin's bound on large answers in
// flight, memoryMiB its memory_max_mib. The account, the sockets and the
// command are written here, outside the render; "%i" appears only in them.
func DBManagerServiceText(caps Caps, largeAnswers, memoryMiB int, network DBManagerNetwork) (string, error) {
	if largeAnswers < 1 || largeAnswers > 2 {
		return "", errors.New("the bound on large answers is 1 or 2")
	}
	lines, err := Directives(DBManagerProfile(memoryMiB, network), caps)
	if err != nil {
		return "", err
	}
	if len(lines) == 0 || lines[0] != "Slice="+DBManagerSlice {
		return "", errors.New("the database tool's render must begin with its slice")
	}
	var b strings.Builder
	b.WriteString("# The database tool of one subscription, written by CelikPanel (docs/DBMANAGER-JOIN-DESIGN.md section D).\n")
	b.WriteString("# Each instance (celikpanel-dbmanager@<subscription>.service) starts only when CelikPanel connects to\n")
	b.WriteString("# its sockets; nothing starts at boot, and no website, mail, DNS, database, scheduled job or\n")
	b.WriteString("# certificate depends on it. See: systemctl list-units 'celikpanel-dbmanager*' 'celikpanel_dbmanager.slice'\n")
	b.WriteString("# Your own settings go in celikpanel-dbmanager@.service.d/*.conf (systemd drop-ins); CelikPanel never\n")
	b.WriteString("# writes or removes them. An edit to this file is kept and reported; it is not written again.\n")
	b.WriteString("# Bu dosya veritabanı aracının birimidir; kendi ayarlarınız .d/*.conf içine, CelikPanel onlara dokunmaz.\n")
	b.WriteString("[Unit]\n")
	b.WriteString("Description=CelikPanel database tool of subscription %i\n")
	b.WriteString("Requires=" + DBManagerSocketTemplate("http", "%i") + " " + DBManagerSocketTemplate("control", "%i") + "\n")
	b.WriteString("After=" + DBManagerSocketTemplate("http", "%i") + " " + DBManagerSocketTemplate("control", "%i") + "\n")
	b.WriteString("StartLimitIntervalSec=60\n")
	b.WriteString("StartLimitBurst=5\n")
	b.WriteString("\n[Service]\n")
	b.WriteString("Type=exec\n")
	b.WriteString("ExecStart=" + DBManagerExecStart(largeAnswers) + "\n")
	b.WriteString("Sockets=" + DBManagerSocketTemplate("http", "%i") + " " + DBManagerSocketTemplate("control", "%i") + "\n")
	b.WriteString("Restart=no\n")
	b.WriteString("DynamicUser=yes\n")
	b.WriteString("User=" + DBManagerUserPrefix + "%i\n")
	fmt.Fprintf(&b, "Environment=GOMEMLIMIT=%dMiB GOMAXPROCS=1\n", memoryMiB*8/10)
	// The SMTP block (part D, 11 December 2026): where PostgreSQL gives the
	// instances a network and this host holds the block, the helper's two
	// lines in the program kind's form. They carry "%i", so the template
	// writer writes them, outside the render.
	for _, line := range DBManagerEgressLines(caps, network) {
		b.WriteString(line + "\n")
	}
	// The stop (decision of 8 December 2026, §D.2): PrivatePIDs=yes is kept
	// on systemd 257, where a stop of the one-process unit sends SIGTERM and
	// SIGKILL at once. No SendSIGKILL= and no KillMode= is written: a hung
	// program must not survive a stop. The Agent's Stop is to read
	// Result=signal after its own stop as a successful stop
	// (cmd/agent/dbmanager_units.go, dbManagerStopped).
	// TestDBManagerRenderPerSystemd holds that neither line is rendered.
	b.WriteString("# --- generated: internal/sitesandbox, kind dbmanager, for this host's systemd (D.2) ---\n")
	for _, line := range lines {
		b.WriteString(line + "\n")
	}
	return b.String(), nil
}

// DBManagerUserPrefix names each instance's dynamic account
// (celikpanel-dbm-<subscription>). The hyphen keeps it apart from the
// panel's site and database-user names (underscores).
const DBManagerUserPrefix = "celikpanel-dbm-"

// DBManagerPanelAccount is the one account the sockets belong to and the
// tool lets connect (its peer check).
const DBManagerPanelAccount = "celikpanel"

// DBManagerExecStart is the instance's command line.
func DBManagerExecStart(largeAnswers int) string {
	return DBManagerProgram + " -panel -panel-user " + DBManagerPanelAccount + " -large-answers " + strconv.Itoa(largeAnswers)
}

// DBManagerInstanceUnit is the instance unit of a subscription.
func DBManagerInstanceUnit(subscription int64) string {
	return "celikpanel-dbmanager@" + strconv.FormatInt(subscription, 10) + ".service"
}

// The SMTP block for the database tool's instances (part D of
// docs/DBMANAGER-JOIN-DESIGN.md, 11 December 2026). Every other kind of unit
// that runs a site's code is kept from the mail ports by the SMTP block
// (egress.go); an instance with a network is kept from them the same way: the
// same helper, the same two lines, the same table and set. The helper and the
// guard accept the instance by a rule of its own, never by widening the
// sites' rules: ValidUnitName and UnitControlGroupAllowed answer exactly as
// before for every name.
//
// Veritabanı aracının örnekleri de, ağları olduğunda, sitelerin programları
// gibi posta engelinin içindedir; yardımcı ve bekçi onları kendi kurallarıyla,
// sitelerin kuralları genişletilmeden tanır.

// dbManagerInstancePattern is an instance's name: its subscription's number,
// one to sixteen digits without a leading zero (ValidDBManagerSubscription),
// and nothing else.
var dbManagerInstancePattern = regexp.MustCompile(`^celikpanel-dbmanager@[1-9][0-9]{0,15}\.service$`)

// DBManagerInstanceName reports whether unit is an instance of the tool's
// service template in DBManagerInstanceUnit's form.
func DBManagerInstanceName(unit string) bool { return dbManagerInstancePattern.MatchString(unit) }

// DBManagerInstanceControlGroup is the one place an instance runs: its own
// slice, depth two (/celikpanel_dbmanager.slice/<unit>), where the SMTP set's
// "socket cgroupv2 level 2" matches it.
func DBManagerInstanceControlGroup(unit string) string { return "/" + DBManagerSlice + "/" + unit }

// dbManagerTemplateInstance is the instance's own name as the service
// template writes it in its lines ("%i" is the subscription's number).
const dbManagerTemplateInstance = "celikpanel-dbmanager@%i.service"

// DBManagerEgressLines are the service template's helper lines for the SMTP
// block, in the program kind's form (HelperLines): ExecStartPre=+, which
// refuses the start when the instance's cgroup cannot be put into the set
// (fail closed), and ExecStopPost=-+, which takes it out after the stop.
// Only where PostgreSQL gives the instances a network and this host holds
// the block; with PrivateNetwork=yes (MariaDB only) there is no network to
// block and nothing is added.
func DBManagerEgressLines(caps Caps, network DBManagerNetwork) []string {
	if !network.PostgreSQL || !caps.EgressEnforced() {
		return nil
	}
	return []string{
		"ExecStartPre=+" + HelperCommand(EgressAddArgs(dbManagerTemplateInstance)),
		"ExecStopPost=-+" + HelperCommand(EgressRemoveArgs(dbManagerTemplateInstance)),
	}
}

// EgressUnitName is the helper's rule for egress-add and egress-remove: a
// sandboxed unit (ValidUnitName, unchanged) or the database tool's instance
// (DBManagerInstanceName). Nothing else of the helper (bind, unbind, the site
// steps) takes the tool's name.
func EgressUnitName(unit string) bool { return ValidUnitName(unit) || DBManagerInstanceName(unit) }

// EgressControlGroupAllowed reports whether cgroup is where the SMTP block
// takes unit: for the tool's instance exactly its own slice's place, for
// every other unit UnitControlGroupAllowed's answer, unchanged.
func EgressControlGroupAllowed(cgroup, unit string) bool {
	if DBManagerInstanceName(unit) {
		return cgroup == DBManagerInstanceControlGroup(unit)
	}
	_, ok := UnitControlGroupAllowed(cgroup, unit)
	return ok
}

// EgressElementFor is the SMTP set's element for unit running in cgroup:
// CgroupElementFor's answer for a sandboxed unit; for the tool's instance
// only its own slice's place, anything else refused (the set matches depth
// two only).
func EgressElementFor(cgroup, unit string) (string, error) {
	if !DBManagerInstanceName(unit) {
		return CgroupElementFor(cgroup, unit)
	}
	if cgroup != DBManagerInstanceControlGroup(unit) {
		return "", fmt.Errorf("%s runs in %q, not in %s", unit, cgroup, DBManagerInstanceControlGroup(unit))
	}
	return `{ "` + strings.TrimPrefix(cgroup, "/") + `" }`, nil
}

// EgressDefaultElement is the element the helper uses when neither its own
// cgroup line nor systemd names the unit's place: the system slice's, as
// before, for a sandboxed unit (CgroupElement); the tool's own slice's for
// its instance. nft turns the path into the cgroup's inode, so for a unit
// that does not run there the add fails and the unit does not start.
func EgressDefaultElement(unit string) (string, error) {
	if !DBManagerInstanceName(unit) {
		return CgroupElement(unit)
	}
	return EgressElementFor(DBManagerInstanceControlGroup(unit), unit)
}

// DBManagerInstanceSocket is a socket instance of a subscription.
func DBManagerInstanceSocket(which string, subscription int64) string {
	return DBManagerSocketTemplate(which, strconv.FormatInt(subscription, 10))
}

// DBManagerSocketDir holds every instance's two sockets (0711: the panel
// connects by path; other accounts cannot list the subscriptions).
const DBManagerSocketDir = "/run/celikpanel-dbmanager"

// DBManagerSocketTemplate is a socket unit's name for an instance ("%i" in
// the templates' own text, a subscription id elsewhere). which is "http" or
// "control".
func DBManagerSocketTemplate(which, instance string) string {
	return "celikpanel-dbmanager-" + which + "@" + instance + ".socket"
}

// DBManagerSocketText is a socket template's text (§D.1). which is "http" or
// "control"; it is also the FileDescriptorName= by which the tool tells the
// two apart.
func DBManagerSocketText(which string) (string, error) {
	if which != "http" && which != "control" {
		return "", errors.New("a database tool socket is http or control")
	}
	label := "web socket"
	if which == "control" {
		label = "control socket"
	}
	var b strings.Builder
	b.WriteString("# The database tool's " + label + " of one subscription, written by CelikPanel (docs/DBMANAGER-JOIN-DESIGN.md section D).\n")
	b.WriteString("# Only the panel's account may connect (mode 0600, and the tool checks every connection's account).\n")
	b.WriteString("# Your own settings go in " + DBManagerSocketTemplate(which, "") + ".d/*.conf; CelikPanel never writes or removes them.\n")
	b.WriteString("[Unit]\n")
	b.WriteString("Description=CelikPanel database tool, " + label + " of subscription %i\n")
	b.WriteString("\n[Socket]\n")
	b.WriteString("ListenStream=" + DBManagerSocketDir + "/%i-" + which + ".sock\n")
	b.WriteString("FileDescriptorName=" + which + "\n")
	b.WriteString("Service=celikpanel-dbmanager@%i.service\n")
	b.WriteString("SocketUser=" + DBManagerPanelAccount + "\n")
	b.WriteString("SocketGroup=" + DBManagerPanelAccount + "\n")
	b.WriteString("SocketMode=0600\n")
	b.WriteString("DirectoryMode=0711\n")
	b.WriteString("RemoveOnStop=yes\n")
	b.WriteString("Accept=no\n")
	return b.String(), nil
}

// DBManagerSliceText is the slice's text (§D.1) for a server with
// memTotalMiB of memory and an instance figure of instanceMiB.
func DBManagerSliceText(memTotalMiB, instanceMiB int) (string, error) {
	if memTotalMiB <= 0 || instanceMiB < 64 {
		return "", errors.New("the database tool's slice needs the server's memory and the instance's figure")
	}
	high, max := DBManagerSliceFigures(memTotalMiB, instanceMiB)
	var b strings.Builder
	b.WriteString("# The limits of every database tool instance together, written by CelikPanel (docs/DBMANAGER-JOIN-DESIGN.md section D.1).\n")
	b.WriteString("# When the instances reach the memory limit the kernel stops one of them, never a hosted program.\n")
	b.WriteString("# Your own settings go in " + DBManagerSlice + ".d/*.conf; CelikPanel never writes or removes them.\n")
	b.WriteString("[Unit]\n")
	b.WriteString("Description=CelikPanel database tool instances\n")
	b.WriteString("Before=slices.target\n")
	b.WriteString("\n[Slice]\n")
	fmt.Fprintf(&b, "MemoryHigh=%dM\n", high)
	fmt.Fprintf(&b, "MemoryMax=%dM\n", max)
	b.WriteString("MemorySwapMax=0\n")
	fmt.Fprintf(&b, "TasksMax=%d\n", DBManagerSliceTasks)
	return b.String(), nil
}
