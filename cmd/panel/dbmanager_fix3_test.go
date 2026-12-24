package main

import (
	"bufio"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// Fix round 3 after the real-system step of 11 December 2026 (design
// docs/DBMANAGER-JOIN-DESIGN.md, the "as seen on real systems" note after
// part C). Test values only: no real cookie, pass, key or binding appears
// here, and none is printed.

// dbmRawServer serves the door's handler on a real listener, as the
// window's own client address (the window is bound to it), so a request
// line can be sent exactly as written.
func dbmRawServer(t *testing.T, f *dbmFixture) string {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.RemoteAddr = doorClient
		f.manager.ServeHTTP(w, r)
	}))
	t.Cleanup(server.Close)
	return strings.TrimPrefix(server.URL, "http://")
}

// dbmRawSend sends one request line (target exactly as written) with the
// window's own headers and cookies, and reads the answer.
func dbmRawSend(t *testing.T, f *dbmFixture, address string, w dbmWin, method, target, body string) (int, string) {
	t.Helper()
	conn, err := net.Dial("tcp", address)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(10 * time.Second))
	var cookies []string
	for _, cookie := range w.cookies(f) {
		cookies = append(cookies, cookie.Name+"="+cookie.Value)
	}
	var request strings.Builder
	request.WriteString(method + " " + target + " HTTP/1.1\r\n")
	request.WriteString("Host: " + doorHost + ":1925\r\n")
	request.WriteString("Cookie: " + strings.Join(cookies, "; ") + "\r\n")
	request.WriteString(dbmWindowHeader + ": " + w.key + "\r\n")
	request.WriteString("Sec-Fetch-Site: same-origin\r\nSec-Fetch-Mode: cors\r\nSec-Fetch-Dest: empty\r\n")
	if method != http.MethodGet {
		request.WriteString("Content-Type: application/json\r\nX-CDM-Request: 1\r\nOrigin: https://" + doorHost + ":1925\r\n")
	}
	request.WriteString("Content-Length: " + strconv.Itoa(len(body)) + "\r\nConnection: close\r\n\r\n" + body)
	if _, err := io.WriteString(conn, request.String()); err != nil {
		t.Fatal(err)
	}
	answer, err := http.ReadResponse(bufio.NewReader(conn), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer answer.Body.Close()
	read, _ := io.ReadAll(answer.Body)
	return answer.StatusCode, string(read)
}

func (f *dbmFixture) inwardLines() []dbmInwardLine {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]dbmInwardLine(nil), f.lines...)
}

// D1: the instance receives the person's own request (method, path, query,
// body), and the person receives the instance's answer.
func TestDBManagerForwardsThePersonsOwnRequest(t *testing.T) {
	f := newDBMFixture(t)
	// The instance answers with what it received, so the person's answer
	// shows it is the instance's.
	f.setAnswer(func(r *http.Request) string {
		seen, _ := json.Marshal(map[string]string{"seen": r.Method + " " + r.RequestURI})
		return dbmRaw("200 OK", "Content-Type: application/json\r\n", string(seen))
	})
	address := dbmRawServer(t, f)
	w := f.open(t, doorAdminID, 5, 6, nil)
	cases := []struct {
		method, target, body string
	}{
		{http.MethodGet, "/api/v1/connections?kind=table&q=a%20b&page=2", ""},
		{http.MethodPost, "/api/v1/connections/3/open", `{"database":"shop","note":"a POST body"}`},
		{http.MethodPut, "/api/v1/connections/4/tables/orders", `{"name":"orders_2026"}`},
		{http.MethodDelete, "/api/v1/connections/5/consoles/c-1", ""},
	}
	for i, c := range cases {
		status, body := dbmRawSend(t, f, address, w, c.method, c.target, c.body)
		lines := f.inwardLines()
		if len(lines) != i+1 {
			t.Fatalf("%s %s: the instance received %d requests", c.method, c.target, len(lines))
		}
		got := lines[i]
		if got.method != c.method || got.target != c.target || got.body != c.body {
			t.Fatalf("%s %s: the instance received %s %s with a body of %d bytes", c.method, c.target, got.method, got.target, len(got.body))
		}
		var answer struct {
			Seen string `json:"seen"`
		}
		if status != http.StatusOK || json.Unmarshal([]byte(body), &answer) != nil || answer.Seen != c.method+" "+c.target {
			t.Fatalf("%s %s: the person got %d %q", c.method, c.target, status, body)
		}
	}
	if !f.live(w.id) {
		t.Fatal("the window ended")
	}
}

// D1, held on its own: the admission's fixed path never reaches an instance.
func TestDBManagerAdmissionPathNeverReachesTheInstance(t *testing.T) {
	f := newDBMFixture(t)
	w := f.open(t, doorCustomerID, 5, 6, nil)
	for _, path := range []string{"/api/v1/drivers", "/api/v1/connections/1/list?x=1"} {
		method := http.MethodGet
		if strings.HasSuffix(path, "?x=1") {
			method = http.MethodPost
		}
		if got := f.fetch(w, method, path, nil); got.Code != http.StatusOK {
			t.Fatalf("%s: %d %s", path, got.Code, dbmAnswerCode(got))
		}
	}
	lines := f.inwardLines()
	if len(lines) != 2 {
		t.Fatalf("the instance received %d requests", len(lines))
	}
	for i, want := range []string{"/api/v1/drivers", "/api/v1/connections/1/list?x=1"} {
		if strings.Contains(lines[i].target, dbmAdmissionPath) || strings.Contains(lines[i].target, "/dbtool/") || lines[i].target != want {
			t.Fatalf("request %d reached the instance as %q", i, lines[i].target)
		}
	}
}

// D1's second look: every path rule of the door refuses before any instance
// is asked, now that the forwarded request carries its path.
func TestDBManagerPathRulesRefuseBeforeTheInstance(t *testing.T) {
	f := newDBMFixture(t)
	address := dbmRawServer(t, f)
	refused := []struct {
		name, method, target string
		status               int
	}{
		{"encoded slash", http.MethodGet, "/api/v1/connections/a%2Fb/list", http.StatusNotFound},
		{"encoded slash, lower case", http.MethodGet, "/api/v1/connections/a%2fb/list", http.StatusNotFound},
		{"encoded backslash", http.MethodGet, "/api/v1/connections/a%5Cb/list", http.StatusNotFound},
		{"raw backslash", http.MethodGet, `/api/v1/connections/a\b/list`, http.StatusNotFound},
		{"encoded dots", http.MethodGet, "/api/v1/connections/%2E%2E/drivers", http.StatusNotFound},
		{"dot segments", http.MethodGet, "/api/v1/connections/../drivers", http.StatusNotFound},
		{"a dot segment", http.MethodGet, "/api/v1/./drivers", http.StatusNotFound},
		{"double slash", http.MethodGet, "/api/v1//drivers", http.StatusNotFound},
		{"double slash at the start", http.MethodGet, "//api/v1/drivers", http.StatusNotFound},
		{"outside /api/v1/", http.MethodGet, "/api/v2/drivers", http.StatusNotFound},
		{"/api/v1 without its slash", http.MethodGet, "/api/v1", http.StatusNotFound},
		{"the presence route", http.MethodPost, "/api/v1/presence", http.StatusNotFound},
		{"the presence route with a query", http.MethodPost, "/api/v1/presence?x=1", http.StatusNotFound},
		{"the presence route encoded", http.MethodPost, "/api/v1/pr%65sence", http.StatusNotFound},
		{"absolute form, another host", http.MethodGet, "https://elsewhere.example.test:1925/api/v1/drivers", http.StatusMisdirectedRequest},
	}
	for i, c := range refused {
		w := f.open(t, doorAdminID, int64(100+i), 6, nil)
		before := len(f.inwardLines())
		status, _ := dbmRawSend(t, f, address, w, c.method, c.target, "")
		if status != c.status || len(f.inwardLines()) != before {
			t.Fatalf("%s: %d, the instance received %d more", c.name, status, len(f.inwardLines())-before)
		}
	}
	// What passes, and how it reaches the instance.
	passed := []struct {
		name, target, want string
	}{
		{"absolute form, the panel's host", "https://" + doorHost + ":1925/api/v1/drivers?x=1", "/api/v1/drivers?x=1"},
		// Below the presence route: the tool's own 404 (its route takes the
		// exact path only).
		{"below the presence route", "/api/v1/presence/x", "/api/v1/presence/x"},
	}
	for i, c := range passed {
		w := f.open(t, doorAdminID, int64(200+i), 6, nil)
		before := len(f.inwardLines())
		status, _ := dbmRawSend(t, f, address, w, http.MethodGet, c.target, "")
		lines := f.inwardLines()
		if status != http.StatusOK || len(lines) != before+1 || lines[before].target != c.want {
			t.Fatalf("%s: %d, %d more", c.name, status, len(lines)-before)
		}
	}
}

// D3: where the door knows the subscription, the administrator's copy names
// the real unit; everyone else reads no unit name; where it does not know
// it, the earlier words stay.
func TestDBManagerAdministratorsWordsNameTheRealUnit(t *testing.T) {
	unit := "celikpanel-dbmanager@" + strconv.Itoa(dbmTestSubscription) + ".service"
	for _, c := range []struct {
		user  int
		admin bool
	}{{doorAdminID, true}, {doorCustomerID, false}} {
		f := newDBMFixture(t)
		f.fakes.registerErr = &dbmSeamRefusal{Code: string(dbmCodeDidNotStart)}
		entered := f.enter(f.mintDBM(t, c.user, 5, 6), c.user, nil, nil)
		body := entered.Body.String()
		if entered.Code != http.StatusConflict || strings.Contains(body, unit) != c.admin ||
			strings.Contains(body, "where N is") || strings.Contains(body, "N aboneliğin") {
			t.Fatalf("user %d at enter: %d, real unit named %v", c.user, entered.Code, strings.Contains(body, unit))
		}
		if !c.admin && strings.Contains(body, "celikpanel-dbmanager") {
			t.Fatalf("user %d reads a unit name", c.user)
		}
		// A window whose instance is gone: the not-reachable words, then the
		// same words for its ended key.
		f.fakes.registerErr = nil
		w := f.open(t, c.user, 7, 8, nil)
		_ = os.Remove(f.socket)
		_ = f.fetch(w, http.MethodGet, "/api/v1/connections", nil)
		for i, recorder := range []*httptest.ResponseRecorder{
			f.fetch(w, http.MethodGet, "/api/v1/connections", nil),
			f.fetch(w, http.MethodGet, dbmStatePath, nil),
		} {
			var answer dbmErrorBody
			if recorder.Code != http.StatusGone || json.Unmarshal(recorder.Body.Bytes(), &answer) != nil || answer.Error.Code != dbmCodeNotReachable {
				t.Fatalf("user %d answer %d: %d", c.user, i, recorder.Code)
			}
			sockets := "celikpanel-dbmanager-http@" + strconv.Itoa(dbmTestSubscription) + ".socket"
			named := strings.Contains(answer.Error.Message, unit) && strings.Contains(answer.Error.Message, sockets) &&
				strings.Contains(answer.Error.MessageTR, unit) && strings.Contains(answer.Error.MessageTR, sockets)
			if named != c.admin || strings.Contains(answer.Error.Message, "where N is") {
				t.Fatalf("user %d answer %d: real units named %v", c.user, i, named)
			}
		}
	}
	// Without the subscription the earlier words stay; every copy with it
	// names no "N".
	for code, words := range dbmAdminUnitWords {
		if unknown := dbmWordsOf(code, 0, true, 0); !sameWords(unknown, dbmAdminWords[code]) {
			t.Fatalf("%s: the words without a subscription changed", code)
		}
		known := dbmWordsOf(code, 0, true, 42)
		for i := range known {
			if strings.Contains(known[i], "{sub}") || strings.Contains(known[i], "@N.") || !strings.Contains(known[i], "@42.") || !strings.Contains(words[i], "{sub}") {
				t.Fatalf("%s [%s]: %q", code, i, known[i])
			}
		}
		if everyone := dbmWordsOf(code, 0, false, 42); strings.Contains(everyone["en"]+everyone["tr"], "celikpanel-dbmanager") {
			t.Fatalf("%s: everyone's copy names a unit", code)
		}
	}
}

// D4: a cookie or key the door never issued reads the general page; "the
// panel was restarted" is never said.
func TestDBManagerMadeUpCookieIsNotToldRestarted(t *testing.T) {
	f := newDBMFixture(t)
	_ = f.open(t, doorCustomerID, 5, 6, nil) // this process has its prefix
	madeUp := strings.Repeat("k", 43)
	for _, value := range []string{"made.up", "anotherprocess." + strings.Repeat("v", 43), "noprefix"} {
		for _, path := range []string{dbmStatePath, "/api/v1/connections"} {
			got := f.do(path, dbmCall{
				cookies: []*http.Cookie{panelCookie(f.tokens[doorCustomerID]), {Name: dbmCookieName, Value: value}},
				headers: map[string]string{dbmWindowHeader: madeUp, "Sec-Fetch-Site": "same-origin", "Sec-Fetch-Mode": "cors", "Sec-Fetch-Dest": "empty"},
			})
			if got.Code != http.StatusGone || dbmAnswerCode(got) != string(dbmCodeOpenAgain) || strings.Contains(got.Body.String(), "restarted") {
				t.Fatalf("%q at %s: %d %s", value, path, got.Code, dbmAnswerCode(got))
			}
		}
	}
	for code, words := range dbmWords {
		if strings.Contains(string(code), "RESTARTED") || strings.Contains(words["en"], "panel was restarted") {
			t.Fatalf("%s is still said", code)
		}
	}
}

// D9: "did not answer" says what helps when trying again does not.
func TestDBManagerNotAnsweringSaysTheSecondStep(t *testing.T) {
	words := dbmWordsFor(dbmCodeNotAnswering, 0)
	if !strings.Contains(words["en"], "try again in a moment") && !strings.Contains(words["en"], "Try again in a moment") ||
		!strings.Contains(words["en"], "if it still does not answer, open the database again from the panel") ||
		!strings.Contains(words["tr"], "yine yanıt vermezse veritabanını panelden yeniden açın") {
		t.Fatalf("%q", words)
	}
}

// Addition A: the door keeps an idle connection to an instance for less time
// than the tool keeps it open (30 s), so no write is sent on a connection
// the tool has just closed.
func TestDBManagerKeptConnectionsCloseBeforeTheTools(t *testing.T) {
	if dbmProxyKeptIdle <= 0 || dbmProxyKeptIdle >= dbmToolIdleClose || dbmToolIdleClose != 30*time.Second {
		t.Fatalf("kept %s against the tool's %s", dbmProxyKeptIdle, dbmToolIdleClose)
	}
	f := newDBMFixture(t)
	proxy, ok := f.panel.dbManagerProxy().(*httputil.ReverseProxy)
	if !ok {
		t.Fatal("the door's proxy is not a reverse proxy")
	}
	if transport, ok := proxy.Transport.(*http.Transport); !ok || transport.IdleConnTimeout != dbmProxyKeptIdle {
		t.Fatal("the transport does not keep idle connections for dbmProxyKeptIdle")
	}
}

// Addition A, as it behaves: an instance that closes idle connections after
// its own bound, and a door that keeps them for less. A write after the
// door's bound goes on a new connection and arrives; the earlier connection
// was closed by the door before the instance's bound.
func TestDBManagerWriteAfterAnIdleCloseArrives(t *testing.T) {
	const toolIdle = 900 * time.Millisecond
	swapDBMVar(t, &dbmProxyKeptIdle, 150*time.Millisecond)
	f := newDBMFixture(t)
	dir, err := os.MkdirTemp("", "dbmidle")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	socket := filepath.Join(dir, "i.sock")
	listener, err := net.Listen("unix", socket)
	if err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	opened, closed := 0, []time.Time{}
	var bodies []string
	server := &http.Server{
		IdleTimeout: toolIdle,
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			body, _ := io.ReadAll(r.Body)
			mu.Lock()
			bodies = append(bodies, r.Method+" "+string(body))
			mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"ok":true}`)
		}),
		ConnState: func(_ net.Conn, state http.ConnState) {
			mu.Lock()
			defer mu.Unlock()
			switch state {
			case http.StateNew:
				opened++
			case http.StateClosed:
				closed = append(closed, time.Now())
			}
		},
	}
	go func() { _ = server.Serve(listener) }()
	defer server.Close()
	swapDBMVar(t, &dbManagerHTTPSocket, func(int64) string { return socket })

	w := f.open(t, doorCustomerID, 5, 6, nil)
	first := time.Now()
	if got := f.fetch(w, http.MethodGet, "/api/v1/connections", nil); got.Code != http.StatusOK {
		t.Fatalf("first: %d %s", got.Code, dbmAnswerCode(got))
	}
	// Past the door's bound, before the instance's.
	time.Sleep(450 * time.Millisecond)
	mu.Lock()
	closedEarly := len(closed) == 1 && closed[0].Sub(first) < toolIdle
	mu.Unlock()
	if !closedEarly {
		t.Fatal("the door did not close its idle connection before the instance's bound")
	}
	if got := f.fetch(w, http.MethodPost, "/api/v1/connections/1/open", nil); got.Code != http.StatusOK {
		t.Fatalf("the write: %d %s", got.Code, dbmAnswerCode(got))
	}
	mu.Lock()
	defer mu.Unlock()
	if opened != 2 || len(bodies) != 2 || bodies[1] != "POST {}" {
		t.Fatalf("connections %d, requests %q", opened, bodies)
	}
}

// Addition B: the door's deadline for one proxied request stays above the
// tool's longest bounded request (330 s, and 15 s for a commit's late
// answer), and the door's listener does not
// cut a request before it.
func TestDBManagerProxyDeadlineIsAboveTheTools(t *testing.T) {
	const toolLongestRequest = 345 * time.Second
	if dbmProxyDeadline <= toolLongestRequest || dbmProxyDeadline != 360*time.Second {
		t.Fatalf("deadline %s", dbmProxyDeadline)
	}
	server := newDBManagerDoorServer("127.0.0.1:0", http.NotFoundHandler())
	if server.ReadTimeout != dbmProxyDeadline+dbmDoorReadMargin || server.ReadTimeout <= dbmProxyDeadline || server.WriteTimeout <= dbmProxyDeadline ||
		server.ReadHeaderTimeout != panelHTTPReadHeaderTimeout {
		t.Fatalf("read %s, write %s, header %s", server.ReadTimeout, server.WriteTimeout, server.ReadHeaderTimeout)
	}
	// The panel's own server keeps its 5 minutes.
	if panel := newPanelHTTPServer("127.0.0.1:0", http.NotFoundHandler()); panel.ReadTimeout != 5*time.Minute {
		t.Fatalf("the panel's read timeout changed: %s", panel.ReadTimeout)
	}
}
