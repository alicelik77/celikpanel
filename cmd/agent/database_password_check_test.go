package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"os"
	"os/user"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgproto3"

	"github.com/alicelik/celikpanel/internal/sitesandbox"
	"github.com/alicelik/celikpanel/internal/transport"
)

// The check of a database user's current password (database_password_check.go).
// The engines are stand-ins: a PostgreSQL server speaking the protocol on a
// loopback port, and the MariaDB client's answers as text. Test values only:
// no value here looks like a real password, and none is printed.

const checkTestPassword = "check-test-value-1"

type passwordCheckSeams struct {
	pg, maria, inspect int
}

// withPasswordCheckSeams replaces the sign-ins and the reading for one test.
func withPasswordCheckSeams(t *testing.T, signIn string, inspect func(transport.SuspensionDatabaseUser) (checkedAccount, error)) *passwordCheckSeams {
	t.Helper()
	seen := &passwordCheckSeams{}
	savedPG, savedMaria, savedInspect := checkPGPassword, checkMariaDBPassword, inspectCheckedAccount
	checkPGPassword = func(context.Context, int, string, string, string) string {
		seen.pg++
		return signIn
	}
	checkMariaDBPassword = func(context.Context, string, string) string {
		seen.maria++
		return signIn
	}
	inspectCheckedAccount = func(user transport.SuspensionDatabaseUser) (checkedAccount, error) {
		seen.inspect++
		return inspect(user)
	}
	t.Cleanup(func() {
		checkPGPassword, checkMariaDBPassword, inspectCheckedAccount = savedPG, savedMaria, savedInspect
	})
	return seen
}

// present: an ordinary account that signs in only with its password.
func present(transport.SuspensionDatabaseUser) (checkedAccount, error) {
	return checkedAccount{Present: true, PasswordOnly: true}, nil
}

func checkRequest(engine, user, password string) transport.CheckDatabaseUserPasswordRequest {
	return transport.CheckDatabaseUserPasswordRequest{
		User:     transport.SuspensionDatabaseUser{Engine: engine, Username: user},
		Database: "shop_db", Password: password,
	}
}

func TestPasswordCheckRefusesInputItCannotUse(t *testing.T) {
	seen := withPasswordCheckSeams(t, transport.PasswordCheckAccepted, present)
	cases := []transport.CheckDatabaseUserPasswordRequest{
		checkRequest("mysql", "shop_user", ""),
		checkRequest("mysql", "shop_user", strings.Repeat("x", transport.MaxCurrentPasswordBytes+1)),
		checkRequest("mysql", "shop_user", "check\x00value"),
		checkRequest("mysql", "shop_user", "check\xffvalue"),
		checkRequest("mysql", "shop user", checkTestPassword),
		checkRequest("mysql", "shop_user;drop", checkTestPassword),
		checkRequest("oracle", "shop_user", checkTestPassword),
		checkRequest("postgresql", "shop_user", checkTestPassword),
	}
	cases[len(cases)-1].Database = "bad name"
	negative := checkRequest("postgresql", "shop_user", checkTestPassword)
	negative.User.Port = -1
	cases = append(cases, negative)
	for i, req := range cases {
		if got := checkDatabaseUserPassword(req); got != transport.PasswordCheckInvalid {
			t.Fatalf("case %d: %q", i, got)
		}
	}
	if seen.pg+seen.maria != 0 {
		t.Fatal("refused input signed in")
	}
}

// An account with rights over the whole engine is never signed in to, so the
// check never tells whether its password is right.
func TestPasswordCheckNeverSignsInAsAnAdministratorAccount(t *testing.T) {
	for _, name := range []string{"root", "postgres", "mysql", "pg_monitor", databaseAdminAccountName} {
		seen := withPasswordCheckSeams(t, transport.PasswordCheckAccepted, present)
		if got := checkDatabaseUserPassword(checkRequest("mysql", name, checkTestPassword)); got != transport.PasswordCheckPrivileged || seen.pg+seen.maria+seen.inspect != 0 {
			t.Fatalf("%s: %q, signed in %d", name, got, seen.pg+seen.maria)
		}
	}
	for _, refusal := range []error{errSuspensionDatabaseUserPrivileged, &errDatabaseAccountRefused{code: transport.DatabaseAccountRefusedPrivileged, username: "shop_admin"}} {
		seen := withPasswordCheckSeams(t, transport.PasswordCheckAccepted, func(transport.SuspensionDatabaseUser) (checkedAccount, error) {
			return checkedAccount{}, refusal
		})
		for _, engine := range []string{"mysql", "postgresql"} {
			if got := checkDatabaseUserPassword(checkRequest(engine, "shop_admin", checkTestPassword)); got != transport.PasswordCheckPrivileged {
				t.Fatalf("%s: %q", engine, got)
			}
		}
		if seen.pg+seen.maria != 0 {
			t.Fatal("an administrator account was signed in to")
		}
	}
}

// alpha.169 fix round (D8): a MariaDB name the engine has only as
// 'user'@'<another host>' is "not checkable" (not a wrong password, so the
// panel neither counts it nor keeps anything), and nothing signs in; a name
// it has for no host at all is still a wrong password. The reading is read
// only.
func TestPasswordCheckAccountForAnotherHostOnlyIsNotCheckable(t *testing.T) {
	if s := mariadbAnyHostStatement("'shop_user'"); s != "SELECT CONCAT('hosts=', COUNT(*)) FROM mysql.user WHERE User = 'shop_user';" {
		t.Fatalf("statement: %s", s)
	}
	for _, output := range []string{"", "hosts=\n", "hosts=-1\n", "hosts=1\nhosts=1\n", "hosts=x\n"} {
		if _, err := parseMariaDBAnyHost([]byte(output)); err == nil {
			t.Fatalf("%q was read", output)
		}
	}
	previous := mysqlExecStatement
	t.Cleanup(func() { mysqlExecStatement = previous })
	for hosts, want := range map[string]string{"hosts=1": transport.PasswordCheckNotCheckable, "hosts=0": transport.PasswordCheckRefused} {
		mysqlExecStatement = func(statement string) ([]byte, error) {
			switch {
			case strings.Contains(statement, "'hosts='"):
				return []byte(hosts + "\n"), nil
			case strings.Contains(statement, "'state='"):
				return []byte("state=absent\n"), nil
			}
			return nil, errors.New("unexpected statement")
		}
		seen := withPasswordCheckSeams(t, transport.PasswordCheckAccepted, inspectPasswordCheckAccount)
		if got := checkDatabaseUserPassword(checkRequest("mysql", "shop_user", checkTestPassword)); got != want || seen.maria != 0 {
			t.Fatalf("%s: %q (signed in %d), want %q", hosts, got, seen.maria, want)
		}
	}
}

// An account the engine does not have answers as a wrong password does.
func TestPasswordCheckMissingAccountIsAWrongPassword(t *testing.T) {
	seen := withPasswordCheckSeams(t, transport.PasswordCheckAccepted, func(transport.SuspensionDatabaseUser) (checkedAccount, error) {
		return checkedAccount{Present: false}, nil
	})
	missing := checkDatabaseUserPassword(checkRequest("mysql", "gone_user", checkTestPassword))
	withPasswordCheckSeams(t, transport.PasswordCheckRefused, present)
	wrong := checkDatabaseUserPassword(checkRequest("mysql", "shop_user", checkTestPassword))
	if missing != transport.PasswordCheckRefused || wrong != missing || seen.maria != 0 {
		t.Fatalf("missing %q, wrong %q", missing, wrong)
	}
}

// The sign-in's answer is the outcome; an answer the check does not know is
// no answer. When the reading before the sign-in fails for any reason but
// "privileged", nothing signs in: the engine not answering is "engine down";
// a lasting state the reading found (MySQL in MariaDB's place, no account of
// the name for 'localhost') is "not checkable" (the small last round of 14
// December 2026); anything else "no answer" (an account whose rights could
// not be read may be an administrator account). The account is read exactly
// once.
func TestPasswordCheckOutcomes(t *testing.T) {
	for _, engine := range []string{"mysql", "postgresql"} {
		for _, signIn := range []string{transport.PasswordCheckAccepted, transport.PasswordCheckRefused, transport.PasswordCheckEngineDown,
			transport.PasswordCheckNotCheckable, transport.PasswordCheckNoAnswer, transport.PasswordCheckPrivileged} {
			seen := withPasswordCheckSeams(t, signIn, present)
			if got := checkDatabaseUserPassword(checkRequest(engine, "shop_user", checkTestPassword)); got != signIn || seen.inspect != 1 || seen.pg+seen.maria != 1 {
				t.Fatalf("%s %s: %q (read %d, signed in %d)", engine, signIn, got, seen.inspect, seen.pg+seen.maria)
			}
		}
		withPasswordCheckSeams(t, "something-new", present)
		if got := checkDatabaseUserPassword(checkRequest(engine, "shop_user", checkTestPassword)); got != transport.PasswordCheckNoAnswer {
			t.Fatalf("%s unknown: %q", engine, got)
		}
		// The reading fails: the sign-in seam is never called.
		for _, c := range []struct {
			err  error
			want string
		}{
			{errCheckedAccountEngineDown, transport.PasswordCheckEngineDown},
			{errors.New("the administrator's client failed"), transport.PasswordCheckNoAnswer},
			{&errDatabaseAccountRefused{code: transport.DatabaseAccountRefusedUnsupportedEngine, username: "shop_user"}, transport.PasswordCheckNotCheckable},
			{errCheckedAccountNoLocalAccount, transport.PasswordCheckNotCheckable},
			{&errDatabaseAccountRefused{code: transport.DatabaseAccountRefusedAbsent, username: "shop_user"}, transport.PasswordCheckNoAnswer},
		} {
			seen := withPasswordCheckSeams(t, transport.PasswordCheckAccepted, func(transport.SuspensionDatabaseUser) (checkedAccount, error) {
				return checkedAccount{Present: true, PasswordOnly: true}, c.err
			})
			if got := checkDatabaseUserPassword(checkRequest(engine, "shop_user", checkTestPassword)); got != c.want || seen.inspect != 1 || seen.pg+seen.maria != 0 {
				t.Fatalf("%s reading failed with %v: %q (read %d, signed in %d)", engine, c.err, got, seen.inspect, seen.pg+seen.maria)
			}
		}
	}
}

// An account the engine lets in without a password or through a system
// account (MariaDB's account data says so) is "not checkable" without a
// sign-in.
func TestPasswordCheckNeverSignsInWhereAPasswordIsNotTheOnlyWay(t *testing.T) {
	for _, engine := range []string{"mysql", "postgresql"} {
		seen := withPasswordCheckSeams(t, transport.PasswordCheckAccepted, func(transport.SuspensionDatabaseUser) (checkedAccount, error) {
			return checkedAccount{Present: true, PasswordOnly: false}, nil
		})
		if got := checkDatabaseUserPassword(checkRequest(engine, "shop_user", checkTestPassword)); got != transport.PasswordCheckNotCheckable || seen.pg+seen.maria != 0 {
			t.Fatalf("%s: %q, signed in %d", engine, got, seen.pg+seen.maria)
		}
	}
}

// The whole check ends within one deadline: a reading that does not finish is
// not waited for and nothing signs in after it; the sign-in's own bound is
// inside the whole one.
func TestPasswordCheckEndsWithinOneDeadline(t *testing.T) {
	saved := passwordCheckDeadline
	passwordCheckDeadline = 200 * time.Millisecond
	t.Cleanup(func() { passwordCheckDeadline = saved })
	release, returned := make(chan struct{}), make(chan struct{})
	var signedIn atomic.Int32
	withPasswordCheckSeams(t, transport.PasswordCheckAccepted, func(transport.SuspensionDatabaseUser) (checkedAccount, error) {
		<-release
		defer close(returned)
		return checkedAccount{Present: true, PasswordOnly: true}, nil
	})
	checkMariaDBPassword = func(context.Context, string, string) string {
		signedIn.Add(1)
		return transport.PasswordCheckAccepted
	}
	started := time.Now()
	if got := checkDatabaseUserPassword(checkRequest("mysql", "shop_user", checkTestPassword)); got != transport.PasswordCheckNoAnswer {
		t.Fatalf("a reading past the deadline: %q", got)
	}
	if elapsed := time.Since(started); elapsed > 2*time.Second {
		t.Fatalf("the answer took %v", elapsed)
	}
	// The reading finishes late: still nothing signs in.
	close(release)
	<-returned
	time.Sleep(50 * time.Millisecond)
	if signedIn.Load() != 0 {
		t.Fatal("a sign-in followed a reading past the deadline")
	}
	// The sign-in receives the whole check's deadline (or an earlier one).
	passwordCheckDeadline = saved
	var signInDeadline time.Time
	checkMariaDBPassword = func(ctx context.Context, _, _ string) string {
		signInDeadline, _ = ctx.Deadline()
		return transport.PasswordCheckRefused
	}
	inspectCheckedAccount = present
	begun := time.Now()
	checkDatabaseUserPassword(checkRequest("mysql", "shop_user", checkTestPassword))
	if signInDeadline.IsZero() || signInDeadline.After(begun.Add(transport.CurrentPasswordCheckDeadline)) ||
		databasePasswordCheckSignIn >= transport.CurrentPasswordCheckDeadline {
		t.Fatalf("the sign-in's deadline %v is not inside the whole check's", signInDeadline.Sub(begun))
	}
}

// ---- PostgreSQL ----

// fakePG is a PostgreSQL server for one sign-in on a loopback port.
type fakePG struct {
	addr     string
	asked    atomic.Bool
	received atomic.Value
}

func startFakePG(t *testing.T, serve func(*pgproto3.Backend, *fakePG)) *fakePG {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	f := &fakePG{addr: ln.Addr().String()}
	t.Cleanup(func() { _ = ln.Close() })
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
		backend := pgproto3.NewBackend(conn, conn)
		if _, err := backend.ReceiveStartupMessage(); err != nil {
			return
		}
		serve(backend, f)
	}()
	return f
}

func (f *fakePG) port(t *testing.T) int {
	t.Helper()
	_, port, _ := net.SplitHostPort(f.addr)
	var n int
	for _, c := range port {
		n = n*10 + int(c-'0')
	}
	return n
}

// askPassword asks for the password and reads it.
func askPassword(b *pgproto3.Backend, f *fakePG) bool {
	b.Send(&pgproto3.AuthenticationCleartextPassword{})
	if b.Flush() != nil {
		return false
	}
	if err := b.SetAuthType(pgproto3.AuthTypeCleartextPassword); err != nil {
		return false
	}
	msg, err := b.Receive()
	if err != nil {
		return false
	}
	if p, ok := msg.(*pgproto3.PasswordMessage); ok {
		f.asked.Store(true)
		f.received.Store(p.Password)
		return true
	}
	return false
}

func letIn(b *pgproto3.Backend, superuser string) {
	b.Send(&pgproto3.AuthenticationOk{})
	b.Send(&pgproto3.ParameterStatus{Name: "is_superuser", Value: superuser})
	b.Send(&pgproto3.BackendKeyData{ProcessID: 1, SecretKey: 2})
	b.Send(&pgproto3.ReadyForQuery{TxStatus: 'I'})
	_ = b.Flush()
	// Read until the client signs out (Terminate) or closes.
	for {
		msg, err := b.Receive()
		if err != nil {
			return
		}
		if _, ok := msg.(*pgproto3.Terminate); ok {
			return
		}
	}
}

func refuse(b *pgproto3.Backend, code string) {
	b.Send(&pgproto3.ErrorResponse{Severity: "FATAL", Code: code, Message: "refused"})
	_ = b.Flush()
}

func TestPGPasswordCheckSignsInAndOut(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		name  string
		serve func(*pgproto3.Backend, *fakePG)
		want  string
	}{
		{"accepted", func(b *pgproto3.Backend, f *fakePG) {
			if askPassword(b, f) {
				letIn(b, "off")
			}
		}, transport.PasswordCheckAccepted},
		{"wrong password or no such role", func(b *pgproto3.Backend, f *fakePG) {
			if askPassword(b, f) {
				refuse(b, "28P01")
			}
		}, transport.PasswordCheckRefused},
		{"let in without asking", func(b *pgproto3.Backend, _ *fakePG) { letIn(b, "off") }, transport.PasswordCheckNotCheckable},
		{"a superuser", func(b *pgproto3.Backend, f *fakePG) {
			if askPassword(b, f) {
				letIn(b, "on")
			}
		}, transport.PasswordCheckPrivileged},
		{"access rules", func(b *pgproto3.Backend, _ *fakePG) { refuse(b, "28000") }, transport.PasswordCheckNotCheckable},
		{"no such database", func(b *pgproto3.Backend, f *fakePG) {
			if askPassword(b, f) {
				refuse(b, "3D000")
			}
		}, transport.PasswordCheckNotCheckable},
		{"too many connections", func(b *pgproto3.Backend, f *fakePG) {
			if askPassword(b, f) {
				refuse(b, "53300")
			}
		}, transport.PasswordCheckNoAnswer},
	}
	for _, c := range cases {
		f := startFakePG(t, c.serve)
		if got := pgPasswordCheck(ctx, f.port(t), "shop_db", "shop_user", checkTestPassword); got != c.want {
			t.Fatalf("%s: %q", c.name, got)
		}
		if received, _ := f.received.Load().(string); f.asked.Load() && received != checkTestPassword {
			t.Fatalf("%s: the engine did not receive the password typed", c.name)
		}
	}
}

func TestPGPasswordCheckEngineStoppedOrSilent(t *testing.T) {
	// Nothing listens: the engine is not running.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	_, portText, _ := net.SplitHostPort(ln.Addr().String())
	_ = ln.Close()
	port := 0
	for _, c := range portText {
		port = port*10 + int(c-'0')
	}
	if got := pgPasswordCheck(context.Background(), port, "shop_db", "shop_user", checkTestPassword); got != transport.PasswordCheckEngineDown {
		t.Fatalf("stopped: %q", got)
	}
	// Something listens and never answers: past the deadline, no answer.
	silent, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer silent.Close()
	go func() {
		conn, err := silent.Accept()
		if err == nil {
			defer conn.Close()
			time.Sleep(2 * time.Second)
		}
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	_, silentPort, _ := net.SplitHostPort(silent.Addr().String())
	port = 0
	for _, c := range silentPort {
		port = port*10 + int(c-'0')
	}
	if got := pgPasswordCheck(ctx, port, "shop_db", "shop_user", checkTestPassword); got != transport.PasswordCheckNoAnswer {
		t.Fatalf("silent: %q", got)
	}
}

func TestPGPasswordCheckFailureNames(t *testing.T) {
	refused := &net.OpError{Op: "dial", Net: "tcp", Err: os.NewSyscallError("connect", syscall.ECONNREFUSED)}
	live := context.Background()
	ended, cancel := context.WithCancel(context.Background())
	cancel()
	cases := []struct {
		ctx  context.Context
		err  error
		want string
	}{
		{live, &pgconn.PgError{Code: "28P01"}, transport.PasswordCheckRefused},
		{live, &pgconn.PgError{Code: "28000"}, transport.PasswordCheckNotCheckable},
		{live, &pgconn.PgError{Code: "42501"}, transport.PasswordCheckNotCheckable},
		{live, &pgconn.PgError{Code: "57P03"}, transport.PasswordCheckNoAnswer},
		{live, refused, transport.PasswordCheckEngineDown},
		{ended, refused, transport.PasswordCheckNoAnswer},
		{live, context.DeadlineExceeded, transport.PasswordCheckNoAnswer},
		{live, errors.New("connection reset"), transport.PasswordCheckNoAnswer},
	}
	for i, c := range cases {
		if got := pgPasswordCheckFailure(c.ctx, c.err); got != c.want {
			t.Fatalf("case %d: %q", i, got)
		}
	}
	// Only a password message marks the engine as having asked.
	var sent atomic.Bool
	var buf bytes.Buffer
	w := pgPasswordSent{w: &buf, sent: &sent}
	_, _ = w.Write([]byte{'Q', 0, 0, 0, 4})
	if sent.Load() {
		t.Fatal("a query marked the password as sent")
	}
	_, _ = w.Write([]byte{'p', 0, 0, 0, 4})
	if !sent.Load() || buf.Len() != 10 {
		t.Fatal("a password message was not marked or not passed on")
	}
}

// ---- MariaDB ----

func TestMariaDBPasswordCheckReadsOnlyWhoAnswered(t *testing.T) {
	for _, sandbox := range []bool{false, true} {
		argv := mariadbPasswordCheckArgv("/usr/bin/mariadb", sandbox, "shop_user")
		joined := strings.Join(argv, " ")
		if argv[0] != "/usr/bin/mariadb" || argv[1] != "--no-defaults" || strings.Contains(joined, "--sandbox") != sandbox ||
			!strings.Contains(joined, "--user=shop_user") || !strings.Contains(joined, "--protocol=socket") ||
			!strings.Contains(joined, "--local-infile=0") || strings.Contains(joined, "--password") || strings.Contains(joined, "--database") {
			t.Fatalf("argv %q", argv)
		}
	}
	if mariadbPasswordCheckStatement != "SELECT CURRENT_USER();\n" {
		t.Fatalf("statement %q", mariadbPasswordCheckStatement)
	}
	accounts := map[string]string{
		"shop_user@localhost\n":   transport.PasswordCheckAccepted,
		"shop_user@%":             transport.PasswordCheckAccepted,
		"@localhost\n":            transport.PasswordCheckNotCheckable,
		"other_user@localhost\n":  transport.PasswordCheckNotCheckable,
		"shop_user_2@localhost\n": transport.PasswordCheckNotCheckable,
		"":                        transport.PasswordCheckNoAnswer,
		"a@b\nc@d\n":              transport.PasswordCheckNoAnswer,
	}
	for output, want := range accounts {
		if got := mariadbCheckedAccount(output, "shop_user"); got != want {
			t.Fatalf("%q: %q", output, got)
		}
	}
	live := context.Background()
	ended, cancel := context.WithCancel(context.Background())
	cancel()
	failures := []struct {
		ctx    context.Context
		output string
		want   string
	}{
		{live, "ERROR 1045 (28000): Access denied for user 'shop_user'@'localhost' (using password: YES)\n", transport.PasswordCheckRefused},
		// 1698: the engine takes this account another way (the system
		// account): not checkable, and never counted as a wrong password.
		{live, "ERROR 1698 (28000): Access denied for user 'shop_user'@'localhost'\n", transport.PasswordCheckNotCheckable},
		{live, "ERROR 4151 (HY000): Access denied, this account is locked\n", transport.PasswordCheckNotCheckable},
		{live, "ERROR 2002 (HY000): Can't connect to local server through socket '/run/mysqld/mysqld.sock' (2)\n", transport.PasswordCheckEngineDown},
		{live, "ERROR 1040 (HY000): Too many connections\n", transport.PasswordCheckNoAnswer},
		{ended, "ERROR 1045 (28000): Access denied for user 'shop_user'@'localhost' (using password: YES)\n", transport.PasswordCheckNoAnswer},
	}
	for i, c := range failures {
		if got := mariadbPasswordCheckFailure(c.ctx, c.output); got != c.want {
			t.Fatalf("case %d: %q", i, got)
		}
	}
}

// The reading before the sign-in asks MariaDB's own account data how the
// account signs in: only one way, a password plugin, a password that is not
// empty. The engine not answering is "engine down"; an answer that cannot be
// read is an error (so nothing signs in).
func TestMariaDBSignInWayIsReadFromTheAccountData(t *testing.T) {
	statement := mariadbSignInWayStatement("'shop_user'")
	for _, part := range []string{"FROM mysql.global_priv WHERE User = 'shop_user' AND Host = 'localhost'", "JSON_EXISTS(Priv, '$.auth_or') = 0",
		"JSON_VALUE(Priv, '$.plugin') IN ('mysql_native_password', 'ed25519', 'parsec')", "IFNULL(JSON_VALUE(Priv, '$.authentication_string'), '') <> ''",
		"THEN 'password' ELSE 'other' END"} {
		if !strings.Contains(statement, part) {
			t.Fatalf("the statement lacks %q: %s", part, statement)
		}
	}
	for _, word := range []string{"UPDATE", "INSERT", "ALTER", "DELETE", "DROP", "GRANT", "SET "} {
		if strings.Contains(strings.ToUpper(statement), word) {
			t.Fatalf("the reading writes: %s", statement)
		}
	}
	for output, want := range map[string]bool{"signin=password\n": true, "signin=other\n": false} {
		if got, err := parseMariaDBSignInWay([]byte(output)); err != nil || got != want {
			t.Fatalf("%q: %v %v", output, got, err)
		}
	}
	for _, output := range []string{"", "signin=\n", "signin=maybe\n", "signin=password\nsignin=password\n", "nonsense\n"} {
		if _, err := parseMariaDBSignInWay([]byte(output)); err == nil {
			t.Fatalf("%q was read", output)
		}
	}
	// No row at all: the name has no account for 'localhost' (a lasting
	// state, "not checkable"); an answer that cannot be read is not that.
	for output, missing := range map[string]bool{"": true, "\n": true, " \n": true, "signin=\n": false, "nonsense\n": false} {
		if _, err := parseMariaDBSignInWay([]byte(output)); errors.Is(err, errCheckedAccountNoLocalAccount) != missing {
			t.Fatalf("%q: %v", output, err)
		}
	}

	previous := mysqlExecStatement
	t.Cleanup(func() { mysqlExecStatement = previous })
	cases := []struct {
		name          string
		state, signIn string
		signInErr     bool
		hosts         string
		want          checkedAccount
		wantErr       error
		privileged    bool
	}{
		{name: "a password only", state: "state=open", signIn: "signin=password", want: checkedAccount{Present: true, PasswordOnly: true}},
		{name: "also the system account", state: "state=open", signIn: "signin=other", want: checkedAccount{Present: true}},
		{name: "absent", state: "state=absent", hosts: "hosts=0", want: checkedAccount{}},
		// alpha.169 fix round (D8): 'user'@'<another host>' only.
		{name: "only for another host", state: "state=absent", hosts: "hosts=1", wantErr: errCheckedAccountNoLocalAccount},
		{name: "hosts unreadable", state: "state=absent", hosts: "nonsense", wantErr: errors.New("any")},
		{name: "privileged", state: "state=privileged", privileged: true},
		{name: "engine stopped", state: "ERROR 2002 (HY000): Can't connect to local server through socket '/run/mysqld/mysqld.sock' (2)", wantErr: errCheckedAccountEngineDown},
		{name: "stopped before the second read", state: "state=open", signIn: "ERROR 2002 (HY000): Can't connect to local server through socket '/run/mysqld/mysqld.sock' (2)", signInErr: true, wantErr: errCheckedAccountEngineDown},
		{name: "unreadable", state: "state=open", signIn: "nonsense", wantErr: errors.New("any")},
		{name: "no account for localhost", state: "state=open", signIn: "", wantErr: errCheckedAccountNoLocalAccount},
	}
	for _, c := range cases {
		mysqlExecStatement = func(statement string) ([]byte, error) {
			switch {
			case strings.Contains(statement, "'hosts='"):
				return []byte(c.hosts + "\n"), nil
			case strings.Contains(statement, "'signin='"):
				if c.signInErr {
					return []byte(c.signIn), errors.New("exit status 1")
				}
				return []byte(c.signIn + "\n"), nil
			case strings.Contains(statement, "'state='"):
				if !strings.HasPrefix(c.state, "state=") {
					return []byte(c.state), errors.New("exit status 1")
				}
				return []byte(c.state + "\n"), nil
			}
			return []byte(c.state), errors.New("exit status 1")
		}
		got, err := inspectPasswordCheckAccount(transport.SuspensionDatabaseUser{Engine: "mysql", Username: "shop_user"})
		switch {
		case c.privileged:
			if !checkedAccountPrivileged(err) {
				t.Fatalf("%s: %v", c.name, err)
			}
		case c.wantErr == errCheckedAccountEngineDown, c.wantErr == errCheckedAccountNoLocalAccount:
			if !errors.Is(err, c.wantErr) {
				t.Fatalf("%s: %v", c.name, err)
			}
		case c.wantErr != nil:
			if err == nil || errors.Is(err, errCheckedAccountEngineDown) || errors.Is(err, errCheckedAccountNoLocalAccount) {
				t.Fatalf("%s: %v %+v", c.name, err, got)
			}
		default:
			if err != nil || got != c.want {
				t.Fatalf("%s: %+v %v", c.name, got, err)
			}
		}
	}
}

// The MariaDB client of a check runs as the panel's own service account,
// whatever the database's site: never a hosting account, never "nobody",
// never root. Where that account cannot be found or is not a system account,
// nothing runs. The password is in no argument.
func TestMariaDBPasswordCheckRunsAsThePanelsOwnAccount(t *testing.T) {
	accounts := map[string]*user.User{
		sitesandbox.DBManagerPanelAccount: {Username: sitesandbox.DBManagerPanelAccount, Uid: "998", Gid: "988", HomeDir: "/var/lib/celikpanel"},
		"site_shop":                       {Username: "site_shop", Uid: "5001", Gid: "5001", HomeDir: "/var/www/celikpanel/sites/shop.test"},
		"nobody":                          {Username: "nobody", Uid: "65534", Gid: "65534", HomeDir: "/nonexistent"},
	}
	savedLookup, savedRun, savedClient, savedSite := lookupPasswordCheckAccount, runPasswordCheckClient, mariadbClient, databaseLoadSiteUser
	t.Cleanup(func() {
		lookupPasswordCheckAccount, runPasswordCheckClient, mariadbClient, databaseLoadSiteUser = savedLookup, savedRun, savedClient, savedSite
	})
	lookupPasswordCheckAccount = func(name string) (*user.User, error) {
		if account, ok := accounts[name]; ok {
			return account, nil
		}
		return nil, user.UnknownUserError(name)
	}
	mariadbClient = func() (string, bool) { return "/usr/bin/mariadb", true }
	var ran []passwordCheckAccount
	var argvs [][]string
	var envs [][]string
	runPasswordCheckClient = func(_ context.Context, account passwordCheckAccount, argv []string, env []string, _ io.Reader) (string, error) {
		ran, argvs, envs = append(ran, account), append(argvs, argv), append(envs, env)
		return "shop_user@localhost", nil
	}
	inspect := inspectCheckedAccount
	inspectCheckedAccount = present
	t.Cleanup(func() { inspectCheckedAccount = inspect })
	// A domain with hosting (the site's account exists) and one without
	// (the load's fallback, "nobody").
	for _, site := range []string{"site_shop", "nobody"} {
		databaseLoadSiteUser = func(int, int, string) string { return site }
		if got := checkDatabaseUserPassword(checkRequest("mysql", "shop_user", checkTestPassword)); got != transport.PasswordCheckAccepted {
			t.Fatalf("%s: %q", site, got)
		}
	}
	if len(ran) != 2 {
		t.Fatalf("ran %d times", len(ran))
	}
	for i, account := range ran {
		if account.Name != sitesandbox.DBManagerPanelAccount || account.UID != 998 || account.GID != 988 {
			t.Fatalf("run %d as %+v", i, account)
		}
		if strings.Contains(strings.Join(argvs[i], " "), checkTestPassword) {
			t.Fatal("the password is in an argument")
		}
		if len(envs[i]) != 1 || envs[i][0] != "MYSQL_PWD="+checkTestPassword {
			t.Fatalf("the environment given: %d entries", len(envs[i]))
		}
	}
	// Not found, root, a hosting account's uid, "nobody", root's group: not
	// checkable (a lasting state of the server, not an answer that did not
	// come; the small last round of 14 December 2026), and nothing runs.
	for _, bad := range []*user.User{
		nil,
		{Username: "celikpanel", Uid: "0", Gid: "988"},
		{Username: "celikpanel", Uid: "1000", Gid: "1000"},
		{Username: "celikpanel", Uid: "65534", Gid: "65534"},
		{Username: "celikpanel", Uid: "998", Gid: "0"},
	} {
		accounts[sitesandbox.DBManagerPanelAccount] = bad
		if bad == nil {
			delete(accounts, sitesandbox.DBManagerPanelAccount)
		}
		before := len(ran)
		if got := mariadbPasswordCheck(context.Background(), "shop_user", checkTestPassword); got != transport.PasswordCheckNotCheckable || len(ran) != before {
			t.Fatalf("%+v: %q, ran %d", bad, got, len(ran)-before)
		}
	}
}

// The RPC answers one outcome and never the password.
func TestPasswordCheckRPCAnswersOnlyTheOutcome(t *testing.T) {
	withPasswordCheckSeams(t, transport.PasswordCheckRefused, present)
	req := checkRequest("mysql", "shop_user", checkTestPassword)
	var resp transport.CheckDatabaseUserPasswordResponse
	if err := (&Agent{}).CheckDatabaseUserPasswordV1(&req, &resp); err != nil || resp.Outcome != transport.PasswordCheckRefused {
		t.Fatalf("%v %q", err, resp.Outcome)
	}
	if !transport.PasswordCheckOutcome(resp.Outcome) || transport.PasswordCheckOutcome("") || transport.PasswordCheckOutcome(checkTestPassword) {
		t.Fatal("the outcome list")
	}
	if err := (&Agent{}).CheckDatabaseUserPasswordV1(nil, &resp); err == nil {
		t.Fatal("a missing request was answered")
	}
}
