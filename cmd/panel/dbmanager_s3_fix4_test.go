package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"
	"time"
)

// Fix round 4 of S3 (13 December 2026), decision 1: the opening page is a
// public path. The lab of 13 December found that Open never worked in a real
// browser: the new window's first document is a navigation, which cannot
// carry the sign-in proof, and the panel's door refused it 401
// SIGNIN_PROOF_MISSING. The unit tests had called the page through
// provingAuth, which adds the proof as the panel's own page does for its
// fetches; these tests send what a browser's navigation sends, through the
// real requireAuth chain. Test values only: no real cookie or proof here.

const dbmFix4Origin = "https://" + doorHost + ":1923"

// dbmFix4Chain is the panel's chain around a mux with the opening page and a
// stand-in for the domain routes (where the tool's pass is asked), from the
// security headers to requireAuth, as main builds it.
type dbmFix4Chain struct {
	*proofFixture
	handler   http.Handler
	listening bool
	passed    string
}

func newDBMFix4Chain(t *testing.T) *dbmFix4Chain {
	t.Helper()
	c := &dbmFix4Chain{proofFixture: newProofFixture(t), listening: true}
	mux := http.NewServeMux()
	mux.HandleFunc(dbmOpeningPath, c.panel.handleDBManagerOpening)
	mux.HandleFunc("/api/v1/domains/", func(w http.ResponseWriter, r *http.Request) {
		c.passed = r.Method + " " + r.URL.Path
		w.WriteHeader(http.StatusNoContent)
	})
	c.handler = securityHeadersWithDoor(true, func() bool { return c.listening },
		c.panel.requireRemoteDNSMachineAuth(csrfProtect(c.panel.requireAuth(mux))))
	return c
}

// navigate sends what a browser's navigation sends: the session cookie when
// given, never the sign-in proof header unless proof is set.
func (c *dbmFix4Chain) navigate(method, path, token, proof string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, dbmFix4Origin+path, nil)
	request.RemoteAddr = doorClient
	request.Header.Set("Sec-Fetch-Mode", "navigate")
	request.Header.Set("Sec-Fetch-Dest", "document")
	request.Header.Set("Sec-Fetch-Site", "same-origin")
	if method != http.MethodGet && method != http.MethodHead {
		request.Header.Set("Origin", dbmFix4Origin)
	}
	if token != "" {
		request.AddCookie(panelCookie(token))
	}
	if proof != "" {
		request.Header.Set(signinProofHeader, proof)
	}
	recorder := httptest.NewRecorder()
	c.passed = ""
	c.handler.ServeHTTP(recorder, request)
	return recorder
}

// requireOpeningPage: 200, the fixed page, no-store, and the panel's ordinary
// security headers (the page policy names the door only while it listens).
func requireOpeningPage(t *testing.T, name string, recorder *httptest.ResponseRecorder, listening bool) {
	t.Helper()
	if recorder.Code != http.StatusOK || recorder.Body.String() != dbmOpeningPage {
		t.Fatalf("%s: %d %s", name, recorder.Code, recorder.Body.String())
	}
	header := recorder.Header()
	if !strings.HasPrefix(header.Get("Content-Type"), "text/html") || header.Get("Cache-Control") != "no-store" {
		t.Fatalf("%s: content type %q, cache %q", name, header.Get("Content-Type"), header.Get("Cache-Control"))
	}
	for name, want := range map[string]string{
		"X-Frame-Options": "DENY", "X-Content-Type-Options": "nosniff", "Referrer-Policy": "no-referrer",
		"Cross-Origin-Opener-Policy": "same-origin", "Strict-Transport-Security": "max-age=31536000",
	} {
		if header.Get(name) != want {
			t.Fatalf("%s: %s %q", name, name, header.Get(name))
		}
	}
	policy := header.Get("Content-Security-Policy")
	door := "https://" + doorHost + ":1925"
	if !strings.Contains(policy, "frame-ancestors 'none'") || !strings.Contains(policy, "script-src 'self'") {
		t.Fatalf("%s: policy %q", name, policy)
	}
	if listening != strings.Contains(policy, "form-action 'self' "+door) || (!listening && strings.Contains(policy, ":1925")) {
		t.Fatalf("%s: policy with the door listening=%v: %q", name, listening, policy)
	}
	if cookies := header.Values("Set-Cookie"); len(cookies) != 0 {
		t.Fatalf("%s: the page set cookies %q", name, cookies)
	}
}

func TestDBManagerOpeningPageNeedsNoSignInThroughTheRealChain(t *testing.T) {
	c := newDBMFix4Chain(t)
	token := c.tokens[signinCustomerID]

	// No cookie at all: the page, with the headers, door listening and closed.
	requireOpeningPage(t, "no cookie, door listening", c.navigate(http.MethodGet, dbmOpeningPath, "", ""), true)
	c.listening = false
	requireOpeningPage(t, "no cookie, door closed", c.navigate(http.MethodGet, dbmOpeningPath, "", ""), false)
	c.listening = true
	// No query-dependent behaviour.
	requireOpeningPage(t, "with a query", c.navigate(http.MethodGet, dbmOpeningPath+"?x=1", "", ""), true)
	if head := c.navigate(http.MethodHead, dbmOpeningPath, "", ""); head.Code != http.StatusOK || head.Body.Len() != 0 ||
		head.Header().Get("Cache-Control") != "no-store" || head.Header().Get("X-Frame-Options") != "DENY" {
		t.Fatalf("HEAD without a cookie: %d", head.Code)
	}

	// A valid session cookie and NO proof header (what the lab's browsers
	// sent): the same page, no cookie set, no session written, nothing ended.
	c.setLastSeen(t, token, time.Now().Add(-5*time.Minute))
	seen := c.lastSeen(t, token)
	requireOpeningPage(t, "session cookie, no proof", c.navigate(http.MethodGet, dbmOpeningPath, token, ""), true)
	if got := c.lastSeen(t, token); got != seen {
		t.Fatalf("the page wrote the session: last_seen_at %q -> %q", seen, got)
	}
	// An idle session is not ended by the page, and a session that is not
	// valid is not touched either (the page reads no session).
	c.setLastSeen(t, token, time.Now().Add(-3*time.Hour))
	idle := c.lastSeen(t, token)
	requireOpeningPage(t, "idle session, no proof", c.navigate(http.MethodGet, dbmOpeningPath, token, ""), true)
	if got := c.lastSeen(t, token); got != idle {
		t.Fatalf("the page wrote the idle session: %q -> %q", idle, got)
	}
	if _, err := c.panel.sessions.Validate(context.Background(), token); err != nil {
		t.Fatalf("the page ended the idle session: %v", err)
	}
	c.setLastSeen(t, token, time.Now())
	requireOpeningPage(t, "a session that does not exist", c.navigate(http.MethodGet, dbmOpeningPath, strings.Repeat("0", 64), ""), true)
	requireOpeningPage(t, "session cookie with a wrong proof", c.navigate(http.MethodGet, dbmOpeningPath, token, strings.Repeat("0", 64)), true)

	// Only GET and HEAD of exactly the path are public: POST is not (401
	// without a sign-in; with the session and its proof the page answers 405).
	if post := c.navigate(http.MethodPost, dbmOpeningPath, "", ""); post.Code != http.StatusUnauthorized {
		t.Fatalf("POST without a sign-in: %d", post.Code)
	}
	if post := c.navigate(http.MethodPost, dbmOpeningPath, token, c.panel.signinProof(token)); post.Code != http.StatusMethodNotAllowed ||
		post.Header().Get("Allow") != "GET, HEAD" {
		t.Fatalf("POST signed in: %d", post.Code)
	}
	if post := c.navigate(http.MethodPost, dbmOpeningPath, token, ""); post.Code != http.StatusUnauthorized ||
		signinErrorCode(t, post) != errCodeSigninProofMissing {
		t.Fatalf("POST with the cookie alone: %d", post.Code)
	}
	for _, path := range []string{dbmOpeningPath + "/", dbmOpeningPath + "x", dbmOpeningPath + "/x", "/api/v1/dbmanager/openin", "/api/v1/dbmanager/", "/api/v1/dbmanager"} {
		for _, method := range []string{http.MethodGet, http.MethodHead, http.MethodPost} {
			if isPublicPath(httptest.NewRequest(method, path, nil)) {
				t.Fatalf("%s %s is public", method, path)
			}
		}
		if got := c.navigate(http.MethodGet, path, "", ""); got.Code != http.StatusUnauthorized {
			t.Fatalf("GET %s without a sign-in: %d", path, got.Code)
		}
		if got := c.navigate(http.MethodGet, path, token, ""); got.Code != http.StatusUnauthorized || signinErrorCode(t, got) != errCodeSigninProofMissing {
			t.Fatalf("GET %s with the cookie alone: %d", path, got.Code)
		}
	}

	// What opens the tool is unchanged: the pass request without the proof
	// header is refused 401 and reaches nothing; with it, it reaches the route.
	passPath := "/api/v1/domains/7/databases/5/tool-pass"
	if got := c.navigate(http.MethodPost, passPath, token, ""); got.Code != http.StatusUnauthorized ||
		signinErrorCode(t, got) != errCodeSigninProofMissing || c.passed != "" {
		t.Fatalf("the pass without the proof: %d reached %q", got.Code, c.passed)
	}
	if got := c.navigate(http.MethodPost, passPath, "", ""); got.Code != http.StatusUnauthorized || c.passed != "" {
		t.Fatalf("the pass without a sign-in: %d", got.Code)
	}
	if got := c.navigate(http.MethodPost, passPath, token, c.panel.signinProof(token)); got.Code != http.StatusNoContent || c.passed != "POST "+passPath {
		t.Fatalf("the pass with the proof (control): %d reached %q", got.Code, c.passed)
	}
}

// An API token is still decided by the token layer first: it never gets the
// page a browser without a cookie gets (the path is not a token route).
func TestDBManagerOpeningPageAPITokenIsDecidedByTheTokenLayer(t *testing.T) {
	f := newAPITokenFixture(t)
	unlimitedAPITokenGuards(f.panel)
	mux := http.NewServeMux()
	mux.HandleFunc(dbmOpeningPath, f.panel.handleDBManagerOpening)
	handler := f.panel.requireAuth(mux)
	send := func(method, token string, cookie string) *httptest.ResponseRecorder {
		request := tokenRequest(method, dbmOpeningPath, token)
		if cookie != "" {
			request.AddCookie(panelCookie(cookie))
		}
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, request)
		return recorder
	}
	for name, token := range f.minted {
		for _, method := range []string{http.MethodGet, http.MethodHead} {
			got := send(method, token, "")
			if got.Code != http.StatusForbidden || (method == http.MethodGet && apiErrorCode(t, got) != errCodeAPITokenRouteRefused) ||
				strings.Contains(got.Body.String(), "dbm-opening") {
				t.Fatalf("%s token %s: %d %s", name, method, got.Code, apiErrorCode(t, got))
			}
		}
	}
	if got := send(http.MethodGet, apiTokenPrefix+"not-a-token", ""); got.Code != http.StatusUnauthorized || apiErrorCode(t, got) != errCodeAPITokenInvalid {
		t.Fatalf("a token that does not verify: %d %s", got.Code, apiErrorCode(t, got))
	}
	if got := send(http.MethodGet, f.minted["customer/read"], f.tokens[authzMatrixCustomerID]); got.Code != http.StatusBadRequest ||
		strings.Contains(got.Body.String(), "dbm-opening") {
		t.Fatalf("a token with a session cookie: %d", got.Code)
	}
}

// Every path isPublicPath admits under /api/, by method, among the routes the
// panel registers (registeredPanelRoutes reads main.go and the recovery
// registrations). A later addition fails here until it is listed.
func TestPublicAPIPathsAreListed(t *testing.T) {
	const every = "DELETE GET HEAD PATCH POST PUT"
	want := map[string]string{
		"/api/v1/auth/demo":       every,
		"/api/v1/auth/login":      every,
		"/api/v1/auth/login/totp": every,
		// The recovery routes are matched by path only; their handlers
		// refuse a method they do not take.
		"/api/v1/auth/recovery/accept-invitation": every,
		"/api/v1/auth/recovery/link":              every,
		"/api/v1/auth/recovery/mail-status":       every,
		"/api/v1/auth/recovery/request":           every,
		"/api/v1/auth/recovery/reset":             every,
		"/api/v1/auth/recovery/verify-email":      every,
		"/api/v1/auth/mailbox-recovery/request":   every,
		"/api/v1/auth/mailbox-recovery/confirm":   every,
		"/api/v1/auth/mailbox-recovery/link":      every,
		"/api/v1/auth/mailbox-recovery/reset":     every,
		"/api/v1/panel/access-address":            "GET",
		// Fix round 4 of S3: the database tool's opening page.
		"/api/v1/dbmanager/opening": "GET HEAD",
	}
	methods := strings.Fields(every)
	got := map[string]string{}
	for _, route := range registeredPanelRoutes(t) {
		if !strings.HasPrefix(route, "/api") {
			continue
		}
		admitted := []string{}
		for _, method := range methods {
			if isPublicPath(httptest.NewRequest(method, route, nil)) {
				admitted = append(admitted, method)
			}
		}
		if len(admitted) > 0 {
			sort.Strings(admitted)
			got[route] = strings.Join(admitted, " ")
		}
	}
	for route, methods := range got {
		if want[route] != methods {
			t.Errorf("isPublicPath admits %s %s; the list says %q", methods, route, want[route])
		}
	}
	for route, methods := range want {
		if got[route] != methods {
			t.Errorf("the list says %s %s is public; isPublicPath admits %q (or the route is not registered)", methods, route, got[route])
		}
	}
}
