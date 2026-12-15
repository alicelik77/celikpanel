package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net"
	"net/http"
	"net/http/httptrace"
	"net/http/httputil"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/alicelik/celikpanel/internal/panellisten"
	"github.com/alicelik/celikpanel/internal/sitesandbox"
)

// The database tool's door: the way to an instance (design B.4-B.6).
//
// Every /api/v1/ request of a window is admitted (dbmAdmitWindow), then sent
// over the subscription's own Unix socket with a header built from the
// allowlist alone plus exactly one X-CDM-Binding; the answer passes only in
// the two shapes B.5 allows, with the kept headers and the door's policy.
// The instance's answers are never marked as the door's: a window's page
// follows only a marked answer, so an instance can neither end a window nor
// make one look ended.

// dbManagerHTTPSocket is the HTTP socket of a subscription's instance
// (design D.2: /run/celikpanel-dbmanager/<sub>-http.sock); swapped by tests.
var dbManagerHTTPSocket = func(subscription int64) string {
	return filepath.Join(sitesandbox.DBManagerSocketDir, strconv.FormatInt(subscription, 10)+"-http.sock")
}

// dbmProxyHostSuffix names the instance in the outgoing address, so the
// transport keeps its connections per subscription; it never reaches a
// resolver (the dial chooses the socket from it).
const dbmProxyHostSuffix = ".dbmanager.invalid"

// dbmAnswerHeaderMax bounds an instance's answer headers (design B.5).
const dbmAnswerHeaderMax = 64 << 10

// dbmToolIdleClose is the tool's own bound: it closes an HTTP connection
// that has been idle for 30 seconds (its idleTimeout, internal/app/app.go,
// used by its panel way's HTTP server). dbmProxyKeptIdle, how long the
// door's transport keeps an idle connection to an instance, must stay
// clearly under it: a POST, PUT or DELETE sent on a connection the tool has
// just closed cannot be sent again by the transport and would read as "did
// not answer". A variable only so a test can shorten both sides.
const dbmToolIdleClose = 30 * time.Second

var dbmProxyKeptIdle = 20 * time.Second

var errDBManagerBadAnswer = errors.New("the instance's answer is not one the door passes")

type dbmProxyTarget struct {
	subscription int64
	binding      string
	host         string
	window       string
	// state counts the window's dials (fix round 1).
	state *dbManagerState
	// sent is the door writer's note (dbmSentNote): dbmNoteSent sets it once
	// the door handed this request's headers to the connection to the
	// instance; a hold that follows says so with dbmDoorSentHeader.
	sent *atomic.Bool
}

// dbmDoorSentHeader is on every hold the door writes (429, or 503 with
// Retry-After) and on no other answer (amendments of 14 December 2026):
// "0" when the request was certainly not written to the tool's socket (the
// door answered before proxying, the dial failed, a limit of the door), "1"
// when it was or may have been (the tool may have received it, and a change
// may have run: D-024, an unknown result is not "nothing happened"). One
// place writes it, dbmMarkSent in the door's writer, from the door's own
// note; it is never taken from the browser's request or the tool's answer,
// which both leave it out (dbmForwardedHeaders, dbmKeptAnswerHeaders).
const dbmDoorSentHeader = "X-CelikPanel-Door-Sent"

// dbmNoteSent puts the standard library's client trace on the outgoing
// request: once the transport has written the request's headers to a
// connection to the instance, sent is set. Headers handed to the
// connection count as written even when the write fails afterwards or the
// transport tries again elsewhere: the door cannot tell those apart from a
// request the tool read, so it says "may have been sent".
func dbmNoteSent(out *http.Request, sent *atomic.Bool) *http.Request {
	if sent == nil {
		return out
	}
	return out.WithContext(httptrace.WithClientTrace(out.Context(), &httptrace.ClientTrace{
		WroteHeaders: func() { sent.Store(true) },
	}))
}

// dbmDialError is a dial to an instance's HTTP socket that found nothing to
// connect to (fix round 1: two in a row end the subscription's windows).
type dbmDialError struct{ err error }

func (e *dbmDialError) Error() string { return "the instance's socket took no connection" }
func (e *dbmDialError) Unwrap() error { return e.err }

type dbmProxyTargetKey struct{}

// dbmForwardedHeaders: the allowlist (design B.4); Host, Content-Length and
// X-CDM-Request are handled on their own.
var dbmForwardedHeaders = []string{
	"Origin", "Content-Type", "Accept", "Accept-Language",
	"Sec-Fetch-Site", "Sec-Fetch-Mode", "Sec-Fetch-Dest",
}

// dbmKeptAnswerHeaders: the instance's answer headers that pass (design B.5).
var dbmKeptAnswerHeaders = []string{
	"Content-Type", "Content-Length", "Vary", "Content-Language", "Retry-After", "Allow", "Date",
}

// dbmOutgoingHeader builds the instance's request header from the allowlist
// alone, then adds the one binding and Accept-Encoding: identity.
func dbmOutgoingHeader(in http.Header, binding string) http.Header {
	out := http.Header{}
	for _, name := range dbmForwardedHeaders {
		if values := in.Values(name); len(values) > 0 {
			out[http.CanonicalHeaderKey(name)] = append([]string(nil), values...)
		}
	}
	if values := in.Values("X-CDM-Request"); len(values) == 1 && values[0] == "1" {
		out.Set("X-CDM-Request", "1")
	}
	out.Set(dbmBindingHeader, binding)
	out.Set("Accept-Encoding", "identity")
	return out
}

// dbmCheckAnswer refuses every answer outside B.5's two shapes and keeps
// only B.5's headers.
func dbmCheckAnswer(answer *http.Response) error {
	status := answer.StatusCode
	if status < 200 || (status >= 300 && status < 400) {
		return errDBManagerBadAnswer
	}
	header := answer.Header
	if status == http.StatusNoContent {
		if len(header.Values("Content-Type")) > 0 || answer.ContentLength > 0 {
			return errDBManagerBadAnswer
		}
		for _, length := range header.Values("Content-Length") {
			if strings.TrimSpace(length) != "0" {
				return errDBManagerBadAnswer
			}
		}
	} else {
		types := header.Values("Content-Type")
		if len(types) != 1 {
			return errDBManagerBadAnswer
		}
		media, params, err := mime.ParseMediaType(types[0])
		if err != nil || media != "application/json" {
			return errDBManagerBadAnswer
		}
		for name, value := range params {
			if name != "charset" || !strings.EqualFold(value, "utf-8") {
				return errDBManagerBadAnswer
			}
		}
	}
	for _, encoding := range header.Values("Content-Encoding") {
		if !strings.EqualFold(strings.TrimSpace(encoding), "identity") {
			return errDBManagerBadAnswer
		}
	}
	kept := http.Header{}
	for _, name := range dbmKeptAnswerHeaders {
		if values := header.Values(name); len(values) > 0 {
			kept[http.CanonicalHeaderKey(name)] = append([]string(nil), values...)
		}
	}
	answer.Header = kept
	// Trailers: the transport fills answer.Trailer only when the body ends,
	// after this check, so clearing it here is not enough; dbmProxyWriter
	// keeps every trailer from the browser (fix round 1).
	answer.Trailer = nil
	// A dial that connected: the window's count of failed dials starts again.
	if answer.Request != nil {
		if target, ok := answer.Request.Context().Value(dbmProxyTargetKey{}).(dbmProxyTarget); ok && target.state != nil {
			target.state.noteDial(target.window, false)
		}
	}
	if status == http.StatusUnauthorized {
		// The tool's 401 sign_in_required: it holds no sign-in for this
		// window any more (its own end, or a new instance). The door decides
		// what the window says; the tool's answer is not passed on.
		body, err := io.ReadAll(io.LimitReader(answer.Body, dbmSignInAnswerMax+1))
		_ = answer.Body.Close()
		if err != nil || len(body) > dbmSignInAnswerMax {
			return errDBManagerBadAnswer
		}
		var refusal struct {
			Error struct {
				Code string `json:"code"`
			} `json:"error"`
		}
		if json.Unmarshal(body, &refusal) == nil && refusal.Error.Code == "sign_in_required" {
			return errDBMSignInGone
		}
		answer.Body = io.NopCloser(bytes.NewReader(body))
		answer.ContentLength = int64(len(body))
	}
	return nil
}

// dbmSignInAnswerMax bounds the 401 body the door reads.
const dbmSignInAnswerMax = 16 << 10

// dbmProxyWriter drops every informational answer (design B.5) and writes
// the door's policy headers at the final status unless the answer is the
// door's own (marked). No trailer reaches the browser (fix round 1): at the
// head every announced or prefixed trailer is removed, and what is set in
// the header after the head (the reverse proxy copies an instance's
// trailers there when its body ends) goes to a header nobody sends.
type dbmProxyWriter struct {
	http.ResponseWriter
	wrote bool
	after http.Header
}

func (w *dbmProxyWriter) Header() http.Header {
	if w.wrote {
		if w.after == nil {
			w.after = http.Header{}
		}
		return w.after
	}
	return w.ResponseWriter.Header()
}

func (w *dbmProxyWriter) WriteHeader(code int) {
	if code < 200 || w.wrote {
		return
	}
	header := w.ResponseWriter.Header()
	header.Del("Trailer")
	for name := range header {
		if strings.HasPrefix(name, http.TrailerPrefix) {
			delete(header, name)
		}
	}
	w.wrote = true
	if header.Get("X-CelikPanel-Door") == "" {
		setDBManagerPolicyHeaders(header)
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *dbmProxyWriter) Write(body []byte) (int, error) {
	if !w.wrote {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(body)
}

func (w *dbmProxyWriter) Flush() {
	if !w.wrote {
		w.WriteHeader(http.StatusOK)
	}
	_ = http.NewResponseController(w.ResponseWriter).Flush()
}

func (w *dbmProxyWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

// dbManagerProxy is the door's one reverse proxy (made once).
func (p *Panel) dbManagerProxy() http.Handler {
	s := &p.dbManager
	s.proxyOnce.Do(func() {
		dialer := &net.Dialer{Timeout: 5 * time.Second}
		transport := &http.Transport{
			DialContext: func(ctx context.Context, _, address string) (net.Conn, error) {
				host, _, err := net.SplitHostPort(address)
				if err != nil {
					return nil, err
				}
				number, found := strings.CutPrefix(strings.TrimSuffix(host, dbmProxyHostSuffix), "s")
				subscription, err := strconv.ParseInt(number, 10, 64)
				if !found || err != nil || !strings.HasSuffix(host, dbmProxyHostSuffix) || subscription <= 0 {
					return nil, errors.New("no instance is named")
				}
				conn, err := dialer.DialContext(ctx, "unix", dbManagerHTTPSocket(subscription))
				if err != nil && ctx.Err() == nil {
					return nil, &dbmDialError{err: err}
				}
				return conn, err
			},
			MaxResponseHeaderBytes: dbmAnswerHeaderMax,
			DisableCompression:     true,
			MaxIdleConnsPerHost:    dbmInFlightPerWindow,
			IdleConnTimeout:        dbmProxyKeptIdle,
			ForceAttemptHTTP2:      false,
		}
		s.proxy = &httputil.ReverseProxy{
			Rewrite: func(out *httputil.ProxyRequest) {
				target, _ := out.In.Context().Value(dbmProxyTargetKey{}).(dbmProxyTarget)
				out.Out.URL.Scheme = "http"
				out.Out.URL.Host = "s" + strconv.FormatInt(target.subscription, 10) + dbmProxyHostSuffix
				// The tool holds a request naming a live sign-in to the
				// origin it was registered with (B.4).
				out.Out.Host = net.JoinHostPort(target.host, strconv.Itoa(panellisten.DBManagerPort))
				out.Out.Header = dbmOutgoingHeader(out.In.Header, target.binding)
				out.Out.Trailer = nil
				out.Out = dbmNoteSent(out.Out, target.sent)
			},
			Transport:      transport,
			FlushInterval:  -1,
			ModifyResponse: dbmCheckAnswer,
			ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
				for name := range w.Header() {
					w.Header().Del(name)
				}
				target, _ := r.Context().Value(dbmProxyTargetKey{}).(dbmProxyTarget)
				switch {
				case errors.Is(err, errDBMSignInGone):
					// The tool holds no sign-in for this window: it ends with
					// the general page and its end call; the subscription's
					// other windows end one by one, each at its own next
					// request or touch (fix round 1: no restart is proven).
					p.dbmRefuse(w, http.StatusUnauthorized, dbmCodeOpenAgain, 0, target.window, true)
					return
				case dbmDialFailure(err):
					// The tool removed beside the panel: its own answer, and the
					// door closes now (fix round 4).
					if p.dbmToolGoneAtDial() {
						p.dbmRefuse(w, http.StatusGone, dbmCodeTurnedOff, 0, target.window, true)
						return
					}
					// Two dials in a row that found no instance end the
					// subscription's windows as not reachable; one stays
					// passing (fix round 1).
					if p.dbManager.noteDial(target.window, true) {
						p.dbmRefuse(w, http.StatusGone, dbmCodeNotReachable, 0, target.window, true)
						return
					}
				}
				code := dbmCodeNotAnswering
				if errors.Is(err, errDBManagerBadAnswer) || strings.Contains(err.Error(), "response headers exceeded") {
					code = dbmCodeBadAnswer
				}
				// The hold says whether the request may have reached the
				// tool: the door's writer reads the note dbmNoteSent kept
				// (dbmMarkSent); status, code and Retry-After stay the same,
				// and a hold marked "1" says that the answer did not come back
				// and whether the request was done is not known
				// (dbmAnswerWords, alpha.169 lab, part 3).
				p.dbmRefuse(w, 0, code, 0, "", true)
			},
		}
	})
	return s.proxy
}

// dbmUpgradeRequest: a request asking for another protocol (websockets).
func dbmUpgradeRequest(r *http.Request) bool {
	if len(r.Header.Values("Upgrade")) > 0 {
		return true
	}
	for _, value := range r.Header.Values("Connection") {
		for _, token := range strings.Split(value, ",") {
			if strings.EqualFold(strings.TrimSpace(token), "upgrade") {
				return true
			}
		}
	}
	return false
}

// serveDBManagerAPI admits a window's request and proxies it (design B.3-B.6).
func (p *Panel) serveDBManagerAPI(w http.ResponseWriter, r *http.Request) {
	// Another site, or another origin of this site: refused before its key
	// is read; it ends nothing (it is not the window's own page).
	if !dbmFetchSameOrigin(r) {
		p.dbmRefuse(w, http.StatusForbidden, dbmCodeCrossSite, 0, "", true)
		return
	}
	named := p.dbmNamedWindow(r)
	if dbmUpgradeRequest(r) {
		p.dbmRefuse(w, http.StatusBadRequest, dbmCodeUpgrade, 0, named, true)
		return
	}
	switch r.Method {
	case http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete:
	default:
		w.Header().Set("Allow", "GET, POST, PUT, DELETE")
		p.dbmRefuse(w, http.StatusMethodNotAllowed, dbmCodeMethod, 0, named, true)
		return
	}
	if r.URL.Path == dbmPresencePath {
		// Presence is the door's own (design B.3): no page reaches the
		// tool's presence route through the door.
		p.dbmRefuse(w, http.StatusNotFound, dbmCodePresence, 0, named, true)
		return
	}
	now := time.Now()
	admitted, ok := p.dbmAdmitWindow(w, r, p.dbManager.seams.useRule().IsUse(r), now)
	if !ok {
		return
	}
	if r.ContentLength < 0 || r.ContentLength > dbmBodyMax {
		p.dbmRefuse(w, http.StatusRequestEntityTooLarge, dbmCodeTooLarge, 0, admitted.window.id, true)
		return
	}
	if !p.dbManager.enterFlight(admitted.window.id) {
		w.Header().Set("Retry-After", "2")
		p.dbmRefuse(w, 0, dbmCodeTooMany, 0, "", true)
		return
	}
	defer p.dbManager.leaveFlight(admitted.window.id)
	ctx, cancel := context.WithTimeout(admitted.request.Context(), dbmProxyDeadline)
	defer cancel()
	ctx = context.WithValue(ctx, dbmProxyTargetKey{}, dbmProxyTarget{
		subscription: admitted.window.target.Subscription, binding: admitted.window.binding, host: admitted.window.host,
		window: admitted.window.id, state: &p.dbManager, sent: dbmSentNote(w),
	})
	// The person's own request goes to the instance: its method, path, query
	// and body as the door's path rules above admitted them. The admission's
	// copy carries the fixed admission path (dbmAdmissionPath) for the
	// panel's gates only and is never forwarded (real-system step of 11
	// December 2026, D1: forwarding it sent every request to the tool's index
	// page).
	r = r.WithContext(ctx)
	r.Body = http.MaxBytesReader(w, r.Body, dbmBodyMax)
	p.dbManagerProxy().ServeHTTP(&dbmProxyWriter{ResponseWriter: w}, r)
}

// enterFlight counts a request in flight for a window (design B.6).
func (s *dbManagerState) enterFlight(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	window, ok := s.windows[id]
	if !ok || window.inFlight >= dbmInFlightPerWindow {
		return false
	}
	window.inFlight++
	return true
}

func (s *dbManagerState) leaveFlight(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if window, ok := s.windows[id]; ok && window.inFlight > 0 {
		window.inFlight--
	}
}
