package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/alicelik/celikpanel/internal/auth"
	"github.com/alicelik/celikpanel/internal/core"
)

// A panel account's user name can be changed (19 December 2026, owner: "kullanıcı
// adını değiştiremiyoruz diye gördüm. neden değiştiremiyoruz?"). Nothing in the
// panel is keyed by the name: sessions, audit rows, sites and rights follow the
// numeric id, and the name is only looked up at sign-in. Two ways in:
//
//   - The signed-in person changes their OWN name (PUT /api/v1/auth/username),
//     built as the own email change is (account_email_handler.go): the current
//     password is part of the request and every attempt counts against the one
//     re-authentication limit the password and email changes share; the body
//     names exactly "username" and "current_password"; the route is guarded by
//     requestIdentityGuard (D-029) and the stored digest is of the new name
//     alone; the write is a compare-and-set on the name and password hash that
//     were verified.
//   - An administrator or reseller changes the name of an account they may
//     manage (PUT /api/v1/users/{id}/username), under the canManageUser rule
//     that the manager's password reset uses and nothing wider; as that reset,
//     it asks for no password of the manager.
//
// The rules both share (renameAccount):
//   - One name rule: auth.ValidateUsername, the one account creation, the
//     invitation, additional users and the administrator command line apply,
//     the reserved name included. Names are compared exactly, as creation's
//     UNIQUE constraint and sign-in compare them: a change in letter case alone
//     is a change, allowed when no other account holds that exact name.
//   - Uniqueness is decided by users.username's UNIQUE constraint inside the
//     one transaction that writes the name; its failure is the "taken" answer.
//   - In the same transaction every other session of the renamed account ends,
//     and the "Log in as" sessions it opened as an operator; the session that
//     made an own change stays signed in. Pending two-step sign-ins end too.
//   - Audit: one user.rename:<new name> row carrying {"from", "to"}; earlier
//     rows are tied to the account's id and are not rewritten.
//
// Bir panel hesabının kullanıcı adı değiştirilebilir: kişi kendi adını mevcut
// parolasıyla, yönetici ya da bayi yönetebildiği hesabın adını değiştirir. Ad
// kuralı hesap oluşturmanınkiyle aynıdır, benzersizlik tek işlemde UNIQUE
// kısıtıyla belirlenir, hesabın diğer oturumları aynı işlemde biter, denetim
// kaydı eski ve yeni adı taşır.

const (
	ownUsernamePath = "/api/v1/auth/username"

	errCodeUsernameRequestInvalid   = "account_username_request_invalid"
	errCodeUsernameInvalid          = "account_username_invalid"
	errCodeUsernameRenameReserved   = "account_username_reserved"
	errCodeUsernameUnchanged        = "account_username_unchanged"
	errCodeUsernameTaken            = "account_username_taken"
	errCodeUsernameWrongPassword    = "account_username_wrong_password"
	errCodeUsernameTooManyAttempts  = "account_username_too_many_attempts"
	errCodeUsernameChangedElsewhere = "account_username_changed_elsewhere"

	usernameRequestMaxBytes = 16 << 10
)

// English originals of the sentences a screen shows from web/src/i18n
// (err.<code>); D-024 order: what happened, what was not changed, what to do.
const (
	usernameRequestInvalidMessage   = "The request could not be read, so nothing was changed. Reload the page and try again."
	usernameInvalidMessage          = "This user name cannot be used, so nothing was changed. A user name has 3 to 32 characters: English letters, digits, dot (.), hyphen (-) or underscore (_), and begins with a letter or a digit."
	usernameReservedMessage         = "This user name is kept for the panel itself, so nothing was changed. Enter a different name."
	usernameUnchangedMessage        = "This is already the account's user name, so nothing was changed."
	usernameTakenMessage            = "Another account already uses this user name, so nothing was changed. Enter a different name."
	usernameWrongPasswordMessage    = "Your current password is not correct, so nothing was changed. Enter the password you sign in with."
	usernameTooManyAttemptsMessage  = "Too many attempts, so nothing was changed. Wait a few minutes, then try again."
	usernameChangedElsewhereMessage = "The account was changed somewhere else while this was being saved, so nothing was changed. Reload the page and try again."
)

var (
	errUsernameTaken            = errors.New("user name taken")
	errUsernameChangedElsewhere = errors.New("account changed elsewhere")
)

type usernameRequest struct {
	Username        string
	CurrentPassword string
}

// handleChangeOwnUsername lets the signed-in user change their own user name
// after proving their current password.
// handleChangeOwnUsername, oturumdaki kullanıcının mevcut parolasını
// kanıtladıktan sonra kendi kullanıcı adını değiştirmesini sağlar.
func (p *Panel) handleChangeOwnUsername(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != http.MethodPut {
		w.Header().Set("Allow", http.MethodPut)
		writeClientError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	// The guard is always in front of this route; a request that reaches the
	// handler without an identity did not pass through it and is not run.
	if requestIdentityFromContext(r.Context()) == "" {
		writeRequestIdentityRefusal(w, http.StatusPreconditionRequired, errCodeRequestIDRequired,
			requestIDRequiredMessage, "", "")
		return
	}
	caller := currentCaller(r)
	if caller == nil || caller.ID <= 0 {
		writeCodedError(w, http.StatusUnauthorized, errCodeAuthRequired, "authentication required", "")
		return
	}

	req, ok := decodeUsernameRequest(r.Body, true)
	if !ok {
		writeCodedError(w, http.StatusBadRequest, errCodeUsernameRequestInvalid, usernameRequestInvalidMessage, "")
		return
	}
	if !writeUsernameRuleRefusal(w, req.Username) {
		return
	}
	if req.CurrentPassword == "" {
		writeCodedError(w, http.StatusForbidden, errCodeUsernameWrongPassword, usernameWrongPasswordMessage, "")
		return
	}

	// Every attempt that carries a password counts, on the one limit the
	// password and email changes use.
	if !p.allowSensitiveAuthAttempt(r, caller.ID, reauthAttemptAction) {
		writeCodedError(w, http.StatusTooManyRequests, errCodeUsernameTooManyAttempts, usernameTooManyAttemptsMessage, "")
		return
	}
	user, err := p.users.GetByID(r.Context(), caller.ID)
	if err != nil {
		writeServerError(w, err)
		return
	}
	verified, err := auth.VerifyPassword(req.CurrentPassword, user.PasswordHash)
	if err != nil || !verified {
		writeCodedError(w, http.StatusForbidden, errCodeUsernameWrongPassword, usernameWrongPasswordMessage, "")
		return
	}
	// Whether the name is already yours or another account's is told only to a
	// person who proved the password.
	p.finishRename(w, r, user, req.Username, user.PasswordHash, auth.SessionKey(currentSessionToken(r)))
}

// handleRenameManagedUser is the manager's change of an account's name
// (PUT /api/v1/users/{id}/username). handleUserByID has already applied
// canManageUser; as the manager's password reset, no password is asked.
// handleRenameManagedUser, yöneticinin ya da bayinin yönetebildiği hesabın
// adını değiştirir; parola sıfırlamada olduğu gibi parola sorulmaz.
func (p *Panel) handleRenameManagedUser(w http.ResponseWriter, r *http.Request, target *core.User) {
	w.Header().Set("Cache-Control", "no-store")
	req, ok := decodeUsernameRequest(r.Body, false)
	if !ok {
		writeCodedError(w, http.StatusBadRequest, errCodeUsernameRequestInvalid, usernameRequestInvalidMessage, "")
		return
	}
	if !writeUsernameRuleRefusal(w, req.Username) {
		return
	}
	// Every session of the managed account ends: none of them made the change.
	p.finishRename(w, r, target, req.Username, "", "")
}

// writeUsernameRuleRefusal answers a name the creation rule refuses and
// reports whether the name may be used.
func writeUsernameRuleRefusal(w http.ResponseWriter, name string) bool {
	err := auth.ValidateUsername(name)
	switch {
	case err == nil:
		return true
	case errors.Is(err, auth.ErrReservedUsername):
		writeCodedError(w, http.StatusBadRequest, errCodeUsernameRenameReserved, usernameReservedMessage, "")
	default:
		writeCodedError(w, http.StatusBadRequest, errCodeUsernameInvalid, usernameInvalidMessage, "")
	}
	return false
}

// finishRename writes the name, ends the sessions, audits and answers.
func (p *Panel) finishRename(w http.ResponseWriter, r *http.Request, user *core.User, name, passwordHash, keepSession string) {
	if name == user.Username {
		writeCodedError(w, http.StatusConflict, errCodeUsernameUnchanged, usernameUnchangedMessage, "")
		return
	}
	err := p.renameAccount(r.Context(), accountRename{
		userID: user.ID, from: user.Username, to: name, passwordHash: passwordHash, keepSession: keepSession,
	})
	switch {
	case errors.Is(err, errUsernameTaken):
		writeCodedError(w, http.StatusConflict, errCodeUsernameTaken, usernameTakenMessage, "")
		return
	case errors.Is(err, errUsernameChangedElsewhere):
		writeCodedError(w, http.StatusConflict, errCodeUsernameChangedElsewhere, usernameChangedElsewhereMessage, "")
		return
	case err != nil:
		writeServerError(w, err)
		return
	}
	// A two-step sign-in begun under the old name is not finished (its binding
	// names the old name too); the ended sessions' database tool windows end
	// with them (design C.5), checked after the commit.
	revokePendingLogins(user.ID)
	p.dbManager.endWhere(dbmFilter{Account: user.ID}, dbmRecheck)
	p.auditDetailed(r, "user.rename:"+name, "user", user.ID, map[string]any{"from": user.Username, "to": name})

	w.Header().Set("Content-Type", "application/json")
	// The answer carries no name: the guard keeps the own change's answer for
	// 24 hours, and the page reads the name again from /api/v1/auth/me.
	_ = json.NewEncoder(w).Encode(map[string]bool{"success": true})
}

type accountRename struct {
	userID int
	from   string
	to     string
	// passwordHash, when set, is the hash that was verified: the write is
	// conditional on it as well as on the name.
	passwordHash string
	// keepSession is the session key (auth.SessionKey) that stays signed in;
	// "" ends every session of the account.
	keepSession string
}

// renameAccount changes one account's user name in one transaction: the
// compare-and-set write, whose UNIQUE failure is errUsernameTaken, and the end
// of the account's other sessions. A change made elsewhere since the account
// was read is errUsernameChangedElsewhere and is never overwritten.
// renameAccount, bir hesabın adını tek işlemde değiştirir ve diğer
// oturumlarını bitirir.
func (p *Panel) renameAccount(ctx context.Context, rename accountRename) error {
	tx, err := p.db.GetDB().BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin user name change: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	query := `UPDATE users SET username = ?, updated_at = datetime('now') WHERE id = ? AND username = ?`
	args := []any{rename.to, rename.userID, rename.from}
	if rename.passwordHash != "" {
		query += ` AND password_hash = ?`
		args = append(args, rename.passwordHash)
	}
	result, err := tx.ExecContext(ctx, query, args...)
	if err != nil {
		if usernameUniqueViolation(err) {
			return errUsernameTaken
		}
		return fmt.Errorf("write user name: %w", err)
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("confirm user name change: %w", err)
	}
	if changed != 1 {
		return errUsernameChangedElsewhere
	}
	// The account's sessions but the one that made the change, and the "Log in
	// as" sessions this person opened as an operator (as a password change
	// ends them, user_repository.go).
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM sessions WHERE (user_id = ? OR impersonator_id = ?) AND token_hash <> ?`,
		rename.userID, rename.userID, rename.keepSession); err != nil {
		return fmt.Errorf("end the account's other sessions: %w", err)
	}
	// An open transfer request names its receiver as text (requested_to): the
	// requests still open that name this account follow it to its new name, so
	// another account that later takes the old name is never the one meant.
	// Decided requests keep the name they were decided with (history).
	// Açık devir istekleri hesabın yeni adını izler; karara bağlananlar korunur.
	if _, err := tx.ExecContext(ctx,
		`UPDATE subscription_transfers SET requested_to = ? WHERE status = 'requested' AND requested_to = ?`,
		rename.to, rename.from); err != nil {
		return fmt.Errorf("move open transfer requests to the new name: %w", err)
	}
	if err := tx.Commit(); err != nil {
		if usernameUniqueViolation(err) {
			return errUsernameTaken
		}
		return fmt.Errorf("commit user name change: %w", err)
	}
	return nil
}

// usernameUniqueViolation reports the UNIQUE failure of users.username.
func usernameUniqueViolation(err error) bool {
	message := strings.ToLower(err.Error())
	return strings.Contains(message, "unique constraint") && strings.Contains(message, "users.username")
}

// decodeUsernameRequest reads exactly one JSON object whose keys are exactly
// "username" and, for the own change, "current_password"; a key given twice
// keeps its last value, in the handler and in the digest alike. Matching is by
// the exact bytes of the key (see decodeOwnEmailRequest).
// decodeUsernameRequest: anahtarlar tam olarak "username" (ve kendi
// değişikliğinde "current_password").
func decodeUsernameRequest(body io.Reader, withPassword bool) (usernameRequest, bool) {
	decoder := json.NewDecoder(io.LimitReader(body, usernameRequestMaxBytes))
	var fields map[string]json.RawMessage
	if err := decoder.Decode(&fields); err != nil || fields == nil {
		return usernameRequest{}, false
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		return usernameRequest{}, false
	}
	var req usernameRequest
	seen := false
	for key, raw := range fields {
		var target *string
		switch {
		case key == "username":
			target = &req.Username
			seen = true
		case key == "current_password" && withPassword:
			target = &req.CurrentPassword
		default:
			return usernameRequest{}, false
		}
		if err := json.Unmarshal(raw, target); err != nil {
			return usernameRequest{}, false
		}
	}
	return req, seen
}

// requestIdentityUsernameDigest is what the guard hashes for the own change:
// the new name alone, re-encoded, so the password never reaches the stored
// digest. A body the handler cannot read hashes to a constant.
// requestIdentityUsernameDigest: yalnız yeni ad, yeniden kodlanmış.
func requestIdentityUsernameDigest(body []byte) []byte {
	req, ok := decodeUsernameRequest(bytes.NewReader(body), true)
	if !ok {
		return []byte("unreadable")
	}
	canonical, err := json.Marshal(struct {
		Username string `json:"username"`
	}{req.Username})
	if err != nil {
		return []byte("unreadable")
	}
	return canonical
}
