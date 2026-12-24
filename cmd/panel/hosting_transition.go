package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/alicelik/celikpanel/internal/nodesite"
	"github.com/alicelik/celikpanel/internal/panellisten"
	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/sitesandbox"
	"github.com/alicelik/celikpanel/internal/transport"
)

const (
	hostingMutationTimeout     = 12 * time.Minute
	hostingCompensationTimeout = 3 * time.Minute
)

var (
	errHostingSiteNotFound     = errors.New("hosting site not found")
	errHostingConcurrentChange = errors.New("hosting configuration changed concurrently")
	errHostingPortInUse        = errors.New("application port is already assigned")
	// errHostingPortNotAllowed: a named port outside the Node.js range or of
	// one of this server's own services (nodeSitePortChoiceRefusal).
	errHostingPortNotAllowed = errors.New("application port is not one a site may use")
	errHostingActivation     = errors.New("hosting activation failed and the previous configuration was restored")
	errHostingRestore        = errors.New("hosting activation failed and runtime restoration is incomplete")
	// errHostingPHPMissing: the site becomes a PHP site and this server runs
	// no PHP-FPM the panel manages. Nothing was changed.
	errHostingPHPMissing = errors.New("no PHP-FPM is installed on this server")
	// errHostingPHPNotOffered: a customer's site becomes a PHP site and no
	// installed PHP version is offered to customers. Nothing was changed.
	errHostingPHPNotOffered = errors.New("no installed PHP version is offered to customers")
	// errHostingNoFreePort: no port of the Node.js range is free (second
	// boundary review S-5; it was a bare deadline error).
	errHostingNoFreePort = errors.New("no free port is left for Node.js sites on this server")
)

// hostingPHPWithdrawnError: the site becomes a PHP site and every installed
// PHP version is withdrawn for security (D-043). Nothing was changed.
type hostingPHPWithdrawnError struct{ versions []string }

func (e *hostingPHPWithdrawnError) Error() string {
	return "every installed PHP version is withdrawn for security: " + strings.Join(e.versions, ", ")
}

type hostingOperationLock struct {
	token chan struct{}
	refs  int
}

var domainHostingOperationLocks = struct {
	sync.Mutex
	entries map[int]*hostingOperationLock
}{entries: make(map[int]*hostingOperationLock)}

// Application ports are a machine-wide namespace. Holding this lease across
// every transition into or out of Node prevents two domains from reserving the
// same free port, and prevents a newly allocated app from racing an old app
// that nginx has stopped using but systemd has not removed yet.
var hostingAppPortLease = func() chan struct{} {
	lease := make(chan struct{}, 1)
	lease <- struct{}{}
	return lease
}()

func lockDomainHostingOperation(ctx context.Context, domainID int) (func(), error) {
	domainHostingOperationLocks.Lock()
	entry := domainHostingOperationLocks.entries[domainID]
	if entry == nil {
		entry = &hostingOperationLock{token: make(chan struct{}, 1)}
		entry.token <- struct{}{}
		domainHostingOperationLocks.entries[domainID] = entry
	}
	entry.refs++
	domainHostingOperationLocks.Unlock()

	select {
	case <-ctx.Done():
		domainHostingOperationLocks.Lock()
		entry.refs--
		if entry.refs == 0 {
			delete(domainHostingOperationLocks.entries, domainID)
		}
		domainHostingOperationLocks.Unlock()
		return nil, ctx.Err()
	case <-entry.token:
		return func() {
			entry.token <- struct{}{}
			domainHostingOperationLocks.Lock()
			entry.refs--
			if entry.refs == 0 {
				delete(domainHostingOperationLocks.entries, domainID)
			}
			domainHostingOperationLocks.Unlock()
		}, nil
	}
}

func lockHostingAppPort(ctx context.Context) (func(), error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-hostingAppPortLease:
		return func() { hostingAppPortLease <- struct{}{} }, nil
	}
}

// Once authorized, a hosting mutation must finish or compensate even when the
// browser disconnects. WithoutCancel preserves request values but removes the
// client lifetime; the operation still has a reviewed hard deadline.
func hostingDurableContext(parent context.Context) (context.Context, context.CancelFunc) {
	if parent == nil {
		parent = context.Background()
	}
	return context.WithTimeout(context.WithoutCancel(parent), hostingMutationTimeout)
}

func hostingCompensationContext() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), hostingCompensationTimeout)
}

type hostingRuntimeState struct {
	SiteID         int
	DomainID       int
	DomainName     string
	DocumentRoot   string
	ProjectType    string
	AppPort        sql.NullInt64
	StartCommand   sql.NullString
	RuntimeVersion sql.NullString
	ForwardTo      sql.NullString
	ForwardCode    sql.NullInt64
	// AppRunAs (alpha.107, D-038 §6): 'site' runs the Node.js application as
	// the site's own user; NULL is the shared web user (every application
	// made before this release).
	AppRunAs sql.NullString
	// PHPVersion and PHPSocket are the site's PHP-FPM pool: recorded when the
	// site is created as, or becomes, a PHP site, and kept when it becomes
	// another type, so the site's deletion removes the pool and a return to
	// PHP finds it (alpha.113, D2).
	PHPVersion sql.NullString
	PHPSocket  sql.NullString
}

func (p *Panel) handleUpdateHosting(w http.ResponseWriter, r *http.Request, domainID int) {
	// alpha.127: the progress window follows these steps (operation_steps.go).
	reportOperationPlan(r.Context(), "check", "switch")
	reportOperationStep(r.Context(), "check")
	var req hostingSettings
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeClientError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if !validProjectTypes[req.ProjectType] {
		writeClientError(w, http.StatusBadRequest, "project_type must be one of php, static, node, proxy, forwarding")
		return
	}
	// alpha.118: a domain that serves an AI or automation app keeps its type
	// until the app is removed.
	if p.refuseHostingChangeWithServiceApp(w, r, domainID) {
		return
	}
	// alpha.119: the same for a runtime app.
	if p.refuseHostingChangeWithRuntimeApp(w, r, domainID) {
		return
	}

	// alpha.114: protected folders and redirects stay until the person removes
	// them; a type that cannot carry them is refused with the next step.
	if message, err := p.refuseProjectTypeWithSiteFeatures(r.Context(), domainID, req.ProjectType); err != nil {
		writeServerError(w, err)
		return
	} else if message != "" {
		writeCodedError(w, http.StatusConflict, errCodeSiteFeatureUnavail, message, "")
		return
	}

	switch req.ProjectType {
	case "node":
		if strings.TrimSpace(req.StartCommand) == "" {
			writeClientError(w, http.StatusBadRequest, "start_command is required for node projects")
			return
		}
		if strings.TrimSpace(req.RuntimeVersion) == "" {
			writeCodedError(
				w,
				http.StatusBadRequest,
				errCodeRuntimeVersionRequired,
				"pick a Node.js version installed by the panel",
				"/components",
			)
			return
		}
		if req.AppPort < 0 || req.AppPort > 65535 ||
			(req.AppPort > 0 && req.AppPort < 1024) {
			writeClientError(w, http.StatusBadRequest, "app_port must be between 1024 and 65535")
			return
		}
	case "forwarding":
		// The one check Add domain's Forwarding choice runs too
		// (forwarding_settings.go).
		settings, reason := checkForwardingSettings(req.ForwardTo, req.ForwardCode, p.siteWebServerOf(r.Context(), domainID))
		if reason != "" {
			writeForwardTargetRefusal(w, reason)
			return
		}
		req.ForwardTo, req.ForwardCode = settings.To, settings.Code
	case "proxy":
		// alpha.117 (D-042): the proxy type is a right of the subscription.
		if !p.requireDomainRight(w, r, domainID, rightSiteProxy) {
			return
		}
		// nginx fetches this address on the server: only a public address
		// of another machine is accepted, for every caller (proxy_target.go).
		if p.refuseProxyTarget(r.Context(), w, req.ForwardTo) {
			return
		}
	}

	// alpha.108 (D-038 §14): a customer's application takes a Node.js
	// version the administrator offers; the one it runs (or another patch of
	// its line) is kept.
	if req.ProjectType == "node" {
		current := ""
		if state, err := p.loadHostingRuntimeState(r.Context(), domainID); err == nil && state.ProjectType == "node" && state.RuntimeVersion.Valid {
			current = state.RuntimeVersion.String
		}
		if p.refuseVersionNotOffered(w, r, domainID, "node", current, strings.TrimSpace(req.RuntimeVersion)) {
			return
		}
	}
	// alpha.108 review: a customer's site that becomes a PHP site again
	// takes the PHP version recorded for it; no path may land a customer on
	// a PHP version the administrator does not offer.
	// A site with no PHP version recorded (one created as a static site)
	// takes the newest installed version the customer is offered.
	var phpPolicy *offeredVersions
	if req.ProjectType == "php" && !callerIsAdministrator(r) {
		var phpVersion, previousType string
		err := p.db.GetDB().QueryRowContext(r.Context(), `SELECT COALESCE(php_version, ''), COALESCE(project_type, 'php') FROM sites WHERE domain_id = ?`, domainID).Scan(&phpVersion, &previousType)
		if err == nil && previousType != "php" {
			subID, subErr := p.domainSubscriptionID(r.Context(), domainID)
			if subErr != nil {
				writeClientError(w, http.StatusNotFound, "domain not found")
				return
			}
			policy, rights, err := p.subscriptionVersionPolicy(r.Context(), subID)
			if err != nil {
				writeServerError(w, fmt.Errorf("versions offered to customers: %w", err))
				return
			}
			if phpVersion != "" && !policy.offered("php", phpVersion) {
				writeVersionRefusal(w, rights, "php", phpVersion)
				return
			}
			phpPolicy = &policy
		}
	}

	ctx, cancel := hostingDurableContext(r.Context())
	defer cancel()
	previous, previousErr := p.loadHostingRuntimeState(ctx, domainID)
	reportOperationStep(ctx, "switch")
	appPort, err := p.transitionHostingWithPolicy(ctx, domainID, req, phpPolicy)
	var reachRefused *appReachRefusedError
	switch {
	case err == nil:
		if previousErr == nil {
			p.auditHostingChange(r, domainID, previous, req)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"success":  true,
			"app_port": appPort,
		})
	case errors.Is(err, errHostingSiteNotFound):
		writeClientError(w, http.StatusNotFound, "site not found")
	case errors.Is(err, errHostingConcurrentChange):
		writeClientError(w, http.StatusConflict, "hosting settings changed; reload and try again")
	case errors.Is(err, errHostingPortInUse), errors.Is(err, errHostingPortNotAllowed):
		// One answer whatever the port is used by: the person learns no
		// other site's or service's port.
		writeAppPortRefusal(w)
	case errors.Is(err, errHostingNoFreePort):
		writeAppNoFreePort(w)
	case errors.Is(err, errHostingPHPMissing):
		writeHostingPHPRefusal(w, errCodePHPRequired, adminInstallAction(r, "php-fpm"),
			"PHP-FPM is not installed on this server, so the site was not switched to PHP. Nothing was changed. "+
				"The server administrator installs PHP-FPM from Components, then the site is switched to PHP again.")
	case errors.As(err, new(*hostingPHPWithdrawnError)):
		var withdrawn *hostingPHPWithdrawnError
		errors.As(err, &withdrawn)
		name := "PHP " + strings.Join(withdrawn.versions, ", ")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusConflict)
		_ = json.NewEncoder(w).Encode(apiErrorBody{
			Error: "Nothing was changed: " + name + " is withdrawn for security on this server, so the site was not switched to PHP. " +
				"The administrator installs a PHP version that is not withdrawn, or re-enables " + name + " once it is patched; then the site is switched to PHP again.",
			Code: errCodeSecurityEmergencyWithdrawn, Reason: hostingReasonSwitch, Action: "/components",
			Vars: map[string]string{"name": name},
		})
	case errors.Is(err, errHostingPHPNotOffered):
		writeHostingPHPRefusal(w, errCodeNoVersionOffered, "",
			"No installed PHP version is offered to customers on this server, so the site was not switched to PHP. Nothing was changed. "+
				"Ask your administrator to offer one, then switch the site to PHP again.")
	case errors.Is(err, errHostingActivation) && errors.As(err, &reachRefused):
		// R4a: the program's port was refused by the reach table and the
		// previous configuration is in force again: said by its code.
		log.Printf("hosting transition domain %d: %v", domainID, err)
		writeHostingReachRefusal(w, reachRefused, callerIsAdministrator(r))
	case errors.Is(err, errHostingActivation):
		log.Printf("hosting transition domain %d: %v", domainID, err)
		writeClientError(w, http.StatusConflict, hostingActivationRefused)
	default:
		writeServerErrorFor(w, r, err)
	}
}

// hostingActivationRefused: the message of a hosting change whose activation
// failed and whose previous configuration was restored.
const hostingActivationRefused = "the hosting change could not be activated; the previous configuration was restored"

func (p *Panel) transitionHosting(
	ctx context.Context,
	domainID int,
	req hostingSettings,
) (int, error) {
	return p.transitionHostingWithPolicy(ctx, domainID, req, nil)
}

// transitionHostingWithPolicy is transitionHosting with the versions a
// customer is offered (nil: an administrator, who is never restricted).
func (p *Panel) transitionHostingWithPolicy(
	ctx context.Context,
	domainID int,
	req hostingSettings,
	phpPolicy *offeredVersions,
) (int, error) {
	unlockDomain, err := lockDomainHostingOperation(ctx, domainID)
	if err != nil {
		return 0, err
	}
	defer unlockDomain()

	previous, err := p.loadHostingRuntimeState(ctx, domainID)
	if err != nil {
		return 0, err
	}

	var unlockPort func()
	if previous.ProjectType == "node" || req.ProjectType == "node" {
		unlockPort, err = lockHostingAppPort(ctx)
		if err != nil {
			return 0, err
		}
		defer unlockPort()
	}

	target := previous
	target.ProjectType = req.ProjectType
	target.AppPort = sql.NullInt64{}
	target.StartCommand = sql.NullString{}
	target.RuntimeVersion = sql.NullString{}
	target.ForwardTo = sql.NullString{}
	target.ForwardCode = sql.NullInt64{}

	switch req.ProjectType {
	case "node":
		// alpha.107 (D-038 §6): a new application runs as the site's own
		// user; an existing one keeps the account it runs as.
		if previous.ProjectType != "node" {
			target.AppRunAs = sql.NullString{String: "site", Valid: true}
		}
		port, kept := req.AppPort, 0
		if previous.ProjectType == "node" && previous.AppPort.Valid {
			kept = int(previous.AppPort.Int64)
			// A kept port of one of this server's own services (set before
			// this rule) is not kept: the save gives the site a free port.
			// The tools' door (1924) the same: saving is where the port is
			// chosen again, so the owner's save moves the site off it, while
			// its vhost and limits keep being rendered until then (slice B1,
			// second fix round, point 1).
			// The database tool's door (1925, slice S2b) by the same rule.
			if sitesandbox.NodePortRefusal(kept, panelPort()) != "" || kept == panellisten.DBToolsPort || kept == panellisten.DBManagerPort {
				if port == kept {
					port = 0
				}
				kept = 0
			}
		}
		if port == 0 {
			port = kept
		}
		if port == 0 {
			port, err = p.allocateAppPort(ctx)
			if err != nil {
				return 0, err
			}
		} else if port != kept {
			// A port the person names (security release, 20 November 2026):
			// only from the range the panel gives Node.js sites, and never a
			// port of this server's own services. A site's existing port is
			// kept as it is; the Agent still refuses a server port.
			if nodeSitePortChoiceRefusal(port) != "" {
				return 0, errHostingPortNotAllowed
			}
		}
		var conflicts int
		if err := p.db.GetDB().QueryRowContext(ctx, `
			SELECT COUNT(*)
			FROM sites
			WHERE app_port = ? AND id <> ?`, port, previous.SiteID).Scan(&conflicts); err != nil {
			return 0, err
		}
		if conflicts != 0 {
			return 0, errHostingPortInUse
		}
		target.AppPort = sql.NullInt64{Int64: int64(port), Valid: true}
		target.StartCommand = sql.NullString{String: strings.TrimSpace(req.StartCommand), Valid: true}
		target.RuntimeVersion = sql.NullString{String: strings.TrimSpace(req.RuntimeVersion), Valid: true}
	case "proxy":
		target.ForwardTo = sql.NullString{String: strings.TrimSpace(req.ForwardTo), Valid: true}
	case "forwarding":
		target.ForwardTo = sql.NullString{String: strings.TrimSpace(req.ForwardTo), Valid: true}
		target.ForwardCode = sql.NullInt64{Int64: int64(req.ForwardCode), Valid: true}
	}

	// A site that becomes a PHP site needs its own PHP-FPM pool before nginx
	// sends PHP to it. A site created as another type (Add Domain creates a
	// static site, D-013) has none and no socket recorded: the vhost was
	// refused ("PHP-FPM socket must be the per-site managed socket") and the
	// change was answered 409 (alpha.113 final acceptance, D2). The pool is
	// written the way site creation writes it (D-031 trigger "create": an
	// absent file is written, CelikPanel's unchanged file is kept current, a
	// file the owner changed is kept), then the socket is recorded with the
	// type, then the vhost is applied. A pool this transition wrote is
	// removed again when the transition is undone.
	//
	// R3a (B): a site whose record names no shared pool gets its own PHP
	// service instead, through the new PHP site's writer, where the server
	// can hold one (hosting_php_own_service.go); a change away from PHP
	// removes that service once nginx no longer sends PHP to it.
	var createdPool *hostingCreatedPool
	var createdOwnPHP *hostingCreatedOwnPHP
	if target.ProjectType == "php" && previous.ProjectType != "php" {
		version, err := p.hostingPHPVersion(ctx, previous, phpPolicy)
		if err != nil {
			return 0, err
		}
		own := false
		if hostingTakesOwnPHPService(previous) {
			if own, err = p.ensureHostingOwnPHPService(ctx, previous, version); err != nil {
				return 0, err
			}
		}
		target.PHPVersion = sql.NullString{String: version, Valid: true}
		if own {
			createdOwnPHP = &hostingCreatedOwnPHP{SiteID: previous.SiteID, DomainID: previous.DomainID, Domain: previous.DomainName}
			target.PHPSocket = sql.NullString{String: services.PerSitePHPSocketPath(previous.SiteID), Valid: true}
		} else {
			createdPool, err = p.ensureHostingPHPPool(ctx, previous, version)
			if err != nil {
				return 0, err
			}
			target.PHPSocket = sql.NullString{
				String: services.PHPFPMSocketPath(version, fmt.Sprintf("site%d", previous.SiteID)),
				Valid:  true,
			}
		}
	}
	undoCreatedPool := func(err error) error {
		p.removeCreatedHostingPool(createdPool, err)
		p.removeCreatedHostingOwnPHP(createdOwnPHP, err)
		return err
	}

	// Start or reconfigure the new application before publishing a vhost that
	// sends traffic to it. A transport failure is ambiguous because net/rpc
	// cannot cancel an already dispatched agent method, so every failure takes
	// the same compensation path.
	if target.ProjectType == "node" {
		trigger := transport.SiteFileTriggerChange
		if previous.ProjectType != "node" {
			trigger = transport.SiteFileTriggerCreate
		}
		if err := p.applyHostingApp(ctx, target, trigger); err != nil {
			if hostingAppHeld(err) {
				return 0, err
			}
			return 0, p.compensateHostingFailure(err, previous, target, false)
		}
	}

	if err := p.compareAndSwapHostingState(ctx, previous, target); err != nil {
		if target.ProjectType == "node" {
			return 0, p.compensateHostingFailure(err, previous, target, false)
		}
		return 0, undoCreatedPool(err)
	}
	if target.ProjectType == "node" {
		p.virusDoorAfterChange(ctx, target.SiteID)
	}

	if err := p.applyVhostForDomain(ctx, domainID); err != nil {
		return 0, undoCreatedPool(p.compensateHostingFailure(err, previous, target, true))
	}

	// Keep the old Node process alive until nginx no longer points at it.
	if previous.ProjectType == "node" && target.ProjectType != "node" {
		if err := p.removeHostingApp(ctx, previous.SiteID); err != nil {
			return 0, p.compensateHostingFailure(err, previous, target, true)
		}
	}

	// R3a (B): the site's own PHP service goes once nginx no longer sends PHP
	// to it, as a site's deletion removes it.
	if previous.ProjectType == "php" && target.ProjectType != "php" && hostingHasOwnPHPService(previous) {
		if err := p.leaveHostingOwnPHPService(ctx, previous, target); err != nil {
			return 0, err
		}
	}

	if target.AppPort.Valid {
		return int(target.AppPort.Int64), nil
	}
	return 0, nil
}

func (p *Panel) loadHostingRuntimeState(
	ctx context.Context,
	domainID int,
) (hostingRuntimeState, error) {
	var state hostingRuntimeState
	err := p.db.GetDB().QueryRowContext(ctx, `
		SELECT s.id, s.domain_id, d.name, s.document_root,
		       COALESCE(s.project_type, 'php'), s.app_port, s.start_command,
		       s.runtime_version, s.forward_to, s.forward_code, s.app_run_as,
		       s.php_version, s.php_fpm_socket
		FROM sites s
		JOIN domains d ON d.id = s.domain_id
		WHERE s.domain_id = ?`, domainID).Scan(
		&state.SiteID,
		&state.DomainID,
		&state.DomainName,
		&state.DocumentRoot,
		&state.ProjectType,
		&state.AppPort,
		&state.StartCommand,
		&state.RuntimeVersion,
		&state.ForwardTo,
		&state.ForwardCode,
		&state.AppRunAs,
		&state.PHPVersion,
		&state.PHPSocket,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return hostingRuntimeState{}, errHostingSiteNotFound
	}
	return state, err
}

func nullableHostingInt(value sql.NullInt64) any {
	if !value.Valid {
		return nil
	}
	return value.Int64
}

func nullableHostingString(value sql.NullString) any {
	if !value.Valid {
		return nil
	}
	return value.String
}

func (p *Panel) compareAndSwapHostingState(
	ctx context.Context,
	from hostingRuntimeState,
	to hostingRuntimeState,
) error {
	result, err := p.db.GetDB().ExecContext(ctx, `
		UPDATE sites
		SET project_type = ?, app_port = ?, start_command = ?,
		    runtime_version = ?, forward_to = ?, forward_code = ?,
		    app_run_as = ?, php_version = ?, php_fpm_socket = ?,
		    updated_at = datetime('now')
		WHERE id = ?
		  AND COALESCE(project_type, 'php') = ?
		  AND app_port IS ?
		  AND start_command IS ?
		  AND runtime_version IS ?
		  AND forward_to IS ?
		  AND forward_code IS ?
		  AND php_version IS ?
		  AND php_fpm_socket IS ?`,
		to.ProjectType,
		nullableHostingInt(to.AppPort),
		nullableHostingString(to.StartCommand),
		nullableHostingString(to.RuntimeVersion),
		nullableHostingString(to.ForwardTo),
		nullableHostingInt(to.ForwardCode),
		nullableHostingString(to.AppRunAs),
		nullableHostingString(to.PHPVersion),
		nullableHostingString(to.PHPSocket),
		from.SiteID,
		from.ProjectType,
		nullableHostingInt(from.AppPort),
		nullableHostingString(from.StartCommand),
		nullableHostingString(from.RuntimeVersion),
		nullableHostingString(from.ForwardTo),
		nullableHostingInt(from.ForwardCode),
		nullableHostingString(from.PHPVersion),
		nullableHostingString(from.PHPSocket),
	)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected != 1 {
		return errHostingConcurrentChange
	}
	// R4a: a Node.js site's port given, changed or freed: the reach table
	// follows at the next sync (the Agent added the new port before the
	// program started; site_reach.go).
	if from.AppPort != to.AppPort || from.ProjectType != to.ProjectType {
		markReachChanged()
	}
	return nil
}

// applyHostingApp writes the Node site's application unit under D-031
// (second step): trigger "create" when the site becomes a Node site (an absent
// unit is written), "change" when a Node site's settings change (an absent
// unit the owner removed is not recreated). A unit the owner changed is kept
// and the answer is the typed refusal (siteFileHeldError): nothing was
// changed, so the caller does not compensate it.
func (p *Panel) applyHostingApp(ctx context.Context, state hostingRuntimeState, trigger string) error {
	if state.ProjectType != "node" ||
		!state.AppPort.Valid ||
		!state.StartCommand.Valid ||
		!state.RuntimeVersion.Valid {
		return errors.New("incomplete node runtime state")
	}
	request := hostingAppRequest(state)
	request.Trigger = trigger
	request.RecordedSHA256 = p.recordedSiteFileSHA256(ctx, state.SiteID, transport.SiteFileKindAppUnit)
	site := siteFileSite{SiteID: state.SiteID, DomainID: state.DomainID, Domain: state.DomainName, ProjectType: state.ProjectType}
	p.virusDoorBeforeStart(ctx, state.SiteID, transport.VirusDoorProgram{Domain: state.DomainName, DomainID: state.DomainID, Unit: nodesite.UnitName(state.SiteID)})
	_, err := p.applyAppUnit(ctx, site, request)
	return err
}

// hostingAppHeld says whether an application unit was not applied because of
// the file's state: nothing was changed.
func hostingAppHeld(err error) bool {
	var held *siteFileHeldError
	return errors.As(err, &held)
}

func (p *Panel) removeHostingApp(ctx context.Context, siteID int) error {
	var response transport.AppApplyResponse
	err := p.callAgentContext(
		ctx,
		"Agent.RemoveAppUnit",
		&transport.AppControlRequest{SiteID: siteID},
		&response,
	)
	if err != nil {
		return fmt.Errorf("remove application unit: %w", err)
	}
	if response.Error != "" {
		return fmt.Errorf("remove application unit rejected: %s", response.Error)
	}
	p.virusDoorAfterChange(ctx, siteID)
	return nil
}

func (p *Panel) reconcileHostingApp(
	ctx context.Context,
	state hostingRuntimeState,
) error {
	if state.ProjectType == "node" {
		return p.applyHostingApp(ctx, state, transport.SiteFileTriggerCreate)
	}
	return p.removeHostingApp(ctx, state.SiteID)
}

func (p *Panel) compensateHostingFailure(
	cause error,
	previous hostingRuntimeState,
	target hostingRuntimeState,
	databaseApplied bool,
) error {
	ctx, cancel := hostingCompensationContext()
	defer cancel()

	desired := previous
	var restoreErrors []error
	if databaseApplied {
		if err := p.compareAndSwapHostingState(ctx, target, previous); err != nil {
			restoreErrors = append(restoreErrors, fmt.Errorf("restore database: %w", err))
			current, loadErr := p.loadHostingRuntimeState(ctx, previous.DomainID)
			if loadErr != nil {
				restoreErrors = append(restoreErrors, fmt.Errorf("load current database state: %w", loadErr))
				return fmt.Errorf(
					"%w: activation: %v; compensation: %v",
					errHostingRestore,
					cause,
					errors.Join(restoreErrors...),
				)
			}
			desired = current
		}
	} else {
		// The runtime may have changed before the compare-and-swap failed.
		// Reconcile to the database state that actually won, never to the
		// stale snapshot this request originally loaded.
		current, loadErr := p.loadHostingRuntimeState(ctx, previous.DomainID)
		if loadErr != nil {
			return fmt.Errorf(
				"%w: activation: %v; load current database state: %v",
				errHostingRestore,
				cause,
				loadErr,
			)
		}
		desired = current
	}
	if err := p.reconcileHostingApp(ctx, desired); err != nil && !sameReachRefusal(cause, err) {
		restoreErrors = append(restoreErrors, fmt.Errorf("restore application unit: %w", err))
	}
	if err := p.applyVhostForDomain(ctx, desired.DomainID); err != nil {
		restoreErrors = append(restoreErrors, fmt.Errorf("restore vhost: %w", err))
	}
	if restoreErr := errors.Join(restoreErrors...); restoreErr != nil {
		return fmt.Errorf(
			"%w: activation: %v; compensation: %v",
			errHostingRestore,
			cause,
			restoreErr,
		)
	}
	return fmt.Errorf("%w: %w", errHostingActivation, cause)
}

// sameReachRefusal (R4a fix round 9, lab D2): the activation's unit was
// refused by the reach entry, and the restore's unit was refused for the same
// reason (the same port, the same holder). The Agent refuses such a unit
// before it writes anything (cmd/agent/app_rpc.go), so neither call changed
// the unit: the earlier one is still in place and the restore did not fail.
// Any other restore error stays an unfinished restore.
func sameReachRefusal(cause, restore error) bool {
	var first, again *appReachRefusedError
	if !errors.As(cause, &first) || !errors.As(restore, &again) {
		return false
	}
	return first.sandbox.Reason == again.sandbox.Reason && first.sandbox.Port == again.sandbox.Port &&
		first.sandbox.Holder == again.sandbox.Holder
}

// hostingReasonSwitch is the reason of a refusal of a switch to PHP: the
// screens' sentence for it says the site was not switched (the code's plain
// sentence is Add Domain's "nothing was created").
const hostingReasonSwitch = "hosting_switch"

func writeHostingPHPRefusal(w http.ResponseWriter, code, action, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusConflict)
	_ = json.NewEncoder(w).Encode(apiErrorBody{
		Error: message, Code: code, Reason: hostingReasonSwitch, Action: action,
		Vars: map[string]string{"name": "PHP"},
	})
}

// hostingCreatedPool is a PHP-FPM pool a hosting transition wrote where none
// was: the transition removes it again when it is undone.
type hostingCreatedPool struct {
	SiteID     int
	PHPVersion string
}

// hostingPHPVersion is the PHP version a site that becomes a PHP site runs:
// the one recorded for it when this server still runs it, otherwise the
// newest installed one (for a customer, the newest one offered). Never a
// version nobody observed on this server.
func (p *Panel) hostingPHPVersion(
	ctx context.Context,
	previous hostingRuntimeState,
	policy *offeredVersions,
) (string, error) {
	discovered, err := p.phpVersionsFromAgent(ctx)
	if err != nil {
		return "", err
	}
	installed := domainPHPAvailableVersions("", discovered)
	if len(installed) == 0 {
		return "", errHostingPHPMissing
	}
	// D-043 (release decision e): a version withdrawn for security is never
	// picked, for the administrator either.
	withdrawn, err := withdrawnVersions(ctx, p.db.GetDB())
	if err != nil {
		return "", err
	}
	usable := []string{}
	for _, version := range installed {
		if !versionWithdrawn(withdrawn, "php", version) {
			usable = append(usable, version)
		}
	}
	if len(usable) == 0 {
		return "", &hostingPHPWithdrawnError{versions: installed}
	}
	installed = usable
	if previous.PHPVersion.Valid && containsDomainPHPVersion(installed, previous.PHPVersion.String) {
		// A customer's recorded version was checked against the offer by
		// the handler; it is the site's own version and is kept.
		return previous.PHPVersion.String, nil
	}
	if policy != nil {
		version, offered := customerSitePHPVersion("", installed, *policy)
		if !offered {
			return "", errHostingPHPNotOffered
		}
		return version, nil
	}
	return installed[0], nil
}

// ensureHostingPHPPool writes the site's pool for version where none is
// (D-031 trigger "create") and says whether this call created it. A pool
// that is CelikPanel's unchanged text is kept current; a pool the owner
// changed is kept as it is (it is the owner's pool for this site, and the
// Configuration file page shows it); any other file at the pool's path, a
// write the system refused, or a pool PHP-FPM did not accept (the previous
// state is put back) is the typed refusal and nothing else is changed.
func (p *Panel) ensureHostingPHPPool(
	ctx context.Context,
	previous hostingRuntimeState,
	version string,
) (*hostingCreatedPool, error) {
	site := siteFileSite{
		SiteID: previous.SiteID, DomainID: previous.DomainID, Domain: previous.DomainName,
		ProjectType: "php", PHPVersion: version,
	}
	request := p.sitePoolRequest(ctx, site, transport.SitePoolOperationCreate)
	file, err := p.applySitePool(ctx, site, request)
	if err != nil {
		var held *siteFileHeldError
		if errors.As(err, &held) && held.File.Outcome == transport.SiteFileOutcomeKept &&
			held.File.State == transport.SiteFileOwnerEdited {
			log.Printf("hosting transition %s: the PHP-FPM pool %s is the owner's edited file; it is kept and used", previous.DomainName, held.File.Path)
			return nil, nil
		}
		return nil, err
	}
	if file != nil && file.State == transport.SiteFileAbsent && file.Outcome == transport.SiteFileOutcomeWritten {
		return &hostingCreatedPool{SiteID: previous.SiteID, PHPVersion: version}, nil
	}
	return nil, nil
}

// removeCreatedHostingPool removes the pool a transition wrote, after the
// transition was undone and nginx no longer points at it. A pool that cannot
// be removed is left in place and logged: no vhost uses it, and the next
// switch to PHP finds it as CelikPanel's own file.
func (p *Panel) removeCreatedHostingPool(created *hostingCreatedPool, cause error) {
	if created == nil {
		return
	}
	if errors.Is(cause, errHostingRestore) {
		// The previous vhost is not confirmed back: it may still send PHP to
		// the pool, so the pool stays.
		log.Printf("hosting transition site %d: PHP-FPM pool kept because the restoration is incomplete", created.SiteID)
		return
	}
	ctx, cancel := hostingCompensationContext()
	defer cancel()
	request := transport.DeletePHPPoolRequest{Version: created.PHPVersion, PoolName: fmt.Sprintf("site%d", created.SiteID)}
	if err := p.callAgentContext(ctx, "Agent.DeletePHPPool", request, &transport.Empty{}); err != nil {
		log.Printf("hosting transition site %d: remove the PHP-FPM pool written for the undone change: %v", created.SiteID, err)
	}
}
