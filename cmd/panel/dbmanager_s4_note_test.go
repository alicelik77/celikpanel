package main

import (
	"context"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/core"
)

// Slice S4, decision 2 (design G.5): while a PHP database tool is installed,
// the administrator's Databases card names it and leads to its existing
// removal in Components. Test values only.

func TestS4PHPToolsNoteNamesOnlyTheInstalledToolsAndOnlyWithTheTool(t *testing.T) {
	both := dbmPHPToolsNote(true, true)
	if both == nil || both["en"] != "phpMyAdmin and phpPgAdmin are still installed on this server. CelikDBManager replaces them; remove them in Components when you no longer use them." ||
		both["tr"] != "phpMyAdmin ve phpPgAdmin bu sunucuda hâlâ kurulu. CelikDBManager onların yerini alır; artık kullanmadığınızda Bileşenler'den kaldırın." {
		t.Fatalf("both: %+v", both)
	}
	for _, c := range []struct {
		my, pg     bool
		name, gone string
	}{{true, false, "phpMyAdmin", "phpPgAdmin"}, {false, true, "phpPgAdmin", "phpMyAdmin"}} {
		note := dbmPHPToolsNote(c.my, c.pg)
		if note == nil || !strings.HasPrefix(note["en"], c.name+" is still installed") || !strings.HasPrefix(note["tr"], c.name+" bu sunucuda") ||
			strings.Contains(note["en"]+note["tr"], c.gone) || !strings.Contains(note["en"], "Components") || !strings.Contains(note["tr"], "Bileşenler") {
			t.Fatalf("%s: %+v", c.name, note)
		}
	}
	if dbmPHPToolsNote(false, false) != nil {
		t.Fatal("a note without a PHP tool")
	}

	f := newDBMFixture(t)
	swapS3(t, true, map[string]bool{"mariadb": true}, dbToolsFirewallOff)
	dbmSetListener(f.panel, dbmListenerListening, "", "")
	yes, no := true, false
	services := f.panel.dbmDecorateServices(context.Background(), []ManagedServiceResponse{
		{ID: "phpmyadmin", IsInstalled: &yes}, {ID: "phppgadmin", IsInstalled: &no}, {ID: core.DBManagerServiceID, IsInstalled: &no}})
	if services[2].DBManager == nil || services[2].DBManager.PHPToolsNote == nil || !strings.HasPrefix(services[2].DBManager.PHPToolsNote["en"], "phpMyAdmin is still installed") {
		t.Fatalf("the card's note with phpMyAdmin installed: %+v", services[2].DBManager)
	}
	if services[0].DBManager != nil || services[1].DBManager != nil {
		t.Fatal("the note is on another entry")
	}
	services = f.panel.dbmDecorateServices(context.Background(), []ManagedServiceResponse{
		{ID: "phpmyadmin", IsInstalled: &no}, {ID: core.DBManagerServiceID, IsInstalled: &yes}})
	if services[1].DBManager.PHPToolsNote != nil {
		t.Fatal("a note while no PHP tool is installed")
	}
	// In a build without the tool, nothing replaces them: no note.
	swapS3(t, false, map[string]bool{"mariadb": true}, dbToolsFirewallOff)
	services = f.panel.dbmDecorateServices(context.Background(), []ManagedServiceResponse{
		{ID: "phppgadmin", IsInstalled: &yes}, {ID: core.DBManagerServiceID, IsInstalled: &no}})
	if services[1].DBManager.PHPToolsNote != nil {
		t.Fatal("a note in a build without the tool")
	}
}

// The note's only reader is the administrator: it travels on the Components
// list's entry, a route only the administrator reaches (the route matrix,
// TestRouteRoleMatrixCoversTheRealRouteTable), and the Databases page loads the card for the
// administrator alone (web/tests/dbmanager-offer-s3.test.mjs).
func TestS4PHPToolsNoteTravelsOnlyOnTheAdministratorsRoute(t *testing.T) {
	if routeRoleMatrix["/api/v1/managed-services"] != gateAdmin {
		t.Fatal("the Components list is not the administrator's alone")
	}
	source := readPanelSource(t, "dbmanager_card.go")
	if strings.Count(source, "dbmPHPToolsNote(") != 2 {
		t.Fatal("the note is built somewhere else than the Components entry")
	}
}
