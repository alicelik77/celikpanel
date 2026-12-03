package main

import (
	"context"
	"log"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/transport"
)

// Existing collisions of site accounts and PostgreSQL users (R4a, 3 December
// 2026; pg_peer_names.go refuses new ones). Read only, at the panel's start
// and then every hour: a site whose system account has the name of a
// PostgreSQL role that can sign in, on any cluster of this server, can sign
// in as that role over the local socket without a password. Every such site
// is one line in Problems now for the administrator (what was found, what it
// allows, what to do), except where every record of that name is the site's
// own subscription's (nothing crosses a boundary there). Three kinds (review
// S1): another subscription's recorded user (critical), CelikPanel's own
// database account (critical) and a role CelikPanel has no record of - made
// on the server, or left from an earlier removal (a warning, never mailed by
// itself; the owner may have made it on purpose). Nothing is changed by
// itself, and the line goes away at the first read after the role or the
// site is gone. A server without PostgreSQL, or without such a collision,
// shows nothing; roles that cannot be read are said as "not checked", never
// as fine. The result is kept in memory; the alert check may record its
// critical lines as alerts (monitoring_alerts), as for every Problems now
// line - no setting is written.
//
// Var olan çakışmalar salt okunur bulunur ve yöneticiye Şu anki sorunlar'da
// birer satır olarak gösterilir; hiçbir şey kendiliğinden değiştirilmez.

// The three kinds of line (review S1), carried in the line's Reason; the
// screen's body switches on it.
const (
	// pgPeerOtherCustomer: the name is a PostgreSQL user CelikPanel records
	// for another subscription (critical).
	pgPeerOtherCustomer = "other_customer"
	// pgPeerEngine: the name is CelikPanel's own database account
	// (transport.DatabaseAdminAccountName), which can make and change
	// database users (critical).
	pgPeerEngine = "engine"
	// pgPeerUnrecorded: a role that can sign in and that CelikPanel has no
	// record of - made on the server, or left from an earlier removal
	// (warning, no alert mail by itself).
	pgPeerUnrecorded = "unrecorded"
)

// pgPeerFinding is one site whose account is a PostgreSQL role that can
// sign in and that is not only its own subscription's user.
type pgPeerFinding struct {
	DomainID int
	Domain   string
	Account  string
	Kind     string
	Clusters []string
}

// pgPeerKind says which kind of line a site of subscription is whose account
// is a role that can sign in, recorded for the subscriptions in recorded
// (CelikPanel's records of this machine's PostgreSQL); "" when every record
// of that name is the site's own subscription's (nothing crosses a boundary).
func pgPeerKind(account string, subscription int, recorded []int) string {
	if account == transport.DatabaseAdminAccountName {
		return pgPeerEngine
	}
	if len(recorded) == 0 {
		return pgPeerUnrecorded
	}
	for _, other := range recorded {
		if other != subscription {
			return pgPeerOtherCustomer
		}
	}
	return ""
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
	read, err := p.askPGRoleNamesInParts(ctx, names)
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
			kind := pgPeerKind(hit.Name, s.subscription, recorded[hit.Name])
			if kind == "" {
				continue // only the site's own subscription's user
			}
			finding := found[s.id]
			if finding == nil {
				finding = &pgPeerFinding{DomainID: s.id, Domain: s.name, Account: hit.Name, Kind: kind}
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

var (
	// pgPeerAskableName is the shape of a name the Agent answers for.
	pgPeerAskableName = regexp.MustCompile(transport.PostgreSQLRoleNameAsked)
	// pgPeerAskPart is the most names one request asks: the Agent's limit
	// (a variable so a test can use small parts).
	pgPeerAskPart = transport.PostgreSQLRoleNamesAskedMax
)

// askPGRoleNamesInParts asks the Agent in parts of at most the most names
// one request may ask (review M5: a server with more sites than that would
// otherwise never be checked) and puts the answers together: a part that
// could not be asked, or that was refused, makes the whole read refused.
//
// A name the Agent does not answer for is left out first (review M5: one
// such name would refuse the whole read, every hour). The database keeps
// domain names to a-z, 0-9, "." and "-" (migration 018), so this is a guard,
// not a case met today. Such a name cannot be a role CelikPanel made (its
// database user names are letters, digits and underscores); adding a site
// still refuses a name it cannot check.
func (p *Panel) askPGRoleNamesInParts(ctx context.Context, asked []string) (transport.PostgreSQLRoleNamesResponse, error) {
	names := make([]string, 0, len(asked))
	for _, name := range asked {
		if pgPeerAskableName.MatchString(name) {
			names = append(names, name)
		}
	}
	var all transport.PostgreSQLRoleNamesResponse
	for start := 0; start < len(names); start += pgPeerAskPart {
		end := min(start+pgPeerAskPart, len(names))
		part, err := claimDatabaseRoles(p, ctx, names[start:end])
		if err != nil {
			return transport.PostgreSQLRoleNamesResponse{}, err
		}
		if part.Error != "" {
			return transport.PostgreSQLRoleNamesResponse{Error: part.Error}, nil
		}
		all.Installed = all.Installed || part.Installed
		all.Found = append(all.Found, part.Found...)
		all.Unread = append(all.Unread, part.Unread...)
	}
	return all, nil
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
		what := map[string]string{
			pgPeerOtherCustomer: "a PostgreSQL user of another subscription",
			pgPeerEngine:        "CelikPanel's own PostgreSQL account",
			pgPeerUnrecorded:    "a PostgreSQL role CelikPanel has no record of",
		}[finding.Kind]
		log.Printf("site accounts and PostgreSQL users: %s runs as %s, %s (%s); see Problems now",
			finding.Domain, finding.Account, what, strings.Join(finding.Clusters, ", "))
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

// pgPeerActionTo: another customer's user can be the one that leaves
// (Databases); for CelikPanel's own account and an unrecorded role, the site
// is what leaves in the panel: the Domains list, where a site is removed
// (second review m5; the site's own page cannot remove it).
func pgPeerActionTo(finding pgPeerFinding) string {
	if finding.Kind == pgPeerOtherCustomer {
		return "/databases"
	}
	return "/domains"
}

// pgPeerProblems are the last read's lines: one per site, for the
// administrator, its kind in Reason; other_customer and engine are critical,
// unrecorded a warning. Alert mail follows the lines the alert check is
// given, not their severity (applyAlertProblems), so the alert check
// (background) is not given the unrecorded lines: they are shown in Problems
// now and never mailed by themselves. Until the first read ends, and when
// the roles could not be read, "database_roles" is not checked. A panel
// process that did not start the check (component tests) has no line.
func (p *Panel) pgPeerProblems(background bool) ([]monitoringProblem, *monitoringUnknown) {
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
		severity := "critical"
		if finding.Kind == pgPeerUnrecorded {
			if background {
				continue
			}
			severity = "warning"
		}
		problems = append(problems, monitoringProblem{
			Key: "postgresql_role_account:" + strconv.Itoa(finding.DomainID), Kind: "postgresql_role_account", Severity: severity, Actor: "administrator",
			Subject: finding.Domain, Name: finding.Account, Reason: finding.Kind, ObservedAt: metricsTime(last.at),
			Action: monitoringProblemAction{Kind: "open", To: pgPeerActionTo(finding)},
		})
	}
	if last.unread {
		return problems, &monitoringUnknown{Source: "database_roles", Reason: "unreadable"}
	}
	return problems, nil
}
