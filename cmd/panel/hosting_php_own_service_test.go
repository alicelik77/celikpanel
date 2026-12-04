package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/hostingpath"
	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/transport"
)

// R3a (B, 2 Dec 2026): a site's type changed to PHP or away from it.

// A site with no PHP pool (Add Domain's static site) changed to PHP gets its
// own PHP service through the new PHP site's writer (the Agent's version
// choice of such a site: all of it written, started, proven), and nginx is
// given its socket; changed away from PHP, nginx stops sending PHP to it
// first and then the service is removed as a deletion removes it; changed to
// PHP again, it is written again.
func TestASiteChangedToPHPGetsItsOwnPHPServiceThroughTheSameWriter(t *testing.T) {
	panel, domainID := newDomainAliasFixture(t)
	staticSiteAsAddDomainCreatesIt(t, panel, domainID)
	agent := newPHPHostingTestAgent("8.2", "8.4")
	agent.ownPHP = "written"
	attachPHPHostingTestAgent(t, panel, agent)

	if _, err := panel.transitionHosting(context.Background(), domainID, hostingSettings{ProjectType: "php"}); err != nil {
		t.Fatalf("static -> php: %v", err)
	}
	state := hostingTestState(t, panel, domainID)
	own := services.PerSitePHPSocketPath(state.SiteID)
	if state.ProjectType != "php" || state.PHPVersion.String != "8.4" || state.PHPSocket.String != own {
		t.Fatalf("state = %#v, want php 8.4 on %s", state, own)
	}
	if len(agent.ownRequests) != 1 {
		t.Fatalf("own requests %#v", agent.ownRequests)
	}
	request := agent.ownRequests[0]
	if request.PHPForm != transport.SitePHPFormPerSite || request.Operation != transport.SitePoolOperationSwitch ||
		request.PHPVersion != "8.4" || request.NewPHPVersion != "8.4" || request.Username != services.SiteUsername(state.DomainName) {
		t.Fatalf("own request %#v: want the version choice of PHP 8.4 in the site's own form as the site's user", request)
	}
	if len(agent.poolRequests) != 0 || len(agent.vhostSockets) != 1 || agent.vhostSockets[0] != own {
		t.Fatalf("shared pools %#v, vhost sockets %#v", agent.poolRequests, agent.vhostSockets)
	}

	if _, err := panel.transitionHosting(context.Background(), domainID, hostingSettings{ProjectType: "static"}); err != nil {
		t.Fatalf("php -> static: %v", err)
	}
	state = hostingTestState(t, panel, domainID)
	if state.ProjectType != "static" || state.PHPSocket.String != "" || len(agent.ownRemoved) != 1 || agent.ownRemoved[0] != state.SiteID {
		t.Fatalf("after php -> static: %#v, removed %v", state, agent.ownRemoved)
	}
	assertHostingCalls(t, agent.hostingTestAgent, []hostingAgentCall{
		{Method: "own-php", ProjectType: transport.SitePoolOperationSwitch},
		{Method: "apply-vhost", ProjectType: "php"},
		{Method: "apply-vhost", ProjectType: "static"},
		{Method: "remove-own-php"},
	})
	assertOwnPHPRemovalNamesTheSite(t, panel, agent, domainID)

	if _, err := panel.transitionHosting(context.Background(), domainID, hostingSettings{ProjectType: "php"}); err != nil {
		t.Fatalf("static -> php again: %v", err)
	}
	if state = hostingTestState(t, panel, domainID); state.PHPSocket.String != own || len(agent.ownRequests) != 2 {
		t.Fatalf("again: %#v, %d own requests", state, len(agent.ownRequests))
	}
}

// A switch to PHP that nginx refuses is undone, and the site's own PHP
// service it wrote is removed after nginx no longer points at it.
func TestASwitchToPHPThatIsUndoneRemovesTheOwnPHPServiceItWrote(t *testing.T) {
	panel, domainID := newDomainAliasFixture(t)
	staticSiteAsAddDomainCreatesIt(t, panel, domainID)
	agent := newPHPHostingTestAgent("8.4")
	agent.ownPHP = "written"
	vhostCalls := 0
	agent.applyVhost = func(_ *transport.ApplyVhostRequest, resp *transport.ApplyVhostResponse) error {
		vhostCalls++
		if vhostCalls == 1 {
			resp.Error = "injected nginx validation failure"
		}
		return nil
	}
	attachPHPHostingTestAgent(t, panel, agent)

	_, err := panel.transitionHosting(context.Background(), domainID, hostingSettings{ProjectType: "php"})
	if !errors.Is(err, errHostingActivation) {
		t.Fatalf("transition error = %v", err)
	}
	if state := hostingTestState(t, panel, domainID); state.ProjectType != "static" || state.PHPSocket.String != "" {
		t.Fatalf("restored state = %#v", state)
	}
	assertHostingCalls(t, agent.hostingTestAgent, []hostingAgentCall{
		{Method: "own-php", ProjectType: transport.SitePoolOperationSwitch},
		{Method: "apply-vhost", ProjectType: "php"},
		{Method: "remove-app"},
		{Method: "apply-vhost", ProjectType: "static"},
		{Method: "remove-own-php"},
	})
	assertOwnPHPRemovalNamesTheSite(t, panel, agent, domainID)
}

// assertOwnPHPRemovalNamesTheSite: every removal of the site's own PHP service
// the Panel asked for names the site's account and its immutable home, as the
// site's deletion does (alpha.157 thirteenth fix round: the Agent leaves
// another site's unit at the number as it is). Without the change the
// request carried the number alone.
func assertOwnPHPRemovalNamesTheSite(t *testing.T, panel *Panel, agent *phpHostingTestAgent, domainID int) {
	t.Helper()
	state := hostingTestState(t, panel, domainID)
	subID, err := panel.domainSubscriptionID(context.Background(), domainID)
	if err != nil {
		t.Fatal(err)
	}
	home, err := hostingpath.SiteHome(subID, domainID)
	if err != nil {
		t.Fatal(err)
	}
	if len(agent.ownRemoveRequests) == 0 {
		t.Fatal("no removal was asked for")
	}
	for _, request := range agent.ownRemoveRequests {
		if request.SiteID != state.SiteID || request.Username != services.SiteUsername(state.DomainName) || request.Home != home || home == "" {
			t.Fatalf("removal request %+v, want site %d as %s in %s", request, state.SiteID, services.SiteUsername(state.DomainName), home)
		}
	}
}

// The writer's failure (it took back what it wrote) refuses the switch:
// nothing is changed and the shared form is not used instead.
func TestAFailedOwnPHPServiceRefusesTheSwitchToPHP(t *testing.T) {
	panel, domainID := newDomainAliasFixture(t)
	staticSiteAsAddDomainCreatesIt(t, panel, domainID)
	agent := newPHPHostingTestAgent("8.4")
	agent.ownPHP = transport.SiteFileOutcomeFailed
	attachPHPHostingTestAgent(t, panel, agent)

	_, err := panel.transitionHosting(context.Background(), domainID, hostingSettings{ProjectType: "php"})
	var held *siteFileHeldError
	if !errors.As(err, &held) || held.File.Outcome != transport.SiteFileOutcomeFailed {
		t.Fatalf("transition error = %v, want the service's typed refusal", err)
	}
	if state := hostingTestState(t, panel, domainID); state.ProjectType != "static" || state.PHPSocket.String != "" {
		t.Fatalf("state = %#v", state)
	}
	assertHostingCalls(t, agent.hostingTestAgent, []hostingAgentCall{{Method: "own-php", ProjectType: transport.SitePoolOperationSwitch}})
}

// A change away from PHP whose service cannot be removed is undone: the
// record and nginx are put back and the service is written and started again.
func TestAChangeAwayFromPHPIsUndoneWhenItsOwnServiceCannotBeRemoved(t *testing.T) {
	panel, domainID := newDomainAliasFixture(t)
	staticSiteAsAddDomainCreatesIt(t, panel, domainID)
	agent := newPHPHostingTestAgent("8.4")
	agent.ownPHP = "written"
	attachPHPHostingTestAgent(t, panel, agent)
	if _, err := panel.transitionHosting(context.Background(), domainID, hostingSettings{ProjectType: "php"}); err != nil {
		t.Fatal(err)
	}
	agent.removeFails = true
	_, err := panel.transitionHosting(context.Background(), domainID, hostingSettings{ProjectType: "static"})
	if !errors.Is(err, errHostingActivation) {
		t.Fatalf("transition error = %v", err)
	}
	state := hostingTestState(t, panel, domainID)
	if state.ProjectType != "php" || state.PHPSocket.String != services.PerSitePHPSocketPath(state.SiteID) {
		t.Fatalf("state = %#v, want php on its own service as before", state)
	}
	if n := len(agent.vhostSockets); n < 2 || agent.vhostSockets[n-1] != services.PerSitePHPSocketPath(state.SiteID) {
		t.Fatalf("vhost sockets %#v: nginx was not given the service again", agent.vhostSockets)
	}
	if len(agent.ownRequests) != 2 {
		t.Fatalf("the service was not written and started again: %d requests", len(agent.ownRequests))
	}
}

// A site whose record still names its shared pool (a PHP site of an earlier
// release changed to another type) keeps that pool when it becomes a PHP site
// again: an existing site is not moved into the new form here.
func TestASiteThatHadASharedPoolKeepsItWhenItBecomesAPHPSiteAgain(t *testing.T) {
	panel, domainID := newDomainAliasFixture(t)
	staticSiteAsAddDomainCreatesIt(t, panel, domainID)
	state := hostingTestState(t, panel, domainID)
	shared := services.PHPFPMSocketPath("8.4", "site"+fmtIntForHostingTest(state.SiteID))
	if _, err := panel.db.GetDB().Exec(`UPDATE sites SET php_version = '8.4', php_fpm_socket = ? WHERE domain_id = ?`, shared, domainID); err != nil {
		t.Fatal(err)
	}
	agent := newPHPHostingTestAgent("8.4")
	agent.ownPHP = "written"
	agent.poolExists, agent.poolState = true, transport.SiteFileManagedUnchanged
	attachPHPHostingTestAgent(t, panel, agent)
	if _, err := panel.transitionHosting(context.Background(), domainID, hostingSettings{ProjectType: "php"}); err != nil {
		t.Fatal(err)
	}
	if state = hostingTestState(t, panel, domainID); state.PHPSocket.String != shared || len(agent.ownRequests) != 0 {
		t.Fatalf("state %#v, own requests %d", state, len(agent.ownRequests))
	}
}

// Importers create their sites by the new site's creation (the Agent decides
// the form, as for any new PHP site: TestACreatedSiteWithItsOwnPHPServiceCountsAsAUserOfItsVersion),
// and no importer or restore path writes a site's PHP form or socket: a
// restored site keeps the form its record names (a restored Panel database
// naming a service that is not on the server finds the version choice's way
// out, and one that does not run is a Problems now line).
func TestImportersAndRestoresGiveASiteNoOtherPHPForm(t *testing.T) {
	importer, err := os.ReadFile("import_handlers.go")
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`p\.orchestrator\.CreateSite\(createCtx, &services\.CreateSiteRequest\{[^}]*ProjectType:\s+"php"`).Match(importer) {
		t.Fatal("the cPanel import no longer creates its site by the new site's creation")
	}
	writes := regexp.MustCompile(`php_fpm_socket|Agent\.ApplySitePool|Agent\.CreatePHPPool|Agent\.CreateSite"|PerSitePHP|SitePHPForm|celikphp`)
	var files []string
	for _, pattern := range []string{"*import*.go", "*cpmove*.go", "*restore*.go", "*backup*.go", "../agent/*import*.go", "../agent/*cpmove*.go", "../agent/*restore*.go", "../agent/backup*.go"} {
		matches, err := filepath.Glob(pattern)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, matches...)
	}
	checked := 0
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		body, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		checked++
		if found := writes.Find(body); found != nil {
			t.Errorf("%s names %q: an import or a restore must not give a site a PHP form of its own", name, found)
		}
	}
	if checked < 20 {
		t.Fatalf("only %d importer and restore files were read", checked)
	}
}
