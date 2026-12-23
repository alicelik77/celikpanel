package membership

// Sessions. A signed-in member has a session file in <private>/sessions (named go-sess_<id>,
// 0600, written beside and renamed into place), 12 hours at most, with a new id at sign-in and
// after a password change. Nothing is stored for a visitor who is not signed in: what his pages
// need (the form value, the language, a notice) travels in a cookie this program signs, so page
// views without a cookie cost no file and no lock.

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

const (
	sessionLifetime = 43200 // seconds, from the sign-in
	visitorLifetime = 7200  // seconds, from the last page a visitor was shown

	// Requests with one session id are answered one after the other. More than sessionQueue
	// waiting, or a wait longer than sessionWait, is answered 503.
	sessionQueue = 8
	sessionWait  = 5 * time.Second
	// sessionSweep is the time between two clean-ups of ended session files. Files are made
	// only by signing in, so that is when it is looked at.
	sessionSweep = 600 // seconds
)

var errSessionBusy = errors.New("membership: too many requests at once in one session")

type sessionData struct {
	Created *int64  `json:"created,omitempty"`
	CSRF    string  `json:"csrf,omitempty"`
	Lang    string  `json:"lang,omitempty"`
	Member  *int64  `json:"member,omitempty"`
	Epoch   *int64  `json:"epoch,omitempty"`
	Notice  string  `json:"notice,omitempty"`
	Issued  *Issued `json:"issued,omitempty"`
}

// sessions is what a Handler keeps about sessions in memory. Only one process serves the
// folder, so the locks live here and hold no thread while they wait.
type sessions struct {
	mu    sync.Mutex
	key   [32]byte // signs the visitors' cookies; as long-lived as the process
	made  bool
	held  map[string]*sessionLock
	swept int64
}

type sessionLock struct {
	turn  chan struct{} // holds one value while a request has the session
	users int           // the one that has it and those that wait
}

// lock gives the session id to this request alone until the answer is called: a request still
// in flight can never write back a session that a sign-out ended meanwhile.
func (k *sessions) lock(ctx context.Context, id string) (func(), error) {
	k.mu.Lock()
	l := k.held[id]
	if l == nil {
		if k.held == nil {
			k.held = map[string]*sessionLock{}
		}
		l = &sessionLock{turn: make(chan struct{}, 1)}
		k.held[id] = l
	}
	if l.users > sessionQueue {
		k.mu.Unlock()
		return nil, errSessionBusy
	}
	l.users++
	k.mu.Unlock()
	leave := func() {
		k.mu.Lock()
		defer k.mu.Unlock()
		if l.users--; l.users == 0 {
			delete(k.held, id)
		}
	}
	timer := time.NewTimer(sessionWait)
	defer timer.Stop()
	select {
	case l.turn <- struct{}{}:
		return func() { <-l.turn; leave() }, nil
	case <-timer.C:
	case <-ctx.Done():
	}
	leave()
	return nil, errSessionBusy
}

// busy says whether a request has the session id now.
func (k *sessions) busy(id string) bool {
	k.mu.Lock()
	defer k.mu.Unlock()
	return k.held[id] != nil
}

func (k *sessions) sign(body string) string {
	k.mu.Lock()
	if !k.made {
		_, _ = rand.Read(k.key[:]) // never fails (crypto/rand)
		k.made = true
	}
	m := hmac.New(sha256.New, k.key[:])
	k.mu.Unlock()
	m.Write([]byte("visitor-v1\x00" + body))
	return hex.EncodeToString(m.Sum(nil))
}

// visitorCookie is "body.signature"; the body is the visitor's own data and no secret from him.
func (k *sessions) visitorCookie(data sessionData) (string, error) {
	raw, err := json.Marshal(data)
	if err != nil {
		return "", err
	}
	body := base64.RawURLEncoding.EncodeToString(raw)
	return body + "." + k.sign(body), nil
}

func (k *sessions) readVisitor(cookie string, now int64) (sessionData, bool) {
	body, signature, ok := strings.Cut(cookie, ".")
	if !ok || len(cookie) > 1024 || !hmac.Equal([]byte(signature), []byte(k.sign(body))) {
		return sessionData{}, false
	}
	raw, err := base64.RawURLEncoding.DecodeString(body)
	var data sessionData
	if err != nil || json.Unmarshal(raw, &data) != nil || data.Created == nil || *data.Created <= now-visitorLifetime {
		return sessionData{}, false
	}
	return data, true
}

type session struct {
	of     *sessions
	dir    string
	id     string // of the member's session file, "" while there is none
	data   sessionData
	now    func() time.Time
	ended  bool   // the browser's session ended while this request was on its way
	unlock func() // gives the browser's session back after the save
}

var sessionID = regexp.MustCompile(`^[a-f0-9]{64}$`)

func (s *session) path(id string) string { return filepath.Join(s.dir, "go-sess_"+id) }

// start reads what the browser's cookie stands for: a member's session file, a visitor's signed
// values, or (unknown, ended, malformed) nothing.
func (k *sessions) start(ctx context.Context, dir, cookie string, now func() time.Time) (*session, error) {
	s := &session{of: k, dir: dir, now: now, unlock: func() {}}
	if !sessionID.MatchString(cookie) {
		s.data, _ = k.readVisitor(cookie, now().Unix())
		return s, nil
	}
	// Asked first: a request that is moving the session to a new id has already removed the file.
	busy := k.busy(cookie)
	if _, err := os.Stat(s.path(cookie)); err != nil && !busy {
		return s, nil
	}
	unlock, err := k.lock(ctx, cookie)
	if err != nil {
		return nil, err
	}
	// Read under the lock, so a sign-out that finished meanwhile is seen.
	info, err := os.Stat(s.path(cookie))
	if err == nil {
		var raw []byte
		if raw, err = os.ReadFile(s.path(cookie)); err == nil {
			err = json.Unmarshal(raw, &s.data)
		}
	}
	if err != nil {
		// The file was here when this request came: the request before this one ended the session, or went on
		// under a new id. Its answer told the browser so; a cookie from here would undo that.
		s.data, s.ended = sessionData{}, true
		unlock()
		return s, nil
	}
	s.id, s.unlock = cookie, unlock
	since := now().Unix() - sessionLifetime
	if info.ModTime().Unix() < since || s.data.Created == nil || *s.data.Created < since {
		s.end()
	}
	return s, nil
}

// end deletes the session file and forgets what it held.
func (s *session) end() {
	s.renew()
	s.data = sessionData{}
}

// renew deletes the session file; save writes what is left under a new id.
func (s *session) renew() {
	if s.id != "" {
		_ = os.Remove(s.path(s.id))
		s.id = ""
	}
}

// save keeps the session at the end of the request and gives the cookie's value: a member's in
// its file, a visitor's in the cookie itself.
func (s *session) save() (string, error) {
	if s.data.Member == nil {
		s.renew()
		created := s.now().Unix()
		s.data.Created = &created
		return s.of.visitorCookie(s.data)
	}
	if s.id == "" {
		s.id = randomHex(32)
		s.of.collect(s.dir, s.now().Unix())
	}
	raw, err := json.Marshal(s.data)
	if err != nil {
		return "", err
	}
	temp, err := os.CreateTemp(s.dir, ".go-sess-tmp-") // 0600
	if err != nil {
		return "", err
	}
	_, err = temp.Write(raw)
	if closed := temp.Close(); err == nil {
		err = closed
	}
	if err == nil {
		err = os.Rename(temp.Name(), s.path(s.id))
	}
	if err != nil {
		_ = os.Remove(temp.Name())
		return "", err
	}
	return s.id, nil
}

// collect removes the session files that ended, at most once in sessionSweep.
func (k *sessions) collect(dir string, now int64) {
	k.mu.Lock()
	due := now-k.swept >= sessionSweep
	if due {
		k.swept = now
	}
	k.mu.Unlock()
	if !due {
		return
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, entry := range entries {
		if !strings.HasPrefix(entry.Name(), "go-sess_") && !strings.HasPrefix(entry.Name(), ".go-sess-tmp-") {
			continue
		}
		if info, err := entry.Info(); err == nil && now-info.ModTime().Unix() > sessionLifetime {
			_ = os.Remove(filepath.Join(dir, entry.Name()))
		}
	}
}
