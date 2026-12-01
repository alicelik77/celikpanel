package main

import (
	"bytes"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"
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
//     replaced is taken up at once, without a restart. A server that does
//     not ask for a key (its earlier form, before the step) never receives
//     one, so the key never reaches PHP through a form that does not blank
//     it;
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

const (
	dbToolsUpstreamKeyHeader   = "X-CelikPanel-Tools"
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
)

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

// dbToolsKeyTransport puts the key on every request to the tools' server.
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
	resp, err := t.base.RoundTrip(withDBToolsKey(req, sent))
	if err != nil || !dbToolsKeyRefusal(resp) {
		return resp, err
	}
	fresh := t.key.refused(sent)
	if fresh != "" && fresh != sent && dbToolsReplayable(req) {
		_ = resp.Body.Close()
		resp, err = t.base.RoundTrip(withDBToolsKey(req, fresh))
		if err != nil || !dbToolsKeyRefusal(resp) {
			return resp, err
		}
	}
	_ = resp.Body.Close()
	noteDBToolsKeyRefused()
	return nil, errDBToolsKeyRefused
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
