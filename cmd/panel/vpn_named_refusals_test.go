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

	"github.com/alicelik/celikpanel/internal/transport"
)

// A VPN agent that answers exactly the two shapes R-058 was found on: a host
// whose kernel modules are gone, and a host that has no VPN server at all.
// Everything else is the ordinary service-operation agent, so the durable
// mutation lifecycle around the answer is the real one.
//
// R-058'in uzerinde bulundugu iki bicimi yanitlayan bir VPN agent'i: cekirdek
// modulleri kaybolmus bir makine ve hic VPN sunucusu olmayan bir makine.
type vpnRefusalTestAgent struct {
	*serviceOperationTestAgent

	setupError           string
	setupRestartRequired bool
	syncError            string
	syncNotConfigured    bool
}

func (a *vpnRefusalTestAgent) SetupVPN(
	_ *ServiceOperationVPNRequest,
	response *ServiceOperationVPNResponse,
) error {
	response.Error = a.setupError
	response.HostRestartRequired = a.setupRestartRequired
	return nil
}

func (a *vpnRefusalTestAgent) SyncVPNPeersV2(
	_ *ServiceOperationPeerRequest,
	response *ServiceOperationPeerResponse,
) error {
	response.Error = a.syncError
	response.NotConfigured = a.syncNotConfigured
	return nil
}

func adminVPNRequest(t *testing.T, path string) *http.Request {
	t.Helper()
	request := httptest.NewRequest(http.MethodPost, path, strings.NewReader("{}"))
	return request.WithContext(
		context.WithValue(request.Context(), callerKey, &Caller{ID: 1, Role: roleAdmin}),
	)
}

func terminalVPNMutationJob(
	t *testing.T, agent *vpnRefusalTestAgent, kind string,
) *ServiceOperationMutationJob {
	t.Helper()
	agent.mu.Lock()
	defer agent.mu.Unlock()
	for _, job := range agent.mutationJobs {
		if job.Kind == kind {
			return job
		}
	}
	t.Fatalf("no durable %s job was recorded", kind)
	return nil
}

func decodeVPNRefusal(t *testing.T, recorder *httptest.ResponseRecorder) (string, string) {
	t.Helper()
	var body struct {
		Code  string `json:"code"`
		Error string `json:"error"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode refusal body %q: %v", recorder.Body.String(), err)
	}
	return body.Code, body.Error
}

// R-058. On a host whose running kernel's modules are gone, VPN setup answered
// with the sentence naming the restart while its durable job kept "The
// privileged host operation did not complete." - the framework's own words,
// true of every failed host mutation and therefore silent about this one. The
// reason the operator is given must be the reason the record keeps, and this
// asserts they are the same string.
//
// R-058. Cekirdek modulleri kaybolmus bir makinede VPN kurulumu, yeniden
// baslatmayi adlandiran cumleyle yanit veriyor; kalici isi ise hicbir seyi
// adlandirmayan cumleyi tutuyordu. Ikisinin ayni dize oldugu dogrulanir.
func TestVPNSetupRestartRefusalIsTheReasonTheLedgerKeeps(t *testing.T) {
	fixture, _, _, _ := newVPNSecurityFixture(t)
	agent := &vpnRefusalTestAgent{
		serviceOperationTestAgent: newServiceOperationTestAgent(),
		setupError: vpnEngineRebootTestSentence +
			" (wg-quick failed to start the VPN server)",
		setupRestartRequired: true,
	}
	attachVPNTestAgent(t, fixture.panel, agent)

	recorder := httptest.NewRecorder()
	fixture.panel.handleVPNSetup(recorder, adminVPNRequest(t, "/api/v1/vpn/setup"))

	if recorder.Code != http.StatusConflict {
		t.Fatalf("status = %d, want %d: %s",
			recorder.Code, http.StatusConflict, recorder.Body.String())
	}
	code, message := decodeVPNRefusal(t, recorder)
	if code != errCodeVPNHostRestartRequired {
		t.Fatalf("code = %q, want %q", code, errCodeVPNHostRestartRequired)
	}
	if message != vpnHostRestartRequiredMessage {
		t.Fatalf("message = %q, want the restart sentence", message)
	}

	job := terminalVPNMutationJob(t, agent, "vpn_setup")
	if job.Status != agentMutationFailed {
		t.Fatalf("job status = %q, want %q", job.Status, agentMutationFailed)
	}
	if job.ErrorMessage == "The privileged host operation did not complete." {
		t.Fatal("the ledger still keeps the sentence that names nothing")
	}
	if job.ErrorMessage != message {
		t.Fatalf(
			"the record keeps %q while the operator was given %q",
			job.ErrorMessage, message,
		)
	}
	// The agent's own words are never forwarded: the sentence is the panel's.
	// Agent'in kendi sozleri asla iletilmez; cumle panelindir.
	if strings.Contains(job.ErrorMessage, "wg-quick") {
		t.Fatalf("the record forwarded the agent's own text: %q", job.ErrorMessage)
	}
}

// R-056's rule is not widened by R-058: when the lease itself is what failed,
// the panel does not know whether the work ran, so the generic words stay.
//
// R-056'nin kurali genisletilmez: kiranin kendisi basarisiz olduysa panel isin
// calisip calismadigini bilmez ve genel cumle kalir.
func TestVPNRestartSentenceYieldsToAnUnprovenLease(t *testing.T) {
	named := namedVPNHostRestartFailure(errors.New("VPN setup: wg-quick failed"))

	if failure := standaloneAgentMutationFailure(named, nil); failure == nil ||
		failure.Message != vpnHostRestartRequiredMessage {
		t.Fatalf("a proven host failure did not carry the sentence: %+v", failure)
	}
	for name, heartbeatErr := range map[string]error{
		"lost lease":              errAgentMutationLeaseLost,
		"terminal lease failure":  errAgentMutationTerminalFailed,
		"unverifiable heartbeat":  errors.New("heartbeat transport failed"),
		"identity mismatch lease": errAgentMutationIdentityMismatch,
	} {
		failure := standaloneAgentMutationFailure(named, heartbeatErr)
		if failure == nil {
			t.Fatalf("%s produced no failure", name)
		}
		if failure.Message == vpnHostRestartRequiredMessage {
			t.Fatalf("%s claimed a reason the panel cannot prove", name)
		}
	}
}

// R-058, the other half. `POST /api/v1/vpn/sync` answered 500 INTERNAL with
// the agent's "VPN server is not set up" on a host where the VPN was never set
// up - the opaque shape R-054 named as a defect in its own right. It now says
// what is wrong and what to do first.
//
// R-058'in diger yarisi. VPN hic kurulmamis bir makinede `/vpn/sync` opak bir
// 500 donuyordu; artik neyin yanlis oldugunu ve once ne yapilacagini soyler.
func TestVPNSyncNamesAHostWithNoVPNServer(t *testing.T) {
	fixture, _, _, _ := newVPNSecurityFixture(t)
	agent := &vpnRefusalTestAgent{
		serviceOperationTestAgent: newServiceOperationTestAgent(),
		syncError:                 "VPN server is not set up",
		syncNotConfigured:         true,
	}
	attachVPNTestAgent(t, fixture.panel, agent)

	recorder := httptest.NewRecorder()
	fixture.panel.handleVPNSync(recorder, adminVPNRequest(t, "/api/v1/vpn/sync"))

	if recorder.Code != http.StatusConflict {
		t.Fatalf("status = %d, want %d: %s",
			recorder.Code, http.StatusConflict, recorder.Body.String())
	}
	code, message := decodeVPNRefusal(t, recorder)
	if code != errCodeVPNNotSetUp {
		t.Fatalf("code = %q, want %q", code, errCodeVPNNotSetUp)
	}
	if message != vpnNotSetUpMessage {
		t.Fatalf("message = %q, want the panel's own sentence", message)
	}
	if !strings.Contains(message, "Set the VPN up first") {
		t.Fatalf("the answer does not say what to do: %q", message)
	}
	// The host stays mutable: the job is terminal and its lease released.
	// Makine degistirilebilir kalir: is uctur ve kirasi birakilmistir.
	job := terminalVPNMutationJob(t, agent, "vpn_peer_sync")
	if job.Status != agentMutationFailed {
		t.Fatalf("job status = %q, want %q", job.Status, agentMutationFailed)
	}
}

// A failure with no name is still a failure with no name. This is an addition,
// not a reclassification of everything the VPN can answer.
//
// Adi olmayan bir ariza hala adi olmayan bir arizadir. Bu bir ekleme, VPN'in
// yanitlayabildigi her seyin yeniden siniflandirilmasi degil.
func TestVPNRefusalWriterOnlyAnswersTheRefusalsItCanName(t *testing.T) {
	if writeVPNRefusal(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/", nil), errors.New("peer sync: backend exploded")) {
		t.Fatal("an unnamed failure was answered as a named refusal")
	}
	for name, err := range map[string]error{
		"restart required": errVPNHostRestartRequired,
		"not set up":       errVPNNotSetUp,
	} {
		recorder := httptest.NewRecorder()
		if !writeVPNRefusal(recorder, httptest.NewRequest(http.MethodPost, "/", nil), err) {
			t.Fatalf("%s was not answered", name)
		}
		if recorder.Code != http.StatusConflict {
			t.Fatalf("%s answered %d, want %d", name, recorder.Code, http.StatusConflict)
		}
	}
}

// vpnHeldRequest sends one of the VPN page's own actions as the given account.
func vpnHeldRequest(panel *Panel, method, path, body string, caller *Caller) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	request = request.WithContext(context.WithValue(request.Context(), callerKey, caller))
	recorder := httptest.NewRecorder()
	switch path {
	case "/api/v1/vpn/setup":
		panel.handleVPNSetup(recorder, request)
	case "/api/v1/vpn/sync":
		panel.handleVPNSync(recorder, request)
	case "/api/v1/vpn/peers":
		panel.handleVPNPeers(recorder, request)
	default:
		panel.handleVPNPeerByID(recorder, request)
	}
	return recorder
}

func decodeVPNHeldAnswer(t *testing.T, recorder *httptest.ResponseRecorder) apiErrorBody {
	t.Helper()
	var body apiErrorBody
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil || recorder.Code != http.StatusConflict {
		t.Fatalf("answer %d %s: %v", recorder.Code, recorder.Body, err)
	}
	return body
}

// Every action of the VPN page on a held server says why, who acts and how it
// goes on, and starts and writes nothing: the server is only asked. A customer
// is sent to the administrator, not to the server's command line.
func TestVPNPageActionsOnAHeldServerSayWhoActs(t *testing.T) {
	fixture, ownerID, _, subscriptionID := newVPNSecurityFixture(t)
	peerID := insertVPNTestPeer(t, fixture, subscriptionID, ownerID, "laptop", "", time.Time{})
	fixture.agent.mu.Lock()
	fixture.agent.mutationHold = transport.MutationHoldLedgerAmbiguous
	fixture.agent.mu.Unlock()
	admin := &Caller{ID: fixture.userID, Role: roleAdmin}
	customer := &Caller{ID: ownerID, Role: roleCustomer}
	add := fmt.Sprintf(`{"name":"phone","subscription_id":%d}`, subscriptionID)
	remove := fmt.Sprintf("/api/v1/vpn/peers/%d", peerID)
	for _, action := range []struct {
		method, path, body string
		caller             *Caller
	}{
		{http.MethodPost, "/api/v1/vpn/setup", "{}", admin},
		{http.MethodPost, "/api/v1/vpn/sync", "{}", admin},
		{http.MethodPost, "/api/v1/vpn/peers", add, admin},
		{http.MethodDelete, remove, "", admin},
		{http.MethodPost, "/api/v1/vpn/peers", add, customer},
		{http.MethodDelete, remove, "", customer},
	} {
		body := decodeVPNHeldAnswer(t, vpnHeldRequest(fixture.panel, action.method, action.path, action.body, action.caller))
		reason, words := serviceOperationBusyReasonAgentHeld, "sudo systemctl restart celikpanel-agent"
		if action.caller == customer {
			reason, words = serviceOperationBusyReasonAgentHeldProvider, "ask your administrator or provider"
		}
		if body.Code != errCodeServiceOperationBusy || body.Reason != reason || !strings.Contains(body.Error, words) {
			t.Errorf("%s %s as %s: %+v", action.method, action.path, action.caller.Role, body)
		}
		if action.caller == customer && strings.Contains(body.Error, "sudo") {
			t.Errorf("a customer was given the server's command: %q", body.Error)
		}
	}
	if events := fixture.agent.capturedMutationEvents(); len(events) != 0 {
		t.Fatalf("a refused action started something: %v", events)
	}
	var peers int
	var desired, synced string
	if err := fixture.database.GetDB().QueryRow(
		`SELECT COUNT(*), MAX(desired_state), MAX(sync_state) FROM vpn_peers`).Scan(&peers, &desired, &synced); err != nil {
		t.Fatal(err)
	}
	if peers != 1 || desired != "active" || synced != "applied" {
		t.Fatalf("a refused action wrote: %d %s %s", peers, desired, synced)
	}

	// The Agent was restarted and is free: the same button works.
	fixture.agent.mu.Lock()
	fixture.agent.mutationHold = ""
	fixture.agent.mu.Unlock()
	if got := vpnHeldRequest(fixture.panel, http.MethodDelete, remove, "", customer); got.Code != http.StatusOK {
		t.Fatalf("after the hold: %d %s", got.Code, got.Body)
	}
}

// A change that itself leaves the server held says so on the page.
func TestVPNPageChangeThatLeavesTheServerHeld(t *testing.T) {
	for name, test := range map[string]struct {
		reason, words string
		send          func(*Panel, int, int, *Caller, *Caller) *httptest.ResponseRecorder
	}{
		"re-sync": {vpnUsersHeldReasonPage, "presses Sync the device list with the server, under Technical details on this page",
			func(p *Panel, _, _ int, admin, _ *Caller) *httptest.ResponseRecorder {
				return vpnHeldRequest(p, http.MethodPost, "/api/v1/vpn/sync", "{}", admin)
			}},
		"remove": {vpnUsersHeldReasonProvider, "Ask your administrator or provider",
			func(p *Panel, peerID, _ int, _, customer *Caller) *httptest.ResponseRecorder {
				return vpnHeldRequest(p, http.MethodDelete, fmt.Sprintf("/api/v1/vpn/peers/%d", peerID), "", customer)
			}},
	} {
		t.Run(name, func(t *testing.T) {
			fixture, ownerID, _, subscriptionID := newVPNSecurityFixture(t)
			peerID := insertVPNTestPeer(t, fixture, subscriptionID, ownerID, "laptop", "", time.Time{})
			fixture.agent.peerError = "VPN peer synchronization failed. Reason: wg syncconf failed"
			fixture.agent.peerHold = transport.MutationHoldLedgerAmbiguous
			body := decodeVPNHeldAnswer(t, test.send(fixture.panel, peerID, subscriptionID,
				&Caller{ID: fixture.userID, Role: roleAdmin}, &Caller{ID: ownerID, Role: roleCustomer}))
			if body.Code != errCodeVPNUsersHeld || body.Reason != test.reason || !strings.Contains(body.Error, test.words) ||
				strings.Contains(body.Error, "wg syncconf") {
				t.Fatalf("answer %+v", body)
			}
		})
	}
}

// The sentence the agent would produce for the restart, kept here rather than
// reached for across the module boundary: this test is about what the panel
// does with an agent that says so, not about the agent's own wording.
//
// Agent'in yeniden baslatma icin uretecegi cumle; bu test, boyle diyen bir
// agent karsisinda panelin ne yaptigina dairdir.
const vpnEngineRebootTestSentence = "This server is running a kernel whose " +
	"modules are no longer on disk, so WireGuard cannot be loaded."
