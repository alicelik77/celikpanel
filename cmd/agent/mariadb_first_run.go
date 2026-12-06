package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/alicelik/celikpanel/internal/transport"
)

// MariaDB's first-run sample accounts and grants on Arch (6 Dec 2026; the
// side doors step, side_doors.go). CelikPanel runs mariadb-install-db itself
// on the pacman family (service_prepare.go) and tells it --skip-test-db. The
// sample part of the first-run step (MariaDB's scripts/mariadb_test_db.sql,
// the same in 10.11, 11.4, 11.8, 12.0 and main apart from the db table's
// columns) is:
//
//   - the accounts without a name, ''@'localhost' and ''@'<the host's name>';
//   - two rows of mysql.db for the role PUBLIC (Host ''), on the databases
//     `test` and `test\_%`, with every privilege 'Y' except Grant_priv,
//     Alter_routine_priv and Execute_priv ('N'): twenty privilege columns in
//     10.11, twenty-one from 11.x (Show_create_routine_priv, 'Y').
//
// This step removes exactly those, only where they are exactly as written:
// an account without a name is dropped only when SHOW GRANTS says nothing of
// it but USAGE (no password, no other authentication, no privilege, no role,
// no limit), and only for 'localhost' and the host's present name; a db row
// is deleted only by a statement whose WHERE names every column with its
// first-run value, so a row the owner changed is never matched. No database
// is dropped (the `test` database stays, reachable by no one but the
// accounts the owner grants it to), no other account is touched. A second
// run finds nothing. Other families, or no MariaDB data directory: nothing
// runs. MariaDB not answering: nothing is changed, and the next start asks
// again.
//
// Arch'ta MariaDB'nin ilk kurulumunun yazdığı adsız hesaplar ve PUBLIC'in
// test yetkileri, tam yazıldığı gibiyse kaldırılır; hiçbir veritabanı
// silinmez, sahibin hesabına dokunulmaz.

type archMariaDBFirstRunOps struct {
	family    func() string
	installed func() bool
	// exec runs statements as root over the socket and returns what the
	// client printed (--batch --skip-column-names).
	exec func(statement string) (string, error)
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
	}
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
	mariaDBHostName      = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9.-]{0,252}$`)
)

const mariaDBFirstRunRead = "SELECT CONCAT('host=', @@hostname);\n" +
	"SELECT CONCAT('col=', COLUMN_NAME) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = 'mysql' AND TABLE_NAME = 'db' ORDER BY ORDINAL_POSITION;\n" +
	"SELECT CONCAT('anon=', Host) FROM mysql.global_priv WHERE User = '';"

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
	out, err := ops.exec(mariaDBFirstRunRead)
	if err != nil {
		log.Printf("mariadb first-run defaults: MariaDB did not answer; nothing was changed, the next start asks again: %v", err)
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
		}
	}
	if len(result.Removed) > 0 {
		if answer, err := ops.exec("FLUSH PRIVILEGES;"); err != nil {
			failures = append(failures, "FLUSH PRIVILEGES: "+boundedText(firstLine(answer), 160))
		}
	}

	// The accounts without a name, on localhost and the host's present name.
	hosts := []string{"localhost"}
	if host != "" && host != "localhost" && mariaDBHostName.MatchString(host) {
		hosts = append(hosts, host)
	}
	for _, candidate := range hosts {
		if !containsString(anonymous, candidate) {
			continue
		}
		account := "''@'" + candidate + "'"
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
	}
	if len(result.Removed) == 0 && result.Detail == "" {
		return nil
	}
	return result
}
