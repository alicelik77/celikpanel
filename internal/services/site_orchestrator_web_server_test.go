package services

import (
	"context"
	"testing"

	"github.com/alicelik/celikpanel/internal/core"
)

// D-055 slice A0: a new site records the web server that writes it, from the
// seat's one answer (always nginx today, what the column's default gave), and
// a value CelikPanel does not write sites for is never recorded.
func TestNewSiteRecordsItsWebServer(t *testing.T) {
	orchestrator, database, subscriptionID := newSiteOrchestratorFixture(t, &SiteOrchestratorTestAgent{})
	ctx := context.Background()
	result, err := database.GetDB().Exec(
		"INSERT INTO domains (subscription_id, name) VALUES (?, 'record.example.test')", subscriptionID)
	if err != nil {
		t.Fatal(err)
	}
	domainID, err := result.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}

	siteID, err := orchestrator.createSiteRecord(ctx, &core.Site{DomainID: int(domainID), ProjectType: "php", Status: "active"})
	if err != nil {
		t.Fatal(err)
	}
	var webServer string
	if err := database.GetDB().QueryRow("SELECT web_server FROM sites WHERE id = ?", siteID).Scan(&webServer); err != nil {
		t.Fatal(err)
	}
	if webServer != "nginx" {
		t.Fatalf("web_server = %q, want nginx", webServer)
	}

	if _, err := orchestrator.createSiteRecord(ctx, &core.Site{DomainID: int(domainID), WebServer: "apache", Status: "active"}); err == nil {
		t.Fatal("a site on a web server CelikPanel does not write sites for must not be recorded")
	}
	var count int
	if err := database.GetDB().QueryRow("SELECT COUNT(*) FROM sites WHERE domain_id = ?", domainID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("sites of the domain = %d, want 1", count)
	}
}
