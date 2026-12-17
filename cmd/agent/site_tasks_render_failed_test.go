package main

import (
	"errors"
	"os"
	"strconv"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// TestAFailedTaskRenderIsNamedRetriedHourlyAndNotClaimedOnTheTasksPage (the
// R4b correction round, the lifecycle review's 4): the update renders every
// site's tasks again (render version 4) to give them the view. A site whose
// render fails keeps its earlier units; it is named with the site view's
// lines (celikcron-<site>-*, with its reason), the Panel's hourly check
// renders it again even though the address block condition did not change,
// its tasks page does not say the view holds, and once a render succeeds the
// line goes and the page says what holds.
func TestAFailedTaskRenderIsNamedRetriedHourlyAndNotClaimedOnTheTasksPage(t *testing.T) {
	useTaskTestHost(t)
	const crontab = "0 5 * * * php five.php\n"
	if _, err := writeSiteTaskSource(taskTestTarget(), crontab, transport.SiteFileTriggerCreate); err != nil {
		t.Fatal(err)
	}
	old := siteTaskAccountView
	t.Cleanup(func() { siteTaskAccountView = old })
	siteTaskAccountView = func(string) error { return errors.New("read-only file system") }

	page := func() bool {
		var list ListCronJobsResponse
		if err := listSiteTasks(taskTestTarget(), &list); err != nil {
			t.Fatal(err)
		}
		return list.ViewPending
	}
	// Before the update's render ran, the page does not claim the view either.
	if !page() {
		t.Fatal("the tasks page claims the view before the site's tasks were made by this release")
	}

	// The update's render (the reconcile after the start) fails.
	if n, _ := reconcileSiteTimers(nil); n != 0 {
		t.Fatalf("%d sites rendered", n)
	}
	want := transport.SideDoorsAddressBlockUnit{Unit: "celikcron-" + strconv.Itoa(taskTestSite) + "-*", Reason: transport.SiteViewAccountViewFailed}
	named := func() []transport.SideDoorsAddressBlockUnit {
		view := addSiteTaskRenderFailures(&transport.SideDoorsSiteView{Written: 1})
		if view.Written != 1 {
			t.Fatalf("the step's own answer changed: %+v", view)
		}
		return view.Units
	}
	if got := named(); len(got) != 1 || got[0] != want {
		t.Fatalf("named %+v, want %+v", got, want)
	}
	if view := addSiteTaskRenderFailures(nil); view == nil || len(view.Units) != 1 || view.CheckedAt == "" {
		t.Fatalf("no answer of the step to name it in: %+v", view)
	}
	if !page() {
		t.Fatal("the tasks page claims the view for a site whose render failed")
	}

	// The hourly check (the address block condition unchanged) tries again;
	// the cause is still there: still named.
	if n, _ := reconcileSiteTimersFor(nil, true); n != 0 {
		t.Fatalf("%d sites rendered", n)
	}
	if got := named(); len(got) != 1 || got[0] != want {
		t.Fatalf("named %+v after a second failure", got)
	}

	// The cause is gone: the next hourly check renders the site, the line
	// goes, the record is removed and the page says what holds.
	siteTaskAccountView = func(string) error { return nil }
	if n, _ := reconcileSiteTimersFor(nil, true); n != 1 {
		t.Fatalf("the hourly check rendered %d sites, want the failed one", n)
	}
	if got := named(); len(got) != 0 {
		t.Fatalf("still named: %+v", got)
	}
	if _, err := os.Stat(siteTaskRenderFailedPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the record is left: %v", err)
	}
	if page() {
		t.Fatal("the tasks page does not say what holds once the render succeeded")
	}
	// And the hourly check renders nothing more.
	if n, _ := reconcileSiteTimersFor(nil, true); n != 0 {
		t.Fatalf("the hourly check rendered %d sites again", n)
	}
}

// TestAFailedRenderOfAnotherKindIsNamedAsAWriteFailure: a render that fails
// for another reason (here systemd's reading of the files again) is named as
// a write failure; a site that is no longer a moved site with tasks leaves
// the record.
func TestAFailedRenderOfAnotherKindIsNamedAsAWriteFailure(t *testing.T) {
	useTaskTestHost(t)
	if got := siteTaskRenderReason(errors.New("systemctl daemon-reload: exit status 1")); got != transport.AddressBlockWriteFailed {
		t.Fatalf("reason %q", got)
	}
	if got := siteTaskRenderReason(errors.New("account_view_unwritten: x")); got != transport.SiteViewAccountViewFailed {
		t.Fatalf("reason %q", got)
	}
	noteSiteTaskRender(99, errors.New("disk full"))
	if got := siteTaskRenderFailureUnits(); len(got) != 1 || got[0].Unit != "celikcron-99-*" || got[0].Reason != transport.AddressBlockWriteFailed {
		t.Fatalf("named %+v", got)
	}
	// Site 99 has no task file: the next reconcile drops it.
	reconcileSiteTimersFor(nil, true)
	if got := siteTaskRenderFailureUnits(); len(got) != 0 {
		t.Fatalf("a site without tasks is still named: %+v", got)
	}
}
