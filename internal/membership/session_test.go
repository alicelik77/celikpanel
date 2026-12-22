package membership

// Review of PR #361, finding 4: a request still in flight must not bring back a
// session that a sign-out ended meanwhile (PHP's session lock). Also session expiry.

import (
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

type signedIn struct {
	a      *apiServer
	client *http.Client
	cookie *http.Cookie
	csrf   string
}

func newJar() http.CookieJar { jar, _ := cookiejar.New(nil); return jar }

var csrfPattern = regexp.MustCompile(`name="csrf" value="([a-f0-9]{64})"`)

func (s *signedIn) page(t *testing.T, method, query string, form url.Values) (int, string) {
	t.Helper()
	var response *http.Response
	var err error
	if method == http.MethodPost {
		response, err = s.client.PostForm(s.a.url+"?"+query, form)
	} else {
		response, err = s.client.Get(s.a.url + "?" + query)
	}
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	raw, _ := io.ReadAll(response.Body)
	if m := csrfPattern.FindStringSubmatch(string(raw)); m != nil {
		s.csrf = m[1]
	}
	return response.StatusCode, string(raw)
}

func signIn(t *testing.T) *signedIn {
	t.Helper()
	a := newAPIServer(t)
	a.issueKey()
	jar, _ := cookiejar.New(nil)
	s := &signedIn{a: a, client: &http.Client{Jar: jar, Timeout: 30 * time.Second}}
	s.page(t, http.MethodGet, "action=login", nil)
	if _, body := s.page(t, http.MethodPost, "action=login", url.Values{"csrf": {s.csrf}, "email": {"api@example.com"},
		"password": {"api-test-password-123"}}); !strings.Contains(body, "Lisanslarınız") {
		t.Fatal("sign-in failed")
	}
	base, _ := url.Parse(a.url)
	for _, c := range jar.Cookies(base) {
		if c.Name == "celikpanel_member_dev" {
			s.cookie = c
		}
	}
	if s.cookie == nil {
		t.Fatal("no session cookie")
	}
	return s
}

// withCookie sends one request with exactly this session cookie (no jar).
func withCookie(t *testing.T, target string, cookie *http.Cookie, method string, form url.Values) string {
	t.Helper()
	var body io.Reader
	if form != nil {
		body = strings.NewReader(form.Encode())
	}
	request, _ := http.NewRequest(method, target, body)
	if form != nil {
		request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	request.AddCookie(cookie)
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }, Timeout: 30 * time.Second}
	response, err := client.Do(request)
	if err != nil {
		t.Error(err)
		return ""
	}
	defer response.Body.Close()
	raw, _ := io.ReadAll(response.Body)
	return string(raw)
}

func TestSignOutIsNotUndoneByARequestInFlight(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the session lock is flock; the service runs on Linux")
	}
	s := signIn(t)
	handler := s.a.handler
	held, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	handler.beforeSave = func() {
		fired := false
		once.Do(func() { fired = true })
		if fired {
			close(held)
			<-release
		}
	}
	csrf := s.csrf
	var wg sync.WaitGroup
	wg.Add(1)
	go func() { // request A: signed in, still running
		defer wg.Done()
		withCookie(t, s.a.url+"?action=home", s.cookie, http.MethodGet, nil)
	}()
	<-held
	signedOut := make(chan struct{})
	go func() { // request B: the member signs out with the same session
		withCookie(t, s.a.url+"?action=logout", s.cookie, http.MethodPost, url.Values{"csrf": {csrf}})
		close(signedOut)
	}()
	select {
	case <-signedOut:
		close(release) // let request A finish so the server can close, then fail
		wg.Wait()
		t.Fatal("the sign-out did not wait for the request in flight")
	case <-time.After(400 * time.Millisecond):
	}
	close(release)
	wg.Wait()
	<-signedOut
	handler.beforeSave = nil
	if body := withCookie(t, s.a.url+"?action=home", s.cookie, http.MethodGet, nil); !strings.Contains(body, "Hesabınıza giriş yapın") {
		t.Fatal("the old session is signed in again after the sign-out")
	}
}

// TestSecureCookieWorksOverTLS: for an https origin the session cookie is the __Host-
// one (Secure, HttpOnly, Path=/, SameSite=Lax), and a client over TLS keeps and returns it:
// a form posted with its CSRF value is read in the same session.
func TestSecureCookieWorksOverTLS(t *testing.T) {
	handler := testHandler(t, "https://account.example", func() string { return "8.8.8.8" })
	server := httptest.NewUnstartedServer(handler)
	server.StartTLS()
	defer server.Close()
	client := server.Client()
	client.Jar, _ = cookiejar.New(nil)
	client.Timeout = 30 * time.Second
	response, err := client.Get(server.URL + "/account/?action=login&lang=en")
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := io.ReadAll(response.Body)
	response.Body.Close()
	cookie := response.Header.Get("Set-Cookie")
	for _, part := range []string{"__Host-celikpanel_member=", "Path=/", "HttpOnly", "Secure", "SameSite=Lax"} {
		if !strings.Contains(cookie, part) {
			t.Fatalf("cookie %q lacks %s", cookie, part)
		}
	}
	csrf := csrfPattern.FindStringSubmatch(string(raw))[1]
	response, err = client.PostForm(server.URL+"/account/?action=login&lang=en", url.Values{"csrf": {csrf},
		"email": {"nobody@example.com"}, "password": {"wrong-password-123"}})
	if err != nil {
		t.Fatal(err)
	}
	raw, _ = io.ReadAll(response.Body)
	response.Body.Close()
	if !strings.Contains(string(raw), "The email or password is incorrect.") {
		t.Fatalf("the secure cookie did not come back over TLS: %s", raw)
	}
}

func TestExpiredSessionIsNotUsed(t *testing.T) {
	s := signIn(t)
	path := filepath.Join(s.a.handler.Sessions, "go-sess_"+s.cookie.Value)
	old := time.Now().Add(-13 * time.Hour)
	if err := os.Chtimes(path, old, old); err != nil {
		t.Fatal(err)
	}
	if body := withCookie(t, s.a.url+"?action=home", s.cookie, http.MethodGet, nil); !strings.Contains(body, "Hesabınıza giriş yapın") {
		t.Fatal("a session older than 12 hours was used")
	}
}

// The account page: another password ends every other session and keeps this one; signing out
// everywhere ends this one too; nobody else reaches the page.
func TestAccountPage(t *testing.T) {
	s := signIn(t)
	a := s.a
	jar, _ := cookiejar.New(nil)
	other := &signedIn{a: a, client: &http.Client{Jar: jar, Timeout: 30 * time.Second}}
	if _, body := other.page(t, http.MethodGet, "action=account", nil); !strings.Contains(body, "action=login") || strings.Contains(body, "new-password") {
		t.Fatal("a visitor sees the account page")
	}
	for _, action := range []string{"password", "sign-out-everywhere"} {
		if _, body := other.page(t, http.MethodPost, "action="+action, url.Values{"csrf": {other.csrf}, "password": {"api-test-password-123"}, "new-password": {"next-password-1"}}); !strings.Contains(body, "role=\"alert\"") {
			t.Fatalf("%s by a visitor", action)
		}
	}
	login := func(password string) string {
		_, body := other.page(t, http.MethodPost, "action=login", url.Values{"csrf": {other.csrf}, "email": {"api@example.com"}, "password": {password}})
		return body
	}
	if !strings.Contains(login("api-test-password-123"), "Lisanslarınız") {
		t.Fatal("second sign-in")
	}
	if _, body := s.page(t, http.MethodGet, "action=home", nil); !strings.Contains(body, `href="?action=account"`) {
		t.Fatal("no link to the account page")
	}
	_, body := s.page(t, http.MethodGet, "action=account", nil)
	if strings.Count(body, `type="password"`) != 2 || !strings.Contains(body, `minlength="8"`) || !strings.Contains(body, "api@example.com") {
		t.Fatalf("account page: %s", body)
	}
	change := func(csrf, present, next string) string {
		_, body := s.page(t, http.MethodPost, "action=password", url.Values{"csrf": {csrf}, "password": {present}, "new-password": {next}})
		return body
	}
	if body := change("wrong", "api-test-password-123", "next-password-1"); !strings.Contains(body, "Oturumunuz yenilendi") {
		t.Fatal("a change without the page's own token")
	}
	if body := change(s.csrf, "wrong", "next-password-1"); !strings.Contains(body, "doğru değil") || !strings.Contains(body, `name="new-password"`) {
		t.Fatal("a wrong present password")
	}
	cookie := func() string { return s.client.Jar.Cookies(must(url.Parse(a.url)))[0].Value }
	before := cookie()
	if body := change(s.csrf, "api-test-password-123", "next-password-1"); !strings.Contains(body, "Parolanız değiştirildi") || !strings.Contains(body, `name="new-password"`) {
		t.Fatalf("the change: %s", body)
	}
	if cookie() == before {
		t.Fatal("the session id is the same after the change")
	}
	if _, body := other.page(t, http.MethodGet, "action=home", nil); strings.Contains(body, "Lisanslarınız") {
		t.Fatal("the other session goes on")
	}
	if !strings.Contains(login("next-password-1"), "Lisanslarınız") {
		t.Fatal("the new password")
	}
	if _, body := s.page(t, http.MethodPost, "action=sign-out-everywhere", url.Values{"csrf": {s.csrf}}); !strings.Contains(body, "Bütün oturumlar kapatıldı") {
		t.Fatal("no word about signing out")
	}
	for name, one := range map[string]*signedIn{"this": s, "the other": other} {
		if _, body := one.page(t, http.MethodGet, "action=home", nil); strings.Contains(body, "Lisanslarınız") {
			t.Fatalf("%s session goes on", name)
		}
	}
}
