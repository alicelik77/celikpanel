package membership

// The second fix round after the independent review of the S2 fix rounds (29 November 2026):
// each test fails without its fix.

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"io"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/payment"
)

// 1. The payments list never says "not paid" about money it cannot know about: the member paid
// on the provider's page, the return page was never loaded and no webhook came. The list does not
// ask the provider, so it says "not confirmed yet" and leads to the order's page, which asks the
// provider and confirms the payment. Before the fix the list said "not paid yet" until a webhook,
// the order page or reconciliation confirmed it.
func TestThePaymentsListNeverSaysNotPaidAboutAPayment(t *testing.T) {
	site := newStoreSite(t, "test", "test")
	session := site.buy()
	order := must(site.s.OrderByProviderRef("stripe", session))
	site.stripe.pay(session) // paid at the provider; no return page, no webhook
	for lang, words := range map[string][2]string{
		"en": {"not confirmed yet", "not paid"},
		"tr": {"henüz onaylanmadı", "ödenmedi"},
	} {
		_, _, home := site.page(http.MethodGet, "lang="+lang, nil)
		link := `<a href="?action=order&amp;id=` + order.ID + `&amp;lang=` + lang + `">` + words[0] + `</a>`
		if !strings.Contains(home, link) || strings.Contains(home, words[1]) {
			t.Fatalf("%s: the payments list of a payment the provider has: %s", lang, home)
		}
	}
	if got := must(site.s.GetOrder(order.ID)); got.State != OrderPending {
		t.Fatalf("the home page changed the order: %s", got.State)
	}
	_, _, page := site.page(http.MethodGet, "action=order&id="+order.ID+"&lang=en", nil)
	if !strings.Contains(page, "Paid.") {
		t.Fatalf("the order's page does not confirm it: %s", page)
	}
}

// at sets the clock of the store (the pages and the test's own service) and of the payment
// adapter, which checks a checkout's end and a webhook's signature time against its own clock.
func (site *storeSite) at(now int64) {
	site.s.clock = func() int64 { return now }
	site.handler.ServiceClock = func() int64 { return now }
	site.handler.Payments = payment.NewRegistry(payment.Manual{}, &payment.Stripe{BaseURL: site.stripe.server.URL, Now: func() time.Time { return time.Unix(now, 0) }})
}

// refundedAtStripeNow is refundedAtStripe with the webhook signed at the store's clock (at).
func (site *storeSite) refundedAtStripeNow(session string) {
	site.t.Helper()
	site.stripe.mu.Lock()
	site.stripe.sessions[session].refunded = site.stripe.sessions[session].amount
	site.stripe.mu.Unlock()
	body := trialRefundEvent(site.t, "evt_refund_"+session, session)
	ts := strconv.FormatInt(site.s.Now(), 10)
	mac := hmac.New(sha256.New, []byte(site.webhook))
	mac.Write([]byte(ts + "." + body))
	request, _ := http.NewRequest(http.MethodPost, site.server.URL+"/account/?action=webhook&provider=stripe", strings.NewReader(body))
	request.Header.Set("Stripe-Signature", "t="+ts+",v1="+hex.EncodeToString(mac.Sum(nil)))
	response, err := site.server.Client().Do(request)
	if err != nil {
		site.t.Fatal(err)
	}
	raw, _ := io.ReadAll(response.Body)
	response.Body.Close()
	if response.StatusCode != 200 {
		site.t.Fatalf("the refund's webhook: %d %s", response.StatusCode, raw)
	}
}

// standsAfterRefund checks what every case of point 2 must show after the earlier payment went
// back while the later one stands: the licence goes on until end, nothing revoked, the later
// order's term, the price lock at the price the standing year cost, and the pages' words.
func (site *storeSite) standsAfterRefund(refunded, later Order, end, laterFrom int64, orderWords map[string]string) {
	t := site.t
	t.Helper()
	if revoked, _, _ := site.s.LicenceRevocation(site.licence.ID); revoked {
		t.Fatal("the licence was revoked although a later paid year stands")
	}
	var revocations int
	if err := site.s.DB().QueryRow("SELECT COUNT(*) FROM store_revocations").Scan(&revocations); err != nil || revocations != 0 {
		t.Fatalf("revocations: %d %v", revocations, err)
	}
	if got := site.expires(); got != end {
		t.Fatalf("the licence ends %s, want %s", moment(got), moment(end))
	}
	if got := must(site.s.GetOrder(refunded.ID)); got.State != OrderRefunded {
		t.Fatalf("the payment that went back: %s", got.State)
	}
	moved := must(site.s.GetOrder(later.ID))
	if moved.State != OrderPaid || moved.GrantedFrom != laterFrom || moved.GrantedTo != end || moved.GrantedTo-moved.GrantedFrom != later.GrantedTo-later.GrantedFrom {
		t.Fatalf("the later year's term: %s – %s (was %s – %s), want from %s", moment(moved.GrantedFrom), moment(moved.GrantedTo), moment(later.GrantedFrom), moment(later.GrantedTo), moment(laterFrom))
	}
	// The price lock offered afterwards: the price the standing year cost (99.00), not the list
	// price (129.00), the next year from the licence's end.
	q := must(site.s.QuoteFor(site.member, site.licence.ID))
	if q.Kind != KindRenewal || !q.Locked || q.AmountMinor != 9900 || q.From != end {
		t.Fatalf("the quote afterwards: %+v", q)
	}
	_, _, home := site.page(http.MethodGet, "lang=en", nil)
	if !strings.Contains(home, "payment reversed") || !strings.Contains(home, day(moved.GrantedFrom)+" – "+day(moved.GrantedTo)) ||
		!strings.Contains(home, "Renew for a year · 99.00 USD") || strings.Contains(home, "has ended") || strings.Contains(home, "Ended on") {
		t.Fatalf("the home page: %s", home)
	}
	for lang, words := range orderWords {
		_, _, page := site.page(http.MethodGet, "action=order&id="+refunded.ID+"&lang="+lang, nil)
		if !strings.Contains(page, words) || strings.Contains(page, "has ended") || strings.Contains(page, "sona erdi") {
			t.Fatalf("%s: the refunded order's page lacks %q: %s", lang, words, page)
		}
	}
}

// 2. A payment going back never ends time that another standing payment bought, and never takes
// back time already used. The first year was wholly used; it is refunded at the provider while
// the paid renewal runs: the licence stays, its end is unchanged, nothing is revoked, the
// renewal's term is unchanged. Before the fix the end went back a whole year into the past and
// the licence was revoked while the renewal's money stood.
func TestARefundOfAUsedYearLeavesTheRunningRenewal(t *testing.T) {
	site := newStoreSite(t, "test", "test")
	firstSession, first := site.paidThroughThePage()
	_, renewal := site.paidThroughThePage()
	if renewal.Kind != KindRenewal || renewal.GrantedFrom != first.GrantedTo {
		t.Fatalf("the renewal: %+v", renewal)
	}
	if err := site.s.SetPrice("operator:test", "a higher list price", "USD", 12900, site.s.Now()); err != nil {
		t.Fatal(err)
	}
	site.at(renewal.GrantedFrom + 10*86400) // the first year is over; the renewal runs
	site.refundedAtStripeNow(firstSession)
	site.standsAfterRefund(first, renewal, renewal.GrantedTo, renewal.GrantedFrom, map[string]string{
		"en": "The payment went back to you. The time it paid for had already been used, so nothing was taken back; your license runs until " + day(renewal.GrantedTo) + ".",
		"tr": "Ödeme size geri döndü. Ödediği süre zaten kullanılmıştı, bu yüzden hiçbir süre geri alınmadı; lisansınız " + day(renewal.GrantedTo) + " tarihine kadar geçerli.",
	})
}

// 2. The first year refunded half-way with a renewal bought: the half not used yet goes, the
// renewal follows from now and keeps its length. Before the fix the whole year went: the renewal
// was moved to start at the first year's start, half a year in the past.
func TestARefundHalfWayTakesOnlyTheUnusedHalf(t *testing.T) {
	site := newStoreSite(t, "test", "test")
	firstSession, first := site.paidThroughThePage()
	_, renewal := site.paidThroughThePage()
	if err := site.s.SetPrice("operator:test", "a higher list price", "USD", 12900, site.s.Now()); err != nil {
		t.Fatal(err)
	}
	now := first.GrantedFrom + (first.GrantedTo-first.GrantedFrom)/2
	site.at(now)
	site.refundedAtStripeNow(firstSession)
	end := now + (renewal.GrantedTo - renewal.GrantedFrom)
	site.standsAfterRefund(first, renewal, end, now, map[string]string{
		"en": "The payment went back to you and the part of its time not used yet was taken back; your license now runs until " + day(end) + ".",
		"tr": "Ödeme size geri döndü ve süresinin henüz kullanılmamış kısmı geri alındı; lisansınız artık " + day(end) + " tarihine kadar geçerli.",
	})
	var taken string
	if err := site.s.DB().QueryRow("SELECT after FROM store_audit WHERE action=? AND target=?", TimeTakenBack, first.ID).Scan(&taken); err != nil || taken != strconv.FormatInt(first.GrantedTo-now, 10) {
		t.Fatalf("what the refunded order took: %q %v", taken, err)
	}
}

// 2. A renewal bought after a lapse (a new purchase at the list price, from its payment), then the
// earlier, elapsed year refunded: nothing of it was left to take; the renewal and the end stay.
// Before the fix the end went back a whole year into the past and the licence was revoked.
func TestARefundOfAnElapsedYearBeforeALapseLeavesTheRenewal(t *testing.T) {
	site := newStoreSite(t, "test", "test")
	site.at(site.expires() + 86400) // the free year ended
	firstSession, first := site.paidThroughThePage()
	if first.Kind != KindFirstYear || first.GrantedFrom != site.s.Now() {
		t.Fatalf("the first year: %+v", first)
	}
	site.at(first.GrantedTo + 10*86400) // it ended; ten days without a licence
	_, renewal := site.paidThroughThePage()
	if renewal.Kind != KindRenewal || renewal.Locked || renewal.GrantedFrom != site.s.Now() {
		t.Fatalf("the renewal after the lapse: %+v", renewal)
	}
	if err := site.s.SetPrice("operator:test", "a higher list price", "USD", 12900, site.s.Now()); err != nil {
		t.Fatal(err)
	}
	site.at(renewal.GrantedFrom + 5*86400)
	site.refundedAtStripeNow(firstSession)
	site.standsAfterRefund(first, renewal, renewal.GrantedTo, renewal.GrantedFrom, map[string]string{
		"en": "nothing was taken back; your license runs until " + day(renewal.GrantedTo) + ".",
		"tr": "hiçbir süre geri alınmadı; lisansınız " + day(renewal.GrantedTo) + " tarihine kadar geçerli.",
	})
}

// 2. Every case in which no later paid year stands is what it was before this round (this test
// passes on the code before the fix and after it): the only year refunded while it runs (revoked,
// the end now), a year bought on a running free term refunded before it begins (back to the free
// term's end), the last year refunded (back to the earlier year's end), the same refund arriving
// twice (nothing more), a lost dispute (as a refund, marked as a lost dispute) and a partial refund
// (nothing changes; the operator sees it). The operator's refund ends in the same ApplyFact as the
// provider's (TestOperatorRefund).
func TestRefundsWithoutALaterYearAreUnchanged(t *testing.T) {
	refundOf := func(o Order, id string) payment.Fact {
		f := paid(o, id)
		f.Outcome, f.RefundedMinor = payment.OutcomeRefunded, o.AmountMinor
		return f
	}
	t.Run("the only year, while it runs", func(t *testing.T) {
		f := newStore(t)
		f.h.now = f.expires(f.licence.ID) + 86400
		o := must(f.s.CreateOrder(f.member, f.licence.ID, ChargingTest))
		o = must(f.s.ApplyFact(o.ID, "stripe", "provider:stripe", paid(o, "pi_1")))
		f.h.now += 100 * 86400
		must(f.s.ApplyFact(o.ID, "stripe", "provider:stripe", refundOf(o, "pi_1")))
		if revoked, why, _ := f.s.LicenceRevocation(f.licence.ID); !revoked || why != "refunded" || f.expires(f.licence.ID) != f.h.now {
			t.Fatalf("revoked %v (%s), expires %d, now %d", revoked, why, f.expires(f.licence.ID), f.h.now)
		}
		// Arriving twice: nothing more.
		var audit int
		f.s.DB().QueryRow("SELECT COUNT(*) FROM store_audit").Scan(&audit)
		f.h.now += 86400
		must(f.s.ApplyFact(o.ID, "stripe", "provider:stripe", refundOf(o, "pi_1")))
		var again int
		f.s.DB().QueryRow("SELECT COUNT(*) FROM store_audit").Scan(&again)
		if again != audit || f.expires(f.licence.ID) != f.h.now-86400 {
			t.Fatalf("the second arrival changed something: audit %d -> %d", audit, again)
		}
	})
	t.Run("bought on a running free term, before it begins", func(t *testing.T) {
		f := newStore(t)
		free := f.expires(f.licence.ID)
		o := must(f.s.CreateOrder(f.member, f.licence.ID, ChargingTest))
		o = must(f.s.ApplyFact(o.ID, "stripe", "provider:stripe", paid(o, "pi_1")))
		f.h.now += 86400
		must(f.s.ApplyFact(o.ID, "stripe", "provider:stripe", refundOf(o, "pi_1")))
		if revoked, _, _ := f.s.LicenceRevocation(f.licence.ID); revoked || f.expires(f.licence.ID) != free {
			t.Fatalf("revoked %v, expires %d, want %d", revoked, f.expires(f.licence.ID), free)
		}
	})
	t.Run("the last year, while an earlier one runs", func(t *testing.T) {
		f := newStore(t)
		f.h.now = f.expires(f.licence.ID) + 86400
		first := must(f.s.CreateOrder(f.member, f.licence.ID, ChargingTest))
		first = must(f.s.ApplyFact(first.ID, "stripe", "provider:stripe", paid(first, "pi_1")))
		last := must(f.s.CreateOrder(f.member, f.licence.ID, ChargingTest))
		last = must(f.s.ApplyFact(last.ID, "stripe", "provider:stripe", paid(last, "pi_2")))
		f.h.now += 30 * 86400
		must(f.s.ApplyFact(last.ID, "stripe", "provider:stripe", refundOf(last, "pi_2")))
		if revoked, _, _ := f.s.LicenceRevocation(f.licence.ID); revoked || f.expires(f.licence.ID) != first.GrantedTo {
			t.Fatalf("revoked %v, expires %d, want %d", revoked, f.expires(f.licence.ID), first.GrantedTo)
		}
		if got := must(f.s.GetOrder(first.ID)); got.GrantedFrom != first.GrantedFrom || got.GrantedTo != first.GrantedTo {
			t.Fatalf("the earlier year moved: %+v", got)
		}
	})
	t.Run("a lost dispute of the only year", func(t *testing.T) {
		f := newStore(t)
		f.h.now = f.expires(f.licence.ID) + 86400
		o := must(f.s.CreateOrder(f.member, f.licence.ID, ChargingTest))
		o = must(f.s.ApplyFact(o.ID, "stripe", "provider:stripe", paid(o, "pi_1")))
		f.h.now += 10 * 86400
		lost := paid(o, "pi_1")
		lost.Outcome, lost.Disputed, lost.DisputeStatus = payment.OutcomeReversed, true, "lost"
		must(f.s.ApplyFact(o.ID, "stripe", "provider:stripe", lost))
		if revoked, why, _ := f.s.LicenceRevocation(f.licence.ID); !revoked || why != "dispute_lost" || f.expires(f.licence.ID) != f.h.now {
			t.Fatalf("revoked %v (%s), expires %d", revoked, why, f.expires(f.licence.ID))
		}
	})
	t.Run("a partial refund", func(t *testing.T) {
		f := newStore(t)
		f.h.now = f.expires(f.licence.ID) + 86400
		o := must(f.s.CreateOrder(f.member, f.licence.ID, ChargingTest))
		o = must(f.s.ApplyFact(o.ID, "stripe", "provider:stripe", paid(o, "pi_1")))
		end := f.expires(f.licence.ID)
		part := paid(o, "pi_1")
		part.Outcome, part.RefundedMinor = payment.OutcomePartlyRefunded, 1000
		if got := must(f.s.ApplyFact(o.ID, "stripe", "provider:stripe", part)); got.State != OrderPaid || f.expires(f.licence.ID) != end {
			t.Fatalf("a partial refund changed the licence: %s, expires %d want %d", got.State, f.expires(f.licence.ID), end)
		}
	})
}

// 3. Moving another order's term leaves its own trace: one audit row per moved order (which order,
// its old and new term, because of which order), and the moved order's page shows its term as it
// now is with one plain sentence that it moved because an earlier payment was reversed. Two
// renewals stand after the first year, which is refunded half-way. Before the fix the moved
// orders' terms changed with no row in the log and their pages said nothing.
func TestAMovedTermLeavesItsOwnTrace(t *testing.T) {
	site := newStoreSite(t, "test", "test")
	firstSession, first := site.paidThroughThePage()
	_, second := site.paidThroughThePage()
	_, third := site.paidThroughThePage()
	now := first.GrantedFrom + (first.GrantedTo-first.GrantedFrom)/2
	site.at(now)
	site.refundedAtStripeNow(firstSession)
	taken := first.GrantedTo - now
	lines := must(site.s.Audit(""))
	moved := map[string]AuditLine{}
	for _, l := range lines {
		if l.Action == TermMoved {
			if _, twice := moved[l.Target]; twice {
				t.Fatalf("two rows for %s", l.Target)
			}
			moved[l.Target] = l
		}
	}
	if len(moved) != 2 {
		t.Fatalf("moved orders in the log: %+v", moved)
	}
	for _, o := range []Order{second, third} {
		l, ok := moved[o.ID]
		term := func(from, to int64) string { return strconv.FormatInt(from, 10) + "-" + strconv.FormatInt(to, 10) }
		if !ok || l.Before != term(o.GrantedFrom, o.GrantedTo) || l.After != term(o.GrantedFrom-taken, o.GrantedTo-taken) ||
			!strings.Contains(l.Why, "order "+first.ID+" went back") || l.Actor != "provider:stripe" {
			t.Fatalf("the row of %s: %+v", o.ID, l)
		}
		now := must(site.s.GetOrder(o.ID))
		for lang, words := range map[string][]string{
			"en": {"<dt>Term (UTC)</dt><dd>" + day(now.GrantedFrom) + " – " + day(now.GrantedTo) + "</dd>", "This payment&#039;s term was moved earlier because an earlier payment on this license was reversed."},
			"tr": {"<dt>Süre (UTC)</dt><dd>" + day(now.GrantedFrom) + " – " + day(now.GrantedTo) + "</dd>", "Bu lisanstaki önceki bir ödeme geri alındığı için bu ödemenin süresi öne çekildi."},
		} {
			_, _, page := site.page(http.MethodGet, "action=order&id="+o.ID+"&lang="+lang, nil)
			for _, w := range words {
				if !strings.Contains(page, w) {
					t.Fatalf("%s: the moved order's page lacks %q: %s", lang, w, page)
				}
			}
		}
	}
	// An order whose term did not move says nothing of it.
	site.at(now)
	other := must(site.s.Issue(site.member))
	site.licence = other
	_, untouched := site.paidThroughThePage()
	if _, _, page := site.page(http.MethodGet, "action=order&id="+untouched.ID+"&lang=en", nil); strings.Contains(page, "was moved earlier") {
		t.Fatalf("an order that did not move: %s", page)
	}
}

// 4. A dispute the provider really tells us about is never dropped as if it were a forgery. (a)
// A dispute whose id is dp_ (long-standing accounts) is read like a du_ one, through the webhook
// route too. (b) A VERIFIED event whose object has a shape the adapter does not read is not "a
// notification that does not verify": it gets its own log line (no ids, no body), its order goes
// to the operator, and the route answers 200 without recording the event, so the provider stops
// re-sending a body that cannot read any better and a later "Resend" is still processed. Before
// the fix both were answered 400 with the forgery's log line, and nothing reached the operator.
func TestAVerifiedDisputeIsNeverDroppedAsAForgery(t *testing.T) {
	site := newStoreSite(t, "test", "test")
	_, _ = site.paidThroughThePage()
	session := "cs_test_1"
	order := must(site.s.OrderByProviderRef("stripe", session))
	shaped := func(prefix string) string {
		return strings.Replace(trialAnswer(t, "dispute-list-open.json", session), `"id": "du_`, `"id": "`+prefix, 1)
	}
	site.stripe.mu.Lock()
	site.stripe.sessions[session].disputed = true
	site.stripe.sessions[session].disputeList = shaped("dp_")
	site.stripe.mu.Unlock()
	// (a) dp_: accepted, recorded, the operator sees the open dispute.
	if status, body := site.event(trialDisputeEvent(t, "evt_review2_dp", "charge.dispute.created", shaped("dp_")), site.webhook); status != 200 {
		t.Fatalf("a dp_ dispute's event: %d %s", status, body)
	}
	if seen, _ := site.s.EventSeen("stripe", "evt_review2_dp"); !seen {
		t.Fatal("the dp_ dispute's event was not recorded")
	}
	attention := withoutFreezeMatters(must(site.s.AttentionOrders()))
	if len(attention) != 1 || attention[0].Order.ID != order.ID || attention[0].Kind != AttentionDispute {
		t.Fatalf("the operator is not shown the dp_ dispute: %+v", attention)
	}
	// (b) a verified event of another shape.
	site.mu.Lock()
	logged := len(site.logged)
	site.mu.Unlock()
	if status, body := site.event(trialDisputeEvent(t, "evt_review2_dq", "charge.dispute.updated", shaped("dq_")), site.webhook); status != 200 || body != `{"received":true}` {
		t.Fatalf("a verified event of another shape: %d %s", status, body)
	}
	if seen, _ := site.s.EventSeen("stripe", "evt_review2_dq"); seen {
		t.Fatal("an event we could not read was recorded as handled")
	}
	found := false
	for _, a := range must(site.s.AttentionOrders()) {
		found = found || (a.Order.ID == order.ID && a.Kind == AttentionUnconfirmed && a.Detail == "a verified notification in a shape we do not read")
	}
	if !found {
		t.Fatalf("not listed for the operator: %+v", must(site.s.AttentionOrders()))
	}
	site.mu.Lock()
	lines := append([]string(nil), site.logged[logged:]...)
	site.mu.Unlock()
	if len(lines) != 1 || !strings.Contains(lines[0], "webhook: a verified notification in a shape we do not read") ||
		strings.Contains(lines[0], order.ID) || strings.Contains(lines[0], "dq_") || strings.Contains(lines[0], "pi_") || strings.Contains(lines[0], "evt_") {
		t.Fatalf("the log: %q", lines)
	}
	// A forgery is still what it was: 400 and its own line.
	if status, _ := site.event(trialDisputeEvent(t, "evt_review2_forged", "charge.dispute.updated", shaped("dq_")), "whsec_"+strings.Repeat("0", 32)); status != 400 {
		t.Fatalf("a forged event: %d", status)
	}
	site.mu.Lock()
	last := site.logged[len(site.logged)-1]
	site.mu.Unlock()
	if !strings.Contains(last, "webhook: a notification that does not verify") {
		t.Fatalf("the forgery's line: %q", last)
	}
}

// 6. Words that are true in every state. (a) An order that closed unpaid without ever having a
// payment page is not told "Its payment page has closed"; one that had a page still is. (b) "We
// could not check this payment just now ... Reload this page in a few minutes" is for a provider
// that could not be asked; once the operator has the matter (an open "unconfirmed" entry) the page
// says we are looking at it and that the member has nothing to do -- reloading would not change it.
func TestOrderPageWordsAreTrueInEveryState(t *testing.T) {
	site := newStoreSite(t, "test", "test")
	config := must(LoadConfig(site.dir))
	// (a) An order made, never sent to a payment page, closed after its time by reconciliation.
	o := must(site.s.CreateOrder(site.member, site.licence.ID, ChargingTest))
	site.at(o.Expires + 1)
	must(site.s.Reconcile(t.Context(), site.handler.Payments, config, "reconcile:test"))
	if got := must(site.s.GetOrder(o.ID)); got.State != OrderExpired || got.ProviderRef != "" {
		t.Fatalf("the order without a page: %+v", got)
	}
	for lang, words := range map[string][3]string{
		"en": {"<strong>This purchase was not paid.</strong> Nothing was charged. You can start again.", ">Start again</a>", "payment page"},
		"tr": {"<strong>Bu satın alma ödenmedi.</strong> Hiçbir ücret alınmadı. Yeniden başlayabilirsiniz.", ">Yeniden başla</a>", "Ödeme sayfası"},
	} {
		_, _, page := site.page(http.MethodGet, "action=order&id="+o.ID+"&lang="+lang, nil)
		if !strings.Contains(page, words[0]) || !strings.Contains(page, words[1]) || strings.Contains(page, words[2]) {
			t.Fatalf("%s: an order that never had a payment page: %s", lang, page)
		}
	}
	// (b) A paid checkout the provider cannot be asked about: the stored state, "reload".
	session := site.buy()
	order := must(site.s.OrderByProviderRef("stripe", session))
	site.stripe.pay(session)
	site.stripe.mu.Lock()
	site.stripe.down = true
	site.stripe.mu.Unlock()
	_, _, page := site.page(http.MethodGet, "action=order&id="+order.ID+"&lang=en", nil)
	if !strings.Contains(page, "We could not check this payment just now.") || !strings.Contains(page, "Reload this page in a few minutes.") {
		t.Fatalf("the provider could not be asked: %s", page)
	}
	// The operator has it (reconciliation listed it): we are looking at it; nothing to do.
	if err := site.s.atomic(func(tx *sql.Tx) error {
		return site.s.openAttention(context.Background(), tx, order.ID, "reconcile:test", AttentionUnconfirmed, "could not be settled by reconciliation")
	}); err != nil {
		t.Fatal(err)
	}
	for lang, words := range map[string][]string{
		"en": {"<strong>We are looking into this payment.</strong> We could not confirm it with the payment provider and are looking into it; you do not need to do anything. If you paid, do not pay again: your license is extended once it is confirmed. If you did not pay, nothing has been charged."},
		"tr": {"<strong>Bu ödemeyi inceliyoruz.</strong> Ödemeyi ödeme sağlayıcısıyla doğrulayamadık ve inceliyoruz; sizin bir şey yapmanız gerekmiyor. Ödeme yaptıysanız yeniden ödemeyin: doğrulandığında lisansınız uzar. Ödeme yapmadıysanız hiçbir ücret alınmadı."},
	} {
		_, _, page := site.page(http.MethodGet, "action=order&id="+order.ID+"&lang="+lang, nil)
		if !strings.Contains(page, words[0]) || strings.Contains(page, "Reload this page") || strings.Contains(page, "yenileyin") {
			t.Fatalf("%s: the operator has the matter: %s", lang, page)
		}
	}
}
