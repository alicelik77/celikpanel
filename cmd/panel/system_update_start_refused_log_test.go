package main

import (
	"bytes"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// TestEveryStartRefusedLogsItsReason (alpha.150 fourth fix round, review
// finding 3): PANEL_UPDATE_START_REFUSED tells the administrator to read why
// in the panel's journal, so each of its paths writes its reason there: the
// agent's refusal and a request that already ended as failed (before, the
// second wrote nothing). The line carries the bounded summary only.
func TestEveryStartRefusedLogsItsReason(t *testing.T) {
	withSystemUpdateBuild(t)
	var journal bytes.Buffer
	oldWriter, oldFlags := log.Writer(), log.Flags()
	log.SetOutput(&journal)
	log.SetFlags(0)
	t.Cleanup(func() { log.SetOutput(oldWriter); log.SetFlags(oldFlags) })
	cases := map[string]func(a *systemUpdateTestAgent){
		"found_failed": func(a *systemUpdateTestAgent) {
			a.status = transport.SystemUpdateStatusResponse{
				Found: true, RequestID: updateTestRequestID, Status: "failed",
				TargetVersion: updateTestTargetVersion, TargetCommit: updateTestTargetCommit,
				TargetSequence: "14", TargetOS: "linux", TargetArch: "amd64",
				TargetArchiveSHA256: updateTestTargetSHA, TargetArchiveSize: "1048576",
				CreatedAt: "2026-11-28T12:00:00Z", UpdatedAt: "2026-11-28T12:01:00Z",
				Error: "the worker stopped at /root/secret-path",
			}
		},
		"agent_refused": func(a *systemUpdateTestAgent) {
			a.start = transport.SystemUpdateStartResponse{Error: "another system update request is active"}
		},
	}
	for name, setup := range cases {
		fixture := newSystemUpdateTestFixture(t)
		journal.Reset()
		setup(fixture.agent)
		recorder := httptest.NewRecorder()
		fixture.panel.handlePanelUpdateStart(recorder, systemUpdateRequest(http.MethodPost, panelUpdateStartPath, systemUpdateStartBody(updateTestTargetVersion), roleAdmin))
		if recorder.Code != http.StatusConflict || !strings.Contains(recorder.Body.String(), "PANEL_UPDATE_START_REFUSED") {
			t.Fatalf("%s: %d %s", name, recorder.Code, recorder.Body.String())
		}
		line := journal.String()
		if !strings.Contains(line, "[panel-update]") || !strings.Contains(line, "refused") {
			t.Fatalf("%s: the panel's journal says nothing: %q", name, line)
		}
		if strings.Contains(line, "/root/secret-path") {
			t.Fatalf("%s: the journal line is not bounded: %q", name, line)
		}
	}
}
