package membership

// The mail outbox. A request only writes that a member is owed a mail; DeliverMail sends it,
// one at a time, and tries again when the mail server is away. The request's answer therefore
// neither waits for the mail server nor shows whether an address has an account.
//
// Model: the account mail outbox of galatawave (platform/internal/mail/outbox.go and
// migrations/010_email.sql, read 22 December 2026; catalogue entry T): the token is made when
// the mail is sent, so no usable link is ever stored, its half hour starts then, and the same
// retry times. A row is gone when its mail was sent or given up.

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// errMailRefused wraps a refusal that a later try would meet again.
var errMailRefused = errors.New("the mail server refused this mail for good")

// mailWaits are the pauses after the first, second, ... failed try; the try after the last
// pause is the last one.
var mailWaits = []int64{60, 5 * 60, 15 * 60, 60 * 60, 3 * 60 * 60}

const (
	mailPoll = 30 * time.Second
	linkLife = 1800 // seconds from the moment the mail is sent
)

// queueMail is the statement that owes the members it selects a mail of kind $1 at time $2. A
// mail of the kind that is still waiting starts again instead of standing twice.
func queueMail(where string) string {
	return `INSERT INTO mail_outbox (member_id, purpose, created, due)
		SELECT id, $1::text, $2::bigint, $2::bigint FROM members WHERE ` + where + `
		ON CONFLICT (member_id, purpose) DO UPDATE SET created = excluded.created, due = excluded.due, attempts = 0`
}

// kickMail asks DeliverMail to look now.
func (s *Service) kickMail() {
	select {
	case s.kick <- struct{}{}:
	default:
	}
}

// DeliverMail sends what the outbox holds until ctx ends. log hears a line when a mail is
// given up: its kind, never whose it is. Accounts whose address nobody confirmed go here too.
func (s *Service) DeliverMail(ctx context.Context, log func(string)) {
	ticker := time.NewTicker(mailPoll)
	defer ticker.Stop()
	forgotten := int64(0)
	for {
		if now := s.Now(); now-forgotten >= 3600 && s.Ready() == nil && s.forgetUnconfirmed() == nil {
			forgotten = now
		}
		for ctx.Err() == nil && s.send != nil && s.Ready() == nil {
			handled, err := s.deliverNext(log)
			if err != nil || !handled {
				break // nothing due, or no database: look again later
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-s.kick:
		case <-ticker.C:
		}
	}
}

// deliverNext sends one due mail; false when none is due. The next try is written down before
// the mail goes out, so a program that ends in between tries again and never at once.
func (s *Service) deliverNext(log func(string)) (bool, error) {
	var member, created int64
	var purpose, email, token string
	var attempts int
	due := false
	err := s.atomic(func(ctx context.Context, tx *sql.Tx) error {
		now := s.Now()
		// A mail nobody waits for any more, or no longer owed.
		if _, err := tx.ExecContext(ctx, `DELETE FROM mail_outbox o USING members m WHERE m.id = o.member_id AND
			(o.created <= $1 - CASE WHEN o.purpose = 'reset' THEN 1800 ELSE 86400 END OR (o.purpose = 'verify' AND m.verified = 1))`, now); err != nil {
			return err
		}
		err := tx.QueryRowContext(ctx, `SELECT o.member_id, o.purpose, o.created, o.attempts + 1, m.email
			FROM mail_outbox o JOIN members m ON m.id = o.member_id WHERE o.due <= $1 ORDER BY o.due, o.member_id LIMIT 1`, now).
			Scan(&member, &purpose, &created, &attempts, &email)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		due = true
		if _, err := tx.ExecContext(ctx, "UPDATE mail_outbox SET attempts=$1,due=$2 WHERE member_id=$3 AND purpose=$4",
			attempts, now+mailWaits[min(attempts, len(mailWaits))-1], member, purpose); err != nil {
			return err
		}
		if purpose == "changed" {
			return nil
		}
		token = randomHex(32)
		if _, err := tx.ExecContext(ctx, "DELETE FROM tokens WHERE (member_id=$1 AND purpose=$2) OR expires<=$3", member, purpose, now); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, "INSERT INTO tokens(hash,member_id,purpose,expires) VALUES($1,$2,$3,$4)", sha256Hex(token), member, purpose, now+linkLife)
		return err
	})
	if err != nil || !due {
		return false, err
	}
	// The link's fragment never enters an access log. The browser submits it via POST.
	if err := s.send(email, purpose, token); err != nil {
		if attempts <= len(mailWaits) && !errors.Is(err, errMailRefused) {
			return true, nil // stays, due after its pause
		}
		if log != nil {
			log("CelikPanel membership mail given up: " + purpose)
		}
	}
	ctx, cancel := read()
	defer cancel()
	// Not when the member asked again meanwhile: that mail is still owed.
	_, err = s.db.ExecContext(ctx, "DELETE FROM mail_outbox WHERE member_id=$1 AND purpose=$2 AND created=$3 AND attempts=$4", member, purpose, created, attempts)
	return true, err
}

// forgetUnconfirmed deletes the accounts whose address was not confirmed in unconfirmedLife. One
// whose link still works, or whose mail still waits, stays until that has ended. Such an account
// never had a licence: signing in needs the confirmed address.
func (s *Service) forgetUnconfirmed() error {
	return s.atomic(func(ctx context.Context, tx *sql.Tx) error {
		now := s.Now()
		if _, err := tx.ExecContext(ctx, `DELETE FROM tokens t USING members m WHERE m.id=t.member_id AND m.verified=0 AND t.expires<=$1`, now); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `DELETE FROM members m WHERE verified=0 AND created<=$1
			AND NOT EXISTS (SELECT 1 FROM tokens WHERE member_id=m.id)
			AND NOT EXISTS (SELECT 1 FROM mail_outbox WHERE member_id=m.id)
			AND NOT EXISTS (SELECT 1 FROM licenses WHERE member_id=m.id)
			AND NOT EXISTS (SELECT 1 FROM events WHERE member_id=m.id)`, now-unconfirmedLife)
		return err
	})
}
