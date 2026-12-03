package main

import (
	"testing"

	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/transport"
)

// R3a second fix round (3 Dec 2026), M-3: every catalogue and WordPress
// request carries the Panel's record of the site's PHP form, read from the
// site's recorded socket alone: "per_site" only for this site's own service's
// socket, "" for the shared form and for a record that cannot be read as
// either (the Agent then decides from the server alone, as before).
func TestThePanelSendsItsRecordOfTheSitesFormWithEveryToolRequest(t *testing.T) {
	own := services.PerSitePHPSocketPath(12)
	for socket, want := range map[string]string{
		own:                               transport.SitePHPFormPerSite,
		"/run/php/php8.3-fpm-site12.sock": "",
		services.PerSitePHPSocketPath(13): "", // another site's service
		"/run/celikphp/012/php.sock":      "",
		"":                                "",
	} {
		if got := sitePHPRecordWireForm(12, socket); got != want {
			t.Errorf("%q: %q, want %q", socket, got, want)
		}
	}
	target := appInstallTarget{DomainID: 7, SiteID: 12, SubscriptionID: 3, Domain: "shop.example.com"}
	if got := appSiteIdentity(target, 7, appSiteFacts{phpVersion: "8.3", phpForm: transport.SitePHPFormPerSite}); got.PHPForm != transport.SitePHPFormPerSite || got.PHPVersion != "8.3" {
		t.Fatalf("catalogue identity %+v", got)
	}
	wordpress := wordpressSiteTarget{appInstallTarget: target, DomainID: 7, PHPVersion: "8.3", PHPForm: transport.SitePHPFormPerSite}
	if got := wordpress.site(); got.PHPForm != transport.SitePHPFormPerSite {
		t.Fatalf("WordPress identity %+v", got)
	}
}
