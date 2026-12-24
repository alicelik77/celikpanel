package db

import (
	"database/sql"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

// Migration 91 (24 December 2026): which sites' programs may ask the virus
// scanner. One new table, empty for every site there is. A release before it
// refuses a ledger that carries it; going back is the pre-update snapshot
// restore (D-025).
const programVirusScanMigrationVersion = 91

// The return to the release before without its snapshot is refused, not
// guessed at.
func TestOlderReleaseRefusesALedgerWithTheProgramVirusScanEntry(t *testing.T) {
	database, err := openMigratedTestCopy(t)
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	embedded, err := loadEmbeddedMigrations()
	if err != nil {
		t.Fatal(err)
	}
	older := make([]embeddedMigration, 0, len(embedded))
	for _, migration := range embedded {
		if migration.version < programVirusScanMigrationVersion {
			older = append(older, migration)
		}
	}
	requireMigrationsFrom(t, embedded, older, programVirusScanMigrationVersion)
	err = database.verifyMigrationLedgerCoverage(t.Context(), older)
	if err == nil || !strings.Contains(err.Error(), "no matching embedded migration") {
		t.Fatalf("an older release accepted the newer ledger: %v", err)
	}
}

// The update from the release before, and the restore of a backup it made:
// every site stays as it was and starts switched off; the right goes with the
// site, so a later site can never find it.
func TestProgramVirusScanStartsOffAndGoesWithTheSite(t *testing.T) {
	embedded, err := loadEmbeddedMigrations()
	if err != nil {
		t.Fatal(err)
	}
	raw, err := sql.Open("sqlite", fmt.Sprintf("%s?_pragma=foreign_keys(1)", filepath.Join(t.TempDir(), "panel90.sqlite")))
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	raw.SetMaxOpenConns(1)
	var step *embeddedMigration
	for i := range embedded {
		if embedded[i].version == programVirusScanMigrationVersion {
			step = &embedded[i]
		} else if embedded[i].version < programVirusScanMigrationVersion {
			if _, err := raw.Exec(string(embedded[i].content)); err != nil {
				t.Fatalf("apply %s: %v", embedded[i].filename, err)
			}
		}
	}
	if step == nil || step.filename != "091_program_virus_scan.sql" {
		t.Fatal("migration 91 is not embedded under its name")
	}
	if _, err := raw.Exec(`
		INSERT INTO users (id, username, email, password_hash, role) VALUES (20, 'cust', 'cust@example.test', 'x', 'customer');
		INSERT INTO subscriptions (id, owner_id, name) VALUES (30, 20, 'one');
		INSERT INTO domains (id, subscription_id, name) VALUES (40, 30, 'shop.example.test');
		INSERT INTO sites (id, domain_id, document_root) VALUES (50, 40, '/srv/shop');`); err != nil {
		t.Fatal(err)
	}
	count := func() (n int) {
		if err := raw.QueryRow(`SELECT COUNT(*) FROM program_virus_scan`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if _, err := raw.Exec(string(step.content)); err != nil {
		t.Fatalf("apply migration 91: %v", err)
	}
	if n := count(); n != 0 {
		t.Fatalf("%d sites were switched on by the update", n)
	}
	if _, err := raw.Exec(`INSERT INTO program_virus_scan (site_id) VALUES (50)`); err != nil {
		t.Fatal(err)
	}
	if _, err := raw.Exec(`INSERT INTO program_virus_scan (site_id) VALUES (51)`); err == nil {
		t.Fatal("a site that does not exist was given the right")
	}
	if _, err := raw.Exec(`DELETE FROM domains WHERE id = 40`); err != nil {
		t.Fatal(err)
	}
	if n := count(); n != 0 {
		t.Fatal("the right outlived the site")
	}
}
