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
// ("<script" inside "<!--" in a script), plaintext, and svg or math (foreign
// content, where style is not raw text and CDATA sections exist). Otherwise
// -1 means "not in these bytes": more of the document may still show it.
// Whatever the input, it never panics and never answers an offset that is
// not the start of "</head" in doc.
func dbToolsHeadScan(doc []byte) (at int, final bool) {
	n := len(doc)
	for i := 0; i < n; {
		lt := bytes.IndexByte(doc[i:], '<')
		if lt < 0 {
			return -1, false
		}
		i += lt
		if i+1 >= n {
			return -1, false
		}
		switch next := doc[i+1]; {
		case next == '!':
			if dbToolsHasPrefix(doc[i:], "<!--") {
				end := dbToolsCommentEnd(doc, i+4)
				if end < 0 {
					return -1, false
				}
				i = end
				continue
			}
			// "<!-" may still become "<!--".
			if i+2 >= n || (doc[i+2] == '-' && i+3 >= n) {
				return -1, false
			}
			// A doctype, a CDATA section outside foreign content, or a bogus
			// comment: each ends at the first ">".
			end := bytes.IndexByte(doc[i+2:], '>')
			if end < 0 {
				return -1, false
			}
			i += 2 + end + 1
		case next == '?':
			end := bytes.IndexByte(doc[i+2:], '>')
			if end < 0 {
				return -1, false
			}
			i += 2 + end + 1
		case next == '/':
			if i+2 >= n {
				return -1, false
			}
			switch c := doc[i+2]; {
			case dbToolsASCIILetter(c):
				nameEnd := dbToolsTagNameEnd(doc, i+2)
				if nameEnd < 0 {
					return -1, false
				}
				if dbToolsNameIs(doc[i+2:nameEnd], "head") {
					return i, true
				}
				end := dbToolsTagEnd(doc, nameEnd)
				if end < 0 {
					return -1, false
				}
				i = end
			case c == '>':
				i += 3
			default:
				end := bytes.IndexByte(doc[i+2:], '>')
				if end < 0 {
					return -1, false
				}
				i += 2 + end + 1
			}
		case dbToolsASCIILetter(next):
			nameEnd := dbToolsTagNameEnd(doc, i+1)
			if nameEnd < 0 {
				return -1, false
			}
			name := doc[i+1 : nameEnd]
			end := dbToolsTagEnd(doc, nameEnd)
			if end < 0 {
				return -1, false
			}
			switch {
			case dbToolsNameIs(name, "plaintext"), dbToolsNameIs(name, "svg"), dbToolsNameIs(name, "math"):
				return -1, true
			case dbToolsNameIs(name, "script"):
				closing, gaveUp := dbToolsScriptEnd(doc, end)
				if closing < 0 {
					return -1, gaveUp
				}
				if end = dbToolsTagEnd(doc, closing+len("</script")); end < 0 {
					return -1, false
				}
			default:
				for _, raw := range []string{"title", "textarea", "style", "xmp", "iframe", "noembed", "noframes", "noscript"} {
					if !dbToolsNameIs(name, raw) {
						continue
					}
					closing := dbToolsRawTextEnd(doc, end, raw)
					if closing < 0 {
						return -1, false
					}
					if end = dbToolsTagEnd(doc, closing+2+len(raw)); end < 0 {
						return -1, false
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
	return -1, false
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

// dbToolsTagNameEnd is the offset of the byte that ends the tag name starting
// at i (a space, "/" or ">"), or -1 when the bytes end first.
func dbToolsTagNameEnd(doc []byte, i int) int {
	for ; i < len(doc); i++ {
		if c := doc[i]; dbToolsTagSpace(c) || c == '/' || c == '>' {
			return i
		}
	}
	return -1
}

// dbToolsTagEnd is the offset after the ">" that ends a tag whose name ended
// at i, or -1. Its states are the standard's: before an attribute's name, the
// name, after it, before its value, a value in double or single quotes, an
// unquoted value, after a quoted value, a self-closing tag. Only a quote right
// after "=" (spaces allowed between) opens a value that a ">" does not end.
func dbToolsTagEnd(doc []byte, i int) int {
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

// dbToolsCommentEnd is the offset after the ">" that ends a comment whose
// "<!--" ended at i, or -1. The standard's comment states end a comment at
// the first "-->" or "--!>" after "<!--", and at once on "<!-->" and
// "<!--->"; a "<!--" inside a comment ends nothing by itself.
func dbToolsCommentEnd(doc []byte, i int) int {
	rest := doc[i:]
	switch {
	case len(rest) == 0:
		return -1
	case rest[0] == '>':
		return i + 1
	case rest[0] == '-' && len(rest) == 1:
		return -1
	case rest[0] == '-' && rest[1] == '>':
		return i + 2
	}
	end := -1
	if at := bytes.Index(rest, []byte("-->")); at >= 0 {
		end = at + 3
	}
	if at := bytes.Index(rest, []byte("--!>")); at >= 0 && (end < 0 || at+4 < end) {
		end = at + 4
	}
	if end < 0 {
		return -1
	}
	return i + end
}

// dbToolsRawTextEnd is the offset of the "</" of the end tag that ends the
// RCDATA or RAWTEXT element name (lower case) whose text begins at i: "</",
// the name in any ASCII case, then a space, "/" or ">". -1: not in doc.
func dbToolsRawTextEnd(doc []byte, i int, name string) int {
	for i < len(doc) {
		at := bytes.Index(doc[i:], []byte("</"))
		if at < 0 {
			return -1
		}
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

// dbToolsScriptEnd is the offset of the "</script" that ends a script whose
// text begins at i, following the standard's script data states: in
// ordinary script data "<!--" begins the escaped states, where "-->" goes
// back to ordinary script data and "</script" still ends the script; a
// "<script" there begins the double-escaped state, where "</script" does not
// end it: given up (gaveUp true). -1 with gaveUp false: not in doc.
func dbToolsScriptEnd(doc []byte, i int) (closing int, gaveUp bool) {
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
