package main

import (
	"fmt"

	"github.com/alicelik/celikpanel/internal/transport"
)

// A site that stops being a PHP site loses its own PHP service the way a
// site's deletion removes it (R3a, B, 2 Dec 2026): stopped and disabled
// (graceful, within its TimeoutStopSec), CelikPanel's unchanged files
// removed, an owner's changed file and drop-in folder moved aside and kept,
// daemon-reload. The Panel asks for it only after nginx no longer sends PHP
// to that service: a change of the site's type away from PHP, or the undo of
// a switch to PHP that wrote the service. Nothing else of the site is
// touched (its account, home and limits stay: the site stays).
//
// PHP sitesi olmaktan çıkan sitenin kendi PHP hizmeti, silmedeki gibi
// kaldırılır; sitenin hesabı, evi ve sınırları kalır.

// removeSitePHPServiceForTransition is the seam of the removal
// (removePerSitePHPService, the deletion's step).
var removeSitePHPServiceForTransition = removePerSitePHPService

// RemoveSitePHPServiceV1 removes one site's own PHP service.
func (a *Agent) RemoveSitePHPServiceV1(req *transport.RemoveSitePHPServiceRequest, resp *transport.RemoveSitePHPServiceResponse) error {
	if req == nil || resp == nil {
		return fmt.Errorf("a removal request and response are required")
	}
	*resp = transport.RemoveSitePHPServiceResponse{}
	if err := requireExpectedBuildCommit(req.ExpectedBuildCommit, "removing a site's own PHP service"); err != nil {
		resp.Error = err.Error()
		return nil
	}
	if req.SiteID < 1 {
		resp.Error = "a positive site identity is required; nothing was changed"
		return nil
	}
	proved, err := proveSiteStepDir("", req.DomainID, req.Home)
	if err != nil {
		resp.Error = err.Error()
		return nil
	}
	defer proved()
	mutationMu := siteMutationMutex(req.SiteID) // as every change of the site's PHP
	mutationMu.Lock()
	// alpha.157 thirteenth fix round: the site's account and home, so that
	// another site's unit at the number is left as it is.
	aside, err := removeSitePHPServiceForTransition(req.SiteID, req.Username, req.Home)
	mutationMu.Unlock()
	resp.Aside = aside
	if err != nil {
		resp.Error = err.Error()
		return nil
	}
	resp.Removed = true
	return nil
}
