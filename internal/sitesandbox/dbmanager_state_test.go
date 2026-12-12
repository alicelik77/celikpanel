package sitesandbox

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func TestDBManagerProbeVerdicts(t *testing.T) {
	both := DBManagerProbeReach{Loopback: true, Own: true}
	cases := []struct {
		name          string
		control, rule DBManagerProbeReach
		want          string
	}{
		{"rule run reaches only loopback", both, DBManagerProbeReach{Loopback: true}, DBMProbeEnforced},
		{"rule run reaches both", both, both, DBMProbeNotEnforced},
		{"control run misses the own address", DBManagerProbeReach{Loopback: true}, DBManagerProbeReach{Loopback: true}, DBMProbeUnknown},
		{"control run misses loopback", DBManagerProbeReach{Own: true}, DBManagerProbeReach{}, DBMProbeUnknown},
		{"rule run reaches nothing", both, DBManagerProbeReach{}, DBMProbeUnknown},
		{"rule run reaches only the own address", both, DBManagerProbeReach{Own: true}, DBMProbeUnknown},
	}
	for _, c := range cases {
		if got := DBManagerProbeVerdict(c.control, c.rule); got != c.want {
			t.Errorf("%s: %s, want %s", c.name, got, c.want)
		}
	}
}

// TestDBManagerProbeUnknownKeepsTheLastVerdict: a control run that fails
// gives unknown, and unknown never replaces a proven verdict (§D.3).
func TestDBManagerProbeUnknownKeepsTheLastVerdict(t *testing.T) {
	var r DBManagerRecord
	if r.AddressRules() {
		t.Fatal("never proven must not render the rules")
	}
	r.SetProbe(DBMProbeEnforced, "e1", "t1")
	r.SetProbe(DBManagerProbeVerdict(DBManagerProbeReach{Loopback: true}, DBManagerProbeReach{Loopback: true}), "e2", "t2")
	if !r.AddressRules() || r.Probe.Last != DBMProbeUnknown || r.Probe.ProvenAt != "t1" {
		t.Fatalf("unknown replaced the proven verdict: %+v", r.Probe)
	}
	r.SetProbe(DBMProbeNotEnforced, "e3", "t3")
	if r.AddressRules() {
		t.Fatal("a proven 'not enforced' must remove the rules")
	}
}

func TestDBManagerProbeTextIsFixed(t *testing.T) {
	got := DBManagerProbeScript("/usr/bin/bash", "/usr/bin/timeout", "127.0.0.1", 40001, "10.0.0.5", 40002)
	// The run's secret comes on standard input (systemd-run --pipe) and goes
	// into the unit's private /tmp; the text holds no "$", which systemd
	// would expand in a transient unit's command line (fix round 1, A1).
	want := "umask 077; head -n 1 > /tmp/celikpanel-probe-secret; " +
		"/usr/bin/timeout 2 /usr/bin/bash -c 'exec 3<>/dev/tcp/127.0.0.1/40001; cat /tmp/celikpanel-probe-secret >&3'; " +
		"/usr/bin/timeout 2 /usr/bin/bash -c 'exec 3<>/dev/tcp/10.0.0.5/40002; cat /tmp/celikpanel-probe-secret >&3'; exit 0"
	if got != want || strings.Contains(got, "$") {
		t.Fatalf("%q", got)
	}
	control, rule := strings.Join(DBManagerProbeProperties(false), "\n"), strings.Join(DBManagerProbeProperties(true), "\n")
	if strings.Contains(control, "IPAddress") || !strings.Contains(rule, "IPAddressDeny=any\nIPAddressAllow=localhost") {
		t.Fatalf("control %q rule %q", control, rule)
	}
	for _, p := range []string{"DynamicUser=yes", "RestrictAddressFamilies=AF_INET AF_INET6", "NoNewPrivileges=yes", "PrivateTmp=yes", "RuntimeMaxSec=10"} {
		if !strings.Contains(rule, p) || !strings.Contains(control, p) {
			t.Fatalf("missing %s", p)
		}
	}
}

// TestDBManagerRecordReadsANewerRecord: a record a later release wrote, with
// fields and a format this release does not know, is read; its seals count.
func TestDBManagerRecordReadsANewerRecord(t *testing.T) {
	raw := `{"format":2,"future":{"x":1},"seals":[{"path":"/etc/systemd/system/a","sha256":"aa","release":"N+1","written_at":"t","origin":"new"}],"probe":{"proven":"enforced","other":true}}`
	var r DBManagerRecord
	if err := json.Unmarshal([]byte(raw), &r); err != nil {
		t.Fatal(err)
	}
	if !r.Sealed("/etc/systemd/system/a", "aa") || !r.AddressRules() || r.Format != 2 {
		t.Fatalf("%+v", r)
	}
	if !r.AddSeal("/etc/systemd/system/a", "bb", "N", "t") || r.AddSeal("/etc/systemd/system/a", "bb", "N", "t") {
		t.Fatal("a path keeps one entry per text, and the same text once")
	}
	if !r.Sealed("/etc/systemd/system/a", "aa") || !r.Sealed("/etc/systemd/system/a", "bb") {
		t.Fatal("both releases' texts stay sealed")
	}
	r.DropSeals("/etc/systemd/system/a")
	if r.HasSeals("/etc/systemd/system/a") {
		t.Fatal("dropped")
	}
}

// TestDBManagerRecordRoundTripsANewerRecord: every field a newer release
// wrote, at the top, in a seal, in the probe and in the pending work, is
// written back by this release, also after its own changes; the format
// number stays (fix round 1, B7).
func TestDBManagerRecordRoundTripsANewerRecord(t *testing.T) {
	raw := `{"format":2,"future":{"x":1},"seals":[{"path":"/a","sha256":"aa","release":"N+1","written_at":"t","origin":"new"}],` +
		`"probe":{"proven":"enforced","other":true},"pending":{"reload":true,"restart_door":true}}`
	var r DBManagerRecord
	if err := json.Unmarshal([]byte(raw), &r); err != nil {
		t.Fatal(err)
	}
	r.SetProbe(DBMProbeUnknown, "e", "t2")
	r.Settle()
	r.AddSeal("/b", "bb", "N", "t2")
	out, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	var back map[string]any
	if err := json.Unmarshal(out, &back); err != nil {
		t.Fatal(err)
	}
	seal := back["seals"].([]any)[0].(map[string]any)
	probe := back["probe"].(map[string]any)
	pending := back["pending"].(map[string]any)
	if back["format"] != float64(2) || back["future"] == nil || seal["origin"] != "new" || probe["other"] != true ||
		pending["restart_door"] != true || pending["reload"] != nil || probe["last"] != DBMProbeUnknown {
		t.Fatalf("%s", out)
	}
}

// TestDBManagerPendingWorkIsOwedUntilSettled: Owe adds and keeps the first
// time; Settle clears; KeepSeal keeps one seal per path and leaves other
// paths' seals alone (fix round 1, B3 and B7; fix round 2, minor 4).
func TestDBManagerPendingWorkIsOwedUntilSettled(t *testing.T) {
	var r DBManagerRecord
	if r.Pending.Any() || r.Settle() {
		t.Fatal("nothing is owed at first")
	}
	if !r.Owe(DBManagerPending{Reload: true}, "t1") || !r.Owe(DBManagerPending{StopInstances: true}, "t2") || r.Owe(DBManagerPending{Reload: true}, "t3") {
		t.Fatal("Owe reports a change only when it adds work")
	}
	if !r.Pending.Reload || !r.Pending.StopInstances || r.Pending.StopSockets || r.Pending.Since != "t1" {
		t.Fatalf("%+v", r.Pending)
	}
	if !r.Settle() || r.Pending.Any() || r.Pending.Since != "" {
		t.Fatalf("%+v", r.Pending)
	}
	r.AddSeal("/a", "1", "N", "t")
	r.AddSeal("/a", "2", "N", "t")
	r.AddSeal("/gone", "3", "N", "t")
	if r.KeepSeal("/a", "9") || !r.KeepSeal("/a", "2") || r.Sealed("/a", "1") || !r.Sealed("/a", "2") {
		t.Fatalf("%+v", r.Seals)
	}
	if !r.Sealed("/gone", "3") {
		t.Fatalf("%+v", r.Seals)
	}
}

func TestValidDBManagerSubscriptionChecksTheFormOnly(t *testing.T) {
	for _, ok := range []int64{1, 7, 123456, DBManagerMaxSubscription} {
		if !ValidDBManagerSubscription(ok) {
			t.Errorf("%d refused", ok)
		}
		if n := len(DBManagerUser(ok)); n > 31 {
			t.Errorf("%d: account name of %d characters", ok, n)
		}
	}
	for _, bad := range []int64{0, -1, DBManagerMaxSubscription + 1, 1 << 62} {
		if ValidDBManagerSubscription(bad) {
			t.Errorf("%d accepted", bad)
		}
	}
}

// dbmShow is a `systemctl show` of an instance that matches the render.
func dbmShow(t *testing.T, c Caps, n DBManagerNetwork, sub int64) (map[string]string, map[string]Expectation) {
	t.Helper()
	e := DBManagerExpected(c, 2, dbmTestMemory, n, sub)
	show := map[string]string{"FragmentPath": "/etc/systemd/system/" + DBManagerServiceTemplate}
	for name, want := range e {
		switch {
		case len(want.Sets) > 0:
			show[name] = strings.Join(want.Sets[0], " ")
		case len(want.Set) > 0:
			show[name] = strings.Join(want.Set, " ")
		case len(want.Either) > 0:
			show[name] = want.Either[0]
		default:
			show[name] = want.Value
		}
	}
	return show, e
}

func dbmCodes(fs []DBManagerFinding) string {
	var out []string
	for _, f := range fs {
		out = append(out, f.Code+":"+f.Setting+"@"+f.File)
	}
	return strings.Join(out, " ")
}

// TestDBManagerOwnerCases holds §D.6's one rule in its four cases.
func TestDBManagerOwnerCases(t *testing.T) {
	template := "/etc/systemd/system/" + DBManagerServiceTemplate
	dropDir := "/etc/systemd/system/celikpanel-dbmanager@.service.d/"
	read := func(change func(map[string]string), dropIns map[string]string, changed bool) []DBManagerFinding {
		show, e := dbmShow(t, fullCaps(257), dbmPGRulesEnforce, 7)
		change(show)
		return AssessDBManagerUnit(DBManagerUnitRead{Unit: DBManagerInstanceUnit(7), Show: show, Expected: e,
			Template: template, TemplateChanged: changed, DropIns: dropIns})
	}
	if got := read(func(map[string]string) {}, nil, false); len(got) != 0 {
		t.Fatalf("the render itself: %s", dbmCodes(got))
	}
	// 1. A drop-in that does not break the tool is shown, never closes Open.
	got := read(func(map[string]string) {}, map[string]string{dropDir + "nice.conf": "[Service]\nNice=5\n"}, false)
	if dbmCodes(got) != DBMOwnerSetting+":@"+dropDir+"nice.conf" || got[0].Breaking() {
		t.Fatalf("harmless drop-in: %s", dbmCodes(got))
	}
	// 1b. A drop-in that loosens a sandbox line is named with its file.
	got = read(func(s map[string]string) { s["ProtectHome"] = "no" }, map[string]string{dropDir + "home.conf": "[Service]\nProtectHome=no\n"}, false)
	if dbmCodes(got) != DBMReducedByOwner+":ProtectHome@"+dropDir+"home.conf" || got[0].Breaking() {
		t.Fatalf("loosening drop-in: %s", dbmCodes(got))
	}
	// A lower memory limit is the owner's tightening, not a weakening.
	got = read(func(s map[string]string) { s["MemoryMax"] = "1048576" }, map[string]string{dropDir + "mem.conf": "[Service]\nMemoryMax=1M\n"}, false)
	if dbmCodes(got) != DBMOwnerSetting+":MemoryMax@"+dropDir+"mem.conf" {
		t.Fatalf("tightening drop-in: %s", dbmCodes(got))
	}
	// 2. A drop-in whose effective setting breaks the tool closes Open, naming file and setting.
	for _, c := range []struct{ prop, value, key string }{
		{"ExecStart", "{ path=/bin/sh ; argv[]=/bin/sh ; }", "ExecStart"},
		{"PrivateUsers", "yes", "PrivateUsers"},
		{"DynamicUser", "no", "DynamicUser"},
		{"User", "root", "User"},
		{"Slice", "system.slice", "Slice"},
	} {
		got = read(func(s map[string]string) { s[c.prop] = c.value }, map[string]string{dropDir + "x.conf": "[Service]\n" + c.key + "=" + c.value + "\n"}, false)
		if len(got) != 1 || !got[0].Breaking() || got[0].File != dropDir+"x.conf" || got[0].Setting != c.key {
			t.Fatalf("breaking %s: %s", c.prop, dbmCodes(got))
		}
	}
	// 3. A changed sealed template without a breaking setting.
	got = read(func(s map[string]string) { s["ProtectClock"] = "no" }, nil, true)
	if dbmCodes(got) != DBMTemplateChanged+":@"+template+" "+DBMReducedByOwner+":ProtectClock@"+template {
		t.Fatalf("changed template: %s", dbmCodes(got))
	}
	for _, f := range got {
		if f.Breaking() {
			t.Fatal("a changed template without a breaking setting keeps Open working")
		}
	}
	// 4. A changed template with a breaking setting names that template.
	got = read(func(s map[string]string) { s["DynamicUser"] = "no" }, nil, true)
	if dbmCodes(got) != DBMTemplateChanged+":@"+template+" "+DBMBreakingSetting+":DynamicUser@"+template {
		t.Fatalf("changed template, breaking: %s", dbmCodes(got))
	}
	// A full instance file in /etc/systemd/system is the owner's too.
	got = read(func(s map[string]string) {
		s["FragmentPath"] = "/etc/systemd/system/" + DBManagerInstanceUnit(7)
		s["Slice"] = "system.slice"
	}, nil, false)
	if len(got) != 1 || !got[0].Breaking() || got[0].File != "/etc/systemd/system/"+DBManagerInstanceUnit(7) {
		t.Fatalf("instance file: %s", dbmCodes(got))
	}
}

func TestDBManagerSocketReadIsBreakingOnAnyDifference(t *testing.T) {
	e := DBManagerSocketExpected("control", 7)
	show := map[string]string{"Listen": "/run/celikpanel-dbmanager/7-control.sock (Stream)", "SocketUser": "celikpanel", "SocketGroup": "celikpanel", "SocketMode": "0600"}
	in := DBManagerUnitRead{Unit: DBManagerInstanceSocket("control", 7), Show: show, Expected: e, AllBreaking: true,
		Template: "/etc/systemd/system/" + DBManagerSocketTemplate("control", "")}
	if got := AssessDBManagerUnit(in); len(got) != 0 {
		t.Fatalf("%s", dbmCodes(got))
	}
	show["SocketMode"] = "0666"
	in.DropIns = map[string]string{"/etc/systemd/system/celikpanel-dbmanager-control@.socket.d/m.conf": "[Socket]\nSocketMode=0666\n"}
	got := AssessDBManagerUnit(in)
	if len(got) != 1 || !got[0].Breaking() || got[0].Setting != "SocketMode" {
		t.Fatalf("%s", dbmCodes(got))
	}
}

func TestDBManagerExpectedFollowsTheEngines(t *testing.T) {
	maria := DBManagerExpected(fullCaps(257), 2, dbmTestMemory, dbmMariaDBOnly, 7)
	if maria["PrivateNetwork"].Value != "yes" || strings.Join(maria["RestrictAddressFamilies"].Set, " ") != "AF_UNIX" {
		t.Fatalf("%+v", maria)
	}
	if _, ok := maria["IPAddressAllow"]; ok {
		t.Fatal("no address rule with a private network")
	}
	// Without the BPF framework the program kind carries the metadata deny
	// (the address block's condition, v0.1.0-alpha.163), so the tool's
	// read-back expects it, and nothing allowed past it: unproven rules are
	// not expected.
	pg := DBManagerExpected(Caps{SystemdVersion: 255, CgroupV2: true}, 2, dbmTestMemory, dbmPGUnproven, 7)
	if allow, ok := pg["IPAddressAllow"]; !ok || !allow.matches("") || allow.matches("127.0.0.0/8 ::1/128") {
		t.Fatal("unproven rules are not expected")
	}
	if deny := pg["IPAddressDeny"]; !deny.matches(strings.Join(DeniedAddresses, " ")) || deny.matches("169.254.0.0/16") {
		t.Fatalf("the metadata deny is expected where the program kind has it: %+v", deny)
	}
	// Where the server's name server lies inside the refused addresses the
	// program kind has no block, and neither does the tool without proven rules.
	inside := DBManagerExpected(Caps{SystemdVersion: 255, CgroupV2: true, ResolverInBlock: "169.254.169.254"}, 2, dbmTestMemory, dbmPGUnproven, 7)
	if _, ok := inside["IPAddressAllow"]; ok {
		t.Fatal("unproven rules are not expected")
	}
	if _, ok := inside["IPAddressDeny"]; ok {
		t.Fatal("no metadata deny is expected where the program kind has none")
	}
	if _, ok := pg["SocketBindDeny"]; ok {
		t.Fatal("SocketBindDeny follows the BPF flag")
	}
	proven := DBManagerExpected(Caps{SystemdVersion: 255, CgroupV2: true}, 2, dbmTestMemory, dbmPGRulesEnforce, 7)
	if !proven["IPAddressAllow"].matches("127.0.0.0/8 ::1/128") || proven["User"].Value != "celikpanel-dbm-7" ||
		proven["Slice"].Value != DBManagerSlice {
		t.Fatalf("%+v", proven)
	}
	if !proven["ExecStart"].matches("{ path=/opt/celikpanel/bin/celikdbmanager ; argv[]=/opt/celikpanel/bin/celikdbmanager -panel -panel-user celikpanel -large-answers 2 ; ignore_errors=no }") {
		t.Fatal("ExecStart")
	}
}

// TestDBManagerInstanceThatIsNotRunningReadsAsRendered: systemd 257 shows
// ControlGroup= empty for an instance that does not run, which is every
// instance at its first Open; the reading neither reads nor compares it
// (fix round 1, B blocking 1). Slice= carries the placement check.
func TestDBManagerInstanceThatIsNotRunningReadsAsRendered(t *testing.T) {
	for _, n := range []DBManagerNetwork{dbmMariaDBOnly, dbmPGUnproven, dbmPGRulesEnforce} {
		e := DBManagerExpected(fullCaps(257), 2, dbmTestMemory, n, 7)
		if _, ok := e["ControlGroup"]; ok {
			t.Fatal("ControlGroup is compared")
		}
		show, _ := dbmShow(t, fullCaps(257), n, 7)
		show["ControlGroup"] = ""
		if got := AssessDBManagerUnit(DBManagerUnitRead{Unit: DBManagerInstanceUnit(7), Show: show, Expected: e,
			Template: "/etc/systemd/system/" + DBManagerServiceTemplate}); len(got) != 0 {
			t.Fatalf("%+v: %s", n, dbmCodes(got))
		}
	}
	for _, p := range DBManagerShowProperties() {
		if p == "ControlGroup" {
			t.Fatal("ControlGroup is read")
		}
	}
	if !strings.Contains(strings.Join(DBManagerShowProperties(), ","), "NeedDaemonReload") ||
		!strings.Contains(strings.Join(DBManagerSocketShowProperties(), ","), "NeedDaemonReload") {
		t.Fatal("NeedDaemonReload is read")
	}
}

// TestDBManagerAddressRulesAreComparedExactly: the address rules are
// compared as whole sets in systemd's order-free form; a widened
// IPAddressAllow= or a narrowed IPAddressDeny= is a difference (fix round 1,
// A4). The forms were seen on systemd 257.
func TestDBManagerAddressRulesAreComparedExactly(t *testing.T) {
	proven := DBManagerExpected(fullCaps(257), 2, dbmTestMemory, dbmPGRulesEnforce, 7)
	deny, allow := proven["IPAddressDeny"], proven["IPAddressAllow"]
	for got, want := range map[string]bool{
		"fd00:ec2::254/128 100.100.100.200/32 fe80::/10 0.0.0.0/0 169.254.0.0/16 ::/0": true, // seen on 257
		"::/0 0.0.0.0/0": true, // "any" alone, should a systemd fold the covered prefixes
		"0.0.0.0/0":      false,
		"169.254.0.0/16 fe80::/10 fd00:ec2::254/128 100.100.100.200/32": false,
		"0.0.0.0/0 ::/0 10.0.0.0/8":                                     false,
		"":                                                              false,
	} {
		if deny.matches(got) != want {
			t.Errorf("IPAddressDeny=%q: %v", got, !want)
		}
	}
	for got, want := range map[string]bool{
		"::1/128 127.0.0.0/8":            true, // seen on 257
		"127.0.0.0/8":                    false,
		"::1/128 127.0.0.0/8 10.0.0.0/8": false,
		"::1/128 127.0.0.0/8 0.0.0.0/0":  false,
		"":                               false,
	} {
		if allow.matches(got) != want {
			t.Errorf("IPAddressAllow=%q: %v", got, !want)
		}
	}
	// Not proven, where the address block holds: the metadata deny alone,
	// and nothing allowed (fix round 1, A2).
	unproven := DBManagerExpected(fullCaps(257), 2, dbmTestMemory, dbmPGUnproven, 7)
	if !unproven["IPAddressDeny"].matches("100.100.100.200/32 fe80::/10 169.254.0.0/16 fd00:ec2::254/128") ||
		unproven["IPAddressDeny"].matches("169.254.0.0/16") || !unproven["IPAddressAllow"].matches("") ||
		unproven["IPAddressAllow"].matches("127.0.0.0/8") {
		t.Fatalf("%+v %+v", unproven["IPAddressDeny"], unproven["IPAddressAllow"])
	}
}

// TestDBManagerUnreadKeysReduceProtection: an owner's file that sets a key
// the reading does not compare but that weakens the sandbox is "protection
// reduced", in a drop-in, an owner's own unit file or a socket's drop-in;
// InaccessiblePaths= counts only as a reset (fix round 1, A4).
func TestDBManagerUnreadKeysReduceProtection(t *testing.T) {
	template := "/etc/systemd/system/" + DBManagerServiceTemplate
	drop := "/etc/systemd/system/celikpanel-dbmanager@.service.d/x.conf"
	read := func(text string) string {
		show, e := dbmShow(t, fullCaps(257), dbmMariaDBOnly, 7)
		return dbmCodes(AssessDBManagerUnit(DBManagerUnitRead{Unit: DBManagerInstanceUnit(7), Show: show, Expected: e,
			Template: template, DropIns: map[string]string{drop: text}}))
	}
	for _, key := range DBManagerUnreadServiceKeys {
		value := "/var/lib/x"
		switch key {
		case "InaccessiblePaths":
			value = ""
		case "StandardInput", "StandardOutput", "StandardError":
			value = "file:/var/lib/x"
		}
		if got := read("[Service]\n" + key + "=" + value + "\n"); got != DBMReducedByOwner+":"+key+"@"+drop {
			t.Errorf("%s: %s", key, got)
		}
	}
	for _, text := range []string{"[Service]\nInaccessiblePaths=/srv\n", "[Service]\nStandardOutput=journal\n"} {
		if got := read(text); got != DBMOwnerSetting+":@"+drop {
			t.Errorf("%q: %s", text, got)
		}
	}
	// An owner's own instance file.
	show, e := dbmShow(t, fullCaps(257), dbmMariaDBOnly, 7)
	own := "/etc/systemd/system/" + DBManagerInstanceUnit(7)
	show["FragmentPath"] = own
	got := AssessDBManagerUnit(DBManagerUnitRead{Unit: DBManagerInstanceUnit(7), Show: show, Expected: e, Template: template,
		FragmentText: "[Service]\nExecStartPre=/bin/true\n"})
	if dbmCodes(got) != DBMReducedByOwner+":ExecStartPre@"+own {
		t.Fatalf("%s", dbmCodes(got))
	}
	// A socket's drop-in: a key that hands the connections elsewhere or
	// breaks the stop closes Open; one that only loosens is reduced (fix
	// round 2).
	sock := DBManagerSocketExpected("http", 7)
	sshow := map[string]string{"Listen": "/run/celikpanel-dbmanager/7-http.sock (Stream)", "SocketUser": "celikpanel", "SocketGroup": "celikpanel", "SocketMode": "0600"}
	sdrop := "/etc/systemd/system/celikpanel-dbmanager-http@.socket.d/a.conf"
	stext, _ := DBManagerSocketText("http")
	for text, want := range map[string]string{
		"[Socket]\nAccept=yes\n":                  DBMBreakingSetting + ":Accept@" + sdrop,
		"[Socket]\nService=other.service\n":       DBMBreakingSetting + ":Service@" + sdrop,
		"[Socket]\nFileDescriptorName=control\n":  DBMBreakingSetting + ":FileDescriptorName@" + sdrop,
		"[Socket]\nRemoveOnStop=no\n":             DBMBreakingSetting + ":RemoveOnStop@" + sdrop,
		"[Socket]\nDirectoryMode=0755\n":          DBMReducedByOwner + ":DirectoryMode@" + sdrop,
		"[Socket]\nAccept=no\nRemoveOnStop=yes\n": DBMOwnerSetting + ":@" + sdrop, // CelikPanel's own lines
	} {
		got = AssessDBManagerUnit(DBManagerUnitRead{Unit: DBManagerInstanceSocket("http", 7), Show: sshow, Expected: sock, AllBreaking: true,
			Template: "/etc/systemd/system/" + DBManagerSocketTemplate("http", ""), TemplateText: stext, DropIns: map[string]string{sdrop: text}})
		if dbmCodes(got) != want || len(got) != 1 || got[0].Breaking() != (got[0].Code == DBMBreakingSetting) {
			t.Errorf("%q: %s", text, dbmCodes(got))
		}
	}
}

// TestDBManagerTemplateKeysAreAllJudged derives from the rendered templates,
// for every supported systemd and engine set, that every key CelikPanel
// writes is read back and compared, or is on a fixed list that an owner's
// file setting it makes "protection reduced" or "breaking", or is one of the
// few neutral keys; a key added to a template later fails here until it is
// judged (fix round 2, SHOULD FIX 2). Every compared property is read.
func TestDBManagerTemplateKeysAreAllJudged(t *testing.T) {
	listed := func(lists ...[]string) map[string]bool {
		out := map[string]bool{}
		for _, list := range lists {
			for _, key := range list {
				out[key] = true
			}
		}
		return out
	}
	neutral := listed(DBManagerNeutralKeys)
	for key := range neutral {
		if listed(DBManagerUnreadServiceKeys, DBManagerUnreadSocketKeys, DBManagerBreakingSocketKeys)[key] {
			t.Errorf("%s is neutral and on a list", key)
		}
	}
	judge := func(form, text string, expected map[string]Expectation, read []string, lists map[string]bool) {
		readSet := listed(read)
		compared := map[string]bool{}
		for name := range expected {
			compared[showDirective(name)] = true
			if !readSet[name] {
				t.Errorf("%s: %s is compared but not read", form, name)
			}
		}
		for _, l := range unitLines(text) {
			if !compared[l.key] && !lists[l.key] && !neutral[l.key] {
				t.Errorf("%s: the template writes %s, which is neither compared nor judged", form, l.key)
			}
		}
	}
	serviceLists := listed(DBManagerUnreadServiceKeys)
	for _, caps := range []Caps{
		{SystemdVersion: 257, BPFFramework: true, CgroupV2: true, NFTSocketCgroup: true},
		{SystemdVersion: 255, CgroupV2: true, NFTSocketCgroup: true},
		{SystemdVersion: 252, BPFFramework: true, CgroupV2: true},
		{SystemdVersion: 249, CgroupV2: true},
	} {
		for _, n := range []DBManagerNetwork{dbmMariaDBOnly, dbmPGUnproven, dbmPGRulesEnforce} {
			text, err := DBManagerServiceText(caps, 2, dbmTestMemory, n)
			if err != nil {
				t.Fatalf("%+v %+v: %v", caps, n, err)
			}
			judge(fmt.Sprintf("service %d %+v", caps.SystemdVersion, n), text, DBManagerExpected(caps, 2, dbmTestMemory, n, 7), DBManagerShowProperties(), serviceLists)
		}
	}
	socketLists := listed(DBManagerUnreadSocketKeys, DBManagerBreakingSocketKeys)
	for _, which := range []string{"http", "control"} {
		text, _ := DBManagerSocketText(which)
		judge("socket "+which, text, DBManagerSocketExpected(which, 7), DBManagerSocketShowProperties(), socketLists)
	}
}

// TestDBManagerOwnerFilesAreJudgedByWhatTheyChange: a line that is the same
// as a line of CelikPanel's render changes nothing; a changed template or an
// owner's own unit file is judged by the lines it adds and leaves out, so
// CelikPanel's own lines in it never read as the owner's (fix round 2).
func TestDBManagerOwnerFilesAreJudgedByWhatTheyChange(t *testing.T) {
	template := "/etc/systemd/system/" + DBManagerServiceTemplate
	render, err := DBManagerServiceText(fullCaps(257), 2, dbmTestMemory, dbmMariaDBOnly)
	if err != nil {
		t.Fatal(err)
	}
	assess := func(fragment, text string, changed bool, dropIns map[string]string) string {
		show, e := dbmShow(t, fullCaps(257), dbmMariaDBOnly, 7)
		show["FragmentPath"] = fragment
		return dbmCodes(AssessDBManagerUnit(DBManagerUnitRead{Unit: DBManagerInstanceUnit(7), Show: show, Expected: e, Template: template,
			TemplateChanged: changed, FragmentText: text, TemplateText: render, DropIns: dropIns}))
	}
	drop := "/etc/systemd/system/celikpanel-dbmanager@.service.d/x.conf"
	if got := assess(template, "", false, map[string]string{drop: "[Service]\nLimitCORE=0\nRestrictNamespaces=yes\n"}); got != DBMOwnerSetting+":@"+drop {
		t.Errorf("CelikPanel's own lines in a drop-in: %s", got)
	}
	if got := assess(template, "", false, map[string]string{drop: "[Service]\nLimitCORE=infinity\n"}); got != DBMReducedByOwner+":LimitCORE@"+drop {
		t.Errorf("a core limit raised: %s", got)
	}
	if got := assess(template, "", false, map[string]string{drop: "[Service]\nSystemCallFilter=\n"}); got != DBMReducedByOwner+":SystemCallFilter@"+drop {
		t.Errorf("the filter reset: %s", got)
	}
	// A changed template: its own lines are not the owner's; what he adds or
	// leaves out is.
	if got := assess(template, render+"Nice=5\n", true, nil); got != DBMTemplateChanged+":@"+template {
		t.Errorf("a changed template with a harmless line: %s", got)
	}
	if got := assess(template, strings.Replace(render, "LimitCORE=0\n", "", 1), true, nil); got != DBMTemplateChanged+":@"+template+" "+DBMReducedByOwner+":LimitCORE@"+template {
		t.Errorf("a changed template without the core limit: %s", got)
	}
	// An owner's own instance file: CelikPanel's text for the instance is an
	// ordinary owner setting; without the system-call filter it is reduced.
	own := "/etc/systemd/system/" + DBManagerInstanceUnit(7)
	instance := strings.ReplaceAll(render, "%i", "7")
	if got := assess(own, instance, false, nil); got != DBMOwnerSetting+":@"+own {
		t.Errorf("the owner's copy of the instance: %s", got)
	}
	var without []string
	for _, line := range strings.Split(instance, "\n") {
		if !strings.HasPrefix(line, "SystemCallFilter=") {
			without = append(without, line)
		}
	}
	if got := assess(own, strings.Join(without, "\n"), false, nil); got != DBMReducedByOwner+":SystemCallFilter@"+own {
		t.Errorf("the owner's instance file without the filter: %s", got)
	}
}

// TestDBManagerUnexplainedDifferenceIsUnitsDiffer: a difference no file of
// the owner's explains is DBM_UNITS_DIFFER, never the owner's setting; it
// closes Open only on a breaking property (fix round 1, B1).
func TestDBManagerUnexplainedDifferenceIsUnitsDiffer(t *testing.T) {
	template := "/etc/systemd/system/" + DBManagerServiceTemplate
	read := func(prop, value string) []DBManagerFinding {
		show, e := dbmShow(t, fullCaps(257), dbmMariaDBOnly, 7)
		show[prop] = value
		return AssessDBManagerUnit(DBManagerUnitRead{Unit: DBManagerInstanceUnit(7), Show: show, Expected: e, Template: template})
	}
	got := read("ProtectHome", "no")
	if dbmCodes(got) != DBMUnitsDiffer+":ProtectHome@" || got[0].Breaking() {
		t.Fatalf("%s", dbmCodes(got))
	}
	got = read("DynamicUser", "no")
	if dbmCodes(got) != DBMUnitsDiffer+":DynamicUser@" || !got[0].Breaking() {
		t.Fatalf("%s", dbmCodes(got))
	}
	e := DBManagerSocketExpected("control", 7)
	show := map[string]string{"Listen": "/run/celikpanel-dbmanager/7-control.sock (Stream)", "SocketUser": "celikpanel", "SocketGroup": "celikpanel", "SocketMode": "0666"}
	got = AssessDBManagerUnit(DBManagerUnitRead{Unit: DBManagerInstanceSocket("control", 7), Show: show, Expected: e, AllBreaking: true,
		Template: "/etc/systemd/system/" + DBManagerSocketTemplate("control", "")})
	if dbmCodes(got) != DBMUnitsDiffer+":SocketMode@" || !got[0].Breaking() {
		t.Fatalf("%s", dbmCodes(got))
	}
}

// The SMTP block reaches the tool's instances (part D, 11 December 2026). The
// gap fix round 1 (A3) named is closed by a rule of the instance's own; the
// sites' two rules answer as before for every name.

// dbmEgressNames are the names the egress rules are judged on: the sites'
// units of every kind, the tool's instances, and names that look like them.
var dbmEgressNames = []struct {
	unit       string
	site, tool bool
}{
	{"celikrt-5.service", true, false},
	{"celiksvc-12.service", true, false},
	{"celikphp-5.service", true, false},
	{"celiktool-12.service", true, false},
	{"celikcron-3-1.service", true, false},
	{"celikpanel-dbmanager@7.service", false, true},
	{"celikpanel-dbmanager@1.service", false, true},
	{"celikpanel-dbmanager@1000000000000000.service", false, true},
	{"celikpanel-dbmanager@9999999999999999.service", false, true},
	// Look-alikes: none of them is accepted by either rule.
	{"celikpanel-dbmanager@07.service", false, false},
	{"celikpanel-dbmanager@0.service", false, false},
	{"celikpanel-dbmanager@7x.service", false, false},
	{"celikpanel-dbmanager@-7.service", false, false},
	{"celikpanel-dbmanager@10000000000000000.service", false, false}, // seventeen digits
	{"celikpanel-dbmanager@.service", false, false},
	{"celikpanel-dbmanager@%i.service", false, false},
	{"celikpanel-dbmanager@7.socket", false, false},
	{"celikpanel-dbmanager-http@7.service", false, false},
	{"celikpanel-dbmanager-http@7.socket", false, false},
	{"celikpanel-dbmanager@7.service.d", false, false},
	{"xcelikpanel-dbmanager@7.service", false, false},
	{"celikpanel-dbmanager@7.service ", false, false},
	{"celikpanel-dbmanager@7.service\n", false, false},
	{"celikpanel-dbmanager@7/x.service", false, false},
	{"celikpanel-dbmanager.service", false, false},
	{"celikpanel-agent.service", false, false},
	{"celikpanel_dbmanager.slice", false, false},
	{"", false, false},
}

// TestDBManagerSitesRulesAnswerAsBefore: for every name and every place, the
// sites' rules (ValidUnitName, UnitControlGroupAllowed and the callers built
// on it: UnitInSystemSlice, UnitInSiteSlice, CgroupElementFor, CgroupElement)
// answer for the tool's names exactly as they did before part D: they refuse
// them; and the egress rules give every site unit the sites' answer
// unchanged. Only the egress rules take the tool's instance, and only in its
// own place.
func TestDBManagerSitesRulesAnswerAsBefore(t *testing.T) {
	places := func(unit string) []string {
		return []string{
			"/" + SystemSlice + "/" + unit,
			"/" + SliceName(5) + "/" + unit,
			"/" + DBManagerSlice + "/" + unit,
			"/" + DBManagerSlice + "/" + unit + "/sub",
			"/" + DBManagerSlice + "/x/" + unit,
			"/" + DBManagerSlice,
			"/user.slice/" + unit,
			"/" + unit,
			"",
			"/",
		}
	}
	for _, n := range dbmEgressNames {
		if ValidUnitName(n.unit) != n.site {
			t.Errorf("ValidUnitName(%q) = %v", n.unit, !n.site)
		}
		if DBManagerInstanceName(n.unit) != n.tool {
			t.Errorf("DBManagerInstanceName(%q) = %v", n.unit, !n.tool)
		}
		if EgressUnitName(n.unit) != (n.site || n.tool) {
			t.Errorf("EgressUnitName(%q) = %v", n.unit, !(n.site || n.tool))
		}
		if _, err := CgroupElement(n.unit); (err == nil) != n.site {
			t.Errorf("CgroupElement(%q): %v", n.unit, err)
		}
		for _, cg := range places(n.unit) {
			id, siteOK := UnitControlGroupAllowed(cg, n.unit)
			siteElement, siteErr := CgroupElementFor(cg, n.unit)
			egressElement, egressErr := EgressElementFor(cg, n.unit)
			egressOK := EgressControlGroupAllowed(cg, n.unit)
			switch {
			case n.site:
				// The sites' rule decides, and the egress rules repeat it.
				if egressOK != siteOK || egressElement != siteElement || (egressErr == nil) != (siteErr == nil) {
					t.Errorf("%q in %q: egress %v %q %v, sites %v %q %v", n.unit, cg, egressOK, egressElement, egressErr, siteOK, siteElement, siteErr)
				}
				if UnitInSystemSlice(cg, n.unit) != (siteOK && id == 0) || UnitInSiteSlice(cg, n.unit, 5) != (siteOK && id == 5) {
					t.Errorf("%q in %q: the slice answers changed", n.unit, cg)
				}
			default:
				// The tool's names and the look-alikes: the sites' rules refuse
				// them everywhere, as before part D.
				if siteOK || siteErr == nil || UnitInSystemSlice(cg, n.unit) || UnitInSiteSlice(cg, n.unit, 5) {
					t.Errorf("a sites' rule takes %q in %q", n.unit, cg)
				}
				own := n.tool && cg == "/"+DBManagerSlice+"/"+n.unit
				if egressOK != own || (egressErr == nil) != own {
					t.Errorf("the egress rules for %q in %q: %v %v", n.unit, cg, egressOK, egressErr)
				}
				if own && egressElement != `{ "`+DBManagerSlice+"/"+n.unit+`" }` {
					t.Errorf("%q: element %s", n.unit, egressElement)
				}
			}
		}
		element, err := EgressDefaultElement(n.unit)
		switch {
		case n.site:
			want, _ := CgroupElement(n.unit)
			if err != nil || element != want {
				t.Errorf("EgressDefaultElement(%q) = %q %v", n.unit, element, err)
			}
		case n.tool:
			if err != nil || element != `{ "`+DBManagerSlice+"/"+n.unit+`" }` {
				t.Errorf("EgressDefaultElement(%q) = %q %v", n.unit, element, err)
			}
		default:
			if err == nil {
				t.Errorf("EgressDefaultElement(%q) = %q", n.unit, element)
			}
		}
	}
	// The site profile and its proof keep refusing the tool's name.
	p := programProfile()
	p.Unit = DBManagerInstanceUnit(7)
	if err := p.Validate(); err == nil {
		t.Fatal("a site profile took the tool's instance name")
	}
	if got := AllowedControlGroups(5, DBManagerInstanceUnit(7)); len(got) != 2 || strings.Contains(strings.Join(got, " "), DBManagerSlice) {
		t.Fatalf("the sites' places: %q", got)
	}
}

// TestDBManagerExpectedCarriesTheSMTPBlock: the read-back expects the helper's
// two lines with "%i" expanded where the template writes them, and nothing of
// them where it does not; an instance that shows them as systemd prints them
// matches, one without them does not.
func TestDBManagerExpectedCarriesTheSMTPBlock(t *testing.T) {
	const shown = "{ path=/usr/lib/celikpanel-sandbox/sandbox-helper ; argv[]=/usr/lib/celikpanel-sandbox/sandbox-helper egress-add --unit=celikpanel-dbmanager@7.service ; ignore_errors=no ; start_time=[n/a] ; stop_time=[n/a] ; pid=0 ; code=(null) ; status=0/0 }"
	const shownPost = "{ path=/usr/lib/celikpanel-sandbox/sandbox-helper ; argv[]=/usr/lib/celikpanel-sandbox/sandbox-helper egress-remove --unit=celikpanel-dbmanager@7.service ; ignore_errors=yes ; start_time=[n/a] ; stop_time=[n/a] ; pid=0 ; code=(null) ; status=0/0 }"
	for _, c := range []Caps{fullCaps(257), {SystemdVersion: 255, CgroupV2: true, NFTSocketCgroup: true}, {SystemdVersion: 255, CgroupV2: true}} {
		for _, n := range []DBManagerNetwork{dbmMariaDBOnly, dbmPGUnproven, dbmPGRulesEnforce} {
			e := DBManagerExpected(c, 2, dbmTestMemory, n, 7)
			pre, hasPre := e["ExecStartPre"]
			post, hasPost := e["ExecStopPost"]
			want := n.PostgreSQL && c.EgressEnforced()
			if hasPre != want || hasPost != want {
				t.Fatalf("%+v %+v: ExecStartPre %v ExecStopPost %v", c, n, hasPre, hasPost)
			}
			if !want {
				continue
			}
			if !pre.matches(shown) || !post.matches(shownPost) || pre.matches("") || post.matches("") ||
				pre.matches(strings.Replace(shown, "@7.", "@8.", 1)) || pre.matches(strings.Replace(shown, "egress-add", "bind", 2)) {
				t.Fatalf("%+v %+v: %+v %+v", c, n, pre, post)
			}
		}
	}
	props := strings.Join(DBManagerShowProperties(), ",")
	if !strings.Contains(props, "ExecStartPre") || !strings.Contains(props, "ExecStopPost") {
		t.Fatal("the helper's lines are not read")
	}
}

// TestDBManagerOwnerTakingOutTheSMTPBlock: the server owner's file that takes
// the helper's lines out (a drop-in's reset, or the template changed without
// them) is "protection reduced by your settings in {file}", named once, and
// does not close Open (§D.6's rule); systemd showing them missing with no
// file of the owner's to explain it is CelikPanel's own state.
func TestDBManagerOwnerTakingOutTheSMTPBlock(t *testing.T) {
	template := "/etc/systemd/system/" + DBManagerServiceTemplate
	drop := "/etc/systemd/system/celikpanel-dbmanager@.service.d/mail.conf"
	render, err := DBManagerServiceText(fullCaps(257), 2, dbmTestMemory, dbmPGRulesEnforce)
	if err != nil {
		t.Fatal(err)
	}
	assess := func(changed bool, text string, dropIns map[string]string) []DBManagerFinding {
		show, e := dbmShow(t, fullCaps(257), dbmPGRulesEnforce, 7)
		show["ExecStartPre"] = ""
		return AssessDBManagerUnit(DBManagerUnitRead{Unit: DBManagerInstanceUnit(7), Show: show, Expected: e, Template: template,
			TemplateChanged: changed, FragmentText: text, TemplateText: render, DropIns: dropIns})
	}
	got := assess(false, "", map[string]string{drop: "[Service]\nExecStartPre=\n"})
	if dbmCodes(got) != DBMReducedByOwner+":ExecStartPre@"+drop || got[0].Breaking() {
		t.Fatalf("a drop-in's reset: %s", dbmCodes(got))
	}
	var without []string
	for _, line := range strings.Split(render, "\n") {
		if !strings.HasPrefix(line, "ExecStartPre=") {
			without = append(without, line)
		}
	}
	got = assess(true, strings.Join(without, "\n"), nil)
	if dbmCodes(got) != DBMTemplateChanged+":@"+template+" "+DBMReducedByOwner+":ExecStartPre@"+template {
		t.Fatalf("the template without the line: %s", dbmCodes(got))
	}
	for _, f := range got {
		if f.Breaking() {
			t.Fatalf("Open is closed: %s", dbmCodes(got))
		}
	}
	// A drop-in that also widens another unread key still names that key.
	got = assess(false, "", map[string]string{drop: "[Service]\nExecStartPre=\nExecStop=/bin/true\n"})
	if dbmCodes(got) != DBMReducedByOwner+":ExecStartPre@"+drop+" "+DBMReducedByOwner+":ExecStop@"+drop {
		t.Fatalf("a drop-in with two keys: %s", dbmCodes(got))
	}
	if got := assess(false, "", nil); dbmCodes(got) != DBMUnitsDiffer+":ExecStartPre@" {
		t.Fatalf("no file of the owner's: %s", dbmCodes(got))
	}
}
