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
	for dbmWait(quit, dbmSweepEvery) {
		p.dbmTick(time.Now())
	}
}

// dbmStartLoop tries the start's stop until it succeeds (true) or the panel
// stops (false).
func (p *Panel) dbmStartLoop(quit <-chan struct{}, begun time.Time) bool {
	for attempt := 0; ; attempt++ {
		if p.dbmStartStop(begun, time.Now()) {
			return true
		}
		if !dbmWait(quit, dbmStartDelay(attempt)) {
			return false
		}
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
