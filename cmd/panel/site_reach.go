package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/transport"
)

// The reach table (R4a, 2 Dec 2026; the Agent's cmd/agent/site_reach.go,
// docs/SITE-SANDBOX.md "The reach table"): what a site's account may reach
// on this server itself.
//
//   - The step after each start (the side doors' pattern): a few minutes
//     after the start, only when the server is quiet, never inside an update
//     (tryBackgroundServiceMutation), the Panel sends its records to the
//     Agent, which puts the table in place the first time and brings it up
//     to date every time (the reconcile of each start). An update that fails
//     and returns by itself before the step ran leaves no table behind.
//   - After a change of the records (a site deleted, a program's port given,
//     changed or freed, a PostgreSQL cluster made or moved) markReachChanged
//     asks for the same sync without installing; it runs within a minute
//     when the server is quiet. A program's own port is in the table BEFORE
//     the program starts: the Agent's start paths add it themselves.
//   - Its state is kept in this process only (no settings row): Problems
//     shows it from the step's answer and from an hourly read, with Try
//     again for the administrator.
//
// Erişim tablosu: başlangıçtan birkaç dakika sonra, sunucu sakinken kayıtlar
// Ajan'a gönderilir; durum Şu anki sorunlar'da gösterilir.

const (
	reachJobKind   = "reach_sync"
	reachJobTarget = "reach"
	// reachRetryPath is the administrator's Try again (POST), administrator
	// only through /api/v1/metrics/.
	reachRetryPath = "/api/v1/metrics/reach"
)

var (
	reachFirstWait = 4 * time.Minute
	reachRetry     = 5 * time.Minute
	reachAttempts  = 12
	reachReadEvery = time.Hour
	// reachChangedEvery: how often a change of the records is looked for.
	reachChangedEvery = 30 * time.Second
)

// reachKeeper is the Panel's knowledge of the table, in this process only.
type reachKeeper struct {
	mu    sync.Mutex
	state *transport.ReachState
	// changed: the records changed since the last sync.
	changed bool
	// stepDone: the step after this start ended with an answer.
	stepDone bool
}

var panelReach reachKeeper

// markReachChanged: the records the table is made from changed (a site
// deleted, a program's port given, changed or freed, a database port
// moved). The sync follows within a minute when the server is quiet.
func markReachChanged() {
	panelReach.mu.Lock()
	panelReach.changed = true
	panelReach.mu.Unlock()
}

func (k *reachKeeper) keep(state *transport.ReachState) {
	if state == nil {
		return
	}
	k.mu.Lock()
	defer k.mu.Unlock()
	// Compared as times, not as text (review L-M5: RFC 3339 with a varying
	// number of fraction digits does not sort as text).
	if k.state != nil {
		older, errOld := time.Parse(time.RFC3339Nano, k.state.CheckedAt)
		newer, errNew := time.Parse(time.RFC3339Nano, state.CheckedAt)
		if errOld == nil && errNew == nil && newer.Before(older) {
			return
		}
	}
	copied := *state
	k.state = &copied
}

func (k *reachKeeper) current() *transport.ReachState {
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.state == nil {
		return nil
	}
	copied := *k.state
	return &copied
}

// reachRecords are the Panel's records the table is made from: every site
// with its programs' ports (a Node.js site's, its service apps' with their
// second port, its runtime apps'; a site's recorded app port whatever its
// type), and the local database engines' ports.
func (p *Panel) reachRecords(ctx context.Context) (transport.ReachSyncRequest, error) {
	req := transport.ReachSyncRequest{Sites: []transport.ReachSiteRecord{}, DatabasePorts: []int{}}
	if p == nil || p.db == nil {
		return req, errors.New("no database")
	}
	db := p.db.GetDB()
	rows, err := db.QueryContext(ctx, `SELECT s.id, d.id, d.name, d.subscription_id, COALESCE(s.app_port, 0) FROM sites s JOIN domains d ON d.id = s.domain_id ORDER BY s.id`)
	if err != nil {
		return req, err
	}
	index := map[int]int{}
	for rows.Next() {
		var siteID, appPort int
		var site transport.ReachSiteRecord
		if err := rows.Scan(&siteID, &site.DomainID, &site.Domain, &site.SubscriptionID, &appPort); err != nil {
			rows.Close()
			return req, err
		}
		if appPort > 0 {
			site.Ports = append(site.Ports, appPort)
		}
		index[siteID] = len(req.Sites)
		req.Sites = append(req.Sites, site)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return req, err
	}
	add := func(query string) error {
		rows, err := db.QueryContext(ctx, query)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var siteID, port int
			if err := rows.Scan(&siteID, &port); err != nil {
				return err
			}
			if i, ok := index[siteID]; ok && port > 0 {
				req.Sites[i].Ports = append(req.Sites[i].Ports, port)
			}
		}
		return rows.Err()
	}
	for _, query := range []string{
		`SELECT site_id, port FROM service_app_installs`,
		`SELECT site_id, aux_port FROM service_app_installs WHERE aux_port <> 0`,
		`SELECT site_id, port FROM runtime_apps`,
	} {
		if err := add(query); err != nil {
			return req, err
		}
	}
	ports, err := db.QueryContext(ctx, `SELECT DISTINCT port FROM database_servers WHERE LOWER(COALESCE(host, 'localhost')) IN ('', 'localhost', '127.0.0.1', '::1', '[::1]') ORDER BY port`)
	if err != nil {
		return req, err
	}
	defer ports.Close()
	for ports.Next() {
		var port int
		if err := ports.Scan(&port); err != nil {
			return req, err
		}
		req.DatabasePorts = append(req.DatabasePorts, port)
	}
	return req, ports.Err()
}

// reachHeldPorts are the ports the three allocators skip besides the
// records' (fix round, review A-B2 point 3 and A-S6): every port a listener
// of any account holds on this server now and every port the Agent's reach
// record gives to a site. nil when the Agent cannot answer: the Agent still
// refuses a held port before the program starts, with words. A seam; the
// running panel points it at the Agent (startReachStep).
var reachHeldPorts = func(ctx context.Context) map[int]bool { return nil }

// readReachHeld asks the Agent (read-only).
func (p *Panel) readReachHeld(ctx context.Context) map[int]bool {
	callCtx, cancel := context.WithTimeout(ctx, agentRPCNetworkReadTimeout)
	defer cancel()
	var held transport.ReachHeldPorts
	if err := p.callAgentContext(callCtx, "Agent.ReachHeldPortsV1", &transport.ReachHeldRequest{}, &held); err != nil {
		if !strings.Contains(err.Error(), "can't find method") {
			log.Printf("site reach: the ports in use could not be read: %v", err)
		}
		return nil
	}
	out := map[int]bool{}
	for _, list := range [][]int{held.Listening, held.Recorded} {
		for _, port := range list {
			out[port] = true
		}
	}
	return out
}

// appControlRequest is the Agent's start, stop or restart request for a
// Node.js site's program. A start or restart carries the program's account
// and port from the records (fix round, decision D-1): the Agent puts the
// port's reach entry in place before the program starts, as at the unit's
// write. A record that cannot be read sends the request without them: the
// start goes ahead as before, and the journal says why.
func (p *Panel) appControlRequest(ctx context.Context, siteID int, action string) *transport.AppControlRequest {
	control := &transport.AppControlRequest{SiteID: siteID, Action: action}
	if action == "stop" || p == nil || p.db == nil {
		return control
	}
	var domainID int
	if err := p.db.GetDB().QueryRowContext(ctx, `SELECT domain_id FROM sites WHERE id = ?`, siteID).Scan(&domainID); err != nil {
		log.Printf("site reach: site %d: its program's port could not be read for the start: %v", siteID, err)
		return control
	}
	state, err := p.loadHostingRuntimeState(ctx, domainID)
	if err != nil || !state.AppPort.Valid {
		log.Printf("site reach: site %d: its program's port could not be read for the start: %v", siteID, err)
		return control
	}
	control.RunAsUser, control.Port = hostingAppAccount(state), int(state.AppPort.Int64)
	return control
}

// syncReachThroughAgent sends the records in the step's own job (a seam).
var syncReachThroughAgent = func(p *Panel, ctx context.Context, install bool) (*transport.ReachState, error) {
	req, err := p.reachRecords(ctx)
	if err != nil {
		return nil, err
	}
	req.Install = install
	var response transport.ReachResponse
	err = p.withStandaloneAgentMutation(ctx, reachJobKind, reachJobTarget, "", func(callCtx context.Context, binding agentMutationBinding) error {
		req.ServiceMutationBinding = binding
		if err := p.callAgentContext(callCtx, "Agent.SyncReachV1", &req, &response); err != nil {
			return err
		}
		if response.Error != "" {
			return errors.New(response.Error)
		}
		return nil
	})
	return response.State, err
}

// reachOnce is one attempt while the server is quiet: done when the Agent
// answered (whatever the table's state).
func (p *Panel) reachOnce(ctx context.Context, install bool) bool {
	release, ok := p.tryBackgroundServiceMutation(ctx)
	if !ok {
		return false
	}
	defer release()
	done, _ := p.reachSyncHeld(ctx, install)
	return done
}

// reachSyncHeld runs the sync with the server's mutation lock held; it
// answers whether the Agent answered and the state of THIS sync (review
// L-M5: Try again answers with its own result, not a later read's).
func (p *Panel) reachSyncHeld(ctx context.Context, install bool) (bool, *transport.ReachState) {
	panelReach.mu.Lock()
	panelReach.changed = false
	panelReach.mu.Unlock()
	state, err := syncReachThroughAgent(p, ctx, install)
	if err != nil {
		if strings.Contains(err.Error(), "can't find method") {
			log.Printf("site reach: the Agent does not have the step yet: %v", err)
			return true, nil
		}
		log.Printf("site reach: %v", err)
		markReachChanged()
		return false, nil
	}
	panelReach.keep(state)
	if state != nil && state.State != transport.ReachInPlace {
		log.Printf("site reach: %s %s", state.State, state.LoadError)
	}
	return true, state
}

// startReachStep runs the step once after the start, then follows changes
// of the records and reads the state again every hour, in the background.
func (p *Panel) startReachStep() {
	reachHeldPorts = p.readReachHeld
	go func() {
		time.Sleep(reachFirstWait)
		done := false
		for attempt := 0; attempt < reachAttempts && !done; attempt++ {
			ctx, cancel := context.WithTimeout(context.Background(), agentRPCDeploymentTimeout+2*time.Minute)
			done = p.reachOnce(ctx, true)
			cancel()
			if !done {
				time.Sleep(reachRetry)
			}
		}
		if !done {
			log.Printf("site reach: the step could not run (the server stayed busy or the Agent did not answer); it runs again at the next start")
		}
		panelReach.mu.Lock()
		panelReach.stepDone = done
		panelReach.mu.Unlock()
		lastRead := time.Now()
		for {
			time.Sleep(reachChangedEvery)
			panelReach.mu.Lock()
			changed := panelReach.changed
			panelReach.mu.Unlock()
			if changed {
				ctx, cancel := context.WithTimeout(context.Background(), agentRPCDeploymentTimeout)
				p.reachOnce(ctx, false)
				cancel()
			}
			if time.Since(lastRead) >= reachReadEvery {
				lastRead = time.Now()
				if err := p.readReachOnce(); err != nil {
					log.Printf("site reach: the hourly read did not answer: %v", err)
				}
			}
		}
	}()
}

// readReachOnce reads the state again (nothing is changed).
func (p *Panel) readReachOnce() error {
	ctx, cancel := context.WithTimeout(context.Background(), agentRPCNetworkReadTimeout+30*time.Second)
	defer cancel()
	var response transport.ReachResponse
	if err := p.callAgentContext(ctx, "Agent.ReadReachV1", &transport.ReachReadRequest{}, &response); err != nil {
		if strings.Contains(err.Error(), "can't find method") {
			return nil
		}
		return err
	}
	if response.Error != "" {
		return errors.New(response.Error)
	}
	panelReach.keep(response.State)
	return nil
}

// reachProblems turns the kept state into Problems now (D-024: the reason,
// who acts, the action, how it resumes).
func reachProblems(state *transport.ReachState) []monitoringProblem {
	if state == nil {
		return nil
	}
	retry := monitoringProblemAction{Kind: "retry_reach"}
	problems := []monitoringProblem{}
	add := func(kind, actor, subject, name string, action monitoringProblemAction) {
		problems = append(problems, monitoringProblem{
			Key: kind, Kind: kind, Severity: "warning", Actor: actor, Subject: subject, Name: name,
			ObservedAt: state.CheckedAt, Action: action,
		})
	}
	switch state.State {
	case transport.ReachNotInstalled:
		if state.LoadError != "" {
			add("reach_not_installed", "administrator", state.LoadError, "", retry)
		}
	case transport.ReachMissing:
		add("reach_missing", "server_owner", "", "", retry)
	case transport.ReachNotLoadable:
		add("reach_not_loadable", "server_owner", state.LoadError, state.FilePath, retry)
	case transport.ReachTurnedOff:
		add("reach_turned_off", "server_owner", "", "", monitoringProblemAction{Kind: "open", To: "/monitoring"})
	}
	if state.FileKept {
		add("reach_file_changed", "server_owner", state.FilePath, state.PendingPath, retry)
	}
	if state.OwnerError != "" {
		add("reach_owner_file_broken", "server_owner", state.OwnerFile, state.OwnerError, retry)
	}
	for _, domain := range state.Unresolved {
		problems = append(problems, monitoringProblem{
			Key: "reach_entry_failed:" + domain, Kind: "reach_entry_failed", Severity: "warning", Actor: "administrator",
			Subject: domain, ObservedAt: state.CheckedAt, Action: retry,
		})
	}
	return problems
}

// handleReachRetry is the administrator's Try again of the reach lines: the
// step runs now (it puts the table in place if it is not), in the request,
// and answers the state after it. A second press while one runs waits for
// the server's mutation lock like any change.
func (p *Panel) handleReachRetry(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		writeClientError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Minute)
	defer cancel()
	release, ok := p.tryBackgroundServiceMutation(ctx)
	if !ok {
		writeCodedError(w, http.StatusConflict, errCodeReachBusy, reachBusyMessage, "")
		return
	}
	done, state := p.reachSyncHeld(ctx, true)
	release()
	if !done {
		writeCodedError(w, http.StatusBadGateway, errCodeReachNotRun, reachNotRunMessage, "")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	answer := struct {
		State string `json:"state"`
		Clear bool   `json:"clear"`
	}{}
	if state != nil {
		answer.State = state.State
		answer.Clear = len(reachProblems(state)) == 0
	}
	_ = json.NewEncoder(w).Encode(answer)
}

const (
	errCodeReachBusy   = "REACH_BUSY"
	reachBusyMessage   = "Another change is running on this server. Nothing was changed. Press Try again when it has finished."
	errCodeReachNotRun = "REACH_NOT_RUN"
	reachNotRunMessage = "The agent did not answer, so the reach table was not brought up to date. Nothing else was changed. Press Try again in a minute; if it fails again, the agent's journal says why (sudo journalctl -u celikpanel-agent | grep 'site reach')."
)

// siteReachView is the administrator's read-only line on a site's card: the
// server owner's own entries for this site's account, and those for every
// site, as loaded (from /etc/celikpanel-reach/allow.nft).
type siteReachView struct {
	State      string   `json:"state"`
	OwnerPorts []int    `json:"owner_ports,omitempty"`
	OwnerAny   []string `json:"owner_any,omitempty"`
	OwnerFile  string   `json:"owner_file,omitempty"`
}

// siteReachCard is that line for one domain ("" state: not known yet).
func siteReachCard(domain string) *siteReachView {
	state := panelReach.current()
	if state == nil {
		return nil
	}
	view := &siteReachView{State: state.State, OwnerFile: state.OwnerFile, OwnerAny: state.OwnerAny}
	account := services.SiteUsername(strings.ToLower(strings.TrimSpace(domain)))
	for _, entry := range state.OwnerAllow {
		if entry.Account == account {
			view.OwnerPorts = append(view.OwnerPorts, entry.Ports...)
		}
	}
	sort.Ints(view.OwnerPorts)
	return view
}
