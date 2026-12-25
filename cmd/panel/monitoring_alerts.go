package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/alicelik/celikpanel/internal/languages"
	"github.com/alicelik/celikpanel/internal/mutationpayload"
	"github.com/alicelik/celikpanel/internal/sitesandbox"
	"github.com/alicelik/celikpanel/internal/transport"
)

// Alerts (alpha.127, monitoring stage 3; owner decisions of 5 Nov 2026).
//
// An alert is a "Problems now" item that lasts. Once a minute the sampler
// computes the same list the screens show and keeps one row per problem key
// (monitoring_alerts, migration 065):
//
//   - pending: seen, not yet past the owner's delay (default 10 minutes); a
//     problem that goes away before then never becomes an alert. A problem
//     that already says since when it is there (sustained load, a site down
//     since its first failed check) counts from then.
//   - open: past the delay. While the problem lasts it stays this one row
//     (the key de-duplicates); a problem that comes back within the clear
//     delay is the same alert (hysteresis), and the disk alert clears only
//     under 80 % (5 points under its level).
//   - resolved: the problem has been gone for the clear delay (10 minutes).
//
// A source that could not be checked (Agent unreachable, a reading that
// failed) neither opens nor closes anything: a known alert is kept while it
// is unknown whether it still holds (D-024).
//
// Every alert is shown in the panel (Monitoring, and a line on the
// Dashboard). Email goes only to administrators whose account address is
// confirmed (the account's own confirmation link, My account), through the
// panel's existing mail path (Agent → the server's own Postfix); nothing is
// emailed before an address is confirmed. One email per minute's new alerts,
// at most four an hour, and the same problem again within six hours is not
// emailed twice. A hand-over that fails is recorded on the alert and said in
// the panel; it is never tried again in a loop.
//
// Alerts are optional panel automation (D-022): with the panel stopped there
// are none, so the Monitoring page recommends an outside uptime checker.
//
// Uyarılar: "Şu anki sorunlar"daki kalıcı bir kalem. Gecikme (varsayılan 10
// dakika) geçmeden kalkan sorun uyarı olmaz; sorun sürdükçe tek satır kalır;
// sorun 10 dakika yok olunca kapanır. Kontrol edilemeyen kaynak hiçbir uyarıyı
// açmaz ya da kapatmaz. E-posta yalnız adresi onaylı yöneticilere, panelin
// mevcut posta yoluyla gider; başarısız teslim uyarıda yazılır ve döngüyle
// yeniden denenmez. Panel dururken uyarı yoktur.

const (
	alertDelayDefault   = 10
	alertClearDelay     = 10 * time.Minute
	alertRepeatQuiet    = 6 * time.Hour
	alertMailsPerHour   = 4
	alertDiskClearLevel = problemDiskWarning - 5

	settingAlertDelay      = "monitoring.alerts.delay_minutes"
	settingAlertEmail      = "monitoring.alerts.email"
	settingAlertSiteChecks = "monitoring.sites.check"
)

var alertDelayChoices = []int{5, 10, 15, 30, 60}

type alertSettings struct {
	DelayMinutes int  `json:"delay_minutes"`
	Email        bool `json:"email"`
	SiteChecks   bool `json:"site_checks"`
}

func (p *Panel) alertSettings(ctx context.Context) alertSettings {
	settings := alertSettings{DelayMinutes: alertDelayDefault, Email: true, SiteChecks: true}
	if p == nil || p.db == nil {
		return settings
	}
	if n, err := strconv.Atoi(p.setting(ctx, settingAlertDelay)); err == nil && validAlertDelay(n) {
		settings.DelayMinutes = n
	}
	settings.Email = p.setting(ctx, settingAlertEmail) != "off"
	settings.SiteChecks = p.setting(ctx, settingAlertSiteChecks) != "off"
	return settings
}

func validAlertDelay(n int) bool {
	for _, choice := range alertDelayChoices {
		if n == choice {
			return true
		}
	}
	return false
}

// problemSource is the source whose reading decides a kind.
var problemSource = map[string]string{
	"service_stopped":            "services",
	"service_restarting":         "services",
	"disk_full":                  "disk",
	"cpu_sustained":              "metrics",
	"memory_sustained":           "metrics",
	"certificate_expired":        "certificates",
	"certificate_renewal_failed": "certificates",
	"certificate_expiring":       "certificates",
	"site_down":                  "sites",
	"site_certificate":           "sites",
	"mail_queue_deferred":        "mail_queue",
	"mail_remote":                "mail_remote",
	// 19 Dec 2026: a read of the mail policy that failed keeps the alert.
	"mail_delivery_blocked": "mail_policy",
	// 23 Dec 2026: so does one of the mail virus scan.
	"mail_virus_scan":      "mail_virus",
	"security_updates":     "security_updates",
	"name_overlap":         "names",
	"name_server_reserved": "names",
	"node_port_reserved":   "names",
	// R4a (pg_peer_audit.go): a read that failed keeps the alert.
	"postgresql_role_account": "database_roles",
}

type activeAlert struct {
	id         int64
	key, kind  string
	state      string
	firstSeen  time.Time
	clearSince sql.NullString
}

func parseAlertTime(raw string) (time.Time, bool) {
	at, err := time.Parse(time.RFC3339, raw)
	return at, err == nil
}

// evaluateMonitoringAlerts is the once-a-minute step.
func (p *Panel) evaluateMonitoringAlerts(ctx context.Context, now time.Time) {
	report := p.collectMonitoringProblemsFor(ctx, now, true)
	settings := p.alertSettings(ctx)
	diskPercent := func() (float64, bool) {
		used, total := monitoringReadDisk("/")
		if total == 0 {
			return 0, false
		}
		return float64(used) / float64(total) * 100, true
	}
	if err := applyAlertProblems(ctx, p.db.GetDB(), report, settings, now, diskPercent); err != nil {
		log.Printf("monitoring: alerts could not be updated: %v", err)
		return
	}
	p.sendPendingAlertMail(ctx, now)
}

// applyAlertProblems moves every alert one step with the current list.
func applyAlertProblems(ctx context.Context, db *sql.DB, report monitoringProblemsReport, settings alertSettings,
	now time.Time, diskPercent func() (float64, bool)) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	at := metricsTime(now)
	delay := time.Duration(settings.DelayMinutes) * time.Minute

	active := map[string]activeAlert{}
	rows, err := tx.QueryContext(ctx, `SELECT id, key, kind, state, first_seen, clear_since FROM monitoring_alerts WHERE state IN ('pending', 'open')`)
	if err != nil {
		return err
	}
	for rows.Next() {
		var a activeAlert
		var first string
		if err := rows.Scan(&a.id, &a.key, &a.kind, &a.state, &first, &a.clearSince); err != nil {
			rows.Close()
			return err
		}
		a.firstSeen, _ = parseAlertTime(first)
		active[a.key] = a
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	unknown := map[string]bool{}
	for _, u := range report.Unknown {
		unknown[u.Source] = true
	}

	open := func(id int64, key string) error {
		mail := "none"
		if settings.Email {
			mail = "pending"
			var recent int
			if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM monitoring_alerts WHERE key = ? AND mail_state = 'sent' AND opened_at >= ?`,
				key, metricsTime(now.Add(-alertRepeatQuiet))).Scan(&recent); err != nil {
				return err
			}
			if recent > 0 {
				mail = "suppressed"
			}
		}
		detail := any(nil)
		if mail == "suppressed" {
			detail = "repeat"
		}
		_, err := tx.ExecContext(ctx, `UPDATE monitoring_alerts SET state = 'open', opened_at = ?, mail_state = ?, mail_detail = ? WHERE id = ?`,
			at, mail, detail, id)
		return err
	}

	present := map[string]bool{}
	for _, problem := range report.Problems {
		if present[problem.Key] {
			continue
		}
		present[problem.Key] = true
		first := now
		if since, ok := parseAlertTime(problem.Since); ok && since.Before(now) {
			first = since
		}
		existing, ok := active[problem.Key]
		if !ok {
			result, err := tx.ExecContext(ctx, `
				INSERT INTO monitoring_alerts (key, kind, severity, subject, name, value, state, first_seen, last_seen)
				VALUES (?, ?, ?, ?, ?, ?, 'pending', ?, ?)`,
				problem.Key, problem.Kind, problem.Severity, problem.Subject, problem.Name, problem.Value, metricsTime(first), at)
			if err != nil {
				return err
			}
			id, err := result.LastInsertId()
			if err != nil {
				return err
			}
			existing = activeAlert{id: id, key: problem.Key, kind: problem.Kind, state: "pending", firstSeen: first}
		} else if _, err := tx.ExecContext(ctx, `
			UPDATE monitoring_alerts SET severity = ?, name = ?, value = ?, last_seen = ?, clear_since = NULL WHERE id = ?`,
			problem.Severity, problem.Name, problem.Value, at, existing.id); err != nil {
			return err
		}
		if existing.state == "pending" && now.Sub(existing.firstSeen) >= delay {
			if err := open(existing.id, existing.key); err != nil {
				return err
			}
		}
	}

	for key, alert := range active {
		if present[key] || unknown[problemSource[alert.kind]] {
			// Still there, or not known whether it is: kept as it is.
			continue
		}
		if alert.state == "pending" {
			if _, err := tx.ExecContext(ctx, `DELETE FROM monitoring_alerts WHERE id = ?`, alert.id); err != nil {
				return err
			}
			continue
		}
		if alert.kind == "disk_full" {
			if percent, ok := diskPercent(); ok && percent >= alertDiskClearLevel {
				// Value hysteresis: 84 % after 86 % is the same problem.
				if _, err := tx.ExecContext(ctx, `UPDATE monitoring_alerts SET value = ?, last_seen = ?, clear_since = NULL WHERE id = ?`,
					round1(percent), at, alert.id); err != nil {
					return err
				}
				continue
			}
		}
		if !alert.clearSince.Valid {
			if _, err := tx.ExecContext(ctx, `UPDATE monitoring_alerts SET clear_since = ? WHERE id = ?`, at, alert.id); err != nil {
				return err
			}
			continue
		}
		if since, ok := parseAlertTime(alert.clearSince.String); ok && now.Sub(since) >= alertClearDelay {
			if _, err := tx.ExecContext(ctx, `UPDATE monitoring_alerts SET state = 'resolved', resolved_at = ? WHERE id = ?`, at, alert.id); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}

// backgroundSecurityUpdates is the alert check's view of the waiting updates:
// the cached reading, asked again from the Agent at most once an hour.
var (
	backgroundOSUpdatesMu   sync.Mutex
	backgroundOSUpdatesLast time.Time
)

var backgroundSecurityUpdates = func(p *Panel, now time.Time) osUpdatesSummaryView {
	backgroundOSUpdatesMu.Lock()
	due := backgroundOSUpdatesLast.IsZero() || now.Sub(backgroundOSUpdatesLast) >= time.Hour
	if due {
		backgroundOSUpdatesLast = now
	}
	backgroundOSUpdatesMu.Unlock()
	if due {
		return monitoringSecurityUpdates(p)
	}
	return osUpdatesSummary.peek()
}

// --- Email -------------------------------------------------------------------

// alertMailLog bounds the emails of the last hour in this process.
var alertMailLog struct {
	mu   sync.Mutex
	sent []time.Time
}

func alertMailAllowed(now time.Time) bool {
	alertMailLog.mu.Lock()
	defer alertMailLog.mu.Unlock()
	kept := alertMailLog.sent[:0]
	for _, at := range alertMailLog.sent {
		if now.Sub(at) < time.Hour {
			kept = append(kept, at)
		}
	}
	alertMailLog.sent = kept
	return len(kept) < alertMailsPerHour
}

func noteAlertMail(now time.Time) {
	alertMailLog.mu.Lock()
	alertMailLog.sent = append(alertMailLog.sent, now)
	alertMailLog.mu.Unlock()
}

// confirmedAdministratorAddresses: active administrators whose address is
// confirmed. Nobody else is emailed.
func confirmedAdministratorAddresses(ctx context.Context, db *sql.DB) ([]string, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT trim(email) FROM users
		WHERE role = 'admin' AND COALESCE(NULLIF(account_type, ''), 'account') = 'account'
		  AND COALESCE(NULLIF(status, ''), 'active') = 'active'
		  AND email_verified_at IS NOT NULL AND trim(COALESCE(email, '')) <> ''
		ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var addresses []string
	seen := map[string]bool{}
	for rows.Next() {
		var email string
		if err := rows.Scan(&email); err != nil {
			return nil, err
		}
		canonical, err := mutationpayload.CanonicalContactEmail(email)
		if err != nil || seen[strings.ToLower(canonical)] {
			continue
		}
		seen[strings.ToLower(canonical)] = true
		addresses = append(addresses, canonical)
	}
	return addresses, rows.Err()
}

// alertMailRecipients (alpha.128, G18): the confirmed administrators who
// want email (an alert always needs the administrator's action, so only
// "nothing" leaves one out), each one's extra address, and the
// administrator's extra address for monitoring alerts; without repeats.
// confirmed counts the confirmed administrators before their choice.
func (p *Panel) alertMailRecipients(ctx context.Context, db *sql.DB) ([]alertMailRecipient, int, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT id, trim(email), language FROM users
		WHERE role = 'admin' AND COALESCE(NULLIF(account_type, ''), 'account') = 'account'
		  AND COALESCE(NULLIF(status, ''), 'active') = 'active'
		  AND email_verified_at IS NOT NULL AND trim(COALESCE(email, '')) <> ''
		ORDER BY id`)
	if err != nil {
		return nil, 0, err
	}
	type admin struct {
		id              int
		email, language string
	}
	var admins []admin
	for rows.Next() {
		var a admin
		if err := rows.Scan(&a.id, &a.email, &a.language); err != nil {
			rows.Close()
			return nil, 0, err
		}
		admins = append(admins, a)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	var addresses []alertMailRecipient
	add := func(raw, language string) {
		canonical, err := mutationpayload.CanonicalContactEmail(raw)
		if err != nil {
			return
		}
		for i := range addresses {
			if strings.EqualFold(addresses[i].address, canonical) {
				// An address given twice gets one letter; its owner's
				// language is known when it is an account's own.
				if addresses[i].language == "" {
					addresses[i].language = language
				}
				return
			}
		}
		addresses = append(addresses, alertMailRecipient{address: canonical, language: language})
	}
	confirmed := 0
	for _, a := range admins {
		if _, err := mutationpayload.CanonicalContactEmail(a.email); err != nil {
			continue
		}
		confirmed++
		pref := notificationPreferenceFor(ctx, db, a.id)
		if !pref.mailWanted(true) {
			continue
		}
		add(a.email, languages.Offered(a.language))
		if pref.ExtraEmail != "" {
			add(pref.ExtraEmail, "")
		}
	}
	if extra := p.adminGroupExtraEmail(ctx, notifyGroupMonitoring); extra != "" {
		add(extra, "")
	}
	return addresses, confirmed, nil
}

// alertMailRecipient is one address and the language of its letter ("": both).
type alertMailRecipient struct{ address, language string }

type pendingAlertMail struct {
	id       int64
	kind     string
	severity string
	subject  string
	name     string
	value    float64
}

// sendPendingAlertMail hands this minute's new alerts over as one email.
func (p *Panel) sendPendingAlertMail(ctx context.Context, now time.Time) {
	db := p.db.GetDB()
	rows, err := db.QueryContext(ctx, `
		SELECT id, kind, severity, subject, name, value FROM monitoring_alerts
		WHERE mail_state = 'pending' ORDER BY severity = 'critical' DESC, id LIMIT 50`)
	if err != nil {
		log.Printf("monitoring: pending alert mail could not be read: %v", err)
		return
	}
	var pending []pendingAlertMail
	for rows.Next() {
		var item pendingAlertMail
		if err := rows.Scan(&item.id, &item.kind, &item.severity, &item.subject, &item.name, &item.value); err != nil {
			rows.Close()
			return
		}
		pending = append(pending, item)
	}
	rows.Close()
	if len(pending) == 0 {
		return
	}
	mark := func(state string, detail string) {
		ids := make([]any, 0, len(pending)+2)
		ids = append(ids, state, nullIfEmpty(detail))
		for _, item := range pending {
			ids = append(ids, item.id)
		}
		if _, err := db.ExecContext(ctx, `UPDATE monitoring_alerts SET mail_state = ?, mail_detail = ? WHERE id IN (?`+
			strings.Repeat(`, ?`, len(pending)-1)+`)`, ids...); err != nil {
			log.Printf("monitoring: alert mail state could not be recorded: %v", err)
		}
	}
	recipients, confirmed, err := p.alertMailRecipients(ctx, db)
	if err != nil {
		return
	}
	if len(recipients) == 0 {
		if confirmed > 0 {
			// alpha.128 (G18): every confirmed administrator chose not to
			// receive email; the alert is still in the panel.
			mark("suppressed", "not_wanted")
			return
		}
		mark("not_confirmed", "")
		return
	}
	setup := p.accountMailSetup(ctx)
	if !setup.Available {
		mark("not_available", setup.Reason)
		return
	}
	if !alertMailAllowed(now) {
		mark("suppressed", "hourly_cap")
		return
	}
	sent, failure := 0, ""
	for _, to := range recipients {
		subject, body := alertMailText(to.language, pending, setup.host, setup.baseURL)
		if err := p.sendAccountMail(ctx, setup, to.address, accountMailContent{kind: accountMailAlert, subject: subject, body: body}); err != nil {
			failure = boundedAgentDiagnostic(err.Error())
			continue
		}
		sent++
	}
	noteAlertMail(now)
	if sent == 0 {
		mark("failed", failure)
		return
	}
	mark("sent", "")
}

// alertWords is one alert in plain words, by language: what is wrong and the
// one thing to do.
func alertWords(item pendingAlertMail) languages.Words {
	name, subject := item.name, item.subject
	if name == "" {
		name = subject
	}
	n := strconv.FormatFloat(item.value, 'f', -1, 64)
	switch item.kind {
	case "service_stopped":
		return languages.In("alert.service_stopped", "name", name)
	case "service_restarting":
		return languages.In("alert.service_restarting", "name", name, "n", n)
	case "site_down":
		return languages.In("alert.site_down", "subject", subject)
	case "site_certificate":
		if item.name == "invalid" {
			return languages.In("alert.site_certificate", "subject", subject)
		}
		return languages.In("alert.site_certificate2", "subject", subject, "n", n)
	case "disk_full":
		return languages.In("alert.disk_full", "n", n)
	case "certificate_expired":
		return languages.In("alert.certificate_expired", "subject", subject)
	case "certificate_renewal_failed":
		return languages.In("alert.certificate_renewal_failed", "subject", subject)
	case "certificate_expiring":
		return languages.In("alert.certificate_expiring", "subject", subject, "n", n)
	case "memory_sustained":
		return languages.In("alert.memory_sustained", "n", n)
	case "cpu_sustained":
		return languages.In("alert.cpu_sustained", "n", n)
	case "mail_queue_deferred":
		return languages.In("alert.mail_queue_deferred", "n", n)
	case "mail_virus_scan":
		// 23 Dec 2026 (mail_virus_scan.go).
		return languages.In("alert.mail_virus_scan")
	case "security_updates":
		return languages.In("alert.security_updates", "n", n)
	case "name_overlap":
		return languages.In("alert.name_overlap", "subject", subject, "name", name)
	case "name_server_reserved":
		return languages.In("alert.name_server_reserved", "subject", subject, "name", name)
	case "node_port_reserved":
		return languages.In("alert.node_port_reserved", "subject", subject, "n", n)
	// S4 R1 (side_doors.go).
	case "tool_account_failed":
		return languages.In("alert.tool_account_failed", "name", name)
	case "tool_account_owner_config":
		return languages.In("alert.tool_account_owner_config", "name", name, "subject", subject)
	case "stock_pool_in_use", "stock_pool_owner_changed":
		return languages.In("alert.stock_pool_in_use", "name", name)
	// S4 R1 (side_doors_jobs.go).
	case "site_crontab_outside":
		return languages.In("alert.site_crontab_outside", "n", n, "subject", subject)
	case "site_at_jobs":
		return languages.In("alert.site_at_jobs", "n", n, "subject", subject)
	case "at_allow_lists_sites":
		return languages.In("alert.at_allow_lists_sites", "subject", subject)
	case "at_directory_accounts":
		return languages.In("alert.at_directory_accounts")
	// S4 R1 fix round (side_doors.go, side_doors_jobs.go).
	case "tool_down":
		return languages.In("alert.tool_down", "name", name, "subject", subject)
	case "stock_pool_not_put_back":
		return languages.In("alert.stock_pool_not_put_back", "name", name)
	case "stock_pool_unknown":
		// Second fix round (B10): it may not be readable at all; "still on"
		// is not said.
		return languages.In("alert.stock_pool_unknown", "name", name)
	case "stock_pool_failed":
		return languages.In("alert.stock_pool_failed", "name", name)
	case "stock_pool_owner_restored":
		return languages.In("alert.stock_pool_owner_restored", "name", name)
	case "at_owner_removed":
		return languages.In("alert.at_owner_removed")
	case "site_crontab_unreadable":
		return languages.In("alert.site_crontab_unreadable", "subject", subject)
	case "at_not_closed":
		return languages.In("alert.at_not_closed")
	case "postgresql_databases_open":
		if item.value == 1 {
			// alpha.144 (alpha.143 lab): one database, in the singular.
			return languages.In("alert.postgresql_databases_open", "name", name)
		}
		return languages.In("alert.postgresql_databases_open2", "n", n, "name", name)
	case "postgresql_databases_unreadable":
		// 22 Nov 2026 (B5): item.name names each database with its reason.
		if item.value == 1 {
			return languages.In("alert.postgresql_databases_unreadable", "name", name)
		}
		return languages.In("alert.postgresql_databases_unreadable2", "name", name)
	case "mail_signing":
		if item.name == "port25_variable_own" {
			// 22 Nov 2026 (B4): nothing is signed here; the owner's filters
			// do not reach port 25.
			return languages.In("alert.mail_signing")
		}
		if item.name == "conf_kept_unsigned" {
			// 16 Dec 2026 (bag 1): nothing is signed for another domain;
			// nothing is signed at all. Correction round (review S2): also
			// a file that listens there but has no keys to sign with.
			return languages.In("alert.mail_signing2")
		}
		return languages.In("alert.mail_signing3")
	case "webmail_address_kept":
		// alpha.144: item.subject is the address, item.name CelikPanel's text
		// beside it, or the owner's file when no text lies beside it.
		// alpha.145 (security): no subject: webmail's local server; the
		// branches follow the screen's (second review of PR #357, finding 2).
		if item.subject == "" {
			if !strings.HasSuffix(item.name, ".celikpanel-pending") {
				return languages.In("alert.webmail_address_kept", "name", item.name)
			}
			return languages.In("alert.webmail_address_kept2", "name", item.name)
		}
		if !strings.HasSuffix(item.name, ".celikpanel-pending") {
			return languages.In("alert.webmail_address_kept3", "subject", subject, "name", item.name)
		}
		return languages.In("alert.webmail_address_kept4", "subject", subject, "name", item.name)
	case "webmail_address_refused":
		// alpha.144: item.name is the file nginx's test named ("" when none).
		if item.subject == "" {
			// Second review of PR #357, findings 1, 2 and 6: CelikPanel
			// writes the file at the Agent's start, so the step ends with a
			// restart; without a named file the cause is in the journal.
			if item.name == "" {
				return languages.In("alert.webmail_address_refused")
			}
			return languages.In("alert.webmail_address_refused2", "name", item.name)
		}
		return languages.In("alert.webmail_address_refused3", "subject", subject, "name", item.name)
	case "webmail_address_waiting":
		// 20 Dec 2026: item.subject is the address the panel gives webmail,
		// "" when no usable name was found (webmail_address_auto.go).
		if subject == "" {
			return languages.In("alert.webmail_address_waiting")
		}
		// item.value is 1 when the panel looks again by itself (a waiting
		// state), 0 when it stopped: "finishes by itself" only for the first.
		if item.value != 1 {
			return languages.In("alert.webmail_address_waiting2", "subject", subject)
		}
		return languages.In("alert.webmail_address_waiting3", "subject", subject)
	case "webmail_cannot_send":
		// alpha.145: item.name is CelikPanel's text beside the configuration,
		// or the configuration itself when no text lies beside it; subject
		// "rewrite_failed": CelikPanel's own earlier text whose rewrite did
		// not happen (review of PR #357, finding 2: never a hand edit).
		if item.subject == "rewrite_failed" {
			return languages.In("alert.webmail_cannot_send", "name", item.name)
		}
		if strings.HasSuffix(item.name, ".celikpanel-pending") {
			return languages.In("alert.webmail_cannot_send2", "name", item.name)
		}
		return languages.In("alert.webmail_cannot_send3", "name", item.name, "first", webmailSendingHostLine, "second", webmailSendingOptionsLine)
	case "mail_remote":
		return languages.In("alert.mail_remote", "n", n, "subject", subject)
	case "mail_autoresponder_foreign":
		// 22 Nov 2026 (B3): item.name is the mailbox.
		return languages.In("alert.mail_autoresponder_foreign", "name", item.name)
	// S4 R2a (site_limits_view.go).
	case "site_tasks_repeated":
		return languages.In("alert.site_tasks_repeated", "subject", subject, "n", n)
	case "site_memory_repeated":
		return languages.In("alert.site_memory_repeated", "subject", subject, "n", n)
	case "site_programs_outside":
		// An alert alpha.148 or alpha.149 opened; since alpha.150 the panel
		// moves the sites by itself (D-048).
		return languages.In("alert.site_programs_outside", "n", n, "subject", subject)
	// alpha.150 (site_auto_move.go, D-048).
	case "site_auto_move_failed":
		// Fix round G2: also a site that is outside its limits again.
		return languages.In("alert.site_auto_move_failed", "subject", subject)
	case "site_auto_move_unread":
		// Second review (N2, N3): the words follow the line's reason, as
		// Problems now does (item.name: agent, sites or record).
		switch item.name {
		case "sites":
			return languages.In("alert.site_auto_move_unread")
		case "record":
			return languages.In("alert.site_auto_move_unread2")
		}
		return languages.In("alert.site_auto_move_unread3")
	case "cron_allow_lists_sites":
		return languages.In("alert.cron_allow_lists_sites", "name", name, "subject", subject)
	case "cron_not_closed":
		return languages.In("alert.cron_not_closed")
	case "cron_owner_removed":
		return languages.In("alert.cron_owner_removed")
	case "site_crontab_returned":
		return languages.In("alert.site_crontab_returned", "subject", subject)
	case "site_crontab_by_site":
		return languages.In("alert.site_crontab_by_site", "subject", subject)
	case "site_tasks_held":
		return languages.In("alert.site_tasks_held", "n", n, "subject", subject)
	case "site_address_block":
		// 10 Dec 2026 (side_doors.go addressBlockProblems). Review B, M-8: the
		// reload line's files are already changed; systemd has not read them.
		switch subject {
		case "systemctl daemon-reload":
			return languages.In("alert.site_address_block")
		case "":
			return languages.In("alert.site_address_block2")
		}
		return languages.In("alert.site_address_block3", "subject", subject)
	case "mail_delivery_blocked":
		// 19 Dec 2026 (monitoring_problems.go mailDeliveryProblems).
		// Subject is the read's code (transport.MailPolicyBlocked*).
		if subject == transport.MailPolicyBlockedFileLimitInvalid {
			return languages.In("alert.mail_delivery_blocked")
		}
		return languages.In("alert.mail_delivery_blocked2")
	case "site_view":
		// R4b (site_view_problems.go): only its critical lines become alerts:
		// a unit restarted with the view that does not run, and (R7 second fix
		// round) the server's own account files covered during the repair.
		switch item.name {
		case "server_files_put_right":
			return languages.In("alert.site_view", "subject", subject)
		case "server_files_covered":
			return languages.In("alert.site_view2", "subject", subject)
		}
		return languages.In("alert.site_view3", "subject", subject)
	case "site_user_manager_open":
		return languages.In("alert.site_user_manager_open", "subject", subject)
	case "site_lingering":
		return languages.In("alert.site_lingering", "subject", subject)
	case "linger_owner_removed":
		return languages.In("alert.linger_owner_removed")
	case "linger_not_closed":
		return languages.In("alert.linger_not_closed")
	case "site_limits_unsupported":
		return languages.In("alert.site_limits_unsupported", "subject", subject)
	case "site_limits_unapplied":
		// alpha.149 (lab O3; fix round F9): each site by its own reason; only
		// the sites known to lack the limits are said to keep the earlier ones.
		lacking, unknown := siteLimitApplyCounts(item.name, int(item.value))
		key := "alert.site_limits_unapplied.both"
		switch {
		case lacking == 0:
			key = "alert.site_limits_unapplied.unknown"
		case unknown == 0:
			key = "alert.site_limits_unapplied.lacking"
		}
		return languages.Each(func(language string) string {
			sites := func(k int) string {
				if k == 1 {
					return languages.Text(language, "alert.site_limits_unapplied.site")
				}
				return languages.Text(language, "alert.site_limits_unapplied.sites", "n", strconv.Itoa(k))
			}
			return languages.Text(language, key, "subject", subject, "lacking", sites(lacking), "unknown", sites(unknown))
		})
	case "database_limits_unapplied":
		// alpha.149: item.name is the kind of outcome, item.subject the first users.
		// alpha.149 (review of PR #370, findings 7 and 17): worded by what is
		// actually known.
		switch item.name {
		case dbLimitAgent:
			return languages.In("alert.database_limits_unapplied", "n", n, "subject", subject)
		case dbLimitPrerequisite:
			return languages.In("alert.database_limits_unapplied2", "n", n, "subject", subject)
		case dbLimitConnection:
			return languages.In("alert.database_limits_unapplied3", "n", n, "subject", subject)
		case dbLimitRefused:
			return languages.In("alert.database_limits_unapplied4", "n", n, "subject", subject)
		case dbLimitUnknown:
			return languages.In("alert.database_limits_unapplied5", "n", n, "subject", subject)
		}
		return languages.In("alert.database_limits_unapplied6", "n", n, "subject", subject)
	case "site_move_kept":
		if item.name != "" {
			// alpha.149 (lab D6): item.name names the programs that were put
			// back with their earlier file but do not run.
			return languages.In("alert.site_move_kept", "subject", subject, "name", item.name)
		}
		return languages.In("alert.site_move_kept2", "subject", subject)
	case "site_memory_default":
		return languages.In("alert.site_memory_default")
	case "disk_limits_counted":
		return languages.In("alert.disk_limits_counted")
	case "service_operation_unsettled":
		// alpha.145 lab, D1: the panel's web process restarts; its start
		// records what the change did.
		return languages.In("alert.service_operation_unsettled")
	// alpha.151 (database_remote_filter_timer.go): item.subject is the timer file.
	case "database_remote_filter_timer":
		return languages.In("alert.database_remote_filter_timer", "subject", subject)
	// alpha.151 fix round (database_remote_filter_timer.go): CelikPanel could
	// not correct its own earlier timer, or the file cannot be read.
	case "database_remote_filter_timer_uncorrected":
		return languages.In("alert.database_remote_filter_timer_uncorrected", "subject", subject)
	case "database_remote_filter_timer_unreadable":
		// Second fix round (review finding 4a): what cannot be read may be
		// one of the timer's drop-in files; the journal names the path.
		return languages.In("alert.database_remote_filter_timer_unreadable", "subject", subject)
	// Slice B1 (dbtool_listener.go): the database tools' port 1924.
	case "dbtools_port_panel":
		return languages.In("alert.dbtools_port_panel")
	case "dbtools_port_site":
		return languages.In("alert.dbtools_port_site", "subject", subject)
	case "dbtools_port_other":
		return languages.In("alert.dbtools_port_other")
	case "dbtools_port_unchecked":
		return languages.In("alert.dbtools_port_unchecked")
	case "dbtools_firewall":
		return languages.In("alert.dbtools_firewall")
	// R4a (site_reach.go): what websites may reach on this server.
	case "reach_not_installed":
		// Fix round 9 (lab D5): loaded, but the panel has no record of it.
		if item.name == "loaded" {
			why := ""
			if subject != "" {
				why = " (" + subject + ")"
			}
			return languages.In("alert.reach_not_installed.loaded", "why", why)
		}
		return languages.In("alert.reach_not_installed", "subject", subject)
	case "reach_not_run":
		return languages.In("alert.reach_not_run")
	case "reach_unsupported":
		// Fix round 7: no nftables on this server; nothing puts the table in place by itself until
		// Try again or the panel's next start.
		return languages.In("alert.reach_unsupported")
	case "reach_not_in_place":
		// Fix round 8: the table is not in place after the step after the start
		// ended, and no error of an attempt is known; nothing puts it in place
		// by itself before the panel's next start.
		return languages.In("alert.reach_not_in_place")
	case "reach_missing":
		// Third fix round (N-M8): the guard's timer is not enabled, so nothing loads it again by itself.
		if item.name == "guard_off" {
			return languages.In("alert.reach_missing")
		}
		return languages.In("alert.reach_missing2")
	case "reach_not_loadable":
		return languages.In("alert.reach_not_loadable", "name", name, "subject", subject)
	case "reach_turned_off", "reach_off_loaded":
		// Third fix round (N-M6): a masked unit or timer; Turn on again does
		// nothing until it is unmasked.
		if item.name == "masked" {
			return languages.In("alert.reach_turned_off", "subject", subject)
		}
		if item.kind == "reach_off_loaded" {
			return languages.In("alert.reach_turned_off2", "command", reachOffCommand)
		}
		if item.name == "unit_removed" {
			return languages.In("alert.reach_turned_off3")
		}
		return languages.In("alert.reach_turned_off4", "command", reachOnCommand)
	case "reach_kept_sets_missing":
		return languages.In("alert.reach_kept_sets_missing", "subject", subject, "name", item.name)
	case "reach_start_refused":
		return languages.In("alert.reach_start_refused", "subject", subject, "name", item.name)
	case "reach_seen":
		return languages.In("alert.reach_seen", "subject", subject)
	case "reach_seen_more":
		return languages.In("alert.reach_seen_more", "n", n)
	case "reach_seen_scan":
		return languages.In("alert.reach_seen_scan", "subject", subject, "n", n)
	// Fifth fix round (S-2): the local port range starts at or below a fixed
	// closed port (n: its first port; subject: those ports; name: the
	// highest fixed closed port - numbers of the product's list and the
	// kernel's file only).
	case "reach_local_range_low":
		return languages.In("alert.reach_local_range_low", "n", n, "subject", subject, "name", item.name)
	// Fifth fix round (S-5): a list of refused attempts nearly full.
	case "reach_seen_full":
		return languages.In("alert.reach_seen_full", "name", item.name, "limit", fmt.Sprint(sitesandbox.ReachSeenSize), "n", n, "subject", subject)
	case "reach_owner_entry_unused":
		return languages.In("alert.reach_owner_entry_unused", "subject", subject, "n", n, "name", item.name)
	case "reach_file_changed":
		return languages.In("alert.reach_file_changed", "subject", subject, "name", name)
	case "reach_owner_file_broken":
		return languages.In("alert.reach_owner_file_broken", "subject", subject, "name", item.name)
	// Second boundary review S-1: tcp_syncookies is 2.
	case "reach_syncookies_always":
		return languages.In("alert.reach_syncookies_always")
	// Second boundary review S-4, S-5, S-6.
	case "reach_web_account":
		return languages.In("alert.reach_web_account", "subject", subject)
	case "reach_wide_listen":
		return languages.In("alert.reach_wide_listen", "subject", subject, "n", n)
	case "reach_low_port_start":
		return languages.In("alert.reach_low_port_start", "n", n)
	case "reach_entry_failed":
		return languages.In("alert.reach_entry_failed", "subject", subject)
	// Third fix round (N-S2): the second kind of "entry failed".
	case "reach_ports_unproven":
		return languages.In("alert.reach_ports_unproven", "subject", subject)
	case "site_php_stopped":
		// R3a part 5: name is the site's own PHP service (celikphp-<id>).
		return languages.In("alert.site_php_stopped", "subject", subject, "name", item.name)
	case "site_php_socket_unsafe":
		// R3a fix round: name is the site's own PHP service (celikphp-<id>).
		// Second fix round (N-B1): the socket the web server uses is published
		// by root only after its check. Third fix round (S3, SF-2): Apply
		// restarts such a running service once and checks it again.
		return languages.In("alert.site_php_socket_unsafe", "subject", subject, "name", item.name)
	case "site_php_socket_earlier":
		// R3a second fix round (N-B1): name is the site's own PHP service.
		return languages.In("alert.site_php_socket_earlier", "subject", subject, "name", item.name)
	case "site_php_owner_file":
		if strings.HasSuffix(item.name, ".service.d") || strings.HasSuffix(item.name, ".conf") {
			// R3a third fix round (S4): name is the owner's drop-ins of the
			// site's own PHP service (fourth fix round, minors 4 and 5: the
			// drop-in files, named only while the site's limits are not
			// confirmed with them; an earlier build named the folder). Fifth
			// fix round (SF-b): the name starts with what failed, when the
			// Agent said it; the files are present and may be the cause.
			why, files := sitePHPDropInLineParts(item.name)
			return languages.Each(func(language string) string {
				if why != "" {
					failed := " " + languages.Text(language, "alert.site_php_owner_file.whatFailed", "why", why)
					return languages.Text(language, "alert.site_php_owner_file.dropIns", "subject", subject, "why", failed, "files", files)
				}
				return languages.Text(language, "alert.site_php_owner_file.dropIns", "subject", subject, "why", "", "files", files)
			})
		}
		// R3a fix round (L-S2): name is the site's own PHP service.
		return languages.In("alert.site_php_owner_file", "subject", subject, "name", item.name)
	// Slice C2: the database tools' local server (side_doors.go).
	case "dbtools_server_key":
		return languages.In("alert.dbtools_server_key")
	case "dbtools_server_key_write":
		return languages.In("alert.dbtools_server_key_write")
	case "dbtools_server_owner_config":
		return languages.In("alert.dbtools_server_owner_config")
	case "dbtools_server_nginx_owner":
		return languages.In("alert.dbtools_server_nginx_owner")
	case "dbtools_server_failed":
		return languages.In("alert.dbtools_server_failed")
	// R4a (pg_peer_audit.go): subject is the site, item.name its account.
	// Only the critical kinds reach an alert (review S1): CelikPanel's own
	// database account, or another customer's user.
	case "postgresql_role_account":
		if item.name == transport.DatabaseAdminAccountName {
			return languages.In("alert.postgresql_role_account", "subject", subject, "name", item.name)
		}
		return languages.In("alert.postgresql_role_account2", "subject", subject, "name", item.name)
	// The VPN's filter (vpn_forward_filter.go): subject is the line to add,
	// empty when it could not be known.
	case "vpn_forward_owner_changed":
		if item.name != "" {
			// Second fix round: the running rules were changed on the server
			// (name is the command that shows them); they may limit or not.
			return languages.In("alert.vpn_forward_owner_changed")
		}
		return languages.In("alert.vpn_forward_owner_changed2")
	case "vpn_forward_removed":
		return languages.In("alert.vpn_forward_removed")
	case "vpn_forward_failed":
		if subject == "" {
			return languages.In("alert.vpn_forward_failed")
		}
		return languages.In("alert.vpn_forward_failed2")
	case "vpn_forward_unloaded":
		// alpha.165: the e-mail goes only after the line outlasted the alert
		// delay, so it never says the rules come back within a time. One text
		// per group of the VPN rules guard's state (name guard_<state>): the
		// guard is on but has not put them back, or nothing on this server
		// put them back by itself (the guard is not working, not in place, or
		// not known). Monitoring's line says which state it is.
		if item.name == "guard_"+transport.VPNRulesGuardOn {
			return languages.In("alert.vpn_forward_unloaded")
		}
		return languages.In("alert.vpn_forward_unloaded2")
	case "vpn_forward_unknown":
		if item.name != "" {
			// Second fix round: the Agent cannot read its own record of the
			// line (name is its words), so it changed nothing.
			return languages.In("alert.vpn_forward_unknown")
		}
		if subject == "" {
			return languages.In("alert.vpn_forward_unknown2")
		}
		return languages.In("alert.vpn_forward_unknown3")
	default:
		return languages.In("alert.other")
	}
}

// A subject longer than this ends after a whole word (Chinese has no spaces: there
// after any of its characters); the letter says it all.
const alertSubjectLetters = 160

func shortSubject(subject string) string {
	letters := []rune(subject)
	if len(letters) <= alertSubjectLetters {
		return subject
	}
	cut := alertSubjectLetters - 3
	end := cut
	for end > 0 && !unicode.IsSpace(letters[end]) && !unicode.Is(unicode.Han, letters[end-1]) {
		end--
	}
	if end == 0 {
		end = cut // one word that long: between two of its letters
	}
	return strings.TrimRightFunc(string(letters[:end]), func(r rune) bool {
		return unicode.IsSpace(r) || strings.ContainsRune(",;:.(-–—，；：。、（“", r)
	}) + "..."
}

// alertMailText is the alerts' email in one language, or in English and Turkish
// for a reader whose language is not known ("").
func alertMailText(language string, items []pendingAlertMail, host, baseURL string) (string, string) {
	var subject string
	switch {
	case language != "" && len(items) > 1:
		subject = languages.Text(language, "alert.mail.subjectMany", "n", strconv.Itoa(len(items)), "host", host)
	case language != "":
		subject = shortSubject(languages.Text(language, "alert.mail.subject", "host", host, "alert", strings.TrimSuffix(strings.TrimSuffix(alertWords(items[0]).Of(language), "."), "。")))
	case len(items) > 1:
		subject = fmt.Sprintf("CelikPanel: %d alerts on %s / %d uyarı", len(items), host, len(items))
	default:
		subject = shortSubject("CelikPanel alert on " + host + " / uyarı: " + strings.TrimSuffix(alertWords(items[0])["en"], "."))
	}
	return subject, inReaderLanguage(language, "\n\n", func(language string) string {
		var b strings.Builder
		for _, item := range items {
			b.WriteString("- " + alertWords(item).Of(language) + "\n")
		}
		b.WriteString("\n" + languages.Text(language, "alert.mail.open", "link", baseURL+"/monitoring") + "\n")
		b.WriteString(languages.Text(language, "alert.mail.why", "host", host))
		return b.String()
	}) + "\n"
}

// --- Handlers ----------------------------------------------------------------

type alertView struct {
	ID         int64   `json:"id"`
	Key        string  `json:"key"`
	Kind       string  `json:"kind"`
	Severity   string  `json:"severity"`
	Subject    string  `json:"subject,omitempty"`
	Name       string  `json:"name,omitempty"`
	Value      float64 `json:"value"`
	State      string  `json:"state"`
	FirstSeen  string  `json:"first_seen"`
	OpenedAt   string  `json:"opened_at"`
	LastSeen   string  `json:"last_seen"`
	ResolvedAt string  `json:"resolved_at,omitempty"`
	MailState  string  `json:"mail_state"`
	MailDetail string  `json:"mail_detail,omitempty"`
	Seen       bool    `json:"seen"`
}

type alertEmailState struct {
	// Confirmed is how many administrators would receive an email.
	Confirmed int `json:"confirmed"`
	// The caller's own address.
	OwnSet      bool              `json:"own_set"`
	OwnVerified bool              `json:"own_verified"`
	Mail        accountMailStatus `json:"mail"`
}

type alertsReport struct {
	Settings alertSettings   `json:"settings"`
	Choices  []int           `json:"delay_choices"`
	Email    alertEmailState `json:"email"`
	Alerts   []alertView     `json:"alerts"`
	Unseen   int             `json:"unseen"`
}

func readAlerts(ctx context.Context, db *sql.DB) ([]alertView, int, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT id, key, kind, severity, subject, name, value, state, first_seen, opened_at, last_seen,
		       COALESCE(resolved_at, ''), mail_state, COALESCE(mail_detail, ''), seen_at IS NOT NULL
		FROM monitoring_alerts WHERE state IN ('open', 'resolved')
		ORDER BY state = 'resolved', opened_at DESC, id DESC LIMIT 50`)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	alerts := []alertView{}
	unseen := 0
	for rows.Next() {
		var a alertView
		if err := rows.Scan(&a.ID, &a.Key, &a.Kind, &a.Severity, &a.Subject, &a.Name, &a.Value, &a.State, &a.FirstSeen,
			&a.OpenedAt, &a.LastSeen, &a.ResolvedAt, &a.MailState, &a.MailDetail, &a.Seen); err != nil {
			return nil, 0, err
		}
		if !a.Seen {
			unseen++
		}
		alerts = append(alerts, a)
	}
	return alerts, unseen, rows.Err()
}

func (p *Panel) handleMonitoringAlerts(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		writeClientError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	db := p.db.GetDB()
	alerts, unseen, err := readAlerts(r.Context(), db)
	if err != nil {
		writeServerError(w, err)
		return
	}
	recipients, err := confirmedAdministratorAddresses(r.Context(), db)
	if err != nil {
		writeServerError(w, err)
		return
	}
	email := alertEmailState{Confirmed: len(recipients), Mail: p.accountMailSetup(r.Context()).accountMailStatus}
	if caller := currentCaller(r); caller != nil && caller.ID > 0 {
		var address string
		var verified sql.NullString
		if err := db.QueryRowContext(r.Context(), `SELECT COALESCE(email, ''), email_verified_at FROM users WHERE id = ?`, caller.ID).
			Scan(&address, &verified); err == nil {
			email.OwnSet, email.OwnVerified = strings.TrimSpace(address) != "", verified.Valid
		}
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(alertsReport{
		Settings: p.alertSettings(r.Context()), Choices: alertDelayChoices, Email: email, Alerts: alerts, Unseen: unseen,
	})
}

const (
	errCodeAlertSettingsInvalid = "monitoring_alert_settings_invalid"
	alertSettingsInvalidMessage = "These alert settings could not be read, so nothing was changed. Reload the page and choose again."
)

// handleMonitoringAlertSettings: PUT the three settings; the answer is the
// stored settings. Saving the same values again changes nothing.
func (p *Panel) handleMonitoringAlertSettings(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != http.MethodPut {
		w.Header().Set("Allow", http.MethodPut)
		writeClientError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var req struct {
		DelayMinutes *int  `json:"delay_minutes"`
		Email        *bool `json:"email"`
		SiteChecks   *bool `json:"site_checks"`
	}
	decoder := json.NewDecoder(io.LimitReader(r.Body, 4<<10))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil || req.DelayMinutes == nil || req.Email == nil || req.SiteChecks == nil ||
		!validAlertDelay(*req.DelayMinutes) {
		writeCodedError(w, http.StatusBadRequest, errCodeAlertSettingsInvalid, alertSettingsInvalidMessage, "")
		return
	}
	onOff := func(v bool) string {
		if v {
			return "on"
		}
		return "off"
	}
	for key, value := range map[string]string{
		settingAlertDelay:      strconv.Itoa(*req.DelayMinutes),
		settingAlertEmail:      onOff(*req.Email),
		settingAlertSiteChecks: onOff(*req.SiteChecks),
	} {
		if err := p.setSetting(r.Context(), key, value); err != nil {
			writeServerError(w, err)
			return
		}
	}
	if !*req.SiteChecks {
		// No checks, no stale results that would read as current.
		_, _ = p.db.GetDB().ExecContext(r.Context(), `DELETE FROM site_uptime`)
	}
	p.audit(r, "monitoring.alerts.settings", "settings", 0)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(p.alertSettings(r.Context()))
}

// handleMonitoringAlertsSeen: POST marks every listed alert as seen (the
// list's own "Mark as seen"). Repeating it changes nothing.
func (p *Panel) handleMonitoringAlertsSeen(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writeClientError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if _, err := p.db.GetDB().ExecContext(r.Context(),
		`UPDATE monitoring_alerts SET seen_at = ? WHERE seen_at IS NULL AND state IN ('open', 'resolved')`, metricsTime(time.Now())); err != nil {
		writeServerError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]bool{"seen": true})
}
