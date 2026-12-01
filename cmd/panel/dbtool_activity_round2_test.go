package main

import (
	"bytes"
	"io"
	"strings"
	"testing"
)

// Slice C1, second fix round, point 5 (b) and (e). Test values only.

// A download is not a page: an answer with Content-Disposition attachment (or
// one a browser treats as attachment) passes byte for byte; inline gets the
// tag.
func TestDBToolsDownloadGetsNoTag(t *testing.T) {
	page := []byte("<html><head><title>export</title></head><body></body></html>")
	for disposition, tagged := range map[string]bool{
		"":                                   true,
		"inline":                             true,
		"Inline; filename=\"page.html\"":     true,
		"attachment":                         false,
		"ATTACHMENT":                         false,
		"attachment; filename=\"db.html\"":   false,
		"attachment; filename*=UTF-8''s.htm": false,
		"attachment; filename=a b.html":      false, // malformed: a browser still downloads it
		"form-data; name=x":                  false,
	} {
		resp := documentAnswer(io.NopCloser(bytes.NewReader(page)), int64(len(page)))
		if disposition != "" {
			resp.Header.Set("Content-Disposition", disposition)
		}
		if err := dbToolsInjectActivityTag(resp, &dbToolsRewrites{}); err != nil {
			t.Fatal(err)
		}
		out, _ := io.ReadAll(resp.Body)
		if got := strings.Contains(string(out), dbToolsActivityTag); got != tagged {
			t.Fatalf("Content-Disposition %q: tagged %v, want %v", disposition, got, tagged)
		}
		if !tagged && (!bytes.Equal(out, page) || resp.ContentLength != int64(len(page))) {
			t.Fatalf("Content-Disposition %q: the download changed", disposition)
		}
	}
}

// The first part's buffer is no larger than a length the tool declared: the
// reader handed on holds a part whose room is that length, not the whole
// dbToolsInjectPrefix; without a declared length it is the prefix.
func TestDBToolsFirstPartIsNoLargerThanTheDeclaredLength(t *testing.T) {
	page := []byte("<html><head><title>t</title></head><body>small</body></html>")
	for _, c := range []struct {
		name   string
		length int64
		room   int
	}{
		{"declared", int64(len(page)), len(page)},
		{"not declared", -1, dbToolsInjectPrefix},
	} {
		resp := documentAnswer(io.NopCloser(bytes.NewReader(page)), c.length)
		if err := dbToolsInjectActivityTag(resp, &dbToolsRewrites{}); err != nil {
			t.Fatal(err)
		}
		body, ok := resp.Body.(*dbToolsPrefixedBody)
		if !ok || len(body.parts) == 0 {
			t.Fatalf("%s: the body handed on is not the door's reader", c.name)
		}
		if room := cap(body.parts[0]); room != c.room {
			t.Fatalf("%s: the first part has room for %d bytes, want %d", c.name, room, c.room)
		}
		out, _ := io.ReadAll(resp.Body)
		if !strings.Contains(string(out), dbToolsActivityTag) || len(out) != len(page)+len(dbToolsActivityTag) {
			t.Fatalf("%s: %q", c.name, out)
		}
	}
	// A declared empty body: nothing read, nothing changed.
	resp := documentAnswer(io.NopCloser(bytes.NewReader(nil)), 0)
	if err := dbToolsInjectActivityTag(resp, &dbToolsRewrites{}); err != nil {
		t.Fatal(err)
	}
	if out, _ := io.ReadAll(resp.Body); len(out) != 0 || resp.ContentLength != 0 {
		t.Fatalf("an empty body became %d bytes, length %d", len(out), resp.ContentLength)
	}
}
