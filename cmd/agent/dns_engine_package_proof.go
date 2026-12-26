package main

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/alicelik/celikpanel/internal/hostcmd"
	"github.com/alicelik/celikpanel/internal/hostplatform"
)

type dnsPackageProofRunner func(context.Context, string, ...string) ([]byte, error)

type dnsPackageProofExitStatus interface {
	ExitCode() int
}

// unfinishedDNSPackageError is the proof's third state: the package is neither
// installed nor not installed, because the run that was installing it was cut
// off. It is an error for every caller, so each of them refuses as before; what
// it adds is the reason the server's owner can act on ("Finish").
//
// Yarım kalmış paket üçüncü bir durumdur: kurulu da değildir, kurulu değil de
// değildir. Her çağıran için hatadır; yalnız nedeni ve çözümü adıyla söyler.
type unfinishedDNSPackageError struct {
	packageName string
	status      string
	repair      hostcmd.PackageRepair
}

func (unfinished *unfinishedDNSPackageError) Error() string {
	return fmt.Sprintf("the installation of %s on this server is unfinished (dpkg: %s)", unfinished.packageName, unfinished.status)
}

func (unfinished *unfinishedDNSPackageError) OperatorSentence() string {
	return unfinished.repair.Sentence()
}

// unfinishedDNSPackage reads a dpkg Status by the inventory's own rule
// (packageInventory.dpkgUnfinished); nil for every other answer.
func unfinishedDNSPackage(packageName, status string) *unfinishedDNSPackageError {
	want, _, state, ok := dpkgStatusFields(status)
	if !ok || !dpkgWantWords[want] || !slices.Contains(dpkgStateWords, state) {
		return nil
	}
	row := packageInventory{dpkg: []dpkgInventoryRow{{binary: packageName, status: status}}}
	marked := row.dpkgReinstall()
	if len(row.dpkgUnfinished()) == 0 {
		return nil
	}
	return &unfinishedDNSPackageError{
		packageName: packageName, status: status,
		repair: hostcmd.PackageRepair{Interrupted: len(marked) == 0}.With(marked),
	}
}

func exactDNSEnginePackageInstalled(
	ctx context.Context,
	profile hostplatform.Profile,
	packageName string,
) (bool, error) {
	if ctx == nil || !validPackageName(packageName) {
		return false, errors.New("invalid DNS package proof")
	}
	executable, err := executableForProfile(
		profile, string(profile.PackageManager),
		map[hostplatform.PackageManager]string{
			hostplatform.PackageManagerAPT:    "dpkg-query",
			hostplatform.PackageManagerPacman: "pacman",
		}[profile.PackageManager],
	)
	if err != nil {
		return false, err
	}
	return exactDNSEnginePackageInstalledWithRunner(
		ctx, profile, executable, packageName,
		func(commandCtx context.Context, name string, args ...string) ([]byte, error) {
			command := serviceMutationCommand(commandCtx, name, args...)
			command.Env = bindSafeAPTCommandEnvironment()
			return command.CombinedOutputLimited(64 << 10)
		},
	)
}

func exactDNSEnginePackageInstalledWithRunner(
	ctx context.Context,
	profile hostplatform.Profile,
	executable, packageName string,
	runner dnsPackageProofRunner,
) (bool, error) {
	if ctx == nil || executable == "" || !validPackageName(packageName) ||
		runner == nil {
		return false, errors.New("invalid DNS package command proof")
	}
	switch profile.PackageManager {
	case hostplatform.PackageManagerAPT:
		output, err := runner(
			ctx, executable, "-W", "-f", "${Status}", "--", packageName,
		)
		if err == nil {
			if string(output) != "install ok installed" {
				if unfinished := unfinishedDNSPackage(packageName, string(output)); unfinished != nil {
					return false, unfinished
				}
				return false, errors.New("dpkg-query returned a non-canonical package status")
			}
			return true, nil
		}
		if ctx.Err() != nil {
			return false, fmt.Errorf("inspect APT DNS package %s: %w", packageName, ctx.Err())
		}
		missing := fmt.Sprintf(
			"dpkg-query: no packages found matching %s\n", packageName,
		)
		exitStatus, exactExitStatus := err.(dnsPackageProofExitStatus)
		if exactExitStatus && exitStatus.ExitCode() == 1 &&
			string(output) == missing {
			return false, nil
		}
		return false, fmt.Errorf("inspect APT DNS package %s: %w", packageName, err)
	case hostplatform.PackageManagerPacman:
		output, err := runner(ctx, executable, "-Q", "--", packageName)
		if err == nil {
			line := strings.TrimSuffix(string(output), "\n")
			fields := strings.Split(line, " ")
			if len(fields) != 2 || fields[0] != packageName ||
				fields[1] == "" || strings.ContainsAny(fields[1], "\x00\r\n\t ") {
				return false, errors.New("pacman returned a non-canonical package status")
			}
			return true, nil
		}
		if ctx.Err() != nil {
			return false, fmt.Errorf("inspect pacman DNS package %s: %w", packageName, ctx.Err())
		}
		missing := "error: package '" + packageName + "' was not found\n"
		exitStatus, exactExitStatus := err.(dnsPackageProofExitStatus)
		if exactExitStatus && exitStatus.ExitCode() == 1 &&
			string(output) == missing {
			return false, nil
		}
		return false, fmt.Errorf("inspect pacman DNS package %s: %w", packageName, err)
	default:
		return false, errors.New("DNS package proof is unsupported on this package manager")
	}
}
