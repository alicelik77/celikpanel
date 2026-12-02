package main

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// Slice C1, fix round 1 after the first review, point 6: the door has no
// body limit of its own (as alpha.153's door); the limit is the tools' own
// web server's, and its 413 becomes the door's page for a document request
// (dbtool_upload.go). Test values only.

var importNavigation = map[string]string{"Sec-Fetch-Site": "same-origin", "Sec-Fetch-Mode": "navigate", "Sec-Fetch-User": "?1", "Sec-Fetch-Dest": "document"}
var importXHR = map[string]string{"Sec-Fetch-Site": "same-origin", "Sec-Fetch-Mode": "cors", "Sec-Fetch-Dest": "empty"}

// postDoor sends body as a POST to phpMyAdmin's import through the door.
func postDoor(f *doorFixture, tools *http.Cookie, body io.Reader, length int64, headers map[string]string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodPost, "https://"+doorHost+":1924/dbtool/phpmyadmin/index.php?route=/import", body)
	r.ContentLength = length
	r.RemoteAddr = doorClient
	r.AddCookie(panelCookie(f.tokens[doorCustomerID]))
	r.AddCookie(tools)
	for name, value := range headers {
		r.Header.Set(name, value)
	}
	recorder := httptest.NewRecorder()
	f.door.ServeHTTP(recorder, r)
	return recorder
}

// The tools' server refuses a body as too large (as nginx does above its
// client_max_body_size): a document request gets the door's page; a
// script's request gets the tool's own 413, untouched.
func TestDBToolsToolsTooLargeBecomesTheDoorsPage(t *testing.T) {
	f := newDoorFixture(t)
	nginxPage := "<html>\r\n<head><title>413 Request Entity Too Large</title></head>\r\n<body>\r\n<center><h1>413 Request Entity Too Large</h1></center>\r\n</body>\r\n</html>\r\n"
	doorToolServer(t, f, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.WriteHeader(http.StatusRequestEntityTooLarge)
		_, _ = io.WriteString(w, nginxPage)
	})
	tools := f.open(t, doorCustomerID, "phpmyadmin")
	body := []byte("-- a dump\n")

	recorder := postDoor(f, tools, bytes.NewReader(body), int64(len(body)), importNavigation)
	if recorder.Code != http.StatusRequestEntityTooLarge || f.reached != 1 {
		t.Fatalf("a document's 413: %d, tool reached %d", recorder.Code, f.reached)
	}
	saysCause(t, recorder, dbToolsReasonTooLarge, 0)
	if strings.Contains(recorder.Body.String(), "nginx") || strings.Contains(recorder.Body.String(), "1 MB") {
		t.Fatal("the door's page shows the web server's page or states a limit")
	}

	recorder = postDoor(f, tools, bytes.NewReader(body), int64(len(body)), importXHR)
	if recorder.Code != http.StatusRequestEntityTooLarge || recorder.Body.String() != nginxPage || doorReason(recorder) != "" {
		t.Fatalf("a script's 413: %d, the tool's own answer kept %v", recorder.Code, recorder.Body.String() == nginxPage)
	}
}

// No limit of the door's own: a body larger than nginx's default (1 MiB)
// reaches the tool whole, with or without a length; and it is streamed: the
// tool receives its first part while the browser is still sending the rest.
func TestDBToolsDoorStreamsBodiesWithoutALimit(t *testing.T) {
	f := newDoorFixture(t)
	var mu sync.Mutex
	received := -1
	firstPart := make(chan struct{})
	var firstOnce sync.Once
	doorToolServer(t, f, func(w http.ResponseWriter, r *http.Request) {
		n := 0
		buf := make([]byte, 32<<10)
		for {
			m, err := r.Body.Read(buf)
			n += m
			if n > 0 {
				firstOnce.Do(func() { close(firstPart) })
			}
			if err != nil {
				break
			}
		}
		mu.Lock()
		received = n
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
	})
	tools := f.open(t, doorCustomerID, "phpmyadmin")
	got := func() int {
		mu.Lock()
		defer mu.Unlock()
		return received
	}
	size := 3 << 20
	for _, length := range []int64{int64(size), -1} {
		if recorder := postDoor(f, tools, bytes.NewReader(bytes.Repeat([]byte("x"), size)), length, importNavigation); recorder.Code != http.StatusOK || got() != size {
			t.Fatalf("a body of %d bytes (length %d): %d, the tool received %d", size, length, recorder.Code, got())
		}
	}

	// Streamed: the rest is sent only after the tool received the first part.
	firstPart = make(chan struct{})
	firstOnce = sync.Once{}
	reader, writer := io.Pipe()
	done := make(chan *httptest.ResponseRecorder, 1)
	go func() { done <- postDoor(f, tools, reader, -1, importNavigation) }()
	if _, err := writer.Write(bytes.Repeat([]byte("a"), 64<<10)); err != nil {
		t.Fatal(err)
	}
	select {
	case <-firstPart:
	case <-time.After(10 * time.Second):
		_ = writer.CloseWithError(errors.New("test over"))
		t.Fatal("the tool received nothing before the whole body was sent: the door buffers it")
	}
	if _, err := writer.Write(bytes.Repeat([]byte("b"), 2<<20)); err != nil {
		t.Fatal(err)
	}
	_ = writer.Close()
	if recorder := <-done; recorder.Code != http.StatusOK || got() != 64<<10+2<<20 {
		t.Fatalf("streamed body: %d, the tool received %d", recorder.Code, got())
	}
}

// An upload the browser stops before it is whole is told as such, not as the
// tools' server failing.
func TestDBToolsStoppedUploadIsNotTheToolsFault(t *testing.T) {
	f := newDoorFixture(t)
	doorToolServer(t, f, func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		w.WriteHeader(http.StatusOK)
	})
	tools := f.open(t, doorCustomerID, "phpmyadmin")
	stopped := io.MultiReader(bytes.NewReader(bytes.Repeat([]byte("x"), 100<<10)), iotestErrReader{errors.New("connection reset by peer")})
	recorder := postDoor(f, tools, stopped, 1<<20, importNavigation)
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("a stopped upload: %d %s", recorder.Code, doorReason(recorder))
	}
	saysCause(t, recorder, dbToolsReasonUploadStopped, 0)
}

type iotestErrReader struct{ err error }

func (r iotestErrReader) Read([]byte) (int, error) { return 0, r.err }
