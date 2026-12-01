package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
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

// The answer of the kernel's table is kept for about a second.
func TestDBToolsListenerCacheKeepsASecond(t *testing.T) {
	reads := 0
	clock := time.Date(2026, 12, 1, 18, 0, 0, 0, time.UTC)
	cache := &dbToolsListenerCache{read: func() loopbackowner.Verdict { reads++; return loopbackowner.Root }, now: func() time.Time { return clock }}
	cache.verdict()
	cache.verdict()
	clock = clock.Add(999 * time.Millisecond)
	cache.verdict()
	if reads != 1 {
		t.Fatalf("one read within a second: %d", reads)
	}
	clock = clock.Add(2 * time.Millisecond)
	cache.verdict()
	if reads != 2 {
		t.Fatalf("read again after a second: %d", reads)
	}
	if dbToolsListenerFor(&url.URL{Scheme: "http", Host: "127.0.0.1:8306"}) == nil {
		t.Fatalf("the tools' own address is always checked")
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
