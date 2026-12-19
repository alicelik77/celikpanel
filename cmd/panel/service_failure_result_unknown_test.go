package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/rpc"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// Finding D4-1 (Debian 13 first setup, 19 Dec 2026): the Finish of the mail
// TLS sub-step was answered with another request's job. The Panel could not
// confirm its own result and stopped; the screen then told the owner to check
// the reason on the server, where nothing needed repair. These tests carry the
// real error chain to the guidance the API returns, and keep every other cause
// on the guidance it had.

// foreignFinishMailProfileAgent ends the mail TLS job as the real Agent would
// and then answers Finish with another request's running job, as the Agent
// does when another runtime holds the lease
// (cmd/agent/service_mutation_rpc.go, "owned by another request").
type foreignFinishMailProfileAgent struct {
	*mailProfileTestAgent
}

func (a *foreignFinishMailProfileAgent) FinishServiceMutation(
	req *ServiceOperationMutationFinishRequest,
	resp *ServiceOperationMutationResponse,
) error {
	a.serviceOperationTestAgent.mu.Lock()
	job := a.serviceOperationTestAgent.mutationJobs[req.RequestID]
	kind := ""
	if job != nil {
		kind = job.Kind
	}
	a.serviceOperationTestAgent.mu.Unlock()
	if err := a.serviceOperationTestAgent.FinishServiceMutation(req, resp); err != nil || kind != "mail_tls_sync" {
		return err
	}
	resp.Job = &ServiceOperationMutationJob{
		RequestID: strings.Repeat("7", 32),
		OwnerID:   strings.Repeat("8", 32),
		Kind:      "panel-certificate-activation",
		Target:    "server.dc13.test",
		Status:    agentMutationRunning,
		Phase:     "running",
	}
	resp.Error = "service mutation lease is owned by another request"
	return nil
}

func attachForeignFinishMailProfileAgent(t *testing.T, panel *Panel, agent *foreignFinishMailProfileAgent) {
	t.Helper()
	server := rpc.NewServer()
	if err := server.RegisterName("Agent", agent); err != nil {
		t.Fatalf("register agent: %v", err)
	}
	connector := func(ctx context.Context) (*rpc.Client, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		serverConn, clientConn := net.Pipe()
		go server.ServeConn(serverConn)
		return rpc.NewClient(clientConn), nil
	}
	client, err := connector(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	panel.agentClient = transport.NewReconnectingClientWithContextConnector(client, connector)
	t.Cleanup(func() { _ = client.Close() })
}

func TestMailTLSFinishAboutAnotherRequestSaysStartAgain(t *testing.T) {
	fixture, base := newMailProfileTestFixture(t)
	attachForeignFinishMailProfileAgent(t, fixture.panel, &foreignFinishMailProfileAgent{mailProfileTestAgent: base})

	recorder, queued := postMailProfile(t, fixture, "webmail", mustServiceOperationRequestID(t))
	if recorder.Code != http.StatusAccepted {
		t.Fatalf("profile status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	failed, body := waitForServiceOperation(t, fixture.panel, fixture.userID, queued.ID, serviceOperationFailed)
	const line = "mail TLS synchronization: durable mail_tls_sync terminal state is uncertain: " +
		"agent service mutation response identity does not match the requested durable operation"
	if failed.Error == nil || failed.Error.Code != "mail_profile_install_failed" ||
		failed.Error.Component != "webmail" || failed.Error.Step != serviceFailureStepResultUnknown ||
		failed.Error.Detail != line {
		t.Fatalf("failed profile error=%+v body=%s", failed.Error, body)
	}
	if !strings.Contains(body, `"step":"result_unknown"`) {
		t.Fatalf("the API answer does not carry the step: %s", body)
	}

	// The first setup's card reads the same fields from its child.
	step := serverSetupExecutionStep{serverSetupPlanStep: serverSetupPlanStep{ID: "05-mail_profile", Kind: "mail_profile", Target: "webmail"}}
	setup := serverSetupFailureForStep(step, &serverSetupChildFailure{
		Code: failed.Error.Code, Message: failed.Error.Message,
		Component: failed.Error.Component, Step: failed.Error.Step, Detail: failed.Error.Detail,
	})
	if setup.Step != serviceFailureStepResultUnknown || setup.Detail != line {
		t.Fatalf("setup failure=%+v", setup)
	}

	// The profile card says it as well, from the same durable row.
	proofs, err := fixture.panel.latestMailProfileAttemptProofs(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if proof := proofs["webmail"]; proof.Status != mailProfileAttemptFailed || !proof.Unconfirmed {
		t.Fatalf("webmail attempt=%+v", proof)
	}
}

func TestVerifiedMailTLSFailureKeepsConfigureGuidance(t *testing.T) {
	fixture, agent := newMailProfileTestFixture(t)
	agent.tlsError = "TLS failed"
	recorder, queued := postMailProfile(t, fixture, "webmail", mustServiceOperationRequestID(t))
	if recorder.Code != http.StatusAccepted {
		t.Fatalf("profile status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	failed, body := waitForServiceOperation(t, fixture.panel, fixture.userID, queued.ID, serviceOperationFailed)
	if failed.Error == nil || failed.Error.Step != serviceFailureStepConfigure || failed.Error.Detail == "" {
		t.Fatalf("failed profile error=%+v body=%s", failed.Error, body)
	}
	proofs, err := fixture.panel.latestMailProfileAttemptProofs(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if proof := proofs["webmail"]; proof.Status != mailProfileAttemptFailed || proof.Unconfirmed {
		t.Fatalf("webmail attempt=%+v", proof)
	}
}

func TestOnlyTheForeignFinishOfMailTLSIsAnUnconfirmedResult(t *testing.T) {
	phase := mailProfilePhase("webmail", "mail-tls")
	statusMismatch := fmt.Errorf("finish durable agent mutation: %w", errors.Join(
		errors.New("simulated FinishServiceMutation response loss"),
		fmt.Errorf("reconcile terminal status: %w", errAgentMutationIdentityMismatch),
	))
	for _, item := range []struct {
		name    string
		failure *serviceOperationFailure
		step    string
	}{
		{"foreign finish of mail TLS", mailTLSSyncFailure(fmt.Errorf("mail TLS synchronization: %w",
			&agentMutationTerminalUncertainError{kind: "mail_tls_sync", err: errAgentMutationIdentityMismatch})), serviceFailureStepResultUnknown},
		{"lost finish, status read disagreed", mailTLSSyncFailure(fmt.Errorf("mail TLS synchronization: %w",
			&agentMutationTerminalUncertainError{kind: "mail_tls_sync", err: statusMismatch})), serviceFailureStepConfigure},
		{"job still active", mailTLSSyncFailure(fmt.Errorf("mail TLS synchronization: %w",
			&agentMutationTerminalUncertainError{kind: "mail_tls_sync", err: fmt.Errorf("finish durable agent mutation: %w", errors.New("job remains active"))})), serviceFailureStepConfigure},
		{"another kind", serviceInstallFailure(
			&agentMutationTerminalUncertainError{kind: "dns_zone_sync", err: errAgentMutationIdentityMismatch}), serviceFailureStepConfigure},
		{"recovery that needs privilege", serviceInstallFailure(fmt.Errorf("switch: %w", errAgentMutationRecoveryRequired)), serviceFailureStepConfigure},
		{"verified failure", mailTLSSyncFailure(fmt.Errorf("mail TLS synchronization: %w", errors.New("TLS failed"))), serviceFailureStepConfigure},
	} {
		annotateServiceOperationFailure("webmail", phase, item.failure)
		if item.failure.Step != item.step || item.failure.Detail == "" {
			t.Fatalf("%s: guidance=%+v", item.name, item.failure)
		}
		guidance, ok := serviceFailureGuidanceFromResult(mustJSON(t, withServiceFailureGuidance(nil, item.failure)))
		if !ok || guidance.Step != item.step {
			t.Fatalf("%s: stored guidance=%+v ok=%v", item.name, guidance, ok)
		}
	}
}
