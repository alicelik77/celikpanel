package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"slices"
	"strings"
	"testing"
)

// heldMailHost is a server where a cut-off installation was finished: the
// program is installed, its units are masked and the marker names them.
func heldMailHost(t *testing.T, service string) *fakeStartGuardHost {
	t.Helper()
	host := newFakeStartGuardHost()
	units := packageStartGuardUnits[service]
	for _, unit := range units {
		host.installed[unit], host.masked[unit] = true, true
	}
	raw, err := json.Marshal(packageStartGuardMarker{Version: packageStartGuardMarkerVersion, Service: service, Units: units})
	if err != nil {
		t.Fatal(err)
	}
	host.marker = raw
	return host
}

// Real-system check of 26 December 2026, finding 2. The order is the point:
// the program accepts its settings, the units are released, the unit is
// turned on, and only then may anything start it.
func TestTheMailSetupOpensAHeldProgramOnlyAfterItsSettingsAreAccepted(t *testing.T) {
	for _, program := range []heldMailProgram{heldPostfix, heldDovecot} {
		host := heldMailHost(t, program.service)
		run := func(name string, args ...string) ([]byte, error) {
			host.events = append(host.events, "check "+strings.Join(append([]string{name}, args...), " "))
			for _, unit := range packageStartGuardUnits[program.service] {
				if !host.masked[unit] {
					t.Errorf("%s: %s was released before the settings were checked", program.service, unit)
				}
			}
			return nil, nil
		}
		enable := func(systemctl, unit string) error {
			if systemctl != "/usr/bin/systemctl" || host.marker != nil || host.masked[unit] || host.active[unit] {
				t.Errorf("%s turned on too early: marker=%t masked=%t active=%t", unit, host.marker != nil, host.masked[unit], host.active[unit])
			}
			host.events = append(host.events, "enable "+unit)
			return nil
		}
		if err := openHeldMailProgram(context.Background(), host.ops(), program, run, enable); err != nil {
			t.Fatalf("%s: %v", program.service, err)
		}
		want := []string{"check " + strings.Join(program.check, " ")}
		for _, unit := range packageStartGuardUnits[program.service] {
			want = append(want, "unmask "+unit)
		}
		want = append(want, "marker removed", "enable "+program.unit)
		if !slices.Equal(host.events, want) {
			t.Fatalf("%s order = %q\nwant %q", program.service, host.events, want)
		}
	}
}

func TestAHeldProgramThatRefusesItsSettingsStaysHeld(t *testing.T) {
	host := heldMailHost(t, "dovecot")
	err := openHeldMailProgram(context.Background(), host.ops(), heldDovecot,
		func(string, ...string) ([]byte, error) {
			return []byte("doveconf: Fatal: Error in configuration file"), errors.New("exit status 89")
		},
		func(string, string) error { t.Error("the unit was turned on"); return nil })
	if err == nil || !strings.Contains(err.Error(), "stays stopped") || !strings.Contains(err.Error(), "Error in configuration file") {
		t.Fatalf("refused settings = %v", err)
	}
	if host.marker == nil || !host.masked["dovecot.service"] || !host.masked["dovecot.socket"] || len(host.events) != 0 {
		t.Fatalf("the guard was touched: marker=%t masked=%v events=%v", host.marker != nil, host.masked, host.events)
	}
}

func TestAReleaseThatCannotBeProvenKeepsTheGuard(t *testing.T) {
	host := heldMailHost(t, "dovecot")
	host.failUnmsk = "dovecot.socket"
	err := openHeldMailProgram(context.Background(), host.ops(), heldDovecot,
		func(string, ...string) ([]byte, error) { return nil, nil },
		func(string, string) error { t.Error("the unit was turned on"); return nil })
	if err == nil || host.marker == nil {
		t.Fatalf("release = %v, marker kept = %t", err, host.marker != nil)
	}
}

func TestAMailProgramWithoutAGuardIsLeftToItsOrdinaryRestart(t *testing.T) {
	host := newFakeStartGuardHost()
	refuse := func(string, ...string) ([]byte, error) { t.Error("a check ran"); return nil, nil }
	if err := openHeldMailProgram(context.Background(), host.ops(), heldPostfix, refuse, nil); err != nil || len(host.calls) != 0 {
		t.Fatalf("without a guard: %v, calls %v", err, host.calls)
	}
}

// Both programs are opened before the mail setup starts or restarts them, and
// after both were configured.
func TestTheMailSetupOpensEachGuardBeforeItsStart(t *testing.T) {
	source, err := os.ReadFile("mail_stack_rpc.go")
	if err != nil {
		t.Fatal(err)
	}
	body := string(source)
	body = body[strings.Index(body, "func (a *Agent) ConfigureMailStack("):]
	previous := -1
	for _, marker := range []string{
		"configurePostfixVirtual(ctx)", "configureDovecotVirtual()",
		"openHeldMailProgramOnHost(ctx, heldPostfix)", "applyPostfixVerified(",
		"openHeldMailProgramOnHost(ctx, heldDovecot)", "applyDovecotVerified(",
	} {
		at := strings.Index(body, marker)
		if at <= previous {
			t.Fatalf("%q is missing or out of order", marker)
		}
		previous = at
	}
}
