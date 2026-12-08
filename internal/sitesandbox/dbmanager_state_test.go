package sitesandbox

import (
	"encoding/json"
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
	want := "/usr/bin/timeout 2 /usr/bin/bash -c 'exec 3<>/dev/tcp/127.0.0.1/40001'; /usr/bin/timeout 2 /usr/bin/bash -c 'exec 3<>/dev/tcp/10.0.0.5/40002'; exit 0"
	if got != want {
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
	pg := DBManagerExpected(Caps{SystemdVersion: 255, CgroupV2: true}, 2, dbmTestMemory, dbmPGUnproven, 7)
	if _, ok := pg["IPAddressAllow"]; ok {
		t.Fatal("unproven rules are not expected")
	}
	if _, ok := pg["SocketBindDeny"]; ok {
		t.Fatal("SocketBindDeny follows the BPF flag")
	}
	proven := DBManagerExpected(Caps{SystemdVersion: 255, CgroupV2: true}, 2, dbmTestMemory, dbmPGRulesEnforce, 7)
	if !proven["IPAddressAllow"].matches("127.0.0.0/8 ::1/128") || proven["User"].Value != "celikpanel-dbm-7" ||
		proven["ControlGroup"].Value != "/celikpanel_dbmanager.slice/celikpanel-dbmanager@7.service" {
		t.Fatalf("%+v", proven)
	}
	if !proven["ExecStart"].matches("{ path=/opt/celikpanel/bin/celikdbmanager ; argv[]=/opt/celikpanel/bin/celikdbmanager -panel -panel-user celikpanel -large-answers 2 ; ignore_errors=no }") {
		t.Fatal("ExecStart")
	}
}
