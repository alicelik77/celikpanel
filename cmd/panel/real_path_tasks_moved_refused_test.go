package main

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// TestTasksMovedThenProgramsRefusedReachesThePageThroughTheRealHandler
// (alpha.150 fourth fix round, review finding 5): a press whose tasks part
// moved the site's scheduled tasks and whose programs' part the Agent then
// refused for a reason that clears by itself reaches the page with both
// parts; the JSON is kept in panel-move-tasks-moved-refused.json and the web
// test checks that the window says the tasks were moved and the programs were
// not, and why, never "nothing was moved".
//
// What is real and what is not (fifth fix round, review finding 8): the
// programs' refusals are the Agent's kept real answers
// (agent-move-refusals.json); the tasks part's Agent answer is built by hand
// at the agent seam (SiteTasksMoveResponse{Outcome: ...} below, only its
// outcome); the panel's handler and the JSON it writes are real.
func TestTasksMovedThenProgramsRefusedReachesThePageThroughTheRealHandler(t *testing.T) {
	useHostMemory(t, 8192)
	f := newRightsFixture(t)
	f.exec(t, `INSERT INTO sites (domain_id, document_root, project_type) VALUES (9902, '/srv/node', 'node')`)
	var refusals map[string]transport.MoveSiteSliceResponse
	readRealPathFixture(t, "agent-move-refusals.json", &refusals)
	agent := useRealPathMoveAgent(t)
	handler := siteLimitsMux(f)
	cases := []struct{ name, code, tasks string }{
		{"site_busy", "site_busy", transport.SiteTasksMoved},
		{"update_running", "update_running", transport.SiteTasksMoved},
		{"build", "build", transport.SiteTasksMoved},
		{"another_move_crontab_back", "another_move", transport.SiteTasksCrontabBack},
	}
	pages := map[string]any{}
	for i, c := range cases {
		agent.slice = refusals[c.code]
		agent.tasks = transport.SiteTasksMoveResponse{Outcome: c.tasks} // agent answer built by hand
		agent.sliceCalls = 0
		w := siteLimitsCall(t, f, handler, authzMatrixAdminID, http.MethodPost, "/api/v1/domains/9902/site-limits/move",
			`{"request_id":"realpath-tasksmoved-`+itoa(i)+`"}`)
		if w.Code != http.StatusOK {
			t.Fatalf("%s: %d %s", c.name, w.Code, w.Body.String())
		}
		var body map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		tasks, _ := body["tasks"].(map[string]any)
		reason, _ := body["reason"].(map[string]any)
		if agent.sliceCalls != 1 || body["done"] != false || reason["code"] != c.code || tasks["outcome"] != c.tasks {
			t.Fatalf("%s: the page receives %s (programs asked %d)", c.name, w.Body.String(), agent.sliceCalls)
		}
		pages[c.name] = body
	}
	panelRealPathFixture(t, "panel-move-tasks-moved-refused.json", pages)
}
