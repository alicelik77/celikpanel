package main

import (
	"errors"
	"fmt"
	"os"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/transport"
)

// R3a part 5 (2 Dec 2026): the server's own events reach the sites' own PHP
// services. Seams only: nothing starts, reloads or stops a real unit.

// After an extension or php.ini change of a version, every running site's
// own service of that version is reloaded, one by one; one whose reload is
// refused is restarted; a failure of one never keeps the others from theirs;
// a stopped one stays stopped; nothing else is named.
func TestAServerPHPChangeReloadsTheVersionsOwnServicesOneByOne(t *testing.T) {
	oldUnits, oldSystemctl := perSitePHPVersionUnits, appUnitSystemctl
	t.Cleanup(func() { perSitePHPVersionUnits, appUnitSystemctl = oldUnits, oldSystemctl })
	perSitePHPVersionUnits = func(version string) []string {
		if version != "8.4" {
			return nil
		}
		return []string{"celikphp-11", "celikphp-12", "celikphp-13", "celikphp-14"}
	}
	active := map[string]string{"celikphp-11.service": "active", "celikphp-12.service": "active", "celikphp-13.service": "inactive", "celikphp-14.service": "active"}
	var calls []string
	var mu sync.Mutex // R3a fix round (L-M2): eight at once
	appUnitSystemctl = func(args ...string) ([]byte, error) {
		if args[0] == "show" {
			return []byte(active[args[1]] + "\n"), nil
		}
		call := strings.Join(args, " ")
		mu.Lock()
		calls = append(calls, call)
		mu.Unlock()
		switch call {
		case "reload celikphp-12.service", "reload celikphp-14.service", "restart celikphp-14.service":
			return []byte("Job failed"), errors.New("exit status 1")
		}
		return nil, nil
	}
	failed := reloadPerSitePHPServicesOfVersion("8.4")
	// R3a third fix round (S1): each restart has the start count cleared first.
	want := []string{"reload celikphp-11.service", "reload celikphp-12.service", "reload celikphp-14.service",
		"reset-failed celikphp-12.service", "reset-failed celikphp-14.service", "restart celikphp-12.service", "restart celikphp-14.service"}
	sort.Strings(calls)
	if !reflect.DeepEqual(calls, want) {
		t.Fatalf("systemctl %q\nwant %q", calls, want)
	}
	if len(failed) != 2 || !strings.Contains(failed[0], "restarted instead") || !strings.Contains(failed[1], "not running now") {
		t.Fatalf("failures %q", failed)
	}
	calls = nil
	if failed := reloadPerSitePHPServicesOfVersion("8.3"); len(failed) != 0 || len(calls) != 0 {
		t.Fatalf("another version: %q %q", failed, calls)
	}
}

// R3a fix round (L-M2): 200 sites' own services of a version, each reload
// taking 20 ms here: never more than eight at once, every one reloaded once,
// and the event's wait is about a twenty-fifth of one after another.
func TestAServerPHPChangeReloads200ServicesEightAtOnce(t *testing.T) {
	oldUnits, oldSystemctl := perSitePHPVersionUnits, appUnitSystemctl
	t.Cleanup(func() { perSitePHPVersionUnits, appUnitSystemctl = oldUnits, oldSystemctl })
	var units []string
	for i := 1; i <= 200; i++ {
		units = append(units, fmt.Sprintf("celikphp-%d", i))
	}
	perSitePHPVersionUnits = func(string) []string { return units }
	var (
		mu               sync.Mutex
		running, maximum int
		reloaded         = map[string]int{}
	)
	const each = 20 * time.Millisecond
	appUnitSystemctl = func(args ...string) ([]byte, error) {
		if args[0] == "show" {
			return []byte("active\n"), nil
		}
		mu.Lock()
		running++
		if running > maximum {
			maximum = running
		}
		reloaded[args[1]]++
		mu.Unlock()
		time.Sleep(each)
		mu.Lock()
		running--
		mu.Unlock()
		return nil, nil
	}
	started := time.Now()
	if failed := reloadPerSitePHPServicesOfVersion("8.4"); len(failed) != 0 {
		t.Fatalf("failures %q", failed)
	}
	took := time.Since(started)
	if maximum > perSitePHPReloadsAtOnce || maximum < 2 {
		t.Fatalf("%d reloads at once, want at most %d (and more than one)", maximum, perSitePHPReloadsAtOnce)
	}
	if len(reloaded) != 200 {
		t.Fatalf("%d services reloaded, want 200", len(reloaded))
	}
	for unit, n := range reloaded {
		if n != 1 {
			t.Fatalf("%s reloaded %d times", unit, n)
		}
	}
	serial := 200 * each
	t.Logf("200 services, %v each: %v eight at once (%v one after another), at most %d at once", each, took.Round(time.Millisecond), serial, maximum)
	if took > serial/2 {
		t.Fatalf("took %v, one after another is %v", took, serial)
	}
}

// Each server change of a version's PHP settings (the extension switch, the
// three php.ini writers) reaches the sites' own services after it succeeded
// on the shared service: the step is in each RPC, after the change.
func TestEveryServerPHPChangeReachesTheSitesOwnServices(t *testing.T) {
	for file, functions := range map[string][]string{
		"php_rpc.go":          {"TogglePHPExtension", "UpdatePHPConfiguration"},
		"config_rpc.go":       {"UpdatePHPConfig"},
		"php_advanced_rpc.go": {"UpdateExtendedPHPConfig"},
	} {
		source, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for _, name := range functions {
			body := regexp.MustCompile(`(?s)func \(a \*Agent\) ` + name + `\(.*?\n}\n`).FindString(string(source))
			if body == "" || !strings.Contains(body, "afterPHPServerChange(") {
				t.Errorf("%s in %s does not reload the sites' own PHP services", name, file)
			}
		}
	}
}

// emergencyHost is a fake systemd for the emergency: each unit enabled or
// disabled, masked or not, running or not; a reboot starts exactly the units
// that are enabled and not masked (what multi-user.target pulls in).
type emergencyHost struct {
	units map[string]*emergencyHostUnit
	calls []string
}

type emergencyHostUnit struct{ active, enabled, masked bool }

func (h *emergencyHost) systemctl(args ...string) ([]byte, error) {
	call := strings.Join(args, " ")
	// R3a fix round (L-M4): `disable --now` and `mask --now` stop the unit
	// after disabling or masking it.
	now := len(args) > 2 && args[1] == "--now"
	if now {
		args = append([]string{args[0]}, args[2:]...)
	}
	unit := strings.TrimSuffix(args[1], ".service")
	u := h.units[unit]
	if u == nil {
		return nil, errors.New("unknown unit")
	}
	if args[0] != "show" {
		h.calls = append(h.calls, call)
	}
	if now && (args[0] == "disable" || args[0] == "mask") && !(args[0] == "mask" && strings.HasPrefix(unit, "celikphp-")) {
		defer func() { u.active = false }()
	}
	switch args[0] {
	case "show":
		load, active, file := "loaded", "inactive", "disabled"
		if u.active {
			active = "active"
		}
		if u.enabled {
			file = "enabled"
		}
		if u.masked {
			load, file = "masked", "masked"
		}
		return []byte("Id=" + unit + ".service\nLoadState=" + load + "\nActiveState=" + active + "\nUnitFileState=" + file + "\n"), nil
	case "stop":
		u.active = false
	case "start":
		if u.masked {
			return nil, errors.New("unit is masked")
		}
		u.active = true
	case "mask":
		if strings.HasPrefix(unit, "celikphp-") {
			// The lab (2 Dec 2026, item 10): a unit whose file is in
			// /etc/systemd/system cannot be masked.
			return []byte("Failed to mask unit: File /etc/systemd/system/" + unit + ".service already exists"), errors.New("exit status 1")
		}
		u.masked = true
	case "unmask":
		u.masked = false
	case "disable":
		u.enabled = false
	case "enable":
		u.enabled = true
	}
	return nil, nil
}

func (h *emergencyHost) reboot() {
	for _, u := range h.units {
		u.active = u.enabled && !u.masked
	}
}

func (h *emergencyHost) inspect(t *testing.T) map[string]transport.EmergencyUnitState {
	t.Helper()
	units, err := inspectEmergencyUnits("php-fpm", "8.4")
	if err != nil {
		t.Fatal(err)
	}
	image := map[string]transport.EmergencyUnitState{}
	for _, unit := range units {
		image[unit.Unit] = unit.State
	}
	return image
}

func emergencyLockPHP84(t *testing.T, lock bool, before map[string]transport.EmergencyUnitState) transport.SetEmergencyUnitLockResponse {
	t.Helper()
	var resp transport.SetEmergencyUnitLockResponse
	if err := (&Agent{}).SetEmergencyUnitLockV1(&transport.SetEmergencyUnitLockRequest{
		ExpectedBuildCommit: strings.TrimSpace(buildCommit), Service: "php-fpm", Version: "8.4", Lock: lock, Before: before,
	}, &resp); err != nil {
		t.Fatal(err)
	}
	return resp
}

// The security emergency for a PHP version keeps the version's sites' own
// PHP services stopped across a reboot (they are disabled: mask cannot hold
// them) and its end puts back exactly what the emergency stopped: a service
// that ran runs and starts at boot again; one its owner had stopped and
// disabled stays so; one its owner had stopped but left enabled is enabled
// again and not started; one its owner started by hand while it was disabled
// runs again and stays disabled.
func TestTheEmergencyKeepsSitesOwnPHPServicesStoppedAcrossAReboot(t *testing.T) {
	host := &emergencyHost{units: map[string]*emergencyHostUnit{
		"php8.4-fpm":  {active: true, enabled: true},
		"celikphp-12": {active: true, enabled: true},
		"celikphp-13": {active: false, enabled: false},
		"celikphp-14": {active: false, enabled: true},
		"celikphp-15": {active: true, enabled: false},
	}}
	oldSystemctl, oldCandidates := emergencySystemctl, emergencyUnitCandidates
	t.Cleanup(func() { emergencySystemctl, emergencyUnitCandidates = oldSystemctl, oldCandidates })
	emergencySystemctl = host.systemctl
	emergencyUnitCandidates = func(string, string) ([]string, error) {
		return []string{"php8.4-fpm", "celikphp-12", "celikphp-13", "celikphp-14", "celikphp-15"}, nil
	}

	before := host.inspect(t) // what the Panel stores first
	if s := before["celikphp-13"]; !s.Disabled || before["php8.4-fpm"].Disabled {
		t.Fatalf("before-image %+v", before)
	}
	if resp := emergencyLockPHP84(t, true, nil); !resp.Applied || resp.Error != "" {
		t.Fatalf("lock %+v (calls %q)", resp, host.calls)
	}
	for _, call := range host.calls {
		if strings.HasPrefix(call, "mask celikphp-") || strings.Contains(call, "celikphp-13") {
			t.Fatalf("the lock called systemctl %s", call)
		}
	}
	// R3a fix round (L-M4): each unit is kept from starting and stopped in
	// one step, disabled (or masked) first; one already disabled is only
	// stopped; none is stopped and then disabled. R3a third fix round (S2):
	// in this order, as issued: every site's own service before the shared
	// service's mask --now (whose stop reaches the sites through PartOf=).
	wantLock := []string{"disable --now celikphp-12.service", "disable celikphp-14.service", "stop celikphp-15.service", "mask --now php8.4-fpm.service"}
	if !reflect.DeepEqual(host.calls, wantLock) {
		t.Fatalf("lock steps as issued %q, want %q", host.calls, wantLock)
	}
	host.reboot()
	for name, u := range host.units {
		if u.active {
			t.Fatalf("%s runs after a reboot during the emergency (%+v)", name, *u)
		}
	}

	host.calls = nil
	if resp := emergencyLockPHP84(t, false, before); !resp.Applied || resp.Error != "" {
		t.Fatalf("unlock %+v (calls %q)", resp, host.calls)
	}
	want := map[string]emergencyHostUnit{
		"php8.4-fpm":  {active: true, enabled: true},
		"celikphp-12": {active: true, enabled: true},
		"celikphp-13": {active: false, enabled: false},
		"celikphp-14": {active: false, enabled: true},
		"celikphp-15": {active: true, enabled: false},
	}
	for name, u := range want {
		if *host.units[name] != u {
			t.Fatalf("%s after the unlock: %+v, want %+v (calls %q)", name, *host.units[name], u, host.calls)
		}
	}
	host.reboot()
	if !host.units["celikphp-12"].active || host.units["celikphp-13"].active {
		t.Fatalf("after the next reboot: %+v %+v", *host.units["celikphp-12"], *host.units["celikphp-13"])
	}
}

// R3a third fix round (S2): the order of the lock does not rest on the units'
// names. The distributions' shared units happen to sort after "celikphp-";
// here the shared unit's name sorts first, and the sites' own services are
// still disabled and stopped before it is masked and stopped.
func TestTheEmergencyDisablesTheSitesOwnServicesBeforeItMasksTheSharedOne(t *testing.T) {
	host := &emergencyHost{units: map[string]*emergencyHostUnit{
		"a-php8.4-fpm": {active: true, enabled: true},
		"celikphp-12":  {active: true, enabled: true},
		"celikphp-14":  {active: true, enabled: true},
	}}
	oldSystemctl, oldCandidates := emergencySystemctl, emergencyUnitCandidates
	t.Cleanup(func() { emergencySystemctl, emergencyUnitCandidates = oldSystemctl, oldCandidates })
	emergencySystemctl = host.systemctl
	emergencyUnitCandidates = func(string, string) ([]string, error) {
		return []string{"a-php8.4-fpm", "celikphp-12", "celikphp-14"}, nil
	}
	if resp := emergencyLockPHP84(t, true, nil); !resp.Applied || resp.Error != "" {
		t.Fatalf("lock %+v (calls %q)", resp, host.calls)
	}
	want := []string{"disable --now celikphp-12.service", "disable --now celikphp-14.service", "mask --now a-php8.4-fpm.service"}
	if !reflect.DeepEqual(host.calls, want) {
		t.Fatalf("lock steps as issued %q, want %q", host.calls, want)
	}
}

// A lock alpha.155 took (a site's own service stopped, still enabled) is
// undone by this release: the service ran before, so it runs again.
func TestAnEarlierReleasesLockOfASitesOwnPHPServiceIsUndone(t *testing.T) {
	host := &emergencyHost{units: map[string]*emergencyHostUnit{
		"php8.4-fpm":  {active: false, enabled: true, masked: true},
		"celikphp-12": {active: false, enabled: true},
	}}
	oldSystemctl, oldCandidates := emergencySystemctl, emergencyUnitCandidates
	t.Cleanup(func() { emergencySystemctl, emergencyUnitCandidates = oldSystemctl, oldCandidates })
	emergencySystemctl = host.systemctl
	emergencyUnitCandidates = func(string, string) ([]string, error) { return []string{"php8.4-fpm", "celikphp-12"}, nil }
	// alpha.155's before-image has no "disabled" field.
	before := map[string]transport.EmergencyUnitState{"php8.4-fpm": {Present: true, Active: true}, "celikphp-12": {Present: true, Active: true}}
	if resp := emergencyLockPHP84(t, false, before); !resp.Applied || resp.Error != "" || !host.units["celikphp-12"].active || !host.units["celikphp-12"].enabled {
		t.Fatalf("unlock %+v; per-site %+v (calls %q)", resp, *host.units["celikphp-12"], host.calls)
	}
}

// The emergency's move of a site whose own service its lock stopped and
// disabled: on the new version that service is enabled and started again
// only as it was before the lock; without that, it stays stopped; when it
// does not answer there, the previous version's files come back and it is
// stopped and disabled again, as the lock left it.
func TestTheEmergencysMoveRunsASitesOwnServiceOnlyAsItRanBefore(t *testing.T) {
	h := perSitePHPChangeHost(t, "inactive")
	move := perSitePHPChangeRequest(transport.SitePoolOperationSwitch)
	move.NewPHPVersion = "8.3"

	// The owner had it stopped and disabled: nothing is started.
	if result, err := applyPerSitePHPPool(move); err != nil || !perSitePHPApplied(result.Outcome) {
		t.Fatalf("move: %+v %v", result, err)
	}
	if want := []string{"daemon-reload"}; !reflect.DeepEqual(h.calls, want) {
		t.Fatalf("a service stopped before the lock: systemctl %q", h.calls)
	}

	// It ran before the lock: enabled and started on 8.3, proven.
	h.calls, h.order = nil, nil
	back := perSitePHPChangeRequest(transport.SitePoolOperationSwitch)
	back.PHPVersion, back.NewPHPVersion = "8.3", "8.4"
	back.OwnServiceEnable, back.OwnServiceStart = true, true
	if result, err := applyPerSitePHPPool(back); err != nil || !perSitePHPApplied(result.Outcome) {
		t.Fatalf("move back: %+v %v", result, err)
	}
	if want := []string{"enable celikphp-12.service", "daemon-reload", "reset-failed celikphp-12.service", "restart celikphp-12.service"}; !reflect.DeepEqual(h.calls, want) {
		t.Fatalf("systemctl %q, want %q", h.calls, want)
	}
	if !containsString(h.order, "prove") || !containsString(h.order, "ping /run/celikphp/12/php.sock "+services.PerSitePHPPingPath) {
		t.Fatalf("not proven: %q", h.order)
	}
	onlyThisSite(t, h.calls)

	// It does not answer on the new version: stopped and disabled again,
	// the previous version's files back, nothing started.
	h.calls, h.pingFails = nil, true
	again := perSitePHPChangeRequest(transport.SitePoolOperationSwitch)
	again.NewPHPVersion = "8.3"
	again.OwnServiceEnable, again.OwnServiceStart = true, true
	result, _ := applyPerSitePHPPool(again)
	if result.Outcome != transport.SiteFileOutcomeFailed || result.Restore != transport.SiteFileRestoreConfirmed {
		t.Fatalf("a move that does not answer: %+v", result)
	}
	if !containsString(h.calls, "disable --now celikphp-12.service") || h.calls[len(h.calls)-1] != "daemon-reload" {
		t.Fatalf("not stopped and disabled again: %q", h.calls)
	}
	unit, _ := os.ReadFile(h.unitFile())
	if !strings.Contains(string(unit), "php-fpm8.4 ") {
		t.Fatalf("the previous version's unit is not back:\n%s", unit)
	}
	onlyThisSite(t, h.calls)
}
