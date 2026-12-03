package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/sitesandbox"
	"github.com/alicelik/celikpanel/internal/transport"
)

// R3a sixth fix round (3 Dec 2026): where the security emergency's lock meets
// a press on a site's own PHP service. Seams only: nothing starts, enables or
// loads a real unit; no test sleeps.

// versionLockHost is the emergency's fake host for PHP `version`: its shared
// service, and site 12's own one when withSite (running and enabled), read
// and changed through emergencySystemctl; the candidates are found as the lock
// finds them (the shared service and the per-site units whose unit file names
// the version's program), and the switch's read of a version's lock is the
// one built.
func versionLockHost(t *testing.T, version string, withSite bool) *emergencyHost {
	t.Helper()
	oldSystemctl, oldCandidates, oldLocked := emergencySystemctl, emergencyUnitCandidates, perSitePHPVersionLocked
	t.Cleanup(func() {
		emergencySystemctl, emergencyUnitCandidates, perSitePHPVersionLocked = oldSystemctl, oldCandidates, oldLocked
	})
	host := &emergencyHost{units: map[string]*emergencyHostUnit{
		"php" + version + "-fpm": {active: true, enabled: true},
	}}
	if withSite {
		host.units["celikphp-12"] = &emergencyHostUnit{active: true, enabled: true}
	}
	emergencySystemctl = func(args ...string) ([]byte, error) {
		if args[0] == "daemon-reload" {
			return nil, nil
		}
		return host.systemctl(args...)
	}
	emergencyUnitCandidates = func(_, v string) ([]string, error) {
		return append([]string{"php" + v + "-fpm"}, perSitePHPUnitsOfVersion(v)...), nil
	}
	perSitePHPVersionLocked = realPerSitePHPVersionLocked
	return host
}

// SF-1: Apply beside the site's own PHP version, pressed after the security
// emergency's lock took that version, is refused under the lock's mutex
// before anything is written: no systemctl call, the site's files as they
// were, the service stopped and disabled as the lock left it, and the reason
// the switch already answers (the Panel words it). Without the change the
// same-version branch wrote the service again, enabled and started it on the
// locked version.
func TestApplyBesideALockedVersionIsRefused(t *testing.T) {
	h := perSitePHPEnabledHost(t, "inactive")
	host := versionLockHost(t, "8.4", true)
	if resp := emergencyLockPHP84(t, true, nil); !resp.Applied || resp.Error != "" || !host.units["php8.4-fpm"].masked {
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
	result, err := perSitePHPApplyAgain(h)
	// Minor 2: the words say what the Agent read, not who did it.
	if err != nil || result.Outcome != transport.SiteFileOutcomeRefused || result.Reason != transport.SiteFileReasonPerSitePHPVersionLocked ||
		!strings.HasPrefix(result.Detail, "PHP 8.4's shared service is masked on this server (the security emergency's lock, or the server owner's own choice)") {
		t.Fatalf("Apply beside the locked version: %+v, %v", result, err)
	}
	if len(h.calls) != 0 {
		t.Fatalf("the refused Apply called systemctl %q", h.calls)
	}
	unitAfter, _ := os.ReadFile(h.unitFile())
	configAfter, _ := os.ReadFile(h.configFile())
	if string(unitAfter) != string(unitBefore) || string(configAfter) != string(configBefore) {
		t.Fatal("the refused Apply changed the site's files")
	}
	if site := host.units["celikphp-12"]; site.active || site.enabled {
		t.Fatalf("the site's own PHP service is not as the lock left it: running %v, enabled %v", site.active, site.enabled)
	}
}

// SF-1: a new site at a version the security emergency's lock took is refused
// at its own PHP service under the lock's mutex: nothing is prepared or
// written, no systemctl call, and the creation's answer carries the reason
// (its rollback then removes what the creation made before). Without the
// change the creation wrote, enabled and started the service on the locked
// version.
func TestANewSiteAtALockedVersionIsRefused(t *testing.T) {
	h := fakePerSitePHPHost(t)
	versionLockHost(t, "8.4", false)
	if resp := emergencyLockPHP84(t, true, nil); !resp.Applied || resp.Error != "" {
		t.Fatalf("lock %+v", resp)
	}
	err := (&Agent{}).resolvedSiteLifecycleOps().writePerSitePHP(perSitePHPFixtureRequest())
	var failed *perSitePHPError
	if !errors.As(err, &failed) || failed.Code != transport.SiteFileReasonPerSitePHPVersionLocked || !failed.Undone || !strings.Contains(failed.Detail, "masked") {
		t.Fatalf("the new site's PHP service at the locked version: %v", err)
	}
	if len(h.calls) != 0 || len(h.order) != 0 {
		t.Fatalf("the refused creation acted: calls %q, steps %q", h.calls, h.order)
	}
	for _, path := range []string{h.unitFile(), h.configFile()} {
		if _, err := os.Lstat(path); !os.IsNotExist(err) {
			t.Fatalf("the refused creation wrote %s", path)
		}
	}
}

// SF-1: an Apply beside the site's own PHP version that began first holds the
// lock's mutex for its whole duration; a lock of that version taken meanwhile
// waits, then finds the service as Apply left it and stops and disables it.
// Without the change Apply ran without the mutex and the lock could stop the
// service between Apply's checks and its enable and start. Apply is held
// inside its preparation by a channel; no sleep orders the two.
func TestAnApplyThatBeganFirstHoldsTheLocksMutex(t *testing.T) {
	h := perSitePHPEnabledHost(t, "active")
	host := versionLockHost(t, "8.4", true)
	entered, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	prepare := perSitePHPPrepareSandbox
	perSitePHPPrepareSandbox = func(caps sitesandbox.Caps) error {
		once.Do(func() {
			close(entered)
			<-release
		})
		return prepare(caps)
	}
	type applied struct {
		result transport.SiteFileResult
		err    error
	}
	applyDone := make(chan applied, 1)
	go func() {
		result, err := perSitePHPApplyAgain(h)
		applyDone <- applied{result, err}
	}()
	<-entered
	if emergencyLockMu.TryLock() {
		emergencyLockMu.Unlock()
		close(release)
		<-applyDone
		t.Fatal("Apply runs without holding the security emergency lock's mutex")
	}
	lockDone := make(chan transport.SetEmergencyUnitLockResponse, 1)
	go func() {
		var resp transport.SetEmergencyUnitLockResponse
		_ = (&Agent{}).SetEmergencyUnitLockV1(&transport.SetEmergencyUnitLockRequest{
			ExpectedBuildCommit: strings.TrimSpace(buildCommit), Service: "php-fpm", Version: "8.4", Lock: true,
		}, &resp)
		lockDone <- resp
	}()
	close(release)
	done := <-applyDone
	if done.err != nil || !perSitePHPApplied(done.result.Outcome) {
		t.Fatalf("Apply: %+v, %v", done.result, done.err)
	}
	resp := <-lockDone
	if !resp.Applied || resp.Error != "" {
		t.Fatalf("lock %+v", resp)
	}
	if site := host.units["celikphp-12"]; site.active || site.enabled {
		t.Fatalf("the lock that waited left the site's own PHP service running %v, enabled %v", site.active, site.enabled)
	}
}

// SF-2: the lock's answer carries, for every unit it changed, the state it
// read under its mutex before changing it, also a site's own PHP service the
// Panel's record lacks; a unit the lock found already locked is not in it.
// Without the change the answer named the units only as they are after the
// lock, and the Panel could not record how a service moved onto the version
// after its reading had been.
func TestTheLocksAnswerCarriesWhatItChanged(t *testing.T) {
	perSitePHPEnabledHost(t, "active")
	host := versionLockHost(t, "8.4", true)
	host.units["php8.4-fpm"].masked, host.units["php8.4-fpm"].active = true, false
	resp := emergencyLockPHP84(t, true, map[string]transport.EmergencyUnitState{"php8.4-fpm": {Present: true, Masked: true}})
	if !resp.Applied || resp.Error != "" {
		t.Fatalf("lock %+v", resp)
	}
	if got := resp.ChangedFrom["celikphp-12"]; got != (transport.EmergencyUnitState{Present: true, Active: true}) {
		t.Fatalf("the site's own PHP service as read before the lock: %+v (answer %+v)", got, resp.ChangedFrom)
	}
	if _, listed := resp.ChangedFrom["php8.4-fpm"]; listed || len(resp.ChangedFrom) != 1 {
		t.Fatalf("the answer lists a unit the lock did not change: %+v", resp.ChangedFrom)
	}
	again := emergencyLockPHP84(t, true, nil)
	if len(again.ChangedFrom) != 0 {
		t.Fatalf("a lock that changed nothing answers %+v", again.ChangedFrom)
	}
}

// Minor 3 (the reviewer's case): an owner's `systemctl add-wants
// srv-my\x2ddata.mount celikphp-12.service` (a mount unit's name escapes the
// dash of /srv/my-data) is recorded before the lock's disable and put back
// after the unlock's enable; the command the owner would run quotes the
// target, so the shell keeps the escape. A folder whose name the pattern still
// does not admit but which holds a link to the unit is named in the lock's
// answer (quoted as read). Without the change the escaped folder was neither
// recorded nor named, the link was lost at the lock, and the command, had it
// been shown, would have lost its backslash in the shell.
func TestAnOwnersLinkToAnEscapedMountUnitComesBack(t *testing.T) {
	host, links, _ := ownerLinksHost(t)
	dir := links.dir
	own := filepath.Join(dir, "celikphp-12.service")
	escaped := placeLink(t, dir, `srv-my\x2ddata.mount.wants`, "celikphp-12.service", own)
	odd := placeLink(t, dir, "my data.target.wants", "celikphp-12.service", own)
	before := host.inspect(t)
	resp := emergencyLockPHP84(t, true, nil)
	if !resp.Applied || resp.Error != "" || !strings.Contains(resp.OwnerLinks, `"my data.target.wants"`) || strings.Contains(resp.OwnerLinks, `x2ddata`) {
		t.Fatalf("lock %+v", resp)
	}
	if !linkGone(escaped) || !linkGone(odd) {
		t.Fatal("the fake disable left a link to the unit")
	}
	resp = emergencyLockPHP84(t, false, before)
	if !resp.Applied || resp.Error != "" || resp.OwnerLinks != "" {
		t.Fatalf("unlock %+v", resp)
	}
	if !linkTo(escaped, own) {
		t.Fatal("the owner's link to the escaped mount unit is not back")
	}
	if !linkGone(odd) {
		t.Fatal("a link in a folder the pattern does not admit was made")
	}
	if got, want := perSitePHPOwnerLinkCommand(12, `srv-my\x2ddata.mount.wants`), `sudo systemctl add-wants 'srv-my\x2ddata.mount' celikphp-12.service`; got != want {
		t.Fatalf("the owner's command %q, want %q", got, want)
	}
}

// SF-3: a switch's deadline starts once it holds the lock's mutex. The wait
// behind the mutex is injected: the clock reads an hour earlier until the
// mutex is taken. The switch then restarts on the new version, proves it and
// answers success. Without the change the deadline was taken before the wait,
// had passed when the proof ran, and the proof and the put-back's proof both
// failed: two restarts and "rollback incomplete" for a site that runs.
func TestASwitchThatWaitedBehindTheLockStillProves(t *testing.T) {
	perSitePHPChangeHost(t, "active")
	oldNow, oldLock, oldProve := perSitePHPNow, lockEmergencyForSitePHP, perSitePHPProve
	t.Cleanup(func() { perSitePHPNow, lockEmergencyForSitePHP, perSitePHPProve = oldNow, oldLock, oldProve })
	clock := time.Now().Add(-time.Hour)
	perSitePHPNow = func() time.Time { return clock }
	lockEmergencyForSitePHP = func() func() {
		emergencyLockMu.Lock()
		clock = time.Now() // the hour behind the mutex has passed
		return emergencyLockMu.Unlock
	}
	prove := perSitePHPProve
	perSitePHPProve = func(ctx context.Context, profile sitesandbox.Profile, caps sitesandbox.Caps) sitesandbox.ProofResult {
		if err := ctx.Err(); err != nil {
			return sitesandbox.ProofResult{Code: sitesandbox.ProofUnreadable, Detail: err.Error()}
		}
		return prove(ctx, profile, caps)
	}
	move := perSitePHPChangeRequest(transport.SitePoolOperationSwitch)
	move.NewPHPVersion = "8.3"
	result, err := applyPerSitePHPPool(move)
	if err != nil || !perSitePHPApplied(result.Outcome) {
		t.Fatalf("the switch that waited behind the lock: %+v, %v", result, err)
	}
}
