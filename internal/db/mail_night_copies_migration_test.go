package db

import (
	"database/sql"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Migration 87 (23 December 2026): the nightly copies of mailboxes. Two new
// tables and one row; no old table or row changes. No secret and no mailbox
// address is stored.
const mailNightCopiesMigrationVersion = 87

func TestOlderReleaseRefusesALedgerWithTheMailNightEntry(t *testing.T) {
	database, err := openMigratedTestCopy(t)
	if err != nil {
		t.Fatal(err)
	}
	embedded, err := loadEmbeddedMigrations()
	if err != nil {
		t.Fatal(err)
	}
	older := make([]embeddedMigration, 0, len(embedded))
	for _, migration := range embedded {
		if migration.version < mailNightCopiesMigrationVersion {
			older = append(older, migration)
		}
	}
	requireMigrationsFrom(t, embedded, older, mailNightCopiesMigrationVersion)
	err = database.verifyMigrationLedgerCoverage(t.Context(), older)
	database.Close()
	if err == nil || !strings.Contains(err.Error(), "no matching embedded migration") {
		t.Fatalf("an older release accepted the newer ledger: %v", err)
	}
}

func TestMigration87AddsTheMailNightTablesAndChangesNothingElse(t *testing.T) {
	embedded, err := loadEmbeddedMigrations()
	if err != nil {
		t.Fatal(err)
	}
	raw, err := sql.Open("sqlite", fmt.Sprintf("%s?_pragma=foreign_keys(1)", filepath.Join(t.TempDir(), "panel86.sqlite")))
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	raw.SetMaxOpenConns(1)
	var migration87 *embeddedMigration
	for i := range embedded {
		if embedded[i].version == mailNightCopiesMigrationVersion {
			migration87 = &embedded[i]
		} else if embedded[i].version < mailNightCopiesMigrationVersion {
			if _, err := raw.Exec(string(embedded[i].content)); err != nil {
				t.Fatalf("apply %s: %v", embedded[i].filename, err)
			}
		}
	}
	if migration87 == nil || migration87.filename != "087_mail_night_copies.sql" {
		t.Fatal("migration 87 is not embedded under its name")
	}
	schemaOf := func() map[string]string {
		rows, err := raw.Query(`SELECT name, COALESCE(sql, '') FROM sqlite_schema WHERE name NOT LIKE 'sqlite_%'`)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		out := map[string]string{}
		for rows.Next() {
			var name, text string
			if err := rows.Scan(&name, &text); err != nil {
				t.Fatal(err)
			}
			out[name] = text
		}
		return out
	}
	before := schemaOf()
	if _, err := raw.Exec(string(migration87.content)); err != nil {
		t.Fatalf("apply migration 87: %v", err)
	}
	after := schemaOf()
	added := []string{}
	for name, text := range after {
		if old, ok := before[name]; !ok {
			added = append(added, name)
		} else if old != text {
			t.Fatalf("%s changed", name)
		}
		for _, column := range []string{"password", "secret", "token", "address"} {
			if _, ok := before[name]; !ok && strings.Contains(strings.ToLower(text), column) {
				t.Fatalf("%s has a %q column", name, column)
			}
		}
	}
	slices.Sort(added)
	if !slices.Equal(added, []string{"idx_mail_night_copies_domain", "mail_night_copies", "mail_night_settings"}) || len(before)+3 != len(after) {
		t.Fatalf("added %v", added)
	}
	var nights int
	var state string
	if err := raw.QueryRow(`SELECT nights, state FROM mail_night_settings`).Scan(&nights, &state); err != nil || nights != 14 || state != "idle" {
		t.Fatalf("the first row: %d %s %v; want 14 nights and idle", nights, state, err)
	}
	for _, bad := range []string{
		`INSERT INTO mail_night_settings (id) VALUES (2)`,
		`UPDATE mail_night_settings SET nights = 2`,
		`UPDATE mail_night_settings SET nights = 61`,
		`UPDATE mail_night_settings SET state = 'paused'`,
		`INSERT INTO mail_night_copies (account_id, domain_id) VALUES (0, 1)`,
		`INSERT INTO mail_night_copies (account_id, domain_id, bytes) VALUES (1, 1, -2)`,
	} {
		if _, err := raw.Exec(bad); err == nil {
			t.Fatalf("accepted: %s", bad)
		}
	}
}
