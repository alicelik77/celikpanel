package enginebridge

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/remotebackup"
)

// place is a remote place in memory; fail is what its next answers are.
type place struct {
	mu      sync.Mutex
	objects map[string][]byte
	fail    error
	short   bool
	endless bool
	folders []string
	closed  int
}

func notThere() error { return &remotebackup.Error{Kind: remotebackup.KindNotFound, Op: "get"} }

func (p *place) do(work func() error) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.fail != nil {
		return p.fail
	}
	return work()
}

func (p *place) Put(_ context.Context, key string, r io.Reader) (remotebackup.PutResult, error) {
	body, err := io.ReadAll(r)
	return remotebackup.PutResult{}, errors.Join(err, p.do(func() error { p.objects[key] = body; return nil }))
}

func (p *place) Get(ctx context.Context, key string) (io.ReadCloser, error) {
	return p.GetPart(ctx, key, 0, -1)
}

func (p *place) GetPart(_ context.Context, key string, offset, length int64) (io.ReadCloser, error) {
	var out []byte
	err := p.do(func() error {
		body, ok := p.objects[key]
		if !ok {
			return notThere()
		}
		if out = body[offset:]; length >= 0 {
			out = out[:length]
		}
		if p.short {
			out = out[:len(out)/2]
		}
		return nil
	})
	if p.endless && err == nil {
		return io.NopCloser(io.MultiReader(bytes.NewReader(out), endlessBody{})), nil
	}
	return io.NopCloser(bytes.NewReader(out)), err
}

type endlessBody struct{}

func (endlessBody) Read(b []byte) (int, error) { return len(b), nil }

func (p *place) RemovePartials(context.Context, string, time.Duration) error { return nil }

func (p *place) Stat(_ context.Context, key string) (object remotebackup.Object, err error) {
	return object, p.do(func() error {
		body, ok := p.objects[key]
		if !ok {
			return notThere()
		}
		object = remotebackup.Object{Key: key, Size: int64(len(body))}
		return nil
	})
}

func (p *place) List(_ context.Context, prefix string) (out []remotebackup.Object, err error) {
	return out, p.do(func() error {
		for key, body := range p.objects {
			if strings.HasPrefix(key, prefix) {
				out = append(out, remotebackup.Object{Key: key, Size: int64(len(body))})
			}
		}
		return nil
	})
}

func (p *place) Delete(_ context.Context, key string) error {
	return p.do(func() error { delete(p.objects, key); return nil })
}

func (p *place) RemoveFolder(_ context.Context, prefix string) error {
	p.folders = append(p.folders, prefix)
	return nil
}

func (p *place) Close() error { p.mu.Lock(); p.closed++; p.mu.Unlock(); return nil }

type locks struct {
	mu    sync.Mutex
	names []string
	fail  error
}

func (l *locks) Noted(name string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.names = append(l.names, name)
	return l.fail
}

func (l *locks) Gone(name string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.names = slices.DeleteFunc(l.names, func(one string) bool { return one == name })
}

func (l *locks) Own(name string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return slices.Contains(l.names, name)
}

const box = "srv/mail-00000000/a.test-d1/box-a-m1"

func named(content string) string {
	sum := sha256.Sum256([]byte(content))
	return hex.EncodeToString(sum[:])
}

func bridgeOf(work Work) (*Bridge, *place, *locks) {
	p, l := &place{objects: map[string][]byte{}}, &locks{}
	return New(box, work, l, func(context.Context) (remotebackup.PartStore, error) { return p, nil }), p, l
}

func ask(b *Bridge, method, path, body, part string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, "http://place"+path, strings.NewReader(body))
	if part != "" {
		r.Header.Set("Range", part)
	}
	w := httptest.NewRecorder()
	b.ServeHTTP(w, r)
	return w
}

// What the engine may change is bound to the work it was started for.
func TestTheWorkSaysWhatMayBeChanged(t *testing.T) {
	object := named("content")
	for name, one := range map[string]struct {
		work             Work
		stored, unstored []string
		removed          bool
	}{
		"make":  {Work{Create: true}, []string{"config", "keys/" + object, "locks/" + object}, []string{"snapshots/" + object, "index/" + object, "data/" + object}, false},
		"send":  {Work{Write: true}, []string{"locks/" + object, "snapshots/" + object, "index/" + object, "data/" + object}, []string{"config", "keys/" + object}, false},
		"keep":  {Work{Remove: true}, []string{"locks/" + object, "index/" + object, "data/" + object}, []string{"config", "keys/" + object, "snapshots/" + object}, true},
		"check": {Work{}, []string{"locks/" + object}, []string{"config", "keys/" + object, "snapshots/" + object, "index/" + object, "data/" + object}, false},
	} {
		b, p, _ := bridgeOf(one.work)
		for _, key := range one.stored {
			if got := ask(b, http.MethodPost, Path+key, "content", ""); got.Code != http.StatusOK {
				t.Errorf("%s: %s was refused: %d", name, key, got.Code)
			}
		}
		held := len(p.objects)
		for _, key := range one.unstored {
			if got := ask(b, http.MethodPost, Path+key, "content", ""); got.Code != http.StatusForbidden {
				t.Errorf("%s: %s was stored: %d", name, key, got.Code)
			}
		}
		if len(p.objects) != held {
			t.Errorf("%s: a refused object is at the place", name)
		}
		for _, kind := range []string{"snapshots", "index"} {
			p.objects[box+"/"+kind+"/"+object] = []byte("x")
			if got := ask(b, http.MethodDelete, Path+kind+"/"+object, "", ""); (got.Code == http.StatusOK) != one.removed {
				t.Errorf("%s: deleting %s answered %d", name, kind, got.Code)
			}
		}
		for _, key := range []string{"config", "keys/" + object} {
			if got := ask(b, http.MethodDelete, Path+key, "", ""); got.Code != http.StatusForbidden {
				t.Errorf("%s: %s could be deleted", name, key)
			}
		}
	}
}

func TestNothingOutsideTheMailboxIsNamed(t *testing.T) {
	b, p, _ := bridgeOf(Work{Create: true, Write: true, Remove: true})
	object := named("content")
	p.objects["srv/mail-00000000/a.test-d1/box-b-m2/config"] = []byte("another mailbox")
	for _, path := range []string{"/", "/config", Path + "../box-b-m2/config", Path + "data/../../box-b-m2/config", Path + "keys/../config", Path + "data/ab/" + object,
		Path + "data/" + strings.ToUpper(object), Path + "other/" + object, Path + "config/" + object, Path + "data/" + object + "/x", Path + "locks", Path + "other/"} {
		for _, method := range []string{http.MethodGet, http.MethodHead, http.MethodPost, http.MethodDelete} {
			if got := ask(b, method, path, "content", ""); got.Code < 300 {
				t.Errorf("%s %s answered %d", method, path, got.Code)
			}
		}
	}
	if len(p.objects) != 1 {
		t.Fatalf("stored: %v", p.objects)
	}
	if got := ask(b, http.MethodPost, Path+"data/"+object, "content", ""); got.Code != http.StatusOK || p.objects[box+"/data/"+object[:2]+"/"+object] == nil {
		t.Fatalf("an ordinary object: %d %v", got.Code, p.objects)
	}
	list := ask(b, http.MethodGet, Path+"data/", "", "")
	if list.Header().Get("Content-Type") != listType || list.Body.String() != `[{"name":"`+object+`","size":7}]`+"\n" {
		t.Fatalf("list = %s", list.Body.String())
	}
}

// Half an object, another content than its name says, or a second store never
// reach the place.
func TestOnlyWholeObjectsAreStored(t *testing.T) {
	b, p, _ := bridgeOf(Work{Create: true, Write: true})
	if got := ask(b, http.MethodPost, Path+"data/"+named("content"), "contemt", ""); got.Code != http.StatusBadRequest {
		t.Fatalf("another content: %d", got.Code)
	}
	r := httptest.NewRequest(http.MethodPost, "http://place"+Path+"data/"+named("content"), strings.NewReader("cont"))
	r.ContentLength = 7
	w := httptest.NewRecorder()
	b.ServeHTTP(w, r)
	if w.Code != http.StatusBadRequest || len(p.objects) != 0 {
		t.Fatalf("half an object: %d, %v", w.Code, p.objects)
	}
	r.ContentLength = maxObject + 1
	w = httptest.NewRecorder()
	b.ServeHTTP(w, r)
	if w.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("a giant object: %d", w.Code)
	}
	if got := ask(b, http.MethodPost, Path+"config", "one", ""); got.Code != http.StatusOK {
		t.Fatal("the store was not made")
	}
	if got := ask(b, http.MethodPost, Path+"config", "two", ""); got.Code != http.StatusForbidden || string(p.objects[box+"/config"]) != "one" {
		t.Fatal("a store was made over")
	}
}

func TestPartsAreExact(t *testing.T) {
	b, p, _ := bridgeOf(Work{})
	object := named("0123456789")
	p.objects[box+"/data/"+object[:2]+"/"+object] = []byte("0123456789")
	for part, want := range map[string]string{"": "0123456789", "bytes=2-5": "2345", "bytes=7-": "789"} {
		if got := ask(b, http.MethodGet, Path+"data/"+object, "", part); got.Body.String() != want || (part != "") != (got.Code == http.StatusPartialContent) {
			t.Errorf("%q: %d %q", part, got.Code, got.Body.String())
		}
	}
	for _, part := range []string{"bytes=5-2", "bytes=-3", "bytes=0-1,3-4", "lines=1-2"} {
		if got := ask(b, http.MethodGet, Path+"data/"+object, "", part); got.Code != http.StatusRequestedRangeNotSatisfiable {
			t.Errorf("%q: %d", part, got.Code)
		}
	}
	p.short = true
	func() {
		defer func() {
			if recover() != http.ErrAbortHandler {
				t.Error("a short answer looked like a whole one")
			}
		}()
		ask(b, http.MethodGet, Path+"data/"+object, "", "bytes=2-5")
	}()
}

// Only a lock this server put there is taken back, and it is noted first.
func TestLocks(t *testing.T) {
	b, p, l := bridgeOf(Work{Remove: true})
	mine, other := named("mine"), named("other")
	p.objects[box+"/locks/"+other] = []byte("other")
	if got := ask(b, http.MethodPost, Path+"locks/"+mine, "mine", ""); got.Code != http.StatusOK || !l.Own(mine) {
		t.Fatal("the own lock is not noted")
	}
	if got := ask(b, http.MethodDelete, Path+"locks/"+other, "", ""); got.Code != http.StatusForbidden {
		t.Fatalf("another's lock was taken away: %d", got.Code)
	}
	if err := Unlock(t.Context(), p, box, []string{mine, "../../config"}, l.Gone); err != nil || len(l.names) != 0 {
		t.Fatal(err, l.names)
	}
	if len(p.objects) != 1 || p.objects[box+"/locks/"+other] == nil {
		t.Fatalf("left: %v", p.objects)
	}
	l.fail = errors.New("the disk is full")
	if got := ask(b, http.MethodPost, Path+"locks/"+mine, "mine", ""); got.Code == http.StatusOK || p.objects[box+"/locks/"+mine] != nil {
		t.Fatal("a lock that could not be noted was stored")
	}
}

// What cannot pass ends the run at once; a broken line does not.
func TestDead(t *testing.T) {
	b, p, _ := bridgeOf(Work{})
	dead := func() bool {
		select {
		case <-b.Dead():
			return true
		default:
			return false
		}
	}
	ask(b, http.MethodHead, Path+"config", "", "") // nothing there is an answer
	if b.Fault() != nil || dead() {
		t.Fatal("an empty place is a fault")
	}
	p.fail = &remotebackup.Error{Kind: remotebackup.KindNetwork, Op: "get", Message: "broken"}
	ask(b, http.MethodHead, Path+"config", "", "")
	if b.Fault() == nil || dead() {
		t.Fatal("a broken line ended the run")
	}
	p.fail = nil
	ask(b, http.MethodHead, Path+"config", "", "")
	if b.Fault() != nil {
		t.Fatal("the fault stayed after an answer")
	}
	p.fail = &remotebackup.Error{Kind: remotebackup.KindCredentials, Op: "get", Message: "refused"}
	ask(b, http.MethodHead, Path+"config", "", "")
	if remotebackup.KindOf(b.Fault()) != remotebackup.KindCredentials || !dead() {
		t.Fatalf("refused credentials: %v", b.Fault())
	}
}

// The engine writes to this server's disk what it is sent before it looks at
// it: an object that does not end is broken off, and the run with it.
func TestWhatComesBackIsBounded(t *testing.T) {
	for kind, most := range map[string]int64{"snapshots": maxSmall, "keys": maxSmall, "locks": maxSmall, "index": maxObject, "data": maxObject} {
		b, p, _ := bridgeOf(Work{})
		p.endless = true
		name := named("x")
		p.objects[b.key(kind, name)] = []byte("x")
		func() {
			defer func() {
				if recover() != http.ErrAbortHandler {
					t.Error(kind, "an endless object looked like a whole one")
				}
			}()
			ask(b, http.MethodGet, Path+kind+"/"+name, "", "")
		}()
		if _, received := b.Moved(); received > most+64<<10 {
			t.Errorf("%s: %d bytes were taken", kind, received)
		}
		if remotebackup.KindOf(b.Fault()) != remotebackup.KindIntegrity {
			t.Errorf("%s: fault %v", kind, b.Fault())
		}
		select {
		case <-b.Dead():
		default:
			t.Errorf("%s: the run goes on asking", kind)
		}
		if got := ask(b, http.MethodGet, Path+kind+"/"+name, "", "bytes=0-999999999"); got.Code != http.StatusRequestedRangeNotSatisfiable {
			t.Errorf("%s: a part larger than an object: %d", kind, got.Code)
		}
	}
}

func TestLookAndRemove(t *testing.T) {
	_, p, _ := bridgeOf(Work{})
	look := func() Found {
		t.Helper()
		found, err := Look(t.Context(), p, box)
		if err != nil {
			t.Fatal(err)
		}
		return found
	}
	p.objects[box+"/keys/"+named("k")] = []byte("k")
	if found := look(); found != (Found{}) || len(p.objects) != 0 {
		t.Fatalf("a cut-off beginning: %+v, %v", found, p.objects)
	}
	p.objects[box+"/data/ab/"+named("d")] = []byte("d")
	if !look().Other {
		t.Fatal("content without a store is not seen")
	}
	p.objects[box+"/config"] = []byte("settings")
	if found := look(); found.Identity != named("settings") || found.Other {
		t.Fatalf("a store: %+v", found)
	}
	p.objects[box+"/snapshots/"+named("s")] = nil
	if copies, err := Copies(t.Context(), p, box); err != nil || !slices.Equal(copies, []string{named("s")}) {
		t.Fatalf("copies: %v, %v", copies, err)
	}
	p.objects[box+"/snapshots/"+named("s")], p.objects["srv/other"], p.objects[box+"-2/config"] = nil, nil, nil
	if err := Remove(t.Context(), p, box); err != nil || len(p.objects) != 2 || !slices.Equal(p.folders, []string{box}) {
		t.Fatalf("after removing: %v, %v, %v", err, p.objects, p.folders)
	}
	p.fail = &remotebackup.Error{Kind: remotebackup.KindNetwork, Op: "get"}
	if _, err := Look(t.Context(), p, box); err == nil {
		t.Fatal("a place that did not answer looks empty")
	}
}

// Only a program of root's is answered.
func TestServeAnswersOnlyRoot(t *testing.T) {
	saved := peerIsRoot
	defer func() { peerIsRoot = saved }()
	socket := filepath.Join(t.TempDir(), "s")
	for _, root := range []bool{true, false} {
		peerIsRoot = func(net.Conn) bool { return root }
		b, p, _ := bridgeOf(Work{})
		p.objects[box+"/config"] = []byte("settings")
		listener, err := net.Listen("unix", socket)
		if err != nil {
			t.Fatal(err)
		}
		ctx, stop := context.WithCancel(t.Context())
		served := make(chan error, 1)
		go func() { served <- b.Serve(ctx, listener) }()
		client := &http.Client{Timeout: 5 * time.Second, Transport: &http.Transport{DisableKeepAlives: true,
			DialContext: func(context.Context, string, string) (net.Conn, error) { return net.Dial("unix", socket) }}}
		answer, err := client.Get("http://place" + Path + "config")
		if (err == nil) != root {
			t.Fatalf("root %v: %v", root, err)
		}
		if err == nil {
			body, _ := io.ReadAll(answer.Body)
			answer.Body.Close()
			if string(body) != "settings" {
				t.Fatalf("answer = %q", body)
			}
		}
		stop()
		if err := <-served; err != nil {
			t.Fatal(err)
		}
		if root && p.closed != 1 {
			t.Fatal("the connection to the place stays open")
		}
	}
}

// A connection that broke is remembered although the next try went through;
// since when nothing comes is known while it lasts, and only then.
func TestLostAndSilent(t *testing.T) {
	b, p, _ := bridgeOf(Work{Write: true})
	put := func(content string) int {
		return ask(b, http.MethodPost, Path+"data/"+named(content), content, "").Code
	}
	if put("a") != http.StatusOK || b.Lost() || !b.Silent().IsZero() {
		t.Fatal("a good line")
	}
	p.fail = &remotebackup.Error{Kind: remotebackup.KindPermission, Op: "put"}
	if put("b") == http.StatusOK || b.Lost() || !b.Silent().IsZero() {
		t.Fatal("a refusal counts as a broken line")
	}
	p.fail = &remotebackup.Error{Kind: remotebackup.KindNetwork, Op: "put"}
	begun := time.Now()
	if put("b") == http.StatusOK || !b.Lost() || b.Silent().Before(begun) {
		t.Fatalf("a broken line: %v, %v", b.Lost(), b.Silent())
	}
	since := b.Silent()
	if put("b"); b.Silent() != since {
		t.Fatal("it begins anew with every try")
	}
	p.fail = nil
	if put("b") != http.StatusOK || !b.Lost() || !b.Silent().IsZero() {
		t.Fatalf("after the next try: %v, %v", b.Lost(), b.Silent())
	}
}

// brokeOff is a connection whose own tries hid that the line broke.
type brokeOff struct{ *place }

func (brokeOff) BrokeOff() bool { return true }

func TestLostBehindTheStoresOwnTries(t *testing.T) {
	p := &place{objects: map[string][]byte{}}
	b := New(box, Work{Write: true}, &locks{}, func(context.Context) (remotebackup.PartStore, error) { return brokeOff{p}, nil })
	if got := ask(b, http.MethodPost, Path+"data/"+named("a"), "a", ""); got.Code != http.StatusOK || !b.Lost() {
		t.Fatalf("%d, %v", got.Code, b.Lost())
	}
}

// cut sends nothing of what is there.
type cut struct{ *place }

func (cut) Get(context.Context, string) (io.ReadCloser, error) {
	return io.NopCloser(strings.NewReader("")), nil
}

// An empty settings file is known by two answers of the place; a place that
// does not answer, or sends nothing of a file with content, is not that.
func TestLookEmptySettings(t *testing.T) {
	p := &place{objects: map[string][]byte{box + "/config": {}, box + "/snapshots/" + named("s"): nil}}
	if found, err := Look(t.Context(), p, box); err != nil || !found.Empty || found.Other || found.Identity != "" || len(p.objects) != 2 {
		t.Fatalf("empty: %+v, %v", found, err)
	}
	p.objects[box+"/config"] = []byte("settings")
	if found, err := Look(t.Context(), cut{p}, box); err == nil || found.Empty || remotebackup.KindOf(err) != remotebackup.KindIntegrity {
		t.Fatalf("an answer without content: %+v, %v", found, err)
	}
	if found, err := Look(t.Context(), p, box); err != nil || found.Empty {
		t.Fatalf("with settings: %+v, %v", found, err)
	}
	p.fail = &remotebackup.Error{Kind: remotebackup.KindNetwork, Op: "get"}
	if found, err := Look(t.Context(), p, box); err == nil || found.Empty {
		t.Fatalf("no answer: %+v", found)
	}
}
