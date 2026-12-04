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

	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/transport"
)

// A site whose PHP runs in a PHP service of its own (R3-0, 1 Dec 2026).
//
// A later release moves each PHP site's PHP out of the distribution's shared
// PHP-FPM service into a service of the site's own (celikphp-<id>.service,
// /etc/celikpanel-php/<id>.conf, /run/celikphp/<id>/php.sock). This release
// only reads that form: a server taken back to it keeps serving such sites,
// their vhost renders name their own socket, and their PHP screens show the
// site's own configuration. It never writes the form, and it never writes the
// shared form's pool over such a site either: while that service is on the
// server, every pool write and the version switch are refused with
// errCodeSitePHPOwnService before anything changes. On a server where no
// site is in that form nothing here changes what anyone sees. (R3a, 2 Dec
// 2026: such a site is created by this release, and its deletion goes ahead
// as for any site: the Agent removes the service first. R3a part 4: every
// pool write and the version choice of such a site go to its own service;
// the refusal is left for a request whose form is not the record's, and for
// a service that is gone, whose way on is its version applied again.)
//
// The way out (fix round, 2 Dec 2026): when neither the service's unit file
// nor its configuration is on the server any more (the owner removed the
// service, as the refusal's words for an administrator say how), the site is
// a site whose PHP place is gone. A PHP version choice or the pool page's save gives it this
// release's own pool and record (giveSiteSharedPHPPlace: the pool "create"
// a site that becomes a PHP site sends, the record, the vhost). Every other
// pool write is refused with words that name that way.
//
// Sitenin PHP'si kendi hizmetinde çalışıyorsa bu sürüm onu yalnız okur; ne
// yeni biçimi ne de ortak havuzu onun üzerine yazar. Hizmet sunucudan
// kaldırılmışsa site silinebilir, PHP sürümü yeniden seçilince bu sürümün
// havuzunu alır.

// errCodeSitePHPOwnService: the site's PHP runs in a PHP service of its own,
// which a later release set up and this release does not change; nothing was
// changed. Reasons: "change" (a pool write), "gone" (the service is no longer on the server; the PHP version choice
// gives the site this release's pool).
const errCodeSitePHPOwnService = "SITE_PHP_OWN_SERVICE"

// sitePHPServiceSocketUnsafeReason is the Agent's reason when the root step of
// a site's own PHP service refused to publish its socket (cmd/agent's
// PerSitePHPSocketUnsafe).
const sitePHPServiceSocketUnsafeReason = "php_service_socket_unsafe"

const (
	// What everyone reads: no unit, file or command (an administrator's
	// answer carries those, sitePHPOwnServiceAdminWords).
	// R3a part 4: every change of such a site goes to its own service; this
	// refusal is left for a request whose form is not the record's (the
	// site's PHP moved while the change was made).
	sitePHPOwnServiceMessage = "This site's PHP moved between the server's shared PHP service and a PHP service of its own while this change was being made, so nothing was changed and the site keeps serving. " +
		"Open the page again and make the change again."
	sitePHPServiceGoneMessage = "This site's own PHP service is no longer (all) on the server, so the site's PHP may not run now. " +
		"Nothing was changed. Apply the site's PHP version again on its PHP settings page: CelikPanel sets that service up again and the site serves PHP again."
	// R3a fix round (A-S2): the server could not prove that the site's
	// system account is this site's (the screens' words:
	// err.SITE_PHP_OWN_SERVICE.identity).
	sitePHPOwnServiceIdentityMessage = "CelikPanel could not confirm on the server that the system account of this site's PHP belongs to this site, so nothing was changed and the site keeps running as it did. " +
		"The server administrator checks that account on the server (the details name it and where it should live); then make the change again."
	// R3a third fix round (M6): the root step of the site's own PHP service
	// refused to publish its socket (the screens' words:
	// err.SITE_PHP_OWN_SERVICE.socket_refused). The Agent's line, with the
	// step's reason, is the administrator's.
	sitePHPOwnServiceSocketRefusedMessage = "This site's PHP was not started: in the place where the site's PHP takes requests the server found something CelikPanel did not put there, and refused to connect the web server to it. " +
		"Pressing Apply again does not help until the server administrator has dealt with it on the server (the details say what was found); then apply the site's PHP version again."
	// R3a sixth fix round (minor 2): the chosen version's shared PHP service
	// is turned off (masked) on the server and no security emergency of this
	// Panel holds it (the screens' words: err.SITE_PHP_OWN_SERVICE.version_off).
	// The Agent's line is the administrator's.
	sitePHPOwnServiceVersionOffMessage = "The chosen PHP version is turned off on this server, so nothing was changed and the site keeps its PHP version. " +
		"Choose another version, or ask the server administrator to turn it on again (the details say what the server reports)."
	// An administrator's words: %[1]s the unit, %[2]s the command that shows
	// it, %[3]s the command that shows its log.
	sitePHPOwnServiceChangeAdmin = "This site's PHP moved between the server's shared PHP service and its own PHP service, %[1]s, while this change was being made, so nothing was changed and the site keeps serving. " +
		"Open the page again and make the change again. On the server, %[2]s shows that service and %[3]s its log."
)

// sitePHPOwnServiceAdminWords are an administrator's words for the site
// whose own PHP configuration is `configPath`: the unit by its real name and
// the commands that show it and its log (the values of the screens'
// sentences, and the server's own sentence from `format`). ok is false for a
// path that is not a per-site configuration.
func sitePHPOwnServiceAdminWords(configPath, format string) (map[string]string, string, bool) {
	id, ok := services.PerSitePHPConfigSiteID(configPath)
	if !ok {
		return nil, "", false
	}
	unit := strings.TrimSuffix(services.PerSitePHPUnit(id), ".service")
	status := "systemctl status " + unit
	journal := "journalctl -u " + unit
	vars := map[string]string{"unit": unit, "status": status, "journal": journal}
	return vars, fmt.Sprintf(format, unit, status, journal), true
}

// sitePHPPlace reads where site `siteID`'s PHP runs from its record (the one
// source: services.SitePHPPlaceOf). A site without a row has no record that
// names another form: the shared form.
func (p *Panel) sitePHPPlace(ctx context.Context, siteID int) (services.SitePHPPlace, error) {
	var version, socket sql.NullString
	err := p.db.GetDB().QueryRowContext(ctx, `SELECT php_version, php_fpm_socket FROM sites WHERE id = ?`, siteID).Scan(&version, &socket)
	if errors.Is(err, sql.ErrNoRows) {
		return services.SitePHPPlaceOf(siteID, "", "")
	}
	if err != nil {
		return services.SitePHPPlace{}, err
	}
	return services.SitePHPPlaceOf(siteID, version.String, socket.String)
}

// sitePHPWireForm is the wire form of the site's PHP for the Agent's reads
// (transport.SitePHPForm*): "" for the shared form, as every earlier request.
func sitePHPWireForm(place services.SitePHPPlace) string {
	if place.PerSite() {
		return transport.SitePHPFormPerSite
	}
	return ""
}

// sitePHPServiceFiles asks the Agent (a read, Agent.InspectSitePool) whether
// the site's own PHP service's unit file and configuration are still on the
// server. An answer that does not name exactly this site's service is an
// error, and an error is never read as "gone".
func (p *Panel) sitePHPServiceFiles(ctx context.Context, site siteFileSite, place services.SitePHPPlace) (transport.SitePHPServiceFiles, error) {
	request := p.sitePoolRequest(ctx, site, transport.SitePoolOperationInspect)
	request.PHPForm = sitePHPWireForm(place)
	var response transport.InspectSiteFileResponse
	if err := p.callAgentContext(ctx, "Agent.InspectSitePool", &request, &response); err != nil {
		return transport.SitePHPServiceFiles{}, err
	}
	if response.Error != "" {
		return transport.SitePHPServiceFiles{}, errors.New(response.Error)
	}
	if response.PHPService == nil || response.PHPService.SiteID != place.SiteID || response.PHPService.Unit != place.Unit {
		return transport.SitePHPServiceFiles{}, errors.New("the Agent did not say whether the site's own PHP service is on the server")
	}
	return *response.PHPService, nil
}

// sitePHPServiceGone says whether a site whose record names its own PHP
// service has neither of that service's files on the server any more; any
// failure to read it is "not gone".
func (p *Panel) sitePHPServiceGone(ctx context.Context, site siteFileSite, place services.SitePHPPlace) bool {
	files, err := p.sitePHPServiceFiles(ctx, site, place)
	if err != nil {
		log.Printf("site %s: whether its own PHP service is on the server could not be read: %v", site.Domain, err)
		return false
	}
	return files.Gone()
}

// phpPoolConfigRequest is the pool page's read of the site's pool: the
// shared form's pool file, or the pool section of the site's own PHP
// service. A record that cannot be read is an error (the page then says the
// pool could not be read, as for any failed read).
func (p *Panel) phpPoolConfigRequest(ctx context.Context, siteID int, version string) (transport.GetPHPPoolConfigRequest, error) {
	place, err := p.sitePHPPlace(ctx, siteID)
	if err != nil {
		return transport.GetPHPPoolConfigRequest{}, err
	}
	return poolConfigRequestFor(place, version), nil
}

// poolConfigRequestFor is the pool page's read of a site at `place`.
func poolConfigRequestFor(place services.SitePHPPlace, version string) transport.GetPHPPoolConfigRequest {
	request := transport.GetPHPPoolConfigRequest{Version: version, PoolName: place.PoolName}
	if place.PerSite() {
		request.SiteID, request.PHPForm = place.SiteID, transport.SitePHPFormPerSite
	}
	return request
}

// sitePHPSettingsSite names one site for Agent.SitePHPSettingsV1, with the
// form its record names (the PHP settings screen and a plan's preview read
// the site's own PHP service's configuration for a site in that form).
func (p *Panel) sitePHPSettingsSite(ctx context.Context, site siteFileSite) (transport.SitePHPSettingsSite, error) {
	place, err := p.sitePHPPlace(ctx, site.SiteID)
	if err != nil {
		return transport.SitePHPSettingsSite{}, err
	}
	return transport.SitePHPSettingsSite{SiteID: site.SiteID, Domain: site.Domain,
		Username: services.SiteUsername(site.Domain), PHPVersion: site.PHPVersion, PHPForm: sitePHPWireForm(place)}, nil
}

// sitePHPOwnServiceHeld is the refusal of a pool write for a site whose
// record names its own PHP service: the typed held error every caller of
// applySitePool already reports (errCodeSitePHPOwnService), nothing sent to
// the Agent and nothing recorded. gone: neither of the service's files is on
// the server any more.
func sitePHPOwnServiceHeld(domain string, place services.SitePHPPlace, gone bool) *siteFileHeldError {
	reason, detail := transport.SiteFileReasonPerSitePHP, "the site's PHP form changed while the change was made (its record names "+place.Unit+")"
	if gone {
		reason, detail = transport.SiteFileReasonPerSitePHPGone, "the site's own PHP service "+place.Unit+" is no longer on the server"
	}
	return &siteFileHeldError{Domain: domain, File: transport.SiteFileResult{
		Kind: transport.SiteFileKindPHPPool, Path: place.ConfigPath, State: transport.SiteFileStateUnknown,
		Outcome: transport.SiteFileOutcomeRefused, Reason: reason, Detail: detail,
	}}
}

// sitePHPOwnServiceHeldError says whether err is that refusal (either
// reason).
func sitePHPOwnServiceHeldError(err error) bool {
	var held *siteFileHeldError
	return errors.As(err, &held) && sitePHPOwnServiceReason(held.File.Reason)
}

func sitePHPOwnServiceReason(reason string) bool {
	return reason == transport.SiteFileReasonPerSitePHP || reason == transport.SiteFileReasonPerSitePHPGone
}

// classifySitePHPOwnService is the typed refusal of that held error: reason
// "change" while the service is there (an administrator's answer names the
// unit, its files and the commands that remove it), "gone" once it is not.
func classifySitePHPOwnService(file transport.SiteFileResult) agentRPCPlatformErrorClassification {
	classification := agentRPCPlatformErrorClassification{
		Status: http.StatusConflict, Code: errCodeSitePHPOwnService, Message: sitePHPOwnServiceMessage, Reason: "change",
	}
	if file.Reason == transport.SiteFileReasonPerSitePHPGone {
		classification.Reason, classification.Message = "gone", sitePHPServiceGoneMessage
		return classification
	}
	if vars, message, ok := sitePHPOwnServiceAdminWords(file.Path, sitePHPOwnServiceChangeAdmin); ok {
		classification.AdminVars, classification.AdminMessage = vars, message
	}
	return classification
}

// errCodeDomainDeleteStepRunning refuses a domain's deletion while an
// application of the site is being set up or removed (R3a fix round, L-S3
// and A-M6; domain_handlers.go).
const errCodeDomainDeleteStepRunning = "DOMAIN_DELETE_STEP_RUNNING"

// sitePHPUnderEmergencyMessage is the refusal of the same version applied
// again while the security emergency keeps the site's PHP stopped (R3a fix
// round, L-M4): the reason, who acts (the customer), the next action and how
// the site resumes (it starts again on the other version: R3a fourth fix
// round, SF-2, that one press of Apply enables and starts it there as it ran
// before the lock; switchSiteOwnPHPService).
const sitePHPUnderEmergencyMessage = "This site's PHP was stopped because its PHP version has a security problem, so it is not started again on that version. Choose another PHP version for the site, then press Apply; the site starts again there."

// writeSitePHPUnderEmergency answers that refusal: 409,
// SECURITY_EMERGENCY_MAINTENANCE with reason "own_php".
func writeSitePHPUnderEmergency(w http.ResponseWriter, version string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusConflict)
	_ = json.NewEncoder(w).Encode(apiErrorBody{Error: sitePHPUnderEmergencyMessage, Code: errCodeEmergencyMaintenance, Reason: "own_php",
		Vars: map[string]string{"version": version}})
}

// A site's deletion is no longer refused for its own PHP service (R3a, 2 Dec
// 2026): the Agent's DeleteSite stops, disables and removes that service
// before the site's limits, account and home go, and reports the deletion
// incomplete (to be repeated) while it could not (cmd/agent/site_rpc.go).

// choosePHPOfSiteWithOwnService is the PHP version choice (the PHP settings
// page) for a site whose record names its own PHP service: refused while
// that service is on the server (or whether it is cannot be read); once it
// is gone, the chosen version — the same one or another — gives the site this
// release's own PHP place. It reports whether the change was made (false:
// the answer is written) and, R3a fix round, what the answer adds
// (sitePHPOwnNote*: an owner's file kept, its limits not confirmed, the
// service left stopped) and, fifth fix round (SF-b), what failed where the
// limits were not confirmed (sitePHPOwnWhy).
func (p *Panel) choosePHPOfSiteWithOwnService(w http.ResponseWriter, r *http.Request, domainID int, domainName string, place services.SitePHPPlace, from, to string) (made bool, note, why string) {
	ctx := r.Context()
	site, err := p.loadSiteFileSite(ctx, domainID)
	if err != nil {
		writeServerError(w, err)
		return false, "", ""
	}
	site.PHPVersion = from
	// R3a fix round (L-M4): while the security emergency keeps this site's
	// PHP stopped and disabled, Apply of the same version would start it:
	// refused with the emergency's own words (another version is the
	// emergency's way on).
	if from == to {
		under, err := sitePHPUnderEmergencyLock(ctx, p.db.GetDB(), domainID)
		if err != nil {
			writeServerError(w, err)
			return false, "", ""
		}
		if under {
			writeSitePHPUnderEmergency(w, to)
			return false, "", ""
		}
	}
	reportOperationStep(ctx, "pool")
	// R3a part 4: the site's own service moves to the chosen version (the
	// same version, or a service that is gone: it is written again where a
	// part of it is missing, all of it when it is gone). Only a host that
	// cannot hold such a service at all answers "gone" to that; the site
	// then gets this release's shared PHP place below, as R3-0's way out.
	made, hostCannot, note, why := p.switchSiteOwnPHPService(w, r, site, place, from, to)
	if !hostCannot {
		return made, note, why
	}
	log.Printf("site %s: its own PHP service is gone and this server cannot hold one; it gets the shared PHP-FPM pool at PHP %s", domainName, to)
	if p.refuseWhileWebServerStopped(w, r, domainName, to) {
		return false, "", ""
	}
	if err := p.giveSiteSharedPHPPlace(ctx, site, place, to); err != nil {
		writeServerErrorFor(w, r, err)
		return false, "", ""
	}
	reportOperationStep(ctx, "save")
	reportOperationStep(ctx, "web_server")
	// The audit's own action for a site's PHP version (its words exist);
	// the details say that the site's own service was gone. Another version
	// is recorded by the handler, as for any site.
	if from == to {
		p.auditDetailed(r, "site.php_version:"+domainName+":"+from+"->"+to, "domain", domainID, map[string]any{
			"site": domainName, "component": "php-fpm", "from": from, "to": to, "own_service_gone": place.Unit,
		})
	}
	return true, "", ""
}

// switchSiteOwnPHPService is the PHP version choice of a site whose own PHP
// service is on the server (R3a part 4): the Agent moves that service to the
// chosen version (its unit names the new program; one graceful restart; put
// back on any failure) or, for the version it already has, writes again
// what is missing of it and proves it answers. Then the record takes the
// version, only while it still names the site's own socket; a record that
// cannot take it moves the service back. The vhost is unchanged: the
// socket does not depend on the version. It reports whether the change was
// made (false: the answer is written, unless hostCannot: the service is gone
// and this server cannot hold one, nothing was written or answered).
func (p *Panel) switchSiteOwnPHPService(w http.ResponseWriter, r *http.Request, site siteFileSite, place services.SitePHPPlace, from, to string) (made, hostCannot bool, note, why string) {
	ctx := r.Context()
	request := p.sitePoolRequest(ctx, site, transport.SitePoolOperationSwitch)
	request.NewPHPVersion = to
	// R3a fourth fix round (SF-2): a site whose PHP version the security
	// emergency's lock holds, moved by its own press to a version no lock
	// holds, runs on the new version in the same press exactly as the
	// emergency's own move would run it: enabled again where the lock
	// disabled it, started where it ran before the lock. A service stopped
	// for any other reason (before the lock) stays stopped.
	locked, resumed, err := p.sitePHPLockedOwnService(ctx, site.SiteID, from, to)
	if err != nil {
		writeServerErrorFor(w, r, err)
		return false, false, "", ""
	}
	if resumed {
		emergencyOwnServiceResume(&request, locked)
	}
	file, err := p.applySitePool(ctx, site, request)
	if err != nil {
		var held *siteFileHeldError
		if errors.As(err, &held) && held.File.Reason == transport.SiteFileReasonPerSitePHPGone && p.sitePHPServiceGone(ctx, site, place) {
			return false, true, "", ""
		}
		if errors.As(err, &held) && held.File.Reason == transport.SiteFileReasonPerSitePHPVersionLocked {
			// R3a fifth fix round (minor 3): the chosen version's shared
			// service is masked on the server; nothing changed, the site stays
			// on its version. Sixth fix round (minor 2): answered as a version
			// withdrawn for security only while this Panel holds a lock of it
			// (taken after the Panel's own check above); otherwise the ordinary
			// refusal below (classifyOtherSiteFileHeld: reason version_off),
			// with the Agent's line for an administrator.
			lockHeld, lockErr := p.phpVersionLockHeld(ctx, to)
			if lockErr != nil {
				writeServerErrorFor(w, r, lockErr)
				return false, false, "", ""
			}
			if lockHeld {
				writeVersionWithdrawn(w, "php", to)
				return false, false, "", ""
			}
		}
		writeServerErrorFor(w, r, err)
		return false, false, "", ""
	}
	note = sitePHPOwnNote(file, from, to)
	why = sitePHPOwnWhy(r, file, note)
	reportOperationStep(ctx, "save")
	result, err := p.db.GetDB().ExecContext(ctx, `UPDATE sites SET php_version = ?, updated_at = datetime('now') WHERE id = ? AND php_fpm_socket = ?`, to, site.SiteID, place.Socket)
	if err == nil {
		if rows, rowsErr := result.RowsAffected(); rowsErr != nil || rows != 1 {
			err = errors.New("the site's record changed while its PHP version was being changed")
		}
	}
	if err != nil {
		// SF-2: a service this press enabled or started on the new version
		// is never moved back onto the version the lock holds (it would run,
		// or start at boot, there); it stays on the new version, the error
		// says what failed and the version chosen again records it.
		if from != to && !(resumed && (request.OwnServiceStart || request.OwnServiceEnable)) {
			back := p.sitePoolRequest(ctx, site, transport.SitePoolOperationSwitch)
			back.PHPVersion, back.NewPHPVersion = to, from
			if _, backErr := p.applySitePool(ctx, site, back); backErr != nil {
				err = errors.Join(err, fmt.Errorf("move the site's PHP service back to PHP %s: %w", from, backErr))
			}
		}
		writeServerErrorFor(w, r, err)
		return false, false, "", ""
	}
	reportOperationStep(ctx, "web_server")
	if from != to {
		// D-043: a site that leaves a version under a security emergency
		// leaves its maintenance list (as the shared form's switch).
		p.noteEmergencySiteMoved(ctx, site.DomainID)
	} else {
		p.auditDetailed(r, "site.php_version:"+site.Domain+":"+from+"->"+to, "domain", site.DomainID, map[string]any{
			"site": site.Domain, "component": "php-fpm", "from": from, "to": to, "own_service": place.Unit,
		})
	}
	return true, false, note, why
}

// The success answer's own_service (R3a fix round, L-S2 and L-M6): what the
// customer is told beside "changed". Additive: an older screen ignores it.
const (
	// sitePHPOwnNoteKept: the same version applied again kept a file the
	// owner had changed (its pending copy beside it) and the service answers.
	sitePHPOwnNoteKept = "kept"
	// sitePHPOwnNoteLimitsUnconfirmed: as kept, but the site's limits could
	// not be confirmed on its running service.
	sitePHPOwnNoteLimitsUnconfirmed = "limits_unconfirmed"
	// sitePHPOwnNoteStopped: the service was stopped before another version
	// was chosen and stays stopped on that version.
	sitePHPOwnNoteStopped = "stopped"
	// sitePHPOwnNoteRestarted (R3a third fix round, S3): the service ran, but
	// the web server could not reach it; Apply restarted it once and it
	// answers.
	sitePHPOwnNoteRestarted = "restarted"
	// sitePHPOwnNoteDropIn (R3a third fix round, S4): as limits_unconfirmed,
	// with settings the owner added beside the service on the server.
	sitePHPOwnNoteDropIn = "drop_in"
)

// sitePHPOwnWhy is the success answer's own_service_why (R3a fifth fix round,
// SF-b; additive): with limits_unconfirmed or drop_in, what the sandbox proof
// could not confirm, as the Agent bounded it. Only an administrator is told
// (it can name the server's units and files, which a customer never reads);
// "" otherwise.
func sitePHPOwnWhy(r *http.Request, file *transport.SiteFileResult, note string) string {
	if file == nil || !callerIsAdministrator(r) || (note != sitePHPOwnNoteLimitsUnconfirmed && note != sitePHPOwnNoteDropIn) {
		return ""
	}
	// The words put their own full stop after it.
	return strings.TrimRight(boundedAgentDiagnostic(file.LimitsWhy), ". ")
}

// sitePHPOwnNote reads the Agent's answer for the success answer's
// own_service: "" when there is nothing to add.
func sitePHPOwnNote(file *transport.SiteFileResult, from, to string) string {
	if file == nil {
		return ""
	}
	switch file.Reason {
	case transport.SiteFileReasonPerSitePHPLimitsUnconfirmed:
		return sitePHPOwnNoteLimitsUnconfirmed
	case transport.SiteFileReasonPerSitePHPKept:
		return sitePHPOwnNoteKept
	case transport.SiteFileReasonPerSitePHPRestarted:
		return sitePHPOwnNoteRestarted
	case transport.SiteFileReasonPerSitePHPDropIn:
		// R3a fourth fix round (minor 5): another version that runs with the
		// owner's drop-ins answers as a plain change (its words are those of
		// the same version applied again); the Problems now line names them.
		if from == to {
			return sitePHPOwnNoteDropIn
		}
	}
	if from != to && file.ServiceActive == transport.SiteFileServiceActiveFalse {
		return sitePHPOwnNoteStopped
	}
	return ""
}

// restoreGoneSitePHPPlace gives a site whose own PHP service is gone its PHP
// again at `version` before the pool page's save writes into it (R3a part
// 4): the service set up again (the version choice's same-version switch);
// only a host that cannot hold such a service at all gives the site this
// release's shared PHP place instead (giveSiteSharedPHPPlace, R3-0's way).
// It reports whether the site is now in the shared form.
func (p *Panel) restoreGoneSitePHPPlace(ctx context.Context, site siteFileSite, place services.SitePHPPlace, version string) (bool, error) {
	request := p.sitePoolRequest(ctx, site, transport.SitePoolOperationSwitch)
	request.PHPVersion, request.NewPHPVersion = version, version
	_, err := p.applySitePool(ctx, site, request)
	var held *siteFileHeldError
	if err == nil || !errors.As(err, &held) || held.File.Reason != transport.SiteFileReasonPerSitePHPGone || !p.sitePHPServiceGone(ctx, site, place) {
		return false, err
	}
	log.Printf("site %s: its own PHP service is gone and this server cannot hold one; it gets the shared PHP-FPM pool at PHP %s", site.Domain, version)
	return true, p.giveSiteSharedPHPPlace(ctx, site, place, version)
}

// giveSiteSharedPHPPlace gives a site whose own PHP service is gone this
// release's own PHP place at `version`, exactly as a site that becomes a PHP
// site gets it (ensureHostingPHPPool): the pool written where none is (D-031
// trigger "create", in the shared form), then the record (the version and
// the shared form's socket, only while the record still names `place`'s
// socket), then the vhost. A vhost that does not take it puts the record
// back and removes the pool written here, so the site is as it was. It
// writes nothing of the per-site form.
func (p *Panel) giveSiteSharedPHPPlace(ctx context.Context, site siteFileSite, place services.SitePHPPlace, version string) error {
	previousVersion := site.PHPVersion
	site.PHPVersion = version
	request := p.sitePoolRequest(ctx, site, transport.SitePoolOperationCreate)
	request.PHPForm = ""
	file, err := p.sendSitePool(ctx, site, request)
	if err != nil {
		return err
	}
	created := file != nil && file.State == transport.SiteFileAbsent && file.Outcome == transport.SiteFileOutcomeWritten
	undoPool := func(cause error) {
		if created {
			p.removeCreatedHostingPool(&hostingCreatedPool{SiteID: site.SiteID, PHPVersion: version}, cause)
		}
	}
	result, err := p.db.GetDB().ExecContext(ctx, `UPDATE sites SET php_version = ?, php_fpm_socket = ?, updated_at = datetime('now') WHERE id = ? AND php_fpm_socket = ?`,
		version, services.PHPFPMSocketPath(version, place.PoolName), site.SiteID, place.Socket)
	if err == nil {
		if rows, rowsErr := result.RowsAffected(); rowsErr != nil || rows != 1 {
			err = errors.New("the site's record changed while its PHP was being set up; nothing was changed")
		}
	}
	if err != nil {
		undoPool(err)
		return err
	}
	if err := p.applySiteVhost(ctx, site.DomainID); err != nil {
		if _, backErr := p.db.GetDB().ExecContext(ctx, `UPDATE sites SET php_version = ?, php_fpm_socket = ?, updated_at = datetime('now') WHERE id = ?`,
			previousVersion, place.Socket, site.SiteID); backErr != nil {
			log.Printf("site %s: put the record back after the vhost was refused: %v", site.Domain, backErr)
			return errors.Join(err, backErr)
		}
		undoPool(err)
		return err
	}
	log.Printf("site %s: its own PHP service %s is no longer on the server; it now has this release's PHP %s pool", site.Domain, place.Unit, version)
	return nil
}
