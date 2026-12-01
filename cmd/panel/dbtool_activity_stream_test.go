package main

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// Slice C1, fix round 1 after the first review, point 2: the door holds only
// a bounded first part of a tool's document, streams the rest untouched, and
// rewrites only so many documents at once. Test values only.

// countingBody counts what the door read of a tool's body.
type countingBody struct {
	mu   sync.Mutex
	r    io.Reader
	read int
}

func (c *countingBody) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.mu.Lock()
	c.read += n
	c.mu.Unlock()
	return n, err
}

func (c *countingBody) Close() error { return nil }

func (c *countingBody) count() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.read
}

func documentAnswer(body io.ReadCloser, length int64) *http.Response {
	request := httptest.NewRequest(http.MethodGet, "https://"+doorHost+":1924/dbtool/phpmyadmin/index.php", nil)
	request.Header.Set("Sec-Fetch-Dest", "document")
	header := http.Header{"Content-Type": {"text/html; charset=utf-8"}, "Etag": {`"e"`}}
	if length >= 0 {
		header.Set("Content-Length", strconv.FormatInt(length, 10))
	}
	return &http.Response{StatusCode: http.StatusOK, Request: request, Header: header, ContentLength: length, Body: body}
}

// A document larger than the first part: with its head inside the part it
// gets the tag and everything after arrives byte for byte; with its head
// ending beyond the part it arrives byte for byte, without a tag. The door
// read no more than the part before it answered, and the reader it hands on
// holds no more than the part (and the tag), which it lets go, with the
// rewrite's place, once the part was read on.
func TestDBToolsRewriteHoldsABoundedPart(t *testing.T) {
	rest := bytes.Repeat([]byte("<tr><td>row</td></tr>\n"), (3<<20)/22)
	inside := append([]byte("<!doctype html><html><head><title>big</title></head><body><table>"), rest...)
	beyond := append(append([]byte("<!doctype html><html><head><title>"), bytes.Repeat([]byte("t"), dbToolsInjectPrefix)...), []byte("</title></head><body>")...)
	beyond = append(beyond, rest...)
	for _, c := range []struct {
		name   string
		doc    []byte
		tagged bool
		length int64
	}{
		{"head inside the part", inside, true, int64(len(inside))},
		{"head inside the part, no length", inside, true, -1},
		{"head beyond the part", beyond, false, int64(len(beyond))},
		{"head beyond the part, no length", beyond, false, -1},
	} {
		slots := &dbToolsRewrites{}
		original := &countingBody{r: bytes.NewReader(c.doc)}
		resp := documentAnswer(original, c.length)
		if err := dbToolsInjectActivityTag(resp, slots); err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if read := original.count(); read > dbToolsInjectPrefix {
			t.Fatalf("%s: the door read %d bytes before it answered, more than the part (%d)", c.name, read, dbToolsInjectPrefix)
		}
		body, ok := resp.Body.(*dbToolsPrefixedBody)
		if !ok {
			t.Fatalf("%s: the body handed on is not the door's streaming reader", c.name)
		}
		if held := body.held(); held > dbToolsInjectPrefix+len(dbToolsActivityTag) {
			t.Fatalf("%s: the reader holds %d bytes", c.name, held)
		}
		// Read the held part on: the part and the place are let go.
		first := make([]byte, body.held())
		if _, err := io.ReadFull(body, first); err != nil {
			t.Fatal(err)
		}
		next := make([]byte, 1)
		if _, err := body.Read(next); err != nil {
			t.Fatal(err)
		}
		if body.held() != 0 || placesTaken(slots) != 0 {
			t.Fatalf("%s: after the part was read on the reader still holds %d bytes, %d places taken", c.name, body.held(), placesTaken(slots))
		}
		after, err := io.ReadAll(body)
		if err != nil {
			t.Fatal(err)
		}
		out := append(append(first, next...), after...)
		_ = body.Close()
		want := c.doc
		if c.tagged {
			at := bytes.Index(c.doc, []byte("</head>"))
			want = append(append(append([]byte{}, c.doc[:at]...), dbToolsActivityTag...), c.doc[at:]...)
		}
		if !bytes.Equal(out, want) {
			t.Fatalf("%s: %d bytes arrived, want %d (tagged %v)", c.name, len(out), len(want), c.tagged)
		}
		switch {
		case c.length < 0 && (resp.ContentLength != -1 || resp.Header.Get("Content-Length") != ""):
			t.Fatalf("%s: a length was made up: %d", c.name, resp.ContentLength)
		case c.length >= 0 && (resp.ContentLength != int64(len(want)) || resp.Header.Get("Content-Length") != strconv.Itoa(len(want))):
			t.Fatalf("%s: Content-Length %d %q, want %d", c.name, resp.ContentLength, resp.Header.Get("Content-Length"), len(want))
		}
		if tagged := resp.Header.Get("ETag") == ""; tagged != c.tagged {
			t.Fatalf("%s: ETag kept %v", c.name, !tagged)
		}
	}
}

// blockedBody gives its first bytes, then waits until released.
type blockedBody struct {
	first    []byte
	released chan struct{}
	reading  chan struct{}
	once     sync.Once
}

func (b *blockedBody) Read(p []byte) (int, error) {
	if len(b.first) > 0 {
		n := copy(p, b.first)
		b.first = b.first[n:]
		return n, nil
	}
	b.once.Do(func() { close(b.reading) })
	<-b.released
	return 0, io.EOF
}

func (b *blockedBody) Close() error { return nil }

// placesTaken is how many rewrite places are taken in all.
func placesTaken(r *dbToolsRewrites) int {
	inFlight, _ := r.held()
	return inFlight
}

// The door reads at most dbToolsRewritesMax documents at once: with that
// many tool answers stalled in their head (each from its own address), the
// next document passes untouched (its window counts less, never more); once
// they are done, the next one is rewritten again.
func TestDBToolsRewritesInFlightAreLimited(t *testing.T) {
	slots := &dbToolsRewrites{}
	released := make(chan struct{})
	var wg sync.WaitGroup
	bodies := make([]io.ReadCloser, dbToolsRewritesMax)
	for i := 0; i < dbToolsRewritesMax; i++ {
		stalled := &blockedBody{first: []byte("<!doctype html><html><head><title>slow"), released: released, reading: make(chan struct{})}
		resp := documentAnswer(stalled, -1)
		resp.Request.RemoteAddr = "10.0.0." + strconv.Itoa(i+1) + ":5000"
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			if err := dbToolsInjectActivityTag(resp, slots); err != nil {
				t.Error(err)
			}
			bodies[i] = resp.Body
		}(i)
		select {
		case <-stalled.reading:
		case <-time.After(10 * time.Second):
			t.Fatalf("answer %d was not read", i)
		}
	}
	page := []byte("<html><head></head><body></body></html>")
	resp := documentAnswer(io.NopCloser(bytes.NewReader(page)), int64(len(page)))
	if err := dbToolsInjectActivityTag(resp, slots); err != nil {
		t.Fatal(err)
	}
	if out, _ := io.ReadAll(resp.Body); !bytes.Equal(out, page) || resp.Header.Get("ETag") == "" {
		t.Fatalf("with every place taken the answer changed: %q", out)
	}
	close(released)
	wg.Wait()
	for _, body := range bodies {
		if out, _ := io.ReadAll(body); strings.Contains(string(out), dbToolsActivityTag) {
			t.Fatal("a head that never ended got the tag")
		}
		_ = body.Close()
	}
	if placesTaken(slots) != 0 {
		t.Fatalf("%d places still taken after every answer was closed", placesTaken(slots))
	}
	resp = documentAnswer(io.NopCloser(bytes.NewReader(page)), int64(len(page)))
	if err := dbToolsInjectActivityTag(resp, slots); err != nil {
		t.Fatal(err)
	}
	if out, _ := io.ReadAll(resp.Body); !strings.Contains(string(out), dbToolsActivityTag) {
		t.Fatal("after the stalled answers ended the next document got no tag")
	}
	_ = resp.Body.Close()
	if placesTaken(slots) != 0 {
		t.Fatal("a closed answer kept its place")
	}
}

// panicBody gives its first bytes, then panics in the middle of the head.
type panicBody struct{ first []byte }

func (b *panicBody) Read(p []byte) (int, error) {
	if len(b.first) > 0 {
		n := copy(p, b.first)
		b.first = b.first[n:]
		return n, nil
	}
	panic("the tool's body broke")
}

func (b *panicBody) Close() error { return nil }

// One client cannot hold every rewrite place (second fix round, point 2): an
// address with dbToolsRewritesPerClient documents stalled in their head gets
// its next document untouched, while another address's still gets the tag;
// the share comes back with the places; a panic while the head is read or
// scanned gives back the place and the share.
func TestDBToolsRewritesShareIsPerClientAddress(t *testing.T) {
	slots := &dbToolsRewrites{}
	page := []byte("<html><head></head><body></body></html>")
	from := func(remote string) *http.Response {
		resp := documentAnswer(io.NopCloser(bytes.NewReader(page)), int64(len(page)))
		resp.Request.RemoteAddr = remote
		return resp
	}
	tagged := func(resp *http.Response) bool {
		out, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		return strings.Contains(string(out), dbToolsActivityTag)
	}
	const greedy, other = "198.51.100.20:4000", "203.0.113.30:4000"
	released := make(chan struct{})
	var wg sync.WaitGroup
	bodies := make([]io.ReadCloser, dbToolsRewritesPerClient)
	for i := 0; i < dbToolsRewritesPerClient; i++ {
		stalled := &blockedBody{first: []byte("<!doctype html><html><head><title>slow"), released: released, reading: make(chan struct{})}
		resp := documentAnswer(stalled, -1)
		resp.Request.RemoteAddr = greedy
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			if err := dbToolsInjectActivityTag(resp, slots); err != nil {
				t.Error(err)
			}
			bodies[i] = resp.Body
		}(i)
		select {
		case <-stalled.reading:
		case <-time.After(10 * time.Second):
			t.Fatalf("answer %d was not read", i)
		}
	}
	if inFlight, clients := slots.held(); inFlight != dbToolsRewritesPerClient || clients != 1 {
		t.Fatalf("places %d of %d clients, want %d of one", inFlight, clients, dbToolsRewritesPerClient)
	}
	// The same address, also from another port: untouched, byte for byte.
	resp := from("198.51.100.20:4001")
	if err := dbToolsInjectActivityTag(resp, slots); err != nil {
		t.Fatal(err)
	}
	if out, _ := io.ReadAll(resp.Body); !bytes.Equal(out, page) || resp.Header.Get("ETag") == "" {
		t.Fatalf("above its share the address's document changed: %q", out)
	}
	// Another address: the tag.
	resp = from(other)
	if err := dbToolsInjectActivityTag(resp, slots); err != nil || !tagged(resp) {
		t.Fatalf("another address's document got no tag while one address held its share (%v)", err)
	}
	close(released)
	wg.Wait()
	for _, body := range bodies {
		_, _ = io.ReadAll(body)
		_ = body.Close()
	}
	if inFlight, clients := slots.held(); inFlight != 0 || clients != 0 {
		t.Fatalf("after every answer was closed %d places of %d clients are still taken", inFlight, clients)
	}
	resp = from(greedy)
	if err := dbToolsInjectActivityTag(resp, slots); err != nil || !tagged(resp) {
		t.Fatalf("the address's share did not come back (%v)", err)
	}

	// A panic in the middle of the head: the place and the share go back.
	for i := 0; i < dbToolsRewritesPerClient+1; i++ {
		func() {
			defer func() {
				if recover() == nil {
					t.Error("the broken body did not panic")
				}
			}()
			resp := documentAnswer(&panicBody{first: []byte("<html><head><title>")}, -1)
			resp.Request.RemoteAddr = greedy
			_ = dbToolsInjectActivityTag(resp, slots)
		}()
		if inFlight, clients := slots.held(); inFlight != 0 || clients != 0 {
			t.Fatalf("after a panic %d places of %d clients are still taken", inFlight, clients)
		}
	}
	resp = from(greedy)
	if err := dbToolsInjectActivityTag(resp, slots); err != nil || !tagged(resp) {
		t.Fatalf("after the panics the address got no tag (%v)", err)
	}
}
