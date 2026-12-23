package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/transport"
)

// "Problems now" (alpha.126, Monitoring stage 1; D-024). One list, shown at
// the top of Monitoring and on the Dashboard, computed only from what the
// panel already reads: the stored component scan, the monitoring samples,
// the root file system, the certificate rows, the cached reading of waiting
// operating-system updates and, where Postfix is installed, the mail queue
// summary (read at most every five minutes, in the background). No new
// daemon, no change to any service: reading this list never starts a
// mutation.
//
// Each problem carries a stable Key, its Severity, who acts, the one next
// action and, where the data says it, Since. The screen says the reason and
// how work resumes from Kind. Stage 3 (alerts by email, site uptime) is to
// reuse this model: Key for de-duplication, Since for "lasting more than N
// minutes".
//
// What could not be checked is reported in Unknown, never as "no problem".
//
// "Şu anki sorunlar": panelin zaten okuduğu verilerden hesaplanan tek liste;
// yeni hizmet yok, okumak hiçbir değişiklik başlatmaz. Her sorun kalıcı bir
// anahtar, önem, kimin işlem yapacağı ve tek sonraki eylemi taşır. Kontrol
// edilemeyen şey "sorun yok" değil, Unknown'da bildirilir.

const (
	problemDiskWarning     = 85.0
	problemDiskCritical    = 95.0
	problemSustainedLevel  = 90.0
	problemSustainedWindow = 10 * time.Minute
	problemMailDeferred    = 50
	problemCertificateDays = 14
	problemCertificateCrit = 3
	problemMailQueueFresh  = 5 * time.Minute
	problemMailQueueRetry  = 2 * time.Minute
	// problemServiceScanTrust is how long a component scan alone may say a
	// service is stopped (alpha.130). The minute-old service reading decides
	// every service it covers; a service it does not cover, with a scan
	// older than this, is "not checked" rather than a current problem.
	problemServiceScanTrust = 15 * time.Minute
)

type monitoringProblemAction struct {
	// Kind: start_service (POST /api/v1/service/action with Unit) or open
	// (a screen of the panel, To).
	Kind string `json:"kind"`
	To   string `json:"to,omitempty"`
}

type monitoringProblem struct {
	Key  string `json:"key"`
	Kind string `json:"kind"`
	// Severity: warning or critical.
	Severity string `json:"severity"`
	// Actor: administrator (acts in the panel) or server_owner (acts on the
	// server; the panel cannot do it for them).
	Actor   string `json:"actor"`
	Subject string `json:"subject,omitempty"`
	Name    string `json:"name,omitempty"`
	// Reason (alpha.149, database_limits_unapplied): the stored reason as a
	// code the screen words; the journal holds the detail.
	Reason     string                  `json:"reason,omitempty"`
	Unit       string                  `json:"unit,omitempty"`
	Value      float64                 `json:"value"`
	Since      string                  `json:"since,omitempty"`
	ObservedAt string                  `json:"observed_at,omitempty"`
	Action     monitoringProblemAction `json:"action"`
	// HoldingCount and HoldingBytes (alpha.135, disk_full only): what
	// deletions left, kept 30 days, which the administrator can delete now
	// (Maintenance; deletion_holding.go). Absent when there is nothing.
	HoldingCount int   `json:"holding_count,omitempty"`
	HoldingBytes int64 `json:"holding_bytes,omitempty"`
	// DomainID (alpha.150, site_auto_move_failed only): the site's domain,
	// for its Try again (the site's own move, POST
	// /api/v1/domains/{id}/site-limits/move).
	DomainID int `json:"domain_id,omitempty"`
	// Part and PutBack (alpha.150 fix round G5, site_auto_move_failed only):
	// which part of the move ended it and whether that part put the site
	// back as it was, so that the words say only what is known.
	Part    string `json:"part,omitempty"`
	PutBack bool   `json:"put_back,omitempty"`
	// Detail (R4a fix round, reach_start_refused only): the Agent's own
	// words for the refusal (nft's first line, or which kind of account
	// holds the port), on the administrator's line only.
	Detail string `json:"detail,omitempty"`
	// R4a, reach_seen (one line per site and port; second boundary review,
	// B-1): Port is the port, Way "refused" (the site's code tried to reach
	// it) or "dropped" (its program answered on it), Reason what the port is
	// (closed, site, service, account, nothing), Holder the site whose
	// program it is (Reason site), Value the site account's number. Nothing
	// is offered to copy (R4a fourth fix round, N3).
	// reach_seen_scan: Ports are the first ten of Value different ports.
	Port   int    `json:"port,omitempty"`
	Way    string `json:"way,omitempty"`
	Holder string `json:"holder,omitempty"`
	Ports  []int  `json:"ports,omitempty"`
}

type monitoringUnknown struct {
	// Source: services, metrics, disk, certificates, mail_queue, mail_policy, mail_virus, security_updates.
	Source string `json:"source"`
	// Reason: not_scanned, unreadable, checking, stale (alpha.130: only an
	// old component scan says it, and no current reading).
	Reason string `json:"reason"`
}

type monitoringProblemsReport struct {
	CheckedAt string              `json:"checked_at"`
	Problems  []monitoringProblem `json:"problems"`
	Unknown   []monitoringUnknown `json:"unknown"`
	// SiteMoveProgress (alpha.150, D-048): while the panel moves sites into
	// their limits by itself, how many of this run are settled. Not a
	// problem (nobody acts, no alert): the screen shows one calm line.
	SiteMoveProgress *siteAutoMoveProgress `json:"site_move_progress,omitempty"`
}

var problemKindOrder = map[string]int{
	"service_stopped":            0,
	"site_down":                  1,
	"disk_full":                  2,
	"certificate_expired":        3,
	"certificate_renewal_failed": 4,
	"certificate_expiring":       5,
	"site_certificate":           6,
	"service_restarting":         7,
	"memory_sustained":           8,
	"cpu_sustained":              9,
	"mail_queue_deferred":        10,
	"security_updates":           11,
	"name_server_reserved":       12,
	"name_overlap":               13,
	"node_port_reserved":         14,
	// S1b: PostgreSQL databases left open to other accounts.
	"postgresql_databases_open": 15,
	"mail_signing":              16,
	// 22 Nov 2026: an out-of-office reply that still answers from an address
	// that is no longer the mailbox's own.
	"mail_autoresponder_foreign": 17,
	// 22 Nov 2026 (B5): PostgreSQL databases the rounds could not read.
	"postgresql_databases_unreadable": 18,
	// alpha.144: webmail's address still in its earlier form.
	"webmail_address_kept":    19,
	"webmail_address_refused": 20,
	// alpha.145: webmail's configuration that still cannot send.
	"webmail_cannot_send": 21,
	// S4 R1: the tools' accounts and the stock PHP-FPM pool.
	"tool_account_failed":       22,
	"tool_account_owner_config": 23,
	"stock_pool_in_use":         24,
	"stock_pool_owner_changed":  25,
	// S4 R1: jobs a site's own code can make.
	"site_crontab_outside":  26,
	"site_at_jobs":          27,
	"at_allow_lists_sites":  28,
	"at_directory_accounts": 29,
	"at_not_closed":         30,
	// S4 R1 fix round.
	"tool_down":                 31,
	"stock_pool_not_put_back":   32,
	"stock_pool_failed":         33,
	"stock_pool_unknown":        34,
	"stock_pool_owner_restored": 35,
	"at_owner_removed":          36,
	"site_crontab_unreadable":   37,
	// alpha.145 lab, D1: a server change whose end the panel could not
	// record; every other server change waits for it.
	"service_operation_unsettled": 38,
	// S4 R2a: a site that keeps reaching its limits; disk limits counted
	// but not enforced (site_limits_view.go).
	"site_memory_repeated": 39,
	"site_tasks_repeated":  40,
	"disk_limits_counted":  41,
	// S4 R2a: sites whose programs still run outside their limits (a to-do of
	// alpha.148 and alpha.149). Since alpha.150 they are moved by themselves
	// (D-048) and no line is made; the kind stays known for an alert an
	// earlier release opened.
	"site_programs_outside": 42,
	// S4 R2a review: this host cannot enforce a site's limits at all.
	"site_limits_unsupported": 43,
	// S4 R2a second fix round: a change of limits that did not reach every
	// site; a default memory limit fixed for the host's earlier memory.
	"site_limits_unapplied": 44,
	"site_memory_default":   45,
	// S4 R2a third fix round: a move whose put-back did not complete (a
	// program may be stopped; no site is moved until it is settled).
	"site_move_kept": 46,
	// alpha.149: database users the database limits did not reach.
	"database_limits_unapplied": 47,
	// alpha.150 (D-048): a site whose move into its limits (the panel's own,
	// or the administrator's Try again) did not bring it inside
	// (site_auto_move.go). It replaces the to-do of sites outside their
	// limits: those are moved by themselves.
	"site_auto_move_failed": 48,
	// S4 R2b: cron.allow, crontabs that came back, lingering (site_tasks.go).
	"cron_allow_lists_sites": 49,
	"cron_not_closed":        50,
	"cron_owner_removed":     51,
	"site_crontab_returned":  52,
	"site_lingering":         53,
	"linger_owner_removed":   54,
	"linger_not_closed":      55,
	// S4 R2b fix round: a crontab the site's own code can have made; moved
	// sites whose timers are held for want of their limits file.
	"site_crontab_by_site": 56,
	"site_tasks_held":      57,
	// S4 R2b second fix round: site accounts whose own service manager can
	// still start at an SFTP login.
	"site_user_manager_open": 58,
	// alpha.150 fix round G2: the worker that moves sites into their limits
	// has not been able to read the sites for an hour.
	"site_auto_move_unread": 59,
	// alpha.151: the remote database filter's timer the server's owner
	// changed, which keeps the boot ordering cycle
	// (database_remote_filter_timer.go).
	"database_remote_filter_timer": 60,
	// alpha.151 fix round: CelikPanel's earlier text the Agent could not
	// correct, and a timer file that cannot be read.
	"database_remote_filter_timer_uncorrected": 61,
	"database_remote_filter_timer_unreadable":  62,
	// Slice B1: the database tools' port 1924 and its firewall
	// (dbtool_listener.go).
	"dbtools_port_panel": 63,
	"dbtools_port_site":  64,
	"dbtools_port_other": 65,
	"dbtools_firewall":   66,
	// Second fix round, point 3: the check for a site on 1924 unread.
	"dbtools_port_unchecked": 67,
	// Slice C2: the database tools' local server that still answers every
	// local account, or whose key the panel cannot use (side_doors.go).
	"dbtools_server_key":          68,
	"dbtools_server_owner_config": 69,
	"dbtools_server_nginx_owner":  70,
	"dbtools_server_failed":       71,
	// Third fix round, point 5(a): the key file could not be written.
	"dbtools_server_key_write": 72,
	// R3a part 5: a site's own PHP service that does not run
	// (site_php_service_problems.go). Joined after alpha.156's kinds.
	"site_php_stopped": 73,
	// R3a fix round: such a service runs, but its socket folder is not as
	// it made it (site_php_service_problems.go).
	"site_php_socket_unsafe": 74,
	// R3a fix round (L-S2): such a service runs from a file the owner
	// changed, kept; its limits there are the owner's.
	"site_php_owner_file": 75,
	// R3a second fix round (N-B1): such a service's configuration listens
	// where an earlier build put the socket; Apply writes it anew.
	"site_php_socket_earlier": 76,
	// R4a: a site whose system account is another subscription's PostgreSQL
	// user, which PostgreSQL lets in without a password (pg_peer_audit.go).
	// Joined after alpha.157's kinds.
	"postgresql_role_account": 77,
	// R4a: what websites may reach on this server (site_reach.go). Joined
	// after alpha.158's kinds.
	"reach_not_installed":     78,
	"reach_missing":           79,
	"reach_not_loadable":      80,
	"reach_turned_off":        81,
	"reach_file_changed":      82,
	"reach_owner_file_broken": 83,
	"reach_entry_failed":      84,
	// R4a fix round: the step that never ran, the owner's "off" with the
	// table still loaded, the owner's file without CelikPanel's sets, a
	// refused program start and an owner entry no site has now.
	"reach_not_run":            85,
	"reach_off_loaded":         86,
	"reach_kept_sets_missing":  87,
	"reach_start_refused":      88,
	"reach_owner_entry_unused": 89,
	// Per site, what the table refused in the last 24 hours (review L-B2).
	"reach_seen":      90,
	"reach_seen_more": 91,
	// Second boundary review (B-1): a site whose code tried many ports.
	"reach_seen_scan": 92,
	// S-1: tcp_syncookies is 2, the socketless drop is left out.
	"reach_syncookies_always": 93,
	// S-4, S-5, S-6: a program running as the web server's account, a site
	// listening on ports that are not its own, a lowered unprivileged start.
	"reach_web_account":    94,
	"reach_wide_listen":    95,
	"reach_low_port_start": 96,
	// Third fix round (N-S2): a site limited without its programs' ports.
	"reach_ports_unproven": 97,
	// Fifth fix round (S-5, S-2): a list of refused attempts nearly full; a
	// fixed closed port inside the local port range.
	"reach_seen_full":       98,
	"reach_local_range_low": 99,
	// Fix round 7 (9 Dec 2026): this server has no nftables, so the table
	// cannot be put in place.
	"reach_unsupported": 100,
	// Fix round 8: the table is not in place and no error of an attempt is
	// known (after the step after the start has ended).
	"reach_not_in_place": 101,
	// 10 Dec 2026: site units that do not carry the address block after the
	// step after the start (kept as the owner changed them, not changed now,
	// or not yet read by systemd).
	"site_address_block": 102,
	// 8 Dec 2026: the VPN's forward filter on a server that already ran the
	// VPN: an owner's configuration or table left alone, or a step that did
	// not finish (vpn_forward_filter.go). Joined after alpha.162's kinds and
	// the address block's 102.
	"vpn_forward_owner_changed": 103,
	"vpn_forward_failed":        104,
	// First fix round (10 Dec 2026): the line the owner removed, rules no
	// longer loaded, and a step that could not run.
	"vpn_forward_removed":  105,
	"vpn_forward_unloaded": 106,
	"vpn_forward_unknown":  107,
	// R4b (16 December 2026): site units not given the view of R4b (the one
	// hidden-paths list and the account's filtered account files), or one
	// restarted with it that does not run (site_view_problems.go).
	"site_view": 108,
	// 19 Dec 2026: Postfix's limit on one mailbox file stops delivery to the
	// mailboxes on this server (mail_policy_rpc.go).
	"mail_delivery_blocked": 109,
	// 20 Dec 2026: webmail's address the panel cannot give by itself; the
	// owner's part (webmail_address_auto.go).
	"webmail_address_waiting": 110,
	// 23 Dec 2026: mail that no antivirus scans (mail_virus_scan.go).
	"mail_virus_scan": 111,
	// 23 Dec 2026: remote copies of mailboxes that are late or need somebody
	// (mail_remote.go).
	"mail_remote": 112,
}

// collectMonitoringProblems builds the list. Each source is independent: one
// that cannot be read adds an Unknown entry and the others still answer.
func (p *Panel) collectMonitoringProblems(ctx context.Context, now time.Time) monitoringProblemsReport {
	return p.collectMonitoringProblemsFor(ctx, now, false)
}

// collectMonitoringProblemsFor: background is the once-a-minute alert check
// (alpha.127). It asks the Agent for the waiting operating-system updates at
// most hourly; a screen that is open keeps refreshing them every 10 minutes.
func (p *Panel) collectMonitoringProblemsFor(ctx context.Context, now time.Time, background bool) monitoringProblemsReport {
	report := monitoringProblemsReport{CheckedAt: metricsTime(now), Problems: []monitoringProblem{}, Unknown: []monitoringUnknown{}}
	add := func(problems []monitoringProblem, unknown *monitoringUnknown) {
		report.Problems = append(report.Problems, problems...)
		if unknown != nil {
			report.Unknown = append(report.Unknown, *unknown)
		}
	}
	db := p.db.GetDB()
	observations, scannedAt, unknown := p.problemScanObservations(ctx)
	// alpha.127: the minute-old service reading, where there is one, is
	// newer than the last component scan.
	host := p.managedServiceHostProfile()
	if unknown != nil {
		add(nil, unknown)
	} else {
		live, liveAt := overlayLiveServiceStatus(observations, host.PackageFamily, now)
		add(serviceProblems(live, host, scannedAt, liveAt, now))
		if services, ok := p.monitoredServices(ctx); ok {
			add(serviceRestartProblems(services, now), nil)
		}
	}
	diskUsed, diskTotal := monitoringReadDisk("/")
	disk, diskUnknown := diskProblems(diskUsed, diskTotal, now)
	if len(disk) > 0 {
		// alpha.135: past the disk-filling level, what deletions left is named
		// as something that can be freed now, and the action opens its list.
		if held := p.holdingForDashboard(ctx); held != nil {
			disk[0].HoldingCount, disk[0].HoldingBytes = held.Count, held.Bytes
			disk[0].Action = monitoringProblemAction{Kind: "open", To: "/maintenance#deletion-holding"}
		}
	}
	add(disk, diskUnknown)
	add(sustainedProblems(ctx, db, now))
	certificates, certificateUnknown := certificateProblems(ctx, db, now)
	add(certificates, certificateUnknown)
	add(p.mailQueueProblems(observations, now))
	add(mailDeliveryProblems(observations))
	add(p.mailVirusProblems(observations, now, background))
	if background {
		add(securityUpdateProblems(backgroundSecurityUpdates(p, now)))
	} else {
		add(securityUpdateProblems(monitoringSecurityUpdates(p)))
	}
	add(p.mailRemoteProblems(ctx))
	// alpha.127: the sites as the server itself reaches them.
	add(siteProblems(ctx, db, now, certificates))
	// Security release (20 November 2026): names and Node.js ports an
	// existing installation holds that the one name rule refuses today.
	add(p.namespaceProblems(ctx))
	// S4 R1: what the side doors step left for someone (side_doors.go).
	add(sideDoorsProblems(p.setting(ctx, settingSideDoorsState)), nil)
	// R4a: the reach table, as the step or the hourly read left it (site_reach.go).
	add(p.reachProblemsNow(ctx), nil)
	// 8 Dec 2026: the VPN's forward filter the step could not bring
	// (vpn_forward_filter.go).
	add(vpnForwardFilterProblems(p.setting(ctx, settingVPNForwardFilter)), nil)
	// S4 R1: site crontab lines not made in CelikPanel and at (side_doors_jobs.go).
	add(p.siteJobsProblems(ctx, db), nil)
	// S1b: PostgreSQL databases made before alpha.141 still open to other
	// accounts, from the last round (postgresql_public_access.go).
	add(pgPublicProblems(ctx, db), nil)
	// 20 Nov 2026: mail signed only for the sender's own domain, as the
	// Agent said at the Panel's last start (mail_signing_problem.go).
	add(mailSigningProblems(p.setting(ctx, settingMailSigningState)), nil)
	// 22 Nov 2026: an out-of-office reply whose address that is no longer the
	// mailbox's own could not be taken off the server (mail_autoresponder_own.go).
	add(autoresponderForeignProblems(ctx, db), nil)
	// alpha.144: webmail's address that still gives out plugin files
	// (webmail_address_problem.go).
	add(p.webmailAddressProblems(ctx), nil)
	// 20 Dec 2026: webmail's address the panel cannot give by itself, the
	// owner's part only (webmail_address_auto.go).
	add(p.webmailAutoProblems(ctx), nil)
	// alpha.145 lab, D1: a server change whose end this panel process could
	// not record (service_operation_settle.go).
	add(p.serviceOperationUnsettledProblems(ctx), nil)
	// S4 R2a: the sites' limits and the disk's (site_limits_view.go).
	add(p.siteLimitProblems(ctx, now), nil)
	add(diskEnforcementProblems(p.setting(ctx, settingHostingProjectQuota), diskLimitSet(ctx, db)), nil)
	// alpha.149: database users a plan's database limits did not reach
	// (database_limits_problems.go).
	add(p.databaseLimitsProblems(ctx), nil)
	// alpha.151: the remote database filter's timer an owner changed
	// (database_remote_filter_timer.go).
	add(databaseRemoteFilterTimerProblems(), nil)
	// Slice B1: the database tools' door - port 1924 held by the panel, a
	// Node.js site or another program, and the firewall that does not let it
	// in yet (dbtool_listener.go); one line per conflict (a site on 1924 is
	// not a node_port_reserved line: it keeps being rendered, point 1 of the
	// second fix round).
	add(p.dbToolsProblems(observations, unknown == nil), nil)
	// R3a part 5: sites' own PHP services that do not run
	// (site_php_service_problems.go).
	add(p.sitePHPServiceProblems(ctx, now), nil)
	markSiteDownByOwnPHP(report.Problems)
	// R4a: site accounts that are a PostgreSQL role crossing a boundary,
	// from the last hourly read (pg_peer_audit.go); the alert check is not
	// given the warning-level unrecorded lines (no alert mail by themselves).
	add(p.pgPeerProblems(background))
	// alpha.150 (D-048): the panel moving sites into their limits by itself.
	report.SiteMoveProgress = siteAutoMoveProgressNow()
	sort.SliceStable(report.Problems, func(i, j int) bool {
		a, b := report.Problems[i], report.Problems[j]
		if (a.Severity == "critical") != (b.Severity == "critical") {
			return a.Severity == "critical"
		}
		return problemKindOrder[a.Kind] < problemKindOrder[b.Kind]
	})
	return report
}

// handleMonitoringProblems: GET /api/v1/metrics/problems (administrator,
// through the /api/v1/metrics/ prefix). A read only.
func (p *Panel) handleMonitoringProblems(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if err := json.NewEncoder(w).Encode(p.collectMonitoringProblems(r.Context(), time.Now())); err != nil {
		log.Printf("encode monitoring problems: %v", err)
	}
}

// --- Components -------------------------------------------------------------

func (p *Panel) problemScanObservations(ctx context.Context) ([]serviceObservation, time.Time, *monitoringUnknown) {
	var data, scannedAt string
	err := p.db.GetDB().QueryRowContext(ctx,
		`SELECT data, scanned_at FROM service_scan_cache WHERE id = 1`).Scan(&data, &scannedAt)
	if err == sql.ErrNoRows {
		return nil, time.Time{}, &monitoringUnknown{Source: "services", Reason: "not_scanned"}
	}
	if err != nil {
		return nil, time.Time{}, &monitoringUnknown{Source: "services", Reason: "unreadable"}
	}
	snapshot, err := decodeScanCacheSnapshot(data)
	if err != nil {
		return nil, time.Time{}, &monitoringUnknown{Source: "services", Reason: "unreadable"}
	}
	at, _ := time.Parse(time.RFC3339, scannedAt)
	return snapshot.Observations, at, nil
}

// serviceProblems: an installed component of kind "service" whose status
// does not say running (the Dashboard's rule, lib/serviceStatus.ts). Tools
// and unit-less runtimes have no daemon to start and are never listed.
//
// alpha.130: each problem says when it was observed: the live reading's
// time (liveAt, by service id) or the scan's. A service no live reading
// covers is judged by the scan only while the scan is younger than
// problemServiceScanTrust; after that it is reported as not checked
// (Unknown "stale"), never as a current problem or as "no problem".
func serviceProblems(observations []serviceObservation, host core.ManagedServiceHostProfile, scannedAt time.Time, liveAt map[string]time.Time, now time.Time) ([]monitoringProblem, *monitoringUnknown) {
	if len(observations) == 0 {
		return nil, nil
	}
	scanTrusted := !scannedAt.IsZero() && !scannedAt.After(now.Add(time.Minute)) && now.Sub(scannedAt) <= problemServiceScanTrust
	var problems []monitoringProblem
	var unknown *monitoringUnknown
	for _, service := range catalogViewForHost(observations, host) {
		if service.Kind != core.KindService || service.IsInstalled == nil || !*service.IsInstalled {
			continue
		}
		observedAt, live := liveAt[service.ID]
		if !live {
			if !scanTrusted {
				unknown = &monitoringUnknown{Source: "services", Reason: "stale"}
				continue
			}
			observedAt = scannedAt
		}
		if serviceStatusRunning(service.Status) {
			continue
		}
		if unmanagedExim(core.GetManagedServiceByID(service.ID), host) {
			continue
		}
		unit := service.Unit
		if unit == "" {
			unit = service.ID
		}
		problems = append(problems, monitoringProblem{
			Key: "service:" + service.ID, Kind: "service_stopped", Severity: "critical", Actor: "administrator",
			Subject: service.ID, Name: service.Name, Unit: unit, ObservedAt: metricsTime(observedAt),
			Action: monitoringProblemAction{Kind: "start_service", To: "/components/" + url.PathEscape(service.ID)},
		})
	}
	return problems, unknown
}

// unmanagedExim: an installed Exim the panel does not manage here, by the
// Components list's own rule (components_listed.go: its row cannot be
// installed on this server and an installed copy is not kept manageable).
// D-055 slice S2: an Exim that came with Debian, which the panel neither
// installed nor runs, is not a "service stopped" problem; an Exim the panel
// can install and manage keeps its problem line like any other service.
// Fix round 1 (S6): Exim only; every other service keeps its line.
// Panelin yönetmediği Exim durduğunda sorun satırı çıkmaz.
func unmanagedExim(managed *core.ManagedService, host core.ManagedServiceHostProfile) bool {
	if managed == nil || managed.ID != core.EximServiceID {
		return false
	}
	return !componentManagedWhenInstalled(managed) && componentClosedHere(managed, host)
}

func serviceStatusRunning(status string) bool {
	normalized := strings.ToLower(strings.TrimSpace(status))
	return normalized == "running" || strings.Contains(normalized, "(running)")
}

// --- Disk --------------------------------------------------------------------

var monitoringReadDisk = func(path string) (used, total uint64) { return readDisk(path) }

func diskProblems(used, total uint64, now time.Time) ([]monitoringProblem, *monitoringUnknown) {
	if total == 0 {
		return nil, &monitoringUnknown{Source: "disk", Reason: "unreadable"}
	}
	percent := round1(float64(used) / float64(total) * 100)
	if percent < problemDiskWarning {
		return nil, nil
	}
	severity := "warning"
	if percent >= problemDiskCritical {
		severity = "critical"
	}
	return []monitoringProblem{{
		Key: "disk:/", Kind: "disk_full", Severity: severity, Actor: "server_owner", Subject: "/",
		Value: percent, ObservedAt: metricsTime(now),
		Action: monitoringProblemAction{Kind: "open", To: "/domains"},
	}}, nil
}

// --- CPU and memory sustained ------------------------------------------------

type sustainRow struct {
	at          time.Time
	cpu         float64
	memPercent  float64
	hasMemTotal bool
}

// sustainedAbove reports whether every row of the last window is at or above
// level, and the rows cover the window: the oldest is no later than a minute
// into it and no gap between rows is longer than two intervals. Rows are in
// time order. A short burst never qualifies; a missing stretch is not
// guessed.
func sustainedAbove(rows []sustainRow, now time.Time, window time.Duration, level float64, value func(sustainRow) (float64, bool)) bool {
	start := now.Add(-window)
	var inWindow []sustainRow
	for _, row := range rows {
		if !row.at.Before(start) && !row.at.After(now) {
			inWindow = append(inWindow, row)
		}
	}
	if len(inWindow) == 0 || inWindow[0].at.After(start.Add(time.Minute)) || now.Sub(inWindow[len(inWindow)-1].at) > 2*metricsInterval {
		return false
	}
	for i, row := range inWindow {
		v, ok := value(row)
		if !ok || v < level {
			return false
		}
		if i > 0 && row.at.Sub(inWindow[i-1].at) > 2*metricsInterval {
			return false
		}
	}
	return true
}

// sinceAbove walks back from the newest row while the value stays at or
// above level and returns the first row of that stretch.
func sinceAbove(rows []sustainRow, level float64, value func(sustainRow) (float64, bool)) time.Time {
	var since time.Time
	for i := len(rows) - 1; i >= 0; i-- {
		v, ok := value(rows[i])
		if !ok || v < level {
			break
		}
		if i < len(rows)-1 && rows[i+1].at.Sub(rows[i].at) > 2*metricsInterval {
			break
		}
		since = rows[i].at
	}
	return since
}

var (
	sustainCPU    = func(r sustainRow) (float64, bool) { return r.cpu, true }
	sustainMemory = func(r sustainRow) (float64, bool) { return r.memPercent, r.hasMemTotal }
)

// sustainedProblems reads the interval averages of the last hours. Only rows
// written as averages (cpu_peak present, alpha.126 and later) count: an
// older row is a 200 ms snapshot and proves nothing about ten minutes.
func sustainedProblems(ctx context.Context, db *sql.DB, now time.Time) ([]monitoringProblem, *monitoringUnknown) {
	rows, err := db.QueryContext(ctx, `
		SELECT ts, cpu, mem_used, mem_total FROM metrics_samples
		WHERE ts >= ? AND cpu_peak IS NOT NULL
		ORDER BY ts`, metricsTime(now.Add(-6*time.Hour)))
	if err != nil {
		return nil, &monitoringUnknown{Source: "metrics", Reason: "unreadable"}
	}
	defer rows.Close()
	var samples []sustainRow
	for rows.Next() {
		var ts string
		var cpu float64
		var memUsed, memTotal int64
		if err := rows.Scan(&ts, &cpu, &memUsed, &memTotal); err != nil {
			return nil, &monitoringUnknown{Source: "metrics", Reason: "unreadable"}
		}
		at, err := time.Parse(time.RFC3339, ts)
		if err != nil {
			continue
		}
		row := sustainRow{at: at, cpu: cpu}
		if memTotal > 0 {
			row.memPercent, row.hasMemTotal = float64(memUsed)/float64(memTotal)*100, true
		}
		samples = append(samples, row)
	}
	if rows.Err() != nil {
		return nil, &monitoringUnknown{Source: "metrics", Reason: "unreadable"}
	}
	var problems []monitoringProblem
	for _, check := range []struct {
		kind  string
		value func(sustainRow) (float64, bool)
	}{{"cpu_sustained", sustainCPU}, {"memory_sustained", sustainMemory}} {
		if !sustainedAbove(samples, now, problemSustainedWindow, problemSustainedLevel, check.value) {
			continue
		}
		latest, _ := check.value(samples[len(samples)-1])
		problem := monitoringProblem{
			Key: strings.TrimSuffix(check.kind, "_sustained"), Kind: check.kind, Severity: "warning", Actor: "server_owner",
			Value: round1(latest), ObservedAt: metricsTime(samples[len(samples)-1].at),
			Action: monitoringProblemAction{Kind: "open", To: "/monitoring"},
		}
		if since := sinceAbove(samples, problemSustainedLevel, check.value); !since.IsZero() {
			problem.Since = metricsTime(since)
		}
		problems = append(problems, problem)
	}
	return problems, nil
}

// --- Certificates ------------------------------------------------------------

// certificateProblems: an active certificate whose renewal failed (the
// panel's own renewal, or the operating system's certbot state that needs
// the administrator, D-040), or that expires in under 14 days. A
// certificate waiting for the owner's kept configuration file (D-031) has
// its own notice on the Dashboard and the domain page and is not repeated.
func certificateProblems(ctx context.Context, db *sql.DB, now time.Time) ([]monitoringProblem, *monitoringUnknown) {
	rows, err := db.QueryContext(ctx, `
		SELECT d.name, c.expires_at, COALESCE(c.renewal_status, '')
		FROM ssl_certificates c
		JOIN domains d ON d.id = c.domain_id
		WHERE c.status = 'active'
		ORDER BY d.name`)
	if err != nil {
		return nil, &monitoringUnknown{Source: "certificates", Reason: "unreadable"}
	}
	defer rows.Close()
	var problems []monitoringProblem
	var unknown *monitoringUnknown
	for rows.Next() {
		var name, expires, renewal string
		if err := rows.Scan(&name, &expires, &renewal); err != nil {
			return problems, &monitoringUnknown{Source: "certificates", Reason: "unreadable"}
		}
		if renewal == sslWaitingForOwner {
			continue
		}
		expiry, ok := parseCertTime(expires)
		if !ok {
			unknown = &monitoringUnknown{Source: "certificates", Reason: "unreadable"}
			continue
		}
		days := int(expiry.Sub(now).Hours() / 24)
		failed := renewal == "failed"
		if state, native := strings.CutPrefix(renewal, nativeRenewalStatusPrefix); native && transport.SiteRenewalStateIsProblem(state) {
			failed = true
		}
		kind := ""
		switch {
		case !expiry.After(now):
			kind = "certificate_expired"
		case failed:
			kind = "certificate_renewal_failed"
		case days < problemCertificateDays:
			kind = "certificate_expiring"
		default:
			continue
		}
		severity := "warning"
		if kind == "certificate_expired" || days <= problemCertificateCrit {
			severity = "critical"
		}
		problems = append(problems, monitoringProblem{
			Key: "certificate:" + name, Kind: kind, Severity: severity, Actor: "administrator",
			Subject: name, Value: float64(days),
			Action: monitoringProblemAction{Kind: "open", To: "/domains/" + url.PathEscape(name) + "?tab=ssl"},
		})
	}
	if rows.Err() != nil {
		return problems, &monitoringUnknown{Source: "certificates", Reason: "unreadable"}
	}
	return problems, unknown
}

// --- Mail queue --------------------------------------------------------------

// mailQueueReading is the last summary of the Postfix queue. It is read in
// the background at most every five minutes, and only while this list is
// being looked at; the Postfix page reads the full queue itself.
type mailQueueReading struct {
	mu         sync.Mutex
	summary    core.PostfixSummary
	installed  bool
	at         time.Time
	failedAt   time.Time
	refreshing bool
	// The mail policy's delivery_blocked, read in the same round (19 Dec
	// 2026): blocked and blockedBy are the last known reading, policyAt its
	// time; policyFailed says the latest read failed, which keeps them.
	blocked      string
	blockedBy    []string
	policyAt     time.Time
	policyFailed bool
}

var mailQueueProblemReading mailQueueReading

var startMailQueueRead = func(run func()) { go run() }

var readMailQueueSummary = func(p *Panel, ctx context.Context) (core.PostfixQueueResult, error) {
	var result core.PostfixQueueResult
	err := p.callAgentContext(ctx, "Agent.PostfixQueue", &transport.Empty{}, &result)
	return result, err
}

func postfixInstalled(observations []serviceObservation) bool {
	for _, observation := range observations {
		if observation.ID == "postfix" && observation.IsInstalled {
			return true
		}
	}
	return false
}

func (p *Panel) mailQueueProblems(observations []serviceObservation, now time.Time) ([]monitoringProblem, *monitoringUnknown) {
	if !postfixInstalled(observations) {
		return nil, nil
	}
	c := &mailQueueProblemReading
	c.mu.Lock()
	defer c.mu.Unlock()
	fresh := !c.at.IsZero() && now.Sub(c.at) < problemMailQueueFresh
	waiting := !c.failedAt.IsZero() && now.Sub(c.failedAt) < problemMailQueueRetry
	if !fresh && !waiting && !c.refreshing {
		c.refreshing = true
		startMailQueueRead(func() {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			result, err := readMailQueueSummary(p, ctx)
			// One cheap read of the mail policy in the same round, unless the
			// queue said Postfix is not installed. It only reads.
			// Aynı turda posta politikasının tek bir okuması; yalnız okur.
			var policy transport.MailPolicyResponse
			policyErr := errMailPolicyNotRead
			if err != nil || result.Installed {
				policy, policyErr = readMailPolicyBlocked(p, ctx)
			}
			c.mu.Lock()
			defer c.mu.Unlock()
			c.refreshing = false
			switch {
			case policyErr == nil:
				c.blocked, c.blockedBy, c.policyAt, c.policyFailed = policy.Policy.DeliveryBlocked, policy.Policy.BlockedBy, time.Now(), false
			case policyErr != errMailPolicyNotRead:
				log.Printf("monitoring: mail policy could not be read: %v", policyErr)
				c.policyFailed = true
			}
			if err != nil {
				log.Printf("monitoring: mail queue summary could not be read: %v", err)
				c.failedAt = time.Now()
				return
			}
			c.summary, c.installed, c.at, c.failedAt = result.Summary, result.Installed, time.Now(), time.Time{}
		})
	}
	if c.at.IsZero() {
		if waiting && !c.refreshing {
			return nil, &monitoringUnknown{Source: "mail_queue", Reason: "unreadable"}
		}
		return nil, &monitoringUnknown{Source: "mail_queue", Reason: "checking"}
	}
	if !c.installed || c.summary.Deferred <= problemMailDeferred {
		return nil, nil
	}
	return []monitoringProblem{{
		Key: "mail_queue", Kind: "mail_queue_deferred", Severity: "warning", Actor: "administrator",
		Value: float64(c.summary.Deferred), ObservedAt: metricsTime(c.at),
		Action: monitoringProblemAction{Kind: "open", To: "/components/postfix"},
	}}, nil
}

// errMailPolicyNotRead: the round did not read the policy (Postfix is not
// installed).
var errMailPolicyNotRead = errors.New("mail policy not read")

// readMailPolicyBlocked is the Postfix page's own read (Agent.GetMailPolicy);
// a refusal (unreadable, not installed) is a read that failed.
var readMailPolicyBlocked = func(p *Panel, ctx context.Context) (transport.MailPolicyResponse, error) {
	var resp transport.MailPolicyResponse
	if err := p.callAgentContext(ctx, "Agent.GetMailPolicy", &transport.Empty{}, &resp); err != nil {
		return resp, err
	}
	if resp.Error != "" || resp.Code != "" {
		return resp, errors.New("refused: " + resp.Code)
	}
	return resp, nil
}

// mailDeliveryProblems (19 Dec 2026): Postfix cannot deliver mail to the
// mailboxes on this server because of its two limits on one mailbox file,
// as the mail policy read in the mail queue's round says. The mail then
// waits in the active queue, which mail_queue_deferred does not count. The
// line opens the Postfix page, where its repair is; this list never repairs.
// A read that failed is said as unknown and keeps a problem it knew (D-024).
// mailDeliveryProblems: Postfix iki tek posta dosyası sınırı yüzünden bu
// sunucudaki posta kutularına teslim edemiyor. Satır Postfix sayfasını açar;
// bu liste onarmaz. Başarısız okuma bilinmeyendir ve bilinen sorunu korur.
func mailDeliveryProblems(observations []serviceObservation) ([]monitoringProblem, *monitoringUnknown) {
	if !postfixInstalled(observations) {
		return nil, nil
	}
	c := &mailQueueProblemReading
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.at.IsZero() && !c.installed {
		return nil, nil
	}
	var unknown *monitoringUnknown
	switch {
	case c.policyFailed:
		unknown = &monitoringUnknown{Source: "mail_policy", Reason: "unreadable"}
	case c.policyAt.IsZero():
		unknown = &monitoringUnknown{Source: "mail_policy", Reason: "checking"}
	}
	if c.blocked == "" {
		return nil, unknown
	}
	// A value Postfix refuses is corrected on the server, not by the repair.
	// Postfix'in reddettiği değeri sunucu sahibi sunucuda düzeltir.
	actor := "administrator"
	if c.blocked == transport.MailPolicyBlockedFileLimitInvalid {
		actor = "server_owner"
	}
	// The code is part of the key (19 Dec 2026, review of #501): an alert row
	// keeps the subject it was opened with, and its mail is chosen from it, so
	// a change of case is a new alert, never an old one naming the wrong case.
	// A row an earlier release stored as "mail_delivery_blocked" is no longer
	// present and closes as any other alert does.
	// Kod anahtarın parçasıdır: uyarı satırı açıldığı konuyu tutar ve postası
	// ondan seçilir; durum değişirse yeni uyarı açılır.
	return []monitoringProblem{{
		Key: "mail_delivery_blocked:" + c.blocked, Kind: "mail_delivery_blocked", Severity: "critical", Actor: actor,
		Subject: c.blocked, Reason: c.blocked, Name: strings.Join(c.blockedBy, ", "), ObservedAt: metricsTime(c.policyAt),
		Action: monitoringProblemAction{Kind: "open", To: "/components/postfix"},
	}}, unknown
}

// --- Security updates --------------------------------------------------------

var monitoringSecurityUpdates = func(p *Panel) osUpdatesSummaryView { return osUpdatesSummary.view(p) }

func securityUpdateProblems(view osUpdatesSummaryView) ([]monitoringProblem, *monitoringUnknown) {
	switch view.State {
	case "checking":
		return nil, &monitoringUnknown{Source: "security_updates", Reason: "checking"}
	case "ready":
	default:
		return nil, &monitoringUnknown{Source: "security_updates", Reason: "unreadable"}
	}
	if view.Pending != nil && view.Pending.State == "busy" {
		// Another package operation holds the lock; the count follows.
		return nil, &monitoringUnknown{Source: "security_updates", Reason: "checking"}
	}
	if view.Pending == nil || view.Pending.State != "known" {
		return nil, &monitoringUnknown{Source: "security_updates", Reason: "unreadable"}
	}
	if view.Pending.SecurityState != "" && view.Pending.SecurityState != "known" {
		// pacman without arch-audit: which updates fix security problems is
		// not known, so neither a problem nor "none" is claimed.
		return nil, &monitoringUnknown{Source: "security_updates", Reason: "unreadable"}
	}
	if view.Pending.Security <= 0 {
		return nil, nil
	}
	return []monitoringProblem{{
		Key: "security_updates", Kind: "security_updates", Severity: "warning", Actor: "administrator",
		Value: float64(view.Pending.Security), ObservedAt: view.CheckedAt,
		Action: monitoringProblemAction{Kind: "open", To: "/security"},
	}}, nil
}
