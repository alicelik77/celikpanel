package sitecron

import (
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/sitesandbox"
)

// TestATaskHidesTheLoginsFolders (lab fix round, 15 December 2026, P9/F8: a
// site's scheduled task listed its additional logins' closed-in folders and
// the files in them): every task's service, whatever it carries, has exactly
// one InaccessiblePaths= line, the sandbox's line for a task, which ends with
// the logins' folders. Since R4b that line is the one list of every site kind.
func TestATaskHidesTheLoginsFolders(t *testing.T) {
	want := sitesandbox.SiteHiddenPathsLine()
	if !strings.HasSuffix(want, " -"+sitesandbox.LoginJailsHidden) {
		t.Fatalf("the one list does not end with the logins' folders: %q", want)
	}
	got := sitesandbox.TaskDirectives("shop_example_test", false)
	if len(got) != 4 || got[3] != want {
		t.Fatalf("the sandbox's lines for a task: %q", got)
	}
	for _, egress := range []bool{false, true} {
		for _, block := range []bool{false, true} {
			for _, extra := range []bool{false, true} {
				u := Unit{SiteID: 7, N: 3, TaskID: "0123456789abcdef", Domain: "shop.example.test", Account: "shop_example_test",
					Group: "shop_example_test", Home: "/var/www/celikpanel/sites/shop.example.test", Shell: "/bin/sh",
					HasEnv: extra, HasInput: extra, Line: 4, Spec: Spec{Reboot: !extra, Calendars: []string{"*-*-* 12:00:00"}},
					Egress: egress, AddressBlock: block, SliceFile: "/etc/systemd/system/celiksite_7.slice"}
				service, err := ServiceText(u)
				if err != nil {
					t.Fatal(err)
				}
				section := service[strings.Index(service, "\n[Service]\n"):]
				if strings.Count(service, "InaccessiblePaths=") != 1 || !strings.Contains(section, "\n"+want+"\n") {
					t.Errorf("egress=%v block=%v extra=%v: the task does not hide the logins' folders:\n%s", egress, block, extra, service)
				}
			}
		}
	}
}
