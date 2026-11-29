package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// alpha.151 fix round (review finding 8): a tab that still shows an offered
// Update on a server that has not finished starting presses it. The start is
// refused before anything is sent (the host's identity cannot be read while
// systemd says starting), and is answered as that definite refusal,
// PANEL_UPDATE_HOST_STARTING, with the units and the command when the boot's
// journal names them; before, the read-only check refused it as "the
// discovered update changed" and the page asked for the abandon, which the
// same host refuses before dispatch (502 PANEL_UPDATE_AGENT_UNAVAILABLE).
// The answers the page receives from the real handlers are kept in
// web/tests/fixtures/real-path/panel-update-start-host-starting.json for the
// mounted page test (update-start-host-starting-a151-mounted.test.mjs).
// CELIKPANEL_WRITE_REAL_PATH=1 writes it.
func TestTheStartOnAServerThatHasNotFinishedStartingIsADefiniteRefusal(t *testing.T) {
	withSystemUpdateBuild(t)
	const starting = `detect host platform: systemd is not ready: systemd state "starting" exited with status 1`
	answer := func(recorder *httptest.ResponseRecorder) map[string]any {
		t.Helper()
		var body map[string]any
		if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		return map[string]any{"status": recorder.Code, "body": body}
	}
	pages := map[string]any{}
	for name, hostErr := range map[string]string{
		"starting":   starting,
		"boot_cycle": starting + "; " + transport.HostBootCycleMarker + " cloud-init-network.service",
	} {
		panel, agent := startingHostPanel(t, hostErr)
		// The Agent's own check refuses on that host as well (its host
		// policy check, verifySystemUpdateHostPolicy): before this round
		// that refusal answered the start, 409 PANEL_UPDATE_TARGET_CHANGED.
		agent.check = transport.SystemUpdateCheckResponse{Error: "host is still starting; check for updates again after startup completes: " + hostErr}
		recorder := httptest.NewRecorder()
		panel.handlePanelUpdateStart(recorder, systemUpdateRequest(http.MethodPost, panelUpdateStartPath, systemUpdateStartBody(updateTestTargetVersion), roleAdmin))
		got := answer(recorder)
		body := got["body"].(map[string]any)
		if recorder.Code != http.StatusServiceUnavailable || body["code"] != panelUpdateHostStartingCode {
			t.Fatalf("%s: %d %s", name, recorder.Code, recorder.Body.String())
		}
		if name == "boot_cycle" {
			vars, _ := body["vars"].(map[string]any)
			if body["reason"] != panelUpdateReasonHostBootCycle || vars["command"] != "sudo systemctl start -- cloud-init-network.service" {
				t.Fatalf("%s: %s", name, recorder.Body.String())
			}
		}
		// Nothing was sent: neither the check nor the start reached the Agent.
		if agent.checkCalls != 0 || agent.startCalls != 0 {
			t.Fatalf("%s: the Agent was asked to check (%d) or start (%d)", name, agent.checkCalls, agent.startCalls)
		}
		pages[name] = got
		if name == "starting" {
			// The abandon the page asked before this round: refused before
			// dispatch on the same host (the RPC policy is unchanged).
			abandon := httptest.NewRecorder()
			panel.handlePanelUpdateAbandon(abandon, systemUpdateRequest(http.MethodPost, panelUpdateAbandonPath, systemUpdateStartBody(updateTestTargetVersion), roleAdmin))
			refused := answer(abandon)
			if abandon.Code != http.StatusBadGateway || refused["body"].(map[string]any)["code"] != "PANEL_UPDATE_AGENT_UNAVAILABLE" {
				t.Fatalf("the abandon: %d %s", abandon.Code, abandon.Body.String())
			}
			pages["abandon_refused"] = refused
		}
	}
	// Any other refusal of the host's identity goes on as before: the
	// read-only check is sent and the Agent's own check refuses it.
	const tampered = "detect host platform: systemd is not ready: /run/systemd/private must have exactly one hard link"
	panel, agent := startingHostPanel(t, tampered)
	agent.check = transport.SystemUpdateCheckResponse{Error: "host package-manager policy could not be verified; the server owner must resolve the reported host check and check for updates again: " + tampered}
	recorder := httptest.NewRecorder()
	panel.handlePanelUpdateStart(recorder, systemUpdateRequest(http.MethodPost, panelUpdateStartPath, systemUpdateStartBody(updateTestTargetVersion), roleAdmin))
	var other map[string]any
	_ = json.Unmarshal(recorder.Body.Bytes(), &other)
	if recorder.Code != http.StatusConflict || other["code"] != "PANEL_UPDATE_TARGET_CHANGED" || agent.checkCalls != 1 || agent.startCalls != 0 {
		t.Fatalf("another refusal: %d %s (checks %d, starts %d)", recorder.Code, recorder.Body.String(), agent.checkCalls, agent.startCalls)
	}
	panelRealPathFixture(t, "panel-update-start-host-starting.json", pages)
}
