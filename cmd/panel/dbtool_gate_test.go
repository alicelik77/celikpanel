package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/auth"
	"github.com/alicelik/celikpanel/internal/repositories"
	secretstore "github.com/alicelik/celikpanel/internal/secrets"
)

// Security lane A2, slice B1 (30 November 2026): the database tools on their
// own door, port 1924 (dbtool_gate.go, dbtool_pass.go, dbtool_listener.go,
// dbtool_firewall.go). Test values only: no real cookie, pass or proof
// appears here.

const (
	doorAdminID    = 9721
	doorResellerID = 9722
	doorCustomerID = 9723
	doorMemberID   = 9724
	doorAdmin2ID   = 9725
	doorHost       = "panel.example.test"
	doorClient     = "203.0.113.5:40000"
)

type doorFixture struct {
	panel     *Panel
	api       http.Handler
	door      http.Handler
	tokens    map[int]string
	installed []string
	// What the tool received last, and how often it was reached.
	inward  http.Header
	reached int
	// lastTools: the tools cookie a test opened last (jar tests).
	lastTools *http.Cookie
}

func newDoorFixture(t *testing.T) *doorFixture {
	t.Helper()
	database, err := openTemplatePanelDatabase(filepath.Join(t.TempDir(), "panel.sqlite"))
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(database.Close)
	sqlDB := database.GetDB()
	if _, err := sqlDB.Exec(`
		INSERT INTO users (id, username, password_hash, email, role, parent_id, status)
		VALUES
			(9721, 'door-admin', 'x', 'door-admin@example.test', 'admin', NULL, 'active'),
			(9722, 'door-reseller', 'x', 'door-reseller@example.test', 'reseller', NULL, 'active'),
			(9723, 'door-customer', 'x', 'door-customer@example.test', 'customer', 9722, 'active'),
			(9725, 'door-admin2', 'x', 'door-admin2@example.test', 'admin', NULL, 'active');
		INSERT INTO users (id, username, password_hash, email, role, account_type, parent_id, status)
		VALUES (9724, 'door-member', 'x', 'door-member@example.test', 'customer', 'additional_user', 9723, 'active');
		INSERT INTO subscriptions (id, owner_id, name, status) VALUES (9821, 9722, 'door reseller', 'active'), (9822, 9723, 'door customer', 'active');
	`); err != nil {
		t.Fatalf("seed: %v", err)
	}
	box, err := secretstore.LoadOrCreate(filepath.Join(t.TempDir(), "secret.key"))
	if err != nil {
		t.Fatal(err)
	}
	sessions := auth.NewSessionStore(sqlDB)
	f := &doorFixture{tokens: map[int]string{}, installed: []string{"phpmyadmin", "phppgadmin", "mariadb"}}
	f.panel = &Panel{
		db:               database,
		license:          testPanelLicense(t, "active"),
		sessions:         sessions,
		users:            repositories.NewPostgresUserRepository(sqlDB),
		secrets:          box,
		secureCookies:    true,
		signinProofSince: time.Now().Add(-time.Hour).UTC().Truncate(time.Second),
	}
	for _, id := range []int{doorAdminID, doorResellerID, doorCustomerID, doorMemberID, doorAdmin2ID} {
		token, err := sessions.Create(context.Background(), id)
		if err != nil {
			t.Fatalf("session %d: %v", id, err)
		}
		f.tokens[id] = token
	}
	tool := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.inward, f.reached = r.Header.Clone(), f.reached+1
		w.Header().Add("Set-Cookie", "phpMyAdmin=tool-session; path=/dbtool/phpmyadmin/; HttpOnly")
		w.Header().Add("Set-Cookie", dbToolsCookieName+"=planted; Path=/; Secure")
		w.Header().Add("Set-Cookie", "__Host-celikpanel_session=planted; Path=/; Secure")
		w.Header().Set("Service-Worker-Allowed", "/")
		w.Header().Set("Clear-Site-Data", `"cookies"`)
		w.Header().Set(signinProofHeader, strings.Repeat("f", 64))
		w.Header().Set("Content-Security-Policy", "script-src 'self' 'unsafe-inline'")
		w.Header().Set("X-Frame-Options", "ALLOWALL")
		w.Header().Set("Referrer-Policy", "unsafe-url")
		_, _ = io.WriteString(w, "tool page")
	}))
	t.Cleanup(tool.Close)
	target, _ := url.Parse(tool.URL)
	upstream, installed := dbToolsUpstream, readInstalledServices
	dbToolsUpstream = *target
	readInstalledServices = func(*Panel, context.Context) ([]string, error) { return f.installed, nil }
	t.Cleanup(func() { dbToolsUpstream, readInstalledServices = upstream, installed })
	// The door listens (as after startDBToolsDoor) under the certificate's name.
	l := &f.panel.dbTools.listener
	l.started, l.state, l.names = true, dbToolsStateListening, []string{doorHost}
	mux := http.NewServeMux()
	mux.HandleFunc(dbToolsAPIRoot+"/", f.panel.handleDBTools)
	f.api = provingAuth(f.panel, mux)
	f.door = f.panel.dbToolsHandler()
	return f
}

// mint asks the panel's port for a pass as user; it returns the answer and
// the pass (empty when refused).
func (f *doorFixture) mint(t *testing.T, user int, tool string) (*httptest.ResponseRecorder, string) {
	t.Helper()
	request := httptest.NewRequest(http.MethodPost, "https://"+doorHost+":1923"+dbToolsAPIRoot+"/"+tool+"/pass", nil)
	request.RemoteAddr = doorClient
	request.AddCookie(&http.Cookie{Name: hostSessionCookieName, Value: f.tokens[user]})
	recorder := httptest.NewRecorder()
	f.api.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		return recorder, ""
	}
	var answer struct {
		URL       string `json:"url"`
		ExpiresIn int    `json:"expires_in"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &answer); err != nil {
		t.Fatalf("pass answer: %v", err)
	}
	parsed, err := url.Parse(answer.URL)
	if err != nil || parsed.Scheme != "https" || parsed.Host != doorHost+":1924" || parsed.Path != dbToolsEnterPath || answer.ExpiresIn != 60 {
		t.Fatalf("pass URL %q expires_in %d", answer.URL, answer.ExpiresIn)
	}
	if recorder.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("the pass may be kept by a cache")
	}
	return recorder, parsed.Query().Get("t")
}

type doorRequest struct {
	method  string
	host    string
	remote  string
	cookies []*http.Cookie
	headers map[string]string
}

func (f *doorFixture) send(t *testing.T, path string, request doorRequest) *httptest.ResponseRecorder {
	t.Helper()
	if request.method == "" {
		request.method = http.MethodGet
	}
	if request.host == "" {
		request.host = doorHost + ":1924"
	}
	r := httptest.NewRequest(request.method, "https://"+request.host+path, nil)
	r.RemoteAddr = doorClient
	if request.remote != "" {
		r.RemoteAddr = request.remote
	}
	for _, cookie := range request.cookies {
		r.AddCookie(cookie)
	}
	for name, value := range request.headers {
		r.Header.Set(name, value)
	}
	recorder := httptest.NewRecorder()
	f.door.ServeHTTP(recorder, r)
	return recorder
}

func panelCookie(token string) *http.Cookie {
	return &http.Cookie{Name: hostSessionCookieName, Value: token}
}

// open is the whole way in: a pass, its redemption, the tools cookie.
func (f *doorFixture) open(t *testing.T, user int, tool string) *http.Cookie {
	t.Helper()
	_, pass := f.mint(t, user, tool)
	if pass == "" {
		t.Fatalf("no pass for %d", user)
	}
	recorder := f.send(t, dbToolsEnterPath+"?t="+url.QueryEscape(pass), doorRequest{cookies: []*http.Cookie{panelCookie(f.tokens[user])}, headers: panelWindowNavigation})
	if recorder.Code != http.StatusSeeOther || recorder.Header().Get("Location") != "/dbtool/"+tool+"/" {
		t.Fatalf("enter for %d: %d %q %s", user, recorder.Code, recorder.Header().Get("Location"), recorder.Body.String())
	}
	return cookieNamed(recorder, dbToolsCookieName)
}

// panelWindowNavigation is the fetch metadata of the panel's own way in: the
// window the panel page opened, sent to the enter address and redirected
// into the tool (W3C Fetch Metadata Request Headers 2.1-2.3, 4.1: a
// top-level navigation, destination document, every address of the chain
// same-site with the panel's page; no Sec-Fetch-User, as the address is set
// by the page's script after the pass arrived).
var panelWindowNavigation = map[string]string{"Sec-Fetch-Site": "same-site", "Sec-Fetch-Mode": "navigate", "Sec-Fetch-Dest": "document"}

func doorReason(recorder *httptest.ResponseRecorder) string {
	body := recorder.Body.String()
	_, rest, found := strings.Cut(body, `data-dbtools-reason="`)
	if !found {
		return ""
	}
	reason, _, _ := strings.Cut(rest, `"`)
	return reason
}

func TestDBToolsDoorOpensAToolForEachRole(t *testing.T) {
	for _, user := range []int{doorAdminID, doorResellerID, doorCustomerID} {
		f := newDoorFixture(t)
		tools := f.open(t, user, "phpmyadmin")
		// The tools cookie: __Host- (Secure, Path=/, no Domain), HttpOnly,
		// SameSite=Strict, ending with the browser.
		if tools == nil || !hostPrefixAccepted(tools) || !tools.HttpOnly || tools.SameSite != http.SameSiteStrictMode ||
			!tools.Expires.IsZero() || tools.MaxAge != 0 || len(tools.Value) < 40 {
			t.Fatalf("tools cookie for %d = %+v", user, tools)
		}
		// Tool use the person made (a navigation with the user mark) is use
		// of the panel session (fix round 1, point 3).
		if _, err := f.panel.db.GetDB().Exec(`UPDATE sessions SET last_seen_at = ? WHERE token_hash = ?`,
			time.Now().Add(-5*time.Minute).UTC().Format(time.RFC3339), tokenHash(f.tokens[user])); err != nil {
			t.Fatal(err)
		}
		before, _ := f.panel.sessions.ValidateIdentity(context.Background(), f.tokens[user])
		recorder := f.send(t, "/dbtool/phpmyadmin/index.php?route=/", doorRequest{
			cookies: []*http.Cookie{panelCookie(f.tokens[user]), tools, {Name: hostImpersonatorCookieName, Value: f.tokens[doorAdmin2ID]},
				{Name: "phpMyAdmin", Value: "tool-session"}},
			headers: map[string]string{
				"Authorization": "Bearer cpk_test", signinProofHeader: strings.Repeat("a", 64), "X-CelikPanel-Request-Id": strings.Repeat("b", 32),
				"X-Forwarded-For": "198.51.100.9", "X-Forwarded-Host": "evil.example", "X-Forwarded-Proto": "http", "Forwarded": "for=198.51.100.9",
				"Sec-Fetch-Site": "same-origin", "Sec-Fetch-Mode": "navigate", "Sec-Fetch-User": "?1", "Sec-Fetch-Dest": "document",
			},
		})
		if recorder.Code != http.StatusOK || recorder.Body.String() != "tool page" {
			t.Fatalf("tool request for %d: %d %s", user, recorder.Code, recorder.Body.String())
		}
		after, _ := f.panel.sessions.ValidateIdentity(context.Background(), f.tokens[user])
		if !after.LastSeen.After(before.LastSeen) {
			t.Fatalf("a tool request did not count as use of the panel session (%v, %v)", before.LastSeen, after.LastSeen)
		}
		// Inward: nothing of the panel, nothing the client says about
		// forwarding, no cookie the browser sent (fix round 1, point 2: the
		// tool gets only the panel's jar, empty at this first request).
		if got := f.inward.Get("Cookie"); got != "" {
			t.Fatalf("the tool received Cookie %q", got)
		}
		for name := range f.inward {
			if strings.HasPrefix(strings.ToLower(name), "x-celikpanel-") {
				t.Fatalf("the tool received %s", name)
			}
		}
		if f.inward.Get("Authorization") != "" || f.inward.Get("Forwarded") != "" || f.inward.Get("X-Forwarded-Host") != "" {
			t.Fatalf("the tool received Authorization/Forwarded/X-Forwarded-Host: %v", f.inward)
		}
		if got := f.inward.Values("X-Forwarded-For"); len(got) != 1 || got[0] != "203.0.113.5" {
			t.Fatalf("X-Forwarded-For = %q", got)
		}
		if got := f.inward.Get("X-Forwarded-Proto"); got != "https" {
			t.Fatalf("X-Forwarded-Proto = %q", got)
		}
		// Outward: no cookie of the tool at all (it stays in the panel's
		// jar); nothing that touches the panel or outlives the tools session.
		if got := recorder.Header().Values("Set-Cookie"); len(got) != 0 {
			t.Fatalf("Set-Cookie through the door = %q", got)
		}
		for _, name := range []string{"Service-Worker-Allowed", "Clear-Site-Data", signinProofHeader} {
			if recorder.Header().Get(name) != "" {
				t.Fatalf("%s reached the browser", name)
			}
		}
		// The door's policy beside the tool's own.
		if got := recorder.Header().Values("Content-Security-Policy"); len(got) != 2 || got[1] != dbToolsContentSecurityPolicy {
			t.Fatalf("Content-Security-Policy = %q", got)
		}
		for name, want := range map[string]string{
			"X-Frame-Options": "SAMEORIGIN", "X-Content-Type-Options": "nosniff", "Referrer-Policy": "no-referrer",
			"Cross-Origin-Opener-Policy": "same-origin", "Cross-Origin-Resource-Policy": "same-origin", "Strict-Transport-Security": "max-age=31536000",
		} {
			if got := recorder.Header().Values(name); len(got) != 1 || got[0] != want {
				t.Fatalf("%s = %q, want %q", name, got, want)
			}
		}
	}
}

func TestDBToolsDoorAnswersOnlyItsOwnPaths(t *testing.T) {
	f := newDoorFixture(t)
	tools := f.open(t, doorAdminID, "phpmyadmin")
	signedIn := []*http.Cookie{panelCookie(f.tokens[doorAdminID]), tools}
	// No panel API there, signed in or not.
	for _, path := range []string{"/api", "/api/v1/auth/me", "/api/v1/dbtools/phpmyadmin/pass"} {
		if recorder := f.send(t, path, doorRequest{cookies: signedIn}); recorder.Code != http.StatusNotFound {
			t.Fatalf("%s on the door: %d", path, recorder.Code)
		}
	}
	// A host name that is not the panel's.
	if recorder := f.send(t, "/", doorRequest{host: "evil.example:1924"}); recorder.Code != http.StatusMisdirectedRequest {
		t.Fatalf("another host name: %d", recorder.Code)
	}
	if recorder := f.send(t, "/dbtool/phpmyadmin/", doorRequest{host: "evil.example:1924", cookies: signedIn}); recorder.Code != http.StatusMisdirectedRequest || f.reached != 0 {
		t.Fatalf("a tools session under another host name: %d, tool reached %d", recorder.Code, f.reached)
	}
	// Without a tools session: the one page, no tool content, no versions.
	recorder := f.send(t, "/", doorRequest{})
	if recorder.Code != http.StatusOK || doorReason(recorder) != string(dbToolsReasonStart) || strings.Contains(recorder.Body.String(), "<script") {
		t.Fatalf("anonymous page: %d %q", recorder.Code, recorder.Body.String())
	}
	if recorder.Header().Get("Cache-Control") != "no-store" || !strings.Contains(recorder.Header().Get("Content-Security-Policy"), "default-src 'none'") {
		t.Fatalf("the page's headers: %v", recorder.Header())
	}
	if recorder := f.send(t, "/dbtool/phpmyadmin/", doorRequest{cookies: []*http.Cookie{panelCookie(f.tokens[doorAdminID])}}); recorder.Code != http.StatusForbidden || f.reached != 0 {
		t.Fatalf("a panel cookie without a tools session: %d, tool reached %d", recorder.Code, f.reached)
	}
	// A tool's script installing a service worker.
	if recorder := f.send(t, "/dbtool/phpmyadmin/sw.js", doorRequest{cookies: signedIn, headers: map[string]string{"Service-Worker": "script"}}); recorder.Code != http.StatusForbidden || f.reached != 0 {
		t.Fatalf("Service-Worker: script: %d, tool reached %d", recorder.Code, f.reached)
	}
	// Another site never reaches a tool; a change only from the tools' own pages.
	for _, c := range []struct {
		method, site string
	}{{http.MethodGet, "cross-site"}, {http.MethodPost, "same-site"}, {http.MethodPost, "cross-site"}} {
		if recorder := f.send(t, "/dbtool/phpmyadmin/", doorRequest{method: c.method, cookies: signedIn, headers: map[string]string{"Sec-Fetch-Site": c.site}}); recorder.Code != http.StatusForbidden || f.reached != 0 {
			t.Fatalf("%s from %s: %d, tool reached %d", c.method, c.site, recorder.Code, f.reached)
		}
	}
	// The redirect after the pass arrives as a same-site top-level navigation: it passes.
	if recorder := f.send(t, "/dbtool/phpmyadmin/", doorRequest{cookies: signedIn, headers: panelWindowNavigation}); recorder.Code != http.StatusOK {
		t.Fatalf("the first request after the pass: %d", recorder.Code)
	}
}

func TestDBToolsPassIsSpentBoundAndShortLived(t *testing.T) {
	f := newDoorFixture(t)
	enter := func(pass string, request doorRequest) *httptest.ResponseRecorder {
		return f.send(t, dbToolsEnterPath+"?t="+url.QueryEscape(pass), request)
	}
	admin := []*http.Cookie{panelCookie(f.tokens[doorAdminID])}

	// Reused: the second redemption is refused.
	_, pass := f.mint(t, doorAdminID, "phpmyadmin")
	if recorder := enter(pass, doorRequest{cookies: admin}); recorder.Code != http.StatusSeeOther {
		t.Fatalf("first redemption: %d", recorder.Code)
	}
	if recorder := enter(pass, doorRequest{cookies: admin}); recorder.Code != http.StatusForbidden || doorReason(recorder) != string(dbToolsReasonPass) {
		t.Fatalf("second redemption: %d %s", recorder.Code, doorReason(recorder))
	}
	// Expired: older than 60 seconds.
	old, err := f.panel.dbTools.mintPass(dbToolsHash(f.tokens[doorAdminID]), doorAdminID, "phpmyadmin", doorHost, time.Now().Add(-61*time.Second))
	if err != nil {
		t.Fatal(err)
	}
	if recorder := enter(old, doorRequest{cookies: admin}); recorder.Code != http.StatusForbidden || cookieNamed(recorder, dbToolsCookieName) != nil {
		t.Fatalf("expired pass: %d", recorder.Code)
	}
	// Another host name than the one it was made for.
	_, pass = f.mint(t, doorAdminID, "phpmyadmin")
	f.panel.dbTools.listener.names = append(f.panel.dbTools.listener.names, "other.example.test")
	if recorder := enter(pass, doorRequest{cookies: admin, host: "other.example.test:1924"}); recorder.Code != http.StatusForbidden {
		t.Fatalf("other host: %d", recorder.Code)
	}
	// Another session's cookie: refused, and the pass is spent.
	_, pass = f.mint(t, doorAdminID, "phpmyadmin")
	if recorder := enter(pass, doorRequest{cookies: []*http.Cookie{panelCookie(f.tokens[doorCustomerID])}}); recorder.Code != http.StatusForbidden || cookieNamed(recorder, dbToolsCookieName) != nil {
		t.Fatalf("another session's cookie: %d", recorder.Code)
	}
	if recorder := enter(pass, doorRequest{cookies: admin}); recorder.Code != http.StatusForbidden {
		t.Fatalf("a pass tried with another cookie stayed usable: %d", recorder.Code)
	}
	// Another sign-in of the same account (another browser): refused too.
	second, err := f.panel.sessions.Create(context.Background(), doorAdminID)
	if err != nil {
		t.Fatal(err)
	}
	_, pass = f.mint(t, doorAdminID, "phpmyadmin")
	if recorder := enter(pass, doorRequest{cookies: []*http.Cookie{panelCookie(second)}}); recorder.Code != http.StatusForbidden || cookieNamed(recorder, dbToolsCookieName) != nil {
		t.Fatalf("the same account's other sign-in: %d", recorder.Code)
	}
	// Without a panel cookie; from another site.
	_, pass = f.mint(t, doorAdminID, "phpmyadmin")
	if recorder := enter(pass, doorRequest{}); recorder.Code != http.StatusUnauthorized {
		t.Fatalf("no panel cookie: %d", recorder.Code)
	}
	_, pass = f.mint(t, doorAdminID, "phpmyadmin")
	if recorder := enter(pass, doorRequest{cookies: admin, headers: map[string]string{"Sec-Fetch-Site": "cross-site"}}); recorder.Code != http.StatusForbidden || doorReason(recorder) != string(dbToolsReasonCrossSite) {
		t.Fatalf("cross-site: %d %s", recorder.Code, doorReason(recorder))
	}
	// The tools session is the pass's tool's only.
	tools := f.open(t, doorAdminID, "phpmyadmin")
	if recorder := f.send(t, "/dbtool/phppgadmin/", doorRequest{cookies: []*http.Cookie{admin[0], tools}}); recorder.Code != http.StatusForbidden || f.reached != 0 {
		t.Fatalf("other tool: %d, reached %d", recorder.Code, f.reached)
	}
	// At most five open passes per session.
	g := newDoorFixture(t)
	for i := 0; i < dbToolsPassesPerSession; i++ {
		if _, pass := g.mint(t, doorCustomerID, "phpmyadmin"); pass == "" {
			t.Fatalf("pass %d refused", i)
		}
	}
	if recorder, _ := g.mint(t, doorCustomerID, "phpmyadmin"); recorder.Code != http.StatusTooManyRequests || signinErrorCode(t, recorder) != errCodeDBToolsTooManyPasses {
		t.Fatalf("sixth open pass: %d %s", recorder.Code, recorder.Body.String())
	}
}

func TestDBToolsPassIsRefusedWhereTheToolsAreNot(t *testing.T) {
	f := newDoorFixture(t)
	// A team member: refused at the panel's gate.
	if recorder, _ := f.mint(t, doorMemberID, "phpmyadmin"); recorder.Code != http.StatusForbidden || signinErrorCode(t, recorder) != errCodeAdditionalUserScope {
		t.Fatalf("team member: %d %s", recorder.Code, recorder.Body.String())
	}
	// A tool that is not installed.
	f.installed = []string{"phppgadmin"}
	if recorder, _ := f.mint(t, doorAdminID, "phpmyadmin"); recorder.Code != http.StatusConflict || signinErrorCode(t, recorder) != errCodeDBToolNotInstalled {
		t.Fatalf("not installed: %d %s", recorder.Code, recorder.Body.String())
	}
	// Not known whether it is installed.
	readInstalledServices = func(*Panel, context.Context) ([]string, error) { return nil, errors.New("agent down") }
	if recorder, _ := f.mint(t, doorAdminID, "phppgadmin"); recorder.Code != http.StatusServiceUnavailable {
		t.Fatalf("installed not known: %d", recorder.Code)
	}
	readInstalledServices = func(*Panel, context.Context) ([]string, error) { return f.installed, nil }
	// No licence: closed like every panel screen.
	f.panel.license = testPanelLicense(t, "expired")
	if recorder, _ := f.mint(t, doorAdminID, "phppgadmin"); recorder.Code != http.StatusForbidden || signinErrorCode(t, recorder) != "license_required" {
		t.Fatalf("no licence: %d %s", recorder.Code, recorder.Body.String())
	}
	f.panel.license = testPanelLicense(t, "active")
	// The door does not listen: the reason goes to the card.
	f.panel.dbTools.listener.state, f.panel.dbTools.listener.cause, f.panel.dbTools.listener.tried = dbToolsStateConflict, dbToolsCauseOther, time.Now()
	if recorder, _ := f.mint(t, doorAdminID, "phppgadmin"); recorder.Code != http.StatusConflict || signinErrorCode(t, recorder) != errCodeDBToolsPortUnavailable ||
		!strings.Contains(recorder.Body.String(), `"reason":"other"`) {
		t.Fatalf("door not listening: %d %s", recorder.Code, recorder.Body.String())
	}
	// A request admitted by an API token has no browser session.
	request := httptest.NewRequest(http.MethodPost, dbToolsAPIRoot+"/phpmyadmin/pass", nil)
	request = withSessionToken(request.WithContext(context.WithValue(request.Context(), callerKey, &Caller{ID: doorAdminID, Role: roleAdmin, APIToken: &apiTokenUse{}})), f.tokens[doorAdminID])
	recorder := httptest.NewRecorder()
	f.panel.handleDBTools(recorder, request)
	if recorder.Code != http.StatusForbidden || signinErrorCode(t, recorder) != errCodeDBToolsBrowserOnly {
		t.Fatalf("API token: %d %s", recorder.Code, recorder.Body.String())
	}
}

func TestDBToolsSessionIsReadmittedOnEveryRequest(t *testing.T) {
	type check struct {
		name   string
		change func(t *testing.T, f *doorFixture, tools *http.Cookie) doorRequest
		status int
		// ends: the tools session is over (its cookie removed).
		ends bool
	}
	base := func(f *doorFixture, tools *http.Cookie) doorRequest {
		return doorRequest{cookies: []*http.Cookie{panelCookie(f.tokens[doorCustomerID]), tools}}
	}
	exec := func(t *testing.T, f *doorFixture, query string, args ...any) {
		t.Helper()
		if _, err := f.panel.db.GetDB().Exec(query, args...); err != nil {
			t.Fatal(err)
		}
	}
	for _, c := range []check{
		{"revoked", func(t *testing.T, f *doorFixture, tools *http.Cookie) doorRequest {
			if err := f.panel.sessions.Delete(context.Background(), f.tokens[doorCustomerID]); err != nil {
				t.Fatal(err)
			}
			return base(f, tools)
		}, http.StatusUnauthorized, true},
		{"panel session idle", func(t *testing.T, f *doorFixture, tools *http.Cookie) doorRequest {
			exec(t, f, `UPDATE sessions SET last_seen_at = ? WHERE token_hash = ?`, time.Now().Add(-9*time.Hour).UTC().Format(time.RFC3339), tokenHash(f.tokens[doorCustomerID]))
			return base(f, tools)
		}, http.StatusUnauthorized, true},
		{"tools session idle", func(t *testing.T, f *doorFixture, tools *http.Cookie) doorRequest {
			f.panel.dbTools.mu.Lock()
			for _, kept := range f.panel.dbTools.sessions {
				kept.lastUse = time.Now().Add(-9 * time.Hour)
			}
			f.panel.dbTools.mu.Unlock()
			return base(f, tools)
		}, http.StatusUnauthorized, true},
		{"licence lapsed", func(t *testing.T, f *doorFixture, tools *http.Cookie) doorRequest {
			f.panel.license = testPanelLicense(t, "expired")
			return base(f, tools)
		}, http.StatusForbidden, false},
		{"account suspended", func(t *testing.T, f *doorFixture, tools *http.Cookie) doorRequest {
			exec(t, f, `UPDATE users SET status = 'suspended' WHERE id = ?`, doorCustomerID)
			return base(f, tools)
		}, http.StatusForbidden, false},
		{"subscription suspended", func(t *testing.T, f *doorFixture, tools *http.Cookie) doorRequest {
			exec(t, f, `UPDATE subscriptions SET status = 'suspended' WHERE id = 9822`)
			return base(f, tools)
		}, http.StatusForbidden, false},
		{"a team member's session", func(t *testing.T, f *doorFixture, tools *http.Cookie) doorRequest {
			// A tools record a team member could never get a pass for: the
			// gate itself still refuses it at the request.
			value, err := f.panel.dbTools.openSession(dbToolSession{
				panelSessionHash: dbToolsHash(f.tokens[doorMemberID]), userID: doorMemberID, tool: "phpmyadmin",
				host: doorHost, client: dbToolsClientKey(doorClient),
			}, time.Now())
			if err != nil {
				t.Fatal(err)
			}
			return doorRequest{cookies: []*http.Cookie{panelCookie(f.tokens[doorMemberID]), {Name: dbToolsCookieName, Value: value}}}
		}, http.StatusForbidden, false},
		{"account no longer active", func(t *testing.T, f *doorFixture, tools *http.Cookie) doorRequest {
			exec(t, f, `UPDATE users SET status = 'inactive' WHERE id = ?`, doorCustomerID)
			return base(f, tools)
		}, http.StatusUnauthorized, true},
		{"another client address", func(t *testing.T, f *doorFixture, tools *http.Cookie) doorRequest {
			request := base(f, tools)
			request.remote = "198.51.100.7:5000"
			return request
		}, http.StatusForbidden, false},
		{"planted tools cookie of another sign-in", func(t *testing.T, f *doorFixture, tools *http.Cookie) doorRequest {
			other := f.open(t, doorAdminID, "phpmyadmin")
			return doorRequest{cookies: []*http.Cookie{panelCookie(f.tokens[doorCustomerID]), other}}
		}, http.StatusForbidden, false},
		{"the tools cookie with another sign-in of the same account", func(t *testing.T, f *doorFixture, tools *http.Cookie) doorRequest {
			second, err := f.panel.sessions.Create(context.Background(), doorCustomerID)
			if err != nil {
				t.Fatal(err)
			}
			return doorRequest{cookies: []*http.Cookie{panelCookie(second), tools}}
		}, http.StatusForbidden, false},
		{"two tools cookies", func(t *testing.T, f *doorFixture, tools *http.Cookie) doorRequest {
			request := base(f, tools)
			request.cookies = append(request.cookies, &http.Cookie{Name: dbToolsCookieName, Value: "x" + tools.Value})
			return request
		}, http.StatusForbidden, false},
		{"two panel cookies", func(t *testing.T, f *doorFixture, tools *http.Cookie) doorRequest {
			request := base(f, tools)
			request.cookies = append(request.cookies, panelCookie(f.tokens[doorAdminID]))
			return request
		}, http.StatusUnauthorized, false},
		{"tool removed", func(t *testing.T, f *doorFixture, tools *http.Cookie) doorRequest {
			f.installed = []string{"phppgadmin"}
			f.panel.dbTools.installed.at = time.Now().Add(-time.Hour)
			return base(f, tools)
		}, http.StatusConflict, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := newDoorFixture(t)
			tools := f.open(t, doorCustomerID, "phpmyadmin")
			if recorder := f.send(t, "/dbtool/phpmyadmin/", base(f, tools)); recorder.Code != http.StatusOK || f.reached != 1 {
				t.Fatalf("control request: %d", recorder.Code)
			}
			recorder := f.send(t, "/dbtool/phpmyadmin/", c.change(t, f, tools))
			if recorder.Code != c.status || f.reached != 1 {
				t.Fatalf("%s: %d (want %d), tool reached %d times: %s", c.name, recorder.Code, c.status, f.reached, recorder.Body.String())
			}
			_, kept := f.panel.dbTools.session(tools.Value)
			if c.ends == kept {
				t.Fatalf("%s: tools session kept=%v", c.name, kept)
			}
			if c.ends {
				if removed := cookieNamed(recorder, dbToolsCookieName); removed == nil || removed.MaxAge >= 0 {
					t.Fatalf("%s: the tools cookie was not removed", c.name)
				}
			}
		})
	}
	// IPv6: the same /64 is the same client.
	f := newDoorFixture(t)
	request := httptest.NewRequest(http.MethodPost, "https://"+doorHost+":1923"+dbToolsAPIRoot+"/phpmyadmin/pass", nil)
	request.RemoteAddr = "[2001:db8:1:2::10]:4000"
	request.AddCookie(panelCookie(f.tokens[doorCustomerID]))
	recorder := httptest.NewRecorder()
	f.api.ServeHTTP(recorder, request)
	var answer struct{ URL string }
	_ = json.Unmarshal(recorder.Body.Bytes(), &answer)
	parsed, _ := url.Parse(answer.URL)
	entered := f.send(t, dbToolsEnterPath+"?"+parsed.RawQuery, doorRequest{remote: "[2001:db8:1:2::10]:4000", cookies: []*http.Cookie{panelCookie(f.tokens[doorCustomerID])}})
	tools := cookieNamed(entered, dbToolsCookieName)
	if tools == nil {
		t.Fatalf("IPv6 enter: %d", entered.Code)
	}
	if recorder := f.send(t, "/dbtool/phpmyadmin/", doorRequest{remote: "[2001:db8:1:2:aaaa::1]:4001", cookies: []*http.Cookie{panelCookie(f.tokens[doorCustomerID]), tools}}); recorder.Code != http.StatusOK {
		t.Fatalf("same /64: %d", recorder.Code)
	}
	if recorder := f.send(t, "/dbtool/phpmyadmin/", doorRequest{remote: "[2001:db8:1:3::10]:4001", cookies: []*http.Cookie{panelCookie(f.tokens[doorCustomerID]), tools}}); recorder.Code != http.StatusForbidden {
		t.Fatalf("another /64: %d", recorder.Code)
	}
}

// "Log in as": a tools session opened inside it ends with it.
func TestDBToolsSessionEndsWithLogInAs(t *testing.T) {
	f := newDoorFixture(t)
	impersonated, err := f.panel.sessions.CreateImpersonation(context.Background(), doorCustomerID, doorAdminID)
	if err != nil {
		t.Fatal(err)
	}
	f.tokens[doorCustomerID] = impersonated
	tools := f.open(t, doorCustomerID, "phppgadmin")
	request := doorRequest{cookies: []*http.Cookie{panelCookie(impersonated), tools}}
	if recorder := f.send(t, "/dbtool/phppgadmin/", request); recorder.Code != http.StatusOK {
		t.Fatalf("inside Log in as: %d", recorder.Code)
	}
	if _, err := f.panel.db.GetDB().Exec(`UPDATE users SET status = 'suspended' WHERE id = ?`, doorAdminID); err != nil {
		t.Fatal(err)
	}
	if recorder := f.send(t, "/dbtool/phppgadmin/", request); recorder.Code != http.StatusUnauthorized || f.reached != 1 {
		t.Fatalf("after the operator lost the right: %d", recorder.Code)
	}
	if _, kept := f.panel.dbTools.session(tools.Value); kept {
		t.Fatal("the tools session outlived Log in as")
	}
}

// The tools' local server does not answer: the door's page, 502.
func TestDBToolsDoorSaysWhenTheToolDoesNotAnswer(t *testing.T) {
	f := newDoorFixture(t)
	tools := f.open(t, doorAdminID, "phpmyadmin")
	closed := httptest.NewServer(http.NotFoundHandler())
	target, _ := url.Parse(closed.URL)
	closed.Close()
	dbToolsUpstream = *target
	recorder := f.send(t, "/dbtool/phpmyadmin/", doorRequest{cookies: []*http.Cookie{panelCookie(f.tokens[doorAdminID]), tools}})
	if recorder.Code != http.StatusBadGateway || doorReason(recorder) != string(dbToolsReasonToolDown) {
		t.Fatalf("tool down: %d %s", recorder.Code, recorder.Body.String())
	}
}

func TestDBToolsPanelOriginRedirectReadsNoCookie(t *testing.T) {
	reached := false
	handler := dbToolPanelOriginRedirect(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reached = true
		w.WriteHeader(http.StatusNoContent)
	}))
	for _, path := range []string{"/dbtool", "/dbtool/", "/dbtool/phpmyadmin/index.php?route=/sql"} {
		request := httptest.NewRequest(http.MethodGet, path, nil)
		// Cookies a planted or duplicated sign-in would carry: never read.
		request.Header.Set("Cookie", hostSessionCookieName+"=a; "+hostSessionCookieName+"=b")
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, request)
		if reached || recorder.Code != http.StatusSeeOther || recorder.Header().Get("Location") != "/databases" ||
			recorder.Header().Get("Cache-Control") != "no-store" || len(recorder.Header().Values("Set-Cookie")) != 0 || recorder.Body.Len() != 0 {
			t.Fatalf("%s: reached=%v %d %v", path, reached, recorder.Code, recorder.Header())
		}
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/dbtool/phpmyadmin/", nil))
	if reached || recorder.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST: %d", recorder.Code)
	}
	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/dbtooling", nil))
	if !reached {
		t.Fatal("another path did not reach the panel")
	}
}

func TestDBToolsPingAnswersOnlyThePanel(t *testing.T) {
	f := newDoorFixture(t)
	t.Setenv("CELIKPANEL_LISTEN", ":1923")
	recorder := f.send(t, dbToolsPingPath, doorRequest{headers: map[string]string{"Origin": "https://" + doorHost + ":1923"}})
	if recorder.Code != http.StatusNoContent || recorder.Header().Get("Access-Control-Allow-Origin") != "https://"+doorHost+":1923" ||
		recorder.Header().Get("Access-Control-Allow-Credentials") != "" || len(recorder.Header().Values("Set-Cookie")) != 0 {
		t.Fatalf("ping from the panel: %d %v", recorder.Code, recorder.Header())
	}
	if recorder := f.send(t, dbToolsPingPath, doorRequest{headers: map[string]string{"Origin": "https://evil.example"}}); recorder.Code != http.StatusNoContent || recorder.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatalf("ping from another site: %v", recorder.Header())
	}
	if recorder := f.send(t, dbToolsPingPath, doorRequest{method: http.MethodPost}); recorder.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST ping: %d", recorder.Code)
	}
}

func TestDBToolsPanelPagesNameTheDoorAndCutWindows(t *testing.T) {
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "https://"+doorHost+":1923/", nil)
	securityHeaders(true, okHandler()).ServeHTTP(recorder, request)
	if got := recorder.Header().Get("Content-Security-Policy"); !strings.Contains(got, "connect-src 'self' https://"+doorHost+":1924;") {
		t.Fatalf("panel CSP = %q", got)
	}
	if got := recorder.Header().Get("Cross-Origin-Opener-Policy"); got != "same-origin" {
		t.Fatalf("panel COOP = %q", got)
	}
	// A Host the door could not use adds nothing (no injection into the policy).
	recorder = httptest.NewRecorder()
	request = httptest.NewRequest(http.MethodGet, "/", nil)
	request.Host = "a; script-src *"
	securityHeaders(true, okHandler()).ServeHTTP(recorder, request)
	if got := recorder.Header().Get("Content-Security-Policy"); got != panelContentSecurityPolicy("") {
		t.Fatalf("panel CSP with an odd Host = %q", got)
	}
}

func TestDBToolsStatusSaysWhyAndWhoActs(t *testing.T) {
	f := newDoorFixture(t)
	l := &f.panel.dbTools.listener
	l.state, l.cause, l.site = dbToolsStateConflict, dbToolsCauseSite, "node.example.test"
	read := func(user int) dbToolsStatusAnswer {
		request := httptest.NewRequest(http.MethodGet, "https://"+doorHost+":1923"+dbToolsAPIRoot+"/status", nil)
		request.AddCookie(panelCookie(f.tokens[user]))
		recorder := httptest.NewRecorder()
		f.api.ServeHTTP(recorder, request)
		var answer dbToolsStatusAnswer
		if recorder.Code != http.StatusOK || json.Unmarshal(recorder.Body.Bytes(), &answer) != nil {
			t.Fatalf("status for %d: %d %s", user, recorder.Code, recorder.Body.String())
		}
		return answer
	}
	if got := read(doorAdminID); got.Port != 1924 || got.State != dbToolsStateConflict || got.Cause != dbToolsCauseSite || got.Site != "node.example.test" || got.Firewall == "" {
		t.Fatalf("administrator: %+v", got)
	}
	if got := read(doorCustomerID); got.Cause != dbToolsCauseSite || got.Site != "" || got.Firewall != "" {
		t.Fatalf("customer: %+v", got)
	}
}
