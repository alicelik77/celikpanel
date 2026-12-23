package db

import (
	"database/sql"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Migration 88 (23 December 2026): the remote copies of mailboxes. Four new
// tables and one row; no old table or row changes. No passphrase and no
// credential has a column.
const mailRemoteCopiesMigrationVersion = 88

func TestOlderReleaseRefusesALedgerWithTheMailRemoteEntry(t *testing.T) {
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
		if migration.version < mailRemoteCopiesMigrationVersion {
			older = append(older, migration)
		}
	}
	requireMigrationsFrom(t, embedded, older, mailRemoteCopiesMigrationVersion)
	err = database.verifyMigrationLedgerCoverage(t.Context(), older)
	database.Close()
	if err == nil || !strings.Contains(err.Error(), "no matching embedded migration") {
		t.Fatalf("an older release accepted the newer ledger: %v", err)
	}
}

func TestMigration88AddsTheMailRemoteTablesAndChangesNothingElse(t *testing.T) {
	embedded, err := loadEmbeddedMigrations()
	if err != nil {
		t.Fatal(err)
	}
	raw, err := sql.Open("sqlite", fmt.Sprintf("%s?_pragma=foreign_keys(1)", filepath.Join(t.TempDir(), "panel87.sqlite")))
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	raw.SetMaxOpenConns(1)
	var migration88 *embeddedMigration
	for i := range embedded {
		if embedded[i].version == mailRemoteCopiesMigrationVersion {
			migration88 = &embedded[i]
		} else if embedded[i].version < mailRemoteCopiesMigrationVersion {
			if _, err := raw.Exec(string(embedded[i].content)); err != nil {
				t.Fatalf("apply %s: %v", embedded[i].filename, err)
			}
		}
	}
	if migration88 == nil || migration88.filename != "088_mail_remote_copies.sql" {
		t.Fatal("migration 88 is not embedded under its name")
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
	if _, err := raw.Exec(string(migration88.content)); err != nil {
		t.Fatalf("apply migration 88: %v", err)
	}
	after := schemaOf()
	added := []string{}
	for name, text := range after {
		if old, ok := before[name]; ok {
			if old != text {
				t.Fatalf("%s changed", name)
			}
			continue
		}
		added = append(added, name)
		for _, column := range []string{"password", "passphrase", "secret", "token"} {
			if strings.Contains(strings.ToLower(text), column) {
				t.Fatalf("%s has a %q column", name, column)
			}
		}
	}
	slices.Sort(added)
	if !slices.Equal(added, []string{"idx_mail_remote_plans_all", "idx_mail_remote_plans_domain", "idx_mail_remote_stores_domain",
		"idx_mail_remote_stores_mailbox", "mail_remote_copies", "mail_remote_engine", "mail_remote_plans", "mail_remote_stores"}) || len(before)+8 != len(after) {
		t.Fatalf("added %v", added)
	}
	// Nothing is turned on and no program is wanted.
	var plans, engines int
	var wanted string
	if err := raw.QueryRow(`SELECT (SELECT COUNT(*) FROM mail_remote_plans), COUNT(*), MAX(wanted_at) FROM mail_remote_engine`).Scan(&plans, &engines, &wanted); err != nil ||
		plans != 0 || engines != 1 || wanted != "" {
		t.Fatalf("after the step: %d plans, %d engine rows, wanted %q, %v", plans, engines, wanted, err)
	}
	mustExec := func(query string) {
		t.Helper()
		if _, err := raw.Exec(query); err != nil {
			t.Fatalf("%s: %v", query, err)
		}
	}
	mustExec(`PRAGMA foreign_keys = OFF`)
	store := `INSERT INTO mail_remote_stores (destination_id, account_id, address, domain_id, domain, folder, created_at) VALUES (1, 5, 'info@a.test', 7, 'a.test', '%s', 'x')`
	mustExec(`INSERT INTO mail_remote_plans (destination_id, keep_daily, keep_weekly) VALUES (1, 7, 4)`)
	mustExec(fmt.Sprintf(store, "one"))
	for _, bad := range []string{
		`INSERT INTO mail_remote_engine (id) VALUES (2)`,
		`INSERT INTO mail_remote_plans (destination_id, keep_daily, keep_weekly) VALUES (2, 7, 4)`, // one for every domain
		`INSERT INTO mail_remote_plans (destination_id, domain_id, keep_daily, keep_weekly) VALUES (1, 7, 0, 0)`,
		`INSERT INTO mail_remote_plans (destination_id, domain_id, keep_daily, keep_weekly) VALUES (1, 7, 91, 0)`,
		fmt.Sprintf(store, "two"), // one store in use for one mailbox at one place
		`UPDATE mail_remote_stores SET identity = 'short'`,
		`INSERT INTO mail_remote_copies (store_id, copy_id, at) VALUES (1, 'short', 'x')`,
	} {
		if _, err := raw.Exec(bad); err == nil {
			t.Fatalf("accepted: %s", bad)
		}
	}
	mustExec(`UPDATE mail_remote_stores SET retired = 1`)
	mustExec(fmt.Sprintf(store, "two")) // a new one beside a retired one
}
