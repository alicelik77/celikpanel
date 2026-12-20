package db

import (
	"database/sql"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

// Migration 85 (20 December 2026): a forwarding may go to several addresses
// (the destination column holds them joined by ",") and may keep the mail in
// the mailbox of the same address (keep_in_mailbox). One column only; every
// existing forwarder keeps its one destination and gets 0, which is what it
// did before. The integrator renumbers it when the release's migrations are
// joined; the tests find it by name.
const mailForwardingKeepMigrationVersion = 85

func mailForwardingKeepMigration(t *testing.T) (int, []embeddedMigration) {
	t.Helper()
	migrations, err := loadEmbeddedMigrations()
	if err != nil {
		t.Fatal(err)
	}
	for index, migration := range migrations {
		if strings.HasSuffix(migration.filename, "_mail_forwarding_keep.sql") {
			return index, migrations
		}
	}
	t.Fatal("mail forwarding keep migration not embedded")
	return -1, nil
}

func TestOlderReleaseRefusesALedgerWithTheMailForwardingKeepEntry(t *testing.T) {
	index, embedded := mailForwardingKeepMigration(t)
	version := embedded[index].version
	if version != mailForwardingKeepMigrationVersion {
		t.Fatalf("migration version = %d", version)
	}
	database, err := openMigratedTestCopy(t)
	if err != nil {
		t.Fatal(err)
	}
	older := make([]embeddedMigration, 0, len(embedded))
	for _, migration := range embedded {
		if migration.version < version {
			older = append(older, migration)
		}
	}
	requireMigrationsFrom(t, embedded, older, version)
	err = database.verifyMigrationLedgerCoverage(t.Context(), older)
	database.Close()
	if err == nil || !strings.Contains(err.Error(), "no matching embedded migration") {
		t.Fatalf("an older release accepted the newer ledger: %v", err)
	}
}

// From the previous shape: forwarders written by the release before keep
// their source and destination byte for byte, and each gets 0 (the alias map
// took the mail away from a mailbox of that address, and still does). Only
// the forwarding table's definition changes.
func TestMailForwardingKeepMigrationKeepsEveryForwarderAsItWas(t *testing.T) {
	path := filepath.Join(t.TempDir(), "upgrade.sqlite")
	database, err := sql.Open("sqlite", fmt.Sprintf("%s?_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)", path))
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	database.SetMaxOpenConns(1)
	index, migrations := mailForwardingKeepMigration(t)
	for _, migration := range migrations[:index] {
		if _, err := database.Exec(string(migration.content)); err != nil {
			t.Fatalf("apply %s: %v", migration.filename, err)
		}
	}
	if _, err := database.Exec(`
		INSERT INTO users (id, username, password_hash, email, role) VALUES (800, 'owner85', 'h', 'owner85@example.test', 'admin');
		INSERT INTO subscriptions (id, owner_id, name) VALUES (801, 800, 'sub85');
		INSERT INTO domains (id, subscription_id, name) VALUES (802, 801, 'fwd85.example');
		INSERT INTO email_accounts (id, domain_id, address, password_hash, quota_mb) VALUES (803, 802, 'box@fwd85.example', 'h', 1024);
		INSERT INTO email_forwardings (id, domain_id, source, destination) VALUES
			(810, 802, 'box@fwd85.example', 'away@example.test'),
			(811, 802, 'sales@fwd85.example', 'box@fwd85.example');
	`); err != nil {
		t.Fatal(err)
	}
	schemaOf := func() map[string]string {
		rows, err := database.Query(`SELECT name, COALESCE(sql, '') FROM sqlite_schema WHERE name NOT LIKE 'sqlite_%'`)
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
	if _, err := database.Exec(string(migrations[index].content)); err != nil {
		t.Fatalf("apply %s: %v", migrations[index].filename, err)
	}
	after := schemaOf()
	for name, text := range before {
		if name != "email_forwardings" && after[name] != text {
			t.Fatalf("%s changed", name)
		}
	}
	if len(after) != len(before) || !strings.Contains(after["email_forwardings"], "keep_in_mailbox") {
		t.Fatalf("forwarding table after the step: %q", after["email_forwardings"])
	}
	rows, err := database.Query(`SELECT id, source, destination, keep_in_mailbox FROM email_forwardings ORDER BY id`)
	if err != nil {
		t.Fatal(err)
	}
	got := []string{}
	for rows.Next() {
		var id, keep int
		var source, destination string
		if err := rows.Scan(&id, &source, &destination, &keep); err != nil {
			t.Fatal(err)
		}
		got = append(got, fmt.Sprintf("%d %s %s %d", id, source, destination, keep))
	}
	if err := rows.Close(); err != nil {
		t.Fatal(err)
	}
	want := []string{"810 box@fwd85.example away@example.test 0", "811 sales@fwd85.example box@fwd85.example 0"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("after the upgrade: %q", got)
	}
	if _, err := database.Exec(`INSERT INTO email_forwardings (domain_id, source, destination, keep_in_mailbox)
		VALUES (802, 'x@fwd85.example', 'a@example.test,b@example.test', 2)`); err == nil {
		t.Fatal("a keep value other than 0 or 1 was accepted")
	}
	if _, err := database.Exec(`INSERT INTO email_forwardings (domain_id, source, destination)
		VALUES (802, 'y@fwd85.example', 'a@example.test')`); err != nil {
		t.Fatal(err)
	}
	var keep int
	if err := database.QueryRow(`SELECT keep_in_mailbox FROM email_forwardings WHERE source = 'y@fwd85.example'`).Scan(&keep); err != nil || keep != 0 {
		t.Fatalf("a new forwarder starts with %d %v", keep, err)
	}
}
