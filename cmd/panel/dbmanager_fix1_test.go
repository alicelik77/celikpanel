package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

// Slice S2b, fix round 1 (11 December 2026): what the two reviews found, held
// by tests (design docs/DBMANAGER-JOIN-DESIGN.md, the "as built" note of 11
// December 2026). Test values only: no real binding, key, pass or password
// appears here, and none is printed.

// dbmNothingHeld: the door's lock is free and no Prepare, stop call or end
// worker of the subscription is still marked as under way.
func dbmNothingHeld(t *testing.T, s *dbManagerState, subscription int64) {
	t.Helper()
	if !s.mu.TryLock() {
		t.Fatal("the door's lock is still held")
	}
	defer s.mu.Unlock()
	if len(s.flights) != 0 {
		t.Fatalf("a Prepare is still counted: flights %d", len(s.flights))
	}
	if sub, ok := s.subs[subscription]; ok {
		if sub.prepares != 0 || sub.working || (sub.stop != nil && sub.stop.calling) {
			t.Fatalf("still under way: prepares %d working %v calling %v", sub.prepares, sub.working, sub.stop != nil && sub.stop.calling)
		}
	}
}

// ---- decision 1: the door is bound exactly while the tool is installed ----

func TestDBManagerDoorFollowsTheToolsInstallation(t *testing.T) {
	t.Setenv("CELIKPANEL_LISTEN", ":1923")
	swapDBManagerScreens(t, dbmStandInScreens)
	var mu sync.Mutex
	installed, readErr := true, error(nil)
	swapDBManagerInstalled(t, func(*Panel, context.Context) (bool, error) {
		mu.Lock()
		defer mu.Unlock()
		return installed, readErr
	})
	setInstalled := func(value bool, err error) {
		mu.Lock()
		defer mu.Unlock()
		installed, readErr = value, err
	}
	var listeners []net.Listener
	swapDBToolsListener(t, func(string) (net.Listener, error) {
		listener, err := net.Listen("tcp", "127.0.0.1:0")
		if err == nil {
			mu.Lock()
			listeners = append(listeners, listener)
			mu.Unlock()
		}
		return listener, err
	}, func(server *http.Server, listener net.Listener) error { return server.Serve(listener) })
	bound := func() int {
		mu.Lock()
		defer mu.Unlock()
		return len(listeners)
	}
	reachable := func() bool {
		mu.Lock()
		address := listeners[len(listeners)-1].Addr().String()
		mu.Unlock()
		conn, err := net.DialTimeout("tcp", address, time.Second)
		if err != nil {
			return false
		}
		_ = conn.Close()
		return true
	}
	p := &Panel{}
	startDBMDoorAndWait(t, p, doorTLSConfig(t), true)
	t.Cleanup(func() { p.closeDBManagerDoor(context.Background()) })
	if view := p.dbManagerListenerView(); view.State != dbmListenerListening || bound() != 1 || !reachable() {
		t.Fatalf("installed at the start: %+v", view)
	}
	var stops atomic.Int32
	failing := atomic.Bool{}
	swapDBMVar(t, &dbmStopInstancesCall, func(*Panel, context.Context) (transport.DBManagerResponse, error) {
		stops.Add(1)
		if failing.Load() {
			return transport.DBManagerResponse{}, errors.New("the Agent is not listening yet")
		}
		return transport.DBManagerResponse{OK: true}, nil
	})
	var resp transport.UninstallServiceResponse

	// A removal that failed leaves the door as it was; while it runs, the
	// "being turned off" mark refuses Opens.
	marked := false
	err := p.dbmRemovalCall(context.Background(), &resp, func(context.Context, *transport.UninstallServiceResponse) error {
		marked = p.dbManager.removingNow()
		return errors.New("the Agent refused the removal")
	})
	if err == nil || !marked || p.dbManager.removingNow() {
		t.Fatalf("a failed removal: err %v marked %v still marked %v", err, marked, p.dbManager.removingNow())
	}
	if view := p.dbManagerListenerView(); view.State != dbmListenerListening || !reachable() {
		t.Fatalf("after a failed removal: %+v", view)
	}

	// The removal went through: the listener closes, the door is off.
	err = p.dbmRemovalCall(context.Background(), &resp, func(context.Context, *transport.UninstallServiceResponse) error {
		setInstalled(false, nil)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if view := p.dbManagerListenerView(); view.State == dbmListenerListening || view.Code != "DBM_OFF" || reachable() {
		t.Fatalf("after the removal: %+v reachable %v", view, reachable())
	}
	// The timer reads "not installed": nothing binds, nothing is stopped.
	p.dbmTick(time.Now())
	if view := p.dbManagerListenerView(); view.Code != "DBM_OFF" || bound() != 1 || stops.Load() != 0 {
		t.Fatalf("a tick while not installed: %+v bound %d stops %d", view, bound(), stops.Load())
	}

	// Turned on again: the timer stops every instance first, then binds; a
	// stop that fails binds nothing.
	setInstalled(true, nil)
	failing.Store(true)
	p.dbmTick(time.Now())
	if view := p.dbManagerListenerView(); view.State == dbmListenerListening || view.Code != "DBM_STARTING" || bound() != 1 || stops.Load() != 1 {
		t.Fatalf("installed, the stop failed: %+v bound %d stops %d", view, bound(), stops.Load())
	}
	failing.Store(false)
	p.dbmTick(time.Now())
	if view := p.dbManagerListenerView(); view.State != dbmListenerListening || bound() != 2 || stops.Load() != 2 || !reachable() {
		t.Fatalf("installed again: %+v bound %d stops %d", view, bound(), stops.Load())
	}

	// Listening: a read that failed closes nothing; "not installed" ends
	// every window with its end call and closes the door.
	setInstalled(false, errors.New("unreadable"))
	p.dbmTick(time.Now())
	if view := p.dbManagerListenerView(); view.State != dbmListenerListening || !reachable() {
		t.Fatalf("a failed read closed the door: %+v", view)
	}
	fakes := &dbmFakes{}
	s := &p.dbManager
	s.mu.Lock()
	s.seams.ender = fakes
	s.windows = map[string]*dbmWindow{"w1": {id: "w1", live: true, binding: "test-binding", target: dbmTarget{Subscription: dbmTestSubscription}}}
	s.mu.Unlock()
	setInstalled(false, nil)
	p.dbmTick(time.Now())
	if view := p.dbManagerListenerView(); view.State == dbmListenerListening || view.Code != "DBM_OFF" || reachable() {
		t.Fatalf("not installed while listening: %+v", view)
	}
	if s.windowKept("w1") || !fakes.endedBinding("test-binding") {
		t.Fatal("a window outlived the tool, or its end call was not sent")
	}
}

// Opens are refused while the tool is being turned off.
func TestDBManagerRemovalRefusesOpens(t *testing.T) {
	b := newDBMPartB(t)
	pass := b.pass(t, doorCustomerID, dbmTDomain, dbmTMaria)
	b.panel.dbManager.beginRemoving()
	if got := b.passRequest(doorCustomerID, "", http.MethodPost, dbmTDomain, dbmTMaria, ""); got.Code != http.StatusConflict || dbmPassCode(got) != string(dbmCodeRemoving) {
		t.Fatalf("pass while removing: %d %s", got.Code, dbmPassCode(got))
	}
	if got := b.enter(pass.Pass, doorCustomerID, nil, nil); got.Code != http.StatusConflict || dbmAnswerCode(got) != string(dbmCodeRemoving) {
		t.Fatalf("enter while removing: %d %s", got.Code, dbmAnswerCode(got))
	}
	b.panel.dbmAfterRemoval(false)
	if b.panel.dbManager.removingNow() {
		t.Fatal("the mark outlived a failed removal")
	}
	b.openReal(t, doorCustomerID, dbmTDomain, dbmTMaria)
}

// ---- decision 2: the panel's stop closes the door, bounded ----

func TestDBManagerPanelStopOrder(t *testing.T) {
	swapDBMVar(t, &dbmDoorCloseBound, 300*time.Millisecond)
	swapDBMVar(t, &dbmCleanStopDeadline, 200*time.Millisecond)
	var asked atomic.Int32
	release := make(chan struct{})
	hang := atomic.Bool{}
	swapDBMVar(t, &dbmStopInstancesCall, func(*Panel, context.Context) (transport.DBManagerResponse, error) {
		asked.Add(1)
		if hang.Load() {
			// An Agent that answers nothing and ignores every deadline.
			<-release
		}
		return transport.DBManagerResponse{OK: true}, nil
	})
	t.Cleanup(func() { close(release) })
	newPanel := func() *Panel {
		p := &Panel{}
		p.dbManager.listener.config = doorTLSConfig(t)
		return p
	}
	// The stop signal: the 1925 door closes beside the panel's own shutdown,
	// and the clean stop was asked before the panel's process goes on.
	p := newPanel()
	stop := make(chan struct{})
	close(stop)
	err := p.panelStopOrder(stop, func() error {
		waitFor(t, "the door closing", func() bool {
			l := &p.dbManager.listener
			l.mu.Lock()
			defer l.mu.Unlock()
			return l.stopping
		})
		return nil
	})
	if err != nil || asked.Load() != 1 {
		t.Fatalf("stop: err %v asked %d", err, asked.Load())
	}
	// An Agent that never answers holds the panel's stop no longer than the
	// bound and a second.
	hang.Store(true)
	p = newPanel()
	started := time.Now()
	if err := p.panelStopOrder(stop, func() error { return nil }); err != nil {
		t.Fatal(err)
	}
	if took := time.Since(started); took > dbmDoorCloseBound+3*time.Second || asked.Load() != 2 {
		t.Fatalf("a hung Agent held the stop %v (asked %d)", took, asked.Load())
	}
	// The panel's server failed without a stop: the error at once, no close.
	hang.Store(false)
	p = newPanel()
	// (never is not closed: the panel exits after a failed server.)
	never := make(chan struct{})
	failed := errors.New("the panel's server failed")
	started = time.Now()
	if err := p.panelStopOrder(never, func() error { return failed }); !errors.Is(err, failed) || time.Since(started) > time.Second || asked.Load() != 2 {
		t.Fatalf("a failed server: %v asked %d", err, asked.Load())
	}
}

// ---- decision 4: one safety stop ----

// dbmGateRegistrar holds the first registration after it connected, until
// its gate opens; later ones pass.
type dbmGateRegistrar struct {
	inner   *dbmFakes
	entered chan struct{}
	gate    chan struct{}
	once    sync.Once
}

func (g *dbmGateRegistrar) Register(ctx context.Context, registration dbmRegistration) error {
	if err := g.inner.Register(ctx, registration); err != nil {
		return err
	}
	if registration.Connected != nil {
		registration.Connected()
	}
	first := false
	g.once.Do(func() { first = true })
	if first {
		close(g.entered)
		<-g.gate
	}
	return nil
}

// A confirmed stop covers the ends of bindings registered before it; a
// window opened after it is ended only by its own causes: one stop, and the
// later window lives.
func TestDBManagerOneSafetyStopCoversOnlyEarlierBindings(t *testing.T) {
	f, stops := newDBMEnds(t)
	var mu sync.Mutex
	var sent []string
	swapDBMVar(t, &dbmEndCall, func(_ context.Context, _ int64, binding string) (dbmEndAnswer, error) {
		mu.Lock()
		defer mu.Unlock()
		sent = append(sent, binding)
		// Never confirmed: an end that is not covered would stop again.
		return dbmEndAnswer{Ended: 0}, nil
	})
	gate := &dbmGateRegistrar{inner: f.fakes, entered: make(chan struct{}), gate: make(chan struct{})}
	f.panel.dbManager.seams.registrar = gate
	pass := f.mintDBM(t, doorAdminID, 5, 6)
	done := make(chan *httptest.ResponseRecorder, 1)
	go func() { done <- f.enter(pass, doorAdminID, nil, nil) }()
	<-gate.entered
	// The first window is registering: a safety stop of its subscription.
	f.panel.dbmStopForSafety(dbmTestSubscription)
	if stops.count() != 1 || f.panel.dbManager.stopOwed(dbmTestSubscription) {
		t.Fatalf("the stop: %d, owed %v", stops.count(), f.panel.dbManager.stopOwed(dbmTestSubscription))
	}
	// A second Open after the stop.
	second := f.open(t, doorAdminID, 7, 8, nil)
	close(gate.gate)
	if entered := <-done; entered.Code == http.StatusSeeOther {
		t.Fatal("a window registering through the stop was opened")
	}
	dbmSettle(f.panel)
	mu.Lock()
	ends := append([]string(nil), sent...)
	mu.Unlock()
	if stops.count() != 1 || !f.live(second.id) || len(ends) != 0 {
		t.Fatalf("stops %d, second live %v, end calls %d", stops.count(), f.live(second.id), len(ends))
	}
	dbmNothingHeld(t, &f.panel.dbManager, dbmTestSubscription)
}

// ---- decision 6: trailers, panics, records left registering, unnamed ----

// No trailer of the tool's answer reaches the browser, announced or not.
func TestDBManagerTrailersNeverReachTheBrowser(t *testing.T) {
	f := newDBMFixture(t)
	w := f.open(t, doorAdminID, 5, 6, nil)
	f.setAnswer(func(*http.Request) string {
		return "HTTP/1.1 200 OK\r\nContent-Type: application/json\r\nTransfer-Encoding: chunked\r\nTrailer: X-Tool-Trailer\r\nConnection: close\r\n\r\n" +
			"2\r\n{}\r\n0\r\nX-Tool-Trailer: from-the-tool\r\nX-Tool-Unannounced: from-the-tool\r\n\r\n"
	})
	server := httptest.NewTLSServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		r.RemoteAddr, r.Host = doorClient, doorHost+":1925"
		f.manager.ServeHTTP(rw, r)
	}))
	defer server.Close()
	request, err := http.NewRequest(http.MethodGet, server.URL+"/api/v1/connections", nil)
	if err != nil {
		t.Fatal(err)
	}
	for name, value := range map[string]string{dbmWindowHeader: w.key, "Sec-Fetch-Site": "same-origin", "Sec-Fetch-Mode": "cors", "Sec-Fetch-Dest": "empty"} {
		request.Header.Set(name, value)
	}
	for _, cookie := range w.cookies(f) {
		request.AddCookie(cookie)
	}
	response, err := server.Client().Do(request)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(response.Body)
	response.Body.Close()
	if response.StatusCode != http.StatusOK || string(body) != "{}" {
		t.Fatalf("the answer: %d %q", response.StatusCode, body)
	}
	if len(response.Trailer) != 0 || response.Header.Get("Trailer") != "" {
		t.Fatalf("trailers reached the browser: %d", len(response.Trailer))
	}
	for name := range response.Header {
		if strings.HasPrefix(strings.ToLower(name), "x-tool-") {
			t.Fatalf("%s reached the browser", name)
		}
	}
	// The same through a recorder: nothing in the header after the body.
	recorder := f.fetch(w, http.MethodGet, "/api/v1/connections", nil)
	if result := recorder.Result(); len(result.Trailer) != 0 {
		t.Fatalf("trailers in the recorded answer: %d", len(result.Trailer))
	}
	for name := range recorder.Header() {
		if strings.HasPrefix(name, http.TrailerPrefix) || strings.HasPrefix(strings.ToLower(name), "x-tool-") {
			t.Fatalf("%s in the recorded answer", name)
		}
	}
}

type dbmPanicStopper struct{}

func (dbmPanicStopper) Stop(context.Context, int64) error { panic("the stop exploded") }

type dbmPanicRegistrar struct {
	mu      sync.Mutex
	binding string
}

func (r *dbmPanicRegistrar) Register(_ context.Context, registration dbmRegistration) error {
	r.mu.Lock()
	r.binding = registration.Binding
	r.mu.Unlock()
	panic("the registration exploded")
}

// A panic in each Agent or control call is a failed call: it never leaves a
// Prepare counted, a stop marked as under way or unasked, an end worker
// marked, or the door's lock held; the panel answers on.
func TestDBManagerAgentPanicsLeaveNothingHeld(t *testing.T) {
	t.Run("Prepare", func(t *testing.T) {
		b := newDBMPartB(t)
		b.agent.set(func(a *dbmFakeAgent) {
			a.prepare = func() (transport.DBManagerResponse, error) { panic("the Prepare exploded") }
		})
		got := b.passRequest(doorCustomerID, "", http.MethodPost, dbmTDomain, dbmTMaria, "")
		if got.Code != http.StatusServiceUnavailable || got.Header().Get("Retry-After") == "" {
			t.Fatalf("pass: %d %s", got.Code, dbmPassCode(got))
		}
		dbmSettle(b.panel)
		dbmNothingHeld(t, &b.panel.dbManager, dbmTestSubscription)
		b.agent.set(func(a *dbmFakeAgent) {
			a.prepare = func() (transport.DBManagerResponse, error) { return dbmTestPrepared(), nil }
		})
		b.pass(t, doorCustomerID, dbmTDomain, dbmTMaria)
	})
	t.Run("Stop", func(t *testing.T) {
		f, stops := newDBMEnds(t)
		f.panel.dbManager.seams.stopper = dbmPanicStopper{}
		f.panel.dbmStopForSafety(dbmTestSubscription)
		dbmSettle(f.panel)
		dbmNothingHeld(t, &f.panel.dbManager, dbmTestSubscription)
		if view := f.panel.dbManager.stopView(dbmTestSubscription); !view.Owed || view.Reason != dbmAgentNotAnswering {
			t.Fatalf("a panicked stop: %+v", view)
		}
		f.panel.dbManager.seams.stopper = stops
		f.panel.dbmStopsDue(time.Now())
		dbmSettle(f.panel)
		if stops.count() != 1 || f.panel.dbManager.stopOwed(dbmTestSubscription) {
			t.Fatal("the owed stop was not asked again")
		}
	})
	t.Run("StopInstances", func(t *testing.T) {
		swapDBMVar(t, &dbmStopInstancesCall, func(*Panel, context.Context) (transport.DBManagerResponse, error) {
			panic("StopInstances exploded")
		})
		p := &Panel{}
		l := &p.dbManager.listener
		l.started, l.config = true, doorTLSConfig(t)
		now := time.Now()
		if p.dbmStartStop(now, now) {
			t.Fatal("a panicked stop counted as done")
		}
		if view := p.dbManagerListenerView(); view.Code != "DBM_STARTING" || view.Reason != dbmAgentNotAnswering {
			t.Fatalf("after a panicked stop: %+v", view)
		}
		p.dbmCleanStop(context.Background())
		dbmNothingHeld(t, &p.dbManager, dbmTestSubscription)
	})
	t.Run("installed read", func(t *testing.T) {
		t.Setenv("CELIKPANEL_LISTEN", ":1923")
		swapDBManagerScreens(t, dbmStandInScreens)
		swapDBManagerInstalled(t, func(*Panel, context.Context) (bool, error) { panic("the state read exploded") })
		p := &Panel{}
		l := &p.dbManager.listener
		l.started, l.config, l.stopped, l.state = true, doorTLSConfig(t), true, dbmListenerClosed
		if view := p.bindDBManagerDoor(); view.State == dbmListenerListening || view.Code != "DBM_STATE_UNKNOWN" {
			t.Fatalf("after a panicked read: %+v", view)
		}
		l.mu.Lock()
		binding := l.binding
		l.mu.Unlock()
		if binding {
			t.Fatal("the bind is still marked as under way")
		}
	})
	t.Run("End", func(t *testing.T) {
		f, stops := newDBMEnds(t)
		swapDBMVar(t, &dbmEndCall, func(context.Context, int64, string) (dbmEndAnswer, error) { panic("the end exploded") })
		w := f.open(t, doorAdminID, 5, 6, nil)
		f.panel.dbManager.endWindow(w.id, dbmCodeIdle, 30)
		dbmSettle(f.panel)
		// Never confirmed: the stop, as for any end that is not.
		if stops.count() != 1 {
			t.Fatalf("stops %d", stops.count())
		}
		dbmNothingHeld(t, &f.panel.dbManager, dbmTestSubscription)
	})
	t.Run("Touch", func(t *testing.T) {
		f, _ := newDBMEnds(t)
		f.panel.dbManager.seams.toucher = dbmPanelToucher{p: f.panel}
		swapDBMVar(t, &dbmTouchCall, func(context.Context, int64, string) (dbmTouchAnswer, error) { panic("the touch exploded") })
		w := f.open(t, doorAdminID, 5, 6, nil)
		if got := f.fetch(w, http.MethodPost, dbmActivityPath, nil); got.Code != http.StatusOK || !f.live(w.id) {
			t.Fatalf("activity: %d %s", got.Code, dbmAnswerCode(got))
		}
		dbmSettle(f.panel)
		dbmNothingHeld(t, &f.panel.dbManager, dbmTestSubscription)
	})
	t.Run("Register", func(t *testing.T) {
		// The record left registering by a panic ends with its end call.
		f := newDBMFixture(t)
		registrar := &dbmPanicRegistrar{}
		f.panel.dbManager.seams.registrar = registrar
		got := f.enter(f.mintDBM(t, doorAdminID, 5, 6), doorAdminID, nil, nil)
		if got.Code == http.StatusSeeOther || got.Header().Get("X-CelikPanel-Door") != "1" {
			t.Fatalf("enter: %d", got.Code)
		}
		registrar.mu.Lock()
		binding := registrar.binding
		registrar.mu.Unlock()
		s := &f.panel.dbManager
		s.mu.Lock()
		left := len(s.windows)
		s.mu.Unlock()
		if left != 0 || binding == "" || !f.fakes.endedBinding(binding) {
			t.Fatalf("records left %d, end call %v", left, f.fakes.endedBinding(binding))
		}
		dbmNothingHeld(t, s, dbmTestSubscription)
	})
}

// A started window that no request carrying its key names within a minute
// ends with its end call; a window its page uses lives on.
func TestDBManagerUnnamedStartedWindowEnds(t *testing.T) {
	f := newDBMFixture(t)
	quiet := f.open(t, doorAdminID, 5, 6, nil)
	used := f.open(t, doorAdminID, 7, 8, quiet.set)
	if got := f.fetch(used, http.MethodGet, dbmStatePath, nil); got.Code != http.StatusOK {
		t.Fatalf("state: %d", got.Code)
	}
	s := &f.panel.dbManager
	sweep := func(now time.Time) {
		s.mu.Lock()
		ends := s.sweepLocked(now)
		s.mu.Unlock()
		dbmSendEnds(s, ends)
	}
	sweep(time.Now())
	if !f.live(quiet.id) {
		t.Fatal("a window ended before its minute")
	}
	sweep(time.Now().Add(dbmUnnamedLife + time.Second))
	if f.live(quiet.id) || !f.fakes.endedBinding(quiet.binding) || !f.live(used.id) {
		t.Fatalf("quiet live %v, used live %v", f.live(quiet.id), f.live(used.id))
	}
}

// ---- decision 8: the pass route's limit, audit and Prepares ----

func TestDBManagerPassLimitAuditAndOnePrepare(t *testing.T) {
	b := newDBMPartB(t)
	// The same refusal pressed again is audited once.
	for i := 0; i < 3; i++ {
		_ = b.passRequest(doorCustomerID, "", http.MethodPost, dbmTDomain, dbmTNoPass, "")
	}
	if details := dbmAuditDetails(t, b.dbmFixture); len(details) != 1 {
		t.Fatalf("audit rows %d", len(details))
	}
	// Over the press limit: refused before anything is read, audited or
	// prepared.
	hash := dbToolsHash(b.tokens[doorCustomerID])
	for b.panel.dbManager.passLimiter().allow(hash) {
	}
	prepares := b.agent.count("DBManager.Prepare")
	if got := b.passRequest(doorCustomerID, "", http.MethodPost, dbmTDomain, dbmTMaria, ""); got.Code != http.StatusTooManyRequests {
		t.Fatalf("over the limit: %d", got.Code)
	}
	if details := dbmAuditDetails(t, b.dbmFixture); len(details) != 1 || b.agent.count("DBManager.Prepare") != prepares {
		t.Fatal("a press over the limit was audited or prepared")
	}

	// One Prepare per subscription at a time; at most eight Opens wait for
	// it; the ninth of that subscription is told "busy" (passing) without an
	// Agent call. Fix round 2: those eight take no place of another
	// subscription, whose Open starts its own Prepare.
	b = newDBMPartB(t)
	release := make(chan struct{})
	b.agent.set(func(a *dbmFakeAgent) {
		a.anySubscription = true
		a.prepare = func() (transport.DBManagerResponse, error) {
			<-release
			return dbmTestPrepared(), nil
		}
	})
	users := []int{doorCustomerID, doorResellerID, doorAdminID}
	answers := make(chan int, dbmPrepareJoinersMax+1)
	for i := 0; i < dbmPrepareJoinersMax; i++ {
		user := users[i%len(users)]
		go func() {
			answers <- b.passRequest(user, "", http.MethodPost, dbmTDomain, dbmTMaria, "").Code
		}()
	}
	waitFor(t, "eight Opens of one subscription waiting", func() bool {
		s := &b.panel.dbManager
		s.mu.Lock()
		defer s.mu.Unlock()
		flight := s.flights[dbmTestSubscription]
		return len(s.flights) == 1 && flight != nil && flight.waiting == dbmPrepareJoinersMax
	})
	busy := b.passRequest(doorCustomerID, "", http.MethodPost, dbmTDomain, dbmTMaria, "")
	if busy.Code != http.StatusServiceUnavailable || busy.Header().Get("Retry-After") == "" || dbmPassCode(busy) != string(dbmCodeBusy) {
		t.Fatalf("the ninth of one subscription: %d %s", busy.Code, dbmPassCode(busy))
	}
	if b.agent.count("DBManager.Prepare") != 1 {
		t.Fatalf("Prepares %d while one subscription is prepared", b.agent.count("DBManager.Prepare"))
	}
	// Another subscription (the reseller's own) starts its own Prepare.
	other := make(chan *httptest.ResponseRecorder, 1)
	go func() {
		got := b.passRequest(doorResellerID, "", http.MethodPost, dbmTResDomain, dbmTResDB, "")
		other <- got
		answers <- got.Code
	}()
	select {
	case got := <-other:
		t.Fatalf("another subscription's Open did not wait for its own Prepare: %d %s", got.Code, dbmPassCode(got))
	case <-time.After(300 * time.Millisecond):
	}
	waitFor(t, "another subscription's own Prepare", func() bool {
		s := &b.panel.dbManager
		s.mu.Lock()
		defer s.mu.Unlock()
		return len(s.flights) == 2 && b.agent.count("DBManager.Prepare") == 2
	})
	close(release)
	opened := 0
	for i := 0; i < dbmPrepareJoinersMax+1; i++ {
		switch code := <-answers; code {
		case http.StatusOK:
			opened++
		case http.StatusTooManyRequests:
			// A panel session's open passes are bounded.
		default:
			t.Fatalf("a waiting Open: %d", code)
		}
	}
	if opened < 2 || b.agent.count("DBManager.Prepare") != 2 {
		t.Fatalf("opened %d, Prepares %d", opened, b.agent.count("DBManager.Prepare"))
	}
	dbmSettle(b.panel)
	dbmNothingHeld(t, &b.panel.dbManager, dbmTestSubscription)
	// A page's loads and polls never prepare.
	w := b.openReal(t, doorCustomerID, dbmTDomain, dbmTMaria)
	prepares = b.agent.count("DBManager.Prepare")
	for _, path := range []string{dbmStatePath, "/", "/api/v1/connections"} {
		b.fetch(w, http.MethodGet, path, nil)
	}
	b.fetch(w, http.MethodPost, dbmActivityPath, nil)
	if b.agent.count("DBManager.Prepare") != prepares {
		t.Fatal("a page load or poll prepared the subscription")
	}
}

// ---- decision 9: the registered list ----

func TestDBManagerSweepRecomputesTheList(t *testing.T) {
	b := newDBMPartB(t)
	w := b.openReal(t, doorCustomerID, dbmTDomain, dbmTMaria)
	// One more database on the list ends nothing.
	dbmExec(t, b.panel, `INSERT INTO databases_v2 (id, server_id, subscription_id, domain_id, name) VALUES (9871, 9841, 9822, 9831, 'cust_new')`)
	dbmExec(t, b.panel, `INSERT INTO database_user_grants (id, database_id, user_id) VALUES (99013, 9871, 9851)`)
	b.panel.dbmSweep(context.Background(), time.Now(), dbmFilter{All: true})
	if !b.live(w.id) {
		t.Fatal("a grown list ended the window")
	}
	// A registered database that left the list ends the window with the
	// general page and its end call.
	dbmExec(t, b.panel, `DELETE FROM database_user_grants WHERE id = 99005`)
	b.panel.dbmSweep(context.Background(), time.Now(), dbmFilter{All: true})
	if b.live(w.id) || !b.fakes.endedBinding(w.binding) {
		t.Fatal("a database that left the list did not end the window")
	}
	if status, code := b.endedPage(t, w); status != http.StatusGone || code != string(dbmCodeOpenAgain) {
		t.Fatalf("the next request: %d %s", status, code)
	}
}

// ---- decision 11: the window's idle is fixed at enter ----

func TestDBManagerWindowIdleIsFixedAtEnter(t *testing.T) {
	invalidatePanelAccessCache()
	t.Cleanup(invalidatePanelAccessCache)
	f := newDBMFixture(t)
	want := dbmWindowIdle(f.panel.panelAccess(context.Background()).idle)
	short := f.open(t, doorAdminID, 5, 6, nil)
	long := f.open(t, doorAdminID, 7, 8, short.set)
	s := &f.panel.dbManager
	s.mu.Lock()
	got := s.windows[short.id].idle
	// The windows' own idles, whatever the panel's setting says now.
	s.windows[short.id].idle, s.windows[short.id].lastUse = 10*time.Minute, time.Now().Add(-11*time.Minute)
	s.windows[long.id].idle, s.windows[long.id].lastUse = 30*time.Minute, time.Now().Add(-11*time.Minute)
	s.mu.Unlock()
	if got != want {
		t.Fatalf("idle at enter %v, want %v", got, want)
	}
	if answer := f.fetch(short, http.MethodGet, dbmStatePath, nil); dbmAnswerCode(answer) != string(dbmCodeIdle) || f.live(short.id) {
		t.Fatalf("the short window: %d %s", answer.Code, dbmAnswerCode(answer))
	}
	if answer := f.fetch(long, http.MethodGet, dbmStatePath, nil); answer.Code != http.StatusOK || !f.live(long.id) {
		t.Fatalf("the long window: %d %s", answer.Code, dbmAnswerCode(answer))
	}
}

// ---- decision 12: the call policy's refusal is its own state ----

func TestDBManagerPlatformRefusalIsItsOwnState(t *testing.T) {
	refused := fmt.Errorf("DBManager.StopInstances: %w", errAgentRPCPlatformCapabilityDenied)
	swapDBMVar(t, &dbmStopInstancesCall, func(*Panel, context.Context) (transport.DBManagerResponse, error) {
		return transport.DBManagerResponse{}, refused
	})
	p := &Panel{}
	l := &p.dbManager.listener
	l.started, l.config = true, doorTLSConfig(t)
	now := time.Now()
	if p.dbmStartStop(now, now) {
		t.Fatal("a refused stop counted as done")
	}
	view := p.dbManagerListenerView()
	if view.Code != string(dbmCodePlatformRefused) || view.Reason != string(dbmCodePlatformRefused) {
		t.Fatalf("the start: %+v", view)
	}
	if row := dbmStateFor(dbmCodePlatformRefused); row.Who != dbmWhoAdmin || row.Kind != dbmKindVerified {
		t.Fatalf("the state's row: %+v", row)
	}
	if dbmStopReason(refused) != string(dbmCodePlatformRefused) {
		t.Fatal("a stop's reason is not the policy's refusal")
	}
	// At Open: the pass route's Prepare refused by the policy.
	b := newDBMPartB(t)
	b.agent.set(func(a *dbmFakeAgent) {
		a.prepare = func() (transport.DBManagerResponse, error) {
			return transport.DBManagerResponse{}, fmt.Errorf("DBManager.Prepare: %w", errAgentRPCPlatformCapabilityDenied)
		}
	})
	if got := b.passRequest(doorAdminID, "", http.MethodPost, dbmTDomain, dbmTMaria, ""); got.Code != http.StatusConflict || dbmPassCode(got) != string(dbmCodePlatformRefused) {
		t.Fatalf("the pass: %d %s", got.Code, dbmPassCode(got))
	}
	// S3 fix round 1 (decision 4): a customer reads the one general code.
	if got := b.passRequest(doorCustomerID, "", http.MethodPost, dbmTDomain, dbmTMaria, ""); got.Code != http.StatusConflict || dbmPassCode(got) != string(dbmCodeNotAvailable) {
		t.Fatalf("the customer's pass: %d %s", got.Code, dbmPassCode(got))
	}
	if got := writeDBManagerPageFor(dbmCodePlatformRefused); !strings.Contains(got, "supported") || !strings.Contains(got, "desteklenen") {
		t.Fatal("the page does not say what to do")
	}
}

// writeDBManagerPageFor is the page a code reads.
func writeDBManagerPageFor(code dbmCode) string {
	// The administrator's page: since S3 fix round 1 (decision 4) the
	// platform's refusal is a cause only the administrator reads.
	recorder := httptest.NewRecorder()
	writeDBManagerPageAs(recorder, http.StatusConflict, code, 0, true, 0)
	return recorder.Body.String()
}
