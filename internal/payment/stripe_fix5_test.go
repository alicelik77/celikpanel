package payment

// The fifth round (29 November 2026): an open dispute freezes the member, so the store must tell one
// dispute from another and must never freeze on an amount it cannot read.

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"
	"time"
)

// 1. In the trial fixture's shape: every dispute of the payment is in the fact with its id, its own
// status and its amount; an open dispute whose amount is missing, zero or in another currency is an
// unexpected state (nothing to freeze on), as a lost one already is. Before the fix the fact named no
// dispute, and an open one without its amount was confirmed.
func TestEveryDisputeIsInTheFactAndItsAmountIsRead(t *testing.T) {
	fake := newFakeServer(t)
	provider := &Stripe{BaseURL: fake.server.URL, Now: func() time.Time { return testNow }}
	fake.on(http.MethodGet, "/v1/payment_intents/"+trialDisputeIntent, func(recordedRequest) (int, string) {
		return 200, trialAnswer(t, "payment-intent-disputed.json")
	})
	fake.on(http.MethodGet, "/v1/charges/"+trialDisputeCharge, func(recordedRequest) (int, string) {
		return 200, trialAnswer(t, "charge-disputed.json")
	})
	const second = "du_7Ezg57T19HBe07QIp95RBoi6"
	object := func(fixture string, edit func(map[string]any)) map[string]any {
		var o map[string]any
		if err := json.Unmarshal([]byte(firstOfList(t, trialAnswer(t, fixture))), &o); err != nil {
			t.Fatal(err)
		}
		edit(o)
		return o
	}
	var list string
	fake.on(http.MethodGet, "/v1/disputes", func(recordedRequest) (int, string) { return 200, list })
	of := func(disputes ...map[string]any) string {
		return mustJSON(t, map[string]any{"object": "list", "url": "/v1/disputes", "has_more": false, "data": disputes})
	}
	expected := Expected{Kind: OrderOneTime, Order: trialDisputeOrder, LicenseID: trialDisputeLicence, AmountMinor: 9900, Currency: "USD"}
	open := object("dispute-list-open.json", func(map[string]any) {})
	lost := object("dispute-list-lost.json", func(o map[string]any) { o["id"], o["amount"] = second, 5000 })
	list = of(open, lost)
	fact, err := provider.Confirm(context.Background(), stripeCredentials(t), trialDisputeIntent, expected)
	if err != nil || len(fact.Disputes) != 2 {
		t.Fatalf("the fact: %+v %v", fact, err)
	}
	if d := fact.Disputes[0]; d.ID != trialDisputeID || d.Status != "needs_response" || d.AmountMinor != 9900 || !DisputeOpen(d.Status) {
		t.Fatalf("the open dispute: %+v", d)
	}
	if d := fact.Disputes[1]; d.ID != second || d.Status != "lost" || d.AmountMinor != 5000 || DisputeOpen(d.Status) {
		t.Fatalf("the lost dispute: %+v", d)
	}
	for name, edit := range map[string]func(map[string]any){
		"no amount":        func(o map[string]any) { delete(o, "amount") },
		"zero":             func(o map[string]any) { o["amount"] = 0 },
		"another currency": func(o map[string]any) { o["currency"] = "eur" },
	} {
		list = of(object("dispute-list-open.json", edit))
		if _, err := provider.Confirm(context.Background(), stripeCredentials(t), trialDisputeIntent, expected); !errors.Is(err, ErrUnexpectedState) {
			t.Fatalf("an open dispute, %s: %v", name, err)
		}
	}
	// Closed in our favour, its amount is not needed (nothing freezes or goes back on it).
	list = of(object("dispute-list-open.json", func(o map[string]any) { o["status"] = "won"; delete(o, "amount") }))
	if fact, err := provider.Confirm(context.Background(), stripeCredentials(t), trialDisputeIntent, expected); err != nil || fact.Outcome != OutcomePaid || len(fact.Disputes) != 1 {
		t.Fatalf("a won dispute without its amount: %+v %v", fact, err)
	}
	for status, open := range map[string]bool{"warning_needs_response": true, "warning_under_review": true, "needs_response": true, "under_review": true,
		"warning_closed": false, "won": false, "lost": false, "prevented": false, "": false} {
		if DisputeOpen(status) != open {
			t.Fatalf("DisputeOpen(%q) is not %v", status, open)
		}
	}
}
