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
	// Open and Lost count the disputes it answers that are still open, and that were lost.
	Open, Lost int
}

const freezeColumns = "f.id,f.member_id,COALESCE((SELECT email FROM members m WHERE m.id=f.member_id),''),f.by_operator,f.actor,f.reason,COALESCE(f.order_id,''),f.at," +
	"(SELECT COUNT(*) FROM store_freeze_disputes fd JOIN store_disputes d ON d.provider=fd.provider AND d.dispute_id=fd.dispute_id WHERE fd.freeze_id=f.id AND d.status NOT IN " + closedDisputes + ")," +
	"(SELECT COUNT(*) FROM store_freeze_disputes fd JOIN store_disputes d ON d.provider=fd.provider AND d.dispute_id=fd.dispute_id WHERE fd.freeze_id=f.id AND d.status='lost')"

func scanFreeze(scan func(...any) error) (Freeze, error) {
	var f Freeze
	var byOperator int
	err := scan(&f.ID, &f.Member, &f.Email, &byOperator, &f.Actor, &f.Reason, &f.OrderID, &f.At, &f.Open, &f.Lost)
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
	var open []string
	status := ""
	for _, d := range fact.Disputes {
		if !payment.DisputeOpen(d.Status) {
			continue
		}
		open = append(open, d.ID)
		if status == "" {
			status = d.Status
		}
	}
	if len(open) == 0 {
		return nil
	}
	if f == nil {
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
	// The disputes this freeze answers (an open freeze, also the operator's, answers every dispute
	// that opens while it lasts).
	for _, id := range open {
		if _, err := tx.ExecContext(ctx, "INSERT INTO store_freeze_disputes(freeze_id,provider,dispute_id) VALUES(?,?,?) ON CONFLICT DO NOTHING", f.ID, provider, id); err != nil {
			return err
		}
	}
	return nil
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
