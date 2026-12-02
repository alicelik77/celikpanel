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
// server, every pool write, the version switch and the site's deletion are
// refused with errCodeSitePHPOwnService before anything changes. On a server
// where no site is in that form nothing here changes what anyone sees.
//
// The way out (fix round, 2 Dec 2026): when neither the service's unit file
// nor its configuration is on the server any more (the owner removed the
// service, as the refusal's words for an administrator say how), the site is
// a site whose PHP place is gone. Its deletion then goes ahead as for any
// site, and a PHP version choice or the pool page's save gives it this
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
// changed. Reasons: "change" (a pool write), "delete" (the site's deletion),
// "gone" (the service is no longer on the server; the PHP version choice
// gives the site this release's pool).
const errCodeSitePHPOwnService = "SITE_PHP_OWN_SERVICE"

const (
	// What everyone reads: no unit, file or command (an administrator's
	// answer carries those, sitePHPOwnServiceAdminWords).
	sitePHPOwnServiceMessage = "This site's PHP runs in a PHP service of its own, which a newer CelikPanel release set up. " +
		"This release reads that service but does not change it, so nothing was changed and the site keeps serving. " +
		"The server administrator can make this change possible: by installing the newer CelikPanel release again, or by removing that service on the server."
	sitePHPOwnServiceDeleteMessage = "This site's PHP runs in a PHP service of its own, which a newer CelikPanel release set up and this release cannot remove, so the site was not deleted and nothing was changed. " +
		"The server administrator can make the deletion possible: by installing the newer CelikPanel release again, or by removing that service on the server."
	sitePHPServiceGoneMessage = "This site's own PHP service, which a newer CelikPanel release had set up, is no longer on the server, so the site's PHP does not run now. " +
		"Nothing was changed. Choose the site's PHP version again on its PHP settings page: CelikPanel then gives the site this release's PHP pool and the site serves PHP again."
	// An administrator's words: %[1]s the unit, %[2]s its unit file,
	// %[3]s its configuration, %[4]s the commands that stop and remove it.
	sitePHPOwnServiceChangeAdmin = "This site's PHP runs in a PHP service of its own, %[1]s, which a newer CelikPanel release set up. " +
		"This release reads that service but does not change it, so nothing was changed and the site keeps serving. " +
		"The newer CelikPanel release makes this change: install it again from the panel's update page, then make the change again. " +
		"If that release cannot be installed, stop and remove the service on the server with %[4]s (this removes %[2]s and %[3]s). " +
		"The site's PHP is then off until its PHP version is chosen again on its PHP settings page, which gives the site this release's PHP pool."
	sitePHPOwnServiceDeleteAdmin = "This site's PHP runs in a PHP service of its own, %[1]s, which a newer CelikPanel release set up and this release cannot remove, so the site was not deleted and nothing was changed. " +
		"The newer CelikPanel release deletes such a site: install it again from the panel's update page, then delete the site. " +
		"If that release cannot be installed, stop and remove the service on the server with %[4]s (this removes %[2]s and %[3]s); then delete the site again here."
)

// sitePHPOwnServiceAdminWords are an administrator's words for the site
// whose own PHP configuration is `configPath`: the unit by its real name, its
// two files and the commands that stop and remove it (the values of the
// screens' sentences, and the server's own sentence from `format`). ok is
// false for a path that is not a per-site configuration.
func sitePHPOwnServiceAdminWords(configPath, format string) (map[string]string, string, bool) {
	id, ok := services.PerSitePHPConfigSiteID(configPath)
	if !ok {
		return nil, "", false
	}
	unitFile := services.PerSitePHPUnitFileDir + "/" + services.PerSitePHPUnit(id)
	unit := strings.TrimSuffix(services.PerSitePHPUnit(id), ".service")
	config := services.PerSitePHPConfigPath(id)
	command := "sudo systemctl disable --now " + unit + " && sudo rm -f " + unitFile + " " + config + " && sudo systemctl daemon-reload"
	vars := map[string]string{"unit": unit, "unit_file": unitFile, "config_file": config, "command": command}
	return vars, fmt.Sprintf(format, unit, unitFile, config, command), true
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
	reason, detail := transport.SiteFileReasonPerSitePHP, "the site's PHP runs in "+place.Unit+", which this release does not change"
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

// refuseDeleteOfSiteWithOwnPHP answers the deletion of a site whose record
// names its own PHP service before anything is changed (this release cannot
// remove that service, and deleting the site's account under a running
// service would leave the deletion half done). When neither of the
// service's files is on the server any more, the deletion goes ahead as for
// any site.
func (p *Panel) refuseDeleteOfSiteWithOwnPHP(w http.ResponseWriter, r *http.Request, domainID, siteID int) bool {
	ctx := r.Context()
	place, err := p.sitePHPPlace(ctx, siteID)
	if err != nil {
		writeServerError(w, err)
		return true
	}
	if !place.PerSite() {
		return false
	}
	if site, err := p.loadSiteFileSite(ctx, domainID); err == nil && p.sitePHPServiceGone(ctx, site, place) {
		log.Printf("site %s: its own PHP service %s is no longer on the server, so it is deleted as any site", site.Domain, place.Unit)
		return false
	}
	body := apiErrorBody{Error: sitePHPOwnServiceDeleteMessage, Code: errCodeSitePHPOwnService, Reason: "delete"}
	if callerIsAdministrator(r) {
		if vars, message, ok := sitePHPOwnServiceAdminWords(place.ConfigPath, sitePHPOwnServiceDeleteAdmin); ok {
			body.Error, body.Vars = message, vars
		}
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusConflict)
	_ = json.NewEncoder(w).Encode(body)
	return true
}

// choosePHPOfSiteWithOwnService is the PHP version choice (the PHP settings
// page) for a site whose record names its own PHP service: refused while
// that service is on the server (or whether it is cannot be read); once it
// is gone, the chosen version — the same one or another — gives the site this
// release's own PHP place. It reports whether the change was made (false:
// the answer is written).
func (p *Panel) choosePHPOfSiteWithOwnService(w http.ResponseWriter, r *http.Request, domainID int, domainName string, place services.SitePHPPlace, from, to string) bool {
	ctx := r.Context()
	site, err := p.loadSiteFileSite(ctx, domainID)
	if err != nil {
		writeServerError(w, err)
		return false
	}
	site.PHPVersion = from
	reportOperationStep(ctx, "pool")
	if !p.sitePHPServiceGone(ctx, site, place) {
		writeServerErrorFor(w, r, sitePHPOwnServiceHeld(site.Domain, place, false))
		return false
	}
	if p.refuseWhileWebServerStopped(w, r, domainName, to) {
		return false
	}
	if err := p.giveSiteSharedPHPPlace(ctx, site, place, to); err != nil {
		writeServerErrorFor(w, r, err)
		return false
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
	return true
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
