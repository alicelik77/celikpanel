package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/transport"
)

// R3a fix round (3 Dec 2026), first part.

// A-B1: a running site's own PHP service whose socket folder is not as the
// service made it is its own Problems now line for the administrator.
func TestASocketFolderThatIsNotAsTheServiceMadeItIsAProblemsLine(t *testing.T) {
	panel, _, siteID, _ := perSitePHPFixture(t)
	oldStart, oldCall, oldNeeds := startSitePHPServiceRead, sitePHPServicesCall, sitePHPServiceReadNeedsAgent
	t.Cleanup(func() {
		startSitePHPServiceRead, sitePHPServicesCall, sitePHPServiceReadNeedsAgent = oldStart, oldCall, oldNeeds
		sitePHPServiceProblemReading = sitePHPServiceReading{}
	})
	startSitePHPServiceRead, sitePHPServiceReadNeedsAgent = func(run func()) { run() }, false
	unit := strings.TrimSuffix(services.PerSitePHPUnit(siteID), ".service")
	read := func(state transport.SitePHPServiceState) []monitoringProblem {
		sitePHPServiceProblemReading = sitePHPServiceReading{}
		sitePHPServicesCall = func(context.Context, *Panel) (transport.SitePHPServicesResponse, error) {
			return transport.SitePHPServicesResponse{Services: []transport.SitePHPServiceState{state}}, nil
		}
		return panel.sitePHPServiceProblems(context.Background(), time.Now())
	}
	problems := read(transport.SitePHPServiceState{SiteID: siteID, Unit: unit, ActiveState: "active", UnitFileState: "enabled", SocketUnsafe: "holds 2 entries"})
	if len(problems) != 1 {
		t.Fatalf("problems %+v", problems)
	}
	p := problems[0]
	if p.Kind != "site_php_socket_unsafe" || p.Actor != "administrator" || p.Name != unit || p.Key != "site_php_socket:"+itoa(siteID) {
		t.Fatalf("line %+v", p)
	}
	if _, ok := problemKindOrder[p.Kind]; !ok {
		t.Fatal("the kind has no place in the list's order")
	}
	// R3a third fix round (S3, SF-2): the press is Apply, which restarts the
	// running service once; no sentence about the site's own files (the
	// published name is in root's folder).
	if en, tr := alertLine(pendingAlertMail{kind: p.Kind, subject: p.Subject, name: p.Name}); !strings.Contains(en, "press Apply beside its PHP version: CelikPanel restarts that service once") ||
		!strings.Contains(tr, "Uygula'ya basın: CelikPanel o hizmeti bir kez yeniden başlatır") ||
		strings.Contains(en, "own files") || strings.Contains(tr, "kendi dosyaları") || !strings.Contains(en, "goes away at the next reading") {
		t.Fatalf("alert words %q / %q", en, tr)
	}
	// An Agent without the field (""), or a running service whose folder is
	// as written: no line.
	if got := read(transport.SitePHPServiceState{SiteID: siteID, Unit: unit, ActiveState: "active", UnitFileState: "enabled"}); len(got) != 0 {
		t.Fatalf("a checked socket made a line: %+v", got)
	}
}

// L-M1: a verified refusal of the server is not "Try again".
func TestANewSiteRefusedByTheServerIsNotTryAgain(t *testing.T) {
	for code, reason := range map[string]string{
		"php_service_prepare":        sitePHPServiceRefused,
		"php_service_config_refused": sitePHPServiceRefused,
		"php_service_socket_unsafe":  sitePHPServiceRefused,
		"app_folder_not_owned":       sitePHPServiceRefused,
		"php_service_not_started":    sitePHPServiceFailed,
		"php_service_ping_failed":    sitePHPServiceFailed,
		"php_service_host_unknown":   sitePHPServiceFailed,
	} {
		failed, confirmed, _ := sitePHPServiceFailure(errors.Join(services.NewSitePHPServiceFailedError(code + ": why")))
		recorder := httptest.NewRecorder()
		writeSitePHPServiceFailed(recorder, &Caller{ID: 1, Role: roleCustomer}, "shop.example.com", "8.4", failed, confirmed)
		var body apiErrorBody
		if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		if body.Reason != reason || recorder.Code != http.StatusBadGateway {
			t.Fatalf("%s: reason %s, want %s", code, body.Reason, reason)
		}
		if reason == sitePHPServiceRefused && (strings.Contains(body.Error, "Try again.") || !strings.Contains(body.Error, "Trying again will not help")) {
			t.Fatalf("%s: %q", code, body.Error)
		}
		if len(body.Details) != 0 {
			t.Fatalf("%s: a customer got the Agent's line", code)
		}
	}
}
