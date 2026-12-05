package db

import (
	"database/sql"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

// Migration 82 (D-049, 5 December 2026): an uploaded program that compiles
// code while it runs can be allowed per program. Additive only: the column
// runtime_apps.jit (default 0, 0 or 1) and the permission program_jit added
// once to every explicit rights set that holds program_apps; Unlimited sets
// and sets without uploaded programs are not touched. A
// release before it refuses a ledger that carries it, and going back is the
// pre-update snapshot restore (D-025).
const runtimeAppJITMigrationVersion = 82

func TestOlderReleaseRefusesALedgerWithTheRuntimeAppJITEntry(t *testing.T) {
	database, err := NewSQLiteDB(filepath.Join(t.TempDir(), "panel.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	embedded, err := loadEmbeddedMigrations()
	if err != nil {
		t.Fatal(err)
	}
	older := make([]embeddedMigration, 0, len(embedded))
	for _, migration := range embedded {
		if migration.version < runtimeAppJITMigrationVersion {
			older = append(older, migration)
		}
	}
	requireMigrationsFrom(t, embedded, older, runtimeAppJITMigrationVersion)
	err = database.verifyMigrationLedgerCoverage(t.Context(), older)
	database.Close()
	if err == nil || !strings.Contains(err.Error(), "no matching embedded migration") {
		t.Fatalf("an older release accepted the newer ledger: %v", err)
	}
}

// A schema-81 database with explicit and Unlimited rights sets (one explicit
// set already naming the permission) upgrades: every explicit set that holds
// program_apps names program_jit exactly once, an explicit set without
// program_apps and the Unlimited sets gain nothing, no other item changes,
// and the new column defaults to 0 and holds only 0 or 1. Running the
// inserts again adds nothing.
func TestSchema81DatabaseUpgradesWithTheJITColumnAndThePermission(t *testing.T) {
	embedded, err := loadEmbeddedMigrations()
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "panel81.sqlite")
	raw, err := sql.Open("sqlite", fmt.Sprintf("%s?_pragma=foreign_keys(1)", path))
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	raw.SetMaxOpenConns(1)
	if _, err := raw.Exec(createSchemaMigrationsSQL); err != nil {
		t.Fatal(err)
	}
	var jitMigration embeddedMigration
	for _, migration := range embedded {
		if migration.version == runtimeAppJITMigrationVersion {
			jitMigration = migration
		}
		if migration.version >= runtimeAppJITMigrationVersion {
			continue
		}
		if _, err := raw.Exec(string(migration.content)); err != nil {
			t.Fatalf("apply %s: %v", migration.filename, err)
		}
		if _, err := raw.Exec(`INSERT INTO schema_migrations (version, filename, sha256) VALUES (?, ?, ?)`,
			migration.version, migration.filename, migration.sha256); err != nil {
			t.Fatal(err)
		}
	}
	if jitMigration.version != runtimeAppJITMigrationVersion {
		t.Fatal("migration 082 is not embedded")
	}
	if _, err := raw.Exec(`
		INSERT INTO rights_sets (id, owner_kind, owner_id, all_permissions, all_software) VALUES
			(9001, 'plan', 9001, 0, 0), (9002, 'plan', 9002, 1, 1), (9003, 'subscription', 9003, 0, 1),
			(9004, 'reseller', 9004, 1, 0), (9005, 'reseller_plan', 9005, 0, 0), (9006, 'subscription', 9006, 0, 0),
			(9007, 'plan', 9007, 0, 0);
		INSERT INTO rights_set_items (set_id, item) VALUES
			(9001, 'permission:program_apps'), (9003, 'permission:program_apps'), (9003, 'permission:program_jit'),
			(9005, 'offering:runtime:program'), (9005, 'permission:python_apps'), (9006, 'permission:program_apps'),
			(9007, 'permission:program_jit')`); err != nil {
		t.Fatal(err)
	}
	items := func() map[string]int {
		rows, err := raw.Query(`SELECT set_id, item FROM rights_set_items`)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		out := map[string]int{}
		for rows.Next() {
			var id int
			var item string
			if err := rows.Scan(&id, &item); err != nil {
				t.Fatal(err)
			}
			out[fmt.Sprintf("%d %s", id, item)]++
		}
		return out
	}
	before := items()
	if _, err := raw.Exec(string(jitMigration.content)); err != nil {
		t.Fatalf("apply 082: %v", err)
	}
	after := items()
	// Every explicit set that holds program_apps names it once (9007 named
	// it before, without program_apps, and keeps its one item).
	for _, id := range []int{9001, 9003, 9006, 9007} {
		if after[fmt.Sprintf("%d permission:program_jit", id)] != 1 {
			t.Fatalf("explicit set %d does not name program_jit once: %v", id, after)
		}
	}
	// Fix round 2: an explicit set that leaves uploaded programs out gets
	// nothing (9005 holds the offering and Python apps, not program_apps),
	// nor do the Unlimited sets.
	for _, id := range []int{9002, 9004, 9005} {
		if after[fmt.Sprintf("%d permission:program_jit", id)] != 0 {
			t.Fatalf("set %d without program_apps, or Unlimited, was given the item: %v", id, after)
		}
	}
	for key, n := range before {
		if after[key] != n {
			t.Fatalf("an existing item changed: %s", key)
		}
	}
	for key := range after {
		if before[key] == 0 && !strings.HasSuffix(key, " permission:program_jit") {
			t.Fatalf("082 added something else: %s", key)
		}
	}
	// The inserts again: nothing more (the column's ALTER is not repeatable
	// by design; the ledger applies a migration once).
	for _, statement := range strings.Split(string(jitMigration.content), ";") {
		if strings.Contains(statement, "INSERT OR IGNORE INTO rights_set_items") {
			if _, err := raw.Exec(statement); err != nil {
				t.Fatal(err)
			}
		}
	}
	again := items()
	if len(again) != len(after) {
		t.Fatalf("running the inserts again changed the items: %d -> %d", len(after), len(again))
	}
	for key, n := range after {
		if again[key] != n {
			t.Fatalf("running the inserts again changed %s", key)
		}
	}
	// The column: NOT NULL, default 0, CHECK 0 or 1.
	var notNull int
	var dflt sql.NullString
	found := false
	cols, err := raw.Query(`SELECT "notnull", dflt_value FROM pragma_table_info('runtime_apps') WHERE name = 'jit'`)
	if err != nil {
		t.Fatal(err)
	}
	for cols.Next() {
		found = true
		_ = cols.Scan(&notNull, &dflt)
	}
	cols.Close()
	if !found || notNull != 1 || dflt.String != "0" {
		t.Fatalf("the jit column: found=%v notnull=%d default=%q", found, notNull, dflt.String)
	}
	var sqlText string
	if err := raw.QueryRow(`SELECT sql FROM sqlite_master WHERE type = 'table' AND name = 'runtime_apps'`).Scan(&sqlText); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(sqlText, "jit INTEGER NOT NULL DEFAULT 0 CHECK (jit IN (0, 1))") {
		t.Fatalf("the jit column has no CHECK: %s", sqlText)
	}
}
