package main

import (
	"testing"
	"time"
)

// The Agent's proof that nothing follows a failed update reaches the page, and
// only for a failed one; its absence stays "not known".
func TestPanelUpdateStatusPassesOnThatNothingIsOpen(t *testing.T) {
	withSystemUpdateBuild(t)
	withPlanClock(t, planTestCreated.Add(130*time.Second))
	fixture := newSystemUpdateTestFixture(t)
	for _, test := range []struct {
		status string
		open   bool
		want   bool
	}{{"failed", true, true}, {"failed", false, false}, {"running", true, false}} {
		fixture.agent.status = planTestStatus(test.status)
		if test.status == "failed" {
			fixture.agent.status.Error = "reviewed updater failed: exit status 1: !! CELIKPANEL_UPDATE_FAILURE code=update_failed state=recovery_required reason=agent identity changed before freeze detail="
		}
		fixture.agent.status.NothingOpen = test.open
		if got := readPlanStatus(t, fixture).NothingOpen; got != test.want {
			t.Fatalf("%s, said %v: nothing_open = %v", test.status, test.open, got)
		}
	}
}
