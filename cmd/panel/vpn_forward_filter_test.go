package main

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

const testVPNFilterLine = `PreUp = nft 'add table inet celikpanel_vpn; add chain inet celikpanel_vpn forward { type filter hook forward priority 0; policy accept; }'`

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
		// Second fix round: the owner's live change, and the Agent's record
		// that cannot be read (its words name the file, for the administrator).
		{transport.VPNForwardFilterResponse{State: "owner_changed", Part: "live"}, "vpn_forward_owner_changed", "server_owner", "live", "nft list table inet celikpanel_vpn", false},
		{transport.VPNForwardFilterResponse{State: "unknown", Part: "record", Line: testVPNFilterLine, Detail: "the record /var/lib/x/vpn-forward-filter.json could not be read: permission denied"}, "vpn_forward_unknown", "administrator", "record", "the record /var/lib/x/vpn-forward-filter.json could not be read: permission denied", true},
		{transport.VPNForwardFilterResponse{State: "failed", Part: "record", Line: testVPNFilterLine, Detail: "the record could not be written"}, "vpn_forward_failed", "administrator", "record", "the record could not be written", true},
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
	// The e-mail words for the running rules changed and for the record that
	// cannot be read (a name is set on those lines).
	if en, tr := alertLine(pendingAlertMail{kind: "vpn_forward_owner_changed", name: "nft list table inet celikpanel_vpn"}); !strings.Contains(en, "may not be limited") || !strings.Contains(tr, "sınırlanmıyor olabilir") {
		t.Errorf("the live change's e-mail line: %q / %q", en, tr)
	}
	if en, tr := alertLine(pendingAlertMail{kind: "vpn_forward_unknown", name: "the record could not be read"}); !strings.Contains(en, "own record") || !strings.Contains(tr, "kendi kaydını") {
		t.Errorf("the record's e-mail line: %q / %q", en, tr)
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

// TestVPNForwardFilterReadNamesRulesNoLongerLoaded: a read that finds the
// configuration holding the line while the running table lacks the filter
// is the "not loaded" line whatever the kept answer says, also with none (a
// new setup before any step answer; second fix round); one that finds the
// filter's running chains changed is the owner's live change; a VPN that is
// not running (nothing read) says nothing.
func TestVPNForwardFilterReadNamesRulesNoLongerLoaded(t *testing.T) {
	ctx := context.Background()
	notRunning := transport.VPNStatusResponse{Installed: true, Configured: true, ForwardFilterConfig: "on"}
	changed := transport.VPNStatusResponse{Installed: true, Configured: true, ForwardFilter: "changed", ForwardFilterConfig: "on"}
	for _, kept := range []*transport.VPNForwardFilterResponse{
		nil,
		{State: "applied"},
		{State: "filtered", Part: "seen"},
		{State: "none"},
		{State: "owner_changed", Part: "removed", Line: testVPNFilterLine},
		{State: "unknown", Line: testVPNFilterLine},
	} {
		name := "nothing kept"
		p := newDNSPanelForTest(t)
		if kept != nil {
			name = kept.State + "/" + kept.Part
			p.recordVPNForwardFilter(ctx, *kept)
		}
		before := p.setting(ctx, settingVPNForwardFilter)
		p.noteVPNForwardFilterRead(ctx, notRunning)
		if p.setting(ctx, settingVPNForwardFilter) != before {
			t.Fatalf("%s: a VPN that is not running changed the kept answer", name)
		}
		p.noteVPNForwardFilterRead(ctx, vpnStatusFileOnly)
		lines := vpnForwardFilterProblems(p.setting(ctx, settingVPNForwardFilter))
		if len(lines) != 1 || lines[0].Kind != "vpn_forward_unloaded" || lines[0].Actor != "administrator" {
			t.Fatalf("%s: lines=%+v", name, lines)
		}
		p.noteVPNForwardFilterRead(ctx, changed)
		lines = vpnForwardFilterProblems(p.setting(ctx, settingVPNForwardFilter))
		if len(lines) != 1 || lines[0].Kind != "vpn_forward_owner_changed" || lines[0].Reason != "live" ||
			lines[0].Actor != "server_owner" || lines[0].Name != "nft list table inet celikpanel_vpn" {
			t.Fatalf("%s: changed chains: lines=%+v", name, lines)
		}
		p.noteVPNForwardFilterRead(ctx, vpnStatusBoth)
		if vpnForwardFilterLineStands(p.setting(ctx, settingVPNForwardFilter)) {
			t.Fatalf("%s: the line stays after the rules were loaded again", name)
		}
	}
	// Changed chains under a configuration without the current line are not
	// the live change (the step answers that one).
	p := newDNSPanelForTest(t)
	p.noteVPNForwardFilterRead(ctx, transport.VPNStatusResponse{Installed: true, Configured: true, ForwardFilter: "changed", ForwardFilterConfig: "off", ForwardFilterLine: testVPNFilterLine})
	if p.setting(ctx, settingVPNForwardFilter) != "" {
		t.Fatalf("a read without the current line wrote %q", p.setting(ctx, settingVPNForwardFilter))
	}
}

// TestVPNForwardFilterHourlyReadRunsWhileTheVPNIsConfigured: the hourly read
// goes on while a read says CelikPanel's VPN is configured (or the Agent
// does not answer), whatever the kept answer says, also with none; it names
// rules no longer loaded and takes no lease; it ends at the first read that
// finds no CelikPanel VPN, where a kept answer from before leaves (second
// fix round).
func TestVPNForwardFilterHourlyReadRunsWhileTheVPNIsConfigured(t *testing.T) {
	ctx := context.Background()
	p := newDNSPanelForTest(t)
	stub := &vpnFilterStub{statusErr: nil, statuses: []transport.VPNStatusResponse{
		vpnStatusBoth, vpnStatusFileOnly, vpnStatusBoth, vpnStatusFileOnly, {Installed: true},
	}}
	stubVPNForwardFilter(t, p, stub)
	var kinds []string
	for p.readVPNForwardFilterOnce() {
		kind := ""
		if lines := vpnForwardFilterProblems(p.setting(ctx, settingVPNForwardFilter)); len(lines) == 1 {
			kind = lines[0].Kind
		}
		kinds = append(kinds, kind)
		if len(kinds) > 10 {
			t.Fatal("the hourly read did not end where there is no VPN")
		}
	}
	if strings.Join(kinds, ",") != ",vpn_forward_unloaded,,vpn_forward_unloaded" {
		t.Fatalf("lines after each read: %q", kinds)
	}
	// alpha.165: after a read that wrote "not loaded" the next comes within
	// two minutes.
	if want := []time.Duration{time.Hour, time.Hour, vpnForwardFilterReadSoon, time.Hour, vpnForwardFilterReadSoon}; stub.reads != 5 ||
		!reflect.DeepEqual(stub.waits, want) || stub.begins != 0 || stub.calls != 0 {
		t.Fatalf("reads=%d waits=%v begins=%d calls=%d", stub.reads, stub.waits, stub.begins, stub.calls)
	}
	if kept := vpnForwardFilterKept(p.setting(ctx, settingVPNForwardFilter)); kept.State != transport.VPNForwardFilterNone {
		t.Fatalf("a VPN removed since kept %+v", kept)
	}

	// No CelikPanel VPN at all: one read, nothing written.
	q := newDNSPanelForTest(t)
	stub = &vpnFilterStub{status: transport.VPNStatusResponse{Installed: true, ForwardFilterConfig: "foreign"}}
	stubVPNForwardFilter(t, q, stub)
	if q.readVPNForwardFilterOnce() || stub.reads != 1 || q.setting(ctx, settingVPNForwardFilter) != "" {
		t.Fatalf("the owner's own WireGuard: reads=%d kept=%q", stub.reads, q.setting(ctx, settingVPNForwardFilter))
	}
	// An Agent that does not answer: the read goes on, writing nothing.
	r := newDNSPanelForTest(t)
	stub = &vpnFilterStub{statusErr: errors.New("the agent is not connected")}
	stubVPNForwardFilter(t, r, stub)
	if !r.readVPNForwardFilterOnce() || r.setting(ctx, settingVPNForwardFilter) != "" {
		t.Fatalf("a silent Agent: kept=%q", r.setting(ctx, settingVPNForwardFilter))
	}
}

// TestVPNForwardFilterAfterSetupKeepsTheAnswerAndStartsTheRead: a setup from
// the panel runs the step and the hourly read at once where the Panel's
// start armed them, and nothing where it did not (handler tests); a second
// call while the read runs starts no second read (second fix round).
func TestVPNForwardFilterAfterSetupKeepsTheAnswerAndStartsTheRead(t *testing.T) {
	ctx := context.Background()
	p := newDNSPanelForTest(t)
	stub := &vpnFilterStub{
		statuses: []transport.VPNStatusResponse{vpnStatusBoth, vpnStatusBoth, {Installed: true}},
		answers:  []transport.VPNForwardFilterResponse{{State: "filtered"}},
	}
	stubVPNForwardFilter(t, p, stub)
	p.startVPNForwardFilterAfterSetup()
	time.Sleep(50 * time.Millisecond)
	stub.mu.Lock()
	reads := stub.reads
	stub.mu.Unlock()
	if reads != 0 {
		t.Fatal("a panel whose start did not arm the step ran it after a setup")
	}

	p.vpnForwardFilter.mu.Lock()
	p.vpnForwardFilter.armed = true
	p.vpnForwardFilter.mu.Unlock()
	p.startVPNForwardFilterAfterSetup()
	deadline := time.Now().Add(10 * time.Second)
	for {
		stub.mu.Lock()
		reads, calls := stub.reads, stub.calls
		stub.mu.Unlock()
		p.vpnForwardFilter.mu.Lock()
		running := p.vpnForwardFilter.running
		p.vpnForwardFilter.mu.Unlock()
		if reads == 3 && !running {
			if calls != 1 {
				t.Fatalf("the step ran %d times", calls)
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("reads=%d calls=%d running=%v", reads, calls, running)
		}
		time.Sleep(10 * time.Millisecond)
	}
	stub.mu.Lock()
	waits := append([]time.Duration(nil), stub.waits...)
	stub.mu.Unlock()
	if want := []time.Duration{0, time.Hour, time.Hour}; !reflect.DeepEqual(waits, want) {
		t.Fatalf("the reads after the setup waited %v, want %v (no first wait of the start; then hourly)", waits, want)
	}
	if kept := vpnForwardFilterKept(p.setting(ctx, settingVPNForwardFilter)); kept.State != transport.VPNForwardFilterNone {
		t.Fatalf("kept=%+v", kept)
	}

	// A read that runs already is asked to read once more, not doubled.
	p.vpnForwardFilter.mu.Lock()
	p.vpnForwardFilter.running = true
	p.vpnForwardFilter.mu.Unlock()
	p.watchVPNForwardFilter()
	p.vpnForwardFilter.mu.Lock()
	again := p.vpnForwardFilter.again
	p.vpnForwardFilter.running, p.vpnForwardFilter.again = false, false
	p.vpnForwardFilter.mu.Unlock()
	if !again {
		t.Fatal("a second read was started beside the running one")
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
	mu        sync.Mutex
	status    transport.VPNStatusResponse
	statusErr error
	// statuses, when set, are the reads in turn (the last one repeats).
	statuses []transport.VPNStatusResponse
	reads    int
	begins   int
	busy     bool
	calls    int
	answers  []transport.VPNForwardFilterResponse
	agentErr error
	sleeps   []time.Duration
	// waits is the time slept before each read (alpha.165: the hourly wait
	// is slept in two-minute steps); slept is what was slept since the last.
	waits []time.Duration
	slept time.Duration
	// guard is the VPN rules guard's state the guard read answers (alpha.165);
	// guardReads counts those reads.
	guard      string
	guardReads int
	// duringSleep, when set, runs after each sleep (a page read meanwhile).
	duringSleep func()
}

func stubVPNForwardFilter(t *testing.T, p *Panel, stub *vpnFilterStub) {
	t.Helper()
	previousBegin, previousAgent, previousStatus, previousSleep := vpnForwardFilterBegin, vpnForwardFilterThroughAgent, vpnForwardFilterStatus, vpnForwardFilterSleep
	previousGuard := vpnRulesGuardRead
	t.Cleanup(func() {
		vpnForwardFilterBegin, vpnForwardFilterThroughAgent, vpnForwardFilterStatus, vpnForwardFilterSleep = previousBegin, previousAgent, previousStatus, previousSleep
		vpnRulesGuardRead = previousGuard
	})
	vpnRulesGuardRead = func(*Panel, context.Context) string {
		stub.mu.Lock()
		defer stub.mu.Unlock()
		stub.guardReads++
		return stub.guard
	}
	vpnForwardFilterBegin = func(*Panel, context.Context) (func(), bool) {
		stub.mu.Lock()
		defer stub.mu.Unlock()
		stub.begins++
		if stub.busy {
			return nil, false
		}
		return func() {}, true
	}
	vpnForwardFilterThroughAgent = func(*Panel, context.Context) (transport.VPNForwardFilterResponse, error) {
		stub.mu.Lock()
		defer stub.mu.Unlock()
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
	vpnForwardFilterStatus = func(*Panel, context.Context) (transport.VPNStatusResponse, error) {
		stub.mu.Lock()
		defer stub.mu.Unlock()
		stub.reads++
		stub.waits = append(stub.waits, stub.slept)
		stub.slept = 0
		if len(stub.statuses) > 0 {
			status := stub.statuses[0]
			if len(stub.statuses) > 1 {
				stub.statuses = stub.statuses[1:]
			}
			return status, stub.statusErr
		}
		return stub.status, stub.statusErr
	}
	vpnForwardFilterSleep = func(wait time.Duration) {
		stub.mu.Lock()
		stub.sleeps = append(stub.sleeps, wait)
		stub.slept += wait
		during := stub.duringSleep
		stub.mu.Unlock()
		if during != nil {
			during()
		}
	}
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
		// No CelikPanel VPN: no hourly read afterwards either.
		if p.runVPNForwardFilterAttempts() {
			t.Errorf("%s: the attempts asked for the hourly read", name)
		}
		if stub.begins != 0 || stub.calls != 0 || p.setting(ctx, settingVPNForwardFilter) != "" {
			t.Errorf("%s: begins=%d calls=%d kept=%q", name, stub.begins, stub.calls, p.setting(ctx, settingVPNForwardFilter))
		}
	}

	p := newDNSPanelForTest(t)
	stub := &vpnFilterStub{status: vpnStatusNeither, busy: true}
	stubVPNForwardFilter(t, p, stub)
	if !p.runVPNForwardFilterAttempts() {
		t.Fatal("a VPN the step could not reach gets no hourly read")
	}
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
	if !s.runVPNForwardFilterAttempts() {
		t.Fatal("a VPN with the filter applied gets no hourly read")
	}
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
	if g.runVPNForwardFilterAttempts() || vpnForwardFilterLineStands(g.setting(ctx, settingVPNForwardFilter)) || stub.begins != 0 {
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
