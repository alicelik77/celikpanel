package main

import (
	"context"
	"errors"
	"io"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgproto3"

	"github.com/alicelik/celikpanel/internal/services"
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
//   - MariaDB: the load's client over the server's socket (no option file,
//     --sandbox where the client has it), run under the site's own system
//     account as a load is, the password in MYSQL_PWD as for a load, and one
//     fixed statement that reads only which account answered
//     (SELECT CURRENT_USER()). Another account answering (an anonymous one)
//     is "not checkable".
//
// The check runs no statement that changes anything, creates nothing, and
// takes no lock. Before the sign-in the Agent asks the engine's
// administrator, read only, whether the account has rights over the whole
// engine (the inspection a password change makes, suspension_database.go):
// such an account is never signed in to and the panel keeps no password for
// it. The password is never logged,
// never returned and never part of an error; the answer is one outcome.
//
// Şu anki parolanın denetimi: Ajan kullanıcı olarak oturum açar ve kapatır;
// hiçbir şeyi değiştirmez. Parola günlüğe yazılmaz, geri gönderilmez.

// databasePasswordCheckDeadline bounds the sign-in: the time the tool itself
// gives its sign-in to the database at registration (design C.3 step 4).
const databasePasswordCheckDeadline = 10 * time.Second

// Seams for tests.
var (
	checkPGPassword      = pgPasswordCheck
	checkMariaDBPassword = mariadbPasswordCheck
	// inspectCheckedAccount reads whether the account is an administrator
	// account (errSuspensionDatabaseUserPrivileged), read only.
	inspectCheckedAccount = inspectSuspensionDatabaseUser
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

// checkDatabaseUserPassword is the check itself.
func checkDatabaseUserPassword(req transport.CheckDatabaseUserPasswordRequest) string {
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
	// First, read only, whether the account has rights over the whole engine:
	// such an account is never signed in to, so the check can never tell
	// whether a password of an administrator account is right. An account the
	// engine does not have is the answer of a wrong password. When the
	// account cannot be read (the engine stopped, for one), the sign-in names
	// why and the reading is made again after a sign-in that worked.
	before, beforeErr := inspectCheckedAccount(req.User)
	switch {
	case checkedAccountPrivileged(beforeErr):
		return transport.PasswordCheckPrivileged
	case beforeErr == nil && !before.Present:
		return transport.PasswordCheckRefused
	}
	ctx, cancel := context.WithTimeout(context.Background(), databasePasswordCheckDeadline)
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
		outcome = checkPGPassword(ctx, port, req.Database, req.User.Username, password)
	case "mysql":
		siteUser := databaseLoadSiteUser(req.SubscriptionID, req.DomainID, req.Domain)
		outcome = checkMariaDBPassword(ctx, siteUser, req.User.Username, password)
	}
	if outcome != transport.PasswordCheckAccepted {
		if !transport.PasswordCheckOutcome(outcome) {
			return transport.PasswordCheckNoAnswer
		}
		return outcome
	}
	if beforeErr == nil {
		return transport.PasswordCheckAccepted
	}
	// The sign-in worked but the account was not read before it: an
	// administrator account's password is never kept (the same rule as a
	// password change, read by the engine's administrator).
	state, err := inspectCheckedAccount(req.User)
	switch {
	case checkedAccountPrivileged(err):
		return transport.PasswordCheckPrivileged
	case err != nil, !state.Present:
		// The account could not be read, so whether it may be kept is not
		// known: nothing is kept.
		return transport.PasswordCheckNoAnswer
	}
	return transport.PasswordCheckAccepted
}

// checkedAccountPrivileged: the reading found an account with rights over
// the whole engine.
func checkedAccountPrivileged(err error) bool {
	return err != nil && (errors.Is(err, errSuspensionDatabaseUserPrivileged) ||
		databaseAccountRefusalOf(err) == transport.DatabaseAccountRefusedPrivileged)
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
	cfg.ConnectTimeout = databasePasswordCheckDeadline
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

// mariadbPasswordCheckArgv is the client's command line for the check: no
// option file, sandbox mode where the client has it, the socket, the user,
// and no database.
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

func mariadbPasswordCheck(ctx context.Context, siteUser, user, password string) string {
	client, sandbox := mariadbClient()
	if client == "" {
		return transport.PasswordCheckNoAnswer
	}
	output, err := runDatabaseClientAsSiteUser(ctx, siteUser, mariadbPasswordCheckArgv(client, sandbox, user),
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
// (1045; 1698 for an account the engine signs in another way).
func mariadbPasswordCheckFailure(ctx context.Context, output string) string {
	switch {
	case ctx.Err() != nil:
		return transport.PasswordCheckNoAnswer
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
