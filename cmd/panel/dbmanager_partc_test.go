package main

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/transport"
)

// Slice S2b, part C (11 December 2026): the door's clock, its sweep, its
// confirmed ends and stops, the panel's start and clean stop, the states
// table and the immediate ends (design C.4-C.7). Test values only: no real
// binding, key, pass or password appears here, and none is printed. No test
// sleeps for real minutes: the clock is passed in, and the waits are
// shortened through the door's own variables.

// startDBMDoorAndWait starts the door as the panel does, with the Agent's
// StopInstances answering OK, and waits for the door's own goroutine to have
// made its first bind (or to have nothing to do).
func startDBMDoorAndWait(t *testing.T, p *Panel, config *tls.Config, tlsOn bool) {
	t.Helper()
	old := dbmStopInstancesCall
	dbmStopInstancesCall = func(*Panel, context.Context) (transport.DBManagerResponse, error) {
		return transport.DBManagerResponse{OK: true}, nil
	}
	t.Cleanup(func() {
		p.dbManager.closeRun()
		dbmStopInstancesCall = old
	})
	p.startDBManagerDoor(config, tlsOn)
	l := &p.dbManager.listener
	l.mu.Lock()
	running := l.config != nil
	l.mu.Unlock()
	if !running {
		return
	}
	// stopped goes back to false when the bind finds the tool not installed
	// (fix round 1), so the first bind is known by its time alone.
	waitFor(t, "the door's first bind", func() bool {
		l.mu.Lock()
		defer l.mu.Unlock()
		return !l.binding && !l.tried.IsZero()
	})
}

// swapDBMVar sets a door variable for one test.
func swapDBMVar[T any](t *testing.T, at *T, value T) {
	t.Helper()
	old := *at
	*at = value
	t.Cleanup(func() { *at = old })
}

func dbmExec(t *testing.T, p *Panel, query string, args ...any) {
	t.Helper()
	if _, err := p.db.GetDB().Exec(query, args...); err != nil {
		t.Fatalf("%s: %v", query, err)
	}
}

// settle waits for the door's background work (end workers, stops, checks).
func dbmSettle(p *Panel) { p.dbManager.run.work.Wait() }

// openReal is the whole way in with part B's own target and registration: a
// pass on the panel's port, enter, the start exchange.
func (b *dbmPartB) openReal(t *testing.T, user int, domain, database int64) dbmWin {
	t.Helper()
	answer := b.pass(t, user, domain, database)
	entered := b.enter(answer.Pass, user, nil, nil)
	code := dbmStartCodeOf(t, entered)
	set := cookieNamed(entered, dbmCookieName)
	started := b.start(code, user, set, "")
	var state dbmStateAnswer
	if started.Code != http.StatusOK || json.Unmarshal(started.Body.Bytes(), &state) != nil || len(state.Window) != 43 {
		t.Fatalf("start: %d %s", started.Code, dbmAnswerCode(started))
	}
	s := &b.panel.dbManager
	s.mu.Lock()
	defer s.mu.Unlock()
	id := s.keys[dbToolsHash(state.Window)]
	window, ok := s.windows[id]
	if !ok || window.binding == "" {
		t.Fatal("the started window is not kept")
	}
	return dbmWin{user: user, key: state.Window, set: set, id: id, binding: window.binding}
}

// endedPage is what the window's next request is told (its set, its address).
func (f *dbmFixture) endedPage(t *testing.T, w dbmWin) (int, string) {
	t.Helper()
	recorder := f.fetch(w, http.MethodGet, dbmStatePath, nil)
	if recorder.Header().Get("X-CelikPanel-Door") != "1" {
		t.Fatal("the door's answer is not marked")
	}
	return recorder.Code, dbmAnswerCode(recorder)
}

// ---- C.4: the clock ----

func TestDBManagerClockFigures(t *testing.T) {
	invalidatePanelAccessCache()
	t.Cleanup(invalidatePanelAccessCache)
	if dbmWindowIdle(30*time.Minute) != 30*time.Minute || dbmWindowIdle(480*time.Minute) != 14280*time.Second || dbmWindowIdle(0) != 14280*time.Second {
		t.Fatal("window idle is not min(the panel's idle, 14280 s)")
	}
	f := newDBMFixture(t)
	hash := dbToolsHash(f.tokens[doorAdminID])
	now := time.Now()
	windowIdle := dbmWindowIdle(f.panel.panelAccess(context.Background()).idle)
	idle := int64(windowIdle/time.Second) + 120
	for _, c := range []struct {
		name       string
		left       time.Duration
		idle, life int64
		short      bool
	}{
		{"three hours left", 3 * time.Hour, idle, 3 * 3600, false},
		{"more than a day left", 30 * time.Hour, idle, 86400, false},
		{"three minutes left", 3 * time.Minute, 180, 180, false},
		{"ninety seconds left", 90 * time.Second, 0, 0, true},
	} {
		dbmExec(t, f.panel, `UPDATE sessions SET expires_at = ? WHERE token_hash = ?`, now.Add(c.left).UTC().Format(time.RFC3339), hash)
		gotIdle, gotLife, err := f.panel.dbmRegistrationLimits(context.Background(), hash, windowIdle, now)
		var refusal *dbmSeamRefusal
		if c.short {
			if !errors.As(err, &refusal) || refusal.Code != dbmRefuseLifeShort {
				t.Fatalf("%s: %v", c.name, err)
			}
			continue
		}
		if err != nil || gotIdle < c.idle-2 || gotIdle > c.idle || gotLife < c.life-2 || gotLife > c.life {
			t.Fatalf("%s: idle %d life %d (want %d, %d) %v", c.name, gotIdle, gotLife, c.idle, c.life, err)
		}
	}
	// The window's life is the registered one: its state counts it down.
	dbmExec(t, f.panel, `UPDATE sessions SET expires_at = ? WHERE token_hash = ?`, now.Add(2*time.Hour).UTC().Format(time.RFC3339), hash)
	w := f.open(t, doorAdminID, 5, 6, nil)
	var state dbmStateAnswer
	recorder := f.fetch(w, http.MethodGet, dbmStatePath, nil)
	if recorder.Code != http.StatusOK || json.Unmarshal(recorder.Body.Bytes(), &state) != nil {
		t.Fatalf("state: %d", recorder.Code)
	}
	if state.LifeSecondsLeft > 2*3600 || state.LifeSecondsLeft < 2*3600-5 || state.PanelUser != "door-admin" {
		t.Fatalf("life %d user %q", state.LifeSecondsLeft, state.PanelUser)
	}
	// Activity is use (the window's clock and the touch); state is not.
	before := time.Now().Add(-10 * time.Minute)
	f.panel.dbManager.mu.Lock()
	f.panel.dbManager.windows[w.id].lastUse = before
	f.panel.dbManager.mu.Unlock()
	if got := f.fetch(w, http.MethodGet, dbmStatePath, nil); got.Code != http.StatusOK {
		t.Fatalf("state: %d", got.Code)
	}
	f.panel.dbManager.mu.Lock()
	used := f.panel.dbManager.windows[w.id].lastUse
	f.panel.dbManager.mu.Unlock()
	if !used.Equal(before) || f.fakes.touched != 0 {
		t.Fatal("reading the state counted as use")
	}
	if got := f.fetch(w, http.MethodPost, dbmActivityPath, nil); got.Code != http.StatusOK {
		t.Fatalf("activity: %d", got.Code)
	}
	f.panel.dbManager.mu.Lock()
	used = f.panel.dbManager.windows[w.id].lastUse
	f.panel.dbManager.mu.Unlock()
	if !used.After(before) || f.fakes.touched != 1 {
		t.Fatal("activity did not count as use or sent no touch")
	}
}

// ---- C.1 and C.5: the sweep ----

// TestDBManagerSweepEndsOnRawChange (design C.1): changes made straight in
// the panel's database, by no writer of the immediate-ends table, each end
// the window within one sweep, with its page and its end call.
func TestDBManagerSweepEndsOnRawChange(t *testing.T) {
	for _, c := range []struct {
		name   string
		user   int
		change func(t *testing.T, b *dbmPartB)
		code   dbmCode
	}{
		{"the owner moved", doorCustomerID, func(t *testing.T, b *dbmPartB) {
			dbmExec(t, b.panel, `UPDATE subscriptions SET owner_id = ? WHERE id = 9822`, dbmTReseller2)
		}, dbmCodeDeleted},
		{"the customer moved to another reseller", doorResellerID, func(t *testing.T, b *dbmPartB) {
			dbmExec(t, b.panel, `UPDATE users SET parent_id = ? WHERE id = ?`, dbmTReseller2, doorCustomerID)
		}, dbmCodeDeleted},
		{"the databases right removed from the stored set", doorCustomerID, func(t *testing.T, b *dbmPartB) {
			dbmExec(t, b.panel, `INSERT INTO rights_sets (owner_kind, owner_id, all_permissions, all_software) VALUES (?, 9822, 0, 1)`, rightsOwnerSubscription)
		}, dbmCodeDeleted},
		{"the sealed password replaced", doorCustomerID, func(t *testing.T, b *dbmPartB) {
			sealed, err := b.panel.secrets.Encrypt("another fake value")
			if err != nil {
				t.Fatal(err)
			}
			dbmExec(t, b.panel, `UPDATE database_users SET password = ? WHERE id = ?`, sealed, dbmTMariaUser)
			// Fix round 1 (decision 10): a stored value changed by no password
			// writer reads the general page; the sweep decrypts nothing.
		}, dbmCodeOpenAgain},
	} {
		t.Run(c.name, func(t *testing.T) {
			b := newDBMPartB(t)
			w := b.openReal(t, c.user, dbmTDomain, dbmTMaria)
			// One sweep before the change ends nothing.
			b.panel.dbmSweep(context.Background(), time.Now(), dbmFilter{All: true})
			if !b.live(w.id) {
				t.Fatal("the sweep ended a window nothing changed for")
			}
			c.change(t, b)
			b.panel.dbmSweep(context.Background(), time.Now(), dbmFilter{All: true})
			if b.live(w.id) || !b.fakes.endedBinding(w.binding) {
				t.Fatalf("after one sweep: live %v, end call %v", b.live(w.id), b.fakes.endedBinding(w.binding))
			}
			if status, code := b.endedPage(t, w); status != http.StatusGone || code != string(c.code) {
				t.Fatalf("the next request: %d %s (want %s)", status, code, c.code)
			}
		})
	}
	// The reseller's move takes only the reseller's window: the customer's
	// own window on the same database stays.
	b := newDBMPartB(t)
	customer := b.openReal(t, doorCustomerID, dbmTDomain, dbmTMaria)
	reseller := b.openReal(t, doorResellerID, dbmTDomain, dbmTMaria)
	dbmExec(t, b.panel, `UPDATE users SET parent_id = ? WHERE id = ?`, dbmTReseller2, doorCustomerID)
	b.panel.dbmSweep(context.Background(), time.Now(), dbmFilter{All: true})
	if !b.live(customer.id) || b.live(reseller.id) {
		t.Fatalf("customer live %v, reseller live %v", b.live(customer.id), b.live(reseller.id))
	}
}

// Each admission refusal ends the window or holds it, as design C.5's table
// says; a window that cannot be checked lets no request through and ends at
// its idle time.
func TestDBManagerSweepAdmissionTable(t *testing.T) {
	for _, c := range []struct {
		name   string
		user   int
		change func(t *testing.T, b *dbmPartB)
		code   dbmCode // "" holds
	}{
		{"panel session over", doorCustomerID, func(t *testing.T, b *dbmPartB) {
			_ = b.panel.sessions.Delete(context.Background(), b.tokens[doorCustomerID])
		}, dbmCodeSignedOut},
		{"panel session idle", doorCustomerID, func(t *testing.T, b *dbmPartB) {
			dbmExec(t, b.panel, `UPDATE sessions SET last_seen_at = ? WHERE token_hash = ?`,
				time.Now().Add(-9*time.Hour).UTC().Format(time.RFC3339), dbToolsHash(b.tokens[doorCustomerID]))
		}, dbmCodeIdle},
		{"licence required", doorCustomerID, func(t *testing.T, b *dbmPartB) {
			b.panel.license = testPanelLicense(t, "expired")
		}, dbmCodeLicence},
		{"licence cannot be checked", doorCustomerID, func(t *testing.T, b *dbmPartB) {
			b.panel.license = testPanelLicense(t, "verification_unavailable")
		}, ""},
		{"account suspended", doorCustomerID, func(t *testing.T, b *dbmPartB) {
			dbmExec(t, b.panel, `UPDATE users SET status = 'suspended' WHERE id = ?`, doorCustomerID)
		}, dbmCodeSuspended},
		{"account no longer active", doorCustomerID, func(t *testing.T, b *dbmPartB) {
			dbmExec(t, b.panel, `UPDATE users SET status = 'inactive' WHERE id = ?`, doorCustomerID)
		}, dbmCodeSignedOut},
		{"subscription suspended", doorCustomerID, func(t *testing.T, b *dbmPartB) {
			dbmExec(t, b.panel, `UPDATE subscriptions SET status = 'suspended' WHERE id = 9822`)
		}, dbmCodeSubSuspended},
		{"address not on the administrators' list", doorAdminID, func(t *testing.T, b *dbmPartB) {
			dbmExec(t, b.panel, `INSERT INTO panel_settings (key, value) VALUES (?, ?)`, settingPanelAccessList, `["198.51.100.0/24"]`)
			invalidatePanelAccessCache()
		}, dbmCodeAddressList},
	} {
		t.Run(c.name, func(t *testing.T) {
			invalidatePanelAccessCache()
			t.Cleanup(invalidatePanelAccessCache)
			b := newDBMPartB(t)
			w := b.openReal(t, c.user, dbmTDomain, dbmTMaria)
			c.change(t, b)
			b.panel.dbmSweep(context.Background(), time.Now(), dbmFilter{All: true})
			if c.code != "" {
				if b.live(w.id) || !b.fakes.endedBinding(w.binding) {
					t.Fatalf("not ended: live %v", b.live(w.id))
				}
				if status, code := b.endedPage(t, w); status != http.StatusGone || code != string(c.code) {
					t.Fatalf("the next request: %d %s (want %s)", status, code, c.code)
				}
				if c.code == dbmCodeSuspended || c.code == dbmCodeSubSuspended {
					s := &b.panel.dbManager
					s.mu.Lock()
					soon := s.subLocked(dbmTestSubscription).soon
					s.mu.Unlock()
					if !soon {
						t.Fatal("a suspension did not mark the instance to stop")
					}
				}
				return
			}
			// Held: kept, no request reaches the instance, passing answer.
			reached, _, _ := b.reached()
			got := b.fetch(w, http.MethodGet, "/api/v1/connections", nil)
			if !b.live(w.id) || got.Code != http.StatusServiceUnavailable || got.Header().Get("Retry-After") == "" ||
				dbmAnswerCode(got) != string(dbmCodeCheckUnavailable) {
				t.Fatalf("held: live %v %d %s", b.live(w.id), got.Code, dbmAnswerCode(got))
			}
			if now, _, _ := b.reached(); now != reached {
				t.Fatal("a held window's request reached the instance")
			}
			// It ends at its idle time.
			b.panel.dbManager.mu.Lock()
			b.panel.dbManager.windows[w.id].lastUse = time.Now().Add(-5 * time.Hour)
			b.panel.dbManager.mu.Unlock()
			b.panel.dbmSweep(context.Background(), time.Now(), dbmFilter{All: true})
			if b.live(w.id) || !b.fakes.endedBinding(w.binding) {
				t.Fatal("a held window outlived its idle time")
			}
			// When the state can be read again a held window is released.
			b.panel.license = testPanelLicense(t, "active")
			w = b.openReal(t, c.user, dbmTDomain, dbmTMaria)
			b.panel.dbManager.mu.Lock()
			b.panel.dbManager.windows[w.id].held = true
			b.panel.dbManager.mu.Unlock()
			b.panel.dbmSweep(context.Background(), time.Now(), dbmFilter{All: true})
			if got := b.fetch(w, http.MethodGet, dbmStatePath, nil); got.Code != http.StatusOK {
				t.Fatalf("released: %d %s", got.Code, dbmAnswerCode(got))
			}
		})
	}
}

// ---- C.5: every end is confirmed ----

// dbmStopRecorder is a stop seam that counts and answers err.
type dbmStopRecorder struct {
	mu    sync.Mutex
	calls []int64
	err   error
}

func (r *dbmStopRecorder) Stop(_ context.Context, subscription int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.calls = append(r.calls, subscription)
	return r.err
}

func (r *dbmStopRecorder) count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.calls)
}

func (r *dbmStopRecorder) set(err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.err = err
}

// newDBMEnds is the fixture with part C's own end worker and a recorded stop.
func newDBMEnds(t *testing.T) (*dbmFixture, *dbmStopRecorder) {
	t.Helper()
	f := newDBMFixture(t)
	stops := &dbmStopRecorder{}
	f.panel.dbManager.seams.ender = dbmPanelEnder{p: f.panel}
	f.panel.dbManager.seams.stopper = stops
	swapDBMVar(t, &dbmEndRetryWait, time.Millisecond)
	t.Cleanup(func() { dbmSettle(f.panel) })
	return f, stops
}

func TestDBManagerEndsAreConfirmedThenStop(t *testing.T) {
	// Confirmed at the second try: no stop.
	f, stops := newDBMEnds(t)
	var tries atomic.Int32
	swapDBMVar(t, &dbmEndCall, func(ctx context.Context, sub int64, binding string) (dbmEndAnswer, error) {
		if tries.Add(1) == 1 {
			return dbmEndAnswer{}, &dbmControlError{dbmControlUnknown}
		}
		return dbmEndAnswer{Ended: 0, Remembered: true}, nil
	})
	w := f.open(t, doorAdminID, 5, 6, nil)
	f.panel.dbManager.endWindow(w.id, dbmCodeIdle, 30)
	dbmSettle(f.panel)
	if tries.Load() != 2 || stops.count() != 0 {
		t.Fatalf("tries %d stops %d", tries.Load(), stops.count())
	}

	// A slow end (most of its deadline) is not a failure.
	f, stops = newDBMEnds(t)
	swapDBMVar(t, &dbmEndCallDeadline, 400*time.Millisecond)
	tries.Store(0)
	swapDBMVar(t, &dbmEndCall, func(ctx context.Context, sub int64, binding string) (dbmEndAnswer, error) {
		tries.Add(1)
		select {
		case <-time.After(250 * time.Millisecond):
			return dbmEndAnswer{Ended: 1}, nil
		case <-ctx.Done():
			return dbmEndAnswer{}, &dbmControlError{dbmControlUnknown}
		}
	})
	w = f.open(t, doorAdminID, 5, 6, nil)
	f.panel.dbManager.endWindow(w.id, dbmCodeIdle, 30)
	dbmSettle(f.panel)
	if tries.Load() != 1 || stops.count() != 0 {
		t.Fatalf("a slow end: tries %d stops %d", tries.Load(), stops.count())
	}

	// Never confirmed: three tries, then the stop, and every other window
	// of the subscription ends with the "stopped" page, without an end call
	// of its own (the stop covers it).
	f, stops = newDBMEnds(t)
	tries.Store(0)
	swapDBMVar(t, &dbmEndCall, func(ctx context.Context, sub int64, binding string) (dbmEndAnswer, error) {
		tries.Add(1)
		return dbmEndAnswer{Ended: 0}, nil
	})
	first := f.open(t, doorAdminID, 5, 6, nil)
	second := f.open(t, doorAdminID, 7, 8, first.set)
	f.panel.dbManager.endWindow(first.id, dbmCodeIdle, 30)
	dbmSettle(f.panel)
	if tries.Load() != dbmEndTries || stops.count() != 1 || f.live(second.id) {
		t.Fatalf("tries %d stops %d second live %v", tries.Load(), stops.count(), f.live(second.id))
	}
	if status, code := f.endedPage(t, second); status != http.StatusGone || code != string(dbmCodeStopped) {
		t.Fatalf("the other window: %d %s", status, code)
	}
	if f.panel.dbManager.stopOwed(dbmTestSubscription) {
		t.Fatal("a confirmed stop is still owed")
	}
}

// One subscription's hung instance never delays another's ends.
func TestDBManagerEndsOfOneSubscriptionDoNotWaitForAnother(t *testing.T) {
	f, _ := newDBMEnds(t)
	release := make(chan struct{})
	var otherDone atomic.Bool
	swapDBMVar(t, &dbmEndCall, func(ctx context.Context, sub int64, binding string) (dbmEndAnswer, error) {
		if sub == 1001 {
			<-release
			return dbmEndAnswer{Ended: 1}, nil
		}
		otherDone.Store(true)
		return dbmEndAnswer{Ended: 1}, nil
	})
	f.panel.dbManager.queueEnd(f.panel, dbmEnd{subscription: 1001, binding: "binding-a"})
	f.panel.dbManager.queueEnd(f.panel, dbmEnd{subscription: 1002, binding: "binding-b"})
	waitFor(t, "the other subscription's end", otherDone.Load)
	close(release)
	dbmSettle(f.panel)
}

// Two timed-out touches in a row while windows are open stop the instance at
// once; a long proxied request is not a hang.
func TestDBManagerHungInstanceStops(t *testing.T) {
	f, stops := newDBMEnds(t)
	f.panel.dbManager.seams.toucher = dbmPanelToucher{p: f.panel}
	swapDBMVar(t, &dbmTouchCallDeadline, 30*time.Millisecond)
	slow := atomic.Bool{}
	swapDBMVar(t, &dbmTouchCall, func(ctx context.Context, sub int64, binding string) (dbmTouchAnswer, error) {
		if slow.Load() {
			<-ctx.Done()
			return dbmTouchAnswer{}, &dbmControlError{dbmControlUnknown}
		}
		return dbmTouchAnswer{Touched: 1}, nil
	})
	w := f.open(t, doorAdminID, 5, 6, nil)
	// A proxied request that takes long, with touches answered: no stop.
	f.setAnswer(func(*http.Request) string {
		time.Sleep(150 * time.Millisecond)
		return dbmRaw("200 OK", "Content-Type: application/json\r\n", `{"ok":true}`)
	})
	done := make(chan struct{})
	go func() {
		defer close(done)
		f.fetch(w, http.MethodGet, "/api/v1/queries", nil)
	}()
	if got := f.fetch(w, http.MethodPost, dbmActivityPath, nil); got.Code != http.StatusOK {
		t.Fatalf("activity: %d", got.Code)
	}
	<-done
	dbmSettle(f.panel)
	if stops.count() != 0 || !f.live(w.id) {
		t.Fatal("a long request was taken for a hang")
	}
	// One timed-out touch: not yet.
	slow.Store(true)
	f.fetch(w, http.MethodPost, dbmActivityPath, nil)
	dbmSettle(f.panel)
	if stops.count() != 0 {
		t.Fatal("one timed-out touch stopped the instance")
	}
	// The second in a row: stopped, the window says so.
	f.fetch(w, http.MethodPost, dbmActivityPath, nil)
	dbmSettle(f.panel)
	if stops.count() != 1 || f.live(w.id) {
		t.Fatalf("stops %d live %v", stops.count(), f.live(w.id))
	}
}

// A stop the Agent cannot do yet is owed: Opens of the subscription are
// refused (the pass route and enter), the timer asks again every tick, and
// the state clears by itself when the stop succeeds.
func TestDBManagerStopPendingRefusesOpensAndClears(t *testing.T) {
	b := newDBMPartB(t)
	stops := &dbmStopRecorder{err: errors.New("the Agent is away")}
	b.panel.dbManager.seams.stopper = stops
	t.Cleanup(func() { dbmSettle(b.panel) })
	w := b.openReal(t, doorCustomerID, dbmTDomain, dbmTMaria)
	b.panel.dbmStopForSafety(dbmTestSubscription)
	if b.live(w.id) {
		t.Fatal("the stop left a window of the subscription open")
	}
	view := b.panel.dbManager.stopView(dbmTestSubscription)
	if !view.Owed || view.Reason != dbmAgentNotAnswering {
		t.Fatalf("stop view %+v", view)
	}
	refused := b.passRequest(doorCustomerID, "", http.MethodPost, dbmTDomain, dbmTMaria, "")
	if refused.Code != http.StatusConflict || dbmPassCode(refused) != string(dbmCodeStopPending) {
		t.Fatalf("pass while a stop is owed: %d %s", refused.Code, dbmPassCode(refused))
	}
	// The timer asks again; still away.
	b.panel.dbmStopsDue(time.Now())
	dbmSettle(b.panel)
	if stops.count() != 2 || !b.panel.dbManager.stopOwed(dbmTestSubscription) {
		t.Fatalf("stops %d", stops.count())
	}
	// The Agent is back: the next tick clears it, and Open works.
	stops.set(nil)
	b.panel.dbmStopsDue(time.Now())
	dbmSettle(b.panel)
	if stops.count() != 3 || b.panel.dbManager.stopOwed(dbmTestSubscription) {
		t.Fatal("the owed stop did not clear by itself")
	}
	b.openReal(t, doorCustomerID, dbmTDomain, dbmTMaria)
}

// The unused stop: five minutes after the subscription's last window ended,
// with no pass of it open; never while a window or a pass is.
func TestDBManagerUnusedStopAfterFiveMinutes(t *testing.T) {
	f, stops := newDBMEnds(t)
	swapDBMVar(t, &dbmEndCall, func(context.Context, int64, string) (dbmEndAnswer, error) { return dbmEndAnswer{Ended: 1}, nil })
	s := &f.panel.dbManager
	t0 := time.Now()
	s.keepPrepare(dbmTestSubscription, nil, t0)
	w := f.open(t, doorAdminID, 5, 6, nil)
	f.panel.dbmStopsDue(t0.Add(time.Hour))
	dbmSettle(f.panel)
	if stops.count() != 0 {
		t.Fatal("stopped while a window was open")
	}
	s.endWindow(w.id, dbmCodeIdle, 30)
	dbmSettle(f.panel)
	s.mu.Lock()
	ended := s.subLocked(dbmTestSubscription).activity
	s.mu.Unlock()
	// An open pass of the subscription keeps it too.
	if _, err := s.mintPass(dbmPass{sessionHash: "h", userID: doorAdminID, host: doorHost, subscription: dbmTestSubscription}, ended); err != nil {
		t.Fatal(err)
	}
	f.panel.dbmStopsDue(ended.Add(30 * time.Second))
	dbmSettle(f.panel)
	f.panel.dbmStopsDue(ended.Add(4*time.Minute + 59*time.Second))
	dbmSettle(f.panel)
	if stops.count() != 0 {
		t.Fatal("stopped before five minutes, or while a pass was open")
	}
	f.panel.dbmStopsDue(ended.Add(5 * time.Minute))
	dbmSettle(f.panel)
	if stops.count() != 1 {
		t.Fatalf("stops after five minutes: %d", stops.count())
	}
	// Stopped: nothing more until it is prepared again.
	f.panel.dbmStopsDue(ended.Add(time.Hour))
	dbmSettle(f.panel)
	if stops.count() != 1 || s.stopOwed(dbmTestSubscription) {
		t.Fatalf("stops %d", stops.count())
	}
}

// ---- C.6: the panel's start and clean stop ----

func TestDBManagerStartStopsEarlierInstances(t *testing.T) {
	t.Setenv("CELIKPANEL_LISTEN", ":1923")
	swapDBManagerScreens(t, dbmStandInScreens)
	swapDBManagerInstalled(t, func(*Panel, context.Context) (bool, error) { return true, nil })
	bound := 0
	swapDBToolsListener(t, func(string) (net.Listener, error) {
		bound++
		return net.Listen("tcp", "127.0.0.1:0")
	}, func(server *http.Server, listener net.Listener) error {
		_ = listener.Close()
		return http.ErrServerClosed
	})
	var calls atomic.Int32
	answer := atomic.Value{}
	answer.Store(transport.DBManagerResponse{})
	failing := atomic.Bool{}
	failing.Store(true)
	swapDBMVar(t, &dbmStopInstancesCall, func(*Panel, context.Context) (transport.DBManagerResponse, error) {
		calls.Add(1)
		if failing.Load() {
			return transport.DBManagerResponse{}, errors.New("the Agent is not listening yet")
		}
		return transport.DBManagerResponse{OK: true}, nil
	})
	p := &Panel{}
	l := &p.dbManager.listener
	l.started, l.config, l.names = true, doorTLSConfig(t), []string{doorHost}
	begun := time.Now()
	if p.dbmStartStop(begun, begun) {
		t.Fatal("a failed stop counted as done")
	}
	if view := p.dbManagerListenerView(); view.Code != "DBM_STARTING" || view.State == dbmListenerListening {
		t.Fatalf("starting: %+v", view)
	}
	// The door stays closed meanwhile.
	p.bindDBManagerDoor()
	if bound != 0 {
		t.Fatal("the door bound before the start's stop")
	}
	// Reading the state never repeats the stop.
	for i := 0; i < 5; i++ {
		p.dbManagerListenerView()
	}
	if calls.Load() != 1 {
		t.Fatalf("a state read called the stop: %d calls", calls.Load())
	}
	// After two minutes: DBM_STOP_FAILED with the reason.
	if p.dbmStartStop(begun, begun.Add(dbmStartStopFailedAfter)) {
		t.Fatal("a failed stop counted as done")
	}
	if view := p.dbManagerListenerView(); view.Code != "DBM_STOP_FAILED" || view.Reason != dbmAgentNotAnswering {
		t.Fatalf("after two minutes: %+v", view)
	}
	// The loop retries after 2, 4, 8, 16, 30 s and then every 30 s.
	var waits []time.Duration
	swapDBMVar(t, &dbmWait, func(_ <-chan struct{}, d time.Duration) bool {
		waits = append(waits, d)
		if len(waits) == 7 {
			failing.Store(false)
		}
		return true
	})
	if !p.dbmStartLoop(p.dbManager.quitChan(), begun) {
		t.Fatal("the start loop gave up")
	}
	want := []time.Duration{2 * time.Second, 4 * time.Second, 8 * time.Second, 16 * time.Second, 30 * time.Second, 30 * time.Second, 30 * time.Second}
	if len(waits) != len(want) {
		t.Fatalf("waits %v", waits)
	}
	for i := range want {
		if waits[i] != want[i] {
			t.Fatalf("waits %v", waits)
		}
	}
	// Done: the door binds.
	if view := p.bindDBManagerDoor(); bound != 1 || view.State != dbmListenerListening {
		t.Fatalf("after the stop: bound %d %+v", bound, view)
	}
	// The panel's stop ends the loop at once.
	q := &Panel{}
	q.dbManager.closeRun()
	failing.Store(true)
	swapDBMVar(t, &dbmWait, func(quit <-chan struct{}, d time.Duration) bool {
		select {
		case <-quit:
			return false
		default:
			return true
		}
	})
	if q.dbmStartLoop(q.dbManager.quitChan(), begun) {
		t.Fatal("the start loop ran on after the panel's stop")
	}
}

// The clean stop's StopInstances is bounded and never holds the panel's stop.
func TestDBManagerCleanStopIsBounded(t *testing.T) {
	swapDBMVar(t, &dbmCleanStopDeadline, 50*time.Millisecond)
	var asked atomic.Int32
	swapDBMVar(t, &dbmStopInstancesCall, func(_ *Panel, ctx context.Context) (transport.DBManagerResponse, error) {
		asked.Add(1)
		<-ctx.Done()
		return transport.DBManagerResponse{}, ctx.Err()
	})
	p := &Panel{}
	p.dbManager.listener.config = doorTLSConfig(t)
	started := time.Now()
	p.closeDBManagerDoor(context.Background())
	if took := time.Since(started); took > 2*time.Second || asked.Load() != 1 {
		t.Fatalf("the clean stop took %v, asked %d", took, asked.Load())
	}
	// Where the door never ran (no screens, no HTTPS) nothing is asked.
	q := &Panel{}
	q.closeDBManagerDoor(context.Background())
	if asked.Load() != 1 {
		t.Fatal("a panel without the door asked the Agent at its stop")
	}
}

// ---- C.7: the tool's own end of a sign-in, and the states ----

// Fix round 1 (decision 3): the door does not claim the tool restarted (it
// cannot tell one instance from the next). A 401 sign_in_required from the
// tool, or a touch it answers {"touched":0}, ends that window alone with the
// general "open it again" page and its end call; another window of the same
// subscription lives on. No Agent call is made to read the units.
func TestDBManagerSignInGoneEndsThatWindow(t *testing.T) {
	f := newDBMFixture(t)
	agent := installDBMFakeAgent(t)
	first := f.open(t, doorAdminID, 5, 6, nil)
	second := f.open(t, doorAdminID, 7, 8, first.set)
	f.setAnswer(func(*http.Request) string {
		return dbmRaw("401 Unauthorized", "Content-Type: application/json\r\n", `{"error":{"code":"sign_in_required","message":"sign in to continue"}}`)
	})
	recorder := &dbmOverRecorder{ResponseRecorder: httptest.NewRecorder(), alive: func() bool { return f.live(first.id) }}
	f.manager.ServeHTTP(recorder, f.request("/api/v1/connections", dbmCall{cookies: first.cookies(f), headers: map[string]string{
		dbmWindowHeader: first.key, "Sec-Fetch-Site": "same-origin", "Sec-Fetch-Mode": "cors", "Sec-Fetch-Dest": "empty"}}))
	if recorder.Code != http.StatusUnauthorized || dbmAnswerCode(recorder.ResponseRecorder) != string(dbmCodeOpenAgain) ||
		recorder.Header().Get("X-CelikPanel-Door") != "1" || recorder.liveAt || f.live(first.id) {
		t.Fatalf("%d %s liveAt %v", recorder.Code, dbmAnswerCode(recorder.ResponseRecorder), recorder.liveAt)
	}
	if !f.live(second.id) {
		t.Fatal("another window of the subscription ended")
	}
	if !f.fakes.endedBinding(first.binding) || f.fakes.endedBinding(second.binding) {
		t.Fatal("the window's end call was not sent, or another window's was")
	}
	if agent.count("DBManager.State") != 0 {
		t.Fatal("the door asked the Agent about the tool's units")
	}
	// The window's own page learns the general cause on its next request.
	if status, code := f.endedPage(t, first); status != http.StatusGone || code != string(dbmCodeOpenAgain) {
		t.Fatalf("the next request: %d %s", status, code)
	}
	// A touch the tool answers {"touched":0}: the same.
	f.panel.dbManager.seams.toucher = dbmPanelToucher{p: f.panel}
	swapDBMVar(t, &dbmTouchCall, func(context.Context, int64, string) (dbmTouchAnswer, error) { return dbmTouchAnswer{Touched: 0}, nil })
	third := f.open(t, doorAdminID, 9, 10, first.set)
	if got := f.fetch(third, http.MethodPost, dbmActivityPath, nil); got.Code != http.StatusUnauthorized || dbmAnswerCode(got) != string(dbmCodeOpenAgain) || f.live(third.id) {
		t.Fatalf("touched 0: %d %s", got.Code, dbmAnswerCode(got))
	}
	if !f.live(second.id) || !f.fakes.endedBinding(third.binding) {
		t.Fatal("touched 0 ended another window, or sent no end call")
	}
}

// One table of states: every code the door, its listener and the Agent's
// calls give has one row with a kind, who acts and the next action, and the
// door's JSON and pages carry it.
func TestDBManagerStatesTable(t *testing.T) {
	kinds := map[string]bool{dbmKindVerified: true, dbmKindPrerequisite: true, dbmKindUnknown: true}
	whos := map[string]bool{dbmWhoPerson: true, dbmWhoAdmin: true, dbmWhoOwner: true, dbmWhoReseller: true, dbmWhoNobody: true, dbmWhoAnyone: true}
	codes := []dbmCode{dbmCodeStopPending, dbmCodeAgentAway}
	codes = append(codes, dbmListenerCodes...)
	for code := range dbmWords {
		codes = append(codes, code)
	}
	for _, code := range codes {
		row, ok := dbmStates[code]
		if !ok || !kinds[row.Kind] || !whos[row.Who] || row.Next == "" {
			t.Fatalf("%s: %+v", code, row)
		}
	}
	for code := range dbmStates {
		if !strings.HasPrefix(string(code), "DBM_") {
			t.Fatalf("a row for %q", code)
		}
	}
	// Passing codes are never verified failures of the window.
	for code := range dbmCodePassing {
		if row := dbmStates[code]; row.Kind == dbmKindVerified && code != dbmCodeTooMany {
			t.Fatalf("passing %s reads %s", code, row.Kind)
		}
	}
	recorder := httptest.NewRecorder()
	writeDBManagerErrorJSON(recorder, http.StatusGone, dbmCodeStopped, 0, false, 0)
	var body dbmErrorBody
	if json.Unmarshal(recorder.Body.Bytes(), &body) != nil || body.Error.Kind != dbmKindVerified || body.Error.Who != dbmWhoPerson || body.Error.Next != "open_again" {
		t.Fatalf("JSON %s", recorder.Body.String())
	}
	recorder = httptest.NewRecorder()
	writeDBManagerPage(recorder, http.StatusConflict, dbmCodeStopPending, 0)
	if page := recorder.Body.String(); !strings.Contains(page, `data-dbm-kind="verified"`) || !strings.Contains(page, `data-dbm-who="nobody"`) ||
		!strings.Contains(page, `data-dbm-next="wait"`) || !strings.Contains(page, "for safety") || !strings.Contains(page, "güvenlik için") {
		t.Fatal("the page does not carry its state")
	}
	// Turkish words carry no code names.
	for code, words := range dbmWords {
		if strings.Contains(words[1], "DBM_") || strings.Contains(words[0], "DBM_") {
			t.Fatalf("%s: a code name in the words", code)
		}
	}
}

// ---- C.5: the immediate ends ----

// endWhere ends the windows its filter names with its cause, at once; a
// recheck checks them as the sweep does. The next request of an ended
// window reads a door-marked end with its page.
func TestDBManagerImmediateEnds(t *testing.T) {
	// Sign-out: by the panel session.
	f := newDBMFixture(t)
	admin := f.open(t, doorAdminID, 5, 6, nil)
	other := f.open(t, doorAdmin2ID, 5, 6, nil)
	f.panel.dbManager.endWhere(dbmFilter{SessionHash: dbToolsHash(f.tokens[doorAdminID])}, dbmCodeSignedOut)
	if f.live(admin.id) || !f.live(other.id) || !f.fakes.endedBinding(admin.binding) {
		t.Fatal("the sign-out's end")
	}
	if status, code := f.endedPage(t, admin); status != http.StatusGone || code != string(dbmCodeSignedOut) {
		t.Fatalf("after sign-out: %d %s", status, code)
	}
	// A database user's password: by the user, with the password page.
	w := f.open(t, doorAdminID, 9, 10, nil)
	keep := f.open(t, doorAdminID, 11, 12, w.set)
	f.panel.dbManager.endWhere(dbmFilter{DatabaseUserID: 10}, dbmCodePassword)
	if f.live(w.id) || !f.live(keep.id) {
		t.Fatal("the password's end")
	}
	if _, code := f.endedPage(t, w); code != string(dbmCodePassword) {
		t.Fatalf("after the password: %s", code)
	}
	// The tool turned off: every window, before the Agent's removal.
	removed := false
	_ = f.panel.dbToolRemovalCall(context.Background(), core.DBManagerServiceID, "", &transport.UninstallServiceResponse{},
		func(context.Context, *transport.UninstallServiceResponse) error {
			removed = true
			if f.live(keep.id) || f.live(other.id) {
				t.Error("a window lived on into the tool's removal")
			}
			return nil
		})
	if !removed {
		t.Fatal("the removal was not made")
	}
	// Fix round 2: the words of a window ended when a removal begins say the
	// tool is being changed, true also when the removal then fails.
	if _, code := f.endedPage(t, keep); code != string(dbmCodeToolChanging) {
		t.Fatalf("after turning off: %s", code)
	}

	// A recheck: the account's sessions revoked, then the writer's call.
	b := newDBMPartB(t)
	b.panel.dbmFillPartC()
	customer := b.openReal(t, doorCustomerID, dbmTDomain, dbmTMaria)
	reseller := b.openReal(t, doorResellerID, dbmTDomain, dbmTMaria)
	dbmExec(t, b.panel, `DELETE FROM sessions WHERE user_id = ?`, doorCustomerID)
	b.panel.dbManager.endWhere(dbmFilter{Account: doorCustomerID}, dbmRecheck)
	dbmSettle(b.panel)
	if b.live(customer.id) || !b.live(reseller.id) {
		t.Fatal("the account's recheck")
	}
	// A suspension's commit kicks the worker: every window is checked.
	dbmExec(t, b.panel, `UPDATE subscriptions SET status = 'suspended' WHERE id = 9822`)
	b.panel.kickSuspensionWorker()
	dbmSettle(b.panel)
	if b.live(reseller.id) {
		t.Fatal("the suspension's recheck")
	}
	if _, code := b.endedPage(t, reseller); code != string(dbmCodeSubSuspended) {
		t.Fatalf("after the suspension: %s", code)
	}
	// With no window open an immediate end costs nothing and starts nothing.
	q := &Panel{}
	q.dbManager.endWhere(dbmFilter{All: true}, dbmRecheck)
	q.dbManager.endWhere(dbmFilter{All: true}, dbmCodeTurnedOff)
}

// Each writer of design C.5's table calls endWhere beside its present calls,
// after its commit (the behaviour of each kind of call is held above; this
// holds the call in its place).
func TestDBManagerImmediateEndsStayBesideTheirWriters(t *testing.T) {
	recheckAll := "p.dbManager.endWhere(dbmFilter{All: true}, dbmRecheck)"
	for _, c := range []struct {
		file, call string
		count      int
	}{
		{"auth_handlers.go", "p.dbManager.endWhere(dbmFilter{SessionHash: dbToolsHash(token)}, dbmCodeSignedOut)", 1},
		{"account_handlers.go", "p.dbManager.endWhere(dbmFilter{SessionHash: dbToolsHash(orig)}, dbmCodeLogInAs)", 1},
		{"account_handlers.go", "p.dbManager.endWhere(dbmFilter{SessionHash: dbToolsHash(curValue)}, dbmCodeReturn)", 1},
		{"account_handlers.go", recheckAll, 1},
		{"account_handlers.go", "p.dbManager.endWhere(dbmFilter{Account: target.ID}, dbmRecheck)", 1},
		{"account_handlers.go", "p.dbManager.endWhere(dbmFilter{Account: user.ID}, dbmRecheck)", 1},
		{"account_recovery_handlers.go", "p.dbManager.endWhere(dbmFilter{Account: userID}, dbmRecheck)", 1},
		{"totp_handlers.go", "p.dbManager.endWhere(dbmFilter{Account: userID}, dbmRecheck)", 1},
		{"panel_sessions.go", "p.dbManager.endWhere(dbmFilter{Account: c.ID}, dbmRecheck)", 1},
		{"panel_sessions.go", "p.dbManager.endWhere(dbmFilter{Account: owner}, dbmRecheck)", 1},
		{"suspension_run.go", recheckAll, 1},
		{"transfer_handlers.go", recheckAll, 1},
		{"rights_handlers.go", recheckAll, 2},
		{"rights_admin_handlers.go", recheckAll, 1},
		{"plan_handlers.go", recheckAll, 1},
		{"plan_assignment.go", recheckAll, 1},
		{"database_access_users_change.go", recheckAll, 1},
		{"database_grant_forms.go", recheckAll, 1},
		{"database_user_password_handlers.go", "p.dbManager.endWhere(dbmFilter{DatabaseUserID: int64(user.ID)}, dbmCodePassword)", 2},
		{"database_delete.go", "p.dbManager.endWhere(dbmFilter{DatabaseID: int64(databaseID)}, dbmRecheck)", 1},
		{"database_v2_handlers.go", recheckAll, 3},
		{"postgresql_clusters_handlers.go", recheckAll, 3},
		{"dbtool_removal.go", "p.dbManager.endWhere(dbmFilter{All: true}, dbmCodeToolChanging)", 1},
		// Fix round 1 (decision 10).
		{"transfer_rotation.go", "p.dbManager.endWhere(dbmFilter{DatabaseUserID: int64(e.Ref.DBUserID)}, dbmRecheck)", 1},
		{"apps_handlers.go", "p.dbManager.endWhere(dbmFilter{DatabaseID: ledger.DatabaseID}, dbmRecheck)", 1},
	} {
		data, err := os.ReadFile(c.file)
		if err != nil {
			t.Fatal(err)
		}
		if got := strings.Count(string(data), c.call); got != c.count {
			t.Fatalf("%s: %d calls of %s, want %d", c.file, got, c.call, c.count)
		}
	}
}
