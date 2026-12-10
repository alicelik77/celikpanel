package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// R4a fix round 7 (review 8B, S1): a Node.js site's environment save whose
// values were saved but whose unit or restart was refused. The answer names
// its reason (unit, restart, and reach_entry for a restart refused because
// the program could not be given its port), which the screen words; the
// server's English beside it reaches the administrator only.
func TestNodeEnvRefusalAfterTheSaveIsWordedByReasonAndRole(t *testing.T) {
	f := newServiceAppFixture(t)
	f.exec(t, `UPDATE sites SET project_type = 'node', app_port = 3001 WHERE id = 9940`)
	const agentReach = "CelikPanel could not give this program its port on this server, so it was not started and nothing else was changed"
	savedEnv, savedUnit, savedRestart := nodeSiteEnvCall, nodeSiteEnvRenderUnit, nodeSiteEnvRestart
	t.Cleanup(func() { nodeSiteEnvCall, nodeSiteEnvRenderUnit, nodeSiteEnvRestart = savedEnv, savedUnit, savedRestart })
	nodeSiteEnvCall = func(*Panel, context.Context, *transport.NodeSiteEnvRequest) (transport.RuntimeAppStepResponse, error) {
		return transport.RuntimeAppStepResponse{Done: true}, nil
	}
	for _, c := range []struct {
		name, reason, server string
		unit, restart        error
	}{
		{name: "the restart refused by the reach entry", reason: "reach_entry", server: agentReach,
			restart: nodeEnvRestartRefused(transport.AppApplyResponse{Error: agentReach,
				Sandbox: &transport.NodeSandboxResult{Reason: "reach_entry", Detail: agentReach}})},
		{name: "another restart failure", reason: "restart", server: "systemctl restart failed: exit status 1",
			restart: nodeEnvRestartRefused(transport.AppApplyResponse{Error: "systemctl restart failed: exit status 1"})},
		{name: "the unit not written", reason: "unit", server: "unit write refused by the owner's file",
			unit: errors.New("unit write refused by the owner's file")},
	} {
		t.Run(c.name, func(t *testing.T) {
			nodeSiteEnvRenderUnit = func(*Panel, context.Context, int) error { return c.unit }
			nodeSiteEnvRestart = func(*Panel, context.Context, int) (bool, error) { return true, c.restart }
			for _, who := range []struct {
				name  string
				id    int
				admin bool
			}{{"customer", 9703, false}, {"reseller", 9702, false}, {"administrator", 9701, true}} {
				rec := f.as(t, who.id, http.MethodPost, "/api/v1/domains/9902/app/env", `{"entries":[{"key":"API_URL","value":"https://x.example"}]}`)
				var body apiErrorBody
				_ = json.Unmarshal(rec.Body.Bytes(), &body)
				if rec.Code != http.StatusConflict || body.Code != "NODE_ENV_REFUSED" || body.Reason != c.reason {
					t.Fatalf("%s: %d %s", who.name, rec.Code, rec.Body.String())
				}
				if got := strings.Contains(body.Error, c.server); got != who.admin {
					t.Fatalf("%s: the server's English in the answer is %v, want %v: %s", who.name, got, who.admin, rec.Body.String())
				}
				// Fix round 9 (the lab's H1): no English message at all for a
				// person who is not the administrator; the screen words the reason.
				if !who.admin && body.Error != "" {
					t.Fatalf("%s: the answer carries English %q", who.name, body.Error)
				}
			}
		})
	}
}

// The restart's typed refusal (the Agent's Sandbox reason), and every other
// refusal untyped as before.
func TestNodeEnvRestartRefusalIsTypedOnlyForTheReachEntry(t *testing.T) {
	var refused *appReachRefusedError
	err := nodeEnvRestartRefused(transport.AppApplyResponse{Error: "x", Sandbox: &transport.NodeSandboxResult{Reason: "reach_entry", Detail: "x"}})
	if !errors.As(err, &refused) || refused.message != "x" {
		t.Fatalf("reach refusal: %v", err)
	}
	for _, resp := range []transport.AppApplyResponse{
		{Error: "systemctl failed"},
		{Error: "y", Sandbox: &transport.NodeSandboxResult{Reason: "sandbox_proof", Detail: "y"}},
	} {
		if err := nodeEnvRestartRefused(resp); errors.As(err, &refused) || err.Error() != resp.Error {
			t.Fatalf("%+v: %v", resp, err)
		}
	}
}
