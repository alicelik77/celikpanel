package membership

// The mail outbox. A request only writes that a member is owed a mail; DeliverMail sends it,
// one at a time, and tries again when the mail server is away. The request's answer therefore
// does not wait for the mail server, and with mailAnswer it does not show, by its words or its time,
// whether an address has an account.
//
// Model: the account mail outbox of galatawave (platform/internal/mail/outbox.go and
// migrations/010_email.sql, read 22 December 2026; catalogue entry T): the token is made when
// the mail is sent, so no usable link is ever stored, its half hour starts then, and the same
// retry times. A row is gone when its mail was sent or given up.

import (
	"context"
	"database/sql"
	"errors"
	"strings"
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

// owe writes that the member whom where selects by $3 is owed a mail of this kind, in this
// language. A mail of the kind that is still waiting starts again instead of standing twice.
func (s *Service) owe(ctx context.Context, tx *sql.Tx, where, purpose, lang string, whom any) error {
	now := s.Now()
	var member int64
	err := tx.QueryRowContext(ctx, `INSERT INTO mail_outbox (member_id, purpose, created, due)
		SELECT id, $1::text, $2::bigint, $2::bigint FROM members WHERE `+where+`
		ON CONFLICT (member_id, purpose) DO UPDATE SET created = excluded.created, due = excluded.due, attempts = 0
		RETURNING member_id`, purpose, now, whom).Scan(&member)
	if errors.Is(err, sql.ErrNoRows) {
		return nil // nobody to write to
	}
	if err != nil {
		return err
	}
	s.languages.set(member, purpose, lang, now)
	return nil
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
			s.languages.forget(now)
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

// mailLimit is how many mails with a link one mailbox gets in how many seconds. Only a mail that
// was sent counts (deliverNext), and each kind for itself.
//
// Reset: by account, and the time is the life of a link. So however often an outsider asks, the
// member always has a link that works or gets one for the asking. Verify: the address is not
// confirmed, so name+1@ and name+2@ count as the one mailbox they are; behind it stands the total
// of strangerMail.
func mailLimit(purpose, email string) (bucket string, most, seconds int64) {
	if purpose == "reset" {
		return "reset-mail:" + email, 3, linkLife
	}
	name, domain, _ := strings.Cut(email, "@")
	if plain, _, tagged := strings.Cut(name, "+"); tagged && plain != "" {
		name = plain
	}
	return "verify-mail:" + name + "@" + domain, 3, 3600
}

// deliverNext sends one due mail; false when none is due. The next try is written down before
// the mail goes out, so a program that ends in between tries again and never at once.
func (s *Service) deliverNext(log func(string)) (bool, error) {
	var member, created int64
	var purpose, email, token string
	var attempts int
	due, spent := false, false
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
		bucket, most, _ := mailLimit(purpose, email)
		if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM rate_limits WHERE bucket=$1 AND count>=$2 AND expires>$3)",
			sha256Hex(bucket), most, now).Scan(&spent); err != nil {
			return err
		}
		if spent { // the links sent before stay as they are
			_, err := tx.ExecContext(ctx, "DELETE FROM mail_outbox WHERE member_id=$1 AND purpose=$2", member, purpose)
			return err
		}
		token = randomHex(32)
		if _, err := tx.ExecContext(ctx, "DELETE FROM tokens WHERE (member_id=$1 AND purpose=$2) OR expires<=$3", member, purpose, now); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, "INSERT INTO tokens(hash,member_id,purpose,expires) VALUES($1,$2,$3,$4)", sha256Hex(token), member, purpose, now+linkLife)
		return err
	})
	if err != nil || !due || spent {
		return due && err == nil, err
	}
	// The link's fragment never enters an access log. The browser submits it via POST.
	if err := s.send(email, purpose, token, s.languages.get(member, purpose)); err != nil {
		if attempts <= len(mailWaits) && !errors.Is(err, errMailRefused) {
			return true, nil // stays, due after its pause
		}
		if log != nil {
			log("CelikPanel membership mail given up: " + purpose)
		}
	} else if purpose != "changed" {
		if err := s.Limit(mailLimit(purpose, email)); err != nil && !errors.Is(err, ErrRateLimited) {
			return true, err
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
