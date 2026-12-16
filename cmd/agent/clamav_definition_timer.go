package main

import (
	"context"
	"log"
	"strings"
	"time"
)

// ClamAV's daily definition one-shot beside the updater daemon (beta bag,
// 16 December 2026; seen read-only on the owner's Debian 13 server).
//
// The distributions' clamav-freshclam package can refresh the virus
// definitions two ways: the daemon clamav-freshclam.service, and a daily
// one-shot clamav-freshclam-once.service started by
// clamav-freshclam-once.timer (Debian 12 and 13, Ubuntu 22.04, 24.04 and 26.04
// with their updates, and Arch ship both; the 22.04 and 24.04 release pockets
// ship the daemon alone). Debian's clamav-freshclam 1.4.6+dfsg-1~deb13u1
// enables the timer; Debian's next upload stops that for new installs only
// (#1134489) and tells administrators of 1.4.6 to disable it themselves.
// CelikPanel's ClamAV install runs the daemon (HelperUnits). The
// daemon holds /var/log/clamav/freshclam.log, so the one-shot cannot lock it,
// exits non-zero every day, and the server stays "degraded" with a failed
// unit nobody can explain, while the daemon keeps the definitions fresh.
//
// The rule, at the ClamAV install (after the daemon was enabled) and at the
// Agent's start (so a server that already has the failed unit is corrected
// by an ordinary panel update):
//
//   - only while CelikPanel's ClamAV is there (the catalogue's clamav-daemon
//     unit is loaded, as the inventory and the removal read it) and the
//     updater daemon is enabled: an owner who turned the daemon off for the
//     daily one-shot keeps the timer (D-022);
//   - the timer, when enabled, is disabled and stopped; a failed state of the
//     one-shot is reset. Nothing is masked, no unit file is touched, and the
//     owner can turn the timer back on with one systemctl command;
//   - one journal line says what was done and why; a unit that does not
//     exist is no error and no line; a systemctl failure is a line and never
//     fails the install or the Agent's start;
//   - never from a status read or a page's polling (D-024).
//
// ClamAV'ın günlük tek seferlik tanım güncellemesi, güncelleyici daemon'un
// yanında her gün başarısız oluyordu (ikisi aynı günlük dosyasını kilitler).
// CelikPanel'in ClamAV'ı daemon ile çalıştığı sürece paketin günlük
// zamanlayıcısı kapatılır ve tek seferlik birimin başarısız durumu
// temizlenir; birim dosyalarına dokunulmaz, hiçbir şey maskelenmez. Sahip
// daemon'u kapattıysa zamanlayıcıya dokunulmaz. Durum okuma hiçbir şey
// değiştirmez.

const (
	clamAVDaemonService        = "clamav-daemon.service"
	clamAVFreshclamDaemon      = "clamav-freshclam.service"
	clamAVFreshclamOnceTimer   = "clamav-freshclam-once.timer"
	clamAVFreshclamOnceService = "clamav-freshclam-once.service"
)

var (
	// clamAVDefinitionTimerBound bounds the whole check, so a systemd that
	// does not answer never holds the install or the Agent's start for long.
	clamAVDefinitionTimerBound = 30 * time.Second
	// clamAVDefinitionRead is the one read-only systemctl call (stdout only).
	clamAVDefinitionRead = func(ctx context.Context, systemctl string, args ...string) ([]byte, error) {
		return serviceMutationCommand(ctx, systemctl, args...).Output()
	}
	// clamAVDefinitionChange runs a changing systemctl call.
	clamAVDefinitionChange = func(ctx context.Context, systemctl string, args ...string) ([]byte, error) {
		return runServiceMutationCombinedOutput(ctx, systemctl, args...)
	}
	clamAVDefinitionLog = log.Printf
)

// clamAVDefinitionUnit is what systemd says of one unit.
type clamAVDefinitionUnit struct {
	load, file, active string
}

// readClamAVDefinitionUnits reads the four units in one `systemctl show`.
// A unit that does not exist answers LoadState=not-found, not an error.
func readClamAVDefinitionUnits(ctx context.Context, systemctl string) (map[string]clamAVDefinitionUnit, error) {
	out, err := clamAVDefinitionRead(ctx, systemctl, "show",
		clamAVDaemonService, clamAVFreshclamDaemon, clamAVFreshclamOnceTimer, clamAVFreshclamOnceService,
		"-p", "Id", "-p", "LoadState", "-p", "UnitFileState", "-p", "ActiveState")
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

// settleClamAVDefinitionTimer applies the rule once; when says where it runs
// ("install" or "the Agent's start") for the journal line. It returns
// nothing: every outcome is the journal's.
func settleClamAVDefinitionTimer(parent context.Context, systemctl, when string) {
	ctx, cancel := context.WithTimeout(parent, clamAVDefinitionTimerBound)
	defer cancel()
	units, err := readClamAVDefinitionUnits(ctx, systemctl)
	if err != nil {
		clamAVDefinitionLog("ClamAV definitions (%s): the state of %s could not be read (%v); nothing was changed", when, clamAVFreshclamOnceTimer, err)
		return
	}
	if units[clamAVDaemonService].load != "loaded" || !clamAVDefinitionUnitEnabled(units[clamAVFreshclamDaemon]) {
		// Not CelikPanel's ClamAV, or the owner runs the definitions without
		// the daemon: the timer is his.
		return
	}
	disable := clamAVDefinitionUnitEnabled(units[clamAVFreshclamOnceTimer])
	once := units[clamAVFreshclamOnceService]
	reset := once.load == "loaded" && once.active == "failed"
	if !disable && !reset {
		return
	}
	done, failed := []string{}, []string{}
	if disable {
		if out, err := clamAVDefinitionChange(ctx, systemctl, "disable", "--now", clamAVFreshclamOnceTimer); err != nil {
			failed = append(failed, clamAVFreshclamOnceTimer+" could not be disabled ("+clamAVDefinitionFailure(out, err)+")")
		} else {
			done = append(done, clamAVFreshclamOnceTimer+" was disabled and stopped")
		}
	}
	if reset {
		if out, err := clamAVDefinitionChange(ctx, systemctl, "reset-failed", clamAVFreshclamOnceService); err != nil {
			failed = append(failed, "the failed state of "+clamAVFreshclamOnceService+" could not be reset ("+clamAVDefinitionFailure(out, err)+")")
		} else {
			done = append(done, "the failed state of "+clamAVFreshclamOnceService+" was reset")
		}
	}
	line := "ClamAV definitions (" + when + "): " + clamAVFreshclamDaemon + " keeps the virus definitions up to date, and the package's daily one-shot cannot run beside it (both lock /var/log/clamav/freshclam.log, so it failed every day)"
	if len(done) > 0 {
		line += "; " + strings.Join(done, " and ")
	}
	if len(failed) > 0 {
		line += "; " + strings.Join(failed, " and ") + "; CelikPanel tries again at the Agent's next start"
	}
	line += "; no unit file was changed (with the daemon turned off, systemctl enable --now " + clamAVFreshclamOnceTimer + " brings the daily one-shot back)"
	clamAVDefinitionLog("%s", line)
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

// settleClamAVDefinitionTimerAtStartup is the Agent's start's call.
func settleClamAVDefinitionTimerAtStartup() {
	systemctl, err := serviceMutationSystemctlResolver()
	if err != nil {
		clamAVDefinitionLog("ClamAV definitions (the Agent's start): systemctl could not be resolved (%v); nothing was checked", err)
		return
	}
	settleClamAVDefinitionTimer(context.Background(), systemctl, "the Agent's start")
}
