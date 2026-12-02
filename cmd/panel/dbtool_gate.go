package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"path"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/alicelik/celikpanel/internal/panellisten"
	"github.com/alicelik/celikpanel/internal/transport"
)

// The database tools' door (security lane A2, slice B1, 30 November 2026).
//
// Until this slice the panel served phpMyAdmin and phpPgAdmin on its own
// origin through a proxy (/dbtool/<tool>/). Under the panel's strict page
// policy they never rendered (phpMyAdmin needs inline script, phpPgAdmin
// frames), and tool content sat on the panel's origin. Now the panel process
// opens a second listener of its own on port 1924 of the panel's host name
// (dbtool_listener.go), with a handler of its own (never DefaultServeMux):
//
//   - the panel's page asks POST /api/v1/dbtools/<tool>/pass (dbtool_pass.go)
//     for a one-time pass: 32 random bytes, kept hashed in memory, single use,
//     60 seconds, bound to the panel session, the account, the tool and the
//     host name;
//   - the browser opens https://<host>:1924/.celikpanel/enter?t=<pass>; the
//     door redeems the pass only with the panel session cookie that hashes to
//     the pass's session and passes the same admission as requireAuth
//     (admitSessionCookie, toolsDoor), gives a tools session in its own
//     cookie (__Host-celikpanel_dbtool, Secure, HttpOnly, SameSite=Strict,
//     Path=/, ends with the browser) and answers 303 to /dbtool/<tool>/, so
//     the pass leaves the address bar and the history;
//   - every later request carries exactly one tools cookie and exactly one
//     panel session cookie; the tools record's panel session must be that
//     cookie's, the client address the one at redemption (IPv6 by /64), and
//     the full admission runs again (revoked, idle, licence, suspension,
//     role, "Log in as" ended: refused at the next request); tool use is use
//     of the panel session;
//   - towards the tool the door removes the panel's cookies, the tools
//     cookie, Authorization, every X-CelikPanel-* header, the client's
//     X-Forwarded-* and Forwarded, and sets X-Forwarded-Proto: https and one
//     X-Forwarded-For; from the tool it removes Set-Cookie under the panel's
//     names, Clear-Site-Data, X-CelikPanel-* and Service-Worker-Allowed, and
//     sends the tools' policy (dbToolsToolHeaders) beside the tool's own;
//   - /api/ there is 404, a host name that is not the panel's is 421, and a
//     request without a valid tools session gets one small page that says
//     where to open the tools from, with no tool content and no versions.
//
// Query strings on port 1924 are never logged (nothing here logs a URL).
//
// Veritabanı araçlarının kapısı: araçlar panelin kendi kökeninde değil,
// panelin ana makine adındaki 1924 numaralı portta, panel sürecinin ayrı
// dinleyicisinde açılır. Panel sayfası tek kullanımlık bir geçiş ister;
// kapı geçişi yalnız aynı panel oturumunun çereziyle kullanır, araç oturumu
// verir ve her istekte panel girişini, lisansı, askıyı ve rolü yeniden
// denetler; araca panelden hiçbir şey geçmez.

const (
	dbToolsCookieName = "__Host-celikpanel_dbtool"
	dbToolsEnterPath  = "/.celikpanel/enter"
	dbToolsPingPath   = "/.celikpanel/ping"
	dbToolsAPIRoot    = "/api/v1/dbtools"

	dbToolsPassLife = 60 * time.Second
	// dbToolsPassesPerSession: open (unused, unexpired) passes of one panel
	// session at a time.
	dbToolsPassesPerSession = 5
	// dbToolsSessionsPerPanelSession: tools sessions of one panel session (a
	// window per tool and a few more); the oldest goes first.
	dbToolsSessionsPerPanelSession = 5
	// dbToolsSessionsMax bounds the memory of every tools session together.
	dbToolsSessionsMax = 2000
	// dbToolsSessionLife is a tools session's longest life, whatever its use
	// (a panel session lives 24 hours).
	dbToolsSessionLife = 24 * time.Hour
)

// dbToolsUpstream is the tools' local web server (the Agent's nginx server
// for both tools, cmd/agent dbToolsAddr); swapped by tests.
var dbToolsUpstream = url.URL{Scheme: "http", Host: "127.0.0.1:8306"}

// dbToolNames are the tools the door serves, by their component id.
var dbToolNames = map[string]string{
	"phpmyadmin": "phpMyAdmin",
	"phppgadmin": "phpPgAdmin",
}

// dbToolsState is the door's memory: passes, tools sessions, its limiters,
// the listener (dbtool_listener.go) and the firewall step
// (dbtool_firewall.go). The zero value is ready; nothing of it is stored on
// disk, so a restart ends every pass and tools session (the person opens the
// tool again from the panel).
type dbToolsState struct {
	mu       sync.Mutex
	passes   map[string]dbToolPass
	sessions map[string]*dbToolSession
	// instance names this panel process in every tools cookie it gives
	// (dbToolsInstancePrefix); ended remembers why a tools session ended
	// (dbtool_ended.go).
	instance string
	ended    map[string]dbToolsEnded

	limitersOnce sync.Once
	// passLimiter: passes minted per panel session; enterLimiter: redemptions
	// per client address; anonLimiter: requests without a tools session per
	// client address.
	passLimiter, enterLimiter, anonLimiter *rateLimiter

	installed dbToolsInstalledCache
	listener  dbToolsListenerState
	firewall  dbToolsFirewallState
	// jars: the tools' own cookies, kept in the panel (dbtool_jar.go).
	jars dbToolsJars
	// activity: the limits of the activity report and its script
	// (dbtool_activity.go).
	activity dbToolsActivityLimits
	// removal: the tools being removed (dbtool_removal.go).
	removal dbToolsRemoval

	proxyOnce sync.Once
	proxy     http.Handler
}

type dbToolPass struct {
	sessionHash string
	userID      int
	tool        string
	host        string
	expires     time.Time
}

type dbToolSession struct {
	panelSessionHash string
	userID           int
	tool             string
	host             string
	client           string
	created          time.Time
	lastUse          time.Time
}

func (s *dbToolsState) limiters() (passes, enter, anon *rateLimiter) {
	s.limitersOnce.Do(func() {
		s.passLimiter = newRateLimiter(20, 5*time.Minute)
		s.enterLimiter = newRateLimiter(30, 5*time.Minute)
		s.anonLimiter = newRateLimiter(120, 5*time.Minute)
	})
	return s.passLimiter, s.enterLimiter, s.anonLimiter
}

var errDBToolsTooManyPasses = fmt.Errorf("too many open passes for this sign-in")

// dbToolsRandom is the pass and tools cookie source (32 random bytes).
var dbToolsRandom = func() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func dbToolsHash(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

// mintPass keeps a new pass, hashed, and returns it.
func (s *dbToolsState) mintPass(sessionHash string, userID int, tool, host string, now time.Time) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sweepLocked(now)
	open := 0
	for _, pass := range s.passes {
		if pass.sessionHash == sessionHash {
			open++
		}
	}
	if open >= dbToolsPassesPerSession {
		return "", errDBToolsTooManyPasses
	}
	value, err := dbToolsRandom()
	if err != nil {
		return "", err
	}
	if s.passes == nil {
		s.passes = map[string]dbToolPass{}
	}
	s.passes[dbToolsHash(value)] = dbToolPass{sessionHash: sessionHash, userID: userID, tool: tool, host: host, expires: now.Add(dbToolsPassLife)}
	return value, nil
}

// takePass removes the pass and returns it when it was open: a pass is
// redeemed at most once, whatever the redemption's outcome.
func (s *dbToolsState) takePass(value string, now time.Time) (dbToolPass, bool) {
	if value == "" || len(value) > 128 {
		return dbToolPass{}, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	key := dbToolsHash(value)
	pass, ok := s.passes[key]
	delete(s.passes, key)
	if !ok || !now.Before(pass.expires) {
		return dbToolPass{}, false
	}
	return pass, true
}

// sweepLocked forgets expired passes and tools sessions past their life.
func (s *dbToolsState) sweepLocked(now time.Time) {
	for key, pass := range s.passes {
		if !now.Before(pass.expires) {
			delete(s.passes, key)
		}
	}
	for key, session := range s.sessions {
		if now.Sub(session.created) >= dbToolsSessionLife {
			// Its panel session (24 hours at most) is over too.
			s.endLocked(key, dbToolsReasonSignedOut, now, 0)
		}
	}
}

// openSession keeps a new tools session and returns its cookie value: this
// process's instance prefix, a dot, 32 random bytes (dbToolsInstancePrefix).
func (s *dbToolsState) openSession(session dbToolSession, now time.Time) (string, error) {
	random, err := dbToolsRandom()
	if err != nil {
		return "", err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	instance, err := s.instanceLocked()
	if err != nil {
		return "", err
	}
	value := instance + "." + random
	s.sweepLocked(now)
	if s.sessions == nil {
		s.sessions = map[string]*dbToolSession{}
	}
	// The oldest of this panel session's tools sessions goes first, then the
	// oldest of all; each window then says so (dbtool_ended.go).
	evictOldest := func(match func(*dbToolSession) bool, cause dbToolsReason) {
		oldestKey, oldest := "", time.Time{}
		for key, kept := range s.sessions {
			if match(kept) && (oldestKey == "" || kept.lastUse.Before(oldest)) {
				oldestKey, oldest = key, kept.lastUse
			}
		}
		if oldestKey != "" {
			s.endLocked(oldestKey, cause, now, 0)
		}
	}
	for s.countLocked(session.panelSessionHash) >= dbToolsSessionsPerPanelSession {
		evictOldest(func(kept *dbToolSession) bool { return kept.panelSessionHash == session.panelSessionHash }, dbToolsReasonEvicted)
	}
	for len(s.sessions) >= dbToolsSessionsMax {
		evictOldest(func(*dbToolSession) bool { return true }, dbToolsReasonEvictedAll)
	}
	session.created, session.lastUse = now, now
	s.sessions[dbToolsHash(value)] = &session
	return value, nil
}

func (s *dbToolsState) countLocked(panelSessionHash string) int {
	n := 0
	for _, kept := range s.sessions {
		if kept.panelSessionHash == panelSessionHash {
			n++
		}
	}
	return n
}

// session returns a copy of the tools session the cookie value names.
func (s *dbToolsState) session(value string) (dbToolSession, bool) {
	if value == "" || len(value) > 128 {
		return dbToolSession{}, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	kept, ok := s.sessions[dbToolsHash(value)]
	if !ok {
		return dbToolSession{}, false
	}
	return *kept, true
}

func (s *dbToolsState) touchSession(value string, now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if kept, ok := s.sessions[dbToolsHash(value)]; ok {
		kept.lastUse = now
	}
}

// endSession ends one tools session and remembers why (cause; minutes for
// the idle words).
func (s *dbToolsState) endSession(value string, cause dbToolsReason, minutes int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.endLocked(dbToolsHash(value), cause, time.Now(), minutes)
}

// endTool ends every tools session and every cookie jar of a tool that is
// no longer installed or is being removed (cause).
func (s *dbToolsState) endTool(tool string, cause dbToolsReason) {
	s.jars.endTool(tool)
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	for key, kept := range s.sessions {
		if kept.tool == tool {
			s.endLocked(key, cause, now, 0)
		}
	}
}

// liveHost reports whether an open pass or tools session was made for name.
func (s *dbToolsState) liveHost(name string, now time.Time) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, pass := range s.passes {
		if pass.host == name && now.Before(pass.expires) {
			return true
		}
	}
	for _, kept := range s.sessions {
		if kept.host == name {
			return true
		}
	}
	return false
}

// dbToolsHostName is the host name a request names (Host without its port,
// lower case, without a final dot, an IPv6 address without brackets), or ""
// when it is not a plain DNS name or IP address.
var dbToolsHostPattern = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)*$`)

func dbToolsHostName(hostport string) string {
	host := strings.TrimSpace(hostport)
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	} else {
		host = strings.TrimSuffix(strings.TrimPrefix(host, "["), "]")
	}
	host = strings.TrimSuffix(strings.ToLower(host), ".")
	if host == "" || len(host) > 253 {
		return ""
	}
	if addr, err := netip.ParseAddr(host); err == nil && addr.Zone() == "" {
		return addr.String()
	}
	if !dbToolsHostPattern.MatchString(host) {
		return ""
	}
	return host
}

// dbToolsOriginOf is the tools' origin for a host name the panel was reached
// under: https://<host>:1924.
func dbToolsOriginOf(host string) string {
	return "https://" + net.JoinHostPort(host, strconv.Itoa(panellisten.DBToolsPort))
}

// dbToolsClientKey is the client address a tools session is bound to: an
// IPv4 address exactly, an IPv6 address by its /64 (a dual-stack browser
// changes the rest of it).
func dbToolsClientKey(remoteAddr string) string {
	host := remoteAddr
	if h, _, err := net.SplitHostPort(remoteAddr); err == nil {
		host = h
	}
	addr, err := netip.ParseAddr(host)
	if err != nil {
		return host
	}
	addr = addr.Unmap().WithZone("")
	if addr.Is4() {
		return addr.String()
	}
	prefix, err := addr.Prefix(64)
	if err != nil {
		return addr.String()
	}
	return prefix.String()
}

// dbToolsCertificateNames are the names the panel's certificates cover
// (DNS names, IP addresses, a common name without them), read once when the
// door starts. A host name the certificate covers, or one an open pass or
// tools session was made for, is the panel's; another gets 421.
func dbToolsCertificateNames(config *tls.Config) []string {
	if config == nil {
		return nil
	}
	var certificates []*tls.Certificate
	for i := range config.Certificates {
		certificates = append(certificates, &config.Certificates[i])
	}
	if config.GetCertificate != nil {
		for _, name := range []string{"", "panel.invalid"} {
			if certificate, err := config.GetCertificate(&tls.ClientHelloInfo{ServerName: name}); err == nil && certificate != nil {
				certificates = append(certificates, certificate)
			}
		}
	}
	seen := map[string]bool{}
	var names []string
	add := func(name string) {
		if name = strings.TrimSuffix(strings.ToLower(strings.TrimSpace(name)), "."); name != "" && !seen[name] {
			seen[name] = true
			names = append(names, name)
		}
	}
	for _, certificate := range certificates {
		leaf := certificate.Leaf
		if leaf == nil && len(certificate.Certificate) > 0 {
			parsed, err := x509.ParseCertificate(certificate.Certificate[0])
			if err != nil {
				continue
			}
			leaf = parsed
		}
		if leaf == nil {
			continue
		}
		for _, name := range leaf.DNSNames {
			add(name)
		}
		for _, ip := range leaf.IPAddresses {
			if addr, ok := netip.AddrFromSlice(ip); ok {
				add(addr.Unmap().String())
			}
		}
		if len(leaf.DNSNames) == 0 && len(leaf.IPAddresses) == 0 {
			add(leaf.Subject.CommonName)
		}
	}
	return names
}

// dbToolsNameCovered: name is one of names, or matches a one-label wildcard.
func dbToolsNameCovered(name string, names []string) bool {
	for _, covered := range names {
		if covered == name {
			return true
		}
		if rest, ok := strings.CutPrefix(covered, "*."); ok {
			if label, parent, found := strings.Cut(name, "."); found && label != "" && parent == rest {
				return true
			}
		}
	}
	return false
}

// dbToolsHostKnown: the host name is the panel's.
//
// Beside the certificate's names it accepts the host of a live pass or tools
// session: a pass is made for the host name the panel's own page was opened
// at (dbtool_pass.go), and that name need not be one the certificate names
// (an IP address the panel answers at with a certificate for its host name,
// or a name the certificate's callback did not give at the door's start), so
// the door must answer the pass's own redemption under it. A name minted
// that way reaches only the door's static page for anybody but the panel
// session that minted the pass: redeeming the pass and every tool request
// need that session's own panel cookie, which a browser sends only to the
// host name it was set for, and a tools session answers only under the host
// it was made for. The behaviour is left as it is (fix round 1, point 9d).
func (p *Panel) dbToolsHostKnown(name string, now time.Time) bool {
	if name == "" {
		return false
	}
	if dbToolsNameCovered(name, p.dbTools.listener.certificateNames()) {
		return true
	}
	return p.dbTools.liveHost(name, now)
}

// The policy the door sends with a tool's answer, beside the tool's own
// Content-Security-Policy (a browser enforces both): no third-party loads,
// frames only from the tools' origin (phpPgAdmin's frameset), forms only to
// it, no plugins. The others replace what a tool sends under their names.
const dbToolsContentSecurityPolicy = "default-src 'self' 'unsafe-inline' 'unsafe-eval' data: blob:; " +
	"frame-ancestors 'self'; form-action 'self'; base-uri 'self'; object-src 'none'"

// dbToolsReplacedHeaderNames are the policy headers whose value is the
// door's, whatever the tool sends (the Content-Security-Policy is added, not
// replaced).
var dbToolsReplacedHeaderNames = []string{
	"X-Frame-Options", "X-Content-Type-Options", "Referrer-Policy",
	"Cross-Origin-Opener-Policy", "Cross-Origin-Resource-Policy", "Strict-Transport-Security",
}

// setDBToolsToolHeaders sets the policy of a tool's answer (dbToolProxy puts
// it back after the tool answered).
func setDBToolsToolHeaders(h http.Header) {
	h.Set("Content-Security-Policy", dbToolsContentSecurityPolicy)
	h.Set("X-Frame-Options", "SAMEORIGIN")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("Cross-Origin-Opener-Policy", "same-origin")
	h.Set("Cross-Origin-Resource-Policy", "same-origin")
	h.Set("Strict-Transport-Security", "max-age=31536000")
}

// setDBToolsOwnHeaders is the policy of the door's own answers (its page,
// its refusals, the ping): nothing loads, nothing frames it, nothing is kept.
func setDBToolsOwnHeaders(h http.Header) {
	h.Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
	h.Set("X-Frame-Options", "DENY")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("Cross-Origin-Opener-Policy", "same-origin")
	h.Set("Strict-Transport-Security", "max-age=31536000")
	h.Set("Cache-Control", "no-store")
}

// dbToolsHandler is the door's handler: its own, never DefaultServeMux.
func (p *Panel) dbToolsHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// A tool's script must never install a service worker on the tools'
		// origin (it would outlive the tools session).
		if r.Header.Get("Service-Worker") != "" {
			writeDBToolsPage(w, r, http.StatusForbidden, dbToolsReasonServiceWorker)
			return
		}
		// Only a path in its clean form is taken (fix round 1, point 5): the
		// tools' local web server resolves "..", encoded dots and slashes, so
		// /dbtool/phpmyadmin/../phppgadmin/ would reach the other tool with
		// this tool's session, and ../../__celikpanel_php_check/ the Agent's
		// PHP check. Refused before anything is forwarded.
		if !dbToolsPathClean(r) {
			p.serveDBToolsAnonymous(w, r, dbToolsReasonNotFound)
			return
		}
		path := r.URL.Path
		switch {
		case path == "/api" || strings.HasPrefix(path, "/api/"):
			setDBToolsOwnHeaders(w.Header())
			http.NotFound(w, r)
		case path == dbToolsPingPath:
			p.serveDBToolsPing(w, r)
		case path == dbToolsEnterPath:
			p.serveDBToolsEnter(w, r)
		case path == dbToolsActivityScriptPath:
			p.serveDBToolsActivityScript(w, r)
		case path == dbToolsActivityPath:
			p.serveDBToolsActivity(w, r)
		case dbToolOfPath(path) != "":
			p.serveDBTool(w, r, dbToolOfPath(path))
		default:
			p.serveDBToolsAnonymous(w, r, dbToolsReasonStart)
		}
	})
}

// dbToolsPathClean: the request's path is in its clean form - path.Clean
// leaves it as it is (a final slash kept) - and its raw form has no encoded
// dot, slash or backslash.
func dbToolsPathClean(r *http.Request) bool {
	requested := r.URL.Path
	if requested == "" || requested[0] != '/' {
		return false
	}
	clean := path.Clean(requested)
	if strings.HasSuffix(requested, "/") && clean != "/" {
		clean += "/"
	}
	if clean != requested {
		return false
	}
	raw := strings.ToLower(r.URL.EscapedPath())
	return !strings.Contains(raw, "%2e") && !strings.Contains(raw, "%2f") && !strings.Contains(raw, "%5c")
}

// dbToolsFetchAllowed is the fetch-metadata rule of the door (fix round 1,
// point 6): never from another site; a change (POST and the others) only
// from the tools' own pages; a request from another origin of the same site
// (another port of the panel's host name, a sibling host name) only as a
// top-level navigation (Sec-Fetch-Mode: navigate, Sec-Fetch-Dest: document).
// The panel's own way in is such a navigation: its window, opened on the
// enter address, and the 303 into the tool (W3C Fetch Metadata Request
// Headers, sections 2.1-2.3 and 4.1: a redirect chain whose every address is
// same-site with the panel's page stays "same-site"). A browser that sends
// no fetch metadata is not refused for it.
func dbToolsFetchAllowed(r *http.Request) bool {
	site := strings.ToLower(strings.TrimSpace(r.Header.Get("Sec-Fetch-Site")))
	unsafe := r.Method != http.MethodGet && r.Method != http.MethodHead && r.Method != http.MethodOptions
	switch {
	case site == "cross-site":
		return false
	case unsafe && site != "" && site != "same-origin":
		return false
	case site == "same-site":
		return strings.EqualFold(strings.TrimSpace(r.Header.Get("Sec-Fetch-Mode")), "navigate") &&
			strings.EqualFold(strings.TrimSpace(r.Header.Get("Sec-Fetch-Dest")), "document")
	}
	return true
}

// dbToolsRequestIsUse: a request of a tool that is the person's use by
// itself - a navigation the person started (Sec-Fetch-Mode: navigate with
// Sec-Fetch-User: ?1, whatever its method and destination: a link, a form
// sent as a navigation, in a window or a frame; a browser sets that mark
// only for a user's own activation). No other request of a tool counts,
// whatever its method (slice C1, 1 December 2026): phpMyAdmin sends POSTs by
// itself after every page (its navigation tree, its configuration), as a
// keep-alive and for a page set to refresh by itself, so counting changes
// kept an open tool window signed in past the idle setting (lab of
// alpha.153, F5; the earlier comment here said the opposite, untruly). The
// person's clicks, keys, wheel and touches in a tool's page are reported by
// the door's own script instead (dbtool_activity.go, POST
// /.celikpanel/activity), at most once a minute. A request that is use moves
// the panel session's idle clock and the tools session's last use, and only
// after every check passed.
func dbToolsRequestIsUse(r *http.Request) bool {
	return strings.EqualFold(strings.TrimSpace(r.Header.Get("Sec-Fetch-Mode")), "navigate") &&
		strings.TrimSpace(r.Header.Get("Sec-Fetch-User")) == "?1"
}

// dbToolOfPath is the tool a /dbtool/<tool>/ path names, or "".
func dbToolOfPath(path string) string {
	rest, ok := strings.CutPrefix(path, "/dbtool/")
	if !ok {
		return ""
	}
	tool, _, _ := strings.Cut(rest, "/")
	if _, known := dbToolNames[tool]; !known {
		return ""
	}
	return tool
}

// serveDBToolsAnonymous answers a request without a tools session: the page,
// limited per client address, under the panel's host name only.
func (p *Panel) serveDBToolsAnonymous(w http.ResponseWriter, r *http.Request, reason dbToolsReason) {
	p.serveDBToolsAnonymousN(w, r, reason, 0)
}

// serveDBToolsAnonymousN is serveDBToolsAnonymous with the idle words'
// minutes.
func (p *Panel) serveDBToolsAnonymousN(w http.ResponseWriter, r *http.Request, reason dbToolsReason, minutes int) {
	if !p.dbToolsHostKnown(dbToolsHostName(r.Host), time.Now()) {
		setDBToolsOwnHeaders(w.Header())
		http.Error(w, "Misdirected Request", http.StatusMisdirectedRequest)
		return
	}
	_, _, anon := p.dbTools.limiters()
	if !anon.allow(dbToolsClientKey(r.RemoteAddr)) {
		w.Header().Set("Retry-After", "60")
		writeDBToolsPage(w, r, http.StatusTooManyRequests, dbToolsReasonTooMany)
		return
	}
	status := http.StatusOK
	switch {
	case reason == dbToolsReasonNotFound:
		status = http.StatusNotFound
	case reason == dbToolsReasonRemoving || reason == dbToolsReasonNotInstalled:
		status = http.StatusConflict
	case reason != dbToolsReasonStart || dbToolOfPath(r.URL.Path) != "" || r.URL.Path == dbToolsActivityPath:
		status = http.StatusForbidden
	}
	writeDBToolsPageN(w, r, status, reason, minutes)
}

// serveDBToolsPing is the tools card's check from the person's browser: a
// credential-less request that answers 204, readable by the panel's page
// (the panel's own origins only). It reads no cookie and says nothing.
func (p *Panel) serveDBToolsPing(w http.ResponseWriter, r *http.Request) {
	setDBToolsOwnHeaders(w.Header())
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	_, _, anon := p.dbTools.limiters()
	if !anon.allow(dbToolsClientKey(r.RemoteAddr)) {
		w.Header().Set("Retry-After", "60")
		w.WriteHeader(http.StatusTooManyRequests)
		return
	}
	w.Header().Add("Vary", "Origin")
	if host := dbToolsHostName(r.Host); host != "" {
		origin := r.Header.Get("Origin")
		for _, port := range panelFirewallPorts() {
			if origin == "https://"+net.JoinHostPort(host, strconv.Itoa(port)) {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				break
			}
		}
	}
	w.WriteHeader(http.StatusNoContent)
}

// serveDBToolsEnter redeems a pass (once) and gives the tools session.
func (p *Panel) serveDBToolsEnter(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		setDBToolsOwnHeaders(w.Header())
		w.Header().Set("Allow", "GET, HEAD")
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	now := time.Now()
	_, enter, _ := p.dbTools.limiters()
	if !enter.allow(dbToolsClientKey(r.RemoteAddr)) {
		w.Header().Set("Retry-After", "60")
		writeDBToolsPage(w, r, http.StatusTooManyRequests, dbToolsReasonTooMany)
		return
	}
	// The pass is taken (spent) before anything else is decided.
	pass, open := p.dbTools.takePass(r.URL.Query().Get("t"), now)
	if !dbToolsFetchAllowed(r) {
		writeDBToolsPage(w, r, http.StatusForbidden, dbToolsReasonCrossSite)
		return
	}
	host := dbToolsHostName(r.Host)
	if !open || host == "" || pass.host != host {
		writeDBToolsPage(w, r, http.StatusForbidden, dbToolsReasonPass)
		return
	}
	cookie, ok, reason := p.dbToolsPanelCookie(r)
	if !ok {
		writeDBToolsPage(w, r, http.StatusUnauthorized, reason)
		return
	}
	if subtle.ConstantTimeCompare([]byte(dbToolsHash(cookie.token)), []byte(pass.sessionHash)) != 1 {
		// Another sign-in's cookie: the pass was made for another session
		// (a forwarded link, or a cookie someone else set in this browser).
		writeDBToolsPage(w, r, http.StatusForbidden, dbToolsReasonPass)
		return
	}
	admitted, refused := p.admitDBToolsRequest(w, r, cookie, "/dbtool/"+pass.tool+"/", dbToolsRequestIsUse(r))
	if refused != nil {
		p.writeDBToolsRefusal(w, r, refused)
		return
	}
	if caller := currentCaller(admitted); caller == nil || caller.ID != pass.userID {
		writeDBToolsPage(w, r, http.StatusForbidden, dbToolsReasonPass)
		return
	}
	if p.dbToolRemoving(pass.tool) {
		writeDBToolsPage(w, r, http.StatusConflict, dbToolsReasonRemoving)
		return
	}
	if installed, known := p.dbToolInstalled(r.Context(), pass.tool, false); known && !installed {
		p.dbTools.endTool(pass.tool, dbToolsReasonNotInstalled)
		writeDBToolsPage(w, r, http.StatusConflict, dbToolsReasonNotInstalled)
		return
	}
	recordToolsDoorUse(admitted)
	value, err := p.dbTools.openSession(dbToolSession{
		panelSessionHash: pass.sessionHash, userID: pass.userID, tool: pass.tool, host: host,
		client: dbToolsClientKey(r.RemoteAddr),
	}, now)
	if err != nil {
		writeDBToolsPage(w, r, http.StatusServiceUnavailable, dbToolsReasonUnavailable)
		return
	}
	setDBToolsOwnHeaders(w.Header())
	// A browser-session cookie: no Expires, no Max-Age.
	http.SetCookie(w, &http.Cookie{
		Name: dbToolsCookieName, Value: value, Path: "/", Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode,
	})
	w.Header().Set("Location", "/dbtool/"+pass.tool+"/")
	w.WriteHeader(http.StatusSeeOther)
}

// dbToolsPanelCookie reads the panel's session cookie on the tools' port:
// exactly once, under the name in use (the transition's plain name is the
// panel port's business), and the "Log in as" cookie at most once. Nothing
// is written: the panel's own port deals with its cookies.
func (p *Panel) dbToolsPanelCookie(r *http.Request) (signinCookie, bool, dbToolsReason) {
	cookie, present, err := p.readSessionCookie(r)
	if err == nil {
		if _, impErr := p.impersonatorCookieValue(r); impErr != nil && impErr != http.ErrNoCookie {
			err = impErr
		}
	}
	if err != nil {
		return signinCookie{}, false, dbToolsReasonDuplicate
	}
	if !present || cookie.legacy {
		return signinCookie{}, false, dbToolsReasonSignedOut
	}
	return cookie, true, ""
}

// dbToolsRefusal is a refusal the shared admission wrote: its status and
// code; the door answers it with its own page.
type dbToolsRefusal struct {
	status int
	code   string
}

// admitDBToolsRequest runs the panel's admission (admitSessionCookie) for
// path, the tool's path: with toolsDoorUse when the request is the person's
// use (recorded only once every check passed), otherwise toolsDoor (never
// use). Headers it sets (cookie removals, Cache-Control) stay on w; its
// answer is not sent: the refusal is returned.
func (p *Panel) admitDBToolsRequest(w http.ResponseWriter, r *http.Request, cookie signinCookie, path string, use bool) (*http.Request, *dbToolsRefusal) {
	gated := r
	if r.URL.Path != path {
		gated = r.Clone(r.Context())
		gated.URL.Path, gated.URL.RawPath = path, ""
	}
	door := toolsDoor
	if use {
		door = toolsDoorUse
	}
	capture := &dbToolsRefusalCapture{header: w.Header()}
	admitted, ok := p.admitSessionCookie(capture, gated, cookie, door)
	if ok {
		return admitted, nil
	}
	refusal := &dbToolsRefusal{status: capture.status}
	if refusal.status == 0 {
		refusal.status = http.StatusForbidden
	}
	var body struct {
		Code string `json:"code"`
	}
	if json.Unmarshal(capture.body.Bytes(), &body) == nil {
		refusal.code = body.Code
	}
	return admitted, refusal
}

// dbToolsRefusalCapture keeps the status and body the admission wrote; its
// headers are the real answer's.
type dbToolsRefusalCapture struct {
	header http.Header
	status int
	body   bytes.Buffer
}

func (c *dbToolsRefusalCapture) Header() http.Header { return c.header }
func (c *dbToolsRefusalCapture) WriteHeader(status int) {
	if c.status == 0 {
		c.status = status
	}
}
func (c *dbToolsRefusalCapture) Write(data []byte) (int, error) {
	if c.status == 0 {
		c.status = http.StatusOK
	}
	if c.body.Len() < 4096 {
		c.body.Write(data)
	}
	return len(data), nil
}

// dbToolsSessionEnded: the refusal means the panel session itself is over
// (401), so the tools session goes with it.
func (refusal *dbToolsRefusal) sessionEnded() bool {
	return refusal != nil && refusal.status == http.StatusUnauthorized
}

// serveDBTool is a request for a tool: the tools session, its panel session
// and the full admission, then the tool.
func (p *Panel) serveDBTool(w http.ResponseWriter, r *http.Request, tool string) {
	now := time.Now()
	// Never from another site; a change only from the tools' own pages; from
	// another origin of the same site only a top-level navigation.
	if !dbToolsFetchAllowed(r) {
		writeDBToolsPage(w, r, http.StatusForbidden, dbToolsReasonCrossSite)
		return
	}
	use := dbToolsRequestIsUse(r)
	admitted, value, record, ok := p.admitDBToolsSession(w, r, tool, use, nil, now)
	if !ok {
		return
	}
	if use {
		p.dbTools.touchSession(value, now)
	}
	p.sweepDBToolsJars(r.Context(), now, false)
	setDBToolsToolHeaders(w.Header())
	p.dbTools.proxyOnce.Do(func() {
		target := dbToolsUpstream
		p.dbTools.proxy = newDBToolProxyWithJars(&target, &p.dbTools.jars)
	})
	// The tool's cookies: this panel session's jar of this tool. The body
	// goes on as it is, with no limit of the door's own; an upload that
	// stops is told apart (dbtool_upload.go).
	p.dbTools.proxy.ServeHTTP(w, withDBToolsJar(watchDBToolsBody(admitted), dbToolsJarKey{session: record.panelSessionHash, tool: tool, account: record.userID}))
}

// admitDBToolsSession is the per-request admission of a tools session, shared
// by a tool's requests and the door's activity report (dbtool_activity.go):
// exactly one tools cookie naming a live record made under this host name,
// the client address of the redemption (checked right after the host name,
// before anything else of the record is looked at or changed: second fix
// round, point 3), the record's tool (tool, or any tool when tool is ""),
// the tools session not past its life nor idle, exactly one panel
// session cookie that is the record's, the full admission of that panel
// session (with use recorded only after it all passed), the record's
// account, the tool installed. limit, when set, is asked once the record,
// the client address and the panel cookie matched (the activity report's own
// rate; a refusal before that touches no limiter). It writes every refusal itself and
// answers ok false then; nothing of a refused request counts as use.
func (p *Panel) admitDBToolsSession(w http.ResponseWriter, r *http.Request, tool string, use bool, limit *rateLimiter, now time.Time) (*http.Request, string, dbToolSession, bool) {
	values := nonEmpty(cookieValues(r, dbToolsCookieName))
	switch {
	case len(values) == 0:
		p.serveDBToolsAnonymous(w, r, dbToolsReasonStart)
		return nil, "", dbToolSession{}, false
	case len(values) > 1:
		p.expireDBToolsCookie(w)
		writeDBToolsPage(w, r, http.StatusForbidden, dbToolsReasonDuplicate)
		return nil, "", dbToolSession{}, false
	}
	value := values[0]
	record, found := p.dbTools.session(value)
	if !found {
		// Why it ended, told only to the holder of this cookie: the record
		// of its end, a cookie of another panel process (a restart), or
		// nothing known (dbtool_ended.go).
		cause, minutes := p.dbTools.whyEnded(value, dbToolsClientKey(r.RemoteAddr), time.Now())
		p.expireDBToolsCookie(w)
		p.serveDBToolsAnonymousN(w, r, cause, minutes)
		return nil, "", dbToolSession{}, false
	}
	host := dbToolsHostName(r.Host)
	if host == "" || record.host != host {
		setDBToolsOwnHeaders(w.Header())
		http.Error(w, "Misdirected Request", http.StatusMisdirectedRequest)
		return nil, "", dbToolSession{}, false
	}
	if dbToolsClientKey(r.RemoteAddr) != record.client {
		// Kept for the browser that opened it; this request is refused, and
		// before anything else of the session is looked at (second fix round,
		// point 3): from another address the holder of the cookie's value is
		// told only that the address is not the one - not the other tool, the
		// session's life or its idle minutes - and the request ends no
		// session, moves no clock and writes no record.
		writeDBToolsPage(w, r, http.StatusForbidden, dbToolsReasonAddress)
		return nil, "", dbToolSession{}, false
	}
	if tool == "" {
		tool = record.tool
	}
	if record.tool != tool {
		writeDBToolsPage(w, r, http.StatusForbidden, dbToolsReasonOtherTool)
		return nil, "", dbToolSession{}, false
	}
	access := p.panelAccess(r.Context())
	if now.Sub(record.created) >= dbToolsSessionLife {
		// Its panel session (24 hours at most) is over too.
		p.dbTools.endSession(value, dbToolsReasonSignedOut, 0)
		p.expireDBToolsCookie(w)
		writeDBToolsPage(w, r, http.StatusUnauthorized, dbToolsReasonSignedOut)
		return nil, "", dbToolSession{}, false
	}
	if now.Sub(record.lastUse) > access.idle {
		p.dbTools.endSession(value, dbToolsReasonEndedIdle, access.idleMin)
		p.expireDBToolsCookie(w)
		writeDBToolsPageN(w, r, http.StatusUnauthorized, dbToolsReasonEndedIdle, access.idleMin)
		return nil, "", dbToolSession{}, false
	}
	cookie, ok, reason := p.dbToolsPanelCookie(r)
	if !ok {
		if reason == dbToolsReasonSignedOut {
			// No panel cookie came with the request (B1 ends the tools session
			// then: this browser no longer proves the panel session). That is
			// what the window says and what is recorded, not "signed out":
			// the panel session itself may still be live (fix round 1 after
			// the first review, point 5a).
			reason = dbToolsReasonNoPanelCookie
			p.dbTools.endSession(value, reason, 0)
			p.dbTools.jars.endSession(record.panelSessionHash)
			p.expireDBToolsCookie(w)
		}
		writeDBToolsPage(w, r, http.StatusUnauthorized, reason)
		return nil, "", dbToolSession{}, false
	}
	if subtle.ConstantTimeCompare([]byte(dbToolsHash(cookie.token)), []byte(record.panelSessionHash)) != 1 {
		// A tools cookie of another sign-in (planted, or left from one that
		// ended): never used with this browser's session, and nothing of
		// that session is told.
		p.expireDBToolsCookie(w)
		writeDBToolsPage(w, r, http.StatusForbidden, dbToolsReasonOtherSignin)
		return nil, "", dbToolSession{}, false
	}
	// The report's own rate, asked only now (fix round 1 after the first
	// review, point 3): the tools session is live, the request comes from
	// its client address and carries its own panel session's cookie, so a
	// holder of the tools cookie's value alone (elsewhere, or without that
	// panel cookie) is refused before it and cannot use up the rightful
	// person's reports.
	if limit != nil && !limit.allow(dbToolsHash(value)) {
		w.Header().Set("Retry-After", "60")
		writeDBToolsPage(w, r, http.StatusTooManyRequests, dbToolsReasonTooMany)
		return nil, "", dbToolSession{}, false
	}
	// A tool's request is admitted under its own path; the activity report
	// under its tool's path (the same gates: team members, licence).
	gatedPath := r.URL.Path
	if dbToolOfPath(gatedPath) != tool {
		gatedPath = "/dbtool/" + tool + "/"
	}
	admitted, refused := p.admitDBToolsRequest(w, r, cookie, gatedPath, use)
	if refused != nil {
		if refused.sessionEnded() {
			// The panel session is over: its tools session and its jars go.
			cause, minutes := dbToolsReasonSignedOut, 0
			if refused.code == errCodeSessionIdle {
				cause, minutes = dbToolsReasonEndedIdle, access.idleMin
			}
			p.dbTools.endSession(value, cause, minutes)
			p.dbTools.jars.endSession(record.panelSessionHash)
			p.expireDBToolsCookie(w)
		}
		p.writeDBToolsRefusal(w, r, refused)
		return nil, "", dbToolSession{}, false
	}
	if caller := currentCaller(admitted); caller == nil || caller.ID != record.userID {
		p.dbTools.endSession(value, dbToolsReasonOtherSignin, 0)
		p.expireDBToolsCookie(w)
		writeDBToolsPage(w, r, http.StatusForbidden, dbToolsReasonOtherSignin)
		return nil, "", dbToolSession{}, false
	}
	if p.dbToolRemoving(tool) {
		p.dbTools.endTool(tool, dbToolsReasonRemoving)
		p.expireDBToolsCookie(w)
		writeDBToolsPage(w, r, http.StatusConflict, dbToolsReasonRemoving)
		return nil, "", dbToolSession{}, false
	}
	if installed, known := p.dbToolInstalled(r.Context(), tool, false); known && !installed {
		p.dbTools.endTool(tool, dbToolsReasonNotInstalled)
		p.expireDBToolsCookie(w)
		writeDBToolsPage(w, r, http.StatusConflict, dbToolsReasonNotInstalled)
		return nil, "", dbToolSession{}, false
	}
	// Every check passed: the panel session's use, when this is use.
	recordToolsDoorUse(admitted)
	return admitted, value, record, true
}

func (p *Panel) expireDBToolsCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name: dbToolsCookieName, Value: "", Path: "/", Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode, MaxAge: -1,
	})
}

// writeDBToolsRefusal answers a refusal of the shared admission with the
// door's page, by its code.
func (p *Panel) writeDBToolsRefusal(w http.ResponseWriter, r *http.Request, refusal *dbToolsRefusal) {
	reason := dbToolsReasonSignedOut
	switch refusal.code {
	case errCodeSessionIdle:
		writeDBToolsPageN(w, r, refusal.status, dbToolsReasonEndedIdle, p.panelAccess(r.Context()).idleMin)
		return
	case "license_required":
		reason = dbToolsReasonLicence
	case errCodeLicenseVerificationUnavailable, errCodeLicenseStatusUnavailable, errCodeAuthStatusUnavailable:
		reason = dbToolsReasonUnavailable
	case errCodeAccountSuspended, errCodeSubscriptionSuspended:
		reason = dbToolsReasonSuspended
	case errCodeAdditionalUserScope:
		reason = dbToolsReasonTeamMember
	case errCodePanelAccessNotAllowed:
		reason = dbToolsReasonAddressList
	default:
		if refusal.status == http.StatusServiceUnavailable {
			reason = dbToolsReasonUnavailable
		} else if refusal.status != http.StatusUnauthorized {
			reason = dbToolsReasonRefused
		}
	}
	writeDBToolsPage(w, r, refusal.status, reason)
}

// dbToolsReason is what the door's page says.
type dbToolsReason string

const (
	dbToolsReasonStart         dbToolsReason = "start"
	dbToolsReasonPass          dbToolsReason = "pass"
	dbToolsReasonCrossSite     dbToolsReason = "cross_site"
	dbToolsReasonSignedOut     dbToolsReason = "signed_out"
	dbToolsReasonDuplicate     dbToolsReason = "duplicate"
	dbToolsReasonAddress       dbToolsReason = "address"
	dbToolsReasonOtherTool     dbToolsReason = "other_tool"
	dbToolsReasonLicence       dbToolsReason = "licence"
	dbToolsReasonUnavailable   dbToolsReason = "unavailable"
	dbToolsReasonSuspended     dbToolsReason = "suspended"
	dbToolsReasonTeamMember    dbToolsReason = "team_member"
	dbToolsReasonAddressList   dbToolsReason = "address_list"
	dbToolsReasonRefused       dbToolsReason = "refused"
	dbToolsReasonNotInstalled  dbToolsReason = "not_installed"
	dbToolsReasonTooMany       dbToolsReason = "too_many"
	dbToolsReasonServiceWorker dbToolsReason = "service_worker"
	dbToolsReasonToolDown      dbToolsReason = "tool_down"
	dbToolsReasonNotFound      dbToolsReason = "not_found"
	// Why a tools session ended (slice C1, dbtool_ended.go) and a tool
	// being removed (dbtool_removal.go).
	dbToolsReasonEndedSignOut dbToolsReason = "ended_sign_out"
	dbToolsReasonEndedLogInAs dbToolsReason = "ended_log_in_as"
	dbToolsReasonEndedReturn  dbToolsReason = "ended_return"
	dbToolsReasonEndedIdle    dbToolsReason = "ended_idle"
	dbToolsReasonRestarted    dbToolsReason = "restarted"
	dbToolsReasonEvicted      dbToolsReason = "evicted"
	dbToolsReasonEvictedAll   dbToolsReason = "evicted_all"
	dbToolsReasonUnknown      dbToolsReason = "unknown"
	dbToolsReasonOtherSignin  dbToolsReason = "other_signin"
	dbToolsReasonRemoving     dbToolsReason = "removing"
	dbToolsReasonTooLarge     dbToolsReason = "too_large"
	// Fix round 1 after the first review, point 5a: a window's request came
	// without the panel's sign-in cookie.
	dbToolsReasonNoPanelCookie dbToolsReason = "no_panel_cookie"
	// Point 6: the browser's upload stopped before it was whole.
	dbToolsReasonUploadStopped dbToolsReason = "upload_stopped"
	// Slice C2: the tools' local server refused the panel's key.
	dbToolsReasonKeyRefused dbToolsReason = "tools_key"
	// Slice C2, first fix round, point 3: another account's program listens
	// on the tools' address, or the kernel's table of listeners cannot be
	// read; nothing was forwarded.
	dbToolsReasonForeignListener dbToolsReason = "tools_listener"
	dbToolsReasonListenerUnknown dbToolsReason = "tools_listener_unknown"
)

// dbToolsWords are the page's sentences, English and Turkish: the reason,
// who acts, the next action and how it goes on (D-024).
var dbToolsWords = map[dbToolsReason][2]string{
	dbToolsReasonStart: {
		"The database tools open from the panel. In the panel, open a domain's Databases and press Open phpMyAdmin or Open phpPgAdmin; the tool then opens here, in its own window.",
		"Veritabanı araçları panelden açılır. Panelde bir alan adının Veritabanları bölümünü açın ve phpMyAdmin'i aç ya da phpPgAdmin'i aç düğmesine basın; araç burada, kendi penceresinde açılır.",
	},
	// Slice C1 (design addendum Point 5 (a)): the one cause, said only to the
	// holder of that window's tools cookie (dbtool_ended.go).
	dbToolsReasonEndedSignOut: {
		"You signed out of the panel, so this tool window was closed too. Sign in to the panel, then open the tool again from Databases.",
		"Panelden çıkış yaptınız; bu araç penceresi de kapandı. Panele giriş yapın, sonra aracı Veritabanları bölümünden yeniden açın.",
	},
	dbToolsReasonEndedLogInAs: {
		"This window belonged to your own sign-in, which was set aside when you used Log in as, so it was closed. Open the tool from the account you are working in now, or return to your own account first.",
		"Bu pencere kendi girişinize aitti; “Farklı giriş yap” kullandığınızda o giriş bir kenara alındı ve pencere kapatıldı. Aracı şu an çalıştığınız hesaptan açın ya da önce kendi hesabınıza dönün.",
	},
	dbToolsReasonEndedReturn: {
		"This window was opened inside the account you left with Return to my account, so it was closed. Open the tool again from your own account: Databases, Open.",
		"Bu pencere “Hesabıma dön” ile ayrıldığınız hesabın içinde açılmıştı; kapatıldı. Aracı kendi hesabınızdan yeniden açın: Veritabanları, Aç.",
	},
	dbToolsReasonEndedIdle: {
		"Nothing was done in this tool window for {n} minutes, the panel's idle setting, so it was closed. Open the tool again from the panel: Databases, Open.",
		"Bu araç penceresinde {n} dakika (panelin boşta kalma süresi) hiçbir şey yapılmadı; kapatıldı. Aracı panelden yeniden açın: Veritabanları, Aç.",
	},
	dbToolsReasonRestarted: {
		"The panel was restarted (an update, the server's owner or the server itself), so every tool window was closed. Open the tool again from the panel; the tool asks for its database sign-in again.",
		"Panel yeniden başlatıldı (bir güncelleme, sunucunun sahibi ya da sunucunun kendisi); bütün araç pencereleri kapandı. Aracı panelden yeniden açın; araç veritabanı girişini yeniden ister.",
	},
	dbToolsReasonEvicted: {
		"More tool windows were opened in this sign-in than the panel keeps (five), so this one, unused the longest, was closed. Open the tool again from the panel.",
		"Bu girişte panelin tuttuğundan (beş) fazla araç penceresi açıldı; en uzun süredir kullanılmayan bu pencere kapatıldı. Aracı panelden yeniden açın.",
	},
	dbToolsReasonEvictedAll: {
		"The panel keeps a limited number of open tool windows on this server, and this one was unused the longest, so it was closed. Open the tool again from the panel: Databases, Open.",
		"Panel bu sunucuda sınırlı sayıda açık araç penceresi tutar ve en uzun süredir kullanılmayan bu pencereydi; kapatıldı. Aracı panelden yeniden açın: Veritabanları, Aç.",
	},
	dbToolsReasonUnknown: {
		"This window's sign-in to the tool is not known to the panel, so it was not used. Open the tool again from the panel: Databases, Open.",
		"Bu pencerenin araca girişi panelce bilinmiyor; kullanılmadı. Aracı panelden yeniden açın: Veritabanları, Aç.",
	},
	dbToolsReasonNoPanelCookie: {
		"This window's request came without the panel's sign-in cookie, so this tool window was closed. If you are still signed in to the panel, open the tool again from Databases; if not, sign in to the panel first.",
		"Bu pencerenin isteği panelin giriş çerezi olmadan geldi; bu araç penceresi kapatıldı. Panele girişiniz sürüyorsa aracı Veritabanları bölümünden yeniden açın; sürmüyorsa önce panele giriş yapın.",
	},
	dbToolsReasonOtherSignin: {
		"This window's sign-in to the tool belongs to another sign-in to the panel than this browser's, so it was not used. Open the tool again from the panel: Databases, Open.",
		"Bu pencerenin araca girişi bu tarayıcınınkine değil, panele yapılmış başka bir girişe ait; kullanılmadı. Aracı panelden yeniden açın: Veritabanları, Aç.",
	},
	dbToolsReasonPass: {
		"This link to the tool was already used, is more than a minute old, or belongs to another sign-in, so it was not used. Open the tool again from the panel; every press of Open makes a new one.",
		"Araca giden bu bağlantı zaten kullanılmış, bir dakikadan eski ya da başka bir girişe ait; kullanılmadı. Aracı panelden yeniden açın; Aç'a her basış yenisini oluşturur.",
	},
	dbToolsReasonCrossSite: {
		"This request came from another website or another page of this server, not from the panel's Open button or the tool's own pages, so it was refused and nothing was changed. Open the tool from the panel.",
		"Bu istek panelin Aç düğmesinden ya da aracın kendi sayfalarından değil, başka bir web sitesinden ya da bu sunucunun başka bir sayfasından geldi; reddedildi ve hiçbir şey değişmedi. Aracı panelden açın.",
	},
	dbToolsReasonSignedOut: {
		"Your sign-in to the panel has ended, so the tool is closed too. Sign in to the panel, then open the tool again from Databases.",
		"Panele girişiniz sona erdi; araç da kapandı. Panele giriş yapın, sonra aracı Veritabanları bölümünden yeniden açın.",
	},
	dbToolsReasonDuplicate: {
		"This browser sent a sign-in cookie more than once, so none was used. Open the panel, sign in again there, then open the tool again.",
		"Bu tarayıcı bir giriş çerezini birden çok kez gönderdi; hiçbiri kullanılmadı. Paneli açın, orada yeniden giriş yapın, sonra aracı yeniden açın.",
	},
	dbToolsReasonAddress: {
		"This browser now reaches the server from another network address than when the tool was opened, so the tool's sign-in was not used. Open the tool again from the panel.",
		"Bu tarayıcı sunucuya artık araç açıldığındakinden başka bir ağ adresinden ulaşıyor; aracın girişi kullanılmadı. Aracı panelden yeniden açın.",
	},
	// Slice C1: one tool at a time in a browser (the one tools cookie), said
	// as what happened (design addendum Point 5 (c)).
	dbToolsReasonOtherTool: {
		"This window was closed because the other database tool was opened in this browser; one tool at a time is open in a browser. Open this tool again from the panel: Databases, Open.",
		"Bu tarayıcıda öteki veritabanı aracı açıldığı için bu pencere kapatıldı; bir tarayıcıda aynı anda tek araç açık olur. Bu aracı panelden yeniden açın: Veritabanları, Aç.",
	},
	dbToolsReasonLicence: {
		"The panel's licence is not active, so the database tools are closed like every panel screen. Websites and databases keep running. The server administrator renews the licence in the panel; then open the tool again.",
		"Panelin lisansı etkin değil; veritabanı araçları da her panel ekranı gibi kapalı. Web siteleri ve veritabanları çalışmaya devam eder. Sunucu yöneticisi lisansı panelde yeniler; sonra aracı yeniden açın.",
	},
	dbToolsReasonUnavailable: {
		"The panel could not check your sign-in or its licence just now, so this request did not go to the tool. Reload this page in a moment; if it stays, open the tool again from the panel.",
		"Panel girişinizi ya da lisansını şu anda denetleyemedi; bu istek araca gitmedi. Bir süre sonra bu sayfayı yenileyin; böyle kalırsa aracı panelden yeniden açın.",
	},
	dbToolsReasonSuspended: {
		"This account is suspended, so the database tools are closed. The reseller or administrator named in the panel can lift the suspension.",
		"Bu hesap askıya alındı; veritabanı araçları kapalı. Askıyı paneldeki bayi ya da yönetici kaldırabilir.",
	},
	dbToolsReasonTeamMember: {
		"Team members cannot open the database tools. The account's owner opens them from the panel.",
		"Ekip üyeleri veritabanı araçlarını açamaz. Hesabın sahibi onları panelden açar.",
	},
	dbToolsReasonAddressList: {
		"Administrator sign-in is accepted only from the listed addresses, and this address is not one of them, so the tool did not open. Connect from a listed address and open the tool again from the panel.",
		"Yönetici girişi yalnız listelenen adreslerden kabul edilir ve bu adres onlardan biri değil; araç açılmadı. Listelenen bir adresten bağlanın ve aracı panelden yeniden açın.",
	},
	dbToolsReasonRefused: {
		"The panel refused this request for your sign-in, so it did not go to the tool. Open the panel: it says why and what to do.",
		"Panel girişiniz için bu isteği reddetti; istek araca gitmedi. Paneli açın: nedenini ve ne yapılacağını orada söyler.",
	},
	// Fix round 1 after the first review, point 6: the limit is the tools'
	// own web server's (the server owner's), not the door's.
	dbToolsReasonTooLarge: {
		"What this page sent is larger than this server's database tools take, so nothing was imported or changed. Import a larger file with the panel’s own Import: Databases, the database, Import. It takes large files in parts.",
		"Bu sayfanın gönderdiği veri bu sunucunun veritabanı araçlarının aldığından büyük; hiçbir şey içe aktarılmadı ya da değişmedi. Daha büyük bir dosyayı panelin kendi İçe aktar düğmesiyle aktarın: Veritabanları, veritabanı, İçe aktar. Büyük dosyaları parça parça alır.",
	},
	dbToolsReasonUploadStopped: {
		"What this page was sending stopped before it was complete (the connection broke or stayed too slow), so the tool did not receive it and nothing was imported or changed. Check the connection, then send it again from the tool.",
		"Bu sayfanın gönderdiği veri tamamlanmadan kesildi (bağlantı koptu ya da fazla yavaş kaldı); araç onu almadı ve hiçbir şey içe aktarılmadı ya da değişmedi. Bağlantıyı denetleyin, sonra araçtan yeniden gönderin.",
	},
	// Second fix round, point 4: true whether the Agent's removal call then
	// went through or refused (the tool then stays installed), as the record
	// keeps these words for a day.
	dbToolsReasonRemoving: {
		"The removal of this tool was started on this server, so its window was closed. If the tool still opens from Databases, open it again there; if it does not, the server administrator can install it again under Components.",
		"Bu aracın kaldırılması bu sunucuda başlatıldı; penceresi kapatıldı. Araç Veritabanları bölümünden hâlâ açılıyorsa oradan yeniden açın; açılmıyorsa sunucu yöneticisi onu Bileşenler'de yeniden kurabilir.",
	},
	dbToolsReasonNotInstalled: {
		"This tool is no longer installed on this server, so its window was closed. The server administrator installs it again under Components if it is needed.",
		"Bu araç artık bu sunucuda kurulu değil; penceresi kapatıldı. Gerekirse sunucu yöneticisi onu Bileşenler'de yeniden kurar.",
	},
	dbToolsReasonTooMany: {
		"Too many requests came from this address. Wait a minute, then open the tool again from the panel.",
		"Bu adresten çok fazla istek geldi. Bir dakika bekleyin, sonra aracı panelden yeniden açın.",
	},
	dbToolsReasonServiceWorker: {
		"The database tools' address does not allow background scripts, so this request was refused. The tool works without it.",
		"Veritabanı araçlarının adresi arka plan betiklerine izin vermez; bu istek reddedildi. Araç onsuz çalışır.",
	},
	dbToolsReasonNotFound: {
		"This is not an address of the database tools, so nothing was opened. Open the tool from the panel: Databases, Open.",
		"Bu, veritabanı araçlarının bir adresi değil; hiçbir şey açılmadı. Aracı panelden açın: Veritabanları, Aç.",
	},
	// Slice C2 (dbtool_upstream_key.go): true at the moment the side doors
	// step switches the tools' server (a request with a body sent then) and
	// while the key file cannot be used; never names the key or whether the
	// panel holds one.
	dbToolsReasonKeyRefused: {
		"The tools' own web server on this server and the panel do not agree yet on the key that lets only the panel in, so the tool could not open and nothing was sent to it. If CelikPanel changed that server in the last few minutes, reload this page; if this stays, the server administrator opens Problems now in the panel, which says what to do.",
		"Bu sunucudaki araçların kendi web sunucusu ile panel, yalnız panelin girmesine izin veren anahtar üzerinde henüz anlaşmıyor; araç açılamadı ve ona hiçbir şey gönderilmedi. CelikPanel o sunucuyu son birkaç dakikada değiştirdiyse bu sayfayı yenileyin; böyle kalırsa sunucu yöneticisi paneldeki Şu anki sorunlar'ı açar, ne yapılacağını orada söyler.",
	},
	// Slice C2, first fix round, point 3 (dbtool_upstream_key.go): nothing
	// was forwarded to a listener that is not root's, or that could not be
	// told.
	dbToolsReasonForeignListener: {
		"A program that is not this server's own web server (nginx) listens on the tools' local address 127.0.0.1:8306, so the panel sent nothing to it: no request, no sign-in, no cookie. The server administrator looks at what listens on port 8306 (sudo ss -ltnp 'sport = :8306'), stops it and makes sure nginx runs (sudo systemctl start nginx); then reload this page.",
		"Araçların yerel adresi 127.0.0.1:8306'da bu sunucunun kendi web sunucusu (nginx) olmayan bir program dinliyor; panel ona hiçbir şey göndermedi: ne istek, ne giriş, ne çerez. Sunucu yöneticisi 8306 numaralı portta neyin dinlediğine bakar (sudo ss -ltnp 'sport = :8306'), onu durdurur ve nginx'in çalıştığından emin olur (sudo systemctl start nginx); sonra bu sayfayı yenileyin.",
	},
	dbToolsReasonListenerUnknown: {
		"The panel could not read the kernel's list of listening sockets (/proc/net/tcp), so it cannot tell whether this server's own web server answers on the tools' local address, and it sent nothing there. The server administrator checks the panel's service: a ProcSubset=pid line added to celikpanel-panel.service hides that list; remove it and restart the panel (sudo systemctl restart celikpanel-panel); then reload this page.",
		"Panel çekirdeğin dinleyen soketler listesini (/proc/net/tcp) okuyamadı; araçların yerel adresinde bu sunucunun kendi web sunucusunun yanıt verip vermediğini bilemiyor ve oraya hiçbir şey göndermedi. Sunucu yöneticisi panelin hizmetini denetler: celikpanel-panel.service dosyasına eklenmiş bir ProcSubset=pid satırı bu listeyi gizler; satırı kaldırıp paneli yeniden başlatır (sudo systemctl restart celikpanel-panel); sonra bu sayfayı yenileyin.",
	},
	dbToolsReasonToolDown: {
		"The tools' own web server on this server did not answer, so the tool could not open. The server administrator checks the tool under Components (a stopped web server or PHP-FPM shows in Problems now); then reload this page.",
		"Araçların bu sunucudaki kendi web sunucusu yanıt vermedi; araç açılamadı. Sunucu yöneticisi aracı Bileşenler'de denetler (durmuş web sunucusu ya da PHP-FPM Şu anki sorunlar'da görünür); sonra bu sayfayı yenileyin.",
	},
}

// writeDBToolsPage writes the door's one page: the reason in English and
// Turkish and a link to the panel's Databases page. No tool content, no
// version, no script.
func writeDBToolsPage(w http.ResponseWriter, r *http.Request, status int, reason dbToolsReason) {
	writeDBToolsPageN(w, r, status, reason, 0)
}

// writeDBToolsPageN is writeDBToolsPage with the idle words' minutes ({n}).
func writeDBToolsPageN(w http.ResponseWriter, r *http.Request, status int, reason dbToolsReason, minutes int) {
	words, ok := dbToolsWords[reason]
	if !ok {
		words = dbToolsWords[dbToolsReasonStart]
	}
	if minutes <= 0 {
		minutes = sessionIdleDefault
	}
	for i := range words {
		words[i] = strings.ReplaceAll(words[i], "{n}", strconv.Itoa(minutes))
	}
	link := ""
	if host := dbToolsHostName(r.Host); host != "" {
		link = "https://" + net.JoinHostPort(host, strconv.Itoa(panelPort())) + "/databases"
	}
	setDBToolsOwnHeaders(w.Header())
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	var page strings.Builder
	page.WriteString(`<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>Database tools</title>
<style>body{font:16px/1.5 system-ui,sans-serif;max-width:36rem;margin:3rem auto;padding:0 1rem;color:#1f2328;background:#fff}h1{font-size:1.25rem}p{margin:.5rem 0}a{color:#0969da}hr{border:0;border-top:1px solid #d0d7de;margin:1.5rem 0}@media (prefers-color-scheme:dark){body{color:#e6edf3;background:#0d1117}a{color:#58a6ff}hr{border-top-color:#30363d}}</style>
</head><body data-dbtools-reason="`)
	page.WriteString(html.EscapeString(string(reason)))
	page.WriteString(`">
<h1>Database tools</h1>
<p>`)
	page.WriteString(html.EscapeString(words[0]))
	page.WriteString("</p>\n")
	if link != "" {
		page.WriteString(`<p><a href="` + html.EscapeString(link) + `">Open the panel's Databases page</a></p>` + "\n")
	}
	page.WriteString(`<hr>
<h1 lang="tr">Veritabanı araçları</h1>
<p lang="tr">`)
	page.WriteString(html.EscapeString(words[1]))
	page.WriteString("</p>\n")
	if link != "" {
		page.WriteString(`<p lang="tr"><a href="` + html.EscapeString(link) + `">Panelin Veritabanları sayfasını açın</a></p>` + "\n")
	}
	page.WriteString("</body></html>\n")
	_, _ = w.Write([]byte(page.String()))
}

// dbToolsInstalledCache is the last read of which tools are installed (the
// Agent's inventory), so a tool's every request does not ask the Agent.
type dbToolsInstalledCache struct {
	mu   sync.Mutex
	at   time.Time
	ids  map[string]bool
	read bool
}

const (
	// dbToolsInstalledFresh: a read younger than this is used as it is.
	dbToolsInstalledFresh = 30 * time.Second
	// dbToolsInstalledStale: when the Agent does not answer, a read younger
	// than this still decides; an older one is "not known" (the tools keep
	// working: an unknown inventory never closes them).
	dbToolsInstalledStale = 10 * time.Minute
)

// readInstalledServices reads the Agent's inventory (read only); swapped by
// tests.
var readInstalledServices = func(p *Panel, ctx context.Context) ([]string, error) {
	var installed []string
	if p == nil || p.agentClient == nil {
		return nil, fmt.Errorf("the Agent is not connected")
	}
	readCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := p.callAgentContext(readCtx, "Agent.InstalledServiceIDsStrict", &transport.Empty{}, &installed); err != nil {
		return nil, err
	}
	return installed, nil
}

// dbToolInstalled says whether the tool is installed, and whether that is
// known. fresh forces a new read (the pass: the tool must be installed now).
func (p *Panel) dbToolInstalled(ctx context.Context, tool string, fresh bool) (installed, known bool) {
	cache := &p.dbTools.installed
	cache.mu.Lock()
	defer cache.mu.Unlock()
	now := time.Now()
	if fresh || !cache.read || now.Sub(cache.at) >= dbToolsInstalledFresh {
		if ids, err := readInstalledServices(p, ctx); err == nil {
			cache.ids, cache.at, cache.read = map[string]bool{}, now, true
			for _, id := range ids {
				cache.ids[id] = true
			}
		} else if fresh {
			return false, false
		}
	}
	if !cache.read || now.Sub(cache.at) >= dbToolsInstalledStale {
		return false, false
	}
	return cache.ids[tool], true
}
