package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

// Slice S2b, fix round 2 (11 December 2026): what the re-review of round 1
// found, held by tests (design docs/DBMANAGER-JOIN-DESIGN.md, the "as built"
// note of fix round 2). Test values only: no real binding, key, pass or
// password appears here, and none is printed.

// ---- decision 1: the eight places count subscriptions being prepared ----

// While eight subscriptions are being prepared, an Open for a ninth is told
// the tool is busy for other accounts (passing, its own words) without an
// Agent call; an Open that joins one of the eight still waits for it.
func TestDBManagerPrepareOfANinthSubscriptionIsBusy(t *testing.T) {
	b := newDBMPartB(t)
	release := make(chan struct{})
	b.agent.set(func(a *dbmFakeAgent) {
		a.anySubscription = true
		a.prepare = func() (transport.DBManagerResponse, error) {
			<-release
			return dbmTestPrepared(), nil
		}
	})
	var held sync.WaitGroup
	for i := 0; i < dbmPrepareSubscriptionsMax; i++ {
		subscription := int64(50001 + i)
		held.Add(1)
		go func() {
			defer held.Done()
			_, _ = b.panel.dbmPrepare(context.Background(), subscription)
		}()
	}
	waitFor(t, "eight subscriptions being prepared", func() bool {
		s := &b.panel.dbManager
		s.mu.Lock()
		defer s.mu.Unlock()
		return len(s.flights) == dbmPrepareSubscriptionsMax && b.agent.count("DBManager.Prepare") == dbmPrepareSubscriptionsMax
	})
	busy := b.passRequest(doorCustomerID, "", http.MethodPost, dbmTDomain, dbmTMaria, "")
	if busy.Code != http.StatusServiceUnavailable || busy.Header().Get("Retry-After") == "" || dbmPassCode(busy) != string(dbmCodeBusyOthers) {
		t.Fatalf("the ninth subscription: %d %s", busy.Code, dbmPassCode(busy))
	}
	var body apiErrorBody
	if json.Unmarshal(busy.Body.Bytes(), &body) != nil || !strings.Contains(body.Error, "other accounts") {
		t.Fatalf("the ninth subscription's words: %s", busy.Body.String())
	}
	if b.agent.count("DBManager.Prepare") != dbmPrepareSubscriptionsMax {
		t.Fatal("a refused Open called the Agent")
	}
	// An Open of a subscription already being prepared joins it.
	joined := make(chan error, 1)
	go func() {
		_, err := b.panel.dbmPrepare(context.Background(), 50001)
		joined <- err
	}()
	waitFor(t, "an Open joining a subscription's Prepare", func() bool {
		s := &b.panel.dbManager
		s.mu.Lock()
		defer s.mu.Unlock()
		return s.flights[50001] != nil && s.flights[50001].waiting == 2
	})
	close(release)
	held.Wait()
	if err := <-joined; err != nil {
		t.Fatalf("the joining Open: %v", err)
	}
	if b.agent.count("DBManager.Prepare") != dbmPrepareSubscriptionsMax {
		t.Fatal("a joining Open called the Agent again")
	}
	dbmSettle(b.panel)
	dbmNothingHeld(t, &b.panel.dbManager, dbmTestSubscription)
	// Both refusals are passing, wait for nobody, and have words of their own.
	for _, code := range []dbmCode{dbmCodeBusy, dbmCodeBusyOthers} {
		if dbmCodePassing[code] != http.StatusServiceUnavailable || dbmStateFor(code) != rowWait {
			t.Fatalf("%s: not a passing wait", code)
		}
	}
	if sameWords(dbmWords[dbmCodeBusy], dbmWords[dbmCodeBusyOthers]) {
		t.Fatal("the two busy answers say the same")
	}
}

// ---- decision 2: nothing registers once the door is closing ----

// dbmHeldRegistrar holds every registration after it connected until its
// gate opens.
type dbmHeldRegistrar struct {
	inner   *dbmFakes
	entered chan dbmRegistration
	gate    chan struct{}
}

func (g *dbmHeldRegistrar) Register(ctx context.Context, registration dbmRegistration) error {
	if err := g.inner.Register(ctx, registration); err != nil {
		return err
	}
	if registration.Connected != nil {
		registration.Connected()
	}
	g.entered <- registration
	<-g.gate
	return nil
}

// An enter whose registration is under way when the door closes ends in the
// door's "open again" answer, never in a live window; its end is sent.
func TestDBManagerNothingGoesLiveOnceTheDoorCloses(t *testing.T) {
	for _, c := range []struct {
		name  string
		close func(t *testing.T, f *dbmFixture)
	}{
		{"the panel's clean stop", func(t *testing.T, f *dbmFixture) {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			f.panel.closeDBManagerDoor(ctx)
		}},
		{"the tool removed beside the panel (the timer)", func(t *testing.T, f *dbmFixture) {
			swapDBManagerInstalled(t, func(*Panel, context.Context) (bool, error) { return false, nil })
			f.panel.dbmTick(time.Now())
		}},
		{"a removal marked", func(t *testing.T, f *dbmFixture) {
			f.panel.dbManager.beginRemoving()
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := newDBMFixture(t)
			installDBMFakeAgent(t)
			held := &dbmHeldRegistrar{inner: f.fakes, entered: make(chan dbmRegistration, 1), gate: make(chan struct{})}
			f.panel.dbManager.seams.registrar = held
			pass := f.mintDBM(t, doorAdminID, 5, 6)
			done := make(chan *httptest.ResponseRecorder, 1)
			go func() { done <- f.enter(pass, doorAdminID, nil, nil) }()
			registration := <-held.entered
			c.close(t, f)
			close(held.gate)
			entered := <-done
			if entered.Code != http.StatusConflict || dbmAnswerCode(entered) != string(dbmCodeOpenAgain) {
				t.Fatalf("enter at the close: %d %s", entered.Code, dbmAnswerCode(entered))
			}
			dbmSettle(f.panel)
			s := &f.panel.dbManager
			s.mu.Lock()
			windows := len(s.windows)
			s.mu.Unlock()
			if windows != 0 || !f.fakes.endedBinding(registration.Binding) {
				t.Fatalf("windows %d, end sent %v", windows, f.fakes.endedBinding(registration.Binding))
			}
		})
	}
}

// The registration itself is not sent once the door is closing: the tool's
// control socket receives nothing, and the enter answers "open again".
func TestDBManagerRegistrationIsNotSentOnceTheDoorCloses(t *testing.T) {
	b := newDBMPartB(t)
	answer := b.pass(t, doorCustomerID, dbmTDomain, dbmTMaria)
	b.panel.dbManager.shut.Store(true)
	entered := b.enter(answer.Pass, doorCustomerID, nil, nil)
	if entered.Code != http.StatusConflict || dbmAnswerCode(entered) != string(dbmCodeOpenAgain) {
		t.Fatalf("enter while the door closes: %d %s", entered.Code, dbmAnswerCode(entered))
	}
	b.control.mu.Lock()
	got := len(b.control.got)
	b.control.mu.Unlock()
	if got != 0 {
		t.Fatalf("the tool received %d requests", got)
	}
	// The door listening again: the next Open registers.
	b.panel.dbManager.shut.Store(false)
	_ = b.openReal(t, doorCustomerID, dbmTDomain, dbmTMaria)
}

// ---- decision 3: an end owed after a stop is sent ----

// dbmEndsSent records the end calls and the stops seen before each.
type dbmEndsSent struct {
	mu    sync.Mutex
	calls []struct {
		binding string
		stops   int
	}
}

func (e *dbmEndsSent) after(binding string, stops int) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	for _, call := range e.calls {
		if call.binding == binding && call.stops >= stops {
			return true
		}
	}
	return false
}

// A binding registered after a confirmed stop is ended by its own end call;
// so is a binding whose subscription had a Prepare under way during the stop.
func TestDBManagerEndsOwedAfterAStopAreSent(t *testing.T) {
	setup := func(t *testing.T) (*dbmFixture, *dbmStopRecorder, *dbmEndsSent) {
		f, stops := newDBMEnds(t)
		sent := &dbmEndsSent{}
		swapDBMVar(t, &dbmEndCall, func(_ context.Context, _ int64, binding string) (dbmEndAnswer, error) {
			sent.mu.Lock()
			defer sent.mu.Unlock()
			sent.calls = append(sent.calls, struct {
				binding string
				stops   int
			}{binding, stops.count()})
			return dbmEndAnswer{Ended: 1}, nil
		})
		return f, stops, sent
	}
	t.Run("registered after the stop", func(t *testing.T) {
		f, stops, sent := setup(t)
		first := f.open(t, doorAdminID, 5, 6, nil)
		f.panel.dbmStopForSafety(dbmTestSubscription)
		if stops.count() != 1 || f.live(first.id) {
			t.Fatal("the safety stop")
		}
		// Registered (connected) after the confirmed stop.
		held := &dbmHeldRegistrar{inner: f.fakes, entered: make(chan dbmRegistration, 1), gate: make(chan struct{})}
		close(held.gate)
		f.panel.dbManager.seams.registrar = held
		second := f.open(t, doorAdminID, 7, 8, nil)
		f.panel.dbManager.endWindow(second.id, dbmCodeSignedOut, 0)
		dbmSettle(f.panel)
		if !sent.after(second.binding, 1) || stops.count() != 1 {
			t.Fatalf("the later binding's end was not sent (stops %d)", stops.count())
		}
	})
	t.Run("a Prepare under way during the stop", func(t *testing.T) {
		f, stops, sent := setup(t)
		held := &dbmHeldRegistrar{inner: f.fakes, entered: make(chan dbmRegistration, 1), gate: make(chan struct{})}
		f.panel.dbManager.seams.registrar = held
		pass := f.mintDBM(t, doorAdminID, 5, 6)
		done := make(chan *httptest.ResponseRecorder, 1)
		go func() { done <- f.enter(pass, doorAdminID, nil, nil) }()
		registration := <-held.entered
		f.panel.dbManager.beginPrepare(dbmTestSubscription)
		f.panel.dbmStopForSafety(dbmTestSubscription)
		f.panel.dbManager.endPrepare(dbmTestSubscription)
		close(held.gate)
		if entered := <-done; entered.Code == http.StatusSeeOther {
			t.Fatal("a window registering through the stop was opened")
		}
		dbmSettle(f.panel)
		if !sent.after(registration.Binding, 1) || stops.count() != 1 {
			t.Fatalf("the end of a binding the stop does not cover was not sent (stops %d)", stops.count())
		}
	})
}

// dbmLateConnectRegistrar connects only after its gate opens (the window may
// be gone by then).
type dbmLateConnectRegistrar struct {
	inner   *dbmFakes
	entered chan dbmRegistration
	gate    chan struct{}
}

func (g *dbmLateConnectRegistrar) Register(ctx context.Context, registration dbmRegistration) error {
	if err := g.inner.Register(ctx, registration); err != nil {
		return err
	}
	g.entered <- registration
	<-g.gate
	if registration.Connected != nil {
		registration.Connected()
	}
	return nil
}

// A window ended before its registration connected: its first end goes out
// with the epoch of its making and is covered by a stop confirmed before the
// connection; the connection then owes one more end, with its own epoch,
// and that one is sent.
func TestDBManagerEndOfAGoneRegistrationCarriesItsConnectEpoch(t *testing.T) {
	f, stops := newDBMEnds(t)
	sent := &dbmEndsSent{}
	swapDBMVar(t, &dbmEndCall, func(_ context.Context, _ int64, binding string) (dbmEndAnswer, error) {
		sent.mu.Lock()
		defer sent.mu.Unlock()
		count := stops.count()
		sent.calls = append(sent.calls, struct {
			binding string
			stops   int
		}{binding, count})
		// Not confirmed before the stop (the worker stops the instance), then
		// confirmed.
		return dbmEndAnswer{Ended: map[bool]int{true: 1, false: 0}[count > 0]}, nil
	})
	late := &dbmLateConnectRegistrar{inner: f.fakes, entered: make(chan dbmRegistration, 1), gate: make(chan struct{})}
	f.panel.dbManager.seams.registrar = late
	pass := f.mintDBM(t, doorAdminID, 5, 6)
	done := make(chan *httptest.ResponseRecorder, 1)
	go func() { done <- f.enter(pass, doorAdminID, nil, nil) }()
	registration := <-late.entered
	// The window ends before its registration connected; its end is not
	// confirmed, so the worker stops the subscription's instance (confirmed).
	f.panel.dbManager.endWhere(dbmFilter{All: true}, dbmCodeSignedOut)
	waitFor(t, "the safety stop", func() bool { return stops.count() == 1 && !f.panel.dbManager.stopOwed(dbmTestSubscription) })
	dbmSettle(f.panel)
	if sent.after(registration.Binding, 1) {
		t.Fatal("an end was sent after the stop before the registration connected")
	}
	// Now it connects (a retry Prepare made new sockets): its end is owed.
	close(late.gate)
	if entered := <-done; entered.Code == http.StatusSeeOther {
		t.Fatal("an ended window was opened")
	}
	dbmSettle(f.panel)
	if !sent.after(registration.Binding, 1) || stops.count() != 1 {
		t.Fatalf("the connection's end was not sent (stops %d)", stops.count())
	}
}

// ---- decisions 6 and 7: words for who reads them ----

// The not-reachable page names the tool's units only to the administrator;
// everyone else reads one plain sentence saying who acts. The state is
// reached by two real failing requests.
func TestDBManagerNotReachableWordsFollowTheReader(t *testing.T) {
	for _, c := range []struct {
		user  int
		admin bool
	}{{doorAdminID, true}, {doorCustomerID, false}, {doorResellerID, false}} {
		f := newDBMFixture(t)
		w := f.open(t, c.user, 5, 6, nil)
		_ = os.Remove(f.socket)
		if first := f.fetch(w, http.MethodGet, "/api/v1/connections", nil); first.Code != http.StatusServiceUnavailable {
			t.Fatalf("user %d, the first failed dial: %d", c.user, first.Code)
		}
		for i, recorder := range []*httptest.ResponseRecorder{
			f.fetch(w, http.MethodGet, "/api/v1/connections", nil),
			// The ended key's next request: the same reader's words.
			f.fetch(w, http.MethodGet, dbmStatePath, nil),
		} {
			var body dbmErrorBody
			if recorder.Code != http.StatusGone || json.Unmarshal(recorder.Body.Bytes(), &body) != nil || body.Error.Code != dbmCodeNotReachable {
				t.Fatalf("user %d answer %d: %d %s", c.user, i, recorder.Code, recorder.Body.String())
			}
			named := strings.Contains(body.Error.Message, "celikpanel-dbmanager@") && strings.Contains(body.Error.MessageTR, "celikpanel-dbmanager@")
			if named != c.admin {
				t.Fatalf("user %d answer %d: units named %v", c.user, i, named)
			}
			if !c.admin && (!strings.Contains(body.Error.Message, "tell the server's administrator") || !strings.Contains(body.Error.MessageTR, "sunucu yöneticisine söyleyin")) {
				t.Fatalf("user %d: who acts is not said", c.user)
			}
		}
	}
	// The ended page, rendered from its address alone, reads the plain words.
	f := newDBMFixture(t)
	page := f.do(dbmEndedPath+"?c="+string(dbmCodeNotReachable), dbmCall{headers: map[string]string{"Sec-Fetch-Site": "same-origin", "Sec-Fetch-Mode": "navigate"}})
	if page.Code != http.StatusOK || strings.Contains(page.Body.String(), "celikpanel-dbmanager@") || !strings.Contains(page.Body.String(), "administrator") {
		t.Fatalf("the ended page: %d", page.Code)
	}
}

// No word of the tool's own state sends the reader to a page this slice does
// not build; the administrator's copies name the units, the others say who
// acts.
func TestDBManagerWordsNameNoPageNotBuilt(t *testing.T) {
	codes := []dbmCode{dbmCodeNotReachable, dbmCodePanelToolDisagree, dbmCodeDidNotStart, dbmCodeControlRefused}
	for code, words := range dbmEnterWords {
		if sameWords(words, dbmCannotOpenNow) {
			codes = append(codes, code)
		}
	}
	for _, code := range codes {
		for _, admin := range []bool{false, true} {
			words := dbmWordsAs(code, 0, admin)
			if strings.Contains(words["en"], "Services") || strings.Contains(words["tr"], "Hizmetler") {
				t.Fatalf("%s (admin %v) names the Services page", code, admin)
			}
			if strings.Contains(words["en"], "celikpanel-dbmanager") != admin || strings.Contains(words["tr"], "celikpanel-dbmanager") != admin {
				t.Fatalf("%s (admin %v): unit names", code, admin)
			}
			if !admin && (!strings.Contains(words["en"], "administrator") || !strings.Contains(words["tr"], "yönetici")) {
				t.Fatalf("%s: who acts is not said", code)
			}
		}
	}
	// The administrator's copy reaches the administrator at enter, and only
	// the administrator.
	for _, c := range []struct {
		user  int
		admin bool
	}{{doorAdminID, true}, {doorCustomerID, false}} {
		f := newDBMFixture(t)
		f.fakes.registerErr = &dbmSeamRefusal{Code: string(dbmCodeDidNotStart)}
		entered := f.enter(f.mintDBM(t, c.user, 5, 6), c.user, nil, nil)
		if entered.Code != http.StatusConflict || strings.Contains(entered.Body.String(), "celikpanel-dbmanager@") != c.admin {
			t.Fatalf("user %d: %d, units named %v", c.user, entered.Code, strings.Contains(entered.Body.String(), "celikpanel-dbmanager@"))
		}
	}
}

// ---- decision 5: the missing refusal rows ----

// An API token never gets a pass, even with a panel session beside it.
func TestDBManagerPassRefusesAPITokens(t *testing.T) {
	b := newDBMPartB(t)
	request := func(token *apiTokenUse) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPost, "https://"+doorHost+":1923/api/v1/domains/9831/databases/9861/tool-pass", nil)
		r.RemoteAddr = doorClient
		caller := dbmTestCaller(doorCustomerID, roleCustomer)
		caller.APIToken = token
		r = withSessionToken(r.WithContext(context.WithValue(r.Context(), callerKey, caller)), b.tokens[doorCustomerID])
		recorder := httptest.NewRecorder()
		b.panel.handleDBManagerPass(recorder, r, dbmTDomain)
		return recorder
	}
	prepares := b.agent.count("DBManager.Prepare")
	refused := request(&apiTokenUse{ID: 1, TokenID: "t", Scope: "full"})
	if refused.Code != http.StatusForbidden || dbmPassCode(refused) != errCodeDBToolsBrowserOnly || b.agent.count("DBManager.Prepare") != prepares {
		t.Fatalf("an API token: %d %s", refused.Code, dbmPassCode(refused))
	}
	// The same press in the browser's own session passes.
	if allowed := request(nil); allowed.Code != http.StatusOK {
		t.Fatalf("the browser's press: %d %s", allowed.Code, dbmPassCode(allowed))
	}
}

// "On another server" is told only to a caller with standing; anyone else
// gets the same answer as for a database that does not exist.
func TestDBManagerNotLocalOnlyWithStanding(t *testing.T) {
	b := newDBMPartB(t)
	// 9726 is a second reseller, with no standing on the customer's
	// subscription.
	token, err := b.panel.sessions.Create(context.Background(), 9726)
	if err != nil {
		t.Fatal(err)
	}
	b.tokens[9726] = token
	if owner := b.passRequest(doorCustomerID, "", http.MethodPost, dbmTDomain, dbmTFar, ""); dbmPassCode(owner) != string(dbmCodeNotLocal) {
		t.Fatalf("the owner: %d %s", owner.Code, dbmPassCode(owner))
	}
	far := b.passRequest(9726, "", http.MethodPost, dbmTDomain, dbmTFar, "")
	absent := b.passRequest(9726, "", http.MethodPost, dbmTDomain, 99999, "")
	if far.Code == http.StatusOK || far.Code != absent.Code || dbmPassCode(far) != dbmPassCode(absent) || far.Body.String() != absent.Body.String() {
		t.Fatalf("a stranger: far %d %s, absent %d %s", far.Code, dbmPassCode(far), absent.Code, dbmPassCode(absent))
	}
	if dbmPassCode(far) == string(dbmCodeNotLocal) {
		t.Fatal("a stranger was told the database is on another server")
	}
}

// ---- decisions 8 and 9: the removal's words and the tick's cover ----

// A window ended when a removal begins says the tool is being changed, also
// when the removal then fails and the tool stays.
func TestDBManagerRemovalThatFailsSaysBeingChanged(t *testing.T) {
	f := newDBMFixture(t)
	w := f.open(t, doorAdminID, 5, 6, nil)
	_ = f.panel.dbmRemovalCall(context.Background(), &transport.UninstallServiceResponse{},
		func(context.Context, *transport.UninstallServiceResponse) error { return errDBMCallPanicked })
	if f.panel.dbManager.removingNow() {
		t.Fatal("the removal's mark stayed after it failed")
	}
	status, code := f.endedPage(t, w)
	if status != http.StatusGone || code != string(dbmCodeToolChanging) {
		t.Fatalf("after a failed removal: %d %s", status, code)
	}
	words := dbmWordsFor(dbmCodeToolChanging, 0)
	if !strings.Contains(words["en"], "being changed") && !strings.Contains(words["en"], "is changing") || !strings.Contains(words["tr"], "değiştiriyor") {
		t.Fatalf("words: %q", words)
	}
	// The tool stays: the next Open opens.
	_ = f.open(t, doorAdminID, 5, 6, nil)
}

// The tool removed beside the panel: the timer's close covers the ends owed,
// so no end retries into a safety stop whose cause would be wrong.
func TestDBManagerToolRemovedBesideThePanelCoversEnds(t *testing.T) {
	f, stops := newDBMEnds(t)
	var mu sync.Mutex
	calls := 0
	block := make(chan struct{})
	swapDBMVar(t, &dbmEndCall, func(context.Context, int64, string) (dbmEndAnswer, error) {
		mu.Lock()
		calls++
		mu.Unlock()
		<-block
		return dbmEndAnswer{}, nil
	})
	first := f.open(t, doorAdminID, 5, 6, nil)
	second := f.open(t, doorAdminID, 7, 8, nil)
	f.panel.dbManager.endWindow(first.id, dbmCodeSignedOut, 0)
	waitFor(t, "the first end under way", func() bool {
		mu.Lock()
		defer mu.Unlock()
		return calls == 1
	})
	swapDBManagerInstalled(t, func(*Panel, context.Context) (bool, error) { return false, nil })
	f.panel.dbmTick(time.Now())
	close(block)
	dbmSettle(f.panel)
	if f.live(second.id) || stops.count() != 0 {
		t.Fatalf("second live %v, stops %d", f.live(second.id), stops.count())
	}
	mu.Lock()
	defer mu.Unlock()
	if calls != 1 {
		t.Fatalf("ends sent %d after the tool went", calls)
	}
}
