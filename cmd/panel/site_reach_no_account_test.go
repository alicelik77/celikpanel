package main

import (
	"context"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// TestReachRecordsMarkDomainsWithNoAccount (17 December 2026, a real Ubuntu
// 26.04 machine: a domain kept with DNS only was named "not in the reach
// table" at every pass). A DNS-only domain and a domain whose deletion has
// begun are sent marked as having no account, so the Agent names neither
// when no account exists and still keeps any account it finds; a hosted
// site next to them is sent unmarked, with its port.
func TestReachRecordsMarkDomainsWithNoAccount(t *testing.T) {
	panel, _, _, userID := newServiceStateAtomicPanel(t)
	seedNodeSite(t, panel, userID, "site")
	for _, statement := range []string{
		`INSERT INTO domains (id, subscription_id, name, status) VALUES (9104, 9101, 'dnsonly.example', 'active')`,
		`INSERT INTO sites (id, domain_id, document_root, project_type, status) VALUES (9105, 9104, '', 'dnsonly', 'active')`,
		`INSERT INTO domains (id, subscription_id, name, status) VALUES (9106, 9101, 'leaving.example', 'pending')`,
		`INSERT INTO sites (id, domain_id, document_root, project_type, status) VALUES (9107, 9106, '/var/www/celikpanel/sites/leaving.example/public_html', 'php', 'active')`,
		`INSERT INTO domain_deletion_operations (domain_id, previous_status) VALUES (9106, 'active')`,
		`INSERT INTO domains (id, subscription_id, name, status) VALUES (9108, 9101, 'plain.example', 'active')`,
		`INSERT INTO sites (id, domain_id, document_root, project_type, status) VALUES (9109, 9108, '/var/www/celikpanel/sites/plain.example/public_html', 'php', 'active')`,
	} {
		if _, err := panel.db.GetDB().Exec(statement); err != nil {
			t.Fatal(err)
		}
	}
	req, err := panel.reachRecords(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	sites := map[string]transport.ReachSiteRecord{}
	for _, site := range req.Sites {
		sites[site.Domain] = site
	}
	if len(sites) != 4 {
		t.Fatalf("every site is sent: %+v", req.Sites)
	}
	for domain, want := range map[string]bool{"dnsonly.example": true, "leaving.example": true, "app.example": false, "plain.example": false} {
		if got := sites[domain].NoAccountExpected; got != want {
			t.Errorf("%s: no account expected %v, want %v", domain, got, want)
		}
	}
	if app := sites["app.example"]; app.DomainID != 9102 || app.SubscriptionID != 9101 || len(app.Ports) != 1 || app.Ports[0] != 3001 {
		t.Fatalf("the hosted site next to them keeps its port: %+v", app)
	}
	// The deletion given back (restoreDomainDeletionStart): the mark goes.
	if _, err := panel.db.GetDB().Exec(`DELETE FROM domain_deletion_operations WHERE domain_id = 9106`); err != nil {
		t.Fatal(err)
	}
	req, err = panel.reachRecords(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, site := range req.Sites {
		if site.Domain == "leaving.example" && site.NoAccountExpected {
			t.Fatal("a site whose deletion was given back is still marked")
		}
	}
}
