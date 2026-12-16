package main

import (
	"errors"
	"strings"
	"testing"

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
	// No code, or a code outside the list: the cause is not known.
	for _, code := range []string{"", "certificate_something_else"} {
		if cause := certificateIssueCauseFromAgent(code, "", ""); cause != nil {
			t.Fatalf("%q became %+v", code, cause)
		}
	}
	if code, _ := panelCertificateSagaFailure(&panelCertificateChildTerminalFailure{cause: errors.New("certbot failed")}); code != "panel_certificate_issue_failed" {
		t.Fatalf("an unknown cause: %s", code)
	}
	// A recorded code is read back only with a closed detail.
	for _, foreign := range []string{certificateChallengeFailedCode + ":host.example", certificateAuthorityRefusedCode + ":other", certificateNameUnresolvedCode + ":x", "server_setup_certificate_other"} {
		if _, ok := certificateIssueCauseRecorded(foreign); ok {
			t.Fatalf("a foreign code was taken: %s", foreign)
		}
	}
}
