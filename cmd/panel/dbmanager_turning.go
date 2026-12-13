package main

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"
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
//   - port 1925 in CelikPanel's firewall: in the set while the tool is
//     installed, unless the door is KNOWN to be unable to use the port (the
//     1924 rule of slice B1: a site or another program holds it, the site
//     check cannot be read, no HTTPS, no screens); nothing is synced in the
//     background, and the saved ruleset's format does not change (the
//     Agent's snapshot carries the port like any other);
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
		if view.Code == "" || view.Code == string(dbmCodeOff) || view.Code == string(dbmCodeStarting) {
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

// dbmDoorSettled: the door listens, or it is closed for a reason other than
// "not installed yet" or "starting" (a reason the card names).
func (p *Panel) dbmDoorSettled() bool {
	view := p.dbManagerListenerView()
	if view.State == dbmListenerListening {
		return true
	}
	switch view.Code {
	case "", string(dbmCodeOff), string(dbmCodeStarting):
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

// dbmRefusalBody is apiErrorBody with the state of design decision 1.
type dbmRefusalBody struct {
	Error   string       `json:"error"`
	Code    string       `json:"code"`
	Reason  string       `json:"reason,omitempty"`
	Details []string     `json:"details,omitempty"`
	State   *dbmStateOut `json:"state,omitempty"`
}

// ---- port 1925 in CelikPanel's firewall ----

// dbmDoorCannotUsePort: the door is KNOWN to be unable to use port 1925, so
// CelikPanel's firewall leaves it out (whatever holds the port is never
// opened to the internet through the tool's entry): the panel's own port is
// 1925, a site or another program holds it, the site check cannot be read,
// no HTTPS, no screens, or the panel's own call policy refuses the tool's
// service calls. While the door listens it can. In the other states (just
// turned on, starting, a state read that failed) a Node.js site recorded on
// 1925, or a site check that cannot be read, keeps it out; otherwise the
// port is let in, as for 1924.
func (p *Panel) dbmDoorCannotUsePort() bool {
	if p == nil {
		return false
	}
	if panelPort() == panellisten.DBManagerPort {
		return true
	}
	view := p.dbManagerListenerView()
	if view.State == dbmListenerListening {
		return false
	}
	switch view.Code {
	case string(dbmCodePortInUse), string(dbmCodePortSite), string(dbmCodePortUnchecked),
		string(dbmCodeNotHTTPS), string(dbmCodeNoScreens), string(dbmCodePlatformRefused):
		return true
	}
	name, err := p.nodeSiteOnPort(panellisten.DBManagerPort)
	return err != nil || name != ""
}

// dbmFirewallOffWords is the administrator's note while the tool is installed
// and CelikPanel's firewall is off (brief item 2; the planner's addition of
// 13 December 2026): information beside the state, never a state, because
// the panel cannot see the owner's own firewall.
var dbmFirewallOffWords = dbmWordsOut{
	EN: "CelikPanel's firewall is off on this server, so the panel does not open port 1925 for the database tool. If the server has a firewall of its own, the server's owner lets TCP port 1925 in there; otherwise the tool cannot be reached from browsers.",
	TR: "Bu sunucuda CelikPanel'in güvenlik duvarı kapalı; bu yüzden panel veritabanı aracı için 1925 portunu açmaz. Sunucunun kendi güvenlik duvarı varsa sunucunun sahibi orada TCP 1925 portuna izin verir; yoksa araca tarayıcılardan ulaşılamaz.",
}

// dbmFirewallNote is the note for the administrator: nil unless the tool is
// installed (the door listens or is turning on) and CelikPanel's firewall
// reads off. The firewall is read at most once a minute (read only), never
// for anyone but the administrator.
func (p *Panel) dbmFirewallNote(ctx context.Context, admin, installed bool) *dbmWordsOut {
	if !admin || !installed {
		return nil
	}
	if dbmFirewallObserved(p, ctx) != dbToolsFirewallOff {
		return nil
	}
	note := dbmFirewallOffWords
	return &note
}

// dbmFirewallObserved is CelikPanel's firewall's state (the 1924 card's
// one-minute read); swapped by tests.
var dbmFirewallObserved = func(p *Panel, ctx context.Context) string {
	readCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	return p.dbToolsFirewallObserved(readCtx)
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
