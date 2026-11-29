package membership

// The fix round after the first Stripe test-mode trial (28 November 2026, UTC): each test feeds
// the defect the trial found, where Stripe is involved with its real answers (the scrubbed
// fixtures in internal/payment/testdata/stripe-trial1), and fails without its fix.

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The trial's dispute (step 14), as its fixtures name it.
const (
	trialDisputeIntent = "pi_3Ugv37D08RSx94QW1yjvRWVh"
	trialDisputeCharge = "ch_3Ugv37D08RSx94QW1s7omegX"
	trialDisputeID     = "du_1Ugv38D08RSx94QWf33ULlxZ"
)

// trialAnswer is one of the trial's answers (scrubbed), with the trial's payment ids replaced by
// the fake's for one session, so the store's own fake can serve Stripe's real shape.
func trialAnswer(t *testing.T, name, session string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "payment", "testdata", "stripe-trial1", name))
	if err != nil {
		t.Fatal(err)
	}
	return strings.NewReplacer(trialDisputeIntent, "pi_"+session, trialDisputeCharge, "ch_"+session).Replace(string(raw))
}

// trialDisputeEvent is the dispute's webhook body: the first dispute of a list answer as the
// event's object, as Stripe sends charge.dispute.*.
func trialDisputeEvent(t *testing.T, id, kind, list string) string {
	t.Helper()
	var answer struct {
		Data []json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal([]byte(list), &answer); err != nil || len(answer.Data) != 1 {
		t.Fatalf("the dispute list: %v", err)
	}
	return `{"id":"` + id + `","object":"event","api_version":"2025-03-31.basil","livemode":false,"type":"` + kind + `","data":{"object":` + string(answer.Data[0]) + `}}`
}

// 1 (the trial's FAIL). A payment disputed while it was made (Stripe's dispute card): the year is
// granted, the operator is shown the dispute with its status, the dispute's webhook is accepted,
// and when the dispute is lost the time this payment bought is taken back exactly as a full
// refund at the provider takes it back. Before the fix the dispute's du_ id was refused: the
// order stayed "being confirmed", nothing reached the operator and every dispute webhook got 400.
func TestTheTrialsDisputeReachesTheOperatorAndALostOneEndsTheYear(t *testing.T) {
	site := newStoreSite(t, "test", "test")
	freeEnd := site.expires()
	session := site.buy()
	order := must(site.s.OrderByProviderRef("stripe", session))
	site.stripe.pay(session)
	site.stripe.mu.Lock()
	site.stripe.sessions[session].disputed = true
	site.stripe.sessions[session].disputeList = trialAnswer(t, "dispute-list-open.json", session)
	site.stripe.mu.Unlock()
	// The return page: paid, the year granted; the operator sees the open dispute.
	_, _, page := site.page(http.MethodGet, "action=order&id="+order.ID+"&lang=en", nil)
	if !strings.Contains(page, "Paid.") || site.expires() != anniversary(freeEnd) {
		t.Fatalf("the return page of a disputed payment: %s", page)
	}
	attention := must(site.s.AttentionOrders())
	if len(attention) != 1 || attention[0].Order.ID != order.ID || attention[0].Kind != AttentionDispute || attention[0].Detail != "needs_response" {
		t.Fatalf("the operator is not shown the dispute: %+v", attention)
	}
	// The dispute's own webhook (Stripe's object as it came) is accepted and recorded once.
	created := trialDisputeEvent(t, "evt_trial1_dispute_created", "charge.dispute.created", trialAnswer(t, "dispute-list-open.json", session))
	if status, body := site.event(created, site.webhook); status != 200 {
		t.Fatalf("charge.dispute.created: %d %s", status, body)
	}
	if seen, _ := site.s.EventSeen("stripe", "evt_trial1_dispute_created"); !seen {
		t.Fatal("the dispute's event was not recorded")
	}
	// Lost (the trial: losing_evidence, then lost): the closed event takes the year back.
	lost := trialAnswer(t, "dispute-list-lost.json", session)
	site.stripe.mu.Lock()
	site.stripe.sessions[session].disputeList = lost
	site.stripe.mu.Unlock()
	if status, body := site.event(trialDisputeEvent(t, "evt_trial1_dispute_closed", "charge.dispute.closed", lost), site.webhook); status != 200 {
		t.Fatalf("charge.dispute.closed: %d %s", status, body)
	}
	if got := must(site.s.GetOrder(order.ID)); got.State != OrderRefunded || site.expires() != freeEnd {
		t.Fatalf("a lost dispute: order %s, expires %d, want %d", got.State, site.expires(), freeEnd)
	}
	if attention := must(site.s.AttentionOrders()); len(attention) != 0 {
		t.Fatalf("the lost dispute stays open for the operator: %+v", attention)
	}
	_, _, page = site.page(http.MethodGet, "action=order&id="+order.ID+"&lang=en", nil)
	if !strings.Contains(page, "The payment was reversed.") || !strings.Contains(page, "the time it bought was taken back; your license now runs until "+day(freeEnd)) {
		t.Fatalf("the order page after the lost dispute: %s", page)
	}
	// The same as a full refund at the provider: the year bought by a payment that went back
	// ends in the same way (TestTheWebhookRoute's refund, and TestALostDisputeIsApplied).
	var reason string
	if err := site.s.DB().QueryRow("SELECT after FROM store_audit WHERE action='year_taken_back' AND target=?", site.licence.ID).Scan(&reason); err != nil {
		t.Fatalf("no year taken back: %v", err)
	}
}
