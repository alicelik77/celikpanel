package membership

// A bank dispute freezes the member (the fifth round; the owner's rule of 29 November 2026, his
// words translated: "When the money comes the system works; when the money goes back it stops. But
// we can step in when we want." -- "The account that disputes last year's payment is frozen, so
// this year's and next year's services freeze too: what belongs to that person must freeze." --
// "We do not touch the server.").
//
// A freeze is the member's, not a licence's. While one is open, every licence of the member is
// refused to its panel -- a refresh is answered invalid_activation and an activation
// invalid_license, the codes today's panels already treat as an explicit rejection (their screens
// close until a licence is entered again; hosted services keep running) -- and no checkout,
// renewal or free renewal starts. Nothing of the licences changes: no date, no binding, no
// generation, no row. A freeze is therefore not a revocation (the generation rule is for those):
// when it is lifted, every panel gets its receipt again at its next check, with the token it holds.
//
// Only a confirmed fact freezes (ApplyFact, in the transaction that records it): an unreadable or
// thin notification, an unconfirmed order or a dispute whose amount cannot be read never reaches
// it (the "unconfirmed" matter is the path there).

import (
	"context"
	"database/sql"
	"errors"
	"sort"
	"strconv"
	"strings"

	"github.com/alicelik/celikpanel/internal/payment"
)

// ErrAccountFrozen: the member is frozen; nothing can be bought or renewed until it is lifted.
const ErrAccountFrozen Problem = "account_frozen"

// ErrFrozenLicences: the member is frozen; no licence is created (nor a trial started), released
// from its server or given a new key until it is lifted (sixth round, 6a). A key replaced during a
// freeze would keep the panel from opening by itself after the lift.
const ErrFrozenLicences Problem = "account_frozen_licences"

// AttentionFrozen is the operator's matter of a freeze the system made: one per freeze, on the
// order whose dispute made it; open until the operator's `attend` (or `unfreeze`).
const AttentionFrozen = "account_frozen"

// AttentionPaidFrozen is the operator's matter of a payment that arrived for a frozen member (a
// checkout that was already open at the provider): recorded and granted as any payment; the
// operator decides whether to lift the freeze or refund it (sixth round, 6b).
const AttentionPaidFrozen = "paid_while_frozen"

// FreezeDisputed is the reason of every freeze the system makes.
const FreezeDisputed = "a payment was disputed"

// FreezeLost is what the operator is told of a freeze made on a dispute first seen already lost
// (sixth round, 2): the money has gone.
const FreezeLost = "a payment was taken back through a lost dispute"

// closedDisputes are the statuses payment.DisputeOpen calls final, for SQL.
const closedDisputes = "('lost','won','warning_closed','prevented')"

// freezingOpen is, for SQL over store_disputes d, a dispute that is open and is not an inquiry: the
// disputes that freeze a member and keep a freeze (sixth round, 1). An inquiry (warning_*) is the
// bank asking about a payment; no money has left us, so it stays what it was before the fifth round:
// an operator matter. It never freezes, never keeps a freeze and is never held by an unfreeze, so
// that the inquiry, once it becomes a real dispute (under its own id or a new one), still freezes.
const freezingOpen = "d.status NOT IN " + closedDisputes + " AND substr(d.status,1,8)<>'warning_'"

// freezes says whether a dispute's status freezes a member: open, and not an inquiry.
func freezes(status string) bool {
	return payment.DisputeOpen(status) && !payment.DisputeInquiry(status)
}

// Freeze is one open freeze of a member.
type Freeze struct {
	ID         int64
	Member     int64
	Email      string
	ByOperator bool
	Actor      string
	Reason     string
	OrderID    string // the order whose dispute made it ("" for the operator's)
	At         int64
	LostNoted  int64 // when the system noted that a dispute it answers was lost (0: not yet)
	// Open and Lost count the disputes it answers that are still open, and that were lost.
	Open, Lost int
}

const freezeColumns = "f.id,f.member_id,COALESCE((SELECT email FROM members m WHERE m.id=f.member_id),''),f.by_operator,f.actor,f.reason,COALESCE(f.order_id,''),f.at,COALESCE(f.lost_noted,0)," +
	"(SELECT COUNT(*) FROM store_freeze_disputes fd JOIN store_disputes d ON d.provider=fd.provider AND d.dispute_id=fd.dispute_id WHERE fd.freeze_id=f.id AND " + freezingOpen + ")," +
	"(SELECT COUNT(*) FROM store_freeze_disputes fd JOIN store_disputes d ON d.provider=fd.provider AND d.dispute_id=fd.dispute_id WHERE fd.freeze_id=f.id AND d.status='lost')"

func scanFreeze(scan func(...any) error) (Freeze, error) {
	var f Freeze
	var byOperator int
	err := scan(&f.ID, &f.Member, &f.Email, &byOperator, &f.Actor, &f.Reason, &f.OrderID, &f.At, &f.LostNoted, &f.Open, &f.Lost)
	f.ByOperator = byOperator == 1
	return f, err
}

// memberFrozen says whether a member has an open freeze (false when the file has no freezes).
func (s *Service) memberFrozen(ctx context.Context, q querier, member int64) (bool, error) {
	if !s.hasFreezes {
		return false, nil
	}
	var n int
	err := q.QueryRowContext(ctx, "SELECT COUNT(*) FROM store_freezes WHERE member_id=? AND lifted IS NULL", member).Scan(&n)
	return n > 0, err
}

// openFreeze is a member's open freeze, or nil.
func (s *Service) openFreeze(ctx context.Context, q querier, member int64) (*Freeze, error) {
	f, err := scanFreeze(q.QueryRowContext(ctx, "SELECT "+freezeColumns+" FROM store_freezes f WHERE f.member_id=? AND f.lifted IS NULL", member).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &f, nil
}

// MemberFreeze is a member's open freeze (nil when there is none, or no store).
func (s *Service) MemberFreeze(member int64) (*Freeze, error) {
	if !s.hasFreezes || !s.StoreReady() {
		return nil, nil
	}
	return s.openFreeze(context.Background(), s.db, member)
}

// Freezes lists the open freezes, oldest first (the operator's `orders -attention`).
func (s *Service) Freezes() ([]Freeze, error) {
	if !s.StoreReady() {
		return nil, ErrStoreNotReady
	}
	rows, err := s.db.QueryContext(context.Background(), "SELECT "+freezeColumns+" FROM store_freezes f WHERE f.lifted IS NULL ORDER BY f.at,f.id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Freeze
	for rows.Next() {
		f, err := scanFreeze(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

// recordDisputes keeps every dispute of the payment by its id with its status as the provider lists
// it now (each status change in the order's log).
func (s *Service) recordDisputes(ctx context.Context, tx *sql.Tx, o *Order, provider, actor string, fact payment.Fact, now int64) error {
	for _, d := range fact.Disputes {
		var owner, status string
		err := tx.QueryRowContext(ctx, "SELECT order_id,status FROM store_disputes WHERE provider=? AND dispute_id=?", provider, d.ID).Scan(&owner, &status)
		switch {
		case errors.Is(err, sql.ErrNoRows):
			if _, err := tx.ExecContext(ctx, "INSERT INTO store_disputes(provider,dispute_id,payment_id,order_id,member_id,status,amount_minor,first_seen,updated) VALUES(?,?,?,?,?,?,?,?,?)",
				provider, d.ID, fact.PaymentID, o.ID, o.Member, d.Status, d.AmountMinor, now, now); err != nil {
				return err
			}
		case err != nil:
			return err
		case owner != o.ID:
			return errors.New("membership: dispute " + d.ID + " belongs to another order")
		case status == d.Status:
			continue
		default:
			if _, err := tx.ExecContext(ctx, "UPDATE store_disputes SET status=?,amount_minor=?,updated=? WHERE provider=? AND dispute_id=?", d.Status, d.AmountMinor, now, provider, d.ID); err != nil {
				return err
			}
		}
		if err := s.audit(ctx, tx, actor, "dispute_seen", o.ID, status, d.Status, provider+" "+d.ID); err != nil {
			return err
		}
	}
	return nil
}

// bankPlan is what a bank's dispute, as a confirmed fact shows it now, calls for (fifth round, 1, 2
// and 8). It is computed once, by planBank; in the "auto" mode it is carried out in the same
// transaction (execBank), in "ask" it is stored as the operator's proposal and nothing of the member
// or a licence changes (propose); the operator's `apply` carries out the same plan computed again.
type bankPlan struct {
	reverse  string // "reversed" or "partly": the lost payment's taking-back not applied yet; "" none
	freeze   bool   // freeze the member (a dispute open, no freeze)
	lift     bool   // lift the system's freeze (no dispute open, none it answers lost)
	lostNote bool   // the system's freeze stays: a dispute it answers was lost (said once)
	status   string // the status of the dispute that freezes
	answer   []string
	ids      []string // every dispute of the fact the operator's unfreeze does not hold (sixth round, 5a)
	f        *Freeze
	// afterLoss: the lift comes after a loss the freeze had noted, or after a lost payment's
	// taking-back whose money has come back (seventh round, 1: Stripe, "in rare cases the status can
	// change from lost to won"; a dispute can also be withdrawn after a loss). late are the orders
	// whose term was taken back by that loss: it is not restored by itself, and each gets the
	// operator's matter AttentionLateWin.
	afterLoss bool
	late      []string
}

// key is the plan in a fixed form: a stored proposal is applied only while the plan is the same,
// and an attended one is not proposed again while it is. The disputes it is about are part of it
// (sixth round, 5a), so a new dispute on the payment is a changed plan.
func (p bankPlan) key() string {
	action := p.action()
	if action == "" || len(p.ids) == 0 {
		return action
	}
	ids := append([]string(nil), p.ids...)
	sort.Strings(ids)
	return action + "|" + strings.Join(ids, ",")
}

// action is the plan's actions alone, in a fixed form.
func (p bankPlan) action() string {
	var parts []string
	if p.reverse != "" {
		parts = append(parts, "reverse:"+p.reverse)
	}
	if p.freeze {
		parts = append(parts, "freeze")
	}
	if p.lift {
		parts = append(parts, "lift")
	}
	if p.lift && p.afterLoss {
		parts = append(parts, "late")
	}
	if p.lostNote {
		parts = append(parts, "keep")
	}
	return strings.Join(parts, ";")
}

// words is the plan in the operator's words ("" when it calls for nothing).
func (p bankPlan) words() string {
	var parts []string
	if p.reverse != "" {
		parts = append(parts, "take back the lost payment's term ("+p.reverse+")")
	}
	switch {
	case p.freeze && p.status == "lost":
		parts = append(parts, "freeze this member ("+FreezeLost+")")
	case p.freeze:
		parts = append(parts, "freeze this member ("+FreezeDisputed+": "+p.status+")")
	}
	switch {
	case p.lift && p.afterLoss:
		parts = append(parts, "lift the freeze (the dispute was won after a loss); the term taken back stays taken back")
	case p.lift:
		parts = append(parts, "lift the freeze (every dispute it waited for closed in our favour)")
	}
	if p.lostNote {
		parts = append(parts, "keep the member frozen (a dispute it waited for was lost)")
	}
	return strings.Join(parts, " and ")
}

// bankCaused says whether a fact's outcome is a bank's doing (a lost dispute's taking-back): the
// dispute mode covers it. A payment's grant and our own refunds are applied in both modes.
func bankCaused(fact payment.Fact) bool {
	return fact.Outcome == payment.OutcomeReversed || (fact.Outcome == payment.OutcomePartlyRefunded && fact.DisputeLostMinor > 0)
}

// planBank computes what the fact's disputes call for, from the store as it is (the disputes are
// recorded first; an open freeze's list of the disputes it answers is kept, in both modes).
func (s *Service) planBank(ctx context.Context, tx *sql.Tx, o *Order, provider, actor string, fact payment.Fact, now int64) (bankPlan, error) {
	var plan bankPlan
	if bankCaused(fact) {
		switch {
		case fact.Outcome == payment.OutcomeReversed && o.State != OrderRefunded:
			plan.reverse = "reversed"
		case fact.Outcome == payment.OutcomePartlyRefunded:
			var listed int
			if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM store_attention WHERE order_id=? AND kind=? AND detail=?", o.ID, AttentionPartRefund, partialDetail(fact)).Scan(&listed); err != nil {
				return plan, err
			}
			if listed == 0 {
				plan.reverse = "partly"
			}
		}
	}
	// A fact that does not list a dispute the store knows open for this order is an unexpected state,
	// never "that dispute is gone" (sixth round, 8) -- also when the fact lists other disputes beside
	// it (seventh round, 2): nothing is applied, and the caller lists the order for the operator (the
	// "unconfirmed" matter, asked about daily); the member stays as he is.
	listed := make(map[string]bool, len(fact.Disputes))
	for _, d := range fact.Disputes {
		listed[d.ID] = true
	}
	rows, err := tx.QueryContext(ctx, "SELECT d.dispute_id FROM store_disputes d WHERE d.order_id=? AND d.status NOT IN "+closedDisputes, o.ID)
	if err != nil {
		return plan, err
	}
	missing := false
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return plan, err
		}
		missing = missing || !listed[id]
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return plan, err
	}
	if missing {
		return plan, ErrDisputeNotListed
	}
	if len(fact.Disputes) == 0 {
		return plan, nil
	}
	if err := s.recordDisputes(ctx, tx, o, provider, actor, fact, now); err != nil {
		return plan, err
	}
	f, err := s.openFreeze(ctx, tx, o.Member)
	if err != nil {
		return plan, err
	}
	// open: the disputes that freeze; answer: those an open freeze answers -- the open ones and the
	// lost ones (a dispute lost in part while another is open keeps the member frozen when the other
	// closes).
	open, lost := 0, 0
	for _, d := range fact.Disputes {
		// A dispute the operator's unfreeze held never freezes this member again (fifth round, 3).
		if held, err := s.held(ctx, tx, o.Member, provider, d.ID); err != nil {
			return plan, err
		} else if held {
			continue
		}
		plan.ids = append(plan.ids, d.ID)
		switch {
		case freezes(d.Status): // an inquiry is neither counted nor answered (sixth round, 1)
			open++
			plan.answer = append(plan.answer, d.ID)
			if plan.status == "" {
				plan.status = d.Status
			}
		case d.Status == "lost":
			lost++
			plan.answer = append(plan.answer, d.ID)
		}
	}
	if f == nil {
		// A dispute seen for the first time already lost freezes too (sixth round, 2): the money has
		// gone (Stripe closes a dispute that cannot be challenged "as lost immediately when opened",
		// docs.stripe.com/disputes/how-disputes-work). A lost dispute the operator's unfreeze holds was
		// left out above.
		plan.freeze = open > 0 || lost > 0
		if open == 0 && lost > 0 {
			plan.status = "lost"
		}
		return plan, nil
	}
	// The disputes an open freeze (also the operator's) answers: every dispute of the member that is
	// open or lost while it lasts.
	for _, id := range plan.answer {
		if _, err := tx.ExecContext(ctx, "INSERT INTO store_freeze_disputes(freeze_id,provider,dispute_id) VALUES(?,?,?) ON CONFLICT DO NOTHING", f.ID, provider, id); err != nil {
			return plan, err
		}
	}
	if open > 0 || f.ByOperator {
		return plan, nil
	}
	// The end of the disputes a freeze the system made waits for (fifth round, 2). While a dispute
	// of the member is still open the freeze stays. When none is: if none of the disputes it answers
	// was lost (won, withdrawn, closed in our favour), it is lifted; if one was lost, in full or in
	// part, the member stays frozen (the lost payment's reversal applied as for any lost dispute, so
	// the records are true if the operator lifts it later). The operator's freeze is never lifted here.
	if plan.f, err = s.openFreeze(ctx, tx, o.Member); err != nil { // its counts as they are now
		return plan, err
	}
	var stillOpen int
	if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM store_disputes d WHERE d.member_id=? AND "+freezingOpen+
		" AND NOT EXISTS (SELECT 1 FROM store_freeze_holds h WHERE h.member_id=d.member_id AND h.provider=d.provider AND h.dispute_id=d.dispute_id)", o.Member).Scan(&stillOpen); err != nil {
		return plan, err
	}
	switch {
	case stillOpen > 0:
	case plan.f.Lost > 0:
		plan.lostNote = plan.f.LostNoted == 0 // said once; a later confirmation of the loss adds nothing
	default:
		plan.lift = true
		// After a loss (seventh round, 1): the money came back, but a term the loss took back is not
		// restored by itself -- the operator decides (AttentionLateWin). A payment recorded as gone back
		// whose provider now shows it with us is such an order, whichever fact lifts the freeze.
		if plan.late, err = s.lateWins(ctx, tx, plan.f.ID); err != nil {
			return plan, err
		}
		plan.afterLoss = plan.f.LostNoted != 0 || len(plan.late) > 0
	}
	return plan, nil
}

// lateWins are the orders of the disputes a freeze answers whose payment went back through a lost
// dispute (the order refunded) and whose provider now shows the money with us again (its payment no
// longer recorded as refunded or reversed): a dispute won or withdrawn after the loss.
func (s *Service) lateWins(ctx context.Context, tx *sql.Tx, freeze int64) ([]string, error) {
	rows, err := tx.QueryContext(ctx, "SELECT DISTINCT o.id FROM store_freeze_disputes fd JOIN store_disputes d ON d.provider=fd.provider AND d.dispute_id=fd.dispute_id "+
		"JOIN store_orders o ON o.id=d.order_id WHERE fd.freeze_id=? AND o.state='refunded' AND d.status<>'lost' "+
		"AND EXISTS (SELECT 1 FROM store_payments p WHERE p.order_id=o.id AND p.outcome NOT IN ('refunded','reversed')) ORDER BY o.id", freeze)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

// LateWin says whether a refunded order's payment went back through a lost dispute that was later won
// or withdrawn (seventh round, 1): the provider shows the money with us again, a dispute of it is
// known and none of them is lost. Its page says so instead of "the payment was reversed".
func (s *Service) LateWin(orderID string) (bool, error) {
	if !s.hasFreezes {
		return false, nil
	}
	var n int
	err := s.db.QueryRowContext(context.Background(), "SELECT COUNT(*) FROM store_orders o WHERE o.id=? AND o.state='refunded' "+
		"AND EXISTS (SELECT 1 FROM store_payments p WHERE p.order_id=o.id AND p.outcome NOT IN ('refunded','reversed')) "+
		"AND EXISTS (SELECT 1 FROM store_disputes d WHERE d.order_id=o.id) AND NOT EXISTS (SELECT 1 FROM store_disputes d WHERE d.order_id=o.id AND d.status='lost')", orderID).Scan(&n)
	return n > 0, err
}

// AttentionLateWin is the operator's matter of an order whose bank dispute was won or withdrawn after
// it had been lost (seventh round, 1): the money came back, the term the loss took back is not
// restored by itself; the operator decides. Open until his `attend`.
const AttentionLateWin = "late_win"

// lateWinWords is that matter: the order, what the loss took of its term, the licence's present end,
// and what the operator can do -- his decision.
func (s *Service) lateWinWords(ctx context.Context, tx *sql.Tx, o *Order, now int64) (string, error) {
	took := "nothing had been granted, so no term was taken back"
	var revokedTaken int64
	err := tx.QueryRowContext(ctx, "SELECT taken_back FROM store_revocations WHERE order_id=? ORDER BY id DESC LIMIT 1", o.ID).Scan(&revokedTaken)
	switch {
	case err == nil:
		took = daysOf(revokedTaken) + " of its term were taken back and the licence was ended (revoked)"
	case !errors.Is(err, sql.ErrNoRows):
		return "", err
	case o.GrantedFrom != 0:
		var after string
		err := tx.QueryRowContext(ctx, "SELECT after FROM store_audit WHERE target=? AND action=? ORDER BY id DESC LIMIT 1", o.ID, TimeTakenBack).Scan(&after)
		taken, perr := strconv.ParseInt(after, 10, 64)
		switch {
		case err == nil && perr == nil && taken >= 0:
			took = daysOf(taken) + " of its term of " + daysOf(o.GrantedTo-o.GrantedFrom) + " were taken back"
		case err != nil && !errors.Is(err, sql.ErrNoRows):
			return "", err
		default:
			took = "its whole term (" + daysOf(o.GrantedTo-o.GrantedFrom) + ") was taken back"
		}
	}
	var expires int64
	var revoked, removed bool
	err = tx.QueryRowContext(ctx, "SELECT COALESCE(expires,0),revoked IS NOT NULL,removed IS NOT NULL FROM licenses WHERE id=?", o.LicenseID).Scan(&expires, &revoked, &removed)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return "", err
	}
	end := "the licence " + o.LicenseID + " now runs until " + day(expires)
	switch {
	case errors.Is(err, sql.ErrNoRows) || removed:
		end = "the licence " + o.LicenseID + " was removed"
	case revoked:
		end = "the licence " + o.LicenseID + " is ended (revoked); its end stands at " + day(expires)
	case expires <= now:
		end = "the licence " + o.LicenseID + " ended on " + day(expires)
	}
	return "the money came back after a loss: the bank's dispute on this payment was lost, " + took + ", and the dispute is now won or withdrawn, so the payment is with us again; " +
		"the term taken back is NOT restored by itself; " + end + ". What you can do, your decision: give the time back (membership extend -operator NAME -licence ID -days N -reason TEXT; " +
		"if the licence was ended, first membership reinstate -operator NAME -licence ID -reason TEXT, which gives no time back); or refund the payment in the provider's Dashboard " +
		"(membership refund refuses an order recorded as reversed; such a refund is recorded and takes nothing more); membership attend closes this matter", nil
}

// execBank carries out a plan in the same transaction: the lost payment's taking-back exactly as
// before this round, the freeze, its lifting or its staying -- each in the log, and the freeze's one
// matter saying so.
func (s *Service) execBank(ctx context.Context, tx *sql.Tx, o *Order, provider, actor string, fact payment.Fact, plan bankPlan, now int64) error {
	if plan.reverse != "" {
		if err := s.applyOutcome(ctx, tx, o, actor, fact, now); err != nil {
			return err
		}
	}
	if plan.freeze {
		// Frozen on a lost dispute (sixth round, 2): the loss is noted at once, so a later
		// confirmation of it adds nothing.
		var lostNoted any
		if plan.status == "lost" {
			lostNoted = now
		}
		result, err := tx.ExecContext(ctx, "INSERT INTO store_freezes(member_id,by_operator,actor,reason,order_id,at,lost_noted) VALUES(?,0,?,?,?,?,?)", o.Member, actor, FreezeDisputed, o.ID, now, lostNoted)
		if err != nil {
			return err
		}
		id, _ := result.LastInsertId()
		for _, d := range plan.answer {
			if _, err := tx.ExecContext(ctx, "INSERT INTO store_freeze_disputes(freeze_id,provider,dispute_id) VALUES(?,?,?) ON CONFLICT DO NOTHING", id, provider, d); err != nil {
				return err
			}
		}
		if err := s.audit(ctx, tx, actor, "member_frozen", memberActor(o.Member), "", "frozen by the system", FreezeDisputed+" (order "+o.ID+")"); err != nil {
			return err
		}
		words, err := s.frozenWords(ctx, tx, o, plan.status, now)
		if err != nil {
			return err
		}
		if err := s.openAttention(ctx, tx, o.ID, actor, AttentionFrozen, words); err != nil {
			return err
		}
	}
	f := plan.f
	switch {
	case plan.lostNote:
		if _, err := tx.ExecContext(ctx, "UPDATE store_freezes SET lost_noted=? WHERE id=? AND lost_noted IS NULL", now, f.ID); err != nil {
			return err
		}
		if err := s.audit(ctx, tx, actor, "member_stays_frozen", memberActor(f.Member), "frozen by the system", "frozen by the system", "a dispute it waited for was lost"); err != nil {
			return err
		}
		return s.freezeMatter(ctx, tx, f, actor, "account frozen by itself on "+day(f.At)+": "+FreezeDisputed+"; a dispute was lost, and the lost payment's reversal was applied "+
			"as for any lost dispute (its own matters say what it took); the account stays frozen, and is lifted by itself only if the dispute is later won or withdrawn. You can leave it frozen; lift the freeze "+
			"(membership unfreeze -operator NAME -email ADDRESS -reason TEXT); or, if you decide so, refund another paid term not used yet "+
			"(membership refund -operator NAME -order ORDER -reason TEXT)")
	case plan.lift:
		result, err := tx.ExecContext(ctx, "UPDATE store_freezes SET lifted=?,lifted_by=?,lift_reason=? WHERE id=? AND lifted IS NULL", now, actor, "every dispute it waited for closed in our favour", f.ID)
		if err != nil {
			return err
		}
		if n, _ := result.RowsAffected(); n != 1 {
			return errors.New("membership: the freeze changed meanwhile")
		}
		if err := s.audit(ctx, tx, actor, "member_unfrozen", memberActor(f.Member), "frozen by the system", "not frozen", "every dispute it waited for closed in our favour"); err != nil {
			return err
		}
		lifted := "account frozen by itself on " + day(f.At) + " (" + FreezeDisputed + ") and unfrozen by itself on " + day(now)
		if !plan.afterLoss {
			return s.freezeMatter(ctx, tx, f, actor, lifted+": every dispute it waited for closed in our favour; the licences are as they were (dates unchanged; their time ran on)")
		}
		// After a loss (seventh round, 1): the lift stays (the money came back); what the loss took is
		// not restored by itself, and each such order gets its own matter, once.
		for _, id := range plan.late {
			late, err := s.orderTx(ctx, tx, id)
			if err != nil {
				return err
			}
			words, err := s.lateWinWords(ctx, tx, &late, now)
			if err != nil {
				return err
			}
			var seen int
			if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM store_attention WHERE order_id=? AND kind=?", id, AttentionLateWin).Scan(&seen); err != nil {
				return err
			}
			if seen > 0 {
				continue // said once
			}
			if err := s.openAttention(ctx, tx, id, actor, AttentionLateWin, words); err != nil {
				return err
			}
		}
		if len(plan.late) == 0 {
			return s.freezeMatter(ctx, tx, f, actor, lifted+": every dispute it waited for is now closed in our favour, after a loss had been noted; that loss changed no licence's dates")
		}
		return s.freezeMatter(ctx, tx, f, actor, lifted+": every dispute it waited for is now closed in our favour, but after a loss: the money came back, and the term the loss took back "+
			"is not restored by itself (orders "+strings.Join(plan.late, ", ")+": their matter "+AttentionLateWin+" says what you can do)")
	}
	return nil
}

// AttentionProposal is the operator's matter in the "ask" mode (fifth round, 8): what a bank's
// dispute calls for, proposed; `membership apply` carries it out, `membership attend` closes it.
const AttentionProposal = "dispute_proposal"

// Dispute modes (fifth round, 8; the owner, 29 November 2026: "otomatik / bana sor anahtarı iyi
// fikir" -- "a switch automatic / ask me is a good idea").
const (
	DisputeModeAuto = "auto" // the system acts by itself on what a bank does (the default)
	DisputeModeAsk  = "ask"  // the system proposes; the operator applies or attends
)

// disputeMode is the store's setting ("auto" when it was never set).
func disputeMode(ctx context.Context, q querier) (string, error) {
	var mode string
	err := q.QueryRowContext(ctx, "SELECT value FROM store_meta WHERE key='dispute_mode'").Scan(&mode)
	if errors.Is(err, sql.ErrNoRows) || mode != DisputeModeAsk {
		return DisputeModeAuto, nil
	}
	return mode, err
}

// DisputeMode is the store's dispute mode.
func (s *Service) DisputeMode() (string, error) {
	if !s.StoreReady() {
		return "", ErrStoreNotReady
	}
	return disputeMode(context.Background(), s.db)
}

// SetDisputeMode is the operator's switch, with a reason and an audit row holding the earlier and
// the new value. It changes nothing that already happened: proposals stay proposals, freezes stay.
func (s *Service) SetDisputeMode(actor, mode, reason string) error {
	if strings.TrimSpace(reason) == "" || (mode != DisputeModeAuto && mode != DisputeModeAsk) {
		return ErrInvalidRequest
	}
	if !s.StoreReady() {
		return ErrStoreNotReady
	}
	ctx := context.Background()
	return s.atomic(func(tx *sql.Tx) error {
		before, err := disputeMode(ctx, tx)
		if err != nil {
			return err
		}
		if before == mode {
			return errors.New("membership: bank disputes are already handled in the " + mode + " mode")
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO store_meta(key,value) VALUES('dispute_mode',?) ON CONFLICT(key) DO UPDATE SET value=excluded.value", mode); err != nil {
			return err
		}
		return s.audit(ctx, tx, actor, "dispute_mode", "store", before, mode, reason)
	})
}

// DisputeModeLine says the mode in the operator's words.
func DisputeModeLine(mode string) string {
	if mode == DisputeModeAsk {
		return "bank disputes: the operator is asked (each is proposed; membership apply carries out a proposal)"
	}
	return "bank disputes: handled by itself (membership dispute-mode ask makes the system propose instead)"
}

// propose stores a plan as the order's proposal (the "ask" mode, or an `apply` whose plan moved on):
// the matter says it; the same plan again changes nothing; a plan that calls for nothing closes an
// open proposal ("moved on").
func (s *Service) propose(ctx context.Context, tx *sql.Tx, o *Order, actor string, plan bankPlan, now int64) error {
	var current string
	var attention int64
	err := tx.QueryRowContext(ctx, "SELECT a.id,COALESCE(p.action,'') FROM store_attention a LEFT JOIN store_proposals p ON p.attention_id=a.id WHERE a.order_id=? AND a.kind=? AND a.state='open'",
		o.ID, AttentionProposal).Scan(&attention, &current)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	key := plan.key()
	if errors.Is(err, sql.ErrNoRows) && key != "" {
		// No proposal open: one the operator attended for this same plan is not opened again by the
		// next confirmation -- no new matter, no new log line (sixth round, 5a). Only the operator's
		// `attend` does that (seventh round, 3): a proposal the system withdrew ("moved on"), carried
		// out by `apply` or closed when "auto" did it by itself does not keep the same plan from being
		// proposed when it comes back. A changed plan (the dispute moved on, or another dispute)
		// proposes again.
		var last, reason string
		err := tx.QueryRowContext(ctx, "SELECT p.action,COALESCE(a.close_reason,'') FROM store_attention a JOIN store_proposals p ON p.attention_id=a.id WHERE a.order_id=? AND a.kind=? ORDER BY a.id DESC LIMIT 1",
			o.ID, AttentionProposal).Scan(&last, &reason)
		switch {
		case err == nil && last == key && attendedProposal(reason):
			return nil
		case err != nil && !errors.Is(err, sql.ErrNoRows):
			return err
		}
	}
	switch {
	case key == current:
		return nil
	case key == "":
		if err := s.closeAttention(ctx, tx, o.ID, actor, AttentionProposal, proposalMovedOn); err != nil {
			return err
		}
		return s.audit(ctx, tx, actor, "proposal_withdrawn", o.ID, current, "", "the dispute moved on")
	}
	if err := s.openAttention(ctx, tx, o.ID, actor, AttentionProposal, "proposed: "+plan.words()+
		" -- membership apply -operator NAME -order "+o.ID+" -reason TEXT carries it out (checked again with the provider first); membership attend closes it without applying"); err != nil {
		return err
	}
	if err := tx.QueryRowContext(ctx, "SELECT id FROM store_attention WHERE order_id=? AND kind=? AND state='open'", o.ID, AttentionProposal).Scan(&attention); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "INSERT INTO store_proposals(attention_id,order_id,action,updated) VALUES(?,?,?,?) ON CONFLICT(attention_id) DO UPDATE SET action=excluded.action,updated=excluded.updated",
		attention, o.ID, key, now); err != nil {
		return err
	}
	return s.audit(ctx, tx, actor, "proposed", o.ID, current, key, plan.words())
}

// The system's own reasons for closing a proposal (seventh round, 3): withdrawn because the dispute
// moved on, carried out by the operator's `apply`, or done by "auto" itself. Any other reason is the
// operator's `attend`.
const (
	proposalMovedOn = "the dispute moved on: nothing to propose now"
	proposalApplied = "applied by the operator: "
	proposalDone    = "done by itself: "
)

// attendedProposal says whether a closed proposal's reason is the operator's `attend`.
func attendedProposal(reason string) bool {
	return reason != proposalMovedOn && !strings.HasPrefix(reason, proposalApplied) && !strings.HasPrefix(reason, proposalDone)
}

// EndFrozenCheckouts ends at the provider, best effort, the checkouts still open for frozen members
// (member 0: every frozen member), and closes their orders (sixth round, 6b). It runs after the
// freezing transaction has committed -- never inside one -- and the daily run repeats it. A checkout
// already complete is left: its payment is recorded as any payment, and the operator is told
// (AttentionPaidFrozen). failed names the orders whose checkout could not be ended now.
func (s *Service) EndFrozenCheckouts(ctx context.Context, registry *payment.Registry, config Config, actor string, member int64) (ended int, failed []string) {
	if !s.hasFreezes || !s.StoreReady() {
		return 0, nil
	}
	rows, err := s.db.QueryContext(ctx, "SELECT "+orderColumns+" FROM store_orders WHERE state IN ('created','pending') AND provider_ref IS NOT NULL AND provider_ref<>'' "+
		"AND member_id IN (SELECT member_id FROM store_freezes WHERE lifted IS NULL) AND (?=0 OR member_id=?) ORDER BY created", member, member)
	if err != nil {
		return 0, []string{"the open checkouts of frozen members could not be read (" + err.Error() + ")"}
	}
	var open []Order
	for rows.Next() {
		o, err := scanOrder(rows.Scan)
		if err != nil {
			rows.Close()
			return 0, []string{"the open checkouts of frozen members could not be read (" + err.Error() + ")"}
		}
		open = append(open, o)
	}
	rows.Close()
	for _, o := range open {
		provider, ok := registry.WebhookProvider(o.Provider)
		sessions, canEnd := provider.(payment.Sessions)
		if !ok || !canEnd || config.PaymentProvider != o.Provider || PaymentState(registry, config) != PaymentReady {
			failed = append(failed, o.ID+": the payment provider cannot be asked")
			continue
		}
		current, err := sessions.Session(ctx, config.PaymentCredentials, o.ProviderRef)
		if err != nil {
			failed = append(failed, o.ID+": its checkout could not be read ("+err.Error()+")")
			continue
		}
		switch current.Status {
		case "open":
			if err := sessions.ExpireSession(ctx, config.PaymentCredentials, o.ProviderRef); err != nil {
				failed = append(failed, o.ID+": its checkout could not be ended ("+err.Error()+")")
				continue
			}
		case "expired":
		default: // complete: a payment arrived or is arriving; it is recorded and the operator told
			continue
		}
		if err := s.ExpireOrder(o.ID, actor, true); err != nil {
			failed = append(failed, o.ID+": its order could not be closed ("+err.Error()+")")
			continue
		}
		ended++
	}
	return ended, failed
}

// closeFreezeProposals closes, when the "auto" mode has frozen the member, the open proposals for
// that freeze (sixth round, 5b): this order's, and any other order's of the member that proposes
// only to freeze. A proposal that also proposes something else on another order stays.
func (s *Service) closeFreezeProposals(ctx context.Context, tx *sql.Tx, o *Order, actor string) error {
	rows, err := tx.QueryContext(ctx, "SELECT a.order_id,COALESCE(p.action,'') FROM store_attention a LEFT JOIN store_proposals p ON p.attention_id=a.id JOIN store_orders x ON x.id=a.order_id "+
		"WHERE x.member_id=? AND a.kind=? AND a.state='open'", o.Member, AttentionProposal)
	if err != nil {
		return err
	}
	var orders []string
	for rows.Next() {
		var order, action string
		if err := rows.Scan(&order, &action); err != nil {
			rows.Close()
			return err
		}
		if order == o.ID || strings.SplitN(action, "|", 2)[0] == "freeze" {
			orders = append(orders, order)
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	for _, order := range orders {
		if err := s.closeAttention(ctx, tx, order, actor, AttentionProposal, proposalDone+"the member was frozen (bank disputes are handled by itself now)"); err != nil {
			return err
		}
	}
	return nil
}

// ErrDisputeNotListed: a confirmed fact does not list a dispute the store knows open for its order
// (sixth round, 8; seventh round, 2: also beside other disputes): an unexpected state for the
// operator; nothing was applied.
var ErrDisputeNotListed = errors.New("membership: the provider does not list a dispute the store knows open for this payment (an unexpected state): nothing was applied")

// errProposalGone: the operator's `apply` found, inside its transaction, that the proposal it read
// is no longer open as it was (attended, carried out or changed meanwhile): nothing is applied
// (sixth round, 5c).
var errProposalGone = errors.New("membership: the proposal is no longer open as it was read (attended, carried out or changed meanwhile): nothing was applied")

// ErrMovedOn: the operator's `apply` found the dispute's state moved on since the proposal; nothing
// was applied, and the matter now says what the current facts call for.
type ErrMovedOn struct{ Now string }

func (e ErrMovedOn) Error() string {
	if e.Now == "" {
		return "the dispute's state has moved on since the proposal: nothing is to be done now; nothing was applied"
	}
	return "the dispute's state has moved on since the proposal: it now calls for: " + e.Now + "; nothing was applied (the matter says the new proposal)"
}

// ApplyProposal is the operator's `apply` (fifth round, 8): the order's open proposal, carried out
// exactly as the "auto" mode would have done it, after the provider is asked again; if the dispute's
// state moved on, nothing is applied and it says so. Audited with the operator's name and reason.
func (s *Service) ApplyProposal(ctx context.Context, registry *payment.Registry, config Config, actor, orderID, reason string) (string, error) {
	if strings.TrimSpace(reason) == "" {
		return "", ErrInvalidRequest
	}
	if !s.StoreReady() {
		return "", ErrStoreNotReady
	}
	o, err := s.GetOrder(orderID)
	if err != nil {
		return "", err
	}
	var key string
	if err := s.db.QueryRowContext(ctx, "SELECT p.action FROM store_attention a JOIN store_proposals p ON p.attention_id=a.id WHERE a.order_id=? AND a.kind=? AND a.state='open'",
		orderID, AttentionProposal).Scan(&key); errors.Is(err, sql.ErrNoRows) {
		return "", errors.New("membership: no proposal is open for order " + orderID)
	} else if err != nil {
		return "", err
	}
	provider, _ := registry.WebhookProvider(o.Provider)
	confirmer, ok := provider.(payment.Confirmer)
	if !ok || o.ProviderRef == "" || config.PaymentProvider != o.Provider || PaymentState(registry, config) != PaymentReady {
		return "", errors.New("membership: the payment provider cannot be asked: nothing was applied")
	}
	fact, err := confirmer.Confirm(ctx, config.PaymentCredentials, o.ProviderRef, s.expected(o))
	if err != nil {
		return "", errors.New("membership: the provider could not confirm the payment (" + err.Error() + "): nothing was applied")
	}
	switch fact.Outcome {
	case payment.OutcomePaid, payment.OutcomeRefunded, payment.OutcomePartlyRefunded, payment.OutcomeReversed:
	default:
		return "", ErrMovedOn{Now: "nothing (the provider shows " + string(fact.Outcome) + ")"}
	}
	var applied string
	if _, err = s.applyFact(o.ID, o.Provider, actor, fact, &key, reason, &applied); err != nil {
		return applied, err
	}
	// A freeze it made is committed: the member's checkouts still open are ended (sixth round, 6b).
	_, _ = s.EndFrozenCheckouts(ctx, registry, config, actor, o.Member)
	return applied, nil
}

// freezeMatter says a freeze's news in its matter (the order whose dispute made it): the open entry
// takes the new words, or the entry opens again if the operator had already attended to it.
func (s *Service) freezeMatter(ctx context.Context, tx *sql.Tx, f *Freeze, actor, words string) error {
	if f.OrderID == "" {
		return nil
	}
	return s.openAttention(ctx, tx, f.OrderID, actor, AttentionFrozen, words)
}

// frozenWords is the operator's matter when the system freezes a member: the order (the matter's
// own), how much of its term was used, how many licences the member has.
func (s *Service) frozenWords(ctx context.Context, tx *sql.Tx, o *Order, status string, now int64) (string, error) {
	var licences int
	if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM licenses WHERE member_id=? AND removed IS NULL", o.Member).Scan(&licences); err != nil {
		return "", err
	}
	term := "no term was granted for it"
	if o.GrantedFrom != 0 {
		whole := o.GrantedTo - o.GrantedFrom
		used := now - o.GrantedFrom
		if used < 0 {
			used = 0
		}
		if used > whole {
			used = whole
		}
		term = daysOf(used) + " used of its term of " + daysOf(whole)
	}
	has := strconv.Itoa(licences) + " licences, each"
	if licences == 1 {
		has = "1 licence,"
	}
	if status == "lost" {
		// A dispute first seen already lost (sixth round, 2): lifted by itself only if the dispute is
		// later won or withdrawn (seventh round, 1).
		return "account frozen by itself: " + FreezeLost + " (dispute lost); this payment's term: " + term +
			"; the member has " + has + " refused to its panel while the account is frozen (dates and records unchanged); " +
			"the lost payment's reversal was applied as for any lost dispute (its own matters say what it took); it is lifted by itself only if the dispute is later won or withdrawn. " +
			"You can leave it frozen; lift the freeze (membership unfreeze -operator NAME -email ADDRESS -reason TEXT); or, if you decide so, " +
			"refund another paid term not used yet (membership refund -operator NAME -order ORDER -reason TEXT)", nil
	}
	return "account frozen by itself: " + FreezeDisputed + " (dispute " + status + "); this payment's term: " + term +
		"; the member has " + has + " refused to its panel while the account is frozen (dates and records unchanged); " +
		"it is lifted by itself if every dispute closes in our favour, or by membership unfreeze -operator NAME -email ADDRESS -reason TEXT", nil
}

// frozenEmail is a member's address for the operator's lines ("" when unknown).
func frozenEmail(f Freeze) string {
	if strings.TrimSpace(f.Email) == "" {
		return "member " + strconv.FormatInt(f.Member, 10)
	}
	return "member " + strconv.FormatInt(f.Member, 10) + " (" + f.Email + ")"
}

// held says whether the operator's unfreeze holds this dispute for this member.
func (s *Service) held(ctx context.Context, q querier, member int64, provider, dispute string) (bool, error) {
	var n int
	err := q.QueryRowContext(ctx, "SELECT COUNT(*) FROM store_freeze_holds WHERE member_id=? AND provider=? AND dispute_id=?", member, provider, dispute).Scan(&n)
	return n > 0, err
}

// FreezeByHand is the operator's freeze (fifth round, 3): the same effect as a dispute's, marked as
// the operator's, lifted only by the operator. A member the system froze becomes the operator's.
func (s *Service) FreezeByHand(actor, reason string, member int64) error {
	if strings.TrimSpace(reason) == "" || member <= 0 {
		return ErrInvalidRequest
	}
	if !s.StoreReady() {
		return ErrStoreNotReady
	}
	ctx := context.Background()
	return s.atomic(func(tx *sql.Tx) error {
		f, err := s.openFreeze(ctx, tx, member)
		if err != nil {
			return err
		}
		now := s.Now()
		switch {
		case f != nil && f.ByOperator:
			return errors.New("membership: this member is already frozen by the operator (since " + day(f.At) + ")")
		case f != nil:
			if _, err := tx.ExecContext(ctx, "UPDATE store_freezes SET by_operator=1,actor=?,reason=? WHERE id=? AND lifted IS NULL", actor, reason, f.ID); err != nil {
				return err
			}
			if err := s.audit(ctx, tx, actor, "member_frozen", memberActor(member), "frozen by the system", "frozen by the operator", reason); err != nil {
				return err
			}
			// The freeze's open matter no longer says "it is lifted by itself" (sixth round, 5d): the
			// operator's freeze is lifted only by the operator.
			if f.OrderID == "" {
				return nil
			}
			var open int
			if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM store_attention WHERE order_id=? AND kind=? AND state='open'", f.OrderID, AttentionFrozen).Scan(&open); err != nil || open == 0 {
				return err
			}
			return s.openAttention(ctx, tx, f.OrderID, actor, AttentionFrozen, "account frozen by itself on "+day(f.At)+" ("+FreezeDisputed+"), then frozen by the operator on "+day(now)+": "+reason+
				"; it is no longer lifted by itself: only membership unfreeze -operator NAME -email ADDRESS -reason TEXT lifts it")
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO store_freezes(member_id,by_operator,actor,reason,at) VALUES(?,1,?,?,?)", member, actor, reason, now); err != nil {
			return err
		}
		return s.audit(ctx, tx, actor, "member_frozen", memberActor(member), "", "frozen by the operator", reason)
	})
}

// Unfreeze is the operator's lifting of a freeze, whoever made it (fifth round, 3). It holds: the
// disputes of the member open at this moment, and those the freeze answered, never freeze this
// member again (not at the daily confirmation, not at a repeated notification, not when one of
// them is lost); a dispute with another id freezes again. The freeze's matter closes with it.
func (s *Service) Unfreeze(actor, reason string, member int64) error {
	if strings.TrimSpace(reason) == "" || member <= 0 {
		return ErrInvalidRequest
	}
	if !s.StoreReady() {
		return ErrStoreNotReady
	}
	ctx := context.Background()
	return s.atomic(func(tx *sql.Tx) error {
		f, err := s.openFreeze(ctx, tx, member)
		if err != nil {
			return err
		}
		if f == nil {
			return errors.New("membership: this member is not frozen")
		}
		now := s.Now()
		// An inquiry is never held (sixth round, 1), also one an earlier head of this branch wrote into
		// the freeze's list: its status is read now (seventh round, 4a).
		if _, err := tx.ExecContext(ctx, "INSERT OR IGNORE INTO store_freeze_holds(member_id,provider,dispute_id,freeze_id,at,actor) "+
			"SELECT ?,provider,dispute_id,?,?,? FROM (SELECT fd.provider,fd.dispute_id FROM store_freeze_disputes fd JOIN store_disputes d ON d.provider=fd.provider AND d.dispute_id=fd.dispute_id "+
			"WHERE fd.freeze_id=? AND substr(d.status,1,8)<>'warning_' "+
			"UNION SELECT d.provider,d.dispute_id FROM store_disputes d WHERE d.member_id=? AND "+freezingOpen+")",
			member, f.ID, now, actor, f.ID, member); err != nil {
			return err
		}
		result, err := tx.ExecContext(ctx, "UPDATE store_freezes SET lifted=?,lifted_by=?,lift_reason=? WHERE id=? AND lifted IS NULL", now, actor, reason, f.ID)
		if err != nil {
			return err
		}
		if n, _ := result.RowsAffected(); n != 1 {
			return errors.New("membership: the freeze changed meanwhile")
		}
		who := "frozen by the system"
		if f.ByOperator {
			who = "frozen by the operator"
		}
		if err := s.audit(ctx, tx, actor, "member_unfrozen", memberActor(member), who, "not frozen", reason+" (the disputes open now never freeze this member again)"); err != nil {
			return err
		}
		if f.OrderID != "" {
			return s.closeAttention(ctx, tx, f.OrderID, actor, AttentionFrozen, "unfrozen by the operator: "+reason)
		}
		return nil
	})
}

// Line is the operator's sentence about an open freeze: who froze, since when, why.
func (f Freeze) Line() string {
	if f.ByOperator {
		return frozenEmail(f) + " frozen by the operator (" + strings.TrimPrefix(f.Actor, "operator:") + ") since " + day(f.At) + ": " + f.Reason +
			"; lifted only by membership unfreeze; its licences are refused to their panels"
	}
	lifted := "lifted by itself when every dispute closes in our favour"
	if f.Lost > 0 {
		// The "lost" matter's words (seventh round, 1).
		lifted = "lifted by itself only if the lost dispute is later won or withdrawn"
	}
	return frozenEmail(f) + " frozen by the system since " + day(f.At) + ": " + f.Reason + " (order " + f.OrderID + "; disputes it waits for: open " +
		strconv.Itoa(f.Open) + ", lost " + strconv.Itoa(f.Lost) + "); " + lifted + ", or by membership unfreeze; its licences are refused to their panels"
}
