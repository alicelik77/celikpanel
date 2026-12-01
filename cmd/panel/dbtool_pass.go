package main

import (
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// The tools card's two requests on the panel's own port (slice B1, 30
// November 2026), both behind requireAuth like any /api/ request (the
// sign-in proof, required since slice S2, the fetch-metadata gate, the origin
// check of csrfProtect, the licence gate) and refused to team members
// (isAdditionalUserRestrictedPath):
//
//   - POST /api/v1/dbtools/<tool>/pass: a one-time pass for the tool's door
//     (dbtool_gate.go). Only a browser's panel session can have one (the door
//     redeems it only with that session's cookie); the tool must be
//     installed now; at most dbToolsPassesPerSession open passes per session
//     and 20 a session in five minutes. The answer is {"url", "expires_in"}
//     with Cache-Control: no-store; the pass is never logged or stored.
//   - GET /api/v1/dbtools/status: whether the door listens and, if not, why;
//     for the administrator also the site holding the port and CelikPanel's
//     firewall for it.
//
// Araç kartının iki isteği: tek kullanımlık geçiş ve kapının durumu.

const (
	errCodeDBToolNotInstalled     = "DBTOOL_NOT_INSTALLED"
	errCodeDBToolsStateUnknown    = "DBTOOLS_STATE_UNKNOWN"
	errCodeDBToolsPortUnavailable = "DBTOOLS_PORT_UNAVAILABLE"
	errCodeDBToolsBrowserOnly     = "DBTOOLS_BROWSER_ONLY"
	errCodeDBToolsTooManyPasses   = "DBTOOLS_TOO_MANY_PASSES"
	errCodeDBToolsHostInvalid     = "DBTOOLS_HOST_INVALID"
	errCodeDBToolRemoving         = "DBTOOL_REMOVING"
)

// dbToolsOffMessage: the panel runs without HTTPS, so there is no door.
const dbToolsOffMessage = "The database tools open only when the panel itself is served over HTTPS, and this panel runs without it. The server's owner sets CELIKPANEL_TLS=1 in /etc/celikpanel/panel.env and restarts the panel (sudo systemctl restart celikpanel-panel); then the tools open."

// handleDBTools routes /api/v1/dbtools/.
func (p *Panel) handleDBTools(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	rest := strings.TrimPrefix(r.URL.Path, dbToolsAPIRoot+"/")
	if rest == "status" {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", "GET")
			writeClientError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		caller := currentCaller(r)
		writeDBToolsJSON(w, http.StatusOK, p.dbToolsStatus(r, caller != nil && caller.hasAccountRole(roleAdmin)))
		return
	}
	tool, action, found := strings.Cut(rest, "/")
	if _, known := dbToolNames[tool]; !found || !known || action != "pass" {
		writeClientError(w, http.StatusNotFound, "not found")
		return
	}
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		writeClientError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	p.mintDBToolPass(w, r, tool)
}

func (p *Panel) mintDBToolPass(w http.ResponseWriter, r *http.Request, tool string) {
	caller := currentCaller(r)
	token := currentSessionToken(r)
	if caller == nil || token == "" || caller.APIToken != nil {
		// An API token has no browser session: the door could never redeem it.
		writeCodedError(w, http.StatusForbidden, errCodeDBToolsBrowserOnly,
			"The database tools open in a browser signed in to the panel. Open the panel in a browser and press Open there.", "")
		return
	}
	host := dbToolsHostName(r.Host)
	if host == "" {
		writeCodedError(w, http.StatusBadRequest, errCodeDBToolsHostInvalid,
			"The panel was opened at an address the database tools cannot use. Open the panel at its host name or IP address and press Open again.", "")
		return
	}
	if view := p.ensureDBToolsDoor(); view.State != dbToolsStateListening {
		code := errCodeDBToolsPortUnavailable
		message := "The database tools' port 1924 is not open on this server, so the tool cannot open now. The card and Problems now say why and what to do."
		reason := view.Cause
		switch view.State {
		case dbToolsStateStarting:
			message, reason = "The panel is still starting, so the database tools cannot open yet. Press Open again in a moment.", dbToolsStateStarting
		case dbToolsStateOff:
			message, reason = dbToolsOffMessage, dbToolsStateOff
		}
		// Reason: why the port is not open (panel, site, other; off without
		// HTTPS; starting), for the card.
		writeDBToolsJSON(w, http.StatusConflict, apiErrorBody{Error: message, Code: code, Reason: reason})
		return
	}
	if p.dbToolRemoving(tool) {
		writeCodedError(w, http.StatusConflict, errCodeDBToolRemoving,
			"This tool is being removed from this server, so it does not open. The server administrator can install it again under Components.", "")
		return
	}
	installed, known := p.dbToolInstalled(r.Context(), tool, true)
	if !known {
		writeCodedError(w, http.StatusServiceUnavailable, errCodeDBToolsStateUnknown,
			"The panel could not check whether the tool is installed, so it did not open. Press Open again in a moment.", "")
		return
	}
	if !installed {
		p.dbTools.endTool(tool, dbToolsReasonNotInstalled)
		writeCodedError(w, http.StatusConflict, errCodeDBToolNotInstalled,
			"This tool is not installed on this server. The server administrator installs it under Components; then press Open again.", "")
		return
	}
	sessionHash := dbToolsHash(token)
	p.sweepDBToolsJars(r.Context(), time.Now(), false)
	passes, _, _ := p.dbTools.limiters()
	if !passes.allow(sessionHash) {
		w.Header().Set("Retry-After", "60")
		writeCodedError(w, http.StatusTooManyRequests, errCodeDBToolsTooManyPasses,
			"Open was pressed too often in a short time. Wait a minute, then press Open again.", "")
		return
	}
	value, err := p.dbTools.mintPass(sessionHash, caller.ID, tool, host, time.Now())
	if err != nil {
		if errors.Is(err, errDBToolsTooManyPasses) {
			w.Header().Set("Retry-After", "60")
			writeCodedError(w, http.StatusTooManyRequests, errCodeDBToolsTooManyPasses,
				"Open was pressed too often in a short time. Wait a minute, then press Open again.", "")
			return
		}
		writeServerError(w, err)
		return
	}
	writeDBToolsJSON(w, http.StatusOK, struct {
		URL       string `json:"url"`
		ExpiresIn int    `json:"expires_in"`
	}{
		URL:       dbToolsOriginOf(host) + dbToolsEnterPath + "?t=" + url.QueryEscape(value),
		ExpiresIn: int(dbToolsPassLife / time.Second),
	})
}
