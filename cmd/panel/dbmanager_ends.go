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
// December 2026, with fix round 1 of the same day; design
// docs/DBMANAGER-JOIN-DESIGN.md C.4-C.6, D.5).
//
//   - Every end is confirmed. Each subscription has one end worker that sends
//     /v1/end outside the door's lock with a 25 s deadline; an end is
//     confirmed by {"ended":1} or {"ended":0} with the binding remembered.
//     Three tries over about a minute and a half, then the Agent's Stop of
//     that subscription, and every window of it says "stopped to close a
//     window safely". When the Agent cannot be reached the stop is owed
//     ("stop pending"): Opens of that subscription are refused and the
//     door's timer asks again every 30 s.
//   - One safety stop: a confirmed stop covers every end of a binding whose
//     registration connected before it (the instance and its memory are
//     gone), now or later, unless a Prepare ran while the stop was owed or
//     under way (it may have made new sockets): a covered end is dropped, so
//     a window opened after the stop is never cut by the earlier stop's
//     leftovers.
//   - A hung instance: two timed-out touches in a row while it has live
//     windows stop it at once. A long proxied request is not a hang: only
//     the control socket's touch is timed.
//   - The unused stop: five minutes after a subscription's last window ended
//     (and no pass of it is open), the Agent's Stop; a failed one is asked
//     again at the next tick.
//   - endWhere is the one function every writer of design C.5's table calls,
//     after its commit, outside any transaction or lock: it never waits for
//     the panel's database or the Agent.
//   - Every section under the door's lock releases it by defer, every
//     goroutine of the door recovers, and a panic in an Agent or control
//     call is a failed call (dbmCalm): it never leaves a stop marked as
//     under way, a stop unasked or the lock held.
//
// Nothing here logs a binding, a key, a pass or a password.
//
// Kapının bitişleri: her bitiş doğrulanır; doğrulanamazsa o aboneliğin aracı
// durdurulur; doğrulanmış bir durdurma önceki bağlamaların bitişlerini
// karşılar; kullanılmayan araç beş dakika sonra durur.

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

// errDBMCallPanicked: an Agent or control call panicked; the door takes it as
// a call that failed with no known result.
var errDBMCallPanicked = errors.New("the call met an error inside the panel")

// dbmCalm makes one Agent or control call with a panic in it caught and
// answered as errDBMCallPanicked (fix round 1).
func dbmCalm[T any](call func() (T, error)) (out T, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			log.Printf("[dbmanager] a call of the database tool's door met an error and caught it; the panel runs on")
			var zero T
			out, err = zero, errDBMCallPanicked
		}
	}()
	return call()
}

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
	// prepared: a Prepare of the subscription ran while the stop was owed
	// or under way (it may have made new sockets), so the stop, once
	// confirmed, covers no end.
	prepared bool
}

// dbmSubState is what the door knows of one subscription's instance.
type dbmSubState struct {
	// ends are the ends owed, in order; working: its end worker runs.
	ends    []dbmEnd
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
	// epoch counts the confirmed stops of its instance; an end whose epoch
	// is below covered is covered by one (fix round 1); prepares counts its
	// Prepares under way.
	epoch    int64
	covered  int64
	prepares int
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

// background runs work in the door's own goroutine, counted (tests wait for
// it) and with a panic in it caught.
func (s *dbManagerState) background(work func()) {
	s.run.work.Add(1)
	go func() {
		defer s.run.work.Done()
		defer func() {
			if recovered := recover(); recovered != nil {
				log.Printf("[dbmanager] background work of the database tool's door met an error and caught it; the panel runs on")
			}
		}()
		work()
	}()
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

// ---- the tool's removal (fix round 1) ----

// removingNow: a removal of the tool is under way; passes and enters are
// refused with DBM_REMOVING meanwhile.
func (s *dbManagerState) removingNow() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.removing > 0
}

func (s *dbManagerState) beginRemoving() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.removing++
}

// dbmAfterRemoval ends the removal's mark. A removal that went through
// stopped every instance and socket: every stop owed is done, every end owed
// is covered, and the door closes (dbmCloseDoorOff). One that failed leaves
// the door as it was.
func (p *Panel) dbmAfterRemoval(removed bool) {
	s := &p.dbManager
	defer func() {
		// The mark goes whatever happens below.
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.removing > 0 {
			s.removing--
		}
	}()
	// The firewall step's hold (fix round 4 of S3, decision 4): kept, at
	// most dbmFirewallOwnSyncWait, for the operation's own sync after a
	// removal that went through; ended by one that failed.
	s.fwFollow.removalEnded(removed, time.Now())
	if removed {
		p.dbmToolGone()
	}
}

// dbmToolGone is the door's part once the tool is not installed any more:
// after its removal through the panel went through, and when the timer reads
// "not installed" while the door listens (the tool removed beside the panel;
// fix round 2: the same cover, so no queued end retries and then logs a
// safety stop whose cause is wrong). Every instance and socket went with the
// tool: every stop owed is done, every end owed is covered, and the door
// closes (dbmCloseDoorOff), whose windows' ends are covered too.
func (p *Panel) dbmToolGone() {
	s := &p.dbManager
	func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		for _, sub := range s.subs {
			sub.epoch++
			if sub.prepares == 0 {
				sub.covered = sub.epoch
			}
			sub.stop, sub.mayRun, sub.timeouts, sub.soon = nil, false, 0, false
			sub.ends = s.uncoveredLocked(sub, sub.ends)
		}
	}()
	// Every window left (one that was registering when the removal began, or
	// every window when the tool went beside the panel) ends with "turned
	// off"; its end is covered.
	p.dbmCloseDoorOff()
}

// ---- a dial that finds no instance after the tool was removed (fix round 4) ----

// dbmInstalledAtDial is the one read of the installation that dials finding
// no instance share: one Agent read at a time; a dial that comes while it
// runs waits for it and takes its answer. Nothing is kept after it.
type dbmInstalledAtDial struct {
	mu        sync.Mutex
	running   chan struct{}
	installed bool
	err       error
}

// get answers the read under way, or makes one (dbmInstalled: the Agent's
// State with no subscription, five seconds at most, a panic caught).
func (a *dbmInstalledAtDial) get(p *Panel) (bool, error) {
	a.mu.Lock()
	if running := a.running; running != nil {
		a.mu.Unlock()
		<-running
		a.mu.Lock()
		defer a.mu.Unlock()
		return a.installed, a.err
	}
	running := make(chan struct{})
	a.running = running
	a.mu.Unlock()
	installed, err := p.dbmInstalled()
	a.mu.Lock()
	defer a.mu.Unlock()
	a.installed, a.err, a.running = installed, err, nil
	close(running)
	return installed, err
}

// dbmToolGoneAtDial is asked when a dial to a window's instance found nothing
// to connect to: its HTTP socket at a proxied request, its control socket at
// an activity report (fix round 4, after the real-system step of 12 December
// 2026). The tool's removal stops every instance and takes the socket files
// away, so such a dial can be the first sign that the tool was removed beside
// the panel (the Agent's removal called directly; a removal through the panel
// has already ended every window and closed the door, dbmRemovalCall). It
// reads the installation once, shared with the dials of the same moment. When
// the Agent answers "not installed" (DBM_OFF), the door's part of a removal
// starts at once, as the timer's would at its next beat (dbmToolGone, in the
// background so that this request's answer is written while the listener
// closes: every window ends with "turned off", every end owed is covered, the
// listener closes), and the answer is true: the caller answers its window
// "turned off". A read that failed, or any other answer, is false: the dial
// counts as before (two in a row: not reachable). No request but a live
// window's own, admitted one reaches this, and only after its dial failed.
func (p *Panel) dbmToolGoneAtDial() bool {
	installed, err := p.dbManager.atDial.get(p)
	if err != nil || installed {
		return false
	}
	if p.dbManagerListenerView().State == dbmListenerListening {
		// Slice S3: the second closing path says its own cause.
		log.Printf("[dbmanager] a window's request or activity report found no instance and the Agent reads the database tool not installed, so the door closes")
		p.dbManager.background(p.dbmToolGone)
	}
	return true
}

// ---- the end worker (design C.5, "every end is confirmed") ----

// dbmPanelEnder is part C's end seam: it queues the end for the
// subscription's own worker and returns at once.
type dbmPanelEnder struct{ p *Panel }

// End queues an end whose registration's epoch is not known: it is taken as
// the subscription's present one, so no stop confirmed before covers it.
func (e dbmPanelEnder) End(subscription int64, binding string) error {
	epoch := int64(0)
	func() {
		s := &e.p.dbManager
		s.mu.Lock()
		defer s.mu.Unlock()
		if subscription > 0 {
			epoch = s.subLocked(subscription).epoch
		}
	}()
	e.p.dbManager.queueEnd(e.p, dbmEnd{subscription: subscription, binding: binding, epoch: epoch})
	return nil
}

// EndFrom queues an end with its registration's epoch.
func (e dbmPanelEnder) EndFrom(end dbmEnd) error {
	e.p.dbManager.queueEnd(e.p, end)
	return nil
}

// coveredLocked: a confirmed stop of the subscription's instance covers the
// end (its registration connected before that stop, and no Prepare ran
// while it was owed or under way).
func (s *dbManagerState) coveredLocked(sub *dbmSubState, end dbmEnd) bool {
	return end.epoch < sub.covered
}

func (s *dbManagerState) uncoveredLocked(sub *dbmSubState, ends []dbmEnd) []dbmEnd {
	kept := ends[:0]
	for _, end := range ends {
		if !s.coveredLocked(sub, end) {
			kept = append(kept, end)
		}
	}
	return kept
}

func (s *dbManagerState) queueEnd(p *Panel, end dbmEnd) {
	if end.subscription <= 0 || end.binding == "" {
		return
	}
	start := false
	func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		sub := s.subLocked(end.subscription)
		if s.coveredLocked(sub, end) {
			// A stop confirmed after its registration connected covers it.
			return
		}
		sub.ends = append(sub.ends, end)
		start = !sub.working && sub.stop == nil
		if start {
			sub.working = true
		}
	}()
	if start {
		p.dbmStartEndWorker(end.subscription)
	}
}

// dbmStartEndWorker runs a subscription's end worker (its working mark is
// set by the caller).
func (p *Panel) dbmStartEndWorker(subscription int64) {
	s := &p.dbManager
	s.run.work.Add(1)
	go p.dbmEndWorker(subscription)
}

// dbmEndWorker sends one subscription's owed ends one after another. A stop
// of the subscription takes over: the ends owed when it began are covered by
// it; those queued later are sent when it ended, unless it covers them.
func (p *Panel) dbmEndWorker(subscription int64) {
	s := &p.dbManager
	defer s.run.work.Done()
	finished := false
	defer func() {
		if recovered := recover(); recovered != nil {
			log.Printf("[dbmanager] the database tool's end worker met an error and caught it; the panel runs on")
		}
		if finished {
			return
		}
		// A worker that did not finish its own way gives up its mark (the
		// timer starts a new one for ends still owed).
		s.mu.Lock()
		defer s.mu.Unlock()
		s.subLocked(subscription).working = false
	}()
	for {
		var end dbmEnd
		more := false
		func() {
			s.mu.Lock()
			defer s.mu.Unlock()
			sub := s.subLocked(subscription)
			for len(sub.ends) > 0 && sub.stop == nil {
				end, sub.ends = sub.ends[0], sub.ends[1:]
				if !s.coveredLocked(sub, end) {
					more = true
					return
				}
			}
			// Nothing more to send: the mark goes under the same lock, so an
			// end queued after this starts a new worker.
			sub.working, finished = false, true
		}()
		if !more {
			return
		}
		if !p.dbmEndConfirmed(end) {
			p.dbmStopForSafety(subscription)
		}
	}
}

// dbmEndConfirmed sends one end until it is confirmed, three times at most.
// When the door is closing it stops trying (the panel's stop stops every
// instance) and answers true; so does an end a stop confirmed meanwhile
// covers.
func (p *Panel) dbmEndConfirmed(end dbmEnd) bool {
	s := &p.dbManager
	quit := s.quitChan()
	for try := 0; try < dbmEndTries; try++ {
		if try > 0 && !dbmWait(quit, dbmEndRetryWait) {
			return true
		}
		if s.endCovered(end) {
			return true
		}
		ctx, cancel := context.WithTimeout(context.Background(), dbmEndCallDeadline)
		answer, err := dbmCalm(func() (dbmEndAnswer, error) { return dbmEndCall(ctx, end.subscription, end.binding) })
		cancel()
		s.noteControlCall(end.subscription)
		if err == nil && answer.Confirmed() {
			return true
		}
	}
	return s.endCovered(end)
}

func (s *dbManagerState) endCovered(end dbmEnd) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.coveredLocked(s.subLocked(end.subscription), end)
}

// noteControlCall: a control call was made (a connection may start the
// instance).
func (s *dbManagerState) noteControlCall(subscription int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sub := s.subLocked(subscription)
	sub.activity, sub.mayRun = time.Now(), true
}

// beginPrepare and endPrepare count a Prepare under way; one that runs while
// a stop is owed or under way keeps that stop from covering ends.
func (s *dbManagerState) beginPrepare(subscription int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sub := s.subLocked(subscription)
	sub.prepares++
	if sub.stop != nil {
		sub.stop.prepared = true
	}
}

func (s *dbManagerState) endPrepare(subscription int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sub := s.subLocked(subscription)
	if sub.prepares > 0 {
		sub.prepares--
	}
	if sub.stop != nil {
		sub.stop.prepared = true
	}
}

// ---- the stop of one subscription's instance ----

// dbmStopForSafety stops a subscription's instance because an end was not
// confirmed or the instance hung: every window of it ends with the page
// "stopped to close a window safely" (a live window's binding goes with the
// instance's memory; a registering window ends when its registration
// returns, and its end is then owed unless the confirmed stop covers it),
// the owed ends are covered by the stop, and the Agent is asked; when it
// cannot be reached the stop is owed and the door's timer asks again every
// 30 s.
func (p *Panel) dbmStopForSafety(subscription int64) {
	s := &p.dbManager
	now := time.Now()
	marked := false
	func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		sub := s.subLocked(subscription)
		if sub.stop != nil {
			// An unused stop under way becomes this one (owed until
			// confirmed); a stop owed is asked again by the timer.
			sub.stop.kind = dbmStopSafety
			return
		}
		marked = true
		sub.stop = &dbmStopMark{kind: dbmStopSafety, since: now, prepared: sub.prepares > 0}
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
	}()
	if !marked {
		return
	}
	log.Printf("[dbmanager] the panel stops subscription %d's database tool to close a window safely", subscription)
	p.dbmCallStop(subscription)
}

// dbmCallStop asks the Agent for the stop marked on a subscription, unless
// that call is already under way. Its "under way" mark is cleared by defer,
// whatever the call does.
func (p *Panel) dbmCallStop(subscription int64) {
	s := &p.dbManager
	asked := false
	func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		sub := s.subLocked(subscription)
		if sub.stop == nil || sub.stop.calling {
			return
		}
		sub.stop.calling, asked = true, true
		sub.stop.tries++
	}()
	if !asked {
		return
	}
	var err error = errDBMCallPanicked
	restart := false
	defer func() {
		func() {
			s.mu.Lock()
			defer s.mu.Unlock()
			sub := s.subLocked(subscription)
			if sub.stop == nil {
				return
			}
			sub.stop.calling = false
			switch {
			case err == nil:
				// The instance and everything in its memory are gone: the
				// ends owed before are covered (unless a Prepare ran during
				// the stop); those queued since are sent now, unless covered.
				if sub.stop.kind == dbmStopSafety {
					log.Printf("[dbmanager] subscription %d's database tool was stopped", subscription)
				}
				sub.epoch++
				if !sub.stop.prepared && sub.prepares == 0 {
					sub.covered = sub.epoch
				}
				sub.stop, sub.mayRun, sub.timeouts, sub.soon = nil, false, 0, false
				sub.ends = s.uncoveredLocked(sub, sub.ends)
				restart = len(sub.ends) > 0 && !sub.working
				if restart {
					sub.working = true
				}
			case sub.stop.kind == dbmStopSafety:
				sub.stop.reason = dbmStopReason(err)
			default:
				// An unused stop that failed is asked again at the next tick
				// (its mark goes; the timer marks it again while it is due).
				sub.stop = nil
			}
		}()
		if restart {
			p.dbmStartEndWorker(subscription)
		}
	}()
	ctx, cancel := context.WithTimeout(context.Background(), dbmStopDeadline)
	defer cancel()
	_, err = dbmCalm(func() (struct{}, error) { return struct{}{}, s.seams.stop().Stop(ctx, subscription) })
}

// dbmStopError is the Agent's refusal of a stop, by its stable code.
type dbmStopError struct{ code string }

func (e *dbmStopError) Error() string { return "the Agent did not stop the database tool: " + e.code }

const dbmAgentNotAnswering = "DBM_AGENT_NOT_ANSWERING"

// dbmStopReason is a stop's or a start's reason: the Agent's code, the call
// policy's refusal for this server's system (its own state, never "the Agent
// is not answering"), or the Agent not answering.
func dbmStopReason(err error) string {
	var refused *dbmStopError
	if errors.As(err, &refused) {
		return refused.code
	}
	switch {
	case errors.Is(err, errDBManagerNotBuilt):
		return string(dbmCodeNotAvailable)
	case dbmPlatformRefused(err):
		return string(dbmCodePlatformRefused)
	}
	return dbmAgentNotAnswering
}

// dbmPlatformRefused: the panel's own call policy refused the Agent call on
// this server's system (agent_rpc_policy.go); nothing was sent. The policy's
// classes are not changed here.
func dbmPlatformRefused(err error) bool {
	return errors.Is(err, errAgentRPCPlatformCapabilityDenied)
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
	answer, err := dbmCalm(func() (dbmTouchAnswer, error) { return dbmTouchCall(ctx, subscription, binding) })
	s.noteControlCall(subscription)
	if err != nil {
		if dbmControlFailureOf(err) == dbmControlUnknown && errors.Is(ctx.Err(), context.DeadlineExceeded) {
			hung := false
			func() {
				s.mu.Lock()
				defer s.mu.Unlock()
				sub := s.subLocked(subscription)
				sub.timeouts++
				hung = sub.timeouts >= dbmHungTouches && s.liveWindowsLocked(subscription) > 0
			}()
			if hung {
				log.Printf("[dbmanager] subscription %d's database tool does not answer its control calls", subscription)
				s.background(func() { t.p.dbmStopForSafety(subscription) })
			}
		}
		return err
	}
	func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.subLocked(subscription).timeouts = 0
	}()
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
	if cause == dbmRecheck {
		var recheck func(dbmFilter)
		any := false
		func() {
			s.mu.Lock()
			defer s.mu.Unlock()
			recheck = s.run.recheck
			for _, window := range s.windows {
				if window.live && filter.matches(window) {
					any = true
					return
				}
			}
		}()
		if recheck != nil && any {
			s.background(func() { recheck(filter) })
		}
		return
	}
	now := time.Now()
	dbmSendEnds(s, s.locked(func() []dbmEnd {
		var ends []dbmEnd
		for id, window := range s.windows {
			if filter.matches(window) {
				ends = append(ends, s.endWindowLocked(id, cause, now, 0)...)
			}
		}
		return ends
	}))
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

// dbmTick is one beat of the door's timer. While the door listens: the
// Agent's read of the installation (fix round 1: "not installed" ends every
// window and closes the door; a read that failed closes nothing), then the
// sweep (never while the door does not listen: it starts no instance). While
// it does not: the way back to a bound door (dbmRebind) for a closed state
// it leaves by itself. Then the stops owed or due.
func (p *Panel) dbmTick(now time.Time) {
	defer func() {
		if recovered := recover(); recovered != nil {
			log.Printf("[dbmanager] the database tool's timer met an error and caught it; the panel runs on")
		}
	}()
	view := p.dbManagerListenerView()
	switch {
	case view.State == dbmListenerListening:
		installed, err := p.dbmInstalled()
		var notReady *dbmInstallStateError
		if err == nil && !installed {
			// Slice S3: the first of the two closing paths says its own cause.
			log.Printf("[dbmanager] the timer's reading found the database tool not installed while its door listened, so the door closes")
			p.dbmToolGone()
			break
		}
		if errors.As(err, &notReady) && dbmDoorClosesOn(notReady) {
			// Fix round 1 of S3 (decision 2): a tool verified partly installed
			// closes the door, and a record that cannot be read fails closed.
			// The instances are not known to be gone: no stop or end is
			// counted as done; every window ends with its end call.
			log.Printf("[dbmanager] the timer's reading found the database tool %s while its door listened, so the door closes", notReady.code)
			p.dbmCloseDoorFor(dbmCode(notReady.code), dbmCodeOpenAgain)
			break
		}
		ctx, cancel := context.WithTimeout(context.Background(), dbmSweepEvery)
		p.dbmSweep(ctx, now, dbmFilter{All: true})
		cancel()
	case dbmRebindCodes[view.Code]:
		p.dbmRebind(now)
	}
	p.dbmStopsDue(now)
	// Fix rounds 1 and 2 of S3: CelikPanel's firewall as the administrator's
	// note reads it (decision 5), and the door's step that takes 1925 out of
	// it by itself only when that port is the one difference (decision 1).
	p.dbmFirewallBeat(now)
}

// dbmRebindCodes: the door's closed states it leaves by itself (design C.7:
// "the door retries by itself"); fix round 1 adds the tool turned on later
// (DBM_OFF) and a stop of the earlier instances that failed on the way back
// (DBM_STARTING, DBM_STOP_FAILED, DBM_PLATFORM_REFUSED after the panel's
// start). Fix round 1 of S3 (decision 2) adds the Agent's own codes the door
// now keeps (partly installed, a record that cannot be read, no program).
var dbmRebindCodes = map[string]bool{
	"DBM_PORT_IN_USE": true, "DBM_PORT_SITE": true, "DBM_PORT_UNCHECKED": true, "DBM_STATE_UNKNOWN": true,
	"DBM_OFF": true, "DBM_STARTING": true, "DBM_STOP_FAILED": true, "DBM_PLATFORM_REFUSED": true,
	"DBM_PARTLY_INSTALLED": true, "DBM_RECORD_UNREADABLE": true, "DBM_NOT_CARRIED": true,
}

// dbmStopsDue asks again for every stop owed, stops every instance unused
// for five minutes (or at once after a suspension), each in its own call,
// and starts an end worker for ends owed that have none.
func (p *Panel) dbmStopsDue(now time.Time) {
	s := &p.dbManager
	var calls, workers []int64
	func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		for subscription, sub := range s.subs {
			if sub.stop != nil {
				if sub.stop.kind == dbmStopSafety && !sub.stop.calling {
					calls = append(calls, subscription)
				}
				continue
			}
			if len(sub.ends) > 0 && !sub.working {
				sub.working = true
				workers = append(workers, subscription)
				continue
			}
			if !sub.mayRun || sub.working || len(sub.ends) > 0 || s.subscriptionOpenLocked(subscription, now) {
				continue
			}
			if !sub.soon && now.Sub(sub.activity) < dbmUnusedAfter {
				continue
			}
			sub.stop = &dbmStopMark{kind: dbmStopUnused, since: now, prepared: sub.prepares > 0}
			calls = append(calls, subscription)
		}
	}()
	for _, subscription := range workers {
		p.dbmStartEndWorker(subscription)
	}
	for _, subscription := range calls {
		subscription := subscription
		s.background(func() { p.dbmCallStop(subscription) })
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
