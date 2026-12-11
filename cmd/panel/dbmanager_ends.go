package main

import (
	"context"
	"crypto/subtle"
	"errors"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

// The database tool door's ends, stops and clock (slice S2b, part C, 11
// December 2026; design docs/DBMANAGER-JOIN-DESIGN.md C.4-C.6, D.5).
//
//   - Every end is confirmed. Each subscription has one end worker that sends
//     /v1/end outside the door's lock with a 25 s deadline; an end is
//     confirmed by {"ended":1} or {"ended":0} with the binding remembered.
//     Three tries over about a minute and a half, then the Agent's Stop of
//     that subscription, and every window of it says "stopped to close a
//     window safely". When the Agent cannot be reached the stop is owed
//     ("stop pending"): Opens of that subscription are refused and the
//     door's timer asks again every 30 s.
//   - A hung instance: two timed-out touches in a row while it has live
//     windows stop it at once. A long proxied request is not a hang: only
//     the control socket's touch is timed.
//   - The unused stop: five minutes after a subscription's last window ended
//     (and no pass of it is open), the Agent's Stop.
//   - endWhere is the one function every writer of design C.5's table calls,
//     after its commit, outside any transaction or lock: it never waits for
//     the panel's database or the Agent.
//
// Nothing here logs a binding, a key, a pass or a password.
//
// Kapının bitişleri: her bitiş doğrulanır; doğrulanamazsa o aboneliğin aracı
// durdurulur; kullanılmayan araç beş dakika sonra durur.

const (
	// dbmSweepEvery: the door's timer (design C.5).
	dbmSweepEvery = 30 * time.Second
	// dbmEndTries: an end is sent three times in all.
	dbmEndTries = 3
	// dbmUnusedAfter: an instance stops five minutes after its
	// subscription's last window ended (design D.5).
	dbmUnusedAfter = 5 * time.Minute
	// dbmHungTouches: timed-out touches in a row that stop an instance.
	dbmHungTouches = 2
	// dbmStopDeadline: the door's own bound on one Agent Stop (the call's
	// policy allows three minutes; a stop owed is asked again by the timer).
	dbmStopDeadline = 2 * time.Minute
	// dbmStateReadDeadline bounds the Agent's unit read after a 401.
	dbmStateReadDeadline = 5 * time.Second
)

// Variables only so tests can shorten the waits; production never changes
// them.
var (
	// dbmEndRetryWait: the wait after an unconfirmed try; with the 25 s
	// deadline the three tries span about a minute and a half.
	dbmEndRetryWait = 20 * time.Second
	// dbmEndCallDeadline: one end's deadline (design C.5).
	dbmEndCallDeadline = dbmEndDeadline
	// dbmTouchCallDeadline: one touch's deadline (design C.4).
	dbmTouchCallDeadline = dbmTouchDeadline
	// dbmEndCall and dbmTouchCall are the control calls.
	dbmEndCall = func(ctx context.Context, subscription int64, binding string) (dbmEndAnswer, error) {
		return dbmControlClient{}.End(ctx, subscription, binding)
	}
	dbmTouchCall = func(ctx context.Context, subscription int64, binding string) (dbmTouchAnswer, error) {
		return dbmControlClient{}.Touch(ctx, subscription, binding)
	}
	// dbmWait waits d, or answers false at once when the door is closing.
	dbmWait = func(quit <-chan struct{}, d time.Duration) bool {
		timer := time.NewTimer(d)
		defer timer.Stop()
		select {
		case <-quit:
			return false
		case <-timer.C:
			return true
		}
	}
)

// errDBMSignInGone: the tool holds no live sign-in for the window's binding
// (a touch answered {"touched":0}, or a proxied request 401
// sign_in_required).
var errDBMSignInGone = errors.New("the database tool holds no sign-in for this window")

// dbmRecheck is endWhere's cause for a change whose page depends on what
// changed (a right, a suspension, an owner, a stored password): the matched
// windows are checked at once, exactly as the sweep checks them, and each
// that fails ends with the sweep's own code. It is never shown.
const dbmRecheck dbmCode = "recheck"

// Stop kinds.
const (
	// dbmStopUnused: five minutes unused; while it runs Opens of that
	// subscription wait; a failed one is asked again at the next tick.
	dbmStopUnused = iota + 1
	// dbmStopSafety: an end not confirmed, or a hung instance: every window
	// of the subscription ended; owed until the Agent confirms it.
	dbmStopSafety
)

// dbmStopMark is a stop of one subscription's instance, owed or under way.
type dbmStopMark struct {
	kind    int
	since   time.Time
	calling bool
	// reason is the Agent's code, or "DBM_AGENT_NOT_ANSWERING" (a stable
	// word, never a detail), for the card and Services.
	reason string
	tries  int
}

// dbmSubState is what the door knows of one subscription's instance.
type dbmSubState struct {
	// ends are the bindings whose end is owed, in order; working: its end
	// worker runs.
	ends    []string
	working bool
	stop    *dbmStopMark
	// timeouts: touches timed out in a row.
	timeouts int
	// activity: the last Prepare, control call or window end; mayRun: an
	// instance may run (its sockets were prepared since the last stop).
	activity time.Time
	mayRun   bool
	// soon: stop as soon as nothing of it is open (its subscription was
	// suspended, design C.5's table).
	soon bool
}

// dbmRun is the door's timer and the immediate ends' rechecks.
type dbmRun struct {
	once     sync.Once
	quit     chan struct{}
	quitOnce sync.Once
	// recheck checks the windows a filter matches as the sweep does (set
	// when the door starts; nil in a build that never binds the door).
	recheck func(dbmFilter)
	// work counts the door's background work (end workers, stops,
	// rechecks), so tests can wait for it.
	work sync.WaitGroup
}

func (s *dbManagerState) quitChan() <-chan struct{} {
	s.run.once.Do(func() { s.run.quit = make(chan struct{}) })
	return s.run.quit
}

func (s *dbManagerState) closeRun() {
	s.quitChan()
	s.run.quitOnce.Do(func() { close(s.run.quit) })
}

// subLocked is a subscription's record, made at first use.
func (s *dbManagerState) subLocked(subscription int64) *dbmSubState {
	if s.subs == nil {
		s.subs = map[int64]*dbmSubState{}
	}
	sub, ok := s.subs[subscription]
	if !ok {
		sub = &dbmSubState{}
		s.subs[subscription] = sub
	}
	return sub
}

// stopOwed: a stop of the subscription's instance is under way or owed;
// Opens of it are refused with DBM_STOP_PENDING meanwhile (design C.5).
func (s *dbManagerState) stopOwed(subscription int64) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	sub, ok := s.subs[subscription]
	return ok && sub.stop != nil
}

// dbmStopView is a stop owed for the card and Services (S3 reads it).
type dbmStopView struct {
	Owed   bool
	Since  time.Time
	Reason string
}

func (s *dbManagerState) stopView(subscription int64) dbmStopView {
	s.mu.Lock()
	defer s.mu.Unlock()
	sub, ok := s.subs[subscription]
	if !ok || sub.stop == nil || sub.stop.kind != dbmStopSafety {
		return dbmStopView{}
	}
	return dbmStopView{Owed: true, Since: sub.stop.since, Reason: sub.stop.reason}
}

// windowKept: the window is still the door's.
func (s *dbManagerState) windowKept(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.windows[id]
	return ok
}

// endedCause is why a started window ended (its recorded cause), or the
// generic code.
func (s *dbManagerState) endedCause(window dbmWindow, now time.Time) (dbmCode, int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if ended, ok := s.ended[window.keyHash]; ok && window.keyHash != "" && now.Sub(ended.at) < dbToolsEndedLife {
		return dbmCode(ended.cause), ended.minutes
	}
	return dbmCodeOpenAgain, 0
}

// ---- the end worker (design C.5, "every end is confirmed") ----

// dbmPanelEnder is part C's end seam: it queues the end for the
// subscription's own worker and returns at once.
type dbmPanelEnder struct{ p *Panel }

func (e dbmPanelEnder) End(subscription int64, binding string) error {
	e.p.dbManager.queueEnd(e.p, subscription, binding)
	return nil
}

func (s *dbManagerState) queueEnd(p *Panel, subscription int64, binding string) {
	if subscription <= 0 || binding == "" {
		return
	}
	s.mu.Lock()
	sub := s.subLocked(subscription)
	sub.ends = append(sub.ends, binding)
	start := !sub.working && sub.stop == nil
	if start {
		sub.working = true
	}
	s.mu.Unlock()
	if start {
		s.run.work.Add(1)
		go p.dbmEndWorker(subscription)
	}
}

// dbmEndWorker sends one subscription's owed ends one after another. A stop
// of the subscription takes over: the ends owed when it began are covered by
// it; those queued later are sent when it ended.
func (p *Panel) dbmEndWorker(subscription int64) {
	s := &p.dbManager
	defer s.run.work.Done()
	defer func() {
		if recovered := recover(); recovered != nil {
			log.Printf("[dbmanager] the database tool's end worker met an error and caught it; the panel runs on")
			s.mu.Lock()
			s.subLocked(subscription).working = false
			s.mu.Unlock()
		}
	}()
	for {
		s.mu.Lock()
		sub := s.subLocked(subscription)
		if len(sub.ends) == 0 || sub.stop != nil {
			sub.working = false
			s.mu.Unlock()
			return
		}
		binding := sub.ends[0]
		sub.ends = sub.ends[1:]
		s.mu.Unlock()
		if !p.dbmEndConfirmed(subscription, binding) {
			p.dbmStopForSafety(subscription)
		}
	}
}

// dbmEndConfirmed sends one end until it is confirmed, three times at most.
// When the door is closing it stops trying (the panel's stop stops every
// instance) and answers true.
func (p *Panel) dbmEndConfirmed(subscription int64, binding string) bool {
	s := &p.dbManager
	quit := s.quitChan()
	for try := 0; try < dbmEndTries; try++ {
		if try > 0 && !dbmWait(quit, dbmEndRetryWait) {
			return true
		}
		ctx, cancel := context.WithTimeout(context.Background(), dbmEndCallDeadline)
		answer, err := dbmEndCall(ctx, subscription, binding)
		cancel()
		s.noteControlCall(subscription)
		if err == nil && answer.Confirmed() {
			return true
		}
	}
	return false
}

// noteControlCall: a control call was made (a connection may start the
// instance).
func (s *dbManagerState) noteControlCall(subscription int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sub := s.subLocked(subscription)
	sub.activity, sub.mayRun = time.Now(), true
}

// ---- the stop of one subscription's instance ----

// dbmStopForSafety stops a subscription's instance because an end was not
// confirmed or the instance hung: every window of it ends with the page
// "stopped to close a window safely" (a live window's binding goes with the
// instance's memory; a registering window ends when its registration
// returns, and its end is then owed), the owed ends are covered by the stop,
// and the Agent is asked; when it cannot be reached the stop is owed and the
// door's timer asks again every 30 s.
func (p *Panel) dbmStopForSafety(subscription int64) {
	s := &p.dbManager
	now := time.Now()
	s.mu.Lock()
	sub := s.subLocked(subscription)
	if sub.stop != nil {
		// An unused stop under way becomes this one (owed until confirmed);
		// a stop owed is asked again by the timer.
		sub.stop.kind = dbmStopSafety
		s.mu.Unlock()
		return
	}
	sub.stop = &dbmStopMark{kind: dbmStopSafety, since: now}
	sub.ends, sub.timeouts = nil, 0
	for id, window := range s.windows {
		if window.target.Subscription != subscription {
			continue
		}
		if !window.live {
			window.stopped = true
			continue
		}
		window.binding = ""
		s.endWindowLocked(id, dbmCodeStopped, now, 0)
	}
	s.mu.Unlock()
	log.Printf("[dbmanager] the panel stops subscription %d's database tool to close a window safely", subscription)
	p.dbmCallStop(subscription)
}

// dbmCallStop asks the Agent for the stop marked on a subscription, unless
// that call is already under way.
func (p *Panel) dbmCallStop(subscription int64) {
	s := &p.dbManager
	s.mu.Lock()
	sub := s.subLocked(subscription)
	if sub.stop == nil || sub.stop.calling {
		s.mu.Unlock()
		return
	}
	sub.stop.calling = true
	sub.stop.tries++
	s.mu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), dbmStopDeadline)
	err := s.seams.stop().Stop(ctx, subscription)
	cancel()
	s.mu.Lock()
	sub = s.subLocked(subscription)
	restart := false
	if sub.stop != nil {
		sub.stop.calling = false
		if err == nil {
			// The instance and everything in its memory are gone: the ends
			// owed before are covered; those queued since are sent now.
			if sub.stop.kind == dbmStopSafety {
				log.Printf("[dbmanager] subscription %d's database tool was stopped", subscription)
			}
			sub.stop, sub.mayRun, sub.timeouts, sub.soon = nil, false, 0, false
			restart = len(sub.ends) > 0 && !sub.working
			if restart {
				sub.working = true
			}
		} else if sub.stop.kind == dbmStopSafety {
			sub.stop.reason = dbmStopReason(err)
		} else {
			// An unused stop that failed is asked again at the next tick.
			sub.stop = nil
		}
	}
	s.mu.Unlock()
	if restart {
		s.run.work.Add(1)
		go p.dbmEndWorker(subscription)
	}
}

// dbmStopError is the Agent's refusal of a stop, by its stable code.
type dbmStopError struct{ code string }

func (e *dbmStopError) Error() string { return "the Agent did not stop the database tool: " + e.code }

const dbmAgentNotAnswering = "DBM_AGENT_NOT_ANSWERING"

func dbmStopReason(err error) string {
	var refused *dbmStopError
	if errors.As(err, &refused) {
		return refused.code
	}
	if errors.Is(err, errDBManagerNotBuilt) {
		return string(dbmCodeNotAvailable)
	}
	return dbmAgentNotAnswering
}

// dbmAgentCode is the Agent's answer code when it is one of its stable codes.
func dbmAgentCode(answer transport.DBManagerResponse) string {
	if code := answer.Code; transport.DBManagerCode(code) && len(code) <= 64 {
		return code
	}
	return "DBM_STOP_UNKNOWN"
}

// dbmPanelStopper is part C's stop seam: the Agent's DBManager.Stop, the
// real stop of both sockets and the service (design D.4).
type dbmPanelStopper struct{ p *Panel }

func (d dbmPanelStopper) Stop(ctx context.Context, subscription int64) error {
	answer, err := dbManagerAgentCall(d.p, ctx, "DBManager.Stop", subscription)
	if err != nil {
		return err
	}
	if !answer.OK {
		return &dbmStopError{code: dbmAgentCode(answer)}
	}
	return nil
}

// ---- the touch call and a hung instance (design C.4, C.5) ----

// dbmPanelToucher is part C's touch seam: /v1/touch under the route's
// deadline. Two touches in a row that time out while the instance has live
// windows stop it at once. A touch the tool answers {"touched":0} is the
// sign-in gone.
type dbmPanelToucher struct{ p *Panel }

func (t dbmPanelToucher) Touch(ctx context.Context, subscription int64, binding string) error {
	s := &t.p.dbManager
	answer, err := dbmTouchCall(ctx, subscription, binding)
	s.noteControlCall(subscription)
	if err != nil {
		if dbmControlFailureOf(err) == dbmControlUnknown && errors.Is(ctx.Err(), context.DeadlineExceeded) {
			s.mu.Lock()
			sub := s.subLocked(subscription)
			sub.timeouts++
			hung := sub.timeouts >= dbmHungTouches && s.liveWindowsLocked(subscription) > 0
			s.mu.Unlock()
			if hung {
				log.Printf("[dbmanager] subscription %d's database tool does not answer its control calls", subscription)
				s.run.work.Add(1)
				go func() {
					defer s.run.work.Done()
					t.p.dbmStopForSafety(subscription)
				}()
			}
		}
		return err
	}
	s.mu.Lock()
	s.subLocked(subscription).timeouts = 0
	s.mu.Unlock()
	if answer.Touched == 0 {
		return errDBMSignInGone
	}
	return nil
}

func (s *dbManagerState) liveWindowsLocked(subscription int64) int {
	n := 0
	for _, window := range s.windows {
		if window.live && window.target.Subscription == subscription {
			n++
		}
	}
	return n
}

// dbmPanelUseRule is part C's use rule: no proxied request is the person's
// use. Use comes only from the screens' activity reports (design C.4: "The
// screens report activity only to /.celikpanel/activity"), so a page left
// open that polls never keeps a window or the panel sign-in alive.
type dbmPanelUseRule struct{}

func (dbmPanelUseRule) IsUse(*http.Request) bool { return false }

// ---- a sign-in the tool no longer holds (design C.7, DBM_RESTARTED) ----

// dbmKillResults are the units' results that prove the instance was killed.
var dbmKillResults = map[string]bool{"signal": true, "core-dump": true, "oom-kill": true, "watchdog": true}

// dbmInstanceRestarted: the Agent reads the subscription's service with a
// result that proves a kill. The Agent's answer carries no service
// invocation, so a restarted instance whose result systemd reset at its new
// start reads as not proven (the generic page); see the design's part C
// amendment.
func (p *Panel) dbmInstanceRestarted(ctx context.Context, subscription int64) bool {
	readCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), dbmStateReadDeadline)
	defer cancel()
	answer, err := dbManagerAgentCall(p, readCtx, "DBManager.State", subscription)
	if err != nil || !answer.OK {
		return false
	}
	for _, unit := range answer.Units {
		if dbmKillResults[unit.Result] {
			return true
		}
	}
	return false
}

// dbmSignInGone answers a window whose sign-in the tool no longer holds:
// with the Agent's proof of a kill every window of the subscription ends
// with "the tool was restarted"; otherwise this window ends with the generic
// page and its end call (the tool's own end of the sign-in).
func (p *Panel) dbmSignInGone(w http.ResponseWriter, ctx context.Context, window dbmWindow) {
	p.dbmSignInGoneFor(w, ctx, window.id, window.target.Subscription)
}

func (p *Panel) dbmSignInGoneFor(w http.ResponseWriter, ctx context.Context, windowID string, subscription int64) {
	if subscription > 0 && p.dbmInstanceRestarted(ctx, subscription) {
		s := &p.dbManager
		now := time.Now()
		s.mu.Lock()
		for id, window := range s.windows {
			if window.target.Subscription == subscription && window.live {
				// The restarted instance's memory went with the old one.
				window.binding = ""
				s.endWindowLocked(id, dbmCodeToolRestarted, now, 0)
			}
		}
		s.mu.Unlock()
		p.dbmRefuse(w, http.StatusUnauthorized, dbmCodeToolRestarted, 0, windowID, true)
		return
	}
	p.dbmRefuse(w, http.StatusUnauthorized, dbmCodeOpenAgain, 0, windowID, true)
}

// ---- endWhere: the immediate ends (design C.5) ----

// dbmFilter names the windows an immediate end is for: every field given
// must match (All: every window).
type dbmFilter struct {
	SessionHash    string
	Account        int
	Subscription   int64
	DatabaseID     int64
	DatabaseUserID int64
	All            bool
}

func (f dbmFilter) matches(w *dbmWindow) bool {
	if f.All {
		return true
	}
	if f == (dbmFilter{}) {
		return false
	}
	return (f.SessionHash == "" || subtle.ConstantTimeCompare([]byte(f.SessionHash), []byte(w.panelSessionHash)) == 1) &&
		(f.Account == 0 || w.userID == f.Account) &&
		(f.Subscription == 0 || w.target.Subscription == f.Subscription) &&
		(f.DatabaseID == 0 || w.target.DatabaseID == f.DatabaseID) &&
		(f.DatabaseUserID == 0 || w.target.DatabaseUserID == f.DatabaseUserID)
}

// endWhere ends the windows filter matches with cause (their end calls go to
// the end workers), or, for dbmRecheck, checks them at once as the sweep does
// (in the background). It returns at once and never waits for the panel's
// database or the Agent; it is called after a writer's commit, outside every
// transaction and lock. With no window open it does nothing.
func (s *dbManagerState) endWhere(filter dbmFilter, cause dbmCode) {
	if s == nil {
		return
	}
	s.mu.Lock()
	if cause == dbmRecheck {
		recheck, any := s.run.recheck, false
		for _, window := range s.windows {
			if window.live && filter.matches(window) {
				any = true
				break
			}
		}
		s.mu.Unlock()
		if recheck != nil && any {
			s.run.work.Add(1)
			go func() {
				defer s.run.work.Done()
				defer func() {
					if recovered := recover(); recovered != nil {
						log.Printf("[dbmanager] a check of the database tool's windows met an error and caught it; the next sweep checks them")
					}
				}()
				recheck(filter)
			}()
		}
		return
	}
	now := time.Now()
	var ends []dbmEnd
	for id, window := range s.windows {
		if filter.matches(window) {
			ends = append(ends, s.endWindowLocked(id, cause, now, 0)...)
		}
	}
	s.mu.Unlock()
	dbmSendEnds(s, ends)
}

// ---- the door's timer ----

// dbmFillPartC installs part C's seams when the door starts in a build that
// carries the screens, on HTTPS; a seam a test set is kept.
func (p *Panel) dbmFillPartC() {
	s := &p.dbManager
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.seams.ender == nil {
		s.seams.ender = dbmPanelEnder{p: p}
	}
	if s.seams.toucher == nil {
		s.seams.toucher = dbmPanelToucher{p: p}
	}
	if s.seams.use == nil {
		s.seams.use = dbmPanelUseRule{}
	}
	if s.seams.stopper == nil {
		s.seams.stopper = dbmPanelStopper{p: p}
	}
	if s.run.recheck == nil {
		s.run.recheck = func(filter dbmFilter) {
			ctx, cancel := context.WithTimeout(context.Background(), dbmSweepEvery)
			defer cancel()
			p.dbmSweep(ctx, time.Now(), filter)
		}
	}
}

// dbmTick is one beat of the door's timer: the sweep while the door listens
// (never while it does not: it starts no instance), a bind again while the
// door waits for a port, and the stops owed or due.
func (p *Panel) dbmTick(now time.Time) {
	defer func() {
		if recovered := recover(); recovered != nil {
			log.Printf("[dbmanager] the database tool's timer met an error and caught it; the panel runs on")
		}
	}()
	view := p.dbManagerListenerView()
	if view.State == dbmListenerListening {
		ctx, cancel := context.WithTimeout(context.Background(), dbmSweepEvery)
		p.dbmSweep(ctx, now, dbmFilter{All: true})
		cancel()
	} else if dbmRebindCodes[view.Code] {
		p.ensureDBManagerDoor()
	}
	p.dbmStopsDue(now)
}

// dbmRebindCodes: the door's closed states it leaves by itself (design C.7:
// "the door retries by itself").
var dbmRebindCodes = map[string]bool{
	"DBM_PORT_IN_USE": true, "DBM_PORT_SITE": true, "DBM_PORT_UNCHECKED": true, "DBM_STATE_UNKNOWN": true,
}

// dbmStopsDue asks again for every stop owed, and stops every instance unused
// for five minutes (or at once after a suspension), each in its own call.
func (p *Panel) dbmStopsDue(now time.Time) {
	s := &p.dbManager
	var calls []int64
	s.mu.Lock()
	for subscription, sub := range s.subs {
		if sub.stop != nil {
			if sub.stop.kind == dbmStopSafety && !sub.stop.calling {
				calls = append(calls, subscription)
			}
			continue
		}
		if !sub.mayRun || sub.working || len(sub.ends) > 0 || s.subscriptionOpenLocked(subscription, now) {
			continue
		}
		if !sub.soon && now.Sub(sub.activity) < dbmUnusedAfter {
			continue
		}
		sub.stop = &dbmStopMark{kind: dbmStopUnused, since: now}
		calls = append(calls, subscription)
	}
	s.mu.Unlock()
	for _, subscription := range calls {
		s.run.work.Add(1)
		go func(subscription int64) {
			defer s.run.work.Done()
			defer func() {
				if recovered := recover(); recovered != nil {
					log.Printf("[dbmanager] a stop of the database tool met an error and caught it; the timer asks again")
				}
			}()
			p.dbmCallStop(subscription)
		}(subscription)
	}
}

// subscriptionOpenLocked: a window or an open pass of the subscription.
func (s *dbManagerState) subscriptionOpenLocked(subscription int64, now time.Time) bool {
	for _, window := range s.windows {
		if window.target.Subscription == subscription {
			return true
		}
	}
	for _, pass := range s.passes {
		if pass.subscription == subscription && now.Before(pass.expires) {
			return true
		}
	}
	return false
}
