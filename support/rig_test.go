package support

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"html"
	"io"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net/http"
	"net/http/httptest"
	"net/mail"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

const (
	testHost     = "support.example.test"
	testPassword = "sınama1"
	mailbox      = "support@example.test"
	operator     = "operator@example.test"
)

type clock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *clock) now() time.Time { c.mu.Lock(); defer c.mu.Unlock(); return c.t }
func (c *clock) add(d time.Duration) {
	c.mu.Lock()
	c.t = c.t.Add(d)
	c.mu.Unlock()
}

type safeBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *safeBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}
func (s *safeBuffer) String() string { s.mu.Lock(); defer s.mu.Unlock(); return s.b.String() }

// scriptMailer takes messages in memory, or fails while err is set.
type scriptMailer struct {
	mu   sync.Mutex
	err  error
	msgs []fakeMessage
}

func (m *scriptMailer) Send(from, to string, msg []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.err != nil {
		return m.err
	}
	m.msgs = append(m.msgs, fakeMessage{from: from, to: []string{to}, data: string(msg)})
	return nil
}

func (m *scriptMailer) fail(stage string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.err = nil; stage != "" {
		m.err = fail(stage, errors.New("the server's own words with ayse@example.test"))
	}
}

func (m *scriptMailer) sent() []fakeMessage {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]fakeMessage(nil), m.msgs...)
}

type rig struct {
	t      *testing.T
	srv    *Server
	mail   *scriptMailer
	log    *safeBuffer
	h      http.Handler
	clk    *clock
	cfg    Config
	cookie []*http.Cookie
	token  string
}

func newRig(t *testing.T, edit func(*Config)) *rig {
	t.Helper()
	c := Config{Listen: "127.0.0.1:0", Address: "https://" + testHost, To: operator, SMTPUser: mailbox, SMTPPassword: "a mailbox secret",
		SMTPTLSName: "mail.example.test", DeskPassword: testPassword, DataDir: filepath.Join(t.TempDir(), "data")}
	defaultLimits(&c)
	c.WorkParts, c.WorkBits = 2, 4 // the real size has a test of its own
	if edit != nil {
		edit(&c)
	}
	r := &rig{t: t, cfg: c, mail: &scriptMailer{}, clk: &clock{t: time.Date(2026, 12, 22, 10, 0, 0, 0, time.UTC)}, log: &safeBuffer{}}
	r.restart()
	return r
}

// restart is the program stopped and started again on the same folder: nothing of its memory is left.
func (r *rig) restart() {
	r.t.Helper()
	srv, err := newServer(r.cfg, r.mail, newEventLog(r.log))
	if err != nil {
		r.t.Fatal(err)
	}
	srv.now, r.srv = r.clk.now, srv
	srv.start()
	r.h = srv.routes()
	r.cookie, r.token = nil, ""
}

func (r *rig) pass() { r.srv.pass(context.Background()) }

type mod func(*http.Request)

func from(ip string) mod {
	return func(r *http.Request) { r.Header.Set("X-Forwarded-For", ip) }
}
func asJSON(r *http.Request) { r.Header.Set("Accept", "application/json") }
func header(k, v string) mod { return func(r *http.Request) { r.Header.Set(k, v) } }

func (r *rig) do(method, path string, body io.Reader, mods ...mod) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, "https://"+testHost+path, body)
	req.Host = testHost
	req.RemoteAddr = "127.0.0.1:40000"
	req.Header.Set("X-Forwarded-For", "203.0.113.7")
	if method == http.MethodPost {
		req.Header.Set("Origin", "https://"+testHost)
	}
	for _, m := range mods {
		m(req)
	}
	rec := httptest.NewRecorder()
	r.h.ServeHTTP(rec, req)
	return rec
}

func (r *rig) get(path string, mods ...mod) *httptest.ResponseRecorder {
	return r.do("GET", path, nil, mods...)
}

func (r *rig) post(path string, v url.Values, mods ...mod) *httptest.ResponseRecorder {
	return r.do("POST", path, strings.NewReader(v.Encode()), append([]mod{header("Content-Type", "application/x-www-form-urlencoded")}, mods...)...)
}

type fields map[string]string

func good(pairs ...string) fields {
	f := fields{"lang": "en", "t": "5000", "leave_empty": "", "system": "ubuntu2604", "version": "v0.1.0-beta.5", "email": "ayse@example.test",
		"what": "The mail page stays empty after I add a mailbox.\r\nI expected the new mailbox in the list.", "before": "Mail, then Add", "screen": "Error 17"}
	for i := 0; i < len(pairs); i += 2 {
		f[pairs[i]] = pairs[i+1]
	}
	return f
}

func multipartBody(f fields, pictures ...[]byte) (string, *bytes.Buffer) {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	for k, v := range f {
		_ = w.WriteField(k, v)
	}
	for _, p := range pictures {
		part, _ := w.CreateFormFile("picture", `../../evil".php`)
		_, _ = part.Write(p)
	}
	_ = w.Close()
	return w.FormDataContentType(), &buf
}

// plain sends a form without a ticket, as a browser without scripts does.
func (r *rig) plain(f fields, pictures [][]byte, mods ...mod) *httptest.ResponseRecorder {
	kind, body := multipartBody(f, pictures...)
	return r.do("POST", "/report", body, append([]mod{header("Content-Type", kind), asJSON}, mods...)...)
}

func (r *rig) ticket() (ticket, work string) {
	r.t.Helper()
	rec := r.do("POST", "/ticket", nil)
	var a struct {
		Ticket, Nonce string
		Parts, Bits   int
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &a); err != nil || rec.Code != 200 {
		r.t.Fatalf("ticket: %d %s", rec.Code, rec.Body)
	}
	return a.Ticket, solveWork(a.Nonce, a.Parts, a.Bits)
}

func solveWork(nonce string, parts, bits int) string {
	var out []string
	for i := range parts {
		n := uint64(0)
		for zeroBits(workHash(nonce, i, n)) < bits {
			n++
		}
		out = append(out, strconv.FormatUint(n, 10))
	}
	return strings.Join(out, ",")
}

// send sends a form as the page's script does.
func (r *rig) send(f fields, pictures [][]byte, mods ...mod) *httptest.ResponseRecorder {
	r.t.Helper()
	g := fields{}
	for k, v := range f {
		g[k] = v
	}
	g["ticket"], g["work"] = r.ticket()
	return r.plain(g, pictures, mods...)
}

// received sends a form that must be received; it returns the number and the status key.
func (r *rig) received(f fields, pictures [][]byte, mods ...mod) (number, key string) {
	r.t.Helper()
	a := expect(r.t, r.send(f, pictures, mods...), 200, "received", "", "")
	return a.Number, a.Link[strings.IndexByte(a.Link, '#')+1:]
}

func expect(t *testing.T, rec *httptest.ResponseRecorder, status int, outcome, reason, field string) answer {
	t.Helper()
	var a answer
	if err := json.Unmarshal(rec.Body.Bytes(), &a); err != nil {
		t.Fatalf("%d %q: %v", rec.Code, rec.Body, err)
	}
	if rec.Code != status || a.Outcome != outcome || a.Reason != reason || a.Field != field {
		t.Fatalf("got %d %+v, want %d %s/%s field %q", rec.Code, a, status, outcome, reason, field)
	}
	if a.OK != (outcome == "received") || a.OK != numberPattern.MatchString(a.Number) {
		t.Fatalf("ok=%v number=%q for %s", a.OK, a.Number, outcome)
	}
	if !a.OK && (a.Text == "" || strings.Contains(a.Text, "{") || strings.HasPrefix(a.Text, "reason.")) {
		t.Fatalf("no words for %s: %q", reason, a.Text)
	}
	return a
}

func decodeAnswer(rec *httptest.ResponseRecorder) (a answer) {
	_ = json.Unmarshal(rec.Body.Bytes(), &a)
	return a
}

func (r *rig) status(lang, key string, pairs ...string) *httptest.ResponseRecorder {
	v := url.Values{"key": {key}}
	for i := 0; i < len(pairs); i += 2 {
		v.Set(pairs[i], pairs[i+1])
	}
	return r.post(r.cfg.statusPath(lang), v, header("Origin", "null"))
}

func (r *rig) record(number string) *report {
	r.t.Helper()
	data, err := os.ReadFile(filepath.Join(r.cfg.DataDir, "reports", number, reportFile))
	if err != nil {
		r.t.Fatal(err)
	}
	var rec report
	if err := json.Unmarshal(data, &rec); err != nil {
		r.t.Fatal(err)
	}
	return &rec
}

// everything is every byte the program keeps, names included.
func (r *rig) everything() string {
	var b strings.Builder
	_ = filepath.WalkDir(r.cfg.DataDir, func(name string, d os.DirEntry, err error) error {
		b.WriteString(name + "\n")
		if err == nil && !d.IsDir() {
			data, _ := os.ReadFile(name)
			b.Write(data)
		}
		return nil
	})
	return b.String()
}

func (r *rig) reports() []string {
	list, _ := filepath.Glob(filepath.Join(r.cfg.DataDir, "reports", "*"))
	return list
}

func (r *rig) withCookies(req *http.Request) {
	for _, c := range r.cookie {
		req.AddCookie(c)
	}
}

var tokenInPage = regexp.MustCompile(`name="token" value="([^"]+)"`)

func (r *rig) signIn(mods ...mod) *httptest.ResponseRecorder {
	r.t.Helper()
	rec := r.post("/desk/signin", url.Values{"password": {testPassword}}, append([]mod{r.withCookies}, mods...)...)
	if rec.Code != http.StatusSeeOther {
		r.t.Fatalf("sign-in: %d %s", rec.Code, rec.Body)
	}
	r.cookie = rec.Result().Cookies()
	m := tokenInPage.FindStringSubmatch(r.desk("/desk").Body.String())
	if m == nil {
		r.t.Fatal("no token on the desk")
	}
	r.token = html.UnescapeString(m[1])
	return rec
}

func (r *rig) desk(path string) *httptest.ResponseRecorder { return r.get(path, r.withCookies) }

func (r *rig) act(path string, pairs ...string) *httptest.ResponseRecorder {
	v := url.Values{"token": {r.token}, "kind": {kindProblem}}
	for i := 0; i < len(pairs); i += 2 {
		v.Set(pairs[i], pairs[i+1])
	}
	return r.post(path, v, r.withCookies)
}

func parsed(t *testing.T, data string) (*mail.Message, string, string) {
	t.Helper()
	m, err := mail.ReadMessage(strings.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(quotedprintable.NewReader(m.Body))
	if err != nil {
		t.Fatal(err)
	}
	subject, err := new(mime.WordDecoder).DecodeHeader(m.Header.Get("Subject"))
	if err != nil {
		t.Fatal(err)
	}
	return m, subject, strings.ReplaceAll(string(body), "\r\n", "\n")
}

func want(t *testing.T, s string, wants ...string) {
	t.Helper()
	for _, w := range wants {
		if !strings.Contains(s, w) {
			t.Fatalf("lacks %q:\n%s", w, s)
		}
	}
}

func wantNot(t *testing.T, s string, bad ...string) {
	t.Helper()
	for _, w := range bad {
		if strings.Contains(s, w) {
			t.Fatalf("holds %q:\n%s", w, s)
		}
	}
}
