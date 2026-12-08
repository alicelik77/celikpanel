package main

import (
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// The status read says how long an active program has been up (5 Dec 2026),
// from systemd's ActiveEnterTimestampMonotonic against the monotonic clock,
// so the Panel can tell a program that is starting from one that does not
// listen. It asks systemd only for "show": nothing is started.
// Durum okuması etkin programın ne kadar süredir çalıştığını söyler; yalnız okur.
func TestRuntimeAppStatusSaysHowLongTheProgramHasBeenUp(t *testing.T) {
	host := useRuntimeAppHost(t)
	oldClock := siteMonotonicNow
	t.Cleanup(func() { siteMonotonicNow = oldClock })
	siteMonotonicNow = func() (uint64, bool) { return 10_000_000, true }
	read := func(show string) transport.RuntimeAppStatusResponse {
		t.Helper()
		host.show = show
		var resp transport.RuntimeAppStatusResponse
		if err := (&Agent{}).RuntimeAppStatusV1(&transport.RuntimeAppStatusRequest{Target: runtimeTarget, Spec: runtimeSpec()}, &resp); err != nil {
			t.Fatal(err)
		}
		return resp
	}
	const active = "LoadState=loaded\nActiveState=active\nSubState=running\nUnitFileState=enabled\nResult=success\nNRestarts=0\n"
	if resp := read(active + "ActiveEnterTimestampMonotonic=9000000\n"); resp.ActiveForMS != 1000 {
		t.Fatalf("one second after the start: %+v", resp)
	}
	if resp := read(active + "ActiveEnterTimestampMonotonic=10000000\n"); resp.ActiveForMS != 1 {
		t.Fatalf("an active program read at its start is up, not unknown: %+v", resp)
	}
	for name, show := range map[string]string{
		"no timestamp":   active,
		"zero":           active + "ActiveEnterTimestampMonotonic=0\n",
		"ahead of clock": active + "ActiveEnterTimestampMonotonic=11000000\n",
		"not a number":   active + "ActiveEnterTimestampMonotonic=soon\n",
		"inactive":       "LoadState=loaded\nActiveState=inactive\nSubState=dead\nUnitFileState=enabled\nResult=success\nActiveEnterTimestampMonotonic=9000000\n",
	} {
		if resp := read(show); resp.ActiveForMS != 0 {
			t.Errorf("%s: %+v", name, resp)
		}
	}
	asked := false
	for _, call := range host.systemctl {
		if !strings.HasPrefix(call, "show ") {
			t.Fatalf("a status read ran %q", call)
		}
		asked = asked || strings.Contains(call, "ActiveEnterTimestampMonotonic")
	}
	if !asked {
		t.Fatalf("systemd was not asked for the start time: %v", host.systemctl)
	}
}
