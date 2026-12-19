package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/hostingpath"
	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/transport"
)

// A site whose folder lacks CelikPanel's mark is not half deleted (14
// December 2026, D-053, review S5). Before a person's deletion places its
// marker or changes anything, the Panel asks the Agent to check the site
// (transport.DeleteSiteRequest.CheckOnly): the Agent validates the request
// and proves the home's root-only mark under the deletion's locks, and
// answers without closing or removing anything. A folder that exists without
// the mark, or whose mark cannot be read, refuses the deletion: nothing was
// changed and the site still answers. A customer or reseller reads that the
// provider puts it right; the administrator reads the folder and the next
// action. The deletion itself proves the mark again.
//
// İşaretsiz klasörü olan site yarım silinmez: Panel silmeye başlamadan önce
// Agent'a denetletir; ret hiçbir şeyi değiştirmez.

const errCodeSiteNotDeleted = "SITE_NOT_DELETED"

const siteNotDeletedMessage = "The site was not deleted, and nothing was changed: something on the server must be " +
	"put right first, and your provider does that. Ask your provider, then delete the site again."

// A step of the site still runs (review SF6): nothing was changed. The
// Agent's unit stops every process of its own (KillMode=control-group in
// deploy/systemd/celikpanel-agent.service) and its locks live in its memory,
// so restarting it ends a step that hangs; the websites run in their own
// services and keep running.
const siteNotDeletedStepRunningMessage = "The site was not deleted, and nothing was changed: another task of the site (a " +
	"restore, an update or a scan, for example) is still running. When it has finished, delete the site again."

const siteNotDeletedStepRunningAdminMessage = "Nothing was deleted: another task of the site (a restore, an update or a scan, " +
	"for example) is still running; when it has finished, delete the site again. If no task of the site shows " +
	"as running and this stays, a task hangs: restart the CelikPanel Agent (sudo systemctl restart celikpanel-agent; " +
	"websites keep running, other tasks running then may end unfinished), then delete the site again; if the Agent " +
	"does not stop, restart the server."

var siteNotDeletedAdminReasons = map[string]string{
	transport.SiteNotDeletedNoMark:     "no_mark_admin",
	transport.SiteNotDeletedUnreadable: "unreadable_admin",
}

var siteNotDeletedAdminMessages = map[string]string{
	"no_mark_admin": "Nothing was deleted: the folder {folder} named after {name} lacks CelikPanel's mark, so CelikPanel " +
		"does not delete this site. Move that folder to another place on the server, outside the sites folder, and " +
		"delete the site again: the rest of the site is then removed, and the moved folder is yours to keep or remove.",
	"unreadable_admin": "Nothing was deleted: CelikPanel could not read the mark of the folder {folder} named after " +
		"{name}, so it does not delete this site. Check the folder and its file system on the server, or move the " +
		"folder to another place outside the sites folder and delete the site again: the rest of the site is then " +
		"removed, and the moved folder is yours.",
}

// checkSiteDeletion asks the Agent whether the site's deletion may go on.
// It answers the request itself and returns true when the deletion must not
// start.
func (p *Panel) checkSiteDeletion(ctx context.Context, w http.ResponseWriter, r *http.Request,
	siteID, subscriptionID, domainID int, domain, phpVersion, webServer string) bool {
	siteHome, err := hostingpath.SiteHome(domain)
	if err != nil {
		writeServerError(w, errors.New("derive stored site home: "+err.Error()))
		return true
	}
	request := transport.DeleteSiteRequest{
		ExpectedBuildCommit: strings.TrimSpace(buildCommit),
		SiteID:              siteID,
		SubscriptionID:      subscriptionID,
		DomainID:            domainID,
		Domain:              domain,
		Username:            services.SiteUsername(domain),
		PHPVersion:          phpVersion,
		SiteHome:            siteHome,
		CheckOnly:           true,
		// D-055 (A1a): the site's recorded web server (sites.web_server).
		WebServer: core.SiteWebServerOnTheWire(webServer),
	}
	var answer transport.DeleteSiteResponse
	if err := p.callAgentContext(ctx, "Agent.DeleteSite", &request, &answer); err != nil {
		// Nothing was sent that changes anything; the person tries again.
		writeServerErrorFor(w, r, err)
		return true
	}
	if answer.Success {
		return false
	}
	if answer.NotDeleted == "" {
		// The Agent refused the request itself (a fault of the request):
		// nothing was changed.
		writeServerError(w, errors.New("site deletion check: "+answer.Error))
		return true
	}
	log.Printf("domain deletion for %s refused before it started: %s", domain, answer.Error)
	body := apiErrorBody{Error: siteNotDeletedMessage, Code: errCodeSiteNotDeleted}
	if answer.NotDeleted == transport.SiteNotDeletedStepRunning {
		// Review SF6: a step of the site still runs; the person who deletes
		// waits for it. The administrator also reads the way out of a step
		// that hangs.
		body.Reason, body.Error = "step_running", siteNotDeletedStepRunningMessage
		if currentCaller(r).hasAccountRole(roleAdmin) {
			body.Reason, body.Error = "step_running_admin", siteNotDeletedStepRunningAdminMessage
		}
	} else if currentCaller(r).hasAccountRole(roleAdmin) {
		reason := siteNotDeletedAdminReasons[answer.NotDeleted]
		if reason == "" {
			reason = "unreadable_admin"
		}
		folder := siteHome
		if answer.HomeKept != nil && answer.HomeKept.Folder != "" {
			folder = answer.HomeKept.Folder
		}
		body.Reason = reason
		body.Vars = map[string]string{"name": domain, "folder": folder}
		body.Error = strings.NewReplacer("{name}", domain, "{folder}", folder).Replace(siteNotDeletedAdminMessages[reason])
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusConflict)
	_ = json.NewEncoder(w).Encode(body)
	return true
}
