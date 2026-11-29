package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/recoveryobs"
	"github.com/alicelik/celikpanel/internal/transport"
)

// alpha.151 (alpha.150 lab D13, evidence a4-s22-A.txt): the update to
// v0.1.0-alpha.174 whose updater was killed (17:33:05) and which the
// server's recovery returned to the release it ran before (17:33:36,
// rollback_verified). The panel's real status handler answers it with the
// bounded summary the lab captured: longer than 240 characters and with the
// product's own paths, so the page refused the whole answer and showed "the
// state could not be read" for ever. The JSON the page receives, and the
// recovery record's JSON it reads beside it, are kept in
// panel-update-rolled-back-a150-lab.json for the web test
// (update-rolled-back-summary-a151-mounted.test.mjs).

const (
	labUpdateRequestID = "8152cbcef61cd238c0f9c44c37a5f2f1"
	// The summary the lab's browser received (a4-s22-A.txt, 17:34:19 FETCH).
	labUpdateSummary = "!! CELIKPANEL_UPDATE_FAILURE code=update_failed state=rolled_back reason=the updater stopped without its own summary while its release transaction was open detail=/var/backups/celikpanel/releases/.download.Xf3eEak4/extract/celikpanel-v0.1.0-alpha.174/bootstrap-prebuilt-update.sh: line 973: 52533 Killed env -i PATH=[hidden] HOME=[hidden] LC_ALL=[hidden] CELIKPANEL_TRUSTED_RELEASE_ROOT=[hidden] CELI..."
)

// labUpdateAgentStatus is the Agent's record of the lab's request: the
// worker's line for the killed updater (the values of the environment it
// started the installer with are stand-ins; the panel hides every one).
func labUpdateAgentStatus() transport.SystemUpdateStatusResponse {
	return transport.SystemUpdateStatusResponse{
		Found: true, RequestID: labUpdateRequestID, Status: "failed",
		TargetVersion: "v0.1.0-alpha.174", TargetCommit: "ffe6fd403f92a2b601c131361ab20b07962837b9",
		TargetSequence: "174", TargetOS: "linux", TargetArch: "amd64",
		TargetArchiveSHA256: "af09db6300a31e349c3d9315e30ab3d64ecdf92daae62ac2f4d3b02e23580478", TargetArchiveSize: "74884457",
		CreatedAt: "2026-11-28T17:32:40.667393015Z", UpdatedAt: "2026-11-28T17:33:05.305183816Z",
		Error: "reviewed updater failed: exit status 137: !! CELIKPANEL_UPDATE_FAILURE code=update_failed state=recovery_required " +
			"reason=the updater stopped without its own summary while its release transaction was open " +
			"detail=/var/backups/celikpanel/releases/.download.Xf3eEak4/extract/celikpanel-v0.1.0-alpha.174/bootstrap-prebuilt-update.sh: line 973: 52533 Killed" +
			"                  env -i PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin HOME=/root LC_ALL=C " +
			"CELIKPANEL_TRUSTED_RELEASE_ROOT=/var/backups/celikpanel/releases/.download.Xf3eEak4/extract/celikpanel-v0.1.0-alpha.174 " +
			"CELIKPANEL_RELEASE_TRANSACTION=1 bash ./update.sh --normal",
	}
}

// labUpdateRecovery is the recovery record the lab printed ("phase=recovered
// reason=rollback_verified proof=rollback_verified previous_failure=update_failed").
func labUpdateRecovery(id string) recoveryobs.Status {
	if id != labUpdateRequestID {
		return recoveryobs.Status{Schema: recoveryobs.StatusSchema, RequestID: id, Observation: "unavailable", TerminalProof: "none", Reason: "observation_unavailable"}
	}
	return recoveryobs.Status{Schema: recoveryobs.StatusSchema, RequestID: id, Observation: "known", Phase: "recovered",
		TerminalProof: "rollback_verified", Reason: "rollback_verified", ObservedAt: "2026-11-28T17:33:36Z", PreviousFailure: "update_failed"}
}

func TestTheLabsRolledBackUpdateReachesThePageOnTheRealPath(t *testing.T) {
	withSystemUpdateBuild(t)
	oldNow := panelUpdateNow
	panelUpdateNow = func() time.Time { return time.Date(2026, 11, 28, 17, 34, 19, 0, time.UTC) }
	t.Cleanup(func() { panelUpdateNow = oldNow })
	fixture := newSystemUpdateTestFixture(t)
	fixture.agent.status = labUpdateAgentStatus()
	fixture.panel.recoveryStatus = labUpdateRecovery

	recorder := httptest.NewRecorder()
	fixture.panel.handlePanelUpdateStatus(recorder, systemUpdateRequest(http.MethodGet, panelUpdateStatusPath+"?request_id="+labUpdateRequestID, "", roleAdmin))
	var status map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &status); err != nil {
		t.Fatal(err)
	}
	if recorder.Code != http.StatusOK || status["status"] != "failed" || status["phase"] != "rolled_back" || status["summary"] != labUpdateSummary {
		t.Fatalf("the page receives %d %s", recorder.Code, recorder.Body.String())
	}
	// What the page refused it for: the summary is not a plain line.
	if plainPanelUpdateSummary(labUpdateSummary, 240) {
		t.Fatal("the lab's summary would pass the page's check")
	}

	recovery := httptest.NewRecorder()
	fixture.panel.serveRecoveryStatus(recovery, systemUpdateRequest(http.MethodGet, panelRecoveryStatusPath+"?request_id="+labUpdateRequestID, "", roleAdmin), labUpdateRecovery)
	var observation map[string]any
	if err := json.Unmarshal(recovery.Body.Bytes(), &observation); err != nil {
		t.Fatal(err)
	}
	if recovery.Code != http.StatusOK || observation["phase"] != "recovered" || observation["terminal_proof"] != "rollback_verified" {
		t.Fatalf("the recovery record reads %d %s", recovery.Code, recovery.Body.String())
	}
	panelRealPathFixture(t, "panel-update-rolled-back-a150-lab.json", map[string]any{
		"status":   map[string]any{"status": recorder.Code, "body": status},
		"recovery": map[string]any{"status": recovery.Code, "body": observation},
	})
}
