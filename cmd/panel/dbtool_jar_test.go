package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

// Slice B1, fix round 1, point 2: the tools' own cookies stay in the panel
// (dbtool_jar.go). Test values only: no real cookie or pass appears here.

// jarTool is a tool that signs in at /login, keeps a cookie for a deeper
// path, deletes its language cookie at /logout and records what it receives.
type jarTool struct {
	received []string
}

func (j *jarTool) serve(t *testing.T, f *doorFixture) {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		j.received = append(j.received, r.Header.Get("Cookie"))
		switch {
		case strings.HasSuffix(r.URL.Path, "/login"):
			w.Header().Add("Set-Cookie", "phpMyAdmin=tool-session; path=/dbtool/phpmyadmin/; HttpOnly; Secure; SameSite=Strict")
			w.Header().Add("Set-Cookie", "pma_lang=tr; path=/dbtool/phpmyadmin/")
			w.Header().Add("Set-Cookie", "deep=1; path=/dbtool/phpmyadmin/sub/")
			w.Header().Add("Set-Cookie", "celikpanel_session=from-tool; path=/")
		case strings.HasSuffix(r.URL.Path, "/logout"):
			w.Header().Add("Set-Cookie", "pma_lang=deleted; expires=Thu, 01-Jan-1970 00:00:01 GMT; Max-Age=0; path=/dbtool/phpmyadmin/")
			w.Header().Add("Set-Cookie", "deep=; path=/dbtool/phpmyadmin/sub/")
		}
		_, _ = w.Write([]byte("tool page"))
	}))
	t.Cleanup(server.Close)
	target, _ := url.Parse(server.URL)
	dbToolsUpstream = *target
}

func (j *jarTool) last() string { return j.received[len(j.received)-1] }

func TestDBToolsCookiesStayInThePanel(t *testing.T) {
	f := newDoorFixture(t)
	tool := &jarTool{}
	tool.serve(t, f)
	tools := f.open(t, doorCustomerID, "phpmyadmin")
	// What a website on the panel's host name could have put in the browser:
	// the tool's own cookie name (also as with a longer Path or Domain= - a
	// browser sends only name=value either way), twice.
	planted := []*http.Cookie{panelCookie(f.tokens[doorCustomerID]), tools,
		{Name: "phpMyAdmin", Value: "attacker-session"}, {Name: "phpMyAdmin", Value: "attacker-longer-path"}, {Name: "pma_lang", Value: "xx"}}
	navigate := map[string]string{"Sec-Fetch-Site": "same-origin", "Sec-Fetch-Mode": "navigate", "Sec-Fetch-User": "?1", "Sec-Fetch-Dest": "document"}
	get := func(path string, cookies []*http.Cookie) *httptest.ResponseRecorder {
		t.Helper()
		recorder := f.send(t, path, doorRequest{cookies: cookies, headers: navigate})
		if recorder.Code != http.StatusOK {
			t.Fatalf("%s: %d %s", path, recorder.Code, recorder.Body.String())
		}
		if got := recorder.Header().Values("Set-Cookie"); len(got) != 0 {
			t.Fatalf("%s: a tool's Set-Cookie reached the browser: %q", path, got)
		}
		return recorder
	}
	get("/dbtool/phpmyadmin/login", planted)
	if tool.last() != "" {
		t.Fatalf("the browser's cookies reached the tool: %q", tool.last())
	}
	get("/dbtool/phpmyadmin/index.php", planted)
	if tool.last() != "phpMyAdmin=tool-session; pma_lang=tr" {
		t.Fatalf("the tool received %q, want only the jar's cookies", tool.last())
	}
	get("/dbtool/phpmyadmin/sub/page.php", planted)
	if tool.last() != "deep=1; phpMyAdmin=tool-session; pma_lang=tr" {
		t.Fatalf("the deeper path received %q", tool.last())
	}
	// The tool deletes cookies: Max-Age=0 with a past Expires, and an empty value.
	get("/dbtool/phpmyadmin/sub/logout", planted)
	get("/dbtool/phpmyadmin/sub/page.php", planted)
	if tool.last() != "phpMyAdmin=tool-session" {
		t.Fatalf("after the tool's deletions the tool received %q", tool.last())
	}
	// Pressing Open again (a new tools session of the same panel session)
	// finds the same jar: no new sign-in to the tool.
	again := f.open(t, doorCustomerID, "phpmyadmin")
	get("/dbtool/phpmyadmin/index.php", []*http.Cookie{panelCookie(f.tokens[doorCustomerID]), again})
	if tool.last() != "phpMyAdmin=tool-session" {
		t.Fatalf("Open again: the tool received %q", tool.last())
	}
	// Another panel session never sees this jar.
	admin := f.open(t, doorAdminID, "phpmyadmin")
	get("/dbtool/phpmyadmin/index.php", []*http.Cookie{panelCookie(f.tokens[doorAdminID]), admin})
	if tool.last() != "" {
		t.Fatalf("another panel session's request received %q", tool.last())
	}
	// The other tool has a jar of its own.
	other := f.open(t, doorCustomerID, "phppgadmin")
	get("/dbtool/phppgadmin/", []*http.Cookie{panelCookie(f.tokens[doorCustomerID]), other})
	if tool.last() != "" {
		t.Fatalf("the other tool received %q", tool.last())
	}
}

// Every ending of the panel session empties its jars; so does the tool's
// removal.
func TestDBToolsCookieJarEndsWithThePanelSession(t *testing.T) {
	signIn := func(t *testing.T, f *doorFixture, user int) dbToolsJarKey {
		t.Helper()
		tools := f.open(t, user, "phpmyadmin")
		f.lastTools = tools
		recorder := f.send(t, "/dbtool/phpmyadmin/login", doorRequest{cookies: []*http.Cookie{panelCookie(f.tokens[user]), tools}})
		key := dbToolsJarKey{session: dbToolsHash(f.tokens[user]), tool: "phpmyadmin", account: user}
		if recorder.Code != http.StatusOK || f.panel.dbTools.jars.count(key) == 0 {
			t.Fatalf("the tool's sign-in did not reach the jar: %d", recorder.Code)
		}
		return key
	}
	exec := func(t *testing.T, f *doorFixture, query string, args ...any) {
		t.Helper()
		if _, err := f.panel.db.GetDB().Exec(query, args...); err != nil {
			t.Fatal(err)
		}
	}
	for _, c := range []struct {
		name string
		end  func(t *testing.T, f *doorFixture)
	}{
		// Sign-out, password change and two-step change all delete the
		// session's row (the password and two-step changes every row of the
		// account); the sweep reads it.
		{"session row gone (sign-out elsewhere, password or two-step change)", func(t *testing.T, f *doorFixture) {
			exec(t, f, `DELETE FROM sessions WHERE user_id = ?`, doorCustomerID)
			f.panel.sweepDBToolsJars(context.Background(), time.Now(), true)
		}},
		{"24-hour end", func(t *testing.T, f *doorFixture) {
			exec(t, f, `UPDATE sessions SET expires_at = ? WHERE token_hash = ?`, time.Now().Add(-time.Minute).UTC().Format(time.RFC3339), tokenHash(f.tokens[doorCustomerID]))
			f.panel.sweepDBToolsJars(context.Background(), time.Now(), true)
		}},
		{"idle end", func(t *testing.T, f *doorFixture) {
			exec(t, f, `UPDATE sessions SET last_seen_at = ? WHERE token_hash = ?`, time.Now().Add(-9*time.Hour).UTC().Format(time.RFC3339), tokenHash(f.tokens[doorCustomerID]))
			f.panel.sweepDBToolsJars(context.Background(), time.Now(), true)
		}},
		{"idle end met by the door", func(t *testing.T, f *doorFixture) {
			exec(t, f, `UPDATE sessions SET last_seen_at = ? WHERE token_hash = ?`, time.Now().Add(-9*time.Hour).UTC().Format(time.RFC3339), tokenHash(f.tokens[doorCustomerID]))
			if recorder := f.send(t, "/dbtool/phpmyadmin/", doorRequest{cookies: []*http.Cookie{panelCookie(f.tokens[doorCustomerID]), f.lastTools}}); recorder.Code != http.StatusUnauthorized {
				t.Fatalf("the door met the idle end: %d", recorder.Code)
			}
		}},
		{"sign-out", func(t *testing.T, f *doorFixture) {
			request := withSessionToken(httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", nil), f.tokens[doorCustomerID])
			request = request.WithContext(context.WithValue(request.Context(), callerKey, &Caller{ID: doorCustomerID, Role: roleCustomer}))
			f.panel.handleLogout(httptest.NewRecorder(), request)
		}},
		{"tool removed", func(t *testing.T, f *doorFixture) {
			f.installed = []string{"phppgadmin"}
			f.panel.dbTools.installed.at = time.Now().Add(-time.Hour)
			f.mint(t, doorCustomerID, "phpmyadmin")
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := newDoorFixture(t)
			(&jarTool{}).serve(t, f)
			key := signIn(t, f, doorCustomerID)
			c.end(t, f)
			if n := f.panel.dbTools.jars.count(key); n != 0 {
				t.Fatalf("%s: the jar still holds %d cookies", c.name, n)
			}
		})
	}
	// "Log in as": the operator's jar ends; Return: the "Log in as" session's.
	f := newDoorFixture(t)
	(&jarTool{}).serve(t, f)
	operatorKey := signIn(t, f, doorAdminID)
	target, err := f.panel.users.GetByID(context.Background(), doorCustomerID)
	if err != nil {
		t.Fatal(err)
	}
	impersonate := withSessionToken(httptest.NewRequest(http.MethodPost, "/api/v1/users/impersonate", nil), f.tokens[doorAdminID])
	recorder := httptest.NewRecorder()
	f.panel.handleImpersonate(recorder, impersonate, &Caller{ID: doorAdminID, Role: roleAdmin}, target)
	imp := cookieNamed(recorder, hostSessionCookieName)
	if recorder.Code != http.StatusOK || imp == nil || imp.Value == "" {
		t.Fatalf("Log in as: %d", recorder.Code)
	}
	if n := f.panel.dbTools.jars.count(operatorKey); n != 0 {
		t.Fatalf("Log in as: the operator's jar still holds %d cookies", n)
	}
	operator := f.tokens[doorAdminID]
	f.tokens[doorCustomerID] = imp.Value
	impKey := signIn(t, f, doorCustomerID)
	back := httptest.NewRequest(http.MethodPost, "/api/v1/auth/unimpersonate", nil)
	back.AddCookie(&http.Cookie{Name: hostImpersonatorCookieName, Value: operator})
	back = withSessionToken(back, imp.Value)
	back = back.WithContext(context.WithValue(back.Context(), callerKey, &Caller{ID: doorCustomerID, Role: roleCustomer, ImpersonatorID: doorAdminID}))
	recorder = httptest.NewRecorder()
	f.panel.handleUnimpersonate(recorder, back)
	if recorder.Code != http.StatusOK {
		t.Fatalf("Return: %d %s", recorder.Code, recorder.Body.String())
	}
	if n := f.panel.dbTools.jars.count(impKey); n != 0 {
		t.Fatalf("Return: the Log in as session's jar still holds %d cookies", n)
	}
}

// The jar is bounded: cookies and bytes per jar, jars in all; at a limit
// the oldest goes, never a panic.
func TestDBToolsCookieJarIsBounded(t *testing.T) {
	var jars dbToolsJars
	now := time.Now()
	key := dbToolsJarKey{session: "s", tool: "phpmyadmin"}
	var many []*http.Cookie
	for i := 0; i < 3*dbToolsJarCookiesMax; i++ {
		many = append(many, &http.Cookie{Name: fmt.Sprintf("c%03d", i), Value: "v", Path: "/dbtool/phpmyadmin/"})
	}
	jars.store(key, many, "/dbtool/phpmyadmin/x", now)
	if n := jars.count(key); n != dbToolsJarCookiesMax {
		t.Fatalf("cookies per jar: %d, want %d", n, dbToolsJarCookiesMax)
	}
	if got := jars.header(key, "/dbtool/phpmyadmin/x", now); strings.Contains(got, "c000=") || !strings.Contains(got, fmt.Sprintf("c%03d=", 3*dbToolsJarCookiesMax-1)) {
		t.Fatalf("the oldest did not go first: %q", got)
	}
	big := strings.Repeat("b", dbToolsJarCookieBytesMax-10)
	var heavy []*http.Cookie
	for i := 0; i < 10; i++ {
		heavy = append(heavy, &http.Cookie{Name: fmt.Sprintf("h%d", i), Value: big, Path: "/"})
	}
	heavy = append(heavy, &http.Cookie{Name: "huge", Value: strings.Repeat("x", dbToolsJarCookieBytesMax+1)})
	jars.store(key, heavy, "/", now)
	total := 0
	jars.mu.Lock()
	for _, cookie := range jars.jars[key].cookies {
		total += cookie.size()
		if cookie.name == "huge" {
			t.Error("a cookie above the per-cookie limit was kept")
		}
	}
	jars.mu.Unlock()
	if total > dbToolsJarBytesMax {
		t.Fatalf("bytes per jar: %d > %d", total, dbToolsJarBytesMax)
	}
	for i := 0; i < dbToolsJarsMax+50; i++ {
		jars.store(dbToolsJarKey{session: fmt.Sprintf("s%d", i), tool: "phppgadmin", account: 100 + i}, []*http.Cookie{{Name: "PPA_ID", Value: "x"}}, "/dbtool/phppgadmin/", now.Add(time.Duration(i)*time.Millisecond))
	}
	jars.mu.Lock()
	count := len(jars.jars)
	jars.mu.Unlock()
	if count > dbToolsJarsMax {
		t.Fatalf("jars in all: %d > %d", count, dbToolsJarsMax)
	}
	// An expired cookie is not sent and goes from the jar.
	short := dbToolsJarKey{session: "short", tool: "phpmyadmin"}
	jars.store(short, []*http.Cookie{{Name: "a", Value: "1", MaxAge: 1}, {Name: "b", Value: "2", Expires: now.Add(time.Hour)}}, "/", now)
	if got := jars.header(short, "/", now.Add(2*time.Second)); got != "b=2" {
		t.Fatalf("expired cookie: %q", got)
	}
}
