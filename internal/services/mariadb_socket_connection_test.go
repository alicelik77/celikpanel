package services

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// Lab, 1 Dec 2026 (Ubuntu 24.04, MariaDB 10.11.14): with CelikPanel's own
// remote database access on and MariaDB's host name lookup off
// (skip-name-resolve), the panel's client connected over TCP to `localhost`,
// arrived from ::1, no longer matched celikpanel_admin@localhost and was
// refused with ERROR 1130 - which its client reported inside ERROR 2002 and
// the panel read as "nothing answered". These are the client's own words from
// that server (evidence o1-diag.txt).
//
// Laboratuvar, 1 Ara 2026: ad çözümlemesi kapalıyken TCP istemcisi ::1'den
// geldi ve celikpanel_admin@localhost ile eşleşmedi (ERROR 1130).
const (
	labHostRefusedTLSv6 = "ERROR 2002 (HY000): Received error packet before completion of TLS handshake. The authenticity of the following error cannot be verified: 1130 - Host '::1' is not allowed to connect to this MariaDB server"
	labHostRefusedTLSv4 = "ERROR 2002 (HY000): Received error packet before completion of TLS handshake. The authenticity of the following error cannot be verified: 1130 - Host '127.0.0.1' is not allowed to connect to this MariaDB server"
	labHostRefusedPlain = "ERROR 1130 (HY000): Host '127.0.0.1' is not allowed to connect to this MariaDB server"
)

// clientFileOf writes the driver's client option file and returns its text.
func clientFileOf(t *testing.T, config DriverConfig) string {
	t.Helper()
	cmd, cleanup, err := NewMariaDBDriver(config).mysqlCommand(context.Background(), `SELECT 1;`)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(cleanup)
	content, err := os.ReadFile(strings.TrimPrefix(cmd.Args[1], `--defaults-extra-file=`))
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

func clientFileLines(content string) map[string]bool {
	lines := map[string]bool{}
	for _, line := range strings.Split(content, "\n") {
		lines[strings.TrimSpace(line)] = true
	}
	return lines
}

// CelikPanel's own account on the machine's own MariaDB goes through the
// socket, where it arrives as `localhost` whether host name lookup is on or
// off; the port does not apply to a socket and is not written.
func TestMariaDBOwnAccountOnThisMachineConnectsThroughTheSocket(t *testing.T) {
	for _, config := range []DriverConfig{
		{Host: `localhost`, Port: 3306, Username: `celikpanel_admin`, Password: `p`},
		{Host: `localhost`, Port: 0, Username: `celikpanel_admin`, Password: `p`},
		{Host: ` LocalHost `, Port: 3306, Username: `celikpanel_admin`, Password: `p`},
	} {
		lines := clientFileLines(clientFileOf(t, config))
		for _, want := range []string{`protocol=socket`, `host="localhost"`, `user="celikpanel_admin"`} {
			if !lines[want] {
				t.Errorf(`%+v: client file lacks %q`, config.Host, want)
			}
		}
		for line := range lines {
			if line == `protocol=tcp` || strings.HasPrefix(line, `port=`) {
				t.Errorf(`%q:%d: client file still says %q`, config.Host, config.Port, line)
			}
		}
	}
}

// Every other record keeps the TCP connection to exactly what it names, as
// before this correction.
func TestMariaDBOtherRecordsKeepTheirTCPConnection(t *testing.T) {
	for _, c := range []struct {
		config   DriverConfig
		host     string
		port     string
		whatItIs string
	}{
		{DriverConfig{Host: `127.0.0.1`, Port: 3306, Username: `celikpanel_admin`}, `127.0.0.1`, `3306`, `an address on this machine`},
		{DriverConfig{Host: `::1`, Port: 3306, Username: `celikpanel_admin`}, `::1`, `3306`, `an IPv6 address on this machine`},
		{DriverConfig{Host: `localhost`, Port: 3307, Username: `celikpanel_admin`}, `localhost`, `3307`, `a second instance on another port`},
		{DriverConfig{Host: `localhost`, Port: 3306, Username: `shop_admin`}, `localhost`, `3306`, `an account an administrator registered`},
		{DriverConfig{Host: `localhost`, Port: 3306}, `localhost`, `3306`, `a record from before R-057 (root)`},
		{DriverConfig{Host: `db.internal`, Port: 3306, Username: `celikpanel_admin`}, `db.internal`, `3306`, `another machine`},
	} {
		lines := clientFileLines(clientFileOf(t, c.config))
		for _, want := range []string{`protocol=tcp`, `host="` + c.host + `"`, `port=` + c.port} {
			if !lines[want] {
				t.Errorf(`%s: client file lacks %q`, c.whatItIs, want)
			}
		}
		if lines[`protocol=socket`] {
			t.Errorf(`%s: moved to the socket`, c.whatItIs)
		}
	}
}

// fakeLabMariaDB is a `mysql` client standing in for the lab's server: a TCP
// connection is refused with the lab's own words, a socket connection answers
// the driver's questions. It records which way each call connected.
func fakeLabMariaDB(t *testing.T) (log string) {
	t.Helper()
	if runtime.GOOS == `windows` {
		t.Skip(`the fake mysql client is a shell script`)
	}
	dir := t.TempDir()
	log = filepath.Join(dir, `connections.log`)
	script := "#!/bin/sh\n" +
		"file=${1#--defaults-extra-file=}\n" +
		"input=$(cat)\n" +
		"if grep -qx 'protocol=tcp' \"$file\"; then echo tcp >> " + log + "; echo \"" + labHostRefusedTLSv6 + "\" >&2; exit 1; fi\n" +
		"if grep -qx 'protocol=socket' \"$file\"; then echo socket >> " + log + "; else echo default >> " + log + "; fi\n" +
		"case \"$input\" in\n" +
		"*\"CONCAT('version='\"*) echo 'version=10.11.14-MariaDB' ;;\n" +
		"*\"CONCAT('v='\"*) echo 'v=10.11.14-MariaDB' ;;\n" +
		"*\"CONCAT('n=', COUNT(*)) FROM mysql.db\"*) echo 'n=1' ;;\n" +
		"*\"CONCAT('n='\"*) echo 'n=0' ;;\n" +
		"*'SHOW DATABASES'*) printf 'Database\\nshop\\n' ;;\n" +
		"*'SELECT User FROM mysql.user'*) printf 'User\\nshop_u\\n' ;;\n" +
		"*'SELECT Host FROM mysql.user'*) printf 'Host\\n' ;;\n" +
		"*'SELECT max_statement_time'*) printf 'max_statement_time\\n0.000000\\n' ;;\n" +
		"esac\n"
	if err := os.WriteFile(filepath.Join(dir, `mysql`), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv(`PATH`, dir+string(os.PathListSeparator)+os.Getenv(`PATH`))
	return log
}

// Every driver call the panel makes reaches the lab's server: each goes
// through the one client launcher, and with the socket each answers. Before
// this correction every one of them was refused (ERROR 1130 over TCP).
func TestMariaDBDriverCallsReachAServerWithNameLookupOff(t *testing.T) {
	log := fakeLabMariaDB(t)
	driver := NewMariaDBDriver(DriverConfig{Host: `localhost`, Port: 3306, Username: `celikpanel_admin`, Password: `p`, Type: `mariadb`})
	calls := map[string]func() error{
		`TestConnection`: driver.TestConnection,
		`ServerVersion`:  func() error { _, err := driver.ServerVersion(); return err },
		`CreateDatabase`: func() error { return driver.CreateDatabase(`shop`) },
		`DatabaseIdentity`: func() error {
			_, _, err := driver.DatabaseIdentity(`shop`)
			return err
		},
		`ListDatabases`:          func() error { _, err := driver.ListDatabases(); return err },
		`CreateUser`:             func() error { return driver.CreateUser(`shop_u`, `Pass-12345`) },
		`GrantPrivileges`:        func() error { return driver.GrantPrivileges(`shop`, `shop_u`, `ALL`) },
		`ChangePassword`:         func() error { return driver.ChangePassword(`shop_u`, `Pass-67890`) },
		`ListUsers`:              func() error { _, err := driver.ListUsers(); return err },
		`SetUserConnectionLimit`: func() error { return driver.SetUserConnectionLimit(`shop_u`, 15) },
		`ReadUserRoleSettings`:   func() error { _, err := driver.ReadUserRoleSettings(`shop_u`); return err },
		`SetUserRoleSetting`:     func() error { return driver.SetUserRoleSetting(`shop_u`, RoleKeyStatementSeconds, 30) },
		`RevokePrivileges`:       func() error { return driver.RevokePrivileges(`shop`, `shop_u`) },
		`DeleteUser`:             func() error { return driver.DeleteUser(`shop_u`) },
		`DeleteDatabase`:         func() error { return driver.DeleteDatabase(`shop`) },
	}
	for name, call := range calls {
		if err := call(); err != nil {
			t.Errorf(`%s: %v (refusal %d)`, name, err, ClassifyDatabaseEngineRefusal(err))
		}
	}
	data, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	for _, way := range strings.Fields(string(data)) {
		if way != `socket` {
			t.Fatalf(`a call connected by %q, not the socket:\n%s`, way, data)
		}
	}
}

// A record that still connects over TCP (here an address an administrator
// registered) and is refused that way is named for what happened: the engine
// answered and refused the address - not "nothing answered".
func TestMariaDBHostRefusalTravelsFromTheClient(t *testing.T) {
	fakeLabMariaDB(t)
	driver := NewMariaDBDriver(DriverConfig{Host: `::1`, Port: 3306, Username: `celikpanel_admin`, Password: `p`})
	err := driver.TestConnection()
	if err == nil {
		t.Fatal(`a TCP connection the fake server refuses succeeded`)
	}
	if got := ClassifyDatabaseEngineRefusal(err); got != DatabaseEngineRefusalHostNotAllowed {
		t.Fatalf(`classification = %d, want %d (host not allowed)`, got, DatabaseEngineRefusalHostNotAllowed)
	}
	if strings.Contains(err.Error(), `not allowed`) {
		t.Fatalf(`the client's own text travelled: %q`, err.Error())
	}
}
