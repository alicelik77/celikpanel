package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/alicelik/celikpanel/internal/hostingpath"
	"github.com/alicelik/celikpanel/internal/transport"
)

// MariaDB's first-run sample accounts and grants on Arch (6 Dec 2026; the
// side doors step, side_doors.go). CelikPanel runs mariadb-install-db itself
// on the pacman family (service_prepare.go) and tells it --skip-test-db. The
// sample part of the first-run step (MariaDB's scripts/mariadb_test_db.sql,
// the same in 10.11, 11.4, 11.8, 12.0 and main apart from the db table's
// columns) is:
//
//   - the accounts without a name, ''@'localhost' and ''@'<the host's name>'
//     (MariaDB's data script stores the host's name lowercased, with _ and %
//     escaped by a backslash);
//   - two rows of mysql.db for the role PUBLIC (Host ''), on the databases
//     `test` and `test\_%`, with every privilege 'Y' except Grant_priv,
//     Alter_routine_priv and Execute_priv ('N'): twenty privilege columns in
//     10.11, twenty-one from 11.x (Show_create_routine_priv, 'Y').
//
// Rows written by releases before 10.11 (Host '%', User '') are not handled:
// CelikPanel's Arch installs begin at 10.11.
//
// This step removes exactly those, only where they are exactly as written:
// an account without a name is dropped only when SHOW GRANTS says nothing of
// it but USAGE (no password, no other authentication, no privilege, no role,
// no limit), and only for 'localhost' and the host's present name (compared
// as MariaDB stores it, the Host value dropped as it is stored); a db row is
// deleted only by a statement whose WHERE names every column with its
// first-run value, so a row the owner changed is never matched. No database
// is dropped (the `test` database stays, reachable by no one but the
// accounts the owner grants it to); databases called test or test_… that
// hold tables are named in the activity line, since their users need a
// grant of their own now. No other account is touched; accounts without a
// name on other hosts are named (by host only) and left. A second run finds
// nothing.
//
// Third fix round: the Agent keeps a small record (mariadb-first-run.json in
// its private state): a flush still owed after the rows were deleted is
// done by the next run; a failure keeps the time it was first seen, so it is
// one activity line; while the step has not finished (MariaDB did not
// answer, a removal failed, a flush is owed) the side doors read says so and
// the Panel's hourly round runs it again. Other families, or no MariaDB data
// directory: nothing runs.
//
// Arch'ta MariaDB'nin ilk kurulumunun yazdığı adsız hesaplar ve PUBLIC'in
// test yetkileri, tam yazıldığı gibiyse kaldırılır; hiçbir veritabanı
// silinmez, sahibin hesabına dokunulmaz; bitmeyen adım saatlik turda yeniden
// denenir.

type archMariaDBFirstRunOps struct {
	family    func() string
	installed func() bool
	// exec runs statements as root over the socket and returns what the
	// client printed (--batch --skip-column-names).
	exec func(statement string) (string, error)
	// recordPath is the Agent's record (empty: none is kept); now is the
	// clock (nil: time.Now).
	recordPath string
	now        func() time.Time
}

func hostArchMariaDBFirstRunOps() archMariaDBFirstRunOps {
	return archMariaDBFirstRunOps{
		family: detectPkgFamily,
		installed: func() bool {
			_, err := os.Stat(filepath.Join("/var/lib/mysql", "mysql"))
			return err == nil
		},
		exec: func(statement string) (string, error) {
			out, err := mysqlExecStatement(statement)
			return string(out), err
		},
		recordPath: filepath.Join(hostingpath.ServiceMutationStateRoot(), "mariadb-first-run.json"),
		now:        time.Now,
	}
}

// mariaDBFirstRunRecord is the Agent's record of the step: Done when a run
// read MariaDB, met no failure and owes no flush; FlushPending when rows were
// deleted and FLUSH PRIVILEGES has not succeeded since; Detail and At, the
// last failure and when it was first seen.
type mariaDBFirstRunRecord struct {
	Version      int    `json:"version"`
	Done         bool   `json:"done,omitempty"`
	FlushPending bool   `json:"flush_pending,omitempty"`
	Detail       string `json:"detail,omitempty"`
	At           string `json:"at,omitempty"`
}

func loadMariaDBFirstRunRecord(path string) mariaDBFirstRunRecord {
	if path == "" {
		return mariaDBFirstRunRecord{Version: 1}
	}
	data, err := os.ReadFile(path)
	var record mariaDBFirstRunRecord
	if err != nil || len(data) > 4096 || json.Unmarshal(data, &record) != nil || record.Version != 1 {
		// No record, or one this Agent cannot read: the step runs as if for
		// the first time (it finds nothing it has already removed).
		return mariaDBFirstRunRecord{Version: 1}
	}
	return record
}

func saveMariaDBFirstRunRecord(path string, record mariaDBFirstRunRecord) {
	if path == "" {
		return
	}
	record.Version = 1
	data, err := json.Marshal(record)
	if err == nil {
		err = os.MkdirAll(filepath.Dir(path), 0o700)
	}
	if err == nil {
		err = writePrivateFileAtomic(path, data, ".mariadb-first-run-*")
	}
	if err != nil {
		log.Printf("mariadb first-run defaults: the record could not be written: %v", err)
	}
}

// archMariaDBFirstRunDue: on Arch with MariaDB's data directory, the step
// has not finished (for the side doors read; nothing is changed).
func archMariaDBFirstRunDue(ops archMariaDBFirstRunOps) bool {
	if ops.family() != "pacman" || !ops.installed() {
		return false
	}
	return !loadMariaDBFirstRunRecord(ops.recordPath).Done
}

// mariaDBFirstRunPrivileges are the db table's privilege columns in 10.11;
// mariaDBFirstRunNo are those the first-run rows hold 'N'.
var (
	mariaDBFirstRunPrivileges = []string{
		"Select_priv", "Insert_priv", "Update_priv", "Delete_priv", "Create_priv", "Drop_priv", "Grant_priv",
		"References_priv", "Index_priv", "Alter_priv", "Create_tmp_table_priv", "Lock_tables_priv", "Create_view_priv",
		"Show_view_priv", "Create_routine_priv", "Alter_routine_priv", "Execute_priv", "Event_priv", "Trigger_priv",
		"Delete_history_priv",
	}
	mariaDBFirstRunLater = "Show_create_routine_priv"
	mariaDBFirstRunNo    = map[string]bool{"Grant_priv": true, "Alter_routine_priv": true, "Execute_priv": true}
	mariaDBColumnName    = regexp.MustCompile(`^[A-Za-z_]{1,64}$`)
	mariaDBHostName      = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,252}$`)
)

const mariaDBFirstRunRead = "SELECT CONCAT('host=', @@hostname);\n" +
	"SELECT CONCAT('col=', COLUMN_NAME) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = 'mysql' AND TABLE_NAME = 'db' ORDER BY ORDINAL_POSITION;\n" +
	"SELECT CONCAT('anon=', Host) FROM mysql.global_priv WHERE User = '';"

// mariaDBTestDatabases lists the databases the first-run grants of PUBLIC
// covered (test, and test_ followed by anything) that hold tables.
const mariaDBTestDatabases = "SELECT CONCAT('testdb=', TABLE_SCHEMA) FROM information_schema.TABLES " +
	"WHERE TABLE_SCHEMA = 'test' OR LEFT(TABLE_SCHEMA, 5) = 'test_' GROUP BY TABLE_SCHEMA ORDER BY TABLE_SCHEMA;"

// mariaDBStoredHost is the host's name as MariaDB's first-run data script
// stores it: LOWER(REPLACE(REPLACE(@@hostname, '_', '\_'), '%', '\%')).
func mariaDBStoredHost(host string) string {
	return strings.ToLower(strings.NewReplacer(`_`, `\_`, `%`, `\%`).Replace(host))
}

// mariaDBFirstRunWhere is the WHERE of the first-run db row on database (a
// SQL expression), or "" when the table's columns are not one of the two
// forms the first-run step wrote into.
func mariaDBFirstRunWhere(columns []string, database string) string {
	privileges := map[string]bool{}
	for _, column := range columns {
		switch {
		case column == "Host" || column == "Db" || column == "User":
		case strings.HasSuffix(column, "_priv") && mariaDBColumnName.MatchString(column):
			privileges[column] = true
		default:
			return ""
		}
	}
	want := map[string]bool{}
	for _, column := range mariaDBFirstRunPrivileges {
		want[column] = true
	}
	if privileges[mariaDBFirstRunLater] {
		want[mariaDBFirstRunLater] = true
	}
	if len(privileges) != len(want) {
		return ""
	}
	names := make([]string, 0, len(want))
	for column := range want {
		if !privileges[column] {
			return ""
		}
		names = append(names, column)
	}
	sort.Strings(names)
	parts := []string{"Host = ''", "User = 'PUBLIC'", "Db = " + database}
	for _, column := range names {
		value := "'Y'"
		if mariaDBFirstRunNo[column] {
			value = "'N'"
		}
		parts = append(parts, column+" = "+value)
	}
	return strings.Join(parts, " AND ")
}

// removeArchMariaDBFirstRunDefaults is the step; nil when there is nothing to
// say.
func removeArchMariaDBFirstRunDefaults(ops archMariaDBFirstRunOps) *transport.MariaDBFirstRunDefaults {
	if ops.family() != "pacman" || !ops.installed() {
		return nil
	}
	record := loadMariaDBFirstRunRecord(ops.recordPath)
	out, err := ops.exec(mariaDBFirstRunRead)
	if err != nil {
		log.Printf("mariadb first-run defaults: MariaDB did not answer; nothing was changed, the Panel's hourly round asks again: %v", err)
		record.Done = false
		saveMariaDBFirstRunRecord(ops.recordPath, record)
		return nil
	}
	var host string
	var columns, anonymous []string
	for _, raw := range strings.Split(out, "\n") {
		name, value, ok := strings.Cut(strings.TrimRight(raw, "\r"), "=")
		if !ok {
			continue
		}
		switch name {
		case "host":
			host = value
		case "col":
			columns = append(columns, value)
		case "anon":
			anonymous = append(anonymous, value)
		}
	}
	result := &transport.MariaDBFirstRunDefaults{}
	var failures []string

	// The first-run grants of PUBLIC on test and test\_% (CHAR(92) is the
	// backslash, whatever the server's escaping mode).
	grantsRemoved := false
	for _, db := range []struct{ label, sql string }{
		{"PUBLIC on test", "'test'"},
		{`PUBLIC on test\_%`, "CONCAT('test', CHAR(92), '_%')"},
	} {
		where := mariaDBFirstRunWhere(columns, db.sql)
		if where == "" {
			break
		}
		answer, err := ops.exec("DELETE FROM mysql.db WHERE " + where + ";\nSELECT CONCAT('deleted=', ROW_COUNT());")
		if err != nil {
			failures = append(failures, db.label+": "+boundedText(firstLine(answer), 160))
			continue
		}
		if strings.Contains(answer, "deleted=1") {
			result.Removed = append(result.Removed, db.label)
			grantsRemoved = true
		}
	}
	if grantsRemoved {
		record.FlushPending = true
		// The databases those grants covered that hold tables: their users
		// need a grant of their own now (names only; a failed read names
		// none).
		if answer, err := ops.exec(mariaDBTestDatabases); err == nil {
			var names []string
			for _, raw := range strings.Split(answer, "\n") {
				if name, ok := strings.CutPrefix(strings.TrimSpace(raw), "testdb="); ok && name != "" {
					names = append(names, boundedText(name, 64))
				}
			}
			if len(names) > 3 {
				result.TestMore = len(names) - 3
				names = names[:3]
			}
			result.TestDatabases = names
		}
	}
	if record.FlushPending {
		// Deleted rows take effect only once MariaDB reads its grant tables
		// again; a flush that failed is done by the next run.
		if answer, err := ops.exec("FLUSH PRIVILEGES;"); err != nil {
			failures = append(failures, "FLUSH PRIVILEGES: "+boundedText(firstLine(answer), 160))
		} else {
			record.FlushPending = false
		}
	}

	// The accounts without a name, on localhost and the host's present name,
	// as MariaDB stores them.
	stored := mariaDBStoredHost(host)
	for _, candidate := range anonymous {
		mine := strings.EqualFold(candidate, "localhost") ||
			(host != "" && mariaDBHostName.MatchString(host) && strings.EqualFold(candidate, stored))
		literal := mysqlLiteral(candidate)
		if !mine || literal == "" || strings.Contains(candidate, "`") {
			result.Left = append(result.Left, boundedText(candidate, 64))
			continue
		}
		account := "''@" + literal
		grants, err := ops.exec("SHOW GRANTS FOR " + account + ";")
		if err != nil {
			failures = append(failures, account+": its grants could not be read")
			continue
		}
		var lines []string
		for _, line := range strings.Split(grants, "\n") {
			if line = strings.TrimSpace(line); line != "" {
				lines = append(lines, line)
			}
		}
		// Anything but bare USAGE (a password, another authentication, a
		// privilege, a role, a limit) is the owner's: left, and never
		// printed (it may hold a password hash).
		if len(lines) != 1 || lines[0] != "GRANT USAGE ON *.* TO ``@`"+candidate+"`" {
			continue
		}
		if answer, err := ops.exec("DROP USER " + account + ";"); err != nil {
			failures = append(failures, account+": "+boundedText(firstLine(answer), 160))
			continue
		}
		result.Removed = append(result.Removed, account)
	}
	if len(failures) > 0 {
		result.Detail = fmt.Sprintf("MariaDB refused: %s", strings.Join(failures, "; "))
		if record.Detail != result.Detail || record.At == "" {
			record.At = mariaDBFirstRunTime(ops)
		}
		result.At = record.At
	} else {
		record.At = ""
	}
	record.Detail = result.Detail
	record.Done = len(failures) == 0 && !record.FlushPending
	saveMariaDBFirstRunRecord(ops.recordPath, record)
	if len(result.Removed) == 0 && result.Detail == "" {
		return nil
	}
	if len(result.Removed) == 0 {
		// Left accounts are said only beside a removal.
		result.Left = nil
	}
	return result
}

func mariaDBFirstRunTime(ops archMariaDBFirstRunOps) string {
	now := time.Now
	if ops.now != nil {
		now = ops.now
	}
	return now().UTC().Format(time.RFC3339)
}
