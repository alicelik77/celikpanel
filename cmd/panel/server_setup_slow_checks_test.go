package main

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/transport"
)

// slowSetupChecks stands in for the clock of the final check: an answer that
// "needs" longer than its question's own time finds that time ended.
type slowSetupChecks struct {
	mu     sync.Mutex
	limit  time.Duration
	end    context.CancelFunc
	limits map[string]time.Duration
	left   chan struct{}
}

func slowSetupCheckClock(t *testing.T) *slowSetupChecks {
	t.Helper()
	clock := &slowSetupChecks{limits: map[string]time.Duration{}, left: make(chan struct{})}
	old := serverSetupCheckTime
	serverSetupCheckTime = func(ctx context.Context, id string, limit time.Duration) (context.Context, context.CancelFunc) {
		own, cancel := context.WithCancel(ctx)
		clock.mu.Lock()
		clock.limit, clock.end, clock.limits[id] = limit, cancel, limit
		clock.mu.Unlock()
		return own, cancel
	}
	t.Cleanup(func() { serverSetupCheckTime = old; close(clock.left) })
	return clock
}

// spend takes d of the current question's time; past it the caller has left
// and this answer comes to nobody.
func (c *slowSetupChecks) spend(d time.Duration) {
	c.mu.Lock()
	c.limit -= d
	over, end := c.limit < 0, c.end
	c.mu.Unlock()
	if over {
		end()
		<-c.left
	}
}

type slowSetupChecksAgent struct {
	*setupComponentsTestAgent
	clock *slowSetupChecks
	needs map[string]time.Duration
}

func (a *slowSetupChecksAgent) PanelRenewalReadiness(_ *transport.PanelRenewalReadinessRequest, out *transport.PanelRenewalReadinessResponse) error {
	a.clock.spend(a.needs["panel_renewal"])
	out.Ready, out.Code = true, "ready"
	return nil
}

func (a *slowSetupChecksAgent) FirewallStatus(_ *transport.Empty, out *transport.FirewallStatusResponse) error {
	a.clock.spend(a.needs["firewall"])
	*out = transport.FirewallStatusResponse{Enabled: true, EngineAvailable: true, PersistenceState: "ready", SSHPorts: []int{22}, TCPPorts: []int{22, 80, 443, panelPort()}}
	return nil
}

func (a *slowSetupChecksAgent) InstalledServiceIDsStrict(request *transport.Empty, out *[]string) error {
	a.clock.spend(a.needs["installed"])
	return a.setupComponentsTestAgent.InstalledServiceIDsStrict(request, out)
}

func (a *slowSetupChecksAgent) GetServices(request *transport.Empty, out *[]core.Service) error {
	a.clock.spend(a.needs["services"])
	return a.setupComponentsTestAgent.GetServices(request, out)
}

func (a *slowSetupChecksAgent) ListNodeVersions(request *transport.Empty, out *transport.NodeVersionsResponse) error {
	a.clock.spend(a.needs["node"])
	return a.setupComponentsTestAgent.ListNodeVersions(request, out)
}

func slowSetupCheckStates(t *testing.T, needs map[string]time.Duration) (map[string]string, *slowSetupChecks) {
	t.Helper()
	f, state := setupOperationFixture(t)
	clock := slowSetupCheckClock(t)
	a := &slowSetupChecksAgent{setupComponentsTestAgent: attachSetupComponentsAgent(t, f), clock: clock, needs: needs}
	a.versions = []string{"22.14.0"}
	state.Draft.NodeVersion = "22.14.0"
	draft := customSetupPlanForTest(t, f, state, "node").Draft
	attachTestAgent(t, f, a)
	seedInstalledServices(f.agent, "nginx", "certbot", "nftables")
	f.agent.active["nginx"] = true
	checks, err := f.panel.serverSetupCompletionChecks(context.Background(), draft)
	if err != nil {
		t.Fatal(err)
	}
	states := map[string]string{}
	for _, check := range checks {
		states[check.ID] = check.State
	}
	return states, clock
}

// 26 December 2026: on a slow server every check answered, together in more
// than the 18 s they shared, so setup asked every 20 s and never finished.
func TestServerSetupFinalCheckHearsEverySlowAnswer(t *testing.T) {
	const slow = 40 * time.Second
	states, _ := slowSetupCheckStates(t, map[string]time.Duration{"panel_renewal": slow, "firewall": slow, "installed": slow, "services": slow, "node": slow})
	for _, id := range []string{"panel_renewal", "firewall", "services"} {
		if states[id] != "ready" {
			t.Fatalf("%s answered late and was reported %q: %v", id, states[id], states)
		}
	}
}

// A program that never answers costs its own question only: it is said as not
// known, and what the others answered stays.
func TestServerSetupFinalCheckLeavesOnlyAHangingCheckUnknown(t *testing.T) {
	for id, reported := range map[string]string{"firewall": "firewall", "panel_renewal": "panel_renewal", "services": "services", "node": "services"} {
		t.Run(id, func(t *testing.T) {
			states, _ := slowSetupCheckStates(t, map[string]time.Duration{id: 24 * time.Hour})
			for _, other := range []string{"panel_renewal", "firewall", "services"} {
				want := "ready"
				if other == reported {
					want = "unknown"
				}
				if states[other] != want {
					t.Fatalf("%s hangs, %s reported %q, want %q: %v", id, other, states[other], want, states)
				}
			}
		})
	}
}

// The limits follow each other: the Agent's own time, the question's time,
// and the whole pass the page may ask for.
func TestServerSetupFinalCheckLimitsStayInStep(t *testing.T) {
	const agentRenewalQuestion, agentDNSReadiness = 30 * time.Second, 40 * time.Second
	if serverSetupAgentCheckLimit <= agentRenewalQuestion || serverSetupDNSCheckLimit <= 3*agentDNSReadiness {
		t.Fatal("a question ends before the Agent's own answer")
	}
	whole := 3*serverSetupListenerCheckLimit + 6*serverSetupAgentCheckLimit + serverSetupDNSCheckLimit + serverSetupMailHealthLimit + 4*time.Second
	if serverSetupCheckPassLimit <= whole {
		t.Fatalf("a pass may take %s and is cut at %s", whole, serverSetupCheckPassLimit)
	}
	ctx := withAgentRPCReadTime(context.Background(), serverSetupAgentCheckLimit)
	if got := agentRPCCallTime(ctx, agentRPCQuickReadTimeout); got != serverSetupAgentCheckLimit {
		t.Fatalf("the call ends after %s, before the question's own time", got)
	}
	if got := agentRPCCallTime(context.Background(), agentRPCQuickReadTimeout); got != agentRPCQuickReadTimeout {
		t.Fatalf("an ordinary page's read takes %s", got)
	}
}

// The panel's own address that did not answer in time is not known; a refused
// connection is an answer.
func TestServerSetupPanelAddressThatDoesNotAnswerIsNotKnown(t *testing.T) {
	ended, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()
	if ready, err := setupTLSReady(ended, "panel.example.test"); ready || err == nil {
		t.Fatalf("ready %v, error %v", ready, err)
	}
}
