package main

import (
	"net/http"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// R3a third fix round (3 Dec 2026), the Panel's half.

// M6: an Apply whose service's socket step refused (the Agent read the step's
// own exit status) is answered as refused, with words of its own: the
// administrator acts, pressing again does not help, then apply again; only an
// administrator's answer carries the Agent's line, and the customer's words
// name no path, unit or command. Before this round it was the generic
// "PHP-FPM did not accept CelikPanel's pool text" answer (SITE_CONFIG_SERVICE_REFUSED),
// which is not what happened. Any other failure keeps that answer.
func TestAnApplyTheSocketStepRefusedHasItsOwnAnswer(t *testing.T) {
	line := "the root step that publishes the socket of celikphp-12 refused it (exit status 3): ...; journalctl -u celikphp-12 names what it found"
	classification := classifyOtherSiteFileHeld(transport.SiteFileResult{
		Kind: transport.SiteFileKindPHPPool, Outcome: transport.SiteFileOutcomeFailed,
		Reason: sitePHPServiceSocketUnsafeReason, Detail: line,
	}, "")
	if classification.Status != http.StatusBadGateway || classification.Code != errCodeSitePHPOwnService || classification.Reason != "socket_refused" {
		t.Fatalf("classification %+v", classification)
	}
	words := classification.Message
	if !strings.Contains(words, "server administrator") || !strings.Contains(words, "does not help") || !strings.Contains(words, "apply the site's PHP version again") {
		t.Fatalf("words %q", words)
	}
	for _, never := range []string{"/", "celikphp", "systemctl", "journalctl", ".service"} {
		if strings.Contains(words, never) {
			t.Fatalf("the customer's words name %q: %q", never, words)
		}
	}
	if len(classification.AdminDetails) != 1 || !strings.Contains(classification.AdminDetails[0], "exit status 3") {
		t.Fatalf("the Agent's line must reach an administrator: %+v", classification)
	}

	// Another failure of the same file keeps the service-refused answer.
	other := classifyOtherSiteFileHeld(transport.SiteFileResult{
		Kind: transport.SiteFileKindPHPPool, Outcome: transport.SiteFileOutcomeFailed,
		Reason: "php_service_not_started", Detail: "systemctl start celikphp-12.service: Job failed",
	}, "")
	if other.Code != errCodeSiteConfigServiceRefused {
		t.Fatalf("another failure: %+v", other)
	}
	// At a site's creation the same code is a verified refusal ("refused").
	if !sitePHPServiceRefusedCodes[sitePHPServiceSocketUnsafeReason] {
		t.Fatal("the creation does not treat the socket step's refusal as refused")
	}
}

// M1: the emergency's refusal of Apply (the server's own words, used while the
// screens' part is not loaded) names both presses: another version, then Apply.
func TestTheEmergencysRefusalOfApplyNamesBothPresses(t *testing.T) {
	if !strings.Contains(sitePHPUnderEmergencyMessage, "Choose another PHP version for the site, then press Apply;") {
		t.Fatalf("words %q", sitePHPUnderEmergencyMessage)
	}
}
