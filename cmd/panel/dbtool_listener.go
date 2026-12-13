package main

import (
	"context"
	"crypto/tls"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/alicelik/celikpanel/internal/panellisten"
)

// The database tools' listener (slice B1, 30 November 2026).
//
// A second http.Server in the panel process, on the panel's listen address
// with port 1924, with the door's own handler (dbToolsHandler; never
// DefaultServeMux, never the panel listener's AddListener, which would serve
// the whole panel there) and the panel's TLS configuration (a certificate the
// panel serves is the tools' too; a changed certificate restarts the panel
// and so both).
//
// It starts only in serving mode, after the startup gate opened (main);
// --check-startup-readiness returns long before and binds nothing. Nothing
// about it can stop the panel, an update or its automatic return: a bind
// failure, an end of serving or a panic is recovered, logged and kept as the
// door's state; the tools card and Problems now say it with one action
// each; "Try again" binds again inside this process and changes nothing on
// the system. The panel never moves anybody's port.
//
// Araçların dinleyicisi panel sürecinin ikinci sunucusudur; yalnız açılış
// kapısı açıldıktan sonra başlar. Bağlanamaması ya da çökmesi paneli,
// güncellemeyi ya da otomatik geri dönüşü asla durdurmaz.

const (
	dbToolsStateStarting  = "starting"
	dbToolsStateListening = "listening"
	dbToolsStateConflict  = "conflict"
	dbToolsStateOff       = "off"

	dbToolsCausePanel = "panel"
	dbToolsCauseSite  = "site"
	dbToolsCauseOther = "other"
	// dbToolsCauseUnchecked: the check for a Node.js site recorded on 1924
	// could not be read (a busy database at the start), so the door did not
	// bind (second fix round, point 3); Try again asks again.
	dbToolsCauseUnchecked = "unchecked"

	// dbToolsRebindEvery bounds the re-binds a pass request makes by itself.
	dbToolsRebindEvery = 10 * time.Second
)

type dbToolsListenerState struct {
	mu      sync.Mutex
	started bool
	off     bool
	binding bool
	// stopping: the panel is stopping (closeDBToolsDoor); a stopping door
	// stays stopped, whatever asks it to bind again.
	stopping bool
	server   *http.Server
	config   *tls.Config
	names    []string
	state    string
	cause    string
	site     string
	since    time.Time
	tried    time.Time
}

// dbToolsListen binds the tools' address; swapped by tests.
var dbToolsListen = func(address string) (net.Listener, error) {
	return net.Listen("tcp", address)
}

// dbToolsServe serves the door on a bound listener; swapped by tests.
var dbToolsServe = func(server *http.Server, listener net.Listener) error {
	return server.ServeTLS(listener, "", "")
}

func (l *dbToolsListenerState) certificateNames() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.names
}

// dbToolsListenerView is the door's state for the card and Problems now.
type dbToolsListenerView struct {
	State string
	Cause string
	Site  string
	Since time.Time
}

func (p *Panel) dbToolsListenerView() dbToolsListenerView {
	l := &p.dbTools.listener
	l.mu.Lock()
	defer l.mu.Unlock()
	switch {
	case l.off:
		return dbToolsListenerView{State: dbToolsStateOff}
	case !l.started:
		return dbToolsListenerView{State: dbToolsStateStarting}
	}
	return dbToolsListenerView{State: l.state, Cause: l.cause, Site: l.site, Since: l.since}
}

// startDBToolsDoor opens the door once, after the startup gate opened.
// Without TLS (development with --insecure-cookies) there is no door: the
// tools cookie needs HTTPS. It never returns an error and never panics.
func (p *Panel) startDBToolsDoor(config *tls.Config, tlsOn bool) {
	defer func() {
		if recovered := recover(); recovered != nil {
			log.Printf("[dbtools] the database tools' door could not start (%v); the panel runs on without it", recovered)
		}
	}()
	l := &p.dbTools.listener
	l.mu.Lock()
	if l.started {
		l.mu.Unlock()
		return
	}
	l.started = true
	if !tlsOn || config == nil {
		l.off = true
		l.mu.Unlock()
		log.Printf("[dbtools] the panel runs without HTTPS, so the database tools' door on port %d is not opened", panellisten.DBToolsPort)
		return
	}
	l.config = config.Clone()
	l.names = dbToolsCertificateNames(l.config)
	l.mu.Unlock()
	p.bindDBToolsDoor()
}

// bindDBToolsDoor binds and serves the door unless it already listens; it
// records why it could not. Safe to call again at any time (Try again, a
// pass request); it changes nothing outside this process.
func (p *Panel) bindDBToolsDoor() (view dbToolsListenerView) {
	defer func() {
		if recovered := recover(); recovered != nil {
			log.Printf("[dbtools] binding the database tools' door failed (%v); the panel runs on without it", recovered)
			view = p.dbToolsListenerView()
		}
	}()
	l := &p.dbTools.listener
	l.mu.Lock()
	if !l.started || l.off || l.stopping || l.binding || l.state == dbToolsStateListening {
		l.mu.Unlock()
		return p.dbToolsListenerView()
	}
	// One bind at a time: a second one would find the port held by the
	// first and record it as another program's.
	l.binding, l.tried = true, time.Now()
	config := l.config
	l.mu.Unlock()
	defer func() {
		l.mu.Lock()
		l.binding = false
		l.mu.Unlock()
	}()

	address, err := panellisten.WithPort(listenAddr(), panellisten.DBToolsPort)
	if err != nil {
		p.recordDBToolsConflict(dbToolsCauseOther, "", err)
		return p.dbToolsListenerView()
	}
	if panelPort() == panellisten.DBToolsPort {
		// The owner chose 1924 for the panel itself before it was reserved.
		p.recordDBToolsConflict(dbToolsCausePanel, "", nil)
		return p.dbToolsListenerView()
	}
	// A Node.js site whose recorded port is 1924 (chosen before the port was
	// reserved) keeps it, whether or not its program listens right now (a
	// server start, the program's own restart or deploy, a crash): the door
	// never takes it, so a hosted site is never stopped by the panel. Asked
	// before every bind (the start, Try again, a pass request), never after
	// one. What cannot be told: a program the panel does not know about that
	// uses 1924 and is stopped at that moment. Only "no such site" lets the
	// bind go on: a check that cannot be read is a conflict of its own
	// (second fix round, point 3), never a bind.
	name, err := p.nodeSiteOnPort(panellisten.DBToolsPort)
	if err != nil {
		p.recordDBToolsConflict(dbToolsCauseUnchecked, "", err)
		return p.dbToolsListenerView()
	}
	if name != "" {
		p.recordDBToolsConflict(dbToolsCauseSite, name, nil)
		return p.dbToolsListenerView()
	}
	listener, err := dbToolsListen(address)
	if err != nil {
		p.recordDBToolsConflict(dbToolsCauseOther, "", err)
		return p.dbToolsListenerView()
	}
	server := newPanelHTTPServer(address, p.dbToolsHandler())
	server.TLSConfig = config
	server.ErrorLog = log.New(io.Discard, "", 0)
	l.mu.Lock()
	if l.stopping {
		// The panel began to stop while this bind ran: the port is let go
		// at once and nothing serves.
		l.mu.Unlock()
		_ = listener.Close()
		return p.dbToolsListenerView()
	}
	l.server, l.state, l.cause, l.site, l.since = server, dbToolsStateListening, "", "", time.Now()
	l.mu.Unlock()
	log.Printf("[dbtools] the database tools' door listens on %s", address)
	go func() {
		defer func() {
			if recovered := recover(); recovered != nil {
				log.Printf("[dbtools] the database tools' door stopped (%v); Try again in Problems now opens it again", recovered)
				p.recordDBToolsEnded(server, errors.New("stopped"))
			}
		}()
		err := dbToolsServe(server, listener)
		if !errors.Is(err, http.ErrServerClosed) {
			log.Printf("[dbtools] the database tools' door stopped serving: %v", err)
		}
		p.recordDBToolsEnded(server, err)
	}()
	return p.dbToolsListenerView()
}

func (p *Panel) recordDBToolsConflict(cause, site string, err error) {
	l := &p.dbTools.listener
	l.mu.Lock()
	if l.state == dbToolsStateListening {
		l.mu.Unlock()
		return
	}
	changed := l.state != dbToolsStateConflict || l.cause != cause || l.site != site
	l.state, l.cause, l.site = dbToolsStateConflict, cause, site
	if changed {
		l.since = time.Now()
	}
	l.mu.Unlock()
	if changed {
		log.Printf("[dbtools] port %d could not be opened for the database tools (cause %s): %v; the panel runs on, Problems now says what to do",
			panellisten.DBToolsPort, cause, err)
	}
}

// recordDBToolsEnded: the door's server ended (closed at the panel's stop,
// or an error); a later Try again binds again.
func (p *Panel) recordDBToolsEnded(server *http.Server, err error) {
	l := &p.dbTools.listener
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.server != server {
		return
	}
	l.server = nil
	if errors.Is(err, http.ErrServerClosed) {
		l.state = ""
		return
	}
	l.state, l.cause, l.site, l.since = dbToolsStateConflict, dbToolsCauseOther, "", time.Now()
}

// closeDBToolsDoor closes the door at the panel's stop. From then on nothing
// binds it again (a pass request or Try again during the stop finds it
// stopping): the next start of the panel opens it.
func (p *Panel) closeDBToolsDoor(ctx context.Context) {
	l := &p.dbTools.listener
	l.mu.Lock()
	l.stopping = true
	server := l.server
	l.mu.Unlock()
	if server != nil {
		if err := server.Shutdown(ctx); err != nil {
			_ = server.Close()
		}
	}
}

// ensureDBToolsDoor is the pass request's own Try again: when the door does
// not listen, it binds again, at most every dbToolsRebindEvery.
func (p *Panel) ensureDBToolsDoor() dbToolsListenerView {
	view := p.dbToolsListenerView()
	if view.State != dbToolsStateConflict && view.State != "" {
		return view
	}
	l := &p.dbTools.listener
	l.mu.Lock()
	recent := time.Since(l.tried) < dbToolsRebindEvery
	l.mu.Unlock()
	if recent {
		return view
	}
	return p.bindDBToolsDoor()
}

// dbToolsDoorCannotUsePort: the door is KNOWN to be unable to use port 1924:
// a recorded conflict of any cause (the panel's own port, a Node.js site,
// another program, the site check unread) or no HTTPS on the panel; before
// the door's start, a Node.js site recorded on 1924 or a site check that
// cannot be read. CelikPanel's firewall lets 1924 in for the tools only
// while this is false (desiredFirewallPorts; second fix round, point 2), so
// whatever holds the port is never opened to the internet through the
// tools' entry.
func (p *Panel) dbToolsDoorCannotUsePort() bool {
	if p == nil {
		return false
	}
	switch p.dbToolsListenerView().State {
	case dbToolsStateConflict, dbToolsStateOff:
		return true
	case dbToolsStateStarting:
		name, err := p.nodeSiteOnPort(panellisten.DBToolsPort)
		return err != nil || name != ""
	}
	return false
}

// nodeSiteOnPort names the Node.js site whose recorded port is port, or ""
// when there is none (no row; a panel without a database, as in tests that
// build the door alone). Any other error is returned: the caller must not
// take the port on a check it could not read.
func (p *Panel) nodeSiteOnPort(port int) (string, error) {
	if p == nil || p.db == nil {
		return "", nil
	}
	var name string
	err := p.db.GetDB().QueryRow(`SELECT d.name FROM sites s JOIN domains d ON d.id = s.domain_id
		WHERE s.project_type = 'node' AND s.app_port = ? ORDER BY d.id LIMIT 1`, port).Scan(&name)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return name, nil
}

// dbToolsProblems are the Problems now lines of the door: port 1924 held by
// the panel itself, by a Node.js site, or by another program, and the
// firewall that does not let it in yet. Shown only while a tool is
// installed (by the stored component scan; when it is not known, shown).
func (p *Panel) dbToolsProblems(observations []serviceObservation, scanKnown bool) []monitoringProblem {
	if scanKnown {
		installed := false
		for _, observation := range observations {
			if _, tool := dbToolNames[observation.ID]; tool && observation.IsInstalled {
				installed = true
			}
		}
		if !installed {
			return nil
		}
	}
	var problems []monitoringProblem
	view := p.dbToolsListenerView()
	since := ""
	if !view.Since.IsZero() {
		since = metricsTime(view.Since)
	}
	// Second fix round, point 2: a port the door cannot use and CelikPanel's
	// firewall still lets in (opened before the conflict, or by an older
	// release) is said on the conflict's own line, with the firewall action
	// (the same sync, which now leaves 1924 out). The panel's own port is
	// let in for the panel itself, so not for that cause.
	firewallOpen := ""
	if view.State == dbToolsStateConflict && view.Cause != dbToolsCausePanel &&
		p.dbToolsFirewallObserved(context.Background()) == dbToolsFirewallApplied {
		firewallOpen = dbToolsFirewallOpenReason
	}
	if view.State == dbToolsStateConflict {
		switch view.Cause {
		case dbToolsCausePanel:
			problems = append(problems, monitoringProblem{
				Key: "dbtools_port_panel", Kind: "dbtools_port_panel", Severity: "warning", Actor: "administrator",
				Value: float64(panellisten.DBToolsPort), Since: since,
				Action: monitoringProblemAction{Kind: "open", To: "/settings?section=panel"},
			})
		case dbToolsCauseSite:
			problems = append(problems, monitoringProblem{
				Key: "dbtools_port_site:" + view.Site, Kind: "dbtools_port_site", Severity: "warning", Actor: "administrator",
				Subject: view.Site, Reason: firewallOpen, Value: float64(panellisten.DBToolsPort), Since: since,
				Action: monitoringProblemAction{Kind: "open", To: "/domains/" + url.PathEscape(view.Site)},
			})
		case dbToolsCauseUnchecked:
			problems = append(problems, monitoringProblem{
				Key: "dbtools_port_unchecked", Kind: "dbtools_port_unchecked", Severity: "warning", Actor: "administrator",
				Reason: firewallOpen, Value: float64(panellisten.DBToolsPort), Since: since,
				Action: monitoringProblemAction{Kind: "retry_dbtools_port"},
			})
		default:
			problems = append(problems, monitoringProblem{
				Key: "dbtools_port_other", Kind: "dbtools_port_other", Severity: "warning", Actor: "server_owner",
				Reason: firewallOpen, Value: float64(panellisten.DBToolsPort), Since: since,
				Action: monitoringProblemAction{Kind: "retry_dbtools_port"},
			})
		}
	}
	// While the door cannot use the port, "1924 is not let in" is no problem:
	// the line is not shown (the conflict's own line says what to do).
	if view.State == dbToolsStateConflict || view.State == dbToolsStateOff {
		return problems
	}
	if shown, _, _ := p.dbTools.firewall.failure(); shown {
		// A read (at most once a minute) that shows 1924 applied ends the
		// line, whoever let it in (second fix round, point 4a).
		p.dbToolsFirewallObserved(context.Background())
	}
	if shown, at, reason := p.dbTools.firewall.failure(); shown {
		// Reason: "failed" (a sync failed), "not_recorded" (the step's row
		// could not be read or written, so it did not open it by itself) or
		// "not_opened" (the panel did not
		// open it by itself: the owner's firewall differs, or it opened it
		// once already); the words follow it.
		problems = append(problems, monitoringProblem{
			Key: "dbtools_firewall", Kind: "dbtools_firewall", Severity: "warning", Actor: "administrator",
			Reason: reason, Value: float64(panellisten.DBToolsPort), Since: metricsTime(at),
			Action: monitoringProblemAction{Kind: "open_dbtools_port"},
		})
	}
	return problems
}

const dbToolsPortActionPath = "/api/v1/metrics/dbtools-port"

// handleDBToolsPortAction is the administrator's action of the door's
// Problems now lines (administrator only through /api/v1/metrics/):
//   - {"action":"listen"}: Try again - bind port 1924 again in this process;
//   - {"action":"firewall"}: Open the port - CelikPanel's firewall sync, the
//     same call an install makes (only when the firewall is on);
//   - {"action":"dbmanager_firewall"}: the database tool's "Let port 1925
//     in" (slice S3, fix round 2, decision 1) - the same sync, the one way
//     besides the turn-on operation that lets 1925 in, always a person's
//     action; audited.
//
// They answer the tools' door's state after the action.
func (p *Panel) handleDBToolsPortAction(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		writeClientError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var request struct {
		Action string `json:"action"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1024)).Decode(&request); err != nil {
		writeClientError(w, http.StatusBadRequest, "invalid request")
		return
	}
	switch request.Action {
	case "listen":
		p.bindDBToolsDoor()
	case "firewall":
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Minute)
		err := dbToolsFirewallSync(p, ctx)
		cancel()
		p.dbTools.firewall.record(err == nil, time.Now())
		if err != nil {
			writeCodedError(w, http.StatusBadGateway, errCodeDBToolsFirewallFailed, dbToolsFirewallFailedMessage, "")
			return
		}
	case "dbmanager_firewall":
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Minute)
		err := dbToolsFirewallSync(p, ctx)
		cancel()
		if err != nil {
			p.audit(r, "dbmanager.firewall.let_in.failed — "+auditReason(err.Error()), "", 0)
			writeCodedError(w, http.StatusBadGateway, errCodeDBManagerFirewallFailed, dbManagerFirewallFailedMessage, "")
			return
		}
		p.audit(r, "dbmanager.firewall.let_in", "", 0)
	default:
		writeClientError(w, http.StatusBadRequest, "unknown action")
		return
	}
	writeDBToolsJSON(w, http.StatusOK, p.dbToolsStatus(r, true))
}

const (
	errCodeDBToolsFirewallFailed = "DBTOOLS_FIREWALL_FAILED"
	dbToolsFirewallFailedMessage = "The firewall did not let port 1924 in. Nothing else was changed. Check the Firewall page, then press Open the port again."
	// The database tool's "Let port 1925 in" (slice S3, fix round 2).
	errCodeDBManagerFirewallFailed = "DBMANAGER_FIREWALL_FAILED"
	dbManagerFirewallFailedMessage = "The firewall did not let port 1925 in. Nothing else was changed. Check the Firewall page, then press Let port 1925 in again."
)

// dbToolsStatusAnswer is the tools card's reading (GET /api/v1/dbtools/status).
type dbToolsStatusAnswer struct {
	Port  int    `json:"port"`
	State string `json:"state"`
	Cause string `json:"cause,omitempty"`
	// Site and Firewall only for the administrator.
	Site     string `json:"site,omitempty"`
	Firewall string `json:"firewall,omitempty"`
	// Opening (every role, slice C1): the door listens, the step after the
	// start that lets 1924 in has not ended, and the last read of
	// CelikPanel's firewall says 1924 is not let in yet: the tools become
	// reachable within minutes by themselves.
	Opening bool `json:"opening,omitempty"`
	// NotLetIn (every role, slice C1): that step ended without letting 1924
	// in (the owner's firewall differs, it was opened once already, its row
	// could not be kept, or the sync failed) and no read since shows it let
	// in: the administrator lets it in from Problems now.
	NotLetIn bool `json:"not_let_in,omitempty"`
}

func (p *Panel) dbToolsStatus(r *http.Request, admin bool) dbToolsStatusAnswer {
	view := p.dbToolsListenerView()
	answer := dbToolsStatusAnswer{Port: panellisten.DBToolsPort, State: view.State, Cause: view.Cause}
	if view.State == "" {
		answer.State = dbToolsStateConflict
		answer.Cause = dbToolsCauseOther
	}
	if admin {
		answer.Site = view.Site
		answer.Firewall = p.dbToolsFirewallView(r.Context())
	}
	if view.State == dbToolsStateListening {
		// At most one read of the firewall a minute (dbToolsFirewallObserved),
		// and only while there is something to say.
		if p.dbTools.firewall.running() {
			answer.Opening = p.dbToolsFirewallObserved(r.Context()) == dbToolsFirewallNotApplied
		} else if shown, _, _ := p.dbTools.firewall.failure(); shown {
			// A read that shows 1924 let in ends the line, whoever let it in.
			p.dbToolsFirewallObserved(r.Context())
			answer.NotLetIn, _, _ = p.dbTools.firewall.failure()
		}
	}
	return answer
}

func writeDBToolsJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
