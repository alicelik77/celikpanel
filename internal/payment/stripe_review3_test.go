package payment

// The third fix round, after the second independent review (29 November 2026): each test fails
// without its fix.

import (
	"errors"
	"testing"
	"time"
)

// thinNotification is a thin event notification in the shape of Stripe's documentation
// (docs.stripe.com/events/how-events-work, "Notification payload structure", read 29 November
// 2026): its example is a v2.core.account.updated notification; this one names a v1 type from the
// thin event catalog (docs.stripe.com/api/v2/core/events/event-types lists v1.charge.refunded,
// v1.charge.dispute.closed, v1.checkout.session.completed, v1.refund.updated) and a charge as its
// related object. It is from the documentation, not from the trial (the trial's destination was
// made with the snapshot format).
func thinNotification(kind, relatedID, relatedType string) string {
	return `{"id":"evt_test_65UIRNU7G1XbhCfOim416TgmEI4ASQ3jHxXt8RFwXoeVwO","object":"v2.core.event","type":"` + kind + `","livemode":false,` +
		`"created":"2026-11-29T13:00:28.435Z","context":null,"reason":{"type":"request","request":{"id":"req_v2y9y15XqG3Futmjg","idempotency_key":"ik_TgmEI3jHxXt8RFw4jS7ve2QcAReDQWBjPAkAEUm"}},` +
		`"related_object":{"id":"` + relatedID + `","type":"` + relatedType + `","url":"/v1/charges/` + relatedID + `"}}`
}

// 5. Stripe's thin events are not swallowed: a verified notification in the thin format (object
// "v2.core.event", a type prefixed with its API, a related_object and no data) is unreadable --
// never "ignored", which the store records as handled. What it says that can help the operator is
// kept: its type when it is the thin twin of one we know, and the related object's id when it has
// a payment's shape. Before the fix each was answered as ignored with no error.
func TestStripeThinEventsAreNotSwallowed(t *testing.T) {
	provider := &Stripe{Now: func() time.Time { return testNow }}
	for _, c := range []struct {
		kind, related, relatedType string
		wantType, wantCharge       string
	}{
		{"v1.charge.refunded", "ch_3XjavnI34JRo55HF3ZCy19Et", "charge", "v1.charge.refunded", "ch_3XjavnI34JRo55HF3ZCy19Et"},
		{"v1.charge.dispute.closed", "du_8Sor38U16UNf93PHy78USzhC", "dispute", "v1.charge.dispute.closed", ""},
		{"v2.core.account.updated", "acct_1T93Q4Pmpb34Vto6", "v2.core.account", "", ""},
		{"v1.billing.meter.error_report_triggered", "mtr_1", "billing.meter", "", ""},
	} {
		event, err := stripeNotification(t, provider, thinNotification(c.kind, c.related, c.relatedType), true)
		if !errors.Is(err, ErrUnreadableNotification) || errors.Is(err, ErrInvalidNotification) || event.Kind != EventIgnored ||
			event.EventID == "" || event.Type != c.wantType || event.Charge != c.wantCharge {
			t.Fatalf("%s: %+v %v", c.kind, event, err)
		}
		// Unsigned, it is what it always was: a notification that does not verify.
		if _, err := stripeNotification(t, provider, thinNotification(c.kind, c.related, c.relatedType), false); !errors.Is(err, ErrInvalidNotification) {
			t.Fatalf("%s unsigned: %v", c.kind, err)
		}
	}
	// A snapshot event of a type we do not read is still received and ignored (nothing to do).
	if event, err := stripeNotification(t, provider, `{"id":"evt_1","object":"event","type":"customer.created","data":{"object":{"id":"cus_1"}}}`, true); err != nil || event.Kind != EventIgnored {
		t.Fatalf("a snapshot event we do not read: %+v %v", event, err)
	}
}
