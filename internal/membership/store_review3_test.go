package membership

// The third fix round, after the second independent review (29 November 2026): each test fails
// without its fix.

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/payment"
)

// usedTimeMatters lists the open "used time went back" matters by order.
func usedTimeMatters(t *testing.T, s *Service) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, a := range must(s.AttentionOrders()) {
		if a.Kind == AttentionUsedReversed {
			out[a.Order.ID] = a.Detail
		}
	}
	return out
}

// 1. The review's serial sequence: pay year A and renewal B, use A, lose a dispute on A; buy C,
// use B, lose a dispute on B; ... five payments, four reversed, about four years used and never
// taken back. Each reversal leaves one open matter for the operator, saying which cause, how many
// days had been used and how many payments of this licence went back so far; the dispute's own
// matter closes with what was really taken ("nothing was taken back"); check-db counts them.
// Before the fix nothing was open and each dispute closed with "the time this payment gave was
// taken back".
func TestUsedTimeWhosePaymentWentBackStaysBeforeTheOperator(t *testing.T) {
	f := newStore(t)
	f.h.now = f.expires(f.licence.ID) + 86400 // the free year has ended
	buy := func(id string) Order {
		t.Helper()
		o := must(f.s.CreateOrder(f.member, f.licence.ID, ChargingTest))
		return must(f.s.ApplyFact(o.ID, "stripe", "provider:stripe", paid(o, id)))
	}
	lose := func(o Order, id string) {
		t.Helper()
		open := paid(o, id)
		open.Disputed, open.DisputeStatus = true, "needs_response"
		must(f.s.ApplyFact(o.ID, "stripe", "provider:stripe", open))
		lost := paid(o, id)
		lost.Outcome, lost.Disputed, lost.DisputeStatus = payment.OutcomeReversed, true, "lost"
		must(f.s.ApplyFact(o.ID, "stripe", "provider:stripe", lost))
	}
	orders := []Order{buy("pi_1"), buy("pi_2")}
	var usedInAll int64
	for i := 0; i < 4; i++ {
		f.h.now = orders[i].GrantedTo + 10*86400 // its year is over; the next one runs
		lose(orders[i], "pi_"+strconv.Itoa(i+1))
		if i < 3 {
			orders = append(orders, buy("pi_"+strconv.Itoa(i+3)))
		}
		whole := orders[i].GrantedTo - orders[i].GrantedFrom
		usedInAll += whole
		matters := usedTimeMatters(t, f.s)
		want := "its payment went back (dispute lost) after " + daysOf(whole) + " of its term of " + daysOf(whole) +
			" had been used; that used time was not taken back and the licence runs on; payments of this licence gone back so far: " + strconv.Itoa(i+1)
		if len(matters) != i+1 || matters[orders[i].ID] != want {
			t.Fatalf("after reversal %d the operator's matters: %q\nwant for %s: %q", i+1, matters, orders[i].ID, want)
		}
		var reason string
		if err := f.s.DB().QueryRow("SELECT close_reason FROM store_attention WHERE order_id=? AND kind=?", orders[i].ID, AttentionDispute).Scan(&reason); err != nil ||
			reason != "dispute lost: nothing was taken back: its term of "+daysOf(whole)+" had already been used" {
			t.Fatalf("the dispute's matter closed with %q (%v)", reason, err)
		}
	}
	if len(orders) != 5 || usedInAll < 1460*86400 {
		t.Fatalf("the sequence: %d payments, %d days used", len(orders), usedInAll/86400)
	}
	if revoked, _, _ := f.s.LicenceRevocation(f.licence.ID); revoked || f.expires(f.licence.ID) != orders[4].GrantedTo {
		t.Fatalf("the licence: revoked %v, ends %s, want %s", revoked, moment(f.expires(f.licence.ID)), moment(orders[4].GrantedTo))
	}
	// No audit reason says that time was taken back when none was.
	for _, l := range must(f.s.Audit("")) {
		if strings.Contains(l.Why, "the time this payment gave was taken back") {
			t.Fatalf("an untrue reason: %+v", l)
		}
	}
	report, err := CheckDB(filepath.Join(f.h.dir, "db.sqlite"), f.h.secret, f.h.now)
	if err != nil || report.UsedTimeReversed != 4 || report.ForOperator != 4 {
		t.Fatalf("check-db: %d used-time matters, %d for the operator (%v)", report.UsedTimeReversed, report.ForOperator, err)
	}
	var out strings.Builder
	report.Print(&out)
	if !strings.Contains(out.String(), "of those matters, payments that went back after their time had been used (that time was not taken back; the licences run on): 4\n") {
		t.Fatalf("check-db's words:\n%s", out.String())
	}
	// Only the operator closes it.
	if n, err := f.s.Attend("operator:test", orders[0].ID, AttentionUsedReversed, "looked at it"); err != nil || n != 1 {
		t.Fatalf("attend: %d %v", n, err)
	}
	if matters := usedTimeMatters(t, f.s); len(matters) != 3 {
		t.Fatalf("after attend: %q", matters)
	}
}

// 1. The operator's own refund of a half-used year while the renewal stands: the unused half
// goes, and the used half stays before the operator (cause "refunded"); the refund's own
// "settle everything" step does not close it.
func TestTheOperatorsRefundOfAHalfUsedYearIsListed(t *testing.T) {
	site := newStoreSite(t, "test", "test")
	_, first := site.paidThroughThePage()
	_, _ = site.paidThroughThePage()
	now := first.GrantedFrom + (first.GrantedTo-first.GrantedFrom)/2
	site.at(now)
	config := must(LoadConfig(site.dir))
	if _, o, err := site.s.OperatorRefund(t.Context(), site.handler.Payments, config, "operator:test", first.ID, "an exceptional refund"); err != nil || o.State != OrderRefunded {
		t.Fatalf("the operator's refund: %s %v", o.State, err)
	}
	used := now - first.GrantedFrom
	whole := first.GrantedTo - first.GrantedFrom
	want := "its payment went back (refunded) after " + daysOf(used) + " of its term of " + daysOf(whole) +
		" had been used; that used time was not taken back and the licence runs on; payments of this licence gone back so far: 1"
	if matters := usedTimeMatters(t, site.s); len(matters) != 1 || matters[first.ID] != want {
		t.Fatalf("the operator's matters: %q\nwant %q", matters, want)
	}
	var reason string
	if err := site.s.DB().QueryRow("SELECT reason FROM store_audit WHERE action=? AND target=?", TimeTakenBack, first.ID).Scan(&reason); err != nil ||
		reason != WhyRefunded+": "+daysOf(first.GrantedTo-now)+" not used yet of its term of "+daysOf(whole)+" were taken back; "+daysOf(used)+" already used were not" {
		t.Fatalf("the order's log says %q (%v)", reason, err)
	}
}

// 1. Without a later paid year nothing changes and no such matter opens: the whole remaining term
// goes, or the licence ends.
func TestNoUsedTimeMatterWithoutALaterYear(t *testing.T) {
	refundOf := func(o Order, id string) payment.Fact {
		f := paid(o, id)
		f.Outcome, f.RefundedMinor = payment.OutcomeRefunded, o.AmountMinor
		return f
	}
	f := newStore(t)
	f.h.now = f.expires(f.licence.ID) + 86400
	o := must(f.s.CreateOrder(f.member, f.licence.ID, ChargingTest))
	o = must(f.s.ApplyFact(o.ID, "stripe", "provider:stripe", paid(o, "pi_1")))
	f.h.now += 100 * 86400 // used for 100 days, the only year
	must(f.s.ApplyFact(o.ID, "stripe", "provider:stripe", refundOf(o, "pi_1")))
	if revoked, _, _ := f.s.LicenceRevocation(f.licence.ID); !revoked {
		t.Fatal("the only year refunded while it runs: not revoked")
	}
	if matters := usedTimeMatters(t, f.s); len(matters) != 0 {
		t.Fatalf("a matter without a later year: %q", matters)
	}
	g := newStore(t)
	g.h.now = g.expires(g.licence.ID) + 86400
	first := must(g.s.CreateOrder(g.member, g.licence.ID, ChargingTest))
	first = must(g.s.ApplyFact(first.ID, "stripe", "provider:stripe", paid(first, "pi_1")))
	last := must(g.s.CreateOrder(g.member, g.licence.ID, ChargingTest))
	last = must(g.s.ApplyFact(last.ID, "stripe", "provider:stripe", paid(last, "pi_2")))
	g.h.now += 30 * 86400
	must(g.s.ApplyFact(last.ID, "stripe", "provider:stripe", refundOf(last, "pi_2")))
	if g.expires(g.licence.ID) != first.GrantedTo || len(usedTimeMatters(t, g.s)) != 0 {
		t.Fatalf("the last year refunded: ends %s, matters %q", moment(g.expires(g.licence.ID)), usedTimeMatters(t, g.s))
	}
}

// renderOrder renders the order page's part of the store for one order, as the handler does.
func renderOrder(lang string, now int64, o Order, licence License, store storePage) string {
	store.order = &o
	if store.revoked == nil {
		store.revoked = map[string]bool{}
	}
	p := &page{lang: lang, now: now, licenses: []License{licence}, store: &store}
	var b strings.Builder
	p.orderPage(&b)
	return b.String()
}

// 2. A refunded order's page says what happened to ITS time first, then the licence's state as it
// is now: taken nothing / part / all, with the licence running, lapsed or revoked (by a later
// payment going back). Before the fix the revoked case was tested first, so an order whose going
// back took nothing read "the time it bought was taken back; the license has ended", and a lapsed
// licence read "your license runs until" a past date.
func TestARefundedOrdersPageSaysWhatHappenedToItsTime(t *testing.T) {
	const licenceID = "0123456789abcdef0123456789abcdef"
	const now = int64(1900000000)
	o := Order{ID: "CPC" + licenceID + "abcdefabcdef", LicenseID: licenceID, State: OrderRefunded, AmountMinor: 9900, Currency: "USD",
		GrantedFrom: now - 400*86400, GrantedTo: now - 35*86400, Created: now - 400*86400}
	whole := o.GrantedTo - o.GrantedFrom
	running, lapsed := now+200*86400, now-5*86400
	taken := map[string]storePage{
		"nothing": {takenBack: 0, takenKnown: true},
		"part":    {takenBack: whole / 2, takenKnown: true},
		"whole":   {takenBack: whole, takenKnown: true},
		"unknown": {}, // no later year stood (every order before that rule)
	}
	words := map[string][2]string{
		"nothing": {"The payment went back to you. The time it paid for had already been used, so nothing was taken back", "Ödeme size geri döndü. Ödediği süre zaten kullanılmıştı, bu yüzden hiçbir süre geri alınmadı"},
		"part":    {"The payment went back to you and the part of its time not used yet was taken back", "Ödeme size geri döndü ve süresinin henüz kullanılmamış kısmı geri alındı"},
		"whole":   {"The payment went back to you and the time it bought was taken back", "Ödeme size geri döndü ve aldığı süre geri alındı"},
		"unknown": {"The payment went back to you and the time it bought was taken back", "Ödeme size geri döndü ve aldığı süre geri alındı"},
	}
	for kind, store := range taken {
		for state, c := range map[string]struct {
			end     int64
			revoked bool
			en, tr  string
		}{
			"running": {running, false, "your license now runs until " + day(running) + ".", "lisansınız artık " + day(running) + " tarihine kadar geçerli."},
			"lapsed":  {lapsed, false, "your license ended on " + day(lapsed) + ".", "lisansınız " + day(lapsed) + " tarihinde sona erdi."},
			"revoked": {now, true, "the license has ended.", "lisans sona erdi."},
		} {
			if kind == "nothing" && state == "running" {
				c.en, c.tr = "your license runs until "+day(running)+".", "lisansınız "+day(running)+" tarihine kadar geçerli."
			}
			store := store
			store.revoked = map[string]bool{licenceID: c.revoked}
			licence := License{ID: licenceID}
			licence.Expires.Valid, licence.Expires.Int64 = true, c.end
			for lang, want := range map[string]string{"en": words[kind][0] + "; " + c.en, "tr": words[kind][1] + "; " + c.tr} {
				got := renderOrder(lang, now, o, licence, store)
				if !strings.Contains(got, htmlEscape(want)) {
					t.Errorf("taken %s, licence %s, %s:\n got %s\nwant %s", kind, state, lang, got, want)
				}
				if kind == "nothing" && strings.Contains(got, "time it bought was taken back") {
					t.Errorf("taken nothing, licence %s: %s", state, got)
				}
				if state != "running" && (strings.Contains(got, "runs until") || strings.Contains(got, "kadar geçerli")) {
					t.Errorf("taken %s, licence %s: a past end named as running: %s", kind, state, got)
				}
			}
		}
	}
}

// 3. A paid order's page does not call its own end the licence's end: the sentence under "Paid."
// is the licence's real state. The first year with a renewal standing names the renewal's end; a
// gift after the order names the gift's end; a lapsed licence says it ended (and no "new date"
// for the server); a licence revoked by another payment going back, with this order still paid,
// says it has ended. Before the fix each said "Your license now runs until <this order's end>.
// Your server receives the new date at its next license check."
func TestAPaidOrdersPageSaysTheLicencesRealState(t *testing.T) {
	pageOf := func(site *storeSite, o Order, lang string) string {
		t.Helper()
		_, _, page := site.page(http.MethodGet, "action=order&id="+o.ID+"&lang="+lang, nil)
		return page
	}
	expect := func(page string, want []string, not []string) {
		t.Helper()
		for _, w := range want {
			if !strings.Contains(page, w) {
				t.Fatalf("lacks %q: %s", w, page)
			}
		}
		for _, w := range not {
			if strings.Contains(page, w) {
				t.Fatalf("says %q: %s", w, page)
			}
		}
	}
	// The first year with a renewal standing.
	site := newStoreSite(t, "test", "test")
	_, first := site.paidThroughThePage()
	_, renewal := site.paidThroughThePage()
	expect(pageOf(site, first, "en"), []string{"<dt>Term (UTC)</dt><dd>" + day(first.GrantedFrom) + " – " + day(first.GrantedTo) + "</dd>",
		"Paid.</strong> Your license runs until " + day(renewal.GrantedTo) + ". Your server receives the new date at its next license check."},
		[]string{"runs until " + day(first.GrantedTo)})
	expect(pageOf(site, first, "tr"), []string{"Ödendi.</strong> Lisansınız " + day(renewal.GrantedTo) + " tarihine kadar geçerli. Sunucunuz yeni tarihi bir sonraki lisans kontrolünde alır."}, nil)
	// A gift after the order.
	if err := site.s.ExtendByHand("operator:test", "a gift", site.licence.ID, 10); err != nil {
		t.Fatal(err)
	}
	expect(pageOf(site, renewal, "en"), []string{"Your license runs until " + day(renewal.GrantedTo+10*86400) + "."}, []string{"runs until " + day(renewal.GrantedTo) + "."})
	// The licence lapsed.
	site.at(renewal.GrantedTo + 20*86400)
	ended := renewal.GrantedTo + 10*86400
	expect(pageOf(site, renewal, "en"), []string{"Paid.</strong> Your license ended on " + day(ended) + ". The panel on that server stays closed until you buy a new year; the server and its sites, mail and DNS keep running."},
		[]string{"runs until", "receives the new date"})
	expect(pageOf(site, renewal, "tr"), []string{"Lisansınız " + day(ended) + " tarihinde sona erdi. O sunucudaki panel, yeni bir yıl alana kadar kapalı kalır; sunucu, siteler, e-posta ve DNS çalışmaya devam eder."},
		[]string{"kadar geçerli", "yeni tarihi"})
	// Revoked while this order stays paid: two paid years, both over, the earlier one refunded --
	// nothing bought remains after now, so the licence is ended; the later order is still paid.
	other := newStoreSite(t, "test", "test")
	a, _ := other.paidThroughThePage()
	_, b := other.paidThroughThePage()
	other.at(b.GrantedTo + 86400)
	other.refundedAtStripeNow(a)
	if revoked, _, _ := other.s.LicenceRevocation(other.licence.ID); !revoked || must(other.s.GetOrder(b.ID)).State != OrderPaid {
		t.Fatalf("the set-up: revoked %v, the later order %s", revoked, must(other.s.GetOrder(b.ID)).State)
	}
	// (Fourth fix round, 3b: the licence card's own sentence for a revoked licence.)
	expect(pageOf(other, b, "en"), []string{"Paid.</strong> " + htmlEscape("This license's payment was reversed; the license has ended.")}, []string{"runs until", "receives the new date"})
	expect(pageOf(other, b, "tr"), []string{"Ödendi.</strong> Bu lisansın ödemesi geri alındı; lisans sona erdi."}, []string{"kadar geçerli", "yeni tarihi"})
}

// 4. A verified notification the adapter does not read is never only a log line. (a) Each one
// leaves a durable, counted trace for the operator (how many, when the last came, its type when
// it is one we know; no id, no body text) also when no order is found, and does not make the
// event count as handled: a resend after a fix is processed. (c) The log line says what is true
// in each case. Before the fix one with no order was a log line only, and nothing was counted.
func TestAVerifiedNotificationWeCannotReadIsCounted(t *testing.T) {
	site := newStoreSite(t, "test", "test")
	_, order := site.paidThroughThePage()
	session := order.ProviderRef
	shaped := func(of, prefix string) string {
		return strings.Replace(trialAnswer(t, "dispute-list-open.json", of), `"id": "du_`, `"id": "`+prefix, 1)
	}
	logged := func() []string {
		site.mu.Lock()
		defer site.mu.Unlock()
		return append([]string(nil), site.logged...)
	}
	before := len(logged())
	// No order of ours: counted for the operator, nothing else to show.
	if status, body := site.event(trialDisputeEvent(t, "evt_review3_none", "charge.dispute.created", shaped("cs_test_99", "dq_")), site.webhook); status != 200 || body != `{"received":true}` {
		t.Fatalf("no order: %d %s", status, body)
	}
	// Its order found: counted and listed.
	if status, _ := site.event(trialDisputeEvent(t, "evt_review3_found", "charge.dispute.updated", shaped(session, "dq_")), site.webhook); status != 200 {
		t.Fatalf("its order found: %d", status)
	}
	lines := logged()[before:]
	if len(lines) != 2 || !strings.HasSuffix(lines[0], ": webhook: a verified notification in a shape we do not read, for no order we can identify; it is counted for the operator") ||
		!strings.HasSuffix(lines[1], ": webhook: a verified notification in a shape we do not read; the operator is shown its order") {
		t.Fatalf("the log: %q", lines)
	}
	for _, id := range []string{"evt_review3_none", "evt_review3_found"} {
		if seen, _ := site.s.EventSeen("stripe", id); seen {
			t.Fatalf("%s was recorded as handled", id)
		}
	}
	unread := must(site.s.UnreadNotifications())
	if unread.Count != 2 || unread.LastType != "charge.dispute.updated" || site.s.Now()-unread.Last > 60 {
		t.Fatalf("counted: %+v", unread)
	}
	for _, l := range must(site.s.Audit("provider:stripe")) {
		for _, secret := range []string{"evt_", "dq_", "pi_", "ch_", order.ID} {
			if strings.Contains(l.Before+l.After+l.Why+l.Target, secret) {
				t.Fatalf("an id in the trace: %+v", l)
			}
		}
	}
	config := must(LoadConfig(site.dir))
	report := must(CheckDB(filepath.Join(site.dir, "members.sqlite"), config.SigningKey, site.s.Now()))
	var out strings.Builder
	report.Print(&out)
	want := "for the operator: 2 verified notifications from the payment provider could not be read (the last at " + time.Unix(unread.Last, 0).UTC().Format("2006-01-02 15:04 UTC") +
		", charge.dispute.updated); those whose order could be identified are listed with it; none was recorded as handled, so the provider's resend is processed once the cause is fixed (Stripe: Dashboard up to 15 days, CLI up to 30 days after the event)\n"
	if report.Unread.Count != 2 || !strings.Contains(out.String(), want) {
		t.Fatalf("check-db:\n%s", out.String())
	}
	if unread.Line() != strings.TrimSuffix(strings.TrimPrefix(want, "for the operator: "), "\n") {
		t.Fatalf("orders -attention's line: %q", unread.Line())
	}
	// A resend after the fix (the same event, now readable) is processed.
	site.stripe.mu.Lock()
	site.stripe.sessions[session].disputed, site.stripe.sessions[session].dispute = true, "needs_response"
	site.stripe.mu.Unlock()
	if status, _ := site.event(trialDisputeEvent(t, "evt_review3_found", "charge.dispute.updated", shaped(session, "du_")), site.webhook); status != 200 {
		t.Fatalf("the resend: %d", status)
	}
	if seen, _ := site.s.EventSeen("stripe", "evt_review3_found"); !seen || !must(site.s.AttentionOpen(order.ID, AttentionDispute)) {
		t.Fatal("the resend after the fix was not processed")
	}
}

// 4b. An order the operator was told about (an open "unconfirmed" matter) is asked about once a
// day whatever its age, until the matter closes. Before the fix a paid order older than the
// recheck window was never asked again, so the provider was not asked about the order the operator
// was told about.
func TestAnUnconfirmedOrderIsAskedAboutWhateverItsAge(t *testing.T) {
	site := newStoreSite(t, "test", "test")
	_, order := site.paidThroughThePage()
	shaped := strings.Replace(trialAnswer(t, "dispute-list-open.json", order.ProviderRef), `"id": "du_`, `"id": "dq_`, 1)
	if status, _ := site.event(trialDisputeEvent(t, "evt_review3_old", "charge.dispute.created", shaped), site.webhook); status != 200 {
		t.Fatal("the unreadable event")
	}
	if !must(site.s.AttentionOpen(order.ID, AttentionUnconfirmed)) {
		t.Fatal("not listed")
	}
	due := func() bool {
		t.Helper()
		for _, o := range must(site.s.dueOrders()) {
			if o.ID == order.ID {
				return true
			}
		}
		return false
	}
	site.at(site.s.Now() + RecheckWindow + 2*86400) // far older than the recheck window
	if !due() {
		t.Fatal("an order with an open unconfirmed matter, older than the recheck window, is not asked about")
	}
	report := must(site.s.Reconcile(t.Context(), site.handler.Payments, must(LoadConfig(site.dir)), "reconcile:test"))
	if report.Confirmed != 1 || must(site.s.AttentionOpen(order.ID, AttentionUnconfirmed)) {
		t.Fatalf("reconciliation: %+v", report)
	}
	site.at(site.s.Now() + 2*86400)
	if due() {
		t.Fatal("still asked about after its matter closed")
	}
}

// 5. A thin event through the webhook route (shape from Stripe's documentation, not from the
// trial): answered 200, not recorded as handled, counted for the operator with its type. Before
// the fix it was answered as ignored and recorded, so a refund sent that way was dropped for good.
func TestAThinEventIsCountedNotHandled(t *testing.T) {
	site := newStoreSite(t, "test", "test")
	_, order := site.paidThroughThePage()
	body := `{"id":"evt_test_65UIRNU7G1XbhCfOim416TgmEI4ASQ3jHxXt8RFwXoeVwO","object":"v2.core.event","type":"v1.charge.refunded","livemode":false,` +
		`"created":"2026-11-29T13:00:28.435Z","context":null,"reason":null,"related_object":{"id":"ch_` + order.ProviderRef + `","type":"charge","url":"/v1/charges/ch_` + order.ProviderRef + `"}}`
	if status, answer := site.event(body, site.webhook); status != 200 || answer != `{"received":true}` {
		t.Fatalf("a thin event: %d %s", status, answer)
	}
	if seen, _ := site.s.EventSeen("stripe", "evt_test_65UIRNU7G1XbhCfOim416TgmEI4ASQ3jHxXt8RFwXoeVwO"); seen {
		t.Fatal("a thin event was recorded as handled")
	}
	if unread := must(site.s.UnreadNotifications()); unread.Count != 1 || unread.LastType != "v1.charge.refunded" {
		t.Fatalf("counted: %+v", unread)
	}
}

// 6. A dispute lost for part of the amount, in the trial's shape (its lost dispute with a smaller
// amount): the licence is unchanged, the order stays paid, the operator sees what the dispute took
// as a partial taking-back, and the dispute's own matter closes saying so. Before the fix it was a
// full reversal: the year was taken back (here the licence was revoked).
func TestADisputeLostForPartIsForTheOperator(t *testing.T) {
	site := newStoreSite(t, "test", "test")
	session, order := site.paidThroughThePage()
	end := site.expires()
	var list map[string]any
	if err := json.Unmarshal([]byte(trialAnswer(t, "dispute-list-lost.json", session)), &list); err != nil {
		t.Fatal(err)
	}
	list["data"].([]any)[0].(map[string]any)["amount"] = 5000
	raw, _ := json.Marshal(list)
	site.stripe.mu.Lock()
	site.stripe.sessions[session].disputed, site.stripe.sessions[session].disputeList = true, string(raw)
	site.stripe.mu.Unlock()
	if err := site.s.atomic(func(tx *sql.Tx) error {
		return site.s.openAttention(t.Context(), tx, order.ID, "provider:stripe", AttentionDispute, "needs_response")
	}); err != nil {
		t.Fatal(err)
	}
	if status, _ := site.event(trialDisputeEvent(t, "evt_review3_partlost", "charge.dispute.closed", string(raw)), site.webhook); status != 200 {
		t.Fatalf("the dispute's event: %d", status)
	}
	if got := must(site.s.GetOrder(order.ID)); got.State != OrderPaid || site.expires() != end {
		t.Fatalf("the order %s, the licence ends %s (was %s)", got.State, moment(site.expires()), moment(end))
	}
	if revoked, _, _ := site.s.LicenceRevocation(site.licence.ID); revoked {
		t.Fatal("revoked for a dispute lost for part of the amount")
	}
	var part string
	for _, a := range must(site.s.AttentionOrders()) {
		if a.Order.ID == order.ID && a.Kind == AttentionPartRefund {
			part = a.Detail
		}
		if a.Kind == AttentionDispute {
			t.Fatalf("the dispute's matter is still open: %+v", a)
		}
	}
	if part != partLostWords {
		t.Fatalf("the operator's matter: %q", part)
	}
	var reason string
	if err := site.s.DB().QueryRow("SELECT close_reason FROM store_attention WHERE order_id=? AND kind=?", order.ID, AttentionDispute).Scan(&reason); err != nil ||
		reason != "dispute lost for 5000 of 9900: the licence is unchanged; the part taken back is its own matter" {
		t.Fatalf("the dispute's matter closed with %q (%v)", reason, err)
	}
}

// 7a. A licence that had already lapsed, with two paid years both over, and the earlier one
// refunded: nothing bought remains, so the licence is ended, but nothing of that year was taken
// (its term had been used) and the revocation says so (taken_back 0); the order's page says
// "nothing was taken back; the license has ended". reinstate then gives no time back: the end is
// what remains, at the earliest now. Before the fix the revocation recorded the whole term as
// taken back and the page said "the time it bought was taken back".
func TestALapsedRevocationRecordsWhatWasReallyTaken(t *testing.T) {
	site := newStoreSite(t, "test", "test")
	a, first := site.paidThroughThePage()
	_, second := site.paidThroughThePage()
	site.at(second.GrantedTo + 86400)
	site.refundedAtStripeNow(a)
	var taken, before int64
	if err := site.s.DB().QueryRow("SELECT taken_back,expires_before FROM store_revocations WHERE order_id=?", first.ID).Scan(&taken, &before); err != nil || taken != 0 || before != second.GrantedTo {
		t.Fatalf("the revocation: taken %d, before %s (%v)", taken, moment(before), err)
	}
	for lang, want := range map[string]string{
		"en": "The payment went back to you. The time it paid for had already been used, so nothing was taken back; the license has ended.",
		"tr": "Ödeme size geri döndü. Ödediği süre zaten kullanılmıştı, bu yüzden hiçbir süre geri alınmadı; lisans sona erdi.",
	} {
		if _, _, page := site.page(http.MethodGet, "action=order&id="+first.ID+"&lang="+lang, nil); !strings.Contains(page, want) {
			t.Fatalf("%s: the order's page: %s", lang, page)
		}
	}
	if err := site.s.Reinstate("operator:test", site.licence.ID, "applied by our fault"); err != nil {
		t.Fatal(err)
	}
	if revoked, _, _ := site.s.LicenceRevocation(site.licence.ID); revoked || site.expires() != site.s.Now() {
		t.Fatalf("reinstated: revoked %v, ends %s, now %s", revoked, moment(site.expires()), moment(site.s.Now()))
	}
}

// 7b. An audit value that does not parse never turns the order page into an error: the page falls
// back to its general sentence. Before the fix the page answered an error.
func TestAnAuditValueThatDoesNotParseKeepsTheOrderPage(t *testing.T) {
	site := newStoreSite(t, "test", "test")
	session, order := site.paidThroughThePage()
	site.refundedAtStripe(session)
	if _, err := site.s.DB().Exec("INSERT INTO store_audit(at,actor,action,target,before,after,reason) VALUES(?,?,?,?,?,?,?)",
		site.s.Now(), "operator:test", TimeTakenBack, order.ID, "", "not a number", "written by hand"); err != nil {
		t.Fatal(err)
	}
	status, _, page := site.page(http.MethodGet, "action=order&id="+order.ID+"&lang=en", nil)
	if status != 200 || !strings.Contains(page, "The payment went back to you and the time it bought was taken back; your license now runs until "+day(site.expires())+".") {
		t.Fatalf("the order page: %d %s", status, page)
	}
}

// 7c. The later-year queries consider only orders of the same mode as the order going back: a
// paid order of the other mode is never a "later paid year" of a test payment (nor the reverse).
// A test-mode year used half-way and refunded, with only a live-mode paid year after it: the test
// year goes back as when no later year stands (its whole term off the end), and the live row's
// term is not moved. Before the fix the live row counted as a later year of the test payment:
// only the unused half went back and the live term was moved.
func TestLaterYearsAreOfTheSameMode(t *testing.T) {
	f := newStore(t)
	f.h.now = f.expires(f.licence.ID) + 86400
	o := must(f.s.CreateOrder(f.member, f.licence.ID, ChargingTest))
	o = must(f.s.ApplyFact(o.ID, "stripe", "provider:stripe", paid(o, "pi_1")))
	live := "CPC" + f.licence.ID + "1a2b3c4d5e6f"
	if _, err := f.s.DB().Exec("INSERT INTO store_orders(id,member_id,license_id,kind,amount_minor,currency,live,state,provider,provider_ref,granted_from,granted_to,created,expires,updated) VALUES(?,?,?,'renewal',9900,'USD',1,'paid','stripe','cs_live_x',?,?,?,?,?)",
		live, f.member, f.licence.ID, o.GrantedTo, o.GrantedTo+365*86400, f.h.now, f.h.now+3600, f.h.now); err != nil {
		t.Fatal(err)
	}
	end := o.GrantedTo + 365*86400 // the live year's end, as its payment would have set it
	if _, err := f.s.DB().Exec("UPDATE licenses SET expires=? WHERE id=?", end, f.licence.ID); err != nil {
		t.Fatal(err)
	}
	f.h.now = o.GrantedFrom + (o.GrantedTo-o.GrantedFrom)/2
	refund := paid(o, "pi_1")
	refund.Outcome, refund.RefundedMinor = payment.OutcomeRefunded, o.AmountMinor
	must(f.s.ApplyFact(o.ID, "stripe", "provider:stripe", refund))
	if f.expires(f.licence.ID) != end-(o.GrantedTo-o.GrantedFrom) || len(usedTimeMatters(t, f.s)) != 0 {
		t.Fatalf("the test year went back as if the live row were a later year of it: ends %s", moment(f.expires(f.licence.ID)))
	}
	if got := must(f.s.GetOrder(live)); got.GrantedFrom != o.GrantedTo {
		t.Fatalf("the live row's term moved: %s", moment(got.GrantedFrom))
	}
}
