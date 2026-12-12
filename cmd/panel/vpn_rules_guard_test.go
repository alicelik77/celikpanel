package main

import (
	"context"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

// alpha.165: the VPN rules guard (cmd/agent/vpn_rules_guard.go) puts the
// VPN's rules back by itself; the "not loaded" line is worded by the guard's
// state of the latest read and leaves soon after the rules are back, whoever
// wrote it.

// TestVPNRulesNotLoadedLineIsWordedByTheGuardsState: each state the Agent
// names is the line's Name guard_<state>; none, or a state this Panel does
// not know, is no Name (the words make no claim about a guard). The e-mail
// has one text for a guard that is on and one for every other state; neither
// promises that the rules come back within a time.
func TestVPNRulesNotLoadedLineIsWordedByTheGuardsState(t *testing.T) {
	names := map[string]string{"": "", "a_later_state": ""}
	for _, state := range transport.VPNRulesGuardStates() {
		names[state] = "guard_" + state
	}
	if len(names) != 11 {
		t.Fatalf("the guard's states: %v", transport.VPNRulesGuardStates())
	}
	for guard, name := range names {
		lines := vpnForwardFilterProblems(vpnFilterAnswer(t, transport.VPNForwardFilterResponse{State: "unloaded", Part: "read", Guard: guard}))
		if len(lines) != 1 || lines[0].Kind != "vpn_forward_unloaded" || lines[0].Actor != "administrator" || lines[0].Name != name || lines[0].Subject != "" {
			t.Fatalf("guard %q: lines=%+v", guard, lines)
		}
	}
	on, onTR := alertLine(pendingAlertMail{kind: "vpn_forward_unloaded", name: "guard_on"})
	if !strings.Contains(on, "have not been loaded again since CelikPanel first saw them missing") ||
		!strings.Contains(on, "guard is on on this server but has not put them back") || !strings.Contains(on, "The administrator restarts the VPN") ||
		!strings.Contains(onTR, "eksik olduklarını ilk gördüğünden beri yeniden yüklenmedi") ||
		!strings.Contains(onTR, "koruyucusu bu sunucuda açık") || !strings.Contains(onTR, "Yönetici VPN'i yeniden başlatır") {
		t.Fatalf("the guard-on e-mail words: %q / %q", on, onTR)
	}
	var others []string
	for guard, name := range names {
		if guard == transport.VPNRulesGuardOn {
			continue
		}
		en, tr := alertLine(pendingAlertMail{kind: "vpn_forward_unloaded", name: name})
		if !strings.Contains(en, "nothing on this server has put them back by itself") || strings.Contains(en, "guard is on") ||
			!strings.Contains(tr, "kendiliğinden geri koyan bir şey olmadı") || strings.Contains(tr, "açık") {
			t.Fatalf("guard %q: the e-mail words: %q / %q", guard, en, tr)
		}
		others = append(others, en, tr)
	}
	for _, words := range append(others, on, onTR) {
		if strings.Contains(words, "half a minute") || strings.Contains(words, "yarım dakika") ||
			strings.Contains(words, "changed") || strings.Contains(words, "değiştir") {
			t.Fatalf("the e-mail words promise a time or blame a change: %q", words)
		}
	}
}

// TestVPNReadKeepsTheGuardsLatestState: only a read that finds the rules not
// loaded reads the guard; it keeps the latest state beside "not loaded"
// (the time first seen stays), so the line's words follow the guard.
func TestVPNReadKeepsTheGuardsLatestState(t *testing.T) {
	ctx := context.Background()
	p := newDNSPanelForTest(t)
	stub := &vpnFilterStub{guard: transport.VPNRulesGuardCouldNot}
	stubVPNForwardFilter(t, p, stub)

	p.noteVPNForwardFilterRead(ctx, vpnStatusBoth)
	if stub.guardReads != 0 || p.setting(ctx, settingVPNForwardFilter) != "" {
		t.Fatalf("a read with the rules loaded read the guard (%d) or wrote %q", stub.guardReads, p.setting(ctx, settingVPNForwardFilter))
	}
	p.noteVPNForwardFilterRead(ctx, vpnStatusFileOnly)
	first := vpnForwardFilterKept(p.setting(ctx, settingVPNForwardFilter))
	if stub.guardReads != 1 || first.State != transport.VPNForwardFilterUnloaded || first.Guard != transport.VPNRulesGuardCouldNot || first.CheckedAt == "" {
		t.Fatalf("reads=%d kept %+v", stub.guardReads, first)
	}
	if lines := vpnForwardFilterProblems(p.setting(ctx, settingVPNForwardFilter)); len(lines) != 1 || lines[0].Name != "guard_could_not" {
		t.Fatalf("lines %+v", lines)
	}
	// The guard's state changes while the rules stay away: the latest is kept.
	stub.guard = transport.VPNRulesGuardOn
	p.noteVPNForwardFilterRead(ctx, vpnStatusFileOnly)
	if kept := vpnForwardFilterKept(p.setting(ctx, settingVPNForwardFilter)); stub.guardReads != 2 || kept.Guard != transport.VPNRulesGuardOn ||
		kept.CheckedAt != first.CheckedAt || kept.State != transport.VPNForwardFilterUnloaded || kept.Part != "read" {
		t.Fatalf("reads=%d kept %+v", stub.guardReads, kept)
	}
	// An earlier Agent: no state, no claim.
	stub.guard = ""
	p.noteVPNForwardFilterRead(ctx, vpnStatusFileOnly)
	if lines := vpnForwardFilterProblems(p.setting(ctx, settingVPNForwardFilter)); len(lines) != 1 || lines[0].Name != "" {
		t.Fatalf("lines %+v", lines)
	}
	// The rules are back: the line leaves, the guard is not read.
	p.noteVPNForwardFilterRead(ctx, vpnStatusBoth)
	if stub.guardReads != 3 || vpnForwardFilterLineStands(p.setting(ctx, settingVPNForwardFilter)) {
		t.Fatalf("reads=%d kept %q", stub.guardReads, p.setting(ctx, settingVPNForwardFilter))
	}
}

// TestVPNReadComesSoonWhileRulesAreNotLoaded: while the "not loaded" line
// stands the next read comes after two minutes, so it leaves soon after the
// guard put the rules back; otherwise hourly.
func TestVPNReadComesSoonWhileRulesAreNotLoaded(t *testing.T) {
	ctx := context.Background()
	p := newDNSPanelForTest(t)
	stub := &vpnFilterStub{statuses: []transport.VPNStatusResponse{vpnStatusFileOnly, vpnStatusFileOnly, vpnStatusBoth, {Installed: true}}}
	stubVPNForwardFilter(t, p, stub)
	for p.readVPNForwardFilterOnce() {
		if stub.reads > 10 {
			t.Fatal("the read did not end")
		}
	}
	if want := []time.Duration{time.Hour, vpnForwardFilterReadSoon, vpnForwardFilterReadSoon, time.Hour}; !reflect.DeepEqual(stub.waits, want) {
		t.Fatalf("waits %v, want %v", stub.waits, want)
	}
	if vpnForwardFilterReadSoon != 2*time.Minute {
		t.Fatalf("the soon read is %v", vpnForwardFilterReadSoon)
	}
	for _, step := range stub.sleeps {
		if step > vpnForwardFilterReadSoon {
			t.Fatalf("a step of the wait was %v", step)
		}
	}
	if vpnForwardFilterLineStands(p.setting(ctx, settingVPNForwardFilter)) {
		t.Fatal("the line stayed")
	}
}

// TestVPNNotLoadedLineLeavesSoonWhoeverRaisedIt (fix round, review A): the
// VPN page's read writes "not loaded" nine minutes into the hourly wait; the
// rules are back right after, and the next read comes within two minutes of
// the page's read and takes the line away (an hour-long sleep kept it for
// the rest of the hour).
func TestVPNNotLoadedLineLeavesSoonWhoeverRaisedIt(t *testing.T) {
	ctx := context.Background()
	p := newDNSPanelForTest(t)
	stub := &vpnFilterStub{guard: transport.VPNRulesGuardOn,
		statuses: []transport.VPNStatusResponse{vpnStatusBoth, vpnStatusBoth, {Installed: true}}}
	stubVPNForwardFilter(t, p, stub)
	const pageReadAt = 9 * time.Minute
	pageRead := false
	stub.duringSleep = func() {
		stub.mu.Lock()
		slept := stub.slept
		reads := stub.reads
		stub.mu.Unlock()
		if pageRead || reads != 1 || slept < pageReadAt {
			return
		}
		pageRead = true
		p.noteVPNForwardFilterRead(ctx, vpnStatusFileOnly)
		if lines := vpnForwardFilterProblems(p.setting(ctx, settingVPNForwardFilter)); len(lines) != 1 || lines[0].Name != "guard_on" {
			t.Errorf("the page's read wrote %+v", lines)
		}
	}
	// The step's first read after the start (the attempts) is the stub's
	// first status; the hourly read follows.
	if !p.readVPNForwardFilterOnce() {
		t.Fatal("the first read ended the loop")
	}
	if !p.readVPNForwardFilterOnce() {
		t.Fatal("the second read ended the loop")
	}
	if !pageRead || len(stub.waits) != 2 {
		t.Fatalf("pageRead=%v waits=%v", pageRead, stub.waits)
	}
	if after := stub.waits[1] - pageReadAt; after > vpnForwardFilterReadSoon {
		t.Fatalf("the line stood %v after the page's read before the next read", after)
	}
	if vpnForwardFilterLineStands(p.setting(ctx, settingVPNForwardFilter)) {
		t.Fatal("the line stayed after the rules were back")
	}
}
