package membership

// The fix round after the first Stripe test-mode trial (28 November 2026, UTC): each test feeds
// the defect the trial found, where Stripe is involved with its real answers (the scrubbed
// fixtures in internal/payment/testdata/stripe-trial1), and fails without its fix.

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"mime"
	"mime/quotedprintable"
	"net/http"
	"net/mail"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The trial's dispute (step 14), as its fixtures name it.
const (
	trialDisputeIntent = "pi_2Sfs76X73JYy71MJ7oakHQMg"
	trialDisputeCharge = "ch_2Hat68S13IFx22IF7f5zeyyY"
	trialDisputeID     = "du_8Sor38U16UNf93PHy78USzhC"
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

// trialSession is one of the trial's Checkout Session answers made the fake's session s: the
// trial's session id, order and licence replaced by s's, and its hosted page address (removed
// from the fixture) the fake's.
func trialSession(t *testing.T, name string, s *fakeSession) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "payment", "testdata", "stripe-trial1", name))
	if err != nil {
		t.Fatal(err)
	}
	var session map[string]any
	if err := json.Unmarshal(raw, &session); err != nil {
		t.Fatal(err)
	}
	session["id"], session["client_reference_id"] = s.id, s.order
	session["metadata"] = map[string]any{"order": s.order, "license_id": s.licence}
	if session["url"] != nil {
		session["url"] = "https://checkout.example/" + s.id
	}
	if _, isID := session["payment_intent"].(string); isID {
		session["payment_intent"] = "pi_" + s.id // the fake's PaymentIntent of this session
	}
	out, _ := json.Marshal(session)
	return string(out)
}

// 3. An order nobody paid says so. After a declined card or the member's "back", Stripe's
// session is still open (the trial's answer): "waiting for your payment", nothing charged, and
// "Continue to payment" goes back to the same session. A session that ended at Stripe (its time,
// or ended by the API: the trial's answer) closes the order at once -- on the order page and in
// reconciliation -- and the page says the purchase was not paid, nothing was charged, and offers
// to start again. Before the fix both said "Your payment is being confirmed" and reconciliation
// left the ended one pending until the order's own end.
func TestAnOrderNobodyPaidSaysSo(t *testing.T) {
	site := newStoreSite(t, "test", "test")
	config := must(LoadConfig(site.dir))
	session := site.buy()
	order := must(site.s.OrderByProviderRef("stripe", session))
	s := site.stripe.session(session)
	site.stripe.mu.Lock()
	s.real = trialSession(t, "session-open-after-decline.json", s)
	site.stripe.mu.Unlock()
	for lang, words := range map[string][]string{
		"en": {"Waiting for your payment.", "Nothing has been charged.", "continue on the same payment page", "Continue to payment"},
		"tr": {"Ödemeniz bekleniyor.", "Hiçbir ücret alınmadı.", "aynı ödeme sayfasından devam edin", "Ödemeye geç"},
	} {
		_, _, page := site.page(http.MethodGet, "action=order&id="+order.ID+"&lang="+lang, nil)
		for _, w := range words {
			if !strings.Contains(page, w) {
				t.Fatalf("%s: the order page of an open, unpaid checkout lacks %q:\n%s", lang, w, page)
			}
		}
		if strings.Contains(page, "being confirmed") || strings.Contains(page, "doğrulanıyor") {
			t.Fatalf("%s: an unpaid checkout is said to be confirmed:\n%s", lang, page)
		}
	}
	// "Continue to payment": the same session, none made again.
	if again := site.buy(); again != session || site.stripe.posts != 1 {
		t.Fatalf("continue made another checkout: %s, %d made", again, site.stripe.posts)
	}
	_, _, home := site.page(http.MethodGet, "lang=en", nil)
	if !strings.Contains(home, "not confirmed yet") || strings.Contains(home, "being confirmed") {
		t.Fatalf("the payments list: %s", home)
	}
	// The session ends at Stripe (the trial ended it by the API): the order page closes the order.
	site.stripe.mu.Lock()
	s.status, s.real = "expired", trialSession(t, "session-expired.json", s)
	site.stripe.mu.Unlock()
	for lang, words := range map[string][]string{
		"en": {"This purchase was not paid.", "Nothing was charged.", "you can start again", ">Start again</a>"},
		"tr": {"Bu satın alma ödenmedi.", "Hiçbir ücret alınmadı.", "yeniden başlayabilirsiniz", ">Yeniden başla</a>"},
	} {
		_, _, page := site.page(http.MethodGet, "action=order&id="+order.ID+"&lang="+lang, nil)
		for _, w := range words {
			if !strings.Contains(page, w) {
				t.Fatalf("%s: the order page of an ended checkout lacks %q:\n%s", lang, w, page)
			}
		}
	}
	if got := must(site.s.GetOrder(order.ID)); got.State != OrderExpired || got.Expires <= site.s.Now() {
		t.Fatalf("the ended checkout's order: %s (its own end %d, now %d)", got.State, got.Expires, site.s.Now())
	}
	// Reconciliation does the same for an order nobody looks at.
	other := must(site.s.Issue(site.member))
	o2 := must(site.s.CreateOrder(site.member, other.ID, ChargingTest))
	if err := site.s.AttachCheckout(o2.ID, "stripe", "cs_test_ended"); err != nil {
		t.Fatal(err)
	}
	s2 := &fakeSession{id: "cs_test_ended", order: o2.ID, licence: other.ID, amount: o2.AmountMinor, status: "expired"}
	s2.real = trialSession(t, "session-expired.json", s2)
	site.stripe.mu.Lock()
	site.stripe.sessions[s2.id] = s2
	site.stripe.mu.Unlock()
	clock := site.s.Now() + 601
	site.s.clock = func() int64 { return clock }
	report := must(site.s.Reconcile(t.Context(), site.handler.Payments, config, "reconcile:test"))
	if got := must(site.s.GetOrder(o2.ID)); got.State != OrderExpired || report.Expired != 1 {
		t.Fatalf("reconciliation left an ended checkout's order %s: %+v", got.State, report)
	}
}

// 3 (and the trial's step 14): a return page whose payment the provider answers in a shape that
// cannot be confirmed is not silent: one log line without ids, the order listed for the
// operator, and the member told the check could not be made -- never "being confirmed".
func TestTheReturnPageListsWhatItCannotConfirm(t *testing.T) {
	site := newStoreSite(t, "test", "test")
	session := site.buy()
	order := must(site.s.OrderByProviderRef("stripe", session))
	site.stripe.pay(session)
	site.stripe.mu.Lock()
	site.stripe.sessions[session].disputed = true // a disputed charge whose dispute is not listed
	site.stripe.sessions[session].disputeList = `{"object":"list","data":[],"has_more":false,"url":"/v1/disputes"}`
	site.stripe.mu.Unlock()
	_, _, page := site.page(http.MethodGet, "action=order&id="+order.ID+"&lang=en", nil)
	// Listed for the operator in this very request, so the page says we are looking at it (second
	// fix round after the review, 6), not "reload in a few minutes".
	if !strings.Contains(page, "We are looking into this payment.") || !strings.Contains(page, "do not pay again") || strings.Contains(page, "being confirmed") || strings.Contains(page, "Reload this page") {
		t.Fatalf("the order page: %s", page)
	}
	attention := must(site.s.AttentionOrders())
	if len(attention) != 1 || attention[0].Order.ID != order.ID || attention[0].Kind != AttentionUnconfirmed {
		t.Fatalf("not listed for the operator: %+v", attention)
	}
	site.mu.Lock()
	defer site.mu.Unlock()
	if len(site.logged) != 1 || strings.Contains(site.logged[0], order.ID) || strings.Contains(site.logged[0], session) {
		t.Fatalf("the log: %q", site.logged)
	}
}

// trialRefundEvent is the trial's refund made at Stripe (refund.json, a full refund of a
// one-time payment) as a refund.updated event for the fake's session.
func trialRefundEvent(t *testing.T, id, session string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "payment", "testdata", "stripe-trial1", "refund.json"))
	if err != nil {
		t.Fatal(err)
	}
	object := strings.NewReplacer("pi_6HtdvdF93RSq43XS9pT36mnn", "pi_"+session, "ch_3XjavnI34JRo55HF3ZCy19Et", "ch_"+session).Replace(string(raw))
	return `{"id":"` + id + `","object":"event","api_version":"2025-03-31.basil","livemode":false,"type":"refund.updated","data":{"object":` + object + `}}`
}

// paidThroughThePage buys a year of the site's licence and pays it; the return page confirms it.
func (site *storeSite) paidThroughThePage() (string, Order) {
	site.t.Helper()
	session := site.buy()
	order := must(site.s.OrderByProviderRef("stripe", session))
	site.stripe.pay(session)
	if _, _, page := site.page(http.MethodGet, "action=order&id="+order.ID+"&lang=en", nil); !strings.Contains(page, "Paid.") {
		site.t.Fatalf("not paid: %s", page)
	}
	return session, must(site.s.GetOrder(order.ID))
}

// refundedAtStripe is a full refund made at Stripe (the operator's exceptional act in the
// Dashboard; there are no refunds by policy), told by its webhook.
func (site *storeSite) refundedAtStripe(session string) {
	site.t.Helper()
	site.stripe.mu.Lock()
	site.stripe.sessions[session].refunded = site.stripe.sessions[session].amount
	site.stripe.mu.Unlock()
	if status, body := site.event(trialRefundEvent(site.t, "evt_refund_"+session, session), site.webhook); status != 200 {
		site.t.Fatalf("the refund's webhook: %d %s", status, body)
	}
}

// 4. The price lock survives a refunded renewal (the trial, step 16): the first year, a renewal,
// the list price raised to 129.00, a second renewal at the locked 99.00; the middle renewal is
// refunded at Stripe. Its time is taken back, the later year moves back with the end, and the
// next renewal still costs what the last year whose payment stands cost (99.00, never above the
// list price). The payments list shows each payment's real term or "payment reversed". Before
// the fix the remaining renewal kept its old term beyond the new end, the lock was lost and the
// card offered 129.00.
func TestThePriceLockSurvivesARefundedRenewal(t *testing.T) {
	site := newStoreSite(t, "test", "test")
	_, first := site.paidThroughThePage()
	middleSession, middle := site.paidThroughThePage()
	if middle.Kind != KindRenewal || !middle.Locked || middle.AmountMinor != 9900 || middle.GrantedFrom != first.GrantedTo {
		t.Fatalf("the first renewal: %+v", middle)
	}
	if err := site.s.SetPrice("operator:test", "a higher list price", "USD", 12900, site.s.Now()); err != nil {
		t.Fatal(err)
	}
	_, last := site.paidThroughThePage()
	if !last.Locked || last.AmountMinor != 9900 || last.GrantedFrom != middle.GrantedTo {
		t.Fatalf("the second renewal: %+v", last)
	}
	site.refundedAtStripe(middleSession)
	end := site.expires()
	if want := last.GrantedTo - (middle.GrantedTo - middle.GrantedFrom); end != want {
		t.Fatalf("the refunded renewal's time: end %d, want %d", end, want)
	}
	moved := must(site.s.GetOrder(last.ID))
	if moved.GrantedFrom != middle.GrantedFrom || moved.GrantedTo != end || moved.GrantedTo-moved.GrantedFrom != last.GrantedTo-last.GrantedFrom {
		t.Fatalf("the remaining renewal's term: %s – %s, the licence ends %s", day(moved.GrantedFrom), day(moved.GrantedTo), day(end))
	}
	q := must(site.s.QuoteFor(site.member, site.licence.ID))
	if !q.Locked || q.AmountMinor != 9900 || q.Kind != KindRenewal || q.From != end {
		t.Fatalf("the next renewal after a refunded one: %+v", q)
	}
	_, _, home := site.page(http.MethodGet, "lang=en", nil)
	if !strings.Contains(home, "Renew for a year · 99.00 USD") || strings.Contains(home, "129.00 USD") ||
		!strings.Contains(home, day(moved.GrantedFrom)+" – "+day(moved.GrantedTo)) || strings.Contains(home, day(last.GrantedTo)) ||
		!strings.Contains(home, "payment reversed") {
		t.Fatalf("the home page after the refunded renewal: %s", home)
	}
	// A later refund of the remaining renewal takes back exactly its own (moved) term.
	if moved.PreviousExpires != moved.GrantedFrom {
		t.Fatalf("the remaining renewal's previous end: %s, want %s", day(moved.PreviousExpires), day(moved.GrantedFrom))
	}
}

// 5. A trial licence whose bought year was refunded (the trial, trial1-c): no payment stands, so
// it is offered a first purchase -- "Buy a year" at the list price, its year starting when the
// payment is confirmed or, while the trial still runs, at the trial's end (the store's rule for
// every first purchase) -- not "Renew for a year". Before the fix a refunded order counted as
// "paid before".
func TestARefundedTrialPurchaseIsBoughtAgainAsAFirstYear(t *testing.T) {
	site := buildStoreSite(t, "test", "test", false)
	site.page(http.MethodPost, "action=issue&lang=en", nil)
	licences := must(site.s.Licenses(site.member))
	if len(licences) != 1 {
		t.Fatalf("no trial licence: %d", len(licences))
	}
	site.licence = Issued{ID: licences[0].ID}
	trialEnd := site.expires()
	session, bought := site.paidThroughThePage()
	if bought.Kind != KindFirstYear || site.expires() != anniversary(trialEnd) {
		t.Fatalf("the bought year: %+v", bought)
	}
	if err := site.s.SetPrice("operator:test", "a higher list price", "USD", 12900, site.s.Now()); err != nil {
		t.Fatal(err)
	}
	site.refundedAtStripe(session)
	if site.expires() != trialEnd {
		t.Fatalf("the refund did not take the year back to the trial's end: %s", day(site.expires()))
	}
	q := must(site.s.QuoteFor(site.member, site.licence.ID))
	if q.Kind != KindFirstYear || q.Locked || q.AmountMinor != 12900 || q.From != trialEnd {
		t.Fatalf("the quote after the refunded purchase: %+v", q)
	}
	for lang, words := range map[string][]string{
		"en": {"Free trial until " + day(trialEnd) + ". Buy a year before then", ">Buy a year · 129.00 USD</a>"},
		"tr": {"Ücretsiz deneme " + day(trialEnd) + " tarihine kadar.", ">Bir yıl satın al · 129.00 USD</a>"},
	} {
		_, _, home := site.page(http.MethodGet, "lang="+lang, nil)
		for _, w := range words {
			if !strings.Contains(home, w) {
				t.Fatalf("%s: the card lacks %q: %s", lang, w, home)
			}
		}
		if strings.Contains(home, "Renew for a year") || strings.Contains(home, "Bir yıl yenile") {
			t.Fatalf("%s: a refunded purchase is offered a renewal: %s", lang, home)
		}
	}
	_, _, page := site.page(http.MethodGet, "action=buy&id="+site.licence.ID+"&lang=en", nil)
	if !strings.Contains(page, "<h1>Buy a year</h1>") || !strings.Contains(page, day(trialEnd)+" – "+day(anniversary(trialEnd))) || strings.Contains(page, "your price stays the same") {
		t.Fatalf("the page before payment: %s", page)
	}
}

// 6. The receipt goes out in the run that confirmed the payment (the trial, step 9: the member
// paid, nobody loaded the return page, no webhook came; reconcile confirmed it ten minutes later
// and the receipt waited for the next run). The session is the trial's paid one.
func TestReconciliationMailsTheReceiptOfWhatItConfirmed(t *testing.T) {
	site := newStoreSite(t, "test", "test")
	config := must(LoadConfig(site.dir))
	session := site.buy()
	order := must(site.s.OrderByProviderRef("stripe", session))
	site.stripe.pay(session)
	s := site.stripe.session(session)
	site.stripe.mu.Lock()
	s.real = trialSession(t, "session-paid-after-3ds.json", s)
	site.stripe.mu.Unlock()
	clock := order.Created + 601
	site.s.clock = func() int64 { return clock }
	report := must(site.s.Reconcile(t.Context(), site.handler.Payments, config, "reconcile:test"))
	if report.Paid != 1 || len(report.ReceiptsOwed) != 1 || report.ReceiptsOwed[0].ID != order.ID {
		t.Fatalf("the run that confirmed the payment: %+v", report)
	}
	var mails []string
	send := func(to, subject, body string) error { mails = append(mails, subject); return nil }
	for _, o := range report.ReceiptsOwed {
		if err := site.s.SendReceipt(o, send); err != nil {
			t.Fatal(err)
		}
	}
	// The next runs mail nothing more, also after ten minutes.
	for _, later := range []int64{60, 601} {
		clock += later
		if report := must(site.s.Reconcile(t.Context(), site.handler.Payments, config, "reconcile:test")); len(report.ReceiptsOwed) != 0 {
			t.Fatalf("a receipt owed again after %d s: %+v", later, report.ReceiptsOwed)
		}
	}
	if len(mails) != 1 || !strings.Contains(mails[0], order.ID) {
		t.Fatalf("mails: %q", mails)
	}
}

// decodedMail reads a mail as a mail program does: the headers, the subject's encoded words and
// the quoted-printable body.
func decodedMail(t *testing.T, raw []byte) (string, string) {
	t.Helper()
	message, err := mail.ReadMessage(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	if message.Header.Get("Content-Type") != "text/plain; charset=UTF-8" || message.Header.Get("Content-Transfer-Encoding") != "quoted-printable" {
		t.Fatalf("the mail's encoding: %v", message.Header)
	}
	subject, err := new(mime.WordDecoder).DecodeHeader(message.Header.Get("Subject"))
	if err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(quotedprintable.NewReader(message.Body))
	if err != nil {
		t.Fatal(err)
	}
	return subject, string(body)
}

// 7. The receipt's Turkish is real Turkish (the trial's stored mails read "Odeme alindi",
// "Siparis", "Ilk yil", "vergi faturasi degildir"): the text had lost the letters, not the mail's
// encoding. Decoded as a mail program decodes it, the stored mail says each Turkish sentence
// with its letters. The service's two other mails (verification, password reset) are PHP's own
// words, written by http.php without Turkish letters; they stay byte-equal with PHP, and decode
// to exactly those words.
func TestTheReceiptMailIsRealTurkish(t *testing.T) {
	var sent [][]byte
	capture := func(_ context.Context, message []byte) error { sent = append(sent, message); return nil }
	mailer := Mailer{Sender: "noreply@example.com", Sendmail: capture}
	o := Order{ID: "CPC" + strings.Repeat("ab", 22), LicenseID: strings.Repeat("c", 24) + "12345678", Kind: KindFirstYear, AmountMinor: 9900, Currency: "USD",
		GrantedFrom: time.Date(2026, 12, 28, 23, 12, 58, 0, time.UTC).Unix(), GrantedTo: time.Date(2027, 12, 28, 23, 12, 58, 0, time.UTC).Unix()}
	subject, body := ReceiptMail(o, time.Date(2026, 11, 28, 23, 20, 5, 0, time.UTC).Unix())
	if err := mailer.Send("buyer@example.com", subject, body); err != nil {
		t.Fatal(err)
	}
	gotSubject, gotBody := decodedMail(t, sent[0])
	if gotSubject != "CelikPanel receipt / Makbuz "+o.ID {
		t.Fatalf("the subject: %q", gotSubject)
	}
	for _, sentence := range []string{"Payment received / Ödeme alındı", "Order / Sipariş: " + o.ID, "For / Ne için: First year / İlk yıl, 2026-12-28 - 2027-12-28 (UTC)",
		"Paid on / Ödeme tarihi (UTC): 2026-11-28", "Test mode: no real money was taken. / Deneme kipi: gerçek para alınmadı.",
		"This receipt is not a tax invoice. / Bu makbuz bir vergi faturası değildir."} {
		if !strings.Contains(gotBody, sentence+"\r\n") {
			t.Fatalf("the decoded receipt lacks %q:\n%s", sentence, gotBody)
		}
	}
	// The other mails, decoded: PHP's words exactly (http.php).
	handler := &Handler{Mailer: func(Config) Mailer { return mailer }}
	send := handler.sender(Config{Origin: "https://account.example", Sender: "noreply@example.com"})
	for purpose, want := range map[string][2]string{
		"verify": {"CelikPanel email verification / E-posta dogrulama", "Confirm your email / E-postanizi dogrulayin:"},
		"reset":  {"CelikPanel password reset / Parola yenileme", "Reset your password / Parolanizi yenileyin:"},
	} {
		if err := send("buyer@example.com", purpose, strings.Repeat("0", 64)); err != nil {
			t.Fatal(err)
		}
		gotSubject, gotBody := decodedMail(t, sent[len(sent)-1])
		if gotSubject != want[0] || !strings.Contains(gotBody, want[1]+"\r\n") ||
			!strings.Contains(gotBody, "30 dakika gecerlidir. Istegi siz yapmadiysaniz bu e-postayi yok sayin.\r\n") {
			t.Fatalf("%s: %q\n%s", purpose, gotSubject, gotBody)
		}
	}
}

// 8. check-db counts for the operator what `orders -attention` lists (the trial's end: check-db
// said "for the operator 0" -- the count of mismatched orders -- while the list held a partial
// refund and an unconfirmed payment).
func TestCheckDBCountsWhatTheOperatorIsShown(t *testing.T) {
	site := newStoreSite(t, "test", "test")
	config := must(LoadConfig(site.dir))
	session := site.buy()
	order := must(site.s.OrderByProviderRef("stripe", session))
	site.stripe.pay(session)
	site.stripe.mu.Lock()
	site.stripe.sessions[session].refunded = 1000 // a partial refund at the provider
	site.stripe.mu.Unlock()
	site.page(http.MethodGet, "action=order&id="+order.ID+"&lang=en", nil)
	other := must(site.s.Issue(site.member))
	o2 := must(site.s.CreateOrder(site.member, other.ID, ChargingTest))
	if err := site.s.atomic(func(tx *sql.Tx) error {
		return site.s.openAttention(context.Background(), tx, o2.ID, "reconcile:test", AttentionUnconfirmed, "could not be settled by reconciliation")
	}); err != nil {
		t.Fatal(err)
	}
	listed := must(site.s.AttentionOrders())
	if len(listed) != 2 {
		t.Fatalf("the operator's list: %+v", listed)
	}
	report, err := CheckDB(filepath.Join(site.dir, "members.sqlite"), config.SigningKey, site.s.Now())
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	report.Print(&out)
	if report.ForOperator != len(listed) || !strings.Contains(out.String(), "not matched 0); matters open for the operator 2 (membership orders -attention lists them)") {
		t.Fatalf("check-db: %d for the operator, the list holds %d:\n%s", report.ForOperator, len(listed), out.String())
	}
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
	attention := withoutFreezeMatters(must(site.s.AttentionOrders()))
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
	if attention := withoutFreezeMatters(must(site.s.AttentionOrders())); len(attention) != 0 {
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
