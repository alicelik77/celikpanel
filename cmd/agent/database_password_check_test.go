package main

import (
	"bytes"
	"context"
	"errors"
	"net"
	"os"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgproto3"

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
func withPasswordCheckSeams(t *testing.T, signIn string, inspect func(transport.SuspensionDatabaseUser) (transport.DatabaseUserState, error)) *passwordCheckSeams {
	t.Helper()
	seen := &passwordCheckSeams{}
	savedPG, savedMaria, savedInspect := checkPGPassword, checkMariaDBPassword, inspectCheckedAccount
	checkPGPassword = func(context.Context, int, string, string, string) string {
		seen.pg++
		return signIn
	}
	checkMariaDBPassword = func(context.Context, string, string, string) string {
		seen.maria++
		return signIn
	}
	inspectCheckedAccount = func(user transport.SuspensionDatabaseUser) (transport.DatabaseUserState, error) {
		seen.inspect++
		return inspect(user)
	}
	t.Cleanup(func() {
		checkPGPassword, checkMariaDBPassword, inspectCheckedAccount = savedPG, savedMaria, savedInspect
	})
	return seen
}

func present(transport.SuspensionDatabaseUser) (transport.DatabaseUserState, error) {
	return transport.DatabaseUserState{Present: true}, nil
}

func checkRequest(engine, user, password string) transport.CheckDatabaseUserPasswordRequest {
	return transport.CheckDatabaseUserPasswordRequest{
		User:     transport.SuspensionDatabaseUser{Engine: engine, Username: user},
		Database: "shop_db", SubscriptionID: 7, DomainID: 9, Domain: "example.test", Password: password,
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
		seen := withPasswordCheckSeams(t, transport.PasswordCheckAccepted, func(transport.SuspensionDatabaseUser) (transport.DatabaseUserState, error) {
			return transport.DatabaseUserState{}, refusal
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

// An account the engine does not have answers as a wrong password does.
func TestPasswordCheckMissingAccountIsAWrongPassword(t *testing.T) {
	seen := withPasswordCheckSeams(t, transport.PasswordCheckAccepted, func(transport.SuspensionDatabaseUser) (transport.DatabaseUserState, error) {
		return transport.DatabaseUserState{Present: false}, nil
	})
	missing := checkDatabaseUserPassword(checkRequest("mysql", "gone_user", checkTestPassword))
	withPasswordCheckSeams(t, transport.PasswordCheckRefused, present)
	wrong := checkDatabaseUserPassword(checkRequest("mysql", "shop_user", checkTestPassword))
	if missing != transport.PasswordCheckRefused || wrong != missing || seen.maria != 0 {
		t.Fatalf("missing %q, wrong %q", missing, wrong)
	}
}

// The sign-in's answer is the outcome; an answer the check does not know is
// no answer; an account not read before a sign-in that worked is read after
// it, and kept only when it is not an administrator account.
func TestPasswordCheckOutcomes(t *testing.T) {
	for _, engine := range []string{"mysql", "postgresql"} {
		for _, signIn := range []string{transport.PasswordCheckAccepted, transport.PasswordCheckRefused, transport.PasswordCheckEngineDown,
			transport.PasswordCheckNotCheckable, transport.PasswordCheckNoAnswer, transport.PasswordCheckPrivileged} {
			seen := withPasswordCheckSeams(t, signIn, present)
			if got := checkDatabaseUserPassword(checkRequest(engine, "shop_user", checkTestPassword)); got != signIn || seen.inspect != 1 {
				t.Fatalf("%s %s: %q (read %d)", engine, signIn, got, seen.inspect)
			}
		}
		withPasswordCheckSeams(t, "something-new", present)
		if got := checkDatabaseUserPassword(checkRequest(engine, "shop_user", checkTestPassword)); got != transport.PasswordCheckNoAnswer {
			t.Fatalf("%s unknown: %q", engine, got)
		}
		// Not read before (the engine stopped for the administrator's reading):
		// a refused sign-in is refused; an accepted one is read again.
		for _, c := range []struct {
			after error
			want  string
		}{
			{nil, transport.PasswordCheckAccepted},
			{errSuspensionDatabaseUserPrivileged, transport.PasswordCheckPrivileged},
			{errors.New("engine not readable"), transport.PasswordCheckNoAnswer},
		} {
			reads := 0
			seen := withPasswordCheckSeams(t, transport.PasswordCheckAccepted, func(transport.SuspensionDatabaseUser) (transport.DatabaseUserState, error) {
				reads++
				if reads == 1 {
					return transport.DatabaseUserState{}, errors.New("engine not readable")
				}
				return transport.DatabaseUserState{Present: c.after == nil}, c.after
			})
			if got := checkDatabaseUserPassword(checkRequest(engine, "shop_user", checkTestPassword)); got != c.want || seen.inspect != 2 {
				t.Fatalf("%s after %v: %q (read %d)", engine, c.after, got, seen.inspect)
			}
		}
	}
	// The MariaDB check runs as the site's account, as a load does.
	var siteUser string
	saved := checkMariaDBPassword
	checkMariaDBPassword = func(_ context.Context, account, _, _ string) string {
		siteUser = account
		return transport.PasswordCheckRefused
	}
	defer func() { checkMariaDBPassword = saved }()
	withInspect := inspectCheckedAccount
	inspectCheckedAccount = present
	defer func() { inspectCheckedAccount = withInspect }()
	checkDatabaseUserPassword(checkRequest("mysql", "shop_user", checkTestPassword))
	if siteUser != databaseLoadSiteUser(7, 9, "example.test") {
		t.Fatalf("ran as %q", siteUser)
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
		{live, "ERROR 1698 (28000): Access denied for user 'shop_user'@'localhost'\n", transport.PasswordCheckRefused},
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
