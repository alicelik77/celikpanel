package main

import (
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/loopbackowner"
)

// Slice C2, first fix round, point 3: the door forwards to nothing but the
// server's own nginx (a root listener on the tools' address) and holds the
// key back from anything else.

// testDoorListener points the door's listener check at verdict (the test's
// own server is not on the tools' address).
func testDoorListener(t *testing.T, verdict *loopbackowner.Verdict) {
	t.Helper()
	old := dbToolsListenerFor
	t.Cleanup(func() { dbToolsListenerFor = old })
	dbToolsListenerFor = func(*url.URL) func() loopbackowner.Verdict {
		return func() loopbackowner.Verdict { return *verdict }
	}
}

func TestDBToolsDoorForwardsOnlyToTheServersOwnNginx(t *testing.T) {
	for _, tc := range []struct {
		name    string
		verdict loopbackowner.Verdict
		status  int
		reason  dbToolsReason
	}{
		{"another account's listener", loopbackowner.Other, http.StatusBadGateway, dbToolsReasonForeignListener},
		{"nothing listens", loopbackowner.None, http.StatusBadGateway, dbToolsReasonToolDown},
		{"the table cannot be read", loopbackowner.Unknown, http.StatusBadGateway, dbToolsReasonListenerUnknown},
	} {
		t.Run(tc.name, func(t *testing.T) {
			verdict := tc.verdict
			testDoorListener(t, &verdict)
			tools, door, keyFile, _ := testDoorWithKey(t, testDoorKeyA)
			writeTestKey(t, keyFile, testDoorKeyA)
			// The key is held already (a request before the listener changed).
			dbToolsKeyMemory.refused("")
			header := http.Header{"Cookie": []string{"pma=1"}}
			w := doorGet(door, "/dbtool/phpmyadmin/", header)
			if w.Code != tc.status || !strings.Contains(w.Body.String(), `data-dbtools-reason="`+string(tc.reason)+`"`) {
				t.Fatalf("the door's own page: %d %s", w.Code, w.Body.String())
			}
			if len(tools.seen) != 0 {
				t.Fatalf("nothing is forwarded: no request, no cookie, no sign-in, no key (%d requests)", len(tools.seen))
			}
			assertNoDoorKey(t, w)
		})
	}
	t.Run("the server's own nginx", func(t *testing.T) {
		verdict := loopbackowner.Root
		testDoorListener(t, &verdict)
		tools, door, keyFile, _ := testDoorWithKey(t, testDoorKeyA)
		writeTestKey(t, keyFile, testDoorKeyA)
		if w := doorGet(door, "/dbtool/phpmyadmin/", nil); w.Code != http.StatusOK || len(tools.seen) != 2 {
			t.Fatalf("a root listener is the server's own nginx: %d", w.Code)
		}
	})
}

// Second fix round, point 2 (the review's probe): the listener is checked
// immediately before every new connection, with no answer kept. nginx
// answers a verified request; nginx stops (its listener and connections
// close) and another account's program binds the same address at once: the
// door's next request needs a new connection, which is refused before it is
// made, and that program receives nothing (no connection, no request, no
// cookie, no key).
func TestDBToolsDoorChecksTheListenerBeforeEveryNewConnection(t *testing.T) {
	var mu sync.Mutex
	verdict, checks := loopbackowner.Root, 0
	old := dbToolsListenerFor
	t.Cleanup(func() { dbToolsListenerFor = old })
	dbToolsListenerFor = func(*url.URL) func() loopbackowner.Verdict {
		return func() loopbackowner.Verdict {
			mu.Lock()
			defer mu.Unlock()
			checks++
			return verdict
		}
	}
	_, _, keyFile, _ := testDoorWithKey(t, "")
	writeTestKey(t, keyFile, testDoorKeyA)

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := listener.Addr().String()
	var connections atomic.Int32
	nginx := &httptest.Server{Listener: listener, Config: &http.Server{
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte("tool page")) }),
		ConnState: func(_ net.Conn, state http.ConnState) {
			if state == http.StateNew {
				connections.Add(1)
			}
		},
	}}
	nginx.Start()
	target, _ := url.Parse("http://" + address)
	door := newDBToolProxyWithJars(target, nil)
	for i := 0; i < 2; i++ {
		if w := doorGet(door, "/dbtool/phpmyadmin/", http.Header{"Cookie": []string{"pma=1"}}); w.Code != http.StatusOK {
			t.Fatalf("the server's own nginx answers: %d", w.Code)
		}
	}
	mu.Lock()
	if checks == 0 || int32(checks) != connections.Load() {
		t.Fatalf("one check per new connection: %d checks, %d connections", checks, connections.Load())
	}
	mu.Unlock()

	// nginx stops; another account's program takes the address at once.
	nginx.Close()
	mu.Lock()
	verdict = loopbackowner.Other
	mu.Unlock()
	impostor, err := net.Listen("tcp", address)
	if err != nil {
		t.Fatalf("the address could not be taken again at once: %v", err)
	}
	defer impostor.Close()
	var reached atomic.Int32
	go func() {
		for {
			conn, err := impostor.Accept()
			if err != nil {
				return
			}
			reached.Add(1)
			_ = conn.Close()
		}
	}()
	w := doorGet(door, "/dbtool/phpmyadmin/", http.Header{"Cookie": []string{"pma=1"}})
	if w.Code != http.StatusBadGateway || !strings.Contains(w.Body.String(), `data-dbtools-reason="`+string(dbToolsReasonForeignListener)+`"`) {
		t.Fatalf("the door's own page: %d", w.Code)
	}
	time.Sleep(50 * time.Millisecond)
	if reached.Load() != 0 {
		t.Fatalf("another account's listener received %d connections", reached.Load())
	}
	assertNoDoorKey(t, w)
	if old(&url.URL{Scheme: "http", Host: "127.0.0.1:8306"}) == nil {
		t.Fatalf("the tools' own address is always checked")
	}
}

// Third fix round, point 4: after a warm-up, 20 parallel requests of a tool
// page ride kept connections and read the socket table no more (the default
// two idle connections per host made each further one a new connection,
// with its read of the whole table). Every other field is the default
// transport's.
func TestDBToolsDoorKeepsConnectionsForParallelRequests(t *testing.T) {
	const parallel = 20
	var mu sync.Mutex
	checks := 0
	old := dbToolsListenerFor
	t.Cleanup(func() { dbToolsListenerFor = old })
	dbToolsListenerFor = func(*url.URL) func() loopbackowner.Verdict {
		return func() loopbackowner.Verdict {
			mu.Lock()
			defer mu.Unlock()
			checks++
			return loopbackowner.Root
		}
	}
	// The server holds each request until all of a batch are in flight, so a
	// batch needs parallel connections at once.
	var gate sync.Mutex
	arrived, release := 0, make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gate.Lock()
		arrived++
		wait := release
		if arrived == parallel {
			close(release)
		}
		gate.Unlock()
		select {
		case <-wait:
		case <-time.After(5 * time.Second):
		}
		_, _ = w.Write([]byte("static file"))
	}))
	defer server.Close()
	target, _ := url.Parse(server.URL)
	transport := dbToolsTransportFor(target)
	client := &http.Client{Transport: transport}
	batch := func() int {
		gate.Lock()
		arrived, release = 0, make(chan struct{})
		gate.Unlock()
		mu.Lock()
		before := checks
		mu.Unlock()
		var wg sync.WaitGroup
		for i := 0; i < parallel; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				resp, err := client.Get(server.URL + "/dbtool/phpmyadmin/x.css")
				if err != nil {
					t.Error(err)
					return
				}
				_, _ = io.Copy(io.Discard, resp.Body)
				_ = resp.Body.Close()
			}()
		}
		wg.Wait()
		// The transport puts a connection back as idle just after its body
		// was read.
		time.Sleep(100 * time.Millisecond)
		mu.Lock()
		defer mu.Unlock()
		return checks - before
	}
	if warm := batch(); warm != parallel {
		t.Fatalf("the warm-up opens one checked connection per parallel request: %d", warm)
	}
	if again := batch(); again != 0 {
		t.Fatalf("after the warm-up, %d parallel requests read the socket table %d more times", parallel, again)
	}
	got, ok := transport.(*http.Transport)
	def := http.DefaultTransport.(*http.Transport)
	if !ok || got.MaxIdleConnsPerHost != 32 || got.Proxy != nil || got.MaxIdleConns != def.MaxIdleConns || got.IdleConnTimeout != def.IdleConnTimeout ||
		got.TLSHandshakeTimeout != def.TLSHandshakeTimeout || got.ExpectContinueTimeout != def.ExpectContinueTimeout || got.ForceAttemptHTTP2 != def.ForceAttemptHTTP2 ||
		got.MaxConnsPerHost != def.MaxConnsPerHost || got.ResponseHeaderTimeout != def.ResponseHeaderTimeout || got.DisableKeepAlives != def.DisableKeepAlives {
		t.Fatalf("32 idle connections for the tools' address, every other field the default transport's")
	}
}

// Second fix round, point 2: the door's own check of the tools' address
// reads the kernel's table at every call; no answer is kept (before, one was
// kept for a second, in which another account's listener could receive the
// door's requests).
func TestDBToolsDoorListenerCheckKeepsNoAnswer(t *testing.T) {
	dir := t.TempDir()
	oldTCP, oldTCP6 := loopbackowner.TCPTable, loopbackowner.TCP6Table
	t.Cleanup(func() { loopbackowner.TCPTable, loopbackowner.TCP6Table = oldTCP, oldTCP6 })
	loopbackowner.TCPTable, loopbackowner.TCP6Table = filepath.Join(dir, "tcp"), filepath.Join(dir, "tcp6-absent")
	table := func(uid int) {
		addr := [4]byte{127, 0, 0, 1}
		text := "  sl  local_address rem_address   st tx_queue rx_queue tr tm->when retrnsmt   uid  timeout inode\n" +
			fmt.Sprintf("   0: %08X:%04X 00000000:0000 0A 00000000:00000000 00:00000000 00000000 %5d        0 12345 1 0000000000000000 100 0 0 10 0\n",
				binary.NativeEndian.Uint32(addr[:]), 8306, uid)
		if err := os.WriteFile(loopbackowner.TCPTable, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	check := dbToolsListenerFor(&url.URL{Scheme: "http", Host: "127.0.0.1:8306"})
	if check == nil {
		t.Fatalf("the tools' own address is always checked")
	}
	table(0)
	if verdict := check(); verdict != loopbackowner.Root {
		t.Fatalf("nginx's listener is root's: %v", verdict)
	}
	table(1000)
	if verdict := check(); verdict != loopbackowner.Other {
		t.Fatalf("a listener taken over at once is seen at once: %v", verdict)
	}
	if dbToolsListenerFor(&url.URL{Scheme: "http", Host: "127.0.0.1:9"}) != nil {
		t.Fatalf("another target is not the tools' address")
	}
}

// After the tools' server stops asking for the key (an answer without the
// keyed form's mark), no later request carries it until the refusal text
// asks again; the mark never goes outward.
func TestDBToolsDoorStopsTheKeyWithoutTheMark(t *testing.T) {
	tools, door, keyFile, _ := testDoorWithKey(t, testDoorKeyA)
	writeTestKey(t, keyFile, testDoorKeyA)
	w := doorGet(door, "/dbtool/phpmyadmin/", nil)
	if w.Code != http.StatusOK || len(tools.seen) != 2 {
		t.Fatalf("learned at the refusal: %d", w.Code)
	}
	if w.Header().Get(dbToolsUpstreamKeyedMark) != "" {
		t.Fatalf("the mark never goes outward")
	}
	// The server is no longer keyed (an earlier form brought back): its
	// answers carry no mark.
	tools.mu.Lock()
	tools.want = ""
	tools.seen = nil
	tools.mu.Unlock()
	for i := 0; i < 3; i++ {
		if w := doorGet(door, "/dbtool/phpmyadmin/", nil); w.Code != http.StatusOK {
			t.Fatalf("%d", w.Code)
		}
	}
	if len(tools.seen) != 3 || tools.seen[0].Get(dbToolsUpstreamKeyHeader) != testDoorKeyA {
		t.Fatalf("the first request still carried the key it held (%d requests)", len(tools.seen))
	}
	for _, seen := range tools.seen[1:] {
		if seen.Get(dbToolsUpstreamKeyHeader) != "" {
			t.Fatalf("after an answer without the mark no request carries the key")
		}
	}
	// Keyed again: learned again only from the refusal text.
	tools.mu.Lock()
	tools.want = testDoorKeyA
	tools.seen = nil
	tools.mu.Unlock()
	if w := doorGet(door, "/dbtool/phpmyadmin/", nil); w.Code != http.StatusOK || len(tools.seen) != 2 || tools.seen[0].Get(dbToolsUpstreamKeyHeader) != "" {
		t.Fatalf("learned again from the refusal: %d", w.Code)
	}
}

// The upstream's own mark header is stripped like any X-CelikPanel-* header.
func TestDBToolsDoorStripsTheMarkOutward(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(dbToolsUpstreamKeyedMark, "1")
		_, _ = w.Write([]byte("page"))
	}))
	defer upstream.Close()
	target, _ := url.Parse(upstream.URL)
	w := doorGet(newDBToolProxyWithJars(target, nil), "/dbtool/phpmyadmin/", nil)
	if w.Code != http.StatusOK || w.Header().Get(dbToolsUpstreamKeyedMark) != "" {
		t.Fatalf("the mark is stripped outward: %d %v", w.Code, w.Header())
	}
}
