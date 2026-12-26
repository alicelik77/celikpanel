package main

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

// cutDNSPackage is the state after the power went inside the DNS server's own
// package (real-system re-try, 27 December 2026): the Agent recorded the DNS
// change as failed, dpkg holds an unfinished package, and until that is
// finished the Agent answers no question about the DNS server.
type cutDNSPackage struct {
	*setupDNSOutcomeFixture
	unfinished atomic.Bool
}

func newCutDNSPackage(t *testing.T, finish func(context.Context) (transport.FinishPackagesResponse, error)) *cutDNSPackage {
	t.Helper()
	openPDNSPairedPrimaryGateForTest(t)
	first, longest := startupPackagesFirstPause.get(), startupPackagesLongestPause.get()
	startupPackagesFirstPause.set(5 * time.Millisecond)
	startupPackagesLongestPause.set(10 * time.Millisecond)
	t.Cleanup(func() {
		startupPackagesFirstPause.set(first)
		startupPackagesLongestPause.set(longest)
	})
	c := &cutDNSPackage{}
	c.unfinished.Store(true)
	stubPackageFinish(t, func() (transport.UnfinishedPackagesResponse, error) {
		if c.unfinished.Load() {
			return transport.UnfinishedPackagesResponse{State: transport.UnfinishedPackagesFound, Packages: []string{"pdns-server"}}, nil
		}
		return transport.UnfinishedPackagesResponse{State: transport.UnfinishedPackagesNone}, nil
	}, finish)
	agent := newDNSEngineTestAgent()
	agent.switchError = "DNS engine switch did not complete; inspect the agent log"
	agent.readinessAfterSwitchError = "DNS backend readiness is unavailable"
	c.setupDNSOutcomeFixture = newSetupDNSOutcomeFixture(t, freshPDNSPrimaryDraft(), agent)
	c.poll(t)
	if c.execution.Status != "waiting" || c.execution.Error == nil || c.execution.Error.Code != serverSetupDNSAgentFailedCode {
		t.Fatalf("setup before the start: %+v", c.execution)
	}
	return c
}

// finishPackages is what the package manager's run leaves behind.
func (c *cutDNSPackage) finishPackages() {
	c.agent.mu.Lock()
	c.agent.readinessAfterSwitchError = ""
	c.agent.mu.Unlock()
	c.unfinished.Store(false)
}

// start is the panel's start-up recovery as main runs it.
func (c *cutDNSPackage) start(t *testing.T) {
	t.Helper()
	_, err := c.f.panel.recoverInterruptedServiceOperations(context.Background())
	if err == nil || !strings.Contains(err.Error(), "verify DNS engine rollback during recovery") {
		t.Fatalf("start-up recovery = %v, want the unproven DNS undo", err)
	}
	c.f.panel.markSubsystemDegraded(degradedSubsystemServiceOperations, errCodeStartupRecoveryFailed, err)
}

func (c *cutDNSPackage) switchPhase(t *testing.T) string {
	t.Helper()
	persisted, err := readDNSEngineSwitchByRequest(context.Background(), c.f.database.GetDB(), c.execution.Steps[0].RequestID)
	if err != nil {
		t.Fatal(err)
	}
	return persisted.Phase
}

func (c *cutDNSPackage) press(t *testing.T) (int, string) {
	t.Helper()
	got := requestPackageFinish(t, c.f.panel, http.MethodPost, c.f.userID, `{"request_id":"`+mustServiceOperationRequestID(t)+`"}`)
	return got.Code, got.Body.String()
}

func closedCode(p *Panel) string {
	entry, held := p.subsystemDegraded(degradedSubsystemServiceOperations)
	if !held {
		return ""
	}
	return entry.Code
}

// finding 1, with the button: the first press works, the interrupted DNS change
// is settled by the panel itself, and the changes are open again without a
// restart.
func TestFinishPassesAStartThatWaitsForThePackages(t *testing.T) {
	var c *cutDNSPackage
	var runs atomic.Int32
	c = newCutDNSPackage(t, func(context.Context) (transport.FinishPackagesResponse, error) {
		runs.Add(1)
		c.finishPackages()
		return transport.FinishPackagesResponse{Outcome: transport.FinishPackagesFinished, Packages: []string{"pdns-server"}}, nil
	})
	c.start(t)
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	c.f.panel.startStartupPackages(ctx)
	waitFor(t, "the packages to be named", func() bool { return closedCode(c.f.panel) == errCodeStartupRecoveryPackages })

	// Every other change stays closed, with a reason that sends nobody to a restart.
	if code, body := refusedInstall(t, c.f); code != http.StatusConflict || !strings.Contains(body, `"reason":"unfinished_packages"`) || !strings.Contains(body, errCodeSubsystemDegraded) ||
		!strings.Contains(body, `"vars":{"command":"sudo `) || strings.Contains(body, errCodeStartupRecoveryPackages) {
		t.Fatalf("an install meanwhile = %d %s", code, body)
	}
	if got := postSetupStartForTest(t, c.f, c.plan.ID, strings.Repeat("b", 32)); got.Code != http.StatusConflict || !strings.Contains(got.Body.String(), `"reason":"unfinished_packages"`) {
		t.Fatalf("a setup start meanwhile = %d %s", got.Code, got.Body.String())
	}
	if phase := c.switchPhase(t); phase == "rolled_back" {
		t.Fatal("the DNS change was called undone while nobody could prove it")
	}

	code, body := c.press(t)
	if code != http.StatusAccepted {
		t.Fatalf("the first press = %d %s", code, body)
	}
	waitFor(t, "the opening", func() bool { return closedCode(c.f.panel) == "" })
	if phase := c.switchPhase(t); phase != "rolled_back" {
		t.Fatalf("the interrupted DNS change is %s", phase)
	}
	if n := runs.Load(); n != 1 {
		t.Fatalf("%d package runs", n)
	}
	if calls := c.switchCalls(); calls != 1 {
		t.Fatalf("%d DNS changes on the server", calls)
	}
	c.poll(t)
	if c.execution.Status != "failed" || c.execution.Error == nil || c.execution.Error.Code != "server_setup_dns_rolled_back" || c.execution.Error.RepairCommand != "" {
		t.Fatalf("setup does not go on: %+v", c.execution.Error)
	}
}

// finding 1, without the button: the owner ran the shown command. The panel's
// own question notices; a page that only reads changes nothing.
func TestAStartNoticesPackagesFinishedOnTheServer(t *testing.T) {
	c := newCutDNSPackage(t, neverFinish(t))
	c.start(t)
	c.f.panel.relabelStartupRecovery(errCodeStartupRecoveryPackages, "")
	c.f.panel.startupPackagesSeen(true)
	c.finishPackages()
	for range 3 {
		requestPackageFinish(t, c.f.panel, http.MethodGet, c.f.userID, "")
	}
	time.Sleep(50 * time.Millisecond)
	if closedCode(c.f.panel) != errCodeStartupRecoveryPackages || c.switchPhase(t) == "rolled_back" {
		t.Fatal("a read started the reconciliation")
	}
	// Nothing is unfinished now: "Finish" has nothing to do and does not pass.
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	c.f.panel.startStartupPackages(ctx)
	waitFor(t, "the opening", func() bool { return closedCode(c.f.panel) == "" })
	if phase := c.switchPhase(t); phase != "rolled_back" {
		t.Fatalf("the interrupted DNS change is %s", phase)
	}
}

// Finish passes only a failed start-up recovery, only while something is
// unfinished, and never beside an active Agent job.
func TestFinishDoesNotPassOtherClosedStates(t *testing.T) {
	c := newCutDNSPackage(t, neverFinish(t))
	c.start(t)

	c.unfinished.Store(false)
	if code, body := c.press(t); code != http.StatusConflict || !strings.Contains(body, errCodeSubsystemDegraded) || strings.Contains(body, "unfinished_packages") {
		t.Fatalf("nothing unfinished: %d %s", code, body)
	}
	c.unfinished.Store(true)
	c.f.panel.replaceSubsystemDegraded(degradedSubsystemServiceOperations, "ANOTHER_CAUSE", errors.New("another cause"))
	if code, body := c.press(t); code != http.StatusConflict || !strings.Contains(body, errCodeSubsystemDegraded) {
		t.Fatalf("another cause: %d %s", code, body)
	}
	c.f.panel.replaceSubsystemDegraded(degradedSubsystemServiceOperations, errCodeStartupRecoveryWaiting, &undecidedAgentMutationError{requestID: strings.Repeat("7", 32)})
	if code, body := c.press(t); code != http.StatusConflict || !strings.Contains(body, `"reason":"startup_deciding"`) {
		t.Fatalf("while the Agent decides: %d %s", code, body)
	}
	c.f.panel.replaceSubsystemDegraded(degradedSubsystemServiceOperations, errCodeStartupRecoveryFailed, &recoveryAfterSyncError{err: errors.New("after a privileged step")})
	other := strings.Repeat("f", 32)
	c.agent.durableMutationRPCFixture.mu.Lock()
	if c.agent.jobs == nil {
		c.agent.jobs = map[string]*ServiceOperationMutationJob{}
	}
	c.agent.jobs[other] = &ServiceOperationMutationJob{RequestID: other, OwnerID: other, Kind: "firewall_sync", Target: "nftables", Status: agentMutationRunning}
	c.agent.active = other
	c.agent.durableMutationRPCFixture.mu.Unlock()
	if code, body := c.press(t); code != http.StatusConflict || !strings.Contains(body, errCodeServiceOperationBusy) {
		t.Fatalf("beside an Agent job: %d %s", code, body)
	}
}

// Another cause keeps the answer it always had, and a recovery that failed
// after a privileged step is never run again by this process.
func TestAStartWithoutUnfinishedPackagesStaysClosed(t *testing.T) {
	for _, test := range []struct {
		name  string
		cause error
		seen  bool
	}{
		{"nothing is unfinished", errors.New("another cause"), false},
		{"after a privileged step", &recoveryAfterSyncError{err: errors.New("the sync ran")}, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			c := newCutDNSPackage(t, neverFinish(t))
			c.finishPackages()
			c.f.panel.markSubsystemDegraded(degradedSubsystemServiceOperations, errCodeStartupRecoveryFailed, test.cause)
			c.f.panel.startStartupPackages(context.Background())
			c.f.panel.askStartupPackages(test.seen)
			waitFor(t, "the question's end", func() bool {
				c.f.panel.startupPackages.mu.Lock()
				defer c.f.panel.startupPackages.mu.Unlock()
				return !c.f.panel.startupPackages.running
			})
			if closedCode(c.f.panel) != errCodeStartupRecoveryFailed || c.switchPhase(t) == "rolled_back" {
				t.Fatalf("closed state %q, DNS change %s", closedCode(c.f.panel), c.switchPhase(t))
			}
		})
	}
}

// A reconciliation that keeps failing ends in the ordinary closed state.
func TestARepeatedRecoveryThatFailsIsBounded(t *testing.T) {
	c := newCutDNSPackage(t, neverFinish(t))
	c.start(t)
	c.unfinished.Store(false) // the DNS server still cannot be asked
	c.f.panel.startupPackagesSeen(true)
	c.f.panel.relabelStartupRecovery(errCodeStartupRecoveryPackages, "")
	c.f.panel.startStartupPackages(context.Background())
	waitFor(t, "the bound", func() bool { return closedCode(c.f.panel) == errCodeStartupRecoveryFailed })
	if c.switchPhase(t) == "rolled_back" {
		t.Fatal("an unproven DNS change was called undone")
	}
}

// A second power cut, inside "Finish": its row is settled at the next start by
// reading only, although the DNS change still cannot be proven; otherwise the
// row would refuse every further press.
func TestAFinishCutOffBesideAnUnprovenDNSChangeCanBePressedAgain(t *testing.T) {
	var c *cutDNSPackage
	c = newCutDNSPackage(t, func(context.Context) (transport.FinishPackagesResponse, error) {
		c.finishPackages()
		return transport.FinishPackagesResponse{Outcome: transport.FinishPackagesFinished, Packages: []string{"pdns-server"}}, nil
	})
	ctx := context.Background()
	op, err := c.f.panel.createServiceOperationRequest(ctx, serviceOperationKindPackageFinish, packageFinishTarget, "", mustServiceOperationRequestID(t), serviceOperationActor{UserID: c.f.userID})
	if err != nil {
		t.Fatal(err)
	}
	if err := c.f.panel.markServiceOperationRunning(ctx, op.ID, "finishing"); err != nil {
		t.Fatal(err)
	}
	c.agent.durableMutationRPCFixture.mu.Lock()
	c.agent.jobs[op.RequestID] = &ServiceOperationMutationJob{RequestID: op.RequestID, OwnerID: strings.Repeat("a", 32), Kind: serviceOperationKindPackageFinish,
		Target: packageFinishTarget, Status: agentMutationFailed, Phase: "interrupted", ErrorCode: "agent_restarted_before_completion"}
	c.agent.durableMutationRPCFixture.mu.Unlock()
	c.start(t)
	ended, _ := waitForServiceOperation(t, c.f.panel, c.f.userID, op.ID, serviceOperationFailed)
	if ended.Error == nil || ended.Error.Code != errCodePackageFinishUnfinished {
		t.Fatalf("the cut-off Finish = %+v", ended.Error)
	}
	c.f.panel.startStartupPackages(ctx)
	if code, body := c.press(t); code != http.StatusAccepted {
		t.Fatalf("the next press = %d %s", code, body)
	}
	waitFor(t, "the opening", func() bool { return closedCode(c.f.panel) == "" })
}

// Management is open while the panel asks again: work that began after the
// start is never settled by the repeated reconciliation.
func TestTheRepeatedRecoveryLeavesANewerRowAlone(t *testing.T) {
	ctx := context.WithValue(context.Background(), startupRepeatKey{}, "left")
	for _, test := range []struct {
		op   *serviceOperation
		held bool
	}{
		{nil, false}, {&serviceOperation{ID: "left", Kind: serviceOperationKindInstall}, false},
		{&serviceOperation{ID: "newer", Kind: serviceOperationKindPackageFinish}, false},
		{&serviceOperation{ID: "newer", Kind: serviceOperationKindInstall}, true},
	} {
		if err := startupRepeatAdmitsRow(ctx, test.op); errors.Is(err, errRecoveryHostLeaseHeld) != test.held {
			t.Fatalf("%+v: %v", test.op, err)
		}
	}
	if err := startupRepeatAdmitsRow(context.Background(), &serviceOperation{ID: "any"}); err != nil {
		t.Fatalf("an ordinary start: %v", err)
	}
}

// A setup start that reached the panel before is answered with its operation
// also while the changes are closed; only a start that created nothing is
// refused, so the page may offer the plan again.
func TestASetupStartIsLookedUpBeforeItIsRefused(t *testing.T) {
	c := newCutDNSPackage(t, neverFinish(t))
	serverSetupRunners.Store(c.f.panel, true)
	t.Cleanup(func() { serverSetupRunners.Delete(c.f.panel) })
	c.f.panel.markSubsystemDegraded(degradedSubsystemServiceOperations, errCodeStartupRecoveryPackages, errors.New("x"))
	if got := postSetupStartForTest(t, c.f, c.plan.ID, c.execution.RequestID); got.Code != http.StatusAccepted {
		t.Fatalf("the same start again = %d %s", got.Code, got.Body.String())
	}
	if got := postSetupStartForTest(t, c.f, c.plan.ID, strings.Repeat("c", 32)); got.Code != http.StatusConflict || !strings.Contains(got.Body.String(), errCodeSubsystemDegraded) {
		t.Fatalf("a new start = %d %s", got.Code, got.Body.String())
	}
}
