package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/appcatalog"
	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/transport"
)

// R4c6 (17 December 2026; the re-read's N3): the Agent's typed text of a step
// the server refused to start with a site's account. The administrator reads
// the step's whole line in the screen's words around it; a reseller and a
// customer read that nothing was run and that the provider acts, never the
// server's line. Every caller hands it on so.

// testStepLine is longer than every bound a caller had (300, 512, 600, 1000
// characters before "who acts").
var testStepLine = "celikpanel-sandbox: nothing was run as the site's account: the site account's own copy of the account files is not ready (" +
	strings.Repeat("/etc/celikpanel-passwd/shop is missing ", 30) + "). The server's administrator restarts the Agent. The operation can be started again from the panel once that is corrected."

var testStepText = transport.SiteStepRefusedText(testStepLine)

func stepRefusedRequestAs(role string) *http.Request {
	r := httptest.NewRequest(http.MethodPost, "/x", nil)
	if role == "" {
		return r
	}
	return r.WithContext(context.WithValue(r.Context(), callerKey, &Caller{ID: 1, Role: role}))
}

func stepRefusedBody(t *testing.T, rec *httptest.ResponseRecorder) apiErrorBody {
	t.Helper()
	var body apiErrorBody
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("%v: %s", err, rec.Body.String())
	}
	return body
}

// checkPerRole checks one caller's answer for an administrator and the others.
func checkPerRole(t *testing.T, where string, write func(w http.ResponseWriter, r *http.Request)) {
	t.Helper()
	rec := httptest.NewRecorder()
	write(rec, stepRefusedRequestAs(roleAdmin))
	admin := stepRefusedBody(t, rec)
	if rec.Code != http.StatusConflict || admin.Code != errCodeSiteStepRefused || admin.Reason != siteStepRefusedAdminReason ||
		admin.Vars["line"] != testStepLine || !strings.Contains(admin.Error, testStepLine) {
		t.Fatalf("%s, administrator: %d %+v", where, rec.Code, admin)
	}
	for _, role := range []string{roleReseller, roleCustomer, ""} {
		rec := httptest.NewRecorder()
		write(rec, stepRefusedRequestAs(role))
		body := stepRefusedBody(t, rec)
		raw := rec.Body.String()
		if rec.Code != http.StatusConflict || body.Code != errCodeSiteStepRefused || body.Reason != "" || body.Error != siteStepRefusedMessage ||
			strings.Contains(raw, "celikpanel-passwd") || strings.Contains(raw, "SITE_STEP_REFUSED:") {
			t.Fatalf("%s, %q: %d %s", where, role, rec.Code, raw)
		}
	}
}

func TestARefusedStepReadsPerRoleAtEveryCaller(t *testing.T) {
	// The RPC error and an answer's error text.
	checkPerRole(t, "RPC error", func(w http.ResponseWriter, r *http.Request) { writeServerErrorFor(w, r, errors.New(testStepText)) })
	checkPerRole(t, "answer text", func(w http.ResponseWriter, r *http.Request) {
		if !writeSiteStepRefusedText(w, r, testStepText) {
			t.Fatal("not recognised")
		}
	})
	p := &Panel{}
	// The database tools' refusal (import, export, copy) and an import's failure.
	checkPerRole(t, "database tools", func(w http.ResponseWriter, r *http.Request) {
		if p.writeDatabaseToolsRefusal(w, r, nil, testStepText) {
			t.Fatal("nothing written")
		}
	})
	checkPerRole(t, "database import", func(w http.ResponseWriter, r *http.Request) {
		p.writeDatabaseImportFailure(w, r, transport.DBToolsImportResponse{Error: testStepText}, "")
	})
	// An application's install step.
	checkPerRole(t, "catalogue", func(w http.ResponseWriter, r *http.Request) {
		if !writeCatalogStepLimit(w, r, appcatalog.App{Name: "WordPress"}, "op1", transport.AppFailPrerequisite, transport.AppStepRefused, testStepText, 7, []string{"installer said"}) {
			t.Fatal("nothing written")
		}
	})

	// Only a text that begins with the token is the step's: a command's
	// output elsewhere cannot forge it.
	for _, forged := range []string{"mysql: " + testStepText, "load the copy: " + testStepText, "SITE_STEP_REFUSED:", "site_step_refused: x"} {
		if _, ok := siteStepRefusedFromText(forged); ok {
			t.Errorf("forged: %q", forged)
		}
		if _, ok := classifySiteStepRefused(errors.New(forged)); ok {
			t.Errorf("classified: %q", forged)
		}
	}
}

// A new PHP site: its own reason, the whole line for the administrator only.
func TestANewPHPSiteReadsARefusedStep(t *testing.T) {
	cause := services.NewSitePHPServiceFailedError(sitePHPServiceStepRefusedCode + ": " + testStepText + "; the service is not running")
	failed, confirmed, found := sitePHPServiceFailure(errors.Join(cause))
	if !found || !confirmed || sitePHPServiceFailedReason(failed, confirmed) != sitePHPServiceStepRefused {
		t.Fatalf("%+v %v %v", failed, confirmed, found)
	}
	rec := httptest.NewRecorder()
	writeSitePHPServiceFailed(rec, &Caller{Role: roleAdmin}, "shop.example.com", "8.4", failed, confirmed)
	admin := stepRefusedBody(t, rec)
	if rec.Code != http.StatusConflict || admin.Reason != sitePHPServiceStepRefused || len(admin.Details) != 1 ||
		!strings.HasPrefix(admin.Details[0], testStepLine) {
		t.Fatalf("administrator: %d %+v", rec.Code, admin)
	}
	rec = httptest.NewRecorder()
	writeSitePHPServiceFailed(rec, &Caller{Role: roleCustomer}, "shop.example.com", "8.4", failed, confirmed)
	customer := stepRefusedBody(t, rec)
	if customer.Reason != sitePHPServiceStepRefused || len(customer.Details) != 0 || strings.Contains(rec.Body.String(), "celikpanel-passwd") {
		t.Fatalf("customer: %s", rec.Body.String())
	}
}

// The PHP settings and the version switch: the step's code and line, never
// "the service refused the configuration".
func TestAPHPChangeReadsARefusedCheck(t *testing.T) {
	file := transport.SiteFileResult{Kind: transport.SiteFileKindPHPPool, Outcome: transport.SiteFileOutcomeFailed,
		Reason: transport.SiteFileReasonStepRefused, Detail: testStepText, Restore: transport.SiteFileRestoreConfirmed}
	c := classifyOtherSiteFileHeld(file, "")
	if c.Code != errCodeSiteStepRefused || c.AdminVars["line"] != testStepLine || c.Status != http.StatusConflict {
		t.Fatalf("%+v", c)
	}
	classification, ok := classifySiteFileError(&siteFileHeldError{Domain: "shop.example.com", File: file})
	if !ok || classification.Code != errCodeSiteStepRefused {
		t.Fatalf("%+v %v", classification, ok)
	}
}

// Runtime and service applications keep the whole line for the administrator
// (output from the system); a cPanel import's database is coded; a WordPress
// operation's line is the administrator's only.
func TestOperationsKeepARefusedStepsLine(t *testing.T) {
	vars, output, from := runtimeOperationParts(transport.SiteStepRefusedReason, testStepLine)
	if output != testStepLine || from != "system" || len(vars) != 0 {
		t.Fatalf("runtime: %v %q %q", vars, output, from)
	}
	step := importFailedStep("database:shop", errors.New(testStepText))
	if step.Code != errCodeSiteStepRefused || step.Detail != testStepText || step.OK {
		t.Fatalf("import: %+v", step)
	}
	if other := importFailedStep("database:shop", errors.New("engine import failed: "+testStepText)); other.Code != "" {
		t.Fatalf("import, not the step's: %+v", other)
	}
	ops := []wordpressOperationView{{Code: errCodeSiteStepRefused, Detail: testStepLine}, {Code: "WORDPRESS_X", Detail: "kept"}}
	if got := wordpressOperationsFor(stepRefusedRequestAs(roleAdmin), append([]wordpressOperationView(nil), ops...)); got[0].Detail != testStepLine {
		t.Fatalf("administrator: %+v", got)
	}
	got := wordpressOperationsFor(stepRefusedRequestAs(roleCustomer), append([]wordpressOperationView(nil), ops...))
	if got[0].Detail != "" || got[1].Detail != "kept" {
		t.Fatalf("customer: %+v", got)
	}
}
