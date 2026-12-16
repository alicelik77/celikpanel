package main

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/mutationpayload"
	"github.com/alicelik/celikpanel/internal/transport"
)

// Bag 1: the certificate stop names its real cause. The Agent's closed
// values become the step's code for the panel and the mail certificate, a
// lost reply keeps it, and anything else stays the unknown code.
func TestCertificateIssueCauseReachesTheStep(t *testing.T) {
	for _, test := range []struct {
		code, reason, address, want string
	}{
		{transport.CertificateNameUnresolvedErrorCode, "", "", certificateNameUnresolvedCode},
		{transport.CertificateAuthorityUnreachableErrorCode, "", "", certificateAuthorityUnreachableCode},
		{transport.CertificateChallengeFailedErrorCode, "", "203.0.113.5", certificateChallengeFailedCode + ":203.0.113.5"},
		{transport.CertificateChallengeFailedErrorCode, "", "2001:DB8::5", certificateChallengeFailedCode + ":2001:db8::5"},
		{transport.CertificateChallengeFailedErrorCode, "", "not an address", certificateChallengeFailedCode},
		{transport.CertificateAuthorityRefusedErrorCode, transport.CertificateRefusedRateLimited, "", certificateAuthorityRefusedCode + ":rate_limited"},
		{transport.CertificateAuthorityRefusedErrorCode, "something new", "", certificateAuthorityRefusedCode},
		{transport.CertificateDNSFailedErrorCode, transport.CertificateDNSCAALookup, "", certificateDNSFailedCode + ":caa_lookup"},
		{transport.CertificateDNSFailedErrorCode, transport.CertificateDNSDNSSEC, "", certificateDNSFailedCode + ":dnssec"},
	} {
		cause := certificateIssueCauseFromAgent(test.code, test.reason, test.address)
		if cause == nil || cause.failureCode() != test.want {
			t.Fatalf("%s %q %q: %+v", test.code, test.reason, test.address, cause)
		}
		// The panel certificate: the call's own error, and the job read back.
		call := errors.Join(cause, errors.New("certbot issue: private certbot text"))
		if code, message := panelCertificateSagaFailure(&panelCertificateChildTerminalFailure{code: "service_operation_failed", message: "failed", cause: call}); code != test.want || strings.Contains(message, "private") {
			t.Fatalf("panel certificate: %s %q", code, message)
		}
		recorded := standaloneAgentMutationFailure(call, nil)
		if recorded == nil || recorded.Code != test.want {
			t.Fatalf("the job's recorded failure: %+v", recorded)
		}
		if code, _ := panelCertificateSagaFailure(&panelCertificateChildTerminalFailure{code: recorded.Code, message: recorded.Message, cause: errors.New("persisted privileged child failed")}); code != test.want {
			t.Fatalf("panel certificate after a lost reply: %s", code)
		}
		// The mail certificate step.
		err := serverSetupMailCertificateResponseError(transport.IssueMailHostCertificateResponse{Error: "certbot text", ErrorCode: test.code, ErrorReason: test.reason, ChallengeAddress: test.address})
		step := serverSetupExecutionStep{serverSetupPlanStep: serverSetupPlanStep{Kind: "mail_certificate"}}
		if got := serverSetupFailureForStep(step, err); got.Code != test.want {
			t.Fatalf("mail certificate: %+v", got)
		}
	}
	// No code, or a code outside the list: the cause is not known. A DNS
	// failure without one of its closed reasons is not known either.
	for _, code := range []string{"", "certificate_something_else", transport.CertificateDNSFailedErrorCode} {
		if cause := certificateIssueCauseFromAgent(code, "", ""); cause != nil {
			t.Fatalf("%q became %+v", code, cause)
		}
	}
	if cause := certificateIssueCauseFromAgent(transport.CertificateDNSFailedErrorCode, "servfail", ""); cause != nil {
		t.Fatalf("a DNS failure outside the list became %+v", cause)
	}
	if code, _ := panelCertificateSagaFailure(&panelCertificateChildTerminalFailure{cause: errors.New("certbot failed")}); code != "panel_certificate_issue_failed" {
		t.Fatalf("an unknown cause: %s", code)
	}
	// A recorded code is read back only with a closed detail.
	for _, foreign := range []string{certificateChallengeFailedCode + ":host.example", certificateAuthorityRefusedCode + ":other", certificateNameUnresolvedCode + ":x", certificateDNSFailedCode, certificateDNSFailedCode + ":servfail", "server_setup_certificate_other"} {
		if _, ok := certificateIssueCauseRecorded(foreign); ok {
			t.Fatalf("a foreign code was taken: %s", foreign)
		}
	}
}

// Bag 1 correction round, S7: after a lost reply the mail certificate step
// reads only its job back. The job's recorded code keeps the cause, with its
// closed detail; a recorded code outside the list stays the plain failure.
func TestMailCertificateCauseSurvivesALostReply(t *testing.T) {
	f, state := setupOperationFixture(t)
	plan := saveSetupPlanForTest(t, f, state)
	plan.ContactEmail = "admin@example.test"
	commitment, err := mutationpayload.CanonicalMailHostCertificate("mail.example.test", plan.ContactEmail, plan.BuildCommit)
	if err != nil {
		t.Fatal(err)
	}
	for index, test := range []struct{ recorded, want string }{
		{certificateNameUnresolvedCode, certificateNameUnresolvedCode},
		{certificateChallengeFailedCode + ":203.0.113.5", certificateChallengeFailedCode + ":203.0.113.5"},
		{certificateAuthorityRefusedCode + ":rate_limited", certificateAuthorityRefusedCode + ":rate_limited"},
		{certificateDNSFailedCode + ":caa_lookup", certificateDNSFailedCode + ":caa_lookup"},
		{certificateAuthorityUnreachableCode, certificateAuthorityUnreachableCode},
		{certificateChallengeFailedCode + ":host.example", ""},
		{certificateDNSFailedCode + ":servfail", ""},
	} {
		step := serverSetupExecutionStep{serverSetupPlanStep: serverSetupPlanStep{ID: "09-mail_certificate", Kind: "mail_certificate", Target: "mail.example.test"},
			RequestID: strings.Repeat(string(rune('a'+index)), 32), OwnerID: strings.Repeat("4", 32)}
		f.agent.mu.Lock()
		f.agent.mutationJobs[step.RequestID] = &ServiceOperationMutationJob{RequestID: step.RequestID, OwnerID: step.OwnerID, Kind: "mail_host_certificate", Target: step.Target, PackageName: commitment.Qualifier,
			Status: agentMutationFailed, ErrorCode: test.recorded, ErrorMessage: "recorded"}
		f.agent.mu.Unlock()
		_, err := f.panel.runServerSetupMailCertificate(context.Background(), plan, &step)
		var child *serverSetupChildFailure
		if test.want == "" {
			if err == nil || errors.As(err, &child) {
				t.Fatalf("%s: a foreign recorded code was taken: %v", test.recorded, err)
			}
			continue
		}
		if !errors.As(err, &child) || child.Code != test.want || strings.Contains(child.Message, "recorded") {
			t.Fatalf("%s: mail certificate after a lost reply: %v", test.recorded, err)
		}
		if got := serverSetupFailureForStep(step, err); got.Code != test.want {
			t.Fatalf("%s: the step's code: %+v", test.recorded, got)
		}
	}
}
