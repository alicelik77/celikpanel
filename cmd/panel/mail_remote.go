package main

import (
	"cmp"
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/alicelik/celikpanel/internal/enginebridge"
	"github.com/alicelik/celikpanel/internal/remotebackup"
	"github.com/alicelik/celikpanel/internal/transport"
)

// Remote copies of mailboxes, the Panel's half (23 Dec 2026, design "Mail
// backup", slice 3; docs/REMOTE-BACKUPS.md).
//
// Once a day, after the night, the newest nightly copy of each mailbox is
// sent to the remote place its domain was given, encrypted with that place's
// passphrase. One mailbox is one store there. The backup program runs beside
// the Agent without a network (cmd/agent/mail_engine*.go); the Panel answers
// its requests from the place (internal/enginebridge), so the place's
// credentials, its pinned key and the "public address only" rule stay here.
//
// Turned on by a person, never by an update. The program is installed only
// then; one its owner removed comes back only by the administrator's press.
// Whatever fails here touches neither the nights nor the mail.
//
// One goroutine sends, checks and removes, one store at a time, the one that
// waited longest first. Where it is is kept in the database; what a restart
// cut off is done again and goes on from what is stored.
//
// Rules that hold whatever happens:
//   - A store that is known but missing, another one, or not opened by the
//     passphrase is never replaced by itself. A person decides, by "Start a
//     new store beside it"; the old one stays.
//   - Old copies are taken away only after the newest was sent and listed in
//     the same run, and the store was found sound (the Agent does both).
//   - Only locks this server put there itself are taken back.
//   - Copies of a deleted mailbox stay until a person removes them.
//
// Posta kutularının uzak kopyaları: gecelik kopyanın en yenisi günde bir kez,
// şifrelenerek uzak yere gönderilir. Bir insan açar; güncelleme açmaz.

const (
	settingMailRemoteServerID = "mail_remote_server_id"

	mailRemoteDay       = 20 * time.Hour // the nights begin at one hour, their length differs
	mailRemoteLate      = 48 * time.Hour
	mailRemoteCheckEach = 7 * 24 * time.Hour
	mailRemoteLookEach  = 10 * time.Minute

	mailRemoteCopiesMost = 500 // written down for one store, the newest

	mailRemoteCodeNotAvailable = "DESTINATION_NOT_AVAILABLE"
	mailRemoteCodeNoNight      = "remote_no_new_night"
	mailRemoteCodeWaiting      = "remote_waiting"
)

// Seams for tests.
var (
	mailRemoteTick       = time.Minute
	mailRemotePoll       = time.Second
	mailRemoteLost       = 2 * time.Minute
	mailRemoteNow        = time.Now
	mailRemoteSocketRoot = "/var/lib/celikpanel/" + transport.MailEngineSocketDir
	mailRemoteAgent      = func(p *Panel, ctx context.Context, call string, req, resp any) error {
		switch call {
		case "state":
			return p.callAgentContext(ctx, "Agent.MailEngineStateV1", req, resp)
		case "install":
			return p.callAgentContext(ctx, "Agent.MailEngineInstallV1", req, resp)
		case "run":
			return p.callAgentContext(ctx, "Agent.MailEngineRunV1", req, resp)
		case "run-state":
			return p.callAgentContext(ctx, "Agent.MailEngineRunStateV1", req, resp)
		case "stop":
			return p.callAgentContext(ctx, "Agent.MailEngineStopV1", req, resp)
		}
		return fmt.Errorf("mail remote: unknown call %q", call)
	}
)

// ----- what is written down -----

type mailRemotePlan struct {
	ID            int64
	DestinationID int64
	DomainID      int // 0: every domain
	KeepDaily     int
	KeepWeekly    int
	Enabled       bool
	CreatedBy     int64
}

func (p *Panel) mailRemotePlans(ctx context.Context, where string, args ...any) ([]mailRemotePlan, error) {
	rows, err := p.db.GetDB().QueryContext(ctx, `SELECT id, destination_id, COALESCE(domain_id, 0), keep_daily, keep_weekly, enabled, COALESCE(created_by, 0)
		FROM mail_remote_plans WHERE `+where+` ORDER BY domain_id IS NULL, id`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	plans := []mailRemotePlan{}
	for rows.Next() {
		var one mailRemotePlan
		if err := rows.Scan(&one.ID, &one.DestinationID, &one.DomainID, &one.KeepDaily, &one.KeepWeekly, &one.Enabled, &one.CreatedBy); err != nil {
			return nil, err
		}
		plans = append(plans, one)
	}
	return plans, rows.Err()
}

type mailRemoteStore struct {
	ID            int64
	DestinationID int64
	AccountID     int64
	AccountMade   string
	Address       string
	DomainID      int
	Domain        string
	Folder        string
	Identity      string
	Retired       bool
	Locks         string
	Copies        int
	NewestAt      string
	OldestAt      string
	Bytes         int64
	SentAt        string
	CheckedAt     string
	CheckPart     int
	Code          string
	Detail        string
	Tries         int
	TriedAt       string
	NextTryAt     string
	RequestedAt   string
	Removing      bool
	CreatedAt     string
}

const mailRemoteStoreColumns = `s.id, s.destination_id, s.account_id, s.account_created_at, s.address, s.domain_id, s.domain, s.folder, s.identity, s.retired,
	s.locks, s.copies, s.newest_at, s.oldest_at, s.bytes, s.sent_at, s.checked_at, s.check_part, s.code, s.detail, s.tries, s.tried_at, s.next_try_at,
	s.requested_at, s.removing, s.created_at`

// mailRemoteLiving joins a store (s) with its living mailbox (a): the same
// number, address and creation time. mailRemoteCovered: a plan sends it.
const (
	mailRemoteLiving  = `email_accounts a ON a.id = s.account_id AND a.domain_id = s.domain_id AND a.address = s.address AND COALESCE(a.created_at, '') = s.account_created_at`
	mailRemoteCovered = `s.retired = 0 AND EXISTS (SELECT 1 FROM mail_remote_plans l WHERE l.enabled = 1 AND l.destination_id = s.destination_id
		AND (l.domain_id IS NULL OR l.domain_id = s.domain_id))`
)

func (p *Panel) mailRemoteStores(ctx context.Context, from string, args ...any) ([]mailRemoteStore, error) {
	rows, err := p.db.GetDB().QueryContext(ctx, `SELECT `+mailRemoteStoreColumns+` FROM mail_remote_stores s `+from, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	stores := []mailRemoteStore{}
	for rows.Next() {
		var s mailRemoteStore
		if err := rows.Scan(&s.ID, &s.DestinationID, &s.AccountID, &s.AccountMade, &s.Address, &s.DomainID, &s.Domain, &s.Folder, &s.Identity, &s.Retired,
			&s.Locks, &s.Copies, &s.NewestAt, &s.OldestAt, &s.Bytes, &s.SentAt, &s.CheckedAt, &s.CheckPart, &s.Code, &s.Detail, &s.Tries, &s.TriedAt,
			&s.NextTryAt, &s.RequestedAt, &s.Removing, &s.CreatedAt); err != nil {
			return nil, err
		}
		stores = append(stores, s)
	}
	return stores, rows.Err()
}

func (p *Panel) writeMailRemoteStore(ctx context.Context, id int64, set string, args ...any) bool {
	if _, err := p.db.GetDB().ExecContext(ctx, `UPDATE mail_remote_stores SET `+set+`, updated_at = datetime('now') WHERE id = ?`, append(args, id)...); err != nil {
		log.Printf("[mail-remote] store #%d: %v", id, err)
		return false
	}
	return true
}

type mailRemoteEngine struct {
	WantedAt      string
	Program       string
	InstalledOnce bool
	Version       string
	Code          string
	Detail        string
	LookedAt      string
	Runs          string
}

func (p *Panel) readMailRemoteEngine(ctx context.Context) (mailRemoteEngine, error) {
	var e mailRemoteEngine
	err := p.db.GetDB().QueryRowContext(ctx, `SELECT wanted_at, program, installed_once, version, code, detail, looked_at, runs FROM mail_remote_engine WHERE id = 1`).
		Scan(&e.WantedAt, &e.Program, &e.InstalledOnce, &e.Version, &e.Code, &e.Detail, &e.LookedAt, &e.Runs)
	return e, err
}

func (p *Panel) writeMailRemoteEngine(ctx context.Context, set string, args ...any) bool {
	if _, err := p.db.GetDB().ExecContext(ctx, `UPDATE mail_remote_engine SET `+set+`, updated_at = datetime('now') WHERE id = 1`, args...); err != nil {
		log.Printf("[mail-remote] engine: %v", err)
		return false
	}
	return true
}

// mailRemoteServer is this server's own name at a place: its folder, and the
// name its copies carry in a store. It is fixed the first time it is needed.
// Two servers never write into one store: the eight digits are each one's own.
func (p *Panel) mailRemoteServer(ctx context.Context) (tag, id string, err error) {
	if tag, err = p.remoteServerTag(ctx); err != nil {
		return "", "", err
	}
	if id = p.setting(ctx, settingMailRemoteServerID); id == "" {
		random := make([]byte, 4)
		if _, err := rand.Read(random); err != nil {
			return "", "", err
		}
		id = hex.EncodeToString(random)
		if err := p.setSetting(ctx, settingMailRemoteServerID, id); err != nil {
			return "", "", err
		}
	}
	return tag, id, nil
}

// makeMailRemoteStores gives every mailbox a plan covers its row.
func (p *Panel) makeMailRemoteStores(ctx context.Context) error {
	db := p.db.GetDB()
	rows, err := db.QueryContext(ctx, `SELECT DISTINCT l.destination_id, a.id, a.domain_id, a.address, COALESCE(a.created_at, ''), d.name
		FROM mail_remote_plans l JOIN email_accounts a ON l.domain_id IS NULL OR l.domain_id = a.domain_id JOIN domains d ON d.id = a.domain_id
		WHERE l.enabled = 1 AND a.domain_id NOT IN (SELECT domain_id FROM domain_deletion_operations)
			AND NOT EXISTS (SELECT 1 FROM mail_remote_stores s WHERE s.destination_id = l.destination_id AND s.retired = 0 AND s.account_id = a.id
				AND s.account_created_at = COALESCE(a.created_at, '') AND s.address = a.address)
		ORDER BY a.id`)
	if err != nil {
		return err
	}
	defer rows.Close()
	var missing []mailRemoteStore
	for rows.Next() {
		var s mailRemoteStore
		if err := rows.Scan(&s.DestinationID, &s.AccountID, &s.DomainID, &s.Address, &s.AccountMade, &s.Domain); err != nil {
			return err
		}
		missing = append(missing, s)
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil || len(missing) == 0 {
		return err
	}
	tag, id, err := p.mailRemoteServer(ctx)
	if err != nil {
		return err
	}
	for _, s := range missing {
		local, _, _ := strings.Cut(s.Address, "@")
		made := false
		for n := 1; n < 1000 && !made; n++ {
			folder, err := remotebackup.MailFolder(tag, id, s.Domain, s.DomainID, local, s.AccountID, n)
			if err != nil {
				return fmt.Errorf("mailbox #%d: %w", s.AccountID, err)
			}
			result, err := db.ExecContext(ctx, `INSERT INTO mail_remote_stores (destination_id, account_id, account_created_at, address, domain_id, domain, folder, created_at)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?) ON CONFLICT(destination_id, folder) DO NOTHING`,
				s.DestinationID, s.AccountID, s.AccountMade, s.Address, s.DomainID, s.Domain, folder, mailNightStamp(mailRemoteNow()))
			if err != nil {
				return err
			}
			added, _ := result.RowsAffected()
			made = added > 0
		}
	}
	return nil
}

// ----- the worker -----

var (
	mailRemoteWake       = make(chan struct{}, 1)
	mailRemoteWorkerOnce sync.Once
)

func wakeMailRemoteWorker() {
	select {
	case mailRemoteWake <- struct{}{}:
	default:
	}
}

func (p *Panel) startMailRemoteWorker() {
	mailRemoteWorkerOnce.Do(func() {
		every := mailRemoteTick
		go func() {
			ctx := context.Background()
			p.endEarlierMailEngineRuns(ctx)
			ticker := time.NewTicker(every)
			defer ticker.Stop()
			for {
				for p.mailRemoteStep(ctx) {
				}
				select {
				case <-ticker.C:
				case <-mailRemoteWake:
				}
			}
		}()
	})
}

// mailRemoteHeld are the stores something works on now: the worker, or a
// copy being fetched from there.
var mailRemoteHeld = struct {
	sync.Mutex
	stores map[int64]bool
}{stores: map[int64]bool{}}

func holdMailRemoteStore(id int64) bool {
	mailRemoteHeld.Lock()
	defer mailRemoteHeld.Unlock()
	if mailRemoteHeld.stores[id] {
		return false
	}
	mailRemoteHeld.stores[id] = true
	return true
}

func freeMailRemoteStore(id int64) {
	mailRemoteHeld.Lock()
	delete(mailRemoteHeld.stores, id)
	mailRemoteHeld.Unlock()
}

// mailRemoteDoing is what the worker does now, for the screens.
type mailRemoteDoing struct {
	Store   int64
	Address string
	Work    string
	Done    int64
	Total   int64
	stop    context.CancelFunc
}

var mailRemoteWork = struct {
	sync.Mutex
	now mailRemoteDoing
}{}

func setMailRemoteWork(change func(*mailRemoteDoing)) {
	mailRemoteWork.Lock()
	change(&mailRemoteWork.now)
	mailRemoteWork.Unlock()
}

func mailRemoteWorkNow() mailRemoteDoing {
	mailRemoteWork.Lock()
	defer mailRemoteWork.Unlock()
	return mailRemoteWork.now
}

// due: raw is empty, has come, or is further away than any wait is (the
// clock was set back).
func mailRemoteDue(raw string, now time.Time) bool {
	at, err := time.Parse(time.RFC3339, raw)
	return err != nil || !now.Before(at) || at.Sub(now) > mailRemoteLate
}

// mailRemoteSince: so much time went by since raw; also when raw is empty or
// lies ahead of a clock that was set back.
func mailRemoteSince(raw string, now time.Time, long time.Duration) bool {
	at, err := time.Parse(time.RFC3339, raw)
	return err != nil || at.After(now) || now.Sub(at) >= long
}

// mailRemoteStep does one thing and answers whether to look for the next.
func (p *Panel) mailRemoteStep(ctx context.Context) bool {
	now := mailRemoteNow()
	engine, err := p.readMailRemoteEngine(ctx)
	if err != nil {
		log.Printf("[mail-remote] read: %v", err)
		return false
	}
	if engine.WantedAt != "" {
		return p.installMailEngine(ctx)
	}
	removing, err := p.mailRemoteStores(ctx, `WHERE s.removing = 1 ORDER BY s.tried_at, s.id`)
	if err != nil {
		log.Printf("[mail-remote] read: %v", err)
		return false
	}
	for _, s := range removing {
		if mailRemoteDue(s.NextTryAt, now) && holdMailRemoteStore(s.ID) {
			defer freeMailRemoteStore(s.ID)
			p.removeMailRemoteStore(ctx, s)
			return true
		}
	}
	if plans, err := p.mailRemotePlans(ctx, `enabled = 1`); err != nil || len(plans) == 0 {
		return false
	}
	if err := p.makeMailRemoteStores(ctx); err != nil {
		log.Printf("[mail-remote] stores: %v", err)
	}
	waiting, err := p.mailRemoteStores(ctx, `JOIN `+mailRemoteLiving+` WHERE `+mailRemoteCovered+` AND s.removing = 0
		AND s.domain_id NOT IN (SELECT domain_id FROM domain_deletion_operations) ORDER BY s.requested_at = '', s.tried_at, s.id`)
	if err != nil {
		log.Printf("[mail-remote] read: %v", err)
		return false
	}
	nights, err := p.mailRemoteNights(ctx)
	if err != nil {
		log.Printf("[mail-remote] read: %v", err)
		return false
	}
	var send, check *mailRemoteStore
	for i := range waiting {
		s := &waiting[i]
		asked := s.RequestedAt != ""
		if !asked && !mailRemoteDue(s.NextTryAt, now) {
			continue
		}
		fresh := nights[s.AccountID] > s.NewestAt
		switch {
		case fresh && send == nil && (asked || s.Code != "" || mailRemoteSince(s.SentAt, now, mailRemoteDay)):
			send = s
		case !fresh && s.SentAt != "" && check == nil && (asked || s.Code != "" || mailRemoteSince(cmp.Or(s.CheckedAt, s.CreatedAt), now, mailRemoteCheckEach)):
			check = s
		}
	}
	chosen, work := send, p.sendMailRemote
	if chosen == nil {
		chosen, work = check, p.checkMailRemote
	}
	if chosen == nil {
		// Nothing to do: whether the program is still there is looked at now
		// and then, so that its removal is seen before the next night.
		if mailRemoteSince(engine.LookedAt, now, mailRemoteLookEach) {
			p.lookAtMailEngine(ctx)
		}
		return false
	}
	if !p.lookAtMailEngine(ctx) || !holdMailRemoteStore(chosen.ID) {
		return false
	}
	defer freeMailRemoteStore(chosen.ID)
	turn, stop := context.WithCancel(ctx)
	defer stop()
	setMailRemoteWork(func(w *mailRemoteDoing) { *w = mailRemoteDoing{Store: chosen.ID, Address: chosen.Address, stop: stop} })
	defer setMailRemoteWork(func(w *mailRemoteDoing) { *w = mailRemoteDoing{} })
	work(turn, *chosen)
	return true
}

// stopMailRemoteTurnedOff ends the worker's run when no plan sends that
// mailbox any more. What is stored stays.
func (p *Panel) stopMailRemoteTurnedOff(ctx context.Context) {
	now := mailRemoteWorkNow()
	if now.stop == nil {
		return
	}
	if still, err := p.mailRemoteStores(ctx, `WHERE s.id = ? AND `+mailRemoteCovered, now.Store); err == nil && len(still) == 0 {
		now.stop()
	}
}

// mailRemoteNights is the newest nightly copy of each mailbox on this server.
func (p *Panel) mailRemoteNights(ctx context.Context) (map[int64]string, error) {
	rows, err := p.db.GetDB().QueryContext(ctx, `SELECT account_id, newest_at FROM mail_night_copies WHERE copies > 0`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	nights := map[int64]string{}
	for rows.Next() {
		var id int64
		var at string
		if err := rows.Scan(&id, &at); err != nil {
			return nil, err
		}
		nights[id] = at
	}
	return nights, rows.Err()
}

// lookAtMailEngine asks whether the program may be used and writes it down.
func (p *Panel) lookAtMailEngine(ctx context.Context) bool {
	var state transport.MailEngineState
	if err := mailRemoteAgent(p, ctx, "state", &transport.Empty{}, &state); err != nil {
		log.Printf("[mail-remote] the backup program was not looked at: %v", err)
		return false
	}
	return p.recordMailEngine(ctx, state) && state.Code == ""
}

// recordMailEngine writes down how the program stands. Why it could not be
// installed stays until it is there.
func (p *Panel) recordMailEngine(ctx context.Context, state transport.MailEngineState) bool {
	keep := `(? = '` + transport.MailEngineCodeMissing + `' AND code IN ('` + transport.MailEngineCodeInstall + `', '` + transport.MailEngineCodeNoPackage + `'))`
	return p.writeMailRemoteEngine(ctx, `program = ?, installed_once = MAX(installed_once, ?), version = ?, looked_at = ?,
		detail = CASE WHEN `+keep+` THEN detail ELSE ? END, code = CASE WHEN `+keep+` THEN code ELSE ? END`,
		boundText(state.Name, 100), state.Installed, boundText(state.Version, 100), mailNightStamp(mailRemoteNow()),
		state.Code, boundText(state.Detail, 400), state.Code, boundText(state.Code, 64))
}

func (p *Panel) installMailEngine(ctx context.Context) bool {
	setMailRemoteWork(func(w *mailRemoteDoing) { *w = mailRemoteDoing{Work: "install"} })
	defer setMailRemoteWork(func(w *mailRemoteDoing) { *w = mailRemoteDoing{} })
	var answer transport.MailBackAnswer
	if err := mailRemoteAgent(p, ctx, "install", &transport.MailEngineInstallRequest{ExpectedBuildCommit: strings.TrimSpace(buildCommit)}, &answer); err != nil {
		log.Printf("[mail-remote] installing the backup program: %v", err)
		return false // not known whether it is there; asked again at the next turn
	}
	if answer.Accepted {
		p.auditBackupSystem(ctx, "mail.remote.engine:installed", 0)
		return p.writeMailRemoteEngine(ctx, `wanted_at = '', installed_once = 1, code = '', detail = '', looked_at = ''`)
	}
	log.Printf("[mail-remote] installing the backup program: %s %s", answer.Code, answer.Detail)
	p.auditBackupSystem(ctx, "mail.remote.engine:failed:"+boundText(answer.Code, 64), 0)
	return p.writeMailRemoteEngine(ctx, `wanted_at = '', code = ?, detail = ?, looked_at = ?`, boundText(answer.Code, 64), boundText(answer.Detail, 400),
		mailNightStamp(mailRemoteNow()))
}

// ----- one store -----

// mailRemotePlace is an opened place, for one store.
type mailRemotePlace struct {
	p           *Panel
	destination remoteDestination
	passphrase  string
	server      string
	conn        remotebackup.PartStore
	store       *mailRemoteStore
	locks       *mailRemoteLocks
}

func (m *mailRemotePlace) close() { _ = m.conn.Close() }

func mailRemoteFailure(code, detail string) *remoteFailure {
	return &remoteFailure{class: mailRemoteClass(code), code: code, detail: detail}
}

func (p *Panel) openMailRemotePlace(ctx context.Context, s *mailRemoteStore) (*mailRemotePlace, error) {
	d, err := p.loadRemoteDestination(ctx, s.DestinationID)
	if err != nil {
		return nil, err
	}
	tag, id, err := p.mailRemoteServer(ctx)
	if err != nil {
		return nil, err
	}
	place := &mailRemotePlace{p: p, destination: d, server: tag + "-" + id, store: s, locks: &mailRemoteLocks{p: p, store: s.ID, names: strings.Fields(s.Locks)}}
	if place.conn, place.passphrase, err = place.open(ctx); err != nil {
		return nil, err
	}
	// Nothing works on this store now, so the locks this server noted are
	// those of runs that ended without taking them back.
	if err := place.unlock(ctx); err != nil {
		place.close()
		return nil, err
	}
	return place, nil
}

func (m *mailRemotePlace) open(ctx context.Context) (remotebackup.PartStore, string, error) {
	conn, passphrase, err := m.p.openDestination(ctx, m.destination)
	if err != nil {
		return nil, "", err
	}
	part, ok := conn.(remotebackup.PartStore)
	if !ok {
		_ = conn.Close()
		return nil, "", &remotebackup.Error{Kind: remotebackup.KindConfig, Op: "settings", Message: "this kind of destination cannot hold copies of mail"}
	}
	return part, passphrase, nil
}

func (m *mailRemotePlace) unlock(ctx context.Context) error {
	return enginebridge.Unlock(ctx, m.conn, m.store.Folder, m.locks.all(), m.locks.Gone)
}

// find says which store lies in the folder: the known one, none, or one this
// server has not written down (adopt). Everything else is a person's decision.
func (m *mailRemotePlace) find(ctx context.Context) (there, adopt bool, err error) {
	found, err := enginebridge.Look(ctx, m.conn, m.store.Folder)
	switch {
	case err != nil:
		return false, false, err
	case found.Other, m.store.Identity != "" && found.Identity != "" && found.Identity != m.store.Identity:
		return false, false, mailRemoteFailure(transport.MailEngineCodeStoreOther, "the folder "+m.store.Folder+" holds another store than the one this server made")
	case m.store.Identity != "" && found.Identity == "":
		return false, false, mailRemoteFailure(transport.MailEngineCodeStoreMissing, "the store this server made is no longer in the folder "+m.store.Folder)
	}
	return found.Identity != "", found.Identity != "" && m.store.Identity == "", nil
}

func (m *mailRemotePlace) remember(ctx context.Context) error {
	found, err := enginebridge.Look(ctx, m.conn, m.store.Folder)
	if err != nil {
		return err
	}
	if found.Identity == "" {
		return mailRemoteFailure(transport.MailEngineCodeStoreMissing, "the new store is not in the folder "+m.store.Folder)
	}
	m.store.Identity = found.Identity
	if !m.p.writeMailRemoteStore(ctx, m.store.ID, `identity = ?`, found.Identity) {
		return errors.New("the new store could not be written down")
	}
	return nil
}

// mailRemoteUsable: the place may still hold this domain's mail. After a
// subscription went to another owner, the earlier owner's place may not.
func (p *Panel) mailRemoteUsable(ctx context.Context, s mailRemoteStore) error {
	d, err := p.loadRemoteDestination(ctx, s.DestinationID)
	if err != nil {
		return err
	}
	site, err := p.loadRemoteDomain(ctx, s.DomainID)
	if err != nil {
		return err
	}
	plans, err := p.mailRemotePlans(ctx, `enabled = 1 AND destination_id = ? AND (domain_id IS NULL OR domain_id = ?)`, s.DestinationID, s.DomainID)
	if err != nil {
		return err
	}
	for _, plan := range plans {
		if destinationUsableForSite(d, site, plan.DomainID == 0 || p.userIsAdministrator(ctx, plan.CreatedBy)) {
			return nil
		}
	}
	return mailRemoteFailure(mailRemoteCodeNotAvailable, "the remote place may no longer hold this domain's mail")
}

func (p *Panel) sendMailRemote(ctx context.Context, s mailRemoteStore) {
	p.endMailRemote(ctx, s, func() error {
		if err := p.mailRemoteUsable(ctx, s); err != nil {
			return err
		}
		place, err := p.openMailRemotePlace(ctx, &s)
		if err != nil {
			return err
		}
		defer place.close()
		there, adopt, err := place.find(ctx)
		if err != nil {
			return err
		}
		if !there {
			if _, err := place.run(ctx, transport.MailEngineRunRequest{Work: transport.MailEngineCreate}); err != nil {
				return err
			}
			if err := place.remember(ctx); err != nil {
				return err
			}
		}
		// Into a store that was found damaged nothing is added before the
		// same check finds it sound.
		if s.Code == transport.MailEngineCodeDamaged {
			if err := place.check(ctx); err != nil {
				return err
			}
		}
		sent, err := place.run(ctx, transport.MailEngineRunRequest{Work: transport.MailEngineSend, Adopt: adopt})
		if err != nil {
			return err
		}
		if adopt {
			if err := place.remember(ctx); err != nil {
				return err
			}
		}
		if !p.recordMailRemoteCopies(ctx, s.ID, sent.Copies) ||
			!p.writeMailRemoteStore(ctx, s.ID, `newest_at = ?, sent_at = ?, requested_at = ''`, sent.SentAt, mailNightStamp(mailRemoteNow())) {
			return errors.New("the sent copy could not be written down")
		}
		// The newest copy is proven to be there: old ones may go now.
		daily, weekly, err := p.mailRemoteKeeps(ctx, s)
		if err != nil {
			return err
		}
		kept, err := place.run(ctx, transport.MailEngineRunRequest{Work: transport.MailEngineKeep, Newest: sent.Sent, KeepDaily: daily, KeepWeekly: weekly})
		if err != nil {
			return err
		}
		p.recordMailRemoteCopies(ctx, s.ID, kept.Copies)
		return nil
	})
}

// mailRemoteKeeps: the domain's own numbers before those for every domain.
func (p *Panel) mailRemoteKeeps(ctx context.Context, s mailRemoteStore) (daily, weekly int, err error) {
	plans, err := p.mailRemotePlans(ctx, `enabled = 1 AND destination_id = ? AND (domain_id IS NULL OR domain_id = ?)`, s.DestinationID, s.DomainID)
	if err != nil {
		return 0, 0, err
	}
	if len(plans) == 0 {
		return remotebackup.MaxKeepDaily, remotebackup.MaxKeepWeekly, nil // turned off meanwhile: nothing goes
	}
	return plans[0].KeepDaily, plans[0].KeepWeekly, nil
}

func (m *mailRemotePlace) check(ctx context.Context) error {
	part := min(max(m.store.CheckPart, 0), transport.MailEngineCheckParts-1) + 1
	checked, err := m.run(ctx, transport.MailEngineRunRequest{Work: transport.MailEngineCheck, Part: part})
	if err != nil {
		return err
	}
	m.p.recordMailRemoteCopies(ctx, m.store.ID, checked.Copies)
	m.p.writeMailRemoteStore(ctx, m.store.ID, `checked_at = ?, check_part = ?`, mailNightStamp(mailRemoteNow()), part%transport.MailEngineCheckParts)
	return nil
}

func (p *Panel) checkMailRemote(ctx context.Context, s mailRemoteStore) {
	p.endMailRemote(ctx, s, func() error {
		if err := p.mailRemoteUsable(ctx, s); err != nil {
			return err
		}
		place, err := p.openMailRemotePlace(ctx, &s)
		if err != nil {
			return err
		}
		defer place.close()
		there, _, err := place.find(ctx)
		if err != nil {
			return err
		}
		if !there {
			return mailRemoteFailure(transport.MailEngineCodeStoreMissing, "there is no store in the folder "+s.Folder)
		}
		return place.check(ctx)
	})
}

// removeMailRemoteStore deletes the copies of one store at the place, after a
// person confirmed it.
func (p *Panel) removeMailRemoteStore(ctx context.Context, s mailRemoteStore) {
	setMailRemoteWork(func(w *mailRemoteDoing) { *w = mailRemoteDoing{Store: s.ID, Address: s.Address, Work: "remove"} })
	defer setMailRemoteWork(func(w *mailRemoteDoing) { *w = mailRemoteDoing{} })
	removed := false
	p.endMailRemote(ctx, s, func() error {
		ctx, cancel := context.WithTimeout(ctx, time.Hour)
		defer cancel()
		place, err := p.openMailRemotePlace(ctx, &s)
		if err != nil {
			return err
		}
		defer place.close()
		// What is no longer this server's store is not deleted.
		if _, _, err := place.find(ctx); err != nil {
			if failure := classifyRemoteError(err); failure.code != transport.MailEngineCodeStoreMissing {
				return err
			}
		}
		if err := enginebridge.Remove(ctx, place.conn, s.Folder); err != nil {
			return err
		}
		if _, err := p.db.GetDB().ExecContext(context.WithoutCancel(ctx), `DELETE FROM mail_remote_stores WHERE id = ?`, s.ID); err != nil {
			return err
		}
		removed = true
		return nil
	})
	if removed {
		p.auditBackupSystem(ctx, "mail.remote.removed", s.DomainID)
	}
}

var mailRemoteWaits = []time.Duration{10 * time.Minute, 30 * time.Minute, time.Hour, 3 * time.Hour, 6 * time.Hour}

// endMailRemote runs the work and writes how it ended.
func (p *Panel) endMailRemote(ctx context.Context, s mailRemoteStore, work func() error) {
	err := work()
	now := mailRemoteNow()
	write, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	if err == nil {
		p.writeMailRemoteStore(write, s.ID, `code = '', detail = '', tries = 0, tried_at = ?, next_try_at = '', requested_at = ''`, mailNightStamp(now))
		return
	}
	f := mailRemoteFailureOf(err)
	log.Printf("[mail-remote] store #%d: %s: %s", s.ID, f.code, f.detail)
	wait, tries := mailRemoteWaits[min(s.Tries, len(mailRemoteWaits)-1)], s.Tries+1
	if f.code == transport.MailEngineCodeTimeLimit {
		// Its turn was over, nothing more: the others go first, then it goes on.
		wait, tries = 0, s.Tries
	}
	p.writeMailRemoteStore(write, s.ID, `code = ?, detail = ?, tries = ?, tried_at = ?, next_try_at = ?, requested_at = ''`,
		boundText(f.code, 64), boundText(f.detail, 400), tries, mailNightStamp(now), mailNightStamp(now.Add(wait)))
	if s.Code != f.code && f.code != transport.MailEngineCodeTimeLimit {
		p.auditBackupSystem(write, "mail.remote.failed:"+f.code, s.DomainID)
	}
}

func mailRemoteFailureOf(err error) *remoteFailure {
	var f *remoteFailure
	var known *remotebackup.Error
	switch {
	case errors.As(err, &f):
		return f
	case errors.Is(err, context.Canceled):
		return mailRemoteFailure(transport.MailEngineCodeStopped, "stopped")
	case errors.As(err, &known), errors.Is(err, context.DeadlineExceeded):
		return classifyRemoteError(err)
	case errors.Is(err, sql.ErrNoRows):
		return mailRemoteFailure(mailRemoteCodeNotAvailable, "the remote place or the domain is gone")
	}
	return mailRemoteFailure(transport.MailEngineCodeFailed, err.Error())
}

func (p *Panel) recordMailRemoteCopies(ctx context.Context, store int64, copies []transport.MailEngineCopy) bool {
	tx, err := p.db.GetDB().BeginTx(ctx, nil)
	if err != nil {
		log.Printf("[mail-remote] copies of store #%d: %v", store, err)
		return false
	}
	defer func() { _ = tx.Rollback() }()
	write := func(query string, args ...any) {
		if err == nil {
			_, err = tx.ExecContext(ctx, query, args...)
		}
	}
	// A store somebody else also writes to can list any number of them.
	copies = copies[:min(len(copies), mailRemoteCopiesMost)]
	newest, oldest, bytes := "", "", int64(0)
	write(`DELETE FROM mail_remote_copies WHERE store_id = ?`, store)
	for _, one := range copies {
		write(`INSERT INTO mail_remote_copies (store_id, copy_id, at, kind, files, bytes) VALUES (?, ?, ?, ?, ?, ?)`, store, one.ID, one.At, one.Kind, one.Files, one.Bytes)
		if one.At > newest {
			newest, bytes = one.At, one.Bytes
		}
		if oldest == "" || one.At < oldest {
			oldest = one.At
		}
	}
	write(`UPDATE mail_remote_stores SET copies = ?, newest_at = ?, oldest_at = ?, bytes = ?, updated_at = datetime('now') WHERE id = ?`, len(copies), newest, oldest, bytes, store)
	if err == nil {
		err = tx.Commit()
	}
	if err != nil {
		log.Printf("[mail-remote] copies of store #%d: %v", store, err)
	}
	return err == nil
}

// ----- reasons -----

// mailRemoteClass is the class (D-024) of a reason, whether the place, the
// program or the Panel gave it.
func mailRemoteClass(code string) string {
	switch code {
	case "REMOTE_CREDENTIALS", "REMOTE_PERMISSION", "REMOTE_NOT_FOUND", "REMOTE_HOST_KEY", "REMOTE_FULL", "SERVER_CLOCK", "REMOTE_SETTINGS",
		"REMOTE_DESTINATION_NOT_ALLOWED", errCodeRemoteAddressUnchecked, mailRemoteCodeNotAvailable, mailRemoteCodeNoNight:
		return transport.MailNightClassPrerequisite
	case "REMOTE_UNREACHABLE", "REMOTE_TIMED_OUT", mailRemoteCodeWaiting:
		return transport.MailNightClassUnknown
	case "REMOTE_INTEGRITY":
		return transport.MailNightClassFailed
	}
	return transport.MailEngineClassOf(code)
}

// mailRemoteWho says who acts: nobody (it goes on by itself), the owner of
// the place, whoever manages the domain's mail, or the administrator.
func mailRemoteWho(code string, serverWide bool) string {
	switch code {
	case "", transport.MailEngineCodeTimeLimit, transport.MailEngineCodeInterrupted, transport.MailEngineCodeStopped, transport.MailEngineCodeBusy,
		transport.MailEngineCodeNoCopy, transport.MailEngineCodeCopyChanged, mailRemoteCodeWaiting, "REMOTE_TIMED_OUT":
		return "nobody"
	case "REMOTE_CREDENTIALS", "REMOTE_PERMISSION", "REMOTE_NOT_FOUND", "REMOTE_HOST_KEY", "REMOTE_FULL", "REMOTE_SETTINGS", "REMOTE_DESTINATION_NOT_ALLOWED",
		"REMOTE_UNREACHABLE", "REMOTE_INTEGRITY", transport.MailEngineCodePassphrase, transport.MailEngineCodeLocked:
		if !serverWide {
			return "place_owner"
		}
	case transport.MailEngineCodeStoreMissing, transport.MailEngineCodeStoreOther, transport.MailEngineCodeDamaged, transport.MailEngineCodeOtherMailbox,
		transport.MailEngineCodeNotNewest, mailRemoteCodeNotAvailable:
		return "mail_manager"
	}
	return "administrator"
}

// mailRemoteMayRenew: "Start a new store beside it" is offered.
func mailRemoteMayRenew(code string) bool {
	return slices.Contains([]string{transport.MailEngineCodeStoreMissing, transport.MailEngineCodeStoreOther, transport.MailEngineCodeDamaged,
		transport.MailEngineCodeOtherMailbox, transport.MailEngineCodePassphrase, transport.MailEngineCodeNotNewest}, code)
}
