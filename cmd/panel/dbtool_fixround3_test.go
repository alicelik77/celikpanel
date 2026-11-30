package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"
)

// Slice B1, fix round 3 (1 December 2026): the jar keeps a tool's cookies
// whatever prefix their names carry. Over HTTPS Debian 13's phpMyAdmin 5.2.2
// names its cookies "__Secure-<name>_https" (Config::getCookieName); the
// attribute sets below are the ones its Session::setUp, Config::setCookie and
// Config::removeCookie produce through PHP's setcookie (the session cookie as
// the lab read it from the tools' local server, label 182). Before this round
// the jar refused every "__Secure-"/"__Host-" name, so the tool never got its
// session back and nobody could sign in. Test values only: no real cookie
// appears here.

// prefixedTool answers like phpMyAdmin 5.2.2 served as HTTPS, by the step
// the request's query names, and records the Cookie header it receives.
func prefixedTool(t *testing.T, received *[]string) {
	t.Helper()
	month := time.Now().Add(30 * 24 * time.Hour).UTC().Format(http.TimeFormat)
	const past = "Thu, 01 Jan 1970 00:00:01 GMT"
	const attributes = "; path=/dbtool/phpmyadmin/; secure; HttpOnly; SameSite=Strict"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*received = append(*received, r.Header.Get("Cookie"))
		add := func(value string) { w.Header().Add("Set-Cookie", value) }
		switch r.URL.Query().Get("step") {
		case "page":
			// The sign-in page: a new session (Session::setUp) and the
			// language (Common: Config::setCookie, one month).
			add("__Secure-phpMyAdmin_https=s1" + attributes)
			add("__Secure-pma_lang_https=en; expires=" + month + "; Max-Age=2592000" + attributes)
		case "signin":
			// The sign-in: session_regenerate_id (Session::secure) after the
			// session's start - the session cookie twice in one answer, the
			// last counts - then the user name (one month) and the password
			// (LoginCookieStore 0: a browser-session cookie).
			add("__Secure-phpMyAdmin_https=s2" + attributes)
			add("__Secure-phpMyAdmin_https=s3" + attributes)
			add("__Secure-pmaUser-1_https=u1; expires=" + month + "; Max-Age=2592000" + attributes)
			add("__Secure-pmaAuth-1_https=a1" + attributes)
			// A "__Host-" name (neither tool uses one today).
			add("__Host-tool_state=h1; path=/; secure; HttpOnly; SameSite=Strict")
			// Names of the panel's own cookies stay refused, with a prefix too.
			add("__Host-celikpanel_session=planted; path=/; secure")
			add("__Secure-CelikPanel_impersonator=planted; path=/; secure")
			add("celikpanel_session=planted; path=/")
		case "signout":
			// The tool's own deletions (Config::removeCookie: PHP sends
			// "deleted", a past expires and Max-Age=0), and a cookie deleted
			// and set again in the same answer, which ends kept.
			add("__Secure-pmaAuth-1_https=deleted; expires=" + past + "; Max-Age=0; path=/dbtool/phpmyadmin/; secure")
			add("__Host-tool_state=deleted; expires=" + past + "; Max-Age=0; path=/; secure")
			add("__Secure-phpMyAdmin_https=deleted; expires=" + past + "; Max-Age=0; path=/dbtool/phpmyadmin/; secure")
			add("__Secure-phpMyAdmin_https=s4" + attributes)
		}
		_, _ = w.Write([]byte("tool page"))
	}))
	t.Cleanup(server.Close)
	target, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	dbToolsUpstream = *target
}

// receivedCookies is the tool's received Cookie header as name -> value.
func receivedCookies(t *testing.T, header string) map[string]string {
	t.Helper()
	request := &http.Request{Header: http.Header{}}
	if header != "" {
		request.Header.Set("Cookie", header)
	}
	got := map[string]string{}
	for _, cookie := range request.Cookies() {
		if _, twice := got[cookie.Name]; twice {
			t.Fatalf("the tool received %s twice: %q", cookie.Name, header)
		}
		got[cookie.Name] = cookie.Value
	}
	return got
}

func TestDBToolsJarKeepsPrefixedToolCookies(t *testing.T) {
	f := newDoorFixture(t)
	var received []string
	prefixedTool(t, &received)
	tools := f.open(t, doorCustomerID, "phpmyadmin")
	cookies := []*http.Cookie{panelCookie(f.tokens[doorCustomerID]), tools}
	step := func(method, step string) map[string]string {
		t.Helper()
		headers := map[string]string{"Sec-Fetch-Site": "same-origin", "Sec-Fetch-Mode": "navigate", "Sec-Fetch-Dest": "document"}
		recorder := f.send(t, "/dbtool/phpmyadmin/index.php?route=/&step="+step, doorRequest{method: method, cookies: cookies, headers: headers})
		if recorder.Code != http.StatusOK {
			t.Fatalf("%s: %d %s", step, recorder.Code, recorder.Body.String())
		}
		// No cookie of the tool ever reaches the browser.
		if got := recorder.Header().Values("Set-Cookie"); len(got) != 0 {
			t.Fatalf("%s: a tool's Set-Cookie reached the browser: %q", step, got)
		}
		return receivedCookies(t, received[len(received)-1])
	}
	want := func(what string, got map[string]string, expected map[string]string) {
		t.Helper()
		if len(got) != len(expected) {
			t.Fatalf("%s: the tool received %v, want %v", what, got, expected)
		}
		for name, value := range expected {
			if got[name] != value {
				t.Fatalf("%s: the tool received %v, want %v", what, got, expected)
			}
		}
	}

	want("the first page", step(http.MethodGet, "page"), map[string]string{})
	// The sign-in POST carries the session the sign-in page started: without
	// it phpMyAdmin answers its empty sign-in form again (the lab's failure).
	want("the sign-in", step(http.MethodPost, "signin"), map[string]string{
		"__Secure-phpMyAdmin_https": "s1", "__Secure-pma_lang_https": "en",
	})
	want("after the sign-in", step(http.MethodGet, "next"), map[string]string{
		"__Secure-phpMyAdmin_https": "s3", "__Secure-pma_lang_https": "en",
		"__Secure-pmaUser-1_https": "u1", "__Secure-pmaAuth-1_https": "a1", "__Host-tool_state": "h1",
	})
	key := dbToolsJarKey{session: dbToolsHash(f.tokens[doorCustomerID]), tool: "phpmyadmin", account: doorCustomerID}
	if n := f.panel.dbTools.jars.count(key); n != 5 {
		t.Fatalf("the jar holds %d cookies, want 5", n)
	}
	step(http.MethodGet, "signout")
	want("after the tool's deletions", step(http.MethodGet, "next"), map[string]string{
		"__Secure-phpMyAdmin_https": "s4", "__Secure-pma_lang_https": "en", "__Secure-pmaUser-1_https": "u1",
	})
}

// Each prefix on its own, at the jar: kept, sent back, deleted by the tool.
func TestDBToolsJarKeepsEachPrefix(t *testing.T) {
	now := time.Now()
	for _, set := range []string{
		"__Secure-phpMyAdmin_https=v1; path=/dbtool/phpmyadmin/; secure; HttpOnly; SameSite=Strict",
		"__Host-phpMyAdmin_https=v1; path=/; secure; HttpOnly; SameSite=Strict",
	} {
		cookie := (&http.Response{Header: http.Header{"Set-Cookie": {set}}}).Cookies()
		name := cookie[0].Name
		t.Run(name, func(t *testing.T) {
			var jars dbToolsJars
			key := dbToolsJarKey{session: "s", tool: "phpmyadmin", account: 1}
			jars.store(key, cookie, "/dbtool/phpmyadmin/index.php", now)
			if got := jars.header(key, "/dbtool/phpmyadmin/index.php", now); got != name+"=v1" {
				t.Fatalf("the tool would receive %q", got)
			}
			deletion := (&http.Response{Header: http.Header{"Set-Cookie": {name + "=deleted; expires=Thu, 01 Jan 1970 00:00:01 GMT; Max-Age=0; path=" + cookie[0].Path + "; secure"}}}).Cookies()
			jars.store(key, deletion, "/dbtool/phpmyadmin/index.php", now)
			if got := jars.header(key, "/dbtool/phpmyadmin/index.php", now); got != "" {
				t.Fatalf("after the tool's deletion the tool would receive %q", got)
			}
		})
	}
}

// The name rule alone: prefixed names are kept, the panel's own names (with
// or without a prefix, any case) are not.
func TestDBToolsJarNameRule(t *testing.T) {
	for name, refused := range map[string]bool{
		"__Secure-phpMyAdmin_https": false,
		"__Secure-pma_lang_https":   false,
		"__Host-anything":           false,
		"__host-anything":           false,
		"phpMyAdmin_https":          false,
		"PPA_ID":                    false,
		"webdbLanguage":             false,
		"celikpanel_session":        true,
		"CelikPanel_Impersonator":   true,
		"__Host-celikpanel_session": true,
		"__Host-celikpanel_dbtool":  true,
		"__SECURE-celikpanel_x":     true,
	} {
		if got := panelReservedCookieName(name); got != refused {
			t.Errorf("panelReservedCookieName(%q) = %v, want %v", name, got, refused)
		}
	}
}
