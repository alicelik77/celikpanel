package sitesandbox

import (
	"strings"
	"testing"
)

// Part D of the database tool's join (docs/DBMANAGER-JOIN-DESIGN.md, 11
// December 2026): the guard re-adds the tool's running instances, only from
// their own slice, after an "nft flush ruleset" or a reload of the table.

// guardToolSystemctl is a fake systemctl for the guard: list-units answers
// the units given, ExecStartPre names the main helper's egress-add for each,
// and ControlGroup answers places[unit].
func guardToolSystemctl(units []string, places map[string]string) string {
	var b strings.Builder
	b.WriteString("case \"$1\" in\nlist-units)\n")
	for _, u := range units {
		b.WriteString("\tprintf '%s\\n' '" + u + " loaded active running x'\n")
	}
	b.WriteString("\texit 0 ;;\nshow)\n\tcase \"$3:$4\" in\n")
	b.WriteString("\t\tExecStartPre:*) echo \"{ path=" + HelperPath + " ; argv[]=" + HelperPath + " egress-add --unit=$4 ; ignore_errors=no }\"; exit 0 ;;\n")
	for unit, place := range places {
		b.WriteString("\t\t'ControlGroup:" + unit + "') echo '" + place + "'; exit 0 ;;\n")
	}
	b.WriteString("\tesac ;;\nesac\nexit 0\n")
	return b.String()
}

// TestEgressGuardTakesTheToolsInstancesOnlyFromTheirSlice: an instance in its
// own slice is added with its "@" in the quoted element; an instance anywhere
// else (the system slice, a site's slice, deeper) is named in the journal,
// left out and fails the run; names that only look like an instance are
// ignored; and a site's unit in the tool's slice is not added.
func TestEgressGuardTakesTheToolsInstancesOnlyFromTheirSlice(t *testing.T) {
	units := []string{
		"celikpanel-dbmanager@7.service",
		"celikpanel-dbmanager@9999999999999999.service",
		"celikpanel-dbmanager@8.service",
		"celikpanel-dbmanager@9.service",
		"celikpanel-dbmanager@10.service",
		"celikpanel-dbmanager@07.service",
		"celikpanel-dbmanager@7x.service",
		"celikpanel-dbmanager@10000000000000000.service",
		"celikpanel-dbmanager-http@7.service",
		"celikrt-5.service",
	}
	places := map[string]string{
		"celikpanel-dbmanager@7.service":                 "/celikpanel_dbmanager.slice/celikpanel-dbmanager@7.service",
		"celikpanel-dbmanager@9999999999999999.service":  "/celikpanel_dbmanager.slice/celikpanel-dbmanager@9999999999999999.service",
		"celikpanel-dbmanager@8.service":                 "/system.slice/celikpanel-dbmanager@8.service",
		"celikpanel-dbmanager@9.service":                 "/celiksite_5.slice/celikpanel-dbmanager@9.service",
		"celikpanel-dbmanager@10.service":                "/celikpanel_dbmanager.slice/celikpanel-dbmanager@10.service/sub",
		"celikpanel-dbmanager@07.service":                "/celikpanel_dbmanager.slice/celikpanel-dbmanager@07.service",
		"celikpanel-dbmanager@7x.service":                "/celikpanel_dbmanager.slice/celikpanel-dbmanager@7x.service",
		"celikpanel-dbmanager@10000000000000000.service": "/celikpanel_dbmanager.slice/celikpanel-dbmanager@10000000000000000.service",
		"celikpanel-dbmanager-http@7.service":            "/celikpanel_dbmanager.slice/celikpanel-dbmanager-http@7.service",
		"celikrt-5.service":                              "/celikpanel_dbmanager.slice/celikrt-5.service",
	}
	err, out, added := runGuard(t, guardToolSystemctl(units, places), "")
	for _, want := range []string{
		`add element inet celikpanel_egress smtp_blocked { "celikpanel_dbmanager.slice/celikpanel-dbmanager@7.service" }`,
		`add element inet celikpanel_egress smtp_blocked { "celikpanel_dbmanager.slice/celikpanel-dbmanager@9999999999999999.service" }`,
	} {
		if !strings.Contains(added, want) {
			t.Fatalf("an instance in its own slice was left out: %s\n%s\n%s", want, added, out)
		}
	}
	if strings.Count(added, "add element") != 2 {
		t.Fatalf("more than the two instances were added:\n%s", added)
	}
	for _, want := range []string{
		"celikpanel-egress: celikpanel-dbmanager@8.service runs in /system.slice/celikpanel-dbmanager@8.service, not /celikpanel_dbmanager.slice/celikpanel-dbmanager@8.service; it is not blocked",
		"celikpanel-egress: celikpanel-dbmanager@9.service runs in /celiksite_5.slice/celikpanel-dbmanager@9.service, not /celikpanel_dbmanager.slice/celikpanel-dbmanager@9.service; it is not blocked",
		"celikpanel-egress: celikpanel-dbmanager@10.service runs in /celikpanel_dbmanager.slice/celikpanel-dbmanager@10.service/sub, not /celikpanel_dbmanager.slice/celikpanel-dbmanager@10.service; it is not blocked",
		"celikpanel-egress: celikrt-5.service runs in /celikpanel_dbmanager.slice/celikrt-5.service, not /system.slice/celikrt-5.service or its site's slice; it is not blocked",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("the journal lacks %q:\n%s", want, out)
		}
	}
	for _, ignored := range []string{"@07.", "@7x.", "@10000000000000000.", "dbmanager-http@"} {
		if strings.Contains(out, ignored) || strings.Contains(added, ignored) {
			t.Fatalf("a look-alike name %q was taken:\n%s\n%s", ignored, out, added)
		}
	}
	if err == nil {
		t.Fatal("an instance outside its slice did not fail the run")
	}
}

// TestEgressGuardSkipsAnInstanceWithoutTheHelper: an instance whose template
// has no helper line (MariaDB only, or a server without the block) is not
// added; one whose line cannot be read is, as every other unit.
func TestEgressGuardSkipsAnInstanceWithoutTheHelper(t *testing.T) {
	systemctl := `case "$1" in
list-units) printf '%s\n' 'celikpanel-dbmanager@7.service loaded active running x' 'celikpanel-dbmanager@8.service loaded active running x'; exit 0 ;;
show)
	case "$3:$4" in
		ExecStartPre:celikpanel-dbmanager@7.service) echo ''; exit 0 ;;
		ExecStartPre:celikpanel-dbmanager@8.service) exit 1 ;;
		ControlGroup:*) echo "/celikpanel_dbmanager.slice/$4"; exit 0 ;;
	esac ;;
esac
exit 0
`
	err, out, added := runGuard(t, systemctl, "")
	if err != nil {
		t.Fatalf("guard: %v\n%s", err, out)
	}
	if strings.Contains(added, "@7.service") {
		t.Fatalf("an instance without the helper line was added:\n%s", added)
	}
	if !strings.Contains(added, `{ "celikpanel_dbmanager.slice/celikpanel-dbmanager@8.service" }`) {
		t.Fatalf("an instance whose helper line could not be read was left out:\n%s\n%s", added, out)
	}
}

// TestEgressGuardListsTheToolsInstances: the guard asks systemd for the
// tool's running instances beside the sites' units.
func TestEgressGuardListsTheToolsInstances(t *testing.T) {
	text := EgressGuardScriptText()
	if !strings.Contains(text, `'celikcron-*.service' 'celikpanel-dbmanager@*.service'); then`) {
		t.Fatal("the guard does not list the tool's instances")
	}
	if !strings.Contains(text, `if [ "$cgroup" != "/celikpanel_dbmanager.slice/$unit" ]; then`) {
		t.Fatal("the guard does not hold the instance to its own slice")
	}
}
