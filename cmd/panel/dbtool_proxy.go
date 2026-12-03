package main

import (
	"errors"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"slices"
	"strings"
	"time"
)

// Reverse proxy for the database web tools (phpMyAdmin, phpPgAdmin). The
// agent serves them on loopback only (127.0.0.1:8306). Since slice B1 (30
// November 2026) the only way in for a browser is the tools' own door on
// port 1924 (dbtool_gate.go), which admits each request with the panel's
// sign-in, licence, suspension and role before this proxy runs; the panel's
// own port only redirects /dbtool/ to the Databases page
// (dbToolPanelOriginRedirect). Any role but a team member may pass (B1 role
// split, Jul 17): the real authorization layer inside is the tools' own
// login - a tenant holds credentials only for their own database users,
// which the panel creates tenant-scoped.
//
// The panel's own credentials never reach a tool (security lane A1, 24
// November 2026): towards the tool the proxy removes the panel's sign-in
// cookies under every name they have had (the "Log in as" cookie holds the
// administrator's own session), the tools' own cookie and the Authorization
// header; from the tool it removes Clear-Site-Data, with which a tool could
// sign the person out of the panel, and (before B1) dropped every cookie a
// tool tried to set under the panel's names, with the __Host- or __Secure-
// prefixes or without a name.
// Every X-CelikPanel-* header is removed both ways (security lane A2, S1: the
// page's sign-in proof never reaches a tool, and a tool can never hand the
// page one). Since B1's fix round (point 2) no cookie crosses the door at all:
// the browser's Cookie header is dropped whole, every Set-Cookie of a tool is
// taken into the panel's jar of that panel session and tool (dbtool_jar.go;
// whatever prefix its name carries, only a panel name is never kept:
// panelReservedCookieName), and the tool receives only the jar's cookies.
// B1 adds: towards the tool the client's X-Forwarded-* and
// Forwarded are removed, X-Forwarded-Proto is https (phpMyAdmin's HTTPS
// detection reads it) and the proxy sets one X-Forwarded-For with the real
// address; from the tool Service-Worker-Allowed is removed. Informational
// (1xx) responses, which the reverse proxy relays without ModifyResponse, are
// filtered the same way.
//
// Veritabanı web araçları için ters vekil. B1'den beri tarayıcı için tek yol
// 1924 numaralı porttaki araç kapısıdır; panelin kendi portu /dbtool/
// isteğini Veritabanları sayfasına yönlendirir. Panelin kimlik bilgileri
// araca hiç ulaşmaz.

func newDBToolProxy(target *url.URL) http.Handler {
	return newDBToolProxyWithJars(target, nil)
}

// newDBToolProxyWithJars is the door's proxy: a request that carries its jar
// key (withDBToolsJar) gets the jar's cookies, and its answer's cookies go
// into that jar. Without a jar no cookie crosses either way.
func newDBToolProxyWithJars(target *url.URL, jars *dbToolsJars) http.Handler {
	proxy := httputil.NewSingleHostReverseProxy(target)
	// The tools' key on every request inward (slice C2,
	// dbtool_upstream_key.go).
	// First fix round, point 3: only to the server's own nginx (a root
	// listener on the tools' address); second fix round, point 2: checked
	// immediately before every new connection.
	proxy.Transport = &dbToolsKeyTransport{base: dbToolsTransportFor(target), key: dbToolsKeyMemory}
	// The documents whose first part the door reads at the same time, in all
	// and per client address (dbtool_activity.go, fix round 1 after the first
	// review, point 2; second fix round, point 2).
	rewrites := &dbToolsRewrites{}
	director := proxy.Director
	proxy.Director = func(req *http.Request) {
		director(req)
		stripPanelCredentials(req.Header)
		stripClientForwarding(req.Header)
		if key, ok := dbToolsJarOf(req); ok && jars != nil {
			if cookies := jars.header(key, req.URL.Path, time.Now()); cookies != "" {
				req.Header.Set("Cookie", cookies)
			}
		}
		// The tools' door is HTTPS only; the reverse proxy adds one
		// X-Forwarded-For with the client's address after this.
		req.Header.Set("X-Forwarded-Proto", "https")
		// A document the door may add its activity tag to is asked for
		// unencoded (slice C1, dbtool_activity.go).
		dbToolsAskUnencoded(req)
	}
	proxy.ModifyResponse = func(resp *http.Response) error {
		cookies := filterToolResponseHeader(resp.Header)
		filterToolResponseHeader(resp.Trailer)
		if key, ok := dbToolsJarOf(resp.Request); ok && jars != nil {
			jars.store(key, cookies, resp.Request.URL.Path, time.Now())
		}
		// A body the tools' server refused as too large, for a document: the
		// door's own page (slice C1, dbtool_upload.go).
		if err := dbToolsRefuseTooLarge(resp); err != nil {
			return err
		}
		// The door's activity script in a tool's document (slice C1); every
		// other answer passes byte for byte.
		return dbToolsInjectActivityTag(resp, rewrites)
	}
	// The tools' local server does not answer: the door's page says so and
	// who acts. The address of the request (its query) is never logged.
	proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		switch {
		case errors.Is(err, errDBToolsKeyRefused):
			// Slice C2: the tools' server and the panel do not agree on
			// its key yet; never which key, nor whether the panel has one.
			writeDBToolsPage(w, r, http.StatusServiceUnavailable, dbToolsReasonKeyRefused)
			return
		case errors.Is(err, errDBToolsForeignListener):
			// First fix round, point 3: nothing was forwarded.
			log.Printf("[dbtools] %v; nothing was forwarded", err)
			writeDBToolsPage(w, r, http.StatusBadGateway, dbToolsReasonForeignListener)
			return
		case errors.Is(err, errDBToolsListenerUnknown):
			log.Printf("[dbtools] %v; nothing was forwarded", err)
			writeDBToolsPage(w, r, http.StatusBadGateway, dbToolsReasonListenerUnknown)
			return
		case errors.Is(err, errDBToolsToolTooLarge):
			writeDBToolsPage(w, r, http.StatusRequestEntityTooLarge, dbToolsReasonTooLarge)
			return
		case dbToolsUploadStopped(r):
			// The browser's upload stopped before it was whole: not the
			// tools' server's doing (dbtool_upload.go).
			writeDBToolsPage(w, r, http.StatusBadRequest, dbToolsReasonUploadStopped)
			return
		}
		log.Printf("[dbtools] the database tools' local web server did not answer: %v", err)
		writeDBToolsPage(w, r, http.StatusBadGateway, dbToolsReasonToolDown)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		proxy.ServeHTTP(&dbToolResponseWriter{ResponseWriter: w, policy: dbToolsPolicyHeadersOf(w.Header())}, r)
	})
}

// dbToolsPolicyHeadersOf copies the door's policy headers (set before the
// proxy runs: setDBToolsToolHeaders) from a response's header.
func dbToolsPolicyHeadersOf(header http.Header) http.Header {
	kept := http.Header{}
	for _, name := range append([]string{"Content-Security-Policy"}, dbToolsReplacedHeaderNames...) {
		if values := header.Values(name); len(values) > 0 {
			kept[http.CanonicalHeaderKey(name)] = append([]string(nil), values...)
		}
	}
	return kept
}

// stripClientForwarding removes what a client says about where it is
// forwarded from: only the door says it.
func stripClientForwarding(header http.Header) {
	header.Del("Forwarded")
	for name := range header {
		if strings.HasPrefix(strings.ToLower(name), "x-forwarded-") {
			delete(header, name)
		}
	}
}

// filterToolResponseHeader removes from a tool's response what could touch
// the panel's sign-in, a tool sign-in or outlive the tools session: every
// Set-Cookie (returned, for the jar), Clear-Site-Data, every X-CelikPanel-*
// header and Service-Worker-Allowed.
func filterToolResponseHeader(header http.Header) []*http.Cookie {
	if header == nil {
		return nil
	}
	cookies := takeToolSetCookies(header)
	header.Del("Clear-Site-Data")
	header.Del("Service-Worker-Allowed")
	dropPanelNamedHeaders(header)
	return cookies
}

// dropPanelNamedHeaders removes every X-CelikPanel-* header (security lane
// A2, S1): towards a tool they carry the panel page's own values (the
// sign-in proof, the request identity), and from a tool a header under the
// panel's names (a sign-in proof among them) must never reach the panel's
// page, which keeps a proof from any /api/ answer that carries one.
// Slice C2: "_" is read as "-" (X_CelikPanel_Tools goes too): nginx may read
// an underscored name as the same variable when its owner allows underscores
// in headers, and the tools' key header is the panel's own.
func dropPanelNamedHeaders(header http.Header) {
	for name := range header {
		if strings.HasPrefix(strings.ReplaceAll(strings.ToLower(name), "_", "-"), "x-celikpanel-") {
			delete(header, name)
		}
	}
}

// dbToolResponseWriter filters the headers of informational (1xx) responses:
// httputil.ReverseProxy relays those from its Got1xxResponse trace straight
// to the client, without ModifyResponse. At the final response it puts the
// door's policy back (policy, read before the proxy ran): the headers of
// dbToolsReplacedHeaderNames get the door's values whatever the tool sent;
// the door's Content-Security-Policy is added beside the tool's own (a
// browser enforces both). After a 1xx the reverse proxy clears every header
// already set, so the policy is put back from what was read before (second
// look at PR #368, B). Unwrap keeps flushing and protocol upgrades
// (http.ResponseController) working through it.
type dbToolResponseWriter struct {
	http.ResponseWriter
	policy http.Header
	final  bool
}

func (w *dbToolResponseWriter) WriteHeader(code int) {
	if code >= 100 && code < 200 {
		filterToolResponseHeader(w.Header())
	} else if !w.final {
		w.final = true
		header := w.Header()
		for _, name := range dbToolsReplacedHeaderNames {
			header.Del(name)
			for _, value := range w.policy.Values(name) {
				header.Add(name, value)
			}
		}
		// The tool's own policy lines first, then the door's (once).
		door := w.policy.Values("Content-Security-Policy")
		var own []string
		for _, sent := range header.Values("Content-Security-Policy") {
			if !slices.Contains(door, sent) {
				own = append(own, sent)
			}
		}
		header.Del("Content-Security-Policy")
		for _, value := range append(own, door...) {
			header.Add("Content-Security-Policy", value)
		}
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *dbToolResponseWriter) Write(body []byte) (int, error) {
	if !w.final {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(body)
}

func (w *dbToolResponseWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

// stripPanelCredentials removes Authorization, every X-CelikPanel-* header
// and the whole Cookie header from a request headed for a tool: the panel's
// cookies, the tools' cookie and every cookie a browser sends under a tool's
// name (one a website on the panel's host name may have planted) never
// reach a tool. The tool's own cookies come from the panel's jar.
func stripPanelCredentials(header http.Header) {
	header.Del("Authorization")
	dropPanelNamedHeaders(header)
	header.Del("Cookie")
}

// takeToolSetCookies removes every Set-Cookie of a tool's response and
// returns the cookies it carried (a nameless or malformed one is dropped):
// none reaches the browser; the door keeps a tool's own in its jar. The
// obsolete Set-Cookie2 (RFC 2965) is removed the same way and not kept
// (second fix round, point 5d).
func takeToolSetCookies(header http.Header) []*http.Cookie {
	values := header.Values("Set-Cookie")
	header.Del("Set-Cookie")
	header.Del("Set-Cookie2")
	if len(values) == 0 {
		return nil
	}
	return (&http.Response{Header: http.Header{"Set-Cookie": values}}).Cookies()
}

// panelReservedCookieName: a name of the panel's own cookies - one that
// begins with "celikpanel", also behind a "__Host-" or "__Secure-" prefix,
// without regard to case; the jar never keeps one. The refusal is kept
// although a jar's cookie goes back only to the same tool, because neither
// tool sets such a name (phpMyAdmin 5.2.1 and 5.2.2, phpPgAdmin 7.14.7), so
// it costs no tool anything and the jar never holds a value under the name
// of the panel's own sign-in.
//
// Any other name is kept whatever prefix it carries (fix round 3, 1
// December 2026): the "__Host-"/"__Secure-" refusal dates from when a tool's
// cookies still reached the browser; since fix round 1 they stay in the jar
// and reach only the tool, so the prefix protects nothing there, and Debian
// 13's phpMyAdmin 5.2.2 names its cookies "__Secure-phpMyAdmin_https",
// "__Secure-pma_lang_https", ... over HTTPS (Config::getCookieName):
// refusing them dropped its session and nobody could sign in (lab label 182,
// 30 November 2026).
func panelReservedCookieName(name string) bool {
	lower := strings.ToLower(name)
	if rest, found := strings.CutPrefix(lower, "__host-"); found {
		lower = rest
	} else if rest, found := strings.CutPrefix(lower, "__secure-"); found {
		lower = rest
	}
	return strings.HasPrefix(lower, "celikpanel")
}

// dbToolPanelOriginRedirect answers /dbtool and /dbtool/… on the panel's own
// port before any authentication: a redirect to the panel's Databases page,
// as /webmail/ is (slice B1). It reads no cookie and proxies nothing; tool
// content is never served on the panel's origin. A tab of an earlier release
// that still points at /dbtool/ lands on the page with the tools' Open
// buttons.
func dbToolPanelOriginRedirect(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/dbtool" && !strings.HasPrefix(r.URL.Path, "/dbtool/") {
			next.ServeHTTP(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Location", "/databases")
		w.WriteHeader(http.StatusSeeOther)
	})
}
