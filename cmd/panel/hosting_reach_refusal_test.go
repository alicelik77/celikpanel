package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// R4a, 9 December 2026: a Node.js site's hosting save whose start was
// refused because CelikPanel could not give the program its port in the
// reach table. The person read main's uncoded English "the hosting change
// could not be activated; the previous configuration was restored". The
// refusal is now carried as a typed error through the transition and the
// answer has a code of its own (HOSTING_REACH_ENTRY), which the screen words
// in both languages. What the transition does is unchanged: the same Agent
// calls restore the same previous configuration, and the code is given only
// when that restore succeeded.
//
// Barındırma kaydında programın portu erişim tablosunda verilemezse yanıtın
// kendi kodu olur; önceki yapılandırmanın geri konması aynı kalır.

const reachRefusedSentence = "CelikPanel could not give this program its port on this server, so it was not started and nothing else was changed"

func refuseReach(sandbox transport.NodeSandboxResult) func(*transport.AppApplyRequest, *transport.AppApplyResponse) error {
	return func(_ *transport.AppApplyRequest, resp *transport.AppApplyResponse) error {
		// As cmd/agent/app_rpc.go answers a refused reach entry: no file, the
		// fixed sentence and the reason in Sandbox.
		resp.Error = sandbox.Detail
		resp.Sandbox = &sandbox
		return nil
	}
}

func saveNodeHosting(t *testing.T, panel *Panel, domainID int) (*httptest.ResponseRecorder, apiErrorBody) {
	t.Helper()
	body, err := json.Marshal(nodeHostingRequest())
	if err != nil {
		t.Fatal(err)
	}
	recorder := httptest.NewRecorder()
	panel.handleUpdateHosting(recorder, serviceStateAtomicRequest(http.MethodPut,
		fmt.Sprintf("/api/v1/domains/%d/hosting", domainID), string(body), 1), domainID)
	var answer apiErrorBody
	_ = json.Unmarshal(recorder.Body.Bytes(), &answer)
	return recorder, answer
}

func TestHostingSaveRefusedByReachIsCodedAndThePreviousConfigurationIsInForce(t *testing.T) {
	// The request is the administrator's (serviceStateAtomicRequest): since
	// fix round 9 (lab D3) a held port names the holder's kind to him
	// (held_admin); TestAppReachRefusalIsACode holds the same function for a
	// person who is not the administrator ("held", no holder).
	for _, c := range []struct {
		name                 string
		sandbox              transport.NodeSandboxResult
		reason, port, holder string
	}{
		{"the entry could not be written", transport.NodeSandboxResult{Reason: "reach_entry", Detail: reachRefusedSentence}, "", "", ""},
		{"another account holds the port", transport.NodeSandboxResult{Reason: "reach_entry", Detail: "port 3200 is in use by another program on this server",
			Port: 3200, Holder: transport.ReachHolderSite}, "held_admin", "3200", transport.ReachHolderSite},
		{"a holder of no known kind", transport.NodeSandboxResult{Reason: "reach_entry", Detail: "x", Port: 3200, Holder: "someone"}, "", "", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			panel, domainID := newDomainAliasFixture(t)
			resetHostingTestState(t, panel, domainID, "static")
			agent := &hostingTestAgent{applyApp: refuseReach(c.sandbox)}
			attachHostingTestAgent(t, panel, agent)

			recorder, answer := saveNodeHosting(t, panel, domainID)
			if recorder.Code != http.StatusConflict || answer.Code != errCodeHostingReachEntry || answer.Reason != c.reason ||
				answer.Vars["port"] != c.port || answer.Vars["holder"] != c.holder || answer.Error != hostingActivationRefused {
				t.Fatalf("answer = %d %s", recorder.Code, recorder.Body.String())
			}
			// Neither the Agent's sentence nor an unknown holder reaches the answer.
			for _, no := range []string{c.sandbox.Detail, "someone"} {
				if strings.Contains(recorder.Body.String(), no) {
					t.Fatalf("the answer carries %q: %s", no, recorder.Body.String())
				}
			}
			// The previous configuration is in force, by the same steps as
			// every restored activation failure.
			state := hostingTestState(t, panel, domainID)
			if state.ProjectType != "static" || state.AppPort.Valid {
				t.Fatalf("state after the refusal = %#v, want the previous static site", state)
			}
			assertHostingCalls(t, agent, []hostingAgentCall{
				{Method: "apply-app"},
				{Method: "remove-app"},
				{Method: "apply-vhost", ProjectType: "static"},
			})
		})
	}
}

// Fix round 7 (review 8B, M3): a Node.js site whose PORT CHANGE is refused by
// the reach entry. The previous unit is applied again (the restore's trigger
// "create" puts the earlier port's entry in place again), the earlier
// program keeps its port, and the answer is HOSTING_REACH_ENTRY.
func TestHostingPortChangeRefusedByReachKeepsTheEarlierProgramOnItsPort(t *testing.T) {
	panel, domainID := newDomainAliasFixture(t)
	resetHostingTestState(t, panel, domainID, "node")
	var ports []int
	agent := &hostingTestAgent{}
	agent.applyApp = func(req *transport.AppApplyRequest, resp *transport.AppApplyResponse) error {
		ports = append(ports, req.Port)
		if req.Port == 3200 {
			return refuseReach(transport.NodeSandboxResult{Reason: "reach_entry", Detail: reachRefusedSentence})(req, resp)
		}
		return nil
	}
	attachHostingTestAgent(t, panel, agent)

	recorder, answer := saveNodeHosting(t, panel, domainID)
	if recorder.Code != http.StatusConflict || answer.Code != errCodeHostingReachEntry || answer.Error != hostingActivationRefused {
		t.Fatalf("answer = %d %s", recorder.Code, recorder.Body.String())
	}
	if strings.Contains(recorder.Body.String(), reachRefusedSentence) {
		t.Fatalf("the answer carries the Agent's sentence: %s", recorder.Body.String())
	}
	// The new port was asked for once; the earlier unit, on the earlier
	// port, was applied again.
	if len(ports) != 2 || ports[0] != 3200 || ports[1] != 3100 {
		t.Fatalf("ports of the unit's applications = %v, want [3200 3100]", ports)
	}
	state := hostingTestState(t, panel, domainID)
	if state.ProjectType != "node" || !state.AppPort.Valid || state.AppPort.Int64 != 3100 {
		t.Fatalf("state after the refusal = %#v, want the earlier Node.js site on 3100", state)
	}
	assertHostingCalls(t, agent, []hostingAgentCall{
		{Method: "apply-app"},
		{Method: "apply-app"},
		{Method: "apply-vhost", ProjectType: "node"},
	})
}

func TestHostingTransitionCarriesTheReachRefusalTyped(t *testing.T) {
	panel, domainID := newDomainAliasFixture(t)
	resetHostingTestState(t, panel, domainID, "static")
	agent := &hostingTestAgent{applyApp: refuseReach(transport.NodeSandboxResult{Reason: "reach_entry", Detail: reachRefusedSentence})}
	attachHostingTestAgent(t, panel, agent)

	_, err := panel.transitionHosting(context.Background(), domainID, nodeHostingRequest())
	var refused *appReachRefusedError
	if !errors.Is(err, errHostingActivation) || !errors.As(err, &refused) {
		t.Fatalf("transition error = %v, want a restored activation failure carrying the reach refusal", err)
	}
	// The text every caller logged before is unchanged.
	if refused.Error() != "apply application unit rejected: "+reachRefusedSentence {
		t.Fatalf("refusal text = %q", refused.Error())
	}
}

// Another refusal of the Agent keeps its uncoded answer, and a reach refusal
// whose restore did not finish is not said as restored (no code).
func TestHostingSaveGivesTheReachCodeOnlyForARestoredReachRefusal(t *testing.T) {
	t.Run("another refusal", func(t *testing.T) {
		panel, domainID := newDomainAliasFixture(t)
		resetHostingTestState(t, panel, domainID, "static")
		agent := &hostingTestAgent{applyApp: func(_ *transport.AppApplyRequest, resp *transport.AppApplyResponse) error {
			resp.Error = "injected start failure"
			return nil
		}}
		attachHostingTestAgent(t, panel, agent)
		recorder, answer := saveNodeHosting(t, panel, domainID)
		if recorder.Code != http.StatusConflict || answer.Code != "" || answer.Error != hostingActivationRefused {
			t.Fatalf("answer = %d %s", recorder.Code, recorder.Body.String())
		}
	})
	t.Run("the restore did not finish", func(t *testing.T) {
		panel, domainID := newDomainAliasFixture(t)
		resetHostingTestState(t, panel, domainID, "static")
		agent := &hostingTestAgent{
			applyApp: refuseReach(transport.NodeSandboxResult{Reason: "reach_entry", Detail: reachRefusedSentence}),
			removeApp: func(_ *transport.AppControlRequest, resp *transport.AppApplyResponse) error {
				resp.Error = "injected remove failure"
				return nil
			},
		}
		attachHostingTestAgent(t, panel, agent)
		recorder, answer := saveNodeHosting(t, panel, domainID)
		if answer.Code == errCodeHostingReachEntry || recorder.Code == http.StatusConflict {
			t.Fatalf("an unfinished restore was answered as restored: %d %s", recorder.Code, recorder.Body.String())
		}
	})
}
