package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/siteruntime"
	"github.com/alicelik/celikpanel/internal/sitesandbox"
	"github.com/alicelik/celikpanel/internal/transport"
)

// D-049 (5 Dec 2026): the Agent takes "compiles code while it runs" from the
// spec for an uploaded program only, renders the unit without
// MemoryDenyWriteExecute=yes (with the comment and marker lines), and its
// status read reports the loaded unit's value so the screen can say whether
// the running unit follows the record.

func TestRuntimeAppUnitParamsTakeTheJITFlagOnlyForAProgram(t *testing.T) {
	useRuntimeAppHost(t)
	spec := runtimeSpec()
	spec.WriteExecute = true
	layout, err := siteruntime.LayoutFor(runtimeTarget.SubscriptionID, runtimeTarget.DomainID)
	if err != nil {
		t.Fatal(err)
	}
	account := serviceAppAccount{Name: "shop_example_com", Group: "shop_example_com", UID: 1500, GID: 1500}
	caps := sitesandbox.Caps{SystemdVersion: 257, BPFFramework: true, CgroupV2: true, NFTSocketCgroup: true}
	program, err := runtimeAppUnitParams(runtimeAppContext{kind: siteruntime.KindProgram, account: account, layout: layout}, runtimeTarget, spec, caps)
	if err != nil || !program.WriteExecute || !program.Profile().WriteExecute {
		t.Fatalf("the program kind did not take the flag: %+v %v", program, err)
	}
	python, err := runtimeAppUnitParams(runtimeAppContext{kind: siteruntime.KindPython, account: account, layout: layout}, runtimeTarget, spec, caps)
	if err != nil || python.WriteExecute || python.Profile().WriteExecute {
		t.Fatalf("a Python app took the flag: %+v %v", python, err)
	}
	spec.WriteExecute = false
	if off, _ := runtimeAppUnitParams(runtimeAppContext{kind: siteruntime.KindProgram, account: account, layout: layout}, runtimeTarget, spec, caps); off.WriteExecute {
		t.Fatal("the flag appeared without the spec")
	}
}

func TestRuntimeAppRenderWithJITLeavesOutTheLineAndSaysWhy(t *testing.T) {
	useRuntimeAppHost(t)
	spec := runtimeSpec()
	spec.WriteExecute = true
	var resp transport.RuntimeAppRenderResponse
	if err := (&Agent{}).RuntimeAppRenderV1(&transport.RuntimeAppRenderRequest{OperationID: "op-jit-1", Target: runtimeTarget, Spec: spec}, &resp); err != nil || !resp.Done {
		t.Fatalf("render: %+v %v", resp, err)
	}
	raw, err := os.ReadFile(filepath.Join(appUnitDirOverride, "celikrt-12.service"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	if strings.Contains(text, "MemoryDenyWriteExecute=yes") || !strings.Contains(text, siteruntime.WriteExecuteComment+"\n") ||
		!strings.Contains(text, siteruntime.WriteExecuteMarker+"\n") ||
		!strings.Contains(text, "ProcSubset=pid\n") || !strings.Contains(text, "NoExecPaths=/\n") {
		t.Fatalf("the JIT unit is not the program unit without the one line:\n%s", text)
	}
}

// A Panel out of step that sends the flag for a Python app: the Agent's
// render does not take it (the target's kind decides, never the flag), so
// the ordinary Python unit is written, byte for byte the unit without the
// flag, with no marker. Render alone, through RuntimeAppRenderV1.
func TestRuntimeAppRenderIgnoresTheJITFlagForAPythonTarget(t *testing.T) {
	h := usePythonHost(t)
	h.venvs["venv-4"] = true
	render := func(op string, flag bool) string {
		spec := pythonSpec()
		spec.Python.Venv = 4
		spec.WriteExecute = flag
		var resp transport.RuntimeAppRenderResponse
		if err := (&Agent{}).RuntimeAppRenderV1(&transport.RuntimeAppRenderRequest{OperationID: op, Target: pythonTarget, Spec: spec}, &resp); err != nil || !resp.Done {
			t.Fatalf("render (flag %v): %+v %v", flag, resp, err)
		}
		raw, err := os.ReadFile(filepath.Join(appUnitDirOverride, "celikrt-12.service"))
		if err != nil {
			t.Fatal(err)
		}
		return string(raw)
	}
	plain := render("op-jit-py-1", false)
	flagged := render("op-jit-py-2", true)
	if flagged != plain || strings.Contains(flagged, siteruntime.WriteExecuteMarker) || strings.Contains(flagged, siteruntime.WriteExecuteComment) ||
		siteruntime.UnitKind(flagged) != siteruntime.KindPython {
		t.Fatalf("the flag reached a Python unit:\n%s", flagged)
	}
}

// The status read says whether the file CelikPanel wrote leaves the line
// out, only for a loaded unit with nothing waiting for a reload, so the
// card can tell the owner's own setting from a deploy still to come.
func TestRuntimeAppStatusReadsWhetherTheFileLeavesTheLineOut(t *testing.T) {
	host := useRuntimeAppHost(t)
	spec := runtimeSpec()
	spec.WriteExecute = true
	var render transport.RuntimeAppRenderResponse
	if err := (&Agent{}).RuntimeAppRenderV1(&transport.RuntimeAppRenderRequest{OperationID: "op-jit-2", Target: runtimeTarget, Spec: spec}, &render); err != nil || !render.Done {
		t.Fatalf("render: %+v %v", render, err)
	}
	read := func() transport.RuntimeAppStatusResponse {
		var resp transport.RuntimeAppStatusResponse
		if err := (&Agent{}).RuntimeAppStatusV1(&transport.RuntimeAppStatusRequest{Target: runtimeTarget, Spec: spec}, &resp); err != nil {
			t.Fatal(err)
		}
		return resp
	}
	host.show = "LoadState=loaded\nActiveState=active\nSubState=running\nUnitFileState=enabled\nResult=success\nNRestarts=0\nMemoryDenyWriteExecute=yes\nNeedDaemonReload=no\n"
	if got := read(); !got.UnitWriteExecute || got.UnitDeniesWriteExecute || got.MemoryDenyWriteExecute != "yes" {
		t.Fatalf("the owner's own setting cannot be told: %+v", got)
	}
	host.show = strings.Replace(host.show, "NeedDaemonReload=no", "NeedDaemonReload=yes", 1)
	if read().UnitWriteExecute {
		t.Fatal("a file systemd has not loaded yet was read as the loaded one")
	}
	host.show = "LoadState=not-found\nActiveState=inactive\n"
	if read().UnitWriteExecute {
		t.Fatal("a unit systemd has not loaded reported the file")
	}
	// The switch-off file keeps the line.
	spec.WriteExecute = false
	render = transport.RuntimeAppRenderResponse{}
	if err := (&Agent{}).RuntimeAppRenderV1(&transport.RuntimeAppRenderRequest{OperationID: "op-jit-3", Target: runtimeTarget, Spec: spec}, &render); err != nil || !render.Done {
		t.Fatalf("render: %+v %v", render, err)
	}
	host.show = "LoadState=loaded\nActiveState=active\nMemoryDenyWriteExecute=yes\nNeedDaemonReload=no\n"
	if got := read(); got.UnitWriteExecute || !got.UnitDeniesWriteExecute {
		t.Fatalf("a file with the line was not read as having it: %+v", got)
	}
	// Fix round 2, F4: the file has the line and systemd shows none (the
	// owner's own setting turned it off): the read says the file has it, so
	// the card can tell that from a deploy still to come; not for a file
	// systemd has not loaded yet, nor for a unit it has not loaded.
	host.show = "LoadState=loaded\nActiveState=active\nMemoryDenyWriteExecute=no\nNeedDaemonReload=no\n"
	if got := read(); !got.UnitDeniesWriteExecute || got.MemoryDenyWriteExecute != "no" {
		t.Fatalf("the owner's own setting turning it off cannot be told: %+v", got)
	}
	host.show = strings.Replace(host.show, "NeedDaemonReload=no", "NeedDaemonReload=yes", 1)
	if read().UnitDeniesWriteExecute {
		t.Fatal("a file systemd has not loaded yet was read as the loaded one")
	}
	host.show = "LoadState=not-found\nActiveState=inactive\n"
	if read().UnitDeniesWriteExecute {
		t.Fatal("a unit systemd has not loaded reported the file")
	}
}

func TestRuntimeAppStatusReportsTheLoadedWriteExecuteValue(t *testing.T) {
	host := useRuntimeAppHost(t)
	read := func() transport.RuntimeAppStatusResponse {
		var resp transport.RuntimeAppStatusResponse
		if err := (&Agent{}).RuntimeAppStatusV1(&transport.RuntimeAppStatusRequest{Target: runtimeTarget, Spec: runtimeSpec()}, &resp); err != nil {
			t.Fatal(err)
		}
		return resp
	}
	host.show = "LoadState=loaded\nActiveState=inactive\nSubState=dead\nUnitFileState=enabled\nResult=success\nNRestarts=0\nMemoryDenyWriteExecute=no\n"
	if got := read().MemoryDenyWriteExecute; got != "no" {
		t.Fatalf("loaded no: %q", got)
	}
	host.show = strings.Replace(host.show, "MemoryDenyWriteExecute=no", "MemoryDenyWriteExecute=yes", 1)
	if got := read().MemoryDenyWriteExecute; got != "yes" {
		t.Fatalf("loaded yes: %q", got)
	}
	host.show = "LoadState=not-found\nActiveState=inactive\nMemoryDenyWriteExecute=no\n"
	if got := read().MemoryDenyWriteExecute; got != "" {
		t.Fatalf("a unit systemd has not loaded reported %q", got)
	}
	asked := false
	for _, c := range host.systemctl {
		if strings.HasPrefix(c, "show celikrt-12.service") && strings.Contains(c, "MemoryDenyWriteExecute") {
			asked = true
		}
		if !strings.HasPrefix(c, "show") {
			t.Fatalf("a status read ran %q", c)
		}
	}
	if !asked {
		t.Fatalf("the status read does not ask systemd for the value: %v", host.systemctl)
	}
}
