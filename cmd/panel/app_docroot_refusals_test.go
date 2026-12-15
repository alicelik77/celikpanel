package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// 13 Dec 2026, the owner's failed WordPress install on a site created for
// static files: the card said "ready", the Agent refused the public folder
// after the database was made, and the screen said "internal error". Now the
// card, the check before anything is created and the Agent's refusal agree,
// and each refusal reaches the screen with its code (reason, who acts, the
// next step). "Nothing was changed" is said only where nothing is left.

// decodeAPIError is domain_cron_errors_test.go's.

func wordpressCard(t *testing.T, f wordpressInstallFixture) *appRequirementView {
	t.Helper()
	recorder := httptest.NewRecorder()
	f.panel.handleDomainAppCatalog(recorder, catalogRequest(http.MethodGet, "/api/v1/domains/7803/apps", ""), wordpressDomain)
	if recorder.Code != http.StatusOK {
		t.Fatalf("catalog: %d %s", recorder.Code, recorder.Body.String())
	}
	var answer struct {
		Apps []struct {
			ID           string              `json:"id"`
			Requirements *appRequirementView `json:"requirements"`
		} `json:"apps"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &answer); err != nil {
		t.Fatal(err)
	}
	for _, app := range answer.Apps {
		if app.ID == "wordpress" {
			return app.Requirements
		}
	}
	t.Fatalf("no WordPress card: %s", recorder.Body.String())
	return nil
}

// The WordPress card reads the public folder like every other card, and the
// install is refused by the same answer before its database is created.
func TestWordPressCardAndInstallAgreeOnThePublicFolder(t *testing.T) {
	for _, tc := range []struct {
		docRoot string
		state   string
		code    string
	}{
		{transport.AppDocRootEmpty, "ok", ""},
		{transport.AppDocRootPlaceholder, "ok", ""},
		{transport.AppDocRootContent, "unmet", errCodeAppDocRootNotEmpty},
		{transport.AppDocRootUnavailable, "unmet", errCodeAppDocRootUnavailable},
	} {
		t.Run(tc.docRoot, func(t *testing.T) {
			f, agent := newCatalogFixture(t)
			agent.prereq.DocRoot = tc.docRoot
			agent.installResponse = transport.InstallWordPressResponse{Installed: true}
			card := wordpressCard(t, f)
			if card == nil || card.State != tc.state || card.DocRoot != tc.docRoot {
				t.Fatalf("card = %+v, want state %s doc_root %s", card, tc.state, tc.docRoot)
			}
			recorder := installCatalogApp(t, f, "wordpress")
			creates, _, installs := agent.snapshot()
			if tc.code == "" {
				if recorder.Code != http.StatusOK || len(installs) != 1 {
					t.Fatalf("a ready card was refused: %d %s", recorder.Code, recorder.Body.String())
				}
				return
			}
			body := decodeAPIError(t, recorder)
			if recorder.Code != http.StatusConflict || body.Code != tc.code {
				t.Fatalf("install: %d %+v, want %s", recorder.Code, body, tc.code)
			}
			if len(creates) != 0 || len(installs) != 0 {
				t.Fatalf("something was created before the refusal: create=%d install=%d", len(creates), len(installs))
			}
			if tc.code == errCodeAppDocRootUnavailable && body.Vars["app"] != "WordPress" {
				t.Fatalf("the refusal does not name the application: %+v", body.Vars)
			}
		})
	}
}

// The disk room is checked for WordPress too, as its card checks it.
func TestWordPressInstallChecksDiskRoomBeforeAnythingIsCreated(t *testing.T) {
	f, agent := newCatalogFixture(t)
	agent.prereq.FreeDiskMB = 10
	if card := wordpressCard(t, f); card == nil || card.State != "unmet" || card.DiskOK {
		t.Fatalf("card = %+v, want disk unmet", card)
	}
	recorder := installCatalogApp(t, f, "wordpress")
	if body := decodeAPIError(t, recorder); recorder.Code != http.StatusConflict || body.Code != errCodeAppDiskRoom {
		t.Fatalf("install: %d %+v", recorder.Code, body)
	}
	if creates, _, installs := agent.snapshot(); len(creates)+len(installs) != 0 {
		t.Fatal("something was created before the disk refusal")
	}
}

// The Agent's refusal after the database was made: the database is removed
// again, so nothing is left, and the refusal keeps its code.
func TestWordPressAgentRefusalsReachTheScreenWithTheirCode(t *testing.T) {
	for _, tc := range []struct {
		kind string
		code string
	}{
		{transport.AppFailContent, errCodeAppDocRootNotEmpty},
		{transport.AppFailUnavailable, errCodeAppDocRootUnavailable},
		{transport.AppFailDownload, errCodeAppDownload},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			f, agent := newCatalogFixture(t)
			agent.installResponse = transport.InstallWordPressResponse{CompensationSafe: true, ErrorKind: tc.kind,
				Error: "document root contains customer content; existing content was not changed"}
			recorder := installCatalogApp(t, f, "wordpress")
			body := decodeAPIError(t, recorder)
			if body.Code != tc.code || body.Vars["app"] != "WordPress" {
				t.Fatalf("answer %d %+v, want %s", recorder.Code, body, tc.code)
			}
			_, deletes, _ := agent.snapshot()
			if databases, users, grants := f.ledgerCounts(t); len(deletes) != 1 || databases+users+grants != 0 {
				t.Fatalf("the database was not removed again: deletes=%d ledger=%d/%d/%d", len(deletes), databases, users, grants)
			}
		})
	}
	// A refusal the Agent did not name stays what it was.
	f, agent := newCatalogFixture(t)
	agent.installResponse = transport.InstallWordPressResponse{CompensationSafe: true, Error: "extract failed: injected"}
	if recorder := installCatalogApp(t, f, "wordpress"); recorder.Code != http.StatusInternalServerError {
		t.Fatalf("an unnamed failure: %d %s", recorder.Code, recorder.Body.String())
	}
}

// When the database could not be removed again, something is left: the
// answer is not "Nothing was changed" but an install that failed.
func TestARefusalThatLeftADatabaseDoesNotSayNothingChanged(t *testing.T) {
	f, agent := newCatalogFixture(t)
	agent.deleteResponse = transport.DeleteDatabaseResponse{Error: "injected cleanup failure"}
	agent.installResponse = transport.InstallWordPressResponse{CompensationSafe: true, ErrorKind: transport.AppFailContent,
		Error: "document root contains customer content; existing content was not changed"}
	recorder := installCatalogApp(t, f, "wordpress")
	if body := decodeAPIError(t, recorder); body.Code == errCodeAppDocRootNotEmpty {
		t.Fatalf("a refusal that left its database says nothing changed: %+v", body)
	}

	f, agent = newCatalogFixture(t)
	agent.deleteResponse = transport.DeleteDatabaseResponse{Error: "injected cleanup failure"}
	agent.files = transport.InstallCatalogAppResponse{CompensationSafe: true, ErrorKind: transport.AppFailContent,
		Error: "document root contains customer content; existing content was not changed"}
	recorder = installCatalogApp(t, f, "joomla")
	body := decodeAPIError(t, recorder)
	if body.Code != errCodeAppInstallFailed {
		t.Fatalf("catalog: %d %+v, want %s", recorder.Code, body, errCodeAppInstallFailed)
	}
	if _, status := latestCatalogOperation(t, f); status != appOpNeedsReview {
		t.Fatalf("status %s, want %s", status, appOpNeedsReview)
	}

	// The same refusal with its database removed again keeps its code.
	f, agent = newCatalogFixture(t)
	agent.files = transport.InstallCatalogAppResponse{CompensationSafe: true, ErrorKind: transport.AppFailUnavailable,
		Error: "document root is unavailable: injected"}
	recorder = installCatalogApp(t, f, "joomla")
	if body := decodeAPIError(t, recorder); body.Code != errCodeAppDocRootUnavailable || body.Vars["app"] != "Joomla" {
		t.Fatalf("catalog unavailable: %d %+v", recorder.Code, body)
	}
}

// Two refusals of the WordPress path that were plain sentences now carry the
// catalog's codes.
func TestWordPressPlainRefusalsCarryTheirCodes(t *testing.T) {
	f, agent := newCatalogFixture(t)
	if _, err := f.panel.db.GetDB().Exec(`UPDATE sites SET project_type = 'static' WHERE id = ?`, wordpressSite); err != nil {
		t.Fatal(err)
	}
	recorder := installCatalogApp(t, f, "wordpress")
	if body := decodeAPIError(t, recorder); recorder.Code != http.StatusConflict || body.Code != errCodeAppNeedsPHPSite {
		t.Fatalf("static site: %d %+v", recorder.Code, body)
	}
	if creates, _, installs := agent.snapshot(); len(creates)+len(installs) != 0 {
		t.Fatal("a static site reached the agent")
	}

	f, _ = newCatalogFixture(t)
	if _, err := f.panel.db.GetDB().Exec(`DELETE FROM database_servers`); err != nil {
		t.Fatal(err)
	}
	recorder = installCatalogApp(t, f, "wordpress")
	body := decodeAPIError(t, recorder)
	// An unmet prerequisite, as on the catalogue path: 409, never a 5xx that
	// the install window draws as a failed step.
	if body.Code != errCodeAppNoDatabaseServer || recorder.Code != http.StatusConflict {
		t.Fatalf("no MariaDB: %d %+v", recorder.Code, body)
	}
	if body.Action != "/components?component=mariadb&install=" || body.Reason != "administrator" {
		t.Fatalf("the administrator is not led to install MariaDB: %+v", body)
	}
}

// 13 Dec 2026 (review M7): only the administrator reads the engine's name and
// where to install it; a customer or a reseller reads that their provider
// installs a database server, with no button. Both install paths answer
// through writeAppNoDatabaseServer.
func TestNoDatabaseServerNamesTheEngineToTheAdministratorOnly(t *testing.T) {
	for _, tc := range []struct {
		caller *Caller
		admin  bool
	}{
		{&Caller{ID: 1, Role: roleAdmin}, true},
		{&Caller{ID: 2, Role: roleReseller}, false},
		{&Caller{ID: 3, Role: roleCustomer}, false},
	} {
		recorder := httptest.NewRecorder()
		request := catalogRequest(http.MethodPost, "/api/v1/domains/7803/apps/install", `{}`)
		request = request.WithContext(context.WithValue(request.Context(), callerKey, tc.caller))
		writeAppNoDatabaseServer(recorder, request, "Joomla")
		body := decodeAPIError(t, recorder)
		if recorder.Code != http.StatusConflict || body.Code != errCodeAppNoDatabaseServer {
			t.Fatalf("%s: %d %+v", tc.caller.Role, recorder.Code, body)
		}
		names := strings.Contains(body.Error, "MariaDB") || strings.Contains(body.Error, "Components")
		if tc.admin != (body.Reason == "administrator") || tc.admin != (body.Action != "") || tc.admin != names {
			t.Fatalf("%s: %+v", tc.caller.Role, body)
		}
		if !tc.admin && !strings.Contains(body.Error, "Your provider installs one") {
			t.Fatalf("%s is not told who acts: %q", tc.caller.Role, body.Error)
		}
	}
}
