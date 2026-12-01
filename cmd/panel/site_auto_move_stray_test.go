package main

import (
	"net/http"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/backupspec"
)

// CI run 46577514080 on main (1 Dec 2026): a test that restored a site (a
// fake Agent client, so the poke was not skipped) started the panel's real
// site auto-move worker through startSiteAutoMoveRun's `go run()`. The worker
// outlived its test: a minute later it woke, could not read the test's closed
// database and kept trying again (siteAutoMoveRead never gives up). When a
// later test installed newAutoMoveFake, whose sleep returns at once and moves
// the fake clock on, every retry of that stray worker moved the later test's
// clock ten minutes on, until that test's own move ran out of its time
// (TestAKeptRecordStopsTheRun: time_up). A race between tests through the
// package's seams, not a defect of the panel, which has one worker and a
// real sleep.
//
// So the package's tests never start the real worker: TestMain installs
// holdSiteAutoMoveRuns, which keeps a scheduled run (the worker stays
// "scheduled", as it did while the real goroutine slept its first minute)
// without starting it. A test that wants the run installs its own seam:
// newAutoMoveFake runs it in the test's goroutine and restores this default
// afterwards; TestSingleFlight queues it; TestAPageReadStartsNothing counts it.

// realStartSiteAutoMoveRun is the panel's own seam, kept for the test that it
// still starts the worker in a goroutine of its own.
var realStartSiteAutoMoveRun = startSiteAutoMoveRun

// holdSiteAutoMoveRuns makes startSiteAutoMoveRun keep the runs the package's
// tests schedule instead of starting them (TestMain).
func holdSiteAutoMoveRuns() {
	startSiteAutoMoveRun = func(func()) {}
}

// siteAutoMoveWorkerStacks returns the stacks of the goroutines that run the
// worker's scheduled run ("" when none does).
func siteAutoMoveWorkerStacks() string {
	buf := make([]byte, 1<<20)
	for {
		n := runtime.Stack(buf, true)
		if n < len(buf) {
			buf = buf[:n]
			break
		}
		buf = make([]byte, 2*len(buf))
	}
	var found []string
	for _, stack := range strings.Split(string(buf), "\n\n") {
		if strings.Contains(stack, "scheduleSiteAutoMove.func") {
			found = append(found, stack)
		}
	}
	return strings.Join(found, "\n\n")
}

// TestARestoreLeavesNoWorkerRunningAfterItsTest: the restore of a site (the
// handler path that leaked the worker in CI run 46577514080) asks for the
// worker's run, and no goroutine of the worker is left running.
func TestARestoreLeavesNoWorkerRunningAfterItsTest(t *testing.T) {
	siteAutoMove = siteAutoMover{}
	t.Cleanup(func() { siteAutoMove = siteAutoMover{} })
	f := newProgramRestoreFixture(t, true, "app")
	f.agent.restoreResp = backupspec.RestoreResponse{Success: true, Restored: []string{"app"}}
	if rec := f.restore(t); rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	if siteAutoMoveIdle() {
		t.Fatal("the restore did not ask for the worker's run")
	}
	if stray := siteAutoMoveWorkerStacks(); stray != "" {
		t.Fatalf("the worker runs in a goroutine that outlives this test:\n%s", stray)
	}
}

// TestThePanelsSeamStartsTheWorkerInItsOwnGoroutine: the panel's own seam
// (not the tests' default) still starts the run in a goroutine of its own, so
// the request that poked the worker never waits for it.
func TestThePanelsSeamStartsTheWorkerInItsOwnGoroutine(t *testing.T) {
	release, done, returned := make(chan struct{}), make(chan struct{}), make(chan struct{})
	go func() {
		realStartSiteAutoMoveRun(func() {
			<-release
			close(done)
		})
		close(returned)
	}()
	select {
	case <-returned:
	case <-time.After(10 * time.Second):
		close(release)
		t.Fatal("the seam ran the worker in the caller's goroutine")
	}
	close(release)
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("the seam never ran the worker")
	}
}
