package main

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/url"
	"path"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/transport"
)

// A site's own PHP service that is not running (R3a part 5, 2 Dec 2026):
// one Problems now line per site whose record names its own PHP service
// (celikphp-<id>) while systemd says that service failed, or is enabled and
// inactive. Whatever stopped it - a reload after a server event (an extension
// or php.ini change) it did not take, a start at boot that failed closed
// because the SMTP table or the sandbox helper refused it, a crash - the
// site's PHP pages answer with an error until it runs again.
//
// Who acts: the administrator. What to press: the site's PHP settings, "Apply
// PHP <version> again", which starts that service again and checks that it
// answers (the line then goes away by itself). On the server: systemctl
// status celikphp-<id> and journalctl -u celikphp-<id> say why it stopped.
// R3a fix round (L-S1): one stopped and disabled is a line too (Apply starts
// and enables it); only one the security emergency's lock stopped is not (the
// emergency's own screen says so). A service that runs from a file the owner
// changed (kept, L-S2) is an administrator's warning line.
//
// Reading this never starts anything: the Agent's read (Agent.SitePHPServicesV1)
// runs in the background at most once a minute; the line comes from the last
// reading that succeeded.
//
// Kendi PHP hizmeti çalışmayan her site için bir "Şu anki sorunlar" satırı;
// okumak hiçbir şeyi başlatmaz.

// sitePHPServiceReadFresh is how old the last reading may be before the next
// one starts.
const sitePHPServiceReadFresh = time.Minute

type sitePHPServiceReading struct {
	mu         sync.Mutex
	at         time.Time
	triedAt    time.Time
	refreshing bool
	read       bool
	states     []transport.SitePHPServiceState
}

var sitePHPServiceProblemReading sitePHPServiceReading

// Seams (tests replace them).
var (
	startSitePHPServiceRead = func(run func()) { go run() }
	sitePHPServicesCall     = func(ctx context.Context, p *Panel) (transport.SitePHPServicesResponse, error) {
		var resp transport.SitePHPServicesResponse
		err := p.callAgentContext(ctx, "Agent.SitePHPServicesV1", &transport.Empty{}, &resp)
		return resp, err
	}
	sitePHPServiceReadNeedsAgent = true
)

// sitePHPOwnServiceStopped says whether site siteID's own PHP service is not
// running (for the site's PHP page). The last reading answers; when it says
// "not running", the service is read again at once, so a page read just after
// Apply started it again does not say it is stopped.
func (p *Panel) sitePHPOwnServiceStopped(ctx context.Context, siteID int) bool {
	find := func(states []transport.SitePHPServiceState) bool {
		for _, state := range states {
			if state.SiteID == siteID {
				return state.Stopped()
			}
		}
		return false
	}
	states, _, _ := p.sitePHPServiceStates(time.Now())
	if !find(states) {
		return false
	}
	// R3a fix round (L-S1): the emergency's lock owns that state.
	var locked bool
	if err := p.db.GetDB().QueryRowContext(ctx, `SELECT `+sitePHPEmergencyLockSQL+` FROM sites s WHERE s.id = ?`, siteID).Scan(&locked); err == nil && locked {
		return false
	}
	readCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	resp, err := sitePHPServicesCall(readCtx, p)
	if err != nil || resp.Error != "" {
		return true // the last reading stands
	}
	c := &sitePHPServiceProblemReading
	c.mu.Lock()
	c.read, c.states, c.at = true, resp.Services, time.Now()
	c.mu.Unlock()
	return find(resp.Services)
}

// markSiteDownByOwnPHP gives a site's "down" line the reason
// "own_php_stopped" when the same site's own PHP service is not running: the
// screen then names that cause and its fix instead of the general check of
// the server's web server and PHP (R3a part 6).
func markSiteDownByOwnPHP(problems []monitoringProblem) {
	stopped := map[string]bool{}
	for _, problem := range problems {
		if problem.Kind == "site_php_stopped" {
			stopped[problem.Subject] = true
		}
	}
	for i := range problems {
		if problems[i].Kind == "site_down" && stopped[problems[i].Subject] {
			problems[i].Reason = "own_php_stopped"
			problems[i].Action = monitoringProblemAction{Kind: "open", To: "/domains/" + url.PathEscape(problems[i].Subject) + "?tab=php"}
		}
	}
}

// sitePHPServiceProblems is the Problems now lines of the sites' own PHP
// services that do not run.
func (p *Panel) sitePHPServiceProblems(ctx context.Context, now time.Time) []monitoringProblem {
	states, at, read := p.sitePHPServiceStates(now)
	if !read {
		return nil
	}
	return p.sitePHPServiceProblemLines(ctx, states, at)
}

// sitePHPServiceStates is the last reading of the sites' own PHP services;
// a reading starts in the background when the last one is a minute old.
func (p *Panel) sitePHPServiceStates(now time.Time) ([]transport.SitePHPServiceState, time.Time, bool) {
	c := &sitePHPServiceProblemReading
	c.mu.Lock()
	due := !c.refreshing && (c.triedAt.IsZero() || now.Sub(c.triedAt) >= sitePHPServiceReadFresh)
	if sitePHPServiceReadNeedsAgent && p.agentClient == nil {
		due = false
	}
	if due {
		c.refreshing, c.triedAt = true, now
	}
	c.mu.Unlock()
	if due {
		startSitePHPServiceRead(func() {
			readCtx, cancel := context.WithTimeout(context.Background(), time.Minute)
			defer cancel()
			resp, err := sitePHPServicesCall(readCtx, p)
			c.mu.Lock()
			defer c.mu.Unlock()
			c.refreshing = false
			switch {
			case err != nil && strings.Contains(err.Error(), "can't find method"):
				// An Agent older than this Panel: it has no such service to read.
				c.read, c.states, c.at = true, nil, time.Now()
			case err != nil:
				log.Printf("sites' own PHP services could not be read: %v", err)
			case resp.Error != "":
				log.Printf("sites' own PHP services could not be read: %s", resp.Error)
			default:
				c.read, c.states, c.at = true, resp.Services, time.Now()
			}
		})
	}
	c.mu.Lock()
	states, at, read := append([]transport.SitePHPServiceState(nil), c.states...), c.at, c.read
	c.mu.Unlock()
	return states, at, read
}

// sitePHPEmergencyLockSQL is true for a site (s) whose PHP version is under a
// security emergency's lock (stopped or removed): the lock owns its own PHP
// service's stopped and disabled state (R3a fix round, L-S1 and L-M4).
const sitePHPEmergencyLockSQL = `EXISTS (SELECT 1 FROM security_emergencies e
	WHERE e.component = 'php' AND e.stage IN ('stopped', 'removed') AND e.version = s.php_version)`

// sitePHPUnderEmergencyLock says whether the site of domainID has its PHP
// version under that lock.
func sitePHPUnderEmergencyLock(ctx context.Context, q sqlQueryer, domainID int) (bool, error) {
	var locked bool
	err := q.QueryRowContext(ctx, `SELECT `+sitePHPEmergencyLockSQL+` FROM sites s WHERE s.domain_id = ?`, domainID).Scan(&locked)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return locked, err
}

// sitePHPDropInName is the drop-in line's Name: the drop-ins, joined, at
// most 400 bytes; it always ends in the last one's name (.conf or
// .service.d), which the screens and the alert mail read to word the line.
func sitePHPDropInName(dropIns []string) string {
	name := strings.Join(dropIns, ", ")
	for len(name) > 400 && len(dropIns) > 1 {
		dropIns = dropIns[1:]
		name = "…, " + strings.Join(dropIns, ", ")
	}
	return name
}

// sitePHPDropInLineName is the drop-in line's Name (R3a fifth fix round,
// SF-b): what the sandbox proof could not confirm, as the Agent bounded it, a
// line break, then the drop-in files, so the Name still ends in the last
// one's .conf (the screens and the alert mail word the line by that ending;
// the alert keeps only the Name). An Agent that sends no reason: the files
// alone. The line is the administrator's and the server owner's only.
func sitePHPDropInLineName(why string, dropIns []string) string {
	files := sitePHPDropInName(dropIns)
	// The words put their own full stop after it.
	if why = strings.TrimRight(boundedAgentDiagnostic(why), ". "); why == "" {
		return files
	}
	return why + "\n" + files
}

// sitePHPDropInLineParts splits such a Name: what failed ("" when it names
// none) and the files.
func sitePHPDropInLineParts(name string) (why, files string) {
	if why, files, ok := strings.Cut(name, "\n"); ok {
		return why, files
	}
	return "", name
}

// sitePHPServiceProblemLines turns a reading into the lines.
func (p *Panel) sitePHPServiceProblemLines(ctx context.Context, states []transport.SitePHPServiceState, at time.Time) []monitoringProblem {
	var stopped []transport.SitePHPServiceState
	for _, state := range states {
		if state.Stopped() || state.SocketUnsafe != "" || len(state.OwnerFiles) > 0 || state.ListensEarlier {
			stopped = append(stopped, state)
		}
	}
	if len(stopped) == 0 {
		return nil
	}
	// Only a site whose record names its own PHP service (the one source of
	// the form); a unit of a site that is not (or no longer) in that form is
	// not this line's. R3a fix round (L-S1): a service the security
	// emergency's lock stopped is not a line (the emergency's own screen says
	// so); every other stopped one is, disabled or not.
	names := map[int]string{}
	locked := map[int]bool{}
	rows, err := p.db.GetDB().QueryContext(ctx, `SELECT s.id, d.name, COALESCE(s.php_fpm_socket, ''), `+sitePHPEmergencyLockSQL+` FROM sites s JOIN domains d ON d.id = s.domain_id`)
	if err != nil {
		return nil
	}
	defer rows.Close()
	for rows.Next() {
		var id int
		var name, socket string
		var lock bool
		if rows.Scan(&id, &name, &socket, &lock) == nil && socket == services.PerSitePHPSocketPath(id) {
			names[id], locked[id] = name, lock
		}
	}
	var problems []monitoringProblem
	for _, state := range stopped {
		domain, ok := names[state.SiteID]
		if !ok {
			continue
		}
		if state.Stopped() && locked[state.SiteID] {
			continue
		}
		changed, dropIn := false, ""
		var dropIns []string
		for _, file := range state.OwnerFiles {
			switch {
			case strings.HasSuffix(file, ".service.d"):
				// An earlier build's Agent: the drop-in folder itself.
				dropIns = append(dropIns, path.Base(file))
			case strings.HasSuffix(path.Dir(file), ".d"):
				// R3a fourth fix round (minors 4 and 5): a drop-in file
				// (systemd's DropInPaths), named only while the service's
				// limits are not confirmed with it.
				dropIns = append(dropIns, file)
			default:
				changed = true
			}
		}
		if len(dropIns) > 0 {
			dropIn = sitePHPDropInLineName(state.LimitsUnconfirmed, dropIns)
		}
		if changed {
			// R3a fix round (L-S2): the service runs from a file the owner
			// changed, kept; the site's limits in it are the owner's. Who
			// acts: the administrator, on the site's configuration files
			// (CelikPanel's own text: take or recreate).
			problems = append(problems, monitoringProblem{
				Key: "site_php_owner:" + strconv.Itoa(state.SiteID), Kind: "site_php_owner_file", Severity: "warning", Actor: "administrator",
				Subject: domain, Name: state.Unit, ObservedAt: metricsTime(at),
				Action: monitoringProblemAction{Kind: "open", To: "/domains/" + url.PathEscape(domain) + "?tab=config"},
			})
		}
		if dropIn != "" {
			// R3a third fix round (S4): settings the owner added to the
			// service (its drop-ins, named: Name ends in .conf, or in
			// .service.d from an earlier build's Agent); CelikPanel never
			// reads or changes them, and the site's limits with them are not
			// confirmed. Who acts: the server owner, on the server (the panel
			// has no screen for them).
			problems = append(problems, monitoringProblem{
				Key: "site_php_dropin:" + strconv.Itoa(state.SiteID), Kind: "site_php_owner_file", Severity: "warning", Actor: "server_owner",
				Subject: domain, Name: dropIn, ObservedAt: metricsTime(at),
				Action: monitoringProblemAction{Kind: "open", To: "/domains/" + url.PathEscape(domain) + "?tab=config"},
			})
		}
		if state.ListensEarlier {
			// R3a second fix round (N-B1): its configuration still listens
			// where an earlier build of this release put the socket (a lab
			// server). Who acts: the administrator; the press: Apply beside
			// the site's PHP version, which writes the files anew and starts
			// the service from them (a running one is restarted once).
			problems = append(problems, monitoringProblem{
				Key: "site_php_earlier:" + strconv.Itoa(state.SiteID), Kind: "site_php_socket_earlier", Severity: "warning", Actor: "administrator",
				Subject: domain, Name: state.Unit, ObservedAt: metricsTime(at),
				Action: monitoringProblemAction{Kind: "open", To: "/domains/" + url.PathEscape(domain) + "?tab=php"},
			})
		}
		if !state.Stopped() && state.SocketUnsafe == "" {
			continue
		}
		if !state.Stopped() {
			// R3a fix round (A-B1): it runs, but the socket the web server
			// uses for it is missing or not that service's (the Agent's read
			// connected to nothing and changed nothing). Who acts: the
			// administrator; the press (third fix round, S3): Apply beside
			// the site's PHP version, which restarts it once and checks again.
			problems = append(problems, monitoringProblem{
				Key: "site_php_socket:" + strconv.Itoa(state.SiteID), Kind: "site_php_socket_unsafe", Severity: "critical", Actor: "administrator",
				Subject: domain, Name: state.Unit, ObservedAt: metricsTime(at),
				Action: monitoringProblemAction{Kind: "open", To: "/domains/" + url.PathEscape(domain) + "?tab=php"},
			})
			continue
		}
		reason := state.ActiveState
		if state.ActiveState == "inactive" && state.Disabled() {
			// Stopped and disabled outside the lock: Apply starts it and
			// enables it again (L-S1).
			reason = "disabled"
		}
		problems = append(problems, monitoringProblem{
			Key: "site_php:" + strconv.Itoa(state.SiteID), Kind: "site_php_stopped", Severity: "critical", Actor: "administrator",
			Subject: domain, Name: state.Unit, Reason: reason, ObservedAt: metricsTime(at),
			Action: monitoringProblemAction{Kind: "open", To: "/domains/" + url.PathEscape(domain) + "?tab=php"},
		})
	}
	return problems
}
