package main

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/panellisten"
)

// Slice S4 (13 December 2026, D-050): the PHP database tools are no longer
// installed new, and an installed copy keeps its way. Test values only.

// ---- decision 1: not offered for a new install ----

func TestS4PHPToolsAreNotInstalledNewEvenWithEverythingTheyNeed(t *testing.T) {
	for _, id := range []string{"phpmyadmin", "phppgadmin"} {
		t.Run(id, func(t *testing.T) {
			fixture := newServiceOperationTestFixture(t)
			// Everything the tool used to need is there: only the decision refuses.
			seedInstalledServices(fixture.agent, "nginx", "php-fpm", "mariadb", "postgresql")
			result, failure := fixture.panel.runServiceInstall(context.Background(), serviceInstallRequest{ServiceID: id}, func(string) error { return nil })
			if failure == nil || result["success"] != false {
				t.Fatalf("result=%v failure=%+v", result, failure)
			}
			if installedForTest(fixture.agent, id) {
				t.Fatalf("%s reached the mutating install", id)
			}
		})
	}
}

func TestS4ComponentsListsThePHPToolsAsReplacedAndKeepsAnInstalledCopy(t *testing.T) {
	view := func(observations []serviceObservation, id string) ManagedServiceResponse {
		t.Helper()
		for _, service := range catalogView(observations, "apt") {
			if service.ID == id {
				return service
			}
		}
		t.Fatalf("%s is not listed", id)
		return ManagedServiceResponse{}
	}
	engines := []serviceObservation{bundleRunning("nginx"), bundleRunning("php-fpm"), bundleRunning("mariadb"), bundleRunning("postgresql")}
	for _, id := range []string{"phpmyadmin", "phppgadmin"} {
		missing := view(append(engines, serviceObservation{ID: id, IsInstalled: false}), id)
		if !missing.NotOffered || missing.NotOfferedKind != core.ManagedServiceInstallBlockIntegration || missing.NotOfferedReason != core.PHPDBToolReplacedReason {
			t.Fatalf("%s missing: %+v", id, missing)
		}
		installed := view(append(engines, serviceObservation{ID: id, IsInstalled: true, Status: "installed"}), id)
		if installed.NotOffered || !installed.Installed() || !slices.Equal(installed.Ports, []string{"1924/tcp"}) {
			t.Fatalf("%s installed: not offered %v, installed %v, ports %v", id, installed.NotOffered, installed.Installed(), installed.Ports)
		}
	}
}

// An existing server keeps port 1924 for its installed tool's door.
func TestS4AnExistingServerKeepsPort1924ForItsInstalledTool(t *testing.T) {
	t.Setenv("CELIKPANEL_LISTEN", ":1923")
	for _, tool := range []string{"phpmyadmin", "phppgadmin"} {
		agent := &firewallSyncTestAgent{status: FirewallStatusResp{Enabled: true, EngineAvailable: true}, installed: []string{"nginx", tool}}
		panel := &Panel{}
		attachFirewallSyncTestAgent(t, panel, agent)
		panel.dbTools.listener.started, panel.dbTools.listener.state = true, dbToolsStateListening
		tcp, _, err := panel.desiredFirewallPorts()
		if err != nil || !slices.Contains(tcp, panellisten.DBToolsPort) {
			t.Fatalf("%s installed: 1924 not desired: %v %v", tool, tcp, err)
		}
	}
}

// A draft saved before S4 that names a PHP tool keeps loading; setup neither
// installs it nor waits for it, and an installed copy is left as it is.
func TestS4SetupNeverInstallsAPHPToolASavedDraftNames(t *testing.T) {
	f, state := setupOperationFixture(t)
	plan := customSetupPlanForTest(t, f, state, "nginx", "phpmyadmin", "phppgadmin")
	if !plan.CanStart {
		t.Fatalf("a saved draft naming a replaced tool is blocked: %v", plan.Blockers)
	}
	for _, step := range plan.Steps {
		if serverSetupReplacedComponent(step.Target) {
			t.Fatalf("setup installs %s: %+v", step.Target, step)
		}
	}
	for _, component := range plan.Components {
		if serverSetupReplacedComponent(component.ID) {
			t.Fatalf("setup lists %s as something it prepares", component.ID)
		}
	}

	g, kept := setupOperationFixture(t)
	seedInstalledServices(g.agent, "nginx", "php-fpm", "mariadb", "phpmyadmin")
	existing := customSetupPlanForTest(t, g, kept, "nginx", "phpmyadmin")
	if !existing.CanStart {
		t.Fatalf("an installed tool blocks setup: %v", existing.Blockers)
	}
	for _, step := range existing.Steps {
		if serverSetupReplacedComponent(step.Target) || strings.Contains(step.Kind, "remove") {
			t.Fatalf("setup touches the installed tool: %+v", step)
		}
	}
	if g.agent.installCalls.Load() != 0 {
		t.Fatal("the review installed something")
	}
	host := core.ManagedServiceHostProfile{PackageFamily: "apt", DistroFamily: "debian", ServiceManager: "systemd", DistroID: "debian", VersionID: "13", Architecture: "amd64"}
	catalog := buildServerSetupComponentCatalogFrom(serverSetupCatalogInputs{Host: host, InventoryReady: true, DNSState: &dnsEngineDBState{}})
	for _, choice := range catalog.Components {
		if serverSetupReplacedComponent(choice.ID) {
			t.Fatalf("the wizard offers %s", choice.ID)
		}
	}
	if slices.ContainsFunc(serverSetupSelectableComponents, serverSetupReplacedComponent) {
		t.Fatal("a replaced tool is a setup choice")
	}
}
