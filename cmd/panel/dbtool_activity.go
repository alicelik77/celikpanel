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
// frame or iframe request, not encoded, not a download (Content-Disposition
// other than inline), whose head ends within its first
// dbToolsInjectPrefix bytes, while fewer than dbToolsRewritesMax such
// answers are being read, and fewer than dbToolsRewritesPerClient for the
// same client address; everything else passes byte for byte (that window
// is counted less, never more). The door holds only that first part and
// streams the rest untouched. So that those documents arrive unencoded the door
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

	// dbToolsInjectPrefix: the most of a tool's document the door reads
	// before it decides (fix round 1 after the first review, point 2). The
	// head of phpMyAdmin 5.2.2's page for a table is about 9.4 KiB (its
	// templates with every script file Header.php and a table's page add),
	// phpPgAdmin 7.14.7's frames about 1.1 KiB; a head that ends later gets
	// no tag (its window counts less, never more).
	dbToolsInjectPrefix = 256 << 10
	// dbToolsRewritesMax: documents the door reads a first part of at the
	// same time (at most 8 MiB in all); when that many are being read, the
	// next one passes untouched.
	dbToolsRewritesMax = 32
	// dbToolsRewritesPerClient: of those, the most for one client address
	// (dbToolsClientKey; second fix round, point 2). A place is given back
	// only once the first part has been read on, so a client that opens
	// documents and does not read them would otherwise hold every place
	// until the write timeout, and everybody else's tool pages would pass
	// without the tag; now such a client holds its own share, and above it
	// its own documents pass untouched. Four covers phpPgAdmin's frameset
	// with its two frames and one more window at the same moment.
	dbToolsRewritesPerClient = 4
)

// dbToolsRewrites are the places of the documents whose first part the door
// is reading or holding: at most dbToolsRewritesMax in all and
// dbToolsRewritesPerClient per client address. A place is taken without
// waiting: when none is free the document passes untouched.
type dbToolsRewrites struct {
	mu       sync.Mutex
	inFlight int
	byClient map[string]int
}

// take takes a place for client, or answers false.
func (r *dbToolsRewrites) take(client string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.inFlight >= dbToolsRewritesMax || r.byClient[client] >= dbToolsRewritesPerClient {
		return false
	}
	if r.byClient == nil {
		r.byClient = map[string]int{}
	}
	r.inFlight++
	r.byClient[client]++
	return true
}

// give gives back a place client took.
func (r *dbToolsRewrites) give(client string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.inFlight--
	if r.byClient[client]--; r.byClient[client] <= 0 {
		delete(r.byClient, client)
	}
}

// held is how many places are taken, in all and by how many clients.
func (r *dbToolsRewrites) held() (inFlight, clients int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.inFlight, len(r.byClient)
}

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
// of a tool's document. It changes an answer only when every condition
// holds: a request for a document (dbToolsDocumentRequest; a form sent as a
// navigation included, not HEAD), status 200, Content-Type text/html, no
// Content-Encoding (or identity), no Content-Disposition but inline, a free
// place among the dbToolsRewritesMax
// answers being read and in the client address's own share of them
// (dbToolsRewrites; taken without waiting), and a </head> end tag within the
// first dbToolsInjectPrefix bytes (dbToolsHeadScan). The door
// reads only until it knows (the head's end found, the scanner given up, the
// first part full, or the end of the body), sends that part with the tag
// when it was placed, and streams the rest of the tool's body untouched (fix
// round 1 after the first review, point 2): it holds at most that part per
// answer, without a copy, and lets it go with its place once the part has
// been read on. Content-Length grows by the tag's length when the tool
// announced one, and stays unknown otherwise; a rewritten answer loses ETag,
// Last-Modified and Accept-Ranges (its bytes are no longer the tool's).
// Otherwise the answer goes on byte for byte. A failed read of the tool's
// body is returned (the door's page then says the tool did not answer).
func dbToolsInjectActivityTag(resp *http.Response, rewrites *dbToolsRewrites) error {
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
	// A download is not a page (second fix round, point 5 (b)): an answer
	// with Content-Disposition attachment - or any disposition that is not
	// plainly inline, which browsers treat as attachment (RFC 6266, 4.2) -
	// passes untouched.
	if disposition := strings.TrimSpace(resp.Header.Get("Content-Disposition")); disposition != "" {
		if kind, _, err := mime.ParseMediaType(disposition); err != nil || kind != "inline" {
			return nil
		}
	}
	client := dbToolsClientKey(resp.Request.RemoteAddr)
	if !rewrites.take(client) {
		// As many documents as the door reads at once, in all or from this
		// client address: this one passes untouched (no tag: its window
		// counts less, never more).
		return nil
	}
	var once sync.Once
	release := func() { once.Do(func() { rewrites.give(client) }) }
	// The place goes back on every way out that does not hand it to the
	// body below, a panic in the read or the scan included.
	handed := false
	defer func() {
		if !handed {
			release()
		}
	}()
	original := resp.Body
	// No larger than the length the tool declared (point 5 (e)).
	size := dbToolsInjectPrefix
	if resp.ContentLength >= 0 && resp.ContentLength < int64(size) {
		size = int(resp.ContentLength)
	}
	part := make([]byte, size)
	filled, at, _, err := dbToolsReadHead(original, part)
	if err != nil {
		return err
	}
	body := &dbToolsPrefixedBody{rest: original, release: release}
	handed = true
	if at < 0 {
		body.parts = [][]byte{part[:filled]}
		resp.Body = body
		return nil
	}
	body.parts = [][]byte{part[:at], []byte(dbToolsActivityTag), part[at:filled]}
	resp.Body = body
	if resp.ContentLength >= 0 {
		resp.ContentLength += int64(len(dbToolsActivityTag))
		resp.Header.Set("Content-Length", strconv.FormatInt(resp.ContentLength, 10))
	}
	resp.Header.Del("ETag")
	resp.Header.Del("Last-Modified")
	resp.Header.Del("Accept-Ranges")
	return nil
}

// dbToolsReadHead reads the first part of a tool's document into part until
// it knows where the head ends: the head's end found, the scanner given up,
// the part full, or the end of the body. It returns how much it read, the
// head's end in part (-1: none), and how many bytes its scans examined in
// all (for the tests' linear bound); a failed read is returned.
//
// The part is scanned at its first bytes, then again as more arrives, and at
// the end of the body or of the part. Each scan resumes where the previous
// one stopped at an unfinished token (dbToolsScan.headEnd: before it, the
// scanner is in the tokenizer's data state, so nothing earlier can change),
// and scans again only once the new bytes are at least 1 KiB AND at least as
// many as that unfinished token, which it reads again (second fix round,
// point 1 (b): before, every further KiB started again from the beginning,
// and a hostile document cost about 35 s of CPU). So every scan
// examines at most twice the bytes that arrived since the last one, and all
// scans of one document examine at most about three times the part (stated
// and tested: TestDBToolsHeadScanIsLinear). An ordinary page, whose tokens
// are short, is checked after every further KiB; while a long token is
// unfinished, the next check waits for as many new bytes as that token has
// (so a head that ends right after such a token may be held until they have
// arrived); the last check, at the end of the body or of the first part,
// always happens.
func dbToolsReadHead(body io.Reader, part []byte) (filled, at, examined int, err error) {
	scan := dbToolsScan{}
	scanned, resume, idle := 0, 0, 0
	at = -1
	for {
		n, readErr := body.Read(part[filled:])
		filled += n
		if n > 0 {
			idle = 0
		} else if readErr == nil {
			if idle++; idle > 100 {
				readErr = io.ErrNoProgress
			}
		}
		if readErr != nil && readErr != io.EOF {
			return filled, -1, scan.examined, readErr
		}
		end := readErr == io.EOF || filled == len(part)
		if filled > scanned && (end || scanned == 0 || filled-scanned >= max(1<<10, scanned-resume)) {
			scanned = filled
			scan.doc = part[:filled]
			var final bool
			if at, final, resume = scan.headEnd(resume); at >= 0 || final {
				return filled, at, scan.examined, nil
			}
		}
		if end {
			return filled, -1, scan.examined, nil
		}
	}
}

// dbToolsPrefixedBody is a tool's body after the door read its first part:
// that part (in pieces, the tag between them when it was placed), then the
// rest of the tool's body as it comes. The first part and the rewrite's
// place are let go as soon as the part has been read on, or at Close.
type dbToolsPrefixedBody struct {
	parts   [][]byte
	rest    io.ReadCloser
	release func()
}

func (b *dbToolsPrefixedBody) Read(p []byte) (int, error) {
	for len(b.parts) > 0 {
		if len(b.parts[0]) == 0 {
			b.parts = b.parts[1:]
			continue
		}
		n := copy(p, b.parts[0])
		b.parts[0] = b.parts[0][n:]
		return n, nil
	}
	b.letGo()
	return b.rest.Read(p)
}

func (b *dbToolsPrefixedBody) Close() error {
	b.letGo()
	return b.rest.Close()
}

// letGo drops the first part and gives back its place.
func (b *dbToolsPrefixedBody) letGo() {
	b.parts = nil
	if b.release != nil {
		b.release()
		b.release = nil
	}
}

// held is how many bytes the body still holds before the rest of the
// tool's body (the first part and the tag).
func (b *dbToolsPrefixedBody) held() int {
	held := 0
	for _, part := range b.parts {
		held += len(part)
	}
	return held
}

// dbToolsHeadEnd is the offset of the first </head> end tag of an HTML
// document, or -1 (dbToolsHeadScan).
func dbToolsHeadEnd(doc []byte) int {
	at, _ := dbToolsHeadScan(doc)
	return at
}

// dbToolsHeadScan finds where the first </head> end tag of an HTML document
// begins, following the tokenizer of the HTML standard (WHATWG HTML, 13.2.5
// "Tokenization") far enough not to be misled (fix round 1 after the first
// review, point 1):
//
//   - it works on the document's own bytes: only ASCII letters are folded
//     for a tag name, as the standard does, so no other character changes an
//     offset (bytes.ToLower did: "İ" 2 bytes to 1, the Kelvin sign 3 to 1,
//     "Ⱥ" 2 to 3, an invalid byte 1 to 3, which moved the tag into the tool's
//     own script and could cut out of range);
//   - comments as the standard ends them: "-->", "--!>", and the abrupt
//     "<!-->" and "<!--->"; "<!" of anything else, "<?" and "</" not followed
//     by a letter are bogus comments ending at the first ">"; "</>" is
//     nothing;
//   - start and end tags with their attributes: a quote begins a value only
//     right after "=", so a quote inside an attribute's name or an unquoted
//     value is an ordinary character, as in the standard;
//   - the text of title and textarea (RCDATA), style, xmp, iframe, noembed,
//     noframes and noscript (RAWTEXT) runs to the element's own end tag;
//   - script data with its escaped states: "<!--" in a script does not end
//     anything, and "</script" still ends the script inside it; "-->" returns
//     to ordinary script data;
//   - an end tag is one only when the byte after its name is there: a
//     document cut after "</head" is not known to end the head.
//
// It gives up for good (final true) where following the standard would need
// the tree builder or more states than this: a script's double-escaped state
// ("<script" inside "<!--" in a script), plaintext, svg or math (foreign
// content, where style is not raw text and CDATA sections exist), and a
// select, frameset or template start tag before the head's end (second fix
// round, point 5 (a): inside them a browser's tree builder ignores or keeps
// apart tags this scanner would read as raw text). Otherwise
// -1 means "not in these bytes": more of the document may still show it.
// Whatever the input, it never panics and never answers an offset that is
// not the start of "</head" in doc.
func dbToolsHeadScan(doc []byte) (at int, final bool) {
	scan := dbToolsScan{doc: doc}
	at, final, _ = scan.headEnd(0)
	return at, final
}

// dbToolsScan is one reading of a document's first bytes by the scanner
// (dbToolsHeadScan). examined counts the bytes its searches and walks went
// over (second fix round, point 1): each search stops at the token it looks
// for, and no search runs on to the end of the document for a token that
// has already ended, so one scan examines each byte about once
// (TestDBToolsHeadScanIsLinear holds it to at most twice the document).
type dbToolsScan struct {
	doc      []byte
	examined int
}

// indexByte is the offset of the first c in doc from i on, or -1.
func (s *dbToolsScan) indexByte(i int, c byte) int {
	at := bytes.IndexByte(s.doc[i:], c)
	if at < 0 {
		s.examined += len(s.doc) - i
		return -1
	}
	s.examined += at + 1
	return i + at
}

// headEnd scans from from, a position where the tokenizer is in its data
// state (0, or a resume a previous scan of a shorter part of the same
// document returned). resume is where this scan stopped at an unfinished
// token (or the end): a later scan of more of the document may begin there.
func (s *dbToolsScan) headEnd(from int) (at int, final bool, resume int) {
	doc := s.doc
	n := len(doc)
	i := from
	for i < n {
		lt := s.indexByte(i, '<')
		if lt < 0 {
			return -1, false, n
		}
		i = lt
		if i+1 >= n {
			return -1, false, i
		}
		switch next := doc[i+1]; {
		case next == '!':
			if dbToolsHasPrefix(doc[i:], "<!--") {
				end := s.commentEnd(i + 4)
				if end < 0 {
					return -1, false, i
				}
				i = end
				continue
			}
			// "<!-" may still become "<!--".
			if i+2 >= n || (doc[i+2] == '-' && i+3 >= n) {
				return -1, false, i
			}
			// A doctype, a CDATA section outside foreign content, or a bogus
			// comment: each ends at the first ">".
			end := s.indexByte(i+2, '>')
			if end < 0 {
				return -1, false, i
			}
			i = end + 1
		case next == '?':
			end := s.indexByte(i+2, '>')
			if end < 0 {
				return -1, false, i
			}
			i = end + 1
		case next == '/':
			if i+2 >= n {
				return -1, false, i
			}
			switch c := doc[i+2]; {
			case dbToolsASCIILetter(c):
				nameEnd := s.tagNameEnd(i + 2)
				if nameEnd < 0 {
					return -1, false, i
				}
				if dbToolsNameIs(doc[i+2:nameEnd], "head") {
					return i, true, i
				}
				end := s.tagEnd(nameEnd)
				if end < 0 {
					return -1, false, i
				}
				i = end
			case c == '>':
				i += 3
			default:
				end := s.indexByte(i+2, '>')
				if end < 0 {
					return -1, false, i
				}
				i = end + 1
			}
		case dbToolsASCIILetter(next):
			nameEnd := s.tagNameEnd(i + 1)
			if nameEnd < 0 {
				return -1, false, i
			}
			name := doc[i+1 : nameEnd]
			end := s.tagEnd(nameEnd)
			if end < 0 {
				return -1, false, i
			}
			switch {
			case dbToolsNameIs(name, "plaintext"), dbToolsNameIs(name, "svg"), dbToolsNameIs(name, "math"),
				dbToolsNameIs(name, "select"), dbToolsNameIs(name, "frameset"), dbToolsNameIs(name, "template"):
				return -1, true, i
			case dbToolsNameIs(name, "script"):
				closing, gaveUp := s.scriptEnd(end)
				if closing < 0 {
					return -1, gaveUp, i
				}
				if end = s.tagEnd(closing + len("</script")); end < 0 {
					return -1, false, i
				}
			default:
				for _, raw := range []string{"title", "textarea", "style", "xmp", "iframe", "noembed", "noframes", "noscript"} {
					if !dbToolsNameIs(name, raw) {
						continue
					}
					closing := s.rawTextEnd(end, raw)
					if closing < 0 {
						return -1, false, i
					}
					if end = s.tagEnd(closing + 2 + len(raw)); end < 0 {
						return -1, false, i
					}
					break
				}
			}
			i = end
		default:
			// A "<" that opens nothing is text.
			i++
		}
	}
	return -1, false, i
}

// dbToolsASCIILetter: an ASCII letter, the only start of a tag name.
func dbToolsASCIILetter(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

// dbToolsTagSpace: the characters that end a tag name or separate attributes
// (tab, line feed, form feed, space; a carriage return becomes a line feed
// before the tokenizer sees it).
func dbToolsTagSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\f' || c == '\r'
}

// dbToolsHasPrefix: b begins with prefix exactly.
func dbToolsHasPrefix(b []byte, prefix string) bool {
	return len(b) >= len(prefix) && string(b[:len(prefix)]) == prefix
}

// dbToolsFoldedPrefix: b begins with lower (ASCII lower case), folding only
// ASCII upper-case letters of b.
func dbToolsFoldedPrefix(b []byte, lower string) bool {
	if len(b) < len(lower) {
		return false
	}
	for k := 0; k < len(lower); k++ {
		c := b[k]
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		if c != lower[k] {
			return false
		}
	}
	return true
}

// dbToolsNameIs: a tag name is lower, folding only ASCII letters.
func dbToolsNameIs(name []byte, lower string) bool {
	return len(name) == len(lower) && dbToolsFoldedPrefix(name, lower)
}

// tagNameEnd is the offset of the byte that ends the tag name starting at i
// (a space, "/" or ">"), or -1 when the bytes end first.
func (s *dbToolsScan) tagNameEnd(i int) int {
	doc, start := s.doc, i
	for ; i < len(doc); i++ {
		if c := doc[i]; dbToolsTagSpace(c) || c == '/' || c == '>' {
			s.examined += i + 1 - start
			return i
		}
	}
	s.examined += len(doc) - start
	return -1
}

// tagEnd is the offset after the ">" that ends a tag whose name ended at i,
// or -1. Its states are the standard's: before an attribute's name, the
// name, after it, before its value, a value in double or single quotes, an
// unquoted value, after a quoted value, a self-closing tag. Only a quote right
// after "=" (spaces allowed between) opens a value that a ">" does not end.
func (s *dbToolsScan) tagEnd(i int) int {
	start := i
	end := s.tagEndWalk(i)
	if end < 0 {
		s.examined += len(s.doc) - start
	} else {
		s.examined += end - start
	}
	return end
}

func (s *dbToolsScan) tagEndWalk(i int) int {
	doc := s.doc
	const (
		tagName = iota
		beforeName
		attrName
		afterName
		beforeValue
		doubleQuoted
		singleQuoted
		unquoted
		afterQuoted
		selfClosing
	)
	state := tagName
	for ; i < len(doc); i++ {
		c := doc[i]
		space := dbToolsTagSpace(c)
		switch state {
		case tagName, beforeName, afterQuoted, selfClosing:
			switch {
			case c == '>':
				return i + 1
			case space:
				state = beforeName
			case c == '/':
				state = selfClosing
			default:
				// A character after a quoted value or "/" is a parse error that
				// begins a new attribute's name, as "=" does there.
				state = attrName
			}
		case attrName, afterName:
			switch {
			case c == '>':
				return i + 1
			case space:
				state = afterName
			case c == '/':
				state = selfClosing
			case c == '=':
				state = beforeValue
			default:
				state = attrName
			}
		case beforeValue:
			switch {
			case space:
			case c == '"':
				state = doubleQuoted
			case c == '\'':
				state = singleQuoted
			case c == '>':
				return i + 1
			default:
				state = unquoted
			}
		case doubleQuoted:
			if c == '"' {
				state = afterQuoted
			}
		case singleQuoted:
			if c == '\'' {
				state = afterQuoted
			}
		case unquoted:
			switch {
			case c == '>':
				return i + 1
			case space:
				state = beforeName
			}
		}
	}
	return -1
}

// commentEnd is the offset after the ">" that ends a comment whose "<!--"
// ended at i, or -1. The standard's comment states end a comment at the
// first "-->" or "--!>" after "<!--", and at once on "<!-->" and "<!--->";
// a "<!--" inside a comment ends nothing by itself. One pass from ">" to
// ">" finds the first of either (second fix round, point 1 (a): a search for
// "--!>" ran on to the end of the document for every comment, also when
// "-->" had already ended it).
func (s *dbToolsScan) commentEnd(i int) int {
	doc := s.doc
	rest := doc[i:]
	switch {
	case len(rest) == 0:
		return -1
	case rest[0] == '>':
		s.examined++
		return i + 1
	case rest[0] == '-' && len(rest) == 1:
		return -1
	case rest[0] == '-' && rest[1] == '>':
		s.examined += 2
		return i + 2
	}
	for k := i; ; {
		gt := s.indexByte(k, '>')
		if gt < 0 {
			return -1
		}
		if gt-i >= 2 && doc[gt-1] == '-' && doc[gt-2] == '-' {
			return gt + 1
		}
		if gt-i >= 3 && doc[gt-1] == '!' && doc[gt-2] == '-' && doc[gt-3] == '-' {
			return gt + 1
		}
		k = gt + 1
	}
}

// rawTextEnd is the offset of the "</" of the end tag that ends the RCDATA
// or RAWTEXT element name (lower case) whose text begins at i: "</", the
// name in any ASCII case, then a space, "/" or ">". -1: not in doc.
func (s *dbToolsScan) rawTextEnd(i int, name string) int {
	doc := s.doc
	for i < len(doc) {
		at := bytes.Index(doc[i:], []byte("</"))
		if at < 0 {
			s.examined += len(doc) - i
			return -1
		}
		s.examined += at + 2
		i += at
		after := i + 2 + len(name)
		if dbToolsFoldedPrefix(doc[i+2:], name) {
			if after >= len(doc) {
				return -1
			}
			if c := doc[after]; dbToolsTagSpace(c) || c == '/' || c == '>' {
				return i
			}
		}
		i += 2
	}
	return -1
}

// scriptEnd is the offset of the "</script" that ends a script whose text
// begins at i, following the standard's script data states: in ordinary
// script data "<!--" begins the escaped states, where "-->" goes back to
// ordinary script data and "</script" still ends the script; a "<script"
// there begins the double-escaped state, where "</script" does not end it:
// given up (gaveUp true). -1 with gaveUp false: not in doc. One walk, each
// byte once.
func (s *dbToolsScan) scriptEnd(i int) (closing int, gaveUp bool) {
	closing, gaveUp = dbToolsScriptWalk(s.doc, i)
	if closing < 0 {
		s.examined += len(s.doc) - i
	} else {
		s.examined += closing - i
	}
	return closing, gaveUp
}

func dbToolsScriptWalk(doc []byte, i int) (closing int, gaveUp bool) {
	escaped := false
	dashes := 0
	for i < len(doc) {
		c := doc[i]
		if c != '<' {
			switch {
			case !escaped:
			case c == '-':
				dashes++
			case c == '>' && dashes >= 2:
				escaped, dashes = false, 0
			default:
				dashes = 0
			}
			i++
			continue
		}
		dashes = 0
		after := i + len("</script")
		if dbToolsFoldedPrefix(doc[i:], "</script") {
			if after >= len(doc) {
				return -1, false
			}
			if c := doc[after]; dbToolsTagSpace(c) || c == '/' || c == '>' {
				return i, false
			}
		}
		// (A "</scr" or "<!-" cut by the end of doc reaches the end below:
		// not in doc, more bytes decide.)
		if !escaped {
			if dbToolsHasPrefix(doc[i:], "<!--") {
				// The standard is now in "script data escaped dash dash": a
				// ">" right away goes back to ordinary script data.
				escaped, dashes = true, 2
				i += 4
				continue
			}
			i++
			continue
		}
		// Escaped: "<" and a letter may begin the double-escaped state.
		if i+1 < len(doc) && dbToolsASCIILetter(doc[i+1]) {
			nameEnd := i + 1
			for nameEnd < len(doc) && dbToolsASCIILetter(doc[nameEnd]) {
				nameEnd++
			}
			if nameEnd >= len(doc) {
				return -1, false
			}
			if c := doc[nameEnd]; (dbToolsTagSpace(c) || c == '/' || c == '>') && dbToolsNameIs(doc[i+1:nameEnd], "script") {
				return -1, true
			}
			i = nameEnd
			continue
		}
		if i+1 >= len(doc) {
			return -1, false
		}
		i++
	}
	return -1, false
}
