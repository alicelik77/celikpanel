package main

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// R3a fifth fix round (3 Dec 2026): what the fifth review found. Seams only:
// nothing starts, enables or loads a real unit.

// unitLinks plays what systemd does to the links of a unit in the fake unit
// folder: `disable` removes every symbolic link to the unit's file in every
// <name>.wants and <name>.requires folder (the owner's too); `enable` makes
// only the links of the unit's own [Install] section.
type unitLinks struct {
	dir string
}

func (l unitLinks) disable(t *testing.T, unit string) {
	t.Helper()
	file := filepath.Join(l.dir, unit)
	folders, _ := filepath.Glob(filepath.Join(l.dir, "*"))
	for _, folder := range folders {
		if !strings.HasSuffix(folder, ".wants") && !strings.HasSuffix(folder, ".requires") {
			continue
		}
		link := filepath.Join(folder, unit)
		info, err := os.Lstat(link)
		if err != nil || info.Mode()&os.ModeSymlink == 0 {
			continue
		}
		target, _ := os.Readlink(link)
		if !filepath.IsAbs(target) {
			target = filepath.Join(folder, target)
		}
		if filepath.Clean(target) == file {
			if err := os.Remove(link); err != nil {
				t.Fatal(err)
			}
		}
	}
}

// enable makes the unit's own links: WantedBy= of the unit file on disk.
func (l unitLinks) enable(t *testing.T, unit string) {
	t.Helper()
	file := filepath.Join(l.dir, unit)
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(string(raw), "\n") {
		value, ok := strings.CutPrefix(line, "WantedBy=")
		if !ok {
			continue
		}
		for _, target := range strings.Fields(value) {
			folder := filepath.Join(l.dir, target+".wants")
			if err := os.MkdirAll(folder, 0o755); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Lstat(filepath.Join(folder, unit)); err == nil {
				continue
			}
			if err := os.Symlink(file, filepath.Join(folder, unit)); err != nil {
				t.Fatal(err)
			}
		}
	}
}

// linkTo says whether path is a symbolic link to target.
func linkTo(path, target string) bool {
	info, err := os.Lstat(path)
	if err != nil || info.Mode()&os.ModeSymlink == 0 {
		return false
	}
	got, _ := os.Readlink(path)
	if !filepath.IsAbs(got) {
		got = filepath.Join(filepath.Dir(path), got)
	}
	return filepath.Clean(got) == target
}

// ownerLinksHost is the emergency's fake host over a fake unit folder holding
// site 12's unit file (PHP 8.4), whose systemctl moves the unit's links as
// systemd does.
func ownerLinksHost(t *testing.T) (*emergencyHost, unitLinks, *[]string) {
	t.Helper()
	dir := t.TempDir()
	oldDir, oldLedger := perSitePHPUnitDir, sandboxLedgerPath
	t.Cleanup(func() { perSitePHPUnitDir, sandboxLedgerPath = oldDir, oldLedger })
	perSitePHPUnitDir = dir
	sandboxLedgerPath = filepath.Join(t.TempDir(), "sandbox", "native-files.json")
	unitText := "[Unit]\nPartOf=php8.4-fpm.service\n[Service]\nExecStart=/usr/sbin/php-fpm8.4 -F -O -y /etc/celikpanel-php/12.conf\n[Install]\nWantedBy=multi-user.target php8.4-fpm.service\n"
	for _, unit := range []string{"celikphp-12.service", "celikphp-13.service"} {
		if err := os.WriteFile(filepath.Join(dir, unit), []byte(unitText), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	links := unitLinks{dir: dir}
	links.enable(t, "celikphp-12.service")
	return ownerLinksHostOver(t, links)
}

// SF-a: a lock and its end keep the links the server's owner made by hand
// (systemctl add-wants custom.target celikphp-12.service, add-requires
// backup.target …): the lock records them before its disable removes them,
// the unlock puts them back after its enable, then one daemon-reload. A
// second lock (the owner had enabled the unit by hand meanwhile: its own links
// only) finds them already gone and does not empty the record. Another site's
// link and a regular file with the unit's name are neither recorded nor
// touched; CelikPanel's own stale link in another PHP version's .wants folder
// (SF-1) is not the owner's and does not come back. Without the change the
// owner's links were gone after the unlock.
func TestALockAndItsEndKeepTheOwnersLinks(t *testing.T) {
	host, links, calls := ownerLinksHost(t)
	dir := links.dir
	own := filepath.Join(dir, "celikphp-12.service")
	custom := placeLink(t, dir, "custom.target.wants", "celikphp-12.service", own)
	backup := placeLink(t, dir, "backup.target.requires", "celikphp-12.service", "../celikphp-12.service")
	other := placeLink(t, dir, "custom.target.wants", "celikphp-13.service", filepath.Join(dir, "celikphp-13.service"))
	regular := placeLink(t, dir, "other.target.wants", "celikphp-12.service", "")
	stale := placeLink(t, dir, "php8.3-fpm.service.wants", "celikphp-12.service", own)

	before := host.inspect(t)
	if resp := emergencyLockPHP84(t, true, nil); !resp.Applied || resp.Error != "" || resp.OwnerLinks != "" {
		t.Fatalf("lock %+v", resp)
	}
	if !linkGone(custom) || !linkGone(backup) || !linkGone(stale) {
		t.Fatal("the fake disable left a link to the unit")
	}
	// The owner enables it by hand during the lock and the lock is taken
	// again: its disable finds no owner's link this time.
	host.units["celikphp-12"].enabled = true
	links.enable(t, "celikphp-12.service")
	if resp := emergencyLockPHP84(t, true, nil); !resp.Applied || resp.Error != "" {
		t.Fatalf("second lock %+v", resp)
	}

	*calls = nil
	resp := emergencyLockPHP84(t, false, before)
	if !resp.Applied || resp.Error != "" || resp.OwnerLinks != "" {
		t.Fatalf("unlock %+v", resp)
	}
	if !linkTo(custom, own) || !linkTo(backup, own) {
		t.Fatalf("the owner's links are not back: %v %v", linkTo(custom, own), linkTo(backup, own))
	}
	if !linkGone(stale) {
		t.Fatal("CelikPanel's own stale link of another PHP version came back as the owner's")
	}
	if !linkTo(other, filepath.Join(dir, "celikphp-13.service")) {
		t.Fatal("another site's link was touched")
	}
	if info, err := os.Lstat(regular); err != nil || !info.Mode().IsRegular() {
		t.Fatalf("the regular file with the unit's name was touched: %v", err)
	}
	enable, reloads, reloadAt := -1, 0, -1
	for i, call := range *calls {
		switch call {
		case "enable celikphp-12.service":
			enable = i
		case "daemon-reload":
			reloads, reloadAt = reloads+1, i
		}
	}
	if enable < 0 || reloads != 1 || reloadAt < enable {
		t.Fatalf("the unlock's systemctl calls %q: one daemon-reload after the enable", *calls)
	}
	// The record is gone once the links are back: a later unlock or enable
	// puts nothing back again.
	if made, note := perSitePHPPutBackOwnerLinks(12); made || note != "" {
		t.Fatalf("a second put-back made %v %q", made, note)
	}
}

// placeLink makes name in the folder `folder` of dir: a symbolic link to
// target, or a regular file when target is "".
func placeLink(t *testing.T, dir, folder, name, target string) string {
	t.Helper()
	return placeUnitLink(t, &perSitePHPHost{units: dir}, folder, name, target)
}

// SF-a: a recorded link whose folder has become a symbolic link is not
// created (none is followed): the unlock's answer names it with the command
// the server's owner runs, and the record is kept. Without the change it was
// lost without a word. alpha.157 eleventh fix round: a recorded folder that
// is gone (as systemctl disable leaves a folder it emptied) is made again
// with the link, as add-wants makes it; this test asserted before that it
// was not made.
func TestAnOwnersLinkThatCannotBePutBackIsNamed(t *testing.T) {
	host, links, _ := ownerLinksHost(t)
	dir := links.dir
	own := filepath.Join(dir, "celikphp-12.service")
	custom := placeLink(t, dir, "custom.target.wants", "celikphp-12.service", own)
	backup := placeLink(t, dir, "backup.target.requires", "celikphp-12.service", own)
	before := host.inspect(t)
	if resp := emergencyLockPHP84(t, true, nil); !resp.Applied || resp.Error != "" {
		t.Fatalf("lock %+v", resp)
	}
	if err := os.Remove(filepath.Dir(custom)); err != nil {
		t.Fatal(err)
	}
	elsewhere := t.TempDir()
	if err := os.Remove(filepath.Dir(backup)); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(elsewhere, filepath.Dir(backup)); err != nil {
		t.Fatal(err)
	}
	resp := emergencyLockPHP84(t, false, before)
	if !resp.Applied || resp.Error != "" {
		t.Fatalf("unlock %+v", resp)
	}
	if command := "sudo systemctl add-requires 'backup.target' celikphp-12.service"; !strings.Contains(resp.OwnerLinks, command) {
		t.Fatalf("the unlock's answer does not name %q: %q", command, resp.OwnerLinks)
	}
	if strings.Contains(resp.OwnerLinks, "'custom.target'") || !linkTo(custom, own) {
		t.Fatalf("the link whose folder was gone is not back with its folder: %q", resp.OwnerLinks)
	}
	if entries, _ := os.ReadDir(elsewhere); len(entries) != 0 {
		t.Fatal("a link was made through a folder that is a symbolic link")
	}
	if _, err := os.Lstat(perSitePHPOwnerLinksPath(12)); err != nil {
		t.Fatalf("the record was removed while a link is not back: %v", err)
	}
}

// SF-a with SF-2: a locked version's one-press move to another version puts
// the owner's links back at its successful end; a move that fails and is put
// back (stopped and disabled again, as the lock left it) loses none of them:
// the lock's end puts them back. Without the change the owner's link was gone
// after either.
func TestTheOnePressMoveKeepsTheOwnersLinks(t *testing.T) {
	for _, c := range []struct {
		name  string
		fails bool
	}{{"the move succeeds", false}, {"the move is put back", true}} {
		t.Run(c.name, func(t *testing.T) {
			h := perSitePHPChangeHost(t, "inactive")
			links := unitLinks{dir: h.units}
			links.enable(t, "celikphp-12.service")
			own := h.unitFile()
			custom := placeLink(t, h.units, "custom.target.wants", "celikphp-12.service", own)
			host, _, _ := ownerLinksHostOver(t, links)
			before := host.inspect(t)
			if resp := emergencyLockPHP84(t, true, nil); !resp.Applied || resp.Error != "" || !linkGone(custom) {
				t.Fatalf("lock %+v", resp)
			}
			inner := appUnitSystemctl
			appUnitSystemctl = func(args ...string) ([]byte, error) {
				out, err := inner(args...)
				if err == nil && args[len(args)-1] == "celikphp-12.service" {
					switch args[0] {
					case "disable":
						links.disable(t, "celikphp-12.service")
					case "enable":
						links.enable(t, "celikphp-12.service")
					}
				}
				return out, err
			}
			h.pingFails = c.fails
			move := perSitePHPChangeRequest(transport.SitePoolOperationSwitch)
			move.NewPHPVersion = "8.3"
			move.OwnServiceEnable, move.OwnServiceStart = true, true
			result, _ := applyPerSitePHPPool(move)
			if !c.fails {
				if !perSitePHPApplied(result.Outcome) || !linkTo(custom, own) {
					t.Fatalf("the move: %+v; the owner's link back %v", result, linkTo(custom, own))
				}
				return
			}
			if result.Outcome != transport.SiteFileOutcomeFailed || !hasCall(h.calls, "disable --now celikphp-12.service") || !linkGone(custom) {
				t.Fatalf("the failed move: %+v (calls %q)", result, h.calls)
			}
			// The lock's end enables it again on PHP 8.4: the link is back.
			host.units["celikphp-12"].enabled = false
			if resp := emergencyLockPHP84(t, false, before); !resp.Applied || resp.Error != "" || !linkTo(custom, own) {
				t.Fatalf("unlock after the put-back %+v; the owner's link back %v", resp, linkTo(custom, own))
			}
		})
	}
}

// realPerSitePHPVersionLocked is the switch's read of a version's lock as
// built (fakePerSitePHPHost replaces it with "never locked").
var realPerSitePHPVersionLocked = perSitePHPVersionLocked

// switchLockHost is the emergency's fake host for PHP 8.3 (its shared service
// and site 12's own one), read and changed through emergencySystemctl, whose
// candidates are found as the lock finds them: the shared service and the
// per-site units whose unit file names the version's program.
func switchLockHost(t *testing.T) *emergencyHost {
	t.Helper()
	oldSystemctl, oldCandidates, oldLocked := emergencySystemctl, emergencyUnitCandidates, perSitePHPVersionLocked
	t.Cleanup(func() {
		emergencySystemctl, emergencyUnitCandidates, perSitePHPVersionLocked = oldSystemctl, oldCandidates, oldLocked
	})
	host := &emergencyHost{units: map[string]*emergencyHostUnit{
		"php8.3-fpm":  {active: true, enabled: true},
		"celikphp-12": {active: true, enabled: true},
	}}
	emergencySystemctl = func(args ...string) ([]byte, error) {
		if args[0] == "daemon-reload" {
			return nil, nil
		}
		return host.systemctl(args...)
	}
	emergencyUnitCandidates = func(_, version string) ([]string, error) {
		return append([]string{"php" + version + "-fpm"}, perSitePHPUnitsOfVersion(version)...), nil
	}
	perSitePHPVersionLocked = realPerSitePHPVersionLocked
	return host
}

func emergencyLockPHP83(t *testing.T) transport.SetEmergencyUnitLockResponse {
	t.Helper()
	var resp transport.SetEmergencyUnitLockResponse
	if err := (&Agent{}).SetEmergencyUnitLockV1(&transport.SetEmergencyUnitLockRequest{
		ExpectedBuildCommit: strings.TrimSpace(buildCommit), Service: "php-fpm", Version: "8.3", Lock: true,
	}, &resp); err != nil {
		t.Fatal(err)
	}
	return resp
}

// Minor 3: a switch of a site's own PHP service to a version the security
// emergency's lock took just before is refused, read from systemd while the
// switch holds the lock's mutex and before anything is written: the site stays
// on PHP 8.4, running as before, its files untouched, no systemctl call made,
// and the answer's reason is the one the Panel words as a withdrawn version.
// Without the change the switch wrote the unit for PHP 8.3 and enabled the
// site on the locked version.
func TestASwitchToAVersionTheLockHoldsIsRefused(t *testing.T) {
	h := perSitePHPChangeHost(t, "active")
	host := switchLockHost(t)
	if resp := emergencyLockPHP83(t); !resp.Applied || resp.Error != "" || !host.units["php8.3-fpm"].masked {
		t.Fatalf("lock %+v", resp)
	}
	unitBefore, err := os.ReadFile(h.unitFile())
	if err != nil {
		t.Fatal(err)
	}
	configBefore, err := os.ReadFile(h.configFile())
	if err != nil {
		t.Fatal(err)
	}
	move := perSitePHPChangeRequest(transport.SitePoolOperationSwitch)
	move.NewPHPVersion = "8.3"
	result, err := applyPerSitePHPPool(move)
	if err != nil || result.Outcome != transport.SiteFileOutcomeRefused || result.Reason != transport.SiteFileReasonPerSitePHPVersionLocked ||
		!strings.Contains(result.Detail, "stays on PHP 8.4") {
		t.Fatalf("the switch to the locked version: %+v, %v", result, err)
	}
	unitAfter, _ := os.ReadFile(h.unitFile())
	configAfter, _ := os.ReadFile(h.configFile())
	if string(unitAfter) != string(unitBefore) || string(configAfter) != string(configBefore) {
		t.Fatal("the refused switch changed the site's files")
	}
	if len(h.calls) != 0 || h.active != "active" {
		t.Fatalf("the refused switch called systemctl %q", h.calls)
	}
	// The site's own service is no unit of the locked version, so the lock
	// left it running.
	if !host.units["celikphp-12"].active {
		t.Fatal("the site's own PHP service does not run")
	}
}

// Minor 3: a lock of the version a switch moves a site to, taken while the
// switch runs, waits for it (the switch holds the lock's mutex from before the
// managed configurations' lock to its end) and then finds the moved unit among
// the version's units: it is stopped and disabled with them. Without the
// change the lock ran in the middle of the switch, read the unit while it
// still named PHP 8.4 and left the site running on the locked version. The
// switch is held inside its check of the new configuration by a channel; no
// sleep orders the two.
func TestALockTakenDuringASwitchFindsTheMovedUnit(t *testing.T) {
	perSitePHPChangeHost(t, "active")
	host := switchLockHost(t)
	entered, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	check := perSitePHPConfigTest
	perSitePHPConfigTest = func(account serviceAppAccount, program, config string) error {
		if filepath.Base(program) == "php-fpm8.3" {
			once.Do(func() {
				close(entered)
				<-release
			})
		}
		return check(account, program, config)
	}
	move := perSitePHPChangeRequest(transport.SitePoolOperationSwitch)
	move.NewPHPVersion = "8.3"
	type switched struct {
		result transport.SiteFileResult
		err    error
	}
	switchDone := make(chan switched, 1)
	go func() {
		result, err := applyPerSitePHPPool(move)
		switchDone <- switched{result, err}
	}()
	<-entered
	if emergencyLockMu.TryLock() {
		emergencyLockMu.Unlock()
		close(release)
		<-switchDone
		t.Fatal("the switch runs without holding the security emergency lock's mutex")
	}
	lockDone := make(chan transport.SetEmergencyUnitLockResponse, 1)
	go func() {
		var resp transport.SetEmergencyUnitLockResponse
		_ = (&Agent{}).SetEmergencyUnitLockV1(&transport.SetEmergencyUnitLockRequest{
			ExpectedBuildCommit: strings.TrimSpace(buildCommit), Service: "php-fpm", Version: "8.3", Lock: true,
		}, &resp)
		lockDone <- resp
	}()
	close(release)
	moved := <-switchDone
	if moved.err != nil || !perSitePHPApplied(moved.result.Outcome) {
		t.Fatalf("the switch: %+v, %v", moved.result, moved.err)
	}
	resp := <-lockDone
	if !resp.Applied || resp.Error != "" {
		t.Fatalf("lock %+v", resp)
	}
	found := false
	for _, unit := range resp.Units {
		found = found || unit.Unit == "celikphp-12"
	}
	if !found || host.units["celikphp-12"].enabled || host.units["celikphp-12"].active {
		t.Fatalf("the lock's units %+v: the moved unit is not among them (enabled %v, running %v)", resp.Units,
			host.units["celikphp-12"].enabled, host.units["celikphp-12"].active)
	}
}

// SF-b: wherever a site's own PHP service runs and was not stopped while the
// sandbox proof could not confirm the site's limits with the owner's drop-ins
// present, what the proof could not confirm goes with them: the state read
// carries it beside the drop-ins (the Problems line and the alert), Apply's
// and the switch's answers carry it on its own (LimitsWhy) and first in their
// detail, so the bound never cuts it however many drop-ins follow. Without
// the change the state read threw it away, there was no LimitsWhy, and
// Apply's detail named the files first and lost the reason past the bound.
func TestWhatTheProofCouldNotConfirmGoesWithTheDropIns(t *testing.T) {
	var many []string
	for i := 0; i < 12; i++ {
		many = append(many, fmt.Sprintf("/etc/systemd/system/celikphp-12.service.d/%02d-the-owners-own-settings-for-this-site.conf", i))
	}
	dropIns := strings.Join(many, " ")
	const why = "a property differs"

	h := perSitePHPEnabledHost(t, "inactive")
	h.proofFails, h.dropIns = true, dropIns
	result, err := perSitePHPApplyAgain(h)
	if err != nil || result.Reason != transport.SiteFileReasonPerSitePHPDropIn || !strings.HasSuffix(result.LimitsWhy, why) ||
		!strings.HasPrefix(result.Detail, "the site's limits and protection could not be confirmed (") || !strings.Contains(result.Detail, why) ||
		!strings.Contains(result.Detail, many[0]) {
		t.Fatalf("Apply's answer: %+v %v", result, err)
	}

	systemctl := appUnitSystemctl
	stateShow(h, "active", many[0])
	states, err := readPerSitePHPServiceStates()
	appUnitSystemctl = systemctl
	if err != nil || len(states) != 1 || !reflect.DeepEqual(states[0].OwnerFiles, []string{many[0]}) || !strings.HasSuffix(states[0].LimitsUnconfirmed, why) {
		t.Fatalf("the state read: %+v %v", states, err)
	}

	h = perSitePHPEnabledHost(t, "active")
	h.proofFails, h.dropIns = true, dropIns
	move := perSitePHPChangeRequest(transport.SitePoolOperationSwitch)
	move.NewPHPVersion = "8.3"
	result, err = applyPerSitePHPPool(move)
	if err != nil || result.Reason != transport.SiteFileReasonPerSitePHPDropIn || !strings.HasSuffix(result.LimitsWhy, why) ||
		!strings.HasPrefix(result.Detail, "the site's limits and protection could not be confirmed (") || !strings.Contains(result.Detail, why) {
		t.Fatalf("the switch's answer: %+v %v", result, err)
	}
}

// Minor 2: a locked version's one-press move that fails is put back on the
// locked version stopped and disabled, as the lock left it; where that
// disable itself fails, the answer says first that the service may start at
// the next boot and names the one command. Without the change the answer's
// detail named only the move's own failure.
func TestAPutBackThatCannotDisableSaysTheServiceMayStartAtBoot(t *testing.T) {
	h := perSitePHPChangeHost(t, "inactive")
	h.pingFails, h.failOn = true, "disable"
	move := perSitePHPChangeRequest(transport.SitePoolOperationSwitch)
	move.NewPHPVersion = "8.3"
	move.OwnServiceEnable, move.OwnServiceStart = true, true
	result, _ := applyPerSitePHPPool(move)
	if result.Outcome != transport.SiteFileOutcomeFailed || !hasCall(h.calls, "disable --now celikphp-12.service") {
		t.Fatalf("the failed move: %+v (calls %q)", result, h.calls)
	}
	want := "celikphp-12.service could not be disabled again, so it may start at the next boot on the locked PHP 8.4; the server administrator runs sudo systemctl disable --now celikphp-12.service"
	if !strings.HasPrefix(result.Detail, want) {
		t.Fatalf("the answer's detail %q does not start with %q", result.Detail, want)
	}
}

// ownerLinksHostOver is the emergency's fake host whose systemctl moves site
// 12's links in the unit folder of `links` as systemd does (every call but a
// read is recorded).
func ownerLinksHostOver(t *testing.T, links unitLinks) (*emergencyHost, unitLinks, *[]string) {
	t.Helper()
	oldSystemctl, oldCandidates := emergencySystemctl, emergencyUnitCandidates
	t.Cleanup(func() { emergencySystemctl, emergencyUnitCandidates = oldSystemctl, oldCandidates })
	host := &emergencyHost{units: map[string]*emergencyHostUnit{
		"php8.4-fpm":  {active: true, enabled: true},
		"celikphp-12": {active: true, enabled: true},
	}}
	var all []string
	emergencySystemctl = func(args ...string) ([]byte, error) {
		if args[0] == "daemon-reload" {
			all = append(all, "daemon-reload")
			return nil, nil
		}
		out, err := host.systemctl(args...)
		if args[0] != "show" {
			all = append(all, strings.Join(args, " "))
		}
		if err == nil && args[len(args)-1] == "celikphp-12.service" {
			switch args[0] {
			case "disable":
				links.disable(t, "celikphp-12.service")
			case "enable":
				links.enable(t, "celikphp-12.service")
			}
		}
		return out, err
	}
	emergencyUnitCandidates = func(string, string) ([]string, error) { return []string{"php8.4-fpm", "celikphp-12"}, nil }
	return host, links, &all
}
