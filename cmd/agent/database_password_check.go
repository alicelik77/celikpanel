package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os/user"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgproto3"

	"github.com/alicelik/celikpanel/internal/hostcmd"
	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/sitesandbox"
	"github.com/alicelik/celikpanel/internal/transport"
)

// The check of a database user's current password ("Enter current password",
// design docs/DBMANAGER-JOIN-DESIGN.md G.3). The Agent signs in to the local
// engine as the user, with the password, and signs out again:
//   - PostgreSQL: the load's sign-in as the database's own role over loopback
//     TCP (pgDatabaseUserConfig), naming the user's database, and nothing
//     after it. The engine must have asked for the password: a sign-in the
//     engine let in without asking (its access rules trust the address)
//     proves nothing and is "not checkable".
//   - MariaDB: the client over the server's socket (no option file,
//     --sandbox where the client has it), run as the panel's own service
//     account and never as a hosting account or "nobody"
//     (runPasswordCheckClient), the password in MYSQL_PWD, and one fixed
//     statement that reads only which account answered
//     (SELECT CURRENT_USER()). Another account answering (an anonymous one)
//     is "not checkable".
//
// Before any sign-in the Agent reads, as the engine's administrator and read
// only, whether the account exists, whether it has rights over the whole
// engine (the inspection a password change makes, suspension_database.go),
// and on MariaDB how the engine lets it in. An administrator account is never
// signed in to; an account the engine lets in without a password or through
// a system account is "not checkable" without a sign-in; and when that
// reading cannot be made, nothing signs in at all. The whole check ends
// within transport.CurrentPasswordCheckDeadline.
//
// The check runs no statement that changes anything, creates nothing, and
// takes no lock. The password is never logged, never returned, never in an
// argument and never part of an error; the answer is one outcome.
//
// Şu anki parolanın denetimi: Ajan kullanıcı olarak oturum açar ve kapatır;
// hiçbir şeyi değiştirmez. MariaDB istemcisi panelin kendi hizmet hesabıyla
// çalışır, asla bir barındırma hesabıyla ya da "nobody" ile değil. Hesap önce
// yönetici olarak okunur; okunamazsa oturum açılmaz. Parola günlüğe yazılmaz,
// geri gönderilmez.

// databasePasswordCheckSignIn bounds the sign-in itself: the time the tool
// gives its sign-in to the database at registration (design C.3 step 4). The
// whole check, the reading included, ends at passwordCheckDeadline first.
const databasePasswordCheckSignIn = 10 * time.Second

// Seams for tests.
var (
	checkPGPassword      = pgPasswordCheck
	checkMariaDBPassword = mariadbPasswordCheck
	// inspectCheckedAccount is the reading made as the engine's administrator
	// before any sign-in, read only.
	inspectCheckedAccount = inspectPasswordCheckAccount
	// passwordCheckDeadline is transport.CurrentPasswordCheckDeadline; a test
	// shortens it.
	passwordCheckDeadline = transport.CurrentPasswordCheckDeadline
)

// CheckDatabaseUserPasswordV1 checks one local database user's current
// password by signing in as it. It answers one outcome and nothing else.
func (a *Agent) CheckDatabaseUserPasswordV1(
	req *transport.CheckDatabaseUserPasswordRequest,
	resp *transport.CheckDatabaseUserPasswordResponse,
) error {
	if req == nil || resp == nil {
		return errors.New("password check request and response are required")
	}
	*resp = transport.CheckDatabaseUserPasswordResponse{Outcome: checkDatabaseUserPassword(*req)}
	return nil
}

// checkDatabaseUserPassword is the check, bounded as a whole: the answer
// comes within passwordCheckDeadline, and when it is not known by then the
// answer is "no answer" and the deferred cancel ends any sign-in still
// running (its process group is killed, the PostgreSQL connection dropped).
func checkDatabaseUserPassword(req transport.CheckDatabaseUserPasswordRequest) string {
	ctx, cancel := context.WithTimeout(context.Background(), passwordCheckDeadline)
	defer cancel()
	answer := make(chan string, 1)
	go func() { answer <- checkDatabaseUserPasswordWithin(ctx, req) }()
	select {
	case outcome := <-answer:
		return outcome
	case <-ctx.Done():
		return transport.PasswordCheckNoAnswer
	}
}

// checkDatabaseUserPasswordWithin is the check itself; every sign-in it
// starts ends with ctx.
func checkDatabaseUserPasswordWithin(ctx context.Context, req transport.CheckDatabaseUserPasswordRequest) string {
	password := req.Password
	if password == "" || len(password) > transport.MaxCurrentPasswordBytes || strings.ContainsRune(password, 0) || !utf8.ValidString(password) {
		return transport.PasswordCheckInvalid
	}
	if services.ValidateSQLIdentifier(req.User.Username) != nil || req.User.Port < 0 {
		return transport.PasswordCheckInvalid
	}
	// The engine's and CelikPanel's own accounts are never checked or kept.
	if suspensionReservedDatabaseUser(req.User.Username) {
		return transport.PasswordCheckPrivileged
	}
	switch req.User.Engine {
	case "mysql":
	case "postgresql":
		// The sign-in names the user's database (the load's own sign-in).
		if services.ValidateSQLIdentifier(req.Database) != nil {
			return transport.PasswordCheckInvalid
		}
	default:
		return transport.PasswordCheckInvalid
	}
	// First, read only, whether the account exists, whether it has rights over
	// the whole engine and how the engine lets it in. Nothing signs in unless
	// this reading answered: an account whose rights could not be read may be
	// an administrator account, and a sign-in would then tell whether its
	// password is right. An account the engine does not have is the answer of
	// a wrong password.
	account, err := inspectCheckedAccount(req.User)
	switch {
	case checkedAccountPrivileged(err):
		return transport.PasswordCheckPrivileged
	case errors.Is(err, errCheckedAccountEngineDown):
		return transport.PasswordCheckEngineDown
	case checkedAccountNotCheckable(err):
		// A known, lasting state that waiting does not change (the small
		// last round of 14 December 2026): nothing signs in.
		return transport.PasswordCheckNotCheckable
	case err != nil:
		return transport.PasswordCheckNoAnswer
	case !account.Present:
		return transport.PasswordCheckRefused
	case !account.PasswordOnly:
		// The engine lets this account in without a password, or through a
		// system account as well: a sign-in would prove nothing.
		return transport.PasswordCheckNotCheckable
	}
	if ctx.Err() != nil {
		return transport.PasswordCheckNoAnswer
	}
	signIn, cancel := context.WithTimeout(ctx, databasePasswordCheckSignIn)
	defer cancel()
	var outcome string
	switch req.User.Engine {
	case "postgresql":
		port := req.User.Port
		if port == 0 {
			if resolved, err := resolvePGStatementPort(0); err == nil {
				port = resolved
			}
		}
		outcome = checkPGPassword(signIn, port, req.Database, req.User.Username, password)
	case "mysql":
		outcome = checkMariaDBPassword(signIn, req.User.Username, password)
	}
	if !transport.PasswordCheckOutcome(outcome) {
		return transport.PasswordCheckNoAnswer
	}
	return outcome
}

// checkedAccountPrivileged: the reading found an account with rights over
// the whole engine.
func checkedAccountPrivileged(err error) bool {
	return err != nil && (errors.Is(err, errSuspensionDatabaseUserPrivileged) ||
		databaseAccountRefusalOf(err) == transport.DatabaseAccountRefusedPrivileged)
}

// checkedAccountNotCheckable: the reading found a lasting state in which the
// check cannot be made here: MySQL in MariaDB's place (the check supports
// MariaDB only), or a name with no 'user'@'localhost' account (the account a
// sign-in over the socket names; the name exists for another host only).
func checkedAccountNotCheckable(err error) bool {
	return err != nil && (errors.Is(err, errCheckedAccountNoLocalAccount) ||
		databaseAccountRefusalOf(err) == transport.DatabaseAccountRefusedUnsupportedEngine)
}

// ---- The reading before the sign-in ----

// checkedAccount is what the reading before the sign-in found.
type checkedAccount struct {
	// Present: the engine has the account.
	Present bool
	// PasswordOnly: the engine lets the account in only with a password that
	// is not empty. MariaDB answers it from its account data
	// (mariadbSignInWayStatement); PostgreSQL answers it at the sign-in,
	// where a sign-in the engine let in without asking for the password is
	// "not checkable" (pgPasswordCheck), so the reading leaves it true.
	PasswordOnly bool
}

// errCheckedAccountEngineDown: the reading showed that nothing answers at
// the engine.
var errCheckedAccountEngineDown = errors.New("nothing answered at this server's database engine")

// errCheckedAccountNoLocalAccount: MariaDB has the name, but no account of
// it for 'localhost', the host a sign-in over the socket names.
var errCheckedAccountNoLocalAccount = errors.New("the database engine has no account of this name for this server's own sign-ins")

// inspectPasswordCheckAccount reads the account as the engine's
// administrator, read only (the password change's inspection, then on
// MariaDB how the engine lets the account in).
func inspectPasswordCheckAccount(target transport.SuspensionDatabaseUser) (checkedAccount, error) {
	run, statements, err := prepareSuspensionDatabaseUser(target)
	if err != nil {
		return checkedAccount{}, err
	}
	unreachable := false
	watched := func(statement string) ([]byte, error) {
		output, err := run(statement)
		if err != nil && services.ClassifyDatabaseEngineRefusal(errors.New(hostcmd.Diagnostic(output, err))) == services.DatabaseEngineRefusalUnreachable {
			unreachable = true
		}
		return output, err
	}
	state, err := readSuspensionDatabaseUserState(watched, statements)
	switch {
	case err != nil && checkedAccountPrivileged(err):
		return checkedAccount{}, err
	case err != nil && unreachable:
		return checkedAccount{}, errCheckedAccountEngineDown
	case err != nil:
		return checkedAccount{}, err
	case !state.Present && target.Engine != "mysql":
		return checkedAccount{}, nil
	}
	if target.Engine != "mysql" {
		return checkedAccount{Present: true, PasswordOnly: true}, nil
	}
	literal, err := services.QuoteMySQLStringLiteral(target.Username)
	if err != nil {
		return checkedAccount{}, err
	}
	if !state.Present {
		// alpha.169 fix round (D8): the reading above looks at
		// 'user'@'localhost' only. A name the engine has for another host
		// only is not a wrong password: no sign-in here would name it, so it
		// is "not checkable" and never counted as a try.
		output, err := watched(mariadbAnyHostStatement(literal))
		switch {
		case err != nil && unreachable:
			return checkedAccount{}, errCheckedAccountEngineDown
		case err != nil:
			return checkedAccount{}, hostcmd.Fail("whether the database account exists for another host could not be read", output, err, databaseClientMeaning)
		}
		elsewhere, err := parseMariaDBAnyHost(output)
		switch {
		case err != nil:
			return checkedAccount{}, err
		case elsewhere:
			return checkedAccount{}, errCheckedAccountNoLocalAccount
		}
		return checkedAccount{}, nil
	}
	output, err := watched(mariadbSignInWayStatement(literal))
	switch {
	case err != nil && unreachable:
		return checkedAccount{}, errCheckedAccountEngineDown
	case err != nil:
		return checkedAccount{}, hostcmd.Fail("how the database account signs in could not be read", output, err, databaseClientMeaning)
	}
	passwordOnly, err := parseMariaDBSignInWay(output)
	if err != nil {
		return checkedAccount{}, err
	}
	return checkedAccount{Present: true, PasswordOnly: passwordOnly}, nil
}

// mariadbAnyHostStatement counts the accounts of the name for every host
// (mysql.user, which MariaDB and MySQL both have). Read only.
func mariadbAnyHostStatement(literal string) string {
	return "SELECT CONCAT('hosts=', COUNT(*)) FROM mysql.user WHERE User = " + literal + ";"
}

// parseMariaDBAnyHost reads the statement's one "hosts=" line: true when the
// engine has an account of the name for some host.
func parseMariaDBAnyHost(output []byte) (bool, error) {
	value, markers := "", 0
	for _, line := range strings.Split(string(output), "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "hosts=") {
			markers++
			value = strings.TrimPrefix(trimmed, "hosts=")
		}
	}
	count, err := strconv.Atoi(value)
	if markers != 1 || err != nil || count < 0 {
		return false, errors.New("the database engine's answer about the account's hosts could not be read")
	}
	return count > 0, nil
}

// mariadbPasswordPlugins are the MariaDB authentication plugins that sign in
// only with a password: the native one (the default on MariaDB 10.11 and
// 11.8), ed25519 and parsec.
var mariadbPasswordPlugins = []string{"mysql_native_password", "ed25519", "parsec"}

// mariadbSignInWayStatement reads how the engine lets in 'user'@'localhost',
// the account a sign-in over the socket names. MariaDB 10.4 and later (10.11
// on Ubuntu 24.04, 11.8 on Debian 13) keep every account in
// mysql.global_priv, its Priv column a JSON document: the one way to sign in
// is "plugin" with its "authentication_string"; an account with more than one
// way ("IDENTIFIED VIA a OR b", Debian's and Ubuntu's root is one) also holds
// the array "auth_or". The answer is "signin=password" only when the account
// has one way, that way is a password plugin, and the stored password is not
// empty; any other way (unix_socket, pam, gssapi, an empty password, several
// ways, a document that cannot be read) is "signin=other". Read only.
func mariadbSignInWayStatement(literal string) string {
	return "SELECT CONCAT('signin=', CASE WHEN JSON_EXISTS(Priv, '$.auth_or') = 0" +
		" AND JSON_VALUE(Priv, '$.plugin') IN ('" + strings.Join(mariadbPasswordPlugins, "', '") + "')" +
		" AND IFNULL(JSON_VALUE(Priv, '$.authentication_string'), '') <> ''" +
		" THEN 'password' ELSE 'other' END) FROM mysql.global_priv WHERE User = " + literal + " AND Host = 'localhost';"
}

// parseMariaDBSignInWay reads the statement's one "signin=" line. No line
// at all (an empty answer) is the account missing for 'localhost'.
func parseMariaDBSignInWay(output []byte) (bool, error) {
	if strings.TrimSpace(string(output)) == "" {
		return false, errCheckedAccountNoLocalAccount
	}
	value, markers := "", 0
	for _, line := range strings.Split(string(output), "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "signin=") {
			markers++
			value = strings.TrimPrefix(trimmed, "signin=")
		}
	}
	if markers == 1 {
		switch value {
		case "password":
			return true, nil
		case "other":
			return false, nil
		}
	}
	return false, errors.New("the database engine's answer about how the account signs in could not be read")
}

// ---- PostgreSQL ----

// pgPasswordSent watches what the client writes while it signs in: a message
// of type 'p' (a password, or a SASL answer built from it) is sent only when
// the engine asked for the password.
type pgPasswordSent struct {
	w    io.Writer
	sent *atomic.Bool
}

func (s pgPasswordSent) Write(p []byte) (int, error) {
	if len(p) > 0 && p[0] == 'p' {
		s.sent.Store(true)
	}
	return s.w.Write(p)
}

// pgPasswordCheck signs in as user to database on the cluster at port and
// signs out at once.
func pgPasswordCheck(ctx context.Context, port int, database, user, password string) string {
	cfg, err := pgDatabaseUserConfig(port, database, user, password, "celikpanel-check")
	if err != nil {
		return transport.PasswordCheckInvalid
	}
	cfg.ConnectTimeout = databasePasswordCheckSignIn
	sent := &atomic.Bool{}
	cfg.BuildFrontend = func(r io.Reader, w io.Writer) *pgproto3.Frontend {
		return pgproto3.NewFrontend(r, pgPasswordSent{w: w, sent: sent})
	}
	conn, err := pgconn.ConnectConfig(ctx, cfg)
	if err != nil {
		return pgPasswordCheckFailure(ctx, err)
	}
	closeCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	defer conn.Close(closeCtx)
	if !sent.Load() {
		// The engine let the user in without asking for a password.
		return transport.PasswordCheckNotCheckable
	}
	if conn.ParameterStatus("is_superuser") != "off" {
		return transport.PasswordCheckPrivileged
	}
	return transport.PasswordCheckAccepted
}

// pgPasswordCheckFailure names a failed sign-in. A wrong password and a role
// the cluster does not have are the same answer (28P01): PostgreSQL itself
// answers both alike.
func pgPasswordCheckFailure(ctx context.Context, err error) string {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "28P01":
			return transport.PasswordCheckRefused
		case "28000", "3D000", "42501":
			// The access rules refuse the user, the user may not sign in, or
			// the sign-in named a database the user cannot use: the password
			// was not proven as the panel needs it.
			return transport.PasswordCheckNotCheckable
		}
		return transport.PasswordCheckNoAnswer
	}
	if ctx.Err() == nil && errors.Is(err, syscall.ECONNREFUSED) {
		// Nothing listens on the cluster's port.
		return transport.PasswordCheckEngineDown
	}
	// A deadline, a reset or an answer that could not be read.
	return transport.PasswordCheckNoAnswer
}

// ---- MariaDB ----

// passwordCheckAccount is the system account the MariaDB client of a check
// runs as: the panel's own service account.
type passwordCheckAccount struct {
	Name     string
	UID, GID uint32
	Home     string
}

// lookupPasswordCheckAccount finds a system account by name (a test replaces
// it).
var lookupPasswordCheckAccount = user.Lookup

// resolvePasswordCheckAccount is the panel's own service account, by the
// name the Agent already uses for the panel (sitesandbox.DBManagerPanelAccount,
// the account celikpanel-panel.service runs as). That process handed the
// password over, and no hosted program runs as it, so the client's
// environment is within no hosting account's reach. It must be a system
// account: never root (uid 0), never a uid of 1000 or above (the hosting
// accounts and "nobody"), and its group never root's. Otherwise the check
// does not run, and there is no other account to fall back to.
func resolvePasswordCheckAccount() (passwordCheckAccount, error) {
	account, err := lookupPasswordCheckAccount(sitesandbox.DBManagerPanelAccount)
	if err != nil {
		return passwordCheckAccount{}, fmt.Errorf("the panel's service account %s was not found", sitesandbox.DBManagerPanelAccount)
	}
	uid, err := strconv.ParseUint(account.Uid, 10, 32)
	if err != nil || uid == 0 || uid >= 1000 {
		return passwordCheckAccount{}, errors.New("the panel's service account is not a system account")
	}
	gid, err := strconv.ParseUint(account.Gid, 10, 32)
	if err != nil || gid == 0 {
		return passwordCheckAccount{}, errors.New("the panel's service account's group is not valid")
	}
	return passwordCheckAccount{Name: account.Username, UID: uint32(uid), GID: uint32(gid), Home: account.HomeDir}, nil
}

// mariadbPasswordCheckArgv is the client's command line for the check: no
// option file, sandbox mode where the client has it, the socket, the user,
// and no database. The password is never on it.
func mariadbPasswordCheckArgv(client string, sandbox bool, user string) []string {
	argv := []string{client, "--no-defaults"}
	if sandbox {
		argv = append(argv, "--sandbox")
	}
	return append(argv, "--local-infile=0", "--batch", "--skip-column-names", "--protocol=socket",
		"--connect-timeout=10", "--user="+user)
}

// mariadbPasswordCheckStatement reads only which account answered.
const mariadbPasswordCheckStatement = "SELECT CURRENT_USER();\n"

func mariadbPasswordCheck(ctx context.Context, user, password string) string {
	account, err := resolvePasswordCheckAccount()
	if err != nil {
		// The panel's service account is missing or not a system account: a
		// lasting state of this server, not an answer that did not come.
		return transport.PasswordCheckNotCheckable
	}
	client, sandbox := mariadbClient()
	if client == "" || ctx.Err() != nil {
		return transport.PasswordCheckNoAnswer
	}
	output, err := runPasswordCheckClient(ctx, account, mariadbPasswordCheckArgv(client, sandbox, user),
		[]string{"MYSQL_PWD=" + password}, strings.NewReader(mariadbPasswordCheckStatement))
	if err == nil {
		return mariadbCheckedAccount(output, user)
	}
	return mariadbPasswordCheckFailure(ctx, output)
}

// mariadbCheckedAccount: the one line the statement answers must be the
// user's own account (user@host); another account answering (an anonymous
// account) proves nothing.
func mariadbCheckedAccount(output, user string) string {
	trimmed := strings.TrimSpace(output)
	lines := strings.Split(trimmed, "\n")
	if trimmed == "" || len(lines) != 1 {
		return transport.PasswordCheckNoAnswer
	}
	account := strings.TrimSpace(lines[0])
	at := strings.LastIndex(account, "@")
	if at <= 0 || account[:at] != user {
		return transport.PasswordCheckNotCheckable
	}
	return transport.PasswordCheckAccepted
}

// mariadbPasswordCheckFailure names a failed sign-in from the client's error.
// A wrong password and a user the engine does not have are the same answer
// (1045). 1698 is the engine refusing a sign-in it takes another way (through
// the system account): the password was not proven, and it is not counted as
// a wrong one.
func mariadbPasswordCheckFailure(ctx context.Context, output string) string {
	switch {
	case ctx.Err() != nil:
		return transport.PasswordCheckNoAnswer
	case strings.Contains(output, "ERROR 1698 "):
		return transport.PasswordCheckNotCheckable
	case mariadbAccessDeniedRe.MatchString(output):
		return transport.PasswordCheckRefused
	case strings.Contains(output, "ERROR 4151 "):
		// The account is locked.
		return transport.PasswordCheckNotCheckable
	case strings.Contains(output, "ERROR 2002 "):
		// Nothing listens on the socket.
		return transport.PasswordCheckEngineDown
	}
	return transport.PasswordCheckNoAnswer
}
