package main

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// TestTheSiteViewStepsLinesSayWhoActs (R4b, 16 Dec 2026): the site view
// step's answer becomes Problems now lines of one kind, site_view, one line
// per group of reason codes, each with its own actor; a unit restarted with
// the view that does not run is critical (it becomes an alert) and the only
// critical line; a code from a newer Agent is its own plain line. A whole step
// has no line, the Panel's hourly check runs the step again while the answer
// names something, and a read of the address block scope keeps the view's
// answer of that run.
func TestTheSiteViewStepsLinesSayWhoActs(t *testing.T) {
	if got := siteViewProblems(nil, ""); len(got) != 0 {
		t.Fatalf("no answer gave %v", got)
	}
	whole := &transport.SideDoorsSiteView{Written: 3, Already: 2, Restarted: []string{"celikrt-5.service"}}
	if got := siteViewProblems(whole, ""); len(got) != 0 || siteViewDue(whole) {
		t.Fatalf("a whole step gave %v (due %v)", got, siteViewDue(whole))
	}
	view := &transport.SideDoorsSiteView{
		CheckedAt: "2026-12-16T01:00:00.000Z",
		Units: []transport.SideDoorsAddressBlockUnit{
			{Unit: "celikrt-5.service", Reason: transport.SiteViewStartFailed},
			{Unit: "celikapp-7.service", Reason: transport.AddressBlockBusy},
			{Unit: "celikrt-8.service", Reason: transport.SiteViewAccountViewFailed},
			{Unit: "celiksvc-4.service", Reason: transport.SiteViewOwnerChanged},
			{Unit: "celikrt-9.service", Reason: transport.AddressBlockNoHeader},
			{Unit: "celikapp-3.service", Reason: transport.AddressBlockOlder},
			{Unit: "celikrt-10.service", Reason: "from_a_newer_agent"},
		},
		ReloadFailed: "systemctl daemon-reload: exit status 1",
	}
	if !siteViewDue(view) {
		t.Fatal("an answer that names units is not due again")
	}
	raw, err := json.Marshal(transport.SideDoorsState{CheckedAt: "2026-12-15T20:00:00.000Z", SiteView: view})
	if err != nil {
		t.Fatal(err)
	}
	byGroup := map[string]monitoringProblem{}
	for _, line := range sideDoorsProblems(string(raw)) {
		if line.Kind == "site_view" {
			byGroup[line.Reason] = line
		}
	}
	want := map[string]struct{ severity, actor, subject string }{
		"start_failed": {"critical", "administrator", "celikrt-5.service"},
		"waits":        {"warning", "administrator", "celikapp-7.service"},
		"failed":       {"warning", "administrator", "celikrt-8.service, systemctl daemon-reload"},
		"owner":        {"warning", "server_owner", "celiksvc-4.service, celikrt-9.service"},
		"older":        {"warning", "administrator", "celikapp-3.service"},
		"unknown":      {"warning", "administrator", "celikrt-10.service"},
	}
	if len(byGroup) != len(want) {
		t.Fatalf("lines %v, want one per group %v", byGroup, want)
	}
	for group, w := range want {
		line, ok := byGroup[group]
		if !ok {
			t.Fatalf("no line for %s", group)
		}
		if line.Severity != w.severity || line.Actor != w.actor || line.Subject != w.subject || line.Key != "site_view:"+group {
			t.Fatalf("%s: %+v, want %+v", group, line, w)
		}
		if line.ObservedAt != view.CheckedAt || line.Action.To != "/monitoring" {
			t.Fatalf("%s: observed %q action %+v", group, line.ObservedAt, line.Action)
		}
		if strings.Contains(line.Subject, "exit status") {
			t.Fatalf("%s carries the Agent's English detail: %q", group, line.Subject)
		}
	}
	if _, ok := problemKindOrder["site_view"]; !ok {
		t.Fatal("the kind has no place in the list")
	}
	// The critical line is an alert with its own sentence in both languages.
	en, tr := alertLine(pendingAlertMail{kind: "site_view", severity: "critical", subject: "celikrt-5.service"})
	generic, _ := alertLine(pendingAlertMail{kind: "no_such_kind"})
	if en == generic || !strings.Contains(en, "celikrt-5.service") || !strings.Contains(tr, "celikrt-5.service") || !strings.Contains(tr, "çalışmıyor") {
		t.Fatalf("the alert line: %q / %q", en, tr)
	}
	// The run that did not happen is due again and is one line.
	run := &transport.SideDoorsSiteView{Run: transport.AddressBlockUpdateRunning}
	if lines := siteViewProblems(run, "2026-12-16T02:00:00.000Z"); !siteViewDue(run) || len(lines) != 1 || lines[0].Reason != "waits" || lines[0].Value != 1 {
		t.Fatalf("a run that waits: due %v lines %+v", siteViewDue(run), lines)
	}
	// R4b correction round: units a later check must look at (restarted and
	// not yet seen running, still starting, owed a restart) keep the hourly
	// check coming, and are no Problems now line (nobody acts).
	pending := &transport.SideDoorsSiteView{Written: 1, Pending: []string{"celikrt-5.service"}}
	if lines := siteViewProblems(pending, ""); !siteViewDue(pending) || len(lines) != 0 {
		t.Fatalf("units to look at again: due %v lines %+v", siteViewDue(pending), lines)
	}
	// A site whose tasks could not be written again is a "failed" line, the
	// administrator's, and keeps the hourly check coming.
	tasks := &transport.SideDoorsSiteView{Units: []transport.SideDoorsAddressBlockUnit{{Unit: "celikcron-7-*", Reason: transport.SiteViewAccountViewFailed}}}
	if lines := siteViewProblems(tasks, ""); !siteViewDue(tasks) || len(lines) != 1 || lines[0].Reason != "failed" || lines[0].Actor != "administrator" || lines[0].Subject != "celikcron-7-*" {
		t.Fatalf("a site's tasks not written again: due %v lines %+v", siteViewDue(tasks), lines)
	}
	// The hourly scope replaces the view's answer and keeps the rest.
	merged := mergeSideDoorsState(
		transport.SideDoorsState{CheckedAt: "2026-12-15T20:00:00.000Z", SiteView: view},
		transport.SideDoorsState{Scope: transport.SideDoorsScopeAddressBlock, CheckedAt: "2026-12-16T03:00:00.000Z", SiteView: whole},
	)
	if merged.SiteView != whole {
		t.Fatalf("the hourly scope kept the earlier answer: %+v", merged.SiteView)
	}
}

// TestARootThatIsNotItsOwnMountIsTheAdministratorsLine (R4c, 17 December
// 2026): a root below which sites' folders are bound that the Agent could not
// make a mount point of its own in a group of its own, or below which binds
// stay hidden, becomes one warning line of the administrator's, naming the
// roots; the hourly check runs again while it is named; a whole answer
// without it has no line.
func TestARootThatIsNotItsOwnMountIsTheAdministratorsLine(t *testing.T) {
	view := &transport.SideDoorsSiteView{Written: 1, MountTable: []string{"/run/celikpanel-sandbox", "/run/celikpanel-ftp"}}
	if !siteViewDue(view) {
		t.Fatal("a root that is not its own mount must bring the hourly check back")
	}
	got := siteViewProblems(view, "2026-12-17T01:00:00Z")
	if len(got) != 1 {
		t.Fatalf("lines %+v", got)
	}
	p := got[0]
	if p.Key != "site_view:mount_table" || p.Kind != "site_view" || p.Reason != "mount_table" || p.Severity != "warning" ||
		p.Actor != "administrator" || p.Subject != "/run/celikpanel-sandbox, /run/celikpanel-ftp" || p.Value != 2 {
		t.Fatalf("line %+v", p)
	}
	view.MountTable = nil
	if siteViewDue(view) || len(siteViewProblems(view, "")) != 0 {
		t.Fatal("a whole answer must have no line")
	}
}

// TestTheAccountFileRepairsLinesSayWhoActs (R7 second fix round): the
// Agent's net finding a mount on the server's own account files is one
// critical line first: put right, the administrator's; not put right, the
// server owner's; each becomes an alert with its own words. A unit whose
// repair kept failing is the administrator's warning. Either keeps the
// hourly check running.
func TestTheAccountFileRepairsLinesSayWhoActs(t *testing.T) {
	for _, c := range []struct {
		putRight      bool
		group, actor  string
		alertEN, word string
	}{
		{true, "server_files_put_right", "administrator", "took it off at once", "hemen kaldırdı"},
		{false, "server_files_covered", "server_owner", "could not take off", "kaldıramadığı"},
	} {
		view := &transport.SideDoorsSiteView{
			ServerAccountFiles: &transport.SideDoorsServerAccountFiles{At: "2026-12-17T16:00:00Z", Files: []string{"/etc/passwd", "/etc/group"}, PutRight: c.putRight},
			Units:              []transport.SideDoorsAddressBlockUnit{{Unit: "celikapp-7.service", Reason: transport.SiteViewAccountViewRepairFailed}},
		}
		if !siteViewDue(view) || !siteViewDue(&transport.SideDoorsSiteView{ServerAccountFiles: view.ServerAccountFiles}) {
			t.Fatal("the hourly check would not run the step again")
		}
		lines := siteViewProblems(view, "")
		if len(lines) != 2 {
			t.Fatalf("lines = %+v", lines)
		}
		first := lines[0]
		if first.Reason != c.group || first.Name != c.group || first.Severity != "critical" || first.Actor != c.actor || first.Subject != "/etc/passwd, /etc/group" || first.Since != "2026-12-17T16:00:00Z" {
			t.Fatalf("the net's line = %+v", first)
		}
		if second := lines[1]; second.Reason != "repair_failed" || second.Severity != "warning" || second.Actor != "administrator" || second.Subject != "celikapp-7.service" {
			t.Fatalf("the repair's line = %+v", second)
		}
		en, tr := alertLine(pendingAlertMail{kind: "site_view", name: c.group, subject: first.Subject})
		if !strings.Contains(en, c.alertEN) || !strings.Contains(tr, c.word) || !strings.Contains(en, "/etc/passwd") {
			t.Fatalf("the alert says %q / %q", en, tr)
		}
	}
}
