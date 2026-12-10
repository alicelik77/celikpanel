package main

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// TestReachControlStartsWriteTheEntryFirst (fix round, decision D-1): a
// program started through a control path - a Node.js site's start or
// restart, a service app's, a runtime app's - gets its reach entry before
// systemctl starts it, exactly as the paths that write its unit (a unit
// written to stay stopped may lack it, review L-S5). An entry that cannot be
// written stops the start with reach_entry and the Agent's reason; a stop
// writes nothing.
func TestReachControlStartsWriteTheEntryFirst(t *testing.T) {
	type entry struct {
		account string
		uid     int
		ports   string
	}
	var entries []entry
	refuse := errors.New("port 30010 is in use by the system administrator's account (root) on this server, so it was not given to this program")
	refusing := false
	savedEnsure, savedName := reachEnsurePorts, reachLookupName
	t.Cleanup(func() { reachEnsurePorts, reachLookupName = savedEnsure, savedName })
	reachEnsurePorts = func(a reachAccount, ports ...int) error {
		list := []string{}
		for _, p := range ports {
			list = append(list, strconv.Itoa(p))
		}
		entries = append(entries, entry{a.Name, a.UID, strings.Join(list, ",")})
		if refusing {
			return refuse
		}
		return nil
	}
	reachLookupName = func(name string) (reachAccount, error) { return reachAccount{Name: name, UID: 1012}, nil }

	// A runtime app: its unit is written first (the render writes its entry).
	host := useRuntimeAppHost(t)
	var render transport.RuntimeAppRenderResponse
	_ = (&Agent{}).RuntimeAppRenderV1(&transport.RuntimeAppRenderRequest{OperationID: "op-runtime-d1", Target: runtimeTarget, Spec: runtimeSpec()}, &render)
	if !render.Done {
		t.Fatalf("render: %+v", render)
	}
	entries, host.systemctl, refusing = nil, nil, true
	var step transport.RuntimeAppStepResponse
	_ = (&Agent{}).RuntimeAppControlV1(&transport.RuntimeAppControlRequest{Target: runtimeTarget, Action: "start", Port: 30010}, &step)
	if step.Done || step.Reason != "reach_entry" || !strings.Contains(step.Error, "in use by") || strings.Contains(strings.Join(host.systemctl, "\n"), "restart celikrt-12") {
		t.Fatalf("runtime app started without its entry: %+v %v", step, host.systemctl)
	}
	if len(entries) != 1 || entries[0].uid != 1500 || entries[0].ports != "30010" {
		t.Fatalf("runtime app entry: %+v", entries)
	}
	entries, host.systemctl, refusing = nil, nil, false
	for _, action := range []string{"restart", "start"} {
		step = transport.RuntimeAppStepResponse{}
		_ = (&Agent{}).RuntimeAppControlV1(&transport.RuntimeAppControlRequest{Target: runtimeTarget, Action: action, Port: 30010}, &step)
		if !step.Done {
			t.Fatalf("runtime app %s: %+v", action, step)
		}
	}
	if len(entries) != 2 {
		t.Fatalf("each start and restart writes the entry: %+v", entries)
	}
	entries = nil
	step = transport.RuntimeAppStepResponse{}
	_ = (&Agent{}).RuntimeAppControlV1(&transport.RuntimeAppControlRequest{Target: runtimeTarget, Action: "stop", Port: 30010}, &step)
	if len(entries) != 0 {
		t.Fatalf("a stop wrote an entry: %+v", entries)
	}

	// A service app with its second port.
	svc := useServiceAppHost(t)
	target := transport.ServiceAppTarget{InstallID: 5, SiteID: 9, SubscriptionID: 3, DomainID: 7, Domain: "flows.example.com", AppID: "n8n"}
	path, err := serviceAppUnitPath(5)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("# the unit\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	entries, refusing = nil, true
	var svcStep transport.ServiceAppStepResponse
	_ = (&Agent{}).ServiceAppControlV1(&transport.ServiceAppControlRequest{Target: target, Action: "start", Port: 21000, AuxPort: 21001}, &svcStep)
	if svcStep.Done || svcStep.Reason != "reach_entry" || len(svc.systemctl) != 0 {
		t.Fatalf("service app started without its entry: %+v %v", svcStep, svc.systemctl)
	}
	if len(entries) != 1 || entries[0].account != "flows_example_com" || entries[0].ports != "21000,21001" {
		t.Fatalf("service app entry: %+v", entries)
	}
	entries, refusing = nil, false
	svcStep = transport.ServiceAppStepResponse{}
	_ = (&Agent{}).ServiceAppControlV1(&transport.ServiceAppControlRequest{Target: target, Action: "restart", Port: 21000, AuxPort: 21001}, &svcStep)
	if !svcStep.Done || len(entries) != 1 || !strings.Contains(strings.Join(svc.systemctl, "\n"), "restart celiksvc-5") {
		t.Fatalf("service app restart: %+v %+v %v", svcStep, entries, svc.systemctl)
	}

	// A Node.js site's program: refused before systemctl runs.
	var ctl []string
	savedCtl := appUnitSystemctl
	t.Cleanup(func() { appUnitSystemctl = savedCtl })
	appUnitSystemctl = func(args ...string) ([]byte, error) {
		ctl = append(ctl, strings.Join(args, " "))
		return nil, nil
	}
	entries, refusing = nil, true
	var node AppApplyResponse
	_ = (&Agent{}).ControlAppUnit(&AppControlRequest{SiteID: 4, Action: "restart", RunAsUser: "shop_test", Port: 3001}, &node)
	if node.Error == "" || strings.Contains(node.Error, "reach_entry") || node.Sandbox == nil || node.Sandbox.Reason != "reach_entry" || node.Unit != "" {
		t.Fatalf("a Node.js program restarted without its entry: %+v", node)
	}
	if len(entries) != 1 || entries[0].account != "shop_test" || entries[0].ports != "3001" {
		t.Fatalf("Node.js entry: %+v", entries)
	}
}

// TestReachControlStartWithoutPortReadsTheUnit (third fix round, N-S6): the
// panel sends a start without account and port when it cannot read its
// record; the Agent takes both from the unit it wrote for the program and
// ensures the entry from them (the last assignment of each, as systemd
// reads it). Only when neither is known does the start go ahead as before.
func TestReachControlStartWithoutPortReadsTheUnit(t *testing.T) {
	type entry struct {
		account string
		ports   string
	}
	var entries []entry
	savedEnsure, savedName, savedDir, savedCtl := reachEnsurePorts, reachLookupName, appUnitDirOverride, appUnitSystemctl
	t.Cleanup(func() {
		reachEnsurePorts, reachLookupName, appUnitDirOverride, appUnitSystemctl = savedEnsure, savedName, savedDir, savedCtl
	})
	// Refused, so the test never reaches the real systemctl start.
	reachEnsurePorts = func(a reachAccount, ports ...int) error {
		list := []string{}
		for _, p := range ports {
			list = append(list, strconv.Itoa(p))
		}
		entries = append(entries, entry{a.Name, strings.Join(list, ",")})
		return errors.New("refused in the test")
	}
	reachLookupName = func(name string) (reachAccount, error) { return reachAccount{Name: name, UID: 1012}, nil }
	appUnitSystemctl = func(args ...string) ([]byte, error) { return nil, nil }
	appUnitDirOverride = t.TempDir()
	unit := "[Unit]\nDescription=CelikPanel app: shop.test\n\n[Service]\nUser=www-data\nUser=shop_test\nGroup=shop_test\nEnvironment=PORT=3000\nEnvironment=PORT=3002\nEnvironment=HOST=127.0.0.1\n"
	if err := os.WriteFile(filepath.Join(appUnitDirOverride, "celikapp-6.service"), []byte(unit), 0o644); err != nil {
		t.Fatal(err)
	}
	var resp AppApplyResponse
	_ = (&Agent{}).ControlAppUnit(&AppControlRequest{SiteID: 6, Action: "start"}, &resp)
	if len(entries) != 1 || entries[0].account != "shop_test" || entries[0].ports != "3002" || resp.Sandbox == nil || resp.Sandbox.Reason != "reach_entry" {
		t.Fatalf("the start without a port did not take the unit's: %+v %+v", entries, resp)
	}
	// The request's account wins when it has one; the port is the unit's.
	entries = nil
	_ = (&Agent{}).ControlAppUnit(&AppControlRequest{SiteID: 6, Action: "restart", RunAsUser: "shop_test"}, &AppApplyResponse{})
	if len(entries) != 1 || entries[0].ports != "3002" {
		t.Fatalf("%+v", entries)
	}
	if account, port := appUnitReachFacts("celikapp-7"); account != "" || port != 0 {
		t.Fatalf("a unit that is not there: %q %d", account, port)
	}
}
