package main

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/hostcmd"
	"github.com/alicelik/celikpanel/internal/transport"
)

// What the Agent answers when dpkg refuses a change: its own output, then the
// sentence with the command (cmd/agent packageManagerCommandFailure).
func refusedByDpkg(kind string, repair hostcmd.PackageRepair) string {
	output := "E: dpkg was interrupted, you must manually run 'sudo dpkg --configure -a' to correct the problem."
	if repair.Missing {
		output = "E: Unmet dependencies. Try 'apt --fix-broken install' with no packages (or specify a solution)."
	} else if !repair.Interrupted {
		output = "Reading package lists...\nSetting up redis-server (5:7.0.15) ...\ndpkg: error processing package redis-server (--configure):\n package is in a very bad inconsistent state; you should\n reinstall it before attempting configuration"
	}
	return "package " + kind + " failed: exit status 100: " + output + "\n" + repair.Sentence()
}

var dpkgRefusals = []struct {
	repair          hostcmd.PackageRepair
	reason, command string
}{
	{hostcmd.PackageRepair{Interrupted: true}, "package_manager_interrupted", "sudo dpkg --configure -a"},
	{hostcmd.PackageRepair{Reinstall: []string{"redis-server"}}, "package_reinstall_required", "sudo apt-get install --reinstall redis-server"},
	{hostcmd.PackageRepair{Reinstall: []string{"redis-server", "libssl3:amd64"}}, "package_reinstall_required", "sudo apt-get install --reinstall redis-server libssl3:amd64"},
	{hostcmd.PackageRepair{Missing: true}, "package_dependencies_missing", "sudo apt-get install --fix-broken"},
	{hostcmd.PackageRepair{Missing: true, Interrupted: true, Reinstall: []string{"redis-server"}}, "package_dependencies_missing", "sudo dpkg --configure -a; sudo apt-get install --fix-broken"},
}

// An install dpkg refuses: the durable row, and the setup step that reads it,
// carry the state's own reason and the command that works.
func TestARefusedInstallCarriesTheCommandThatWorks(t *testing.T) {
	for _, test := range dpkgRefusals {
		fixture, agent := newMailProfileTestFixture(t)
		agent.serviceOperationTestAgent.mu.Lock()
		agent.serviceOperationTestAgent.installError = refusedByDpkg("install", test.repair)
		agent.serviceOperationTestAgent.mu.Unlock()
		recorder, queued := postMailProfile(t, fixture, "webmail", mustServiceOperationRequestID(t))
		if recorder.Code != http.StatusAccepted {
			t.Fatalf("profile status=%d body=%s", recorder.Code, recorder.Body.String())
		}
		failed, _ := waitForServiceOperation(t, fixture.panel, fixture.userID, queued.ID, serviceOperationFailed)
		if failed.Error == nil || failed.Error.Reason != test.reason || failed.Error.RepairCommand != test.command {
			t.Fatalf("%s: failed install=%+v", test.reason, failed.Error)
		}
		if !test.repair.Interrupted && !test.repair.Missing && !strings.HasSuffix(failed.Error.Detail, "you should reinstall it before attempting configuration") {
			t.Fatalf("the sentence is cut: %q", failed.Error.Detail)
		}
		if strings.Contains(failed.Error.Detail, "An earlier package installation") {
			t.Fatalf("the detail repeats our own sentence: %q", failed.Error.Detail)
		}
		step := serverSetupExecutionStep{serverSetupPlanStep: serverSetupPlanStep{ID: "05-mail_profile", Kind: "mail_profile"}}
		got := serverSetupFailureForStep(step, &serverSetupChildFailure{Code: failed.Error.Code, Message: failed.Error.Message,
			Component: failed.Error.Component, Step: failed.Error.Step, Detail: failed.Error.Detail,
			Reason: failed.Error.Reason, RepairCommand: failed.Error.RepairCommand})
		if got.Reason != test.reason || got.RepairCommand != test.command {
			t.Fatalf("setup failure=%+v", got)
		}
	}
	// A command this product does not write is not offered from a stored row.
	stored := `{"failure":{"component":"nginx","step":"package_install","repair_command":"sudo rm -rf /"}}`
	if guidance, ok := serviceFailureGuidanceFromResult(stored); !ok || guidance.RepairCommand != "" {
		t.Fatalf("guidance=%+v", guidance)
	}
}

// A removal dpkg refuses says the same, whether or not the service was
// stopped for it first.
func TestARefusedRemovalCarriesTheCommandThatWorks(t *testing.T) {
	for _, test := range dpkgRefusals {
		for _, stopped := range []bool{true, false} {
			f := newServiceOperationTestFixture(t)
			f.agent.installed["redis"] = true
			f.agent.uninstallAnswer = func(_ string, resp *transport.UninstallServiceResponse) {
				resp.Error = refusedByDpkg("removal", test.repair)
				resp.MutationApplied, resp.PartialSuccess = stopped, stopped
			}
			recorder := postServiceUninstall(t, f, `{"service_id":"redis"}`)
			var body apiErrorBody
			if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
				t.Fatalf("%d %s", recorder.Code, recorder.Body.String())
			}
			code := errCodeServiceUninstallRefused
			if stopped {
				code = errCodeServiceUninstallPartial
			}
			if body.Code != code || body.Reason != test.reason || body.Vars["command"] != test.command || body.MutationApplied != stopped {
				t.Fatalf("stopped=%v: %d %+v", stopped, recorder.Code, body)
			}
		}
	}
	// Any other failure keeps its own answer.
	f := newServiceOperationTestFixture(t)
	f.agent.installed["redis"] = true
	f.agent.uninstallAnswer = func(_ string, resp *transport.UninstallServiceResponse) {
		resp.Error = "package removal failed: exit status 100: E: Held packages"
		resp.MutationApplied, resp.PartialSuccess = true, true
	}
	var body apiErrorBody
	if err := json.Unmarshal(postServiceUninstall(t, f, `{"service_id":"redis"}`).Body.Bytes(), &body); err != nil ||
		body.Code != errCodeServiceUninstallPartial || body.Reason != "" || body.Vars != nil {
		t.Fatalf("body=%+v err=%v", body, err)
	}
}

// apt refuses a removal in its simulation when packages are missing: the typed
// refusal still says why and what to do.
func TestASimulationRefusedForMissingPackagesCarriesTheCommand(t *testing.T) {
	text := refusedByDpkg("removal", hostcmd.PackageRepair{Missing: true})
	f := newServiceOperationTestFixture(t)
	f.agent.installed["redis"] = true
	f.agent.uninstallAnswer = func(_ string, resp *transport.UninstallServiceResponse) {
		resp.Error, resp.ErrorCode = text, errCodeRemovalSimulationFailed
	}
	var body apiErrorBody
	if err := json.Unmarshal(postServiceUninstall(t, f, `{"service_id":"redis"}`).Body.Bytes(), &body); err != nil ||
		body.Code != errCodeServiceUninstallRefused || body.Reason != "package_dependencies_missing" || body.Vars["command"] != "sudo apt-get install --fix-broken" {
		t.Fatalf("body=%+v err=%v", body, err)
	}
	want := packageRepairNote{Reason: "package_dependencies_missing", Command: "sudo apt-get install --fix-broken"}
	// The removal's question and the install's say it too, before anything is pressed.
	if got := removalSimulationFrom("redis", transport.ServiceRemovalPreviewResponse{State: "unknown", Error: text}, nil); got.State != "unknown" || got.PackageRepair == nil || *got.PackageRepair != want {
		t.Fatalf("removal question %+v", got)
	}
	stubInstallPreview(t, func(transport.ServiceInstallPreviewRequest) (transport.ServiceInstallPreviewResponse, error) {
		return transport.ServiceInstallPreviewResponse{State: "failed", ErrorCode: "unmet_dependencies", Error: text}, nil
	})
	var answer serviceInstallPreviewAnswer
	if err := json.Unmarshal(installPreviewRequest(f.panel, http.MethodGet, "?step=nginx").Body.Bytes(), &answer); err != nil ||
		answer.State != "unknown" || answer.PackageRepair == nil || *answer.PackageRepair != want {
		t.Fatalf("install question %+v err=%v", answer, err)
	}
}

// Setup's review says why it cannot read the updates, and a step that meets
// the state goes on to the refusal that ends it instead of asking for ever.
func TestSetupDoesNotWaitForMissingPackages(t *testing.T) {
	f, state := setupOperationFixture(t)
	f.panel.serverSetupInstallPreview = func(context.Context, transport.ServiceInstallPreviewRequest) (transport.ServiceInstallPreviewResponse, error) {
		return transport.ServiceInstallPreviewResponse{State: "failed", Error: refusedByDpkg("install", hostcmd.PackageRepair{Missing: true})}, nil
	}
	plan, err := f.panel.buildServerSetupPlan(context.Background(), state, serviceOperationActor{UserID: f.userID})
	if err != nil {
		t.Fatal(err)
	}
	if plan.CanStart || plan.PackageUpdatesState != "unknown" || plan.PackageRepair == nil || plan.PackageRepair.Command != "sudo apt-get install --fix-broken" {
		t.Fatalf("review %v %q %+v", plan.CanStart, plan.PackageUpdatesState, plan.PackageRepair)
	}
	step := serverSetupExecutionStep{serverSetupPlanStep: serverSetupPlanStep{ID: "01-service", Kind: "service", Target: "mariadb"}}
	if wait := f.panel.serverSetupPointUpdatesWait(context.Background(), plan, step); wait != nil {
		t.Fatalf("the step waits: %+v", wait)
	}
}

// Components removed together: the window names the command too, and nothing
// more is removed.
func TestARefusedGroupRemovalCarriesTheCommandThatWorks(t *testing.T) {
	for _, stopped := range []bool{true, false} {
		f := newServiceOperationTestFixture(t)
		f.agent.installed["postgresql"] = true
		f.agent.installed["phppgadmin"] = true
		f.agent.uninstallAnswer = func(_ string, resp *transport.UninstallServiceResponse) {
			resp.Error = refusedByDpkg("removal", hostcmd.PackageRepair{Interrupted: true})
			resp.MutationApplied, resp.PartialSuccess = stopped, stopped
		}
		recorder := postServiceUninstall(t, f, `{"service_id":"postgresql","remove_together":["phppgadmin"],"request_id":"`+mustServiceOperationRequestID(t)+`"}`)
		op := decodeServiceOperationEnvelope(t, recorder)
		if op == nil {
			t.Fatalf("%d %s", recorder.Code, recorder.Body.String())
		}
		failed, _ := waitForServiceOperation(t, f.panel, f.userID, op.ID, serviceOperationFailed)
		if failed.Error == nil || failed.Error.Code != "removal_failed" || failed.Error.Component != "phppgadmin" ||
			failed.Error.Step != serviceFailureStepPackageRemove ||
			failed.Error.Reason != "package_manager_interrupted" || failed.Error.RepairCommand != "sudo dpkg --configure -a" {
			t.Fatalf("stopped=%v: %+v", stopped, failed.Error)
		}
		if events := uninstallEvents(f.agent.capturedMutationEvents()); slices.Contains(events, "uninstall:postgresql") {
			t.Fatalf("more was removed: %v", events)
		}
	}
}
