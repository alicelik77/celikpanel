package main

import (
	"context"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/alicelik/celikpanel/internal/hostplatform"
)

// ClamAV's definition one-shot beside the updater daemon (beta bag,
// 16 December 2026; seen read-only on the owner's Debian 13 server; boot
// correction 17 December 2026, seen on the beta's real-machine check after a
// reboot).
//
// The distributions' clamav-freshclam package can refresh the virus
// definitions two ways: the daemon clamav-freshclam.service, and a one-shot
// clamav-freshclam-once.service started daily by clamav-freshclam-once.timer
// (Debian 12 and 13, Ubuntu 22.04, 24.04 and 26.04 with their updates, and
// Arch ship both; the 22.04 and 24.04 release pockets ship the daemon alone).
// Debian's clamav-freshclam 1.4.6+dfsg-1~deb13u1 enables the timer and the
// one-shot service itself (WantedBy=multi-user.target, so it also runs at
// every boot); Debian's next upload stops that for new installs only
// (#1134489) and tells administrators of 1.4.6 to disable both themselves.
// CelikPanel's ClamAV install runs the daemon (HelperUnits). The two lock
// /var/log/clamav/freshclam.log, so whichever starts second exits non-zero:
// the daily one-shot failed every day, and at boot the one-shot started
// beside the daemon and the daemon (Restart=no) died, so the definitions
// stopped being refreshed and the server stayed "degraded".
//
// The rule, at the ClamAV install (after the daemon was enabled) and at the
// Agent's start (so a server that already has the failed unit is corrected
// by an ordinary panel update):
//
//   - only while CelikPanel's ClamAV is there (the catalogue's clamav-daemon
//     unit is loaded, as the inventory and the removal read it) and the
//     updater daemon is enabled: an owner who turned the daemon off for the
//     one-shot keeps the timer and the one-shot as he set them (D-022);
//   - the timer, when enabled, is disabled and stopped; the one-shot service,
//     when enabled, is disabled (its boot link only: a run in progress is not
//     stopped); a failed state of the one-shot is reset;
//   - when the enabled daemon is failed (the boot collision's result), it is
//     started again once: first the one-shot must have ended (a bounded wait,
//     it holds the same log), then its failed state is reset and it is
//     started, and its state is read once more; a daemon the owner stopped
//     (inactive) is left alone, nothing is retried in a loop;
//   - nothing is masked, no unit file is touched, and one systemctl command
//     named in the journal line brings the one-shot back;
//   - at the Agent's start the check never holds the start (its own
//     goroutine); while systemd still reports the boot as starting it waits,
//     bounded, and then runs once (one line says it waits, one what it did);
//   - one journal line says what was done and why; a unit that does not
//     exist is no error and no line; a systemctl failure is a line and never
//     fails the install or the Agent's start;
//   - never from a status read or a page's polling (D-024).
//
// ClamAV'ın tek seferlik tanım güncellemesi, güncelleyici daemon'un yanında
// çalışamaz (ikisi aynı günlük dosyasını kilitler): her gün zamanlayıcıyla
// başarısız oluyordu, açılışta da daemon'u düşürüyordu. CelikPanel'in ClamAV'ı
// daemon ile çalıştığı sürece paketin zamanlayıcısı ve tek seferlik birimin
// açılış bağlantısı kapatılır, başarısız durumu temizlenir; açılışta düşen
// daemon, tek seferlik birim bittikten sonra bir kez yeniden başlatılır.
// Birim dosyalarına dokunulmaz, hiçbir şey maskelenmez. Sahip daemon'u
// kapattıysa ya da durdurduysa dokunulmaz. Ajanın başlangıcında systemd hâlâ
// açılıyorsa denetim sınırlı süre bekler ve bir kez çalışır; başlangıcı
// bekletmez. Durum okuma hiçbir şey değiştirmez.

const (
	clamAVDaemonService        = "clamav-daemon.service"
	clamAVFreshclamDaemon      = "clamav-freshclam.service"
	clamAVFreshclamOnceTimer   = "clamav-freshclam-once.timer"
	clamAVFreshclamOnceService = "clamav-freshclam-once.service"
)

var (
	// clamAVDefinitionTimerBound bounds the reads and changes, so a systemd
	// that does not answer never holds the install for long; the one-shot
	// wait and the read after the daemon's start are added to it.
	clamAVDefinitionTimerBound = 30 * time.Second
	// clamAVDefinitionOnceWait bounds the wait for a running one-shot before
	// the failed daemon is started again (both lock the same log).
	clamAVDefinitionOnceWait     = 5 * time.Minute
	clamAVDefinitionOnceInterval = 3 * time.Second
	// clamAVDefinitionStartSettle is how long after the daemon's start its
	// state is read once (a daemon that cannot lock the log exits at once).
	clamAVDefinitionStartSettle = 3 * time.Second
	// clamAVDefinitionBootWindow bounds the Agent's start's wait for a boot
	// systemd still reports as starting; the probe repeats at the interval.
	clamAVDefinitionBootWindow   = 15 * time.Minute
	clamAVDefinitionBootInterval = 5 * time.Second
	clamAVDefinitionSleep        = time.Sleep
	// clamAVDefinitionResolve finds the verified systemctl (it refuses while
	// systemd reports the boot as starting).
	clamAVDefinitionResolve = func() (string, error) { return serviceMutationSystemctlResolver() }
	// clamAVDefinitionRead is the one read-only systemctl call (stdout only).
	clamAVDefinitionRead = func(ctx context.Context, systemctl string, args ...string) ([]byte, error) {
		return serviceMutationCommand(ctx, systemctl, args...).Output()
	}
	// clamAVDefinitionChange runs a changing systemctl call.
	clamAVDefinitionChange = func(ctx context.Context, systemctl string, args ...string) ([]byte, error) {
		return runServiceMutationCombinedOutput(ctx, systemctl, args...)
	}
	clamAVDefinitionLog = log.Printf
	// clamAVDefinitionMu keeps the install's run and the Agent's start's run
	// (its own goroutine) from overlapping.
	clamAVDefinitionMu sync.Mutex
)

// clamAVDefinitionUnit is what systemd says of one unit.
type clamAVDefinitionUnit struct {
	load, file, active, result string
}

// readClamAVDefinitionUnits reads the named units in one `systemctl show`.
// A unit that does not exist answers LoadState=not-found, not an error.
func readClamAVDefinitionUnits(ctx context.Context, systemctl string, names ...string) (map[string]clamAVDefinitionUnit, error) {
	args := append([]string{"show"}, names...)
	args = append(args, "-p", "Id", "-p", "LoadState", "-p", "UnitFileState", "-p", "ActiveState", "-p", "Result")
	out, err := clamAVDefinitionRead(ctx, systemctl, args...)
	if err != nil {
		return nil, err
	}
	units := map[string]clamAVDefinitionUnit{}
	for _, block := range strings.Split(strings.ReplaceAll(string(out), "\r\n", "\n"), "\n\n") {
		id, unit := "", clamAVDefinitionUnit{}
		for _, line := range strings.Split(block, "\n") {
			key, value, ok := strings.Cut(strings.TrimSpace(line), "=")
			if !ok {
				continue
			}
			switch key {
			case "Id":
				id = value
			case "LoadState":
				unit.load = value
			case "UnitFileState":
				unit.file = value
			case "ActiveState":
				unit.active = value
			case "Result":
				unit.result = value
			}
		}
		if id != "" {
			units[id] = unit
		}
	}
	return units, nil
}

func clamAVDefinitionUnitEnabled(unit clamAVDefinitionUnit) bool {
	return unit.load == "loaded" && (unit.file == "enabled" || unit.file == "enabled-runtime")
}

// clamAVDefinitionRunning: a one-shot holds the log while it runs.
func clamAVDefinitionRunning(unit clamAVDefinitionUnit) bool {
	switch unit.active {
	case "activating", "deactivating", "reloading", "refreshing":
		return true
	}
	return false
}

// settleClamAVDefinitionTimer applies the rule once; when says where it runs
// ("install", "the Agent's start" or "after the boot") for the journal line.
// It answers whether it wrote a line; every outcome is the journal's.
func settleClamAVDefinitionTimer(parent context.Context, systemctl, when string) bool {
	clamAVDefinitionMu.Lock()
	defer clamAVDefinitionMu.Unlock()
	ctx, cancel := context.WithTimeout(parent, clamAVDefinitionTimerBound+clamAVDefinitionOnceWait+clamAVDefinitionStartSettle)
	defer cancel()
	units, err := readClamAVDefinitionUnits(ctx, systemctl,
		clamAVDaemonService, clamAVFreshclamDaemon, clamAVFreshclamOnceTimer, clamAVFreshclamOnceService)
	if err != nil {
		clamAVDefinitionLog("ClamAV definitions (%s): the state of %s and %s could not be read (%v); nothing was changed", when, clamAVFreshclamOnceTimer, clamAVFreshclamOnceService, err)
		return true
	}
	if units[clamAVDaemonService].load != "loaded" || !clamAVDefinitionUnitEnabled(units[clamAVFreshclamDaemon]) {
		// Not CelikPanel's ClamAV, or the owner runs the definitions without
		// the daemon: the timer and the one-shot are his.
		return false
	}
	once := units[clamAVFreshclamOnceService]
	disableTimer := clamAVDefinitionUnitEnabled(units[clamAVFreshclamOnceTimer])
	disableOnce := clamAVDefinitionUnitEnabled(once)
	reset := once.load == "loaded" && once.active == "failed"
	restart := units[clamAVFreshclamDaemon].active == "failed"
	if !disableTimer && !disableOnce && !reset && !restart {
		return false
	}
	done, failed := []string{}, []string{}
	change := func(did, couldNot string, args ...string) {
		if out, err := clamAVDefinitionChange(ctx, systemctl, args...); err != nil {
			failed = append(failed, couldNot+" ("+clamAVDefinitionFailure(out, err)+")")
		} else {
			done = append(done, did)
		}
	}
	if disableTimer {
		change(clamAVFreshclamOnceTimer+" was disabled and stopped", clamAVFreshclamOnceTimer+" could not be disabled",
			"disable", "--now", clamAVFreshclamOnceTimer)
	}
	if disableOnce {
		// Without --now: a one-shot that runs at this moment is not killed.
		change(clamAVFreshclamOnceService+" no longer starts at boot (disabled; a run in progress was not stopped)",
			clamAVFreshclamOnceService+" could not be disabled", "disable", clamAVFreshclamOnceService)
	}
	if reset {
		change("the failed state of "+clamAVFreshclamOnceService+" was reset",
			"the failed state of "+clamAVFreshclamOnceService+" could not be reset", "reset-failed", clamAVFreshclamOnceService)
	}
	if restart {
		did, couldNot := restartClamAVFreshclamDaemon(ctx, systemctl)
		if did != "" {
			done = append(done, did)
		}
		if couldNot != "" {
			failed = append(failed, couldNot)
		}
	}
	line := "ClamAV definitions (" + when + "): " + clamAVFreshclamDaemon + " keeps the virus definitions up to date, and the package's one-shot " + clamAVFreshclamOnceService + " cannot run beside it (both lock /var/log/clamav/freshclam.log; started daily by its timer and at every boot, it failed or made the daemon fail)"
	if len(done) > 0 {
		line += "; " + strings.Join(done, " and ")
	}
	if len(failed) > 0 {
		line += "; " + strings.Join(failed, " and ") + "; CelikPanel tries again at the Agent's next start"
	}
	line += "; no unit file was changed and nothing was masked (with the daemon turned off, systemctl enable --now " + clamAVFreshclamOnceTimer + " " + clamAVFreshclamOnceService + " brings the one-shot back)"
	clamAVDefinitionLog("%s", line)
	return true
}

// restartClamAVFreshclamDaemon starts the failed, enabled daemon again, once,
// after the one-shot has ended. It answers what was done or what could not be.
func restartClamAVFreshclamDaemon(ctx context.Context, systemctl string) (string, string) {
	const notStarted = clamAVFreshclamDaemon + " had failed and was not started again: "
	for waited := time.Duration(0); ; waited += clamAVDefinitionOnceInterval {
		units, err := readClamAVDefinitionUnits(ctx, systemctl, clamAVFreshclamOnceService)
		if err != nil {
			return "", notStarted + "the state of " + clamAVFreshclamOnceService + " could not be read (" + err.Error() + ")"
		}
		if !clamAVDefinitionRunning(units[clamAVFreshclamOnceService]) {
			break
		}
		if waited >= clamAVDefinitionOnceWait {
			return "", notStarted + clamAVFreshclamOnceService + " was still running after " + clamAVDefinitionOnceWait.String()
		}
		clamAVDefinitionSleep(clamAVDefinitionOnceInterval)
	}
	if out, err := clamAVDefinitionChange(ctx, systemctl, "reset-failed", clamAVFreshclamDaemon); err != nil {
		return "", notStarted + "its failed state could not be reset (" + clamAVDefinitionFailure(out, err) + ")"
	}
	if out, err := clamAVDefinitionChange(ctx, systemctl, "start", clamAVFreshclamDaemon); err != nil {
		return "", clamAVFreshclamDaemon + " had failed; its failed state was reset but it could not be started again (" + clamAVDefinitionFailure(out, err) + ")"
	}
	clamAVDefinitionSleep(clamAVDefinitionStartSettle)
	units, err := readClamAVDefinitionUnits(ctx, systemctl, clamAVFreshclamDaemon)
	if err != nil {
		return "", clamAVFreshclamDaemon + " had failed and was started again, but its state could not be read afterwards (" + err.Error() + ")"
	}
	if daemon := units[clamAVFreshclamDaemon]; daemon.active == "failed" {
		return "", clamAVFreshclamDaemon + " had failed and was started again, but it failed again (Result=" + daemon.result + "; systemctl status " + clamAVFreshclamDaemon + " says why)"
	}
	return clamAVFreshclamDaemon + " had failed beside the one-shot; after the one-shot ended its failed state was reset and it was started again", ""
}

func clamAVDefinitionFailure(out []byte, err error) string {
	if text := strings.TrimSpace(firstLine(string(out))); text != "" {
		return err.Error() + ": " + text
	}
	return err.Error()
}

// clamAVDefinitionTimerAfterInstall is the install's call: after ClamAV's
// install enabled the updater daemon.
func clamAVDefinitionTimerAfterInstall(ctx context.Context, serviceID, systemctl string) {
	if serviceID == "clamav" && systemctl != "" {
		settleClamAVDefinitionTimer(ctx, systemctl, "install")
	}
}

// settleClamAVDefinitionTimerAtStartup is the Agent's start's call. It never
// holds the start: the check runs in its own goroutine.
func settleClamAVDefinitionTimerAtStartup() {
	go runClamAVDefinitionAtStartup()
}

// runClamAVDefinitionAtStartup runs the check once. While systemd reports
// the boot as starting it waits, bounded by clamAVDefinitionBootWindow, and
// then runs the check once; any other refusal is one line and no check.
func runClamAVDefinitionAtStartup() {
	systemctl, err := clamAVDefinitionResolve()
	if err == nil {
		settleClamAVDefinitionTimer(context.Background(), systemctl, "the Agent's start")
		return
	}
	if !hostplatform.StillStarting(err) {
		clamAVDefinitionLog("ClamAV definitions (the Agent's start): systemctl could not be resolved (%v); nothing was checked", err)
		return
	}
	clamAVDefinitionLog("ClamAV definitions (the Agent's start): systemd still reports the boot as starting (%v); the check runs once when the boot has finished, waiting at most %s", err, clamAVDefinitionBootWindow)
	for waited := time.Duration(0); waited < clamAVDefinitionBootWindow; waited += clamAVDefinitionBootInterval {
		clamAVDefinitionSleep(clamAVDefinitionBootInterval)
		systemctl, err = clamAVDefinitionResolve()
		if err == nil {
			if !settleClamAVDefinitionTimer(context.Background(), systemctl, "after the boot") {
				clamAVDefinitionLog("ClamAV definitions (after the boot): checked once the boot had finished; nothing needed to change")
			}
			return
		}
		if !hostplatform.StillStarting(err) {
			clamAVDefinitionLog("ClamAV definitions (after the boot): systemctl could not be resolved (%v); nothing was checked", err)
			return
		}
	}
	clamAVDefinitionLog("ClamAV definitions (after the boot): systemd still reported the boot as starting after %s (%v); nothing was checked, and CelikPanel checks again at the Agent's next start", clamAVDefinitionBootWindow, err)
}
