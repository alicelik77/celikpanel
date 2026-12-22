package support

import (
	"context"
	"html"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
	"time"
)

// The program inside a site: /support/ and /tr/destek/ and nothing else.

func inSite(c *Config) { c.BaseEN, c.BaseTR = "/support", "/tr/destek" }

func TestAnswersOnlyUnderItsAddresses(t *testing.T) {
	r := newRig(t, inSite)
	for _, p := range []string{"/", "/tr/", "/tr", "/status", "/tr/status", "/privacy", "/desk", "/desk/signin", "/health", "/robots.txt", "/report", "/ticket",
		"/assets/support.css", "/support", "/tr/destek", "/supportx/", "/tr/destekx", "//support/", "/x/support/", "/tr/support/", "/SUPPORT/"} {
		for _, method := range []string{"GET", "POST"} {
			rec := r.do(method, "/", nil, func(q *http.Request) { q.URL.Path = p })
			if rec.Code != 404 || rec.Body.String() != "not found\n" || len(rec.Header().Values("Set-Cookie")) > 0 {
				t.Errorf("%s %s: %d %q", method, p, rec.Code, rec.Body)
			}
		}
	}
	// What both languages share stands only under the English address.
	for _, p := range []string{"/tr/destek/desk", "/tr/destek/report", "/tr/destek/ticket", "/tr/destek/health", "/tr/destek/assets/support.css",
		"/tr/destek/privacy", "/support/gizlilik", "/support/robots.txt", "/support/../desk", "/support/nothing"} {
		if rec := r.get(p); rec.Code != 404 {
			t.Errorf("%s: %d", p, rec.Code)
		}
	}
	want(t, r.get("/tr/destek/nothing").Body.String(), `lang="tr"`)
	if rec := r.get("/support/health"); rec.Code != 200 || rec.Body.String() != "ok\n" {
		t.Fatal(rec.Code)
	}
}

func TestEveryLinkStaysUnderItsAddresses(t *testing.T) {
	r := newRig(t, inSite)
	send := func(f fields, ticket bool, accept string) *httptest.ResponseRecorder {
		if ticket {
			rec := r.do("POST", "/support/ticket", nil)
			m := regexp.MustCompile(`"nonce":"([^"]+)".*"ticket":"([^"]+)"`).FindStringSubmatch(rec.Body.String())
			if m == nil {
				t.Fatal(rec.Body)
			}
			f["ticket"], f["work"] = m[2], solveWork(m[1], r.cfg.WorkParts, r.cfg.WorkBits)
		}
		kind, body := multipartBody(f, testPNG(6, 6))
		return r.do("POST", "/support/report", body, header("Content-Type", kind), header("Accept", accept))
	}
	links := map[string]string{}
	keys := map[string]string{}
	for lang, start := range map[string]string{"en": "/support/status#", "tr": "/tr/destek/status#"} {
		a := expect(t, send(good("lang", lang, "what", "in "+lang), true, "application/json"), 200, "received", "", "")
		if !strings.HasPrefix(a.Link, start) || !statusKeyPattern.MatchString(a.Link[len(start):]) {
			t.Fatalf("link %s", a.Link)
		}
		links[lang], keys[lang] = a.Number, a.Link[len(start):]
	}
	plain := send(good("lang", "tr", "t", "nojs", "what", "without scripts"), false, "text/html").Body.String()
	want(t, plain, "https://"+testHost+"/tr/destek/status#")

	rec := r.post("/support/desk/signin", url.Values{"password": {testPassword}})
	r.cookie = rec.Result().Cookies()
	if rec.Code != 303 || rec.Header().Get("Location") != "/support/desk" || len(r.cookie) != 2 {
		t.Fatal(rec.Code, rec.Header())
	}
	for _, c := range r.cookie {
		if c.Path != "/support/desk" {
			t.Fatalf("the cookie goes to %s", c.Path)
		}
	}
	r.token = html.UnescapeString(tokenInPage.FindStringSubmatch(r.desk("/support/desk").Body.String())[1])
	one := "/support/desk/r/" + links["en"]
	if rec := r.act(one+"/save", "state", "accepted", "reply", "We found it."); rec.Header().Get("Location") != one+"?done=save" {
		t.Fatal(rec.Code, rec.Header())
	}
	if rec := r.act(one + "/mail"); rec.Header().Get("Location") != one+"?done=mail" {
		t.Fatal(rec.Code, rec.Header())
	}
	statusOf := func(lang string) string {
		return r.post(r.cfg.statusPath(lang), url.Values{"key": {keys[lang]}}, header("Origin", "null")).Body.String()
	}
	pages := map[string]string{"plain": plain, "status en": statusOf("en"), "status tr": statusOf("tr")}
	for _, p := range []string{"/support/", "/tr/destek/", "/support/?version=1.2", "/support/status", "/tr/destek/status", "/support/privacy", "/tr/destek/gizlilik",
		"/support/x", "/tr/destek/x", "/support/desk", "/support/desk?state=held", "/support/desk?q=in", one, one + "/delete", one + "/draft", "/support/desk/x"} {
		pages[p] = r.desk(p).Body.String()
	}
	address := regexp.MustCompile(`(?:href|src|action|data-ticket|data-work)="([^"]*)"`)
	seen := 0
	for name, page := range pages {
		for _, m := range address.FindAllStringSubmatch(page, -1) {
			a := html.UnescapeString(m[1])
			inside := strings.HasPrefix(a, "/support/") || strings.HasPrefix(a, "/tr/destek/")
			switch {
			case a == "", strings.HasPrefix(a, "#"), strings.HasPrefix(a, "https://celikpanel.net/"), strings.HasPrefix(a, "https://github.com/"),
				strings.HasPrefix(a, "https://"+testHost+"/tr/destek/status#"): // filled in by the script, on the page, or a whole address
				continue
			case !inside:
				t.Errorf("%s leads to %q", name, a)
				continue
			}
			seen++
			path, _, _ := strings.Cut(a, "#")
			if strings.HasPrefix(m[0], "action") {
				continue
			}
			if rec := r.desk(path); rec.Code >= 400 && !strings.HasSuffix(path, "/ticket") {
				t.Errorf("%s leads to %s: %d", name, a, rec.Code)
			}
		}
	}
	if seen < 100 {
		t.Fatalf("only %d addresses looked at", seen)
	}
	for path, target := range map[string]string{"/support/?lang=tr&version=1.2": "/tr/destek/?version=1.2", "/tr/destek/?lang=en": "/support/", "/support/report": "/support/",
		"/support/desk/": "/support/desk", "/support/desk/language?to=tr": "/support/desk"} {
		if got := r.desk(path).Header().Get("Location"); got != target {
			t.Errorf("%s goes to %q, want %q", path, got, target)
		}
	}
	r.pass()
	found := false
	for _, m := range r.mail.sent() {
		_, _, body := parsed(t, m.data)
		found = found || strings.Contains(body, "https://"+testHost+one+"\n")
		wantNot(t, body, testHost+"/desk")
	}
	if !found {
		t.Fatal("no notice with the desk's address")
	}
}

// ---------------------------------------------------------------- started by another program, on a socket

func TestOnASocket(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("sockets have no rights there")
	}
	dir := t.TempDir()
	place := filepath.Join(dir, "support.sock")
	env := map[string]string{"SUPPORT_SOCKET": place, "SUPPORT_PATH": "/support/", "SUPPORT_PATH_TR": "/tr/destek/", "DATA_DIR": filepath.Join(dir, "data"),
		"DESK_PASSWORD": testPassword}
	cfg, err := Load(func(k string) string { return env[k] })
	if err != nil {
		t.Fatal(err)
	}
	// A socket left over from a program that was ended hard is replaced.
	old, err := net.ListenUnix("unix", &net.UnixAddr{Name: place, Net: "unix"})
	if err != nil {
		t.Fatal(err)
	}
	old.SetUnlinkOnClose(false)
	if _, err := Listen(cfg); err == nil {
		t.Fatal("took the place of a program that answers")
	}
	_ = old.Close()
	ln, err := Listen(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if fi, err := os.Stat(place); err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatal(fi, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	log := &safeBuffer{}
	ended := make(chan error, 1)
	go func() { ended <- Run(ctx, cfg, ln, log) }()

	client := &http.Client{Timeout: 10 * time.Second, Transport: &http.Transport{
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return new(net.Dialer).DialContext(ctx, "unix", place)
		}}}
	ask := func(method, path, ip, body string) (int, string) {
		req, _ := http.NewRequest(method, "http://"+testHost+path, strings.NewReader(body))
		if ip != "" {
			req.Header.Set("X-Forwarded-For", ip)
		}
		req.Header.Set("Origin", "https://"+testHost)
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		res, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		text, _ := io.ReadAll(res.Body)
		return res.StatusCode, string(text)
	}
	if code, text := ask("GET", "/support/health", "", ""); code != 200 || text != "ok\n" {
		t.Fatal(code, text)
	}
	if code, _ := ask("GET", "/", "", ""); code != 404 {
		t.Fatal(code)
	}
	// The visitor's address counts, the last one of the header: one visitor's wrong passwords are not another's.
	for i := range triesPerAddress + 1 {
		code, _ := ask("POST", "/support/desk/signin", "203.0.113."+string(rune('0'+i))+", 198.51.100.7", "password=wrong")
		if (code == 401) != (i < triesPerAddress) {
			t.Fatal(i, code)
		}
	}
	if code, _ := ask("POST", "/support/desk/signin", "198.51.100.8", "password=wrong"); code != 401 {
		t.Fatal(code)
	}
	cancel()
	select {
	case err := <-ended:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(20 * time.Second):
		t.Fatal("does not end")
	}
	want(t, log.String(), "outcome=ready data=ok", "outcome=stopped")
	wantNot(t, log.String(), "198.51.100")
	// Its one folder is all it leaves behind.
	left, _ := os.ReadDir(dir)
	if len(left) != 1 || left[0].Name() != "data" {
		t.Fatal(left)
	}
	// Anything else in the socket's place stays as it is.
	if err := os.WriteFile(place, []byte("mine"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Listen(cfg); err == nil {
		t.Fatal("took the place of a file")
	}
	if data, _ := os.ReadFile(place); string(data) != "mine" {
		t.Fatal("the file is gone")
	}
}

// On the socket there is no network address: only the header says who asks, and without it nobody is known.
func TestVisitorAddressOnTheSocket(t *testing.T) {
	for forwarded, key := range map[string]string{"": "unknown", "1.1.1.1, 203.0.113.9": "203.0.113.9", "evil": "unknown", "2001:db8:1:2:3::1": "2001:db8:1:2::/64"} {
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr = "@"
		if forwarded != "" {
			r.Header.Set("X-Forwarded-For", forwarded)
		}
		r = r.WithContext(context.WithValue(r.Context(), http.LocalAddrContextKey, net.Addr(&net.UnixAddr{Name: "/x", Net: "unix"})))
		if got := clientKey(r); got != key {
			t.Errorf("%q: %s, want %s", forwarded, got, key)
		}
	}
}
