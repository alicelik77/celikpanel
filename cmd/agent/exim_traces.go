package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"sort"
	"strings"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/hostplatform"
)

// An install of Exim never runs over what an earlier Exim left (D-055 slice
// S2, fix round 1, S1). Measured on Debian 13 and Ubuntu 26.04: after apt's
// swap for a Postfix installed by hand, Exim's packages stay "rc" with their
// configuration, and systemd generates an exim4.service from exim4-base's
// init script. The package start guard holds only units that do not exist
// yet, so an install over that state would start Exim at once with the kept
// /etc/exim4 and /etc/default/exim4, which may be the owner's earlier
// configuration on every interface. Taking over an existing Exim is a later
// slice's work (S3); here the install refuses before apt, with what was
// found, who acts, the command and how to go on (D-024).
//
// Önceki bir Exim'in izi (paket, /etc/exim4 ya da exim4 birimi) varken Exim
// kurulmaz; kurulum apt'tan önce, ne bulunduğunu, kimin ne yapacağını ve
// nasıl devam edileceğini söyleyerek durur.

// errCodeInstallEarlierExim is the refusal's own code.
const errCodeInstallEarlierExim = "INSTALL_EARLIER_EXIM_PRESENT"

// eximTraceProbe is what the trace check reads.
type eximTraceProbe struct {
	// statuses: the dpkg Status of every package dpkg knows.
	statuses func() (map[string]string, error)
	// pathExists: something is at path (no link is followed).
	pathExists func(path string) (bool, error)
	// unitLoadState: exim4.service's LoadState ("not-found" when systemd
	// knows no such unit).
	unitLoadState func() (string, error)
}

// eximTraces lists what an earlier Exim left on this server, in a fixed
// order: its packages in any state but not installed, its configuration
// folder, its unit of any kind. An error is a reading that could not be
// made: nothing is claimed then.
func eximTraces(p eximTraceProbe) ([]string, error) {
	if p.statuses == nil || p.pathExists == nil || p.unitLoadState == nil {
		return nil, errors.New("the server cannot be read here")
	}
	statuses, err := p.statuses()
	if err != nil {
		return nil, fmt.Errorf("the package database could not be read: %w", err)
	}
	var traces []string
	var names []string
	for name := range statuses {
		if strings.HasPrefix(name, "exim4") {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	for _, name := range names {
		if _, _, state, ok := dpkgStatusFields(statuses[name]); ok && state == "not-installed" {
			continue
		}
		traces = append(traces, fmt.Sprintf("the package %s (%s)", name, statuses[name]))
	}
	exists, err := p.pathExists(core.EximConfigDir)
	if err != nil {
		return nil, fmt.Errorf("%s could not be looked at: %w", core.EximConfigDir, err)
	}
	if exists {
		traces = append(traces, "the folder "+core.EximConfigDir)
	}
	load, err := p.unitLoadState()
	if err != nil {
		return nil, fmt.Errorf("%s.service could not be read: %w", eximUnitName, err)
	}
	if load != "not-found" {
		traces = append(traces, fmt.Sprintf("the unit %s.service (%s)", eximUnitName, load))
	}
	return traces, nil
}

// hostEximTraceProbe reads this host (a variable for tests).
var hostEximTraceProbe = func(ctx context.Context, profile hostplatform.Profile, systemctl string) eximTraceProbe {
	return eximTraceProbe{
		statuses: func() (map[string]string, error) {
			return strictPackageStatuses(newStrictServiceStateProbe(profile), string(profile.PackageManager))
		},
		pathExists: func(path string) (bool, error) {
			_, err := os.Lstat(path)
			if errors.Is(err, fs.ErrNotExist) {
				return false, nil
			}
			return err == nil, err
		},
		unitLoadState: func() (string, error) {
			out, err := serviceMutationCommand(ctx, systemctl, "show", eximUnitName+".service", "--property=LoadState", "--value").Output()
			if err != nil {
				return "", err
			}
			load := strings.TrimSpace(string(out))
			if load == "" {
				return "", errors.New("systemd did not say its LoadState")
			}
			return load, nil
		},
	}
}

// eximOwnUnfinishedInstall: an earlier install of Exim by this Agent stopped
// with its units still held (the package start guard's marker). That state
// is the Agent's own and the install continues it; it is no earlier Exim.
var eximOwnUnfinishedInstall = func(systemctl string) (bool, error) {
	_, found, err := defaultPackageStartGuardOps(systemctl).readMarker(eximServiceID)
	return found, err
}

// eximInstallRefusal is the install's answer when Exim's traces were found
// or could not be read; "" lets the install go on.
func eximInstallRefusal(svc *core.ManagedService, traces []string, readErr error) string {
	command := "sudo " + core.OwnerRemovalCommand(svc, "apt")
	if readErr != nil {
		return fmt.Sprintf("Whether an earlier Exim is on this server could not be read (%v), so nothing was installed. "+
			"Who acts: the server's owner. Next: install Exim again here; if the same answer comes back, look with "+
			"`dpkg -l 'exim4*'`, `ls %s` and `systemctl status %s`.", readErr, core.EximConfigDir, eximUnitName)
	}
	if len(traces) == 0 {
		return ""
	}
	return fmt.Sprintf("An earlier Exim or its configuration is on this server (%s). This install does not take it over, "+
		"so nothing was installed and nothing was changed. Who acts: the server's owner. Next: remove it completely with "+
		"`%s` (it deletes %s and Exim's queue) and check that %s is gone; then install Exim again here.",
		strings.Join(traces, "; "), command, core.EximConfigDir, core.EximConfigDir)
}

// refuseInstallOverEarlierExim is the check itself, for Exim on Debian and
// Ubuntu, before anything is held or installed.
func refuseInstallOverEarlierExim(ctx context.Context, svc *core.ManagedService, profile hostplatform.Profile, systemctl string) string {
	own, err := eximOwnUnfinishedInstall(systemctl)
	if err != nil {
		return eximInstallRefusal(svc, nil, fmt.Errorf("the record of an unfinished install could not be read: %w", err))
	}
	if own {
		return ""
	}
	traces, err := eximTraces(hostEximTraceProbe(ctx, profile, systemctl))
	return eximInstallRefusal(svc, traces, err)
}
