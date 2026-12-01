package main

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"
)

// The tools' cookies stay in the panel (slice B1, fix round 1, point 2; 30
// November 2026).
//
// Cookies are shared by host name, not by port: whatever cookie a tool set in
// the browser on port 1924 would reach every website or service on the
// panel's host name (which could read a live tool sign-in and replay it to
// the tools' local server over loopback), and such a site - or one on a
// sibling host name, with Domain= - could set its own tool cookie so that
// the person works in the attacker's database sign-in. So:
//
//   - outward, NO Set-Cookie of a tool reaches the browser: each is taken
//     into a jar the panel keeps in memory;
//   - inward, the browser's Cookie header is dropped whole on the tools'
//     door: the tool receives only its jar's cookies;
//   - a jar belongs to (the panel session's hash, the tool): pressing Open
//     again finds the same jar, so the tool's own sign-in is not asked for
//     again; two panel sessions never see each other's jar;
//   - a jar ends with its panel session however it ends (sign-out, password
//     change, two-step change, "Log in as" and Return, the 24-hour end, the
//     idle end - sweepDBToolsJars reads the sessions table; the door ends it
//     at once when the admission says the session is over), when the tool
//     is removed, and with the panel process (memory only, nothing written);
//   - a tool's deletion of a cookie (Max-Age=0 or negative, an Expires in the
//     past, an empty value) deletes it from the jar; Path is honoured as RFC
//     6265 gives it (default path, path-match, one cookie per name and
//     path); Domain, Secure, SameSite and HttpOnly are not needed (the jar
//     is one host and one tool) and are ignored: a Secure cookie goes to the
//     tool over the loopback's plain HTTP, as the tool was told the request
//     is HTTPS (X-Forwarded-Proto) and the browser's leg is HTTPS only;
//   - a name is kept whatever prefix it carries ("__Secure-", "__Host-":
//     Debian 13's phpMyAdmin 5.2.2 uses "__Secure-" over HTTPS; fix round
//     3); only a name of the panel's own cookies is never kept
//     (panelReservedCookieName);
//   - bounded: dbToolsJarCookiesMax cookies and dbToolsJarBytesMax bytes per
//     jar (the oldest cookie of the jar goes first), a cookie above
//     dbToolsJarCookieBytesMax is not kept, dbToolsJarsPerAccountMax jars per
//     account (that account's own jar used longest ago goes first, so one
//     account cannot push other people's tool sign-ins out; second fix
//     round, point 5a) and dbToolsJarsMax jars in all (the jar used longest
//     ago goes first: its tool asks for its sign-in again). An answer that
//     carries only deletions creates and evicts no jar. Never an error,
//     never a panic, never an unbounded map;
//   - nothing of a jar is ever logged or sent anywhere but to the tools'
//     local server.
//
// Araçların çerezleri panelde kalır: aracın Set-Cookie'si tarayıcıya hiç
// gitmez, tarayıcının Cookie başlığı araca hiç gitmez; araç yalnız panelin
// bellekte tuttuğu kavanozdaki çerezleri alır. Kavanoz panel oturumuyla biter.

const (
	dbToolsJarCookiesMax     = 32
	dbToolsJarBytesMax       = 16 * 1024
	dbToolsJarCookieBytesMax = 4096
	dbToolsJarsMax           = 1000
	// dbToolsJarsPerAccountMax: an account's own jars (5 panel sessions with
	// both tools open); beyond it the account's own oldest jar goes first.
	dbToolsJarsPerAccountMax = 10
	// dbToolsJarSweepEvery: how often the door reads which jars' panel
	// sessions are still alive.
	dbToolsJarSweepEvery = 30 * time.Second
)

type dbToolsJarKey struct {
	session string // the panel session's hash
	tool    string
	account int // the panel account the session is for (the per-account cap)
}

type dbToolsJarCookie struct {
	name, value, path string
	expires           time.Time
	seq               uint64
}

func (c dbToolsJarCookie) size() int { return len(c.name) + len(c.value) + len(c.path) }

type dbToolsJar struct {
	cookies []dbToolsJarCookie
	used    time.Time
}

type dbToolsJars struct {
	mu    sync.Mutex
	jars  map[dbToolsJarKey]*dbToolsJar
	seq   uint64
	swept time.Time
}

// dbToolsJarContextKey carries a tool request's jar key from the door to the
// proxy.
type dbToolsJarContextKey struct{}

func withDBToolsJar(r *http.Request, key dbToolsJarKey) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), dbToolsJarContextKey{}, key))
}

func dbToolsJarOf(r *http.Request) (dbToolsJarKey, bool) {
	if r == nil {
		return dbToolsJarKey{}, false
	}
	key, ok := r.Context().Value(dbToolsJarContextKey{}).(dbToolsJarKey)
	return key, ok && key.session != "" && key.tool != ""
}

// dbToolsCookieDefaultPath is RFC 6265 5.1.4's default path of a request path.
func dbToolsCookieDefaultPath(requestPath string) string {
	if requestPath == "" || requestPath[0] != '/' {
		return "/"
	}
	last := strings.LastIndex(requestPath, "/")
	if last == 0 {
		return "/"
	}
	return requestPath[:last]
}

// dbToolsCookiePathMatch is RFC 6265 5.1.4's path-match.
func dbToolsCookiePathMatch(requestPath, cookiePath string) bool {
	if requestPath == cookiePath {
		return true
	}
	if !strings.HasPrefix(requestPath, cookiePath) {
		return false
	}
	return strings.HasSuffix(cookiePath, "/") || requestPath[len(cookiePath)] == '/'
}

// dbToolsCookieDeleted: the tool deletes the cookie (RFC 6265 5.2.2/5.3:
// Max-Age wins over Expires; Max-Age=0 or negative, or without Max-Age an
// Expires in the past, or an empty value).
func dbToolsCookieDeleted(cookie *http.Cookie, now time.Time) bool {
	switch {
	case cookie.Value == "" || cookie.MaxAge < 0:
		return true
	case cookie.MaxAge > 0:
		return false
	}
	return !cookie.Expires.IsZero() && !cookie.Expires.After(now)
}

// dbToolsCookieKept: a cookie of a tool's answer the jar keeps.
func dbToolsCookieKept(cookie *http.Cookie, now time.Time) bool {
	return cookie != nil && cookie.Name != "" && !panelReservedCookieName(cookie.Name) &&
		!dbToolsCookieDeleted(cookie, now) && len(cookie.Name)+len(cookie.Value) <= dbToolsJarCookieBytesMax
}

// store takes a tool answer's cookies into the jar.
func (j *dbToolsJars) store(key dbToolsJarKey, cookies []*http.Cookie, requestPath string, now time.Time) {
	if len(cookies) == 0 {
		return
	}
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.jars == nil {
		j.jars = map[dbToolsJarKey]*dbToolsJar{}
	}
	jar := j.jars[key]
	if jar == nil {
		// An answer that only deletes (or carries nothing the jar keeps)
		// neither creates a jar nor pushes another one out (point 5b).
		if !slices.ContainsFunc(cookies, func(cookie *http.Cookie) bool { return dbToolsCookieKept(cookie, now) }) {
			return
		}
		// The account's own oldest jar first (point 5a), then the oldest of all.
		for j.accountJarsLocked(key.account) >= dbToolsJarsPerAccountMax {
			j.dropLeastUsedLocked(func(other dbToolsJarKey) bool { return other.account == key.account })
		}
		for len(j.jars) >= dbToolsJarsMax {
			j.dropLeastUsedLocked(nil)
		}
		jar = &dbToolsJar{}
		j.jars[key] = jar
	}
	jar.used = now
	for _, cookie := range cookies {
		if cookie == nil || cookie.Name == "" || panelReservedCookieName(cookie.Name) {
			continue
		}
		cookiePath := cookie.Path
		if cookiePath == "" || cookiePath[0] != '/' {
			cookiePath = dbToolsCookieDefaultPath(requestPath)
		}
		kept := jar.cookies[:0]
		for _, existing := range jar.cookies {
			if existing.name != cookie.Name || existing.path != cookiePath {
				kept = append(kept, existing)
			}
		}
		jar.cookies = kept
		if !dbToolsCookieKept(cookie, now) {
			continue
		}
		var expires time.Time
		switch {
		case cookie.MaxAge > 0:
			expires = now.Add(time.Duration(cookie.MaxAge) * time.Second)
		case !cookie.Expires.IsZero():
			expires = cookie.Expires
		}
		j.seq++
		jar.cookies = append(jar.cookies, dbToolsJarCookie{name: cookie.Name, value: cookie.Value, path: cookiePath, expires: expires, seq: j.seq})
	}
	// Bounded: the oldest cookie goes first.
	for {
		total := 0
		for _, kept := range jar.cookies {
			total += kept.size()
		}
		if len(jar.cookies) <= dbToolsJarCookiesMax && total <= dbToolsJarBytesMax {
			break
		}
		oldest := 0
		for i, kept := range jar.cookies {
			if kept.seq < jar.cookies[oldest].seq {
				oldest = i
			}
		}
		jar.cookies = append(jar.cookies[:oldest], jar.cookies[oldest+1:]...)
	}
	if len(jar.cookies) == 0 {
		delete(j.jars, key)
	}
}

func (j *dbToolsJars) accountJarsLocked(account int) int {
	n := 0
	for key := range j.jars {
		if key.account == account {
			n++
		}
	}
	return n
}

// dropLeastUsedLocked ends the jar used longest ago among those of (nil:
// all jars).
func (j *dbToolsJars) dropLeastUsedLocked(of func(dbToolsJarKey) bool) {
	var oldestKey dbToolsJarKey
	var oldest time.Time
	found := false
	for key, jar := range j.jars {
		if of != nil && !of(key) {
			continue
		}
		if !found || jar.used.Before(oldest) {
			oldestKey, oldest, found = key, jar.used, true
		}
	}
	if !found {
		return
	}
	delete(j.jars, oldestKey)
}

// header is the Cookie header the tool receives for requestPath: the jar's
// live cookies whose path matches, the longer path first (RFC 6265 5.4).
func (j *dbToolsJars) header(key dbToolsJarKey, requestPath string, now time.Time) string {
	j.mu.Lock()
	defer j.mu.Unlock()
	jar := j.jars[key]
	if jar == nil {
		return ""
	}
	jar.used = now
	var matching []dbToolsJarCookie
	kept := jar.cookies[:0]
	for _, cookie := range jar.cookies {
		if !cookie.expires.IsZero() && !cookie.expires.After(now) {
			continue
		}
		kept = append(kept, cookie)
		if dbToolsCookiePathMatch(requestPath, cookie.path) {
			matching = append(matching, cookie)
		}
	}
	jar.cookies = kept
	sort.SliceStable(matching, func(a, b int) bool {
		if len(matching[a].path) != len(matching[b].path) {
			return len(matching[a].path) > len(matching[b].path)
		}
		return matching[a].seq < matching[b].seq
	})
	parts := make([]string, 0, len(matching))
	for _, cookie := range matching {
		parts = append(parts, cookie.name+"="+cookie.value)
	}
	return strings.Join(parts, "; ")
}

// endSession ends every jar of a panel session.
func (j *dbToolsJars) endSession(sessionHash string) {
	j.mu.Lock()
	defer j.mu.Unlock()
	for key := range j.jars {
		if key.session == sessionHash {
			delete(j.jars, key)
		}
	}
}

// endTool ends every jar of a tool that is no longer installed.
func (j *dbToolsJars) endTool(tool string) {
	j.mu.Lock()
	defer j.mu.Unlock()
	for key := range j.jars {
		if key.tool == tool {
			delete(j.jars, key)
		}
	}
}

// count is the number of cookies a jar holds (tests and the sweep).
func (j *dbToolsJars) count(key dbToolsJarKey) int {
	j.mu.Lock()
	defer j.mu.Unlock()
	if jar := j.jars[key]; jar != nil {
		return len(jar.cookies)
	}
	return 0
}

func (j *dbToolsJars) sessions() []string {
	j.mu.Lock()
	defer j.mu.Unlock()
	seen := map[string]bool{}
	var hashes []string
	for key := range j.jars {
		if !seen[key.session] {
			seen[key.session] = true
			hashes = append(hashes, key.session)
		}
	}
	return hashes
}

// endDBToolsForSession ends what the door keeps for a panel session (its
// tools sessions and its jars): at sign-out, at "Log in as" (the operator's
// session) and at Return (the "Log in as" session). cause is what each of
// its windows then says (dbtool_ended.go).
func (p *Panel) endDBToolsForSession(token string, cause dbToolsReason) {
	if p == nil || token == "" {
		return
	}
	hash := dbToolsHash(token)
	p.dbTools.jars.endSession(hash)
	now := time.Now()
	p.dbTools.mu.Lock()
	for key, kept := range p.dbTools.sessions {
		if kept.panelSessionHash == hash {
			p.dbTools.endLocked(key, cause, now, 0)
		}
	}
	p.dbTools.mu.Unlock()
}

// sweepDBToolsJars ends the jars whose panel session is over: no longer in
// the sessions table (signed out, revoked, password or two-step change,
// Return), past its 24-hour end, or idle. At most every
// dbToolsJarSweepEvery unless forced; a failed read keeps the jar (it is
// used only after the full admission of a live session anyway).
func (p *Panel) sweepDBToolsJars(ctx context.Context, now time.Time, force bool) {
	if p == nil || p.db == nil {
		return
	}
	jars := &p.dbTools.jars
	jars.mu.Lock()
	if !force && now.Sub(jars.swept) < dbToolsJarSweepEvery {
		jars.mu.Unlock()
		return
	}
	jars.swept = now
	jars.mu.Unlock()
	idle := p.panelAccess(ctx).idle
	for _, hash := range jars.sessions() {
		var expiresAt string
		var lastSeen sql.NullString
		err := p.db.GetDB().QueryRowContext(ctx, `SELECT expires_at, last_seen_at FROM sessions WHERE token_hash = ?`, hash).Scan(&expiresAt, &lastSeen)
		if errors.Is(err, sql.ErrNoRows) {
			jars.endSession(hash)
			continue
		}
		if err != nil {
			continue
		}
		if expires, parseErr := time.Parse(time.RFC3339, expiresAt); parseErr != nil || !now.Before(expires) {
			jars.endSession(hash)
			continue
		}
		if lastSeen.Valid {
			if seen, parseErr := time.Parse(time.RFC3339, lastSeen.String); parseErr == nil && now.Sub(seen) > idle {
				jars.endSession(hash)
			}
		}
	}
}
