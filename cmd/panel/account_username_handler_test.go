package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/auth"
	"github.com/alicelik/celikpanel/internal/core"
)

// A panel account's user name can be changed (19 December 2026): the own
// change on My account, built as the own email change, and the manager's change
// on Users. Every request goes through the chain main builds: the cross-origin
// check, the session and licence check, the request-identity guard (D-029),
// then the handler.
// Bir panel hesabının kullanıcı adı değiştirilebilir; her istek main'in kurduğu
// zincirden geçer.

const usernameTestPassword = "own username password 1"

type usernameFixture struct {
	authzMatrixFixture
	handler http.Handler
}

func newUsernameFixture(t *testing.T) *usernameFixture {
	t.Helper()
	base := newAuthzMatrixFixture(t)
	seedAdditionalUserSession(t, &base)
	hash, err := auth.HashPassword(usernameTestPassword)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := base.panel.db.GetDB().Exec(`UPDATE users SET password_hash = ?`, hash); err != nil {
		t.Fatal(err)
	}
	base.panel.loginLimiter = newRateLimiter(20, time.Minute)
	base.panel.requestIdentities = newRequestIdentityGuard(base.panel.db.GetDB())
	mux := http.NewServeMux()
	mux.HandleFunc(ownUsernamePath, base.panel.handleChangeOwnUsername)
	mux.HandleFunc("/api/v1/users/", base.panel.handleUserByID)
	mux.HandleFunc(transferRequestsPath, base.panel.handleTransferRequests)
	return &usernameFixture{
		authzMatrixFixture: base,
		handler:            csrfProtect(provingAuth(base.panel, base.panel.requestIdentities.wrap(mux))),
	}
}

type usernameSend struct {
	method string
	path   string
	id     string
	body   string
	origin string
	token  string
	noID   bool
}

func (f *usernameFixture) send(t *testing.T, userID int, s usernameSend) *httptest.ResponseRecorder {
	t.Helper()
	method := s.method
	if method == "" {
		method = http.MethodPut
	}
	path := s.path
	if path == "" {
		path = ownUsernamePath
	}
	request := httptest.NewRequest(method, path, strings.NewReader(s.body))
	request.Host = "panel.example.test"
	origin := s.origin
	if origin == "" {
		origin = "https://panel.example.test"
	}
	if origin != "-" {
		request.Header.Set("Origin", origin)
	}
	request.Header.Set("Content-Type", "application/json")
	if !s.noID {
		id := s.id
		if id == "" {
			id = newUsernameTestID(t)
		}
		request.Header.Set(requestIdentityHeader, id)
	}
	token := s.token
	if token == "" {
		token = f.tokens[userID]
	}
	request.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
	recorder := httptest.NewRecorder()
	f.handler.ServeHTTP(recorder, request)
	return recorder
}

var usernameTestIDs int

func newUsernameTestID(t *testing.T) string {
	t.Helper()
	usernameTestIDs++
	return fmt.Sprintf("%032x", 0x1219000+usernameTestIDs)
}

func usernameBody(name, password string) string {
	raw, _ := json.Marshal(map[string]string{"username": name, "current_password": password})
	return string(raw)
}

func managedUsernameBody(name string) string {
	raw, _ := json.Marshal(map[string]string{"username": name})
	return string(raw)
}

func managedUsernamePath(id int) string { return fmt.Sprintf("/api/v1/users/%d/username", id) }

func (f *usernameFixture) nameOf(t *testing.T, userID int) string {
	t.Helper()
	var name string
	if err := f.panel.db.GetDB().QueryRow(`SELECT username FROM users WHERE id = ?`, userID).Scan(&name); err != nil {
		t.Fatal(err)
	}
	return name
}

type usernameAuditRow struct {
	actor   int
	action  string
	details string
}

func (f *usernameFixture) renameRows(t *testing.T, resourceID int) []usernameAuditRow {
	t.Helper()
	rows, err := f.panel.db.GetDB().Query(
		`SELECT user_id, action, COALESCE(details, '') FROM audit_logs WHERE action LIKE 'user.rename:%' AND resource_type = 'user' AND resource_id = ? ORDER BY id`, resourceID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []usernameAuditRow
	for rows.Next() {
		var row usernameAuditRow
		if err := rows.Scan(&row.actor, &row.action, &row.details); err != nil {
			t.Fatal(err)
		}
		out = append(out, row)
	}
	return out
}

// newSessionFor opens one more session of an account (another browser).
func (f *usernameFixture) newSessionFor(t *testing.T, userID int) string {
	t.Helper()
	token, err := f.panel.sessions.Create(context.Background(), userID)
	if err != nil {
		t.Fatal(err)
	}
	return token
}

func (f *usernameFixture) sessionLives(token string) bool {
	_, err := f.panel.sessions.Validate(context.Background(), token)
	return err == nil
}

func usernameCode(t *testing.T, recorder *httptest.ResponseRecorder) string {
	t.Helper()
	var body apiErrorBody
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatalf("answer is not a coded JSON refusal: %d %s", recorder.Code, recorder.Body.String())
	}
	return body.Code
}

func TestOwnUsernameChangeForEveryRoleKeepsThisSessionEndsTheOthersAndAudits(t *testing.T) {
	f := newUsernameFixture(t)
	for _, id := range []int{authzMatrixAdminID, authzMatrixResellerID, authzMatrixCustomerID, authzMatrixAdditionalUserID} {
		before := f.nameOf(t, id)
		other := f.newSessionFor(t, id)
		want := fmt.Sprintf("renamed-%d", id)
		recorder := f.send(t, id, usernameSend{body: usernameBody(want, usernameTestPassword)})
		if recorder.Code != http.StatusOK {
			t.Fatalf("user %d: status %d %s", id, recorder.Code, recorder.Body.String())
		}
		// The answer carries no name: the guard keeps it for 24 hours.
		if strings.TrimSpace(recorder.Body.String()) != `{"success":true}` {
			t.Fatalf("user %d: answer %s", id, recorder.Body.String())
		}
		if got := f.nameOf(t, id); got != want {
			t.Fatalf("user %d: stored %q, want %q", id, got, want)
		}
		// The session that made the change stays; every other one ends.
		if !f.sessionLives(f.tokens[id]) {
			t.Fatalf("user %d: the session that made the change ended", id)
		}
		if f.sessionLives(other) {
			t.Fatalf("user %d: another session of the account survived the change", id)
		}
		rows := f.renameRows(t, id)
		if len(rows) != 1 || rows[0].actor != id || rows[0].action != "user.rename:"+want {
			t.Fatalf("user %d: audit rows %+v", id, rows)
		}
		var details map[string]string
		if err := json.Unmarshal([]byte(rows[0].details), &details); err != nil ||
			details["from"] != before || details["to"] != want {
			t.Fatalf("user %d: audit details %q (%v)", id, rows[0].details, err)
		}
	}
	// Another account's sessions are not touched.
	if !f.sessionLives(f.tokens[authzMatrixOutsiderID]) {
		t.Fatal("an unrelated account's session ended")
	}
}

func TestOwnUsernameChangeSignsInWithTheNewNameAndFreesTheOld(t *testing.T) {
	f := newUsernameFixture(t)
	id := authzMatrixCustomerID
	old := f.nameOf(t, id)
	login := func(name string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		f.panel.handleLogin(w, httptest.NewRequest(http.MethodPost, "/api/v1/auth/login",
			strings.NewReader(fmt.Sprintf(`{"username":%q,"password":%q}`, name, usernameTestPassword))))
		return w
	}
	if w := login(old); w.Code != http.StatusOK {
		t.Fatalf("sign-in before the change: %d %s", w.Code, w.Body.String())
	}
	if recorder := f.send(t, id, usernameSend{body: usernameBody("customer-new", usernameTestPassword)}); recorder.Code != http.StatusOK {
		t.Fatalf("change: %d %s", recorder.Code, recorder.Body.String())
	}
	if w := login("customer-new"); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"username":"customer-new"`) {
		t.Fatalf("sign-in with the new name: %d %s", w.Code, w.Body.String())
	}
	if w := login(old); w.Code != http.StatusUnauthorized {
		t.Fatalf("the old name still signs in: %d %s", w.Code, w.Body.String())
	}
	// The old name is free: another account may take it.
	recorder := f.send(t, authzMatrixOutsiderID, usernameSend{body: usernameBody(old, usernameTestPassword)})
	if recorder.Code != http.StatusOK || f.nameOf(t, authzMatrixOutsiderID) != old {
		t.Fatalf("the old name is not free for reuse: %d %s", recorder.Code, recorder.Body.String())
	}
}

func TestOwnUsernameChangeRefusalsChangeNothing(t *testing.T) {
	f := newUsernameFixture(t)
	id := authzMatrixCustomerID
	before := f.nameOf(t, id)
	other := f.newSessionFor(t, id)
	for _, c := range []struct {
		name   string
		send   usernameSend
		status int
		code   string
	}{
		{"too short", usernameSend{body: usernameBody("ab", usernameTestPassword)}, http.StatusBadRequest, errCodeUsernameInvalid},
		{"too long", usernameSend{body: usernameBody(strings.Repeat("a", 33), usernameTestPassword)}, http.StatusBadRequest, errCodeUsernameInvalid},
		{"space", usernameSend{body: usernameBody("new name", usernameTestPassword)}, http.StatusBadRequest, errCodeUsernameInvalid},
		{"leading space", usernameSend{body: usernameBody(" newname", usernameTestPassword)}, http.StatusBadRequest, errCodeUsernameInvalid},
		{"starts with a dot", usernameSend{body: usernameBody(".newname", usernameTestPassword)}, http.StatusBadRequest, errCodeUsernameInvalid},
		{"letter outside English", usernameSend{body: usernameBody("çelik", usernameTestPassword)}, http.StatusBadRequest, errCodeUsernameInvalid},
		{"reserved", usernameSend{body: usernameBody("System", usernameTestPassword)}, http.StatusBadRequest, errCodeUsernameRenameReserved},
		{"same name", usernameSend{body: usernameBody(before, usernameTestPassword)}, http.StatusConflict, errCodeUsernameUnchanged},
		{"taken", usernameSend{body: usernameBody("matrix-reseller", usernameTestPassword)}, http.StatusConflict, errCodeUsernameTaken},
		{"wrong password", usernameSend{body: usernameBody("fresh-name", "not the password")}, http.StatusForbidden, errCodeUsernameWrongPassword},
		{"no password", usernameSend{body: `{"username":"fresh-name"}`}, http.StatusForbidden, errCodeUsernameWrongPassword},
		{"no name", usernameSend{body: `{"current_password":"` + usernameTestPassword + `"}`}, http.StatusBadRequest, errCodeUsernameRequestInvalid},
		{"unknown field", usernameSend{body: `{"username":"fresh-name","current_password":"` + usernameTestPassword + `","role":"admin"}`}, http.StatusBadRequest, errCodeUsernameRequestInvalid},
		{"key in other letters", usernameSend{body: `{"Username":"fresh-name","current_password":"` + usernameTestPassword + `"}`}, http.StatusBadRequest, errCodeUsernameRequestInvalid},
		{"two objects", usernameSend{body: usernameBody("fresh-name", usernameTestPassword) + `{}`}, http.StatusBadRequest, errCodeUsernameRequestInvalid},
		{"no identity", usernameSend{body: usernameBody("fresh-name", usernameTestPassword), noID: true}, http.StatusPreconditionRequired, errCodeRequestIDRequired},
		{"POST", usernameSend{method: http.MethodPost, body: usernameBody("fresh-name", usernameTestPassword)}, http.StatusMethodNotAllowed, ""},
	} {
		recorder := f.send(t, id, c.send)
		if recorder.Code != c.status {
			t.Fatalf("%s: status %d, want %d: %s", c.name, recorder.Code, c.status, recorder.Body.String())
		}
		if c.code != "" {
			if got := usernameCode(t, recorder); got != c.code {
				t.Fatalf("%s: code %q, want %q", c.name, got, c.code)
			}
		}
		if got := f.nameOf(t, id); got != before {
			t.Fatalf("%s: name changed to %q", c.name, got)
		}
	}
	if !f.sessionLives(other) {
		t.Fatal("a refusal ended a session")
	}
	if rows := f.renameRows(t, id); len(rows) != 0 {
		t.Fatalf("refusals wrote %d audit rows", len(rows))
	}
}

// Names are compared exactly, as creation's UNIQUE constraint and sign-in
// compare them: a name another account holds in other letters is a different
// name, and a change of one's own letters is a change.
func TestUsernameChangeComparesNamesAsCreationAndSignInDo(t *testing.T) {
	f := newUsernameFixture(t)
	id := authzMatrixCustomerID
	recorder := f.send(t, id, usernameSend{body: usernameBody("Matrix-Customer", usernameTestPassword)})
	if recorder.Code != http.StatusOK || f.nameOf(t, id) != "Matrix-Customer" {
		t.Fatalf("own letters: %d %s", recorder.Code, recorder.Body.String())
	}
	recorder = f.send(t, id, usernameSend{body: usernameBody("MATRIX-RESELLER", usernameTestPassword)})
	if recorder.Code != http.StatusOK || f.nameOf(t, id) != "MATRIX-RESELLER" {
		t.Fatalf("another account's name in other letters: %d %s", recorder.Code, recorder.Body.String())
	}
	// Creation would allow the same names (the one rule, the one constraint).
	if err := auth.ValidateUsername("MATRIX-RESELLER"); err != nil {
		t.Fatal(err)
	}
}

// The username change and the password change share ONE re-authentication
// limit per user and client address (reauthAttemptAction), with the email change.
func TestOwnUsernameAndPasswordChangeShareOneReauthenticationLimit(t *testing.T) {
	f := newUsernameFixture(t)
	f.panel.loginLimiter = newRateLimiter(2, time.Minute)
	id := authzMatrixResellerID
	before := f.nameOf(t, id)
	passwordGuess := httptest.NewRequest(http.MethodPost, "/api/v1/auth/password", strings.NewReader(
		`{"current_password":"guess 1","new_password":"Attacker supplied password"}`))
	passwordGuess = passwordGuess.WithContext(context.WithValue(passwordGuess.Context(), callerKey, &Caller{ID: id, Role: roleReseller}))
	guessed := httptest.NewRecorder()
	f.panel.handleChangeOwnPassword(guessed, passwordGuess)
	if guessed.Code != http.StatusForbidden {
		t.Fatalf("password guess: %d %s", guessed.Code, guessed.Body.String())
	}
	recorder := f.send(t, id, usernameSend{body: usernameBody("guessed-name", "guess 2")})
	if recorder.Code != http.StatusForbidden || usernameCode(t, recorder) != errCodeUsernameWrongPassword {
		t.Fatalf("name guess: %d %s", recorder.Code, recorder.Body.String())
	}
	recorder = f.send(t, id, usernameSend{body: usernameBody("guessed-name", usernameTestPassword)})
	if recorder.Code != http.StatusTooManyRequests || usernameCode(t, recorder) != errCodeUsernameTooManyAttempts {
		t.Fatalf("after two wrong passwords: %d %s", recorder.Code, recorder.Body.String())
	}
	if source, err := os.ReadFile("account_username_handler.go"); err != nil ||
		!strings.Contains(string(source), "p.allowSensitiveAuthAttempt(r, caller.ID, reauthAttemptAction)") {
		t.Fatal("the username change does not use the shared re-authentication limit")
	}
	if got := f.nameOf(t, id); got != before {
		t.Fatalf("locked-out request changed the name to %q", got)
	}
	other := f.send(t, authzMatrixCustomerID, usernameSend{body: usernameBody("other-name", usernameTestPassword)})
	if other.Code != http.StatusOK {
		t.Fatalf("another account was locked out too: %d %s", other.Code, other.Body.String())
	}
}

func TestOwnUsernameChangeReplaysOneIdentityAndTheDigestHoldsOnlyTheName(t *testing.T) {
	f := newUsernameFixture(t)
	id := authzMatrixAdminID
	identity := strings.Repeat("c", 32)
	body := usernameBody("replayed-admin", usernameTestPassword)
	first := f.send(t, id, usernameSend{id: identity, body: body})
	if first.Code != http.StatusOK {
		t.Fatalf("first: %d %s", first.Code, first.Body.String())
	}
	again := f.send(t, id, usernameSend{id: identity, body: usernameBody("replayed-admin", "a wrong password")})
	if again.Code != http.StatusOK || again.Header().Get(requestIdentityReplayedHeader) != "1" || again.Body.String() != first.Body.String() {
		t.Fatalf("replay: %d %q %s", again.Code, again.Header().Get(requestIdentityReplayedHeader), again.Body.String())
	}
	if rows := f.renameRows(t, id); len(rows) != 1 {
		t.Fatalf("one action wrote %d audit rows", len(rows))
	}
	reused := f.send(t, id, usernameSend{id: identity, body: usernameBody("another-admin", usernameTestPassword)})
	if reused.Code != http.StatusConflict || usernameCode(t, reused) != errCodeRequestIDReused {
		t.Fatalf("reused identity: %d %s", reused.Code, reused.Body.String())
	}
	if got := f.nameOf(t, id); got != "replayed-admin" {
		t.Fatalf("name = %q", got)
	}
	var stored string
	if err := f.panel.db.GetDB().QueryRow(`SELECT request_sha256 FROM request_identities WHERE id = ?`, identity).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if stored == requestIdentityHash(http.MethodPut, ownUsernamePath, "", []byte(body)) {
		t.Fatal("the stored digest covers the password")
	}
	if stored != requestIdentityHash(http.MethodPut, ownUsernamePath, "", requestIdentityUsernameDigest([]byte(body))) {
		t.Fatal("the stored digest is not the digest of the request without its password")
	}
	if got := string(requestIdentityUsernameDigest([]byte(body))); got != `{"username":"replayed-admin"}` {
		t.Fatalf("digest input = %s", got)
	}
	for _, unreadable := range []string{
		`{"username":"x-name","Current_Password":"` + usernameTestPassword + `"}`,
		`{"username":"x-name","current_password":7}`,
		`["x-name"]`,
		`null`,
	} {
		if got := string(requestIdentityUsernameDigest([]byte(unreadable))); got != "unreadable" {
			t.Fatalf("%s: digest input %q", unreadable, got)
		}
	}
}

func TestOwnUsernameChangeNeverOverwritesAChangeMadeElsewhere(t *testing.T) {
	f := newUsernameFixture(t)
	id := authzMatrixCustomerID
	current, err := f.panel.users.GetByID(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	// The handler reads the account as it was before another change landed.
	stale := *current
	stale.Username = "earlier-name"
	f.panel.users = &authzUserRepositoryOverride{UserRepository: f.panel.users, users: map[int]*core.User{id: &stale}}
	recorder := f.send(t, id, usernameSend{body: usernameBody("mine-name", usernameTestPassword)})
	if recorder.Code != http.StatusConflict || usernameCode(t, recorder) != errCodeUsernameChangedElsewhere {
		t.Fatalf("stale read: %d %s", recorder.Code, recorder.Body.String())
	}
	if got := f.nameOf(t, id); got != current.Username {
		t.Fatalf("a change made elsewhere was overwritten with %q", got)
	}
}

func TestOwnUsernameHandlerRunsOnlyBehindTheGuard(t *testing.T) {
	panel, _, user := newTOTPSecurityPanel(t)
	request := httptest.NewRequest(http.MethodPut, ownUsernamePath,
		strings.NewReader(usernameBody("unguarded-name", "Correct horse battery staple")))
	request = request.WithContext(context.WithValue(request.Context(), callerKey, &Caller{ID: user.ID, Role: roleCustomer}))
	recorder := httptest.NewRecorder()
	panel.handleChangeOwnUsername(recorder, request)
	if recorder.Code != http.StatusPreconditionRequired || usernameCode(t, recorder) != errCodeRequestIDRequired {
		t.Fatalf("unguarded call: %d %s", recorder.Code, recorder.Body.String())
	}
	stored, err := panel.users.GetByID(context.Background(), user.ID)
	if err != nil || stored.Username != user.Username {
		t.Fatalf("unguarded call changed the name: %+v %v", stored, err)
	}
}

func TestOwnUsernameRouteGatesFollowTheEmailChange(t *testing.T) {
	put := httptest.NewRequest(http.MethodPut, ownUsernamePath, nil)
	route, ok := requestIdentityRouteFor(put)
	if !ok || route.pattern != ownUsernamePath || route.digest == nil {
		t.Fatalf("the guard does not protect PUT %s: %+v %v", ownUsernamePath, route, ok)
	}
	if _, ok := requestIdentityRouteFor(httptest.NewRequest(http.MethodPost, ownUsernamePath, nil)); ok {
		t.Fatal("the guard names POST on the username route")
	}
	if isAdminOnlyPath(ownUsernamePath) || isAdditionalUserRestrictedPath(ownUsernamePath) {
		t.Fatal("the username route is restricted by role")
	}
	if licenseRecoveryRequest(put) {
		t.Fatal("the licence gate's recovery list changed")
	}
	source, err := os.ReadFile("main.go")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(source), "http.HandleFunc(ownUsernamePath, panel.handleChangeOwnUsername)") {
		t.Fatal("main.go does not register the username route")
	}
}

// actingAsOf reads the audit row's acting_as (0 when the person acted as
// themselves).
func (f *usernameFixture) actingAsOf(t *testing.T, resourceID int) int {
	t.Helper()
	var acting int
	if err := f.panel.db.GetDB().QueryRow(
		`SELECT COALESCE(acting_as, 0) FROM audit_logs WHERE action LIKE 'user.rename:%' AND resource_type = 'user' AND resource_id = ? ORDER BY id DESC LIMIT 1`,
		resourceID).Scan(&acting); err != nil {
		t.Fatal(err)
	}
	return acting
}

// Inside a real "Log in as" session (sessions.CreateImpersonation, as the
// panel opens one), the own route renames the account being looked at and asks
// that account's password, never the operator's. The operator's own session
// and the "Log in as" session both stay; the audit names the operator acting
// as the account.
func TestOwnUsernameInsideLogInAsNeedsTheAccountsPassword(t *testing.T) {
	f := newUsernameFixture(t)
	ctx := context.Background()
	const customerPassword = "the customer's own password"
	customerHash, err := auth.HashPassword(customerPassword)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.panel.db.GetDB().Exec(`UPDATE users SET password_hash = ? WHERE id = ?`, customerHash, authzMatrixCustomerID); err != nil {
		t.Fatal(err)
	}
	logInAs, err := f.panel.sessions.CreateImpersonation(ctx, authzMatrixCustomerID, authzMatrixAdminID)
	if err != nil {
		t.Fatal(err)
	}
	before := f.nameOf(t, authzMatrixCustomerID)
	// The operator's own password is not the account's.
	recorder := f.send(t, authzMatrixCustomerID, usernameSend{body: usernameBody("taken-over", usernameTestPassword), token: logInAs})
	if recorder.Code != http.StatusForbidden || usernameCode(t, recorder) != errCodeUsernameWrongPassword {
		t.Fatalf("the operator's password inside Log in as: %d %s", recorder.Code, recorder.Body.String())
	}
	if got := f.nameOf(t, authzMatrixCustomerID); got != before {
		t.Fatalf("the customer's name changed to %q", got)
	}
	// The account's own password renames it.
	recorder = f.send(t, authzMatrixCustomerID, usernameSend{body: usernameBody("seen-by-operator", customerPassword), token: logInAs})
	if recorder.Code != http.StatusOK {
		t.Fatalf("the customer's password inside Log in as: %d %s", recorder.Code, recorder.Body.String())
	}
	if got := f.nameOf(t, authzMatrixCustomerID); got != "seen-by-operator" {
		t.Fatalf("stored %q", got)
	}
	if !f.sessionLives(logInAs) {
		t.Fatal("the Log in as session that made the change ended")
	}
	if !f.sessionLives(f.tokens[authzMatrixAdminID]) {
		t.Fatal("the operator's own session ended")
	}
	if f.sessionLives(f.tokens[authzMatrixCustomerID]) {
		t.Fatal("the customer's own other session survived")
	}
	rows := f.renameRows(t, authzMatrixCustomerID)
	if last := rows[len(rows)-1]; last.actor != authzMatrixAdminID || f.actingAsOf(t, authzMatrixCustomerID) != authzMatrixCustomerID {
		t.Fatalf("audit row %+v acting_as %d", last, f.actingAsOf(t, authzMatrixCustomerID))
	}
}

// The managed route called from inside a real "Log in as" session acts with
// the rights of the account being looked at: an administrator looking at a
// reseller may rename that reseller's customer (audited as the administrator
// acting as the reseller), and nothing outside the reseller's own accounts.
func TestManagedUsernameInsideLogInAsUsesTheAccountsRights(t *testing.T) {
	f := newUsernameFixture(t)
	logInAs, err := f.panel.sessions.CreateImpersonation(context.Background(), authzMatrixResellerID, authzMatrixAdminID)
	if err != nil {
		t.Fatal(err)
	}
	recorder := f.send(t, authzMatrixResellerID, usernameSend{path: managedUsernamePath(authzMatrixCustomerID), body: managedUsernameBody("via-log-in-as"), token: logInAs})
	if recorder.Code != http.StatusOK || f.nameOf(t, authzMatrixCustomerID) != "via-log-in-as" {
		t.Fatalf("the reseller's customer inside Log in as: %d %s", recorder.Code, recorder.Body.String())
	}
	rows := f.renameRows(t, authzMatrixCustomerID)
	if last := rows[len(rows)-1]; last.actor != authzMatrixAdminID || f.actingAsOf(t, authzMatrixCustomerID) != authzMatrixResellerID {
		t.Fatalf("audit row %+v acting_as %d", last, f.actingAsOf(t, authzMatrixCustomerID))
	}
	for _, target := range []int{authzMatrixOutsiderID, authzMatrixResellerID, authzMatrixAdminID} {
		before := f.nameOf(t, target)
		recorder := f.send(t, authzMatrixResellerID, usernameSend{path: managedUsernamePath(target), body: managedUsernameBody(fmt.Sprintf("outside-%d", target)), token: logInAs})
		if recorder.Code != http.StatusNotFound || f.nameOf(t, target) != before {
			t.Fatalf("target %d inside the reseller's Log in as: %d %s", target, recorder.Code, recorder.Body.String())
		}
	}
	if !f.sessionLives(logInAs) || !f.sessionLives(f.tokens[authzMatrixAdminID]) {
		t.Fatal("a session of the operator ended")
	}
}

// A manager's rename ends the "Log in as" sessions the renamed account had
// opened as an operator, as a password change does.
func TestManagedUsernameEndsTheRenamedAccountsLogInAsSessions(t *testing.T) {
	f := newUsernameFixture(t)
	opened, err := f.panel.sessions.CreateImpersonation(context.Background(), authzMatrixCustomerID, authzMatrixResellerID)
	if err != nil {
		t.Fatal(err)
	}
	if !f.sessionLives(opened) {
		t.Fatal("the reseller's Log in as session is not valid to begin with")
	}
	recorder := f.send(t, authzMatrixAdminID, usernameSend{path: managedUsernamePath(authzMatrixResellerID), body: managedUsernameBody("renamed-reseller")})
	if recorder.Code != http.StatusOK {
		t.Fatalf("rename the reseller: %d %s", recorder.Code, recorder.Body.String())
	}
	if f.sessionLives(opened) {
		t.Fatal("the renamed reseller's Log in as session survived")
	}
	if !f.sessionLives(f.tokens[authzMatrixCustomerID]) {
		t.Fatal("the customer's own session ended with the reseller's rename")
	}
}

// A transfer request's receiver is the text the requesting customer typed, and
// that customer reads it back in its own list. A rename touches no transfer row:
// rewriting the text would tell the customer the new sign-in name of whatever
// account it named, the administrator's included (review of PR #498, R1). The
// approver chooses the receiver; the text is never used to choose it.
// Devir isteğindeki ad müşterinin yazdığıdır; yeniden adlandırma onu değiştirmez.
func TestUsernameChangeLeavesTransferRequestsAsTheCustomerTyped(t *testing.T) {
	f := newUsernameFixture(t)
	db := f.panel.db.GetDB()
	adminOld := f.nameOf(t, authzMatrixAdminID)
	if _, err := db.Exec(`
		INSERT INTO subscription_transfers (request_id, subscription_id, status, from_owner_id, requested_to, requested_by, decided_at)
		VALUES ('open-to-admin', ?, 'requested', ?, ?, ?, NULL),
		       ('decided-to-admin', ?, 'rejected', ?, ?, ?, datetime('now'))`,
		authzMatrixCustomerSubID, authzMatrixCustomerID, adminOld, authzMatrixCustomerID,
		authzMatrixCustomerSubID, authzMatrixCustomerID, adminOld, authzMatrixCustomerID); err != nil {
		t.Fatal(err)
	}
	if recorder := f.send(t, authzMatrixAdminID, usernameSend{body: usernameBody("hidden-boss-name", usernameTestPassword)}); recorder.Code != http.StatusOK {
		t.Fatalf("own rename: %d %s", recorder.Code, recorder.Body.String())
	}
	for _, id := range []string{"open-to-admin", "decided-to-admin"} {
		var stored string
		if err := db.QueryRow(`SELECT requested_to FROM subscription_transfers WHERE request_id = ?`, id).Scan(&stored); err != nil {
			t.Fatal(err)
		}
		if stored != adminOld {
			t.Fatalf("%s: the rename rewrote the customer's text to %q", id, stored)
		}
	}
	// What the customer who made the request reads in its own list.
	recorder := f.send(t, authzMatrixCustomerID, usernameSend{method: http.MethodGet, path: transferRequestsPath, noID: true})
	if recorder.Code != http.StatusOK {
		t.Fatalf("customer's list: %d %s", recorder.Code, recorder.Body.String())
	}
	if strings.Contains(recorder.Body.String(), "hidden-boss-name") {
		t.Fatalf("the customer's list names the administrator's new user name: %s", recorder.Body.String())
	}
	var list struct {
		Requests []struct {
			RequestedTo string `json:"requested_to"`
			Status      string `json:"status"`
		} `json:"requests"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &list); err != nil {
		t.Fatal(err)
	}
	open := 0
	for _, row := range list.Requests {
		if row.RequestedTo != adminOld {
			t.Fatalf("a request reads %q, want the text the customer typed (%q)", row.RequestedTo, adminOld)
		}
		if row.Status == "requested" {
			open++
		}
	}
	if len(list.Requests) != 2 || open != 1 {
		t.Fatalf("the customer's list has %d requests (%d open), want its 2 (1 open): %s", len(list.Requests), open, recorder.Body.String())
	}
	if source, err := os.ReadFile("account_username_handler.go"); err != nil || strings.Contains(string(source), "subscription_transfers") {
		t.Fatalf("the rename must not touch transfer rows (err %v)", err)
	}
}

// The manager's change: an administrator on any account it may manage, a
// reseller on its own customer only, nobody else; the manager's password is
// not asked (as the manager's password reset), and every session of the
// renamed account ends.
func TestManagedUsernameChangeFollowsCanManageUser(t *testing.T) {
	f := newUsernameFixture(t)
	for _, c := range []struct {
		name    string
		actor   int
		target  int
		status  int
		renamed bool
	}{
		{"admin on a reseller", authzMatrixAdminID, authzMatrixResellerID, http.StatusOK, true},
		{"admin on a reseller's customer", authzMatrixAdminID, authzMatrixCustomerID, http.StatusOK, true},
		{"admin on an additional user", authzMatrixAdminID, authzMatrixAdditionalUserID, http.StatusOK, true},
		{"reseller on its own customer", authzMatrixResellerID, authzMatrixCustomerID, http.StatusOK, true},
		{"reseller on someone else's customer", authzMatrixResellerID, authzMatrixOutsiderID, http.StatusNotFound, false},
		{"reseller on the administrator", authzMatrixResellerID, authzMatrixAdminID, http.StatusNotFound, false},
		{"admin on the administrator", authzMatrixAdminID, authzMatrixAdminID, http.StatusNotFound, false},
		{"customer on another customer", authzMatrixCustomerID, authzMatrixOutsiderID, http.StatusForbidden, false},
		{"customer on itself", authzMatrixCustomerID, authzMatrixCustomerID, http.StatusForbidden, false},
		{"additional user on its owner", authzMatrixAdditionalUserID, authzMatrixCustomerID, http.StatusForbidden, false},
	} {
		before := f.nameOf(t, c.target)
		// An earlier case may have ended the actor's sessions (it renamed it).
		actorSession := f.newSessionFor(t, c.actor)
		targetSession := f.newSessionFor(t, c.target)
		want := fmt.Sprintf("m%d-%d", c.actor, c.target)
		recorder := f.send(t, c.actor, usernameSend{path: managedUsernamePath(c.target), body: managedUsernameBody(want), token: actorSession})
		if recorder.Code != c.status {
			t.Fatalf("%s: status %d, want %d: %s", c.name, recorder.Code, c.status, recorder.Body.String())
		}
		got := f.nameOf(t, c.target)
		if c.renamed {
			if got != want {
				t.Fatalf("%s: stored %q, want %q", c.name, got, want)
			}
			if f.sessionLives(targetSession) {
				t.Fatalf("%s: a session of the renamed account survived", c.name)
			}
			if !f.sessionLives(actorSession) {
				t.Fatalf("%s: the manager's own session ended", c.name)
			}
			rows := f.renameRows(t, c.target)
			last := rows[len(rows)-1]
			var details map[string]string
			_ = json.Unmarshal([]byte(last.details), &details)
			if last.actor != c.actor || last.action != "user.rename:"+want || details["from"] != before || details["to"] != want {
				t.Fatalf("%s: audit row %+v", c.name, last)
			}
		} else {
			if got != before {
				t.Fatalf("%s: name changed to %q", c.name, got)
			}
			if !f.sessionLives(targetSession) {
				t.Fatalf("%s: a refused change ended a session", c.name)
			}
		}
	}
}

func TestManagedUsernameChangeRefusals(t *testing.T) {
	f := newUsernameFixture(t)
	target := authzMatrixCustomerID
	before := f.nameOf(t, target)
	for _, c := range []struct {
		name   string
		body   string
		status int
		code   string
	}{
		{"rule", managedUsernameBody("-bad"), http.StatusBadRequest, errCodeUsernameInvalid},
		{"reserved", managedUsernameBody("system"), http.StatusBadRequest, errCodeUsernameRenameReserved},
		{"same name", managedUsernameBody(before), http.StatusConflict, errCodeUsernameUnchanged},
		{"taken", managedUsernameBody("matrix-outsider"), http.StatusConflict, errCodeUsernameTaken},
		// The manager's change asks no password and takes none.
		{"a password field", usernameBody("fresh-name", usernameTestPassword), http.StatusBadRequest, errCodeUsernameRequestInvalid},
		{"unknown field", `{"username":"fresh-name","role":"admin"}`, http.StatusBadRequest, errCodeUsernameRequestInvalid},
		{"empty object", `{}`, http.StatusBadRequest, errCodeUsernameRequestInvalid},
	} {
		recorder := f.send(t, authzMatrixAdminID, usernameSend{path: managedUsernamePath(target), body: c.body})
		if recorder.Code != c.status || usernameCode(t, recorder) != c.code {
			t.Fatalf("%s: %d %s", c.name, recorder.Code, recorder.Body.String())
		}
		if got := f.nameOf(t, target); got != before {
			t.Fatalf("%s: name changed to %q", c.name, got)
		}
	}
	if rows := f.renameRows(t, target); len(rows) != 0 {
		t.Fatalf("refusals wrote %d audit rows", len(rows))
	}
}

// Two changes racing for one name: the UNIQUE constraint inside each change's
// transaction decides, so exactly one wins and the other is told "taken".
func TestTwoUsernameChangesRacingForOneNameOneWins(t *testing.T) {
	f := newUsernameFixture(t)
	for round := 0; round < 10; round++ {
		name := fmt.Sprintf("contested-%d", round)
		targets := []int{authzMatrixCustomerID, authzMatrixOutsiderID}
		names := []string{f.nameOf(t, targets[0]), f.nameOf(t, targets[1])}
		start := make(chan struct{})
		results := make([]error, 2)
		var wait sync.WaitGroup
		for i := range targets {
			wait.Add(1)
			go func(i int) {
				defer wait.Done()
				<-start
				results[i] = f.panel.renameAccount(context.Background(), accountRename{userID: targets[i], from: names[i], to: name})
			}(i)
		}
		close(start)
		wait.Wait()
		won, taken := 0, 0
		for _, err := range results {
			switch {
			case err == nil:
				won++
			case errors.Is(err, errUsernameTaken):
				taken++
			default:
				t.Fatalf("round %d: unexpected error %v", round, err)
			}
		}
		if won != 1 || taken != 1 {
			t.Fatalf("round %d: %d won and %d were told taken", round, won, taken)
		}
		var holders int
		if err := f.panel.db.GetDB().QueryRow(`SELECT COUNT(*) FROM users WHERE username = ?`, name).Scan(&holders); err != nil || holders != 1 {
			t.Fatalf("round %d: %d accounts hold the name (%v)", round, holders, err)
		}
	}
}

// The duplicate-key rule of the email change holds here too: the name the
// digest names is the name that is written.
func TestOwnUsernameDuplicateKeysAreReadTheSameByTheHandlerAndTheDigest(t *testing.T) {
	f := newUsernameFixture(t)
	id := authzMatrixAdminID
	body := `{"username":"first-name","username":"last-name","current_password":"` + usernameTestPassword + `"}`
	if got := string(requestIdentityUsernameDigest([]byte(body))); got != `{"username":"last-name"}` {
		t.Fatalf("digest input = %s", got)
	}
	recorder := f.send(t, id, usernameSend{body: body})
	if recorder.Code != http.StatusOK || f.nameOf(t, id) != "last-name" {
		t.Fatalf("duplicate keys: %d %s, stored %q", recorder.Code, recorder.Body.String(), f.nameOf(t, id))
	}
}
