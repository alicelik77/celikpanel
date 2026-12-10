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

	"github.com/alicelik/celikpanel/internal/mutationpayload"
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
	"security_updates":           "security_updates",
	"name_overlap":               "names",
	"name_server_reserved":       "names",
	"node_port_reserved":         "names",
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
func (p *Panel) alertMailRecipients(ctx context.Context, db *sql.DB) ([]string, int, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT id, trim(email) FROM users
		WHERE role = 'admin' AND COALESCE(NULLIF(account_type, ''), 'account') = 'account'
		  AND COALESCE(NULLIF(status, ''), 'active') = 'active'
		  AND email_verified_at IS NOT NULL AND trim(COALESCE(email, '')) <> ''
		ORDER BY id`)
	if err != nil {
		return nil, 0, err
	}
	type admin struct {
		id    int
		email string
	}
	var admins []admin
	for rows.Next() {
		var a admin
		if err := rows.Scan(&a.id, &a.email); err != nil {
			rows.Close()
			return nil, 0, err
		}
		admins = append(admins, a)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	var addresses []string
	seen := map[string]bool{}
	add := func(raw string) {
		canonical, err := mutationpayload.CanonicalContactEmail(raw)
		if err != nil || seen[strings.ToLower(canonical)] {
			return
		}
		seen[strings.ToLower(canonical)] = true
		addresses = append(addresses, canonical)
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
		add(a.email)
		if pref.ExtraEmail != "" {
			add(pref.ExtraEmail)
		}
	}
	if extra := p.adminGroupExtraEmail(ctx, notifyGroupMonitoring); extra != "" {
		add(extra)
	}
	return addresses, confirmed, nil
}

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
	subject, body := alertMailText(pending, setup.host, setup.baseURL)
	sent, failure := 0, ""
	for _, to := range recipients {
		if err := p.sendAccountMail(ctx, setup, to, accountMailContent{kind: accountMailAlert, subject: subject, body: body}); err != nil {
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

// alertLine is one alert in plain English and Turkish: what is wrong and the
// one thing to do.
func alertLine(item pendingAlertMail) (string, string) {
	name, subject := item.name, item.subject
	if name == "" {
		name = subject
	}
	n := strconv.FormatFloat(item.value, 'f', -1, 64)
	switch item.kind {
	case "service_stopped":
		return fmt.Sprintf("The service %s is not running. Open Monitoring and press Start; if it stops again, its log on the component page says why.", name),
			fmt.Sprintf("%s hizmeti çalışmıyor. İzleme'yi açıp Başlat'a basın; yine durursa bileşen sayfasındaki günlük nedenini söyler.", name)
	case "service_restarting":
		return fmt.Sprintf("The service %s was restarted %s times in the last hour: it keeps failing and coming back. Read its log on the component page.", name, n),
			fmt.Sprintf("%s hizmeti son bir saatte %s kez yeniden başlatıldı: durup yeniden açılıyor. Bileşen sayfasındaki günlüğünü okuyun.", name, n)
	case "site_down":
		return fmt.Sprintf("The website %s does not answer from this server. Check that the web server and PHP are running (Monitoring), then open the site.", subject),
			fmt.Sprintf("%s web sitesi bu sunucudan yanıt vermiyor. Web sunucusu ve PHP'nin çalıştığını İzleme'de denetleyin, sonra siteyi açın.", subject)
	case "site_certificate":
		if item.name == "invalid" {
			return fmt.Sprintf("The certificate the website %s serves is not valid for its name or has expired. Open the domain's SSL tab and issue or renew it.", subject),
				fmt.Sprintf("%s web sitesinin sunduğu sertifika bu ad için geçerli değil ya da süresi dolmuş. Alan adının SSL sekmesinden yeniden alın ya da yenileyin.", subject)
		}
		return fmt.Sprintf("The certificate the website %s serves expires in %s days. Open the domain's SSL tab and renew it.", subject, n),
			fmt.Sprintf("%s web sitesinin sunduğu sertifikanın süresi %s gün içinde doluyor. Alan adının SSL sekmesinden yenileyin.", subject, n)
	case "disk_full":
		return fmt.Sprintf("The disk is %s%% full. Remove old backups, logs or files that are no longer needed; Maintenance → What deletions left shows what deleted domains and mailboxes left, which can be deleted now.", n),
			fmt.Sprintf("Disk %%%s dolu. Gerekmeyen eski yedekleri, günlükleri ya da dosyaları silin; Bakım → Silmelerden kalanlar, silinen alan adlarından ve posta kutularından kalanları gösterir, bunlar şimdi silinebilir.", n)
	case "certificate_expired":
		return fmt.Sprintf("The certificate of %s has expired; visitors see a warning. Open the domain's SSL tab and renew it.", subject),
			fmt.Sprintf("%s sertifikasının süresi doldu; ziyaretçiler uyarı görüyor. Alan adının SSL sekmesinden yenileyin.", subject)
	case "certificate_renewal_failed":
		return fmt.Sprintf("The certificate of %s could not be renewed. Open the domain's SSL tab: it says why and how to renew it.", subject),
			fmt.Sprintf("%s sertifikası yenilenemedi. Alan adının SSL sekmesi nedenini ve nasıl yenileneceğini söyler.", subject)
	case "certificate_expiring":
		return fmt.Sprintf("The certificate of %s expires in %s days. Open the domain's SSL tab and renew it.", subject, n),
			fmt.Sprintf("%s sertifikasının süresi %s gün içinde doluyor. Alan adının SSL sekmesinden yenileyin.", subject, n)
	case "memory_sustained":
		return fmt.Sprintf("Memory use has been at %s%% or more for over 10 minutes. Monitoring shows the busiest processes at that time.", n),
			fmt.Sprintf("Bellek kullanımı 10 dakikadan uzun süredir %%%s ya da üstünde. İzleme o andaki en yoğun işlemleri gösterir.", n)
	case "cpu_sustained":
		return fmt.Sprintf("The processor has been at %s%% or more for over 10 minutes. Monitoring shows the busiest processes at that time.", n),
			fmt.Sprintf("İşlemci 10 dakikadan uzun süredir %%%s ya da üstünde. İzleme o andaki en yoğun işlemleri gösterir.", n)
	case "mail_queue_deferred":
		return fmt.Sprintf("%s messages are waiting in the mail queue. Open the mail queue to see why they are deferred.", n),
			fmt.Sprintf("Posta kuyruğunda bekleyen %s ileti var. Neden ertelendiklerini posta kuyruğunda görün.", n)
	case "security_updates":
		return fmt.Sprintf("%s security updates are waiting. Install them under System updates.", n),
			fmt.Sprintf("%s güvenlik güncellemesi bekliyor. Sistem güncellemeleri'nden kurun.", n)
	case "name_overlap":
		return fmt.Sprintf("The domain %s meets %s, a name of another account: remove one of them, or transfer the subscription that holds %s to the account that holds %s. Open the domain in Domains.", subject, name, subject, name),
			fmt.Sprintf("%s alan adı, başka bir hesabın adı olan %s ile çakışıyor: birini kaldırın ya da %s adını tutan aboneliği %s adını tutan hesaba devredin. Alan adını Alan adları'nda açın.", subject, name, subject, name)
	case "name_server_reserved":
		return fmt.Sprintf("The domain %s meets %s, one of this server's own names, and belongs to a customer or reseller: only an administrator's own subscription holds it. Unless that account truly may, remove it. Open the domain in Domains.", subject, name),
			fmt.Sprintf("%s alan adı, bu sunucunun kendi adlarından %s ile çakışıyor ve bir müşteriye ya da bayiye ait: bu adı yalnız bir yöneticinin kendi aboneliği tutar. O hesabın tutması gerçekten gerekmiyorsa kaldırın. Alan adını Alan adları'nda açın.", subject, name)
	case "node_port_reserved":
		return fmt.Sprintf("The Node.js site %s sends its visitors to port %s, which a service of this server uses. Open the domain and save its Node.js settings again: the site gets a free port, and its program must listen on that port.", subject, n),
			fmt.Sprintf("%s Node.js sitesi ziyaretçilerini bu sunucunun bir hizmetinin kullandığı %s numaralı porta gönderiyor. Alan adını açıp Node.js ayarlarını yeniden kaydedin: site boş bir port alır; programı o portu dinlemelidir.", subject, n)
	// S4 R1 (side_doors.go).
	case "tool_account_failed":
		return fmt.Sprintf("%s still runs under the web server's account, which can read every site. Open it under Components and choose its PHP version again to move it to its own account.", name),
			fmt.Sprintf("%s hâlâ her siteyi okuyabilen web sunucusu hesabıyla çalışıyor. Bileşenler'de açıp PHP sürümünü yeniden seçerek kendi hesabına taşıyın.", name)
	case "tool_account_owner_config":
		return fmt.Sprintf("%s still runs under the web server's account because %s was changed on the server; CelikPanel keeps it.", name, subject),
			fmt.Sprintf("%s, %s sunucuda değiştirildiği için hâlâ web sunucusu hesabıyla çalışıyor; CelikPanel dosyayı korur.", name, subject)
	case "stock_pool_in_use", "stock_pool_owner_changed":
		return fmt.Sprintf("The distribution's PHP %s pool, which runs as the web server's account, is kept on: Monitoring says why.", name),
			fmt.Sprintf("Web sunucusu hesabıyla çalışan dağıtımın PHP %s havuzu açık bırakıldı; nedeni İzleme'de.", name)
	// S4 R1 (side_doors_jobs.go).
	case "site_crontab_outside":
		return fmt.Sprintf("%s scheduled task lines were added outside CelikPanel (%s); the sites' task limits were not checked for them. Each site's Scheduled tasks list marks them.", n, subject),
			fmt.Sprintf("CelikPanel dışında %s zamanlanmış görev satırı eklendi (%s); sitelerin görev sınırları onlar için denetlenmedi. Her sitenin Zamanlanmış görevler listesi onları işaretler.", n, subject)
	case "site_at_jobs":
		return fmt.Sprintf("%s at jobs of website accounts, made outside CelikPanel, are waiting to run: %s. Monitoring says how to remove them.", n, subject),
			fmt.Sprintf("Web sitesi hesaplarının CelikPanel dışında kurulmuş %s at işi çalışmayı bekliyor: %s. Nasıl kaldırılacağı İzleme'de.", n, subject)
	case "at_allow_lists_sites":
		return fmt.Sprintf("/etc/at.allow on this server lets website accounts use at: %s.", subject),
			fmt.Sprintf("Bu sunucudaki /etc/at.allow web sitesi hesaplarının at kullanmasına izin veriyor: %s.", subject)
	case "at_directory_accounts":
		return "Website accounts can still use at on this server: its accounts come from a directory service, so CelikPanel did not write /etc/at.allow.",
			"Bu sunucuda web sitesi hesapları hâlâ at kullanabiliyor: hesaplar bir dizin hizmetinden geldiği için CelikPanel /etc/at.allow dosyasını yazmadı."
	// S4 R1 fix round (side_doors.go, side_doors_jobs.go).
	case "tool_down":
		return fmt.Sprintf("%s does not answer on PHP %s. Open it under Components and choose its PHP version again; Monitoring says why.", name, subject),
			fmt.Sprintf("%s PHP %s üzerinde yanıt vermiyor. Bileşenler'de açıp PHP sürümünü yeniden seçin; nedeni İzleme'de.", name, subject)
	case "stock_pool_not_put_back":
		return fmt.Sprintf("The distribution's PHP %s pool could not be put back after turning it off failed. Monitoring says how to put it back.", name),
			fmt.Sprintf("Dağıtımın PHP %s havuzu kapatılamadı ve geri de konamadı. Nasıl geri konacağı İzleme'de.", name)
	case "stock_pool_unknown":
		// Second fix round (B10): it may not be readable at all; "still on"
		// is not said.
		return fmt.Sprintf("What the distribution's PHP %s pool is could not be read, so CelikPanel changed nothing: Monitoring says why.", name),
			fmt.Sprintf("Dağıtımın PHP %s havuzunun durumu okunamadı; CelikPanel hiçbir şeyi değiştirmedi. Nedeni İzleme'de.", name)
	case "stock_pool_failed":
		return fmt.Sprintf("The distribution's PHP %s pool, which runs as the web server's account, is still on: Monitoring says why.", name),
			fmt.Sprintf("Web sunucusu hesabıyla çalışan dağıtımın PHP %s havuzu hâlâ açık; nedeni İzleme'de.", name)
	case "stock_pool_owner_restored":
		return fmt.Sprintf("The distribution's PHP %s pool was put back on the server and runs as the web server's account. Monitoring offers to turn it off again.", name),
			fmt.Sprintf("Dağıtımın PHP %s havuzu sunucuda geri açıldı ve web sunucusu hesabıyla çalışıyor. İzleme yeniden kapatmayı önerir.", name)
	case "at_owner_removed":
		return "/etc/at.allow was deleted on this server, so website accounts can use at again. Monitoring offers to close it again.",
			"Bu sunucuda /etc/at.allow silindi; web sitesi hesapları yeniden at kullanabiliyor. İzleme yeniden kapatmayı önerir."
	case "site_crontab_unreadable":
		return fmt.Sprintf("The crontab of %s could not be read, so lines added to it outside CelikPanel cannot be seen. Monitoring says why.", subject),
			fmt.Sprintf("%s crontab'ı okunamadı; CelikPanel dışında eklenen satırları görülemiyor. Nedeni İzleme'de.", subject)
	case "at_not_closed":
		return "Website accounts can still use at on this server: CelikPanel could not write /etc/at.allow. It tries again at the panel's next start.",
			"Bu sunucuda web sitesi hesapları hâlâ at kullanabiliyor: CelikPanel /etc/at.allow dosyasını yazamadı. Panelin bir sonraki başlangıcında yeniden dener."
	case "postgresql_databases_open":
		if item.value == 1 {
			// alpha.144 (alpha.143 lab): one database, in the singular.
			return fmt.Sprintf("1 PostgreSQL database made before alpha.141 is still open to this server's other accounts (%s): every account may connect to it, or make temporary tables where it may already connect. Open the PostgreSQL page, read what was found and close it; it can be undone.", name),
				fmt.Sprintf("alpha.141'den önce açılan 1 PostgreSQL veritabanı hâlâ bu sunucunun diğer hesaplarına açık (%s): her hesap buna bağlanabilir ya da zaten bağlanabildiği yerde geçici tablo açabilir. PostgreSQL sayfasını açın, bulunanı okuyun ve kapatın; geri alınabilir.", name)
		}
		return fmt.Sprintf("%s PostgreSQL databases made before alpha.141 are still open to this server's other accounts (%s): every account may connect to them, or make temporary tables where it may already connect. Open the PostgreSQL page, read what was found and close each one; it can be undone.", n, name),
			fmt.Sprintf("alpha.141'den önce açılan %s PostgreSQL veritabanı hâlâ bu sunucunun diğer hesaplarına açık (%s): her hesap bunlara bağlanabilir ya da zaten bağlanabildiği yerde geçici tablo açabilir. PostgreSQL sayfasını açın, bulunanı okuyun ve her birini kapatın; geri alınabilir.", n, name)
	case "postgresql_databases_unreadable":
		// 22 Nov 2026 (B5): item.name names each database with its reason.
		if item.value == 1 {
			return fmt.Sprintf("Whether other accounts can enter this PostgreSQL database is not known: it could not be read at the last hourly checks (%s). Open the PostgreSQL page, correct what the reason names, then press Read again.", name),
				fmt.Sprintf("Bu PostgreSQL veritabanına başka hesapların girip giremediği bilinmiyor: son saatlik denetimlerde okunamadı (%s). PostgreSQL sayfasını açın, nedenin söylediğini düzeltin, sonra Yeniden oku'ya basın.", name)
		}
		return fmt.Sprintf("Whether other accounts can enter these PostgreSQL databases is not known: they could not be read at the last hourly checks (%s). Open the PostgreSQL page, correct what the reason names, then press Read again.", name),
			fmt.Sprintf("Bu PostgreSQL veritabanlarına başka hesapların girip giremediği bilinmiyor: son saatlik denetimlerde okunamadılar (%s). PostgreSQL sayfasını açın, nedenin söylediğini düzeltin, sonra Yeniden oku'ya basın.", name)
	case "mail_signing":
		if item.name == "port25_variable_own" {
			// 22 Nov 2026 (B4): nothing is signed here; the owner's filters
			// do not reach port 25.
			return "Mail that arrives on port 25 passes CelikPanel's earlier filter list, not the filters added to main.cf since. Monitoring says what the server owner does.",
				"25. kapıya gelen posta, main.cf'e sonradan eklenen filtrelerden değil, CelikPanel'in önceki filtre listesinden geçiyor. İzleme sunucu sahibinin ne yapacağını söyler."
		}
		return "This server may still sign mail for a hosted domain other than the sender's own. Monitoring says which setting and what the server owner does.",
			"Bu sunucu postayı hâlâ göndericininkinden başka bir alan adı adına imzalayabilir. İzleme hangi ayar olduğunu ve sunucu sahibinin ne yapacağını söyler."
	case "webmail_address_kept":
		// alpha.144: item.subject is the address, item.name CelikPanel's text
		// beside it, or the owner's file when no text lies beside it.
		// alpha.145 (security): no subject: webmail's local server; the
		// branches follow the screen's (second review of PR #357, finding 2).
		if item.subject == "" {
			if !strings.HasSuffix(item.name, ".celikpanel-pending") {
				return fmt.Sprintf("Webmail's local server still gives every account of this server Roundcube's files and runs their PHP: its web server file %s was changed by hand and kept. The server owner writes CelikPanel's rules into it (only /webmail/, /webmail/index.php and style sheets under /webmail/skins/ answer, everything else is not found), then runs sudo nginx -t and sudo systemctl reload nginx.", item.name),
					fmt.Sprintf("Web postasının yerel sunucusu Roundcube dosyalarını hâlâ bu sunucunun her hesabına veriyor ve PHP'lerini çalıştırıyor: %s web sunucusu dosyası elle değiştirilmiş ve korunmuş. Sunucu sahibi dosyaya CelikPanel'in kurallarını yazar (yalnız /webmail/, /webmail/index.php ve /webmail/skins/ altındaki stil dosyaları yanıt verir, gerisi bulunamaz), ardından sudo nginx -t ve sudo systemctl reload nginx çalıştırır.", item.name)
			}
			return fmt.Sprintf("Webmail's local server still gives every account of this server Roundcube's files and runs their PHP: its web server file was changed by hand and kept. The server owner copies CelikPanel's text from %s over the file, then runs sudo nginx -t and sudo systemctl reload nginx.", item.name),
				fmt.Sprintf("Web postasının yerel sunucusu Roundcube dosyalarını hâlâ bu sunucunun her hesabına veriyor ve PHP'lerini çalıştırıyor: web sunucusu dosyası elle değiştirilmiş ve korunmuş. Sunucu sahibi CelikPanel'in %s içindeki metnini dosyanın üzerine kopyalar, ardından sudo nginx -t ve sudo systemctl reload nginx çalıştırır.", item.name)
		}
		if !strings.HasSuffix(item.name, ".celikpanel-pending") {
			return fmt.Sprintf("Webmail's address %s still gives out files of Roundcube's plugin folders that are not part of its pages: its web server file %s was changed by hand and kept. To take CelikPanel's text, the server owner moves that file away and presses Set up again for the address on Roundcube's page.", subject, item.name),
				fmt.Sprintf("Web postasının %s adresi Roundcube eklenti klasörlerinin sayfalarına ait olmayan dosyalarını hâlâ veriyor: %s web sunucusu dosyası elle değiştirilmiş ve korunmuş. CelikPanel'in metnini almak için sunucu sahibi o dosyayı kaldırır ve Roundcube sayfasında adres için Yeniden kur'a basar.", subject, item.name)
		}
		return fmt.Sprintf("Webmail's address %s still gives out files of Roundcube's plugin folders that are not part of its pages: its web server file was changed by hand and kept. The server owner takes CelikPanel's text from %s (or adds its rules) and reloads nginx.", subject, item.name),
			fmt.Sprintf("Web postasının %s adresi Roundcube eklenti klasörlerinin sayfalarına ait olmayan dosyalarını hâlâ veriyor: web sunucusu dosyası elle değiştirilmiş ve korunmuş. Sunucu sahibi CelikPanel'in %s içindeki metnini alır (ya da kurallarını ekler) ve nginx'i yeniden yükler.", subject, item.name)
	case "webmail_address_refused":
		// alpha.144: item.name is the file nginx's test named ("" when none).
		if item.subject == "" {
			// Second review of PR #357, findings 1, 2 and 6: CelikPanel
			// writes the file at the Agent's start, so the step ends with a
			// restart; without a named file the cause is in the journal.
			if item.name == "" {
				return "Webmail's local server still gives every account of this server Roundcube's files and runs their PHP: CelikPanel could not rewrite its file (the reason is in sudo journalctl -u celikpanel-agent, for example nginx not running: sudo systemctl status nginx). The server owner removes that cause and runs sudo systemctl restart celikpanel-agent; CelikPanel writes the new text at that start.",
					"Web postasının yerel sunucusu Roundcube dosyalarını hâlâ bu sunucunun her hesabına veriyor ve PHP'lerini çalıştırıyor: CelikPanel dosyasını yeniden yazamadı (nedeni sudo journalctl -u celikpanel-agent çıktısında; örneğin nginx çalışmıyor: sudo systemctl status nginx). Sunucu sahibi bu nedeni giderir ve sudo systemctl restart celikpanel-agent çalıştırır; CelikPanel yeni metni o açılışta yazar."
			}
			return fmt.Sprintf("Webmail's local server still gives every account of this server Roundcube's files and runs their PHP: nginx's configuration test failed in %s, so its new text was put back. The server owner corrects what the test names, then runs sudo systemctl restart celikpanel-agent; CelikPanel writes the new text at that start.", item.name),
				fmt.Sprintf("Web postasının yerel sunucusu Roundcube dosyalarını hâlâ bu sunucunun her hesabına veriyor ve PHP'lerini çalıştırıyor: nginx yapılandırma denetimi %s dosyasında başarısız oldu, bu yüzden yeni metni geri alındı. Sunucu sahibi denetimin gösterdiğini düzeltir, ardından sudo systemctl restart celikpanel-agent çalıştırır; CelikPanel yeni metni o açılışta yazar.", item.name)
		}
		return fmt.Sprintf("Webmail's address %s still gives out files of Roundcube's plugin folders that are not part of its pages: nginx's configuration test failed (%s), so its new text was put back. Correct that file; CelikPanel writes the new text at its next start.", subject, item.name),
			fmt.Sprintf("Web postasının %s adresi Roundcube eklenti klasörlerinin sayfalarına ait olmayan dosyalarını hâlâ veriyor: nginx yapılandırma denetimi başarısız oldu (%s), bu yüzden yeni metni geri alındı. O dosyayı düzeltin; CelikPanel yeni metni bir sonraki açılışında yazar.", subject, item.name)
	case "webmail_cannot_send":
		// alpha.145: item.name is CelikPanel's text beside the configuration,
		// or the configuration itself when no text lies beside it; subject
		// "rewrite_failed": CelikPanel's own earlier text whose rewrite did
		// not happen (review of PR #357, finding 2: never a hand edit).
		if item.subject == "rewrite_failed" {
			return fmt.Sprintf("Webmail cannot send: its configuration %s is still CelikPanel's earlier text, which CelikPanel could not rewrite when its Agent started (the reason is in sudo journalctl -u celikpanel-agent). The server owner removes that cause and runs sudo systemctl restart celikpanel-agent; CelikPanel then rewrites the file by itself. Do not edit the file by hand.", item.name),
				fmt.Sprintf("Web postası gönderemiyor: %s yapılandırması hâlâ CelikPanel'in önceki metni ve CelikPanel Agent açılırken onu yeniden yazamadı (nedeni sudo journalctl -u celikpanel-agent çıktısında). Sunucu sahibi bu nedeni giderir ve sudo systemctl restart celikpanel-agent komutunu çalıştırır; CelikPanel dosyayı kendisi yeniden yazar. Dosyayı elle düzenlemeyin.", item.name)
		}
		if strings.HasSuffix(item.name, ".celikpanel-pending") {
			return fmt.Sprintf("Webmail cannot send: its configuration was changed by hand and kept, and it does not hand mail to this server's sending service with encryption and the certificate settings for 127.0.0.1. The server owner copies CelikPanel's text from %s (or its two sending lines) into the file.", item.name),
				fmt.Sprintf("Web postası gönderemiyor: yapılandırması elle değiştirilmiş ve korunmuş; postayı bu sunucunun gönderim hizmetine şifreli ve 127.0.0.1 için sertifika ayarlarıyla vermiyor. Sunucu sahibi CelikPanel'in %s içindeki metnini (ya da iki gönderim satırını) dosyaya kopyalar.", item.name)
		}
		return fmt.Sprintf("Webmail cannot send: %s does not hand mail to this server's sending service with encryption and the certificate settings for 127.0.0.1. The server owner writes these two lines in it: %s and %s", item.name, webmailSendingHostLine, webmailSendingOptionsLine),
			fmt.Sprintf("Web postası gönderemiyor: %s postayı bu sunucunun gönderim hizmetine şifreli ve 127.0.0.1 için sertifika ayarlarıyla vermiyor. Sunucu sahibi içine şu iki satırı yazar: %s ve %s", item.name, webmailSendingHostLine, webmailSendingOptionsLine)
	case "mail_autoresponder_foreign":
		// 22 Nov 2026 (B3): item.name is the mailbox.
		return fmt.Sprintf("The out-of-office reply of %s still answers from an address that is no longer this mailbox's own, and CelikPanel could not change it on the server. Open Monitoring: it says the step; CelikPanel tries again every hour.", item.name),
			fmt.Sprintf("%s kutusunun otomatik yanıtı hâlâ artık bu kutunun olmayan bir adresten yanıt veriyor ve CelikPanel bunu sunucuda değiştiremedi. İzleme'yi açın: yapılacak adımı söyler; CelikPanel her saat yeniden dener.", item.name)
	// S4 R2a (site_limits_view.go).
	case "site_tasks_repeated":
		return fmt.Sprintf("The programs of %s keep reaching their process limit (%s times in a day). The site's page says what its plan allows.", subject, n),
			fmt.Sprintf("%s sitesinin programları işlem sınırına tekrar tekrar ulaşıyor (bir günde %s kez). Sitenin sayfası planın neye izin verdiğini söyler.", subject, n)
	case "site_memory_repeated":
		return fmt.Sprintf("The programs of %s keep using all their memory (%s times in a day). The site's page says what its plan allows.", subject, n),
			fmt.Sprintf("%s sitesinin programları belleğin tamamını tekrar tekrar kullanıyor (bir günde %s kez). Sitenin sayfası planın neye izin verdiğini söyler.", subject, n)
	case "site_programs_outside":
		// An alert alpha.148 or alpha.149 opened; since alpha.150 the panel
		// moves the sites by itself (D-048).
		return fmt.Sprintf("The programs of %s sites ran outside their limits (%s). The panel moves them into their limits by itself; you do not need to do anything.", n, subject),
			fmt.Sprintf("%s sitenin programları sınırlarının dışında çalışıyordu (%s). Panel onları kendiliğinden sınırlarının içine alır; bir şey yapmanız gerekmiyor.", n, subject)
	// alpha.150 (site_auto_move.go, D-048).
	case "site_auto_move_failed":
		// Fix round G2: also a site that is outside its limits again.
		return fmt.Sprintf("%s runs outside its limits and is not moved into them by itself again. Problems now says why and offers Try again.", subject),
			fmt.Sprintf("%s sınırlarının dışında çalışıyor ve kendiliğinden yeniden içine alınmıyor. Nedeni Şu anki sorunlar'da, \"Tekrar dene\" ile.", subject)
	case "site_auto_move_unread":
		// Second review (N2, N3): the words follow the line's reason, as
		// Problems now does (item.name: agent, sites or record).
		switch item.name {
		case "sites":
			return "The panel could not read its own list of sites for an hour, so the sites outside their limits are not moved into them yet. The administrator reads the panel's journal (sudo journalctl -u celikpanel-panel); the panel keeps reading and goes on by itself.",
				"Panel bir saattir kendi site listesini okuyamadı; bu yüzden sınırlarının dışındaki siteler henüz içine alınmıyor. Yönetici panelin günlüğünü okur (sudo journalctl -u celikpanel-panel); panel okumayı sürdürür ve kendiliğinden devam eder."
		case "record":
			return "The panel cannot read its own record of the sites' moves into their limits, so no site is moved into its limits by itself; nothing was changed. The administrator reads the panel's journal (sudo journalctl -u celikpanel-panel). Problems now says the rest.",
				"Panel sitelerin sınırlarına taşınmasıyla ilgili kendi kaydını okuyamıyor; bu yüzden hiçbir site kendiliğinden sınırlarının içine alınmıyor, hiçbir şey değiştirilmedi. Yönetici panelin günlüğünü okur (sudo journalctl -u celikpanel-panel). Gerisi Şu anki sorunlar'da."
		}
		return "The sites could not be read for an hour, so the ones outside their limits are not moved into them yet. The administrator checks CelikPanel's Agent (sudo systemctl status celikpanel-agent); the panel keeps reading and goes on by itself.",
			"Siteler bir saattir okunamadı; bu yüzden sınırlarının dışındakiler henüz içine alınmıyor. Yönetici CelikPanel Agent'ı denetler (sudo systemctl status celikpanel-agent); panel okumayı sürdürür ve kendiliğinden devam eder."
	case "cron_allow_lists_sites":
		return fmt.Sprintf("The server owner's %s lets the accounts of sites whose tasks run in their limits use cron again (%s). Monitoring says what to change.", name, subject),
			fmt.Sprintf("Sunucu sahibinin %s dosyası, görevleri sınırları içinde çalışan sitelerin hesaplarına yeniden cron izni veriyor (%s). Neyin değişeceği İzleme'de.", name, subject)
	case "cron_not_closed":
		return "The accounts of sites whose tasks run in their limits can still install their own cron jobs: CelikPanel did not write /etc/cron.allow. Monitoring says why.",
			"Görevleri sınırları içinde çalışan sitelerin hesapları hâlâ kendi cron işlerini kurabiliyor: CelikPanel /etc/cron.allow dosyasını yazmadı. Nedeni İzleme'de."
	case "cron_owner_removed":
		return "/etc/cron.allow was deleted on this server, so the accounts of sites whose tasks run in their limits can use cron again. Monitoring offers to close it again.",
			"Bu sunucuda /etc/cron.allow silindi; görevleri sınırları içinde çalışan sitelerin hesapları yeniden cron kullanabiliyor. İzleme yeniden kapatmayı önerir."
	case "site_crontab_returned":
		return fmt.Sprintf("A crontab was made again for sites whose tasks run in their limits (%s); its lines run outside the limits. Monitoring says what to do.", subject),
			fmt.Sprintf("Görevleri sınırları içinde çalışan siteler için yeniden crontab yapılmış (%s); satırları sınırların dışında çalışıyor. Ne yapılacağı İzleme'de.", subject)
	case "site_crontab_by_site":
		return fmt.Sprintf("A crontab exists again for sites whose tasks run in their limits (%s) and runs outside them; cron let these accounts in, so the sites' own code can have made it. Monitoring says what to do.", subject),
			fmt.Sprintf("Görevleri sınırları içinde çalışan siteler için yeniden crontab var (%s) ve sınırların dışında çalışıyor; cron bu hesaplara izin verdi, yani sitenin kendi kodu yapmış olabilir. Ne yapılacağı İzleme'de.", subject)
	case "site_tasks_held":
		return fmt.Sprintf("The scheduled tasks of %s sites are held: their limits file is not in place (%s), and they do not run until it is back. Monitoring says what to do.", n, subject),
			fmt.Sprintf("%s sitenin zamanlanmış görevleri bekletiliyor: sınır dosyaları yerinde değil (%s); dosya geri gelene kadar çalışmazlar. Ne yapılacağı İzleme'de.", n, subject)
	case "site_user_manager_open":
		return fmt.Sprintf("Site accounts can still start their own service manager by signing in with SFTP, outside their limits (%s). Monitoring gives the command that closes it.", subject),
			fmt.Sprintf("Site hesapları SFTP ile girince kendi hizmet yöneticilerini hâlâ sınırlarının dışında başlatabiliyor (%s). Bunu kapatan komut İzleme'de.", subject)
	case "site_lingering":
		return fmt.Sprintf("Site accounts keep their own programs running outside their limits (lingering: %s). Monitoring gives the command that ends it.", subject),
			fmt.Sprintf("Site hesapları kendi programlarını sınırlarının dışında çalışır tutuyor (kalıcı oturum: %s). Bunu bitiren komut İzleme'de.", subject)
	case "linger_owner_removed":
		return "CelikPanel's lingering rule was deleted on this server, so site accounts can keep their own programs running again. Monitoring offers to close it again.",
			"CelikPanel'in kalıcı oturum kuralı bu sunucuda silindi; site hesapları yeniden kendi programlarını çalışır tutabiliyor. İzleme yeniden kapatmayı önerir."
	case "linger_not_closed":
		return "Site accounts can still keep their own programs running (lingering): CelikPanel's polkit rule is not in place. Monitoring says why.",
			"Site hesapları hâlâ kendi programlarını çalışır tutabiliyor (kalıcı oturum): CelikPanel'in polkit kuralı yerinde değil. Nedeni İzleme'de."
	case "site_limits_unsupported":
		return "This server cannot enforce the limits of sites' programs (missing: " + subject + "). Monitoring says what that means.",
			"Bu sunucu sitelerin programlarının sınırlarını uygulayamıyor (eksik: " + subject + "). Ne anlama geldiği İzleme'de."
	case "site_limits_unapplied":
		// alpha.149 (lab O3; fix round F9): each site by its own reason; only
		// the sites known to lack the limits are said to keep the earlier ones.
		lacking, unknown := siteLimitApplyCounts(item.name, int(item.value))
		sites := func(k int) (string, string) {
			if k == 1 {
				return "1 site", "1 site"
			}
			return strconv.Itoa(k) + " sites", strconv.Itoa(k) + " site"
		}
		lackEN, lackTR := sites(lacking)
		unknownEN, unknownTR := sites(unknown)
		switch {
		case lacking == 0:
			return fmt.Sprintf("After a change of limits (%s), it is not known whether the new limits reached %s. CelikPanel checks again every hour. Monitoring says why.", subject, unknownEN),
				fmt.Sprintf("Bir sınır değişikliğinden (%s) sonra yeni sınırların %s için ulaşıp ulaşmadığı bilinmiyor. CelikPanel her saat yeniden denetler. Nedeni İzleme'de.", subject, unknownTR)
		case unknown == 0:
			return fmt.Sprintf("A change of limits (%s) did not reach %s yet; the earlier limits still hold there. CelikPanel tries again every hour. Monitoring says why.", subject, lackEN),
				fmt.Sprintf("Bir sınır değişikliği (%s) henüz %s için geçerli değil; orada önceki sınırlar sürüyor. CelikPanel her saat yeniden dener. Nedeni İzleme'de.", subject, lackTR)
		}
		return fmt.Sprintf("After a change of limits (%s), the earlier limits still hold for %s, and for %s it is not known whether the new ones arrived. CelikPanel tries again every hour. Monitoring says why.", subject, lackEN, unknownEN),
			fmt.Sprintf("Bir sınır değişikliğinden (%s) sonra %s için önceki sınırlar sürüyor, %s için yenilerinin ulaşıp ulaşmadığı bilinmiyor. CelikPanel her saat yeniden dener. Nedeni İzleme'de.", subject, lackTR, unknownTR)
	case "database_limits_unapplied":
		// alpha.149: item.name is the kind of outcome, item.subject the first users.
		// alpha.149 (review of PR #370, findings 7 and 17): worded by what is
		// actually known.
		switch item.name {
		case dbLimitAgent:
			return fmt.Sprintf("The database limits did not reach %s database users (%s): CelikPanel's Agent did not answer, so nothing was sent. The administrator checks the Agent; then Apply again in Monitoring (the hourly round also tries again).", n, subject),
				fmt.Sprintf("Veritabanı sınırları %s veritabanı kullanıcısına ulaşmadı (%s): CelikPanel Agent yanıt vermedi, hiçbir şey gönderilmedi. Yönetici Agent'ı denetler; sonra İzleme'de Yeniden uygula (saatlik tur da yeniden dener).", n, subject)
		case dbLimitPrerequisite:
			return fmt.Sprintf("The database limits did not reach %s database users (%s): their database server is not running, so nothing was changed. The server owner starts it; then Apply again in Monitoring (the hourly round also tries again).", n, subject),
				fmt.Sprintf("Veritabanı sınırları %s veritabanı kullanıcısına ulaşmadı (%s): veritabanı sunucuları çalışmıyor, hiçbir şey değişmedi. Sunucu sahibi onu başlatır; sonra İzleme'de Yeniden uygula (saatlik tur da yeniden dener).", n, subject)
		case dbLimitConnection:
			return fmt.Sprintf("The database limits did not reach %s database users (%s): their database server is running but refused the connection, so nothing was changed. The administrator checks it; then Apply again in Monitoring.", n, subject),
				fmt.Sprintf("Veritabanı sınırları %s veritabanı kullanıcısına ulaşmadı (%s): veritabanı sunucuları çalışıyor ama bağlantıyı reddetti, hiçbir şey değişmedi. Yönetici denetler; sonra İzleme'de Yeniden uygula.", n, subject)
		case dbLimitRefused:
			return fmt.Sprintf("The database limits did not reach %s database users (%s): CelikPanel's Agent did not change them, because they are not ordinary site database users; nothing was changed. The server's administrator decides about these accounts.", n, subject),
				fmt.Sprintf("Veritabanı sınırları %s veritabanı kullanıcısına ulaşmadı (%s): CelikPanel Agent onları değiştirmedi, çünkü sıradan site veritabanı kullanıcıları değiller; hiçbir şey değişmedi. Bu hesaplar hakkında sunucunun yöneticisi karar verir.", n, subject)
		case dbLimitUnknown:
			return fmt.Sprintf("Whether the database limits reached %s database users is not known (%s). Monitoring offers Apply again; the line stays until the values are read back.", n, subject),
				fmt.Sprintf("Veritabanı sınırlarının %s veritabanı kullanıcısına ulaşıp ulaşmadığı bilinmiyor (%s). İzleme Yeniden uygula'yı sunar; değerler geri okunana kadar satır kalır.", n, subject)
		}
		return fmt.Sprintf("The database limits did not reach %s database users (%s): the database server refused a limit, which was not written. Monitoring says why and offers Apply again.", n, subject),
			fmt.Sprintf("Veritabanı sınırları %s veritabanı kullanıcısına ulaşmadı (%s): veritabanı sunucusu bir sınırı reddetti, o sınır yazılmadı. Nedeni İzleme'de; Yeniden uygula oradadır.", n, subject)
	case "site_move_kept":
		if item.name != "" {
			// alpha.149 (lab D6): item.name names the programs that were put
			// back with their earlier file but do not run.
			return fmt.Sprintf("After a move of %s into its limits did not finish, %s is not running: it was put back where it ran but did not start again. The server's administrator reads its log (sudo journalctl -u with its name), then presses Try again on the site's page or starts it. Nothing else was changed; no site is moved until it is settled.", subject, item.name),
				fmt.Sprintf("%s sitesinin sınırlarına taşınması bitmedi ve %s çalışmıyor: çalıştığı yere geri kondu ama yeniden başlamadı. Sunucunun yöneticisi günlüğünü okur (adıyla sudo journalctl -u), sonra sitenin sayfasında Tekrar dene'ye basar ya da programı başlatır. Başka hiçbir şey değiştirilmedi; bu çözülene kadar hiçbir site taşınmaz.", subject, item.name)
		}
		return fmt.Sprintf("A move of %s into its limits did not finish: a program may be stopped, and no site is moved until it is settled. The site's page names the program and has Try again.", subject),
			fmt.Sprintf("%s sitesinin sınırlarına taşınması bitmedi: bir program durmuş olabilir; bu çözülene kadar hiçbir site taşınmaz. Sitenin sayfası programı söyler ve Tekrar dene düğmesini sunar.", subject)
	case "site_memory_default":
		return "The server's memory changed: the default memory limit of a site is still the one set for the earlier memory. Monitoring offers the new default after a preview.",
			"Sunucunun belleği değişti: bir sitenin varsayılan bellek sınırı hâlâ önceki belleğe göre konan sınır. İzleme yeni varsayılanı önizlemeyle sunar."
	case "disk_limits_counted":
		return "Disk limits are counted, not enforced: the hosting file system has no project quotas. Monitoring says what that means.",
			"Disk sınırları sayılıyor ama dosya sistemi tarafından uygulanmıyor: barındırma dosya sisteminde proje kotası yok. Ne anlama geldiği İzleme'de."
	case "service_operation_unsettled":
		// alpha.145 lab, D1: the panel's web process restarts; its start
		// records what the change did.
		return "The panel could not record the end of a server change, so other component and setup changes are refused. The server owner first checks the server agent (sudo systemctl status celikpanel-agent; starts it if it is stopped), then runs sudo systemctl restart celikpanel-panel: only the panel's web process restarts (websites, mail and DNS keep running). At its start the panel reads what was done: a webmail update or address is only read; an install, removal or mail profile is run once more from its start.",
			"Panel bir sunucu değişikliğinin sonunu kaydedemedi; bu yüzden diğer bileşen ve kurulum değişiklikleri reddediliyor. Sunucu sahibi önce sunucu ajanını denetler (sudo systemctl status celikpanel-agent; durmuşsa başlatır), sonra sudo systemctl restart celikpanel-panel komutunu çalıştırır: yalnız panelin web işlemi yeniden başlar (web siteleri, posta ve DNS çalışmayı sürdürür). Panel açılışta yapılanı okur: web postası güncellemesi ya da adresi yalnız okunur; kurulum, kaldırma ya da posta profili baştan bir kez daha çalıştırılır."
	// alpha.151 (database_remote_filter_timer.go): item.subject is the timer file.
	case "database_remote_filter_timer":
		return fmt.Sprintf("This server can stay half-started after a restart: the remote database filter's timer %s was changed outside CelikPanel and keeps an ordering loop at boot. Security, Open to the outside, says the three lines to add.", subject),
			fmt.Sprintf("Bu sunucu yeniden başlatıldıktan sonra yarı açılmış kalabilir: uzak veritabanı süzgecinin zamanlayıcısı %s CelikPanel dışında değiştirilmiş ve açılışta bir sıralama döngüsü kuruyor. Eklenecek üç satır Güvenlik, Dışarıya açık olanlar bölümünde.", subject)
	// alpha.151 fix round (database_remote_filter_timer.go): CelikPanel could
	// not correct its own earlier timer, or the file cannot be read.
	case "database_remote_filter_timer_uncorrected":
		return fmt.Sprintf("This server can stay half-started after a restart: CelikPanel could not correct its own file %s (the remote database filter's timer) by itself. The administrator reads why in the agent's journal (sudo journalctl -u celikpanel-agent | grep 'database remote access'), for example a full disk, and removes that cause; or adds DefaultDependencies=no, Conflicts=shutdown.target and Before=shutdown.target under [Unit] in that file and runs sudo systemctl daemon-reload. CelikPanel tries again by itself every ten minutes.", subject),
			fmt.Sprintf("Bu sunucu yeniden başlatıldıktan sonra yarı açılmış kalabilir: CelikPanel kendi dosyasını (%s, uzak veritabanı süzgecinin zamanlayıcısı) kendiliğinden düzeltemedi. Yönetici nedenini ajanın günlüğünde okur (sudo journalctl -u celikpanel-agent | grep 'database remote access'), örneğin dolu bir disk, ve o nedeni giderir; ya da o dosyanın [Unit] bölümüne DefaultDependencies=no, Conflicts=shutdown.target ve Before=shutdown.target satırlarını ekleyip sudo systemctl daemon-reload çalıştırır. CelikPanel her on dakikada bir kendiliğinden yeniden dener.", subject)
	case "database_remote_filter_timer_unreadable":
		// Second fix round (review finding 4a): what cannot be read may be
		// one of the timer's drop-in files; the journal names the path.
		return fmt.Sprintf("This server may stay half-started after a restart: the agent could not read the remote database filter's timer file %s or one of its drop-in files, so it is not known whether it closes an ordering loop at boot. The administrator reads which file and why in the agent's journal (sudo journalctl -u celikpanel-agent | grep 'database remote access') and makes that file readable again. The agent reads it again by itself every minute.", subject),
			fmt.Sprintf("Bu sunucu yeniden başlatıldıktan sonra yarı açılmış kalabilir: ajan uzak veritabanı süzgecinin zamanlayıcı dosyasını (%s) ya da onun ek dosyalarından (drop-in) birini okuyamadı; bu yüzden açılışta bir sıralama döngüsü kurup kurmadığı bilinmiyor. Yönetici hangi dosya olduğunu ve nedenini ajanın günlüğünde okur (sudo journalctl -u celikpanel-agent | grep 'database remote access') ve o dosyayı yeniden okunabilir yapar. Ajan onu her dakika kendiliğinden yeniden okur.", subject)
	// Slice B1 (dbtool_listener.go): the database tools' port 1924.
	case "dbtools_port_panel":
		return "The database tools cannot open: they need port 1924, which the panel itself uses. Change the panel port (Settings, Panel, Panel port); then the tools open.",
			"Veritabanı araçları açılamıyor: 1924 numaralı porta ihtiyaçları var ve onu panelin kendisi kullanıyor. Panel portunu değiştirin (Ayarlar, Panel, Panel portu); sonra araçlar açılır."
	case "dbtools_port_site":
		return fmt.Sprintf("The database tools cannot open: the Node.js site %s uses port 1924, which they need. Save that site's Node.js settings again: it gets a free port, and its program must listen on that port; then press Try again.", subject),
			fmt.Sprintf("Veritabanı araçları açılamıyor: %s Node.js sitesi onların ihtiyaç duyduğu 1924 numaralı portu kullanıyor. O sitenin Node.js ayarlarını yeniden kaydedin: site boş bir port alır, programı o portu dinlemelidir; sonra Tekrar dene'ye basın.", subject)
	case "dbtools_port_other":
		return "The database tools cannot open: another program on this server listens on port 1924. The server owner stops it or moves it (sudo ss -ltnp 'sport = :1924' shows which), then presses Try again in Monitoring.",
			"Veritabanı araçları açılamıyor: bu sunucudaki başka bir program 1924 numaralı portu dinliyor. Sunucu sahibi onu durdurur ya da taşır (hangisi olduğunu sudo ss -ltnp 'sport = :1924' gösterir), sonra İzleme'de Tekrar dene'ye basar."
	case "dbtools_port_unchecked":
		return "The database tools cannot open: the panel could not check which site uses port 1924, so it did not take the port. Press Try again in Monitoring.",
			"Veritabanı araçları açılamıyor: panel 1924 numaralı portu hangi sitenin kullandığını denetleyemedi, bu yüzden portu almadı. İzleme'de Tekrar dene'ye basın."
	case "dbtools_firewall":
		return "CelikPanel's firewall does not let port 1924 in yet, so the database tools cannot be reached from outside. Press Open the port in Monitoring.",
			"CelikPanel'in güvenlik duvarı 1924 numaralı portu henüz içeri almıyor; veritabanı araçlarına dışarıdan ulaşılamıyor. İzleme'de Portu aç'a basın."
	case "site_php_stopped":
		// R3a part 5: name is the site's own PHP service (celikphp-<id>).
		return fmt.Sprintf("The website %s's own PHP service %s is not running, so its PHP pages answer with an error. Open the site's PHP settings and press Apply beside its PHP version; on the server, sudo systemctl status %s and sudo journalctl -u %s say why it stopped.", subject, item.name, item.name, item.name),
			fmt.Sprintf("%s web sitesinin kendi PHP hizmeti %s çalışmıyor; PHP sayfaları hata veriyor. Sitenin PHP ayarlarını açıp PHP sürümünün yanındaki Uygula'ya basın; sunucuda sudo systemctl status %s ve sudo journalctl -u %s neden durduğunu söyler.", subject, item.name, item.name, item.name)
	case "site_php_socket_unsafe":
		// R3a fix round: name is the site's own PHP service (celikphp-<id>).
		// Second fix round (N-B1): the socket the web server uses is published
		// by root only after its check. Third fix round (S3, SF-2): Apply
		// restarts such a running service once and checks it again.
		return fmt.Sprintf("The website %s's own PHP service %s runs, but the PHP socket the web server uses for it is missing or is not that service's own; CelikPanel does not connect to it and changed nothing, and the web server answers the site's PHP pages with an error. Open the site's PHP settings and press Apply beside its PHP version: CelikPanel restarts that service once and checks its socket again before it is published; this line goes away at the next reading.", subject, item.name),
			fmt.Sprintf("%s web sitesinin kendi PHP hizmeti %s çalışıyor, ama web sunucusunun onun için kullandığı PHP soketi yok ya da o hizmetin kendi soketi değil; CelikPanel ona bağlanmaz ve hiçbir şeyi değiştirmedi, web sunucusu sitenin PHP sayfalarına hata verir. Sitenin PHP ayarlarını açıp PHP sürümünün yanındaki Uygula'ya basın: CelikPanel o hizmeti bir kez yeniden başlatır ve soketi yayımlanmadan önce yeniden denetler; bu satır bir sonraki okumada kalkar.", subject, item.name)
	case "site_php_socket_earlier":
		// R3a second fix round (N-B1): name is the site's own PHP service.
		return fmt.Sprintf("The website %s's own PHP service %s uses a socket place an earlier test build of CelikPanel gave it, so it would not start again after a stop. Open the site's PHP settings and press Apply beside its PHP version: CelikPanel writes its files anew and restarts it once.", subject, item.name),
			fmt.Sprintf("%s web sitesinin kendi PHP hizmeti %s, CelikPanel'in daha önceki bir deneme yapısının verdiği soket yerini kullanıyor; bu yüzden bir durmadan sonra yeniden başlamaz. Sitenin PHP ayarlarını açıp PHP sürümünün yanındaki Uygula'ya basın: CelikPanel dosyalarını yeniden yazar ve hizmeti bir kez yeniden başlatır.", subject, item.name)
	case "site_php_owner_file":
		if strings.HasSuffix(item.name, ".service.d") || strings.HasSuffix(item.name, ".conf") {
			// R3a third fix round (S4): name is the owner's drop-ins of the
			// site's own PHP service (fourth fix round, minors 4 and 5: the
			// drop-in files, named only while the site's limits are not
			// confirmed with them; an earlier build named the folder). Fifth
			// fix round (SF-b): the name starts with what failed, when the
			// Agent said it; the files are present and may be the cause.
			why, files := sitePHPDropInLineParts(item.name)
			whyEN, whyTR := "", ""
			if why != "" {
				whyEN, whyTR = " What failed: "+why+".", " Başarısız olan: "+why+"."
			}
			return fmt.Sprintf("The website %s's own PHP service runs, but the site's limits and protection could not be confirmed.%s Settings added on the server are present in %s (systemd drop-ins) and may be the cause; CelikPanel never reads or changes them. The server owner checks what failed; if those settings are the cause and are not meant to stay, the server owner moves them away, runs sudo systemctl daemon-reload and restarts the service.", subject, whyEN, files),
				fmt.Sprintf("%s web sitesinin kendi PHP hizmeti çalışıyor, ama sitenin sınırları ve koruması doğrulanamadı.%s Sunucuda %s içine eklenmiş ayarlar var (systemd ek dosyaları) ve neden onlar olabilir; CelikPanel onları asla okumaz ya da değiştirmez. Sunucu sahibi başarısız olana bakar; neden bu ayarlarsa ve kalmayacaklarsa sunucu sahibi onları kaldırır, sudo systemctl daemon-reload çalıştırır ve hizmeti yeniden başlatır.", subject, whyTR, files)
		}
		// R3a fix round (L-S2): name is the site's own PHP service.
		return fmt.Sprintf("The website %s's own PHP service %s runs from a file that was changed on the server; CelikPanel kept it, so the site's limits in it are that file's. If the change is not meant to stay, open the site's configuration files, take CelikPanel's text, then press Apply beside its PHP version.", subject, item.name),
			fmt.Sprintf("%s web sitesinin kendi PHP hizmeti %s, sunucuda değiştirilmiş bir dosyadan çalışıyor; CelikPanel dosyayı korudu, bu yüzden sitenin sınırları o dosyada yazdığı gibidir. Değişiklik kalmayacaksa sitenin yapılandırma dosyalarını açın, CelikPanel'in metnini alın ve PHP sürümünün yanındaki Uygula'ya basın.", subject, item.name)
	// Slice C2: the database tools' local server (side_doors.go).
	case "dbtools_server_key":
		return "The database tools' key file on this server cannot be used, so CelikPanel writes nothing with it. Monitoring says what it means for the tools now and what the server owner does.",
			"Bu sunucudaki veritabanı araçlarının anahtar dosyası kullanılamıyor; CelikPanel onunla hiçbir şey yazmıyor. Bunun araçlar için şu an anlamı ve sunucu sahibinin ne yapacağı İzleme'de."
	case "dbtools_server_key_write":
		return "CelikPanel could not write the database tools' key file on this server (the disk is full or read-only), so it wrote nothing with a key. Monitoring gives the cause and what the server owner does.",
			"CelikPanel bu sunucuda veritabanı araçlarının anahtar dosyasını yazamadı (disk dolu ya da salt okunur); anahtarla hiçbir şey yazmadı. Nedeni ve sunucu sahibinin yapacağı İzleme'de."
	case "dbtools_server_owner_config":
		return "The database tools' local server file was changed outside CelikPanel, so CelikPanel does not manage it and does not put its key in it. Monitoring says the server owner's two ways on.",
			"Veritabanı araçlarının yerel sunucu dosyası CelikPanel dışında değiştirildi; CelikPanel onu yönetmez ve anahtarını ona koymaz. Sunucu sahibinin iki seçeneği İzleme'de."
	case "dbtools_server_nginx_owner":
		return "nginx refuses its configuration for a reason outside the database tools' file, so CelikPanel did not change the tools' server. Monitoring quotes nginx.",
			"nginx yapılandırmasını veritabanı araçlarının dosyası dışındaki bir nedenle reddediyor; CelikPanel araçların sunucusunu değiştirmedi. nginx'in sözü İzleme'de."
	case "dbtools_server_failed":
		return "The database tools' local server does not answer only the panel as it should. Monitoring says what CelikPanel found and offers Try again.",
			"Veritabanı araçlarının yerel sunucusu olması gerektiği gibi yalnız paneli yanıtlamıyor. CelikPanel'in bulduğu ve Tekrar dene İzleme'de."
	// R4a (pg_peer_audit.go): subject is the site, item.name its account.
	// Only the critical kinds reach an alert (review S1): CelikPanel's own
	// database account, or another customer's user.
	case "postgresql_role_account":
		if item.name == transport.DatabaseAdminAccountName {
			return fmt.Sprintf("The site %s runs as the system account %s, which is CelikPanel's own PostgreSQL account: PostgreSQL lets the site sign in as it without a password, and that account can make and change database users. The site is what must leave; Monitoring says how.", subject, item.name),
				fmt.Sprintf("%s sitesi %s sistem hesabıyla çalışıyor; bu, CelikPanel'in kendi PostgreSQL hesabı: PostgreSQL sitenin bu hesapla parolasız girmesine izin verir ve bu hesap veritabanı kullanıcıları oluşturup değiştirebilir. Kalkması gereken sitedir; nasıl yapılacağı İzleme'de.", subject, item.name)
		}
		return fmt.Sprintf("The site %s runs as the system account %s, which is also the name of another customer's PostgreSQL user: PostgreSQL lets the site sign in as that user without a password. The server's administrator decides which of the two leaves; Monitoring says how.", subject, item.name),
			fmt.Sprintf("%s sitesi %s sistem hesabıyla çalışıyor; bu ad başka bir müşterinin PostgreSQL kullanıcısının da adı: PostgreSQL sitenin o kullanıcı olarak parolasız girmesine izin verir. İkisinden hangisinin kalkacağına sunucunun yöneticisi karar verir; nasıl yapılacağı İzleme'de.", subject, item.name)
	// The VPN's filter (vpn_forward_filter.go): subject is the line to add,
	// empty when it could not be known.
	case "vpn_forward_owner_changed":
		if item.name != "" {
			// Second fix round: the running rules were changed on the server
			// (name is the command that shows them); they may limit or not.
			return "The VPN's running rules on this server were changed on the server, so CelikPanel did not change them, and its devices may not be limited: they may reach this server's private network, the provider's internal services and other accounts' devices. Monitoring says what the server owner does.",
				"Bu sunucuda VPN'in çalışan kuralları sunucuda değiştirildi; CelikPanel onları değiştirmedi ve cihazları sınırlanmıyor olabilir: sunucunun özel ağına, sağlayıcının iç hizmetlerine ve başka hesapların cihazlarına ulaşabilirler. Sunucunun sahibinin ne yapacağını İzleme söyler."
		}
		return "The VPN on this server does not limit its devices yet: they can reach this server's private network, the provider's internal services and other accounts' devices. Its configuration or rules were changed on the server, so CelikPanel did not change them; Monitoring says what the server owner does.",
			"Bu sunucudaki VPN cihazlarını henüz sınırlamıyor: cihazlar sunucunun özel ağına, sağlayıcının iç hizmetlerine ve başka hesapların cihazlarına ulaşabilir. Yapılandırması ya da kuralları sunucuda değiştirildiği için CelikPanel onları değiştirmedi; sunucunun sahibinin ne yapacağını İzleme söyler."
	case "vpn_forward_removed":
		return "The line that limits the VPN's devices was removed from the VPN's configuration on this server, and CelikPanel does not put it back. After the VPN's next restart its devices can reach this server's private network, the provider's internal services and other accounts' devices again. Monitoring shows the line, if the server owner wants it back.",
			"VPN cihazlarını sınırlayan satır bu sunucuda VPN'in yapılandırmasından kaldırıldı; CelikPanel onu geri koymaz. VPN bir sonraki yeniden başlatıldığında cihazları sunucunun özel ağına, sağlayıcının iç hizmetlerine ve başka hesapların cihazlarına yeniden ulaşabilir. Sunucunun sahibi geri isterse satırı İzleme gösterir."
	case "vpn_forward_failed":
		if subject == "" {
			return "CelikPanel could not finish limiting the VPN's devices on this server; the VPN keeps running. It tries again at its next start; Monitoring says what happened.",
				"CelikPanel bu sunucuda VPN cihazlarını sınırlamayı bitiremedi; VPN çalışmaya devam ediyor. Bir sonraki başlangıçta yeniden dener; ne olduğunu İzleme söyler."
		}
		return "CelikPanel could not finish limiting the VPN's devices on this server; the VPN keeps running. It tries again at its next start; Monitoring shows the line to add now.",
			"CelikPanel bu sunucuda VPN cihazlarını sınırlamayı bitiremedi; VPN çalışmaya devam ediyor. Bir sonraki başlangıçta yeniden dener; şimdi eklenecek satırı İzleme gösterir."
	case "vpn_forward_unloaded":
		return "The VPN's rules on this server are no longer loaded, though its configuration holds them: its devices are not limited now. Restarting the VPN loads them again; Monitoring says how.",
			"Bu sunucuda VPN'in kuralları, yapılandırmasında yazılı olduğu hâlde artık yüklü değil: cihazları şu anda sınırlanmıyor. VPN yeniden başlatılınca kurallar yeniden yüklenir; nasıl yapılacağını İzleme söyler."
	case "vpn_forward_unknown":
		if item.name != "" {
			// Second fix round: the Agent cannot read its own record of the
			// line (name is its words), so it changed nothing.
			return "CelikPanel cannot read its own record of the VPN's limit on this server, so it changed nothing, and whether the VPN limits its devices is not known. Monitoring says what the server's administrator does.",
				"CelikPanel bu sunucuda VPN'in sınırına dair kendi kaydını okuyamıyor; hiçbir şeyi değiştirmedi ve VPN'in cihazlarını sınırlayıp sınırlamadığı bilinmiyor. Sunucunun yöneticisinin ne yapacağını İzleme söyler."
		}
		if subject == "" {
			return "CelikPanel could not check yet whether the VPN on this server limits its devices; a read shows it runs without the limit. The next panel start tries again; Monitoring says what is known.",
				"CelikPanel bu sunucudaki VPN'in cihazlarını sınırlayıp sınırlamadığını henüz denetleyemedi; bir okuma sınırsız çalıştığını gösteriyor. Panelin bir sonraki başlangıcı yeniden dener; bilinenleri İzleme söyler."
		}
		return "CelikPanel could not check yet whether the VPN on this server limits its devices; a read shows it runs without the limit. The next panel start tries again; Monitoring shows the line to add now.",
			"CelikPanel bu sunucudaki VPN'in cihazlarını sınırlayıp sınırlamadığını henüz denetleyemedi; bir okuma sınırsız çalıştığını gösteriyor. Panelin bir sonraki başlangıcı yeniden dener; şimdi eklenecek satırı İzleme gösterir."
	default:
		return "A monitored problem lasts. Open Monitoring for details.", "Bir izleme sorunu sürüyor. Ayrıntı için İzleme'yi açın."
	}
}

func alertMailText(items []pendingAlertMail, host, baseURL string) (string, string) {
	en, _ := alertLine(items[0])
	subject := "CelikPanel alert on " + host + " / uyarı: " + strings.TrimSuffix(en, ".")
	if len(subject) > 160 {
		subject = subject[:157] + "..."
	}
	if len(items) > 1 {
		subject = fmt.Sprintf("CelikPanel: %d alerts on %s / %d uyarı", len(items), host, len(items))
	}
	var b strings.Builder
	for _, item := range items {
		en, _ := alertLine(item)
		b.WriteString("- " + en + "\n")
	}
	b.WriteString("\nOpen Monitoring: " + baseURL + "/monitoring\n")
	b.WriteString("This email was sent by CelikPanel on " + host + " because the problem lasted longer than your alert delay. " +
		"While the panel is stopped no alerts are sent; an outside uptime checker covers that. " +
		"Change or turn off these emails under Monitoring → Alert settings.\n\n")
	for _, item := range items {
		_, tr := alertLine(item)
		b.WriteString("- " + tr + "\n")
	}
	b.WriteString("\nİzleme: " + baseURL + "/monitoring\n")
	b.WriteString("Bu e-postayı " + host + " üzerindeki CelikPanel, sorun uyarı gecikmenizden uzun sürdüğü için gönderdi. " +
		"Panel dururken uyarı gönderilmez; bunu dış bir çalışma süresi denetleyicisi karşılar. " +
		"Bu e-postaları İzleme → Uyarı ayarları'ndan değiştirin ya da kapatın.\n")
	return subject, b.String()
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
