package support

import (
	"bytes"
	"fmt"
	"html"
	"mime"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"
)

// What a hostile reader of this program would try first. Each promise of the service has its test here or
// in the file of its part.

const evil = `"><script>alert(1)</script><img src=x onerror=alert(2)> {{.Token}} </textarea>`

// Nothing a visitor typed is ever markup: on the form, the status page and the desk.
func TestVisitorTextIsNeverMarkup(t *testing.T) {
	r := newRig(t, nil)
	f := good("what", evil+" what", "before", evil, "screen", evil, "version", evil[:30])
	number, key := r.received(f, nil)
	r.status("en", key, "do", "message", "message", evil+" later")
	r.signIn()
	pages := map[string]string{
		"status": r.status("en", key).Body.String(),
		"report": r.desk("/desk/r/" + number).Body.String(),
		"list":   r.desk("/desk").Body.String(),
		"search": r.desk("/desk?q=" + url.QueryEscape(evil)).Body.String(),
		"again":  r.plain(good("what", evil, "email", `x"onfocus="alert(1)`, "t", "nojs"), nil, header("Accept", "text/html")).Body.String(),
	}
	for name, page := range pages {
		wantNot(t, page, "<script>alert", "<img src=x", `"onfocus="`)
		if !strings.Contains(page, "&lt;script&gt;") {
			t.Fatalf("%s does not show the text at all", name)
		}
	}
	// A link in a visitor's text stays text.
	number, _ = r.received(good("what", "look at https://bad.example.test/x please"), nil)
	wantNot(t, r.desk("/desk/r/"+number).Body.String(), `href="https://bad`)
}

func TestHeadersOnEveryAnswer(t *testing.T) {
	r := newRig(t, nil)
	number, key := r.received(good(), [][]byte{testPNG(4, 4)})
	r.signIn()
	answers := map[string]*httptest.ResponseRecorder{
		"form": r.get("/"), "turkish": r.get("/tr/"), "privacy": r.get("/privacy"), "lookup": r.get("/status"), "status": r.status("en", key),
		"missing": r.get("/nothing"), "method": r.do("PUT", "/", nil), "ticket": r.do("POST", "/ticket", nil),
		"refused": r.plain(good("what", ""), nil), "desk": r.desk("/desk"), "one": r.desk("/desk/r/" + number), "signin": r.get("/desk"),
	}
	for name, a := range answers {
		h := a.Header()
		csp := h.Get("Content-Security-Policy")
		if !strings.Contains(csp, "default-src 'none'") || strings.Contains(csp, "unsafe") || strings.Contains(csp, "http") ||
			!strings.Contains(csp, "frame-ancestors 'none'") || !strings.Contains(csp, "base-uri 'none'") {
			t.Errorf("%s: policy %q", name, csp)
		}
		if h.Get("X-Content-Type-Options") != "nosniff" || h.Get("Cache-Control") != "no-store" || h.Get("X-Frame-Options") != "DENY" {
			t.Errorf("%s: headers %v", name, h)
		}
		if name != "desk" && name != "one" && name != "signin" && len(h.Values("Set-Cookie")) > 0 {
			t.Errorf("%s sets a cookie for a visitor", name)
		}
		page := a.Body.String()
		if regexp.MustCompile(`(?i)<script(?:>|[^>]*>[^<])|<style|\sstyle=|\son[a-z]+=`).MatchString(page) {
			t.Errorf("%s has a script or style inside the page", name)
		}
		if m := regexp.MustCompile(`(?i)<(?:script|img|link|iframe|form)[^>]*(?:src|href|action)="(?:https?:)?//`).FindString(page); m != "" {
			t.Errorf("%s loads from outside: %s", name, m)
		}
	}
	for _, name := range []string{"lookup", "status"} {
		h := answers[name].Header()
		if h.Get("Referrer-Policy") != "no-referrer" || !strings.Contains(h.Get("X-Robots-Tag"), "noindex") {
			t.Errorf("%s: %v", name, h)
		}
	}
	for _, name := range []string{"desk", "one", "signin"} {
		if h := answers[name].Header(); strings.Contains(h.Get("Content-Security-Policy"), "script-src") || !strings.Contains(h.Get("X-Robots-Tag"), "noindex") {
			t.Errorf("%s: %v", name, h)
		}
	}
}

// The status key: enough bits, stored only as a hash, in no log line, in no address a server sees.
func TestStatusKeyIsASecret(t *testing.T) {
	r := newRig(t, nil)
	_, one := r.received(good(), nil)
	a := expect(t, r.plain(good("t", "nojs", "what", "another one without a script"), nil), 200, "received", "", "")
	two := a.Link[strings.IndexByte(a.Link, '#')+1:]
	for _, key := range []string{one, two} {
		raw, err := b64.DecodeString(key)
		if err != nil || len(raw)*8 < 128 || !statusKeyPattern.MatchString(key) {
			t.Fatalf("key %q", key)
		}
		r.status("en", key)
		r.status("tr", key, "do", "message", "message", "more "+key[:3])
		wantNot(t, r.everything(), key)
		wantNot(t, r.log.String(), key)
	}
	if one == two {
		t.Fatal("two reports with one key")
	}
	page := r.status("en", one).Body.String()
	for _, m := range regexp.MustCompile(`(?:href|src|action)="([^"]*)"`).FindAllStringSubmatch(page, -1) {
		before, _, _ := strings.Cut(m[1], "#")
		if strings.Contains(before, one) {
			t.Fatalf("the key stands in an address: %s", m[1])
		}
	}
	// A wrong key, a changed one and a hash of the right one open nothing.
	other := "A" + one[1:]
	if other == one {
		other = "B" + one[1:]
	}
	for _, key := range []string{other, one[:26], hexHash(one), "", strings.Repeat("A", 27)} {
		if rec := r.status("en", key); rec.Code < 400 || strings.Contains(rec.Body.String(), "mail page stays empty") {
			t.Fatalf("key %q: %d", key, rec.Code)
		}
	}
	// The whole link is taken too.
	if rec := r.status("en", " https://"+testHost+"/tr/status#"+one+" "); rec.Code != 200 {
		t.Fatal(rec.Code)
	}
	// Asked by GET, a key does nothing: it is never read from an address.
	wantNot(t, r.get("/status?key="+one).Body.String(), "mail page stays empty")
}

// The status page shows this report and nothing that belongs to the desk or to anybody else.
func TestStatusPageShowsOnlyItsOwn(t *testing.T) {
	r := newRig(t, nil)
	number, key := r.received(good(), [][]byte{testPNG(8, 6)})
	second, _ := r.received(good("what", "somebody else's private words here", "email", "mehmet@example.test"), [][]byte{testPNG(5, 5)}, from("198.51.100.2"))
	r.signIn()
	r.act("/desk/r/"+second+"/save", "state", "accepted", "same_as", number, "note", "second inner note")
	r.act("/desk/r/"+number+"/save", "state", "accepted", "case", "CP-2026-79", "reply", "We are on it.", "note", "the inner note")
	page := r.status("en", key).Body.String()
	want(t, page, number, "Accepted, will be fixed", "CP-2026-79", "We are on it.", "mail page stays empty")
	wantNot(t, page, "inner note", second, "somebody else", "mehmet@", "ayse@example.test", r.token)

	src := html.UnescapeString(regexp.MustCompile(`src="(/status/picture[^"]+)"`).FindStringSubmatch(page)[1])
	rec := r.get(src)
	if rec.Code != 200 || rec.Header().Get("Content-Type") != "image/png" || rec.Header().Get("X-Content-Type-Options") != "nosniff" ||
		!strings.Contains(rec.Header().Get("Content-Security-Policy"), "sandbox") || rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("picture: %d %v", rec.Code, rec.Header())
	}
	// Another report's picture, another place, a later time: the mark does not fit.
	for _, changed := range []string{strings.Replace(src, number, second, 1), strings.Replace(src, "i=0", "i=1", 1),
		regexp.MustCompile(`e=\d+`).ReplaceAllString(src, "e=99999999999"), regexp.MustCompile(`&s=[^&]+`).ReplaceAllString(src, ""),
		"/status/picture", "/status/picture?n=../../x&i=0"} {
		if rec := r.get(changed); rec.Code != 404 {
			t.Fatalf("%s: %d", changed, rec.Code)
		}
	}
	r.clk.add(11 * time.Minute)
	if rec := r.get(src); rec.Code != 404 {
		t.Fatal("an old picture address still works")
	}
	if rec := r.get("/desk/r/" + number + "/picture/0"); rec.Code != http.StatusSeeOther {
		t.Fatalf("picture of the desk without a session: %d", rec.Code)
	}
}

// Only a page of this site can send the form, ask for a ticket or act on the desk.
func TestForeignOrigins(t *testing.T) {
	r := newRig(t, nil)
	r.signIn()
	bad := []mod{
		header("Origin", "https://evil.example.test"), header("Origin", "http://"+testHost), header("Origin", "https://"+testHost+".evil.test"),
		func(q *http.Request) { q.Header.Del("Origin") },
		func(q *http.Request) { q.Header.Set("Origin", "null"); q.Header.Set("Sec-Fetch-Site", "cross-site") },
		func(q *http.Request) {
			q.Header.Del("Origin")
			q.Header.Set("Referer", "https://evil.example.test/"+testHost)
		},
	}
	for i, m := range bad {
		expect(t, r.plain(good(), nil, m), 403, "refused", "origin", "")
		if rec := r.do("POST", "/ticket", nil, m); rec.Code != 403 {
			t.Fatalf("%d: ticket %d", i, rec.Code)
		}
		if rec := r.post("/desk/signout", url.Values{"token": {r.token}}, r.withCookies, m); rec.Code != 403 {
			t.Fatalf("%d: desk %d", i, rec.Code)
		}
	}
	if len(r.reports()) != 0 {
		t.Fatal("stored")
	}
	for i, m := range []mod{
		func(q *http.Request) { q.Header.Del("Origin"); q.Header.Set("Referer", "https://"+testHost+"/") },
		func(q *http.Request) { q.Header.Set("Origin", "null"); q.Header.Set("Sec-Fetch-Site", "same-origin") },
	} {
		if rec := r.do("POST", "/ticket", nil, m); rec.Code != 200 {
			t.Fatalf("%d: %d", i, rec.Code)
		}
	}
}

// The visitor's address: the last one of the list, only from this machine; kept nowhere.
func TestVisitorAddress(t *testing.T) {
	q := func(remote string, lines ...string) string {
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr = remote
		for _, l := range lines {
			r.Header.Add("X-Forwarded-For", l)
		}
		r.Header.Set("X-Real-IP", "9.9.9.9")
		return clientKey(r)
	}
	for _, c := range [][3]string{
		{"127.0.0.1:1", "1.1.1.1, 2.2.2.2, 203.0.113.9", "203.0.113.9"},
		{"127.0.0.1:1", "evil", "unknown"},
		{"127.0.0.1:1", "2001:db8:1:2:3:4:5:6", "2001:db8:1:2::/64"},
		{"203.0.113.50:9", "1.1.1.1", "203.0.113.50"},
	} {
		if got := q(c[0], c[1]); got != c[2] {
			t.Errorf("%s %q: %s, want %s", c[0], c[1], got, c[2])
		}
	}
	if got := q("127.0.0.1:1", "1.1.1.1", "2.2.2.2"); got != "2.2.2.2" {
		t.Errorf("two lines: %s", got)
	}
	r := newRig(t, nil)
	r.received(good(), nil, from("203.0.113.77"))
	r.plain(good("what", ""), nil, from("203.0.113.77"))
	r.pass()
	wantNot(t, r.everything()+r.log.String(), "203.0.113.77")
	for _, m := range r.mail.sent() {
		wantNot(t, m.data, "203.0.113.77")
	}
	// The visitor cannot get a new count by writing addresses in front.
	for i := range 6 {
		rec := r.send(good("what", fmt.Sprint("number ", i)), nil, from(fmt.Sprintf("10.0.0.%d, 198.51.100.9", i)))
		if (rec.Code == 200) != (i < r.cfg.PerAddressPerHour) {
			t.Fatalf("%d: %d", i, rec.Code)
		}
	}
}

// No text, address, number or password reaches the log, and no answer names a file or an error's inside.
func TestLogAndErrorsSayNothing(t *testing.T) {
	r := newRig(t, nil)
	number, key := r.received(good(), nil)
	r.post("/desk/signin", url.Values{"password": {"a-wrong-password"}})
	r.signIn()
	r.act("/desk/r/"+number+"/save", "state", "looking", "reply", "our words", "note", "n")
	r.act("/desk/r/" + number + "/mail")
	r.mail.fail("recipient")
	r.pass()
	r.srv.store.beforeRename = func() error { return os.ErrPermission }
	broken := []*httptest.ResponseRecorder{r.send(good("what", "second one"), nil), r.status("en", key, "do", "message", "message", "x"),
		r.act("/desk/r/"+number+"/save", "state", "looking")}
	r.srv.store.beforeRename = nil
	for i, rec := range broken {
		if rec.Code != 503 {
			t.Fatalf("%d: %d", i, rec.Code)
		}
		wantNot(t, rec.Body.String(), "permission", r.cfg.DataDir, "report.json", "goroutine")
	}
	wantNot(t, r.log.String(), "ayse", "mail page", testPassword, "a-wrong-password", number, "a mailbox secret", "own words", r.token, operator)
	want(t, r.log.String(), "outcome=received", "outcome=not_received:server", "outcome=reply_waiting:recipient")
}

func TestLimitsOnTheBody(t *testing.T) {
	r := newRig(t, nil)
	expect(t, r.plain(good(), [][]byte{make([]byte, 2<<20)}), 413, "refused", "too_large", "")
	expect(t, r.plain(good("screen", strings.Repeat("x", 70<<10)), nil), 400, "refused", "bad_form", "")
	expect(t, r.plain(good("what", strings.Repeat("é", 6001)), nil), 400, "refused", "too_long", "what")
	expect(t, r.send(good("what", strings.Repeat("é", 6000)), nil), 200, "received", "", "")
	many := good()
	for i := range 40 {
		many[fmt.Sprint("x", i)] = "1"
	}
	expect(t, r.plain(many, nil), 400, "refused", "bad_form", "")
	kind, body := multipartBody(good())
	body.Truncate(body.Len() / 2)
	expect(t, r.do("POST", "/report", body, header("Content-Type", kind), asJSON), 400, "refused", "bad_form", "")
	expect(t, r.post("/report", url.Values{"what": {"x"}}, asJSON), 415, "refused", "bad_form", "")
	if rec := r.post("/status", url.Values{"key": {strings.Repeat("a", 200<<10)}}); rec.Code != 400 {
		t.Fatal(rec.Code)
	}
	hs := newHTTPServer(r.h)
	if hs.ReadHeaderTimeout == 0 || hs.ReadTimeout == 0 || hs.WriteTimeout == 0 || hs.IdleTimeout == 0 || hs.MaxHeaderBytes > 64<<10 {
		t.Fatal("a limit of the server is missing")
	}
}

// A form that broke off is refused wherever it was cut, also exactly between two of its parts.
func TestAFormCutAnywhereIsRefused(t *testing.T) {
	kind, body := multipartBody(good(), testPNG(3, 3))
	_, params, err := mime.ParseMediaType(kind)
	if err != nil {
		t.Fatal(err)
	}
	whole := body.Bytes()
	if _, a := readForm(bytes.NewReader(whole), params["boundary"]); a != nil {
		t.Fatalf("the whole form: %+v", a)
	}
	for n := range len(whole) - len("-\r\n") + 1 {
		if _, a := readForm(bytes.NewReader(whole[:n]), params["boundary"]); a == nil {
			t.Fatalf("cut after %d of %d bytes: taken as whole", n, len(whole))
		}
	}
}

func TestTicketsAndRobots(t *testing.T) {
	r := newRig(t, nil)
	expect(t, r.plain(good("leave_empty", "http://spam.example.test"), nil), 400, "refused", "spam_check", "")
	expect(t, r.plain(good("t", "900"), nil), 400, "refused", "too_fast", "")
	expect(t, r.plain(good("t", "soon"), nil), 400, "refused", "bad_form", "")

	ticket, work := r.ticket()
	// The rig's puzzle is so small that a fixed answer is right for one ticket in 256: take one that is wrong for this ticket.
	nonce, _, _ := strings.Cut(ticket, ".")
	wrong := "1,1"
	for n := 2; checkWork(nonce, wrong, r.cfg.WorkParts, r.cfg.WorkBits) == nil; n++ {
		wrong = fmt.Sprintf("%d,%d", n, n)
	}
	for _, bad := range [][2]string{{ticket + "x", work}, {ticket, wrong}, {ticket, ""}, {"a.b.c", work}, {strings.Replace(ticket, ".", ".1", 1), work}} {
		expect(t, r.plain(good("ticket", bad[0], "work", bad[1]), nil), 409, "refused", "ticket", "")
	}
	// The same form again with the same ticket: the same number and link, stored once. Also after a restart.
	f := good("ticket", ticket, "work", work)
	first := expect(t, r.plain(f, [][]byte{testPNG(3, 3)}), 200, "received", "", "")
	r.restart()
	again := expect(t, r.plain(f, [][]byte{testPNG(3, 3)}), 200, "received", "", "")
	if again.Number != first.Number || again.Link != first.Link || len(r.reports()) != 1 {
		t.Fatalf("%+v and %+v", first, again)
	}
	if rec := r.status("en", again.Link[strings.IndexByte(again.Link, '#')+1:]); rec.Code != 200 {
		t.Fatal("the second link does not open the report")
	}
	f["what"] = "another text with a used ticket"
	expect(t, r.plain(f, nil), 409, "refused", "ticket", "")
	old, oldWork := r.ticket()
	r.clk.add(r.cfg.TicketLife)
	expect(t, r.plain(good("ticket", old, "work", oldWork), nil), 409, "refused", "ticket", "")

	// Without a ticket the sender is answered as always, and the report waits apart; no mail goes about it by itself.
	r.pass()
	mails := len(r.mail.sent())
	a := expect(t, r.plain(good("t", "nojs", "what", "from a browser without scripts"), nil), 200, "received", "", "")
	rec := r.record(a.Number)
	if !rec.Held || rec.Signs[0] != signNoTicket || rec.Mail.State != mailNone {
		t.Fatalf("%+v", rec)
	}
	for _, f := range []fields{good("what", strings.Repeat("see http://a.example.test ", 6)), good("what", `<a href="http://a.example.test">x</a> y`)} {
		if n, _ := r.received(f, nil, from("198.51.100.3")); !r.record(n).Held {
			t.Fatal("not held")
		}
	}
	// One notice a day at most about all of them.
	r.pass()
	r.pass()
	if got := len(r.mail.sent()) - mails; got != 1 {
		t.Fatalf("%d notices", got)
	}
	_, subject, body := parsed(t, r.mail.sent()[mails].data)
	want(t, subject, "3")
	wantNot(t, body, "a.example.test", "without scripts")
	r.clk.add(time.Minute)
	expect(t, r.plain(good("t", "nojs", "what", "one more"), nil, from("198.51.100.4")), 200, "received", "", "")
	r.pass()
	if got := len(r.mail.sent()) - mails; got != 1 {
		t.Fatalf("%d notices on the same day", got)
	}
	r.clk.add(25 * time.Hour)
	r.pass()
	if got := len(r.mail.sent()) - mails; got != 2 {
		t.Fatalf("%d notices on the next day", got)
	}
}

// A flood fills neither the disk nor the inbox, and does not close the form for the others.
func TestFlood(t *testing.T) {
	r := newRig(t, func(c *Config) { c.TotalPerHour, c.TotalPerDay = 6, 8 })
	for i := range 60 { // held ones
		r.plain(good("t", "nojs", "what", fmt.Sprint("spam ", i)), nil, from(fmt.Sprintf("10.1.%d.1", i)))
	}
	if _, held := r.srv.store.counts(); held != r.cfg.HeldPerHour {
		t.Fatalf("%d held", held)
	}
	r.received(good(), nil) // an honest one still arrives
	for i := range 20 {
		r.send(good("what", fmt.Sprint("report ", i)), nil, from(fmt.Sprintf("10.2.%d.1", i)))
	}
	if list, _ := r.srv.store.counts(); list != 6 {
		t.Fatalf("%d in the list", list)
	}
	r.clk.add(2 * time.Hour)
	r.restart() // the day's total is not forgotten
	for i := range 20 {
		r.send(good("what", fmt.Sprint("later ", i)), nil, from(fmt.Sprintf("10.3.%d.1", i)))
	}
	if list, _ := r.srv.store.counts(); list != 8 {
		t.Fatalf("%d in the list after two hours", list)
	}
	r.pass()
	if n := len(r.mail.sent()); n != 9 {
		t.Fatalf("%d mails", n)
	}
}

func TestDataLimit(t *testing.T) {
	r := newRig(t, func(c *Config) {
		c.DataLimit, c.HeldDataLimit = 400<<10, 60<<10
		c.PerAddressPerHour = 1000
		c.HeldPerAddress = 100
	})
	noise := testNoise(200, 200)
	sizes := func() int64 { all, _ := r.srv.store.used(); return all }
	var last *httptest.ResponseRecorder
	for i := range 20 {
		if last = r.send(good("what", fmt.Sprint("with a picture ", i)), [][]byte{noise}); last.Code != 200 {
			break
		}
	}
	expect(t, last, 400, "refused", "no_room_pictures", "pictures")
	if used := sizes(); used > r.cfg.DataLimit*9/10 || used < r.cfg.DataLimit/2 {
		t.Fatalf("%d used", used)
	}
	// Texts are still taken, up to the limit itself.
	_, key := r.received(good("what", "without a picture"), nil)
	for i := range 60 {
		if last = r.send(good("what", fmt.Sprint("text ", i, strings.Repeat(" long", 800))), nil, from(fmt.Sprintf("10.9.%d.1", i))); last.Code != 200 {
			break
		}
	}
	expect(t, last, 503, "refused", "no_room", "")
	if used := sizes(); used > r.cfg.DataLimit {
		t.Fatalf("%d used", used)
	}
	code := 200
	for i := 0; i < 10 && code == 200; i++ {
		code = r.status("en", key, "do", "message", "message", fmt.Sprint(i, strings.Repeat(" later words", 330))).Code
	}
	if used := sizes(); code != 503 || used > r.cfg.DataLimit {
		t.Fatalf("message without room: %d, %d used", code, used)
	}
	before := sizes()
	r.restart()
	if sizes() != before {
		t.Fatalf("%d after a restart, %d before", sizes(), before)
	}
	r.signIn()
	want(t, r.desk("/desk").Body.String(), "DATA_LIMIT_MB")
}

func TestPrefillIsStrict(t *testing.T) {
	r := newRig(t, nil)
	page := r.get("/?version=v0.1.0-beta.5&system=debian13&page=" + url.QueryEscape("Mail > Mailboxes") + "&what=typed&email=a@example.test").Body.String()
	want(t, page, `value="v0.1.0-beta.5"`, `value="debian13" selected`, `value="Mail &gt; Mailboxes"`, `href="/tr/?page=`)
	wantNot(t, page, "typed", "a@example.test")
	page = r.get("/tr/?version=" + url.QueryEscape(`1"><b>`) + "&system=windows&page=" + url.QueryEscape("CPK-0123456789abcdef")).Body.String()
	wantNot(t, page, "<b>", "windows", "CPK-", `id="f-page"`)
	want(t, page, `value="unknown" selected`, `lang="tr"`)
	if rec := r.get("/?lang=tr&version=1.2&evil=1"); rec.Header().Get("Location") != "/tr/?version=1.2" {
		t.Fatal(rec.Header())
	}
	if rec := r.get("/tr/?lang=en"); rec.Header().Get("Location") != "/" {
		t.Fatal(rec.Header())
	}
	wantNot(t, r.get("/?version="+strings.Repeat("9", 41)).Body.String(), "9999999999")
}

// Nothing outside the program's own files can be asked for.
func TestPaths(t *testing.T) {
	r := newRig(t, nil)
	number, _ := r.received(good(), nil)
	for _, p := range []string{"/data/form.key", "/reports/" + number + "/report.json", "/assets/../data/form.key", "/assets/", "/assets",
		"/%2e%2e/data/form.key", "/desk/r/../../data", "/main.go", "/.git/config"} {
		rec := r.get(p)
		if rec.Code == 200 {
			t.Errorf("%s: %d", p, rec.Code)
		}
	}
	if rec := r.get("/health"); rec.Code != 200 || rec.Body.String() != "ok\n" {
		t.Fatal(rec.Code, rec.Body)
	}
	for name, a := range r.srv.assets {
		if a.kind == "" {
			t.Errorf("%s has no type", name)
		}
	}
	if fi, err := os.Stat(filepath.Join(r.cfg.DataDir, "form.key")); err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatal(fi, err)
	}
	if fi, err := os.Stat(filepath.Join(r.cfg.DataDir, "reports", number)); err != nil || fi.Mode().Perm() != 0o700 {
		t.Fatal(fi, err)
	}
}

// Reports, messages, decisions, deletions and mails at the same moment: for the race detector, and no
// number may be given twice.
func TestAtTheSameTime(t *testing.T) {
	r := newRig(t, func(c *Config) { c.TotalPerHour, c.TotalPerDay = 1000, 1000 })
	r.signIn()
	var wg sync.WaitGroup
	var mu sync.Mutex
	numbers := map[string]bool{}
	for i := range 24 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ip := from(fmt.Sprintf("10.7.%d.1", i))
			a := decodeAnswer(r.send(good("what", fmt.Sprint("at once ", i)), [][]byte{testPNG(9, 9)}, ip))
			mu.Lock()
			twice := numbers[a.Number]
			numbers[a.Number] = true
			mu.Unlock()
			if !a.OK || twice {
				t.Errorf("%d: %+v", i, a)
				return
			}
			key := a.Link[strings.IndexByte(a.Link, '#')+1:]
			r.status("en", key, "do", "message", "message", "more", "x", "y")
			r.act("/desk/r/"+a.Number+"/save", "state", "looking", "reply", "ok")
			r.desk("/desk?q=once")
			if i%2 == 0 {
				r.status("tr", key, "do", "delete")
			}
		}()
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		for range 10 {
			r.pass()
		}
	}()
	wg.Wait()
	if list, _ := r.srv.store.counts(); list != 12 || len(r.reports()) != 12 {
		t.Fatalf("%d in the list, %d on the disk", list, len(r.reports()))
	}
}
