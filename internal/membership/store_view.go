package membership

// The store's parts of the member's pages (S2). They appear only when the store exists
// (`membership migrate-store`); a file without it renders exactly the PHP service's pages.
// Every value goes through htmlEscape; EN and TR say the same thing.

import (
	"strconv"
	"strings"
	"time"
)

// storePage is what the pages know about the store for the signed-in member.
type storePage struct {
	charging ChargingMode
	ready    bool // the payment provider can be used (charging test, keys set)
	orders   []Order
	revoked  map[string]bool
	order    *Order // the order page's order
	quotes   map[string]Quote
	buy      *License // the page before payment: its licence and quote
	quote    Quote
	paidAt   map[string]int64 // order id -> first confirmation of its payment
	// charged: this account buys its years (test mode: flagged; S2 review, 2 and 3). Everyone
	// else sees the beta pages.
	charged      bool
	trialID      string // the account's trial licence (" when none)
	trialEnds    int64
	trialUsed    bool
	awaiting     map[string]bool // licences waiting for their first year to be paid
	trialRefused bool            // the trial licence was refused on a server that had a trial
	// The order page's cause when it did not become paid normally (Service.Cause).
	causeKind, causeDetail string
	causeOpen, settled     bool
	receipt                *Order // the receipt page's order
	// checkout is what the provider's checkout of the order page's unpaid order is (settle's
	// Checkout* values).
	checkout string
	// takenBack is what the order page's refunded order took of its term while a later paid year
	// stood (Service.TakenBack); takenKnown is false when no later year stood.
	takenBack  int64
	takenKnown bool
	// lateWin: the order page's refunded order's dispute was won or withdrawn after the loss that took
	// its payment back (Service.LateWin); lateOpen: the operator's matter about it is open.
	lateWin, lateOpen bool
	// termMoved: the order page's paid order's term was moved earlier by an earlier payment of
	// its licence going back (Service.TermWasMoved).
	termMoved bool
	// looking: the operator has an open "unconfirmed" matter for the order page's open order.
	looking bool
	// freeze: the member is frozen (fifth round): the pages say why, what keeps running and what the
	// member can do; nothing is offered to buy or renew.
	freeze *Freeze
}

// frozen says whether the signed-in member is frozen (nil-safe).
func (s *storePage) frozen() bool { return s != nil && s.freeze != nil }

// frozenNotice is the account's notice while it is frozen (the home page and an order's page): why,
// that the servers keep running, and what the member can do -- withdraw the dispute at the bank
// while one is open, or write to us through the contact the pages already give.
func (p *page) frozenNotice() string {
	f := p.store.freeze
	why := p.t("Bankanız ödemelerinizden biri için itiraz bildirdiği için hesabınız donduruldu.",
		"Your account is frozen because your bank reported a dispute on one of your payments.")
	act := p.t("İtirazı bankanızdan geri çekebilir ya da websitesinin Destek bölümündeki iletişim yolundan bize yazabilirsiniz.",
		"You can withdraw the dispute at your bank, or write to us through the contact route in the website's Support section.")
	switch {
	case f.ByOperator:
		why = p.t("Hesabınız CelikPanel tarafından donduruldu.", "Your account was frozen by CelikPanel.")
		act = p.t("Websitesinin Destek bölümündeki iletişim yolundan bize yazın.", "Write to us through the contact route in the website's Support section.")
	case f.Open == 0 && f.Lost > 0:
		why = p.t("Ödemelerinizden biri bankanızdaki bir itirazla geri alındığı için hesabınız donduruldu.",
			"Your account is frozen because a payment was taken back through a dispute at your bank.")
		act = p.t("Websitesinin Destek bölümündeki iletişim yolundan bize yazın.", "Write to us through the contact route in the website's Support section.")
	}
	return `<p class="member-notice member-error" role="alert">` + why + " " +
		// What cannot be done while frozen is said here once; those buttons are left out of the page
		// (seventh round, 4c).
		p.t("Hesap donukken lisanslarınız kullanılamaz: sunucularındaki panel kapalı kalır; satın alma ya da yenileme yapılamaz, lisans oluşturulamaz, sunucusundan ayrılamaz ve anahtarı değiştirilemez. Sunucular ve barındırdıkları her şey (siteler, e-posta, DNS) çalışmaya devam eder.",
			"While it is frozen, your licenses cannot be used: the panel on their servers stays closed; nothing can be bought or renewed, and no license can be created, released from its server or given a new key. The servers and everything they host (sites, mail, DNS) keep running.") +
		" " + act + ` <a href="/#destek">` + p.t("Destek", "Support") + `</a></p>` + "\n"
}

// frozenState is the licence card's line while the account is frozen.
func (p *page) frozenState() string {
	return p.t("Hesabınızla birlikte donduruldu: bu lisans şu an kullanılamaz; sunucu, siteler, e-posta ve DNS çalışmaya devam eder.",
		"Frozen with your account: this license cannot be used for now; the server and its sites, mail and DNS keep running.")
}

func money(minor int64, currency string) string {
	return strconv.FormatInt(minor/100, 10) + "." + leftPad(strconv.FormatInt(minor%100, 10), 2) + " " + currency
}

func leftPad(s string, n int) string {
	for len(s) < n {
		s = "0" + s
	}
	return s
}

func day(at int64) string { return time.Unix(at, 0).UTC().Format("2006-01-02") }

func moment(at int64) string { return time.Unix(at, 0).UTC().Format("2006-01-02 15:04") + " UTC" }

// storeSummary is the line under the free licence button: free during the beta, and what
// test mode means.
func (p *page) storeSummary(b *strings.Builder) {
	if p.store == nil {
		return
	}
	switch {
	case p.store.charged && p.store.charging == ChargingTest:
		b.WriteString(`<p class="member-notice" role="status">` + p.t(
			"Deneme kipi: satın almalar ödeme sağlayıcısının deneme kipiyle yapılır; gerçek para alınmaz.",
			"Test mode: purchases use the payment provider's test mode; no real money is taken.") + `</p>` + "\n")
	default:
		b.WriteString(`<p class="member-notice" role="status">` + p.t(
			"Beta süresince CelikPanel ücretsizdir. Ücretlendirme 1.0 sürümüyle başlar.",
			"CelikPanel is free during the beta. Charging starts with version 1.0.") + `</p>` + "\n")
	}
}

// chargedSummary replaces "Create a free license" for an account that buys its years: the
// first licence is the 30-day trial; a later one waits for its first year to be paid.
func (p *page) chargedSummary(b *strings.Builder) {
	text, button := p.t("İlk lisansınız 30 günlük ücretsiz denemedir; ödeme bilgisi istenmez. Panelin açık kalması için deneme bitmeden bir yıl satın alın.",
		"Your first license is a free 30-day trial; no payment details are asked. Buy a year before it ends to keep the panel open."),
		p.t("30 günlük denemeyi başlat", "Start the 30-day trial")
	if p.store.trialUsed {
		text, button = p.t("Yeni bir lisans, ilk yılı ödendiğinde kullanılabilir.", "A new license can be used once its first year is paid."),
			p.t("Lisans oluştur", "Create a license")
	}
	b.WriteString(`<section class="member-summary"><div><h2>CelikPanel</h2><p>` + text + `</p></div>`)
	p.formStart(b, "issue")
	b.WriteString(`<button type="submit">` + button + `</button></form></section>` + "\n")
}

// licenceStore is the store's part of one licence card for an account that buys its years:
// its state in plain words (trial / awaiting payment / ends in N days / ended: the owner,
// 23 November 2026 -- no grace; without a licence the panel is closed and the server keeps
// running), and "Buy a year" or "Renew for a year".
func (p *page) licenceStore(b *strings.Builder, l License) {
	if p.store == nil {
		return
	}
	if p.store.revoked[l.ID] {
		b.WriteString(`<p class="member-state">` + p.revokedState() + `</p>`)
		return
	}
	if p.store.frozen() {
		state := p.frozenState()
		switch {
		case p.store.awaiting[l.ID]:
			// A licence that awaits its first year (seventh round, 4b): lifting the freeze would not make
			// it usable; it says what it said before the freeze, and that nothing can be bought now.
			state = p.t("Ödeme bekleniyor: bu lisans ilk yılı ödendiğinde kullanılabilir. Hesabınız donukken satın alma yapılamaz.",
				"Awaiting payment: this license can be used once its first year is paid. Nothing can be bought while your account is frozen.")
		case l.Expires.Valid && l.Expires.Int64 != 0 && l.Expires.Int64 <= p.now:
			// A licence that has ended still says so (sixth round, 3): lifting the freeze would not
			// open its panel, so "cannot be used for now" would not be true.
			state = p.t(day(l.Expires.Int64)+" tarihinde sona erdi. ", "Ended on "+day(l.Expires.Int64)+". ") + p.lapsedState()
		}
		b.WriteString(`<p class="member-state">` + state + `</p>`)
		return // nothing is offered to buy or renew while frozen
	}
	if !p.store.charged {
		return
	}
	q, quoted := p.store.quotes[l.ID]
	switch end := l.Expires.Int64; {
	case p.store.awaiting[l.ID]:
		b.WriteString(`<p class="member-state">` + p.t("Ödeme bekleniyor: bu lisans ilk yılı ödendiğinde kullanılabilir.", "Awaiting payment: this license can be used once its first year is paid.") + `</p>`)
	case l.ID == p.store.trialID && end == p.store.trialEnds && end > p.now:
		// The trial line only while the licence is still in its trial (no paid year, no gift).
		b.WriteString(`<p class="member-state">` + p.t("Ücretsiz deneme "+day(end)+" tarihine kadar. Panelin açık kalması için o tarihten önce bir yıl satın alın.",
			"Free trial until "+day(end)+". Buy a year before then to keep the panel open.") + `</p>`)
		if p.store.trialRefused {
			b.WriteString(`<p class="member-state">` + p.t("Bu sunucu daha önce bir deneme kullandı; deneme orada başlamaz. Lisansı orada kullanmak için bir yıl satın alın.",
				"That server already used a trial, so the trial does not start there. Buy a year to use this license on it.") + `</p>`)
		}
	case end <= p.now:
		b.WriteString(`<p class="member-state">` + p.t(day(end)+" tarihinde sona erdi. ", "Ended on "+day(end)+". ") + p.lapsedState() + `</p>`)
	case end-p.now < 30*86400:
		left := strconv.FormatInt((end-p.now)/86400, 10)
		if quoted && q.Locked {
			b.WriteString(`<p class="member-state">` + p.t(left+" gün sonra sona eriyor ("+day(end)+"). Panelin açık kalması ve fiyatınızın aynı kalması için o tarihten önce yenileyin.",
				"Ends in "+left+" days ("+day(end)+"). Renew before then to keep the panel open and your price unchanged.") + `</p>`)
		} else {
			b.WriteString(`<p class="member-state">` + p.t(left+" gün sonra sona eriyor ("+day(end)+"). Panelin açık kalması için o tarihten önce bir yıl alın.",
				"Ends in "+left+" days ("+day(end)+"). Buy a year before then to keep the panel open.") + `</p>`)
		}
	}
	if !quoted || !p.store.ready {
		return // the state is said above; only buying needs the payment provider
	}
	if q.WaitUntilEnd {
		b.WriteString(`<p>` + p.t("Yeni yıl, "+day(l.Expires.Int64)+" bitişinden sonra satın alınabilir.", "The new year can be bought after the end on "+day(l.Expires.Int64)+".") + `</p>`)
		return
	}
	label := p.t("Bir yıl satın al", "Buy a year")
	if q.Kind == KindRenewal {
		label = p.t("Bir yıl yenile", "Renew for a year")
	}
	b.WriteString(`<p><a href="?action=buy&amp;id=` + htmlEscape(l.ID) + `&amp;lang=` + htmlEscape(p.lang) + `">` + label + ` · ` + htmlEscape(money(q.AmountMinor, q.Currency)) + `</a></p>`)
}

// buyPage is the page before payment: what the member buys, from when to when, the price,
// and -- plainly, before paying -- that payments are not refunded and that the trial is for
// trying first (the owner, 23 November 2026). The legal wording of the terms is the owner's
// lawyer's matter, not this page's.
func (p *page) buyPage(b *strings.Builder) {
	l, q := p.store.buy, p.store.quote
	name := p.t("Aktivasyon bekliyor", "Awaiting activation")
	if nullTruthy(l.Hostname.Valid, l.Hostname.String) {
		name = l.Hostname.String
	}
	b.WriteString(`<dl><dt>` + p.t("Lisans", "License") + `</dt><dd>` + htmlEscape(name) + ` <code>…` + htmlEscape(l.KeySuffix) + `</code></dd>`)
	b.WriteString(`<dt>` + p.t("Süre (UTC)", "Term (UTC)") + `</dt><dd>` + day(q.From) + ` – ` + day(q.To) + `</dd>`)
	b.WriteString(`<dt>` + p.t("Tutar", "Amount") + `</dt><dd>` + htmlEscape(money(q.AmountMinor, q.Currency)) + `</dd></dl>` + "\n")
	if q.From > p.now {
		b.WriteString(`<p>` + p.t("Yeni yıl, şimdiki bitiş tarihinizden sonra başlar; kalan günleriniz kaybolmaz.", "The new year starts after your current end date; no remaining days are lost.") + `</p>`)
	} else {
		b.WriteString(`<p>` + p.t("Yıl, ödemeniz onaylandığında başlar.", "The year starts when your payment is confirmed.") + `</p>`)
	}
	if q.Locked {
		b.WriteString(`<p>` + p.t("Bitiş tarihinden önce yenilediğiniz için fiyatınız aynı kalır. Bu ödeme "+moment(q.Expires)+" tarihine kadar yapılabilir.", "Because you renew before the end date, your price stays the same. This payment can be made until "+moment(q.Expires)+".") + `</p>`)
	}
	b.WriteString(`<p class="member-notice" role="note"><strong>` + p.t("Ödemeler iade edilmez.", "Payments are not refunded.") + `</strong> ` +
		p.trialNote() + `</p>` + "\n")
	if p.store.charging == ChargingTest {
		b.WriteString(`<p>` + p.t("Deneme kipi: gerçek para alınmaz.", "Test mode: no real money is taken.") + `</p>`)
	}
	p.formStart(b, "buy")
	b.WriteString(`<input type="hidden" name="id" value="` + htmlEscape(l.ID) + `"><button type="submit">` + p.t("Ödemeye geç", "Continue to payment") + `</button></form>` + "\n")
	b.WriteString(`<a href="/account/">` + p.t("Lisanslarıma dön", "Back to licenses") + `</a>` + "\n")
}

// orderPage is the page the member returns to from the provider, and every order's page.
// It says the state, who acts next and how it ends; it never leaves "pending" without an
// end.
func (p *page) orderPage(b *strings.Builder) {
	o := p.store.order
	b.WriteString(`<dl><dt>` + p.t("Lisans", "License") + `</dt><dd><code>…` + htmlEscape(o.LicenseID[len(o.LicenseID)-8:]) + `</code></dd>`)
	b.WriteString(`<dt>` + p.t("Tutar", "Amount") + `</dt><dd>` + htmlEscape(money(o.AmountMinor, o.Currency)))
	if !o.Live {
		b.WriteString(` (` + p.t("deneme kipi", "test mode") + `)`)
	}
	b.WriteString(`</dd><dt>` + p.t("Oluşturuldu (UTC)", "Created (UTC)") + `</dt><dd>` + day(o.Created) + `</dd>`)
	if o.State == OrderPaid {
		// Its term as it is now (it moves when an earlier payment of the licence goes back).
		b.WriteString(`<dt>` + p.t("Süre (UTC)", "Term (UTC)") + `</dt><dd>` + day(o.GrantedFrom) + ` – ` + day(o.GrantedTo) + `</dd>`)
	}
	b.WriteString(`</dl>` + "\n")
	var state, next string
	// After the notice: the way on (fix round after the first test-mode trial, 3) -- back to the
	// same payment page while it is open, or a new start once it closed unpaid.
	var after string
	// Nothing the freeze makes untrue (sixth round, 3): no payment is continued or started, and no
	// new date reaches a server while the member is frozen; the frozen notice below says why.
	frozen := p.store.frozen()
	switch o.State {
	case OrderCreated, OrderPending:
		// "Being confirmed" only when the provider is confirming a payment; an open checkout
		// nobody paid says so, and goes back to the same checkout (one per order).
		switch {
		case frozen && (p.store.checkout == CheckoutOpen || p.store.checkout == CheckoutNotStarted):
			state = p.t("Bu satın alma ödenmedi.", "This purchase has not been paid.")
			next = p.t("Hiçbir ücret alınmadı.", "Nothing has been charged.")
		case p.store.checkout == CheckoutOpen:
			state = p.t("Ödemeniz bekleniyor.", "Waiting for your payment.")
			next = p.t("Hiçbir ücret alınmadı. Kartınız reddedildiyse ya da geri döndüyseniz aynı ödeme sayfasından devam edin; sayfa "+moment(o.Expires)+" tarihine kadar açık kalır.",
				"Nothing has been charged. If your card was declined or you went back, continue on the same payment page; it stays open until "+moment(o.Expires)+".")
			after = p.continueForm(o.LicenseID)
		case p.store.checkout == CheckoutNotStarted:
			state = p.t("Bu satın alma henüz ödenmedi.", "This purchase has not been paid yet.")
			next = p.t("Hiçbir ücret alınmadı. Hazır olduğunuzda ödemeye geçin.", "Nothing has been charged. Continue to payment when you are ready.")
			after = p.continueForm(o.LicenseID)
		case p.store.checkout == CheckoutProcessing:
			state = p.t("Ödemeniz doğrulanıyor.", "Your payment is being confirmed.")
			next = p.t("Ödeme sağlayıcısı ödemenizi aldı ve doğruluyor; sizin bir şey yapmanız gerekmiyor. Doğrulandığında lisansınız uzar; tekrar bakmak için bu sayfayı yenileyin.",
				"The payment provider has your payment and is confirming it; you do not need to do anything. Your license is extended when it is confirmed; reload this page to check again.")
		default: // CheckoutUnknown
			if p.store.looking {
				// The operator already has the matter (an open "unconfirmed" entry): reloading does not
				// help, and the member has nothing to do (second fix round after the review, 6).
				state = p.t("Bu ödemeyi inceliyoruz.", "We are looking into this payment.")
				next = p.t("Ödemeyi ödeme sağlayıcısıyla doğrulayamadık ve inceliyoruz; sizin bir şey yapmanız gerekmiyor. Ödeme yaptıysanız yeniden ödemeyin: doğrulandığında lisansınız uzar. Ödeme yapmadıysanız hiçbir ücret alınmadı.",
					"We could not confirm it with the payment provider and are looking into it; you do not need to do anything. If you paid, do not pay again: your license is extended once it is confirmed. If you did not pay, nothing has been charged.")
				break
			}
			state = p.t("Bu ödemeyi şu anda kontrol edemedik.", "We could not check this payment just now.")
			next = p.t("Ödeme yaptıysanız, ödeme sağlayıcısı onayladığında lisansınız uzar; yeniden ödemeyin. Ödeme yapmadıysanız hiçbir ücret alınmadı. Birkaç dakika sonra bu sayfayı yenileyin.",
				"If you paid, your license is extended once the payment provider confirms it; do not pay again. If you did not pay, nothing has been charged. Reload this page in a few minutes.")
		}
	case OrderPaid:
		state = p.t("Ödendi.", "Paid.")
		// What this payment covers is its term, in the row above; the sentence is the LICENCE's
		// real state (third fix round after the review, 3): its own end while it runs (a renewal
		// bought or a gift lies beyond this order's end), or that it has ended -- and then no
		// "new date" for the server.
		for _, l := range p.licenses {
			if l.ID != o.LicenseID || !l.Expires.Valid {
				continue
			}
			switch end := l.Expires.Int64; {
			case p.store.revoked[l.ID]:
				next = p.revokedState() // the licence card's own sentence (fourth fix round, 3b)
			case end <= p.now:
				next = p.t("Lisansınız "+day(end)+" tarihinde sona erdi. ", "Your license ended on "+day(end)+". ") + p.lapsedState()
			case frozen:
				next = p.t("Lisansınız "+day(end)+" tarihine kadar geçerli.", "Your license runs until "+day(end)+".")
			default:
				next = p.t("Lisansınız "+day(end)+" tarihine kadar geçerli. Sunucunuz yeni tarihi bir sonraki lisans kontrolünde alır.",
					"Your license runs until "+day(end)+". Your server receives the new date at its next license check.")
			}
		}
		if next == "" && o.GrantedFrom != 0 {
			// The licence was removed (fourth fix round, 3a): what this payment covered, as the
			// refunded page says what happened to its own time.
			next = p.t("Bu ödeme "+day(o.GrantedFrom)+" – "+day(o.GrantedTo)+" dönemini karşıladı.",
				"This payment covered its term, "+day(o.GrantedFrom)+" – "+day(o.GrantedTo)+".")
		}
		if p.store.termMoved {
			next = strings.TrimSpace(next + " " + p.t("Bu lisanstaki önceki bir ödeme geri alındığı için bu ödemenin süresi öne çekildi.",
				"This payment's term was moved earlier because an earlier payment on this license was reversed."))
		}
	case OrderFailed:
		state = p.t("Ödeme gerçekleşmedi.", "The payment did not go through.")
		next = p.t("Hiçbir ücret alınmadı. Lisanslarınızdan yeniden deneyebilirsiniz.", "Nothing was charged. You can try again from your licenses.")
		if frozen {
			next = p.t("Hiçbir ücret alınmadı.", "Nothing was charged.")
		}
	case OrderExpired:
		state = p.t("Bu satın alma ödenmedi.", "This purchase was not paid.")
		next = p.t("Hiçbir ücret alınmadı. Ödeme sayfası kapandı; yeniden başlayabilirsiniz.", "Nothing was charged. Its payment page has closed; you can start again.")
		if frozen {
			// Its checkout is ended when the member is frozen (sixth round, 6b); nothing starts again
			// while frozen.
			next = p.t("Hiçbir ücret alınmadı. Ödeme sayfası kapandı.", "Nothing was charged. Its payment page has closed.")
		} else if o.ProviderRef == "" {
			// It never had a payment page (second fix round after the review, 6).
			next = p.t("Hiçbir ücret alınmadı. Yeniden başlayabilirsiniz.", "Nothing was charged. You can start again.")
		}
		for _, l := range p.licenses {
			if l.ID == o.LicenseID && !p.store.revoked[l.ID] {
				after = `<p><a href="?action=buy&amp;id=` + htmlEscape(l.ID) + `&amp;lang=` + htmlEscape(p.lang) + `">` + p.t("Yeniden başla", "Start again") + `</a></p>` + "\n"
			}
		}
	case OrderMismatch:
		state, next = p.mismatchText()
	case OrderRefunded:
		if p.store.lateWin {
			// The bank's dispute was won or withdrawn after the loss took the payment back (seventh
			// round, 1): the money came back, the time it bought is not restored by itself.
			state = p.t("Bankanızdaki itiraz, ödeme geri alındıktan sonra bizim lehimize sonuçlandı.", "The bank's dispute ended in our favour after the payment had been taken back.")
			if p.store.lateOpen {
				next = p.t("Bu ödemenin aldığı süre henüz lisansınızda değil. İnceliyoruz; websitesinin Destek bölümündeki iletişim yolundan bize yazabilirsiniz.",
					"The time this payment bought is not on your license yet. We are looking into it; you can write to us through the contact route in the website's Support section.")
				after = `<p><a href="/#destek">` + p.t("Destek", "Support") + `</a></p>` + "\n"
				break
			}
			for _, l := range p.licenses {
				if l.ID != o.LicenseID || !l.Expires.Valid {
					continue
				}
				switch end := l.Expires.Int64; {
				case p.store.revoked[l.ID]:
					next = p.t("Lisans sona erdi.", "The license has ended.")
				case end <= p.now:
					next = p.t("Lisansınız "+day(end)+" tarihinde sona erdi. ", "Your license ended on "+day(end)+". ") + p.lapsedState()
				default:
					next = p.t("Lisansınız "+day(end)+" tarihine kadar geçerli.", "Your license runs until "+day(end)+".")
				}
			}
			break
		}
		state = p.t("Ödeme geri alındı.", "The payment was reversed.")
		// What really happened to ITS time, then the licence's state as it is now (S2 third look, F7;
		// third fix round after the review, 2): what this payment's going back took is said first,
		// so an order that took nothing is never told "the time it bought was taken back" because a
		// LATER payment ended the licence, and a past end is never named as if it were running.
		if o.GrantedFrom == 0 {
			next = p.t("Ödeme size geri döndü; lisansınızda hiçbir şey değişmedi.", "The payment went back to you; nothing changed on your license.")
			break
		}
		var end int64
		found := false
		for _, l := range p.licenses {
			if l.ID == o.LicenseID && l.Expires.Valid {
				end, found = l.Expires.Int64, true
			}
		}
		ended := p.store.revoked[o.LicenseID] || end <= p.now
		var took, tookTR string
		switch {
		// A later paid year stood (second fix round after the review, 2): only the part of this
		// payment's term not used yet went back with it.
		case p.store.takenKnown && p.store.takenBack == 0:
			took, tookTR = "The payment went back to you. The time it paid for had already been used, so nothing was taken back",
				"Ödeme size geri döndü. Ödediği süre zaten kullanılmıştı, bu yüzden hiçbir süre geri alınmadı"
		case p.store.takenKnown && p.store.takenBack < o.GrantedTo-o.GrantedFrom:
			took, tookTR = "The payment went back to you and the part of its time not used yet was taken back",
				"Ödeme size geri döndü ve süresinin henüz kullanılmamış kısmı geri alındı"
		default:
			took, tookTR = "The payment went back to you and the time it bought was taken back",
				"Ödeme size geri döndü ve aldığı süre geri alındı"
		}
		switch {
		case !found: // the licence was removed: only what happened to this payment's time
			next = p.t(tookTR+".", took+".")
		case p.store.revoked[o.LicenseID]:
			next = p.t(tookTR+"; lisans sona erdi.", took+"; the license has ended.")
		case ended:
			// Then the licence card's own sentence for an ended licence (fourth fix round, 3b).
			next = p.t(tookTR+"; lisansınız "+day(end)+" tarihinde sona erdi. ", took+"; your license ended on "+day(end)+". ") + p.lapsedState()
		case p.store.takenKnown && p.store.takenBack == 0:
			next = p.t(tookTR+"; lisansınız "+day(end)+" tarihine kadar geçerli.", took+"; your license runs until "+day(end)+".")
		default:
			next = p.t(tookTR+"; lisansınız artık "+day(end)+" tarihine kadar geçerli.", took+"; your license now runs until "+day(end)+".")
		}
	}
	b.WriteString(`<p class="member-notice" role="status"><strong>` + state + `</strong> ` + htmlEscape(next) + `</p>` + "\n")
	if p.store.frozen() {
		b.WriteString(p.frozenNotice())
		after = "" // no payment is started or continued while frozen
	}
	b.WriteString(after)
	b.WriteString(`<a href="/account/">` + p.t("Lisanslarıma dön", "Back to licenses") + `</a>` + "\n")
}

// lapsedState and revokedState are the licence card's own sentences for a licence that ended
// (what stays running, what the member can do) and for one ended because a payment was
// reversed; an order's page says the same in those states (fourth fix round, 3b), so the two
// places agree.
func (p *page) lapsedState() string {
	if p.store.frozen() {
		// Nothing can be bought while frozen (sixth round, 3).
		return p.t("O sunucudaki panel kapalı kalır; hesabınız donukken satın alma ya da yenileme yapılamaz. Sunucu, siteler, e-posta ve DNS çalışmaya devam eder.",
			"The panel on that server stays closed; nothing can be bought or renewed while your account is frozen. The server and its sites, mail and DNS keep running.")
	}
	return p.t("O sunucudaki panel, yeni bir yıl alana kadar kapalı kalır; sunucu, siteler, e-posta ve DNS çalışmaya devam eder.",
		"The panel on that server stays closed until you buy a new year; the server and its sites, mail and DNS keep running.")
}

func (p *page) revokedState() string {
	return p.t("Bu lisansın ödemesi geri alındı; lisans sona erdi.", "This license's payment was reversed; the license has ended.")
}

// continueForm is "Continue to payment" for a licence's open order: the buy action returns the
// order's own checkout while it is open, so no second checkout is made for one order.
func (p *page) continueForm(licenseID string) string {
	var b strings.Builder
	p.formStart(&b, "buy")
	b.WriteString(`<input type="hidden" name="id" value="` + htmlEscape(licenseID) + `"><button type="submit">` + p.t("Ödemeye geç", "Continue to payment") + `</button></form>` + "\n")
	return b.String()
}

// payments is the member's list of orders on the home page: what was paid, when, for which
// licence and term, and a receipt for each payment; an order not paid yet links to its page
// (which says what its checkout is). Orders that closed unpaid are not listed (nothing was charged).
func (p *page) payments(b *strings.Builder) {
	if p.store == nil {
		return
	}
	var rows []Order
	for _, o := range p.store.orders {
		if o.State != OrderExpired && o.State != OrderFailed {
			rows = append(rows, o)
		}
	}
	if len(rows) == 0 {
		return
	}
	b.WriteString(`<section class="member-payments" aria-labelledby="payments"><h2 id="payments">` + p.t("Ödemeleriniz", "Your payments") + `</h2><ul>`)
	for _, o := range rows {
		b.WriteString(`<li>` + htmlEscape(money(o.AmountMinor, o.Currency)) + ` · ` + p.t("lisans", "license") + ` <code>…` + htmlEscape(o.LicenseID[len(o.LicenseID)-8:]) + `</code> · `)
		switch o.State {
		case OrderPaid:
			b.WriteString(p.t("ödendi ", "paid ") + day(p.store.paidAt[o.ID]) + ` · ` + day(o.GrantedFrom) + ` – ` + day(o.GrantedTo) +
				` · <a href="?action=receipt&amp;id=` + htmlEscape(o.ID) + `&amp;lang=` + htmlEscape(p.lang) + `">` + p.t("Makbuz", "Receipt") + `</a>`)
		case OrderRefunded:
			b.WriteString(p.t("ödeme geri alındı", "payment reversed"))
			if p.store.paidAt[o.ID] != 0 {
				b.WriteString(` · <a href="?action=receipt&amp;id=` + htmlEscape(o.ID) + `&amp;lang=` + htmlEscape(p.lang) + `">` + p.t("Makbuz", "Receipt") + `</a>`)
			}
		case OrderMismatch:
			b.WriteString(p.t("inceliyoruz; size e-postayla yazacağız", "we are looking into it and will write to you by email"))
		default:
			// The list does not ask the provider, so it says only what is true in every open state
			// (second fix round after the review, 1): a member who paid and never loaded the return
			// page is not told "not paid". The order's page asks the provider and says which it is.
			b.WriteString(`<a href="?action=order&amp;id=` + htmlEscape(o.ID) + `&amp;lang=` + htmlEscape(p.lang) + `">` + p.t("henüz onaylanmadı", "not confirmed yet") + `</a>`)
		}
		if !o.Live {
			b.WriteString(` (` + p.t("deneme kipi", "test mode") + `)`)
		}
		b.WriteString(`</li>`)
	}
	b.WriteString(`</ul></section>` + "\n")
}

// receiptPage shows what was paid, when, for which licence and term. It is not a tax
// invoice, and says so.
func (p *page) receiptPage(b *strings.Builder) {
	o := p.store.receipt
	b.WriteString(`<dl><dt>` + p.t("Sipariş", "Order") + `</dt><dd><code>` + htmlEscape(o.ID) + `</code></dd>`)
	b.WriteString(`<dt>` + p.t("Ödeme tarihi (UTC)", "Paid on (UTC)") + `</dt><dd>` + day(p.store.paidAt[o.ID]) + `</dd>`)
	b.WriteString(`<dt>` + p.t("Tutar", "Amount") + `</dt><dd>` + htmlEscape(money(o.AmountMinor, o.Currency)) + `</dd>`)
	b.WriteString(`<dt>` + p.t("Lisans", "License") + `</dt><dd><code>…` + htmlEscape(o.LicenseID[len(o.LicenseID)-8:]) + `</code></dd>`)
	what := p.t("İlk yıl", "First year")
	if o.Kind == KindRenewal {
		what = p.t("Yenileme", "Renewal")
	}
	b.WriteString(`<dt>` + p.t("Ne için", "For") + `</dt><dd>` + what)
	if o.GrantedFrom != 0 {
		b.WriteString(`, ` + day(o.GrantedFrom) + ` – ` + day(o.GrantedTo))
	}
	b.WriteString(`</dd>`)
	if o.State == OrderRefunded {
		b.WriteString(`<dt>` + p.t("Durum", "Status") + `</dt><dd>` + p.t("Ödeme geri alındı", "Payment reversed") + `</dd>`)
	}
	b.WriteString(`</dl>` + "\n")
	if !o.Live {
		b.WriteString(`<p>` + p.t("Deneme kipi: gerçek para alınmadı.", "Test mode: no real money was taken.") + `</p>`)
	}
	b.WriteString(`<p class="member-notice" role="note">` + p.t("Bu makbuz bir vergi faturası değildir.", "This receipt is not a tax invoice.") + `</p>` + "\n")
	b.WriteString(`<a href="/account/">` + p.t("Lisanslarıma dön", "Back to licenses") + `</a>` + "\n")
}

// openOrder says whether a licence has an unpaid order (nil-safe: no store, no orders).
func (s *storePage) openOrder(licenseID string) bool {
	if s == nil {
		return false
	}
	for _, o := range s.orders {
		if o.LicenseID == licenseID && (o.State == OrderCreated || o.State == OrderPending) {
			return true
		}
	}
	return false
}

// mismatchText says, for each cause, what is true about an order that did not become paid
// normally -- and that the payment went back once that is settled (S2 review 2, N8).
func (p *page) mismatchText() (string, string) {
	// "We will write to you" only while the matter is open for the operator (S2 third look, F7).
	contact := ""
	if p.store.causeOpen {
		contact = p.t("Size e-postayla yazacağız; sizin bir şey yapmanız gerekmiyor.", "We will write to you by email; you do not need to do anything.")
	}
	if p.store.settled {
		return p.t("Ödeme size geri döndü.", "The payment went back to you."), p.t("Lisansınızda hiçbir şey değişmedi.", "Nothing changed on your license.")
	}
	switch {
	case p.store.causeKind == AttentionNotGranted && p.store.causeDetail == NotGrantedRemoved:
		return p.t("Ödemeniz ulaştı, ancak ilgili lisans artık yok; bu yüzden yıl eklenemedi.", "Your payment arrived, but the license it was for no longer exists, so no year could be added."), contact
	case p.store.causeKind == AttentionNotGranted && p.store.causeDetail == NotGrantedRevoked:
		return p.t("Ödemeniz ulaştı, ancak ilgili lisans sona ermişti; bu yüzden yıl eklenemedi.", "Your payment arrived, but the license it was for had ended, so no year could be added."), contact
	case p.store.causeKind == AttentionNotGranted && p.store.causeDetail == NotGrantedUnflagged:
		return p.t("Ödemeniz ulaştı, ancak bu hesap artık deneme kipinde satın almıyor; bu yüzden yıl eklenemedi.", "Your payment arrived, but this account no longer buys in test mode, so no year could be added."), contact
	}
	return p.t("Bu ödemeyi siparişle eşleştiremedik.", "We could not match this payment to the order."),
		strings.TrimSpace(p.t("Lisansınızda hiçbir şey değişmedi. ", "Nothing changed on your license. ") + contact)
}

// trialNote is the buy page's trial sentence, only for an account that can still have the
// trial (S2 third look, F7).
func (p *page) trialNote() string {
	if p.store.trialUsed {
		return ""
	}
	return p.t("İlk seferde 30 günlük ücretsiz deneme kullanılabilir.", "A free 30-day trial is available the first time.")
}
