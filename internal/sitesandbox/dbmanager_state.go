package sitesandbox

import (
	"fmt"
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

// The codes of §C.7 these readings give, and two of their own for what
// D.6 shows without closing Open.
const (
	DBMTemplateChanged  = "DBM_TEMPLATE_CHANGED"
	DBMBreakingSetting  = "DBM_BREAKING_SETTING"
	DBMReducedByOwner   = "DBM_PROTECTION_REDUCED_BY_OWNER"
	DBMOwnerSetting     = "DBM_OWNER_SETTING"
	DBMProbeEnforced    = "enforced"
	DBMProbeNotEnforced = "not_enforced"
	DBMProbeUnknown     = "unknown"
)

// DBManagerShowProperties are the properties the Agent reads of an instance
// (systemctl show -p ...) to compare its effective settings with the render.
func DBManagerShowProperties() []string {
	out := []string{"FragmentPath", "DropInPaths", "ExecStart", "DynamicUser", "PrivateUsers", "Slice",
		"PrivateNetwork", "RestrictAddressFamilies", "IPAddressAllow", "NoExecPaths", "ExecPaths",
		"SystemCallErrorNumber", "ActiveState", "SubState", "Result"}
	for _, name := range ShowProperties() {
		switch name {
		case "Group", "BindPaths", "BindReadOnlyPaths", "Requires", "After", "ExecStartPre", "ExecStartPost",
			"ExecStopPost", "StartLimitIntervalUSec", "StartLimitBurst", "EnvironmentFiles", "ReadWritePaths":
			continue
		}
		out = append(out, name)
	}
	return out
}

// DBManagerSocketShowProperties are the properties read of a socket instance.
func DBManagerSocketShowProperties() []string {
	return []string{"FragmentPath", "DropInPaths", "Listen", "SocketUser", "SocketGroup", "SocketMode",
		"ActiveState", "SubState", "Result"}
}

// DBManagerBreaking are the service properties whose difference breaks the
// tool or its isolation (§D.6): Open is closed until the owner changes it.
var DBManagerBreaking = []string{"ExecStart", "User", "DynamicUser", "PrivateUsers", "Slice", "ControlGroup"}

// DBManagerExpected is what an instance's `systemctl show` must say for the
// render of this host (§D.6). The family's Expected supplies the properties
// the two kinds share; the kind's own are set here. How systemctl prints the
// address rules, ExecPaths= and NoExecPaths= is inferred from systemd's
// manual; the real-system step confirms it on 255 and 257.
func DBManagerExpected(c Caps, largeAnswers, memoryMiB int, network DBManagerNetwork, subscription int64) map[string]Expectation {
	p := DBManagerProfile(memoryMiB, network)
	unit := DBManagerInstanceUnit(subscription)
	e := Expected(p, c, unit)
	for _, name := range []string{"Group", "BindPaths", "BindReadOnlyPaths", "Requires", "After", "ExecStartPre",
		"ExecStartPost", "ExecStopPost", "IPAddressDeny", "SocketBindDeny", "ReadWritePaths"} {
		delete(e, name)
	}
	e["User"] = Expectation{Value: DBManagerUser(subscription)}
	e["ControlGroup"] = Expectation{Value: "/" + DBManagerSlice + "/" + unit}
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
		e["IPAddressDeny"] = Expectation{Value: "169.254.0.0/16", Contains: true}
		e["IPAddressAllow"] = Expectation{Value: "127.0.0.0/8", Contains: true}
	}
	if c.bpfEnforced() && c.SystemdVersion >= 249 {
		e["SocketBindDeny"] = Expectation{Value: "any", Contains: true}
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
}

// Breaking says whether the finding closes Open.
func (f DBManagerFinding) Breaking() bool { return f.Code == DBMBreakingSetting }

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
}

// showDirective names the unit-file key that fills a shown property.
func showDirective(property string) string {
	switch property {
	case "Listen":
		return "ListenStream"
	case "ControlGroup":
		return "Slice"
	}
	return property
}

// fileSetting says whether a unit file's text sets the key.
func fileSetting(text, key string) bool {
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if k, _, ok := strings.Cut(line, "="); ok && strings.TrimSpace(k) == key {
			return true
		}
	}
	return false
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
// your settings in {file}"; every other owner drop-in is shown; a sealed
// template that matches no seal is "changed" and is never re-sealed.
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
	breaking := map[string]bool{}
	for _, name := range DBManagerBreaking {
		breaking[name] = true
	}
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
		switch {
		case in.AllBreaking || breaking[m.Property]:
			f.Code = DBMBreakingSetting
		case looser(m.Property, m.Got, want.Value):
			f.Code = DBMReducedByOwner
		default:
			f.Code = DBMOwnerSetting
		}
		out = append(out, f)
	}
	if fragment != "" && fragment != in.Template && !owner[fragment] {
		out = append(out, DBManagerFinding{Code: DBMOwnerSetting, Unit: in.Unit, File: fragment})
	}
	for _, path := range files {
		if !owner[path] {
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
// beside the sandbox ledger. Later releases only add fields, and an Agent
// ignores the fields it does not know, so an older Agent reads a newer one's
// record.
type DBManagerRecord struct {
	Format int                  `json:"format"`
	Seals  []DBManagerSeal      `json:"seals"`
	Probe  DBManagerProbeRecord `json:"probe"`
}

// DBManagerSeal is one text CelikPanel wrote: the SHA-256 of the whole file
// and the release that wrote it. A path keeps one entry per release text, so
// a return between two releases that carry the tool takes the other
// release's text back as CelikPanel's own.
type DBManagerSeal struct {
	Path      string `json:"path"`
	SHA256    string `json:"sha256"`
	Release   string `json:"release"`
	WrittenAt string `json:"written_at"`
}

// DBManagerProbeRecord is the address-rule probe's last result and its last
// proven verdict; an unknown result never replaces a proven one.
type DBManagerProbeRecord struct {
	Last     string `json:"last,omitempty"`
	LastAt   string `json:"last_at,omitempty"`
	Evidence string `json:"evidence,omitempty"`
	Proven   string `json:"proven,omitempty"`
	ProvenAt string `json:"proven_at,omitempty"`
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

// DBManagerProbeScript is the fixed text the probe's bash runs: one connect
// to each listener, each bounded at two seconds. Only the Agent's own
// addresses and ports are put in it.
func DBManagerProbeScript(bash, timeout, loopback string, loopbackPort int, own string, ownPort int) string {
	connect := func(host string, port int) string {
		return fmt.Sprintf("%s 2 %s -c 'exec 3<>/dev/tcp/%s/%d'", timeout, bash, host, port)
	}
	return connect(loopback, loopbackPort) + "; " + connect(own, ownPort) + "; exit 0"
}
