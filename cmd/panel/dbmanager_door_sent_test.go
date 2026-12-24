package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"html"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// The door says whether a held request was passed on (amendments of 14
// December 2026): every hold the door writes (429, or 503 with Retry-After)
// carries X-CelikPanel-Door-Sent with exactly "0" (the request was certainly
// not written to the tool's socket) or "1" (it was, or may have been); no
// other answer carries it. Status, code, Retry-After and the door's mark stay
// as they are; a hold of DBM_NOT_ANSWERING or DBM_BAD_ANSWER marked "1" says
// that the tool's answer did not come back and whether the request was done
// is not known (alpha.169 lab, part 3), one marked "0" keeps its words. Test
// values only.

// dbmAnswerWordsOf are the two sentences of the door's answer, JSON or page.
func dbmAnswerWordsOf(t *testing.T, recorder *httptest.ResponseRecorder) [2]string {
	t.Helper()
	var body dbmErrorBody
	if json.Unmarshal(recorder.Body.Bytes(), &body) == nil && body.Error.Code != "" {
		return [2]string{body.Error.Message, body.Error.MessageTR}
	}
	page := recorder.Body.String()
	var words [2]string
	for i, start := range []string{"<h1>CelikDBManager</h1>\n<p>", "<p lang=\"tr\">"} {
		_, rest, found := strings.Cut(page, start)
		if !found {
			t.Fatalf("the page has no sentence after %q", start)
		}
		sentence, _, _ := strings.Cut(rest, "</p>")
		words[i] = html.UnescapeString(sentence)
	}
	return words
}

// dbmAssertHoldWords: the hold's sentences are the code's words for its mark.
func dbmAssertHoldWords(t *testing.T, got *httptest.ResponseRecorder, code dbmCode, sent string) {
	t.Helper()
	want := dbmWords[code]
	if sent == "1" {
		want = dbmSentHoldWords[code]
	}
	if words := dbmAnswerWordsOf(t, got); words != bothWords(want) {
		t.Fatalf("%s marked %q says %q, want %q", code, sent, words, want)
	}
}

// dbmSentPage is a request of the window's own page, as the screens send it.
func dbmSentPage(f *dbmFixture, w dbmWin, method, path string, extra map[string]string) *http.Request {
	headers := map[string]string{dbmWindowHeader: w.key, "Sec-Fetch-Site": "same-origin", "Sec-Fetch-Mode": "cors", "Sec-Fetch-Dest": "empty"}
	body := ""
	if method != http.MethodGet {
		headers["Content-Type"], headers["X-CDM-Request"], headers["Origin"] = "application/json", "1", "https://"+doorHost+":1925"
		body = `{"sql":"UPDATE t SET a = 1"}`
	}
	for name, value := range extra {
		headers[name] = value
	}
	return f.request(path, dbmCall{method: method, body: body, cookies: w.cookies(f), headers: headers})
}

// dbmServe runs one request through the door.
func dbmServe(f *dbmFixture, r *http.Request) *httptest.ResponseRecorder {
	recorder := httptest.NewRecorder()
	f.manager.ServeHTTP(recorder, r)
	return recorder
}

// dbmAssertSent: the answer carries the header exactly once with want ("0"
// or "1"), or not at all when want is "".
func dbmAssertSent(t *testing.T, got http.Header, want string) {
	t.Helper()
	values := got.Values(dbmDoorSentHeader)
	if (want == "" && len(values) != 0) || (want != "" && (len(values) != 1 || values[0] != want)) {
		t.Fatalf("%s = %q, want %q", dbmDoorSentHeader, values, want)
	}
}

// dbmAssertHold: the door's hold with its code, unchanged in every part but
// the one header, which says sent ("0" or "1"), and the window still open
// with no end call sent.
func dbmAssertHold(t *testing.T, f *dbmFixture, w dbmWin, got *httptest.ResponseRecorder, code dbmCode, sent string) {
	t.Helper()
	if got.Code != http.StatusServiceUnavailable || got.Header().Get("Retry-After") != "5" ||
		got.Header().Get("X-CelikPanel-Door") != "1" || dbmAnswerCode(got) != string(code) {
		t.Fatalf("the hold: %d Retry-After %q mark %q code %s", got.Code, got.Header().Get("Retry-After"),
			got.Header().Get("X-CelikPanel-Door"), dbmAnswerCode(got))
	}
	if sent != "0" && sent != "1" {
		t.Fatalf("a hold is asserted with %q; every hold says 0 or 1", sent)
	}
	dbmAssertSent(t, got.Header(), sent)
	if !f.live(w.id) || f.fakes.endCount() != 0 {
		t.Fatalf("a hold ended the window (live %v, end calls %d)", f.live(w.id), f.fakes.endCount())
	}
}

// dbmLinesOf counts the requests the fake instance read with this method and
// target.
func (f *dbmFixture) dbmLinesOf(method, target string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	n := 0
	for _, line := range f.lines {
		if line.method == method && line.target == target {
			n++
		}
	}
	return n
}

// A dial that finds nothing: nothing was written, so the hold says "0", for
// a read and for a change, with the words that nothing was done.
func TestDBManagerHoldAfterAFailedDialSaysNothingWasSent(t *testing.T) {
	f := newDBMFixture(t)
	w := f.open(t, doorCustomerID, 5, 6, nil)
	_ = os.Remove(f.socket)
	for _, method := range []string{http.MethodPost, http.MethodGet} {
		// Each method in a fresh fixture state: one failed dial is a hold, the
		// second in a row ends the windows (not this test's subject).
		got := dbmServe(f, dbmSentPage(f, w, method, "/api/v1/connections", nil))
		dbmAssertHold(t, f, w, got, dbmCodeNotAnswering, "0")
		dbmAssertHoldWords(t, got, dbmCodeNotAnswering, "0")
		f.panel.dbManager.noteDial(w.id, false)
	}
}

// The tool accepts, reads a change and closes without answering: the hold
// says "1", the change reached the tool once (the transport does not send a
// POST again), and the hold differs from one that was not sent in the
// header's value and in its words: that the answer did not come back and
// whether the change was done is not known (alpha.169 lab, part 3).
func TestDBManagerHoldAfterAWrittenChangeSaysItWasSent(t *testing.T) {
	f := newDBMFixture(t)
	w := f.open(t, doorCustomerID, 5, 6, nil)
	f.setAnswer(func(*http.Request) string { return "" })
	got := dbmServe(f, dbmSentPage(f, w, http.MethodPost, "/api/v1/connections/3/run", nil))
	dbmAssertHold(t, f, w, got, dbmCodeNotAnswering, "1")
	dbmAssertHoldWords(t, got, dbmCodeNotAnswering, "1")
	if n := f.dbmLinesOf(http.MethodPost, "/api/v1/connections/3/run"); n != 1 {
		t.Fatalf("the change reached the tool %d times, want 1", n)
	}
	// Status and headers but the one value are those of a hold that was
	// certainly not sent; the words are that hold's own.
	_ = os.Remove(f.socket)
	unsent := dbmServe(f, dbmSentPage(f, w, http.MethodPost, "/api/v1/connections/3/run", nil))
	dbmAssertHold(t, f, w, unsent, dbmCodeNotAnswering, "0")
	dbmAssertHoldWords(t, unsent, dbmCodeNotAnswering, "0")
	if got.Body.String() == unsent.Body.String() {
		t.Fatal("the hold that was sent has the words of the one that was not")
	}
	if len(got.Header()) != len(unsent.Header()) {
		t.Fatalf("the two holds carry %d and %d headers", len(got.Header()), len(unsent.Header()))
	}
	for name := range got.Header() {
		if name == http.CanonicalHeaderKey(dbmDoorSentHeader) {
			continue
		}
		if got.Header().Get(name) != unsent.Header().Get(name) {
			t.Fatalf("header %s differs between the two holds", name)
		}
	}
}

// The same for a read on a fresh connection (the fake instance closes every
// connection after one request): Go's transport sends a request again only on
// a connection it had kept from an earlier request, so the GET reaches the
// tool once and the door answers the hold with "1".
func TestDBManagerHoldAfterAWrittenReadSaysItWasSent(t *testing.T) {
	f := newDBMFixture(t)
	w := f.open(t, doorCustomerID, 5, 6, nil)
	f.setAnswer(func(*http.Request) string { return "" })
	got := dbmServe(f, dbmSentPage(f, w, http.MethodGet, "/api/v1/connections", nil))
	dbmAssertHold(t, f, w, got, dbmCodeNotAnswering, "1")
	if n := f.dbmLinesOf(http.MethodGet, "/api/v1/connections"); n != 1 {
		t.Fatalf("the read reached the tool %d times, want 1", n)
	}
}

// dbmBrokenBody gives part of a body, then fails, as a browser's upload that
// breaks off does.
type dbmBrokenBody struct{ given bool }

func (b *dbmBrokenBody) Read(p []byte) (int, error) {
	if b.given {
		return 0, errors.New("the browser's body broke off")
	}
	b.given = true
	return copy(p, `{"sql":"UPDATE t`), nil
}

func (b *dbmBrokenBody) Close() error { return nil }

// The request's headers reached the connection, then writing its body
// failed: the tool may have read the headers and part of the body, so the
// hold says "1" (headers handed to the connection count as written, even
// when the write then fails).
func TestDBManagerHoldAfterAPartlyWrittenRequestSaysItWasSent(t *testing.T) {
	f := newDBMFixture(t)
	w := f.open(t, doorCustomerID, 5, 6, nil)
	r := dbmSentPage(f, w, http.MethodPost, "/api/v1/connections/3/run", nil)
	r.Body, r.ContentLength = &dbmBrokenBody{}, 64
	got := dbmServe(f, r)
	dbmAssertHold(t, f, w, got, dbmCodeNotAnswering, "1")
}

// An answer the door refuses (B.5) follows a written request: the hold
// DBM_BAD_ANSWER says "1".
func TestDBManagerBadAnswerHoldSaysItWasSent(t *testing.T) {
	f := newDBMFixture(t)
	w := f.open(t, doorCustomerID, 5, 6, nil)
	f.setAnswer(func(*http.Request) string {
		return dbmRaw("200 OK", "Content-Type: text/html\r\n", "<p>not json</p>")
	})
	got := dbmServe(f, dbmSentPage(f, w, http.MethodPost, "/api/v1/connections", nil))
	dbmAssertHold(t, f, w, got, dbmCodeBadAnswer, "1")
	dbmAssertHoldWords(t, got, dbmCodeBadAnswer, "1")
}

// The two holds whose request may have reached the tool, through the door's
// one writer of refusals (dbmRefuseAs) under its outermost writer, as JSON
// and as a page, for the administrator and for a reader who is not: marked
// "1", the words say that the tool's answer did not come back, that whether
// the request was done is not known and to look at the result before sending
// it again, never that nothing was done or to try again; marked "0", today's
// words. Status, code, Retry-After and the mark are the same for both values.
// Every other passing code keeps its words whatever the mark (alpha.169 lab,
// part 3).
func TestDBManagerHoldWordsFollowTheMark(t *testing.T) {
	f := newDBMFixture(t)
	p := f.panel
	write := func(code dbmCode, asJSON, admin, note bool) *httptest.ResponseRecorder {
		recorder := httptest.NewRecorder()
		door := &dbmWriter{ResponseWriter: recorder}
		if note {
			door.sent.Store(true)
		}
		p.dbmRefuseAs(door, 0, code, 0, "", asJSON, admin, 7)
		return recorder
	}
	never := []string{"nothing was done", "Nothing to do", "try again", "Try again", "hiçbir şey yapılmadı",
		"Bir şey yapmanız gerekmez", "yeniden deneyin", "Yeniden deneyin"}
	for _, code := range []dbmCode{dbmCodeNotAnswering, dbmCodeBadAnswer} {
		sent := dbmSentHoldWords[code]
		for _, part := range []string{"did not come back", "it is not known whether the request was done", "Look at the result in the database before you send it again"} {
			if !strings.Contains(sent["en"], part) {
				t.Fatalf("%s marked 1 (EN) does not say %q: %q", code, part, sent["en"])
			}
		}
		for _, part := range []string{"geri gelmedi", "isteğin yapılıp yapılmadığı bilinmiyor", "Yeniden göndermeden önce veritabanında sonuca bakın"} {
			if !strings.Contains(sent["tr"], part) {
				t.Fatalf("%s marked 1 (TR) does not say %q: %q", code, part, sent["tr"])
			}
		}
		for _, words := range sent {
			for _, bad := range never {
				if strings.Contains(words, bad) {
					t.Fatalf("%s marked 1 says %q: %q", code, bad, words)
				}
			}
		}
		for _, asJSON := range []bool{true, false} {
			for _, admin := range []bool{true, false} {
				unsent, held := write(code, asJSON, admin, false), write(code, asJSON, admin, true)
				for value, got := range map[string]*httptest.ResponseRecorder{"0": unsent, "1": held} {
					if got.Code != http.StatusServiceUnavailable || got.Header().Get("Retry-After") != "5" ||
						got.Header().Get("X-CelikPanel-Door") != "1" || dbmAnswerCode(got) != string(code) {
						t.Fatalf("%s marked %s (json %v, admin %v): %d Retry-After %q code %s", code, value, asJSON, admin,
							got.Code, got.Header().Get("Retry-After"), dbmAnswerCode(got))
					}
					dbmAssertSent(t, got.Header(), value)
					dbmAssertHoldWords(t, got, code, value)
				}
			}
		}
	}
	for code := range dbmCodePassing {
		if _, own := dbmSentHoldWords[code]; own || dbmShownCode(code, false) == dbmCodeNotAvailable {
			continue
		}
		for _, asJSON := range []bool{true, false} {
			unsent, held := write(code, asJSON, false, false), write(code, asJSON, false, true)
			if dbmAnswerWordsOf(t, unsent) != dbmAnswerWordsOf(t, held) {
				t.Fatalf("%s changed its words with the mark", code)
			}
		}
	}
}

// The words and the header of one hold read the note once: a note set after
// the words were chosen reaches neither that hold's header nor its words.
func TestDBManagerHoldWordsAndMarkReadTheNoteOnce(t *testing.T) {
	recorder := httptest.NewRecorder()
	door := &dbmWriter{ResponseWriter: recorder}
	setDBManagerDoorMark(door.Header())
	door.Header().Set("Retry-After", "5")
	words := dbmAnswerWords(door, http.StatusServiceUnavailable, dbmCodeNotAnswering, 0, false, 0)
	door.sent.Store(true)
	door.WriteHeader(http.StatusServiceUnavailable)
	if !sameWords(words, dbmWords[dbmCodeNotAnswering]) {
		t.Fatalf("the words before the note: %q", words)
	}
	dbmAssertSent(t, recorder.Header(), "0")
	if got := dbmAnswerWords(door, http.StatusServiceUnavailable, dbmCodeNotAnswering, 0, false, 0); !sameWords(got, words) {
		t.Fatalf("the same answer read the note again: %q", got)
	}
}

// The browser's request ends while the door waits for the tool's answer:
// the request was written, so the hold the door writes says "1".
func TestDBManagerHoldAfterTheBrowserLeftSaysItWasSent(t *testing.T) {
	f := newDBMFixture(t)
	w := f.open(t, doorCustomerID, 5, 6, nil)
	read, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	f.setAnswer(func(*http.Request) string {
		once.Do(func() { close(read) })
		select {
		case <-release:
		case <-time.After(5 * time.Second):
		}
		return ""
	})
	defer close(release)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	recorder := httptest.NewRecorder()
	done := make(chan struct{})
	go func() {
		defer close(done)
		f.manager.ServeHTTP(recorder, dbmSentPage(f, w, http.MethodPost, "/api/v1/connections/3/run", nil).WithContext(ctx))
	}()
	select {
	case <-read:
	case <-time.After(5 * time.Second):
		t.Fatal("the request did not reach the tool")
	}
	cancel()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("the door did not end the request when the browser's side ended")
	}
	dbmAssertHold(t, f, w, recorder, dbmCodeNotAnswering, "1")
}

// The browser's request ends before anything was written: the door ends it
// at the dial (the moment the transport asks for the instance's socket). The
// door can know this case: its note is set only by the transport's write of
// the request's headers, so the hold says "0" and the tool read nothing.
func TestDBManagerHoldAfterTheBrowserLeftBeforeSendingSaysNothingWasSent(t *testing.T) {
	f := newDBMFixture(t)
	w := f.open(t, doorCustomerID, 5, 6, nil)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	socketFor := dbManagerHTTPSocket
	dbManagerHTTPSocket = func(subscription int64) string {
		cancel()
		return socketFor(subscription)
	}
	t.Cleanup(func() { dbManagerHTTPSocket = socketFor })
	got := dbmServe(f, dbmSentPage(f, w, http.MethodPost, "/api/v1/connections/3/run", nil).WithContext(ctx))
	dbmAssertHold(t, f, w, got, dbmCodeNotAnswering, "0")
	if n, _, _ := f.reached(); n != 0 {
		t.Fatalf("the tool was reached %d times", n)
	}
}

// The header is the door's own: from the browser it neither reaches the tool
// nor comes back, on an answer or on a hold (whatever value it sent, the hold
// says the door's); from the tool it is dropped from a passing answer and
// from the tool's own 503, which carries no header of the door's.
func TestDBManagerDoorSentMarkIsNeverPassedThrough(t *testing.T) {
	f := newDBMFixture(t)
	w := f.open(t, doorCustomerID, 5, 6, nil)
	for _, value := range []string{"1", "0"} {
		browser := map[string]string{dbmDoorSentHeader: value}
		got := dbmServe(f, dbmSentPage(f, w, http.MethodPost, "/api/v1/connections", browser))
		if _, inward, _ := f.reached(); got.Code != http.StatusOK || len(inward.Values(dbmDoorSentHeader)) != 0 {
			t.Fatalf("the browser's %q: answer %d, to the tool %q", value, got.Code, inward.Values(dbmDoorSentHeader))
		}
		dbmAssertSent(t, got.Header(), "")
	}
	f.setAnswer(func(*http.Request) string {
		return dbmRaw("200 OK", "Content-Type: application/json\r\n"+dbmDoorSentHeader+": 1\r\n", `{"ok":true}`)
	})
	got := dbmServe(f, dbmSentPage(f, w, http.MethodGet, "/api/v1/connections", nil))
	if got.Code != http.StatusOK {
		t.Fatalf("the tool's answer: %d", got.Code)
	}
	dbmAssertSent(t, got.Header(), "")
	f.setAnswer(func(*http.Request) string {
		return dbmRaw("503 Service Unavailable", "Content-Type: application/json\r\nRetry-After: 7\r\n"+dbmDoorSentHeader+": 0\r\n", `{"error":{"code":"busy"}}`)
	})
	got = dbmServe(f, dbmSentPage(f, w, http.MethodPost, "/api/v1/connections", nil))
	if got.Code != http.StatusServiceUnavailable || got.Header().Get("X-CelikPanel-Door") != "" || got.Header().Get("Retry-After") != "7" {
		t.Fatalf("the tool's own 503: %d door %q Retry-After %q", got.Code, got.Header().Get("X-CelikPanel-Door"), got.Header().Get("Retry-After"))
	}
	dbmAssertSent(t, got.Header(), "")
	// Each layer on its own: B.5's kept headers drop the tool's header before
	// the door's writer would (dbmMarkSent removes it from every answer that
	// is not a hold of the door's own as well).
	answer := &http.Response{StatusCode: http.StatusOK, Header: http.Header{
		"Content-Type": {"application/json"}, http.CanonicalHeaderKey(dbmDoorSentHeader): {"0"},
	}, Body: io.NopCloser(nil)}
	if err := dbmCheckAnswer(answer); err != nil || len(answer.Header.Values(dbmDoorSentHeader)) != 0 {
		t.Fatalf("the kept headers: %v %q", err, answer.Header.Values(dbmDoorSentHeader))
	}
	// The browser says "0" on a request the tool reads: the hold says "1".
	f.setAnswer(func(*http.Request) string { return "" })
	got = dbmServe(f, dbmSentPage(f, w, http.MethodPost, "/api/v1/connections", map[string]string{dbmDoorSentHeader: "0"}))
	dbmAssertHold(t, f, w, got, dbmCodeNotAnswering, "1")
	// The browser says "1" on a request that is not sent: the hold says "0".
	_ = os.Remove(f.socket)
	got = dbmServe(f, dbmSentPage(f, w, http.MethodPost, "/api/v1/connections", map[string]string{dbmDoorSentHeader: "1"}))
	dbmAssertHold(t, f, w, got, dbmCodeNotAnswering, "0")
}

// A hold the door answers before anything is sent (too many requests in
// flight for the window: a limit of the door) says "0".
func TestDBManagerHoldBeforeSendingSaysNothingWasSent(t *testing.T) {
	f := newDBMFixture(t)
	w := f.open(t, doorCustomerID, 5, 6, nil)
	s := &f.panel.dbManager
	s.mu.Lock()
	s.windows[w.id].inFlight = dbmInFlightPerWindow
	s.mu.Unlock()
	got := dbmServe(f, dbmSentPage(f, w, http.MethodPost, "/api/v1/connections", nil))
	if got.Code != http.StatusTooManyRequests || got.Header().Get("Retry-After") != "2" || dbmAnswerCode(got) != string(dbmCodeTooMany) || !f.live(w.id) {
		t.Fatalf("too many in flight: %d %s", got.Code, dbmAnswerCode(got))
	}
	dbmAssertSent(t, got.Header(), "0")
	if n, _, _ := f.reached(); n != 0 {
		t.Fatalf("the tool was reached %d times", n)
	}
}

// Every passing code, walked through the door's one writer of refusals
// (dbmRefuseAs) under the door's outermost writer (dbmWriter), as JSON and as
// a page, for the administrator and for a reader who is not: a hold carries
// the header with the door's note ("0", or "1" once the note is set), never a
// value set on the answer before; the general answer of a reader who is not
// the administrator (no Retry-After) and every code that is not passing carry
// none, even when the note is set and a value was set before.
func TestDBManagerEveryHoldSaysOneOfTheTwoValues(t *testing.T) {
	f := newDBMFixture(t)
	p := f.panel
	write := func(code dbmCode, status int, asJSON, admin, note bool, before string) *httptest.ResponseRecorder {
		recorder := httptest.NewRecorder()
		door := &dbmWriter{ResponseWriter: recorder}
		if note {
			door.sent.Store(true)
		}
		if before != "" {
			door.Header().Set(dbmDoorSentHeader, before)
		}
		p.dbmRefuseAs(door, status, code, 0, "", asJSON, admin, 7)
		return recorder
	}
	holds := 0
	for code := range dbmCodePassing {
		for _, asJSON := range []bool{true, false} {
			for _, admin := range []bool{true, false} {
				for _, note := range []bool{false, true} {
					want := "0"
					before := "1"
					if note {
						want, before = "1", "0"
					}
					got := write(code, 0, asJSON, admin, note, before)
					general := !admin && dbmShownCode(code, false) == dbmCodeNotAvailable
					if general {
						if got.Code != dbmGeneralStatus || got.Header().Get("Retry-After") != "" {
							t.Fatalf("%s for a reader who is not the administrator: %d Retry-After %q", code, got.Code, got.Header().Get("Retry-After"))
						}
						dbmAssertSent(t, got.Header(), "")
						continue
					}
					if !dbmStatusPassing(got.Code, got.Header().Get("Retry-After")) || got.Header().Get("X-CelikPanel-Door") != "1" {
						t.Fatalf("%s (json %v, admin %v): %d Retry-After %q is not a marked hold", code, asJSON, admin, got.Code, got.Header().Get("Retry-After"))
					}
					dbmAssertSent(t, got.Header(), want)
					holds++
				}
			}
		}
	}
	if holds == 0 {
		t.Fatal("no hold was walked")
	}
	for code := range dbmWords {
		if _, passing := dbmCodePassing[code]; passing {
			continue
		}
		for _, status := range []int{http.StatusConflict, http.StatusGone, http.StatusServiceUnavailable, http.StatusTooManyRequests} {
			got := write(code, status, true, true, true, "1")
			if dbmStatusPassing(got.Code, got.Header().Get("Retry-After")) {
				t.Fatalf("%s that is not passing was sent as %d", code, got.Code)
			}
			dbmAssertSent(t, got.Header(), "")
		}
	}
}

// The door's holds written outside its writer of refusals say "0" too: the
// screens' own per-address limit and the card's reachability check over its
// limit (neither is ever passed to the tool). Their other answers carry none.
func TestDBManagerHoldsOfTheScreensAndThePingSayNothingWasSent(t *testing.T) {
	f := newDBMFixture(t)
	if got := f.do("/", dbmCall{}); got.Code != http.StatusOK {
		t.Fatalf("the screens: %d", got.Code)
	} else {
		dbmAssertSent(t, got.Header(), "")
	}
	if got := f.do(dbmPingPath, dbmCall{}); got.Code != http.StatusNoContent {
		t.Fatalf("the ping: %d", got.Code)
	} else {
		dbmAssertSent(t, got.Header(), "")
	}
	_, anon, _ := f.panel.dbManager.limiters()
	for anon.allow(dbToolsClientKey(doorClient)) {
	}
	got := f.do("/", dbmCall{})
	if got.Code != http.StatusTooManyRequests || got.Header().Get("Retry-After") == "" || got.Header().Get("X-CelikPanel-Door") != "1" {
		t.Fatalf("the screens over their limit: %d Retry-After %q", got.Code, got.Header().Get("Retry-After"))
	}
	dbmAssertSent(t, got.Header(), "0")
	_, _, pingLimit := f.panel.dbTools.limiters()
	for pingLimit.allow(dbToolsClientKey(doorClient)) {
	}
	got = f.do(dbmPingPath, dbmCall{})
	if got.Code != http.StatusTooManyRequests || got.Header().Get("Retry-After") == "" || got.Header().Get("X-CelikPanel-Door") != "1" {
		t.Fatalf("the ping over its limit: %d Retry-After %q", got.Code, got.Header().Get("Retry-After"))
	}
	dbmAssertSent(t, got.Header(), "0")
}

// dbmRegisterThen is a registration seam that runs a function.
type dbmRegisterThen func(dbmRegistration) error

func (r dbmRegisterThen) Register(_ context.Context, registration dbmRegistration) error {
	return r(registration)
}

// An Open's hold after its registration: the door's fault caught after the
// tool's control socket took the registration's connection says "1"; caught
// before it, "0". An unknown result of the registration says "1"; a refusal
// that nothing was sent says "0".
func TestDBManagerEnterHoldSaysWhetherTheRegistrationWasSent(t *testing.T) {
	for _, x := range []struct {
		name       string
		register   dbmRegisterThen
		code       dbmCode
		wantSent   string
		wantStatus int
	}{
		{"fault after connecting", func(r dbmRegistration) error { r.Connected(); panic("after the connection") }, dbmCodeDoorFault, "1", 503},
		{"fault before connecting", func(dbmRegistration) error { panic("before the connection") }, dbmCodeDoorFault, "0", 503},
		{"no answer in time", func(dbmRegistration) error { return context.DeadlineExceeded }, dbmCodeNotAnswering, "1", 503},
		{"unknown start", func(dbmRegistration) error { return &dbmUnknownResult{Code: string(dbmCodeStartUnknown)} }, dbmCodeStartUnknown, "1", 503},
		{"not started, nothing sent", func(dbmRegistration) error {
			return &dbmSeamRefusal{Code: string(dbmCodeStartUnknown), Status: http.StatusServiceUnavailable}
		}, dbmCodeStartUnknown, "0", 503},
	} {
		t.Run(x.name, func(t *testing.T) {
			f := newDBMFixture(t)
			f.panel.dbManager.seams.registrar = x.register
			got := f.enter(f.mintDBM(t, doorAdminID, 61, 1), doorAdminID, nil, nil)
			if got.Code != x.wantStatus || got.Header().Get("Retry-After") == "" || got.Header().Get("X-CelikPanel-Door") != "1" || dbmAnswerCode(got) != string(x.code) {
				t.Fatalf("enter: %d Retry-After %q code %s", got.Code, got.Header().Get("Retry-After"), dbmAnswerCode(got))
			}
			dbmAssertSent(t, got.Header(), x.wantSent)
		})
	}
}

// dbmKeptInstance is a fake instance that keeps its connections: the first
// request on a connection is answered and the connection kept; any later
// request on it is read and the connection closed without an answer.
type dbmKeptInstance struct {
	mu    sync.Mutex
	lines []dbmInwardLine
}

func (k *dbmKeptInstance) count(method, target string) int {
	k.mu.Lock()
	defer k.mu.Unlock()
	n := 0
	for _, line := range k.lines {
		if line.method == method && line.target == target {
			n++
		}
	}
	return n
}

func newDBMKeptInstance(t *testing.T) *dbmKeptInstance {
	t.Helper()
	dir, err := os.MkdirTemp("", "dbk")
	if err != nil {
		t.Fatal(err)
	}
	socket := filepath.Join(dir, "k.sock")
	listener, err := net.Listen("unix", socket)
	if err != nil {
		t.Fatal(err)
	}
	k := &dbmKeptInstance{}
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go func(conn net.Conn) {
				defer conn.Close()
				_ = conn.SetDeadline(time.Now().Add(10 * time.Second))
				reader := bufio.NewReader(conn)
				for served := 0; ; served++ {
					request, err := http.ReadRequest(reader)
					if err != nil {
						return
					}
					body, _ := io.ReadAll(request.Body)
					k.mu.Lock()
					k.lines = append(k.lines, dbmInwardLine{method: request.Method, target: request.RequestURI, body: string(body)})
					k.mu.Unlock()
					if served > 0 {
						return
					}
					_, _ = io.WriteString(conn, "HTTP/1.1 200 OK\r\nContent-Type: application/json\r\nContent-Length: 11\r\n\r\n{\"ok\":true}")
				}
			}(conn)
		}
	}()
	previous := dbManagerHTTPSocket
	dbManagerHTTPSocket = func(int64) string { return socket }
	t.Cleanup(func() {
		dbManagerHTTPSocket = previous
		_ = listener.Close()
		_ = os.RemoveAll(dir)
	})
	return k
}

// On a connection the door's transport kept from an earlier answer, the tool
// reads a request and closes: Go's transport sends a GET again on a new
// connection (it may repeat a read), so the read reaches the tool twice and
// the second answer passes with no header; it does not send a POST again, so
// the change reaches the tool once and the hold says "1".
func TestDBManagerKeptConnectionClosedUnderARequest(t *testing.T) {
	for _, method := range []string{http.MethodGet, http.MethodPost} {
		t.Run(method, func(t *testing.T) {
			f := newDBMFixture(t)
			w := f.open(t, doorCustomerID, 5, 6, nil)
			k := newDBMKeptInstance(t)
			if warm := dbmServe(f, dbmSentPage(f, w, http.MethodGet, "/api/v1/state", nil)); warm.Code != http.StatusOK {
				t.Fatalf("the first request: %d %s", warm.Code, dbmAnswerCode(warm))
			}
			// Let the transport put the kept connection back before the next
			// request takes it.
			time.Sleep(200 * time.Millisecond)
			got := dbmServe(f, dbmSentPage(f, w, method, "/api/v1/connections", nil))
			if method == http.MethodGet {
				if got.Code != http.StatusOK || k.count(method, "/api/v1/connections") != 2 {
					t.Fatalf("a read on a kept connection: %d reached %d", got.Code, k.count(method, "/api/v1/connections"))
				}
				dbmAssertSent(t, got.Header(), "")
				return
			}
			dbmAssertHold(t, f, w, got, dbmCodeNotAnswering, "1")
			if n := k.count(method, "/api/v1/connections"); n != 1 {
				t.Fatalf("the change reached the tool %d times, want 1", n)
			}
		})
	}
}
