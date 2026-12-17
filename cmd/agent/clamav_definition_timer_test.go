package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/hostplatform"
)

// fakeClamAVDefinitionSystemd answers `systemctl show` from its units and
// applies disable, reset-failed and start to them, as systemd would.
type fakeClamAVDefinitionSystemd struct {
	units   map[string]clamAVDefinitionUnit
	reads   int
	changes [][]string
	lines   []string
	readErr error
	failOn  map[string]bool
	// onceRunning: so many more reads report the one-shot as running.
	onceRunning int
	// startedWhileOnceRan: the daemon was started while the one-shot ran.
	startedWhileOnceRan bool
	// afterStart is the daemon's state after its start ("active" when empty).
	afterStart clamAVDefinitionUnit
}

func stubClamAVDefinitionSystemd(t *testing.T, units map[string]clamAVDefinitionUnit) *fakeClamAVDefinitionSystemd {
	t.Helper()
	fake := &fakeClamAVDefinitionSystemd{units: units, failOn: map[string]bool{}}
	oldRead, oldChange, oldLog, oldSleep := clamAVDefinitionRead, clamAVDefinitionChange, clamAVDefinitionLog, clamAVDefinitionSleep
	t.Cleanup(func() {
		clamAVDefinitionRead, clamAVDefinitionChange, clamAVDefinitionLog, clamAVDefinitionSleep = oldRead, oldChange, oldLog, oldSleep
	})
	clamAVDefinitionSleep = func(time.Duration) {}
	clamAVDefinitionRead = func(_ context.Context, _ string, args ...string) ([]byte, error) {
		fake.reads++
		if fake.readErr != nil {
			return nil, fake.readErr
		}
		if len(args) == 0 || args[0] != "show" {
			t.Fatalf("unexpected read %v", args)
		}
		blocks := []string{}
		for _, name := range args[1:] {
			if name == "-p" || !strings.Contains(name, ".") {
				continue
			}
			unit, ok := fake.units[name]
			if !ok {
				unit = clamAVDefinitionUnit{load: "not-found", active: "inactive"}
			}
			if name == clamAVFreshclamOnceService && fake.onceRunning > 0 {
				unit.active = "activating"
				fake.onceRunning--
			}
			blocks = append(blocks, fmt.Sprintf("Id=%s\nLoadState=%s\nActiveState=%s\nUnitFileState=%s\nResult=%s\n", name, unit.load, unit.active, unit.file, unit.result))
		}
		return []byte(strings.Join(blocks, "\n")), nil
	}
	clamAVDefinitionChange = func(_ context.Context, _ string, args ...string) ([]byte, error) {
		fake.changes = append(fake.changes, append([]string{}, args...))
		if fake.failOn[args[0]] {
			if args[0] == "start" {
				return []byte("Job for clamav-freshclam.service failed because the control process exited with error code.\nSee \"systemctl status clamav-freshclam.service\" for details.\n"), errors.New("exit status 1")
			}
			return []byte("Failed to " + args[0] + ": Access denied\n"), errors.New("exit status 1")
		}
		name := args[len(args)-1]
		unit := fake.units[name]
		switch args[0] {
		case "disable":
			unit.file = "disabled"
			if args[1] == "--now" {
				unit.active = "inactive"
			}
		case "reset-failed":
			unit.active, unit.result = "inactive", "success"
		case "start":
			if fake.onceRunning > 0 {
				fake.startedWhileOnceRan = true
			}
			unit.active, unit.result = "active", "success"
			if fake.afterStart.active != "" {
				unit.active, unit.result = fake.afterStart.active, fake.afterStart.result
			}
		}
		fake.units[name] = unit
		return nil, nil
	}
	clamAVDefinitionLog = func(format string, args ...any) {
		fake.lines = append(fake.lines, fmt.Sprintf(format, args...))
	}
	return fake
}

// The units as the owner's Debian 13 server had them after a day:
// CelikPanel's ClamAV, the updater daemon enabled and running, the package's
// timer and one-shot service enabled (WantedBy=multi-user.target) and the
// one-shot failed.
func clamAVDefinitionDebian() map[string]clamAVDefinitionUnit {
	return map[string]clamAVDefinitionUnit{
		clamAVDaemonService:        {load: "loaded", file: "enabled", active: "active"},
		clamAVFreshclamDaemon:      {load: "loaded", file: "enabled", active: "active"},
		clamAVFreshclamOnceTimer:   {load: "loaded", file: "enabled", active: "active"},
		clamAVFreshclamOnceService: {load: "loaded", file: "enabled", active: "failed", result: "exit-code"},
	}
}

// The units as the lab's Debian 13 machine had them after a reboot: the
// timer already disabled by the earlier rule, the one-shot still enabled for
// boot and finished, the daemon failed on the log's lock.
func clamAVDefinitionAfterReboot() map[string]clamAVDefinitionUnit {
	units := clamAVDefinitionDebian()
	units[clamAVFreshclamOnceTimer] = clamAVDefinitionUnit{load: "loaded", file: "disabled", active: "inactive"}
	units[clamAVFreshclamOnceService] = clamAVDefinitionUnit{load: "loaded", file: "enabled", active: "inactive", result: "success"}
	units[clamAVFreshclamDaemon] = clamAVDefinitionUnit{load: "loaded", file: "enabled", active: "failed", result: "exit-code"}
	return units
}

// Ubuntu 22.04 and 24.04 without their updates ship the daemon alone:
// nothing is done, nothing is said.
func TestClamAVDefinitionTimerAbsentDoesNothing(t *testing.T) {
	units := clamAVDefinitionDebian()
	delete(units, clamAVFreshclamOnceTimer)
	delete(units, clamAVFreshclamOnceService)
	fake := stubClamAVDefinitionSystemd(t, units)
	settleClamAVDefinitionTimer(context.Background(), "/usr/bin/systemctl", "install")
	if fake.reads != 1 || len(fake.changes) != 0 || len(fake.lines) != 0 {
		t.Fatalf("reads=%d changes=%v lines=%v", fake.reads, fake.changes, fake.lines)
	}
}

// The defect: the timer is disabled and stopped, the one-shot's boot link
// removed, the failed one-shot reset, one journal line says so; the next
// start finds nothing to do.
func TestClamAVDefinitionTimerDisabledAndResetOnce(t *testing.T) {
	fake := stubClamAVDefinitionSystemd(t, clamAVDefinitionDebian())
	settleClamAVDefinitionTimer(context.Background(), "/usr/bin/systemctl", "the Agent's start")
	want := [][]string{{"disable", "--now", clamAVFreshclamOnceTimer}, {"disable", clamAVFreshclamOnceService}, {"reset-failed", clamAVFreshclamOnceService}}
	if !reflect.DeepEqual(fake.changes, want) {
		t.Fatalf("changes %v, want %v", fake.changes, want)
	}
	if len(fake.lines) != 1 {
		t.Fatalf("want one journal line, got %v", fake.lines)
	}
	for _, part := range []string{"the Agent's start", clamAVFreshclamOnceTimer + " was disabled and stopped",
		clamAVFreshclamOnceService + " no longer starts at boot", "the failed state of " + clamAVFreshclamOnceService + " was reset",
		"/var/log/clamav/freshclam.log", "no unit file was changed and nothing was masked",
		"systemctl enable --now " + clamAVFreshclamOnceTimer + " " + clamAVFreshclamOnceService} {
		if !strings.Contains(fake.lines[0], part) {
			t.Errorf("line lacks %q: %s", part, fake.lines[0])
		}
	}
	if strings.Contains(fake.lines[0], "could not") {
		t.Errorf("a success reads as a failure: %s", fake.lines[0])
	}
	fake.changes, fake.lines = nil, nil
	settleClamAVDefinitionTimer(context.Background(), "/usr/bin/systemctl", "the Agent's start")
	if len(fake.changes) != 0 || len(fake.lines) != 0 {
		t.Fatalf("second run: changes=%v lines=%v", fake.changes, fake.lines)
	}
}

// The boot correction, part 1: with the timer already off, the one-shot
// service's own boot enablement is turned off, without --now (a run in
// progress is not killed), and nothing else is done.
func TestClamAVDefinitionOnceServiceBootLinkDisabled(t *testing.T) {
	units := clamAVDefinitionAfterReboot()
	units[clamAVFreshclamDaemon] = clamAVDefinitionUnit{load: "loaded", file: "enabled", active: "active"}
	units[clamAVFreshclamOnceService] = clamAVDefinitionUnit{load: "loaded", file: "enabled", active: "activating"}
	fake := stubClamAVDefinitionSystemd(t, units)
	settleClamAVDefinitionTimer(context.Background(), "/usr/bin/systemctl", "install")
	if want := [][]string{{"disable", clamAVFreshclamOnceService}}; !reflect.DeepEqual(fake.changes, want) {
		t.Fatalf("changes %v, want %v", fake.changes, want)
	}
	if fake.units[clamAVFreshclamOnceService].active != "activating" {
		t.Fatalf("the running one-shot was stopped: %+v", fake.units[clamAVFreshclamOnceService])
	}
	if len(fake.lines) != 1 || !strings.Contains(fake.lines[0], "(install)") ||
		!strings.Contains(fake.lines[0], clamAVFreshclamOnceService+" no longer starts at boot (disabled; a run in progress was not stopped)") ||
		strings.Contains(fake.lines[0], "was disabled and stopped") {
		t.Fatalf("lines %v", fake.lines)
	}
}

// The boot correction, part 2: the daemon that died on the log's lock at
// boot is reset and started again, once, only after the one-shot has ended.
func TestClamAVDefinitionDaemonFailedAtBootStartedAfterTheOneShot(t *testing.T) {
	fake := stubClamAVDefinitionSystemd(t, clamAVDefinitionAfterReboot())
	fake.onceRunning = 4 // the first read and three reads of the wait
	settleClamAVDefinitionTimer(context.Background(), "/usr/bin/systemctl", "after the boot")
	want := [][]string{{"disable", clamAVFreshclamOnceService}, {"reset-failed", clamAVFreshclamDaemon}, {"start", clamAVFreshclamDaemon}}
	if !reflect.DeepEqual(fake.changes, want) {
		t.Fatalf("changes %v, want %v", fake.changes, want)
	}
	if fake.startedWhileOnceRan || fake.onceRunning != 0 {
		t.Fatalf("the daemon was started while the one-shot still held the log (left %d)", fake.onceRunning)
	}
	if len(fake.lines) != 1 || !strings.Contains(fake.lines[0], "(after the boot)") ||
		!strings.Contains(fake.lines[0], clamAVFreshclamDaemon+" had failed beside the one-shot; after the one-shot ended its failed state was reset and it was started again") ||
		strings.Contains(fake.lines[0], "could not") {
		t.Fatalf("lines %v", fake.lines)
	}
	fake.changes, fake.lines = nil, nil
	settleClamAVDefinitionTimer(context.Background(), "/usr/bin/systemctl", "the Agent's start")
	if len(fake.changes) != 0 || len(fake.lines) != 0 {
		t.Fatalf("second run: changes=%v lines=%v", fake.changes, fake.lines)
	}
}

// The wait for the one-shot is bounded: still running at the bound, the
// daemon is not started and the line says why.
func TestClamAVDefinitionDaemonNotStartedWhileTheOneShotRuns(t *testing.T) {
	oldWait, oldInterval := clamAVDefinitionOnceWait, clamAVDefinitionOnceInterval
	t.Cleanup(func() { clamAVDefinitionOnceWait, clamAVDefinitionOnceInterval = oldWait, oldInterval })
	clamAVDefinitionOnceWait, clamAVDefinitionOnceInterval = 4*time.Second, time.Second
	fake := stubClamAVDefinitionSystemd(t, clamAVDefinitionAfterReboot())
	fake.onceRunning = 1000
	settleClamAVDefinitionTimer(context.Background(), "/usr/bin/systemctl", "after the boot")
	if want := [][]string{{"disable", clamAVFreshclamOnceService}}; !reflect.DeepEqual(fake.changes, want) {
		t.Fatalf("changes %v, want %v", fake.changes, want)
	}
	if fake.reads != 1+5 {
		t.Fatalf("reads %d, want the first and five of the bounded wait", fake.reads)
	}
	if len(fake.lines) != 1 || !strings.Contains(fake.lines[0], clamAVFreshclamDaemon+" had failed and was not started again: "+clamAVFreshclamOnceService+" was still running after 4s") ||
		!strings.Contains(fake.lines[0], "tries again at the Agent's next start") {
		t.Fatalf("lines %v", fake.lines)
	}
}

// A start that fails is said with systemd's own first line and is not
// retried; a start that dies again is said too.
func TestClamAVDefinitionDaemonStartFailureIsSaidOnce(t *testing.T) {
	fake := stubClamAVDefinitionSystemd(t, clamAVDefinitionAfterReboot())
	fake.failOn["start"] = true
	settleClamAVDefinitionTimer(context.Background(), "/usr/bin/systemctl", "after the boot")
	starts := 0
	for _, change := range fake.changes {
		if change[0] == "start" {
			starts++
		}
	}
	if starts != 1 || len(fake.lines) != 1 ||
		!strings.Contains(fake.lines[0], "could not be started again (exit status 1: Job for clamav-freshclam.service failed because the control process exited with error code.)") ||
		strings.Contains(fake.lines[0], "See \"systemctl status") {
		t.Fatalf("starts=%d lines=%v", starts, fake.lines)
	}
	fake = stubClamAVDefinitionSystemd(t, clamAVDefinitionAfterReboot())
	fake.afterStart = clamAVDefinitionUnit{active: "failed", result: "exit-code"}
	settleClamAVDefinitionTimer(context.Background(), "/usr/bin/systemctl", "after the boot")
	if len(fake.lines) != 1 || !strings.Contains(fake.lines[0], "was started again, but it failed again (Result=exit-code") {
		t.Fatalf("lines %v", fake.lines)
	}
}

// D-022: the owner turned the daemon off and runs the one-shot; the timer
// and the one-shot stay as he set them, also when it failed. A masked daemon
// is turned off too. A daemon he stopped (inactive, still enabled) is not
// started.
func TestClamAVDefinitionTimerDaemonOffLeavesTheTimer(t *testing.T) {
	for _, daemon := range []clamAVDefinitionUnit{
		{load: "loaded", file: "disabled", active: "inactive"},
		{load: "loaded", file: "disabled", active: "failed"},
		{load: "masked", file: "masked", active: "inactive"},
	} {
		units := clamAVDefinitionDebian()
		units[clamAVFreshclamDaemon] = daemon
		fake := stubClamAVDefinitionSystemd(t, units)
		settleClamAVDefinitionTimer(context.Background(), "/usr/bin/systemctl", "the Agent's start")
		if len(fake.changes) != 0 || len(fake.lines) != 0 {
			t.Fatalf("daemon %+v: changes=%v lines=%v", daemon, fake.changes, fake.lines)
		}
	}
	units := clamAVDefinitionAfterReboot()
	units[clamAVFreshclamDaemon] = clamAVDefinitionUnit{load: "loaded", file: "enabled", active: "inactive", result: "success"}
	fake := stubClamAVDefinitionSystemd(t, units)
	settleClamAVDefinitionTimer(context.Background(), "/usr/bin/systemctl", "after the boot")
	if want := [][]string{{"disable", clamAVFreshclamOnceService}}; !reflect.DeepEqual(fake.changes, want) {
		t.Fatalf("a daemon the owner stopped: changes %v, want %v", fake.changes, want)
	}
}

// Without CelikPanel's ClamAV (no clamav-daemon unit: only the updater
// package is there) nothing is done, also with a failed daemon.
func TestClamAVDefinitionTimerNotCelikPanelsClamAV(t *testing.T) {
	for _, units := range []map[string]clamAVDefinitionUnit{clamAVDefinitionDebian(), clamAVDefinitionAfterReboot()} {
		delete(units, clamAVDaemonService)
		fake := stubClamAVDefinitionSystemd(t, units)
		settleClamAVDefinitionTimer(context.Background(), "/usr/bin/systemctl", "the Agent's start")
		if len(fake.changes) != 0 || len(fake.lines) != 0 {
			t.Fatalf("changes=%v lines=%v", fake.changes, fake.lines)
		}
		// Nor does the install of another component read anything.
		clamAVDefinitionTimerAfterInstall(context.Background(), "redis", "/usr/bin/systemctl")
		if fake.reads != 1 {
			t.Fatalf("another component's install read systemd: reads=%d", fake.reads)
		}
	}
}

// The timer already disabled, the one-shot not enabled and still failed
// from the collision: only the failed state is reset.
func TestClamAVDefinitionTimerResetOnlyWhenTheTimerIsOff(t *testing.T) {
	units := clamAVDefinitionDebian()
	units[clamAVFreshclamOnceTimer] = clamAVDefinitionUnit{load: "loaded", file: "disabled", active: "inactive"}
	units[clamAVFreshclamOnceService] = clamAVDefinitionUnit{load: "loaded", file: "disabled", active: "failed"}
	fake := stubClamAVDefinitionSystemd(t, units)
	clamAVDefinitionTimerAfterInstall(context.Background(), "clamav", "/usr/bin/systemctl")
	if want := [][]string{{"reset-failed", clamAVFreshclamOnceService}}; !reflect.DeepEqual(fake.changes, want) {
		t.Fatalf("changes %v, want %v", fake.changes, want)
	}
	if len(fake.lines) != 1 || !strings.Contains(fake.lines[0], "(install)") || strings.Contains(fake.lines[0], "was disabled") {
		t.Fatalf("lines %v", fake.lines)
	}
	// A masked timer and one-shot are the owner's: not enabled, nothing to disable.
	units = clamAVDefinitionDebian()
	units[clamAVFreshclamOnceTimer] = clamAVDefinitionUnit{load: "masked", file: "masked", active: "inactive"}
	units[clamAVFreshclamOnceService] = clamAVDefinitionUnit{load: "masked", file: "masked", active: "inactive"}
	fake = stubClamAVDefinitionSystemd(t, units)
	settleClamAVDefinitionTimer(context.Background(), "/usr/bin/systemctl", "install")
	if len(fake.changes) != 0 || len(fake.lines) != 0 {
		t.Fatalf("masked timer: changes=%v lines=%v", fake.changes, fake.lines)
	}
}

// A systemctl that fails is a journal line, and the caller goes on: the
// function returns, nothing panics, nothing else is tried.
func TestClamAVDefinitionTimerSystemctlFailureIsLogged(t *testing.T) {
	fake := stubClamAVDefinitionSystemd(t, clamAVDefinitionDebian())
	fake.failOn["disable"], fake.failOn["reset-failed"] = true, true
	settleClamAVDefinitionTimer(context.Background(), "/usr/bin/systemctl", "install")
	if len(fake.changes) != 3 || len(fake.lines) != 1 {
		t.Fatalf("changes=%v lines=%v", fake.changes, fake.lines)
	}
	for _, part := range []string{clamAVFreshclamOnceTimer + " could not be disabled (exit status 1: Failed to disable: Access denied)",
		clamAVFreshclamOnceService + " could not be disabled", "could not be reset", "tries again at the Agent's next start"} {
		if !strings.Contains(fake.lines[0], part) {
			t.Errorf("line lacks %q: %s", part, fake.lines[0])
		}
	}
	// A read that fails changes nothing and says so.
	fake = stubClamAVDefinitionSystemd(t, clamAVDefinitionDebian())
	fake.readErr = errors.New("systemd did not answer")
	settleClamAVDefinitionTimer(context.Background(), "/usr/bin/systemctl", "the Agent's start")
	if len(fake.changes) != 0 || len(fake.lines) != 1 || !strings.Contains(fake.lines[0], "systemd did not answer") ||
		!strings.Contains(fake.lines[0], "nothing was changed") {
		t.Fatalf("changes=%v lines=%v", fake.changes, fake.lines)
	}
	// The daemon's reset that fails: no start, one line.
	fake = stubClamAVDefinitionSystemd(t, clamAVDefinitionAfterReboot())
	fake.failOn["reset-failed"] = true
	settleClamAVDefinitionTimer(context.Background(), "/usr/bin/systemctl", "after the boot")
	if want := [][]string{{"disable", clamAVFreshclamOnceService}, {"reset-failed", clamAVFreshclamDaemon}}; !reflect.DeepEqual(fake.changes, want) ||
		len(fake.lines) != 1 || !strings.Contains(fake.lines[0], "its failed state could not be reset") {
		t.Fatalf("changes=%v lines=%v", fake.changes, fake.lines)
	}
}

// stubClamAVDefinitionResolve answers the systemctl resolution from a script.
func stubClamAVDefinitionResolve(t *testing.T, answers ...error) *int {
	t.Helper()
	calls := 0
	old := clamAVDefinitionResolve
	t.Cleanup(func() { clamAVDefinitionResolve = old })
	clamAVDefinitionResolve = func() (string, error) {
		calls++
		if calls <= len(answers) {
			if err := answers[calls-1]; err != nil {
				return "", err
			}
		} else if len(answers) > 0 && answers[len(answers)-1] != nil {
			return "", answers[len(answers)-1]
		}
		return "/usr/bin/systemctl", nil
	}
	return &calls
}

// clamAVDefinitionStartingError reads as the detector's refusal at boot and
// carries hostplatform.ErrStillStarting, as its tagged error does.
type clamAVDefinitionStartingError struct{}

func (clamAVDefinitionStartingError) Error() string {
	return `systemd is not ready: systemd state "starting" exited with status 1`
}
func (clamAVDefinitionStartingError) Unwrap() error { return hostplatform.ErrStillStarting }

func clamAVDefinitionStarting() error {
	return fmt.Errorf("detect host platform: %w", clamAVDefinitionStartingError{})
}

// The Agent's start at boot: systemd still "starting" is not the end of the
// check. One line says it waits; once the boot has finished the check runs
// once and one line says what it did.
func TestClamAVDefinitionAgentStartWaitsForTheBootOnce(t *testing.T) {
	fake := stubClamAVDefinitionSystemd(t, clamAVDefinitionAfterReboot())
	calls := stubClamAVDefinitionResolve(t, clamAVDefinitionStarting(), clamAVDefinitionStarting(), clamAVDefinitionStarting(), nil)
	runClamAVDefinitionAtStartup()
	if *calls != 4 || fake.reads != 1+1+1 {
		t.Fatalf("resolutions=%d reads=%d", *calls, fake.reads)
	}
	if len(fake.lines) != 2 ||
		!strings.Contains(fake.lines[0], `ClamAV definitions (the Agent's start): systemd still reports the boot as starting (detect host platform: systemd is not ready: systemd state "starting" exited with status 1); the check runs once when the boot has finished, waiting at most 15m0s`) ||
		!strings.Contains(fake.lines[1], "ClamAV definitions (after the boot): ") || !strings.Contains(fake.lines[1], "was started again") {
		t.Fatalf("lines %v", fake.lines)
	}
	// After the boot with nothing to change, the second line says so.
	fake = stubClamAVDefinitionSystemd(t, map[string]clamAVDefinitionUnit{})
	stubClamAVDefinitionResolve(t, clamAVDefinitionStarting(), nil)
	runClamAVDefinitionAtStartup()
	if len(fake.lines) != 2 || fake.lines[1] != "ClamAV definitions (after the boot): checked once the boot had finished; nothing needed to change" {
		t.Fatalf("lines %v", fake.lines)
	}
}

// The wait is bounded, and any other refusal is one line without a wait;
// systemd ready at the start runs the check at once.
func TestClamAVDefinitionAgentStartWaitIsBounded(t *testing.T) {
	oldWindow, oldInterval := clamAVDefinitionBootWindow, clamAVDefinitionBootInterval
	t.Cleanup(func() { clamAVDefinitionBootWindow, clamAVDefinitionBootInterval = oldWindow, oldInterval })
	clamAVDefinitionBootWindow, clamAVDefinitionBootInterval = 10*time.Second, time.Second
	fake := stubClamAVDefinitionSystemd(t, clamAVDefinitionAfterReboot())
	calls := stubClamAVDefinitionResolve(t, clamAVDefinitionStarting())
	runClamAVDefinitionAtStartup()
	if *calls != 1+10 || fake.reads != 0 || len(fake.changes) != 0 || len(fake.lines) != 2 ||
		!strings.Contains(fake.lines[1], "ClamAV definitions (after the boot): systemd still reported the boot as starting after 10s") ||
		!strings.Contains(fake.lines[1], "checks again at the Agent's next start") {
		t.Fatalf("resolutions=%d reads=%d lines=%v", *calls, fake.reads, fake.lines)
	}
	fake = stubClamAVDefinitionSystemd(t, clamAVDefinitionAfterReboot())
	calls = stubClamAVDefinitionResolve(t, hostplatform.MarkUnsupported(errors.New("unsupported package manager \"zypper\"")))
	runClamAVDefinitionAtStartup()
	if *calls != 1 || fake.reads != 0 || len(fake.lines) != 1 ||
		!strings.Contains(fake.lines[0], "systemctl could not be resolved (unsupported package manager \"zypper\"); nothing was checked") {
		t.Fatalf("resolutions=%d lines=%v", *calls, fake.lines)
	}
	fake = stubClamAVDefinitionSystemd(t, clamAVDefinitionDebian())
	calls = stubClamAVDefinitionResolve(t, nil)
	runClamAVDefinitionAtStartup()
	if *calls != 1 || len(fake.lines) != 1 || !strings.Contains(fake.lines[0], "ClamAV definitions (the Agent's start): ") {
		t.Fatalf("resolutions=%d lines=%v", *calls, fake.lines)
	}
}

// D-024: the rule runs at the install and the Agent's start only, never
// from a status read.
func TestClamAVDefinitionTimerOnlyFromInstallAndStart(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	callers := map[string][]string{}
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") || file == "clamav_definition_timer.go" {
			continue
		}
		body, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for _, name := range []string{"settleClamAVDefinitionTimer(", "clamAVDefinitionTimerAfterInstall(", "settleClamAVDefinitionTimerAtStartup(",
			"runClamAVDefinitionAtStartup(", "restartClamAVFreshclamDaemon("} {
			if strings.Contains(string(body), name) {
				callers[file] = append(callers[file], name)
			}
		}
	}
	want := map[string][]string{
		"install_rpc.go": {"clamAVDefinitionTimerAfterInstall("},
		"main.go":        {"settleClamAVDefinitionTimerAtStartup("},
	}
	if !reflect.DeepEqual(callers, want) {
		t.Fatalf("callers %v, want %v", callers, want)
	}
}
