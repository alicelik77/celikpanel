package main

import (
	"context"
	"errors"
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

// alpha170UnitBody is a site unit's body as alpha.170 rendered it: the one
// InaccessiblePaths= line of its kind (a site's own PHP service with the
// system bus), no filtered account files.
func alpha170UnitBody(unit, account string, php bool, generation int) string {
	family := append([]string{}, sitesandbox.InaccessiblePaths...)
	if php {
		family = append(family, sitesandbox.PHPHiddenBus)
	}
	family = append(family, sitesandbox.LoginJailsHidden)
	hidden := "InaccessiblePaths="
	for i, p := range family {
		if i > 0 {
			hidden += " "
		}
		hidden += "-" + p
	}
	return "# A unit written by CelikPanel.\n" + sitesandbox.GenerationMarker + strconv.Itoa(generation) + "\n" +
		"[Unit]\nDescription=CelikPanel app: shop.example.test\n\n[Service]\nUser=" + account + "\nSlice=system.slice\n" +
		// alpha.170's call lines (R5a: the step adds the io_uring line after the deny line).
		"SystemCallArchitectures=native\nSystemCallFilter=@system-service\nSystemCallFilter=" + sitesandbox.SyscallDeny + "\nSystemCallErrorNumber=EPERM\n" +
		"BindPaths=/run/celikpanel-sandbox/" + unit + "/app:/var/www/celikpanel/sites/shop.example.test\n" +
		hidden + "\n" + sitesandbox.AddressBlockLine() + "\nLogRateLimitIntervalSec=30s\nSocketBindDeny=any\n\n[Install]\nWantedBy=multi-user.target\n"
}

// siteViewHost is the address block's host (a unit folder, a PHP unit folder,
// a ledger, a recording systemctl) whose systemctl also answers ActiveState
// from active, and the account files under a test folder.
type siteViewHost struct {
	*addressBlockHost
	active map[string]bool
	views  []string
	// state overrides a unit's ActiveState (activating, for example); load
	// its LoadState ("loaded" when unset); fileState its UnitFileState
	// ("enabled" when unset).
	state, load, fileState map[string]string
}

func newSiteViewHost(t *testing.T) *siteViewHost {
	t.Helper()
	h := &siteViewHost{addressBlockHost: newAddressBlockHost(t), active: map[string]bool{},
		state: map[string]string{}, load: map[string]string{}, fileState: map[string]string{}}
	inner := appUnitSystemctl
	oldView, oldSleep := siteViewAccountView, siteViewSleep
	t.Cleanup(func() { siteViewAccountView, siteViewSleep = oldView, oldSleep })
	siteViewSleep = func(time.Duration) {}
	siteViewAccountView = func(account string) error {
		h.views = append(h.views, account)
		return nil
	}
	appUnitSystemctl = func(args ...string) ([]byte, error) {
		if len(args) == 3 && args[0] == "show" && args[2] == "--property=ActiveState,LoadState,UnitFileState" {
			h.calls = append(h.calls, strings.Join(args, " "))
			unit := args[1]
			active := "failed"
			if h.active[unit] {
				active = "active"
			}
			if st := h.state[unit]; st != "" {
				active = st
			}
			load, file := "loaded", "enabled"
			if v := h.load[unit]; v != "" {
				load = v
			}
			if v := h.fileState[unit]; v != "" {
				file = v
			}
			return []byte("ActiveState=" + active + "\nLoadState=" + load + "\nUnitFileState=" + file + "\n"), nil
		}
		return inner(args...)
	}
	return h
}

func (h *siteViewHost) verbs(verb string) []string {
	var out []string
	for _, call := range h.calls {
		if strings.HasPrefix(call, verb+" ") || call == verb {
			out = append(out, call)
		}
	}
	return out
}

// TestTheSiteViewStepBringsUnitsWrittenBeforeR4bAndRestartsEachRunningOneOnce:
// on a server with alpha.170's units, CelikPanel's own unchanged units of the
// current generation get the filtered account files bound right before the
// one hidden-paths list, sealed again, their ledger entry following; one
// daemon-reload; each one that ran is restarted once (try-restart: a stopped
// one stays stopped); a unit the owner changed and one of an earlier
// generation are named and left byte for byte. A second run writes, reloads
// and restarts nothing.
func TestTheSiteViewStepBringsUnitsWrittenBeforeR4bAndRestartsEachRunningOneOnce(t *testing.T) {
	h := newSiteViewHost(t)
	program := writeAddressBlockUnit(t, h.units, "celikrt-5.service", siteUnitSeal("celikrt-5.service", alpha170UnitBody("celikrt-5.service", "shop_test", false, 3)))
	app := writeAddressBlockUnit(t, h.units, "celiksvc-9.service", serviceapps.Seal(alpha170UnitBody("celiksvc-9.service", "flows_test", false, 3)))
	phpUnit := services.PerSitePHPUnit(12)
	phpBody := alpha170UnitBody(phpUnit, "shop_test", true, 3)
	php := writeAddressBlockUnit(t, h.php, phpUnit, siteUnitSeal(phpUnit, phpBody))
	if err := setSandboxLedgerEntry(php, perSitePHPUnitLedgerKind, sha256Text(phpBody)); err != nil {
		t.Fatal(err)
	}
	ownerText := siteUnitSeal("celikrt-6.service", alpha170UnitBody("celikrt-6.service", "other_test", false, 3)) + "Environment=OWNER=1\n"
	owner := writeAddressBlockUnit(t, h.units, "celikrt-6.service", ownerText)
	olderText := siteUnitSeal("celikrt-8.service", alpha170UnitBody("celikrt-8.service", "older_test", false, 2))
	older := writeAddressBlockUnit(t, h.units, "celikrt-8.service", olderText)
	// The program and the PHP service run; the service app is stopped.
	h.active["celikrt-5.service"], h.active[phpUnit] = true, true

	got := bringSiteViewToUnits()
	if got.Written != 3 || got.Already != 0 || got.Run != "" || got.ReloadFailed != "" || got.CheckedAt == "" {
		t.Fatalf("state = %+v", got)
	}
	want := []transport.SideDoorsAddressBlockUnit{
		{Unit: "celikrt-6.service", Reason: transport.SiteViewOwnerChanged},
		{Unit: "celikrt-8.service", Reason: transport.AddressBlockOlder},
	}
	if len(got.Units) != 2 || got.Units[0] != want[0] || got.Units[1] != want[1] {
		t.Fatalf("named units = %+v", got.Units)
	}
	for path, account := range map[string]string{program: "shop_test", app: "flows_test", php: "shop_test"} {
		text := readAddressBlockUnit(t, path)
		unit := filepath.Base(path)
		body, ours := siteUnitSealedBody(unit, text)
		if !ours {
			t.Fatalf("%s: the seal no longer verifies", unit)
		}
		if !strings.Contains(body, "\n"+sitesandbox.AccountViewLine(account)+"\n"+sitesandbox.SiteHiddenPathsLine()+"\n"+sitesandbox.AddressBlockLine()+"\n") {
			t.Fatalf("%s: not in the view's form:\n%s", unit, body)
		}
		if !strings.Contains(body, "\nSystemCallFilter="+sitesandbox.SyscallDeny+"\n"+sitesandbox.NoIOURingLine+"\nSystemCallErrorNumber=EPERM\n") {
			t.Fatalf("%s: no io_uring line after the deny line (R5a):\n%s", unit, body)
		}
		if strings.Count(body, "InaccessiblePaths=") != 1 || !strings.Contains(body, "Description=CelikPanel app: shop.example.test\n") {
			t.Fatalf("%s: one hidden line and the Description untouched expected:\n%s", unit, body)
		}
	}
	if readAddressBlockUnit(t, owner) != ownerText || readAddressBlockUnit(t, older) != olderText {
		t.Fatal("a unit the step must not change was changed")
	}
	if entry := readSandboxLedger()[php]; entry.RenderSHA256 == sha256Text(phpBody) {
		t.Fatalf("the PHP unit's ledger entry did not follow its body: %+v", entry)
	}
	if reloads := h.verbs("daemon-reload"); len(reloads) != 1 {
		t.Fatalf("%d reloads, want one: %v", len(reloads), h.calls)
	}
	restarts := h.verbs("try-restart")
	if len(restarts) != 2 || restarts[0] != "try-restart "+phpUnit || restarts[1] != "try-restart celikrt-5.service" {
		t.Fatalf("restarts = %v (want the two running units, once each)", restarts)
	}
	if len(got.Restarted) != 2 || len(got.Pending) != 2 {
		t.Fatalf("restarted = %v, to look at again = %v (both restarted now; a later check confirms them)", got.Restarted, got.Pending)
	}
	for _, call := range h.calls {
		if verb := strings.Fields(call)[0]; verb == "start" || verb == "stop" || verb == "restart" || verb == "reload" {
			t.Fatalf("the step ran systemctl %s", call)
		}
	}
	// The files were asked for before the units were written.
	asked := map[string]int{}
	for _, v := range h.views {
		asked[v]++
	}
	if len(h.views) != 3 || asked["shop_test"] != 2 || asked["flows_test"] != 1 {
		t.Fatalf("account files asked for = %v", h.views)
	}

	// Safe to repeat: nothing written, reloaded or restarted again.
	h.calls = nil
	before := readAddressBlockUnit(t, program)
	again := bringSiteViewToUnits()
	if again.Written != 0 || again.Already != 3 || len(again.Restarted) != 0 || len(again.Units) != 2 || len(again.Pending) != 0 {
		t.Fatalf("second run = %+v", again)
	}
	if _, err := os.Stat(siteViewRestartRecordPath()); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the record stayed after the later check saw both running: %v", err)
	}
	if readAddressBlockUnit(t, program) != before || len(h.verbs("daemon-reload")) != 0 || len(h.verbs("try-restart")) != 0 {
		t.Fatalf("the second run changed something: %v", h.calls)
	}
}

// TestTheSiteViewStepNamesARestartedUnitThatDoesNotRunUntilItRuns (D-024):
// a unit the step restarted that is not running a few seconds later is named
// start_failed, at this check and at every later one, until it runs; then the
// line goes. It is never restarted a second time.
func TestTheSiteViewStepNamesARestartedUnitThatDoesNotRunUntilItRuns(t *testing.T) {
	h := newSiteViewHost(t)
	writeAddressBlockUnit(t, h.units, "celikapp-7.service", siteUnitSeal("celikapp-7.service", alpha170UnitBody("celikapp-7.service", "shop_test", false, 3)))
	h.active["celikapp-7.service"] = true
	inner := appUnitSystemctl
	appUnitSystemctl = func(args ...string) ([]byte, error) {
		if len(args) > 0 && args[0] == "try-restart" {
			// The restarted program fails at its start (its view could not be
			// set up, for example).
			h.active[args[1]] = false
		}
		return inner(args...)
	}
	got := bringSiteViewToUnits()
	if got.Written != 1 || len(got.Units) != 1 || got.Units[0] != (transport.SideDoorsAddressBlockUnit{Unit: "celikapp-7.service", Reason: transport.SiteViewStartFailed}) {
		t.Fatalf("state = %+v", got)
	}
	h.calls = nil
	still := bringSiteViewToUnits()
	if still.Already != 1 || len(still.Units) != 1 || still.Units[0].Reason != transport.SiteViewStartFailed || len(h.verbs("try-restart")) != 0 {
		t.Fatalf("second check = %+v, calls %v", still, h.calls)
	}
	h.active["celikapp-7.service"] = true
	ran := bringSiteViewToUnits()
	if len(ran.Units) != 0 {
		t.Fatalf("a unit that runs again is still named: %+v", ran)
	}
	if _, err := os.Stat(siteViewRestartRecordPath()); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the record of units not running stayed: %v", err)
	}
}

// TestTheSiteViewStepLeavesAUnitWhoseAccountFilesCannotBeWritten: a unit
// that would bind files that are not there would not start, so it is left as
// it was (and not restarted) and named.
func TestTheSiteViewStepLeavesAUnitWhoseAccountFilesCannotBeWritten(t *testing.T) {
	h := newSiteViewHost(t)
	text := siteUnitSeal("celikrt-5.service", alpha170UnitBody("celikrt-5.service", "shop_test", false, 3))
	path := writeAddressBlockUnit(t, h.units, "celikrt-5.service", text)
	h.active["celikrt-5.service"] = true
	siteViewAccountView = func(string) error { return errors.New("read-only file system") }
	got := bringSiteViewToUnits()
	if got.Written != 0 || len(got.Units) != 1 || got.Units[0].Reason != transport.SiteViewAccountViewFailed {
		t.Fatalf("state = %+v", got)
	}
	if readAddressBlockUnit(t, path) != text || len(h.verbs("try-restart")) != 0 || len(h.verbs("daemon-reload")) != 0 {
		t.Fatalf("the unit was changed or restarted: %v", h.calls)
	}
}

// TestThePHPStateReadDoesNotBlameDropInsForAMissingAccountView (R4b): a
// running site PHP service whose file was written before R4b (or kept as the
// owner changed it) is proven without the bind of its account files; once the
// file carries the bind, the proof expects it again.
func TestThePHPStateReadDoesNotBlameDropInsForAMissingAccountView(t *testing.T) {
	h := newSiteViewHost(t)
	unit := services.PerSitePHPUnit(12)
	body := alpha170UnitBody(unit, "site_test", true, sitesandbox.Generation)
	path := writeAddressBlockUnit(t, h.php, unit, siteUnitSeal(unit, body))
	oldCaps, oldProve := perSitePHPCaps, perSitePHPProve
	t.Cleanup(func() { perSitePHPCaps, perSitePHPProve = oldCaps, oldProve })
	perSitePHPCaps = func(context.Context) sitesandbox.Caps { return cgroupCaps() }
	var seen []bool
	perSitePHPProve = func(_ context.Context, p sitesandbox.Profile, c sitesandbox.Caps) sitesandbox.ProofResult {
		seen = append(seen, c.UnitWithoutAccountView)
		bind, expected := sitesandbox.Expected(p, c, unit)["BindReadOnlyPaths"]
		if expected == c.UnitWithoutAccountView || (expected && !strings.Contains(bind.Value, "/etc/celikpanel-passwd/site_test/passwd")) {
			t.Fatalf("the proof's expectation does not follow the file (expected %v: %+v)", expected, bind)
		}
		return sitesandbox.ProofResult{OK: true, Code: sitesandbox.ProofOK}
	}
	if why, ok := perSitePHPStateProof(12, "site_test", "site_test"); !ok {
		t.Fatalf("not confirmed: %s", why)
	}
	next, changed, err := sitesandbox.SiteViewForm(body)
	if err != nil || !changed {
		t.Fatalf("the view form: changed %v, %v", changed, err)
	}
	if err := os.WriteFile(path, []byte(siteUnitSeal(unit, next)), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, ok := perSitePHPStateProof(12, "site_test", "site_test"); !ok {
		t.Fatal("not confirmed after the bind")
	}
	if len(seen) != 2 || !seen[0] || seen[1] {
		t.Fatalf("UnitWithoutAccountView per read = %v, want [true false]", seen)
	}
}
