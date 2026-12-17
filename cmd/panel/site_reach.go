package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/sitesandbox"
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
//     shows it from the step's answer and from a read every few minutes,
//     with Try again (and, on an "off" line, Turn on again) for the
//     administrator.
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
	// reachReadEvery: the read-only state read (Agent.ReadReachV1: nft
	// lists, nothing changed), often enough that a line about the owner's
	// change or a refused connection comes and goes by itself.
	reachReadEvery = 5 * time.Minute
	// reachChangedEvery: how often a change of the records is looked for.
	reachChangedEvery = 30 * time.Second
)

// reachKeeper is the Panel's knowledge of the table, in this process only.
type reachKeeper struct {
	mu    sync.Mutex
	state *transport.ReachState
	// changed: the records changed since the last sync.
	changed bool
	// stepEnded: the step after this start ended, with an answer or by
	// giving up (fix round 8: from then on a table that is not in place is a
	// line; before, in the first minutes after a start, it is none).
	stepEnded bool
	// gaveUp: the step after this start ended without an answer (the server
	// stayed busy or the Agent did not answer); a later answer clears it
	// (review L-M11, A's minor: a step that never ran is a line).
	gaveUp bool
	// noStep (fix round 9, re-check M2a): the step ended on an Agent that does
	// not have it ("can't find method"); said as reach_not_run until an Agent
	// that has the step answers (any kept answer clears it).
	noStep bool
	// loadError (fix round 8): the error of the last attempt that could not
	// put the table in place. A read, or a sync that installs nothing,
	// answers "not installed" without an error because it loaded nothing; it
	// must not erase what the attempt found. Kept in this process only: after
	// a restart the step runs again and answers for itself.
	loadError string
}

// reachStep is where the step after this start is, as Problems now needs it
// (fix round 8).
type reachStep int

const (
	// reachStepRunning: not ended yet (the first minutes after a start).
	reachStepRunning reachStep = iota
	// reachStepEnded: ended with an answer (or a later Try again answered).
	reachStepEnded
	// reachStepGaveUp: ended without an answer.
	reachStepGaveUp
)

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
	k.noStep = false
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
	// Fix round 8: the last attempt's error stays said while the table is
	// still not installed, until a load succeeds or the state is another.
	switch {
	case copied.State != transport.ReachNotInstalled:
		k.loadError = ""
	case copied.LoadError != "":
		k.loadError = copied.LoadError
	default:
		copied.LoadError = k.loadError
	}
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
// type), and the local database engines' ports. A domain kept with DNS only
// and a domain whose deletion has begun are sent too, marked as having no
// account (17 December 2026, a DNS-only domain named outside the table on a
// real machine): the Agent keeps any account it finds for them and names
// only the missing account of any other site.
func (p *Panel) reachRecords(ctx context.Context) (transport.ReachSyncRequest, error) {
	req := transport.ReachSyncRequest{Sites: []transport.ReachSiteRecord{}, DatabasePorts: []int{}}
	if p == nil || p.db == nil {
		return req, errors.New("no database")
	}
	db := p.db.GetDB()
	rows, err := db.QueryContext(ctx, `SELECT s.id, d.id, d.name, d.subscription_id, COALESCE(s.app_port, 0),
		COALESCE(s.project_type, 'php') = 'dnsonly' OR EXISTS (SELECT 1 FROM domain_deletion_operations op WHERE op.domain_id = d.id)
		FROM sites s JOIN domains d ON d.id = s.domain_id ORDER BY s.id`)
	if err != nil {
		return req, err
	}
	index := map[int]int{}
	for rows.Next() {
		var siteID, appPort int
		var site transport.ReachSiteRecord
		if err := rows.Scan(&siteID, &site.DomainID, &site.Domain, &site.SubscriptionID, &appPort, &site.NoAccountExpected); err != nil {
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
// write. A record that cannot be read sends the request without them and
// the journal says why; the Agent then takes account and port from the unit
// it wrote for the program (third fix round, N-S6).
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
// turnOn is the administrator's "Turn on again" (review L-S2's decision).
var syncReachThroughAgent = func(p *Panel, ctx context.Context, install, turnOn bool) (*transport.ReachState, error) {
	req, err := p.reachRecords(ctx)
	if err != nil {
		return nil, err
	}
	req.Install, req.TurnOn = install, turnOn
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
	done, _ := p.reachSyncHeld(ctx, install, false)
	return done
}

// reachSyncHeld runs the sync with the server's mutation lock held; it
// answers whether the Agent answered and the state of THIS sync (review
// L-M5: Try again answers with its own result, not a later read's).
func (p *Panel) reachSyncHeld(ctx context.Context, install, turnOn bool) (bool, *transport.ReachState) {
	panelReach.mu.Lock()
	panelReach.changed = false
	panelReach.mu.Unlock()
	state, err := syncReachThroughAgent(p, ctx, install, turnOn)
	if err != nil {
		if strings.Contains(err.Error(), "can't find method") {
			log.Printf("site reach: the Agent does not have the step yet: %v", err)
			// Fix round 9 (re-check M2a): not silence for ever.
			panelReach.mu.Lock()
			panelReach.noStep = true
			panelReach.mu.Unlock()
			return true, nil
		}
		log.Printf("site reach: %v", err)
		markReachChanged()
		return false, nil
	}
	panelReach.mu.Lock()
	panelReach.gaveUp = false
	panelReach.mu.Unlock()
	panelReach.keep(state)
	if state != nil && state.State != transport.ReachInPlace {
		log.Printf("site reach: %s %s", state.State, state.LoadError)
	}
	return true, state
}

// startReachStep runs the step once after the start, then follows changes
// of the records and reads the state again every few minutes (read-only),
// in the background. The allocators' seam (reachHeldPorts) is set in main
// before the panel serves (review: an assignment here raced the handlers).
func (p *Panel) startReachStep() {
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
		panelReach.stepEnded = true
		panelReach.gaveUp = !done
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
					log.Printf("site reach: the state read did not answer: %v", err)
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
	keepReachRead(response.State)
	return nil
}

// keepReachRead keeps a read's answer. When CelikPanel's file is not what
// renders now (a kernel setting it depends on or the resolvers changed:
// second boundary review S-1, M-6) the sync is asked for; it follows within
// a minute when the server is quiet. The read itself changed nothing.
func keepReachRead(state *transport.ReachState) {
	panelReach.keep(state)
	if state != nil && state.RenderStale {
		markReachChanged()
	}
}

// reachSite is a site's domain as Problems names it, by its account.
type reachSite struct {
	Domain   string
	DomainID int
}

// reachSitesByAccount reads every site's account name (the Agent's state
// names accounts; the administrator reads domains). nil when the records
// cannot be read: the lines then name the account.
func (p *Panel) reachSitesByAccount(ctx context.Context) map[string]reachSite {
	if p == nil || p.db == nil {
		return nil
	}
	rows, err := p.db.GetDB().QueryContext(ctx, `SELECT d.id, d.name FROM sites s JOIN domains d ON d.id = s.domain_id`)
	if err != nil {
		log.Printf("site reach: the sites could not be read for Problems: %v", err)
		return nil
	}
	defer rows.Close()
	out := map[string]reachSite{}
	for rows.Next() {
		var site reachSite
		if err := rows.Scan(&site.DomainID, &site.Domain); err != nil {
			return nil
		}
		out[services.SiteUsername(strings.ToLower(strings.TrimSpace(site.Domain)))] = site
	}
	return out
}

// reachProblemsNow is the table's lines for Problems now.
func (p *Panel) reachProblemsNow(ctx context.Context) []monitoringProblem {
	state := panelReach.current()
	panelReach.mu.Lock()
	step := reachStepRunning
	switch {
	case panelReach.gaveUp, panelReach.stepEnded && panelReach.noStep:
		step = reachStepGaveUp
	case panelReach.stepEnded:
		step = reachStepEnded
	}
	panelReach.mu.Unlock()
	var sites map[string]reachSite
	if state != nil && (state.LastRefused != nil || len(state.Refused) > 0 || len(state.Seen) > 0 || len(state.Wide) > 0 || len(state.Unproven) > 0) {
		sites = p.reachSitesByAccount(ctx)
	}
	return append(reachProblems(state, step, sites), reachWebAccountProblems(p.reachWebAccountSites(ctx))...)
}

// reachWebAccountSites are the Node.js sites whose program still runs as the
// shared web server account (made before alpha.107 and not moved: their
// app_run_as is not "site", hostingAppAccount). nil when they cannot be read.
func (p *Panel) reachWebAccountSites(ctx context.Context) []reachSite {
	if p == nil || p.db == nil {
		return nil
	}
	rows, err := p.db.GetDB().QueryContext(ctx, `SELECT d.id, d.name FROM sites s JOIN domains d ON d.id = s.domain_id
		WHERE s.project_type = 'node' AND COALESCE(s.app_run_as, '') <> 'site' ORDER BY d.name`)
	if err != nil {
		log.Printf("site reach: the Node.js sites could not be read for Problems: %v", err)
		return nil
	}
	defer rows.Close()
	out := []reachSite{}
	for rows.Next() {
		var site reachSite
		if err := rows.Scan(&site.DomainID, &site.Domain); err != nil {
			return nil
		}
		out = append(out, site)
	}
	return out
}

// reachWebAccountProblems (second boundary review S-4): one line per site
// whose Node.js program runs as the shared web server account. The reach
// table and the port guard judge sites' own accounts, so such a program is
// limited by neither. The site's page has the move to its own account (the
// program's section, "run as the site's own account"); the line leaves when
// it runs so, or when the program is removed and added again (a new program
// runs as the site's own account).
func reachWebAccountProblems(sites []reachSite) []monitoringProblem {
	out := []monitoringProblem{}
	for _, site := range sites {
		out = append(out, monitoringProblem{
			Key: "reach_web_account:" + site.Domain, Kind: "reach_web_account", Severity: "warning", Actor: "administrator",
			Subject: site.Domain, DomainID: site.DomainID, Name: "www-data",
			Action: monitoringProblemAction{Kind: "open", To: "/domains/" + url.PathEscape(site.Domain)},
		})
	}
	return out
}

// reachSeenLines is the most lines of what the table refused (review L-B2
// (b)); the rest are counted in one line.
const reachSeenLines = 20

// reachScanPorts: a site with more distinct refused ports than this gets
// one scan line naming the first reachScanPorts of them (second boundary
// review, B-1).
const reachScanPorts = 10

// No line of the reach table carries a line to copy or a command built from
// what it saw (fourth fix round, N3): three reviews in a row found a way for
// a port the customer's code chose to reach the administrator's clipboard.
// A line names the site, the port, what the port is and, for a port that is
// not closed on purpose, that the server's owner adds an entry for the
// site's account number to the owner's file (the screen's words).

// reachPortUnproven (third fix round, N-S2) is the panel's own kind of a
// dropped answer of a site whose programs' ports wait for its account's
// proof (state.Unproven).
const reachPortUnproven = "unproven"

// reachPortClosedCache (fix round 9, lab W1) is the panel's own kind of a
// closed port that is this server's shared cache, Redis or Memcached: its
// line has the cache's sentence, not SSH's. reachCachePorts are those of
// sitesandbox.ReachOwnerOpenablePorts (the other one is SSH);
// TestReachCachePortsAreOwnerOpenable holds them to that list. The screen
// keeps no port list: it reads the kind.
const reachPortClosedCache = "closed_cache"

var reachCachePorts = map[int]bool{6379: true, 11211: true}

// reachSeenKinds are the kinds a line words; another is left out.
var reachSeenKinds = map[string]bool{transport.ReachPortClosed: true, transport.ReachPortClosedNever: true, transport.ReachPortSite: true, transport.ReachPortService: true,
	transport.ReachPortAccount: true, transport.ReachPortNothing: true}

// reachSeenProblems: what the table refused in the last 24 hours, one line
// per site and port (never bundled: second boundary review, B-1), each
// naming what the port is; a site that tried more than reachScanPorts
// different ports gets ONE scan line instead. In the order of the sites'
// names, at most reachSeenLines, then "and N more". Each line leaves by
// itself: the Agent leaves out what the owner allowed since, and the kernel
// forgets a pair 24 hours after its last refusal. Nobody presses anything
// and nothing is offered to copy (fourth fix round, N3): the screen words
// the way on per case (port 25: the site's owner; a port that is not closed
// on purpose: the server's owner's entry, in words).
func reachSeenProblems(state *transport.ReachState, sites map[string]reachSite) []monitoringProblem {
	lines := []monitoringProblem{}
	// Third fix round (N-S2): a site whose programs' ports wait for its
	// account's proof: its dropped answers are that.
	unproven := map[string]bool{}
	for _, site := range state.Unproven {
		unproven[site.Account] = true
	}
	for _, seen := range state.Seen {
		subject, domainID := seen.Account, 0
		if site, ok := sites[seen.Account]; ok {
			subject, domainID = site.Domain, site.DomainID
		}
		distinct := map[int]bool{}
		for _, port := range append(append([]int{}, seen.Refused...), seen.Dropped...) {
			distinct[port] = true
		}
		if len(distinct) > reachScanPorts {
			first := make([]int, 0, len(distinct))
			for port := range distinct {
				first = append(first, port)
			}
			sort.Ints(first)
			lines = append(lines, monitoringProblem{
				Key: "reach_seen_scan:" + seen.Account, Kind: "reach_seen_scan", Severity: "warning", Actor: "administrator",
				Subject: subject, DomainID: domainID, Value: float64(len(distinct)), Ports: first[:reachScanPorts],
				ObservedAt: state.CheckedAt, Action: monitoringProblemAction{Kind: "none"},
			})
			continue
		}
		// Fifth fix round (S-5): refused while the list of refused attempts
		// was full, so its ports are not known: one line for the site.
		if seen.Unlisted && len(seen.Ports) == 0 {
			lines = append(lines, monitoringProblem{
				Key: "reach_seen:" + seen.Account + ":" + reachSeenUnlisted, Kind: "reach_seen", Severity: "warning", Actor: "administrator",
				Subject: subject, DomainID: domainID, Value: float64(seen.UID), Way: transport.ReachSeenRefused, Reason: reachSeenUnlisted,
				ObservedAt: state.CheckedAt, Action: monitoringProblemAction{Kind: "none"},
			})
			continue
		}
		for _, port := range seen.Ports {
			if !reachSeenKinds[port.Kind] || port.Port <= 0 || port.Port > 65535 || (port.Way != transport.ReachSeenRefused && port.Way != transport.ReachSeenDropped) {
				continue
			}
			kind := port.Kind
			// Fifth fix round (M-9): the panel's configured port is closed too.
			// Round 5c (S-A3): which closed port the server's owner may open
			// to one site, and which nothing opens, from the one source.
			switch {
			case sitesandbox.ReachNeverOpenable(port.Port, panelPort()):
				kind = transport.ReachPortClosedNever
			case sitesandbox.ReachClosed(port.Port, panelPort()):
				kind = transport.ReachPortClosed
			}
			closed := kind == transport.ReachPortClosed || kind == transport.ReachPortClosedNever
			if kind == transport.ReachPortClosed && reachCachePorts[port.Port] {
				kind = reachPortClosedCache
			}
			if port.Way == transport.ReachSeenDropped && unproven[seen.Account] && !closed {
				kind = reachPortUnproven
			}
			line := monitoringProblem{
				Key: "reach_seen:" + seen.Account + ":" + port.Way + ":" + strconv.Itoa(port.Port), Kind: "reach_seen", Severity: "warning", Actor: "administrator",
				Subject: subject, DomainID: domainID, Name: state.OwnerFile, Value: float64(seen.UID), Port: port.Port, Way: port.Way, Reason: kind,
				ObservedAt: state.CheckedAt, Action: monitoringProblemAction{Kind: "none"},
			}
			if kind == transport.ReachPortSite {
				line.Holder = port.Holder
				if site, ok := sites[port.Holder]; ok {
					line.Holder = site.Domain
				}
			}
			lines = append(lines, line)
		}
	}
	sort.SliceStable(lines, func(i, j int) bool { return lines[i].Subject < lines[j].Subject })
	if len(lines) > reachSeenLines {
		more := monitoringProblem{
			Key: "reach_seen_more", Kind: "reach_seen_more", Severity: "warning", Actor: "administrator",
			Value: float64(len(lines) - reachSeenLines), ObservedAt: state.CheckedAt, Action: monitoringProblemAction{Kind: "none"},
		}
		lines = append(lines[:reachSeenLines], more)
	}
	if full := reachSeenFullProblem(state, sites); full != nil {
		lines = append(lines, *full)
	}
	return lines
}

// reachSeenUnlisted (fifth fix round, S-5) is the Reason of a site's
// reach_seen line when the site was refused while the list of refused
// attempts was full: its ports are not listed.
const reachSeenUnlisted = "unlisted"

// reachSeenFullProblem (fifth fix round, S-5): ONE administrator line while
// a list of refused attempts holds 90 % or more of its size - the site
// holding most of it (Subject, the domain; Value, how many of the list's
// entries are that site's; Name, how many entries the list holds). Nothing
// to press and nothing to copy: the administrator looks at that site; the
// kernel empties each entry 24 hours after its last refusal, and the line
// leaves when the list is below 90 % again.
func reachSeenFullProblem(state *transport.ReachState, sites map[string]reachSite) *monitoringProblem {
	full := state.SeenFull
	if full == nil || full.Count <= 0 || full.Total <= 0 {
		return nil
	}
	line := monitoringProblem{
		Key: "reach_seen_full", Kind: "reach_seen_full", Severity: "warning", Actor: "administrator",
		Subject: full.Account, Value: float64(full.Count), Name: strconv.Itoa(full.Total),
		ObservedAt: state.CheckedAt, Action: monitoringProblemAction{Kind: "none"},
	}
	if site, ok := sites[full.Account]; ok {
		line.Subject, line.DomainID = site.Domain, site.DomainID
	}
	if line.Subject == "" {
		line.Subject = strconv.Itoa(full.UID)
	}
	return &line
}

// siteReachMailRefused: the site's code tried to hand mail to this server on
// port 25 in the last 24 hours and was refused (review L-B2 (c): the
// customer's block on the site's card says how to send instead).
func siteReachMailRefused(domain string) bool {
	state := panelReach.current()
	if state == nil {
		return false
	}
	account := services.SiteUsername(strings.ToLower(strings.TrimSpace(domain)))
	for _, seen := range state.Seen {
		if seen.Account != account {
			continue
		}
		for _, port := range seen.Refused {
			if port == 25 {
				return true
			}
		}
	}
	return false
}

// reachPorts is a list of ports in words ("3001, 3002").
func reachPorts(ports []int) string {
	words := make([]string, 0, len(ports))
	for _, port := range ports {
		words = append(words, strconv.Itoa(port))
	}
	return strings.Join(words, ", ")
}

// reachProblems turns the kept state into Problems now (D-024: the reason,
// who acts, the action, how it resumes). step: where the step after this
// start is. sites names the accounts.
//   - Fix round 8: once the step has ended, a table that is not installed is
//     always a line with Try again: the last attempt's error when one is
//     known (the keeper carries it over reads), the step that gave up, or
//     reach_not_in_place. Before the step has ended there is none.
//   - The owner's "off" (turned_off, off_loaded; Name says how: disabled,
//     unit_removed, or masked with the masked units in Subject) has ONE press, Turn on again (review L-S2's decision),
//     never Try again: the owner's choice is undone only by a press.
//   - A refused program start (review L-S7) names the site, its ports and
//     the cause (Reason: set, record, kept_file, port_held, or stopped for a
//     program that stays stopped and gets its entry at its start); the
//     Agent's own words are in Detail, for the administrator only.
func reachProblems(state *transport.ReachState, step reachStep, sites map[string]reachSite) []monitoringProblem {
	retry := monitoringProblemAction{Kind: "retry_reach"}
	if state == nil {
		if step != reachStepGaveUp {
			return nil
		}
		return []monitoringProblem{{Key: "reach_not_run", Kind: "reach_not_run", Severity: "warning", Actor: "administrator", Action: retry}}
	}
	turnOn := monitoringProblemAction{Kind: "turn_on_reach"}
	problems := []monitoringProblem{}
	add := func(kind, actor, subject, name string, action monitoringProblemAction) {
		problems = append(problems, monitoringProblem{
			Key: kind, Kind: kind, Severity: "warning", Actor: actor, Subject: subject, Name: name,
			ObservedAt: state.CheckedAt, Action: action,
		})
	}
	switch state.State {
	case transport.ReachNotInstalled:
		switch {
		case state.Loaded:
			// Fix round 9 (lab D5): the table is loaded and limits websites,
			// but the Agent's record does not say it is in place (Name
			// "loaded"; Subject: why the record could not be written, when
			// known). Try again writes the record.
			add("reach_not_installed", "administrator", state.LoadError, "loaded", retry)
		case state.LoadError != "":
			add("reach_not_installed", "administrator", state.LoadError, "", retry)
		case step == reachStepGaveUp:
			add("reach_not_run", "administrator", "", "", retry)
		case step == reachStepEnded:
			// Fix round 8: no error known (nftables installed after the step
			// answered "unsupported", or nothing loaded since): nothing puts
			// the table in place by itself before the panel's next start.
			add("reach_not_in_place", "administrator", "", "", retry)
		}
	case transport.ReachMissing:
		// Third fix round (N-M8): the guard's reload is promised only while
		// its timer is enabled (Name "guard_off" when it is not).
		guard := ""
		if state.GuardOff != "" {
			guard = "guard_off"
		}
		add("reach_missing", "server_owner", "", guard, retry)
	case transport.ReachNotLoadable:
		add("reach_not_loadable", "server_owner", state.LoadError, state.FilePath, retry)
	case transport.ReachTurnedOff:
		// Third fix round (N-M6): masked names what is masked (Subject).
		add("reach_turned_off", "server_owner", strings.Join(state.Masked, " "), state.OffReason, turnOn)
	case transport.ReachOffLoaded:
		add("reach_off_loaded", "server_owner", strings.Join(state.Masked, " "), state.OffReason, turnOn)
	case transport.ReachUnsupported:
		// Fix round 7 (9 Dec 2026; review 8A M1): no nft program on this
		// server, so nothing is limited. The step answered, so it does not run
		// again by itself: the table is put in place by Try again or at the
		// panel's next start, once the server's owner installed nftables
		// (until then the next read gives reach_not_in_place: fix round 8).
		add("reach_unsupported", "server_owner", "", "", retry)
	}
	if state.FileKept {
		add("reach_file_changed", "server_owner", state.FilePath, state.PendingPath, retry)
	}
	if state.KeptSetsMissing != "" {
		add("reach_kept_sets_missing", "server_owner", state.FilePath, state.KeptSetsMissing, retry)
	}
	if state.OwnerError != "" {
		add("reach_owner_file_broken", "server_owner", state.OwnerFile, state.OwnerError, retry)
	}
	// Second boundary review S-1: tcp_syncookies is 2, so the loaded table
	// has no socketless drop. Nothing to press: the line leaves by itself
	// after the setting is 1 (the next read finds the file stale, the sync
	// writes and loads it again).
	if state.SynCookiesAlways && (state.State == transport.ReachInPlace || state.State == transport.ReachOffLoaded) {
		add("reach_syncookies_always", "server_owner", "", "", monitoringProblemAction{Kind: "none"})
	}
	// S-6: accounts that are not root may bind below 1024 on this server.
	if state.UnprivilegedKnown && state.UnprivilegedStart >= 0 && state.UnprivilegedStart < sitesandbox.ReachDefaultUnprivilegedStart {
		problems = append(problems, monitoringProblem{
			Key: "reach_low_port_start", Kind: "reach_low_port_start", Severity: "warning", Actor: "server_owner",
			Value: float64(state.UnprivilegedStart), ObservedAt: state.CheckedAt, Action: monitoringProblemAction{Kind: "none"},
		})
	}
	// Fifth fix round (S-2): the local port range starts at or below a port
	// of the fixed closed list (never the panel's chosen port), so those
	// ports are closed to websites in ordinary states only while the table is
	// loaded. Value: the range's first port (the kernel's file); Ports: those
	// fixed closed ports; Name: the highest fixed closed port. Nothing to
	// press: it leaves when the owner's setting starts above that port.
	if state.LocalPortKnown && (state.State == transport.ReachInPlace || state.State == transport.ReachOffLoaded) {
		if low := sitesandbox.ReachFixedClosedInRange(state.LocalPortStart); state.LocalPortStart > 0 && len(low) > 0 {
			problems = append(problems, monitoringProblem{
				Key: "reach_local_range_low", Kind: "reach_local_range_low", Severity: "warning", Actor: "server_owner",
				Subject: reachPorts(low), Value: float64(state.LocalPortStart), Ports: low, Name: strconv.Itoa(sitesandbox.ReachHighestFixedClosed()),
				ObservedAt: state.CheckedAt, Action: monitoringProblemAction{Kind: "none"},
			})
		}
	}
	// S-5: a site account listening on ports that are not its own (the
	// allocators never hand out a port somebody holds); the site's page has
	// the presses that stop its programs or suspend it.
	for _, wide := range state.Wide {
		if wide.Count <= 0 || len(wide.Ports) == 0 {
			continue
		}
		line := monitoringProblem{
			Key: "reach_wide_listen:" + wide.Account, Kind: "reach_wide_listen", Severity: "warning", Actor: "administrator",
			Subject: wide.Account, Value: float64(wide.Count), Ports: wide.Ports, ObservedAt: state.CheckedAt,
			Action: monitoringProblemAction{Kind: "none"},
		}
		if site, ok := sites[wide.Account]; ok {
			line.Subject, line.DomainID = site.Domain, site.DomainID
			line.Action = monitoringProblemAction{Kind: "open", To: "/domains/" + url.PathEscape(site.Domain)}
		}
		problems = append(problems, line)
	}
	// Two kinds of "entry failed" (third fix round, N-S2): not a member (not
	// limited: its code still reaches this server's other services), and a
	// member without its programs' ports (limited: its programs answer no one
	// on this server until the account's proof passes; Detail is the proof's
	// reason, for the administrator).
	for _, domain := range state.Unresolved {
		problems = append(problems, monitoringProblem{
			Key: "reach_entry_failed:" + domain, Kind: "reach_entry_failed", Severity: "warning", Actor: "administrator",
			Subject: domain, ObservedAt: state.CheckedAt, Action: retry,
		})
	}
	for _, site := range state.Unproven {
		line := monitoringProblem{
			Key: "reach_ports_unproven:" + site.Domain, Kind: "reach_ports_unproven", Severity: "warning", Actor: "administrator",
			Subject: site.Domain, Detail: site.Detail, ObservedAt: state.CheckedAt, Action: retry,
		}
		if known, ok := sites[site.Account]; ok {
			line.DomainID = known.DomainID
		}
		problems = append(problems, line)
	}
	// Third fix round (N-M3): one line per site's note (an earlier Agent sends
	// only its one slot).
	notes := state.Refused
	if len(notes) == 0 && state.LastRefused != nil {
		notes = []transport.ReachRefusedStart{*state.LastRefused}
	}
	for i := range notes {
		refused := &notes[i]
		if len(refused.Ports) == 0 {
			continue
		}
		line := monitoringProblem{
			Key: "reach_start_refused:" + refused.Account, Kind: "reach_start_refused", Severity: "warning", Actor: "administrator",
			Subject: refused.Account, Name: reachPorts(refused.Ports), Reason: refused.Cause, Detail: refused.Detail,
			ObservedAt: refused.At, Action: retry,
		}
		if site, ok := sites[refused.Account]; ok {
			line.Subject, line.DomainID = site.Domain, site.DomainID
		}
		switch {
		case refused.Stopped:
			line.Reason = "stopped"
		case refused.Cause == transport.ReachCausePortHeld:
			// Nothing for CelikPanel to try: another port, or the holder
			// stopped, on the site's page.
			line.Action = monitoringProblemAction{Kind: "open", To: "/domains/" + url.PathEscape(line.Subject)}
		}
		problems = append(problems, line)
	}
	// A's minor: the owner's entries keyed by an account number no site has
	// now (its site was deleted): a reused number would inherit them. Read
	// only; the owner's file is never rewritten.
	for _, entry := range state.OwnerAllow {
		if entry.Account == "" {
			problems = append(problems, monitoringProblem{
				Key: "reach_owner_entry_unused:" + strconv.Itoa(entry.UID), Kind: "reach_owner_entry_unused", Severity: "warning",
				Actor: "server_owner", Subject: state.OwnerFile, Name: reachPorts(entry.Ports), Value: float64(entry.UID),
				ObservedAt: state.CheckedAt, Action: monitoringProblemAction{Kind: "none"},
			})
		}
	}
	return append(problems, reachSeenProblems(state, sites)...)
}

// reachClear: no line CelikPanel's press could act on is left (a press
// answers "done" only then; lines the server owner reads, such as an unused
// entry of their own file, do not count). Fix round 9 (lab D4): a line of
// one site (its key names the site, "kind:account") counts only when it is
// the line pressed (pressed, its key); another site's unrelated line does not
// keep the table's own press from being done.
func reachClear(problems []monitoringProblem, pressed string) bool {
	for _, problem := range problems {
		if problem.Action.Kind != "retry_reach" && problem.Action.Kind != "turn_on_reach" {
			continue
		}
		if strings.Contains(problem.Key, ":") && problem.Key != pressed {
			continue
		}
		return false
	}
	return true
}

// handleReachRetry is the administrator's Try again of the reach lines and,
// with {"turn_on": true}, the Turn on again of an "off" line (review L-S2's
// decision): the step runs now in the request (it puts the table in place
// if it is not; the press also writes and enables the unit and its guard
// again) and answers the state after it. It runs only when no other change
// holds the server: a second press while one runs is refused with
// REACH_BUSY and changes nothing; pressed twice in a row, the second finds
// everything in place.
func (p *Panel) handleReachRetry(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		writeClientError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	// Key (fix round 9): the key of the line pressed (reachClear).
	var press struct {
		TurnOn bool   `json:"turn_on"`
		Key    string `json:"key"`
	}
	if r.Body != nil {
		// An empty body is Try again.
		_ = json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&press)
	}
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Minute)
	defer cancel()
	release, ok := p.tryBackgroundServiceMutation(ctx)
	if !ok {
		writeCodedError(w, http.StatusConflict, errCodeReachBusy, reachBusyMessage, "")
		return
	}
	done, state := p.reachSyncHeld(ctx, true, press.TurnOn)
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
		answer.Clear = reachClear(reachProblems(state, reachStepEnded, nil), press.Key)
	}
	_ = json.NewEncoder(w).Encode(answer)
}

// The hand commands of the "off" lines (review L-S4: "enable --now" leaves a
// unit that is still active as it is, so the table is loaded by a restart;
// D-2: the table's own guard timer with it). The screen's words carry the
// same text (web/src/i18n/screens/reach). Round 5c (M-c): the way off joins
// its two commands with ";", so the table is deleted even when the guard's
// timer file is already gone ("disable --now" of a missing unit fails).
const (
	reachOnCommand  = "sudo systemctl enable celikpanel-reach.service && sudo systemctl restart celikpanel-reach.service && sudo systemctl enable --now celikpanel-reach-guard.timer"
	reachOffCommand = "sudo systemctl disable --now celikpanel-reach-guard.timer; sudo nft delete table inet celikpanel_reach"
)

const (
	errCodeReachBusy   = "REACH_BUSY"
	reachBusyMessage   = "Another change is running on this server. Nothing was changed. Press Try again when it has finished."
	errCodeReachNotRun = "REACH_NOT_RUN"
	reachNotRunMessage = "The agent did not answer, so the reach table was not brought up to date. Nothing else was changed. Press Try again in a minute; if it fails again, the agent's journal says why (sudo journalctl -u celikpanel-agent | grep 'site reach')."
	// R4a second fix round (M-8): a new site refused because its account
	// could not be limited. Whoever adds a site may read it (a customer too):
	// no path, no table name, no command.
	errCodeReachSiteRefused = "REACH_SITE_REFUSED"
	reachSiteRefusedMessage = "The new website was not created: CelikPanel could not put its account inside the limits every website on this server runs in. Try again in a minute; if it is refused again, ask the server's administrator."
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
		if entry.Account != account {
			continue
		}
		// Round 5d (S1): an entry for a port nothing in the owner's file
		// opens (the panel's port included) gives the site nothing, so the
		// card does not list it as a port the site may reach.
		for _, port := range entry.Ports {
			if !sitesandbox.ReachNeverOpenable(port, panelPort()) {
				view.OwnerPorts = append(view.OwnerPorts, port)
			}
		}
	}
	sort.Ints(view.OwnerPorts)
	return view
}
