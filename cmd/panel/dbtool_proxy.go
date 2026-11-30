package main

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"slices"
	"strings"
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
// header; from the tool it drops any cookie a tool tries to set under the
// panel's names or with the __Host- or __Secure- prefixes, which a response
// could otherwise use to overwrite the panel's sign-in or the tools session,
// and any cookie without a name (a browser keeps "=celikpanel_session=x" as a
// nameless cookie and sends it back as "celikpanel_session=x"), and
// Clear-Site-Data, with which a tool could sign the person out of the panel.
// Every X-CelikPanel-* header is removed both ways (security lane A2, S1: the
// page's sign-in proof never reaches a tool, and a tool can never hand the
// page one). B1 adds: towards the tool the client's X-Forwarded-* and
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
	proxy := httputil.NewSingleHostReverseProxy(target)
	director := proxy.Director
	proxy.Director = func(req *http.Request) {
		director(req)
		stripPanelCredentials(req.Header)
		stripClientForwarding(req.Header)
		// The tools' door is HTTPS only; the reverse proxy adds one
		// X-Forwarded-For with the client's address after this.
		req.Header.Set("X-Forwarded-Proto", "https")
	}
	proxy.ModifyResponse = func(resp *http.Response) error {
		filterToolResponseHeader(resp.Header)
		dropPanelNamedHeaders(resp.Trailer)
		return nil
	}
	// The tools' local server does not answer: the door's page says so and
	// who acts. The address of the request (its query) is never logged.
	proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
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
// the panel's sign-in or outlive the tools session: Set-Cookie under the
// panel's names or without a name, Clear-Site-Data, every X-CelikPanel-*
// header and Service-Worker-Allowed.
func filterToolResponseHeader(header http.Header) {
	dropPanelNamedSetCookies(header)
	header.Del("Clear-Site-Data")
	header.Del("Service-Worker-Allowed")
	dropPanelNamedHeaders(header)
}

// dropPanelNamedHeaders removes every X-CelikPanel-* header (security lane
// A2, S1): towards a tool they carry the panel page's own values (the
// sign-in proof, the request identity), and from a tool a header under the
// panel's names (a sign-in proof among them) must never reach the panel's
// page, which keeps a proof from any /api/ answer that carries one.
func dropPanelNamedHeaders(header http.Header) {
	for name := range header {
		if strings.HasPrefix(strings.ToLower(name), "x-celikpanel-") {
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

// stripPanelCredentials removes the panel's own cookies (by exact name, old
// and new), the tools' own cookie, Authorization and every X-CelikPanel-*
// header from a request headed for a tool. Every other cookie, the tools'
// own, passes unchanged.
func stripPanelCredentials(header http.Header) {
	header.Del("Authorization")
	dropPanelNamedHeaders(header)
	values := header.Values("Cookie")
	if len(values) == 0 {
		return
	}
	var kept []string
	for _, value := range values {
		for _, part := range strings.Split(value, ";") {
			part = strings.TrimSpace(part)
			if part == "" {
				continue
			}
			name, _, _ := strings.Cut(part, "=")
			if name = strings.TrimSpace(name); panelCookieNames[name] || name == dbToolsCookieName {
				continue
			}
			kept = append(kept, part)
		}
	}
	header.Del("Cookie")
	if len(kept) > 0 {
		header.Set("Cookie", strings.Join(kept, "; "))
	}
}

// dropPanelNamedSetCookies removes every Set-Cookie of a tool's response
// whose name starts with "celikpanel", "__Host-" or "__Secure-" (compared
// without regard to case): those names belong to the panel (the tools
// session's __Host-celikpanel_dbtool among them). A Set-Cookie whose name is
// empty is removed too, whatever its value: a browser stores
// "=celikpanel_session=x" as a nameless cookie and sends it back as
// "celikpanel_session=x", and the panel cannot remove a nameless cookie.
func dropPanelNamedSetCookies(header http.Header) {
	values := header.Values("Set-Cookie")
	if len(values) == 0 {
		return
	}
	var kept []string
	for _, value := range values {
		name, _, _ := strings.Cut(value, "=")
		name = strings.TrimSpace(name)
		if name == "" || panelReservedCookieName(name) {
			continue
		}
		kept = append(kept, value)
	}
	header.Del("Set-Cookie")
	for _, value := range kept {
		header.Add("Set-Cookie", value)
	}
}

func panelReservedCookieName(name string) bool {
	lower := strings.ToLower(name)
	return strings.HasPrefix(lower, "celikpanel") || strings.HasPrefix(lower, "__host-") || strings.HasPrefix(lower, "__secure-")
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
