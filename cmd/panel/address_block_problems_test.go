package main

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/sitesandbox"
	"github.com/alicelik/celikpanel/internal/transport"
)

// TestTheAddressBlockStepsLinesSayWhoActs (10 Dec 2026): the step's answer
// becomes Problems now lines of one kind by reason: the owner's changed unit
// files (the owner acts; the line to add is named), units not changed now and
// a step not run (the administrator; the next start tries again), and a
// reload systemd refused. A step with nothing left to say has no line, and a
// read again keeps the step's answer.
func TestTheAddressBlockStepsLinesSayWhoActs(t *testing.T) {
	if got := addressBlockProblems(nil, ""); len(got) != 0 {
		t.Fatalf("no answer gave %v", got)
	}
	if got := addressBlockProblems(&transport.SideDoorsAddressBlock{Added: 4, Already: 2, Older: 1}, ""); len(got) != 0 {
		t.Fatalf("a whole step gave %v", got)
	}
	block := &transport.SideDoorsAddressBlock{
		Added:        1,
		OwnerChanged: []string{"/etc/systemd/system/celikrt-6.service"},
		Failed:       []transport.SideDoorsAddressBlockFailed{{Unit: "celikrt-5.service", Detail: "busy"}},
		ReloadFailed: "systemctl daemon-reload: exit status 1",
	}
	state := transport.SideDoorsState{CheckedAt: "2026-12-10T20:00:00.000Z", AddressBlock: block}
	raw, err := json.Marshal(state)
	if err != nil {
		t.Fatal(err)
	}
	lines := sideDoorsProblems(string(raw))
	byReason := map[string]monitoringProblem{}
	for _, line := range lines {
		if line.Kind == "site_address_block" {
			byReason[line.Reason] = line
		}
	}
	owner, failed, reload := byReason["owner_changed"], byReason["failed"], byReason["reload"]
	if len(byReason) != 3 || owner.Actor != "server_owner" || failed.Actor != "administrator" || reload.Actor != "administrator" {
		t.Fatalf("lines = %+v", lines)
	}
	if owner.Subject != "/etc/systemd/system/celikrt-6.service" || owner.Name != sitesandbox.AddressBlockLine() {
		t.Fatalf("owner line = %+v", owner)
	}
	if failed.Subject != "celikrt-5.service" || failed.Detail != "busy" || reload.Detail != block.ReloadFailed {
		t.Fatalf("failed %+v reload %+v", failed, reload)
	}
	if _, ordered := problemKindOrder["site_address_block"]; !ordered {
		t.Fatal("the kind has no place in Problems now's order")
	}
	whole := addressBlockProblems(&transport.SideDoorsAddressBlock{Failed: []transport.SideDoorsAddressBlockFailed{{Unit: "*", Detail: "not tried now"}}}, "")
	if len(whole) != 1 || whole[0].Reason != "not_run" || whole[0].Subject != "" {
		t.Fatalf("a step not run = %+v", whole)
	}
	// A read again (no address block in it) keeps the step's answer.
	merged := mergeSideDoorsState(state, transport.SideDoorsState{Scope: transport.SideDoorsScopeRead, CheckedAt: "2026-12-10T21:00:00.000Z"})
	if merged.AddressBlock == nil || len(merged.AddressBlock.OwnerChanged) != 1 {
		t.Fatalf("a read dropped the step's answer: %+v", merged.AddressBlock)
	}
	for _, line := range lines {
		if strings.Contains(strings.ToLower(line.Detail+line.Subject+line.Name), "restart") {
			t.Fatalf("a line asks for a restart: %+v", line)
		}
	}
}
