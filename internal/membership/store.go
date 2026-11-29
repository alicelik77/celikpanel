package membership

// The store (second work package of the member accounts): prices, orders, payments,
// provider events, refunds, test accounts and an append-only audit log, in the same
// members.sqlite. Its tables and the two licence columns it needs ("revoked",
// "revoked_reason") are created only by MigrateStore -- the explicit `membership
// migrate-store` command -- never at request time, and only additively: the PHP service
// keeps working on the same file (it names its columns and never reads these tables).
//
// Rules the store keeps (D-047, the design doc, the reviews' list in PR #361):
//   - an order moves only forward (Go checks the predecessor in every UPDATE, and a trigger
//     refuses any other change of state);
//   - a fact is applied only from Confirm, and a year is granted in the same transaction
//     that records the payment, once per (provider, payment id);
//   - a revocation raises the licence's generation in the same statement and never deletes
//     a row ("Revocations raise the generation");
//   - the owner's answers of 23 November 2026 (D-047 amendment): there is no grace period and
//     no refund. A year bought before the licence's end continues from the old end at the
//     locked price (the price paid last, never higher); after the end it starts at the payment
//     at the current list price. A refund or a lost dispute can still happen AT the provider
//     (the operator's exceptional act, or a chargeback): it arrives as a confirmed fact and is
//     applied -- a first year is revoked, a renewal's end goes back -- and is in the log.

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"strings"

	"github.com/alicelik/celikpanel/internal/payment"
)

// StoreVersion is the store schema this code reads.
// Version 2 (the S2 review's second fix round): receipts owed and sent, payments' dispute
// status, an attention list with its own entries, trials per mode and per server, and the
// revocations' history. MigrateStore brings a version 1 file (the earlier S2 commits) to it.
// Version 3 (the fifth round, the owner's rule of 29 November 2026): every dispute of a payment by
// its id and status, a member's freezes (who, when, why, which disputes each answers) and the
// operator's holds (disputes that never freeze that member again). Only tables are added;
// MigrateStore brings a version 1 or 2 file to it.
const StoreVersion = 3

// The store's refusals that a member or the operator can see.
const (
	ErrChargingOff          Problem = "charging_off"
	ErrChargingLiveDisabled Problem = "charging_live_not_enabled"
	ErrNotATestAccount      Problem = "not_a_test_account"
	ErrOrderNotFound        Problem = "order_not_found"
	ErrRefundNotPossible    Problem = "refund_not_possible"
	// ErrTestTimeRemains: the account still has test-paid time running; the test-account flag
	// stays until it ends (the operator's refusal).
	ErrTestTimeRemains Problem = "test_time_remains"
	// ErrBuyAfterEnd: too little time before the licence's end for the provider's checkout; the
	// year is bought as a new one after the end.
	ErrBuyAfterEnd Problem = "buy_after_end"
	// ErrRenewalIsBought: an account that buys its years has no free renewal.
	ErrRenewalIsBought Problem = "renewal_is_bought"
)

// ErrStoreNotReady: the store's tables are missing or of another version. The service then
// behaves as with charging off; only `membership migrate-store` creates them.
var ErrStoreNotReady = errors.New("membership: the store is not set up (run membership migrate-store)")

// ChargingMode is the private configuration's "charging": off (the default), test or live.
type ChargingMode string

const (
	ChargingOff  ChargingMode = "off"
	ChargingTest ChargingMode = "test"
	ChargingLive ChargingMode = "live"
)

// Order kinds: the first paid year of a licence, and every later one.
const (
	KindFirstYear = "first_year"
	KindRenewal   = "renewal"
)

// Order states.
const (
	OrderCreated  = "created"
	OrderPending  = "pending"
	OrderPaid     = "paid"
	OrderMismatch = "mismatch"
	OrderExpired  = "expired"
	OrderFailed   = "failed"
	OrderRefunded = "refunded"
)

// orderNext is the forward-only state table: for each state, the states it may become.
// mismatch and refunded are final; an expired or failed order still becomes paid when the
// provider shows the money arrived (the payer's money is never ignored).
var orderNext = map[string][]string{
	OrderCreated:  {OrderPending, OrderPaid, OrderMismatch, OrderExpired, OrderFailed, OrderRefunded},
	OrderPending:  {OrderPaid, OrderMismatch, OrderExpired, OrderFailed, OrderRefunded},
	OrderExpired:  {OrderPaid, OrderMismatch, OrderRefunded},
	OrderFailed:   {OrderPaid, OrderMismatch, OrderRefunded},
	OrderPaid:     {OrderRefunded},
	OrderMismatch: {OrderPaid}, // only the operator's grant (GrantOrder) for a payment that arrived
	OrderRefunded: {},
}

// OrderLifetime: an order nobody paid ends after 23 hours, and its checkout session with it
// (S2 review, 7; Stripe allows 30 minutes to 24 hours). A renewal at the locked price ends
// earlier: at the licence's end date.
const OrderLifetime = 23 * 3600

// MinimumOrderLifetime: the provider's shortest checkout session. A locked renewal with less
// time than this before the licence's end is not offered; the year is bought after the end.
const MinimumOrderLifetime = 30 * 60

// RecheckWindow: paid orders whose payment is younger than this are confirmed again by
// reconciliation, at most once a day each, so a lost webhook cannot hide a refund or a lost
// dispute. 120 days is the longest time card networks give a payer to dispute a payment (to
// verify against the provider's documentation, V16).
const RecheckWindow = 120 * 86400

func storeSchema() []string {
	var pairs []string
	for from, to := range orderNext {
		for _, t := range to {
			pairs = append(pairs, "(OLD.state='"+from+"' AND NEW.state='"+t+"')")
		}
	}
	return []string{
		"CREATE TABLE IF NOT EXISTS store_meta (\n key TEXT PRIMARY KEY, value TEXT NOT NULL\n)",
		"CREATE TABLE IF NOT EXISTS store_prices (\n id INTEGER PRIMARY KEY, currency TEXT NOT NULL CHECK(length(currency)=3),\n amount_minor INTEGER NOT NULL CHECK(amount_minor>0), valid_from INTEGER NOT NULL,\n changed_by TEXT NOT NULL, reason TEXT NOT NULL, created INTEGER NOT NULL\n)",
		"CREATE TRIGGER IF NOT EXISTS store_prices_no_update BEFORE UPDATE ON store_prices\n BEGIN SELECT RAISE(ABORT, 'store_prices is append-only'); END",
		"CREATE TRIGGER IF NOT EXISTS store_prices_no_delete BEFORE DELETE ON store_prices\n BEGIN SELECT RAISE(ABORT, 'store_prices is append-only'); END",
		"CREATE TABLE IF NOT EXISTS store_trials (\n member_id INTEGER NOT NULL REFERENCES members(id), mode TEXT NOT NULL CHECK(mode IN ('test','live')),\n license_id TEXT NOT NULL REFERENCES licenses(id), started INTEGER NOT NULL, ends INTEGER NOT NULL, refused INTEGER,\n PRIMARY KEY(member_id, mode)\n)",
		"CREATE TABLE IF NOT EXISTS store_trial_servers (\n server_id TEXT NOT NULL, mode TEXT NOT NULL CHECK(mode IN ('test','live')),\n license_id TEXT NOT NULL REFERENCES licenses(id), at INTEGER NOT NULL, PRIMARY KEY(server_id, mode)\n)",
		"CREATE TABLE IF NOT EXISTS store_revocations (\n id INTEGER PRIMARY KEY, license_id TEXT NOT NULL REFERENCES licenses(id), order_id TEXT NOT NULL REFERENCES store_orders(id),\n at INTEGER NOT NULL, expires_before INTEGER NOT NULL, taken_back INTEGER NOT NULL, reason TEXT NOT NULL\n)",
		"CREATE TRIGGER IF NOT EXISTS store_revocations_no_update BEFORE UPDATE ON store_revocations\n BEGIN SELECT RAISE(ABORT, 'store_revocations is append-only'); END",
		"CREATE TRIGGER IF NOT EXISTS store_revocations_no_delete BEFORE DELETE ON store_revocations\n BEGIN SELECT RAISE(ABORT, 'store_revocations is append-only'); END",
		"CREATE TABLE IF NOT EXISTS store_reinstatements (\n revocation_id INTEGER PRIMARY KEY REFERENCES store_revocations(id), at INTEGER NOT NULL, actor TEXT NOT NULL,\n reason TEXT NOT NULL, expires INTEGER NOT NULL\n)",
		"CREATE TABLE IF NOT EXISTS store_attention (\n id INTEGER PRIMARY KEY, order_id TEXT NOT NULL REFERENCES store_orders(id), kind TEXT NOT NULL,\n detail TEXT NOT NULL, state TEXT NOT NULL CHECK(state IN ('open','closed')), opened INTEGER NOT NULL,\n closed INTEGER, closed_by TEXT, close_reason TEXT\n)",
		"CREATE UNIQUE INDEX IF NOT EXISTS store_attention_open ON store_attention(order_id, kind) WHERE state='open'",
		"CREATE TABLE IF NOT EXISTS store_test_accounts (\n member_id INTEGER PRIMARY KEY REFERENCES members(id), flagged_by TEXT NOT NULL,\n reason TEXT NOT NULL, created INTEGER NOT NULL\n)",
		"CREATE TABLE IF NOT EXISTS store_orders (\n id TEXT PRIMARY KEY, member_id INTEGER NOT NULL REFERENCES members(id),\n license_id TEXT NOT NULL REFERENCES licenses(id), kind TEXT NOT NULL CHECK(kind IN ('first_year','renewal')),\n amount_minor INTEGER NOT NULL, currency TEXT NOT NULL, live INTEGER NOT NULL CHECK(live IN (0,1)),\n state TEXT NOT NULL CHECK(state IN ('created','pending','paid','mismatch','expired','failed','refunded')),\n provider TEXT, provider_ref TEXT, locked INTEGER NOT NULL DEFAULT 0,\n granted_from INTEGER, granted_to INTEGER, previous_expires INTEGER, receipt_owed INTEGER, receipt_sent INTEGER, checked INTEGER,\n created INTEGER NOT NULL, expires INTEGER NOT NULL, updated INTEGER NOT NULL\n)",
		"CREATE INDEX IF NOT EXISTS store_orders_license ON store_orders(license_id, state)",
		"CREATE INDEX IF NOT EXISTS store_orders_ref ON store_orders(provider, provider_ref)",
		"CREATE TRIGGER IF NOT EXISTS store_orders_forward BEFORE UPDATE OF state ON store_orders\n WHEN OLD.state<>NEW.state AND NOT (" + strings.Join(sortedStrings(pairs), " OR ") + ")\n BEGIN SELECT RAISE(ABORT, 'store_orders: a state only moves forward'); END",
		"CREATE TABLE IF NOT EXISTS store_events (\n provider TEXT NOT NULL, event_id TEXT NOT NULL, kind TEXT NOT NULL, reference TEXT NOT NULL,\n received INTEGER NOT NULL, PRIMARY KEY(provider, event_id)\n)",
		"CREATE TABLE IF NOT EXISTS store_payments (\n provider TEXT NOT NULL, payment_id TEXT NOT NULL, order_id TEXT NOT NULL REFERENCES store_orders(id),\n outcome TEXT NOT NULL, paid_minor INTEGER NOT NULL, refunded_minor INTEGER NOT NULL, currency TEXT NOT NULL,\n live INTEGER NOT NULL, disputed INTEGER NOT NULL, dispute_status TEXT NOT NULL DEFAULT '', confirmed INTEGER NOT NULL, updated INTEGER NOT NULL,\n PRIMARY KEY(provider, payment_id)\n)",
		"CREATE TABLE IF NOT EXISTS store_refunds (\n id INTEGER PRIMARY KEY, order_id TEXT NOT NULL REFERENCES store_orders(id), attempt INTEGER NOT NULL,\n state TEXT NOT NULL CHECK(state IN ('requested','sent','done','refused','final')), outcome TEXT NOT NULL DEFAULT '',\n requested_by TEXT NOT NULL, reason TEXT NOT NULL, created INTEGER NOT NULL, updated INTEGER NOT NULL\n)",
		"CREATE UNIQUE INDEX IF NOT EXISTS store_refunds_open ON store_refunds(order_id) WHERE state IN ('requested','sent')",
		"CREATE TABLE IF NOT EXISTS store_audit (\n id INTEGER PRIMARY KEY, at INTEGER NOT NULL, actor TEXT NOT NULL, action TEXT NOT NULL,\n target TEXT NOT NULL, before TEXT NOT NULL, after TEXT NOT NULL, reason TEXT NOT NULL\n)",
		"CREATE TRIGGER IF NOT EXISTS store_audit_no_update BEFORE UPDATE ON store_audit\n BEGIN SELECT RAISE(ABORT, 'store_audit is append-only'); END",
		"CREATE TRIGGER IF NOT EXISTS store_audit_no_delete BEFORE DELETE ON store_audit\n BEGIN SELECT RAISE(ABORT, 'store_audit is append-only'); END",
		// Version 3 (fifth round): disputes, freezes and the operator's holds.
		"CREATE TABLE IF NOT EXISTS store_disputes (\n provider TEXT NOT NULL, dispute_id TEXT NOT NULL, payment_id TEXT NOT NULL, order_id TEXT NOT NULL REFERENCES store_orders(id),\n member_id INTEGER NOT NULL REFERENCES members(id), status TEXT NOT NULL, amount_minor INTEGER NOT NULL,\n first_seen INTEGER NOT NULL, updated INTEGER NOT NULL, PRIMARY KEY(provider, dispute_id)\n)",
		"CREATE INDEX IF NOT EXISTS store_disputes_member ON store_disputes(member_id, status)",
		"CREATE TABLE IF NOT EXISTS store_freezes (\n id INTEGER PRIMARY KEY, member_id INTEGER NOT NULL REFERENCES members(id),\n by_operator INTEGER NOT NULL CHECK(by_operator IN (0,1)), actor TEXT NOT NULL, reason TEXT NOT NULL,\n order_id TEXT REFERENCES store_orders(id), at INTEGER NOT NULL, lost_noted INTEGER,\n lifted INTEGER, lifted_by TEXT, lift_reason TEXT\n)",
		"CREATE UNIQUE INDEX IF NOT EXISTS store_freezes_open ON store_freezes(member_id) WHERE lifted IS NULL",
		"CREATE TABLE IF NOT EXISTS store_freeze_disputes (\n freeze_id INTEGER NOT NULL REFERENCES store_freezes(id), provider TEXT NOT NULL, dispute_id TEXT NOT NULL,\n PRIMARY KEY(freeze_id, provider, dispute_id)\n)",
		"CREATE TABLE IF NOT EXISTS store_proposals (\n attention_id INTEGER PRIMARY KEY REFERENCES store_attention(id), order_id TEXT NOT NULL REFERENCES store_orders(id),\n action TEXT NOT NULL, updated INTEGER NOT NULL\n)",
		"CREATE TABLE IF NOT EXISTS store_freeze_holds (\n member_id INTEGER NOT NULL REFERENCES members(id), provider TEXT NOT NULL, dispute_id TEXT NOT NULL,\n freeze_id INTEGER NOT NULL REFERENCES store_freezes(id), at INTEGER NOT NULL, actor TEXT NOT NULL,\n PRIMARY KEY(member_id, provider, dispute_id)\n)",
	}
}

func sortedStrings(in []string) []string {
	out := append([]string(nil), in...)
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j] < out[j-1]; j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}

// MigrateStore creates the store's tables and the licence columns it needs, and the
// D-047 list price (99 USD a year) when no price exists. Additive and repeatable; it never
// runs at request time. actor names who ran it (for the audit log).
func (s *Service) MigrateStore(actor string) error {
	ctx := context.Background()
	err := s.atomic(func(tx *sql.Tx) error {
		// The version the file has before this run ("" when no store exists). A later version than
		// this program knows is refused below, after nothing was changed (the transaction rolls back).
		var from string
		if err := tx.QueryRowContext(ctx, "SELECT value FROM store_meta WHERE key='version'").Scan(&from); err != nil {
			from = ""
		}
		if _, err := s.migrateStoreFromVersion1(ctx, tx); err != nil {
			return err
		}
		if from != "" && from != "1" && from != "2" && from != strconv.Itoa(StoreVersion) {
			return errors.New("membership: the store has version " + from + "; this program knows " + strconv.Itoa(StoreVersion) + " (nothing was changed)")
		}
		for _, statement := range storeSchema() {
			if _, err := tx.ExecContext(ctx, statement); err != nil {
				return err
			}
		}
		// Version 1 (the earlier S2 commits) and version 2 (S2 to the fourth fix round) are brought
		// to this version: version 3 only adds tables (fifth round), made by the statements above.
		if from == "1" || from == "2" {
			if _, err := tx.ExecContext(ctx, "UPDATE store_meta SET value=? WHERE key='version'", strconv.Itoa(StoreVersion)); err != nil {
				return err
			}
			if err := s.audit(ctx, tx, actor, "store_upgraded", "store", "version "+from, "version "+strconv.Itoa(StoreVersion), "membership migrate-store"); err != nil {
				return err
			}
		}
		columns, err := tableColumns(ctx, tx, "licenses")
		if err != nil {
			return err
		}
		for _, add := range []struct{ name, sql string }{
			{"revoked", "ALTER TABLE licenses ADD COLUMN revoked INTEGER"},
			{"revoked_reason", "ALTER TABLE licenses ADD COLUMN revoked_reason TEXT"},
		} {
			if !columns[add.name] {
				if _, err := tx.ExecContext(ctx, add.sql); err != nil {
					return err
				}
			}
		}
		var version sql.NullString
		if err := tx.QueryRowContext(ctx, "SELECT value FROM store_meta WHERE key='version'").Scan(&version); err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		if version.Valid && version.String != strconv.Itoa(StoreVersion) {
			return errors.New("membership: the store has version " + version.String + "; this program knows " + strconv.Itoa(StoreVersion))
		}
		if !version.Valid {
			if _, err := tx.ExecContext(ctx, "INSERT INTO store_meta(key,value) VALUES('version',?)", strconv.Itoa(StoreVersion)); err != nil {
				return err
			}
			if err := s.audit(ctx, tx, actor, "store_created", "store", "", "version "+strconv.Itoa(StoreVersion), "membership migrate-store"); err != nil {
				return err
			}
		}
		var prices int
		if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM store_prices").Scan(&prices); err != nil {
			return err
		}
		if prices == 0 {
			if _, err := tx.ExecContext(ctx, "INSERT INTO store_prices(currency,amount_minor,valid_from,changed_by,reason,created) VALUES('USD',9900,0,?,?,?)",
				actor, "D-047: list price 99 USD per server per year", s.Now()); err != nil {
				return err
			}
			if err := s.audit(ctx, tx, actor, "price_set", "USD", "", "9900", "D-047: list price 99 USD per server per year"); err != nil {
				return err
			}
		}
		return nil
	})
	if err == nil {
		s.hasRevoked, s.hasFreezes = true, true
	}
	return err
}

// migrateStoreFromVersion1 brings a file made by the earlier S2 commits (version 1) to
// version 2: the order and payment columns added, the trials re-keyed by mode (a version 1
// trial was a test-mode trial), the forward-only trigger replaced (a mismatch may become paid
// by the operator's grant). Nothing is removed from the orders; unused version 1 columns stay.
func (s *Service) migrateStoreFromVersion1(ctx context.Context, tx *sql.Tx) (bool, error) {
	var version string
	if err := tx.QueryRowContext(ctx, "SELECT value FROM store_meta WHERE key='version'").Scan(&version); err != nil {
		return false, nil // no store yet, or no meta table: nothing to bring forward
	}
	if version != "1" {
		return false, nil
	}
	orders, err := tableColumns(ctx, tx, "store_orders")
	if err != nil {
		return false, err
	}
	for _, add := range []struct{ name, sql string }{
		{"locked", "ALTER TABLE store_orders ADD COLUMN locked INTEGER NOT NULL DEFAULT 0"},
		{"receipt_owed", "ALTER TABLE store_orders ADD COLUMN receipt_owed INTEGER"},
		{"receipt_sent", "ALTER TABLE store_orders ADD COLUMN receipt_sent INTEGER"},
		{"checked", "ALTER TABLE store_orders ADD COLUMN checked INTEGER"},
	} {
		if !orders[add.name] {
			if _, err := tx.ExecContext(ctx, add.sql); err != nil {
				return false, err
			}
		}
	}
	if orders["receipt_sent"] { // version 1 claimed receipts in receipt_sent: they were owed
		if _, err := tx.ExecContext(ctx, "UPDATE store_orders SET receipt_owed=receipt_sent WHERE receipt_owed IS NULL AND receipt_sent IS NOT NULL"); err != nil {
			return false, err
		}
	}
	payments, err := tableColumns(ctx, tx, "store_payments")
	if err != nil {
		return false, err
	}
	if !payments["dispute_status"] {
		if _, err := tx.ExecContext(ctx, "ALTER TABLE store_payments ADD COLUMN dispute_status TEXT NOT NULL DEFAULT ''"); err != nil {
			return false, err
		}
	}
	trials, err := tableColumns(ctx, tx, "store_trials")
	if err != nil {
		return false, err
	}
	if len(trials) > 0 && !trials["mode"] {
		for _, statement := range []string{
			"ALTER TABLE store_trials RENAME TO store_trials_v1",
			"CREATE TABLE store_trials (\n member_id INTEGER NOT NULL REFERENCES members(id), mode TEXT NOT NULL CHECK(mode IN ('test','live')),\n license_id TEXT NOT NULL REFERENCES licenses(id), started INTEGER NOT NULL, ends INTEGER NOT NULL, refused INTEGER,\n PRIMARY KEY(member_id, mode)\n)",
			"INSERT INTO store_trials(member_id,mode,license_id,started,ends) SELECT member_id,'test',license_id,started,ends FROM store_trials_v1",
			"DROP TABLE store_trials_v1",
		} {
			if _, err := tx.ExecContext(ctx, statement); err != nil {
				return false, err
			}
		}
	}
	if _, err := tx.ExecContext(ctx, "DROP TRIGGER IF EXISTS store_orders_forward"); err != nil {
		return false, err
	}
	return true, nil // the version is raised after the schema statements (MigrateStore)
}

// StoreReady reports whether the store's tables exist in this program's version. Request
// handling never creates them: without them, charging is off.
func (s *Service) StoreReady() bool {
	var version string
	err := s.db.QueryRowContext(context.Background(), "SELECT value FROM store_meta WHERE key='version'").Scan(&version)
	return err == nil && version == strconv.Itoa(StoreVersion)
}

// audit appends one line to the append-only log.
func (s *Service) audit(ctx context.Context, q querier, actor, action, target, before, after, reason string) error {
	_, err := q.ExecContext(ctx, "INSERT INTO store_audit(at,actor,action,target,before,after,reason) VALUES(?,?,?,?,?,?,?)",
		s.Now(), actor, action, target, before, after, reason)
	return err
}

// AuditLine is one line of the log.
type AuditLine struct {
	At                                        int64
	Actor, Action, Target, Before, After, Why string
}

// Audit lists the log for a target ("" for all), oldest first.
func (s *Service) Audit(target string) ([]AuditLine, error) {
	query, args := "SELECT at,actor,action,target,before,after,reason FROM store_audit ORDER BY id", []any{}
	if target != "" {
		query, args = "SELECT at,actor,action,target,before,after,reason FROM store_audit WHERE target=? ORDER BY id", []any{target}
	}
	rows, err := s.db.QueryContext(context.Background(), query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AuditLine
	for rows.Next() {
		var l AuditLine
		if err := rows.Scan(&l.At, &l.Actor, &l.Action, &l.Target, &l.Before, &l.After, &l.Why); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

// ---------------------------------------------------------------------------
// Prices and test accounts.

// Price is one row of the price history.
type Price struct {
	Currency    string
	AmountMinor int64
	ValidFrom   int64
	ChangedBy   string
	Reason      string
}

// CurrentPrice is the price in force now for a currency: the latest valid_from not in the
// future.
func (s *Service) CurrentPrice(currency string) (Price, error) {
	return s.currentPrice(context.Background(), s.db, currency)
}

func (s *Service) currentPrice(ctx context.Context, q querier, currency string) (Price, error) {
	p := Price{Currency: currency}
	err := q.QueryRowContext(ctx, "SELECT amount_minor,valid_from,changed_by,reason FROM store_prices WHERE currency=? AND valid_from<=? ORDER BY valid_from DESC,id DESC LIMIT 1",
		currency, s.Now()).Scan(&p.AmountMinor, &p.ValidFrom, &p.ChangedBy, &p.Reason)
	if errors.Is(err, sql.ErrNoRows) {
		return Price{}, ErrStoreNotReady
	}
	return p, err
}

// SetPrice adds a price row (history is kept, append-only); an operator act with a reason. A
// price starts now or later, never in the past (the history says when each was in force): a
// day already begun (the operator's "-from today") or 0 means now (S2 review 2, N7).
func (s *Service) SetPrice(actor, reason, currency string, amountMinor, validFrom int64) error {
	if strings.TrimSpace(reason) == "" || len(currency) != 3 || strings.ToUpper(currency) != currency || amountMinor <= 0 ||
		(validFrom != 0 && validFrom <= s.Now()-86400) {
		return ErrInvalidRequest
	}
	if validFrom < s.Now() {
		validFrom = s.Now()
	}
	ctx := context.Background()
	return s.atomic(func(tx *sql.Tx) error {
		before := ""
		if p, err := s.currentPrice(ctx, tx, currency); err == nil {
			before = strconv.FormatInt(p.AmountMinor, 10)
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO store_prices(currency,amount_minor,valid_from,changed_by,reason,created) VALUES(?,?,?,?,?,?)",
			currency, amountMinor, validFrom, actor, reason, s.Now()); err != nil {
			return err
		}
		return s.audit(ctx, tx, actor, "price_set", currency, before, strconv.FormatInt(amountMinor, 10)+" from "+strconv.FormatInt(validFrom, 10), reason)
	})
}

// SetTestAccount flags (or unflags) a member as a test account: only such accounts can
// buy in test mode, so test money never extends a real customer's licence.
func (s *Service) SetTestAccount(actor, reason string, member int64, on bool) error {
	if strings.TrimSpace(reason) == "" {
		return ErrInvalidRequest
	}
	ctx := context.Background()
	return s.atomic(func(tx *sql.Tx) error {
		var exists int
		if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM members WHERE id=?", member).Scan(&exists); err != nil {
			return err
		}
		if exists == 0 {
			return ErrAuthenticationRequired
		}
		was, err := isTestAccount(ctx, tx, member)
		if err != nil {
			return err
		}
		if was == on {
			return nil
		}
		if !on {
			// Test-paid time that has not ended stays on the licences; the flag is not taken away
			// while it lasts (S2 review, 3), so it is never mistaken for paid time.
			var running int
			if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM store_orders o JOIN licenses l ON l.id=o.license_id WHERE o.member_id=? AND o.live=0 AND o.state='paid' AND o.granted_to>? AND l.expires>?",
				member, s.Now(), s.Now()).Scan(&running); err != nil {
				return err
			}
			if running > 0 {
				return ErrTestTimeRemains
			}
		}
		if on {
			_, err = tx.ExecContext(ctx, "INSERT INTO store_test_accounts(member_id,flagged_by,reason,created) VALUES(?,?,?,?)", member, actor, reason, s.Now())
		} else {
			_, err = tx.ExecContext(ctx, "DELETE FROM store_test_accounts WHERE member_id=?", member)
		}
		if err != nil {
			return err
		}
		return s.audit(ctx, tx, actor, "test_account", "member:"+strconv.FormatInt(member, 10), strconv.FormatBool(was), strconv.FormatBool(on), reason)
	})
}

func isTestAccount(ctx context.Context, q querier, member int64) (bool, error) {
	var n int
	err := q.QueryRowContext(ctx, "SELECT COUNT(*) FROM store_test_accounts WHERE member_id=?", member).Scan(&n)
	return n == 1, err
}

// IsTestAccount reports the flag.
func (s *Service) IsTestAccount(member int64) (bool, error) {
	return isTestAccount(context.Background(), s.db, member)
}

// ---------------------------------------------------------------------------
// Orders.

// Order is one purchase of one year of one licence.
type Order struct {
	ID              string
	Member          int64
	LicenseID       string
	Kind            string
	AmountMinor     int64
	Currency        string
	Live            bool
	State           string
	Provider        string
	ProviderRef     string
	GrantedFrom     int64 // 0 until paid
	GrantedTo       int64
	PreviousExpires int64
	Created         int64
	Expires         int64
	Updated         int64
	Locked          bool   // a renewal at the locked price (valid only before the licence's end)
	Attention       string // the open attention entries' details (filled by AttentionOrders only)
	// ReceiptMine is set (not stored) on the order ApplyFact returns when this very call made it
	// paid and claimed its receipt: only that caller mails it.
	ReceiptMine bool
}

const orderColumns = "id,member_id,license_id,kind,amount_minor,currency,live,state,COALESCE(provider,''),COALESCE(provider_ref,''),COALESCE(granted_from,0),COALESCE(granted_to,0),COALESCE(previous_expires,0),created,expires,updated,locked"

func scanOrder(scan func(...any) error) (Order, error) {
	var o Order
	var live, lockedInt int
	err := scan(&o.ID, &o.Member, &o.LicenseID, &o.Kind, &o.AmountMinor, &o.Currency, &live, &o.State, &o.Provider, &o.ProviderRef,
		&o.GrantedFrom, &o.GrantedTo, &o.PreviousExpires, &o.Created, &o.Expires, &o.Updated, &lockedInt)
	o.Locked = lockedInt == 1
	o.Live = live == 1
	return o, err
}

func (s *Service) orderTx(ctx context.Context, q querier, id string) (Order, error) {
	o, err := scanOrder(q.QueryRowContext(ctx, "SELECT "+orderColumns+" FROM store_orders WHERE id=?", id).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return Order{}, ErrOrderNotFound
	}
	return o, err
}

// GetOrder reads one order.
func (s *Service) GetOrder(id string) (Order, error) {
	if !s.StoreReady() {
		return Order{}, ErrStoreNotReady
	}
	return s.orderTx(context.Background(), s.db, id)
}

// Orders lists a member's orders (member > 0) or every order, newest first.
func (s *Service) Orders(member int64) ([]Order, error) {
	if !s.StoreReady() {
		return nil, ErrStoreNotReady
	}
	query, args := "SELECT "+orderColumns+" FROM store_orders ORDER BY created DESC,id", []any{}
	if member > 0 {
		query, args = "SELECT "+orderColumns+" FROM store_orders WHERE member_id=? ORDER BY created DESC,id", []any{member}
	}
	rows, err := s.db.QueryContext(context.Background(), query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Order
	for rows.Next() {
		o, err := scanOrder(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

// OrderByProviderRef finds an order by the provider's checkout reference.
func (s *Service) OrderByProviderRef(provider, ref string) (Order, error) {
	if !s.StoreReady() {
		return Order{}, ErrStoreNotReady
	}
	o, err := scanOrder(s.db.QueryRowContext(context.Background(), "SELECT "+orderColumns+" FROM store_orders WHERE provider=? AND provider_ref=?", provider, ref).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return Order{}, ErrOrderNotFound
	}
	return o, err
}

// OrderByPayment finds the order a recorded payment belongs to.
func (s *Service) OrderByPayment(provider, paymentID string) (Order, error) {
	if !s.StoreReady() {
		return Order{}, ErrStoreNotReady
	}
	var id string
	err := s.db.QueryRowContext(context.Background(), "SELECT order_id FROM store_payments WHERE provider=? AND payment_id=?", provider, paymentID).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return Order{}, ErrOrderNotFound
	}
	if err != nil {
		return Order{}, err
	}
	return s.GetOrder(id)
}

// PaidAt is when the store first confirmed a payment for this order (0: none).
func (s *Service) PaidAt(orderID string) (int64, error) {
	var at sql.NullInt64
	err := s.db.QueryRowContext(context.Background(), "SELECT MIN(confirmed) FROM store_payments WHERE order_id=?", orderID).Scan(&at)
	return at.Int64, err
}

// Expected is what the provider must confirm for this order (Confirm's input).
func (o Order) Expected() payment.Expected {
	return payment.Expected{Kind: payment.OrderOneTime, Order: o.ID, LicenseID: o.LicenseID, AmountMinor: o.AmountMinor, Currency: o.Currency, Live: o.Live}
}

// expected is the order's Expected with what the store knows of its disputes (sixth round, 8): when
// a dispute of the order is known, the provider is asked for the payment's disputes whatever its own
// "disputed" mark says. A store that cannot say is read as knowing one (an extra read, never a
// missed one).
func (s *Service) expected(o Order) payment.Expected {
	e := o.Expected()
	if !s.hasFreezes {
		return e
	}
	var n int
	if err := s.db.QueryRowContext(context.Background(), "SELECT COUNT(*) FROM store_disputes WHERE order_id=?", o.ID).Scan(&n); err != nil || n > 0 {
		e.KnownDispute = true
	}
	return e
}

// CreateOrder starts the purchase of a year of a licence: its first paid year, or a renewal
// when it already had one. A second click while an order for the licence is still open
// returns that order. Charging off refuses; live is not enabled in this release; test mode
// only for accounts the operator flagged as test accounts.
//
// The price (the owner, 23 November 2026, and D-047 point 2): a renewal ordered before the
// licence's end keeps the price its last paid year cost (never higher than the list price
// in force); after the end it is a new purchase at the list price. No grace period exists.
func (s *Service) CreateOrder(member int64, licenseID string, mode ChargingMode) (Order, error) {
	switch mode {
	case ChargingTest:
	case ChargingLive:
		return Order{}, ErrChargingLiveDisabled
	default:
		return Order{}, ErrChargingOff
	}
	if !s.StoreReady() {
		return Order{}, ErrStoreNotReady
	}
	if !hex32.MatchString(licenseID) {
		return Order{}, ErrLicenseNotFound
	}
	ctx := context.Background()
	var out Order
	err := s.atomic(func(tx *sql.Tx) error {
		test, err := isTestAccount(ctx, tx, member)
		if err != nil {
			return err
		}
		if !test {
			return ErrNotATestAccount
		}
		// A frozen member starts no checkout (fifth round), not even on an order still open.
		if frozen, err := s.memberFrozen(ctx, tx, member); err != nil {
			return err
		} else if frozen {
			return ErrAccountFrozen
		}
		l, err := scanRow(tx.QueryRowContext(ctx, "SELECT "+rowColumns+" FROM licenses WHERE id=? AND member_id=? AND removed IS NULL", licenseID, member))
		if err != nil {
			return err
		}
		if l == nil {
			return ErrLicenseNotFound
		}
		if err := s.loadRevoked(ctx, tx, l); err != nil {
			return err
		}
		if l.Revoked {
			return ErrLicenseRevoked
		}
		now := s.Now()
		open, err := scanOrder(tx.QueryRowContext(ctx, "SELECT "+orderColumns+" FROM store_orders WHERE license_id=? AND state IN ('created','pending') AND expires>? ORDER BY created DESC LIMIT 1",
			licenseID, now).Scan)
		if err == nil {
			out = open
			return nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		q, err := s.quote(ctx, tx, l, now, false)
		if err != nil {
			return err
		}
		if q.WaitUntilEnd {
			return ErrBuyAfterEnd
		}
		kind, amount := q.Kind, q.AmountMinor
		id, err := payment.NewOrderReference(licenseID, false)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO store_orders(id,member_id,license_id,kind,amount_minor,currency,live,state,locked,created,expires,updated) VALUES(?,?,?,?,?,?,0,'created',?,?,?,?)",
			id, member, licenseID, kind, amount, "USD", boolInt(q.Locked), now, q.Expires, now); err != nil {
			return err
		}
		if err := s.audit(ctx, tx, memberActor(member), "order_created", id, "", kind+" "+strconv.FormatInt(amount, 10)+" USD test", ""); err != nil {
			return err
		}
		out, err = s.orderTx(ctx, tx, id)
		return err
	})
	return out, err
}

// Quote is what buying a year of a licence would be now: its kind, its price, where the year
// would start (the later of now and the current end, as granted on payment) and until when the
// order (and its checkout) can be paid.
type Quote struct {
	Kind        string
	AmountMinor int64
	Currency    string
	Locked      bool // a renewal before the end keeps the price its last paid year cost
	From, To    int64
	Expires     int64 // the order's end: a day, or the licence's end for a locked renewal
	// WaitUntilEnd: a locked renewal has less time before the licence's end than the
	// provider's shortest checkout; the year is bought as a new one after the end.
	WaitUntilEnd bool
}

// quote prices a year in one mode (live or test): "has paid before" and the locked price look
// only at that mode's payments (S2 review, 3). The price is locked only while the licence's
// current end was set by its last paid year -- never by a free renewal (S2 review, 2d).
func (s *Service) quote(ctx context.Context, q querier, l *row, now int64, live bool) (Quote, error) {
	price, err := s.currentPrice(ctx, q, "USD")
	if err != nil {
		return Quote{}, err
	}
	out := Quote{Kind: KindFirstYear, AmountMinor: price.AmountMinor, Currency: "USD", From: now, Expires: now + OrderLifetime}
	if l.Expires.Valid && l.Expires.Int64 > now {
		out.From = l.Expires.Int64
	}
	out.To = anniversary(out.From)
	// A renewal renews a year whose payment still stands (fix round after the first test-mode
	// trial, 5): a licence whose only bought year went back at the provider has no paid year to
	// renew and no price to keep (D-047 point 2 locks the price "while they renew without
	// interruption" what they paid), so it buys a first year at the list price, as any first
	// purchase (from the later of the payment's confirmation and the current end).
	var standing int
	if err := q.QueryRowContext(ctx, "SELECT COUNT(*) FROM store_orders WHERE license_id=? AND live=? AND state='paid'", l.ID, boolInt(live)).Scan(&standing); err != nil {
		return Quote{}, err
	}
	if standing == 0 {
		return out, nil
	}
	out.Kind = KindRenewal
	var amount, grantedTo, paidAt sql.NullInt64
	err = q.QueryRowContext(ctx, "SELECT o.amount_minor,o.granted_to,(SELECT MIN(confirmed) FROM store_payments p WHERE p.order_id=o.id) FROM store_orders o WHERE o.license_id=? AND o.live=? AND o.state='paid' AND o.currency='USD' ORDER BY o.granted_to DESC,o.updated DESC LIMIT 1",
		l.ID, boolInt(live)).Scan(&amount, &grantedTo, &paidAt)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return Quote{}, err
	}
	// The lock holds only while the licence is in paid time without a gap: now is still inside
	// its last paid year (an operator's gift after that year ended does not revive it).
	if !amount.Valid || !l.Expires.Valid || l.Expires.Int64 <= now || grantedTo.Int64 <= now || grantedTo.Int64 > l.Expires.Int64 || amount.Int64 > out.AmountMinor {
		return out, nil
	}
	var freeAfter int
	if err := q.QueryRowContext(ctx, "SELECT COUNT(*) FROM events WHERE license_id=? AND kind='renewed_free' AND created>=?", l.ID, paidAt.Int64).Scan(&freeAfter); err != nil {
		return Quote{}, err
	}
	if freeAfter > 0 {
		return out, nil // the end was moved by a free renewal: interrupted
	}
	// Uninterrupted: the price does not rise, and the order is valid only until the end.
	if l.Expires.Int64-now < MinimumOrderLifetime {
		out.WaitUntilEnd = true
		return out, nil
	}
	out.AmountMinor, out.Locked = amount.Int64, true
	if l.Expires.Int64 < out.Expires {
		out.Expires = l.Expires.Int64
	}
	return out, nil
}

// QuoteFor is the quote for a member's own licence (the page before payment).
func (s *Service) QuoteFor(member int64, licenseID string) (Quote, error) {
	if !s.StoreReady() {
		return Quote{}, ErrStoreNotReady
	}
	ctx := context.Background()
	l, err := scanRow(s.db.QueryRowContext(ctx, "SELECT "+rowColumns+" FROM licenses WHERE id=? AND member_id=? AND removed IS NULL", licenseID, member))
	if err != nil {
		return Quote{}, err
	}
	if l == nil {
		return Quote{}, ErrLicenseNotFound
	}
	if err := s.loadRevoked(ctx, s.db, l); err != nil {
		return Quote{}, err
	}
	if l.Revoked {
		return Quote{}, ErrLicenseRevoked
	}
	if frozen, err := s.memberFrozen(ctx, s.db, member); err != nil {
		return Quote{}, err
	} else if frozen {
		return Quote{}, ErrAccountFrozen // nothing is offered to buy while the member is frozen
	}
	return s.quote(ctx, s.db, l, s.Now(), false)
}

func memberActor(member int64) string { return "member:" + strconv.FormatInt(member, 10) }

// moveOrder changes an order's state only from an allowed predecessor.
func (s *Service) moveOrder(ctx context.Context, tx *sql.Tx, o *Order, to, actor, reason string) error {
	if o.State == to {
		return nil
	}
	allowed := false
	for _, next := range orderNext[o.State] {
		allowed = allowed || next == to
	}
	if !allowed {
		return errors.New("membership: order " + o.ID + " cannot go from " + o.State + " to " + to)
	}
	result, err := tx.ExecContext(ctx, "UPDATE store_orders SET state=?,updated=? WHERE id=? AND state=?", to, s.Now(), o.ID, o.State)
	if err != nil {
		return err
	}
	if n, _ := result.RowsAffected(); n != 1 {
		return errors.New("membership: order " + o.ID + " changed meanwhile")
	}
	if err := s.audit(ctx, tx, actor, "order_state", o.ID, o.State, to, reason); err != nil {
		return err
	}
	o.State = to
	return nil
}

// AttachCheckout records the provider's checkout reference (created -> pending). The same
// reference again is a no-op.
func (s *Service) AttachCheckout(orderID, provider, ref string) error {
	if !s.StoreReady() {
		return ErrStoreNotReady
	}
	ctx := context.Background()
	return s.atomic(func(tx *sql.Tx) error {
		o, err := s.orderTx(ctx, tx, orderID)
		if err != nil {
			return err
		}
		if o.ProviderRef != "" {
			if o.Provider == provider && o.ProviderRef == ref {
				return nil
			}
			return errors.New("membership: order " + orderID + " already has another checkout")
		}
		if _, err := tx.ExecContext(ctx, "UPDATE store_orders SET provider=?,provider_ref=?,updated=? WHERE id=?", provider, ref, s.Now(), orderID); err != nil {
			return err
		}
		if o.State == OrderCreated {
			return s.moveOrder(ctx, tx, &o, OrderPending, memberActor(o.Member), "checkout "+provider)
		}
		return nil
	})
}

// RecordEvent stores a provider's notification id once. fresh is false for a replay or a
// duplicate (the store still confirms the order: the provider's current state decides).
func (s *Service) RecordEvent(provider, eventID, kind, reference string) (bool, error) {
	if !s.StoreReady() {
		return false, ErrStoreNotReady
	}
	result, err := s.db.ExecContext(context.Background(), "INSERT INTO store_events(provider,event_id,kind,reference,received) VALUES(?,?,?,?,?) ON CONFLICT DO NOTHING",
		provider, eventID, kind, reference, s.Now())
	if err != nil {
		return false, err
	}
	n, _ := result.RowsAffected()
	return n == 1, nil
}

// ExpireOrder ends an unpaid order past its lifetime that the provider shows as not paid
// (the caller confirmed each one first: reconciliation).
// force ends it before its time (its checkout session ended at the provider).
func (s *Service) ExpireOrder(orderID, actor string, force bool) error {
	ctx := context.Background()
	return s.atomic(func(tx *sql.Tx) error {
		o, err := s.orderTx(ctx, tx, orderID)
		if err != nil {
			return err
		}
		if (o.State != OrderCreated && o.State != OrderPending) || (o.Expires > s.Now() && !force) {
			return nil
		}
		return s.moveOrder(ctx, tx, &o, OrderExpired, actor, "unpaid; its checkout ended")
	})
}

// ---------------------------------------------------------------------------
// Applying a confirmed fact: the only way an order is paid, a year granted or a refund
// completed.

// ApplyFact records a fact that Confirm returned for this order's Expected. A paid fact
// grants the year in the same transaction that records the payment, once per (provider,
// payment id); a refunded fact ends a first year (revoked, the generation raised); a
// mismatch marks the order for the operator and grants nothing.
func (s *Service) ApplyFact(orderID, provider, actor string, fact payment.Fact) (Order, error) {
	return s.applyFact(orderID, provider, actor, fact, nil, "", nil)
}

// applyFact is ApplyFact; expect is the operator's `apply` of the stored proposal of that plan (fifth
// round, 8): it is carried out only while the facts call for the same plan, and applied receives its
// words.
func (s *Service) applyFact(orderID, provider, actor string, fact payment.Fact, expect *string, reason string, applied *string) (Order, error) {
	if !s.StoreReady() {
		return Order{}, ErrStoreNotReady
	}
	ctx := context.Background()
	var out Order
	moved, movedOn := "", false // an `apply` whose plan moved on, and what the facts call for now
	err := s.atomic(func(tx *sql.Tx) error {
		o, err := s.orderTx(ctx, tx, orderID)
		if err != nil {
			return err
		}
		defer func() { out = o }()
		if expect != nil {
			// The operator's `apply` read the proposal before asking the provider: it is carried out
			// only if it is still open, as read, inside this transaction (sixth round, 5c).
			var open string
			err := tx.QueryRowContext(ctx, "SELECT p.action FROM store_attention a JOIN store_proposals p ON p.attention_id=a.id WHERE a.order_id=? AND a.kind=? AND a.state='open'",
				o.ID, AttentionProposal).Scan(&open)
			switch {
			case errors.Is(err, sql.ErrNoRows) || (err == nil && open != *expect):
				return errProposalGone
			case err != nil:
				return err
			}
		}
		now := s.Now()
		switch fact.Outcome {
		case payment.OutcomeMismatch:
			if o.State == OrderPaid || o.State == OrderRefunded || o.State == OrderMismatch {
				return s.audit(ctx, tx, actor, "mismatch_seen", o.ID, o.State, fact.Mismatch, "a later fact did not match; nothing changed")
			}
			if err := s.openAttention(ctx, tx, o.ID, actor, AttentionMismatch, "the provider's payment does not match the order: "+fact.Mismatch); err != nil {
				return err
			}
			return s.moveOrder(ctx, tx, &o, OrderMismatch, actor, "the provider's object does not match: "+fact.Mismatch)
		case payment.OutcomeNotPaid:
			if fact.Status == payment.StatusFailed && (o.State == OrderCreated || o.State == OrderPending) {
				return s.moveOrder(ctx, tx, &o, OrderFailed, actor, "the provider shows the payment failed")
			}
			// Fix round after the first test-mode trial, 3: a checkout that ended at the provider
			// unpaid (its time ran out, or it was ended by the API) can no longer be paid; the order
			// says so at once instead of "being confirmed" until its own end. Forward-only: an
			// expired order still becomes paid if the provider ever shows the money arrived.
			if fact.Status == payment.StatusExpired && (o.State == OrderCreated || o.State == OrderPending) {
				return s.moveOrder(ctx, tx, &o, OrderExpired, actor, "unpaid; its checkout ended at the provider")
			}
			return nil
		case payment.OutcomePaid, payment.OutcomeRefunded, payment.OutcomePartlyRefunded, payment.OutcomeReversed:
		default:
			return s.audit(ctx, tx, actor, "fact_ignored", o.ID, o.State, string(fact.Outcome), "not a payment of a first year")
		}
		// Defence in depth (S2 review, 11): the fact is this order's, in its mode, for its amount
		// and currency -- whatever the caller confirmed.
		if fact.PaymentID == "" || fact.LicenseID != o.LicenseID || fact.Live != o.Live || fact.Order != o.ID ||
			fact.PaidMinor != o.AmountMinor || !strings.EqualFold(fact.Currency, o.Currency) {
			return errors.New("membership: a fact that was not confirmed against this order")
		}
		// The payment, once per (provider, payment id).
		var owner string
		err = tx.QueryRowContext(ctx, "SELECT order_id FROM store_payments WHERE provider=? AND payment_id=?", provider, fact.PaymentID).Scan(&owner)
		switch {
		case errors.Is(err, sql.ErrNoRows):
			if _, err := tx.ExecContext(ctx, "INSERT INTO store_payments(provider,payment_id,order_id,outcome,paid_minor,refunded_minor,currency,live,disputed,confirmed,updated) VALUES(?,?,?,?,?,?,?,?,?,?,?)",
				provider, fact.PaymentID, o.ID, string(fact.Outcome), fact.PaidMinor, fact.RefundedMinor, strings.ToUpper(fact.Currency), boolInt(fact.Live), boolInt(fact.Disputed), now, now); err != nil {
				return err
			}
			if err := s.audit(ctx, tx, actor, "payment_recorded", o.ID, "", provider+" "+fact.PaymentID+" "+string(fact.Outcome), ""); err != nil {
				return err
			}
		case err != nil:
			return err
		case owner != o.ID:
			return errors.New("membership: payment " + fact.PaymentID + " belongs to another order")
		default:
			if _, err := tx.ExecContext(ctx, "UPDATE store_payments SET outcome=?,refunded_minor=?,disputed=?,updated=? WHERE provider=? AND payment_id=?",
				string(fact.Outcome), fact.RefundedMinor, boolInt(fact.Disputed), now, provider, fact.PaymentID); err != nil {
				return err
			}
		}
		if _, err := tx.ExecContext(ctx, "UPDATE store_payments SET dispute_status=? WHERE provider=? AND payment_id=?", fact.DisputeStatus, provider, fact.PaymentID); err != nil {
			return err
		}
		// A dispute changes nothing for the customer while it is open; the operator sees it, and
		// reconciliation asks again until it closes (S2 review 2, N5).
		switch {
		case fact.Disputed && fact.Outcome == payment.OutcomePartlyRefunded && fact.DisputeLostMinor > 0 && fact.DisputeStatus != "lost" && !DisputeClosed(fact.DisputeStatus):
			// Lost for part of the amount while ANOTHER dispute of the payment is open (fourth fix
			// round, 1): the open one keeps its own matter beside the partial one, with its status,
			// and reconciliation asks about it daily until it closes.
			if err := s.openAttention(ctx, tx, o.ID, actor, AttentionDispute, fact.DisputeStatus); err != nil {
				return err
			}
		case fact.Disputed && fact.Outcome == payment.OutcomePartlyRefunded && fact.DisputeLostMinor > 0:
			// Lost for part of the amount (third fix round after the review, 6), and no dispute is
			// open: what it took goes to the operator as a partial refund does, and the licence is
			// unchanged.
			if err := s.closeAttention(ctx, tx, o.ID, actor, AttentionDispute, "dispute lost for "+strconv.FormatInt(fact.DisputeLostMinor, 10)+" of "+
				strconv.FormatInt(fact.PaidMinor, 10)+": the licence is unchanged; the part taken back is its own matter"); err != nil {
				return err
			}
		case fact.Disputed && fact.Outcome != payment.OutcomeReversed && DisputeClosed(fact.DisputeStatus):
			if err := s.closeAttention(ctx, tx, o.ID, actor, AttentionDispute, "dispute "+fact.DisputeStatus+": nothing changes"); err != nil {
				return err
			}
		case fact.Disputed && fact.Outcome != payment.OutcomeReversed:
			if err := s.openAttention(ctx, tx, o.ID, actor, AttentionDispute, fact.DisputeStatus); err != nil {
				return err
			}
		}
		// A payment's grant and our own refunds (the operator's, or one made in the provider's
		// Dashboard) are applied as before, in both dispute modes (fifth round, 4 and 8).
		if !bankCaused(fact) {
			before := o.State
			if err := s.applyOutcome(ctx, tx, &o, actor, fact, now); err != nil {
				return err
			}
			// A payment that still arrives for a frozen member (its checkout was already open at the
			// provider) is recorded and granted as today, and the operator decides (sixth round, 6b).
			if fact.Outcome == payment.OutcomePaid && before != OrderPaid && o.State == OrderPaid {
				if frozen, err := s.memberFrozen(ctx, tx, o.Member); err != nil {
					return err
				} else if frozen {
					if err := s.openAttention(ctx, tx, o.ID, actor, AttentionPaidFrozen, "paid while the account is frozen: the payment was recorded and its year granted as for any payment "+
						"(the member's licences stay refused while the account is frozen); lift the freeze (membership unfreeze -operator NAME -email ADDRESS -reason TEXT) "+
						"or refund it (membership refund -operator NAME -order "+o.ID+" -reason TEXT): your decision"); err != nil {
						return err
					}
				}
			}
		}
		// What a bank's dispute calls for (the owner's rule, fifth round): computed once, then
		// carried out in this same transaction ("auto") or stored as the operator's proposal ("ask").
		plan, err := s.planBank(ctx, tx, &o, provider, actor, fact, now)
		if err != nil {
			return err
		}
		mode, err := disputeMode(ctx, tx)
		if err != nil {
			return err
		}
		switch {
		case expect != nil && plan.key() != *expect:
			moved, movedOn = plan.words(), true
			return s.propose(ctx, tx, &o, actor, plan, now)
		case expect != nil:
			if err := s.execBank(ctx, tx, &o, provider, actor, fact, plan, now); err != nil {
				return err
			}
			if err := s.closeAttention(ctx, tx, o.ID, actor, AttentionProposal, "applied by the operator: "+reason); err != nil {
				return err
			}
			if applied != nil {
				*applied = plan.words()
			}
			return s.audit(ctx, tx, actor, "proposal_applied", o.ID, *expect, "applied", reason)
		case mode == DisputeModeAuto:
			if err := s.execBank(ctx, tx, &o, provider, actor, fact, plan, now); err != nil {
				return err
			}
			if plan.freeze {
				// A proposal still open from the "ask" mode for the same thing is closed: the system
				// has done it by itself (sixth round, 5b).
				return s.closeFreezeProposals(ctx, tx, &o, actor)
			}
			return nil
		}
		return s.propose(ctx, tx, &o, actor, plan, now)
	})
	if err == nil && movedOn {
		return out, ErrMovedOn{Now: moved}
	}
	return out, err
}

// applyOutcome applies a confirmed payment fact's outcome to its order: a year granted, a partial
// taking-back listed, a reversal or a refund completed.
func (s *Service) applyOutcome(ctx context.Context, tx *sql.Tx, o *Order, actor string, fact payment.Fact, now int64) error {
	switch fact.Outcome {
	case payment.OutcomePaid:
		if o.State == OrderPaid || o.State == OrderRefunded || o.State == OrderMismatch {
			return nil // granted once; a replay changes nothing
		}
		return s.grantYear(ctx, tx, o, actor, now, false)
	case payment.OutcomePartlyRefunded:
		return s.openAttention(ctx, tx, o.ID, actor, AttentionPartRefund, partialDetail(fact))
	case payment.OutcomeReversed:
		// The dispute's matter closes with what was really taken (third fix round after the
		// review, 1b): with a later paid year standing, that may be part of its term or nothing.
		took, err := s.completeRefund(ctx, tx, o, actor, now, WhyDisputeLost)
		if err != nil {
			return err
		}
		return s.closeAttention(ctx, tx, o.ID, actor, AttentionDispute, WhyDisputeLost+": "+took)
	default: // refunded in full
		_, err := s.completeRefund(ctx, tx, o, actor, now, WhyRefunded)
		return err
	}
}

// partialDetail is the operator's matter of a payment partly given or taken back.
func partialDetail(fact payment.Fact) string {
	detail := strconv.FormatInt(fact.RefundedMinor, 10) + " of " + strconv.FormatInt(fact.PaidMinor, 10) + " given back at the provider"
	// A disputed amount "can differ, usually because of currency fluctuation or because only
	// part of the order is disputed" (Stripe's dispute object): a whole-order dispute lost for
	// a little less than was paid is listed here, so the operator is told what to check
	// (fourth fix round, 2); no tolerance is applied.
	const check = "; a disputed amount can differ from the payment, for example by currency fluctuation: look at the dispute at the provider to see whether the whole payment went back"
	switch {
	case fact.DisputeLostMinor > 0 && fact.RefundedMinor > 0:
		detail = strconv.FormatInt(fact.DisputeLostMinor, 10) + " of " + strconv.FormatInt(fact.PaidMinor, 10) + " taken back by a lost dispute and " +
			strconv.FormatInt(fact.RefundedMinor, 10) + " given back by a refund at the provider; the licence is unchanged" + check
	case fact.DisputeLostMinor > 0:
		detail = strconv.FormatInt(fact.DisputeLostMinor, 10) + " of " + strconv.FormatInt(fact.PaidMinor, 10) + " taken back by a lost dispute at the provider; the licence is unchanged" + check
	}
	return detail
}

// DisputeClosed says whether a dispute's status is final and leaves the payment with us (won,
// an inquiry closed, a prevented one). Lost is final too, but takes the payment back.
func DisputeClosed(status string) bool {
	switch status {
	case "won", "warning_closed", "prevented":
		return true
	}
	return false
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// grantYear moves the licence's end by one year. A renewal at the locked price continues from
// the old end, whenever its confirmation arrives: its checkout could only be paid before the
// licence's end (its session ended then), so a payment made in time is always honoured (S2
// review 2, N1). Otherwise the year runs from the later of the confirmation and the current
// end (the first year: the coordinator's confirmed reading; a renewal after the end: from the
// payment). operator is the operator's grant of a payment that could not be granted.
func (s *Service) grantYear(ctx context.Context, tx *sql.Tx, o *Order, actor string, now int64, operator bool) error {
	l, err := scanRow(tx.QueryRowContext(ctx, "SELECT "+rowColumns+" FROM licenses WHERE id=?", o.LicenseID))
	if err != nil {
		return err
	}
	if l == nil {
		return errors.New("membership: order " + o.ID + " names a licence that does not exist")
	}
	if err := s.loadRevoked(ctx, tx, l); err != nil {
		return err
	}
	// Nothing is granted into nothing: the payment is recorded, the order goes to the
	// operator, who can grant it later (GrantOrder).
	refuse := func(why string) error {
		if operator {
			return errors.New("membership: cannot grant: " + why)
		}
		if err := s.openAttention(ctx, tx, o.ID, actor, AttentionNotGranted, why); err != nil {
			return err
		}
		return s.moveOrder(ctx, tx, o, OrderMismatch, actor, "a payment arrived; no year could be added: "+why)
	}
	switch {
	case l.Removed.Valid:
		return refuse(NotGrantedRemoved)
	case l.Revoked:
		return refuse(NotGrantedRevoked)
	}
	if !o.Live && !operator {
		test, err := isTestAccount(ctx, tx, o.Member)
		if err != nil {
			return err
		}
		if !test {
			return refuse(NotGrantedUnflagged)
		}
	}
	// The start (S2 third look, F6): a locked renewal confirmed automatically continues from the
	// old end, never back-dated beyond its own checkout's end (the end may have moved earlier
	// meanwhile); the operator's late grant starts no earlier than now.
	from := now
	if o.Locked && !operator && o.Expires < from {
		from = o.Expires
	}
	if l.Expires.Valid && l.Expires.Int64 > from {
		from = l.Expires.Int64
	}
	to := anniversary(from)
	if _, err := tx.ExecContext(ctx, "UPDATE licenses SET expires=? WHERE id=?", to, l.ID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "UPDATE store_orders SET granted_from=?,granted_to=?,previous_expires=?,updated=? WHERE id=?",
		from, to, l.Expires.Int64, now, o.ID); err != nil {
		return err
	}
	o.GrantedFrom, o.GrantedTo, o.PreviousExpires = from, to, l.Expires.Int64
	if err := event(ctx, tx, now, l.Member, &l.ID, "paid_year"); err != nil {
		return err
	}
	if err := s.audit(ctx, tx, actor, "year_granted", l.ID, strconv.FormatInt(l.Expires.Int64, 10), strconv.FormatInt(to, 10), "order "+o.ID); err != nil {
		return err
	}
	if err := s.moveOrder(ctx, tx, o, OrderPaid, actor, "the payment was confirmed"); err != nil {
		return err
	}
	// The receipt is claimed in the same transaction (one mail): owed until it went.
	result, err := tx.ExecContext(ctx, "UPDATE store_orders SET receipt_owed=? WHERE id=? AND receipt_owed IS NULL", now, o.ID)
	if err != nil {
		return err
	}
	n, _ := result.RowsAffected()
	o.ReceiptMine = n == 1
	return nil
}

// Why a payment could not be granted (the attention entry's detail; the member's page says it).
const (
	NotGrantedRemoved   = "the licence was removed"
	NotGrantedRevoked   = "the licence was revoked"
	NotGrantedUnflagged = "a test payment for an account that is no longer a test account"
)

// Attention kinds: what the operator must look at for an order. Each is its own entry with
// its own state; an entry closes by itself when the matter is applied or settled, or by the
// operator's `attend` (S2 review 2, N6).
const (
	AttentionMismatch    = "mismatch"    // the provider's object did not match the order
	AttentionNotGranted  = "not_granted" // a payment arrived; no year could be added (detail: why)
	AttentionPartRefund  = "partial_refund"
	AttentionDispute     = "dispute"     // an open dispute (detail: its status)
	AttentionRefund      = "refund"      // the operator's refund got a final answer
	AttentionUnconfirmed = "unconfirmed" // reconciliation could not confirm it (not "unreachable")
	// AttentionUsedReversed (third fix round after the review, 1): a payment went back while a
	// later paid year stood, and part or all of its term had already been used; that used time
	// was not taken back (it cannot be) and the licence runs on. Open until the operator's
	// `attend`: nothing applied or settled closes it.
	AttentionUsedReversed = "used_time_reversed"
)

// Why a payment went back (the order's log, the revocation's reason).
const (
	WhyRefunded    = "refunded at the provider"
	WhyDisputeLost = "dispute lost"
)

// daysOf says a span of seconds in days for the operator's words.
func daysOf(seconds int64) string {
	switch {
	case seconds <= 0:
		return "0 days"
	case seconds < 86400:
		return "less than a day"
	case seconds == 86400:
		return "1 day"
	case seconds%86400 == 0:
		return strconv.FormatInt(seconds/86400, 10) + " days"
	}
	return "about " + strconv.FormatInt((seconds+43200)/86400, 10) + " days"
}

// openAttention opens (or refreshes the detail of) an order's entry of this kind.
func (s *Service) openAttention(ctx context.Context, tx *sql.Tx, orderID, actor, kind, detail string) error {
	var current string
	err := tx.QueryRowContext(ctx, "SELECT detail FROM store_attention WHERE order_id=? AND kind=? AND state='open'", orderID, kind).Scan(&current)
	switch {
	case err == nil && current == detail:
		return nil // already open with this detail: no new line in the log
	case err == nil:
		if _, err := tx.ExecContext(ctx, "UPDATE store_attention SET detail=? WHERE order_id=? AND kind=? AND state='open'", detail, orderID, kind); err != nil {
			return err
		}
	case errors.Is(err, sql.ErrNoRows):
		if _, err := tx.ExecContext(ctx, "INSERT INTO store_attention(order_id,kind,detail,state,opened) VALUES(?,?,?,'open',?)", orderID, kind, detail, s.Now()); err != nil {
			return err
		}
	default:
		return err
	}
	return s.audit(ctx, tx, actor, "attention_opened", orderID, kind, detail, "")
}

// closeAttention closes an order's open entry of this kind (nothing when there is none).
func (s *Service) closeAttention(ctx context.Context, tx *sql.Tx, orderID, actor, kind, reason string) error {
	result, err := tx.ExecContext(ctx, "UPDATE store_attention SET state='closed',closed=?,closed_by=?,close_reason=? WHERE order_id=? AND kind=? AND state='open'",
		s.Now(), actor, reason, orderID, kind)
	if err != nil {
		return err
	}
	if n, _ := result.RowsAffected(); n == 0 {
		return nil
	}
	return s.audit(ctx, tx, actor, "attention_closed", orderID, kind, "closed", reason)
}

// completeRefund applies a refund or a lost dispute that happened at the provider (there are
// no refunds by policy; the operator's exceptional act or a chargeback still arrives as a
// confirmed fact). It takes back exactly the time THIS payment gave (S2 review 2): later paid
// years stay. While a later paid year stands, that is the part of its term not used yet
// (takeBackUnused). If what remains has already ended, the licence is ended: revoked in one statement
// that clears the binding and raises the generation, its end set to now at the latest (so the
// PHP service, which does not read "revoked", also refuses it), with the end it had kept for
// `reinstate`. A payment that was never granted (a mismatch) is settled; nothing to undo.
// took says in plain words what was really taken (third fix round after the review, 1b): the
// dispute's matter closes with it.
func (s *Service) completeRefund(ctx context.Context, tx *sql.Tx, o *Order, actor string, now int64, why string) (took string, err error) {
	if o.State == OrderRefunded {
		return "it had already gone back; nothing more was taken", nil
	}
	if o.State == OrderMismatch {
		for _, kind := range []string{AttentionMismatch, AttentionNotGranted} {
			if err := s.closeAttention(ctx, tx, o.ID, actor, kind, Settled+why); err != nil {
				return "", err
			}
		}
		return "nothing had been granted, so nothing was taken", s.audit(ctx, tx, actor, "settled", o.ID, o.State, why, "the payment went back at the provider; nothing was granted")
	}
	took = "nothing had been granted, so nothing was taken"
	if o.State == OrderPaid {
		var expires int64
		if err := tx.QueryRowContext(ctx, "SELECT COALESCE(expires,0) FROM licenses WHERE id=?", o.LicenseID).Scan(&expires); err != nil {
			return "", err
		}
		// Later paid years of the SAME mode only (third fix round after the review, 7c): test money
		// never stands for live time, nor the reverse.
		var later int
		if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM store_orders WHERE license_id=? AND id<>? AND state='paid' AND live=? AND granted_from>=?",
			o.LicenseID, o.ID, boolInt(o.Live), o.GrantedTo).Scan(&later); err != nil {
			return "", err
		}
		if later > 0 {
			if took, err = s.takeBackUnused(ctx, tx, o, actor, expires, now, why); err != nil {
				return "", err
			}
		} else {
			// No later paid year stands: exactly as before this round (the only year, a year bought
			// on a running free term or trial, the last year; a gift after it stays counted as
			// before). The whole term goes back; nothing remaining in the past ends the licence.
			back := expires - (o.GrantedTo - o.GrantedFrom)
			if expires == o.GrantedTo {
				back = o.PreviousExpires // nothing changed since: exactly what it was
			}
			if back > now {
				took = "its whole term (" + daysOf(o.GrantedTo-o.GrantedFrom) + ") was taken back"
				if _, err := tx.ExecContext(ctx, "UPDATE licenses SET expires=? WHERE id=?", back, o.LicenseID); err != nil {
					return "", err
				}
				if err := s.audit(ctx, tx, actor, "year_taken_back", o.LicenseID, strconv.FormatInt(expires, 10), strconv.FormatInt(back, 10), "order "+o.ID+": "+why+": "+took); err != nil {
					return "", err
				}
			} else {
				took = "without its term no bought time remained after now, so the licence was ended (revoked)"
				if err := s.revoke(ctx, tx, o, actor, expires, now, o.GrantedTo-o.GrantedFrom, why, took); err != nil {
					return "", err
				}
			}
		}
	}
	// The order's other matters are settled with it (S2 third look, F9). The used-time matter is
	// not among them: it stays open until the operator's attend.
	for _, kind := range []string{AttentionPartRefund, AttentionRefund} {
		if err := s.closeAttention(ctx, tx, o.ID, actor, kind, Settled+why); err != nil {
			return "", err
		}
	}
	if _, err := tx.ExecContext(ctx, "UPDATE store_refunds SET state='done',outcome='refunded',updated=? WHERE order_id=? AND state IN ('requested','sent')", now, o.ID); err != nil {
		return "", err
	}
	return took, s.moveOrder(ctx, tx, o, OrderRefunded, actor, why)
}

// takeBackUnused applies a payment that went back while a LATER paid year of the same licence
// still stands (second fix round after the review, 2; the design: "takes back exactly the time
// that payment gave; later paid years stay; if nothing remains, the licence is ended"). Time
// already used cannot be given back, so what the payment takes with it is the part of its own
// term not used yet: from the later of now and its start to its end, nothing once its term is
// over. The later paid years move back by exactly that and keep their length, and the licence's
// end moves back with them. The licence goes on while bought time remains after now. A standing
// later year can itself be over -- the licence lapsed -- and then nothing bought remains: the
// licence is ended (revoked, as always), and the revocation records what was really taken (third
// fix round after the review, 7a: nothing, when the term had been used).
//
// Time that was used and whose payment went back is money the operator lost unseen (third fix
// round after the review, 1): whenever the going back takes less than the payment's whole term
// and the licence goes on, a matter of its own kind (AttentionUsedReversed) opens in the same
// transaction and stays open until the operator's `attend`.
func (s *Service) takeBackUnused(ctx context.Context, tx *sql.Tx, o *Order, actor string, expires, now int64, why string) (string, error) {
	start := o.GrantedFrom
	if now > start {
		start = now
	}
	taken := o.GrantedTo - start
	if taken < 0 {
		taken = 0
	}
	whole := o.GrantedTo - o.GrantedFrom
	back := expires - taken
	took := daysOf(taken) + " not used yet of its term of " + daysOf(whole) + " were taken back"
	switch {
	case taken == 0:
		took = "nothing was taken back: its term of " + daysOf(whole) + " had already been used"
	case taken < whole:
		took += "; " + daysOf(whole-taken) + " already used were not"
	}
	// What this payment's going back took, on the order itself (its page says it), also when the
	// licence ends with it.
	if err := s.audit(ctx, tx, actor, TimeTakenBack, o.ID, strconv.FormatInt(o.GrantedFrom, 10)+"-"+strconv.FormatInt(o.GrantedTo, 10), strconv.FormatInt(taken, 10), why+": "+took); err != nil {
		return "", err
	}
	if back <= now {
		took += "; no bought time remained after now, so the licence was ended (revoked)"
		return took, s.revoke(ctx, tx, o, actor, expires, now, taken, why, took)
	}
	if taken < whole {
		// How many payments of this licence have gone back so far, this one included.
		var gone int
		// Of the same mode (fourth fix round, 4b), as the later-year queries are.
		if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM store_orders WHERE license_id=? AND id<>? AND state='refunded' AND live=?", o.LicenseID, o.ID, boolInt(o.Live)).Scan(&gone); err != nil {
			return "", err
		}
		cause := "refunded"
		if why == WhyDisputeLost {
			cause = "dispute lost"
		}
		detail := "its payment went back (" + cause + ") after " + daysOf(whole-taken) + " of its term of " + daysOf(whole) +
			" had been used; that used time was not taken back and the licence runs on; payments of this licence gone back so far: " + strconv.Itoa(gone+1)
		if err := s.openAttention(ctx, tx, o.ID, actor, AttentionUsedReversed, detail); err != nil {
			return "", err
		}
	}
	if taken == 0 {
		return took, nil // its term was over: the licence and the later years are as they were
	}
	if _, err := tx.ExecContext(ctx, "UPDATE licenses SET expires=? WHERE id=?", back, o.LicenseID); err != nil {
		return "", err
	}
	if err := s.audit(ctx, tx, actor, "year_taken_back", o.LicenseID, strconv.FormatInt(expires, 10), strconv.FormatInt(back, 10), "order "+o.ID+": "+why+": "+took); err != nil {
		return "", err
	}
	// The later paid years move back by what was taken, so each one's stored term is the time it
	// now covers (the payments list shows it, and the price lock -- "the price the last paid year
	// cost" -- still finds the last year whose payment stands inside the licence's end). Each
	// moved order leaves its own trace in the same transaction (second fix round after the
	// review, 3): which order, its old and new term, and because of which order.
	rows, err := tx.QueryContext(ctx, "SELECT id,granted_from,granted_to FROM store_orders WHERE license_id=? AND id<>? AND state='paid' AND live=? AND granted_from>=? ORDER BY granted_from,id",
		o.LicenseID, o.ID, boolInt(o.Live), o.GrantedTo)
	if err != nil {
		return "", err
	}
	type term struct {
		id       string
		from, to int64
	}
	var moving []term
	for rows.Next() {
		var m term
		if err := rows.Scan(&m.id, &m.from, &m.to); err != nil {
			rows.Close()
			return "", err
		}
		moving = append(moving, m)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return "", err
	}
	for _, m := range moving {
		result, err := tx.ExecContext(ctx, "UPDATE store_orders SET granted_from=granted_from-?,granted_to=granted_to-?,"+
			"previous_expires=CASE WHEN previous_expires>=? THEN previous_expires-? ELSE previous_expires END,updated=? "+
			"WHERE id=? AND state='paid' AND granted_from=? AND granted_to=?",
			taken, taken, o.GrantedTo, taken, now, m.id, m.from, m.to)
		if err != nil {
			return "", err
		}
		if n, _ := result.RowsAffected(); n != 1 {
			return "", errors.New("membership: order " + m.id + " changed meanwhile")
		}
		if err := s.audit(ctx, tx, actor, TermMoved, m.id, strconv.FormatInt(m.from, 10)+"-"+strconv.FormatInt(m.to, 10),
			strconv.FormatInt(m.from-taken, 10)+"-"+strconv.FormatInt(m.to-taken, 10), "order "+o.ID+" went back: "+why); err != nil {
			return "", err
		}
	}
	return took, nil
}

// TermMoved is the audit action on a paid order whose term moved earlier because an earlier
// payment of its licence went back (before and after: "from-to" in Unix seconds).
const TermMoved = "term_moved"

// TermWasMoved says whether a paid order's term was moved by an earlier payment going back.
func (s *Service) TermWasMoved(orderID string) (bool, error) {
	var n int
	err := s.db.QueryRowContext(context.Background(), "SELECT COUNT(*) FROM store_audit WHERE target=? AND action=?", orderID, TermMoved).Scan(&n)
	return n > 0, err
}

// TimeTakenBack is the audit action, on a refunded order, that says how many seconds of its term
// its going back took while a later paid year stood (0: its term had been used).
const TimeTakenBack = "time_taken_back"

// Settled starts an attention entry's close reason when the payment went back at the provider.
const Settled = "settled: "

// revoke ends a licence whose remaining time is gone: the binding cleared and the generation
// raised in one statement (the rule). The append-only history keeps the end it had, the order
// and the time taken back (taken: what the going back really took, which `reinstate` leaves
// out), and why (a refund or a lost dispute).
func (s *Service) revoke(ctx context.Context, tx *sql.Tx, o *Order, actor string, expiresBefore, now, taken int64, why, took string) error {
	mark := "refunded"
	if why == WhyDisputeLost {
		mark = "dispute_lost"
	}
	result, err := tx.ExecContext(ctx, "UPDATE licenses SET revoked=?,revoked_reason=?,server_id=NULL,server_ip=NULL,hostname=NULL,expires=MIN(COALESCE(expires,?),?),generation=generation+1 WHERE id=? AND revoked IS NULL",
		now, mark, now, now, o.LicenseID)
	if err != nil {
		return err
	}
	if n, _ := result.RowsAffected(); n == 0 {
		return nil
	}
	if _, err := tx.ExecContext(ctx, "INSERT INTO store_revocations(license_id,order_id,at,expires_before,taken_back,reason) VALUES(?,?,?,?,?,?)",
		o.LicenseID, o.ID, now, expiresBefore, taken, why); err != nil {
		return err
	}
	var member int64
	if err := tx.QueryRowContext(ctx, "SELECT member_id FROM licenses WHERE id=?", o.LicenseID).Scan(&member); err != nil {
		return err
	}
	if err := event(ctx, tx, now, member, &o.LicenseID, "revoked_"+mark); err != nil {
		return err
	}
	return s.audit(ctx, tx, actor, "licence_revoked", o.LicenseID, strconv.FormatInt(expiresBefore, 10), "revoked", "order "+o.ID+": "+why+": "+took)
}

// ---------------------------------------------------------------------------
// Refunds: there are none by policy (the owner, 23 November 2026: "hiçbir zaman iade yok").
// The operator's exceptional act remains, with a reason, executed through the provider's
// Refund with confirm-first and completed only by a confirmed fact. No page offers it.

// Refund is one refund request and its attempt number.
type Refund struct {
	ID      int64
	OrderID string
	Attempt int
	State   string // requested, sent, done, refused, final
	Outcome string
}

// RequestRefund opens (or returns the open) refund of a paid order: an operator's exceptional
// act with a reason. The attempt is persisted before the provider is asked; after a definite
// refusal the next request raises it.
func (s *Service) RequestRefund(actor, orderID, reason string) (Refund, error) {
	if strings.TrimSpace(reason) == "" {
		return Refund{}, ErrInvalidRequest
	}
	if !s.StoreReady() {
		return Refund{}, ErrStoreNotReady
	}
	ctx := context.Background()
	var out Refund
	err := s.atomic(func(tx *sql.Tx) error {
		o, err := s.orderTx(ctx, tx, orderID)
		if err != nil {
			return err
		}
		if o.State != OrderPaid {
			return ErrRefundNotPossible
		}
		open, err := scanRefund(tx.QueryRowContext(ctx, "SELECT id,order_id,attempt,state,outcome FROM store_refunds WHERE order_id=? AND state IN ('requested','sent')", o.ID).Scan)
		if err == nil {
			out = open
			return nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		var final int
		if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM store_refunds WHERE order_id=? AND state IN ('done','final')", o.ID).Scan(&final); err != nil {
			return err
		}
		if final > 0 {
			return ErrRefundNotPossible
		}
		var attempt int
		if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM store_refunds WHERE order_id=?", o.ID).Scan(&attempt); err != nil {
			return err
		}
		now := s.Now()
		result, err := tx.ExecContext(ctx, "INSERT INTO store_refunds(order_id,attempt,state,requested_by,reason,created,updated) VALUES(?,?,'requested',?,?,?,?)",
			o.ID, attempt, actor, reason, now, now)
		if err != nil {
			return err
		}
		id, _ := result.LastInsertId()
		if err := s.audit(ctx, tx, actor, "refund_requested", o.ID, "", "attempt "+strconv.Itoa(attempt), reason); err != nil {
			return err
		}
		out = Refund{ID: id, OrderID: o.ID, Attempt: attempt, State: "requested"}
		return nil
	})
	return out, err
}

func scanRefund(scan func(...any) error) (Refund, error) {
	var r Refund
	err := scan(&r.ID, &r.OrderID, &r.Attempt, &r.State, &r.Outcome)
	return r, err
}

// Refunds lists an order's refund requests, oldest first.
func (s *Service) Refunds(orderID string) ([]Refund, error) {
	if !s.StoreReady() {
		return nil, ErrStoreNotReady
	}
	rows, err := s.db.QueryContext(context.Background(), "SELECT id,order_id,attempt,state,outcome FROM store_refunds WHERE order_id=? ORDER BY id", orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Refund
	for rows.Next() {
		r, err := scanRefund(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// RefundAnswered records what the provider's Refund answered for this attempt:
//   - nil: accepted (the money is on its way); the refund completes when a confirmed fact
//     shows it refunded;
//   - ErrProviderUnavailable / ErrProviderBusy: unknown; the same attempt is asked again;
//   - ErrProviderRefused: refused; the next request raises the attempt;
//   - ErrAlreadyRefunded: the provider already gave it back; a confirmed fact completes it;
//   - any other final answer (disputed, mismatch, partly refunded, nothing paid): final, for
//     the operator.
func (s *Service) RefundAnswered(refundID int64, actor string, answer error) error {
	if !s.StoreReady() {
		return ErrStoreNotReady
	}
	state, outcome := "sent", "being processed"
	switch {
	case answer == nil:
	case errors.Is(answer, payment.ErrProviderUnavailable), errors.Is(answer, payment.ErrProviderBusy):
		outcome = "unknown; asked again"
	case errors.Is(answer, payment.ErrProviderRefused):
		state, outcome = "refused", "refused by the provider"
	case errors.Is(answer, payment.ErrAlreadyRefunded):
		outcome = "already refunded at the provider"
	case errors.Is(answer, payment.ErrDisputed):
		state, outcome = "final", "disputed"
	case errors.Is(answer, payment.ErrDisputeLostPart):
		state, outcome = "final", "part taken back by a lost dispute, none open"
	case errors.Is(answer, payment.ErrPartlyRefunded):
		state, outcome = "final", "partly refunded"
	case errors.Is(answer, payment.ErrMismatch):
		state, outcome = "final", "mismatch"
	case errors.Is(answer, payment.ErrNothingPaid):
		state, outcome = "final", "nothing paid"
	default:
		outcome = "unknown; asked again"
	}
	ctx := context.Background()
	return s.atomic(func(tx *sql.Tx) error {
		r, err := scanRefund(tx.QueryRowContext(ctx, "SELECT id,order_id,attempt,state,outcome FROM store_refunds WHERE id=?", refundID).Scan)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrOrderNotFound
		}
		if err != nil {
			return err
		}
		if r.State != "requested" && r.State != "sent" {
			return nil
		}
		if _, err := tx.ExecContext(ctx, "UPDATE store_refunds SET state=?,outcome=?,updated=? WHERE id=?", state, outcome, s.Now(), refundID); err != nil {
			return err
		}
		if state == "final" {
			if err := s.openAttention(ctx, tx, r.OrderID, actor, AttentionRefund, "the operator's refund got a final answer: "+outcome); err != nil {
				return err
			}
		}
		return s.audit(ctx, tx, actor, "refund_answered", r.OrderID, r.State, state+": "+outcome, "attempt "+strconv.Itoa(r.Attempt))
	})
}

// ---------------------------------------------------------------------------
// Operator: a gift extension (a year or days by hand, with a reason).

// ExtendByHand moves a licence's end by days, from the later of now and the current end;
// an operator act with a reason (a gift). It never touches the binding or the generation.
func (s *Service) ExtendByHand(actor, reason, licenseID string, days int) error {
	if strings.TrimSpace(reason) == "" || days <= 0 || days > 3660 || !hex32.MatchString(licenseID) {
		return ErrInvalidRequest
	}
	ctx := context.Background()
	return s.atomic(func(tx *sql.Tx) error {
		l, err := scanRow(tx.QueryRowContext(ctx, "SELECT "+rowColumns+" FROM licenses WHERE id=? AND removed IS NULL", licenseID))
		if err != nil {
			return err
		}
		if l == nil {
			return ErrLicenseNotFound
		}
		if err := s.loadRevoked(ctx, tx, l); err != nil {
			return err
		}
		if l.Revoked {
			return ErrLicenseRevoked
		}
		from := s.Now()
		if l.Expires.Valid && l.Expires.Int64 > from {
			from = l.Expires.Int64
		}
		to := from + int64(days)*86400
		if _, err := tx.ExecContext(ctx, "UPDATE licenses SET expires=? WHERE id=?", to, l.ID); err != nil {
			return err
		}
		if err := event(ctx, tx, s.Now(), l.Member, &l.ID, "extended_by_operator"); err != nil {
			return err
		}
		return s.audit(ctx, tx, actor, "extended_by_hand", l.ID, strconv.FormatInt(l.Expires.Int64, 10), strconv.FormatInt(to, 10), reason)
	})
}

// LicenceRevocation says whether and why the store revoked a licence (false when the file
// has no store).
func (s *Service) LicenceRevocation(licenseID string) (bool, string, error) {
	if !s.hasRevoked {
		return false, "", nil
	}
	var at sql.NullInt64
	var why sql.NullString
	err := s.db.QueryRowContext(context.Background(), "SELECT revoked,revoked_reason FROM licenses WHERE id=?", licenseID).Scan(&at, &why)
	if errors.Is(err, sql.ErrNoRows) {
		return false, "", nil
	}
	return at.Valid, why.String, err
}

// MemberIDByEmail finds a member for the operator's commands (0 when there is none).
func (s *Service) MemberIDByEmail(email string) (int64, error) {
	normal, err := normalEmail(email)
	if err != nil {
		return 0, err
	}
	var id int64
	err = s.db.QueryRowContext(context.Background(), "SELECT id FROM members WHERE email=?", normal).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return id, err
}

// AttentionEntry is one open matter for the operator.
type AttentionEntry struct {
	Order  Order
	Kind   string
	Detail string
	Opened int64
}

// AttentionOrders lists the open entries (oldest first) and refunds that have been waiting at
// the provider for more than a day. Entries close by themselves when applied or settled, or
// by the operator's Attend (S2 review 2, N6).
func (s *Service) AttentionOrders() ([]AttentionEntry, error) {
	if !s.StoreReady() {
		return nil, ErrStoreNotReady
	}
	ctx := context.Background()
	rows, err := s.db.QueryContext(ctx, "SELECT a.order_id,a.kind,a.detail,a.opened FROM store_attention a WHERE a.state='open' "+
		"UNION ALL SELECT r.order_id,'refund_waiting','a refund has waited at the provider for more than a day',r.updated FROM store_refunds r WHERE r.state IN ('requested','sent') AND r.updated<? "+
		"ORDER BY 4", s.Now()-86400)
	if err != nil {
		return nil, err
	}
	type entry struct {
		order, kind, detail string
		opened              int64
	}
	var found []entry
	for rows.Next() {
		var e entry
		if err := rows.Scan(&e.order, &e.kind, &e.detail, &e.opened); err != nil {
			rows.Close()
			return nil, err
		}
		found = append(found, e)
	}
	rows.Close()
	var out []AttentionEntry
	for _, e := range found {
		o, err := s.orderTx(ctx, s.db, e.order)
		if err != nil {
			return nil, err
		}
		o.Attention = e.detail
		out = append(out, AttentionEntry{Order: o, Kind: e.kind, Detail: e.detail, Opened: e.opened})
	}
	return out, nil
}

// Attend closes the operator's open entry of an order (all kinds, or one), with a reason.
func (s *Service) Attend(actor, orderID, kind, reason string) (int, error) {
	if strings.TrimSpace(reason) == "" {
		return 0, ErrInvalidRequest
	}
	ctx := context.Background()
	closed := 0
	err := s.atomic(func(tx *sql.Tx) error {
		rows, err := tx.QueryContext(ctx, "SELECT kind FROM store_attention WHERE order_id=? AND state='open' AND (?='' OR kind=?)", orderID, kind, kind)
		if err != nil {
			return err
		}
		var kinds []string
		for rows.Next() {
			var k string
			if err := rows.Scan(&k); err != nil {
				rows.Close()
				return err
			}
			kinds = append(kinds, k)
		}
		rows.Close()
		for _, k := range kinds {
			if err := s.closeAttention(ctx, tx, orderID, actor, k, reason); err != nil {
				return err
			}
			closed++
		}
		return nil
	})
	return closed, err
}

// Cause is what the member's order page says about an order that did not become paid
// normally: the latest mismatch or "not granted" entry and whether it was settled (the payment
// went back at the provider).
func (s *Service) Cause(orderID string) (kind, detail string, open, settled bool, err error) {
	var reason sql.NullString
	var state string
	err = s.db.QueryRowContext(context.Background(), "SELECT kind,detail,state,close_reason FROM store_attention WHERE order_id=? AND kind IN (?,?) ORDER BY id DESC LIMIT 1",
		orderID, AttentionMismatch, AttentionNotGranted).Scan(&kind, &detail, &state, &reason)
	if errors.Is(err, sql.ErrNoRows) {
		return "", "", false, false, nil
	}
	return kind, detail, state == "open", strings.HasPrefix(reason.String, Settled), err
}

// TakenBack is what a refunded order's going back took of its term while a later paid year stood
// (seconds; known is false when it went back without one, as every order did before this rule).
func (s *Service) TakenBack(orderID string) (taken int64, known bool, err error) {
	var after string
	err = s.db.QueryRowContext(context.Background(), "SELECT after FROM store_audit WHERE target=? AND action=? ORDER BY id DESC LIMIT 1", orderID, TimeTakenBack).Scan(&after)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	// A value that does not parse (the log is append-only and could hold a row written by hand)
	// never turns the order page into an error: the page falls back to its general sentence
	// (third fix round after the review, 7b).
	taken, perr := strconv.ParseInt(after, 10, 64)
	if perr != nil || taken < 0 {
		return 0, false, nil
	}
	return taken, true, nil
}

// PaymentArrived says whether the store recorded a payment of this order that arrived at the
// provider and has not gone back (an order that could not be granted keeps its payment row).
func (s *Service) PaymentArrived(orderID string) (bool, error) {
	var n int
	err := s.db.QueryRowContext(context.Background(), "SELECT COUNT(*) FROM store_payments WHERE order_id=? AND outcome IN ('paid','partly_refunded') AND paid_minor>0", orderID).Scan(&n)
	return n > 0, err
}

// GrantCanWork says whether the operator's `grant` of this order could work as the store knows
// it (fourth fix round, 4a): GrantOrder counts only a payment recorded as paid (not one partly
// refunded), and grants nothing into a licence that is gone or revoked, nor a test-mode payment
// of an account that is no longer a test account. The provider is still asked by the grant itself.
func (s *Service) GrantCanWork(o Order) (bool, error) {
	ctx := context.Background()
	var paid int
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM store_payments WHERE order_id=? AND outcome='paid'", o.ID).Scan(&paid); err != nil || paid == 0 {
		return false, err
	}
	l, err := scanRow(s.db.QueryRowContext(ctx, "SELECT "+rowColumns+" FROM licenses WHERE id=?", o.LicenseID))
	if err != nil || l == nil || l.Removed.Valid {
		return false, err
	}
	if err := s.loadRevoked(ctx, s.db, l); err != nil || l.Revoked {
		return false, err
	}
	if !o.Live {
		return s.IsTestAccount(o.Member)
	}
	return true, nil
}

// AttentionOpen says whether an order has an open entry of this kind for the operator.
func (s *Service) AttentionOpen(orderID, kind string) (bool, error) {
	var n int
	err := s.db.QueryRowContext(context.Background(), "SELECT COUNT(*) FROM store_attention WHERE order_id=? AND kind=? AND state='open'", orderID, kind).Scan(&n)
	return n > 0, err
}

// MarkChecked records that reconciliation confirmed an order now (at most once a day each).
func (s *Service) MarkChecked(orderID string) error {
	_, err := s.db.ExecContext(context.Background(), "UPDATE store_orders SET checked=? WHERE id=?", s.Now(), orderID)
	return err
}

// CheckedAt is when reconciliation last confirmed an order (0: never).
func (s *Service) CheckedAt(orderID string) (int64, error) {
	var at sql.NullInt64
	err := s.db.QueryRowContext(context.Background(), "SELECT checked FROM store_orders WHERE id=?", orderID).Scan(&at)
	return at.Int64, err
}

// closeOpenOrders ends a removed licence's unpaid orders (S2 review, 4); a payment that still
// arrives for one is recorded, grants nothing and goes to the operator.
func (s *Service) closeOpenOrders(ctx context.Context, tx *sql.Tx, member int64, licenseID string) error {
	rows, err := tx.QueryContext(ctx, "SELECT "+orderColumns+" FROM store_orders WHERE license_id=? AND state IN ('created','pending')", licenseID)
	if err != nil {
		return err
	}
	var open []Order
	for rows.Next() {
		o, err := scanOrder(rows.Scan)
		if err != nil {
			rows.Close()
			return err
		}
		open = append(open, o)
	}
	rows.Close()
	for i := range open {
		if err := s.moveOrder(ctx, tx, &open[i], OrderExpired, memberActor(member), "the member removed the licence"); err != nil {
			return err
		}
	}
	return nil
}

// TrialDays is the first licence's free trial (D-047 point 6; the owner, 23 November 2026:
// "ilk seferde 30 gün trial var").
const TrialDays = 30

// MaxAwaitingPayment is how many licences an account may have waiting for their first year at
// a time.
const MaxAwaitingPayment = 3

// ErrTooManyAwaiting: the account already has MaxAwaitingPayment licences waiting for payment.
const ErrTooManyAwaiting Problem = "too_many_awaiting"

// IssueCharged creates a licence for an account that buys its years (S2 reviews). The first
// licence of an account in this mode is the 30-day trial -- unless the account held a free
// beta licence before, which was its free period. Any other licence waits for its first year:
// its end is its creation time, so neither this service nor the PHP service activates it, and
// the panels' contract is unchanged; its order is made only when the member asks to pay. At most
// MaxAwaitingPayment wait at a time. A second click within ten seconds creates nothing more.
func (s *Service) IssueCharged(member int64, mode ChargingMode) (Issued, bool, error) {
	if err := s.Limit("issue:"+strconv.FormatInt(member, 10), 10, 86400); err != nil {
		return Issued{}, false, err
	}
	if !s.StoreReady() {
		return Issued{}, false, ErrStoreNotReady
	}
	ctx := context.Background()
	var out Issued
	trial := false
	err := s.atomic(func(tx *sql.Tx) error {
		var id int64
		err := tx.QueryRowContext(ctx, "SELECT id FROM members WHERE id=? AND verified=1", member).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrAuthenticationRequired
		}
		if err != nil {
			return err
		}
		if frozen, err := s.memberFrozen(ctx, tx, member); err != nil {
			return err
		} else if frozen {
			return ErrFrozenLicences // no licence and no trial while frozen (sixth round, 6a)
		}
		now := s.Now()
		var last sql.NullInt64
		if err := tx.QueryRowContext(ctx, "SELECT MAX(created) FROM licenses WHERE member_id=?", member).Scan(&last); err != nil {
			return err
		}
		if last.Valid && now-last.Int64 < 10 {
			return errDoubleClick // the same click twice: one licence
		}
		used, err := s.trialUsed(ctx, tx, member, mode)
		if err != nil {
			return err
		}
		if !used {
			trial = true
			if out, err = s.insertLicence(ctx, tx, member, now+TrialDays*86400, "trial_started"); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "INSERT INTO store_trials(member_id,mode,license_id,started,ends) VALUES(?,?,?,?,?)", member, string(mode), out.ID, now, now+TrialDays*86400); err != nil {
				return err
			}
			return s.audit(ctx, tx, memberActor(member), "trial_started", out.ID, "", strconv.FormatInt(now+TrialDays*86400, 10), string(mode))
		}
		var waiting int
		if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM licenses l WHERE l.member_id=? AND l.removed IS NULL AND COALESCE(l.expires,0)<=l.created "+
			"AND NOT EXISTS (SELECT 1 FROM store_orders o WHERE o.license_id=l.id AND o.state='paid')", member).Scan(&waiting); err != nil {
			return err
		}
		if waiting >= MaxAwaitingPayment {
			return ErrTooManyAwaiting
		}
		if out, err = s.insertLicence(ctx, tx, member, now, "issued_awaiting_payment"); err != nil {
			return err
		}
		return s.audit(ctx, tx, memberActor(member), "licence_awaiting_payment", out.ID, "", "awaiting its first year", "")
	})
	if errors.Is(err, errDoubleClick) {
		return Issued{}, false, nil
	}
	return out, trial, err
}

var errDoubleClick = errors.New("membership: the same click twice")

// trialUsed: the account had its trial in this mode, or held a free beta licence (one that was
// neither a trial nor waiting for payment) -- that was its free period (S2 review 2).
func (s *Service) trialUsed(ctx context.Context, q querier, member int64, mode ChargingMode) (bool, error) {
	var n int
	if err := q.QueryRowContext(ctx, "SELECT COUNT(*) FROM store_trials WHERE member_id=? AND mode=?", member, string(mode)).Scan(&n); err != nil {
		return false, err
	}
	if n > 0 {
		return true, nil
	}
	// A free beta licence is one the free issue made (its "issued" event; the trial and licences
	// awaiting payment have their own), whether or not it was ever activated or later bought.
	err := q.QueryRowContext(ctx, "SELECT COUNT(*) FROM events WHERE member_id=? AND kind='issued'", member).Scan(&n)
	return n > 0, err
}

// Trial is a member's trial licence in this mode and its end ("" when none); used says whether
// the trial is used (also by a free beta licence).
func (s *Service) Trial(member int64, mode ChargingMode) (string, int64, bool, error) {
	ctx := context.Background()
	used, err := s.trialUsed(ctx, s.db, member, mode)
	if err != nil {
		return "", 0, false, err
	}
	var id string
	var ends int64
	err = s.db.QueryRowContext(ctx, "SELECT license_id,ends FROM store_trials WHERE member_id=? AND mode=?", member, string(mode)).Scan(&id, &ends)
	if errors.Is(err, sql.ErrNoRows) {
		return "", 0, used, nil
	}
	return id, ends, used, err
}

// TrialRefused says whether a trial licence was refused on a server that already had a trial.
func (s *Service) TrialRefused(licenseID string) bool {
	var refused sql.NullInt64
	if s.db.QueryRowContext(context.Background(), "SELECT refused FROM store_trials WHERE license_id=?", licenseID).Scan(&refused) != nil {
		return false
	}
	return refused.Valid
}

// trialServer is the one-trial-per-server rule (the coordinator's anti-abuse decision, to be
// confirmed by the owner): a trial licence does not activate on a server that already ran a
// trial with another licence. It answers whether the activation may go on.
func (s *Service) trialServer(ctx context.Context, tx *sql.Tx, licenseID, server string) (bool, error) {
	if !s.hasRevoked {
		return true, nil
	}
	var mode string
	var ends, expires int64
	err := tx.QueryRowContext(ctx, "SELECT t.mode,t.ends,COALESCE(l.expires,0) FROM store_trials t JOIN licenses l ON l.id=t.license_id WHERE t.license_id=?", licenseID).Scan(&mode, &ends, &expires)
	if errors.Is(err, sql.ErrNoRows) {
		return true, nil // not a trial licence
	}
	if err != nil {
		return false, err
	}
	var paid int
	if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM store_orders WHERE license_id=? AND state='paid'", licenseID).Scan(&paid); err != nil {
		return false, err
	}
	if paid > 0 || expires != ends {
		return true, nil // no longer in its trial: a bought (or given) year works on any server
	}
	var other string
	err = tx.QueryRowContext(ctx, "SELECT license_id FROM store_trial_servers WHERE server_id=? AND mode=?", server, mode).Scan(&other)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		_, err := tx.ExecContext(ctx, "INSERT INTO store_trial_servers(server_id,mode,license_id,at) VALUES(?,?,?,?)", server, mode, licenseID, s.Now())
		return err == nil, err
	case err != nil:
		return false, err
	case other == licenseID:
		return true, nil
	}
	return false, nil
}

// errTrialServerUsed: Activate's own refusal for a trial on a server that had a trial; it
// answers the ordinary invalid_license and records the refusal for the member's page.
var errTrialServerUsed = errors.New("membership: this server already ran a trial")

func (s *Service) noteTrialRefused(licenseID string) {
	_, _ = s.db.ExecContext(context.Background(), "UPDATE store_trials SET refused=? WHERE license_id=?", s.Now(), licenseID)
}

// AwaitingPayment says whether a licence was created to be paid and has no paid year yet.
func (s *Service) AwaitingPayment(licenseID string) (bool, error) {
	var created, expires int64
	if err := s.db.QueryRowContext(context.Background(), "SELECT created,COALESCE(expires,0) FROM licenses WHERE id=?", licenseID).Scan(&created, &expires); err != nil {
		return false, err
	}
	if expires > created {
		return false, nil
	}
	var paid int
	err := s.db.QueryRowContext(context.Background(), "SELECT COUNT(*) FROM store_orders WHERE license_id=? AND state='paid'", licenseID).Scan(&paid)
	return paid == 0, err
}

// GrantOrder is the operator's grant of a payment that arrived but could not be granted (the
// licence was removed meanwhile, a mismatch the operator looked into): since there are no
// refunds, the payment is honoured this way. It asks the provider first (S2 third look, F2):
// only a payment the provider still shows paid -- not refunded, no open or lost dispute -- is
// granted; anything else is applied as the fact it is and refused. It refuses a test-mode order
// of an account that is no longer flagged (test money is never real time), and a removed or
// revoked licence (and says so). It closes the order's attention entries. Audited; the
// receipt is owed as for any payment. The year starts no earlier than now (F6).
func (s *Service) GrantOrder(ctx context.Context, registry *payment.Registry, config Config, actor, orderID, reason string) (Order, error) {
	if strings.TrimSpace(reason) == "" {
		return Order{}, ErrInvalidRequest
	}
	if !s.StoreReady() {
		return Order{}, ErrStoreNotReady
	}
	o, err := s.GetOrder(orderID)
	if err != nil {
		return Order{}, err
	}
	if o.State != OrderMismatch {
		return Order{}, errors.New("membership: only an order that could not be granted (state mismatch) can be granted; this one is " + o.State)
	}
	if !o.Live {
		if test, err := s.IsTestAccount(o.Member); err != nil || !test {
			return Order{}, errors.New("membership: a test-mode payment of an account that is no longer a test account is never granted")
		}
	}
	provider, _ := registry.WebhookProvider(o.Provider)
	confirmer, ok := provider.(payment.Confirmer)
	if !ok || o.ProviderRef == "" || config.PaymentProvider != o.Provider || PaymentState(registry, config) != PaymentReady {
		return Order{}, errors.New("membership: the payment provider cannot be asked: nothing was granted")
	}
	fact, err := confirmer.Confirm(ctx, config.PaymentCredentials, o.ProviderRef, s.expected(o))
	if err != nil {
		return Order{}, errors.New("membership: the provider could not confirm the payment (" + err.Error() + "): nothing was granted")
	}
	if fact.Outcome != payment.OutcomePaid || (fact.Disputed && !DisputeClosed(fact.DisputeStatus)) {
		if fact.Outcome != payment.OutcomeMismatch {
			if _, err := s.ApplyFact(o.ID, o.Provider, actor, fact); err != nil {
				return Order{}, err
			}
		}
		return Order{}, errors.New("membership: the provider no longer shows this payment as paid (" + string(fact.Outcome) + " " + fact.DisputeStatus + "): nothing was granted")
	}
	var out Order
	err = s.atomic(func(tx *sql.Tx) error {
		o, err := s.orderTx(ctx, tx, orderID)
		if err != nil {
			return err
		}
		if o.State != OrderMismatch {
			return errors.New("membership: the order changed meanwhile; nothing was granted")
		}
		var paid int
		if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM store_payments WHERE order_id=? AND outcome='paid'", o.ID).Scan(&paid); err != nil {
			return err
		}
		if paid == 0 {
			return errors.New("membership: no confirmed payment is recorded for this order")
		}
		if err := s.grantYear(ctx, tx, &o, actor, s.Now(), true); err != nil {
			return err
		}
		for _, kind := range []string{AttentionMismatch, AttentionNotGranted} {
			if err := s.closeAttention(ctx, tx, o.ID, actor, kind, "granted by the operator: "+reason); err != nil {
				return err
			}
		}
		out = o
		return s.audit(ctx, tx, actor, "granted_by_operator", o.ID, OrderMismatch, OrderPaid, reason)
	})
	return out, err
}

// Reinstate is for a revocation applied to the wrong licence or by a fault of ours (S2 third
// look, F3). It gives no time back: the revocation is cleared and the end is what remains
// without the reversed payment's year -- max(now, the end before the take-back minus that
// year). Giving time is `extend`, a gift with its own reason. The generation is raised again;
// the server activates its key to get the licence back. Audited; the history stays.
func (s *Service) Reinstate(actor, licenseID, reason string) error {
	if strings.TrimSpace(reason) == "" || !hex32.MatchString(licenseID) {
		return ErrInvalidRequest
	}
	if !s.StoreReady() {
		return ErrStoreNotReady
	}
	ctx := context.Background()
	return s.atomic(func(tx *sql.Tx) error {
		var id, before, takenBack int64
		err := tx.QueryRowContext(ctx, "SELECT r.id,r.expires_before,r.taken_back FROM store_revocations r WHERE r.license_id=? "+
			"AND NOT EXISTS (SELECT 1 FROM store_reinstatements i WHERE i.revocation_id=r.id) ORDER BY r.id DESC LIMIT 1", licenseID).Scan(&id, &before, &takenBack)
		if errors.Is(err, sql.ErrNoRows) {
			return errors.New("membership: this licence has no revocation to undo")
		}
		if err != nil {
			return err
		}
		now := s.Now()
		end := before - takenBack
		if end < now {
			end = now
		}
		result, err := tx.ExecContext(ctx, "UPDATE licenses SET revoked=NULL,revoked_reason=NULL,expires=?,generation=generation+1 WHERE id=? AND revoked IS NOT NULL AND removed IS NULL", end, licenseID)
		if err != nil {
			return err
		}
		if n, _ := result.RowsAffected(); n != 1 {
			return errors.New("membership: the licence is not revoked, or was removed")
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO store_reinstatements(revocation_id,at,actor,reason,expires) VALUES(?,?,?,?,?)", id, now, actor, reason, end); err != nil {
			return err
		}
		var member int64
		if err := tx.QueryRowContext(ctx, "SELECT member_id FROM licenses WHERE id=?", licenseID).Scan(&member); err != nil {
			return err
		}
		if err := event(ctx, tx, now, member, &licenseID, "reinstated"); err != nil {
			return err
		}
		return s.audit(ctx, tx, actor, "licence_reinstated", licenseID, "revoked", strconv.FormatInt(end, 10), reason+" (no time given back)")
	})
}
