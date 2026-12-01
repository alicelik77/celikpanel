package main

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

// Slice C1 (1 December 2026), part 4: a body above what the tools take gets
// the door's own page and no more than the limit reaches the tool
// (dbtool_upload.go). Test values only.
func TestDBToolsDoorRefusesWhatTheToolsCannotTake(t *testing.T) {
	f := newDoorFixture(t)
	var mu sync.Mutex
	received := -1
	doorToolServer(t, f, func(w http.ResponseWriter, r *http.Request) {
		n, _ := io.Copy(io.Discard, r.Body)
		mu.Lock()
		received = int(n)
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
	})
	tools := f.open(t, doorCustomerID, "phpmyadmin")
	post := func(size int64, chunked bool) *httptest.ResponseRecorder {
		mu.Lock()
		received = -1
		mu.Unlock()
		var body io.Reader = bytes.NewReader(bytes.Repeat([]byte("x"), int(size)))
		if chunked {
			body = io.MultiReader(body) // no length known
		}
		r := httptest.NewRequest(http.MethodPost, "https://"+doorHost+":1924/dbtool/phpmyadmin/index.php?route=/import", body)
		if chunked {
			r.ContentLength = -1
		} else {
			r.ContentLength = size
		}
		r.RemoteAddr = doorClient
		r.AddCookie(panelCookie(f.tokens[doorCustomerID]))
		r.AddCookie(tools)
		for name, value := range map[string]string{"Sec-Fetch-Site": "same-origin", "Sec-Fetch-Mode": "navigate", "Sec-Fetch-User": "?1", "Sec-Fetch-Dest": "document"} {
			r.Header.Set(name, value)
		}
		recorder := httptest.NewRecorder()
		f.door.ServeHTTP(recorder, r)
		return recorder
	}
	got := func() int {
		mu.Lock()
		defer mu.Unlock()
		return received
	}

	// Above the limit by its Content-Length: the door's page, nothing sent,
	// nothing recorded as use.
	ageDoorSession(t, f, doorCustomerID, 30)
	before, beforeTools := doorLastSeen(t, f, doorCustomerID), doorToolsLastUse(f, tools)
	recorder := post(dbToolsBodyMax+1, false)
	if recorder.Code != http.StatusRequestEntityTooLarge || f.reached != 0 || got() != -1 {
		t.Fatalf("above the limit: %d, tool reached %d", recorder.Code, f.reached)
	}
	saysCause(t, recorder, dbToolsReasonTooLarge, 0)
	if !doorLastSeen(t, f, doorCustomerID).Equal(before) || !doorToolsLastUse(f, tools).Equal(beforeTools) {
		t.Fatal("a refused upload counted as use")
	}
	// At the limit: forwarded whole.
	if recorder := post(dbToolsBodyMax, false); recorder.Code != http.StatusOK || got() != int(dbToolsBodyMax) {
		t.Fatalf("at the limit: %d, the tool received %d", recorder.Code, got())
	}
	// Of unknown length: under the limit forwarded whole; above it cut at the
	// limit, the door's page.
	if recorder := post(1000, true); recorder.Code != http.StatusOK || got() != 1000 {
		t.Fatalf("chunked under the limit: %d, the tool received %d", recorder.Code, got())
	}
	recorder = post(dbToolsBodyMax+4096, true)
	if recorder.Code != http.StatusRequestEntityTooLarge || doorReason(recorder) != string(dbToolsReasonTooLarge) {
		t.Fatalf("chunked above the limit: %d %s", recorder.Code, doorReason(recorder))
	}
	time.Sleep(50 * time.Millisecond) // the tool's handler ends after the door's answer
	if n := got(); n > int(dbToolsBodyMax) {
		t.Fatalf("the tool received %d bytes, more than the limit", n)
	}
}
