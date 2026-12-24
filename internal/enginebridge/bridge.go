// Package enginebridge is the Panel's half of the mail copies' backup engine
// (23 Dec 2026, design "Mail backup", slice 3; D-056). The engine runs in a
// box without a network (cmd/agent/mail_engine*.go); what it wants to store or
// read it asks for over one local socket, and this package answers from the
// remote place (internal/remotebackup). So the pinned server key, the rule
// that a customer's place must be a public address, and the credentials of
// the place stay in the Panel: the engine never sees them.
//
// The engine of today is restic, and what is spoken on the socket is its
// published REST protocol, version 2. What lies at the remote place is
// restic's own standard folder layout (config, keys, locks, snapshots, index,
// data/<two letters>), so its owner opens it without CelikPanel over S3 or
// SFTP. Another engine brings its own cmd/agent half and, if it speaks another
// protocol, its own half here; nothing else knows either.
//
// What the engine may do depends on the work it was started for: only keeping
// may remove copies, only the very first run may make a store, and it can
// name no object outside its mailbox's own folder.
//
// Posta kopyalarının yedek programı ağsız bir kutuda çalışır; uzak yerden
// istediğini tek bir yerel soketten bu paket verir. Uzak yerin kimlik
// bilgileri panelde kalır.
package enginebridge

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/alicelik/celikpanel/internal/remotebackup"
)

const (
	// Path is where the store is on the socket.
	Path = "/store/"
	// Connections is how many requests are worked on at once; each has a
	// connection to the place of its own.
	Connections = 3
	// maxObject bounds one stored object; it is held in memory until its
	// checksum is known. The engine's objects are about 16 MB, never more
	// than a few times that.
	maxObject = 128 << 20
	// maxSmall bounds what is no mail and no list of it: the settings, a key,
	// a lock, the head of a copy. They are some hundred bytes.
	maxSmall = 1 << 20
	listType = "application/vnd.x.restic.rest.v2"
)

// Work names what the engine was started for.
type Work struct {
	Create bool // make the store: it may write the store's settings and key
	Write  bool // add a copy
	Remove bool // take old copies away
}

// Locks remembers the locks the engine puts into the store, so that one it
// could not take away again (it was killed, the line broke) is known to be
// this server's own. Noted is called before the lock is stored.
type Locks interface {
	Noted(name string) error
	Gone(name string)
	Own(name string) bool
}

// Bridge answers one run of the engine.
type Bridge struct {
	folder string
	work   Work
	locks  Locks
	open   func(context.Context) (remotebackup.PartStore, error)

	slots chan struct{}
	mu    sync.Mutex
	idle  []remotebackup.PartStore
	fault error
	dead  chan struct{}
	shut  bool

	broken, lost   atomic.Bool
	sent, received atomic.Int64

	// lostAt: when the first request broke off since the place answered last.
	// waiting is how many requests wait for the place, moved when something of
	// them moved last.
	lostAt  time.Time
	waiting int
	moved   time.Time
}

// New makes the bridge of one mailbox's folder at the place. open connects to
// the place; it is called for each connection.
func New(folder string, work Work, locks Locks, open func(context.Context) (remotebackup.PartStore, error)) *Bridge {
	return &Bridge{folder: folder, work: work, locks: locks, open: open,
		slots: make(chan struct{}, Connections), dead: make(chan struct{})}
}

// Fault is the last thing the place refused or failed with; nil when the last
// request to it worked. It never carries a secret (remotebackup.Error).
func (b *Bridge) Fault() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.fault
}

// Dead is closed when trying again cannot help: the credentials were refused,
// the place is full, its key changed and the like. The engine would go on
// asking for a quarter of an hour.
func (b *Bridge) Dead() <-chan struct{} { return b.dead }

// Moved is how many bytes went to the place and came from it.
func (b *Bridge) Moved() (sent, received int64) { return b.sent.Load(), b.received.Load() }

// Broken: something could not be stored whole. What the place did not take
// may lie there as a half file under a hidden name.
func (b *Bridge) Broken() bool { return b.broken.Load() }

// Lost: the connection to the place broke during this run, also when the same
// request went through on another one. A place that lost its power can have
// lost what it said it had stored.
func (b *Bridge) Lost() bool { return b.lost.Load() }

// Silent says since when nothing came from the place although it was asked;
// zero while it answers. On a slow line a request can wait for a while, so
// this is a reason to ask the place, not yet a proof that it is gone.
func (b *Bridge) Silent() time.Time {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.lostAt.IsZero() && b.waiting > 0 {
		return b.moved
	}
	return b.lostAt
}

// movedNow: something went to the place or came from it.
func (b *Bridge) movedNow() {
	b.mu.Lock()
	b.moved = time.Now()
	b.mu.Unlock()
}

// Close ends every connection to the place; nothing is answered any more.
func (b *Bridge) Close() {
	b.mu.Lock()
	idle := b.idle
	b.idle, b.shut = nil, true
	b.mu.Unlock()
	for _, store := range idle {
		store.Close()
	}
}

// with runs one request on a connection of its own.
func (b *Bridge) with(ctx context.Context, do func(remotebackup.PartStore) error) error {
	select {
	case b.slots <- struct{}{}:
	case <-ctx.Done():
		return ctx.Err()
	}
	defer func() { <-b.slots }()
	b.mu.Lock()
	if b.shut {
		b.mu.Unlock()
		return errors.New("the run ended")
	}
	var store remotebackup.PartStore
	if n := len(b.idle); n > 0 {
		store, b.idle = b.idle[n-1], b.idle[:n-1]
	}
	if b.waiting++; b.waiting == 1 {
		b.moved = time.Now()
	}
	b.mu.Unlock()
	var err error
	if store == nil {
		store, err = b.open(ctx)
	}
	if err == nil {
		err = do(store)
	}
	kind := remotebackup.KindOf(err)
	b.mu.Lock()
	defer b.mu.Unlock()
	b.waiting--
	if again, ok := store.(interface{ BrokeOff() bool }); ok && again.BrokeOff() {
		b.lost.Store(true)
	}
	if store != nil {
		// A connection that broke, or was cut off by the caller, is not used
		// again.
		if b.shut || kind == remotebackup.KindNetwork {
			go store.Close()
		} else {
			b.idle = append(b.idle, store)
		}
	}
	switch {
	case ctx.Err() != nil, errors.Is(err, errLeft):
		return err
	case kind == remotebackup.KindNetwork:
		b.lost.Store(true)
		if b.lostAt.IsZero() {
			b.lostAt = time.Now()
		}
	default:
		b.lostAt, b.moved = time.Time{}, time.Now()
	}
	switch {
	case err == nil || kind == remotebackup.KindNotFound:
		b.fault = nil
	default:
		b.fault = err
		if errors.Is(err, errTooMuch) || !remotebackup.Transient(err) && kind != remotebackup.KindIntegrity {
			select {
			case <-b.dead:
			default:
				close(b.dead)
			}
		}
	}
	return err
}

var objectName = regexp.MustCompile(`^[0-9a-f]{64}$`)

// key is the object's place below the mailbox's folder, "" when the engine
// asks for something that is not in a store.
func (b *Bridge) key(kind, name string) string {
	switch kind {
	case "config":
		if name == "" {
			return b.folder + "/config"
		}
	case "keys", "locks", "snapshots", "index":
		if objectName.MatchString(name) {
			return b.folder + "/" + kind + "/" + name
		}
	case "data":
		if objectName.MatchString(name) {
			return b.folder + "/data/" + name[:2] + "/" + name
		}
	}
	return ""
}

func (b *Bridge) mayStore(kind string) bool {
	switch kind {
	case "config", "keys":
		return b.work.Create
	case "locks":
		return true
	case "snapshots":
		return b.work.Write
	case "index", "data": // taking copies away packs the rest anew
		return b.work.Write || b.work.Remove
	}
	return false
}

func (b *Bridge) mayRemove(kind, name string) bool {
	switch kind {
	case "locks":
		return b.locks.Own(name)
	case "snapshots", "index", "data":
		return b.work.Remove
	}
	return false
}

func (b *Bridge) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	rest, ok := strings.CutPrefix(r.URL.Path, Path)
	if !ok {
		http.NotFound(w, r)
		return
	}
	kind, name, isObject := strings.Cut(rest, "/")
	if rest == "" {
		// "Make the store": its folders come by themselves with the objects.
		if r.Method == http.MethodPost && r.URL.Query().Get("create") == "true" && b.work.Create {
			w.WriteHeader(http.StatusOK)
			return
		}
		http.Error(w, "refused", http.StatusForbidden)
		return
	}
	if isObject && name == "" {
		if r.Method != http.MethodGet {
			http.Error(w, "refused", http.StatusForbidden)
			return
		}
		b.list(w, r, kind)
		return
	}
	key := b.key(kind, name)
	if key == "" {
		http.Error(w, "refused", http.StatusForbidden)
		return
	}
	switch r.Method {
	case http.MethodHead:
		b.head(w, r, key)
	case http.MethodGet:
		b.get(w, r, key, largest(kind))
	case http.MethodPost:
		if !b.mayStore(kind) {
			http.Error(w, "refused", http.StatusForbidden)
			return
		}
		b.put(w, r, kind, name, key)
	case http.MethodDelete:
		if !b.mayRemove(kind, name) {
			http.Error(w, "refused", http.StatusForbidden)
			return
		}
		if err := b.with(r.Context(), func(s remotebackup.PartStore) error { return s.Delete(r.Context(), key) }); err != nil {
			failed(w, err)
			return
		}
		if kind == "locks" {
			b.locks.Gone(name)
		}
		w.WriteHeader(http.StatusOK)
	default:
		http.Error(w, "refused", http.StatusMethodNotAllowed)
	}
}

func failed(w http.ResponseWriter, err error) {
	switch remotebackup.KindOf(err) {
	case remotebackup.KindNotFound:
		http.Error(w, "not there", http.StatusNotFound)
	default:
		http.Error(w, "the remote place did not do it", http.StatusInternalServerError)
	}
}

func (b *Bridge) head(w http.ResponseWriter, r *http.Request, key string) {
	var object remotebackup.Object
	err := b.with(r.Context(), func(s remotebackup.PartStore) (err error) {
		object, err = s.Stat(r.Context(), key)
		return err
	})
	if err != nil {
		failed(w, err)
		return
	}
	w.Header().Set("Content-Length", strconv.FormatInt(object.Size, 10))
}

func (b *Bridge) list(w http.ResponseWriter, r *http.Request, kind string) {
	switch kind {
	case "keys", "locks", "snapshots", "index", "data":
	default:
		http.Error(w, "refused", http.StatusForbidden)
		return
	}
	type entry struct {
		Name string `json:"name"`
		Size int64  `json:"size"`
	}
	out := []entry{}
	err := b.with(r.Context(), func(s remotebackup.PartStore) error {
		objects, err := s.List(r.Context(), b.folder+"/"+kind+"/")
		for _, one := range objects {
			name := one.Key[strings.LastIndexByte(one.Key, '/')+1:]
			if b.key(kind, name) == one.Key {
				out = append(out, entry{name, one.Size})
			}
		}
		return err
	})
	if err != nil && remotebackup.KindOf(err) != remotebackup.KindNotFound {
		failed(w, err)
		return
	}
	w.Header().Set("Content-Type", listType)
	_ = json.NewEncoder(w).Encode(out)
}

var askedPart = regexp.MustCompile(`^bytes=([0-9]{1,18})-([0-9]{0,18})$`)

// largest is what one object of a kind may have. What the place sends is
// written to this server's disk by the engine before it looks at it.
func largest(kind string) int64 {
	if kind == "data" || kind == "index" {
		return maxObject
	}
	return maxSmall
}

var errTooMuch = &remotebackup.Error{Kind: remotebackup.KindIntegrity, Op: "get", Message: "the storage sends more than was stored there"}

func (b *Bridge) get(w http.ResponseWriter, r *http.Request, key string, most int64) {
	offset, length, status := int64(0), int64(-1), http.StatusOK
	if asked := r.Header.Get("Range"); asked != "" {
		part := askedPart.FindStringSubmatch(asked)
		if part == nil {
			http.Error(w, "refused", http.StatusRequestedRangeNotSatisfiable)
			return
		}
		offset, _ = strconv.ParseInt(part[1], 10, 64)
		if part[2] != "" {
			last, _ := strconv.ParseInt(part[2], 10, 64)
			if last < offset {
				http.Error(w, "refused", http.StatusRequestedRangeNotSatisfiable)
				return
			}
			length = last - offset + 1
		}
		status = http.StatusPartialContent
	}
	if length > most {
		http.Error(w, "refused", http.StatusRequestedRangeNotSatisfiable)
		return
	}
	begun := false
	err := b.with(r.Context(), func(s remotebackup.PartStore) error {
		var body io.ReadCloser
		var err error
		if offset == 0 && length < 0 {
			body, err = s.Get(r.Context(), key)
		} else {
			body, err = s.GetPart(r.Context(), key, offset, length)
		}
		if err != nil {
			return err
		}
		defer body.Close()
		// What was asked for, or what the place announces, is what goes on:
		// not a byte more, and less is a broken answer.
		length := length
		if sized, ok := body.(interface{ Size() int64 }); ok && length < 0 {
			length = sized.Size()
		}
		if length > most {
			return errTooMuch
		}
		if length >= 0 {
			w.Header().Set("Content-Length", strconv.FormatInt(length, 10))
			most = length
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		begun = true
		w.WriteHeader(status)
		from := &countedBody{r: body, b: b}
		n, err := io.Copy(w, io.LimitReader(from, most))
		if err != nil && !from.failed {
			return errLeft
		}
		if err == nil && n == most {
			if more, _ := io.ReadFull(body, make([]byte, 1)); more > 0 {
				err = errTooMuch
			}
		}
		if err == nil && length >= 0 && n != length {
			err = &remotebackup.Error{Kind: remotebackup.KindProvider, Op: "get", Message: "the storage sent less than was asked for"}
		}
		return err
	})
	if err == nil {
		return
	}
	if begun {
		panic(http.ErrAbortHandler) // the engine sees a broken answer, never a short one
	}
	failed(w, err)
}

// errLeft: the engine did not take the answer; that says nothing of the place.
var errLeft = errors.New("the engine did not take the answer")

type countedBody struct {
	r      io.Reader
	b      *Bridge
	failed bool
}

func (c *countedBody) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.failed = err != nil && err != io.EOF
	c.b.received.Add(int64(n))
	c.b.movedNow()
	return n, err
}

// sentBody is read as the place takes it, piece by piece.
type sentBody struct {
	io.Reader
	b *Bridge
}

func (s sentBody) Read(p []byte) (int, error) { s.b.movedNow(); return s.Reader.Read(p) }

func (b *Bridge) put(w http.ResponseWriter, r *http.Request, kind, name, key string) {
	if r.ContentLength < 0 || r.ContentLength > maxObject {
		http.Error(w, "too large", http.StatusRequestEntityTooLarge)
		return
	}
	// The whole object is here, and is what its name says, before anything
	// is sent: a broken line never puts half an object at the place, or over
	// a good one.
	body := make([]byte, r.ContentLength)
	if _, err := io.ReadFull(r.Body, body); err != nil {
		http.Error(w, "incomplete", http.StatusBadRequest)
		return
	}
	sum := sha256.Sum256(body)
	if kind != "config" && hex.EncodeToString(sum[:]) != name {
		http.Error(w, "the checksum differs", http.StatusBadRequest)
		return
	}
	err := b.with(r.Context(), func(s remotebackup.PartStore) error {
		if kind == "config" {
			// A store that is there is never made over.
			if _, err := s.Stat(r.Context(), key); err == nil {
				return errThere
			} else if remotebackup.KindOf(err) != remotebackup.KindNotFound {
				return err
			}
		}
		if kind == "locks" {
			if err := b.locks.Noted(name); err != nil {
				return fmt.Errorf("the lock could not be noted: %w", err)
			}
		}
		_, err := s.Put(r.Context(), key, sentBody{bytes.NewReader(body), b})
		if err != nil {
			b.broken.Store(true)
		}
		return err
	})
	switch {
	case errors.Is(err, errThere):
		http.Error(w, "already there", http.StatusForbidden)
	case err != nil:
		failed(w, err)
	default:
		b.sent.Add(int64(len(body)))
		w.WriteHeader(http.StatusOK)
	}
}

var errThere = &remotebackup.Error{Kind: remotebackup.KindIntegrity, Op: "put", Message: "a store is already there"}

// Serve answers on the listener until ctx ends. Only a program of root's is
// answered: the engine's box is made by the Agent.
func (b *Bridge) Serve(ctx context.Context, listener net.Listener) error {
	server := &http.Server{Handler: b, ReadHeaderTimeout: time.Minute, MaxHeaderBytes: 64 << 10,
		BaseContext: func(net.Listener) context.Context { return ctx }}
	stop := context.AfterFunc(ctx, func() { server.Close() })
	defer stop()
	defer b.Close()
	err := server.Serve(rootOnly{listener})
	if ctx.Err() != nil {
		return nil
	}
	return err
}

type rootOnly struct{ net.Listener }

// peerIsRoot is a seam for tests.
var peerIsRoot = connectionOfRoot

func (l rootOnly) Accept() (net.Conn, error) {
	for {
		conn, err := l.Listener.Accept()
		if err != nil || peerIsRoot(conn) {
			return conn, err
		}
		conn.Close()
	}
}
