package main

import (
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

// The db table's columns as MariaDB 10.11 makes them (mysql_system_tables.sql)
// and as 11.x and later make them (Show_create_routine_priv added).
var (
	mariaDBColumns1011 = append([]string{"Host", "Db", "User"}, mariaDBFirstRunPrivileges...)
	mariaDBColumns11   = append(append([]string{}, mariaDBColumns1011...), "Show_create_routine_priv")
)

// firstRunMariaDB answers the statements of the step as a server holding the
// first-run rows and accounts would.
type firstRunMariaDB struct {
	family    string
	installed bool
	down      bool
	host      string
	columns   []string
	anonymous []string
	// grants is what SHOW GRANTS says for each account without a name.
	grants map[string]string
	// rows are the db rows the DELETE matches, by database expression.
	rows    map[string]bool
	refuse  string
	flushed int
	dropped []string
	deletes []string
	// testdbs are the databases called test or test_… that hold tables.
	testdbs    []string
	recordPath string
}

func newFakeMariaDB(columns []string) *firstRunMariaDB {
	return &firstRunMariaDB{
		family: "pacman", installed: true, host: "arch1", columns: columns,
		anonymous: []string{"localhost", "arch1"},
		grants: map[string]string{
			"localhost": "GRANT USAGE ON *.* TO ``@`localhost`",
			"arch1":     "GRANT USAGE ON *.* TO ``@`arch1`",
		},
		rows: map[string]bool{"'test'": true, "CONCAT('test', CHAR(92), '_%')": true},
	}
}

func (f *firstRunMariaDB) ops() archMariaDBFirstRunOps {
	return archMariaDBFirstRunOps{
		family:     func() string { return f.family },
		installed:  func() bool { return f.installed },
		recordPath: f.recordPath,
		now:        func() time.Time { return time.Date(2026, 12, 6, 3, 0, 0, 0, time.UTC) },
		exec: func(statement string) (string, error) {
			if f.down {
				return "", errors.New("ERROR 2002: Can't connect")
			}
			if f.refuse != "" && strings.Contains(statement, f.refuse) {
				return "ERROR 1227 (42000): Access denied", errors.New("exit status 1")
			}
			switch {
			case statement == mariaDBFirstRunRead:
				out := []string{"host=" + f.host}
				for _, column := range f.columns {
					out = append(out, "col="+column)
				}
				for _, host := range f.anonymous {
					out = append(out, "anon="+host)
				}
				return strings.Join(out, "\n") + "\n", nil
			case strings.HasPrefix(statement, "DELETE FROM mysql.db WHERE "):
				f.deletes = append(f.deletes, statement)
				for db := range f.rows {
					if strings.Contains(statement, "Db = "+db+" AND") && f.rows[db] {
						f.rows[db] = false
						return "deleted=1\n", nil
					}
				}
				return "deleted=0\n", nil
			case statement == "FLUSH PRIVILEGES;":
				f.flushed++
				return "", nil
			case statement == mariaDBTestDatabases:
				var out []string
				for _, name := range f.testdbs {
					out = append(out, "testdb="+name)
				}
				return strings.Join(out, "\n") + "\n", nil
			case strings.HasPrefix(statement, "SHOW GRANTS FOR ''@'"):
				host := strings.TrimSuffix(strings.TrimPrefix(statement, "SHOW GRANTS FOR ''@'"), "';")
				return f.grants[host] + "\n", nil
			case strings.HasPrefix(statement, "DROP USER ''@'"):
				host := strings.TrimSuffix(strings.TrimPrefix(statement, "DROP USER ''@'"), "';")
				f.dropped = append(f.dropped, host)
				var left []string
				for _, h := range f.anonymous {
					if h != host {
						left = append(left, h)
					}
				}
				f.anonymous = left
				return "", nil
			}
			return "", errors.New("unexpected statement: " + statement)
		},
	}
}

func TestMariaDBFirstRunWhereNamesEveryColumnWithItsFirstRunValue(t *testing.T) {
	for name, columns := range map[string][]string{"10.11": mariaDBColumns1011, "11.x and later": mariaDBColumns11} {
		where := mariaDBFirstRunWhere(columns, "'test'")
		if !strings.HasPrefix(where, "Host = '' AND User = 'PUBLIC' AND Db = 'test' AND ") {
			t.Fatalf("%s: where = %q", name, where)
		}
		for _, column := range columns[3:] {
			value := "'Y'"
			if column == "Grant_priv" || column == "Alter_routine_priv" || column == "Execute_priv" {
				value = "'N'"
			}
			if !strings.Contains(where, " "+column+" = "+value) {
				t.Fatalf("%s: %s is not %s in %q", name, column, value, where)
			}
		}
		if got := strings.Count(where, " AND ") + 1; got != len(columns) {
			t.Fatalf("%s: %d conditions for %d columns", name, got, len(columns))
		}
	}
	// Any other set of columns is not the one the first-run step wrote into:
	// nothing is matched.
	for name, columns := range map[string][]string{
		"a column missing":         mariaDBColumns1011[:len(mariaDBColumns1011)-1],
		"an unknown column":        append(append([]string{}, mariaDBColumns11...), "Future_priv"),
		"a column not a privilege": append(append([]string{}, mariaDBColumns1011...), "Comment"),
		"an odd name":              append(append([]string{}, mariaDBColumns1011[:len(mariaDBColumns1011)-1]...), "x'_priv"),
		"none":                     nil,
	} {
		if where := mariaDBFirstRunWhere(columns, "'test'"); where != "" {
			t.Errorf("%s: where = %q", name, where)
		}
	}
}

func TestRemoveArchMariaDBFirstRunDefaultsRemovesExactlyThemOnce(t *testing.T) {
	for name, columns := range map[string][]string{"10.11": mariaDBColumns1011, "11.x and later": mariaDBColumns11} {
		fake := newFakeMariaDB(columns)
		got := removeArchMariaDBFirstRunDefaults(fake.ops())
		want := []string{"PUBLIC on test", `PUBLIC on test\_%`, "''@'localhost'", "''@'arch1'"}
		if got == nil || !reflect.DeepEqual(got.Removed, want) || got.Detail != "" {
			t.Fatalf("%s: step = %+v, want %q", name, got, want)
		}
		if fake.flushed != 1 || !reflect.DeepEqual(fake.dropped, []string{"localhost", "arch1"}) {
			t.Fatalf("%s: flushed %d, dropped %q", name, fake.flushed, fake.dropped)
		}
		for _, statement := range fake.deletes {
			if !strings.Contains(statement, "User = 'PUBLIC'") || strings.Contains(statement, "DROP DATABASE") {
				t.Fatalf("%s: %q", name, statement)
			}
		}
		// Idempotent: a second run finds nothing and says nothing.
		if again := removeArchMariaDBFirstRunDefaults(fake.ops()); again != nil {
			t.Fatalf("%s: second run = %+v", name, again)
		}
		if fake.flushed != 1 || len(fake.dropped) != 2 {
			t.Fatalf("%s: the second run changed something", name)
		}
	}
}

func TestRemoveArchMariaDBFirstRunDefaultsLeavesWhatTheOwnerChanged(t *testing.T) {
	fake := newFakeMariaDB(mariaDBColumns11)
	// The owner gave the account on localhost a password, granted the one on
	// the host's name a privilege, and changed both db rows (the DELETE's
	// exact WHERE no longer matches them).
	fake.grants["localhost"] = "GRANT USAGE ON *.* TO ``@`localhost` IDENTIFIED BY PASSWORD '*0123'"
	fake.grants["arch1"] = "GRANT USAGE ON *.* TO ``@`arch1`\nGRANT SELECT ON `shop`.* TO ``@`arch1`"
	fake.rows = map[string]bool{}
	if got := removeArchMariaDBFirstRunDefaults(fake.ops()); got != nil {
		t.Fatalf("step = %+v, want nothing", got)
	}
	if len(fake.dropped) != 0 || fake.flushed != 0 {
		t.Fatalf("dropped %q, flushed %d", fake.dropped, fake.flushed)
	}

	// An account without a name on another host is never touched; the
	// host's name is used only when it is a plain name.
	fake = newFakeMariaDB(mariaDBColumns1011)
	fake.host = "arch1'; DROP USER root; --"
	fake.anonymous = []string{"localhost", "elsewhere", fake.host}
	got := removeArchMariaDBFirstRunDefaults(fake.ops())
	if got == nil || !reflect.DeepEqual(fake.dropped, []string{"localhost"}) {
		t.Fatalf("step = %+v, dropped %q", got, fake.dropped)
	}

	// Another db table: nothing is deleted.
	fake = newFakeMariaDB(append(append([]string{}, mariaDBColumns11...), "Future_priv"))
	got = removeArchMariaDBFirstRunDefaults(fake.ops())
	if len(fake.deletes) != 0 || got == nil || !reflect.DeepEqual(got.Removed, []string{"''@'localhost'", "''@'arch1'"}) {
		t.Fatalf("step = %+v, deletes %q", got, fake.deletes)
	}
}

func TestRemoveArchMariaDBFirstRunDefaultsSaysARefusalAndRunsOnlyOnArch(t *testing.T) {
	fake := newFakeMariaDB(mariaDBColumns1011)
	fake.refuse = "DROP USER ''@'arch1'"
	got := removeArchMariaDBFirstRunDefaults(fake.ops())
	if got == nil || !strings.Contains(got.Detail, "''@'arch1': ERROR 1227") || len(got.Removed) != 3 {
		t.Fatalf("step = %+v", got)
	}

	for name, set := range map[string]func(*firstRunMariaDB){
		"another family":    func(f *firstRunMariaDB) { f.family = "apt" },
		"no data directory": func(f *firstRunMariaDB) { f.installed = false },
		"MariaDB stopped":   func(f *firstRunMariaDB) { f.down = true },
	} {
		fake := newFakeMariaDB(mariaDBColumns1011)
		set(fake)
		if got := removeArchMariaDBFirstRunDefaults(fake.ops()); got != nil || len(fake.deletes) != 0 || len(fake.dropped) != 0 {
			t.Fatalf("%s: step = %+v", name, got)
		}
	}
}

// Third fix round (review 3, L4): MariaDB's data script stores the host's
// name lowercased; the account is matched that way and dropped as stored.
// Accounts without a name on other hosts are named and left.
func TestRemoveArchMariaDBFirstRunDefaultsMatchesTheHostAsMariaDBStoresIt(t *testing.T) {
	fake := newFakeMariaDB(mariaDBColumns11)
	fake.host = "Arch1.Example.NET"
	fake.anonymous = []string{"localhost", "arch1.example.net", "elsewhere"}
	fake.grants["arch1.example.net"] = "GRANT USAGE ON *.* TO ``@`arch1.example.net`"
	got := removeArchMariaDBFirstRunDefaults(fake.ops())
	if got == nil || !reflect.DeepEqual(fake.dropped, []string{"localhost", "arch1.example.net"}) || !reflect.DeepEqual(got.Left, []string{"elsewhere"}) {
		t.Fatalf("step = %+v, dropped %q", got, fake.dropped)
	}
	if mariaDBStoredHost("My_Host%1") != `my\_host\%1` {
		t.Fatalf("stored = %q", mariaDBStoredHost("My_Host%1"))
	}
}

// Third fix round (review 3, L5): a flush that failed is done by the next
// run; a lasting failure keeps the time it was first seen; MariaDB down, a
// failure or a flush owed keeps the step due for the hourly round.
func TestRemoveArchMariaDBFirstRunDefaultsFinishesLater(t *testing.T) {
	fake := newFakeMariaDB(mariaDBColumns11)
	fake.recordPath = filepath.Join(t.TempDir(), "state", "mariadb-first-run.json")
	if !archMariaDBFirstRunDue(fake.ops()) {
		t.Fatal("a step that never ran is not due")
	}
	fake.down = true
	if got := removeArchMariaDBFirstRunDefaults(fake.ops()); got != nil || !archMariaDBFirstRunDue(fake.ops()) {
		t.Fatalf("MariaDB down: step = %+v, due %v", got, archMariaDBFirstRunDue(fake.ops()))
	}
	fake.down = false
	fake.refuse = "FLUSH PRIVILEGES"
	got := removeArchMariaDBFirstRunDefaults(fake.ops())
	if got == nil || len(got.Removed) != 4 || !strings.Contains(got.Detail, "FLUSH PRIVILEGES") || got.At != "2026-12-06T03:00:00Z" || !archMariaDBFirstRunDue(fake.ops()) {
		t.Fatalf("flush refused: step = %+v", got)
	}
	// Still refused: the same failure, the same first time (one activity
	// line), and the rows are not looked for again.
	ops := fake.ops()
	ops.now = func() time.Time { return time.Date(2026, 12, 6, 4, 0, 0, 0, time.UTC) }
	again := removeArchMariaDBFirstRunDefaults(ops)
	if again == nil || again.Detail != got.Detail || again.At != got.At || len(again.Removed) != 0 {
		t.Fatalf("still refused: step = %+v", again)
	}
	// The flush succeeds: nothing to say, nothing due.
	fake.refuse = ""
	flushed := fake.flushed
	if done := removeArchMariaDBFirstRunDefaults(fake.ops()); done != nil || fake.flushed != flushed+1 || archMariaDBFirstRunDue(fake.ops()) {
		t.Fatalf("flushed: step = %+v, flushes %d, due %v", done, fake.flushed-flushed, archMariaDBFirstRunDue(fake.ops()))
	}
	if again := removeArchMariaDBFirstRunDefaults(fake.ops()); again != nil || fake.flushed != flushed+1 {
		t.Fatalf("a run after the flush flushed again or said %+v", again)
	}
	// Another family never reads the record or says it is due.
	fake.family = "apt"
	if archMariaDBFirstRunDue(fake.ops()) {
		t.Fatal("due on another family")
	}
}

// Third fix round (review 2 M6(b), review 3 L5): the databases the removed
// grants covered that hold tables are named, at most three and a count.
func TestRemoveArchMariaDBFirstRunDefaultsNamesTestDatabasesInUse(t *testing.T) {
	fake := newFakeMariaDB(mariaDBColumns11)
	fake.testdbs = []string{"test", "test_blog", "test_shop", "test_x", "test_y"}
	got := removeArchMariaDBFirstRunDefaults(fake.ops())
	if got == nil || !reflect.DeepEqual(got.TestDatabases, []string{"test", "test_blog", "test_shop"}) || got.TestMore != 2 {
		t.Fatalf("step = %+v", got)
	}
	// None in use, or no grant removed: none named.
	fake = newFakeMariaDB(mariaDBColumns11)
	if got := removeArchMariaDBFirstRunDefaults(fake.ops()); got == nil || len(got.TestDatabases) != 0 {
		t.Fatalf("none in use: step = %+v", got)
	}
	fake = newFakeMariaDB(mariaDBColumns11)
	fake.rows = map[string]bool{}
	fake.testdbs = []string{"test"}
	if got := removeArchMariaDBFirstRunDefaults(fake.ops()); got == nil || len(got.TestDatabases) != 0 {
		t.Fatalf("no grant removed: step = %+v", got)
	}
	if !strings.Contains(mariaDBTestDatabases, "TABLE_SCHEMA = 'test' OR LEFT(TABLE_SCHEMA, 5) = 'test_'") {
		t.Fatalf("statement = %s", mariaDBTestDatabases)
	}
}
