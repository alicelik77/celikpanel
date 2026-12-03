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
	"time"

	"github.com/alicelik/celikpanel/internal/services"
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
// move as a pool file changed on the server. Sixth fix round (minor 2): this
// holds while the Panel holds a lock of that version (here at stage stopped,
// not marked withdrawn, so the Panel's own check lets the press through);
// without one, see TestAVersionItsOwnerMaskedIsNotWithdrawnForSecurity.
func TestASwitchTheAgentRefusesForTheLockIsAWithdrawnVersion(t *testing.T) {
	panel, domainID, siteID, agent := perSitePHPFixture(t)
	version, _ := perSiteRecord(t, panel, siteID)
	other := "8.4"
	if version == other {
		other = "8.2"
	}
	if _, err := panel.db.GetDB().Exec(`INSERT INTO security_emergencies (id, component, version, reason, stage) VALUES ('emergency-php-lock-000051', 'php', ?, 'CVE-2026-0001', 'stopped')`, other); err != nil {
		t.Fatal(err)
	}
	agent.ownAnswer = func(f *transport.SiteFileResult) {
		f.State, f.Outcome, f.Reason = transport.SiteFileStateUnknown, transport.SiteFileOutcomeRefused, transport.SiteFileReasonPerSitePHPVersionLocked
		f.Detail = "PHP " + other + "'s shared service is masked on this server (the security emergency's lock, or the server owner's own choice), so the site's PHP stays on PHP " + version + "; nothing was changed"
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

// SF-b: what the sandbox proof could not confirm reaches every place that says
// a site's own PHP service runs with its limits not confirmed. The Problems
// line's Name starts with it (a line break, then the drop-in files, still
// ending in .conf: the alert keeps only the Name); the alert's words say that
// the limits could not be confirmed, what failed, and that the files are
// present and may be the cause, no longer that they are; Apply's answer gives
// it to an administrator (own_service_why) and never to a customer. An Agent
// that sends none: the files alone, and words without it. Without the change
// the reason never left the Agent and the words blamed the files.
func TestWhatFailedReachesTheLineTheAlertAndApply(t *testing.T) {
	panel, domainID, siteID, agent := perSitePHPFixture(t)
	oldStart, oldCall, oldNeeds := startSitePHPServiceRead, sitePHPServicesCall, sitePHPServiceReadNeedsAgent
	t.Cleanup(func() {
		startSitePHPServiceRead, sitePHPServicesCall, sitePHPServiceReadNeedsAgent = oldStart, oldCall, oldNeeds
		sitePHPServiceProblemReading = sitePHPServiceReading{}
	})
	startSitePHPServiceRead, sitePHPServiceReadNeedsAgent = func(run func()) { run() }, false
	unit := strings.TrimSuffix(services.PerSitePHPUnit(siteID), ".service")
	dropIn := "/etc/systemd/system/" + unit + ".service.d/override.conf"
	why := "unreadable: table inet celikpanel_mail not found"
	read := func(state transport.SitePHPServiceState) []monitoringProblem {
		sitePHPServiceProblemReading = sitePHPServiceReading{}
		sitePHPServicesCall = func(context.Context, *Panel) (transport.SitePHPServicesResponse, error) {
			return transport.SitePHPServicesResponse{Services: []transport.SitePHPServiceState{state}}, nil
		}
		return panel.sitePHPServiceProblems(context.Background(), time.Now())
	}
	state := transport.SitePHPServiceState{SiteID: siteID, Unit: unit, ActiveState: "active", UnitFileState: "enabled",
		OwnerFiles: []string{dropIn}, LimitsUnconfirmed: why + "."}
	got := read(state)
	if len(got) != 1 || got[0].Actor != "server_owner" || got[0].Name != why+"\n"+dropIn {
		t.Fatalf("the line: %+v", got)
	}
	en, tr := alertLine(pendingAlertMail{kind: got[0].Kind, subject: got[0].Subject, name: got[0].Name})
	for _, want := range []string{"could not be confirmed. What failed: " + why + ".", "present in " + dropIn + " (systemd drop-ins) and may be the cause"} {
		if !strings.Contains(en, want) {
			t.Fatalf("the alert %q lacks %q", en, want)
		}
	}
	if !strings.Contains(tr, "doğrulanamadı. Başarısız olan: "+why+".") || !strings.Contains(tr, dropIn) || strings.Contains(en, "with them in place") {
		t.Fatalf("the alert words %q / %q", en, tr)
	}
	// An Agent that sends no reason.
	state.LimitsUnconfirmed = ""
	if got := read(state); len(got) != 1 || got[0].Name != dropIn {
		t.Fatalf("the line without a reason: %+v", got)
	}
	if en, _ := alertLine(pendingAlertMail{kind: "site_php_owner_file", subject: "shop.example.com", name: dropIn}); strings.Contains(en, "What failed") || !strings.Contains(en, dropIn) {
		t.Fatalf("the alert without a reason %q", en)
	}

	// Apply of the same version: the administrator is told what failed.
	version, _ := perSiteRecord(t, panel, siteID)
	agent.ownAnswer = func(f *transport.SiteFileResult) {
		f.Outcome, f.Reason, f.LimitsWhy = transport.SiteFileOutcomeUnchanged, transport.SiteFileReasonPerSitePHPDropIn, why+"."
		f.Detail = "the site's limits and protection could not be confirmed (" + why + "); present and possibly the cause: " + dropIn
	}
	recorder := httptest.NewRecorder()
	panel.handleDomainPHPSettings(recorder, perSiteRequestAs(http.MethodPost, fmt.Sprintf("/api/v1/domains/%d/php", domainID), `{"php_version":"`+version+`"}`, roleAdmin))
	var body map[string]string
	_ = json.Unmarshal(recorder.Body.Bytes(), &body)
	if recorder.Code != http.StatusOK || body["own_service"] != sitePHPOwnNoteDropIn || body["own_service_why"] != why {
		t.Fatalf("Apply's answer: %d %s", recorder.Code, recorder.Body.String())
	}
	// A customer's answer never carries it (it can name the server's units).
	file := &transport.SiteFileResult{Reason: transport.SiteFileReasonPerSitePHPDropIn, LimitsWhy: why}
	customer := perSiteRequestAs(http.MethodPost, "/", `{}`, roleCustomer)
	if got := sitePHPOwnWhy(customer, file, sitePHPOwnNoteDropIn); got != "" {
		t.Fatalf("a customer is told %q", got)
	}
	if got := sitePHPOwnWhy(perSiteRequestAs(http.MethodPost, "/", `{}`, roleAdmin), file, sitePHPOwnNoteKept); got != "" {
		t.Fatalf("a kept file without unconfirmed limits is told %q", got)
	}
}
