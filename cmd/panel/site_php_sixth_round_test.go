package main

import (
	"net/http"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// R3a sixth fix round (3 Dec 2026), the Panel's half.

// lockWithASwitchBetween is the switch-between sequence: the security
// emergency's lock of PHP 8.5 reads the version's units (only the shared
// service), then, before the lock is applied, a switch moves site 12's own
// PHP service onto PHP 8.5, running and enabled; the lock stops it and
// answers what it changed. It returns the emergency's id.
func lockWithASwitchBetween(t *testing.T, f emergencyFixture) string {
	t.Helper()
	f.native.onLock = func(units map[string]transport.EmergencyUnitState) {
		units["celikphp-12"] = transport.EmergencyUnitState{Present: true, Active: true}
	}
	id := f.declare(t, "php", "8.5", "").Emergency.ID
	f.step(t, id, "stop", confirmBody("PHP 8.5", ""), http.StatusAccepted, "")
	f.run(t)
	if u := f.native.units["celikphp-12"]; u.Active || !u.Masked {
		t.Fatalf("the lock left the switched site's own PHP service %+v", u)
	}
	return id
}

func unlockEmergency(t *testing.T, f emergencyFixture, id string) emergencyEffectView {
	t.Helper()
	f.step(t, id, "reenable", `{"reason":"patched","password":"`+emergencyTestPassword+`"}`, http.StatusAccepted, "")
	f.run(t)
	for _, effect := range f.detail(t, id).Operation.Effects {
		if effect.Kind == emergencyEffectUnits {
			return effect
		}
	}
	t.Fatal("the unlock has no units effect")
	return emergencyEffectView{}
}

// SF-2: a site's own PHP service that a switch moved onto the version
// between the Panel's reading of the units and the lock joins the lock's
// record as the Agent read it under the lock's mutex; the unlock then starts
// it and keeps it from staying disabled, and its line names it as started.
// Without the merge the record lacked the service, the unlock left it
// stopped and disabled, and the line said "started as before" for it.
func TestAServiceASwitchMovedOntoTheLockedVersionIsPutBack(t *testing.T) {
	f := newEmergencyFixture(t)
	id := lockWithASwitchBetween(t, f)
	effect := unlockEmergency(t, f, id)
	if effect.State != effectDone {
		t.Fatalf("unlock effect %+v", effect)
	}
	if u := f.native.units["celikphp-12"]; !u.Active || u.Masked || u.Disabled {
		t.Fatalf("after the unlock the site's own PHP service is %+v, not running and enabled", u)
	}
	if !strings.Contains(effect.Detail, "unlocked and started as before: ") || !strings.Contains(effect.Detail, "celikphp-12") ||
		strings.Contains(effect.Detail, emergencySitePHPLeftStopped) || effect.Note != "" {
		t.Fatalf("unlock line %q, note %q", effect.Detail, effect.Note)
	}
}

// SF-2: when the lock's record does not hold a site's own PHP service of the
// version (here its stored entry is taken out, as with an answer lost between
// the Agent and the Panel), the unlock leaves it alone, and its line names it
// apart as left stopped with what starts it, never as started; the screens'
// note follows. Without the change the line read "unlocked and started as
// before: celikphp-12, php8.5-fpm" for a service it never started.
func TestAnUnlockNamesWhatItLeftStopped(t *testing.T) {
	f := newEmergencyFixture(t)
	id := lockWithASwitchBetween(t, f)
	f.exec(t, `UPDATE security_emergency_before_images SET before = json_remove(before, '$."celikphp-12"') WHERE emergency_id = ? AND kind = ?`, id, emergencyEffectUnits)
	effect := unlockEmergency(t, f, id)
	if effect.State != effectDone {
		t.Fatalf("unlock effect %+v", effect)
	}
	if u := f.native.units["celikphp-12"]; u.Active || !u.Masked {
		t.Fatalf("the unlock changed a service its record lacks: %+v", u)
	}
	started := effect.Detail
	if i := strings.Index(started, "; "); i >= 0 {
		started = started[:i]
	}
	if strings.Contains(started, "celikphp-12") || !strings.Contains(started, "php8.5-fpm") ||
		!strings.Contains(effect.Detail, emergencySitePHPLeftStopped+"celikphp-12") || effect.Note != "site_php_left_stopped" {
		t.Fatalf("unlock line %q, note %q", effect.Detail, effect.Note)
	}
}

// SF-2: the merge only completes the record: a unit already in it keeps the
// state stored before the lock, and a second answer adds nothing twice.
func TestTheMergeKeepsWhatTheRecordHeld(t *testing.T) {
	f := newEmergencyFixture(t)
	id := lockWithASwitchBetween(t, f)
	target := emergencyComponents["php"].ServiceID + unitsSuffix("8.5")
	if err := f.panel.mergeEmergencyUnitsBefore(t.Context(), id, target, map[string]transport.EmergencyUnitState{
		"php8.5-fpm": {Present: true, Masked: true}, "celikphp-12": {Present: true},
	}); err != nil {
		t.Fatal(err)
	}
	before := map[string]transport.EmergencyUnitState{}
	if found, err := f.panel.emergencyBeforeImage(t.Context(), id, emergencyEffectUnits, target, nil, &before); err != nil || !found {
		t.Fatal(err)
	}
	if before["php8.5-fpm"] != (transport.EmergencyUnitState{Present: true, Active: true}) || before["celikphp-12"] != (transport.EmergencyUnitState{Present: true, Active: true}) || len(before) != 2 {
		t.Fatalf("the record after a second merge: %+v", before)
	}
}
