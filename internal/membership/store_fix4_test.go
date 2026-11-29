package membership

// The fourth fix round, after the check of the third (29 November 2026): each test fails without
// its fix.

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/payment"
)

// partLostWords is the operator's matter for a payment of 9900 a lost dispute took 5000 of
// (fourth fix round, 2: what the operator must check).
const partLostWords = "5000 of 9900 taken back by a lost dispute at the provider; the licence is unchanged; " +
	"a disputed amount can differ from the payment, for example by currency fluctuation: look at the dispute at the provider to see whether the whole payment went back"

// disputeObject is the trial's dispute object of this fixture (the session's payment), edited.
func disputeObject(t *testing.T, fixture, session string, edit func(map[string]any)) map[string]any {
	t.Helper()
	var list struct {
		Data []map[string]any `json:"data"`
	}
	if err := json.Unmarshal([]byte(trialAnswer(t, fixture, session)), &list); err != nil || len(list.Data) != 1 {
		t.Fatalf("the fixture %s: %v", fixture, err)
	}
	edit(list.Data[0])
	return list.Data[0]
}

// disputeList is a list answer of these dispute objects, in this order.
func disputeList(t *testing.T, disputes ...map[string]any) string {
	t.Helper()
	raw, err := json.Marshal(map[string]any{"object": "list", "url": "/v1/disputes", "has_more": false, "data": disputes})
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// openMatters lists an order's open matters by kind.
func openMatters(t *testing.T, s *Service, orderID string) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, a := range must(s.AttentionOrders()) {
		if a.Order.ID == orderID {
			out[a.Kind] = a.Detail
		}
	}
	return out
}

// 1. An open dispute is never hidden behind a lost one, in the trial fixture's shape. The check's
// sequence: a payment of 9900; dispute D1 lost for 5000 (partly taken back, its matter closed);
// dispute D2 opens -- in both list orders: the open status is stored, the dispute's matter is open
// beside the partial one, and the order is asked about daily whatever its age; D2 is then lost for
// the rest and the daily question alone (no notification) finds it: a reversal, the licence's time
// taken back exactly as the trial's dispute lost in full takes it. Lost for part with another won
// stays as before. Before the fix D2's opening left "lost" stored, no matter for D2, and after the
// recheck window the payment was never asked about again; the loss of the rest was never seen.
func TestAnOpenDisputeIsNeverHiddenBehindALostOne(t *testing.T) {
	const second = "du_7Ezg57T19HBe07QIp95RBoi6"
	due := func(site *storeSite, id string) bool {
		t.Helper()
		for _, o := range must(site.s.dueOrders()) {
			if o.ID == id {
				return true
			}
		}
		return false
	}
	setList := func(site *storeSite, session, list string) {
		site.stripe.mu.Lock()
		site.stripe.sessions[session].disputed, site.stripe.sessions[session].disputeList = true, list
		site.stripe.mu.Unlock()
	}
	event := func(site *storeSite, id, kind string, object map[string]any) {
		t.Helper()
		if status, body := site.event(trialDisputeEvent(t, id, kind, disputeList(t, object)), site.webhook); status != 200 {
			t.Fatalf("%s: %d %s", kind, status, body)
		}
	}
	// The control: the trial's dispute lost in full, at the same moment, on a site of its own.
	type result struct {
		state     string
		fromFree  int64
		revoked   bool
		remaining map[string]string
	}
	late := func(site *storeSite) int64 { return site.s.Now() + RecheckWindow + 2*86400 }
	control := func() result {
		site := newStoreSite(t, "test", "test")
		freeEnd := site.expires()
		session, order := site.paidThroughThePage()
		open := disputeObject(t, "dispute-list-open.json", session, func(map[string]any) {})
		setList(site, session, disputeList(t, open))
		event(site, "evt_fix4_control_created", "charge.dispute.created", open)
		site.at(late(site))
		setList(site, session, trialAnswer(t, "dispute-list-lost.json", session))
		must(site.s.Reconcile(t.Context(), site.handler.Payments, must(LoadConfig(site.dir)), "reconcile:test"))
		revoked, _, _ := site.s.LicenceRevocation(site.licence.ID)
		return result{must(site.s.GetOrder(order.ID)).State, site.expires() - freeEnd, revoked, openMatters(t, site.s, order.ID)}
	}()
	if control.state != OrderRefunded {
		t.Fatalf("the control (lost in full): %+v", control)
	}
	for _, d2First := range []bool{true, false} {
		site := newStoreSite(t, "test", "test")
		freeEnd := site.expires()
		session, order := site.paidThroughThePage()
		d1 := disputeObject(t, "dispute-list-lost.json", session, func(o map[string]any) { o["amount"] = 5000 })
		setList(site, session, disputeList(t, d1))
		event(site, "evt_fix4_d1_lost", "charge.dispute.closed", d1)
		if m := openMatters(t, site.s, order.ID); m[AttentionPartRefund] == "" || m[AttentionDispute] != "" {
			t.Fatalf("D1 lost for part: %q", m)
		}
		d2 := disputeObject(t, "dispute-list-open.json", session, func(o map[string]any) { o["id"] = second })
		if d2First {
			setList(site, session, disputeList(t, d2, d1))
		} else {
			setList(site, session, disputeList(t, d1, d2))
		}
		event(site, "evt_fix4_d2_created", "charge.dispute.created", d2)
		var stored string
		if err := site.s.DB().QueryRow("SELECT dispute_status FROM store_payments WHERE order_id=?", order.ID).Scan(&stored); err != nil || stored != "needs_response" {
			t.Fatalf("D2 open (D2 first %v): stored %q (%v)", d2First, stored, err)
		}
		if m := openMatters(t, site.s, order.ID); m[AttentionDispute] != "needs_response" || m[AttentionPartRefund] == "" {
			t.Fatalf("D2 open (D2 first %v): the operator's matters %q", d2First, m)
		}
		if got := must(site.s.GetOrder(order.ID)); got.State != OrderPaid {
			t.Fatalf("D2 open: the order %s", got.State)
		}
		site.at(late(site)) // far older than the recheck window
		if !due(site, order.ID) {
			t.Fatalf("D2 open (D2 first %v): not asked about after the recheck window", d2First)
		}
		// D2 lost for the rest: no notification; the daily question finds it.
		d2lost := disputeObject(t, "dispute-list-lost.json", session, func(o map[string]any) { o["id"], o["amount"] = second, 4900 })
		if d2First {
			setList(site, session, disputeList(t, d2lost, d1))
		} else {
			setList(site, session, disputeList(t, d1, d2lost))
		}
		must(site.s.Reconcile(t.Context(), site.handler.Payments, must(LoadConfig(site.dir)), "reconcile:test"))
		revoked, _, _ := site.s.LicenceRevocation(site.licence.ID)
		got := result{must(site.s.GetOrder(order.ID)).State, site.expires() - freeEnd, revoked, openMatters(t, site.s, order.ID)}
		if got.state != control.state || got.fromFree != control.fromFree || got.revoked != control.revoked || len(got.remaining) != len(control.remaining) {
			t.Fatalf("D2 lost for the rest (D2 first %v): %+v, the full reversal: %+v", d2First, got, control)
		}
	}
	// Lost for part, and another won: as before -- the partial matter only, "lost" stored, and not
	// asked about once the recheck window is over.
	site := newStoreSite(t, "test", "test")
	session, order := site.paidThroughThePage()
	d1 := disputeObject(t, "dispute-list-lost.json", session, func(o map[string]any) { o["amount"] = 5000 })
	won := disputeObject(t, "dispute-list-lost.json", session, func(o map[string]any) { o["id"], o["status"] = second, "won" })
	setList(site, session, disputeList(t, won, d1))
	event(site, "evt_fix4_won", "charge.dispute.closed", won)
	if m := openMatters(t, site.s, order.ID); len(m) != 1 || m[AttentionPartRefund] != partLostWords {
		t.Fatalf("lost for part, another won: %q", m)
	}
	site.at(late(site))
	if due(site, order.ID) {
		t.Fatal("lost for part, another won: still asked about after the recheck window")
	}
}

// 2. The partial-loss matter says what the operator must check, and the operator's refund of such
// a payment, with no dispute open, says what is true for a closed dispute: the dispute is over,
// part of the payment already went back, nothing is sent, and the provider's Dashboard shows what
// remains -- never "the dispute decides". Nothing reaches the provider's refund endpoint. Before
// the fix the matter did not say that the disputed amount can differ from the payment, and the
// refusal was "the payment is disputed; the dispute decides".
func TestThePartialLossMatterSaysWhatToCheck(t *testing.T) {
	site := newStoreSite(t, "test", "test")
	session, order := site.paidThroughThePage()
	d1 := disputeObject(t, "dispute-list-lost.json", session, func(o map[string]any) { o["amount"] = 5000 })
	site.stripe.mu.Lock()
	site.stripe.sessions[session].disputed, site.stripe.sessions[session].disputeList = true, disputeList(t, d1)
	site.stripe.mu.Unlock()
	if status, body := site.event(trialDisputeEvent(t, "evt_fix4_partlost", "charge.dispute.closed", disputeList(t, d1)), site.webhook); status != 200 {
		t.Fatalf("the dispute's event: %d %s", status, body)
	}
	if m := openMatters(t, site.s, order.ID); m[AttentionPartRefund] != partLostWords {
		t.Fatalf("the operator's matter: %q\nwant %q", m[AttentionPartRefund], partLostWords)
	}
	r, o, err := site.s.OperatorRefund(t.Context(), site.handler.Payments, must(LoadConfig(site.dir)), "operator:test", order.ID, "an exceptional refund")
	if !errors.Is(err, payment.ErrDisputeLostPart) || strings.Contains(err.Error(), "the dispute decides") || o.State != OrderPaid {
		t.Fatalf("the operator's refund: %v (order %s)", err, o.State)
	}
	if r.State != "final" || r.Outcome != "part taken back by a lost dispute, none open" {
		t.Fatalf("the refund's record: %+v", r)
	}
	if m := openMatters(t, site.s, order.ID); m[AttentionRefund] != "the operator's refund got a final answer: part taken back by a lost dispute, none open" {
		t.Fatalf("the refund's matter: %q", m)
	}
	site.stripe.mu.Lock()
	sent := site.stripe.refunds
	site.stripe.mu.Unlock()
	if sent != 0 {
		t.Fatalf("%d refunds reached the provider", sent)
	}
}
