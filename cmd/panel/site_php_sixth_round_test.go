package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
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

// R3a twelfth fix round: a site's own PHP service of the lock's record that
// did not run before the lock (enabled, stopped) is put back stopped, and the
// unlock's line names it apart as stopped as before, never as started; the
// shared service and the site's service that ran stand as started. Without
// the change the line named all three after "unlocked and started as
// before: " (the lab's fourth attempt read the same for two services the
// unlock rightly left stopped).
func TestAnUnlockNamesAsStartedOnlyWhatRanBeforeTheLock(t *testing.T) {
	f := newEmergencyFixture(t)
	ran, stopped := transport.EmergencyUnitState{Present: true, Active: true}, transport.EmergencyUnitState{Present: true}
	f.native.units["celikphp-9940"] = ran
	f.native.units["celikphp-9941"] = stopped
	id := f.declare(t, "php", "8.5", "").Emergency.ID
	f.step(t, id, "stop", confirmBody("PHP 8.5", ""), http.StatusAccepted, "")
	f.run(t)
	for unit, u := range f.native.units {
		if u.Active || !u.Masked {
			t.Fatalf("the lock left %s %+v", unit, u)
		}
	}
	effect := unlockEmergency(t, f, id)
	if effect.State != effectDone {
		t.Fatalf("unlock effect %+v", effect)
	}
	for unit, want := range map[string]transport.EmergencyUnitState{"php8.5-fpm": ran, "celikphp-9940": ran, "celikphp-9941": stopped} {
		if got := f.native.units[unit]; got != want {
			t.Fatalf("after the unlock %s is %+v, not %+v as before the lock", unit, got, want)
		}
	}
	const startedMarker = "unlocked and started as before: "
	if !strings.HasPrefix(effect.Detail, startedMarker) {
		t.Fatalf("unlock line %q", effect.Detail)
	}
	started, rest, _ := strings.Cut(strings.TrimPrefix(effect.Detail, startedMarker), "; ")
	if !strings.Contains(started, "php8.5-fpm") || !strings.Contains(started, "celikphp-9940") || strings.Contains(started, "celikphp-9941") ||
		rest != emergencyUnlockStoppedAsBefore+"celikphp-9941" || effect.Note != "" {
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

// Minor 2: the Agent refuses a switch to a version whose shared service is
// masked on the server, and this Panel holds no lock of it (the server's
// owner masked it himself). The press is the ordinary refusal of the site's
// own PHP service (409 SITE_PHP_OWN_SERVICE, reason version_off), with the
// Agent's line for an administrator; the emergency's move says the Agent's
// words, never "withdrawn for security"; the record keeps its version.
// Without the change both said the version was withdrawn for security on
// this server, which no emergency had done.
func TestAVersionItsOwnerMaskedIsNotWithdrawnForSecurity(t *testing.T) {
	panel, domainID, siteID, agent := perSitePHPFixture(t)
	version, _ := perSiteRecord(t, panel, siteID)
	other := "8.4"
	if version == other {
		other = "8.2"
	}
	detail := "PHP " + other + "'s shared service is masked on this server (the security emergency's lock, or the server owner's own choice), so the site's PHP stays on PHP " + version + "; nothing was changed"
	agent.ownAnswer = func(f *transport.SiteFileResult) {
		f.State, f.Outcome, f.Reason = transport.SiteFileStateUnknown, transport.SiteFileOutcomeRefused, transport.SiteFileReasonPerSitePHPVersionLocked
		f.Detail = detail
	}
	// A resolved emergency of that version holds no lock.
	if _, err := panel.db.GetDB().Exec(`INSERT INTO security_emergencies (id, component, version, reason, stage) VALUES ('emergency-php-lock-000061', 'php', ?, 'CVE-2026-0001', 'resolved')`, other); err != nil {
		t.Fatal(err)
	}
	recorder := httptest.NewRecorder()
	panel.handleDomainPHPSettings(recorder, perSiteRequestAs(http.MethodPost, fmt.Sprintf("/api/v1/domains/%d/php", domainID), `{"php_version":"`+other+`"}`, roleAdmin))
	var body apiErrorBody
	_ = json.Unmarshal(recorder.Body.Bytes(), &body)
	if recorder.Code != http.StatusConflict || body.Code != errCodeSitePHPOwnService || body.Reason != "version_off" ||
		strings.Contains(body.Error, "withdrawn") || len(body.Details) != 1 || body.Details[0] != detail {
		t.Fatalf("the refused switch: %d %s", recorder.Code, recorder.Body.String())
	}
	for _, never := range []string{"/", "celikphp", "systemctl", "masked", "emergency"} {
		if strings.Contains(sitePHPOwnServiceVersionOffMessage, never) {
			t.Fatalf("everyone's words name %q: %q", never, sitePHPOwnServiceVersionOffMessage)
		}
	}
	if got, _ := perSiteRecord(t, panel, siteID); got != version {
		t.Fatalf("the record took %q", got)
	}
	err := panel.moveSitePHPVersion(context.Background(), domainID, version, other, false, transport.EmergencyUnitState{Present: true, Active: true})
	var step *suspensionStepError
	if !errors.As(err, &step) || step.kind != "prerequisite" || strings.Contains(err.Error(), "withdrawn for security") ||
		!strings.Contains(err.Error(), "the site was not moved: "+detail) {
		t.Fatalf("the emergency's move: %v", err)
	}
}

// Minor 2: what counts as this Panel's lock of a version: an emergency at
// stage stopped or removed, or one whose latest operation is a stop (running
// or failed part way); not one only declared, nor one re-enabled and kept
// withdrawn, nor one resolved, nor another version's.
func TestWhatCountsAsThePanelsLockOfAVersion(t *testing.T) {
	f := newEmergencyFixture(t)
	held := func(version string) bool {
		t.Helper()
		got, err := f.panel.phpVersionLockHeld(t.Context(), version)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	id := f.declare(t, "php", "8.5", "").Emergency.ID
	if held("8.5") {
		t.Fatal("a declared emergency holds no lock")
	}
	f.step(t, id, "stop", confirmBody("PHP 8.5", ""), http.StatusAccepted, "")
	if !held("8.5") || held("8.4") {
		t.Fatal("a stop under way holds the lock of its version only")
	}
	f.run(t)
	if !held("8.5") {
		t.Fatal("a stopped emergency holds the lock")
	}
	f.step(t, id, "reenable", `{"reason":"patched","password":"`+emergencyTestPassword+`","keep_withdrawn":true}`, http.StatusAccepted, "")
	f.run(t)
	if v := f.detail(t, id); v.Emergency.Stage != emergencyStageWithdrawn || held("8.5") {
		t.Fatalf("re-enabled and kept withdrawn: stage %q, held %v", v.Emergency.Stage, held("8.5"))
	}
}
