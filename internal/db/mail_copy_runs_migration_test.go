package db

import (
	"database/sql"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

// Migration 84 (20 December 2026): copying mail from another server keeps
// one row per mailbox per run in mail_copy_runs. A new table only; no old
// table or row changes. The table holds no secret column.
const mailCopyRunsMigrationVersion = 84

func TestOlderReleaseRefusesALedgerWithTheMailCopyRunsEntry(t *testing.T) {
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
		if migration.version < mailCopyRunsMigrationVersion {
			older = append(older, migration)
		}
	}
	requireMigrationsFrom(t, embedded, older, mailCopyRunsMigrationVersion)
	err = database.verifyMigrationLedgerCoverage(t.Context(), older)
	database.Close()
	if err == nil || !strings.Contains(err.Error(), "no matching embedded migration") {
		t.Fatalf("an older release accepted the newer ledger: %v", err)
	}
}

func TestMigration84AddsMailCopyRunsAndChangesNothingElse(t *testing.T) {
	embedded, err := loadEmbeddedMigrations()
	if err != nil {
		t.Fatal(err)
	}
	dsn := fmt.Sprintf("%s?_pragma=foreign_keys(1)", filepath.Join(t.TempDir(), "panel83.sqlite"))
	raw, err := sql.Open("sqlite", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	raw.SetMaxOpenConns(1)
	var migration84 *embeddedMigration
	for i := range embedded {
		if embedded[i].version == mailCopyRunsMigrationVersion {
			migration84 = &embedded[i]
			continue
		}
		if embedded[i].version > mailCopyRunsMigrationVersion {
			continue
		}
		if _, err := raw.Exec(string(embedded[i].content)); err != nil {
			t.Fatalf("apply %s: %v", embedded[i].filename, err)
		}
	}
	if migration84 == nil || migration84.filename != "084_mail_copy_runs.sql" {
		t.Fatal("migration 84 is not embedded under its name")
	}
	if _, err := raw.Exec(`
		INSERT INTO users (id, username, password_hash, email, role) VALUES (700, 'owner84', 'h', 'owner84@example.test', 'admin');
		INSERT INTO subscriptions (id, owner_id, name) VALUES (701, 700, 'sub84');
		INSERT INTO domains (id, subscription_id, name) VALUES (702, 701, 'mail84.example');
		INSERT INTO email_accounts (id, domain_id, address, password_hash, quota_mb) VALUES (703, 702, 'bilgi@mail84.example', 'h', 1024);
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
	if _, err := raw.Exec(string(migration84.content)); err != nil {
		t.Fatalf("apply migration 84 to a schema-83 database: %v", err)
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
	if len(added) != 4 {
		t.Fatalf("added %v; want the table and its three indexes", added)
	}
	for _, column := range []string{"password", "secret", "token", "old_user"} {
		if strings.Contains(strings.ToLower(after["mail_copy_runs"]), column) {
			t.Fatalf("mail_copy_runs has a %q column", column)
		}
	}
	insert := `INSERT INTO mail_copy_runs (id, batch_id, domain_id, email_account_id, address, old_host, state)
		VALUES (?, 'mcb-0123456789abcdef', 702, 703, 'bilgi@mail84.example', 'imap.example.com', ?)`
	if _, err := raw.Exec(insert, "mc-0000000000000001", "copying"); err != nil {
		t.Fatal(err)
	}
	if _, err := raw.Exec(insert, "mc-0000000000000002", "waiting"); err == nil {
		t.Fatal("a second active run of one mailbox was accepted")
	}
	if _, err := raw.Exec(`UPDATE mail_copy_runs SET state = 'done' WHERE id = 'mc-0000000000000001'`); err != nil {
		t.Fatal(err)
	}
	if _, err := raw.Exec(insert, "mc-0000000000000003", "waiting"); err != nil {
		t.Fatalf("a new run after a finished one: %v", err)
	}
	if _, err := raw.Exec(insert, "mc-0000000000000004", "moved"); err == nil {
		t.Fatal("an unknown state was accepted")
	}
	if _, err := raw.Exec(`DELETE FROM email_accounts WHERE id = 703`); err != nil {
		t.Fatal(err)
	}
	var kept int
	if err := raw.QueryRow(`SELECT COUNT(*) FROM mail_copy_runs WHERE email_account_id IS NULL`).Scan(&kept); err != nil || kept != 2 {
		t.Fatalf("runs after the mailbox was deleted: %d %v", kept, err)
	}
	if _, err := raw.Exec(`DELETE FROM domains WHERE id = 702`); err != nil {
		t.Fatal(err)
	}
	if err := raw.QueryRow(`SELECT COUNT(*) FROM mail_copy_runs`).Scan(&kept); err != nil || kept != 0 {
		t.Fatalf("runs after the domain was deleted: %d %v", kept, err)
	}
}
