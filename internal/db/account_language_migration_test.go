package db

import (
	"database/sql"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

// Migration 90 (24 December 2026): the language an account reads the panel
// in. One column on users, empty for every account there is. A release
// before it refuses a ledger that carries it; going back is the pre-update
// snapshot restore (D-025).
const accountLanguageMigrationVersion = 90

// The return to the release before without its snapshot is refused, not
// guessed at.
func TestOlderReleaseRefusesALedgerWithTheAccountLanguageEntry(t *testing.T) {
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
		if migration.version < accountLanguageMigrationVersion {
			older = append(older, migration)
		}
	}
	requireMigrationsFrom(t, embedded, older, accountLanguageMigrationVersion)
	err = database.verifyMigrationLedgerCoverage(t.Context(), older)
	if err == nil || !strings.Contains(err.Error(), "no matching embedded migration") {
		t.Fatalf("an older release accepted the newer ledger: %v", err)
	}
}

// The update from the release before, and the restore of a backup it made:
// every account keeps its row as it was and starts with no language.
func TestAccountLanguageMigrationKeepsEveryAccountAsItWas(t *testing.T) {
	embedded, err := loadEmbeddedMigrations()
	if err != nil {
		t.Fatal(err)
	}
	raw, err := sql.Open("sqlite", fmt.Sprintf("%s?_pragma=foreign_keys(1)", filepath.Join(t.TempDir(), "panel89.sqlite")))
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	raw.SetMaxOpenConns(1)
	var step *embeddedMigration
	for i := range embedded {
		if embedded[i].version == accountLanguageMigrationVersion {
			step = &embedded[i]
		} else if embedded[i].version < accountLanguageMigrationVersion {
			if _, err := raw.Exec(string(embedded[i].content)); err != nil {
				t.Fatalf("apply %s: %v", embedded[i].filename, err)
			}
		}
	}
	if step == nil || step.filename != "090_account_language.sql" {
		t.Fatal("migration 90 is not embedded under its name")
	}
	if _, err := raw.Exec(`
		INSERT INTO users (id, username, email, password_hash, role, auth_epoch) VALUES (20, 'res', 'res@example.test', 'x', 'reseller', 4);
		INSERT INTO users (id, username, email, password_hash, role, parent_id, email_verified_at) VALUES (21, 'cust', 'cust@example.test', 'y', 'customer', 20, '2026-12-01');`); err != nil {
		t.Fatal(err)
	}
	accounts := func() string {
		rows, err := raw.Query(`SELECT id || '|' || username || '|' || email || '|' || password_hash || '|' || role || '|' || COALESCE(parent_id, '') || '|' ||
			status || '|' || totp_enabled || '|' || auth_epoch || '|' || account_type || '|' || COALESCE(email_verified_at, '') || '|' || COALESCE(created_at, '') FROM users ORDER BY id`)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		var out []string
		for rows.Next() {
			var line string
			if err := rows.Scan(&line); err != nil {
				t.Fatal(err)
			}
			out = append(out, line)
		}
		if len(out) < 2 {
			t.Fatalf("accounts: %q", out)
		}
		return strings.Join(out, "\n")
	}
	before := accounts()
	if _, err := raw.Exec(string(step.content)); err != nil {
		t.Fatalf("apply migration 90: %v", err)
	}
	if after := accounts(); after != before {
		t.Fatalf("existing accounts changed:\n%s\n%s", before, after)
	}
	var known int
	if err := raw.QueryRow(`SELECT COUNT(*) FROM users WHERE language <> ''`).Scan(&known); err != nil || known != 0 {
		t.Fatalf("%d accounts got a language they did not choose: %v", known, err)
	}
	// Saving a language signs nobody out.
	if _, err := raw.Exec(`UPDATE users SET language = 'tr' WHERE id = 20`); err != nil {
		t.Fatal(err)
	}
	if after := accounts(); after != before {
		t.Fatalf("saving a language changed the account:\n%s\n%s", before, after)
	}
}
