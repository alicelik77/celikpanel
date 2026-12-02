package main

import (
	"bytes"
	"compress/gzip"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"mime"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// Slice C1 (1 December 2026), part 1: the idle setting holds against an open
// tool window. No tool request counts as use by itself; a navigation the
// person started and the door's own activity report do (dbtool_activity.go).
// Test values only.

// ageDoorSession puts the panel session's last use and every tools session's
// last use minutes back.
func ageDoorSession(t *testing.T, f *doorFixture, user, minutes int) {
	t.Helper()
	at := time.Now().Add(-time.Duration(minutes) * time.Minute)
	if _, err := f.panel.db.GetDB().Exec(`UPDATE sessions SET last_seen_at = ? WHERE token_hash = ?`, at.UTC().Format(time.RFC3339), tokenHash(f.tokens[user])); err != nil {
		t.Fatal(err)
	}
	f.panel.dbTools.mu.Lock()
	for _, kept := range f.panel.dbTools.sessions {
		kept.lastUse = at
	}
	f.panel.dbTools.mu.Unlock()
}

func doorLastSeen(t *testing.T, f *doorFixture, user int) time.Time {
	t.Helper()
	var raw string
	if err := f.panel.db.GetDB().QueryRow(`SELECT COALESCE(last_seen_at, '') FROM sessions WHERE token_hash = ?`, tokenHash(f.tokens[user])).Scan(&raw); err != nil {
		return time.Time{}
	}
	at, _ := time.Parse(time.RFC3339, raw)
	return at
}

func doorToolsLastUse(f *doorFixture, tools *http.Cookie) time.Time {
	f.panel.dbTools.mu.Lock()
	defer f.panel.dbTools.mu.Unlock()
	if kept := f.panel.dbTools.sessions[dbToolsHash(tools.Value)]; kept != nil {
		return kept.lastUse
	}
	return time.Time{}
}

var activityReport = map[string]string{"Sec-Fetch-Site": "same-origin", "Sec-Fetch-Mode": "cors", "Sec-Fetch-Dest": "empty"}

// The rule, as a table over method x Sec-Fetch-Mode x Sec-Fetch-User x
// Sec-Fetch-Dest: only a navigation with the user mark moves the panel
// session's last use and the tools session's; a tool's XHR or fetch of any
// method, GET, HEAD and a navigation without the mark never do.
func TestDBToolsUseIsOnlyThePersonsNavigation(t *testing.T) {
	f := newDoorFixture(t)
	tools := f.open(t, doorCustomerID, "phpmyadmin")
	signedIn := []*http.Cookie{panelCookie(f.tokens[doorCustomerID]), tools}
	for _, method := range []string{http.MethodGet, http.MethodHead, http.MethodPost, http.MethodPut, http.MethodDelete} {
		for _, mode := range []string{"", "cors", "no-cors", "same-origin", "navigate"} {
			for _, user := range []string{"", "?1", "?0"} {
				for _, dest := range []string{"", "empty", "document", "frame", "iframe", "script"} {
					headers := map[string]string{"Sec-Fetch-Site": "same-origin"}
					if mode != "" {
						headers["Sec-Fetch-Mode"] = mode
					}
					if user != "" {
						headers["Sec-Fetch-User"] = user
					}
					if dest != "" {
						headers["Sec-Fetch-Dest"] = dest
					}
					ageDoorSession(t, f, doorCustomerID, 30)
					before, beforeTools := doorLastSeen(t, f, doorCustomerID), doorToolsLastUse(f, tools)
					recorder := f.send(t, "/dbtool/phpmyadmin/index.php?route=/navigation&ajax_request=1", doorRequest{method: method, cookies: signedIn, headers: headers})
					if recorder.Code != http.StatusOK {
						t.Fatalf("%s %v: %d %s", method, headers, recorder.Code, recorder.Body.String())
					}
					moved := doorLastSeen(t, f, doorCustomerID).After(before)
					movedTools := doorToolsLastUse(f, tools).After(beforeTools)
					want := mode == "navigate" && user == "?1"
					if moved != want || movedTools != want {
						t.Fatalf("%s %v: panel moved %v, tools moved %v, want %v", method, headers, moved, movedTools, want)
					}
				}
			}
		}
	}
}

// The door's activity report: 204, no body, never the tool; it moves both
// clocks. Refused - and nothing moved, nothing reaches the tool - from
// another site, from another origin of the same site, without fetch
// metadata, without the tools cookie, with a planted tools cookie, from
// another address, after the panel session went idle, for a team member,
// without a licence, for a tool being removed and past its own rate.
func TestDBToolsActivityReportIsTheOnlyOtherUse(t *testing.T) {
	f := newDoorFixture(t)
	tools := f.open(t, doorCustomerID, "phpmyadmin")
	signedIn := []*http.Cookie{panelCookie(f.tokens[doorCustomerID]), tools}
	ageDoorSession(t, f, doorCustomerID, 30)
	before, beforeTools := doorLastSeen(t, f, doorCustomerID), doorToolsLastUse(f, tools)
	recorder := f.send(t, dbToolsActivityPath, doorRequest{method: http.MethodPost, cookies: signedIn, headers: activityReport})
	if recorder.Code != http.StatusNoContent || recorder.Body.Len() != 0 || f.reached != 0 {
		t.Fatalf("report: %d %q, tool reached %d", recorder.Code, recorder.Body.String(), f.reached)
	}
	if !doorLastSeen(t, f, doorCustomerID).After(before) || !doorToolsLastUse(f, tools).After(beforeTools) {
		t.Fatal("the report did not count as use")
	}
	if recorder.Header().Get("Cache-Control") != "no-store" || len(recorder.Header().Values("Set-Cookie")) != 0 {
		t.Fatalf("report headers: %v", recorder.Header())
	}
	for _, method := range []string{http.MethodGet, http.MethodHead, http.MethodPut} {
		if recorder := f.send(t, dbToolsActivityPath, doorRequest{method: method, cookies: signedIn, headers: activityReport}); recorder.Code != http.StatusMethodNotAllowed {
			t.Fatalf("%s report: %d", method, recorder.Code)
		}
	}

	type refusal struct {
		name    string
		request func(t *testing.T, f *doorFixture, tools *http.Cookie) doorRequest
	}
	report := func(f *doorFixture, tools *http.Cookie, headers map[string]string) doorRequest {
		return doorRequest{method: http.MethodPost, cookies: []*http.Cookie{panelCookie(f.tokens[doorCustomerID]), tools}, headers: headers}
	}
	for _, c := range []refusal{
		{"cross-site", func(t *testing.T, f *doorFixture, tools *http.Cookie) doorRequest {
			return report(f, tools, map[string]string{"Sec-Fetch-Site": "cross-site", "Sec-Fetch-Mode": "cors", "Sec-Fetch-Dest": "empty"})
		}},
		{"same-site", func(t *testing.T, f *doorFixture, tools *http.Cookie) doorRequest {
			return report(f, tools, map[string]string{"Sec-Fetch-Site": "same-site", "Sec-Fetch-Mode": "cors", "Sec-Fetch-Dest": "empty"})
		}},
		{"same-site navigation", func(t *testing.T, f *doorFixture, tools *http.Cookie) doorRequest {
			return report(f, tools, map[string]string{"Sec-Fetch-Site": "same-site", "Sec-Fetch-Mode": "navigate", "Sec-Fetch-User": "?1", "Sec-Fetch-Dest": "document"})
		}},
		{"no fetch metadata", func(t *testing.T, f *doorFixture, tools *http.Cookie) doorRequest {
			return report(f, tools, nil)
		}},
		{"the panel's cookie without the tools cookie", func(t *testing.T, f *doorFixture, tools *http.Cookie) doorRequest {
			return doorRequest{method: http.MethodPost, cookies: []*http.Cookie{panelCookie(f.tokens[doorCustomerID])}, headers: activityReport}
		}},
		{"a planted tools cookie of another sign-in", func(t *testing.T, f *doorFixture, tools *http.Cookie) doorRequest {
			other := f.open(t, doorAdminID, "phpmyadmin")
			return report(f, other, activityReport)
		}},
		{"a made-up tools cookie", func(t *testing.T, f *doorFixture, tools *http.Cookie) doorRequest {
			// The real value's first character is random (the process name), so
			// the made-up one replaces it with a character it certainly is not.
			first := "x"
			if tools.Value[0] == 'x' {
				first = "y"
			}
			return report(f, &http.Cookie{Name: dbToolsCookieName, Value: first + tools.Value[1:]}, activityReport)
		}},
		{"another client address", func(t *testing.T, f *doorFixture, tools *http.Cookie) doorRequest {
			request := report(f, tools, activityReport)
			request.remote = "198.51.100.7:5000"
			return request
		}},
		{"the panel session went idle", func(t *testing.T, f *doorFixture, tools *http.Cookie) doorRequest {
			if _, err := f.panel.db.GetDB().Exec(`UPDATE sessions SET last_seen_at = ? WHERE token_hash = ?`,
				time.Now().Add(-61*time.Minute).UTC().Format(time.RFC3339), tokenHash(f.tokens[doorCustomerID])); err != nil {
				t.Fatal(err)
			}
			return report(f, tools, activityReport)
		}},
		{"no licence", func(t *testing.T, f *doorFixture, tools *http.Cookie) doorRequest {
			f.panel.license = testPanelLicense(t, "expired")
			return report(f, tools, activityReport)
		}},
		{"a team member", func(t *testing.T, f *doorFixture, tools *http.Cookie) doorRequest {
			// A tools record a team member could never get a pass for.
			value, err := f.panel.dbTools.openSession(dbToolSession{
				panelSessionHash: dbToolsHash(f.tokens[doorMemberID]), userID: doorMemberID, tool: "phpmyadmin",
				host: doorHost, client: dbToolsClientKey(doorClient),
			}, time.Now().Add(-30*time.Minute))
			if err != nil {
				t.Fatal(err)
			}
			ageDoorSession(t, f, doorMemberID, 30)
			return doorRequest{method: http.MethodPost, cookies: []*http.Cookie{panelCookie(f.tokens[doorMemberID]), {Name: dbToolsCookieName, Value: value}}, headers: activityReport}
		}},
		{"the tool no longer installed", func(t *testing.T, f *doorFixture, tools *http.Cookie) doorRequest {
			f.installed = []string{"phppgadmin"}
			f.panel.dbTools.installed.at = time.Now().Add(-time.Hour)
			return report(f, tools, activityReport)
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := newDoorFixture(t)
			tools := f.open(t, doorCustomerID, "phpmyadmin")
			ageDoorSession(t, f, doorCustomerID, 30)
			request := c.request(t, f, tools)
			type clock struct{ panel, tools time.Time }
			read := func() map[string]clock {
				out := map[string]clock{}
				for id, token := range f.tokens {
					var raw string
					_ = f.panel.db.GetDB().QueryRow(`SELECT COALESCE(last_seen_at, '') FROM sessions WHERE token_hash = ?`, tokenHash(token)).Scan(&raw)
					at, _ := time.Parse(time.RFC3339, raw)
					out[strconv.Itoa(id)] = clock{panel: at}
				}
				f.panel.dbTools.mu.Lock()
				for key, kept := range f.panel.dbTools.sessions {
					out[key] = clock{tools: kept.lastUse}
				}
				f.panel.dbTools.mu.Unlock()
				return out
			}
			beforeAll := read()
			recorder := f.send(t, dbToolsActivityPath, request)
			if recorder.Code == http.StatusNoContent || recorder.Code < 400 || f.reached != 0 {
				t.Fatalf("%s: %d, tool reached %d", c.name, recorder.Code, f.reached)
			}
			for key, after := range read() {
				if was, ok := beforeAll[key]; ok && (after.panel.After(was.panel) || after.tools.After(was.tools)) {
					t.Fatalf("%s: a refused report moved a clock (%s)", c.name, key[:min(len(key), 8)])
				}
			}
		})
	}

	// Its own rate per tools session: the eleventh in a minute is refused.
	g := newDoorFixture(t)
	gTools := g.open(t, doorCustomerID, "phpmyadmin")
	for i := 0; i < 10; i++ {
		if recorder := g.send(t, dbToolsActivityPath, doorRequest{method: http.MethodPost, cookies: []*http.Cookie{panelCookie(g.tokens[doorCustomerID]), gTools}, headers: activityReport}); recorder.Code != http.StatusNoContent {
			t.Fatalf("report %d: %d", i, recorder.Code)
		}
	}
	ageDoorSession(t, g, doorCustomerID, 30)
	beforeRate := doorToolsLastUse(g, gTools)
	if recorder := g.send(t, dbToolsActivityPath, doorRequest{method: http.MethodPost, cookies: []*http.Cookie{panelCookie(g.tokens[doorCustomerID]), gTools}, headers: activityReport}); recorder.Code != http.StatusTooManyRequests ||
		!doorToolsLastUse(g, gTools).Equal(beforeRate) {
		t.Fatalf("eleventh report in a minute: %d", recorder.Code)
	}
}

// A refused report spends nobody's limit (fix round 1 after the first review,
// point 3): ten reports with the person's tools cookie from another address
// or with another sign-in's panel cookie are refused, and the person's own
// next report still answers 204.
func TestDBToolsRefusedReportsSpendNobodysLimit(t *testing.T) {
	f := newDoorFixture(t)
	tools := f.open(t, doorCustomerID, "phpmyadmin")
	for i := 0; i < 10; i++ {
		foreign := doorRequest{method: http.MethodPost, cookies: []*http.Cookie{panelCookie(f.tokens[doorCustomerID]), tools}, headers: activityReport, remote: "198.51.100.7:5000"}
		if i%2 == 1 {
			foreign = doorRequest{method: http.MethodPost, cookies: []*http.Cookie{panelCookie(f.tokens[doorAdminID]), tools}, headers: activityReport}
		}
		if recorder := f.send(t, dbToolsActivityPath, foreign); recorder.Code != http.StatusForbidden {
			t.Fatalf("foreign report %d: %d", i, recorder.Code)
		}
	}
	if recorder := f.send(t, dbToolsActivityPath, doorRequest{method: http.MethodPost, cookies: []*http.Cookie{panelCookie(f.tokens[doorCustomerID]), tools}, headers: activityReport}); recorder.Code != http.StatusNoContent {
		t.Fatalf("the person's own report after ten foreign ones: %d", recorder.Code)
	}
}

// The script: the door's constant file with the door's headers, the same for
// everybody (it reads no cookie: it never tells whether a tools session
// exists), only under the panel's host name and never to another site.
func TestDBToolsActivityScriptIsTheDoorsConstantFile(t *testing.T) {
	f := newDoorFixture(t)
	tools := f.open(t, doorCustomerID, "phpmyadmin")
	if len(dbToolsActivityScript) == 0 || !bytes.Contains(dbToolsActivityScript, []byte("'/.celikpanel/activity'")) {
		t.Fatal("the embedded script is not the activity script")
	}
	var answers []*httptest.ResponseRecorder
	for _, cookies := range [][]*http.Cookie{nil, {panelCookie(f.tokens[doorCustomerID]), tools}, {{Name: dbToolsCookieName, Value: "unknown"}}} {
		recorder := f.send(t, dbToolsActivityScriptPath, doorRequest{cookies: cookies, headers: map[string]string{"Sec-Fetch-Site": "same-origin", "Sec-Fetch-Dest": "script", "Sec-Fetch-Mode": "no-cors"}})
		if recorder.Code != http.StatusOK || !bytes.Equal(recorder.Body.Bytes(), dbToolsActivityScript) {
			t.Fatalf("script: %d", recorder.Code)
		}
		answers = append(answers, recorder)
	}
	for _, recorder := range answers[1:] {
		if !equalHeaders(recorder.Header(), answers[0].Header()) {
			t.Fatalf("the script's answer depends on the cookies: %v vs %v", recorder.Header(), answers[0].Header())
		}
	}
	h := answers[0].Header()
	if h.Get("Content-Type") != "text/javascript; charset=utf-8" || h.Get("X-Content-Type-Options") != "nosniff" || h.Get("Cache-Control") != "no-store" ||
		h.Get("Content-Length") != strconv.Itoa(len(dbToolsActivityScript)) || len(h.Values("Set-Cookie")) != 0 || h.Get("Strict-Transport-Security") == "" {
		t.Fatalf("script headers: %v", h)
	}
	if f.reached != 0 {
		t.Fatal("the script went to the tool")
	}
	if recorder := f.send(t, dbToolsActivityScriptPath, doorRequest{method: http.MethodHead}); recorder.Code != http.StatusOK || recorder.Body.Len() != 0 {
		t.Fatalf("HEAD: %d %d", recorder.Code, recorder.Body.Len())
	}
	if recorder := f.send(t, dbToolsActivityScriptPath, doorRequest{host: "evil.example:1924"}); recorder.Code != http.StatusMisdirectedRequest {
		t.Fatalf("another host name: %d", recorder.Code)
	}
	if recorder := f.send(t, dbToolsActivityScriptPath, doorRequest{headers: map[string]string{"Sec-Fetch-Site": "cross-site"}}); recorder.Code != http.StatusForbidden {
		t.Fatalf("cross-site: %d", recorder.Code)
	}
	if recorder := f.send(t, dbToolsActivityScriptPath, doorRequest{method: http.MethodPost}); recorder.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST: %d", recorder.Code)
	}
}

func equalHeaders(a, b http.Header) bool {
	if len(a) != len(b) {
		return false
	}
	for name, values := range a {
		if strings.Join(values, "\n") != strings.Join(b[name], "\n") {
			return false
		}
	}
	return true
}

// The panel's own port has no such path: the script is never served there
// and the report path is the application's public page, which reads no
// session.
func TestDBToolsActivityPathsAreNotThePanels(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "index.html"), []byte("<!doctype html><title>panel</title>"), 0o644); err != nil {
		t.Fatal(err)
	}
	handler := frontendHandler(root)
	for _, method := range []string{http.MethodGet, http.MethodPost} {
		for _, path := range []string{dbToolsActivityScriptPath, dbToolsActivityPath} {
			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, httptest.NewRequest(method, path, nil))
			if bytes.Contains(recorder.Body.Bytes(), dbToolsActivityScript) || strings.Contains(recorder.Body.String(), "addEventListener") {
				t.Fatalf("%s %s on the panel's port served the door's script", method, path)
			}
		}
	}
	request := httptest.NewRequest(http.MethodPost, dbToolsActivityPath, nil)
	if !isPublicPath(request) {
		t.Fatal("the report path reads a session on the panel's port")
	}
}

// doorToolServer swaps the tools' local server for one that answers with
// answer; it must run before the door's first proxied request.
func doorToolServer(t *testing.T, f *doorFixture, answer func(w http.ResponseWriter, r *http.Request)) {
	t.Helper()
	tool := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.inward, f.reached = r.Header.Clone(), f.reached+1
		answer(w, r)
	}))
	t.Cleanup(tool.Close)
	target, _ := url.Parse(tool.URL)
	dbToolsUpstream = *target
}

var documentRequest = map[string]string{"Sec-Fetch-Site": "same-origin", "Sec-Fetch-Mode": "navigate", "Sec-Fetch-Dest": "document", "Accept-Encoding": "gzip, deflate, br"}

// The tag goes into a tool's document once, before its </head>, with the
// right Content-Length (none when the tool sent none) and without the tool's
// ETag, Last-Modified and Accept-Ranges; every other answer passes byte for
// byte: 304, HEAD, compressed, a head that ends beyond the first part the
// door reads, JSON, an HTML fragment without </head>, a document fetched by
// a script, an error status.
func TestDBToolsDoorAddsItsTagOnlyToToolDocuments(t *testing.T) {
	page := "<!doctype html><html><head><title>t</title><script>var s = '</head>';</script></head><body>x</body></html>"
	beyond := "<html><head><title>" + strings.Repeat("y", dbToolsInjectPrefix) + "</title></head><body></body></html>"
	var compressed bytes.Buffer
	zw := gzip.NewWriter(&compressed)
	_, _ = zw.Write([]byte(page))
	_ = zw.Close()
	type answer struct {
		status   int
		ctype    string
		encoding string
		body     []byte
		chunked  bool
	}
	current := answer{}
	f := newDoorFixture(t)
	doorToolServer(t, f, func(w http.ResponseWriter, r *http.Request) {
		if current.ctype != "" {
			w.Header().Set("Content-Type", current.ctype)
		}
		if current.encoding != "" {
			w.Header().Set("Content-Encoding", current.encoding)
		}
		if !current.chunked {
			w.Header().Set("Content-Length", strconv.Itoa(len(current.body)))
		}
		w.Header().Set("ETag", `"tool-etag"`)
		w.Header().Set("Last-Modified", "Tue, 01 Dec 2026 10:00:00 GMT")
		w.Header().Set("Accept-Ranges", "bytes")
		w.WriteHeader(current.status)
		if current.chunked {
			// No length known to the door: the answer is sent chunked.
			w.(http.Flusher).Flush()
		}
		if r.Method != http.MethodHead && current.status != http.StatusNotModified {
			_, _ = w.Write(current.body)
		}
	})
	tools := f.open(t, doorCustomerID, "phpmyadmin")
	signedIn := []*http.Cookie{panelCookie(f.tokens[doorCustomerID]), tools}
	get := func(method string, headers map[string]string) *httptest.ResponseRecorder {
		return f.send(t, "/dbtool/phpmyadmin/index.php", doorRequest{method: method, cookies: signedIn, headers: headers})
	}

	// Injected: exactly one tag, before the real </head> (not the one in the
	// script), Content-Length corrected; chunked too (no length then).
	for _, chunked := range []bool{false, true} {
		current = answer{status: 200, ctype: "text/html; charset=utf-8", body: []byte(page), chunked: chunked}
		recorder := get(http.MethodGet, documentRequest)
		want := strings.Replace(page, "</script></head>", "</script>"+dbToolsActivityTag+"</head>", 1)
		if recorder.Code != 200 || recorder.Body.String() != want || strings.Count(recorder.Body.String(), dbToolsActivityTag) != 1 {
			t.Fatalf("document (chunked %v): %d %q", chunked, recorder.Code, recorder.Body.String())
		}
		wantLength := strconv.Itoa(len(want))
		if chunked {
			wantLength = ""
		}
		if got := recorder.Header().Get("Content-Length"); got != wantLength {
			t.Fatalf("Content-Length %q, want %q (chunked %v)", got, wantLength, chunked)
		}
		for _, name := range []string{"ETag", "Last-Modified", "Accept-Ranges"} {
			if recorder.Header().Get(name) != "" {
				t.Fatalf("a rewritten document keeps the tool's %s", name)
			}
		}
	}
	for _, dest := range []string{"frame", "iframe"} {
		current = answer{status: 200, ctype: "text/html", body: []byte(page)}
		if recorder := get(http.MethodGet, map[string]string{"Sec-Fetch-Site": "same-origin", "Sec-Fetch-Mode": "navigate", "Sec-Fetch-Dest": dest}); !strings.Contains(recorder.Body.String(), dbToolsActivityTag) {
			t.Fatalf("%s document without the tag", dest)
		}
	}
	// A form sent as a navigation (phpPgAdmin's SQL page answers into its
	// frame) gets the tag in the document it answers.
	current = answer{status: 200, ctype: "text/html", body: []byte(page)}
	if recorder := get(http.MethodPost, map[string]string{"Sec-Fetch-Site": "same-origin", "Sec-Fetch-Mode": "navigate", "Sec-Fetch-User": "?1", "Sec-Fetch-Dest": "frame"}); strings.Count(recorder.Body.String(), dbToolsActivityTag) != 1 {
		t.Fatalf("a POSTed frame document: %q", recorder.Body.String())
	}

	// Byte for byte.
	for _, c := range []struct {
		name    string
		method  string
		answer  answer
		headers map[string]string
	}{
		{"304", http.MethodGet, answer{status: 304, ctype: "text/html"}, documentRequest},
		{"HEAD", http.MethodHead, answer{status: 200, ctype: "text/html", body: []byte(page)}, documentRequest},
		{"compressed", http.MethodGet, answer{status: 200, ctype: "text/html", encoding: "gzip", body: compressed.Bytes()}, documentRequest},
		{"head ends beyond the first part", http.MethodGet, answer{status: 200, ctype: "text/html", body: []byte(beyond)}, documentRequest},
		{"head ends beyond the first part, chunked", http.MethodGet, answer{status: 200, ctype: "text/html", body: []byte(beyond), chunked: true}, documentRequest},
		{"JSON", http.MethodGet, answer{status: 200, ctype: "application/json", body: []byte(`{"message":"<html><head></head></html>"}`)}, documentRequest},
		{"fragment", http.MethodGet, answer{status: 200, ctype: "text/html", body: []byte(`<div class="result">rows</div>`)}, documentRequest},
		{"a document fetched by a script", http.MethodGet, answer{status: 200, ctype: "text/html", body: []byte(page)},
			map[string]string{"Sec-Fetch-Site": "same-origin", "Sec-Fetch-Mode": "cors", "Sec-Fetch-Dest": "empty"}},
		{"no fetch metadata", http.MethodGet, answer{status: 200, ctype: "text/html", body: []byte(page)}, nil},
		{"an error page", http.MethodGet, answer{status: 500, ctype: "text/html", body: []byte(page)}, documentRequest},
		{"a POST fetched by a script", http.MethodPost, answer{status: 200, ctype: "text/html", body: []byte(page)},
			map[string]string{"Sec-Fetch-Site": "same-origin", "Sec-Fetch-Mode": "cors", "Sec-Fetch-Dest": "empty"}},
	} {
		current = c.answer
		recorder := get(c.method, c.headers)
		wantBody := c.answer.body
		if c.method == http.MethodHead || c.answer.status == 304 {
			wantBody = nil
		}
		if recorder.Code != c.answer.status || !bytes.Equal(recorder.Body.Bytes(), wantBody) {
			t.Fatalf("%s: %d, body changed (%d bytes, want %d)", c.name, recorder.Code, recorder.Body.Len(), len(wantBody))
		}
		if !c.answer.chunked && c.answer.status == 200 && c.method != http.MethodHead && recorder.Header().Get("Content-Length") != strconv.Itoa(len(c.answer.body)) {
			t.Fatalf("%s: Content-Length %q", c.name, recorder.Header().Get("Content-Length"))
		}
		if c.answer.encoding != "" && recorder.Header().Get("Content-Encoding") != c.answer.encoding {
			t.Fatalf("%s: Content-Encoding %q", c.name, recorder.Header().Get("Content-Encoding"))
		}
		if recorder.Header().Get("ETag") != `"tool-etag"` || recorder.Header().Get("Accept-Ranges") != "bytes" {
			t.Fatalf("%s: the tool's ETag or Accept-Ranges changed", c.name)
		}
	}
}

// Accept-Encoding: documents, frames and iframes are asked for unencoded
// (identity, so Go's transport does not ask for gzip itself); every other
// request keeps the browser's own.
func TestDBToolsAsksOnlyDocumentsUnencoded(t *testing.T) {
	f := newDoorFixture(t)
	doorToolServer(t, f, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) })
	tools := f.open(t, doorCustomerID, "phpmyadmin")
	signedIn := []*http.Cookie{panelCookie(f.tokens[doorCustomerID]), tools}
	for dest, want := range map[string]string{
		"document": "identity", "frame": "identity", "iframe": "identity",
		"empty": "gzip, br", "script": "gzip, br", "style": "gzip, br", "image": "gzip, br", "": "gzip, br",
	} {
		headers := map[string]string{"Sec-Fetch-Site": "same-origin", "Accept-Encoding": "gzip, br"}
		if dest != "" {
			headers["Sec-Fetch-Dest"] = dest
		}
		f.send(t, "/dbtool/phpmyadmin/x.js", doorRequest{cookies: signedIn, headers: headers})
		if got := f.inward.Get("Accept-Encoding"); got != want {
			t.Fatalf("Sec-Fetch-Dest %q: the tool received Accept-Encoding %q, want %q", dest, got, want)
		}
	}
}

// Where the tag goes: the first </head> end tag outside scripts, styles,
// comments and attribute values; nowhere when that is not certain.
func TestDBToolsHeadEndFollowsTheTokenizer(t *testing.T) {
	// "|" marks where the tag goes; no "|": nowhere.
	for _, want := range []string{
		"<html><head><title>a</title>|</head><body></body></html>",
		"<HTML><HEAD>|</HEAD>",
		"<head><script>x='</head>'</script>|</head>",
		"<head><script type=\"text/javascript\">a</SCRIPT >|</head>",
		"<head><script src=\"/a.js\"/>x='</head>'</script>|</head>",
		"<head><!-- </head> -->|</head>",
		"<head><meta content=\"</head>\">|</head>",
		"<head><meta content='</head>'>|</head>",
		"<head><title></head></title>|</head>",
		"<head><style>p::after{content:'</head>'}</style>|</head>",
		"<!doctype html><?xml x?><head>|</head >",
		"<head><scripts>|</head>",
		"<head></headline>|</head>",
		"<div>no head</div>",
		"<head><script>never closed </head>",
		"<head><script><!--<script></script></head>--></script></head>",
		"<head><plaintext></head>",
		"<head><!-- open </head>",
		"<head><meta content=\"open></head>",
		// Fix round 1 after the first review, point 1: where the standard's
		// tokenizer differs from a plain search.
		"<head><!-->|</head>",                                  // an abrupt empty comment
		"<head><!--->|</head>",                                 // the same with one dash
		"<head><!-- a --!> |</head> -->",                       // "--!>" ends a comment
		"<head><!-- a --!-> </head> -->|</head>",               // "--!->" does not
		"<head><meta name=a\"b content=x>|</head>",             // a quote inside an unquoted value
		"<head><meta x\"y=1>|</head>",                          // a quote inside an attribute's name
		"<head><meta content = 'x>y' >|</head>",                // spaces around "="
		"<head></p title=\"</head>\">|</head>",                 // an end tag's quoted attribute
		"<head></ x>|</head>",                                  // a bogus comment "</ x>"
		"<head></>|</head>",                                    // "</>" is nothing
		"<head><script>// <!--\nx();\n// --></script>|</head>", // phpPgAdmin's script
		"<head><script><!-- x </script>|</head>",               // "</script" ends an escaped script
		"<head><script><!-- x --> </head></script>|</head>",    // "-->" back to script data
		"<head><script><!--></head></script>|</head>",          // "<!-->" in a script
		"<head><script><!-- <b> </script>|</head>",             // a tag that is not script in it
		"<head><script><!-- <script> </script></head>",         // double-escaped: given up
		"<head><svg><style></style></svg></head>",              // foreign content: given up
		"<head><math></math></head>",
		// Second fix round, point 5 (a): select, frameset, template before the
		// head's end: given up.
		"<html><head><select><style><script>var a=\"</style></head>\";</script>",
		"<head><select></select></head>",
		"<head><SELECT name=x></head>",
		"<head><frameset></frameset></head>",
		"<head><template><style></style></template></head>",
		"<head><Template></head>",
		"<head><selected>|</head>", // not select
		"<head><templates>|</head>",
		"<head></select>|</head>", // an end tag alone gives nothing up
		"<head><title>a</title2></title>|</head>",
		"<head><TITLE>a</TiTlE>|</head>",
		"<head><noscript></head></noscript>|</head>",
		"<head>x</head", // cut after the name: not known to end the head
		"<head>x|</HEAD/>",
	} {
		doc := strings.Replace(want, "|", "", 1)
		at := dbToolsHeadEnd([]byte(doc))
		got := doc
		if at >= 0 {
			got = doc[:at] + "|" + doc[at:]
		}
		if got != want {
			t.Errorf("%q: got %q", doc, got)
		}
	}
}

// The tag is a constant: declared as one in the source, and the same bytes
// whatever the request (its path, host, headers).
func TestDBToolsActivityTagIsAConstant(t *testing.T) {
	file, err := parser.ParseFile(token.NewFileSet(), "dbtool_activity.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	constant := false
	ast.Inspect(file, func(node ast.Node) bool {
		if spec, ok := node.(*ast.GenDecl); ok && spec.Tok == token.CONST {
			for _, s := range spec.Specs {
				value := s.(*ast.ValueSpec)
				for i, name := range value.Names {
					if name.Name == "dbToolsActivityTag" {
						_, literal := value.Values[i].(*ast.BasicLit)
						constant = literal
					}
				}
			}
		}
		return true
	})
	if !constant || dbToolsActivityTag != `<script src="/.celikpanel/activity.js" defer></script>` {
		t.Fatal("the activity tag is not a constant literal")
	}
	for _, target := range []string{"https://a.example.test:1924/dbtool/phpmyadmin/?x=%3Cscript%3E", "https://b.example.test:1924/dbtool/phppgadmin/browser.php"} {
		request := httptest.NewRequest(http.MethodGet, target, nil)
		request.Header.Set("Sec-Fetch-Dest", "document")
		request.Header.Set("User-Agent", "<script>alert(1)</script>")
		resp := &http.Response{StatusCode: 200, Request: request, Header: http.Header{"Content-Type": {"text/html"}}, ContentLength: -1,
			Body: io.NopCloser(strings.NewReader("<head></head>"))}
		if err := dbToolsInjectActivityTag(resp, &dbToolsRewrites{}); err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(resp.Body)
		if string(body) != "<head>"+dbToolsActivityTag+"</head>" {
			t.Fatalf("%s: %q", target, body)
		}
	}
}

// Every policy a tool's document carries lets a same-origin script file run
// and its fetch go out: phpMyAdmin's own (5.2.1 and 5.2.2 build it the same
// way, libraries/classes/Header.php getCspHeaders, with an empty CSPAllow and
// no captcha), the door's (dbToolsContentSecurityPolicy; phpPgAdmin 7.14.7
// sends none of its own), nosniff (the script's Content-Type is JavaScript),
// CORP same-origin (the script is same-origin).
func TestDBToolsPoliciesLetTheSameOriginScriptRun(t *testing.T) {
	phpMyAdmin := "default-src 'self' ;script-src 'self' 'unsafe-inline' 'unsafe-eval' ;style-src 'self' 'unsafe-inline' ;img-src 'self' data:  *.tile.openstreetmap.org;object-src 'none';"
	for name, policy := range map[string]string{"phpMyAdmin 5.2.1/5.2.2": phpMyAdmin, "the door": dbToolsContentSecurityPolicy} {
		for _, directive := range [][]string{{"script-src-elem", "script-src", "default-src"}, {"connect-src", "default-src"}} {
			sources, found := cspSources(policy, directive)
			if !found {
				continue // no directive: nothing restricts it
			}
			if !cspHasSource(sources, "'self'") && !cspHasSource(sources, "*") || cspHasSource(sources, "'none'") {
				t.Fatalf("%s: %s does not let a same-origin file through: %q", name, directive[0], sources)
			}
		}
	}
	// nosniff: a script is run only with a JavaScript MIME type.
	f := newDoorFixture(t)
	recorder := f.send(t, dbToolsActivityScriptPath, doorRequest{})
	if mediaType, _, err := mime.ParseMediaType(recorder.Header().Get("Content-Type")); err != nil || mediaType != "text/javascript" {
		t.Fatalf("script Content-Type %q", recorder.Header().Get("Content-Type"))
	}
	if got := recorder.Header().Get("Cross-Origin-Resource-Policy"); got != "" && got != "same-origin" && got != "same-site" {
		t.Fatalf("script CORP %q", got)
	}
}

// cspSources returns the sources of the first directive of names (in order of
// fallback) that the policy has.
func cspSources(policy string, names []string) ([]string, bool) {
	directives := map[string][]string{}
	for _, part := range strings.Split(policy, ";") {
		fields := strings.Fields(part)
		if len(fields) == 0 {
			continue
		}
		name := strings.ToLower(fields[0])
		if _, seen := directives[name]; !seen {
			directives[name] = fields[1:]
		}
	}
	for _, name := range names {
		if sources, ok := directives[name]; ok {
			return sources, true
		}
	}
	return nil, false
}

func cspHasSource(values []string, want string) bool {
	for _, value := range values {
		if strings.EqualFold(value, want) {
			return true
		}
	}
	return false
}
