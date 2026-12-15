package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/alicelik/celikpanel/internal/hostingpath"
	"github.com/alicelik/celikpanel/internal/services"
)

// A file system that cannot hold the site's mark (14 December 2026, D-053,
// review S7). The Agent puts a root-only mark on a new site's folder before
// anything else is made in it (cmd/agent/site_home_mark.go); a file system
// that does not keep extended attributes refuses it, and the Agent refuses
// the site and takes the empty folder back. The orchestrator then asks for
// the creation's take-back and removes the records once that is confirmed
// (services.ErrSiteHomeMarkRefused). Only then is "nothing was created"
// said; an unconfirmed take-back says that the domain stays in the list. A
// customer or reseller reads that the provider puts the server right; the
// administrator reads the cause, the sites folder and what to do.
//
// Site klasörüne işaret konamayan dosya sisteminde site oluşturulmaz; geri
// alma doğrulanınca "hiçbir şey oluşturulmadı" denir.

const errCodeSiteNotCreated = "SITE_NOT_CREATED"

const siteNotCreatedMessage = "The site could not be created, and nothing was created for it: the server must be put " +
	"right first, and your provider does that. Ask your provider, then add the site again."

const siteNotCreatedAdminMessage = "The site {name} could not be created, and nothing was created for it: CelikPanel " +
	"could not put its mark on the new site's folder, because the file system that holds the sites folder {folder} " +
	"does not keep such marks (extended attributes). Put the sites folder on a file system that keeps them (ext4, XFS " +
	"or Btrfs), then add the site again."

const siteNotCreatedUnconfirmedMessage = "The site {name} could not be created, and CelikPanel could not confirm " +
	"that everything made for it was removed, so the domain stays in the list. Delete the domain there, then add the " +
	"site again."

// writeSiteHomeMarkRefused answers a creation refused because the sites'
// file system refused the mark; false when err is another failure.
func writeSiteHomeMarkRefused(w http.ResponseWriter, r *http.Request, domain string, err error) bool {
	if !errors.Is(err, services.ErrSiteHomeMarkRefused) {
		return false
	}
	// The take-back was confirmed when the refusal is the only error.
	joined, ok := err.(interface{ Unwrap() []error })
	confirmed := ok && len(joined.Unwrap()) == 1
	admin := currentCaller(r).hasAccountRole(roleAdmin)
	body := apiErrorBody{Error: siteNotCreatedMessage, Code: errCodeSiteNotCreated}
	vars := map[string]string{"name": domain}
	switch {
	case !confirmed:
		body.Reason, body.Error = "unconfirmed", siteNotCreatedUnconfirmedMessage
	case admin:
		vars["folder"] = hostingpath.SitesRoot()
		body.Reason, body.Error = "no_mark_admin", siteNotCreatedAdminMessage
	}
	if body.Reason != "" {
		body.Vars = vars
		body.Error = strings.NewReplacer("{name}", domain, "{folder}", vars["folder"]).Replace(body.Error)
	}
	if admin {
		body.Details = []string{boundedAgentDiagnostic(err.Error())}
	}
	log.Printf("[409][domain] %s: %s %s: %v", domain, errCodeSiteNotCreated, body.Reason, err)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusConflict)
	_ = json.NewEncoder(w).Encode(body)
	return true
}
