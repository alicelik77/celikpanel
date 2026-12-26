package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/alicelik/celikpanel/internal/auth"
	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/db"
	"github.com/alicelik/celikpanel/internal/fileaccess"
	"github.com/alicelik/celikpanel/internal/licensing"
	"github.com/alicelik/celikpanel/internal/recoveryobs"
	"github.com/alicelik/celikpanel/internal/repositories"
	"github.com/alicelik/celikpanel/internal/secrets"
	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/transport"
)

const (
	panelHTTPReadHeaderTimeout = 10 * time.Second
	panelHTTPReadTimeout       = 5 * time.Minute
	panelHTTPWriteTimeout      = 30 * time.Minute
	panelHTTPIdleTimeout       = 2 * time.Minute
)

func newPanelHTTPServer(addr string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: panelHTTPReadHeaderTimeout,
		ReadTimeout:       panelHTTPReadTimeout,
		WriteTimeout:      panelHTTPWriteTimeout,
		IdleTimeout:       panelHTTPIdleTimeout,
	}
}

// emitPanelVersion answers --version (also -version, version) and nothing
// else: it prints the version before any flag, database or listener
// (alpha.124: an unknown --version once started a second full agent).
func emitPanelVersion(args []string, output io.Writer) bool {
	if len(args) != 1 || (args[0] != "--version" && args[0] != "-version" && args[0] != "version") {
		return false
	}
	_, _ = fmt.Fprintf(output, "CelikPanel panel %s (commit %s)\n", buildVersion, buildCommit)
	return true
}

// panelPositionalArguments refuses words the panel does not take: flags are
// checked by the flag package (exit 2); a bare word would otherwise be
// ignored and the full panel would start.
func panelPositionalArguments(rest []string) error {
	if len(rest) == 0 {
		return nil
	}
	return fmt.Errorf("unknown argument %q: nothing was started or changed (the panel is started by systemd: sudo systemctl start celikpanel-panel; for the version: panel --version)", rest[0])
}

func emitPanelBuildIdentity(args []string, output io.Writer) bool {
	if len(args) != 1 || args[0] != "--inspect-build-identity" {
		return false
	}
	_, _ = fmt.Fprintf(output, "version=%s\ncommit=%s\n", buildVersion, buildCommit)
	return true
}

type Panel struct {
	license       *licensing.Manager
	agentClient   *transport.ReconnectingClient
	db            *db.SQLiteDB
	orchestrator  *services.SiteOrchestrator
	sessions      *auth.SessionStore
	users         repositories.UserRepository
	secrets       *secrets.Box
	secureCookies bool
	// signinCookieNamesSince is when this installation first ran a panel
	// that sets the __Host- sign-in cookie names (signin_cookies.go); zero
	// when unknown, which carries no plain-named session over.
	signinCookieNamesSince time.Time
	// signinProofSince is when this installation first ran a panel that
	// hands out the sign-in proof (signin_proof.go); zero when unknown, which
	// carries no session from before it.
	signinProofSince time.Time
	// signinProofCarryUntil ends the carry of the administrator sessions
	// that existed when this process started, on its monotonic clock
	// (signinProofMonotonic); set only by the start that wrote
	// signinProofSince (loadSigninProofSince), zero otherwise: no carry.
	signinProofCarryUntil time.Duration
	// signinProofCarriedKeys are the auth.SessionKey of the sessions that
	// existed when that start wrote the moment: the only ones carried.
	signinProofCarriedKeys map[string]struct{}
	loginLimiter           *rateLimiter
	// signin is the sign-in's brake per user name and its password door, in
	// memory only (signin_brake.go).
	signin      signinGuard
	demoMode    bool
	startupGate *panelHTTPStartupGate
	// dbTools is the database tools' door on port 1924 (slice B1,
	// dbtool_gate.go): its passes, tools sessions, listener and firewall
	// step, in memory only.
	dbTools dbToolsState
	// dbManager is the database tool's door on port 1925 (slice S2b,
	// dbmanager_door.go): its passes, windows and listener, in memory only.
	dbManager dbManagerState
	// Screens' last-known DNS proofs (alpha.127, display_checks.go).
	displayChecks displayChecks
	// Site disk measurements run once per site (alpha.127, domain_usage_handlers.go).
	siteDiskMeasurements siteDiskMeasurements
	// listenerControl is the running HTTP server's listener set; a panel
	// port change adds and retires listeners through it (panel_port.go).
	listenerControl panelListenerControl
	// mailboxRecoverySends tracks the mailbox recovery mails sent after a
	// public answer (alpha.130, mailbox_recovery_handlers.go).
	mailboxRecoverySends sync.WaitGroup
	// requestIdentities answers a re-sent state-changing request from the row
	// of its first arrival instead of running it again (D-029). Handler tests
	// that call a handler directly leave it nil.
	// requestIdentities, yeniden gönderilen durum değiştiren isteği ikinci kez
	// çalıştırmak yerine ilk gelişinin satırından yanıtlar (D-029).
	requestIdentities *requestIdentityGuard
	// webmailReadinessProbe is injectable only so handler tests never need a
	// real Roundcube process. Production leaves it nil and uses the fixed,
	// Unix-socket-backed probe.
	webmailReadinessProbe func(context.Context) bool
	// webmailAuto is the one worker that gives webmail its address by itself
	// (webmail_address_auto.go); its state is recorded in panel_settings.
	webmailAuto webmailAutoWorker
	// serviceOperationAudited is set only by tests: it is told every
	// service operation audit action after its row is written, because a
	// durable operation's audit is written after its terminal state (and the
	// lock) and a test must not read the audit trail before it.
	serviceOperationAudited func(action string)
	// auditPending holds audit rows the database has not taken yet
	// (audit_durable.go); its file is set at start, tests keep it in memory.
	auditPending auditPendingQueue
	// suspensionNative replaces the Agent for suspension operations in tests
	// (nil in production); suspensionWorker runs them (suspension_run.go).
	suspensionNative suspensionNative
	suspensionWorker suspensionWorkerState
	// emergencyNative replaces the Agent for security emergency operations
	// in tests (nil in production); emergencyWorker runs them (D-043).
	emergencyNative emergencyNative
	emergencyWorker emergencyWorkerState
	// rotationNative replaces the Agent for transfer credential rotation in
	// tests (nil in production; transfer_rotation.go).
	rotationNative rotationNative
	// databaseAccessNative replaces the Agent for a database's added users
	// in tests (nil in production; database_access_users_change.go).
	databaseAccessNative databaseAccessNative
	// alpha.118 (D-044): trafficCollector, trafficRender, diskMeasurer and
	// mailQuota replace the Agent in tests (nil in production);
	// usageWorker runs the traffic, disk and mail quota work (usage_worker.go).
	trafficCollector trafficCollector
	trafficRender    func(ctx context.Context, domainID int) error
	diskMeasurer     diskMeasurer
	mailQuota        func(ctx context.Context) (transport.MailQuotaReconcileResponse, error)
	// uploadBlockNative closes or opens a subscription's FTP/SFTP and PHP
	// uploads (disk_usage.go); nil asks the Agent.
	uploadBlockNative func(ctx context.Context, subscriptionID int, blocked bool) (string, error)
	usageWorker       usageWorkerState
	// lastUpdateAttempt is injectable only for handler tests. Production leaves
	// it nil and reads the native recovery observations directly.
	lastUpdateAttempt func(commit string) (recoveryobs.Attempt, bool)
	// recoveryStatus is injectable only for handler tests. Production leaves
	// it nil and reads the native recovery observation of a failed update.
	recoveryStatus func(requestID string) recoveryobs.Status
	// pkgFamily caches the host's package-manager family ("apt", "pacman").
	// It is a property of the machine and never changes while the panel runs,
	// so it is asked once instead of being persisted with the service scan —
	// scan data goes stale, a memoised host fact cannot.
	// pkgFamily, makinenin paket-yöneticisi ailesini ("apt", "pacman")
	// önbelleğe alır. Makinenin özelliğidir ve panel çalışırken hiç değişmez;
	// bu yüzden servis taramasıyla birlikte kalıcılaştırılmak yerine bir kez
	// sorulur — tarama verisi bayatlar, bellekteki makine gerçeği bayatlayamaz.
	pkgFamilyMu  sync.Mutex
	pkgFamilyVal string
	// hostPlatformResolutionMu guards the context-aware shared identity flight.
	// Mutating callers authorize against one published result without holding
	// a mutex across the HostPlatform RPC.
	hostPlatformResolutionMu sync.Mutex
	hostPlatformResolution   *agentRPCHostIdentityResolution
	// hostPlatformVal is the verified identity behind distribution-specific
	// capability decisions. PkgFamily remains for backward-compatible package
	// code, but dnf alone can never qualify a preview target.
	hostPlatformVal   transport.HostPlatformResponse
	hostPlatformKnown bool
	// degraded records subsystems whose startup repair failed. The panel still
	// serves; only that subsystem's mutations are held, with the stored code.
	// degraded, açılış onarımı başarısız olan alt sistemleri kaydeder. Panel
	// yine hizmet verir; yalnız o alt sistemin değişiklikleri saklanan kodla
	// birlikte tutulur.
	degradedMu sync.RWMutex
	degraded   map[string]degradedSubsystem
	// startupPackages: the question asked while a failed start waits for
	// unfinished packages (startup_packages.go).
	startupPackages startupPackages
	// serviceScanMu coalesces page-triggered service scans. A first visit,
	// React StrictMode and multiple open tabs must not probe the host in
	// parallel.
	serviceScanMu sync.Mutex
	// serviceMutationMu is the in-process lease shared by durable installs and
	// every remaining synchronous component mutation. TryLock makes competing
	// requests fail fast instead of racing between an active-operation check
	// and the actual machine change.
	serviceMutationMu mutationLease
	serverSetupMu     sync.Mutex
	serverSetupProbe  func(context.Context, serverSetupDraft) ([]serverSetupCheck, error)
	// serverSetupInstallPreview replaces the Agent's read-only install
	// simulation for the setup review in tests (nil in production).
	serverSetupInstallPreview func(context.Context, transport.ServiceInstallPreviewRequest) (transport.ServiceInstallPreviewResponse, error)
	// serverSetupStepOverride lets a test answer one setup step's call
	// (handled=true) instead of the real step; production leaves it nil.
	serverSetupStepOverride func(context.Context, serverSetupExecutionStep) (done bool, err error, handled bool)
	// serverSetupPeerInspectionCall lets a test answer the automatic
	// deletion-check setup's Agent calls (nil: the real Agent).
	serverSetupPeerInspectionCall func(ctx context.Context, method string, args, reply any) error
	// dnsTopologyMu serializes every request-time DNS identity mutation. The
	// setup endpoint and the two legacy endpoints share agent state and one
	// SQLite tuple; their snapshot/apply/commit/rollback sequences must never
	// interleave.
	dnsTopologyMu sync.Mutex
	// dnsPendingPublicationsState schedules the automatic re-check of pending
	// zone-sync V3 publications (dns_pending_publication.go); created lazily.
	dnsPendingPublicationsOnce  sync.Once
	dnsPendingPublicationsState *dnsPendingPublicationScheduler
	// mailMutationMu serializes the database/agent two-phase mail mutations.
	// Postfix maps are global files, so two tenants must not snapshot and
	// publish overlapping forwarding or mailbox states concurrently.
	mailMutationMu sync.Mutex
	// The automatic DKIM runner (domain_dkim_automatic.go): one background
	// pass at a time; a kick during a pass makes it go round once more.
	// automaticDKIMKicked replaces the background start in tests (nil in
	// production).
	dkimAutoMu          sync.Mutex
	dkimAutoRunning     bool
	dkimAutoAgain       bool
	automaticDKIMKicked func()
	// deletionsRunning: domain deletion requests running in this process,
	// so a status read says "running" instead of a moment of its state
	// (domain_deletion_running.go).
	deletionsRunning domainDeletionsRunning
	// remoteDNSDeletionsState schedules a joined server's own re-check of a
	// domain removal the main DNS server is still confirming (E-new-4).
	remoteDNSDeletionsOnce  sync.Once
	remoteDNSDeletionsState *remoteDNSDeletionScheduler
	// dnsEnginePreviews holds short-lived, one-use authorizations for the
	// separately confirmed DNS engine cutover endpoint.
	dnsEnginePreviews dnsEnginePreviewCache
	// Update discovery (D-035, system_update_discovery.go): the scheduled
	// read-only check, the lock of its stored result, and when this Panel last
	// admitted an update start (Unix nanoseconds), which the check stays away
	// from. Nil and zero in handler tests.
	updateDiscovery   *panelUpdateDiscoveryScheduler
	updateDiscoveryMu sync.Mutex
	updateAdmittedAt  atomic.Int64
	// startedAt (alpha.134): when this panel process started; the rewrite of
	// database rights waits a few minutes after it (database_grant_forms.go).
	startedAt atomic.Int64
	// The request id of that admitted start, read by the deferred startup
	// mail work so it waits while the Agent reports the update queued or
	// running (a124 lab, startup_deferred_mail.go). Nil when none.
	updateAdmittedRequest atomic.Pointer[string]
	// A completed check's result kept in memory while an update or another
	// change held the server; written on the next idle pass. Guarded by
	// updateDiscoveryMu.
	updateDiscoveryPending *panelUpdateDiscoveryRecord
	// One release check at a time (alpha.103): the scheduled check, the
	// "Check for updates" button and the check made when the update screen
	// opens wait for each other; none runs beside another. Zero value ready.
	updateCheckGate panelUpdateCheckGate
	// rightsInstalledOfferings replaces the Agent's installed list in tests
	// (rights_gate.go installedOfferingIDs); nil in production.
	rightsInstalledOfferings func(context.Context) ([]string, error)
	// The DNS page's overview (alpha.115, dns_overview.go): its network edges,
	// set only by tests before the first read (nil in production), and the
	// one shared answer per panel. Zero value ready.
	dnsOverviewSeams *dnsOverviewSeams
	dnsOverviewCache dnsOverviewCache
	// The server setup link (alpha.114): the join rate limit and the seams a
	// test sets on its own panel (server_setup_peer_link.go).
	setupLink serverSetupLinkState
	// The VPN filter's step and hourly read (vpn_forward_filter.go): whether
	// the Panel's start armed them and whether the read is running. Zero
	// value ready; never armed in handler tests.
	vpnForwardFilter vpnForwardFilterWatch
}

type domainSubroute struct {
	domainID int
	kind     string
	methods  []string
}

// strictRouteSegments parses URL path segments without letting encoded
// separators or dot-segments change the route shape after dispatch.
func strictRouteSegments(r *http.Request, prefix string) ([]string, bool) {
	if r == nil || r.URL == nil {
		return nil, false
	}
	escapedPath := r.URL.EscapedPath()
	if !strings.HasPrefix(escapedPath, prefix) {
		return nil, false
	}
	rest := strings.TrimPrefix(escapedPath, prefix)
	if rest == "" || strings.HasSuffix(rest, "/") || strings.Contains(rest, "//") {
		return nil, false
	}
	escapedSegments := strings.Split(rest, "/")
	segments := make([]string, 0, len(escapedSegments))
	for _, escapedSegment := range escapedSegments {
		lower := strings.ToLower(escapedSegment)
		if strings.Contains(lower, "%2e") || strings.Contains(lower, "%2f") ||
			strings.Contains(lower, "%5c") || strings.Contains(lower, "%25") {
			return nil, false
		}
		segment, err := url.PathUnescape(escapedSegment)
		if err != nil || segment == "" || segment == "." || segment == ".." ||
			strings.ContainsAny(segment, "/\\\x00\r\n") {
			return nil, false
		}
		segments = append(segments, segment)
	}
	return segments, true
}

func strictPositiveID(segment string) (int, bool) {
	id, err := strconv.Atoi(segment)
	return id, err == nil && id > 0 && strconv.Itoa(id) == segment
}

func routeAllows(method string, allowed []string) bool {
	for _, candidate := range allowed {
		if method == candidate {
			return true
		}
	}
	return false
}

func rejectRouteMethod(w http.ResponseWriter, allowed []string) {
	w.Header().Set("Allow", strings.Join(allowed, ", "))
	http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
}

func matchDomainSubroute(r *http.Request) (domainSubroute, bool) {
	segments, ok := strictRouteSegments(r, "/api/v1/domains/")
	if !ok {
		return domainSubroute{}, false
	}
	domainID, ok := strictPositiveID(segments[0])
	if !ok {
		return domainSubroute{}, false
	}
	match := domainSubroute{domainID: domainID}
	tail := segments[1:]
	key := strings.Join(tail, "/")
	getPost := []string{http.MethodGet, http.MethodPost}
	switch key {
	case "":
		match.kind, match.methods = "delete", []string{http.MethodDelete}
	case "deletion-status":
		match.kind, match.methods = "deletion-status", []string{http.MethodGet}
	case "hosting":
		match.kind, match.methods = "hosting", []string{http.MethodGet, http.MethodPut}
	case "app/status", "app/logs":
		match.kind, match.methods = "app", []string{http.MethodGet}
	case "app/start", "app/stop", "app/restart":
		match.kind, match.methods = "app", []string{http.MethodPost}
	case "app/account":
		// alpha.107 (D-038 §6): which account the application runs as.
		match.kind, match.methods = "app-account", getPost
	case "app/node-version":
		// alpha.107 (D-038 §9): move a site to another Node.js patch, with proof.
		match.kind, match.methods = "app-node-version", []string{http.MethodPost}
	case "app/packages":
		// alpha.127: npm install and build in the site sandbox.
		match.kind, match.methods = "app-packages", getPost
	case "app/env":
		// alpha.128: the Node.js site's environment variables. Not mapped
		// for additional users: the values are the owner's secrets.
		match.kind, match.methods = "app-env", getPost
	case "program/virus-scan":
		// beta.10: may the site's program ask the virus scanner. Not mapped
		// for additional users, like the program's other settings.
		match.kind, match.methods = "program-virus-scan", []string{http.MethodGet, http.MethodPut}
	case "php":
		match.kind, match.methods = "php", getPost
	case "php/pool":
		match.kind, match.methods = "php-pool", getPost
	case "php/settings":
		// alpha.128: the site's own PHP values within the plan's ceilings.
		match.kind, match.methods = "php-settings", []string{http.MethodGet, http.MethodPut}
	case "site-limits":
		// S4 R2a: the site's limits and when it reached them (read only).
		match.kind, match.methods = "site-limits", []string{http.MethodGet}
	case "site-limits/move":
		// S4 R2a: the administrator's move of the site's programs into its limits.
		match.kind, match.methods = "site-limits-move", []string{http.MethodPost}
	case "site-limits/preview":
		// S4 R2b: what the move would make of the site's crontab (read only).
		match.kind, match.methods = "site-limits-preview", []string{http.MethodGet}
	case "site-limits/tasks-undo":
		// S4 R2b: the administrator's "Put the tasks back into cron".
		match.kind, match.methods = "site-limits-tasks-undo", []string{http.MethodPost}
	case "site-limits/tasks-source":
		// S4 R2b fix round: a missing task file rebuilt (GET says what it
		// would contain).
		match.kind, match.methods = "site-limits-tasks-source", []string{http.MethodGet, http.MethodPost}
	case "general":
		match.kind, match.methods = "general", getPost
	case "aliases":
		match.kind, match.methods = "aliases", []string{http.MethodPost}
	case "dnssec":
		match.kind, match.methods = "dnssec", getPost
	case "ssl/mail":
		match.kind, match.methods = "ssl-mail", []string{http.MethodGet, http.MethodPut}
	case "ssl/coverage":
		// alpha.134: what the domain's certificate protects (read only).
		match.kind, match.methods = "ssl-coverage", []string{http.MethodGet}
	case "ssl/retry":
		match.kind, match.methods = "ssl-retry", []string{http.MethodPost}
	case "ssl/renewal":
		match.kind, match.methods = "ssl-renewal", []string{http.MethodPut}
	case "ssl/letsencrypt":
		match.kind, match.methods = "ssl-letsencrypt", []string{http.MethodPost}
	case "ssl/upload":
		match.kind, match.methods = "ssl-upload", []string{http.MethodPost}
	case "ssl/settings":
		match.kind, match.methods = "ssl-settings", []string{http.MethodPost}
	case "ssl":
		match.kind, match.methods = "ssl", []string{http.MethodGet, http.MethodDelete}
	case "git":
		// alpha.128 (G32): Git deploy of the site. Not mapped for additional users.
		match.kind, match.methods = "git", getPost
	case "git/key":
		match.kind, match.methods = "git-key", []string{http.MethodPost}
	case "git/deploy":
		match.kind, match.methods = "git-deploy", []string{http.MethodPost}
	case "copy":
		// alpha.128 (G8): copy this site into another site the caller manages.
		// Not mapped for additional users.
		match.kind, match.methods = "site-copy", getPost
	case "logs/retention":
		// alpha.128 (G27): how long the site's rotated logs are kept.
		match.kind, match.methods = "logs-retention", getPost
	case "logs/access", "logs/error", "logs/php":
		match.kind, match.methods = "logs", []string{http.MethodGet, http.MethodDelete}
	case "databases":
		match.kind, match.methods = "databases", getPost
	case "databases/tool-state":
		// Slice S3: the database tool's states for the domain's databases
		// (dbmanager_card.go). Not mapped for team members, and refused to
		// them by its own check.
		match.kind, match.methods = "database-tool-states", []string{http.MethodGet}
	case "files":
		match.kind, match.methods = "files", []string{http.MethodGet, http.MethodPost, http.MethodOptions}
	case "files/download":
		match.kind, match.methods = "files-download", []string{http.MethodGet}
	case "backups/schedule":
		match.kind, match.methods = "backup-schedule", []string{http.MethodGet, http.MethodPut, http.MethodDelete}
	case "backups/restore":
		match.kind, match.methods = "backup-restore", []string{http.MethodPost, http.MethodOptions}
	case "backups/download":
		match.kind, match.methods = "backup-download", []string{http.MethodGet}
	case "backups/contents":
		// What a backup of this site holds, measured before one is made.
		match.kind, match.methods = "backup-contents", []string{http.MethodGet}
	case "backups":
		match.kind, match.methods = "backups", []string{http.MethodGet, http.MethodPost, http.MethodDelete, http.MethodOptions}
	// alpha.118: remote backups of the site.
	case "backups/remote":
		match.kind, match.methods = "backup-remote", []string{http.MethodGet}
	case "backups/remote/policy":
		match.kind, match.methods = "backup-remote-policy", []string{http.MethodPut, http.MethodDelete}
	case "backups/remote/objects":
		match.kind, match.methods = "backup-remote-objects", []string{http.MethodGet}
	case "backups/remote/send":
		match.kind, match.methods = "backup-remote-send", []string{http.MethodPost}
	case "backups/remote/restore":
		match.kind, match.methods = "backup-remote-restore", []string{http.MethodPost}
	case "backups/remote/operation":
		match.kind, match.methods = "backup-remote-operation", []string{http.MethodGet}
	case "cron":
		match.kind, match.methods = "cron", []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodOptions}
	case "mail/health":
		match.kind, match.methods = "mail-health", []string{http.MethodGet}
	case "mail/accounts/password":
		match.kind, match.methods = "mail", []string{http.MethodPut}
	case "mail/accounts/recovery":
		// alpha.130: a mailbox's recovery address (read, set, remove).
		match.kind, match.methods = "mail", []string{http.MethodGet, http.MethodPut, http.MethodDelete}
	case "mail/accounts/empty":
		// alpha.128 (G20): remove every message of one mailbox.
		match.kind, match.methods = "mail", []string{http.MethodPost}
	case "mail/accounts/adopt":
		// alpha.144: the administrator records a mailbox found on the server
		// without a row in the panel (its mail is not touched).
		match.kind, match.methods = "mail", []string{http.MethodPost}
	case "mail/accounts":
		match.kind, match.methods = "mail", []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodOptions}
	case "mail/quota", "mail/rbl", "mail/setup", "mail/auth":
		match.kind, match.methods = "mail", []string{http.MethodGet, http.MethodOptions}
	case "mail/autoconfig":
		// alpha.130: "Set up now" for mail programs (the site file again and
		// the missing DNS records). Without this key the dispatcher answered
		// 404 and the button on the mailbox screen never worked (lab).
		match.kind, match.methods = "mail", []string{http.MethodPost, http.MethodOptions}
	case "mail/forwardings":
		// 21 Dec 2026: PUT changes a forwarder (review of PR #523: without it
		// every change answered 405 before reaching its handler).
		match.kind, match.methods = "mail", []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodOptions}
	case "mail/auth/dkim", "mail/auth/apply", "mail/auth/automatic":
		match.kind, match.methods = "mail", []string{http.MethodPost, http.MethodOptions}
	case "mail/catch-all":
		match.kind, match.methods = "mail", []string{http.MethodGet, http.MethodPut, http.MethodDelete, http.MethodOptions}
	case "mail/autoresponder":
		match.kind, match.methods = "mail", []string{http.MethodGet, http.MethodPut, http.MethodOptions}
	case "mail/options":
		// alpha.128 (G25): send only, and the reply for unknown addresses.
		match.kind, match.methods = "mail", []string{http.MethodGet, http.MethodPut, http.MethodOptions}
	case "mail/delivery":
		// alpha.128 (G9): what happened to this domain's mail (read only).
		match.kind, match.methods = "mail", []string{http.MethodGet, http.MethodOptions}
	case "mail/outgoing":
		// alpha.128: the domain's mailboxes, their hourly sending limits and use.
		match.kind, match.methods = "mail", []string{http.MethodGet, http.MethodPut, http.MethodOptions}
	case "mail/copy":
		// 20 Dec 2026: the domain's mail copy runs from another server (read).
		match.kind, match.methods = "mail", []string{http.MethodGet}
	case "mail/backups":
		// 23 Dec 2026: the nightly copies of the domain's mailboxes. Mail and
		// backup rights are both needed (mail_nights.go).
		match.kind, match.methods = mailNightRoute, getPost
	case "mail/restore":
		// Bringing mail back from those copies (mail_back.go).
		match.kind, match.methods = mailBackRoute, getPost
	case "mail/remote":
		// The remote copies of those (mail_remote_handlers.go).
		match.kind, match.methods = mailRemoteRoute, []string{http.MethodGet, http.MethodPut}
	case "mail/remote/send", "mail/remote/renew", "mail/remote/remove", "mail/remote/own":
		match.kind, match.methods = mailRemoteRoute, []string{http.MethodPost}
	case "mail/restore/status", "mail/restore/messages":
		match.kind, match.methods = mailBackRoute, []string{http.MethodGet}
	case "mail/restore/put", "mail/restore/stop":
		match.kind, match.methods = mailBackRoute, []string{http.MethodPost}
	case "mail/copy/check", "mail/copy/start", "mail/copy/stop":
		// Check reads only, Start and Stop change runs: all three are the
		// mail right's management (POST), never read-only access.
		match.kind, match.methods = "mail", []string{http.MethodPost}
	case "apps/install":
		match.kind, match.methods = "app-install", []string{http.MethodPost}
	case "apps":
		// alpha.118: the domain's application catalog (read only).
		match.kind, match.methods = "app-catalog", []string{http.MethodGet}
	case "service-apps":
		// alpha.118: AI and automation apps of the site (docs/AI-APPS.md).
		// Not mapped for additional users: installing runs a service under
		// the site's account and takes the owner's keys.
		match.kind, match.methods = "service-apps", []string{http.MethodGet}
	case "service-apps/install":
		match.kind, match.methods = "service-apps-install", []string{http.MethodPost}
	case "service-apps/update":
		match.kind, match.methods = "service-apps-update", []string{http.MethodPost}
	case "service-apps/control":
		match.kind, match.methods = "service-apps-control", []string{http.MethodPost}
	case "service-apps/logs":
		match.kind, match.methods = "service-apps-logs", []string{http.MethodGet}
	case "service-apps/secrets":
		match.kind, match.methods = "service-apps-secrets", []string{http.MethodPut}
	case "service-apps/uninstall":
		match.kind, match.methods = "service-apps-uninstall", []string{http.MethodPost}
	// alpha.119: the site's own program (docs/RUNTIME-APPS.md). Not mapped
	// for additional users: it runs code under the site's account.
	case "runtime-apps":
		match.kind, match.methods = "runtime-apps", []string{http.MethodGet}
	case "runtime-apps/create":
		match.kind, match.methods = "runtime-apps-create", []string{http.MethodPost}
	case "runtime-apps/settings":
		match.kind, match.methods = "runtime-apps-settings", []string{http.MethodPut}
	case "runtime-apps/deploy":
		match.kind, match.methods = "runtime-apps-deploy", []string{http.MethodPost}
	case "runtime-apps/control":
		match.kind, match.methods = "runtime-apps-control", []string{http.MethodPost}
	case "runtime-apps/env":
		match.kind, match.methods = "runtime-apps-env", []string{http.MethodPut}
	case "runtime-apps/logs":
		match.kind, match.methods = "runtime-apps-logs", []string{http.MethodGet}
	case "runtime-apps/remove":
		match.kind, match.methods = "runtime-apps-remove", []string{http.MethodPost}
	case "usage":
		match.kind, match.methods = "usage", []string{http.MethodGet}
	case "stats/visitors":
		// alpha.128 (G24): visitor statistics from the site's access log.
		match.kind, match.methods = "visitor-stats", []string{http.MethodGet}
	case "connection":
		match.kind, match.methods = "connection", []string{http.MethodGet}
	case "access":
		// alpha.117: FTP over TLS, SFTP and SSH of the site's account.
		// Not mapped for additional users: the account's password and
		// keys belong to the subscription's owner.
		match.kind, match.methods = "file-access", []string{http.MethodGet, http.MethodPut}
	case "access/preview":
		match.kind, match.methods = "file-access-preview", []string{http.MethodPost}
	case "access/logins":
		// alpha.128: additional FTP/SFTP logins, each closed into one folder
		// of the site. Not mapped for additional users either.
		match.kind, match.methods = "ftp-logins", []string{http.MethodGet, http.MethodPost}
	case "site-config":
		match.kind, match.methods = "site-config", []string{http.MethodGet}
	case "site-config/keep":
		match.kind, match.methods = "site-config-keep", []string{http.MethodPost}
	case "site-config/take":
		match.kind, match.methods = "site-config-take", []string{http.MethodPost}
	case "site-config/recreate":
		match.kind, match.methods = "site-config-recreate", []string{http.MethodPost}
	case "site-config/apply":
		match.kind, match.methods = "site-config-apply", []string{http.MethodPost}
	case "protected-dirs":
		// alpha.114: password-protected folders of the site.
		match.kind, match.methods = "site-protect", []string{http.MethodGet, http.MethodPost, http.MethodDelete}
	case "protected-dirs/users":
		match.kind, match.methods = "site-protect-users", []string{http.MethodPost, http.MethodDelete}
	case "redirects":
		// alpha.114: free-form redirects of the site.
		match.kind, match.methods = "site-redirects", []string{http.MethodGet, http.MethodPost, http.MethodDelete}
	case "web-settings":
		// alpha.128: the site's web server settings (site_web_settings.go).
		match.kind, match.methods = "web-settings", getPost
	case "web-settings/directives":
		match.kind, match.methods = "web-settings-directives", []string{http.MethodPost}
	case "web-settings/cache-clear":
		// alpha.128 (G28): empty the site's page cache.
		match.kind, match.methods = "web-settings-cache-clear", []string{http.MethodPost}
	case "dns/zone":
		match.kind, match.methods = "dns", getPost
	case "dns/records":
		match.kind, match.methods = "dns", []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete}
	// alpha.128 ops: G22 domain health strip (stored answers only).
	case "health":
		match.kind, match.methods = domainHealthKind, []string{http.MethodGet}
	default:
		if len(tail) == 2 && tail[0] == "aliases" {
			match.kind, match.methods = "aliases", []string{http.MethodDelete}
		} else if len(tail) == 2 && tail[0] == "apps" && validHexOperationID(tail[1]) {
			// alpha.118: remove an installed catalog application.
			match.kind, match.methods = "app-operation", []string{http.MethodDelete}
		} else if len(tail) == 3 && tail[0] == "apps" && validHexOperationID(tail[1]) && (tail[2] == "retry" || tail[2] == "credentials") {
			match.kind, match.methods = "app-operation", []string{http.MethodPost}
		} else if len(tail) == 3 && tail[0] == "access" && tail[1] == "logins" && fileaccess.ValidateLoginName(tail[2]) == nil {
			match.kind, match.methods = "ftp-logins", []string{http.MethodPut, http.MethodDelete}
		} else if len(tail) == 2 && tail[0] == "databases" {
			if _, ok := strictPositiveID(tail[1]); !ok {
				return domainSubroute{}, false
			}
			match.kind, match.methods = "database-delete", []string{http.MethodDelete}
		} else if kind, methods, ok := matchDatabaseUsersRoute(tail); ok {
			// alpha.129: the users of one database.
			match.kind, match.methods = kind, methods
		} else if kind, methods, ok := matchDatabaseToolsRoute(tail); ok {
			// alpha.128 (G7): the tools of one database.
			match.kind, match.methods = kind, methods
		} else {
			return domainSubroute{}, false
		}
	}
	return match, true
}

func (p *Panel) handleDomainSubroute(w http.ResponseWriter, r *http.Request) {
	match, ok := matchDomainSubroute(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	if !routeAllows(r.Method, match.methods) {
		rejectRouteMethod(w, match.methods)
		return
	}
	if !p.authorizeDomainSubroute(w, r, match.domainID, match.kind) {
		return
	}
	// D-042: the subscription's rights decide new use and changes.
	if !p.enforceDomainSubrouteRight(w, r, match.domainID, match.kind) {
		return
	}
	switch match.kind {
	case "delete":
		p.handleDeleteDomain(w, r)
	case "deletion-status":
		p.handleDomainDeletionStatus(w, r, match.domainID)
	case "hosting":
		p.handleDomainHosting(w, r, match.domainID)
	case "app":
		p.handleDomainApp(w, r, match.domainID)
	case "app-account":
		p.handleDomainAppAccount(w, r, match.domainID)
	case "app-node-version":
		p.handleDomainAppNodeVersion(w, r, match.domainID)
	case "app-packages":
		p.handleDomainAppInstall(w, r, match.domainID)
	case "php":
		p.handleDomainPHPSettings(w, r)
	case "php-pool":
		p.handleDomainPHPPool(w, r)
	case "php-settings":
		p.handleDomainPHPLimits(w, r, match.domainID)
	case "site-limits":
		p.handleDomainSiteLimits(w, r, match.domainID)
	case "site-limits-move":
		p.handleDomainSiteLimitsMove(w, r, match.domainID)
	case "site-limits-preview":
		p.handleDomainSiteLimitsPreview(w, r, match.domainID)
	case "site-limits-tasks-undo":
		p.handleDomainSiteTasksUndo(w, r, match.domainID)
	case "site-limits-tasks-source":
		p.handleDomainSiteTaskSource(w, r, match.domainID)
	case "general":
		p.handleDomainGeneralSettings(w, r)
	case "aliases":
		p.handleDomainAliases(w, r)
	case "dnssec":
		p.handleDomainDNSSEC(w, r, match.domainID)
	case "ssl-mail":
		p.handleDomainSSLMail(w, r, match.domainID)
	case "ssl-coverage":
		p.handleCertificateCoverage(w, r, match.domainID)
	case "ssl-retry":
		p.handleRetrySSLActivation(w, r)
	case "ssl-renewal":
		p.handleSSLRenewalSetting(w, r, match.domainID)
	case "ssl-letsencrypt":
		p.handleIssueLetsEncrypt(w, r)
	case "ssl-upload":
		p.handleUploadCertificate(w, r)
	case "ssl-settings":
		p.handleSSLSettings(w, r)
	case "ssl":
		p.handleDomainSSL(w, r)
	case "logs":
		p.handleDomainLogs(w, r)
	case "databases":
		p.handleDomainDatabases(w, r)
	case "database-delete":
		p.handleDeleteDatabase(w, r)
	case "database-tools", "database-export", "database-import", "database-import-upload", "database-copy", "database-check", "database-tool-pass",
		"database-tool-state", "database-tool-states":
		p.handleDatabaseTools(w, r, match.domainID, match.kind)
	case "database-users", "database-user", "database-user-password", "database-user-current-password":
		p.handleDatabaseUsersRoute(w, r, match.domainID, match.kind)
	case "files":
		p.handleDomainFiles(w, r)
	case "files-download":
		p.handleDomainFileDownload(w, r)
	case "backup-schedule":
		p.handleBackupSchedule(w, r, match.domainID)
	case "backup-restore":
		p.handleRestoreBackup(w, r)
	case "backup-download":
		p.handleDownloadBackup(w, r)
	case "backup-contents":
		p.handleBackupContents(w, r)
	case "backups":
		p.handleDomainBackups(w, r)
	case "backup-remote", "backup-remote-policy", "backup-remote-objects", "backup-remote-send",
		"backup-remote-restore", "backup-remote-operation":
		p.handleDomainRemoteBackup(w, r, match.domainID, match.kind)
	case "cron":
		p.handleDomainCronJobs(w, r)
	case "mail-health":
		p.handleMailHealth(w, r, match.domainID)
	case mailNightRoute:
		p.handleDomainMailNights(w, r, match.domainID)
	case mailBackRoute:
		p.handleDomainMailBack(w, r, match.domainID)
	case mailRemoteRoute:
		p.handleDomainMailRemote(w, r, match.domainID)
	case "mail":
		p.handleDomainMail(w, r)
	case "app-install":
		p.handleAppInstall(w, r, match.domainID)
	case "app-catalog":
		p.handleDomainAppCatalog(w, r, match.domainID)
	case "app-operation":
		p.routeAppOperation(w, r, match.domainID)
	case "service-apps", "service-apps-install", "service-apps-update", "service-apps-control",
		"service-apps-logs", "service-apps-secrets", "service-apps-uninstall":
		p.handleDomainServiceApps(w, r, match.domainID, match.kind)
	case "runtime-apps", "runtime-apps-create", "runtime-apps-settings", "runtime-apps-deploy", "runtime-apps-control",
		"runtime-apps-env", "runtime-apps-logs", "runtime-apps-remove":
		p.handleDomainRuntimeApps(w, r, match.domainID, match.kind)
	case "usage":
		p.handleDomainUsage(w, r)
	case "visitor-stats":
		p.handleVisitorStats(w, r, match.domainID)
	case "connection":
		p.handleDomainConnection(w, r, match.domainID)
	case "file-access":
		p.handleDomainFileAccess(w, r, match.domainID, false)
	case "file-access-preview":
		p.handleDomainFileAccess(w, r, match.domainID, true)
	case "ftp-logins":
		p.handleDomainFTPLogins(w, r, match.domainID)
	case "dns":
		p.handleDomainDNS(w, r)
	case "site-protect", "site-protect-users", "site-redirects":
		p.handleDomainSiteFeatures(w, r, match.domainID, match.kind)
	case "web-settings", "web-settings-directives":
		p.handleDomainWebSettings(w, r, match.domainID, match.kind)
	case "app-env":
		p.handleDomainNodeEnv(w, r, match.domainID)
	case "program-virus-scan":
		p.handleProgramVirusScan(w, r, match.domainID)
	case "web-settings-cache-clear":
		p.handleDomainPageCacheClear(w, r, match.domainID)
	case "logs-retention":
		p.handleDomainLogRetention(w, r, match.domainID)
	case "site-copy":
		p.handleDomainSiteCopy(w, r, match.domainID)
	case "git", "git-key", "git-deploy":
		p.handleDomainGitDeploy(w, r, match.domainID, match.kind)
	case "site-config":
		p.handleDomainSiteConfig(w, r, match.domainID, "")
	case "site-config-keep":
		p.handleDomainSiteConfig(w, r, match.domainID, "keep")
	case "site-config-take":
		p.handleDomainSiteConfig(w, r, match.domainID, "take")
	case "site-config-recreate":
		p.handleDomainSiteConfig(w, r, match.domainID, "recreate")
	case "site-config-apply":
		p.handleDomainSiteConfig(w, r, match.domainID, siteConfigActionApply)
	// alpha.128 ops: G22 domain health strip.
	case domainHealthKind:
		p.handleDomainHealth(w, r, match.domainID)
	default:
		http.NotFound(w, r)
	}
}

type databaseSubroute struct {
	resourceID int
	kind       string
	methods    []string
}

func matchDatabaseSubroute(r *http.Request, prefix string) (databaseSubroute, bool) {
	segments, ok := strictRouteSegments(r, prefix)
	if !ok {
		return databaseSubroute{}, false
	}
	resourceID, ok := strictPositiveID(segments[0])
	if !ok {
		return databaseSubroute{}, false
	}
	match := databaseSubroute{resourceID: resourceID}
	switch prefix {
	case "/api/v1/database-servers/":
		switch {
		case len(segments) == 1:
			match.kind, match.methods = "server-delete", []string{http.MethodDelete}
		case len(segments) == 2 && segments[1] == "databases":
			match.kind, match.methods = "server-databases", []string{http.MethodGet, http.MethodPost}
		case len(segments) == 2 && segments[1] == "users":
			match.kind, match.methods = "server-users", []string{http.MethodGet, http.MethodPost}
		// R-057. The panel's own account on this engine: read the password,
		// open the account or give it a new one, or take it away. Every one of
		// the three is administrator work and every one leaves an audit entry.
		// R-057. Panelin bu motordaki kendi hesabi.
		case len(segments) == 2 && segments[1] == "admin-account":
			match.kind, match.methods = "server-admin-account",
				[]string{http.MethodGet, http.MethodPost, http.MethodDelete}
		default:
			return databaseSubroute{}, false
		}
	case "/api/v1/databases/":
		switch {
		case len(segments) == 1:
			match.kind, match.methods = "database-delete", []string{http.MethodDelete}
		case len(segments) == 2 && segments[1] == "grants":
			match.kind, match.methods = "database-grants", []string{http.MethodGet, http.MethodPost}
		default:
			return databaseSubroute{}, false
		}
	case "/api/v1/database-users/":
		switch {
		case len(segments) == 1:
			match.kind, match.methods = "user-delete", []string{http.MethodDelete}
		// A new password (after a transfer, or whenever the owner wants one).
		case len(segments) == 2 && segments[1] == "password":
			match.kind, match.methods = "user-password", []string{http.MethodPost}
		default:
			return databaseSubroute{}, false
		}
	case "/api/v1/database-grants/":
		if len(segments) != 1 {
			return databaseSubroute{}, false
		}
		match.kind, match.methods = "grant-delete", []string{http.MethodDelete}
	default:
		return databaseSubroute{}, false
	}
	return match, true
}

func (p *Panel) handleDatabaseSubroute(w http.ResponseWriter, r *http.Request, prefix string) {
	match, ok := matchDatabaseSubroute(r, prefix)
	if !ok {
		http.NotFound(w, r)
		return
	}
	if !routeAllows(r.Method, match.methods) {
		rejectRouteMethod(w, match.methods)
		return
	}
	switch match.kind {
	case "server-delete":
		p.handleDeleteDatabaseV2Server(w, r)
	case "server-databases":
		if r.Method == http.MethodGet {
			p.handleListDatabasesV2(w, r)
		} else {
			p.handleCreateDatabaseV2(w, r)
		}
	case "server-users":
		if r.Method == http.MethodGet {
			p.handleListDatabaseUsers(w, r)
		} else {
			p.handleCreateDatabaseV2User(w, r)
		}
	case "server-admin-account":
		switch r.Method {
		case http.MethodGet:
			p.handleRevealDatabaseAdminAccountPassword(w, r)
		case http.MethodPost:
			p.handleProvisionDatabaseAdminAccount(w, r)
		default:
			p.handleRemoveDatabaseAdminAccount(w, r)
		}
	case "database-delete":
		p.handleDeleteDatabaseV2(w, r)
	case "database-grants":
		if r.Method == http.MethodGet {
			p.handleListDatabaseGrants(w, r)
		} else {
			p.handleGrantDatabaseAccess(w, r)
		}
	case "user-delete":
		p.handleDeleteDatabaseV2User(w, r)
	case "user-password":
		p.handleSetDatabaseUserPassword(w, r, match.resourceID)
	case "grant-delete":
		p.handleRevokeDatabaseAccess(w, r)
	default:
		http.NotFound(w, r)
	}
}

func main() {
	if handled, err := runLicenseCLI(os.Args[1:]); handled {
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	// This hidden read-only probe exits before flag parsing, database access,
	// RPC setup, sockets, or background work. The enrollment tool uses it to
	// prove the installed panel and agent are the exact same trusted build.
	if emitPanelBuildIdentity(os.Args[1:], os.Stdout) {
		return
	}
	if emitPanelVersion(os.Args[1:], os.Stdout) {
		return
	}
	// The updater's read-only startup readiness proof is a closed one-argument
	// mode. It exits before flag parsing, migrations, the listener and Agent.
	// Güncelleyicinin salt-okur açılış hazırlık kanıtı kapalı, tek bağımsız
	// değişkenli bir kiptir; migration, dinleyici ve Agent'tan önce çıkar.
	if handled, status := runStartupReadinessEntry(os.Args[1:], os.Stdout, os.Stderr); handled {
		os.Exit(status)
	}
	checkWALAwareServiceOperationsIdleFlag := flag.Bool("check-service-operations-idle-wal-aware", false, "Prove that the service operation queue is idle in a running database or a stopped database with a WAL, then exit")
	checkWALAwarePreLedgerServiceOperationsIdleFlag := flag.Bool("check-pre-ledger-service-operations-idle-wal-aware", false, "Prove that a running pre-ledger database or a stopped pre-ledger database with a WAL is safe to migrate, then exit")
	createAdmin := flag.Bool("create-admin", false, "Create or update an administrator, then exit / Bir yönetici oluştur ya da güncelle, sonra çık")
	var adminCredentialsFileFlag inheritedAdminCredentialsFileFlag
	flag.Var(&adminCredentialsFileFlag, "admin-credentials-file", "Read strict admin credentials JSON from bounded stdin; exact value must be -")
	var validateAdminCredentialsFileFlag inheritedAdminCredentialsFileFlag
	flag.Var(&validateAdminCredentialsFileFlag, "validate-admin-credentials-file", "Validate strict admin credentials JSON from bounded stdin without changing panel state; exact value must be -")
	insecureCookies := flag.Bool("insecure-cookies", false, "Send session cookies without the Secure flag (HTTP-only local dev) / Oturum çerezlerini Secure bayrağı olmadan gönder (yalnızca HTTP yerel geliştirme)")
	demo := flag.Bool("demo", false, "Development only: seed one account per role and show quick-login credentials on the login screen / Yalnızca geliştirme: her rol için hesap oluştur ve giriş ekranında hızlı-giriş bilgilerini göster")
	countUsersFlag := flag.Bool("count-users", false, "Print the number of users and exit (used by install.sh) / Kullanıcı sayısını yazıp çık (install.sh kullanır)")
	countUsersReadOnlyWALAwareFlag := flag.Bool("count-users-read-only-wal-aware", false, "Print the number of usable users from a read-only WAL-aware private snapshot, then exit")
	checkServiceOperationsIdleFlag := flag.Bool("check-service-operations-idle", false, "Exit successfully only when no queued or running service operation exists / Yalnızca sırada veya çalışan servis işlemi yoksa başarıyla çık")
	checkPreLedgerServiceOperationsIdleFlag := flag.Bool("check-pre-ledger-service-operations-idle", false, "Verify migration history through version 20 and reject partial service queue objects, then exit / 20. sürüme kadarki migration geçmişini doğrula ve yarım servis kuyruğu nesnelerini reddet, sonra çık")
	createServiceOperationSnapshotFlag := flag.String("create-service-operation-snapshot", "", "Create a transaction-consistent standalone panel database snapshot at this absolute path, then exit / Bu mutlak yolda işlem tutarlı bağımsız panel veritabanı anlık görüntüsü oluştur, sonra çık")
	restoreServiceOperationSnapshotFlag := flag.String("restore-service-operation-snapshot", "", "Offline root-only restore from this trusted absolute celikpanel.db; both services must be stopped and the inherited release guard must be held / Bu güvenilir mutlak celikpanel.db dosyasından çevrim dışı yalnız-root geri yükleme; iki servis durmalı ve devralınan yayın koruması tutulmalıdır")
	ensureServiceOperationRescueSnapshotFlag := flag.String("ensure-service-operation-rescue-snapshot", "", "Ensure the transaction-bound root-only recovery snapshot exists without changing the canonical database, then exit / Kanonik veritabanını değiştirmeden işleme bağlı yalnız-root kurtarma anlık görüntüsünün varlığını doğrula, sonra çık")
	provePreLedgerSnapshotEquivalenceFlag := flag.String("prove-pre-ledger-snapshot-equivalence", "", "Read-only root proof that this standalone active-update snapshot is logically equivalent to the WAL-aware canonical pre-ledger database, then exit / Bu bağımsız etkin-güncelleme anlık görüntüsünün WAL-duyarlı kanonik defter-öncesi veritabanına mantıksal olarak eşit olduğunu salt-okunur root kanıtıyla doğrula, sonra çık")
	releaseTransactionFDFlag := flag.Int("release-transaction-fd", -1, "Inherited descriptor that owns the global release transaction lock / Global yayın işlem kilidinin sahibi olan devralınmış descriptor")
	releaseTransactionTokenFlag := flag.String("release-transaction-token", "", "Exact 64-character lowercase hexadecimal release transaction token / Tam 64 karakterli küçük harf onaltılık yayın işlem belirteci")
	releaseTransactionOperationFlag := flag.String("release-transaction-operation", "", "Exact release transaction operation: update or rollback / Tam yayın işlem operasyonu: update veya rollback")
	releaseTransactionSnapshotFlag := flag.String("release-transaction-snapshot", "", "Safe snapshot basename recorded by the release transaction / Yayın işleminin kaydettiği güvenli anlık görüntü temel adı")
	serviceOperationSnapshotSchemaFlag := flag.String("snapshot-schema", "", "Snapshot schema contract: normal or pre-ledger / Anlık görüntü şema sözleşmesi: normal veya pre-ledger")
	migrateOnlyFlag := flag.Bool("migrate-only", false, "Open the canonical database, apply embedded migrations, and exit before agent or HTTP startup / Kanonik veritabanını aç, gömülü migration'ları uygula ve agent ya da HTTP başlamadan çık")
	generateControlPlaneKeyFlag := flag.Bool("generate-control-plane-key", false, "Print one fresh control-plane backup key and exit; it is never stored on this host / Yeni bir kontrol düzlemi yedek anahtarı yazıp çık; bu makinede hiç saklanmaz")
	createControlPlaneArchiveFlag := flag.String("create-control-plane-archive", "", "Write one sealed control-plane archive to this absolute path, then exit / Bu mutlak yola tek bir mühürlü kontrol düzlemi arşivi yaz, sonra çık")
	restoreControlPlaneArchiveFlag := flag.String("restore-control-plane-archive", "", "Restore this sealed control-plane archive onto a fresh host, then exit / Bu mühürlü kontrol düzlemi arşivini temiz bir makineye geri yükle, sonra çık")
	inspectControlPlaneArchiveFlag := flag.String("inspect-control-plane-archive", "", "Print the plaintext header of this control-plane archive without any key, then exit / Bu kontrol düzlemi arşivinin açık başlığını anahtarsız yazıp çık")
	var controlPlaneKeyFileFlag inheritedControlPlaneKeyFileFlag
	flag.Var(&controlPlaneKeyFileFlag, "control-plane-key-file", "Read the control-plane backup key from bounded stdin; exact value must be -")
	if err := validateAdminCredentialsFileArgumentSpellings(os.Args[1:]); err != nil {
		log.Fatalf("Invalid admin credentials file argument: %v", err)
	}
	if err := validateControlPlaneKeyFileArgumentSpellings(os.Args[1:]); err != nil {
		log.Fatalf("Invalid control-plane key file argument: %v", err)
	}
	flag.Parse()
	if err := panelPositionalArguments(flag.Args()); err != nil {
		fmt.Fprintf(os.Stderr, "panel: %v\n", err)
		flag.Usage()
		os.Exit(2)
	}
	if err := validateAdminCredentialsFileFlags(
		*createAdmin,
		adminCredentialsFileFlag,
		validateAdminCredentialsFileFlag,
	); err != nil {
		log.Fatalf("Invalid admin credentials file flags: %v", err)
	}
	if err := validateControlPlaneCommandFlags(
		*generateControlPlaneKeyFlag,
		*createControlPlaneArchiveFlag,
		*restoreControlPlaneArchiveFlag,
		*inspectControlPlaneArchiveFlag,
		controlPlaneKeyFileFlag,
	); err != nil {
		log.Fatalf("Invalid control-plane archive flags (%s): %v", controlPlaneCommandContract(), err)
	}

	releaseTransaction := serviceOperationReleaseTransaction{
		fd:        *releaseTransactionFDFlag,
		token:     *releaseTransactionTokenFlag,
		operation: *releaseTransactionOperationFlag,
		snapshot:  *releaseTransactionSnapshotFlag,
	}
	createOrRestorePathRequestedByFlags :=
		strings.TrimSpace(*createServiceOperationSnapshotFlag) != "" ||
			strings.TrimSpace(*restoreServiceOperationSnapshotFlag) != ""
	rescueSnapshotRequestedByFlags :=
		strings.TrimSpace(*ensureServiceOperationRescueSnapshotFlag) != ""
	proveSnapshotEquivalenceRequestedByFlags :=
		strings.TrimSpace(*provePreLedgerSnapshotEquivalenceFlag) != ""
	transactionMetadataRequestedByFlags :=
		strings.TrimSpace(*serviceOperationSnapshotSchemaFlag) != "" ||
			releaseTransaction.fd != -1 ||
			strings.TrimSpace(releaseTransaction.token) != "" ||
			strings.TrimSpace(releaseTransaction.operation) != "" ||
			strings.TrimSpace(releaseTransaction.snapshot) != ""
	databaseActionRequestedByFlags := createOrRestorePathRequestedByFlags ||
		(!rescueSnapshotRequestedByFlags &&
			!proveSnapshotEquivalenceRequestedByFlags &&
			transactionMetadataRequestedByFlags)
	if err := validatePanelCommandModes(panelCommandModes{
		createAdmin:                *createAdmin,
		validateAdminCredentials:   validateAdminCredentialsFileFlag.set,
		countUsers:                 *countUsersFlag,
		countUsersReadOnlyWALAware: *countUsersReadOnlyWALAwareFlag,
		checkIdle:                  *checkServiceOperationsIdleFlag,
		checkPreLedgerIdle:         *checkPreLedgerServiceOperationsIdleFlag,
		checkWALAwareIdle:          *checkWALAwareServiceOperationsIdleFlag,
		checkWALAwarePreLedgerIdle: *checkWALAwarePreLedgerServiceOperationsIdleFlag,
		createOrRestore:            databaseActionRequestedByFlags,
		rescueSnapshot:             rescueSnapshotRequestedByFlags,
		proveSnapshotEquivalence:   proveSnapshotEquivalenceRequestedByFlags,
		migrateOnly:                *migrateOnlyFlag,
		generateControlPlaneKey:    *generateControlPlaneKeyFlag,
		createControlPlaneArchive:  strings.TrimSpace(*createControlPlaneArchiveFlag) != "",
		restoreControlPlaneArchive: strings.TrimSpace(*restoreControlPlaneArchiveFlag) != "",
		inspectControlPlaneArchive: strings.TrimSpace(*inspectControlPlaneArchiveFlag) != "",
		demo:                       *demo,
		insecureCookies:            *insecureCookies,
	}); err != nil {
		log.Fatalf("Invalid panel command mode: %v", err)
	}
	if validateAdminCredentialsFileFlag.set {
		if err := validateAdminCredentialsFile(os.Stdin); err != nil {
			log.Fatalf("Admin credentials file validation failed: %v", err)
		}
		return
	}
	// The control-plane modes run here, before the panel announces itself and
	// before any database is opened: two of them are offline root operations on
	// a host whose panel must not be running, and the third only prints a key.
	// Kontrol düzlemi kipleri burada, panel kendini duyurmadan ve hiçbir
	// veritabanı açılmadan önce çalışır.
	if *generateControlPlaneKeyFlag {
		if err := runGenerateControlPlaneKey(os.Stdout); err != nil {
			log.Fatalf("Generate control-plane key failed: %v", err)
		}
		return
	}
	if strings.TrimSpace(*createControlPlaneArchiveFlag) != "" {
		if err := runCreateControlPlaneArchive(
			*createControlPlaneArchiveFlag,
			os.Stdin,
			os.Stdout,
		); err != nil {
			log.Fatalf(
				"Create control-plane archive failed (%s): %v",
				controlPlaneCommandContract(),
				err,
			)
		}
		return
	}
	if strings.TrimSpace(*inspectControlPlaneArchiveFlag) != "" {
		if err := runInspectControlPlaneArchive(
			*inspectControlPlaneArchiveFlag,
			os.Stdout,
		); err != nil {
			log.Fatalf("Inspect control-plane archive failed: %v", err)
		}
		return
	}
	if strings.TrimSpace(*restoreControlPlaneArchiveFlag) != "" {
		if err := runRestoreControlPlaneArchive(
			*restoreControlPlaneArchiveFlag,
			os.Stdin,
			os.Stdout,
		); err != nil {
			log.Fatalf(
				"Restore control-plane archive failed (%s): %v",
				controlPlaneCommandContract(),
				err,
			)
		}
		return
	}
	log.Println("Starting CelikPanel Backend...")
	if *countUsersReadOnlyWALAwareFlag {
		count, err := countUsableUsersReadOnlyWALAware(databaseFile())
		if err != nil {
			log.Fatalf("count-users-read-only-wal-aware failed: %v", err)
		}
		fmt.Println(count)
		return
	}
	if proveSnapshotEquivalenceRequestedByFlags {
		_, err := validatePreLedgerSnapshotEquivalenceRequest(
			*provePreLedgerSnapshotEquivalenceFlag,
			*serviceOperationSnapshotSchemaFlag,
			releaseTransaction,
			createOrRestorePathRequestedByFlags || rescueSnapshotRequestedByFlags,
		)
		if err != nil {
			log.Fatalf("Invalid pre-ledger snapshot equivalence request: %v", err)
		}
		if err := provePreLedgerSnapshotEquivalence(
			databaseFile(),
			*provePreLedgerSnapshotEquivalenceFlag,
			releaseTransaction,
		); err != nil {
			log.Fatalf("Pre-ledger snapshot equivalence proof failed: %v", err)
		}
		log.Printf(
			"Staged pre-ledger snapshot at %s is logically equivalent to the canonical database",
			*provePreLedgerSnapshotEquivalenceFlag,
		)
		return
	}
	if rescueSnapshotRequestedByFlags {
		rescueSchema, _, err := validateServiceOperationRescueSnapshotRequest(
			*ensureServiceOperationRescueSnapshotFlag,
			*serviceOperationSnapshotSchemaFlag,
			releaseTransaction,
			createOrRestorePathRequestedByFlags,
		)
		if err != nil {
			log.Fatalf("Invalid service operation rescue snapshot request: %v", err)
		}
		if err := ensureServiceOperationRescueSnapshot(
			databaseFile(),
			*ensureServiceOperationRescueSnapshotFlag,
			rescueSchema,
			releaseTransaction,
		); err != nil {
			log.Fatalf("Ensure service operation rescue snapshot failed: %v", err)
		}
		log.Printf("Service operation rescue snapshot is ready at %s", *ensureServiceOperationRescueSnapshotFlag)
		return
	}
	databaseAction, snapshotSchema, databaseActionRequested, err := validateServiceOperationDatabaseActionRequest(
		*createServiceOperationSnapshotFlag,
		*restoreServiceOperationSnapshotFlag,
		*serviceOperationSnapshotSchemaFlag,
		releaseTransaction,
		false,
	)
	if err != nil {
		log.Fatalf("Invalid service operation database request: %v", err)
	}
	if databaseActionRequested {
		switch databaseAction {
		case serviceOperationDatabaseActionCreate:
			if err := createReleaseServiceOperationSnapshot(
				databaseFile(),
				*createServiceOperationSnapshotFlag,
				snapshotSchema,
				releaseTransaction,
			); err != nil {
				log.Fatalf("Create service operation snapshot failed: %v", err)
			}
			log.Printf("Service operation snapshot created at %s", *createServiceOperationSnapshotFlag)
		case serviceOperationDatabaseActionRestore:
			if err := restoreServiceOperationSnapshot(
				*restoreServiceOperationSnapshotFlag,
				snapshotSchema,
				releaseTransaction,
			); err != nil {
				log.Fatalf(
					"Restore service operation snapshot failed (%s): %v",
					serviceOperationRestoreCommandContract(),
					err,
				)
			}
			log.Printf("Canonical panel database restored from %s", *restoreServiceOperationSnapshotFlag)
		default:
			log.Fatalf("Unsupported service operation database action %q", databaseAction)
		}
		return
	}
	if *checkWALAwarePreLedgerServiceOperationsIdleFlag {
		if err := checkWALAwarePreLedgerServiceOperationsIdle(databaseFile()); err != nil {
			log.Printf("WAL-aware pre-ledger service operation check failed: %v", err)
			os.Exit(serviceOperationIdleExitCode(err))
		}
		log.Println("WAL-aware pre-ledger service operation state is idle")
		return
	}
	if *checkWALAwareServiceOperationsIdleFlag {
		if err := checkWALAwareServiceOperationsIdle(databaseFile()); err != nil {
			// Exit 75 only when the sole reason is a concurrent write; see
			// serviceOperationIdleExitCode. The message is unchanged.
			log.Printf("WAL-aware service operation idle check failed: %v", err)
			os.Exit(serviceOperationIdleExitCode(err))
		}
		log.Println("WAL-aware service operation state is idle")
		return
	}
	if *checkPreLedgerServiceOperationsIdleFlag {
		if err := checkPreLedgerServiceOperationsIdle(databaseFile()); err != nil {
			log.Fatalf("Pre-ledger service operation check failed: %v", err)
		}
		log.Println("Pre-ledger service operation state is idle")
		return
	}
	if *checkServiceOperationsIdleFlag {
		if err := checkServiceOperationsIdle(databaseFile()); err != nil {
			log.Fatalf("Service operation idle check failed: %v", err)
		}
		log.Println("Service operation state is idle")
		return
	}

	// Initialize SQLite Database. The data directory is created if missing so
	// a fresh install boots without a manual mkdir.
	// SQLite veritabanını başlat. Veri dizini yoksa oluşturulur; böylece taze
	// bir kurulum elle mkdir olmadan açılır.
	if err := os.MkdirAll(dataDir(), 0o750); err != nil {
		log.Fatalf("Failed to create data directory: %v", err)
	}
	database, err := db.NewSQLiteDB(databaseFile())
	if err != nil {
		log.Fatalf("Failed to initialize SQLite: %v", err)
	}
	defer database.Close()

	// These bootstrap modes only touch the database, then exit — no agent.
	// Bu önyükleme modları yalnızca veritabanına dokunup çıkar — agent yok.
	if *migrateOnlyFlag {
		log.Println("Canonical panel database migrations completed")
		return
	}
	if *countUsersFlag {
		p := &Panel{db: database}
		n, err := p.countUsers()
		if err != nil {
			log.Fatalf("count-users failed: %v", err)
		}
		fmt.Println(n)
		return
	}
	if *createAdmin {
		var err error
		if adminCredentialsFileFlag.set {
			err = runCreateAdminFromCredentialsFile(database, os.Stdin, os.Stdout)
		} else {
			err = runCreateAdmin(database)
		}
		if err != nil {
			log.Fatalf("create-admin failed: %v", err)
		}
		return
	}

	sessions := auth.NewSessionStore(database.GetDB())

	// Load (or on first boot, create) the key that seals stored credentials
	// such as database root passwords. It lives next to the SQLite file: the
	// data dir is already the panel's private state, and a lost data dir loses
	// the ciphertexts along with the key that opened them.
	// Saklanan kimlik bilgilerini (örn. veritabanı root parolaları) mühürleyen
	// anahtarı yükle (ilk açılışta oluştur). SQLite dosyasının yanında yaşar:
	// veri dizini zaten panelin özel durumu; kaybolan veri dizini, şifreli
	// metinleri onları açan anahtarla birlikte kaybeder.
	secretBox, err := secrets.LoadOrCreate(filepath.Join(dataDir(), "secret.key"))
	if err != nil {
		log.Fatalf("Failed to load secret key: %v", err)
	}

	panel := &Panel{
		db:            database,
		sessions:      sessions,
		users:         repositories.NewPostgresUserRepository(database.GetDB()),
		secrets:       secretBox,
		secureCookies: !*insecureCookies,
		// 10 login attempts per IP per 5 minutes slows brute force while
		// staying invisible to a legitimate user.
		// IP başına 5 dakikada 10 giriş denemesi; kaba kuvveti yavaşlatır,
		// meşru kullanıcıya görünmez kalır.
		loginLimiter: newRateLimiter(10, 5*time.Minute),
		demoMode:     *demo,
	}
	panel.auditPending.path = filepath.Join(dataDir(), auditPendingFileName)
	panel.license, err = newServerLicense(filepath.Join(dataDir(), "license.json"))
	if err != nil {
		log.Fatalf("Cannot configure license verification: %v", err)
	}
	panel.orchestrator = services.NewSiteOrchestrator(
		database.GetDB(),
		panelSiteAgentClient{panel: panel},
		buildCommit,
	)
	panel.orchestrator.SetReleaseLabel(siteFileReleaseLabel())
	// alpha.128 (G21): the administrator's password level, if one was set.
	panel.loadPasswordLevel(context.Background())
	panel.orchestrator.SetSiteServerNames(panel.managedSiteHostnames)
	// alpha.128: a new site's pool starts within its plan's process limit.
	panel.orchestrator.SetSitePHPLimits(panel.sitePHPLimits)
	// S4 R2b fix round: a new site's limits file comes with it.
	panel.orchestrator.SetSiteSlice(panel.siteSliceForSubscription)

	// Development demo accounts (gated behind --demo).
	// Geliştirme demo hesapları (--demo bayrağının arkasında).
	if *demo {
		panel.seedDemoAccounts()
	}

	// Refuse to start wide open: if no user exists yet, the operator must
	// bootstrap an admin first.
	// Ardına kadar açık başlamayı reddet: henüz hiç kullanıcı yoksa, önce
	// bir yönetici önyüklenmelidir.
	if n, err := panel.countUsers(); err != nil {
		log.Fatalf("Failed to check users: %v", err)
	} else if n == 0 {
		log.Fatal("No users exist. Create the first admin with:  ./bin/panel --create-admin")
	}
	// Before any request: when this installation first ran the __Host-
	// sign-in cookie names, so the transition is counted from one moment
	// that a restart does not move (signin_cookies.go).
	panel.loadSigninCookieNamesSince(context.Background())
	// The same for the sign-in proof (signin_proof.go). Only this real start
	// writes the row; --check-startup-readiness returned long before here.
	panel.loadSigninProofSince(context.Background())

	// Bind and serve TLS before durable mutation recovery. Certificate
	// activation restarts the panel and then verifies the published leaf over
	// this listener. The closed gate serves a fixed recovery surface while
	// ordinary application requests remain blocked until startup completes.
	//
	// A request a previous process left `running` did not finish under this
	// one. It is marked before any application request is served, so a replay
	// is told the outcome is unknown instead of waiting for work nobody runs
	// (D-029). A failure here is not fatal: the guard treats a `running` row
	// this process is not running the same way when the replay arrives.
	// Önceki sürecin `running` bıraktığı istek bu süreçte bitmedi; herhangi bir
	// uygulama isteğinden önce işaretlenir (D-029).
	panel.requestIdentities = newRequestIdentityGuard(database.GetDB())
	if interrupted, err := panel.requestIdentities.markInterruptedAtStart(context.Background()); err != nil {
		log.Printf("[request-identity] interrupted requests could not be marked at start: %v", err)
	} else if interrupted > 0 {
		log.Printf("[request-identity] %d request(s) were running when the Panel stopped; their outcome is reported as unknown", interrupted)
	}
	applicationHandler := panel.requireServerSetupLinkMachine(panel.requireRemoteDNSMachineAuth(csrfProtect(
		panel.requireAuth(panel.requestIdentities.wrap(http.DefaultServeMux)),
	)))
	// Slice B1: /dbtool/ on the panel's port is a redirect to the Databases
	// page, decided before any authentication (it reads no cookie); the tools
	// are served only on their own door (dbtool_gate.go).
	startupGate := newPanelHTTPStartupGate(dbToolPanelOriginRedirect(applicationHandler))
	panel.startupGate = startupGate
	// JSON reads above 1 KiB are gzip-compressed for a client that accepts
	// it, never a response that may carry a secret (compression.go).
	// The page policy names the database tool's door only while it listens.
	handler := securityHeadersWithDoor(panel.secureCookies, panel.dbmDoorListening, compressJSONResponses(startupGate))
	addr := listenAddr()
	server := newPanelHTTPServer(addr, handler)
	tlsOn, certPath, keyPath, err := tlsSettings()
	if err != nil {
		log.Fatalf("TLS setup failed: %v", err)
	}
	// Plain HTTP with Secure cookies would hand the browser a cookie it
	// silently drops. Refuse it before publishing the listener.
	if !tlsOn && panel.secureCookies {
		log.Fatal("refusing to serve over plain HTTP with secure cookies: enable TLS (CELIKPANEL_TLS=1 or CELIKPANEL_TLS_CERT/KEY) or pass --insecure-cookies for development")
	}
	startupGate.recovery = panel.startupRecoveryHandler(webDir(), certPath, keyPath)
	runningServer, err := startPanelHTTP(server, certPath, keyPath)
	if err != nil {
		log.Fatalf("Failed to start panel listener: %v", err)
	}
	panel.listenerControl = runningServer
	// The setup link pins the identity this listener serves on its IP
	// address, taken from the listener once (server_setup_join.go).
	panel.captureServerSetupIdentity(server.TLSConfig)
	if tlsOn {
		log.Printf("Panel startup listener active on %s (HTTPS; application gated)", addr)
	} else {
		log.Printf("Panel startup listener active on %s (HTTP; application gated)", addr)
	}

	// Authentication and read-only recovery are already served while the Agent
	// is unavailable. Only a connected Agent may begin normal startup recovery.
	// Agent yokken kimlik ve salt-okur kurtarma erişimi açıktır. Olağan açılış
	// kurtarması yalnız Agent bağlantısı kurulduktan sonra başlayabilir.
	rawClient, err := connectAgentWithRecovery(runningServer, dialAgentOnce)
	if err != nil {
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), panelHTTPShutdownTimeout)
		_ = server.Shutdown(shutdownCtx)
		shutdownCancel()
		if errors.Is(err, context.Canceled) {
			return
		}
		log.Fatalf("Panel startup stopped while waiting for Agent: %v", err)
	}
	panel.agentClient = transport.NewReconnectingClient(rawClient)
	log.Println("Connected to Agent RPC; preparing normal management access")

	// D8 (final acceptance run 4): after a reboot systemd may still report
	// the host as starting, and every startup step below that changes the
	// host is then refused before dispatch. Wait, still gated and bounded,
	// until the host identity can be read; the wait itself changes nothing.
	// Sunucu hâlâ açılıyorsa başlangıç adımları sınırlı süre bekler.
	hostStartCtx, stopHostStartWait := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	panel.waitForHostStartedAtStartup(hostStartCtx, log.Printf)
	stoppedDuringHostStart := hostStartCtx.Err() != nil
	stopHostStartWait()
	if stoppedDuringHostStart {
		// A stop request during the wait ends the process as it would
		// while waiting for the Agent; nothing was started.
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), panelHTTPShutdownTimeout)
		_ = server.Shutdown(shutdownCtx)
		shutdownCancel()
		return
	}

	// A failed reconcile degrades its subsystem; it does not end the process.
	// The durable markers stay for the next replay, the listener stays bound,
	// and the operator gets a coded refusal instead of a flapping port (A17).
	// Başarısız bir uzlaştırma alt sistemini kısıtlar, süreci bitirmez. Kalıcı
	// işaretler sonraki denemeye kalır, dinleyici ayakta kalır ve operatör
	// çırpınan bir port yerine kodlu bir ret alır (A17).
	// One state is not a failure: after a power cut the Agent may still wait
	// for the server to finish starting before it decides the interrupted
	// change. The component changes stay closed and the Panel asks again by
	// itself once management is open (startup_undecided.go).
	if recovered, err := panel.recoverInterruptedServiceOperations(context.Background()); panel.holdServiceOperationsForAgentDecision(err) {
		// Said in one line there.
	} else if err != nil {
		panel.markSubsystemDegraded(
			degradedSubsystemServiceOperations,
			errCodeStartupRecoveryFailed,
			err,
		)
		log.Printf(
			"DEGRADED %s: failed to recover interrupted service operations: %v",
			degradedSubsystemServiceOperations, err,
		)
	} else if recovered > 0 {
		log.Printf("Reconciled %d interrupted service operation(s)", recovered)
	}
	if recovered, err := panel.recoverInterruptedAppInstallOperations(context.Background()); err != nil {
		panel.markSubsystemDegraded(
			degradedSubsystemAppInstalls,
			errCodeStartupRecoveryFailed,
			err,
		)
		log.Printf(
			"DEGRADED %s: failed to recover interrupted application installs: %v",
			degradedSubsystemAppInstalls, err,
		)
	} else if recovered > 0 {
		log.Printf("Marked %d interrupted application install(s) for review", recovered)
	}
	if recovered, err := panel.recoverInterruptedCatalogAppOperations(context.Background()); err != nil {
		panel.markSubsystemDegraded(degradedSubsystemAppInstalls, errCodeStartupRecoveryFailed, err)
		log.Printf("DEGRADED %s: failed to recover interrupted catalog applications: %v", degradedSubsystemAppInstalls, err)
	} else if recovered > 0 {
		log.Printf("Marked %d interrupted catalog application operation(s) for retry or review", recovered)
	}
	// alpha.118: an interrupted WordPress operation is marked for review
	// (never guessed or repeated); an interrupted scan changed nothing.
	if recovered, err := panel.recoverInterruptedWordPressOperations(context.Background()); err != nil {
		log.Printf("WordPress operations: interrupted ones could not be marked: %v", err)
	} else if recovered > 0 {
		log.Printf("Marked %d interrupted WordPress operation(s) for review", recovered)
	}
	if recovered, err := panel.recoverInterruptedMalwareScans(context.Background()); err != nil {
		log.Printf("Malware scans: interrupted ones could not be marked: %v", err)
	} else if recovered > 0 {
		log.Printf("Marked %d interrupted malware scan(s)", recovered)
	}

	// One-time repair of pre-A4 rows: seal any database root password that
	// was stored as plaintext. Fatal on failure — booting with credentials
	// half plaintext, half sealed hides the very problem A4 closes.
	// A4 öncesi satırların tek seferlik onarımı: düz metin saklanmış her
	// veritabanı root parolasını mühürle. Hata ölümcül — kimlik bilgileri
	// yarı düz metin, yarı mühürlü açılmak, A4'ün kapattığı sorunu gizler.
	// Two different failures reach here and they deserve different answers.
	// A structural fault (bad query, write error) still exits: booting with
	// credentials half plaintext, half sealed hides the very problem this
	// migration closes. But a sealed value that will not open is a statement
	// about the pair (this database, this secret.key) — the shape of a restore
	// without its key — and exiting there is self-defeating: the panel is the
	// only surface that could re-enter those credentials, and an unbootable
	// panel under an automatic restart never lets the operator reach it.
	//
	// Buraya iki farklı hata ulaşır ve ikisi farklı yanıt hak eder. Yapısal bir
	// arıza (bozuk sorgu, yazma hatası) hâlâ çıkışa götürür: kimlik bilgileri
	// yarı düz metin yarı mühürlü açılmak, bu göçün kapattığı sorunu gizler.
	// Ama açılmayan mühürlü bir değer, (bu veritabanı, bu secret.key) çifti
	// hakkında bir ifadedir — anahtarsız bir geri yüklemenin biçimi — ve orada
	// çıkmak kendi kendini yenilgiye uğratır: o kimlik bilgilerini yeniden
	// girebilecek tek yüzey paneldir ve açılamayan bir panele operatör hiç
	// ulaşamaz.
	// Identity first, and for every family at once. Each migration commits on its
	// own, so without a single up-front check the first family that happens to be
	// all-plaintext gets sealed under a key that cannot open the others — one
	// database, two keys, half of it lost, and no error at the moment of loss.
	// Proving the pairing before any of them runs is what makes "stop on the
	// first mismatch" mean "stop before the first write".
	//
	// Önce kimlik, ve bütün aileler için birden. Her göç kendi başına commit
	// ettiğinden, tek bir ön denetim olmadan tesadüfen tamamen düz metin olan ilk
	// aile, diğerlerini açamayan bir anahtarla mühürlenir — tek veritabanı, iki
	// anahtar, yarısı kayıp ve kayıp anında hiçbir hata yok. Eşleşmeyi hepsinden
	// önce kanıtlamak, "ilk uyuşmazlıkta dur"un "ilk yazımdan önce dur" anlamına
	// gelmesini sağlayan şeydir.
	secretsUsable := true
	if err := panel.verifySecretKeyIdentity(context.Background()); err != nil {
		if errors.Is(err, errSecretKeyMismatch) {
			secretsUsable = false
			panel.markSubsystemDegraded(
				degradedSubsystemSealedSecrets, errCodeSealedSecretUnreadable, err,
			)
			log.Printf(
				"DEGRADED %s: %v; no sealed secret will be written this boot, and the "+
					"affected credentials can be re-entered once the correct key is restored",
				degradedSubsystemSealedSecrets, err,
			)
		} else {
			log.Fatalf("Failed to verify the secret key against this database: %v", err)
		}
	}

	for _, migration := range []struct {
		name string
		run  func(context.Context) error
	}{
		{"legacy database passwords", panel.encryptLegacyDBPasswords},
		{"TOTP secrets", panel.encryptLegacyTOTPSecrets},
		{"legacy VPN preshared keys", panel.encryptLegacyVPNPresharedKeys},
	} {
		if !secretsUsable {
			continue
		}
		err := migration.run(context.Background())
		switch {
		case err == nil:
		case errors.Is(err, errSealedSecretUnreadable):
			panel.markSubsystemDegraded(
				degradedSubsystemSealedSecrets,
				errCodeSealedSecretUnreadable,
				err,
			)
			log.Printf(
				"DEGRADED %s: %s could not be opened with the current key; "+
					"the panel is serving so the affected credentials can be re-entered: %v",
				degradedSubsystemSealedSecrets, migration.name, err,
			)
		default:
			log.Fatalf("Failed to migrate %s: %v", migration.name, err)
		}
	}

	// Repair only derived certificate runtime state from the durable ledger.
	// This removes crash-left staging lineages/validation names; it never
	// changes a user's panel setting.
	//
	// A resumed durable operation owns serviceMutationMu until its panel row is
	// terminal. Consume that barrier before startup maintenance, then release
	// it: the maintenance helpers own their component/direct mutation locks and
	// may legitimately acquire serviceMutationMu themselves.
	panel.serviceMutationMu.Lock()
	panel.serviceMutationMu.Unlock()
	var certificateDeferral startupCertificateDeferral
	milterWiringDeferred := false
	activationCtx, activationCancel := context.WithTimeout(
		context.Background(),
		panelMutationRecoveryTimeout,
	)
	// The certificate, VPN and mail filter steps ask the same question and are
	// refused for the same undecided job; each is repeated by the worker that
	// already repeats it.
	if err := panel.requireStartupAgentMutationSlot(activationCtx); startupStepWaitsForAgent(degradedSubsystemCertificates, err) {
		activationCancel()
		certificateDeferral = panel.undecidedStartupCertificateDeferral(context.Background())
	} else if err != nil {
		activationCancel()
		panel.markSubsystemDegraded(
			degradedSubsystemCertificates,
			errCodeStartupRecoveryFailed,
			err,
		)
		log.Printf(
			"DEGRADED %s: no startup mutation lease for certificate reconcile: %v",
			degradedSubsystemCertificates, err,
		)
	} else {
		activationCancel()
		certificateDeferral = panel.reconcileCertificateRuntimeAtStartup()
	}

	// Fail closed before accepting HTTP: a peer whose one-time private config
	// was interrupted must not survive a process restart as ghost access.
	activationCtx, activationCancel = context.WithTimeout(
		context.Background(),
		panelMutationRecoveryTimeout,
	)
	// Exiting here never contained the risk it was written for: wg0 is its own
	// service, so a dead panel leaves an interrupted peer exactly as reachable
	// while removing the only surface that can see or revoke it. Degrading
	// keeps that surface up and names the peer state as unresolved.
	// Buradan çıkmak, yazıldığı riski hiçbir zaman sınırlamadı: wg0 kendi
	// servisidir, ölü bir panel yarım kalmış bir peer'i aynı ölçüde erişilebilir
	// bırakır ve onu görebilecek ya da iptal edebilecek tek yüzeyi ortadan
	// kaldırır. Kısıtlamak o yüzeyi ayakta tutar ve durumu çözülmemiş olarak adlandırır.
	if err := panel.requireStartupAgentMutationSlot(activationCtx); startupStepWaitsForAgent(degradedSubsystemVPN, err) {
		// startVPNEntitlementReconciler looks every minute and revokes a peer
		// whose private configuration was never delivered.
		activationCancel()
	} else if err != nil {
		activationCancel()
		panel.markSubsystemDegraded(
			degradedSubsystemVPN,
			errCodeStartupRecoveryFailed,
			err,
		)
		log.Printf(
			"DEGRADED %s: no startup mutation lease for VPN recovery: %v",
			degradedSubsystemVPN, err,
		)
	} else {
		activationCancel()
		recoveryCtx, recoveryCancel := context.WithTimeout(context.Background(), 45*time.Second)
		if err := panel.recoverVPNProvisioningState(recoveryCtx); err != nil {
			panel.markSubsystemDegraded(
				degradedSubsystemVPN,
				errCodeStartupRecoveryFailed,
				err,
			)
			log.Printf(
				"DEGRADED %s: incomplete VPN provisioning not recovered: %v",
				degradedSubsystemVPN, err,
			)
		}
		recoveryCancel()
	}
	activationCtx, activationCancel = context.WithTimeout(
		context.Background(),
		panelMutationRecoveryTimeout,
	)
	if err := panel.requireStartupAgentMutationSlot(activationCtx); startupStepWaitsForAgent(degradedSubsystemMailFilters, err) {
		activationCancel()
		milterWiringDeferred = true
	} else if err != nil {
		activationCancel()
		panel.markSubsystemDegraded(
			degradedSubsystemMailFilters,
			errCodeStartupRecoveryFailed,
			err,
		)
		log.Printf(
			"DEGRADED %s: no startup mutation lease for mail repair: %v",
			degradedSubsystemMailFilters, err,
		)
	} else {
		activationCancel()
		milterWiringDeferred = panel.wireMailFiltersSynchronouslyAtStartup()
	}
	// 21 Nov 2026: out-of-office replies saved before name only the
	// mailbox's own addresses after this start (mail_autoresponder_own.go).
	panel.startAutoresponderAddressReconcile()

	// alpha.130: a removed PostgreSQL major's cluster that holds only what
	// initdb made is removed once after the start (postgresql_leftovers.go).
	panel.startPGLeftoverCleanup()
	// S4 R1: the tools to their own accounts and the untouched stock PHP-FPM
	// pool off, once after the start (side_doors.go).
	panel.startSideDoorsClose()
	// R4a: what websites may reach on this server, put in place and brought
	// up to date some minutes after the start, never inside an update
	// (site_reach.go). The allocators' read of the ports in use is set here,
	// before the panel serves, and never changed after (a later assignment
	// would race the handlers that read it).
	reachHeldPorts = panel.readReachHeld
	panel.startReachStep()
	// beta.10: the programs' door to the virus scanner, brought to this
	// release and to the records (program_virus_scan.go).
	panel.startVirusDoorStep()
	// 8 Dec 2026: the VPN's forward filter brought to a server that already
	// runs the VPN, once after the start (vpn_forward_filter.go).
	panel.startVPNForwardFilter()
	// alpha.150 (D-048): every site still outside its limits is moved into
	// them by the panel itself, some minutes after the start, after the side
	// doors step, never during the panel's update (site_auto_move.go).
	panel.startSiteAutoMove()
	// S4 R2a second fix round: a site's default memory limit is fixed when
	// first computed (never moved by a later change of the host's memory),
	// and the sites a change of limits did not reach are written again every
	// hour (site_limits.go).
	panel.freezeSiteMemoryDefault(context.Background())
	panel.startSiteLimitApplyRound()
	// 23 Dec 2026: the pools of existing PHP sites get the line that makes
	// mail() answer "not sent" for a refused message (site_php_mail.go).
	panel.startSitePHPMail()

	// Purge expired sessions on startup and then hourly.
	// Başlangıçta ve sonra saatlik olarak süresi dolmuş oturumları temizle.
	_ = sessions.DeleteExpired(context.Background())
	_, _ = panel.requestIdentities.sweepExpired(context.Background())
	go func() {
		for range time.Tick(time.Hour) {
			_ = sessions.DeleteExpired(context.Background())
			// Request identities are kept for 24 hours (D-029).
			if _, err := panel.requestIdentities.sweepExpired(context.Background()); err != nil {
				log.Printf("[request-identity] expired rows could not be removed: %v", err)
			}
			// Used, voided and expired account links after 30 days (P6).
			if err := sweepAccountLinks(context.Background(), panel.db.GetDB()); err != nil {
				log.Printf("[account-links] old rows could not be removed: %v", err)
			}
			if err := sweepMailboxRecoveryLinks(context.Background(), panel.db.GetDB()); err != nil {
				log.Printf("[mailbox-recovery] old links could not be removed: %v", err)
			}
			// alpha.144: alias records whose zone's publication waited.
			panel.republishAliasZones(context.Background())
			// alpha.149: database users the database limits did not reach
			// are tried again (one bounded run, never two at once).
			panel.retryDBLimitsRound(context.Background())
		}
	}()

	// Authentication routes (login is public; logout/me require a session).
	// Kimlik doğrulama rotaları (giriş herkese açık; çıkış/me oturum ister).
	http.HandleFunc(panelAccessAddressPath, panelAccessAddressHandler(certPath, keyPath))
	http.HandleFunc("/api/v1/auth/login", panel.handleLogin)
	http.HandleFunc("/api/v1/auth/logout", panel.handleLogout)
	http.HandleFunc("/api/v1/auth/me", panel.handleMe)
	// alpha.128 ops: G4 panel sessions, idle timeout and administrator
	// access by address (panel_sessions.go). The own-session routes are the
	// caller's own rows; /api/v1/panel/ is administrator-only.
	http.HandleFunc(sessionActivityPath, panel.handleSessionActivity)
	http.HandleFunc(ownSessionsPath, panel.handleOwnSessions)
	http.HandleFunc(ownSessionEndPath, panel.handleOwnSessionEnd)
	http.HandleFunc(ownSessionsEndOthers, panel.handleOwnSessionsEndOthers)
	http.HandleFunc(allSessionsPath, panel.handleAllSessions)
	http.HandleFunc(allSessionEndPath, panel.handleAllSessionEnd)
	http.HandleFunc(resellerSessionsPath, panel.handleResellerSessions)
	http.HandleFunc(resellerSessionEndPath, panel.handleResellerSessionEnd)
	http.HandleFunc(panelAccessSettingPath, panel.handlePanelAccess)
	http.HandleFunc(panelLicenseAccessPath, panel.handleLicenseAccess)
	panel.registerRecoveryRoutes(http.DefaultServeMux)
	// Password reset by email, invitations, address confirmation (alpha.114).
	panel.registerAccountRecoveryRoutes(http.DefaultServeMux)

	// Demo credentials (public, but empty unless --demo is set).
	// Demo kimlik bilgileri (herkese açık, ama --demo yoksa boş).
	http.HandleFunc("/api/v1/auth/demo", panel.handleDemoAccounts)
	http.HandleFunc("/api/v1/auth/login/totp", panel.handleLoginTOTP)

	// Account management (admin + reseller; role rules inside handlers).
	// Hesap yönetimi (admin + bayi; rol kuralları işleyicilerin içinde).
	http.HandleFunc("/api/v1/users", panel.handleUsers)
	http.HandleFunc("/api/v1/users/", panel.handleUserByID)
	http.HandleFunc("/api/v1/team-members", panel.handleTeamMembers)
	http.HandleFunc("/api/v1/team-members/", panel.handleTeamMemberByID)
	http.HandleFunc("/api/v1/plans", panel.handlePlans)
	http.HandleFunc("/api/v1/plans/", panel.handlePlanByID)
	// alpha.117 (D-042): reseller plans, the rights catalog and notices.
	http.HandleFunc(resellerPlansPath, panel.handleResellerPlans)
	http.HandleFunc(resellerPlansPath+"/", panel.handleResellerPlanByID)
	http.HandleFunc(rightsPathPrefix, panel.handleRightsRoutes)
	// alpha.118: remote backup destinations and every-site schedules.
	http.HandleFunc(remoteBackupPathPrefix, panel.handleRemoteBackupRoutes)
	http.HandleFunc("/api/v1/subscriptions", panel.handleSubscriptions)
	http.HandleFunc("/api/v1/subscriptions/", panel.handleSubscriptionEntitlements)
	http.HandleFunc(transferRequestsPath, panel.handleTransferRequests)
	http.HandleFunc(transferRequestsPath+"/", panel.handleTransferRequests)
	http.HandleFunc(mySubscriptionPath, panel.handleMySubscription)
	http.HandleFunc(suspensionDeletablePath, panel.handleSuspensionDeletable)
	// alpha.117 (D-043): security emergencies (administrator) and the
	// notices their customers and resellers read.
	http.HandleFunc(securityEmergenciesPath, panel.handleSecurityEmergencies)
	http.HandleFunc(securityEmergenciesPath+"/", panel.handleSecurityEmergencies)
	http.HandleFunc(securityNoticesPath, panel.handleSecurityNotices)
	http.HandleFunc(securityNoticesPath+"/", panel.handleSecurityNotices)
	// alpha.118 (D-044): traffic and disk notices; the measurement status.
	http.HandleFunc(usageNoticesPath, panel.handleUsageNotices)
	http.HandleFunc(usageNoticesPath+"/", panel.handleUsageNotices)
	http.HandleFunc(usageStatusPath, panel.handleUsageStatus)
	// alpha.128 ops: G18 notifications by recipient (one list, the person's
	// own email choice, the administrator's expiry days and extra addresses).
	http.HandleFunc(notificationsPath, panel.handleNotifications)
	http.HandleFunc(notificationsPath+"/", panel.handleNotifications)
	http.HandleFunc(notificationPreferencesPath, panel.handleNotificationPreferences)
	http.HandleFunc(notificationSettingsPath, panel.handleNotificationSettings)
	http.HandleFunc("/api/v1/products", panel.handleProducts)
	http.HandleFunc("/api/v1/store", panel.handleStore)
	http.HandleFunc("/api/v1/store/", panel.handleStore)
	http.HandleFunc("/api/v1/admin/store-catalog", panel.handleStoreCatalogAdmin)
	http.HandleFunc("/api/v1/admin/store-catalog/", panel.handleStoreCatalogAdmin)
	// alpha.118: the administrator's AI and automation app catalog.
	http.HandleFunc(serviceAppsAdminPath, panel.handleServiceAppsAdmin)
	http.HandleFunc(serviceAppsAdminPath+"/", panel.handleServiceAppsAdmin)
	// alpha.119: the administrator's offering of runtime apps.
	http.HandleFunc(runtimeAppsAdminPath, panel.handleRuntimeAppsAdmin)
	http.HandleFunc(runtimeAppsAdminPath+"/", panel.handleRuntimeAppsAdmin)
	http.HandleFunc("/api/v1/audit-logs", panel.handleAuditLogs)
	http.HandleFunc("/api/v1/dashboard", panel.handleDashboard)
	http.HandleFunc("/api/v1/dns/remote/enrollments", panel.handleRemoteDNSAdmin)
	http.HandleFunc("/api/v1/dns/remote/clients", panel.handleRemoteDNSAdmin)
	http.HandleFunc("/api/v1/dns/remote/connections", panel.handleRemoteDNSAdmin)
	http.HandleFunc("/api/v1/dns/remote/accept", panel.handleRemoteDNSMachine)
	http.HandleFunc("/api/v1/dns/remote/receiver/status", panel.handleRemoteDNSMachine)
	http.HandleFunc("/api/v1/dns/remote/receiver/publish", panel.handleRemoteDNSMachine)
	http.HandleFunc(remoteDNSHostRecordPath, panel.handleRemoteDNSMachine)
	http.HandleFunc(serverSetupPath, panel.handleServerSetup)
	http.HandleFunc(serverSetupPath+"/guidance", panel.handleServerSetupGuidance)
	http.HandleFunc(serverSetupPath+"/components", panel.handleServerSetupComponents)
	http.HandleFunc(serverSetupProviderRecordsPath, panel.handleServerSetupProviderRecords)
	http.HandleFunc(serverSetupPublicRecordsPath, panel.handleServerSetupPublicRecords)
	http.HandleFunc(serverSetupDelegationPath, panel.handleServerSetupDelegation)
	http.HandleFunc(serverSetupJoinCodesPath, panel.handleServerSetupJoinCodes)
	http.HandleFunc(serverSetupPeerPath, panel.handleServerSetupPeer)
	http.HandleFunc(serverSetupPeerConnectPath, panel.handleServerSetupPeerConnect)
	http.HandleFunc(serverSetupPeerRetirePath, panel.handleServerSetupPeerRetire)
	http.HandleFunc(serverSetupPath+"/complete", panel.handleServerSetupComplete)
	http.HandleFunc(serverSetupPath+"/mail-addresses", panel.handleServerSetupMailAddresses)
	http.HandleFunc(serverSetupPath+"/revise", panel.handleServerSetupRevise)
	http.HandleFunc(serverSetupPath+"/package-updates", panel.handleServerSetupPackageUpdates)
	http.HandleFunc(serverSetupPath+"/extend", panel.handleServerSetupExtend)
	http.HandleFunc(serverSetupPath+"/mail-enrollment/continue", panel.handleServerSetupMailEnrollmentContinue)
	http.HandleFunc(serverSetupPath+"/mail-enrollment/retry", panel.handleServerSetupMailEnrollmentRetry)
	http.HandleFunc(serverSetupPath+"/publisher", panel.handleServerSetupPublisher)
	http.HandleFunc(serverSetupPath+"/plan", panel.handleServerSetupPlan)
	http.HandleFunc(serverSetupPath+"/start", panel.handleServerSetupStart)
	http.HandleFunc(serverSetupPath+"/operation", panel.handleServerSetupOperation)
	http.HandleFunc("/api/v1/auth/password", panel.handleChangeOwnPassword)
	http.HandleFunc(ownEmailPath, panel.handleChangeOwnEmail)
	http.HandleFunc(ownUsernamePath, panel.handleChangeOwnUsername)
	// alpha.119: the first-login tour's state, the signed-in person's own row.
	http.HandleFunc(guideStatePath, panel.handleGuideState)
	http.HandleFunc(accountLanguagePath, panel.handleAccountLanguage)
	// alpha.128 ops: G23 the account's own action log (read only, filtered by rights).
	http.HandleFunc(activityLogPath, panel.handleActivityLog)
	http.HandleFunc("/api/v1/auth/2fa/status", panel.handle2FA)
	http.HandleFunc("/api/v1/auth/2fa/setup", panel.handle2FA)
	http.HandleFunc("/api/v1/auth/2fa/enable", panel.handle2FA)
	http.HandleFunc("/api/v1/auth/2fa/disable", panel.handle2FA)
	http.HandleFunc("/api/v1/auth/2fa/recovery/regenerate", panel.handle2FA)
	http.HandleFunc("/api/v1/auth/unimpersonate", panel.handleUnimpersonate)
	// alpha.128 (G15): the account's own remote API tokens (session only)
	// and the administrator's server switch (docs/REMOTE-API.md).
	http.HandleFunc(apiTokensPath, panel.handleAPITokens)
	http.HandleFunc(apiTokensPath+"/", panel.handleAPITokenItem)
	http.HandleFunc(remoteAPISettingPath, panel.handleRemoteAPISetting)

	// Managed Services
	http.HandleFunc("/api/v1/managed-services", panel.handleManagedServices)
	http.HandleFunc("/api/v1/managed-services/scan", panel.handleManagedServicesScan)

	// System Check
	http.HandleFunc("/api/v1/system/check", panel.handleSystemCheck)

	// System Stats (dashboard metrics: CPU, RAM, disk, uptime, load)
	http.HandleFunc("/api/v1/system/stats", panel.handleSystemStats)
	http.HandleFunc("/api/v1/metrics/history", panel.handleMetricsHistory)
	// alpha.126: "Problems now" (Monitoring and Dashboard), a read only.
	http.HandleFunc("/api/v1/metrics/problems", panel.handleMonitoringProblems)
	// alpha.127: per-service health, site checks and alerts (administrator,
	// through the /api/v1/metrics/ prefix). The reads serve stored results.
	http.HandleFunc("/api/v1/metrics/services", panel.handleMonitoringServices)
	http.HandleFunc("/api/v1/metrics/sites", panel.handleMonitoringSites)
	http.HandleFunc("/api/v1/metrics/alerts", panel.handleMonitoringAlerts)
	http.HandleFunc("/api/v1/metrics/alerts/settings", panel.handleMonitoringAlertSettings)
	http.HandleFunc("/api/v1/metrics/alerts/seen", panel.handleMonitoringAlertsSeen)
	// S4 R1 fix round: the administrator closes again what the server owner
	// undid (side_doors.go); administrator only through the prefix.
	http.HandleFunc("/api/v1/metrics/side-doors/reclose", panel.handleSideDoorsReClose)
	// alpha.149: Apply again for database users the limits did not reach
	// (database_limits_problems.go); administrator only through the prefix.
	http.HandleFunc("/api/v1/metrics/database-limits/apply", panel.handleDatabaseLimitsApply)
	// History needs a historian: sample for as long as the panel lives.
	// Geçmiş, tarihçi ister: panel yaşadıkça örnekle.
	panel.startMetricsSampler()

	// PHP Management
	http.HandleFunc("/api/v1/php/pools", panel.handlePHPPools)
	http.HandleFunc("/api/v1/php/pool-config", panel.handlePHPPoolConfig)
	http.HandleFunc("/api/v1/php/extensions", panel.handlePHPExtensions)
	http.HandleFunc("/api/v1/php/config", panel.handlePHPConfig)
	http.HandleFunc("/api/v1/php/extended-config", panel.handlePHPExtendedConfig)

	// Nginx Management
	http.HandleFunc("/api/v1/nginx/global", panel.handleNginxGlobalConfig)
	http.HandleFunc("/api/v1/nginx/ssl", panel.handleNginxSSLConfig)
	http.HandleFunc(nginxDefaultHTTPSPath, panel.handleNginxDefaultHTTPS)
	http.HandleFunc("/api/v1/ssl/providers", panel.handleACMEProviders)
	// The two legacy endpoints remain readable for old clients. Their partial
	// PUT contracts fail closed; all topology writes go through dns-setup.
	http.HandleFunc("/api/v1/settings/nameservers", panel.handleNameserverSettings)
	http.HandleFunc("/api/v1/settings/dns-cluster", panel.handleDNSCluster)
	http.HandleFunc("/api/v1/settings/dns-setup", panel.handleDNSSetup)
	http.HandleFunc("/api/v1/nginx/ratelimits", panel.handleNginxRateLimits)
	// alpha.128: offer additional nginx directives to resellers and customers.
	http.HandleFunc(nginxDirectivesOfferPath, panel.handleNginxDirectivesOffer)

	// Fail2ban Management
	http.HandleFunc("/api/v1/fail2ban/jails", panel.handleFail2banJails)
	http.HandleFunc("/api/v1/fail2ban/banned", panel.handleFail2banBannedIPs)
	http.HandleFunc("/api/v1/fail2ban/config", panel.handleFail2banConfig)

	// Email Management (Postfix & Dovecot)
	// alpha.128 (G14): the server's IP addresses, read only.
	http.HandleFunc(serverIPAddressesPath, panel.handleServerIPAddresses)
	http.HandleFunc("/api/v1/postfix/queue", panel.handlePostfixQueue)
	http.HandleFunc("/api/v1/postfix/summary", panel.handlePostfixSummary)
	http.HandleFunc(passwordlessMailPath, panel.handlePasswordlessMail)
	http.HandleFunc(mailVirusScanPath, panel.handleMailVirusScan)
	http.HandleFunc("/api/v1/dovecot/stats", panel.handleDovecotStats)

	http.HandleFunc("/api/v1/config", panel.handleConfig)
	http.HandleFunc("/api/v1/service/action", panel.handleServiceAction)
	http.HandleFunc("/api/v1/service/logs", panel.handleServiceLogs)

	// Version: one truth for "which build is this server running?"
	// Sürüm: "bu sunucu hangi yapıyı koşuyor?" sorusunun tek doğrusu.
	http.HandleFunc("/api/v1/panel/version", panel.handleVersion)
	http.HandleFunc(panelLicensePath, panel.handleLicense)
	http.HandleFunc(panelUpdateCheckPath, panel.handlePanelUpdateCheck)
	http.HandleFunc(panelUpdateStartPath, panel.handlePanelUpdateStart)
	http.HandleFunc(panelUpdateAbandonPath, panel.handlePanelUpdateAbandon)
	http.HandleFunc(panelUpdateStatusPath, panel.handlePanelUpdateStatus)
	http.HandleFunc(panelUpdateDiscoveryPath, panel.handlePanelUpdateDiscovery)
	http.HandleFunc(panelUpdateDiscoveryRefreshPath, panel.handlePanelUpdateDiscoveryRefresh)
	http.HandleFunc("/api/v1/service/status", panel.handleServiceStatus)
	http.HandleFunc("/api/v1/service/install", panel.handleServiceInstall)
	http.HandleFunc(mailProfileInstallPath, panel.handleMailProfileInstall)
	http.HandleFunc("/api/v1/service/operation", panel.handleServiceOperation)
	http.HandleFunc("/api/v1/service/candidate", panel.handleServiceCandidate)
	http.HandleFunc(serviceUninstallPath, panel.handleServiceUninstall)
	http.HandleFunc(serviceRemovalImpactPath, panel.handleServiceRemovalImpact)
	http.HandleFunc(serviceInstallPreviewPath, panel.handleServiceInstallPreview)
	http.HandleFunc(serviceInstallPlanPath, panel.handleServiceInstallPlan)
	http.HandleFunc(roundcubeUpdatePath, panel.handleRoundcubeUpdate)
	http.HandleFunc(packageFinishPath, panel.handlePackageFinish)
	// alpha.108: PostgreSQL majors side by side (clusters, ports, moves).
	http.HandleFunc(pgServiceAPIPrefix, panel.handlePostgreSQLService)
	http.HandleFunc(phpToolsPath, panel.handlePHPTools)
	http.HandleFunc(phpToolBindPath, panel.handlePHPToolBind)
	http.HandleFunc(phpToolProvePath, panel.handlePHPToolProve)
	http.HandleFunc(hostMutationReadinessPath, panel.handleHostMutationReadiness)
	http.HandleFunc("/api/v1/firewall", panel.handleFirewall)
	http.HandleFunc("/api/v1/repo", panel.handleRepo)
	http.HandleFunc(repoConfinePreviewAPIPath, panel.handleRepoConfinePreview)
	http.HandleFunc(vendorLanePath, panel.handleVendorLane)
	http.HandleFunc("/api/v1/hosting/capabilities", panel.handleHostingCapabilities)
	http.HandleFunc("/api/v1/panel/certificate", panel.handlePanelCertificate)
	// alpha.114: the panel's own port, changed with the owner's confirmation.
	http.HandleFunc(panelPortPath, panel.handlePanelPort)
	http.HandleFunc(securityAuditPath, panel.handleSecurityAudit)
	// alpha.107 (D-038 §4): the operating system's own security updates.
	http.HandleFunc(osUpdatesPath, panel.handleOSUpdates)
	http.HandleFunc(osUpdatesOriginsPath, panel.handleOSUpdatesOrigins)
	http.HandleFunc(osUpdatesModePath, panel.handleOSUpdatesMode)
	http.HandleFunc(osUpdatesSummaryPath, panel.handleOSUpdatesSummary)
	// alpha.130: SSH password sign-in, read and changed by the administrator.
	http.HandleFunc(sshPasswordLoginPath, panel.handleSSHPasswordLogin)
	// alpha.118: the SSH command line's missing tools, installed by the administrator.
	http.HandleFunc(fileAccessToolsPath, panel.handleFileAccessTools)
	// alpha.107 (D-038 §10): services waiting for a restart, a reboot.
	http.HandleFunc(restartNeedsPath, panel.handleRestartNeeds)
	// alpha.128 ops: G29 server maintenance (administrator, handler check).
	http.HandleFunc(serverClockPath, panel.handleServerClock)
	http.HandleFunc(serverProcessesPath, panel.handleServerProcesses)
	http.HandleFunc(serverRebootPath, panel.handleServerReboot)
	// alpha.128 ops: G31 certificates overview and certificate requests.
	http.HandleFunc(certificatesOverviewPath, panel.handleCertificatesOverview)
	http.HandleFunc(certificateRequestsPath, panel.handleCertificateRequests)
	http.HandleFunc(certificateRequestsPath+"/", panel.handleCertificateRequestItem)
	// alpha.135: what deletions left, kept 30 days (deletion_holding.go).
	http.HandleFunc(holdingPath, panel.handleDeletionHolding)
	http.HandleFunc(holdingPath+"/", panel.handleDeletionHoldingItem)
	http.HandleFunc(osReleaseAPIPath, panel.handleOSRelease)
	http.HandleFunc(osReleaseReviewedAPIPath, panel.handleOSRelease)
	// alpha.107 (D-038 §11): the dated support table, for every signed-in person.
	http.HandleFunc(supportTablePath, panel.handleSupportTable)
	// alpha.108 (D-038 §14): the versions offered to customers; read by
	// every signed-in person, changed by the administrator.
	http.HandleFunc(offeredVersionsPath, panel.handleOfferedVersions)
	// Slice B1: the database tools' one-time pass and the tools card's status
	// (dbtool_pass.go); the tools themselves are on their own door.
	http.HandleFunc(dbToolsAPIRoot+"/", panel.handleDBTools)
	// Slice S3: the database tool's opening window's first page.
	http.HandleFunc(dbmOpeningPath, panel.handleDBManagerOpening)
	// The administrator's Try again and Open the port of the door's Problems
	// now lines (administrator only through /api/v1/metrics/).
	http.HandleFunc(dbToolsPortActionPath, panel.handleDBToolsPortAction)
	http.HandleFunc(reachRetryPath, panel.handleReachRetry)
	// alpha.110: /webmail/ only redirects to webmail's own address (or says
	// where it is set); Roundcube is never served on the panel's origin.
	http.HandleFunc("/webmail/", panel.handleWebmailEntry)
	http.HandleFunc(webmailAddressPath, panel.handleWebmailAddress)
	http.HandleFunc(webmailAddressCheckPath, panel.handleWebmailAddressCheck)
	http.HandleFunc(webmailAddressRemovePath, panel.handleWebmailAddressRemove)
	http.HandleFunc(webmailAddressDNSRecordPath, panel.handleWebmailAddressDNSRecord)
	http.HandleFunc(webmailAddressLeavePath, panel.handleWebmailAddressLeave)

	// Domain Management
	http.HandleFunc("/api/v1/domains", panel.handleDomains)
	http.HandleFunc("/api/v1/domains/create", panel.handleCreateDomain)

	// Domain-specific routes (PHP, general, aliases, SSL, logs, databases, delete, etc.)
	http.HandleFunc("/api/v1/domains/", panel.handleDomainSubroute)
	// Single ownership chokepoint: every /domains/{id}/... sub-resource
	// flows through here, so one guard covers them all. The first path
	// segment after the prefix is the domain ID.
	// Tek sahiplik kapısı: her /domains/{id}/... alt kaynağı buradan geçer,
	// bu yüzden tek koruma hepsini kapsar. Önekten sonraki ilk yol parçası
	// domain kimliğidir.

	// Service Configuration
	http.HandleFunc("/api/v1/config/php", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			panel.handleGetPHPConfig(w, r)
		} else if r.Method == http.MethodPost {
			panel.handleUpdatePHPConfig(w, r)
		}
	})

	// PowerDNS Configuration
	http.HandleFunc("/api/v1/vpn/status", panel.handleVPNStatus)
	http.HandleFunc("/api/v1/vpn/setup", panel.handleVPNSetup)
	http.HandleFunc("/api/v1/vpn/sync", panel.handleVPNSync)
	http.HandleFunc("/api/v1/vpn/peers", panel.handleVPNPeers)
	http.HandleFunc("/api/v1/vpn/peers/", panel.handleVPNPeerByID)
	http.HandleFunc("/api/v1/pdns/enable", panel.handlePDNSEnable)
	// alpha.121: does this server's own host name resolve publicly (read-only).
	http.HandleFunc(serverHostnameDNSPath, panel.handleServerHostnameDNS)
	http.HandleFunc(mailHostAddressPath, panel.handleMailHostAddress)
	http.HandleFunc(infrastructureDNSZonesPath, panel.handleInfrastructureDNSZones)
	http.HandleFunc(infrastructureDNSZonesPath+"/", panel.handleInfrastructureDNSZones)
	http.HandleFunc("/api/v1/dns/engine", panel.handleDNSEngine)
	http.HandleFunc(dnsOverviewPath, panel.handleDNSOverview)
	http.HandleFunc(dnsPeerInspectorToolPath, panel.handleDNSPeerInspectorTool)
	http.HandleFunc("/api/v1/dns/engine/reconcile", panel.handleDNSEngineReconcile)
	http.HandleFunc("/api/v1/dns/engine/switch/preview", panel.handleDNSEngineSwitchPreview)
	http.HandleFunc("/api/v1/dns/engine/switch", panel.handleDNSEngineSwitch)
	http.HandleFunc("/api/v1/mail/configure", panel.handleMailConfigure)
	http.HandleFunc(mailPolicyPath, panel.handleMailPolicy)
	// alpha.128: outgoing mail limits (administrator) and their notices.
	http.HandleFunc(mailOutgoingPath, panel.handleMailOutgoing)
	http.HandleFunc(mailRelayPath, panel.handleMailRelay)
	http.HandleFunc(mailRelayTestPath, panel.handleMailRelay)
	http.HandleFunc(mailServerSettingsPath, panel.handleMailServerSettings)
	http.HandleFunc(mailSubaddressingPath, panel.handleMailServerSettings)
	http.HandleFunc(mailSenderRulesPath, panel.handleMailServerSettings)
	// Search inside messages (21 Dec 2026): the server-wide index and its pass.
	http.HandleFunc(mailSearchPath, panel.handleMailSearch)
	http.HandleFunc(mailNightsPath, panel.handleMailNights)
	http.HandleFunc(mailNightsThinPath, panel.handleMailNightsThin)
	http.HandleFunc(mailRemotePath, panel.handleMailRemote)
	http.HandleFunc(mailRemotePath+"/", panel.handleMailRemote)
	http.HandleFunc(mailOutgoingReportPath, panel.handleMailOutgoing)
	http.HandleFunc(mailOutgoingNoticesPath, panel.handleOutgoingNotices)
	http.HandleFunc(mailOutgoingNoticesPath+"/", panel.handleOutgoingNotices)
	http.HandleFunc(mailPlanLimitsPath, panel.handleMailPlanLimits)
	http.HandleFunc("/api/v1/apps", panel.handleAppCatalog)
	// alpha.118: WordPress tools and malware scanning of hosted sites.
	http.HandleFunc(wordpressToolsPath, panel.handleWordPressTools)
	http.HandleFunc(malwarePath, panel.handleMalware)
	// alpha.127: the live step of a change this person sent (read only).
	http.HandleFunc(operationProgressPath, panel.handleOperationProgress)

	// System SQLite maintenance is a fixed-ID, administrator-only surface.
	// Sistem SQLite bakımı, sabit kimlikli ve yalnız yöneticiye açık bir yüzeydir.
	// It never accepts filesystem paths or arbitrary SQL from the browser.
	// Tarayıcıdan hiçbir zaman dosya yolu ya da keyfi SQL kabul etmez.
	http.HandleFunc("/api/v1/system-databases", panel.handleSystemSQLiteDatabases)
	http.HandleFunc("/api/v1/system-databases/", panel.handleSystemSQLiteDatabaseAction)

	// Node runtime management (admin-only via isAdminOnlyPath)
	// Node runtime yönetimi (isAdminOnlyPath ile yalnızca admin)
	http.HandleFunc("/api/v1/runtimes/node", panel.handleNodeRuntimes)
	http.HandleFunc("/api/v1/runtimes/node/", panel.handleNodeRuntimeSub)

	// cPanel importer (admin-only via isAdminOnlyPath)
	// cPanel içe aktarıcı (isAdminOnlyPath ile yalnızca admin)
	http.HandleFunc("/api/v1/import/cpanel/inspect", panel.handleImportInspect)
	http.HandleFunc("/api/v1/import/cpanel/apply", panel.handleImportApply)

	// Databases — ONE API surface (B1: v2 folded into v1, Jul 18). The
	// handlers parse path segments by name, not by version, so the merge is
	// routing-only. Creation is a plain POST on the collection — the old
	// "/create" suffix was a wart with exactly one obvious spelling now.
	// There is no /api/v2/ anymore; a stale client gets an honest 404.
	// Veritabanları — TEK API yüzeyi (B1: v2, v1'e katlandı, 18 Tem).
	// Handler'lar yol parçalarını sürümle değil adla çözer; birleştirme yalnız
	// yönlendirmedir. Oluşturma koleksiyona düz POST — eski "/create" eki
	// artık tek bariz yazımı olan bir pürüzdü. /api/v2/ artık yok; bayat
	// istemci dürüst bir 404 alır.
	http.HandleFunc("/api/v1/database-servers", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			panel.handleListDatabaseServers(w, r)
		case http.MethodPost:
			panel.handleCreateDatabaseV2Server(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	http.HandleFunc("/api/v1/database-servers/", func(w http.ResponseWriter, r *http.Request) {
		panel.handleDatabaseSubroute(w, r, "/api/v1/database-servers/")
	})

	// alpha.133: every database the caller may see (the left-menu Databases
	// page); the exact path wins over the /api/v1/databases/ prefix below.
	http.HandleFunc(databasesVisiblePath, panel.handleVisibleDatabases)
	// alpha.134: the administrator's view of the rights rewritten to exact
	// database names (read only).
	http.HandleFunc(databaseGrantFormsPath, panel.handleDatabaseGrantForms)
	// S1b: PostgreSQL databases closed to other accounts (postgresql_public_access.go).
	http.HandleFunc(pgPublicPath, panel.handlePostgreSQLPublicAccess)

	// Database operations
	http.HandleFunc("/api/v1/databases/", func(w http.ResponseWriter, r *http.Request) {
		panel.handleDatabaseSubroute(w, r, "/api/v1/databases/")
	})

	// User/Grant deletions
	// alpha.129: remote access to databases (docs/DATABASE-REMOTE-ACCESS.md).
	http.HandleFunc(databaseRemotePath, panel.handleDatabaseRemote)
	http.HandleFunc("/api/v1/database-users/", func(w http.ResponseWriter, r *http.Request) {
		panel.handleDatabaseSubroute(w, r, "/api/v1/database-users/")
	})

	http.HandleFunc("/api/v1/database-grants/", func(w http.ResponseWriter, r *http.Request) {
		panel.handleDatabaseSubroute(w, r, "/api/v1/database-grants/")
	})

	http.HandleFunc("/api/v1/config/mysql", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			panel.handleGetMySQLConfig(w, r)
		} else if r.Method == http.MethodPost {
			panel.handleUpdateMySQLConfig(w, r)
		}
	})

	// Serve Frontend (Vite Build) with SPA fallback for React Router
	// All non-API routes serve index.html for client-side routing
	webRoot := webDir()
	http.Handle("/", frontendHandler(webRoot))

	// The scheduled update check (D-035) is prepared before management opens:
	// its stale record is cleared and its scheduler assigned before any
	// request can read them. It is read-only on the host and never an update,
	// and it ends with the process's own stop signal.
	discoveryCtx, stopDiscovery := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stopDiscovery()
	panel.preparePanelUpdateDiscovery(discoveryCtx)
	startupGate.Open()
	// Audit rows a stopped panel could not save are written first.
	panel.resumePendingAudit()
	if !panel.startUndecidedStartupRecovery(discoveryCtx) {
		panel.startStartupPackages(discoveryCtx)
	}
	panel.resumeServerSetupExecutions()
	// Immediate background host mutators are started only after recovery,
	// route registration, and admission of normal application traffic.
	panel.startBackupScheduler()
	// alpha.118: scheduled minor WordPress core releases and malware scans.
	panel.startWordPressAutoUpdater()
	// alpha.128 (G27): site log retention, every six hours.
	panel.startSiteLogRetention()
	panel.startDeletionHolding()
	panel.startMalwareScanWorker()
	// alpha.118: remote backups; continues what a restart interrupted.
	panel.startRemoteBackupWorker()
	panel.startMailSearchWorker()
	panel.startMailNightWorker()
	panel.startMailRemoteWorker()
	panel.startMailCopyWorker()
	panel.startCertRenewalScheduler()
	// 20 Dec 2026: webmail without an address gets one by itself, carrying
	// on from its recorded state (webmail_address_auto.go).
	panel.startWebmailAddressAuto()
	// 23 Dec 2026: mail and ClamAV of an earlier release are connected by the
	// panel itself (mail_virus_scan.go).
	panel.startMailVirusConnect()
	panel.startVPNEntitlementReconciler()
	// Suspensions: continue what a restart interrupted, check end dates.
	panel.startSuspensionWorker()
	// alpha.118 (D-044): traffic collection, disk measurement and mailbox
	// quota enforcement.
	panel.startUsageWorker()
	// alpha.128: outgoing mail activity, notices, security pauses and the
	// postfwd state.
	panel.startOutgoingMailWorker()
	// Security emergencies (D-043): continue what a restart interrupted,
	// hand pending notices to the mail system.
	panel.startEmergencyWorker()
	// Service apps (alpha.118): continue install, update and removal
	// operations a restart interrupted.
	panel.resumeServiceAppOperations()
	// Runtime apps (alpha.119): continue deploys and removals.
	panel.resumeRuntimeAppOperations()
	// A pending paired DNS publication whose cause is transient (the backup
	// has not caught up) completes by itself through its exact recovery.
	panel.startDNSPendingPublicationReconciler(discoveryCtx)
	// A joined server's domain deletion whose removal the main DNS server
	// was still confirming finishes by itself once it is confirmed.
	panel.startRemoteDNSDeletionReconciler(discoveryCtx)
	// Automatic DKIM work a restart interrupted resumes from its records.
	panel.startAutomaticDKIM()
	// upd11 F2: startup mail work refused only because an update or rollback
	// still held the host is retried, bounded, once the host is idle.
	panel.startDeferredStartupMailWork(certificateDeferral, milterWiringDeferred)
	// alpha.114: a panel port change a previous process left open ends
	// here (a trial listener never survives a restart).
	panel.startPanelPortReconciler(discoveryCtx)
	// alpha.129: remote access to databases follows plans, suspensions and
	// the server switch (database_remote.go).
	panel.startDatabaseRemoteSync(discoveryCtx)
	// alpha.134: database rights by exact name (database_grant_forms.go).
	panel.startDatabaseGrantForms(discoveryCtx)
	// S1b: PostgreSQL databases made before alpha.141 closed to other
	// accounts, behind the same admission (postgresql_public_access.go).
	panel.startPostgreSQLPublicAccess(discoveryCtx)
	panel.startPanelUpdateDiscovery(discoveryCtx)
	// Slice B1: the database tools' own door on port 1924, a second listener
	// of this process with its own handler, opened only now that the startup
	// gate is open (never by --check-startup-readiness). A failure to bind is
	// kept and shown (Problems now, the tools card); it never stops the
	// panel. Its firewall step waits at least three minutes and a quiet server.
	panel.startDBToolsDoor(server.TLSConfig, tlsOn)
	// Slice S2b: the database tool's door on port 1925, opened the same way
	// and only while the build carries its screens and the tool is installed.
	panel.startDBManagerDoor(server.TLSConfig, tlsOn)
	if tlsOn {
		panel.startDBToolsFirewallStep(time.Now())
	}
	// At the stop signal both doors close beside the panel's own shutdown;
	// the 1925 door's close (its StopInstances) is waited for within its own
	// bound before the process exits (panelStopOrder, dbmanager_door.go).

	// alpha.107 (D-038 §12): vendor repositories enabled before this
	// release are confined once, in their own jobs.
	protocol := "HTTP"
	if tlsOn {
		protocol = "HTTPS"
	}
	log.Printf("Panel ready on %s (%s)", addr, protocol)
	// alpha.127: screens read the DNS proofs through a last-known answer;
	// the first one is read now, behind the start, so the first page opened
	// does not wait for it. Changes keep using the live proofs.
	displayChecksEnabled.Store(true)
	go panel.warmDisplayChecks()
	// Security release (20 November 2026): names and Node.js ports held
	// before the one name rule are read once at start (log) and shown in
	// Problems now; nothing is changed.
	go panel.logNamespaceProblemsAtStart(context.Background())
	// 21 Dec 2026: a catch-all no longer takes the mail of its domain's
	// mailboxes; a server that already has one gets the map written again
	// once at start (mail_forwarding_handlers.go).
	go panel.applyCatchAllMailboxLinesAtStart(context.Background())
	// 23 Dec 2026: the mail server's name gets its missing AAAA record, once
	// (mail_host_ipv6.go).
	go panel.addMailHostIPv6AtStart(context.Background())
	// R4a: site accounts that are another subscription's PostgreSQL user,
	// read at start and hourly (pg_peer_audit.go); nothing is changed.
	panel.startPGPeerAudit()
	if err := panel.panelStopOrder(discoveryCtx.Done(), func() error { return waitPanelHTTP(runningServer) }); err != nil {
		log.Fatal(err)
	}
}

// countUsers reports how many users exist, to gate startup.
// countUsers, başlangıcı kısıtlamak için kaç kullanıcı olduğunu bildirir.
func (p *Panel) countUsers() (int, error) {
	var n int
	err := p.db.GetDB().QueryRowContext(context.Background(), "SELECT COUNT(*) FROM users").Scan(&n)
	return n, err
}

// wireMailFiltersSynchronouslyAtStartup is the bounded startup form of the
// legacy background repair. The recovery barrier has already drained; this
// helper owns a durable agent lease and finishes before HTTP admission.
//
// R-056. It asks the host one read-only question before it takes anything.
// The repair composes Postfix's milter chain, so a server with no mail server
// on it has nothing to repair - and finding that out from inside the lease is
// how a machine nobody had configured came to carry two failed privileged host
// operations in its ledger on the day it was installed. This is the shape
// R-054 gave the firewall: probe before the durable intent exists, so an
// ordinary "not here" never takes the ledger at all.
//
// R-056. Hicbir sey almadan once makineye salt-okunur tek bir soru sorar.
// Onarim Postfix'in milter zincirini besteler; uzerinde posta sunucusu olmayan
// bir makinede onarilacak bir sey yoktur. Bicim R-054'un guvenlik duvarina
// verdigi bicimdir: kalici niyet var olmadan once yokla.
//
// It reports true only when the host refused the wiring as busy (a Panel
// started inside an update or rollback, upd11 F2); the caller then hands it to
// the bounded deferred retry. Every other outcome keeps the next-start
// behaviour.
func (p *Panel) wireMailFiltersSynchronouslyAtStartup() bool {
	if !p.mailFilterWiringHasSubject() {
		return false
	}
	response, err := p.wireMailFiltersOnce()
	if err != nil {
		if startupWorkDeferredForBusyHost(err) {
			log.Printf("milter wiring at startup: %v; %s", err, startupDeferredRetryNote)
			return true
		}
		log.Printf("milter wiring at startup: %v", err)
		return false
	}
	if response.Detail != "" {
		log.Printf("milter chain: %s", response.Detail)
	}
	return false
}

// wireMailFiltersOnce is one durable, lease-bound Agent.WireMailFilters call.
// A busy host refuses it at admission, before any durable job or host change.
// wireMailFiltersOnce, kalici ve kiraya bagli tek bir Agent.WireMailFilters
// cagrisidir. Mesgul makine onu kabulde, hicbir is ya da degisiklikten once
// reddeder.
func (p *Panel) wireMailFiltersOnce() (transport.WireMailFiltersResponse, error) {
	var response transport.WireMailFiltersResponse
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	err := p.withStandaloneAgentMutation(
		ctx,
		"mail_filter_wire",
		"startup",
		"",
		func(callCtx context.Context, binding agentMutationBinding) error {
			request := transport.ServiceMutationRequest{
				ServiceMutationBinding: binding,
			}
			callErr := p.callAgentContext(
				callCtx,
				"Agent.WireMailFilters",
				&request,
				&response,
			)
			// 20 Nov 2026: whether mail is signed only for the sender's own
			// domain, for Monitoring → Problems now (mail_signing_problem.go);
			// an answer that did not arrive is recorded as unknown.
			p.recordMailSigningCall(ctx, response.Signing, callErr)
			if callErr != nil {
				return callErr
			}
			if response.Error != "" {
				// R-056. The ledger's own words for a failed host mutation say
				// that one did not complete, which is true of every one of
				// them and tells an operator nothing about this one. The host
				// said why; carry it.
				// R-056. Defterin kendi sozleri hicbir seyi adlandirmaz;
				// makine nedenini soyledi, onu tasi.
				return namedHostOperationFailure(
					mailFilterWiringFailureSentence(response.Error),
					errors.New(response.Error),
				)
			}
			return nil
		},
	)
	return response, err
}

// mailFilterWiringHasSubject asks the host whether there is a mail server here
// whose milter chain could need composing. A host that cannot be asked - no
// agent yet, a call that failed - is not assumed to be empty: the repair runs
// and reports for itself, exactly as it did before this check existed.
//
// mailFilterWiringHasSubject, makinede zincirinin bestelenmesi gerekebilecek
// bir posta sunucusu olup olmadigini sorar. Sorulamayan bir makine bos
// varsayilmaz.
func (p *Panel) mailFilterWiringHasSubject() bool {
	present, detail := p.mailFilterWiringSubject()
	if !present {
		log.Printf("milter chain: nothing to wire at startup: %s", detail)
		// No mail server here: nothing signs mail, and an earlier state does
		// not stand (review of alpha.143, finding 5).
		p.recordMailSigningState(context.Background(), &transport.MailSigningState{State: "no_dkim"})
	}
	return present
}

// mailFilterWiringSubject is the same read-only question without a log line,
// so the deferred retry writes at most one line per attempt.
func (p *Panel) mailFilterWiringSubject() (bool, string) {
	var state transport.MailFilterWiringStateResponse
	if err := p.callAgent(
		"Agent.MailFilterWiringState", &transport.Empty{}, &state,
	); err != nil {
		return true, ""
	}
	if state.MailServerInstalled {
		return true, ""
	}
	detail := state.Detail
	if detail == "" {
		detail = "no mail server is installed on this server"
	}
	return false, detail
}

// mailFilterWiringFailureSentence names what was attempted and what stopped
// it, in that order, because those are the two things the ledger's generic
// sentence leaves out.
// mailFilterWiringFailureSentence, once nenin denendigini sonra neyin
// durdurdugunu adlandirir.
func mailFilterWiringFailureSentence(reason string) string {
	return "Composing this server's Postfix mail filter chain did not " +
		"finish, and nothing on this server was changed by it. Reason: " +
		reason
}

func (p *Panel) handleServices(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Call RPC
	var services []core.Service
	err := p.callAgent("Agent.GetServices", &transport.Empty{}, &services)
	if err != nil {
		writeServerError(w, err)
		return
	}

	// Filter domain-specific configs from nginx
	for i := range services {
		if services[i].Name == "nginx" {
			filtered := []core.ConfigFile{}
			for _, cf := range services[i].ConfigFiles {
				// Exclude vhost configs - they belong to Domains section
				if !strings.Contains(cf.Path, "/etc/nginx/sites-available/") &&
					!strings.Contains(cf.Path, "/etc/nginx/sites-enabled/") {
					filtered = append(filtered, cf)
				}
			}
			services[i].ConfigFiles = filtered
		}
	}

	json.NewEncoder(w).Encode(services)
}

func (p *Panel) handleServiceAction(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method == "OPTIONS" {
		return
	}

	if r.Method != "POST" {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	// alpha.127: the progress window follows these steps (operation_steps.go).
	reportOperationPlan(r.Context(), "check", "action", "refresh")
	reportOperationStep(r.Context(), "check")
	var req struct {
		ServiceName string `json:"service_name"`
		Name        string `json:"name"`   // Support 'name' from frontend
		Action      string `json:"action"` // start, stop, restart, reload
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeClientError(w, http.StatusBadRequest, "invalid request")
		return
	}

	// Use Name if ServiceName is empty
	serviceName := req.ServiceName
	if serviceName == "" {
		serviceName = req.Name
	}
	serviceName = strings.TrimSuffix(strings.TrimSpace(serviceName), ".service")
	service := core.ServiceForUnit(serviceName)
	if serviceName == "" || service == nil {
		writeClientError(w, http.StatusBadRequest, "unknown managed service")
		return
	}

	switch req.Action {
	case "start", "stop", "restart", "reload":
	default:
		writeClientError(w, http.StatusBadRequest, "invalid action")
		return
	}
	if managedDNSEngineService(service) {
		writeDNSEngineWorkflowRequired(w)
		return
	}
	release, busy := p.beginServiceMutation(w, r)
	if busy {
		return
	}
	defer release()
	var reply transport.ServiceActionResult
	reportOperationStep(r.Context(), "action")
	err := p.withStandaloneAgentMutation(r.Context(), "service_"+req.Action, serviceName, "", func(callCtx context.Context, binding agentMutationBinding) error {
		request := transport.ServiceMutationActionRequest{
			ServiceMutationBinding: binding,
			ServiceName:            serviceName,
			Action:                 req.Action,
		}
		if err := p.callAgentContext(callCtx, "Agent.ServiceMutationAction", &request, &reply); err != nil {
			return err
		}
		if reply.Error != "" {
			return errors.New(reply.Error)
		}
		return nil
	})

	if err != nil {
		// Start/stop/restart changed (or failed to change) the server's real
		// state and left NO trace in the ledger — the operator could not show
		// what they had done, and neither could I reconstruct it (25 Jul).
		// Başlat/durdur/yeniden başlat, sunucunun gerçek durumunu değiştirdi
		// (ya da değiştiremedi) ve defterde HİÇ iz bırakmıyordu — operatör ne
		// yaptığını gösteremiyordu, ben de yeniden kuramıyordum (25 Tem).
		// An outcome the Agent could not establish is recorded as that, not as
		// a failure (10 Oct 2026; service_action_outcome.go).
		// Agent'ın belirleyemediği sonuç hata diye değil, bilinmiyor diye yazılır.
		outcome := "failed"
		if reply.Outcome == transport.ServiceActionUnknown {
			outcome = "unknown"
		}
		p.audit(r, "service."+req.Action+"."+outcome+":"+serviceName+" — "+auditReason(err.Error()), "service", 0)
		if reply.Outcome != "" {
			// The action may have changed real state; the cached scan is
			// refreshed so the page does not keep showing the earlier one. The
			// answer is the outcome either way.
			if _, scanErr := p.scanManagedServices(r.Context()); scanErr != nil {
				log.Printf("service scan after %s %s (%s): %v", req.Action, serviceName, outcome, scanErr)
			}
			if writeServiceActionOutcome(w, serviceName, req.Action, &reply) {
				return
			}
		}
		writeServerError(w, err)
		return
	}
	if reply.Error != "" {
		p.audit(r, "service."+req.Action+".failed:"+serviceName+" — "+auditReason(reply.Error), "service", 0)
		writeClientError(w, http.StatusConflict, reply.Error)
		return
	}
	p.audit(r, "service."+req.Action+":"+serviceName, "service", 0)

	// The action changed real state, so the cached scan is stale; refresh it
	// here — one deliberate action, one scan — so pages keep loading from
	// cache without ever probing on their own.
	// Eylem gerçek durumu değiştirdi; önbellekteki tarama bayatladı. Burada
	// tazele — bir bilinçli eylem, bir tarama — sayfalar kendi başına
	// yoklama yapmadan önbellekten yüklenmeye devam etsin.
	reportOperationStep(r.Context(), "refresh")
	if _, err := p.scanManagedServices(r.Context()); err != nil {
		log.Printf("service scan after %s %s: %v", req.Action, serviceName, err)
		p.audit(r, "service."+req.Action+".refresh.failed:"+serviceName+" — "+auditReason(err.Error()), "service", 0)
		writeServiceStateRefreshFailed(w)
		return
	}

	json.NewEncoder(w).Encode(serviceActionSuccessAnswer(serviceName, req.Action, reply))
}

// handleConfig reads (GET ?path=) and writes (POST {path, content, version}) a
// managed configuration file through the Agent.
//
// A read answers the file's content with the version of the exact bytes read,
// or an error: a file that could not be read is never answered as empty. A
// write must carry that version back and is refused, before anything is
// written, when it carries none or when the file changed since (9 Oct 2026).
// The audit entry names the path and the refusal's code, never the content or
// the line a service said about it.
//
// handleConfig, yönetilen bir yapılandırma dosyasını Agent üzerinden okur ve
// yazar. Okuma, dosyanın içeriğini okunan baytların sürümüyle ya da bir hatayla
// yanıtlar; okunamayan dosya asla boş diye yanıtlanmaz. Yazı o sürümü geri
// taşımak zorundadır.
func (p *Panel) handleConfig(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method == "OPTIONS" {
		return
	}

	if r.Method == "POST" {
		var req struct {
			Path    string `json:"path"`
			Content string `json:"content"`
			Version string `json:"version"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeClientError(w, http.StatusBadRequest, "invalid request")
			return
		}
		if req.Path == "" {
			writeClientError(w, http.StatusBadRequest, "path required")
			return
		}
		// A page that never loaded the file cannot replace it. The Agent
		// refuses it too.
		// Dosyayı hiç yüklememiş bir sayfa onu değiştiremez.
		if req.Version == "" {
			p.audit(r, "config.write.refused:"+req.Path+" — "+errCodeSettingsVersionRequired, "config", 0)
			writeSettingsVersionRequired(w, settingsResourceConfigFile)
			return
		}

		var reply transport.UpdateConfigResponse
		err := p.callAgent("Agent.UpdateConfig", &transport.UpdateConfigArgs{
			Path:    req.Path,
			Content: req.Content,
			Version: req.Version,
		}, &reply)

		if err != nil {
			// Wire, protocol and unexpected agent failures remain server
			// errors. Expected operator failures are returned below as typed
			// response data and must never be inferred from this text.
			p.audit(r, "config.write.failed:"+req.Path+" — "+auditReason(err.Error()), "config", 0)
			writeServerError(w, err)
			return
		}
		if reply.Error != nil {
			p.audit(r, "config.write.failed:"+req.Path+" — "+auditReason(string(reply.Error.Code)+" "+reply.Error.Reason), "config", 0)
			writeConfigRPCError(w, reply.Error)
			return
		}
		// An Agent that does not answer with the version of what is on disk
		// now is an older one that wrote without checking; the result cannot
		// be confirmed.
		// Diskteki dosyanın sürümüyle yanıt vermeyen Agent eski bir Agent'tır.
		if !reply.Success || reply.Version == "" {
			err := errors.New("agent did not confirm configuration update")
			p.audit(r, "config.write.failed:"+req.Path+" — "+auditReason(err.Error()), "config", 0)
			writeServerError(w, err)
			return
		}

		// Writing a root-owned file is the last thing that should be quieter
		// than a service restart, which has always been audited.
		// Root'a ait bir dosyayı yazmak, her zaman denetlenen servis yeniden
		// başlatmasından daha sessiz olmaması gereken son şeydir.
		if reply.Unchanged {
			p.audit(r, "config.write.unchanged:"+req.Path, "config", 0)
		} else {
			p.audit(r, "config.write:"+req.Path+" — "+auditReason(reply.Applied+" backup "+reply.Backup), "config", 0)
		}
		restart := reply.RestartRequired
		if restart == nil {
			restart = []string{}
		}
		json.NewEncoder(w).Encode(map[string]any{
			"success":          true,
			"version":          reply.Version,
			"unchanged":        reply.Unchanged,
			"backup":           reply.Backup,
			"applied":          reply.Applied,
			"daemon_check":     reply.DaemonCheck,
			"restart_required": restart,
		})
		return
	}

	// GET
	path := r.URL.Query().Get("path")
	if path == "" {
		http.Error(w, "path required", http.StatusBadRequest)
		return
	}

	var reply transport.ConfigResponse
	err := p.callAgent("Agent.GetConfig", &transport.GetConfigArgs{Path: path}, &reply)
	if err != nil {
		p.audit(r, `config.read.failed:`+path+` — `+auditReason(err.Error()), `config`, 0)
		writeServerError(w, err)
		return
	}
	if reply.Error != nil {
		p.audit(r, `config.read.failed:`+path+` — `+auditReason(string(reply.Error.Code)), `config`, 0)
		writeConfigRPCError(w, reply.Error)
		return
	}
	// No version means the Agent is an older one whose writes are not
	// protected; its answer is not offered as something a save can be built
	// from.
	// Sürüm yoksa Agent eskidir; yanıtı bir kaydın kurulabileceği şey diye
	// sunulmaz.
	if reply.Version == "" {
		p.audit(r, `config.read.failed:`+path+` — no version`, `config`, 0)
		writeCurrentSettingsUnreadable(w, settingsResourceConfigFile)
		return
	}

	p.audit(r, `config.read:`+path, `config`, 0)
	json.NewEncoder(w).Encode(reply)
}
