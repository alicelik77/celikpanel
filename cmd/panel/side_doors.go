package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/alicelik/celikpanel/internal/sitesandbox"
	"github.com/alicelik/celikpanel/internal/transport"
)

// Side doors (S4 R1, 20 Nov 2026, tenant isolation; the Agent's
// cmd/agent/side_doors.go). Once after each start, when the server is quiet,
// the Panel asks the Agent in its own job (side_doors_close) to move the
// database tools and webmail to their own accounts and to turn off the
// distribution's untouched, unused stock PHP-FPM pool. The answer is kept in
// panel_settings; what needs someone (a move that failed, a configuration or
// pool the owner changed, a pool something still uses) is shown in Problems
// now with who acts and what to do (D-024). Reading it never starts a change.
//
// The states are read again without changing anything (S4 R1, second fix
// round, B7): after every move in a tool's Manage window and in an hourly
// round (Agent.ReadSideDoorsV1), so a tool that stopped answering has its
// Problems line without a Panel restart, and a line whose cause is gone goes
// by itself.
//
// Yan kapılar: her başlangıçtan sonra bir kez araçlar kendi hesaplarına
// taşınır ve dokunulmamış, kullanılmayan varsayılan havuz kapatılır; birinin
// yapması gereken şey Şu anki sorunlar'da gösterilir.

const (
	settingSideDoorsState = "side_doors_state_v1"
	sideDoorsJobKind      = "side_doors_close"
	sideDoorsJobTarget    = "side-doors"
)

var (
	sideDoorsFirstWait = 3 * time.Minute
	sideDoorsRetry     = 5 * time.Minute
	sideDoorsAttempts  = 12
	// sideDoorsReadEvery: the hourly round that reads the states again.
	sideDoorsReadEvery = time.Hour
	// After a Manage-window move: read again now, and again while the Agent
	// does not answer (it may be restarting).
	sideDoorsAfterMoveRetry    = 20 * time.Second
	sideDoorsAfterMoveAttempts = 6
)

// startSideDoorsClose runs the step once after the start, then reads the
// states again every hour, in the background.
func (p *Panel) startSideDoorsClose() {
	go func() {
		time.Sleep(sideDoorsFirstWait)
		closed := false
		for attempt := 0; attempt < sideDoorsAttempts && !closed; attempt++ {
			ctx, cancel := context.WithTimeout(context.Background(), agentRPCDeploymentTimeout+2*time.Minute)
			closed = p.closeSideDoorsOnce(ctx)
			cancel()
			if !closed {
				time.Sleep(sideDoorsRetry)
			}
		}
		if !closed {
			log.Printf("side doors: the step could not run (the server stayed busy or the Agent did not answer); it runs again at the next start")
		}
		for {
			time.Sleep(sideDoorsReadEvery)
			response, err := p.readSideDoorsAnswer()
			if err != nil {
				log.Printf("side doors: the hourly read did not answer: %v", err)
				continue
			}
			// 6 Dec 2026: the PostgreSQL local sign-in rule on Arch, not
			// changed yet or held back by something that passes by itself, is
			// tried again here, once an hour, without anyone pressing.
			p.retryPGLocalAuthIfDue(response.PGLocalAuth)
			// Third fix round: MariaDB's first-run step on Arch that has not
			// finished (MariaDB did not answer at the start, a removal
			// failed, a flush is owed) runs again here.
			p.retryMariaDBFirstRunIfDue(response.MariaDBFirstRunDue)
			// 11 Dec 2026: the address block part again, while its kept answer
			// names something or the host's condition changed, so a line whose
			// cause is gone leaves at this check.
			// R7: also while the Agent's site view record owes a unit its
			// account view.
			p.retryAddressBlockOrSiteViewIfDue(response.AddressBlockOn, response.SiteViewOwed)
		}
	}()
}

// addressBlockDue: the kept answer of the address block part still names
// something (a unit not brought to this release's form, a whole run that
// did not happen, an owner's unit without the line, a refused reload), or
// whether the block is written on this host (on, from the hourly read) is
// not what the kept answer was decided under.
func addressBlockDue(kept *transport.SideDoorsAddressBlock, on *bool) bool {
	if on != nil && (kept == nil || kept.Off == *on) {
		return true
	}
	return kept != nil && (len(kept.Units) > 0 || kept.Run != "" || len(kept.OwnerChanged) > 0 || kept.ReloadFailed != "")
}

// retryAddressBlockIfDue runs only the address block part (its own scope),
// in its own job, only when the server is quiet (otherwise the next hour),
// as a background change like the step after a start; only that part of the
// kept state is replaced. A page load or a poll never starts it.
func (p *Panel) retryAddressBlockIfDue(on *bool) { p.retryAddressBlockOrSiteViewIfDue(on, false) }

// retryAddressBlockOrSiteViewIfDue is retryAddressBlockIfDue that also runs
// while the Agent's site view record owes a unit its account view (R7, the
// hourly read's SiteViewOwed).
func (p *Panel) retryAddressBlockOrSiteViewIfDue(on *bool, siteViewOwed bool) {
	ctx, cancel := context.WithTimeout(context.Background(), agentRPCDeploymentTimeout+2*time.Minute)
	defer cancel()
	var kept transport.SideDoorsState
	if raw := p.setting(ctx, settingSideDoorsState); raw != "" {
		_ = json.Unmarshal([]byte(raw), &kept)
	}
	if !addressBlockDue(kept.AddressBlock, on) && !siteViewDue(kept.SiteView) && !siteViewOwed {
		return
	}
	release, ok := p.tryBackgroundServiceMutation(ctx)
	if !ok {
		return
	}
	defer release()
	response, err := closeSideDoorsThroughAgent(p, ctx, transport.SideDoorsReCloseAddressBlockAuto, "")
	if err != nil {
		log.Printf("side doors: the hourly check of the address block did not run: %v", err)
		return
	}
	if response.State != nil && response.State.Scope == transport.SideDoorsScopeAddressBlock {
		p.recordSideDoorsState(ctx, response.State)
	}
}

// retryMariaDBFirstRunIfDue runs the MariaDB first-run step again, in its
// own job, only when the server is quiet (otherwise the next hour).
func (p *Panel) retryMariaDBFirstRunIfDue(due bool) {
	if !due {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), agentRPCDeploymentTimeout+2*time.Minute)
	defer cancel()
	release, ok := p.tryBackgroundServiceMutation(ctx)
	if !ok {
		return
	}
	defer release()
	response, err := closeSideDoorsThroughAgent(p, ctx, transport.SideDoorsReCloseMariaDBFirstRunAuto, "")
	if err != nil {
		log.Printf("side doors: the hourly try of MariaDB's first-run defaults did not run: %v", err)
		return
	}
	p.auditMariaDBFirstRun(response.MariaDBFirstRun)
}

// readSideDoorsOnce reads the states again through the Agent (nothing is
// changed) and keeps them; an Agent older than this Panel is not an error.
func (p *Panel) readSideDoorsOnce() error {
	_, err := p.readSideDoorsAnswer()
	return err
}

func (p *Panel) readSideDoorsAnswer() (transport.SideDoorsResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), agentRPCNetworkReadTimeout+30*time.Second)
	defer cancel()
	var response transport.SideDoorsResponse
	if err := p.callAgentContext(ctx, "Agent.ReadSideDoorsV1", &transport.SideDoorsReadRequest{}, &response); err != nil {
		if strings.Contains(err.Error(), "can't find method") {
			return transport.SideDoorsResponse{}, nil
		}
		return transport.SideDoorsResponse{}, err
	}
	if response.Error != "" {
		return transport.SideDoorsResponse{}, errors.New(response.Error)
	}
	// 6 Dec 2026: a change of the PostgreSQL local sign-in rule whose
	// activity line the Panel missed (its call ended before the Agent's
	// answer, or a return to the previous release restored the panel's
	// database) is written now, once.
	p.auditPGLocalAuth(auditRecord{}, response.PGLocalAuthChange, true)
	if response.State == nil {
		return response, nil
	}
	if p.recordSideDoorsState(ctx, response.State) {
		p.recordSiteCrontabsOutside(ctx, siteJobsCheckedAt(response.State), response.State.SiteCrontabs)
	}
	return response, nil
}

// retryPGLocalAuthIfDue runs the Panel's own try of the PostgreSQL local
// sign-in step when the read says it is due (Retry): in its own job, only
// when the server is quiet (otherwise the next hour), as a background change
// like the step after a start. A failure that does not pass by itself is not
// tried by it: the Agent answers it from its record and Try again stands
// next to it.
func (p *Panel) retryPGLocalAuthIfDue(state *transport.PostgreSQLLocalAuth) {
	if state == nil || !state.Retry {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), agentRPCDeploymentTimeout+2*time.Minute)
	defer cancel()
	release, ok := p.tryBackgroundServiceMutation(ctx)
	if !ok {
		return
	}
	defer release()
	response, err := closeSideDoorsThroughAgent(p, ctx, transport.SideDoorsReClosePGLocalAuthAuto, "")
	if err != nil {
		log.Printf("side doors: the hourly try of PostgreSQL's local sign-ins did not run: %v", err)
		return
	}
	p.auditPGLocalAuth(auditRecord{}, response.PGLocalAuth, true)
	p.auditPGLocalAuth(auditRecord{}, response.PGLocalAuthChange, true)
}

// pgLocalAccounts runs only when the Agent answered, inside the side doors
// job, that the change of PostgreSQL's local sign-in rule is about to run
// (third fix round, NeedsAccounts): never at a start that changes nothing,
// never for a file that is the owner's or already converted, so an account
// an administrator removed is not opened again by a restart. It opens
// CelikPanel's own account on every PostgreSQL server record of this machine
// that has none (those records are reached over the loopback address, and
// once local sign-ins are checked only an account with a password gets in),
// with an activity line for each record that receives it; the opening goes
// through the Agent's own door (the postgres system account over the
// socket), which the change keeps. Not Ready (the step changes nothing and
// says why) when one on its own cluster's port is left without it. Records
// are every local PostgreSQL record in use with the credential the Panel
// holds (or Unopened), for the Agent's check, on its own cluster's port,
// against PostgreSQL's stored verifiers; Socket marks a record that names no
// host (the driver then reaches PostgreSQL over the local socket). nil when
// the records cannot be read or the Agent did not answer the opening (fourth
// review, L5): the step then changes nothing and the hourly round tries
// again.
var pgLocalAccounts = func(p *Panel, ctx context.Context) *transport.PGLocalAccounts {
	if p == nil || p.db == nil {
		return nil
	}
	before, err := p.localPGRecords(ctx)
	if err != nil {
		log.Printf("postgresql local sign-ins: the server records could not be read: %v", err)
		return nil
	}
	var subscriptions []int
	for _, record := range before {
		if record.username == "" && !slices.Contains(subscriptions, record.subscription) {
			subscriptions = append(subscriptions, record.subscription)
		}
	}
	var first error
	for _, subscription := range subscriptions {
		if err := p.provisionDatabaseAdminAccountsFor(ctx, subscription, []string{"postgresql"}); err != nil && first == nil {
			first = err
		}
	}
	if first != nil && agentUnreachableAlone(first) {
		log.Printf("postgresql local sign-ins: the Agent did not answer the opening of CelikPanel's account: %v", first)
		return nil
	}
	after := before
	if len(subscriptions) > 0 {
		if after, err = p.localPGRecords(ctx); err != nil {
			log.Printf("postgresql local sign-ins: the server records could not be read: %v", err)
			return nil
		}
	}
	empty := map[int]bool{}
	for _, record := range before {
		empty[record.id] = record.username == ""
	}
	result := &transport.PGLocalAccounts{Ready: true}
	for _, record := range after {
		if record.username == "" {
			// The Agent judges whether it is on its own cluster's port.
			result.Ready = false
			result.Records = append(result.Records, transport.PGLocalRecord{Name: record.name, Port: record.port, Socket: record.socket, Unopened: true})
			continue
		}
		if empty[record.id] {
			p.recordAudit(auditRecord{Action: "database.admin_account.provision:PostgreSQL", ResourceType: "database_server", ResourceID: record.id,
				Details: auditDetailsText(map[string]any{"automatic": true, "reason": "local sign-ins to PostgreSQL are about to need a password"})})
		}
		password := ""
		if record.sealed != "" && p.secrets != nil {
			// A credential that cannot be opened is sent empty: the Agent
			// then names the record, and nothing is changed.
			password, _ = p.secrets.Decrypt(record.sealed)
		}
		result.Records = append(result.Records, transport.PGLocalRecord{Name: record.name, Role: record.username, Password: password, Host: record.host, Port: record.port, Socket: record.socket})
	}
	if !result.Ready {
		result.Detail = "CelikPanel could not open its own account on this server's PostgreSQL"
		if first != nil {
			result.Detail += ": " + auditReason(first.Error())
		}
	}
	return result
}

// localPGRecord is one PostgreSQL server record of this machine, in use;
// socket: it names no host.
type localPGRecord struct {
	id, subscription, port       int
	name, username, sealed, host string
	socket                       bool
}

// localPGRecords lists the PostgreSQL server records of this machine in use;
// an empty account name is PostgreSQL's own "postgres" (the driver's
// default), said so here.
func (p *Panel) localPGRecords(ctx context.Context) ([]localPGRecord, error) {
	rows, err := p.db.GetDB().QueryContext(ctx, `
		SELECT ds.id, ds.subscription_id, COALESCE(ds.name, ''), COALESCE(ds.host, ''), COALESCE(ds.port, 0),
		       COALESCE(ds.admin_username, ''), COALESCE(ds.root_password_encrypted, '')
		FROM database_servers ds
		JOIN database_server_types dst ON dst.id = ds.type_id
		WHERE dst.name = 'postgresql'
		  AND COALESCE(ds.status, 'active') <> 'retired'
		ORDER BY ds.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []localPGRecord
	for rows.Next() {
		var record localPGRecord
		var host string
		if err := rows.Scan(&record.id, &record.subscription, &record.name, &host, &record.port, &record.username, &record.sealed); err != nil {
			return nil, err
		}
		if databaseEngineIsOnThisMachine(host) {
			record.username = strings.TrimSpace(record.username)
			// The driver (internal/services/postgresql_driver.go) puts no
			// host in its address then, and pgx connects to its socket folder.
			record.host = strings.TrimSpace(host)
			record.socket = record.host == ""
			out = append(out, record)
		}
	}
	return out, rows.Err()
}

// readSideDoorsAfterMove reads the states again after a move in a tool's
// Manage window, whatever came of it; while the Agent does not answer (an
// Agent restarted in the middle of the move) it tries again a few times.
var readSideDoorsAfterMove = func(p *Panel) {
	go func() {
		for attempt := 0; attempt < sideDoorsAfterMoveAttempts; attempt++ {
			if err := p.readSideDoorsOnce(); err == nil {
				return
			}
			time.Sleep(sideDoorsAfterMoveRetry)
		}
	}()
}

// closeSideDoorsThroughAgent runs the step; reclose/version is the
// administrator's explicit "close it again" (empty at each start).
var closeSideDoorsThroughAgent = func(p *Panel, ctx context.Context, reclose, version string) (transport.SideDoorsResponse, error) {
	var response transport.SideDoorsResponse
	siteSlices := p.allSiteSlices(ctx)
	err := p.withStandaloneAgentMutation(ctx, sideDoorsJobKind, sideDoorsJobTarget, "", func(callCtx context.Context, binding agentMutationBinding) error {
		request := transport.SideDoorsRequest{ServiceMutationBinding: binding, ReClose: reclose, Version: version, Slices: siteSlices}
		if err := p.callAgentContext(callCtx, "Agent.CloseSideDoorsV1", &request, &response); err != nil {
			return err
		}
		if response.Error != "" {
			return errors.New(response.Error)
		}
		// Third fix round: the Agent answers NeedsAccounts only when the
		// change of PostgreSQL's local sign-in rule on Arch is about to run.
		// Then, and only then, CelikPanel opens its own account where a
		// record has none and asks again in the same job with the records'
		// credentials (only that rule: the press stays a press, the rest is
		// an automatic try). No word on the accounts: the first answer
		// stands (pending, tried again by the hourly round).
		if response.PGLocalAuth == nil || !response.PGLocalAuth.NeedsAccounts {
			return nil
		}
		second := transport.SideDoorsReClosePGLocalAuthAuto
		switch reclose {
		case transport.SideDoorsReClosePGLocalAuth:
			second = transport.SideDoorsReClosePGLocalAuth
		case "", transport.SideDoorsReClosePGLocalAuthAuto:
		default:
			return nil
		}
		accounts := pgLocalAccounts(p, callCtx)
		if accounts == nil {
			return nil
		}
		var again transport.SideDoorsResponse
		request = transport.SideDoorsRequest{ServiceMutationBinding: binding, ReClose: second, PGAccounts: accounts}
		if err := p.callAgentContext(callCtx, "Agent.CloseSideDoorsV1", &request, &again); err != nil {
			return err
		}
		if again.Error != "" {
			return errors.New(again.Error)
		}
		response.PGLocalAuth, response.PGLocalAuthChange = again.PGLocalAuth, again.PGLocalAuthChange
		return nil
	})
	return response, err
}

// allSiteSlices is every site's slice with its subscription's limits (S4 R2b
// fix round): the step's re-render of moved sites' timers puts a missing
// limits file back from it before a timer runs. A site whose limits cannot
// be read is left out (its timers are then held if its file is missing).
func (p *Panel) allSiteSlices(ctx context.Context) []transport.SiteSlice {
	if p == nil || p.db == nil {
		return nil
	}
	sites, err := p.siteLimitSites(ctx, 0)
	if err != nil {
		log.Printf("side doors: the sites' limits could not be read: %v", err)
		return nil
	}
	limits := map[int]settingLimits{}
	var out []transport.SiteSlice
	for _, s := range sites {
		l, ok := limits[s.SubscriptionID]
		if !ok {
			read, err := subscriptionSettingLimits(ctx, p.db.GetDB(), s.SubscriptionID)
			if err != nil {
				continue
			}
			l, limits[s.SubscriptionID] = read, read
		}
		if slice := siteSliceFromLimits(s.SiteID, s.Domain, l); slice != nil {
			out = append(out, *slice)
		}
	}
	return out
}

// closeSideDoorsOnce is one attempt: done is true when the outcome is final.
func (p *Panel) closeSideDoorsOnce(ctx context.Context) bool {
	release, ok := p.tryBackgroundServiceMutation(ctx)
	if !ok {
		return false
	}
	defer release()
	response, err := closeSideDoorsThroughAgent(p, ctx, "", "")
	if err != nil {
		if strings.Contains(err.Error(), "can't find method") {
			// An Agent older than this Panel: nothing to do until it is updated.
			log.Printf("side doors: the Agent does not have the step yet: %v", err)
			return true
		}
		log.Printf("side doors: %v", err)
		return false
	}
	p.applySideDoorsAnswer(ctx, response.State)
	p.auditPGLocalAuth(auditRecord{}, response.PGLocalAuth, true)
	p.auditPGLocalAuth(auditRecord{}, response.PGLocalAuthChange, true)
	p.auditMariaDBFirstRun(response.MariaDBFirstRun)
	return true
}

// pgLocalAuthNeeds is what programs need once local sign-ins to PostgreSQL
// are checked, said in the activity line of the change.
const pgLocalAuthNeeds = "over the local socket PostgreSQL's administrator account signs in only as the postgres system account (sudo -u postgres psql), every other database user with its password; the server's administrator runs a job that signed in as postgres as that system account and gives any other job or program that signed in without a password its user's password"

// pgLocalAuthNeedsFor is the same with the administrator role's name (four
// times). Fifth review, M1: the socket only (over 127.0.0.1 the
// administrator role signs in with its password, if it has one), and the
// remedy split: never an ordinary job run as the administrator's account.
const pgLocalAuthNeedsFor = "over the local socket PostgreSQL's administrator %s signs in only as the %s system account (sudo -u %s psql), every other database user with its password; the server's administrator runs a job that signed in as %s as that system account and gives any other job or program that signed in without a password its user's password"

// auditTargetWord makes a name an activity line's target: no ':' or ','
// (they separate targets), no space or control character (a PostgreSQL role
// name is at most 63 bytes).
func auditTargetWord(name string) string {
	return strings.Map(func(r rune) rune {
		if r == ':' || r == ',' || r <= ' ' || r == 0x7f {
			return '_'
		}
		return r
	}, strings.TrimSpace(name))
}

// pgLocalAuthAudited: the automatic lines written in this process (a row
// waiting to be saved is not yet in the table).
var pgLocalAuthAudited sync.Map

// auditPGLocalAuth records what the step did with the local sign-in rule of
// CelikPanel's PostgreSQL cluster on Arch (6 Dec 2026): the activity line of
// a change made on the server, with the time the Agent made it, written once
// whoever brings it (the step's answer, the hourly read); or of a change
// that could not be made. A failure the automatic step meets again is not
// written again (the same time of first sight). who is the administrator who
// pressed Try again (empty when nobody pressed). The PostgreSQL page reads
// the state when it asks; nothing else is kept.
func (p *Panel) auditPGLocalAuth(who auditRecord, answer *transport.PostgreSQLLocalAuth, automatic bool) {
	if answer == nil {
		return
	}
	var action string
	details := map[string]any{"path": answer.Path, "automatic": automatic}
	switch answer.State {
	case transport.PostgreSQLLocalAuthChanged:
		// Fourth review, M1: the line names the administrator role (its
		// target), so a person whose job stopped finds the reason at once.
		action = "postgresql.local_auth.changed"
		needs := pgLocalAuthNeeds
		if admin := auditTargetWord(answer.Admin); admin != "" {
			action = "postgresql.local_auth.changed:" + admin
			needs = fmt.Sprintf(pgLocalAuthNeedsFor, admin, admin, admin, admin)
		}
		details["host_method"], details["backup"], details["at"], details["needs"] = answer.HostMethod, answer.Backup, answer.At, needs
	case transport.PostgreSQLLocalAuthFailed:
		action = "postgresql.local_auth.failed"
		details["code"], details["detail"], details["at"] = answer.Code, answer.Detail, answer.At
		if len(answer.Names) > 0 {
			details["names"], details["more"] = answer.Names, answer.More
		}
	default:
		return
	}
	createdAt := ""
	if answer.State == transport.PostgreSQLLocalAuthChanged || who.UserID == 0 {
		at, err := time.Parse(time.RFC3339, answer.At)
		if err != nil {
			return
		}
		createdAt = at.UTC().Format(auditCreatedAtLayout)
		if _, done := pgLocalAuthAudited.LoadOrStore(action+"|"+createdAt, true); done || p.pgLocalAuthAuditExists(action, createdAt) {
			return
		}
	}
	p.recordAudit(auditRecord{UserID: who.UserID, ActingAs: who.ActingAs, Action: action, ResourceType: "service", IP: who.IP,
		UserAgent: who.UserAgent, Details: auditDetailsText(details), CreatedAt: createdAt})
}

// pgLocalAuthAuditExists: an activity line of action at that time is in the
// table (a database that cannot be read answers yes: nothing is doubled).
func (p *Panel) pgLocalAuthAuditExists(action, createdAt string) bool {
	if p == nil || p.db == nil {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	var exists bool
	if err := p.db.GetDB().QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM audit_logs WHERE action = ? AND created_at = ?)`, action, createdAt).Scan(&exists); err != nil {
		pgLocalAuthAudited.Delete(action + "|" + createdAt)
		return true
	}
	return exists
}

// auditMariaDBFirstRun records what the side doors step removed of MariaDB's
// first-run defaults on Arch, or why it could not (6 Dec 2026). Third fix
// round: databases called test or test_… that hold tables are named in the
// line of the removal (their users need a grant of their own now, its own
// action); a failure carries the time the Agent first saw it and is written
// once, whoever brings it again (a start, the hourly round).
func (p *Panel) auditMariaDBFirstRun(answer *transport.MariaDBFirstRunDefaults) {
	if answer == nil {
		return
	}
	if len(answer.Removed) > 0 {
		action := "mariadb.first_run_defaults.removed"
		details := map[string]any{"removed": answer.Removed, "automatic": true}
		if len(answer.Left) > 0 {
			details["left_hosts"] = answer.Left
		}
		if len(answer.TestDatabases) > 0 {
			// The names are the line's target (Recent activity shows it):
			// at most three, then "+N" for the rest.
			names := make([]string, 0, len(answer.TestDatabases)+1)
			for _, name := range answer.TestDatabases {
				names = append(names, auditTargetWord(name))
			}
			if answer.TestMore > 0 {
				names = append(names, "+"+strconv.Itoa(answer.TestMore))
			}
			action = "mariadb.first_run_defaults.removed_test_used:" + strings.Join(names, ",")
			details["test_databases"], details["more"] = answer.TestDatabases, answer.TestMore
		}
		p.recordAudit(auditRecord{Action: action, ResourceType: "service", Details: auditDetailsText(details)})
	}
	if answer.Detail != "" {
		const action = "mariadb.first_run_defaults.failed"
		createdAt := ""
		if at, err := time.Parse(time.RFC3339, answer.At); err == nil {
			createdAt = at.UTC().Format(auditCreatedAtLayout)
			if _, done := pgLocalAuthAudited.LoadOrStore(action+"|"+createdAt, true); done || p.pgLocalAuthAuditExists(action, createdAt) {
				return
			}
		}
		p.recordAudit(auditRecord{Action: action, ResourceType: "service", CreatedAt: createdAt,
			Details: auditDetailsText(map[string]any{"detail": answer.Detail, "automatic": true})})
	}
}

// pgLocalAuthDoor is the Try again's result for that rule: closed when it was
// changed now, or when CelikPanel's change is already made and nothing is
// left for the step.
func pgLocalAuthDoor(answer, change *transport.PostgreSQLLocalAuth) (closed bool, state string) {
	if answer == nil {
		return change != nil, ""
	}
	return answer.State == transport.PostgreSQLLocalAuthChanged, answer.State
}

// applySideDoorsAnswer keeps the step's answer and audits what it did.
func (p *Panel) applySideDoorsAnswer(ctx context.Context, state *transport.SideDoorsState) {
	response := transport.SideDoorsResponse{State: state}
	p.recordSideDoorsState(ctx, response.State)
	if response.State != nil {
		for _, tool := range response.State.Tools {
			details := auditDetailsText(map[string]any{"tool": tool.Tool, "php": tool.Version, "account": tool.Account, "detail": tool.Detail, "automatic": true})
			switch tool.State {
			case transport.SideDoorsToolMoved:
				p.recordAudit(auditRecord{Action: "php_tool.account.moved:" + tool.Tool, ResourceType: "service", Details: details})
			case transport.SideDoorsToolFailed:
				p.recordAudit(auditRecord{Action: "php_tool.account.failed:" + tool.Tool, ResourceType: "service", Details: details})
			}
		}
		for _, pool := range response.State.StockPools {
			details := auditDetailsText(map[string]any{"path": pool.Path, "detail": pool.Detail, "automatic": true})
			switch pool.State {
			case transport.SideDoorsStockTurnedOff:
				p.recordAudit(auditRecord{Action: "php_fpm.stock_pool.turned_off:" + pool.Version, ResourceType: "service", Details: details})
			case transport.SideDoorsStockFailed, transport.SideDoorsStockNotPutBack:
				p.recordAudit(auditRecord{Action: "php_fpm.stock_pool.failed:" + pool.Version, ResourceType: "service", Details: details})
			}
		}
		// Slice C2: the tools' local server keyed, or why not (the answer
		// never carries the key).
		if server := response.State.DBToolsServer; server != nil {
			details := auditDetailsText(map[string]any{"path": server.Path, "detail": server.Detail, "automatic": true})
			switch server.State {
			case transport.SideDoorsDBToolsWritten:
				p.recordAudit(auditRecord{Action: "dbtools.server.keyed", ResourceType: "service", Details: details})
			case transport.SideDoorsDBToolsFailed, transport.SideDoorsDBToolsKeyBad, transport.SideDoorsDBToolsKeyUnwritten, transport.SideDoorsDBToolsNginxOwner:
				p.recordAudit(auditRecord{Action: "dbtools.server.failed:" + server.State, ResourceType: "service", Details: details})
			}
		}
		// 21 Nov 2026 (side_doors_jobs.go): at and the site crontabs.
		p.auditSiteAt(response.State.At)
		p.recordSiteCrontabsOutside(ctx, siteJobsCheckedAt(response.State), response.State.SiteCrontabs)
	}
}

var sideDoorsStateMu sync.Mutex

// recordSideDoorsState keeps the Agent's latest answer, merged with what is
// kept by the answer's scope (mergeSideDoorsState).
// It answers false when a read's answer was older than the kept one and
// nothing was taken from it.
func (p *Panel) recordSideDoorsState(ctx context.Context, state *transport.SideDoorsState) bool {
	if state == nil {
		return false
	}
	sideDoorsStateMu.Lock()
	defer sideDoorsStateMu.Unlock()
	var previous transport.SideDoorsState
	if raw := p.setting(ctx, settingSideDoorsState); raw != "" {
		_ = json.Unmarshal([]byte(raw), &previous)
	}
	if state.Scope == transport.SideDoorsScopeRead && sideDoorsAnswerOlder(state.CheckedAt, previous.CheckedAt) {
		return false
	}
	raw, err := json.Marshal(mergeSideDoorsState(previous, *state))
	if err != nil {
		return false
	}
	if err := p.setSetting(ctx, settingSideDoorsState, string(raw)); err != nil {
		log.Printf("side doors: state not recorded: %v", err)
	}
	return true
}

// mergeSideDoorsState: the whole step's answer replaces what is kept; the
// administrator's "close it again" replaces only its door; a read again
// replaces the tools and every stock pool or at state it could read, and
// keeps the step's word for the others.
func mergeSideDoorsState(previous, fresh transport.SideDoorsState) transport.SideDoorsState {
	switch fresh.Scope {
	case "":
		return fresh
	case transport.SideDoorsScopeReClose:
		out := previous
		if fresh.At != nil {
			out.At = fresh.At
		}
		// S4 R2b (alpha.150): cron.allow and the lingering rule are closed
		// again the same way.
		if fresh.Cron != nil {
			out.Cron = fresh.Cron
		}
		if fresh.Linger != nil {
			out.Linger = fresh.Linger
		}
		// Slice C2: the database tools' local server keyed again.
		if fresh.DBToolsServer != nil {
			out.DBToolsServer = fresh.DBToolsServer
		}
		for _, row := range fresh.StockPools {
			replaced := false
			pools := make([]transport.SideDoorsStockPool, 0, len(out.StockPools)+1)
			for _, kept := range out.StockPools {
				if kept.Version == row.Version {
					kept, replaced = row, true
				}
				pools = append(pools, kept)
			}
			if !replaced {
				pools = append(pools, row)
			}
			out.StockPools = pools
		}
		if out.CheckedAt == "" {
			out.CheckedAt = fresh.CheckedAt
		}
		return out
	case transport.SideDoorsScopeAddressBlock:
		// 11 Dec 2026: the hourly check of the address block part replaces only
		// that part, and adds the sites whose timers it held.
		out := previous
		if fresh.AddressBlock != nil {
			out.AddressBlock = fresh.AddressBlock
		}
		// R4b: the site view part runs with it and replaces only its part.
		if fresh.SiteView != nil {
			out.SiteView = fresh.SiteView
		}
		for _, row := range fresh.TasksHeld {
			if !slices.ContainsFunc(out.TasksHeld, func(kept transport.SideDoorsTasksHeld) bool { return kept.SiteID == row.SiteID }) {
				out.TasksHeld = append(out.TasksHeld, row)
			}
		}
		if out.CheckedAt == "" {
			out.CheckedAt = fresh.CheckedAt
		}
		return out
	case transport.SideDoorsScopeRead:
		// S4 R1, third fix round: a read never replaces a newer answer (one
		// that began before the step or a move and ended after it).
		if sideDoorsAnswerOlder(fresh.CheckedAt, previous.CheckedAt) {
			return previous
		}
		out := previous
		out.CheckedAt = fresh.CheckedAt
		// A tool whose answer the read could not have keeps what was known.
		out.Tools = make([]transport.SideDoorsTool, 0, len(fresh.Tools))
		for _, row := range fresh.Tools {
			if row.State == "" {
				for _, kept := range previous.Tools {
					if kept.Tool == row.Tool {
						out.Tools = append(out.Tools, kept)
					}
				}
				continue
			}
			out.Tools = append(out.Tools, row)
		}
		pools := []transport.SideDoorsStockPool{}
		for _, row := range fresh.StockPools {
			if row.State == "" {
				for _, kept := range previous.StockPools {
					if kept.Version == row.Version {
						pools = append(pools, kept)
					}
				}
				continue
			}
			pools = append(pools, row)
		}
		out.StockPools = pools
		switch {
		case fresh.At == nil:
		case fresh.At.State != "":
			out.At = fresh.At
		case out.At != nil:
			at := *out.At
			at.Jobs = fresh.At.Jobs
			out.At = &at
		}
		out.SiteCrontabs = fresh.SiteCrontabs
		// Slice C2: what the read can say of the tools' local server; an
		// earlier form is the step's to decide (State "").
		if fresh.DBToolsServer != nil && fresh.DBToolsServer.State != "" {
			out.DBToolsServer = fresh.DBToolsServer
		}
		return out
	}
	return previous
}

// sideDoorsAnswerOlder: the answer's time is before the kept one's (both
// RFC 3339, to the second before the third fix round, to the millisecond
// since); an unreadable time is not older.
func sideDoorsAnswerOlder(fresh, kept string) bool {
	freshAt, err := time.Parse(time.RFC3339Nano, fresh)
	if err != nil {
		return false
	}
	keptAt, err := time.Parse(time.RFC3339Nano, kept)
	if err != nil {
		return false
	}
	return freshAt.Before(keptAt)
}

// sideDoorsToolComponent is the component page of a tool.
func sideDoorsToolComponent(tool string) string {
	if tool == "webmail" {
		return "roundcube"
	}
	return tool
}

var sideDoorsToolNames = map[string]string{
	"webmail":    "Webmail (Roundcube)",
	"phpmyadmin": "phpMyAdmin",
	"phppgadmin": "phpPgAdmin",
}

// sideDoorsProblems turns the recorded answer into Problems now.
func sideDoorsProblems(raw string) []monitoringProblem {
	if raw == "" {
		return nil
	}
	var state transport.SideDoorsState
	if err := json.Unmarshal([]byte(raw), &state); err != nil {
		return nil
	}
	problems := []monitoringProblem{}
	for _, tool := range state.Tools {
		name, known := sideDoorsToolNames[tool.Tool]
		if !known {
			continue
		}
		action := monitoringProblemAction{Kind: "open", To: "/components/" + url.PathEscape(sideDoorsToolComponent(tool.Tool))}
		switch tool.State {
		case transport.SideDoorsToolFailed:
			problems = append(problems, monitoringProblem{
				Key: "tool_account_failed:" + tool.Tool, Kind: "tool_account_failed", Severity: "warning",
				Actor: "administrator", Name: name, Subject: tool.Version, ObservedAt: state.CheckedAt, Action: action,
			})
		case transport.SideDoorsToolOwnerConfig:
			// S4 R1 fix round: an owner's own pool that runs as the web
			// server's account names that pool.
			subject := sideDoorsToolConfPath(tool.Tool)
			if tool.Path != "" {
				subject = tool.Path
			}
			problems = append(problems, monitoringProblem{
				Key: "tool_account_owner_config:" + tool.Tool, Kind: "tool_account_owner_config", Severity: "warning",
				Actor: "server_owner", Name: name, Subject: subject, ObservedAt: state.CheckedAt, Action: action,
			})
		case transport.SideDoorsToolDown:
			// S4 R1 fix round: the tool does not answer as it is configured.
			problems = append(problems, monitoringProblem{
				Key: "tool_down:" + tool.Tool, Kind: "tool_down", Severity: "critical",
				Actor: "administrator", Name: name, Subject: tool.Version, ObservedAt: state.CheckedAt, Action: action,
			})
		}
	}
	for _, pool := range state.StockPools {
		action := monitoringProblemAction{Kind: "open", To: "/components/php-fpm"}
		switch pool.State {
		case transport.SideDoorsStockOwnerChanged:
			problems = append(problems, monitoringProblem{
				Key: "stock_pool_owner_changed:" + pool.Version, Kind: "stock_pool_owner_changed", Severity: "warning",
				Actor: "server_owner", Name: pool.Version, Subject: pool.Path, ObservedAt: state.CheckedAt, Action: action,
			})
		case transport.SideDoorsStockInUse:
			problems = append(problems, monitoringProblem{
				Key: "stock_pool_in_use:" + pool.Version, Kind: "stock_pool_in_use", Severity: "warning",
				Actor: "server_owner", Name: pool.Version, Subject: strings.Join(pool.UsedBy, ", "), ObservedAt: state.CheckedAt, Action: action,
			})
		// S4 R1 fix round: a turn-off that failed, one whose put-back failed
		// too, a pool whose state could not be read, and the owner's undo.
		case transport.SideDoorsStockFailed:
			problems = append(problems, monitoringProblem{
				Key: "stock_pool_failed:" + pool.Version, Kind: "stock_pool_failed", Severity: "warning",
				Actor: "server_owner", Name: pool.Version, Subject: pool.Path, ObservedAt: state.CheckedAt, Action: action,
			})
		case transport.SideDoorsStockNotPutBack:
			problems = append(problems, monitoringProblem{
				Key: "stock_pool_not_put_back:" + pool.Version, Kind: "stock_pool_not_put_back", Severity: "critical",
				Actor: "server_owner", Name: pool.Version, Subject: pool.Path, ObservedAt: state.CheckedAt, Action: action,
			})
		case transport.SideDoorsStockUnknown:
			problems = append(problems, monitoringProblem{
				Key: "stock_pool_unknown:" + pool.Version, Kind: "stock_pool_unknown", Severity: "warning",
				Actor: "server_owner", Name: pool.Version, Subject: pool.Path, ObservedAt: state.CheckedAt, Action: action,
			})
		case transport.SideDoorsStockOwnerRestored:
			problems = append(problems, monitoringProblem{
				Key: "stock_pool_owner_restored:" + pool.Version, Kind: "stock_pool_owner_restored", Severity: "warning",
				Actor: "administrator", Name: pool.Version, Subject: pool.Path, ObservedAt: state.CheckedAt,
				Action: monitoringProblemAction{Kind: "reclose", To: transport.SideDoorsReCloseStockPool},
			})
		}
	}
	if line, ok := dbToolsServerProblem(state.DBToolsServer, state.CheckedAt); ok {
		problems = append(problems, line)
	}
	problems = append(problems, addressBlockProblems(state.AddressBlock, state.CheckedAt)...)
	problems = append(problems, siteViewProblems(state.SiteView, state.CheckedAt)...)
	return problems
}

// addressBlockProblems are the Problems now lines of the address block step
// (10 Dec 2026, the Agent's site_address_block.go): one line kind, one line
// per reason code (11 Dec 2026), each worded by the screen in English and
// Turkish with its own actor and action; the Agent's English detail stays in
// its journal. Units the server's owner changed are kept as they are and
// named (the owner acts); a unit that waits for an operation, a move or the
// panel's update needs nobody (the next check, within about an hour, tries
// again); a verified failure is the administrator's to look at; a unit of an
// earlier generation or without CelikPanel's header is named for what it is.
// Where the block is not written on this host (Off: a resolver inside the
// refused addresses; the note says so), the units whose line could not be
// taken out yet are named in two lines (waits, or a verified failure), and
// (fix round 2) a unit the step may not write that still carries the line
// (the server owner acts) and a unit of an earlier generation that carries it
// (the administrator's sandbox refresh) each in a line of its own. A unit
// systemd could not be asked about now waits, in both directions; a code
// this Panel does not know is one plain line, never dropped and never worded
// as a verified failure. Subject names the unit files or units, for the
// administrator; nothing asks anyone to restart a program.
func addressBlockProblems(block *transport.SideDoorsAddressBlock, checkedAt string) []monitoringProblem {
	if block == nil {
		return nil
	}
	if block.CheckedAt != "" {
		checkedAt = block.CheckedAt
	}
	action := monitoringProblemAction{Kind: "open", To: "/monitoring"}
	var out []monitoringProblem
	line := func(reason, actor, subject, name string, n int) {
		if block.Off {
			// The screen's title for a server where the block is not written.
			name = "off"
		}
		out = append(out, monitoringProblem{
			Key: "site_address_block:" + reason, Kind: "site_address_block", Severity: "warning", Actor: actor,
			Reason: reason, Subject: subject, Name: name, Value: float64(n), ObservedAt: checkedAt, Action: action,
		})
	}
	if len(block.OwnerChanged) > 0 && !block.Off {
		line("owner_changed", "server_owner", strings.Join(block.OwnerChanged, ", "), sitesandbox.AddressBlockLine(), len(block.OwnerChanged))
	}
	byReason := map[string][]string{}
	order := []string{}
	add := func(reason, unit string) {
		if !addressBlockReasonKnown(reason) {
			// Fix round 2 (MINOR 3): a code from a newer Agent is never
			// dropped and never worded as a verified failure: one plain line
			// that holds in both directions.
			reason = "unknown"
			if unit == "" {
				reason = "unknown_run"
			}
		}
		if block.Off && unit != "" {
			// Where the block is not written, a unit whose line could not be
			// taken out yet: it waits, or a verified failure. A whole run's
			// reason keeps its own words (they hold in both directions), and
			// so do the codes that are worded for both (fix round 2).
			switch {
			case reason == transport.AddressBlockOlder:
				reason = "older_off"
			case reason == transport.AddressBlockStillCarries, reason == transport.AddressBlockNotReadNow, reason == "unknown":
			case addressBlockWaitsReason(reason):
				reason = "off_waits"
			default:
				reason = "off_failed"
			}
		}
		if _, seen := byReason[reason]; !seen {
			order = append(order, reason)
			byReason[reason] = []string{}
		}
		if unit != "" {
			byReason[reason] = append(byReason[reason], unit)
		}
	}
	if block.Run != "" {
		// The whole step: no unit is named.
		add(block.Run, "")
	}
	for _, u := range block.Units {
		add(u.Reason, u.Unit)
	}
	for _, reason := range order {
		units := byReason[reason]
		name := ""
		if reason == transport.AddressBlockNoHeader {
			// The server owner adds this line themselves.
			name = sitesandbox.AddressBlockLine()
		}
		line(reason, addressBlockActor(reason), strings.Join(units, ", "), name, max(len(units), 1))
	}
	if block.ReloadFailed != "" {
		reason := "reload"
		if block.Off {
			reason = "reload_off"
		}
		line(reason, "administrator", "systemctl daemon-reload", "", block.Added+block.Removed)
	}
	return out
}

// addressBlockWaitsReason: the code is one that passes by itself (nobody
// acts; the next check tries again).
func addressBlockWaitsReason(reason string) bool {
	switch reason {
	case transport.AddressBlockBusy, transport.AddressBlockInMove, transport.AddressBlockMoveRunning,
		transport.AddressBlockUpdateRunning, transport.AddressBlockUpdateUnknown, transport.AddressBlockNotReadNow:
		return true
	}
	return false
}

// addressBlockReasonKnown: the codes the Agent sends that this Panel words
// (an unknown code from a newer Agent is worded as not known yet, never as
// something it is not).
func addressBlockReasonKnown(reason string) bool {
	switch reason {
	case transport.AddressBlockWriteFailed, transport.AddressBlockReadFailed, transport.AddressBlockUnexpectedForm,
		transport.AddressBlockFolderUnreadable, transport.AddressBlockJournalUnreadable,
		transport.AddressBlockOlder, transport.AddressBlockNoHeader, transport.AddressBlockStillCarries:
		return true
	}
	return addressBlockWaitsReason(reason)
}

// addressBlockActor: who acts on a line. A line that waits by itself is the
// administrator's to read (nobody needs to act, the words say so); a unit
// without CelikPanel's header, and one that still carries the line where the
// block is not written, are the server owner's.
func addressBlockActor(reason string) string {
	if reason == transport.AddressBlockNoHeader || reason == transport.AddressBlockStillCarries {
		return "server_owner"
	}
	return "administrator"
}

// dbToolsServerProblem is the Problems now line of the database tools' local
// server (slice C2): who acts and the one action (Try again runs only that
// sub-step, as at a start). Nothing in it can carry the key: the Agent's
// answer never does. Nobody acts while the step has not run yet: the tools
// work as before (no line).
func dbToolsServerProblem(server *transport.SideDoorsDBToolsServer, checkedAt string) (monitoringProblem, bool) {
	if server == nil {
		return monitoringProblem{}, false
	}
	action := monitoringProblemAction{Kind: "reclose", To: transport.SideDoorsReCloseDBToolsServer}
	line := monitoringProblem{Severity: "warning", Subject: server.Path, Name: server.Detail, ObservedAt: checkedAt, Action: action}
	switch server.State {
	case transport.SideDoorsDBToolsOwnerConfig:
		line.Kind, line.Actor = "dbtools_server_owner_config", "server_owner"
	case transport.SideDoorsDBToolsKeyBad:
		line.Kind, line.Actor, line.Severity = "dbtools_server_key", "server_owner", "critical"
	case transport.SideDoorsDBToolsKeyUnwritten:
		// Third fix round, point 5(a): the key file could not be written.
		line.Kind, line.Actor = "dbtools_server_key_write", "server_owner"
	case transport.SideDoorsDBToolsNginxOwner:
		line.Kind, line.Actor = "dbtools_server_nginx_owner", "server_owner"
	case transport.SideDoorsDBToolsFailed, transport.SideDoorsDBToolsOutOfStep:
		line.Kind, line.Actor = "dbtools_server_failed", "administrator"
	default:
		return monitoringProblem{}, false
	}
	line.Key = line.Kind
	return line, true
}

// sideDoorsToolConfPath is the web server configuration CelikPanel writes
// for a tool (cmd/agent: webmailConfPath, dbToolsConfPath).
func sideDoorsToolConfPath(tool string) string {
	if tool == "webmail" {
		return "/etc/nginx/conf.d/celikpanel-webmail.conf"
	}
	return "/etc/nginx/conf.d/celikpanel-dbtools.conf"
}

// handleSideDoorsReClose is the administrator's explicit "close it again"
// for what the server owner undid (S4 R1 fix round, 21 Nov 2026), on
// /api/v1/metrics/side-doors/reclose, administrator only. POST
// {"target":"at"} or {"target":"stock_pool","version":"8.4"} starts it and
// answers 202 at once; GET says how the last one went. Since the second fix
// round (B4) it does exactly what its confirmation says: only that door, in
// the Agent's own job, run apart from the browser's request, so leaving the
// page neither cancels nor half-does it, and the result is on the screen
// when the page is opened again (the Problems now line goes, or stays with
// Monitoring saying why). A second press while one runs is the same run, not
// a second one. The owner's undo stays recorded until the door is closed
// again, so a cut or refused attempt never arms a later automatic close.
// Sahibin geri aldığını yönetici açıkça yeniden kapatır.
func (p *Panel) handleSideDoorsReClose(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	switch r.Method {
	case http.MethodGet:
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(p.recloseStatus(r.Context()))
		return
	case http.MethodPost:
	default:
		w.Header().Set("Allow", "GET, POST")
		writeClientError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var request struct {
		Target  string `json:"target"`
		Version string `json:"version"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&request); err != nil {
		writeClientError(w, http.StatusBadRequest, "invalid request")
		return
	}
	switch request.Target {
	case transport.SideDoorsReCloseAt, transport.SideDoorsReCloseCron, transport.SideDoorsReCloseLinger, transport.SideDoorsReCloseDBToolsServer, transport.SideDoorsReClosePGLocalAuth:
		request.Version = ""
	case transport.SideDoorsReCloseStockPool:
		if !sideDoorsPHPVersion.MatchString(request.Version) {
			writeClientError(w, http.StatusBadRequest, "invalid PHP version")
			return
		}
	default:
		writeClientError(w, http.StatusBadRequest, "unknown side door")
		return
	}
	// The audit rows are written when it ends; who asked is read now.
	uid, actingAs := auditPerson(r)
	ip, agent := clientIP(r), r.UserAgent()
	if len(agent) > 300 {
		agent = agent[:300]
	}
	details := map[string]any{"target": request.Target, "php": request.Version}
	if c := currentCaller(r); c != nil && c.APIToken != nil {
		details["api_token"] = c.APIToken.label()
	}
	auditDone := auditRecord{UserID: uid, ActingAs: actingAs, ResourceType: "service", IP: ip, UserAgent: agent, Details: auditDetailsText(details)}
	started, running := p.beginSideDoorsReclose(r.Context(), request.Target, request.Version)
	if !started {
		if running.Target == request.Target && running.Version == request.Version {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusAccepted)
			_ = json.NewEncoder(w).Encode(running)
			return
		}
		writeClientError(w, http.StatusConflict, "another close-again is running; wait for it to finish")
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), agentRPCDeploymentTimeout+time.Minute)
		defer cancel()
		response, err := closeSideDoorsThroughAgent(p, ctx, request.Target, request.Version)
		if err != nil && request.Target == transport.SideDoorsReClosePGLocalAuth {
			// Nothing of the server's owner was undone here: the row says
			// what it is about.
			p.auditPGLocalAuth(auditDone, &transport.PostgreSQLLocalAuth{State: transport.PostgreSQLLocalAuthFailed, Detail: auditReason(err.Error()),
				At: time.Now().UTC().Format(time.RFC3339)}, false)
			p.endSideDoorsReclose(context.Background(), false, "", sideDoorsRecloseNotRun, auditReason(err.Error()))
			return
		}
		if err != nil {
			p.recordAudit(auditRecord{UserID: auditDone.UserID, ActingAs: auditDone.ActingAs, Action: "side_doors.reclose.failed:" + request.Target, ResourceType: auditDone.ResourceType, IP: auditDone.IP, UserAgent: auditDone.UserAgent, Details: auditDone.Details})
			p.endSideDoorsReclose(context.Background(), false, "", sideDoorsRecloseNotRun, auditReason(err.Error()))
			return
		}
		p.applySideDoorsAnswer(ctx, response.State)
		if request.Target == transport.SideDoorsReClosePGLocalAuth {
			p.auditPGLocalAuth(auditDone, response.PGLocalAuth, false)
			p.auditPGLocalAuth(auditRecord{}, response.PGLocalAuthChange, true)
			closed, doorState := pgLocalAuthDoor(response.PGLocalAuth, response.PGLocalAuthChange)
			p.endSideDoorsReclose(context.Background(), closed, doorState, "", "")
			return
		}
		closed := sideDoorClosed(response.State, request.Target, request.Version)
		if closed {
			p.recordAudit(auditRecord{UserID: auditDone.UserID, ActingAs: auditDone.ActingAs, Action: "side_doors.reclose:" + request.Target, ResourceType: auditDone.ResourceType, IP: auditDone.IP, UserAgent: auditDone.UserAgent, Details: auditDone.Details})
		} else {
			p.recordAudit(auditRecord{UserID: auditDone.UserID, ActingAs: auditDone.ActingAs, Action: "side_doors.reclose.failed:" + request.Target, ResourceType: auditDone.ResourceType, IP: auditDone.IP, UserAgent: auditDone.UserAgent, Details: auditDone.Details})
		}
		p.endSideDoorsReclose(context.Background(), closed, sideDoorState(response.State, request.Target, request.Version), "", "")
	}()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	_ = json.NewEncoder(w).Encode(sideDoorsRecloseStatus())
}

// sideDoorsReclose is the last "close it again" (one at a time). It is kept
// in panel_settings with its time (S4 R1, third fix round), so the result
// is still there after a Panel restart; one that was running when the Panel
// stopped is said as not known (Unknown), never as closed or as still open.
type sideDoorsReclose struct {
	Target  string `json:"target,omitempty"`
	Version string `json:"version,omitempty"`
	Running bool   `json:"running"`
	Closed  bool   `json:"closed"`
	Unknown bool   `json:"unknown,omitempty"`
	State   string `json:"state,omitempty"`
	// ErrorKind says in which way it failed ("not_run": the step could not
	// run now), for the page's own sentence; Error is the server's own
	// message, quoted after it (fourth fix round).
	ErrorKind string `json:"error_kind,omitempty"`
	Error     string `json:"error,omitempty"`
	At        string `json:"at,omitempty"`
}

const settingSideDoorsReclose = "side_doors_reclose_v1"

var (
	sideDoorsRecloseMu   sync.Mutex
	sideDoorsRecloseLast sideDoorsReclose
	// sideDoorsRecloseLoaded: the kept result was read in this process.
	sideDoorsRecloseLoaded bool
)

func sideDoorsRecloseStatus() sideDoorsReclose {
	sideDoorsRecloseMu.Lock()
	defer sideDoorsRecloseMu.Unlock()
	return sideDoorsRecloseLast
}

// recloseStatus is the last result, read from panel_settings once per
// process.
func (p *Panel) recloseStatus(ctx context.Context) sideDoorsReclose {
	sideDoorsRecloseMu.Lock()
	defer sideDoorsRecloseMu.Unlock()
	p.loadSideDoorsRecloseLocked(ctx)
	return sideDoorsRecloseLast
}

func (p *Panel) loadSideDoorsRecloseLocked(ctx context.Context) {
	if sideDoorsRecloseLoaded {
		return
	}
	sideDoorsRecloseLoaded = true
	raw := p.setting(ctx, settingSideDoorsReclose)
	if raw == "" {
		return
	}
	var kept sideDoorsReclose
	if json.Unmarshal([]byte(raw), &kept) != nil {
		return
	}
	if kept.Running {
		// The Panel stopped while it ran: its end was never seen here.
		kept.Running, kept.Closed, kept.Unknown, kept.ErrorKind, kept.Error = false, false, true, "", ""
		sideDoorsRecloseLast = kept
		p.saveSideDoorsRecloseLocked(ctx)
		return
	}
	sideDoorsRecloseLast = kept
}

func (p *Panel) saveSideDoorsRecloseLocked(ctx context.Context) {
	raw, err := json.Marshal(sideDoorsRecloseLast)
	if err != nil {
		return
	}
	if err := p.setSetting(ctx, settingSideDoorsReclose, string(raw)); err != nil {
		log.Printf("side doors: the close-again result was not kept: %v", err)
	}
}

// beginSideDoorsReclose starts one unless one runs (then it returns that one).
func (p *Panel) beginSideDoorsReclose(ctx context.Context, target, version string) (bool, sideDoorsReclose) {
	sideDoorsRecloseMu.Lock()
	defer sideDoorsRecloseMu.Unlock()
	p.loadSideDoorsRecloseLocked(ctx)
	if sideDoorsRecloseLast.Running {
		return false, sideDoorsRecloseLast
	}
	sideDoorsRecloseLast = sideDoorsReclose{Target: target, Version: version, Running: true, At: time.Now().UTC().Format(time.RFC3339)}
	p.saveSideDoorsRecloseLocked(ctx)
	return true, sideDoorsRecloseLast
}

// sideDoorsRecloseNotRun: the step could not run now (the Agent did not
// answer, or another change held the server).
const sideDoorsRecloseNotRun = "not_run"

func (p *Panel) endSideDoorsReclose(ctx context.Context, closed bool, state, failureKind, failure string) {
	sideDoorsRecloseMu.Lock()
	defer sideDoorsRecloseMu.Unlock()
	sideDoorsRecloseLast.Running, sideDoorsRecloseLast.Closed, sideDoorsRecloseLast.Unknown = false, closed, false
	sideDoorsRecloseLast.State, sideDoorsRecloseLast.ErrorKind, sideDoorsRecloseLast.Error = state, failureKind, failure
	sideDoorsRecloseLast.At = time.Now().UTC().Format(time.RFC3339)
	p.saveSideDoorsRecloseLocked(ctx)
}

var sideDoorsPHPVersion = regexp.MustCompile(`^[0-9]{1,2}\.[0-9]{1,2}$`)

// sideDoorState is the target's state in the step's answer ("" when absent).
func sideDoorState(state *transport.SideDoorsState, target, version string) string {
	if state == nil {
		return ""
	}
	switch target {
	case transport.SideDoorsReCloseAt:
		if state.At == nil {
			return ""
		}
		return state.At.State
	case transport.SideDoorsReCloseCron:
		if state.Cron == nil {
			return ""
		}
		return state.Cron.State
	case transport.SideDoorsReCloseLinger:
		if state.Linger == nil {
			return ""
		}
		return state.Linger.State
	case transport.SideDoorsReCloseDBToolsServer:
		if state.DBToolsServer == nil {
			return ""
		}
		return state.DBToolsServer.State
	}
	for _, pool := range state.StockPools {
		if pool.Version == version {
			return pool.State
		}
	}
	return ""
}

// sideDoorClosed: the target is closed after the step.
func sideDoorClosed(state *transport.SideDoorsState, target, version string) bool {
	// Slice C2: keyed now or already, or nothing to close (an owner's own
	// file is never closed by CelikPanel: third fix round, point 1).
	if target == transport.SideDoorsReCloseDBToolsServer {
		switch sideDoorState(state, target, version) {
		case transport.SideDoorsDBToolsWritten, transport.SideDoorsDBToolsKeyed, transport.SideDoorsDBToolsNoConfig:
			return true
		}
		return false
	}
	switch sideDoorState(state, target, version) {
	case transport.SideDoorsAtWritten, transport.SideDoorsAtCurrent:
		return target == transport.SideDoorsReCloseAt || target == transport.SideDoorsReCloseCron || target == transport.SideDoorsReCloseLinger
	case transport.SideDoorsStockTurnedOff, transport.SideDoorsStockOff:
		return target == transport.SideDoorsReCloseStockPool
	}
	return false
}
