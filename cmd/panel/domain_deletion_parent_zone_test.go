package main

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

// Beta lab A.11 (17 December 2026): a subdomain (pwtest.u2604.test) was
// deleted while apt-get held the package system. Its site, account and mail
// went; the publication of its parent zone was refused as busy, and the
// deletion answered "Deletion is incomplete but retryable", the status "...
// nothing more happens by itself. Use 'Retry this deletion'". Once the lock
// was gone the held parent zone WAS published by itself, but the deletion
// stayed incomplete until Retry was pressed. These tests drive the real
// deletion request of a subdomain, its status read and the two reconcilers
// against the fake Agent that refuses as busy while the package run holds the
// server.

type subdomainDeletionFixture struct {
	*busyHostDeletionFixture
	child   string
	childID int
}

func newSubdomainDeletionFixture(t *testing.T, parent string) *subdomainDeletionFixture {
	t.Helper()
	f := &subdomainDeletionFixture{busyHostDeletionFixture: newBusyHostDeletionFixture(t, parent), child: "shop." + parent}
	db := f.panel.db.GetDB()
	var subscriptionID int
	if err := db.QueryRow(`SELECT subscription_id FROM domains WHERE id = ?`, f.domainID).Scan(&subscriptionID); err != nil {
		t.Fatal(err)
	}
	result, err := db.Exec(`INSERT INTO domains (subscription_id, name, parent_domain_id, status) VALUES (?, ?, ?, 'active')`,
		subscriptionID, f.child, f.domainID)
	if err != nil {
		t.Fatal(err)
	}
	id, _ := result.LastInsertId()
	f.childID = int(id)
	zoneID := strictDNSZoneID(t, f.panel, parent)
	if _, err := db.Exec(`INSERT INTO pdns_records (domain_id, name, type, content, ttl) VALUES (?, ?, 'A', '2.25.80.4', 3600)`, zoneID, f.child); err != nil {
		t.Fatal(err)
	}
	if err := f.panel.syncZoneToDNS(context.Background(), parent, false); err != nil {
		t.Fatalf("publish the subdomain's record: %v", err)
	}
	return f
}

func (f *subdomainDeletionFixture) deleteChild(t *testing.T) (int, map[string]string) {
	t.Helper()
	recorder := deleteDomainForSagaTest(t, f.panel, f.childID)
	answer := map[string]string{}
	_ = json.Unmarshal(recorder.Body.Bytes(), &answer)
	return recorder.Code, answer
}

func (f *subdomainDeletionFixture) childLeft(t *testing.T) bool {
	t.Helper()
	var n int
	if err := f.panel.db.GetDB().QueryRow(`SELECT COUNT(*) FROM domains WHERE id = ?`, f.childID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n != 0
}

func (f *subdomainDeletionFixture) childStatus(t *testing.T) domainDeletionStatusResponse {
	t.Helper()
	refused := f.refused.Load()
	syncs, recoveries := f.calls()
	var body domainDeletionStatusResponse
	for i := 0; i < 5; i++ {
		var status int
		status, body = readDeletionStatusForTest(t, f.panel, f.childID)
		if status != http.StatusOK {
			t.Fatalf("status read %d answered %d", i, status)
		}
	}
	if s, r := f.calls(); s != syncs || r != recoveries || f.refused.Load() != refused {
		t.Fatalf("status reads started Agent work: syncs %d->%d recoveries %d->%d", syncs, s, recoveries, r)
	}
	return body
}

func (f *subdomainDeletionFixture) stageRecorded(t *testing.T) bool {
	t.Helper()
	var n int
	if err := f.panel.db.GetDB().QueryRow(`SELECT COUNT(*) FROM panel_settings WHERE key = ?`, remoteDNSDeletionStageKey(f.childID)).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n == 1
}

func TestASubdomainDeletionWaitingForABusyServerFinishesByItself(t *testing.T) {
	f := newSubdomainDeletionFixture(t, "parent-busy.example")
	ctx := context.Background()
	f.hold.Store(true)

	code, answer := f.deleteChild(t)
	if code != http.StatusAccepted || answer["stage"] != "dns_cleanup" {
		t.Fatalf("deletion while busy = %d %+v", code, answer)
	}
	requireWaitsForPackages(t, "the deletion's answer", answer["reason"], answer["message"], answer["follow_up"])
	if f.refused.Load() != 1 || !f.stageRecorded(t) {
		t.Fatalf("refusals %d, stage recorded %v", f.refused.Load(), f.stageRecorded(t))
	}

	// The status says the same, and reading it starts nothing.
	body := f.childStatus(t)
	requireWaitsForPackages(t, "status while busy", body.Reason, body.Message, body.FollowUp)

	// "Retry this deletion" while busy says so and sends nothing.
	syncs, recoveries := f.calls()
	code, again := f.deleteChild(t)
	if code != http.StatusAccepted {
		t.Fatalf("retry while busy = %d %+v", code, again)
	}
	requireWaitsForPackages(t, "retry while busy", again["reason"], again["message"], again["follow_up"])
	if s, r := f.calls(); s != syncs || r != recoveries || f.refused.Load() != 1 {
		t.Fatalf("a retry while busy reached the Agent: syncs %d->%d recoveries %d->%d refusals %d", syncs, s, recoveries, r, f.refused.Load())
	}

	// Still busy when the reconciler tries: refused again, nothing finished.
	f.ageZone(t)
	f.clock.Advance(dnsPendingPublicationMaxDelay)
	f.panel.reconcilePendingDNSPublicationsOnce(ctx)
	f.panel.reconcileLocalDNSDeletionsOnce(ctx)
	if f.refused.Load() != 2 || !f.childLeft(t) {
		t.Fatalf("refusals %d, child left %v", f.refused.Load(), f.childLeft(t))
	}
	body = f.childStatus(t)
	requireWaitsForPackages(t, "status while still busy", body.Reason, body.Message, body.FollowUp)

	// The package run ends: the parent zone's saved change is published by
	// itself, then the deletion finishes by itself. Nobody presses anything.
	f.hold.Store(false)
	f.ageZone(t)
	f.clock.Advance(dnsPendingPublicationMaxDelay)
	f.panel.reconcilePendingDNSPublicationsOnce(ctx)
	if !f.childLeft(t) {
		t.Fatal("the publication alone finished the deletion")
	}
	// Between the publication and the deletion reconciler's pass: the DNS
	// step is done and the rest finishes by itself (a read starts nothing).
	if body := f.childStatus(t); body.Reason != domainDeletionDNSRemovalConfirmedReason || strings.Contains(body.Message, "nothing more happens by itself") {
		t.Fatalf("status after the publication = %+v", body)
	}
	f.panel.reconcileLocalDNSDeletionsOnce(ctx)
	if f.childLeft(t) {
		_, body := readDeletionStatusForTest(t, f.panel, f.childID)
		t.Fatalf("the deletion did not resume when the server was free: %+v", body)
	}
	if status, _ := readDeletionStatusForTest(t, f.panel, f.childID); status != http.StatusNoContent {
		t.Fatalf("status after the deletion = %d", status)
	}
	if f.stageRecorded(t) {
		t.Fatal("the stage record outlived the deletion")
	}
	if !f.domainLeft(t) {
		t.Fatal("the parent domain went with its subdomain")
	}
	// Exactly once: further passes and a late press change nothing.
	syncs, recoveries = f.calls()
	f.settle(t, 2)
	if code, _ := f.deleteChild(t); code != http.StatusNotFound {
		t.Fatalf("a press after the deletion finished = %d", code)
	}
	if s, r := f.calls(); s != syncs || r != recoveries {
		t.Fatalf("work after the deletion finished: syncs %d->%d recoveries %d->%d", syncs, s, recoveries, r)
	}
	var left int
	if err := f.panel.db.GetDB().QueryRow(`SELECT COUNT(*) FROM pdns_records WHERE name = ?`, f.child).Scan(&left); err != nil || left != 0 {
		t.Fatalf("records of the subdomain left: %d %v", left, err)
	}
}

// Beta lab A.11: while the subdomain was being deleted (its account already
// gone) Problems now said "<site> is not inside its limits ... Try again".
// A site whose domain is being deleted is no such line.
func TestASiteBeingDeletedIsNotALimitsProblem(t *testing.T) {
	x := newAutoMoveFake(t)
	x.site(42, 9902, true)
	if err := x.f.panel.setSiteAutoMark(context.Background(), 42, siteAutoMark{State: siteAutoStarted, At: "2026-11-28T09:00:00Z", RequestID: "auto-earlier"}); err != nil {
		t.Fatal(err)
	}
	x.run()
	if lines := x.lines(); len(lines) != 1 || lines[0].Subject != "customer.matrix.test" {
		t.Fatalf("lines before the deletion %+v", lines)
	}
	x.f.exec(t, `INSERT INTO domain_deletion_operations (domain_id, previous_status) VALUES (9902, 'active')`)
	x.f.exec(t, `UPDATE domains SET status = '`+domainDeletionLedgerStatus+`' WHERE id = 9902`)
	if lines := x.lines(); len(lines) != 0 {
		t.Fatalf("a site being deleted is a line: %+v", lines)
	}
}

// A subdomain's deletion that stopped before its DNS stage (no stage record,
// its records still in the parent zone) is the person's retry, as before; a
// deletion whose stage record is missing (started by an earlier release)
// stays "incomplete" too.
func TestASubdomainDeletionWithoutItsDNSStageStaysThePersonsRetry(t *testing.T) {
	f := newSubdomainDeletionFixture(t, "parent-early.example")
	f.hold.Store(true)
	if code, _ := f.deleteChild(t); code != http.StatusAccepted {
		t.Fatalf("deletion while busy = %d", code)
	}
	if _, err := f.panel.db.GetDB().Exec(`DELETE FROM panel_settings WHERE key = ?`, remoteDNSDeletionStageKey(f.childID)); err != nil {
		t.Fatal(err)
	}
	if body := f.childStatus(t); body.Reason != domainDeletionIncompleteReason {
		t.Fatalf("status without the stage record = %+v", body)
	}
	f.hold.Store(false)
	f.ageZone(t)
	f.settle(t, 2)
	if !f.childLeft(t) {
		t.Fatal("a deletion without its stage record was finished by itself")
	}
	// The person's retry finishes it.
	if code, _ := f.deleteChild(t); code != http.StatusOK || f.childLeft(t) || f.stageRecorded(t) {
		t.Fatalf("retry = %d, left %v, stage %v", code, f.childLeft(t), f.stageRecorded(t))
	}
}

// A subdomain's DNS step that really failed (17 December 2026): the status
// said "nothing more happens by itself", but a later publication of the
// parent's zone still takes the records out and the deletion then finishes by
// itself. The status says that, and it is what happens.
func TestASubdomainDeletionWhoseDNSStepFailedSaysTheParentsPublicationFinishesIt(t *testing.T) {
	f := newSubdomainDeletionFixture(t, "parent-failed.example")
	ctx := context.Background()
	f.down.Store(true)
	if code, answer := f.deleteChild(t); code != http.StatusAccepted {
		t.Fatalf("deletion = %d %+v", code, answer)
	}
	// The Agent ends the parent zone's exact publication failed.
	lease, err := readDNSZoneEngineLease(ctx, f.panel.db.GetDB(), f.domain)
	if err != nil {
		t.Fatal(err)
	}
	if err := markDNSZoneV3FailedForTest(f.agent, lease.RequestID); err != nil {
		t.Fatal(err)
	}
	f.settle(t, 2)
	body := f.childStatus(t)
	if body.Reason != domainDeletionDNSParentRemovalFailedReason || strings.Contains(body.Message, "nothing more happens by itself") ||
		!strings.Contains(body.Message, "finishes by itself") || !strings.Contains(body.Message, "Retry this deletion") {
		t.Fatalf("status of the failed DNS step = %+v", body)
	}
	if !f.childLeft(t) {
		t.Fatal("a failed DNS step finished the deletion")
	}
	// A later publication of the parent's zone (a change of its records).
	f.down.Store(false)
	if err := f.panel.syncZoneToDNS(ctx, f.domain, false); err != nil {
		t.Fatalf("the parent's publication: %v", err)
	}
	f.panel.reconcileLocalDNSDeletionsOnce(ctx)
	if f.childLeft(t) {
		_, body := readDeletionStatusForTest(t, f.panel, f.childID)
		t.Fatalf("the parent's publication did not finish the deletion: %+v", body)
	}
	if !f.domainLeft(t) {
		t.Fatal("the parent domain went with its subdomain")
	}
}
