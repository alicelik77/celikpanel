package main

import (
	"context"
	"log"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/alicelik/celikpanel/internal/services"
)

// Existing collisions of site accounts and PostgreSQL users (R4a, 3 December
// 2026; pg_peer_names.go refuses new ones). Read only, at the panel's start
// and then every hour: a site whose system account has the name of a
// PostgreSQL user that CelikPanel records for another subscription can sign
// in as that user over the local socket without a password. Each such site
// is one line in Problems now for the administrator (what was found, what it
// allows, what to do); nothing is changed by itself, and the line goes away
// at the first read after the database user or the site is gone. A role
// CelikPanel does not record (made on the server by its owner) is not listed:
// it may be the owner's deliberate choice (docs/TENANT-ISOLATION.md). A
// server without PostgreSQL, or without such a collision, shows nothing;
// roles that cannot be read are said as "not checked", never as fine. The
// result is kept in memory only (no setting is written).
//
// Var olan çakışmalar salt okunur bulunur ve yöneticiye Şu anki sorunlar'da
// birer satır olarak gösterilir; hiçbir şey kendiliğinden değiştirilmez.

// pgPeerFinding is one site whose account is another subscription's
// PostgreSQL user.
type pgPeerFinding struct {
	DomainID int
	Domain   string
	Account  string
	Clusters []string
}

// pgPeerAuditResult is one read.
type pgPeerAuditResult struct {
	at       time.Time
	findings []pgPeerFinding
	// unread: PostgreSQL is installed and its roles (of at least one
	// cluster) could not be read, or the Agent did not answer.
	unread bool
	// pending: the check started and its first read has not ended.
	pending bool
}

var (
	pgPeerAudits = struct {
		sync.Mutex
		last map[*Panel]*pgPeerAuditResult
	}{last: map[*Panel]*pgPeerAuditResult{}}
	// pgPeerAuditRun: one read at a time.
	pgPeerAuditRun sync.Mutex
	// pgPeerAuditEvery is the hourly read (a variable for tests).
	pgPeerAuditEvery = time.Hour
	// pgPeerAuditRetry: after a read that could not be made.
	pgPeerAuditRetry = 5 * time.Minute
)

// readPGPeerCollisions reads the collisions now (read only).
func (p *Panel) readPGPeerCollisions(ctx context.Context) (*pgPeerAuditResult, error) {
	type site struct {
		id           int
		name         string
		subscription int
	}
	rows, err := p.db.GetDB().QueryContext(ctx, `SELECT d.id, d.name, COALESCE(d.subscription_id, 0) FROM domains d
		JOIN sites s ON s.domain_id = d.id WHERE s.project_type <> 'dnsonly' ORDER BY d.id`)
	if err != nil {
		return nil, err
	}
	byAccount := map[string][]site{}
	var names []string
	for rows.Next() {
		var s site
		if err := rows.Scan(&s.id, &s.name, &s.subscription); err != nil {
			rows.Close()
			return nil, err
		}
		account := services.SiteUsername(strings.ToLower(s.name))
		if _, seen := byAccount[account]; !seen {
			names = append(names, account)
		}
		byAccount[account] = append(byAccount[account], s)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	result := &pgPeerAuditResult{at: time.Now().UTC()}
	if len(names) == 0 {
		return result, nil
	}
	recorded, err := p.localPGRecordedUsers(ctx)
	if err != nil {
		return nil, err
	}
	read, err := claimDatabaseRoles(p, ctx, names)
	if err != nil || read.Error != "" {
		result.unread = true
		return result, nil
	}
	result.unread = len(read.Unread) > 0
	found := map[int]*pgPeerFinding{}
	for _, hit := range read.Found {
		if !hit.Login {
			continue // a role that cannot sign in gives nothing
		}
		for _, s := range byAccount[hit.Name] {
			other := false
			for _, subscription := range recorded[hit.Name] {
				other = other || subscription != s.subscription
			}
			if !other {
				continue // the site's own subscription's user, or not CelikPanel's
			}
			finding := found[s.id]
			if finding == nil {
				finding = &pgPeerFinding{DomainID: s.id, Domain: s.name, Account: hit.Name}
				found[s.id] = finding
			}
			finding.Clusters = append(finding.Clusters, hit.Cluster)
		}
	}
	for _, finding := range found {
		result.findings = append(result.findings, *finding)
	}
	sort.Slice(result.findings, func(i, j int) bool { return result.findings[i].DomainID < result.findings[j].DomainID })
	return result, nil
}

// runPGPeerAudit reads once and keeps the result; it says whether every
// role could be read.
func (p *Panel) runPGPeerAudit(ctx context.Context) bool {
	pgPeerAuditRun.Lock()
	defer pgPeerAuditRun.Unlock()
	result, err := p.readPGPeerCollisions(ctx)
	if err != nil {
		log.Printf("site accounts and PostgreSQL users: the check could not read the panel's records: %v", err)
		result = &pgPeerAuditResult{at: time.Now().UTC(), unread: true}
	}
	for _, finding := range result.findings {
		log.Printf("site accounts and PostgreSQL users: %s runs as %s, a PostgreSQL user of another subscription (%s); see Problems now",
			finding.Domain, finding.Account, strings.Join(finding.Clusters, ", "))
	}
	pgPeerAudits.Lock()
	pgPeerAudits.last[p] = result
	pgPeerAudits.Unlock()
	return !result.unread
}

// startPGPeerAudit reads at the panel's start and then every hour.
func (p *Panel) startPGPeerAudit() {
	pgPeerAudits.Lock()
	pgPeerAudits.last[p] = &pgPeerAuditResult{pending: true}
	pgPeerAudits.Unlock()
	go func() {
		for {
			// The Agent may still be starting with the panel: a read that
			// could not be made is made again in a few minutes, not an hour.
			wait := pgPeerAuditEvery
			if !p.runPGPeerAudit(context.Background()) {
				wait = pgPeerAuditRetry
			}
			time.Sleep(wait)
		}
	}()
}

// pgPeerProblems are the last read's lines: one per site, critical, for the
// administrator. Until the first read ends, and when the roles could not be
// read, "database_roles" is not checked. A panel process that did not start
// the check (component tests) has no line.
func (p *Panel) pgPeerProblems() ([]monitoringProblem, *monitoringUnknown) {
	pgPeerAudits.Lock()
	last := pgPeerAudits.last[p]
	pgPeerAudits.Unlock()
	if last == nil {
		return nil, nil
	}
	if last.pending {
		return nil, &monitoringUnknown{Source: "database_roles", Reason: "checking"}
	}
	var problems []monitoringProblem
	for _, finding := range last.findings {
		problems = append(problems, monitoringProblem{
			Key: "postgresql_role_account:" + strconv.Itoa(finding.DomainID), Kind: "postgresql_role_account", Severity: "critical", Actor: "administrator",
			Subject: finding.Domain, Name: finding.Account, ObservedAt: metricsTime(last.at),
			Action: monitoringProblemAction{Kind: "open", To: "/databases"},
		})
	}
	if last.unread {
		return problems, &monitoringUnknown{Source: "database_roles", Reason: "unreadable"}
	}
	return problems, nil
}
