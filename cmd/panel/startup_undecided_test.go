package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

// undecidedAgent is an Agent that started after a power cut: the interrupted
// job holds the ledger until it has been asked `reads` more times (negative:
// it never decides), and then ends as the real one ends it.
type undecidedAgent struct {
	*serviceOperationTestAgent
	reads       atomic.Int32
	never       atomic.Bool
	identity    atomic.Bool // answers a cancellation as an identity that changed
	statusError atomic.Bool
	asked       atomic.Int32
}

func (a *undecidedAgent) ServiceMutationStatus(req *ServiceOperationMutationStatusRequest, resp *ServiceOperationMutationResponse) error {
	if a.statusError.Load() {
		return errors.New("simulated ledger that cannot be read")
	}
	if req.RequestID == "" {
		a.asked.Add(1)
		if !a.never.Load() && a.reads.Add(-1) < 0 {
			a.mu.Lock()
			if job := a.mutationJobs[a.mutationActive]; job != nil && job.StartedAt.Before(time.Now().Add(-time.Hour)) {
				job.Status, job.Phase, job.ErrorCode = agentMutationFailed, "interrupted", "agent_restarted_before_completion"
				a.mutationActive = ""
			}
			a.mu.Unlock()
		}
	}
	err := a.serviceOperationTestAgent.ServiceMutationStatus(req, resp)
	resp.Undecided = !a.identity.Load() && a.undecidedJob(resp.Job)
	return err
}

func (a *undecidedAgent) undecidedJob(job *ServiceOperationMutationJob) bool {
	return job != nil && agentMutationActive(job.Status) && job.StartedAt.Before(time.Now().Add(-time.Hour))
}

func (a *undecidedAgent) CancelServiceMutation(req *ServiceOperationMutationCancelRequest, resp *ServiceOperationMutationResponse) error {
	a.mu.Lock()
	job := cloneServiceOperationMutationJob(a.mutationJobs[req.RequestID])
	a.mu.Unlock()
	if a.undecidedJob(job) {
		resp.Job = job
		if a.identity.Load() {
			resp.Error = "active service mutation identity changed"
			return nil
		}
		resp.ErrorCode, resp.Error = transport.ServiceMutationUndecided, "not decided yet"
		return nil
	}
	return a.serviceOperationTestAgent.CancelServiceMutation(req, resp)
}

func newUndecidedFixture(t *testing.T) (serviceOperationTestFixture, *undecidedAgent) {
	t.Helper()
	f := newServiceOperationTestFixture(t)
	agent := &undecidedAgent{serviceOperationTestAgent: f.agent}
	attachHeldStepAgent(t, f.panel, agent)
	bound, pause := startupUndecidedBound.get(), startupUndecidedPause.get()
	startupUndecidedBound.set(20 * time.Second)
	startupUndecidedPause.set(5 * time.Millisecond)
	t.Cleanup(func() {
		startupUndecidedBound.set(bound)
		startupUndecidedPause.set(pause)
	})
	return f, agent
}

// cutOffOperation is a running row and the Agent job a power cut left.
func cutOffOperation(t *testing.T, f serviceOperationTestFixture, kind, serviceID string) serviceOperation {
	t.Helper()
	op, err := f.panel.createServiceOperationRequest(context.Background(), kind, serviceID, "", mustServiceOperationRequestID(t), serviceOperationActor{UserID: f.userID})
	if err != nil {
		t.Fatal(err)
	}
	if err := f.panel.markServiceOperationRunning(context.Background(), op.ID, "installing"); err != nil {
		t.Fatal(err)
	}
	f.agent.mu.Lock()
	f.agent.mutationJobs[op.RequestID] = &ServiceOperationMutationJob{
		RequestID: op.RequestID, OwnerID: strings.Repeat("a", 32), Kind: kind, Target: serviceID,
		Status: agentMutationRunning, Phase: "installing", Attempt: 1,
		StartedAt:      time.Now().UTC().Add(-2 * time.Hour),
		LeaseExpiresAt: time.Now().UTC().Add(time.Minute), DeadlineAt: time.Now().UTC().Add(time.Hour),
	}
	f.agent.mutationActive = op.RequestID
	f.agent.mu.Unlock()
	t.Cleanup(func() { clearServiceOperationSettle(op.ID) })
	return op
}

func shownPhase(t *testing.T, f serviceOperationTestFixture, id string) serviceOperation {
	t.Helper()
	op, err := f.panel.serviceOperationByID(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	return overlayServiceOperationSettle(op)
}

func refusedInstall(t *testing.T, f serviceOperationTestFixture) (int, string) {
	t.Helper()
	request := httptest.NewRequest(http.MethodPost, "/api/v1/service/install", strings.NewReader(
		`{"service_id":"redis","request_id":"`+mustServiceOperationRequestID(t)+`"}`))
	recorder := httptest.NewRecorder()
	f.panel.handleServiceInstall(recorder, request)
	return recorder.Code, recorder.Body.String()
}

func TestStartupWaitsForAnAgentThatDecidesLater(t *testing.T) {
	f, agent := newUndecidedFixture(t)
	op := cutOffOperation(t, f, serviceOperationKindInstall, "certbot")
	agent.never.Store(true)

	_, err := f.panel.recoverInterruptedServiceOperations(context.Background())
	if !f.panel.holdServiceOperationsForAgentDecision(err) {
		t.Fatalf("startup recovery = %v, want the undecided state", err)
	}
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	if !f.panel.startUndecidedStartupRecovery(ctx) {
		t.Fatal("the background wait did not start")
	}
	waitFor(t, "asking again", func() bool { return agent.asked.Load() > 5 })
	if shown := shownPhase(t, f, op.ID); shown.Status != serviceOperationRunning || shown.Phase != serviceOperationStartupDecidingPhase {
		t.Fatalf("row while waiting = %s/%s", shown.Status, shown.Phase)
	}
	// A new change stays refused the whole time, and says that it ends by
	// itself; nothing is started.
	if code, body := refusedInstall(t, f); code != http.StatusConflict || !strings.Contains(body, `"reason":"startup_deciding"`) {
		t.Fatalf("a new install while waiting = %d %s", code, body)
	}
	if f.agent.installCalls.Load() != 0 {
		t.Fatal("an install ran while the Agent had not decided")
	}

	agent.never.Store(false)
	agent.reads.Store(3)
	done, _ := waitForServiceOperation(t, f.panel, f.userID, op.ID, serviceOperationSucceeded)
	if done.Phase != "completed" || f.agent.installCalls.Load() != 1 {
		t.Fatalf("row=%+v install calls=%d, want one run", done, f.agent.installCalls.Load())
	}
	waitFor(t, "the opening", func() bool {
		_, held := f.panel.subsystemDegraded(degradedSubsystemServiceOperations)
		return !held
	})
}

func TestStartupStopsAskingAnAgentThatNeverDecides(t *testing.T) {
	f, agent := newUndecidedFixture(t)
	startupUndecidedBound.set(150 * time.Millisecond)
	agent.never.Store(true)
	op := cutOffOperation(t, f, serviceOperationKindInstall, "certbot")
	_, err := f.panel.recoverInterruptedServiceOperations(context.Background())
	if !f.panel.holdServiceOperationsForAgentDecision(err) {
		t.Fatal(err)
	}
	f.panel.runUndecidedStartupRecovery(context.Background(), op.RequestID)
	entry, held := f.panel.subsystemDegraded(degradedSubsystemServiceOperations)
	if !held || entry.Code != errCodeStartupRecoveryFailed {
		t.Fatalf("after the bound: %+v held=%t", entry, held)
	}
	if shown := shownPhase(t, f, op.ID); shown.Status != serviceOperationRunning || shown.Phase != serviceOperationUnsettledPhase {
		t.Fatalf("row after the bound = %s/%s", shown.Status, shown.Phase)
	}
	if problems := f.panel.serviceOperationUnsettledProblems(context.Background()); len(problems) != 1 || problems[0].Actor != "server_owner" {
		t.Fatalf("Problems now = %+v", problems)
	}
	if code, body := refusedInstall(t, f); code != http.StatusConflict || !strings.Contains(body, errCodeSubsystemDegraded) {
		t.Fatalf("a new install after the bound = %d %s", code, body)
	}
}

func TestAStopEndsTheStartupWaitAndChangesNothing(t *testing.T) {
	f, agent := newUndecidedFixture(t)
	agent.never.Store(true)
	op := cutOffOperation(t, f, serviceOperationKindInstall, "certbot")
	_, err := f.panel.recoverInterruptedServiceOperations(context.Background())
	if !f.panel.holdServiceOperationsForAgentDecision(err) {
		t.Fatal(err)
	}
	ctx, stop := context.WithCancel(context.Background())
	ended := make(chan struct{})
	go func() {
		defer close(ended)
		f.panel.runUndecidedStartupRecovery(ctx, op.RequestID)
	}()
	waitFor(t, "asking again", func() bool { return agent.asked.Load() > 3 })
	stop()
	select {
	case <-ended:
	case <-time.After(5 * time.Second):
		t.Fatal("the wait went on after the stop request")
	}
	if !f.panel.serviceOperationsWaitForAgent() {
		t.Fatal("a stop opened or failed the component changes")
	}
	row, err := f.panel.serviceOperationByID(context.Background(), op.ID)
	if err != nil || row.Status != serviceOperationRunning || row.Phase != "installing" {
		t.Fatalf("saved row after the stop = %+v, %v", row, err)
	}
}

func TestAChangedIdentityAtStartupIsNotWaitedFor(t *testing.T) {
	f, agent := newUndecidedFixture(t)
	agent.never.Store(true)
	agent.identity.Store(true)
	cutOffOperation(t, f, serviceOperationKindInstall, "certbot")
	_, err := f.panel.recoverInterruptedServiceOperations(context.Background())
	if err == nil || f.panel.holdServiceOperationsForAgentDecision(err) {
		t.Fatalf("a changed identity = %v, want the ordinary failure", err)
	}
	if f.panel.startUndecidedStartupRecovery(context.Background()) {
		t.Fatal("a wait started for an error that is not the undecided state")
	}
}

func TestAnotherErrorDuringTheWaitEndsIt(t *testing.T) {
	f, agent := newUndecidedFixture(t)
	agent.never.Store(true)
	op := cutOffOperation(t, f, serviceOperationKindInstall, "certbot")
	_, err := f.panel.recoverInterruptedServiceOperations(context.Background())
	if !f.panel.holdServiceOperationsForAgentDecision(err) {
		t.Fatal(err)
	}
	agent.statusError.Store(true)
	f.panel.runUndecidedStartupRecovery(context.Background(), op.RequestID)
	if entry, held := f.panel.subsystemDegraded(degradedSubsystemServiceOperations); !held || entry.Code != errCodeStartupRecoveryFailed {
		t.Fatalf("after another error: %+v held=%t", entry, held)
	}
}

// The Finish button's own run cut by a second power cut: the row is only read
// again, never run a second time.
func TestACutFinishRunIsReadOnceTheAgentHasDecided(t *testing.T) {
	f, agent := newUndecidedFixture(t)
	stubPackageFinish(t, func() (transport.UnfinishedPackagesResponse, error) {
		return transport.UnfinishedPackagesResponse{State: "unfinished", Packages: []string{"nginx"}}, nil
	}, neverFinish(t))
	op := cutOffOperation(t, f, serviceOperationKindPackageFinish, packageFinishTarget)
	agent.reads.Store(3)
	_, err := f.panel.recoverInterruptedServiceOperations(context.Background())
	if !f.panel.holdServiceOperationsForAgentDecision(err) {
		t.Fatal(err)
	}
	f.panel.runUndecidedStartupRecovery(context.Background(), op.RequestID)
	done, _ := waitForServiceOperation(t, f.panel, f.userID, op.ID, serviceOperationFailed)
	if done.Error == nil || done.Error.Code != errCodePackageFinishUnfinished || !strings.Contains(string(done.Result), `"remaining":["nginx"]`) {
		t.Fatalf("cut Finish row = %+v %s", done.Error, done.Result)
	}
	if _, held := f.panel.subsystemDegraded(degradedSubsystemServiceOperations); held {
		t.Fatal("component changes stayed closed")
	}
}

// Management is open during the wait: a job that began after the start is
// never cancelled by the retried recovery.
func TestTheRetriedRecoveryLeavesANewerJobAlone(t *testing.T) {
	f, _ := newUndecidedFixture(t)
	newer := seedActiveDirectVPNRecoveryJob(t, f, strings.Repeat("0", 64))
	f.agent.mu.Lock()
	f.agent.mutationJobs[newer.RequestID].StartedAt = time.Now().UTC()
	f.agent.mu.Unlock()
	ctx := context.WithValue(context.Background(), undecidedRetryKey{}, strings.Repeat("7", 32))
	if _, err := f.panel.recoverInterruptedServiceOperations(ctx); !errors.Is(err, errRecoveryHostLeaseHeld) {
		t.Fatalf("recovery beside a newer job = %v, want it asked again", err)
	}
	f.agent.mu.Lock()
	defer f.agent.mu.Unlock()
	if status := f.agent.mutationJobs[newer.RequestID].Status; status != agentMutationRunning {
		t.Fatalf("the newer job became %s", status)
	}
}

func TestTheOtherStartupStepsWaitForTheSameDecision(t *testing.T) {
	f, agent := newUndecidedFixture(t)
	agent.never.Store(true)
	cutOffOperation(t, f, serviceOperationKindInstall, "certbot")
	err := f.panel.requireStartupAgentMutationSlot(context.Background())
	if !startupStepWaitsForAgent(degradedSubsystemCertificates, err) {
		t.Fatalf("slot while undecided = %v", err)
	}
	if startupStepWaitsForAgent(degradedSubsystemCertificates, errors.New("other")) || startupStepWaitsForAgent(degradedSubsystemCertificates, nil) {
		t.Fatal("another answer was taken for the undecided state")
	}
	if deferral := f.panel.undecidedStartupCertificateDeferral(context.Background()); !deferral.deferred || len(deferral.pendingDomains) != 0 {
		t.Fatalf("certificate deferral = %+v", deferral)
	}
}
