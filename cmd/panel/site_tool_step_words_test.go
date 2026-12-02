package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/appcatalog"
	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/transport"
)

// R3a second part: a site's tool step that did not end by its own program
// answers with its own code; only an administrator's answer names the unit.

func toolStepRequestAs(role string) *http.Request {
	r := httptest.NewRequest(http.MethodPost, "/api/v1/domains/1/apps", nil)
	return r.WithContext(context.WithValue(r.Context(), callerKey, &Caller{ID: 1, Role: role, AccountType: core.AccountTypeAccount}))
}

func TestACatalogueStepAtTheSitesLimitsAnswersWithItsOwnCode(t *testing.T) {
	app := appcatalog.App{ID: "joomla", Name: "Joomla"}
	for _, c := range []struct {
		limit, role, code, reason, unit string
		status                          int
	}{
		{transport.AppStepMemory, roleCustomer, errCodeAppStepSiteMemory, "", "", http.StatusConflict},
		{transport.AppStepTasks, roleCustomer, errCodeAppStepSiteTasks, "", "", http.StatusConflict},
		{transport.AppStepNotStarted, roleCustomer, errCodeAppStepNotStarted, "", "", http.StatusBadGateway},
		{transport.AppStepNotStarted, roleAdmin, errCodeAppStepNotStarted, "administrator", "celiktool-12", http.StatusBadGateway},
		{transport.AppStepMemory, roleAdmin, errCodeAppStepSiteMemory, "", "", http.StatusConflict},
	} {
		recorder := httptest.NewRecorder()
		if !writeCatalogStepLimit(recorder, toolStepRequestAs(c.role), app, "op-1", transport.AppFailSetup, c.limit, "the step stopped", 12, []string{"last line"}) {
			t.Fatalf("%s: nothing written", c.limit)
		}
		var body apiErrorBody
		if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		if recorder.Code != c.status || body.Code != c.code || body.Reason != c.reason || body.Vars["unit"] != c.unit || body.Vars["app"] != "Joomla" || len(body.Details) != 1 {
			t.Errorf("%s as %s: %d %+v", c.limit, c.role, recorder.Code, body)
		}
		if c.role != roleAdmin && strings.Contains(recorder.Body.String(), "celiktool") {
			t.Errorf("a customer's answer names the unit: %s", recorder.Body.String())
		}
	}
	recorder := httptest.NewRecorder()
	if writeCatalogStepLimit(recorder, toolStepRequestAs(roleAdmin), app, "op-1", transport.AppFailSetup, "", "x", 12, nil) || recorder.Body.Len() != 0 {
		t.Fatal("an answer without a step limit was written as one")
	}
}

func TestTheWordPressToolsNameTheStepToAnAdministratorOnly(t *testing.T) {
	failed := []wordpressOperationView{{Code: transport.WordPressCodeToolNotStarted}}
	if got := wordpressToolUnitForAdministrator(toolStepRequestAs(roleAdmin), 12, "", failed); got != "celiktool-12" {
		t.Fatalf("administrator, an operation not started: %q", got)
	}
	if got := wordpressToolUnitForAdministrator(toolStepRequestAs(roleAdmin), 12, transport.WordPressCodeToolNotStarted, nil); got != "celiktool-12" {
		t.Fatalf("administrator, the status not started: %q", got)
	}
	if got := wordpressToolUnitForAdministrator(toolStepRequestAs(roleCustomer), 12, transport.WordPressCodeToolNotStarted, failed); got != "" {
		t.Fatalf("a customer got %q", got)
	}
	if got := wordpressToolUnitForAdministrator(toolStepRequestAs(roleAdmin), 12, transport.WordPressCodeSiteMemory, nil); got != "" {
		t.Fatalf("a step the site's limit ended names no unit: %q", got)
	}
}
