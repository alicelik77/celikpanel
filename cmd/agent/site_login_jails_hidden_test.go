package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/sitesandbox"
)

// carryingUnitBody is oldUnitBody with the address block already in place (a
// unit alpha.163 to alpha.168 wrote, or one the address block step reached):
// what it lacks is only the logins' hidden path.
func carryingUnitBody(t *testing.T, unit string, generation int) string {
	t.Helper()
	body, err := unitBodyWithAddressBlock(oldUnitBody(unit, generation))
	if err != nil {
		t.Fatal(err)
	}
	return body
}

// TestAnOldUnitGetsTheLoginsHiddenPathOnceByTheStepAfterTheStart (13 Dec
// 2026): the address block's step, in its same pass, gives CelikPanel's own
// unchanged units of the current generation the logins' hidden path as the
// last word of their one InaccessiblePaths= line, sealed again, in one write
// with the address block where both are missing; one daemon-reload, nothing
// started, stopped or restarted. A unit of an earlier generation, the owner's
// unit and a unit not in the form CelikPanel writes are left byte for byte,
// and nothing the Panel shows names them for it (the journal does). A second
// run writes nothing and reloads nothing: exactly once.
func TestAnOldUnitGetsTheLoginsHiddenPathOnceByTheStepAfterTheStart(t *testing.T) {
	h := newAddressBlockHost(t)
	onlyHidden := writeAddressBlockUnit(t, h.units, "celikrt-5.service", siteUnitSeal("celikrt-5.service", carryingUnitBody(t, "celikrt-5", 3)))
	both := writeAddressBlockUnit(t, h.units, "celikapp-7.service", siteUnitSeal("celikapp-7.service", oldUnitBody("celikapp-7", 3)))
	olderText := siteUnitSeal("celikrt-8.service", carryingUnitBody(t, "celikrt-8", 2))
	older := writeAddressBlockUnit(t, h.units, "celikrt-8.service", olderText)
	ownerText := siteUnitSeal("celikrt-6.service", carryingUnitBody(t, "celikrt-6", 3)) + "Environment=OWNER=1\n"
	owner := writeAddressBlockUnit(t, h.units, "celikrt-6.service", ownerText)
	h.loaded = map[string]string{"celikrt-6.service": strings.TrimPrefix(sitesandbox.AddressBlockLine(), "IPAddressDeny=")}
	twoLines := strings.Replace(carryingUnitBody(t, "celikrt-9", 3), "[Service]\n", "[Service]\nInaccessiblePaths=-/srv/owner\n", 1)
	oddText := siteUnitSeal("celikrt-9.service", twoLines)
	odd := writeAddressBlockUnit(t, h.units, "celikrt-9.service", oddText)
	phpUnit := services.PerSitePHPUnit(12)
	phpBody := carryingUnitBody(t, "celikphp-12", 3)
	php := writeAddressBlockUnit(t, h.php, phpUnit, siteUnitSeal(phpUnit, phpBody))
	if err := setSandboxLedgerEntry(php, perSitePHPUnitLedgerKind, sha256Text(phpBody)); err != nil {
		t.Fatal(err)
	}

	got := addAddressBlockToSiteUnits(cgroupCaps())
	// The address block's own counts: one unit given the block (with the
	// hidden path in the same write); the units whose block was in form are
	// "already", whether or not the hidden path was written now; nothing is
	// named for the hidden path.
	if got == nil || got.Added != 1 || got.Already != 5 || got.Older != 0 || got.Run != "" || got.ReloadFailed != "" ||
		len(got.Units) != 0 || len(got.OwnerChanged) != 0 {
		t.Fatalf("state = %+v", got)
	}
	for path, before := range map[string]string{onlyHidden: carryingUnitBody(t, "celikrt-5", 3), both: oldUnitBody("celikapp-7", 3), php: phpBody} {
		unit := filepath.Base(path)
		text := readAddressBlockUnit(t, path)
		body, ours := siteUnitSealedBody(unit, text)
		if !ours {
			t.Fatalf("%s: the seal no longer verifies", unit)
		}
		if !unitBodyHidesLoginJails(body) || !unitBodyCarriesAddressBlock(body) {
			t.Fatalf("%s: not in this release's form:\n%s", unit, body)
		}
		want, _ := unitBodyHidingLoginJails(before)
		if !unitBodyCarriesAddressBlock(before) {
			want, _ = unitBodyWithAddressBlock(want)
		}
		if body != want {
			t.Fatalf("%s: more than the two fixed changes:\n%s\nwant\n%s", unit, body, want)
		}
		if !strings.Contains(body, "\nInaccessiblePaths=-/run/celikpanel -/root -/run/celikpanel-ftp\n") {
			t.Fatalf("%s: the path is not the line's last word:\n%s", unit, body)
		}
	}
	if readAddressBlockUnit(t, older) != olderText || readAddressBlockUnit(t, owner) != ownerText || readAddressBlockUnit(t, odd) != oddText {
		t.Fatal("a unit the step must not change was changed")
	}
	if entry := readSandboxLedger()[php]; entry.RenderSHA256 == sha256Text(phpBody) {
		t.Fatalf("the PHP unit's ledger entry did not follow its body: %+v", entry)
	}
	reloads := 0
	for _, call := range h.calls {
		switch strings.Fields(call)[0] {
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

	// Exactly once: the next run (the next start, or the hourly check) finds
	// every unit it may write in this release's form and changes nothing.
	h.calls = nil
	before := map[string]string{}
	for _, p := range []string{onlyHidden, both, php, older, owner, odd} {
		before[p] = readAddressBlockUnit(t, p)
	}
	again := addAddressBlockToSiteUnits(cgroupCaps())
	if again.Added != 0 || again.Already != 6 || len(again.Units) != 0 {
		t.Fatalf("second run = %+v", again)
	}
	for p, text := range before {
		if readAddressBlockUnit(t, p) != text {
			t.Fatalf("a second run changed %s", p)
		}
	}
	for _, call := range h.calls {
		if strings.HasPrefix(call, "daemon-reload") {
			t.Fatalf("a second run reloaded systemd with nothing to read: %v", h.calls)
		}
	}
}

// TestOnlyTheHiddenPathWrittenStillReloadsOnce: a server where every unit
// already carries the address block (Debian 13 with the BPF framework, or a
// server the step reached in alpha.163 to alpha.168) still gets one reload for
// the hidden path, and a reload systemd refused is said as the step says it.
func TestOnlyTheHiddenPathWrittenStillReloadsOnce(t *testing.T) {
	h := newAddressBlockHost(t)
	path := writeAddressBlockUnit(t, h.units, "celikrt-5.service", siteUnitSeal("celikrt-5.service", carryingUnitBody(t, "celikrt-5", 3)))
	h.reloadErr = true
	first := addAddressBlockToSiteUnits(cgroupCaps())
	if first.Added != 0 || first.Already != 1 || !strings.Contains(first.ReloadFailed, "daemon-reload") {
		t.Fatalf("first = %+v", first)
	}
	if !unitBodyHidesLoginJails(readAddressBlockUnit(t, path)) {
		t.Fatal("the written file lost the path")
	}
	h.reloadErr, h.needReload, h.calls = false, true, nil
	second := addAddressBlockToSiteUnits(cgroupCaps())
	if second.Already != 1 || second.ReloadFailed != "" {
		t.Fatalf("second = %+v", second)
	}
	if strings.Join(h.calls, "|") != "show celikrt-5.service --property=NeedDaemonReload|daemon-reload" {
		t.Fatalf("calls = %v", h.calls)
	}
}

// TestTheHiddenPathIsTheLastWordOfTheOneLine: added at the end of the one
// InaccessiblePaths= line; a body with none or two is not CelikPanel's form;
// read with or without the "-".
func TestTheHiddenPathIsTheLastWordOfTheOneLine(t *testing.T) {
	got, err := unitBodyHidingLoginJails("[Service]\nInaccessiblePaths=-/a -/b\nUser=x\n")
	if err != nil || got != "[Service]\nInaccessiblePaths=-/a -/b -/run/celikpanel-ftp\nUser=x\n" {
		t.Fatalf("%q %v", got, err)
	}
	for name, body := range map[string]string{
		"none": "[Service]\nUser=x\n",
		"two":  "[Service]\nInaccessiblePaths=-/a\nInaccessiblePaths=-/b\n",
	} {
		if _, err := unitBodyHidingLoginJails(body); err == nil {
			t.Errorf("%s: a body CelikPanel does not write was changed", name)
		}
	}
	for body, want := range map[string]bool{
		"InaccessiblePaths=-/a -/run/celikpanel-ftp\n": true,
		"InaccessiblePaths=/run/celikpanel-ftp\n":      true,
		"InaccessiblePaths=-/run/celikpanel\n":         false,
		"ReadOnlyPaths=/run/celikpanel-ftp\n":          false,
	} {
		if unitBodyHidesLoginJails(body) != want {
			t.Errorf("%q: want %v", body, want)
		}
	}
}

// TestThePHPStateReadDoesNotBlameDropInsForAMissingLoginsHiddenPath: as for
// the address block, a running site PHP service whose file was written before
// this release is proven without the path; once the file names it, the proof
// expects it again.
func TestThePHPStateReadDoesNotBlameDropInsForAMissingLoginsHiddenPath(t *testing.T) {
	h := newAddressBlockHost(t)
	unit := services.PerSitePHPUnit(12)
	home := "/var/www/celikpanel/subscriptions/3/sites/7"
	body := carryingUnitBody(t, "celikphp-12", 3) + "BindPaths=" + sitesandbox.BindSource(unit) + ":" + home + "\n"
	path := writeAddressBlockUnit(t, h.php, unit, siteUnitSeal(unit, body))
	oldCaps, oldProve := perSitePHPCaps, perSitePHPProve
	t.Cleanup(func() { perSitePHPCaps, perSitePHPProve = oldCaps, oldProve })
	perSitePHPCaps = func(context.Context) sitesandbox.Caps { return cgroupCaps() }
	var seen []bool
	perSitePHPProve = func(_ context.Context, p sitesandbox.Profile, c sitesandbox.Caps) sitesandbox.ProofResult {
		seen = append(seen, c.UnitWithoutLoginJailsHidden)
		_, expected := sitesandbox.Expected(p, c, unit)["InaccessiblePaths"]
		if expected == c.UnitWithoutLoginJailsHidden {
			t.Fatalf("the proof's expectation does not follow the file (expected %v)", expected)
		}
		return sitesandbox.ProofResult{OK: true, Code: sitesandbox.ProofOK}
	}
	if why, ok := perSitePHPStateProof(12, "site_test", "site_test"); !ok {
		t.Fatalf("not confirmed: %s", why)
	}
	next, err := unitBodyHidingLoginJails(body)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(siteUnitSeal(unit, next)), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, ok := perSitePHPStateProof(12, "site_test", "site_test"); !ok {
		t.Fatal("not confirmed after the path")
	}
	if len(seen) != 2 || !seen[0] || seen[1] {
		t.Fatalf("UnitWithoutLoginJailsHidden per read = %v, want [true false]", seen)
	}
}
