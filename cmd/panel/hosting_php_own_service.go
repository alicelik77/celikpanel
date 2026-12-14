package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"

	"github.com/alicelik/celikpanel/internal/hostingpath"
	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/transport"
)

// A site's type changed to PHP or away from it (R3a, B, 2 Dec 2026).
//
// To PHP: a site whose record names no shared pool (it was never a PHP site,
// as Add Domain's static site, or its own PHP service was removed when it
// stopped being one) gets its own PHP service, as a new PHP site does, through
// the same writer: the Agent's version choice of such a site, which writes all
// of the service when none of it is there, starts it and proves that it
// answers, and takes back what it wrote when it fails. On a server that cannot
// hold a site's own PHP service the Agent says so before writing anything and
// the site gets the shared form's pool, as before (and as a new site there
// does). A site whose record still names its shared pool (it was a PHP site
// before this release and was changed to another type) keeps that pool: an
// existing site is never moved into the new form here; that is the later move
// of existing sites.
//
// Away from PHP: once nginx no longer sends PHP to it, the site's own PHP
// service is removed as a site's deletion removes it, and the record no
// longer names its socket (a later switch to PHP writes it again). When it
// cannot be removed, the change is undone: the record and the vhost are put
// back and the service is written and started again, so the site keeps
// serving PHP as before, and the answer says that nothing was changed.
//
// Türü PHP'ye dönen site, yeni PHP sitesi gibi kendi PHP hizmetini aynı
// yazıcıyla alır; PHP'den çıkan sitenin hizmeti silmedeki gibi kaldırılır.

// hostingTakesOwnPHPService says whether a site that becomes a PHP site gets
// its own PHP service: its record names no shared pool.
func hostingTakesOwnPHPService(state hostingRuntimeState) bool {
	return !state.PHPSocket.Valid || state.PHPSocket.String == "" || hostingHasOwnPHPService(state)
}

// hostingHasOwnPHPService says whether the record names the site's own PHP
// service's socket.
func hostingHasOwnPHPService(state hostingRuntimeState) bool {
	return state.PHPSocket.Valid && state.PHPSocket.String == services.PerSitePHPSocketPath(state.SiteID)
}

// hostingCreatedOwnPHP is a site's own PHP service a switch to PHP wrote: the
// switch removes it again when it is undone.
type hostingCreatedOwnPHP struct {
	SiteID   int
	DomainID int
	Domain   string
}

// ensureHostingOwnPHPService asks the Agent to write the site's own PHP
// service at version. false and no error: this server cannot hold one, and
// nothing was written. Any other refusal or failure is the typed refusal
// (siteFileHeldError) and nothing of the service is left.
func (p *Panel) ensureHostingOwnPHPService(ctx context.Context, previous hostingRuntimeState, version string) (bool, error) {
	site := siteFileSite{
		SiteID: previous.SiteID, DomainID: previous.DomainID, Domain: previous.DomainName,
		ProjectType: "php", PHPVersion: version,
	}
	request := p.sitePoolRequest(ctx, site, transport.SitePoolOperationSwitch)
	request.PHPForm = transport.SitePHPFormPerSite
	request.PHPVersion, request.NewPHPVersion = version, version
	request.Slice = p.siteSliceForDomain(ctx, previous.DomainID)
	if _, err := p.sendSitePool(ctx, site, request); err != nil {
		var held *siteFileHeldError
		if errors.As(err, &held) && held.File.Outcome == transport.SiteFileOutcomeRefused &&
			held.File.Reason == transport.SiteFileReasonPerSitePHPGone {
			log.Printf("hosting transition %s: %s; the site's PHP runs in the shared PHP-FPM service of PHP %s", previous.DomainName, held.File.Detail, version)
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// removeHostingOwnPHPService asks the Agent to remove the site's own PHP
// service (the deletion's step). The request names the site's account and
// immutable home, as the site's deletion does (alpha.157 thirteenth fix
// round): the Agent leaves another site's unit at the number as it is. A home
// that cannot be derived is sent empty; the Agent then refuses while a unit
// file is there, with nothing changed.
func (p *Panel) removeHostingOwnPHPService(ctx context.Context, siteID, domainID int, domain string) error {
	request := transport.RemoveSitePHPServiceRequest{
		ExpectedBuildCommit: strings.TrimSpace(buildCommit), SiteID: siteID,
		Username: services.SiteUsername(domain), DomainID: domainID,
	}
	// The home is named after the domain read from the Panel's own row
	// (D-053); the domain id no longer enters the path.
	if home, err := hostingpath.SiteHome(domain); err == nil {
		request.Home = home
	}
	var response transport.RemoveSitePHPServiceResponse
	if err := p.callAgentContext(ctx, "Agent.RemoveSitePHPServiceV1", &request, &response); err != nil {
		return fmt.Errorf("remove the site's own PHP service: %w", err)
	}
	for _, name := range response.Aside {
		log.Printf("site %d: its own PHP service's %s was changed on this server; it is kept there, moved aside", siteID, name)
	}
	if !response.Removed {
		return fmt.Errorf("remove the site's own PHP service: %s", response.Error)
	}
	return nil
}

// removeCreatedHostingOwnPHP takes back a site's own PHP service a switch to
// PHP wrote, after the switch was undone and nginx no longer points at it.
func (p *Panel) removeCreatedHostingOwnPHP(created *hostingCreatedOwnPHP, cause error) {
	if created == nil {
		return
	}
	if errors.Is(cause, errHostingRestore) {
		// The previous vhost is not confirmed back: it may still send PHP to
		// the service, so the service stays.
		log.Printf("hosting transition site %d: its own PHP service kept because the restoration is incomplete", created.SiteID)
		return
	}
	ctx, cancel := hostingCompensationContext()
	defer cancel()
	if err := p.removeHostingOwnPHPService(ctx, created.SiteID, created.DomainID, created.Domain); err != nil {
		log.Printf("hosting transition site %d: %v", created.SiteID, err)
	}
}

// leaveHostingOwnPHPService is the last step of a change away from PHP of a
// site with its own PHP service, after nginx stopped sending PHP to it: the
// service is removed and the record no longer names its socket. When it is
// not removed, the change is undone (record, vhost, the service started
// again) and the answer is that activation failure.
func (p *Panel) leaveHostingOwnPHPService(ctx context.Context, previous, target hostingRuntimeState) error {
	if err := p.removeHostingOwnPHPService(ctx, previous.SiteID, previous.DomainID, previous.DomainName); err != nil {
		undoErr := p.compensateHostingFailure(err, previous, target, true)
		restartCtx, cancel := hostingCompensationContext()
		defer cancel()
		if _, againErr := p.ensureHostingOwnPHPService(restartCtx, previous, previous.PHPVersion.String); againErr != nil {
			log.Printf("hosting transition %s: the site's own PHP service could not be started again after the undone change: %v", previous.DomainName, againErr)
		}
		return undoErr
	}
	if _, err := p.db.GetDB().ExecContext(ctx, `UPDATE sites SET php_fpm_socket = '' WHERE id = ? AND php_fpm_socket = ? AND COALESCE(project_type, 'php') = ?`,
		previous.SiteID, previous.PHPSocket.String, target.ProjectType); err != nil {
		// The service is gone; a later switch to PHP writes it again (the
		// record still names its socket, which hostingTakesOwnPHPService takes).
		log.Printf("hosting transition %s: the site's own PHP service was removed, but the record still names its socket: %v", previous.DomainName, err)
	}
	return nil
}
