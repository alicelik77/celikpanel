package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"path"
	"strconv"
	"strings"

	"github.com/alicelik/celikpanel/internal/hostingpath"
	"github.com/alicelik/celikpanel/internal/panellisten"
	"github.com/alicelik/celikpanel/internal/sitesandbox"
	"github.com/alicelik/celikpanel/internal/transport"
)

// Project-type hosting for a domain — roadmap 3A. A site now declares what
// it is (php / static / node / proxy / forwarding); node projects run as
// supervised systemd apps behind the web server.
//
// Bir domain için proje-tipli barındırma — yol haritası 3A. Bir site artık
// ne olduğunu bildirir (php / static / node / proxy / forwarding); node
// projeleri web sunucusunun arkasında gözetimli systemd uygulamaları olarak
// çalışır.

// validProjectTypes is enforced in code (the column has no CHECK on purpose
// so go/python can be added without a table rebuild).
// validProjectTypes kodda zorlanır (kolonda bilerek CHECK yok; go/python
// tablo yeniden inşası olmadan eklenebilsin).
var validProjectTypes = map[string]bool{
	"php": true, "static": true, "node": true, "proxy": true, "forwarding": true,
}

type hostingSettings struct {
	ProjectType    string `json:"project_type"`
	AppPort        int    `json:"app_port,omitempty"`
	StartCommand   string `json:"start_command,omitempty"`
	RuntimeVersion string `json:"runtime_version,omitempty"`
	ForwardTo      string `json:"forward_to,omitempty"`
	ForwardCode    int    `json:"forward_code,omitempty"`
	PHPVersion     string `json:"php_version,omitempty"`
	DocumentRoot   string `json:"document_root,omitempty"`
}

// handleDomainHosting serves GET/PUT /domains/{id}/hosting. Ownership is
// already enforced by the domain dispatcher.
// handleDomainHosting, GET/PUT /domains/{id}/hosting'i sunar. Sahiplik
// domain yönlendiricisinde zaten uygulanmıştır.
func (p *Panel) handleDomainHosting(w http.ResponseWriter, r *http.Request, domainID int) {
	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case http.MethodGet:
		var s hostingSettings
		var appPort, forwardCode *int
		var startCmd, runtimeVer, forwardTo *string
		var domainName string
		err := p.db.GetDB().QueryRowContext(r.Context(), `
			SELECT COALESCE(si.project_type,'php'), si.app_port, si.start_command, si.runtime_version,
			       si.forward_to, si.forward_code, si.php_version, si.document_root, d.name
			FROM sites si JOIN domains d ON d.id = si.domain_id WHERE si.domain_id = ?`, domainID).
			Scan(&s.ProjectType, &appPort, &startCmd, &runtimeVer, &forwardTo, &forwardCode, &s.PHPVersion, &s.DocumentRoot, &domainName)
		if err != nil {
			writeClientError(w, http.StatusNotFound, "site not found")
			return
		}
		// The folder on the server is the administrator's only (review B-S4,
		// D-053); everyone else gets it as the site's logins see it.
		if !callerIsAdministrator(r) {
			s.DocumentRoot = siteFolderAsLoginsSee(domainName, s.DocumentRoot)
		}
		if appPort != nil {
			s.AppPort = *appPort
		}
		if forwardCode != nil {
			s.ForwardCode = *forwardCode
		}
		if startCmd != nil {
			s.StartCommand = *startCmd
		}
		if runtimeVer != nil {
			s.RuntimeVersion = *runtimeVer
		}
		if forwardTo != nil {
			s.ForwardTo = *forwardTo
		}
		json.NewEncoder(w).Encode(s)

	case http.MethodPut:
		p.handleUpdateHosting(w, r, domainID)

	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// siteFolderAsLoginsSee is a folder of a site as the site's FTP, SFTP and SSH
// logins see it (/<domain>/...), never its path on the server; "" for a
// folder outside the site's home.
func siteFolderAsLoginsSee(domain, hostPath string) string {
	home, err := hostingpath.SiteHome(domain)
	if err != nil || hostPath == "" {
		return ""
	}
	clean := path.Clean(hostPath)
	if clean == home {
		return "/" + domain
	}
	if rest, ok := strings.CutPrefix(clean, home+"/"); ok {
		return "/" + domain + "/" + rest
	}
	return ""
}

// applySiteVhost regenerates a domain's nginx vhost from its DB row — the
// one honest source after any change that alters what the vhost must say
// (PHP socket, project type). Born from a live catch (23 Jul): switching PHP
// versions moved the pool and updated the DB, but the vhost on disk kept
// pointing at the deleted old socket — the site answered 502 until a regen.
// Any handler that changes vhost-relevant site fields calls this afterwards.
// applySiteVhost, bir domain'in nginx vhost'unu DB satırından yeniden üretir —
// vhost'un söylemesi gerekeni değiştiren her değişiklikten sonraki tek dürüst
// kaynak (PHP soketi, proje tipi). Canlı bir yakalamadan doğdu (23 Tem): PHP
// sürümü değiştirmek havuzu taşıyıp DB'yi güncelledi ama diskteki vhost
// silinen eski sokete bakmaya devam etti — site regen'e dek 502 verdi.
// Vhost'u ilgilendiren site alanını değiştiren her handler sonrasında bunu
// çağırır.
func (p *Panel) applySiteVhost(ctx context.Context, domainID int) error {
	return p.applyVhostForDomain(ctx, domainID)
}

// allocateAppPort hands out the first unused local app port from 3001 up.
// allocateAppPort, 3001'den başlayarak kullanılmayan ilk yerel uygulama
// portunu verir.
func (p *Panel) allocateAppPort(ctx context.Context) (int, error) {
	rows, err := p.db.GetDB().QueryContext(ctx, `SELECT app_port FROM sites WHERE app_port IS NOT NULL`)
	if err != nil {
		return 0, err
	}
	defer rows.Close()

	used := map[int]bool{}
	for rows.Next() {
		var port int
		if err := rows.Scan(&port); err != nil {
			return 0, err
		}
		used[port] = true
	}
	if err := rows.Err(); err != nil {
		return 0, err
	}
	// R4a fix round (A-B2, A-S6): never a port a program of any account
	// listens on now or the reach record gives to a site.
	held := reachHeldPorts(ctx)
	for port := sitesandbox.NodeAssignMin; port <= sitesandbox.NodeAssignMax; port++ {
		if !used[port] && !held[port] && nodeSitePortChoiceRefusal(port) == "" {
			return port, nil
		}
	}
	// Second boundary review S-5: a refusal with its reason (it was a bare
	// deadline error); Problems now names a site holding ports not its own.
	return 0, errHostingNoFreePort
}

// errCodeAppPortNotAllowed: a Node.js site's port that was named is not one
// a site may use (security release, 20 November 2026).
const errCodeAppPortNotAllowed = "APP_PORT_NOT_ALLOWED"

// nodeSitePortChoiceRefusal: "" when port may be given to a Node.js site:
// inside the range the panel gives Node.js sites and not a port of this
// server's own services or of the panel (sitesandbox.NodePortRefusal, the
// rule the Agent applies again). Another site's port is refused separately.
// The tools' door (1924, slice B1) is refused here and in the hosting save,
// where a port is newly chosen, but not in NodePortRefusal: a site that holds
// it from before keeps being rendered (second fix round, point 1).
func nodeSitePortChoiceRefusal(port int) string {
	if port == panellisten.DBToolsPort {
		return fmt.Sprintf("port %d belongs to %s", port, panellisten.DBToolsPortName)
	}
	// Slice S2b: the database tool's door, by the same rule as 1924.
	if port == panellisten.DBManagerPort {
		return fmt.Sprintf("port %d belongs to %s", port, panellisten.DBManagerPortName)
	}
	if port < sitesandbox.NodeAssignMin || port > sitesandbox.NodeAssignMax {
		return fmt.Sprintf("port %d is outside %d-%d", port, sitesandbox.NodeAssignMin, sitesandbox.NodeAssignMax)
	}
	return sitesandbox.NodePortRefusal(port, panelPort())
}

// writeAppPortRefusal answers 409 APP_PORT_NOT_ALLOWED with one sentence
// whatever uses the port, so the answer names no other site or service.
func writeAppPortRefusal(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusConflict)
	_ = json.NewEncoder(w).Encode(apiErrorBody{
		Error: fmt.Sprintf("This port cannot be the site's application port. A Node.js site gets a free port from %d to %d that no other site or service of this server uses. "+
			"Nothing was changed. Leave the port empty and the panel picks a free one.", sitesandbox.NodeAssignMin, sitesandbox.NodeAssignMax),
		Code: errCodeAppPortNotAllowed,
		Vars: map[string]string{"min": strconv.Itoa(sitesandbox.NodeAssignMin), "max": strconv.Itoa(sitesandbox.NodeAssignMax)},
	})
}

// errCodeAppReachEntry: a Node.js site's program was not started because
// CelikPanel could not give it its port on this server (R4a fourth fix
// round, N-M7). When another account holds the port (the Agent names its
// kind, transport.ReachHolder*), the reason is "held" with the port; the
// words are the panel's texts (err.APP_REACH_ENTRY, err.APP_REACH_ENTRY.held),
// EN and TR: who acts and what to do. Fix round 9 (lab D3): a person who is
// not the administrator reads that the server's administrator must free the
// port (no screen lets a customer choose it), never who holds it; the
// administrator reads the holder's kind the Agent named (reason "held_admin",
// var "holder") and is not sent to himself.
const errCodeAppReachEntry = "APP_REACH_ENTRY"

// writeAppReachRefusal answers 409 APP_REACH_ENTRY. The Agent's English
// sentence stays the message an earlier screen shows.
func writeAppReachRefusal(w http.ResponseWriter, resp transport.AppApplyResponse, admin bool) {
	body := apiErrorBody{Error: firstNonEmpty(resp.Error, resp.Sandbox.Detail), Code: errCodeAppReachEntry}
	// Fix round 9 (the lab's H1, the sweep): the Agent's English (it may name
	// the holder) is the administrator's only; the code is worded for everyone.
	if !admin {
		body.Error = ""
	}
	reachRefusalHeld(&body, *resp.Sandbox, admin)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusConflict)
	_ = json.NewEncoder(w).Encode(body)
}

// reachRefusalHeld sets the reason "held" and the port when another account
// holds the program's port (the Agent names its kind); nothing otherwise.
// For the administrator the reason is "held_admin" with the holder's kind.
func reachRefusalHeld(body *apiErrorBody, sandbox transport.NodeSandboxResult, admin bool) {
	switch sandbox.Holder {
	case transport.ReachHolderRoot, transport.ReachHolderService, transport.ReachHolderSite, transport.ReachHolderAccount:
		if sandbox.Port > 0 {
			body.Reason = "held"
			body.Vars = map[string]string{"port": strconv.Itoa(sandbox.Port)}
			if admin {
				body.Reason, body.Vars["holder"] = "held_admin", sandbox.Holder
			}
		}
	}
}

// errCodeHostingReachEntry: a hosting save that starts the site's Node.js
// program was refused because CelikPanel could not give that program its
// port on this server (R4a, 9 Dec 2026), and the previous configuration was
// restored (errHostingActivation: only then). The words are the panel's
// texts (err.HOSTING_REACH_ENTRY, err.HOSTING_REACH_ENTRY.held), EN and TR:
// what happened, who acts and that the person saves again.
const errCodeHostingReachEntry = "HOSTING_REACH_ENTRY"

// writeHostingReachRefusal answers 409 HOSTING_REACH_ENTRY. The message is
// the sentence this refusal always had; the Agent's detail is only logged.
func writeHostingReachRefusal(w http.ResponseWriter, refused *appReachRefusedError, admin bool) {
	body := apiErrorBody{Error: hostingActivationRefused, Code: errCodeHostingReachEntry}
	reachRefusalHeld(&body, refused.sandbox, admin)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusConflict)
	_ = json.NewEncoder(w).Encode(body)
}

// errCodeAppNoFreePort: no port of the Node.js range is free (R4a fourth
// fix round: the hosting save's 409 gets a code, so the screen says it in
// the reader's language; err.APP_NO_FREE_PORT).
const errCodeAppNoFreePort = "APP_NO_FREE_PORT"

// writeAppNoFreePort answers 409 APP_NO_FREE_PORT.
func writeAppNoFreePort(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusConflict)
	_ = json.NewEncoder(w).Encode(apiErrorBody{
		Error: "Nothing was changed: no free port is left for Node.js sites on this server. The administrator removes unused sites or programs; Problems now names a site whose programs hold ports that are not theirs.",
		Code:  errCodeAppNoFreePort,
	})
}

// handleDomainApp serves the supervised-app surface of a domain:
//
//	GET  /domains/{id}/app/status
//	GET  /domains/{id}/app/logs?lines=N
//	POST /domains/{id}/app/{start|stop|restart}
//
// handleDomainApp, bir domain'in gözetimli-uygulama yüzeyini sunar.
func (p *Panel) handleDomainApp(w http.ResponseWriter, r *http.Request, domainID int) {
	w.Header().Set("Content-Type", "application/json")

	var siteID int
	var projectType string
	err := p.db.GetDB().QueryRowContext(r.Context(),
		`SELECT id, COALESCE(project_type,'php') FROM sites WHERE domain_id = ?`, domainID).
		Scan(&siteID, &projectType)
	if err != nil {
		writeClientError(w, http.StatusNotFound, "site not found")
		return
	}
	if projectType != "node" {
		writeClientError(w, http.StatusConflict, "this domain is not a node project")
		return
	}

	switch {
	case strings.HasSuffix(r.URL.Path, "/status") && r.Method == http.MethodGet:
		var st transport.AppStatusResponse
		if err := p.callAgent("Agent.AppUnitStatus", &transport.AppControlRequest{SiteID: siteID}, &st); err != nil {
			writeServerError(w, err)
			return
		}
		json.NewEncoder(w).Encode(st)

	case strings.HasSuffix(r.URL.Path, "/logs") && r.Method == http.MethodGet:
		lines := 100
		if l := r.URL.Query().Get("lines"); l != "" {
			json.Unmarshal([]byte(l), &lines) //nolint — best-effort int parse
		}
		var logs transport.AppLogsResponse
		if err := p.callAgent("Agent.AppUnitLogs", &transport.AppLogsRequest{SiteID: siteID, Lines: lines}, &logs); err != nil {
			writeServerError(w, err)
			return
		}
		if logs.Lines == nil {
			logs.Lines = []string{}
		}
		json.NewEncoder(w).Encode(logs)

	case r.Method == http.MethodPost:
		action := r.URL.Path[strings.LastIndexByte(r.URL.Path, '/')+1:]
		// D-043: an application a security emergency stopped is not started.
		if p.refuseAppStartUnderEmergency(w, r, domainID, action) {
			return
		}
		var resp transport.AppApplyResponse
		// alpha.149 (lab O2): a start of a program that does not run writes it
		// into its site's limits first (the Agent never moves a running one).
		control := p.appControlRequest(r.Context(), siteID, action)
		if action != "stop" {
			control.Slice = p.siteSliceForDomain(r.Context(), domainID)
		}
		if err := p.callAgent("Agent.ControlAppUnit", control, &resp); err != nil {
			writeServerError(w, err)
			return
		}
		if resp.Sandbox != nil && resp.Sandbox.Reason == "reach_entry" {
			writeAppReachRefusal(w, resp, callerIsAdministrator(r))
			return
		}
		if resp.Error != "" {
			writeClientError(w, http.StatusConflict, resp.Error)
			return
		}
		json.NewEncoder(w).Encode(map[string]bool{"success": true})

	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}
