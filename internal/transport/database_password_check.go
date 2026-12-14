package transport

import "time"

// The check of a database user's current password (database tool join,
// "Enter current password", design docs/DBMANAGER-JOIN-DESIGN.md G.3). The
// Agent signs in to the local engine as the user with the password and signs
// out again: nothing on the database server changes. The password travels
// only inside this one request, as a new password does in
// RotateDatabaseUserPasswordRequest; it is never logged, stored by the Agent
// or returned. The answer is one fixed outcome and nothing else.
//
// Veritabanı kullanıcısının şu anki parolasının denetimi: Ajan kullanıcı
// olarak oturum açar ve kapatır; sunucuda hiçbir şey değişmez. Parola yalnız
// bu istekte taşınır; günlüğe yazılmaz, geri gönderilmez.

// MaxCurrentPasswordBytes bounds a current password the panel checks. It was
// set outside the panel, so the panel's rule for new passwords does not apply
// to it; the bound only keeps the request small.
const MaxCurrentPasswordBytes = 1024

// CurrentPasswordCheckDeadline bounds the Agent's whole check: the reading
// made as the engine's administrator, the sign-in and everything around them.
// The Agent answers within it and ends every sign-in at it. It is shorter
// than the panel's wait for the answer (the timeout of
// Agent.CheckDatabaseUserPasswordV1 in cmd/panel/agent_rpc_policy.go), so the
// panel never gives a database user's turn to a second check while the first
// still signs in (TestCurrentPasswordCheckEndsBeforeThePanelStopsWaiting).
//
// Ajanın bütün denetimi bu süre içinde biter; panelin yanıtı beklediği süreden
// kısadır, böylece ilk denetim sürerken ikincisi başlamaz.
const CurrentPasswordCheckDeadline = 15 * time.Second

// CheckDatabaseUserPasswordRequest names the local account and the password
// to try. Database is the database the PostgreSQL sign-in names (a sign-in
// there needs one); MariaDB names none. Nothing in it chooses a system
// account: the MariaDB client of a check always runs as the panel's own
// service account (cmd/agent/database_password_check.go).
type CheckDatabaseUserPasswordRequest struct {
	User     SuspensionDatabaseUser `json:"user"`
	Database string                 `json:"database,omitempty"`
	Password string                 `json:"password"`
}

// CheckDatabaseUserPasswordResponse is one of the outcomes below.
type CheckDatabaseUserPasswordResponse struct {
	Outcome string `json:"outcome"`
}

// The outcomes of a check. A wrong password and a user the engine does not
// have are the same outcome (refused).
const (
	// PasswordCheckAccepted: the engine took the password at sign-in.
	PasswordCheckAccepted = "accepted"
	// PasswordCheckRefused: the engine refused the sign-in for this user and
	// password (or has no such user).
	PasswordCheckRefused = "refused"
	// PasswordCheckPrivileged: the sign-in worked, but the account has rights
	// over the whole engine; the panel keeps no password for it.
	PasswordCheckPrivileged = "privileged"
	// PasswordCheckNotCheckable: the engine does not take a password sign-in
	// for this user from this server (the account also signs in without a
	// password or through a system account, its password is empty, the
	// engine did not ask for the password, its access rules refuse the user,
	// the account is locked, or another account answered), so the password
	// was not proven. Also a lasting state in which the check cannot be
	// made here, without any sign-in: the panel's service account is
	// missing or not a system account, MySQL runs in MariaDB's place, or
	// MariaDB has the name with no account for 'localhost'.
	PasswordCheckNotCheckable = "not_checkable"
	// PasswordCheckEngineDown: nothing listens where the engine should.
	PasswordCheckEngineDown = "engine_down"
	// PasswordCheckNoAnswer: the engine did not answer in time, or an
	// answer (the reading's or the sign-in's) could not be read; the result
	// is not known.
	PasswordCheckNoAnswer = "no_answer"
	// PasswordCheckInvalid: the request itself was not valid, or the user's
	// name is one the Agent does not use in a statement.
	PasswordCheckInvalid = "invalid"
)

// PasswordCheckOutcome reports whether outcome is one of the outcomes above.
func PasswordCheckOutcome(outcome string) bool {
	switch outcome {
	case PasswordCheckAccepted, PasswordCheckRefused, PasswordCheckPrivileged, PasswordCheckNotCheckable,
		PasswordCheckEngineDown, PasswordCheckNoAnswer, PasswordCheckInvalid:
		return true
	}
	return false
}
