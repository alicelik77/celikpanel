package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// Slice C2, part 3: the door sends the tools' key inward, learns it only when
// the tools' server asks for it, takes up a replaced key without a restart,
// never forwards a browser's such header and never shows the key. Test keys
// are obviously fake constants.

const (
	testDoorKeyA = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	testDoorKeyB = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
)

// testToolsServer behaves as the tools' nginx: keyed with want (or not keyed
// when want is ""), recording what each request carried.
type testToolsServer struct {
	mu   sync.Mutex
	want string
	seen []http.Header
}

func (s *testToolsServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	s.seen = append(s.seen, r.Header.Clone())
	want := s.want
	s.mu.Unlock()
	_, _ = io.Copy(io.Discard, r.Body)
	if want != "" {
		// The keyed form marks every answer, its 403 too.
		w.Header().Set(dbToolsUpstreamKeyedMark, "1")
	}
	if want != "" && r.Header.Get(dbToolsUpstreamKeyHeader) != want {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(dbToolsUpstreamRefusedText + "\n"))
		return
	}
	if r.URL.Path == "/dbtool/phpmyadmin/own403" {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte("Access denied."))
		return
	}
	w.Header().Set("X-CelikPanel-Tools", "from-the-tool")
	_, _ = w.Write([]byte("tool page"))
}

func testDoorWithKey(t *testing.T, want string) (*testToolsServer, http.Handler, string, *time.Time) {
	t.Helper()
	keyFile := filepath.Join(t.TempDir(), "dbtools-upstream.key")
	oldPath, oldKey := dbToolsUpstreamKeyPath, dbToolsKeyMemory
	t.Cleanup(func() { dbToolsUpstreamKeyPath, dbToolsKeyMemory = oldPath, oldKey })
	dbToolsUpstreamKeyPath = keyFile
	clock := time.Date(2026, 12, 1, 18, 0, 0, 0, time.UTC)
	dbToolsKeyMemory = &dbToolsUpstreamKey{read: readDBToolsUpstreamKeyFile, now: func() time.Time { return clock }}
	tools := &testToolsServer{want: want}
	upstream := httptest.NewServer(tools)
	t.Cleanup(upstream.Close)
	target, _ := url.Parse(upstream.URL)
	return tools, newDBToolProxyWithJars(target, nil), keyFile, &clock
}

func writeTestKey(t *testing.T, path, key string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(key+"\n"), 0o640); err != nil {
		t.Fatal(err)
	}
}

func doorGet(handler http.Handler, path string, header http.Header) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodGet, "https://panel.example:1924"+path, nil)
	for name, values := range header {
		r.Header[name] = values
	}
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	return w
}

func assertNoDoorKey(t *testing.T, w *httptest.ResponseRecorder) {
	t.Helper()
	text := w.Body.String()
	for name, values := range w.Header() {
		text += name + ":" + strings.Join(values, ",")
	}
	if strings.Contains(text, testDoorKeyA) || strings.Contains(text, testDoorKeyB) || testPanelHex64.MatchString(text) {
		t.Fatalf("the key reached the browser")
	}
}

func TestDBToolsDoorSendsNoKeyToAServerThatDoesNotAsk(t *testing.T) {
	tools, door, keyFile, _ := testDoorWithKey(t, "")
	writeTestKey(t, keyFile, testDoorKeyA)
	for i := 0; i < 3; i++ {
		if w := doorGet(door, "/dbtool/phpmyadmin/", nil); w.Code != http.StatusOK {
			t.Fatalf("the earlier form answers as before: %d", w.Code)
		}
	}
	for _, seen := range tools.seen {
		if seen.Get(dbToolsUpstreamKeyHeader) != "" {
			t.Fatalf("a server that never asked receives no key (PHP would see it there)")
		}
	}
}

// Second fix round, point 1(c): a server that marks every answer but never
// refuses (it checks nothing) never receives the key from a door that holds
// none: only the refusal text makes the door send it.
func TestDBToolsDoorNeverSendsTheKeyForTheMarkAlone(t *testing.T) {
	var seen []string
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = append(seen, r.Header.Get(dbToolsUpstreamKeyHeader))
		w.Header().Set(dbToolsUpstreamKeyedMark, "1")
		_, _ = w.Write([]byte("tool page"))
	}))
	defer upstream.Close()
	_, _, keyFile, _ := testDoorWithKey(t, "")
	writeTestKey(t, keyFile, testDoorKeyA)
	target, _ := url.Parse(upstream.URL)
	door := newDBToolProxyWithJars(target, nil)
	for i := 0; i < 3; i++ {
		if w := doorGet(door, "/dbtool/phpmyadmin/", nil); w.Code != http.StatusOK {
			t.Fatalf("%d", w.Code)
		}
	}
	if len(seen) != 3 {
		t.Fatalf("three requests: %d", len(seen))
	}
	for _, sent := range seen {
		if sent != "" {
			t.Fatalf("the mark alone never makes the door send the key")
		}
	}
}

func TestDBToolsDoorLearnsTheKeyAndAReplacedOne(t *testing.T) {
	tools, door, keyFile, clock := testDoorWithKey(t, testDoorKeyA)
	writeTestKey(t, keyFile, testDoorKeyA)
	w := doorGet(door, "/dbtool/phpmyadmin/", nil)
	if w.Code != http.StatusOK || w.Body.String() != "tool page" {
		t.Fatalf("the first refusal is answered by sending again with the key: %d", w.Code)
	}
	if len(tools.seen) != 2 || tools.seen[0].Get(dbToolsUpstreamKeyHeader) != "" || tools.seen[1].Get(dbToolsUpstreamKeyHeader) != testDoorKeyA {
		t.Fatalf("one request without, then one with the key (%d requests)", len(tools.seen))
	}
	assertNoDoorKey(t, w)
	if w.Header().Get("X-CelikPanel-Tools") != "" {
		t.Fatalf("nothing of the header goes outward")
	}
	// Held in memory: the next request carries it at once.
	tools.seen = nil
	if w := doorGet(door, "/dbtool/phpmyadmin/x.css", nil); w.Code != http.StatusOK || len(tools.seen) != 1 {
		t.Fatalf("the key is kept, one request: %d %d", w.Code, len(tools.seen))
	}
	// The Agent replaced the key: taken up at the next refusal, no restart.
	tools.mu.Lock()
	tools.want = testDoorKeyB
	tools.mu.Unlock()
	writeTestKey(t, keyFile, testDoorKeyB)
	*clock = clock.Add(2 * time.Second)
	tools.seen = nil
	if w := doorGet(door, "/dbtool/phpmyadmin/", nil); w.Code != http.StatusOK || len(tools.seen) != 2 || tools.seen[1].Get(dbToolsUpstreamKeyHeader) != testDoorKeyB {
		t.Fatalf("a replaced key is read again after its refusal: %d", w.Code)
	}
}

// Third fix round, point 2: the door learned key A; the server stopped asking
// (an answer without the mark: the keyed form was taken back); then it was
// keyed again with key B, which the key file now holds. The next page load
// is sent again with B and succeeds: the door forgot A when the server
// stopped asking, so the refusal reads the file (before, A was handed out
// once more without reading it and the person saw the "do not agree" page).
func TestDBToolsDoorReadsTheKeyFileAgainAfterAReKeying(t *testing.T) {
	tools, door, keyFile, _ := testDoorWithKey(t, testDoorKeyA)
	writeTestKey(t, keyFile, testDoorKeyA)
	if w := doorGet(door, "/dbtool/phpmyadmin/", nil); w.Code != http.StatusOK {
		t.Fatalf("key A learned at the refusal: %d", w.Code)
	}
	tools.mu.Lock()
	tools.want = ""
	tools.mu.Unlock()
	if w := doorGet(door, "/dbtool/phpmyadmin/", nil); w.Code != http.StatusOK {
		t.Fatalf("the earlier form answers: %d", w.Code)
	}
	// Keyed again, with B; the clock has not moved (a second has not passed
	// since the file was last read).
	tools.mu.Lock()
	tools.want, tools.seen = testDoorKeyB, nil
	tools.mu.Unlock()
	writeTestKey(t, keyFile, testDoorKeyB)
	w := doorGet(door, "/dbtool/phpmyadmin/", nil)
	if w.Code != http.StatusOK || w.Body.String() != "tool page" {
		t.Fatalf("the page load after a re-keying is sent again with the new key and is not seen: %d", w.Code)
	}
	if len(tools.seen) != 2 || tools.seen[0].Get(dbToolsUpstreamKeyHeader) != "" || tools.seen[1].Get(dbToolsUpstreamKeyHeader) != testDoorKeyB {
		t.Fatalf("one request without a key, then one with B (%d requests)", len(tools.seen))
	}
	assertNoDoorKey(t, w)
}

func TestDBToolsDoorRefusalIsItsOwnPage(t *testing.T) {
	t.Run("a request with a body is not sent twice", func(t *testing.T) {
		tools, door, keyFile, _ := testDoorWithKey(t, testDoorKeyA)
		writeTestKey(t, keyFile, testDoorKeyA)
		r := httptest.NewRequest(http.MethodPost, "https://panel.example:1924/dbtool/phpmyadmin/index.php", strings.NewReader("sql=select+1"))
		w := httptest.NewRecorder()
		door.ServeHTTP(w, r)
		if w.Code != http.StatusServiceUnavailable || !strings.Contains(w.Body.String(), `data-dbtools-reason="tools_key"`) || len(tools.seen) != 1 {
			t.Fatalf("the door's page, the request sent once: %d %d", w.Code, len(tools.seen))
		}
		assertNoDoorKey(t, w)
		// The key was read at the refusal: the next request goes with it.
		if w := doorGet(door, "/dbtool/phpmyadmin/", nil); w.Code != http.StatusOK || len(tools.seen) != 2 {
			t.Fatalf("the next request carries the key: %d", w.Code)
		}
	})
	for name, content := range map[string]string{"missing": "", "not a key": "hello", "upper case": strings.ToUpper(testDoorKeyA)} {
		t.Run("key file "+name, func(t *testing.T) {
			tools, door, keyFile, _ := testDoorWithKey(t, testDoorKeyA)
			if content != "" {
				writeTestKey(t, keyFile, content)
			}
			w := doorGet(door, "/dbtool/phpmyadmin/", nil)
			if w.Code != http.StatusServiceUnavailable || !strings.Contains(w.Body.String(), "do not agree yet") || len(tools.seen) != 1 {
				t.Fatalf("no key: the door's page and no second request: %d %d", w.Code, len(tools.seen))
			}
			for _, word := range []string{"missing", "absent", "no key"} {
				if strings.Contains(strings.ToLower(w.Body.String()), word) {
					t.Fatalf("the page never says whether the panel holds a key")
				}
			}
			assertNoDoorKey(t, w)
		})
	}
	t.Run("a tool's own 403 passes whole", func(t *testing.T) {
		_, door, keyFile, _ := testDoorWithKey(t, testDoorKeyA)
		writeTestKey(t, keyFile, testDoorKeyA)
		if w := doorGet(door, "/dbtool/phpmyadmin/own403", nil); w.Code != http.StatusForbidden || w.Body.String() != "Access denied." {
			t.Fatalf("a tool's own refusal is the tool's: %d %q", w.Code, w.Body.String())
		}
	})
}

func TestDBToolsDoorNeverForwardsABrowsersKeyHeader(t *testing.T) {
	tools, door, keyFile, _ := testDoorWithKey(t, "")
	writeTestKey(t, keyFile, testDoorKeyA)
	header := http.Header{}
	header["X-Celikpanel-Tools"] = []string{testDoorKeyB}
	header["x-celikpanel-tools"] = []string{testDoorKeyB}
	header["X_CelikPanel_Tools"] = []string{testDoorKeyB}
	header["X-CELIKPANEL-TOOLS"] = []string{testDoorKeyB}
	if w := doorGet(door, "/dbtool/phpmyadmin/", header); w.Code != http.StatusOK {
		t.Fatalf("%d", w.Code)
	}
	for name, values := range tools.seen[0] {
		if strings.Contains(strings.Join(values, ","), testDoorKeyB) {
			t.Fatalf("a browser's %s reached the tools' server", name)
		}
	}
	if len(dbToolsUpstreamHeadersOf(tools.seen[0])) != 0 {
		t.Fatalf("no X-CelikPanel-* header of a browser goes inward")
	}
}

// dbToolsUpstreamHeadersOf lists the X-CelikPanel-* names ("_" read as "-").
func dbToolsUpstreamHeadersOf(header http.Header) []string {
	var out []string
	for name := range header {
		if strings.HasPrefix(strings.ReplaceAll(strings.ToLower(name), "_", "-"), "x-celikpanel-") {
			out = append(out, name)
		}
	}
	return out
}
