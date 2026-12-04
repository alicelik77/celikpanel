package main

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/transport"
)

// Security emergency, Agent side (alpha.117, D-043). The Panel names a
// component (php-fpm with a version, mariadb or postgresql); the Agent finds
// that component's systemd units itself and locks them through systemd: stop,
// then mask, so they stay stopped after a reboot and without the Panel
// (D-022). An unlock is compare-and-set against the before-image the Panel
// stored first: unmask, and start only a unit that ran before. A site's own
// PHP service of the version (R3a part 5) is stopped and disabled instead of
// masked, and an unlock enables it again only where the lock disabled it.
//
// Güvenlik acil durumu, Agent tarafı: bileşenin birimleri systemd ile
// durdurulur ve maskelenir; geri açma ön görüntüye göre karşılaştır-ve-yaz.

var emergencyPHPVersionRe = regexp.MustCompile(`^[0-9]{1,2}\.[0-9]{1,2}$`)

// emergencySystemctl runs the host's resolved systemctl through the agent's
// tracked launcher, with a deadline (a test seam).
var emergencySystemctl = func(args ...string) ([]byte, error) {
	systemctl, err := serviceMutationSystemctlResolver()
	if err != nil {
		return nil, fmt.Errorf("systemd client failed security validation: %w", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	return serviceMutationCommand(ctx, systemctl, args...).CombinedOutputLimited(16 * 1024)
}

// emergencyUnitCandidates names the component's units (a test seam).
var emergencyUnitCandidates = func(service, version string) ([]string, error) {
	switch service {
	case "php-fpm":
		return emergencyPHPUnits(phpInstances(), version), nil
	case "mariadb":
		return []string{"mariadb", "mysql"}, nil
	case "postgresql":
		return append([]string{"postgresql"}, unitsMatching(`^postgresql@.+$`)...), nil
	}
	return nil, fmt.Errorf("a security emergency stop is not supported for %q", service)
}

// emergencyPHPUnits names PHP `version`'s units: the shared PHP-FPM service
// of the version (from the host's instances), and the sites of that version
// whose PHP runs in a service of their own (R3-0, celikphp-<id>), which stop
// with it.
func emergencyPHPUnits(instances []core.ServiceInstance, version string) []string {
	units := []string{}
	for _, instance := range instances {
		if instance.Version == version && instance.Unit != "" {
			units = append(units, instance.Unit)
		}
	}
	if len(units) == 0 {
		// A version whose package was removed keeps its mask.
		units = append(units, "php"+version+"-fpm")
	}
	return append(units, perSitePHPUnitsOfVersion(version)...)
}

// emergencyLockMu serializes emergency lock calls.
var emergencyLockMu sync.Mutex

// lockEmergencyForSitePHP takes emergencyLockMu for an Agent entry that can
// enable or start a site's own PHP service (R3a sixth fix round, SF-1): the
// switch and Apply of a site's own PHP service, a new site's own PHP service,
// the server's PHP events. It returns the unlock. Taken at those entries only,
// before services.LockManagedConfigs where both are taken, never by a
// function the lock handler or another holder calls (a sync.Mutex is not
// re-entrant). A seam: a test injects a long wait behind it (SF-3).
var lockEmergencyForSitePHP = func() func() {
	emergencyLockMu.Lock()
	return emergencyLockMu.Unlock
}

func validEmergencyTarget(service, version string) error {
	switch service {
	case "php-fpm":
		if !emergencyPHPVersionRe.MatchString(version) {
			return errors.New("a PHP version such as 8.4 is required")
		}
	case "mariadb", "postgresql":
		if version != "" {
			return errors.New("a database engine is stopped as a whole; no version is named")
		}
	default:
		return fmt.Errorf("a security emergency stop is not supported for %q", service)
	}
	return nil
}

type emergencyUnitShow struct {
	id        string
	state     transport.EmergencyUnitState
	fileState string
}

func readEmergencyUnit(unit string) (emergencyUnitShow, error) {
	out, err := emergencySystemctl("show", unit+".service", "--property=Id,LoadState,ActiveState,UnitFileState")
	if err != nil {
		return emergencyUnitShow{}, fmt.Errorf("systemctl show %s: %v: %s", unit, err, strings.TrimSpace(string(out)))
	}
	props := map[string]string{}
	for _, line := range strings.Split(string(out), "\n") {
		if key, value, ok := strings.Cut(line, "="); ok {
			props[strings.TrimSpace(key)] = strings.TrimSpace(value)
		}
	}
	load, active := props["LoadState"], props["ActiveState"]
	if load == "" || active == "" {
		return emergencyUnitShow{}, fmt.Errorf("systemctl returned an incomplete state for %s", unit)
	}
	show := emergencyUnitShow{id: strings.TrimSuffix(props["Id"], ".service")}
	if show.id == "" {
		show.id = unit
	}
	fileState := props["UnitFileState"]
	show.state.Masked = load == "masked" || fileState == "masked" || fileState == "masked-runtime"
	show.state.Present = load == "loaded" || show.state.Masked
	show.fileState = fileState
	switch active {
	case "active", "activating", "reloading":
		show.state.Active = true
	}
	return show, nil
}

// inspectEmergencyUnits reads the component's present units, one per real
// unit (an alias such as mysql -> mariadb is read once), sorted by name.
func inspectEmergencyUnits(service, version string) ([]transport.EmergencyUnitObservation, error) {
	if err := validEmergencyTarget(service, version); err != nil {
		return nil, err
	}
	candidates, err := emergencyUnitCandidates(service, version)
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	units := []transport.EmergencyUnitObservation{}
	for _, candidate := range candidates {
		show, err := readEmergencyUnit(candidate)
		if err != nil {
			return nil, err
		}
		if !show.state.Present || seen[show.id] {
			continue
		}
		seen[show.id] = true
		if perSitePHPUnit(show.id) {
			// R3a part 5: a site's own PHP service is kept from starting at
			// boot by "disabled" (it cannot be masked); every other unit leaves
			// this false, so its states compare exactly as before.
			show.state.Disabled = show.fileState == "disabled"
		}
		units = append(units, transport.EmergencyUnitObservation{Unit: show.id, State: show.state})
	}
	sort.Slice(units, func(i, j int) bool { return units[i].Unit < units[j].Unit })
	return units, nil
}

// EmergencyUnitsInspectV1 reports the component's units. Read-only.
func (a *Agent) EmergencyUnitsInspectV1(req *transport.EmergencyUnitsInspectRequest, resp *transport.EmergencyUnitsInspectResponse) error {
	if resp == nil {
		return nil
	}
	*resp = transport.EmergencyUnitsInspectResponse{Units: []transport.EmergencyUnitObservation{}}
	if req == nil {
		resp.Error = "an inspection request is required"
		return nil
	}
	units, err := inspectEmergencyUnits(req.Service, req.Version)
	if err != nil {
		resp.Error = err.Error()
		return nil
	}
	resp.Units = units
	return nil
}

var emergencyLockedState = transport.EmergencyUnitState{Present: true, Active: false, Masked: true}

// emergencyLockedStateOf is the state a lock leaves a unit in. A site's own
// PHP service is stopped and disabled, not masked (R3a part 5): its unit file
// lives in /etc/systemd/system, where systemctl mask refuses to place its link
// ("File … already exists") and mask --runtime has no effect (lab, 2 Dec
// 2026, item 10). "disabled" holds across daemon-reload and a reboot (the
// same item), needs no file of CelikPanel's in the owner's drop-in folder
// (celikphp-<id>.service.d, which CelikPanel never writes) and leaves the
// service startable by its owner by hand, as every native unit. A drop-in
// with ConditionPathExists= would also hold, but it would be a file in that
// folder and would make every start, CelikPanel's own included, succeed
// silently without running anything.
func emergencyLockedStateOf(unit string) transport.EmergencyUnitState {
	if perSitePHPUnit(unit) {
		return transport.EmergencyUnitState{Present: true, Active: false, Masked: false, Disabled: true}
	}
	return emergencyLockedState
}

// emergencyEarlierSitePHPLock is the state alpha.155's lock (R3-0) left a
// site's own PHP service in: stopped, still enabled. An unlock by this release
// takes it as locked too, so a lock taken before the update is undone.
var emergencyEarlierSitePHPLock = transport.EmergencyUnitState{Present: true, Active: false, Masked: false, Disabled: false}

// emergencyUnlockFrom is the locked state an unlock compares a unit with.
func emergencyUnlockFrom(unit transport.EmergencyUnitObservation) transport.EmergencyUnitState {
	if perSitePHPUnit(unit.Unit) && unit.State == emergencyEarlierSitePHPLock {
		return emergencyEarlierSitePHPLock
	}
	return emergencyLockedStateOf(unit.Unit)
}

// SetEmergencyUnitLockV1 locks or unlocks the component's units. Locking
// always converges (stopping and masking is never wrong in an emergency); an
// unlock changes a unit only while it is still exactly as the lock left it.
func (a *Agent) SetEmergencyUnitLockV1(req *transport.SetEmergencyUnitLockRequest, resp *transport.SetEmergencyUnitLockResponse) error {
	if req == nil || resp == nil {
		return fmt.Errorf("emergency unit lock request and response are required")
	}
	*resp = transport.SetEmergencyUnitLockResponse{Units: []transport.EmergencyUnitObservation{}}
	if err := requireExpectedBuildCommit(req.ExpectedBuildCommit, "locking or unlocking a component in a security emergency"); err != nil {
		resp.Error = err.Error()
		return nil
	}
	if err := validEmergencyTarget(req.Service, req.Version); err != nil {
		resp.Error = err.Error() + "; nothing was changed"
		return nil
	}
	emergencyLockMu.Lock()
	defer emergencyLockMu.Unlock()

	current, err := inspectEmergencyUnits(req.Service, req.Version)
	if err != nil {
		resp.Error = "the units could not be read, so nothing was changed: " + err.Error()
		return nil
	}
	resp.Units = current
	var steps [][]string
	var conflicts []string
	if req.Lock {
		// R3a fix round (L-M4): kept from starting first, stopped in the same
		// step (`mask --now`, `disable --now`: systemd masks or disables,
		// then stops), so a lock cut short never leaves a stopped unit that
		// starts again at boot; only a unit already kept from starting is
		// stopped alone.
		//
		// R3a third fix round (S2): the sites' own PHP services are disabled
		// and stopped BEFORE the version's shared service is masked and
		// stopped. Their units carry PartOf= the shared service, so its stop
		// stops them too: masked first, an Agent cut short between the two
		// steps would leave sites stopped but still enabled, and a reboot would
		// start them on the locked version with no line. The order is issued
		// explicitly, never left to the units' names. The unlock issues the
		// mirror order (alpha.157 eleventh fix round, below): the shared
		// service first, then the sites' own PHP services.
		lockOrder := make([]transport.EmergencyUnitObservation, 0, len(current))
		for _, unit := range current {
			if perSitePHPUnit(unit.Unit) {
				lockOrder = append(lockOrder, unit)
			}
		}
		for _, unit := range current {
			if !perSitePHPUnit(unit.Unit) {
				lockOrder = append(lockOrder, unit)
			}
		}
		for _, unit := range lockOrder {
			locked := emergencyLockedStateOf(unit.Unit)
			needMask, needDisable := !unit.State.Masked && locked.Masked, !unit.State.Disabled && locked.Disabled
			running := unit.State.Active
			if needMask || needDisable || running {
				// R3a sixth fix round (SF-2): the state read under this mutex
				// before the lock changes the unit, for the Panel's
				// before-image (a unit a switch moved onto the version after
				// the Panel read the units is not in it).
				if resp.ChangedFrom == nil {
					resp.ChangedFrom = map[string]transport.EmergencyUnitState{}
				}
				resp.ChangedFrom[unit.Unit] = unit.State
			}
			if needMask {
				step := []string{"mask"}
				if running && !needDisable {
					step, running = append(step, "--now"), false
				}
				steps = append(steps, append(step, unit.Unit+".service"))
			}
			if needDisable {
				step := []string{"disable"}
				if running {
					step, running = append(step, "--now"), false
				}
				steps = append(steps, append(step, unit.Unit+".service"))
			}
			if running {
				steps = append(steps, []string{"stop", unit.Unit + ".service"})
			}
		}
	} else {
		// alpha.157 eleventh fix round (the lab's third run, 4 Dec 2026): the
		// mirror of the lock's order, issued explicitly, never left to the
		// units' names: the steps of the version's shared service (unmask,
		// start) first, then those of the sites' own PHP services (enable, and
		// start only where it ran before the lock). A site's service is
		// WantedBy= the shared service, so the shared service's start starts
		// every site's service ENABLED at that moment: with the sites' enables
		// first, it also started one that was enabled but not running before
		// the lock (stopped by hand, or failed), and the read-back below found
		// it running where the before-image says it did not. Issued in this
		// order none is enabled yet when the shared service starts, so such a
		// service is enabled again and left stopped, as before the lock.
		unlockOrder := make([]transport.EmergencyUnitObservation, 0, len(current))
		for _, unit := range current {
			if !perSitePHPUnit(unit.Unit) {
				unlockOrder = append(unlockOrder, unit)
			}
		}
		for _, unit := range current {
			if perSitePHPUnit(unit.Unit) {
				unlockOrder = append(unlockOrder, unit)
			}
		}
		for _, unit := range unlockOrder {
			before, known := req.Before[unit.Unit]
			if !known {
				// Not part of the lock (it appeared later): left alone.
				continue
			}
			target := before
			target.Present = true
			switch suspensionDecide(unit.State, target, emergencyUnlockFrom(unit)) {
			case suspensionConflict:
				conflicts = append(conflicts, fmt.Sprintf("%s (running %v, masked %v)", unit.Unit, unit.State.Active, unit.State.Masked))
			case suspensionChange:
				if unit.State.Masked && !target.Masked {
					steps = append(steps, []string{"unmask", unit.Unit + ".service"})
				}
				// Enabled again only when the lock disabled it (before, it
				// was not disabled): one its owner had disabled stays so.
				if unit.State.Disabled && !target.Disabled {
					steps = append(steps, []string{"enable", unit.Unit + ".service"})
				}
				if target.Active {
					steps = append(steps, []string{"start", unit.Unit + ".service"})
				}
			}
		}
	}
	// R3a fifth fix round (SF-a): `disable` removes every link to a site's own
	// PHP service, also the links its server's owner made by hand (systemctl
	// add-wants …); `enable` puts back only the unit's own. So the owner's
	// links are recorded before each disable of such a unit and put back
	// after each enable, then one daemon-reload; one that cannot be recorded
	// or put back is named in the answer with the command the owner runs.
	var ownerNotes []string
	ownerLinksMade := false
	for _, step := range steps {
		unit := step[len(step)-1]
		siteID, ownPHP := services.PerSitePHPUnitSiteID(unit)
		if ownPHP && step[0] == "disable" {
			ownerNotes = append(ownerNotes, perSitePHPRememberOwnerLinks(siteID, req.Version))
		}
		if out, err := emergencySystemctl(step...); err != nil {
			resp.Error = fmt.Sprintf("systemctl %s failed: %v: %s", strings.Join(step, " "), err, strings.TrimSpace(string(out)))
			resp.OwnerLinks = joinNotes(ownerNotes...)
			if after, readErr := inspectEmergencyUnits(req.Service, req.Version); readErr == nil {
				resp.Units = after
			}
			return nil
		}
		resp.Changed = true
		if ownPHP && step[0] == "enable" {
			made, note := perSitePHPPutBackOwnerLinks(siteID)
			ownerLinksMade = ownerLinksMade || made
			ownerNotes = append(ownerNotes, note)
		}
	}
	if ownerLinksMade {
		// The links put back are read by systemd at this one reload.
		if out, err := emergencySystemctl("daemon-reload"); err != nil {
			ownerNotes = append(ownerNotes, fmt.Sprintf("systemctl daemon-reload after the server owner's links were put back failed (%v: %s); they take effect at the next daemon-reload", err, strings.TrimSpace(string(out))))
		}
	}
	resp.OwnerLinks = joinNotes(ownerNotes...)
	after, err := inspectEmergencyUnits(req.Service, req.Version)
	if err != nil {
		resp.Error = "the change finished but the units could not be read back, so the result is unknown: " + err.Error()
		return nil
	}
	resp.Units = after
	for _, unit := range after {
		// A site's own PHP service is locked once it is stopped and disabled
		// (R3a part 5).
		wanted := !unit.State.Active && (unit.State.Masked || (perSitePHPUnit(unit.Unit) && unit.State.Disabled))
		if !req.Lock {
			before, known := req.Before[unit.Unit]
			if !known || containsPrefix(conflicts, unit.Unit+" ") {
				continue
			}
			wanted = unit.State.Active == before.Active && unit.State.Masked == before.Masked && unit.State.Disabled == before.Disabled
		}
		if !wanted {
			resp.Error = fmt.Sprintf("%s does not read as wanted after the change (running %v, masked %v)", unit.Unit, unit.State.Active, unit.State.Masked)
			return nil
		}
	}
	if len(conflicts) > 0 {
		resp.Conflict = true
		resp.Error = "changed on the server while locked, so left as it is: " + strings.Join(conflicts, ", ")
		return nil
	}
	resp.Applied = true
	return nil
}

func containsPrefix(list []string, prefix string) bool {
	for _, item := range list {
		if strings.HasPrefix(item, prefix) {
			return true
		}
	}
	return false
}
