package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// The language a person reads the panel in (migration 090): everyone reads
// and writes only their own, "Log in as" leaves the person's alone, and a
// language the panel does not offer is refused.

type accountLanguageFixture struct {
	authzMatrixFixture
	handler http.Handler
}

func newAccountLanguageFixture(t *testing.T) *accountLanguageFixture {
	t.Helper()
	base := newAuthzMatrixFixture(t)
	seedAdditionalUserSession(t, &base)
	mux := http.NewServeMux()
	mux.HandleFunc(accountLanguagePath, base.panel.handleAccountLanguage)
	return &accountLanguageFixture{authzMatrixFixture: base, handler: csrfProtect(provingAuth(base.panel, mux))}
}

func (f *accountLanguageFixture) send(t *testing.T, token, method, body string) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(method, accountLanguagePath, strings.NewReader(body))
	request.Host = "panel.example.test"
	request.Header.Set("Origin", "https://panel.example.test")
	request.Header.Set("Content-Type", "application/json")
	if token != "" {
		request.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
	}
	recorder := httptest.NewRecorder()
	f.handler.ServeHTTP(recorder, request)
	return recorder
}

// stored is every account's language, read from the table itself.
func (f *accountLanguageFixture) stored(t *testing.T) map[int]string {
	t.Helper()
	rows, err := f.panel.db.GetDB().Query(`SELECT id, language FROM users`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	out := map[int]string{}
	for rows.Next() {
		var id int
		var language string
		if err := rows.Scan(&id, &language); err != nil {
			t.Fatal(err)
		}
		if language != "" {
			out[id] = language
		}
	}
	return out
}

func TestAccountLanguageIsEachPersonsOwn(t *testing.T) {
	f := newAccountLanguageFixture(t)
	for _, id := range []int{authzMatrixAdminID, authzMatrixResellerID, authzMatrixCustomerID, authzMatrixAdditionalUserID} {
		if got := f.send(t, f.tokens[id], http.MethodGet, ""); got.Code != http.StatusOK || strings.TrimSpace(got.Body.String()) != `{"language":""}` {
			t.Fatalf("user %d starts with %d %s", id, got.Code, got.Body.String())
		}
	}
	if got := f.send(t, f.tokens[authzMatrixCustomerID], http.MethodPut, `{"language":"tr"}`); got.Code != http.StatusOK || strings.TrimSpace(got.Body.String()) != `{"language":"tr"}` {
		t.Fatalf("PUT answered %d %s", got.Code, got.Body.String())
	}
	// A team member saves their own, not their customer's.
	if got := f.send(t, f.tokens[authzMatrixAdditionalUserID], http.MethodPut, `{"language":"en"}`); got.Code != http.StatusOK {
		t.Fatalf("team member: %d %s", got.Code, got.Body.String())
	}
	stored := f.stored(t)
	if len(stored) != 2 || stored[authzMatrixCustomerID] != "tr" || stored[authzMatrixAdditionalUserID] != "en" {
		t.Fatalf("stored: %v", stored)
	}
	// The administrator cannot name another account either: there is no field for it.
	if got := f.send(t, f.tokens[authzMatrixAdminID], http.MethodPut, `{"language":"en","user_id":1}`); got.Code != http.StatusBadRequest {
		t.Fatalf("another account named: %d", got.Code)
	}
	// Saving it signed nobody out.
	if got := f.send(t, f.tokens[authzMatrixCustomerID], http.MethodGet, ""); got.Code != http.StatusOK || !strings.Contains(got.Body.String(), `"tr"`) {
		t.Fatalf("after saving: %d %s", got.Code, got.Body.String())
	}
}

func TestAccountLanguageRefusesWhatThePanelDoesNotOffer(t *testing.T) {
	f := newAccountLanguageFixture(t)
	token := f.tokens[authzMatrixCustomerID]
	for _, body := range []string{``, `{}`, `{"language":""}`, `{"language":"xx"}`, `{"language":"TR"}`, `{"language":"tr-TR"}`, `{"language":7}`,
		`{"language":"es"}`, `{"language":"de"}`, `{"language":"tr"} {"language":"en"}`, `{"language":"` + strings.Repeat("t", 400) + `"}`} {
		if got := f.send(t, token, http.MethodPut, body); got.Code != http.StatusBadRequest {
			t.Fatalf("%q: status %d, want 400", body, got.Code)
		}
	}
	if got := f.send(t, token, http.MethodPost, `{"language":"tr"}`); got.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST: %d", got.Code)
	}
	if got := f.send(t, "", http.MethodPut, `{"language":"tr"}`); got.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous PUT: %d", got.Code)
	}
	if stored := f.stored(t); len(stored) != 0 {
		t.Fatalf("a refused request saved %v", stored)
	}
}

// Spanish and German are not offered since 25 December 2026. Who chose one keeps
// it stored, so that it counts again when the language returns; only the
// person's own new choice replaces it.
func TestAStoredLanguageThatIsNotOfferedNowIsKept(t *testing.T) {
	f := newAccountLanguageFixture(t)
	token := f.tokens[authzMatrixCustomerID]
	if _, err := f.panel.db.GetDB().Exec(`UPDATE users SET language = 'de' WHERE id = ?`, authzMatrixCustomerID); err != nil {
		t.Fatal(err)
	}
	if got := f.send(t, token, http.MethodGet, ""); got.Code != http.StatusOK || strings.TrimSpace(got.Body.String()) != `{"language":"de"}` {
		t.Fatalf("GET: %d %s", got.Code, got.Body.String())
	}
	if stored := f.stored(t); stored[authzMatrixCustomerID] != "de" {
		t.Fatalf("after reading: %v", stored)
	}
	if got := f.send(t, token, http.MethodPut, `{"language":"tr"}`); got.Code != http.StatusOK || f.stored(t)[authzMatrixCustomerID] != "tr" {
		t.Fatalf("a new choice: %d %v", got.Code, f.stored(t))
	}
}

func TestLogInAsLeavesThePersonsLanguageAlone(t *testing.T) {
	f := newAccountLanguageFixture(t)
	token, err := f.panel.sessions.CreateImpersonation(context.Background(), authzMatrixCustomerID, authzMatrixAdminID)
	if err != nil {
		t.Fatal(err)
	}
	if got := f.send(t, token, http.MethodPut, `{"language":"en"}`); got.Code != http.StatusConflict {
		t.Fatalf("impersonated PUT: %d, want 409", got.Code)
	}
	if stored := f.stored(t); len(stored) != 0 {
		t.Fatalf("Log in as saved %v", stored)
	}
}
