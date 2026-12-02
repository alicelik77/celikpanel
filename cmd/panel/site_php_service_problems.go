package main

import (
	"context"
	"log"
	"net/url"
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
// One the security emergency or its owner stopped and disabled is not a line
// (it is meant to be stopped).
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

// sitePHPServiceProblems is the Problems now lines of the sites' own PHP
// services that do not run.
func (p *Panel) sitePHPServiceProblems(ctx context.Context, now time.Time) []monitoringProblem {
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
	if !read {
		return nil
	}
	var stopped []transport.SitePHPServiceState
	for _, state := range states {
		if state.Stopped() {
			stopped = append(stopped, state)
		}
	}
	if len(stopped) == 0 {
		return nil
	}
	// Only a site whose record names its own PHP service (the one source of
	// the form); a unit of a site that is not (or no longer) in that form is
	// not this line's.
	names := map[int]string{}
	rows, err := p.db.GetDB().QueryContext(ctx, `SELECT s.id, d.name, COALESCE(s.php_fpm_socket, '') FROM sites s JOIN domains d ON d.id = s.domain_id`)
	if err != nil {
		return nil
	}
	defer rows.Close()
	for rows.Next() {
		var id int
		var name, socket string
		if rows.Scan(&id, &name, &socket) == nil && socket == services.PerSitePHPSocketPath(id) {
			names[id] = name
		}
	}
	var problems []monitoringProblem
	for _, state := range stopped {
		domain, ok := names[state.SiteID]
		if !ok {
			continue
		}
		problems = append(problems, monitoringProblem{
			Key: "site_php:" + strconv.Itoa(state.SiteID), Kind: "site_php_stopped", Severity: "critical", Actor: "administrator",
			Subject: domain, Name: state.Unit, Reason: state.ActiveState, ObservedAt: metricsTime(at),
			Action: monitoringProblemAction{Kind: "open", To: "/domains/" + url.PathEscape(domain) + "?tab=php"},
		})
	}
	return problems
}
