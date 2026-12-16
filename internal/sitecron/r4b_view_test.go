package sitecron

import (
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/sitesandbox"
)

func r4bTaskUnit(socketBind bool) Unit {
	return Unit{SiteID: 7, N: 3, TaskID: "0123456789abcdef", Domain: "shop.example.test", Account: "shop_example_test",
		Group: "shop_example_test", Home: "/var/www/celikpanel/sites/shop.example.test", Shell: "/bin/sh",
		Line: 4, Spec: Spec{Calendars: []string{"*-*-* 12:00:00"}}, Egress: true, AddressBlock: true,
		SocketBind: socketBind, SliceFile: "/etc/systemd/system/celiksite_7.slice"}
}

// TestATaskHidesTheOneListAndHasItsOwnTemporaryFolders (R4b, c): a task's service shows only its own
// processes (ProtectProc=invisible), binds the account's filtered account
// files, and hides the one list every site kind hides, the logins' folders
// last; since the correction round it has a /tmp and /var/tmp of its own
// (PrivateTmp=yes, as every other kind that runs a site's code). It gets no
// file system view of the programs' kind (no ProtectSystem=, no hosting tree of
// its own), so what it may write in the site's folder is unchanged.
func TestATaskHidesTheOneListAndHasItsOwnTemporaryFolders(t *testing.T) {
	for _, socketBind := range []bool{false, true} {
		service, err := ServiceText(r4bTaskUnit(socketBind))
		if err != nil {
			t.Fatal(err)
		}
		section := service[strings.Index(service, "\n[Service]\n"):]
		for _, want := range []string{
			"\nProtectProc=invisible\n",
			"\nPrivateTmp=yes\n",
			"\n" + sitesandbox.AccountViewLine("shop_example_test") + "\n" + sitesandbox.SiteHiddenPathsLine() + "\n",
		} {
			if !strings.Contains(section, want) {
				t.Errorf("socketBind=%v: the task lacks %q:\n%s", socketBind, want, service)
			}
		}
		for _, path := range []string{"/etc/postfix", "/var/mail", "/etc/nginx", "/var/log", "/etc/systemd/system", "/run/dbus",
			"/etc/passwd-", "/etc/vsftpd", "/etc/cron.allow", "/var/cache/bind", "/run/systemd/userdb",
			"/run/systemd/units", "/run/systemd/sessions", "/run/utmp", "/etc/ssl/celikpanel", "/var/www/celikpanel/access"} {
			if !strings.Contains(sitesandbox.SiteHiddenPathsLine()+" ", " -"+path+" ") {
				t.Errorf("the one list does not hide %s", path)
			}
		}
		for _, refused := range []string{"ProtectSystem=", "TemporaryFileSystem=", "ProtectHome=", "ReadOnlyPaths="} {
			if strings.Contains(service, "\n"+refused) {
				t.Errorf("socketBind=%v: a task carries %s, which would change what it may write", socketBind, refused)
			}
		}
	}
}

// TestATaskHoldsNoPortWhereSystemdEnforcesIt (R4b, d): where systemd enforces
// SocketBindDeny= (its BPF framework on the unified hierarchy) a task's
// service may bind no port at all; where it does not, the line is not written
// (systemd would accept it and enforce nothing) and the gap says so.
func TestATaskHoldsNoPortWhereSystemdEnforcesIt(t *testing.T) {
	on, err := ServiceText(r4bTaskUnit(true))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(on, "\nSocketBindDeny=any\n") != 1 || strings.Contains(on, "SocketBindAllow=") {
		t.Fatalf("enforced: the task must deny every port and allow none:\n%s", on)
	}
	off, err := ServiceText(r4bTaskUnit(false))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(off, "SocketBind") {
		t.Fatalf("not enforced: no SocketBind line is written:\n%s", off)
	}
	for _, c := range []struct {
		caps sitesandbox.Caps
		want bool
	}{
		{sitesandbox.Caps{SystemdVersion: 257, BPFFramework: true, CgroupV2: true}, true},
		{sitesandbox.Caps{SystemdVersion: 255, BPFFramework: false, CgroupV2: true}, false},
		{sitesandbox.Caps{SystemdVersion: 257, BPFFramework: true, CgroupV2: false}, false},
	} {
		if c.caps.SocketBindEnforced() != c.want {
			t.Errorf("%+v: SocketBindEnforced = %v", c.caps, !c.want)
		}
	}
}

// TestATasksDescriptionNamesNoDomain (R4b, f): systemd shows a unit's
// description to every local account, so a task's service and timer name the
// site's number, never its domain, in their one Description= line.
func TestATasksDescriptionNamesNoDomain(t *testing.T) {
	u := r4bTaskUnit(true)
	service, err := ServiceText(u)
	if err != nil {
		t.Fatal(err)
	}
	timer, err := TimerText(u)
	if err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{"service": service, "timer": timer} {
		for _, line := range strings.Split(text, "\n") {
			if strings.HasPrefix(line, "Description=") && (strings.Contains(line, u.Domain) || !strings.Contains(line, "of site 7")) {
				t.Errorf("%s: %q", name, line)
			}
		}
	}
}
