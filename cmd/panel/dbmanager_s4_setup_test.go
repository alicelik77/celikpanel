package main

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/dbmanagerpin"
	"github.com/alicelik/celikpanel/internal/panellisten"
	"github.com/alicelik/celikpanel/internal/transport"
)

// Slice S4, decision 4 (13 December 2026; design J.2 and F): the database
// tool on by default on a NEW server, through the same operation as the
// administrator's "Turn on". The table of cases (the hand-back repeats it):
//
//	case                                                        step   test
//	new server, first setup installs MariaDB                    yes    ...OnANewServerWhoseSetupInstallsAnEngine
//	new server, first setup installs PostgreSQL                 yes    ...DecisionTable (and the plan test)
//	new server, its engine was installed before setup           no     ...NotWhenTheEngineIsThere
//	panel installed before setup existed (origin "legacy")     no     ...NotOnAnOlderServer
//	extension of a finished setup (completed_at kept)           no     ...NotOnAnOlderServer
//	mail-only extension                                         no     ...DecisionTable
//	the tool already installed or turned on before review       no     ...NotWhenTheEngineIsThere
//	a build without the tool                                    no     ...NotWithoutTheToolInThisBuild
//	setup without a database engine (DNS server, no database)   no     ...DecisionTable
//	a plan reviewed before an update (other build)              no     ...APlanFromAnotherBuildStartsNothing
//	a restart: the step's operation exists                      once   ...ResumedStepReadsItsOperation
//	turned on or off in Components while setup ran              left   ...LeftAsTheAdministratorSetIt
//	an engine installed later in Components                     no     ...AnEngineInstalledLaterDoesNotTurnItOn
//	the panel's start, a recovery, an import                    no     TestDBManagerOnlyAnAdministratorsInstallReachesTheAgent
//	the turn-on fails                                           off    ...AFailedTurnOnLeavesTheEngineAndSaysTheFix
//	first setup stopped once, reviewed again (engine installed) yes    ...AFirstSetupReviewedAgainStillTurnsTheToolOn

func s4FreshState(t *testing.T, state serverSetupState) serverSetupState {
	t.Helper()
	if state.Origin != "fresh" || state.CompletedAt != "" {
		t.Fatalf("the fixture is not a new server: origin %q completed %q", state.Origin, state.CompletedAt)
	}
	return state
}

func s4ToolStep(plan serverSetupPlan) (serverSetupPlanStep, int, bool) {
	for index, step := range plan.Steps {
		if step.Kind == "database_tool" {
			return step, index, true
		}
	}
	return serverSetupPlanStep{}, -1, false
}

func TestS4SetupTurnsTheToolOnOnANewServerWhoseSetupInstallsAnEngine(t *testing.T) {
	bundleToolCarried(t)
	f, state := setupOperationFixture(t)
	plan := saveSetupPlanForTest(t, f, s4FreshState(t, state))
	step, index, ok := s4ToolStep(plan)
	if !ok {
		t.Fatalf("no turn-on step: %+v", plan.Steps)
	}
	if step.Target != core.DBManagerServiceID || step.Qualifier != "" {
		t.Fatalf("step: %+v", step)
	}
	// After every other step, the engine's included; only the check follows.
	engine := slices.IndexFunc(plan.Steps, func(s serverSetupPlanStep) bool { return s.Kind == "service" && s.Target == "mariadb" })
	if engine < 0 || engine > index || index != len(plan.Steps)-2 || plan.Steps[len(plan.Steps)-1].Kind != "verify" {
		t.Fatalf("order: engine %d, tool %d, steps %+v", engine, index, plan.Steps)
	}
	// The setup's own firewall step never lets 1925 in.
	if slices.Contains(plan.TCPPorts, panellisten.DBManagerPort) {
		t.Fatalf("1925 is in the plan's ports: %v", plan.TCPPorts)
	}
	// The tool installs no distribution packages: no point-update preview.
	for _, component := range plan.Components {
		if component.ID == core.DBManagerServiceID {
			t.Fatal("the tool is listed as a setup choice")
		}
	}
	if f.agent.installCalls.Load() != 0 {
		t.Fatal("the review installed something")
	}
}

// alpha.169 fix round: a first setup that stopped once after installing
// MariaDB and was reviewed again had no "Turn on the database tool" step (the
// engine was installed, so the revised plan had no engine step), and the tool
// ended off on a new server. The earlier run's engine step counts as the
// plan's own; a draft that no longer has the engine does not.
func TestS4AFirstSetupReviewedAgainStillTurnsTheToolOn(t *testing.T) {
	bundleToolCarried(t)
	f, state := setupOperationFixture(t)
	state = s4FreshState(t, state)
	first := saveSetupPlanForTest(t, f, state)
	if _, _, ok := s4ToolStep(first); !ok {
		t.Fatalf("the first plan has no turn-on step: %+v", first.Steps)
	}
	steps := make([]serverSetupExecutionStep, 0, len(first.Steps))
	for _, step := range first.Steps {
		steps = append(steps, serverSetupExecutionStep{serverSetupPlanStep: step})
	}
	encoded, err := json.Marshal(serverSetupExecution{ID: strings.Repeat("e", 32), RequestID: strings.Repeat("f", 32), PlanID: first.ID, Status: "failed", Steps: steps})
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	if _, err := f.database.GetDB().Exec(`INSERT INTO server_setup_executions(id,request_id,plan_id,status,execution_json,created_at,updated_at) VALUES(?,?,?,?,?,?,?)`,
		strings.Repeat("e", 32), strings.Repeat("f", 32), first.ID, "failed", string(encoded), now, now); err != nil {
		t.Fatal(err)
	}
	// The stopped run installed MariaDB.
	seedInstalledServices(f.agent, "mariadb")
	revised, err := f.panel.buildServerSetupPlan(context.Background(), state, serviceOperationActor{UserID: f.userID})
	if err != nil {
		t.Fatal(err)
	}
	if slices.ContainsFunc(revised.Steps, func(s serverSetupPlanStep) bool { return s.Kind == "service" && s.Target == "mariadb" }) {
		t.Fatalf("the fixture still installs the engine: %+v", revised.Steps)
	}
	step, index, ok := s4ToolStep(revised)
	if !ok || step.Target != core.DBManagerServiceID || index != len(revised.Steps)-2 {
		t.Fatalf("the plan reviewed again does not turn the tool on: %+v", revised.Steps)
	}
	if slices.Contains(revised.TCPPorts, panellisten.DBManagerPort) {
		t.Fatalf("1925 is in the plan's ports: %v", revised.TCPPorts)
	}
}

func TestS4SetupDoesNotTurnTheToolOnOnAnOlderServer(t *testing.T) {
	bundleToolCarried(t)
	for _, tc := range []struct {
		name   string
		change func(*serverSetupState)
	}{
		{"legacy", func(s *serverSetupState) { s.Origin = "legacy" }},
		{"extension", func(s *serverSetupState) { s.CompletedAt = "2026-12-01T10:00:00Z"; s.Extension = true }},
		{"completed", func(s *serverSetupState) { s.CompletedAt = "2026-12-01T10:00:00Z" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, state := setupOperationFixture(t)
			state = s4FreshState(t, state)
			tc.change(&state)
			plan, err := f.panel.buildServerSetupPlan(context.Background(), state, serviceOperationActor{UserID: f.userID})
			if err != nil {
				t.Fatal(err)
			}
			if _, _, ok := s4ToolStep(plan); ok {
				t.Fatalf("%s: the plan turns the tool on: %+v", tc.name, plan.Steps)
			}
		})
	}
}

func TestS4SetupDoesNotTurnTheToolOnWhenTheEngineIsThere(t *testing.T) {
	bundleToolCarried(t)
	for _, tc := range []struct {
		name      string
		installed []string
	}{
		{"engine installed before setup", []string{"mariadb"}},
		{"tool already on", []string{core.DBManagerServiceID}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, state := setupOperationFixture(t)
			seedInstalledServices(f.agent, tc.installed...)
			plan := saveSetupPlanForTest(t, f, s4FreshState(t, state))
			if _, _, ok := s4ToolStep(plan); ok {
				t.Fatalf("the plan turns the tool on: %+v", plan.Steps)
			}
			// An installed tool's 1925 follows its door: a door that does not
			// listen is never let in by a review.
			if slices.Contains(plan.TCPPorts, panellisten.DBManagerPort) {
				t.Fatalf("1925 in the plan: %v", plan.TCPPorts)
			}
		})
	}
}

func TestS4SetupDoesNotTurnTheToolOnWithoutTheToolInThisBuild(t *testing.T) {
	f, state := setupOperationFixture(t)
	if dbmBuildRefusal() == "" {
		t.Skip("this test build carries the tool")
	}
	plan := saveSetupPlanForTest(t, f, s4FreshState(t, state))
	if _, _, ok := s4ToolStep(plan); ok {
		t.Fatalf("a build without the tool plans its turn-on: %+v", plan.Steps)
	}
}

func TestS4SetupTurnsTheToolOnDecisionTable(t *testing.T) {
	bundleToolCarried(t)
	fresh := serverSetupState{Origin: "fresh"}
	engine := func(id string) []serverSetupPlanStep {
		return []serverSetupPlanStep{{Kind: "dns"}, {Kind: "service", Target: "nginx"}, {Kind: "service", Target: id}, {Kind: "firewall"}}
	}
	for _, tc := range []struct {
		name      string
		state     serverSetupState
		steps     []serverSetupPlanStep
		installed map[string]bool
		want      bool
	}{
		{"new server installs MariaDB", fresh, engine("mariadb"), nil, true},
		{"new server installs PostgreSQL", fresh, engine("postgresql"), nil, true},
		{"new server, no database (DNS server)", fresh, []serverSetupPlanStep{{Kind: "dns"}, {Kind: "firewall"}}, nil, false},
		{"new server, web without a database", fresh, engine("php-fpm"), nil, false},
		{"legacy server", serverSetupState{Origin: "legacy"}, engine("mariadb"), nil, false},
		{"finished setup", serverSetupState{Origin: "fresh", CompletedAt: "2026-12-01T10:00:00Z"}, engine("mariadb"), nil, false},
		{"extension", serverSetupState{Origin: "fresh", Extension: true}, engine("mariadb"), nil, false},
		{"mail-only extension", serverSetupState{Origin: "fresh", ExtensionScope: serverSetupExtensionScopeMail}, engine("mariadb"), nil, false},
		{"tool installed", fresh, engine("mariadb"), map[string]bool{core.DBManagerServiceID: true}, false},
		{"unknown origin", serverSetupState{}, engine("mariadb"), nil, false},
	} {
		if got := serverSetupTurnsOnDatabaseTool(tc.state, tc.steps, tc.installed); got != tc.want {
			t.Errorf("%s: %v, want %v", tc.name, got, tc.want)
		}
	}
	// A build without the tool: never.
	screens := dbManagerScreens
	dbManagerScreens = nil
	defer func() { dbManagerScreens = screens }()
	if serverSetupTurnsOnDatabaseTool(fresh, engine("mariadb"), nil) {
		t.Error("a build without the tool's screens turns it on")
	}
}

// A plan reviewed under another build (the panel was updated since) starts
// nothing for the step: the review must be made again.
func TestS4APlanFromAnotherBuildStartsNothing(t *testing.T) {
	bundleToolCarried(t)
	f, _ := setupOperationFixture(t)
	step := serverSetupExecutionStep{
		serverSetupPlanStep: serverSetupPlanStep{ID: "09-database_tool", Kind: "database_tool", Target: core.DBManagerServiceID},
		RequestID:           strings.Repeat("c", 32), OwnerID: strings.Repeat("d", 32),
	}
	plan := serverSetupPlan{BuildCommit: previousSetupBuildForTest(), Actor: serviceOperationActor{UserID: f.userID}}
	done, err := f.panel.runServerSetupStep(context.Background(), plan, &step)
	if done || !errors.Is(err, errServerSetupBuildChanged) {
		t.Fatalf("done=%v err=%v", done, err)
	}
	var rows int
	if err := f.database.GetDB().QueryRow(`SELECT COUNT(*) FROM service_operations`).Scan(&rows); err != nil || rows != 0 {
		t.Fatalf("rows=%d err=%v", rows, err)
	}
	if f.agent.installCalls.Load() != 0 {
		t.Fatal("the tool was installed")
	}
}

func s4StepWithOperation(t *testing.T, f serviceOperationTestFixture, status, code string) serverSetupExecutionStep {
	t.Helper()
	step := serverSetupExecutionStep{
		serverSetupPlanStep: serverSetupPlanStep{ID: "09-database_tool", Kind: "database_tool", Target: core.DBManagerServiceID},
		RequestID:           strings.Repeat("e", 32), OwnerID: strings.Repeat("f", 32), Status: "running",
	}
	op, err := f.panel.createServiceOperationRequest(context.Background(), serviceOperationKindInstall, core.DBManagerServiceID, "", step.RequestID, serviceOperationActor{UserID: f.userID})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.database.GetDB().Exec(`UPDATE service_operations SET status=?, error_code=?, error_message=? WHERE id=?`, status, code, "test failure", op.ID); err != nil {
		t.Fatal(err)
	}
	return step
}

// A step resumed after a restart reads its own operation; nothing is
// installed twice. A succeeded install is "on".
func TestS4ResumedStepReadsItsOperation(t *testing.T) {
	bundleToolCarried(t)
	f, _ := setupOperationFixture(t)
	step := s4StepWithOperation(t, f, serviceOperationSucceeded, "")
	done, err := f.panel.runServerSetupStep(context.Background(), serverSetupPlan{BuildCommit: previousSetupBuildForTest()}, &step)
	if err != nil || !done || step.DatabaseTool == nil || step.DatabaseTool.State != serverSetupDatabaseToolOn {
		t.Fatalf("done=%v err=%v outcome=%+v", done, err, step.DatabaseTool)
	}
	if f.agent.installCalls.Load() != 0 {
		t.Fatal("installed again")
	}
}

func TestS4AFailedTurnOnLeavesTheEngineAndSaysTheFix(t *testing.T) {
	bundleToolCarried(t)
	t.Run("the Agent refused", func(t *testing.T) {
		f, _ := setupOperationFixture(t)
		step := s4StepWithOperation(t, f, serviceOperationFailed, string(dbmCodeNoEngine))
		done, err := f.panel.runServerSetupStep(context.Background(), serverSetupPlan{}, &step)
		outcome := step.DatabaseTool
		if err != nil || !done || outcome == nil || outcome.State != serverSetupDatabaseToolOff || outcome.Code != string(dbmCodeNoEngine) || outcome.Words == nil {
			t.Fatalf("done=%v err=%v outcome=%+v", done, err, outcome)
		}
		if !strings.Contains(outcome.Words["en"], "turn the tool on") || !strings.Contains(outcome.Words["tr"], "aracı çalıştırın") {
			t.Fatalf("no fix: %+v", outcome.Words)
		}
	})
	t.Run("another failure", func(t *testing.T) {
		f, _ := setupOperationFixture(t)
		step := s4StepWithOperation(t, f, serviceOperationFailed, "service_install_failed")
		done, err := f.panel.runServerSetupStep(context.Background(), serverSetupPlan{}, &step)
		outcome := step.DatabaseTool
		if err != nil || !done || outcome == nil || outcome.State != serverSetupDatabaseToolOff || outcome.Words == nil || !sameWords(outcome.Words, serverSetupDatabaseToolFailedWords) {
			t.Fatalf("done=%v err=%v outcome=%+v", done, err, outcome)
		}
	})
	t.Run("this build has no tool", func(t *testing.T) {
		f, _ := setupOperationFixture(t)
		pin := dbmCarriedPin
		dbmCarriedPin = func() (dbmanagerpin.Carried, bool) { return dbmanagerpin.Carried{}, false }
		defer func() { dbmCarriedPin = pin }()
		step := serverSetupExecutionStep{serverSetupPlanStep: serverSetupPlanStep{ID: "09-database_tool", Kind: "database_tool", Target: core.DBManagerServiceID}, RequestID: strings.Repeat("e", 32)}
		done, err := f.panel.runServerSetupStep(context.Background(), serverSetupPlan{}, &step)
		if err != nil || !done || step.DatabaseTool == nil || step.DatabaseTool.Code != string(dbmCodeNotCarried) {
			t.Fatalf("done=%v err=%v outcome=%+v", done, err, step.DatabaseTool)
		}
		if f.agent.installCalls.Load() != 0 {
			t.Fatal("installed")
		}
	})
	// The whole run: an error of the step is its outcome; the engine's step
	// stays done and setup goes on to its check. Nothing shows what the
	// turn-on came to (no operation of the step, the tool not installed), so
	// the outcome is "not known", never "off" (fix round of 14 December 2026,
	// B-S1).
	t.Run("the run goes on", func(t *testing.T) {
		f, state := setupOperationFixture(t)
		plan := saveSetupPlanForTest(t, f, s4FreshState(t, state))
		if _, _, ok := s4ToolStep(plan); !ok {
			t.Fatal("no turn-on step")
		}
		serverSetupRunners.Store(f.panel, true)
		t.Cleanup(func() { serverSetupRunners.Delete(f.panel) })
		response := postSetupStartForTest(t, f, plan.ID, strings.Repeat("9", 32))
		var execution serverSetupExecution
		if response.Code != 202 || json.Unmarshal(response.Body.Bytes(), &execution) != nil {
			t.Fatalf("start %d %s", response.Code, response.Body.String())
		}
		f.panel.serverSetupStepOverride = func(_ context.Context, step serverSetupExecutionStep) (bool, error, bool) {
			if step.Kind == "database_tool" {
				return false, errors.New("the install could not be admitted"), true
			}
			return true, nil, true
		}
		// One step per pass; then the final check (which waits here).
		for pass := 0; pass <= len(execution.Steps); pass++ {
			if _, err := f.panel.advanceServerSetupExecution(plan, &execution); err != nil {
				t.Logf("pass %d: %v", pass, err)
			}
		}
		for _, step := range execution.Steps {
			switch {
			case step.Kind == "database_tool":
				if step.Status != "succeeded" || step.DatabaseTool == nil || step.DatabaseTool.State != serverSetupDatabaseToolUnknown || step.DatabaseTool.Code != serverSetupDatabaseToolUnknownCode {
					t.Fatalf("tool step: %+v %+v", step, step.DatabaseTool)
				}
			case step.Kind == "service" && step.Target == "mariadb":
				if step.Status != "succeeded" {
					t.Fatalf("engine step: %+v", step)
				}
			}
		}
		if execution.Status == "failed" {
			t.Fatalf("setup failed: %+v", execution.Error)
		}
		if f.agent.installCalls.Load() != 0 {
			t.Fatal("something was installed")
		}
	})
}

func TestS4LeftAsTheAdministratorSetIt(t *testing.T) {
	bundleToolCarried(t)
	for _, installed := range []bool{false, true} {
		f, _ := setupOperationFixture(t)
		// The administrator's own turn-on in Components (another request).
		if _, err := f.panel.createServiceOperationRequest(context.Background(), serviceOperationKindInstall, core.DBManagerServiceID, "", strings.Repeat("7", 32), serviceOperationActor{UserID: f.userID}); err != nil {
			t.Fatal(err)
		}
		if _, err := f.database.GetDB().Exec(`UPDATE service_operations SET status='succeeded'`); err != nil {
			t.Fatal(err)
		}
		cached := dbmCachedInstalled
		dbmCachedInstalled = func(*Panel, context.Context) map[string]bool {
			return map[string]bool{"mariadb": true, core.DBManagerServiceID: installed}
		}
		step := serverSetupExecutionStep{serverSetupPlanStep: serverSetupPlanStep{ID: "09-database_tool", Kind: "database_tool", Target: core.DBManagerServiceID}, RequestID: strings.Repeat("e", 32)}
		done, err := f.panel.runServerSetupStep(context.Background(), serverSetupPlan{}, &step)
		dbmCachedInstalled = cached
		want := serverSetupDatabaseToolOff
		if installed {
			want = serverSetupDatabaseToolOn
		}
		if err != nil || !done || step.DatabaseTool == nil || step.DatabaseTool.State != want {
			t.Fatalf("installed=%v: done=%v err=%v outcome=%+v", installed, done, err, step.DatabaseTool)
		}
		if !installed && (step.DatabaseTool.Code != serverSetupDatabaseToolLeftCode || !sameWords(step.DatabaseTool.Words, serverSetupDatabaseToolLeftWords)) {
			t.Fatalf("left: %+v", step.DatabaseTool)
		}
		var rows int
		if err := f.database.GetDB().QueryRow(`SELECT COUNT(*) FROM service_operations`).Scan(&rows); err != nil || rows != 1 {
			t.Fatalf("a second turn-on: rows=%d err=%v", rows, err)
		}
	}
}

func TestS4AnEngineInstalledLaterDoesNotTurnItOn(t *testing.T) {
	bundleToolCarried(t)
	f := newServiceOperationTestFixture(t)
	recorder, queued := postServiceInstall(t, f, "mariadb")
	if recorder.Code != 202 || queued == nil {
		t.Fatalf("mariadb: %d %s", recorder.Code, recorder.Body.String())
	}
	// The test Agent's scan does not report the engine running, so the
	// operation may end either way; what matters is what was installed.
	deadline := time.Now().Add(5 * time.Second)
	for {
		op, _ := getServiceOperation(t, f.panel, f.userID, queued.ID)
		if op != nil && (op.Status == serviceOperationSucceeded || op.Status == serviceOperationFailed) {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("the install did not end: %+v", op)
		}
		time.Sleep(20 * time.Millisecond)
	}
	if !installedForTest(f.agent, "mariadb") || installedForTest(f.agent, core.DBManagerServiceID) {
		t.Fatal("installing an engine turned the tool on")
	}
}

// The setup child's firewall sync keeps 1925 only for the turn-on step (or
// after it turned the tool on), and only while the door listens; the setup's
// check never waits on 1925.
func TestS4SetupLetsPort1925InOnlyThroughTheTurnOn(t *testing.T) {
	toolStep := serverSetupExecutionStep{serverSetupPlanStep: serverSetupPlanStep{Kind: "database_tool", Target: core.DBManagerServiceID}, Status: "running"}
	otherStep := serverSetupExecutionStep{serverSetupPlanStep: serverSetupPlanStep{Kind: "service", Target: "nginx"}, Status: "running"}
	listening := []int{1923, 80, panellisten.DBManagerPort}
	closed := []int{1923, 80}
	execution := serverSetupExecution{Steps: []serverSetupExecutionStep{otherStep, toolStep}}
	if !serverSetupDatabaseToolPortAllowed(execution, toolStep, listening) {
		t.Fatal("the turn-on with a listening door cannot keep 1925")
	}
	if serverSetupDatabaseToolPortAllowed(execution, toolStep, closed) {
		t.Fatal("1925 kept for a door that does not listen")
	}
	if serverSetupDatabaseToolPortAllowed(execution, otherStep, listening) {
		t.Fatal("another child keeps 1925 before the tool is on")
	}
	done := toolStep
	done.Status, done.DatabaseTool = "succeeded", &serverSetupDatabaseToolOutcome{State: serverSetupDatabaseToolOn}
	if !serverSetupDatabaseToolPortAllowed(serverSetupExecution{Steps: []serverSetupExecutionStep{done, otherStep}}, otherStep, listening) {
		t.Fatal("a child after the turn-on drops a listening door's 1925")
	}
	off := toolStep
	off.Status, off.DatabaseTool = "succeeded", serverSetupDatabaseToolOffFor("")
	if serverSetupDatabaseToolPortAllowed(serverSetupExecution{Steps: []serverSetupExecutionStep{off, otherStep}}, otherStep, listening) {
		t.Fatal("1925 kept after a turn-on that failed")
	}
	status := transport.FirewallStatusResponse{EngineAvailable: true, Enabled: true, PersistenceState: "ready", SSHPorts: []int{22}, TCPPorts: []int{22, 1923, 80}}
	if !setupFirewallReady(status, []string{core.DBManagerServiceID}, 1923) {
		t.Fatal("the setup's check waits on the tool's 1925")
	}
}
