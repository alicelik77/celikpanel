package main

import (
	"encoding/json"
	"regexp"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// Slice C2, part 2: what the panel keeps and shows of the side doors'
// sub-step that keys the database tools' local server.

var testPanelHex64 = regexp.MustCompile(`[0-9a-fA-F]{64}`)

func TestDBToolsServerProblemLines(t *testing.T) {
	cases := []struct {
		state, kind, actor string
	}{
		{transport.SideDoorsDBToolsOwnerConfig, "dbtools_server_owner_config", "server_owner"},
		{transport.SideDoorsDBToolsKeyBad, "dbtools_server_key", "server_owner"},
		// Third fix round, point 5(a): a key file that could not be written.
		{transport.SideDoorsDBToolsKeyUnwritten, "dbtools_server_key_write", "server_owner"},
		{transport.SideDoorsDBToolsNginxOwner, "dbtools_server_nginx_owner", "server_owner"},
		{transport.SideDoorsDBToolsFailed, "dbtools_server_failed", "administrator"},
		{transport.SideDoorsDBToolsOutOfStep, "dbtools_server_failed", "administrator"},
	}
	for _, tc := range cases {
		state := transport.SideDoorsState{CheckedAt: "2026-12-01T18:00:00.000Z", DBToolsServer: &transport.SideDoorsDBToolsServer{State: tc.state, Path: "/etc/nginx/conf.d/celikpanel-dbtools.conf", Detail: "what happened"}}
		raw, _ := json.Marshal(state)
		lines := sideDoorsProblems(string(raw))
		if len(lines) != 1 || lines[0].Kind != tc.kind || lines[0].Actor != tc.actor || lines[0].Action.Kind != "reclose" || lines[0].Action.To != transport.SideDoorsReCloseDBToolsServer {
			t.Fatalf("%s: one line with who acts and Try again: %+v", tc.state, lines)
		}
		if _, ordered := problemKindOrder[tc.kind]; !ordered {
			t.Fatalf("%s has its place in the list", tc.kind)
		}
		// Third fix round, point 1: the owner's own file is one warning for the
		// server's owner.
		if tc.state == transport.SideDoorsDBToolsOwnerConfig && lines[0].Severity != "warning" {
			t.Fatalf("the owner's file is a warning: %+v", lines[0])
		}
		if en, _ := alertLine(pendingAlertMail{kind: tc.kind}); en == "A monitored problem lasts. Open Monitoring for details." {
			t.Fatalf("%s has its own alert words", tc.kind)
		}
	}
	// Nobody acts: no line (also while the step has not run: no state).
	for _, quiet := range []string{transport.SideDoorsDBToolsKeyed, transport.SideDoorsDBToolsWritten, transport.SideDoorsDBToolsNoConfig, transport.SideDoorsDBToolsNotInstalled, ""} {
		raw, _ := json.Marshal(transport.SideDoorsState{DBToolsServer: &transport.SideDoorsDBToolsServer{State: quiet}})
		if lines := sideDoorsProblems(string(raw)); len(lines) != 0 {
			t.Fatalf("%q needs nobody: %+v", quiet, lines)
		}
	}
	raw, _ := json.Marshal(transport.SideDoorsState{})
	if lines := sideDoorsProblems(string(raw)); len(lines) != 0 {
		t.Fatalf("an older Agent's answer has no such line")
	}
}

func TestDBToolsServerStateMerges(t *testing.T) {
	kept := transport.SideDoorsState{CheckedAt: "2026-12-01T18:00:00.000Z", DBToolsServer: &transport.SideDoorsDBToolsServer{State: transport.SideDoorsDBToolsWritten}}
	// The hourly read: an earlier form is the step's to decide (State "").
	read := transport.SideDoorsState{CheckedAt: "2026-12-01T19:00:00.000Z", Scope: transport.SideDoorsScopeRead, DBToolsServer: &transport.SideDoorsDBToolsServer{}}
	if out := mergeSideDoorsState(kept, read); out.DBToolsServer == nil || out.DBToolsServer.State != transport.SideDoorsDBToolsWritten {
		t.Fatalf("a read that cannot decide keeps the step's word: %+v", out.DBToolsServer)
	}
	read.DBToolsServer = &transport.SideDoorsDBToolsServer{State: transport.SideDoorsDBToolsKeyBad}
	if out := mergeSideDoorsState(kept, read); out.DBToolsServer.State != transport.SideDoorsDBToolsKeyBad {
		t.Fatalf("a read that sees a bad key file says so")
	}
	reclose := transport.SideDoorsState{CheckedAt: "2026-12-01T19:30:00.000Z", Scope: transport.SideDoorsScopeReClose, DBToolsServer: &transport.SideDoorsDBToolsServer{State: transport.SideDoorsDBToolsKeyed}}
	broken := kept
	broken.DBToolsServer = &transport.SideDoorsDBToolsServer{State: transport.SideDoorsDBToolsFailed}
	broken.At = &transport.SideDoorsAt{State: transport.SideDoorsAtCurrent}
	out := mergeSideDoorsState(broken, reclose)
	if out.DBToolsServer.State != transport.SideDoorsDBToolsKeyed || out.At == nil || out.At.State != transport.SideDoorsAtCurrent {
		t.Fatalf("Try again replaces only the tools' server: %+v", out)
	}
	for state, closed := range map[string]bool{
		transport.SideDoorsDBToolsWritten: true, transport.SideDoorsDBToolsKeyed: true, transport.SideDoorsDBToolsNoConfig: true,
		transport.SideDoorsDBToolsFailed: false, transport.SideDoorsDBToolsKeyBad: false, transport.SideDoorsDBToolsKeyUnwritten: false, transport.SideDoorsDBToolsOwnerConfig: false, transport.SideDoorsDBToolsNginxOwner: false,
	} {
		answer := &transport.SideDoorsState{DBToolsServer: &transport.SideDoorsDBToolsServer{State: state}}
		if sideDoorClosed(answer, transport.SideDoorsReCloseDBToolsServer, "") != closed {
			t.Fatalf("%s closed=%v", state, closed)
		}
		if sideDoorClosed(answer, transport.SideDoorsReCloseAt, "") {
			t.Fatalf("the tools' server never closes another door")
		}
	}
	if raw, _ := json.Marshal(out); testPanelHex64.Match(raw) {
		t.Fatalf("nothing kept carries a key")
	}
}
