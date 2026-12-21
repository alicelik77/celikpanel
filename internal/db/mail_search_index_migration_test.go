package db

import (
	"database/sql"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

// Migration 86 (21 December 2026): search inside messages keeps the server's
// one row in mail_search_index. A new table and its one row only; no old
// table or row changes. No secret and no mailbox address is stored.
const mailSearchIndexMigrationVersion = 86

func TestOlderReleaseRefusesALedgerWithTheMailSearchIndexEntry(t *testing.T) {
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
		if migration.version < mailSearchIndexMigrationVersion {
			older = append(older, migration)
		}
	}
	requireMigrationsFrom(t, embedded, older, mailSearchIndexMigrationVersion)
	err = database.verifyMigrationLedgerCoverage(t.Context(), older)
	database.Close()
	if err == nil || !strings.Contains(err.Error(), "no matching embedded migration") {
		t.Fatalf("an older release accepted the newer ledger: %v", err)
	}
}

func TestMigration86AddsMailSearchIndexAndChangesNothingElse(t *testing.T) {
	embedded, err := loadEmbeddedMigrations()
	if err != nil {
		t.Fatal(err)
	}
	dsn := fmt.Sprintf("%s?_pragma=foreign_keys(1)", filepath.Join(t.TempDir(), "panel85.sqlite"))
	raw, err := sql.Open("sqlite", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	raw.SetMaxOpenConns(1)
	var migration86 *embeddedMigration
	for i := range embedded {
		if embedded[i].version == mailSearchIndexMigrationVersion {
			migration86 = &embedded[i]
			continue
		}
		if embedded[i].version > mailSearchIndexMigrationVersion {
			continue
		}
		if _, err := raw.Exec(string(embedded[i].content)); err != nil {
			t.Fatalf("apply %s: %v", embedded[i].filename, err)
		}
	}
	if migration86 == nil || migration86.filename != "086_mail_search_index.sql" {
		t.Fatal("migration 86 is not embedded under its name")
	}
	if _, err := raw.Exec(`
		INSERT INTO users (id, username, password_hash, email, role) VALUES (800, 'owner86', 'h', 'owner86@example.test', 'admin');
		INSERT INTO subscriptions (id, owner_id, name) VALUES (801, 800, 'sub86');
		INSERT INTO domains (id, subscription_id, name) VALUES (802, 801, 'mail86.example.test');
		INSERT INTO email_accounts (id, domain_id, address, password_hash, quota_mb) VALUES (803, 802, 'info@mail86.example.test', 'h', 1024);
	`); err != nil {
		t.Fatal(err)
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
	if _, err := raw.Exec(string(migration86.content)); err != nil {
		t.Fatalf("apply migration 86: %v", err)
	}
	after := schemaOf()
	for name, text := range before {
		if after[name] != text {
			t.Fatalf("%s changed", name)
		}
	}
	added := []string{}
	for name := range after {
		if _, ok := before[name]; !ok {
			added = append(added, name)
		}
	}
	if len(added) != 1 || added[0] != "mail_search_index" {
		t.Fatalf("added %v; want the one table", added)
	}
	for _, column := range []string{"password", "secret", "token", "address"} {
		if strings.Contains(strings.ToLower(after["mail_search_index"]), column) {
			t.Fatalf("mail_search_index has a %q column", column)
		}
	}
	var enabled, active, pass, cursor int
	var state, mode string
	if err := raw.QueryRow(`SELECT enabled, active, mode, state, pass, cursor FROM mail_search_index WHERE id = 1`).
		Scan(&enabled, &active, &mode, &state, &pass, &cursor); err != nil {
		t.Fatal(err)
	}
	if enabled != 0 || active != 0 || mode != "index" || state != "idle" || pass != 0 || cursor != 0 {
		t.Fatalf("the first row is %d %s %s %d %d; want off and idle", enabled, mode, state, pass, cursor)
	}
	if _, err := raw.Exec(`INSERT INTO mail_search_index (id) VALUES (2)`); err == nil {
		t.Fatal("a second row was accepted")
	}
	for _, bad := range []string{
		`UPDATE mail_search_index SET state = 'paused'`,
		`UPDATE mail_search_index SET mode = 'scan'`,
		`UPDATE mail_search_index SET failure_class = 'maybe'`,
		`UPDATE mail_search_index SET apply_state = 'done'`,
		`UPDATE mail_search_index SET active = 2`,
		`UPDATE mail_search_index SET detail = '` + strings.Repeat("x", 401) + `'`,
	} {
		if _, err := raw.Exec(bad); err == nil {
			t.Fatalf("accepted: %s", bad[:40])
		}
	}
	if _, err := raw.Exec(`UPDATE mail_search_index SET state = 'running', current_account_id = 803`); err != nil {
		t.Fatal(err)
	}
	if _, err := raw.Exec(`DELETE FROM email_accounts WHERE id = 803`); err != nil {
		t.Fatal(err)
	}
	var current sql.NullInt64
	if err := raw.QueryRow(`SELECT current_account_id FROM mail_search_index WHERE id = 1`).Scan(&current); err != nil || current.Valid {
		t.Fatalf("the mailbox being worked on after it was deleted: %v %v", current, err)
	}
}
