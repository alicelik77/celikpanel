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
	"time"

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
//     closed with DBM_PORT_SITE). No released build carries the screens, so
//     no released build binds it.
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
	// dbmProxyDeadline: one total deadline per proxied request (design B.6).
	dbmProxyDeadline = 300 * time.Second
	// dbmTouchDeadline: the control calls' deadline (design C.4).
	dbmTouchDeadline = 15 * time.Second
	// dbmFormMax bounds the enter and end forms.
	dbmFormMax = 1024
	// dbmRebindEvery bounds the binds ensureDBManagerDoor makes.
	dbmRebindEvery = 10 * time.Second
)

// dbmRegisterDeadline: the registration's one total deadline (design C.3:
// connect, write, read); a variable only so tests can shorten it.
var dbmRegisterDeadline = 20 * time.Second

// dbManagerScreens are the tool's screens (design E.2): nil in a build that
// carries none, which is every build until the delivery slice embeds the
// pinned release's screens/ folder; tests give a small stand-in. With no
// screens the door is never bound.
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
}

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
type dbmEnd struct {
	subscription int64
	binding      string
}

// mintPass keeps a new 1925 pass, hashed, and returns it (part B's pass route
// calls it with the target function's values). At most
// dbToolsPassesPerSession open passes per panel session, as the 1924 door.
func (s *dbManagerState) mintPass(pass dbmPass, now time.Time) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	ends := s.sweepLocked(now)
	defer func() { go dbmSendEnds(s, ends) }()
	open := 0
	for _, kept := range s.passes {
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

// sweepLocked forgets expired passes, and ends every window whose start code
// expired unused (it can never be reached: no page will ever hold its key).
// A started window is never ended here; its idle and life are checked at
// each request and, from part C, by the door's sweep.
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
	// A set without a window is forgotten a minute after it was made (an
	// enter that made it and then failed); its cookie is then replaced at
	// the next enter, with nothing to end.
	for hash, set := range s.sets {
		if now.Sub(set.created) < dbmStartLife {
			continue
		}
		used := false
		for _, window := range s.windows {
			if window.setHash == hash {
				used = true
				break
			}
		}
		if !used {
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
		}, now)
	}
	if window.binding == "" {
		return nil
	}
	return []dbmEnd{{subscription: window.target.Subscription, binding: window.binding}}
}

func dbmEndedClient(client, setHash string) string {
	return dbToolsHash("client:" + client + "\x00set:" + setHash)
}

// dbmSendEnds hands each end to part C's end seam; it never blocks a request
// (the seam queues; its production value refuses and nothing was registered).
func dbmSendEnds(s *dbManagerState, ends []dbmEnd) {
	for _, end := range ends {
		_ = s.seams.end().End(end.subscription, end.binding)
	}
}

// endWindow ends one window by id and sends its end call.
func (s *dbManagerState) endWindow(id string, code dbmCode, minutes int) {
	s.mu.Lock()
	ends := s.endWindowLocked(id, code, time.Now(), minutes)
	s.mu.Unlock()
	dbmSendEnds(s, ends)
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
		writeDBManagerErrorJSON(w, status, code, minutes)
		return
	}
	writeDBManagerPage(w, status, code, minutes)
}

// dbmNamedWindow is the live, started window the request's key names, with
// no other check: a refusal of a request from the window's own page ends it
// (dbmRefuse). "" when the request names none.
func (p *Panel) dbmNamedWindow(r *http.Request) string {
	key := dbmOneValue(r, dbmWindowHeader)
	if key == "" {
		return ""
	}
	s := &p.dbManager
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.keys[dbToolsHash(key)]
}

// dbManagerHandler is the door's handler: its own, never DefaultServeMux. A
// panic in it is caught (dbmRecover) and the panel runs on.
func (p *Panel) dbManagerHandler() http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		w := &dbmWriter{ResponseWriter: rw}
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
		if !dbToolsPathClean(r) {
			if api || door {
				p.dbmRefuse(w, http.StatusNotFound, dbmCodeNotFound, 0, p.dbmNamedWindow(r), api)
				return
			}
			writeDBManagerPage(w, http.StatusNotFound, dbmCodeNotFound, 0)
			return
		}
		switch {
		case strings.HasPrefix(requested, dbmAPIPrefix):
			p.serveDBManagerAPI(w, r)
		case api:
			p.dbmRefuse(w, http.StatusNotFound, dbmCodeNotFound, 0, p.dbmNamedWindow(r), true)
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
			p.dbmRefuse(w, http.StatusNotFound, dbmCodeNotFound, 0, p.dbmNamedWindow(r), false)
		default:
			p.serveDBManagerScreen(w, r)
		}
	})
}

// dbmWriter remembers whether the answer began, for dbmRecover.
type dbmWriter struct {
	http.ResponseWriter
	wrote bool
}

func (w *dbmWriter) WriteHeader(code int) {
	if code >= 200 {
		w.wrote = true
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *dbmWriter) Write(body []byte) (int, error) {
	w.wrote = true
	return w.ResponseWriter.Write(body)
}

func (w *dbmWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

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
	// sign-in ends in under two minutes.
	idleSeconds, lifeSeconds, limitsErr := p.dbmRegistrationLimits(r.Context(), pass.sessionHash, now)
	if limitsErr != nil {
		p.dbmEnterRefused(w, admitted, pass, target, limitsErr)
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
	}, now)
	if err != nil {
		p.dbmRefuse(w, 0, dbmCodeDoorFault, 0, "", false)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), dbmRegisterDeadline)
	err = p.dbManager.seams.registration().Register(ctx, dbmRegistration{
		Target: target, Binding: binding, Origin: dbmOriginOf(host),
		ReturnLink:       "https://" + net.JoinHostPort(host, strconv.Itoa(originPort)) + "/databases",
		PanelSessionHash: pass.sessionHash, UserID: pass.userID,
		Language: accountMailLang(r.Header.Get("Accept-Language")), Idle: idleSeconds, Life: lifeSeconds,
	})
	cancel()
	if err != nil {
		var refusal *dbmSeamRefusal
		if errors.Is(err, errDBManagerNotBuilt) || errors.As(err, &refusal) {
			// Nothing was registered: the record goes without an end call.
			p.dbManager.forgetWindow(id)
		} else {
			// Unknown result: the record ends and its binding goes to the end
			// seam (design C.3 step 5).
			p.dbManager.endWindow(id, dbmCodeNotReachable, 0)
		}
		p.dbmEnterRefused(w, admitted, pass, target, err)
		return
	}
	start, live, ended := p.dbManager.windowLive(id, now)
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
	p.dbmRefuseSeam(w, err)
}

// dbmRefuseSeam answers a seam's refusal at enter: not built (passing); a
// refusal with its C.7 code and that code's page (the window was never made
// live; a code the door has no page for gets the generic enter page); an
// unknown result with its code (the record ended and its end was sent); any
// other error as the instance not answering (passing).
func (p *Panel) dbmRefuseSeam(w http.ResponseWriter, err error) {
	var refusal *dbmSeamRefusal
	var unknown *dbmUnknownResult
	switch {
	case errors.Is(err, errDBManagerNotBuilt):
		p.dbmRefuse(w, 0, dbmCodeNotAvailable, 0, "", false)
	case errors.As(err, &refusal):
		status := refusal.Status
		if status == 0 {
			status = http.StatusConflict
		}
		code := dbmCode(refusal.Code)
		if _, known := dbmWords[code]; !known {
			code = dbmCodeEnterRefused
		}
		w.Header().Set("X-CelikPanel-Door-Refusal", refusal.Code)
		p.dbmRefuse(w, status, code, 0, "", false)
	case errors.As(err, &unknown):
		code := dbmCode(unknown.Code)
		if _, known := dbmWords[code]; !known {
			code = dbmCodeNotAnswering
		}
		w.Header().Set("X-CelikPanel-Door-Refusal", string(code))
		p.dbmRefuse(w, http.StatusConflict, code, 0, "", false)
	default:
		p.dbmRefuse(w, 0, dbmCodeNotAnswering, 0, "", false)
	}
}

// dbmRegistrationLimits are the registered idle and life in whole seconds
// (design C.4): life = min(24 h, the panel session's remaining life); idle =
// the window's idle + 120 s, at most the life. Under two minutes of life
// nothing is sent (DBM_LIFE_TOO_SHORT).
func (p *Panel) dbmRegistrationLimits(ctx context.Context, sessionHash string, now time.Time) (int64, int64, error) {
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
	idle := dbmWindowIdle(p.panelAccess(ctx).idle) + 2*time.Minute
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
	ends = s.sweepLocked(now)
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
// door's cookies, dbtool_ended.go): a cookie of another process means the
// panel restarted.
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
	s.windows[id] = &window
	return id, nil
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
	if sub := s.subs[window.target.Subscription]; window.stopped || (sub != nil && sub.stop != nil && sub.stop.kind == dbmStopSafety) {
		// Its instance was stopped (or is being stopped) to close a window
		// safely while it registered: it ends with that page, and its end
		// call is owed (a registration may have reached a new instance).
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
	case errCodeAccountSuspended, errCodeSubscriptionSuspended:
		return dbmCodeSuspended, 0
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
	s.mu.Lock()
	ends := s.sweepLocked(now)
	id := s.keys[keyHash]
	var window dbmWindow
	var set dbmSet
	found := false
	if kept, ok := s.windows[id]; ok && id != "" {
		window, found = *kept, true
		if kept, ok := s.sets[window.setHash]; ok {
			set = *kept
		}
	}
	code, minutes := dbmCodeOpenAgain, 0
	if !found {
		code, minutes = s.whyEndedLocked(keyHash, cookieValue, client, now)
	}
	s.mu.Unlock()
	dbmSendEnds(s, ends)
	if !found {
		p.dbmRefuse(w, http.StatusGone, code, minutes, "", true)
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
	access := p.panelAccess(r.Context())
	idle := dbmWindowIdle(access.idle)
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
		s.mu.Lock()
		if kept, ok := s.windows[id]; ok {
			kept.lastUse = now
			window.lastUse = now
		}
		s.mu.Unlock()
	}
	return dbmAdmitted{request: admitted, window: window, set: set}, true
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
// window's set at its address; "panel restarted" for a door cookie another
// panel process gave; otherwise the generic code.
func (s *dbManagerState) whyEndedLocked(keyHash, cookieValue, client string, now time.Time) (dbmCode, int) {
	if ended, ok := s.ended[keyHash]; ok && now.Sub(ended.at) < dbToolsEndedLife && cookieValue != "" {
		if subtle.ConstantTimeCompare([]byte(ended.client), []byte(dbmEndedClient(client, dbToolsHash(cookieValue)))) == 1 {
			return dbmCode(ended.cause), ended.minutes
		}
		return dbmCodeOpenAgain, 0
	}
	if instance, _, found := strings.Cut(cookieValue, "."); cookieValue != "" && (!found || s.instance == "" || instance != s.instance) {
		return dbmCodePanelRestarted, 0
	}
	return dbmCodeOpenAgain, 0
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

func (p *Panel) dbmState(r *http.Request, window dbmWindow, set dbmSet, now time.Time) dbmStateAnswer {
	idle := dbmWindowIdle(p.panelAccess(r.Context()).idle)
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
	s.mu.Lock()
	ends := s.sweepLocked(now)
	start, found := s.starts[codeHash]
	var window dbmWindow
	if found {
		if kept, ok := s.windows[start.windowID]; ok && kept.keyHash == "" {
			window = *kept
		} else {
			found = false
		}
	}
	s.mu.Unlock()
	dbmSendEnds(s, ends)
	if code == "" || !found {
		// Unknown, spent or too old: over for that page; no live window is
		// named, so none ends.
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
	s.mu.Lock()
	kept, ok := s.windows[start.windowID]
	_, codeStill := s.starts[codeHash]
	if ok && codeStill && kept.keyHash == "" {
		delete(s.starts, codeHash)
		kept.keyHash, kept.lastUse = dbToolsHash(key), now
		if s.keys == nil {
			s.keys = map[string]string{}
		}
		s.keys[kept.keyHash] = kept.id
		window = *kept
		if setKept, found := s.sets[window.setHash]; found {
			set = *setKept
		}
	} else {
		ok = false
	}
	s.mu.Unlock()
	if !ok {
		// Another request traded the code first (accepted once).
		p.dbmRefuse(w, http.StatusGone, dbmCodeOpenAgain, 0, "", true)
		return
	}
	answer := p.dbmState(r, window, set, now)
	answer.Window = key
	writeDBManagerJSON(w, http.StatusOK, answer)
}

// serveDBManagerEnd ends the window the key names (amendment point 2): the
// key in X-CDM-Window, or for a beacon as the form body k=<key>. It answers
// 204 whether or not a window was named, so it tells nothing.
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
	if key != "" {
		s := &p.dbManager
		s.mu.Lock()
		id := s.keys[dbToolsHash(key)]
		s.mu.Unlock()
		if id != "" {
			// Only the window's own page holds its key (memory only, never in
			// an address): ending is what it asked for.
			s.endWindow(id, dbmCodeOpenAgain, 0)
		}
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
		p.dbmRefuse(w, 0, dbmCodeNotAvailable, 0, "", true)
		return
	case errors.Is(err, errDBMSignInGone):
		// The tool holds no sign-in for this window any more (design C.7,
		// DBM_RESTARTED): restarted, or the tool's own end.
		p.dbmSignInGone(w, r.Context(), admitted.window)
		return
	}
	// A timed-out touch is counted by the toucher (two in a row stop the
	// instance, design C.5); the door's clock was touched. A window ended
	// while the touch was under way answers its end.
	if !p.dbManager.windowKept(admitted.window.id) {
		code, minutes := p.dbManager.endedCause(admitted.window, now)
		p.dbmRefuse(w, http.StatusGone, code, minutes, "", true)
		return
	}
	writeDBManagerJSON(w, http.StatusOK, p.dbmState(r, admitted.window, admitted.set, now))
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
	writeDBManagerJSON(w, http.StatusOK, p.dbmState(r, admitted.window, admitted.set, now))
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
		s.mu.Lock()
		if set, ok := s.sets[dbToolsHash(value)]; ok && set.panelPort > 0 {
			port = set.panelPort
		}
		s.mu.Unlock()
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
		minutes = int(dbmWindowIdle(p.panelAccess(r.Context()).idle) / time.Minute)
	}
	writeDBManagerPage(w, http.StatusOK, code, minutes)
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
		s.mu.Lock()
		_, counted = s.sets[dbToolsHash(value)]
		counted = !counted
		s.mu.Unlock()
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
	// not (DBM_STOP_FAILED).
	stopped      bool
	reason       string
	failedLogged bool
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
// are present and sealed, design F and D.5); swapped by tests.
var dbManagerInstalledRead = func(p *Panel, ctx context.Context) (bool, error) {
	if p == nil || p.agentClient == nil {
		return false, errors.New("the Agent is not connected")
	}
	readCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	var answer transport.DBManagerResponse
	if err := p.callAgentContext(readCtx, "DBManager.State", &transport.DBManagerRequest{}, &answer); err != nil {
		return false, err
	}
	if answer.OK {
		return true, nil
	}
	if answer.Kind == transport.DBManagerKindUnknown {
		return false, errors.New("the Agent could not read the tool's state")
	}
	return false, nil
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
		return
	}
	l.config = config.Clone()
	l.names = dbToolsCertificateNames(l.config)
	// The door binds only after the panel's start stopped every earlier
	// instance (design C.6): until then it is closed, starting.
	l.state, l.code = dbmListenerClosed, "DBM_STARTING"
	l.mu.Unlock()
	p.dbmFillPartB()
	p.dbmFillPartC()
	go p.dbmRunDoor()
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
	installed, err := dbManagerInstalledRead(p, context.Background())
	if err != nil {
		return closed("DBM_STATE_UNKNOWN", "")
	}
	if !installed {
		return closed("DBM_OFF", "")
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
	server := newPanelHTTPServer(address, p.dbManagerHandler())
	server.TLSConfig = config
	server.ErrorLog = log.New(io.Discard, "", 0)
	l.mu.Lock()
	if l.stopping {
		l.mu.Unlock()
		_ = listener.Close()
		return p.dbManagerListenerView()
	}
	l.server, l.state, l.code, l.site = server, dbmListenerListening, "", ""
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
	if errors.Is(err, http.ErrServerClosed) {
		l.state, l.code = dbmListenerClosed, ""
		return
	}
	l.state, l.code = dbmListenerClosed, "DBM_PORT_IN_USE"
	// No window can be reached any more: every one ends, with its end call;
	// the timer binds again.
	go p.dbManager.endWhere(dbmFilter{All: true}, dbmCodeOpenAgain)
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

// closeDBManagerDoor closes the door at the panel's stop; nothing binds it
// again in this process. The listener closes first, so no new request can
// start an instance; then every instance is asked to stop, bounded (design
// C.5: "the panel stopped cleanly"); then the requests in flight finish
// within ctx.
func (p *Panel) closeDBManagerDoor(ctx context.Context) {
	l := &p.dbManager.listener
	l.mu.Lock()
	l.stopping = true
	server := l.server
	l.mu.Unlock()
	p.dbManager.closeRun()
	shut := make(chan struct{})
	go func() {
		defer close(shut)
		if server != nil {
			if err := server.Shutdown(ctx); err != nil {
				_ = server.Close()
			}
		}
	}()
	p.dbmCleanStop(ctx)
	<-shut
}
