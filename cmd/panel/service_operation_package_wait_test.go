package main

import (
	"net/http"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

func shortenServiceOperationPackageWait(t *testing.T, bound, pause time.Duration) {
	t.Helper()
	oldBound, oldPause := serviceOperationPackageWait.get(), serviceOperationPackageWaitPause.get()
	serviceOperationPackageWait.set(bound)
	serviceOperationPackageWaitPause.set(pause)
	t.Cleanup(func() {
		serviceOperationPackageWait.set(oldBound)
		serviceOperationPackageWaitPause.set(oldPause)
	})
}

func (a *serviceOperationTestAgent) refuseBusy(reason string) {
	a.mu.Lock()
	a.beginBusyReason = reason
	a.mu.Unlock()
}

// 25 December 2026: an installation was refused because a package task that
// ended at once was running; the second press worked. The operation waits for
// it and says so, then runs.
func TestInstallWaitsForAShortPackageTaskAndSaysSo(t *testing.T) {
	shortenServiceOperationPackageWait(t, time.Minute, 10*time.Millisecond)
	f := newServiceOperationTestFixture(t)
	f.agent.refuseBusy(transport.HostMutationReasonPackageManager)
	recorder, op := postServiceInstall(t, f, "certbot")
	if recorder.Code != http.StatusAccepted || op == nil {
		t.Fatalf("install: %d %s", recorder.Code, recorder.Body.String())
	}
	waiting := waitForServiceOperationPhase(t, f.panel, f.userID, op.ID, serviceOperationPackageWaitPhase)
	if waiting.Status != serviceOperationQueued || f.agent.installCalls.Load() != 0 {
		t.Fatalf("while it waits: status=%s installs=%d", waiting.Status, f.agent.installCalls.Load())
	}
	f.agent.refuseBusy("")
	done, _ := waitForServiceOperation(t, f.panel, f.userID, op.ID, serviceOperationSucceeded)
	if done.Error != nil || f.agent.installCalls.Load() != 1 {
		t.Fatalf("after the wait: %+v installs=%d", done, f.agent.installCalls.Load())
	}
}

// Past the bound the refusal is the one it was before the wait.
func TestInstallIsRefusedWhenThePackageTaskGoesOn(t *testing.T) {
	shortenServiceOperationPackageWait(t, 80*time.Millisecond, 10*time.Millisecond)
	f := newServiceOperationTestFixture(t)
	f.agent.refuseBusy(transport.HostMutationReasonPackageManager)
	_, op := postServiceInstall(t, f, "certbot")
	failed, _ := waitForServiceOperation(t, f.panel, f.userID, op.ID, serviceOperationFailed)
	if failed.Phase != "lease_failed" || failed.Error == nil || failed.Error.Code != errCodeHostMutationBusy ||
		failed.Error.Message != hostMutationBusyMessages[transport.HostMutationReasonPackageManager] {
		t.Fatalf("refusal: phase=%s error=%+v", failed.Phase, failed.Error)
	}
	if f.agent.installCalls.Load() != 0 {
		t.Fatal("something was installed although the operation was refused")
	}
}

// Another change, or a hold that waiting does not end, is refused at once.
func TestInstallDoesNotWaitForAnyOtherBusyReason(t *testing.T) {
	shortenServiceOperationPackageWait(t, time.Minute, time.Minute/2)
	for _, reason := range []string{transport.HostMutationReasonAgentMutation, transport.HostMutationReasonHostLock} {
		f := newServiceOperationTestFixture(t)
		f.agent.refuseBusy(reason)
		_, op := postServiceInstall(t, f, "certbot")
		failed, _ := waitForServiceOperation(t, f.panel, f.userID, op.ID, serviceOperationFailed)
		if failed.Phase != "lease_failed" || failed.Error == nil || failed.Error.Message != hostMutationBusyMessages[reason] {
			t.Fatalf("%s: phase=%s error=%+v", reason, failed.Phase, failed.Error)
		}
	}
}
