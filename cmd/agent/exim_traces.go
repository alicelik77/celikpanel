package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"regexp"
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
	// unitPaths: the file systemd loads exim4.service from and the file it
	// was generated from ("" when systemd names none). Nil, or a read that
	// fails: where the unit comes from is not known, and the next action
	// says how to find it.
	unitPaths func() (fragment, source string, err error)
}

// eximTrace is one thing an earlier Exim left.
type eximTrace struct {
	// kind: "package", "folder" or "unit".
	kind string
	// name: the package, the folder or the unit.
	name string
	// state: the package's dpkg Status or the unit's LoadState.
	state string
	// from: for a unit, the file systemd reads it from (its source when
	// it was generated), when that is known and a plain path.
	from string
}

func (t eximTrace) text() string {
	switch t.kind {
	case "package":
		return fmt.Sprintf("the package %s (%s)", t.name, t.state)
	case "folder":
		return "the folder " + t.name
	}
	if t.from != "" {
		return fmt.Sprintf("the unit %s (%s, from %s)", t.name, t.state, t.from)
	}
	return fmt.Sprintf("the unit %s (%s)", t.name, t.state)
}

// eximTracePackage and eximTracePath keep what a host names to the plain
// shapes a command line can carry; anything else is not put in a command.
var (
	eximTracePackage = regexp.MustCompile(`^exim4[a-z0-9.+-]{0,60}$`)
	eximTracePath    = regexp.MustCompile(`^/[A-Za-z0-9._@+-]+(/[A-Za-z0-9._@+-]+){0,8}$`)
)

// eximTraces lists what an earlier Exim left on this server, in a fixed
// order: its packages in any state but not installed, its configuration
// folder, its unit of any kind. An error is a reading that could not be
// made: nothing is claimed then.
func eximTraces(p eximTraceProbe) ([]eximTrace, error) {
	if p.statuses == nil || p.pathExists == nil || p.unitLoadState == nil {
		return nil, errors.New("the server cannot be read here")
	}
	statuses, err := p.statuses()
	if err != nil {
		return nil, fmt.Errorf("the package database could not be read: %w", err)
	}
	var traces []eximTrace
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
		traces = append(traces, eximTrace{kind: "package", name: name, state: statuses[name]})
	}
	exists, err := p.pathExists(core.EximConfigDir)
	if err != nil {
		return nil, fmt.Errorf("%s could not be looked at: %w", core.EximConfigDir, err)
	}
	if exists {
		traces = append(traces, eximTrace{kind: "folder", name: core.EximConfigDir})
	}
	load, err := p.unitLoadState()
	if err != nil {
		return nil, fmt.Errorf("%s.service could not be read: %w", eximUnitName, err)
	}
	if load != "not-found" {
		unit := eximTrace{kind: "unit", name: eximUnitName + ".service", state: load}
		if p.unitPaths != nil {
			if fragment, source, err := p.unitPaths(); err == nil {
				from := source
				if from == "" {
					from = fragment
				}
				if eximTracePath.MatchString(from) && !strings.Contains(from, "..") && !strings.HasPrefix(from, "/run/systemd/generator") {
					unit.from = from
				}
			}
		}
		traces = append(traces, unit)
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
		unitPaths: func() (string, string, error) {
			out, err := serviceMutationCommand(ctx, systemctl, "show", eximUnitName+".service", "--property=FragmentPath", "--property=SourcePath").Output()
			if err != nil {
				return "", "", err
			}
			var fragment, source string
			for _, line := range strings.Split(string(out), "\n") {
				if value, ok := strings.CutPrefix(line, "FragmentPath="); ok {
					fragment = strings.TrimSpace(value)
				} else if value, ok := strings.CutPrefix(line, "SourcePath="); ok {
					source = strings.TrimSpace(value)
				}
			}
			return fragment, source, nil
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

// eximInitScript is exim4-base's start script, from which systemd
// generates exim4.service when no unit file is installed.
const eximInitScript = "/etc/init.d/exim4"

// eximTraceActions are the owner's next actions for what was found, one for
// each kind of trace, each one that really removes it (review R4: a purge
// alone leaves a bare /etc/exim4 or a unit no package owns). They are the
// owner's own commands; the panel runs none of them.
// Bulunan her iz için sahibin onu gerçekten kaldıran sonraki adımı.
func eximTraceActions(traces []eximTrace) []string {
	var packages []string
	folder := false
	var unit *eximTrace
	for i := range traces {
		switch traces[i].kind {
		case "package":
			if eximTracePackage.MatchString(traces[i].name) {
				packages = append(packages, traces[i].name)
			}
		case "folder":
			folder = true
		case "unit":
			unit = &traces[i]
		}
	}
	var actions []string
	if len(packages) > 0 {
		actions = append(actions, fmt.Sprintf("remove its packages completely with `sudo apt-get purge %s` (this deletes their configuration files "+
			"and the start script %s; the files of any message still waiting in Exim's queue stay in %s, never delivered, until you delete them)",
			strings.Join(packages, " "), eximInitScript, core.EximQueueDir))
	} else if len(traces) > 0 && traces[0].kind == "package" {
		actions = append(actions, "remove its packages completely with the package manager (`dpkg -l 'exim4*'` lists them)")
	}
	if folder {
		if len(packages) > 0 {
			actions = append(actions, fmt.Sprintf("if %s is still there after that (a purge leaves the files no package owns), move it out of the way with `sudo mv %s /root/exim4-earlier`",
				core.EximConfigDir, core.EximConfigDir))
		} else {
			actions = append(actions, fmt.Sprintf("no package owns %s any more: move it out of the way with `sudo mv %s /root/exim4-earlier`", core.EximConfigDir, core.EximConfigDir))
		}
	}
	if unit != nil {
		switch {
		case unit.state == "masked":
			actions = append(actions, fmt.Sprintf("unmask the unit with `sudo systemctl unmask %s`", unit.name))
		case unit.from == eximInitScript && len(packages) > 0:
			// exim4-base's start script goes with the purge above, and the
			// unit systemd made from it with the script.
		case unit.from != "":
			actions = append(actions, fmt.Sprintf("move the file %s is read from out of the way with `sudo mv %s /root/`, then run `sudo systemctl daemon-reload`",
				unit.name, unit.from))
		default:
			actions = append(actions, fmt.Sprintf("find the file %s is read from with `systemctl cat %s`, move it out of the way, then run `sudo systemctl daemon-reload`",
				unit.name, unit.name))
		}
	}
	return actions
}

// eximInstallRefusal is the install's answer when Exim's traces were found
// or could not be read; "" lets the install go on.
func eximInstallRefusal(svc *core.ManagedService, traces []eximTrace, readErr error) string {
	if readErr != nil {
		return fmt.Sprintf("Whether an earlier Exim is on this server could not be read (%v), so nothing was installed. "+
			"Who acts: the server's owner. Next: install Exim again here; if the same answer comes back, look with "+
			"`dpkg -l 'exim4*'`, `ls %s` and `systemctl status %s`.", readErr, core.EximConfigDir, eximUnitName)
	}
	if len(traces) == 0 {
		return ""
	}
	found := make([]string, 0, len(traces))
	for _, trace := range traces {
		found = append(found, trace.text())
	}
	actions := eximTraceActions(traces)
	steps := make([]string, 0, len(actions))
	for i, action := range actions {
		steps = append(steps, fmt.Sprintf("%d. %s", i+1, action))
	}
	return fmt.Sprintf("An earlier Exim or its configuration is on this server (%s). This install does not take it over, "+
		"so nothing was installed and nothing was changed. Who acts: the server's owner. Next: %s; then install Exim again here, "+
		"which checks the server again.", strings.Join(found, "; "), strings.Join(steps, "; "))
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
