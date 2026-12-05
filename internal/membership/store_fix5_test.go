package membership

// The fifth round, the owner's rule for money that goes back (29 November 2026): "When the money
// comes the system works; when the money goes back it stops. But we can step in when we want."
// Each test fails without its fix.

import (
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/payment"
)

// fifthSite is a store site whose member has two licences, each bound to its server, and a paid
// year on the first (through the pages, the trial fixture's shape).
type fifthSite struct {
	*storeSite
	session string
	order   Order
	second  Issued
	panels  map[string]Envelope // licence id -> the receipt its panel holds
	servers map[string]string   // licence id -> its server
	before  map[string]string
}

// licenceRows is every licence row as it stands: binding, address, dates, generation, key, marks.
func licenceRows(t *testing.T, s *Service) map[string]string {
	t.Helper()
	rows, err := s.DB().Query("SELECT id,COALESCE(server_id,'')||'|'||COALESCE(server_ip,'')||'|'||COALESCE(activated,0)||'|'||COALESCE(expires,0)||'|'||generation||'|'||key_hash||'|'||COALESCE(removed,0)||'|'||COALESCE(revoked,0) FROM licenses")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var id, row string
		if err := rows.Scan(&id, &row); err != nil {
			t.Fatal(err)
		}
		out[id] = row
	}
	return out
}

func newFifthSite(t *testing.T) *fifthSite {
	t.Helper()
	site := &fifthSite{storeSite: newStoreSite(t, "test", "test"), panels: map[string]Envelope{}, servers: map[string]string{}}
	site.session, site.order = site.paidThroughThePage()
	site.second = must(site.s.Issue(site.member))
	for i, l := range []Issued{site.licence, site.second} {
		server, ip := strings.Repeat(string(rune('a'+i)), 64), []string{"8.8.8.8", "8.8.4.4"}[i]
		site.servers[l.ID] = server
		site.panels[l.ID] = must(site.s.Activate(l.Key, server, "host"+string(rune('a'+i))+".example.com", ip))
	}
	site.before = licenceRows(t, site.s)
	return site
}

// refresh is each panel's check: its own licence, server and token.
func (site *fifthSite) refresh(id string) error {
	ip := "8.8.8.8"
	if id == site.second.ID {
		ip = "8.8.4.4"
	}
	_, err := site.s.Refresh(id, site.servers[id], site.panels[id].ActivationToken, ip)
	return err
}

// unchanged: no licence row of the member changed (dates, bindings, generations, keys).
func (site *fifthSite) unchanged(t *testing.T, when string) {
	t.Helper()
	after := licenceRows(t, site.s)
	for id, was := range site.before {
		if after[id] != was {
			t.Fatalf("%s: a licence row changed:\n%s\n%s", when, was, after[id])
		}
	}
}

// dispute sets the payment's dispute list at the fake provider and sends the dispute's event.
func (site *fifthSite) dispute(t *testing.T, eventID, kind string, objects ...map[string]any) {
	t.Helper()
	site.stripe.mu.Lock()
	site.stripe.sessions[site.session].disputed, site.stripe.sessions[site.session].disputeList = true, disputeList(t, objects...)
	site.stripe.mu.Unlock()
	if status, body := site.event(trialDisputeEvent(t, eventID, kind, disputeList(t, objects[0])), site.webhook); status != 200 {
		t.Fatalf("%s: %d %s", kind, status, body)
	}
}

// frozenBy says who froze the member now ("" when not frozen).
func (site *fifthSite) frozenBy(t *testing.T) string {
	t.Helper()
	f := must(site.s.MemberFreeze(site.member))
	switch {
	case f == nil:
		return ""
	case f.ByOperator:
		return "operator"
	}
	return "system"
}

// withoutFreezeMatters leaves out the freeze's own matter: earlier rounds' tests of an open
// dispute look at the dispute's matter, and an open dispute now also freezes its member (the
// freeze's matter is this round's tests' own).
func withoutFreezeMatters(list []AttentionEntry) []AttentionEntry {
	var out []AttentionEntry
	for _, a := range list {
		if a.Kind != AttentionFrozen {
			out = append(out, a)
		}
	}
	return out
}

// fifthTables are the store's tables of version 3 (fifth round, 7).
var fifthTables = []string{"store_disputes", "store_freezes", "store_freeze_disputes", "store_freeze_holds", "store_proposals"}

func tableExists(t *testing.T, s *Service, name string) bool {
	t.Helper()
	var n int
	if err := s.DB().QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?", name).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n == 1
}

// 7. The store's version 3: a version 2 file (S2 to the fourth fix round: version 3's file without
// its five tables) is brought to it by migrate-store, its rows kept, the step in the log; a store
// of a version this program does not know is refused as "not set up" and its migration changes
// nothing -- what an earlier head of this branch does with a version 3 file (its code refuses any
// version but its own the same way). Before the fix the store stayed at version 2 with no place for
// a freeze.
func TestTheStoreMigratesFromVersion2(t *testing.T) {
	f := newStore(t)
	s := f.s
	order := must(s.CreateOrder(f.member, f.licence.ID, ChargingTest))
	for _, name := range fifthTables {
		f.h.exec("DROP TABLE " + name)
	}
	f.h.exec("UPDATE store_meta SET value='2' WHERE key='version'")
	if s.StoreReady() {
		t.Fatal("a version 2 store is read as ready")
	}
	if err := s.MigrateStore("operator:test"); err != nil {
		t.Fatal(err)
	}
	if !s.StoreReady() {
		t.Fatal("not version 3 after the migration")
	}
	for _, name := range fifthTables {
		if !tableExists(t, s, name) {
			t.Fatalf("%s missing after the migration", name)
		}
	}
	if got := must(s.GetOrder(order.ID)); got.State != OrderCreated {
		t.Fatalf("the version 2 order: %+v", got)
	}
	upgraded := false
	for _, l := range must(s.Audit("store")) {
		upgraded = upgraded || (l.Action == "store_upgraded" && l.Before == "version 2" && l.After == "version 3")
	}
	if !upgraded {
		t.Fatal("the step is not in the log")
	}
	// Again: nothing more.
	if err := s.MigrateStore("operator:test"); err != nil {
		t.Fatal(err)
	}

	// A later version than this program knows: not ready, and its migration changes nothing.
	f.h.exec("DROP TABLE store_freeze_holds")
	f.h.exec("UPDATE store_meta SET value='4' WHERE key='version'")
	if s.StoreReady() {
		t.Fatal("a version 4 store is read as ready")
	}
	if err := s.MigrateStore("operator:test"); err == nil || !strings.Contains(err.Error(), "nothing was changed") {
		t.Fatalf("a version 4 store migrated: %v", err)
	}
	if tableExists(t, s, "store_freeze_holds") {
		t.Fatal("the refused migration changed the file")
	}
	if _, err := s.CreateOrder(f.member, f.licence.ID, ChargingTest); err != ErrStoreNotReady {
		t.Fatalf("an order on a store of another version: %v", err)
	}
}

// 1. A bank dispute freezes the MEMBER by itself, in the transaction that records the confirmed
// fact (the trial's open dispute): both licences are refused to their panels (refresh:
// invalid_activation; activation: invalid_license), no checkout or renewal starts, nothing of the
// licences changes, the log has the freeze and the operator has ONE matter -- also after the same
// notification again and a second dispute. Before the fix the open dispute changed nothing for the
// member ("while it is open the licence runs").
func TestAnOpenDisputeFreezesTheMember(t *testing.T) {
	site := newFifthSite(t)
	for id := range site.panels {
		if err := site.refresh(id); err != nil {
			t.Fatalf("before the dispute: %v", err)
		}
	}
	open := disputeObject(t, "dispute-list-open.json", site.session, func(map[string]any) {})
	site.dispute(t, "evt_fix5_open", "charge.dispute.created", open)
	if by := site.frozenBy(t); by != "system" {
		t.Fatalf("frozen by %q", by)
	}
	for id := range site.panels {
		if err := site.refresh(id); err != ErrInvalidActivation {
			t.Fatalf("a frozen member's panel refreshed: %v", err)
		}
	}
	if _, err := site.s.Activate(site.second.Key, site.servers[site.second.ID], "hostb.example.com", "8.8.4.4"); err != ErrInvalidLicense {
		t.Fatalf("a frozen member's licence activated: %v", err)
	}
	// No checkout, no renewal, nothing offered to buy.
	posts := site.stripe.posts
	if status, _, page := site.page(http.MethodPost, "action=buy&lang=en", url.Values{"id": {site.licence.ID}}); status != 200 || !strings.Contains(page, "Your account is frozen, so nothing can be bought or renewed now.") || site.stripe.posts != posts {
		t.Fatalf("a frozen member's checkout: %d (%d checkouts made)\n%s", status, site.stripe.posts-posts, page)
	}
	if _, err := site.s.CreateOrder(site.member, site.second.ID, ChargingTest); err != ErrAccountFrozen {
		t.Fatalf("an order of a frozen member: %v", err)
	}
	if _, err := site.s.QuoteFor(site.member, site.licence.ID); err != ErrAccountFrozen {
		t.Fatalf("a quote for a frozen member: %v", err)
	}
	if err := site.s.Renew(site.member, site.second.ID, "buyer-password-1234"); err != ErrAccountFrozen {
		t.Fatalf("a free renewal of a frozen member: %v", err)
	}
	site.unchanged(t, "frozen")
	// The log and the operator's one matter.
	frozenLogged := 0
	for _, l := range must(site.s.Audit(memberActor(site.member))) {
		if l.Action == "member_frozen" {
			frozenLogged++
		}
	}
	matters := openMatters(t, site.s, site.order.ID)
	words := matters[AttentionFrozen]
	if frozenLogged != 1 || !strings.HasPrefix(words, "account frozen by itself: a payment was disputed (dispute needs_response); this payment's term: ") ||
		!strings.Contains(words, "the member has 2 licences, each refused to its panel") || matters[AttentionDispute] != "needs_response" {
		t.Fatalf("the log (%d) and the matters: %q", frozenLogged, matters)
	}
	// The same notification again, and a second dispute: still one freeze and one matter.
	site.dispute(t, "evt_fix5_open_again", "charge.dispute.updated", open)
	second := disputeObject(t, "dispute-list-open.json", site.session, func(o map[string]any) { o["id"] = "du_7Ezg57T19HBe07QIp95RBoi6" })
	site.dispute(t, "evt_fix5_second", "charge.dispute.created", second, open)
	var freezes, matterRows, answers int
	if err := site.s.DB().QueryRow("SELECT (SELECT COUNT(*) FROM store_freezes),(SELECT COUNT(*) FROM store_attention WHERE kind=?),(SELECT COUNT(*) FROM store_freeze_disputes)", AttentionFrozen).Scan(&freezes, &matterRows, &answers); err != nil ||
		freezes != 1 || matterRows != 1 || answers != 2 {
		t.Fatalf("freezes %d, matters %d, disputes it answers %d (%v)", freezes, matterRows, answers, err)
	}
	site.unchanged(t, "frozen, notified again")
	report := must(CheckDB(filepath.Join(site.dir, "members.sqlite"), must(LoadConfig(site.dir)).SigningKey, site.s.Now()))
	if report.Frozen != 1 || report.FrozenByOperator != 0 || !report.PHPMustNotServe() {
		t.Fatalf("check-db: %+v", report)
	}
}

// 1. Nothing unverified or unread freezes anybody: a thin notification, a notification in a shape
// the adapter does not read, and an open dispute whose amount cannot be read (an unexpected state:
// the "unconfirmed" matter) leave the member unfrozen, the panels answered and checkout open. Before
// the fix's last part an open dispute without its amount was confirmed and would freeze.
func TestNothingUnreadFreezesAnybody(t *testing.T) {
	site := newFifthSite(t)
	open := disputeObject(t, "dispute-list-open.json", site.session, func(map[string]any) {})
	site.stripe.mu.Lock()
	site.stripe.sessions[site.session].disputed, site.stripe.sessions[site.session].disputeList = true, disputeList(t, open)
	site.stripe.mu.Unlock()
	thin := `{"id":"evt_test_fix5thin","object":"v2.core.event","type":"v1.charge.dispute.created","livemode":false,` +
		`"created":"2026-11-29T13:00:28.435Z","context":null,"reason":null,"related_object":{"id":"du_8Sor38U16UNf93PHy78USzhC","type":"dispute","url":"/v1/disputes/du_8Sor38U16UNf93PHy78USzhC"}}`
	unread := strings.Replace(disputeList(t, open), `"id":"du_`, `"id":"dq_`, 1)
	for name, body := range map[string]string{"thin": thin, "unread": trialDisputeEvent(t, "evt_fix5_unread", "charge.dispute.created", unread)} {
		if status, answer := site.event(body, site.webhook); status != 200 {
			t.Fatalf("%s: %d %s", name, status, answer)
		}
		if by := site.frozenBy(t); by != "" {
			t.Fatalf("a %s notification froze the member", name)
		}
	}
	noAmount := disputeObject(t, "dispute-list-open.json", site.session, func(o map[string]any) { delete(o, "amount") })
	site.dispute(t, "evt_fix5_noamount", "charge.dispute.created", noAmount)
	if by := site.frozenBy(t); by != "" {
		t.Fatal("a dispute whose amount cannot be read froze the member")
	}
	if matters := openMatters(t, site.s, site.order.ID); matters[AttentionUnconfirmed] == "" || matters[AttentionFrozen] != "" {
		t.Fatalf("the operator's matters: %q", matters)
	}
	for id := range site.panels {
		if err := site.refresh(id); err != nil {
			t.Fatalf("an unfrozen member's panel: %v", err)
		}
	}
	if _, err := site.s.QuoteFor(site.member, site.licence.ID); err != nil {
		t.Fatalf("checkout of an unfrozen member: %v", err)
	}
	site.unchanged(t, "not frozen")
}

// 2. The end of the dispute, in the trial fixture's shape. Won: the freeze the system made is lifted
// by itself in the same transaction, both panels get their receipts again with the tokens they hold,
// nothing of the licences changed, the log says so, and the matter says so and stays for the
// operator. Before the fix the member stayed frozen for ever.
func TestAWonDisputeLiftsTheFreezeByItself(t *testing.T) {
	site := newFifthSite(t)
	open := disputeObject(t, "dispute-list-open.json", site.session, func(map[string]any) {})
	site.dispute(t, "evt_fix5_won_open", "charge.dispute.created", open)
	if site.frozenBy(t) != "system" {
		t.Fatal("not frozen")
	}
	won := disputeObject(t, "dispute-list-lost.json", site.session, func(o map[string]any) { o["status"] = "won" })
	site.dispute(t, "evt_fix5_won_closed", "charge.dispute.closed", won)
	if by := site.frozenBy(t); by != "" {
		t.Fatalf("a won dispute left the member frozen by %s", by)
	}
	for id := range site.panels {
		if err := site.refresh(id); err != nil {
			t.Fatalf("a panel after the freeze was lifted: %v", err)
		}
	}
	site.unchanged(t, "lifted")
	lifted := false
	for _, l := range must(site.s.Audit(memberActor(site.member))) {
		lifted = lifted || l.Action == "member_unfrozen"
	}
	words := openMatters(t, site.s, site.order.ID)[AttentionFrozen]
	if !lifted || !strings.Contains(words, "and unfrozen by itself on ") || !strings.Contains(words, "every dispute it waited for closed in our favour") {
		t.Fatalf("the log (%v) and the matter: %q", lifted, words)
	}
	if _, err := site.s.QuoteFor(site.member, site.licence.ID); err != nil {
		t.Fatalf("checkout after the freeze was lifted: %v", err)
	}
}

// 2. Lost in full: the member STAYS frozen; the lost payment is reversed exactly as before this round
// (the year it bought taken back, the order refunded, the dispute's matter closed); the freeze's
// matter says what the operator can do, once -- the same notification again adds nothing, and an
// attended matter does not open again. Lost in part with another dispute open: the member stays
// frozen and both matters are as in the fourth round (the partial taking-back, the open dispute);
// when the other one is won the member still stays frozen. Before the fix a lost dispute's end
// changed nothing of the freeze's matter.
func TestALostDisputeKeepsTheMemberFrozen(t *testing.T) {
	const second = "du_7Ezg57T19HBe07QIp95RBoi6"
	t.Run("lost in full", func(t *testing.T) {
		site := newFifthSite(t)
		previous := site.order.PreviousExpires
		open := disputeObject(t, "dispute-list-open.json", site.session, func(map[string]any) {})
		site.dispute(t, "evt_fix5_full_open", "charge.dispute.created", open)
		lost := disputeObject(t, "dispute-list-lost.json", site.session, func(map[string]any) {})
		site.dispute(t, "evt_fix5_full_lost", "charge.dispute.closed", lost)
		if by := site.frozenBy(t); by != "system" {
			t.Fatalf("a lost dispute: frozen by %q", by)
		}
		if got := must(site.s.GetOrder(site.order.ID)); got.State != OrderRefunded || site.expires() != previous {
			t.Fatalf("the reversal: order %s, the licence ends %d, want %d", got.State, site.expires(), previous)
		}
		for id := range site.panels {
			if err := site.refresh(id); err != ErrInvalidActivation {
				t.Fatalf("a panel of a member frozen after a lost dispute: %v", err)
			}
		}
		matters := openMatters(t, site.s, site.order.ID)
		words := matters[AttentionFrozen]
		if matters[AttentionDispute] != "" || !strings.Contains(words, "a dispute was lost") || !strings.Contains(words, "the account stays frozen, and is lifted by itself only if the dispute is later won or withdrawn. You can leave it frozen; lift the freeze (membership unfreeze") ||
			!strings.Contains(words, "refund another paid term not used yet (membership refund") {
			t.Fatalf("the matters: %q", matters)
		}
		if _, err := site.s.Attend("operator:test", site.order.ID, AttentionFrozen, "seen"); err != nil {
			t.Fatal(err)
		}
		site.dispute(t, "evt_fix5_full_lost_again", "charge.dispute.updated", lost)
		if matters := openMatters(t, site.s, site.order.ID); matters[AttentionFrozen] != "" {
			t.Fatalf("an attended matter opened again: %q", matters)
		}
		if site.frozenBy(t) != "system" {
			t.Fatal("no longer frozen")
		}
	})
	t.Run("lost in part, another open", func(t *testing.T) {
		site := newFifthSite(t)
		part := disputeObject(t, "dispute-list-lost.json", site.session, func(o map[string]any) { o["amount"] = 5000 })
		other := disputeObject(t, "dispute-list-open.json", site.session, func(o map[string]any) { o["id"] = second })
		site.dispute(t, "evt_fix5_part_open", "charge.dispute.created", other, part)
		if by := site.frozenBy(t); by != "system" {
			t.Fatalf("frozen by %q", by)
		}
		matters := openMatters(t, site.s, site.order.ID)
		if matters[AttentionPartRefund] != partLostWords || matters[AttentionDispute] != "needs_response" || matters[AttentionFrozen] == "" {
			t.Fatalf("the matters: %q", matters)
		}
		if got := must(site.s.GetOrder(site.order.ID)); got.State != OrderPaid {
			t.Fatalf("the order: %s", got.State)
		}
		won := disputeObject(t, "dispute-list-lost.json", site.session, func(o map[string]any) { o["id"], o["status"] = second, "won" })
		site.dispute(t, "evt_fix5_part_won", "charge.dispute.closed", won, part)
		if by := site.frozenBy(t); by != "system" {
			t.Fatalf("the other dispute won, a part lost: frozen by %q", by)
		}
		if words := openMatters(t, site.s, site.order.ID)[AttentionFrozen]; !strings.Contains(words, "a dispute was lost") {
			t.Fatalf("the freeze's matter: %q", words)
		}
		site.unchanged(t, "lost in part")
	})
}

// daily is the next day's confirmation by reconciliation (the order's last check moved back a day).
func (site *fifthSite) daily(t *testing.T) {
	t.Helper()
	if _, err := site.s.DB().Exec("UPDATE store_orders SET checked=? WHERE id=?", site.s.Now()-2*86400, site.order.ID); err != nil {
		t.Fatal(err)
	}
	if r := must(site.s.Reconcile(t.Context(), site.handler.Payments, must(LoadConfig(site.dir)), "reconcile:test")); r.Confirmed != 1 {
		t.Fatalf("the daily confirmation did not ask: %+v", r)
	}
}

// 3. The operator can always step in. His unfreeze during an open dispute holds: the panels are
// answered again at once, and the same dispute never freezes the member again -- not at the daily
// confirmation, not at a repeated notification, not when it is lost (whose reversal is applied as
// before); a dispute with another id freezes again. Before the fix the next confirmation froze the
// member again.
func TestTheOperatorsUnfreezeHolds(t *testing.T) {
	site := newFifthSite(t)
	open := disputeObject(t, "dispute-list-open.json", site.session, func(map[string]any) {})
	site.dispute(t, "evt_fix5_hold_open", "charge.dispute.created", open)
	if site.frozenBy(t) != "system" {
		t.Fatal("not frozen")
	}
	if err := site.s.Unfreeze("operator:test", "the customer called; we wait for the bank", site.member); err != nil {
		t.Fatal(err)
	}
	for id := range site.panels {
		if err := site.refresh(id); err != nil {
			t.Fatalf("a panel after the operator's unfreeze: %v", err)
		}
	}
	if matters := openMatters(t, site.s, site.order.ID); matters[AttentionFrozen] != "" {
		t.Fatalf("the freeze's matter stayed open after unfreeze: %q", matters)
	}
	site.daily(t)
	if by := site.frozenBy(t); by != "" {
		t.Fatalf("the daily confirmation froze again (%s)", by)
	}
	site.dispute(t, "evt_fix5_hold_again", "charge.dispute.updated", open)
	if by := site.frozenBy(t); by != "" {
		t.Fatalf("a repeated notification froze again (%s)", by)
	}
	lost := disputeObject(t, "dispute-list-lost.json", site.session, func(map[string]any) {})
	site.dispute(t, "evt_fix5_hold_lost", "charge.dispute.closed", lost)
	if by := site.frozenBy(t); by != "" {
		t.Fatalf("the held dispute's loss froze again (%s)", by)
	}
	if got := must(site.s.GetOrder(site.order.ID)); got.State != OrderRefunded || site.expires() != site.order.PreviousExpires {
		t.Fatalf("the loss was not applied as before: %s", got.State)
	}
	second := disputeObject(t, "dispute-list-open.json", site.session, func(o map[string]any) { o["id"] = "du_7Ezg57T19HBe07QIp95RBoi6" })
	site.dispute(t, "evt_fix5_hold_second", "charge.dispute.created", second, lost)
	if by := site.frozenBy(t); by != "system" {
		t.Fatalf("a new dispute id: frozen by %q", by)
	}
}

// 3. The operator's freeze: the same effect (both panels refused, no checkout), marked as his,
// listed with who, since when and why (orders -attention; check-db without names), and a won
// dispute never lifts it -- only his unfreeze does. Before the fix there was no such command.
func TestTheOperatorsFreezeSurvivesAWonDispute(t *testing.T) {
	site := newFifthSite(t)
	if err := site.s.FreezeByHand("operator:test", "", site.member); err != ErrInvalidRequest {
		t.Fatalf("a freeze without a reason: %v", err)
	}
	if err := site.s.FreezeByHand("operator:test", "card testing from this account", site.member); err != nil {
		t.Fatal(err)
	}
	for id := range site.panels {
		if err := site.refresh(id); err != ErrInvalidActivation {
			t.Fatalf("a panel of a member the operator froze: %v", err)
		}
	}
	if _, err := site.s.QuoteFor(site.member, site.licence.ID); err != ErrAccountFrozen {
		t.Fatalf("checkout: %v", err)
	}
	open := disputeObject(t, "dispute-list-open.json", site.session, func(map[string]any) {})
	site.dispute(t, "evt_fix5_op_open", "charge.dispute.created", open)
	won := disputeObject(t, "dispute-list-lost.json", site.session, func(o map[string]any) { o["status"] = "won" })
	site.dispute(t, "evt_fix5_op_won", "charge.dispute.closed", won)
	if by := site.frozenBy(t); by != "operator" {
		t.Fatalf("after a won dispute: frozen by %q", by)
	}
	freezes := must(site.s.Freezes())
	if len(freezes) != 1 || !strings.Contains(freezes[0].Line(), "(buyer@example.com) frozen by the operator (test) since "+day(site.s.Now())+": card testing from this account; lifted only by membership unfreeze") {
		t.Fatalf("orders -attention: %+v", freezes)
	}
	report := must(CheckDB(filepath.Join(site.dir, "members.sqlite"), must(LoadConfig(site.dir)).SigningKey, site.s.Now()))
	if len(report.FrozenLines) != 1 || report.FrozenLines[0] != "frozen by the operator since "+day(site.s.Now())+": the operator's reason (membership orders -attention shows it)" || report.FrozenByOperator != 1 {
		t.Fatalf("check-db: %+v", report.FrozenLines)
	}
	if err := site.s.Unfreeze("operator:test", "settled with the customer", site.member); err != nil {
		t.Fatal(err)
	}
	if by := site.frozenBy(t); by != "" {
		t.Fatalf("after the unfreeze: %q", by)
	}
	site.unchanged(t, "frozen and unfrozen by the operator")
	whys := map[string]string{}
	for _, l := range must(site.s.Audit(memberActor(site.member))) {
		whys[l.Action] = l.Why
	}
	if whys["member_frozen"] != "card testing from this account" || !strings.HasPrefix(whys["member_unfrozen"], "settled with the customer") {
		t.Fatalf("the log: %q", whys)
	}
}

// 4. Our own refund freezes nobody: the operator's refund and a refund made in the provider's
// Dashboard take back exactly as before this round (only the unused part of that payment's own term
// while a later paid year stands; later terms stay, moved back), the member is not frozen and every
// panel is answered. Before and after this round's points 1-3 the same; it fails if a refund is
// ever read as a dispute.
func TestOurOwnRefundFreezesNobody(t *testing.T) {
	t.Run("the operator's refund", func(t *testing.T) {
		site := newFifthSite(t)
		if _, _, err := site.s.OperatorRefund(t.Context(), site.handler.Payments, must(LoadConfig(site.dir)), "operator:test", site.order.ID, "an exceptional refund"); err != nil {
			t.Fatal(err)
		}
		if got := must(site.s.GetOrder(site.order.ID)); got.State != OrderRefunded || site.expires() != site.order.PreviousExpires {
			t.Fatalf("the refund: %s", got.State)
		}
		if by := site.frozenBy(t); by != "" {
			t.Fatalf("our refund froze the member (%s)", by)
		}
		for id := range site.panels {
			if err := site.refresh(id); err != nil {
				t.Fatalf("a panel after our refund: %v", err)
			}
		}
	})
	t.Run("a Dashboard refund", func(t *testing.T) {
		site := newFifthSite(t)
		site.refundedAtStripe(site.session)
		if got := must(site.s.GetOrder(site.order.ID)); got.State != OrderRefunded || site.frozenBy(t) != "" {
			t.Fatalf("the Dashboard refund: %s, frozen by %q", got.State, site.frozenBy(t))
		}
		for id := range site.panels {
			if err := site.refresh(id); err != nil {
				t.Fatalf("a panel after the Dashboard refund: %v", err)
			}
		}
	})
	t.Run("a later paid year stands", func(t *testing.T) {
		f := newStore(t)
		f.h.now = f.expires(f.licence.ID) + 86400
		first := must(f.s.CreateOrder(f.member, f.licence.ID, ChargingTest))
		first = must(f.s.ApplyFact(first.ID, "stripe", "provider:stripe", paid(first, "pi_1")))
		later := must(f.s.CreateOrder(f.member, f.licence.ID, ChargingTest))
		later = must(f.s.ApplyFact(later.ID, "stripe", "provider:stripe", paid(later, "pi_2")))
		f.h.now = first.GrantedFrom + (first.GrantedTo-first.GrantedFrom)/2
		end := f.expires(f.licence.ID)
		refund := paid(first, "pi_1")
		refund.Outcome, refund.RefundedMinor = payment.OutcomeRefunded, first.AmountMinor
		must(f.s.ApplyFact(first.ID, "stripe", "provider:stripe", refund))
		taken := first.GrantedTo - f.h.now
		moved := must(f.s.GetOrder(later.ID))
		if f.expires(f.licence.ID) != end-taken || moved.State != OrderPaid || moved.GrantedTo != later.GrantedTo-taken || moved.GrantedTo-moved.GrantedFrom != later.GrantedTo-later.GrantedFrom {
			t.Fatalf("only the unused part: end %d want %d; the later term %+v", f.expires(f.licence.ID), end-taken, moved)
		}
		if frozen := must(f.s.MemberFreeze(f.member)); frozen != nil {
			t.Fatalf("our refund froze the member: %+v", frozen)
		}
	})
}

// apply is the operator's `membership apply` of the order's proposal.
func (site *fifthSite) apply(t *testing.T) (string, error) {
	t.Helper()
	return site.s.ApplyProposal(t.Context(), site.handler.Payments, must(LoadConfig(site.dir)), "operator:test", site.order.ID, "looked at it")
}

// 8. The switch "by itself / ask me" (the owner: "otomatik / bana sor"). In "ask", a bank's dispute
// changes no member and no licence by itself -- not at its opening, not when it is won, not when it
// is lost (the lost payment's reversal is not applied either); the fact is recorded and the matter
// carries the proposed action. `apply` does exactly what "auto" would have done, each time. The mode
// change has its audit row. Before the fix there was no such switch.
func TestAskModeProposesAndApplyDoesWhatAutoDoes(t *testing.T) {
	site := newFifthSite(t)
	if err := site.s.SetDisputeMode("operator:test", DisputeModeAsk, "the owner wants to decide"); err != nil {
		t.Fatal(err)
	}
	modeLogged := false
	for _, l := range must(site.s.Audit("store")) {
		modeLogged = modeLogged || (l.Action == "dispute_mode" && l.Before == "auto" && l.After == "ask" && l.Why == "the owner wants to decide")
	}
	if !modeLogged || must(site.s.DisputeMode()) != DisputeModeAsk {
		t.Fatal("the mode change is not in the log")
	}
	proposal := func() string { t.Helper(); return openMatters(t, site.s, site.order.ID)[AttentionProposal] }
	// Open: nothing changes; proposed: freeze.
	open := disputeObject(t, "dispute-list-open.json", site.session, func(map[string]any) {})
	site.dispute(t, "evt_fix5_ask_open", "charge.dispute.created", open)
	if by := site.frozenBy(t); by != "" {
		t.Fatalf("ask: an open dispute froze the member (%s)", by)
	}
	for id := range site.panels {
		if err := site.refresh(id); err != nil {
			t.Fatalf("ask: a panel was refused: %v", err)
		}
	}
	site.unchanged(t, "ask, open")
	if p := proposal(); !strings.HasPrefix(p, "proposed: freeze this member (a payment was disputed: needs_response) -- membership apply") {
		t.Fatalf("ask: the proposal: %q", p)
	}
	site.dispute(t, "evt_fix5_ask_open_again", "charge.dispute.updated", open) // the same plan: no new line
	if words, err := site.apply(t); err != nil || site.frozenBy(t) != "system" || !strings.HasPrefix(words, "freeze this member") {
		t.Fatalf("apply the freeze: %q %v (frozen by %q)", words, err, site.frozenBy(t))
	}
	if matters := openMatters(t, site.s, site.order.ID); matters[AttentionProposal] != "" || !strings.HasPrefix(matters[AttentionFrozen], "account frozen by itself: a payment was disputed") {
		t.Fatalf("after apply: %q", matters)
	}
	// Lost: the order stays paid, the licence's end and the freeze as they are; proposed: the
	// reversal and the freeze kept. Applied: exactly the reversal "auto" makes.
	end := site.expires()
	lost := disputeObject(t, "dispute-list-lost.json", site.session, func(map[string]any) {})
	site.dispute(t, "evt_fix5_ask_lost", "charge.dispute.closed", lost)
	if got := must(site.s.GetOrder(site.order.ID)); got.State != OrderPaid || site.expires() != end || site.frozenBy(t) != "system" {
		t.Fatalf("ask: a lost dispute changed the order (%s) or the licence", got.State)
	}
	if p := proposal(); !strings.HasPrefix(p, "proposed: take back the lost payment's term (reversed) and keep the member frozen (a dispute it waited for was lost)") {
		t.Fatalf("ask: the lost dispute's proposal: %q", p)
	}
	if _, err := site.apply(t); err != nil {
		t.Fatal(err)
	}
	if got := must(site.s.GetOrder(site.order.ID)); got.State != OrderRefunded || site.expires() != site.order.PreviousExpires || site.frozenBy(t) != "system" {
		t.Fatalf("apply the reversal: order %s, end %d want %d", got.State, site.expires(), site.order.PreviousExpires)
	}
	if words := openMatters(t, site.s, site.order.ID)[AttentionFrozen]; !strings.Contains(words, "the account stays frozen") {
		t.Fatalf("the freeze's matter after apply: %q", words)
	}
	applied := 0
	for _, l := range must(site.s.Audit(site.order.ID)) {
		if l.Action == "proposal_applied" && l.Actor == "operator:test" && l.Why == "looked at it" {
			applied++
		}
	}
	if applied != 2 {
		t.Fatalf("%d applications in the log", applied)
	}
}

// 8. In "ask", a won dispute lifts nothing by itself (proposed: lift); `apply` after the dispute's
// state moved on applies nothing and says why; `attend` closes a proposal without applying; a
// refund is applied at once as in "auto". Changing the mode changes nothing that already happened.
func TestAskModeWonMovedOnAndRefund(t *testing.T) {
	site := newFifthSite(t)
	open := disputeObject(t, "dispute-list-open.json", site.session, func(map[string]any) {})
	site.dispute(t, "evt_fix5_ask2_open", "charge.dispute.created", open) // auto: frozen
	if err := site.s.SetDisputeMode("operator:test", DisputeModeAsk, "decide by hand"); err != nil {
		t.Fatal(err)
	}
	if site.frozenBy(t) != "system" {
		t.Fatal("the mode change lifted a freeze")
	}
	won := disputeObject(t, "dispute-list-lost.json", site.session, func(o map[string]any) { o["status"] = "won" })
	site.dispute(t, "evt_fix5_ask2_won", "charge.dispute.closed", won)
	if site.frozenBy(t) != "system" || !strings.HasPrefix(openMatters(t, site.s, site.order.ID)[AttentionProposal], "proposed: lift the freeze") {
		t.Fatalf("ask: a won dispute: frozen by %q, %q", site.frozenBy(t), openMatters(t, site.s, site.order.ID))
	}
	// The provider now shows a new dispute open (no notification yet): the proposal has moved on.
	second := disputeObject(t, "dispute-list-open.json", site.session, func(o map[string]any) { o["id"] = "du_7Ezg57T19HBe07QIp95RBoi6" })
	site.stripe.mu.Lock()
	site.stripe.sessions[site.session].disputeList = disputeList(t, second, won)
	site.stripe.mu.Unlock()
	_, err := site.apply(t)
	if _, moved := err.(ErrMovedOn); !moved || !strings.Contains(err.Error(), "nothing was applied") || site.frozenBy(t) != "system" {
		t.Fatalf("apply after the dispute moved on: %v (frozen by %q)", err, site.frozenBy(t))
	}
	if _, err := site.s.Attend("operator:test", site.order.ID, AttentionProposal, "leave it frozen"); err != nil {
		t.Fatal(err)
	}
	if _, err := site.apply(t); err == nil || !strings.Contains(err.Error(), "no proposal is open") {
		t.Fatalf("apply after attend: %v", err)
	}
	// Our own refund: applied at once in "ask" too, no proposal.
	refunds := newFifthSite(t)
	if err := refunds.s.SetDisputeMode("operator:test", DisputeModeAsk, "decide by hand"); err != nil {
		t.Fatal(err)
	}
	refunds.refundedAtStripe(refunds.session)
	if got := must(refunds.s.GetOrder(refunds.order.ID)); got.State != OrderRefunded || refunds.expires() != refunds.order.PreviousExpires || openMatters(t, refunds.s, refunds.order.ID)[AttentionProposal] != "" {
		t.Fatalf("ask: our refund: %s", got.State)
	}
	if err := refunds.s.SetDisputeMode("operator:test", DisputeModeAsk, "again"); err == nil {
		t.Fatal("the same mode again was accepted")
	}
}

// 5. The member's pages, EN and TR, in plain words: the account home's notice (why; that the servers
// and what they host keep running; what the member can do), the licence card's line and state, the
// order's page; no "Buy" or "Renew" while frozen, and the renewal page answers with the refusal. A
// lost dispute's notice no longer tells the member to withdraw it; the operator's freeze says
// CelikPanel froze it. Before the fix the pages said nothing of a freeze.
func TestTheFrozenMembersPages(t *testing.T) {
	site := newFifthSite(t)
	open := disputeObject(t, "dispute-list-open.json", site.session, func(map[string]any) {})
	site.dispute(t, "evt_fix5_pages_open", "charge.dispute.created", open)
	words := map[string]struct{ why, common, act, card, state string }{
		"en": {"Your account is frozen because your bank reported a dispute on one of your payments.",
			"While it is frozen, your licenses cannot be used: the panel on their servers stays closed; nothing can be bought or renewed, and no license can be created, released from its server or given a new key. The servers and everything they host (sites, mail, DNS) keep running.",
			"You can withdraw the dispute at your bank, or write to us through the contact route in the website's Support section. <a href=\"/#destek\">Support</a>",
			"Frozen with your account: this license cannot be used for now; the server and its sites, mail and DNS keep running.", ">Frozen</span>"},
		"tr": {"Bankanız ödemelerinizden biri için itiraz bildirdiği için hesabınız donduruldu.",
			"Hesap donukken lisanslarınız kullanılamaz: sunucularındaki panel kapalı kalır; satın alma ya da yenileme yapılamaz, lisans oluşturulamaz, sunucusundan ayrılamaz ve anahtarı değiştirilemez. Sunucular ve barındırdıkları her şey (siteler, e-posta, DNS) çalışmaya devam eder.",
			"İtirazı bankanızdan geri çekebilir ya da websitesinin Destek bölümündeki iletişim yolundan bize yazabilirsiniz. <a href=\"/#destek\">Destek</a>",
			"Hesabınızla birlikte donduruldu: bu lisans şu an kullanılamaz; sunucu, siteler, e-posta ve DNS çalışmaya devam eder.", ">Donduruldu</span>"},
	}
	for lang, w := range words {
		_, _, home := site.page(http.MethodGet, "lang="+lang, nil)
		notice := w.why + " " + w.common + " " + w.act
		if !strings.Contains(home, notice) || strings.Count(home, w.card) != 2 || strings.Count(home, w.state) != 2 ||
			strings.Contains(home, "action=buy") || strings.Contains(home, "action=renew") ||
			// Seventh round, 4c: nor Create licence, Change server / IP or Replace key.
			strings.Contains(home, "action=issue") || strings.Contains(home, "action=release") || strings.Contains(home, "action=rotate") {
			t.Fatalf("%s: the home page of a frozen member:\n%s\nwant %s", lang, home, notice)
		}
		_, _, order := site.page(http.MethodGet, "action=order&id="+site.order.ID+"&lang="+lang, nil)
		if !strings.Contains(order, notice) {
			t.Fatalf("%s: the order page:\n%s", lang, order)
		}
		_, _, renew := site.page(http.MethodGet, "action=renew&id="+site.second.ID+"&lang="+lang, nil)
		if !strings.Contains(renew, map[string]string{"en": "Your account is frozen, so nothing can be bought or renewed now.", "tr": "Hesabınız donduruldu; bu yüzden şu an satın alma ya da yenileme yapılamaz."}[lang]) {
			t.Fatalf("%s: the renewal page:\n%s", lang, renew)
		}
	}
	// Sixth round, 3: nothing the freeze makes untrue. The paid order's page gives no new date to a
	// server; an open or a not-started checkout is not continued (nor "open until"); a licence that
	// ended still says when (on its card and on the order's page), with what is true while frozen.
	for lang, w := range map[string]struct{ newDate, runs string }{
		"en": {"Your server receives the new date at its next license check.", "Your license runs until "},
		"tr": {"Sunucunuz yeni tarihi bir sonraki lisans kontrolünde alır.", " tarihine kadar geçerli."},
	} {
		if _, _, order := site.page(http.MethodGet, "action=order&id="+site.order.ID+"&lang="+lang, nil); strings.Contains(order, w.newDate) || !strings.Contains(order, w.runs) {
			t.Fatalf("%s: a frozen member's paid order page:\n%s", lang, order)
		}
	}
	freeze := must(site.s.MemberFreeze(site.member))
	for _, checkout := range []string{CheckoutOpen, CheckoutNotStarted} {
		for lang, nothing := range map[string]string{"en": "Nothing has been charged.", "tr": "Hiçbir ücret alınmadı."} {
			o := Order{LicenseID: site.second.ID, AmountMinor: 9900, Currency: "USD", State: OrderCreated, Created: site.s.Now(), Expires: site.s.Now() + 3600}
			view := &page{lang: lang, now: site.s.Now(), store: &storePage{order: &o, checkout: checkout, freeze: freeze}}
			var b strings.Builder
			view.orderPage(&b)
			html := b.String()
			for _, untrue := range []string{"continue on the same payment page", "it stays open until", "Continue to payment", "Waiting for your payment",
				"aynı ödeme sayfasından devam edin", "tarihine kadar açık kalır", "Ödemeye geç", "Ödemeniz bekleniyor"} {
				if strings.Contains(html, untrue) {
					t.Fatalf("%s, %s: a frozen member's unpaid order says %q:\n%s", lang, checkout, untrue, html)
				}
			}
			if !strings.Contains(html, nothing) {
				t.Fatalf("%s, %s: %s", lang, checkout, html)
			}
		}
	}
	ended := site.s.Now() - 86400
	// Created before it ended (seventh round, 4b: a licence whose end is not after its creation and
	// has no paid year is one that awaits its payment).
	if _, err := site.s.DB().Exec("UPDATE licenses SET expires=?,created=? WHERE id=?", ended, ended-365*86400, site.second.ID); err != nil {
		t.Fatal(err)
	}
	lapsed := map[string]string{
		"en": "The panel on that server stays closed; nothing can be bought or renewed while your account is frozen. The server and its sites, mail and DNS keep running.",
		"tr": "O sunucudaki panel kapalı kalır; hesabınız donukken satın alma ya da yenileme yapılamaz. Sunucu, siteler, e-posta ve DNS çalışmaya devam eder.",
	}
	for lang, card := range map[string]string{"en": "Ended on " + day(ended) + ". " + lapsed["en"], "tr": day(ended) + " tarihinde sona erdi. " + lapsed["tr"]} {
		if _, _, home := site.page(http.MethodGet, "lang="+lang, nil); !strings.Contains(home, card) || strings.Count(home, words[lang].card) != 1 {
			t.Fatalf("%s: a frozen member's ended licence:\n%s", lang, home)
		}
	}
	if _, err := site.s.DB().Exec("UPDATE licenses SET expires=? WHERE id=?", ended, site.licence.ID); err != nil {
		t.Fatal(err)
	}
	for lang, want := range map[string]string{"en": "Your license ended on " + day(ended) + ". " + lapsed["en"], "tr": "Lisansınız " + day(ended) + " tarihinde sona erdi. " + lapsed["tr"]} {
		if _, _, order := site.page(http.MethodGet, "action=order&id="+site.order.ID+"&lang="+lang, nil); !strings.Contains(order, want) {
			t.Fatalf("%s: a frozen member's order page of an ended licence:\n%s", lang, order)
		}
	}

	// Lost: no withdrawing any more.
	lost := disputeObject(t, "dispute-list-lost.json", site.session, func(map[string]any) {})
	site.dispute(t, "evt_fix5_pages_lost", "charge.dispute.closed", lost)
	for lang, want := range map[string]string{
		"en": "Your account is frozen because a payment was taken back through a dispute at your bank. " + words["en"].common + " Write to us through the contact route in the website's Support section.",
		"tr": "Ödemelerinizden biri bankanızdaki bir itirazla geri alındığı için hesabınız donduruldu. " + words["tr"].common + " Websitesinin Destek bölümündeki iletişim yolundan bize yazın.",
	} {
		if _, _, home := site.page(http.MethodGet, "lang="+lang, nil); !strings.Contains(home, want) || strings.Contains(home, "withdraw") {
			t.Fatalf("%s: after the loss:\n%s", lang, home)
		}
	}
	// The operator's freeze.
	if err := site.s.FreezeByHand("operator:test", "checking", site.member); err != nil {
		t.Fatal(err)
	}
	for lang, want := range map[string]string{
		"en": "Your account was frozen by CelikPanel. " + words["en"].common + " Write to us",
		"tr": "Hesabınız CelikPanel tarafından donduruldu. " + words["tr"].common + " Websitesinin Destek",
	} {
		if _, _, home := site.page(http.MethodGet, "lang="+lang, nil); !strings.Contains(home, want) {
			t.Fatalf("%s: the operator's freeze:\n%s", lang, home)
		}
	}
	// Lifted: the pages are as before.
	if err := site.s.Unfreeze("operator:test", "settled", site.member); err != nil {
		t.Fatal(err)
	}
	if _, _, home := site.page(http.MethodGet, "lang=en", nil); strings.Contains(home, "frozen") || strings.Contains(home, "Frozen") {
		t.Fatalf("after the unfreeze:\n%s", home)
	}
}

// 9. A dispute whose notification never came, on an order far outside the recheck window (no
// matter open, so it is not asked about by itself), is learnt by the next daily run's one read of
// the account's disputes, and freezes the member; a second run the same day reads nothing again;
// the dispute WON, with no notification, is learnt by the daily question about the order and lifts
// the freeze. A listed dispute of a payment of no order of ours freezes nobody and is an operator
// line; a list that cannot be read is an operator line and changes nothing. Before the fix the store
// never learnt the dispute.
func TestALostDisputeNotificationIsLearntByTheDailyList(t *testing.T) {
	site := newFifthSite(t)
	config := must(LoadConfig(site.dir))
	reconcile := func() ReconcileReport {
		t.Helper()
		return must(site.s.Reconcile(t.Context(), site.handler.Payments, config, "reconcile:test"))
	}
	late := site.s.Now() + RecheckWindow + 10*86400
	site.at(late)
	if r := reconcile(); r.Confirmed != 0 || site.frozenBy(t) != "" {
		t.Fatalf("nothing disputed yet: %+v", r)
	}
	open := disputeObject(t, "dispute-list-open.json", site.session, func(map[string]any) {})
	site.stripe.mu.Lock()
	site.stripe.sessions[site.session].disputed, site.stripe.sessions[site.session].disputeList = true, disputeList(t, open)
	site.stripe.listExtra = []string{`{"id":"du_unknownpayment","object":"dispute","charge":"ch_unknown","payment_intent":"pi_unknown","amount":9900,"currency":"usd","status":"needs_response"}`}
	site.stripe.mu.Unlock()
	if site.s.dueOrdersHas(t, site.order.ID) {
		t.Fatal("the old order is asked about by itself")
	}
	site.at(late + 86400)
	r := reconcile()
	if by := site.frozenBy(t); by != "system" || r.Confirmed != 1 || len(r.UnknownDisputes) != 1 || r.UnknownDisputes[0] != "du_unknownpayment" {
		t.Fatalf("the daily list: frozen by %q, %+v", by, r)
	}
	site.stripe.mu.Lock()
	listed := site.stripe.listed
	site.stripe.mu.Unlock()
	r = reconcile()
	site.stripe.mu.Lock()
	again := site.stripe.listed
	site.stripe.mu.Unlock()
	if r.Confirmed != 0 || again != listed {
		t.Fatalf("a second run the same day: %+v (listed %d, was %d)", r, again, listed)
	}
	var freezes int
	if err := site.s.DB().QueryRow("SELECT COUNT(*) FROM store_freezes").Scan(&freezes); err != nil || freezes != 1 {
		t.Fatalf("%d freezes", freezes)
	}
	// Won, no notification: the frozen member's disputed order has its matter and is asked daily.
	if matters := openMatters(t, site.s, site.order.ID); matters[AttentionDispute] != "needs_response" {
		t.Fatalf("the disputed order's matter: %q", matters)
	}
	won := disputeObject(t, "dispute-list-lost.json", site.session, func(o map[string]any) { o["status"] = "won" })
	site.stripe.mu.Lock()
	site.stripe.sessions[site.session].disputeList = disputeList(t, won)
	site.stripe.listDown = true // and the account's list fails that day
	site.stripe.mu.Unlock()
	site.at(late + 2*86400 + 60)
	r = reconcile()
	if by := site.frozenBy(t); by != "" || !strings.Contains(r.DisputeList, "could not be read") {
		t.Fatalf("a won dispute learnt by the daily question: frozen by %q; %q", by, r.DisputeList)
	}
}

// dueOrdersHas says whether reconciliation would ask about an order now.
func (s *Service) dueOrdersHas(t *testing.T, id string) bool {
	t.Helper()
	for _, o := range must(s.dueOrders()) {
		if o.ID == id {
			return true
		}
	}
	return false
}
