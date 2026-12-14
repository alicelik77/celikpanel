package main

import (
	"bufio"
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

// The door says whether a held request was passed on (14 December 2026): a
// hold (503 with Retry-After) that follows a request the door wrote to the
// instance's socket carries X-CelikPanel-Door-Sent: 1; a hold without it was
// certainly not passed on. Status, code, Retry-After, the door's mark and the
// words stay as they are. Test values only.

// dbmSentPage is a request of the window's own page, as the screens send it.
func dbmSentPage(f *dbmFixture, w dbmWin, method, path string, extra map[string]string) *http.Request {
	headers := map[string]string{dbmWindowHeader: w.key, "Sec-Fetch-Site": "same-origin", "Sec-Fetch-Mode": "cors", "Sec-Fetch-Dest": "empty"}
	body := ""
	if method != http.MethodGet {
		headers["Content-Type"], headers["X-CDM-Request"], headers["Origin"] = "application/json", "1", "https://"+doorHost+":1925"
		body = `{"sql":"UPDATE t SET a = 1"}`
	}
	for name, value := range extra {
		headers[name] = value
	}
	return f.request(path, dbmCall{method: method, body: body, cookies: w.cookies(f), headers: headers})
}

// dbmServe runs one request through the door.
func dbmServe(f *dbmFixture, r *http.Request) *httptest.ResponseRecorder {
	recorder := httptest.NewRecorder()
	f.manager.ServeHTTP(recorder, r)
	return recorder
}

// dbmAssertHold: the door's hold with its code, unchanged in every part but
// the one header, and the window still open with no end call sent.
func dbmAssertHold(t *testing.T, f *dbmFixture, w dbmWin, got *httptest.ResponseRecorder, code dbmCode, sent string) {
	t.Helper()
	if got.Code != http.StatusServiceUnavailable || got.Header().Get("Retry-After") != "5" ||
		got.Header().Get("X-CelikPanel-Door") != "1" || dbmAnswerCode(got) != string(code) {
		t.Fatalf("the hold: %d Retry-After %q mark %q code %s", got.Code, got.Header().Get("Retry-After"),
			got.Header().Get("X-CelikPanel-Door"), dbmAnswerCode(got))
	}
	if values := got.Header().Values(dbmDoorSentHeader); (sent == "" && len(values) != 0) || (sent != "" && (len(values) != 1 || values[0] != sent)) {
		t.Fatalf("%s on the hold = %q, want %q", dbmDoorSentHeader, values, sent)
	}
	if !f.live(w.id) || f.fakes.endCount() != 0 {
		t.Fatalf("a hold ended the window (live %v, end calls %d)", f.live(w.id), f.fakes.endCount())
	}
}

// dbmLinesOf counts the requests the fake instance read with this method and
// target.
func (f *dbmFixture) dbmLinesOf(method, target string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	n := 0
	for _, line := range f.lines {
		if line.method == method && line.target == target {
			n++
		}
	}
	return n
}

// A dial that finds nothing: nothing was written, so the hold carries no
// mark, for a read and for a change; the words are the same as on a hold
// that was sent.
func TestDBManagerHoldAfterAFailedDialSaysNothingWasSent(t *testing.T) {
	f := newDBMFixture(t)
	w := f.open(t, doorCustomerID, 5, 6, nil)
	_ = os.Remove(f.socket)
	for _, method := range []string{http.MethodPost, http.MethodGet} {
		// Each method in a fresh fixture state: one failed dial is a hold, the
		// second in a row ends the windows (not this test's subject).
		got := dbmServe(f, dbmSentPage(f, w, method, "/api/v1/connections", nil))
		dbmAssertHold(t, f, w, got, dbmCodeNotAnswering, "")
		f.panel.dbManager.noteDial(w.id, false)
	}
}

// The tool accepts, reads a change and closes without answering: the hold
// says it was sent, the change reached the tool once (the transport does not
// send a POST again), and the hold's words are those of the hold that was not
// sent.
func TestDBManagerHoldAfterAWrittenChangeSaysItWasSent(t *testing.T) {
	f := newDBMFixture(t)
	w := f.open(t, doorCustomerID, 5, 6, nil)
	f.setAnswer(func(*http.Request) string { return "" })
	got := dbmServe(f, dbmSentPage(f, w, http.MethodPost, "/api/v1/connections/3/run", nil))
	dbmAssertHold(t, f, w, got, dbmCodeNotAnswering, "1")
	if n := f.dbmLinesOf(http.MethodPost, "/api/v1/connections/3/run"); n != 1 {
		t.Fatalf("the change reached the tool %d times, want 1", n)
	}
	// The words, status and headers but the one are those of a hold that was
	// certainly not sent.
	_ = os.Remove(f.socket)
	unsent := dbmServe(f, dbmSentPage(f, w, http.MethodPost, "/api/v1/connections/3/run", nil))
	dbmAssertHold(t, f, w, unsent, dbmCodeNotAnswering, "")
	if got.Body.String() != unsent.Body.String() {
		t.Fatal("the hold that was sent has other words than the one that was not")
	}
	got.Header().Del(dbmDoorSentHeader)
	for name := range got.Header() {
		if got.Header().Get(name) != unsent.Header().Get(name) {
			t.Fatalf("header %s differs between the two holds", name)
		}
	}
	if len(got.Header()) != len(unsent.Header()) {
		t.Fatalf("the two holds carry %d and %d headers", len(got.Header()), len(unsent.Header()))
	}
}

// The same for a read on a fresh connection (the fake instance closes every
// connection after one request): Go's transport sends a request again only on
// a connection it had kept from an earlier request, so the GET reaches the
// tool once and the door answers the hold marked as sent.
func TestDBManagerHoldAfterAWrittenReadSaysItWasSent(t *testing.T) {
	f := newDBMFixture(t)
	w := f.open(t, doorCustomerID, 5, 6, nil)
	f.setAnswer(func(*http.Request) string { return "" })
	got := dbmServe(f, dbmSentPage(f, w, http.MethodGet, "/api/v1/connections", nil))
	dbmAssertHold(t, f, w, got, dbmCodeNotAnswering, "1")
	if n := f.dbmLinesOf(http.MethodGet, "/api/v1/connections"); n != 1 {
		t.Fatalf("the read reached the tool %d times, want 1", n)
	}
}

// dbmBrokenBody gives part of a body, then fails, as a browser's upload that
// breaks off does.
type dbmBrokenBody struct{ given bool }

func (b *dbmBrokenBody) Read(p []byte) (int, error) {
	if b.given {
		return 0, errors.New("the browser's body broke off")
	}
	b.given = true
	return copy(p, `{"sql":"UPDATE t`), nil
}

func (b *dbmBrokenBody) Close() error { return nil }

// The request's headers reached the connection, then writing its body
// failed: the tool may have read the headers and part of the body, so the
// hold says it was sent (headers handed to the connection count as written,
// even when the write then fails).
func TestDBManagerHoldAfterAPartlyWrittenRequestSaysItWasSent(t *testing.T) {
	f := newDBMFixture(t)
	w := f.open(t, doorCustomerID, 5, 6, nil)
	r := dbmSentPage(f, w, http.MethodPost, "/api/v1/connections/3/run", nil)
	r.Body, r.ContentLength = &dbmBrokenBody{}, 64
	got := dbmServe(f, r)
	dbmAssertHold(t, f, w, got, dbmCodeNotAnswering, "1")
}

// An answer the door refuses (B.5) follows a written request: the hold
// DBM_BAD_ANSWER carries the mark too.
func TestDBManagerBadAnswerHoldSaysItWasSent(t *testing.T) {
	f := newDBMFixture(t)
	w := f.open(t, doorCustomerID, 5, 6, nil)
	f.setAnswer(func(*http.Request) string {
		return dbmRaw("200 OK", "Content-Type: text/html\r\n", "<p>not json</p>")
	})
	got := dbmServe(f, dbmSentPage(f, w, http.MethodPost, "/api/v1/connections", nil))
	dbmAssertHold(t, f, w, got, dbmCodeBadAnswer, "1")
}

// The browser's request ends while the door waits for the tool's answer:
// the request was written, so the hold the door writes says so.
func TestDBManagerHoldAfterTheBrowserLeftSaysItWasSent(t *testing.T) {
	f := newDBMFixture(t)
	w := f.open(t, doorCustomerID, 5, 6, nil)
	read, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	f.setAnswer(func(*http.Request) string {
		once.Do(func() { close(read) })
		select {
		case <-release:
		case <-time.After(5 * time.Second):
		}
		return ""
	})
	defer close(release)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	recorder := httptest.NewRecorder()
	done := make(chan struct{})
	go func() {
		defer close(done)
		f.manager.ServeHTTP(recorder, dbmSentPage(f, w, http.MethodPost, "/api/v1/connections/3/run", nil).WithContext(ctx))
	}()
	select {
	case <-read:
	case <-time.After(5 * time.Second):
		t.Fatal("the request did not reach the tool")
	}
	cancel()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("the door did not end the request when the browser's side ended")
	}
	dbmAssertHold(t, f, w, recorder, dbmCodeNotAnswering, "1")
}

// The mark is the door's own: from the browser it neither reaches the tool
// nor comes back, on an answer or on a hold that was not sent; from the tool
// it is dropped from a passing answer and from the tool's own 503.
func TestDBManagerDoorSentMarkIsNeverPassedThrough(t *testing.T) {
	f := newDBMFixture(t)
	w := f.open(t, doorCustomerID, 5, 6, nil)
	browser := map[string]string{dbmDoorSentHeader: "1"}
	got := dbmServe(f, dbmSentPage(f, w, http.MethodPost, "/api/v1/connections", browser))
	if _, inward, _ := f.reached(); got.Code != http.StatusOK || len(inward.Values(dbmDoorSentHeader)) != 0 || len(got.Header().Values(dbmDoorSentHeader)) != 0 {
		t.Fatalf("the browser's mark: answer %d, to the tool %q, back %q", got.Code, inward.Values(dbmDoorSentHeader), got.Header().Values(dbmDoorSentHeader))
	}
	f.setAnswer(func(*http.Request) string {
		return dbmRaw("200 OK", "Content-Type: application/json\r\n"+dbmDoorSentHeader+": 1\r\n", `{"ok":true}`)
	})
	got = dbmServe(f, dbmSentPage(f, w, http.MethodGet, "/api/v1/connections", nil))
	if got.Code != http.StatusOK || len(got.Header().Values(dbmDoorSentHeader)) != 0 {
		t.Fatalf("the tool's mark on its answer: %d %q", got.Code, got.Header().Values(dbmDoorSentHeader))
	}
	f.setAnswer(func(*http.Request) string {
		return dbmRaw("503 Service Unavailable", "Content-Type: application/json\r\nRetry-After: 7\r\n"+dbmDoorSentHeader+": 0\r\n", `{"error":{"code":"busy"}}`)
	})
	got = dbmServe(f, dbmSentPage(f, w, http.MethodPost, "/api/v1/connections", nil))
	if got.Code != http.StatusServiceUnavailable || got.Header().Get("X-CelikPanel-Door") != "" || len(got.Header().Values(dbmDoorSentHeader)) != 0 {
		t.Fatalf("the tool's own 503 with a mark: %d door %q mark %q", got.Code, got.Header().Get("X-CelikPanel-Door"), got.Header().Values(dbmDoorSentHeader))
	}
	_ = os.Remove(f.socket)
	got = dbmServe(f, dbmSentPage(f, w, http.MethodPost, "/api/v1/connections", browser))
	dbmAssertHold(t, f, w, got, dbmCodeNotAnswering, "")
}

// A hold the door answers before anything is sent (too many requests in
// flight for the window) carries no mark.
func TestDBManagerHoldBeforeSendingCarriesNoMark(t *testing.T) {
	f := newDBMFixture(t)
	w := f.open(t, doorCustomerID, 5, 6, nil)
	s := &f.panel.dbManager
	s.mu.Lock()
	s.windows[w.id].inFlight = dbmInFlightPerWindow
	s.mu.Unlock()
	got := dbmServe(f, dbmSentPage(f, w, http.MethodPost, "/api/v1/connections", nil))
	if got.Code != http.StatusTooManyRequests || dbmAnswerCode(got) != string(dbmCodeTooMany) || len(got.Header().Values(dbmDoorSentHeader)) != 0 || !f.live(w.id) {
		t.Fatalf("too many in flight: %d %s mark %q", got.Code, dbmAnswerCode(got), got.Header().Values(dbmDoorSentHeader))
	}
	if n, _, _ := f.reached(); n != 0 {
		t.Fatalf("the tool was reached %d times", n)
	}
}

// dbmKeptInstance is a fake instance that keeps its connections: the first
// request on a connection is answered and the connection kept; any later
// request on it is read and the connection closed without an answer.
type dbmKeptInstance struct {
	mu    sync.Mutex
	lines []dbmInwardLine
}

func (k *dbmKeptInstance) count(method, target string) int {
	k.mu.Lock()
	defer k.mu.Unlock()
	n := 0
	for _, line := range k.lines {
		if line.method == method && line.target == target {
			n++
		}
	}
	return n
}

func newDBMKeptInstance(t *testing.T) *dbmKeptInstance {
	t.Helper()
	dir, err := os.MkdirTemp("", "dbk")
	if err != nil {
		t.Fatal(err)
	}
	socket := filepath.Join(dir, "k.sock")
	listener, err := net.Listen("unix", socket)
	if err != nil {
		t.Fatal(err)
	}
	k := &dbmKeptInstance{}
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go func(conn net.Conn) {
				defer conn.Close()
				_ = conn.SetDeadline(time.Now().Add(10 * time.Second))
				reader := bufio.NewReader(conn)
				for served := 0; ; served++ {
					request, err := http.ReadRequest(reader)
					if err != nil {
						return
					}
					body, _ := io.ReadAll(request.Body)
					k.mu.Lock()
					k.lines = append(k.lines, dbmInwardLine{method: request.Method, target: request.RequestURI, body: string(body)})
					k.mu.Unlock()
					if served > 0 {
						return
					}
					_, _ = io.WriteString(conn, "HTTP/1.1 200 OK\r\nContent-Type: application/json\r\nContent-Length: 11\r\n\r\n{\"ok\":true}")
				}
			}(conn)
		}
	}()
	previous := dbManagerHTTPSocket
	dbManagerHTTPSocket = func(int64) string { return socket }
	t.Cleanup(func() {
		dbManagerHTTPSocket = previous
		_ = listener.Close()
		_ = os.RemoveAll(dir)
	})
	return k
}

// On a connection the door's transport kept from an earlier answer, the tool
// reads a request and closes: Go's transport sends a GET again on a new
// connection (it may repeat a read), so the read reaches the tool twice and
// the second answer passes with no mark; it does not send a POST again, so the
// change reaches the tool once and the hold says it was sent.
func TestDBManagerKeptConnectionClosedUnderARequest(t *testing.T) {
	for _, method := range []string{http.MethodGet, http.MethodPost} {
		t.Run(method, func(t *testing.T) {
			f := newDBMFixture(t)
			w := f.open(t, doorCustomerID, 5, 6, nil)
			k := newDBMKeptInstance(t)
			if warm := dbmServe(f, dbmSentPage(f, w, http.MethodGet, "/api/v1/state", nil)); warm.Code != http.StatusOK {
				t.Fatalf("the first request: %d %s", warm.Code, dbmAnswerCode(warm))
			}
			// Let the transport put the kept connection back before the next
			// request takes it.
			time.Sleep(200 * time.Millisecond)
			got := dbmServe(f, dbmSentPage(f, w, method, "/api/v1/connections", nil))
			if method == http.MethodGet {
				if got.Code != http.StatusOK || len(got.Header().Values(dbmDoorSentHeader)) != 0 || k.count(method, "/api/v1/connections") != 2 {
					t.Fatalf("a read on a kept connection: %d mark %q reached %d", got.Code, got.Header().Values(dbmDoorSentHeader), k.count(method, "/api/v1/connections"))
				}
				return
			}
			dbmAssertHold(t, f, w, got, dbmCodeNotAnswering, "1")
			if n := k.count(method, "/api/v1/connections"); n != 1 {
				t.Fatalf("the change reached the tool %d times, want 1", n)
			}
		})
	}
}
