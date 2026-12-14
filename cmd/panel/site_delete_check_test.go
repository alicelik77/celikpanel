package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/transport"
)

// D-053 review S5 (14 December 2026): a site whose folder exists without
// CelikPanel's mark, or whose mark cannot be read, is not deleted at all. The
// check comes before the deletion's marker, its mail stage and every step of
// the site: the domain's row, its status and its records stay, the Agent's
// deletion is never sent, and the answer says "not deleted" with who acts. A
// customer or reseller reads no server path; the administrator reads the
// folder and the next action.
func TestDomainDeletionOfASiteWhoseFolderLacksTheMarkChangesNothing(t *testing.T) {
	callers := map[string]*Caller{
		"admin":    {ID: 1, Role: roleAdmin, AccountType: core.AccountTypeAccount},
		"reseller": {ID: 5, Role: roleReseller, AccountType: core.AccountTypeAccount},
		"customer": {ID: 6, Role: roleCustomer, AccountType: core.AccountTypeAccount, CustomerID: 6},
	}
	for _, reason := range []string{transport.SiteNotDeletedNoMark, transport.SiteNotDeletedUnreadable} {
		for role, caller := range callers {
			p, f, agent := newDatabaseDeletionPanel(t, "unmarked.example")
			agent.notDeleted = reason
			statusBefore := ""
			if err := p.db.GetDB().QueryRow(`SELECT status FROM domains WHERE id = ?`, f.domainID).Scan(&statusBefore); err != nil {
				t.Fatal(err)
			}
			request := httptest.NewRequest(http.MethodDelete, fmt.Sprintf("/api/v1/domains/%d", f.domainID), nil)
			request = request.WithContext(context.WithValue(request.Context(), callerKey, caller))
			recorder := httptest.NewRecorder()
			p.handleDeleteDomain(recorder, request)
			body := decodeCode(t, recorder)
			if recorder.Code != http.StatusConflict || body.Code != errCodeSiteNotDeleted {
				t.Fatalf("%s %s: %d %s", reason, role, recorder.Code, recorder.Body.String())
			}
			if role == "admin" {
				if body.Reason != reason+"_admin" || body.Vars["folder"] != "/var/www/celikpanel/sites/unmarked.example" ||
					!strings.Contains(body.Error, "/var/www/celikpanel/sites/unmarked.example") || !strings.Contains(body.Error, "Nothing was deleted") {
					t.Fatalf("%s: the administrator's answer %s", reason, recorder.Body.String())
				}
			} else if body.Reason != "" || strings.Contains(recorder.Body.String(), "/var/") || !strings.Contains(body.Error, "nothing was changed") {
				t.Fatalf("%s %s: %s", reason, role, recorder.Body.String())
			}
			if agent.deleteSiteChecks != 1 || agent.deleteSiteCalls != 0 || len(agent.mailRequests) != 0 || len(agent.syncRequests) != 0 || len(agent.certRequests) != 0 {
				t.Fatalf("%s %s: checks %d deletions %d mail %d dns %d certs %d", reason, role, agent.deleteSiteChecks, agent.deleteSiteCalls,
					len(agent.mailRequests), len(agent.syncRequests), len(agent.certRequests))
			}
			statusAfter := ""
			if err := p.db.GetDB().QueryRow(`SELECT status FROM domains WHERE id = ?`, f.domainID).Scan(&statusAfter); err != nil || statusAfter != statusBefore {
				t.Fatalf("%s %s: the domain's row %q -> %q %v", reason, role, statusBefore, statusAfter, err)
			}
			if n := deletionCountRows(t, p, `SELECT COUNT(*) FROM domain_deletion_operations WHERE domain_id = ?`, f.domainID); n != 0 {
				t.Fatalf("%s %s: a deletion marker was placed", reason, role)
			}
			if n := deletionCountRows(t, p, `SELECT COUNT(*) FROM sites WHERE domain_id = ?`, f.domainID); n != 1 {
				t.Fatalf("%s %s: the site's row went", reason, role)
			}
		}
	}

	// A folder that is this site's, or already gone, lets the deletion go on.
	p, f, agent := newDatabaseDeletionPanel(t, "marked.example")
	recordDatabaseDrops(t)
	recorder := deleteDomainForSagaTest(t, p, f.domainID)
	if recorder.Code != http.StatusOK || agent.deleteSiteChecks != 1 || agent.deleteSiteCalls != 1 {
		t.Fatalf("a proved site: %d %s (checks %d deletions %d)", recorder.Code, recorder.Body.String(), agent.deleteSiteChecks, agent.deleteSiteCalls)
	}
}
