package main

import (
	"context"
	"errors"
	"io"
	"net/http"
)

// A file above what the tools take (slice C1, 1 December 2026; design
// addendum Point 3, the panel's part; lab of alpha.153, F2).
//
// The tools' local web server takes request bodies up to nginx's default of
// 1 MiB (its server sets no client_max_body_size; that changes only with the
// Agent's slice). Above it the window showed nginx's bare "413 Request Entity
// Too Large" while phpMyAdmin's own page announced a larger limit. Now the
// door decides first, after the admission and before anything is forwarded:
//
//   - a request whose Content-Length is above dbToolsBodyMax gets the door's
//     own page (413) and nothing of it reaches the tool;
//   - a body of unknown length (chunked) is read through http.MaxBytesReader
//     with the same limit: the tool's web server never receives more than
//     the limit (it buffers a request body before handing it to PHP, so an
//     incomplete one reaches no tool), and the door's page says why.
//
// Aracın aldığından büyük bir dosya: kapı kendi sayfasıyla söyler; araca
// sınırdan fazlası hiç gitmez.

// dbToolsBodyMax is nginx's default client_max_body_size (1m): the most the
// tools' local web server takes today.
const dbToolsBodyMax int64 = 1 << 20

// dbToolsBodyCutKey carries a tool request's body limit to the proxy's error
// handler.
type dbToolsBodyCutKey struct{}

// dbToolsBodyCut reads a body of unknown length up to dbToolsBodyMax and
// remembers when it was cut.
type dbToolsBodyCut struct {
	io.ReadCloser
	cut bool
}

func (b *dbToolsBodyCut) Read(p []byte) (int, error) {
	n, err := b.ReadCloser.Read(p)
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		b.cut = true
	}
	return n, err
}

// dbToolsBodyTooLarge: the request announces a body above the limit.
func dbToolsBodyTooLarge(r *http.Request) bool {
	return r.ContentLength > dbToolsBodyMax
}

// limitDBToolsBody puts a body of unknown length under the limit; the answer
// is the request to forward.
func limitDBToolsBody(w http.ResponseWriter, r *http.Request) *http.Request {
	if r.Body == nil || r.Body == http.NoBody || r.ContentLength >= 0 {
		return r
	}
	cut := &dbToolsBodyCut{ReadCloser: http.MaxBytesReader(w, r.Body, dbToolsBodyMax)}
	limited := r.WithContext(context.WithValue(r.Context(), dbToolsBodyCutKey{}, cut))
	limited.Body = cut
	return limited
}

// dbToolsBodyWasCut: the forwarded body was cut at the limit.
func dbToolsBodyWasCut(r *http.Request) bool {
	if r == nil {
		return false
	}
	cut, ok := r.Context().Value(dbToolsBodyCutKey{}).(*dbToolsBodyCut)
	return ok && cut.cut
}
