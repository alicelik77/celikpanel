package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/rpc"
	"strings"
	"sync"
	"time"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/transport"
)

// Nightly copies of mailboxes on this server (23 Dec 2026; design "Mail
// backup", slice 1). They start by themselves on every server that keeps
// mail; nothing has to be turned on.
//
//	GET  /api/v1/domains/<id>/mail/backups  the domain's mailboxes and what
//	                                        copies each one has
//	POST /api/v1/domains/<id>/mail/backups  {} "Back up now": every mailbox
//	                                        of the domain waits for its turn
//	GET  /api/v1/mail/backups               the server (administrator)
//	PUT  /api/v1/mail/backups               {"nights": n}, saved with Save
//	POST /api/v1/mail/backups/keep-newest   {} administrator, only while the
//	                                        disk is nearly full: every copy
//	                                        but the newest of each mailbox
//	                                        is deleted
//
// Reading changes nothing and starts nothing.
//
// Presses and the night take turns, one mailbox each, and a mailbox a press
// copied within the last hour is not copied by a press again: nobody can hold
// up the others' night. A refused press is tried again as a press, so it
// never counts as a night.
//
// The disk's floor is kept every hour, also between the nights.
//
// The long-work pattern of the search index: one goroutine, one mailbox at a
// time, where it is kept in the database, so a restart goes on after the last
// mailbox. One mailbox is two calls to the Agent: make the copy under a
// hidden name; look here whether the very same account still exists; keep it
// or throw it away. So a mailbox deleted, or deleted and made again under the
// same address, while its copy was being made leaves no mixed copy.
//
// The night begins at half past two of the server's clock; a server that was
// off then begins when it is back, and the first one begins after the update.
// What decides is the time the last pass began, and which copy is newest is
// decided by the Agent's numbers: a clock set back loses no copy and stops
// nothing.
//
// Posta kutularının gecelik kopyaları: kendiliğinden başlar, kutular tek tek
// kopyalanır, okumak hiçbir şey başlatmaz.

const (
	mailNightsPath  = "/api/v1/mail/backups"
	mailNightRoute  = "mail-backups"
	mailNightHour   = 2
	mailNightMinute = 30
	mailNightRetry  = time.Hour

	errCodeMailNightNone   = "MAIL_NIGHT_NO_MAILBOX"
	errCodeMailNightNights = "MAIL_NIGHT_NIGHTS_INVALID"
	errCodeMailNightJust   = "MAIL_NIGHT_JUST_COPIED"
	errCodeMailNightRoom   = "MAIL_NIGHT_DISK_HAS_ROOM"

	mailNightsThinPath    = "/api/v1/mail/backups/keep-newest"
	mailNightPressAgain   = transport.MailNightPressAgainSeconds * time.Second
	mailNightLastWasPress = "press"
)

// Seams for tests.
var (
	mailNightTick  = time.Minute
	mailNightNow   = time.Now
	mailNightAgent = func(p *Panel, ctx context.Context, req transport.MailNightMakeRequest) (transport.MailNightMakeResponse, error) {
		var resp transport.MailNightMakeResponse
		err := p.callAgentContext(ctx, "Agent.MailNightMakeV1", &req, &resp)
		return resp, err
	}
	mailNightAgentFinish = func(p *Panel, ctx context.Context, req transport.MailNightFinishRequest) (transport.MailNightFinishResponse, error) {
		var resp transport.MailNightFinishResponse
		err := p.callAgentContext(ctx, "Agent.MailNightFinishV1", &req, &resp)
		return resp, err
	}
	mailNightAgentFloor = func(p *Panel, ctx context.Context, req transport.MailNightFloorRequest) (transport.MailNightFloorResponse, error) {
		var resp transport.MailNightFloorResponse
		err := p.callAgentContext(ctx, "Agent.MailNightFloorV1", &req, &resp)
		return resp, err
	}
	mailNightAgentThin = func(p *Panel, ctx context.Context, req transport.MailNightThinRequest) (transport.MailNightThinResponse, error) {
		var resp transport.MailNightThinResponse
		err := p.callAgentContext(ctx, "Agent.MailNightThinV1", &req, &resp)
		return resp, err
	}
)

type mailNightSettings struct {
	Nights      int
	State       string
	Cursor      int64
	Current     int64
	StartedAt   string
	FinishedAt  string
	PauseCode   string
	PauseDetail string
	PausedAt    string
	RetryAt     string
	LastStep    string
	FloorNextAt string
	// The administrator's "delete all copies but the newest".
	ThinRequestedAt string
	ThinCursor      int64
	ThinRemoved     int
	ThinFailed      int
	ThinFinishedAt  string
}

func (p *Panel) readMailNightSettings(ctx context.Context) (mailNightSettings, error) {
	var s mailNightSettings
	err := p.db.GetDB().QueryRowContext(ctx, `SELECT nights, state, cursor, current_account_id, started_at, finished_at,
		pause_code, pause_detail, paused_at, retry_at, last_step, floor_next_at,
		thin_requested_at, thin_cursor, thin_removed, thin_failed, thin_finished_at FROM mail_night_settings WHERE id = 1`).
		Scan(&s.Nights, &s.State, &s.Cursor, &s.Current, &s.StartedAt, &s.FinishedAt, &s.PauseCode, &s.PauseDetail, &s.PausedAt, &s.RetryAt,
			&s.LastStep, &s.FloorNextAt, &s.ThinRequestedAt, &s.ThinCursor, &s.ThinRemoved, &s.ThinFailed, &s.ThinFinishedAt)
	return s, err
}

func mailNightStamp(at time.Time) string { return at.UTC().Format(time.RFC3339) }

// mailNightWaits: raw is a time still to come, but not further away than the
// wait itself: a clock set back must not turn an hour into a month.
func mailNightWaits(raw string, now time.Time) bool {
	at, err := time.Parse(time.RFC3339, raw)
	return err == nil && now.Before(at) && at.Sub(now) <= mailNightRetry
}

// mailNightDue: the last pass began before the last half past two, or after
// now (the clock was set back), or there was none yet.
func mailNightDue(startedAt string, now time.Time) bool {
	started, err := time.Parse(time.RFC3339, startedAt)
	if err != nil || started.After(now) {
		return true
	}
	return started.Before(mailNightBegin(now))
}

// mailNightBegin is the last half past two, by the server's clock.
func mailNightBegin(now time.Time) time.Time {
	begin := time.Date(now.Year(), now.Month(), now.Day(), mailNightHour, mailNightMinute, 0, 0, now.Location())
	if begin.After(now) {
		begin = time.Date(now.Year(), now.Month(), now.Day()-1, mailNightHour, mailNightMinute, 0, 0, now.Location())
	}
	return begin
}

func mailNightNext(now time.Time) time.Time {
	begin := mailNightBegin(now)
	return time.Date(begin.Year(), begin.Month(), begin.Day()+1, mailNightHour, mailNightMinute, 0, 0, now.Location())
}

// ----- the worker -----

var (
	mailNightWake       = make(chan struct{}, 1)
	mailNightWorkerOnce sync.Once
)

func wakeMailNightWorker() {
	select {
	case mailNightWake <- struct{}{}:
	default:
	}
}

func (p *Panel) startMailNightWorker() {
	mailNightWorkerOnce.Do(func() {
		every := mailNightTick
		go func() {
			ticker := time.NewTicker(every)
			defer ticker.Stop()
			for {
				p.runMailNights(context.Background())
				select {
				case <-ticker.C:
				case <-mailNightWake:
				}
			}
		}()
	})
}

// runMailNights works until nothing is due or the Agent has to be asked again
// at the next turn.
func (p *Panel) runMailNights(ctx context.Context) {
	for p.mailNightStep(ctx) {
	}
}

// mailNightStep does one mailbox, or begins or ends a pass. It answers
// whether to go on at once.
func (p *Panel) mailNightStep(ctx context.Context) bool {
	s, err := p.readMailNightSettings(ctx)
	if err != nil {
		log.Printf("[mail-nights] read: %v", err)
		return false
	}
	now := mailNightNow()
	if s.ThinRequestedAt != "" {
		return p.thinNextMailbox(ctx, s, now)
	}
	if !mailNightWaits(s.FloorNextAt, now) {
		return p.keepMailNightFloor(ctx, s, now)
	}
	if s.PauseCode != "" && mailNightWaits(s.RetryAt, now) {
		return false
	}
	// A press waits for one mailbox at the most, never for the whole pass;
	// and the pass waits for one press at the most, however many come.
	turns := []func(context.Context, mailNightSettings, time.Time) (did, goOn bool){p.mailNightPress, p.mailNightOwnWork}
	if s.LastStep == mailNightLastWasPress {
		turns[0], turns[1] = turns[1], turns[0]
	}
	for _, turn := range turns {
		if did, goOn := turn(ctx, s, now); did {
			return goOn
		}
	}
	return false
}

// nextMailNightAccount is the first mailbox that fits. A read that failed is
// no "none left": the caller stops and the next turn asks again.
func (p *Panel) nextMailNightAccount(ctx context.Context, where string, args ...any) (id int64, found bool, err error) {
	err = p.db.GetDB().QueryRowContext(ctx, `SELECT a.id FROM email_accounts a LEFT JOIN mail_night_copies c ON c.account_id = a.id
		WHERE a.domain_id NOT IN (SELECT domain_id FROM domain_deletion_operations) AND `+where+` LIMIT 1`, args...).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false, nil
	}
	if err != nil {
		log.Printf("[mail-nights] next mailbox: %v", err)
	}
	return id, err == nil, err
}

// mailNightPress copies the mailbox whose press waits longest.
func (p *Panel) mailNightPress(ctx context.Context, s mailNightSettings, _ time.Time) (did, goOn bool) {
	id, found, err := p.nextMailNightAccount(ctx, `c.requested_at <> '' ORDER BY c.requested_at, a.id`)
	if err != nil {
		return true, false
	}
	return found, found && p.copyMailboxForNight(ctx, id, transport.MailNightKindPressed, s)
}

// mailNightOwnWork is the pass: the next mailbox of the night, the beginning
// or the end of a night, or a mailbox whose next try has come.
func (p *Panel) mailNightOwnWork(ctx context.Context, s mailNightSettings, now time.Time) (did, goOn bool) {
	if s.State == "running" {
		id, found, err := p.nextMailNightAccount(ctx, `a.id > ? ORDER BY a.id`, s.Cursor)
		if err != nil {
			return true, false
		}
		if found {
			return true, p.copyMailboxForNight(ctx, id, transport.MailNightKindNight, s) && p.writeMailNightSettings(ctx, `cursor = ?`, id)
		}
		return true, p.writeMailNightSettings(ctx, `state = 'idle', current_account_id = 0, finished_at = ?`, mailNightStamp(now))
	}
	db := p.db.GetDB()
	if mailNightDue(s.StartedAt, now) {
		// The rows of mailboxes that are gone; their copies, if any, are in
		// the holding list by now.
		if _, err := db.ExecContext(ctx, `DELETE FROM mail_night_copies WHERE account_id NOT IN (SELECT id FROM email_accounts)`); err != nil {
			log.Printf("[mail-nights] remove old rows: %v", err)
		}
		return true, p.writeMailNightSettings(ctx, `state = 'running', cursor = 0, current_account_id = 0, started_at = ?, finished_at = ''`, mailNightStamp(now))
	}
	// A mailbox that could not be copied is asked again by itself, as what it
	// was: the night's copy or a press.
	rows, err := db.QueryContext(ctx, `SELECT account_id, next_try_at, retry_kind FROM mail_night_copies WHERE next_try_at <> ''
		AND domain_id NOT IN (SELECT domain_id FROM domain_deletion_operations) AND account_id IN (SELECT id FROM email_accounts) ORDER BY next_try_at, account_id`)
	if err != nil {
		log.Printf("[mail-nights] read what waits: %v", err)
		return true, false
	}
	defer rows.Close()
	var again int64
	kind := transport.MailNightKindNight
	for rows.Next() && again == 0 {
		var id int64
		var at, as string
		if err := rows.Scan(&id, &at, &as); err != nil {
			log.Printf("[mail-nights] read what waits: %v", err)
			return true, false
		}
		if !mailNightWaits(at, now) {
			again = id
			if as == transport.MailNightKindPressed {
				kind = as
			}
		}
	}
	rows.Close()
	return again > 0, again > 0 && p.copyMailboxForNight(ctx, again, kind, s)
}

// pauseMailNights: no mailbox can be copied for a reason that holds for the
// whole server; nothing is asked for an hour. The pass and the presses keep
// their place.
func (p *Panel) pauseMailNights(ctx context.Context, code, detail string, now time.Time) bool {
	return p.writeMailNightSettings(ctx, `pause_code = ?, pause_detail = ?, paused_at = CASE WHEN pause_code = ? THEN paused_at ELSE ? END, retry_at = ?`,
		code, boundText(detail, 400), code, mailNightStamp(now), mailNightStamp(now.Add(mailNightRetry)))
}

func (p *Panel) recordMailNightEvicted(ctx context.Context, evicted []transport.MailNightEvicted) {
	for _, lost := range evicted {
		if _, err := p.db.GetDB().ExecContext(ctx, `UPDATE mail_night_copies SET copies = ?, newest_at = ?, oldest_at = ?, updated_at = datetime('now')
			WHERE account_id = ?`, lost.Copies, lost.NewestAt, lost.OldestAt, lost.AccountID); err != nil {
			log.Printf("[mail-nights] record what the disk floor took: %v", err)
		}
	}
}

// keepMailNightFloor has the Agent look at the disk, every hour and whether
// or not a copy is due: a disk that fills up at noon does not wait for the
// night to get the old copies' room back.
func (p *Panel) keepMailNightFloor(ctx context.Context, s mailNightSettings, now time.Time) bool {
	answer, err := mailNightAgentFloor(p, ctx, transport.MailNightFloorRequest{ExpectedBuildCommit: strings.TrimSpace(buildCommit)})
	if err == nil && answer.Code == transport.MailNightCodeBusy {
		return false // asked again at the next turn
	}
	if err != nil {
		log.Printf("[mail-nights] the free space was not looked at and is again in an hour: %v", err)
	}
	p.recordMailNightEvicted(ctx, answer.Evicted)
	if !p.writeMailNightSettings(ctx, `floor_next_at = ?`, mailNightStamp(now.Add(mailNightRetry))) {
		return false
	}
	switch {
	case err != nil:
	case transport.MailNightDiskShort(answer.Code):
		return p.pauseMailNights(ctx, answer.Code, answer.Detail, now)
	case answer.Code != "":
		log.Printf("[mail-nights] the free space was not looked at and is again in an hour: %s", answer.Detail)
	case transport.MailNightDiskShort(s.PauseCode):
		return p.writeMailNightSettings(ctx, `pause_code = '', pause_detail = '', paused_at = '', retry_at = ''`)
	}
	return true
}

// thinNextMailbox does one mailbox of the administrator's "delete all copies
// but the newest", or ends it and has the disk looked at again.
func (p *Panel) thinNextMailbox(ctx context.Context, s mailNightSettings, now time.Time) bool {
	var id, domainID int64
	var box transport.MailBackMailbox
	err := p.db.GetDB().QueryRowContext(ctx, `SELECT c.account_id, c.domain_id, a.address, COALESCE(a.created_at, '') FROM mail_night_copies c
		JOIN email_accounts a ON a.id = c.account_id WHERE c.account_id > ? ORDER BY c.account_id LIMIT 1`, s.ThinCursor).
		Scan(&id, &domainID, &box.Address, &box.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return p.writeMailNightSettings(ctx, `thin_requested_at = '', thin_finished_at = ?, floor_next_at = ''`, mailNightStamp(now))
	}
	if err != nil {
		log.Printf("[mail-nights] next mailbox to thin: %v", err)
		return false
	}
	box.AccountID = int(id)
	answer, err := mailNightAgentThin(p, ctx, transport.MailNightThinRequest{ExpectedBuildCommit: strings.TrimSpace(buildCommit),
		DomainID: int(domainID), Mailbox: box})
	if err == nil && answer.Code == transport.MailNightCodeBusy {
		return false
	}
	failed := 0
	if err != nil || answer.Code != "" {
		failed = 1
		log.Printf("[mail-nights] older copies of mailbox #%d: %v %s", id, err, answer.Detail)
	}
	if err == nil && answer.Copies > 0 {
		if err := p.writeMailNightRow(ctx, id, domainID, `copies = ?, newest_at = ?, oldest_at = ?, bytes = ?`,
			answer.Copies, answer.NewestAt, answer.OldestAt, answer.Bytes); err != nil {
			log.Printf("[mail-nights] record mailbox #%d: %v", id, err)
		}
	}
	return p.writeMailNightSettings(ctx, `thin_cursor = ?, thin_removed = thin_removed + ?, thin_failed = thin_failed + ?`, id, answer.Removed, failed)
}

func (p *Panel) writeMailNightSettings(ctx context.Context, set string, args ...any) bool {
	if _, err := p.db.GetDB().ExecContext(ctx, `UPDATE mail_night_settings SET `+set+`, updated_at = datetime('now') WHERE id = 1`, args...); err != nil {
		log.Printf("[mail-nights] write: %v", err)
		return false
	}
	return true
}

func (p *Panel) writeMailNightRow(ctx context.Context, accountID, domainID int64, set string, args ...any) error {
	db := p.db.GetDB()
	if _, err := db.ExecContext(ctx, `INSERT INTO mail_night_copies (account_id, domain_id) VALUES (?, ?) ON CONFLICT(account_id) DO NOTHING`, accountID, domainID); err != nil {
		return err
	}
	_, err := db.ExecContext(ctx, `UPDATE mail_night_copies SET `+set+`, updated_at = datetime('now') WHERE account_id = ?`, append(args, accountID)...)
	return err
}

// copyMailboxForNight copies one mailbox and writes how it ended. It answers
// whether the worker goes on at once with the next one.
func (p *Panel) copyMailboxForNight(ctx context.Context, accountID int64, kind string, s mailNightSettings) bool {
	domainID, account, err := p.mailNightAccount(ctx, accountID)
	if errors.Is(err, sql.ErrNoRows) {
		return true // deleted meanwhile
	}
	if err != nil {
		log.Printf("[mail-nights] read mailbox #%d: %v", accountID, err)
		return false
	}
	last := ""
	if kind == transport.MailNightKindPressed {
		last = mailNightLastWasPress
	}
	if !p.writeMailNightSettings(ctx, `current_account_id = ?, last_step = ?`, accountID, last) {
		return false
	}
	defer p.writeMailNightSettings(ctx, `current_account_id = 0`)
	now := mailNightNow()
	commit := strings.TrimSpace(buildCommit)
	made, callErr := mailNightAgent(p, ctx, transport.MailNightMakeRequest{ExpectedBuildCommit: commit,
		DomainID: int(domainID), AccountID: int(accountID), Kind: kind, Account: account})
	p.recordMailNightEvicted(ctx, made.Evicted)
	if callErr != nil {
		return p.mailNightUnanswered(ctx, accountID, domainID, kind, callErr, now)
	}
	if made.Code == transport.MailNightCodeBusy {
		return false // an earlier call is still being worked on; asked again at the next turn
	}
	if transport.MailNightServerWide(made.Code) {
		p.pauseMailNights(ctx, made.Code, made.Detail, now)
		return false
	}
	if s.PauseCode != "" {
		p.writeMailNightSettings(ctx, `pause_code = '', pause_detail = '', paused_at = '', retry_at = ''`)
	}
	if made.Code != "" {
		p.mailNightRefused(ctx, accountID, domainID, kind, made.Code, made.Detail, now)
		return true
	}
	// The very same account must still be there.
	var same int
	if err := p.db.GetDB().QueryRowContext(ctx, `SELECT COUNT(*) FROM email_accounts WHERE id = ? AND domain_id = ? AND address = ?`,
		accountID, domainID, account.Address).Scan(&same); err != nil {
		log.Printf("[mail-nights] look again at mailbox #%d: %v", accountID, err)
		same = 0
	}
	// Read again: the number may have been saved while the copy was made.
	if fresh, err := p.readMailNightSettings(ctx); err == nil {
		s.Nights = fresh.Nights
	}
	kept, callErr := mailNightAgentFinish(p, ctx, transport.MailNightFinishRequest{ExpectedBuildCommit: commit,
		DomainID: int(domainID), AccountID: int(accountID), Token: made.Token, Keep: same == 1, Nights: s.Nights})
	switch {
	case same != 1:
		return true
	case callErr != nil:
		return p.mailNightUnanswered(ctx, accountID, domainID, kind, callErr, now)
	case kept.Code == transport.MailNightCodeBusy:
		return false
	case !kept.Kept:
		p.mailNightRefused(ctx, accountID, domainID, kind, kept.Code, kept.Detail, now)
		return true
	}
	// The night's copy answers everything that waits for this mailbox. A
	// press leaves a night that is still to be tried again where it is.
	ends, args := `next_try_at = '', retry_kind = ''`, []any{kept.Copies, kept.NewestAt, kept.OldestAt, kept.Bytes, made.Messages, made.LeftOut, made.Webmail, mailNightStamp(now)}
	if kind == transport.MailNightKindPressed {
		ends = `next_try_at = CASE WHEN retry_kind = 'night' THEN next_try_at ELSE '' END,
			retry_kind = CASE WHEN retry_kind = 'night' THEN retry_kind ELSE '' END, pressed_at = ?`
		args = append(args, mailNightStamp(now))
	}
	if err := p.writeMailNightRow(ctx, accountID, domainID, `copies = ?, newest_at = ?, oldest_at = ?, bytes = ?, messages = ?, left_out = ?, webmail = ?,
		reason_code = '', detail = '', unanswered = 0, tried_at = ?, requested_at = '', `+ends, args...); err != nil {
		log.Printf("[mail-nights] record mailbox #%d: %v", accountID, err)
		return false
	}
	return true
}

// mailNightRefused: the Agent said why there is no copy. The earlier copies
// are as they were. What somebody can put right, or passes by itself, is
// asked again in an hour; a failure of the copying itself in the next night.
func (p *Panel) mailNightRefused(ctx context.Context, accountID, domainID int64, kind, code, detail string, now time.Time) {
	if code == "" {
		code = transport.MailNightCodeFailed
	}
	next := ""
	if transport.MailNightClassOf(code) == transport.MailNightClassPrerequisite {
		next = mailNightStamp(now.Add(mailNightRetry))
	}
	again, args := mailNightTryAgain(kind, next)
	args = append([]any{boundText(code, 64), boundText(detail, 400), mailNightStamp(now)}, args...)
	if kind == transport.MailNightKindPressed {
		// A press that made no copy cost as much: the next waits its hour too.
		again += `, requested_at = '', pressed_at = ?`
		args = append(args, mailNightStamp(now))
	}
	if err := p.writeMailNightRow(ctx, accountID, domainID, `reason_code = ?, detail = ?, unanswered = 0, tried_at = ?, `+again, args...); err != nil {
		log.Printf("[mail-nights] record mailbox #%d: %v", accountID, err)
	}
}

// mailNightTryAgain writes when a mailbox is tried again and as what. A press
// never takes the place of a night that still waits for its own next try.
func mailNightTryAgain(kind, next string) (set string, args []any) {
	if kind != transport.MailNightKindPressed {
		if next == "" {
			return `next_try_at = '', retry_kind = ''`, nil
		}
		return `next_try_at = ?, retry_kind = 'night'`, []any{next}
	}
	as := kind
	if next == "" {
		as = ""
	}
	return `next_try_at = CASE WHEN retry_kind = 'night' THEN next_try_at ELSE ? END,
		retry_kind = CASE WHEN retry_kind = 'night' THEN retry_kind ELSE ? END`, []any{next, as}
}

// mailNightUnanswered: whether a copy was made is not known. The same mailbox
// is asked once more at the next turn (the Agent was restarted, for example);
// a second time without an answer the pass goes on without it.
func (p *Panel) mailNightUnanswered(ctx context.Context, accountID, domainID int64, kind string, callErr error, now time.Time) bool {
	log.Printf("[mail-nights] mailbox #%d: %v", accountID, callErr)
	var serverErr rpc.ServerError
	if errors.As(callErr, &serverErr) {
		// An answer after all: the Agent refused the call itself.
		p.mailNightRefused(ctx, accountID, domainID, kind, transport.MailNightCodeFailed, serverErr.Error(), now)
		return true
	}
	again, args := mailNightTryAgain(kind, mailNightStamp(now.Add(mailNightRetry)))
	if err := p.writeMailNightRow(ctx, accountID, domainID, `reason_code = ?, detail = '', unanswered = unanswered + 1, tried_at = ?, `+again,
		append([]any{transport.MailNightCodeUnanswered, mailNightStamp(now)}, args...)...); err != nil {
		log.Printf("[mail-nights] record mailbox #%d: %v", accountID, err)
		return false
	}
	var times int
	if err := p.db.GetDB().QueryRowContext(ctx, `SELECT unanswered FROM mail_night_copies WHERE account_id = ?`, accountID).Scan(&times); err != nil || times < 2 {
		return false
	}
	if kind == transport.MailNightKindPressed {
		return p.writeMailNightRow(ctx, accountID, domainID, `unanswered = 0, requested_at = '', pressed_at = ?`, mailNightStamp(now)) == nil
	}
	return p.writeMailNightRow(ctx, accountID, domainID, `unanswered = 0`) == nil
}

// mailNightAccount reads what the Panel holds about a mailbox and its folder
// does not. It goes into the copy and is never logged.
func (p *Panel) mailNightAccount(ctx context.Context, accountID int64) (domainID int64, account transport.MailNightAccount, err error) {
	tx, err := p.db.GetDB().BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return 0, account, err
	}
	defer func() { _ = tx.Rollback() }()
	if err := tx.QueryRowContext(ctx, `SELECT domain_id, address, password_hash, COALESCE(quota_mb, 0), COALESCE(created_at, '') FROM email_accounts WHERE id = ?`, accountID).
		Scan(&domainID, &account.Address, &account.PasswordHash, &account.QuotaMB, &account.CreatedAt); err != nil {
		return 0, account, err
	}
	optional := func(err error) error {
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		return err
	}
	var destinations string
	err = tx.QueryRowContext(ctx, `SELECT destination, keep_in_mailbox FROM email_forwardings WHERE domain_id = ? AND lower(source) = lower(?)`, domainID, account.Address).
		Scan(&destinations, &account.KeepInMailbox)
	if err = optional(err); err != nil {
		return 0, account, err
	}
	for _, one := range strings.Split(destinations, ",") {
		if one = strings.TrimSpace(one); one != "" {
			account.ForwardTo = append(account.ForwardTo, one)
		}
	}
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM mail_catch_all WHERE domain_id = ? AND lower(destination) = lower(?))`, domainID, account.Address).
		Scan(&account.CatchAll); err != nil {
		return 0, account, err
	}
	var recovery transport.MailNightRecovery
	err = tx.QueryRowContext(ctx, `SELECT address, lang, COALESCE(confirmed_at, '') FROM mailbox_recovery_addresses WHERE email_account_id = ?`, accountID).
		Scan(&recovery.Address, &recovery.Lang, &recovery.ConfirmedAt)
	if err == nil {
		account.Recovery = &recovery
	} else if err = optional(err); err != nil {
		return 0, account, err
	}
	var reply transport.MailNightReply
	var addresses string
	err = tx.QueryRowContext(ctx, `SELECT enabled, subject, message, COALESCE(start_date, ''), COALESCE(end_date, ''), interval_days, addresses
		FROM email_autoresponders WHERE account_id = ?`, accountID).
		Scan(&reply.Enabled, &reply.Subject, &reply.Message, &reply.StartDate, &reply.EndDate, &reply.IntervalDays, &addresses)
	if err == nil {
		_ = json.Unmarshal([]byte(addresses), &reply.Addresses)
		account.OutOfOffice = &reply
	} else if err = optional(err); err != nil {
		return 0, account, err
	}
	return domainID, account, nil
}

// ----- the screens -----

// mailNightPause is why no mailbox can be copied at the moment.
type mailNightPause struct {
	Code    string `json:"code"`
	Since   string `json:"since"`
	RetryAt string `json:"retry_at"`
	// Detail: the technical line, for the administrator only.
	Detail string `json:"detail,omitempty"`
}

func mailNightPauseOf(s mailNightSettings, admin bool) *mailNightPause {
	if s.PauseCode == "" {
		return nil
	}
	pause := &mailNightPause{Code: s.PauseCode, Since: s.PausedAt, RetryAt: s.RetryAt}
	if admin {
		pause.Detail = s.PauseDetail
	}
	return pause
}

// mailNightBox is one mailbox of a domain.
type mailNightBox struct {
	ID       int64  `json:"id"`
	Address  string `json:"address"`
	Copies   int    `json:"copies"`
	NewestAt string `json:"newest_at,omitempty"`
	OldestAt string `json:"oldest_at,omitempty"`
	Bytes    int64  `json:"bytes"`
	Messages int    `json:"messages"`
	LeftOut  int    `json:"left_out,omitempty"`
	Webmail  string `json:"webmail,omitempty"`
	// State: copying, queued (waits for its turn after a press), failed (the
	// last run made no copy; class and reason_code say why), done, or none
	// (not copied yet).
	State      string `json:"state"`
	ReasonCode string `json:"reason_code,omitempty"`
	Class      string `json:"class,omitempty"`
	Detail     string `json:"detail,omitempty"`
	TriedAt    string `json:"tried_at,omitempty"`
	NextTryAt  string `json:"next_try_at,omitempty"`
}

func (p *Panel) handleDomainMailNights(w http.ResponseWriter, r *http.Request, domainID int) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	manage := r.Method == http.MethodPost
	// Both rights: the route itself asks for mail; here backups. As with the
	// site's backups, a right withdrawn later closes new use, not looking.
	if caller := currentCaller(r); caller != nil && caller.isAdditionalUser() {
		capabilities, err := p.teamMemberEffectiveDomainCapabilities(r.Context(), caller, domainID)
		needed := core.TeamPermissionView
		if manage {
			needed = core.TeamPermissionManage
		}
		if err != nil || !teamMemberModeAllows(capabilities[core.TeamCapabilityBackups], needed) {
			writeClientError(w, http.StatusForbidden, "forbidden")
			return
		}
	}
	switch r.Method {
	case http.MethodGet:
		p.answerDomainMailNights(w, r, domainID)
	case http.MethodPost:
		if !p.requireDomainRight(w, r, domainID, rightBackups) {
			return
		}
		var body struct{}
		if err := decodeStrictJSON(w, r, &body); err != nil {
			writeClientError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		p.queueDomainMailNights(w, r, domainID)
	default:
		rejectRouteMethod(w, []string{http.MethodGet, http.MethodPost})
	}
}

func (p *Panel) queueDomainMailNights(w http.ResponseWriter, r *http.Request, domainID int) {
	ctx := r.Context()
	if err := p.ensureMailDomainMutable(ctx, domainID); err != nil {
		writeMailDomainMutationError(w, err)
		return
	}
	now := mailNightNow()
	mailboxes, just, againAt, err := p.mailNightJustPressed(ctx, domainID, now)
	if err != nil {
		writeServerError(w, err)
		return
	}
	if mailboxes > 0 && just == mailboxes {
		writeCodedErrorVars(w, http.StatusConflict, errCodeMailNightJust,
			"for every mailbox of this domain this button was pressed within the last hour", "", nil, map[string]string{"at": againAt})
		return
	}
	since, until := mailNightJustRange(now)
	result, err := p.db.GetDB().ExecContext(ctx, `INSERT INTO mail_night_copies (account_id, domain_id, requested_at)
		SELECT a.id, a.domain_id, ? FROM email_accounts a WHERE a.domain_id = ?
			AND NOT EXISTS (SELECT 1 FROM mail_night_copies c WHERE c.account_id = a.id AND c.pressed_at > ? AND c.pressed_at <= ?) ORDER BY a.id
		ON CONFLICT(account_id) DO UPDATE SET requested_at = CASE WHEN requested_at = '' THEN excluded.requested_at ELSE requested_at END,
			updated_at = datetime('now')`, mailNightStamp(now), domainID, since, until)
	if err != nil {
		writeServerError(w, err)
		return
	}
	queued, _ := result.RowsAffected()
	if queued == 0 {
		writeCodedError(w, http.StatusConflict, errCodeMailNightNone, "this domain has no mailbox to copy", "")
		return
	}
	// A press is also "try again now" while the copies are paused.
	p.writeMailNightSettings(ctx, `retry_at = ''`)
	p.auditDetailed(r, "mail.night.start", "domain", domainID, map[string]any{"mailboxes": queued})
	wakeMailNightWorker()
	_ = json.NewEncoder(w).Encode(map[string]any{"queued": queued, "just_copied": just, "press_again_at": againAt})
}

// mailNightJustRange: a press that was worked on after since and not after
// until (a clock set back leaves times to come behind) was less than an hour
// ago, whether or not it made a copy.
func mailNightJustRange(now time.Time) (since, until string) {
	return mailNightStamp(now.Add(-mailNightPressAgain)), mailNightStamp(now)
}

// mailNightJustPressed: for how many of a domain's mailboxes a press was
// worked on within the last hour, and when the first of them can be pressed again.
func (p *Panel) mailNightJustPressed(ctx context.Context, domainID int, now time.Time) (mailboxes, just int, againAt string, err error) {
	since, until := mailNightJustRange(now)
	var first string
	err = p.db.GetDB().QueryRowContext(ctx, `SELECT COUNT(*), COUNT(c.account_id), COALESCE(MIN(c.pressed_at), '') FROM email_accounts a
		LEFT JOIN mail_night_copies c ON c.account_id = a.id AND c.pressed_at > ? AND c.pressed_at <= ? WHERE a.domain_id = ?`, since, until, domainID).
		Scan(&mailboxes, &just, &first)
	if at, parseErr := time.Parse(time.RFC3339, first); err == nil && parseErr == nil {
		againAt = mailNightStamp(at.Add(mailNightPressAgain))
	}
	return mailboxes, just, againAt, err
}

func (p *Panel) answerDomainMailNights(w http.ResponseWriter, r *http.Request, domainID int) {
	ctx := r.Context()
	s, err := p.readMailNightSettings(ctx)
	if err != nil {
		writeServerError(w, err)
		return
	}
	admin := callerIsAdmin(r)
	rows, err := p.db.GetDB().QueryContext(ctx, `SELECT a.id, a.address, COALESCE(c.copies, 0), COALESCE(c.newest_at, ''), COALESCE(c.oldest_at, ''),
			COALESCE(c.bytes, -1), COALESCE(c.messages, 0), COALESCE(c.left_out, 0), COALESCE(c.webmail, ''), COALESCE(c.reason_code, ''),
			COALESCE(c.detail, ''), COALESCE(c.tried_at, ''), COALESCE(c.next_try_at, ''), COALESCE(c.requested_at, '')
		FROM email_accounts a LEFT JOIN mail_night_copies c ON c.account_id = a.id WHERE a.domain_id = ? ORDER BY a.address`, domainID)
	if err != nil {
		writeServerError(w, err)
		return
	}
	defer rows.Close()
	boxes := []mailNightBox{}
	for rows.Next() {
		var box mailNightBox
		var requested string
		if err := rows.Scan(&box.ID, &box.Address, &box.Copies, &box.NewestAt, &box.OldestAt, &box.Bytes, &box.Messages, &box.LeftOut,
			&box.Webmail, &box.ReasonCode, &box.Detail, &box.TriedAt, &box.NextTryAt, &requested); err != nil {
			writeServerError(w, err)
			return
		}
		switch {
		case s.Current == box.ID:
			box.State = "copying"
		case requested != "":
			box.State = "queued"
		case box.ReasonCode != "":
			box.State = "failed"
		case box.Copies > 0:
			box.State = "done"
		default:
			box.State = "none"
		}
		box.Class = transport.MailNightClassOf(box.ReasonCode)
		if !admin {
			box.Detail = ""
		}
		boxes = append(boxes, box)
	}
	if err := rows.Err(); err != nil {
		writeServerError(w, err)
		return
	}
	now := mailNightNow()
	answer := map[string]any{"nights": s.Nights, "mailboxes": boxes, "paused": mailNightPauseOf(s, admin),
		"night_running": s.State == "running", "next_night_at": mailNightStamp(mailNightNext(now)),
		"may_start": p.mayStartMailNights(r, domainID)}
	// When every mailbox was pressed within the hour, the button says from
	// when it can be pressed again.
	mailboxes, just, againAt, err := p.mailNightJustPressed(ctx, domainID, now)
	if err != nil {
		writeServerError(w, err)
		return
	}
	if mailboxes > 0 && just == mailboxes {
		answer["press_again_at"] = againAt
	}
	_ = json.NewEncoder(w).Encode(answer)
}

// mayStartMailNights: whether "Back up now" is shown; the press checks again.
func (p *Panel) mayStartMailNights(r *http.Request, domainID int) bool {
	caller := currentCaller(r)
	if caller != nil && caller.isAdditionalUser() {
		capabilities, err := p.teamMemberEffectiveDomainCapabilities(r.Context(), caller, domainID)
		return err == nil && teamMemberModeAllows(capabilities[core.TeamCapabilityBackups], core.TeamPermissionManage) &&
			teamMemberModeAllows(capabilities[core.TeamCapabilityMail], core.TeamPermissionManage)
	}
	if callerIsAdministrator(r) {
		return true
	}
	subscription, err := p.domainSubscriptionID(r.Context(), domainID)
	if err != nil {
		return false
	}
	for _, right := range []string{rightMail, rightBackups} {
		if has, err := p.subscriptionHasRight(r.Context(), int64(subscription), right); err != nil || !has {
			return false
		}
	}
	return true
}

// mailNightProblem is a mailbox without a new copy, for the administrator.
type mailNightProblem struct {
	Address    string `json:"address"`
	DomainID   int64  `json:"domain_id"`
	Domain     string `json:"domain"`
	ReasonCode string `json:"reason_code"`
	Class      string `json:"class"`
	Detail     string `json:"detail,omitempty"`
	NewestAt   string `json:"newest_at,omitempty"`
	NextTryAt  string `json:"next_try_at,omitempty"`
}

const mailNightProblemsShown = 50

func (p *Panel) handleMailNights(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	switch r.Method {
	case http.MethodGet:
		p.answerMailNights(w, r)
	case http.MethodPut:
		var body struct {
			Nights int `json:"nights"`
		}
		if err := decodeStrictJSON(w, r, &body); err != nil {
			writeClientError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		if body.Nights < transport.MailNightKeepMin || body.Nights > transport.MailNightKeepMax {
			writeCodedErrorVars(w, http.StatusBadRequest, errCodeMailNightNights,
				fmt.Sprintf("the number of nights must be between %d and %d", transport.MailNightKeepMin, transport.MailNightKeepMax), "", nil,
				map[string]string{"min": fmt.Sprint(transport.MailNightKeepMin), "max": fmt.Sprint(transport.MailNightKeepMax)})
			return
		}
		before, err := p.readMailNightSettings(r.Context())
		if err != nil {
			writeServerError(w, err)
			return
		}
		if _, err := p.db.GetDB().ExecContext(r.Context(), `UPDATE mail_night_settings SET nights = ?, updated_at = datetime('now') WHERE id = 1`, body.Nights); err != nil {
			writeServerError(w, err)
			return
		}
		p.auditDetailed(r, "mail.night.settings", "mail_night_settings", 1, map[string]any{"nights": body.Nights, "before": before.Nights})
		p.answerMailNights(w, r)
	default:
		rejectRouteMethod(w, []string{http.MethodGet, http.MethodPut})
	}
}

// handleMailNightsThin: "Delete all copies but the newest", for the
// administrator and only while the disk is nearly full. The screen asks first
// and says what is deleted; the pass does it, one mailbox after the other.
func (p *Panel) handleMailNightsThin(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != http.MethodPost {
		rejectRouteMethod(w, []string{http.MethodPost})
		return
	}
	var body struct{}
	if err := decodeStrictJSON(w, r, &body); err != nil {
		writeClientError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	ctx := r.Context()
	var older int
	var bytes int64
	if err := p.db.GetDB().QueryRowContext(ctx, mailNightOlderQuery).Scan(&older, &bytes); err != nil {
		writeServerError(w, err)
		return
	}
	// One statement decides and starts it: while the disk is nearly full and
	// none is running.
	result, err := p.db.GetDB().ExecContext(ctx, `UPDATE mail_night_settings SET thin_requested_at = ?, thin_cursor = 0, thin_removed = 0, thin_failed = 0,
		thin_finished_at = '', updated_at = datetime('now') WHERE id = 1 AND thin_requested_at = '' AND pause_code IN (?, ?)`,
		mailNightStamp(mailNightNow()), transport.MailNightCodeDiskLow, transport.MailNightCodeFilesLow)
	if err != nil {
		writeServerError(w, err)
		return
	}
	if started, _ := result.RowsAffected(); started == 0 {
		s, err := p.readMailNightSettings(ctx)
		if err != nil {
			writeServerError(w, err)
			return
		}
		if s.ThinRequestedAt == "" {
			writeCodedError(w, http.StatusConflict, errCodeMailNightRoom, "the disk has room again; no copy was deleted", "")
			return
		}
	} else {
		p.auditDetailed(r, "mail.night.thin", "mail_night_settings", 1, map[string]any{"copies": older, "bytes_held": bytes})
		wakeMailNightWorker()
	}
	p.answerMailNights(w, r)
}

// mailNightOlderQuery: how many copies are not the newest of their mailbox,
// and the disk all copies hold of their own.
const mailNightOlderQuery = `SELECT COALESCE(SUM(MAX(c.copies - 1, 0)), 0), COALESCE(SUM(MAX(c.bytes, 0)), 0)
	FROM mail_night_copies c JOIN email_accounts a ON a.id = c.account_id`

func (p *Panel) answerMailNights(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	s, err := p.readMailNightSettings(ctx)
	if err != nil {
		writeServerError(w, err)
		return
	}
	db := p.db.GetDB()
	answer := map[string]any{"nights": s.Nights, "min_nights": transport.MailNightKeepMin, "max_nights": transport.MailNightKeepMax,
		"running": s.State == "running", "started_at": s.StartedAt, "finished_at": s.FinishedAt,
		"next_night_at": mailNightStamp(mailNightNext(mailNightNow())), "paused": mailNightPauseOf(s, true)}
	var mailboxes, done, copied, copies, unmeasured int
	var bytes int64
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*), COALESCE(SUM(a.id <= ?), 0), COALESCE(SUM(c.copies > 0), 0), COALESCE(SUM(c.copies), 0),
			COALESCE(SUM(MAX(COALESCE(c.bytes, 0), 0)), 0), COALESCE(SUM(c.copies > 0 AND c.bytes < 0), 0)
		FROM email_accounts a LEFT JOIN mail_night_copies c ON c.account_id = a.id`, s.Cursor).
		Scan(&mailboxes, &done, &copied, &copies, &bytes, &unmeasured); err != nil {
		writeServerError(w, err)
		return
	}
	answer["mailboxes"], answer["done"], answer["copied"], answer["copies"], answer["bytes"] = mailboxes, done, copied, copies, bytes
	if unmeasured > 0 {
		answer["bytes_unknown"] = unmeasured
	}
	var older int
	var held int64
	if err := db.QueryRowContext(ctx, mailNightOlderQuery).Scan(&older, &held); err != nil {
		writeServerError(w, err)
		return
	}
	answer["older_copies"] = older
	answer["thin"] = map[string]any{"running": s.ThinRequestedAt != "", "removed": s.ThinRemoved, "failed": s.ThinFailed, "finished_at": s.ThinFinishedAt}
	answer["may_thin"] = older > 0 && s.ThinRequestedAt == "" && transport.MailNightDiskShort(s.PauseCode)
	if s.Current > 0 {
		var address string
		if err := db.QueryRowContext(ctx, `SELECT address FROM email_accounts WHERE id = ?`, s.Current).Scan(&address); err == nil {
			answer["current"] = address
		}
	}
	rows, err := db.QueryContext(ctx, `SELECT a.address, a.domain_id, d.name, c.reason_code, c.detail, c.newest_at, c.next_try_at
		FROM mail_night_copies c JOIN email_accounts a ON a.id = c.account_id JOIN domains d ON d.id = a.domain_id
		WHERE c.reason_code <> '' ORDER BY a.address LIMIT ?`, mailNightProblemsShown+1)
	if err != nil {
		writeServerError(w, err)
		return
	}
	defer rows.Close()
	problems := []mailNightProblem{}
	for rows.Next() {
		var one mailNightProblem
		if err := rows.Scan(&one.Address, &one.DomainID, &one.Domain, &one.ReasonCode, &one.Detail, &one.NewestAt, &one.NextTryAt); err != nil {
			writeServerError(w, err)
			return
		}
		one.Class = transport.MailNightClassOf(one.ReasonCode)
		problems = append(problems, one)
	}
	if err := rows.Err(); err != nil {
		writeServerError(w, err)
		return
	}
	if len(problems) > mailNightProblemsShown {
		problems, answer["more_problems"] = problems[:mailNightProblemsShown], true
	}
	answer["problems"] = problems
	_ = json.NewEncoder(w).Encode(answer)
}

// ----- the holding list -----

func holdingNightsID(domainID, accountID int) string {
	if accountID == 0 {
		return fmt.Sprintf("nights.d%d", domainID)
	}
	return fmt.Sprintf("nights.d%d-m%d", domainID, accountID)
}

// holdMailNights puts the nightly copies of a deleted mailbox (accountID) or
// of a deleted domain (accountID 0) into the holding list; nil when there are
// none. They stay where they are on the disk.
func (p *Panel) holdMailNights(ctx context.Context, r *http.Request, domainID int, domain string, accountID int, mailbox string) *holdingKeptView {
	var copies, unmeasured int
	var bytes int64
	if err := p.db.GetDB().QueryRowContext(ctx, `SELECT COALESCE(SUM(copies), 0), COALESCE(SUM(MAX(bytes, 0)), 0), COALESCE(SUM(copies > 0 AND bytes < 0), 0)
		FROM mail_night_copies WHERE domain_id = ? AND (? = 0 OR account_id = ?)`, domainID, accountID, accountID).Scan(&copies, &bytes, &unmeasured); err != nil {
		// The next look at the disk takes them into the list.
		log.Printf("[mail-nights] copies of domain #%d mailbox #%d: %v", domainID, accountID, err)
		return nil
	}
	if copies == 0 {
		return nil
	}
	if unmeasured > 0 {
		bytes = -1
	}
	return p.holdDomainDeletionItem(ctx, r, holdingRecord{ID: holdingNightsID(domainID, accountID), Kind: transport.HeldItemMailNights,
		DomainID: domainID, Domain: domain, AccountID: accountID, Mailbox: mailbox, Bytes: bytes, Files: copies})
}

// mailNightsLive names the domains and mailboxes whose copies are nobody's
// leftover. A domain being deleted is no longer one of them.
func (p *Panel) mailNightsLive(ctx context.Context) (domains, accounts []int, err error) {
	read := func(query string) ([]int, error) {
		rows, err := p.db.GetDB().QueryContext(ctx, query)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		out := []int{}
		for rows.Next() {
			var id int
			if err := rows.Scan(&id); err != nil {
				return nil, err
			}
			out = append(out, id)
		}
		return out, rows.Err()
	}
	if domains, err = read(`SELECT id FROM domains WHERE id NOT IN (SELECT domain_id FROM domain_deletion_operations)`); err != nil {
		return nil, nil, err
	}
	accounts, err = read(`SELECT id FROM email_accounts`)
	return domains, accounts, err
}

// removeNightsWithMail: "Delete now" on a deleted mailbox's or domain's mail
// deletes its nightly copies too. A failure stays with their own row.
func (p *Panel) removeNightsWithMail(ctx context.Context, r *http.Request, mail holdingRecord) {
	if r == nil || mail.Kind != transport.HeldItemMail || holdingLeftItem(mail) {
		return
	}
	domainID, accountID := mail.DomainID, mail.AccountID
	if accountID > 0 && domainID == 0 {
		return // an adopted mailbox: its domain is not known, its copies have their own row
	}
	nights, ok := p.readHoldingRecord(ctx, holdingNightsID(domainID, accountID))
	if !ok {
		return
	}
	if _, err := p.removeHeldItem(ctx, r, nights); err != nil {
		log.Printf("[holding] %s: %v", nights.ID, err)
	}
}
