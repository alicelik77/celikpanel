package main

import (
	"context"
	"errors"
	"io"
	"net/http"
	"sync/atomic"
)

// A file above what the tools take (slice C1, 1 December 2026; design
// addendum Point 3, the panel's part; lab of alpha.153, F2; changed in fix
// round 1 after the first review, point 6).
//
// The door sets NO limit of its own on what a page sends: it streams a
// request's body to the tools' local web server as alpha.153's door did, so
// the limit is that server's own, the one the server's owner sets (nginx's
// client_max_body_size at its http level applies to the tools' server, which
// sets none of its own; D-022). What the door adds:
//
//   - when the tools' server refuses a body as too large (413) and the
//     request asked for a document (a window, a frame: an import form sent as
//     a navigation), the door answers with its own page, which says what to
//     do, instead of the web server's bare "413 Request Entity Too Large";
//     a script's request (XHR, fetch) gets the tool's own 413 answer
//     untouched, so the tool's script can show its own error;
//   - when the browser's upload stops before it is whole (the connection
//     broke, or it stayed slower than the door's read time), the door's page
//     says so instead of blaming the tools' server. The tools' server holds
//     a body until it is whole before it hands it to PHP, so an incomplete
//     one reaches no tool.
//
// Aracın aldığından büyük bir dosya: kapının kendi sınırı yoktur; araçların
// web sunucusu reddederse kapı kendi sayfasıyla söyler.

// errDBToolsToolTooLarge: the tools' server refused a document request's
// body as too large (ModifyResponse hands it to the error handler).
var errDBToolsToolTooLarge = errors.New("the database tools' local web server refused the request's body as too large")

// dbToolsBodyWatchKey carries a tool request's body watch to the proxy's
// error handler.
type dbToolsBodyWatchKey struct{}

// dbToolsBodyWatch streams a request's body as it is and remembers when
// reading it from the browser failed (not its normal end).
type dbToolsBodyWatch struct {
	io.ReadCloser
	failed atomic.Bool
}

func (b *dbToolsBodyWatch) Read(p []byte) (int, error) {
	n, err := b.ReadCloser.Read(p)
	if err != nil && err != io.EOF {
		b.failed.Store(true)
	}
	return n, err
}

// watchDBToolsBody puts a request's body under watch; the answer is the
// request to forward (the body itself is unchanged and unlimited).
func watchDBToolsBody(r *http.Request) *http.Request {
	if r.Body == nil || r.Body == http.NoBody {
		return r
	}
	watch := &dbToolsBodyWatch{ReadCloser: r.Body}
	watched := r.WithContext(context.WithValue(r.Context(), dbToolsBodyWatchKey{}, watch))
	watched.Body = watch
	return watched
}

// dbToolsUploadStopped: reading the forwarded body from the browser failed.
func dbToolsUploadStopped(r *http.Request) bool {
	if r == nil {
		return false
	}
	watch, ok := r.Context().Value(dbToolsBodyWatchKey{}).(*dbToolsBodyWatch)
	return ok && watch.failed.Load()
}

// dbToolsRefuseTooLarge hands a tool's 413 to a document request to the
// door's page (errDBToolsToolTooLarge); any other answer goes on.
func dbToolsRefuseTooLarge(resp *http.Response) error {
	if resp != nil && resp.StatusCode == http.StatusRequestEntityTooLarge && resp.Request != nil && dbToolsDocumentRequest(resp.Request) {
		return errDBToolsToolTooLarge
	}
	return nil
}
