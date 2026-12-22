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
			_ = h.s.RequestToken(email, "reset")
			h.deliver()
			_ = h.s.Register(email)
			_ = h.s.RequestToken(email, "verify")
			_ = h.s.RequestToken("nobody@example.com", "reset")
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
			if err := h.s.RequestToken(email, "reset"); err != nil {
				t.Fatalf("minute %d: the member asks for a new password: %v", minute, err)
			}
			// lastMail is the newest mail with a link in the member's mailbox.
			if err := h.s.ConsumeToken(h.lastMail().Token, "reset", "locked-password-0"); err != nil {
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
		if err := h.s.RequestToken(email, "reset"); err != nil { // no such account yet
			t.Fatal(err)
		}
	}
	h.member(email, "later-password-1")
	sent := h.s.send
	answers := []error{errors.New("away"), errMailRefused}
	for i := range 6 {
		h.sendWith(func(string, string, string) error { return answers[i%2] })
		if err := h.s.RequestToken(email, "reset"); err != nil {
			t.Fatal(err)
		}
		h.deliver()
	}
	h.sendWith(sent)
	for i := range 5 {
		if err := h.s.RequestToken(email, "reset"); err != nil {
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
		if err := h.s.Register(fmt.Sprintf("name+%d@example.com", i)); errors.Is(err, ErrSignUpClosed) {
			closed++
		} else if err != nil {
			t.Fatal(err)
		}
	}
	if n := h.sentTo("", "verify"); n != 3 || closed != 30-strangerMailsPerHour {
		t.Fatalf("%d mails into one mailbox, %d refused", n, closed)
	}
	h.now += 3600
	if err := h.s.Register("other@example.com"); err != nil {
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
	if err := h.s.ConsumeToken(strings.Repeat("a", 64), "reset", "any-password-1"); !errors.Is(err, ErrInvalidToken) {
		t.Fatal(err)
	}
	if err := h.s.Register("work@example.com"); err != nil {
		t.Fatal(err)
	}
	token := h.lastMail().Token
	if err := h.s.ConsumeToken(token, "reset", "any-password-1"); !errors.Is(err, ErrInvalidToken) {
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
	if err := h.s.ConsumeToken(token, "verify", "any-password-1"); err != nil {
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
		func(p string) error { _, err := h.s.ChangePassword(m.ID, p, "another-password-1"); return err },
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
