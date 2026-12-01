package main

import (
	"bytes"
	_ "embed"
	"io"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// The person's activity in a database tool's window (slice C1, 1 December
// 2026; design addendum Point 1, option (b)).
//
// No request a tool sends counts as use of the panel session by itself,
// whatever its method (dbToolsRequestIsUse): phpMyAdmin POSTs by itself after
// every page, as a keep-alive and on auto refresh, so an open tool window kept
// the panel sign-in alive against the idle setting (lab of alpha.153, F5).
// Use on the tools' door is only:
//
//   - a navigation the person started (Sec-Fetch-Mode: navigate with
//     Sec-Fetch-User: ?1), and
//   - POST /.celikpanel/activity, which the door's own script sends after the
//     person's own pointer, key, wheel or touch event in a tool's page, at
//     most once a minute (dbtool_activity.js, the same rule as the panel's
//     own pages, web/src/lib/sessionActivity.ts).
//
// The two paths are the door's own: they are answered by the door, never
// passed to a tool, and exist only on port 1924 (the panel's port has no such
// route). The report passes exactly the admission of a tool's request
// (admitDBToolsSession: one tools cookie and one panel cookie, the record, the
// host name, the client address, the full admission of the panel session) and
// in addition must say that it comes from the tools' own origin
// (Sec-Fetch-Site: same-origin, present). It is limited per tools session,
// answers 204 without a body, and moves the panel session's idle clock and
// the tools session's last use only once all of that passed: a refused report
// writes nothing.
//
// The script reaches the tools' pages as ONE constant tag, inserted by the
// door before the first </head> of a tool's HTML document
// (dbToolsInjectActivityTag): only a 200 text/html answer to a document,
// frame or iframe request, not encoded, below dbToolsInjectMax; everything
// else passes byte for byte. So that those documents arrive unencoded the door
// asks the tool for them with Accept-Encoding: identity. Nothing of a request
// goes into the tag or the script; no inline code is added anywhere; the
// tools' own policies (phpMyAdmin's script-src 'self', the door's default-src
// 'self') let a same-origin script file run and its fetch go out.
//
// Kişinin araç penceresindeki etkinliği: aracın kendi istekleri paneli açık
// tutmaz; yalnız kişinin başlattığı gezinme ve kapının kendi betiğinin
// dakikada en çok bir kez gönderdiği etkinlik bildirimi sayılır.

const (
	dbToolsActivityPath       = "/.celikpanel/activity"
	dbToolsActivityScriptPath = "/.celikpanel/activity.js"

	// dbToolsActivityTag is the one tag the door adds to a tool's document:
	// a constant, never built from anything of a request.
	dbToolsActivityTag = `<script src="/.celikpanel/activity.js" defer></script>`

	// dbToolsInjectMax: a document larger than this is passed as it is
	// (no tag: its window is counted less, never more).
	dbToolsInjectMax = 4 << 20
)

//go:embed dbtool_activity.js
var dbToolsActivityScript []byte

// dbToolsActivityLimits: reports per tools session (the script sends at most
// one a minute per window or frame), and script fetches per client address.
type dbToolsActivityLimits struct {
	once           sync.Once
	report, script *rateLimiter
}

func (l *dbToolsActivityLimits) get() (report, script *rateLimiter) {
	l.once.Do(func() {
		l.report = newRateLimiter(10, time.Minute)
		l.script = newRateLimiter(600, 5*time.Minute)
	})
	return l.report, l.script
}

// serveDBToolsActivityScript answers the script. It holds no secret and is
// the same for everybody: it reads no cookie and asks nothing of a tools
// session, so it never tells whether one exists. It answers only under the
// panel's host name (421 otherwise, as the door's page), never to another
// site, GET and HEAD only, limited per client address.
func (p *Panel) serveDBToolsActivityScript(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		setDBToolsOwnHeaders(w.Header())
		w.Header().Set("Allow", "GET, HEAD")
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if !p.dbToolsHostKnown(dbToolsHostName(r.Host), time.Now()) {
		setDBToolsOwnHeaders(w.Header())
		http.Error(w, "Misdirected Request", http.StatusMisdirectedRequest)
		return
	}
	if strings.EqualFold(strings.TrimSpace(r.Header.Get("Sec-Fetch-Site")), "cross-site") {
		writeDBToolsPage(w, r, http.StatusForbidden, dbToolsReasonCrossSite)
		return
	}
	if _, script := p.dbTools.activity.get(); !script.allow(dbToolsClientKey(r.RemoteAddr)) {
		w.Header().Set("Retry-After", "60")
		writeDBToolsPage(w, r, http.StatusTooManyRequests, dbToolsReasonTooMany)
		return
	}
	setDBToolsOwnHeaders(w.Header())
	w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	w.Header().Set("Content-Length", strconv.Itoa(len(dbToolsActivityScript)))
	w.WriteHeader(http.StatusOK)
	if r.Method == http.MethodGet {
		_, _ = w.Write(dbToolsActivityScript)
	}
}

// serveDBToolsActivity is the report: the person used this tool's window. It
// is never proxied.
func (p *Panel) serveDBToolsActivity(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		setDBToolsOwnHeaders(w.Header())
		w.Header().Set("Allow", "POST")
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	// Only from a tool's own page: the browser must say same-origin. A
	// request without fetch metadata is refused here (stricter than a tool's
	// request: no tool needs this path, and every browser that runs the
	// script on a supported system sends the header).
	if !strings.EqualFold(strings.TrimSpace(r.Header.Get("Sec-Fetch-Site")), "same-origin") {
		writeDBToolsPage(w, r, http.StatusForbidden, dbToolsReasonCrossSite)
		return
	}
	now := time.Now()
	report, _ := p.dbTools.activity.get()
	_, value, _, ok := p.admitDBToolsSession(w, r, "", true, report, now)
	if !ok {
		return
	}
	p.dbTools.touchSession(value, now)
	setDBToolsOwnHeaders(w.Header())
	w.WriteHeader(http.StatusNoContent)
}

// dbToolsDocumentRequest: the request asks for a document a browser shows
// (a window, a frame, an iframe), by its fetch metadata.
func dbToolsDocumentRequest(r *http.Request) bool {
	switch strings.ToLower(strings.TrimSpace(r.Header.Get("Sec-Fetch-Dest"))) {
	case "document", "frame", "iframe":
		return true
	}
	return false
}

// dbToolsAskUnencoded: a document request goes to the tool with
// Accept-Encoding: identity, so the tool's local server sends it unencoded
// and the door can add its tag. (Removing the header would not do: Go's
// transport then asks for gzip itself.) Every other request keeps the
// browser's own Accept-Encoding.
func dbToolsAskUnencoded(r *http.Request) {
	if dbToolsDocumentRequest(r) {
		r.Header.Set("Accept-Encoding", "identity")
	}
}

// dbToolsInjectActivityTag adds dbToolsActivityTag before the first </head>
// of a tool's document and corrects Content-Length. It changes an answer
// only when every condition holds: a request for a document
// (dbToolsDocumentRequest; a form sent as a navigation included, not HEAD),
// status 200, Content-Type text/html, no Content-Encoding (or identity), a
// body of at most dbToolsInjectMax bytes, and a </head> end tag outside
// scripts, styles, comments and attribute values (dbToolsHeadEnd). Otherwise
// the answer goes on byte for byte, its body unread or given back whole. A
// failed read of the tool's body is returned (the door's page then says the
// tool did not answer).
func dbToolsInjectActivityTag(resp *http.Response) error {
	if resp == nil || resp.Request == nil || resp.Body == nil || resp.Request.Method == http.MethodHead ||
		resp.StatusCode != http.StatusOK || !dbToolsDocumentRequest(resp.Request) {
		return nil
	}
	mediaType, _, err := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	if err != nil || mediaType != "text/html" {
		return nil
	}
	if encoding := strings.TrimSpace(resp.Header.Get("Content-Encoding")); encoding != "" && !strings.EqualFold(encoding, "identity") {
		return nil
	}
	if resp.ContentLength > dbToolsInjectMax {
		return nil
	}
	original := resp.Body
	body, err := io.ReadAll(io.LimitReader(original, dbToolsInjectMax+1))
	if err != nil {
		return err
	}
	if len(body) > dbToolsInjectMax {
		// Larger than announced (or not announced): passed on whole.
		resp.Body = dbToolsBody{Reader: io.MultiReader(bytes.NewReader(body), original), Closer: original}
		return nil
	}
	at := dbToolsHeadEnd(body)
	if at < 0 {
		resp.Body = dbToolsBody{Reader: bytes.NewReader(body), Closer: original}
		return nil
	}
	out := make([]byte, 0, len(body)+len(dbToolsActivityTag))
	out = append(out, body[:at]...)
	out = append(out, dbToolsActivityTag...)
	out = append(out, body[at:]...)
	resp.Body = dbToolsBody{Reader: bytes.NewReader(out), Closer: original}
	resp.ContentLength = int64(len(out))
	resp.Header.Set("Content-Length", strconv.Itoa(len(out)))
	resp.TransferEncoding = nil
	return nil
}

// dbToolsBody is a body read (in part) by the door, closed as the original.
type dbToolsBody struct {
	io.Reader
	io.Closer
}

// dbToolsHeadEnd is the offset of the first </head> end tag of an HTML
// document, or -1. It follows the HTML tokenizer far enough not to be misled:
// it skips comments, doctypes and processing instructions, the contents of
// script, style, title, textarea, xmp, iframe, noembed, noframes and
// noscript elements, and quoted attribute values; it gives up (-1: no tag
// added) on what it does not follow (plaintext, a "<!--" inside a script,
// an element left open).
func dbToolsHeadEnd(doc []byte) int {
	lower := bytes.ToLower(doc)
	n := len(lower)
	nameEnd := func(i int) bool {
		return i >= n || lower[i] == '>' || lower[i] == '/' || lower[i] == ' ' || lower[i] == '\t' || lower[i] == '\n' || lower[i] == '\r' || lower[i] == '\f'
	}
	// tagEnd is the offset after the '>' closing the tag that starts at i,
	// honouring quoted attribute values, or -1.
	tagEnd := func(i int) int {
		var quote byte
		for ; i < n; i++ {
			c := lower[i]
			switch {
			case quote != 0:
				if c == quote {
					quote = 0
				}
			case c == '"' || c == '\'':
				quote = c
			case c == '>':
				return i + 1
			}
		}
		return -1
	}
	rawText := []string{"script", "style", "title", "textarea", "xmp", "iframe", "noembed", "noframes", "noscript"}
	for i := 0; i < n; {
		lt := bytes.IndexByte(lower[i:], '<')
		if lt < 0 {
			return -1
		}
		i += lt
		switch {
		case bytes.HasPrefix(lower[i:], []byte("<!--")):
			end := bytes.Index(lower[i+4:], []byte("-->"))
			if end < 0 {
				return -1
			}
			i += 4 + end + 3
		case bytes.HasPrefix(lower[i:], []byte("<!")) || bytes.HasPrefix(lower[i:], []byte("<?")):
			end := bytes.IndexByte(lower[i:], '>')
			if end < 0 {
				return -1
			}
			i += end + 1
		case bytes.HasPrefix(lower[i:], []byte("</head")) && nameEnd(i+6):
			return i
		case bytes.HasPrefix(lower[i:], []byte("<plaintext")) && nameEnd(i+10):
			return -1
		case i+1 < n && lower[i+1] >= 'a' && lower[i+1] <= 'z':
			end := tagEnd(i + 1)
			if end < 0 {
				return -1
			}
			raw := ""
			for _, name := range rawText {
				if bytes.HasPrefix(lower[i+1:], []byte(name)) && nameEnd(i+1+len(name)) {
					raw = name
					break
				}
			}
			i = end
			if raw != "" {
				// The element's text runs to its own end tag (a "/>" does not
				// close these elements in HTML).
				closing := []byte("</" + raw)
				for {
					at := bytes.Index(lower[i:], closing)
					if at < 0 {
						return -1
					}
					if raw == "script" && bytes.Contains(lower[i:i+at], []byte("<!--")) {
						// The tokenizer's escaped script states: not followed here.
						return -1
					}
					i += at
					if nameEnd(i + len(closing)) {
						break
					}
					i += len(closing)
				}
				end := tagEnd(i + 2)
				if end < 0 {
					return -1
				}
				i = end
			}
		default:
			i++
		}
	}
	return -1
}
