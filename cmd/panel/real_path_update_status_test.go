package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// TestTheUpdatesStatusReadReachesThePageOnTheRealPath (alpha.150 fifth fix
// round, review finding 2): the Agent's real status answers (cmd/agent
// real_path_update_status_linux_test.go, kept in agent-update-status.json) go
// through the real transport into the panel's real status handler. When the
// Agent's store cannot be read the page receives 503
// PANEL_UPDATE_STATUS_UNAVAILABLE (system_update_handlers.go, the status
// handler's "status lookup failed" branch), not a restart; when nothing exists
// it receives found=false. The JSON the page receives is kept in
// panel-update-status.json; the web test
// (update-refusal-real-path-a150-mounted.test.mjs) feeds the page exactly that.
func TestTheUpdatesStatusReadReachesThePageOnTheRealPath(t *testing.T) {
	withSystemUpdateBuild(t)
	var agent map[string]transport.SystemUpdateStatusResponse
	readRealPathFixture(t, "agent-update-status.json", &agent)
	if agent["store_unreadable"].Error == "" || agent["not_found"].Found {
		t.Fatalf("the Agent's kept answers: %+v", agent)
	}
	cases := []struct {
		name   string
		status int
		code   string
	}{
		{"store_unreadable", http.StatusServiceUnavailable, "PANEL_UPDATE_STATUS_UNAVAILABLE"},
		{"not_found", http.StatusOK, ""},
	}
	pages := map[string]any{}
	for _, c := range cases {
		fixture := newSystemUpdateTestFixture(t)
		fixture.agent.status = agent[c.name]
		recorder := httptest.NewRecorder()
		fixture.panel.handlePanelUpdateStatus(recorder, systemUpdateRequest(http.MethodGet, panelUpdateStatusPath+"?request_id="+updateTestRequestID, "", roleAdmin))
		var body map[string]any
		if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		if recorder.Code != c.status || (c.code != "" && body["code"] != c.code) || (c.code == "" && body["found"] != false) {
			t.Fatalf("%s: %d %s", c.name, recorder.Code, recorder.Body.String())
		}
		pages[c.name] = map[string]any{"status": recorder.Code, "body": body}
	}
	panelRealPathFixture(t, "panel-update-status.json", pages)
}
