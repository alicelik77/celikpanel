package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// R3a fifth fix round (3 Dec 2026), the Panel's half.

// Minor 3: the Agent refuses a switch of a site's own PHP service to a
// version the security emergency's lock holds on the server (a lock the
// Panel's own check did not see: taken after it). The customer's press is
// answered as a withdrawn version (409 VERSION_WITHDRAWN, the screen's words
// name the version), the record keeps its version; the emergency's own move
// names that version as withdrawn and the site as not moved. Without the
// change the press was answered as an unwritable configuration file and the
// move as a pool file changed on the server.
func TestASwitchTheAgentRefusesForTheLockIsAWithdrawnVersion(t *testing.T) {
	panel, domainID, siteID, agent := perSitePHPFixture(t)
	version, _ := perSiteRecord(t, panel, siteID)
	other := "8.4"
	if version == other {
		other = "8.2"
	}
	agent.ownAnswer = func(f *transport.SiteFileResult) {
		f.State, f.Outcome, f.Reason = transport.SiteFileStateUnknown, transport.SiteFileOutcomeRefused, transport.SiteFileReasonPerSitePHPVersionLocked
		f.Detail = "PHP " + other + " is held by the security emergency's lock on this server (its shared PHP-FPM service is masked), so the site's PHP stays on PHP " + version + "; nothing was changed"
	}
	recorder := httptest.NewRecorder()
	panel.handleDomainPHPSettings(recorder, perSiteRequestAs(http.MethodPost, fmt.Sprintf("/api/v1/domains/%d/php", domainID), `{"php_version":"`+other+`"}`, roleAdmin))
	var body apiErrorBody
	_ = json.Unmarshal(recorder.Body.Bytes(), &body)
	if recorder.Code != http.StatusConflict || body.Code != errCodeVersionWithdrawn || body.Vars["name"] != "PHP "+other {
		t.Fatalf("the refused switch: %d %s", recorder.Code, recorder.Body.String())
	}
	if got, _ := perSiteRecord(t, panel, siteID); got != version {
		t.Fatalf("the record took %q", got)
	}

	err := panel.moveSitePHPVersion(context.Background(), domainID, version, other, false, transport.EmergencyUnitState{Present: true, Active: true})
	var step *suspensionStepError
	if !errors.As(err, &step) || step.kind != "prerequisite" || !strings.Contains(err.Error(), "PHP "+other+" is itself withdrawn for security") ||
		!strings.Contains(err.Error(), "stays on PHP "+version) {
		t.Fatalf("the emergency's move: %v", err)
	}
	if got, _ := perSiteRecord(t, panel, siteID); got != version {
		t.Fatalf("the move's record took %q", got)
	}
}
