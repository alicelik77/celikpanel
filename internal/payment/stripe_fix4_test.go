package payment

// The fourth fix round, after the check of the third (29 November 2026): each test fails without
// its fix.

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"
)

// 1. An open dispute is never hidden behind a lost one. In the trial fixture's shape (its lost and
// its open dispute objects; the second dispute gets another id): a dispute lost for part of the
// amount and another still open, in both list orders, report the OPEN status with what the lost
// one took (a partial taking-back); the second lost for the rest is a reversal; a dispute lost
// for part and another won stays as before (partial, "lost"); lost for the whole with another open
// is a reversal whatever status is reported. Before the fix the first lost dispute answered "lost"
// and the open one was never reported.
func TestAnOpenDisputeIsNeverHiddenBehindALostOne(t *testing.T) {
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
	lostFor := func(amount int64) map[string]any {
		return object("dispute-list-lost.json", func(o map[string]any) { o["amount"] = amount })
	}
	secondOpen := object("dispute-list-open.json", func(o map[string]any) { o["id"], o["status"] = second, "under_review" })
	secondLost := object("dispute-list-lost.json", func(o map[string]any) { o["id"], o["amount"] = second, 4900 })
	secondWon := object("dispute-list-lost.json", func(o map[string]any) { o["id"], o["status"] = second, "won" })
	var list string
	fake.on(http.MethodGet, "/v1/disputes", func(recordedRequest) (int, string) { return 200, list })
	of := func(disputes ...map[string]any) string {
		return mustJSON(t, map[string]any{"object": "list", "url": "/v1/disputes", "has_more": false, "data": disputes})
	}
	expected := Expected{Kind: OrderOneTime, Order: trialDisputeOrder, LicenseID: trialDisputeLicence, AmountMinor: 9900, Currency: "USD"}
	for _, c := range []struct {
		name    string
		list    string
		outcome Outcome
		status  string
		lost    int64
	}{
		{"lost for part, then another open", of(lostFor(5000), secondOpen), OutcomePartlyRefunded, "under_review", 5000},
		{"another open, then lost for part", of(secondOpen, lostFor(5000)), OutcomePartlyRefunded, "under_review", 5000},
		{"the second lost for the rest", of(secondLost, lostFor(5000)), OutcomeReversed, "lost", 9900},
		{"lost for part, and another won", of(secondWon, lostFor(5000)), OutcomePartlyRefunded, "lost", 5000},
		{"lost for the whole, and another open", of(secondOpen, lostFor(9900)), OutcomeReversed, "under_review", 9900},
	} {
		list = c.list
		fact, err := provider.Confirm(context.Background(), stripeCredentials(t), trialDisputeIntent, expected)
		if err != nil || fact.Outcome != c.outcome || fact.DisputeStatus != c.status || fact.DisputeLostMinor != c.lost || !fact.Disputed || fact.PaidMinor != 9900 {
			t.Fatalf("%s: outcome %s, status %s, lost %d, %v", c.name, fact.Outcome, fact.DisputeStatus, fact.DisputeLostMinor, err)
		}
	}
}
