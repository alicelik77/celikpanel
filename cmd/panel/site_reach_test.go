package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/serviceapps"
	"github.com/alicelik/celikpanel/internal/siteruntime"
	"github.com/alicelik/celikpanel/internal/sitesandbox"
	"github.com/alicelik/celikpanel/internal/transport"
)

func resetPanelReach(t *testing.T) {
	t.Helper()
	panelReach.mu.Lock()
	panelReach.state, panelReach.changed, panelReach.stepDone = nil, false, false
	panelReach.mu.Unlock()
	t.Cleanup(func() {
		panelReach.mu.Lock()
		panelReach.state, panelReach.changed, panelReach.stepDone = nil, false, false
		panelReach.mu.Unlock()
	})
}

// TestReachRecordsFromTheDatabase: every site with its recorded port, and
// the local database engines' ports only (another server's are not this
// server's).
func TestReachRecordsFromTheDatabase(t *testing.T) {
	panel, _, _, userID := newServiceStateAtomicPanel(t)
	seedNodeSite(t, panel, userID, "site")
	for _, statement := range []string{
		`INSERT INTO database_servers (subscription_id, type_id, name, host, port) VALUES (9101, (SELECT id FROM database_server_types WHERE name = 'mariadb'), 'M', 'localhost', 3306)`,
		`INSERT INTO database_servers (subscription_id, type_id, name, host, port) VALUES (9101, (SELECT id FROM database_server_types WHERE name = 'postgresql'), 'P', '127.0.0.1', 5433)`,
		`INSERT INTO database_servers (subscription_id, type_id, name, host, port) VALUES (9101, (SELECT id FROM database_server_types WHERE name = 'mariadb'), 'R', 'db.example.net', 3307)`,
	} {
		if _, err := panel.db.GetDB().Exec(statement); err != nil {
			t.Fatal(err)
		}
	}
	req, err := panel.reachRecords(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var found *transport.ReachSiteRecord
	for i := range req.Sites {
		if req.Sites[i].Domain == "app.example" {
			found = &req.Sites[i]
		}
	}
	if found == nil || found.DomainID != 9102 || found.SubscriptionID != 9101 || len(found.Ports) != 1 || found.Ports[0] != 3001 {
		t.Fatalf("sites: %+v", req.Sites)
	}
	sort.Ints(req.DatabasePorts)
	if len(req.DatabasePorts) != 2 || req.DatabasePorts[0] != 3306 || req.DatabasePorts[1] != 5433 {
		t.Fatalf("database ports: %v", req.DatabasePorts)
	}
}

// TestReachProblems: each state has its line, who acts and the action.
func TestReachProblems(t *testing.T) {
	cases := []struct {
		state transport.ReachState
		kinds []string
	}{
		{transport.ReachState{State: transport.ReachInPlace}, nil},
		{transport.ReachState{State: transport.ReachNotInstalled}, nil}, // the step has not run yet: nothing to act on
		{transport.ReachState{State: transport.ReachNotInstalled, LoadError: "reach.nft:3: Error: x"}, []string{"reach_not_installed"}},
		{transport.ReachState{State: transport.ReachMissing}, []string{"reach_missing"}},
		{transport.ReachState{State: transport.ReachNotLoadable, LoadError: "Error: x", FilePath: "/usr/lib/celikpanel-sandbox/reach.nft"}, []string{"reach_not_loadable"}},
		{transport.ReachState{State: transport.ReachTurnedOff}, []string{"reach_turned_off"}},
		{transport.ReachState{State: transport.ReachInPlace, FileKept: true, PendingPath: "/p"}, []string{"reach_file_changed"}},
		{transport.ReachState{State: transport.ReachInPlace, OwnerError: "allow.nft:1: Error: y", OwnerFile: "/etc/celikpanel-reach/allow.nft"}, []string{"reach_owner_file_broken"}},
		{transport.ReachState{State: transport.ReachInPlace, Unresolved: []string{"a.test", "b.test"}}, []string{"reach_entry_failed", "reach_entry_failed"}},
		{transport.ReachState{State: transport.ReachUnsupported}, nil},
	}
	actors := map[string]string{
		"reach_not_installed": "administrator", "reach_missing": "server_owner", "reach_not_loadable": "server_owner",
		"reach_turned_off": "server_owner", "reach_file_changed": "server_owner", "reach_owner_file_broken": "server_owner",
		"reach_entry_failed": "administrator",
	}
	for _, c := range cases {
		state := c.state
		got := reachProblems(&state)
		if len(got) != len(c.kinds) {
			t.Fatalf("%+v: %+v", c.state, got)
		}
		keys := map[string]bool{}
		for i, problem := range got {
			if problem.Kind != c.kinds[i] || problem.Actor != actors[problem.Kind] || keys[problem.Key] {
				t.Fatalf("%+v: %+v", c.state, problem)
			}
			keys[problem.Key] = true
			if problem.Kind == "reach_turned_off" {
				if problem.Action.Kind != "open" {
					t.Fatal("Try again cannot undo the owner's choice")
				}
			} else if problem.Action.Kind != "retry_reach" {
				t.Fatalf("%s has no Try again", problem.Kind)
			}
		}
	}
	if reachProblems(nil) != nil {
		t.Fatal("no state, no line")
	}
}

// TestReachProblemsHaveWordsAndOrder: every kind is ordered and has its
// alert words in both languages.
func TestReachProblemsHaveWordsAndOrder(t *testing.T) {
	fallbackEN, fallbackTR := alertLine(pendingAlertMail{kind: "no_such_kind"})
	for _, kind := range []string{"reach_not_installed", "reach_missing", "reach_not_loadable", "reach_turned_off", "reach_file_changed", "reach_owner_file_broken", "reach_entry_failed"} {
		if _, ok := problemKindOrder[kind]; !ok {
			t.Fatalf("%s has no place in the order", kind)
		}
		en, tr := alertLine(pendingAlertMail{kind: kind, subject: "x", name: "y"})
		if en == fallbackEN || tr == fallbackTR || en == "" || tr == "" {
			t.Fatalf("%s has no words", kind)
		}
	}
}

// TestReachSyncKeepsTheAnswer: the step's answer is kept; a failed call
// asks for the sync again.
func TestReachSyncKeepsTheAnswer(t *testing.T) {
	resetPanelReach(t)
	saved := syncReachThroughAgent
	t.Cleanup(func() { syncReachThroughAgent = saved })
	var install []bool
	syncReachThroughAgent = func(_ *Panel, _ context.Context, in bool) (*transport.ReachState, error) {
		install = append(install, in)
		return &transport.ReachState{State: transport.ReachMissing, CheckedAt: "2026-12-02T20:00:00Z"}, nil
	}
	markReachChanged()
	if done, state := (&Panel{}).reachSyncHeld(context.Background(), true); !done || state == nil || state.State != transport.ReachMissing {
		t.Fatal("an answer is a done step, with its own state")
	}
	if state := panelReach.current(); state == nil || state.State != transport.ReachMissing || panelReach.changed {
		t.Fatalf("kept %+v, changed %v", state, panelReach.changed)
	}
	syncReachThroughAgent = func(*Panel, context.Context, bool) (*transport.ReachState, error) {
		return nil, errors.New("the agent did not answer")
	}
	if done, _ := (&Panel{}).reachSyncHeld(context.Background(), false); done || !panelReach.changed {
		t.Fatal("a sync that did not run is asked for again")
	}
	if len(install) != 1 || !install[0] {
		t.Fatalf("install: %v", install)
	}
	// An older answer never replaces a newer one.
	panelReach.keep(&transport.ReachState{State: transport.ReachInPlace, CheckedAt: "2026-12-02T19:00:00Z"})
	if panelReach.current().State != transport.ReachMissing {
		t.Fatal("an older answer replaced the newer one")
	}
}

// TestSiteReachCard: the owner's entries of the site's own account and of
// every site, read-only.
func TestSiteReachCard(t *testing.T) {
	resetPanelReach(t)
	if siteReachCard("app.example") != nil {
		t.Fatal("nothing known yet")
	}
	panelReach.keep(&transport.ReachState{State: transport.ReachInPlace, OwnerFile: "/etc/celikpanel-reach/allow.nft", OwnerAny: []string{"9300"},
		OwnerAllow: []transport.ReachOwnerEntry{{Account: "app_example", UID: 1012, Ports: []int{9201, 9200}}, {Account: "other_test", UID: 1013, Ports: []int{9400}}}})
	card := siteReachCard("App.Example")
	if card == nil || len(card.OwnerPorts) != 2 || card.OwnerPorts[0] != 9200 || len(card.OwnerAny) != 1 || card.OwnerFile == "" {
		t.Fatalf("%+v", card)
	}
}

// TestReachAllocatorsSkipHeldPorts (review A-B2 point 3, A-S6): the three
// allocators never give a port a listener of any account holds now or the
// Agent's record gives to a site; with no answer they fall back to the
// records alone (the Agent still refuses a held port before the start).
func TestReachAllocatorsSkipHeldPorts(t *testing.T) {
	panel, _, _, _ := newServiceStateAtomicPanel(t)
	saved := reachHeldPorts
	t.Cleanup(func() { reachHeldPorts = saved })
	reachHeldPorts = func(context.Context) map[int]bool {
		return map[int]bool{sitesandbox.NodeAssignMin: true, serviceapps.PortMin + 1: true, siteruntime.PortMin: true}
	}
	ctx := context.Background()
	if port, err := panel.allocateAppPort(ctx); err != nil || port != sitesandbox.NodeAssignMin+1 {
		t.Fatalf("site port %d %v", port, err)
	}
	if port, aux, err := allocateServiceAppPorts(ctx, panel.db.GetDB()); err != nil || port != serviceapps.PortMin+2 || aux != serviceapps.PortMin+3 {
		t.Fatalf("service app ports %d %d %v", port, aux, err)
	}
	if port, err := allocateRuntimeAppPort(ctx, panel.db.GetDB()); err != nil || port != siteruntime.PortMin+1 {
		t.Fatalf("runtime port %d %v", port, err)
	}
	reachHeldPorts = func(context.Context) map[int]bool { return nil }
	if port, err := panel.allocateAppPort(ctx); err != nil || port != sitesandbox.NodeAssignMin {
		t.Fatalf("no answer: %d %v", port, err)
	}
}

// TestReachControlRequestsCarryThePort (fix round, decision D-1): every
// start or restart the Panel sends - a Node.js site's, a service app's, a
// runtime app's - carries the program's account and port from the records,
// so the Agent puts its reach entry in place before the program starts. The
// requests are made only by the three helpers (a new literal fails here).
func TestReachControlRequestsCarryThePort(t *testing.T) {
	panel, _, _, userID := newServiceStateAtomicPanel(t)
	seedNodeSite(t, panel, userID, "site")
	control := panel.appControlRequest(context.Background(), 9103, "start")
	if control.RunAsUser != "app_example" || control.Port != 3001 || control.SiteID != 9103 {
		t.Fatalf("Node.js start: %+v", control)
	}
	if stop := panel.appControlRequest(context.Background(), 9103, "stop"); stop.Port != 0 || stop.RunAsUser != "" {
		t.Fatalf("a stop needs no entry: %+v", stop)
	}
	if rt := (runtimeApp{ID: 12, Port: 30010}).control("restart"); rt.Port != 30010 || rt.Action != "restart" || rt.Target.AppID != 12 {
		t.Fatalf("runtime app: %+v", rt)
	}
	if svc := (serviceAppInstall{ID: 5, Port: 21000, AuxPort: 21001}).control("start"); svc.Port != 21000 || svc.AuxPort != 21001 || svc.Target.InstallID != 5 {
		t.Fatalf("service app: %+v", svc)
	}
	helpers := map[string]string{
		"transport.RuntimeAppControlRequest{":                "runtime_apps_model.go",
		"transport.ServiceAppControlRequest{":                "service_apps_model.go",
		"transport.AppControlRequest{SiteID: siteID, Action": "site_reach.go",
	}
	for name, text := range readPanelSources(t) {
		for literal, home := range helpers {
			if strings.Count(text, literal) > 0 && name != home {
				t.Errorf("%s makes %s itself: a start must carry the program's port (decision D-1)", name, literal)
			}
		}
	}
}

func readPanelSources(t *testing.T) map[string]string {
	t.Helper()
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		raw, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		out[name] = string(raw)
	}
	return out
}

// TestReachRecordChangesAskForTheSync: every place that changes the records
// the table is made from asks for the sync (a new place without it fails
// here).
func TestReachRecordChangesAskForTheSync(t *testing.T) {
	changes := []string{
		"DELETE FROM service_app_installs", "DELETE FROM runtime_apps", "INSERT INTO database_servers",
		"INSERT OR IGNORE INTO database_servers", "UPDATE database_servers SET port", "SET project_type = ?, app_port = ?",
		`"Agent.DeleteSite"`,
		// A new site (review A-S1): its account joins the table at once.
		"orchestrator.CreateSite(",
	}
	for name, text := range readPanelSources(t) {
		for _, change := range changes {
			if strings.Contains(text, change) && name != "agent_rpc_policy.go" && !strings.Contains(text, "markReachChanged()") {
				t.Errorf("%s changes the reach records (%s) without markReachChanged", name, change)
			}
		}
	}
}

// TestReachPortsOnlyGivenByKnownPaths: a program's port is given only by
// these paths; each sends it to the Agent's start path, which writes its
// reach entry before the program starts (cmd/agent's
// TestReachEveryProgramStartWritesItsEntry). A new path fails here.
func TestReachPortsOnlyGivenByKnownPaths(t *testing.T) {
	known := map[string]string{
		"allocateAppPort(":         "hosting_handlers.go hosting_transition.go",
		"allocateRuntimeAppPort(":  "runtime_apps_handlers.go runtime_apps_model.go",
		"allocateServiceAppPorts(": "service_apps_handlers.go service_apps_model.go",
	}
	for call, files := range known {
		got := []string{}
		for name, text := range readPanelSources(t) {
			if strings.Contains(text, call) {
				got = append(got, name)
			}
		}
		sort.Strings(got)
		if strings.Join(got, " ") != files {
			t.Errorf("%s is called in %v, not only in %s: the new path must give the Agent the port before the program starts", call, got, files)
		}
	}
}
