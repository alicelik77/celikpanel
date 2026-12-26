package main

import (
	"context"
	"fmt"
)

// Postfix and Dovecot whose installation was cut off stay held: the start
// guard masks their units, so the distribution's own settings cannot serve
// (package_start_guard.go). The button that finishes unfinished packages
// keeps that guard, and the mail setup configures both programs whichever of
// them it was asked for. It met a held Dovecot, restarted it, was refused by
// the guard, and the setup could not go on (real-system check of 26 December
// 2026, finding 2).
//
// The mail setup is what an ordinary installation starts them with, so it is
// what opens the guard, in that order: the settings are written, the program
// itself accepts them, the units are unmasked and proven stopped and the
// marker removed (the installation's own release), the unit is turned on for
// the next boot, and only then is the program started and verified. A setting
// the program refuses leaves the guard as it is.
//
// Kurulumu yarıda kalan Postfix ya da Dovecot koruma altında kalır; korumayı
// posta kurulumu açar: ayarlar yazılır, program bunları kabul eder, sonra
// koruma kaldırılır ve program başlatılıp doğrulanır.

type heldMailProgram struct {
	service, unit string
	check         []string
}

var (
	heldPostfix = heldMailProgram{service: "postfix", unit: "postfix.service", check: []string{"postfix", "check"}}
	heldDovecot = heldMailProgram{service: "dovecot", unit: "dovecot.service", check: []string{"doveconf", "-n"}}
)

// openHeldMailProgram opens the start guard of a program whose settings are in
// place. Without a guard it does nothing. enable turns the unit on without
// starting it.
func openHeldMailProgram(
	ctx context.Context,
	ops packageStartGuardOps,
	program heldMailProgram,
	run mailServiceRunner,
	enable func(systemctl, unit string) error,
) error {
	guard, err := resumePackageStartGuard(ops, program.service)
	if err != nil || !guard.held() {
		return err
	}
	if out, err := run(program.check[0], program.check[1:]...); err != nil {
		return fmt.Errorf("its settings were not accepted, so it stays stopped: %w",
			mailServiceFailure(program.service, mailServiceStageCheck, out, err))
	}
	if err := guard.release(ctx); err != nil {
		return fmt.Errorf("its units could not be released: %w; %s", err, guard.heldNotice())
	}
	if err := enable(ops.systemctl, program.unit); err != nil {
		return fmt.Errorf("it could not be turned on for the next start of the server: %w", err)
	}
	return nil
}

// openHeldMailProgramOnHost is openHeldMailProgram for this server. The
// verified systemctl is looked up only when a guard stands.
func openHeldMailProgramOnHost(ctx context.Context, program heldMailProgram) error {
	marked, err := packageStartGuardStands(program.service)
	if err != nil || !marked {
		return err
	}
	profile, err := hostProfileForChange(ctx)
	if err != nil {
		return err
	}
	systemctl, err := executableForProfile(profile, string(profile.PackageManager), "systemctl")
	if err != nil {
		return err
	}
	return openHeldMailProgram(ctx, defaultPackageStartGuardOps(systemctl), program, mailServiceLeaseRunner(ctx),
		func(systemctl, unit string) error {
			return enableServiceForMutationWithExecutable(ctx, systemctl, unit, false)
		})
}

// packageStartGuardStands reads whether an installation left its guard.
func packageStartGuardStands(service string) (bool, error) {
	_, found, err := readSecureServiceMutationLedger(packageStartGuardMarkerPath(service), 4096)
	if err != nil {
		return false, fmt.Errorf("read the package start guard of %s: %w", service, err)
	}
	return found, nil
}
