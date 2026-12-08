package main

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/transport"
)

// R3a second fix round (N-B1, 3 Dec 2026): a configuration an earlier build
// of this release wrote still listens at the published path (a lab server).
// The pool page reads it, the state read gives a line (never an error page),
// and Apply writes it anew; the running service is restarted once, because
// its new listening folder is made only at a start (the unit's prepare step).
func TestAConfigurationFromAnEarlierBuildIsAStateLineAndApplyWritesItAnew(t *testing.T) {
	h := fakePerSitePHPHost(t)
	request := perSitePHPFixtureRequest()
	if err := writePerSitePHPService(context.Background(), request); err != nil {
		t.Fatal(err)
	}
	newListen := "listen = " + services.PerSitePHPListenPath(12) + "\n"
	earlierListen := "listen = " + services.PerSitePHPSocketPath(12) + "\n"
	// The earlier build's text, as its writer wrote and recorded it.
	if err := os.Remove(h.configFile()); err != nil {
		t.Fatal(err)
	}
	file := services.PerSitePHPConfigFileForService(transport.SitePoolRequest{
		SiteID: 12, Username: request.Username, PHPVersion: request.Version, Operation: transport.SitePoolOperationCreate,
	}, request.Home, 1005)
	if !strings.Contains(file.Body, newListen) {
		t.Fatalf("this release's text does not listen in the account's folder:\n%s", file.Body)
	}
	file.Body = strings.Replace(file.Body, newListen, earlierListen, 1)
	result, err := services.ApplyManagedSiteFile(file, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	recordPerSitePHPLedger(h.configFile(), perSitePHPConfigLedgerKind, result.RenderSHA256)
	if !services.PerSitePHPConfigListensEarlier(12) {
		t.Fatal("the earlier text is not recognised")
	}
	// The pool page reads it (no error page).
	if config, err := services.NewPHPPoolManager().GetPerSitePoolConfig(12); err != nil || config.Listen != services.PerSitePHPSocketPath(12) {
		t.Fatalf("pool page read: %+v %v", config, err)
	}

	// The state read's line.
	harness := appUnitSystemctl
	oldUID := perSitePHPAccountUID
	t.Cleanup(func() { perSitePHPAccountUID = oldUID })
	perSitePHPAccountUID = func(string) int { return 1005 }
	readStates := func() transport.SitePHPServiceState {
		t.Helper()
		appUnitSystemctl = func(args ...string) ([]byte, error) {
			return []byte("Id=celikphp-12.service\nActiveState=active\nUnitFileState=enabled\nUser=shop_example_com\n"), nil
		}
		defer func() { appUnitSystemctl = harness }()
		states, err := readPerSitePHPServiceStates()
		if err != nil || len(states) != 1 {
			t.Fatalf("states %+v %v", states, err)
		}
		return states[0]
	}
	if state := readStates(); !state.ListensEarlier || state.SocketUnsafe != "" {
		t.Fatalf("state %+v", state)
	}

	// Apply (the same version again) on the running service.
	h.active, h.unitFileState, h.order = "active", "enabled", nil
	request.KeepOwnerFiles = true
	if _, err := writePerSitePHPServiceKeeping(context.Background(), request); err != nil {
		t.Fatal(err)
	}
	config, err := os.ReadFile(h.configFile())
	if err != nil || !strings.Contains(string(config), "\n[site12]\n"+newListen) {
		t.Fatalf("Apply did not write the file anew: %v\n%s", err, config)
	}
	restarted, reloaded := false, false
	for _, step := range h.order {
		restarted = restarted || step == "systemctl restart celikphp-12.service"
		reloaded = reloaded || step == "systemctl reload celikphp-12.service"
	}
	if !restarted || reloaded {
		t.Fatalf("a running service from the earlier text is restarted once, not reloaded: %q", h.order)
	}
	if state := readStates(); state.ListensEarlier {
		t.Fatalf("the line stays after Apply: %+v", state)
	}
	// A further Apply of an unchanged file restarts and reloads nothing.
	h.order = nil
	if _, err := writePerSitePHPServiceKeeping(context.Background(), request); err != nil {
		t.Fatal(err)
	}
	for _, step := range h.order {
		if step == "systemctl restart celikphp-12.service" || step == "systemctl reload celikphp-12.service" {
			t.Fatalf("an unchanged file restarted or reloaded the service: %q", h.order)
		}
	}
}
