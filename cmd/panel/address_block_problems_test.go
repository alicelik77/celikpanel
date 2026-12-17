package main

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/sitesandbox"
	"github.com/alicelik/celikpanel/internal/transport"
)

// TestTheAddressBlockStepsLinesSayWhoActs (10 Dec 2026; fix round 1, 11 Dec
// 2026): the step's answer becomes Problems now lines of one kind, one line
// per reason code, each with its own actor: the owner's changed unit files
// and a unit without CelikPanel's header (the server owner; the line to add
// is named), units that wait by themselves, verified failures and units of an
// earlier generation (the administrator), and a reload systemd refused. No
// line carries the Agent's English detail. A step with nothing left to say
// has no line, and a read again keeps the step's answer.
func TestTheAddressBlockStepsLinesSayWhoActs(t *testing.T) {
	if got := addressBlockProblems(nil, ""); len(got) != 0 {
		t.Fatalf("no answer gave %v", got)
	}
	if got := addressBlockProblems(&transport.SideDoorsAddressBlock{Added: 4, Already: 2, Older: 1}, ""); len(got) != 0 {
		t.Fatalf("a whole step gave %v", got)
	}
	block := &transport.SideDoorsAddressBlock{
		CheckedAt:    "2026-12-11T01:00:00.000Z",
		Added:        1,
		OwnerChanged: []string{"/etc/systemd/system/celikrt-6.service"},
		Units: []transport.SideDoorsAddressBlockUnit{
			{Unit: "celikrt-5.service", Reason: transport.AddressBlockBusy},
			{Unit: "celikrt-7.service", Reason: transport.AddressBlockBusy},
			{Unit: "celikapp-3.service", Reason: transport.AddressBlockWriteFailed},
			{Unit: "celiksvc-4.service", Reason: transport.AddressBlockOlder},
			{Unit: "celikrt-9.service", Reason: transport.AddressBlockNoHeader},
			{Unit: "celikrt-10.service", Reason: "from_a_newer_agent"},
		},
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
	// Fix round 2 (MINOR 3): the code from a newer Agent is its own plain line
	// ("unknown"), not dropped and not a verified failure.
	actors := map[string]string{
		"owner_changed": "server_owner", "no_header": "server_owner",
		"busy": "administrator", "write_failed": "administrator", "older": "administrator", "reload": "administrator",
		"unknown": "administrator",
	}
	if len(byReason) != len(actors) {
		t.Fatalf("lines = %+v", lines)
	}
	for reason, actor := range actors {
		line := byReason[reason]
		if line.Actor != actor || line.Detail != "" || line.ObservedAt != block.CheckedAt || line.Key != "site_address_block:"+reason {
			t.Fatalf("%s: %+v", reason, line)
		}
	}
	if owner := byReason["owner_changed"]; owner.Subject != "/etc/systemd/system/celikrt-6.service" || owner.Name != sitesandbox.AddressBlockLine() {
		t.Fatalf("owner line = %+v", owner)
	}
	if busy := byReason["busy"]; busy.Subject != "celikrt-5.service, celikrt-7.service" || busy.Value != 2 {
		t.Fatalf("busy line = %+v", busy)
	}
	if headless := byReason["no_header"]; headless.Subject != "celikrt-9.service" || headless.Name != sitesandbox.AddressBlockLine() {
		t.Fatalf("no-header line = %+v", headless)
	}
	if reload := byReason["reload"]; reload.Subject != "systemctl daemon-reload" {
		t.Fatalf("reload line = %+v", reload)
	}
	if unknown := byReason["unknown"]; unknown.Subject != "celikrt-10.service" {
		t.Fatalf("unknown line = %+v", unknown)
	}
	if _, ordered := problemKindOrder["site_address_block"]; !ordered {
		t.Fatal("the kind has no place in Problems now's order")
	}
	// A whole step not run names no unit and has its own code.
	for _, code := range []string{transport.AddressBlockUpdateRunning, transport.AddressBlockMoveRunning, transport.AddressBlockJournalUnreadable} {
		whole := addressBlockProblems(&transport.SideDoorsAddressBlock{Run: code}, "")
		if len(whole) != 1 || whole[0].Reason != code || whole[0].Subject != "" || whole[0].Actor != "administrator" {
			t.Fatalf("%s: %+v", code, whole)
		}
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

// TestWhereTheBlockIsNotWrittenOnlyWhatIsLeftToTakeOutIsNamed (fix round 1,
// decision 1): with a resolver inside the refused addresses (Off), the
// owner's units are not named, a unit whose line could not be taken out yet
// is named as waiting or as a verified failure, a whole run keeps its own
// code, and the lines carry the title for that server.
func TestWhereTheBlockIsNotWrittenOnlyWhatIsLeftToTakeOutIsNamed(t *testing.T) {
	got := addressBlockProblems(&transport.SideDoorsAddressBlock{
		Off:          true,
		Removed:      2,
		OwnerChanged: []string{"/etc/systemd/system/celikrt-6.service"},
		Units: []transport.SideDoorsAddressBlockUnit{
			{Unit: "celikrt-5.service", Reason: transport.AddressBlockBusy},
			{Unit: "celikrt-8.service", Reason: transport.AddressBlockInMove},
			{Unit: "celikapp-3.service", Reason: transport.AddressBlockUnexpectedForm},
		},
		ReloadFailed: "exit status 1",
	}, "2026-12-11T01:00:00.000Z")
	byReason := map[string]monitoringProblem{}
	for _, line := range got {
		byReason[line.Reason] = line
		if line.Name != "off" {
			t.Fatalf("a line without the title of a server where the block is not written: %+v", line)
		}
	}
	if len(byReason) != 3 || byReason["off_waits"].Subject != "celikrt-5.service, celikrt-8.service" ||
		byReason["off_failed"].Subject != "celikapp-3.service" || byReason["reload_off"].Value != 2 {
		t.Fatalf("lines = %+v", got)
	}
	whole := addressBlockProblems(&transport.SideDoorsAddressBlock{Off: true, Run: transport.AddressBlockUpdateRunning}, "")
	if len(whole) != 1 || whole[0].Reason != transport.AddressBlockUpdateRunning {
		t.Fatalf("a whole run = %+v", whole)
	}
}

// TestWhereTheBlockIsNotWrittenAUnitThatStillCarriesItIsNamed (fix round 2,
// decisions 2, 3 and 5): with the block off, a unit file the step may not
// write that still carries the line is named for the server owner; a unit of
// an earlier generation that carries it is named for the administrator's
// sandbox refresh; a unit systemd could not be asked about waits; a code
// from a newer Agent is its own plain line in both directions, for a unit
// and for a whole run, never a verified failure.
func TestWhereTheBlockIsNotWrittenAUnitThatStillCarriesItIsNamed(t *testing.T) {
	for _, off := range []bool{true, false} {
		got := addressBlockProblems(&transport.SideDoorsAddressBlock{
			Off: off,
			Units: []transport.SideDoorsAddressBlockUnit{
				{Unit: "/etc/systemd/system/celikrt-6.service", Reason: transport.AddressBlockStillCarries},
				{Unit: "/etc/systemd/system/celikcron-7-2.service", Reason: transport.AddressBlockStillCarries},
				{Unit: "celikrt-8.service", Reason: transport.AddressBlockOlder},
				{Unit: "celikrt-9.service", Reason: transport.AddressBlockNotReadNow},
				{Unit: "celikrt-10.service", Reason: "from_a_newer_agent"},
			},
			Run: "another_newer_code",
		}, "2026-12-11T01:00:00.000Z")
		byReason := map[string]monitoringProblem{}
		for _, line := range got {
			byReason[line.Reason] = line
		}
		older := "older"
		if off {
			older = "older_off"
		}
		want := map[string]struct{ actor, subject string }{
			"still_carries": {"server_owner", "/etc/systemd/system/celikrt-6.service, /etc/systemd/system/celikcron-7-2.service"},
			older:           {"administrator", "celikrt-8.service"},
			"not_read_now":  {"administrator", "celikrt-9.service"},
			"unknown":       {"administrator", "celikrt-10.service"},
			"unknown_run":   {"administrator", ""},
		}
		if len(byReason) != len(want) {
			t.Fatalf("off=%v: lines = %+v", off, got)
		}
		for reason, w := range want {
			line, ok := byReason[reason]
			if !ok || line.Actor != w.actor || line.Subject != w.subject {
				t.Errorf("off=%v %s: %+v", off, reason, line)
			}
		}
		if _, failed := byReason["off_failed"]; failed {
			t.Fatalf("off=%v: a line was worded as a verified failure: %+v", off, got)
		}
	}
}

// TestTheNotesChangeNoGateOfTheProgramsAndNoAcceptance (fix round 2,
// decision 1): the Panel's gates read the level and the gaps of the Agent's
// answer, never its notes. The refusal of create, settings, deploy, Start,
// Restart and a restore's start (runtimeLevelRefusal) and the mail words'
// host state (mailSubmissionForHost) answer the same with and without the
// two notes, for an offering accepted at full and one accepted at reduced
// with bpf_missing before this release.
func TestTheNotesChangeNoGateOfTheProgramsAndNoAcceptance(t *testing.T) {
	hosts := []transport.SandboxCapsResponse{
		{Level: "full", Gaps: []string{}, EgressFile: transport.SiteFileManagedUnchanged},
		{Level: "reduced", Gaps: []string{"bpf_missing"}},
		{Level: "reduced", Gaps: []string{"bpf_missing", "nft_cgroup_missing"}},
	}
	offers := []runtimeOffering{
		{AcceptedLevel: "full"},
		{AcceptedLevel: "reduced", AcceptedGaps: []string{"bpf_missing"}},
	}
	for _, plain := range hosts {
		with := plain
		with.Notes = []string{string(sitesandbox.NoteResolverInBlock), string(sitesandbox.NoteContainer)}
		with.Caps.ResolverInBlock, with.Caps.Container = "169.254.169.254", "lxc"
		for _, o := range offers {
			if a, b := runtimeLevelRefusal(plain, o), runtimeLevelRefusal(with, o); a != b {
				t.Errorf("%+v %+v: %q, without the notes %q", plain.Gaps, o, b, a)
			}
		}
		for _, recorded := range []string{"", transport.MailSubmissionOurs} {
			if a, b := mailSubmissionForHost(recorded, plain, true), mailSubmissionForHost(recorded, with, true); a != b {
				t.Errorf("%+v mail %q: %q, without the notes %q", plain.Gaps, recorded, b, a)
			}
		}
	}
	// The acceptance recorded before this release holds where both notes stand.
	ubuntu := transport.SandboxCapsResponse{Level: "reduced", Gaps: []string{"bpf_missing"},
		Notes: []string{"resolver_in_block", "container"}}
	if refusal := runtimeLevelRefusal(ubuntu, offers[1]); refusal != "" {
		t.Fatalf("an earlier acceptance was refused: %s", refusal)
	}
}

// TestTheHourlyRetryAsksOnlyWhenDueAndKeepsTheOtherParts (fix round 2,
// re-check MINOR 6): the Panel's hourly retry asks the Agent for the address
// block's own scope only while the kept answer is due, and records only that
// part: the tools and the other parts of the kept state stay as they were.
func TestTheHourlyRetryAsksOnlyWhenDueAndKeepsTheOtherParts(t *testing.T) {
	panel, _, _, _ := newServiceStateAtomicPanel(t)
	saved, savedQuiet := closeSideDoorsThroughAgent, backgroundHostQuiet
	t.Cleanup(func() { closeSideDoorsThroughAgent, backgroundHostQuiet = saved, savedQuiet })
	backgroundHostQuiet = func(*Panel, context.Context) bool { return true }
	var asked []string
	closeSideDoorsThroughAgent = func(_ *Panel, _ context.Context, reclose, version string) (transport.SideDoorsResponse, error) {
		asked = append(asked, reclose+":"+version)
		return transport.SideDoorsResponse{State: &transport.SideDoorsState{
			Scope: transport.SideDoorsScopeAddressBlock, CheckedAt: "2026-12-11T02:00:00.000Z",
			AddressBlock: &transport.SideDoorsAddressBlock{CheckedAt: "2026-12-11T02:00:00.000Z", Added: 1},
		}}, nil
	}
	ctx := context.Background()
	kept := transport.SideDoorsState{
		CheckedAt:    "2026-12-11T00:00:00.000Z",
		Tools:        []transport.SideDoorsTool{{Tool: "phpmyadmin", State: "moved"}},
		AddressBlock: &transport.SideDoorsAddressBlock{Added: 3},
	}
	if !panel.recordSideDoorsState(ctx, &kept) {
		t.Fatal("the kept state was not recorded")
	}
	on := true
	panel.retryAddressBlockIfDue(&on)
	panel.retryAddressBlockIfDue(nil)
	if len(asked) != 0 {
		t.Fatalf("asked = %q while nothing was due", asked)
	}
	kept.AddressBlock = &transport.SideDoorsAddressBlock{Units: []transport.SideDoorsAddressBlockUnit{{Unit: "celikrt-5.service", Reason: "busy"}}}
	if !panel.recordSideDoorsState(ctx, &kept) {
		t.Fatal("the kept state was not recorded")
	}
	panel.retryAddressBlockIfDue(&on)
	if strings.Join(asked, "|") != transport.SideDoorsReCloseAddressBlockAuto+":" {
		t.Fatalf("asked = %q", asked)
	}
	var now transport.SideDoorsState
	if err := json.Unmarshal([]byte(panel.setting(ctx, settingSideDoorsState)), &now); err != nil {
		t.Fatal(err)
	}
	if now.AddressBlock == nil || now.AddressBlock.Added != 1 || len(now.AddressBlock.Units) != 0 {
		t.Fatalf("the part was not replaced: %+v", now.AddressBlock)
	}
	if len(now.Tools) != 1 || now.Tools[0].Tool != "phpmyadmin" || now.CheckedAt != kept.CheckedAt {
		t.Fatalf("the retry changed another part: %+v", now)
	}
	// Not quiet: nothing is asked, the next hour tries again.
	backgroundHostQuiet = func(*Panel, context.Context) bool { return false }
	asked = nil
	kept.AddressBlock = &transport.SideDoorsAddressBlock{Run: transport.AddressBlockUpdateRunning}
	panel.recordSideDoorsState(ctx, &kept)
	panel.retryAddressBlockIfDue(&on)
	if len(asked) != 0 {
		t.Fatalf("asked = %q while the server was not quiet", asked)
	}
}

// TestTheHourlyRetryRunsWhileTheAgentOwesAnAccountView (R7): with nothing
// due in the kept answer, the hourly check still runs the part (and with it
// the site view step) while the Agent's read says its site view record owes a
// unit its account view.
func TestTheHourlyRetryRunsWhileTheAgentOwesAnAccountView(t *testing.T) {
	panel, _, _, _ := newServiceStateAtomicPanel(t)
	saved, savedQuiet := closeSideDoorsThroughAgent, backgroundHostQuiet
	t.Cleanup(func() { closeSideDoorsThroughAgent, backgroundHostQuiet = saved, savedQuiet })
	backgroundHostQuiet = func(*Panel, context.Context) bool { return true }
	var asked []string
	closeSideDoorsThroughAgent = func(_ *Panel, _ context.Context, reclose, version string) (transport.SideDoorsResponse, error) {
		asked = append(asked, reclose)
		return transport.SideDoorsResponse{State: &transport.SideDoorsState{
			Scope: transport.SideDoorsScopeAddressBlock, CheckedAt: "2026-12-17T02:00:00.000Z",
			AddressBlock: &transport.SideDoorsAddressBlock{CheckedAt: "2026-12-17T02:00:00.000Z"},
		}}, nil
	}
	ctx := context.Background()
	kept := transport.SideDoorsState{CheckedAt: "2026-12-17T00:00:00.000Z", AddressBlock: &transport.SideDoorsAddressBlock{Added: 3}}
	if !panel.recordSideDoorsState(ctx, &kept) {
		t.Fatal("the kept state was not recorded")
	}
	on := true
	panel.retryAddressBlockOrSiteViewIfDue(&on, false)
	if len(asked) != 0 {
		t.Fatalf("asked = %q while nothing was due", asked)
	}
	panel.retryAddressBlockOrSiteViewIfDue(&on, true)
	if strings.Join(asked, "|") != transport.SideDoorsReCloseAddressBlockAuto {
		t.Fatalf("asked = %q, want one run while a unit is owed its account view", asked)
	}
}

// TestTheHourlyCheckRunsTheAddressBlockPartOnlyWhenDue (fix round 1, decision
// 2): due while the kept answer names something or the host's condition is
// not the one it was decided under; the check replaces only that part of the
// kept state.
func TestTheHourlyCheckRunsTheAddressBlockPartOnlyWhenDue(t *testing.T) {
	on, off := true, false
	for name, c := range map[string]struct {
		kept *transport.SideDoorsAddressBlock
		on   *bool
		due  bool
	}{
		"no cgroup v2, nothing kept":       {nil, nil, false},
		"nothing kept yet":                 {nil, &on, true},
		"settled":                          {&transport.SideDoorsAddressBlock{Added: 3}, &on, false},
		"settled off":                      {&transport.SideDoorsAddressBlock{Off: true, Removed: 3}, &off, false},
		"a resolver came":                  {&transport.SideDoorsAddressBlock{Added: 3}, &off, true},
		"the resolver left":                {&transport.SideDoorsAddressBlock{Off: true}, &on, true},
		"a unit waits":                     {&transport.SideDoorsAddressBlock{Units: []transport.SideDoorsAddressBlockUnit{{Unit: "celikrt-5.service", Reason: "busy"}}}, &on, true},
		"not run":                          {&transport.SideDoorsAddressBlock{Run: transport.AddressBlockUpdateRunning}, &on, true},
		"owner changed":                    {&transport.SideDoorsAddressBlock{OwnerChanged: []string{"/x"}}, &on, true},
		"reload refused":                   {&transport.SideDoorsAddressBlock{ReloadFailed: "exit status 1"}, &on, true},
		"an older Agent's read, no answer": {&transport.SideDoorsAddressBlock{Added: 1}, nil, false},
	} {
		if got := addressBlockDue(c.kept, c.on); got != c.due {
			t.Errorf("%s: due = %v, want %v", name, got, c.due)
		}
	}

	kept := transport.SideDoorsState{
		CheckedAt:    "2026-12-11T00:00:00.000Z",
		Tools:        []transport.SideDoorsTool{{Tool: "phpmyadmin", State: "moved"}},
		AddressBlock: &transport.SideDoorsAddressBlock{Units: []transport.SideDoorsAddressBlockUnit{{Unit: "celikrt-5.service", Reason: "busy"}}},
		TasksHeld:    []transport.SideDoorsTasksHeld{{SiteID: 3}},
	}
	merged := mergeSideDoorsState(kept, transport.SideDoorsState{
		Scope:        transport.SideDoorsScopeAddressBlock,
		CheckedAt:    "2026-12-11T01:00:00.000Z",
		AddressBlock: &transport.SideDoorsAddressBlock{Added: 1},
		TasksHeld:    []transport.SideDoorsTasksHeld{{SiteID: 3}, {SiteID: 4}},
	})
	if merged.AddressBlock == nil || merged.AddressBlock.Added != 1 || len(merged.AddressBlock.Units) != 0 {
		t.Fatalf("the part was not replaced: %+v", merged.AddressBlock)
	}
	if len(merged.Tools) != 1 || merged.CheckedAt != kept.CheckedAt || len(merged.TasksHeld) != 2 {
		t.Fatalf("the check changed another part: %+v", merged)
	}
}

// TestTheAddressBlockAlertSaysWhatIsTrue (fix round 1, decision 3; review B,
// M-8): the reload's mail says the files were changed and systemd has not
// read them; a whole run says CelikPanel could not bring it up to date; the
// units' mail names them. Each in English and Turkish.
func TestTheAddressBlockAlertSaysWhatIsTrue(t *testing.T) {
	for subject, want := range map[string]string{
		"systemctl daemon-reload": "systemd has not read them yet",
		"":                        "could not bring the block",
		"celikrt-5.service":       "(celikrt-5.service)",
	} {
		en, tr := alertLine(pendingAlertMail{kind: "site_address_block", subject: subject})
		if !strings.Contains(en, want) || tr == "" || tr == en {
			t.Errorf("%q: %q / %q", subject, en, tr)
		}
		if strings.Contains(strings.ToLower(en), "do not carry") {
			t.Errorf("%q: the earlier sentence: %q", subject, en)
		}
	}
}
