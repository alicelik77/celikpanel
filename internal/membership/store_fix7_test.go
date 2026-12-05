package membership

// The seventh round, after the second review of the sixth. The owner's rule in one line: when the
// money comes the system works, when the money goes back it stops, and the operator can always step
// in. Each test fails without its fix.

import (
	"net/http"
	"strings"
	"testing"
)

// lateWinMatters counts an order's late_win matters, open or closed.
func lateWinMatters(t *testing.T, s *Service, orderID string) int {
	t.Helper()
	var n int
	if err := s.DB().QueryRow("SELECT COUNT(*) FROM store_attention WHERE order_id=? AND kind=?", orderID, AttentionLateWin).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// lateWinPage is what the member's order page says of a dispute won after the loss, EN and TR.
var lateWinPage = map[string]struct{ state, open string }{
	"en": {"The bank's dispute ended in our favour after the payment had been taken back.",
		"The time this payment bought is not on your license yet. We are looking into it; you can write to us through the contact route in the website's Support section."},
	"tr": {"Bankanızdaki itiraz, ödeme geri alındıktan sonra bizim lehimize sonuçlandı.",
		"Bu ödemenin aldığı süre henüz lisansınızda değil. İnceliyoruz; websitesinin Destek bölümündeki iletişim yolundan bize yazabilirsiniz."},
}

// openThenLost opens the payment's dispute and loses it (auto: frozen, the payment reversed).
func (site *fifthSite) openThenLost(t *testing.T, prefix string) {
	t.Helper()
	site.dispute(t, prefix+"_open", "charge.dispute.created", disputeObject(t, "dispute-list-open.json", site.session, func(map[string]any) {}))
	site.dispute(t, prefix+"_lost", "charge.dispute.closed", disputeObject(t, "dispute-list-lost.json", site.session, func(map[string]any) {}))
}

// wonList sets the payment's dispute as won at the fake provider, without a notification.
func (site *fifthSite) wonList(t *testing.T) map[string]any {
	t.Helper()
	won := disputeObject(t, "dispute-list-lost.json", site.session, func(o map[string]any) { o["status"] = "won" })
	site.stripe.mu.Lock()
	site.stripe.sessions[site.session].disputeList = disputeList(t, won)
	site.stripe.mu.Unlock()
	return won
}

// afterTheLateWin: lifted; the order still refunded and its term still taken back; one late_win
// matter with the order, what was taken, the licence's end and the operator's commands; the freeze's
// matter does not say "the licences are as they were".
func (site *fifthSite) afterTheLateWin(t *testing.T, previous int64) {
	t.Helper()
	if by := site.frozenBy(t); by != "" {
		t.Fatalf("a dispute won after the loss: still frozen by %q", by)
	}
	if got := must(site.s.GetOrder(site.order.ID)); got.State != OrderRefunded || site.expires() != previous {
		t.Fatalf("the term was restored by itself: order %s, the licence ends %d, want %d", got.State, site.expires(), previous)
	}
	if n := lateWinMatters(t, site.s, site.order.ID); n != 1 {
		t.Fatalf("%d late_win matters", n)
	}
	matters := openMatters(t, site.s, site.order.ID)
	late := matters[AttentionLateWin]
	for _, want := range []string{"the money came back after a loss", "its whole term (", "the term taken back is NOT restored by itself", "the licence " + site.licence.ID + " ",
		"membership extend -operator NAME -licence ID -days N -reason TEXT", "membership reinstate -operator NAME -licence ID -reason TEXT", "refund the payment in the provider's Dashboard"} {
		if !strings.Contains(late, want) {
			t.Fatalf("the late_win matter lacks %q: %q", want, late)
		}
	}
	if frozen := matters[AttentionFrozen]; strings.Contains(frozen, "the licences are as they were") || !strings.Contains(frozen, "but after a loss") {
		t.Fatalf("the freeze's matter at the lift: %q", frozen)
	}
}

// 1. A dispute won after it was lost (Stripe: "in rare cases the status can change from lost to won
// ... returns the funds to your balance"): the freeze is lifted (the money came back), the term the
// loss took back is NOT restored by itself, one late_win matter says what the operator can do, the
// freeze's matter does not say "the licences are as they were", and the member's order page says
// what is true. In ask, the proposal says so and apply opens the same matter. Before the fix the lift
// said "the licences are as they were", no matter opened and the page said "The payment was reversed".
func TestADisputeWonAfterItWasLost(t *testing.T) {
	t.Run("auto", func(t *testing.T) {
		site := newFifthSite(t)
		previous := site.order.PreviousExpires
		site.openThenLost(t, "evt_fix7_late")
		f := must(site.s.MemberFreeze(site.member))
		if f == nil || !strings.Contains(f.Line(), "lifted by itself only if the lost dispute is later won or withdrawn") ||
			!strings.Contains(openMatters(t, site.s, site.order.ID)[AttentionFrozen], "is lifted by itself only if the dispute is later won or withdrawn") {
			t.Fatalf("the lost freeze's words: %+v %q", f, openMatters(t, site.s, site.order.ID))
		}
		won := site.wonList(t)
		site.dispute(t, "evt_fix7_late_won", "charge.dispute.closed", won)
		site.afterTheLateWin(t, previous)
		site.dispute(t, "evt_fix7_late_won_again", "charge.dispute.updated", won)
		if n := lateWinMatters(t, site.s, site.order.ID); n != 1 {
			t.Fatalf("a repeated notification: %d late_win matters", n)
		}
		for lang, w := range lateWinPage {
			_, _, order := site.page(http.MethodGet, "action=order&id="+site.order.ID+"&lang="+lang, nil)
			if !strings.Contains(order, w.state) || !strings.Contains(order, htmlEscape(w.open)) || strings.Contains(order, "The payment was reversed.") || strings.Contains(order, "Ödeme geri alındı.") {
				t.Fatalf("%s: the order page of a dispute won after the loss:\n%s", lang, order)
			}
		}
		if _, err := site.s.Attend("operator:test", site.order.ID, AttentionLateWin, "extended by hand"); err != nil {
			t.Fatal(err)
		}
		if _, _, order := site.page(http.MethodGet, "action=order&id="+site.order.ID+"&lang=en", nil); !strings.Contains(order, lateWinPage["en"].state) || strings.Contains(order, "not on your license yet") {
			t.Fatalf("the order page after the operator attended:\n%s", order)
		}
	})
	t.Run("ask", func(t *testing.T) {
		site := newFifthSite(t)
		previous := site.order.PreviousExpires
		if err := site.s.SetDisputeMode("operator:test", DisputeModeAsk, "decide by hand"); err != nil {
			t.Fatal(err)
		}
		site.dispute(t, "evt_fix7_ask_open", "charge.dispute.created", disputeObject(t, "dispute-list-open.json", site.session, func(map[string]any) {}))
		if _, err := site.apply(t); err != nil {
			t.Fatal(err)
		}
		site.dispute(t, "evt_fix7_ask_lost", "charge.dispute.closed", disputeObject(t, "dispute-list-lost.json", site.session, func(map[string]any) {}))
		if _, err := site.apply(t); err != nil {
			t.Fatal(err)
		}
		site.dispute(t, "evt_fix7_ask_won", "charge.dispute.closed", site.wonList(t))
		proposal := openMatters(t, site.s, site.order.ID)[AttentionProposal]
		if site.frozenBy(t) != "system" || lateWinMatters(t, site.s, site.order.ID) != 0 ||
			!strings.HasPrefix(proposal, "proposed: lift the freeze (the dispute was won after a loss); the term taken back stays taken back -- membership apply") {
			t.Fatalf("ask: a dispute won after the loss: frozen by %q, the proposal %q", site.frozenBy(t), proposal)
		}
		if _, _, order := site.page(http.MethodGet, "action=order&id="+site.order.ID+"&lang=en", nil); !strings.Contains(order, htmlEscape(lateWinPage["en"].open)) {
			t.Fatalf("ask: the order page while the proposal is open:\n%s", order)
		}
		if words, err := site.apply(t); err != nil || !strings.HasPrefix(words, "lift the freeze (the dispute was won after a loss)") {
			t.Fatalf("apply: %q %v", words, err)
		}
		site.afterTheLateWin(t, previous)
	})
}

// 2. A dispute the store knows open that the provider no longer lists is noticed also when the fact
// lists another dispute beside it: the store knows A open, the provider lists only B (won) -- an
// unexpected state (the "unconfirmed" matter, asked about daily), the member stays frozen, nothing is
// lifted and B is not recorded. Before the fix only a fact with no dispute at all was refused, and
// B's win lifted the freeze while A was still open.
func TestAKnownOpenDisputeMissingBesideAnotherIsNoticed(t *testing.T) {
	const other = "du_7Seventh0ther0Dispute0Id0"
	site := newFifthSite(t)
	site.dispute(t, "evt_fix7_missing_open", "charge.dispute.created", openDispute(t, site.session, "needs_response", ""))
	if site.frozenBy(t) != "system" {
		t.Fatal("not frozen")
	}
	won := disputeObject(t, "dispute-list-lost.json", site.session, func(o map[string]any) { o["id"], o["status"] = other, "won" })
	site.dispute(t, "evt_fix7_missing_won", "charge.dispute.closed", won)
	var recorded int
	if err := site.s.DB().QueryRow("SELECT COUNT(*) FROM store_disputes WHERE dispute_id=?", other).Scan(&recorded); err != nil {
		t.Fatal(err)
	}
	if by := site.frozenBy(t); by != "system" || recorded != 0 || openMatters(t, site.s, site.order.ID)[AttentionUnconfirmed] == "" {
		t.Fatalf("the known dispute not listed beside another: frozen by %q, recorded %d, %q", by, recorded, openMatters(t, site.s, site.order.ID))
	}
	if !site.s.dueOrdersHas(t, site.order.ID) {
		// Asked about daily: the unconfirmed matter (the order's last check is a day old by then).
		site.at(site.s.Now() + 2*86400)
		if !site.s.dueOrdersHas(t, site.order.ID) {
			t.Fatal("the order is not asked about daily")
		}
	}
}

// 3. In "ask", only the operator's `attend` keeps a plan from being proposed again: a proposal the
// system withdrew ("moved on") does not suppress the same plan when it comes back -- it is proposed
// again; an attended one does (as in the sixth round). Before the fix the withdrawn proposal
// suppressed it, so the member was neither frozen nor proposed for freezing.
func TestOnlyAttendKeepsAPlanFromBeingProposedAgain(t *testing.T) {
	site := newFifthSite(t)
	if err := site.s.SetDisputeMode("operator:test", DisputeModeAsk, "decide by hand"); err != nil {
		t.Fatal(err)
	}
	proposal := func() string { t.Helper(); return openMatters(t, site.s, site.order.ID)[AttentionProposal] }
	open := openDispute(t, site.session, "needs_response", "")
	site.dispute(t, "evt_fix7_again_open", "charge.dispute.created", open)
	if !strings.HasPrefix(proposal(), "proposed: freeze this member") {
		t.Fatalf("the first proposal: %q", proposal())
	}
	// The provider shows the dispute closed in our favour: nothing to propose, withdrawn by the system.
	site.dispute(t, "evt_fix7_again_won", "charge.dispute.closed", disputeObject(t, "dispute-list-lost.json", site.session, func(o map[string]any) { o["status"] = "won" }))
	if p := proposal(); p != "" || auditCount(t, site.s, site.order.ID, "proposal_withdrawn") != 1 {
		t.Fatalf("not withdrawn: %q", p)
	}
	// The same plan comes back (the same dispute open again): proposed again.
	site.dispute(t, "evt_fix7_again_reopened", "charge.dispute.updated", openDispute(t, site.session, "under_review", ""))
	if !strings.HasPrefix(proposal(), "proposed: freeze this member") {
		t.Fatalf("the same plan after the system withdrew it: %q", proposal())
	}
	// Attended: the same plan is not proposed again.
	if _, err := site.s.Attend("operator:test", site.order.ID, AttentionProposal, "leave it"); err != nil {
		t.Fatal(err)
	}
	proposed := auditCount(t, site.s, site.order.ID, "proposed")
	site.daily(t)
	if p := proposal(); p != "" || auditCount(t, site.s, site.order.ID, "proposed") != proposed {
		t.Fatalf("an attended plan was proposed again: %q", p)
	}
}

// 4a. The operator's unfreeze never holds an inquiry, also one an earlier head of this branch wrote
// into the freeze's list (its status is read at the unfreeze): once that inquiry becomes a real
// dispute under the same id, it freezes. Before the fix the inquiry's id was held and the member was
// never frozen for it.
func TestAnUnfreezeNeverHoldsAnInquiryFromAnEarlierHead(t *testing.T) {
	site := newFifthSite(t)
	site.dispute(t, "evt_fix7_hold_open", "charge.dispute.created", openDispute(t, site.session, "needs_response", ""))
	site.dispute(t, "evt_fix7_hold_inquiry", "charge.dispute.updated", openDispute(t, site.session, "needs_response", ""), openDispute(t, site.session, "warning_needs_response", sixthInquiry))
	f := must(site.s.MemberFreeze(site.member))
	if f == nil {
		t.Fatal("not frozen")
	}
	// What an earlier head wrote: the inquiry among the disputes the freeze answers.
	if _, err := site.s.DB().Exec("INSERT INTO store_freeze_disputes(freeze_id,provider,dispute_id) VALUES(?,?,?) ON CONFLICT DO NOTHING", f.ID, "stripe", sixthInquiry); err != nil {
		t.Fatal(err)
	}
	if err := site.s.Unfreeze("operator:test", "spoke with the customer", site.member); err != nil {
		t.Fatal(err)
	}
	var held int
	if err := site.s.DB().QueryRow("SELECT COUNT(*) FROM store_freeze_holds WHERE dispute_id=?", sixthInquiry).Scan(&held); err != nil || held != 0 {
		t.Fatalf("the inquiry is held: %d %v", held, err)
	}
	site.dispute(t, "evt_fix7_hold_real", "charge.dispute.updated", openDispute(t, site.session, "needs_response", ""), openDispute(t, site.session, "needs_response", sixthInquiry))
	if by := site.frozenBy(t); by != "system" {
		t.Fatalf("the inquiry became a dispute after the unfreeze: frozen by %q", by)
	}
}

// 4d. The appeal statuses (Stripe: appeal_needs_response, appeal_under_review) are open disputes:
// first seen, they freeze (Go: freezes); while one is open, another order's won dispute does not
// lift the freeze (SQL: freezingOpen); it is lifted when the appeal is won.
func TestTheAppealStatusesFreezeAndKeepAFreeze(t *testing.T) {
	for _, status := range []string{"appeal_needs_response", "appeal_under_review"} {
		t.Run(status, func(t *testing.T) {
			if !freezes(status) {
				t.Fatalf("freezes(%q) is false", status)
			}
			site := newFifthSite(t)
			session2, _ := site.paidThroughThePage()
			site.dispute(t, "evt_fix7_appeal_seen", "charge.dispute.updated", openDispute(t, site.session, status, ""))
			if f := must(site.s.MemberFreeze(site.member)); f == nil || f.ByOperator || f.Open != 1 {
				t.Fatalf("an appeal first seen: %+v", f)
			}
			won := func(session, id string) map[string]any {
				return disputeObject(t, "dispute-list-lost.json", session, func(o map[string]any) {
					o["status"] = "won"
					if id != "" {
						o["id"] = id
					}
				})
			}
			site.disputeOn(t, session2, "evt_fix7_appeal_other_open", "charge.dispute.created", openDispute(t, session2, "needs_response", sixthOther))
			site.disputeOn(t, session2, "evt_fix7_appeal_other_won", "charge.dispute.closed", won(session2, sixthOther))
			if by := site.frozenBy(t); by != "system" {
				t.Fatalf("another order's dispute won while the appeal is open: frozen by %q", by)
			}
			site.dispute(t, "evt_fix7_appeal_won", "charge.dispute.closed", won(site.session, ""))
			if by := site.frozenBy(t); by != "" {
				t.Fatalf("the appeal won: frozen by %q", by)
			}
		})
	}
}

// 4b, 4c. A frozen member's page: a licence that awaits its payment says what it said before the
// freeze and that nothing can be bought while frozen (not "Ended on" its creation day, not "cannot be
// used for now"); the buttons a frozen member cannot use -- Create licence, Change server / IP,
// Replace key, Buy, Renew -- are left out and the frozen notice says so, EN and TR. Before the fix the
// awaiting licence read "Ended on ..." and Create, Change server and Replace key were offered.
func TestAFrozenMembersPageOffersNothingItRefuses(t *testing.T) {
	site := newFifthSite(t)
	site.at(site.s.Now() + 60) // not the same click as the site's own licences
	awaiting, trial, err := site.s.IssueCharged(site.member, ChargingTest)
	if err == nil && trial { // the account's trial first; the next licence awaits its payment
		site.at(site.s.Now() + 60)
		awaiting, trial, err = site.s.IssueCharged(site.member, ChargingTest)
	}
	if err != nil || trial || awaiting.ID == "" || !must(site.s.AwaitingPayment(awaiting.ID)) {
		t.Fatalf("no licence awaiting its payment: %v %v", err, trial)
	}
	site.dispute(t, "evt_fix7_page_open", "charge.dispute.created", openDispute(t, site.session, "needs_response", ""))
	for lang, w := range map[string]struct{ awaiting, notice string }{
		"en": {"Awaiting payment: this license can be used once its first year is paid. Nothing can be bought while your account is frozen.",
			"While it is frozen, your licenses cannot be used: the panel on their servers stays closed; nothing can be bought or renewed, and no license can be created, released from its server or given a new key."},
		"tr": {"Ödeme bekleniyor: bu lisans ilk yılı ödendiğinde kullanılabilir. Hesabınız donukken satın alma yapılamaz.",
			"Hesap donukken lisanslarınız kullanılamaz: sunucularındaki panel kapalı kalır; satın alma ya da yenileme yapılamaz, lisans oluşturulamaz, sunucusundan ayrılamaz ve anahtarı değiştirilemez."},
	} {
		_, _, home := site.page(http.MethodGet, "lang="+lang, nil)
		if !strings.Contains(home, w.awaiting) || !strings.Contains(home, w.notice) {
			t.Fatalf("%s: a frozen member's home page:\n%s", lang, home)
		}
		for _, offered := range []string{"action=issue", "action=release", "action=rotate", "action=buy", "action=renew", "Ended on " + day(site.s.Now()), day(site.s.Now()) + " tarihinde sona erdi"} {
			if strings.Contains(home, offered) {
				t.Fatalf("%s: a frozen member's home page offers %q:\n%s", lang, offered, home)
			}
		}
	}
}

// 1. A lost notification of the late win is still learnt: the order whose dispute the store knows as
// lost, on a frozen member, stays in the daily question while the freeze is open. Before the fix a
// refunded order with a lost dispute was never asked about again, and the member stayed frozen.
func TestADisputeWonAfterALossIsLearntDaily(t *testing.T) {
	site := newFifthSite(t)
	previous := site.order.PreviousExpires
	site.openThenLost(t, "evt_fix7_daily")
	site.wonList(t) // no notification
	site.daily(t)
	site.afterTheLateWin(t, previous)
	site.at(site.s.Now() + 2*86400)
	if site.s.dueOrdersHas(t, site.order.ID) {
		t.Fatal("still asked about after the freeze was lifted")
	}
}
