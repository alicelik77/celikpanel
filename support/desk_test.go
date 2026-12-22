package support

import (
	"encoding/csv"
	"encoding/json"
	"html"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"
)

func TestSignInLimits(t *testing.T) {
	r := newRig(t, nil)
	try := func(password, ip string, mods ...mod) int {
		return r.post("/desk/signin", url.Values{"password": {password}}, append([]mod{from(ip)}, mods...)...).Code
	}
	// Per address: five in a quarter of an hour, and then even the right password waits.
	for range triesPerAddress {
		if c := try("wrong", "198.51.100.1"); c != 401 {
			t.Fatal(c)
		}
	}
	if c := try(testPassword, "198.51.100.1"); c != 429 {
		t.Fatal(c)
	}
	known := r.signIn(from("198.51.100.2")).Result().Cookies()
	// From everybody: ten in an hour, thirty in a day, whatever the addresses.
	wrong := triesPerAddress
	for hour := range 24 {
		for i := range 30 {
			if try("wrong", "10."+strings.Repeat("1", 1+hour%2)+"."+string(rune('0'+i%10))+"."+string(rune('0'+i/10))) == 401 {
				wrong++
			}
		}
		r.clk.add(time.Hour)
	}
	if wrong > triesInDay {
		t.Fatalf("%d tries in a day", wrong)
	}
	r2 := newRig(t, nil)
	for i := range 40 {
		r2.post("/desk/signin", url.Values{"password": {"wrong"}}, from("10.0.0."+string(rune('0'+i%10))+string(rune('0'+i/10))))
	}
	// The operator's own browser, known from before, still gets in; a stranger with the right password does not.
	r2.srv.store.key = r.srv.store.key
	knownCookies := func(q *http.Request) {
		for _, c := range known {
			q.AddCookie(c)
		}
	}
	if rec := r2.post("/desk/signin", url.Values{"password": {testPassword}}, from("192.0.2.9"), knownCookies); rec.Code != 303 {
		t.Fatal(rec.Code)
	}
	if rec := r2.post("/desk/signin", url.Values{"password": {testPassword}}, from("192.0.2.10")); rec.Code != 429 {
		t.Fatal(rec.Code)
	}
	r2.restart() // a restart gives nobody new tries: the day's total is on the disk
	if rec := r2.post("/desk/signin", url.Values{"password": {testPassword}}, from("192.0.2.11")); rec.Code != 429 {
		t.Fatal("tries forgotten:", rec.Code)
	}
	r2.clk.add(24 * time.Hour)
	r2.restart()
	if rec := r2.post("/desk/signin", url.Values{"password": {testPassword}}, from("192.0.2.12")); rec.Code != 303 {
		t.Fatal("a day later:", rec.Code)
	}
	for _, c := range known {
		if !c.Secure || !c.HttpOnly || c.SameSite != http.SameSiteStrictMode || c.Path != "/desk" {
			t.Fatalf("%+v", c)
		}
	}
}

func TestSessions(t *testing.T) {
	r := newRig(t, nil)
	number, _ := r.received(good(), nil)
	for _, p := range []string{"/desk", "/desk?q=x", "/desk/r/" + number, "/desk/reports.csv", "/desk/r/" + number + "/delete", "/desk/r/" + number + "/draft"} {
		if rec := r.get(p); strings.Contains(rec.Body.String(), number) {
			t.Fatalf("%s shown without a session", p)
		}
	}
	r.signIn()
	// A change needs the session's token, and a session.
	for _, action := range []string{"save", "mail", "real", "delete", "draft"} {
		if rec := r.post("/desk/r/"+number+"/"+action, url.Values{"token": {"x"}, "state": {"fixed"}}, r.withCookies); rec.Code != 403 {
			t.Fatal(action, rec.Code)
		}
		if rec := r.post("/desk/r/"+number+"/"+action, url.Values{"token": {r.token}, "state": {"fixed"}}); rec.Code != 401 {
			t.Fatal(action, rec.Code)
		}
	}
	for _, p := range []string{"/save", "/mail", "/real"} { // never by opening an address
		if rec := r.desk("/desk/r/" + number + p); rec.Code != 404 {
			t.Fatal(p, rec.Code)
		}
	}
	r.act("/desk/signout")
	if rec := r.desk("/desk/r/" + number); rec.Code != 303 {
		t.Fatal("the session outlived its end")
	}
	r.signIn()
	r.clk.add(sessionLife)
	if rec := r.desk("/desk/r/" + number); rec.Code != 303 {
		t.Fatal("the session outlived its time")
	}
}

func TestDecisions(t *testing.T) {
	r := newRig(t, nil)
	number, key := r.received(good(), nil)
	r.signIn()
	for _, c := range [][]string{
		{"Write the version", "state", "fixed"}, {"does not belong", "state", "nonsense"}, {"does not belong", "state", "answered"}, {"does not belong", "state", "done", "fixed_in", "v1"},
		{"Choose problem", "kind", "praise", "state", "looking"}, {"Only a problem", "kind", "question", "state", "looking", "case", "CP-2026-79"},
		{"Write the version", "kind", "suggestion", "state", "done"}, {"does not belong", "kind", "question", "state", "not-defect"}, {"case number looks", "state", "accepted", "case", "79"},
		{"version looks", "state", "fixed", "fixed_in", "<b>"}, {"looks like R-", "state", "looking", "same_as", "12"},
		{"no message with this number", "state", "looking", "same_as", "R-2026-0099"}, {"follows this one", "state", "looking", "same_as", number},
	} {
		rec := r.act("/desk/r/"+number+"/save", append(c[1:], "reply", "kept words")...)
		if rec.Code != 400 {
			t.Fatal(c, rec.Code)
		}
		want(t, rec.Body.String(), c[0], "kept words", "Not saved")
	}
	if rec := r.record(number); rec.State != stateReceived || rec.Reply != "" {
		t.Fatal("a refused change was stored")
	}
	for _, s := range []struct{ state, version, shown string }{
		{"looking", "", "Being looked at"}, {"accepted", "", "Accepted, will be fixed"}, {"fixed", "v0.1.0-beta.6", "v0.1.0-beta.6"}, {"not-defect", "", "Not a fault"}, {"received", "", "Received"},
	} {
		if rec := r.act("/desk/r/"+number+"/save", "state", s.state, "fixed_in", s.version, "reply", "Our reply."); rec.Code != 303 {
			t.Fatal(rec.Code, rec.Body)
		}
		want(t, r.status("en", key).Body.String(), s.shown, "Our reply.")
		if closed := !r.record(number).ClosedAt.IsZero(); closed != closedState(s.state) {
			t.Fatal(s.state, "closed:", closed)
		}
	}
}

func TestSameProblem(t *testing.T) {
	r := newRig(t, nil)
	var n, k [4]string
	for i := range n {
		n[i], k[i] = r.received(good("what", "report number "+string(rune('a'+i))), nil)
	}
	r.signIn()
	r.act("/desk/r/"+n[1]+"/save", "state", "received", "same_as", n[0], "reply", "yours is the same as another")
	r.act("/desk/r/"+n[3]+"/save", "state", "received", "same_as", n[2])
	r.act("/desk/r/"+n[2]+"/save", "state", "received", "same_as", strings.ToLower(n[1])) // leads to the first, and takes its follower along
	for _, i := range []int{1, 2, 3} {
		if got := r.record(n[i]).SameAs; got != n[0] {
			t.Fatalf("%s follows %q", n[i], got)
		}
	}
	if rec := r.act("/desk/r/"+n[0]+"/save", "state", "looking", "same_as", n[3]); rec.Code != 400 {
		t.Fatal("a circle")
	}
	r.act("/desk/r/"+n[0]+"/save", "state", "fixed", "fixed_in", "v0.1.0-beta.7", "case", "cp-2026-80")
	for i := range n {
		page := r.status("en", k[i]).Body.String()
		want(t, page, "Fixed", "v0.1.0-beta.7", "CP-2026-80")
		if i > 0 {
			wantNot(t, page, n[0])
		}
	}
	// The first one is deleted: the others keep their state and stand on their own.
	if rec := r.act("/desk/r/" + n[0] + "/delete"); rec.Header().Get("Location") != "/desk?done=delete" {
		t.Fatal(rec.Code)
	}
	if rec := r.record(n[1]); rec.SameAs != "" || rec.State != stateFixed || rec.ClosedAt.IsZero() {
		t.Fatalf("%+v", rec)
	}
}

func TestListFilterAndExport(t *testing.T) {
	r := newRig(t, nil)
	a, _ := r.received(good("what", "=HYPERLINK(\"http://x\") apples", "screen", "NGINX failed"), nil)
	r.clk.add(time.Minute)
	b, _ := r.received(good("what", "oranges", "system", "debian13", "email", ""), nil)
	held := expect(t, r.plain(good("t", "nojs", "what", "pears"), nil), 200, "received", "", "").Number
	r.signIn()
	page := r.desk("/desk").Body.String()
	want(t, page, a, b, "Debian 13", "Suspicious messages waiting: 1")
	wantNot(t, page, held, "pears")
	if strings.Index(page, b) > strings.Index(page, a) || strings.Count(page, `class="unread"`) != 2 {
		t.Fatal("order or unread")
	}
	r.act("/desk/r/"+a+"/save", "state", "accepted")
	for query, found := range map[string]string{"state=accepted": a, "state=received": b, "q=nginx": a, "q=ORANGES": b, "q=" + b: b, "state=held": held, "state=held&q=pears": held} {
		page := r.desk("/desk?" + query).Body.String()
		for _, n := range []string{a, b, held} {
			if strings.Contains(page, "/desk/r/"+n) != (n == found) {
				t.Errorf("%s: %s", query, n)
			}
		}
	}
	rec := r.desk("/desk/reports.csv?state=accepted")
	rows, err := csv.NewReader(strings.NewReader(strings.TrimPrefix(rec.Body.String(), "\ufeff"))).ReadAll()
	if err != nil || len(rows) != 2 || rows[1][0] != a || !strings.HasPrefix(rows[1][7], "'=HYPERLINK") || !strings.Contains(rec.Header().Get("Content-Disposition"), "attachment") {
		t.Fatal(err, rows)
	}
	// The suspicious one: taken into the list by a deliberate button, without a mail.
	want(t, r.desk("/desk/r/"+held).Body.String(), "sent without the page")
	r.act("/desk/r/" + held + "/real")
	if rec := r.record(held); rec.Held || rec.Mail.State != mailNone {
		t.Fatal("not taken")
	}
	want(t, r.desk("/desk").Body.String(), held)
	// Turkish, as chosen on the desk.
	c := r.get("/desk/language?to=tr").Result().Cookies()
	want(t, r.get("/desk", r.withCookies, func(q *http.Request) { q.AddCookie(c[0]) }).Body.String(), "Mesajlar", "Kabul edildi")
}

func TestDraftForTheProblemList(t *testing.T) {
	r := newRig(t, nil)
	number, _ := r.received(good(), nil)
	r.signIn()
	wantNot(t, r.desk("/desk/r/"+number).Body.String(), "/draft")
	r.act("/desk/r/"+number+"/save", "state", "accepted", "case", "CP-2026-79")
	want(t, r.desk("/desk/r/"+number).Body.String(), "/draft")
	if rec := r.act("/desk/r/"+number+"/draft", "summary_en", "Only English"); rec.Code != 400 {
		t.Fatal(rec.Code)
	}
	page := r.act("/desk/r/"+number+"/draft", "summary_en", `The list "stays" empty & old.`, "summary_tr", "Liste boş kalıyor.", "meanwhile_en", "Reload.", "meanwhile_tr", "Yenileyin.").Body.String()
	block := html.UnescapeString(regexp.MustCompile(`(?s)readonly>\n(.*?)</textarea>`).FindStringSubmatch(page)[1])
	var c draftCase
	if err := json.Unmarshal([]byte(block), &c); err != nil {
		t.Fatal(err, block)
	}
	if c.ID != "CP-2026-79" || c.Opened != "2026-12-22" || c.State != "accepted" || c.Summary.EN != `The list "stays" empty & old.` || c.Meanwhile.TR != "Yenileyin." {
		t.Fatalf("%+v", c)
	}
	wantNot(t, page, "mail page stays", "Mail, then Add", "Error 17", "ayse@")
	wantNot(t, r.everything(), "Liste boş")
}

func TestNoticeAndReplyMails(t *testing.T) {
	r := newRig(t, func(c *Config) { c.RepliesPerDay = 2 })
	long := "Line one\r\nBcc: victim@example.test\r\n\r\n" + strings.Repeat("ş", 400) + "END"
	number, _ := r.received(good("what", long, "version", "v1\r\nBcc: other@example.test", "lang", "tr"), [][]byte{testPNG(3, 3)})
	r.mail.fail("connect")
	r.pass()
	if rec := r.record(number); rec.Mail.State != mailWaiting || rec.Mail.Attempts != 1 {
		t.Fatalf("%+v", rec.Mail)
	}
	r.mail.fail("")
	r.pass()
	if len(r.mail.sent()) != 0 {
		t.Fatal("did not wait")
	}
	r.clk.add(time.Minute)
	r.restart()
	r.pass()
	r.pass()
	if len(r.mail.sent()) != 1 {
		t.Fatalf("%d mails", len(r.mail.sent()))
	}
	m, subject, body := parsed(t, r.mail.sent()[0].data)
	if r.mail.sent()[0].to[0] != operator || m.Header.Get("Bcc") != "" || m.Header.Get("Cc") != "" || subject != "New message (Problem): "+number {
		t.Fatal(subject, m.Header)
	}
	want(t, body, "Ubuntu 26.04", "Line one", "https://"+testHost+"/desk/r/"+number)
	wantNot(t, body, "END", "ayse@example.test", "#")
	wantNot(t, m.Header.Get("Content-Type"), "multipart")

	// Our reply: only by the button, only our words.
	r.signIn()
	if rec := r.act("/desk/r/" + number + "/mail"); rec.Code != 400 {
		t.Fatal("mailed without a reply")
	}
	r.act("/desk/r/"+number+"/save", "state", "looking", "reply", "Bizim yanıtımız.\n.\nBcc: x@example.test", "note", "inner")
	r.pass()
	if len(r.mail.sent()) != 1 {
		t.Fatal("a reply went by itself")
	}
	r.act("/desk/r/" + number + "/mail")
	r.pass()
	sent := r.mail.sent()
	if len(sent) != 2 || sent[1].to[0] != "ayse@example.test" {
		t.Fatal(len(sent))
	}
	m, subject, body = parsed(t, sent[1].data)
	want(t, subject, number)
	want(t, body, "Bizim yanıtımız.", "özel bağlantı", "bizde yok")
	wantNot(t, sent[1].data+body, "Line one", "inner", "status#", "Error 17")
	if m.Header.Get("Bcc") != "" {
		t.Fatal("header from a text")
	}
	want(t, r.desk("/desk/r/"+number).Body.String(), "Sent on")
	if rec := r.act("/desk/r/" + number + "/mail"); rec.Code != 400 {
		t.Fatal("the same reply twice")
	}
	// The daily limit, also after a restart.
	r.act("/desk/r/"+number+"/save", "state", "looking", "reply", "second")
	r.act("/desk/r/" + number + "/mail")
	r.restart()
	r.signIn()
	r.act("/desk/r/"+number+"/save", "state", "looking", "reply", "third")
	if rec := r.act("/desk/r/" + number + "/mail"); rec.Code != 400 || !strings.Contains(rec.Body.String(), "limit") {
		t.Fatal(rec.Code)
	}
	// Without an address there is no button.
	none, _ := r.received(good("what", "no address", "email", ""), nil)
	wantNot(t, r.desk("/desk/r/"+none).Body.String(), "/mail")
}

// The real mailer against a mail server on this machine, with TLS and a password.
func TestMailServer(t *testing.T) {
	tlsConfig, roots := testCert(t, "mail.example.test")
	f := startFakeSMTP(t, func(f *fakeSMTP) { f.tls, f.requireAuth, f.user, f.pass = tlsConfig, true, mailbox, "a mailbox secret" })
	r := newRig(t, func(c *Config) { c.SMTPAddr = f.addr(); c.SendTimeout = 5 * time.Second })
	m := newSMTPMailer(r.cfg)
	m.roots = roots
	r.srv.mail = m
	r.received(good(), nil)
	r.pass()
	if got := f.messages(); len(got) != 1 || got[0].from != mailbox || got[0].to[0] != operator {
		t.Fatalf("%+v\n%s", got, r.log)
	}
	m.tlsName = "other.example.test" // the wrong server never sees the password
	if err := m.Send(mailbox, operator, []byte("x")); stageOf(err) != "tls" {
		t.Fatal(err)
	}
}

// A state belongs to a kind, on the server and on the sender's page.
func TestKindsAndTheirStates(t *testing.T) {
	r := newRig(t, func(c *Config) { c.PerAddressPerHour = 50 })
	r.signIn()
	ends := map[string][]string{kindProblem: {"accepted", "fixed", "not-defect"}, kindQuestion: {"answered"}, kindSuggestion: {"noted", "planned", "done", "not-planned"}}
	closed := map[string]bool{"fixed": true, "not-defect": true, "answered": true, "done": true, "not-planned": true}
	for kind := range ends {
		number, key := r.received(good("kind", kind, "what", "of the kind "+kind), nil)
		if r.record(number).Kind != kind {
			t.Fatal(kind, "not kept")
		}
		for of, list := range ends {
			for _, state := range list {
				rec := r.act("/desk/r/"+number+"/save", "kind", kind, "state", state, "fixed_in", "v0.1.0-beta.6", "reply", "Our words.")
				if (rec.Code == 303) != (of == kind) {
					t.Fatalf("%s as %s: %d", kind, state, rec.Code)
				}
				if of != kind {
					continue
				}
				page := r.status("en", key).Body.String()
				want(t, page, r.srv.texts.get("en", "state."+state), r.srv.texts.get("en", "kind."+kind), "Our words.")
				if shown := strings.Contains(page, "v0.1.0-beta.6"); shown != namesVersion(state) {
					t.Fatalf("%s: version shown: %v", state, shown)
				}
				if kind != kindProblem {
					wantNot(t, page, "Not a fault", "Fixed in version")
				}
				if got := !r.record(number).ClosedAt.IsZero(); got != closed[state] {
					t.Fatalf("%s closed: %v", state, got)
				}
				if got := strings.Contains(r.desk("/desk/r/"+number).Body.String(), "/draft"); got != (kind == kindProblem && state == "accepted") {
					t.Fatalf("%s %s: draft offered: %v", kind, state, got)
				}
			}
		}
	}
	// Anything else in the form or the link is a problem.
	odd, key := r.received(good("kind", "praise", "what", "an unknown kind"), nil)
	if r.record(odd).Kind != kindProblem {
		t.Fatal(r.record(odd).Kind)
	}
	want(t, r.get("/?kind=question").Body.String(), `value="question" id="k-question" checked`, `href="/tr/?kind=question"`)
	want(t, r.get("/?kind=%3Cb%3E").Body.String(), `value="problem" id="k-problem" checked`)
	if rec := r.get("/?lang=tr&kind=suggestion"); rec.Header().Get("Location") != "/tr/?kind=suggestion" {
		t.Fatal(rec.Header())
	}
	// Answered without an answer is refused; the kind can be corrected, with a state of the new kind.
	if rec := r.act("/desk/r/"+odd+"/save", "kind", "question", "state", "answered"); rec.Code != 400 {
		t.Fatal(rec.Code)
	}
	r.act("/desk/r/"+odd+"/save", "kind", "question", "state", "answered", "reply", "Like this.")
	want(t, r.status("tr", key).Body.String(), "Yanıtlandı", "Soru")
	// The filter, the refused form without scripts, and the notice's subject.
	page := r.desk("/desk?kind=question").Body.String()
	if want(t, page, odd, "of the kind question"); strings.Contains(page, "of the kind problem") || strings.Contains(page, "of the kind suggestion") {
		t.Fatal("the filter")
	}
	want(t, r.plain(good("kind", "suggestion", "what", "", "before", "typed before"), nil, header("Accept", "text/html")).Body.String(),
		`id="k-suggestion" checked`, "typed before")
	r.pass()
	subjects := ""
	for _, m := range r.mail.sent() {
		_, s, _ := parsed(t, m.data)
		subjects += s + "\n"
	}
	want(t, subjects, "(Problem)", "(Question)", "(Suggestion)")
}
