package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/serviceapps"
	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/siteruntime"
	"github.com/alicelik/celikpanel/internal/sitesandbox"
	"github.com/alicelik/celikpanel/internal/transport"
)

// TestAppReachRefusalIsACode (R4a fourth fix round, N-M7): a Node.js site's
// Start the Agent refused for its port answers 409 with a code the panel's
// texts translate - "held" with the port when another account holds it,
// never that account's kind or name - and the Agent's English sentence only
// as the message an earlier screen shows (fix round 9: to the administrator
// only). The handler sends it for every reach_entry answer.
func TestAppReachRefusalIsACode(t *testing.T) {
	for _, c := range []struct {
		sandbox      transport.NodeSandboxResult
		reason, port string
	}{
		{transport.NodeSandboxResult{Reason: "reach_entry", Detail: "fixed sentence"}, "", ""},
		{transport.NodeSandboxResult{Reason: "reach_entry", Detail: "port 3010 is in use", Port: 3010, Holder: transport.ReachHolderSite}, "held", "3010"},
		{transport.NodeSandboxResult{Reason: "reach_entry", Detail: "port 3010 is in use", Port: 3010, Holder: transport.ReachHolderRoot}, "held", "3010"},
		{transport.NodeSandboxResult{Reason: "reach_entry", Detail: "x", Port: 3010, Holder: "someone"}, "", ""},
	} {
		// Fix round 9 (lab D3): a person who is not the administrator never
		// reads the holder; the administrator reads its kind (held_admin).
		for _, admin := range []bool{false, true} {
			sandbox := c.sandbox
			rec := httptest.NewRecorder()
			writeAppReachRefusal(rec, transport.AppApplyResponse{Error: sandbox.Detail, Sandbox: &sandbox}, admin)
			var body apiErrorBody
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			reason, holder, english := c.reason, "", ""
			if admin && c.reason == "held" {
				reason, holder = "held_admin", sandbox.Holder
			}
			// The Agent's English (it may name the holder) is the administrator's only.
			if admin {
				english = sandbox.Detail
			}
			if rec.Code != http.StatusConflict || body.Code != "APP_REACH_ENTRY" || body.Reason != reason || body.Vars["port"] != c.port ||
				body.Vars["holder"] != holder || body.Error != english {
				t.Fatalf("%+v admin %v: %d %+v", c.sandbox, admin, rec.Code, body)
			}
			if !admin && (body.Vars["holder"] != "" || strings.HasPrefix(body.Reason, "held_")) {
				t.Fatalf("the answer names the holder: %+v", body)
			}
		}
	}
	source, err := os.ReadFile("hosting_handlers.go")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(source), "if resp.Sandbox != nil && resp.Sandbox.Reason == \"reach_entry\" {\n\t\t\twriteAppReachRefusal(w, resp, callerIsAdministrator(r))\n\t\t\treturn\n\t\t}\n\t\tif resp.Error != \"\" {") {
		t.Fatal("the Start handler does not answer a refused port with its code before the Agent's words")
	}
}

func resetPanelReach(t *testing.T) {
	t.Helper()
	panelReach.mu.Lock()
	panelReach.state, panelReach.changed, panelReach.stepEnded, panelReach.gaveUp, panelReach.loadError, panelReach.noStep = nil, false, false, false, "", false
	panelReach.mu.Unlock()
	t.Cleanup(func() {
		panelReach.mu.Lock()
		panelReach.state, panelReach.changed, panelReach.stepEnded, panelReach.gaveUp, panelReach.loadError, panelReach.noStep = nil, false, false, false, "", false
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
		{transport.ReachState{State: transport.ReachMissing, GuardOff: "disabled"}, []string{"reach_missing"}},
		{transport.ReachState{State: transport.ReachNotLoadable, LoadError: "Error: x", FilePath: "/usr/lib/celikpanel-sandbox/reach.nft"}, []string{"reach_not_loadable"}},
		{transport.ReachState{State: transport.ReachTurnedOff, OffReason: transport.ReachOffDisabled}, []string{"reach_turned_off"}},
		{transport.ReachState{State: transport.ReachTurnedOff, OffReason: transport.ReachOffUnitRemoved}, []string{"reach_turned_off"}},
		{transport.ReachState{State: transport.ReachOffLoaded, OffReason: transport.ReachOffDisabled}, []string{"reach_off_loaded"}},
		{transport.ReachState{State: transport.ReachTurnedOff, OffReason: transport.ReachOffMasked, Masked: []string{"celikpanel-reach.service", "celikpanel-reach-guard.timer"}}, []string{"reach_turned_off"}},
		{transport.ReachState{State: transport.ReachOffLoaded, OffReason: transport.ReachOffMasked, Masked: []string{"celikpanel-reach-guard.timer"}}, []string{"reach_off_loaded"}},
		{transport.ReachState{State: transport.ReachInPlace, FileKept: true, PendingPath: "/p"}, []string{"reach_file_changed"}},
		{transport.ReachState{State: transport.ReachInPlace, FileKept: true, KeptSetsMissing: "Error: No such file or directory"}, []string{"reach_file_changed", "reach_kept_sets_missing"}},
		{transport.ReachState{State: transport.ReachInPlace, OwnerError: "allow.nft:1: Error: y", OwnerFile: "/etc/celikpanel-reach/allow.nft"}, []string{"reach_owner_file_broken"}},
		{transport.ReachState{State: transport.ReachInPlace, Unresolved: []string{"a.test", "b.test"}}, []string{"reach_entry_failed", "reach_entry_failed"}},
		// Third fix round (N-S2): a member without its ports is its own kind.
		{transport.ReachState{State: transport.ReachInPlace, Unresolved: []string{"a.test"}, Unproven: []transport.ReachUnproven{{Domain: "shop.test", Account: "shop_test", Detail: "its home is not the site's"}}}, []string{"reach_entry_failed", "reach_ports_unproven"}},
		{transport.ReachState{State: transport.ReachInPlace, LastRefused: &transport.ReachRefusedStart{Account: "shop_test", UID: 1012, Ports: []int{3001, 3002}, Cause: transport.ReachCauseSet}}, []string{"reach_start_refused"}},
		{transport.ReachState{State: transport.ReachInPlace, OwnerAllow: []transport.ReachOwnerEntry{{Account: "shop_test", UID: 1012, Ports: []int{6379}}, {UID: 1040, Ports: []int{6379}}}}, []string{"reach_owner_entry_unused"}},
		// Fix round 7 (review 8A M1): no nft program on this server is the
		// server owner's line, with Try again.
		{transport.ReachState{State: transport.ReachUnsupported}, []string{"reach_unsupported"}},
		// Second boundary review S-1: tcp_syncookies 2 is a line while a
		// table is loaded; with none loaded the missing table says more.
		{transport.ReachState{State: transport.ReachInPlace, SynCookiesAlways: true}, []string{"reach_syncookies_always"}},
		{transport.ReachState{State: transport.ReachOffLoaded, OffReason: transport.ReachOffDisabled, SynCookiesAlways: true}, []string{"reach_off_loaded", "reach_syncookies_always"}},
		{transport.ReachState{State: transport.ReachMissing, SynCookiesAlways: true}, []string{"reach_missing"}},
		// M-6: a stale file is the Panel's sync to ask for, not a line.
		{transport.ReachState{State: transport.ReachInPlace, RenderStale: true}, nil},
		// S-6: a start below 1024 is the server owner's line; 1024 or a
		// setting that could not be read is none.
		{transport.ReachState{State: transport.ReachInPlace, UnprivilegedKnown: true, UnprivilegedStart: 80}, []string{"reach_low_port_start"}},
		{transport.ReachState{State: transport.ReachInPlace, UnprivilegedKnown: true, UnprivilegedStart: 0}, []string{"reach_low_port_start"}},
		{transport.ReachState{State: transport.ReachInPlace, UnprivilegedKnown: true, UnprivilegedStart: 1024}, nil},
		{transport.ReachState{State: transport.ReachInPlace, UnprivilegedStart: 0}, nil},
		// S-5: one line per site account listening on ports not its own; an
		// empty entry is none.
		{transport.ReachState{State: transport.ReachInPlace, Wide: []transport.ReachWide{
			{Account: "shop_test", UID: 1012, Count: 12, Ports: []int{5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009}},
			{Account: "gone_test", UID: 1099, Count: 1, Ports: []int{9300}},
			{Account: "idle_test", UID: 1100},
		}}, []string{"reach_wide_listen", "reach_wide_listen"}},
		// Fifth fix round (S-2): a local port range that starts at or below a
		// port of the fixed closed list, while a table is loaded; the
		// kernel's default, a start above the highest fixed closed port, an
		// unread setting or no table loaded is none.
		{transport.ReachState{State: transport.ReachInPlace, LocalPortKnown: true, LocalPortStart: 1024}, []string{"reach_local_range_low"}},
		{transport.ReachState{State: transport.ReachOffLoaded, OffReason: transport.ReachOffDisabled, LocalPortKnown: true, LocalPortStart: 11334}, []string{"reach_off_loaded", "reach_local_range_low"}},
		{transport.ReachState{State: transport.ReachInPlace, LocalPortKnown: true, LocalPortStart: 11335}, nil},
		{transport.ReachState{State: transport.ReachInPlace, LocalPortKnown: true, LocalPortStart: 32768}, nil},
		{transport.ReachState{State: transport.ReachInPlace, LocalPortStart: 1024}, nil},
		{transport.ReachState{State: transport.ReachMissing, LocalPortKnown: true, LocalPortStart: 1024}, []string{"reach_missing"}},
	}
	actors := map[string]string{
		"reach_syncookies_always": "server_owner", "reach_low_port_start": "server_owner", "reach_wide_listen": "administrator",
		"reach_not_installed": "administrator", "reach_missing": "server_owner", "reach_not_loadable": "server_owner",
		"reach_turned_off": "server_owner", "reach_off_loaded": "server_owner", "reach_file_changed": "server_owner",
		"reach_kept_sets_missing": "server_owner", "reach_owner_file_broken": "server_owner",
		"reach_entry_failed": "administrator", "reach_start_refused": "administrator", "reach_owner_entry_unused": "server_owner",
		"reach_ports_unproven": "administrator", "reach_local_range_low": "server_owner",
		"reach_unsupported": "server_owner", "reach_not_in_place": "administrator",
	}
	sites := map[string]reachSite{"shop_test": {Domain: "shop.test", DomainID: 12}}
	// Fix round 8: every case before and after the step after the start has
	// ended; only "not installed" with no error known differs (no line before,
	// reach_not_in_place after). The owner's off states and all else stay.
	type run struct {
		state transport.ReachState
		step  reachStep
		kinds []string
	}
	runs := []run{}
	for _, c := range cases {
		runs = append(runs, run{c.state, reachStepRunning, c.kinds})
		ended := c.kinds
		if c.state.State == transport.ReachNotInstalled && c.state.LoadError == "" {
			ended = []string{"reach_not_in_place"}
		}
		runs = append(runs, run{c.state, reachStepEnded, ended})
	}
	for _, c := range runs {
		state := c.state
		got := reachProblems(&state, c.step, sites)
		if len(got) != len(c.kinds) {
			t.Fatalf("step %d, %+v: %+v", c.step, c.state, got)
		}
		keys := map[string]bool{}
		for i, problem := range got {
			if problem.Kind != c.kinds[i] || problem.Actor != actors[problem.Kind] || keys[problem.Key] {
				t.Fatalf("%+v: %+v", c.state, problem)
			}
			keys[problem.Key] = true
			switch problem.Kind {
			case "reach_turned_off", "reach_off_loaded":
				// Try again cannot undo the owner's choice; the one press is
				// Turn on again, and the line says how it was turned off.
				if problem.Action.Kind != "turn_on_reach" || problem.Name != state.OffReason {
					t.Fatalf("%+v", problem)
				}
				// N-M6: a masked line names what is masked.
				if problem.Subject != strings.Join(state.Masked, " ") {
					t.Fatalf("%+v", problem)
				}
			case "reach_missing":
				// N-M8: no reload promised while the guard's timer is off.
				if (problem.Name == "guard_off") != (state.GuardOff != "") {
					t.Fatalf("%+v: %+v", state, problem)
				}
			case "reach_syncookies_always":
				// Nothing to press: it leaves after the setting is 1.
				if problem.Action.Kind != "none" {
					t.Fatalf("%+v", problem)
				}
			case "reach_owner_entry_unused":
				if problem.Action.Kind != "none" || problem.Value != 1040 || problem.Name != "6379" {
					t.Fatalf("%+v", problem)
				}
			case "reach_low_port_start":
				if problem.Action.Kind != "none" || problem.Value != float64(state.UnprivilegedStart) {
					t.Fatalf("%+v", problem)
				}
			case "reach_local_range_low":
				// Only numbers of the product's list and the kernel's file.
				want := sitesandbox.ReachFixedClosedInRange(state.LocalPortStart)
				if problem.Action.Kind != "none" || problem.Value != float64(state.LocalPortStart) || fmt.Sprint(problem.Ports) != fmt.Sprint(want) ||
					problem.Subject != reachPorts(want) || problem.Name != "11334" {
					t.Fatalf("%+v", problem)
				}
				if state.LocalPortStart == 11334 && fmt.Sprint(problem.Ports) != "[11334]" {
					t.Fatalf("%+v", problem)
				}
			case "reach_wide_listen":
				// A site the records name opens its page; another account
				// only tells, with its count and first ports.
				switch problem.Key {
				case "reach_wide_listen:shop_test":
					if problem.Subject != "shop.test" || problem.DomainID != 12 || problem.Value != 12 || len(problem.Ports) != 10 ||
						problem.Action.Kind != "open" || problem.Action.To != "/domains/shop.test" {
						t.Fatalf("%+v", problem)
					}
				case "reach_wide_listen:gone_test":
					if problem.Subject != "gone_test" || problem.DomainID != 0 || problem.Value != 1 || len(problem.Ports) != 1 || problem.Action.Kind != "none" {
						t.Fatalf("%+v", problem)
					}
				default:
					t.Fatalf("%+v", problem)
				}
			case "reach_start_refused":
				if problem.Subject != "shop.test" || problem.DomainID != 12 || problem.Name != "3001, 3002" || problem.Reason != "set" || problem.Action.Kind != "retry_reach" {
					t.Fatalf("%+v", problem)
				}
			case "reach_ports_unproven":
				if problem.Subject != "shop.test" || problem.DomainID != 12 || problem.Detail != "its home is not the site's" || problem.Action.Kind != "retry_reach" {
					t.Fatalf("%+v", problem)
				}
			default:
				if problem.Action.Kind != "retry_reach" {
					t.Fatalf("%s has no Try again", problem.Kind)
				}
			}
		}
	}
	// S-2: the panel's own chosen port inside the range is not the line's
	// (the documents say it); the alert's words carry the line's numbers and
	// say CelikPanel does not change kernel settings.
	t.Setenv("CELIKPANEL_LISTEN", ":45000")
	if got := reachProblems(&transport.ReachState{State: transport.ReachInPlace, LocalPortKnown: true, LocalPortStart: 40000}, reachStepRunning, nil); len(got) != 0 {
		t.Fatalf("the panel's chosen port: %+v", got)
	}
	en, tr := alertLine(pendingAlertMail{kind: "reach_local_range_low", subject: "11211, 11332, 11333, 11334", name: "11334", value: 10000})
	for _, words := range []string{"start at 10000", "ports 11211, 11332, 11333, 11334", "above 11334", "CelikPanel does not change kernel settings", "five and a half minutes"} {
		if !strings.Contains(en, words) {
			t.Fatalf("en lacks %q: %s", words, en)
		}
	}
	for _, words := range []string{"10000 numaralı", "11211, 11332, 11333, 11334 portlarındaki", "11334 numaralı portun üstünden", "CelikPanel çekirdek ayarlarını değiştirmez", "beş buçuk dakika"} {
		if !strings.Contains(tr, words) {
			t.Fatalf("tr lacks %q: %s", words, tr)
		}
	}
	if reachProblems(nil, reachStepRunning, nil) != nil {
		t.Fatal("no state, no line")
	}
	// Third fix round (N-M3): one line per site's note.
	two := transport.ReachState{State: transport.ReachInPlace, Refused: []transport.ReachRefusedStart{
		{Account: "blog_test", UID: 1014, Ports: []int{4005}, Cause: transport.ReachCauseSet},
		{Account: "shop_test", UID: 1012, Ports: []int{3005}, Cause: transport.ReachCausePortHeld},
	}}
	two.LastRefused = &two.Refused[1]
	got := reachProblems(&two, reachStepRunning, sites)
	if len(got) != 2 || got[0].Key != "reach_start_refused:blog_test" || got[1].Key != "reach_start_refused:shop_test" || got[1].Subject != "shop.test" || got[1].Action.Kind != "open" {
		t.Fatalf("%+v", got)
	}
}

// TestReachWebAccountLines (second boundary review S-4): a Node.js site whose
// program still runs as the shared web server account is the administrator's
// line, opening the site's page where the move is; one already moved, or a
// site of another type, is none.
func TestReachWebAccountLines(t *testing.T) {
	f := newServiceAppFixture(t)
	f.exec(t, `UPDATE sites SET project_type = 'node', app_port = 3001, app_run_as = 'site' WHERE id = 9940`)
	f.exec(t, `UPDATE sites SET project_type = 'node', app_port = 3002 WHERE id = 9941`)
	got := reachWebAccountProblems(f.panel.reachWebAccountSites(context.Background()))
	if len(got) != 1 {
		t.Fatalf("%+v", got)
	}
	line := got[0]
	if line.Kind != "reach_web_account" || line.Key != "reach_web_account:outsider.matrix.test" || line.Actor != "administrator" ||
		line.Subject != "outsider.matrix.test" || line.DomainID != 9903 || line.Name != "www-data" ||
		line.Action.Kind != "open" || line.Action.To != "/domains/outsider.matrix.test" {
		t.Fatalf("%+v", line)
	}
	// Moved, the line goes; a PHP site never has one.
	f.exec(t, `UPDATE sites SET app_run_as = 'site' WHERE id = 9941`)
	if got := reachWebAccountProblems(f.panel.reachWebAccountSites(context.Background())); len(got) != 0 {
		t.Fatalf("moved: %+v", got)
	}
	f.exec(t, `UPDATE sites SET project_type = 'php', app_run_as = NULL WHERE id = 9941`)
	if got := reachWebAccountProblems(f.panel.reachWebAccountSites(context.Background())); len(got) != 0 {
		t.Fatalf("php: %+v", got)
	}
	if !reachClear(append(got, line), line.Key) {
		t.Fatal("the line has no Try again: it does not keep the reach lines from clearing")
	}
}

// TestReachStepThatNeverRanIsALine (review L-M11 and A's minor): the step
// that gave up is a line with Try again, until an answer comes.
func TestReachStepThatNeverRanIsALine(t *testing.T) {
	for _, state := range []*transport.ReachState{nil, {State: transport.ReachNotInstalled}} {
		got := reachProblems(state, reachStepGaveUp, nil)
		if len(got) != 1 || got[0].Kind != "reach_not_run" || got[0].Action.Kind != "retry_reach" || got[0].Actor != "administrator" {
			t.Fatalf("%+v: %+v", state, got)
		}
	}
	if got := reachProblems(&transport.ReachState{State: transport.ReachInPlace}, reachStepGaveUp, nil); len(got) != 0 {
		t.Fatalf("a table in place: %+v", got)
	}
}

// TestReachRefusedStartLines (review L-S7): the stopped kind; a held port
// opens the site's page (nothing for CelikPanel to try); a site the records
// do not name keeps the account; Try again's "clear" counts only the lines
// a press acts on.
func TestReachRefusedStartLines(t *testing.T) {
	sites := map[string]reachSite{"shop_test": {Domain: "shop.test", DomainID: 12}}
	refused := func(cause string, stopped bool, account string) monitoringProblem {
		got := reachProblems(&transport.ReachState{State: transport.ReachInPlace, LastRefused: &transport.ReachRefusedStart{
			Account: account, UID: 1012, Ports: []int{3001}, Cause: cause, Detail: "port 3001 is in use by a system service", Stopped: stopped}}, reachStepRunning, sites)
		if len(got) != 1 {
			t.Fatalf("%+v", got)
		}
		return got[0]
	}
	if line := refused(transport.ReachCauseKeptFile, true, "shop_test"); line.Reason != "stopped" || line.Action.Kind != "retry_reach" {
		t.Fatalf("stopped: %+v", line)
	}
	if line := refused(transport.ReachCausePortHeld, false, "shop_test"); line.Reason != "port_held" || line.Action.Kind != "open" || line.Action.To != "/domains/shop.test" || line.Detail == "" {
		t.Fatalf("held: %+v", line)
	}
	if line := refused(transport.ReachCauseRecord, false, "gone_test"); line.Subject != "gone_test" || line.DomainID != 0 {
		t.Fatalf("unnamed: %+v", line)
	}
	held, set := refused(transport.ReachCausePortHeld, false, "shop_test"), refused(transport.ReachCauseSet, false, "shop_test")
	if !reachClear([]monitoringProblem{held}, held.Key) || reachClear([]monitoringProblem{set}, set.Key) {
		t.Fatal("clear counts the wrong lines")
	}
	// Fix round 9 (lab D4): a site's line counts only when it is the line
	// pressed; the table's own lines always count.
	if !reachClear([]monitoringProblem{set}, "") || !reachClear([]monitoringProblem{set}, "reach_turned_off") {
		t.Fatal("another site's line kept the table's press from being done")
	}
	if reachClear([]monitoringProblem{set, {Key: "reach_not_in_place", Kind: "reach_not_in_place", Action: monitoringProblemAction{Kind: "retry_reach"}}}, set.Key) {
		t.Fatal("the table's own line does not keep the press from being done")
	}
}

// TestReachProblemsHaveWordsAndOrder: every kind the panel makes is ordered
// and has its alert words in both languages; the "off" lines carry the
// commands that load the table (review L-S4), never "enable --now" on the
// reach unit.
func TestReachProblemsHaveWordsAndOrder(t *testing.T) {
	source, err := os.ReadFile("site_reach.go")
	if err != nil {
		t.Fatal(err)
	}
	kinds := map[string]bool{}
	for _, field := range strings.FieldsFunc(string(source), func(r rune) bool { return r == '"' }) {
		if strings.HasPrefix(field, "reach_") && !strings.ContainsAny(field, " :") && field != "reach_sync" {
			kinds[field] = true
		}
	}
	if len(kinds) < 12 {
		t.Fatalf("kinds read from the source: %v", kinds)
	}
	fallbackEN, fallbackTR := alertLine(pendingAlertMail{kind: "no_such_kind"})
	for kind := range kinds {
		if _, ok := problemKindOrder[kind]; !ok {
			t.Fatalf("%s has no place in the order", kind)
		}
		for _, name := range []string{"y", "unit_removed"} {
			en, tr := alertLine(pendingAlertMail{kind: kind, subject: "x", name: name})
			if en == fallbackEN || tr == fallbackTR || en == "" || tr == "" {
				t.Fatalf("%s has no words", kind)
			}
			if strings.Contains(en+tr, "enable --now celikpanel-reach.service") {
				t.Fatalf("%s: enable --now leaves the table unloaded", kind)
			}
		}
	}
	en, tr := alertLine(pendingAlertMail{kind: "reach_turned_off", name: "disabled"})
	if !strings.Contains(en, "sudo systemctl enable celikpanel-reach.service && sudo systemctl restart celikpanel-reach.service") || !strings.Contains(tr, reachOnCommand) {
		t.Fatalf("the way on: %s / %s", en, tr)
	}
	// Round 5c (M-c): the way off deletes the table even when the guard's
	// timer file is already gone ("disable --now" of a missing unit fails):
	// the two commands are joined by ";", never "&&".
	off := "sudo systemctl disable --now celikpanel-reach-guard.timer; sudo nft delete table inet celikpanel_reach"
	en, tr = alertLine(pendingAlertMail{kind: "reach_off_loaded", name: "disabled"})
	if reachOffCommand != off || !strings.Contains(en, off+".") || !strings.Contains(tr, off+".") {
		t.Fatalf("the way off: %q\n%s\n%s", reachOffCommand, en, tr)
	}
}

// TestReachSyncKeepsTheAnswer: the step's answer is kept; a failed call
// asks for the sync again.
func TestReachSyncKeepsTheAnswer(t *testing.T) {
	resetPanelReach(t)
	saved := syncReachThroughAgent
	t.Cleanup(func() { syncReachThroughAgent = saved })
	var install, turnOn []bool
	syncReachThroughAgent = func(_ *Panel, _ context.Context, in, on bool) (*transport.ReachState, error) {
		install, turnOn = append(install, in), append(turnOn, on)
		return &transport.ReachState{State: transport.ReachMissing, CheckedAt: "2026-12-02T20:00:00Z"}, nil
	}
	markReachChanged()
	panelReach.gaveUp = true
	if done, state := (&Panel{}).reachSyncHeld(context.Background(), true, true); !done || state == nil || state.State != transport.ReachMissing {
		t.Fatal("an answer is a done step, with its own state")
	}
	if state := panelReach.current(); state == nil || state.State != transport.ReachMissing || panelReach.changed || panelReach.gaveUp {
		t.Fatalf("kept %+v, changed %v, gave up %v", state, panelReach.changed, panelReach.gaveUp)
	}
	syncReachThroughAgent = func(*Panel, context.Context, bool, bool) (*transport.ReachState, error) {
		return nil, errors.New("the agent did not answer")
	}
	if done, _ := (&Panel{}).reachSyncHeld(context.Background(), false, false); done || !panelReach.changed {
		t.Fatal("a sync that did not run is asked for again")
	}
	if len(install) != 1 || !install[0] || !turnOn[0] {
		t.Fatalf("install: %v, turn on: %v", install, turnOn)
	}
	// An older answer never replaces a newer one.
	panelReach.keep(&transport.ReachState{State: transport.ReachInPlace, CheckedAt: "2026-12-02T19:00:00Z"})
	if panelReach.current().State != transport.ReachMissing {
		t.Fatal("an older answer replaced the newer one")
	}
}

// reachFix8At is a time of the fix round 8 sequences, minutes after the start.
func reachFix8At(minutes int) time.Time {
	return time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC).Add(time.Duration(minutes) * time.Minute)
}

// endReachStep marks the step after this start as ended (startReachStep does
// it after its last attempt).
func endReachStep() {
	panelReach.mu.Lock()
	panelReach.stepEnded = true
	panelReach.mu.Unlock()
}

// TestReachFailedLoadStaysSaidOverReads (fix round 8): a first load that
// failed, then the read-only reads every five minutes, which load nothing and
// answer "not installed" without an error: the line and its error stay, and
// its alert opens and stays past fifteen minutes. Try again that puts the
// table in place takes the line away and the alert closes after the clear
// delay; the error is forgotten then.
func TestReachFailedLoadStaysSaidOverReads(t *testing.T) {
	resetPanelReach(t)
	saved := syncReachThroughAgent
	t.Cleanup(func() { syncReachThroughAgent = saved })
	const loadErr = "/usr/lib/celikpanel-sandbox/reach.nft:3:1-20: Error: Could not process rule: No such file or directory"
	answer := transport.ReachState{State: transport.ReachNotInstalled, LoadError: loadErr, CheckedAt: reachFix8At(0).Format(time.RFC3339)}
	syncReachThroughAgent = func(*Panel, context.Context, bool, bool) (*transport.ReachState, error) {
		copied := answer
		return &copied, nil
	}
	p, ctx := &Panel{}, context.Background()
	if got := p.reachProblemsNow(ctx); len(got) != 0 {
		t.Fatalf("before the step: %+v", got)
	}
	done, state := p.reachSyncHeld(ctx, true, false)
	if !done || state == nil || reachClear(reachProblems(state, reachStepEnded, nil), "") {
		t.Fatalf("the failed load: done %v, %+v", done, state)
	}
	endReachStep()
	_, db := metricsTestDB(t)
	settings := alertSettings{DelayMinutes: 10}
	for minute := 0; minute <= 15; minute++ {
		if minute > 0 && minute%5 == 0 {
			keepReachRead(&transport.ReachState{State: transport.ReachNotInstalled, CheckedAt: reachFix8At(minute).Format(time.RFC3339)})
		}
		got := p.reachProblemsNow(ctx)
		if len(got) != 1 || got[0].Kind != "reach_not_installed" || got[0].Subject != loadErr || got[0].Action.Kind != "retry_reach" || got[0].Actor != "administrator" {
			t.Fatalf("minute %d: %+v", minute, got)
		}
		if err := applyAlertProblems(ctx, db, problemsWith(got...), settings, reachFix8At(minute), nil); err != nil {
			t.Fatal(err)
		}
		if state, _ := alertState(t, db, "reach_not_installed"); state != map[bool]string{true: "open", false: "pending"}[minute >= 10] {
			t.Fatalf("minute %d: the alert is %q", minute, state)
		}
	}
	// Try again puts the table in place: the line leaves, the alert closes
	// after the clear delay.
	answer = transport.ReachState{State: transport.ReachInPlace, CheckedAt: reachFix8At(16).Format(time.RFC3339)}
	done, state = p.reachSyncHeld(ctx, true, false)
	if !done || state == nil || !reachClear(reachProblems(state, reachStepEnded, nil), "") {
		t.Fatalf("Try again: done %v, %+v", done, state)
	}
	for minute := 16; minute <= 27; minute++ {
		got := p.reachProblemsNow(ctx)
		if len(got) != 0 {
			t.Fatalf("minute %d, after Try again: %+v", minute, got)
		}
		if err := applyAlertProblems(ctx, db, problemsWith(got...), settings, reachFix8At(minute), nil); err != nil {
			t.Fatal(err)
		}
	}
	if state, _ := alertState(t, db, "reach_not_installed"); state != "resolved" {
		t.Fatalf("after Try again: the alert is %q", state)
	}
	// The error is forgotten once a load succeeded.
	keepReachRead(&transport.ReachState{State: transport.ReachNotInstalled, CheckedAt: reachFix8At(30).Format(time.RFC3339)})
	if got := p.reachProblemsNow(ctx); len(got) != 1 || got[0].Kind != "reach_not_in_place" || got[0].Subject != "" {
		t.Fatalf("an old error came back: %+v", got)
	}
}

// TestReachNotInPlaceAfterTheStep (fix round 8): a server without nftables,
// then the owner installs it and the next read answers "not installed": a
// line with Try again (never nothing). Before the step has ended there is no
// line; the owner's "off" keeps its own line and clears a remembered error.
func TestReachNotInPlaceAfterTheStep(t *testing.T) {
	resetPanelReach(t)
	saved := syncReachThroughAgent
	t.Cleanup(func() { syncReachThroughAgent = saved })
	p, ctx := &Panel{}, context.Background()
	// The step has not ended: no line for a table that is not in place yet.
	keepReachRead(&transport.ReachState{State: transport.ReachNotInstalled, CheckedAt: reachFix8At(1).Format(time.RFC3339)})
	if got := p.reachProblemsNow(ctx); len(got) != 0 {
		t.Fatalf("before the step ended: %+v", got)
	}
	syncReachThroughAgent = func(*Panel, context.Context, bool, bool) (*transport.ReachState, error) {
		return &transport.ReachState{State: transport.ReachUnsupported, CheckedAt: reachFix8At(4).Format(time.RFC3339)}, nil
	}
	if done, _ := p.reachSyncHeld(ctx, true, false); !done {
		t.Fatal("the step's answer")
	}
	endReachStep()
	if got := p.reachProblemsNow(ctx); len(got) != 1 || got[0].Kind != "reach_unsupported" || got[0].Action.Kind != "retry_reach" {
		t.Fatalf("no nftables: %+v", got)
	}
	// nftables installed; each read answers "not installed", no error.
	for _, minute := range []int{9, 14, 19} {
		keepReachRead(&transport.ReachState{State: transport.ReachNotInstalled, CheckedAt: reachFix8At(minute).Format(time.RFC3339)})
		got := p.reachProblemsNow(ctx)
		if len(got) != 1 || got[0].Kind != "reach_not_in_place" || got[0].Key != "reach_not_in_place" || got[0].Actor != "administrator" ||
			got[0].Action.Kind != "retry_reach" || got[0].Subject != "" {
			t.Fatalf("minute %d, nftables installed: %+v", minute, got)
		}
		if reachClear(got, "") {
			t.Fatal("the line does not keep Try again from answering done")
		}
	}
	// A failed load, then the owner turns the table off: the off line alone,
	// and the error is not carried past it.
	panelReach.keep(&transport.ReachState{State: transport.ReachNotInstalled, LoadError: "Error: x", CheckedAt: reachFix8At(20).Format(time.RFC3339)})
	panelReach.keep(&transport.ReachState{State: transport.ReachTurnedOff, OffReason: transport.ReachOffDisabled, CheckedAt: reachFix8At(21).Format(time.RFC3339)})
	if got := p.reachProblemsNow(ctx); len(got) != 1 || got[0].Kind != "reach_turned_off" || got[0].Action.Kind != "turn_on_reach" {
		t.Fatalf("turned off: %+v", got)
	}
	keepReachRead(&transport.ReachState{State: transport.ReachNotInstalled, CheckedAt: reachFix8At(22).Format(time.RFC3339)})
	if got := p.reachProblemsNow(ctx); len(got) != 1 || got[0].Kind != "reach_not_in_place" {
		t.Fatalf("an error carried past another state: %+v", got)
	}
	// The step that gave up keeps its own line.
	panelReach.mu.Lock()
	panelReach.gaveUp = true
	panelReach.mu.Unlock()
	if got := p.reachProblemsNow(ctx); len(got) != 1 || got[0].Kind != "reach_not_run" {
		t.Fatalf("gave up: %+v", got)
	}
}

// TestReachSiteRefusedIsWorded (R4a second fix round, M-8): a new site the
// Agent refused because its account could not be put in the loaded table
// answers with its own code and plain words (no path, table or command),
// also when the Panel's rollback error is joined to it.
func TestReachSiteRefusedIsWorded(t *testing.T) {
	err := errors.Join(fmt.Errorf("x: %w", &services.SiteReachRefusedError{}), errors.New("rollback site metadata: retained"))
	got, ok := classifyStableAgentError(err)
	if !ok || got.Code != errCodeReachSiteRefused || got.Status != http.StatusServiceUnavailable || got.Message != reachSiteRefusedMessage {
		t.Fatalf("%+v %v", got, ok)
	}
	// Fourth fix round: the customer's words end with asking the server's
	// administrator; no journal (nothing a customer can open).
	if !strings.HasSuffix(reachSiteRefusedMessage, "ask the server's administrator.") {
		t.Fatalf("the words do not end with asking the administrator: %s", reachSiteRefusedMessage)
	}
	for _, word := range []string{"/", "nft", "reach table", "sudo", "celikpanel-", "journal"} {
		if strings.Contains(reachSiteRefusedMessage, word) {
			t.Fatalf("the words a customer may read name %q: %s", word, reachSiteRefusedMessage)
		}
	}
}

// TestReachStaleReadAsksForTheSync (second boundary review S-1, M-6): a read
// that finds CelikPanel's file stale (tcp_syncookies or
// ip_unprivileged_port_start changed after the load) asks for the sync; a
// fresh read does not.
func TestReachStaleReadAsksForTheSync(t *testing.T) {
	resetPanelReach(t)
	keepReachRead(&transport.ReachState{State: transport.ReachInPlace, CheckedAt: "2026-12-03T10:00:00Z"})
	if panelReach.changed {
		t.Fatal("a fresh read asked for a sync")
	}
	keepReachRead(&transport.ReachState{State: transport.ReachInPlace, RenderStale: true, SynCookiesAlways: true, CheckedAt: "2026-12-03T10:05:00Z"})
	if !panelReach.changed || !panelReach.current().SynCookiesAlways {
		t.Fatalf("a stale read: changed %v, kept %+v", panelReach.changed, panelReach.current())
	}
	keepReachRead(nil)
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
	// Round 5d (S1): an entry for a port nothing in the owner's file opens
	// (OpenDKIM's 8891, FTP's 21, the panel's configured port) is not on the
	// card; one for Redis (openable) and one for a port that is not closed are.
	t.Setenv("CELIKPANEL_LISTEN", ":8443")
	panelReach.keep(&transport.ReachState{State: transport.ReachInPlace, OwnerFile: "/etc/celikpanel-reach/allow.nft",
		OwnerAllow: []transport.ReachOwnerEntry{{Account: "app_example", UID: 1012, Ports: []int{21, 6379, 8443, 8891, 9200}}}})
	if card := siteReachCard("app.example"); card == nil || fmt.Sprint(card.OwnerPorts) != "[6379 9200]" {
		t.Fatalf("never-openable ports on the card: %+v", card)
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
	// Second boundary review S-5: every port of the range held is a refusal
	// with its reason (it was a bare deadline error), answered 409 with the
	// pointer to Problems now.
	reachHeldPorts = func(context.Context) map[int]bool {
		all := map[int]bool{}
		for port := sitesandbox.NodeAssignMin; port <= sitesandbox.NodeAssignMax; port++ {
			all[port] = true
		}
		return all
	}
	if port, err := panel.allocateAppPort(ctx); !errors.Is(err, errHostingNoFreePort) || port != 0 {
		t.Fatalf("full: %d %v", port, err)
	}
	source, err := os.ReadFile("hosting_transition.go")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(source), "case errors.Is(err, errHostingNoFreePort):\n\t\twriteAppNoFreePort(w)\n") {
		t.Fatal("the save does not answer the full range with its reason")
	}
	// R4a fourth fix round: with a code the screen translates (EN and TR).
	rec := httptest.NewRecorder()
	writeAppNoFreePort(rec)
	var body apiErrorBody
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || rec.Code != http.StatusConflict || body.Code != "APP_NO_FREE_PORT" ||
		body.Error != "Nothing was changed: no free port is left for Node.js sites on this server. The administrator removes unused sites or programs; Problems now names a site whose programs hold ports that are not theirs." {
		t.Fatalf("the answer: %d %+v %v", rec.Code, body, err)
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
	// Files that name a change without making it, with the reason.
	namesOnly := map[string]string{
		"agent_rpc_policy.go": "the RPC policy table names every method",
		// The last files fix round (14 Dec 2026): the deletion's check sends
		// DeleteSite with CheckOnly, which answers without changing anything.
		"site_delete_check.go": "DeleteSite with CheckOnly changes nothing",
	}
	for name, text := range readPanelSources(t) {
		for _, change := range changes {
			if strings.Contains(text, change) && namesOnly[name] == "" && !strings.Contains(text, "markReachChanged()") {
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

// TestReachSeenLines (review L-B2 (b), (c); second boundary review B-1): one
// line per site and port, named by the site, at most 20 then "and N more";
// no press; the customer's flag only for a refused port 25 of their own site.
func TestReachSeenLines(t *testing.T) {
	resetPanelReach(t)
	state := &transport.ReachState{State: transport.ReachInPlace, OwnerFile: "/etc/celikpanel-reach/allow.nft", CheckedAt: "2026-12-03T10:00:00Z"}
	sites := map[string]reachSite{}
	closed := func(way string, port int) transport.ReachSeenPort {
		return transport.ReachSeenPort{Port: port, Way: way, Kind: transport.ReachPortClosed}
	}
	for i := 0; i < 11; i++ {
		account := fmt.Sprintf("s%02d_test", i)
		sites[account] = reachSite{Domain: fmt.Sprintf("s%02d.test", i), DomainID: 100 + i}
		state.Seen = append(state.Seen, transport.ReachSeen{Account: account, UID: 1100 + i, Refused: []int{25, 6379},
			Ports: []transport.ReachSeenPort{closed("refused", 25), closed("refused", 6379)}})
	}
	state.Seen[3].Refused, state.Seen[3].Dropped = nil, []int{4000}
	state.Seen[3].Ports = []transport.ReachSeenPort{{Port: 4000, Way: "dropped", Kind: transport.ReachPortNothing}}
	got := reachProblems(state, reachStepRunning, sites)
	if len(got) != 21 || got[20].Kind != "reach_seen_more" || got[20].Value != 1 || got[20].Action.Kind != "none" {
		t.Fatalf("%d lines, last %+v", len(got), got[len(got)-1])
	}
	first := got[0]
	if first.Kind != "reach_seen" || first.Subject != "s00.test" || first.DomainID != 100 || first.Value != 1100 || first.Port != 25 || first.Way != "refused" ||
		first.Reason != "closed_never" || first.Name != state.OwnerFile || first.Action.Kind != "none" || first.Actor != "administrator" || len(first.Ports) != 0 {
		t.Fatalf("%+v", first)
	}
	// Round 5c (S-A3): 25 is opened to a site by nothing, Redis by the owner's exact entry
	// (fix round 9, lab W1: named as the shared cache).
	if got[1].Port != 6379 || got[1].Key == first.Key || got[1].Reason != "closed_cache" {
		t.Fatalf("one line per port: %+v", got[1])
	}
	if got[6].Subject != "s03.test" || got[6].Port != 4000 || got[6].Way != "dropped" || got[6].Reason != "nothing" {
		t.Fatalf("%+v", got[6])
	}
	if !reachClear(got, "") {
		t.Fatal("a line that only tells keeps a press from saying done")
	}
	panelReach.keep(state)
	if !siteReachMailRefused("S00.test") || siteReachMailRefused("s03.test") || siteReachMailRefused("other.test") {
		t.Fatal("the customer's block is for a refused port 25 of their own site only")
	}
}

// TestReachSeenNamesWhatThePortIsAndOffersNothing (second boundary review,
// B-1; fourth fix round, N3): each line names what the port is - a port of
// the fixed refused list is "closed" whatever kind the Agent's answer
// claims, another site's program by its domain, a kind the panel does not
// know is left out - and NO line carries anything to copy: the answer's
// JSON has no "offer" and no command (no "add element", no "nft", no
// "sudo"); a site that tried more than ten ports gets ONE scan line.
func TestReachSeenNamesWhatThePortIsAndOffersNothing(t *testing.T) {
	resetPanelReach(t)
	state := &transport.ReachState{State: transport.ReachInPlace, OwnerFile: "/etc/celikpanel-reach/allow.nft", CheckedAt: "2026-12-03T10:00:00Z"}
	sites := map[string]reachSite{"shop_test": {Domain: "shop.test", DomainID: 12}, "app_test": {Domain: "app.test", DomainID: 13}}
	ports := []transport.ReachSeenPort{
		{Port: 1923, Way: "refused", Kind: transport.ReachPortNothing}, // a fixed-list port the answer calls nobody's
		{Port: 11334, Way: "dropped", Kind: transport.ReachPortNothing},
		{Port: 21000, Way: "refused", Kind: transport.ReachPortSite, Holder: "app_test"},
		{Port: 9300, Way: "refused", Kind: transport.ReachPortService},
		{Port: 9400, Way: "dropped", Kind: transport.ReachPortAccount},
		{Port: 9500, Way: "refused", Kind: "squatted"}, // a kind this panel does not know
		{Port: 9600, Way: "refused", Kind: transport.ReachPortNothing},
		{Port: 9700, Way: "dropped", Kind: transport.ReachPortNothing},
	}
	state.Seen = []transport.ReachSeen{{Account: "shop_test", UID: 1012, Refused: []int{1923, 21000, 9300, 9500, 9600}, Dropped: []int{11334, 9400, 9700}, Ports: ports}}
	got := reachProblems(state, reachStepRunning, sites)
	noCopy := func(lines []monitoringProblem) {
		t.Helper()
		raw, err := json.Marshal(lines)
		if err != nil {
			t.Fatal(err)
		}
		for _, word := range []string{`"offer"`, "add element", "nft ", "sudo", "owner_allow", "owner_listen"} {
			if strings.Contains(string(raw), word) {
				t.Fatalf("a reach line carries %q: %s", word, raw)
			}
		}
	}
	noCopy(got)
	for _, line := range got {
		if line.Kind != "reach_seen" {
			t.Fatalf("%+v", line)
		}
		if line.Port == 1923 && line.Reason != "closed_never" {
			t.Fatalf("a fixed-list port is named closed whatever the answer says: %+v", line)
		}
		if line.Port == 21000 && line.Holder != "app.test" {
			t.Fatalf("another site's program is named by its domain: %+v", line)
		}
		if line.Port == 9500 {
			t.Fatalf("a kind the panel does not know is left out: %+v", line)
		}
	}
	if len(got) != 7 {
		t.Fatalf("%d lines: %+v", len(got), got)
	}
	// Third fix round (N-S2): a site limited without its programs' ports - its
	// dropped answers are that; refusals of its code and the closed list are
	// unchanged.
	state.Unproven = []transport.ReachUnproven{{Domain: "shop.test", Account: "shop_test"}}
	unproven := reachProblems(state, reachStepRunning, sites)
	noCopy(unproven)
	for _, line := range unproven {
		if line.Kind != "reach_seen" {
			continue
		}
		switch {
		case line.Way == "dropped" && line.Port != 11334 && line.Reason != "unproven":
			t.Fatalf("an unproven site's dropped answer: %+v", line)
		case line.Port == 11334 && line.Reason != "closed_never":
			t.Fatalf("%+v", line)
		case line.Port == 9600 && line.Reason != "nothing":
			t.Fatalf("a refusal of its code: %+v", line)
		}
	}
	state.Unproven = nil
	// Every port of the closed list reads "closed" or "closed_never" whatever
	// the answer says (round 5c, S-A3; round 5d, S2: only Redis, Memcached and
	// SSH are ones the server's owner may open to a site; nothing opens the
	// others, FTP included). Fix round 9 (lab W1): Redis and Memcached read
	// "closed_cache", SSH "closed".
	openable := map[int]bool{22: true, 6379: true, 11211: true}
	for _, p := range sitesandbox.ReachClosedPorts {
		want := "closed_never"
		if openable[p] {
			want = "closed"
		}
		if p == 6379 || p == 11211 {
			want = "closed_cache"
		}
		for _, claim := range []string{transport.ReachPortNothing, transport.ReachPortClosed, transport.ReachPortClosedNever} {
			state.Seen = []transport.ReachSeen{{Account: "shop_test", UID: 1012, Refused: []int{p}, Ports: []transport.ReachSeenPort{{Port: p, Way: "refused", Kind: claim}}}}
			if lines := reachProblems(state, reachStepRunning, sites); len(lines) != 1 || lines[0].Reason != want {
				t.Fatalf("closed port %d, the answer's %s: %+v", p, claim, lines)
			}
		}
	}
	// Fifth fix round (M-9): the panel's configured port is closed too, and
	// nothing opens it (round 5c).
	t.Setenv("CELIKPANEL_LISTEN", ":8443")
	state.Seen = []transport.ReachSeen{{Account: "shop_test", UID: 1012, Refused: []int{8443}, Ports: []transport.ReachSeenPort{{Port: 8443, Way: "refused", Kind: transport.ReachPortNothing}}}}
	if lines := reachProblems(state, reachStepRunning, sites); len(lines) != 1 || lines[0].Reason != "closed_never" {
		t.Fatalf("the panel's configured port: %+v", lines)
	}
	// The scan: more than ten different ports, one line.
	scan := transport.ReachSeen{Account: "app_test", UID: 1013}
	for p := 9000; p < 9012; p++ {
		scan.Refused = append(scan.Refused, p)
		scan.Ports = append(scan.Ports, transport.ReachSeenPort{Port: p, Way: "refused", Kind: transport.ReachPortNothing})
	}
	state.Seen = []transport.ReachSeen{scan}
	got = reachProblems(state, reachStepRunning, sites)
	noCopy(got)
	if len(got) != 1 || got[0].Kind != "reach_seen_scan" || got[0].Value != 12 || len(got[0].Ports) != 10 || got[0].Ports[0] != 9000 ||
		got[0].Subject != "app.test" || got[0].Action.Kind != "none" {
		t.Fatalf("%+v", got)
	}
	// Fifth fix round (S-5): a site refused while the list of refused
	// attempts was full - one line for the site, no port; the list nearly
	// full - ONE administrator line naming the site holding most, by its
	// domain, with nothing to press and nothing to copy.
	state.Seen = []transport.ReachSeen{{Account: "shop_test", UID: 1012, Unlisted: true}}
	state.SeenFull = &transport.ReachSeenFull{Set: sitesandbox.ReachGuardSeenSet, Account: "app_test", UID: 1013, Count: 3685, Total: 3687, Size: 4096}
	got = reachProblems(state, reachStepRunning, sites)
	noCopy(got)
	if len(got) != 2 {
		t.Fatalf("%+v", got)
	}
	if u := got[0]; u.Kind != "reach_seen" || u.Reason != "unlisted" || u.Port != 0 || u.Way != "refused" || u.Subject != "shop.test" || u.DomainID != 12 ||
		u.Key != "reach_seen:shop_test:unlisted" || u.Action.Kind != "none" {
		t.Fatalf("unlisted: %+v", u)
	}
	if f := got[1]; f.Kind != "reach_seen_full" || f.Key != "reach_seen_full" || f.Actor != "administrator" || f.Subject != "app.test" || f.DomainID != 13 ||
		f.Value != 3685 || f.Name != "3687" || f.Action.Kind != "none" {
		t.Fatalf("full: %+v", f)
	}
	// A site no longer recorded: named by its account; an empty answer: none.
	state.Seen = nil
	state.SeenFull = &transport.ReachSeenFull{Account: "gone_test", UID: 1099, Count: 4000, Total: 4000, Size: 4096}
	if got := reachProblems(state, reachStepRunning, sites); len(got) != 1 || got[0].Subject != "gone_test" || got[0].DomainID != 0 {
		t.Fatalf("%+v", got)
	}
	state.SeenFull = &transport.ReachSeenFull{}
	if got := reachProblems(state, reachStepRunning, sites); len(got) != 0 {
		t.Fatalf("%+v", got)
	}
	// The alert's words name the count, the site and how it leaves.
	en, tr := alertLine(pendingAlertMail{kind: "reach_seen_full", subject: "app.test", name: "3687", value: 3685})
	for _, words := range []string{"3687", "4096", "3685", "app.test", "24 hours", "90 %"} {
		if !strings.Contains(en, words) {
			t.Fatalf("en lacks %q: %s", words, en)
		}
	}
	for _, words := range []string{"3687", "4096", "3685", "app.test", "24 saat", "%90"} {
		if !strings.Contains(tr, words) {
			t.Fatalf("tr lacks %q: %s", words, tr)
		}
	}
}
