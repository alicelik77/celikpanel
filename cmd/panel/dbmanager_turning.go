package main

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/dbmanagerpin"
	"github.com/alicelik/celikpanel/internal/panellisten"
	"github.com/alicelik/celikpanel/internal/transport"
)

// Turning the database tool on and off (slice S3, 13 December 2026; design F,
// D.5, G.3; brief items 1-3).
//
// The tool is the catalogue entry "dbmanager" (internal/core): Components
// installs ("turns on") and removes ("turns off") it through the ordinary
// install operation and removal route. This file holds the panel's part
// around them:
//
//   - the install's refusals before anything queues (no screens in this
//     build, no carried program, no database engine): each a state the
//     administrator can act on;
//   - "being turned on or off": read from what is durable and bounded, never
//     a new record. An install operation of the entry that is queued or
//     running (the service_operations row; a crashed operation is finished
//     by the panel's start reconciliation, so the mark cannot outlive it),
//     the removal's own mark (removingNow, process memory), and after an
//     install that succeeded, at most dbmTurnOnWait while the door has not
//     yet bound (process memory: a restart forgets it, and the panel's start
//     then binds the door itself);
//   - the door's kick after the install (dbmKick), and the install's bounded
//     wait for the door to settle so that the operation's own firewall sync
//     reads a known door;
//   - port 1925 in CelikPanel's firewall follows the door (fix round 1 of
//     S3, decision 1): in the set only while the tool is installed AND the
//     door listens; a door that is starting keeps the rule it had (so a
//     panel restart does not flap it); every other closed reason leaves it
//     out. When the door moves between "listens" and "does not listen", its
//     own timer asks for ONE coalesced sync through the existing locked sync,
//     on a quiet server and never in the first minutes after the panel's
//     start, and tries a sync that failed or could not run again at its next
//     beats until the firewall's set agrees with the door; never from a read.
//     The saved ruleset's format does not change (the Agent's snapshot
//     carries the port like any other);
//   - the Agent's last full reading of the tool (protection, findings, owed
//     work), kept from the timer's beat for Components: a page load never
//     calls the Agent for it, and the reading is logged only when it changes.
//
// Veritabanı aracını çalıştırma ve kapatma: kurulumun retleri, "çalıştırılıyor
// ya da kapatılıyor" bilgisi (kalıcı işlem kaydından ve süreli bellekten), kapının
// dürtülmesi, güvenlik duvarında 1925 ve ajanın son okuması.

// dbmTurnOnWait bounds "being turned on" after the install succeeded while the
// door has not bound; also the install's wait for the door to settle.
var dbmTurnOnWait = 60 * time.Second

// dbmInstallSettleWait bounds the install operation's wait for the door after
// its kick (a variable so tests can shorten it).
var dbmInstallSettleWait = 20 * time.Second

// dbmTurned is the bounded "being turned on" after a successful install.
type dbmTurned struct {
	mu    sync.Mutex
	until time.Time
}

func (t *dbmTurned) mark(until time.Time) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.until = until
}

func (t *dbmTurned) clear() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.until = time.Time{}
}

func (t *dbmTurned) active(now time.Time) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return !t.until.IsZero() && now.Before(t.until)
}

const (
	dbmTurningOn  = "on"
	dbmTurningOff = "off"
)

// dbmActiveToolOperation reads whether an install operation of the tool is
// queued or running; swapped by tests.
var dbmActiveToolOperation = func(p *Panel, ctx context.Context) (bool, error) {
	if p == nil || p.db == nil {
		return false, errors.New("the panel's database is not open")
	}
	var id string
	err := p.db.GetDB().QueryRowContext(ctx,
		`SELECT id FROM service_operations WHERE service_id = ? AND kind = ? AND status IN (?, ?) LIMIT 1`,
		core.DBManagerServiceID, serviceOperationKindInstall, serviceOperationQueued, serviceOperationRunning).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

// dbmTurning says whether the tool is being turned on or off now ("on",
// "off" or ""). It reads; it never starts, waits for or repeats anything.
func (p *Panel) dbmTurning(ctx context.Context, now time.Time) string {
	if p.dbManager.removingNow() {
		return dbmTurningOff
	}
	if running, err := dbmActiveToolOperation(p, ctx); err == nil && running {
		return dbmTurningOn
	}
	if p.dbManager.turned.active(now) {
		if p.dbmDoorListening() {
			p.dbManager.turned.clear()
			return ""
		}
		view := p.dbManagerListenerView()
		switch dbmCode(view.Code) {
		case "", dbmCodeOff, dbmCodeStarting, dbmCodePartlyInstalled, dbmCodeRecordUnread, dbmCodeNotCarried:
			// The reading from before the turning on (fix round 1 of S3,
			// decision 2: the door keeps the Agent's code).
			return dbmTurningOn
		}
		// The door settled on a reason it cannot bind: that reason is the
		// state now, not "being turned on".
		p.dbManager.turned.clear()
	}
	return ""
}

// dbmAfterTurnOn is the install operation's last step for the tool, after
// the scan found it installed: the door is kicked (it stops every earlier
// instance and binds at once instead of at the timer's next beat), and the
// operation waits, bounded, until the door has settled (listening, or a
// reason it cannot bind), so that the operation's own firewall sync reads a
// known door. Nothing here fails the install: the tool is installed; the
// card says what the door does.
func (p *Panel) dbmAfterTurnOn(ctx context.Context) {
	now := time.Now()
	p.dbManager.turned.mark(now.Add(dbmTurnOnWait))
	p.dbmKick()
	deadline := time.NewTimer(dbmInstallSettleWait)
	defer deadline.Stop()
	tick := time.NewTicker(100 * time.Millisecond)
	defer tick.Stop()
	for {
		if p.dbmDoorSettled() {
			if p.dbmDoorListening() {
				p.dbManager.turned.clear()
			}
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-deadline.C:
			log.Printf("[dbmanager] the database tool was turned on, and its door had not opened within %s; the panel keeps trying by itself", dbmInstallSettleWait)
			return
		case <-tick.C:
		}
	}
}

// dbmDoorSettled: the door listens, or it is closed for a reason the card
// names and that does not pass by itself within the install's wait. "Not
// installed yet" (and the reading from before the turning on: partly
// installed, a record that could not be read, no program), "starting", a
// state read that failed and a stop of the earlier instances that has not
// succeeded yet are not settled (fix round 1 of S3, decision 1): the
// install's own sync then leaves 1925 out, and the door's sync lets it in
// once the door listens.
func (p *Panel) dbmDoorSettled() bool {
	view := p.dbManagerListenerView()
	if view.State == dbmListenerListening {
		return true
	}
	switch view.Code {
	case "", string(dbmCodeOff), string(dbmCodeStarting), string(dbmCodeStateUnknown), string(dbmCodeStopFailed),
		string(dbmCodePartlyInstalled), string(dbmCodeRecordUnread), string(dbmCodeNotCarried):
		return false
	}
	return true
}

// dbmAfterTurnOff is the removal route's last step for the tool: a kick, so
// that the door's own reading follows at once (the removal through the panel
// has already closed it, dbmAfterRemoval).
func (p *Panel) dbmAfterTurnOff() {
	p.dbManager.turned.clear()
	p.dbmKick()
}

// ---- the install's refusals (before anything queues) ----

// dbmInstallRefusal is why the tool cannot be turned on here, or "": no
// screens in this build, no carried program, or (from the last scan) neither
// MariaDB nor PostgreSQL installed. A scan that cannot be read refuses
// nothing here: the Agent refuses with DBM_NO_ENGINE itself.
func (p *Panel) dbmInstallRefusal(ctx context.Context) dbmCode {
	if dbManagerScreens == nil {
		return dbmCodeNoScreens
	}
	if carried, ok := dbmCarriedPin(); !ok || !carried.Valid() {
		return dbmCodeNotCarried
	}
	if installed := dbmCachedInstalled(p, ctx); installed != nil && !installed["mariadb"] && !installed["postgresql"] {
		return dbmCodeNoEngine
	}
	return ""
}

// dbmCarriedPin is what this build carries (dbmanagerpin.Current); swapped
// by tests, which build without the carrying tag.
var dbmCarriedPin = dbmanagerpin.Current

// dbmCachedInstalled is the last scan's installed set (nil when unread);
// swapped by tests.
var dbmCachedInstalled = func(p *Panel, ctx context.Context) map[string]bool {
	if p == nil || p.db == nil {
		return nil
	}
	return p.cachedInstalledSet(ctx)
}

// refuseDBManagerInstall answers the install of the tool that cannot be done
// here: 409 with the code and its state for the administrator.
func (p *Panel) refuseDBManagerInstall(w http.ResponseWriter, r *http.Request, serviceID string) bool {
	if serviceID != core.DBManagerServiceID {
		return false
	}
	code := p.dbmInstallRefusal(r.Context())
	if code == "" {
		return false
	}
	state := dbmStateOf(code, dbmReaderAdmin, 0, 0)
	writeDBToolsJSON(w, http.StatusConflict, dbmRefusalBody{Error: state.Words.EN, Code: string(code), State: &state})
	return true
}

// dbmWriteRemovalRefusal answers a refused turn-off of the tool (fix round 1
// of S3, decision 9) like the install's refusal: 409 with the Agent's code
// and that code's state for the administrator, whose words the turn-off
// window shows in the interface language. False for any other component, or
// an answer that carries none of the tool's codes.
func dbmWriteRemovalRefusal(w http.ResponseWriter, serviceID, pkg, code string) bool {
	if serviceID != core.DBManagerServiceID || pkg != "" || !strings.HasPrefix(code, "DBM_") {
		return false
	}
	state := dbmStateOf(dbmCode(code), dbmReaderAdmin, 0, 0)
	writeDBToolsJSON(w, http.StatusConflict, dbmRefusalBody{Error: state.Words.EN, Code: code, State: &state})
	return true
}

// dbmRefusalBody is apiErrorBody with the state of design decision 1.
type dbmRefusalBody struct {
	Error   string       `json:"error"`
	Code    string       `json:"code"`
	Reason  string       `json:"reason,omitempty"`
	Details []string     `json:"details,omitempty"`
	State   *dbmStateOut `json:"state,omitempty"`
}

// ---- port 1925 in CelikPanel's firewall ----

// dbmDoorCannotUsePort: CelikPanel's firewall leaves 1925 out (fix round 1 of
// S3, decision 1: the port follows the door, so whatever else holds it, or
// may take it, is never opened to the internet through the tool's entry).
// Only a door that LISTENS lets it in. One bounded exception: a door that is
// starting (the panel just started, or the tool was just turned on; it
// becomes DBM_STOP_FAILED after two minutes) keeps the rule it had, so a
// panel restart does not take the rule away and put it back; a Node.js site
// recorded on 1925, or a site check that cannot be read, leaves it out
// there too. Every other closed reason leaves it out, and so does the
// panel's own port being 1925. applied is the firewall's state the sync
// read, when it has one (nil: read here, only for a starting door).
func (p *Panel) dbmDoorCannotUsePort(applied *FirewallStatusResp) bool {
	if p == nil || panelPort() == panellisten.DBManagerPort {
		return true
	}
	view := p.dbManagerListenerView()
	if view.State == dbmListenerListening {
		return false
	}
	if view.Code != string(dbmCodeStarting) {
		return true
	}
	if name, err := dbmSiteOnPort(p); err != nil || name != "" {
		return true
	}
	in, err := dbmPortApplied(p, applied)
	return err != nil || !in
}

// dbmSiteOnPort names the Node.js site recorded on 1925 ("" for none);
// swapped by tests.
var dbmSiteOnPort = func(p *Panel) (string, error) { return p.nodeSiteOnPort(panellisten.DBManagerPort) }

// dbmPortApplied says whether CelikPanel's firewall lets 1925 in now: from
// the state the sync read, or read here (Agent.FirewallStatus, read only,
// bounded); swapped by tests.
var dbmPortApplied = func(p *Panel, applied *FirewallStatusResp) (bool, error) {
	if applied == nil {
		status, err := dbmFirewallRead(p, context.Background())
		if err != nil {
			return false, err
		}
		applied = &status
	}
	return applied.Enabled && slices.Contains(applied.TCPPorts, panellisten.DBManagerPort), nil
}

// dbmFirewallRead reads CelikPanel's firewall (read only, five seconds at
// most); swapped by tests.
var dbmFirewallRead = func(p *Panel, ctx context.Context) (FirewallStatusResp, error) {
	var status FirewallStatusResp
	if p == nil || p.agentClient == nil {
		return status, errors.New("the Agent is not connected")
	}
	readCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := p.callAgentContext(readCtx, "Agent.FirewallStatus", &transport.Empty{}, &status); err != nil {
		return status, err
	}
	if status.Error != "" {
		return status, errors.New(status.Error)
	}
	return status, nil
}

// ---- the door's firewall sync (fix round 1 of S3, decision 1) ----

var (
	// dbmFirewallStartQuiet: the door asks for no sync this soon after the
	// panel's start (the release update's health and rollback window, as
	// databaseRemoteStartupQuiet: a rollback asks whether service mutations
	// are idle).
	dbmFirewallStartQuiet = 3 * time.Minute
	// dbmFirewallQuiet: no update just admitted, the Agent connected, and
	// the server's mutation readiness ready (no panel operation, no Agent
	// mutation, no host lock, no package manager).
	dbmFirewallQuiet = func(p *Panel, ctx context.Context) bool { return databaseRemoteHostQuiet(p, ctx) }
	// dbmFirewallBegin takes the background mutation lease (no setup run, no
	// operation, no Agent job) or answers false; never waits for it.
	dbmFirewallBegin = func(p *Panel, ctx context.Context) (func(), bool) { return p.tryBackgroundServiceMutation(ctx) }
	// dbmFirewallSyncLocked is the existing sync under the lease held.
	dbmFirewallSyncLocked = func(p *Panel, ctx context.Context) error { return p.syncFirewallLocked(ctx) }
)

const (
	dbmSideIn  = "in"
	dbmSideOut = "out"
)

// dbmFirewallFollow is what the door knows of its firewall sync (process
// memory only: a restart starts it again, and the door's first beat that
// reads a side asks for one sync).
type dbmFirewallFollow struct {
	mu sync.Mutex
	// started: when the door started (the start's quiet counts from it);
	// zero for a door that never runs (no HTTPS, no screens).
	started time.Time
	// side: the door's side at its last beat ("in": it listens; "out": it is
	// closed for a reason that is not "starting"; "": not read yet).
	side string
	// gen goes up whenever the side changes; covered is the gen the last
	// successful sync read (of the door's or of any other cause). The
	// door owes a sync while gen > covered.
	gen, covered uint64
	// failed: the door's last try did not succeed (the sync failed, or it
	// could not run: a busy server, the lease taken); running: a try is
	// under way (one at a time).
	failed, running bool
	// logged: a failed try was logged (once, until one succeeds).
	logged bool
}

// generation is the gen a sync reads before it computes the set.
func (f *dbmFirewallFollow) generation() uint64 {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.gen
}

// cover records a successful sync that read gen g.
func (f *dbmFirewallFollow) cover(g uint64) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if g > f.covered {
		f.covered = g
	}
	if f.covered >= f.gen {
		f.failed = false
	}
}

// observe reads the door's side at a beat. A door that is starting keeps the
// rule it had (no change). The first side read after the panel's start owes
// one sync, except "out" for a tool that is not installed (DBM_OFF): a
// server without the tool has nothing to follow.
func (f *dbmFirewallFollow) observe(view dbmListenerView) {
	side := dbmSideOut
	switch {
	case view.State == dbmListenerListening:
		side = dbmSideIn
	case view.Code == string(dbmCodeStarting):
		return
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if side == f.side {
		return
	}
	first := f.side == ""
	f.side = side
	if first && side == dbmSideOut && view.Code == string(dbmCodeOff) {
		return
	}
	f.gen++
}

// notYet: the door owes a sync and its last try did not succeed.
func (f *dbmFirewallFollow) notYet() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.gen > f.covered && f.failed
}

// dbmFirewallFollowUp is the door's part at each beat of its timer (and
// only there: never from a read route or a person's polling): it reads the
// door's side, and when a sync is owed and none is under way, it tries one
// in the background. Nothing is tried in the first dbmFirewallStartQuiet
// after the door started; the next beat (30 seconds) tries again.
func (p *Panel) dbmFirewallFollowUp(now time.Time) {
	f := &p.dbManager.fwFollow
	f.observe(p.dbManagerListenerView())
	f.mu.Lock()
	due := f.gen > f.covered && !f.running && !f.started.IsZero() && now.Sub(f.started) >= dbmFirewallStartQuiet
	gen := f.gen
	if due {
		f.running = true
	}
	f.mu.Unlock()
	if due {
		p.dbManager.background(func() { p.dbmFirewallTry(gen) })
	}
}

// dbmFirewallTry is one try of the door's sync: on a quiet server, under the
// background lease taken without waiting, the existing locked sync (which
// changes nothing while CelikPanel's firewall is off). A server that is busy
// is a try that could not run: the next beat tries again.
func (p *Panel) dbmFirewallTry(gen uint64) {
	f := &p.dbManager.fwFollow
	ok := false
	var cause error
	defer func() {
		f.mu.Lock()
		f.running = false
		if ok && gen > f.covered {
			f.covered = gen
		}
		f.failed = !ok
		first, back := !ok && !f.logged, ok && f.logged
		f.logged = !ok
		f.mu.Unlock()
		switch {
		case first && cause != nil:
			log.Printf("[dbmanager] CelikPanel's firewall could not follow the database tool's door on port %d yet: %v; the panel tries again by itself", panellisten.DBManagerPort, cause)
		case first:
			log.Printf("[dbmanager] CelikPanel's firewall could not follow the database tool's door on port %d yet: the server was busy; the panel tries again by itself", panellisten.DBManagerPort)
		case back:
			log.Printf("[dbmanager] CelikPanel's firewall follows the database tool's door on port %d again", panellisten.DBManagerPort)
		}
	}()
	ctx, cancel := context.WithTimeout(context.Background(), agentRPCDeploymentTimeout+2*time.Minute)
	defer cancel()
	if !dbmFirewallQuiet(p, ctx) {
		return
	}
	release, began := dbmFirewallBegin(p, ctx)
	if !began {
		return
	}
	cause = dbmFirewallSyncLocked(p, ctx)
	release()
	ok = cause == nil
}

// dbmFirewallOffWords is the administrator's note while the tool is installed
// and CelikPanel's firewall is off (brief item 2; the planner's addition of
// 13 December 2026): information beside the state, never a state, because
// the panel cannot see the owner's own firewall.
var dbmFirewallOffWords = dbmWordsOut{
	EN: "CelikPanel's firewall is off on this server, so the panel does not open port 1925 for the database tool. If the server has a firewall of its own, the server's owner lets TCP port 1925 in there; otherwise the tool cannot be reached from browsers.",
	TR: "Bu sunucuda CelikPanel'in güvenlik duvarı kapalı; bu yüzden panel veritabanı aracı için 1925 portunu açmaz. Sunucunun kendi güvenlik duvarı varsa sunucunun sahibi orada TCP 1925 portuna izin verir; yoksa araca tarayıcılardan ulaşılamaz.",
}

// dbmFirewallNotYetWords is the administrator's note while the door listens
// and the panel's last sync for the door did not succeed (fix round 1 of
// S3, decision 1): shown together with "ready", never instead of it.
var dbmFirewallNotYetWords = dbmWordsOut{
	EN: "The panel has not yet been able to let port 1925 in through CelikPanel's firewall, so browsers may not reach the database tool yet. It tries again by itself. If this stays, the reason is in the panel's log: sudo journalctl -u celikpanel-panel.",
	TR: "Panel, CelikPanel'in güvenlik duvarında 1925 portuna henüz izin veremedi; bu yüzden tarayıcılar veritabanı aracına henüz ulaşamayabilir. Panel kendiliğinden yeniden dener. Bu sürerse nedeni panelin günlüğünde: sudo journalctl -u celikpanel-panel.",
}

// dbmFirewallNote is the note for the administrator (nil for anyone else):
// while the tool is installed and CelikPanel's firewall reads off, the
// "firewall is off" note; while the door listens and the door's last sync
// did not succeed, the "not yet let in" note. It reads only what the door's
// timer last read; it never calls the Agent.
func (p *Panel) dbmFirewallNote(ctx context.Context, admin, installed, listening bool) *dbmWordsOut {
	if !admin || !installed {
		return nil
	}
	if dbmFirewallObserved(p, ctx) == dbToolsFirewallOff {
		note := dbmFirewallOffWords
		return &note
	}
	if listening && p.dbManager.fwFollow.notYet() {
		note := dbmFirewallNotYetWords
		return &note
	}
	return nil
}

// dbmFirewallSeen is CelikPanel's firewall as the door's timer last read it
// (fix round 1 of S3, decision 5): off, applied, not applied, or unknown (a
// read that failed is kept for its minute like a good one).
type dbmFirewallSeen struct {
	mu    sync.Mutex
	state string
	at    time.Time
}

// dbmFirewallSeenFresh: the timer reads the firewall at most this often.
const dbmFirewallSeenFresh = time.Minute

// dbmFirewallObserved is the last read (no Agent call; "" when the timer has
// not read it in the last two minutes); swapped by tests.
var dbmFirewallObserved = func(p *Panel, _ context.Context) string {
	seen := &p.dbManager.fwSeen
	seen.mu.Lock()
	defer seen.mu.Unlock()
	if seen.at.IsZero() || time.Since(seen.at) > 2*dbmFirewallSeenFresh {
		return ""
	}
	return seen.state
}

// dbmFirewallRefresh is the door's timer's read of CelikPanel's firewall, at
// most once a minute and only while the tool is installed as far as the door
// knows (it listens, or the Agent's last reading answered installed), by a
// door that started (startDBManagerDoor).
func (p *Panel) dbmFirewallRefresh(now time.Time) {
	p.dbManager.fwFollow.mu.Lock()
	started := !p.dbManager.fwFollow.started.IsZero()
	p.dbManager.fwFollow.mu.Unlock()
	if !started || !p.dbmReadInstalled(p.dbmDoorListening()) {
		return
	}
	seen := &p.dbManager.fwSeen
	seen.mu.Lock()
	due := seen.at.IsZero() || now.Sub(seen.at) >= dbmFirewallSeenFresh
	seen.mu.Unlock()
	if !due {
		return
	}
	state := dbToolsFirewallUnknown
	if status, err := dbmFirewallRead(p, context.Background()); err == nil {
		switch {
		case !status.Enabled:
			state = dbToolsFirewallOff
		case slices.Contains(status.TCPPorts, panellisten.DBManagerPort):
			state = dbToolsFirewallApplied
		default:
			state = dbToolsFirewallNotApplied
		}
	}
	seen.mu.Lock()
	seen.state, seen.at = state, now
	seen.mu.Unlock()
}

// ---- the Agent's last full reading of the tool ----

// dbmAgentReading is the Agent's last DBManager.State answer (no
// subscription), kept from the door's own reads (the timer's beat, a bind):
// Components shows protection, findings and owed work from it without a
// call of its own.
type dbmAgentReading struct {
	mu     sync.Mutex
	answer transport.DBManagerResponse
	read   bool
	failed bool
	at     time.Time
	key    string
}

// note keeps one reading; it logs only when what it says changed (the
// timer's reading every 30 seconds is otherwise silent).
func (a *dbmAgentReading) note(answer transport.DBManagerResponse, err error, at time.Time) {
	key := "failed"
	if err == nil {
		key = dbmReadingKey(answer)
	}
	a.mu.Lock()
	changed := a.key != key
	a.key, a.at = key, at
	if err == nil {
		a.answer, a.read, a.failed = answer, true, false
	} else {
		a.failed = true
	}
	a.mu.Unlock()
	if !changed {
		return
	}
	if err != nil {
		log.Printf("[dbmanager] the Agent did not answer about the database tool; the last reading is kept")
		return
	}
	log.Printf("[dbmanager] the Agent's reading of the database tool: %s", key)
}

// view is the last reading: (answer, read at all, last read failed).
func (a *dbmAgentReading) view() (transport.DBManagerResponse, bool, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.answer, a.read, a.failed
}

// dbmReadingKey names a reading by its codes only (no path, no value).
func dbmReadingKey(answer transport.DBManagerResponse) string {
	parts := []string{}
	if answer.OK {
		parts = append(parts, "installed")
	} else {
		parts = append(parts, dbmAgentCode(answer))
	}
	for _, finding := range answer.Findings {
		parts = append(parts, finding.Code)
	}
	for _, owed := range answer.Owed {
		parts = append(parts, "owed "+owed)
	}
	return strings.Join(parts, ", ")
}
