package membership

// The third fix round, after the second independent review (29 November 2026): each test fails
// without its fix.

import (
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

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
	expect(pageOf(other, b, "en"), []string{"Paid.</strong> This license has ended because a payment on it was reversed."}, []string{"runs until", "receives the new date"})
	expect(pageOf(other, b, "tr"), []string{"Ödendi.</strong> Bu lisanstaki bir ödeme geri alındığı için lisans sona erdi."}, []string{"kadar geçerli", "yeni tarihi"})
}
