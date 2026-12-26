package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
)

// A package's own script starts its daemon as soon as the package is
// configured, with the distribution's settings. An install by CelikPanel holds
// those daemons stopped until its own settings are in place
// (package_start_guard.go, bind_install_guard.go, dns_engine_pdns_install.go).
// Finishing a cut-off installation is the same moment, so it takes the same
// care, for the same programs:
//
//   - only a program that was never set up (dpkg knows no configured version of
//     the package) and does not run now is held; one that ran before, or runs
//     now, is the owner's and is left to its package. A missing package that
//     the work installs was never set up either;
//   - mail, FTP: the units stay masked and the install's own marker names them,
//     so installing the component is what continues and opens it;
//   - DNS: the units are masked for the time of the work and are left stopped
//     and turned off, which is where the DNS server's installation begins.
//
// Hiç ayarlanmamış bir programın kendi paketi onu dağıtımın ayarlarıyla açamaz:
// panelin kendi kurulumundaki koruma burada da geçerlidir.

type packageFinishGuard struct {
	service string
	// daemon is the package that brings the program itself.
	daemon   string
	packages []string
}

// packageFinishGuarded are the packages whose configuration can start a held
// program. A name ending in "-" stands for every package that begins with it.
var packageFinishGuarded = []packageFinishGuard{
	{"postfix", "postfix", []string{"postfix"}},
	{"dovecot", "dovecot-core", []string{"dovecot-"}},
	{"vsftpd", "vsftpd", []string{"vsftpd"}},
	{"exim", "exim4-daemon-", []string{"exim4", "exim4-base", "exim4-config", "exim4-daemon-"}},
	{"bind", "bind9", []string{"bind9"}},
	{"pdns", "pdns-server", []string{"pdns-server", "pdns-backend-"}},
}

var packageFinishDNSUnits = map[string][]string{"bind": bindInstallUnitNames, "pdns": pdnsInstallUnitNames}

// packageFinishHold is what is held for one run.
type packageFinishHold struct {
	// services stay held after the run (their marker stands).
	services []string
	// dns are put back at the end of the run.
	dns []*bindPackageInstallGuard
	// setUp are the programs whose own package was unfinished and had been set
	// up before: they are the owner's.
	setUp []string
}

// neverConfigured reads `${binary:Package}\t${Config-Version}\t${Status}` rows:
// dpkg writes Config-Version while a package that was configured before is
// unfinished. A package that only waits for a trigger was configured, and dpkg
// writes none for it.
func neverConfigured(out string, names []string) ([]string, error) {
	rows := map[string][2]string{}
	for _, line := range strings.Split(out, "\n") {
		if fields := strings.Split(strings.TrimRight(line, "\r"), "\t"); len(fields) == 3 {
			rows[fields[0]] = [2]string{fields[1], fields[2]}
		}
	}
	var fresh []string
	for _, name := range names {
		row, found := rows[name]
		if !found {
			return nil, fmt.Errorf("the package database did not answer for %s", name)
		}
		_, _, state, ok := dpkgStatusFields(row[1])
		if !ok {
			return nil, fmt.Errorf("the package database gave no state for %s", name)
		}
		if row[0] == "" && !strings.HasPrefix(state, "triggers-") {
			fresh = append(fresh, name)
		}
	}
	return fresh, nil
}

// beginPackageFinishHold holds the programs of the unfinished packages. An
// error means nothing may be started; what was held is put back.
func beginPackageFinishHold(
	ctx context.Context,
	ops packageStartGuardOps,
	names []string,
	configured func(context.Context, []string) (string, error),
) (packageFinishHold, error) {
	var hold packageFinishHold
	asked := guardedForPackageFinish(names)
	if len(asked) == 0 {
		return hold, nil
	}
	if configured == nil {
		return hold, errors.New("invalid package start guard")
	}
	out, err := configured(ctx, asked)
	if err != nil {
		return hold, fmt.Errorf("read which packages were set up before: %w", err)
	}
	fresh, err := neverConfigured(out, asked)
	if err != nil {
		return hold, err
	}
	hold.setUp = programsOf(asked, fresh)
	if err := hold.add(ctx, ops, fresh); err != nil {
		return packageFinishHold{}, errors.Join(err, hold.end(ctx))
	}
	return hold, nil
}

func packageFinishGuards(name string, patterns ...string) bool {
	return slices.ContainsFunc(patterns, func(pattern string) bool {
		return name == pattern || (strings.HasSuffix(pattern, "-") && strings.HasPrefix(name, pattern))
	})
}

// programsOf are the held programs whose own package is among names, those in
// except left out.
func programsOf(names, except []string) []string {
	var services []string
	for _, name := range names {
		for _, guarded := range packageFinishGuarded {
			if packageFinishGuards(packageBaseName(name), guarded.daemon) && !slices.Contains(except, name) {
				services = append(services, guarded.service)
			}
		}
	}
	return services
}

// guardedForPackageFinish are those of the packages that can start a held program.
func guardedForPackageFinish(names []string) []string {
	var asked []string
	for _, name := range names {
		if slices.ContainsFunc(packageFinishGuarded, func(guarded packageFinishGuard) bool {
			return packageFinishGuards(packageBaseName(name), guarded.packages...)
		}) {
			asked = append(asked, name)
		}
	}
	return asked
}

// addMissing holds, before apt runs, the programs among the packages it
// installs in addition (dovecot-core arrives that way). before is what dpkg
// said when the run began: a program that was there and set up is the owner's,
// also when it is stopped now, and a new part of it changes nothing about that.
func (hold *packageFinishHold) addMissing(ctx context.Context, ops packageStartGuardOps, added []string, before unfinishedPackages) error {
	owners := append(programsOf(before.present, before.names), hold.setUp...)
	return hold.add(ctx, ops, slices.DeleteFunc(slices.Clone(added), func(name string) bool {
		return slices.ContainsFunc(packageFinishGuarded, func(guarded packageFinishGuard) bool {
			return packageFinishGuards(packageBaseName(name), guarded.packages...) && slices.Contains(owners, guarded.service)
		})
	}))
}

// add holds the programs of packages that were never set up. One this run
// already holds is not held a second time: its units are the same, and an
// install's own marker is read and kept.
func (hold *packageFinishHold) add(ctx context.Context, ops packageStartGuardOps, fresh []string) error {
	if len(guardedForPackageFinish(fresh)) == 0 {
		return nil
	}
	if !ops.valid() {
		return errors.New("invalid package start guard")
	}
	for _, guarded := range packageFinishGuarded {
		if slices.Contains(hold.services, guarded.service) ||
			!slices.ContainsFunc(fresh, func(name string) bool { return packageFinishGuards(packageBaseName(name), guarded.packages...) }) {
			continue
		}
		var held bool
		var err error
		if units, dns := packageFinishDNSUnits[guarded.service]; dns {
			err = hold.holdDNS(ctx, ops, units)
		} else if held, err = holdForPackageFinish(ctx, ops, guarded.service); held {
			hold.services = append(hold.services, guarded.service)
		}
		if err != nil {
			return fmt.Errorf("keep %s stopped: %w", guarded.service, err)
		}
	}
	return nil
}

// holdForPackageFinish masks the units an install of this component holds and
// names them in its marker. held is false when the program runs.
func holdForPackageFinish(ctx context.Context, ops packageStartGuardOps, service string) (held bool, err error) {
	guard, err := resumePackageStartGuard(ops, service)
	if err != nil {
		return false, err
	}
	if guard == nil {
		guard = &packageStartGuard{ops: ops, service: service}
	}
	began := len(guard.units) == 0
	var add []string
	for _, unit := range packageStartGuardUnits[service] {
		state, err := guard.inspect(ctx, unit)
		if err != nil {
			return false, fmt.Errorf("inspect %s: %w", unit, err)
		}
		if state.activeState != "inactive" && state.activeState != "failed" {
			return false, nil
		}
		// A mask that is not in the marker is the owner's.
		if state.loadState != "masked" && !slices.Contains(guard.units, unit) {
			add = append(add, unit)
		}
	}
	units := append(slices.Clone(guard.units), add...)
	if len(units) == 0 {
		return false, nil
	}
	if len(add) > 0 {
		raw, err := json.Marshal(packageStartGuardMarker{Version: packageStartGuardMarkerVersion, Service: service, Units: units})
		if err != nil {
			return false, err
		}
		if err := ops.writeMarker(service, raw); err != nil {
			return false, fmt.Errorf("record the package start guard of %s: %w", service, err)
		}
	}
	guard.units = units
	for _, unit := range units {
		if err = guard.mask(ctx, unit); err == nil {
			err = guard.ensureStopped(ctx, unit)
		}
		if err != nil {
			if began {
				err = errors.Join(err, guard.releaseAfterFailure(ctx))
			}
			return false, err
		}
	}
	return true, nil
}

// holdDNS masks the DNS units that are not masked yet.
func (hold *packageFinishHold) holdDNS(ctx context.Context, ops packageStartGuardOps, units []string) error {
	guardOps := bindInstallGuardOps{verifyMaskParent: ops.verifyMaskParent, runSystemd: ops.runSystemd, recoveryContext: ops.recoveryContext}
	probe := &bindPackageInstallGuard{systemctl: ops.systemctl, ops: guardOps}
	var open []string
	for _, unit := range units {
		state, err := probe.inspect(ctx, unit)
		if err != nil {
			return fmt.Errorf("inspect %s: %w", unit, err)
		}
		if state.active() {
			return nil
		}
		if state.masked() {
			continue
		}
		if state.activeState == "failed" {
			if err := probe.ensureStopped(ctx, unit); err != nil {
				return err
			}
		}
		open = append(open, unit)
	}
	if len(open) == 0 {
		return nil
	}
	guard, err := beginDNSPackageInstallGuard(ctx, ops.systemctl, open, guardOps, nil)
	if err != nil {
		return err
	}
	// It was never set up, so what it goes back to is "not there yet": without
	// the mask, stopped and turned off, whatever its package turned on.
	for i := range guard.before {
		guard.before[i] = bindInstallUnitState{name: guard.before[i].name, loadState: "not-found", activeState: "inactive"}
	}
	hold.dns = append(hold.dns, guard)
	return nil
}

// end puts back what is held only for the time of the work.
func (hold packageFinishHold) end(ctx context.Context) error {
	var errs []error
	for _, guard := range hold.dns {
		if err := restoreBINDPackageInstallGuard(ctx, guard); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}
