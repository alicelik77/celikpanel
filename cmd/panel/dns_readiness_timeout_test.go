package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

func dnsReadinessNotAnswered(response *transport.DNSBackendReadinessResponse) {
	response.Error = "DNS backend readiness could not be verified"
	response.TimedOut = true
}

func requireDNSCheckTimedOut(t *testing.T, recorder *httptest.ResponseRecorder, reason string) {
	t.Helper()
	var body apiErrorBody
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatalf("answer %q: %v", recorder.Body.String(), err)
	}
	if recorder.Code != http.StatusServiceUnavailable || body.Code != errCodeDNSCheckTimedOut || body.Reason != reason {
		t.Fatalf("status=%d body=%+v, want %s reason %q", recorder.Code, body, errCodeDNSCheckTimedOut, reason)
	}
	if saysNothing := strings.Contains(body.Error, "deleted nothing"); saysNothing != (reason == dnsCheckTimedOutNothingChanged) {
		t.Fatalf("reason %q with sentence %q", reason, body.Error)
	}
}

// A check that ran out of time is unknown: neither ready nor not installed,
// and apart from an unusable answer.
func TestDNSReadinessTimeoutStaysUnknown(t *testing.T) {
	var timedOut transport.DNSBackendReadinessResponse
	dnsReadinessNotAnswered(&timedOut)
	runtimes, _, _, err := validateDNSBackendReadiness(timedOut)
	if !errors.Is(err, errDNSReadinessTimedOut) || runtimes != nil {
		t.Fatalf("runtimes=%v err=%v", runtimes, err)
	}
	// Engines sent beside the flag are not believed.
	timedOut.Error = ""
	timedOut.Engines = []transport.DNSBackendRuntimeState{
		{Engine: transport.DNSEnginePowerDNS, Installed: true, Running: true, Managed: true, Unit: "pdns.service"},
		{Engine: transport.DNSEngineBIND, Unit: "named.service"},
	}
	if runtimes, _, _, err := validateDNSBackendReadiness(timedOut); !errors.Is(err, errDNSReadinessTimedOut) || runtimes != nil {
		t.Fatalf("runtimes=%v err=%v", runtimes, err)
	}
	if _, _, _, err := validateDNSBackendReadiness(transport.DNSBackendReadinessResponse{Error: "x"}); err == nil || errors.Is(err, errDNSReadinessTimedOut) {
		t.Fatalf("a general refusal was read as a timeout: %v", err)
	}
}

// The Panel waits longer for the call than the Agent takes for the check
// (40 s), also behind a screen and around a publication.
func TestDNSReadinessWaitsAreOrdered(t *testing.T) {
	const agentLimit = 40 * time.Second
	policy, err := agentRPCPolicyForMethod("Agent.DNSBackendReadiness")
	if err != nil {
		t.Fatal(err)
	}
	for name, limit := range map[string]time.Duration{
		"call": policy.timeout, "display": displayCheckLimit, "publication": dnsPublishTimeout,
		"creation's publication": domainDNSPublicationTimeout, "creation": domainCreateTimeout, "http": panelHTTPWriteTimeout,
	} {
		if limit <= agentLimit {
			t.Errorf("%s waits %s, the check may take %s", name, limit, agentLimit)
		}
	}
}

// The Panel's own deadline on the call is the same unknown result; an Agent
// that is not running keeps its own answer.
func TestDNSReadinessCallDeadlineIsTheSameAnswer(t *testing.T) {
	release := make(chan struct{})
	t.Cleanup(func() { close(release) })
	p := newHostingCapabilitiesTestPanel(t, &hostingCapabilitiesTestAgent{readiness: func(*transport.DNSBackendReadinessResponse) { <-release }})
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	_, _, _, err := p.readDNSBackendRuntime(ctx)
	if !errors.Is(err, errDNSReadinessTimedOut) {
		t.Fatalf("err = %v", err)
	}
	recorder := httptest.NewRecorder()
	writeServerError(recorder, err)
	requireDNSCheckTimedOut(t, recorder, "")
	if err := dnsReadinessReadError(context.Canceled); errors.Is(err, errDNSReadinessTimedOut) {
		t.Fatal("a cancelled request was read as a DNS program that did not answer")
	}
}

func TestCreateDomainWhenTheDNSProgramDoesNotAnswer(t *testing.T) {
	agent := &hostingCapabilitiesTestAgent{installed: []string{"nginx", "pdns"}}
	p := newHostingCapabilitiesTestPanel(t, agent)
	if err := p.saveSetupDNSManagementMode(context.Background(), setupDNSModeLocal); err != nil {
		t.Fatal(err)
	}
	activateDNSEngineForTest(t, p, "pdns")
	tables := []string{"domains", "subscriptions", "sites", "users", "pdns_records"}
	before := map[string]int{}
	count := func(table string) (n int) {
		if err := p.db.GetDB().QueryRow("SELECT COUNT(*) FROM " + table).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	for _, table := range tables {
		before[table] = count(table)
	}
	create := func() *httptest.ResponseRecorder {
		recorder := httptest.NewRecorder()
		p.handleCreateDomain(recorder, httptest.NewRequest(http.MethodPost, "/api/v1/domains",
			strings.NewReader(`{"domain":"example.test","project_type":"static"}`)))
		return recorder
	}
	agent.readiness = dnsReadinessNotAnswered
	requireDNSCheckTimedOut(t, create(), dnsCheckTimedOutNothingChanged)
	for _, table := range tables {
		if after := count(table); after != before[table] {
			t.Errorf("%s: %d rows before, %d after a refusal that says nothing was created", table, before[table], after)
		}
	}
	// Any other failure of the check keeps the general answer.
	agent.readiness = func(response *transport.DNSBackendReadinessResponse) { response.Error = "x" }
	if recorder := create(); recorder.Code != http.StatusInternalServerError {
		t.Fatalf("general failure = %d %s", recorder.Code, recorder.Body.String())
	}
}

func TestDeleteDomainWhenTheDNSProgramDoesNotAnswer(t *testing.T) {
	p := newDNSPanelForTest(t)
	domainID, _ := seedDomainDeletionLedger(t, p, "slow.example", "static")
	setDNSIdentityForTest(t, p, "standalone")
	activateDNSEngineForTest(t, p, "pdns")
	agent := &domainDeletionRPCAgent{commit: "domain-delete-test", dnsNotAnswered: true}
	attachDomainDeletionRPCAgent(t, p, agent)
	requireDNSCheckTimedOut(t, deleteDomainForSagaTest(t, p, domainID), dnsCheckTimedOutNothingChanged)
	var status string
	var begun int
	if err := p.db.GetDB().QueryRow(`SELECT status, (SELECT COUNT(*) FROM domain_deletion_operations WHERE domain_id = domains.id) FROM domains WHERE id = ?`, domainID).Scan(&status, &begun); err != nil {
		t.Fatal(err)
	}
	agent.callsMu.Lock()
	calls := agent.deleteSiteCalls + len(agent.mailRequests) + len(agent.syncRequests)
	agent.callsMu.Unlock()
	if status != "active" || begun != 0 || calls != 0 {
		t.Fatalf("status=%s deletions begun=%d calls=%d after a refusal that says nothing was deleted", status, begun, calls)
	}
	// The same button works once the program answers.
	agent.dnsNotAnswered = false
	if recorder := deleteDomainForSagaTest(t, p, domainID); recorder.Code != http.StatusOK {
		t.Fatalf("delete afterwards = %d %s", recorder.Code, recorder.Body.String())
	}
}

// A caller that already wrote something never says that nothing was changed.
func TestDNSPublisherGateAfterAWriteStaysNeutral(t *testing.T) {
	p := newHostingCapabilitiesTestPanel(t, &hostingCapabilitiesTestAgent{readiness: dnsReadinessNotAnswered})
	activateDNSEngineForTest(t, p, "pdns")
	for nothingWritten, reason := range map[bool]string{true: dnsCheckTimedOutNothingChanged, false: ""} {
		recorder := httptest.NewRecorder()
		if _, ready := p.requireActiveDNSPublisher(recorder, context.Background(), nothingWritten); ready {
			t.Fatal("an unanswered check passed the gate")
		}
		requireDNSCheckTimedOut(t, recorder, reason)
	}
}

// The engine page's review of a change does not list the program as
// unavailable when nobody knows its state; background operations carry the
// same code.
func TestDNSCheckTimedOutInReviewsAndOperations(t *testing.T) {
	p := newHostingCapabilitiesTestPanel(t, &hostingCapabilitiesTestAgent{readiness: dnsReadinessNotAnswered})
	activateDNSEngineForTest(t, p, "pdns")
	if _, err := p.makeDNSEnginePreview(context.Background(), dnsEnginePreviewRequest{TargetEngine: transport.DNSEngineBIND}, false); !errors.Is(err, errDNSReadinessTimedOut) {
		t.Fatalf("preview err = %v", err)
	}
	if failure := mailProfileInstallFailure(errDNSReadinessTimedOut); failure == nil || failure.Code != errCodeDNSCheckTimedOut {
		t.Fatalf("mail install failure = %+v", failure)
	}
	var dnsStep serverSetupExecutionStep
	dnsStep.Kind = "dns"
	if failure := serverSetupFailureForStep(dnsStep, errDNSReadinessTimedOut); failure.Code != errCodeDNSCheckTimedOut {
		t.Fatalf("setup failure = %+v", failure)
	}
}
