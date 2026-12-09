package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/transport"
)

// R4a fix round 7 (round 6's finding): the move of an earlier Node.js
// program to its site's own account can be pressed by whoever owns the
// domain. Its refusal's English (the server's) reaches the administrator
// only; a move refused because the program could not be given its port, and
// put back, names reason reach_entry for every reader.
func TestAppAccountMoveRefusalIsWordedAndItsEnglishIsTheAdministrators(t *testing.T) {
	const agentReach = "CelikPanel could not give this program its port on this server, so it was not started and nothing else was changed"
	for _, c := range []struct {
		name   string
		apply  func(state hostingRuntimeState) error
		proof  error
		reason string
		inText string
	}{
		{name: "refused by the reach entry", reason: "reach_entry", inText: agentReach, apply: func(state hostingRuntimeState) error {
			if hostingAppAccount(state) == "www-data" {
				return nil
			}
			return appUnitRejected(transport.AppApplyResponse{Error: agentReach, Sandbox: &transport.NodeSandboxResult{Reason: "reach_entry", Detail: agentReach}})
		}},
		{name: "the program did not answer", proof: errors.New("connection refused"), inText: "connection refused"},
	} {
		for _, who := range []struct {
			name  string
			role  string
			admin bool
		}{{"customer", roleCustomer, false}, {"reseller", roleReseller, false}, {"administrator", roleAdmin, true}} {
			t.Run(c.name+"/"+who.name, func(t *testing.T) {
				panel, _, _, userID := newServiceStateAtomicPanel(t)
				seedNodeSite(t, panel, userID, nil)
				stubAppAccountMove(t, func() error { return c.proof })
				if c.apply != nil {
					applyHostingAppForAccount = func(_ *Panel, _ context.Context, state hostingRuntimeState) error { return c.apply(state) }
				}
				request := httptest.NewRequest(http.MethodPost, "/api/v1/domains/9102/app/account", strings.NewReader("{}"))
				request = request.WithContext(context.WithValue(request.Context(), callerKey,
					&Caller{ID: userID, Role: who.role, AccountType: core.AccountTypeAccount}))
				recorder := httptest.NewRecorder()
				panel.handleDomainAppAccount(recorder, request, 9102)
				var failure appAccountFailure
				_ = json.Unmarshal(recorder.Body.Bytes(), &failure)
				if recorder.Code != http.StatusConflict || failure.Code != "APP_ACCOUNT_MOVE_FAILED" || !failure.RolledBack || failure.Reason != c.reason {
					t.Fatalf("answer = %d %s", recorder.Code, recorder.Body.String())
				}
				if got := strings.Contains(recorder.Body.String(), c.inText); got != who.admin {
					t.Fatalf("the server's English in the answer is %v, want %v: %s", got, who.admin, recorder.Body.String())
				}
			})
		}
	}
}
