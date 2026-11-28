package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// alpha.150 fourth fix round (review finding 1): a refused start is withdrawn
// by the page only when it is proven not started. A refusal given before the
// request id is looked up (a malformed request, 401/403) is; for every other
// one the page asks the exact abandon once and withdraws only on its negative
// receipt. The Agent's real abandon answers (cmd/agent
// real_path_update_abandon_linux_test.go, kept in agent-update-abandon.json)
// go through the real transport into the panel's real abandon; the JSON the
// page receives is kept in panel-update-abandon.json, and the pre-lookup
// refusals of the real start in panel-update-start-prelookup.json. The web
// test (update-refusal-real-path-a150-mounted.test.mjs) feeds the page exactly
// that JSON.

func systemUpdateBodyWithID(requestID string) string {
	return strings.Replace(systemUpdateStartBody(updateTestTargetVersion), updateTestRequestID, requestID, 1)
}

// TestTheUpdatesAbandonReachesThePageOnTheRealPath: the receipt carries the
// typed abandoned mark; an attempt that exists comes back unchanged and
// without it; an abandon while another server operation holds the panel's
// mutation lock is refused (BUSY), so the page keeps following.
func TestTheUpdatesAbandonReachesThePageOnTheRealPath(t *testing.T) {
	withSystemUpdateBuild(t)
	var agent map[string]transport.SystemUpdateStatusResponse
	readRealPathFixture(t, "agent-update-abandon.json", &agent)
	if agent["receipt"].Error != transport.SystemUpdateAbandonedError || agent["attempt_exists"].Status != "queued" {
		t.Fatalf("the Agent's kept answers: %+v", agent)
	}
	cases := []struct {
		name, requestID string
		answer          transport.SystemUpdateStatusResponse
		hold            bool
		status          int
	}{
		{"receipt", agent["receipt"].RequestID, agent["receipt"], false, http.StatusOK},
		{"attempt_exists", agent["attempt_exists"].RequestID, agent["attempt_exists"], false, http.StatusOK},
		{"busy", agent["receipt"].RequestID, agent["receipt"], true, http.StatusConflict},
	}
	pages := map[string]any{}
	for _, c := range cases {
		fixture := newSystemUpdateTestFixture(t)
		fixture.agent.abandon = c.answer
		if c.hold {
			fixture.panel.serviceMutationMu.Lock()
		}
		recorder := httptest.NewRecorder()
		fixture.panel.handlePanelUpdateAbandon(recorder, systemUpdateRequest(http.MethodPost, panelUpdateAbandonPath, systemUpdateBodyWithID(c.requestID), roleAdmin))
		if c.hold {
			fixture.panel.serviceMutationMu.Unlock()
		}
		var body map[string]any
		if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		if recorder.Code != c.status {
			t.Fatalf("%s: %d %s", c.name, recorder.Code, recorder.Body.String())
		}
		switch c.name {
		case "receipt":
			if body["abandoned"] != true || body["status"] != "failed" || body["found"] != true {
				t.Fatalf("the receipt is not marked: %s", recorder.Body.String())
			}
		case "attempt_exists":
			if _, marked := body["abandoned"]; marked || body["status"] != "queued" {
				t.Fatalf("an attempt that exists is not a receipt: %s", recorder.Body.String())
			}
		case "busy":
			if body["code"] != "PANEL_UPDATE_BUSY" || fixture.agent.abandonCalls != 0 {
				t.Fatalf("the busy abandon: %s (agent asked %d)", recorder.Body.String(), fixture.agent.abandonCalls)
			}
		}
		pages[c.name] = map[string]any{"status": recorder.Code, "body": body}
	}
	panelRealPathFixture(t, "panel-update-abandon.json", pages)
}

// TestTheUpdatesPreLookupRefusalsOnTheRealPath: the answers the start gives
// before it looks the request id up; the Agent is asked nothing.
func TestTheUpdatesPreLookupRefusalsOnTheRealPath(t *testing.T) {
	withSystemUpdateBuild(t)
	notConfirmed := strings.Replace(systemUpdateStartBody(updateTestTargetVersion), `"confirmed":true`, `"confirmed":false`, 1)
	cases := []struct{ name, body, role string }{
		{"invalid_request", `{"request_id":`, roleAdmin},
		{"invalid_confirmation", notConfirmed, roleAdmin},
		{"admin_only", systemUpdateStartBody(updateTestTargetVersion), roleCustomer},
	}
	pages := map[string]any{}
	for _, c := range cases {
		fixture := newSystemUpdateTestFixture(t)
		recorder := httptest.NewRecorder()
		fixture.panel.handlePanelUpdateStart(recorder, systemUpdateRequest(http.MethodPost, panelUpdateStartPath, c.body, c.role))
		var body map[string]any
		if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		fixture.agent.mu.Lock()
		asked := fixture.agent.versionCalls + fixture.agent.statusCalls + fixture.agent.startCalls
		fixture.agent.mu.Unlock()
		if asked != 0 || (recorder.Code != http.StatusBadRequest && recorder.Code != http.StatusForbidden) {
			t.Fatalf("%s: %d %s (agent asked %d)", c.name, recorder.Code, recorder.Body.String(), asked)
		}
		pages[c.name] = map[string]any{"status": recorder.Code, "body": body}
	}
	panelRealPathFixture(t, "panel-update-start-prelookup.json", pages)
}
