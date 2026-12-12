package main

import (
	"net/http"
	"net/url"
)

// securityHeaders sets defensive response headers on every request. HSTS
// is only sent when the panel is served over TLS (tracked by
// secureCookies), since sending it over plain HTTP would be meaningless
// or harmful during local development.
//
// securityHeaders her istekte savunmacı yanıt başlıkları ayarlar. HSTS
// yalnızca panel TLS üzerinden sunulduğunda (secureCookies ile izlenir)
// gönderilir; düz HTTP üzerinde göndermek yerel geliştirmede anlamsız ya
// da zararlı olurdu.
func securityHeaders(secure bool, next http.Handler) http.Handler {
	return securityHeadersWithDoor(secure, nil, next)
}

// securityHeadersWithDoor is securityHeaders with the database tool's door
// (slice S2b, design B.8): form-action and connect-src gain exactly the
// door's origin, this host name on port 1925, only while doorListening says
// the door listens, the same condition the Open route requires
// (dbmanager_target.go). With the door closed (the tool not installed, or a
// Node.js site recorded on 1925, which is then a customer's origin) no page
// of the panel names 1925. doorListening is read once per response and takes
// no lock (Panel.dbmDoorListening); nil never names the door.
func securityHeadersWithDoor(secure bool, doorListening func() bool, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		setPanelSecurityHeaders(w.Header(), secure)
		// Slice B1: the tools card checks from the person's browser that the
		// tools' door answers (dbToolsPingPath), so connect-src gains exactly
		// that one origin: this host name on port 1924, over HTTPS only.
		if secure {
			if host := dbToolsHostName(r.Host); host != "" {
				managerOrigin := ""
				if doorListening != nil && doorListening() {
					managerOrigin = dbmOriginOf(host)
				}
				w.Header().Set("Content-Security-Policy", panelContentSecurityPolicyWith(dbToolsOriginOf(host), managerOrigin))
			}
		}
		next.ServeHTTP(w, r)
	})
}

// panelSecurityHeaderNames are every header setPanelSecurityHeaders sets
// (Strict-Transport-Security only over HTTPS); a test keeps the list equal
// to what is set.
var panelSecurityHeaderNames = []string{
	"X-Content-Type-Options", "X-Frame-Options", "Referrer-Policy", "Content-Security-Policy", "Strict-Transport-Security",
	"Cross-Origin-Opener-Policy",
}

// panelContentSecurityPolicy is the panel's page policy. The SPA is fully
// same-origin: scripts and XHR only from 'self' (and, since slice B1, the
// one credential-less check of the tools' door, toolsOrigin, when given).
// Tailwind and React set inline styles, so style-src needs 'unsafe-inline';
// script-src deliberately does not.
// SPA tümüyle aynı köken: script ve XHR yalnızca 'self'. Tailwind
// ve React satır içi stil koyduğundan style-src 'unsafe-inline'
// gerektirir; script-src bilinçli olarak gerektirmez.
func panelContentSecurityPolicy(toolsOrigin string) string {
	return panelContentSecurityPolicyWith(toolsOrigin, "")
}

// panelContentSecurityPolicyWith is the panel's page policy with, when
// managerOrigin is given (slice S2b, design B.8), the database tool's door:
// the Open form posts there (form-action) and the card's check reaches its
// ping (connect-src). Nothing else of that origin is allowed.
func panelContentSecurityPolicyWith(toolsOrigin, managerOrigin string) string {
	connect := "'self'"
	if toolsOrigin != "" {
		connect += " " + toolsOrigin
	}
	form := "'self'"
	if managerOrigin != "" {
		connect += " " + managerOrigin
		form += " " + managerOrigin
	}
	return "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; " +
		"img-src 'self' data:; connect-src " + connect + "; frame-ancestors 'none'; " +
		"base-uri 'self'; form-action " + form
}

// setPanelSecurityHeaders sets the panel's own security headers.
func setPanelSecurityHeaders(h http.Header, secure bool) {
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("X-Frame-Options", "DENY")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("Content-Security-Policy", panelContentSecurityPolicy(""))
	// Slice B1: the panel's pages keep no window reference with a page of
	// another origin (the database tools' window among them), in either
	// direction.
	h.Set("Cross-Origin-Opener-Policy", "same-origin")
	if secure {
		// The Panel speaks for its own host name only (D-030). With
		// includeSubDomains a browser that had opened the Panel at
		// example.com refused plain HTTP on every name under it for a
		// year, names the Panel does not serve and their owner may run
		// elsewhere. A browser replaces the policy it holds for this
		// host with the one it reads here, so the wider one ends at the
		// owner's next visit after the update.
		// Panel yalnız kendi ana makine adı için konuşur (D-030).
		// includeSubDomains ile, Paneli example.com'da açmış bir
		// tarayıcı onun altındaki her adda bir yıl boyunca düz HTTP'yi
		// reddediyordu; tarayıcı bu ana makine için tuttuğu kuralı
		// burada okuduğuyla değiştirir.
		h.Set("Strict-Transport-Security", "max-age=31536000")
	}
}

// csrfProtect blocks cross-origin state-changing requests. Combined with
// the SameSite=Lax session cookie it gives two independent CSRF defenses.
// Safe methods (GET/HEAD/OPTIONS) pass through; unsafe methods must carry
// an Origin (or Referer) whose host matches this server.
//
// csrfProtect, köken-dışı durum değiştiren istekleri engeller. SameSite=Lax
// oturum çereziyle birlikte iki bağımsız CSRF savunması sağlar. Güvenli
// metotlar (GET/HEAD/OPTIONS) geçer; güvensiz metotlar, host'u bu sunucuyla
// eşleşen bir Origin (ya da Referer) taşımalıdır.
func csrfProtect(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// A DNS-relevant change ends the screens' last-known DNS answers,
		// when it begins and again when it ends (display_checks.go).
		if requestChangesDisplayChecks(r) {
			invalidateDisplayChecks()
			defer invalidateDisplayChecks()
		}
		if requestIsDisplayChange(r) {
			noteDisplayChange()
			defer noteDisplayChange()
		}
		if remoteDNSMachineVerified(r) {
			next.ServeHTTP(w, r)
			return
		}
		switch r.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
			next.ServeHTTP(w, r)
			return
		}
		// alpha.128 (G15): a request with an API token and no session cookie
		// is authenticated by the token or refused (requireAuth); a browser
		// cannot add the header to a cross-site request without a preflight
		// this panel never grants. Every cookie session keeps the origin check.
		if apiTokenRequestWithoutSession(r) {
			next.ServeHTTP(w, r)
			return
		}
		if !sameOrigin(r) {
			writeClientError(w, http.StatusForbidden, "cross-origin request blocked")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// sameOrigin reports whether the request's Origin/Referer host matches the
// server's host. A request with neither header is treated as cross-origin
// and rejected for unsafe methods — a browser cannot be tricked into
// omitting both, so this only affects non-browser clients, which should
// send an explicit Origin.
//
// sameOrigin, isteğin Origin/Referer host'unun sunucunun host'uyla eşleşip
// eşleşmediğini bildirir. İki başlığı da olmayan bir istek köken-dışı
// sayılır ve güvensiz metotlar için reddedilir.
func sameOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		origin = r.Header.Get("Referer")
	}
	if origin == "" {
		return false
	}
	u, err := url.Parse(origin)
	if err != nil {
		return false
	}
	return u.Host == r.Host
}
