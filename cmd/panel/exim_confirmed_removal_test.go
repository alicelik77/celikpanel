package main

import (
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/transport"
)

// The ruling on the first setup's removal of Exim (19 December 2026): the
// packages the Agent takes along on the owner's confirmation are the Agent's
// answer; the Panel passes the confirmed set through unchanged and adds none.
// Panel onaylı kümeyi değiştirmeden geçirir; genişletemez.

func TestRemovalSimulationNamesWhatGoesOnTheConfirmation(t *testing.T) {
	collateral := func(names ...string) []transport.PackageRemovalCollateral {
		out := []transport.PackageRemovalCollateral{}
		for _, name := range names {
			out = append(out, transport.PackageRemovalCollateral{Package: name, Reason: "reverse_dependency"})
		}
		return out
	}
	for name, test := range map[string]struct {
		preview                   transport.ServiceRemovalPreviewResponse
		confirm                   []string
		refuses, refusesConfirmed bool
	}{
		"Debian's bsd-mailx": {
			preview: transport.ServiceRemovalPreviewResponse{State: "checked", Collateral: collateral("bsd-mailx"), ConfirmRemovals: []string{"bsd-mailx"}},
			confirm: []string{"bsd-mailx"}, refuses: true, refusesConfirmed: false,
		},
		"another package too": {
			preview: transport.ServiceRemovalPreviewResponse{State: "checked", Collateral: collateral("bsd-mailx", "mailutils"), ConfirmRemovals: []string{"bsd-mailx"}},
			confirm: []string{"bsd-mailx"}, refuses: true, refusesConfirmed: true,
		},
		// A name the Agent did not put in Collateral is not taken along.
		"a name outside the collateral": {
			preview: transport.ServiceRemovalPreviewResponse{State: "checked", Collateral: collateral(), ConfirmRemovals: []string{"nginx"}},
			confirm: []string{}, refuses: false, refusesConfirmed: false,
		},
		"busy": {
			preview: transport.ServiceRemovalPreviewResponse{State: "busy", ConfirmRemovals: []string{"bsd-mailx"}},
			confirm: []string{}, refuses: false, refusesConfirmed: false,
		},
		"nothing else": {
			preview: transport.ServiceRemovalPreviewResponse{State: "checked"},
			confirm: []string{}, refuses: false, refusesConfirmed: false,
		},
	} {
		simulation := removalSimulationFrom(core.EximServiceID, test.preview, nil)
		if !reflect.DeepEqual(simulation.ConfirmRemovals, test.confirm) || simulation.Refuses != test.refuses || simulation.RefusesConfirmed != test.refusesConfirmed {
			t.Fatalf("%s: simulation %+v", name, simulation)
		}
		encoded, err := json.Marshal(simulation)
		if err != nil || !strings.Contains(string(encoded), `"confirm_removals":[`) || !strings.Contains(string(encoded), `"refuses_confirmed":`) {
			t.Fatalf("%s: the dialog reads %s (%v)", name, encoded, err)
		}
	}
}

func TestEximUninstallPassesTheConfirmedSetThroughUnchanged(t *testing.T) {
	f := newServiceOperationTestFixture(t)
	f.agent.installed[core.EximServiceID] = true
	f.agent.uninstallAnswer = func(id string, resp *transport.UninstallServiceResponse) {
		resp.Detail = "removed exim4-base, exim4-config, exim4-daemon-light, bsd-mailx; bsd-mailx went with it on the owner's confirmation"
		resp.RemovedWithConfirmation = []string{"bsd-mailx"}
		resp.RemovedPackages = []string{"exim4-base", "exim4-config", "exim4-daemon-light", "bsd-mailx", "liblockfile1"}
	}
	recorder := postServiceUninstall(t, f, `{"service_id":"exim","confirmed_removals":["bsd-mailx"]}`)
	everything := `"removed_packages":["exim4-base","exim4-config","exim4-daemon-light","bsd-mailx","liblockfile1"]`
	if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), `"removed_with_confirmation":["bsd-mailx"]`) ||
		!strings.Contains(recorder.Body.String(), everything) {
		t.Fatalf("confirmed: %d %s", recorder.Code, recorder.Body.String())
	}
	f.agent.mu.Lock()
	requests := append([]transport.InstallServiceRequest{}, f.agent.uninstallRequests...)
	f.agent.mu.Unlock()
	if len(requests) != 1 || !reflect.DeepEqual(requests[0].ConfirmedRemovals, []string{"bsd-mailx"}) {
		t.Fatalf("the Agent received %+v", requests)
	}
	var details string
	if err := f.panel.db.GetDB().QueryRow(`SELECT COALESCE(details, '') FROM audit_logs WHERE action = 'service.uninstall:exim' ORDER BY id DESC LIMIT 1`).Scan(&details); err != nil {
		t.Fatal(err)
	}
	// The change history names every package the removal took, as the Agent answered.
	if !strings.Contains(details, `"removed_with_confirmation":["bsd-mailx"]`) || !strings.Contains(details, everything) {
		t.Fatalf("audit details %s", details)
	}

	// Without a confirmation the Agent is asked for none; the Panel adds none.
	f.agent.installed[core.EximServiceID] = true
	f.agent.uninstallAnswer = nil
	recorder = postServiceUninstall(t, f, `{"service_id":"exim"}`)
	if recorder.Code != http.StatusOK {
		t.Fatalf("unconfirmed: %d %s", recorder.Code, recorder.Body.String())
	}
	f.agent.mu.Lock()
	requests = append([]transport.InstallServiceRequest{}, f.agent.uninstallRequests...)
	f.agent.mu.Unlock()
	if len(requests) != 2 || requests[1].ConfirmedRemovals != nil {
		t.Fatalf("the Agent received %+v", requests)
	}

	// More names than any removal takes along: refused before the Agent.
	recorder = postServiceUninstall(t, f, `{"service_id":"exim","confirmed_removals":["a","b","c","d","e","f","g","h","i"]}`)
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("too many: %d %s", recorder.Code, recorder.Body.String())
	}
	f.agent.mu.Lock()
	defer f.agent.mu.Unlock()
	if len(f.agent.uninstallRequests) != 2 {
		t.Fatalf("the Agent was asked: %+v", f.agent.uninstallRequests)
	}
}

// The Agent's refusal of a set that is not its own reaches the screen typed.
func TestUninstallRefusalCodeCarriesNotConfirmable(t *testing.T) {
	code, _, ok := uninstallRefusalCode(transport.UninstallServiceResponse{ErrorCode: errCodeRemovalNotConfirmable, Error: "this removal takes no package along on a confirmation; nothing was changed"})
	if !ok || code != "REMOVAL_NOT_CONFIRMABLE" {
		t.Fatalf("code %q ok %t", code, ok)
	}
}
