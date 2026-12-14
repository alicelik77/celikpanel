package main

import (
	"context"
	"encoding/json"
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

// D-053 review S6 (14 December 2026): a website removal that stopped because
// a program of the site's account could not be ended is kept with its own
// typed reason. The administrator's answer and status read name the account
// (detail), so the screen says which programs to look at; anybody else
// reads the reason only, and the screen tells them whom to ask. The same
// deletion goes on when it is retried.
func TestDomainDeletionStoppedAtAProgramOfTheAccountNamesItToTheAdministrator(t *testing.T) {
	for _, admin := range []bool{true, false} {
		p, f, agent := newDatabaseDeletionPanel(t, "busy.example")
		recordDatabaseDrops(t)
		agent.siteFailuresRemaining, agent.siteIncomplete = 1, transport.SiteDeleteIncompleteProcesses
		agent.siteFailure = "site cleanup incomplete: site processes (a process of the account busy_example could not be ended)"
		caller := &Caller{ID: 6, Role: roleCustomer, AccountType: core.AccountTypeAccount, CustomerID: 6}
		if admin {
			caller = &Caller{ID: 1, Role: roleAdmin, AccountType: core.AccountTypeAccount}
		}
		as := func(request *http.Request) *http.Request {
			return request.WithContext(context.WithValue(request.Context(), callerKey, caller))
		}
		recorder := httptest.NewRecorder()
		p.handleDeleteDomain(recorder, as(httptest.NewRequest(http.MethodDelete, fmt.Sprintf("/api/v1/domains/%d", f.domainID), nil)))
		requireDeletionPendingStage(t, recorder, domainDeletionStageSite)
		var answer struct {
			Reason  string `json:"reason"`
			Detail  string `json:"detail"`
			Message string `json:"message"`
		}
		if err := json.Unmarshal(recorder.Body.Bytes(), &answer); err != nil {
			t.Fatal(err)
		}
		wantDetail := ""
		if admin {
			wantDetail = "busy_example"
		}
		if answer.Reason != domainDeletionReasonSiteProcesses || answer.Detail != wantDetail || !strings.Contains(answer.Message, "could not be ended") {
			t.Fatalf("admin=%t: pending answer %s", admin, recorder.Body.String())
		}
		status := httptest.NewRecorder()
		p.handleDomainDeletionStatus(status, as(httptest.NewRequest(http.MethodGet, "/", nil)), f.domainID)
		var read domainDeletionStatusResponse
		if err := json.Unmarshal(status.Body.Bytes(), &read); err != nil {
			t.Fatal(err)
		}
		if read.Status != domainDeletionStatusFailed || read.Reason != domainDeletionReasonSiteProcesses || read.Detail != wantDetail {
			t.Fatalf("admin=%t: status %+v", admin, read)
		}
		// The retry goes on and finishes.
		again := httptest.NewRecorder()
		p.handleDeleteDomain(again, as(httptest.NewRequest(http.MethodDelete, fmt.Sprintf("/api/v1/domains/%d", f.domainID), nil)))
		if again.Code != http.StatusOK || agent.deleteSiteCalls != 2 {
			t.Fatalf("admin=%t: retry %d %s", admin, again.Code, again.Body.String())
		}
	}
}

// deletionTestAdmin is the server's administrator, who alone reads a
// deletion stage's error line (review minor 9).
var deletionTestAdmin = &Caller{ID: 1, Role: roleAdmin, AccountType: core.AccountTypeAccount}

// asDeletionTestCaller gives a test request its caller.
func asDeletionTestCaller(request *http.Request, caller *Caller) *http.Request {
	return request.WithContext(context.WithValue(request.Context(), callerKey, caller))
}

// Review SF6 (14 December 2026): a step of the site still runs. Before the
// deletion starts, the check's answer is a refusal that changes nothing:
// everybody reads that another task runs and to wait; the administrator also
// reads the way out of a task that hangs. Inside a started deletion it is the
// website stage's own stop, with its own reason, and "Retry this deletion"
// goes on.
func TestADeletionWhileAStepOfTheSiteRunsWaitsForItAndGoesOn(t *testing.T) {
	callers := map[string]*Caller{
		"admin":    {ID: 1, Role: roleAdmin, AccountType: core.AccountTypeAccount},
		"reseller": {ID: 5, Role: roleReseller, AccountType: core.AccountTypeAccount},
		"customer": {ID: 6, Role: roleCustomer, AccountType: core.AccountTypeAccount, CustomerID: 6},
	}
	for role, caller := range callers {
		as := func(request *http.Request) *http.Request {
			return request.WithContext(context.WithValue(request.Context(), callerKey, caller))
		}
		// Before the deletion starts.
		p, f, agent := newDatabaseDeletionPanel(t, "busy.example")
		agent.notDeleted = transport.SiteNotDeletedStepRunning
		recorder := httptest.NewRecorder()
		p.handleDeleteDomain(recorder, as(httptest.NewRequest(http.MethodDelete, fmt.Sprintf("/api/v1/domains/%d", f.domainID), nil)))
		body := decodeCode(t, recorder)
		wantReason := "step_running"
		if role == "admin" {
			wantReason = "step_running_admin"
		}
		if recorder.Code != http.StatusConflict || body.Code != errCodeSiteNotDeleted || body.Reason != wantReason ||
			!strings.Contains(body.Error, "still running") || strings.Contains(recorder.Body.String(), "/var/") {
			t.Fatalf("%s: before the start %d %s", role, recorder.Code, recorder.Body.String())
		}
		if hasRestart := strings.Contains(body.Error, "systemctl"); hasRestart != (role == "admin") {
			t.Fatalf("%s: the way out of a hung task: %s", role, body.Error)
		}
		if agent.deleteSiteCalls != 0 || deletionCountRows(t, p, `SELECT COUNT(*) FROM domain_deletion_operations WHERE domain_id = ?`, f.domainID) != 0 {
			t.Fatalf("%s: a deletion started (%d)", role, agent.deleteSiteCalls)
		}

		// Inside a started deletion.
		p, f, agent = newDatabaseDeletionPanel(t, "busy.example")
		recordDatabaseDrops(t)
		agent.siteFailuresRemaining, agent.siteNotDeleted = 1, transport.SiteNotDeletedStepRunning
		agent.siteFailure = "site not deleted: a step of the site still runs (for example a restore, an update or a scan); nothing was changed"
		recorder = httptest.NewRecorder()
		p.handleDeleteDomain(recorder, as(httptest.NewRequest(http.MethodDelete, fmt.Sprintf("/api/v1/domains/%d", f.domainID), nil)))
		requireDeletionPendingStage(t, recorder, domainDeletionStageSite)
		var answer struct {
			Reason    string `json:"reason"`
			ErrorLine string `json:"error_line"`
		}
		if err := json.Unmarshal(recorder.Body.Bytes(), &answer); err != nil {
			t.Fatal(err)
		}
		if answer.Reason != domainDeletionReasonSiteStepRunning {
			t.Fatalf("%s: inside the deletion %s", role, recorder.Body.String())
		}
		// Review minor 9: the server's own line is the administrator's only.
		if (answer.ErrorLine != "") != (role == "admin") {
			t.Fatalf("%s: error line %q", role, answer.ErrorLine)
		}
		status := httptest.NewRecorder()
		p.handleDomainDeletionStatus(status, as(httptest.NewRequest(http.MethodGet, "/", nil)), f.domainID)
		var read domainDeletionStatusResponse
		if err := json.Unmarshal(status.Body.Bytes(), &read); err != nil {
			t.Fatal(err)
		}
		if read.Status != domainDeletionStatusFailed || read.Reason != domainDeletionReasonSiteStepRunning ||
			(read.ErrorLine != "") != (role == "admin") {
			t.Fatalf("%s: status %+v", role, read)
		}
		again := httptest.NewRecorder()
		p.handleDeleteDomain(again, as(httptest.NewRequest(http.MethodDelete, fmt.Sprintf("/api/v1/domains/%d", f.domainID), nil)))
		if again.Code != http.StatusOK || agent.deleteSiteCalls != 2 {
			t.Fatalf("%s: retry %d %s", role, again.Code, again.Body.String())
		}
	}
}
