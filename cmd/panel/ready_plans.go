package main

import (
	"context"
	"net/http"
	"sort"
	"strings"

	"github.com/alicelik/celikpanel/internal/serviceapps"
	"github.com/alicelik/celikpanel/internal/siteruntime"
)

// The ready plans (migration 089): three reseller plans and three service
// plans every server has from its first start. They are ordinary rows, edited,
// renamed and deleted like any other. Only their rights are special until the
// first save: the rule "everything offered on this server except the closed
// list below" (rightsSet.Ready, rights_sets.ready_rule), worked out when the
// set is read. The plans exist before PHP or a database engine is installed,
// so a list frozen when they were written would leave their accounts with
// nothing; the rule gives what the administrator installs and offers later.
//
// The rule is a layer like every other set: what the administrator does not
// offer, what is not installed and what the reseller does not have stay
// closed (effectiveRights). Every reader gets it from loadRightsSet and asks
// permits, offers or offersAnyVersion.
//
// Hazır planlar sıradan satırlardır; yalnız hakları, ilk kayda kadar "sunulan
// her şey, aşağıdaki kapalı liste dışında" kuralıdır ve okunurken hesaplanır.

// readyPlanNameHead begins the fixed English names of migration 089 ("Ready
// plan: Starter"). A subscription made from such a plan carries its name, as
// from any plan. The screens word the names in the reader's language
// (web/src/lib/readyPlans.ts).
const readyPlanNameHead = "Ready plan: "

// readyPlanClosedPermissions are never given by the rule. Any other
// permission is, also one a later release adds: a new permission that an
// account must not get unasked belongs in this list (or in optInPermissions).
// TestReadyPlansDecideEveryPermission fails until each one is decided.
var readyPlanClosedPermissions = map[string]bool{
	rightSSH:         true,
	rightVPN:         true,
	rightSiteProxy:   true,
	rightPythonApps:  true,
	rightServiceApps: true,
	rightProgramApps: true,
	rightProgramJIT:  true,
}

// readyRuleClosed: an item ("permission:<id>" or an offering id) the rule
// never gives. In the software part: the account's own programs and every AI
// and automation app of the catalogue, today's and later ones.
func readyRuleClosed(item string) bool {
	if id, ok := strings.CutPrefix(item, permissionItemHead); ok {
		return readyPlanClosedPermissions[id] || !knownPermission(id)
	}
	if item == siteruntime.OfferingProgram {
		return true
	}
	_, serviceApp := serviceAppOfferingApp(item)
	return serviceApp
}

// readyRuleClosedList names the closed items for a screen or an API reader.
func readyRuleClosedList() []string {
	out := []string{siteruntime.OfferingProgram}
	for id := range readyPlanClosedPermissions {
		out = append(out, permissionItemHead+id)
	}
	for _, app := range serviceapps.Catalog() {
		out = append(out, serviceapps.OfferingID(app.ID))
	}
	sort.Strings(out)
	return out
}

// spelledOut writes the rule as a list: every item it gives among the
// permissions and the installed software. offered says what the administrator
// offers; nil takes every item but the opt-in permissions (as taking an item
// out of "everything offered" does; keepOfferedOptIn adds the offered ones).
func (s rightsSet) spelledOut(installed []string, offered *adminOfferLayer) rightsSet {
	if !s.Ready {
		return s
	}
	out := newRightsSet(false, false, s.itemList()...)
	for _, id := range rightPermissionIDs {
		if !s.permits(id) || (offered == nil && optInPermissions[id]) || (offered != nil && !offered.permits(id)) {
			continue
		}
		out.Items[permissionItemHead+id] = true
	}
	for _, id := range installed {
		if customerOffering(id) && s.offers(id) && (offered == nil || offered.offers(id)) {
			out.Items[id] = true
		}
	}
	return out
}

// planEditRights is the set an edit of a plan asks for. Rights left out, or a
// ready plan's own rule sent back, leave them as they were.
func planEditRights(pl *rightsPayload, before rightsSet) (rightsSet, error) {
	if pl == nil || (pl.Ready && before.Ready) {
		return before, nil
	}
	return pl.set()
}

// readyPlanFirstSave turns a ready plan's rights into an ordinary set: what
// the form showed. after is the set the request chose; the rule itself stands
// for "left as it was". It answers the refusal itself: without the installed
// list the software part would be saved empty.
func (p *Panel) readyPlanFirstSave(ctx context.Context, w http.ResponseWriter, before, after rightsSet) (rightsSet, bool) {
	if !before.Ready {
		return after, true
	}
	installed, unknown := p.previewCandidates(ctx)
	if unknown {
		writeCodedError(w, http.StatusServiceUnavailable, errCodeRightsInstalledUnk,
			"the installed software could not be read now, so this ready plan cannot be saved with what it offers today. Nothing was changed. Try again in a moment; if it persists, check that the CelikPanel agent is running.", "")
		return after, false
	}
	if !after.Ready {
		return after, true
	}
	admin, err := p.loadAdminOfferLayer(ctx)
	if err != nil {
		writeServerError(w, err)
		return after, false
	}
	return after.spelledOut(installed, &admin), true
}
