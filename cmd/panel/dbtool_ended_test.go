package main

import (
	"context"
	"fmt"
	"html"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

// Slice C1 (1 December 2026), part 2: a closed tool window names the one
// cause (dbtool_ended.go). Test values only.

// saysCause: the door's page names reason, in English and Turkish (the idle
// minutes filled in), and removes the tools cookie.
func saysCause(t *testing.T, recorder *httptest.ResponseRecorder, reason dbToolsReason, minutes int) {
	t.Helper()
	if got := doorReason(recorder); got != string(reason) {
		t.Fatalf("reason %q, want %q (%d)", got, reason, recorder.Code)
	}
	// These requests name no language, so the page says it in these two.
	for _, language := range []string{"en", "tr"} {
		words := strings.ReplaceAll(dbToolsWords[reason].Of(language), "{n}", fmt.Sprint(minutes))
		if !strings.Contains(recorder.Body.String(), html.EscapeString(words)) {
			t.Fatalf("%s: the page does not say %q", reason, words)
		}
	}
}

func TestDBToolsClosedWindowSaysTheOneCause(t *testing.T) {
	toolRequest := func(f *doorFixture, user int, tools *http.Cookie) *httptest.ResponseRecorder {
		return f.send(t, "/dbtool/phpmyadmin/", doorRequest{cookies: []*http.Cookie{panelCookie(f.tokens[user]), tools}})
	}
	for _, c := range []struct {
		name    string
		end     func(t *testing.T, f *doorFixture, tools *http.Cookie)
		first   dbToolsReason // the first request after the end
		then    dbToolsReason // every later one (the record of the end)
		minutes int
	}{
		{"the person signed out", func(t *testing.T, f *doorFixture, tools *http.Cookie) {
			request := withSessionToken(httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", nil), f.tokens[doorCustomerID])
			f.panel.handleLogout(httptest.NewRecorder(), request)
		}, dbToolsReasonEndedSignOut, dbToolsReasonEndedSignOut, 0},
		{"Log in as", func(t *testing.T, f *doorFixture, tools *http.Cookie) {
			f.panel.endDBToolsForSession(f.tokens[doorCustomerID], dbToolsReasonEndedLogInAs)
		}, dbToolsReasonEndedLogInAs, dbToolsReasonEndedLogInAs, 0},
		{"Return", func(t *testing.T, f *doorFixture, tools *http.Cookie) {
			f.panel.endDBToolsForSession(f.tokens[doorCustomerID], dbToolsReasonEndedReturn)
		}, dbToolsReasonEndedReturn, dbToolsReasonEndedReturn, 0},
		{"the tools session idle", func(t *testing.T, f *doorFixture, tools *http.Cookie) {
			setDoorIdle(t, f, 15)
			ageDoorSession(t, f, doorCustomerID, 16)
			if _, err := f.panel.db.GetDB().Exec(`UPDATE sessions SET last_seen_at = ? WHERE token_hash = ?`, time.Now().UTC().Format(time.RFC3339), tokenHash(f.tokens[doorCustomerID])); err != nil {
				t.Fatal(err)
			}
		}, dbToolsReasonEndedIdle, dbToolsReasonEndedIdle, 15},
		{"the panel session idle", func(t *testing.T, f *doorFixture, tools *http.Cookie) {
			setDoorIdle(t, f, 15)
			if _, err := f.panel.db.GetDB().Exec(`UPDATE sessions SET last_seen_at = ? WHERE token_hash = ?`, time.Now().Add(-16*time.Minute).UTC().Format(time.RFC3339), tokenHash(f.tokens[doorCustomerID])); err != nil {
				t.Fatal(err)
			}
		}, dbToolsReasonEndedIdle, dbToolsReasonEndedIdle, 15},
		{"the panel session revoked", func(t *testing.T, f *doorFixture, tools *http.Cookie) {
			if err := f.panel.sessions.Delete(context.Background(), f.tokens[doorCustomerID]); err != nil {
				t.Fatal(err)
			}
		}, dbToolsReasonSignedOut, dbToolsReasonSignedOut, 0},
		{"pushed out by newer windows", func(t *testing.T, f *doorFixture, tools *http.Cookie) {
			for i := 0; i < dbToolsSessionsPerPanelSession; i++ {
				if _, err := f.panel.dbTools.openSession(dbToolSession{panelSessionHash: dbToolsHash(f.tokens[doorCustomerID]), userID: doorCustomerID,
					tool: "phpmyadmin", host: doorHost, client: dbToolsClientKey(doorClient)}, time.Now().Add(time.Duration(i+1)*time.Second)); err != nil {
					t.Fatal(err)
				}
			}
		}, dbToolsReasonEvicted, dbToolsReasonEvicted, 0},
		{"the tool no longer installed", func(t *testing.T, f *doorFixture, tools *http.Cookie) {
			f.installed = []string{"phppgadmin"}
			f.panel.dbTools.installed.at = time.Now().Add(-time.Hour)
		}, dbToolsReasonNotInstalled, dbToolsReasonNotInstalled, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := newDoorFixture(t)
			tools := f.open(t, doorCustomerID, "phpmyadmin")
			c.end(t, f, tools)
			first := toolRequest(f, doorCustomerID, tools)
			saysCause(t, first, c.first, c.minutes)
			if first.Code < 400 || f.reached != 0 {
				t.Fatalf("%s: %d, tool reached %d", c.name, first.Code, f.reached)
			}
			// Later requests of that window (the browser may keep the cookie
			// a while: another frame, a request already sent) read the record.
			if c.name == "the person signed out" || c.name == "the panel session revoked" || strings.Contains(c.name, "panel session idle") {
				// The panel cookie is gone with the session: sign in again,
				// and the old window still says why it was closed.
				fresh, err := f.panel.sessions.Create(context.Background(), doorCustomerID)
				if err != nil {
					t.Fatal(err)
				}
				f.tokens[doorCustomerID] = fresh
			}
			saysCause(t, toolRequest(f, doorCustomerID, tools), c.then, c.minutes)
		})
	}

	// A cookie another panel process gave (a restart; a release before C1
	// had no process name), a made-up one of this process, another sign-in's.
	f := newDoorFixture(t)
	tools := f.open(t, doorCustomerID, "phpmyadmin")
	instance, random, _ := strings.Cut(tools.Value, ".")
	for _, c := range []struct {
		value string
		want  dbToolsReason
	}{
		{"0therProces." + random, dbToolsReasonRestarted},
		{random, dbToolsReasonRestarted},
		{instance + "." + strings.Repeat("A", len(random)), dbToolsReasonUnknown},
	} {
		recorder := toolRequest(f, doorCustomerID, &http.Cookie{Name: dbToolsCookieName, Value: c.value})
		saysCause(t, recorder, c.want, 0)
		if removed := cookieNamed(recorder, dbToolsCookieName); removed == nil || removed.MaxAge >= 0 {
			t.Fatalf("%s: the cookie was not removed", c.want)
		}
	}
	other := f.open(t, doorAdminID, "phpmyadmin")
	saysCause(t, toolRequest(f, doorCustomerID, other), dbToolsReasonOtherSignin, 0)
	if f.reached != 0 {
		t.Fatal("a refused window reached the tool")
	}

	// Fix round 1 after the first review, point 5b: the cause is told only
	// to a request from the address the tools session was bound to.
	g := newDoorFixture(t)
	gTools := g.open(t, doorCustomerID, "phpmyadmin")
	g.panel.endDBToolsForSession(g.tokens[doorCustomerID], dbToolsReasonEndedLogInAs)
	for _, elsewhere := range []string{"198.51.100.7:5000", "[2001:db8:1::5]:5000"} {
		saysCause(t, g.send(t, "/dbtool/phpmyadmin/", doorRequest{cookies: []*http.Cookie{panelCookie(g.tokens[doorCustomerID]), gTools}, remote: elsewhere}), dbToolsReasonUnknown, 0)
	}
	saysCause(t, toolRequest(g, doorCustomerID, gTools), dbToolsReasonEndedLogInAs, 0)
}

// A window's request that carries the tools cookie but no panel cookie, from
// the person's own address (fix round 1 after the first review, point 5a):
// the tools session ends as in B1, and the window says - now and in the
// record - that the panel's sign-in cookie did not come, not that the person
// signed out; the panel session itself is untouched.
func TestDBToolsWindowWithoutThePanelCookieSaysSo(t *testing.T) {
	f := newDoorFixture(t)
	tools := f.open(t, doorCustomerID, "phpmyadmin")
	recorder := f.send(t, "/dbtool/phpmyadmin/", doorRequest{cookies: []*http.Cookie{tools}})
	if recorder.Code != http.StatusUnauthorized || f.reached != 0 {
		t.Fatalf("without the panel cookie: %d, tool reached %d", recorder.Code, f.reached)
	}
	saysCause(t, recorder, dbToolsReasonNoPanelCookie, 0)
	if _, live := f.panel.dbTools.session(tools.Value); live {
		t.Fatal("the tools session stayed")
	}
	saysCause(t, f.send(t, "/dbtool/phpmyadmin/", doorRequest{cookies: []*http.Cookie{panelCookie(f.tokens[doorCustomerID]), tools}}), dbToolsReasonNoPanelCookie, 0)
	again := f.open(t, doorCustomerID, "phpmyadmin")
	if recorder := f.send(t, "/dbtool/phpmyadmin/", doorRequest{cookies: []*http.Cookie{panelCookie(f.tokens[doorCustomerID]), again}}); recorder.Code != http.StatusOK {
		t.Fatalf("the panel session after that: %d", recorder.Code)
	}
}

func setDoorIdle(t *testing.T, f *doorFixture, minutes int) {
	t.Helper()
	if _, err := f.panel.db.GetDB().Exec(`INSERT OR REPLACE INTO panel_settings (key, value, updated_at) VALUES (?, ?, CURRENT_TIMESTAMP)`, settingSessionIdleMinutes, fmt.Sprint(minutes)); err != nil {
		t.Fatal(err)
	}
	invalidatePanelAccessCache()
	t.Cleanup(invalidatePanelAccessCache)
}

// The cause goes only to the holder of that cookie: it is read by the hash of
// the whole value; the record is bounded and ages out; the process name
// changes nothing in what a cookie admits.
func TestDBToolsEndedRecordIsTheHoldersOnlyAndBounded(t *testing.T) {
	f := newDoorFixture(t)
	tools := f.open(t, doorCustomerID, "phpmyadmin")
	instance, random, found := strings.Cut(tools.Value, ".")
	if !found || instance != f.panel.dbTools.instance || len(instance) != 11 || len(random) != 43 || len(tools.Value) > 128 {
		t.Fatalf("tools cookie shape: %d + %d", len(instance), len(random))
	}
	// Only the whole value finds the session; the jar is the panel session's.
	if _, ok := f.panel.dbTools.session(random); ok {
		t.Fatal("the random part alone found the session")
	}
	// Another process name: the first character changed to one it is not (the
	// name is random, so a fixed replacement would equal it once in 64 runs).
	other := "x"
	if tools.Value[0] == 'x' {
		other = "y"
	}
	if _, ok := f.panel.dbTools.session(other + tools.Value[1:]); ok {
		t.Fatal("another process name with the same random part found the session")
	}
	f.panel.endDBToolsForSession(f.tokens[doorCustomerID], dbToolsReasonEndedSignOut)
	here := dbToolsClientKey(doorClient)
	if cause, _ := f.panel.dbTools.whyEnded(tools.Value, here, time.Now()); cause != dbToolsReasonEndedSignOut {
		t.Fatalf("holder: %s", cause)
	}
	// Fix round 1 after the first review, point 5b: the same value from
	// another address learns nothing.
	for _, elsewhere := range []string{"198.51.100.7:5000", "[2001:db8:1::5]:5000", ""} {
		if cause, _ := f.panel.dbTools.whyEnded(tools.Value, dbToolsClientKey(elsewhere), time.Now()); cause != dbToolsReasonUnknown {
			t.Fatalf("the holder of the value elsewhere learned %s", cause)
		}
	}
	f.panel.dbTools.mu.Lock()
	for _, ended := range f.panel.dbTools.ended {
		if strings.Contains(ended.client, "203.0.113") {
			t.Error("the record keeps the client address itself")
		}
	}
	f.panel.dbTools.mu.Unlock()
	if cause, _ := f.panel.dbTools.whyEnded(instance+"."+strings.Repeat("B", 43), here, time.Now()); cause != dbToolsReasonUnknown {
		t.Fatalf("another cookie of this process learned %s", cause)
	}
	if cause, _ := f.panel.dbTools.whyEnded(tools.Value, here, time.Now().Add(dbToolsEndedLife)); cause != dbToolsReasonUnknown {
		t.Fatalf("after a day: %s", cause)
	}
	// Bounded: the oldest record goes first.
	s := &dbToolsState{}
	now := time.Now()
	s.mu.Lock()
	s.sessions = map[string]*dbToolSession{}
	for i := 0; i < dbToolsEndedMax+5; i++ {
		key := fmt.Sprint("k", i)
		s.sessions[key] = &dbToolSession{}
		s.endLocked(key, dbToolsReasonEvicted, now.Add(time.Duration(i)*time.Millisecond), 0)
	}
	_, firstKept := s.ended["k0"]
	_, lastKept := s.ended[fmt.Sprint("k", dbToolsEndedMax+4)]
	size := len(s.ended)
	s.mu.Unlock()
	if size != dbToolsEndedMax || firstKept || !lastKept {
		t.Fatalf("record size %d, oldest kept %v, newest kept %v", size, firstKept, lastKept)
	}
	// A session that was not live is not recorded (nobody's cookie names it).
	s.mu.Lock()
	s.endLocked("never-live", dbToolsReasonEvicted, now, 0)
	_, recorded := s.ended["never-live"]
	s.mu.Unlock()
	if recorded {
		t.Fatal("an end of a session that did not exist was recorded")
	}
}

// Every place that ends a tools session passes its own cause.
func TestDBToolsEveryEndNamesItsCause(t *testing.T) {
	for file, calls := range map[string][]string{
		"auth_handlers.go":    {"p.endDBToolsForSession(token, dbToolsReasonEndedSignOut)"},
		"account_handlers.go": {"p.endDBToolsForSession(orig, dbToolsReasonEndedLogInAs)", "p.endDBToolsForSession(curValue, dbToolsReasonEndedReturn)"},
	} {
		source, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for _, call := range calls {
			if strings.Count(string(source), call) != 1 {
				t.Fatalf("%s: %s", file, call)
			}
		}
		if strings.Count(string(source), "endDBToolsForSession(") != len(calls) {
			t.Fatalf("%s: an end without its cause", file)
		}
	}
}
