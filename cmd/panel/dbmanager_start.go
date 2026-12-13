package main

import (
	"context"
	"log"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

// The panel's start and clean stop for the database tool (slice S2b, part C;
// design C.6, C.5's last rows).
//
// The panel cannot learn which instances run by connecting (a connection
// starts one), so at its start it asks the Agent DBManager.StopInstances,
// which stops every instance and leaves the sockets listening, and the door
// binds only after that returned OK. The panel tries again by itself after
// 2, 4, 8, 16 and 30 seconds and then every 30 seconds; the door stays closed
// meanwhile with DBM_STARTING, and after two minutes with DBM_STOP_FAILED and
// the Agent's reason. Reading the state never repeats the stop (P0.2): only
// this loop calls it (and, after the tool was turned off and on again, the
// timer's way back, dbmRebind). At a clean stop the panel asks StopInstances
// once more within a few seconds, beside the panel's own shutdown, and waits
// for that close before it exits (panelStopOrder, fix round 1): it never
// delays the panel's stop or an update beyond its bound; when it does not
// finish, the next start's stop covers it.
//
// Panelin başlangıcında aracın önceki örnekleri durdurulur; kapı ancak sonra
// açılır. Durdurma kendiliğinden yeniden denenir; durumu okumak onu
// tekrarlamaz.

const (
	// dbmStartStopFailedAfter: DBM_STARTING becomes DBM_STOP_FAILED.
	dbmStartStopFailedAfter = 2 * time.Minute
	// dbmStartStopDeadline bounds one StopInstances at the start.
	dbmStartStopDeadline = time.Minute
)

// dbmCleanStopDeadline bounds the clean stop's StopInstances; a variable only
// so tests can shorten it.
var dbmCleanStopDeadline = 5 * time.Second

// dbmStopInstancesCall is the Agent's StopInstances; swapped by tests.
var dbmStopInstancesCall = func(p *Panel, ctx context.Context) (transport.DBManagerResponse, error) {
	return dbManagerAgentCall(p, ctx, "DBManager.StopInstances", 0)
}

// dbmStartDelays: the waits between the start's tries (then every 30 s).
var dbmStartDelays = []time.Duration{2 * time.Second, 4 * time.Second, 8 * time.Second, 16 * time.Second, 30 * time.Second}

func dbmStartDelay(attempt int) time.Duration {
	if attempt < len(dbmStartDelays) {
		return dbmStartDelays[attempt]
	}
	return dbmSweepEvery
}

// dbmRunDoor is the door's own goroutine: the start's stop (retried until it
// succeeds), the bind, then the timer every 30 s until the panel stops.
func (p *Panel) dbmRunDoor() {
	defer func() {
		if recovered := recover(); recovered != nil {
			log.Printf("[dbmanager] the database tool's door stopped its work after an error; the panel runs on without it")
		}
	}()
	quit := p.dbManager.quitChan()
	if !p.dbmStartLoop(quit, time.Now()) {
		return
	}
	p.bindDBManagerDoor()
	// Fix round 2 of S3 (decision 1): the administrator's note reads
	// CelikPanel's firewall as soon as the door bound, not a beat later.
	p.dbmFirewallBeat(time.Now())
	kick := p.dbManager.kickChan()
	for dbmWaitBeat(quit, kick, dbmSweepEvery) {
		p.dbmTick(time.Now())
	}
}

// dbmWaitBeat waits for the timer's next beat or a kick (slice S3: the tool
// was just turned on or off, so the door reads the installation now instead
// of at the next beat); false when the door is closing. The wait itself is
// the timer's own dbmWait (the tests' seam for the beat); a kick ends it
// early the way a closing door would, and is then told apart from a close.
// A kick taken while the beat ends anyway is harmless: the beat follows.
func dbmWaitBeat(quit <-chan struct{}, kick <-chan struct{}, d time.Duration) bool {
	early := make(chan struct{})
	done := make(chan struct{})
	go func() {
		select {
		case <-quit:
		case <-kick:
		case <-done:
			return
		}
		close(early)
	}()
	beat := dbmWait(early, d)
	close(done)
	if beat {
		return true
	}
	select {
	case <-quit:
		return false
	default:
		return true
	}
}

// kickChan is the door's kick channel: one kick waits at most, so kicks never
// block and never pile up.
func (s *dbManagerState) kickChan() chan struct{} {
	s.kickOnce.Do(func() { s.kick = make(chan struct{}, 1) })
	return s.kick
}

// dbmKick asks the door's goroutine for one beat now (slice S3): after the
// tool's install or removal through the panel finished. It never blocks and
// never calls the Agent itself: the beat reads the installation once, as the
// timer's does (a door that listens finds a removed tool gone; a door that
// is closed with DBM_OFF stops the earlier instances and binds). Without a
// running door (no screens, no HTTPS) the kick is dropped.
func (p *Panel) dbmKick() {
	select {
	case p.dbManager.kickChan() <- struct{}{}:
	default:
	}
}

// dbmStartLoop tries the start's stop until it succeeds (true) or the panel
// stops (false). After each try that did not succeed, the door's firewall
// step runs too (fix round 2 of S3, decision 1): while the stop keeps
// failing (DBM_STOP_FAILED after two minutes, DBM_PLATFORM_REFUSED at once)
// no door holds 1925, and a rule the earlier process left is taken out by
// the same narrowed step as the timer's.
func (p *Panel) dbmStartLoop(quit <-chan struct{}, begun time.Time) bool {
	for attempt := 0; ; attempt++ {
		if p.dbmStartStop(begun, time.Now()) {
			return true
		}
		p.dbmFirewallBeat(time.Now())
		if !dbmWait(quit, dbmStartDelay(attempt)) {
			return false
		}
	}
}

// dbmFirewallBeat is the door's firewall part of a beat: the reading of
// CelikPanel's firewall (at most once a minute) and the door's step.
func (p *Panel) dbmFirewallBeat(now time.Time) {
	p.dbmFirewallRefresh(now)
	p.dbmFirewallFollowUp(now)
}

// dbmRunWithoutDoor is the beat of a door that never runs (a panel without
// HTTPS: no timer of the door's own): only the door's firewall step, so that
// a rule an earlier process left on 1925 is taken out by the same narrowed
// step (fix round 2 of S3, decision 1). It ends when the panel stops.
func (p *Panel) dbmRunWithoutDoor() {
	defer func() {
		if recovered := recover(); recovered != nil {
			log.Printf("[dbmanager] the database tool's firewall step stopped its work after an error; the panel runs on without it")
		}
	}()
	quit := p.dbManager.quitChan()
	for dbmWait(quit, dbmSweepEvery) {
		p.dbmFirewallBeat(time.Now())
	}
}

// dbmStartStop is one try of the start's stop; it records the door's state.
func (p *Panel) dbmStartStop(begun, now time.Time) bool {
	ctx, cancel := context.WithTimeout(context.Background(), dbmStartStopDeadline)
	answer, err := dbmCalm(func() (transport.DBManagerResponse, error) { return dbmStopInstancesCall(p, ctx) })
	cancel()
	reason := ""
	switch {
	case err != nil:
		// The Agent not answering, or the panel's own call policy refusing
		// the call on this server's system (its own state, fix round 1).
		reason = dbmStopReason(err)
	case !answer.OK:
		reason = dbmAgentCode(answer)
	}
	l := &p.dbManager.listener
	l.mu.Lock()
	defer l.mu.Unlock()
	if reason == "" {
		l.stopped, l.reason = true, ""
		// Slice S3: the first successful stop of this panel process says so
		// once (its failures are logged once too).
		if !l.stopLogged {
			l.stopLogged = true
			log.Printf("[dbmanager] the database tool's earlier instances are stopped; its door may open")
		}
		if l.state != dbmListenerListening {
			l.state, l.code = dbmListenerClosed, "DBM_STARTING"
		}
		return true
	}
	code := "DBM_STARTING"
	switch {
	case reason == string(dbmCodePlatformRefused):
		// The panel's own call policy refuses service calls on this server's
		// system: its own state at once, never "starting" (fix round 1). The
		// loop goes on asking; nothing is sent to the Agent meanwhile.
		code = reason
	case now.Sub(begun) >= dbmStartStopFailedAfter:
		code = "DBM_STOP_FAILED"
	}
	if l.state != dbmListenerListening {
		l.state, l.code, l.reason = dbmListenerClosed, code, reason
	}
	if code != "DBM_STARTING" && !l.failedLogged {
		l.failedLogged = true
		log.Printf("[dbmanager] the panel has not yet closed the database tool's earlier instances (%s); it keeps trying by itself", reason)
	}
	return false
}

// dbmCleanStop is the clean stop's StopInstances: once, bounded, and only
// where the door could run (a build with the screens, on HTTPS).
func (p *Panel) dbmCleanStop(ctx context.Context) {
	l := &p.dbManager.listener
	l.mu.Lock()
	ran := l.config != nil
	l.mu.Unlock()
	if !ran {
		return
	}
	stopCtx, cancel := context.WithTimeout(ctx, dbmCleanStopDeadline)
	defer cancel()
	if _, err := dbmCalm(func() (transport.DBManagerResponse, error) { return dbmStopInstancesCall(p, stopCtx) }); err != nil {
		log.Printf("[dbmanager] the database tool's instances were not confirmed stopped at the panel's stop; the next start stops them")
	}
}
