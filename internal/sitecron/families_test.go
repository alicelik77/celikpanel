package sitecron

import (
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/sitesandbox"
)

// (R4c10, R4c12) A task's unit and the run-as-site step's filter read one list
// of address families (sitesandbox.TaskAddressFamilies) and one call form
// (sitesandbox.TaskSystemCallArchitectures): the unit's one
// RestrictAddressFamilies= line is that list and its one
// SystemCallArchitectures= line that form, so the two cannot differ.
func TestTheTaskAndTheStepShareOneFamilyList(t *testing.T) {
	u := Unit{SiteID: 7, N: 3, TaskID: "0123456789abcdef", Domain: "shop.example.test", Account: "shop_example_test", Group: "shop_example_test",
		Home: "/var/www/celikpanel/sites/shop.example.test", Shell: "/bin/sh", Line: 4,
		Spec: Spec{Calendars: []string{"*-*-01 12:00:00"}}, SliceFile: "/etc/systemd/system/celiksite_7.slice"}
	for _, socketBind := range []bool{false, true} {
		u.SocketBind = socketBind
		service, err := ServiceText(u)
		if err != nil {
			t.Fatal(err)
		}
		for name, want := range map[string]string{
			"RestrictAddressFamilies": sitesandbox.TaskAddressFamilies,
			"SystemCallArchitectures": sitesandbox.TaskSystemCallArchitectures,
			// R5a: no io_uring, the one call filter line of a task, and its
			// answer; written out here (the step refuses the same names).
			"SystemCallFilter":      "~io_uring_setup io_uring_enter io_uring_register",
			"SystemCallErrorNumber": "EPERM",
		} {
			var lines []string
			for _, line := range strings.Split(service, "\n") {
				if strings.HasPrefix(line, name+"=") {
					lines = append(lines, line)
				}
			}
			if len(lines) != 1 || lines[0] != name+"="+want {
				t.Fatalf("the task's %s lines %q, the step's value %q", name, lines, want)
			}
		}
	}
	// The step builds its filter for this value only (sandboxbind refuses
	// any other); written out here, so a change of the constant is seen.
	if sitesandbox.TaskSystemCallArchitectures != "native" {
		t.Fatalf("a task's call form %q: the run-as-site step has a filter for native only", sitesandbox.TaskSystemCallArchitectures)
	}
	if sitesandbox.NoIOURingLine != "SystemCallFilter=~"+sitesandbox.NoIOURingCalls || sitesandbox.DeniedCallErrorNumber != "EPERM" {
		t.Fatalf("the task's io_uring line is not the step's list: %q %q", sitesandbox.NoIOURingLine, sitesandbox.DeniedCallErrorNumber)
	}
}
