package main

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

// R3a fix round (3 Dec 2026), L-S3 and A-M6: a site deleted while a tool
// step of it runs.

func closeToolStepsHarness(t *testing.T) (kills *int, clears *int) {
	t.Helper()
	oldKill, oldClear, oldWait, oldTry := siteToolKill, siteToolClear, siteToolCloseWait, siteToolCloseTry
	t.Cleanup(func() {
		siteToolKill, siteToolClear, siteToolCloseWait, siteToolCloseTry = oldKill, oldClear, oldWait, oldTry
	})
	kills, clears = new(int), new(int)
	siteToolKill = func(string) { *kills++ }
	siteToolClear = func(string) error { *clears++; return nil }
	siteToolCloseWait, siteToolCloseTry = 400*time.Millisecond, 20*time.Millisecond
	return kills, clears
}

// (1) The deletion kills a running step, waits for it to end, clears its
// unit, and keeps the site closed until it ends: no step starts meanwhile,
// by either runner.
func TestADeletionStopsTheSitesToolStepAndNoneStartsUntilItEnds(t *testing.T) {
	kills, clears := closeToolStepsHarness(t)
	const siteID = 4101
	// A step holds the site's lock; it ends when it is killed.
	unlockStep, err := siteToolLock(context.Background(), siteID)
	if err != nil {
		t.Fatal(err)
	}
	killed := make(chan struct{})
	siteToolKill = func(string) {
		*kills++
		if *kills == 1 {
			close(killed)
		}
	}
	go func() { <-killed; unlockStep() }()

	reopen, err := closeSiteToolSteps(siteID)
	if err != nil {
		t.Fatalf("close: %v", err)
	}
	if *kills < 1 || *clears != 1 || !siteToolStepClosed(siteID) {
		t.Fatalf("kills %d, clears %d, closed %v", *kills, *clears, siteToolStepClosed(siteID))
	}
	var refused *siteToolError
	if err := runSiteToolStep(context.Background(), siteToolCall{siteID: siteID}); !errors.As(err, &refused) || refused.Outcome != siteToolNotStarted {
		t.Fatalf("a step during the deletion: %v", err)
	}
	if _, err := catalogRunStep(context.Background(), catalogSite{siteID: siteID, form: &siteToolForm{}}, "/", []string{"true"}, nil); !errors.As(err, &refused) {
		t.Fatalf("the earlier runner during the deletion: %v", err)
	}
	reopen()
	if siteToolStepClosed(siteID) {
		t.Fatal("the site stays closed after its deletion ended")
	}
	unlock, err := siteToolLock(context.Background(), siteID)
	if err != nil {
		t.Fatalf("the lock is not given back: %v", err)
	}
	unlock()
}

// A step that does not end after the kill: the deletion does not go on (the
// site is open again, the step keeps its lock).
func TestADeletionDoesNotGoOnWhileTheToolStepStillRuns(t *testing.T) {
	kills, clears := closeToolStepsHarness(t)
	const siteID = 4102
	unlockStep, err := siteToolLock(context.Background(), siteID)
	if err != nil {
		t.Fatal(err)
	}
	defer unlockStep()
	if _, err := closeSiteToolSteps(siteID); err == nil || !strings.Contains(err.Error(), "still runs") {
		t.Fatalf("close under a step that runs: %v", err)
	}
	if *kills < 2 || *clears != 0 || siteToolStepClosed(siteID) {
		t.Fatalf("kills %d (want it sent again), clears %d, closed %v", *kills, *clears, siteToolStepClosed(siteID))
	}

	// DeleteSite reports it incomplete before anything is removed.
	l := newPerSitePHPLifecycle(t)
	l.fake.userExists = true
	l.agent.siteOps.closeToolSteps = func(int) (func(), error) { return nil, errors.New("a tool step of the site still runs") }
	req := validLifecycleDeleteRequest(t)
	resp := &DeleteSiteResponse{}
	if err := l.agent.DeleteSite(&req, resp); err != nil || resp.Success || !strings.Contains(resp.Error, "application step") {
		t.Fatalf("%v %+v", err, resp)
	}
	// Only the home's proof, which reads and changes nothing, comes first
	// (review S5).
	for _, call := range l.fake.calls {
		if call != "path-exists" && call != "read-mark" {
			t.Fatalf("the deletion went on: %v", l.fake.calls)
		}
	}
}

// The deletion closes the site before its first step and opens it when it
// ends.
func TestADeletionClosesTheSiteForToolStepsFirst(t *testing.T) {
	l := newPerSitePHPLifecycle(t)
	l.fake.userExists = true
	var order []string
	l.agent.siteOps.closeToolSteps = func(int) (func(), error) {
		order = append(order, "close")
		return func() { order = append(order, "open") }, nil
	}
	req := validLifecycleDeleteRequest(t)
	resp := &DeleteSiteResponse{}
	if err := l.agent.DeleteSite(&req, resp); err != nil || !resp.Success {
		t.Fatalf("%v %+v", err, resp)
	}
	if len(order) != 2 || order[0] != "close" || order[1] != "open" || callIndex(l.fake.calls, "remove-vhost") < 0 {
		t.Fatalf("order %v, calls %v", order, l.fake.calls)
	}
}

// (2) The runner is decided once when an operation begins: a step of a site
// whose own PHP service's files were there then and are gone now is refused,
// never run by the earlier runner.
func TestAStepAfterTheSitesServiceWasRemovedIsRefusedNotRunTheEarlierWay(t *testing.T) {
	h := perSitePHPChangeHost(t, "active")
	form := decideSiteToolForm(12, "")
	if !form.filesThere || !form.newForm {
		t.Fatalf("site 12 at the start: %+v", form)
	}
	// The deletion removes the service's files meanwhile.
	for _, path := range []string{h.unitFile(), h.configFile()} {
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
	}
	earlier := false
	oldEarlier := catalogRunAsSiteUser
	t.Cleanup(func() { catalogRunAsSiteUser = oldEarlier })
	catalogRunAsSiteUser = func(context.Context, string, string, []string, []byte) (string, error) {
		earlier = true
		return "", nil
	}
	var refused *siteToolError
	err := runSiteToolStep(context.Background(), siteToolCall{siteID: 12, form: form})
	if !errors.As(err, &refused) || refused.Outcome != siteToolNotStarted || !strings.Contains(refused.Detail, "removed") {
		t.Fatalf("a step after the service was removed: %v", err)
	}
	// The catalogue keeps the decision of its operation: the new form, so
	// the earlier runner is never used for it.
	site := catalogSite{siteID: 12, form: form}
	oldTool := catalogRunInToolStep
	t.Cleanup(func() { catalogRunInToolStep = oldTool })
	catalogRunInToolStep = func(ctx context.Context, s catalogSite, dir string, argv []string, stdin []byte) (string, error) {
		return "", runSiteToolStep(ctx, siteToolCall{siteID: s.siteID, form: s.form})
	}
	if _, err := catalogRunStep(context.Background(), site, "/", []string{"true"}, nil); !errors.As(err, &refused) || earlier {
		t.Fatalf("the catalogue's next step: %v (earlier runner %v)", err, earlier)
	}
	// WordPress: the decision carried by the operation's context.
	ctx := withSiteToolForms(context.Background(), transport.WordPressSite{SiteID: 12}, transport.WordPressSite{SiteID: 13})
	if got := siteToolFormOf(ctx, 12); got == nil || got.newForm != siteToolNewForm(12) {
		t.Fatalf("carried decision %+v", got)
	}
}
