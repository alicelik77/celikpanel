package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/transport"
)

// R3-0: the Agent accepts and reads a site whose PHP runs in a PHP service of
// its own (celikphp-<id>.service, /run/celikphp/<id>/php.sock), and writes
// nothing of that form. The fixtures are made by the tests.

func TestVhostOfAPerSitePHPSiteNamesItsOwnSocketOnly(t *testing.T) {
	request := validApplyVhostRequest(t)
	request.PHPSocket = "/run/celikphp/42/php.sock"
	data, err := validatedVhostData(&request)
	if err != nil {
		t.Fatalf("the site's own PHP service socket was refused: %v", err)
	}
	if data.PHPSocket != "/run/celikphp/42/php.sock" {
		t.Fatalf("socket = %q", data.PHPSocket)
	}
	generator, err := services.NewNginxGenerator()
	if err != nil {
		t.Fatal(err)
	}
	rendered, err := generator.Render(data)
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	if !strings.Contains(rendered, "fastcgi_pass unix:/run/celikphp/42/php.sock;") {
		t.Fatalf("the vhost does not name the recorded socket:\n%s", rendered)
	}
	// Another site's service, outside the fixed pattern, a directive, a path
	// walk, not the service's socket, padding.
	for _, refused := range []string{
		"/run/celikphp/41/php.sock",
		"/run/celikphp/042/php.sock",
		"/var/run/celikphp/42/php.sock",
		"/run/celikphp/42/php.sock;include /x",
		"/run/celikphp/42/../41/php.sock",
		"/run/celikphp/42/other.sock",
		"/run/celikphp/42/php.sock ",
	} {
		other := validApplyVhostRequest(t)
		other.PHPSocket = refused
		if _, err := validatedVhostData(&other); err == nil {
			t.Fatalf("%q was accepted for site 42", refused)
		}
	}
	// The shared form is accepted as before.
	shared := validApplyVhostRequest(t)
	if _, err := validatedVhostData(&shared); err != nil {
		t.Fatalf("the shared form's socket: %v", err)
	}
}

func TestPoolPageReadOfAPerSiteSiteNamesOnlyThatSitesPool(t *testing.T) {
	for _, req := range []transport.GetPHPPoolConfigRequest{
		{Version: "8.4", PoolName: "site13", SiteID: 12, PHPForm: transport.SitePHPFormPerSite},
		{Version: "8.4", PoolName: "site12", SiteID: 0, PHPForm: transport.SitePHPFormPerSite},
		{Version: "8.4", PoolName: "site12", SiteID: 12, PHPForm: "elsewhere"},
	} {
		var resp transport.PHPPoolConfig
		if err := (&Agent{}).GetPHPPoolConfig(req, &resp); err == nil {
			t.Fatalf("%+v was read", req)
		}
	}
}

// R3-0 fix round: the Agent's read of whether a site's own PHP service is
// still on the server looks at that site's own unit file and configuration
// only (both from the site number), and anything there counts as there.
func TestTheOwnPHPServiceReadCannotBeSteeredToAnotherSite(t *testing.T) {
	units, configs := t.TempDir(), t.TempDir()
	old := perSitePHPUnitDir
	perSitePHPUnitDir = units
	t.Cleanup(func() { perSitePHPUnitDir = old })
	t.Cleanup(services.SetPerSitePHPConfigDirForTest(configs))
	writePerSiteUnitFixture(t, units, "celikphp-13.service", "/usr/sbin/php-fpm8.4 -F -O -y /etc/celikpanel-php/13.conf")
	if err := os.WriteFile(filepath.Join(configs, "13.conf"), []byte("[global]\n[site13]\n"), 0o640); err != nil {
		t.Fatal(err)
	}
	ask := func(siteID int, username, socketOf string) transport.SitePHPServiceFiles {
		t.Helper()
		var resp transport.InspectSiteFileResponse
		if err := (&Agent{}).InspectSitePool(&transport.SitePoolRequest{
			ExpectedBuildCommit: strings.TrimSpace(buildCommit), SiteID: siteID, Username: username, PHPVersion: "8.4",
			Operation: transport.SitePoolOperationInspect, PHPForm: transport.SitePHPFormPerSite,
			ExpectedFileSHA256: socketOf,
		}, &resp); err != nil || resp.Error != "" || resp.PHPService == nil {
			t.Fatalf("site %d: %v %q %+v", siteID, err, resp.Error, resp.PHPService)
		}
		return *resp.PHPService
	}
	// Site 12's files are not there, whatever else the request names.
	if got := ask(12, "site13user", "/run/celikphp/13/php.sock"); got != (transport.SitePHPServiceFiles{SiteID: 12, Unit: "celikphp-12.service"}) {
		t.Fatalf("site 12 = %+v", got)
	}
	if got := ask(13, "site13user", ""); !got.UnitFile || !got.ConfigFile || got.Gone() {
		t.Fatalf("site 13 = %+v", got)
	}
	// A link in site 12's place counts as there (never followed, never gone).
	if err := os.Symlink(filepath.Join(units, "celikphp-13.service"), filepath.Join(units, "celikphp-12.service")); err != nil {
		t.Fatal(err)
	}
	if got := ask(12, "site12user", ""); !got.UnitFile || got.ConfigFile || got.Gone() {
		t.Fatalf("site 12 with a link = %+v", got)
	}
	// A request of the shared form gets no answer about any service.
	var resp transport.InspectSiteFileResponse
	_ = (&Agent{}).InspectSitePool(&transport.SitePoolRequest{ExpectedBuildCommit: strings.TrimSpace(buildCommit), SiteID: 13,
		Username: "site13user", PHPVersion: "8.4", Operation: transport.SitePoolOperationInspect}, &resp)
	if resp.PHPService != nil {
		t.Fatalf("shared form answered %+v", resp.PHPService)
	}
}

func TestRestartNeedsCountsASiteOwnPHPServiceAsPHP(t *testing.T) {
	// R3a part 6: one site's PHP ("php_site"), not every PHP site of a version.
	item := restartNeedsService("celikphp-12.service", []string{"/usr/lib/x.so"})
	if item.Interruption != "php_site" {
		t.Fatalf("interruption = %q", item.Interruption)
	}
	if got := restartInterruption("celikphp-x.service", nil); got != "other" {
		t.Fatalf("a unit outside the pattern is %q", got)
	}
}

// writePerSiteUnitFixture writes a per-site unit as a later release would.
func writePerSiteUnitFixture(t *testing.T, dir, name, execStart string) {
	t.Helper()
	text := "[Unit]\nDescription=PHP of site\n\n[Service]\nType=notify\nExecStart=" + execStart + "\n"
	if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestSecurityEmergencyStopReachesTheVersionsPerSitePHPServices(t *testing.T) {
	dir := t.TempDir()
	old := perSitePHPUnitDir
	perSitePHPUnitDir = dir
	t.Cleanup(func() { perSitePHPUnitDir = old })
	writePerSiteUnitFixture(t, dir, "celikphp-12.service", "/usr/sbin/php-fpm8.4 -F -O -y /etc/celikpanel-php/12.conf")
	writePerSiteUnitFixture(t, dir, "celikphp-13.service", "/usr/sbin/php-fpm8.3 -F -O -y /etc/celikpanel-php/13.conf")
	writePerSiteUnitFixture(t, dir, "celikphp-x.service", "/usr/sbin/php-fpm8.4 -F")
	writePerSiteUnitFixture(t, dir, "other.service", "/usr/sbin/php-fpm8.4 -F")
	if err := os.Symlink(filepath.Join(dir, "celikphp-12.service"), filepath.Join(dir, "celikphp-14.service")); err != nil {
		t.Fatal(err)
	}
	if units := emergencyPHPUnits(nil, "8.4"); strings.Join(units, ",") != "php8.4-fpm,celikphp-12" {
		t.Fatalf("units of 8.4 = %v", units)
	}
	// Fix round (5b): spaces around "=" are read; the last ExecStart counts.
	writePerSiteUnitFixture(t, dir, "celikphp-15.service", "/usr/sbin/php-fpm8.3 -F\nExecStart=\nExecStart = /usr/sbin/php-fpm8.4 -F -O -y /etc/celikpanel-php/15.conf")
	if got := perSitePHPUnitProgram(filepath.Join(dir, "celikphp-15.service")); got != "php-fpm8.4" {
		t.Fatalf("program of a unit with spaces around = is %q", got)
	}
	if err := os.Remove(filepath.Join(dir, "celikphp-15.service")); err != nil {
		t.Fatal(err)
	}

	// The lock stops the per-site service and masks only the shared one.
	oldSystemctl, oldCandidates := emergencySystemctl, emergencyUnitCandidates
	t.Cleanup(func() { emergencySystemctl, emergencyUnitCandidates = oldSystemctl, oldCandidates })
	emergencyUnitCandidates = func(service, version string) ([]string, error) {
		return emergencyPHPUnits(nil, version), nil
	}
	state := map[string]*transport.EmergencyUnitState{
		"php8.4-fpm":  {Present: true, Active: true},
		"celikphp-12": {Present: true, Active: true},
	}
	var calls []string
	emergencySystemctl = func(args ...string) ([]byte, error) {
		calls = append(calls, strings.Join(args, " "))
		// R3a fix round (L-M4): `disable --now`, `mask --now` stop the unit
		// after disabling or masking it.
		if len(args) > 2 && args[1] == "--now" {
			args = append([]string{args[0]}, args[2:]...)
			defer func() { state[strings.TrimSuffix(args[1], ".service")].Active = false }()
		}
		unit := strings.TrimSuffix(args[1], ".service")
		s := state[unit]
		if s == nil {
			return nil, errors.New("unknown unit")
		}
		switch args[0] {
		case "show":
			load, active, file := "loaded", "inactive", "enabled"
			if s.Active {
				active = "active"
			}
			if s.Masked {
				load, file = "masked", "masked"
			}
			if s.Disabled {
				file = "disabled"
			}
			return []byte("Id=" + unit + ".service\nLoadState=" + load + "\nActiveState=" + active + "\nUnitFileState=" + file + "\n"), nil
		case "stop":
			s.Active = false
		case "start":
			s.Active = true
		case "mask":
			s.Masked = true
		case "unmask":
			s.Masked = false
		case "disable":
			s.Disabled = true
		case "enable":
			s.Disabled = false
		}
		return nil, nil
	}
	var resp transport.SetEmergencyUnitLockResponse
	if err := (&Agent{}).SetEmergencyUnitLockV1(&transport.SetEmergencyUnitLockRequest{
		ExpectedBuildCommit: strings.TrimSpace(buildCommit), Service: "php-fpm", Version: "8.4", Lock: true,
	}, &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Error != "" || !resp.Applied {
		t.Fatalf("lock = %+v (calls %v)", resp, calls)
	}
	// R3a part 5: the per-site service is also disabled (it cannot be
	// masked), so a reboot does not start it.
	if state["celikphp-12"].Active || state["celikphp-12"].Masked || !state["celikphp-12"].Disabled || !state["php8.4-fpm"].Masked || state["php8.4-fpm"].Active {
		t.Fatalf("after the lock: shared %+v, per-site %+v", *state["php8.4-fpm"], *state["celikphp-12"])
	}
	for _, call := range calls {
		if call == "mask celikphp-12.service" {
			t.Fatalf("the per-site unit was masked: %v", calls)
		}
	}

	// The unlock starts it again, as it ran before.
	resp = transport.SetEmergencyUnitLockResponse{}
	if err := (&Agent{}).SetEmergencyUnitLockV1(&transport.SetEmergencyUnitLockRequest{
		ExpectedBuildCommit: strings.TrimSpace(buildCommit), Service: "php-fpm", Version: "8.4", Lock: false,
		Before: map[string]transport.EmergencyUnitState{
			"php8.4-fpm":  {Present: true, Active: true},
			"celikphp-12": {Present: true, Active: true},
		},
	}, &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Error != "" || !resp.Applied || !state["celikphp-12"].Active || state["celikphp-12"].Disabled || !state["php8.4-fpm"].Active || state["php8.4-fpm"].Masked {
		t.Fatalf("unlock = %+v; shared %+v, per-site %+v", resp, *state["php8.4-fpm"], *state["celikphp-12"])
	}
}

func TestALaterReleasesPHPMoveRecordIsKeptAsItIs(t *testing.T) {
	dir := t.TempDir()
	oldJournal, oldOutcomes := siteMoveJournalPath, siteMoveOutcomesPath
	siteMoveJournalPath = filepath.Join(dir, "site-slice-move.json")
	siteMoveOutcomesPath = filepath.Join(dir, "site-slice-move-outcomes.json")
	t.Cleanup(func() { siteMoveJournalPath, siteMoveOutcomesPath = oldJournal, oldOutcomes })

	// A later release's record (version 4) with a PHP part this release
	// does not know, written by the test.
	raw := []byte(`{"version":4,"site_id":12,"slice":"celiksite_12.slice","request_id":"r","started_at":"2026-12-01T00:00:00Z",` +
		`"slice_file":"","slice_existed":true,"units":[],"php":{"step":"vhost_switched","socket":"/run/celikphp/12/php.sock","future":[1,2]}}`)
	if err := os.WriteFile(siteMoveJournalPath, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	journal, err := readSiteMoveJournal()
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if !siteMoveRecordOfLaterPHP(journal) {
		t.Fatal("the record was not recognised as a later release's PHP move")
	}

	// Fix round: its own reason, no program named (none of this release's
	// was moved), and the status read carries the same to the card.
	recovered := recoverSiteSliceMoveAtStart()
	if recovered == nil || recovered.siteID != 12 || !recovered.record.Kept ||
		recovered.record.Reason != transport.SiteMoveReasonLaterRelease || len(recovered.record.Units) != 0 {
		t.Fatalf("recovery at start = %+v", recovered)
	}
	if again := recoverSiteSliceMove(time.Now().Add(time.Minute), true); again == nil || !again.record.Kept ||
		again.record.Reason != transport.SiteMoveReasonLaterRelease {
		t.Fatalf("Try again = %+v", again)
	}
	read := resolveKeptSiteMove(journal, nil)["12"]
	if !read.Kept || read.Reason != transport.SiteMoveReasonLaterRelease || len(read.Units) != 0 {
		t.Fatalf("status read = %+v", read)
	}
	after, err := os.ReadFile(siteMoveJournalPath)
	if err != nil || string(after) != string(raw) {
		t.Fatalf("the record was rewritten or removed: %v\n%s", err, after)
	}
	// Writing the record through this release keeps the PHP part.
	journal.SliceAfter = "x"
	encoded, _ := json.Marshal(journal)
	var back map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &back); err != nil || !strings.Contains(string(back["php"]), `"future":[1,2]`) {
		t.Fatalf("the PHP part was not kept: %s", encoded)
	}
}
