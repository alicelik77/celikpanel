package db

import (
	"database/sql"
	"fmt"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// Migration 83 (D-055, slice A1a): the ledger of a site's files accepts
// Apache's site file (kind apache_vhost). The table is built again because
// the kind's CHECK is part of it; a database at schema 82 with rows of every
// earlier kind keeps every row exactly, ids included, the AUTOINCREMENT
// counter, the uniqueness and the index.
const managedSiteFilesApacheMigrationVersion = 83

func TestOlderReleaseRefusesALedgerWithTheManagedSiteFilesApacheEntry(t *testing.T) {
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
		if migration.version < managedSiteFilesApacheMigrationVersion {
			older = append(older, migration)
		}
	}
	requireMigrationsFrom(t, embedded, older, managedSiteFilesApacheMigrationVersion)
	err = database.verifyMigrationLedgerCoverage(t.Context(), older)
	database.Close()
	if err == nil || !strings.Contains(err.Error(), "no matching embedded migration") {
		t.Fatalf("an older release accepted the newer ledger: %v", err)
	}
}

func managedSiteFilesRows(t *testing.T, raw *sql.DB) [][]any {
	t.Helper()
	rows, err := raw.Query(`SELECT * FROM managed_site_files ORDER BY id`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	columns, err := rows.Columns()
	if err != nil {
		t.Fatal(err)
	}
	var all [][]any
	for rows.Next() {
		values := make([]any, len(columns))
		pointers := make([]any, len(columns))
		for i := range values {
			pointers[i] = &values[i]
		}
		if err := rows.Scan(pointers...); err != nil {
			t.Fatal(err)
		}
		all = append(all, append([]any{strings.Join(columns, ",")}, values...))
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return all
}

func TestMigration83KeepsEveryLedgerRowAndAcceptsApachesSiteFile(t *testing.T) {
	embedded, err := loadEmbeddedMigrations()
	if err != nil {
		t.Fatal(err)
	}
	dsn := fmt.Sprintf("%s?_pragma=foreign_keys(1)", filepath.Join(t.TempDir(), "panel82.sqlite"))
	raw, err := sql.Open("sqlite", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	raw.SetMaxOpenConns(1)
	var migration83 *embeddedMigration
	for i := range embedded {
		if embedded[i].version == managedSiteFilesApacheMigrationVersion {
			migration83 = &embedded[i]
			continue
		}
		if embedded[i].version > managedSiteFilesApacheMigrationVersion {
			continue
		}
		if _, err := raw.Exec(string(embedded[i].content)); err != nil {
			t.Fatalf("apply %s: %v", embedded[i].filename, err)
		}
	}
	if migration83 == nil || migration83.filename != "083_managed_site_files_apache.sql" {
		t.Fatal("migration 83 is not embedded under its name")
	}
	digest := strings.Repeat("b", 64)
	if _, err := raw.Exec(`
		INSERT INTO users (id, username, password_hash, email, role) VALUES (600, 'owner83', 'h', 'owner83@example.test', 'admin');
		INSERT INTO users (id, username, password_hash, email, role) VALUES (604, 'decider83', 'h', 'decider83@example.test', 'admin');
		INSERT INTO subscriptions (id, owner_id, name) VALUES (601, 600, 'sub83');
		INSERT INTO domains (id, subscription_id, name) VALUES (602, 601, 'site83.example');
		INSERT INTO sites (id, domain_id, document_root) VALUES (603, 602, '/var/www/celikpanel/sites/site83.example/public_html');
		INSERT INTO managed_site_files (id, site_id, domain_id, kind, path, file_format, body_sha256, written_release,
			written_at, adopted_from, state, state_reason, file_sha256, observed_at, pending_path, pending_sha256,
			backup_path, decision, decision_file_sha256, decided_by, decided_at) VALUES
			(10, 603, 602, 'nginx_vhost', '/etc/nginx/sites-available/site83.example.conf', 'celikpanel-render v2', '` + digest + `',
			 'v0.1.0-beta.2', 1766000000, 'legacy', 'owner_edited', 'body differs', '` + digest + `', 1766000100,
			 '/etc/nginx/sites-available/site83.example.conf.celikpanel-pending', '` + digest + `',
			 '/etc/nginx/sites-available/site83.example.conf.celikpanel-backup-1', 'keep_mine', '` + digest + `', 604, 1766000200),
			(11, 603, 602, 'php_pool', '/etc/php/8.4/fpm/pool.d/site83.example.conf', '', '', '', 0, '', 'absent', '', '', 0, '', '', '', '', '', NULL, 0),
			(12, 603, 602, 'app_unit', '/etc/systemd/system/celikpanel-app-603.service', '', '', '', 0, '', 'unknown', '', '', 0, '', '', '', 'recreate', '', NULL, 0),
			(13, 603, 602, 'php_pool', '/etc/php/8.4/fpm/pool.d/gone.conf', '', '', '', 0, '', 'missing', '', '', 0, '', '', '', '', '', NULL, 0);
		DELETE FROM managed_site_files WHERE id = 13;
	`); err != nil {
		t.Fatal(err)
	}
	before := managedSiteFilesRows(t, raw)
	var seqBefore int64
	if err := raw.QueryRow(`SELECT seq FROM sqlite_sequence WHERE name = 'managed_site_files'`).Scan(&seqBefore); err != nil || seqBefore != 13 {
		t.Fatalf("counter before = %d, %v", seqBefore, err)
	}

	if _, err := raw.Exec(string(migration83.content)); err != nil {
		t.Fatalf("apply migration 83 to a schema-82 database: %v", err)
	}
	if after := managedSiteFilesRows(t, raw); !reflect.DeepEqual(after, before) {
		t.Fatalf("rows changed:\nbefore %v\nafter  %v", before, after)
	}
	var seqAfter int64
	if err := raw.QueryRow(`SELECT seq FROM sqlite_sequence WHERE name = 'managed_site_files'`).Scan(&seqAfter); err != nil || seqAfter != seqBefore {
		t.Fatalf("counter after = %d, %v", seqAfter, err)
	}
	var leftovers int
	if err := raw.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE name LIKE 'managed_site_files_083%'`).Scan(&leftovers); err != nil || leftovers != 0 {
		t.Fatalf("the building table was left: %d, %v", leftovers, err)
	}
	var index string
	if err := raw.QueryRow(`SELECT sql FROM sqlite_master WHERE type = 'index' AND name = 'managed_site_files_domain'`).Scan(&index); err != nil ||
		!strings.Contains(index, "managed_site_files(domain_id)") {
		t.Fatalf("domain index: %q, %v", index, err)
	}

	insert := `INSERT INTO managed_site_files (site_id, domain_id, kind, path, state) VALUES (603, 602, ?, ?, 'managed_unchanged')`
	result, err := raw.Exec(insert, "apache_vhost", "/etc/apache2/sites-available/site83.example.conf")
	if err != nil {
		t.Fatalf("Apache's site file: %v", err)
	}
	if id, _ := result.LastInsertId(); id != 14 {
		t.Fatalf("a new row got id %d; an id is never given twice (want 14)", id)
	}
	for name, args := range map[string][]any{
		"the same file twice": {"apache_vhost", "/etc/apache2/sites-available/site83.example.conf"},
		"an unknown kind":     {"litespeed_vhost", "/x"},
	} {
		if _, err := raw.Exec(insert, args...); err == nil {
			t.Fatalf("%s was accepted", name)
		}
	}
	if _, err := raw.Exec(`INSERT INTO managed_site_files (site_id, domain_id, kind, path, state) VALUES (999, 602, 'apache_vhost', '/y', 'absent')`); err == nil {
		t.Fatal("a row for a site that does not exist was accepted")
	}
	// The foreign keys are the table's again (review 2, S6): deleting the
	// user who decided keeps the row with no decider (ON DELETE SET NULL, read
	// back); deleting the site removes its rows.
	if _, err := raw.Exec(`DELETE FROM users WHERE id = 604`); err != nil {
		t.Fatal(err)
	}
	var decidedBy sql.NullInt64
	var kept int
	if err := raw.QueryRow(`SELECT decided_by, (SELECT COUNT(*) FROM managed_site_files) FROM managed_site_files WHERE id = 10`).Scan(&decidedBy, &kept); err != nil ||
		decidedBy.Valid || kept != 4 {
		t.Fatalf("after the decider was deleted: decided_by %v, rows %d, %v", decidedBy, kept, err)
	}
	if _, err := raw.Exec(`DELETE FROM sites WHERE id = 603`); err != nil {
		t.Fatal(err)
	}
	var rows int
	if err := raw.QueryRow(`SELECT COUNT(*) FROM managed_site_files`).Scan(&rows); err != nil || rows != 0 {
		t.Fatalf("rows after the site was deleted: %d, %v", rows, err)
	}
	var check string
	if err := raw.QueryRow(`PRAGMA integrity_check`).Scan(&check); err != nil || check != "ok" {
		t.Fatalf("integrity: %q, %v", check, err)
	}
}
