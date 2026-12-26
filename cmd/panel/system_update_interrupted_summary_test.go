package main

import "testing"

// The Agent's record of an update that was cut off before anything was changed
// must reach the screen word for word; without its code in the reviewed list
// the owner is told only that the server's log says more.
func TestPanelUpdateSummaryKeepsAnUpdateCutOffBeforeAnyChange(t *testing.T) {
	const line = "!! CELIKPANEL_UPDATE_FAILURE code=update_interrupted state=unchanged reason=the update was interrupted before anything was changed detail="
	if got := sanitizePanelUpdateSummary(line); got != line {
		t.Fatalf("got %q", got)
	}
	if !panelUpdateFailureCodes["update_interrupted"] {
		t.Fatal("the code is not in the reviewed list")
	}
}
