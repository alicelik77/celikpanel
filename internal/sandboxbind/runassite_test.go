package sandboxbind

import (
	"reflect"
	"strings"
	"testing"
)

func validRunAsSite() RunAsSiteRequest {
	return RunAsSiteRequest{UID: 1005, GID: 1005, Dir: "/var/www/celikpanel/sites/shop.example.com/app", Program: "/usr/bin/mariadb",
		Argv: []string{"mariadb", "--user=shop", "shop_db"}}
}

// The words are the step, the four settings, "--" and the command as it is;
// reading them back gives the same request.
func TestRunAsSiteWordsReadBack(t *testing.T) {
	r := validRunAsSite()
	args, err := RunAsSiteArgs(r)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"run-as-site", "--uid=1005", "--gid=1005", "--dir=/var/www/celikpanel/sites/shop.example.com/app",
		"--program=/usr/bin/mariadb", "--", "mariadb", "--user=shop", "shop_db"}
	if !reflect.DeepEqual(args, want) {
		t.Fatalf("words %q", args)
	}
	back, err := ParseRunAsSite(args[1:])
	if err != nil || !reflect.DeepEqual(back, r) {
		t.Fatalf("read back %+v, %v", back, err)
	}
}

// A customer's value after "--" (a database or file name) stays a word of the
// command: it never becomes a setting or a path of the step, whatever it
// looks like.
func TestRunAsSiteHostileWordsStayTheCommands(t *testing.T) {
	hostile := []string{"--uid=0", "--gid=0", "--dir=/", "--program=/bin/sh", "--", "-rf", "--uid", "x\ny", "$(id)", "../../etc", "--program"}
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
	if back.UID != 1005 || back.GID != 1005 || back.Dir != r.Dir || back.Program != r.Program || !reflect.DeepEqual(back.Argv, r.Argv) {
		t.Fatalf("a hostile word changed the request: %+v", back)
	}
}

// The parsing is strict: every other form is refused, and nothing is run.
func TestRunAsSiteRefusesEveryOtherForm(t *testing.T) {
	ok := []string{"--uid=1005", "--gid=1005", "--dir=/", "--program=/bin/true", "--", "true"}
	if _, err := ParseRunAsSite(ok); err != nil {
		t.Fatalf("the plain form: %v", err)
	}
	for name, args := range map[string][]string{
		"nothing":             nil,
		"no --":               {"--uid=1005", "--gid=1005", "--dir=/", "--program=/bin/true", "true"},
		"no command":          {"--uid=1005", "--gid=1005", "--dir=/", "--program=/bin/true", "--"},
		"missing --program":   {"--uid=1005", "--gid=1005", "--dir=/", "--", "true"},
		"missing --uid":       {"--gid=1005", "--dir=/", "--program=/bin/true", "--", "true"},
		"twice --uid":         {"--uid=1005", "--uid=1006", "--gid=1005", "--dir=/", "--program=/bin/true", "--", "true"},
		"single dash":         {"-uid=1005", "--gid=1005", "--dir=/", "--program=/bin/true", "--", "true"},
		"separate value":      {"--uid", "1005", "--gid=1005", "--dir=/", "--program=/bin/true", "--", "true"},
		"unknown setting":     {"--uid=1005", "--gid=1005", "--dir=/", "--program=/bin/true", "--env=X=1", "--", "true"},
		"word before --":      {"--uid=1005", "--gid=1005", "--dir=/", "--program=/bin/true", "true", "--", "true"},
		"leading zero":        {"--uid=01005", "--gid=1005", "--dir=/", "--program=/bin/true", "--", "true"},
		"sign":                {"--uid=+1005", "--gid=1005", "--dir=/", "--program=/bin/true", "--", "true"},
		"negative":            {"--uid=-1", "--gid=1005", "--dir=/", "--program=/bin/true", "--", "true"},
		"too big":             {"--uid=4294967296", "--gid=1005", "--dir=/", "--program=/bin/true", "--", "true"},
		"root":                {"--uid=0", "--gid=0", "--dir=/", "--program=/bin/true", "--", "true"},
		"system account":      {"--uid=999", "--gid=1005", "--dir=/", "--program=/bin/true", "--", "true"},
		"nobody":              {"--uid=65534", "--gid=65534", "--dir=/", "--program=/bin/true", "--", "true"},
		"root group":          {"--uid=1005", "--gid=0", "--dir=/", "--program=/bin/true", "--", "true"},
		"relative program":    {"--uid=1005", "--gid=1005", "--dir=/", "--program=bin/true", "--", "true"},
		"unclean program":     {"--uid=1005", "--gid=1005", "--dir=/", "--program=/bin/../bin/true", "--", "true"},
		"relative folder":     {"--uid=1005", "--gid=1005", "--dir=site", "--program=/bin/true", "--", "true"},
		"unclean folder":      {"--uid=1005", "--gid=1005", "--dir=/var//www", "--program=/bin/true", "--", "true"},
		"empty folder":        {"--uid=1005", "--gid=1005", "--dir=", "--program=/bin/true", "--", "true"},
		"NUL in a word":       {"--uid=1005", "--gid=1005", "--dir=/", "--program=/bin/true", "--", "true", "a\x00b"},
		"NUL in the folder":   {"--uid=1005", "--gid=1005", "--dir=/a\x00b", "--program=/bin/true", "--", "true"},
		"a setting without =": {"--uid=1005", "--gid=1005", "--dir=/", "--program", "--", "true"},
	} {
		if r, err := ParseRunAsSite(args); err == nil {
			t.Errorf("%s: accepted %+v", name, r)
		}
	}
	for name, r := range map[string]RunAsSiteRequest{
		"root":     {UID: 0, GID: 0, Dir: "/", Program: "/bin/true", Argv: []string{"true"}},
		"empty":    {UID: 1005, GID: 1005, Dir: "/", Program: "/bin/true"},
		"relative": {UID: 1005, GID: 1005, Dir: "/", Program: "true", Argv: []string{"true"}},
	} {
		if _, err := RunAsSiteArgs(r); err == nil {
			t.Errorf("%s: words made", name)
		}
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
