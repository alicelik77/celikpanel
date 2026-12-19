package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// 19 Dec 2026: a message size above a limit on one mailbox file stops
// Postfix's delivery to this server's mailboxes. The read says so and names
// the Postfix values; the screen's repair is a save with repair_delivery.

func TestMailPolicyGetCarriesTheDeliveryBlockedCode(t *testing.T) {
	agent := &mailPolicyTestAgent{get: transport.MailPolicyResponse{Policy: transport.MailPolicy{
		MessageSizeMB: 60, Version: "mp1-abc",
		DeliveryBlocked: transport.MailPolicyBlockedFileLimit, BlockedBy: []string{"virtual_mailbox_limit"},
	}}}
	panel := newMailPolicyTestPanel(t, agent)
	recorder := httptest.NewRecorder()
	panel.handleMailPolicy(recorder, mailPolicyRequest(http.MethodGet, ""))
	var policy struct {
		DeliveryBlocked string   `json:"delivery_blocked"`
		BlockedBy       []string `json:"blocked_by"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &policy); err != nil {
		t.Fatal(err)
	}
	if recorder.Code != http.StatusOK || policy.DeliveryBlocked != "mailbox_file_limit" ||
		!reflect.DeepEqual(policy.BlockedBy, []string{"virtual_mailbox_limit"}) {
		t.Fatalf("answer = %d %s", recorder.Code, recorder.Body.String())
	}
}

func TestMailPolicyPutPassesTheRepairAndDropsTheReadOnlyFields(t *testing.T) {
	agent := &mailPolicyTestAgent{set: transport.MailPolicyResponse{
		Policy: transport.MailPolicy{MessageSizeMB: 60, Version: "mp1-def"}, Applied: transport.MailPolicyAppliedReloaded,
	}}
	panel := newMailPolicyTestPanel(t, agent)
	recorder := httptest.NewRecorder()
	panel.handleMailPolicy(recorder, mailPolicyRequest(http.MethodPut,
		`{"message_size_mb":60,"dnsbl_zones":[],"outbound_rate_limit":0,"version":"mp1-abc","repair_delivery":true,`+
			`"delivery_blocked":"mailbox_file_limit","blocked_by":["virtual_mailbox_limit"]}`))
	if recorder.Code != http.StatusOK || len(agent.sets) != 1 {
		t.Fatalf("answer = %d %s, sets = %+v", recorder.Code, recorder.Body.String(), agent.sets)
	}
	sent := agent.sets[0]
	if !sent.RepairDelivery || sent.DeliveryBlocked != "" || sent.BlockedBy != nil || sent.Version != "mp1-abc" {
		t.Fatalf("the Agent was sent %+v", sent)
	}
}

// The save is guarded by its request identity when the page sends one, so
// the repair's progress window follows its step and a replay is answered
// from the first run; a read and a save without the header are not guarded.
func TestMailPolicySaveIsAnOptionalStepRoute(t *testing.T) {
	put := httptest.NewRequest(http.MethodPut, mailPolicyPath, nil)
	route, ok := operationStepRouteFor(put)
	if !ok || route.pattern != mailPolicyPath || !route.optional {
		t.Fatalf("route = %+v ok = %v", route, ok)
	}
	if _, ok := operationStepRouteFor(httptest.NewRequest(http.MethodGet, mailPolicyPath, nil)); ok {
		t.Fatal("a read is guarded")
	}
}
