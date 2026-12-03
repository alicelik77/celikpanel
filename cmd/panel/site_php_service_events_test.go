package main

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"net/rpc"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/core"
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

// R3a part 6: the site's PHP page says that the site's PHP runs in a service
// of its own; the service's name (and so the commands that show it) goes to an
// administrator only; "not running" is shown when the last reading says so
// and a read at once confirms it, so a page read just after Apply started it
// again does not say it is stopped.
func TestThePHPPageNamesTheSitesOwnServiceToTheAdministratorOnly(t *testing.T) {
	panel, _, siteID, _ := perSitePHPFixture(t)
	oldStart, oldCall, oldNeeds := startSitePHPServiceRead, sitePHPServicesCall, sitePHPServiceReadNeedsAgent
	t.Cleanup(func() {
		startSitePHPServiceRead, sitePHPServicesCall, sitePHPServiceReadNeedsAgent = oldStart, oldCall, oldNeeds
		sitePHPServiceProblemReading = sitePHPServiceReading{}
	})
	startSitePHPServiceRead, sitePHPServiceReadNeedsAgent = func(run func()) { run() }, false
	// A reading an earlier test of the package left (tried within the last
	// minute, with other sites' states) would answer instead of this one.
	sitePHPServiceProblemReading = sitePHPServiceReading{}
	unit := strings.TrimSuffix(services.PerSitePHPUnit(siteID), ".service")
	active := "failed"
	calls := 0
	sitePHPServicesCall = func(context.Context, *Panel) (transport.SitePHPServicesResponse, error) {
		calls++
		return transport.SitePHPServicesResponse{Services: []transport.SitePHPServiceState{{SiteID: siteID, Unit: unit, ActiveState: active, UnitFileState: "enabled"}}}, nil
	}
	place, err := services.SitePHPPlaceOf(siteID, "8.2", services.PerSitePHPSocketPath(siteID))
	if err != nil {
		t.Fatal(err)
	}
	as := func(role string) *http.Request {
		r := httptest.NewRequest(http.MethodGet, "/api/v1/domains/1/php", nil)
		return r.WithContext(context.WithValue(r.Context(), callerKey, &Caller{ID: 1, Role: role, AccountType: core.AccountTypeAccount}))
	}
	admin := panel.withOwnService(as(roleAdmin), DomainPHPSettingsResponse{}, place, siteID)
	if !admin.OwnService || !admin.OwnServiceStopped || admin.OwnServiceUnit != unit {
		t.Fatalf("administrator's page %+v", admin)
	}
	customer := panel.withOwnService(as(roleCustomer), DomainPHPSettingsResponse{}, place, siteID)
	if !customer.OwnService || !customer.OwnServiceStopped || customer.OwnServiceUnit != "" {
		t.Fatalf("customer's page %+v: a customer never sees a unit name", customer)
	}
	active = "active" // Apply started it again; the last reading still says failed
	if page := panel.withOwnService(as(roleAdmin), DomainPHPSettingsResponse{}, place, siteID); page.OwnServiceStopped {
		t.Fatalf("the page says stopped after the service runs again (%d reads)", calls)
	}
	shared, _ := services.SitePHPPlaceOf(siteID, "8.2", "/run/php/php8.2-fpm-site1.sock")
	if page := panel.withOwnService(as(roleAdmin), DomainPHPSettingsResponse{}, shared, siteID); page.OwnService || page.OwnServiceUnit != "" {
		t.Fatalf("a shared-form site's page %+v", page)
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
	if en, tr := alertLine(pendingAlertMail{kind: p.Kind, subject: p.Subject, name: p.Name}); !strings.Contains(en, "sudo journalctl -u "+unit) || !strings.Contains(tr, "sudo systemctl status "+unit) {
		t.Fatalf("alert words %q / %q", en, tr)
	}
	if got := read(transport.SitePHPServiceState{SiteID: siteID, Unit: unit, ActiveState: "inactive", UnitFileState: "enabled"}); len(got) != 1 {
		t.Fatalf("an enabled service that does not run: %+v", got)
	}
	for _, quiet := range []transport.SitePHPServiceState{
		{SiteID: siteID, Unit: unit, ActiveState: "active", UnitFileState: "enabled"},
		{SiteID: siteID, Unit: unit, ActiveState: "activating", UnitFileState: "enabled"},
	} {
		if got := read(quiet); len(got) != 0 {
			t.Fatalf("%+v made a line: %+v", quiet, got)
		}
	}
	// R3a fix round (L-S1): stopped and disabled outside the emergency's lock
	// is a line too (Apply starts and enables it); under the lock of the
	// site's PHP version it is not (the emergency's screen says so), and the
	// site's PHP page does not call it stopped either.
	stoppedDisabled := transport.SitePHPServiceState{SiteID: siteID, Unit: unit, ActiveState: "inactive", UnitFileState: "disabled"}
	if got := read(stoppedDisabled); len(got) != 1 || got[0].Reason != "disabled" {
		t.Fatalf("a stopped and disabled service outside the lock: %+v", got)
	}
	var version string
	if err := panel.db.GetDB().QueryRow(`SELECT php_version FROM sites WHERE id = ?`, siteID).Scan(&version); err != nil {
		t.Fatal(err)
	}
	if _, err := panel.db.GetDB().Exec(`INSERT INTO security_emergencies (id, component, version, reason, stage) VALUES ('emergency-php-lock-000001', 'php', ?, 'CVE-2026-0001', 'stopped')`, version); err != nil {
		t.Fatal(err)
	}
	if got := read(stoppedDisabled); len(got) != 0 {
		t.Fatalf("a service under the emergency's lock made a line: %+v", got)
	}
	if panel.sitePHPOwnServiceStopped(context.Background(), siteID) {
		t.Fatal("the site's PHP page calls a service under the emergency's lock stopped")
	}
	if _, err := panel.db.GetDB().Exec(`DELETE FROM security_emergencies WHERE id = 'emergency-php-lock-000001'`); err != nil {
		t.Fatal(err)
	}
	// R3a fix round (L-S2): a running service with a file kept as the owner
	// changed it is an administrator's warning line.
	owner := transport.SitePHPServiceState{SiteID: siteID, Unit: unit, ActiveState: "active", UnitFileState: "enabled", OwnerFiles: []string{"/etc/celikpanel-php/1.conf"}}
	if got := read(owner); len(got) != 1 || got[0].Kind != "site_php_owner_file" || got[0].Severity != "warning" || got[0].Actor != "administrator" {
		t.Fatalf("a service run from the owner's file: %+v", got)
	} else if _, ok := problemKindOrder[got[0].Kind]; !ok {
		t.Fatal("the owner's file line has no place in the list's order")
	}
	// R3a third fix round (S4): the owner's drop-in folder beside the service
	// is its own line, which names that folder; the server owner acts. With
	// a changed file too, both lines.
	dropIn := "/etc/systemd/system/" + unit + ".service.d"
	owner.OwnerFiles = []string{dropIn}
	if got := read(owner); len(got) != 1 || got[0].Kind != "site_php_owner_file" || got[0].Name != unit+".service.d" || got[0].Actor != "server_owner" {
		t.Fatalf("a service with the owner's drop-in folder: %+v", got)
	} else if en, tr := alertLine(pendingAlertMail{kind: got[0].Kind, subject: got[0].Subject, name: got[0].Name}); !strings.Contains(en, unit+".service.d") ||
		!strings.Contains(en, "systemctl daemon-reload") || !strings.Contains(tr, unit+".service.d") || strings.Contains(en, "take CelikPanel's text") {
		t.Fatalf("the drop-in alert words %q / %q", en, tr)
	}
	owner.OwnerFiles = []string{"/etc/celikpanel-php/1.conf", dropIn}
	if got := read(owner); len(got) != 2 || got[0].Name != unit || got[1].Name != unit+".service.d" {
		t.Fatalf("a changed file and a drop-in folder: %+v", got)
	}
	if _, err := panel.db.GetDB().Exec(`UPDATE sites SET php_fpm_socket = '/run/php/php8.2-fpm-site1.sock' WHERE id = ?`, siteID); err != nil {
		t.Fatal(err)
	}
	if got := read(transport.SitePHPServiceState{SiteID: siteID, Unit: unit, ActiveState: "failed", UnitFileState: "enabled"}); len(got) != 0 {
		t.Fatalf("a site in the shared form got the line: %+v", got)
	}
}

// R3a part 6: the "site down" line of a site whose own PHP service does not
// run names that cause and opens the site's PHP settings, instead of sending
// the administrator to the server's web server and shared PHP; another site's
// "down" line is left as it was.
func TestASiteDownBecauseItsOwnPHPStoppedSaysSo(t *testing.T) {
	general := monitoringProblemAction{Kind: "open", To: "/monitoring"}
	problems := []monitoringProblem{
		{Key: "site:a", Kind: "site_down", Subject: "a.example.test", Reason: "http_502", Action: general},
		{Key: "site:b", Kind: "site_down", Subject: "b.example.test", Reason: "http_502", Action: general},
		{Key: "site_php:1", Kind: "site_php_stopped", Subject: "a.example.test", Name: "celikphp-1"},
	}
	markSiteDownByOwnPHP(problems)
	if problems[0].Reason != "own_php_stopped" || problems[0].Action.To != "/domains/a.example.test?tab=php" {
		t.Fatalf("the down line of the site whose own PHP stopped: %+v", problems[0])
	}
	if problems[1].Reason != "http_502" || problems[1].Action != general {
		t.Fatalf("another site's down line changed: %+v", problems[1])
	}
	source, err := os.ReadFile("monitoring_problems.go")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(source), "markSiteDownByOwnPHP(") {
		t.Fatal("the Problems now list does not mark a site down by its own PHP")
	}
}
