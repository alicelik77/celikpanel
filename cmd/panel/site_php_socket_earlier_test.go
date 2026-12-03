package main

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/transport"
)

// R3a second fix round (N-B1): a site's own PHP service whose configuration
// an earlier build of this release wrote (listening at the published path) is
// an administrator's warning line whose press is Apply; an Agent without the
// field sends false and makes no line.
func TestAConfigurationFromAnEarlierBuildIsAnApplyLine(t *testing.T) {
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
	problems := read(transport.SitePHPServiceState{SiteID: siteID, Unit: unit, ActiveState: "active", UnitFileState: "enabled", ListensEarlier: true})
	if len(problems) != 1 {
		t.Fatalf("problems %+v", problems)
	}
	p := problems[0]
	if p.Kind != "site_php_socket_earlier" || p.Severity != "warning" || p.Actor != "administrator" || p.Name != unit ||
		!strings.HasSuffix(p.Action.To, "?tab=php") {
		t.Fatalf("line %+v", p)
	}
	if _, ok := problemKindOrder[p.Kind]; !ok {
		t.Fatal("the kind has no place in the list's order")
	}
	if en, tr := alertLine(pendingAlertMail{kind: p.Kind, subject: p.Subject, name: p.Name}); !strings.Contains(en, "press Apply") || !strings.Contains(tr, "Uygula") {
		t.Fatalf("alert words %q / %q", en, tr)
	}
	if got := read(transport.SitePHPServiceState{SiteID: siteID, Unit: unit, ActiveState: "active", UnitFileState: "enabled"}); len(got) != 0 {
		t.Fatalf("an Agent without the field made a line: %+v", got)
	}
}
