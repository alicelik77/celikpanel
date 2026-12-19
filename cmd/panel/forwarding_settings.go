package main

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/alicelik/celikpanel/internal/services"
)

// A forwarding site's target and kind are checked in one place for both ways
// a domain becomes one (19 December 2026): the hosting page's change to
// Forwarding and Add domain's third choice. The same function answers both,
// so creation is no way around a rule the hosting page has. The hosting page
// asks no right or plan item for Forwarding (only Proxy has one,
// rightSiteProxy); creation asks none either. A right for Forwarding, if one
// is ever added, belongs in this function's callers' shared path.
//
// Yönlendirme sitesinin hedefi ve türü tek yerde denetlenir: barındırma
// sayfası da Alan adı ekle de aynı işlevi çağırır.

// errCodeForwardTargetInvalid: the forwarding target is not one the site can
// forward to. Reason "scheme": it does not start with http:// or https://;
// "address": it is not a whole web address the web server file can hold
// (services.NormalizeForwardTarget, the check the Agent applies at every
// render); "apache": the site's web server is Apache and the address holds ?
// or % (services.ApacheRefusal). The screens' words are err.FORWARD_TARGET_INVALID.*.
const errCodeForwardTargetInvalid = "FORWARD_TARGET_INVALID"

// forwardingSettings is a checked forwarding target (as stored: the text the
// person wrote without surrounding space) and kind (301 or 302).
type forwardingSettings struct {
	To   string
	Code int
}

// checkForwardingSettings checks a forwarding target and kind for a site on
// webServer ("" or "nginx" for Nginx). It answers the settings to store, or
// the reason of the refusal (errCodeForwardTargetInvalid). A kind other than
// 302 is 301, as the hosting page always did.
func checkForwardingSettings(forwardTo string, code int, webServer string) (forwardingSettings, string) {
	if !strings.HasPrefix(forwardTo, "http://") && !strings.HasPrefix(forwardTo, "https://") {
		return forwardingSettings{}, "scheme"
	}
	to := strings.TrimSpace(forwardTo)
	normalized, err := services.NormalizeForwardTarget(to)
	if err != nil {
		return forwardingSettings{}, "address"
	}
	if webServer == "apache" {
		if services.ApacheRefusal(services.VhostData{ProjectType: "forwarding", ForwardTo: normalized}) != nil {
			return forwardingSettings{}, "apache"
		}
	}
	if code != 301 && code != 302 {
		code = 301
	}
	return forwardingSettings{To: to, Code: code}, ""
}

// writeForwardTargetRefusal answers 400 FORWARD_TARGET_INVALID with the
// reason. Nothing was changed or created in either caller.
func writeForwardTargetRefusal(w http.ResponseWriter, reason string) {
	message := "The target address must start with http:// or https://. Nothing was changed. Write the whole address, for example https://example.com."
	switch reason {
	case "address":
		message = "The target address is not a whole web address the site can forward to: it has no spaces, quotes or the characters ; { } $ \\ `, no user name and no # part. Nothing was changed. Correct the address and try again."
	case "apache":
		message = "This site's web server (Apache) forwards only to an address without ? or %. Nothing was changed. Use an address without a query string or percent-encoding."
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)
	_ = json.NewEncoder(w).Encode(apiErrorBody{Error: message, Code: errCodeForwardTargetInvalid, Reason: reason})
}

// siteWebServerOf is the web server a domain's site is recorded on; "" when
// it cannot be read (the Agent's render still refuses what Apache cannot
// write).
func (p *Panel) siteWebServerOf(ctx context.Context, domainID int) string {
	var webServer string
	_ = p.db.GetDB().QueryRowContext(ctx, `SELECT COALESCE(web_server, '') FROM sites WHERE domain_id = ?`, domainID).Scan(&webServer)
	return webServer
}
