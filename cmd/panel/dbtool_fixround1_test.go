package main

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

// Slice B1, fix round 1 after the first independent review (30 November
// 2026). Test values only: no real cookie, pass or proof appears here.

// Point 5: a tool path is taken only in its clean form - the reviewer's
// shapes reach neither the other tool nor the Agent's PHP check.
func TestDBToolsDoorTakesOnlyCleanPaths(t *testing.T) {
	f := newDoorFixture(t)
	tools := f.open(t, doorAdminID, "phpmyadmin")
	signedIn := []*http.Cookie{panelCookie(f.tokens[doorAdminID]), tools}
	sameOrigin := map[string]string{"Sec-Fetch-Site": "same-origin"}
	for _, shape := range []string{
		"/dbtool/phpmyadmin/../phppgadmin/",
		"/dbtool/phpmyadmin/../phppgadmin/index.php",
		"/dbtool/phpmyadmin/../../__celikpanel_php_check/phpmyadmin",
		"/dbtool/phpmyadmin/%2e%2e/phppgadmin/",
		"/dbtool/phpmyadmin/%2E%2E/%2e%2e/__celikpanel_php_check/phpmyadmin",
		"/dbtool/phpmyadmin/..%2fphppgadmin/",
		"/dbtool/phpmyadmin/..%2F..%2F__celikpanel_php_check%2Fphpmyadmin",
		"/dbtool/phpmyadmin/..%5c..%5c__celikpanel_php_check/phpmyadmin",
		"/dbtool/phpmyadmin/%2e/index.php",
		"/dbtool/phpmyadmin/./index.php",
		"/dbtool/phpmyadmin//index.php",
		"/dbtool/phppgadmin/../phpmyadmin/",
	} {
		recorder := f.send(t, shape, doorRequest{cookies: signedIn, headers: sameOrigin})
		if recorder.Code != http.StatusNotFound || doorReason(recorder) != string(dbToolsReasonNotFound) || f.reached != 0 {
			t.Fatalf("%s: %d %q, tool reached %d", shape, recorder.Code, doorReason(recorder), f.reached)
		}
	}
	// Another host name still gets 421, not the page.
	if recorder := f.send(t, "/dbtool/phpmyadmin/../phppgadmin/", doorRequest{host: "evil.example:1924", cookies: signedIn}); recorder.Code != http.StatusMisdirectedRequest {
		t.Fatalf("an unclean path under another host name: %d", recorder.Code)
	}
	// The clean form reaches the tool.
	if recorder := f.send(t, "/dbtool/phpmyadmin/index.php", doorRequest{cookies: signedIn, headers: sameOrigin}); recorder.Code != http.StatusOK || f.reached != 1 {
		t.Fatalf("the clean path: %d, reached %d", recorder.Code, f.reached)
	}
}

// Point 6: from another origin of the same site (another port of the panel's
// host name, a sibling host name) only a top-level navigation is taken; the
// panel's own way in, with the headers a browser sends on it
// (panelWindowNavigation), keeps working.
func TestDBToolsDoorTakesSameSiteOnlyAsTopLevelNavigation(t *testing.T) {
	f := newDoorFixture(t)
	_, pass := f.mint(t, doorCustomerID, "phpmyadmin")
	panel := panelCookie(f.tokens[doorCustomerID])
	entered := f.send(t, dbToolsEnterPath+"?t="+url.QueryEscape(pass), doorRequest{cookies: []*http.Cookie{panel}, headers: panelWindowNavigation})
	tools := cookieNamed(entered, dbToolsCookieName)
	if entered.Code != http.StatusSeeOther || tools == nil {
		t.Fatalf("the panel's window at the enter address: %d", entered.Code)
	}
	signedIn := []*http.Cookie{panel, tools}
	if recorder := f.send(t, "/dbtool/phpmyadmin/", doorRequest{cookies: signedIn, headers: panelWindowNavigation}); recorder.Code != http.StatusOK || f.reached != 1 {
		t.Fatalf("the redirect into the tool: %d", recorder.Code)
	}
	// The tool's own pages: same-origin requests as before.
	for _, headers := range []map[string]string{
		{"Sec-Fetch-Site": "same-origin", "Sec-Fetch-Mode": "no-cors", "Sec-Fetch-Dest": "script"},
		{"Sec-Fetch-Site": "same-origin", "Sec-Fetch-Mode": "cors", "Sec-Fetch-Dest": "empty"},
		{"Sec-Fetch-Site": "same-origin", "Sec-Fetch-Mode": "navigate", "Sec-Fetch-Dest": "frame"},
	} {
		if recorder := f.send(t, "/dbtool/phpmyadmin/", doorRequest{cookies: signedIn, headers: headers}); recorder.Code != http.StatusOK {
			t.Fatalf("same-origin %v: %d", headers, recorder.Code)
		}
	}
	reached := f.reached
	// A page of another origin of the same site driving the tool: refused.
	for _, headers := range []map[string]string{
		{"Sec-Fetch-Site": "same-site", "Sec-Fetch-Mode": "no-cors", "Sec-Fetch-Dest": "image"},
		{"Sec-Fetch-Site": "same-site", "Sec-Fetch-Mode": "no-cors", "Sec-Fetch-Dest": "script"},
		{"Sec-Fetch-Site": "same-site", "Sec-Fetch-Mode": "cors", "Sec-Fetch-Dest": "empty"},
		{"Sec-Fetch-Site": "same-site", "Sec-Fetch-Mode": "navigate", "Sec-Fetch-Dest": "iframe"},
		{"Sec-Fetch-Site": "same-site"},
	} {
		recorder := f.send(t, "/dbtool/phpmyadmin/index.php?route=/sql", doorRequest{cookies: signedIn, headers: headers})
		if recorder.Code != http.StatusForbidden || doorReason(recorder) != string(dbToolsReasonCrossSite) || f.reached != reached {
			t.Fatalf("same-site %v: %d, tool reached %d", headers, recorder.Code, f.reached)
		}
	}
	// A pass redeemed by anything but a top-level navigation: refused.
	_, pass = f.mint(t, doorCustomerID, "phpmyadmin")
	if recorder := f.send(t, dbToolsEnterPath+"?t="+url.QueryEscape(pass), doorRequest{cookies: []*http.Cookie{panel},
		headers: map[string]string{"Sec-Fetch-Site": "same-site", "Sec-Fetch-Mode": "no-cors", "Sec-Fetch-Dest": "image"}}); recorder.Code != http.StatusForbidden || cookieNamed(recorder, dbToolsCookieName) != nil {
		t.Fatalf("enter as an image: %d", recorder.Code)
	}
}

// Point 3: an open tool window does not keep the panel session alive against
// the idle setting. A request without the person's mark (a tool page that
// refreshes or polls) is admitted but moves neither idle clock; the session
// then idles out. A change and a navigation the person made move it.
func TestDBToolsToolPollingDoesNotKeepThePanelAwake(t *testing.T) {
	f := newDoorFixture(t)
	tools := f.open(t, doorCustomerID, "phpmyadmin")
	signedIn := []*http.Cookie{panelCookie(f.tokens[doorCustomerID]), tools}
	age := func(minutes int) {
		t.Helper()
		at := time.Now().Add(-time.Duration(minutes) * time.Minute)
		if _, err := f.panel.db.GetDB().Exec(`UPDATE sessions SET last_seen_at = ? WHERE token_hash = ?`, at.UTC().Format(time.RFC3339), tokenHash(f.tokens[doorCustomerID])); err != nil {
			t.Fatal(err)
		}
		f.panel.dbTools.mu.Lock()
		for _, kept := range f.panel.dbTools.sessions {
			kept.lastUse = at
		}
		f.panel.dbTools.mu.Unlock()
	}
	lastSeen := func() time.Time {
		t.Helper()
		identity, err := f.panel.sessions.ValidateIdentity(context.Background(), f.tokens[doorCustomerID])
		if err != nil {
			t.Fatal(err)
		}
		return identity.LastSeen
	}
	toolsLastUse := func() time.Time {
		f.panel.dbTools.mu.Lock()
		defer f.panel.dbTools.mu.Unlock()
		return f.panel.dbTools.sessions[dbToolsHash(tools.Value)].lastUse
	}
	polls := []map[string]string{
		{"Sec-Fetch-Site": "same-origin", "Sec-Fetch-Mode": "cors", "Sec-Fetch-Dest": "empty"},
		{"Sec-Fetch-Site": "same-origin", "Sec-Fetch-Mode": "navigate", "Sec-Fetch-Dest": "document"}, // a refresh by the page itself
		{"Sec-Fetch-Site": "same-origin", "Sec-Fetch-Mode": "navigate", "Sec-Fetch-Dest": "frame"},
		{},
	}
	age(50)
	before, beforeTools := lastSeen(), toolsLastUse()
	for _, headers := range polls {
		if recorder := f.send(t, "/dbtool/phpmyadmin/index.php?route=/", doorRequest{cookies: signedIn, headers: headers}); recorder.Code != http.StatusOK {
			t.Fatalf("poll %v: %d", headers, recorder.Code)
		}
	}
	// Slice C1: a tool's own POST (phpMyAdmin's tree, configuration,
	// keep-alive, auto refresh) is not use either.
	for _, headers := range polls[:1] {
		if recorder := f.send(t, "/dbtool/phpmyadmin/index.php?route=/server/status/processes/refresh", doorRequest{method: http.MethodPost, cookies: signedIn, headers: headers}); recorder.Code != http.StatusOK {
			t.Fatalf("tool POST %v: %d", headers, recorder.Code)
		}
	}
	if !lastSeen().Equal(before) || !toolsLastUse().Equal(beforeTools) {
		t.Fatalf("a request without the person's mark moved the idle clock: %v -> %v, tools %v -> %v", before, lastSeen(), beforeTools, toolsLastUse())
	}
	// Polling on past the idle setting: the panel session idles out (the
	// tools session, younger here, does not keep it).
	if _, err := f.panel.db.GetDB().Exec(`UPDATE sessions SET last_seen_at = ? WHERE token_hash = ?`, time.Now().Add(-61*time.Minute).UTC().Format(time.RFC3339), tokenHash(f.tokens[doorCustomerID])); err != nil {
		t.Fatal(err)
	}
	if recorder := f.send(t, "/dbtool/phpmyadmin/index.php?route=/", doorRequest{cookies: signedIn, headers: polls[0]}); recorder.Code != http.StatusUnauthorized {
		t.Fatalf("polling past the idle time: %d", recorder.Code)
	}
	if _, err := f.panel.sessions.ValidateIdentity(context.Background(), f.tokens[doorCustomerID]); err == nil {
		t.Fatal("the panel session outlived its idle time under a polling tool")
	}
	// A navigation the person made is use, a form sent as one too (slice C1:
	// a tool's own POST is not; the door's activity report is,
	// TestDBToolsActivityReportIsTheOnlyOtherUse).
	for _, c := range []struct {
		method  string
		headers map[string]string
	}{
		{http.MethodPost, map[string]string{"Sec-Fetch-Site": "same-origin", "Sec-Fetch-Mode": "navigate", "Sec-Fetch-User": "?1", "Sec-Fetch-Dest": "document"}},
		{http.MethodGet, map[string]string{"Sec-Fetch-Site": "same-origin", "Sec-Fetch-Mode": "navigate", "Sec-Fetch-User": "?1", "Sec-Fetch-Dest": "document"}},
	} {
		g := newDoorFixture(t)
		gTools := g.open(t, doorCustomerID, "phpmyadmin")
		if _, err := g.panel.db.GetDB().Exec(`UPDATE sessions SET last_seen_at = ? WHERE token_hash = ?`, time.Now().Add(-50*time.Minute).UTC().Format(time.RFC3339), tokenHash(g.tokens[doorCustomerID])); err != nil {
			t.Fatal(err)
		}
		recorder := g.send(t, "/dbtool/phpmyadmin/index.php", doorRequest{method: c.method, cookies: []*http.Cookie{panelCookie(g.tokens[doorCustomerID]), gTools}, headers: c.headers})
		identity, err := g.panel.sessions.ValidateIdentity(context.Background(), g.tokens[doorCustomerID])
		if recorder.Code != http.StatusOK || err != nil || time.Since(identity.LastSeen) > time.Minute {
			t.Fatalf("%s %v: %d, last seen %v", c.method, c.headers, recorder.Code, identity.LastSeen)
		}
	}
}

// Point 8c: without HTTPS on the panel there is no door; the pass request
// says so as what it is (reason "off"), never as "still starting".
func TestDBToolsPassSaysWhenThePanelHasNoHTTPS(t *testing.T) {
	f := newDoorFixture(t)
	f.panel.dbTools.listener.off = true
	recorder, _ := f.mint(t, doorAdminID, "phpmyadmin")
	if recorder.Code != http.StatusConflict || signinErrorCode(t, recorder) != errCodeDBToolsPortUnavailable ||
		!strings.Contains(recorder.Body.String(), `"reason":"off"`) || !strings.Contains(recorder.Body.String(), "served over HTTPS") {
		t.Fatalf("no HTTPS: %d %s", recorder.Code, recorder.Body.String())
	}
	f.panel.dbTools.listener.off, f.panel.dbTools.listener.started = false, false
	if recorder, _ := f.mint(t, doorAdminID, "phpmyadmin"); !strings.Contains(recorder.Body.String(), `"reason":"starting"`) {
		t.Fatalf("starting: %d %s", recorder.Code, recorder.Body.String())
	}
}
