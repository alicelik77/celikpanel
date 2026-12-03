package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// R3a fix round (3 Dec 2026), second part.

// A-S2: every pool request carries the site's subscription and domain (the
// Agent proves the account of a site with its own PHP service from them), and
// the Agent's identity refusal is its own answer: the administrator acts,
// nothing was changed, and only an administrator's answer carries the
// Agent's line.
func TestAPoolRequestCarriesTheSitesIdentityAndItsRefusalHasItsWords(t *testing.T) {
	panel, domainID, siteID, _ := perSitePHPFixture(t)
	var subscriptionID int
	if err := panel.db.GetDB().QueryRow(`SELECT subscription_id FROM domains WHERE id = ?`, domainID).Scan(&subscriptionID); err != nil {
		t.Fatal(err)
	}
	site, err := panel.loadSiteFileSite(context.Background(), domainID)
	if err != nil {
		t.Fatal(err)
	}
	request := panel.sitePoolRequest(context.Background(), site, transport.SitePoolOperationSave)
	if request.SiteID != siteID || request.DomainID != domainID || request.SubscriptionID != subscriptionID || subscriptionID < 1 {
		t.Fatalf("request identity %d/%d/%d, want %d/%d/%d", request.SiteID, request.SubscriptionID, request.DomainID, siteID, subscriptionID, domainID)
	}

	classification := classifyOtherSiteFileHeld(transport.SiteFileResult{
		Kind: transport.SiteFileKindPHPPool, Outcome: transport.SiteFileOutcomeRefused,
		Reason: transport.SiteFileReasonPerSitePHPIdentity, Detail: "the account shop_example_com does not belong to this site",
	}, "")
	if classification.Status != http.StatusConflict || classification.Code != errCodeSitePHPOwnService || classification.Reason != "identity" {
		t.Fatalf("classification %+v", classification)
	}
	if !strings.Contains(classification.Message, "nothing was changed") || !strings.Contains(classification.Message, "server administrator") {
		t.Fatalf("words %q", classification.Message)
	}
	if len(classification.AdminDetails) != 1 {
		t.Fatalf("the Agent's line must reach an administrator only: %+v", classification)
	}
}

// L-S3 and A-M6 (3): a domain's deletion is refused while an application of
// the site is being set up or removed, with words that say what runs, to
// wait and then delete again; nothing reaches the Agent.
func TestADeletionWaitsForTheSitesApplicationStep(t *testing.T) {
	panel, domainID, _, agent := perSitePHPFixture(t)
	installMu := appInstallMutex(domainID)
	installMu.Lock()
	writes := len(agent.ownWrites)
	recorder := httptest.NewRecorder()
	panel.handleDeleteDomain(recorder, perSiteRequestAs(http.MethodDelete, fmt.Sprintf("/api/v1/domains/%d", domainID), "", roleAdmin))
	installMu.Unlock()
	var refusal apiErrorBody
	if recorder.Code != http.StatusConflict || json.Unmarshal(recorder.Body.Bytes(), &refusal) != nil ||
		refusal.Code != errCodeDomainDeleteStepRunning || refusal.Vars["domain"] == "" || !strings.Contains(refusal.Error, "Nothing was deleted") {
		t.Fatalf("deletion during an application step: %d %s", recorder.Code, recorder.Body.String())
	}
	if len(agent.ownWrites) != writes {
		t.Fatal("the refused deletion reached the Agent")
	}
	var count int
	if err := panel.db.GetDB().QueryRow(`SELECT COUNT(*) FROM domains WHERE id = ?`, domainID).Scan(&count); err != nil || count != 1 {
		t.Fatalf("the domain is gone: %d %v", count, err)
	}
}

// L-S2 and L-M6: the success answer of a PHP version choice says what the
// site's own PHP service adds (a file kept as the owner changed it, its
// limits not confirmed, a service that stays stopped); nothing when there is
// nothing to add.
// L-M4: Apply of the same version is refused while the security emergency's
// lock holds the site's PHP version, with the emergency's own words, and
// nothing reaches the Agent; another version is the way on and is taken.
func TestAVersionChoiceSaysWhatTheSitesOwnServiceAddsAndApplyWaitsForTheLock(t *testing.T) {
	panel, domainID, siteID, agent := perSitePHPFixture(t)
	var version string
	if err := panel.db.GetDB().QueryRow(`SELECT php_version FROM sites WHERE id = ?`, siteID).Scan(&version); err != nil {
		t.Fatal(err)
	}
	other := "8.4"
	if version == other {
		other = "8.2"
	}
	choose := func(to string) *httptest.ResponseRecorder {
		recorder := httptest.NewRecorder()
		panel.handleDomainPHPSettings(recorder, perSiteRequestAs(http.MethodPost, fmt.Sprintf("/api/v1/domains/%d/php", domainID), `{"php_version":"`+to+`"}`, roleAdmin))
		return recorder
	}
	for _, c := range []struct {
		name, to, want string
		answer         func(*transport.SiteFileResult)
	}{
		{"applied again", version, "", nil},
		{"kept", version, sitePHPOwnNoteKept, func(f *transport.SiteFileResult) {
			f.Outcome, f.Reason = transport.SiteFileOutcomeUnchanged, transport.SiteFileReasonPerSitePHPKept
		}},
		{"limits not confirmed", version, sitePHPOwnNoteLimitsUnconfirmed, func(f *transport.SiteFileResult) {
			f.Outcome, f.Reason = transport.SiteFileOutcomeUnchanged, transport.SiteFileReasonPerSitePHPLimitsUnconfirmed
		}},
		// R3a third fix round (S3): a running service the web server could
		// not reach, restarted once by Apply.
		{"restarted", version, sitePHPOwnNoteRestarted, func(f *transport.SiteFileResult) {
			f.Outcome, f.Reason = transport.SiteFileOutcomeWritten, transport.SiteFileReasonPerSitePHPRestarted
		}},
		// R3a third fix round (S4): it runs with the owner's drop-in folder,
		// its limits not confirmed.
		{"drop-in", version, sitePHPOwnNoteDropIn, func(f *transport.SiteFileResult) {
			f.Outcome, f.Reason = transport.SiteFileOutcomeUnchanged, transport.SiteFileReasonPerSitePHPDropIn
		}},
		{"stays stopped", other, sitePHPOwnNoteStopped, func(f *transport.SiteFileResult) { f.ServiceActive = transport.SiteFileServiceActiveFalse }},
		{"back, running", version, "", nil},
	} {
		agent.ownAnswer = c.answer
		recorder := choose(c.to)
		var body map[string]string
		if recorder.Code != http.StatusOK || json.Unmarshal(recorder.Body.Bytes(), &body) != nil || body["own_service"] != c.want {
			t.Fatalf("%s: %d %s, want own_service %q", c.name, recorder.Code, recorder.Body.String(), c.want)
		}
	}
	agent.ownAnswer = nil

	if _, err := panel.db.GetDB().Exec(`INSERT INTO security_emergencies (id, component, version, reason, stage) VALUES ('emergency-php-lock-000002', 'php', ?, 'CVE-2026-0001', 'stopped')`, version); err != nil {
		t.Fatal(err)
	}
	writes := len(agent.ownWrites)
	recorder := choose(version)
	var refusal apiErrorBody
	if recorder.Code != http.StatusConflict || json.Unmarshal(recorder.Body.Bytes(), &refusal) != nil ||
		refusal.Code != errCodeEmergencyMaintenance || refusal.Reason != "own_php" || len(agent.ownWrites) != writes {
		t.Fatalf("Apply under the lock: %d %s (%d writes)", recorder.Code, recorder.Body.String(), len(agent.ownWrites)-writes)
	}
	if recorder := choose(other); recorder.Code != http.StatusOK {
		t.Fatalf("another version under the lock: %d %s", recorder.Code, recorder.Body.String())
	}
}
