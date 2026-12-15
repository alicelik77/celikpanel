package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"
)

// Slice S2b, part A (11 December 2026): the database tool's door on port
// 1925 (dbmanager_door.go, dbmanager_proxy.go, dbmanager_words.go,
// dbmanager_seams.go). Test values only: no real cookie, pass, key or
// binding appears here, and none is printed.

const dbmTestSubscription = 9822

// dbmTouchFunc is a touch seam that runs a function (and answers nil).
type dbmTouchFunc func()

func (f dbmTouchFunc) Touch(context.Context, int64, string) error { f(); return nil }

// dbmFakes stands in for parts B and C behind the door's seams.
type dbmFakes struct {
	mu          sync.Mutex
	targetErr   error
	targetPanic bool
	registerErr error
	registered  []dbmRegistration
	ended       []dbmEnd
	touched     int
	touchErr    error
}

func (f *dbmFakes) CheckAtEnter(_ context.Context, _ *Caller, pass dbmPass) (dbmTarget, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.targetPanic {
		panic("the target check exploded")
	}
	if f.targetErr != nil {
		return dbmTarget{}, f.targetErr
	}
	return dbmTarget{Subscription: dbmTestSubscription, DomainID: 1, DatabaseID: pass.databaseID, DatabaseUserID: pass.databaseUserID}, nil
}

func (f *dbmFakes) Register(_ context.Context, registration dbmRegistration) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.registerErr != nil {
		return f.registerErr
	}
	f.registered = append(f.registered, registration)
	return nil
}

func (f *dbmFakes) End(subscription int64, binding string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.ended = append(f.ended, dbmEnd{subscription: subscription, binding: binding})
	return nil
}

func (f *dbmFakes) Touch(context.Context, int64, string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.touched++
	return f.touchErr
}

func (f *dbmFakes) IsUse(r *http.Request) bool { return r.Method != http.MethodGet }

func (f *dbmFakes) Stop(context.Context, int64) error { return nil }

// endedBinding: an end call was sent for binding.
func (f *dbmFakes) endedBinding(binding string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, end := range f.ended {
		if end.binding == binding && end.subscription == dbmTestSubscription {
			return true
		}
	}
	return false
}

func (f *dbmFakes) endCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.ended)
}

// dbmFixture is the door with fakes, a stand-in for the screens and a fake
// instance on a Unix socket that answers raw bytes (so every shape of answer
// can be sent).
type dbmFixture struct {
	*doorFixture
	fakes   *dbmFakes
	manager http.Handler
	socket  string

	mu         sync.Mutex
	answer     func(*http.Request) string
	inward     http.Header
	inwardHost string
	reachedAPI int
	// lines: every request the instance received, its request line and
	// body as read off the socket (fix round 3, D1).
	lines []dbmInwardLine
}

// dbmInwardLine is one request as the fake instance read it.
type dbmInwardLine struct {
	method, target, body string
}

func newDBMFixture(t *testing.T) *dbmFixture {
	t.Helper()
	t.Setenv("CELIKPANEL_LISTEN", ":1923")
	base := newDoorFixture(t)
	f := &dbmFixture{doorFixture: base, fakes: &dbmFakes{}}
	s := &base.panel.dbManager
	s.seams = dbmSeams{target: f.fakes, registrar: f.fakes, ender: f.fakes, toucher: f.fakes, use: f.fakes, stopper: f.fakes}
	s.listener.started, s.listener.state, s.listener.names = true, dbmListenerListening, []string{doorHost, "192.0.2.10"}
	screens := dbManagerScreens
	dbManagerScreens = fstest.MapFS{
		"index.html":    {Data: []byte("<!doctype html><title>screens</title>")},
		"assets/app.js": {Data: []byte("void 0;")},
	}
	dir, err := os.MkdirTemp("", "dbm")
	if err != nil {
		t.Fatal(err)
	}
	f.socket = filepath.Join(dir, "i.sock")
	listener, err := net.Listen("unix", f.socket)
	if err != nil {
		t.Fatal(err)
	}
	f.answer = func(*http.Request) string {
		return dbmRaw("200 OK", "Content-Type: application/json\r\n", `{"ok":true}`)
	}
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go func(conn net.Conn) {
				defer conn.Close()
				_ = conn.SetDeadline(time.Now().Add(10 * time.Second))
				request, err := http.ReadRequest(bufio.NewReader(conn))
				if err != nil {
					return
				}
				body, _ := io.ReadAll(request.Body)
				f.mu.Lock()
				f.inward, f.inwardHost, f.reachedAPI = request.Header.Clone(), request.Host, f.reachedAPI+1
				f.lines = append(f.lines, dbmInwardLine{method: request.Method, target: request.RequestURI, body: string(body)})
				answer := f.answer
				f.mu.Unlock()
				_, _ = io.WriteString(conn, answer(request))
			}(conn)
		}
	}()
	socketFor := dbManagerHTTPSocket
	dbManagerHTTPSocket = func(subscription int64) string {
		if subscription == dbmTestSubscription {
			return f.socket
		}
		return filepath.Join(dir, "absent.sock")
	}
	t.Cleanup(func() {
		dbManagerScreens, dbManagerHTTPSocket = screens, socketFor
		_ = listener.Close()
		_ = os.RemoveAll(dir)
	})
	f.manager = base.panel.dbManagerHandler()
	return f
}

// dbmRaw is a raw HTTP/1.1 answer: status line, extra header lines, body.
func dbmRaw(status, headers, body string) string {
	return "HTTP/1.1 " + status + "\r\n" + headers + fmt.Sprintf("Content-Length: %d\r\n", len(body)) + "Connection: close\r\n\r\n" + body
}

func (f *dbmFixture) setAnswer(answer func(*http.Request) string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.answer = answer
}

func (f *dbmFixture) reached() (int, http.Header, string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.reachedAPI, f.inward, f.inwardHost
}

// mintDBM keeps a pass for user and a database (part B's mint route does
// this with the target function's values).
func (f *dbmFixture) mintDBM(t *testing.T, user int, database, databaseUser int64) string {
	t.Helper()
	pass, err := f.panel.dbManager.mintPass(dbmPass{
		sessionHash: dbToolsHash(f.tokens[user]), userID: user, host: doorHost, databaseID: database, databaseUserID: databaseUser,
	}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	return pass
}

type dbmCall struct {
	method  string
	host    string
	remote  string
	body    string
	cookies []*http.Cookie
	headers map[string]string
}

func (f *dbmFixture) request(path string, call dbmCall) *http.Request {
	if call.method == "" {
		call.method = http.MethodGet
	}
	if call.host == "" {
		call.host = doorHost + ":1925"
	}
	var body io.Reader
	if call.body != "" {
		body = strings.NewReader(call.body)
	}
	r := httptest.NewRequest(call.method, "https://"+call.host+path, body)
	r.RemoteAddr = doorClient
	if call.remote != "" {
		r.RemoteAddr = call.remote
	}
	for _, cookie := range call.cookies {
		r.AddCookie(cookie)
	}
	for name, value := range call.headers {
		r.Header.Set(name, value)
	}
	return r
}

func (f *dbmFixture) do(path string, call dbmCall) *httptest.ResponseRecorder {
	recorder := httptest.NewRecorder()
	f.manager.ServeHTTP(recorder, f.request(path, call))
	return recorder
}

// enter posts a pass as the panel's Open form does.
func (f *dbmFixture) enter(pass string, user int, cookies []*http.Cookie, headers map[string]string) *httptest.ResponseRecorder {
	if headers == nil {
		headers = map[string]string{}
		for name, value := range panelWindowNavigation {
			headers[name] = value
		}
		headers["Origin"] = "https://" + doorHost + ":1923"
	}
	headers["Content-Type"] = "application/x-www-form-urlencoded"
	all := append([]*http.Cookie{panelCookie(f.tokens[user])}, cookies...)
	return f.do(dbmEnterPath, dbmCall{method: http.MethodPost, body: "t=" + url.QueryEscape(pass), cookies: all, headers: headers})
}

func dbmStartCodeOf(t *testing.T, recorder *httptest.ResponseRecorder) string {
	t.Helper()
	location := recorder.Header().Get("Location")
	code, found := strings.CutPrefix(location, "/#s=")
	if recorder.Code != http.StatusSeeOther || !found || len(code) != 43 || recorder.Header().Get("X-CelikPanel-Door") != "1" {
		t.Fatalf("enter: %d (location of %d characters) %s", recorder.Code, len(location), dbmAnswerCode(recorder))
	}
	return code
}

func (f *dbmFixture) start(code string, user int, set *http.Cookie, remote string) *httptest.ResponseRecorder {
	cookies := []*http.Cookie{panelCookie(f.tokens[user])}
	if set != nil {
		cookies = append(cookies, set)
	}
	return f.do(dbmStartPath, dbmCall{method: http.MethodPost, remote: remote, cookies: cookies,
		headers: map[string]string{dbmStartHeader: code, "Sec-Fetch-Site": "same-origin", "Sec-Fetch-Mode": "cors", "Sec-Fetch-Dest": "empty"}})
}

// dbmWin is an open window as the screens hold it.
type dbmWin struct {
	user    int
	key     string
	set     *http.Cookie
	id      string
	binding string
}

// open is the whole way in: a pass, enter, the start exchange.
func (f *dbmFixture) open(t *testing.T, user int, database, databaseUser int64, set *http.Cookie) dbmWin {
	t.Helper()
	var cookies []*http.Cookie
	if set != nil {
		cookies = append(cookies, set)
	}
	entered := f.enter(f.mintDBM(t, user, database, databaseUser), user, cookies, nil)
	code := dbmStartCodeOf(t, entered)
	if fresh := cookieNamed(entered, dbmCookieName); fresh != nil {
		set = fresh
	}
	started := f.start(code, user, set, "")
	var answer dbmStateAnswer
	if started.Code != http.StatusOK || json.Unmarshal(started.Body.Bytes(), &answer) != nil || len(answer.Window) != 43 {
		t.Fatalf("start: %d %s", started.Code, dbmAnswerCode(started))
	}
	s := &f.panel.dbManager
	s.mu.Lock()
	id := s.keys[dbToolsHash(answer.Window)]
	binding := ""
	if window, ok := s.windows[id]; ok {
		binding = window.binding
	}
	s.mu.Unlock()
	if id == "" || binding == "" {
		t.Fatal("the started window is not kept")
	}
	return dbmWin{user: user, key: answer.Window, set: set, id: id, binding: binding}
}

func (w dbmWin) cookies(f *dbmFixture) []*http.Cookie {
	return []*http.Cookie{panelCookie(f.tokens[w.user]), w.set}
}

// fetch is a request of the window's own page (same-origin, its key).
func (f *dbmFixture) fetch(w dbmWin, method, path string, extra map[string]string) *httptest.ResponseRecorder {
	headers := map[string]string{dbmWindowHeader: w.key, "Sec-Fetch-Site": "same-origin", "Sec-Fetch-Mode": "cors", "Sec-Fetch-Dest": "empty"}
	if method != http.MethodGet {
		headers["Content-Type"] = "application/json"
		headers["X-CDM-Request"] = "1"
		headers["Origin"] = "https://" + doorHost + ":1925"
	}
	for name, value := range extra {
		if value == "" {
			delete(headers, name)
			continue
		}
		headers[name] = value
	}
	body := ""
	if method == http.MethodPost || method == http.MethodPut {
		body = "{}"
	}
	return f.do(path, dbmCall{method: method, body: body, cookies: w.cookies(f), headers: headers})
}

func (f *dbmFixture) live(id string) bool {
	s := &f.panel.dbManager
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.windows[id]
	return ok
}

// dbmAnswerCode is the door's code in an answer (JSON or page), or "".
func dbmAnswerCode(recorder *httptest.ResponseRecorder) string {
	var body dbmErrorBody
	if json.Unmarshal(recorder.Body.Bytes(), &body) == nil && body.Error.Code != "" {
		return string(body.Error.Code)
	}
	_, rest, found := strings.Cut(recorder.Body.String(), `data-dbm-code="`)
	if !found {
		return ""
	}
	code, _, _ := strings.Cut(rest, `"`)
	return code
}

func TestDBManagerOpensAWindowForEachRole(t *testing.T) {
	for _, user := range []int{doorAdminID, doorResellerID, doorCustomerID} {
		f := newDBMFixture(t)
		entered := f.enter(f.mintDBM(t, user, 5, 6), user, nil, nil)
		dbmStartCodeOf(t, entered)
		// The door's cookie: __Host- (Secure, Path=/, no Domain), HttpOnly,
		// SameSite=Strict, a browser-session cookie.
		set := cookieNamed(entered, dbmCookieName)
		if set == nil || !hostPrefixAccepted(set) || !set.HttpOnly || set.SameSite != http.SameSiteStrictMode ||
			!set.Expires.IsZero() || set.MaxAge != 0 {
			t.Fatalf("door cookie for %d = %+v", user, set != nil)
		}
		f.fakes.mu.Lock()
		registered := f.fakes.registered
		f.fakes.mu.Unlock()
		if len(registered) != 1 || registered[0].Origin != "https://"+doorHost+":1925" ||
			registered[0].ReturnLink != "https://"+doorHost+":1923/databases" || len(registered[0].Binding) != 43 ||
			registered[0].Target.Subscription != dbmTestSubscription || registered[0].UserID != user {
			t.Fatalf("registration for %d: %d", user, len(registered))
		}
		// The start exchange: once.
		code := dbmStartCodeOf(t, entered)
		if started := f.start(code, user, set, ""); started.Code != http.StatusOK || started.Header().Get("X-CelikPanel-Door") != "1" {
			t.Fatalf("start for %d: %d %s", user, started.Code, dbmAnswerCode(started))
		}
		if again := f.start(code, user, set, ""); again.Code != http.StatusGone {
			t.Fatalf("a start code used twice: %d", again.Code)
		}
		// The state object and the panel user's name.
		w := f.open(t, user, 7, 8, set)
		state := f.fetch(w, http.MethodGet, dbmStatePath, nil)
		var answer dbmStateAnswer
		if state.Code != http.StatusOK || json.Unmarshal(state.Body.Bytes(), &answer) != nil || answer.Window != "" ||
			answer.IdleSecondsLeft <= 0 || answer.LifeSecondsLeft <= 0 || !strings.HasPrefix(answer.PanelUser, "door-") {
			t.Fatalf("state for %d: %d %+v", user, state.Code, answer.IdleMinutes)
		}
		if state.Header().Get("X-CelikPanel-Door") != "1" || state.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("the state answer is not the door's or may be kept")
		}
		// A proxied answer: the instance's, never marked as the door's, with
		// the door's policy.
		got := f.fetch(w, http.MethodGet, "/api/v1/connections", nil)
		if got.Code != http.StatusOK || got.Body.String() != `{"ok":true}` || got.Header().Get("X-CelikPanel-Door") != "" ||
			got.Header().Get("Content-Security-Policy") != dbManagerContentSecurityPolicy {
			t.Fatalf("proxied for %d: %d %q", user, got.Code, got.Body.String())
		}
		// Back to the panel's Databases page at the port the Open came from.
		back := f.do(dbmBackPath, dbmCall{cookies: w.cookies(f)})
		if back.Code != http.StatusSeeOther || back.Header().Get("Location") != "https://"+doorHost+":1923/databases" {
			t.Fatalf("back: %d %q", back.Code, back.Header().Get("Location"))
		}
	}
}

// Enter: Origin absent, "null", or exactly the panel's own origin on one of
// its ports; a foreign origin, another scheme or the door's own origin is
// refused (and the pass is spent all the same).
func TestDBManagerEnterOrigins(t *testing.T) {
	f := newDBMFixture(t)
	navigate := func(origin string) map[string]string {
		headers := map[string]string{"Sec-Fetch-Site": "same-site", "Sec-Fetch-Mode": "navigate", "Sec-Fetch-Dest": "document"}
		if origin != "-" {
			headers["Origin"] = origin
		}
		return headers
	}
	accepted := []string{"-", "null"}
	for _, port := range panelFirewallPorts() {
		accepted = append(accepted, fmt.Sprintf("https://%s:%d", doorHost, port))
	}
	for i, origin := range accepted {
		if recorder := f.enter(f.mintDBM(t, doorAdminID, int64(100+i), 1), doorAdminID, nil, navigate(origin)); recorder.Code != http.StatusSeeOther {
			t.Fatalf("Origin %q: %d %s", origin, recorder.Code, dbmAnswerCode(recorder))
		}
	}
	for _, origin := range []string{"https://evil.example", "https://" + doorHost + ":1925", "http://" + doorHost + ":1923",
		"https://" + doorHost + ":1924", "https://" + doorHost, "https://other." + doorHost + ":1923"} {
		pass := f.mintDBM(t, doorAdminID, 200, 1)
		recorder := f.enter(pass, doorAdminID, nil, navigate(origin))
		if recorder.Code != http.StatusForbidden || dbmAnswerCode(recorder) != string(dbmCodeCrossSite) {
			t.Fatalf("Origin %q: %d %s", origin, recorder.Code, dbmAnswerCode(recorder))
		}
		if again := f.enter(pass, doorAdminID, nil, nil); again.Code != http.StatusForbidden || dbmAnswerCode(again) != string(dbmCodePass) {
			t.Fatalf("a pass refused for its origin was not spent: %d", again.Code)
		}
	}
	// Fetch metadata: another site, or not a top-level form navigation.
	for _, headers := range []map[string]string{
		{"Sec-Fetch-Site": "cross-site", "Sec-Fetch-Mode": "navigate", "Sec-Fetch-Dest": "document"},
		{"Sec-Fetch-Site": "same-site", "Sec-Fetch-Mode": "cors", "Sec-Fetch-Dest": "empty"},
		{"Sec-Fetch-Site": "same-site", "Sec-Fetch-Mode": "navigate", "Sec-Fetch-Dest": "iframe"},
	} {
		if recorder := f.enter(f.mintDBM(t, doorAdminID, 300, 1), doorAdminID, nil, headers); recorder.Code != http.StatusForbidden {
			t.Fatalf("fetch %v: %d", headers, recorder.Code)
		}
	}
	// Enter is a POST: a pass in an address is never read.
	if recorder := f.do(dbmEnterPath+"?t="+url.QueryEscape(f.mintDBM(t, doorAdminID, 400, 1)), dbmCall{cookies: []*http.Cookie{panelCookie(f.tokens[doorAdminID])}}); recorder.Code != http.StatusMethodNotAllowed {
		t.Fatalf("enter by GET: %d", recorder.Code)
	}
}

// A replayed pass is refused; a stale door cookie (another panel session's
// set) is replaced and every window of its set ends through the end seam.
func TestDBManagerStaleCookieAndReplayedPass(t *testing.T) {
	f := newDBMFixture(t)
	pass := f.mintDBM(t, doorAdminID, 5, 6)
	if recorder := f.enter(pass, doorAdminID, nil, nil); recorder.Code != http.StatusSeeOther {
		t.Fatalf("first enter: %d", recorder.Code)
	}
	ends := f.fakes.endCount()
	replay := f.enter(pass, doorAdminID, nil, nil)
	if replay.Code != http.StatusForbidden || dbmAnswerCode(replay) != string(dbmCodePass) || f.fakes.endCount() != ends {
		t.Fatalf("a replayed pass: %d %s", replay.Code, dbmAnswerCode(replay))
	}
	// A pass of one panel session is not redeemed with another's cookie.
	other := f.mintDBM(t, doorAdminID, 5, 6)
	if recorder := f.enter(other, doorAdmin2ID, nil, nil); recorder.Code != http.StatusForbidden {
		t.Fatalf("another session's pass: %d", recorder.Code)
	}

	old := f.open(t, doorAdminID, 9, 9, nil)
	// The person signed in again: a new panel session with the old cookie.
	token, err := f.panel.sessions.Create(context.Background(), doorAdminID)
	if err != nil {
		t.Fatal(err)
	}
	f.tokens[doorAdminID] = token
	entered := f.enter(f.mintDBM(t, doorAdminID, 10, 10), doorAdminID, []*http.Cookie{old.set}, nil)
	dbmStartCodeOf(t, entered)
	fresh := cookieNamed(entered, dbmCookieName)
	if fresh == nil || fresh.Value == old.set.Value {
		t.Fatal("a stale door cookie was kept")
	}
	if f.live(old.id) || !f.fakes.endedBinding(old.binding) {
		t.Fatal("the stale set's window did not end through the end seam")
	}
	// An unknown door cookie is replaced too.
	unknown := &http.Cookie{Name: dbmCookieName, Value: "x.unknown"}
	if replaced := cookieNamed(f.enter(f.mintDBM(t, doorAdminID, 11, 11), doorAdminID, []*http.Cookie{unknown}, nil), dbmCookieName); replaced == nil {
		t.Fatal("an unknown door cookie was kept")
	}
}

// The start code: accepted once, within 60 seconds, from the set and the
// address it was given to; a key needs the cookie and the address too.
func TestDBManagerStartCode(t *testing.T) {
	f := newDBMFixture(t)
	s := &f.panel.dbManager
	windowOf := func(code string) string {
		s.mu.Lock()
		defer s.mu.Unlock()
		return s.starts[dbToolsHash(code)].windowID
	}
	// Once.
	entered := f.enter(f.mintDBM(t, doorAdminID, 1, 1), doorAdminID, nil, nil)
	set := cookieNamed(entered, dbmCookieName)
	code := dbmStartCodeOf(t, entered)
	if first := f.start(code, doorAdminID, set, ""); first.Code != http.StatusOK {
		t.Fatalf("first start: %d", first.Code)
	}
	if again := f.start(code, doorAdminID, set, ""); again.Code != http.StatusGone || dbmAnswerCode(again) != string(dbmCodeOpenAgain) {
		t.Fatalf("a spent start code: %d", again.Code)
	}
	// Unknown.
	if unknown := f.start(strings.Repeat("A", 43), doorAdminID, set, ""); unknown.Code != http.StatusGone {
		t.Fatalf("an unknown start code: %d", unknown.Code)
	}
	// Late: the code is not accepted, and its window, never started, ends at
	// the door's timer (fix round 1: no request runs the sweep).
	code = dbmStartCodeOf(t, f.enter(f.mintDBM(t, doorAdminID, 2, 2), doorAdminID, []*http.Cookie{set}, nil))
	id := windowOf(code)
	s.mu.Lock()
	s.starts[dbToolsHash(code)] = dbmStart{windowID: id, expires: time.Now().Add(-time.Second)}
	s.mu.Unlock()
	if late := f.start(code, doorAdminID, set, ""); late.Code != http.StatusGone || dbmAnswerCode(late) != string(dbmCodeOpenAgain) {
		t.Fatalf("a late start code: %d", late.Code)
	}
	dbmSendEnds(s, s.locked(func() []dbmEnd { return s.sweepLocked(time.Now()) }))
	if f.live(id) {
		t.Fatal("the window of a late start code lives after the sweep")
	}
	// From another set, and from another address: refused, and the window
	// it would have started ends.
	for name, try := range map[string]func(string) *httptest.ResponseRecorder{
		"another set": func(code string) *httptest.ResponseRecorder {
			return f.start(code, doorAdminID, &http.Cookie{Name: dbmCookieName, Value: "x.another"}, "")
		},
		"another address": func(code string) *httptest.ResponseRecorder {
			return f.start(code, doorAdminID, set, "198.51.100.7:40000")
		},
		"no door cookie": func(code string) *httptest.ResponseRecorder { return f.start(code, doorAdminID, nil, "") },
	} {
		code := dbmStartCodeOf(t, f.enter(f.mintDBM(t, doorAdminID, 3, 3), doorAdminID, []*http.Cookie{set}, nil))
		id := windowOf(code)
		answer := try(code)
		if answer.Code != http.StatusForbidden || f.live(id) {
			t.Fatalf("%s: %d live=%v", name, answer.Code, f.live(id))
		}
		if retry := f.start(code, doorAdminID, set, ""); retry.Code != http.StatusGone {
			t.Fatalf("%s: the code still works: %d", name, retry.Code)
		}
	}
	// A key without the door cookie, or from another address: refused, and
	// (only the window's page holds a key) the window ends.
	w := f.open(t, doorAdminID, 4, 4, set)
	request := f.do(dbmStatePath, dbmCall{cookies: []*http.Cookie{panelCookie(f.tokens[doorAdminID])},
		headers: map[string]string{dbmWindowHeader: w.key, "Sec-Fetch-Site": "same-origin"}})
	if request.Code != http.StatusUnauthorized || f.live(w.id) {
		t.Fatalf("a key without the cookie: %d live=%v", request.Code, f.live(w.id))
	}
	w = f.open(t, doorAdminID, 5, 5, set)
	moved := f.do(dbmStatePath, dbmCall{remote: "198.51.100.7:40000", cookies: w.cookies(f),
		headers: map[string]string{dbmWindowHeader: w.key, "Sec-Fetch-Site": "same-origin"}})
	if moved.Code != http.StatusForbidden || dbmAnswerCode(moved) != string(dbmCodeAddress) || f.live(w.id) {
		t.Fatalf("a key from another address: %d live=%v", moved.Code, f.live(w.id))
	}
	// The window's own page learns why from its address; another address
	// learns nothing.
	if why := f.fetch(w, http.MethodGet, dbmStatePath, nil); why.Code != http.StatusGone || dbmAnswerCode(why) != string(dbmCodeAddress) {
		t.Fatalf("the cause for the window's own page: %d %s", why.Code, dbmAnswerCode(why))
	}
}

// The same database as the same user replaces its window; a sixth window of
// a panel session ends its oldest.
func TestDBManagerWindowReplacedAndSixth(t *testing.T) {
	f := newDBMFixture(t)
	first := f.open(t, doorAdminID, 5, 6, nil)
	second := f.open(t, doorAdminID, 5, 6, first.set)
	if f.live(first.id) || !f.live(second.id) || !f.fakes.endedBinding(first.binding) {
		t.Fatal("the same database as the same user did not replace its window")
	}
	old := f.fetch(first, http.MethodGet, "/api/v1/connections", nil)
	if old.Code != http.StatusGone || dbmAnswerCode(old) != string(dbmCodeReplaced) {
		t.Fatalf("the replaced window: %d %s", old.Code, dbmAnswerCode(old))
	}
	if reached, _, _ := f.reached(); reached != 0 {
		t.Fatal("the replaced window reached an instance")
	}
	// The same database as another database user is a second window.
	other := f.open(t, doorAdminID, 5, 7, first.set)
	if !f.live(second.id) || !f.live(other.id) {
		t.Fatal("another database user replaced a window")
	}
	windows := []dbmWin{second, other}
	for database := int64(20); len(windows) < 5; database++ {
		windows = append(windows, f.open(t, doorAdminID, database, 1, first.set))
	}
	sixth := f.open(t, doorAdminID, 99, 1, first.set)
	if f.live(second.id) || !f.live(sixth.id) || !f.fakes.endedBinding(second.binding) {
		t.Fatal("a sixth window did not end the oldest")
	}
	if gone := f.fetch(second, http.MethodGet, dbmStatePath, nil); gone.Code != http.StatusGone || dbmAnswerCode(gone) != string(dbmCodeOldest) {
		t.Fatalf("the oldest window: %d %s", gone.Code, dbmAnswerCode(gone))
	}
	for _, w := range windows[1:] {
		if !f.live(w.id) {
			t.Fatal("a window other than the oldest ended")
		}
	}
}

// dbmOverRecorder notes whether the window still lived when the answer's
// status was written.
type dbmOverRecorder struct {
	*httptest.ResponseRecorder
	alive   func() bool
	checked bool
	liveAt  bool
}

func (w *dbmOverRecorder) WriteHeader(code int) {
	if !w.checked && code >= 200 {
		w.checked, w.liveAt = true, w.alive()
	}
	w.ResponseRecorder.WriteHeader(code)
}

func (w *dbmOverRecorder) Write(body []byte) (int, error) {
	if !w.checked {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseRecorder.Write(body)
}

// The one rule (design B.3 as amended on 10 December 2026): every answer the
// door writes is marked; 429, or 503 with Retry-After, lets the window live;
// every other error status for a request of the window's own page is
// written only after its window ended. A request that is not the window's
// page's (no key, an unknown key, another site, a service worker) ends
// nothing. One row per answer of the design's table.
func TestDBManagerOverRule(t *testing.T) {
	type row struct {
		name   string
		code   dbmCode
		status int
		// names: the request is the window's own page's (it carries the key).
		names   bool
		prepare func(t *testing.T, f *dbmFixture, w dbmWin) *http.Request
	}
	page := func(w dbmWin, f *dbmFixture, method, path string, extra map[string]string) *http.Request {
		headers := map[string]string{dbmWindowHeader: w.key, "Sec-Fetch-Site": "same-origin", "Sec-Fetch-Mode": "cors", "Sec-Fetch-Dest": "empty"}
		if method != http.MethodGet {
			headers["Content-Type"], headers["X-CDM-Request"], headers["Origin"] = "application/json", "1", "https://"+doorHost+":1925"
		}
		for name, value := range extra {
			if value == "" {
				delete(headers, name)
			} else {
				headers[name] = value
			}
		}
		body := ""
		if method == http.MethodPost || method == http.MethodPut {
			body = "{}"
		}
		return f.request(path, dbmCall{method: method, body: body, cookies: w.cookies(f), headers: headers})
	}
	rows := []row{
		// Passing.
		{"instance does not answer", dbmCodeNotAnswering, 503, true, func(t *testing.T, f *dbmFixture, w dbmWin) *http.Request {
			_ = os.Remove(f.socket)
			return page(w, f, http.MethodGet, "/api/v1/connections", nil)
		}},
		{"instance answer refused", dbmCodeBadAnswer, 503, true, func(t *testing.T, f *dbmFixture, w dbmWin) *http.Request {
			f.setAnswer(func(*http.Request) string { return dbmRaw("200 OK", "Content-Type: text/html\r\n", "<p>") })
			return page(w, f, http.MethodGet, "/api/v1/connections", nil)
		}},
		{"too many in flight", dbmCodeTooMany, 429, true, func(t *testing.T, f *dbmFixture, w dbmWin) *http.Request {
			f.panel.dbManager.mu.Lock()
			f.panel.dbManager.windows[w.id].inFlight = dbmInFlightPerWindow
			f.panel.dbManager.mu.Unlock()
			return page(w, f, http.MethodGet, "/api/v1/connections", nil)
		}},
		{"activity too often", dbmCodeTooMany, 429, true, func(t *testing.T, f *dbmFixture, w dbmWin) *http.Request {
			for i := 0; i < 10; i++ {
				recorder := httptest.NewRecorder()
				f.manager.ServeHTTP(recorder, page(w, f, http.MethodPost, dbmActivityPath, nil))
				if recorder.Code != http.StatusOK {
					t.Fatalf("activity %d: %d", i, recorder.Code)
				}
			}
			return page(w, f, http.MethodPost, dbmActivityPath, nil)
		}},
		{"touch not built", dbmCodeNotAvailable, 503, true, func(t *testing.T, f *dbmFixture, w dbmWin) *http.Request {
			f.panel.dbManager.seams.toucher = nil
			return page(w, f, http.MethodPost, dbmActivityPath, nil)
		}},
		{"door fault", dbmCodeDoorFault, 503, false, func(t *testing.T, f *dbmFixture, w dbmWin) *http.Request {
			f.fakes.targetPanic = true
			return f.request(dbmEnterPath, dbmCall{method: http.MethodPost, body: "t=" + url.QueryEscape(f.mintDBM(t, doorAdminID, 77, 1)),
				cookies: []*http.Cookie{panelCookie(f.tokens[doorAdminID])}, headers: map[string]string{"Content-Type": "application/x-www-form-urlencoded"}})
		}},
		{"enter, too often from one address", dbmCodeTooMany, 429, false, func(t *testing.T, f *dbmFixture, w dbmWin) *http.Request {
			enter, _, _ := f.panel.dbManager.limiters()
			for enter.allow(dbToolsClientKey(doorClient)) {
			}
			return f.request(dbmEnterPath, dbmCall{method: http.MethodPost})
		}},
		// Over, for the window the page names: ended before the answer.
		{"api method", dbmCodeMethod, 405, true, func(t *testing.T, f *dbmFixture, w dbmWin) *http.Request {
			return page(w, f, http.MethodPatch, "/api/v1/connections", nil)
		}},
		{"api upgrade", dbmCodeUpgrade, 400, true, func(t *testing.T, f *dbmFixture, w dbmWin) *http.Request {
			return page(w, f, http.MethodGet, "/api/v1/connections", map[string]string{"Upgrade": "websocket", "Connection": "Upgrade"})
		}},
		{"api presence", dbmCodePresence, 404, true, func(t *testing.T, f *dbmFixture, w dbmWin) *http.Request {
			return page(w, f, http.MethodPost, dbmPresencePath, nil)
		}},
		{"api not v1", dbmCodeNotFound, 404, true, func(t *testing.T, f *dbmFixture, w dbmWin) *http.Request {
			return page(w, f, http.MethodGet, "/api/v2/connections", nil)
		}},
		{"door path unknown", dbmCodeNotFound, 404, true, func(t *testing.T, f *dbmFixture, w dbmWin) *http.Request {
			return page(w, f, http.MethodGet, "/.celikpanel/unknown", nil)
		}},
		{"activity method", dbmCodeMethod, 405, true, func(t *testing.T, f *dbmFixture, w dbmWin) *http.Request {
			return page(w, f, http.MethodGet, dbmActivityPath, nil)
		}},
		{"state method", dbmCodeMethod, 405, true, func(t *testing.T, f *dbmFixture, w dbmWin) *http.Request {
			return page(w, f, http.MethodPost, dbmStatePath, nil)
		}},
		{"no door cookie", dbmCodeOpenAgain, 401, true, func(t *testing.T, f *dbmFixture, w dbmWin) *http.Request {
			r := page(w, f, http.MethodGet, dbmStatePath, nil)
			r.Header.Del("Cookie")
			r.AddCookie(panelCookie(f.tokens[w.user]))
			return r
		}},
		{"another set's cookie", dbmCodeOtherSignin, 403, true, func(t *testing.T, f *dbmFixture, w dbmWin) *http.Request {
			r := page(w, f, http.MethodGet, dbmStatePath, nil)
			r.Header.Del("Cookie")
			r.AddCookie(panelCookie(f.tokens[w.user]))
			r.AddCookie(&http.Cookie{Name: dbmCookieName, Value: "x.another"})
			return r
		}},
		{"another host name", dbmCodeOpenAgain, 421, true, func(t *testing.T, f *dbmFixture, w dbmWin) *http.Request {
			r := page(w, f, http.MethodGet, dbmStatePath, nil)
			r.Host = "192.0.2.10:1925"
			return r
		}},
		{"another address", dbmCodeAddress, 403, true, func(t *testing.T, f *dbmFixture, w dbmWin) *http.Request {
			r := page(w, f, http.MethodGet, dbmStatePath, nil)
			r.RemoteAddr = "198.51.100.7:40000"
			return r
		}},
		{"no panel cookie", dbmCodeNoPanelCookie, 401, true, func(t *testing.T, f *dbmFixture, w dbmWin) *http.Request {
			r := page(w, f, http.MethodGet, dbmStatePath, nil)
			r.Header.Del("Cookie")
			r.AddCookie(w.set)
			return r
		}},
		{"another panel session", dbmCodeOtherSignin, 403, true, func(t *testing.T, f *dbmFixture, w dbmWin) *http.Request {
			r := page(w, f, http.MethodGet, dbmStatePath, nil)
			r.Header.Del("Cookie")
			r.AddCookie(panelCookie(f.tokens[doorAdmin2ID]))
			r.AddCookie(w.set)
			return r
		}},
		{"panel session signed out", dbmCodeSignedOut, 401, true, func(t *testing.T, f *dbmFixture, w dbmWin) *http.Request {
			if err := f.panel.sessions.Delete(context.Background(), f.tokens[w.user]); err != nil {
				t.Fatal(err)
			}
			return page(w, f, http.MethodGet, dbmStatePath, nil)
		}},
		{"window idle", dbmCodeIdle, 401, true, func(t *testing.T, f *dbmFixture, w dbmWin) *http.Request {
			f.panel.dbManager.mu.Lock()
			f.panel.dbManager.windows[w.id].lastUse = time.Now().Add(-5 * time.Hour)
			f.panel.dbManager.mu.Unlock()
			return page(w, f, http.MethodGet, dbmStatePath, nil)
		}},
		{"window life", dbmCodeSignedOut, 401, true, func(t *testing.T, f *dbmFixture, w dbmWin) *http.Request {
			f.panel.dbManager.mu.Lock()
			f.panel.dbManager.windows[w.id].expires = time.Now().Add(-time.Second)
			f.panel.dbManager.mu.Unlock()
			return page(w, f, http.MethodGet, dbmStatePath, nil)
		}},
		{"body too large", dbmCodeTooLarge, 413, true, func(t *testing.T, f *dbmFixture, w dbmWin) *http.Request {
			r := page(w, f, http.MethodPost, "/api/v1/connections", nil)
			r.ContentLength = dbmBodyMax + 1
			return r
		}},
		{"body of unknown length", dbmCodeTooLarge, 413, true, func(t *testing.T, f *dbmFixture, w dbmWin) *http.Request {
			r := page(w, f, http.MethodPost, "/api/v1/connections", nil)
			r.ContentLength = -1
			return r
		}},
		{"end route method", dbmCodeMethod, 405, true, func(t *testing.T, f *dbmFixture, w dbmWin) *http.Request {
			return page(w, f, http.MethodGet, dbmEndPath, nil)
		}},
		// Part C (11 December 2026).
		{"a window the sweep could not check", dbmCodeCheckUnavailable, 503, true, func(t *testing.T, f *dbmFixture, w dbmWin) *http.Request {
			f.panel.dbManager.mu.Lock()
			f.panel.dbManager.windows[w.id].held = true
			f.panel.dbManager.mu.Unlock()
			return page(w, f, http.MethodGet, "/api/v1/connections", nil)
		}},
		{"the tool holds no sign-in for it", dbmCodeOpenAgain, 401, true, func(t *testing.T, f *dbmFixture, w dbmWin) *http.Request {
			installDBMFakeAgent(t)
			f.setAnswer(func(*http.Request) string {
				return dbmRaw("401 Unauthorized", "Content-Type: application/json\r\n", `{"error":{"code":"sign_in_required"}}`)
			})
			return page(w, f, http.MethodGet, "/api/v1/connections", nil)
		}},
		// Fix round 1 (decision 7): the second dial failure in a row ends the
		// window; the first stays passing (the row "instance does not answer").
		// Fix round 2: the state is reached by a real failing request first.
		{"instance not reachable twice in a row", dbmCodeNotReachable, 410, true, func(t *testing.T, f *dbmFixture, w dbmWin) *http.Request {
			_ = os.Remove(f.socket)
			first := httptest.NewRecorder()
			f.manager.ServeHTTP(first, page(w, f, http.MethodGet, "/api/v1/connections", nil))
			if first.Code != http.StatusServiceUnavailable || dbmAnswerCode(first) != string(dbmCodeNotAnswering) || !f.live(w.id) {
				t.Fatalf("the first failed dial: %d %s", first.Code, dbmAnswerCode(first))
			}
			return page(w, f, http.MethodGet, "/api/v1/connections", nil)
		}},
		{"touch: control socket not reachable twice in a row", dbmCodeNotReachable, 410, true, func(t *testing.T, f *dbmFixture, w dbmWin) *http.Request {
			f.fakes.touchErr = &dbmControlError{dbmControlNotConnected}
			first := httptest.NewRecorder()
			f.manager.ServeHTTP(first, page(w, f, http.MethodPost, dbmActivityPath, nil))
			if first.Code != http.StatusOK || !f.live(w.id) {
				t.Fatalf("the first failed touch: %d %s", first.Code, dbmAnswerCode(first))
			}
			return page(w, f, http.MethodPost, dbmActivityPath, nil)
		}},
		// Fix round 2 (minor 6): an unclean path ends the named window only for
		// a request of its own page; from another site it ends nothing.
		{"unclean path, same-origin", dbmCodeNotFound, 404, true, func(t *testing.T, f *dbmFixture, w dbmWin) *http.Request {
			return page(w, f, http.MethodGet, "/api/v1//connections", nil)
		}},
		{"unclean path, cross-site", dbmCodeCrossSite, 403, false, func(t *testing.T, f *dbmFixture, w dbmWin) *http.Request {
			return page(w, f, http.MethodGet, "/api/v1//connections", map[string]string{"Sec-Fetch-Site": "cross-site"})
		}},
		// Decision 5: a cross-site request for an unknown door path or an API
		// that is not v1 ends nothing.
		{"cross-site unknown door path", dbmCodeCrossSite, 403, false, func(t *testing.T, f *dbmFixture, w dbmWin) *http.Request {
			return page(w, f, http.MethodGet, "/.celikpanel/unknown", map[string]string{"Sec-Fetch-Site": "cross-site"})
		}},
		{"cross-site api not v1", dbmCodeCrossSite, 403, false, func(t *testing.T, f *dbmFixture, w dbmWin) *http.Request {
			return page(w, f, http.MethodGet, "/api/v2/connections", map[string]string{"Sec-Fetch-Site": "cross-site"})
		}},
		{"an unknown key over the address limit", dbmCodeTooMany, 429, false, func(t *testing.T, f *dbmFixture, w dbmWin) *http.Request {
			_, anon, _ := f.panel.dbManager.limiters()
			for anon.allow(dbToolsClientKey(doorClient)) {
			}
			return page(w, f, http.MethodGet, "/api/v1/connections", map[string]string{dbmWindowHeader: strings.Repeat("B", 43)})
		}},
		{"an instance's own 401", "not_open", 401, true, func(t *testing.T, f *dbmFixture, w dbmWin) *http.Request {
			// Not sign_in_required: the tool's answer passes as it is (it is
			// not the door's and ends nothing; the screens do not follow it).
			f.setAnswer(func(*http.Request) string {
				return dbmRaw("401 Unauthorized", "Content-Type: application/json\r\n", `{"error":{"code":"not_open"}}`)
			})
			return page(w, f, http.MethodGet, "/api/v1/connections", nil)
		}},
		{"touch: the tool holds no sign-in", dbmCodeOpenAgain, 401, true, func(t *testing.T, f *dbmFixture, w dbmWin) *http.Request {
			installDBMFakeAgent(t)
			f.fakes.touchErr = errDBMSignInGone
			return page(w, f, http.MethodPost, dbmActivityPath, nil)
		}},
		{"ended while its touch ran", dbmCodeIdle, 410, true, func(t *testing.T, f *dbmFixture, w dbmWin) *http.Request {
			f.panel.dbManager.seams.toucher = dbmTouchFunc(func() { f.panel.dbManager.endWindow(w.id, dbmCodeIdle, 30) })
			return page(w, f, http.MethodPost, dbmActivityPath, nil)
		}},
		{"enter while a stop of the instance is owed", dbmCodeStopPending, 409, false, func(t *testing.T, f *dbmFixture, w dbmWin) *http.Request {
			f.panel.dbManager.mu.Lock()
			f.panel.dbManager.subLocked(dbmTestSubscription).stop = &dbmStopMark{kind: dbmStopSafety}
			f.panel.dbManager.mu.Unlock()
			return f.request(dbmEnterPath, dbmCall{method: http.MethodPost, body: "t=" + url.QueryEscape(f.mintDBM(t, w.user, 58, 1)),
				cookies: w.cookies(f), headers: map[string]string{"Content-Type": "application/x-www-form-urlencoded"}})
		}},
		// Not the window's page: nothing ends, whatever the status.
		{"another site", dbmCodeCrossSite, 403, false, func(t *testing.T, f *dbmFixture, w dbmWin) *http.Request {
			return page(w, f, http.MethodGet, "/api/v1/connections", map[string]string{"Sec-Fetch-Site": "cross-site"})
		}},
		{"another origin of this site", dbmCodeCrossSite, 403, false, func(t *testing.T, f *dbmFixture, w dbmWin) *http.Request {
			return page(w, f, http.MethodPost, dbmEndPath, map[string]string{"Sec-Fetch-Site": "same-site"})
		}},
		{"a service worker", dbmCodeServiceWorker, 403, false, func(t *testing.T, f *dbmFixture, w dbmWin) *http.Request {
			return page(w, f, http.MethodGet, "/api/v1/connections", map[string]string{"Service-Worker": "script"})
		}},
		{"no key", dbmCodeOpenAgain, 401, false, func(t *testing.T, f *dbmFixture, w dbmWin) *http.Request {
			return page(w, f, http.MethodGet, "/api/v1/connections", map[string]string{dbmWindowHeader: ""})
		}},
		{"an unknown key", dbmCodeOpenAgain, 410, false, func(t *testing.T, f *dbmFixture, w dbmWin) *http.Request {
			return page(w, f, http.MethodGet, "/api/v1/connections", map[string]string{dbmWindowHeader: strings.Repeat("B", 43)})
		}},
		{"a spent start code", dbmCodeOpenAgain, 410, false, func(t *testing.T, f *dbmFixture, w dbmWin) *http.Request {
			return f.request(dbmStartPath, dbmCall{method: http.MethodPost, cookies: w.cookies(f),
				headers: map[string]string{dbmStartHeader: strings.Repeat("C", 43), "Sec-Fetch-Site": "same-origin"}})
		}},
		{"a pass refused at enter", dbmCodePass, 403, false, func(t *testing.T, f *dbmFixture, w dbmWin) *http.Request {
			return f.request(dbmEnterPath, dbmCall{method: http.MethodPost, body: "t=unknown",
				cookies: w.cookies(f), headers: map[string]string{"Content-Type": "application/x-www-form-urlencoded"}})
		}},
		{"enter refused by the target check", dbmCodeEnterRefused, 409, false, func(t *testing.T, f *dbmFixture, w dbmWin) *http.Request {
			f.fakes.targetErr = &dbmSeamRefusal{Code: "DBM_DATABASE_GONE"}
			return f.request(dbmEnterPath, dbmCall{method: http.MethodPost, body: "t=" + url.QueryEscape(f.mintDBM(t, w.user, 55, 1)),
				cookies: w.cookies(f), headers: map[string]string{"Content-Type": "application/x-www-form-urlencoded"}})
		}},
		{"enter, registration not built", dbmCodeNotAvailable, 503, false, func(t *testing.T, f *dbmFixture, w dbmWin) *http.Request {
			f.panel.dbManager.seams.registrar = nil
			return f.request(dbmEnterPath, dbmCall{method: http.MethodPost, body: "t=" + url.QueryEscape(f.mintDBM(t, w.user, 56, 1)),
				cookies: w.cookies(f), headers: map[string]string{"Content-Type": "application/x-www-form-urlencoded"}})
		}},
	}
	// Part B (11 December 2026): every refusal of an Open at enter answers its
	// own code and page and is over for that page; a result that is not known
	// is passing (Retry-After) or, for a start the Agent read as failed, over.
	// An enter request is not a window's page, so the open window lives on.
	enterWith := func(name string, code dbmCode, status int, err error) row {
		return row{"enter, " + name, code, status, false, func(t *testing.T, f *dbmFixture, w dbmWin) *http.Request {
			f.fakes.registerErr = err
			return f.request(dbmEnterPath, dbmCall{method: http.MethodPost, body: "t=" + url.QueryEscape(f.mintDBM(t, w.user, 57, 1)),
				cookies: w.cookies(f), headers: map[string]string{"Content-Type": "application/x-www-form-urlencoded"}})
		}}
	}
	for _, code := range []dbmCode{
		dbmCodeSuspendedSub, dbmCodeNoPassword, dbmCodeNotLocal, dbmCodeEngineDown, dbmCodeEngineSocket, dbmCodeLifeTooShort,
		dbmCodePasswordRefused, dbmCodePrivilegedUser, dbmCodeNoPasswordCheck, dbmCodeDatabaseNotListed, dbmCodeTooManyConnections,
		dbmCodeCapOwn, dbmCodeCapAll, dbmCodePanelToolDisagree, dbmCodeInternal, dbmCodeEngineUnreachable, dbmCodeSignInSlow,
		dbmCodeSignInFailed, dbmCodeEndedWhileOpening, dbmCodeDidNotStart, dbmCodeControlRefused, dbmCodeOpenAgain,
	} {
		rows = append(rows, enterWith("refused "+string(code), code, 409, &dbmSeamRefusal{Code: string(code)}))
	}
	rows = append(rows,
		enterWith("not the caller's", dbmCodeNotYours, 403, &dbmSeamRefusal{Code: string(dbmCodeNotYours), Status: http.StatusForbidden}),
		enterWith("start unknown before sending", dbmCodeStartUnknown, 503, &dbmSeamRefusal{Code: string(dbmCodeStartUnknown), Status: http.StatusServiceUnavailable}),
		enterWith("start unknown after sending", dbmCodeStartUnknown, 503, &dbmUnknownResult{Code: string(dbmCodeStartUnknown)}),
		enterWith("registration answer unreadable", dbmCodeBadAnswer, 503, &dbmUnknownResult{Code: string(dbmCodeBadAnswer)}),
		enterWith("start failed after sending", dbmCodeDidNotStart, 409, &dbmUnknownResult{Code: string(dbmCodeDidNotStart)}),
	)
	// The amendments of 14 December 2026: every hold says whether its request
	// was passed on ("1" for these rows, "0" for every other hold); no other
	// answer carries the header.
	sentHolds := map[string]bool{
		"instance answer refused":               true,
		"enter, start unknown after sending":    true,
		"enter, registration answer unreadable": true,
	}
	for _, x := range rows {
		t.Run(x.name, func(t *testing.T) {
			f := newDBMFixture(t)
			w := f.open(t, doorAdminID, 5, 6, nil)
			request := x.prepare(t, f, w)
			recorder := &dbmOverRecorder{ResponseRecorder: httptest.NewRecorder(), alive: func() bool { return f.live(w.id) }}
			f.manager.ServeHTTP(recorder, request)
			if recorder.Code != x.status || dbmAnswerCode(recorder.ResponseRecorder) != string(x.code) {
				t.Fatalf("answer %d %s, want %d %s", recorder.Code, dbmAnswerCode(recorder.ResponseRecorder), x.status, x.code)
			}
			sent := recorder.Header().Values(dbmDoorSentHeader)
			if x.code == "not_open" {
				// The instance's own answer: never marked, ends nothing.
				if recorder.Header().Get("X-CelikPanel-Door") != "" || !f.live(w.id) || len(sent) != 0 {
					t.Fatal("an instance's answer was marked as the door's, or ended its window")
				}
				return
			}
			if recorder.Header().Get("X-CelikPanel-Door") != "1" {
				t.Fatal("the door's answer is not marked")
			}
			passing := dbmStatusPassing(recorder.Code, recorder.Header().Get("Retry-After"))
			if _, listed := dbmCodePassing[x.code]; listed != passing {
				t.Fatalf("code %s listed as passing=%v, answered passing=%v", x.code, listed, passing)
			}
			wantSent := []string(nil)
			if passing {
				wantSent = []string{"0"}
				if sentHolds[x.name] {
					wantSent = []string{"1"}
				}
			}
			if len(sent) != len(wantSent) || (len(sent) == 1 && sent[0] != wantSent[0]) {
				t.Fatalf("%s = %q, want %q", dbmDoorSentHeader, sent, wantSent)
			}
			switch {
			case passing || !x.names:
				if !f.live(w.id) {
					t.Fatal("the window ended")
				}
			case recorder.liveAt:
				t.Fatal("the answer was written while its window lived")
			case f.live(w.id):
				t.Fatal("the window lives after an answer that means over")
			}
		})
	}
	// Every code the door can send is on one side of the rule.
	for code := range dbmWords {
		if status, passing := dbmCodePassing[code]; passing && status != 429 && status != 503 {
			t.Fatalf("passing code %s with status %d", code, status)
		}
	}
}

// Another site, or another origin of this site, can neither end, start nor
// act on a window.
func TestDBManagerCrossSiteCannotEndStartOrAct(t *testing.T) {
	f := newDBMFixture(t)
	w := f.open(t, doorAdminID, 5, 6, nil)
	for _, site := range []string{"cross-site", "same-site", "none"} {
		if got := f.fetch(w, http.MethodPost, dbmEndPath, map[string]string{"Sec-Fetch-Site": site}); got.Code != http.StatusForbidden || !f.live(w.id) {
			t.Fatalf("%s end: %d live=%v", site, got.Code, f.live(w.id))
		}
		beacon := f.do(dbmEndPath, dbmCall{method: http.MethodPost, body: "k=" + url.QueryEscape(w.key), cookies: w.cookies(f),
			headers: map[string]string{"Content-Type": "application/x-www-form-urlencoded", "Sec-Fetch-Site": site}})
		if beacon.Code != http.StatusForbidden || !f.live(w.id) {
			t.Fatalf("%s beacon: %d", site, beacon.Code)
		}
		if got := f.fetch(w, http.MethodPost, "/api/v1/queries", map[string]string{"Sec-Fetch-Site": site}); got.Code != http.StatusForbidden || !f.live(w.id) {
			t.Fatalf("%s act: %d", site, got.Code)
		}
		if got := f.fetch(w, http.MethodPost, dbmActivityPath, map[string]string{"Sec-Fetch-Site": site}); got.Code != http.StatusForbidden {
			t.Fatalf("%s activity: %d", site, got.Code)
		}
	}
	if reached, _, _ := f.reached(); reached != 0 {
		t.Fatal("a request from another site reached the instance")
	}
	// Start: a code tried from another site stays usable by the window's page.
	entered := f.enter(f.mintDBM(t, doorAdminID, 7, 7), doorAdminID, []*http.Cookie{w.set}, nil)
	code := dbmStartCodeOf(t, entered)
	cross := f.do(dbmStartPath, dbmCall{method: http.MethodPost, cookies: w.cookies(f),
		headers: map[string]string{dbmStartHeader: code, "Sec-Fetch-Site": "cross-site"}})
	if cross.Code != http.StatusForbidden {
		t.Fatalf("a cross-site start: %d", cross.Code)
	}
	if own := f.start(code, doorAdminID, w.set, ""); own.Code != http.StatusOK {
		t.Fatalf("the page's own start after a cross-site try: %d", own.Code)
	}
}

// /end: by header and by the beacon's form body; 204, marked; the window and
// its instance session end.
func TestDBManagerEndByHeaderAndBeacon(t *testing.T) {
	f := newDBMFixture(t)
	w := f.open(t, doorAdminID, 5, 6, nil)
	ended := f.fetch(w, http.MethodPost, dbmEndPath, map[string]string{"Content-Type": ""})
	if ended.Code != http.StatusNoContent || ended.Header().Get("X-CelikPanel-Door") != "1" || f.live(w.id) || !f.fakes.endedBinding(w.binding) {
		t.Fatalf("end by header: %d live=%v", ended.Code, f.live(w.id))
	}
	w = f.open(t, doorAdminID, 8, 9, w.set)
	beacon := f.do(dbmEndPath, dbmCall{method: http.MethodPost, body: "k=" + url.QueryEscape(w.key), cookies: w.cookies(f),
		headers: map[string]string{"Content-Type": "application/x-www-form-urlencoded"}})
	if beacon.Code != http.StatusNoContent || f.live(w.id) || !f.fakes.endedBinding(w.binding) {
		t.Fatalf("end by beacon: %d live=%v", beacon.Code, f.live(w.id))
	}
	// Fix round 1 (decision 5): the key alone, or the key with another
	// set's cookie, ends nothing (the same 204).
	w = f.open(t, doorAdminID, 10, 11, w.set)
	ends := f.fakes.endCount()
	for name, cookies := range map[string][]*http.Cookie{
		"no door cookie":    {panelCookie(f.tokens[doorAdminID])},
		"another set's one": {panelCookie(f.tokens[doorAdminID]), {Name: dbmCookieName, Value: "x.another"}},
	} {
		got := f.do(dbmEndPath, dbmCall{method: http.MethodPost, body: "k=" + url.QueryEscape(w.key), cookies: cookies,
			headers: map[string]string{"Content-Type": "application/x-www-form-urlencoded"}})
		if got.Code != http.StatusNoContent || !f.live(w.id) || f.fakes.endCount() != ends {
			t.Fatalf("%s: %d live=%v", name, got.Code, f.live(w.id))
		}
	}
	// An unknown key: the same 204, nothing ends.
	if unknown := f.do(dbmEndPath, dbmCall{method: http.MethodPost, headers: map[string]string{dbmWindowHeader: strings.Repeat("D", 43)}}); unknown.Code != http.StatusNoContent || f.fakes.endCount() != ends {
		t.Fatalf("end with an unknown key: %d", unknown.Code)
	}
}

// B.4: only the allowlist reaches the instance, with exactly one binding and
// the registered origin's host.
func TestDBManagerRequestHeaders(t *testing.T) {
	cases := []struct {
		name    string
		set     func(r *http.Request)
		request string // the X-CDM-Request value the instance gets
	}{
		{"X-CDM-Request 1", func(r *http.Request) { r.Header.Set("X-CDM-Request", "1") }, "1"},
		{"X-CDM-Request true", func(r *http.Request) { r.Header.Set("X-CDM-Request", "true") }, ""},
		{"X-CDM-Request 1 twice", func(r *http.Request) { r.Header["X-Cdm-Request"] = []string{"1", "1"} }, ""},
		{"X-CDM-Request 1 with space", func(r *http.Request) { r.Header.Set("X-CDM-Request", "1 ") }, ""},
		{"X-CDM-Request absent", func(r *http.Request) { r.Header.Del("X-CDM-Request") }, ""},
	}
	for _, x := range cases {
		t.Run(x.name, func(t *testing.T) {
			f := newDBMFixture(t)
			w := f.open(t, doorAdminID, 5, 6, nil)
			r := f.request("/api/v1/queries?x=1", dbmCall{method: http.MethodPost, body: `{"sql":"select 1"}`, cookies: w.cookies(f), headers: map[string]string{
				dbmWindowHeader: w.key, "Sec-Fetch-Site": "same-origin", "Sec-Fetch-Mode": "cors", "Sec-Fetch-Dest": "empty",
				"Origin": "https://" + doorHost + ":1925", "Content-Type": "application/json", "Accept": "application/json", "Accept-Language": "tr",
				"Authorization": "Bearer test", "X-Forwarded-For": "198.51.100.9", "X-Forwarded-Host": "evil.example", "Forwarded": "for=198.51.100.9",
				"X-Real-Ip": "198.51.100.9", "X-CelikPanel-Request-Id": "test", "X-CDM-Key": "test", "User-Agent": "test-agent",
				"If-None-Match": `"x"`, "If-Modified-Since": "Mon, 01 Jan 2024 00:00:00 GMT", "If-Match": `"x"`, "If-Unmodified-Since": "Mon, 01 Jan 2024 00:00:00 GMT",
				"If-Range": `"x"`, "Range": "bytes=0-1", "Accept-Encoding": "gzip", "Te": "trailers", "Referer": "https://evil.example/",
			}})
			// Every spelling of the binding a browser could send.
			r.Header["X-Cdm-Binding"] = []string{"planted"}
			r.Header["x-cdm-binding"] = []string{"planted"}
			r.Header["X_CDM_Binding"] = []string{"planted"}
			r.Header["X-CDM_BINDING"] = []string{"planted"}
			x.set(r)
			recorder := httptest.NewRecorder()
			f.manager.ServeHTTP(recorder, r)
			reached, inward, host := f.reached()
			if recorder.Code != http.StatusOK || reached != 1 {
				t.Fatalf("proxied: %d reached %d", recorder.Code, reached)
			}
			if host != doorHost+":1925" {
				t.Fatal("the instance did not get the registered origin's host")
			}
			bindings := 0
			for name, values := range inward {
				canonical := strings.ReplaceAll(strings.ToLower(name), "_", "-")
				if canonical == "x-cdm-binding" {
					bindings += len(values)
					if len(values) != 1 || values[0] != w.binding {
						t.Fatal("the instance got a binding other than the window's")
					}
				}
			}
			if bindings != 1 {
				t.Fatalf("the instance got %d bindings", bindings)
			}
			if got := inward.Get("X-CDM-Request"); got != x.request {
				t.Fatalf("X-CDM-Request at the instance = %q, want %q", got, x.request)
			}
			allowed := map[string]bool{"Host": true, "Origin": true, "Content-Type": true, "Content-Length": true, "Accept": true,
				"Accept-Language": true, "Sec-Fetch-Site": true, "Sec-Fetch-Mode": true, "Sec-Fetch-Dest": true, "X-Cdm-Request": true,
				"X-Cdm-Binding": true, "Accept-Encoding": true}
			for name := range inward {
				if !allowed[name] {
					t.Errorf("the instance got %s", name)
				}
			}
			if inward.Get("Accept-Encoding") != "identity" || inward.Get("Accept-Language") != "tr" || inward.Get("Origin") != "https://"+doorHost+":1925" {
				t.Fatal("an allowed header did not reach the instance as sent")
			}
		})
	}
}

// B.5: the answer shapes, and what of an instance's answer reaches the
// browser.
func TestDBManagerAnswerShapes(t *testing.T) {
	json200 := "Content-Type: application/json\r\n"
	cases := []struct {
		name   string
		raw    string
		status int // 0: refused (503 BAD_ANSWER, the door's)
	}{
		{"200 JSON", dbmRaw("200 OK", json200, `{}`), 200},
		{"201 JSON with charset", dbmRaw("201 Created", "Content-Type: application/json; charset=utf-8\r\n", `{}`), 201},
		// (Part C: the tool's 401 sign_in_required is the door's to answer,
		// design C.7; any other 401 of the tool passes as it is.)
		{"401 JSON error", dbmRaw("401 Unauthorized", json200, `{"error":{"code":"not_open"}}`), 401},
		{"429 JSON with Retry-After", dbmRaw("429 Too Many Requests", json200+"Retry-After: 3\r\n", `{}`), 429},
		{"204 with no body", "HTTP/1.1 204 No Content\r\nConnection: close\r\n\r\n", 204},
		{"204 with Content-Length 0", "HTTP/1.1 204 No Content\r\nContent-Length: 0\r\nConnection: close\r\n\r\n", 204},
		{"204 with a body", "HTTP/1.1 204 No Content\r\nContent-Length: 5\r\nConnection: close\r\n\r\nhello", 0},
		{"204 with a type", "HTTP/1.1 204 No Content\r\nContent-Type: application/json\r\nConnection: close\r\n\r\n", 0},
		{"a 1xx as the answer", "HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\n\r\n", 0},
		{"302", dbmRaw("302 Found", "Location: https://evil.example/\r\n"+json200, `{}`), 0},
		{"304", "HTTP/1.1 304 Not Modified\r\nConnection: close\r\n\r\n", 0},
		{"text body", dbmRaw("200 OK", "Content-Type: text/plain\r\n", "hello"), 0},
		{"no type", dbmRaw("200 OK", "", `{}`), 0},
		{"HTML", dbmRaw("200 OK", "Content-Type: text/html\r\n", "<script></script>"), 0},
		{"JSON with another parameter", dbmRaw("200 OK", "Content-Type: application/json; charset=latin1\r\n", `{}`), 0},
		{"two types", dbmRaw("200 OK", json200+"Content-Type: text/html\r\n", `{}`), 0},
		{"gzip", dbmRaw("200 OK", json200+"Content-Encoding: gzip\r\n", `{}`), 0},
		{"headers too large", dbmRaw("200 OK", json200+"X-Large: "+strings.Repeat("a", 70<<10)+"\r\n", `{}`), 0},
	}
	for _, x := range cases {
		t.Run(x.name, func(t *testing.T) {
			f := newDBMFixture(t)
			w := f.open(t, doorAdminID, 5, 6, nil)
			raw := x.raw
			f.setAnswer(func(*http.Request) string { return raw })
			recorder := f.fetch(w, http.MethodGet, "/api/v1/connections", nil)
			if x.status == 0 {
				if recorder.Code != http.StatusServiceUnavailable || recorder.Header().Get("Retry-After") == "" ||
					dbmAnswerCode(recorder) != string(dbmCodeBadAnswer) || recorder.Header().Get("X-CelikPanel-Door") != "1" || !f.live(w.id) {
					t.Fatalf("refused answer: %d %s", recorder.Code, dbmAnswerCode(recorder))
				}
				if recorder.Header().Get("Location") != "" || recorder.Header().Get("X-Large") != "" {
					t.Fatal("a refused answer's header reached the browser")
				}
				return
			}
			if recorder.Code != x.status || recorder.Header().Get("X-CelikPanel-Door") != "" || !f.live(w.id) {
				t.Fatalf("passed answer: %d", recorder.Code)
			}
			if x.status == http.StatusTooManyRequests && recorder.Header().Get("Retry-After") != "3" {
				t.Fatal("the instance's Retry-After was not kept")
			}
		})
	}
	// An instance's own marks, cookies and headers never reach the browser;
	// informational answers are dropped; the door's policy overwrites the
	// instance's.
	f := newDBMFixture(t)
	w := f.open(t, doorAdminID, 5, 6, nil)
	f.setAnswer(func(*http.Request) string {
		return "HTTP/1.1 103 Early Hints\r\nLink: </x.js>; rel=preload\r\nX-Hint: 1\r\n\r\n" +
			dbmRaw("401 Unauthorized", json200+"X-CelikPanel-Door: 1\r\nX-CelikPanel-Other: 1\r\nSet-Cookie: "+dbmCookieName+"=planted; Path=/; Secure\r\n"+
				"Service-Worker-Allowed: /\r\nClear-Site-Data: \"cookies\"\r\nETag: \"x\"\r\nCache-Control: max-age=600\r\n"+
				"Content-Security-Policy: script-src 'unsafe-inline'\r\nX-Frame-Options: ALLOWALL\r\nVary: Accept-Language\r\nContent-Language: tr\r\n"+
				"Access-Control-Allow-Origin: *\r\nTrailer: X-T\r\n", `{"error":{"code":"not_open"}}`)
	})
	recorder := f.fetch(w, http.MethodGet, "/api/v1/connections", nil)
	if recorder.Code != http.StatusUnauthorized || !f.live(w.id) {
		t.Fatalf("an instance's 401: %d live=%v", recorder.Code, f.live(w.id))
	}
	for name := range recorder.Header() {
		lower := strings.ToLower(name)
		if strings.HasPrefix(lower, "x-celikpanel-") || lower == "set-cookie" || lower == "service-worker-allowed" || lower == "clear-site-data" ||
			lower == "etag" || lower == "link" || lower == "x-hint" || lower == "access-control-allow-origin" || lower == "trailer" {
			t.Errorf("%s reached the browser", name)
		}
	}
	for name, want := range map[string]string{
		"Content-Security-Policy": dbManagerContentSecurityPolicy, "X-Frame-Options": "DENY", "Cache-Control": "no-store",
		"X-Content-Type-Options": "nosniff", "Referrer-Policy": "no-referrer", "Cross-Origin-Opener-Policy": "same-origin",
		"Cross-Origin-Resource-Policy": "same-origin", "Strict-Transport-Security": "max-age=31536000",
		"Vary": "Accept-Language", "Content-Language": "tr",
	} {
		if got := recorder.Header().Values(name); len(got) != 1 || got[0] != want {
			t.Fatalf("%s = %q, want %q", name, got, want)
		}
	}
}

// No service worker can claim a scope on the door's origin; upgrades are
// refused; a panic is caught and the panel answers on.
func TestDBManagerServiceWorkerUpgradeAndPanic(t *testing.T) {
	f := newDBMFixture(t)
	w := f.open(t, doorAdminID, 5, 6, nil)
	// A script registered as a service worker is fetched with
	// Service-Worker: script; the door refuses every such fetch, so no
	// registration can succeed, and nothing it serves allows a wider scope.
	for _, path := range []string{"/", "/assets/app.js", "/sw.js", "/api/v1/connections", dbmStatePath} {
		got := f.do(path, dbmCall{cookies: w.cookies(f), headers: map[string]string{"Service-Worker": "script", dbmWindowHeader: w.key}})
		if got.Code != http.StatusForbidden || dbmAnswerCode(got) != string(dbmCodeServiceWorker) || !f.live(w.id) {
			t.Fatalf("a service worker's fetch of %s: %d", path, got.Code)
		}
	}
	for _, path := range []string{"/", "/assets/app.js"} {
		if got := f.do(path, dbmCall{cookies: w.cookies(f)}); got.Header().Get("Service-Worker-Allowed") != "" || got.Code != http.StatusOK {
			t.Fatalf("screen %s: %d", path, got.Code)
		}
	}
	// Upgrade (websockets) is refused and never reaches the instance.
	if got := f.fetch(w, http.MethodGet, "/api/v1/connections", map[string]string{"Upgrade": "websocket", "Connection": "keep-alive, Upgrade"}); got.Code != http.StatusBadRequest {
		t.Fatalf("an upgrade: %d", got.Code)
	}
	if reached, _, _ := f.reached(); reached != 0 {
		t.Fatal("an upgrade reached the instance")
	}
	// A panic inside the door: a passing 503, marked, and the door answers on.
	f.fakes.targetPanic = true
	panicked := f.enter(f.mintDBM(t, doorAdminID, 9, 9), doorAdminID, nil, nil)
	if panicked.Code != http.StatusServiceUnavailable || panicked.Header().Get("Retry-After") == "" || dbmAnswerCode(panicked) != string(dbmCodeDoorFault) {
		t.Fatalf("a panic: %d %s", panicked.Code, dbmAnswerCode(panicked))
	}
	f.fakes.targetPanic = false
	if again := f.enter(f.mintDBM(t, doorAdminID, 9, 9), doorAdminID, nil, nil); again.Code != http.StatusSeeOther {
		t.Fatalf("after a panic: %d", again.Code)
	}
	// The reverse proxy's own abort is not swallowed.
	defer func() {
		if recovered := recover(); recovered != http.ErrAbortHandler {
			t.Fatalf("the abort was turned into %v", recovered)
		}
	}()
	writer := &dbmWriter{ResponseWriter: httptest.NewRecorder()}
	func() {
		defer f.panel.dbmRecover(writer)
		panic(http.ErrAbortHandler)
	}()
}

// The screens: from the fs.FS seam only, index.html for an unknown path, the
// door's policy, the start page for another site and without screens.
func TestDBManagerScreens(t *testing.T) {
	f := newDBMFixture(t)
	for path, want := range map[string]string{"/": "<!doctype html><title>screens</title>", "/databases/5": "<!doctype html><title>screens</title>", "/assets/app.js": "void 0;"} {
		got := f.do(path, dbmCall{})
		if got.Code != http.StatusOK || got.Body.String() != want || got.Header().Get("Content-Security-Policy") != dbManagerContentSecurityPolicy ||
			got.Header().Get("Cache-Control") != "no-store" || got.Header().Get("X-Frame-Options") != "DENY" {
			t.Fatalf("screen %s: %d %q", path, got.Code, got.Body.String())
		}
	}
	if got := f.do("/assets/app.js", dbmCall{}); got.Header().Get("Content-Type") != "text/javascript; charset=utf-8" {
		t.Fatalf("script type %q", got.Header().Get("Content-Type"))
	}
	if got := f.do("/", dbmCall{headers: map[string]string{"Sec-Fetch-Site": "cross-site"}}); dbmAnswerCode(got) != string(dbmCodeStart) {
		t.Fatalf("another site's navigation: %s", dbmAnswerCode(got))
	}
	if got := f.do("/", dbmCall{method: http.MethodPost}); got.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST to a screen: %d", got.Code)
	}
	// The ended page tells a cause only to the screens' own navigation.
	navigation := map[string]string{"Sec-Fetch-Site": "same-origin", "Sec-Fetch-Mode": "navigate"}
	if got := f.do(dbmEndedPath+"?c="+string(dbmCodeReplaced), dbmCall{headers: navigation}); dbmAnswerCode(got) != string(dbmCodeReplaced) {
		t.Fatalf("ended for the screens: %s", dbmAnswerCode(got))
	}
	if got := f.do(dbmEndedPath+"?c="+string(dbmCodeReplaced), dbmCall{headers: map[string]string{"Sec-Fetch-Site": "cross-site", "Sec-Fetch-Mode": "navigate"}}); dbmAnswerCode(got) != string(dbmCodeOpenAgain) {
		t.Fatalf("ended for another site: %s", dbmAnswerCode(got))
	}
	if got := f.do(dbmEndedPath+"?c=%3Cscript%3E", dbmCall{headers: navigation}); dbmAnswerCode(got) != string(dbmCodeOpenAgain) || strings.Contains(got.Body.String(), "<script") {
		t.Fatal("the ended page took text from the address")
	}
	// The anonymous limit counts a request without a live set.
	_, anon, _ := f.panel.dbManager.limiters()
	for anon.allow(dbToolsClientKey(doorClient)) {
	}
	if got := f.do("/", dbmCall{}); got.Code != http.StatusTooManyRequests {
		t.Fatalf("over the anonymous limit: %d", got.Code)
	}
	w := f.open(t, doorAdminID, 5, 6, nil)
	if got := f.do("/", dbmCall{cookies: w.cookies(f)}); got.Code != http.StatusOK {
		t.Fatalf("a live set over the anonymous limit: %d", got.Code)
	}
	// A host name that is not the panel's.
	if got := f.do("/", dbmCall{host: "evil.example:1925"}); got.Code != http.StatusMisdirectedRequest {
		t.Fatalf("another host name: %d", got.Code)
	}
	// Without screens nothing is served.
	dbManagerScreens = nil
	if got := f.do("/", dbmCall{}); dbmAnswerCode(got) != string(dbmCodeStart) {
		t.Fatalf("without screens: %s", dbmAnswerCode(got))
	}
}

// In production every seam refuses: Open answers "not available" (passing)
// and no window is kept; nothing counts as use.
func TestDBManagerSeamsRefuseInProduction(t *testing.T) {
	f := newDBMFixture(t)
	f.panel.dbManager.seams = dbmSeams{}
	got := f.enter(f.mintDBM(t, doorAdminID, 5, 6), doorAdminID, nil, nil)
	if got.Code != http.StatusServiceUnavailable || got.Header().Get("Retry-After") == "" || dbmAnswerCode(got) != string(dbmCodeNotAvailable) {
		t.Fatalf("enter with the production seams: %d %s", got.Code, dbmAnswerCode(got))
	}
	s := &f.panel.dbManager
	s.mu.Lock()
	windows := len(s.windows)
	s.mu.Unlock()
	if windows != 0 {
		t.Fatalf("%d windows kept with the production seams", windows)
	}
	var production dbmSeams
	if production.useRule().IsUse(httptest.NewRequest(http.MethodPost, "/api/v1/queries", nil)) {
		t.Fatal("the production use rule counts a request as use")
	}
	for name, err := range map[string]error{
		"register": production.registration().Register(context.Background(), dbmRegistration{}),
		"end":      production.end().End(1, "x"),
		"touch":    production.touch().Touch(context.Background(), 1, "x"),
		"stop":     production.stop().Stop(context.Background(), 1),
	} {
		if !errors.Is(err, errDBManagerNotBuilt) {
			t.Fatalf("production %s: %v", name, err)
		}
	}
	if _, err := production.targetCheck().CheckAtEnter(context.Background(), &Caller{}, dbmPass{}); !errors.Is(err, errDBManagerNotBuilt) {
		t.Fatalf("production target check: %v", err)
	}
	// A registration whose result is unknown: the record ends and its end
	// call is sent; the person is told to try again (passing).
	f = newDBMFixture(t)
	f.fakes.registerErr = context.DeadlineExceeded
	got = f.enter(f.mintDBM(t, doorAdminID, 5, 6), doorAdminID, nil, nil)
	if got.Code != http.StatusServiceUnavailable || dbmAnswerCode(got) != string(dbmCodeNotAnswering) || f.fakes.endCount() != 1 {
		t.Fatalf("an unknown registration: %d %s ends %d", got.Code, dbmAnswerCode(got), f.fakes.endCount())
	}
	// Parts B and C (11 December 2026): the door's start installs part B's
	// target check and registration (dbmFillPartB) and part C's end worker,
	// touch, use rule and stop (dbmFillPartC), each only where no seam is set
	// (a test's is kept). The door starts only in a build with the screens,
	// on HTTPS; everywhere else the zero seams above stay and refuse.
	p := &Panel{}
	p.dbmFillPartB()
	if _, ok := p.dbManager.seams.target.(dbmPanelTarget); !ok {
		t.Fatal("the door's start did not install part B's target check")
	}
	if _, ok := p.dbManager.seams.registrar.(dbmControlRegistrar); !ok {
		t.Fatal("the door's start did not install part B's registration")
	}
	if p.dbManager.seams.ender != nil || p.dbManager.seams.toucher != nil || p.dbManager.seams.use != nil || p.dbManager.seams.stopper != nil {
		t.Fatal("part B's fill filled a seam of part C")
	}
	p.dbmFillPartC()
	if _, ok := p.dbManager.seams.ender.(dbmPanelEnder); !ok {
		t.Fatal("the door's start did not install part C's end worker")
	}
	if _, ok := p.dbManager.seams.toucher.(dbmPanelToucher); !ok {
		t.Fatal("the door's start did not install part C's touch")
	}
	if _, ok := p.dbManager.seams.stopper.(dbmPanelStopper); !ok {
		t.Fatal("the door's start did not install part C's stop")
	}
	if p.dbManager.seams.useRule().IsUse(httptest.NewRequest(http.MethodPost, "/api/v1/queries", nil)) {
		t.Fatal("part C's use rule counts a proxied request as use (only the activity route is use)")
	}
	fakes := &dbmFakes{}
	p.dbManager.seams = dbmSeams{target: fakes, registrar: fakes, ender: fakes, toucher: fakes, use: fakes, stopper: fakes}
	p.dbmFillPartB()
	p.dbmFillPartC()
	if p.dbManager.seams.target != dbmTargetCheck(fakes) || p.dbManager.seams.registrar != dbmRegistrar(fakes) ||
		p.dbManager.seams.ender != dbmEnder(fakes) || p.dbManager.seams.toucher != dbmToucher(fakes) ||
		p.dbManager.seams.use != dbmUseRule(fakes) || p.dbManager.seams.stopper != dbmStopper(fakes) {
		t.Fatal("the door's start replaced a seam already set")
	}
}
