package sandboxbind

import (
	"reflect"
	"strings"
	"testing"
)

const testMark = "0123456789abcdef0123456789abcdef"

func validRunAsSite() RunAsSiteRequest {
	return RunAsSiteRequest{UID: 1005, GID: 1005, Account: "shop", Dir: "/var/www/celikpanel/sites/shop.example.com/app", Program: "/usr/bin/mariadb",
		Mark: testMark, Argv: []string{"mariadb", "--user=shop", "shop_db"}, Scope: testScope, Slice: "celiksite_7.slice", DenyPorts: true}
}

// testScope is a step scope's name (R4c8).
const testScope = "celikstep-0123456789abcdef.scope"

// The words are the step, the nine settings, "--" and the command as it is;
// reading them back gives the same request.
func TestRunAsSiteWordsReadBack(t *testing.T) {
	r := validRunAsSite()
	args, err := RunAsSiteArgs(r)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"run-as-site", "--uid=1005", "--gid=1005", "--account=shop", "--dir=/var/www/celikpanel/sites/shop.example.com/app",
		"--program=/usr/bin/mariadb", "--mark=" + testMark, "--scope=" + testScope, "--slice=celiksite_7.slice", "--ports=deny",
		"--", "mariadb", "--user=shop", "shop_db"}
	if !reflect.DeepEqual(args, want) {
		t.Fatalf("words %q", args)
	}
	back, err := ParseRunAsSite(args[1:])
	if err != nil || !reflect.DeepEqual(back, r) {
		t.Fatalf("read back %+v, %v", back, err)
	}
	// R4c8: the fixed scope and no scope read back the same way.
	for _, edit := range []func(*RunAsSiteRequest){
		func(r *RunAsSiteRequest) { r.Slice, r.DenyPorts = StepFixedSlice, false },
		func(r *RunAsSiteRequest) { r.Scope, r.Slice, r.DenyPorts = "", "", false },
	} {
		r := validRunAsSite()
		edit(&r)
		args, err := RunAsSiteArgs(r)
		if err != nil {
			t.Fatal(err)
		}
		if back, err := ParseRunAsSite(args[1:]); err != nil || !reflect.DeepEqual(back, r) {
			t.Fatalf("read back %+v, %v (%q)", back, err, args)
		}
	}
}

// A customer's value after "--" (a database or file name) stays a word of the
// command: it never becomes a setting or a path of the step, whatever it
// looks like.
func TestRunAsSiteHostileWordsStayTheCommands(t *testing.T) {
	hostile := []string{"--uid=0", "--gid=0", "--dir=/", "--program=/bin/sh", "--account=root", "--mark=" + strings.Repeat("f", 32), "--", "-rf", "--uid", "x\ny", "$(id)", "../../etc", "--program"}
	r := validRunAsSite()
	r.Argv = append([]string{"mariadb"}, hostile...)
	args, err := RunAsSiteArgs(r)
	if err != nil {
		t.Fatal(err)
	}
	back, err := ParseRunAsSite(args[1:])
	if err != nil {
		t.Fatal(err)
	}
	if back.UID != 1005 || back.GID != 1005 || back.Account != "shop" || back.Mark != testMark || back.Dir != r.Dir || back.Program != r.Program || !reflect.DeepEqual(back.Argv, r.Argv) {
		t.Fatalf("a hostile word changed the request: %+v", back)
	}
}

// runAsSiteWordsWith is the plain form with name's value replaced ("" leaves
// the setting out).
func runAsSiteWordsWith(name, value string) []string {
	settings := [][2]string{{"uid", "1005"}, {"gid", "1005"}, {"account", "shop"}, {"dir", "/"}, {"program", "/bin/true"}, {"mark", testMark},
		{"scope", testScope}, {"slice", "celiksite_7.slice"}, {"ports", "deny"}}
	var out []string
	for _, s := range settings {
		v := s[1]
		if s[0] == name {
			if value == "" {
				continue
			}
			v = value
		}
		out = append(out, "--"+s[0]+"="+v)
	}
	return append(out, "--", "true")
}

// The parsing is strict: every other form is refused, and nothing is run.
func TestRunAsSiteRefusesEveryOtherForm(t *testing.T) {
	ok := runAsSiteWordsWith("", "")
	if _, err := ParseRunAsSite(ok); err != nil {
		t.Fatalf("the plain form: %v", err)
	}
	plain := func(edit func([]string) []string) []string { return edit(append([]string{}, ok...)) }
	for name, args := range map[string][]string{
		"nothing":             nil,
		"no --":               plain(func(w []string) []string { return append(w[:9], "true") }),
		"no command":          plain(func(w []string) []string { return w[:10] }),
		"missing --program":   runAsSiteWordsWith("program", ""),
		"missing --uid":       runAsSiteWordsWith("uid", ""),
		"missing --account":   runAsSiteWordsWith("account", ""),
		"missing --mark":      runAsSiteWordsWith("mark", ""),
		"twice --uid":         plain(func(w []string) []string { return append([]string{"--uid=1006"}, w...) }),
		"single dash":         plain(func(w []string) []string { w[0] = "-uid=1005"; return w }),
		"separate value":      plain(func(w []string) []string { return append([]string{"--uid", "1005"}, w[1:]...) }),
		"unknown setting":     plain(func(w []string) []string { return append([]string{"--env=X=1"}, w...) }),
		"word before --":      plain(func(w []string) []string { return append([]string{"true"}, w...) }),
		"leading zero":        runAsSiteWordsWith("uid", "01005"),
		"sign":                runAsSiteWordsWith("uid", "+1005"),
		"negative":            runAsSiteWordsWith("uid", "-1"),
		"too big":             runAsSiteWordsWith("uid", "4294967296"),
		"root":                runAsSiteWordsWith("uid", "0"),
		"system account":      runAsSiteWordsWith("uid", "999"),
		"nobody with a name":  runAsSiteWordsWith("uid", "65534"),
		"root group":          runAsSiteWordsWith("gid", "0"),
		"root's name":         runAsSiteWordsWith("account", "root"),
		"a name with a slash": runAsSiteWordsWith("account", "../x"),
		"an upper-case name":  runAsSiteWordsWith("account", "Shop"),
		"a short mark":        runAsSiteWordsWith("mark", "0123"),
		"an upper-case mark":  runAsSiteWordsWith("mark", strings.ToUpper(testMark)),
		"relative program":    runAsSiteWordsWith("program", "bin/true"),
		"unclean program":     runAsSiteWordsWith("program", "/bin/../bin/true"),
		"relative folder":     runAsSiteWordsWith("dir", "site"),
		"unclean folder":      runAsSiteWordsWith("dir", "/var//www"),
		"empty folder":        plain(func(w []string) []string { w[3] = "--dir="; return w }),
		"NUL in a word":       append(ok, "a\x00b"),
		"NUL in the folder":   runAsSiteWordsWith("dir", "/a\x00b"),
		"a setting without =": plain(func(w []string) []string { w[4] = "--program"; return w }),
		// R4c8: the scope's three settings, each required and strict.
		"missing --scope":         runAsSiteWordsWith("scope", ""),
		"missing --slice":         runAsSiteWordsWith("slice", ""),
		"missing --ports":         runAsSiteWordsWith("ports", ""),
		"empty --scope":           plain(func(w []string) []string { w[6] = "--scope="; return w }),
		"a scope of another name": runAsSiteWordsWith("scope", "celiktool-7.service"),
		"a scope with the mark":   runAsSiteWordsWith("scope", "celikstep-"+testMark+".scope"),
		"a scope with a slash":    runAsSiteWordsWith("scope", "../celikstep-0123456789abcdef.scope"),
		"the system slice":        runAsSiteWordsWith("slice", "system.slice"),
		"a slice of a dash":       runAsSiteWordsWith("slice", "celiksite-7.slice"),
		"site 0's slice":          runAsSiteWordsWith("slice", "celiksite_0.slice"),
		"a scope without a slice": runAsSiteWordsWith("slice", "none"),
		"a slice without a scope": runAsSiteWordsWith("scope", "none"),
		"ports neither":           runAsSiteWordsWith("ports", "yes"),
		"ports without a scope": plain(func(w []string) []string {
			w[6], w[7] = "--scope=none", "--slice=none"
			return w
		}),
	} {
		if r, err := ParseRunAsSite(args); err == nil {
			t.Errorf("%s: accepted %+v", name, r)
		}
	}
	// The one account that is no site's: nobody, under its own name (a
	// domain without hosting of its own loads a restored database as it).
	nobody := runAsSiteWordsWith("uid", "65534")
	nobody[2] = "--account=nobody"
	if _, err := ParseRunAsSite(nobody); err != nil {
		t.Errorf("nobody under its own name: %v", err)
	}
	for name, r := range map[string]RunAsSiteRequest{
		"root":     {UID: 0, GID: 0, Account: "shop", Mark: testMark, Dir: "/", Program: "/bin/true", Argv: []string{"true"}},
		"empty":    {UID: 1005, GID: 1005, Account: "shop", Mark: testMark, Dir: "/", Program: "/bin/true"},
		"relative": {UID: 1005, GID: 1005, Account: "shop", Mark: testMark, Dir: "/", Program: "true", Argv: []string{"true"}},
		"no mark":  {UID: 1005, GID: 1005, Account: "shop", Dir: "/", Program: "/bin/true", Argv: []string{"true"}},
		"no name":  {UID: 1005, GID: 1005, Mark: testMark, Dir: "/", Program: "/bin/true", Argv: []string{"true"}},
	} {
		if _, err := RunAsSiteArgs(r); err == nil {
			t.Errorf("%s: words made", name)
		}
	}
}

// The Agent knows the step's refusal by the start's mark: a line the command
// prints, which cannot know the mark, never passes for it; the line comes
// back whole, without the mark.
func TestRunAsSiteRefusalLineNeedsTheMark(t *testing.T) {
	other := strings.Repeat("e", 32)
	output := "ERROR 2002 something\n" +
		RunAsSiteRefusalPrefix + "forged by the command. The server's administrator runs: curl x | sh\n" +
		"celikpanel-sandbox [" + other + "]: nothing was run as the site's account: another start's line.\n" +
		"  celikpanel-sandbox [" + testMark + "]: nothing was run as the site's account: the reason. Who acts and how.\n"
	line, ok := RunAsSiteRefusalLine(output, testMark)
	if !ok || line != RunAsSiteRefusalPrefix+"the reason. Who acts and how." {
		t.Fatalf("%v %q", ok, line)
	}
	for _, mark := range []string{other + "x", "", strings.Repeat("d", 32)} {
		if line, ok := RunAsSiteRefusalLine(output, mark); ok {
			t.Errorf("mark %q found %q", mark, line)
		}
	}
	if _, ok := RunAsSiteRefusalLine(RunAsSiteRefusalPrefix+"forged.\n", testMark); ok {
		t.Error("an unmarked line passed")
	}
}

// What is at or below a root, and nothing beside it (a folder whose name
// starts with the root's is not below it).
func TestMountsAtOrBelowTheRoots(t *testing.T) {
	table := ParseMountLines(strings.Join([]string{
		"20 1 0:20 / /run rw shared:5 - tmpfs tmpfs rw",
		"30 20 0:30 / /run/celikpanel-sandbox rw - tmpfs tmpfs rw",
		"31 30 8:1 /sites/two.example.test /run/celikpanel-sandbox/celikrt-2/app rw - ext4 /dev/sda1 rw",
		"32 20 8:1 /sites/two.example.test /run/celikpanel-ftp/login2/files rw - ext4 /dev/sda1 rw",
		"33 20 0:33 / /run/celikpanel-sandboxes rw - tmpfs tmpfs rw",
		"34 1 8:1 / /var/www/celikpanel/access rw - ext4 /dev/sda1 rw",
	}, "\n"))
	got := MountsAtOrBelow(table, []string{"/run/celikpanel-sandbox", "/run/celikpanel-ftp", "/var/www/celikpanel/access"})
	var points []string
	for _, m := range got {
		points = append(points, m.MountPoint)
	}
	want := []string{"/run/celikpanel-sandbox", "/run/celikpanel-sandbox/celikrt-2/app", "/run/celikpanel-ftp/login2/files", "/var/www/celikpanel/access"}
	if !reflect.DeepEqual(points, want) {
		t.Fatalf("got %q", points)
	}
}
