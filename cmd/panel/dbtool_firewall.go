package main

import (
	"context"
	"log"
	"sync"
	"time"

	"github.com/alicelik/celikpanel/internal/panellisten"
	"github.com/alicelik/celikpanel/internal/transport"
)

// Port 1924 in CelikPanel's firewall (slice B1, 30 November 2026).
//
// Both tools' catalogue entries ask the firewall for TCP 1924
// (internal/core FirewallPorts), so an install or a removal of a tool opens
// or closes it with the sync those already make. A server that had a tool
// before this release gets ONE step after the panel's start:
//
//   - it waits at least dbToolsFirewallFirstWait (3 minutes) after the start,
//     so it runs after the update's completion and its Agent ledger check and
//     never extends the update's wait for the Agent;
//   - then it waits for a quiet server (no update just admitted, no panel or
//     Agent change, no host lock or package manager: the remote-database
//     pattern) and takes the background mutation lease;
//   - it reads the firewall's state (read only) and syncs once only when the
//     firewall is on, 1924 is not applied and a tool is installed;
//   - a sync that fails is a Problems now line with "Open the port" (the same
//     sync, from the administrator); nothing else is retried by itself.
//
// With CelikPanel's firewall off nothing is touched: the tools card says
// where the tools open and what to let in. The provider's own firewall is
// checked from the person's browser (the card's check, dbtool_gate.go ping).
//
// Güvenlik duvarında 1924: araç kurulurken/kaldırılırken açılır/kapanır;
// daha önce aracı olan sunucuda başlangıçtan en az 3 dakika sonra, sunucu
// sakinken, duvar açıksa ve 1924 uygulanmamışsa bir kez eşitlenir.

var (
	dbToolsFirewallFirstWait = 3 * time.Minute
	dbToolsFirewallRetry     = 5 * time.Minute
	dbToolsFirewallAttempts  = 12
	dbToolsFirewallSleep     = time.Sleep
	dbToolsFirewallNow       = time.Now

	// dbToolsFirewallQuiet: no update just admitted, the Agent connected and
	// the server's mutation readiness ready (database_remote_start.go).
	dbToolsFirewallQuiet = func(p *Panel, ctx context.Context) bool { return databaseRemoteHostQuiet(p, ctx) }
	// dbToolsFirewallBegin takes the background mutation lease (no setup run,
	// no operation, no Agent job) or answers false.
	dbToolsFirewallBegin = func(p *Panel, ctx context.Context) (func(), bool) { return p.tryBackgroundServiceMutation(ctx) }
	// dbToolsFirewallStatus reads the firewall's state (read only).
	dbToolsFirewallStatus = func(p *Panel, ctx context.Context) (transport.FirewallStatusResponse, error) {
		var status transport.FirewallStatusResponse
		readCtx, cancel := context.WithTimeout(ctx, agentRPCNetworkReadTimeout+10*time.Second)
		defer cancel()
		err := p.callAgentContext(readCtx, "Agent.FirewallStatus", &transport.Empty{}, &status)
		return status, err
	}
	// dbToolsFirewallSyncLocked is the existing sync under the lease the step
	// holds; dbToolsFirewallSync takes the lock itself (the administrator's
	// "Open the port").
	dbToolsFirewallSyncLocked = func(p *Panel, ctx context.Context) error { return p.syncFirewallLocked(ctx) }
	dbToolsFirewallSync       = func(p *Panel, ctx context.Context) error { return p.syncFirewall(ctx) }
)

// dbToolsFirewallState is the step's last outcome and the card's last read.
type dbToolsFirewallState struct {
	mu         sync.Mutex
	failed     bool
	failedAt   time.Time
	observed   string
	observedAt time.Time
}

const (
	dbToolsFirewallApplied    = "applied"
	dbToolsFirewallNotApplied = "not_applied"
	dbToolsFirewallOff        = "off"
	dbToolsFirewallUnknown    = "unknown"
	dbToolsFirewallFailed     = "failed"
	// dbToolsFirewallViewFresh: the card reads the Agent at most this often.
	dbToolsFirewallViewFresh = time.Minute
)

func (f *dbToolsFirewallState) failure() (bool, time.Time) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.failed, f.failedAt
}

// record keeps a sync's outcome: a failure is a Problems now line until a
// sync succeeds.
func (f *dbToolsFirewallState) record(ok bool, at time.Time) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.failed = !ok
	if !ok {
		f.failedAt = at
	}
	f.observedAt = time.Time{}
}

func (f *dbToolsFirewallState) observe(state string, at time.Time) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.observed, f.observedAt = state, at
}

// startDBToolsFirewallStep runs the step once after the start, in the
// background. It never returns an error and never panics into the panel.
func (p *Panel) startDBToolsFirewallStep(startedAt time.Time) {
	go func() {
		defer func() {
			if recovered := recover(); recovered != nil {
				log.Printf("[dbtools] the firewall step for port %d stopped (%v); it runs again at the next start", panellisten.DBToolsPort, recovered)
			}
		}()
		dbToolsFirewallSleep(dbToolsFirewallFirstWait)
		for attempt := 0; attempt < dbToolsFirewallAttempts; attempt++ {
			ctx, cancel := context.WithTimeout(context.Background(), agentRPCDeploymentTimeout+2*time.Minute)
			done := p.dbToolsFirewallStepOnce(ctx, startedAt)
			cancel()
			if done {
				return
			}
			dbToolsFirewallSleep(dbToolsFirewallRetry)
		}
		log.Printf("[dbtools] the firewall step for port %d could not run (the server stayed busy or the Agent did not answer); it runs again at the next start", panellisten.DBToolsPort)
	}()
}

// dbToolsFirewallStepOnce is one attempt; done is true when the outcome is
// final (nothing to do, synced, or the sync failed and Problems now says so).
func (p *Panel) dbToolsFirewallStepOnce(ctx context.Context, startedAt time.Time) bool {
	if dbToolsFirewallNow().Sub(startedAt) < dbToolsFirewallFirstWait {
		return false
	}
	if !dbToolsFirewallQuiet(p, ctx) {
		return false
	}
	release, ok := dbToolsFirewallBegin(p, ctx)
	if !ok {
		return false
	}
	defer release()
	status, err := dbToolsFirewallStatus(p, ctx)
	if err != nil || status.Error != "" {
		return false
	}
	now := dbToolsFirewallNow()
	if !status.Enabled {
		p.dbTools.firewall.observe(dbToolsFirewallOff, now)
		return true
	}
	if dbToolsPortApplied(status) {
		p.dbTools.firewall.observe(dbToolsFirewallApplied, now)
		return true
	}
	installed, err := readInstalledServices(p, ctx)
	if err != nil {
		return false
	}
	tool := false
	for _, id := range installed {
		if _, known := dbToolNames[id]; known {
			tool = true
		}
	}
	if !tool {
		return true
	}
	err = dbToolsFirewallSyncLocked(p, ctx)
	p.dbTools.firewall.record(err == nil, now)
	if err != nil {
		log.Printf("[dbtools] the firewall did not let port %d in: %v; Problems now offers Open the port", panellisten.DBToolsPort, err)
	} else {
		log.Printf("[dbtools] the firewall lets port %d in for the database tools", panellisten.DBToolsPort)
	}
	return true
}

func dbToolsPortApplied(status transport.FirewallStatusResponse) bool {
	for _, port := range status.TCPPorts {
		if port == panellisten.DBToolsPort {
			return true
		}
	}
	return false
}

// dbToolsFirewallView is what the administrator's tools card says about
// CelikPanel's firewall: applied, not applied, off, failed (the step's or
// "Open the port"'s sync failed) or unknown. A read, at most once a minute.
func (p *Panel) dbToolsFirewallView(ctx context.Context) string {
	f := &p.dbTools.firewall
	if failed, _ := f.failure(); failed {
		return dbToolsFirewallFailed
	}
	f.mu.Lock()
	observed, at := f.observed, f.observedAt
	f.mu.Unlock()
	if observed != "" && time.Since(at) < dbToolsFirewallViewFresh {
		return observed
	}
	if p == nil || p.agentClient == nil {
		return dbToolsFirewallUnknown
	}
	status, err := dbToolsFirewallStatus(p, ctx)
	if err != nil || status.Error != "" {
		return dbToolsFirewallUnknown
	}
	state := dbToolsFirewallNotApplied
	switch {
	case !status.Enabled:
		state = dbToolsFirewallOff
	case dbToolsPortApplied(status):
		state = dbToolsFirewallApplied
	}
	f.observe(state, time.Now())
	return state
}
