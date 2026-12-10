package main

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

const testVPNFilterLine = `PostUp = nft 'add table inet celikpanel_vpn; add chain inet celikpanel_vpn forward { type filter hook forward priority 0; policy accept; }'`

func vpnFilterAnswer(t *testing.T, answer transport.VPNForwardFilterResponse) string {
	t.Helper()
	raw, err := json.Marshal(answer)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// Statuses a read can see: the running table and the configuration, as two
// facts.
var (
	vpnStatusBoth     = transport.VPNStatusResponse{Installed: true, Configured: true, ForwardFilter: "on", ForwardFilterConfig: "on"}
	vpnStatusLiveOnly = transport.VPNStatusResponse{Installed: true, Configured: true, ForwardFilter: "on", ForwardFilterConfig: "off", ForwardFilterLine: testVPNFilterLine}
	vpnStatusFileOnly = transport.VPNStatusResponse{Installed: true, Configured: true, ForwardFilter: "off", ForwardFilterConfig: "on"}
	vpnStatusNeither  = transport.VPNStatusResponse{Installed: true, Configured: true, ForwardFilter: "off", ForwardFilterConfig: "off", ForwardFilterLine: testVPNFilterLine}
)

// TestVPNForwardFilterProblemLines: each answer that leaves something to do
// is one line, with who acts, the part the screen words, the line to add
// when it is known, and an e-mail line; every other answer is none.
func TestVPNForwardFilterProblemLines(t *testing.T) {
	for _, tc := range []struct {
		answer                     transport.VPNForwardFilterResponse
		kind, actor, reason, named string
		line                       bool
	}{
		{transport.VPNForwardFilterResponse{State: "owner_changed", Part: "config", Line: testVPNFilterLine}, "vpn_forward_owner_changed", "server_owner", "config", "", true},
		{transport.VPNForwardFilterResponse{State: "owner_changed", Part: "table", Line: testVPNFilterLine}, "vpn_forward_owner_changed", "server_owner", "table", "nft list table inet celikpanel_vpn", true},
		{transport.VPNForwardFilterResponse{State: "owner_changed", Part: "permissions", Line: testVPNFilterLine}, "vpn_forward_owner_changed", "server_owner", "permissions", "", true},
		{transport.VPNForwardFilterResponse{State: "owner_changed", Part: "removed", Line: testVPNFilterLine}, "vpn_forward_removed", "server_owner", "removed", "", true},
		{transport.VPNForwardFilterResponse{State: "failed", Part: "apply", Line: testVPNFilterLine, Detail: "nftables did not take the filter"}, "vpn_forward_failed", "administrator", "apply", "nftables did not take the filter", true},
		{transport.VPNForwardFilterResponse{State: "failed", Part: "read", Detail: "the VPN configuration could not be read"}, "vpn_forward_failed", "administrator", "read", "the VPN configuration could not be read", false},
		{transport.VPNForwardFilterResponse{State: "failed", Part: "restarting", Line: testVPNFilterLine}, "vpn_forward_failed", "administrator", "restarting", "", true},
		{transport.VPNForwardFilterResponse{State: "unloaded", Line: testVPNFilterLine}, "vpn_forward_unloaded", "administrator", "", "", false},
		{transport.VPNForwardFilterResponse{State: "unknown", Line: testVPNFilterLine}, "vpn_forward_unknown", "administrator", "", "", true},
	} {
		lines := vpnForwardFilterProblems(vpnFilterAnswer(t, tc.answer))
		if len(lines) != 1 || lines[0].Kind != tc.kind || lines[0].Actor != tc.actor || lines[0].Reason != tc.reason ||
			lines[0].Name != tc.named || (lines[0].Subject == testVPNFilterLine) != tc.line || lines[0].Action.To != "/vpn" {
			t.Errorf("%+v: lines=%+v", tc.answer, lines)
		}
		if _, ordered := problemKindOrder[tc.kind]; !ordered {
			t.Errorf("%s has no place in the problem order", tc.kind)
		}
		for _, subject := range []string{"", testVPNFilterLine} {
			en, tr := alertLine(pendingAlertMail{kind: tc.kind, subject: subject})
			if strings.HasPrefix(en, "A monitored problem") || tr == "" {
				t.Errorf("%s has no alert line", tc.kind)
			}
			if subject == "" && strings.Contains(en, "line to add now") {
				t.Errorf("%s promises a line it does not have", tc.kind)
			}
		}
	}
	for _, state := range []string{transport.VPNForwardFilterNone, transport.VPNForwardFilterFiltered, transport.VPNForwardFilterApplied} {
		if lines := vpnForwardFilterProblems(vpnFilterAnswer(t, transport.VPNForwardFilterResponse{State: state})); len(lines) != 0 {
			t.Errorf("%s makes a line", state)
		}
	}
}

// TestVPNForwardFilterLineLeavesOnlyWhenBothFactsHold: a standing line
// (a write that failed after the live add included) is not cleared by a read
// that sees only the running chains or only the configuration's line; it
// leaves when both hold.
func TestVPNForwardFilterLineLeavesOnlyWhenBothFactsHold(t *testing.T) {
	p := newDNSPanelForTest(t)
	ctx := context.Background()
	for _, answer := range []transport.VPNForwardFilterResponse{
		{State: "failed", Part: "write", Line: testVPNFilterLine, Detail: "read-only file system"},
		{State: "owner_changed", Part: "config", Line: testVPNFilterLine},
		{State: "owner_changed", Part: "removed", Line: testVPNFilterLine},
		{State: "unloaded"},
		{State: "unknown", Line: testVPNFilterLine},
	} {
		p.recordVPNForwardFilter(ctx, answer)
		for _, status := range []transport.VPNStatusResponse{vpnStatusLiveOnly, vpnStatusFileOnly, vpnStatusNeither, {}, {Installed: true}} {
			p.noteVPNForwardFilterRead(ctx, status)
			if !vpnForwardFilterLineStands(p.setting(ctx, settingVPNForwardFilter)) {
				t.Fatalf("%s/%s: the line was cleared by a read that saw %+v", answer.State, answer.Part, status)
			}
		}
		p.noteVPNForwardFilterRead(ctx, vpnStatusBoth)
		if vpnForwardFilterLineStands(p.setting(ctx, settingVPNForwardFilter)) {
			t.Fatalf("%s/%s: the line stays after both facts were seen", answer.State, answer.Part)
		}
	}
}

// TestVPNForwardFilterReadNamesRulesNoLongerLoaded: a kept "in place" whose
// running rules are gone while the configuration holds the line is the "not
// loaded" line; a VPN that is not running (nothing read) says nothing.
func TestVPNForwardFilterReadNamesRulesNoLongerLoaded(t *testing.T) {
	p := newDNSPanelForTest(t)
	ctx := context.Background()
	p.recordVPNForwardFilter(ctx, transport.VPNForwardFilterResponse{State: "applied"})
	if !vpnForwardFilterWatched(p.setting(ctx, settingVPNForwardFilter)) {
		t.Fatal("the hourly read does not watch a filter in place")
	}
	p.noteVPNForwardFilterRead(ctx, transport.VPNStatusResponse{Installed: true, Configured: true, ForwardFilterConfig: "on"})
	if vpnForwardFilterLineStands(p.setting(ctx, settingVPNForwardFilter)) {
		t.Fatal("a VPN that is not running made a line")
	}
	p.noteVPNForwardFilterRead(ctx, vpnStatusFileOnly)
	lines := vpnForwardFilterProblems(p.setting(ctx, settingVPNForwardFilter))
	if len(lines) != 1 || lines[0].Kind != "vpn_forward_unloaded" || lines[0].Actor != "administrator" {
		t.Fatalf("lines=%+v", lines)
	}
	p.noteVPNForwardFilterRead(ctx, vpnStatusBoth)
	if vpnForwardFilterLineStands(p.setting(ctx, settingVPNForwardFilter)) {
		t.Fatal("the line stays after the rules were loaded again")
	}
	// No VPN: nothing is watched.
	p.recordVPNForwardFilter(ctx, transport.VPNForwardFilterResponse{State: "none"})
	if vpnForwardFilterWatched(p.setting(ctx, settingVPNForwardFilter)) || vpnForwardFilterWatched("") {
		t.Fatal("the hourly read runs where CelikPanel set up no VPN")
	}
}

// TestVPNForwardFilterReadNeverOverwritesANewerAnswer: a read's write is a
// compare-and-set on the value it read, so the step's newer answer stands.
func TestVPNForwardFilterReadNeverOverwritesANewerAnswer(t *testing.T) {
	p := newDNSPanelForTest(t)
	ctx := context.Background()
	p.recordVPNForwardFilter(ctx, transport.VPNForwardFilterResponse{State: "owner_changed", Part: "config", Line: testVPNFilterLine})
	read := p.setting(ctx, settingVPNForwardFilter)
	// The step answers meanwhile.
	newer := transport.VPNForwardFilterResponse{State: "failed", Part: "apply", Line: testVPNFilterLine, Detail: "nftables did not take the filter"}
	p.recordVPNForwardFilter(ctx, newer)
	swapped, err := p.swapVPNForwardFilter(ctx, read, transport.VPNForwardFilterResponse{State: "filtered", Part: "seen"})
	if err != nil || swapped {
		t.Fatalf("a stale read was written: %v %v", swapped, err)
	}
	if kept := vpnForwardFilterKept(p.setting(ctx, settingVPNForwardFilter)); kept.State != "failed" || kept.Part != "apply" {
		t.Fatalf("the step's answer was overwritten: %+v", kept)
	}
	// With nothing kept, only an empty value is replaced.
	q := newDNSPanelForTest(t)
	if swapped, err := q.swapVPNForwardFilter(ctx, "", transport.VPNForwardFilterResponse{State: "unknown"}); err != nil || !swapped {
		t.Fatalf("first answer: %v %v", swapped, err)
	}
	if swapped, _ := q.swapVPNForwardFilter(ctx, "", transport.VPNForwardFilterResponse{State: "none"}); swapped {
		t.Fatal("a second first answer was written over the first")
	}
}

// stubVPNForwardFilter replaces the Agent, the status read, the lease and
// the clock for the step's attempts.
type vpnFilterStub struct {
	status      transport.VPNStatusResponse
	statusErr   error
	begins      int
	busy        bool
	calls       int
	answers     []transport.VPNForwardFilterResponse
	agentErr    error
	sleeps      []time.Duration
	leaseHeldIn []bool
}

func stubVPNForwardFilter(t *testing.T, p *Panel, stub *vpnFilterStub) {
	t.Helper()
	previousBegin, previousAgent, previousStatus, previousSleep := vpnForwardFilterBegin, vpnForwardFilterThroughAgent, vpnForwardFilterStatus, vpnForwardFilterSleep
	t.Cleanup(func() {
		vpnForwardFilterBegin, vpnForwardFilterThroughAgent, vpnForwardFilterStatus, vpnForwardFilterSleep = previousBegin, previousAgent, previousStatus, previousSleep
	})
	vpnForwardFilterBegin = func(*Panel, context.Context) (func(), bool) {
		stub.begins++
		if stub.busy {
			return nil, false
		}
		return func() {}, true
	}
	vpnForwardFilterThroughAgent = func(*Panel, context.Context) (transport.VPNForwardFilterResponse, error) {
		stub.calls++
		if stub.agentErr != nil {
			return transport.VPNForwardFilterResponse{}, stub.agentErr
		}
		answer := stub.answers[0]
		if len(stub.answers) > 1 {
			stub.answers = stub.answers[1:]
		}
		return answer, nil
	}
	vpnForwardFilterStatus = func(*Panel, context.Context) (transport.VPNStatusResponse, error) { return stub.status, stub.statusErr }
	vpnForwardFilterSleep = func(wait time.Duration) { stub.sleeps = append(stub.sleeps, wait) }
}

// TestVPNForwardFilterAttemptsAfterTheStart: a read-only status first (no
// lease, no job, no line where CelikPanel set up no VPN or the WireGuard is
// the owner's own); up to twelve attempts five minutes apart while the
// server is busy, then the "could not be checked yet" line when a read says
// the VPN runs without the filter (a known line is kept); a VPN that was
// restarting is tried again; an Agent older than the Panel leaves no answer
// and no line.
func TestVPNForwardFilterAttemptsAfterTheStart(t *testing.T) {
	ctx := context.Background()
	for name, status := range map[string]transport.VPNStatusResponse{
		"no WireGuard tools":    {},
		"no VPN":                {Installed: true},
		"the owner's WireGuard": {Installed: true, Error: "the VPN configuration is not managed by CelikPanel", ForwardFilterConfig: "foreign"},
	} {
		p := newDNSPanelForTest(t)
		stub := &vpnFilterStub{status: status}
		stubVPNForwardFilter(t, p, stub)
		p.runVPNForwardFilterAttempts()
		if stub.begins != 0 || stub.calls != 0 || p.setting(ctx, settingVPNForwardFilter) != "" {
			t.Errorf("%s: begins=%d calls=%d kept=%q", name, stub.begins, stub.calls, p.setting(ctx, settingVPNForwardFilter))
		}
	}

	p := newDNSPanelForTest(t)
	stub := &vpnFilterStub{status: vpnStatusNeither, busy: true}
	stubVPNForwardFilter(t, p, stub)
	p.runVPNForwardFilterAttempts()
	if stub.begins != 12 || stub.calls != 0 || len(stub.sleeps) != 11 || stub.sleeps[0] != 5*time.Minute {
		t.Fatalf("begins=%d calls=%d sleeps=%v", stub.begins, stub.calls, stub.sleeps)
	}
	lines := vpnForwardFilterProblems(p.setting(ctx, settingVPNForwardFilter))
	if len(lines) != 1 || lines[0].Kind != "vpn_forward_unknown" || lines[0].Subject != testVPNFilterLine {
		t.Fatalf("after twelve busy attempts: %+v", lines)
	}
	// A known line stays as it is.
	q := newDNSPanelForTest(t)
	q.recordVPNForwardFilter(ctx, transport.VPNForwardFilterResponse{State: "owner_changed", Part: "table", Line: testVPNFilterLine})
	stub = &vpnFilterStub{status: vpnStatusNeither, busy: true}
	stubVPNForwardFilter(t, q, stub)
	q.runVPNForwardFilterAttempts()
	if kept := vpnForwardFilterKept(q.setting(ctx, settingVPNForwardFilter)); kept.State != "owner_changed" || kept.Part != "table" {
		t.Fatalf("a known line was replaced: %+v", kept)
	}
	// In place by a read: no line.
	r := newDNSPanelForTest(t)
	stub = &vpnFilterStub{status: vpnStatusBoth, busy: true}
	stubVPNForwardFilter(t, r, stub)
	r.runVPNForwardFilterAttempts()
	if r.setting(ctx, settingVPNForwardFilter) != "" {
		t.Fatal("a filter in place made a line")
	}

	// The VPN was restarting: tried again, then the answer is kept.
	s := newDNSPanelForTest(t)
	stub = &vpnFilterStub{status: vpnStatusNeither, answers: []transport.VPNForwardFilterResponse{
		{State: "failed", Part: "restarting", Line: testVPNFilterLine}, {State: "applied"}}}
	stubVPNForwardFilter(t, s, stub)
	s.runVPNForwardFilterAttempts()
	if stub.calls != 2 || vpnForwardFilterKept(s.setting(ctx, settingVPNForwardFilter)).State != "applied" {
		t.Fatalf("restarting: calls=%d kept=%s", stub.calls, s.setting(ctx, settingVPNForwardFilter))
	}

	// An Agent older than the Panel: no answer, no line.
	o := newDNSPanelForTest(t)
	stub = &vpnFilterStub{status: transport.VPNStatusResponse{Installed: true, Configured: true}, agentErr: errors.New("rpc: can't find method Agent.VPNForwardFilterV1")}
	stubVPNForwardFilter(t, o, stub)
	o.runVPNForwardFilterAttempts()
	if stub.calls != 1 || o.setting(ctx, settingVPNForwardFilter) != "" {
		t.Fatalf("an earlier Agent: calls=%d kept=%q", stub.calls, o.setting(ctx, settingVPNForwardFilter))
	}

	// A VPN removed since: the earlier answer leaves.
	g := newDNSPanelForTest(t)
	g.recordVPNForwardFilter(ctx, transport.VPNForwardFilterResponse{State: "owner_changed", Part: "config", Line: testVPNFilterLine})
	stub = &vpnFilterStub{status: transport.VPNStatusResponse{Installed: true}}
	stubVPNForwardFilter(t, g, stub)
	g.runVPNForwardFilterAttempts()
	if vpnForwardFilterLineStands(g.setting(ctx, settingVPNForwardFilter)) || stub.begins != 0 {
		t.Fatal("a line stays on a server without a VPN")
	}
}

// TestVPNForwardFilterStepTakesTheBackgroundLease: with the real lease
// (tryBackgroundServiceMutation), the Agent is called while the panel's
// mutation lock is held, and not at all while another change holds it.
func TestVPNForwardFilterStepTakesTheBackgroundLease(t *testing.T) {
	panel, _, _, _ := newServiceStateAtomicPanel(t)
	previousAgent, previousQuiet := vpnForwardFilterThroughAgent, backgroundHostQuiet
	t.Cleanup(func() { vpnForwardFilterThroughAgent, backgroundHostQuiet = previousAgent, previousQuiet })
	backgroundHostQuiet = func(*Panel, context.Context) bool { return true }
	calls, heldDuringCall := 0, false
	vpnForwardFilterThroughAgent = func(p *Panel, _ context.Context) (transport.VPNForwardFilterResponse, error) {
		calls++
		if p.serviceMutationMu.TryLock() {
			p.serviceMutationMu.Unlock()
		} else {
			heldDuringCall = true
		}
		return transport.VPNForwardFilterResponse{State: "filtered"}, nil
	}
	if !panel.vpnForwardFilterOnce(context.Background()) || calls != 1 || !heldDuringCall {
		t.Fatalf("calls=%d held=%v", calls, heldDuringCall)
	}
	panel.serviceMutationMu.Lock()
	done := panel.vpnForwardFilterOnce(context.Background())
	panel.serviceMutationMu.Unlock()
	if done || calls != 1 {
		t.Fatalf("the step ran while another change held the lock: done=%v calls=%d", done, calls)
	}
	if !panel.serviceMutationMu.TryLock() {
		t.Fatal("the step did not release the lease")
	}
	panel.serviceMutationMu.Unlock()
}

// TestVPNStatusPageStateIsTrueNow: the VPN page's sentence about what a
// device reaches is shown only when both facts hold now.
func TestVPNStatusPageStateIsTrueNow(t *testing.T) {
	for _, tc := range []struct {
		status transport.VPNStatusResponse
		want   string
	}{
		{vpnStatusBoth, "on"},
		{vpnStatusLiveOnly, "off"},
		{vpnStatusFileOnly, "off"},
		{vpnStatusNeither, "off"},
		{transport.VPNStatusResponse{Installed: true, Configured: true}, "off"},
	} {
		if got := vpnForwardFilterPageState(tc.status); got != tc.want {
			t.Errorf("%+v: %s", tc.status, got)
		}
	}
}
