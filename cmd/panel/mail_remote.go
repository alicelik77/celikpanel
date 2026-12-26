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
// One goroutine sends, checks and removes, one store at a time. The turn goes
// to the customer who was served longest ago, so that neither a large customer
// nor a slow place holds up the others for days. What the Panel itself does at
// a place has a time limit, as the program's runs have. Where it is is kept in
// the database; what a restart cut off is done again and goes on from what is
// stored.
//
// Rules that hold whatever happens:
//   - A store that is known but missing, another one, or not opened by the
//     passphrase is never replaced by itself. A person decides, by "Start a
//     new store beside it"; the old one stays.
//   - Old copies are taken away only after the newest was sent and listed in
//     the same run, the store was found sound (the Agent does both), and
//     every copy there was sent by this server. A copy it does not know comes
//     from another machine with the same number, a cloned one: nothing is
//     deleted then, sending goes on, and a person says who goes on there.
//   - When the connection broke while something was sent or taken away, the
//     mailbox counts as current only after the program checked the store.
//   - Only locks this server put there itself are taken back.
//   - A store whose settings file is empty opens for nobody. It is deleted, as
//     every store, only when a person confirmed it.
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

	mailRemoteInstallEach = 24 * time.Hour
	mailRemoteCheckTurns  = 20 // one turn of so many goes to a check that is due
	mailRemoteHalfFiles   = 24 * time.Hour

	mailRemoteCopiesMost = transport.MailEngineKnownMost // written down for one store

	mailRemoteCodeNotAvailable = "DESTINATION_NOT_AVAILABLE"
	mailRemoteCodeNoNight      = "remote_no_new_night"
	mailRemoteCodeWaiting      = "remote_waiting"
	mailRemoteCodeUnchecked    = "remote_unchecked"
	mailRemoteCodeStoreEmpty   = "remote_store_empty"

	// mailRemoteProven ends broken_at once the store was checked after the
	// connection broke; until then what was sent there is not proven.
	mailRemoteProven = " checked"
)

// Seams for tests.
var (
	mailRemoteTick       = time.Minute
	mailRemotePoll       = time.Second
	mailRemoteLost       = 2 * time.Minute
	mailRemoteStepMost   = 15 * time.Minute // for one step of the Panel's own at a place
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
	NightAt       string // the night sent last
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
	BrokenAt      string // when an upload may have broken off; mailRemoteProven after it once that was checked
	Foreign       int    // copies there that this server did not send
	SharedWith    string // another place whose entry leads to the same store
	PlaceOwner    int64  // 0: a place of the server
}

// fresh: night, the newest nightly copy, is not the one sent last. A copy with
// a date ahead of the clock does not count as the newest.
func (s mailRemoteStore) fresh(night string) bool { return night != "" && night != s.NightAt }

// unproven: the connection broke while something was sent there or taken
// away, or the panel ended meanwhile, and the store was not checked since.
func (s mailRemoteStore) unproven() bool {
	return s.BrokenAt != "" && !strings.HasSuffix(s.BrokenAt, mailRemoteProven)
}

// reason is why the last run did not do its work, or what keeps old copies
// from being taken away although everything else goes on.
func (s mailRemoteStore) reason() string {
	switch {
	case s.Code != "":
		return s.Code
	case s.unproven() && s.Copies > 0:
		return mailRemoteCodeUnchecked
	case s.Foreign > 0:
		return transport.MailEngineCodeForeign
	case s.NightAt != "" && s.NewestAt > s.NightAt:
		return transport.MailEngineCodeNotNewest
	}
	return ""
}

// onlyEntry: deleting it takes the row away and nothing at the place, because
// another entry or another server uses the same store.
func (s mailRemoteStore) onlyEntry() bool { return s.SharedWith != "" || s.Foreign > 0 }

// mayEmpty: it is still sent there, but its settings file is empty, so a
// person may have it deleted and begun again. mayRenew: a new store beside it.
func (s mailRemoteStore) mayEmpty() bool {
	return s.reason() == mailRemoteCodeStoreEmpty && !s.onlyEntry()
}
func (s mailRemoteStore) mayRenew() bool {
	return mailRemoteMayRenew(s.reason()) || s.reason() == mailRemoteCodeStoreEmpty && s.onlyEntry()
}

const mailRemoteStoreColumns = `s.id, s.destination_id, s.account_id, s.account_created_at, s.address, s.domain_id, s.domain, s.folder, s.identity, s.retired,
	s.locks, s.copies, s.newest_at, s.oldest_at, s.bytes, s.sent_at, s.checked_at, s.check_part, s.code, s.detail, s.tries, s.tried_at, s.next_try_at,
	s.requested_at, s.removing, s.created_at, s.night_at, s.broken_at,
	(SELECT COUNT(*) FROM mail_remote_copies f WHERE f.store_id = s.id AND f.own = 0),
	COALESCE((SELECT o.name FROM mail_remote_stores e JOIN remote_backup_destinations o ON o.id = e.destination_id
		WHERE s.identity <> '' AND e.identity = s.identity AND e.id <> s.id ORDER BY e.id LIMIT 1), ''),
	COALESCE((SELECT owner_user_id FROM remote_backup_destinations o WHERE o.id = s.destination_id), 0)`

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
			&s.NextTryAt, &s.RequestedAt, &s.Removing, &s.CreatedAt, &s.NightAt, &s.BrokenAt, &s.Foreign, &s.SharedWith, &s.PlaceOwner); err != nil {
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
	WantedAt string
	// InstallTriedAt is when an installation that failed was begun last.
	InstallTriedAt string
	Program        string
	InstalledOnce  bool
	Version        string
	Code           string
	Detail         string
	LookedAt       string
	Runs           string
}

func (p *Panel) readMailRemoteEngine(ctx context.Context) (mailRemoteEngine, error) {
	var e mailRemoteEngine
	err := p.db.GetDB().QueryRowContext(ctx, `SELECT wanted_at, install_tried_at, program, installed_once, version, code, detail, looked_at, runs FROM mail_remote_engine WHERE id = 1`).
		Scan(&e.WantedAt, &e.InstallTriedAt, &e.Program, &e.InstalledOnce, &e.Version, &e.Code, &e.Detail, &e.LookedAt, &e.Runs)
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
	// SilentSince: the place does not answer since then; the work waits for it.
	SilentSince string
	stop        context.CancelFunc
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

// mailRemoteTurn is one thing the worker could do now.
type mailRemoteTurn struct {
	store    mailRemoteStore
	customer int64
	// first: a person asked for it, or for its deletion; it goes before the
	// other mailboxes of the same customer, never before another customer.
	first bool
	check bool
	work  func(context.Context, mailRemoteStore)
}

// mailRemoteServed orders two customers whose last turns fell into the same
// second. checks counts the turns since the last check.
var mailRemoteServed = struct {
	order  map[int64]int
	turns  int
	checks int
}{order: map[int64]int{}}

// mailRemoteCustomers names the customer of every domain; the administrator's
// own domains count as one, 0. served is when each had its last turn.
func (p *Panel) mailRemoteCustomers(ctx context.Context, now time.Time) (of func(mailRemoteStore) int64, served map[int64]string, err error) {
	rows, err := p.db.GetDB().QueryContext(ctx, `SELECT d.id, CASE WHEN u.role = ? THEN 0 ELSE u.id END
		FROM domains d JOIN subscriptions s ON s.id = d.subscription_id JOIN users u ON u.id = s.owner_id`, roleAdmin)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	customers := map[int]int64{}
	for rows.Next() {
		var domain int
		var customer int64
		if err := rows.Scan(&domain, &customer); err != nil {
			return nil, nil, err
		}
		customers[domain] = customer
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return nil, nil, err
	}
	of = func(s mailRemoteStore) int64 {
		if customer, there := customers[s.DomainID]; there {
			return customer
		}
		return s.PlaceOwner // the domain is gone, its copies are being removed
	}
	all, err := p.mailRemoteStores(ctx, ``)
	if err != nil {
		return nil, nil, err
	}
	served = map[int64]string{}
	for _, s := range all {
		if at := mailRemoteTriedAt(s, now); at > served[of(s)] {
			served[of(s)] = at
		}
	}
	return of, served, nil
}

// mailRemoteTriedAt: a turn that lies ahead of a clock that was set back says
// nothing about who waited longest.
func mailRemoteTriedAt(s mailRemoteStore, now time.Time) string {
	if s.TriedAt > mailNightStamp(now) {
		return ""
	}
	return s.TriedAt
}

// mailRemoteTurns lists what could be done now, whose turn it is first: the
// customer served longest ago, and of that customer what a person asked for,
// then the mailbox that waited longest.
func (p *Panel) mailRemoteTurns(ctx context.Context, now time.Time) ([]mailRemoteTurn, error) {
	of, served, err := p.mailRemoteCustomers(ctx, now)
	if err != nil {
		return nil, err
	}
	var turns []mailRemoteTurn
	removing, err := p.mailRemoteStores(ctx, `WHERE s.removing = 1`)
	if err != nil {
		return nil, err
	}
	for _, s := range removing {
		if mailRemoteDue(s.NextTryAt, now) {
			turns = append(turns, mailRemoteTurn{store: s, customer: of(s), first: true, work: p.removeMailRemoteStore})
		}
	}
	waiting, err := p.mailRemoteStores(ctx, `JOIN `+mailRemoteLiving+` WHERE `+mailRemoteCovered+` AND s.removing = 0
		AND s.domain_id NOT IN (SELECT domain_id FROM domain_deletion_operations)`)
	if err != nil {
		return nil, err
	}
	nights, err := p.mailRemoteNights(ctx)
	if err != nil {
		return nil, err
	}
	for _, s := range waiting {
		asked := s.RequestedAt != ""
		if !asked && !mailRemoteDue(s.NextTryAt, now) {
			continue
		}
		// Asked for, and its turn did not begin since: one that a restart cut
		// off waits as the others do.
		turn := mailRemoteTurn{store: s, customer: of(s), first: asked && mailRemoteTriedAt(s, now) <= s.RequestedAt}
		fresh := s.fresh(nights[s.AccountID])
		if fresh && (asked || s.Code != "" || mailRemoteSince(s.SentAt, now, mailRemoteDay)) {
			turn.work = p.sendMailRemote
			turns = append(turns, turn)
		}
		if s.SentAt != "" && (mailRemoteSince(cmp.Or(s.CheckedAt, s.CreatedAt), now, mailRemoteCheckEach) || s.unproven() || !fresh && (asked || s.Code != "")) {
			turn.check, turn.work = true, p.checkMailRemote
			turns = append(turns, turn)
		}
	}
	slices.SortStableFunc(turns, func(a, b mailRemoteTurn) int {
		first := func(turn mailRemoteTurn) int {
			if turn.first {
				return 0
			}
			return 1
		}
		return cmp.Or(cmp.Compare(served[a.customer], served[b.customer]), cmp.Compare(mailRemoteServed.order[a.customer], mailRemoteServed.order[b.customer]),
			cmp.Compare(a.customer, b.customer), first(a)-first(b), cmp.Compare(mailRemoteTriedAt(a.store, now), mailRemoteTriedAt(b.store, now)), cmp.Compare(a.store.ID, b.store.ID))
	})
	return turns, nil
}

// mailRemoteStep does one thing and answers whether to look for the next.
func (p *Panel) mailRemoteStep(ctx context.Context) bool {
	now := mailRemoteNow()
	engine, err := p.readMailRemoteEngine(ctx)
	if err != nil {
		log.Printf("[mail-remote] read: %v", err)
		return false
	}
	plans, err := p.mailRemotePlans(ctx, `enabled = 1`)
	if err != nil {
		log.Printf("[mail-remote] read: %v", err)
		return false
	}
	// An installation that failed is begun again by itself once a day.
	failed := engine.Version == "" && !engine.InstalledOnce && slices.Contains([]string{transport.MailEngineCodeInstall, transport.MailEngineCodeNoPackage}, engine.Code)
	if engine.WantedAt != "" || failed && len(plans) > 0 && mailRemoteSince(engine.InstallTriedAt, now, mailRemoteInstallEach) {
		return p.installMailEngine(ctx)
	}
	if len(plans) > 0 {
		if err := p.makeMailRemoteStores(ctx); err != nil {
			log.Printf("[mail-remote] stores: %v", err)
		}
	}
	turns, err := p.mailRemoteTurns(ctx, now)
	if err != nil {
		log.Printf("[mail-remote] read: %v", err)
		return false
	}
	// A check waits for what is new, but not for ever.
	order := func(check bool) (some []mailRemoteTurn) {
		for _, turn := range turns {
			if turn.check == check {
				some = append(some, turn)
			}
		}
		return some
	}
	news, checks := order(false), order(true)
	if mailRemoteServed.checks+1 >= mailRemoteCheckTurns {
		turns = append(checks, news...)
	} else {
		turns = append(news, checks...)
	}
	looked, ready := false, false
	for _, turn := range turns {
		if !turn.store.Removing {
			if !looked {
				looked, ready = true, p.lookAtMailEngine(ctx)
			}
			if !ready {
				continue
			}
		}
		if !holdMailRemoteStore(turn.store.ID) {
			continue // a copy is being fetched from there
		}
		p.takeMailRemoteTurn(ctx, turn)
		return true
	}
	// Nothing to do: whether the program is still there is looked at now and
	// then, so that its removal is seen before the next night.
	if !looked && len(plans) > 0 && mailRemoteSince(engine.LookedAt, now, mailRemoteLookEach) {
		p.lookAtMailEngine(ctx)
	}
	return false
}

func (p *Panel) takeMailRemoteTurn(ctx context.Context, turn mailRemoteTurn) {
	defer freeMailRemoteStore(turn.store.ID)
	mailRemoteServed.turns++
	mailRemoteServed.order[turn.customer] = mailRemoteServed.turns
	if mailRemoteServed.checks++; turn.check {
		mailRemoteServed.checks = 0
	}
	// That it had its turn is written down before it begins: one that hangs
	// until the panel is restarted does not come first again.
	p.writeMailRemoteStore(ctx, turn.store.ID, `tried_at = ?`, mailNightStamp(mailRemoteNow()))
	run, stop := context.WithCancel(ctx)
	defer stop()
	setMailRemoteWork(func(w *mailRemoteDoing) {
		*w = mailRemoteDoing{Store: turn.store.ID, Address: turn.store.Address, stop: stop}
		if turn.store.Removing {
			w.Work, w.stop = "remove", nil
		}
	})
	defer setMailRemoteWork(func(w *mailRemoteDoing) { *w = mailRemoteDoing{} })
	turn.work(run, turn.store)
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
	begun := time.Now()
	p.writeMailRemoteEngine(ctx, `install_tried_at = ?`, mailNightStamp(mailRemoteNow()))
	if err := mailRemoteAgent(p, ctx, "install", &transport.MailEngineInstallRequest{ExpectedBuildCommit: strings.TrimSpace(buildCommit)}, &answer); err != nil {
		log.Printf("[mail-remote] installing the backup program: %v", err)
		if time.Since(begun) < time.Minute {
			return false // the server's own service is not there; asked again at the next turn
		}
		// It took its time and gave no answer: whether the program is there is
		// seen at the next look.
		answer = transport.MailBackAnswer{Code: transport.MailEngineCodeInstall, Detail: "the server's own service did not say how it ended"}
	}
	if answer.Accepted {
		p.auditBackupSystem(ctx, "mail.remote.engine:installed", 0)
		return p.writeMailRemoteEngine(ctx, `wanted_at = '', install_tried_at = '', installed_once = 1, code = '', detail = '', looked_at = ''`)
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
	// lost: a run's connection broke. conn was opened before that and is most
	// likely dead too, so it is replaced before it is used again.
	lost  bool
	store *mailRemoteStore
	locks *mailRemoteLocks
}

// close does not wait: a place that hangs may not hold the worker.
func (m *mailRemotePlace) close() { go m.conn.Close() }

// renew opens the connection anew after a run lost its own. A place that is
// really gone is said here as it was before.
func (m *mailRemotePlace) renew(ctx context.Context) error {
	if !m.lost {
		return nil
	}
	conn, _, err := m.open(ctx)
	if err != nil {
		return err
	}
	m.close()
	m.conn, m.lost = conn, false
	return nil
}

// within bounds one step at a place that no run of the program bounds. That a
// place moves nothing at all is noticed earlier (remotebackup).
func within(ctx context.Context, step func(context.Context) error) error {
	short, cancel := context.WithTimeout(ctx, mailRemoteStepMost)
	defer cancel()
	err := step(short)
	if err != nil && short.Err() != nil && ctx.Err() == nil {
		return &remoteFailure{class: remoteFailureUnknown, code: "REMOTE_TIMED_OUT", detail: "the remote place did not finish a few small requests in " + mailRemoteStepMost.String()}
	}
	return err
}

// within, with the page saying so when the place does not answer meanwhile.
func (m *mailRemotePlace) within(ctx context.Context, step func(context.Context) error) error {
	begun := time.Now()
	defer m.watch(ctx, func() time.Time { return begun })()
	return within(ctx, func(ctx context.Context) error {
		if err := m.renew(ctx); err != nil {
			return err
		}
		return step(ctx)
	})
}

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
	place := &mailRemotePlace{p: p, destination: d, server: tag + "-" + id, store: s, locks: p.mailRemoteLocksOf(s)}
	if err := place.within(ctx, func(ctx context.Context) (err error) {
		place.conn, place.passphrase, err = place.open(ctx)
		return err
	}); err != nil {
		return nil, err
	}
	// Nothing works on this store now, so the locks this server noted are
	// those of runs that ended without taking them back.
	if err := place.within(ctx, place.unlock); err != nil {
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

// unlock takes this server's own locks back: those of runs that ended without
// doing it, and those the place brought back. The caller holds the store and
// no run of it goes on, so all of them are dead. Every other lock stays.
func (m *mailRemotePlace) unlock(ctx context.Context) error {
	if err := enginebridge.Unlock(ctx, m.conn, m.store.Folder, m.locks.all(), m.locks.Gone); err != nil || !m.locks.anyTaken() {
		return err
	}
	there, err := enginebridge.LocksThere(ctx, m.conn, m.store.Folder)
	if err != nil {
		return err
	}
	return enginebridge.Unlock(ctx, m.conn, m.store.Folder, m.locks.back(there), m.locks.Gone)
}

func (m *mailRemotePlace) look(ctx context.Context) (found enginebridge.Found, err error) {
	err = m.within(ctx, func(ctx context.Context) (err error) {
		found, err = enginebridge.Look(ctx, m.conn, m.store.Folder)
		return err
	})
	return found, err
}

// find says which store lies in the folder: the known one, none, or one this
// server has not written down (adopt). Everything else is a person's decision.
func (m *mailRemotePlace) find(ctx context.Context) (there, adopt bool, err error) {
	found, err := m.look(ctx)
	switch {
	case err != nil:
		return false, false, err
	case found.Empty:
		return false, false, mailRemoteFailure(mailRemoteCodeStoreEmpty, "the file "+m.store.Folder+"/config is empty; without it nothing opens the store")
	case found.Other, m.store.Identity != "" && found.Identity != "" && found.Identity != m.store.Identity:
		return false, false, mailRemoteFailure(transport.MailEngineCodeStoreOther, "the folder "+m.store.Folder+" holds another store than the one this server made")
	case m.store.Identity != "" && found.Identity == "":
		return false, false, mailRemoteFailure(transport.MailEngineCodeStoreMissing, "the store this server made is no longer in the folder "+m.store.Folder)
	}
	return found.Identity != "", found.Identity != "" && m.store.Identity == "", nil
}

func (m *mailRemotePlace) remember(ctx context.Context) error {
	found, err := m.look(ctx)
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
			if err := place.prove(ctx, ""); err != nil {
				return err
			}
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
		// What the store lists beside what this server sent before, sends now or
		// still has here as a night can come from another machine. That holds
		// for a store it finds without knowing of it, too.
		known, err := p.knownMailRemoteCopies(ctx, s.ID)
		if err != nil {
			return err
		}
		known[sent.Sent] = true
		own := func(one transport.MailEngineCopy) bool { return known[one.ID] || one.Here }
		unwritten := errors.New("the sent copy could not be written down")
		if !p.recordMailRemoteCopies(ctx, s.ID, sent.Copies, own) {
			return unwritten
		}
		if err := place.prove(ctx, sent.SentAt); err != nil {
			return err
		}
		if !p.writeMailRemoteStore(ctx, s.ID, `night_at = ?, sent_at = ?`, sent.SentAt, mailNightStamp(mailRemoteNow())) {
			return unwritten
		}
		place.clearHalfFiles(ctx)
		// The newest copy is proven to be there: old ones may go now, unless
		// not all of them are this server's, or one lies ahead of the clock.
		if slices.ContainsFunc(sent.Copies, func(one transport.MailEngineCopy) bool { return !own(one) || one.At > sent.SentAt }) {
			return nil
		}
		daily, weekly, err := p.mailRemoteKeeps(ctx, s)
		if err != nil {
			return err
		}
		ids := []string{}
		for _, one := range sent.Copies {
			ids = append(ids, one.ID)
		}
		kept, err := place.run(ctx, transport.MailEngineRunRequest{Work: transport.MailEngineKeep, Newest: sent.Sent, Known: ids[:min(len(ids), mailRemoteCopiesMost)],
			KeepDaily: daily, KeepWeekly: weekly})
		if kept.Listed {
			p.recordMailRemoteCopies(ctx, s.ID, kept.Copies, func(one transport.MailEngineCopy) bool { return one.Here || slices.Contains(ids, one.ID) })
		}
		if failure := (*remoteFailure)(nil); errors.As(err, &failure) && failure.code == transport.MailEngineCodeForeign && kept.Listed {
			err = nil // the copy itself was sent; the list says the rest
		}
		if err != nil {
			return err
		}
		return place.prove(ctx, sent.SentAt)
	})
}

// knownMailRemoteCopies are the copies in a store that this server sent, or
// that a person said are its own; also through another entry of the same
// storage.
func (p *Panel) knownMailRemoteCopies(ctx context.Context, store int64) (map[string]bool, error) {
	rows, err := p.db.GetDB().QueryContext(ctx, `SELECT copy_id FROM mail_remote_copies WHERE own = 1 AND store_id IN (SELECT o.id FROM mail_remote_stores s
		JOIN mail_remote_stores o ON o.id = s.id OR s.identity <> '' AND o.identity = s.identity WHERE s.id = ?)`, store)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	known := map[string]bool{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		known[id] = true
	}
	return known, rows.Err()
}

// clearHalfFiles removes what an upload that broke off left at the place, a
// day later. It is no reason to call a sent copy not sent.
func (m *mailRemotePlace) clearHalfFiles(ctx context.Context) {
	if m.store.BrokenAt == "" || !mailRemoteSince(strings.TrimSuffix(m.store.BrokenAt, mailRemoteProven), mailRemoteNow(), mailRemoteHalfFiles) {
		return
	}
	if err := m.within(ctx, func(ctx context.Context) error {
		return m.conn.RemovePartials(ctx, m.store.Folder, mailRemoteHalfFiles)
	}); err != nil {
		log.Printf("[mail-remote] half files of store #%d stay until its next turn: %s", m.store.ID, mailRemoteFailureOf(err).code)
		return
	}
	m.store.BrokenAt = ""
	m.p.writeMailRemoteStore(ctx, m.store.ID, `broken_at = ''`)
}

// mailRemoteKeeps: the larger number of each kind, when the administrator and
// the domain chose the same place.
func (p *Panel) mailRemoteKeeps(ctx context.Context, s mailRemoteStore) (daily, weekly int, err error) {
	plans, err := p.mailRemotePlans(ctx, `enabled = 1 AND destination_id = ? AND (domain_id IS NULL OR domain_id = ?)`, s.DestinationID, s.DomainID)
	if err != nil {
		return 0, 0, err
	}
	if len(plans) == 0 {
		return remotebackup.MaxKeepDaily, remotebackup.MaxKeepWeekly, nil // turned off meanwhile: nothing goes
	}
	for _, plan := range plans {
		daily, weekly = max(daily, plan.KeepDaily), max(weekly, plan.KeepWeekly)
	}
	return daily, weekly, nil
}

func (m *mailRemotePlace) check(ctx context.Context) error {
	part := min(max(m.store.CheckPart, 0), transport.MailEngineCheckParts-1) + 1
	if _, err := m.checked(ctx, part); err != nil {
		return err
	}
	m.p.writeMailRemoteStore(ctx, m.store.ID, `checked_at = ?, check_part = ?`, mailNightStamp(mailRemoteNow()), part%transport.MailEngineCheckParts)
	return nil
}

// checked has the program check the store; part 0 reads none of the mail.
func (m *mailRemotePlace) checked(ctx context.Context, part int) ([]transport.MailEngineCopy, error) {
	checked, err := m.run(ctx, transport.MailEngineRunRequest{Work: transport.MailEngineCheck, Part: part})
	if err != nil {
		return nil, err
	}
	known, err := m.p.knownMailRemoteCopies(ctx, m.store.ID)
	if err != nil {
		return nil, err
	}
	m.p.recordMailRemoteCopies(ctx, m.store.ID, checked.Copies, func(one transport.MailEngineCopy) bool { return known[one.ID] || one.Here })
	return checked.Copies, nil
}

// prove: when the connection broke since the store was found sound last, the
// program checks all of it anew, without reading the mail. Nothing sent
// counts as being there before that passed, and nothing is taken away. A place
// can also have lost a copy as a whole, which leaves a sound store: night is
// the copy that has to be there, or "".
func (m *mailRemotePlace) prove(ctx context.Context, night string) error {
	if !m.store.unproven() {
		return nil
	}
	if err := m.within(ctx, m.unlock); err != nil {
		return err
	}
	copies, err := m.checked(ctx, 0)
	if err != nil {
		return err
	}
	if night != "" && !slices.ContainsFunc(copies, func(one transport.MailEngineCopy) bool { return one.At == night }) {
		if !m.p.writeMailRemoteStore(ctx, m.store.ID, `night_at = ''`) {
			return errors.New("that a copy is gone could not be written down")
		}
		return mailRemoteFailure(mailRemoteCodeUnchecked, "the storage lost the newest copy when the connection broke; it is sent again")
	}
	proven := m.store.BrokenAt + mailRemoteProven
	if !m.p.writeMailRemoteStore(ctx, m.store.ID, `broken_at = ?`, proven) {
		return errors.New("that the store is sound could not be written down")
	}
	m.store.BrokenAt = proven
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
		if s.unproven() {
			if err := place.prove(ctx, s.NightAt); err != nil || s.Code != transport.MailEngineCodeDamaged {
				return err
			}
		}
		return place.check(ctx)
	})
}

// removeMailRemoteStore deletes the copies of one store at the place, after a
// person confirmed it. When another entry leads to the same store, or another
// server writes there, only the row goes; the window said so.
func (p *Panel) removeMailRemoteStore(ctx context.Context, s mailRemoteStore) {
	p.endMailRemote(ctx, s, func() error {
		ctx, cancel := context.WithTimeout(ctx, time.Hour)
		defer cancel()
		write := context.WithoutCancel(ctx)
		forget := func() error {
			_, err := p.db.GetDB().ExecContext(write, `DELETE FROM mail_remote_stores WHERE id = ?`, s.ID)
			return err
		}
		if s.onlyEntry() {
			if err := forget(); err != nil {
				return err
			}
			p.auditBackupSystem(write, "mail.remote.unlisted", s.DomainID)
			return nil
		}
		place, err := p.openMailRemotePlace(ctx, &s)
		if err != nil {
			return err
		}
		defer place.close()
		// What is no longer this server's store is not deleted, nor is one the
		// mailbox is still sent to, unless its settings file is still empty.
		_, _, err = place.find(ctx)
		code := ""
		if err != nil {
			code = classifyRemoteError(err).code
		}
		if code != mailRemoteCodeStoreEmpty && code != transport.MailEngineCodeStoreMissing {
			used, usedErr := p.mailRemoteStores(ctx, `JOIN `+mailRemoteLiving+` WHERE s.id = ? AND `+mailRemoteCovered, s.ID)
			if usedErr != nil {
				return usedErr
			}
			if len(used) > 0 && (err == nil || code == transport.MailEngineCodeStoreOther) {
				if !p.writeMailRemoteStore(ctx, s.ID, `removing = 0`) {
					return errors.New("that the deletion was stopped could not be written down")
				}
				p.auditBackupSystem(write, "mail.remote.remove:changed", s.DomainID)
				return nil
			}
			if err != nil {
				return err
			}
		}
		// Nor is one that holds what this server never sent: the page shows
		// it, and a person decides again.
		unknown, err := place.unknownCopies(ctx)
		if err != nil {
			return err
		}
		if len(unknown) > 0 {
			for _, id := range unknown {
				if _, err := p.db.GetDB().ExecContext(ctx, `INSERT INTO mail_remote_copies (store_id, copy_id, at, own) VALUES (?, ?, '', 0)
					ON CONFLICT(store_id, copy_id) DO UPDATE SET own = 0`, s.ID, id); err != nil {
					return err
				}
			}
			if !p.writeMailRemoteStore(ctx, s.ID, `removing = 0`) {
				return errors.New("that the deletion was stopped could not be written down")
			}
			p.auditBackupSystem(write, "mail.remote.remove:foreign", s.DomainID)
			return nil
		}
		if err := enginebridge.Remove(ctx, place.conn, s.Folder); err != nil {
			return err
		}
		p.auditBackupSystem(write, "mail.remote.removed", s.DomainID)
		return forget()
	})
}

// unknownCopies names what lies in the store and was not sent from here.
func (m *mailRemotePlace) unknownCopies(ctx context.Context) ([]string, error) {
	known, err := m.p.knownMailRemoteCopies(ctx, m.store.ID)
	if err != nil {
		return nil, err
	}
	var there []string
	if err := m.within(ctx, func(ctx context.Context) (err error) {
		there, err = enginebridge.Copies(ctx, m.conn, m.store.Folder)
		return err
	}); err != nil {
		return nil, err
	}
	unknown := slices.DeleteFunc(there, func(id string) bool { return known[id] })
	return unknown[:min(len(unknown), mailRemoteCopiesMost)], nil
}

var mailRemoteWaits = []time.Duration{10 * time.Minute, 30 * time.Minute, time.Hour, 3 * time.Hour, 6 * time.Hour}

// endMailRemote runs the work and writes how it ended.
func (p *Panel) endMailRemote(ctx context.Context, s mailRemoteStore, work func() error) {
	err := work()
	now := mailRemoteNow()
	write, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	// A press of "Send now" that came while this went on, for a night that is
	// newer than what was sent, stays asked for.
	const answered = `requested_at = CASE WHEN requested_at <> ? AND EXISTS (SELECT 1 FROM mail_night_copies n
		WHERE n.account_id = mail_remote_stores.account_id AND n.copies > 0 AND n.newest_at NOT IN ('', night_at)) THEN requested_at ELSE '' END`
	if err == nil {
		p.writeMailRemoteStore(write, s.ID, `code = '', detail = '', tries = 0, tried_at = ?, next_try_at = '', `+answered, mailNightStamp(now), s.RequestedAt)
		return
	}
	f := mailRemoteFailureOf(err)
	// The detail is on the page only: the program's words can name a mailbox.
	log.Printf("[mail-remote] store #%d: %s", s.ID, f.code)
	wait, tries := mailRemoteWaits[min(s.Tries, len(mailRemoteWaits)-1)], s.Tries+1
	if f.code == transport.MailEngineCodeTimeLimit {
		// Its turn was over, nothing more: the others go first, then it goes on.
		wait, tries = 0, s.Tries
	}
	p.writeMailRemoteStore(write, s.ID, `code = ?, detail = ?, tries = ?, tried_at = ?, next_try_at = ?, `+answered,
		boundText(f.code, 64), boundText(f.detail, 400), tries, mailNightStamp(now), mailNightStamp(now.Add(wait)), s.RequestedAt)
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

// recordMailRemoteCopies writes down what the store holds; own says of a copy
// whether this server sent it.
func (p *Panel) recordMailRemoteCopies(ctx context.Context, store int64, copies []transport.MailEngineCopy, own func(transport.MailEngineCopy) bool) bool {
	tx, err := beginWriteTx(ctx, p.db.GetDB())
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
	// A store somebody else also writes to can list any number of them; this
	// server's own are written down first.
	copies = slices.Clone(copies)
	slices.SortStableFunc(copies, func(a, b transport.MailEngineCopy) int {
		switch {
		case own(a) == own(b):
			return 0
		case own(a):
			return -1
		}
		return 1
	})
	copies = copies[:min(len(copies), mailRemoteCopiesMost)]
	newest, oldest, bytes := "", "", int64(0)
	write(`DELETE FROM mail_remote_copies WHERE store_id = ?`, store)
	for _, one := range copies {
		write(`INSERT INTO mail_remote_copies (store_id, copy_id, at, kind, files, bytes, own) VALUES (?, ?, ?, ?, ?, ?, ?)`, store, one.ID, one.At, one.Kind, one.Files, one.Bytes, own(one))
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
	case "REMOTE_UNREACHABLE", "REMOTE_TIMED_OUT", mailRemoteCodeWaiting, mailRemoteCodeUnchecked:
		return transport.MailNightClassUnknown
	case "REMOTE_INTEGRITY", mailRemoteCodeStoreEmpty:
		return transport.MailNightClassFailed
	}
	return transport.MailEngineClassOf(code)
}

// mailRemoteWho says who acts: nobody (it goes on by itself), the owner of
// the place, whoever manages the domain's mail, or the administrator.
func mailRemoteWho(code string, serverWide bool) string {
	switch code {
	case "", transport.MailEngineCodeTimeLimit, transport.MailEngineCodeInterrupted, transport.MailEngineCodeStopped, transport.MailEngineCodeBusy,
		transport.MailEngineCodeNoCopy, transport.MailEngineCodeCopyChanged, mailRemoteCodeWaiting, mailRemoteCodeUnchecked, "REMOTE_TIMED_OUT":
		return "nobody"
	case "REMOTE_CREDENTIALS", "REMOTE_PERMISSION", "REMOTE_NOT_FOUND", "REMOTE_HOST_KEY", "REMOTE_FULL", "REMOTE_SETTINGS", "REMOTE_DESTINATION_NOT_ALLOWED",
		"REMOTE_UNREACHABLE", "REMOTE_INTEGRITY", transport.MailEngineCodePassphrase, transport.MailEngineCodeLocked:
		if !serverWide {
			return "place_owner"
		}
	case transport.MailEngineCodeStoreMissing, transport.MailEngineCodeStoreOther, transport.MailEngineCodeDamaged, transport.MailEngineCodeOtherMailbox,
		transport.MailEngineCodeNotNewest, transport.MailEngineCodeTooLarge, mailRemoteCodeNotAvailable, mailRemoteCodeStoreEmpty:
		return "mail_manager"
	}
	return "administrator"
}

// mailRemoteOnlyKeeping: with this reason the copies that were sent stand; what
// it holds up, once the newest one is there, is clearing the older ones.
func mailRemoteOnlyKeeping(code string) bool {
	return slices.Contains([]string{transport.MailEngineCodeLocked, "REMOTE_PERMISSION", "REMOTE_UNREACHABLE", "REMOTE_TIMED_OUT",
		transport.MailEngineCodeFailed, transport.MailEngineCodeMemory, transport.MailEngineCodeDisk, transport.MailEngineCodeBusy,
		transport.MailEngineCodeTimeLimit, transport.MailEngineCodeStopped, transport.MailEngineCodeInterrupted}, code)
}

// mailRemoteMayRenew: "Start a new store beside it" is offered.
func mailRemoteMayRenew(code string) bool {
	return slices.Contains([]string{transport.MailEngineCodeStoreMissing, transport.MailEngineCodeStoreOther, transport.MailEngineCodeDamaged,
		transport.MailEngineCodeOtherMailbox, transport.MailEngineCodePassphrase, transport.MailEngineCodeNotNewest, transport.MailEngineCodeForeign,
		transport.MailEngineCodeTooLarge}, code)
}
