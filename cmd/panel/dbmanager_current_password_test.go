package main

import (
	"bytes"
	"context"
	"encoding/json"
	"log"
	"net/http"
	"net/http/httptest"
	"net/rpc"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

// "Enter current password" (design G.3, 13 December 2026;
// dbmanager_current_password.go). The Agent's check is a stand-in that
// answers by the value sent; the route, its rule of who may, its limits, the
// sealed store, the audit rows and the words are the real ones. Test values
// only: no value here looks like a real password, and none is printed.

const (
	currentPasswordRight = "right-test-value-1"
	currentPasswordWrong = "wrong-test-value-2"
	currentPasswordPath  = "/api/v1/domains/9902/databases/9961/users/9941/current-password"
	currentSetPath       = "/api/v1/domains/9902/databases/9961/users/9941/password"
)

type fakePasswordAgent struct {
	mu     sync.Mutex
	calls  []transport.CheckDatabaseUserPasswordRequest
	answer func(transport.CheckDatabaseUserPasswordRequest) (transport.CheckDatabaseUserPasswordResponse, error)
}

func (a *fakePasswordAgent) check(_ context.Context, req transport.CheckDatabaseUserPasswordRequest) (transport.CheckDatabaseUserPasswordResponse, error) {
	a.mu.Lock()
	a.calls = append(a.calls, req)
	answer := a.answer
	a.mu.Unlock()
	return answer(req)
}

func (a *fakePasswordAgent) count() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return len(a.calls)
}

func (a *fakePasswordAgent) set(answer func(transport.CheckDatabaseUserPasswordRequest) (transport.CheckDatabaseUserPasswordResponse, error)) {
	a.mu.Lock()
	a.answer = answer
	a.mu.Unlock()
}

func outcome(o string) func(transport.CheckDatabaseUserPasswordRequest) (transport.CheckDatabaseUserPasswordResponse, error) {
	return func(transport.CheckDatabaseUserPasswordRequest) (transport.CheckDatabaseUserPasswordResponse, error) {
		return transport.CheckDatabaseUserPasswordResponse{Outcome: o}, nil
	}
}

// byValue accepts only the right value, as an engine does.
func byValue(req transport.CheckDatabaseUserPasswordRequest) (transport.CheckDatabaseUserPasswordResponse, error) {
	if req.Password == currentPasswordRight {
		return transport.CheckDatabaseUserPasswordResponse{Outcome: transport.PasswordCheckAccepted}, nil
	}
	return transport.CheckDatabaseUserPasswordResponse{Outcome: transport.PasswordCheckRefused}, nil
}

type currentPasswordFixture struct {
	accessUsersFixture
	agent *fakePasswordAgent
}

// newCurrentPasswordFixture: the access users' fixture with no password kept
// for its users (cust_user 9941 owns database 9961, wp_user 9942 reads it).
func newCurrentPasswordFixture(t *testing.T) currentPasswordFixture {
	t.Helper()
	f := newAccessUsersFixture(t)
	f.exec(t, `UPDATE database_users SET password = '' WHERE id IN (9941, 9942, 9943)`)
	agent := &fakePasswordAgent{answer: byValue}
	f.panel.dbManager.currentPassword.check = agent.check
	return currentPasswordFixture{accessUsersFixture: f, agent: agent}
}

func (f currentPasswordFixture) send(t *testing.T, userID int, path, password string) *httptest.ResponseRecorder {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"password": password})
	return f.call(t, userID, http.MethodPost, path, string(body))
}

func (f currentPasswordFixture) stored(t *testing.T, userID int) string {
	t.Helper()
	var sealed string
	if err := f.panel.db.GetDB().QueryRow(`SELECT COALESCE(password, '') FROM database_users WHERE id = ?`, userID).Scan(&sealed); err != nil {
		t.Fatal(err)
	}
	if sealed == "" {
		return ""
	}
	plain, err := f.box.Decrypt(sealed)
	if err != nil {
		t.Fatal("the kept password does not open with the panel's key")
	}
	return plain
}

// audit is every audit row's action and details, as one text each.
func (f currentPasswordFixture) audit(t *testing.T, prefix string) []string {
	t.Helper()
	rows, err := f.panel.db.GetDB().Query(`SELECT action, COALESCE(details, '') FROM audit_logs WHERE action LIKE ? ORDER BY id`, prefix+"%")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var action, details string
		if err := rows.Scan(&action, &details); err != nil {
			t.Fatal(err)
		}
		out = append(out, action+" "+details)
	}
	return out
}

func refusalOf(t *testing.T, got *httptest.ResponseRecorder) dbmRefusalBody {
	t.Helper()
	var body dbmRefusalBody
	if err := json.Unmarshal(got.Body.Bytes(), &body); err != nil || body.State == nil {
		t.Fatalf("not a refusal with its state: %d", got.Code)
	}
	if body.Code != body.State.Code || body.Error != body.State.Words["en"] {
		t.Fatalf("the refusal and its state disagree: %s / %s", body.Code, body.State.Code)
	}
	return body
}

// currentPasswordLog collects the panel's log lines for the test.
func currentPasswordLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	saved, flags := log.Writer(), log.Flags()
	log.SetOutput(&buf)
	t.Cleanup(func() {
		log.SetOutput(saved)
		log.SetFlags(flags)
	})
	return &buf
}

// noPassword fails when a sent value is anywhere the panel writes.
func noPassword(t *testing.T, f currentPasswordFixture, logs *bytes.Buffer, bodies ...*httptest.ResponseRecorder) {
	t.Helper()
	for _, value := range []string{currentPasswordRight, currentPasswordWrong} {
		if strings.Contains(logs.String(), value) {
			t.Fatal("a sent password is in the panel's log")
		}
		for _, row := range f.audit(t, "") {
			if strings.Contains(row, value) {
				t.Fatal("a sent password is in an audit row")
			}
		}
		for _, got := range bodies {
			if strings.Contains(got.Body.String(), value) {
				t.Fatal("a sent password is in an answer")
			}
			for name, values := range got.Header() {
				if strings.Contains(name+strings.Join(values, ","), value) {
					t.Fatal("a sent password is in an answer's header")
				}
			}
		}
	}
}

// Accepted, refused and already kept: the password is kept, sealed, only
// after the database accepted it; a refusal writes nothing; design G.3's
// words; one audit row per attempt; the value is nowhere the panel writes.
func TestCurrentPasswordIsKeptOnlyWhenTheDatabaseAcceptsIt(t *testing.T) {
	logs := currentPasswordLog(t)
	f := newCurrentPasswordFixture(t)

	refused := f.send(t, authzMatrixCustomerID, currentPasswordPath, currentPasswordWrong)
	if refused.Code != http.StatusConflict {
		t.Fatalf("wrong password: %d", refused.Code)
	}
	body := refusalOf(t, refused)
	if body.Code != string(dbmCodePasswordNotAccepted) || body.State.Kind != dbmKindVerified || body.State.Who != dbmWhoPerson {
		t.Fatalf("wrong password: %+v", body.State)
	}
	if body.State.Words["en"] != "The database did not accept this password. Check it and try again." ||
		body.State.Words["tr"] != "Veritabanı bu parolayı kabul etmedi. Denetleyip yeniden deneyin." {
		t.Fatalf("not design G.3's words: %q / %q", body.State.Words["en"], body.State.Words["tr"])
	}
	if f.stored(t, 9941) != "" {
		t.Fatal("a refused password was kept")
	}

	kept := f.send(t, authzMatrixCustomerID, currentPasswordPath, currentPasswordRight)
	if kept.Code != http.StatusOK || strings.TrimSpace(kept.Body.String()) != `{"kept":true}` {
		t.Fatalf("right password: %d %s", kept.Code, kept.Body.String())
	}
	if f.stored(t, 9941) != currentPasswordRight {
		t.Fatal("the kept password is not the one the database accepted")
	}
	// What the Agent was asked: this user on this server's own engine and
	// its database; nothing that names a system account (the Agent's client
	// runs as the panel's own account); the panel's other users untouched.
	f.agent.mu.Lock()
	last := f.agent.calls[len(f.agent.calls)-1]
	f.agent.mu.Unlock()
	if last.User.Engine != "mysql" || last.User.Username != "cust_user" || last.Database != "customer_matrix_test_shop" {
		t.Fatalf("the check asked for %+v", last.User)
	}
	if encoded, _ := json.Marshal(last); strings.Contains(string(encoded), "customer.matrix.test") || strings.Contains(string(encoded), "9902") {
		t.Fatal("the request names the site")
	}
	if f.stored(t, 9942) != "" {
		t.Fatal("another user's record changed")
	}
	if len(f.native.passwords) != 0 {
		t.Fatal("a password was changed on the database server")
	}

	// Kept already: refused as not applicable, the database not asked, the
	// kept one not replaced.
	calls := f.agent.count()
	again := f.send(t, authzMatrixCustomerID, currentPasswordPath, currentPasswordWrong)
	if again.Code != http.StatusConflict || refusalOf(t, again).Code != string(dbmCodePasswordAlreadyKept) || f.agent.count() != calls {
		t.Fatalf("already kept: %d %s", again.Code, again.Body.String())
	}
	if f.stored(t, 9941) != currentPasswordRight {
		t.Fatal("a kept password was replaced")
	}

	rows := f.audit(t, "database_user_password_")
	if len(rows) != 3 || !strings.HasPrefix(rows[0], "database_user_password_refused:cust_user") ||
		!strings.HasPrefix(rows[1], "database_user_password_stored:cust_user") ||
		!strings.HasPrefix(rows[2], "database_user_password_unchecked:cust_user") || !strings.Contains(rows[2], string(dbmCodePasswordAlreadyKept)) {
		t.Fatalf("audit rows %q", rows)
	}
	noPassword(t, f, logs, refused, kept, again)
}

// Five refused passwords in ten minutes per database user; the sixth is
// refused without asking the database (even the right one), with how long to
// wait; another user of the same person is still checked.
func TestCurrentPasswordLimitsGuessingPerDatabaseUser(t *testing.T) {
	logs := currentPasswordLog(t)
	f := newCurrentPasswordFixture(t)
	var answers []*httptest.ResponseRecorder
	for i := 0; i < dbmCurrentPasswordUserLimit; i++ {
		got := f.send(t, authzMatrixCustomerID, currentPasswordPath, currentPasswordWrong)
		if got.Code != http.StatusConflict || refusalOf(t, got).Code != string(dbmCodePasswordNotAccepted) {
			t.Fatalf("attempt %d: %d %s", i+1, got.Code, got.Body.String())
		}
		answers = append(answers, got)
	}
	if f.agent.count() != dbmCurrentPasswordUserLimit {
		t.Fatalf("the database was asked %d times", f.agent.count())
	}
	limited := f.send(t, authzMatrixCustomerID, currentPasswordPath, currentPasswordRight)
	answers = append(answers, limited)
	if limited.Code != http.StatusTooManyRequests || limited.Header().Get("Retry-After") == "" {
		t.Fatalf("sixth attempt: %d %q", limited.Code, limited.Header().Get("Retry-After"))
	}
	body := refusalOf(t, limited)
	if body.Code != string(dbmCodePasswordTries) || body.State.Kind != dbmKindVerified || body.State.Who != dbmWhoPerson ||
		!strings.Contains(body.State.Words["en"], "Wait 10 minutes") || !strings.Contains(body.State.Words["tr"], "10 dakika bekleyin") {
		t.Fatalf("the limit's words: %+v", body.State)
	}
	if f.agent.count() != dbmCurrentPasswordUserLimit {
		t.Fatal("the sixth attempt reached the database")
	}
	if f.stored(t, 9941) != "" {
		t.Fatal("a password was kept past the limit")
	}
	// The limit is the database user's: wp_user is still checked.
	other := f.send(t, authzMatrixCustomerID, "/api/v1/domains/9902/databases/9961/users/9942/current-password", currentPasswordRight)
	if other.Code != http.StatusOK || f.stored(t, 9942) != currentPasswordRight {
		t.Fatalf("another user: %d", other.Code)
	}
	rows := f.audit(t, "database_user_password_limited:cust_user")
	if len(rows) != 1 || !strings.Contains(rows[0], `"limit":"user"`) {
		t.Fatalf("limited rows %q", rows)
	}
	if strings.Contains(body.State.Words["en"], "You tried") {
		t.Fatalf("the user's limit gave the person's words: %q", body.State.Words["en"])
	}
	noPassword(t, f, logs, append(answers, other)...)
}

// Per person: twenty passwords sent to a database in ten minutes, whatever
// the user; answers that are not refusals do not count toward a user's
// limit.
func TestCurrentPasswordLimitsEachPerson(t *testing.T) {
	f := newCurrentPasswordFixture(t)
	f.agent.set(outcome(transport.PasswordCheckNoAnswer))
	for i := 0; i < dbmCurrentPasswordPersonLimit; i++ {
		if got := f.send(t, authzMatrixCustomerID, currentPasswordPath, currentPasswordWrong); got.Code != http.StatusServiceUnavailable {
			t.Fatalf("attempt %d: %d", i+1, got.Code)
		}
	}
	got := f.send(t, authzMatrixCustomerID, "/api/v1/domains/9902/databases/9961/users/9942/current-password", currentPasswordRight)
	if got.Code != http.StatusTooManyRequests || refusalOf(t, got).Code != string(dbmCodePasswordTries) || f.agent.count() != dbmCurrentPasswordPersonLimit {
		t.Fatalf("person's limit: %d, asked %d", got.Code, f.agent.count())
	}
	// The person's own limit says so: not the database user's (wp_user has
	// no refused password at all), with when to try again; the audit row
	// names the person's limit.
	words := refusalOf(t, got).State.Words
	if words["en"] != "You tried many passwords in the last ten minutes, for this or other database users, so the panel did not ask the database this time. Nothing was kept. Wait 10 minutes, then try again." ||
		words["tr"] != "Son on dakikada bu ya da başka veritabanı kullanıcıları için çok sayıda parola denediniz; bu yüzden panel bu kez veritabanına sormadı. Hiçbir şey saklanmadı. 10 dakika bekleyin, sonra yeniden deneyin." {
		t.Fatalf("the person's limit's words: %q / %q", words["en"], words["tr"])
	}
	if rows := f.audit(t, "database_user_password_limited:wp_user"); len(rows) != 1 || !strings.Contains(rows[0], `"limit":"person"`) {
		t.Fatalf("limited rows %q", rows)
	}
	// Another person is not limited by it.
	f.agent.set(byValue)
	if got := f.send(t, authzMatrixResellerID, "/api/v1/domains/9902/databases/9961/users/9942/current-password", currentPasswordRight); got.Code != http.StatusOK {
		t.Fatalf("another person: %d %s", got.Code, got.Body.String())
	}
}

// An unknown result or an unmet prerequisite is never "refused": it says so,
// keeps nothing and does not count toward the user's limit.
func TestCurrentPasswordUnknownAndPrerequisitesAreNeverRefusals(t *testing.T) {
	logs := currentPasswordLog(t)
	f := newCurrentPasswordFixture(t)
	cases := []struct {
		name    string
		answer  func(transport.CheckDatabaseUserPasswordRequest) (transport.CheckDatabaseUserPasswordResponse, error)
		status  int
		code    dbmCode
		kind    string
		adminTo string
	}{
		{"deadline", func(transport.CheckDatabaseUserPasswordRequest) (transport.CheckDatabaseUserPasswordResponse, error) {
			return transport.CheckDatabaseUserPasswordResponse{}, context.DeadlineExceeded
		}, http.StatusServiceUnavailable, dbmCodePasswordNoAnswer, dbmKindUnknown, "try_again"},
		{"no answer", outcome(transport.PasswordCheckNoAnswer), http.StatusServiceUnavailable, dbmCodePasswordNoAnswer, dbmKindUnknown, "try_again"},
		{"an answer the panel does not know", outcome("something-new"), http.StatusServiceUnavailable, dbmCodePasswordNoAnswer, dbmKindUnknown, "try_again"},
		{"engine stopped", outcome(transport.PasswordCheckEngineDown), http.StatusConflict, dbmCodePasswordEngineDown, dbmKindPrerequisite, "start_engine"},
		{"not checkable", outcome(transport.PasswordCheckNotCheckable), http.StatusConflict, dbmCodePasswordNotCheckable, dbmKindVerified, "none"},
		{"privileged", outcome(transport.PasswordCheckPrivileged), http.StatusConflict, dbmCodePrivilegedUser, dbmKindVerified, "give_own_user"},
		{"a name the Agent does not use", outcome(transport.PasswordCheckInvalid), http.StatusConflict, dbmCodePasswordNameUnusable, dbmKindVerified, "set_new_password"},
		{"older Agent", func(transport.CheckDatabaseUserPasswordRequest) (transport.CheckDatabaseUserPasswordResponse, error) {
			return transport.CheckDatabaseUserPasswordResponse{}, rpc.ServerError("rpc: can't find method " + dbmCurrentPasswordAgentMethod)
		}, http.StatusConflict, dbmCodePasswordUnfinished, dbmKindPrerequisite, "finish_update"},
	}
	var answers []*httptest.ResponseRecorder
	for _, c := range cases {
		f.agent.set(c.answer)
		for _, reader := range []int{authzMatrixCustomerID, authzMatrixAdminID} {
			got := f.send(t, reader, currentPasswordPath, currentPasswordRight)
			answers = append(answers, got)
			if got.Code != c.status {
				t.Fatalf("%s (%d): %d %s", c.name, reader, got.Code, got.Body.String())
			}
			body := refusalOf(t, got)
			if body.Code == string(dbmCodePasswordNotAccepted) || body.Code != string(c.code) || body.State.Kind != c.kind {
				t.Fatalf("%s (%d): %+v", c.name, reader, body.State)
			}
			want := c.adminTo
			if reader == authzMatrixCustomerID && dbmAdminActs[body.State.Who] {
				want = "none"
			}
			if body.State.Next != want {
				t.Fatalf("%s (%d): next %q, want %q", c.name, reader, body.State.Next, want)
			}
			if reader == authzMatrixCustomerID && (strings.Contains(body.State.Words["en"], "journalctl") || strings.Contains(body.State.Words["en"], "DBM_")) {
				t.Fatalf("%s: a customer reads %q", c.name, body.State.Words["en"])
			}
		}
		if f.stored(t, 9941) != "" {
			t.Fatalf("%s: a password was kept", c.name)
		}
	}
	// The older Agent's words say the update is not finished.
	f.agent.set(cases[len(cases)-1].answer)
	if words := refusalOf(t, f.send(t, authzMatrixAdminID, currentPasswordPath, currentPasswordRight)).State.Words; !strings.Contains(words["en"], "update is not finished") || !strings.Contains(words["tr"], "güncellemesi bitmedi") {
		t.Fatalf("older Agent: %q", words["en"])
	}
	// This window's own words, for every reader: an administrator account
	// says nothing was kept and nothing of opening the tool; a name the
	// Agent does not use says so and offers a new password, not the access
	// rules' words.
	for _, reader := range []int{authzMatrixCustomerID, authzMatrixAdminID} {
		f.agent.set(outcome(transport.PasswordCheckPrivileged))
		words := refusalOf(t, f.send(t, reader, currentPasswordPath, currentPasswordRight)).State.Words
		if words["en"] != "This user has rights over the whole database server, and the panel does not keep the password of such a user. Nothing was kept." ||
			words["tr"] != "Bu kullanıcı bütün veritabanı sunucusu üzerinde yetkili ve panel böyle bir kullanıcının parolasını saklamaz. Hiçbir şey saklanmadı." {
			t.Fatalf("privileged (%d): %q / %q", reader, words["en"], words["tr"])
		}
		f.agent.set(outcome(transport.PasswordCheckInvalid))
		invalid := refusalOf(t, f.send(t, reader, currentPasswordPath, currentPasswordRight)).State
		words = invalid.Words
		// The Agent answers "invalid" for a database name it cannot use as
		// well (the small last round of 14 December 2026): the sentence names
		// both, and the next action stays a new password.
		if words["en"] != "The panel cannot check a password for this user and this database, because the user's or the database's name is one it cannot use here. Nothing was kept. Set a new password for this user instead." ||
			words["tr"] != "Panel bu kullanıcı ve bu veritabanı için parola deneyemiyor, çünkü kullanıcının ya da veritabanının adı panelin burada kullanamadığı bir ad. Hiçbir şey saklanmadı. Bunun yerine bu kullanıcıya yeni bir parola verin." ||
			invalid.Next != "set_new_password" {
			t.Fatalf("invalid (%d): %q / %q", reader, words["en"], words["tr"])
		}
	}
	// None of them counted toward the user's limit: the database is still asked.
	f.agent.set(byValue)
	if got := f.send(t, authzMatrixAdminID, currentPasswordPath, currentPasswordRight); got.Code != http.StatusOK {
		t.Fatalf("after unknown results: %d %s", got.Code, got.Body.String())
	}
	if rows := f.audit(t, "database_user_password_unchecked:cust_user"); len(rows) != 2*len(cases)+1+4 {
		t.Fatalf("unchecked rows: %d", len(rows))
	}
	noPassword(t, f, logs, answers...)
}

// A database on another server, and input the panel refuses before anything
// is looked up: the database is never asked, nothing is kept, and the value
// is never echoed.
func TestCurrentPasswordRefusesWhatItCannotCheck(t *testing.T) {
	logs := currentPasswordLog(t)
	f := newCurrentPasswordFixture(t)
	f.exec(t, `INSERT INTO databases_v2 (id, server_id, subscription_id, domain_id, name) VALUES (9963, 9922, 9802, 9902, 'customer_matrix_test_far')`)
	f.exec(t, `INSERT INTO database_user_grants (database_id, user_id, privileges) VALUES (9963, 9943, 'ALL')`)
	far := f.send(t, authzMatrixCustomerID, "/api/v1/domains/9902/databases/9963/users/9943/current-password", currentPasswordRight)
	if far.Code != http.StatusConflict || refusalOf(t, far).Code != string(dbmCodeNotLocal) || f.agent.count() != 0 || f.stored(t, 9943) != "" {
		t.Fatalf("another server: %d %s", far.Code, far.Body.String())
	}
	bad := []string{
		`{"password":""}`,
		`{"password":"` + strings.Repeat("x", transport.MaxCurrentPasswordBytes+1) + `"}`,
		`{"password":"wrong-test-value-2\u0000"}`,
		`{"password":"wrong-test-value-2","extra":1}`,
		`{"password":`,
	}
	answers := []*httptest.ResponseRecorder{far}
	for _, body := range bad {
		got := f.call(t, authzMatrixCustomerID, http.MethodPost, currentPasswordPath, body)
		answers = append(answers, got)
		if got.Code != http.StatusBadRequest {
			t.Fatalf("%.30q: %d", body, got.Code)
		}
	}
	if f.agent.count() != 0 || f.stored(t, 9941) != "" {
		t.Fatal("refused input reached the database or was kept")
	}
	if got := f.call(t, authzMatrixCustomerID, http.MethodGet, currentPasswordPath, ""); got.Code == http.StatusOK {
		t.Fatalf("GET: %d", got.Code)
	}
	noPassword(t, f, logs, answers...)
}

// Who may: exactly who may set a new password for that user. Each case runs
// both routes on fresh fixtures and compares: allowed by both or refused by
// both with the same status. An API token reaches neither route.
func TestCurrentPasswordWhoMayIsTheSetPasswordRule(t *testing.T) {
	type scenario struct {
		name  string
		user  int
		path  string
		setup func(t *testing.T, f currentPasswordFixture)
		// token: the session to use instead of the user's (log in as).
		token func(t *testing.T, f currentPasswordFixture) string
		allow bool
	}
	setPath := func(current string) string { return strings.TrimSuffix(current, "current-password") + "password" }
	teamMember := func(mode string) func(t *testing.T, f currentPasswordFixture) {
		return func(t *testing.T, f currentPasswordFixture) {
			f.exec(t, `INSERT INTO additional_user_domain_permissions (user_id, domain_id, capability, mode) VALUES (9710, 9902, 'databases', ?)`, mode)
		}
	}
	scenarios := []scenario{
		{name: "the customer", user: authzMatrixCustomerID, path: currentPasswordPath, allow: true},
		{name: "the customer's reseller", user: authzMatrixResellerID, path: currentPasswordPath, allow: true},
		{name: "the administrator", user: authzMatrixAdminID, path: currentPasswordPath, allow: true},
		{name: "another customer", user: 9708, path: currentPasswordPath},
		{name: "another reseller", user: 9707, path: currentPasswordPath},
		{name: "an outsider", user: authzMatrixOutsiderID, path: currentPasswordPath},
		{name: "a team member who manages databases", user: authzMatrixAdditionalUserID, path: currentPasswordPath, setup: teamMember("manage"), allow: true},
		{name: "a team member who views databases", user: authzMatrixAdditionalUserID, path: currentPasswordPath, setup: teamMember("view")},
		{name: "a team member without databases", user: authzMatrixAdditionalUserID, path: currentPasswordPath},
		{name: "the customer of a suspended subscription", user: authzMatrixCustomerID, path: currentPasswordPath,
			setup: func(t *testing.T, f currentPasswordFixture) {
				f.exec(t, `UPDATE subscriptions SET status = 'suspended' WHERE id = 9802`)
			}},
		{name: "the administrator on a suspended subscription", user: authzMatrixAdminID, path: currentPasswordPath, allow: true,
			setup: func(t *testing.T, f currentPasswordFixture) {
				f.exec(t, `UPDATE subscriptions SET status = 'suspended' WHERE id = 9802`)
			}},
		{name: "the customer without the databases right", user: authzMatrixCustomerID, path: currentPasswordPath,
			setup: func(t *testing.T, f currentPasswordFixture) {
				currentPasswordSetCustom(t, f, 9802, newRightsSet(false, true, everyPermissionBut(rightDatabases)...))
			}},
		{name: "log in as the customer", user: authzMatrixCustomerID, path: currentPasswordPath, allow: true,
			token: func(t *testing.T, f currentPasswordFixture) string {
				token, err := f.panel.sessions.CreateImpersonation(context.Background(), authzMatrixCustomerID, authzMatrixAdminID)
				if err != nil {
					t.Fatal(err)
				}
				return token
			}},
		{name: "a user of another database", user: authzMatrixCustomerID, path: "/api/v1/domains/9902/databases/9962/users/9941/current-password"},
		{name: "a user that does not exist", user: authzMatrixCustomerID, path: "/api/v1/domains/9902/databases/9961/users/99999/current-password"},
		{name: "a database that does not exist", user: authzMatrixCustomerID, path: "/api/v1/domains/9902/databases/99999/users/9941/current-password"},
	}
	run := func(t *testing.T, s scenario, path, body string) (*httptest.ResponseRecorder, currentPasswordFixture) {
		f := newCurrentPasswordFixture(t)
		f.agent.set(outcome(transport.PasswordCheckAccepted))
		if s.setup != nil {
			s.setup(t, f)
		}
		token := f.tokens[s.user]
		if s.token != nil {
			token = s.token(t, f)
		}
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
		got := httptest.NewRecorder()
		f.handler.ServeHTTP(got, req)
		return got, f
	}
	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			current, cf := run(t, s, s.path, `{"password":"`+currentPasswordRight+`"}`)
			set, _ := run(t, s, setPath(s.path), `{"password":"N3w-Test-Valu3!xyz"}`)
			currentAllowed := current.Code == http.StatusOK
			setAllowed := set.Code == http.StatusOK
			if currentAllowed != s.allow || setAllowed != s.allow {
				t.Fatalf("current %d, set %d, want allowed=%v: %s", current.Code, set.Code, s.allow, current.Body.String())
			}
			if !s.allow && current.Code != set.Code {
				t.Fatalf("refused differently: current %d, set %d", current.Code, set.Code)
			}
			if !s.allow && (cf.agent.count() != 0 || cf.stored(t, 9941) != "") {
				t.Fatal("a refused caller reached the database or kept a password")
			}
		})
	}
	// An API token reaches neither route.
	for _, path := range []string{currentPasswordPath, currentSetPath} {
		if _, ok := apiTokenRouteFor(httptest.NewRequest(http.MethodPost, path, nil)); ok {
			t.Fatalf("an API token reaches %s", path)
		}
	}
}

// currentPasswordSetCustom stores a Custom rights set for a subscription (as
// rightsFixture.setCustom).
func currentPasswordSetCustom(t *testing.T, f currentPasswordFixture, subID int, set rightsSet) {
	t.Helper()
	ctx := context.Background()
	tx, err := f.panel.db.GetDB().BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	limits, err := loadSubscriptionLimits(ctx, tx, subID)
	if err != nil {
		t.Fatal(err)
	}
	if err := setSubscriptionCustom(ctx, tx, subID, set, limits); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
}

// One check at a time per database user: a second request waits for the
// first, so the limit is counted before the next asks the database.
func TestCurrentPasswordOneCheckAtATimePerUser(t *testing.T) {
	f := newCurrentPasswordFixture(t)
	release := make(chan struct{})
	started := make(chan struct{}, 8)
	f.agent.set(func(transport.CheckDatabaseUserPasswordRequest) (transport.CheckDatabaseUserPasswordResponse, error) {
		started <- struct{}{}
		<-release
		return transport.CheckDatabaseUserPasswordResponse{Outcome: transport.PasswordCheckRefused}, nil
	})
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			f.send(t, authzMatrixCustomerID, currentPasswordPath, currentPasswordWrong)
		}()
	}
	<-started
	select {
	case <-started:
		t.Fatal("two checks of one user ran at once")
	case <-time.After(300 * time.Millisecond):
	}
	close(release)
	wg.Wait()
	if f.agent.count() != 2 {
		t.Fatalf("asked %d times", f.agent.count())
	}
}

// A refusal that comes before the check is answered every time, but a loop
// of it writes one audit row per person, user and kind in ten minutes; the
// memory of it is bounded.
func TestCurrentPasswordRefusalLoopWritesOneAuditRow(t *testing.T) {
	f := newCurrentPasswordFixture(t)
	if got := f.send(t, authzMatrixCustomerID, currentPasswordPath, currentPasswordRight); got.Code != http.StatusOK {
		t.Fatalf("keep: %d", got.Code)
	}
	for i := 0; i < 25; i++ {
		got := f.send(t, authzMatrixCustomerID, currentPasswordPath, currentPasswordWrong)
		if got.Code != http.StatusConflict || refusalOf(t, got).Code != string(dbmCodePasswordAlreadyKept) {
			t.Fatalf("attempt %d: %d", i+1, got.Code)
		}
	}
	if rows := f.audit(t, "database_user_password_unchecked:cust_user"); len(rows) != 1 {
		t.Fatalf("already kept, looped: %d rows", len(rows))
	}
	// Another person's refusal of the same kind is its own row.
	if got := f.send(t, authzMatrixAdminID, currentPasswordPath, currentPasswordWrong); got.Code != http.StatusConflict {
		t.Fatalf("administrator: %d", got.Code)
	}
	if rows := f.audit(t, "database_user_password_unchecked:cust_user"); len(rows) != 2 {
		t.Fatalf("another person: %d rows", len(rows))
	}
	// A looped limit: one row.
	g := &dbmCurrentPasswordGuard{}
	now := time.Now()
	if !g.firstRefusal("a", now) || g.firstRefusal("a", now.Add(time.Minute)) || !g.firstRefusal("a", now.Add(dbmCurrentPasswordWindow)) {
		t.Fatal("the window")
	}
	// Bounded: a full memory of fresh keys writes the row and remembers
	// nothing more; old keys leave first.
	for i := 0; len(g.audited) < dbmCurrentPasswordAuditedCap; i++ {
		g.firstRefusal("k"+strconv.Itoa(i), now.Add(dbmCurrentPasswordWindow))
	}
	if !g.firstRefusal("new", now.Add(dbmCurrentPasswordWindow)) || len(g.audited) > dbmCurrentPasswordAuditedCap {
		t.Fatalf("full memory: %d", len(g.audited))
	}
	if !g.firstRefusal("later", now.Add(3*dbmCurrentPasswordWindow)) || len(g.audited) != 1 {
		t.Fatalf("expired keys stayed: %d", len(g.audited))
	}
}

// The Agent's whole check ends before the panel stops waiting for its
// answer, so a database user's turn is never given to a second check while
// the first still signs in. The margin covers the end of the sign-in's
// process and the answer's way back.
func TestCurrentPasswordCheckEndsBeforeThePanelStopsWaiting(t *testing.T) {
	wait, err := agentRPCTimeout(dbmCurrentPasswordAgentMethod)
	if err != nil {
		t.Fatal(err)
	}
	if transport.CurrentPasswordCheckDeadline <= 0 || transport.CurrentPasswordCheckDeadline+3*time.Second > wait {
		t.Fatalf("the Agent's check ends at %v, the panel waits %v", transport.CurrentPasswordCheckDeadline, wait)
	}
}

// The rows of the states table and their words: an older Agent is an unmet
// prerequisite of the administrator, never a refused password; the card's
// "not stored" state offers "Enter current password" with design G.3's words.
func TestCurrentPasswordStatesAndWords(t *testing.T) {
	if row := dbmStateFor(dbmCodePasswordUnfinished); row.Kind != dbmKindPrerequisite || row.Who != dbmWhoAdmin {
		t.Fatalf("older Agent: %+v", row)
	}
	if row := dbmStateFor(dbmCodePasswordNoAnswer); row.Kind != dbmKindUnknown {
		t.Fatalf("no answer: %+v", row)
	}
	for _, reader := range []dbmReader{dbmReaderCustomer, dbmReaderAdmin} {
		state := dbmStateOf(dbmCodeNoPassword, reader, 0, 0)
		if state.Next != dbmNextEnterCurrentPassword ||
			state.Words["en"] != "This user's password is not stored in the panel, so the tool cannot open as it. Enter the user's current password; the panel checks it and keeps it." ||
			state.Words["tr"] != "Bu kullanıcının parolası panelde kayıtlı değil, bu yüzden araç onunla açılamıyor. Kullanıcının şu anki parolasını girin; panel onu dener ve saklar." {
			t.Fatalf("not stored (%d): %+v", reader, state)
		}
	}
	for minutes, want := range map[int][2]string{0: {"Wait a few minutes", "birkaç dakika bekleyin"}, 1: {"Wait 1 minute,", "1 dakika bekleyin"}, 7: {"Wait 7 minutes", "7 dakika bekleyin"}} {
		words := dbmPasswordTriesWords(minutes)
		if !strings.Contains(words["en"], want[0]) || !strings.Contains(strings.ToLower(words["tr"]), want[1]) {
			t.Fatalf("%d: %q / %q", minutes, words["en"], words["tr"])
		}
	}
	policy, err := agentRPCPolicyForMethod(dbmCurrentPasswordAgentMethod)
	if err != nil || policy.timeout != agentRPCQuickReadTimeout {
		t.Fatalf("the Agent call's policy: %+v %v", policy, err)
	}
}

// "Not checkable" is also the panel's own service account, MySQL in
// MariaDB's place, no 'user'@'localhost' account and (PostgreSQL) a database
// the user may not use: no reader is told the database server does not check
// the password; the administrator's sentence names the database; the
// customer's and reseller's offers no new password (the state's next is none).
func TestCurrentPasswordNotCheckableWordsFitEveryState(t *testing.T) {
	for _, reader := range []dbmReader{dbmReaderCustomer, dbmReaderAdmin} {
		words := dbmStateOf(dbmCodePasswordNotCheckable, reader, 0, 0).Words
		for _, blame := range []string{"does not check", "without checking", "denetlemiyor", "denetlemeden"} {
			if strings.Contains(words["en"], blame) || strings.Contains(words["tr"], blame) {
				t.Fatalf("reader %d blames the database server's check (%q): %+v", reader, blame, words)
			}
		}
		if reader == dbmReaderAdmin && (!strings.Contains(words["en"], "not to this database") || !strings.Contains(words["tr"], "bu veritabanına")) {
			t.Fatalf("the administrator's sentence does not name the database: %+v", words)
		}
		if reader == dbmReaderCustomer && (strings.Contains(strings.ToLower(words["en"]), "set a new password") || strings.Contains(words["tr"], "yeni bir parola")) {
			t.Fatalf("the customer's sentence offers a new password: %+v", words)
		}
	}
}
