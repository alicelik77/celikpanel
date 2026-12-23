package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

// 20 Dec 2026: a forwarded address goes to several addresses, and a
// mailbox's mail can be forwarded while it stays in the mailbox too.

// forwardTestAgent is the mail test agent with a mailbox deletion.
type forwardTestAgent struct {
	*mailMutationPanelAgent
	deleteMu      sync.Mutex
	deleteApplied bool
	deleteCalls   []transport.DeleteMailAccountRequest
}

func (a *forwardTestAgent) MailBackRunningV1(*transport.MailBackRunningRequest, *transport.MailBackRunningResponse) error {
	return nil
}

func (a *forwardTestAgent) DeleteMailAccount(request *transport.DeleteMailAccountRequest, response *transport.MailMutationResponse) error {
	a.deleteMu.Lock()
	defer a.deleteMu.Unlock()
	a.deleteCalls = append(a.deleteCalls, *request)
	response.Applied = a.deleteApplied
	return nil
}

func newForwardTestPanel(t *testing.T) (*Panel, *forwardTestAgent, int) {
	t.Helper()
	agent := &forwardTestAgent{mailMutationPanelAgent: &mailMutationPanelAgent{forwardingApplied: true}, deleteApplied: true}
	panel, domainID := newMailMutationPanelServing(t, agent)
	if _, err := panel.db.GetDB().Exec(`
		INSERT INTO email_accounts (id, domain_id, address, password_hash, quota_mb)
		VALUES (6301, ?, 'box@example.com', 'managed-by-agent', 100);
		INSERT INTO users (id, username, password_hash, email, role) VALUES (6310, 'other-owner', 'x', 'other@example.test', 'customer');
		INSERT INTO subscriptions (id, owner_id, name, status) VALUES (6311, 6310, 'Other', 'active');
		INSERT INTO domains (id, subscription_id, name, status) VALUES (6312, 6311, 'other.test', 'active');
		INSERT INTO email_forwardings (id, domain_id, source, destination) VALUES (6320, 6312, 'theirs@other.test', 'them@example.net');
	`, domainID); err != nil {
		t.Fatal(err)
	}
	return panel, agent, domainID
}

func forwardingCall(t *testing.T, handler func(http.ResponseWriter, *http.Request, int), method, body string, domainID int) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(method, "/mail/forwardings", strings.NewReader(body))
	response := httptest.NewRecorder()
	handler(response, request, domainID)
	return response
}

func storedForwarding(t *testing.T, panel *Panel, source string) (destination string, keep int) {
	t.Helper()
	if err := panel.db.GetDB().QueryRow(`SELECT destination, keep_in_mailbox FROM email_forwardings WHERE source = ?`, source).Scan(&destination, &keep); err != nil {
		t.Fatalf("%s: %v", source, err)
	}
	return destination, keep
}

func sentForwarding(t *testing.T, agent *forwardTestAgent, source string) transport.MailForwarding {
	t.Helper()
	for _, forwarding := range agent.lastForwardingState() {
		if forwarding.Source == source {
			return forwarding
		}
	}
	t.Fatalf("%s was not sent to the Agent: %+v", source, agent.lastForwardingState())
	return transport.MailForwarding{}
}

func TestForwardingToSeveralAddressesTypedOrPasted(t *testing.T) {
	panel, agent, domainID := newForwardTestPanel(t)
	response := forwardingCall(t, panel.handleAddEmailForwarding, http.MethodPost,
		`{"source":"sales","destinations":["A@example.net, b@example.net;c@example.net\nd@example.net"]}`, domainID)
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
	destination, keep := storedForwarding(t, panel, "sales@example.com")
	if destination != "a@example.net,b@example.net,c@example.net,d@example.net" || keep != 0 {
		t.Fatalf("stored %q keep %d", destination, keep)
	}
	sent := sentForwarding(t, agent, "sales@example.com")
	if !reflect.DeepEqual(sent.Destinations, []string{"a@example.net", "b@example.net", "c@example.net", "d@example.net"}) ||
		sent.KeepInMailbox || sent.Destination != "" {
		t.Fatalf("sent %+v", sent)
	}
	// An earlier screen's and an API caller's single field still works.
	response = forwardingCall(t, panel.handleAddEmailForwarding, http.MethodPost, `{"source":"one","destination":"x@example.net"}`, domainID)
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
	if destination, _ := storedForwarding(t, panel, "one@example.com"); destination != "x@example.net" {
		t.Fatalf("stored %q", destination)
	}
	var count int
	if err := panel.db.GetDB().QueryRow(`SELECT COUNT(*) FROM audit_logs WHERE action = 'mail.forwarding.add'`).Scan(&count); err != nil || count != 2 {
		t.Fatalf("audit rows = %d %v", count, err)
	}
}

func TestForwardingAMailboxKeepsItsMailByDefault(t *testing.T) {
	panel, agent, domainID := newForwardTestPanel(t)
	response := forwardingCall(t, panel.handleAddEmailForwarding, http.MethodPost, `{"source":"box","destinations":["x@example.net"]}`, domainID)
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"keep_in_mailbox":true`) {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
	if _, keep := storedForwarding(t, panel, "box@example.com"); keep != 1 {
		t.Fatalf("keep = %d", keep)
	}
	if sent := sentForwarding(t, agent, "box@example.com"); !sent.KeepInMailbox {
		t.Fatalf("sent %+v", sent)
	}
	// Turned off by its owner's choice: the mail goes only to the destination.
	var id int
	if err := panel.db.GetDB().QueryRow(`SELECT id FROM email_forwardings WHERE source = 'box@example.com'`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	response = forwardingCall(t, panel.handleUpdateEmailForwarding, http.MethodPut,
		fmt.Sprintf(`{"id":%d,"version":%q,"destinations":["x@example.net","y@example.net"],"keep_in_mailbox":false}`, id, listedVersion(t, panel, domainID, id)), domainID)
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
	if destination, keep := storedForwarding(t, panel, "box@example.com"); destination != "x@example.net,y@example.net" || keep != 0 {
		t.Fatalf("stored %q keep %d", destination, keep)
	}
	if sent := sentForwarding(t, agent, "box@example.com"); sent.KeepInMailbox || len(sent.Destinations) != 2 {
		t.Fatalf("sent %+v", sent)
	}
	// A change without the choice keeps it as it is.
	response = forwardingCall(t, panel.handleUpdateEmailForwarding, http.MethodPut,
		fmt.Sprintf(`{"id":%d,"version":%q,"destinations":["x@example.net"]}`, id, listedVersion(t, panel, domainID, id)), domainID)
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
	if _, keep := storedForwarding(t, panel, "box@example.com"); keep != 0 {
		t.Fatalf("keep = %d", keep)
	}
}

func TestForwardingRefusalsSayWhyAndChangeNothing(t *testing.T) {
	many := make([]string, 0, transport.MaxForwardDestinations+1)
	for i := 0; i <= transport.MaxForwardDestinations; i++ {
		many = append(many, fmt.Sprintf(`"t%d@example.net"`, i))
	}
	cases := []struct {
		name, body, code string
		status           int
	}{
		{"none", `{"source":"sales","destinations":[" ; "]}`, errCodeMailForwardNoDestination, http.StatusBadRequest},
		{"invalid", `{"source":"sales","destinations":["x@example.net","not-an-address"]}`, errCodeMailForwardInvalidDestination, http.StatusBadRequest},
		{"twice", `{"source":"sales","destinations":["x@example.net","X@example.net"]}`, errCodeMailForwardDuplicate, http.StatusBadRequest},
		{"too many", `{"source":"sales","destinations":[` + strings.Join(many, ",") + `]}`, errCodeMailForwardTooMany, http.StatusBadRequest},
		{"loop", `{"source":"sales","destinations":["sales@example.com"]}`, errCodeMailForwardLoop, http.StatusBadRequest},
		{"mailbox itself", `{"source":"box","destinations":["box@example.com","x@example.net"]}`, errCodeMailForwardSelfMailbox, http.StatusBadRequest},
		{"keep without mailbox", `{"source":"sales","destinations":["x@example.net"],"keep_in_mailbox":true}`, errCodeMailForwardKeepNeedsMailbox, http.StatusBadRequest},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			panel, agent, domainID := newForwardTestPanel(t)
			response := forwardingCall(t, panel.handleAddEmailForwarding, http.MethodPost, test.body, domainID)
			var body apiErrorBody
			if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if response.Code != test.status || body.Code != test.code || !strings.Contains(body.Error, "nothing was changed") {
				t.Fatalf("status = %d, body = %+v", response.Code, body)
			}
			var count int
			if err := panel.db.GetDB().QueryRow(`SELECT COUNT(*) FROM email_forwardings WHERE domain_id = ?`, domainID).Scan(&count); err != nil || count != 0 {
				t.Fatalf("forwarders after a refusal = %d %v", count, err)
			}
			if len(agent.lastForwardingState()) != 0 {
				t.Fatal("the Agent was asked after a refusal")
			}
		})
	}
}

// One forwarder per address: a second one is refused with the way to change
// the one there is (before: the unique rule's server error). An address that
// is a mailbox's alias is such a forwarder.
func TestForwardingASecondTimeSaysChangeTheOneThereIs(t *testing.T) {
	panel, _, domainID := newForwardTestPanel(t)
	if response := forwardingCall(t, panel.handleAddEmailForwarding, http.MethodPost, `{"source":"alias","destinations":["box@example.com"]}`, domainID); response.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
	response := forwardingCall(t, panel.handleAddEmailForwarding, http.MethodPost, `{"source":"ALIAS@example.com","destinations":["x@example.net"]}`, domainID)
	var body apiErrorBody
	_ = json.Unmarshal(response.Body.Bytes(), &body)
	if response.Code != http.StatusConflict || body.Code != errCodeMailForwardExists || body.Vars["address"] != "alias@example.com" {
		t.Fatalf("status = %d, body = %+v", response.Code, body)
	}
	if destination, _ := storedForwarding(t, panel, "alias@example.com"); destination != "box@example.com" {
		t.Fatalf("the alias changed: %q", destination)
	}
}

// A customer forwards only addresses of their own domain, and changes only
// their own forwarders; another account's forwarder is not found from here.
func TestForwardingStaysInsideItsOwnDomain(t *testing.T) {
	panel, agent, domainID := newForwardTestPanel(t)
	response := forwardingCall(t, panel.handleAddEmailForwarding, http.MethodPost, `{"source":"steal@other.test","destinations":["x@example.net"]}`, domainID)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("another domain's address: status = %d, body = %s", response.Code, response.Body.String())
	}
	response = forwardingCall(t, panel.handleUpdateEmailForwarding, http.MethodPut, `{"id":6320,"version":"fw1-any","destinations":["x@example.net"]}`, domainID)
	var body apiErrorBody
	_ = json.Unmarshal(response.Body.Bytes(), &body)
	if response.Code != http.StatusNotFound || body.Code != errCodeMailForwardNotFound {
		t.Fatalf("another domain's forwarder: status = %d, body = %+v", response.Code, body)
	}
	if destination, _ := storedForwarding(t, panel, "theirs@other.test"); destination != "them@example.net" {
		t.Fatalf("another domain's forwarder changed: %q", destination)
	}
	if response := forwardingCall(t, panel.handleUpdateEmailForwarding, http.MethodPut, `{"id":6320,"version":"fw1-any","source":"theirs@other.test","destinations":["x@example.net"]}`, domainID); response.Code != http.StatusBadRequest {
		t.Fatalf("a change naming a source: status = %d", response.Code)
	}
	if len(agent.lastForwardingState()) != 0 {
		t.Fatal("the Agent was asked")
	}
	request := httptest.NewRequest(http.MethodDelete, "/mail/forwardings?id=6320", nil)
	recorder := httptest.NewRecorder()
	panel.handleDeleteEmailForwarding(recorder, request, domainID)
	if recorder.Code != http.StatusNotFound {
		t.Fatalf("another domain's forwarder deleted: status = %d", recorder.Code)
	}
}

func TestForwardingListSaysWhatHappensToTheMail(t *testing.T) {
	panel, _, domainID := newForwardTestPanel(t)
	if _, err := panel.db.GetDB().Exec(`
		INSERT INTO email_accounts (id, domain_id, address, password_hash, quota_mb)
		VALUES (6302, ?, 'old@example.com', 'managed-by-agent', 100);
		INSERT INTO email_forwardings (id, domain_id, source, destination, keep_in_mailbox) VALUES
			(6330, ?, 'box@example.com', 'x@example.net,y@example.net', 1),
			(6331, ?, 'sales@example.com', 'z@example.net', 0),
			(6332, ?, 'gone@example.com', 'w@example.net', 1),
			(6333, ?, 'old@example.com', 'old@example.com,v@example.net', 0);
	`, domainID, domainID, domainID, domainID, domainID); err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodGet, "/mail/forwardings", nil)
	response := httptest.NewRecorder()
	panel.handleListEmailForwardings(response, request, domainID)
	var answer struct {
		Forwardings     []EmailForwarding `json:"forwardings"`
		MaxDestinations int               `json:"max_destinations"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &answer); err != nil {
		t.Fatal(err)
	}
	if answer.MaxDestinations != transport.MaxForwardDestinations || len(answer.Forwardings) != 4 {
		t.Fatalf("answer = %+v", answer)
	}
	box, sales, gone, old := answer.Forwardings[0], answer.Forwardings[1], answer.Forwardings[2], answer.Forwardings[3]
	// A row from an earlier release that lists the mailbox itself keeps the
	// mail there (the map's self entry): the screens are told "keep".
	if !old.SourceIsMailbox || !old.KeepInMailbox || !reflect.DeepEqual(old.Destinations, []string{"v@example.net"}) ||
		old.Destination != "old@example.com,v@example.net" {
		t.Fatalf("old = %+v", old)
	}
	if !box.SourceIsMailbox || !box.KeepInMailbox || box.Destination != "x@example.net,y@example.net" ||
		!reflect.DeepEqual(box.Destinations, []string{"x@example.net", "y@example.net"}) {
		t.Fatalf("box = %+v", box)
	}
	if sales.SourceIsMailbox || sales.KeepInMailbox || !reflect.DeepEqual(sales.Destinations, []string{"z@example.net"}) {
		t.Fatalf("sales = %+v", sales)
	}
	// "Keep" for an address that has no mailbox is not what the map holds.
	if gone.KeepInMailbox || gone.SourceIsMailbox {
		t.Fatalf("gone = %+v", gone)
	}
	forwardings, err := loadAllForwardings(t.Context(), panel.db.GetDB())
	if err != nil {
		t.Fatal(err)
	}
	for _, forwarding := range forwardings {
		if forwarding.Source == "gone@example.com" && forwarding.KeepInMailbox {
			t.Fatal("keep sent for an address without a mailbox")
		}
		if forwarding.Source == "box@example.com" && !forwarding.KeepInMailbox {
			t.Fatal("keep not sent for the mailbox")
		}
	}
}

// Deleting a mailbox whose forwarding kept its mail: the forwarding stays and
// sends on to its destinations only; if the Agent did not delete the
// mailbox, the keep is back with the mailbox.
func TestDeletingAMailboxEndsItsKeepAndAFailedDeletionPutsItBack(t *testing.T) {
	for _, applied := range []bool{true, false} {
		t.Run(fmt.Sprintf("applied=%v", applied), func(t *testing.T) {
			panel, agent, domainID := newForwardTestPanel(t)
			agent.deleteApplied = applied
			if _, err := panel.db.GetDB().Exec(`
				INSERT INTO email_forwardings (domain_id, source, destination, keep_in_mailbox)
				VALUES (?, 'box@example.com', 'x@example.net', 1)`, domainID); err != nil {
				t.Fatal(err)
			}
			request := httptest.NewRequest(http.MethodDelete, "/mail/accounts?id=6301", nil)
			response := httptest.NewRecorder()
			panel.handleDeleteEmailAccount(response, request, domainID)
			destination, keep := storedForwarding(t, panel, "box@example.com")
			if destination != "x@example.net" {
				t.Fatalf("the forwarding changed: %q", destination)
			}
			if applied {
				if response.Code != http.StatusOK || keep != 0 {
					t.Fatalf("status = %d keep = %d body = %s", response.Code, keep, response.Body.String())
				}
				return
			}
			if response.Code == http.StatusOK || keep != 1 {
				t.Fatalf("status = %d keep = %d", response.Code, keep)
			}
			var count int
			if err := panel.db.GetDB().QueryRow(`SELECT COUNT(*) FROM email_accounts WHERE id = 6301`).Scan(&count); err != nil || count != 1 {
				t.Fatalf("mailbox not put back: %d %v", count, err)
			}
		})
	}
}

func TestImportedForwardersBringEveryAddress(t *testing.T) {
	var failed []string
	fail := func(step string, err error) { failed = append(failed, step+": "+err.Error()) }
	got := importedForwardings([]transport.CpmoveForwarder{
		{Source: "sales@example.com", Destination: "a@example.net, b@example.net"},
		{Source: "sales@example.com", Destination: "b@example.net,c@example.net"},
		{Source: "box@example.com", Destination: "box@example.com,x@example.net"},
		{Source: "self@example.com", Destination: "self@example.com"},
		{Source: "bad@example.com", Destination: "x@example.net,|/bin/script"},
		{Source: "*", Destination: "x@example.net"},
	}, "example.com", fail)
	want := []transport.MailForwarding{
		{Source: "sales@example.com", Destinations: []string{"a@example.net", "b@example.net", "c@example.net"}, KeepInMailbox: true},
		{Source: "box@example.com", Destinations: []string{"x@example.net"}, KeepInMailbox: true},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("imported = %+v", got)
	}
	// A line that forwards a mailbox only to itself is nothing to do, not a
	// failed step (review of PR #523).
	if len(failed) != 2 {
		t.Fatalf("failed = %q", failed)
	}
	for _, step := range []string{"forwarder:*", "forwarder:bad@example.com"} {
		found := false
		for _, line := range failed {
			found = found || strings.HasPrefix(line, step+":")
		}
		if !found {
			t.Fatalf("%s not named: %q", step, failed)
		}
	}
}

func TestForwardRefusalSurvivesTheRollback(t *testing.T) {
	refusal := &forwardRefusal{status: http.StatusConflict, code: errCodeMailForwardExists, message: "x"}
	joined := errors.Join(refusal, errors.New("database rollback failed"))
	recorder := httptest.NewRecorder()
	writeForwardingError(recorder, joined)
	if recorder.Code != http.StatusConflict || !strings.Contains(recorder.Body.String(), errCodeMailForwardExists) {
		t.Fatalf("status = %d body = %s", recorder.Code, recorder.Body.String())
	}
}

// listedVersion is the version the list gives for a forwarder, the one a
// change carries back.
func listedVersion(t *testing.T, panel *Panel, domainID, id int) string {
	t.Helper()
	request := httptest.NewRequest(http.MethodGet, "/mail/forwardings", nil)
	response := httptest.NewRecorder()
	panel.handleListEmailForwardings(response, request, domainID)
	var answer struct {
		Forwardings []EmailForwarding `json:"forwardings"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &answer); err != nil {
		t.Fatal(err)
	}
	for _, forwarding := range answer.Forwardings {
		if forwarding.ID == id {
			if !strings.HasPrefix(forwarding.Version, "fw1-") {
				t.Fatalf("version = %q", forwarding.Version)
			}
			return forwarding.Version
		}
	}
	t.Fatalf("forwarder %d not listed", id)
	return ""
}

// Review of PR #523 (must fix): a change goes through the domain's route
// table, its method allowed and gated like a creation, and reaches the
// handler; before, the table answered 405.
func TestForwardingChangeReachesItsHandlerThroughTheRoute(t *testing.T) {
	panel, agent, domainID := newForwardTestPanel(t)
	if _, err := panel.db.GetDB().Exec(`INSERT INTO email_forwardings (id, domain_id, source, destination, keep_in_mailbox) VALUES (6340, ?, 'sales@example.com', 'a@example.net', 0)`, domainID); err != nil {
		t.Fatal(err)
	}
	if put, post := domainSubrouteRightFor("mail", http.MethodPut), domainSubrouteRightFor("mail", http.MethodPost); put == "" || put != post {
		t.Fatalf("a change is gated by %q, a creation by %q", put, post)
	}
	body := fmt.Sprintf(`{"id":6340,"version":%q,"destinations":["a@example.net","b@example.net"]}`, listedVersion(t, panel, domainID, 6340))
	recorder := httptest.NewRecorder()
	panel.handleDomainSubroute(recorder, requestAs(http.MethodPut, fmt.Sprintf("/api/v1/domains/%d/mail/forwardings", domainID),
		&Caller{ID: 6101, Role: roleAdmin}, body))
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", recorder.Code, recorder.Body.String())
	}
	if destination, _ := storedForwarding(t, panel, "sales@example.com"); destination != "a@example.net,b@example.net" {
		t.Fatalf("stored %q", destination)
	}
	if sent := sentForwarding(t, agent, "sales@example.com"); len(sent.Destinations) != 2 {
		t.Fatalf("sent %+v", sent)
	}
}

// Review of PR #523: two people changing the same forwarder. The later Save,
// built from the earlier state, is refused and changes nothing; a change
// that names no version is refused too.
func TestForwardingChangeBuiltFromAnEarlierStateIsRefused(t *testing.T) {
	panel, agent, domainID := newForwardTestPanel(t)
	if _, err := panel.db.GetDB().Exec(`INSERT INTO email_forwardings (id, domain_id, source, destination, keep_in_mailbox) VALUES (6341, ?, 'box@example.com', 'a@example.net', 1)`, domainID); err != nil {
		t.Fatal(err)
	}
	read := listedVersion(t, panel, domainID, 6341)
	first := forwardingCall(t, panel.handleUpdateEmailForwarding, http.MethodPut,
		fmt.Sprintf(`{"id":6341,"version":%q,"destinations":["first@example.net"]}`, read), domainID)
	if first.Code != http.StatusOK {
		t.Fatalf("first: status = %d, body = %s", first.Code, first.Body.String())
	}
	calls := func() int {
		agent.mu.Lock()
		defer agent.mu.Unlock()
		return len(agent.forwardingCalls)
	}
	sent := calls()
	for name, body := range map[string]string{
		"stale":   fmt.Sprintf(`{"id":6341,"version":%q,"destinations":["second@example.net"],"keep_in_mailbox":false}`, read),
		"missing": `{"id":6341,"destinations":["second@example.net"],"keep_in_mailbox":false}`,
	} {
		response := forwardingCall(t, panel.handleUpdateEmailForwarding, http.MethodPut, body, domainID)
		var refusal apiErrorBody
		_ = json.Unmarshal(response.Body.Bytes(), &refusal)
		want := errCodeSettingsChanged
		if name == "missing" {
			want = errCodeSettingsVersionRequired
		}
		if response.Code != http.StatusConflict || refusal.Code != want {
			t.Fatalf("%s: status = %d, body = %s", name, response.Code, response.Body.String())
		}
		if destination, keep := storedForwarding(t, panel, "box@example.com"); destination != "first@example.net" || keep != 1 {
			t.Fatalf("%s: stored %q keep %d", name, destination, keep)
		}
	}
	if calls() != sent {
		t.Fatal("the Agent was asked after a refused change")
	}
}

func TestACatchAllServerGetsItsMapWrittenAgainAtStart(t *testing.T) {
	oldRetry := catchAllStartRetry
	catchAllStartRetry = time.Millisecond
	t.Cleanup(func() { catchAllStartRetry = oldRetry })

	// No catch-all: nothing is sent.
	panel, agent, domainID := newForwardTestPanel(t)
	panel.applyCatchAllMailboxLinesAtStart(context.Background())
	if state := agent.lastForwardingState(); state != nil {
		t.Fatalf("without a catch-all the map was sent: %+v", state)
	}

	// A catch-all: the whole state is sent once, the catch-all among it.
	if _, err := panel.db.GetDB().Exec(`INSERT INTO mail_catch_all (domain_id, destination) VALUES (?, 'catch@example.net')`, domainID); err != nil {
		t.Fatal(err)
	}
	panel.applyCatchAllMailboxLinesAtStart(context.Background())
	if got := sentForwarding(t, agent, "@example.com"); len(got.Targets()) != 1 || got.Targets()[0] != "catch@example.net" {
		t.Fatalf("catch-all sent as %+v", got)
	}
	sentForwarding(t, agent, "theirs@other.test")
}
