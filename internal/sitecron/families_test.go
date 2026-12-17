package sitecron

import (
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/sitesandbox"
)

// (R4c10) A task's unit and the run-as-site step's filter read one list of
// address families (sitesandbox.TaskAddressFamilies): the unit's one
// RestrictAddressFamilies= line is that list, so the two cannot differ.
func TestTheTaskAndTheStepShareOneFamilyList(t *testing.T) {
	u := Unit{SiteID: 7, N: 3, TaskID: "0123456789abcdef", Domain: "shop.example.test", Account: "shop_example_test", Group: "shop_example_test",
		Home: "/var/www/celikpanel/sites/shop.example.test", Shell: "/bin/sh", Line: 4,
		Spec: Spec{Calendars: []string{"*-*-01 12:00:00"}}, SliceFile: "/etc/systemd/system/celiksite_7.slice"}
	service, err := ServiceText(u)
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	for _, line := range strings.Split(service, "\n") {
		if strings.HasPrefix(line, "RestrictAddressFamilies=") {
			lines = append(lines, line)
		}
	}
	if len(lines) != 1 || lines[0] != "RestrictAddressFamilies="+sitesandbox.TaskAddressFamilies {
		t.Fatalf("the task's family lines %q, the step's list %q", lines, sitesandbox.TaskAddressFamilies)
	}
}
