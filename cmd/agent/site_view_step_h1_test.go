package main

import (
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/serviceapps"
	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/sitesandbox"
	"github.com/alicelik/celikpanel/internal/transport"
)

// betaHiddenLine is the one line v0.1.0-beta.1 and v0.1.0-beta.2 wrote: this
// release's line without H1's three paths (sitesandbox pins it against the
// tags' renders).
func betaHiddenLine() string {
	line := sitesandbox.SiteHiddenPathsLine()
	for _, p := range []string{"/etc/apache2", "/etc/exim4", "/var/spool/exim4"} {
		line = strings.Replace(line, " -"+p, "", 1)
	}
	return line
}

// betaUnitBody is a site unit's body as beta.1 and beta.2 wrote it: the
// account's files right before the one line, the io_uring line after the
// family's deny line.
func betaUnitBody(unit, account string) string {
	return "# A unit written by CelikPanel.\n" + sitesandbox.GenerationMarker + "3\n" +
		"[Unit]\nDescription=CelikPanel app (" + unit + ")\n\n[Service]\nUser=" + account + "\nSlice=system.slice\n" +
		"SystemCallArchitectures=native\nSystemCallFilter=@system-service\nSystemCallFilter=" + sitesandbox.SyscallDeny + "\n" +
		sitesandbox.NoIOURingLine + "\nSystemCallErrorNumber=EPERM\n" +
		"BindPaths=/run/celikpanel-sandbox/" + unit + "/app:/var/www/celikpanel/sites/shop.example.test\n" +
		sitesandbox.AccountViewLine(account) + "\n" + betaHiddenLine() + "\n" + sitesandbox.AddressBlockLine() +
		"\nLogRateLimitIntervalSec=30s\nSocketBindDeny=any\n\n[Install]\nWantedBy=multi-user.target\n"
}

// TestTheSiteViewStepBringsBetaUnitsToTheGrownList (H1, 19 December 2026): on
// a server with beta.1's or beta.2's units, CelikPanel's own unchanged units
// get this release's line in place (nothing else of the text changes), sealed
// again, with one daemon-reload and one try-restart of each one that ran, as
// alpha.170's units do; a unit the owner changed, and a sealed unit whose line
// is not one CelikPanel wrote, are named and left byte for byte. A second run
// changes nothing.
func TestTheSiteViewStepBringsBetaUnitsToTheGrownList(t *testing.T) {
	if betaHiddenLine() == sitesandbox.SiteHiddenPathsLine() {
		t.Fatal("this release's line has no H1 paths")
	}
	h := newSiteViewHost(t)
	programBody := betaUnitBody("celikrt-5.service", "shop_test")
	program := writeAddressBlockUnit(t, h.units, "celikrt-5.service", siteUnitSeal("celikrt-5.service", programBody))
	appBody := betaUnitBody("celiksvc-9.service", "flows_test")
	app := writeAddressBlockUnit(t, h.units, "celiksvc-9.service", serviceapps.Seal(appBody))
	phpUnit := services.PerSitePHPUnit(12)
	phpBody := betaUnitBody(phpUnit, "shop_test")
	php := writeAddressBlockUnit(t, h.php, phpUnit, siteUnitSeal(phpUnit, phpBody))
	ownerText := siteUnitSeal("celikrt-6.service", betaUnitBody("celikrt-6.service", "other_test"))
	ownerText = strings.Replace(ownerText, betaHiddenLine(), betaHiddenLine()+" -/srv/owner", 1)
	owner := writeAddressBlockUnit(t, h.units, "celikrt-6.service", ownerText)
	strangeBody := strings.Replace(betaUnitBody("celikrt-7.service", "strange_test"), betaHiddenLine(), betaHiddenLine()+" -/srv/x", 1)
	strangeText := siteUnitSeal("celikrt-7.service", strangeBody)
	strange := writeAddressBlockUnit(t, h.units, "celikrt-7.service", strangeText)
	h.active["celikrt-5.service"], h.active[phpUnit] = true, true

	got := bringSiteViewToUnits()
	if got.Written != 3 || got.Already != 0 || got.Run != "" || got.ReloadFailed != "" {
		t.Fatalf("state = %+v", got)
	}
	want := []transport.SideDoorsAddressBlockUnit{
		{Unit: "celikrt-6.service", Reason: transport.SiteViewOwnerChanged},
		{Unit: "celikrt-7.service", Reason: transport.AddressBlockUnexpectedForm},
	}
	if len(got.Units) != 2 || got.Units[0] != want[0] || got.Units[1] != want[1] {
		t.Fatalf("named units = %+v", got.Units)
	}
	for path, before := range map[string]string{program: programBody, app: appBody, php: phpBody} {
		unit := path[strings.LastIndex(path, "/")+1:]
		body, ours := siteUnitSealedBody(unit, readAddressBlockUnit(t, path))
		if !ours {
			t.Fatalf("%s: the seal no longer verifies", unit)
		}
		if body != strings.Replace(before, betaHiddenLine(), sitesandbox.SiteHiddenPathsLine(), 1) {
			t.Fatalf("%s: more than the line changed:\n%s", unit, body)
		}
	}
	if readAddressBlockUnit(t, owner) != ownerText || readAddressBlockUnit(t, strange) != strangeText {
		t.Fatal("a unit the step must not change was changed")
	}
	if reloads := h.verbs("daemon-reload"); len(reloads) != 1 {
		t.Fatalf("%d reloads, want one", len(reloads))
	}
	restarts := h.verbs("try-restart")
	if len(restarts) != 2 || restarts[0] != "try-restart "+phpUnit || restarts[1] != "try-restart celikrt-5.service" {
		t.Fatalf("restarts = %v (want the two running units, once each)", restarts)
	}
	h.calls = nil
	again := bringSiteViewToUnits()
	if again.Written != 0 || again.Already != 3 || len(again.Restarted) != 0 || len(again.Units) != 2 {
		t.Fatalf("second run = %+v", again)
	}
	if len(h.verbs("daemon-reload")) != 0 || len(h.verbs("try-restart")) != 0 {
		t.Fatalf("the second run changed something: %v", h.calls)
	}
}
