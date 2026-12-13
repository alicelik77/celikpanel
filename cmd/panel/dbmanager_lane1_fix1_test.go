package main

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/panellisten"
	"github.com/alicelik/celikpanel/internal/transport"
)

// The fix round after the two reviews of the database tool's lane (14
// December 2026): the setup's firewall rule for port 1925 tested where it is
// used (decision 3 and B-M9), what "decided before" counts (A-M6 and B-M2),
// and what an error of the tool's step records (B-S1 and A-M7).

// s4FirewallFixture saves a running setup execution of two steps, the
// engine's install and the tool's turn-on, with running the index of the
// step that runs now, and returns the operation of that step.
func s4FirewallFixture(t *testing.T, f serviceOperationTestFixture, tcp []int, running int) (serviceOperation, serverSetupExecution) {
	t.Helper()
	steps := []serverSetupPlanStep{
		{ID: "04-service", Kind: "service", Target: "mariadb"},
		{ID: "09-database_tool", Kind: "database_tool", Target: core.DBManagerServiceID},
	}
	plan := serverSetupPlan{Version: serverSetupPlanVersion, Revision: 1, Purpose: "web", Steps: steps, CanStart: true, PreserveSSH: true, PersistFirewall: true,
		TCPPorts: tcp, UDPPorts: []int{}, ContactEmail: "setup-private@example.test", BuildCommit: strings.TrimSpace(buildCommit),
		Draft: serverSetupDraft{Purpose: "web", DNSMode: "external", PanelDomain: "panel.example.test"}}
	plan.Actor = serviceOperationActor{UserID: f.userID}
	plan.ID = serverSetupPlanIdentity(plan)
	raw, _ := json.Marshal(plan)
	if _, err := f.database.GetDB().Exec(`INSERT INTO server_setup_plans(id,revision,plan_json,requested_by,created_at) VALUES(?,?,?,?,?)`, plan.ID, 1, string(raw), f.userID, "now"); err != nil {
		t.Fatal(err)
	}
	execution := serverSetupExecution{ID: strings.Repeat("c", 32), RequestID: strings.Repeat("c", 32), PlanID: plan.ID, Status: "running"}
	for index, step := range steps {
		status := "succeeded"
		switch {
		case index == running:
			status = "running"
		case index > running:
			status = "pending"
		}
		execution.Steps = append(execution.Steps, serverSetupExecutionStep{serverSetupPlanStep: step, Status: status,
			RequestID: serverSetupID(execution.ID, step.ID, "request"), OwnerID: serverSetupID(execution.ID, step.ID, "owner")})
	}
	raw, _ = json.Marshal(execution)
	if _, err := f.database.GetDB().Exec(`INSERT INTO server_setup_executions(id,request_id,plan_id,status,execution_json,created_at,updated_at) VALUES(?,?,?,?,?,?,?)`,
		execution.ID, execution.RequestID, plan.ID, execution.Status, string(raw), "now", "now"); err != nil {
		t.Fatal(err)
	}
	step := execution.Steps[running]
	return serviceOperation{ID: strings.Repeat("d", 32), RequestID: step.RequestID, Kind: serviceOperationKindInstall, ServiceID: step.Target, PackageName: step.Qualifier}, execution
}

// Decision 3 and B-M9: only the tool's own turn-on step (while the door
// listens NOW) lets port 1925 into a setup child's firewall list; a 1925 the
// review saw while the door listened never comes back by itself.
func TestSetupChildFirewallKeeps1925OnlyForTheTurnOnWhileTheDoorListens(t *testing.T) {
	reviewed := []int{22, 80, 443, panelPort()}
	listening := append(append([]int(nil), reviewed...), panellisten.DBManagerPort)
	status := transport.FirewallStatusResponse{Enabled: true, EngineAvailable: true, TCPPorts: reviewed, SSHPorts: []int{22}}

	t.Run("(a) a service child before the tool's step", func(t *testing.T) {
		f, _ := setupOperationFixture(t)
		op, _ := s4FirewallFixture(t, f, reviewed, 0)
		if _, _, err := f.panel.setupChildFirewallPorts(context.Background(), op, status, listening, nil); err == nil || !strings.Contains(err.Error(), "firewall requirements changed after setup review") {
			t.Fatalf("1925 kept by a child before the turn-on: %v", err)
		}
	})
	t.Run("(b) the turn-on step with the door listening", func(t *testing.T) {
		f, _ := setupOperationFixture(t)
		op, _ := s4FirewallFixture(t, f, reviewed, 1)
		tcp, _, err := f.panel.setupChildFirewallPorts(context.Background(), op, status, listening, nil)
		if err != nil || !slices.Contains(tcp, panellisten.DBManagerPort) {
			t.Fatalf("the turn-on lost 1925: %v %v", tcp, err)
		}
	})
	t.Run("(c) the turn-on step with the door not listening", func(t *testing.T) {
		f, _ := setupOperationFixture(t)
		op, _ := s4FirewallFixture(t, f, reviewed, 1)
		tcp, _, err := f.panel.setupChildFirewallPorts(context.Background(), op, status, reviewed, nil)
		if err != nil || slices.Contains(tcp, panellisten.DBManagerPort) {
			t.Fatalf("1925 kept for a door that does not listen: %v %v", tcp, err)
		}
	})
	t.Run("(d) 1925 reviewed while the door listened, the tool turned off since", func(t *testing.T) {
		f, _ := setupOperationFixture(t)
		op, _ := s4FirewallFixture(t, f, listening, 0)
		applied := status
		applied.TCPPorts = listening
		tcp, _, err := f.panel.setupChildFirewallPorts(context.Background(), op, applied, reviewed, nil)
		if err != nil || slices.Contains(tcp, panellisten.DBManagerPort) {
			t.Fatalf("a reviewed 1925 came back with nothing listening: %v %v", tcp, err)
		}
		// While the door listens, the reviewed 1925 stays.
		tcp, _, err = f.panel.setupChildFirewallPorts(context.Background(), op, applied, listening, nil)
		if err != nil || !slices.Contains(tcp, panellisten.DBManagerPort) {
			t.Fatalf("a reviewed 1925 of a listening door was dropped: %v %v", tcp, err)
		}
	})
}

// s4OldToolStep saves an earlier execution of this first setup whose tool
// step has an operation in status (code its error), as a setup child of that
// run: its own request identity.
func s4OldToolStep(t *testing.T, f serviceOperationTestFixture, id, status, code string) {
	t.Helper()
	planID := strings.Repeat(id, 32)
	if _, err := f.database.GetDB().Exec(`INSERT INTO server_setup_plans(id,revision,plan_json,requested_by,created_at) VALUES(?,?,?,?,?)`, planID, 1, "{}", f.userID, "now"); err != nil {
		t.Fatal(err)
	}
	execution := serverSetupExecution{ID: strings.Repeat(id, 32), RequestID: strings.Repeat(id, 32), PlanID: planID, Status: "failed"}
	step := serverSetupPlanStep{ID: "09-database_tool", Kind: "database_tool", Target: core.DBManagerServiceID}
	execution.Steps = []serverSetupExecutionStep{{serverSetupPlanStep: step, Status: "failed",
		RequestID: serverSetupID(execution.ID, step.ID, "request"), OwnerID: serverSetupID(execution.ID, step.ID, "owner")}}
	raw, _ := json.Marshal(execution)
	if _, err := f.database.GetDB().Exec(`INSERT INTO server_setup_executions(id,request_id,plan_id,status,execution_json,created_at,updated_at) VALUES(?,?,?,?,?,?,?)`,
		execution.ID, execution.RequestID, planID, execution.Status, string(raw), "now", "now"); err != nil {
		t.Fatal(err)
	}
	op, err := f.panel.createServiceOperationRequest(context.Background(), serviceOperationKindInstall, core.DBManagerServiceID, "", execution.Steps[0].RequestID, serviceOperationActor{UserID: f.userID})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.database.GetDB().Exec(`UPDATE service_operations SET status=?, error_code=?, error_message=? WHERE id=?`, status, code, "test", op.ID); err != nil {
		t.Fatal(err)
	}
}

// s4AuditRow writes an audit row as a removal in Components writes it.
func s4AuditRow(t *testing.T, f serviceOperationTestFixture, action string) {
	t.Helper()
	if _, err := f.database.GetDB().Exec(`INSERT INTO audit_logs (user_id, action, resource_type) VALUES (?, ?, 'service')`, f.userID, action); err != nil {
		t.Fatal(err)
	}
}

// A-M6 with B-M2: "decided before" is a PERSON's turn-on or turn-off of the
// tool on this server; the tool step of an earlier plan of this same first
// setup is not, in any state.
func TestS4OnlyAPersonsTurnOnOrOffIsADecision(t *testing.T) {
	bundleToolCarried(t)
	own := strings.Repeat("e", 32)
	for _, earlier := range []struct{ name, status, code string }{
		{"an earlier plan's turn-on that failed", serviceOperationFailed, "service_install_failed"},
		{"an earlier plan's turn-on refused at admission", serviceOperationFailed, errCodeServiceOperationBusy},
		{"an abandoned earlier plan's turn-on", serviceOperationQueued, ""},
		{"an earlier plan's turn-on that succeeded", serviceOperationSucceeded, ""},
	} {
		t.Run(earlier.name, func(t *testing.T) {
			f, _ := setupOperationFixture(t)
			s4OldToolStep(t, f, "1", earlier.status, earlier.code)
			decided, _, err := serverSetupDatabaseToolDecided(f.panel, context.Background(), own)
			if err != nil || decided {
				t.Fatalf("the setup's own earlier attempt counted as a person's decision: %v %v", decided, err)
			}
		})
	}
	t.Run("the step's own operation", func(t *testing.T) {
		f, _ := setupOperationFixture(t)
		if _, err := f.panel.createServiceOperationRequest(context.Background(), serviceOperationKindInstall, core.DBManagerServiceID, "", own, serviceOperationActor{UserID: f.userID}); err != nil {
			t.Fatal(err)
		}
		if decided, _, err := serverSetupDatabaseToolDecided(f.panel, context.Background(), own); err != nil || decided {
			t.Fatalf("its own operation: %v %v", decided, err)
		}
	})
	for _, person := range []struct {
		name string
		set  func(t *testing.T, f serviceOperationTestFixture)
	}{
		{"a turn-on in Components", func(t *testing.T, f serviceOperationTestFixture) {
			if _, err := f.panel.createServiceOperationRequest(context.Background(), serviceOperationKindInstall, core.DBManagerServiceID, "", strings.Repeat("7", 32), serviceOperationActor{UserID: f.userID}); err != nil {
				t.Fatal(err)
			}
		}},
		{"a turn-off in Components", func(t *testing.T, f serviceOperationTestFixture) {
			s4AuditRow(t, f, "service.uninstall:"+core.DBManagerServiceID)
		}},
		{"a turn-off that ended partly", func(t *testing.T, f serviceOperationTestFixture) {
			s4AuditRow(t, f, "service.uninstall.partial:"+core.DBManagerServiceID+" — the firewall was not updated")
		}},
		{"a turn-off that did not finish", func(t *testing.T, f serviceOperationTestFixture) {
			s4AuditRow(t, f, "service.uninstall.failed:"+core.DBManagerServiceID+" — the agent did not answer")
		}},
		{"a removal that took the tool along", func(t *testing.T, f serviceOperationTestFixture) {
			if _, err := f.panel.createServiceOperationRequestWithState(context.Background(), serviceOperationKindRemoveTogether, "mariadb",
				core.RemoveTogetherQualifier([]string{core.DBManagerServiceID, "mariadb"}), strings.Repeat("8", 32), serviceOperationActor{UserID: f.userID}, "queued", "{}"); err != nil {
				t.Fatal(err)
			}
		}},
	} {
		t.Run(person.name, func(t *testing.T) {
			f, _ := setupOperationFixture(t)
			s4OldToolStep(t, f, "1", serviceOperationFailed, "service_install_failed")
			person.set(t, f)
			if decided, _, err := serverSetupDatabaseToolDecided(f.panel, context.Background(), own); err != nil || !decided {
				t.Fatalf("a person's decision did not count: %v %v", decided, err)
			}
		})
	}
	// Another audit row does not count.
	f, _ := setupOperationFixture(t)
	s4AuditRow(t, f, "service.uninstall:"+core.DBManagerServiceID+"x")
	s4AuditRow(t, f, "service.uninstall.failed:"+core.DBManagerServiceID+"x — another component")
	s4AuditRow(t, f, "service.install:"+core.DBManagerServiceID)
	if decided, _, err := serverSetupDatabaseToolDecided(f.panel, context.Background(), own); err != nil || decided {
		t.Fatalf("an unrelated row counted: %v %v", decided, err)
	}
}

// B-S1 and A-M7: an error of the tool's step that is not a verified failure
// of the turn-on is read from the step's own operation and the installed set.
func TestS4AnErrorOfTheToolStepRecordsWhatIsKnown(t *testing.T) {
	bundleToolCarried(t)
	toolStep := func() serverSetupExecutionStep {
		return serverSetupExecutionStep{serverSetupPlanStep: serverSetupPlanStep{ID: "09-database_tool", Kind: "database_tool", Target: core.DBManagerServiceID},
			RequestID: strings.Repeat("e", 32), OwnerID: strings.Repeat("f", 32), Status: "running"}
	}
	cached := dbmCachedInstalled
	t.Cleanup(func() { dbmCachedInstalled = cached })
	notInstalled := func(*Panel, context.Context) map[string]bool { return nil }

	t.Run("an error after a child that succeeded: on", func(t *testing.T) {
		f, _ := setupOperationFixture(t)
		step := s4StepWithOperation(t, f, serviceOperationSucceeded, "")
		dbmCachedInstalled = notInstalled
		if !f.panel.serverSetupSoftStep(context.Background(), &step, errors.New("the answer did not arrive")) || step.DatabaseTool == nil || step.DatabaseTool.State != serverSetupDatabaseToolOn {
			t.Fatalf("outcome %+v", step.DatabaseTool)
		}
	})
	t.Run("an error with the tool installed: on", func(t *testing.T) {
		f, _ := setupOperationFixture(t)
		step := toolStep()
		dbmCachedInstalled = func(*Panel, context.Context) map[string]bool { return map[string]bool{core.DBManagerServiceID: true} }
		if !f.panel.serverSetupSoftStep(context.Background(), &step, errors.New("the answer did not arrive")) || step.DatabaseTool.State != serverSetupDatabaseToolOn {
			t.Fatalf("outcome %+v", step.DatabaseTool)
		}
	})
	t.Run("an error with nothing readable: not known", func(t *testing.T) {
		f, _ := setupOperationFixture(t)
		step := toolStep()
		dbmCachedInstalled = notInstalled
		if !f.panel.serverSetupSoftStep(context.Background(), &step, errors.New("the panel's database could not be read")) {
			t.Fatal("not a soft step")
		}
		outcome := step.DatabaseTool
		if outcome == nil || outcome.State != serverSetupDatabaseToolUnknown || outcome.Code != serverSetupDatabaseToolUnknownCode || outcome.Words == nil ||
			outcome.Words.EN != "The database engine is installed. Whether the database tool was turned on is not known; Components shows its state and turns it on." ||
			outcome.Words.TR != "Veritabanı motoru kuruldu. Veritabanı aracının çalıştırılıp çalıştırılmadığı bilinmiyor; Bileşenler aracın durumunu gösterir ve onu çalıştırır." {
			t.Fatalf("outcome %+v", outcome)
		}
		if strings.Contains(outcome.Words.EN, "did not finish") {
			t.Fatal("an unknown result is called a failure")
		}
	})
	t.Run("a verified failure: off, as before", func(t *testing.T) {
		f, _ := setupOperationFixture(t)
		step := s4StepWithOperation(t, f, serviceOperationFailed, string(dbmCodeNoEngine))
		dbmCachedInstalled = notInstalled
		if !f.panel.serverSetupSoftStep(context.Background(), &step, errors.New("after the failure")) || step.DatabaseTool.State != serverSetupDatabaseToolOff || step.DatabaseTool.Code != string(dbmCodeNoEngine) {
			t.Fatalf("outcome %+v", step.DatabaseTool)
		}
	})
	t.Run("A-M7: the licence kept it from starting: its own sentence", func(t *testing.T) {
		f, _ := setupOperationFixture(t)
		step := toolStep()
		dbmCachedInstalled = notInstalled
		f.panel.serverSetupSoftStep(context.Background(), &step, errServerSetupLicenseRequired)
		licence := dbmStateOf(dbmCodeLicence, dbmReaderAdmin, 0, 0).Words
		if step.DatabaseTool.State != serverSetupDatabaseToolOff || step.DatabaseTool.Words == nil || *step.DatabaseTool.Words != licence || *step.DatabaseTool.Words == serverSetupDatabaseToolFailedWords {
			t.Fatalf("outcome %+v", step.DatabaseTool)
		}
		if words := serverSetupDatabaseToolOffFor(serverSetupLicenceRequiredCode).Words; *words != licence {
			t.Fatalf("a failed turn-on with the licence's code: %+v", words)
		}
	})
}
