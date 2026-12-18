package main

import (
	"context"
	"database/sql"
	"slices"
	"testing"

	"github.com/alicelik/celikpanel/internal/core"
	_ "modernc.org/sqlite"
)

// D-055 slice A0 (pin): the Agent writes an nginx file for every site,
// whatever its row records, so every site except DNS-only domains still
// blocks nginx's removal: one whose row says apache, one with no value and
// one with an empty value included. The slice that adds a second site writer
// changes this pin together with the guard.
//
// Agent her site için kaydı ne derse desin Nginx dosyası yazar; kaydı apache,
// boş ya da hiç olmayan siteler de Nginx'in kaldırılmasını engeller.

func newWebServerDependentsTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { db.Close() })
	// web_server as the panel's schema has it: nullable, defaulting to nginx.
	schema := `
	CREATE TABLE users (id INTEGER PRIMARY KEY, username TEXT);
	CREATE TABLE subscriptions (id INTEGER PRIMARY KEY, owner_id INTEGER);
	CREATE TABLE domains (id INTEGER PRIMARY KEY, subscription_id INTEGER, name TEXT);
	CREATE TABLE sites (id INTEGER PRIMARY KEY, domain_id INTEGER, project_type TEXT, web_server TEXT DEFAULT 'nginx');
	INSERT INTO users VALUES (1, 'ali');
	INSERT INTO subscriptions VALUES (10, 1);
	INSERT INTO domains VALUES
		(100, 10, 'default.example'),
		(101, 10, 'nginx.example'),
		(102, 10, 'null.example'),
		(103, 10, 'empty.example'),
		(104, 10, 'apache.example'),
		(105, 10, 'apachedns.example'),
		(106, 10, 'dnsonly.example');
	INSERT INTO sites (id, domain_id, project_type) VALUES (1, 100, 'php');
	INSERT INTO sites (id, domain_id, project_type, web_server) VALUES
		(2, 101, 'static', 'nginx'),
		(3, 102, NULL, NULL),
		(4, 103, 'node', ''),
		(5, 104, 'php', 'apache'),
		(6, 105, 'dnsonly', 'apache'),
		(7, 106, 'dnsonly', 'nginx');
	`
	if _, err := db.Exec(schema); err != nil {
		t.Fatalf("schema: %v", err)
	}
	return db
}

func TestNginxRemovalIsStillBlockedBySitesRecordedOnAnotherWebServer(t *testing.T) {
	db := newWebServerDependentsTestDB(t)
	ctx := context.Background()

	wantNginx := []string{"apache.example (ali)", "default.example (ali)", "empty.example (ali)", "nginx.example (ali)", "null.example (ali)"}
	count, lines, err := serviceDependents(ctx, db, "nginx")
	if err != nil {
		t.Fatal(err)
	}
	if count != len(wantNginx) || !slices.Equal(lines, wantNginx) {
		t.Errorf("nginx dependents = %d %v, want %v (nginx serves every site's file, whatever the row records)", count, lines, wantNginx)
	}

	// The removal plan counts the same sites.
	dependent, err := removalUsers(ctx, db, core.UseSites, "nginx", "", removalHostFacts{})
	if err != nil {
		t.Fatal(err)
	}
	names := []string{}
	for _, item := range dependent.Items {
		names = append(names, item.Name)
	}
	if dependent.Count != len(wantNginx) || !slices.Equal(names, wantNginx) {
		t.Errorf("removal plan sites = %d %v, want %v", dependent.Count, names, wantNginx)
	}

	// Apache's own guard is unchanged: only the site recorded on it.
	count, lines, err = serviceDependents(ctx, db, "apache")
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 || lines[0] != "apache.example (ali)" {
		t.Errorf("apache dependents = %d %v, want [apache.example (ali)]", count, lines)
	}
}
