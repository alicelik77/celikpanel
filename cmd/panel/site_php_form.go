package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"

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
// shared form's pool over such a site either: every pool write, the version
// switch and the site's deletion are refused with errCodeSitePHPOwnService
// before anything changes. On a server where no site is in that form nothing
// here changes what anyone sees.
//
// Sitenin PHP'si kendi hizmetinde çalışıyorsa bu sürüm onu yalnız okur; ne
// yeni biçimi ne de ortak havuzu onun üzerine yazar.

// errCodeSitePHPOwnService: the site's PHP runs in a PHP service of its own,
// which a later release set up and this release does not change; nothing was
// changed. Reason "delete": the site's deletion was refused.
const errCodeSitePHPOwnService = "SITE_PHP_OWN_SERVICE"

const (
	sitePHPOwnServiceMessage = "This site's PHP runs in a PHP service of its own (celikphp-<site number>), which a newer CelikPanel release set up. " +
		"This release reads that service but does not change it, so nothing was changed and the site keeps serving. " +
		"The server administrator installs the newer CelikPanel release again from the panel's update page; then make this change again."
	sitePHPOwnServiceDeleteMessage = "This site's PHP runs in a PHP service of its own (celikphp-<site number>), which a newer CelikPanel release set up and this release cannot remove, so the site was not deleted and nothing was changed. " +
		"The server administrator installs the newer CelikPanel release again from the panel's update page; then delete the site again."
)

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

// sitePHPOwnServiceHeld is the refusal of a pool write for a site whose PHP
// runs in its own service: the typed held error every caller of
// applySitePool already reports (errCodeSitePHPOwnService), nothing sent to
// the Agent and nothing recorded.
func sitePHPOwnServiceHeld(domain string, place services.SitePHPPlace) *siteFileHeldError {
	return &siteFileHeldError{Domain: domain, File: transport.SiteFileResult{
		Kind: transport.SiteFileKindPHPPool, Path: place.ConfigPath, State: transport.SiteFileStateUnknown,
		Outcome: transport.SiteFileOutcomeRefused, Reason: transport.SiteFileReasonPerSitePHP,
		Detail: "the site's PHP runs in " + place.Unit + ", which this release does not change",
	}}
}

// sitePHPOwnServiceHeldError says whether err is that refusal.
func sitePHPOwnServiceHeldError(err error) bool {
	var held *siteFileHeldError
	return errors.As(err, &held) && held.File.Reason == transport.SiteFileReasonPerSitePHP
}

// refuseDeleteOfSiteWithOwnPHP answers the deletion of a site whose PHP runs
// in its own service before anything is changed (this release cannot remove
// that service, and deleting the site's account under a running service
// would leave the deletion half done).
func (p *Panel) refuseDeleteOfSiteWithOwnPHP(w http.ResponseWriter, ctx context.Context, siteID int) bool {
	place, err := p.sitePHPPlace(ctx, siteID)
	if err != nil {
		writeServerError(w, err)
		return true
	}
	if !place.PerSite() {
		return false
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusConflict)
	_ = json.NewEncoder(w).Encode(apiErrorBody{Error: sitePHPOwnServiceDeleteMessage, Code: errCodeSitePHPOwnService, Reason: "delete"})
	return true
}
