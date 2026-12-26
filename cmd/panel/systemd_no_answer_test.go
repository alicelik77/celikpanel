package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/hostplatform"
	"github.com/alicelik/celikpanel/internal/transport"
)

// The refusal as it crosses the Agent's RPC: only its text arrives.
const noAnswerRefusal = "detect host platform: systemd, the server's system manager, did not answer in time; whether it is ready is not known yet"

func TestTheAgentsSentenceIsTheOneThePanelReads(t *testing.T) {
	if noAnswerRefusal != "detect host platform: "+hostplatform.ErrNoAnswer.Error() || !hostplatform.SaysNoAnswer(noAnswerRefusal) {
		t.Fatalf("the Agent says %q", hostplatform.ErrNoAnswer)
	}
}

// 25 December 2026: an update check whose question to systemd had no answer
// said "not supported". It is not known yet, and the page says why.
func TestAnUpdateCheckWithoutAnAnswerFromSystemdIsNotKnownYet(t *testing.T) {
	withSystemUpdateBuild(t)
	for name, prepare := range map[string]func(*testing.T) (*Panel, *systemUpdateTestAgent){
		"the host's identity": func(t *testing.T) (*Panel, *systemUpdateTestAgent) {
			return startingHostPanel(t, noAnswerRefusal)
		},
		"the Agent's own check": func(t *testing.T) (*Panel, *systemUpdateTestAgent) {
			f := newServiceOperationTestFixture(t)
			agent := newSystemUpdateTestAgent()
			agent.check = transport.SystemUpdateCheckResponse{Error: noAnswerRefusal + "; check for updates again in a few minutes"}
			attachTestAgent(t, f, agent)
			return f.panel, agent
		},
	} {
		t.Run(name, func(t *testing.T) {
			panel, _ := prepare(t)
			recorder := httptest.NewRecorder()
			panel.handlePanelUpdateCheck(recorder, systemUpdateRequest(http.MethodGet, panelUpdateCheckPath, "", roleAdmin))
			var body apiErrorBody
			if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if recorder.Code != http.StatusServiceUnavailable || body.Code != panelUpdateHostStartingCode || body.Reason != hostStartingReasonNoAnswer || strings.Contains(body.Error, "starting") {
				t.Fatalf("%d %s", recorder.Code, recorder.Body.String())
			}
			if kept, ok := panel.loadPanelUpdateDiscovery(context.Background()); !ok || kept.ReasonCode != panelUpdateReasonTimeout {
				t.Fatalf("the kept result: %+v (%v)", kept, ok)
			}
		})
	}
}

func noAnswerStepError() error {
	return fmt.Errorf("%w: setup child: %w", errAgentRPCPlatformIdentityUnavailable, errors.New("read HostPlatform: "+noAnswerRefusal))
}

// A setup step meets the same silence: it waits, is asked again and goes on;
// past the bound it stops with systemd's name, not the package manager's.
func TestServerSetupStepWaitsForASystemdWithoutAnAnswer(t *testing.T) {
	f, state := setupOperationFixture(t)
	plan := saveSetupPlanForTest(t, f, state)
	serverSetupRunners.Store(f.panel, true)
	t.Cleanup(func() { serverSetupRunners.Delete(f.panel) })
	response := postSetupStartForTest(t, f, plan.ID, strings.Repeat("9", 32))
	var execution serverSetupExecution
	if response.Code != 202 || json.Unmarshal(response.Body.Bytes(), &execution) != nil {
		t.Fatalf("start %d %s", response.Code, response.Body.String())
	}
	silent := true
	f.panel.serverSetupStepOverride = func(context.Context, serverSetupExecutionStep) (bool, error, bool) {
		if silent {
			return true, noAnswerStepError(), true
		}
		return true, nil, true
	}
	since := ""
	for pass := 0; pass < 2; pass++ {
		if _, err := f.panel.advanceServerSetupExecution(plan, &execution); err != nil {
			t.Fatal(err)
		}
		if execution.Status != "waiting" || execution.Error == nil || execution.Error.Code != serverSetupSystemdWaitingCode {
			t.Fatalf("pass %d: %s %+v", pass, execution.Status, execution.Error)
		}
		if since != "" && execution.HostStartingSince != since {
			t.Fatal("each question began a new wait, so the bound would never pass")
		}
		since = execution.HostStartingSince
	}
	waiting := execution
	waiting.Steps = append([]serverSetupExecutionStep(nil), execution.Steps...)
	silent = false
	if _, err := f.panel.advanceServerSetupExecution(plan, &execution); err != nil || execution.Steps[0].Status != "succeeded" || execution.HostStartingSince != "" {
		t.Fatalf("the step did not go on: %v %+v", err, execution)
	}
	waiting.HostStartingSince = time.Now().Add(-serverSetupHostStartingBound - time.Minute).UTC().Format(time.RFC3339Nano)
	held, err := serverSetupHostStartingWait(&waiting, time.Now(), noAnswerStepError())
	failure := serverSetupFailureForStep(waiting.Steps[0], err)
	if held || failure.Code != serverSetupSystemdNotAnsweringCode || !strings.Contains(failure.Message, "systemctl is-system-running") {
		t.Fatalf("past the bound: %v %+v", held, failure)
	}
}

// A component whose install ended without an answer blames systemd.
func TestAnInstallWithoutAnAnswerFromSystemdDoesNotBlameThePackageManager(t *testing.T) {
	failure := &serviceOperationFailure{Code: "service_install_failed", Message: "x", Cause: errors.New("service install: " + noAnswerRefusal)}
	annotateServiceOperationFailure("rspamd", "installing", failure)
	if failure.Step != serviceFailureStepSystemdNoAnswer || !strings.Contains(failure.Detail, "systemd") {
		t.Fatalf("%+v", failure)
	}
	raw, err := json.Marshal(withServiceFailureGuidance(nil, failure))
	if err != nil {
		t.Fatal(err)
	}
	if kept, ok := serviceFailureGuidanceFromResult(string(raw)); !ok || kept.Step != serviceFailureStepSystemdNoAnswer {
		t.Fatalf("read back: %+v (%v)", kept, ok)
	}
}

// The panel waits longer than the Agent asks (three questions of ten seconds).
func TestTheIdentityIsWaitedForLongerThanTheAgentAsks(t *testing.T) {
	const agentAsks = 35 * time.Second
	if agentRPCHostIdentityTimeout <= agentAsks || startupHostStartingAttempt < agentRPCHostIdentityTimeout ||
		agentRPCTimeouts["Agent.HostPlatform"] < agentRPCHostIdentityTimeout || agentRPCTimeouts["Agent.CheckSystemUpdate"] < 70*time.Second+agentAsks {
		t.Fatal("the panel gives up before the Agent's own answer")
	}
	recorder := httptest.NewRecorder()
	writeServerError(recorder, noAnswerStepError())
	var body apiErrorBody
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil || recorder.Code != http.StatusServiceUnavailable || body.Code != errCodeHostStarting || body.Reason != hostStartingReasonNoAnswer {
		t.Fatalf("%d %s", recorder.Code, recorder.Body.String())
	}
}
