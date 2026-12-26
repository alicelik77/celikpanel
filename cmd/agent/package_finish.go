package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/alicelik/celikpanel/internal/hostcmd"
	"github.com/alicelik/celikpanel/internal/hostplatform"
	"github.com/alicelik/celikpanel/internal/transport"
)

// Finishing a package installation that was cut off (owner's decision of
// 26 December 2026: a button beside the command the screens show). This file
// is the package manager's place for that one role (D-056): the feature asks
// "finish what is unfinished", and only here does it become apt's and dpkg's
// work. A family without it answers "unsupported" and the button is not
// offered.
//
//   - What is unfinished is read here, never taken from a request: once for
//     the window (reads only), and again right before the work.
//   - `dpkg --configure -a` first. Only what then still carries dpkg's
//     "reinstreq" flag is installed again, those packages and no other: a
//     simulation comes first, and a removal or a change of any other package
//     stops the work before it starts.
//   - Existing settings files are kept, nothing is asked on a terminal, and
//     the run is the ordinary tracked one (package_manager_run.go): it is not
//     stopped by a clock.
//   - A program that was never set up is held stopped (package_finish_hold.go).
//   - dpkg is asked again at the end. Finished, still unfinished and not known
//     are three answers.
//
// Every step starts from what dpkg says, so a run that was itself cut off is
// continued by pressing the button again.
//
// Yarıda kesilen paket kurulumunu tamamlama. Neyin yarım olduğu burada okunur;
// önce dpkg --configure -a, sonra yalnız gerekenler yeniden kurulur; başka
// paket kaldırılacak ya da değişecekse iş başlamadan durur. Sonuç dpkg'ye
// yeniden sorulur.

// unfinishedPackages is one reading of what dpkg left undone.
type unfinishedPackages struct {
	names     []string
	reinstall []string
	// interrupted: dpkg's journal holds entries, apt's own test for "dpkg was
	// interrupted". It may be the only thing left (no package named).
	interrupted bool
}

func (state unfinishedPackages) any() bool { return state.interrupted || len(state.names) > 0 }

// dpkgUpdatesDir is dpkg's journal; apt refuses while it holds a file named
// with digits only. Variable for tests.
var dpkgUpdatesDir = "/var/lib/dpkg/updates"

func dpkgJournalLeft() (bool, error) {
	entries, err := os.ReadDir(dpkgUpdatesDir)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("read dpkg's journal: %w", err)
	}
	for _, entry := range entries {
		if strings.Trim(entry.Name(), "0123456789") == "" {
			return true, nil
		}
	}
	return false, nil
}

// readUnfinishedPackages reads dpkg's list again, past the cache.
func readUnfinishedPackages(ctx context.Context, profile hostplatform.Profile) (unfinishedPackages, error) {
	invalidateHostInventory()
	inventory, err := readPackageInventory(ctx, profile)
	if err != nil {
		return unfinishedPackages{}, err
	}
	if len(inventory.dpkg) == 0 {
		// A Debian system always has packages: an empty list is no answer.
		return unfinishedPackages{}, errors.New("the package database answered with an empty list")
	}
	interrupted, err := dpkgJournalLeft()
	if err != nil {
		return unfinishedPackages{}, err
	}
	return unfinishedPackages{
		names: inventory.dpkgUnfinished(), reinstall: inventory.dpkgReinstall(), interrupted: interrupted,
	}, nil
}

// dpkgAuditOther are `dpkg --audit`'s sections about the database's own files
// and names, which no unfinished installation causes.
var dpkgAuditOther = []string{"md5sums", "list control file", "architecture"}

// unfinishedInDpkgAudit reads the packages of every other section of
// `dpkg --audit` (LC_ALL=C): a paragraph, then one indented line per package.
func unfinishedInDpkgAudit(out string) []string {
	var names []string
	heading, listing := "", false
	for _, line := range strings.Split(out, "\n") {
		if strings.TrimSpace(line) == "" {
			heading, listing = "", false
			continue
		}
		if !strings.HasPrefix(line, " ") {
			if listing {
				heading, listing = "", false
			}
			heading += " " + strings.TrimSpace(line)
			continue
		}
		listing = true
		if slices.ContainsFunc(dpkgAuditOther, func(word string) bool { return strings.Contains(heading, word) }) {
			continue
		}
		if name := strings.Fields(line)[0]; !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	return names
}

// aptReinstallArgs installs exactly these packages again from the server's own
// sources. The options stand before the names; the simulation is the same list
// behind "-s".
func aptReinstallArgs(packages []string) []string {
	return append([]string{"install", "-y", "--no-install-recommends", "--no-remove", "--reinstall",
		"-o", "Dpkg::Options::=--force-confdef", "-o", "Dpkg::Options::=--force-confold"}, packages...)
}

// dpkgConfigureArgs finishes every package that only waits for its
// configuration, keeping existing settings files.
func dpkgConfigureArgs() []string {
	return []string{"--force-confdef", "--force-confold", "--configure", "-a"}
}

// aptPackageFinisher holds what the work asks of the host; tests replace it.
type aptPackageFinisher struct {
	read      func(context.Context) (unfinishedPackages, error)
	audit     func(context.Context) (string, error)
	busy      func() (bool, error)
	holder    func() *transport.PackageManagerHolder
	preflight func(context.Context) error
	hold      func(context.Context, []string) (packageFinishHold, error)
	configure func(context.Context, []string) ([]byte, error)
	refresh   func(context.Context, time.Duration)
	simulate  func(context.Context, []string) (aptSimulation, error)
	reinstall func(context.Context, []string) ([]byte, error)
}

func hostAptPackageFinisher(profile hostplatform.Profile) (aptPackageFinisher, error) {
	const family = "apt"
	aptGet, err := executableForProfile(profile, family, "apt-get")
	if err != nil {
		return aptPackageFinisher{}, err
	}
	dpkgQuery, err := executableForProfile(profile, family, "dpkg-query")
	if err != nil {
		return aptPackageFinisher{}, err
	}
	systemctl, err := executableForProfile(profile, family, "systemctl")
	if err != nil {
		return aptPackageFinisher{}, err
	}
	dpkg, err := firstTrustedExecutable([]string{"/usr/bin/dpkg"}, "dpkg")
	if err != nil {
		return aptPackageFinisher{}, err
	}
	query := func(ctx context.Context, executable string, args ...string) (string, error) {
		bounded, cancel := context.WithTimeout(ctx, packageVersionQueryTimeout)
		defer cancel()
		out, err := packageVersionQuery(bounded, executable, args...)
		return string(out), err
	}
	return aptPackageFinisher{
		read:      func(ctx context.Context) (unfinishedPackages, error) { return readUnfinishedPackages(ctx, profile) },
		audit:     func(ctx context.Context) (string, error) { return query(ctx, dpkg, "--audit") },
		busy:      packageManagerAdmissionBusy,
		holder:    func() *transport.PackageManagerHolder { return packageManagerHolderProbe() },
		preflight: packageStatOverridePreflight,
		hold: func(ctx context.Context, names []string) (packageFinishHold, error) {
			return beginPackageFinishHold(ctx, defaultPackageStartGuardOps(systemctl), names, func(ctx context.Context, names []string) (string, error) {
				return query(ctx, dpkgQuery, append([]string{"-W", `-f=${binary:Package}\t${Config-Version}\t${Status}\n`}, names...)...)
			})
		},
		configure: func(ctx context.Context, names []string) ([]byte, error) {
			return runServiceMutationCombinedOutputEnv(ctx, aptInstallEnv(os.Environ(), names), dpkg, dpkgConfigureArgs()...)
		},
		refresh: func(ctx context.Context, maxAge time.Duration) {
			refreshAptListsIfStaleWithExecutable(ctx, maxAge, aptGet)
		},
		simulate: func(ctx context.Context, names []string) (aptSimulation, error) {
			return runAptSimulation(ctx, runPackageSimulationCommand, aptGet, aptReinstallArgs(names))
		},
		reinstall: func(ctx context.Context, names []string) ([]byte, error) {
			return runServiceMutationCombinedOutputEnv(ctx, aptInstallEnv(os.Environ(), names), aptGet, aptReinstallArgs(names)...)
		},
	}, nil
}

// aptPackageName is the name apt prints for a package of this machine's own
// architecture: without ":arch".
func aptPackageName(name string) string {
	return strings.TrimSuffix(name, ":"+runtime.GOARCH)
}

// beyondNamed lists what a simulation would touch besides the named packages.
func beyondNamed(sim aptSimulation, names []string) (removes, changes []string) {
	named := map[string]bool{}
	for _, name := range names {
		named[aptPackageName(name)] = true
	}
	for _, name := range sim.Installed {
		if !named[aptPackageName(name)] {
			changes = append(changes, name)
		}
	}
	return sim.Removed, changes
}

// packageFinishReason is one bounded line: a refusal the Agent wrote for the
// server's owner whole (it holds the command to run), otherwise the package
// manager's own reason.
func packageFinishReason(out []byte, cause error) string {
	if sentence := operatorSentenceOf(cause); sentence != "" {
		return hostcmd.Bounded(sentence, 600)
	}
	if reason := hostcmd.PackageManagerReason(out, hostcmd.PackageManagerReasonLimit); reason != "" {
		return reason
	}
	if cause == nil {
		return ""
	}
	return hostcmd.Bounded(causeLine(cause), hostcmd.PackageManagerReasonLimit)
}

// finish does the work. The caller holds packageOperationMu.
func (f aptPackageFinisher) finish(ctx context.Context) transport.FinishPackagesResponse {
	resp := transport.FinishPackagesResponse{Packages: []string{}, Remaining: []string{}}
	stop := func(outcome, reason string) transport.FinishPackagesResponse {
		resp.Outcome, resp.Reason = outcome, reason
		return resp
	}
	// Before anything changed: every refusal here leaves the server as it is.
	busy, err := f.busy()
	if err != nil {
		return stop(transport.FinishPackagesNotStarted, packageFinishReason(nil, err))
	}
	if busy {
		resp.Holder = f.holder()
		return stop(transport.FinishPackagesBusy, "")
	}
	before, err := f.read(ctx)
	if err != nil {
		return stop(transport.FinishPackagesNotStarted, packageFinishReason(nil, err))
	}
	if !before.any() {
		return stop(transport.FinishPackagesNothing, "")
	}
	resp.Packages = append(resp.Packages, before.names...)
	resp.Remaining = append(resp.Remaining, before.names...)
	if err := f.preflight(ctx); err != nil {
		return stop(transport.FinishPackagesNotStarted, packageFinishReason(nil, err))
	}
	hold, err := f.hold(ctx, before.names)
	if err != nil {
		log.Printf("finish packages: a program could not be held stopped, nothing was started: %v", err)
		return stop(transport.FinishPackagesNotStarted, packageFinishReason(nil, err))
	}
	resp.Held = hold.services

	reason := f.work(ctx, before, &resp)
	if err := hold.end(ctx); err != nil {
		// Its program stays masked: closed, and said in the log.
		log.Printf("finish packages: the units held for this work could not be put back: %v", err)
		if reason == "" {
			reason = packageFinishReason(nil, err)
		}
	}

	// The answer is dpkg's own, asked again also when the operation's lease
	// ended meanwhile: this only reads.
	asked := context.WithoutCancel(ctx)
	after, err := f.read(asked)
	if err != nil {
		resp.Remaining = []string{}
		return stop(transport.FinishPackagesUnknown, packageFinishReason(nil, err))
	}
	audit, err := f.audit(asked)
	if err != nil {
		resp.Remaining = []string{}
		return stop(transport.FinishPackagesUnknown, packageFinishReason(nil, err))
	}
	resp.Remaining = append([]string{}, after.names...)
	for _, name := range unfinishedInDpkgAudit(audit) {
		if !slices.ContainsFunc(resp.Remaining, func(known string) bool { return packageBaseName(known) == packageBaseName(name) }) {
			resp.Remaining = append(resp.Remaining, name)
		}
	}
	switch {
	case !after.interrupted && len(resp.Remaining) == 0:
		return stop(transport.FinishPackagesFinished, "")
	case len(resp.Removes) > 0 || len(resp.Changes) > 0:
		return stop(transport.FinishPackagesNeedsMore, "")
	}
	return stop(transport.FinishPackagesUnfinished, reason)
}

// work runs the package manager and returns the reason it gave when it
// refused. What the server looks like afterwards is not decided here.
func (f aptPackageFinisher) work(ctx context.Context, before unfinishedPackages, resp *transport.FinishPackagesResponse) string {
	out, err := f.configure(ctx, before.names)
	reason := ""
	if err != nil {
		log.Printf("finish packages: dpkg --configure -a: %v: %s", err, lastLines(string(out), 12))
		reason = packageFinishReason(out, err)
	}
	state, readErr := f.read(ctx)
	if readErr != nil {
		log.Printf("finish packages: the package database could not be read after dpkg --configure -a: %v", readErr)
		return packageFinishReason(nil, readErr)
	}
	if len(state.reinstall) == 0 {
		return reason
	}
	names := state.reinstall
	for _, name := range names {
		if !validRemovalTarget(name) {
			return "the package database names an invalid package"
		}
	}
	f.refresh(ctx, time.Hour)
	for attempt := 0; ; attempt++ {
		sim, err := f.simulate(ctx, names)
		if err != nil {
			log.Printf("finish packages: %v", err)
			return packageFinishReason([]byte(err.Error()), err)
		}
		if resp.Removes, resp.Changes = beyondNamed(sim, names); len(resp.Removes) > 0 || len(resp.Changes) > 0 {
			return ""
		}
		out, err := f.reinstall(ctx, names)
		if err == nil {
			return ""
		}
		log.Printf("finish packages: installing %s again: %v: %s", strings.Join(names, ", "), err, lastLines(string(out), 12))
		// As in every install: the mirror no longer has the file the lists
		// name. The lists are read again and the same work is tried once more.
		if attempt > 0 || !strings.Contains(string(out), "404") {
			return packageFinishReason(out, err)
		}
		f.refresh(ctx, 0)
	}
}

// unfinishedPackagesNow answers the window's question. It changes nothing and
// waits for nothing.
func unfinishedPackagesNow(ctx context.Context) transport.UnfinishedPackagesResponse {
	resp := transport.UnfinishedPackagesResponse{State: transport.UnfinishedPackagesUnknown, Packages: []string{}, Reinstall: []string{}}
	profile, err := packageVersionHostProfile()
	if err != nil {
		log.Printf("unfinished packages: %v", err)
		return resp
	}
	if profile.PackageManager != hostplatform.PackageManagerAPT {
		resp.State = transport.UnfinishedPackagesUnsupported
		return resp
	}
	busy, err := packageManagerAdmissionBusy()
	if err != nil {
		log.Printf("unfinished packages: %v", err)
		return resp
	}
	if busy {
		resp.State, resp.Holder = transport.UnfinishedPackagesBusy, packageManagerHolderProbe()
		return resp
	}
	state, err := readUnfinishedPackages(ctx, profile)
	if err != nil {
		log.Printf("unfinished packages: %v", err)
		return resp
	}
	resp.State = transport.UnfinishedPackagesNone
	if state.any() {
		resp.State = transport.UnfinishedPackagesFound
		resp.Packages = append(resp.Packages, state.names...)
		resp.Reinstall = append(resp.Reinstall, state.reinstall...)
	}
	return resp
}

// UnfinishedPackagesV1 says, by reading only, what the package manager left
// undone. It takes no argument.
func (a *Agent) UnfinishedPackagesV1(_ *transport.Empty, resp *transport.UnfinishedPackagesResponse) error {
	*resp = unfinishedPackagesNow(context.Background())
	return nil
}

const (
	packageFinishJobKind   = "package_finish"
	packageFinishJobTarget = "packages"
)

// finishPackagesOnHost is one finishing run on this host, one package change
// at a time with every other of the Agent.
var finishPackagesOnHost = func(ctx context.Context) transport.FinishPackagesResponse {
	packageOperationMu.Lock()
	defer packageOperationMu.Unlock()
	refused := func(outcome string, err error) transport.FinishPackagesResponse {
		return transport.FinishPackagesResponse{Outcome: outcome, Packages: []string{}, Remaining: []string{}, Reason: packageFinishReason(nil, err)}
	}
	profile, err := hostProfileForChange(ctx)
	if err != nil {
		return refused(transport.FinishPackagesNotStarted, err)
	}
	if profile.PackageManager != hostplatform.PackageManagerAPT {
		return refused(transport.FinishPackagesUnsupported, nil)
	}
	finisher, err := hostAptPackageFinisher(profile)
	if err != nil {
		return refused(transport.FinishPackagesNotStarted, err)
	}
	return finisher.finish(ctx)
}

// FinishPackagesV1 finishes what the package manager left undone, in its own
// job. The request names nothing: the Agent reads what is unfinished.
func (a *Agent) FinishPackagesV1(req *transport.FinishPackagesRequest, resp *transport.FinishPackagesResponse) error {
	*resp = transport.FinishPackagesResponse{Outcome: transport.FinishPackagesNotStarted, Packages: []string{}, Remaining: []string{}}
	if req == nil {
		resp.Reason = "missing request"
		return nil
	}
	ctx, finishStep, err := a.requiredServiceMutationStep(
		req.ServiceMutationBinding,
		newServiceMutationStepClaim(serviceMutationStepFinishPackages, packageFinishJobTarget, "", "finish"),
	)
	if err != nil {
		resp.Reason = packageFinishReason(nil, err)
		return nil
	}
	defer finishStep()
	*resp = finishPackagesOnHost(ctx)
	return nil
}
