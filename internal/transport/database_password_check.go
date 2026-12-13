package transport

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

// CheckDatabaseUserPasswordRequest names the local account and the password
// to try. Database is the database the PostgreSQL sign-in names (a sign-in
// there needs one); MariaDB names none. SubscriptionID, DomainID and Domain
// choose the system account the MariaDB client runs under, as a load does.
type CheckDatabaseUserPasswordRequest struct {
	User           SuspensionDatabaseUser `json:"user"`
	Database       string                 `json:"database,omitempty"`
	SubscriptionID int                    `json:"subscription_id"`
	DomainID       int                    `json:"domain_id"`
	Domain         string                 `json:"domain"`
	Password       string                 `json:"password"`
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
	// for this user from this server (it did not ask for the password, its
	// access rules refuse the user, the account is locked, or another account
	// answered), so the password was not proven.
	PasswordCheckNotCheckable = "not_checkable"
	// PasswordCheckEngineDown: nothing listens where the engine should.
	PasswordCheckEngineDown = "engine_down"
	// PasswordCheckNoAnswer: the engine did not answer in time, or the
	// answer could not be read; the result is not known.
	PasswordCheckNoAnswer = "no_answer"
	// PasswordCheckInvalid: the request itself was not valid.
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
