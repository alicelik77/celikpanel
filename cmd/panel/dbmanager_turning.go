package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/dbmanagerpin"
	"github.com/alicelik/celikpanel/internal/mutationpayload"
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
//     out. The panel lets 1925 in only by a person's action (the turn-on
//     operation's sync, "Let port 1925 in"); when the door closes, its own
//     step takes 1925 out by itself only when that port is the one
//     difference from CelikPanel's own rules (fix round 2 of S3, decision 1:
//     the door's firewall step below); never from a read. The saved
//     ruleset's format does not change (the Agent's snapshot carries the
//     port like any other);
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
// install's own sync then leaves 1925 out, and once the door listens the
// administrator's note offers "Let port 1925 in" (fix round 2: the panel
// never lets it in by itself).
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
	if code := dbmBuildRefusal(); code != "" {
		return code
	}
	if installed := dbmCachedInstalled(p, ctx); installed != nil && !installed["mariadb"] && !installed["postgresql"] {
		return dbmCodeNoEngine
	}
	return ""
}

// dbmBuildRefusal is the part of dbmInstallRefusal this build alone decides:
// no screens, or no carried program (slice S4: the database bundles and the
// setup's turn-on step read it too).
func dbmBuildRefusal() dbmCode {
	if dbManagerScreens == nil {
		return dbmCodeNoScreens
	}
	if carried, ok := dbmCarriedPin(); !ok || !carried.Valid() {
		return dbmCodeNotCarried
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
// window shows in the interface language. Fix round 2 (decision 2): the
// words are the turn-off's own (dbmTurnOffWords), never those of an Open,
// and the Agent's message, which names what failed, goes to the panel's
// log, where those words send the administrator. False for any other
// component, or an answer that carries none of the tool's codes.
func dbmWriteRemovalRefusal(w http.ResponseWriter, serviceID, pkg, code, detail string) bool {
	if serviceID != core.DBManagerServiceID || pkg != "" || !strings.HasPrefix(code, "DBM_") {
		return false
	}
	if runes := []rune(strings.Join(strings.Fields(detail), " ")); len(runes) > 2048 {
		detail = string(runes[:2048]) + "…"
	} else {
		detail = string(runes)
	}
	log.Printf("database tool: turning it off was refused (%s): %s", code, detail)
	state := dbmStateOf(dbmCode(code), dbmReaderAdmin, 0, 0)
	state.Words = dbmTurnOffWordsOf(dbmCode(code))
	writeDBToolsJSON(w, http.StatusConflict, dbmRefusalBody{Error: state.Words.EN, Code: code, State: &state})
	return true
}

// dbmTurnOffWordsOf is the administrator's sentence for a turn-off the Agent
// refused with code: dbmTurnOffWords' own, or the general one.
func dbmTurnOffWordsOf(code dbmCode) dbmWordsOut {
	if words, ok := dbmTurnOffWords[code]; ok {
		return words
	}
	return dbmTurnOffGeneralWords
}

// dbmTurnOffWords are the administrator's sentences for each code the
// Agent's Remove answers (cmd/agent dbmanager_units.go Remove: its first
// stop, the removal of the files, the owed work after it): what is true now,
// what was or was not changed, and the way on. Where the cause is only in the
// Agent's message, the panel's log holds it (dbmWriteRemovalRefusal).
var dbmTurnOffWords = map[dbmCode]dbmWordsOut{
	dbmCodeStopFailed: {
		EN: "The database tool was not turned off: some of its programs on this server did not stop, so it may still be running. The panel's log names them: sudo journalctl -u celikpanel-panel. When their cause is gone, turn the tool off again.",
		TR: "Veritabanı aracı kapatılmadı: bu sunucudaki programlarından bazıları durmadı; bu yüzden araç hâlâ çalışıyor olabilir. Panelin günlüğü onları adlandırır: sudo journalctl -u celikpanel-panel. Nedenleri ortadan kalkınca aracı yeniden kapatın.",
	},
	dbmCodeStopUnknown: {
		EN: "The database tool was not turned off: whether all of its programs on this server stopped could not be read, so the panel stopped there. Turn the tool off again. If it happens again, the panel's log says why: sudo journalctl -u celikpanel-panel.",
		TR: "Veritabanı aracı kapatılmadı: bu sunucudaki programlarının hepsinin durup durmadığı okunamadı; bu yüzden panel orada durdu. Aracı yeniden kapatın. Yine olursa nedenini panelin günlüğü söyler: sudo journalctl -u celikpanel-panel.",
	},
	dbmCodeRecordUnread: {
		EN: "The database tool's programs were stopped, but it was not turned off completely: the agent cannot read the tool's own record on this server. The panel's log names the file: sudo journalctl -u celikpanel-panel. The server's owner checks it; then turn the tool off again.",
		TR: "Veritabanı aracının programları durduruldu, ama araç tamamen kapatılmadı: ajan bu sunucuda aracın kendi kaydını okuyamıyor. Dosyanın adı panelin günlüğünde: sudo journalctl -u celikpanel-panel. Sunucunun sahibi onu denetler; sonra aracı yeniden kapatın.",
	},
	dbmCodeWriteFailed: {
		EN: "The database tool's programs were stopped, but it was not turned off completely: not all of its files could be removed, or recorded as removed. The panel's log says which: sudo journalctl -u celikpanel-panel. Turn the tool off again; that completes it.",
		TR: "Veritabanı aracının programları durduruldu, ama araç tamamen kapatılmadı: dosyalarının hepsi kaldırılamadı ya da kaldırıldığı kaydedilemedi. Hangisi olduğunu panelin günlüğü söyler: sudo journalctl -u celikpanel-panel. Aracı yeniden kapatın; bu işi tamamlar.",
	},
	dbmCodeReloadFailed: {
		EN: "The database tool's programs were stopped and its files removed, but the service manager did not take the change yet, so the tool is not completely off. Turn the tool off again; that asks the service manager again. If it happens again, the panel's log says why: sudo journalctl -u celikpanel-panel.",
		TR: "Veritabanı aracının programları durduruldu ve dosyaları kaldırıldı, ama hizmet yöneticisi değişikliği henüz almadı; bu yüzden araç tamamen kapalı değil. Aracı yeniden kapatın; bu, hizmet yöneticisine yeniden sorar. Yine olursa nedenini panelin günlüğü söyler: sudo journalctl -u celikpanel-panel.",
	},
}

// dbmTurnOffGeneralWords: a code of the tool's that the Agent's Remove does
// not answer today (an Agent of another release, for example).
var dbmTurnOffGeneralWords = dbmWordsOut{
	EN: "The database tool was not turned off. Turn it off again in a moment. If it happens again, the panel's log says why: sudo journalctl -u celikpanel-panel.",
	TR: "Veritabanı aracı kapatılmadı. Birazdan yeniden kapatın. Yine olursa nedenini panelin günlüğü söyler: sudo journalctl -u celikpanel-panel.",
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

// ---- the door's firewall step (fix rounds 1 and 2 of S3, decision 1) ----
//
// The panel never lets 1925 in without a person's action, and never applies
// its rules over the server owner's changes to CelikPanel's firewall (D-022;
// the rule of the 1924 step, dbtool_firewall.go):
//
//   - 1925 is let in only by a person: the turn-on operation's own sync (when
//     the door listens at its end) and the administrator's "Let port 1925
//     in" beside the note (handleDBToolsPortAction, "dbmanager_firewall").
//     When the door comes to listen, the door's own step does nothing.
//   - When the door is closed for a reason other than "getting ready",
//     CelikPanel's firewall is on and still lets 1925 in, the door's step
//     takes it out by itself ONLY when the applied port set equals CelikPanel's
//     own rules except for 1925, so exactly that one port changes; it reads,
//     compares and applies under one firewall lock (dbmFirewallTakeOutLocked).
//     When anything else differs it changes nothing, and the administrator's
//     note names the Firewall page.
//   - Its gates are the 1924 step's: never in the first three minutes after
//     the door started, an update just admitted holds it (a quiet server),
//     the background lease taken without waiting. A try that could not run
//     (a busy server, the lease taken, a read or the apply that failed) is
//     tried again after five minutes, at most twelve times for one change of
//     the door; then it stops and the note stays. A new change starts a new
//     count. It runs at the door's timer and at each try of the start's stop
//     (a start whose stop keeps failing), and for a door that never runs
//     (no HTTPS) at a beat of its own.
//
// Güvenlik duvarında 1925: panel bu portu kişinin eylemi olmadan asla açmaz
// ve sahibin değişikliklerinin üzerine kurallarını yazmaz. Kapı kapalıyken
// yalnız 1925 farklıysa onu kendiliğinden kaldırır; başka bir fark varsa
// hiçbir şeyi değiştirmez ve not Güvenlik duvarı sayfasını gösterir.

var (
	// dbmFirewallStartQuiet: the door's step tries nothing this soon after the
	// door started (the release update's health and rollback window, as
	// databaseRemoteStartupQuiet: a rollback asks whether service mutations
	// are idle).
	dbmFirewallStartQuiet = 3 * time.Minute
	// dbmFirewallRetry and dbmFirewallTries bound the step for one change of
	// the door, as the 1924 step's (dbToolsFirewallRetry, its reason: a try
	// past the quiet check holds the panel's mutation lock, and meanwhile an
	// administrator's install or removal is answered "another operation is
	// in progress").
	dbmFirewallRetry = 5 * time.Minute
	dbmFirewallTries = 12
	// dbmFirewallQuiet: no update just admitted, the Agent connected, and
	// the server's mutation readiness ready (no panel operation, no Agent
	// mutation, no host lock, no package manager).
	dbmFirewallQuiet = func(p *Panel, ctx context.Context) bool { return databaseRemoteHostQuiet(p, ctx) }
	// dbmFirewallBegin takes the background mutation lease (no setup run, no
	// operation, no Agent job) or answers false; never waits for it.
	dbmFirewallBegin = func(p *Panel, ctx context.Context) (func(), bool) { return p.tryBackgroundServiceMutation(ctx) }
	// dbmFirewallTakeOut is the narrowed step under the lease held.
	dbmFirewallTakeOut = func(p *Panel, ctx context.Context) (string, error) { return p.dbmFirewallTakeOutLocked(ctx) }
)

const (
	dbmSideIn  = "in"
	dbmSideOut = "out"

	// What one try of the step found.
	dbmTakeOutDone    = "done"    // 1925 taken out, or nothing to take out
	dbmTakeOutDiffers = "differs" // other rules differ too: nothing changed
	dbmTakeOutNotRun  = "not_run" // it could not run, or the apply failed
	// dbmTakeOutNone: it could not run, and was no try after all (fix round
	// 4): 1925 was taken out meanwhile, or the removal's hold stands.
	dbmTakeOutNone = "none"

	// The note's action (the card's and the Components block's
	// firewall_action; "" when it offers none).
	dbmFirewallActionLetIn = "let_port_in"
	dbmFirewallActionPage  = "firewall_page"
)

// dbmFirewallFollow is what the door knows of its firewall step (process
// memory only: a restart starts it again).
type dbmFirewallFollow struct {
	mu sync.Mutex
	// started: when the door started (the start's quiet counts from it).
	started time.Time
	// side: the door's side at its last beat ("in": it listens; "out": it is
	// closed for a reason that is not "starting"; "": not read yet).
	side string
	// gen goes up whenever the side changes; ended is the last gen whose
	// follow-up ended: a sync of any cause that read it succeeded, the door
	// listens (the step never adds), there was nothing to take out, the step
	// took 1925 out, it found other rules differing, or its tries were used
	// up.
	gen, ended uint64
	// tries: the tries of gen that could not run; next: none before it.
	tries int
	next  time.Time
	// outcome: why the step of gen ended without taking 1925 out
	// (dbmTakeOutDiffers, or "exhausted"); "" otherwise.
	outcome string
	// running: a try is under way (one at a time); logged: a try that could
	// not run was logged (once, until one runs).
	running, logged bool
	// holding (fix round 4 of S3, decision 4): the tool's removal through the
	// panel is under way, and the operation's own firewall sync follows it;
	// while it holds, the step tries nothing (no try, no count, no line in
	// the log), since the server is busy with that very operation. It ends
	// with the next successful sync (cover), with a removal that failed, or
	// at heldUntil (set when the removal went through; zero while it runs).
	holding   bool
	heldUntil time.Time
}

// dbmFirewallOwnSyncWait bounds the hold after the tool's removal went
// through: a sync that did not follow by then (it failed, or the removal's
// path has none) leaves the step to try as before. Swapped by tests.
var dbmFirewallOwnSyncWait = dbmFirewallRetry

// hold marks the tool's removal through the panel as under way (fix round 4
// of S3, decision 4).
func (f *dbmFirewallFollow) hold() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.holding, f.heldUntil = true, time.Time{}
}

// removalEnded: a removal that went through keeps the hold for the
// operation's own sync, at most dbmFirewallOwnSyncWait; one that failed
// changed nothing of the door, and the hold ends.
func (f *dbmFirewallFollow) removalEnded(removed bool, now time.Time) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.holding {
		return
	}
	if !removed {
		f.holding, f.heldUntil = false, time.Time{}
		return
	}
	f.heldUntil = now.Add(dbmFirewallOwnSyncWait)
}

// heldLocked: the hold stands at now; f.mu is held.
func (f *dbmFirewallFollow) heldLocked(now time.Time) bool {
	return f.holding && (f.heldUntil.IsZero() || now.Before(f.heldUntil))
}

const dbmTakeOutExhausted = "exhausted"

// generation is the gen a sync reads before it computes the set.
func (f *dbmFirewallFollow) generation() uint64 {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.gen
}

// cover records a successful sync that read gen g: the firewall then holds
// CelikPanel's own rules for the door as that sync read it.
func (f *dbmFirewallFollow) cover(g uint64) {
	f.mu.Lock()
	defer f.mu.Unlock()
	// A sync after the removal ended succeeded: the hold ends (fix round 4).
	// One while the removal still runs keeps it: the operation's own sync
	// comes after the removal.
	if f.holding && !f.heldUntil.IsZero() {
		f.holding, f.heldUntil = false, time.Time{}
	}
	if g > f.ended {
		f.ended, f.outcome = g, ""
	}
}

// observe reads the door's side at a beat. A door that is starting keeps the
// rule it had (no change). The first side read after the panel's start is a
// change, except "out" for a tool that is not installed (DBM_OFF): a server
// without the tool has nothing to follow. A change starts a new count.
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
	f.tries, f.next, f.outcome = 0, time.Time{}, ""
}

// leftIn: the door is closed and the step of its last change ended without
// taking 1925 out (the reason in outcome; "" when it found nothing to take
// out then and 1925 was let in later).
func (f *dbmFirewallFollow) leftIn() (bool, string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.side == dbmSideOut && f.gen > 0 && f.gen <= f.ended && !f.running, f.outcome
}

// dbmFirewallFollowUp is the door's step at a beat (the door's timer, each
// try of the start's stop, and the beat of a door that never runs; never a
// read route or a person's polling). It reads the door's side; while the
// door listens, or the last reading shows nothing to take out, the change's
// follow-up ends at once; otherwise, past the start's quiet and the retry's
// wait, one try runs in the background.
func (p *Panel) dbmFirewallFollowUp(now time.Time) {
	f := &p.dbManager.fwFollow
	f.observe(p.dbManagerListenerView())
	seen := dbmFirewallObserved(p, context.Background())
	f.mu.Lock()
	gen := f.gen
	due := false
	switch {
	case gen <= f.ended || f.running:
	case f.side != dbmSideOut:
		// The door listens: the panel never lets 1925 in by itself.
		f.ended, f.outcome = gen, ""
	case seen == dbToolsFirewallOff || seen == dbToolsFirewallNotApplied:
		// Nothing to take out.
		f.ended, f.outcome = gen, ""
	case f.heldLocked(now):
		// The tool's removal through the panel, whose own sync follows
		// (fix round 4): no try now, nothing counted, nothing logged.
	case f.started.IsZero() || now.Sub(f.started) < dbmFirewallStartQuiet || now.Before(f.next):
	default:
		due, f.running = true, true
	}
	f.mu.Unlock()
	if due {
		p.dbManager.background(func() { p.dbmFirewallTry(gen, now) })
	}
}

// dbmFirewallTry is one try of the step: on a quiet server, under the
// background lease taken without waiting, the narrowed take-out.
func (p *Panel) dbmFirewallTry(gen uint64, now time.Time) {
	f := &p.dbManager.fwFollow
	found := dbmTakeOutNotRun
	var cause error
	defer func() {
		// Fix round 4 of S3 (decision 4): a try that could not run while a
		// sync took 1925 out meanwhile, or while the tool's removal holds the
		// step for the operation's own sync, is no try: not counted, not
		// logged.
		seenNow := ""
		if found != dbmTakeOutDone && found != dbmTakeOutDiffers {
			seenNow = dbmFirewallObserved(p, context.Background())
		}
		f.mu.Lock()
		f.running = false
		current := gen == f.gen && gen > f.ended
		exhausted, first, back := false, false, false
		switch {
		case found == dbmTakeOutDone, found == dbmTakeOutDiffers:
		case seenNow == dbToolsFirewallOff || seenNow == dbToolsFirewallNotApplied:
			if current {
				f.ended, f.outcome = gen, ""
			}
			found = dbmTakeOutNone
		case f.heldLocked(time.Now()):
			found = dbmTakeOutNone
		}
		switch found {
		case dbmTakeOutNone:
		case dbmTakeOutDone:
			if gen > f.ended {
				f.ended, f.outcome = gen, ""
			}
			back = f.logged
			f.logged = false
		case dbmTakeOutDiffers:
			if gen > f.ended {
				f.ended, f.outcome = gen, dbmTakeOutDiffers
			}
			back = f.logged
			f.logged = false
		default:
			if current {
				f.tries++
				f.next = now.Add(dbmFirewallRetry)
				if f.tries >= dbmFirewallTries {
					f.ended, f.outcome, exhausted = gen, dbmTakeOutExhausted, true
				}
			}
			first = !f.logged
			f.logged = true
		}
		f.mu.Unlock()
		switch {
		case found == dbmTakeOutDiffers:
			log.Printf("[dbmanager] the database tool's door is closed and CelikPanel's firewall still lets port %d in, but the firewall also differs from CelikPanel's own rules in other ports, so the panel changes nothing (the administrator's note names the Firewall page)", panellisten.DBManagerPort)
		case exhausted:
			log.Printf("[dbmanager] CelikPanel's firewall still lets port %d in for the database tool's closed door after %d tries; the panel stops trying (the administrator's note names the Firewall page)", panellisten.DBManagerPort, dbmFirewallTries)
		case first && cause != nil:
			log.Printf("[dbmanager] the panel could not take port %d out of CelikPanel's firewall for the database tool's closed door yet: %v; it tries again in %s, at most %d times", panellisten.DBManagerPort, cause, dbmFirewallRetry, dbmFirewallTries)
		case first:
			log.Printf("[dbmanager] the panel could not take port %d out of CelikPanel's firewall for the database tool's closed door yet: the server was busy; it tries again in %s, at most %d times", panellisten.DBManagerPort, dbmFirewallRetry, dbmFirewallTries)
		case back:
			log.Printf("[dbmanager] the panel's firewall step for the database tool's door on port %d ran again", panellisten.DBManagerPort)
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
	defer release()
	found, cause = dbmFirewallTakeOut(p, ctx)
	if cause != nil {
		found = dbmTakeOutNotRun
	}
}

// dbmFirewallTakeOutLocked is the narrowed step; its caller holds the
// panel's mutation lease. Under CelikPanel's firewall lock it reads the
// firewall and CelikPanel's own rules, and applies those rules only when
// the firewall is on, lets 1925 in, the rules leave it out, and the applied
// port set equals them except for 1925 - so exactly that port leaves and
// nothing is ever added. Anything else changes nothing.
func (p *Panel) dbmFirewallTakeOutLocked(ctx context.Context) (string, error) {
	if _, err := panelMutationBinding(ctx); err == nil {
		return "", errFirewallNestedMutation
	}
	panelFirewallMu.Lock()
	defer panelFirewallMu.Unlock()
	doorGen := p.dbManager.fwFollow.generation()
	status, err := dbmFirewallRead(p, ctx)
	if err != nil {
		return "", fmt.Errorf("read firewall status: %w", err)
	}
	p.dbmFirewallSaw(dbmFirewallStateOf(status), time.Now())
	if !status.Enabled || !slices.Contains(status.TCPPorts, panellisten.DBManagerPort) {
		return dbmTakeOutDone, nil
	}
	tcp, udp, err := p.desiredFirewallPortsWith(&status)
	if err != nil {
		return "", err
	}
	if slices.Contains(tcp, panellisten.DBManagerPort) {
		// The door listens again, or is getting ready with the rule it had:
		// not the step's to take out.
		return dbmTakeOutDone, nil
	}
	if !dbmFirewallOnlyPortExtra(status, tcp, udp) {
		return dbmTakeOutDiffers, nil
	}
	commitment, err := mutationpayload.CanonicalFirewallApply(true, false, tcp, udp)
	if err != nil {
		return "", fmt.Errorf("canonicalize firewall policy: %w", err)
	}
	out, err := p.applyCanonicalFirewallV2(ctx, "firewall_sync", commitment)
	if err != nil {
		return "", fmt.Errorf("apply firewall policy: %w", err)
	}
	if out.Error != "" {
		return "", fmt.Errorf("apply firewall policy: %s", out.Error)
	}
	p.dbmFirewallSaw(dbToolsFirewallNotApplied, time.Now())
	p.dbManager.fwFollow.cover(doorGen)
	log.Printf("[dbmanager] the database tool's door is closed, so CelikPanel's firewall no longer lets port %d in (only that port changed)", panellisten.DBManagerPort)
	return dbmTakeOutDone, nil
}

// dbmFirewallOnlyPortExtra: the applied ports are exactly the desired ones
// plus 1925 (TCP beside the SSH ports the Agent always keeps; UDP), so
// applying the desired ones changes that one port and nothing else.
func dbmFirewallOnlyPortExtra(status FirewallStatusResp, desiredTCP, desiredUDP []int) bool {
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
	var applied []int
	for _, port := range status.TCPPorts {
		if port != panellisten.DBManagerPort {
			applied = append(applied, port)
		}
	}
	return slices.Contains(status.TCPPorts, panellisten.DBManagerPort) &&
		slices.Equal(set(applied), set(desiredTCP, status.SSHPorts)) && slices.Equal(set(status.UDPPorts), set(desiredUDP))
}

// dbmFirewallOffWords is the administrator's note while the tool is installed
// and CelikPanel's firewall is off (brief item 2; the planner's addition of
// 13 December 2026): information beside the state, never a state, because
// the panel cannot see the owner's own firewall.
var dbmFirewallOffWords = dbmWordsOut{
	EN: "CelikPanel's firewall is off on this server, so the panel does not open port 1925 for the database tool. If the server has a firewall of its own, the server's owner lets TCP port 1925 in there; otherwise the tool cannot be reached from browsers.",
	TR: "Bu sunucuda CelikPanel'in güvenlik duvarı kapalı; bu yüzden panel veritabanı aracı için 1925 portunu açmaz. Sunucunun kendi güvenlik duvarı varsa sunucunun sahibi orada TCP 1925 portuna izin verir; yoksa araca tarayıcılardan ulaşılamaz.",
}

// dbmFirewallLetInWords is the administrator's note while the door listens,
// CelikPanel's firewall is on and does not let 1925 in (fix round 2 of S3,
// decision 1): shown together with "ready", with the action beside it.
var dbmFirewallLetInWords = dbmWordsOut{
	EN: "The database tool is on, but CelikPanel's firewall does not let port 1925 in, so browsers cannot reach it. Press 'Let port 1925 in'.",
	TR: "Veritabanı aracı çalışıyor, ama CelikPanel'in güvenlik duvarı 1925 portuna izin vermiyor; bu yüzden tarayıcılar araca ulaşamıyor. '1925 portuna izin ver' düğmesine basın.",
}

// dbmFirewallLeftInWords is the administrator's note while the door is
// closed (not getting ready), CelikPanel's firewall is on and still lets 1925
// in, and the door's step did not take it out because the firewall differs
// from CelikPanel's own rules in more than that port (or 1925 was let in
// after the step); dbmFirewallLeftInTriedWords when its tries were used up.
var dbmFirewallLeftInWords = dbmWordsOut{
	EN: "The database tool's door is closed, but CelikPanel's firewall still lets port 1925 in. The panel does not change the firewall by itself here, so that changes made to it on this server are kept. Apply CelikPanel's rules on the Firewall page; then port 1925 is closed.",
	TR: "Veritabanı aracının kapısı kapalı, ama CelikPanel'in güvenlik duvarı hâlâ 1925 portuna izin veriyor. Bu sunucuda güvenlik duvarında yapılan değişiklikler korunsun diye panel burada onu kendiliğinden değiştirmez. Güvenlik duvarı sayfasında CelikPanel'in kurallarını uygulayın; o zaman 1925 portu kapanır.",
}

var dbmFirewallLeftInTriedWords = dbmWordsOut{
	EN: "The database tool's door is closed, but CelikPanel's firewall still lets port 1925 in: the panel tried to take it out and could not. The reason is in the panel's log: sudo journalctl -u celikpanel-panel. Apply CelikPanel's rules on the Firewall page; then port 1925 is closed.",
	TR: "Veritabanı aracının kapısı kapalı, ama CelikPanel'in güvenlik duvarı hâlâ 1925 portuna izin veriyor: panel onu kaldırmayı denedi ve başaramadı. Nedeni panelin günlüğünde: sudo journalctl -u celikpanel-panel. Güvenlik duvarı sayfasında CelikPanel'in kurallarını uygulayın; o zaman 1925 portu kapanır.",
}

// dbmFirewallNote is the note for the administrator and the action it offers
// (nil and "" for anyone else), from CelikPanel's firewall as last read (the
// door's timer, or a sync the panel itself just made; never a call made
// here):
//   - the firewall is off and the tool is installed: the "firewall is off"
//     note, no action;
//   - the door listens and the firewall does not let 1925 in: "Let port 1925
//     in";
//   - the door is closed (not getting ready), the firewall still lets 1925 in
//     and the door's step ended without taking it out: the Firewall page.
func (p *Panel) dbmFirewallNote(ctx context.Context, admin, installed bool) (*dbmWordsOut, string) {
	if !admin {
		return nil, ""
	}
	seen := dbmFirewallObserved(p, ctx)
	view := p.dbManagerListenerView()
	listening := view.State == dbmListenerListening
	switch {
	case seen == dbToolsFirewallOff:
		if installed {
			note := dbmFirewallOffWords
			return &note, ""
		}
	case listening && seen == dbToolsFirewallNotApplied:
		note := dbmFirewallLetInWords
		return &note, dbmFirewallActionLetIn
	case !listening && view.Code != string(dbmCodeStarting) && seen == dbToolsFirewallApplied:
		left, outcome := p.dbManager.fwFollow.leftIn()
		if !left {
			break
		}
		note := dbmFirewallLeftInWords
		if outcome == dbmTakeOutExhausted {
			note = dbmFirewallLeftInTriedWords
		}
		return &note, dbmFirewallActionPage
	}
	return nil, ""
}

// dbmFirewallStateOf is what a firewall read says about port 1925.
func dbmFirewallStateOf(status FirewallStatusResp) string {
	switch {
	case !status.Enabled:
		return dbToolsFirewallOff
	case slices.Contains(status.TCPPorts, panellisten.DBManagerPort):
		return dbToolsFirewallApplied
	}
	return dbToolsFirewallNotApplied
}

// dbmFirewallSaw keeps a reading of CelikPanel's firewall: the door's
// timer's, or what a sync the panel itself just made applied (so a
// successful turn-on or "Let port 1925 in" never leaves a stale note).
func (p *Panel) dbmFirewallSaw(state string, at time.Time) {
	seen := &p.dbManager.fwSeen
	seen.mu.Lock()
	seen.state, seen.at = state, at
	seen.mu.Unlock()
}

// dbmFirewallApplied is what a successful sync left in CelikPanel's
// firewall as far as 1925 goes.
func (p *Panel) dbmFirewallApplied(enabled bool, tcp []int) {
	state := dbToolsFirewallOff
	if enabled {
		state = dbToolsFirewallNotApplied
		if slices.Contains(tcp, panellisten.DBManagerPort) {
			state = dbToolsFirewallApplied
		}
	}
	p.dbmFirewallSaw(state, time.Now())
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
// most once a minute, by a door that started: while the tool is installed as
// far as the door knows (it listens, or the Agent's last reading answered
// installed), and while the door is closed after a change and the last
// reading may still show 1925 let in (fix round 2 of S3, decision 1: the
// step and the note read it).
func (p *Panel) dbmFirewallRefresh(now time.Time) {
	f := &p.dbManager.fwFollow
	f.mu.Lock()
	started := !f.started.IsZero()
	closedAfterChange := f.side == dbmSideOut && f.gen > 0
	f.mu.Unlock()
	seen := &p.dbManager.fwSeen
	seen.mu.Lock()
	due := seen.at.IsZero() || now.Sub(seen.at) >= dbmFirewallSeenFresh
	maybeIn := seen.state != dbToolsFirewallOff && seen.state != dbToolsFirewallNotApplied
	seen.mu.Unlock()
	if !started || !due {
		return
	}
	if !p.dbmReadInstalled(p.dbmDoorListening()) && !(closedAfterChange && maybeIn) {
		return
	}
	state := dbToolsFirewallUnknown
	if status, err := dbmFirewallRead(p, context.Background()); err == nil {
		state = dbmFirewallStateOf(status)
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
