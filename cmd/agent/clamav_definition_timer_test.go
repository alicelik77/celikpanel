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
)

// fakeClamAVDefinitionSystemd answers `systemctl show` from its units and
// applies disable --now and reset-failed to them, as systemd would.
type fakeClamAVDefinitionSystemd struct {
	units   map[string]clamAVDefinitionUnit
	reads   int
	changes [][]string
	lines   []string
	readErr error
	failOn  map[string]bool
}

func stubClamAVDefinitionSystemd(t *testing.T, units map[string]clamAVDefinitionUnit) *fakeClamAVDefinitionSystemd {
	t.Helper()
	fake := &fakeClamAVDefinitionSystemd{units: units, failOn: map[string]bool{}}
	oldRead, oldChange, oldLog := clamAVDefinitionRead, clamAVDefinitionChange, clamAVDefinitionLog
	t.Cleanup(func() { clamAVDefinitionRead, clamAVDefinitionChange, clamAVDefinitionLog = oldRead, oldChange, oldLog })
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
			blocks = append(blocks, fmt.Sprintf("Id=%s\nLoadState=%s\nActiveState=%s\nUnitFileState=%s\n", name, unit.load, unit.active, unit.file))
		}
		return []byte(strings.Join(blocks, "\n")), nil
	}
	clamAVDefinitionChange = func(_ context.Context, _ string, args ...string) ([]byte, error) {
		fake.changes = append(fake.changes, append([]string{}, args...))
		if fake.failOn[args[0]] {
			return []byte("Failed to " + args[0] + ": Access denied\n"), errors.New("exit status 1")
		}
		name := args[len(args)-1]
		unit := fake.units[name]
		switch args[0] {
		case "disable":
			unit.file, unit.active = "disabled", "inactive"
		case "reset-failed":
			unit.active = "inactive"
		}
		fake.units[name] = unit
		return nil, nil
	}
	clamAVDefinitionLog = func(format string, args ...any) {
		fake.lines = append(fake.lines, fmt.Sprintf(format, args...))
	}
	return fake
}

// The units as the owner's Debian 13 server had them: CelikPanel's ClamAV,
// the updater daemon enabled and running, the package's timer enabled and
// its one-shot failed.
func clamAVDefinitionDebian() map[string]clamAVDefinitionUnit {
	return map[string]clamAVDefinitionUnit{
		clamAVDaemonService:        {load: "loaded", file: "enabled", active: "active"},
		clamAVFreshclamDaemon:      {load: "loaded", file: "enabled", active: "active"},
		clamAVFreshclamOnceTimer:   {load: "loaded", file: "enabled", active: "active"},
		clamAVFreshclamOnceService: {load: "loaded", file: "static", active: "failed"},
	}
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

// The defect: the timer is disabled and stopped, the failed one-shot is
// reset, one journal line says so; the next start finds nothing to do.
func TestClamAVDefinitionTimerDisabledAndResetOnce(t *testing.T) {
	fake := stubClamAVDefinitionSystemd(t, clamAVDefinitionDebian())
	settleClamAVDefinitionTimer(context.Background(), "/usr/bin/systemctl", "the Agent's start")
	want := [][]string{{"disable", "--now", clamAVFreshclamOnceTimer}, {"reset-failed", clamAVFreshclamOnceService}}
	if !reflect.DeepEqual(fake.changes, want) {
		t.Fatalf("changes %v, want %v", fake.changes, want)
	}
	if len(fake.lines) != 1 {
		t.Fatalf("want one journal line, got %v", fake.lines)
	}
	for _, part := range []string{"the Agent's start", clamAVFreshclamOnceTimer + " was disabled and stopped",
		"the failed state of " + clamAVFreshclamOnceService + " was reset", "/var/log/clamav/freshclam.log", "no unit file was changed"} {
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

// D-022: the owner turned the daemon off and runs the daily one-shot; the
// timer stays as he set it, also when its one-shot failed. A masked daemon
// is turned off too.
func TestClamAVDefinitionTimerDaemonOffLeavesTheTimer(t *testing.T) {
	for _, daemon := range []clamAVDefinitionUnit{
		{load: "loaded", file: "disabled", active: "inactive"},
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
}

// Without CelikPanel's ClamAV (no clamav-daemon unit: only the updater
// package is there) nothing is done.
func TestClamAVDefinitionTimerNotCelikPanelsClamAV(t *testing.T) {
	units := clamAVDefinitionDebian()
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

// The timer already disabled, the one-shot still failed from the collision:
// only the failed state is reset.
func TestClamAVDefinitionTimerResetOnlyWhenTheTimerIsOff(t *testing.T) {
	units := clamAVDefinitionDebian()
	units[clamAVFreshclamOnceTimer] = clamAVDefinitionUnit{load: "loaded", file: "disabled", active: "inactive"}
	fake := stubClamAVDefinitionSystemd(t, units)
	clamAVDefinitionTimerAfterInstall(context.Background(), "clamav", "/usr/bin/systemctl")
	if want := [][]string{{"reset-failed", clamAVFreshclamOnceService}}; !reflect.DeepEqual(fake.changes, want) {
		t.Fatalf("changes %v, want %v", fake.changes, want)
	}
	if len(fake.lines) != 1 || !strings.Contains(fake.lines[0], "(install)") || strings.Contains(fake.lines[0], "was disabled") {
		t.Fatalf("lines %v", fake.lines)
	}
	// A masked timer is the owner's: not enabled, nothing to disable.
	units = clamAVDefinitionDebian()
	units[clamAVFreshclamOnceTimer] = clamAVDefinitionUnit{load: "masked", file: "masked", active: "inactive"}
	units[clamAVFreshclamOnceService] = clamAVDefinitionUnit{load: "loaded", file: "static", active: "inactive"}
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
	if len(fake.changes) != 2 || len(fake.lines) != 1 {
		t.Fatalf("changes=%v lines=%v", fake.changes, fake.lines)
	}
	for _, part := range []string{clamAVFreshclamOnceTimer + " could not be disabled (exit status 1: Failed to disable: Access denied)",
		"could not be reset", "tries again at the Agent's next start"} {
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
		for _, name := range []string{"settleClamAVDefinitionTimer(", "clamAVDefinitionTimerAfterInstall(", "settleClamAVDefinitionTimerAtStartup("} {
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
