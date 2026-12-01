package main

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"slices"
	"sync"
	"time"

	"github.com/alicelik/celikpanel/internal/panellisten"
	"github.com/alicelik/celikpanel/internal/transport"
)

// Port 1924 in CelikPanel's firewall (slice B1, 30 November 2026).
//
// Both tools' catalogue entries ask the firewall for TCP 1924
// (internal/core FirewallPorts), so an install or a removal of a tool opens
// or closes it with the sync those already make. A server that had a tool
// before this release gets ONE step after the panel's start:
//
//   - it waits at least dbToolsFirewallFirstWait (3 minutes) after the start,
//     so it runs after the update's completion and its Agent ledger check and
//     never extends the update's wait for the Agent;
//   - then it waits for a quiet server (no update just admitted, no panel or
//     Agent change, no host lock or package manager: the remote-database
//     pattern) and takes the background mutation lease;
//   - it reads the firewall's state (read only) and syncs once only when the
//     firewall is on, 1924 is not applied, a tool is installed, and the
//     applied port set equals the desired one WITHOUT 1924 - so the sync
//     changes exactly that one port and never re-applies over an owner's
//     change (fix round 1, point 4a); when anything else differs it changes
//     nothing and shows the dbtools_firewall line with "Open the port";
//   - at most ONCE per installation (point 4b): the panel_settings row
//     dbtools.firewall_opened (written like auth.signin_proof_since, only by
//     the real start's step, never by --check-startup-readiness) is claimed
//     before the sync and kept after a successful one, and written too when
//     the step first finds 1924 applied. From then on a missing 1924 is
//     never opened by itself (the owner may have closed it on purpose): the
//     line and its action remain. A row that cannot be written or read
//     means the port is not opened by itself. An older release does not
//     know the key and ignores it (it reads panel_settings by exact keys and
//     its own prefixes only);
//   - a sync that fails is a Problems now line with "Open the port" (the same
//     sync, from the administrator), and the row is taken back so the next
//     start may try once more; nothing else is retried by itself.
//
// With CelikPanel's firewall off nothing is touched: the tools card says
// where the tools open and what to let in. The provider's own firewall is
// checked from the person's browser (the card's check, dbtool_gate.go ping).
//
// Güvenlik duvarında 1924: araç kurulurken/kaldırılırken açılır/kapanır;
// daha önce aracı olan sunucuda başlangıçtan en az 3 dakika sonra, sunucu
// sakinken, duvar açıksa ve 1924 uygulanmamışsa bir kez eşitlenir.

var (
	dbToolsFirewallFirstWait = 3 * time.Minute
	// An attempt that could not run (a busy server, the Agent not answering)
	// is tried again after five minutes, as in alpha.153; 12 attempts make
	// the step's hour. Slice C1 had made it one minute; fix round 1 after the
	// first review (point 7) went back: an attempt past the quiet check holds
	// the panel's mutation lock (tryBackgroundServiceMutation) during an
	// Agent status read, the firewall read and the installed read, each
	// bounded only by its RPC time, and meanwhile an administrator's install
	// or removal is answered "another package operation is already in
	// progress" (beginServiceMutation's TryLock) and the changes that take
	// the lock (DNS, the Firewall page, a domain's deletion) wait. Five times
	// fewer attempts make that five times rarer.
	dbToolsFirewallRetry    = 5 * time.Minute
	dbToolsFirewallAttempts = 12
	dbToolsFirewallSleep    = time.Sleep
	dbToolsFirewallNow      = time.Now

	// dbToolsFirewallQuiet: no update just admitted, the Agent connected and
	// the server's mutation readiness ready (database_remote_start.go).
	dbToolsFirewallQuiet = func(p *Panel, ctx context.Context) bool { return databaseRemoteHostQuiet(p, ctx) }
	// dbToolsFirewallBegin takes the background mutation lease (no setup run,
	// no operation, no Agent job) or answers false.
	dbToolsFirewallBegin = func(p *Panel, ctx context.Context) (func(), bool) { return p.tryBackgroundServiceMutation(ctx) }
	// dbToolsFirewallStatus reads the firewall's state (read only).
	dbToolsFirewallStatus = func(p *Panel, ctx context.Context) (transport.FirewallStatusResponse, error) {
		var status transport.FirewallStatusResponse
		if p == nil || p.agentClient == nil {
			return status, errors.New("the agent is not connected")
		}
		readCtx, cancel := context.WithTimeout(ctx, agentRPCNetworkReadTimeout+10*time.Second)
		defer cancel()
		err := p.callAgentContext(readCtx, "Agent.FirewallStatus", &transport.Empty{}, &status)
		return status, err
	}
	// dbToolsFirewallSyncLocked is the existing sync under the lease the step
	// holds; dbToolsFirewallSync takes the lock itself (the administrator's
	// "Open the port").
	dbToolsFirewallSyncLocked = func(p *Panel, ctx context.Context) error { return p.syncFirewallLocked(ctx) }
	dbToolsFirewallSync       = func(p *Panel, ctx context.Context) error { return p.syncFirewall(ctx) }
	// dbToolsFirewallDesired is the port set CelikPanel's firewall should
	// hold (the same computation the sync makes).
	dbToolsFirewallDesired = func(p *Panel, ctx context.Context) (tcp, udp []int, err error) { return p.desiredFirewallPorts() }
)

// settingDBToolsFirewallOpened is the panel_settings row of point 4b: when
// the step let 1924 in by itself (or first found it applied). Once written,
// the step never opens 1924 by itself again.
const settingDBToolsFirewallOpened = "dbtools.firewall_opened"

// dbToolsFirewallOpenedBefore reads the row: (present, error).
var dbToolsFirewallOpenedBefore = func(p *Panel, ctx context.Context) (bool, error) {
	if p == nil || p.db == nil {
		return false, errors.New("the panel's database is not open")
	}
	var value string
	err := p.db.GetDB().QueryRowContext(ctx, `SELECT value FROM panel_settings WHERE key = ?`, settingDBToolsFirewallOpened).Scan(&value)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

// dbToolsFirewallRecordOpened writes the row once (INSERT OR IGNORE, like
// auth.signin_proof_since); claimed is true only when this call wrote it.
var dbToolsFirewallRecordOpened = func(p *Panel, ctx context.Context, at time.Time) (claimed bool, err error) {
	if p == nil || p.db == nil {
		return false, errors.New("the panel's database is not open")
	}
	result, err := p.db.GetDB().ExecContext(ctx,
		`INSERT OR IGNORE INTO panel_settings (key, value, updated_at) VALUES (?, ?, CURRENT_TIMESTAMP)`,
		settingDBToolsFirewallOpened, at.UTC().Format(time.RFC3339))
	if err != nil {
		return false, err
	}
	n, err := result.RowsAffected()
	return err == nil && n == 1, err
}

// dbToolsFirewallForgetOpened takes the row back after a sync that failed.
var dbToolsFirewallForgetOpened = func(p *Panel, ctx context.Context) error {
	if p == nil || p.db == nil {
		return errors.New("the panel's database is not open")
	}
	_, err := p.db.GetDB().ExecContext(ctx, `DELETE FROM panel_settings WHERE key = ?`, settingDBToolsFirewallOpened)
	return err
}

// dbToolsFirewallState is the step's last outcome and the card's last read.
// reason: "" (nothing to say), dbToolsFirewallFailed (a sync failed) or
// dbToolsFirewallNotOpened (1924 is not let in and the step did not open it
// by itself: the owner's firewall differs from the panel's, or the step
// already opened it once).
type dbToolsFirewallState struct {
	mu         sync.Mutex
	reason     string
	since      time.Time
	observed   string
	observedAt time.Time
	// stepRunning: the step after the start has not ended (slice C1: the
	// card's "opening" for every role, dbToolsStatus).
	stepRunning bool
}

// setStepRunning keeps whether the step after the start is still running.
func (f *dbToolsFirewallState) setStepRunning(running bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.stepRunning = running
}

func (f *dbToolsFirewallState) running() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.stepRunning
}

const (
	dbToolsFirewallApplied    = "applied"
	dbToolsFirewallNotApplied = "not_applied"
	dbToolsFirewallOff        = "off"
	dbToolsFirewallUnknown    = "unknown"
	dbToolsFirewallFailed     = "failed"
	dbToolsFirewallNotOpened  = "not_opened"
	// dbToolsFirewallNotRecorded: the row of the automatic opening could not
	// be read or written, so the step did not open 1924 by itself (second
	// fix round, point 4b): its own words, not "other changes or opened once".
	dbToolsFirewallNotRecorded = "not_recorded"
	// dbToolsFirewallOpenReason: the reason on a conflict's Problems now
	// line when CelikPanel's firewall still lets 1924 in (point 2).
	dbToolsFirewallOpenReason = "firewall_open"
	// dbToolsFirewallViewFresh: the card reads the Agent at most this often.
	dbToolsFirewallViewFresh = time.Minute
)

// failure: whether the dbtools_firewall line is shown, since when, and why.
func (f *dbToolsFirewallState) failure() (bool, time.Time, string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.reason != "", f.since, f.reason
}

// record keeps a sync's outcome: a failure is a Problems now line until a
// sync succeeds.
func (f *dbToolsFirewallState) record(ok bool, at time.Time) {
	if ok {
		f.set("", at)
		return
	}
	f.set(dbToolsFirewallFailed, at)
}

func (f *dbToolsFirewallState) set(reason string, at time.Time) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if reason != f.reason {
		f.since = at
	}
	f.reason = reason
	f.observedAt = time.Time{}
}

// observe keeps a read of the firewall. A read that shows 1924 applied ends
// the "not let in" line, whoever let it in (a tool's installation sync, the
// Firewall page, the line's own action; second fix round, point 4a).
func (f *dbToolsFirewallState) observe(state string, at time.Time) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.observed, f.observedAt = state, at
	if state == dbToolsFirewallApplied && f.reason != "" {
		f.reason, f.since = "", at
	}
}

// dbToolsFirewallStateOf is what a firewall read says about port 1924.
func dbToolsFirewallStateOf(status transport.FirewallStatusResponse) string {
	switch {
	case !status.Enabled:
		return dbToolsFirewallOff
	case dbToolsPortApplied(status):
		return dbToolsFirewallApplied
	}
	return dbToolsFirewallNotApplied
}

// startDBToolsFirewallStep runs the step once after the start, in the
// background. It never returns an error and never panics into the panel.
func (p *Panel) startDBToolsFirewallStep(startedAt time.Time) {
	p.dbTools.firewall.setStepRunning(true)
	go func() {
		defer p.dbTools.firewall.setStepRunning(false)
		defer func() {
			if recovered := recover(); recovered != nil {
				log.Printf("[dbtools] the firewall step for port %d stopped (%v); it runs again at the next start", panellisten.DBToolsPort, recovered)
			}
		}()
		dbToolsFirewallSleep(dbToolsFirewallFirstWait)
		for attempt := 0; attempt < dbToolsFirewallAttempts; attempt++ {
			ctx, cancel := context.WithTimeout(context.Background(), agentRPCDeploymentTimeout+2*time.Minute)
			done := p.dbToolsFirewallStepOnce(ctx, startedAt)
			cancel()
			if done {
				return
			}
			dbToolsFirewallSleep(dbToolsFirewallRetry)
		}
		if p.dbToolsDoorCannotUsePort() {
			log.Printf("[dbtools] the database tools' door cannot use port %d (Problems now says why), so the firewall step leaves it out; it runs again at the next start", panellisten.DBToolsPort)
			return
		}
		log.Printf("[dbtools] the firewall step for port %d could not run (the server stayed busy or the Agent did not answer); it runs again at the next start", panellisten.DBToolsPort)
	}()
}

// dbToolsFirewallStepOnce is one attempt; done is true when the outcome is
// final (nothing to do, synced, or the sync failed and Problems now says so).
func (p *Panel) dbToolsFirewallStepOnce(ctx context.Context, startedAt time.Time) bool {
	if dbToolsFirewallNow().Sub(startedAt) < dbToolsFirewallFirstWait {
		return false
	}
	if !dbToolsFirewallQuiet(p, ctx) {
		return false
	}
	release, ok := dbToolsFirewallBegin(p, ctx)
	if !ok {
		return false
	}
	defer release()
	status, err := dbToolsFirewallStatus(p, ctx)
	if err != nil || status.Error != "" {
		return false
	}
	now := dbToolsFirewallNow()
	if !status.Enabled {
		p.dbTools.firewall.observe(dbToolsFirewallOff, now)
		return true
	}
	// Second fix round, point 2: while the door cannot use the port (a
	// recorded conflict of any cause, no HTTPS) 1924 is not CelikPanel's to
	// let in: the step does nothing and claims nothing, and tries again
	// later (Try again may free the port meanwhile).
	if p.dbToolsDoorCannotUsePort() {
		state := dbToolsFirewallNotApplied
		if dbToolsPortApplied(status) {
			state = dbToolsFirewallApplied
		}
		p.dbTools.firewall.observe(state, now)
		return false
	}
	if dbToolsPortApplied(status) {
		p.dbTools.firewall.observe(dbToolsFirewallApplied, now)
		// The step's work is done on this installation: from now on a
		// missing 1924 is the owner's to open (best effort; nothing opens).
		_, _ = dbToolsFirewallRecordOpened(p, ctx, now)
		return true
	}
	installed, err := readInstalledServices(p, ctx)
	if err != nil {
		return false
	}
	tool := false
	for _, id := range installed {
		if _, known := dbToolNames[id]; known {
			tool = true
		}
	}
	if !tool {
		return true
	}
	// Once per installation: after the first automatic opening a missing
	// 1924 is never opened by itself; a row that cannot be read is treated
	// the same (nothing opens).
	if opened, err := dbToolsFirewallOpenedBefore(p, ctx); err != nil {
		p.dbTools.firewall.set(dbToolsFirewallNotRecorded, now)
		log.Printf("[dbtools] the record of the automatic opening of port %d could not be read, so the panel does not open it by itself (Problems now offers Open the port)", panellisten.DBToolsPort)
		return true
	} else if opened {
		p.dbTools.firewall.set(dbToolsFirewallNotOpened, now)
		log.Printf("[dbtools] the firewall does not let port %d in; the panel does not open it by itself again (Problems now offers Open the port)", panellisten.DBToolsPort)
		return true
	}
	// Exactly one change: the applied set must be the desired one without
	// 1924, or the owner changed the firewall and nothing is re-applied.
	tcp, udp, err := dbToolsFirewallDesired(p, ctx)
	if err != nil {
		return false
	}
	if !dbToolsFirewallOnlyPortMissing(status, tcp, udp) {
		p.dbTools.firewall.set(dbToolsFirewallNotOpened, now)
		log.Printf("[dbtools] the firewall does not let port %d in and differs from CelikPanel's own rules in more than that port, so the panel changes nothing (Problems now offers Open the port)", panellisten.DBToolsPort)
		return true
	}
	// The row first: one that cannot be written means no automatic opening.
	if claimed, err := dbToolsFirewallRecordOpened(p, ctx, now); err != nil {
		p.dbTools.firewall.set(dbToolsFirewallNotRecorded, now)
		log.Printf("[dbtools] the record of the automatic opening of port %d could not be written, so the panel does not open it by itself (Problems now offers Open the port)", panellisten.DBToolsPort)
		return true
	} else if !claimed {
		// Another start claimed it meanwhile: opened once already.
		p.dbTools.firewall.set(dbToolsFirewallNotOpened, now)
		return true
	}
	err = dbToolsFirewallSyncLocked(p, ctx)
	p.dbTools.firewall.record(err == nil, now)
	if err != nil {
		// Taken back, so that the next start may try once more.
		_ = dbToolsFirewallForgetOpened(p, ctx)
		log.Printf("[dbtools] the firewall did not let port %d in: %v; Problems now offers Open the port", panellisten.DBToolsPort, err)
	} else {
		log.Printf("[dbtools] the firewall lets port %d in for the database tools (once per installation; recorded as %s)", panellisten.DBToolsPort, settingDBToolsFirewallOpened)
	}
	return true
}

// dbToolsFirewallOnlyPortMissing: the applied ports are exactly the desired
// ones without 1924 (TCP beside the SSH ports the Agent always keeps; UDP),
// so a sync would change that one port and nothing else.
func dbToolsFirewallOnlyPortMissing(status transport.FirewallStatusResponse, desiredTCP, desiredUDP []int) bool {
	set := func(groups ...[]int) []int {
		seen := map[int]bool{}
		var out []int
		for _, group := range groups {
			for _, port := range group {
				if port > 0 && !seen[port] {
					seen[port] = true
					out = append(out, port)
				}
			}
		}
		slices.Sort(out)
		return out
	}
	var wantTCP []int
	for _, port := range desiredTCP {
		if port != panellisten.DBToolsPort {
			wantTCP = append(wantTCP, port)
		}
	}
	return slices.Equal(set(status.TCPPorts), set(wantTCP, status.SSHPorts)) && slices.Equal(set(status.UDPPorts), set(desiredUDP))
}

func dbToolsPortApplied(status transport.FirewallStatusResponse) bool {
	for _, port := range status.TCPPorts {
		if port == panellisten.DBToolsPort {
			return true
		}
	}
	return false
}

// dbToolsFirewallView is what the administrator's tools card says about
// CelikPanel's firewall: applied, not applied, off, failed (the step's or
// "Open the port"'s sync failed) or unknown. A read, at most once a minute.
func (p *Panel) dbToolsFirewallView(ctx context.Context) string {
	// The read first: one that shows 1924 applied ends a failed sync's line
	// too (second fix round, point 4a).
	state := p.dbToolsFirewallObserved(ctx)
	if shown, _, reason := p.dbTools.firewall.failure(); shown && reason == dbToolsFirewallFailed {
		return dbToolsFirewallFailed
	}
	return state
}

// dbToolsFirewallObserved is CelikPanel's firewall as far as port 1924 goes
// (applied, not applied, off, unknown): the last read when it is less than a
// minute old, otherwise a read (Agent.FirewallStatus, read only), kept.
func (p *Panel) dbToolsFirewallObserved(ctx context.Context) string {
	f := &p.dbTools.firewall
	f.mu.Lock()
	observed, at := f.observed, f.observedAt
	f.mu.Unlock()
	if observed != "" && !at.IsZero() && time.Since(at) < dbToolsFirewallViewFresh {
		return observed
	}
	status, err := dbToolsFirewallStatus(p, ctx)
	if err != nil || status.Error != "" {
		return dbToolsFirewallUnknown
	}
	state := dbToolsFirewallStateOf(status)
	f.observe(state, time.Now())
	return state
}
