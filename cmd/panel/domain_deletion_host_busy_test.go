package main

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

// 16 December 2026, lab of 15 December, item 9: "Retry this deletion" reached
// the DNS step while the system's automatic package run held the server. The
// Agent refused the removal as busy; the log said the saved change would be
// published by itself once the server was free, but the deletion stayed
// "Deletion pending" 47 minutes after the package run ended, the window ended
// "The result is not known" and the page said "nothing more happens by
// itself". The cause: the reconciler that republishes saved changes was armed
// by the refusal, but its next pass (5 s later) found the refused zone too
// recent to publish and, because it counted only zones in status 'pending'
// as recent, disarmed itself; nothing armed it again. These tests drive the
// real deletion request, its status read and the two reconcilers against a
// fake Agent that refuses as busy while the package run holds the server.

type busyHostDeletionFixture struct {
	*pendingDeletionFixture
	hold    atomic.Bool
	refused atomic.Int32
}

func newBusyHostDeletionFixture(t *testing.T, domain string) *busyHostDeletionFixture {
	t.Helper()
	f := &busyHostDeletionFixture{pendingDeletionFixture: newPendingDeletionFixture(t, domain)}
	// The real settle wait: a refused zone is not republished in the 30 s
	// after it changed (the fixture's 0 hid the disarming).
	dnsPendingPublicationRepublishWait = 30 * time.Second
	f.agent.busyRefusal = func(req *ServiceOperationMutationBeginRequest) (string, *ServiceOperationMutationJob, bool) {
		if f.hold.Load() && req.Kind == "dns_zone_sync" {
			f.refused.Add(1)
			return transport.HostMutationReasonPackageManager, nil, true
		}
		return "", nil, false
	}
	if err := f.panel.syncZoneToDNS(context.Background(), f.domain, false); err != nil {
		t.Fatalf("creation: %v", err)
	}
	return f
}

// ageZone moves the zone's last change out of the settle wait, as time does.
func (f *busyHostDeletionFixture) ageZone(t *testing.T) {
	t.Helper()
	if _, err := f.panel.db.GetDB().Exec(`UPDATE dns_zone_sync_state SET updated_at = datetime('now', '-5 minutes') WHERE zone_name = ?`, f.domain); err != nil {
		t.Fatal(err)
	}
}

func requireWaitsForPackages(t *testing.T, what string, reason, message, followUp string) {
	t.Helper()
	if reason != domainDeletionDNSWaitsForPackagesReason || followUp != domainDeletionFollowUpAutomatic ||
		!strings.Contains(message, "installing or updating packages") ||
		!strings.Contains(message, "publishes the removal by itself once the server is free") ||
		strings.Contains(message, "nothing more happens by itself") || strings.Contains(message, "Retry this deletion") {
		t.Fatalf("%s: reason=%q follow_up=%q message=%q", what, reason, followUp, message)
	}
}

func TestDeletionWaitingForABusyServerResumesByItselfWhenTheServerIsFree(t *testing.T) {
	f := newBusyHostDeletionFixture(t, "busy-delete.example")
	ctx := context.Background()
	f.hold.Store(true)

	recorder := deleteDomainForSagaTest(t, f.panel, f.domainID)
	answer := map[string]string{}
	if err := json.Unmarshal(recorder.Body.Bytes(), &answer); err != nil {
		t.Fatal(err)
	}
	if recorder.Code != http.StatusAccepted || answer["status"] != domainDeletionPendingStatus || answer["stage"] != "dns_cleanup" {
		t.Fatalf("deletion while busy = %d %+v", recorder.Code, answer)
	}
	requireWaitsForPackages(t, "the deletion's answer", answer["reason"], answer["message"], answer["follow_up"])
	if f.refused.Load() != 1 {
		t.Fatalf("busy refusals = %d, want the deletion's one", f.refused.Load())
	}

	// A status read says the same and starts nothing.
	body := f.pollStatusChangesNothing(t)
	requireWaitsForPackages(t, "status while busy", body.Reason, body.Message, body.FollowUp)
	if f.refused.Load() != 1 {
		t.Fatalf("status reads asked the Agent to change something: %d refusals", f.refused.Load())
	}

	// "Retry this deletion" while the server is still busy says so and
	// changes nothing: no request reaches the Agent.
	syncs, recoveries := f.calls()
	recorder = deleteDomainForSagaTest(t, f.panel, f.domainID)
	again := map[string]string{}
	if err := json.Unmarshal(recorder.Body.Bytes(), &again); err != nil {
		t.Fatal(err)
	}
	if recorder.Code != http.StatusAccepted || again["status_url"] != domainDeletionStatusURL(f.domainID) {
		t.Fatalf("retry while busy = %d %+v", recorder.Code, again)
	}
	requireWaitsForPackages(t, "retry while busy", again["reason"], again["message"], again["follow_up"])
	if s, r := f.calls(); s != syncs || r != recoveries || f.refused.Load() != 1 {
		t.Fatalf("a retry while busy reached the Agent: syncs %d->%d recoveries %d->%d refusals %d", syncs, s, recoveries, r, f.refused.Load())
	}

	// The reconciler's pass seconds after the refusal: the zone is too
	// recent to publish. It must stay armed (the lab's cause).
	f.panel.reconcilePendingDNSPublicationsOnce(ctx)
	body = f.pollStatusChangesNothing(t)
	requireWaitsForPackages(t, "status after the reconciler's first pass", body.Reason, body.Message, body.FollowUp)

	// Still busy when the reconciler tries: refused again, nothing finished.
	f.ageZone(t)
	f.clock.Advance(dnsPendingPublicationMaxDelay)
	f.panel.reconcilePendingDNSPublicationsOnce(ctx)
	if f.refused.Load() != 2 {
		t.Fatalf("the reconciler did not try while busy: %d refusals", f.refused.Load())
	}
	if !f.domainLeft(t) {
		t.Fatal("the deletion finished while the server was busy")
	}
	body = f.pollStatusChangesNothing(t)
	requireWaitsForPackages(t, "status while still busy", body.Reason, body.Message, body.FollowUp)

	// The package run ends: the saved removal is published by itself and
	// the deletion finishes by itself. Nobody presses anything.
	f.hold.Store(false)
	f.ageZone(t)
	f.settle(t, 3)
	if f.domainLeft(t) {
		_, body := readDeletionStatusForTest(t, f.panel, f.domainID)
		t.Fatalf("the deletion did not resume when the server was free: %+v", body)
	}
	if status, _ := readDeletionStatusForTest(t, f.panel, f.domainID); status != http.StatusNoContent {
		t.Fatalf("status after the deletion = %d", status)
	}
	syncRequests, _ := pendingAgentCalls(f.agent)
	if len(syncRequests) != 2 || syncRequests[0].Delete || !syncRequests[1].Delete {
		t.Fatalf("Agent publications = %d, want the creation and one removal", len(syncRequests))
	}
}

// Without the Agent's reason (a panel restart forgets it) both causes are
// named; with the removal set aside by the reconciler the answer stays the
// person's retry.
func TestDeletionWaitingForABusyServerWithoutItsReason(t *testing.T) {
	f := newBusyHostDeletionFixture(t, "busy-restart.example")
	f.hold.Store(true)
	if code := deleteDomainForSagaTest(t, f.panel, f.domainID).Code; code != http.StatusAccepted {
		t.Fatalf("deletion while busy = %d", code)
	}
	f.panel.dnsPendingPublications().forgetBusyRefusal(f.domain)
	body := f.pollStatusChangesNothing(t)
	if body.Reason != domainDeletionDNSWaitsForServerReason || !strings.Contains(body.Message, "another change, or the operating system's package manager") ||
		!strings.Contains(body.Message, "by itself") {
		t.Fatalf("status without the reason = %+v", body)
	}
	snapshot, err := f.panel.readDomainDeletionStatusSnapshot(context.Background(), f.domainID)
	if err != nil || !snapshot.dnsHostBusy {
		t.Fatalf("snapshot = %+v err=%v", snapshot, err)
	}
	scheduler := f.panel.dnsPendingPublications()
	scheduler.mu.Lock()
	scheduler.republishSkipped[snapshot.state.ZoneName] = snapshot.state.DesiredGeneration
	scheduler.mu.Unlock()
	if body := f.pollStatusChangesNothing(t); body.Reason != domainDeletionIncompleteReason {
		t.Fatalf("status of a removal set aside = %+v", body)
	}
}

// A removal whose exact result never reached the request (its answer was
// lost) keeps its publication lease. The status says CelikPanel reads its
// result by itself (it said "stopped ... nothing more happens by itself"), a
// press starts nothing, and the reconciler records the real result: a
// success finishes the deletion, a failure is kept and said with its retry.
func TestDeletionWhoseRemovalAnswerWasLostIsReconciledToItsRealResult(t *testing.T) {
	for _, succeeded := range []bool{true, false} {
		f := newPendingDeletionFixture(t, map[bool]string{true: "lost-ok.example", false: "lost-failed.example"}[succeeded])
		if err := f.panel.syncZoneToDNS(context.Background(), f.domain, false); err != nil {
			t.Fatalf("creation: %v", err)
		}
		f.down.Store(true)
		if code, _ := f.delete(t); code != http.StatusAccepted {
			t.Fatalf("deletion = %d", code)
		}
		lease, err := readDNSZoneEngineLease(context.Background(), f.panel.db.GetDB(), f.domain)
		if err != nil {
			t.Fatal(err)
		}
		// The Agent ended the exact removal; the Panel never got the answer.
		if succeeded {
			err = f.agent.markDNSZoneV3Succeeded(lease.RequestID, lease.OwnerID, lease.ZoneName, lease.Qualifier)
		} else {
			err = markDNSZoneV3FailedForTest(f.agent, lease.RequestID)
		}
		if err != nil {
			t.Fatal(err)
		}
		body := f.pollStatusChangesNothing(t)
		if body.Reason != domainDeletionDNSResultReadingReason || body.FollowUp != domainDeletionFollowUpAutomatic ||
			strings.Contains(body.Message, "nothing more happens by itself") {
			t.Fatalf("status of a lost answer (succeeded=%t) = %+v", succeeded, body)
		}
		syncs, recoveries := f.calls()
		if code, again := f.delete(t); code != http.StatusAccepted || again.Reason != domainDeletionDNSResultReadingReason {
			t.Fatalf("press while its result is read (succeeded=%t) = %d %+v", succeeded, code, again)
		}
		if s, r := f.calls(); s != syncs || r != recoveries {
			t.Fatalf("a press sent the removal again: syncs %d->%d recoveries %d->%d", syncs, s, recoveries, r)
		}
		f.settle(t, 2)
		if s, r := f.calls(); s != syncs || r != recoveries {
			t.Fatalf("reading the result sent the removal again: syncs %d->%d recoveries %d->%d", syncs, s, recoveries, r)
		}
		if succeeded {
			if f.domainLeft(t) {
				_, body := readDeletionStatusForTest(t, f.panel, f.domainID)
				t.Fatalf("the deletion did not finish after its real result was read: %+v", body)
			}
			continue
		}
		if !f.domainLeft(t) {
			t.Fatal("a failed removal was finished as if it had succeeded")
		}
		if body := f.pollStatusChangesNothing(t); body.Reason != domainDeletionDNSRemovalFailedReason {
			t.Fatalf("status after the failure was read = %+v", body)
		}
	}
}
