package main

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// TestAKeptTasksRecordsCardThroughTheRealHandler (alpha.150 fourth fix round,
// lab agent 3 D9): the JSON the site card receives from the panel's real
// handler for the lab's state: a kept record of a tasks move (the crontab
// emptied, the timers off, the Agent's start resolved it as "unknown"), while
// the Agent's tasks read still lists the site as moved. Kept in
// web/tests/fixtures/real-path/panel-site-limits-kept-tasks.json; the web
// test checks that the card's Scheduled tasks part does not say the tasks
// run inside the limits and says the interrupted move in words. Nothing new
// is read: the fields are the ones the card already receives.
//
// What is real and what is not (fifth fix round, review finding 8): both
// Agent answers (the slices status read and the tasks-moved read below) are
// built by hand at the agent seam, shaped after the lab's state; they are not
// the Agent's own answers. The panel's handler and the JSON it writes are real.
func TestAKeptTasksRecordsCardThroughTheRealHandler(t *testing.T) {
	useHostMemory(t, 8192)
	f := newRightsFixture(t)
	f.exec(t, `INSERT INTO sites (domain_id, document_root, project_type) VALUES (9902, '/srv/node', 'node')`)
	var siteID int
	_ = f.panel.db.GetDB().QueryRow(`SELECT id FROM sites WHERE domain_id = 9902`).Scan(&siteID)
	oldRead, oldTasks := readSiteSlicesCall, siteTasksMovedCall
	t.Cleanup(func() { readSiteSlicesCall, siteTasksMovedCall = oldRead, oldTasks })
	// Agent answer built by hand (the slices status read).
	readSiteSlicesCall = func(p *Panel, ctx context.Context, req *transport.SiteSlicesStatusRequest) (transport.SiteSlicesStatusResponse, error) {
		resp := transport.SiteSlicesStatusResponse{}
		for _, q := range req.Sites {
			slice := "celiksite_" + strconv.Itoa(q.SiteID) + ".slice"
			status := transport.SiteSliceStatus{SiteID: q.SiteID, Slice: slice, File: transport.SiteFileManagedUnchanged,
				MoveInterrupted: &transport.SiteSliceMoveRecovery{At: "2026-11-28T11:30:00Z", Units: map[string]string{}, Kept: true,
					Tasks: transport.SiteTasksUnknown, TasksStep: "crontab_emptied", TasksSite: q.SiteID, TasksAccount: "customer_test",
					TasksRunning: transport.SiteTasksRunNone}}
			for _, u := range q.Units {
				status.Units = append(status.Units, transport.SiteSliceUnit{Unit: u, Placement: transport.SiteUnitOutside, Slice: "system.slice"})
			}
			resp.Sites = append(resp.Sites, status)
		}
		return resp, nil
	}
	// Agent answer built by hand (the tasks-moved read).
	siteTasksMovedCall = func(p *Panel, ctx context.Context, req *transport.SiteTasksMovedRequest) (transport.SiteTasksMovedResponse, error) {
		return transport.SiteTasksMovedResponse{Moved: []int{siteID},
			Recovery: map[string]string{strconv.Itoa(siteID): "2026-11-28T11:30:00Z " + transport.SiteTasksUnknown}}, nil
	}
	w := siteLimitsCall(t, f, siteLimitsMux(f), authzMatrixAdminID, http.MethodGet, "/api/v1/domains/9902/site-limits", "")
	if w.Code != http.StatusOK {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	interrupted, _ := body["move_interrupted"].(map[string]any)
	tasks, _ := body["tasks"].(map[string]any)
	if interrupted["kept"] != true || interrupted["tasks_running"] != "none" || tasks["moved"] != true || tasks["recovery"] == nil {
		t.Fatalf("the card receives %s", w.Body.String())
	}
	panelRealPathFixture(t, "panel-site-limits-kept-tasks.json", map[string]any{"kept_tasks_none": body})
}
