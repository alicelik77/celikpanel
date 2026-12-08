package db

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// The tests that take a copy of the migrated template are only as strong as
// these two: every copy is its own database, and a copy is the database the
// migrations build.

func TestMigratedTestCopiesAreIsolatedFromEachOtherAndTheTemplate(t *testing.T) {
	template, err := migratedTemplateBytes()
	if err != nil {
		t.Fatal(err)
	}
	templateDigest := sha256.Sum256(template)

	first, err := openMigratedTestCopy(t)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	second, err := openMigratedTestCopy(t)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()

	if _, err := first.GetDB().Exec(`
		INSERT INTO users (username, password_hash, email, role)
		VALUES ('copy-isolation', 'hash', 'copy-isolation@example.test', 'customer')`); err != nil {
		t.Fatalf("write to the first copy: %v", err)
	}
	if _, err := first.GetDB().Exec(`CREATE TABLE copy_isolation_probe (id INTEGER PRIMARY KEY)`); err != nil {
		t.Fatalf("change the first copy's schema: %v", err)
	}
	if got := countWhere(t, first.GetDB(), `users WHERE username = 'copy-isolation'`); got != 1 {
		t.Fatalf("the first copy holds %d rows it was given, want 1", got)
	}

	if got := countWhere(t, second.GetDB(), `users WHERE username = 'copy-isolation'`); got != 0 {
		t.Fatalf("the second copy sees %d rows written to the first copy", got)
	}
	if got := countWhere(t, second.GetDB(), `sqlite_master WHERE name = 'copy_isolation_probe'`); got != 0 {
		t.Fatal("the second copy sees the first copy's new table")
	}

	if after := sha256.Sum256(template); after != templateDigest {
		t.Fatal("writing to a copy changed the template's bytes")
	}
	again, err := migratedTemplateBytes()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(again, template) {
		t.Fatal("the template changed between two requests")
	}
	third, err := openMigratedTestCopy(t)
	if err != nil {
		t.Fatal(err)
	}
	defer third.Close()
	if got := countWhere(t, third.GetDB(), `users WHERE username = 'copy-isolation'`); got != 0 {
		t.Fatalf("a copy taken after the write sees %d of its rows: the template was changed", got)
	}
	if got := countWhere(t, third.GetDB(), `sqlite_master WHERE name = 'copy_isolation_probe'`); got != 0 {
		t.Fatal("a copy taken after the write sees the first copy's new table: the template was changed")
	}

	// A copy is never written over an existing file.
	existing := filepath.Join(t.TempDir(), "panel.sqlite")
	if err := copyMigratedTemplate(existing); err != nil {
		t.Fatal(err)
	}
	if err := copyMigratedTemplate(existing); err == nil {
		t.Fatal("a second copy was written over an existing database file")
	}
}

func TestMigratedTestCopyEqualsADatabaseMigratedTheOldWay(t *testing.T) {
	migrated, err := NewSQLiteDB(filepath.Join(t.TempDir(), "panel.sqlite"))
	if err != nil {
		t.Fatalf("migrate an empty database: %v", err)
	}
	defer migrated.Close()
	copied, err := openMigratedTestCopy(t)
	if err != nil {
		t.Fatal(err)
	}
	defer copied.Close()
	want, got := migrated.GetDB(), copied.GetDB()

	compare := func(what, query string) {
		t.Helper()
		wantRows, gotRows := queryLines(t, want, query), queryLines(t, got, query)
		if wantRows != gotRows {
			t.Errorf("%s differ:\nmigrated %s\ncopy     %s", what, wantRows, gotRows)
		}
		if wantRows == "" {
			t.Errorf("%s: the migrated database has none, the comparison proves nothing", what)
		}
	}
	compare("tables", `SELECT name, sql FROM sqlite_master WHERE type = 'table' ORDER BY name`)
	compare("indexes", `SELECT name, tbl_name, COALESCE(sql, '') FROM sqlite_master WHERE type = 'index' ORDER BY name`)
	compare("triggers", `SELECT name, tbl_name, sql FROM sqlite_master WHERE type = 'trigger' ORDER BY name`)
	// applied_at is the wall-clock second each migration was applied, the
	// one column that cannot be equal between two databases built apart.
	compare("migration ledger", `SELECT version, filename, sha256 FROM schema_migrations ORDER BY version`)
	compare("integrity check", `PRAGMA integrity_check`)
	if wantRows, gotRows := wallClockSeconds.ReplaceAllString(queryLines(t, want, `SELECT * FROM server_setup_state ORDER BY id`), "<now>"),
		wallClockSeconds.ReplaceAllString(queryLines(t, got, `SELECT * FROM server_setup_state ORDER BY id`), "<now>"); wantRows != gotRows || !strings.Contains(gotRows, "fresh") {
		t.Errorf("fresh-installation provenance differs:\nmigrated %s\ncopy     %s", wantRows, gotRows)
	}

	var embedded, ledger int
	migrations, err := loadEmbeddedMigrations()
	if err != nil {
		t.Fatal(err)
	}
	embedded = len(migrations)
	if err := got.QueryRow(`SELECT COUNT(*) FROM schema_migrations`).Scan(&ledger); err != nil {
		t.Fatal(err)
	}
	if ledger != embedded {
		t.Fatalf("the copy's ledger holds %d migrations, this release embeds %d", ledger, embedded)
	}
	if check := queryLines(t, got, `PRAGMA integrity_check`); check != "ok" {
		t.Fatalf("integrity check of the copy = %q", check)
	}
	if violations := queryLines(t, got, `PRAGMA foreign_key_check`); violations != "" {
		t.Fatalf("the copy has foreign key violations: %s", violations)
	}

	// The pragmas the panel relies on, as NewSQLiteDB sets them on every
	// pooled connection and as the file itself records them.
	for pragma, wantValue := range map[string]string{
		"journal_mode": "wal",
		"foreign_keys": "1",
		"busy_timeout": fmt.Sprint(sqliteBusyTimeout.Milliseconds()),
	} {
		for name, database := range map[string]*sql.DB{"migrated": want, "copy": got} {
			if value := queryLines(t, database, `PRAGMA `+pragma); value != wantValue {
				t.Errorf("%s database: PRAGMA %s = %q, want %q", name, pragma, value, wantValue)
			}
		}
	}
	for _, pragma := range []string{"user_version", "application_id", "page_size", "auto_vacuum", "encoding"} {
		if wantValue, gotValue := queryLines(t, want, `PRAGMA `+pragma), queryLines(t, got, `PRAGMA `+pragma); wantValue != gotValue {
			t.Errorf("PRAGMA %s: migrated %q, copy %q", pragma, wantValue, gotValue)
		}
	}
	if stats := got.Stats(); stats.MaxOpenConnections != sqliteMaxOpenConnections {
		t.Errorf("copy pool limit = %d, want %d", stats.MaxOpenConnections, sqliteMaxOpenConnections)
	}

	// Every row the migrations seed is in the copy, table by table. A seeded
	// row's datetime('now') default is the second it was written, so those
	// values are compared as "a wall-clock second" and everything else
	// exactly.
	for _, table := range strings.Split(queryLines(t, want, `SELECT name FROM sqlite_master WHERE type = 'table' AND name NOT LIKE 'sqlite_%' AND name <> 'schema_migrations' ORDER BY name`), "\n") {
		columns := tableColumns(t, want, table)
		wantRows := wallClockSeconds.ReplaceAllString(dumpRows(t, want, table, columns), "<now>")
		gotRows := wallClockSeconds.ReplaceAllString(dumpRows(t, got, table, columns), "<now>")
		if wantRows != gotRows {
			t.Errorf("rows of %s differ:\nmigrated %s\ncopy     %s", table, wantRows, gotRows)
		}
	}
}

// wallClockSeconds matches SQLite's datetime('now') text, YYYY-MM-DD HH:MM:SS.
var wallClockSeconds = regexp.MustCompile(`\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}`)

func countWhere(t *testing.T, database *sql.DB, from string) int {
	t.Helper()
	var count int
	if err := database.QueryRow(`SELECT COUNT(*) FROM ` + from).Scan(&count); err != nil {
		t.Fatalf("count %s: %v", from, err)
	}
	return count
}

// queryLines returns every row of query, one line per row, its columns
// separated by a tab.
func queryLines(t *testing.T, database *sql.DB, query string) string {
	t.Helper()
	rows, err := database.Query(query)
	if err != nil {
		t.Fatalf("%s: %v", query, err)
	}
	defer rows.Close()
	columns, err := rows.Columns()
	if err != nil {
		t.Fatal(err)
	}
	values := make([]any, len(columns))
	pointers := make([]any, len(columns))
	for index := range values {
		pointers[index] = &values[index]
	}
	var lines []string
	for rows.Next() {
		if err := rows.Scan(pointers...); err != nil {
			t.Fatalf("%s: %v", query, err)
		}
		fields := make([]string, len(values))
		for index, value := range values {
			if raw, ok := value.([]byte); ok {
				value = string(raw)
			}
			fields[index] = fmt.Sprint(value)
		}
		lines = append(lines, strings.Join(fields, "\t"))
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("%s: %v", query, err)
	}
	return strings.Join(lines, "\n")
}
