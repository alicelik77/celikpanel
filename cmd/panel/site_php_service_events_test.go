package main

import (
	"context"
	"net"
	"net/rpc"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/transport"
)

// R3a part 5 (2 Dec 2026), the Panel's side of the server's own events.

// perSiteCreateAgent answers a PHP site's creation as the Agent of this
// release does on a host that holds a site's own PHP service: the reply names
// /run/celikphp/<id>/php.sock (cmd/agent/site_rpc.go, createSitePHPForm).
type perSiteCreateAgent struct{ *nameRuleAgent }

func (a perSiteCreateAgent) CreateSite(req *transport.CreateSiteRequest, out *transport.CreateSiteResponse) error {
	if err := a.nameRuleAgent.CreateSite(req, out); err != nil || !out.Success {
		return err
	}
	if req.ProjectType == "php" {
		out.PHPSocket = services.PerSitePHPSocketPath(req.SiteID)
	}
	return nil
}

// A site created in the new form counts as a user of its PHP version, so the
// version's removal is refused while it is there (R3-0 counted a fixture
// record; this is a site made by the creation path).
func TestACreatedSiteWithItsOwnPHPServiceCountsAsAUserOfItsVersion(t *testing.T) {
	p, base := nameRuleFixture(t)
	server := rpc.NewServer()
	if err := server.RegisterName("Agent", perSiteCreateAgent{base}); err != nil {
		t.Fatal(err)
	}
	connector := func(ctx context.Context) (*rpc.Client, error) {
		a, b := net.Pipe()
		go server.ServeConn(a)
		return rpc.NewClient(b), nil
	}
	client, err := connector(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = client.Close() })
	p.agentClient = transport.NewReconnectingClientWithContextConnector(client, connector)
	p.orchestrator = services.NewSiteOrchestrator(p.db.GetDB(), p.agentClient)

	if _, err := p.orchestrator.CreateSite(context.Background(), &services.CreateSiteRequest{
		SubscriptionID: 2, Domain: "shop.example.test", ProjectType: "php", PHPVersion: "8.4",
	}); err != nil {
		t.Fatalf("create: %v", err)
	}
	var siteID int
	var socket string
	if err := p.db.GetDB().QueryRow(`SELECT s.id, s.php_fpm_socket FROM sites s JOIN domains d ON d.id = s.domain_id WHERE d.name = 'shop.example.test'`).Scan(&siteID, &socket); err != nil {
		t.Fatal(err)
	}
	if socket != services.PerSitePHPSocketPath(siteID) {
		t.Fatalf("the created site's record names %q", socket)
	}
	count, lines, err := runtimeVersionBlockers(context.Background(), p.db.GetDB(), "php-fpm", "8.4")
	if err != nil || count != 1 || len(lines) == 0 {
		t.Fatalf("users of 8.4: %d %v %v", count, lines, err)
	}
}

// A site's own PHP service that does not run is one Problems now line, for
// the administrator, with the site's PHP settings as the action; one the
// emergency or its owner stopped and disabled is not, nor a unit of a site
// whose record is in the shared form.
func TestASitesOwnPHPServiceThatDoesNotRunIsAProblemsLine(t *testing.T) {
	panel, _, siteID, _ := perSitePHPFixture(t)
	oldStart, oldCall, oldNeeds := startSitePHPServiceRead, sitePHPServicesCall, sitePHPServiceReadNeedsAgent
	t.Cleanup(func() {
		startSitePHPServiceRead, sitePHPServicesCall, sitePHPServiceReadNeedsAgent = oldStart, oldCall, oldNeeds
		sitePHPServiceProblemReading = sitePHPServiceReading{}
	})
	startSitePHPServiceRead, sitePHPServiceReadNeedsAgent = func(run func()) { run() }, false
	unit := strings.TrimSuffix(services.PerSitePHPUnit(siteID), ".service")
	read := func(states ...transport.SitePHPServiceState) []monitoringProblem {
		sitePHPServiceProblemReading = sitePHPServiceReading{}
		sitePHPServicesCall = func(context.Context, *Panel) (transport.SitePHPServicesResponse, error) {
			return transport.SitePHPServicesResponse{Services: states}, nil
		}
		return panel.sitePHPServiceProblems(context.Background(), time.Now())
	}

	problems := read(transport.SitePHPServiceState{SiteID: siteID, Unit: unit, ActiveState: "failed", UnitFileState: "enabled"},
		transport.SitePHPServiceState{SiteID: 9999, Unit: "celikphp-9999", ActiveState: "failed", UnitFileState: "enabled"})
	if len(problems) != 1 {
		t.Fatalf("problems %+v", problems)
	}
	p := problems[0]
	if p.Kind != "site_php_stopped" || p.Actor != "administrator" || p.Severity != "critical" || p.Name != unit || p.Reason != "failed" ||
		p.Action.Kind != "open" || !strings.HasSuffix(p.Action.To, "?tab=php") || p.Subject == "" {
		t.Fatalf("line %+v", p)
	}
	if _, ok := problemKindOrder[p.Kind]; !ok {
		t.Fatal("the kind has no place in the list's order")
	}
	if en, tr := alertLine(pendingAlertMail{kind: p.Kind, subject: p.Subject, name: p.Name}); !strings.Contains(en, "journalctl -u "+unit) || !strings.Contains(tr, "systemctl status "+unit) {
		t.Fatalf("alert words %q / %q", en, tr)
	}
	if got := read(transport.SitePHPServiceState{SiteID: siteID, Unit: unit, ActiveState: "inactive", UnitFileState: "enabled"}); len(got) != 1 {
		t.Fatalf("an enabled service that does not run: %+v", got)
	}
	for _, quiet := range []transport.SitePHPServiceState{
		{SiteID: siteID, Unit: unit, ActiveState: "active", UnitFileState: "enabled"},
		{SiteID: siteID, Unit: unit, ActiveState: "inactive", UnitFileState: "disabled"},
		{SiteID: siteID, Unit: unit, ActiveState: "activating", UnitFileState: "enabled"},
	} {
		if got := read(quiet); len(got) != 0 {
			t.Fatalf("%+v made a line: %+v", quiet, got)
		}
	}
	if _, err := panel.db.GetDB().Exec(`UPDATE sites SET php_fpm_socket = '/run/php/php8.2-fpm-site1.sock' WHERE id = ?`, siteID); err != nil {
		t.Fatal(err)
	}
	if got := read(transport.SitePHPServiceState{SiteID: siteID, Unit: unit, ActiveState: "failed", UnitFileState: "enabled"}); len(got) != 0 {
		t.Fatalf("a site in the shared form got the line: %+v", got)
	}
}
