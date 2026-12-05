package membership

// The sixth round, after the review of the fifth: the owner's rule -- "when the money comes the
// system works, when the money goes back it stops, and the operator can always step in" -- made
// exact where the review found it was not. Each test fails without its fix.

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/payment"
)

// disputeOn sets a session's dispute list at the fake provider and sends the dispute's event (the
// fifth round's site.dispute, for any session of the site).
func (site *fifthSite) disputeOn(t *testing.T, session, eventID, kind string, objects ...map[string]any) {
	t.Helper()
	site.stripe.mu.Lock()
	site.stripe.sessions[session].disputed, site.stripe.sessions[session].disputeList = true, disputeList(t, objects...)
	site.stripe.mu.Unlock()
	if status, body := site.event(trialDisputeEvent(t, eventID, kind, disputeList(t, objects[0])), site.webhook); status != 200 {
		t.Fatalf("%s: %d %s", kind, status, body)
	}
}

// openDispute is the trial's open dispute of a session, with its status (and id, when given).
func openDispute(t *testing.T, session, status, id string) map[string]any {
	t.Helper()
	return disputeObject(t, "dispute-list-open.json", session, func(o map[string]any) {
		o["status"] = status
		if id != "" {
			o["id"] = id
		}
	})
}

const (
	sixthOther   = "du_6Ixth0ther0Dispute0Id0000"
	sixthInquiry = "du_6Ixth1nquiry0Dispute0Id00"
)

// 1. An inquiry freezes nobody (no money has left us): alone it is the operator's matter, as before
// the fifth round, and nobody is frozen -- in "auto" and in "ask" (no proposal either). When the
// same inquiry becomes a real dispute (the same id), the member is frozen then (proposed, in "ask").
// Before the fix an inquiry froze the member.
func TestAnInquiryFreezesNobody(t *testing.T) {
	for _, mode := range []string{DisputeModeAuto, DisputeModeAsk} {
		t.Run(mode, func(t *testing.T) {
			site := newFifthSite(t)
			if mode == DisputeModeAsk {
				if err := site.s.SetDisputeMode("operator:test", DisputeModeAsk, "decide by hand"); err != nil {
					t.Fatal(err)
				}
			}
			site.dispute(t, "evt_fix6_inquiry_"+mode, "charge.dispute.created", openDispute(t, site.session, "warning_needs_response", ""))
			if by := site.frozenBy(t); by != "" {
				t.Fatalf("an inquiry froze the member (%s)", by)
			}
			for id := range site.panels {
				if err := site.refresh(id); err != nil {
					t.Fatalf("a panel during an inquiry: %v", err)
				}
			}
			matters := openMatters(t, site.s, site.order.ID)
			if matters[AttentionDispute] != "warning_needs_response" || matters[AttentionFrozen] != "" || matters[AttentionProposal] != "" {
				t.Fatalf("the matters of an inquiry: %q", matters)
			}
			site.unchanged(t, "an inquiry")
			// The same inquiry becomes a dispute.
			site.dispute(t, "evt_fix6_escalated_"+mode, "charge.dispute.updated", openDispute(t, site.session, "needs_response", ""))
			switch mode {
			case DisputeModeAuto:
				if by := site.frozenBy(t); by != "system" {
					t.Fatalf("the inquiry became a dispute: frozen by %q", by)
				}
			default:
				if p := openMatters(t, site.s, site.order.ID)[AttentionProposal]; site.frozenBy(t) != "" || !strings.HasPrefix(p, "proposed: freeze this member") {
					t.Fatalf("ask: the inquiry became a dispute: frozen by %q, %q", site.frozenBy(t), p)
				}
			}
		})
	}
}

// 1. An inquiry is never held by the operator's unfreeze: the member frozen by a dispute while an
// inquiry of the same payment is open, unfrozen by the operator; the inquiry then becomes a real
// dispute under its own id and freezes the member again; and an inquiry followed by a NEW dispute id
// freezes. Before the fix the unfreeze held the inquiry, so its dispute never froze the member.
func TestAnInquiryIsNotHeldAndItsDisputeFreezes(t *testing.T) {
	site := newFifthSite(t)
	open := openDispute(t, site.session, "needs_response", "")
	site.dispute(t, "evt_fix6_hold_open", "charge.dispute.created", open, openDispute(t, site.session, "warning_needs_response", sixthInquiry))
	if site.frozenBy(t) != "system" {
		t.Fatal("not frozen by the dispute")
	}
	if err := site.s.Unfreeze("operator:test", "we wait for the bank", site.member); err != nil {
		t.Fatal(err)
	}
	site.dispute(t, "evt_fix6_hold_escalated", "charge.dispute.updated", openDispute(t, site.session, "needs_response", sixthInquiry), open)
	if by := site.frozenBy(t); by != "system" {
		t.Fatalf("the inquiry became a dispute after the unfreeze: frozen by %q", by)
	}

	// An inquiry, closed without escalation, and a new dispute id on the payment.
	other := newFifthSite(t)
	inquiry := openDispute(t, other.session, "warning_needs_response", sixthInquiry)
	other.dispute(t, "evt_fix6_new_inquiry", "charge.dispute.created", inquiry)
	if other.frozenBy(t) != "" {
		t.Fatal("an inquiry froze the member")
	}
	other.dispute(t, "evt_fix6_new_dispute", "charge.dispute.created", openDispute(t, other.session, "needs_response", sixthOther), openDispute(t, other.session, "warning_closed", sixthInquiry))
	if by := other.frozenBy(t); by != "system" {
		t.Fatalf("a new dispute after an inquiry: frozen by %q", by)
	}
}

// 1. A won dispute lifts the freeze although an inquiry on ANOTHER payment of the member is still
// open: the inquiry keeps nobody frozen. Before the fix the inquiry counted as "still open" and the
// member stayed frozen.
func TestAWonDisputeLiftsBesideAnInquiry(t *testing.T) {
	site := newFifthSite(t)
	session2, order2 := site.paidThroughThePage()
	site.dispute(t, "evt_fix6_beside_open", "charge.dispute.created", openDispute(t, site.session, "needs_response", ""))
	site.disputeOn(t, session2, "evt_fix6_beside_inquiry", "charge.dispute.created", openDispute(t, session2, "warning_needs_response", sixthInquiry))
	if site.frozenBy(t) != "system" {
		t.Fatal("not frozen")
	}
	won := disputeObject(t, "dispute-list-lost.json", site.session, func(o map[string]any) { o["status"] = "won" })
	site.dispute(t, "evt_fix6_beside_won", "charge.dispute.closed", won)
	if by := site.frozenBy(t); by != "" {
		t.Fatalf("a won dispute beside another payment's inquiry: frozen by %q", by)
	}
	if m := openMatters(t, site.s, order2.ID); m[AttentionDispute] != "warning_needs_response" {
		t.Fatalf("the inquiry's matter: %q", m)
	}
}

// 2. A dispute seen for the first time already LOST freezes the member (the money has gone; Stripe
// closes a dispute that cannot be challenged as lost when it opens), with the "lost" words: the
// operator's matter says a payment was taken back through a lost dispute and that it is not lifted
// by itself, the member's page says the same as after any loss. In full and in part, in "auto" and in
// "ask" (proposed: take back and freeze; `apply` carries out both). A lost dispute the operator's
// unfreeze holds freezes nobody, in both modes. Before the fix a first-seen lost dispute froze nobody.
func TestADisputeFirstSeenLostFreezes(t *testing.T) {
	lostWords := "account frozen by itself: " + FreezeLost + " (dispute lost); this payment's term: "
	t.Run("in full", func(t *testing.T) {
		site := newFifthSite(t)
		previous := site.order.PreviousExpires
		site.dispute(t, "evt_fix6_lost_full", "charge.dispute.created", disputeObject(t, "dispute-list-lost.json", site.session, func(map[string]any) {}))
		if by := site.frozenBy(t); by != "system" {
			t.Fatalf("first seen lost: frozen by %q", by)
		}
		if got := must(site.s.GetOrder(site.order.ID)); got.State != OrderRefunded || site.expires() != previous {
			t.Fatalf("the reversal: %s", got.State)
		}
		words := openMatters(t, site.s, site.order.ID)[AttentionFrozen]
		if !strings.HasPrefix(words, lostWords) || !strings.Contains(words, "it is lifted by itself only if the dispute is later won or withdrawn") || strings.Contains(words, "lifted by itself if") {
			t.Fatalf("the freeze's matter: %q", words)
		}
		if _, _, home := site.page(http.MethodGet, "lang=en", nil); !strings.Contains(home, "Your account is frozen because a payment was taken back through a dispute at your bank.") {
			t.Fatalf("the member's page:\n%s", home)
		}
		// The same loss notified again adds nothing.
		site.dispute(t, "evt_fix6_lost_full_again", "charge.dispute.updated", disputeObject(t, "dispute-list-lost.json", site.session, func(map[string]any) {}))
		var notes int
		if err := site.s.DB().QueryRow("SELECT COUNT(*) FROM store_audit WHERE action='member_stays_frozen'").Scan(&notes); err != nil || notes != 0 {
			t.Fatalf("%d 'stays frozen' rows (%v)", notes, err)
		}
	})
	t.Run("in part", func(t *testing.T) {
		site := newFifthSite(t)
		site.dispute(t, "evt_fix6_lost_part", "charge.dispute.created", disputeObject(t, "dispute-list-lost.json", site.session, func(o map[string]any) { o["amount"] = 5000 }))
		if by := site.frozenBy(t); by != "system" {
			t.Fatalf("first seen lost in part: frozen by %q", by)
		}
		matters := openMatters(t, site.s, site.order.ID)
		if matters[AttentionPartRefund] != partLostWords || !strings.HasPrefix(matters[AttentionFrozen], lostWords) {
			t.Fatalf("the matters: %q", matters)
		}
		site.unchanged(t, "lost in part")
	})
	t.Run("ask", func(t *testing.T) {
		site := newFifthSite(t)
		if err := site.s.SetDisputeMode("operator:test", DisputeModeAsk, "decide by hand"); err != nil {
			t.Fatal(err)
		}
		site.dispute(t, "evt_fix6_lost_ask", "charge.dispute.created", disputeObject(t, "dispute-list-lost.json", site.session, func(map[string]any) {}))
		p := openMatters(t, site.s, site.order.ID)[AttentionProposal]
		if site.frozenBy(t) != "" || must(site.s.GetOrder(site.order.ID)).State != OrderPaid ||
			!strings.HasPrefix(p, "proposed: take back the lost payment's term (reversed) and freeze this member ("+FreezeLost+")") {
			t.Fatalf("ask: frozen by %q, the proposal %q", site.frozenBy(t), p)
		}
		if _, err := site.apply(t); err != nil {
			t.Fatal(err)
		}
		if site.frozenBy(t) != "system" || must(site.s.GetOrder(site.order.ID)).State != OrderRefunded {
			t.Fatalf("apply: frozen by %q", site.frozenBy(t))
		}
	})
	for _, mode := range []string{DisputeModeAuto, DisputeModeAsk} {
		t.Run("held, "+mode, func(t *testing.T) {
			site := newFifthSite(t)
			if err := site.s.FreezeByHand("operator:test", "looking at the account", site.member); err != nil {
				t.Fatal(err)
			}
			site.dispute(t, "evt_fix6_held_open_"+mode, "charge.dispute.created", openDispute(t, site.session, "needs_response", ""))
			if err := site.s.Unfreeze("operator:test", "settled with the customer", site.member); err != nil {
				t.Fatal(err)
			}
			if mode == DisputeModeAsk {
				if err := site.s.SetDisputeMode("operator:test", DisputeModeAsk, "decide by hand"); err != nil {
					t.Fatal(err)
				}
			}
			site.dispute(t, "evt_fix6_held_lost_"+mode, "charge.dispute.closed", disputeObject(t, "dispute-list-lost.json", site.session, func(map[string]any) {}))
			if by := site.frozenBy(t); by != "" {
				t.Fatalf("a held dispute's loss froze the member (%s)", by)
			}
			if p := openMatters(t, site.s, site.order.ID)[AttentionProposal]; strings.Contains(p, "freeze") {
				t.Fatalf("a held dispute's loss proposes a freeze: %q", p)
			}
		})
	}
}

// oldDispute makes the fifth site's order old (far outside the recheck window, no matter open) and
// gives its payment an open dispute whose notification never came; it answers the reconcile.
func (site *fifthSite) oldDispute(t *testing.T) func() ReconcileReport {
	t.Helper()
	config := must(LoadConfig(site.dir))
	site.at(site.s.Now() + RecheckWindow + 10*86400)
	site.stripe.mu.Lock()
	site.stripe.sessions[site.session].disputed, site.stripe.sessions[site.session].disputeList = true, disputeList(t, openDispute(t, site.session, "needs_response", ""))
	site.stripe.mu.Unlock()
	if site.s.dueOrdersHas(t, site.order.ID) {
		t.Fatal("the old order is asked about by itself")
	}
	return func() ReconcileReport {
		t.Helper()
		return must(site.s.Reconcile(t.Context(), site.handler.Payments, config, "reconcile:test"))
	}
}

// listedAt is when the daily list was last marked read (0: never).
func listedAt(t *testing.T, s *Service) string {
	t.Helper()
	var value string
	_ = s.DB().QueryRow("SELECT value FROM store_meta WHERE key='disputes_listed'").Scan(&value)
	return value
}

// 4. The daily list never marks itself read when it was not. The run's cap reached before the
// dispute's order was asked: the list is not marked read, and the next run -- the same day -- reads
// it again and freezes the member then. Before the fix the list was marked read and the dispute was
// not learnt for a day at least (never, if the cap was reached every day).
func TestTheDailyListIsReadAgainWhenTheCapLeftSome(t *testing.T) {
	site := newFifthSite(t)
	reconcile := site.oldDispute(t)
	saved := ReconcileCap
	t.Cleanup(func() { ReconcileCap = saved })
	ReconcileCap = 0
	if r := reconcile(); site.frozenBy(t) != "" || r.Left != 1 || listedAt(t, site.s) != "" {
		t.Fatalf("the cap reached: frozen by %q, %+v, listed %q", site.frozenBy(t), r, listedAt(t, site.s))
	}
	ReconcileCap = saved
	site.at(site.s.Now() + 60)
	if r := reconcile(); site.frozenBy(t) != "system" || r.Confirmed != 1 || listedAt(t, site.s) == "" {
		t.Fatalf("the next run: frozen by %q, %+v", site.frozenBy(t), r)
	}
}

// 4. The dispute list is worked BEFORE the ordinary due orders: with a cap of one and an open order
// that is due on every run, the dispute's order is still asked the first time. Before the fix the
// open order took the cap first, every run.
func TestTheDailyListComesBeforeTheDueOrders(t *testing.T) {
	site := newFifthSite(t)
	reconcile := site.oldDispute(t)
	open := must(site.s.CreateOrder(site.member, site.second.ID, ChargingTest))
	if err := site.s.AttachCheckout(open.ID, "stripe", "cs_test_due"); err != nil {
		t.Fatal(err)
	}
	site.stripe.mu.Lock()
	site.stripe.sessions["cs_test_due"] = &fakeSession{id: "cs_test_due", order: open.ID, licence: site.second.ID, amount: open.AmountMinor, status: "open"}
	site.stripe.mu.Unlock()
	site.at(site.s.Now() + 601)
	if !site.s.dueOrdersHas(t, open.ID) {
		t.Fatal("the open order is not due")
	}
	saved := ReconcileCap
	t.Cleanup(func() { ReconcileCap = saved })
	ReconcileCap = 1
	if r := reconcile(); site.frozenBy(t) != "system" || r.Left != 1 {
		t.Fatalf("cap 1: frozen by %q, %+v", site.frozenBy(t), r)
	}
}

// 4. A dispute the store could not look up is not silently passed over: the run says so in the
// operator's line, the list is not marked read, and the next run reads it again. Before the fix the
// failed lookup was a silent `continue` and the list was marked read.
func TestAFailedLookupLeavesTheListUnread(t *testing.T) {
	site := newFifthSite(t)
	reconcile := site.oldDispute(t)
	// The lookup fails (a view without the provider column in the table's place); the daily question's
	// own reading of the disputes (seventh round, 1) still works.
	if _, err := site.s.DB().Exec("ALTER TABLE store_disputes RENAME TO store_disputes_away"); err != nil {
		t.Fatal(err)
	}
	if _, err := site.s.DB().Exec("CREATE VIEW store_disputes AS SELECT order_id,member_id,status,dispute_id FROM store_disputes_away"); err != nil {
		t.Fatal(err)
	}
	r := reconcile()
	if _, err := site.s.DB().Exec("DROP VIEW store_disputes"); err != nil {
		t.Fatal(err)
	}
	if _, err := site.s.DB().Exec("ALTER TABLE store_disputes_away RENAME TO store_disputes"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(r.DisputeList, "could not be looked up in the store") || listedAt(t, site.s) != "" || site.frozenBy(t) != "" {
		t.Fatalf("a failed lookup: %q, listed %q", r.DisputeList, listedAt(t, site.s))
	}
	site.at(site.s.Now() + 60)
	if r := reconcile(); site.frozenBy(t) != "system" || listedAt(t, site.s) == "" {
		t.Fatalf("the next run: frozen by %q, %+v", site.frozenBy(t), r)
	}
}

// auditCount counts the store log's rows of an action about an order.
func auditCount(t *testing.T, s *Service, orderID, action string) int {
	t.Helper()
	n := 0
	for _, l := range must(s.Audit(orderID)) {
		if l.Action == action {
			n++
		}
	}
	return n
}

// 5a. In "ask", a proposal the operator attended is not opened again by the next daily confirmation
// while the plan is the same: no new matter, no new log line. A changed plan -- another dispute on
// the payment -- proposes again. Before the fix every daily confirmation opened it again.
func TestAnAttendedProposalIsNotOpenedAgain(t *testing.T) {
	site := newFifthSite(t)
	if err := site.s.SetDisputeMode("operator:test", DisputeModeAsk, "decide by hand"); err != nil {
		t.Fatal(err)
	}
	open := openDispute(t, site.session, "needs_response", "")
	site.dispute(t, "evt_fix6_attend_open", "charge.dispute.created", open)
	if _, err := site.s.Attend("operator:test", site.order.ID, AttentionProposal, "leave it; the customer will withdraw it"); err != nil {
		t.Fatal(err)
	}
	proposed, opened := auditCount(t, site.s, site.order.ID, "proposed"), auditCount(t, site.s, site.order.ID, "attention_opened")
	site.daily(t)
	if p := openMatters(t, site.s, site.order.ID)[AttentionProposal]; p != "" || auditCount(t, site.s, site.order.ID, "proposed") != proposed ||
		auditCount(t, site.s, site.order.ID, "attention_opened") != opened {
		t.Fatalf("the daily confirmation opened the attended proposal again: %q", p)
	}
	site.dispute(t, "evt_fix6_attend_second", "charge.dispute.created", openDispute(t, site.session, "needs_response", sixthOther), open)
	if p := openMatters(t, site.s, site.order.ID)[AttentionProposal]; !strings.HasPrefix(p, "proposed: freeze this member") {
		t.Fatalf("a new dispute did not propose again: %q", p)
	}
}

// 5b. "auto" freezing a member closes an open proposal for the same thing: the system has done it.
// Before the fix the proposal stayed open beside the freeze, and `apply` would have frozen again.
func TestAutoFreezingClosesTheOpenProposal(t *testing.T) {
	site := newFifthSite(t)
	if err := site.s.SetDisputeMode("operator:test", DisputeModeAsk, "decide by hand"); err != nil {
		t.Fatal(err)
	}
	site.dispute(t, "evt_fix6_switch_open", "charge.dispute.created", openDispute(t, site.session, "needs_response", ""))
	if p := openMatters(t, site.s, site.order.ID)[AttentionProposal]; site.frozenBy(t) != "" || p == "" {
		t.Fatalf("ask: %q", p)
	}
	if err := site.s.SetDisputeMode("operator:test", DisputeModeAuto, "by itself again"); err != nil {
		t.Fatal(err)
	}
	site.daily(t)
	if p := openMatters(t, site.s, site.order.ID)[AttentionProposal]; site.frozenBy(t) != "system" || p != "" {
		t.Fatalf("auto froze (%q) and the proposal is %q", site.frozenBy(t), p)
	}
}

// 5c. `apply` checks inside its transaction that the proposal is still open as it read it: a
// proposal attended between the reading and the transaction is not carried out. Before the fix it
// was.
func TestApplyChecksTheProposalInsideItsTransaction(t *testing.T) {
	site := newFifthSite(t)
	if err := site.s.SetDisputeMode("operator:test", DisputeModeAsk, "decide by hand"); err != nil {
		t.Fatal(err)
	}
	site.dispute(t, "evt_fix6_race_open", "charge.dispute.created", openDispute(t, site.session, "needs_response", ""))
	var key string
	if err := site.s.DB().QueryRow("SELECT p.action FROM store_attention a JOIN store_proposals p ON p.attention_id=a.id WHERE a.order_id=? AND a.state='open'", site.order.ID).Scan(&key); err != nil {
		t.Fatal(err)
	}
	config := must(LoadConfig(site.dir))
	provider, _ := site.handler.Payments.WebhookProvider("stripe")
	o := must(site.s.GetOrder(site.order.ID))
	fact, err := provider.(payment.Confirmer).Confirm(t.Context(), config.PaymentCredentials, o.ProviderRef, o.Expected())
	if err != nil {
		t.Fatal(err)
	}
	// Meanwhile the operator attends it.
	if _, err := site.s.Attend("operator:test", site.order.ID, AttentionProposal, "decided otherwise"); err != nil {
		t.Fatal(err)
	}
	var applied string
	if _, err := site.s.applyFact(o.ID, "stripe", "operator:test", fact, &key, "looked at it", &applied); err == nil || site.frozenBy(t) != "" {
		t.Fatalf("an attended proposal was applied: %v (frozen by %q)", err, site.frozenBy(t))
	}
}

// 5d. The operator's freeze over the system's rewrites the freeze's open matter: it no longer says it
// is lifted by itself. Before the fix the matter still said so.
func TestTheOperatorsFreezeRewritesTheMatter(t *testing.T) {
	site := newFifthSite(t)
	site.dispute(t, "evt_fix6_take_open", "charge.dispute.created", openDispute(t, site.session, "needs_response", ""))
	if words := openMatters(t, site.s, site.order.ID)[AttentionFrozen]; !strings.Contains(words, "it is lifted by itself if") {
		t.Fatalf("the system's matter: %q", words)
	}
	if err := site.s.FreezeByHand("operator:test", "card testing from this account", site.member); err != nil {
		t.Fatal(err)
	}
	words := openMatters(t, site.s, site.order.ID)[AttentionFrozen]
	if strings.Contains(words, "it is lifted by itself") || !strings.Contains(words, "then frozen by the operator on "+day(site.s.Now())+": card testing from this account") ||
		!strings.Contains(words, "only membership unfreeze") {
		t.Fatalf("the matter after the operator's freeze: %q", words)
	}
}

// 6a. What a frozen member can still do: remove a licence and show its key. Replace key, release
// the server and create a licence (the trial included) are refused with the freeze's notice -- a key
// replaced during a freeze would keep the panel from opening by itself after the lift -- in the
// service and through the pages; nothing of the licences changes. Before the fix all three went
// through.
func TestAFrozenMemberCannotReplaceReleaseOrCreate(t *testing.T) {
	site := newFifthSite(t)
	site.dispute(t, "evt_fix6_actions_open", "charge.dispute.created", openDispute(t, site.session, "needs_response", ""))
	const password = "buyer-password-1234"
	if _, err := site.s.Rotate(site.member, site.licence.ID, password); err != ErrFrozenLicences {
		t.Fatalf("replace key while frozen: %v", err)
	}
	if err := site.s.Release(site.member, site.licence.ID, password); err != ErrFrozenLicences {
		t.Fatalf("release while frozen: %v", err)
	}
	if _, err := site.s.Issue(site.member); err != ErrFrozenLicences {
		t.Fatalf("a new licence while frozen: %v", err)
	}
	if _, _, err := site.s.IssueCharged(site.member, ChargingTest); err != ErrFrozenLicences {
		t.Fatalf("a new licence or trial while frozen: %v", err)
	}
	refused := map[string]string{
		"en": "Your account is frozen, so no license can be created, released from its server or given a new key now.",
		"tr": "Hesabınız donduruldu; bu yüzden şu an lisans oluşturulamaz, sunucusundan ayrılamaz ve anahtarı değiştirilemez.",
	}
	notice := map[string]string{"en": "Your account is frozen because your bank reported a dispute", "tr": "Bankanız ödemelerinizden biri için itiraz bildirdiği için hesabınız donduruldu."}
	for lang := range refused {
		for _, action := range []string{"rotate", "release"} {
			if _, _, page := site.page(http.MethodGet, "action="+action+"&id="+site.licence.ID+"&lang="+lang, nil); !strings.Contains(page, refused[lang]) || !strings.Contains(page, notice[lang]) {
				t.Fatalf("%s: the %s page of a frozen member:\n%s", lang, action, page)
			}
		}
		for _, form := range []struct {
			action string
			values url.Values
		}{{"rotate", url.Values{"id": {site.licence.ID}, "password": {password}}}, {"release", url.Values{"id": {site.licence.ID}, "password": {password}}}, {"issue", url.Values{}}} {
			status, _, page := site.page(http.MethodPost, "action="+form.action+"&lang="+lang, form.values)
			if status != 200 || !strings.Contains(page, refused[lang]) || !strings.Contains(page, notice[lang]) {
				t.Fatalf("%s: %s posted by a frozen member: %d\n%s", lang, form.action, status, page)
			}
		}
	}
	site.unchanged(t, "refused while frozen")
	if _, err := site.s.Reveal(site.member, site.licence.ID, password); err != nil {
		t.Fatalf("show key while frozen: %v", err)
	}
	if err := site.s.Remove(site.member, site.second.ID, password); err != nil {
		t.Fatalf("remove while frozen: %v", err)
	}
}

// 6b. A checkout already open at the provider when the member is frozen is ended there after the
// freezing transaction committed (the notification's freeze), and its order closes; the daily run
// does the same for a member frozen otherwise (the operator's freeze in the service). A payment that
// still arrives for a frozen member (its checkout completed before it could be ended) is recorded and
// granted as today and opens ONE operator matter. Before the fix the checkout stayed open and the
// payment was granted silently.
func TestAFrozenMembersOpenCheckoutIsEnded(t *testing.T) {
	site := newFifthSite(t)
	open := site.buy()
	order := must(site.s.OrderByProviderRef("stripe", open))
	site.dispute(t, "evt_fix6_checkout_open", "charge.dispute.created", openDispute(t, site.session, "needs_response", ""))
	// The webhook answers the provider first and ends the checkout after it (the provider does not
	// wait for it): look for a few seconds at most.
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline) && must(site.s.GetOrder(order.ID)).State != OrderExpired; {
		time.Sleep(20 * time.Millisecond)
	}
	if site.frozenBy(t) != "system" || site.stripe.session(open).status != "expired" || must(site.s.GetOrder(order.ID)).State != OrderExpired {
		t.Fatalf("the open checkout of a member frozen by a notification: %q, order %s", site.stripe.session(open).status, must(site.s.GetOrder(order.ID)).State)
	}

	// The operator's freeze in the service ends nothing itself; the daily run does.
	other := newFifthSite(t)
	waiting := other.buy()
	if err := other.s.FreezeByHand("operator:test", "looking at the account", other.member); err != nil {
		t.Fatal(err)
	}
	r := must(other.s.Reconcile(t.Context(), other.handler.Payments, must(LoadConfig(other.dir)), "reconcile:test"))
	if other.stripe.session(waiting).status != "expired" || r.FrozenCheckoutsEnded != 1 {
		t.Fatalf("the daily run: %q, %+v", other.stripe.session(waiting).status, r)
	}

	// Paid before it could be ended: recorded and granted as today, ONE matter.
	paid := newFifthSite(t)
	late := paid.buy()
	if err := paid.s.FreezeByHand("operator:test", "looking at the account", paid.member); err != nil {
		t.Fatal(err)
	}
	paid.stripe.pay(late)
	lateOrder := must(paid.s.OrderByProviderRef("stripe", late))
	for _, id := range []string{"evt_fix6_paid_frozen", "evt_fix6_paid_frozen_again"} {
		if status, body := paid.event(completed(id, late, lateOrder.ID, paid.licence.ID), paid.webhook); status != 200 {
			t.Fatalf("the payment's notification: %d %s", status, body)
		}
	}
	must(paid.s.Reconcile(t.Context(), paid.handler.Payments, must(LoadConfig(paid.dir)), "reconcile:test"))
	var matters int
	if err := paid.s.DB().QueryRow("SELECT COUNT(*) FROM store_attention WHERE order_id=? AND kind=?", lateOrder.ID, AttentionPaidFrozen).Scan(&matters); err != nil || matters != 1 {
		t.Fatalf("%d matters (%v)", matters, err)
	}
	if got := must(paid.s.GetOrder(lateOrder.ID)); got.State != OrderPaid || !strings.HasPrefix(openMatters(t, paid.s, lateOrder.ID)[AttentionPaidFrozen], "paid while the account is frozen:") {
		t.Fatalf("the late payment: %s, %q", got.State, openMatters(t, paid.s, lateOrder.ID))
	}
}

// 7b. One won dispute does NOT lift the freeze while a dispute of ANOTHER order of the member is still
// open; when that one is won too, the freeze is lifted. (The review found no test of this.)
func TestAWonDisputeDoesNotLiftWhileAnotherOrdersIsOpen(t *testing.T) {
	site := newFifthSite(t)
	session2, order2 := site.paidThroughThePage()
	site.dispute(t, "evt_fix6_two_open1", "charge.dispute.created", openDispute(t, site.session, "needs_response", ""))
	site.disputeOn(t, session2, "evt_fix6_two_open2", "charge.dispute.created", openDispute(t, session2, "needs_response", sixthOther))
	won := func(session, id string) map[string]any {
		return disputeObject(t, "dispute-list-lost.json", session, func(o map[string]any) {
			o["status"] = "won"
			if id != "" {
				o["id"] = id
			}
		})
	}
	site.dispute(t, "evt_fix6_two_won1", "charge.dispute.closed", won(site.session, ""))
	if by := site.frozenBy(t); by != "system" {
		t.Fatalf("one dispute won, another order's open: frozen by %q", by)
	}
	site.disputeOn(t, session2, "evt_fix6_two_won2", "charge.dispute.closed", won(session2, sixthOther))
	if by := site.frozenBy(t); by != "" {
		t.Fatalf("both won: frozen by %q (order %s)", by, order2.ID)
	}
}

// 7b. A dispute still open on an order that is no longer "paid" -- its payment refunded at the
// provider, or the order unmatched -- is asked about daily whatever its age, so its end is seen.
// (The review found no test of this.)
func TestARefundedOrMismatchOrderWithAnOpenDisputeIsAskedDaily(t *testing.T) {
	site := newFifthSite(t)
	site.dispute(t, "evt_fix6_refunded_open", "charge.dispute.created", openDispute(t, site.session, "needs_response", ""))
	site.refundedAtStripe(site.session)
	if got := must(site.s.GetOrder(site.order.ID)); got.State != OrderRefunded {
		t.Fatalf("the order: %s", got.State)
	}
	site.at(site.s.Now() + RecheckWindow + 10*86400)
	if !site.s.dueOrdersHas(t, site.order.ID) {
		t.Fatal("a refunded order with an open dispute is not asked about daily")
	}

	// Unmatched: a payment that arrived after its licence was removed (no year could be added), then
	// disputed.
	other := newFifthSite(t)
	session := other.buy()
	order := must(other.s.OrderByProviderRef("stripe", session))
	other.stripe.pay(session)
	if err := other.s.Remove(other.member, other.licence.ID, "buyer-password-1234"); err != nil {
		t.Fatal(err)
	}
	if status, body := other.event(completed("evt_fix6_mismatch_paid", session, order.ID, other.licence.ID), other.webhook); status != 200 {
		t.Fatalf("%d %s", status, body)
	}
	other.disputeOn(t, session, "evt_fix6_mismatch_open", "charge.dispute.created", openDispute(t, session, "needs_response", sixthOther))
	if got := must(other.s.GetOrder(order.ID)); got.State != OrderMismatch {
		t.Fatalf("the unmatched order: %s", got.State)
	}
	other.at(other.s.Now() + RecheckWindow + 10*86400)
	if !other.s.dueOrdersHas(t, order.ID) {
		t.Fatal("an unmatched order with an open dispute is not asked about daily")
	}
}

// 8. The freeze is lifted from the facts the provider gives, not from the charge's own "disputed"
// mark (Stripe documents it only as "Whether the charge has been disputed"). The mark reads false
// and the dispute is listed as won: the store, which knows the dispute, reads the disputes anyway and
// the freeze is lifted. The mark reads false and nothing is listed for a dispute the store knows
// open: an unexpected state (the "unconfirmed" matter), the member stays frozen. A fact that lists no
// dispute for such an order is refused too. Before the fix the won dispute arrived as "no disputes"
// and the freeze was never lifted, and nothing listed was a silent return.
func TestTheFreezeDoesNotDependOnTheDisputedMark(t *testing.T) {
	site := newFifthSite(t)
	site.dispute(t, "evt_fix6_mark_open", "charge.dispute.created", openDispute(t, site.session, "needs_response", ""))
	if site.frozenBy(t) != "system" {
		t.Fatal("not frozen")
	}
	won := disputeObject(t, "dispute-list-lost.json", site.session, func(o map[string]any) { o["status"] = "won" })
	site.stripe.mu.Lock()
	site.stripe.sessions[site.session].flagOff = true
	site.stripe.mu.Unlock()
	site.dispute(t, "evt_fix6_mark_won", "charge.dispute.closed", won)
	if by := site.frozenBy(t); by != "" {
		t.Fatalf("the mark false, the dispute listed as won: frozen by %q", by)
	}

	// Nothing listed for a dispute the store knows open.
	other := newFifthSite(t)
	other.dispute(t, "evt_fix6_none_open", "charge.dispute.created", openDispute(t, other.session, "needs_response", ""))
	other.stripe.mu.Lock()
	other.stripe.sessions[other.session].flagOff, other.stripe.sessions[other.session].disputeList = true, `{"object":"list","data":[],"has_more":false,"url":"/v1/disputes"}`
	other.stripe.mu.Unlock()
	if status, body := other.event(trialDisputeEvent(t, "evt_fix6_none_closed", "charge.dispute.closed", disputeList(t, won)), other.webhook); status != 200 {
		t.Fatalf("%d %s", status, body)
	}
	if by := other.frozenBy(t); by != "system" || openMatters(t, other.s, other.order.ID)[AttentionUnconfirmed] == "" {
		t.Fatalf("nothing listed: frozen by %q, %q", by, openMatters(t, other.s, other.order.ID))
	}
	// The store refuses a fact without disputes for that order, whoever made it.
	config := must(LoadConfig(other.dir))
	provider, _ := other.handler.Payments.WebhookProvider("stripe")
	o := must(other.s.GetOrder(other.order.ID))
	other.stripe.mu.Lock()
	other.stripe.sessions[other.session].disputed = false
	other.stripe.mu.Unlock()
	fact, err := provider.(payment.Confirmer).Confirm(t.Context(), config.PaymentCredentials, o.ProviderRef, o.Expected())
	if err != nil || len(fact.Disputes) != 0 {
		t.Fatalf("a fact without disputes: %+v %v", fact, err)
	}
	if _, err := other.s.ApplyFact(o.ID, "stripe", "provider:stripe", fact); err != ErrDisputeNotListed || other.frozenBy(t) != "system" {
		t.Fatalf("a fact without the known dispute: %v (frozen by %q)", err, other.frozenBy(t))
	}
}
