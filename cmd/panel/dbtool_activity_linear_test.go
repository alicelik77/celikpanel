package main

import (
	"bytes"
	"io"
	"testing"
	"testing/iotest"
)

// Slice C1, second fix round, point 1: the scanner's work for one document is
// bounded and small. Counted, not timed: dbToolsScan.examined is the number of
// bytes its searches and walks went over. Test values only.

// chunkReader gives its bytes size at a time.
type chunkReader struct {
	r    io.Reader
	size int
}

func (c chunkReader) Read(p []byte) (int, error) {
	if len(p) > c.size {
		p = p[:c.size]
	}
	return c.r.Read(p)
}

// hostileHeads are documents of dbToolsInjectPrefix bytes (the most the door
// reads) made to cost a scanner the most: floods of short tokens, and single
// tokens that never end, each before any </head>.
func hostileHeads() map[string][]byte {
	fill := func(start, unit string) []byte {
		var b bytes.Buffer
		b.WriteString(start)
		for b.Len()+len(unit) <= dbToolsInjectPrefix {
			b.WriteString(unit)
		}
		return b.Bytes()
	}
	return map[string][]byte{
		"short comments":                      fill("<html><head>", "<!--a-->"),
		"comments ended by --!>":              fill("<html><head>", "<!--a--!>"),
		"empty comments":                      fill("<html><head>", "<!---->"),
		"abrupt comments":                     fill("<html><head>", "<!-->"),
		"one comment that never ends":         fill("<html><head><!--", "--!-x>"),
		"end tags that are not the title's":   fill("<html><head><title>", "</x"),
		"near end tags in a script":           fill("<html><head><script>", "</scrip"),
		"an escaped script of dashes, tags":   fill("<html><head><script><!--", "-<a -"),
		"a tag whose attributes never end":    fill("<html><head><meta", " a=b"),
		"a quoted value that never ends":      fill("<html><head><meta content=\"", "x></head>"),
		"short tags":                          fill("<html><head>", "<a>"),
		"short end tags":                      fill("<html><head>", "</a>"),
		"bogus comments":                      fill("<html><head>", "<!x>"),
		"a bogus comment that never ends":     fill("<html><head><!x", "<!-"),
		"processing instructions":             fill("<html><head>", "<?x>"),
		"a lone < again and again":            fill("<html><head>", "< "),
		"styles":                              fill("<html><head>", "<style></style>"),
		"a doctype that never ends":           fill("<!doctype", " html"),
		"one long text without any tag":       fill("", "text "),
		"comments in a never-ending textarea": fill("<html><head><textarea>", "<!--a-->"),
	}
}

// One scan examines at most twice the document; all the scans the door makes
// while a document arrives (dbToolsReadHead: in one piece, 4 KiB, 1 KiB at a
// time and one byte at a time) at most four times. The place found is the
// same however the document arrives. Before the round a document of short
// comments made one scan examine about n*n/16 bytes (a search for "--!>" ran
// to the end for every comment) and the door scanned the whole part again
// after every further KiB.
func TestDBToolsHeadScanIsLinear(t *testing.T) {
	for name, doc := range hostileHeads() {
		n := len(doc)
		if n > dbToolsInjectPrefix || n < dbToolsInjectPrefix-16 {
			t.Fatalf("%s: %d bytes", name, n)
		}
		whole := dbToolsScan{doc: doc}
		at, _, _ := whole.headEnd(0)
		if whole.examined > 2*n {
			t.Fatalf("%s: one scan examined %d bytes of a document of %d (bound 2n)", name, whole.examined, n)
		}
		for _, way := range []struct {
			name string
			r    io.Reader
		}{
			{"in one piece", bytes.NewReader(doc)},
			{"4 KiB at a time", chunkReader{bytes.NewReader(doc), 4 << 10}},
			{"1 KiB at a time", chunkReader{bytes.NewReader(doc), 1 << 10}},
			{"one byte at a time", iotest.OneByteReader(bytes.NewReader(doc))},
		} {
			filled, steppedAt, examined, err := dbToolsReadHead(way.r, make([]byte, dbToolsInjectPrefix))
			if err != nil {
				t.Fatalf("%s, %s: %v", name, way.name, err)
			}
			if examined > 4*n {
				t.Fatalf("%s, %s: the scans examined %d bytes in all of a document of %d (bound 4n)", name, way.name, examined, n)
			}
			if steppedAt != at || (at < 0 && filled != n) {
				t.Fatalf("%s, %s: place %d after %d bytes, the whole document's %d", name, way.name, steppedAt, filled, at)
			}
		}
	}
	// The real heads: well inside the bound, and found where they end.
	for name, doc := range map[string]string{"phpMyAdmin": pmaHeadFixture(), "phpPgAdmin": ppaFrameFixture()} {
		_, at, examined, err := dbToolsReadHead(iotest.OneByteReader(bytes.NewReader([]byte(doc))), make([]byte, dbToolsInjectPrefix))
		if err != nil || at != bytes.Index([]byte(doc), []byte("</head>")) || examined > 4*len(doc) {
			t.Fatalf("%s: place %d, examined %d of %d, %v", name, at, examined, len(doc), err)
		}
	}
}
