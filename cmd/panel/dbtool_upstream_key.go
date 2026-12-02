package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/alicelik/celikpanel/internal/loopbackowner"
)

// The door sends the tools' key inward (slice C2, 1 December 2026; design
// addendum Point 2, option 2D; cmd/agent/dbtools_upstream_key.go).
//
// Once the side doors step has keyed it, the tools' local server
// (127.0.0.1:8306) refuses with 403 every request whose X-CelikPanel-Tools
// header is not the key in /etc/celikpanel/dbtools-upstream.key (0640
// root:celikpanel; the panel's unit runs as celikpanel:celikpanel and reads
// /etc/celikpanel as it reads agent.token there). The door:
//
//   - reads the key only after the tools' server asked for it (its 403 with
//     the refusal text), keeps it in memory and reads the file again at the
//     next refusal (at most once a second), so a key the Agent made or
//     replaced is taken up at once, without a restart. A server that never
//     answered with the refusal text (its earlier form, before the step)
//     never receives one. When the keyed form is taken back (the step's
//     put-back, or the owner's own file), the requests already sent with
//     the key before the earlier form's first answer came back (usually one)
//     reach that form's PHP with it; the Agent then replaces the key at its
//     put-back, or makes a new one at the next keying (second fix round,
//     point 1), so that key opens nothing;
//   - after a refusal, sends a request that has no body (GET, HEAD) once
//     more with the key read again: the moment the step switches the server
//     is not seen by a person;
//   - answers any other refusal with its own page (the tools' server and the
//     panel do not agree yet; who acts), never with the tools' server's
//     answer, and never says the key, or whether the panel holds one, in a
//     header, a page or a log;
//   - never forwards such a header from a browser: dropPanelNamedHeaders
//     removes every X-CelikPanel-* header both ways, without regard to case
//     and with "_" read as "-" (nginx may read an underscored name as the
//     same variable when its owner allows underscores in headers).
//
// Kapı, araçların yerel sunucusu anahtarı isteyince anahtarı dosyadan okur,
// bellekte tutar ve her retten sonra yeniden okur; tarayıcıdan gelen böyle bir
// başlığı asla iletmez; anahtar hiçbir başlıkta, sayfada ya da günlükte geçmez.

// First fix round, point 3 (1 December 2026): the door forwards to nothing
// but the server's own nginx and holds the key back from anything else.
//
//   - Before any request goes to the tools' address, the listener there must
//     be root's (internal/loopbackowner reads the kernel's socket table).
//     Second fix round, point 2: the table is read in the transport's dial,
//     immediately before EVERY new connection, with no answer kept; a
//     request rides either a new connection checked so, or a pooled one made
//     to a listener checked when it was made. A TCP connection cannot change
//     its peer: when nginx stops, the kernel closes its end of every such
//     connection (the transport sees the close and drops the connection; a
//     request written on one meanwhile gets a reset, never another
//     listener's answer, and is retried, if at all, on a new connection that
//     is checked). Nothing listens: the "tool down" page.
//     Another account's listener (any account may bind 8306 while nginx is
//     stopped): the door's own page, nothing forwarded (no cookie, no
//     sign-in, no key). The table cannot be read: the same refusal with its
//     own page. Forwarding "as before, without the key" would hand the
//     person's tool cookies and sign-in to a listener nobody verified, and
//     after the side doors step it could not open the tools anyway (the
//     keyed server refuses a request without the key); under the panel's
//     shipped unit the table is always readable, so only an owner's own
//     hardening of the unit (ProcSubset=pid, PrivateNetwork=) shows that
//     page, which names it.
//   - The keyed form marks every answer (X-CelikPanel-Tools-Keyed, its 403
//     too). The door stops sending the key as soon as an answer to a keyed
//     request comes without the mark, and learns it again only from the
//     refusal text (dbToolsUpstreamKey states the rule). The mark,
//     like every X-CelikPanel-* header, never goes outward
//     (filterToolResponseHeader).
//
// Kapı isteği yalnız sunucunun kendi nginx'ine (root'un dinleyicisi) iletir;
// işareti taşımayan bir yanıttan sonra anahtarı göndermeyi bırakır.

const (
	dbToolsUpstreamKeyHeader   = "X-CelikPanel-Tools"
	dbToolsUpstreamKeyedMark   = "X-CelikPanel-Tools-Keyed"
	dbToolsUpstreamRefusedText = "celikpanel-dbtools-key-refused"
	// dbToolsUpstreamRefusedRead bounds what the door reads of a 403 to tell
	// the key's refusal from a tool's own 403.
	dbToolsUpstreamRefusedRead = 128
)

// dbToolsUpstreamKeyPath is a variable so tests can point it elsewhere.
var dbToolsUpstreamKeyPath = "/etc/celikpanel/dbtools-upstream.key"

var (
	dbToolsUpstreamKeyText = regexp.MustCompile(`^[0-9a-f]{64}$`)
	// errDBToolsKeyRefused: the tools' local server refused the request for
	// its key (the door's page says the two do not agree yet).
	errDBToolsKeyRefused = errors.New("the database tools' local web server and the panel do not agree on its key")
	// First fix round, point 3: what listens on the tools' address.
	errDBToolsNoListener      = errors.New("nothing listens on the database tools' local address")
	errDBToolsForeignListener = errors.New("a program that is not the server's own nginx listens on the database tools' local address")
	errDBToolsListenerUnknown = errors.New("the kernel's table of listening sockets could not be read")
)

// dbToolsServerAddr is the tools' local server's address (the Agent's nginx
// file listens there).
const dbToolsServerAddr = "127.0.0.1:8306"

// dbToolsIdleConnsPerHost is how many idle connections the door keeps to the
// tools' address (third fix round, point 4).
const dbToolsIdleConnsPerHost = 32

// dbToolsListenerFor is the listener check of the door to target, read anew
// at each call (no answer is kept): the kernel's table for the tools' own
// address; none for another target (a test's own server). A variable for
// tests.
var dbToolsListenerFor = func(target *url.URL) func() loopbackowner.Verdict {
	if target == nil || target.Host != dbToolsServerAddr {
		return nil
	}
	return func() loopbackowner.Verdict {
		verdict, _ := loopbackowner.Read(8306)
		return verdict
	}
}

// dbToolsTransportFor is the door's transport to target (second fix round,
// point 2): for the tools' address, its own transport whose dial checks the
// listener immediately before every new connection and connects only to a
// root listener (the server's own nginx); no proxy from the environment, so
// the connection made is the one checked. Another target (a test's own
// server) uses the default transport.
func dbToolsTransportFor(target *url.URL) http.RoundTripper {
	check := dbToolsListenerFor(target)
	if check == nil {
		return http.DefaultTransport
	}
	base, ok := http.DefaultTransport.(*http.Transport)
	if !ok {
		base = &http.Transport{}
	}
	transport := base.Clone()
	transport.Proxy = nil
	// Third fix round, point 4: up to 32 idle connections to the tools'
	// address (the default keeps 2 per host), so a tool page's parallel
	// requests reuse connections instead of opening new ones, each of which
	// reads the whole socket table first (about 4 ms on a quiet machine, about
	// 46 ms with 23,000 sockets). The check before every NEW connection stays.
	// Every other field is the default transport's (cloned): MaxIdleConns
	// 100, IdleConnTimeout 90 s, TLSHandshakeTimeout 10 s,
	// ExpectContinueTimeout 1 s, ForceAttemptHTTP2, no MaxConnsPerHost and no
	// ResponseHeaderTimeout; only Proxy (none) and the dial (checked; the
	// default's 30 s timeout and keep-alive) are the door's own.
	transport.MaxIdleConnsPerHost = dbToolsIdleConnsPerHost
	dialer := &net.Dialer{Timeout: 30 * time.Second, KeepAlive: 30 * time.Second}
	transport.DialContext = func(ctx context.Context, network, address string) (net.Conn, error) {
		if err := dbToolsListenerError(check()); err != nil {
			return nil, err
		}
		return dialer.DialContext(ctx, network, address)
	}
	return transport
}

// dbToolsListenerError is the door's refusal for what listens there (nil:
// the server's own nginx).
func dbToolsListenerError(verdict loopbackowner.Verdict) error {
	switch verdict {
	case loopbackowner.Root:
		return nil
	case loopbackowner.None:
		return errDBToolsNoListener
	case loopbackowner.Other:
		return errDBToolsForeignListener
	}
	return errDBToolsListenerUnknown
}

// readDBToolsUpstreamKeyFile reads the key file; "" when it cannot be read or
// does not hold a key in CelikPanel's form (the reason is never logged).
func readDBToolsUpstreamKeyFile() string {
	file, err := os.Open(dbToolsUpstreamKeyPath)
	if err != nil {
		return ""
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, 256))
	if err != nil {
		return ""
	}
	text := strings.TrimSuffix(string(data), "\n")
	if !dbToolsUpstreamKeyText.MatchString(text) {
		return ""
	}
	return text
}

// dbToolsUpstreamKey is the door's memory of the key.
//
// When the door sends the key (second fix round, point 1): only after the
// tools' server answered a request with its fixed refusal text (refused sets
// asked; nothing else does), and only while each answer to a request sent
// with the key carries the keyed form's mark (the first one without it
// clears asked: unmarked). Any other answer to a request sent without the
// key, marked or not, leaves the door sending none: a server that lets such
// a request through checks nothing, so the mark alone never makes the door
// send the key.
type dbToolsUpstreamKey struct {
	mu     sync.Mutex
	key    string
	asked  bool
	readAt time.Time
	read   func() string
	now    func() time.Time
}

func newDBToolsUpstreamKey() *dbToolsUpstreamKey {
	return &dbToolsUpstreamKey{read: readDBToolsUpstreamKeyFile, now: time.Now}
}

// dbToolsKeyMemory is the panel process's one memory of the key.
var dbToolsKeyMemory = newDBToolsUpstreamKey()

// current is the key to send: none until the tools' server asked for one.
func (k *dbToolsUpstreamKey) current() string {
	k.mu.Lock()
	defer k.mu.Unlock()
	if !k.asked {
		return ""
	}
	return k.key
}

// refused records that the tools' server refused what was sent and answers
// the key to send now: the one another request already read, or the file
// read again (at most once a second).
func (k *dbToolsUpstreamKey) refused(sent string) string {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.asked = true
	if k.key != sent {
		return k.key
	}
	if now := k.now(); k.readAt.IsZero() || now.Sub(k.readAt) >= time.Second {
		k.key, k.readAt = k.read(), now
	}
	return k.key
}

// unmarked records that an answer to a request that carried sent came
// without the keyed form's mark: the key is not sent again until the tools'
// server asks for it with its refusal text. The door also forgets the key it
// held (third fix round, point 2): the server that asks next has been keyed
// again, with a new key, so the next refusal reads the key file at once
// instead of handing the old key out once more (which showed the "do not
// agree" page once after every re-keying).
func (k *dbToolsUpstreamKey) unmarked(sent string) {
	k.mu.Lock()
	defer k.mu.Unlock()
	if sent != "" && k.key == sent {
		k.asked, k.key, k.readAt = false, "", time.Time{}
	}
}

// dbToolsKeyTransport puts the key on every request to the tools' server;
// base (dbToolsTransportFor) connects only to the server's own nginx.
type dbToolsKeyTransport struct {
	base http.RoundTripper
	key  *dbToolsUpstreamKey
}

// withDBToolsKey is the request as it goes inward: no X-CelikPanel-* header
// of anyone else's, and the key when there is one.
func withDBToolsKey(req *http.Request, key string) *http.Request {
	out := req.Clone(req.Context())
	dropPanelNamedHeaders(out.Header)
	if key != "" {
		out.Header.Set(dbToolsUpstreamKeyHeader, key)
	}
	return out
}

// dbToolsReplayable: a request without a body that only reads.
func dbToolsReplayable(req *http.Request) bool {
	return (req.Method == http.MethodGet || req.Method == http.MethodHead) && (req.Body == nil || req.Body == http.NoBody)
}

func (t *dbToolsKeyTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	sent := t.key.current()
	resp, err := t.send(req, sent)
	if err != nil || !dbToolsKeyRefusal(resp) {
		return resp, err
	}
	fresh := t.key.refused(sent)
	if fresh != "" && fresh != sent && dbToolsReplayable(req) {
		_ = resp.Body.Close()
		resp, err = t.send(req, fresh)
		if err != nil || !dbToolsKeyRefusal(resp) {
			return resp, err
		}
	}
	_ = resp.Body.Close()
	noteDBToolsKeyRefused()
	return nil, errDBToolsKeyRefused
}

// send forwards one request with key ("" none); an answer to a keyed request
// without the keyed form's mark stops the key (unmarked).
func (t *dbToolsKeyTransport) send(req *http.Request, key string) (*http.Response, error) {
	resp, err := t.base.RoundTrip(withDBToolsKey(req, key))
	if err == nil && key != "" && resp.Header.Get(dbToolsUpstreamKeyedMark) == "" {
		t.key.unmarked(key)
	}
	return resp, err
}

// dbToolsKeyRefusal: the tools' server's own 403 for the key (its refusal
// text; for HEAD, its length). Any other answer is handed on whole: the part
// read is put back in front of the rest.
func dbToolsKeyRefusal(resp *http.Response) bool {
	if resp == nil || resp.StatusCode != http.StatusForbidden {
		return false
	}
	if resp.Request != nil && resp.Request.Method == http.MethodHead {
		return resp.ContentLength == int64(len(dbToolsUpstreamRefusedText)+1)
	}
	if resp.ContentLength > dbToolsUpstreamRefusedRead || resp.Body == nil {
		return false
	}
	head, err := io.ReadAll(io.LimitReader(resp.Body, dbToolsUpstreamRefusedRead+1))
	if err == nil && strings.TrimSpace(string(head)) == dbToolsUpstreamRefusedText {
		return true
	}
	resp.Body = struct {
		io.Reader
		io.Closer
	}{io.MultiReader(bytes.NewReader(head), resp.Body), resp.Body}
	return false
}

var (
	dbToolsKeyRefusedLogMu sync.Mutex
	dbToolsKeyRefusedLogAt time.Time
)

// noteDBToolsKeyRefused logs a refusal at most once a minute, without the key
// and without saying whether the panel holds one.
func noteDBToolsKeyRefused() {
	dbToolsKeyRefusedLogMu.Lock()
	defer dbToolsKeyRefusedLogMu.Unlock()
	if now := time.Now(); dbToolsKeyRefusedLogAt.IsZero() || now.Sub(dbToolsKeyRefusedLogAt) >= time.Minute {
		dbToolsKeyRefusedLogAt = now
		log.Printf("[dbtools] the database tools' local web server refused the panel's request for its key; Problems now says what to do")
	}
}
