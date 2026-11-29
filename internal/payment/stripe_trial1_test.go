package payment

// The first Stripe test-mode trial (28 November 2026, UTC; the report is
// .claude/handover/STRIPE-TRIAL-1-REPORT.md in the coordinating checkout): Stripe's real answers
// of that run, scrubbed (no key, no signing secret, the payer's address and IP replaced, account
// details removed) and kept in testdata/stripe-trial1, are fed to the parsers here. The fake
// servers elsewhere in this package answer the shapes this adapter was written for; these answer
// the shapes Stripe really sends.

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The trial's objects (test mode), as the fixtures name them.
const (
	trialDisputeOrder   = "CPC9d3bf2f34307d3bc599247c5db600056dfa3de12f801"
	trialDisputeLicence = "9d3bf2f34307d3bc599247c5db600056"
	trialDisputeIntent  = "pi_2Sfs76X73JYy71MJ7oakHQMg"
	trialDisputeCharge  = "ch_2Hat68S13IFx22IF7f5zeyyY"
	trialDisputeID      = "du_8Sor38U16UNf93PHy78USzhC"
)

// trialAnswer is one of the trial's answers as Stripe sent it (scrubbed).
func trialAnswer(t *testing.T, name string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", "stripe-trial1", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// trialEdited is a trial answer with some fields changed (an object the trial did not fetch,
// made from one it did, so its shape stays Stripe's).
func trialEdited(t *testing.T, name string, edit func(map[string]any)) string {
	t.Helper()
	var object map[string]any
	if err := json.Unmarshal([]byte(trialAnswer(t, name)), &object); err != nil {
		t.Fatal(err)
	}
	edit(object)
	return mustJSON(t, object)
}

// trialEvent wraps a real object in an event of this type, as Stripe's webhook body does.
func trialEvent(t *testing.T, id, kind, object string) string {
	t.Helper()
	return `{"id":"` + id + `","object":"event","api_version":"2025-03-31.basil","livemode":false,"type":"` + kind + `","data":{"object":` + object + `}}`
}

// firstOfList is the first object of a list answer.
func firstOfList(t *testing.T, list string) string {
	t.Helper()
	var answer struct {
		Data []json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal([]byte(list), &answer); err != nil || len(answer.Data) == 0 {
		t.Fatalf("not a list with data: %v", err)
	}
	return string(answer.Data[0])
}

// Step 14 of the trial (its FAIL): Stripe made dispute du_… for a payment made with its dispute
// card. The payment is confirmed with its dispute's status, through the PaymentIntent and through
// the charge, and the dispute's own webhook events are accepted. Before the fix every one of
// these was refused, because the adapter expected dp_ ids.
func TestTrialDisputeTakesTheRealShape(t *testing.T) {
	fake := newFakeServer(t)
	provider := &Stripe{BaseURL: fake.server.URL, Now: func() time.Time { return testNow }}
	fake.on(http.MethodGet, "/v1/payment_intents/"+trialDisputeIntent, func(recordedRequest) (int, string) {
		return 200, trialAnswer(t, "payment-intent-disputed.json")
	})
	fake.on(http.MethodGet, "/v1/charges/"+trialDisputeCharge, func(recordedRequest) (int, string) {
		return 200, trialAnswer(t, "charge-disputed.json")
	})
	disputes := "dispute-list-open.json"
	fake.on(http.MethodGet, "/v1/disputes", func(r recordedRequest) (int, string) {
		if query, _ := url.ParseQuery(r.Query); query.Get("charge") != trialDisputeCharge {
			return 400, `{"error":{"type":"invalid_request_error"}}`
		}
		return 200, trialAnswer(t, disputes)
	})
	expected := Expected{Kind: OrderOneTime, Order: trialDisputeOrder, LicenseID: trialDisputeLicence, AmountMinor: 9900, Currency: "USD"}
	for _, c := range []struct {
		list, status string
		outcome      Outcome
	}{
		{"dispute-list-open.json", "needs_response", OutcomePaid},
		{"dispute-list-lost.json", "lost", OutcomeReversed},
	} {
		disputes = c.list
		for _, reference := range []string{trialDisputeIntent, trialDisputeCharge} {
			fact, err := provider.Confirm(context.Background(), stripeCredentials(t), reference, expected)
			if err != nil || fact.Outcome != c.outcome || !fact.Disputed || fact.DisputeStatus != c.status || fact.PaymentID != trialDisputeIntent ||
				fact.PaidMinor != 9900 || fact.Currency != "USD" || fact.Live {
				t.Fatalf("%s through %s: %+v %v", c.status, reference, fact, err)
			}
		}
		// The dispute's own events: the dispute object is the event's object.
		for _, kind := range []string{"charge.dispute.created", "charge.dispute.updated", "charge.dispute.closed", "charge.dispute.funds_withdrawn"} {
			event, err := stripeNotification(t, provider, trialEvent(t, "evt_trial1_"+c.status, kind, firstOfList(t, trialAnswer(t, c.list))), true)
			if err != nil || event.Kind != EventDispute || event.Dispute != trialDisputeID || event.Reference != trialDisputeIntent || event.Charge != trialDisputeCharge {
				t.Fatalf("%s %s: %+v %v", c.status, kind, event, err)
			}
		}
	}
	// Both prefixes a real dispute carries (second fix round after the review, 4a): du_ (the
	// current reference, the trial) and dp_ (long-standing accounts); the same object with a dp_ id
	// is read the same way, in the list and in the dispute's events.
	prefixed := func(prefix string) string {
		return strings.Replace(trialAnswer(t, "dispute-list-open.json"), `"id": "du_`, `"id": "`+prefix, 1)
	}
	list := prefixed("dp_")
	fake.on(http.MethodGet, "/v1/disputes", func(recordedRequest) (int, string) { return 200, list })
	if fact, err := provider.Confirm(context.Background(), stripeCredentials(t), trialDisputeIntent, expected); err != nil || !fact.Disputed || fact.DisputeStatus != "needs_response" {
		t.Fatalf("a dp_ dispute: %+v %v", fact, err)
	}
	if event, err := stripeNotification(t, provider, trialEvent(t, "evt_trial1_dp", "charge.dispute.created", firstOfList(t, list)), true); err != nil ||
		event.Kind != EventDispute || !strings.HasPrefix(event.Dispute, "dp_") || event.Reference != trialDisputeIntent {
		t.Fatalf("a dp_ dispute event: %+v %v", event, err)
	}
	// Any other shape is not a dispute's: refused in the list; in a verified event it is a
	// notification we do not read (4b), never a forgery, and what could be read is kept.
	list = prefixed("dq_")
	if _, err := provider.Confirm(context.Background(), stripeCredentials(t), trialDisputeIntent, expected); !errors.Is(err, ErrUnexpectedState) {
		t.Fatalf("a dq_ dispute: %v", err)
	}
	event, err := stripeNotification(t, provider, trialEvent(t, "evt_trial1_dq", "charge.dispute.created", firstOfList(t, list)), true)
	if !errors.Is(err, ErrUnreadableNotification) || errors.Is(err, ErrInvalidNotification) || event.EventID != "evt_trial1_dq" ||
		event.PaymentIntent != trialDisputeIntent || event.Charge != trialDisputeCharge || event.Kind != EventIgnored {
		t.Fatalf("a verified event of another shape: %+v %v", event, err)
	}
	// The same body unsigned is what it always was: a notification that does not verify.
	if _, err := stripeNotification(t, provider, trialEvent(t, "evt_trial1_dq", "charge.dispute.created", firstOfList(t, list)), false); !errors.Is(err, ErrInvalidNotification) {
		t.Fatalf("an unsigned event of another shape: %v", err)
	}
	// Every other verified shape the adapter refuses is read the same way (an id of another shape).
	for kind, object := range map[string]string{
		"checkout.session.completed":    `{"id":"xx_1","payment_intent":"` + trialDisputeIntent + `"}`,
		"invoice.paid":                  `{"id":"xx_1"}`,
		"refund.updated":                `{"id":"xx_1","payment_intent":"` + trialDisputeIntent + `","charge":"` + trialDisputeCharge + `"}`,
		"charge.refunded":               `{"payment_intent":"` + trialDisputeIntent + `"}`,
		"customer.subscription.updated": `{"id":"xx_1"}`,
	} {
		if _, err := stripeNotification(t, provider, trialEvent(t, "evt_trial1_shape", kind, object), true); !errors.Is(err, ErrUnreadableNotification) {
			t.Fatalf("%s of another shape: %v", kind, err)
		}
	}
	if _, err := stripeNotification(t, provider, `{"id":"","type":""}`, true); !errors.Is(err, ErrUnreadableNotification) {
		t.Fatalf("a verified body with no event: %v", err)
	}
}

// The trial's other answers, through the same parsers: every id and field the adapter reads, in
// the shape Stripe sent it (the table of the fix round's report).
func TestTrialAnswersMatchTheParsers(t *testing.T) {
	fake := newFakeServer(t)
	provider := &Stripe{BaseURL: fake.server.URL, Now: func() time.Time { return testNow }}
	credentials := stripeCredentials(t)
	// Checkout Sessions: open after a declined card, ended by the API, paid after 3-D Secure.
	const paidOrder, paidLicence = "CPC7770921577f4c1d97a55db537b563f9f1fe36643a719", "7770921577f4c1d97a55db537b563f9f"
	const paidSession, paidIntent, paidCharge = "cs_test_c3yfiH6QDKWWt572Ch8pbAAyhVH5ojVvFSUzdaHczMWz3IDr8CJYyGkTpo", "pi_3LutssY77YJl01EB8YcNToDI", "ch_6FjqroP85UQh82UO11CqYCqR"
	const expiredOrder, expiredLicence = "CPCe330565fe8b79dbb83619bd150d5d385a5791db2494a", "e330565fe8b79dbb83619bd150d5d385"
	const expiredSession = "cs_test_f4L6F0JvgA94IEXrexKLQdZLCsYakpcfugvsDB1eX97i7ZkSjaP0GNFyvj"
	paid := Expected{Kind: OrderOneTime, Order: paidOrder, LicenseID: paidLicence, AmountMinor: 9900, Currency: "USD"}
	session := "session-open-after-decline.json"
	fake.on(http.MethodGet, "/v1/checkout/sessions/"+paidSession, func(recordedRequest) (int, string) { return 200, trialAnswer(t, session) })
	fake.on(http.MethodGet, "/v1/checkout/sessions/"+expiredSession, func(recordedRequest) (int, string) { return 200, trialAnswer(t, "session-expired.json") })
	fake.on(http.MethodGet, "/v1/payment_intents/"+paidIntent, func(recordedRequest) (int, string) { return 200, trialAnswer(t, "payment-intent-paid.json") })
	// The trial fetched no charge object of this payment: it is made from the trial's other
	// one-time charge (same shape), with this payment's ids and no dispute.
	fake.on(http.MethodGet, "/v1/charges/"+paidCharge, func(recordedRequest) (int, string) {
		return 200, trialEdited(t, "charge-disputed.json", func(o map[string]any) {
			o["id"], o["payment_intent"], o["disputed"], o["dispute"] = paidCharge, paidIntent, false, nil
			o["metadata"] = map[string]any{"order": paidOrder, "license_id": paidLicence}
		})
	})
	fact, err := provider.Confirm(context.Background(), credentials, paidSession, paid)
	if err != nil || fact.Outcome != OutcomeNotPaid || fact.Status != StatusPending || !fact.CheckoutOpen {
		t.Fatalf("the session after a declined card: %+v %v", fact, err)
	}
	fact, err = provider.Confirm(context.Background(), credentials, expiredSession, Expected{Kind: OrderOneTime, Order: expiredOrder, LicenseID: expiredLicence, AmountMinor: 9900, Currency: "USD"})
	if err != nil || fact.Outcome != OutcomeNotPaid || fact.Status != StatusExpired || fact.CheckoutOpen {
		t.Fatalf("the session ended by the API: %+v %v", fact, err)
	}
	session = "session-paid-after-3ds.json"
	fact, err = provider.Confirm(context.Background(), credentials, paidSession, paid)
	if err != nil || fact.Outcome != OutcomePaid || fact.PaymentID != paidIntent || fact.PaidMinor != 9900 || fact.Live || fact.CheckoutOpen {
		t.Fatalf("the session paid after 3-D Secure: %+v %v", fact, err)
	}
	if s, err := provider.Session(context.Background(), credentials, expiredSession); err != nil || s.Status != "expired" {
		t.Fatalf("Session on the ended one: %+v %v", s, err)
	}
	// A refund's event (refund.updated carries the refund object).
	var refund struct {
		ID            string `json:"id"`
		PaymentIntent string `json:"payment_intent"`
		Charge        string `json:"charge"`
	}
	if err := json.Unmarshal([]byte(trialAnswer(t, "refund.json")), &refund); err != nil {
		t.Fatal(err)
	}
	event, err := stripeNotification(t, provider, trialEvent(t, "evt_trial1_refund", "refund.updated", trialAnswer(t, "refund.json")), true)
	if err != nil || event.Kind != EventRefund || !strings.HasPrefix(refund.ID, "re_") || event.Refund != refund.ID ||
		!strings.HasPrefix(refund.PaymentIntent, "pi_") || event.Reference != refund.PaymentIntent || !strings.HasPrefix(refund.Charge, "ch_") || event.Charge != refund.Charge {
		t.Fatalf("refund.updated: %+v %v", event, err)
	}
	// A renewal invoice paid by its PaymentIntent and the $0 creation invoice. The trial's
	// subscription was made by hand without our metadata; ours carries it (subscription_data).
	const renewalOrderID = "CPS" + licenseID + "abcdefabcdef"
	withOurs := func(o map[string]any) {
		o["metadata"] = map[string]any{"license_id": licenseID, "order": renewalOrderID}
	}
	fake.on(http.MethodGet, "/v1/subscriptions/sub_6Auv5AI46TKc13KAwrEgNAuP", func(recordedRequest) (int, string) {
		return 200, trialEdited(t, "subscription.json", withOurs)
	})
	fake.on(http.MethodGet, "/v1/invoices/in_8Zbc0ZC06QTp37YKsE6AZ0SX", func(recordedRequest) (int, string) { return 200, trialAnswer(t, "invoice-renewal.json") })
	fake.on(http.MethodGet, "/v1/invoices/in_8Qok2EB18SLu48JD14QLudCi", func(recordedRequest) (int, string) { return 200, trialAnswer(t, "invoice-setup.json") })
	fake.on(http.MethodGet, "/v1/invoice_payments", strictInvoicePayments(t))
	fake.on(http.MethodGet, "/v1/payment_intents/pi_4Enq6JY44JSz83MJ3jsU16yw", func(recordedRequest) (int, string) { return 200, trialAnswer(t, "payment-intent-of-renewal.json") })
	fake.on(http.MethodGet, "/v1/charges/ch_0Vap1MI40FJo50AE0PFJLPuf", func(recordedRequest) (int, string) { return 200, trialAnswer(t, "charge-of-renewal.json") })
	renewal := Expected{Kind: OrderRenewalInvoice, Order: renewalOrderID, LicenseID: licenseID, AmountMinor: 9900, Currency: "USD"}
	for _, reference := range []string{"in_8Zbc0ZC06QTp37YKsE6AZ0SX", "pi_4Enq6JY44JSz83MJ3jsU16yw", "ch_0Vap1MI40FJo50AE0PFJLPuf"} {
		fact, err := provider.Confirm(context.Background(), credentials, reference, renewal)
		if err != nil || fact.Outcome != OutcomePaid || fact.Kind != OrderRenewalInvoice || fact.PaymentID != "pi_4Enq6JY44JSz83MJ3jsU16yw" ||
			fact.Subscription != "sub_6Auv5AI46TKc13KAwrEgNAuP" || fact.Customer != "cus_WgVxo8I9HzvIbb" {
			t.Fatalf("the renewal through %s: %+v %v", reference, fact, err)
		}
	}
	if fact, err := provider.Confirm(context.Background(), credentials, "in_8Qok2EB18SLu48JD14QLudCi", renewal); err != nil || fact.Outcome != OutcomeNothingCharged || fact.Kind != OrderSetupInvoice {
		t.Fatalf("the $0 creation invoice: %+v %v", fact, err)
	}
	if fact, err := provider.ConfirmRenewal(context.Background(), credentials, "sub_6Auv5AI46TKc13KAwrEgNAuP", licenseID, false); err != nil || fact.Mismatch || !fact.Active || fact.Customer != "cus_WgVxo8I9HzvIbb" {
		t.Fatalf("the subscription: %+v %v", fact, err)
	}
}

// 2. A renewal's invoice is found from its payment only with filters Stripe's reference names: by
// the PaymentIntent (the trial: 200 with the invoice), never by the charge (the trial: 400
// "Received unknown parameter: payment[charge]"). A charge without a PaymentIntent is not
// guessed at: it is an unexpected state for the operator, and no refused request is sent.
func TestTrialARenewalsInvoiceIsFoundOnlyByDocumentedFilters(t *testing.T) {
	fake := newFakeServer(t)
	provider := &Stripe{BaseURL: fake.server.URL, Now: func() time.Time { return testNow }}
	const renewalOrderID = "CPS" + licenseID + "abcdefabcdef"
	fake.on(http.MethodGet, "/v1/subscriptions/sub_6Auv5AI46TKc13KAwrEgNAuP", func(recordedRequest) (int, string) {
		return 200, trialEdited(t, "subscription.json", func(o map[string]any) {
			o["metadata"] = map[string]any{"license_id": licenseID, "order": renewalOrderID}
		})
	})
	fake.on(http.MethodGet, "/v1/invoices/in_8Zbc0ZC06QTp37YKsE6AZ0SX", func(recordedRequest) (int, string) { return 200, trialAnswer(t, "invoice-renewal.json") })
	fake.on(http.MethodGet, "/v1/invoice_payments", strictInvoicePayments(t))
	fake.on(http.MethodGet, "/v1/payment_intents/pi_4Enq6JY44JSz83MJ3jsU16yw", func(recordedRequest) (int, string) { return 200, trialAnswer(t, "payment-intent-of-renewal.json") })
	fake.on(http.MethodGet, "/v1/charges/ch_0Vap1MI40FJo50AE0PFJLPuf", func(recordedRequest) (int, string) { return 200, trialAnswer(t, "charge-of-renewal.json") })
	// The same charge as if it had been made without a PaymentIntent.
	const lone = "ch_2Nqj3YO63ZSz92QP0OAAFtcxt"
	fake.on(http.MethodGet, "/v1/charges/"+lone, func(recordedRequest) (int, string) {
		return 200, trialEdited(t, "charge-of-renewal.json", func(o map[string]any) { o["id"], o["payment_intent"] = lone, nil })
	})
	renewal := Expected{Kind: OrderRenewalInvoice, Order: renewalOrderID, LicenseID: licenseID, AmountMinor: 9900, Currency: "USD"}
	fact, err := provider.Confirm(context.Background(), stripeCredentials(t), "pi_4Enq6JY44JSz83MJ3jsU16yw", renewal)
	if err != nil || fact.Outcome != OutcomePaid || fact.Kind != OrderRenewalInvoice || fact.PaymentID != "pi_4Enq6JY44JSz83MJ3jsU16yw" {
		t.Fatalf("the renewal through its PaymentIntent: %+v %v", fact, err)
	}
	if _, err := provider.Confirm(context.Background(), stripeCredentials(t), lone, renewal); !errors.Is(err, ErrUnexpectedState) {
		t.Fatalf("a charge without a PaymentIntent: %v", err)
	}
	fake.mu.Lock()
	defer fake.mu.Unlock()
	for _, r := range fake.received {
		if r.Path == "/v1/invoice_payments" && strings.Contains(r.Query, "charge") {
			t.Fatalf("a filter Stripe refuses was sent: %s", r.Query)
		}
	}
}

// strictInvoicePayments answers /v1/invoice_payments from the trial's answers and refuses, as
// Stripe did, every parameter its reference does not name (the trial's 400 for payment[charge]).
func strictInvoicePayments(t *testing.T) func(recordedRequest) (int, string) {
	return func(r recordedRequest) (int, string) {
		query, _ := url.ParseQuery(r.Query)
		for name := range query {
			switch name {
			case "invoice", "status", "limit", "starting_after", "ending_before", "created",
				"payment[type]", "payment[payment_intent]", "payment[payment_record]":
			default:
				return 400, trialAnswer(t, "invoice-payments-charge-filter-refused.json")
			}
		}
		if kind := query.Get("payment[type]"); kind != "" && kind != "payment_intent" && kind != "payment_record" {
			return 400, `{"error":{"type":"invalid_request_error","param":"payment[type]"}}`
		}
		switch {
		case query.Get("invoice") == "in_8Zbc0ZC06QTp37YKsE6AZ0SX":
			return 200, trialAnswer(t, "invoice-payments-by-invoice.json")
		case query.Get("payment[payment_intent]") == "pi_4Enq6JY44JSz83MJ3jsU16yw":
			return 200, trialAnswer(t, "invoice-payments-by-intent.json")
		}
		return 200, `{"object":"list","data":[],"has_more":false,"url":"/v1/invoice_payments"}`
	}
}

// Second fix round after the review, 5: every dispute of a payment is read. Two disputes on one
// charge (the trial's dispute object, the second made from it), in both orders: a lost one is money
// taken back whatever the other says; otherwise an open one is open; two closed ones leave the
// payment paid. The list is paged with starting_after while has_more (bounded). Before the fix the
// adapter asked for one dispute (limit=1) and read only the first of the list.
func TestEveryDisputeOfAPaymentIsRead(t *testing.T) {
	fake := newFakeServer(t)
	provider := &Stripe{BaseURL: fake.server.URL, Now: func() time.Time { return testNow }}
	fake.on(http.MethodGet, "/v1/payment_intents/"+trialDisputeIntent, func(recordedRequest) (int, string) {
		return 200, trialAnswer(t, "payment-intent-disputed.json")
	})
	fake.on(http.MethodGet, "/v1/charges/"+trialDisputeCharge, func(recordedRequest) (int, string) {
		return 200, trialAnswer(t, "charge-disputed.json")
	})
	dispute := func(id, status string) map[string]any {
		var object map[string]any
		if err := json.Unmarshal([]byte(firstOfList(t, trialAnswer(t, "dispute-list-open.json"))), &object); err != nil {
			t.Fatal(err)
		}
		object["id"], object["status"] = id, status
		return object
	}
	list := func(more bool, disputes ...map[string]any) string {
		return mustJSON(t, map[string]any{"object": "list", "url": "/v1/disputes", "has_more": more, "data": disputes})
	}
	var pages []string
	fake.on(http.MethodGet, "/v1/disputes", func(r recordedRequest) (int, string) {
		query, _ := url.ParseQuery(r.Query)
		if query.Get("charge") != trialDisputeCharge {
			return 400, `{"error":{"type":"invalid_request_error"}}`
		}
		if query.Get("starting_after") == "" {
			return 200, pages[0]
		}
		return 200, pages[1]
	})
	expected := Expected{Kind: OrderOneTime, Order: trialDisputeOrder, LicenseID: trialDisputeLicence, AmountMinor: 9900, Currency: "USD"}
	const one, two = "du_8Sor38U16UNf93PHy78USzhC", "du_7Ezg57T19HBe07QIp95RBoi6"
	for _, c := range []struct {
		name    string
		pages   []string
		outcome Outcome
		status  string
	}{
		{"lost, then won", []string{list(false, dispute(one, "lost"), dispute(two, "won"))}, OutcomeReversed, "lost"},
		{"won, then lost", []string{list(false, dispute(one, "won"), dispute(two, "lost"))}, OutcomeReversed, "lost"},
		{"open, then won", []string{list(false, dispute(one, "needs_response"), dispute(two, "won"))}, OutcomePaid, "needs_response"},
		{"won, then open", []string{list(false, dispute(one, "won"), dispute(two, "under_review"))}, OutcomePaid, "under_review"},
		{"both closed", []string{list(false, dispute(one, "won"), dispute(two, "warning_closed"))}, OutcomePaid, "won"},
		{"lost on the next page", []string{list(true, dispute(one, "won")), list(false, dispute(two, "lost"))}, OutcomeReversed, "lost"},
	} {
		pages = c.pages
		fact, err := provider.Confirm(context.Background(), stripeCredentials(t), trialDisputeIntent, expected)
		if err != nil || fact.Outcome != c.outcome || fact.DisputeStatus != c.status || !fact.Disputed {
			t.Fatalf("%s: %+v %v", c.name, fact, err)
		}
	}
	// The second page was asked for after the first page's last dispute, with the documented limit.
	fake.mu.Lock()
	var asked []string
	for _, r := range fake.received {
		if r.Path == "/v1/disputes" {
			asked = append(asked, r.Query)
		}
	}
	fake.mu.Unlock()
	last, _ := url.ParseQuery(asked[len(asked)-1])
	if last.Get("starting_after") != one || last.Get("limit") != "100" {
		t.Fatalf("the second page: %s", asked[len(asked)-1])
	}
	// A list that never ends is not read for ever.
	pages = []string{list(true, dispute(one, "won")), list(true, dispute(two, "won"))}
	if _, err := provider.Confirm(context.Background(), stripeCredentials(t), trialDisputeIntent, expected); !errors.Is(err, ErrUnexpectedState) {
		t.Fatalf("an endless list: %v", err)
	}
}

// Second fix round after the review, 8: a renewal invoice's payment is the one that paid it. The
// invoice's payment list also holds attempts that did not pay (a declined first attempt stays
// "open", an abandoned one "canceled"); in the trial's shape, a failed attempt listed before the
// paid one. The fake answers both, whatever the status filter says, so the field decides. Before
// the fix the first listed attempt was read and its unpaid PaymentIntent made the paid invoice an
// unexpected state.
func TestARenewalInvoicesPaymentIsTheOneThatPaid(t *testing.T) {
	fake := newFakeServer(t)
	provider := &Stripe{BaseURL: fake.server.URL, Now: func() time.Time { return testNow }}
	const renewalOrderID = "CPS" + licenseID + "abcdefabcdef"
	const invoice, paidIntent, paidCharge = "in_8Zbc0ZC06QTp37YKsE6AZ0SX", "pi_4Enq6JY44JSz83MJ3jsU16yw", "ch_0Vap1MI40FJo50AE0PFJLPuf"
	const failedIntent = "pi_4Uad0DO64NUc01KS0kaZikou"
	fake.on(http.MethodGet, "/v1/subscriptions/sub_6Auv5AI46TKc13KAwrEgNAuP", func(recordedRequest) (int, string) {
		return 200, trialEdited(t, "subscription.json", func(o map[string]any) {
			o["metadata"] = map[string]any{"license_id": licenseID, "order": renewalOrderID}
		})
	})
	fake.on(http.MethodGet, "/v1/invoices/"+invoice, func(recordedRequest) (int, string) { return 200, trialAnswer(t, "invoice-renewal.json") })
	fake.on(http.MethodGet, "/v1/payment_intents/"+paidIntent, func(recordedRequest) (int, string) { return 200, trialAnswer(t, "payment-intent-of-renewal.json") })
	fake.on(http.MethodGet, "/v1/charges/"+paidCharge, func(recordedRequest) (int, string) { return 200, trialAnswer(t, "charge-of-renewal.json") })
	fake.on(http.MethodGet, "/v1/payment_intents/"+failedIntent, func(recordedRequest) (int, string) {
		return 200, trialEdited(t, "payment-intent-of-renewal.json", func(o map[string]any) {
			o["id"], o["status"], o["amount_received"], o["latest_charge"] = failedIntent, "requires_payment_method", 0, nil
		})
	})
	var paid map[string]any
	if err := json.Unmarshal([]byte(firstOfList(t, trialAnswer(t, "invoice-payments-by-invoice.json"))), &paid); err != nil {
		t.Fatal(err)
	}
	attempt := func(status string) map[string]any {
		failed := map[string]any{}
		for k, v := range paid {
			failed[k] = v
		}
		failed["id"], failed["status"], failed["amount_paid"], failed["is_default"] = "inpay_2Esj3MO75MRg99OHczheai0", status, 0, false
		failed["payment"] = map[string]any{"type": "payment_intent", "payment_intent": failedIntent}
		failed["status_transitions"] = map[string]any{"canceled_at": nil, "paid_at": nil}
		return failed
	}
	renewal := Expected{Kind: OrderRenewalInvoice, Order: renewalOrderID, LicenseID: licenseID, AmountMinor: 9900, Currency: "USD"}
	for _, status := range []string{"open", "canceled"} {
		answer := mustJSON(t, map[string]any{"object": "list", "url": "/v1/invoice_payments", "has_more": false, "data": []any{attempt(status), paid}})
		fake.on(http.MethodGet, "/v1/invoice_payments", func(r recordedRequest) (int, string) {
			if query, _ := url.ParseQuery(r.Query); query.Get("invoice") != invoice {
				return 200, `{"object":"list","data":[],"has_more":false,"url":"/v1/invoice_payments"}`
			}
			return 200, answer
		})
		fact, err := provider.Confirm(context.Background(), stripeCredentials(t), invoice, renewal)
		if err != nil || fact.Outcome != OutcomePaid || fact.PaymentID != paidIntent || fact.PaidMinor != 9900 {
			t.Fatalf("a renewal invoice with an %s attempt before the paid one: %+v %v", status, fact, err)
		}
	}
	// Nothing paid among them: never a guessed payment.
	fake.on(http.MethodGet, "/v1/invoice_payments", func(recordedRequest) (int, string) {
		return 200, mustJSON(t, map[string]any{"object": "list", "url": "/v1/invoice_payments", "has_more": false, "data": []any{attempt("open")}})
	})
	if _, err := provider.Confirm(context.Background(), stripeCredentials(t), invoice, renewal); !errors.Is(err, ErrUnexpectedState) {
		t.Fatalf("an invoice marked paid with no paid payment listed: %v", err)
	}
}
