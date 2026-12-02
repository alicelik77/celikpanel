package main

import (
	"context"
	"net/http"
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
