package sitesandbox

import (
	"encoding/json"
	"fmt"
	"reflect"
	"sort"
	"strconv"
	"strings"
)

// Reading the database tool's units back (docs/DBMANAGER-JOIN-DESIGN.md
// §D.6), its seal record and the address-rule probe's verdict (§D.3). This
// file holds what can be decided from text alone; the Agent reads the host
// (systemctl show, the files, the probe's listeners) and hands the text here.
//
// Veritabanı aracının birimlerinin geri okunması, mühür kaydı ve adres
// kuralı yoklamasının kararı: burada yalnız metinden verilen kararlar durur.

// The codes of §C.7 these readings give, and the findings of their own for
// what D.6 shows without closing Open.
const (
	DBMTemplateChanged = "DBM_TEMPLATE_CHANGED"
	DBMBreakingSetting = "DBM_BREAKING_SETTING"
	DBMReducedByOwner  = "DBM_PROTECTION_REDUCED_BY_OWNER"
	DBMOwnerSetting    = "DBM_OWNER_SETTING"
	// DBMUnitsDiffer (kind unknown): an effective value differs from the
	// render and no file of the owner's explains it, so it is CelikPanel's
	// own state (a reload not yet done, a render that failed) or a form of
	// systemctl show this reading does not know, never the owner's setting
	// (fix round 1, B1). On a breaking property it closes Open.
	DBMUnitsDiffer      = "DBM_UNITS_DIFFER"
	DBMProbeEnforced    = "enforced"
	DBMProbeNotEnforced = "not_enforced"
	DBMProbeUnknown     = "unknown"
)

// DBManagerShowProperties are the properties the Agent reads of an instance
// (systemctl show -p ...) to compare its effective settings with the render.
// ControlGroup is not among them: systemd shows it empty for an instance that
// does not run, which is every instance at its first Open (seen on systemd
// 257, fix round 1), and Slice= carries the same check as a configured value.
// NeedDaemonReload tells a reload not yet done from an owner's setting.
// ExecStartPre and ExecStopPost carry the SMTP block's helper lines where the
// template has them (part D, 11 December 2026).
func DBManagerShowProperties() []string {
	out := []string{"FragmentPath", "DropInPaths", "NeedDaemonReload", "ExecStart", "DynamicUser", "PrivateUsers", "Slice",
		"PrivateNetwork", "RestrictAddressFamilies", "IPAddressAllow", "NoExecPaths", "ExecPaths",
		"SystemCallErrorNumber", "LoadState", "ActiveState", "SubState", "Result"}
	for _, name := range ShowProperties() {
		switch name {
		case "Group", "ControlGroup", "BindPaths", "BindReadOnlyPaths", "Requires", "After", "ExecStartPost",
			"StartLimitIntervalUSec", "StartLimitBurst", "EnvironmentFiles", "ReadWritePaths",
			// 13 December 2026: read for the other kinds' LoginJailsHidden,
			// which the database tool's kind does not carry.
			"InaccessiblePaths":
			continue
		}
		out = append(out, name)
	}
	return out
}

// DBManagerSocketShowProperties are the properties read of a socket instance.
func DBManagerSocketShowProperties() []string {
	return []string{"FragmentPath", "DropInPaths", "NeedDaemonReload", "Listen", "SocketUser", "SocketGroup", "SocketMode",
		"LoadState", "ActiveState", "SubState", "Result"}
}

// DBManagerBreaking are the service properties whose difference breaks the
// tool or its isolation (§D.6): Open is closed until the owner changes it.
var DBManagerBreaking = []string{"ExecStart", "User", "DynamicUser", "PrivateUsers", "Slice"}

// DBManagerBlockingUnexplained are the service properties whose difference
// closes Open only when no file of the server owner's explains it (fix round
// 1 of part D, review B SHOULD FIX 1 c): the SMTP block's helper lines, which
// are expected only where PostgreSQL gives the instances a network and the
// server holds the block. Missing with nothing of the owner's behind them,
// they are CelikPanel's own state (DBM_UNITS_DIFFER) and the instance would
// run with a network outside the block, so Open stays closed until the
// render has put them back. An owner's file that takes them out stays
// "protection reduced by your settings in {file}" and does not close Open
// (§D.6, D-022).
var DBManagerBlockingUnexplained = []string{"ExecStartPre", "ExecStopPost"}

// DBManagerUnreadServiceKeys and DBManagerUnreadSocketKeys are unit-file
// keys the read-back does not compare but which weaken the sandbox, its
// limits or the stop, or let another account reach the sockets, or whose
// effect the reading cannot judge (fix round 1, A4; fix round 2, SHOULD FIX
// 2): an owner's file that sets one is "protection reduced by your settings
// in {file}", never an ordinary owner setting. Every key CelikPanel's own
// templates write is either compared (DBManagerExpected,
// DBManagerSocketExpected), on one of these lists, on the breaking lists
// below, or on DBManagerNeutralKeys; TestDBManagerTemplateKeysAreAllJudged
// derives that from the rendered templates, so a key added to a template
// later cannot be forgotten. A line that is the same as a line of
// CelikPanel's render changes nothing and is not counted; a key with an
// empty value is a reset. InaccessiblePaths= counts only as a reset (adding
// paths hides more), and a standard stream only when it goes to a file.
var (
	DBManagerUnreadServiceKeys = []string{"Group", "SupplementaryGroups", "BindPaths", "BindReadOnlyPaths",
		"ReadWritePaths", "InaccessiblePaths", "ExecStartPre", "ExecStartPost", "ExecCondition", "ExecReload",
		"ExecStop", "ExecStopPost", "EnvironmentFile", "PassEnvironment", "Sockets", "KillMode", "SendSIGKILL",
		"StateDirectory", "CacheDirectory", "LogsDirectory", "RuntimeDirectory", "ConfigurationDirectory",
		"LoadCredential", "NetworkNamespacePath", "JoinsNamespaceOf",
		// Rendered by CelikPanel's template but not read back (fix round 2).
		"SystemCallFilter", "SystemCallArchitectures", "RestrictNamespaces", "LimitCORE", "LimitNOFILE",
		"CPUQuota", "LogRateLimitIntervalSec", "Environment", "Type", "Restart", "StartLimitIntervalSec",
		"StartLimitBurst",
		// The families the re-check of fix round 1 named (fix round 2).
		"SocketBindAllow", "Delegate", "DeviceAllow", "DevicePolicy", "UnsetEnvironment", "StandardInput",
		"StandardOutput", "StandardError", "PAMName", "RootImage", "MountImages", "ExtensionImages",
		"ExtensionDirectories", "TimeoutStopSec", "TimeoutSec", "TimeoutStopFailureMode", "KillSignal",
		"FinalKillSignal"}
	DBManagerUnreadSocketKeys = []string{"DirectoryMode", "Symlinks", "ExecStartPre",
		"ExecStartPost", "ExecStopPre", "ExecStopPost"}
	// DBManagerBreakingSocketKeys are socket keys the read-back does not
	// compare whose setting in an owner's file breaks the tool or its
	// isolation (fix round 2): another Service= or Accept=yes hands the
	// panel's connections to another unit, another FileDescriptorName= keeps
	// the tool from telling its two sockets apart, and without RemoveOnStop=
	// no stop can be confirmed (a stop is confirmed when the socket files are
	// gone, §D.4). Open is closed until the server's owner changes it.
	DBManagerBreakingSocketKeys = []string{"Service", "Accept", "FileDescriptorName", "RemoveOnStop"}
	// DBManagerNeutralKeys are template keys that change nothing of an
	// instance's sandbox, limits, account, command, sockets or stop: its
	// description, and the order and the other units it starts with. They are
	// on DBManagerHarmlessKeys below.
	DBManagerNeutralKeys = []string{"Description", "Requires", "After"}
	// DBManagerHarmlessKeys are the ONLY keys an owner's file may set and still
	// be an ordinary owner setting (alpha.169 fix round, S3 (b)); every other
	// key it sets is "protection reduced by your settings" (or breaking, above),
	// whether or not a list here names it, so a key nobody thought of is never
	// called harmless. Each one changes how the tool is named, ordered or
	// weighed against other programs, never what it may reach, its account,
	// its command, its limits or its stop:
	//   - Description: the name systemctl prints.
	//   - Requires, After: which units start with it and in what order
	//     (DBManagerNeutralKeys; CelikPanel's template writes them).
	//   - Nice: the scheduling priority of its processes; CPUQuota= and the
	//     slice's limits still bound the time they get.
	//   - CPUWeight, StartupCPUWeight, IOWeight, StartupIOWeight: its share of
	//     the processor and the disks against its neighbours in the slice;
	//     the limits stay the same.
	DBManagerHarmlessKeys = append(append([]string{}, DBManagerNeutralKeys...),
		"Nice", "CPUWeight", "StartupCPUWeight", "IOWeight", "StartupIOWeight")
)

// dbManagerHarmless says whether a key is on DBManagerHarmlessKeys.
func dbManagerHarmless(key string) bool {
	for _, harmless := range DBManagerHarmlessKeys {
		if key == harmless {
			return true
		}
	}
	return false
}

// dbManagerKeyCounts says whether a value an owner's file gives a key of the
// fixed lists counts: InaccessiblePaths= only as a reset, a standard stream
// only when it goes to a file the service manager opens outside the sandbox.
func dbManagerKeyCounts(key, value string) bool {
	switch key {
	case "InaccessiblePaths":
		return value == ""
	case "StandardInput", "StandardOutput", "StandardError":
		for _, prefix := range []string{"file:", "append:", "truncate:"} {
			if strings.HasPrefix(value, prefix) {
				return true
			}
		}
		return false
	}
	return true
}

// dbManagerDeniedSet is how systemd prints IPAddressDeny= of the metadata
// addresses, and dbManagerAny and dbManagerLocalhost how it prints "any" and
// "localhost" (seen on systemd 257, fix round 1: "any" is 0.0.0.0/0 and ::/0,
// "localhost" 127.0.0.0/8 and ::1/128, the list in no fixed order, and the
// metadata prefixes kept beside "any").
var (
	dbManagerAny       = []string{"0.0.0.0/0", "::/0"}
	dbManagerLocalhost = []string{"127.0.0.0/8", "::1/128"}
)

// DBManagerExpected is what an instance's `systemctl show` must say for the
// render of this host (§D.6). The family's Expected supplies the properties
// the two kinds share; the kind's own are set here. The address rules are
// compared exactly (fix round 1, A4): a widened IPAddressAllow= lets an
// address through every deny. How systemctl prints ExecPaths= and
// NoExecPaths= was seen on systemd 257; the real-system step confirms the
// forms on 255.
func DBManagerExpected(c Caps, largeAnswers, memoryMiB int, network DBManagerNetwork, subscription int64) map[string]Expectation {
	p := DBManagerProfile(memoryMiB, network)
	unit := DBManagerInstanceUnit(subscription)
	e := Expected(p, c, unit)
	for _, name := range []string{"Group", "ControlGroup", "BindPaths", "BindReadOnlyPaths", "Requires", "After", "ExecStartPre",
		"ExecStartPost", "ExecStopPost", "IPAddressDeny", "SocketBindDeny", "ReadWritePaths"} {
		delete(e, name)
	}
	e["User"] = Expectation{Value: DBManagerUser(subscription)}
	e["Slice"] = Expectation{Value: DBManagerSlice}
	e["DynamicUser"] = Expectation{Value: "yes"}
	e["PrivateUsers"] = Expectation{Value: "no"}
	e["ExecStart"] = Expectation{Value: "argv[]=" + DBManagerExecStart(largeAnswers) + " ;", Contains: true}
	e["MemoryDenyWriteExecute"] = Expectation{Value: "yes"}
	e["SystemCallErrorNumber"] = Expectation{Either: []string{"EPERM", "1"}}
	e["RestrictAddressFamilies"] = Expectation{Set: strings.Fields(dbManagerAddressFamilies(network))}
	e["NoExecPaths"] = Expectation{Value: "/"}
	e["ExecPaths"] = Expectation{Value: DBManagerProgram}
	switch {
	case !network.PostgreSQL:
		e["PrivateNetwork"] = Expectation{Value: "yes"}
	case network.AddressRules:
		// The metadata prefixes beside "any", or "any" alone if a systemd
		// folds the covered prefixes into it: both deny every address that
		// IPAddressAllow= does not name.
		e["IPAddressDeny"] = Expectation{Sets: [][]string{append(append([]string{}, DeniedAddresses...), dbManagerAny...), dbManagerAny}}
		e["IPAddressAllow"] = Expectation{Set: dbManagerLocalhost}
	case c.AddressBlockEnforced():
		// Not proven: the family's metadata deny alone, and nothing allowed
		// past it, on the program kind's own condition (the address block's).
		e["IPAddressDeny"] = Expectation{Set: DeniedAddresses}
		e["IPAddressAllow"] = Expectation{Value: ""}
	}
	if c.socketBindEnforced() && c.SystemdVersion >= 249 {
		e["SocketBindDeny"] = Expectation{Value: "any", Contains: true}
	}
	// The SMTP block's helper lines (part D), where the template writes them:
	// systemctl show prints them with "%i" expanded. A file of the owner's
	// that takes them out is "protection reduced by your settings in {file}"
	// (D.6); a difference no file of the owner's explains is DBM_UNITS_DIFFER.
	if len(DBManagerEgressLines(c, network)) > 0 {
		e["ExecStartPre"] = Expectation{Value: "argv[]=" + HelperCommand(EgressAddArgs(unit)), Contains: true}
		e["ExecStopPost"] = Expectation{Value: "argv[]=" + HelperCommand(EgressRemoveArgs(unit)), Contains: true}
	}
	return e
}

// DBManagerSocketExpected is what a socket instance must show: its path,
// owner, group and mode. A difference keeps the panel from connecting or lets
// another account connect, so each one is breaking (§D.6).
func DBManagerSocketExpected(which string, subscription int64) map[string]Expectation {
	return map[string]Expectation{
		"Listen":      {Value: DBManagerSocketPath(which, subscription) + " (Stream)"},
		"SocketUser":  {Value: DBManagerPanelAccount},
		"SocketGroup": {Value: DBManagerPanelAccount},
		"SocketMode":  {Value: "0600"},
	}
}

// Mismatch is one property whose effective value differs from the render.
type Mismatch struct {
	Property string `json:"property"`
	Got      string `json:"got"`
	Want     string `json:"want"`
}

// CompareShow compares `systemctl show` properties with expectations and
// lists every difference, sorted by property; a property systemd did not
// show is a difference too.
func CompareShow(props map[string]string, expected map[string]Expectation) []Mismatch {
	names := make([]string, 0, len(expected))
	for name := range expected {
		names = append(names, name)
	}
	sort.Strings(names)
	var out []Mismatch
	for _, name := range names {
		want := expected[name]
		got, ok := props[name]
		if !ok {
			out = append(out, Mismatch{Property: name, Got: "(not shown)", Want: want.describe()})
			continue
		}
		if !want.matches(got) {
			out = append(out, Mismatch{Property: name, Got: got, Want: want.describe()})
		}
	}
	return out
}

// DBManagerFinding is one thing the reading found (§D.6's four cases).
type DBManagerFinding struct {
	Code    string `json:"code"`
	Unit    string `json:"unit,omitempty"`
	File    string `json:"file,omitempty"`
	Setting string `json:"setting,omitempty"`
	Got     string `json:"got,omitempty"`
	Want    string `json:"want,omitempty"`
	// Blocking: the finding closes Open (a breaking setting, or a breaking
	// property that differs with no file of the owner's to explain it).
	Blocking bool `json:"blocking,omitempty"`
}

// Breaking says whether the finding closes Open.
func (f DBManagerFinding) Breaking() bool { return f.Blocking }

// DBManagerUnitRead is what the Agent read of one unit instance.
type DBManagerUnitRead struct {
	Unit string
	// Show is the parsed `systemctl show` of the instance.
	Show     map[string]string
	Expected map[string]Expectation
	// AllBreaking: every difference breaks (a socket); otherwise only the
	// properties in DBManagerBreaking do.
	AllBreaking bool
	// Template is the template file CelikPanel writes for this unit, and
	// TemplateChanged says it matches no sealed entry (the owner's text).
	Template        string
	TemplateChanged bool
	// DropIns are the owner's drop-in files of the unit (DropInPaths) with
	// their text, read by the Agent.
	DropIns map[string]string
	// FragmentText is the text of an owner's own unit file (FragmentPath
	// that is not CelikPanel's template), read by the Agent.
	FragmentText string
	// TemplateText is CelikPanel's render of the template for this host
	// (fix round 2): a line of an owner's file that is also a line of it
	// changes nothing, and a changed template or an owner's own unit file is
	// judged by the lines it adds or leaves out.
	TemplateText string
}

// showDirective names the unit-file key that fills a shown property.
func showDirective(property string) string {
	if property == "Listen" {
		return "ListenStream"
	}
	return property
}

// fileSetting says whether a unit file's text sets the key.
func fileSetting(text, key string) bool {
	_, ok := fileValue(text, key)
	return ok
}

// unitLine is one key=value line of a unit file.
type unitLine struct{ key, value string }

// unitLines are a unit file's key=value lines; comments and section headers
// are left out.
func unitLines(text string) []unitLine {
	var out []unitLine
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || line[0] == '#' || line[0] == ';' || line[0] == '[' {
			continue
		}
		if k, v, ok := strings.Cut(line, "="); ok {
			out = append(out, unitLine{key: strings.TrimSpace(k), value: strings.TrimSpace(v)})
		}
	}
	return out
}

// fileValue is the last value a unit file's text gives the key.
func fileValue(text, key string) (string, bool) {
	value, found := "", false
	for _, l := range unitLines(text) {
		if l.key == key {
			value, found = l.value, true
		}
	}
	return value, found
}

// ownerSetKeys are the keys an owner's file changes compared with
// CelikPanel's render (fix round 2): a line that is not a line of the render
// counts when dbManagerKeyCounts says its value does; for a whole unit file
// (an owner's own unit file, or the template he changed) a line of the
// render that the file leaves out counts too. A line that is the same as a
// line of the render changes nothing.
func ownerSetKeys(text, render string, whole bool) map[string]bool {
	ours := map[unitLine]bool{}
	for _, l := range unitLines(render) {
		ours[l] = true
	}
	theirs := map[unitLine]bool{}
	out := map[string]bool{}
	for _, l := range unitLines(text) {
		theirs[l] = true
		if !ours[l] && dbManagerKeyCounts(l.key, l.value) {
			out[l.key] = true
		}
	}
	if whole {
		for l := range ours {
			if !theirs[l] {
				out[l.key] = true
			}
		}
	}
	return out
}

// ownerFileKey is the first key an owner's file changes that is not on
// DBManagerHarmlessKeys ("" for none), and whether it breaks the tool: the
// breaking keys are judged first, then every other key in name order
// (alpha.169 fix round, S3 (b): the harmless keys are the named list, not
// the rest). A key a compared difference already names for this file
// (already) is passed over, so another key of the file is still named.
func ownerFileKey(text, render string, whole, socket bool, already func(string) bool) (string, bool) {
	set := ownerSetKeys(text, render, whole)
	var breaking []string
	if socket {
		breaking = DBManagerBreakingSocketKeys
	}
	for _, key := range breaking {
		if set[key] && !already(key) {
			return key, true
		}
	}
	keys := make([]string, 0, len(set))
	for key := range set {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		if !dbManagerHarmless(key) && !already(key) {
			return key, false
		}
	}
	return "", false
}

// AssessDBManagerTemplateFile judges one file of the server owner's on one of
// the tool's template units without an instance (S3 fix round 1, decision 7:
// the tool-wide reading Components shows): a drop-in of the template (whole
// false), or CelikPanel's template the owner changed (whole true), against
// CelikPanel's render of that template. A key the file changes that is not on
// DBManagerHarmlessKeys is "protection reduced by your settings" (or a
// breaking setting, which closes Open); any other drop-in is an owner
// setting; a changed template that changes no such key gives no finding here (its
// DBM_TEMPLATE_CHANGED says it). The same rule as AssessDBManagerUnit's for
// an owner's file; nothing is read from the host here.
func AssessDBManagerTemplateFile(path, text, render string, whole, socket bool) (DBManagerFinding, bool) {
	if key, breaks := ownerFileKey(text, render, whole, socket, func(string) bool { return false }); key != "" {
		code := DBMReducedByOwner
		if breaks {
			code = DBMBreakingSetting
		}
		return DBManagerFinding{Code: code, File: path, Setting: key, Blocking: breaks}, true
	}
	if whole {
		return DBManagerFinding{}, false
	}
	return DBManagerFinding{Code: DBMOwnerSetting, File: path}, true
}

// dbManagerInstanceOf is the instance name of a unit ("7" of
// celikpanel-dbmanager@7.service), "" for none.
func dbManagerInstanceOf(unit string) string {
	_, rest, ok := strings.Cut(unit, "@")
	if !ok {
		return ""
	}
	instance, _, _ := strings.Cut(rest, ".")
	return instance
}

// looser says whether a non-breaking difference weakens the protection: a
// lower memory, task or file limit is the owner's tightening, any other
// difference is read as a weakening (the reading never calls a change
// harmless that it cannot judge).
func looser(property, got, want string) bool {
	switch property {
	case "MemoryMax", "MemorySwapMax", "TasksMax", "LimitNOFILE":
		g, gErr := strconv.ParseUint(got, 10, 64)
		w, wErr := strconv.ParseUint(want, 10, 64)
		if gErr == nil && wErr == nil {
			return g > w
		}
	}
	return true
}

// AssessDBManagerUnit applies §D.6's one rule to one unit: a breaking value
// names its file and closes Open; a looser value is "protection reduced by
// your settings in {file}"; an owner's file that changes a key not on
// DBManagerHarmlessKeys is "protection reduced" too, and one of the breaking
// socket keys closes Open (fix round 2); every other owner drop-in is
// shown; a sealed template that matches no seal is "changed" and is never
// re-sealed. A difference no file of the owner's explains is
// DBM_UNITS_DIFFER, CelikPanel's own state, never the owner's (fix round 1).
func AssessDBManagerUnit(in DBManagerUnitRead) []DBManagerFinding {
	var out []DBManagerFinding
	fragment := in.Show["FragmentPath"]
	owner := map[string]bool{}
	files := make([]string, 0, len(in.DropIns))
	for path := range in.DropIns {
		files = append(files, path)
	}
	sort.Strings(files)
	if in.TemplateChanged {
		out = append(out, DBManagerFinding{Code: DBMTemplateChanged, Unit: in.Unit, File: in.Template})
	}
	breaking, unexplained := map[string]bool{}, map[string]bool{}
	for _, name := range DBManagerBreaking {
		breaking[name] = true
	}
	for _, name := range DBManagerBlockingUnexplained {
		unexplained[name] = !in.AllBreaking
	}
	// named: a file and key a compared difference already names, so the key
	// list below does not name the same change twice (part D: ExecStartPre and
	// ExecStopPost are compared and on the list).
	named := map[string]bool{}
	for _, m := range CompareShow(in.Show, in.Expected) {
		key := showDirective(m.Property)
		file := ""
		for _, path := range files {
			if fileSetting(in.DropIns[path], key) {
				file = path
			}
		}
		switch {
		case file != "":
			owner[file] = true
		case fragment != "" && fragment != in.Template:
			file = fragment
			owner[file] = true
		case in.TemplateChanged:
			file = in.Template
		}
		want := in.Expected[m.Property]
		f := DBManagerFinding{Unit: in.Unit, File: file, Setting: key, Got: m.Got, Want: m.Want}
		blocks := in.AllBreaking || breaking[m.Property]
		switch {
		case file == "":
			f.Code, f.Blocking = DBMUnitsDiffer, blocks || unexplained[m.Property]
		case blocks:
			f.Code, f.Blocking = DBMBreakingSetting, true
		case looser(m.Property, m.Got, want.Value):
			f.Code = DBMReducedByOwner
		default:
			f.Code = DBMOwnerSetting
		}
		if file != "" {
			named[file+"\x00"+key] = true
		}
		out = append(out, f)
	}
	ownerFiles := append([]string{}, files...)
	texts := map[string]string{}
	for path, text := range in.DropIns {
		texts[path] = text
	}
	// The owner's own unit file, or CelikPanel's template the owner changed,
	// is read for the unread keys as a drop-in is.
	changedTemplate := in.TemplateChanged && fragment != "" && fragment == in.Template
	if fragment != "" && fragment != in.Template || changedTemplate {
		ownerFiles = append([]string{fragment}, ownerFiles...)
		texts[fragment] = in.FragmentText
	}
	for _, path := range ownerFiles {
		// A drop-in adds to CelikPanel's render; the owner's own unit file and
		// a changed template replace it, so what they leave out counts too.
		whole := path == fragment
		render := in.TemplateText
		if whole && fragment != in.Template {
			render = strings.ReplaceAll(render, "%i", dbManagerInstanceOf(in.Unit))
		}
		already := func(key string) bool { return named[path+"\x00"+key] }
		if key, breaks := ownerFileKey(texts[path], render, whole, in.AllBreaking, already); key != "" {
			code := DBMReducedByOwner
			if breaks {
				code = DBMBreakingSetting
			}
			out = append(out, DBManagerFinding{Code: code, Unit: in.Unit, File: path, Setting: key, Blocking: breaks})
			continue
		}
		if !owner[path] && !(changedTemplate && path == fragment) {
			out = append(out, DBManagerFinding{Code: DBMOwnerSetting, Unit: in.Unit, File: path})
		}
	}
	return out
}

// DBManagerSocketHidden says why an instance cannot reach a MariaDB socket at
// path ("" when it can): a path its sandbox hides (the family's paths, the
// backups, the hosting tree and the system bus), its private /tmp, or the
// homes ProtectHome= hides (§C.2: DBM_ENGINE_SOCKET).
func DBManagerSocketHidden(path string) string {
	if !strings.HasPrefix(path, "/") {
		return "not an absolute path"
	}
	under := func(base string) bool {
		base = strings.TrimSuffix(strings.TrimPrefix(base, "-"), "/")
		return path == base || strings.HasPrefix(path, base+"/")
	}
	for _, base := range dbManagerHiddenPaths() {
		if under(base) {
			return "hidden from the tool's sandbox (" + strings.TrimPrefix(base, "-") + ")"
		}
	}
	for _, base := range []string{"/tmp", "/var/tmp", "/home", "/root", "/run/user"} {
		if under(base) {
			return "private to each program under the tool's sandbox (" + base + ")"
		}
	}
	return ""
}

// DBManagerSocketPath is the socket file of an instance.
func DBManagerSocketPath(which string, subscription int64) string {
	return DBManagerSocketDir + "/" + strconv.FormatInt(subscription, 10) + "-" + which + ".sock"
}

// DBManagerUser is the dynamic account of an instance.
func DBManagerUser(subscription int64) string {
	return DBManagerUserPrefix + strconv.FormatInt(subscription, 10)
}

// DBManagerMaxSubscription is the largest subscription id the Agent names an
// instance by: sixteen digits keep celikpanel-dbm-<id> within the 31
// characters systemd accepts for an account name. The Panel's ids are
// SQLite row ids counted from 1, far below it.
const DBManagerMaxSubscription = 9999999999999999

// ValidDBManagerSubscription is the Agent's check of an instance name (the
// owner's decision of 9 December 2026, design §D.1): the FORM only, a
// positive integer in the range above, so the instance name holds nothing
// else. Whether the subscription exists and is not suspended is the Panel's
// target function (§C.1) and its stop at a suspension (§D.7); today's Agent
// keeps no list of subscriptions and invents none.
func ValidDBManagerSubscription(subscription int64) bool {
	return subscription >= 1 && subscription <= DBManagerMaxSubscription
}

// DBManagerUnitFiles are the four files CelikPanel writes, by name.
func DBManagerUnitFiles() []string {
	return []string{DBManagerServiceTemplate, DBManagerSocketTemplate("http", ""), DBManagerSocketTemplate("control", ""), DBManagerSlice}
}

// DBManagerRecordFormat is the seal and probe record's format.
const DBManagerRecordFormat = 1

// DBManagerRecord is the Agent's seal and probe record (§D.6, §D.3), kept
// beside the sandbox ledger. Later releases only add fields. An Agent keeps
// the fields it does not know when it writes the record again, at the top
// level and in every seal, the probe and the pending work (fix round 1, B7),
// so a return to an older release never thins a newer release's record, and
// the format number a newer release wrote stays true of the body.
type DBManagerRecord struct {
	Format  int                  `json:"format"`
	Seals   []DBManagerSeal      `json:"seals"`
	Probe   DBManagerProbeRecord `json:"probe"`
	Pending DBManagerPending     `json:"pending"`
	extra   map[string]json.RawMessage
}

// DBManagerSeal is one text CelikPanel wrote: the SHA-256 of the whole file
// and the release that wrote it. A path keeps the seal of the text on disk
// (and, while a write is under way, of the text being written), so a return
// between two releases that carry the tool takes the other release's text
// back as CelikPanel's own.
type DBManagerSeal struct {
	Path      string `json:"path"`
	SHA256    string `json:"sha256"`
	Release   string `json:"release"`
	WrittenAt string `json:"written_at"`
	extra     map[string]json.RawMessage
}

// DBManagerProbeRecord is the address-rule probe's last result and its last
// proven verdict; an unknown result never replaces a proven one.
type DBManagerProbeRecord struct {
	Last     string `json:"last,omitempty"`
	LastAt   string `json:"last_at,omitempty"`
	Evidence string `json:"evidence,omitempty"`
	Proven   string `json:"proven,omitempty"`
	ProvenAt string `json:"proven_at,omitempty"`
	extra    map[string]json.RawMessage
}

// DBManagerPending is work a write left to do after its files (fix round 1,
// B3): it is recorded with the seals BEFORE any file is written and cleared
// only when systemd has reloaded and the stops a changed template needs are
// confirmed, so a failed daemon-reload, a failed stop or a crash between
// them is done by the next Install, Render, Remove or Prepare.
type DBManagerPending struct {
	// Reload: systemctl daemon-reload is owed.
	Reload bool `json:"reload,omitempty"`
	// StopSockets: a socket template changed, so every subscription's
	// sockets and instances are stopped; StopInstances: the service template
	// changed, so every instance is stopped.
	StopSockets   bool   `json:"stop_sockets,omitempty"`
	StopInstances bool   `json:"stop_instances,omitempty"`
	Since         string `json:"since,omitempty"`
	extra         map[string]json.RawMessage
}

// Any says whether work is owed.
func (p DBManagerPending) Any() bool { return p.Reload || p.StopSockets || p.StopInstances }

// jsonNames are the JSON names of a struct's exported fields.
func jsonNames(t reflect.Type) map[string]bool {
	out := map[string]bool{}
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if !f.IsExported() {
			continue
		}
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		if name == "" {
			name = f.Name
		}
		out[name] = true
	}
	return out
}

// unmarshalKeeping decodes raw into v (a pointer to a plain struct) and
// answers the fields v does not know.
func unmarshalKeeping(raw []byte, v any) (map[string]json.RawMessage, error) {
	if err := json.Unmarshal(raw, v); err != nil {
		return nil, err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(raw, &all); err != nil {
		return nil, err
	}
	for name := range jsonNames(reflect.TypeOf(v).Elem()) {
		delete(all, name)
	}
	if len(all) == 0 {
		return nil, nil
	}
	return all, nil
}

// marshalKeeping encodes v (a plain struct) with the unknown fields kept.
func marshalKeeping(v any, extra map[string]json.RawMessage) ([]byte, error) {
	raw, err := json.Marshal(v)
	if err != nil || len(extra) == 0 {
		return raw, err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(raw, &all); err != nil {
		return nil, err
	}
	for name, value := range extra {
		if _, known := all[name]; !known {
			all[name] = value
		}
	}
	return json.Marshal(all)
}

// UnmarshalJSON keeps the fields this release does not know.
func (r *DBManagerRecord) UnmarshalJSON(raw []byte) error {
	type plain DBManagerRecord
	var p plain
	extra, err := unmarshalKeeping(raw, &p)
	if err != nil {
		return err
	}
	*r = DBManagerRecord(p)
	r.extra = extra
	return nil
}

// MarshalJSON writes the fields this release does not know back.
func (r DBManagerRecord) MarshalJSON() ([]byte, error) {
	type plain DBManagerRecord
	return marshalKeeping(plain(r), r.extra)
}

// UnmarshalJSON keeps the fields this release does not know.
func (s *DBManagerSeal) UnmarshalJSON(raw []byte) error {
	type plain DBManagerSeal
	var p plain
	extra, err := unmarshalKeeping(raw, &p)
	if err != nil {
		return err
	}
	*s = DBManagerSeal(p)
	s.extra = extra
	return nil
}

// MarshalJSON writes the fields this release does not know back.
func (s DBManagerSeal) MarshalJSON() ([]byte, error) {
	type plain DBManagerSeal
	return marshalKeeping(plain(s), s.extra)
}

// UnmarshalJSON keeps the fields this release does not know.
func (p *DBManagerProbeRecord) UnmarshalJSON(raw []byte) error {
	type plain DBManagerProbeRecord
	var v plain
	extra, err := unmarshalKeeping(raw, &v)
	if err != nil {
		return err
	}
	*p = DBManagerProbeRecord(v)
	p.extra = extra
	return nil
}

// MarshalJSON writes the fields this release does not know back.
func (p DBManagerProbeRecord) MarshalJSON() ([]byte, error) {
	type plain DBManagerProbeRecord
	return marshalKeeping(plain(p), p.extra)
}

// UnmarshalJSON keeps the fields this release does not know.
func (p *DBManagerPending) UnmarshalJSON(raw []byte) error {
	type plain DBManagerPending
	var v plain
	extra, err := unmarshalKeeping(raw, &v)
	if err != nil {
		return err
	}
	*p = DBManagerPending(v)
	p.extra = extra
	return nil
}

// MarshalJSON writes the fields this release does not know back.
func (p DBManagerPending) MarshalJSON() ([]byte, error) {
	type plain DBManagerPending
	return marshalKeeping(plain(p), p.extra)
}

// Owe adds work owed (the reload, the stops); it reports whether the record
// changed.
func (r *DBManagerRecord) Owe(p DBManagerPending, at string) bool {
	before := r.Pending
	r.Pending.Reload = r.Pending.Reload || p.Reload
	r.Pending.StopSockets = r.Pending.StopSockets || p.StopSockets
	r.Pending.StopInstances = r.Pending.StopInstances || p.StopInstances
	if r.Pending.Since == "" && r.Pending.Any() {
		r.Pending.Since = at
	}
	return before.Reload != r.Pending.Reload || before.StopSockets != r.Pending.StopSockets ||
		before.StopInstances != r.Pending.StopInstances || before.Since != r.Pending.Since
}

// Settle clears the work owed once it is done (fields of a newer release
// stay); it reports whether the record changed.
func (r *DBManagerRecord) Settle() bool {
	if !r.Pending.Any() && r.Pending.Since == "" {
		return false
	}
	r.Pending.Reload, r.Pending.StopSockets, r.Pending.StopInstances, r.Pending.Since = false, false, false, ""
	return true
}

// HasAnySeal says whether CelikPanel ever sealed a text at any path.
func (r DBManagerRecord) HasAnySeal() bool { return len(r.Seals) > 0 }

// KeepSeal keeps, for path, only the seal of the text sha (the file now on
// disk, CelikPanel's own); it reports whether the record changed. Without a
// seal of sha nothing is dropped.
func (r *DBManagerRecord) KeepSeal(path, sha string) bool {
	if !r.Sealed(path, sha) {
		return false
	}
	kept, changed := r.Seals[:0], false
	for _, s := range r.Seals {
		if s.Path == path && s.SHA256 != sha {
			changed = true
			continue
		}
		kept = append(kept, s)
	}
	r.Seals = kept
	return changed
}

// Sealed says whether a whole file's SHA-256 is one CelikPanel wrote there.
func (r DBManagerRecord) Sealed(path, sha string) bool {
	for _, s := range r.Seals {
		if s.Path == path && s.SHA256 == sha {
			return true
		}
	}
	return false
}

// HasSeals says whether any text was ever sealed at path.
func (r DBManagerRecord) HasSeals(path string) bool {
	for _, s := range r.Seals {
		if s.Path == path {
			return true
		}
	}
	return false
}

// AddSeal records a text; it reports whether the record changed.
func (r *DBManagerRecord) AddSeal(path, sha, release, at string) bool {
	if r.Sealed(path, sha) {
		return false
	}
	r.Seals = append(r.Seals, DBManagerSeal{Path: path, SHA256: sha, Release: release, WrittenAt: at})
	return true
}

// DropSeals forgets a removed file's texts.
func (r *DBManagerRecord) DropSeals(path string) {
	kept := r.Seals[:0]
	for _, s := range r.Seals {
		if s.Path != path {
			kept = append(kept, s)
		}
	}
	r.Seals = kept
}

// SetProbe records a probe result: an unknown result keeps the last proven
// verdict in force (§D.3).
func (r *DBManagerRecord) SetProbe(verdict, evidence, at string) {
	r.Probe.Last, r.Probe.LastAt, r.Probe.Evidence = verdict, at, evidence
	if verdict == DBMProbeEnforced || verdict == DBMProbeNotEnforced {
		r.Probe.Proven, r.Probe.ProvenAt = verdict, at
	}
}

// AddressRules says whether the address rules are rendered: only when the
// last proven verdict is "enforced".
func (r DBManagerRecord) AddressRules() bool { return r.Probe.Proven == DBMProbeEnforced }

// DBManagerProbeReach is what one probe run reached, read from the Agent's
// own listeners (never from the unit's result).
type DBManagerProbeReach struct {
	Loopback bool `json:"loopback"`
	Own      bool `json:"own"`
}

// DBManagerProbeVerdict decides §D.3's verdict: the control run (no rules)
// must reach both listeners, or the result is unknown; then the rule run
// reaching only loopback is "enforced", reaching both is "not enforced", and
// anything else is unknown.
func DBManagerProbeVerdict(control, rule DBManagerProbeReach) string {
	if !control.Loopback || !control.Own {
		return DBMProbeUnknown
	}
	switch {
	case rule.Loopback && !rule.Own:
		return DBMProbeEnforced
	case rule.Loopback && rule.Own:
		return DBMProbeNotEnforced
	}
	return DBMProbeUnknown
}

// DBManagerProbeProperties are the transient unit's properties for one run;
// the rule run adds the two address rules.
func DBManagerProbeProperties(rule bool) []string {
	props := []string{"DynamicUser=yes", "RestrictAddressFamilies=AF_INET AF_INET6", "NoNewPrivileges=yes",
		"PrivateTmp=yes", "RuntimeMaxSec=10"}
	if rule {
		props = append(props, "IPAddressDeny=any", "IPAddressAllow=localhost")
	}
	return props
}

// DBManagerProbeSecretFile is where the probe's run keeps the run's secret:
// in its own private /tmp (PrivateTmp=yes), readable by the run alone.
const DBManagerProbeSecretFile = "/tmp/celikpanel-probe-secret"

// DBManagerProbeScript is the fixed text the probe's bash runs: it reads the
// run's secret from its standard input (never from its properties, command
// line or environment; fix round 1, A1), then makes one connect to each
// listener, each bounded at two seconds, and writes the secret into it. Only
// the Agent's own addresses and ports are put in it, and it holds no "$",
// which systemd would expand in a command line.
func DBManagerProbeScript(bash, timeout, loopback string, loopbackPort int, own string, ownPort int) string {
	connect := func(host string, port int) string {
		return fmt.Sprintf("%s 2 %s -c 'exec 3<>/dev/tcp/%s/%d; cat %s >&3'", timeout, bash, host, port, DBManagerProbeSecretFile)
	}
	return "umask 077; head -n 1 > " + DBManagerProbeSecretFile + "; " + connect(loopback, loopbackPort) + "; " + connect(own, ownPort) + "; exit 0"
}
