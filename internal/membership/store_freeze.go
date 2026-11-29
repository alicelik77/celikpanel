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
	"strconv"
	"strings"

	"github.com/alicelik/celikpanel/internal/payment"
)

// ErrAccountFrozen: the member is frozen; nothing can be bought or renewed until it is lifted.
const ErrAccountFrozen Problem = "account_frozen"

// AttentionFrozen is the operator's matter of a freeze the system made: one per freeze, on the
// order whose dispute made it; open until the operator's `attend` (or `unfreeze`).
const AttentionFrozen = "account_frozen"

// FreezeDisputed is the reason of every freeze the system makes.
const FreezeDisputed = "a payment was disputed"

// closedDisputes are the statuses payment.DisputeOpen calls final, for SQL.
const closedDisputes = "('lost','won','warning_closed','prevented')"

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
	"(SELECT COUNT(*) FROM store_freeze_disputes fd JOIN store_disputes d ON d.provider=fd.provider AND d.dispute_id=fd.dispute_id WHERE fd.freeze_id=f.id AND d.status NOT IN " + closedDisputes + ")," +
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

// disputeFreeze is the owner's rule applied to a confirmed fact, in the transaction that records
// it: a dispute OPEN on any payment of a member freezes the member (fifth round, 1).
func (s *Service) disputeFreeze(ctx context.Context, tx *sql.Tx, o *Order, provider, actor string, fact payment.Fact, now int64) error {
	if len(fact.Disputes) == 0 {
		return nil
	}
	if err := s.recordDisputes(ctx, tx, o, provider, actor, fact, now); err != nil {
		return err
	}
	f, err := s.openFreeze(ctx, tx, o.Member)
	if err != nil {
		return err
	}
	// open: the disputes that freeze; answer: those an open freeze answers -- the open ones and the
	// lost ones (a dispute lost in part while another is open keeps the member frozen when the other
	// closes).
	var open, answer []string
	status := ""
	for _, d := range fact.Disputes {
		// A dispute the operator's unfreeze held never freezes this member again (fifth round, 3).
		if held, err := s.held(ctx, tx, o.Member, provider, d.ID); err != nil {
			return err
		} else if held {
			continue
		}
		switch {
		case payment.DisputeOpen(d.Status):
			open, answer = append(open, d.ID), append(answer, d.ID)
			if status == "" {
				status = d.Status
			}
		case d.Status == "lost":
			answer = append(answer, d.ID)
		}
	}
	if f == nil && len(open) > 0 {
		result, err := tx.ExecContext(ctx, "INSERT INTO store_freezes(member_id,by_operator,actor,reason,order_id,at) VALUES(?,0,?,?,?,?)", o.Member, actor, FreezeDisputed, o.ID, now)
		if err != nil {
			return err
		}
		id, _ := result.LastInsertId()
		f = &Freeze{ID: id, Member: o.Member, OrderID: o.ID, At: now}
		if err := s.audit(ctx, tx, actor, "member_frozen", memberActor(o.Member), "", "frozen by the system", FreezeDisputed+" (order "+o.ID+")"); err != nil {
			return err
		}
		words, err := s.frozenWords(ctx, tx, o, status, now)
		if err != nil {
			return err
		}
		if err := s.openAttention(ctx, tx, o.ID, actor, AttentionFrozen, words); err != nil {
			return err
		}
	}
	if f == nil {
		return nil // no freeze, and nothing open to freeze on
	}
	// The disputes this freeze answers (an open freeze, also the operator's, answers every dispute
	// of the member that is open or lost while it lasts).
	for _, id := range answer {
		if _, err := tx.ExecContext(ctx, "INSERT INTO store_freeze_disputes(freeze_id,provider,dispute_id) VALUES(?,?,?) ON CONFLICT DO NOTHING", f.ID, provider, id); err != nil {
			return err
		}
	}
	if len(open) > 0 {
		return nil
	}
	if f, err = s.openFreeze(ctx, tx, o.Member); err != nil { // its counts as they are now
		return err
	}
	return s.disputesEnded(ctx, tx, f, actor, now)
}

// disputesEnded is the end of the disputes a freeze the system made waits for (fifth round, 2).
// While a dispute of the member is still open the freeze stays. When none is: if none of the
// disputes it answers was lost (won, withdrawn, closed in our favour), it is lifted by itself in
// this transaction -- the licences are as they were, their dates unchanged; if one was lost, in full
// or in part, the member stays frozen (the lost payment's reversal was applied as for any lost
// dispute, so the records are true if the operator lifts it later). Either way the freeze's matter
// says so, once, and stays for the operator. The operator's own freeze is never lifted here.
func (s *Service) disputesEnded(ctx context.Context, tx *sql.Tx, f *Freeze, actor string, now int64) error {
	if f == nil || f.ByOperator {
		return nil
	}
	var open int
	if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM store_disputes d WHERE d.member_id=? AND d.status NOT IN "+closedDisputes+
		" AND NOT EXISTS (SELECT 1 FROM store_freeze_holds h WHERE h.member_id=d.member_id AND h.provider=d.provider AND h.dispute_id=d.dispute_id)", f.Member).Scan(&open); err != nil {
		return err
	}
	if open > 0 {
		return nil
	}
	since := day(f.At)
	if f.Lost > 0 {
		if f.LostNoted != 0 {
			return nil // said once; the daily confirmation of a lost dispute adds nothing
		}
		if _, err := tx.ExecContext(ctx, "UPDATE store_freezes SET lost_noted=? WHERE id=? AND lost_noted IS NULL", now, f.ID); err != nil {
			return err
		}
		if err := s.audit(ctx, tx, actor, "member_stays_frozen", memberActor(f.Member), "frozen by the system", "frozen by the system", "a dispute it waited for was lost"); err != nil {
			return err
		}
		return s.freezeMatter(ctx, tx, f, actor, "account frozen by itself on "+since+": "+FreezeDisputed+"; a dispute was lost, and the lost payment's reversal was applied "+
			"as for any lost dispute (its own matters say what it took); the account stays frozen. You can leave it frozen; lift the freeze "+
			"(membership unfreeze -operator NAME -email ADDRESS -reason TEXT); or, if you decide so, refund another paid term not used yet "+
			"(membership refund -operator NAME -order ORDER -reason TEXT)")
	}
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
	return s.freezeMatter(ctx, tx, f, actor, "account frozen by itself on "+since+" ("+FreezeDisputed+") and unfrozen by itself on "+day(now)+
		": every dispute it waited for closed in our favour; the licences are as they were (dates unchanged; their time ran on)")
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
			return s.audit(ctx, tx, actor, "member_frozen", memberActor(member), "frozen by the system", "frozen by the operator", reason)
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
		if _, err := tx.ExecContext(ctx, "INSERT OR IGNORE INTO store_freeze_holds(member_id,provider,dispute_id,freeze_id,at,actor) "+
			"SELECT ?,provider,dispute_id,?,?,? FROM (SELECT provider,dispute_id FROM store_freeze_disputes WHERE freeze_id=? "+
			"UNION SELECT provider,dispute_id FROM store_disputes WHERE member_id=? AND status NOT IN "+closedDisputes+")",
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
	return frozenEmail(f) + " frozen by the system since " + day(f.At) + ": " + f.Reason + " (order " + f.OrderID + "; disputes it waits for: open " +
		strconv.Itoa(f.Open) + ", lost " + strconv.Itoa(f.Lost) + "); lifted by itself when every dispute closes in our favour, or by membership unfreeze; its licences are refused to their panels"
}
