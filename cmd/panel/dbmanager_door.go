package main

import (
	"context"
	"crypto/subtle"
	"crypto/tls"
	"errors"
	"io"
	"io/fs"
	"log"
	"mime"
	"net"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/alicelik/celikpanel/internal/languages"
	"github.com/alicelik/celikpanel/internal/panellisten"
	"github.com/alicelik/celikpanel/internal/transport"
)

// The database tool's door on port 1925 (slice S2b, part A, 11 December
// 2026; design docs/DBMANAGER-JOIN-DESIGN.md B.1-B.11 with the amendment of
// 10 December 2026).
//
// A second listener beside the database tools' door (1924), with its own
// state, cookie and routes; it shares the present door's pass mint and hash,
// its client-address and host-name rules, its admission (admitDBToolsRequest
// with toolsDoor/toolsDoorUse under the fixed path dbmAdmissionPath, so no
// tool path reaches the path-dependent gates) and its ended-record bound. The
// name celikdbmanager is never in dbToolNames: 1924 never routes it.
//
//   - It binds only when the build carries the tool's screens
//     (dbManagerScreens), the panel is on HTTPS, the Agent's DBManager.State
//     reads the tool installed, the panel's own port is not 1925 and no
//     Node.js site is recorded on 1925 (a site there keeps it; the door stays
//     closed with DBM_PORT_SITE). A release build (make dist) carries the
//     screens and the program, so on every released server the door's start
//     and its 30-second reading of State run; what keeps the door shut there
//     is that no panel route offers the tool's Install (the catalogue hides
//     it), so State reads it not installed and nothing binds.
//   - Enter (POST, the pass in the body) makes the window record, registers it
//     (part B's seam) and answers 303 to /#s=<start code>; the screens trade
//     the start code once for the window key (POST /.celikpanel/start). The
//     key is kept hashed; it chooses the window, the cookie
//     __Host-celikpanel_dbm names the browser's set of windows, and both are
//     needed, from the client address the window was opened from.
//   - One rule for errors: an answer marked X-CelikPanel-Door: 1 with status
//     429, or 503 with Retry-After, is passing; every other error status
//     means the window is over, and the door has ended the window the request
//     named before it writes that answer (dbmRefuse). A request that names no
//     window (no key, an unknown key) or that is refused before its key is
//     read (another site, another origin of this site, a service worker) ends
//     nothing: it is not the window's own page, whose requests are always
//     same-origin and carry its key.
//
// Nothing here logs an address, a key, a pass, a start code, a binding or a
// cookie.
//
// Veritabanı aracının 1925 numaralı porttaki kapısı: yalnız ekranlar
// derlemedeyse, panel HTTPS ise ve araç kuruluysa dinler; her pencerenin
// kendi anahtarı vardır; kapının işaretli bir hata yanıtı ya geçicidir (429,
// ya da Retry-After ile 503) ya da kapı pencereyi önce kapatmıştır.

const (
	dbmCookieName    = "__Host-celikpanel_dbm"
	dbmPrefix        = "/.celikpanel/"
	dbmEnterPath     = "/.celikpanel/enter"
	dbmStartPath     = "/.celikpanel/start"
	dbmEndPath       = "/.celikpanel/end"
	dbmActivityPath  = "/.celikpanel/activity"
	dbmStatePath     = "/.celikpanel/state"
	dbmBackPath      = "/.celikpanel/back"
	dbmPingPath      = "/.celikpanel/ping"
	dbmEndedPath     = "/.celikpanel/ended"
	dbmAPIPrefix     = "/api/v1/"
	dbmPresencePath  = "/api/v1/presence"
	dbmWindowHeader  = "X-CDM-Window"
	dbmStartHeader   = "X-CDM-Start"
	dbmBindingHeader = "X-CDM-Binding"
	// dbmAdmissionPath: every 1925 request is admitted under this fixed path
	// (design B.2), as the 1924 door admits under /dbtool/<tool>/.
	dbmAdmissionPath = "/dbtool/celikdbmanager/"

	// dbmStartLife: a start code lives 60 seconds and is accepted once.
	dbmStartLife = 60 * time.Second
	// dbmWindowIdleMax: the tool takes at most 4 h of idle (design C.4).
	dbmWindowIdleMax = 14280 * time.Second
	// dbmWindowLife: a window's longest life; each window's own is at most
	// the panel session's remaining life at enter (design C.4, part C).
	dbmWindowLife = 24 * time.Hour
	// dbmInFlightPerWindow: requests in flight per window (design B.6).
	dbmInFlightPerWindow = 8
	// dbmBodyMax: the tool's 1 MiB bound with 64 KiB headroom (design B.6).
	dbmBodyMax = 1<<20 + 64<<10
	// dbmDoorReadMargin: the door's listener's ReadTimeout is
	// dbmProxyDeadline plus this, so that the listener's read deadline is
	// never the earlier time; the panel's own servers keep their 5 minutes
	// (fix round 3). Fix round 4: with Go 1.26.5 a read deadline that passed
	// while the handler ran did not end an HTTP/1.1 request whose body was
	// read (checked 12 December 2026), so the read deadline bounds the reading
	// of a request, not the wait for its answer.
	dbmDoorReadMargin = 15 * time.Second
	// dbmTouchDeadline: the control calls' deadline (design C.4).
	dbmTouchDeadline = 15 * time.Second
	// dbmFormMax bounds the enter and end forms.
	dbmFormMax = 1024
	// dbmRebindEvery bounds the binds ensureDBManagerDoor makes.
	dbmRebindEvery = 10 * time.Second
)

// dbmProxyDeadline: one total deadline per proxied request (design B.6), and
// the one time at which the door gives up on an instance's answer: nothing
// else in the door's way to an instance cuts a request earlier (fix round 4,
// after the real-system step of 12 December 2026; TestDBManagerGivesUpAtOneTime
// holds it on HTTP/1.1 and HTTP/2). It stays above the tool's own longest
// bounded request: a structure change or a definition run gets 300 s for its
// statement inside a 330 s request, and since the tool's v0.1.0-beta.6 a
// commit's answer is waited for up to 15 s past that, 345 s in all; so the
// tool's own answer comes before the door's cut and the page can say whether
// the change finished (fix round 3; 23 December 2026: 345 s became 360 s).
// A variable only so a test can shorten it.
var dbmProxyDeadline = 360 * time.Second

// dbmRegisterDeadline: the registration's one total deadline (design C.3:
// connect, write, read); a variable only so tests can shorten it.
var dbmRegisterDeadline = 20 * time.Second

// dbManagerScreens are the tool's screens (design E.2): the pinned release's
// screens/ folder in a release build (dbmanager_screens_carried.go, built
// with the carrying tag by make dist), nil in every other build; tests give a
// small stand-in. With no screens the door is never bound.
var dbManagerScreens fs.FS

// dbmPass is the 1925 door's own pass record (design B.2): the shared mint
// (dbToolsRandom, dbToolsHash, single use, 60 s, bound to the panel session,
// the user and the host) with the database the target function chose at
// mint time. Enter takes everything from the record; its body carries only t.
type dbmPass struct {
	sessionHash    string
	userID         int
	host           string
	domainID       int64
	databaseID     int64
	databaseUserID int64
	// subscription is the target's subscription at mint time: an open pass
	// keeps its instance from the unused stop (part C, design D.5).
	subscription int64
	expires      time.Time
	// language is the panel page's interface language when it asked for the
	// pass ("en" or "tr"; slice S3, the planner's decision 3): the tool's
	// pages are registered in it. "" when the page did not send one: enter
	// then falls back to the browser's Accept-Language.
	language string
	// look and style are how the panel page looked when it asked for the
	// pass: a listed word each, or "" (dbmanager_look.go).
	look, style string
}

// dbmPassLanguage is the language the tool is registered in for this pass.
func dbmPassLanguage(pass dbmPass, r *http.Request) string {
	if pass.language == "en" || pass.language == "tr" {
		return pass.language
	}
	// The tool speaks English and Turkish only.
	if languages.Offered(r.Header.Get("Accept-Language")) == "tr" {
		return "tr"
	}
	return "en"
}

// dbmSet is a browser's set of windows, named by the door's cookie.
type dbmSet struct {
	panelSessionHash string
	userID           int
	panelUser        string
	host             string
	// panelPort is the panel port recorded at the set's first enter (the
	// Origin's port when one was sent, otherwise the panel's own), for
	// /.celikpanel/back (design B.11).
	panelPort int
	created   time.Time
}

// dbmWindow is one window: one database as one user, with its own key.
type dbmWindow struct {
	id               string
	setHash          string
	panelSessionHash string
	userID           int
	host             string
	client           string
	target           dbmTarget
	binding          string
	// live: the registration succeeded; keyHash: the start code was traded.
	live     bool
	keyHash  string
	created  time.Time
	lastUse  time.Time
	inFlight int
	// Part C: remote is the address the window was entered from (the
	// sweep's check of the administrators' address list); expires is the end
	// of its registered life (design C.4); held: the sweep could not check
	// it, so no request of it passes until a sweep can (design C.5, passing);
	// stopped: its subscription's instance was stopped while it registered.
	remote  string
	expires time.Time
	held    bool
	stopped bool
	// Fix round 1 (11 December 2026): idle is the window's own idle, fixed at
	// enter (a later change of the panel's idle setting applies to windows
	// opened after it); databases is the list registered with it (the sweep
	// recomputes it); epoch is its subscription's stop count when its
	// registration connected (a confirmed stop since covers its end); traded
	// is when its start code was traded and named that a key-bearing request
	// named it since; dialFails counts the dials to its instance that failed
	// in a row.
	idle      time.Duration
	databases []string
	epoch     int64
	traded    time.Time
	named     bool
	dialFails int
	// admin: the window's person (the caller at enter, the account acted as
	// under Log in as) is the panel's administrator, who alone reads the
	// administrator's copy of the words (fix round 2).
	admin bool
}

// dbmUnnamedLife: a started window that no request carrying its key named
// within this time ends (its key went to a page that does not use it).
const dbmUnnamedLife = 60 * time.Second

// dbmDialFailsMax: dials to a window's instance that fail in a row (its HTTP
// socket, or its control socket at a touch) before the subscription's windows
// end as not reachable; one failure stays passing.
const dbmDialFailsMax = 2

// lifeEnd is the end of the window's life (24 hours after enter for a
// record made without one).
func (w *dbmWindow) lifeEnd() time.Time {
	if w.expires.IsZero() {
		return w.created.Add(dbmWindowLife)
	}
	return w.expires
}

type dbmStart struct {
	windowID string
	expires  time.Time
}

// dbManagerState is the door's memory; the zero value is ready. Nothing of
// it is stored on disk: a restart ends every window (and the panel's start
// stops every instance, design C.6, part C).
type dbManagerState struct {
	mu       sync.Mutex
	instance string
	passes   map[string]dbmPass
	sets     map[string]*dbmSet
	windows  map[string]*dbmWindow
	keys     map[string]string
	starts   map[string]dbmStart
	ended    map[string]dbToolsEnded

	limitersOnce                               sync.Once
	enterLimiter, anonLimiter, activityLimiter *rateLimiter

	listener dbmListenerState
	seams    dbmSeams

	// Part B (design C.1-C.3): what the Agent reported at each subscription's
	// last Prepare, the last enter refusal per (panel session, database), the
	// pass route's limiter and K, the key of the registration's opaque values
	// (made at the first use in this panel process, kept in memory only).
	prepared map[int64]dbmPrepared
	refusals map[dbmRefusalKey]dbmEnterRefusal
	passOnce sync.Once
	passes20 *rateLimiter
	k        []byte

	proxyOnce sync.Once
	proxy     http.Handler

	// Part C (design C.4-C.6, dbmanager_ends.go): what the door knows of each
	// subscription's instance (its owed ends, a stop owed or under way, its
	// last activity) and the door's own timer.
	subs map[int64]*dbmSubState
	run  dbmRun

	// Fix round 1 (11 December 2026): removing counts the tool's removals
	// under way (passes and enters are refused meanwhile); flights are the
	// Prepares under way, one per subscription, each counting the Opens that
	// wait for it (fix round 2); audited keeps when a refused press was last
	// audited.
	removing int
	flights  map[int64]*dbmPrepareFlight
	audited  map[dbmAuditKey]time.Time

	// Fix round 2: shut is set when the door stops listening (the panel's
	// clean stop, the tool found not installed, the listener lost) before
	// any window of that close is ended, and cleared when it listens again.
	// While it is set, or a removal is marked, nothing registers with the
	// tool and no window goes live (registrationClosed).
	shut atomic.Bool

	// Fix round 4 (after the real-system step of 12 December 2026): the one
	// read of the installation that dials finding no instance share
	// (dbmToolGoneAtDial).
	atDial dbmInstalledAtDial

	// Slice S3 (13 December 2026): kick asks the door's goroutine for a beat
	// now (dbmKick, after the tool was turned on or off); turned is the
	// tool's turning on or off as the card and Components read it
	// (dbmanager_turning.go); agentState is the Agent's last full answer
	// about the tool, read by the timer's beat (never by a page load).
	kickOnce   sync.Once
	kick       chan struct{}
	turned     dbmTurned
	agentState dbmAgentReading
	// Fix round 1 of S3 (decisions 1 and 5): fwFollow is the door's firewall
	// sync (port 1925 follows the door); fwSeen is CelikPanel's firewall as
	// the door's timer last read it (the administrator's note reads only it).
	fwFollow dbmFirewallFollow
	fwSeen   dbmFirewallSeen

	// "Enter current password" (13 December 2026, dbmanager_current_password.go):
	// its limits and the one check at a time per database user.
	currentPassword dbmCurrentPasswordGuard
}

// registrationClosed: the door is closing or does not listen, or the tool is
// being removed (fix round 2). Asked immediately before each registration is
// sent to the tool and when a registered window would go live.
func (s *dbManagerState) registrationClosed() bool {
	return s.shut.Load() || s.removingNow()
}

func (s *dbManagerState) limiters() (enter, anon, activity *rateLimiter) {
	s.limitersOnce.Do(func() {
		// The present door's figures (dbtool_gate.go limiters, activity.get).
		s.enterLimiter = newRateLimiter(30, 5*time.Minute)
		s.anonLimiter = newRateLimiter(120, 5*time.Minute)
		s.activityLimiter = newRateLimiter(10, time.Minute)
	})
	return s.enterLimiter, s.anonLimiter, s.activityLimiter
}

// dbmEnd is one end call owed after a window ended (sent outside the lock).
// epoch is the subscription's stop count when the window's registration
// connected: a stop confirmed since covers it (dbmanager_ends.go).
type dbmEnd struct {
	subscription int64
	binding      string
	epoch        int64
}

// mintPass keeps a new 1925 pass, hashed, and returns it (part B's pass route
// calls it with the target function's values). At most
// dbToolsPassesPerSession open passes per panel session, as the 1924 door.
// It forgets expired passes and ends no window: the sweep is the timer's.
func (s *dbManagerState) mintPass(pass dbmPass, now time.Time) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	open := 0
	for key, kept := range s.passes {
		if !now.Before(kept.expires) {
			delete(s.passes, key)
			continue
		}
		if kept.sessionHash == pass.sessionHash {
			open++
		}
	}
	if open >= dbToolsPassesPerSession {
		return "", errDBToolsTooManyPasses
	}
	value, err := dbToolsRandom()
	if err != nil {
		return "", err
	}
	if s.passes == nil {
		s.passes = map[string]dbmPass{}
	}
	pass.expires = now.Add(dbToolsPassLife)
	s.passes[dbToolsHash(value)] = pass
	return value, nil
}

// takePass removes the pass and returns it when it was open: a pass is
// redeemed at most once, whatever the redemption's outcome.
func (s *dbManagerState) takePass(value string, now time.Time) (dbmPass, bool) {
	if value == "" || len(value) > 128 {
		return dbmPass{}, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	key := dbToolsHash(value)
	pass, ok := s.passes[key]
	delete(s.passes, key)
	if !ok || !now.Before(pass.expires) {
		return dbmPass{}, false
	}
	return pass, true
}

// sweepLocked forgets expired passes, ends every window whose start code
// expired unused (it can never be reached: no page will ever hold its key)
// and every started window that no request carrying its key named within
// dbmUnnamedLife of its start (fix round 1: its key went to a page that does
// not use it). Its other checks of a started window are the sweep's
// (dbmanager_sweep.go). Only the door's timer and endWhere's recheck run it
// (dbmSweep); no request does. Each loop is linear in what it walks.
func (s *dbManagerState) sweepLocked(now time.Time) []dbmEnd {
	for key, pass := range s.passes {
		if !now.Before(pass.expires) {
			delete(s.passes, key)
		}
	}
	var ends []dbmEnd
	for key, start := range s.starts {
		if now.Before(start.expires) {
			continue
		}
		delete(s.starts, key)
		if window, ok := s.windows[start.windowID]; ok && window.keyHash == "" {
			ends = append(ends, s.endWindowLocked(start.windowID, dbmCodeOpenAgain, now, 0)...)
		}
	}
	used := make(map[string]bool, len(s.windows))
	for id, window := range s.windows {
		if window.keyHash != "" && !window.named && !window.traded.IsZero() && now.Sub(window.traded) >= dbmUnnamedLife {
			ends = append(ends, s.endWindowLocked(id, dbmCodeOpenAgain, now, 0)...)
			continue
		}
		used[window.setHash] = true
	}
	// A set without a window is forgotten a minute after it was made (an
	// enter that made it and then failed); its cookie is then replaced at
	// the next enter, with nothing to end.
	for hash, set := range s.sets {
		if now.Sub(set.created) >= dbmStartLife && !used[hash] {
			delete(s.sets, hash)
		}
	}
	return ends
}

// endWindowLocked ends one window and records why (for a started window,
// under its key's hash, told only to its set at its address). It returns the
// end call owed when the window was registered.
func (s *dbManagerState) endWindowLocked(id string, code dbmCode, now time.Time, minutes int) []dbmEnd {
	window, ok := s.windows[id]
	if !ok {
		return nil
	}
	delete(s.windows, id)
	if window.target.Subscription > 0 {
		// The unused stop counts five minutes from the last window's end.
		s.subLocked(window.target.Subscription).activity = now
	}
	for key, start := range s.starts {
		if start.windowID == id {
			delete(s.starts, key)
		}
	}
	if window.keyHash != "" {
		delete(s.keys, window.keyHash)
		s.ended = keepDBToolsEnded(s.ended, window.keyHash, dbToolsEnded{
			cause: dbToolsReason(code), at: now, minutes: minutes, client: dbmEndedClient(window.client, window.setHash),
			admin: window.admin, subscription: window.target.Subscription,
		}, now)
	}
	if window.binding == "" {
		return nil
	}
	return []dbmEnd{{subscription: window.target.Subscription, binding: window.binding, epoch: window.epoch}}
}

func dbmEndedClient(client, setHash string) string {
	return dbToolsHash("client:" + client + "\x00set:" + setHash)
}

// dbmEpochEnder is part C's end seam with the end's whole record (its epoch:
// a stop confirmed since covers it); the door uses it when the seam has it.
type dbmEpochEnder interface {
	EndFrom(end dbmEnd) error
}

// dbmSendEnds hands each end to part C's end seam; it never blocks a request
// (the seam queues; its production value refuses and nothing was registered).
func dbmSendEnds(s *dbManagerState, ends []dbmEnd) {
	ender := s.seams.end()
	for _, end := range ends {
		if epochs, ok := ender.(dbmEpochEnder); ok {
			_ = epochs.EndFrom(end)
			continue
		}
		_ = ender.End(end.subscription, end.binding)
	}
}

// endWindow ends one window by id and sends its end call.
func (s *dbManagerState) endWindow(id string, code dbmCode, minutes int) {
	dbmSendEnds(s, s.locked(func() []dbmEnd { return s.endWindowLocked(id, code, time.Now(), minutes) }))
}

// locked runs one section under the door's lock, released by defer whatever
// happens in it (fix round 1: a panic never leaves the lock held, so the
// panel's writers that call endWhere never wait behind the door).
func (s *dbManagerState) locked(section func() []dbmEnd) []dbmEnd {
	s.mu.Lock()
	defer s.mu.Unlock()
	return section()
}

// endSetLocked ends every window of a set and forgets the set.
func (s *dbManagerState) endSetLocked(setHash string, code dbmCode, now time.Time) []dbmEnd {
	var ends []dbmEnd
	for id, window := range s.windows {
		if window.setHash == setHash {
			ends = append(ends, s.endWindowLocked(id, code, now, 0)...)
		}
	}
	delete(s.sets, setHash)
	return ends
}

// liveHost: an open pass or a window was made for name.
func (s *dbManagerState) liveHost(name string, now time.Time) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, pass := range s.passes {
		if pass.host == name && now.Before(pass.expires) {
			return true
		}
	}
	for _, window := range s.windows {
		if window.host == name {
			return true
		}
	}
	return false
}

// dbmHostKnown: the host name is the panel's (the certificate's names, or the
// host of a live pass or window), as dbToolsHostKnown for 1924.
func (p *Panel) dbmHostKnown(name string, now time.Time) bool {
	if name == "" {
		return false
	}
	l := &p.dbManager.listener
	l.mu.Lock()
	names := l.names
	l.mu.Unlock()
	return dbToolsNameCovered(name, names) || p.dbManager.liveHost(name, now)
}

// dbmOriginOf is the door's origin for a host name: https://<host>:1925.
func dbmOriginOf(host string) string {
	return "https://" + net.JoinHostPort(host, strconv.Itoa(panellisten.DBManagerPort))
}

// dbmFetchSameOrigin: Sec-Fetch-Site same-origin or absent (the screens' own
// requests; a browser without fetch metadata is not refused for it).
func dbmFetchSameOrigin(r *http.Request) bool {
	values := r.Header.Values("Sec-Fetch-Site")
	if len(values) == 0 {
		return true
	}
	return len(values) == 1 && strings.EqualFold(strings.TrimSpace(values[0]), "same-origin")
}

// dbmOneValue is the one value of a header, or "" when it is absent,
// repeated or longer than 128 bytes.
func dbmOneValue(r *http.Request, name string) string {
	values := r.Header.Values(name)
	if len(values) != 1 || len(values[0]) > 128 {
		return ""
	}
	return strings.TrimSpace(values[0])
}

// dbmCookieValue is the one door cookie the request carries, or "" (none, or
// more than one).
func dbmCookieValue(r *http.Request) string {
	values := nonEmpty(cookieValues(r, dbmCookieName))
	if len(values) != 1 || len(values[0]) > 128 {
		return ""
	}
	return values[0]
}

// dbmRefuse is every refusal the door writes under /.celikpanel/ and
// /api/v1/, as JSON or as its page, and it keeps the one rule (design B.3, the
// amendment of 10 December 2026): a passing code is sent as 429, or as 503
// with Retry-After, and ends nothing; any other code is sent with status, and
// windowID (the window the request named, "" when none) is ended first.
func (p *Panel) dbmRefuse(w http.ResponseWriter, status int, code dbmCode, minutes int, windowID string, asJSON bool) {
	admin, subscription := p.dbManager.windowReader(windowID)
	p.dbmRefuseAs(w, status, code, minutes, windowID, asJSON, admin, subscription)
}

// dbmRefuseAs is dbmRefuse with the words' reader named: admin gives the
// administrator's copy of the words where a code has one (fix round 2), and
// subscription, when the door knows it (0 otherwise), lets that copy name the
// real units (fix round 3, D3).
func (p *Panel) dbmRefuseAs(w http.ResponseWriter, status int, code dbmCode, minutes int, windowID string, asJSON, admin bool, subscription int64) {
	if !admin && dbmShownCode(code, false) == dbmCodeNotAvailable {
		// Fix round 2 of S3 (decision 4): a reader who is not the
		// administrator cannot tell one cause behind the general code from
		// another by the answer's status, its refusal header or Retry-After
		// either: one status, the general code, no Retry-After.
		status = dbmGeneralStatus
		w.Header().Del("Retry-After")
		w.Header().Set("X-CelikPanel-Door-Refusal", string(dbmCodeNotAvailable))
		if windowID != "" {
			p.dbManager.endWindow(windowID, code, minutes)
		}
		if asJSON {
			writeDBManagerErrorJSON(w, status, code, minutes, admin, subscription)
			return
		}
		writeDBManagerPageAs(w, status, code, minutes, admin, subscription)
		return
	}
	if passing, ok := dbmCodePassing[code]; ok {
		status = passing
		if status == http.StatusServiceUnavailable {
			w.Header().Set("Retry-After", "5")
		} else if w.Header().Get("Retry-After") == "" {
			w.Header().Set("Retry-After", "60")
		}
	} else {
		if dbmStatusPassing(status, "x") {
			// A status the rule reads as passing is never sent with an end.
			status = http.StatusForbidden
		}
		w.Header().Del("Retry-After")
		if windowID != "" {
			p.dbManager.endWindow(windowID, code, minutes)
		}
	}
	if asJSON {
		writeDBManagerErrorJSON(w, status, code, minutes, admin, subscription)
		return
	}
	writeDBManagerPageAs(w, status, code, minutes, admin, subscription)
}

// windowReader: whether the window's person is the panel's administrator
// (recorded at enter), and the window's subscription; false and 0 for "" and
// for a window that is gone.
func (s *dbManagerState) windowReader(id string) (bool, int64) {
	if id == "" {
		return false, 0
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	window, ok := s.windows[id]
	if !ok {
		return false, 0
	}
	return window.admin, window.target.Subscription
}

// dbmNamedWindow is the live, started window the request's key names, with
// no other check: a refusal of a request from the window's own page ends it
// (dbmRefuse). "" when the request names none, and for a request that is not
// same-origin and carries fetch metadata (fix round 1: another site or
// another origin of this site never names a window, so it never ends one).
func (p *Panel) dbmNamedWindow(r *http.Request) string {
	key := dbmOneValue(r, dbmWindowHeader)
	if key == "" || !dbmFetchSameOrigin(r) {
		return ""
	}
	s := &p.dbManager
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.keys[dbToolsHash(key)]
}

// dbmUnknownCounted counts a request whose key or start code names no live
// window against the per-address limit (the screens' and the door's
// anonymous one); false when the address is over it (the caller answers the
// passing "too many").
func (p *Panel) dbmUnknownCounted(r *http.Request) bool {
	_, anon, _ := p.dbManager.limiters()
	return anon.allow(dbToolsClientKey(r.RemoteAddr))
}

// dbManagerHandler is the door's handler: its own, never DefaultServeMux. A
// panic in it is caught (dbmRecover) and the panel runs on.
func (p *Panel) dbManagerHandler() http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		w := &dbmWriter{ResponseWriter: rw, language: pageLanguage(r)}
		defer p.dbmRecover(w)
		// No service worker on the door's origin (design A): refused before
		// anything else; such a fetch carries no window key, so it ends
		// nothing.
		if r.Header.Get("Service-Worker") != "" {
			writeDBManagerPage(w, http.StatusForbidden, dbmCodeServiceWorker, 0)
			return
		}
		if !p.dbmHostKnown(dbToolsHostName(r.Host), time.Now()) {
			setDBToolsOwnHeaders(w.Header())
			setDBManagerDoorMark(w.Header())
			http.Error(w, "Misdirected Request", http.StatusMisdirectedRequest)
			return
		}
		requested := r.URL.Path
		api := requested == "/api" || strings.HasPrefix(requested, "/api/")
		door := requested == strings.TrimSuffix(dbmPrefix, "/") || strings.HasPrefix(requested, dbmPrefix)
		// The three refusals of an address the door does not serve (an
		// unclean path, /api outside /api/v1/, an unknown door path) end the
		// window they name only for a request of its own page: the fetch
		// check comes first (fix round 1), and another site, or another
		// origin of this site, ends nothing.
		notFound := func(asJSON bool) {
			if !dbmFetchSameOrigin(r) {
				p.dbmRefuse(w, http.StatusForbidden, dbmCodeCrossSite, 0, "", asJSON)
				return
			}
			p.dbmRefuse(w, http.StatusNotFound, dbmCodeNotFound, 0, p.dbmNamedWindow(r), asJSON)
		}
		if !dbToolsPathClean(r) {
			if api || door {
				notFound(api)
				return
			}
			writeDBManagerPage(w, http.StatusNotFound, dbmCodeNotFound, 0)
			return
		}
		switch {
		case strings.HasPrefix(requested, dbmAPIPrefix):
			p.serveDBManagerAPI(w, r)
		case api:
			notFound(true)
		case requested == dbmEnterPath:
			p.serveDBManagerEnter(w, r)
		case requested == dbmStartPath:
			p.serveDBManagerStart(w, r)
		case requested == dbmEndPath:
			p.serveDBManagerEnd(w, r)
		case requested == dbmActivityPath:
			p.serveDBManagerActivity(w, r)
		case requested == dbmStatePath:
			p.serveDBManagerState(w, r)
		case requested == dbmBackPath:
			p.serveDBManagerBack(w, r)
		case requested == dbmPingPath:
			// The card's reachability check: the present door's own.
			setDBManagerDoorMark(w.Header())
			p.serveDBToolsPing(w, r)
		case requested == dbmEndedPath:
			p.serveDBManagerEnded(w, r)
		case door:
			notFound(false)
		default:
			p.serveDBManagerScreen(w, r)
		}
	})
}

// dbmWriter is the door's outermost writer: every answer on the door's origin
// passes through it. It remembers whether the answer began, for dbmRecover,
// and it is the one place where a hold says whether its request was passed
// on (dbmMarkSent; the hold's words read the same mark, dbmAnswerWords), so
// no hold can be written without it.
type dbmWriter struct {
	http.ResponseWriter
	wrote bool
	// language is the one language of the door's own pages (pageLanguage).
	language string
	// sent is the door's note that this request was, or may have been,
	// handed to the tool: set by the proxy's client trace (dbmNoteSent) and
	// by an Open's registration (serveDBManagerEnter, dbmRefuseSeam); never
	// cleared, never taken from the request or from the tool's answer.
	sent atomic.Bool
	// fixed is the note as this answer reads it (sentForAnswer).
	fixOnce sync.Once
	fixed   bool
}

// sentForAnswer is the note read once for the answer being written, at the
// first of its hold's words (dbmAnswerWords) and its header (dbmMarkSent),
// and the same value for the other: the words and the header of one hold
// never disagree (alpha.169 lab, part 3).
func (w *dbmWriter) sentForAnswer() bool {
	w.fixOnce.Do(func() { w.fixed = w.sent.Load() })
	return w.fixed
}

func (w *dbmWriter) WriteHeader(code int) {
	if code >= 200 {
		if !w.wrote {
			dbmMarkSent(w.ResponseWriter.Header(), code, w.sentForAnswer())
		}
		w.wrote = true
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *dbmWriter) Write(body []byte) (int, error) {
	if !w.wrote {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(body)
}

func (w *dbmWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

// dbmMarkSent writes the door's X-CelikPanel-Door-Sent (dbmDoorSentHeader) on
// an answer about to be sent (design B.5, the amendments of 14 December
// 2026). An answer of the door's own (marked) that the one rule reads as
// passing, a hold (429, or 503 with Retry-After), carries it with exactly
// "1" when sent (the request was, or may have been, handed to the tool) and
// "0" otherwise (it certainly was not). Every other answer carries none: an
// end, a refusal, the general answer of a reader who is not the
// administrator, an answer of the tool passed through (never marked).
func dbmMarkSent(h http.Header, status int, sent bool) {
	value := dbmHoldMark(h, status, sent)
	if value == "" {
		h.Del(dbmDoorSentHeader)
		return
	}
	h.Set(dbmDoorSentHeader, value)
}

// dbmHoldMark is the one reading of the mark: the value of
// X-CelikPanel-Door-Sent for an answer of status with headers h, "" (none),
// "0" or "1" (dbmMarkSent).
func dbmHoldMark(h http.Header, status int, sent bool) string {
	if h.Get("X-CelikPanel-Door") != "1" || !dbmStatusPassing(status, h.Get("Retry-After")) {
		return ""
	}
	if sent {
		return "1"
	}
	return "0"
}

// dbmAnswerMark is the mark the door's writer under w puts on the answer of
// status it is about to write with w's headers (dbmHoldMark with the note
// fixed for this answer), "" when w is not the door's.
func dbmAnswerMark(w http.ResponseWriter, status int) string {
	door := dbmDoorWriter(w)
	if door == nil {
		return ""
	}
	return dbmHoldMark(w.Header(), status, door.sentForAnswer())
}

// dbmDoorWriter is the door's writer under w, or nil.
func dbmDoorWriter(w http.ResponseWriter) *dbmWriter {
	for {
		switch x := w.(type) {
		case *dbmWriter:
			return x
		case interface{ Unwrap() http.ResponseWriter }:
			w = x.Unwrap()
		default:
			return nil
		}
	}
}

// dbmSentNote is the note of the door's writer under w (dbmWriter.sent), or
// a fresh one that reaches no answer when w is not the door's.
func dbmSentNote(w http.ResponseWriter) *atomic.Bool {
	if door := dbmDoorWriter(w); door != nil {
		return &door.sent
	}
	return new(atomic.Bool)
}

// dbmRecover catches a panic in the door: logged without any value of the
// request, answered as a passing 503 when nothing was written yet (the
// window, if any, lives), and the panel runs on. The reverse proxy's own
// abort goes on as it is.
func (p *Panel) dbmRecover(w *dbmWriter) {
	recovered := recover()
	if recovered == nil {
		return
	}
	if recovered == http.ErrAbortHandler {
		panic(recovered)
	}
	log.Printf("[dbmanager] the database tool's door met an error and caught it; the panel runs on")
	if !w.wrote {
		p.dbmRefuse(w, http.StatusServiceUnavailable, dbmCodeDoorFault, 0, "", true)
	}
}

// serveDBManagerEnter redeems a pass (once), makes the window record,
// registers it and answers 303 to /#s=<start code> (design B.3, C.3).
func (p *Panel) serveDBManagerEnter(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		p.dbmRefuse(w, http.StatusMethodNotAllowed, dbmCodeMethod, 0, "", false)
		return
	}
	now := time.Now()
	enter, _, _ := p.dbManager.limiters()
	client := dbToolsClientKey(r.RemoteAddr)
	if !enter.allow(client) {
		p.dbmRefuse(w, 0, dbmCodeTooMany, 0, "", false)
		return
	}
	value := ""
	if media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err == nil && media == "application/x-www-form-urlencoded" {
		raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, dbmFormMax))
		if err == nil {
			if form, err := url.ParseQuery(string(raw)); err == nil && len(form["t"]) == 1 {
				value = form["t"][0]
			}
		}
	}
	// The pass is taken (spent) before anything else is decided.
	pass, open := p.dbManager.takePass(value, now)
	if !dbmEnterFetchAllowed(r) {
		p.dbmRefuse(w, http.StatusForbidden, dbmCodeCrossSite, 0, "", false)
		return
	}
	host := dbToolsHostName(r.Host)
	originPort, originOK := dbmEnterOrigin(r, host)
	if !originOK {
		p.dbmRefuse(w, http.StatusForbidden, dbmCodeCrossSite, 0, "", false)
		return
	}
	if !open || host == "" || pass.host != host {
		p.dbmRefuse(w, http.StatusForbidden, dbmCodePass, 0, "", false)
		return
	}
	cookie, ok, _ := p.dbToolsPanelCookie(r)
	if !ok {
		p.dbmRefuse(w, http.StatusUnauthorized, dbmCodeSignedOut, 0, "", false)
		return
	}
	if subtle.ConstantTimeCompare([]byte(dbToolsHash(cookie.token)), []byte(pass.sessionHash)) != 1 {
		p.dbmRefuse(w, http.StatusForbidden, dbmCodePass, 0, "", false)
		return
	}
	admitted, refused := p.admitDBToolsRequest(w, r, cookie, dbmAdmissionPath, false)
	if refused != nil {
		code, minutes := p.dbmAdmissionCode(r, refused)
		p.dbmRefuse(w, refused.status, code, minutes, "", false)
		return
	}
	caller := currentCaller(admitted)
	if caller == nil || caller.ID != pass.userID {
		p.dbmRefuse(w, http.StatusForbidden, dbmCodePass, 0, "", false)
		return
	}
	if p.dbManager.removingNow() {
		// The tool is being turned off (fix round 1): no Open starts.
		p.dbmEnterRefused(w, admitted, pass, dbmTarget{}, &dbmSeamRefusal{Code: string(dbmCodeRemoving)})
		return
	}
	target, err := p.dbManager.seams.targetCheck().CheckAtEnter(r.Context(), caller, pass)
	if err != nil {
		p.dbmEnterRefused(w, admitted, pass, dbmTarget{}, err)
		return
	}
	if p.dbManager.stopOwed(target.Subscription) {
		// Its instance is being stopped (design C.5): Opens wait for it.
		p.dbmEnterRefused(w, admitted, pass, target, &dbmSeamRefusal{Code: string(dbmCodeStopPending)})
		return
	}
	// The registered limits (design C.4): nothing is sent when the panel
	// sign-in ends in under two minutes. The window's idle is fixed here.
	windowIdle := dbmWindowIdle(p.panelAccess(r.Context()).idle)
	idleSeconds, lifeSeconds, limitsErr := p.dbmRegistrationLimits(r.Context(), pass.sessionHash, windowIdle, now)
	if limitsErr != nil {
		p.dbmEnterRefused(w, admitted, pass, target, limitsErr)
		return
	}
	// The databases registered with the window (design C.2); the sweep
	// recomputes them (fix round 1).
	databases, err := p.dbmDatabasesOf(r.Context(), target)
	if err != nil {
		p.dbmEnterRefused(w, admitted, pass, target, &dbmSeamRefusal{Code: string(dbmCodeInternal)})
		return
	}
	binding, err := dbToolsRandom()
	if err != nil {
		p.dbmRefuse(w, 0, dbmCodeDoorFault, 0, "", false)
		return
	}
	// The browser's set: kept only when the door made it for this same panel
	// session; any other value is replaced and every window of the set it
	// named ends (design B.3).
	cookieValue, newCookie, setHash, ends, err := p.dbManager.setFor(r, pass, caller, p.dbmPanelUser(r.Context(), caller.ID), originPort, now)
	dbmSendEnds(&p.dbManager, ends)
	if err != nil {
		p.dbmRefuse(w, 0, dbmCodeDoorFault, 0, "", false)
		return
	}
	// The record first (state registering, holding the binding), then the
	// registration (design C.3 steps 4-5).
	id, err := p.dbManager.makeWindow(dbmWindow{
		setHash: setHash, panelSessionHash: pass.sessionHash, userID: pass.userID, host: host,
		client: client, target: target, binding: binding,
		remote: r.RemoteAddr, expires: now.Add(time.Duration(lifeSeconds) * time.Second),
		idle: windowIdle, databases: databases, admin: caller.hasAccountRole(roleAdmin),
	}, now)
	if err != nil {
		p.dbmRefuse(w, 0, dbmCodeDoorFault, 0, "", false)
		return
	}
	// The record leaves "registering" on every way out (fix round 1): a way
	// that did not settle it (a panic, caught by dbmRecover) ends it here
	// with its end call, so no record holds back its subscription's unused
	// stop.
	settled := false
	defer func() {
		if !settled {
			p.dbManager.endWindow(id, dbmCodeNotReachable, 0)
		}
	}()
	ctx, cancel := context.WithTimeout(r.Context(), dbmRegisterDeadline)
	sent := dbmSentNote(w)
	err = p.dbManager.seams.registration().Register(ctx, dbmRegistration{
		Target: target, Binding: binding, Origin: dbmOriginOf(host),
		ReturnLink:       "https://" + net.JoinHostPort(host, strconv.Itoa(originPort)) + "/databases",
		PanelSessionHash: pass.sessionHash, UserID: pass.userID,
		Language: dbmPassLanguage(pass, r), Idle: idleSeconds, Life: lifeSeconds,
		Look: pass.look, Style: pass.style,
		Databases: databases,
		Connected: func() {
			// The tool's control socket took the connection: from here the
			// registration may have reached the tool, and a hold after it
			// (a caught panic included) says so.
			sent.Store(true)
			p.dbManager.noteConnected(id, target.Subscription, binding)
		},
	})
	cancel()
	if err != nil {
		settled = true
		var refusal *dbmSeamRefusal
		if errors.Is(err, errDBManagerNotBuilt) || errors.As(err, &refusal) {
			// Nothing was registered: the record goes without an end call.
			p.dbManager.forgetWindow(id)
		} else {
			// Unknown result: the record ends and its binding goes to the end
			// seam (design C.3 step 5). The registration may have reached the
			// tool, so a hold says "1" (when in doubt, 1).
			sent.Store(true)
			p.dbManager.endWindow(id, dbmCodeNotReachable, 0)
		}
		p.dbmEnterRefused(w, admitted, pass, target, err)
		return
	}
	start, live, ended := p.dbManager.windowLive(id, now)
	settled = true
	dbmSendEnds(&p.dbManager, ended)
	if !live {
		// The record ended while it registered (its set was replaced, the
		// panel session ended): its end call was queued when it ended; this
		// Open is over.
		p.dbmAuditOpen(admitted, pass.databaseID, target, string(dbmCodeOpenAgain))
		p.dbmRefuse(w, http.StatusConflict, dbmCodeOpenAgain, 0, "", false)
		return
	}
	p.dbManager.clearEnterRefusal(pass.sessionHash, pass.databaseID)
	p.dbmAuditOpen(admitted, pass.databaseID, target, "opened")
	setDBToolsOwnHeaders(w.Header())
	setDBManagerDoorMark(w.Header())
	if newCookie {
		// A browser-session cookie: no Expires, no Max-Age.
		http.SetCookie(w, &http.Cookie{
			Name: dbmCookieName, Value: cookieValue, Path: "/", Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode,
		})
	}
	w.Header().Set("Location", "/#s="+start)
	w.WriteHeader(http.StatusSeeOther)
}

// dbmEnterRefused answers a refusal of the target check, the limits or the
// registration at enter: it keeps the refusal for the card (design C.3, ten
// minutes, per panel session and database), writes the Open's audit record
// (design H) and answers the page.
func (p *Panel) dbmEnterRefused(w http.ResponseWriter, admitted *http.Request, pass dbmPass, target dbmTarget, err error) {
	code := ""
	var refusal *dbmSeamRefusal
	var unknown *dbmUnknownResult
	switch {
	case errors.As(err, &refusal):
		code = refusal.Code
	case errors.As(err, &unknown):
		code = unknown.Code
	}
	if code != "" {
		kept := dbmEnterRefusal{Code: code, At: time.Now()}
		if refusal != nil {
			kept.Rights = refusal.Rights
		}
		if target.DatabaseID != 0 {
			kept.fingerprint = dbmTargetFingerprint(target)
		}
		p.dbManager.keepEnterRefusal(pass.sessionHash, pass.databaseID, kept)
		p.dbmAuditOpen(admitted, pass.databaseID, target, code)
	}
	caller := currentCaller(admitted)
	p.dbmRefuseSeam(w, err, caller != nil && caller.hasAccountRole(roleAdmin), target.Subscription)
}

// dbmRefuseSeam answers a seam's refusal at enter: not built (passing); a
// refusal with its C.7 code and that code's page (the window was never made
// live; a code the door has no page for gets the generic enter page); an
// unknown result with its code (the record ended and its end was sent); any
// other error as the instance not answering (passing). admin: the Open's
// person is the administrator (the administrator's copy of the words);
// subscription: the target's, 0 when the target check had not answered.
func (p *Panel) dbmRefuseSeam(w http.ResponseWriter, err error, admin bool, subscription int64) {
	var refusal *dbmSeamRefusal
	var unknown *dbmUnknownResult
	switch {
	case errors.Is(err, errDBManagerNotBuilt):
		p.dbmRefuseAs(w, 0, dbmCodeNotAvailable, 0, "", false, admin, subscription)
	case errors.As(err, &refusal):
		status := refusal.Status
		if status == 0 {
			status = http.StatusConflict
		}
		code := dbmCode(refusal.Code)
		if _, known := dbmWords[code]; !known {
			code = dbmCodeEnterRefused
		}
		if !admin && dbmAdminOnly[dbmCode(refusal.Code)] {
			// Fix round 2 of S3 (decision 4): the general answer (dbmRefuseAs).
			code = dbmCodeNotAvailable
		}
		w.Header().Set("X-CelikPanel-Door-Refusal", refusal.Code)
		p.dbmRefuseAs(w, status, code, 0, "", false, admin, subscription)
	case errors.As(err, &unknown):
		code := dbmCode(unknown.Code)
		if _, known := dbmWords[code]; !known {
			code = dbmCodeNotAnswering
		}
		if !admin && dbmAdminOnly[dbmCode(unknown.Code)] {
			code = dbmCodeNotAvailable
		}
		w.Header().Set("X-CelikPanel-Door-Refusal", string(code))
		p.dbmRefuseAs(w, http.StatusConflict, code, 0, "", false, admin, subscription)
	default:
		p.dbmRefuse(w, 0, dbmCodeNotAnswering, 0, "", false)
	}
}

// dbmRegistrationLimits are the registered idle and life in whole seconds
// (design C.4): life = min(24 h, the panel session's remaining life); idle =
// the window's idle (windowIdle, fixed at enter) + 120 s, at most the life.
// Under two minutes of life nothing is sent (DBM_LIFE_TOO_SHORT).
func (p *Panel) dbmRegistrationLimits(ctx context.Context, sessionHash string, windowIdle time.Duration, now time.Time) (int64, int64, error) {
	if p.db == nil {
		return 0, 0, errors.New("the panel's database is not open")
	}
	var expiresAt string
	if err := p.db.GetDB().QueryRowContext(ctx, `SELECT expires_at FROM sessions WHERE token_hash = ?`, sessionHash).Scan(&expiresAt); err != nil {
		return 0, 0, err
	}
	expires, err := time.Parse(time.RFC3339, expiresAt)
	if err != nil {
		return 0, 0, err
	}
	life := expires.Sub(now)
	if life > dbmWindowLife {
		life = dbmWindowLife
	}
	if life < 2*time.Minute {
		return 0, 0, &dbmSeamRefusal{Code: dbmRefuseLifeShort}
	}
	idle := windowIdle + 2*time.Minute
	if idle > life {
		idle = life
	}
	return int64(idle / time.Second), int64(life / time.Second), nil
}

// dbmEnterFetchAllowed: Sec-Fetch-Site same-site or absent; when present,
// also a top-level form navigation (design B.3).
func dbmEnterFetchAllowed(r *http.Request) bool {
	values := r.Header.Values("Sec-Fetch-Site")
	if len(values) == 0 {
		return true
	}
	return len(values) == 1 && strings.EqualFold(strings.TrimSpace(values[0]), "same-site") &&
		strings.EqualFold(strings.TrimSpace(r.Header.Get("Sec-Fetch-Mode")), "navigate") &&
		strings.EqualFold(strings.TrimSpace(r.Header.Get("Sec-Fetch-Dest")), "document")
}

// dbmEnterOrigin: Origin absent, "null", or exactly https://<host>:<port> for
// one of the panel's ports (design B.3); it returns the panel port to record
// (the Origin's, otherwise the panel's own).
func dbmEnterOrigin(r *http.Request, host string) (int, bool) {
	origins := r.Header.Values("Origin")
	switch {
	case len(origins) == 0:
		return panelPort(), true
	case len(origins) > 1:
		return 0, false
	case origins[0] == "null":
		return panelPort(), true
	}
	if host == "" {
		return 0, false
	}
	for _, port := range panelFirewallPorts() {
		if origins[0] == "https://"+net.JoinHostPort(host, strconv.Itoa(port)) {
			return port, true
		}
	}
	return 0, false
}

// dbmPanelUser is the signed-in panel user's name, the door's value for the
// state object's panel_user (never the instance's).
func (p *Panel) dbmPanelUser(ctx context.Context, userID int) string {
	if p.db == nil {
		return ""
	}
	var name string
	if err := p.db.GetDB().QueryRowContext(ctx, `SELECT username FROM users WHERE id = ?`, userID).Scan(&name); err != nil {
		return ""
	}
	return name
}

// setFor keeps the browser's set when the cookie names one made for this
// panel session, user and host; otherwise it makes a new one and ends every
// window of each set the browser's cookies named.
func (s *dbManagerState) setFor(r *http.Request, pass dbmPass, caller *Caller, panelUser string, port int, now time.Time) (value string, fresh bool, setHash string, ends []dbmEnd, err error) {
	values := nonEmpty(cookieValues(r, dbmCookieName))
	random, err := dbToolsRandom()
	if err != nil {
		return "", false, "", nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(values) == 1 && len(values[0]) <= 128 {
		hash := dbToolsHash(values[0])
		if set, ok := s.sets[hash]; ok && set.panelSessionHash == pass.sessionHash && set.userID == caller.ID && set.host == pass.host {
			return values[0], false, hash, ends, nil
		}
	}
	for _, old := range values {
		if len(old) <= 128 {
			ends = append(ends, s.endSetLocked(dbToolsHash(old), dbmCodeOtherSignin, now)...)
		}
	}
	instance, err := s.instanceLocked()
	if err != nil {
		return "", false, "", ends, err
	}
	value = instance + "." + random
	setHash = dbToolsHash(value)
	if s.sets == nil {
		s.sets = map[string]*dbmSet{}
	}
	s.sets[setHash] = &dbmSet{
		panelSessionHash: pass.sessionHash, userID: caller.ID, panelUser: panelUser, host: pass.host, panelPort: port, created: now,
	}
	return value, true, setHash, ends, nil
}

// instanceLocked names this panel process in every door cookie (as the 1924
// door's cookies, dbtool_ended.go). Since fix round 3 (D4) nothing is told
// from it: a prefix that is not this process's may be an earlier process's
// or made up, and the door cannot tell which.
func (s *dbManagerState) instanceLocked() (string, error) {
	if s.instance == "" {
		instance, err := dbToolsInstanceRandom()
		if err != nil {
			return "", err
		}
		s.instance = instance
	}
	return s.instance, nil
}

// makeWindow keeps a new window record (registering) and returns its id.
func (s *dbManagerState) makeWindow(window dbmWindow, now time.Time) (string, error) {
	id, err := dbToolsRandom()
	if err != nil {
		return "", err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.windows == nil {
		s.windows = map[string]*dbmWindow{}
	}
	window.id, window.created, window.lastUse = id, now, now
	if window.target.Subscription > 0 {
		window.epoch = s.subLocked(window.target.Subscription).epoch
	}
	s.windows[id] = &window
	return id, nil
}

// noteConnected: the window's registration connected to its instance now; a
// stop of the subscription confirmed later covers its end (fix round 1). Fix
// round 2: when the window is already gone (it ended before its registration
// connected, and its end went out with the epoch taken when it was made), one
// more end of its binding is owed, with the epoch taken now, so a stop
// confirmed before this connection is never taken as its cover. A second end
// of a binding the tool already ended is answered "remembered".
func (s *dbManagerState) noteConnected(id string, subscription int64, binding string) {
	var owed []dbmEnd
	func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		if subscription <= 0 {
			return
		}
		epoch := s.subLocked(subscription).epoch
		if window, ok := s.windows[id]; ok {
			window.epoch = epoch
			return
		}
		if binding != "" {
			owed = []dbmEnd{{subscription: subscription, binding: binding, epoch: epoch}}
		}
	}()
	dbmSendEnds(s, owed)
}

// forgetWindow removes a record that never registered (no end call owed).
func (s *dbManagerState) forgetWindow(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if window, ok := s.windows[id]; ok {
		window.binding = ""
		s.endWindowLocked(id, dbmCodeOpenAgain, time.Now(), 0)
	}
}

// windowLive marks a registered window live, applies the replaced-window and
// sixth-window rules (design B.9) and gives its start code; live false when
// the record ended while it registered.
func (s *dbManagerState) windowLive(id string, now time.Time) (start string, live bool, ends []dbmEnd) {
	code, err := dbToolsRandom()
	if err != nil {
		s.endWindow(id, dbmCodeDoorFault, 0)
		return "", false, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	window, ok := s.windows[id]
	if !ok {
		return "", false, nil
	}
	if s.shut.Load() || s.removing > 0 {
		// The door is closing, does not listen, or the tool is being removed
		// (fix round 2): the window never goes live; it ends with its end
		// call, and the enter answers "open again". The close's own steps
		// set the mark before they end any window, so a window that went
		// live before it is ended by them.
		return "", false, s.endWindowLocked(id, dbmCodeOpenAgain, now, 0)
	}
	if sub := s.subs[window.target.Subscription]; window.stopped || (sub != nil && sub.stop != nil && sub.stop.kind == dbmStopSafety) {
		// Its instance was stopped (or is being stopped) to close a window
		// safely while it registered: it ends with that page. Its end is
		// owed unless a confirmed stop covers it (its registration connected
		// before that stop, and no Prepare ran during it): the end worker
		// drops a covered end (fix round 1).
		return "", false, s.endWindowLocked(id, dbmCodeStopped, now, 0)
	}
	window.live = true
	// The same database as the same user again replaces that window.
	for otherID, other := range s.windows {
		if otherID != id && other.live && other.panelSessionHash == window.panelSessionHash &&
			other.target.DatabaseID == window.target.DatabaseID && other.target.DatabaseUserID == window.target.DatabaseUserID {
			ends = append(ends, s.endWindowLocked(otherID, dbmCodeReplaced, now, 0)...)
		}
	}
	// A sixth window ends that panel session's oldest; the bound of all
	// windows together ends the oldest of all.
	oldest := func(match func(*dbmWindow) bool) string {
		oldestID, at := "", time.Time{}
		for otherID, other := range s.windows {
			if otherID != id && other.live && match(other) && (oldestID == "" || other.created.Before(at)) {
				oldestID, at = otherID, other.created
			}
		}
		return oldestID
	}
	count := func(match func(*dbmWindow) bool) int {
		n := 0
		for _, other := range s.windows {
			if other.live && match(other) {
				n++
			}
		}
		return n
	}
	mine := func(other *dbmWindow) bool { return other.panelSessionHash == window.panelSessionHash }
	for count(mine) > dbToolsSessionsPerPanelSession {
		ends = append(ends, s.endWindowLocked(oldest(mine), dbmCodeOldest, now, 0)...)
	}
	all := func(*dbmWindow) bool { return true }
	for count(all) > dbToolsSessionsMax {
		ends = append(ends, s.endWindowLocked(oldest(all), dbmCodeOldest, now, 0)...)
	}
	if s.starts == nil {
		s.starts = map[string]dbmStart{}
	}
	s.starts[dbToolsHash(code)] = dbmStart{windowID: id, expires: now.Add(dbmStartLife)}
	return code, true, ends
}

// dbmAdmissionCode decides a refusal of the shared admission by design C.5's
// table: the panel cannot check right now is passing (the window waits);
// every other refusal is an end.
func (p *Panel) dbmAdmissionCode(r *http.Request, refusal *dbToolsRefusal) (dbmCode, int) {
	switch refusal.code {
	case errCodeSessionIdle:
		return dbmCodeIdle, p.panelAccess(r.Context()).idleMin
	case "license_required":
		return dbmCodeLicence, 0
	case errCodeLicenseVerificationUnavailable, errCodeLicenseStatusUnavailable, errCodeAuthStatusUnavailable:
		return dbmCodeCheckUnavailable, 0
	case errCodeAccountSuspended:
		return dbmCodeSuspended, 0
	case errCodeSubscriptionSuspended:
		return dbmCodeSubSuspended, 0
	case errCodeAdditionalUserScope:
		return dbmCodeTeamMember, 0
	case errCodePanelAccessNotAllowed:
		return dbmCodeAddressList, 0
	}
	switch refusal.status {
	case http.StatusServiceUnavailable:
		return dbmCodeCheckUnavailable, 0
	case http.StatusUnauthorized:
		return dbmCodeSignedOut, 0
	}
	return dbmCodeRefused, 0
}

// dbmAdmitted is a request the door admitted for a window.
type dbmAdmitted struct {
	request *http.Request
	window  dbmWindow
	set     dbmSet
}

// dbmAdmitWindow admits a request for the window its key names (design B.2,
// B.9): exactly one key naming a live started window, exactly one door
// cookie of that window's set, the window's host and client address, exactly
// one panel cookie that is the window's panel session, the full admission of
// that session (use when use), the window's account, its idle and its life.
// A refusal for a window the key names ends it (dbmRefuse), except the
// panel's "cannot check right now", which is passing. A request whose key
// names no live window ends nothing and is told why that key ended only from
// its set at its address (otherwise the generic code). It writes every
// refusal itself (JSON) and answers ok false then.
func (p *Panel) dbmAdmitWindow(w http.ResponseWriter, r *http.Request, use bool, now time.Time) (dbmAdmitted, bool) {
	s := &p.dbManager
	key := dbmOneValue(r, dbmWindowHeader)
	cookieValue := dbmCookieValue(r)
	client := dbToolsClientKey(r.RemoteAddr)
	if key == "" {
		p.dbmRefuse(w, http.StatusUnauthorized, dbmCodeOpenAgain, 0, "", true)
		return dbmAdmitted{}, false
	}
	keyHash := dbToolsHash(key)
	// The key is looked up first; no request runs the sweep (fix round 1).
	var id string
	var window dbmWindow
	var set dbmSet
	found := false
	code, minutes, admin, subscription := dbmCodeOpenAgain, 0, false, int64(0)
	func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		id = s.keys[keyHash]
		if kept, ok := s.windows[id]; ok && id != "" {
			// A request carrying its key named it (the unnamed rule).
			kept.named = true
			window, found = *kept, true
			if kept, ok := s.sets[window.setHash]; ok {
				set = *kept
			}
			return
		}
		code, minutes, admin, subscription = s.whyEndedLocked(keyHash, cookieValue, client, now)
	}()
	if !found {
		// A key that names no live window counts against the address's
		// anonymous limit first.
		if !p.dbmUnknownCounted(r) {
			p.dbmRefuse(w, 0, dbmCodeTooMany, 0, "", true)
			return dbmAdmitted{}, false
		}
		p.dbmRefuseAs(w, http.StatusGone, code, minutes, "", true, admin, subscription)
		return dbmAdmitted{}, false
	}
	switch {
	case cookieValue == "":
		p.dbmRefuse(w, http.StatusUnauthorized, dbmCodeOpenAgain, 0, id, true)
		return dbmAdmitted{}, false
	case subtle.ConstantTimeCompare([]byte(dbToolsHash(cookieValue)), []byte(window.setHash)) != 1:
		p.dbmRefuse(w, http.StatusForbidden, dbmCodeOtherSignin, 0, id, true)
		return dbmAdmitted{}, false
	case dbToolsHostName(r.Host) != window.host:
		p.dbmRefuse(w, http.StatusMisdirectedRequest, dbmCodeOpenAgain, 0, id, true)
		return dbmAdmitted{}, false
	case client != window.client:
		p.dbmRefuse(w, http.StatusForbidden, dbmCodeAddress, 0, id, true)
		return dbmAdmitted{}, false
	}
	cookie, ok, _ := p.dbToolsPanelCookie(r)
	if !ok {
		p.dbmRefuse(w, http.StatusUnauthorized, dbmCodeNoPanelCookie, 0, id, true)
		return dbmAdmitted{}, false
	}
	if subtle.ConstantTimeCompare([]byte(dbToolsHash(cookie.token)), []byte(window.panelSessionHash)) != 1 {
		p.dbmRefuse(w, http.StatusForbidden, dbmCodeOtherSignin, 0, id, true)
		return dbmAdmitted{}, false
	}
	admitted, refused := p.admitDBToolsRequest(w, r, cookie, dbmAdmissionPath, use)
	if refused != nil {
		code, minutes := p.dbmAdmissionCode(r, refused)
		p.dbmRefuse(w, refused.status, code, minutes, id, true)
		return dbmAdmitted{}, false
	}
	if caller := currentCaller(admitted); caller == nil || caller.ID != window.userID {
		p.dbmRefuse(w, http.StatusForbidden, dbmCodeOtherSignin, 0, id, true)
		return dbmAdmitted{}, false
	}
	idle := window.idleOr()
	if now.Sub(window.lastUse) > idle {
		p.dbmRefuse(w, http.StatusUnauthorized, dbmCodeIdle, int(idle/time.Minute), id, true)
		return dbmAdmitted{}, false
	}
	if !now.Before(window.lifeEnd()) {
		p.dbmRefuse(w, http.StatusUnauthorized, dbmCodeSignedOut, 0, id, true)
		return dbmAdmitted{}, false
	}
	if window.held {
		// The door's sweep could not check this window (the panel's
		// database, the licence or the sign-in state could not be read): no
		// request passes, and it is not use, so the window ends at its idle
		// time unless a sweep can check it first (design C.5).
		p.dbmRefuse(w, 0, dbmCodeCheckUnavailable, 0, "", true)
		return dbmAdmitted{}, false
	}
	if use {
		// Every check passed: the panel session's use and the window's.
		recordToolsDoorUse(admitted)
		func() {
			s.mu.Lock()
			defer s.mu.Unlock()
			if kept, ok := s.windows[id]; ok {
				kept.lastUse = now
				window.lastUse = now
			}
		}()
	}
	return dbmAdmitted{request: admitted, window: window, set: set}, true
}

// idleOr is the window's idle, fixed at enter (fix round 1); a record made
// without one has the tool's bound.
func (w *dbmWindow) idleOr() time.Duration {
	if w.idle <= 0 {
		return dbmWindowIdleMax
	}
	return w.idle
}

// dbmWindowIdle is the window's idle: the panel's idle setting, at most the
// tool's 4 h bound (design C.4).
func dbmWindowIdle(panelIdle time.Duration) time.Duration {
	if panelIdle <= 0 || panelIdle > dbmWindowIdleMax {
		return dbmWindowIdleMax
	}
	return panelIdle
}

// whyEndedLocked: why the window of a key is not there, told only to the
// window's set at its address; otherwise the generic code. A cookie or key
// the door never issued gets the generic code too: the door cannot tell a
// cookie of an earlier panel process from a made-up one (its prefix is
// random and nothing of an earlier process is kept), so "the panel was
// restarted" is never said (fix round 3, D4).
func (s *dbManagerState) whyEndedLocked(keyHash, cookieValue, client string, now time.Time) (dbmCode, int, bool, int64) {
	if ended, ok := s.ended[keyHash]; ok && now.Sub(ended.at) < dbToolsEndedLife && cookieValue != "" {
		if subtle.ConstantTimeCompare([]byte(ended.client), []byte(dbmEndedClient(client, dbToolsHash(cookieValue)))) == 1 {
			return dbmCode(ended.cause), ended.minutes, ended.admin, ended.subscription
		}
	}
	return dbmCodeOpenAgain, 0, false, 0
}

// dbmStateAnswer is the door's state object (design B.11; amendment point
// 3): the time left from the door's record and the signed-in panel user's
// name, never the instance's values.
type dbmStateAnswer struct {
	IdleSecondsLeft int    `json:"idle_seconds_left"`
	IdleMinutes     int    `json:"idle_minutes"`
	LifeSecondsLeft int    `json:"life_seconds_left"`
	PanelUser       string `json:"panel_user"`
	Window          string `json:"window,omitempty"`
}

func (p *Panel) dbmState(window dbmWindow, set dbmSet, now time.Time) dbmStateAnswer {
	idle := window.idleOr()
	left := idle - now.Sub(window.lastUse)
	life := window.lifeEnd().Sub(now)
	if left < 0 {
		left = 0
	}
	if life < 0 {
		life = 0
	}
	return dbmStateAnswer{
		IdleSecondsLeft: int(left / time.Second), IdleMinutes: int(idle / time.Minute),
		LifeSecondsLeft: int(life / time.Second), PanelUser: set.panelUser,
	}
}

// dbmFetchRoute applies the fetch rules every fetch route of the door shares
// (start, end, activity, state): another site or another origin of this
// site is refused before anything is read (it ends nothing); a wrong method
// from the window's own page ends its window.
func (p *Panel) dbmFetchRoute(w http.ResponseWriter, r *http.Request, method string) bool {
	if !dbmFetchSameOrigin(r) {
		p.dbmRefuse(w, http.StatusForbidden, dbmCodeCrossSite, 0, "", true)
		return false
	}
	if r.Method != method {
		w.Header().Set("Allow", method)
		p.dbmRefuse(w, http.StatusMethodNotAllowed, dbmCodeMethod, 0, p.dbmNamedWindow(r), true)
		return false
	}
	return true
}

// serveDBManagerStart trades a start code, once, for the window's key
// (amendment point 1).
func (p *Panel) serveDBManagerStart(w http.ResponseWriter, r *http.Request) {
	if !p.dbmFetchRoute(w, r, http.MethodPost) {
		return
	}
	now := time.Now()
	s := &p.dbManager
	code := dbmOneValue(r, dbmStartHeader)
	codeHash := dbToolsHash(code)
	// The code is looked up first; no request runs the sweep (fix round 1).
	// An expired code is not accepted (the timer ends its window).
	var start dbmStart
	var window dbmWindow
	found := false
	func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		kept, ok := s.starts[codeHash]
		if !ok || code == "" || !now.Before(kept.expires) {
			return
		}
		if record, ok := s.windows[kept.windowID]; ok && record.keyHash == "" {
			start, window, found = kept, *record, true
		}
	}()
	if !found {
		// Unknown, spent or too old: over for that page; no live window is
		// named, so none ends. It counts against the address's anonymous
		// limit first.
		if !p.dbmUnknownCounted(r) {
			p.dbmRefuse(w, 0, dbmCodeTooMany, 0, "", true)
			return
		}
		p.dbmRefuse(w, http.StatusGone, dbmCodeOpenAgain, 0, "", true)
		return
	}
	cookieValue := dbmCookieValue(r)
	if cookieValue == "" || subtle.ConstantTimeCompare([]byte(dbToolsHash(cookieValue)), []byte(window.setHash)) != 1 ||
		dbToolsClientKey(r.RemoteAddr) != window.client || dbToolsHostName(r.Host) != window.host {
		// From another set or another address: the code is spent and its
		// window, never started, can never be reached; it ends.
		p.dbmRefuse(w, http.StatusForbidden, dbmCodeOpenAgain, 0, start.windowID, true)
		return
	}
	cookie, ok, _ := p.dbToolsPanelCookie(r)
	if !ok || subtle.ConstantTimeCompare([]byte(dbToolsHash(cookie.token)), []byte(window.panelSessionHash)) != 1 {
		p.dbmRefuse(w, http.StatusUnauthorized, dbmCodeNoPanelCookie, 0, start.windowID, true)
		return
	}
	admitted, refused := p.admitDBToolsRequest(w, r, cookie, dbmAdmissionPath, false)
	if refused != nil {
		// "Cannot check right now" is passing and keeps the code (it lives
		// its 60 seconds); every other refusal ends the window.
		code, minutes := p.dbmAdmissionCode(r, refused)
		p.dbmRefuse(w, refused.status, code, minutes, start.windowID, true)
		return
	}
	if caller := currentCaller(admitted); caller == nil || caller.ID != window.userID {
		p.dbmRefuse(w, http.StatusForbidden, dbmCodeOtherSignin, 0, start.windowID, true)
		return
	}
	key, err := dbToolsRandom()
	if err != nil {
		p.dbmRefuse(w, 0, dbmCodeDoorFault, 0, "", true)
		return
	}
	var set dbmSet
	ok = false
	func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		kept, live := s.windows[start.windowID]
		_, codeStill := s.starts[codeHash]
		if !live || !codeStill || kept.keyHash != "" {
			return
		}
		delete(s.starts, codeHash)
		kept.keyHash, kept.lastUse, kept.traded = dbToolsHash(key), now, now
		if s.keys == nil {
			s.keys = map[string]string{}
		}
		s.keys[kept.keyHash] = kept.id
		window, ok = *kept, true
		if setKept, found := s.sets[window.setHash]; found {
			set = *setKept
		}
	}()
	if !ok {
		// Another request traded the code first (accepted once).
		p.dbmRefuse(w, http.StatusGone, dbmCodeOpenAgain, 0, "", true)
		return
	}
	answer := p.dbmState(window, set, now)
	answer.Window = key
	writeDBManagerJSON(w, http.StatusOK, answer)
}

// serveDBManagerEnd ends the window the key names (amendment point 2): the
// key in X-CDM-Window, or for a beacon as the form body k=<key>. It ends the
// window only when the request's door cookie names the window's own set too
// (fix round 1): a page's beacon carries the cookie (sendBeacon sends a
// same-origin request with credentials "include", so the browser adds the
// door's SameSite=Strict cookie). It answers 204 whether or not a window was
// ended, so it tells nothing; a key that names no live window counts against
// the address's anonymous limit first.
func (p *Panel) serveDBManagerEnd(w http.ResponseWriter, r *http.Request) {
	if !p.dbmFetchRoute(w, r, http.MethodPost) {
		return
	}
	key := dbmOneValue(r, dbmWindowHeader)
	if key == "" {
		if media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err == nil && media == "application/x-www-form-urlencoded" {
			if raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, dbmFormMax)); err == nil {
				if form, err := url.ParseQuery(string(raw)); err == nil && len(form["k"]) == 1 && len(form["k"][0]) <= 128 {
					key = form["k"][0]
				}
			}
		}
	}
	id, setHash := "", ""
	if key != "" {
		s := &p.dbManager
		func() {
			s.mu.Lock()
			defer s.mu.Unlock()
			if found, ok := s.keys[dbToolsHash(key)]; ok {
				if window, live := s.windows[found]; live {
					id, setHash = found, window.setHash
				}
			}
		}()
	}
	cookieValue := dbmCookieValue(r)
	switch {
	case id == "":
		if !p.dbmUnknownCounted(r) {
			p.dbmRefuse(w, 0, dbmCodeTooMany, 0, "", true)
			return
		}
	case cookieValue != "" && subtle.ConstantTimeCompare([]byte(dbToolsHash(cookieValue)), []byte(setHash)) == 1:
		// The window's own page holds its key (memory only, never in an
		// address) and its browser the set's cookie: ending is what it
		// asked for.
		p.dbManager.endWindow(id, dbmCodeOpenAgain, 0)
	}
	setDBToolsOwnHeaders(w.Header())
	setDBManagerDoorMark(w.Header())
	w.WriteHeader(http.StatusNoContent)
}

// serveDBManagerActivity: the person used the window (design B.3, C.4):
// admitted as use, the window's clock touched, then the touch call.
func (p *Panel) serveDBManagerActivity(w http.ResponseWriter, r *http.Request) {
	if !p.dbmFetchRoute(w, r, http.MethodPost) {
		return
	}
	now := time.Now()
	// The report's own rate is asked only for a key that names a live window
	// (a request without one is refused below first and touches no limiter).
	if id := p.dbmNamedWindow(r); id != "" {
		if _, _, activity := p.dbManager.limiters(); !activity.allow(id) {
			p.dbmRefuse(w, 0, dbmCodeTooMany, 0, "", true)
			return
		}
	}
	admitted, ok := p.dbmAdmitWindow(w, r, true, now)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), dbmTouchCallDeadline)
	err := p.dbManager.seams.touch().Touch(ctx, admitted.window.target.Subscription, admitted.window.binding)
	cancel()
	switch {
	case errors.Is(err, errDBManagerNotBuilt):
		p.dbmRefuseAs(w, 0, dbmCodeNotAvailable, 0, "", true, admitted.window.admin, admitted.window.target.Subscription)
		return
	case errors.Is(err, errDBMSignInGone):
		// The tool holds no sign-in for this window any more (its own end,
		// or a new instance): this window ends with the general page and its
		// end call; the subscription's other windows end one by one, each at
		// its own next request or touch (fix round 1: no restart is proven).
		p.dbmRefuse(w, http.StatusUnauthorized, dbmCodeOpenAgain, 0, admitted.window.id, true)
		return
	}
	// The tool removed beside the panel: its own answer, and the door closes
	// now (fix round 4).
	if dbmDialFailure(err) && p.dbmToolGoneAtDial() {
		p.dbmRefuse(w, http.StatusGone, dbmCodeTurnedOff, 0, admitted.window.id, true)
		return
	}
	// Two dials in a row that found no instance end the subscription's
	// windows as not reachable; one stays passing (fix round 1).
	if p.dbManager.noteDial(admitted.window.id, dbmDialFailure(err)) {
		p.dbmRefuse(w, http.StatusGone, dbmCodeNotReachable, 0, admitted.window.id, true)
		return
	}
	// A timed-out touch is counted by the toucher (two in a row stop the
	// instance, design C.5); the door's clock was touched. A window ended
	// while the touch was under way answers its end.
	if !p.dbManager.windowKept(admitted.window.id) {
		code, minutes := p.dbManager.endedCause(admitted.window, now)
		p.dbmRefuseAs(w, http.StatusGone, code, minutes, "", true, admitted.window.admin, admitted.window.target.Subscription)
		return
	}
	writeDBManagerJSON(w, http.StatusOK, p.dbmState(admitted.window, admitted.set, now))
}

// serveDBManagerState: the door's JSON; never use.
func (p *Panel) serveDBManagerState(w http.ResponseWriter, r *http.Request) {
	if !p.dbmFetchRoute(w, r, http.MethodGet) {
		return
	}
	now := time.Now()
	admitted, ok := p.dbmAdmitWindow(w, r, false, now)
	if !ok {
		return
	}
	writeDBManagerJSON(w, http.StatusOK, p.dbmState(admitted.window, admitted.set, now))
}

// dbmDialFailure: err says a dial to an instance found nothing to connect to
// (no socket, no listener, or no right to it); nil is a dial that connected.
func dbmDialFailure(err error) bool {
	if err == nil {
		return false
	}
	var dial *dbmDialError
	if errors.As(err, &dial) {
		return true
	}
	failure := dbmControlFailureOf(err)
	return failure == dbmControlNotConnected || failure == dbmControlRefused
}

// noteDial counts a dial to the window's instance: a failed one adds to its
// count, a connected one (failed false with no error) clears it. At
// dbmDialFailsMax in a row every window of the subscription ends as not
// reachable (with their end calls) and noteDial answers true; the caller
// answers its own window's end.
func (s *dbManagerState) noteDial(id string, failed bool) bool {
	var ends []dbmEnd
	over := false
	func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		window, ok := s.windows[id]
		if !ok {
			return
		}
		if !failed {
			window.dialFails = 0
			return
		}
		window.dialFails++
		if window.dialFails < dbmDialFailsMax {
			return
		}
		over = true
		subscription, now := window.target.Subscription, time.Now()
		for other, kept := range s.windows {
			if other != id && kept.live && kept.target.Subscription == subscription {
				ends = append(ends, s.endWindowLocked(other, dbmCodeNotReachable, now, 0)...)
			}
		}
	}()
	dbmSendEnds(s, ends)
	return over
}

// serveDBManagerBack: 303 to the panel's Databases page, at the panel port
// recorded for the browser's set (design B.11).
func (p *Panel) serveDBManagerBack(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		p.dbmRefuse(w, http.StatusMethodNotAllowed, dbmCodeMethod, 0, "", false)
		return
	}
	port := panelPort()
	if value := dbmCookieValue(r); value != "" {
		s := &p.dbManager
		func() {
			s.mu.Lock()
			defer s.mu.Unlock()
			if set, ok := s.sets[dbToolsHash(value)]; ok && set.panelPort > 0 {
				port = set.panelPort
			}
		}()
	}
	setDBToolsOwnHeaders(w.Header())
	setDBManagerDoorMark(w.Header())
	w.Header().Set("Location", "https://"+net.JoinHostPort(dbToolsHostName(r.Host), strconv.Itoa(port))+"/databases")
	w.WriteHeader(http.StatusSeeOther)
}

// serveDBManagerEnded renders the page for a code (design B.10): the cause
// only to the screens' own navigation, the generic page to anything else;
// never text from the address.
func (p *Panel) serveDBManagerEnded(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		p.dbmRefuse(w, http.StatusMethodNotAllowed, dbmCodeMethod, 0, "", false)
		return
	}
	code := dbmCodeOpenAgain
	if wanted := dbmCode(r.URL.Query().Get("c")); dbmScreensNavigation(r) {
		if _, known := dbmWords[wanted]; known {
			code = wanted
		}
	}
	minutes := 0
	if code == dbmCodeIdle {
		// Slice S3: the idle the window had (fixed at its enter) where this
		// browser's set at this address has an idle end on record; the
		// panel's current setting otherwise.
		if kept := p.dbManager.idleEndedMinutes(dbmCookieValue(r), dbToolsClientKey(r.RemoteAddr), time.Now()); kept > 0 {
			minutes = kept
		} else {
			minutes = int(dbmWindowIdle(p.panelAccess(r.Context()).idle) / time.Minute)
		}
	}
	writeDBManagerPage(w, http.StatusOK, code, minutes)
}

// idleEndedMinutes is the minutes of the latest idle end recorded for this
// browser's set at this address (whyEndedLocked's rule: told only to the
// set at its address), or 0.
func (s *dbManagerState) idleEndedMinutes(cookieValue, client string, now time.Time) int {
	if cookieValue == "" {
		return 0
	}
	want := dbmEndedClient(client, dbToolsHash(cookieValue))
	s.mu.Lock()
	defer s.mu.Unlock()
	minutes, latest := 0, time.Time{}
	for _, ended := range s.ended {
		if dbmCode(ended.cause) != dbmCodeIdle || now.Sub(ended.at) >= dbToolsEndedLife || ended.minutes <= 0 {
			continue
		}
		if subtle.ConstantTimeCompare([]byte(ended.client), []byte(want)) != 1 || !ended.at.After(latest) {
			continue
		}
		minutes, latest = ended.minutes, ended.at
	}
	return minutes
}

// serveDBManagerScreen serves a screen file of the pinned release, or the
// screens' index.html for an unknown path (design B.3, E.2). No instance is
// asked. Another site gets the door's start page.
func (p *Panel) serveDBManagerScreen(w http.ResponseWriter, r *http.Request) {
	screens := dbManagerScreens
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		writeDBManagerPage(w, http.StatusMethodNotAllowed, dbmCodeMethod, 0)
		return
	}
	if strings.EqualFold(strings.TrimSpace(r.Header.Get("Sec-Fetch-Site")), "cross-site") || screens == nil {
		writeDBManagerPage(w, http.StatusOK, dbmCodeStart, 0)
		return
	}
	// A request with a door cookie that names a live set does not count
	// against the per-address limit; one without does.
	counted := true
	if value := dbmCookieValue(r); value != "" {
		s := &p.dbManager
		func() {
			s.mu.Lock()
			defer s.mu.Unlock()
			_, known := s.sets[dbToolsHash(value)]
			counted = !known
		}()
	}
	if _, anon, _ := p.dbManager.limiters(); counted && !anon.allow(dbToolsClientKey(r.RemoteAddr)) {
		w.Header().Set("Retry-After", "60")
		writeDBManagerPage(w, http.StatusTooManyRequests, dbmCodeTooMany, 0)
		return
	}
	name := strings.TrimPrefix(r.URL.Path, "/")
	if name == "" || !fs.ValidPath(name) {
		name = "index.html"
	}
	body, err := fs.ReadFile(screens, name)
	if err != nil {
		name = "index.html"
		if body, err = fs.ReadFile(screens, name); err != nil {
			writeDBManagerPage(w, http.StatusOK, dbmCodeStart, 0)
			return
		}
	}
	setDBManagerPolicyHeaders(w.Header())
	w.Header().Set("Content-Type", dbmScreenType(name))
	w.Header().Set("Content-Length", strconv.Itoa(len(body)))
	w.WriteHeader(http.StatusOK)
	if r.Method == http.MethodGet {
		_, _ = w.Write(body)
	}
}

// dbmScreenTypes are the types the screens' files are served with; any other
// file is served as bytes (nosniff keeps a browser from guessing).
var dbmScreenTypes = map[string]string{
	".html":  "text/html; charset=utf-8",
	".js":    "text/javascript; charset=utf-8",
	".mjs":   "text/javascript; charset=utf-8",
	".css":   "text/css; charset=utf-8",
	".json":  "application/json",
	".svg":   "image/svg+xml",
	".png":   "image/png",
	".ico":   "image/x-icon",
	".woff2": "font/woff2",
	".txt":   "text/plain; charset=utf-8",
}

func dbmScreenType(name string) string {
	if kind, ok := dbmScreenTypes[strings.ToLower(path.Ext(name))]; ok {
		return kind
	}
	return "application/octet-stream"
}

// dbManagerContentSecurityPolicy is the door's constant for the screens and
// every proxied answer: the tool's own text (design B.7).
const dbManagerContentSecurityPolicy = "default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data:; " +
	"connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'"

// setDBManagerPolicyHeaders sets the policy of the screens and of every
// proxied answer (design B.5, B.7), overwriting anything set before.
func setDBManagerPolicyHeaders(h http.Header) {
	h.Set("Content-Security-Policy", dbManagerContentSecurityPolicy)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("Cross-Origin-Opener-Policy", "same-origin")
	h.Set("Cross-Origin-Resource-Policy", "same-origin")
	h.Set("X-Frame-Options", "DENY")
	h.Set("Strict-Transport-Security", "max-age=31536000")
	h.Set("Cache-Control", "no-store")
}

// ---- the listener (design B.1), built the way of dbtool_listener.go ----

const (
	dbmListenerOff       = "off"
	dbmListenerListening = "listening"
	dbmListenerClosed    = "closed"
)

// dbmListenerState is the door's listener: why it is not bound (Code: a
// design C.7 code), or that it listens.
type dbmListenerState struct {
	mu       sync.Mutex
	started  bool
	stopping bool
	binding  bool
	server   *http.Server
	config   *tls.Config
	names    []string
	state    string
	code     string
	site     string
	tried    time.Time
	// Part C (design C.6): stopped: the panel's start stopped every earlier
	// instance, so the door may bind; reason: the Agent's code while it has
	// not (DBM_STOP_FAILED). Fix round 1: stopped goes back to false whenever
	// the door finds the tool not installed, so a door that binds again after
	// the tool is turned on stops every instance first, as at the panel's
	// start; restartBegun is when that stop was first tried.
	stopped      bool
	reason       string
	failedLogged bool
	// stopLogged: the first successful stop was logged (slice S3).
	stopLogged   bool
	restartBegun time.Time
	// listening is state == dbmListenerListening, stored under mu wherever
	// state enters or leaves listening (bindDBManagerDoor,
	// recordDBManagerEnded, dbmCloseDoorOff), so that the panel's page policy
	// reads it without mu (dbmDoorListening).
	listening atomic.Bool
}

// dbmDoorListening says whether the door listens now: the condition the Open
// route requires (dbmanager_target.go), read without the listener's lock, so
// a panel page never waits for the door. The panel's page policy names the
// door's origin only while it is true (security.go).
func (p *Panel) dbmDoorListening() bool {
	return dbManagerScreens != nil && p.dbManager.listener.listening.Load()
}

// dbmListenerView is the listener's state for the card and Services (S3).
type dbmListenerView struct {
	State  string
	Code   string
	Site   string
	Reason string
}

// dbManagerListenerView reads the door's state; it never calls the Agent and
// never repeats a stop (design C.6, P0.2).
func (p *Panel) dbManagerListenerView() dbmListenerView {
	l := &p.dbManager.listener
	l.mu.Lock()
	defer l.mu.Unlock()
	return dbmListenerView{State: l.state, Code: l.code, Site: l.site, Reason: l.reason}
}

// dbManagerInstalledRead asks the Agent whether the tool is installed
// (DBManager.State with no subscription answers OK only when its four files
// are present and sealed, design F and D.5); swapped by tests. It answers
// (true, nil) when installed and (false, nil) only for the Agent's exact
// "not installed" (DBM_OFF); any other answer is an error: a
// *dbmInstallStateError for another stable state (partly installed, a record
// that cannot be read, not carried; the door does not bind and keeps that
// code, and while it listens a partly installed tool or an unreadable record
// closes it: fix round 1 of S3, decision 2), any
// other error for a read that failed (fix round 1).
var dbManagerInstalledRead = func(p *Panel, ctx context.Context) (bool, error) {
	if p == nil || p.agentClient == nil {
		return false, errors.New("the Agent is not connected")
	}
	readCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	var answer transport.DBManagerResponse
	err := p.callAgentContext(readCtx, "DBManager.State", &transport.DBManagerRequest{}, &answer)
	// Slice S3: the full reading is kept for Components (protection,
	// findings, owed work); logged only when it changes.
	p.dbManager.agentState.note(answer, err, time.Now())
	if err != nil {
		return false, err
	}
	switch {
	case answer.OK:
		return true, nil
	case answer.Code == string(dbmCodeOff):
		return false, nil
	case answer.Kind == transport.DBManagerKindUnknown:
		return false, errors.New("the Agent could not read the tool's state")
	}
	return false, &dbmInstallStateError{code: dbmAgentCode(answer)}
}

// dbmInstallStateError is a stable state of the tool that is not "installed"
// and not "not installed" (DBM_PARTLY_INSTALLED, DBM_NOT_CARRIED, ...).
type dbmInstallStateError struct{ code string }

func (e *dbmInstallStateError) Error() string { return "the database tool is not ready: " + e.code }

// dbmNotInstalledCode is the door's closed code for a reading that is not
// "installed" (fix round 1 of S3, decision 2): the Agent's own code for a
// tool partly installed, a record that cannot be read and no program carried;
// DBM_OFF for "not installed" and any other stable state.
func dbmNotInstalledCode(notReady *dbmInstallStateError) string {
	if notReady != nil {
		switch dbmCode(notReady.code) {
		case dbmCodePartlyInstalled, dbmCodeRecordUnread, dbmCodeNotCarried:
			return notReady.code
		}
	}
	return string(dbmCodeOff)
}

// dbmDoorClosesOn: the readings that close a door that listens (decision 2):
// a tool verified partly installed, and a record that cannot be read (the
// door fails closed). "Not installed" closes it through dbmToolGone.
func dbmDoorClosesOn(notReady *dbmInstallStateError) bool {
	if notReady == nil {
		return false
	}
	code := dbmCode(notReady.code)
	return code == dbmCodePartlyInstalled || code == dbmCodeRecordUnread
}

// dbmInstalled reads dbManagerInstalledRead with a panic in it caught as a
// failed read (fix round 1).
func (p *Panel) dbmInstalled() (installed bool, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			log.Printf("[dbmanager] reading whether the database tool is installed met an error and caught it")
			installed, err = false, errDBMCallPanicked
		}
	}()
	return dbManagerInstalledRead(p, context.Background())
}

// startDBManagerDoor opens the door once, after the startup gate opened. It
// never returns an error and never panics: without HTTPS or without screens
// it records why and binds nothing (no Agent call is made without screens).
func (p *Panel) startDBManagerDoor(config *tls.Config, tlsOn bool) {
	defer func() {
		if recovered := recover(); recovered != nil {
			log.Printf("[dbmanager] the database tool's door could not start; the panel runs on without it")
		}
	}()
	l := &p.dbManager.listener
	l.mu.Lock()
	if l.started {
		l.mu.Unlock()
		return
	}
	l.started = true
	switch {
	case dbManagerScreens == nil:
		l.state, l.code = dbmListenerOff, "DBM_NO_SCREENS"
		l.mu.Unlock()
		return
	case !tlsOn || config == nil:
		l.state, l.code = dbmListenerOff, "DBM_NOT_HTTPS"
		l.mu.Unlock()
		log.Printf("[dbmanager] the panel runs without HTTPS, so the database tool's door on port %d is not opened", panellisten.DBManagerPort)
		// Fix round 2 of S3 (decision 1): no door holds 1925, so a rule an
		// earlier process left is taken out by the door's narrowed step, at a
		// beat of its own (the door has no timer here).
		p.dbManager.fwFollow.mu.Lock()
		p.dbManager.fwFollow.started = time.Now()
		p.dbManager.fwFollow.mu.Unlock()
		go p.dbmRunWithoutDoor()
		return
	}
	l.config = config.Clone()
	l.names = dbToolsCertificateNames(l.config)
	// The door binds only after the panel's start stopped every earlier
	// instance (design C.6): until then it is closed, starting.
	l.state, l.code = dbmListenerClosed, "DBM_STARTING"
	l.mu.Unlock()
	// Fix round 1 of S3 (decision 1): the door's firewall sync counts the
	// start's quiet from here.
	p.dbManager.fwFollow.mu.Lock()
	p.dbManager.fwFollow.started = time.Now()
	p.dbManager.fwFollow.mu.Unlock()
	p.dbmFillPartB()
	p.dbmFillPartC()
	go p.dbmRunDoor()
}

// newDBManagerDoorServer is the panel's server for the door, with a read
// deadline above the door's deadline for one proxied request
// (dbmProxyDeadline plus dbmDoorReadMargin).
func newDBManagerDoorServer(address string, handler http.Handler) *http.Server {
	server := newPanelHTTPServer(address, handler)
	server.ReadTimeout = dbmProxyDeadline + dbmDoorReadMargin
	return server
}

// bindDBManagerDoor binds and serves the door unless it listens or cannot;
// it records why it did not. Safe to call again (ensureDBManagerDoor).
func (p *Panel) bindDBManagerDoor() (view dbmListenerView) {
	defer func() {
		if recovered := recover(); recovered != nil {
			log.Printf("[dbmanager] binding the database tool's door failed; the panel runs on without it")
			view = p.dbManagerListenerView()
		}
	}()
	l := &p.dbManager.listener
	l.mu.Lock()
	if !l.started || l.stopping || l.binding || !l.stopped || l.state == dbmListenerListening || l.config == nil || dbManagerScreens == nil {
		l.mu.Unlock()
		return p.dbManagerListenerView()
	}
	l.binding, l.tried = true, time.Now()
	config := l.config
	l.mu.Unlock()
	defer func() {
		l.mu.Lock()
		l.binding = false
		l.mu.Unlock()
	}()
	closed := func(code, site string) dbmListenerView {
		l.mu.Lock()
		l.state, l.code, l.site = dbmListenerClosed, code, site
		l.mu.Unlock()
		return p.dbManagerListenerView()
	}
	installed, err := p.dbmInstalled()
	var notReady *dbmInstallStateError
	switch {
	case errors.As(err, &notReady), err == nil && !installed:
		// Not installed (or partly installed, its record unreadable, no
		// program): the door binds again only after the tool is turned on and
		// every instance was stopped once more (the timer, dbmRebind). Fix
		// round 1 of S3 (decision 2): the door keeps the Agent's code.
		l.mu.Lock()
		l.stopped = false
		l.mu.Unlock()
		return closed(dbmNotInstalledCode(notReady), "")
	case err != nil:
		return closed("DBM_STATE_UNKNOWN", "")
	}
	address, err := panellisten.WithPort(listenAddr(), panellisten.DBManagerPort)
	if err != nil {
		return closed("DBM_PORT_IN_USE", "")
	}
	if panelPort() == panellisten.DBManagerPort {
		return closed("DBM_PORT_IN_USE", "")
	}
	// A Node.js site recorded on 1925 keeps it: the door never takes it and
	// the site is never stopped; a check that cannot be read is no bind.
	name, err := p.nodeSiteOnPort(panellisten.DBManagerPort)
	if err != nil {
		return closed("DBM_PORT_UNCHECKED", "")
	}
	if name != "" {
		return closed("DBM_PORT_SITE", name)
	}
	listener, err := dbToolsListen(address)
	if err != nil {
		return closed("DBM_PORT_IN_USE", "")
	}
	server := newDBManagerDoorServer(address, p.dbManagerHandler())
	server.TLSConfig = config
	server.ErrorLog = log.New(io.Discard, "", 0)
	l.mu.Lock()
	if l.stopping || !l.stopped {
		// The panel stops, or the tool was turned off while the door bound.
		l.mu.Unlock()
		_ = listener.Close()
		return p.dbManagerListenerView()
	}
	l.server, l.state, l.code, l.site, l.restartBegun = server, dbmListenerListening, "", "", time.Time{}
	l.listening.Store(true)
	// Registrations may be sent again (fix round 2).
	p.dbManager.shut.Store(false)
	l.mu.Unlock()
	log.Printf("[dbmanager] the database tool's door listens on port %d", panellisten.DBManagerPort)
	go func() {
		defer func() {
			if recovered := recover(); recovered != nil {
				log.Printf("[dbmanager] the database tool's door stopped; the panel runs on")
				p.recordDBManagerEnded(server, errors.New("stopped"))
			}
		}()
		err := dbToolsServe(server, listener)
		p.recordDBManagerEnded(server, err)
	}()
	return p.dbManagerListenerView()
}

func (p *Panel) recordDBManagerEnded(server *http.Server, err error) {
	l := &p.dbManager.listener
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.server != server {
		return
	}
	l.server = nil
	l.listening.Store(false)
	if errors.Is(err, http.ErrServerClosed) {
		l.state, l.code = dbmListenerClosed, ""
		return
	}
	l.state, l.code = dbmListenerClosed, "DBM_PORT_IN_USE"
	// No window can be reached any more: nothing registers from now on (fix
	// round 2), every one ends, with its end call; the timer binds again.
	p.dbManager.shut.Store(true)
	p.dbManager.background(func() { p.dbManager.endWhere(dbmFilter{All: true}, dbmCodeOpenAgain) })
	// Fix round 1 of S3 (decision 1): the door's timer beats now, so that
	// CelikPanel's firewall stops letting 1925 in for a door that lost it.
	p.dbmKick()
}

// ensureDBManagerDoor binds again when the door does not listen, at most every
// dbmRebindEvery: for part C's sweep and for turning the tool on (S3).
func (p *Panel) ensureDBManagerDoor() dbmListenerView {
	l := &p.dbManager.listener
	l.mu.Lock()
	recent := time.Since(l.tried) < dbmRebindEvery
	l.mu.Unlock()
	if recent {
		return p.dbManagerListenerView()
	}
	return p.bindDBManagerDoor()
}

// dbmRebind is the timer's way back to a bound door (fix round 1). When the
// door last found the tool not installed (stopped false), it reads the
// installation first: still not installed, nothing more (DBM_OFF); a read
// that failed, DBM_STATE_UNKNOWN; installed, the same start path as the
// panel's start (design C.6): StopInstances must succeed, then the bind. A
// door whose start's stop holds binds again directly (a port freed, a site
// moved, a state read again).
func (p *Panel) dbmRebind(now time.Time) dbmListenerView {
	l := &p.dbManager.listener
	l.mu.Lock()
	if !l.started || l.stopping || l.binding || l.config == nil || l.state == dbmListenerListening {
		l.mu.Unlock()
		return p.dbManagerListenerView()
	}
	stopped := l.stopped
	l.mu.Unlock()
	if stopped {
		return p.ensureDBManagerDoor()
	}
	installed, err := p.dbmInstalled()
	var notReady *dbmInstallStateError
	closed := func(code string) dbmListenerView {
		l.mu.Lock()
		if l.state != dbmListenerListening {
			l.state, l.code, l.site = dbmListenerClosed, code, ""
		}
		l.restartBegun = time.Time{}
		l.mu.Unlock()
		return p.dbManagerListenerView()
	}
	switch {
	case errors.As(err, &notReady), err == nil && !installed:
		return closed(dbmNotInstalledCode(notReady))
	case err != nil:
		return closed("DBM_STATE_UNKNOWN")
	}
	l.mu.Lock()
	if l.restartBegun.IsZero() {
		l.restartBegun = now
	}
	begun := l.restartBegun
	l.mu.Unlock()
	if !p.dbmStartStop(begun, now) {
		return p.dbManagerListenerView()
	}
	return p.bindDBManagerDoor()
}

// dbmCloseDoorOff closes the door because the tool is not installed any
// more (its removal went through, or the timer read DBM_OFF while the door
// listened; fix round 1): every window ends with "turned off" and its end
// call, the listener closes (requests in flight get a bounded time), and the
// door binds again only after the tool is turned on and every instance was
// stopped once more (dbmRebind). It never runs at the panel's stop. Fix
// round 2: nothing registers from its first step (an enter in flight ends in
// the door's "open again" answer, never in a live window).
func (p *Panel) dbmCloseDoorOff() {
	p.dbmCloseDoorFor(dbmCodeOff, dbmCodeTurnedOff)
}

// dbmCloseDoorFor is dbmCloseDoorOff with the door's code and the windows'
// cause (fix round 1 of S3, decision 2: a tool verified partly installed, or
// a record that cannot be read, closes the door the same way with its own
// code; its windows end with "open it again", whose press then reads why).
func (p *Panel) dbmCloseDoorFor(code, cause dbmCode) {
	p.dbManager.shut.Store(true)
	p.dbManager.endWhere(dbmFilter{All: true}, cause)
	l := &p.dbManager.listener
	l.mu.Lock()
	if l.config == nil || l.stopping {
		// A door that never ran (no screens, no HTTPS) keeps its state; at
		// the panel's stop closeDBManagerDoor closes it.
		l.mu.Unlock()
		return
	}
	server := l.server
	l.server, l.stopped, l.restartBegun = nil, false, time.Time{}
	l.state, l.code, l.site = dbmListenerClosed, string(code), ""
	l.listening.Store(false)
	l.mu.Unlock()
	if server != nil {
		log.Printf("[dbmanager] the database tool reads %s, so its door on port %d is closed", code, panellisten.DBManagerPort)
		ctx, cancel := context.WithTimeout(context.Background(), dbmDoorCloseBound)
		defer cancel()
		if err := server.Shutdown(ctx); err != nil {
			_ = server.Close()
		}
	}
}

// dbmDoorCloseBound bounds the door's own close: at the panel's stop (its
// listener, the requests in flight and the clean stop's StopInstances), and
// when the tool is turned off. A variable only so tests can shorten it.
var dbmDoorCloseBound = 5 * time.Second

// closeDBManagerDoor closes the door at the panel's stop; nothing binds it
// again in this process. The listener closes first, so no new request can
// start an instance; then every instance is asked to stop, bounded (design
// C.5: "the panel stopped cleanly"); then the requests in flight finish
// within ctx.
func (p *Panel) closeDBManagerDoor(ctx context.Context) {
	// Nothing registers from here on (fix round 2): an enter in flight ends in
	// the door's "open again" answer, never in a live window after the stop.
	p.dbManager.shut.Store(true)
	l := &p.dbManager.listener
	l.mu.Lock()
	l.stopping = true
	// Again under the listener's lock: a bind that cleared it before this
	// lock was taken cannot run after it (it checks stopping).
	p.dbManager.shut.Store(true)
	server := l.server
	l.mu.Unlock()
	p.dbManager.closeRun()
	shut := make(chan struct{})
	go func() {
		defer close(shut)
		defer func() { _ = recover() }()
		if server != nil {
			if err := server.Shutdown(ctx); err != nil {
				_ = server.Close()
			}
		}
	}()
	p.dbmCleanStop(ctx)
	<-shut
}

// panelStopOrder is the panel's wait and stop as main wires it (fix round 1):
// wait serves the panel until its stop; stop closes when the stop signal
// came. At that signal the 1924 door closes in the background within its
// own ten seconds, as before, and the 1925 door closes with its own context
// (dbmDoorCloseBound), beside the panel's own shutdown. After wait returned
// for a stop, the 1925 door's close is waited for (its StopInstances is
// sent whenever the Agent answers within the bound), never longer than the
// bound and a second: the panel's stop, and an update's restart, are never
// held beyond it. A wait that ended without a stop (the panel's server
// failed) returns at once, as before.
func (p *Panel) panelStopOrder(stop <-chan struct{}, wait func() error) error {
	closed := make(chan struct{})
	go func() {
		<-stop
		go func() {
			defer func() { _ = recover() }()
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			p.closeDBToolsDoor(ctx)
		}()
		defer close(closed)
		defer func() {
			if recovered := recover(); recovered != nil {
				log.Printf("[dbmanager] closing the database tool's door met an error and caught it; the panel stops")
			}
		}()
		ctx, cancel := context.WithTimeout(context.Background(), dbmDoorCloseBound)
		defer cancel()
		p.closeDBManagerDoor(ctx)
	}()
	err := wait()
	select {
	case <-stop:
		timer := time.NewTimer(dbmDoorCloseBound + time.Second)
		defer timer.Stop()
		select {
		case <-closed:
		case <-timer.C:
		}
	default:
	}
	return err
}
