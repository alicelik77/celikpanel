package main

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

// Slice S2b, fix round 4 (12 December 2026): what the second real-system
// step found, held by tests (design docs/DBMANAGER-JOIN-DESIGN.md, "As seen
// on real systems, 12 December 2026"). Test values only: no real binding,
// key, pass or password appears here, and none is printed.

// dbmCountedListener counts the door's listeners still open.
type dbmCountedListener struct {
	net.Listener
	once sync.Once
	open *atomic.Int32
}

func (l *dbmCountedListener) Close() error {
	l.once.Do(func() { l.open.Add(-1) })
	return l.Listener.Close()
}

// ---- point 1: the door closes after a removal and opens at the next install ----

// TestDBManagerDoorFollowsARemovalWithinOneBeat drives the door's own
// goroutine beat by beat: bound after the install; a removal beside the panel
// (the Agent called directly) closes the listener at the timer's next beat,
// one sweep period (30 s) after the last; the next install opens it again at
// the beat after it; a removal through the panel while a window is live ends
// that window first ("being changed") and closes the listener at once; at the
// panel's stop no listener and no goroutine of the door is left.
func TestDBManagerDoorFollowsARemovalWithinOneBeat(t *testing.T) {
	if dbmSweepEvery != 30*time.Second {
		t.Fatalf("the timer's beat is %s", dbmSweepEvery)
	}
	baseline := runtime.NumGoroutine()
	t.Setenv("CELIKPANEL_LISTEN", ":1923")
	swapDBManagerScreens(t, dbmStandInScreens)
	var mu sync.Mutex
	installed := true
	swapDBManagerInstalled(t, func(*Panel, context.Context) (bool, error) {
		mu.Lock()
		defer mu.Unlock()
		return installed, nil
	})
	setInstalled := func(value bool) {
		mu.Lock()
		defer mu.Unlock()
		installed = value
	}
	var open, bound atomic.Int32
	var last atomic.Value // the last listener's address
	swapDBToolsListener(t, func(string) (net.Listener, error) {
		listener, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			return nil, err
		}
		open.Add(1)
		bound.Add(1)
		last.Store(listener.Addr().String())
		return &dbmCountedListener{Listener: listener, open: &open}, nil
	}, func(server *http.Server, listener net.Listener) error { return server.Serve(listener) })
	reachable := func() bool {
		conn, err := net.DialTimeout("tcp", last.Load().(string), time.Second)
		if err != nil {
			return false
		}
		_ = conn.Close()
		return true
	}
	// The timer's waits: every beat's wait is one sweep period; the test lets
	// each beat go and knows when the loop waits again (the beat's work done).
	beats := make(chan struct{})
	var waiting atomic.Int32
	var otherWait atomic.Bool
	original := dbmWait
	swapDBMVar(t, &dbmWait, func(quit <-chan struct{}, d time.Duration) bool {
		if d != dbmSweepEvery {
			otherWait.Store(true)
			return original(quit, d)
		}
		waiting.Add(1)
		select {
		case <-quit:
			return false
		case <-beats:
			return true
		}
	})
	beat := func() {
		t.Helper()
		before := waiting.Load()
		select {
		case beats <- struct{}{}:
		case <-time.After(5 * time.Second):
			t.Fatal("the door's timer is not waiting for its beat")
		}
		waitFor(t, "the beat's work", func() bool { return waiting.Load() == before+1 })
	}
	p := &Panel{}
	startDBMDoorAndWait(t, p, doorTLSConfig(t), true)
	waitFor(t, "the timer's first wait", func() bool { return waiting.Load() == 1 })
	if view := p.dbManagerListenerView(); view.State != dbmListenerListening || open.Load() != 1 || !reachable() {
		t.Fatalf("installed at the start: %+v open %d", view, open.Load())
	}

	// Removed beside the panel: nothing changes before the beat, the beat
	// closes the listener.
	setInstalled(false)
	if view := p.dbManagerListenerView(); view.State != dbmListenerListening {
		t.Fatalf("closed before the beat: %+v", view)
	}
	beat()
	if view := p.dbManagerListenerView(); view.State == dbmListenerListening || view.Code != "DBM_OFF" || open.Load() != 0 || reachable() {
		t.Fatalf("the beat after the removal: %+v open %d", view, open.Load())
	}
	// Still removed: the next beats bind nothing.
	beat()
	if open.Load() != 0 || bound.Load() != 1 {
		t.Fatalf("bound while removed: open %d bound %d", open.Load(), bound.Load())
	}

	// Installed again: the next beat opens it (no panel restart).
	setInstalled(true)
	beat()
	if view := p.dbManagerListenerView(); view.State != dbmListenerListening || open.Load() != 1 || bound.Load() != 2 || !reachable() {
		t.Fatalf("installed again: %+v open %d bound %d", view, open.Load(), bound.Load())
	}

	// Removed through the panel while a window is live: the window ends
	// first, as before, and the listener closes when the removal returns.
	fakes := &dbmFakes{}
	s := &p.dbManager
	s.mu.Lock()
	s.seams.ender = fakes
	s.windows = map[string]*dbmWindow{"w1": {id: "w1", live: true, binding: "test-binding", keyHash: "test-key-hash",
		target: dbmTarget{Subscription: dbmTestSubscription}}}
	s.mu.Unlock()
	cause := func() string {
		s.mu.Lock()
		defer s.mu.Unlock()
		return string(s.ended["test-key-hash"].cause)
	}
	var resp transport.UninstallServiceResponse
	endedFirst := false
	if err := p.dbmRemovalCall(context.Background(), &resp, func(context.Context, *transport.UninstallServiceResponse) error {
		endedFirst = !s.windowKept("w1") && cause() == string(dbmCodeToolChanging)
		setInstalled(false)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if !endedFirst || cause() != string(dbmCodeToolChanging) || !fakes.endedBinding("test-binding") {
		t.Fatalf("the window did not end first: ended first %v cause %q", endedFirst, cause())
	}
	if view := p.dbManagerListenerView(); view.State == dbmListenerListening || view.Code != "DBM_OFF" || open.Load() != 0 || reachable() {
		t.Fatalf("after the removal through the panel: %+v open %d", view, open.Load())
	}
	beat()
	if open.Load() != 0 || bound.Load() != 2 {
		t.Fatalf("bound after the removal: open %d bound %d", open.Load(), bound.Load())
	}
	if otherWait.Load() {
		t.Fatal("the door's timer waited another time than its beat")
	}

	// The panel's stop: no listener, no goroutine of the door is left.
	setInstalled(true)
	beat()
	if open.Load() != 1 {
		t.Fatalf("not bound before the stop: open %d", open.Load())
	}
	p.closeDBManagerDoor(context.Background())
	dbmSettle(p)
	if open.Load() != 0 {
		t.Fatalf("a listener outlived the panel's stop: open %d", open.Load())
	}
	deadline := time.Now().Add(5 * time.Second)
	for runtime.NumGoroutine() > baseline {
		if time.Now().After(deadline) {
			buf := make([]byte, 1<<16)
			t.Fatalf("goroutines %d, before the door %d\n%s", runtime.NumGoroutine(), baseline, buf[:runtime.Stack(buf, true)])
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// dbmTurnedOffAnswer: a 410 with the door's "turned off" code.
func dbmTurnedOffAnswer(recorder *httptest.ResponseRecorder) bool {
	return recorder.Code == http.StatusGone && dbmAnswerCode(recorder) == string(dbmCodeTurnedOff) && recorder.Header().Get("X-CelikPanel-Door") == "1"
}

// TestDBManagerDialAfterARemovalBesideThePanelIsTurnedOff: between a removal
// beside the panel and the timer's next beat, a live window's request whose
// dial finds no instance is answered "turned off" (the door's own answer for
// a tool that is not installed), never a wait or "not answering"; its window
// and every other window end, and the door closes at once. The proxied
// request and the activity report alike. A read of the installation that
// failed, a tool partly installed and a tool still installed keep the dial's
// own counting (first "not answering", then "not reachable").
func TestDBManagerDialAfterARemovalBesideThePanelIsTurnedOff(t *testing.T) {
	for _, path := range []string{"/api/v1/connections", dbmActivityPath} {
		f := newDBMFixture(t)
		l := &f.panel.dbManager.listener
		l.mu.Lock()
		l.config = doorTLSConfig(t)
		l.mu.Unlock()
		var reads atomic.Int32
		swapDBManagerInstalled(t, func(*Panel, context.Context) (bool, error) { reads.Add(1); return false, nil })
		w := f.open(t, doorCustomerID, 5, 6, nil)
		other := f.open(t, doorCustomerID, 7, 8, nil)
		method := http.MethodGet
		if path == dbmActivityPath {
			method = http.MethodPost
			f.fakes.touchErr = &dbmControlError{dbmControlNotConnected}
		}
		_ = os.Remove(f.socket)
		started := time.Now()
		got := f.fetch(w, method, path, nil)
		if !dbmTurnedOffAnswer(got) || time.Since(started) > 5*time.Second {
			t.Fatalf("%s: %d %s after %s", path, got.Code, dbmAnswerCode(got), time.Since(started))
		}
		dbmSettle(f.panel)
		if f.live(w.id) || f.live(other.id) || reads.Load() != 1 {
			t.Fatalf("%s: windows live %v %v, reads %d", path, f.live(w.id), f.live(other.id), reads.Load())
		}
		if view := f.panel.dbManagerListenerView(); view.State == dbmListenerListening || view.Code != "DBM_OFF" {
			t.Fatalf("%s: the door did not close: %+v", path, view)
		}
		// The ended key's next request reads the same cause.
		if code, cause := f.endedPage(t, w); code != http.StatusGone || cause != string(dbmCodeTurnedOff) {
			t.Fatalf("%s: the ended key reads %d %s", path, code, cause)
		}
	}

	for name, read := range map[string]func(*Panel, context.Context) (bool, error){
		"the read failed": func(*Panel, context.Context) (bool, error) { return false, errors.New("the Agent is not connected") },
		"partly installed": func(*Panel, context.Context) (bool, error) {
			return false, &dbmInstallStateError{code: "DBM_PARTLY_INSTALLED"}
		},
		"still installed": func(*Panel, context.Context) (bool, error) { return true, nil },
	} {
		f := newDBMFixture(t)
		swapDBManagerInstalled(t, read)
		w := f.open(t, doorCustomerID, 5, 6, nil)
		_ = os.Remove(f.socket)
		if first := f.fetch(w, http.MethodGet, "/api/v1/connections", nil); first.Code != http.StatusServiceUnavailable ||
			dbmAnswerCode(first) != string(dbmCodeNotAnswering) || !f.live(w.id) {
			t.Fatalf("%s, the first failed dial: %d %s", name, first.Code, dbmAnswerCode(first))
		}
		if second := f.fetch(w, http.MethodGet, "/api/v1/connections", nil); second.Code != http.StatusGone ||
			dbmAnswerCode(second) != string(dbmCodeNotReachable) || f.live(w.id) {
			t.Fatalf("%s, the second failed dial: %d %s", name, second.Code, dbmAnswerCode(second))
		}
		if view := f.panel.dbManagerListenerView(); view.State != dbmListenerListening {
			t.Fatalf("%s: the door closed: %+v", name, view)
		}
	}
}

// TestDBManagerDialsShareOneReadOfTheInstallation: windows whose dials fail
// at the same moment share one Agent read; each is answered "turned off".
func TestDBManagerDialsShareOneReadOfTheInstallation(t *testing.T) {
	f := newDBMFixture(t)
	var reads atomic.Int32
	release := make(chan struct{})
	swapDBManagerInstalled(t, func(*Panel, context.Context) (bool, error) {
		reads.Add(1)
		<-release
		return false, nil
	})
	windows := []dbmWin{f.open(t, doorCustomerID, 5, 6, nil), f.open(t, doorCustomerID, 7, 8, nil), f.open(t, doorCustomerID, 9, 10, nil)}
	_ = os.Remove(f.socket)
	answers := make([]*httptest.ResponseRecorder, len(windows))
	var wg sync.WaitGroup
	for i, w := range windows {
		wg.Add(1)
		go func(i int, w dbmWin) {
			defer wg.Done()
			answers[i] = f.fetch(w, http.MethodGet, "/api/v1/connections", nil)
		}(i, w)
	}
	waitFor(t, "the first read", func() bool { return reads.Load() == 1 })
	time.Sleep(200 * time.Millisecond)
	close(release)
	wg.Wait()
	dbmSettle(f.panel)
	for i, answer := range answers {
		if !dbmTurnedOffAnswer(answer) {
			t.Fatalf("window %d: %d %s", i, answer.Code, dbmAnswerCode(answer))
		}
	}
	if reads.Load() != 1 {
		t.Fatalf("reads %d", reads.Load())
	}
}

// TestDBManagerPassAfterARemovalBesideThePanelIsOff: an Open pressed between
// a removal beside the panel and the timer's next beat is told the tool is
// not installed (the Agent's own DBM_OFF at Prepare), without a wait.
func TestDBManagerPassAfterARemovalBesideThePanelIsOff(t *testing.T) {
	b := newDBMPartB(t)
	b.agent.set(func(a *dbmFakeAgent) {
		a.prepare = func() (transport.DBManagerResponse, error) {
			return transport.DBManagerResponse{Code: string(dbmCodeOff), Kind: transport.DBManagerKindPrerequisite, Detail: "the database tool is not installed"}, nil
		}
	})
	started := time.Now()
	got := b.passRequest(doorCustomerID, "", http.MethodPost, dbmTDomain, dbmTMaria, "")
	if got.Code == http.StatusOK || dbmPassCode(got) != string(dbmCodeOff) || time.Since(started) > 5*time.Second {
		t.Fatalf("pass: %d %s after %s", got.Code, dbmPassCode(got), time.Since(started))
	}
}

// ---- point 2: the door gives up on an instance at one stated time ----

// TestDBManagerGivesUpAtOneTime: the door's deadline for one proxied request
// is 345 s, above the tool's longest answer (330 s); it is the one time at
// which the door gives up: through the door's real server, on HTTP/1.1 and
// HTTP/2, an answer that comes before it arrives, and a frozen instance is
// answered "not answering" at the deadline, not before it and not long
// after. The deadline is shortened for the test through its own variable;
// the listener's read deadline follows it (newDBManagerDoorServer).
func TestDBManagerGivesUpAtOneTime(t *testing.T) {
	if dbmProxyDeadline != 345*time.Second || dbmProxyDeadline <= 330*time.Second {
		t.Fatalf("the door's deadline is %s", dbmProxyDeadline)
	}
	const deadline = 800 * time.Millisecond
	swapDBMVar(t, &dbmProxyDeadline, deadline)
	f := newDBMFixture(t)
	config := doorTLSConfig(t)
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.RemoteAddr = doorClient
		f.manager.ServeHTTP(w, r)
	})
	server := newDBManagerDoorServer("127.0.0.1:0", handler)
	// The listener's own deadlines are checked after the behaviour: with Go
	// 1.26.5 a shorter read deadline did not cut a request whose body was read
	// (checked 12 December 2026), and this check keeps them above the door's.
	defer func() {
		if server.ReadTimeout <= deadline || server.WriteTimeout <= deadline {
			t.Fatalf("read %s write %s", server.ReadTimeout, server.WriteTimeout)
		}
	}()
	server.TLSConfig = config.Clone()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = server.ServeTLS(listener, "", "") }()
	t.Cleanup(func() { _ = server.Close() })
	frozen := make(chan struct{})
	t.Cleanup(func() { close(frozen) })

	for _, version := range []int{1, 2} {
		transportFor := &http.Transport{
			TLSClientConfig:   &tls.Config{InsecureSkipVerify: true, ServerName: doorHost},
			ForceAttemptHTTP2: version == 2,
		}
		if version == 1 {
			transportFor.TLSNextProto = map[string]func(string, *tls.Conn) http.RoundTripper{}
		}
		client := &http.Client{Transport: transportFor}
		w := f.open(t, doorCustomerID, int64(5+version), 6, nil)
		send := func() (*http.Response, string, time.Duration) {
			t.Helper()
			request, _ := http.NewRequest(http.MethodGet, "https://"+listener.Addr().String()+"/api/v1/connections", nil)
			request.Host = doorHost + ":1925"
			for name, value := range map[string]string{dbmWindowHeader: w.key, "Sec-Fetch-Site": "same-origin", "Sec-Fetch-Mode": "cors", "Sec-Fetch-Dest": "empty"} {
				request.Header.Set(name, value)
			}
			for _, cookie := range w.cookies(f) {
				request.AddCookie(cookie)
			}
			started := time.Now()
			resp, err := client.Do(request)
			if err != nil {
				t.Fatalf("HTTP/%d: %v", version, err)
			}
			body, _ := io.ReadAll(resp.Body)
			_ = resp.Body.Close()
			if resp.ProtoMajor != version {
				t.Fatalf("spoken HTTP/%d, wanted HTTP/%d", resp.ProtoMajor, version)
			}
			return resp, string(body), time.Since(started)
		}
		// An answer before the deadline arrives.
		f.setAnswer(func(*http.Request) string {
			time.Sleep(deadline / 2)
			return dbmRaw("200 OK", "Content-Type: application/json\r\n", `{"ok":true}`)
		})
		if resp, body, took := send(); resp.StatusCode != http.StatusOK || body != `{"ok":true}` || took < deadline/2 {
			t.Fatalf("HTTP/%d, an answer before the deadline: %d after %s", version, resp.StatusCode, took)
		}
		// A frozen instance: "not answering" at the deadline.
		f.setAnswer(func(*http.Request) string {
			<-frozen
			return ""
		})
		resp, body, took := send()
		var answer dbmErrorBody
		if resp.StatusCode != http.StatusServiceUnavailable || json.Unmarshal([]byte(body), &answer) != nil || answer.Error.Code != dbmCodeNotAnswering {
			t.Fatalf("HTTP/%d, a frozen instance: %d %s", version, resp.StatusCode, body)
		}
		if took < deadline || took > deadline+3*time.Second {
			t.Fatalf("HTTP/%d: the door gave up after %s, its deadline is %s", version, took, deadline)
		}
		client.CloseIdleConnections()
	}
}

// ---- point 5: a window's key beside a door cookie made for no such window ----

// TestDBManagerKeyBesideAnotherCookieEndsTheWindow: a request with a live
// window's key and a door cookie the door made for another Open (a real
// cookie, not that window's) is refused 403 DBM_ENDED_OTHER_SIGNIN and ends
// that window: only someone who already holds the key can send it, and a key
// that turns up beside a wrong cookie is treated as taken (design B.9). The
// instance is not reached. TestDBManagerOverRule's row "another set's cookie"
// holds the same for a made-up cookie.
func TestDBManagerKeyBesideAnotherCookieEndsTheWindow(t *testing.T) {
	f := newDBMFixture(t)
	w := f.open(t, doorCustomerID, 5, 6, nil)
	other := f.open(t, doorCustomerID, 7, 8, nil)
	if w.set == nil || other.set == nil || w.set.Value == other.set.Value {
		t.Fatal("the two Opens share their door cookie")
	}
	reachedBefore, _, _ := f.reached()
	taken := w
	taken.set = other.set
	got := f.fetch(taken, http.MethodGet, "/api/v1/connections", nil)
	if got.Code != http.StatusForbidden || dbmAnswerCode(got) != string(dbmCodeOtherSignin) || f.live(w.id) {
		t.Fatalf("%d %s, window live %v", got.Code, dbmAnswerCode(got), f.live(w.id))
	}
	if reachedAfter, _, _ := f.reached(); reachedAfter != reachedBefore {
		t.Fatal("the instance was reached")
	}
	if !f.live(other.id) {
		t.Fatal("the other Open's window ended")
	}
}
