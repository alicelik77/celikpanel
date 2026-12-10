package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/serviceapps"
	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/sitesandbox"
	"github.com/alicelik/celikpanel/internal/transport"
)

// addressBlockHost is a unit folder, a PHP unit folder, a ledger and a
// systemctl that records every call (and says NeedDaemonReload=needReload).
type addressBlockHost struct {
	units, php string
	calls      []string
	needReload bool
	reloadErr  bool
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
	if got == nil || got.Added != 3 || got.Already != 1 || got.Older != 1 || len(got.Failed) != 0 || got.ReloadFailed != "" {
		t.Fatalf("state = %+v", got)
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
		if !strings.Contains(body, "\nInaccessiblePaths=-/run/celikpanel -/root\n"+sitesandbox.AddressBlockLine()+"\nLogRateLimitIntervalSec=30s\n") {
			t.Fatalf("%s: the line is not right after InaccessiblePaths=:\n%s", unit, body)
		}
		if strings.Count(body, "IPAddressDeny=") != 1 || serviceapps.UnitGeneration(text) != sitesandbox.Generation {
			t.Fatalf("%s: one line and the same generation expected:\n%s", unit, text)
		}
	}
	if readAddressBlockUnit(t, owner) != ownerText || readAddressBlockUnit(t, older) != olderText || readAddressBlockUnit(t, node) != nodeBefore {
		t.Fatal("a unit the step must not change was changed")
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
	if got.Added != 0 || len(got.Failed) != 2 {
		t.Fatalf("state = %+v", got)
	}
	for _, f := range got.Failed {
		switch f.Unit {
		case "celikrt-5.service":
			if !strings.Contains(f.Detail, "next start tries again") {
				t.Fatalf("busy unit: %q", f.Detail)
			}
		case "celikrt-6.service":
			if !strings.Contains(f.Detail, "earlier move") {
				t.Fatalf("moved unit: %q", f.Detail)
			}
		default:
			t.Fatalf("unexpected %+v", f)
		}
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
	addressBlockClaim = func() (string, func()) { return "update_running", nil }
	refused := addAddressBlockToSiteUnits(cgroupCaps())
	if refused.Added != 0 || len(refused.Failed) != 1 || refused.Failed[0].Unit != "*" || !strings.HasPrefix(refused.Failed[0].Detail, "not tried now") {
		t.Fatalf("refused = %+v", refused)
	}
	if readAddressBlockUnit(t, busy) != text {
		t.Fatal("a refused step changed a unit")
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
	// What the earlier release recorded.
	if err := setSandboxLedgerEntry(siteTaskAppliedKey(taskTestSite), siteTaskAppliedKind, taskDigest(crontab)); err != nil {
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
	if readSandboxLedger()[siteTaskAppliedKey(taskTestSite)].RenderSHA256 != siteTaskAppliedDigest(crontab) {
		t.Fatal("the applied record is not in this release's form")
	}
	if n, _ := reconcileSiteTimers(nil); n != 0 {
		t.Fatalf("a second start rendered %d sites again", n)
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
