package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// alpha.150 fourth fix round (review findings 2-4): the start's answers given
// after it looked the request id up, or because the agent could not be
// verified, as the page receives them from the panel's real handler (kept in
// web/tests/fixtures/real-path/panel-update-start-answers.json; the web tests
// feed the page exactly that JSON). CELIKPANEL_WRITE_REAL_PATH=1 writes it.
func TestTheUpdatesStartAnswersAfterTheLookupOnTheRealPath(t *testing.T) {
	withSystemUpdateBuild(t)
	sameTarget := func(status, summary string) transport.SystemUpdateStatusResponse {
		return transport.SystemUpdateStatusResponse{
			Found: true, RequestID: updateTestRequestID, Status: status,
			TargetVersion: updateTestTargetVersion, TargetCommit: updateTestTargetCommit,
			TargetSequence: "14", TargetOS: "linux", TargetArch: "amd64",
			TargetArchiveSHA256: updateTestTargetSHA, TargetArchiveSize: "1048576",
			CreatedAt: "2026-11-28T12:00:00Z", UpdatedAt: "2026-11-28T12:01:00Z", Error: summary,
		}
	}
	cases := []struct {
		name, code string
		status     int
		setup      func(a *systemUpdateTestAgent)
	}{
		{"status_unavailable", "PANEL_UPDATE_STATUS_UNAVAILABLE", http.StatusServiceUnavailable, func(a *systemUpdateTestAgent) {
			a.status = transport.SystemUpdateStatusResponse{Error: "multiple active system update requests are ambiguous"}
		}},
		{"request_conflict", "PANEL_UPDATE_REQUEST_CONFLICT", http.StatusConflict, func(a *systemUpdateTestAgent) {
			other := sameTarget("queued", "")
			other.TargetCommit = strings.Repeat("e", 40)
			a.status = other
		}},
		{"start_refused_found_failed", "PANEL_UPDATE_START_REFUSED", http.StatusConflict, func(a *systemUpdateTestAgent) {
			a.status = sameTarget("failed", "the worker stopped")
		}},
		{"unavailable_build_pair", "PANEL_UPDATE_UNAVAILABLE", http.StatusServiceUnavailable, func(a *systemUpdateTestAgent) {
			a.version.Commit = strings.Repeat("f", 40)
		}},
		{"agent_unavailable", "PANEL_UPDATE_AGENT_UNAVAILABLE", http.StatusBadGateway, func(a *systemUpdateTestAgent) {
			a.statusErr = errors.New("the agent's store could not be opened")
		}},
		{"invalid_confirmation_build", "PANEL_UPDATE_INVALID_CONFIRMATION", http.StatusBadRequest, nil},
	}
	pages := map[string]any{}
	for _, c := range cases {
		fixture := newSystemUpdateTestFixture(t)
		body := systemUpdateStartBody(updateTestTargetVersion)
		if c.setup != nil {
			c.setup(fixture.agent)
		} else {
			// Not found, then the page's current build is not this panel's (line after the lookup).
			body = strings.Replace(body, updateTestCurrentCommit, strings.Repeat("a", 40), 1)
		}
		recorder := httptest.NewRecorder()
		fixture.panel.handlePanelUpdateStart(recorder, systemUpdateRequest(http.MethodPost, panelUpdateStartPath, body, roleAdmin))
		var answer map[string]any
		if err := json.Unmarshal(recorder.Body.Bytes(), &answer); err != nil {
			t.Fatal(err)
		}
		if recorder.Code != c.status || answer["code"] != c.code || fixture.agent.startCalls != 0 {
			t.Fatalf("%s: %d %s (starts %d)", c.name, recorder.Code, recorder.Body.String(), fixture.agent.startCalls)
		}
		pages[c.name] = map[string]any{"status": recorder.Code, "body": answer}
	}
	panelRealPathFixture(t, "panel-update-start-answers.json", pages)
}
