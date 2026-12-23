package membership

// The attacks of the independent review of PR #532, as it described them.

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func (h *serviceHarness) sentTo(email, purpose string) (n int) {
	h.t.Helper()
	h.deliver()
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, m := range h.mail {
		if (email == "" || m.Email == email) && m.Purpose == purpose {
			n++
		}
	}
	return n
}

// Finding 1: many requests with one member's cookie at once. They wait without a thread, only a
// few of them, not for long, and nothing of the waiting is left.
func TestManyRequestsWithOneCookieAtOnce(t *testing.T) {
	s := signIn(t)
	h := s.a.handler
	address := atomic.Int64{}
	h.RemoteAddr = func(*http.Request) string { return fmt.Sprintf("2001:db8:0:%x::1", address.Add(1)%4) }
	held, release := make(chan struct{}), make(chan struct{})
	letGo := sync.OnceFunc(func() { close(release) })
	defer letGo() // a failed test must not leave the server waiting
	var once sync.Once
	h.beforeSave = func() {
		first := false
		once.Do(func() { first = true })
		if first {
			close(held)
			<-release
		}
	}
	get := func() int {
		request, _ := http.NewRequest(http.MethodGet, s.a.url+"?action=home", nil)
		request.AddCookie(s.cookie)
		response, err := http.DefaultClient.Do(request)
		if err != nil {
			t.Error(err)
			return 0
		}
		response.Body.Close()
		return response.StatusCode
	}
	first := make(chan int, 1)
	go func() { first <- get() }()
	<-held
	start := time.Now()
	var mu sync.Mutex
	got, waited := map[int]int{}, 0
	var wg sync.WaitGroup
	for range 370 {
		wg.Go(func() {
			status := get()
			mu.Lock()
			if time.Since(start) >= sessionWait {
				waited++
			}
			got[status]++
			mu.Unlock()
		})
	}
	wg.Wait() // while the first one still holds the session
	if got[http.StatusServiceUnavailable] != 370 {
		t.Fatalf("answers while the session is held: %v", got)
	}
	if took := time.Since(start); waited != sessionQueue || took > sessionWait+5*time.Second {
		t.Fatalf("%d waited, answered after %v", waited, took)
	}
	letGo()
	if status := <-first; status != 200 {
		t.Fatalf("the first request: %d", status)
	}
	if status := get(); status != 200 {
		t.Fatalf("the member afterwards: %d", status)
	}
	h.sessions.mu.Lock()
	defer h.sessions.mu.Unlock()
	if len(h.sessions.held) != 0 {
		t.Fatalf("%d locks kept", len(h.sessions.held))
	}
}

// Finding 3: a visitor leaves no file, whatever he sends; signing in makes one, signing out
// removes it, and ended ones are removed.
func TestVisitorsLeaveNoSessionFile(t *testing.T) {
	a := newAPIServer(t)
	a.issueKey()
	turn := 0
	a.handler.RemoteAddr = func(*http.Request) string { turn++; return fmt.Sprintf("2001:db8:1:%x::1", turn/50) }
	files := func() int {
		t.Helper()
		return len(must(os.ReadDir(a.handler.Sessions)))
	}
	for i := range 200 {
		v := &signedIn{a: a, client: &http.Client{Timeout: 30 * time.Second, Jar: newJar()}}
		if status, _ := v.page(t, http.MethodGet, "action=login", nil); status != 200 {
			t.Fatal(status)
		}
		if i%20 == 0 {
			if _, body := v.page(t, http.MethodPost, "action=login", url.Values{"csrf": {v.csrf}, "email": {"nobody@example.com"}, "password": {"wrong"}}); !strings.Contains(body, "doğru değil") {
				t.Fatalf("the visitor's form was not read: %s", body)
			}
		}
	}
	if n := files(); n != 0 {
		t.Fatalf("%d files after 200 visitors", n)
	}
	member := &signedIn{a: a, client: &http.Client{Timeout: 30 * time.Second, Jar: newJar()}}
	login := func() {
		t.Helper()
		member.page(t, http.MethodGet, "action=login", nil)
		if _, body := member.page(t, http.MethodPost, "action=login", url.Values{"csrf": {member.csrf}, "email": {"api@example.com"}, "password": {"api-test-password-123"}}); !strings.Contains(body, "Lisanslarınız") {
			t.Fatal("sign-in")
		}
	}
	login()
	if n := files(); n != 1 {
		t.Fatalf("%d files after one sign-in", n)
	}
	member.page(t, http.MethodPost, "action=logout", url.Values{"csrf": {member.csrf}})
	if n := files(); n != 0 {
		t.Fatalf("%d files after signing out", n)
	}
	for _, name := range []string{"go-sess_old", ".go-sess-tmp-old", "keep"} {
		path := filepath.Join(a.handler.Sessions, name)
		if err := os.WriteFile(path, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		// The files are made old, not the clock moved: a session is also as old as its file, and the
		// system dates a new file by its own clock.
		old := time.Now().Add(-(sessionLifetime + 1) * time.Second)
		if err := os.Chtimes(path, old, old); err != nil {
			t.Fatal(err)
		}
	}
	a.handler.sessions.mu.Lock()
	a.handler.sessions.swept -= sessionSweep
	a.handler.sessions.mu.Unlock()
	login()
	if n := files(); n != 2 { // the member's and "keep"
		t.Fatalf("%d files after the clean-up", n)
	}
}

// What a visitor's cookie says is believed only as this program signed it, for a while.
func TestAVisitorsCookie(t *testing.T) {
	var k, other sessions
	made, member := int64(1_000_000), int64(1)
	cookie := must(k.visitorCookie(sessionData{Created: &made, CSRF: "value", Notice: "mail_sent"}))
	if data, ok := k.readVisitor(cookie, made+visitorLifetime-1); !ok || data.CSRF != "value" || data.Notice != "mail_sent" {
		t.Fatalf("%v %v", data, ok)
	}
	forged := must(other.visitorCookie(sessionData{Created: &made, CSRF: "value", Member: &member}))
	body, _, _ := strings.Cut(forged, ".")
	_, signature, _ := strings.Cut(cookie, ".")
	for what, value := range map[string]string{"none": "", "no signature": body, "another program's": forged, "another body": body + "." + signature, "an empty signature": body + "."} {
		if _, ok := k.readVisitor(value, made); ok {
			t.Errorf("%s was believed", what)
		}
	}
	if _, ok := k.readVisitor(cookie, made+visitorLifetime); ok {
		t.Error("an old one was believed")
	}
}

// Finding 2: an outsider pauses a member's sign-in and uses up his reset mails, again and again.
// At every moment the member has a link that works or gets one for the asking.
func TestAnOutsiderCannotLockAMemberOut(t *testing.T) {
	h := newHarness(t)
	const email = "locked@example.com"
	h.member(email, "locked-password-0")
	outsider, start := 0, h.now
	attack := func() {
		for i := range maxWrongPasswords + 5 {
			if i%5 == 0 {
				outsider++
			}
			if h.now == start {
				_, _ = h.s.Login(email, "wrong", fmt.Sprintf("2001:db8:0:%x::1", outsider))
			} else { // later the count alone, without the password work of each try
				_ = h.s.Limit(wrongPasswords+email, maxWrongPasswords, wrongPasswordWindow)
			}
		}
		for range 5 {
			_ = h.s.RequestToken(email, "reset", "tr")
			h.deliver()
			_ = h.s.Register(email, "tr")
			_ = h.s.RequestToken(email, "verify", "tr")
			_ = h.s.RequestToken("nobody@example.com", "reset", "tr")
			h.deliver()
		}
	}
	for minute := range 180 {
		attack()
		// A member who has not looked at his mail yet: a link in it works at every moment.
		if h.count("SELECT COUNT(*) FROM tokens WHERE purpose='reset' AND expires>$1", h.now) != 1 {
			t.Fatalf("minute %d: no link in the member's mailbox works", minute)
		}
		if minute > 90 && minute%7 == 6 {
			if _, err := h.s.Login(email, "locked-password-0", "9.9.9.9"); !errors.Is(err, ErrSignInPaused) {
				t.Fatalf("minute %d: the attack does not pause the account: %v", minute, err)
			}
			if err := h.s.RequestToken(email, "reset", "tr"); err != nil {
				t.Fatalf("minute %d: the member asks for a new password: %v", minute, err)
			}
			// lastMail is the newest mail with a link in the member's mailbox.
			if err := h.s.ConsumeToken(h.lastMail().Token, "reset", "locked-password-0", "8.8.8.8", "tr"); err != nil {
				t.Fatalf("minute %d: no link in the mailbox works: %v", minute, err)
			}
			if _, err := h.s.Login(email, "locked-password-0", "9.9.9.9"); err != nil {
				t.Fatalf("minute %d: signing in with the new password: %v", minute, err)
			}
		}
		h.now += 60
	}
	// Three in half an hour, and three more after each of the member's own new passwords.
	if n := h.sentTo(email, "reset"); n > 3*7+3*13 {
		t.Fatalf("%d reset mails in three hours", n)
	}
}

// Requests that send nothing use up nothing.
func TestOnlySentMailsCount(t *testing.T) {
	h := newHarness(t)
	const email = "later@example.com"
	for range 5 {
		if err := h.s.RequestToken(email, "reset", "tr"); err != nil { // no such account yet
			t.Fatal(err)
		}
	}
	h.member(email, "later-password-1")
	sent := h.s.send
	answers := []error{errors.New("away"), errMailRefused}
	for i := range 6 {
		h.sendWith(func(string, string, string, string) error { return answers[i%2] })
		if err := h.s.RequestToken(email, "reset", "tr"); err != nil {
			t.Fatal(err)
		}
		h.deliver()
	}
	h.sendWith(sent)
	for i := range 5 {
		if err := h.s.RequestToken(email, "reset", "tr"); err != nil {
			t.Fatal(err)
		}
		if got, want := h.sentTo(email, "reset"), min(i+1, 3); got != want {
			t.Fatalf("request %d: %d mails, want %d", i+1, got, want)
		}
	}
}

// Finding 4: name+1@, name+2@, ... are one mailbox.
func TestManyNamesOfOneMailbox(t *testing.T) {
	h := newHarness(t)
	closed := 0
	for i := range 30 {
		if err := h.s.Register(fmt.Sprintf("name+%d@example.com", i), "tr"); errors.Is(err, ErrSignUpClosed) {
			closed++
		} else if err != nil {
			t.Fatal(err)
		}
	}
	if n := h.sentTo("", "verify"); n != 3 || closed != 30-strangerMailsPerHour {
		t.Fatalf("%d mails into one mailbox, %d refused", n, closed)
	}
	h.now += 3600
	if err := h.s.Register("other@example.com", "tr"); err != nil {
		t.Fatal(err)
	}
	if n := h.sentTo("other@example.com", "verify"); n != 1 {
		t.Fatal("another mailbox waits for this one")
	}
	for in, want := range map[string]string{"a@example.com": "a", "a+b+c@example.com": "a", "+b@example.com": "+b"} {
		if bucket, _, _ := mailLimit("verify", in); bucket != "verify-mail:"+want+"@example.com" {
			t.Errorf("%s counts as %s", in, bucket)
		}
	}
}

// Finding 5: the bound server itself, called from its other address family, is asked to try again
// and is never refused; everything else keeps its answer.
func TestTheOtherAddressFamily(t *testing.T) {
	const four, six = "8.8.8.8", "2606:4700::1111"
	a := newAPIServer(t)
	from := four
	a.handler.RemoteAddr = func(*http.Request) string { return from }
	server, another := strings.Repeat("a", 64), strings.Repeat("b", 64)
	_, s := a.issueKey()
	member := must(s.Login("api@example.com", "api-test-password-123", four))
	for _, bound := range []string{four, six} {
		licence := must(s.Issue(member.ID))
		envelope := must(s.Activate(licence.Key, server, "a.example.com", bound))
		ask := func(server, token, address string) (int, string) {
			from = address
			status, _, body := a.call(http.MethodPost, "refresh", "application/json",
				[]byte(fmt.Sprintf(`{"license_id":%q,"server_id":%q,"activation_token":%q}`, licence.ID, server, token)))
			return status, body
		}
		other, sameFamily := six, "9.9.9.9"
		if bound == six {
			other, sameFamily = four, "2606:4700::2222"
		}
		for _, c := range []struct {
			what, server, token, address string
			status                       int
			body                         string
		}{
			{"the other family", server, envelope.ActivationToken, other, 503, `{"error":"service_unavailable"}`},
			{"another address of its family", server, envelope.ActivationToken, sameFamily, 400, `{"error":"license_in_use"}`},
			{"the other family, a wrong token", server, strings.Repeat("0", 64), other, 400, `{"error":"invalid_activation"}`},
			{"the other family, another server", another, envelope.ActivationToken, other, 400, `{"error":"invalid_activation"}`},
			{"its own address again", server, envelope.ActivationToken, bound, 200, ""},
		} {
			if status, body := ask(c.server, c.token, c.address); status != c.status || c.body != "" && body != c.body {
				t.Fatalf("bound to %s, %s: %d %s", bound, c.what, status, body)
			}
		}
		if _, err := s.Activate(licence.Key, server, "a.example.com", other); !errors.Is(err, ErrLicenseInUse) {
			t.Fatalf("the key typed in again from the other family: %v", err)
		}
	}
}

// Finding 6: neither a link that is not ours nor a sign-up costs password work.
func TestNoPasswordWorkForStrangers(t *testing.T) {
	h := newHarness(t)
	work := 0
	passwordWorkHook = func() { work++ }
	defer func() { passwordWorkHook = nil }()
	if err := h.s.ConsumeToken(strings.Repeat("a", 64), "reset", "any-password-1", "8.8.8.8", "tr"); !errors.Is(err, ErrInvalidToken) {
		t.Fatal(err)
	}
	if err := h.s.Register("work@example.com", "tr"); err != nil {
		t.Fatal(err)
	}
	token := h.lastMail().Token
	if err := h.s.ConsumeToken(token, "reset", "any-password-1", "8.8.8.8", "tr"); !errors.Is(err, ErrInvalidToken) {
		t.Fatal(err)
	}
	if work != 0 {
		t.Fatalf("%d times", work)
	}
	// The unconfirmed account answers a sign-in like an address without one, after the same work.
	for i, address := range []string{"work@example.com", "nobody@example.com"} {
		for _, password := range []string{"any-password-1", noPassword, ""} {
			if _, err := h.s.Login(address, password, "8.8.8.8"); !errors.Is(err, ErrInvalidLogin) {
				t.Fatal(err)
			}
		}
		if work != 3*(i+1) {
			t.Fatalf("%s: %d times", address, work)
		}
	}
	if err := h.s.ConsumeToken(token, "verify", "any-password-1", "8.8.8.8", "tr"); err != nil {
		t.Fatal(err)
	}
}

// Finding 7: the ten tries at the member's password are shared by every form that asks for it.
func TestOneLimitForEveryPasswordForm(t *testing.T) {
	h := newHarness(t)
	const password = "shared-password-1"
	m := h.member("shared@example.com", password)
	l := must(h.s.Issue(m.ID))
	forms := []func(string) error{
		func(p string) error { _, err := h.s.Reveal(m.ID, l.ID, p); return err },
		func(p string) error { return h.s.Release(m.ID, l.ID, p) },
		func(p string) error { return h.s.Remove(m.ID, l.ID, p) },
		func(p string) error { _, err := h.s.Rotate(m.ID, l.ID, p); return err },
		func(p string) error { return h.s.Renew(m.ID, l.ID, p) },
		func(p string) error { _, err := h.s.ChangePassword(m.ID, p, "another-password-1", "tr"); return err },
	}
	for i := range 10 {
		if err := forms[i%len(forms)]("wrong"); !errors.Is(err, ErrInvalidLogin) {
			t.Fatalf("try %d: %v", i, err)
		}
	}
	for i, form := range forms {
		if err := form(password); !errors.Is(err, ErrRateLimited) {
			t.Fatalf("form %d after ten wrong ones: %v", i, err)
		}
	}
	h.now += 900
	if _, err := h.s.Reveal(m.ID, l.ID, password); err != nil {
		t.Fatalf("after the pause: %v", err)
	}
}

// Second review, 1: one customer's /48 has 65536 networks of /64, and all of them together get 120
// forms in 15 minutes; a page view costs him nothing of it, and others are not touched.
func TestFormsPerLargeNetwork(t *testing.T) {
	a := newAPIServer(t)
	from := ""
	a.handler.RemoteAddr = func(*http.Request) string { return from }
	work := atomic.Int64{}
	passwordWorkHook = func() { work.Add(1) }
	defer func() { passwordWorkHook = nil }()
	try := func(address, email string) string {
		from = address
		v := &signedIn{a: a, client: &http.Client{Timeout: 30 * time.Second, Jar: newJar()}}
		v.page(t, http.MethodGet, "action=login", nil)
		_, body := v.page(t, http.MethodPost, "action=login", url.Values{"csrf": {v.csrf}, "email": {email}, "password": {"wrong"}})
		return body
	}
	for i := range 119 { // without an address to look up, so without password work: the test is quicker
		try(fmt.Sprintf("2001:db8:5:%x::1", i), "nobody")
	}
	for i, want := range []bool{true, false} {
		if answered := strings.Contains(try(fmt.Sprintf("2001:db8:5:ff0%d::1", i), "nobody@example.com"), "doğru değil"); answered != want {
			t.Fatalf("form %d of the /48: answered %v", 120+i, answered)
		}
	}
	if n := work.Load(); n != 1 {
		t.Fatalf("password work %d times", n)
	}
	for _, address := range []string{"2001:db8:6::1", "8.8.8.8"} {
		if !strings.Contains(try(address, "nobody@example.com"), "doğru değil") {
			t.Fatalf("%s pays for the other network", address)
		}
	}
}

// Second review, 2: the time of an answer does not show whether the address has an account.
func TestAnswersThatMayOweAMailTakeTheirTime(t *testing.T) {
	a := newAPIServer(t)
	a.handler.Service.send = func(string, string, string, string) error { return nil }
	a.issueKey()
	v := &signedIn{a: a, client: &http.Client{Timeout: 30 * time.Second, Jar: newJar(),
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
	v.page(t, http.MethodGet, "action=forgot", nil)
	for _, action := range []string{"forgot", "resend", "register"} {
		for _, email := range []string{"api@example.com", "nobody@example.com", "not an address"} {
			start := time.Now()
			v.page(t, http.MethodPost, "action="+action, url.Values{"csrf": {v.csrf}, "email": {email}, "terms": {"yes"}})
			if took := time.Since(start); took < mailAnswer {
				t.Errorf("%s for %s answered after %v", action, email, took)
			}
		}
	}
	// It waits with nothing in its hands: another request of the same member goes on meanwhile.
	s := signIn(t)
	s.a.handler.Service.send = func(string, string, string, string) error { return nil }
	left, done := make(chan struct{}), atomic.Bool{}
	s.a.handler.beforeSave = func() { done.Store(true) }
	go func() {
		withCookie(t, s.a.url+"?action=forgot", s.cookie, http.MethodPost, url.Values{"csrf": {s.csrf}, "email": {"nobody@example.com"}})
		close(left)
	}()
	for {
		select {
		case <-left:
			t.Fatal("the session was held until the answer")
		default:
		}
		s.a.handler.sessions.mu.Lock()
		held := len(s.a.handler.sessions.held)
		s.a.handler.sessions.mu.Unlock()
		if done.Load() && held == 0 {
			break
		}
		time.Sleep(time.Millisecond)
	}
	<-left
}

// Second review, 3: ten wrong tries of the member himself do not stand in the way of the password he
// then chooses by mail, from where he is; another address's own tries stay counted.
func TestANewPasswordWorksWhereItWasChosen(t *testing.T) {
	h := newHarness(t)
	const email = "forgetful@example.com"
	h.member(email, "first-password-1")
	for _, from := range []string{"8.8.8.8", "9.9.9.9"} {
		for range 10 {
			_, _ = h.s.Login(email, "wrong", from)
		}
	}
	if err := h.s.RequestToken(email, "reset", "tr"); err != nil {
		t.Fatal(err)
	}
	if err := h.s.ConsumeToken(h.lastMail().Token, "reset", "second-password-2", "8.8.8.8", "tr"); err != nil {
		t.Fatal(err)
	}
	if _, err := h.s.Login(email, "second-password-2", "8.8.8.8"); err != nil {
		t.Fatalf("the member with his new password: %v", err)
	}
	if _, err := h.s.Login(email, "second-password-2", "9.9.9.9"); !errors.Is(err, ErrRateLimited) {
		t.Fatalf("the other address: %v", err)
	}
}

// Second review, 4: a form sent twice. The second one waits, finds that the first moved the session
// to a new id, and says nothing about cookies, so the browser stays signed in. A cookie whose session
// ended before is replaced as ever.
func TestAFormSentTwiceKeepsTheMemberSignedIn(t *testing.T) {
	for _, moment := range []string{"while the password is checked", "after the old id is gone"} {
		t.Run(moment, func(t *testing.T) { formSentTwice(t, moment == "after the old id is gone") })
	}
}

func formSentTwice(t *testing.T, late bool) {
	s := signIn(t)
	h := s.a.handler
	held, release := make(chan struct{}), make(chan struct{})
	letGo := sync.OnceFunc(func() { close(release) })
	defer letGo()
	hold := sync.OnceFunc(func() { close(held); <-release })
	if late {
		h.beforeSave = hold
	} else {
		passwordWorkHook = hold
		defer func() { passwordWorkHook = nil }()
	}
	send := func() []*http.Cookie {
		form := url.Values{"csrf": {s.csrf}, "password": {"api-test-password-123"}, "new-password": {"next-password-1"}}
		request, _ := http.NewRequest(http.MethodPost, s.a.url+"?action=password", strings.NewReader(form.Encode()))
		request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		request.AddCookie(s.cookie)
		response, err := (&http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}).Do(request)
		if err != nil {
			t.Error(err)
			return nil
		}
		response.Body.Close()
		return response.Cookies()
	}
	first, second := make(chan []*http.Cookie, 1), make(chan []*http.Cookie, 1)
	go func() { first <- send() }()
	<-held
	go func() { second <- send() }()
	for end := time.Now().Add(3 * time.Second); ; time.Sleep(time.Millisecond) {
		h.sessions.mu.Lock()
		l := h.sessions.held[s.cookie.Value]
		waiting := l != nil && l.users == 2
		h.sessions.mu.Unlock()
		if waiting {
			break
		}
		if time.Now().After(end) {
			letGo()
			t.Fatalf("the second request did not wait: %v", <-second)
		}
	}
	letGo()
	moved := <-first
	if len(moved) != 1 || !sessionID.MatchString(moved[0].Value) {
		t.Fatalf("the first answer's cookie: %v", moved)
	}
	if cookies := <-second; len(cookies) != 0 {
		t.Fatalf("the second answer's cookie: %v", cookies)
	}
	h.beforeSave = nil
	if body := withCookie(t, s.a.url+"?action=home", moved[0], http.MethodGet, nil); !strings.Contains(body, "Lisanslarınız") {
		t.Fatal("the member is signed out")
	}
	old := &signedIn{a: s.a, client: &http.Client{Timeout: 30 * time.Second, Jar: newJar()}}
	old.client.Jar.SetCookies(must(url.Parse(s.a.url)), []*http.Cookie{{Name: s.cookie.Name, Value: s.cookie.Value, Path: "/"}}) // ended long before
	old.page(t, http.MethodGet, "action=login", nil)
	if _, body := old.page(t, http.MethodPost, "action=login", url.Values{"csrf": {old.csrf}, "email": {"api@example.com"}, "password": {"next-password-1"}}); !strings.Contains(body, "Lisanslarınız") {
		t.Fatal("no sign-in with an old cookie")
	}
}
