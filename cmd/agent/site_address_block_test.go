package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/serviceapps"
	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/sitesandbox"
	"github.com/alicelik/celikpanel/internal/transport"
)

// addressBlockHost is a unit folder, a PHP unit folder, a ledger and a
// systemctl that records every call (and says NeedDaemonReload=needReload).
// For the units the step may not write it answers, as systemd does, one
// block per unit with Id, Names and IPAddressDeny (loaded: the unit's
// IPAddressDeny value as systemd prints it; absent: none, which systemd
// leaves out); showErr makes that read fail.
type addressBlockHost struct {
	units, php string
	calls      []string
	needReload bool
	reloadErr  bool
	loaded     map[string]string
	showErr    bool
}

func newAddressBlockHost(t *testing.T) *addressBlockHost {
	t.Helper()
	base := t.TempDir()
	h := &addressBlockHost{units: filepath.Join(base, "units"), php: filepath.Join(base, "php")}
	for _, dir := range []string{h.units, h.php} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	oldUnits, oldPHP, oldLedger, oldJournal := sandboxUnitDir, perSitePHPUnitDir, sandboxLedgerPath, siteMoveJournalPath
	oldSystemctl, oldClaim, oldWait := appUnitSystemctl, addressBlockClaim, addressBlockLockWait
	t.Cleanup(func() {
		sandboxUnitDir, perSitePHPUnitDir, sandboxLedgerPath, siteMoveJournalPath = oldUnits, oldPHP, oldLedger, oldJournal
		appUnitSystemctl, addressBlockClaim, addressBlockLockWait = oldSystemctl, oldClaim, oldWait
	})
	sandboxUnitDir = func() (string, error) { return h.units, nil }
	perSitePHPUnitDir = h.php
	sandboxLedgerPath = filepath.Join(base, "native-files.json")
	siteMoveJournalPath = filepath.Join(base, "site-slice-move.json")
	addressBlockClaim = func() (string, func()) { return "", func() {} }
	addressBlockLockWait = 200 * time.Millisecond
	appUnitSystemctl = func(args ...string) ([]byte, error) {
		h.calls = append(h.calls, strings.Join(args, " "))
		if len(args) > 0 && args[0] == "daemon-reload" && h.reloadErr {
			return []byte("Access denied"), os.ErrPermission
		}
		if len(args) > 0 && args[0] == "show" && args[len(args)-1] == "--property=Id,Names,IPAddressDeny" {
			if h.showErr {
				return []byte("Failed to connect to bus"), os.ErrPermission
			}
			var blocks []string
			for _, unit := range args[1 : len(args)-1] {
				// systemd prints the service properties before Id.
				block := "Names=" + unit + "\n"
				if deny := h.loaded[unit]; deny != "" {
					block = "IPAddressDeny=" + deny + "\n" + block
				}
				blocks = append(blocks, block+"Id="+unit)
			}
			return []byte(strings.Join(blocks, "\n\n") + "\n"), nil
		}
		if len(args) > 0 && args[0] == "show" {
			value := "no"
			if h.needReload {
				value = "yes"
			}
			var out []string
			for range args[1 : len(args)-1] {
				out = append(out, "NeedDaemonReload="+value)
			}
			return []byte(strings.Join(out, "\n\n")), nil
		}
		return nil, nil
	}
	return h
}

// oldUnitBody is a unit body of the current generation as a release before
// this one wrote it where systemd lacks its BPF framework: no address block.
func oldUnitBody(unit string, generation int) string {
	return "# A unit written by CelikPanel.\n" + sitesandbox.GenerationMarker + strconv.Itoa(generation) + "\n" +
		"[Unit]\nDescription=" + unit + "\n\n[Service]\nUser=site_test\nSlice=system.slice\n" +
		"InaccessiblePaths=-/run/celikpanel -/root\nLogRateLimitIntervalSec=30s\nLogRateLimitBurst=1000\n" +
		"SocketBindDeny=any\n\n[Install]\nWantedBy=multi-user.target\n"
}

func writeAddressBlockUnit(t *testing.T, dir, unit, text string) string {
	t.Helper()
	path := filepath.Join(dir, unit)
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func readAddressBlockUnit(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func cgroupCaps() sitesandbox.Caps {
	// Ubuntu 24.04: systemd 255 without the BPF framework.
	return sitesandbox.Caps{SystemdVersion: 255, CgroupV2: true, NFTSocketCgroup: true}
}

// TestTheAddressBlockStepAddsTheLineInPlaceAndRestartsNothing: CelikPanel's
// own unchanged units of the current generation get the one line right after
// InaccessiblePaths=, sealed again; a unit the owner changed and one of an
// earlier generation are left byte for byte; one daemon-reload; nothing is
// started, stopped or restarted; the PHP unit's ledger entry follows.
func TestTheAddressBlockStepAddsTheLineInPlaceAndRestartsNothing(t *testing.T) {
	h := newAddressBlockHost(t)
	program := writeAddressBlockUnit(t, h.units, "celikrt-5.service", siteUnitSeal("celikrt-5.service", oldUnitBody("celikrt-5", 3)))
	app := writeAddressBlockUnit(t, h.units, "celiksvc-9.service", serviceapps.Seal(oldUnitBody("celiksvc-9", 3)))
	carrying, _ := unitBodyWithAddressBlock(oldUnitBody("celikapp-7", 3))
	node := writeAddressBlockUnit(t, h.units, "celikapp-7.service", siteUnitSeal("celikapp-7.service", carrying))
	ownerText := siteUnitSeal("celikrt-6.service", oldUnitBody("celikrt-6", 3)) + "Environment=OWNER=1\n"
	owner := writeAddressBlockUnit(t, h.units, "celikrt-6.service", ownerText)
	olderText := siteUnitSeal("celikrt-8.service", oldUnitBody("celikrt-8", 2))
	older := writeAddressBlockUnit(t, h.units, "celikrt-8.service", olderText)
	phpUnit := services.PerSitePHPUnit(12)
	php := writeAddressBlockUnit(t, h.php, phpUnit, siteUnitSeal(phpUnit, oldUnitBody("celikphp-12", 3)))
	if err := setSandboxLedgerEntry(php, perSitePHPUnitLedgerKind, sha256Text(oldUnitBody("celikphp-12", 3))); err != nil {
		t.Fatal(err)
	}
	nodeBefore := readAddressBlockUnit(t, node)

	got := addAddressBlockToSiteUnits(cgroupCaps())
	if got == nil || got.Off || got.Added != 3 || got.Already != 1 || got.Older != 1 || got.Run != "" || got.ReloadFailed != "" || got.CheckedAt == "" {
		t.Fatalf("state = %+v", got)
	}
	// The unit of an earlier generation is named for what it is (fix round 1,
	// decision 5), never as changed by the owner.
	if len(got.Units) != 1 || got.Units[0] != (transport.SideDoorsAddressBlockUnit{Unit: "celikrt-8.service", Reason: transport.AddressBlockOlder}) {
		t.Fatalf("named units = %+v", got.Units)
	}
	if len(got.OwnerChanged) != 1 || got.OwnerChanged[0] != owner {
		t.Fatalf("owner-changed units = %v", got.OwnerChanged)
	}
	for _, path := range []string{program, app, php} {
		text := readAddressBlockUnit(t, path)
		unit := filepath.Base(path)
		body, ours := siteUnitSealedBody(unit, text)
		if !ours {
			t.Fatalf("%s: the seal no longer verifies", unit)
		}
		// 13 Dec 2026: the same write gives the logins' hidden path, the
		// line's last word.
		if !strings.Contains(body, "\nInaccessiblePaths=-/run/celikpanel -/root -/run/celikpanel-ftp\n"+sitesandbox.AddressBlockLine()+"\nLogRateLimitIntervalSec=30s\n") {
			t.Fatalf("%s: the line is not right after InaccessiblePaths=:\n%s", unit, body)
		}
		if strings.Count(body, "IPAddressDeny=") != 1 || serviceapps.UnitGeneration(text) != sitesandbox.Generation {
			t.Fatalf("%s: one line and the same generation expected:\n%s", unit, text)
		}
	}
	if readAddressBlockUnit(t, owner) != ownerText || readAddressBlockUnit(t, older) != olderText {
		t.Fatal("a unit the step must not change was changed")
	}
	// The unit that already carried the block got only the hidden path, and is
	// counted as already in the block's form.
	hiddenNode, _ := unitBodyHidingLoginJails(carrying)
	if readAddressBlockUnit(t, node) == nodeBefore || readAddressBlockUnit(t, node) != siteUnitSeal("celikapp-7.service", hiddenNode) {
		t.Fatalf("the unit that carried the block did not get exactly the hidden path:\n%s", readAddressBlockUnit(t, node))
	}
	if entry := readSandboxLedger()[php]; entry.Kind != perSitePHPUnitLedgerKind || entry.RenderSHA256 == sha256Text(oldUnitBody("celikphp-12", 3)) {
		t.Fatalf("the PHP unit's ledger entry did not follow its body: %+v", entry)
	}
	reloads := 0
	for _, call := range h.calls {
		verb := strings.Fields(call)[0]
		switch verb {
		case "daemon-reload":
			reloads++
		case "show":
		default:
			t.Fatalf("the step ran systemctl %s; it may only read and reload", call)
		}
	}
	if reloads != 1 {
		t.Fatalf("%d reloads, want exactly one: %v", reloads, h.calls)
	}

	// Safe to repeat: nothing is written again and nothing is reloaded.
	h.calls = nil
	before := readAddressBlockUnit(t, program)
	again := addAddressBlockToSiteUnits(cgroupCaps())
	if again.Added != 0 || again.Already != 4 || again.Older != 1 || len(again.OwnerChanged) != 1 {
		t.Fatalf("second run = %+v", again)
	}
	if readAddressBlockUnit(t, program) != before {
		t.Fatal("a second run changed a unit")
	}
	for _, call := range h.calls {
		if strings.HasPrefix(call, "daemon-reload") {
			t.Fatalf("a second run reloaded systemd with nothing to read: %v", h.calls)
		}
	}
}

// TestTheAddressBlockStepReloadsWhatAnEarlierStartWroteButSystemdDidNotRead:
// a reload that failed is said, the files keep the line, and the next start
// reloads once systemd says a unit's file is newer than what it read.
func TestTheAddressBlockStepReloadsWhatAnEarlierStartWroteButSystemdDidNotRead(t *testing.T) {
	h := newAddressBlockHost(t)
	path := writeAddressBlockUnit(t, h.units, "celikrt-5.service", siteUnitSeal("celikrt-5.service", oldUnitBody("celikrt-5", 3)))
	h.reloadErr = true
	first := addAddressBlockToSiteUnits(cgroupCaps())
	if first.Added != 1 || !strings.Contains(first.ReloadFailed, "daemon-reload") {
		t.Fatalf("first = %+v", first)
	}
	if !unitBodyCarriesAddressBlock(readAddressBlockUnit(t, path)) {
		t.Fatal("the written file lost the line")
	}
	h.reloadErr, h.needReload, h.calls = false, true, nil
	second := addAddressBlockToSiteUnits(cgroupCaps())
	if second.Added != 0 || second.Already != 1 || second.ReloadFailed != "" {
		t.Fatalf("second = %+v", second)
	}
	if strings.Join(h.calls, "|") != "show celikrt-5.service --property=NeedDaemonReload|daemon-reload" {
		t.Fatalf("calls = %v", h.calls)
	}
}

// TestTheAddressBlockStepLeavesWhatItMayNotTouch: a unit whose program or
// site is being changed, a unit a kept move record names, a host without the
// unified hierarchy, and a step the panel's update or a move holds off.
func TestTheAddressBlockStepLeavesWhatItMayNotTouch(t *testing.T) {
	h := newAddressBlockHost(t)
	text := siteUnitSeal("celikrt-5.service", oldUnitBody("celikrt-5", 3))
	busy := writeAddressBlockUnit(t, h.units, "celikrt-5.service", text)
	moved := writeAddressBlockUnit(t, h.units, "celikrt-6.service", siteUnitSeal("celikrt-6.service", oldUnitBody("celikrt-6", 3)))
	raw, _ := json.Marshal(siteMoveJournal{Version: 2, SiteID: 3, Units: []siteMoveJournalUnit{{Unit: "celikrt-6.service"}}})
	if err := os.WriteFile(siteMoveJournalPath, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	lock := runtimeAppLocks.of(5)
	lock.Lock()
	got := addAddressBlockToSiteUnits(cgroupCaps())
	lock.Unlock()
	want := []transport.SideDoorsAddressBlockUnit{
		{Unit: "celikrt-5.service", Reason: transport.AddressBlockBusy},
		{Unit: "celikrt-6.service", Reason: transport.AddressBlockInMove},
	}
	if got.Added != 0 || got.Run != "" || len(got.Units) != 2 || got.Units[0] != want[0] || got.Units[1] != want[1] {
		t.Fatalf("state = %+v", got)
	}
	if readAddressBlockUnit(t, busy) != text || unitBodyCarriesAddressBlock(readAddressBlockUnit(t, moved)) {
		t.Fatal("a unit the step had to leave was changed")
	}
	for _, call := range h.calls {
		if strings.HasPrefix(call, "daemon-reload") {
			t.Fatal("nothing was written, yet systemd was reloaded")
		}
	}

	if got := addAddressBlockToSiteUnits(sitesandbox.Caps{SystemdVersion: 255, BPFFramework: true}); got != nil {
		t.Fatalf("a host without cgroup v2 answered %+v", got)
	}

	_ = os.Remove(siteMoveJournalPath)
	// Every refusal of the move's claim has its own code (fix round 1,
	// decision 3); none reuses the move's refusal sentence.
	for refusal, code := range map[string]string{
		"update_running":    transport.AddressBlockUpdateRunning,
		"update_finishing":  transport.AddressBlockUpdateRunning,
		"update_unreadable": transport.AddressBlockUpdateUnknown,
	} {
		addressBlockClaim = func() (string, func()) { return refusal, nil }
		refused := addAddressBlockToSiteUnits(cgroupCaps())
		if refused.Added != 0 || refused.Run != code || len(refused.Units) != 0 {
			t.Fatalf("%s: refused = %+v", refusal, refused)
		}
	}
	oldClaimWait := addressBlockClaimWait
	t.Cleanup(func() { addressBlockClaimWait = oldClaimWait })
	addressBlockClaimWait = 0
	addressBlockClaim = func() (string, func()) { return "another_move", nil }
	if refused := addAddressBlockToSiteUnits(cgroupCaps()); refused.Run != transport.AddressBlockMoveRunning {
		t.Fatalf("another move: %+v", refused)
	}
	if readAddressBlockUnit(t, busy) != text {
		t.Fatal("a refused step changed a unit")
	}
}

// TestAnUnreadableMoveRecordHoldsTheWholeStep (fix round 1, decision 9): a
// kept move record that cannot be read may name any unit, so none is changed
// and the whole step's code says why.
func TestAnUnreadableMoveRecordHoldsTheWholeStep(t *testing.T) {
	h := newAddressBlockHost(t)
	text := siteUnitSeal("celikrt-5.service", oldUnitBody("celikrt-5", 3))
	path := writeAddressBlockUnit(t, h.units, "celikrt-5.service", text)
	if err := os.WriteFile(siteMoveJournalPath, []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	got := addAddressBlockToSiteUnits(cgroupCaps())
	if got.Run != transport.AddressBlockJournalUnreadable || got.Added != 0 || len(got.Units) != 0 {
		t.Fatalf("state = %+v", got)
	}
	if readAddressBlockUnit(t, path) != text || len(h.calls) != 0 {
		t.Fatalf("a held step changed something: %v", h.calls)
	}
}

// TestTimersOfAnEarlierRenderGetTheAddressBlockOnceAtTheNextStart: a site
// whose timers an earlier release made without the line (its applied record
// in the earlier form) is rendered once again by the reconcile after the
// start: the task's unit carries the line, its timer is not restarted, no
// task is started, and the next start renders nothing.
func TestTimersOfAnEarlierRenderGetTheAddressBlockOnceAtTheNextStart(t *testing.T) {
	host := useTaskTestHost(t)
	const crontab = "0 5 * * * php five.php\n"
	if _, err := writeSiteTaskSource(taskTestTarget(), crontab, transport.SiteFileTriggerCreate); err != nil {
		t.Fatal(err)
	}
	siteTaskCaps = func() (bool, bool) { return true, false }
	if _, err := applySiteTimers(taskTestTarget(), crontab); err != nil {
		t.Fatal(err)
	}
	service := filepath.Join(host.unitDir, "celikcron-7-1.service")
	if unitBodyCarriesAddressBlock(readTaskFile(t, service)) {
		t.Fatal("the earlier render already carries the line")
	}
	// What alpha.162 recorded (its applied record had no condition in it).
	if err := setSandboxLedgerEntry(siteTaskAppliedKey(taskTestSite), siteTaskAppliedKind, taskDigest("celikpanel-task-render "+siteTaskRenderVersion+"\n"+crontab)); err != nil {
		t.Fatal(err)
	}
	siteTaskCaps = func() (bool, bool) { return true, true }
	host.calls = nil
	if n, held := reconcileSiteTimers(nil); n != 1 || len(held) != 0 {
		t.Fatalf("reconcile %d %+v", n, held)
	}
	if !unitBodyCarriesAddressBlock(readTaskFile(t, service)) {
		t.Fatalf("the task's unit has no address block:\n%s", readTaskFile(t, service))
	}
	for _, call := range host.calls {
		for _, verb := range []string{"restart", "try-restart", "start ", "stop"} {
			if strings.HasPrefix(call, verb) {
				t.Fatalf("the render ran systemctl %s", call)
			}
		}
	}
	if readSandboxLedger()[siteTaskAppliedKey(taskTestSite)].RenderSHA256 != siteTaskAppliedDigest(crontab, true) {
		t.Fatal("the applied record is not in this release's form")
	}
	if n, _ := reconcileSiteTimers(nil); n != 0 {
		t.Fatalf("a second start rendered %d sites again", n)
	}
	if n, _ := reconcileSiteTimersFor(nil, true); n != 0 {
		t.Fatalf("the hourly check rendered %d sites with no change of the condition", n)
	}
}

// TestTheTaskRecordFollowsTheAddressBlockConditionBothWays (fix round 1,
// decision 1): the applied record's digest holds the condition, so the
// hourly check renders a site's timers once when a resolver inside the
// refused addresses starts or stops being named, through the REAL
// siteTaskCaps (the probe reads /etc/resolv.conf); a site whose task file
// changed meanwhile is left to the start's reconcile.
func TestTheTaskRecordFollowsTheAddressBlockConditionBothWays(t *testing.T) {
	if siteTaskAppliedDigest("x", true) == siteTaskAppliedDigest("x", false) {
		t.Fatal("the digest does not hold the condition")
	}
	host := useTaskTestHost(t)
	runner := sandboxRunner.(*fakeSandboxRunner)
	siteTaskCaps = realSiteTaskCaps
	resolver := func(text string) {
		runner.mu.Lock()
		runner.contents = map[string]string{sitesandbox.ResolvConf: text}
		runner.mu.Unlock()
		resetSandboxCapsCache()
	}
	resolver("nameserver 169.254.169.254\nsearch c.example.internal\n")
	const crontab = "0 5 * * * php five.php\n"
	if _, err := writeSiteTaskSource(taskTestTarget(), crontab, transport.SiteFileTriggerCreate); err != nil {
		t.Fatal(err)
	}
	if _, err := applySiteTimers(taskTestTarget(), crontab); err != nil {
		t.Fatal(err)
	}
	service := filepath.Join(host.unitDir, "celikcron-7-1.service")
	if strings.Contains(readTaskFile(t, service), "IPAddressDeny=") {
		t.Fatalf("a resolver inside the refused addresses, yet the task's unit blocks them:\n%s", readTaskFile(t, service))
	}
	applied := func() string { return readSandboxLedger()[siteTaskAppliedKey(taskTestSite)].RenderSHA256 }
	if applied() != siteTaskAppliedDigest(crontab, false) {
		t.Fatal("the record does not say the block was not written")
	}
	if n, _ := reconcileSiteTimersFor(nil, true); n != 0 {
		t.Fatalf("no change, yet %d sites rendered", n)
	}

	resolver("nameserver 1.1.1.1\n")
	if n, _ := reconcileSiteTimersFor(nil, true); n != 1 || !unitBodyCarriesAddressBlock(readTaskFile(t, service)) {
		t.Fatalf("the hourly check did not add the line (%d):\n%s", n, readTaskFile(t, service))
	}
	if applied() != siteTaskAppliedDigest(crontab, true) {
		t.Fatal("the record did not follow")
	}
	if n, _ := reconcileSiteTimersFor(nil, true); n != 0 {
		t.Fatalf("a repeat rendered %d sites", n)
	}

	resolver("nameserver fe80::1%eth0\n")
	if n, _ := reconcileSiteTimersFor(nil, true); n != 1 || strings.Contains(readTaskFile(t, service), "IPAddressDeny=") {
		t.Fatalf("the hourly check did not take the line out (%d):\n%s", n, readTaskFile(t, service))
	}
	for _, call := range host.calls {
		for _, verb := range []string{"restart", "try-restart", "start ", "stop"} {
			if strings.HasPrefix(call, verb) {
				t.Fatalf("the render ran systemctl %s", call)
			}
		}
	}

	// A record of another task file: the hourly check leaves it.
	if err := setSandboxLedgerEntry(siteTaskAppliedKey(taskTestSite), siteTaskAppliedKind, siteTaskAppliedDigest("0 6 * * * other\n", true)); err != nil {
		t.Fatal(err)
	}
	if n, _ := reconcileSiteTimersFor(nil, true); n != 0 {
		t.Fatalf("the hourly check rendered a site whose task file changed (%d)", n)
	}
}

// realSiteTaskCaps is siteTaskCaps as the Agent has it (a test host replaces
// it).
var realSiteTaskCaps = siteTaskCaps

// addressBlockResolverCaps: a host whose resolver lies inside the refused
// addresses (a cloud's link-local resolver), with or without the framework.
func addressBlockResolverCaps() sitesandbox.Caps {
	c := cgroupCaps()
	c.ResolverInBlock = "169.254.169.254"
	return c
}

// TestTheLineLeavesWhereAResolverIsInsideTheRefusedAddresses (fix round 1,
// decision 1): CelikPanel's own unchanged units of every kind lose exactly the
// one line, and the body is then what this release renders (the body before
// the line was added, with the logins' hidden path the same write gives it);
// the seal verifies, the PHP ledger follows, the file
// mode is kept, one daemon-reload and nothing else; a unit the owner changed,
// one of an earlier generation and one without a header are left byte for
// byte and not named; a repeat changes nothing.
func TestTheLineLeavesWhereAResolverIsInsideTheRefusedAddresses(t *testing.T) {
	h := newAddressBlockHost(t)
	type unit struct {
		dir, name, plain string
		mode             os.FileMode
	}
	phpUnit := services.PerSitePHPUnit(12)
	units := []unit{
		{h.units, "celikrt-5.service", oldUnitBody("celikrt-5", 3), 0o644},
		{h.units, "celikapp-7.service", oldUnitBody("celikapp-7", 3), 0o640},
		{h.units, "celiksvc-9.service", oldUnitBody("celiksvc-9", 3), 0o644},
		{h.php, phpUnit, oldUnitBody("celikphp-12", 3), 0o644},
	}
	paths := map[string]string{}
	for _, u := range units {
		carrying, err := unitBodyWithAddressBlock(u.plain)
		if err != nil {
			t.Fatal(err)
		}
		path := writeAddressBlockUnit(t, u.dir, u.name, siteUnitSeal(u.name, carrying))
		if err := os.Chmod(path, u.mode); err != nil {
			t.Fatal(err)
		}
		paths[u.name] = path
	}
	if err := setSandboxLedgerEntry(paths[phpUnit], perSitePHPUnitLedgerKind, "earlier"); err != nil {
		t.Fatal(err)
	}
	carryingOwner, _ := unitBodyWithAddressBlock(oldUnitBody("celikrt-6", 3))
	ownerText := siteUnitSeal("celikrt-6.service", carryingOwner) + "Environment=OWNER=1\n"
	owner := writeAddressBlockUnit(t, h.units, "celikrt-6.service", ownerText)
	carryingOlder, _ := unitBodyWithAddressBlock(oldUnitBody("celikrt-8", 2))
	olderText := siteUnitSeal("celikrt-8.service", carryingOlder)
	older := writeAddressBlockUnit(t, h.units, "celikrt-8.service", olderText)
	headless := writeAddressBlockUnit(t, h.units, "celikrt-11.service", "[Service]\nUser=x\n")

	got := addAddressBlockToSiteUnits(addressBlockResolverCaps())
	if got == nil || !got.Off || got.Removed != 4 || got.Added != 0 || got.Older != 1 || got.Run != "" || got.ReloadFailed != "" {
		t.Fatalf("state = %+v", got)
	}
	// Fix round 2: the unit of an earlier generation still carries the line
	// and is named for what it is; the owner's unit and the header-less file
	// do not carry it as systemd loaded them (this host's systemd says none)
	// and are not named.
	if len(got.Units) != 1 || got.Units[0] != (transport.SideDoorsAddressBlockUnit{Unit: "celikrt-8.service", Reason: transport.AddressBlockOlder}) || len(got.OwnerChanged) != 0 {
		t.Fatalf("where the block is not written: %+v", got)
	}
	// This release renders the logins' hidden path as the line's last word,
	// and the same write gives it (site_login_jails_hidden_test.go).
	rendered := func(plain string) string {
		body, err := unitBodyHidingLoginJails(plain)
		if err != nil {
			t.Fatal(err)
		}
		return body
	}
	for _, u := range units {
		path := paths[u.name]
		text := readAddressBlockUnit(t, path)
		if text != siteUnitSeal(u.name, rendered(u.plain)) {
			t.Fatalf("%s is not what this release renders without the line:\n%s", u.name, text)
		}
		if _, ours := siteUnitSealedBody(u.name, text); !ours {
			t.Fatalf("%s: the seal no longer verifies", u.name)
		}
		if info, err := os.Stat(path); err != nil || info.Mode().Perm() != u.mode {
			t.Fatalf("%s: the file mode was not kept: %v %v", u.name, info.Mode(), err)
		}
	}
	if entry := readSandboxLedger()[paths[phpUnit]]; entry.RenderSHA256 != sha256Text(rendered(oldUnitBody("celikphp-12", 3))) {
		t.Fatalf("the PHP unit's ledger entry did not follow: %+v", entry)
	}
	if readAddressBlockUnit(t, owner) != ownerText || readAddressBlockUnit(t, older) != olderText || readAddressBlockUnit(t, headless) != "[Service]\nUser=x\n" {
		t.Fatal("a unit the step must not change was changed")
	}
	if strings.Join(h.calls, "|") != "show celikrt-11.service celikrt-6.service --property=Id,Names,IPAddressDeny|daemon-reload" {
		t.Fatalf("calls = %v, want systemd's view of the two units it may not write and one daemon-reload", h.calls)
	}

	h.calls = nil
	again := addAddressBlockToSiteUnits(addressBlockResolverCaps())
	if again.Removed != 0 || again.Already != 4 || len(h.calls) != 2 || !strings.HasPrefix(h.calls[0], "show ") || !strings.HasPrefix(h.calls[1], "show ") {
		t.Fatalf("a repeat = %+v, calls %v", again, h.calls)
	}

	// The resolver leaves: the line comes back, in the same place.
	h.calls = nil
	back := addAddressBlockToSiteUnits(cgroupCaps())
	if back.Off || back.Added != 4 {
		t.Fatalf("back = %+v", back)
	}
	carrying, _ := unitBodyWithAddressBlock(oldUnitBody("celikrt-5", 3))
	if readAddressBlockUnit(t, paths["celikrt-5.service"]) != siteUnitSeal("celikrt-5.service", rendered(carrying)) {
		t.Fatal("the line did not come back where this release renders it")
	}
}

// TestTheOwnersOwnLineCountsAndAnythingElseIsNamed (fix round 1, decisions 4
// and 5; fix round 2, decision 3): whether a unit the step may not write
// carries the line is systemd's word, judged as a set whatever its order and
// whatever else is in it (a wider prefix covers it): a unit the owner changed
// that systemd loaded with the line is left and counted, wherever the owner
// put it; one systemd loaded without it (a later drop-in emptied it, or the
// owner wrote the line but did not reload), one with only some of the
// addresses, a link in the unit's place, and a file changed between the
// step's read and its write are named under owner_changed; a file with no
// header is named for what it is, never as changed by the owner. No drop-in
// file is read and nothing is written.
func TestTheOwnersOwnLineCountsAndAnythingElseIsNamed(t *testing.T) {
	h := newAddressBlockHost(t)
	ownerBody := siteUnitSeal("celikrt-5.service", oldUnitBody("celikrt-5", 3)) + "Environment=OWNER=1\n"
	withLine := writeAddressBlockUnit(t, h.units, "celikrt-5.service", ownerBody+sitesandbox.AddressBlockLine()+"\n")
	dropIn := writeAddressBlockUnit(t, h.units, "celikrt-6.service", ownerBody)
	// A drop-in folder systemd reads elsewhere: the step never looks.
	if err := os.MkdirAll(dropIn+".d", 0o755); err != nil {
		t.Fatal(err)
	}
	writeAddressBlockUnit(t, dropIn+".d", "50-open.conf", "[Service]\nIPAddressDeny=\n")
	reset := writeAddressBlockUnit(t, h.units, "celikrt-7.service", ownerBody+sitesandbox.AddressBlockLine()+"\n")
	partial := writeAddressBlockUnit(t, h.units, "celikrt-12.service", ownerBody)
	writeAddressBlockUnit(t, h.units, "celikrt-13.service", ownerBody) // counted: a wider prefix covers the line
	h.loaded = map[string]string{
		// systemd's own order, with an address of the owner's.
		"celikrt-5.service": "100.100.100.200/32 fd00:ec2::254/128 169.254.0.0/16 192.0.2.7/32 fe80::/10",
		"celikrt-6.service": "fe80::/10 169.254.0.0/16 100.100.100.200/32 fd00:ec2::254/128",
		// celikrt-7: the file carries the line, systemd loaded it emptied.
		"celikrt-12.service": "169.254.0.0/16 fe80::/10",
		"celikrt-13.service": "0.0.0.0/0 ::/0",
	}
	target := writeAddressBlockUnit(t, t.TempDir(), "elsewhere.service", siteUnitSeal("celikrt-8.service", oldUnitBody("celikrt-8", 3)))
	link := filepath.Join(h.units, "celikrt-8.service")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("no symbolic links here: %v", err)
	}
	headless := writeAddressBlockUnit(t, h.units, "celikrt-9.service", "[Service]\nUser=x\n")
	racedText := siteUnitSeal("celikrt-10.service", oldUnitBody("celikrt-10", 3))
	raced := writeAddressBlockUnit(t, h.units, "celikrt-10.service", racedText)
	oldBefore := addressBlockBeforeWrite
	t.Cleanup(func() { addressBlockBeforeWrite = oldBefore })
	addressBlockBeforeWrite = func(file string) {
		if file == raced {
			_ = os.WriteFile(raced, []byte(racedText+"Environment=OWNER=2\n"), 0o644)
		}
	}
	targetBefore := readAddressBlockUnit(t, target)

	got := addAddressBlockToSiteUnits(cgroupCaps())
	if got.Added != 0 || got.Already != 3 {
		t.Fatalf("state = %+v", got)
	}
	named := strings.Join(got.OwnerChanged, ",")
	// In the order of the unit names: celikrt-10 sorts before celikrt-5.
	if named != strings.Join([]string{raced, partial, reset, link}, ",") {
		t.Fatalf("owner-changed = %v", got.OwnerChanged)
	}
	if len(got.Units) != 1 || got.Units[0] != (transport.SideDoorsAddressBlockUnit{Unit: "celikrt-9.service", Reason: transport.AddressBlockNoHeader}) {
		t.Fatalf("named units = %+v", got.Units)
	}
	if readAddressBlockUnit(t, target) != targetBefore || readAddressBlockUnit(t, headless) != "[Service]\nUser=x\n" ||
		readAddressBlockUnit(t, withLine) != ownerBody+sitesandbox.AddressBlockLine()+"\n" ||
		readAddressBlockUnit(t, raced) != racedText+"Environment=OWNER=2\n" {
		t.Fatal("the step wrote what it may only read")
	}
	shows := 0
	for _, call := range h.calls {
		if strings.HasPrefix(call, "daemon-reload") {
			t.Fatalf("nothing was written, yet systemd was reloaded: %v", h.calls)
		}
		if strings.HasSuffix(call, "--property=Id,Names,IPAddressDeny") {
			shows++
		}
	}
	if shows != 1 {
		t.Fatalf("systemd's view was asked %d times, want once: %v", shows, h.calls)
	}

	// systemd cannot be asked now: "could not be read now", never the owner's.
	h.showErr = true
	unread := addAddressBlockToSiteUnits(cgroupCaps())
	if len(unread.OwnerChanged) != 0 || unread.Already != 0 {
		t.Fatalf("an unread view was judged: %+v", unread)
	}
	for _, u := range unread.Units {
		if u.Reason != transport.AddressBlockNotReadNow {
			t.Fatalf("named units = %+v", unread.Units)
		}
	}
	if len(unread.Units) != 8 {
		t.Fatalf("named units = %+v, want the eight units it may not write", unread.Units)
	}
}

// TestAddressBlockDenyIsJudgedAsASet (fix round 2, decision 3): the property
// as systemd prints it, in any order, with more in it, or a wider prefix.
func TestAddressBlockDenyIsJudgedAsASet(t *testing.T) {
	for value, want := range map[string]bool{
		"169.254.0.0/16 fe80::/10 fd00:ec2::254/128 100.100.100.200/32":            true,
		"fd00:ec2::254/128 100.100.100.200/32 10.0.0.0/8 fe80::/10 169.254.0.0/16": true,
		"0.0.0.0/0 ::/0": true,
		"169.254.0.0/16 fe80::/10 fd00:ec2::254 100.100.100.200":            true,
		"169.254.0.0/16 fe80::/10 fd00:ec2::254/128":                        false,
		"169.254.169.254/32 fe80::/10 fd00:ec2::254/128 100.100.100.200/32": false,
		"":          false,
		"0.0.0.0/0": false,
	} {
		if got := addressBlockDenyCarries(value); got != want {
			t.Errorf("%q: carries %v, want %v", value, got, want)
		}
	}
}

// TestWhereTheBlockIsOffAUnitThatStillCarriesItIsNamed (fix round 2,
// decision 2): on a server whose resolver lies inside the refused addresses,
// a unit the step may not write (changed by the owner, header-less, an
// owner-changed task service) that still carries the line as systemd loaded
// it is named with its own reason and its file, for the server owner; one
// systemd loaded without it is not named; none is written.
func TestWhereTheBlockIsOffAUnitThatStillCarriesItIsNamed(t *testing.T) {
	h := newAddressBlockHost(t)
	carrying, _ := unitBodyWithAddressBlock(oldUnitBody("celikrt-6", 3))
	ownerText := siteUnitSeal("celikrt-6.service", carrying) + "Environment=OWNER=1\n"
	owner := writeAddressBlockUnit(t, h.units, "celikrt-6.service", ownerText)
	ownerOut := writeAddressBlockUnit(t, h.units, "celikrt-7.service", siteUnitSeal("celikrt-7.service", carrying)+"Environment=OWNER=1\n")
	headless := writeAddressBlockUnit(t, h.units, "celikrt-11.service", "[Service]\n"+sitesandbox.AddressBlockLine()+"\n")
	task := siteUnitSeal("celikcron-7-2.service", "[Service]\nUser=site_test\n"+sitesandbox.AddressBlockLine()+"\n")
	taskPath := writeAddressBlockUnit(t, h.units, "celikcron-7-2.service", task+"Environment=OWNER=1\n")
	line := strings.TrimPrefix(sitesandbox.AddressBlockLine(), "IPAddressDeny=")
	h.loaded = map[string]string{"celikrt-6.service": line, "celikrt-11.service": line, "celikcron-7-2.service": line}

	got := addAddressBlockToSiteUnits(addressBlockResolverCaps())
	want := []transport.SideDoorsAddressBlockUnit{
		{Unit: headless, Reason: transport.AddressBlockStillCarries},
		{Unit: owner, Reason: transport.AddressBlockStillCarries},
		{Unit: taskPath, Reason: transport.AddressBlockStillCarries},
	}
	if !got.Off || len(got.OwnerChanged) != 0 || len(got.Units) != len(want) {
		t.Fatalf("state = %+v", got)
	}
	for i := range want {
		if got.Units[i] != want[i] {
			t.Fatalf("named units = %+v", got.Units)
		}
	}
	if readAddressBlockUnit(t, owner) != ownerText || !strings.Contains(readAddressBlockUnit(t, ownerOut), sitesandbox.AddressBlockLine()) ||
		readAddressBlockUnit(t, headless) != "[Service]\n"+sitesandbox.AddressBlockLine()+"\n" {
		t.Fatal("the step wrote a unit it may not write")
	}
	for _, call := range h.calls {
		if strings.HasPrefix(call, "daemon-reload") {
			t.Fatalf("nothing was written, yet systemd was reloaded: %v", h.calls)
		}
	}
	// The owner took the line out and reloaded: the entry leaves at the next check.
	h.loaded = map[string]string{}
	if again := addAddressBlockToSiteUnits(addressBlockResolverCaps()); len(again.Units) != 0 {
		t.Fatalf("the entry stayed: %+v", again.Units)
	}
}

// TestAScheduledTaskTheOwnerChangedIsNamedByTheCheck (fix round 1, decision
// 6): a task's service file the owner changed and that lacks the line is
// named (read only); CelikPanel's own task file and the owner's file that
// carries the line are not; where the block is not written nothing is named.
func TestAScheduledTaskTheOwnerChangedIsNamedByTheCheck(t *testing.T) {
	h := newAddressBlockHost(t)
	ours := siteUnitSeal("celikcron-7-1.service", "[Service]\nUser=site_test\n")
	writeAddressBlockUnit(t, h.units, "celikcron-7-1.service", ours)
	changed := writeAddressBlockUnit(t, h.units, "celikcron-7-2.service", ours+"Environment=OWNER=1\n")
	kept := writeAddressBlockUnit(t, h.units, "celikcron-7-3.service", ours+sitesandbox.AddressBlockLine()+"\n")
	writeAddressBlockUnit(t, h.units, "celikcron-7-2.timer", "[Timer]\nOnCalendar=daily\n")
	// Fix round 2: what systemd loaded decides (celikcron-7-3 carries it).
	h.loaded = map[string]string{"celikcron-7-3.service": strings.TrimPrefix(sitesandbox.AddressBlockLine(), "IPAddressDeny=")}
	got := addAddressBlockToSiteUnits(cgroupCaps())
	if len(got.OwnerChanged) != 1 || got.OwnerChanged[0] != changed || len(got.Units) != 0 {
		t.Fatalf("owner-changed = %v, units %+v", got.OwnerChanged, got.Units)
	}
	// Where the block is not written, the owner's task that still carries the
	// line is named for the owner (its own lookups stop); the other is not.
	off := addAddressBlockToSiteUnits(addressBlockResolverCaps())
	if len(off.OwnerChanged) != 0 || len(off.Units) != 1 || off.Units[0] != (transport.SideDoorsAddressBlockUnit{Unit: kept, Reason: transport.AddressBlockStillCarries}) {
		t.Fatalf("where the block is not written: %+v", off)
	}
}

// TestEachKindsUnitTakesTheLockEveryOtherChangeTakes (fix round 1, decision
// 9): the step's lock for a unit is the one its program's or site's other
// changes take.
func TestEachKindsUnitTakesTheLockEveryOtherChangeTakes(t *testing.T) {
	for unit, want := range map[string]*sync.Mutex{
		"celikapp-7.service":        appUnitMutationLocks.of(7),
		"celikrt-5.service":         runtimeAppLocks.of(5),
		"celiksvc-9.service":        serviceAppLocks.of(9),
		services.PerSitePHPUnit(12): siteMutationMutex(12),
		"celikcron-7-1.service":     nil,
		"celikrt-x.service":         nil,
		"something-3.service":       nil,
	} {
		if got := addressBlockUnitLock(unit); got != want {
			t.Errorf("%s: another lock", unit)
		}
	}
}

// TestTheStepRunsFirstAndOnlyWhereItShould (fix round 1, decision 9): the
// address block step is the first thing the default branch does after a
// start, and runs otherwise only in the hourly check's own scope.
func TestTheStepRunsFirstAndOnlyWhereItShould(t *testing.T) {
	raw, err := os.ReadFile("side_doors.go")
	if err != nil {
		t.Fatal(err)
	}
	src := string(raw)
	const call = "state.AddressBlock = addAddressBlockToSiteUnits("
	if strings.Count(src, call) != 2 {
		t.Fatalf("the step is called %d times, want 2", strings.Count(src, call))
	}
	// The scope switch's default branch: the one after the hourly scope's case.
	_, afterAuto, ok := strings.Cut(src, "case transport.SideDoorsReCloseAddressBlockAuto:\n")
	if !ok {
		t.Fatal("no hourly scope")
	}
	_, afterDefault, ok := strings.Cut(afterAuto, "\tdefault:\n")
	if !ok {
		t.Fatal("no default branch")
	}
	firstStatement := ""
	for _, line := range strings.Split(afterDefault, "\n") {
		if l := strings.TrimSpace(line); l != "" && !strings.HasPrefix(l, "//") {
			firstStatement = l
			break
		}
	}
	if !strings.HasPrefix(firstStatement, call) {
		t.Fatalf("the default branch begins with %q", firstStatement)
	}
	_, auto, ok := strings.Cut(src, "case transport.SideDoorsReCloseAddressBlockAuto:\n")
	if !ok {
		t.Fatal("no hourly scope")
	}
	auto, _, _ = strings.Cut(auto, "\tdefault:\n")
	if !strings.Contains(auto, call) || !strings.Contains(auto, "reconcileSiteTimersFor(slices, true)") {
		t.Fatal("the hourly scope does not run the step and the tasks' re-render")
	}
	files, _ := filepath.Glob("*.go")
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") || f == "side_doors.go" || f == "site_address_block.go" {
			continue
		}
		if b, _ := os.ReadFile(f); strings.Contains(string(b), "addAddressBlockToSiteUnits(") {
			t.Errorf("%s runs the step", f)
		}
	}
}

// TestTheHourlyScopeIsAllowedAndHeldByTheLease (fix round 2, re-check
// MINOR 6): the Agent's allow list carries the hourly scope (an older list
// would answer "unknown side door"), and the scope runs only under the
// durable mutation lease like every other change of the side doors step.
func TestTheHourlyScopeIsAllowedAndHeldByTheLease(t *testing.T) {
	h := newAddressBlockHost(t)
	text := siteUnitSeal("celikrt-5.service", oldUnitBody("celikrt-5", 3))
	path := writeAddressBlockUnit(t, h.units, "celikrt-5.service", text)
	var resp transport.SideDoorsResponse
	if err := (&Agent{}).CloseSideDoorsV1(&transport.SideDoorsRequest{ReClose: transport.SideDoorsReCloseAddressBlockAuto}, &resp); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(resp.Error, "unknown side door") || !strings.Contains(resp.Error, "lease") || resp.State != nil {
		t.Fatalf("the hourly scope without a lease = %+v", resp)
	}
	if readAddressBlockUnit(t, path) != text || len(h.calls) != 0 {
		t.Fatalf("the scope ran without the lease: %v", h.calls)
	}
	resp = transport.SideDoorsResponse{}
	_ = (&Agent{}).CloseSideDoorsV1(&transport.SideDoorsRequest{ReClose: "address_block_made_up"}, &resp)
	if !strings.Contains(resp.Error, "unknown side door") {
		t.Fatalf("an unknown scope = %+v", resp)
	}
	if transport.SideDoorsReCloseAddressBlockAuto != "address_block_auto" || transport.SideDoorsScopeAddressBlock != "address_block" {
		t.Fatal("the scope's names changed: the Panel and an Agent of the same release must agree")
	}
}

// TestTheUnitBodyIsLeftWhenItIsNotTheFormCelikPanelWrites: no
// InaccessiblePaths= line, two of them, or other addresses to block.
func TestTheUnitBodyIsLeftWhenItIsNotTheFormCelikPanelWrites(t *testing.T) {
	for name, body := range map[string]string{
		"none":  "[Service]\nUser=x\n",
		"two":   "[Service]\nInaccessiblePaths=-/a\nInaccessiblePaths=-/b\n",
		"other": "[Service]\nInaccessiblePaths=-/a\nIPAddressDeny=any\n",
	} {
		if _, err := unitBodyWithAddressBlock(body); err == nil {
			t.Errorf("%s: a body CelikPanel does not write was changed", name)
		}
	}
}

// TestThePHPStateReadDoesNotBlameDropInsForAMissingAddressBlock: a running
// site PHP service whose file was written before the address block (or kept
// as the owner changed it) is proven without that line; once the file carries
// it, the proof expects it again.
func TestThePHPStateReadDoesNotBlameDropInsForAMissingAddressBlock(t *testing.T) {
	h := newAddressBlockHost(t)
	unit := services.PerSitePHPUnit(12)
	home := "/var/www/celikpanel/subscriptions/3/sites/7"
	body := oldUnitBody("celikphp-12", 3) + "BindPaths=" + sitesandbox.BindSource(unit) + ":" + home + "\n"
	path := writeAddressBlockUnit(t, h.php, unit, siteUnitSeal(unit, body))
	oldCaps, oldProve := perSitePHPCaps, perSitePHPProve
	t.Cleanup(func() { perSitePHPCaps, perSitePHPProve = oldCaps, oldProve })
	perSitePHPCaps = func(context.Context) sitesandbox.Caps { return cgroupCaps() }
	var seen []bool
	perSitePHPProve = func(_ context.Context, p sitesandbox.Profile, c sitesandbox.Caps) sitesandbox.ProofResult {
		seen = append(seen, c.UnitWithoutAddressBlock)
		_, expected := sitesandbox.Expected(p, c, unit)["IPAddressDeny"]
		if expected == c.UnitWithoutAddressBlock {
			t.Fatalf("the proof's expectation does not follow the file (expected %v)", expected)
		}
		return sitesandbox.ProofResult{OK: true, Code: sitesandbox.ProofOK}
	}
	if why, ok := perSitePHPStateProof(12, "site_test", "site_test"); !ok {
		t.Fatalf("not confirmed: %s", why)
	}
	next, err := unitBodyWithAddressBlock(body)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(siteUnitSeal(unit, next)), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, ok := perSitePHPStateProof(12, "site_test", "site_test"); !ok {
		t.Fatal("not confirmed after the line")
	}
	if len(seen) != 2 || !seen[0] || seen[1] {
		t.Fatalf("UnitWithoutAddressBlock per read = %v, want [true false]", seen)
	}
}
