package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/hostcmd"
	"github.com/alicelik/celikpanel/internal/hostplatform"
	"github.com/alicelik/celikpanel/internal/transport"
)

// A removal never removes anything it did not name (alpha.104, after the
// owner's Frankfurt incident of 2026-10-23). Removing PHP-FPM 8.4 ran
// `apt-get purge -y --auto-remove php8.4-fpm php8.4-cli php8.4-common …` and
// APT, without asking, also purged phpmyadmin, the distribution's php-*
// meta packages, dbconfig-common and about 35 libraries: everything that
// depended on the purged packages. The dialog had promised only that sites
// would be checked.
//
// The package manager's own simulation now decides what a removal takes,
// before anything changes. The expected set is:
//
//   - the requested packages;
//   - packages of the same runtime version that cannot work without it
//     (named "<version>-…", e.g. php8.4-readline next to php8.4-common, or
//     postgresql-17-… next to postgresql-17), even when APT removes them as
//     reverse dependencies;
//   - automatically installed packages that become unused only because of
//     this removal (APT's own autoremove answer after the removal, minus what
//     was already autoremovable before it, which is left alone).
//
// Anything else the simulation would remove refuses the removal with the
// names and nothing changes: a package of another catalogue component (or,
// for one version, the component's own distribution package such as the
// php-fpm meta package, which means this version is the system default), any
// other reverse dependency (a package that depends on what is removed, such
// as phpmyadmin or php-mysql), or anything the simulation would install.
// The real removal names the exact final list: it runs with the same
// arguments that were simulated last, under the same package lock, after a
// second simulation immediately before it confirms the same set.
//
// Bir kaldırma adını söylemediği hiçbir şeyi kaldırmaz. Paket yöneticisinin
// kendi benzetimi karar verir; beklenen küme dışındaki her şey kaldırmayı
// değişiklik yapmadan reddeder.

const (
	removalReasonComponent         = "component"
	removalReasonReverseDependency = "reverse_dependency"
	removalReasonWouldInstall      = "would_install"

	errCodeRemovalWouldRemoveOthers = "REMOVAL_WOULD_REMOVE_OTHERS"
	// REMOVAL_WOULD_INSTALL (the fix of 19 December 2026): the package
	// manager would install packages to keep installed ones that need what
	// is removed (Collateral: the "would_install" items, each with
	// NeededBy); a removal never installs anything, so nothing was changed.
	// Removals it would also take are in Collateral too.
	errCodeRemovalWouldInstall     = "REMOVAL_WOULD_INSTALL"
	errCodeRemovalSimulationFailed = "REMOVAL_SIMULATION_FAILED"
	errCodeRemovalPlanChanged      = "REMOVAL_PLAN_CHANGED"
	errCodeRemovalToolsBound       = "REMOVAL_TOOLS_BOUND"
	// REMOVAL_NOT_CONFIRMABLE: the request named, as confirmed, a package
	// this removal never takes along (not in the Agent's own list for it).
	errCodeRemovalNotConfirmable = "REMOVAL_NOT_CONFIRMABLE"
)

// packageRemovalSimulationBound bounds every single simulation command.
const packageRemovalSimulationBound = 2 * time.Minute

// packageRemovalCollateralCap bounds the names a refusal carries.
const packageRemovalCollateralCap = 64

type packageRemovalRequest struct {
	// Packages are the packages the caller names for removal.
	Packages []string
	// VersionPrefixes name runtime versions being removed ("php8.4",
	// "postgresql-17"): packages named "<prefix>-…" belong to them.
	VersionPrefixes []string
	// ProtectedComponent returns the catalogue component a package belongs
	// to when it must never be removed as a side effect, or "".
	ProtectedComponent func(string) string
	// KeepData (alpha.107, D-038 §8): a database engine is removed with
	// apt's "remove", never "purge", until purging is proven to keep the
	// clusters and databases: its data and configuration stay on disk.
	KeepData bool
	// Confirmable (the ruling on the first setup's removal of Exim, 19
	// December 2026) are the packages outside the named set that this
	// removal may take, and only when the package manager removes them
	// because they depend on what is removed: set by the Agent from its own
	// compiled list for the removal (eximRemovalConfirmable), never from a
	// request or the Panel. Empty for every other removal.
	// Confirmed are those the owner's confirmation named, checked against
	// Confirmable by the Agent (confirmedRemovals). The removal runs only
	// when the plan and both re-checks take exactly Confirmed with it.
	// Confirmable: Agent'ın kendi listesinden, sahibin onayıyla birlikte
	// gidebilecek paketler; Confirmed: onayın adını söyledikleri.
	Confirmable []string
	Confirmed   []string
	// ConfirmableInstalled (the fix of 19 December 2026 for Exim installed
	// the usual way) are those of Confirmable the caller found installed: the
	// simulations and the real purge name them with Packages, so the package
	// manager removes them rather than install another program to keep them
	// (Ubuntu 26.04 would install postfix and ssl-cert to keep bsd-mailx).
	// They are still taken only when Confirmed names them: a plan that takes
	// one without that confirmation is refused (confirmationRefusal). A name
	// not in Confirmable is never named.
	// ConfirmableInstalled: Confirmable'ın kurulu olanları; purge'de adıyla
	// geçer, yine yalnız onayla gider.
	ConfirmableInstalled []string
}

// namedConfirmable are the request's ConfirmableInstalled that are on its
// Confirmable list, valid and not already among the requested packages.
func (r packageRemovalRequest) namedConfirmable(requested map[string]bool) []string {
	var out []string
	for _, name := range r.ConfirmableInstalled {
		if !slices.Contains(r.Confirmable, name) || !validPackageName(name) || requested[name] || slices.Contains(out, name) {
			continue
		}
		out = append(out, name)
	}
	return out
}

func (r packageRemovalRequest) confirmable(name string) bool {
	return slices.Contains(r.Confirmable, packageBaseName(name))
}

type packageRemovalPlan struct {
	Family    string
	KeepData  bool
	Requested []string
	// Remove is the exact final list passed to the package manager.
	Remove []string
	// Confirmable are the request's Confirmable packages the simulation
	// removes with it (they are in Remove too); the removal refuses unless
	// they are exactly the request's Confirmed.
	Confirmable []string
	// Collateral is what the simulation would remove (or install) outside
	// the expected set; a non-empty list refuses the removal.
	Collateral []transport.PackageRemovalCollateral
	// LeftAlone are packages that were already autoremovable before this
	// removal; they are not touched.
	LeftAlone []string
}

// packageRemovalRefusal is a typed refusal before (or, for a changed plan,
// right before) the package mutation.
type packageRemovalRefusal struct {
	Code       string
	Message    string
	Collateral []transport.PackageRemovalCollateral
	BoundTools []string
	// Details name the cause where neither list above does.
	Details []string
	// AfterStop: the answer changed after the units were stopped; they were
	// started again unless RestartFailed says why not.
	AfterStop     bool
	RestartFailed string
}

// removalHooks are the caller's steps around the real removal: stop the
// units first, and start them again when the removal is refused after they
// were stopped.
// removalHooks, gerçek kaldırmanın çevresindeki adımlardır.
type removalHooks struct {
	stop    func() error
	restart func() error
}

func (h removalHooks) runStop() error {
	if h.stop == nil {
		return nil
	}
	return h.stop()
}

func (h removalHooks) runRestart() error {
	if h.restart == nil {
		return nil
	}
	return h.restart()
}

func (r *packageRemovalRefusal) Error() string { return r.Message }

type packageSimulationRunner func(ctx context.Context, env []string, name string, args ...string) ([]byte, error)

var runPackageSimulationCommand packageSimulationRunner = runServiceMutationCombinedOutputEnv

func packageCommandEnv() []string {
	return append(os.Environ(), "LC_ALL=C", "LANG=C", "DEBIAN_FRONTEND=noninteractive")
}

// aptSimulation is what one `apt-get -s` run says it would do.
type aptSimulation struct {
	Removed   []string
	Installed []string
	// Upgrades (alpha.107) are the Inst lines of packages already installed:
	// "Inst name [old] (new …)".
	Upgrades map[string]aptUpgrade
	// Versions are every Inst line's new version and its archives, new
	// installs and upgrades alike (From is empty for a new install).
	Versions map[string]aptUpgrade
	// KeptBy (the fix of 19 December 2026) are the installed packages APT's
	// simulation shows broken at one of its steps and that it neither
	// removes nor installs: the packages whose dependencies the change
	// breaks and which stay, so whatever it installs is installed for them
	// (Ubuntu 26.04 purging Exim: "Inst postfix ... [exim4-base:amd64 ]"
	// after "Purg exim4-config [...] [exim4-base:amd64 bsd-mailx:amd64 ]":
	// bsd-mailx). Base names, valid package names only, in APT's order.
	// KeptBy: benzetimin bir adımında bozuk gösterdiği, kaldırmadığı ve
	// kurmadığı kurulu paketler; kurulacaklar onlar için kurulur.
	KeptBy []string
}

// aptBrokenAtStep reads the packages APT's simulation prints as broken after
// a step: a trailing " [name:arch name:arch ]" group, each name followed by a
// space (apt's pkgSimulate::ShortBreaks). A version in brackets ("[1.0-1]")
// never ends with a space, so it is never read as one.
func aptBrokenAtStep(line string) []string {
	if !strings.HasSuffix(line, " ]") {
		return nil
	}
	open := strings.LastIndex(line, " [")
	if open < 0 {
		return nil
	}
	var names []string
	for _, field := range strings.Fields(line[open+2 : len(line)-1]) {
		if name := packageBaseName(field); validPackageName(name) {
			names = append(names, name)
		}
	}
	return names
}

// aptUpgrade is one installed package's version now and after, and the
// archives APT names for the new version (empty when it named none).
type aptUpgrade struct {
	From, To string
	Origins  []aptOrigin
}

// aptOrigin is one archive APT names for a version: the Release file's
// Origin and the archive (suite) it belongs to.
type aptOrigin struct {
	Origin, Suite string
}

// aptInstOrigins reads the archives of an Inst line's new version: APT prints
// "(<version> <origin>:[<release>/]<archive>[, …] [<arch>])", for example
// "(5.40.1-6+deb13u1 Debian:13.1/stable, Debian-Security:13/stable-security
// [amd64])" or "(8.5.1-1+0~20251121 deb.sury.org:trixie [amd64])". Nothing it cannot read is guessed: no archives come back.
func aptInstOrigins(line, version string) []aptOrigin {
	open := strings.IndexByte(line, '(')
	if open < 0 {
		return nil
	}
	end := strings.IndexByte(line[open:], ')')
	if end < 0 {
		return nil
	}
	inner := strings.TrimSpace(line[open+1 : open+end])
	rest, ok := strings.CutPrefix(inner, version+" ")
	if !ok {
		return nil
	}
	if arch := strings.LastIndex(rest, " ["); arch >= 0 && strings.HasSuffix(rest, "]") {
		rest = rest[:arch]
	}
	var origins []aptOrigin
	for _, part := range strings.Split(rest, ", ") {
		origin, release, ok := strings.Cut(strings.TrimSpace(part), ":")
		if !ok || origin == "" {
			return nil
		}
		// "<release version>/<archive>", or only "<archive>" when the
		// Release file has no Version (a vendor repository's often has none).
		suite := release[strings.LastIndexByte(release, '/')+1:]
		if suite == "" {
			return nil
		}
		origins = append(origins, aptOrigin{Origin: origin, Suite: suite})
	}
	return origins
}

// parseAptSimulation reads APT's simulation lines: "Purg name [version]",
// "Remv name [version]" and "Inst name …". Everything else (notes, the
// summary, "Conf" lines that follow an Inst) is ignored.
func parseAptSimulation(out []byte) aptSimulation {
	var sim aptSimulation
	seen := map[string]bool{}
	var broken []string
	for _, line := range strings.Split(string(out), "\n") {
		fields := strings.Fields(strings.TrimSpace(line))
		if len(fields) < 2 {
			continue
		}
		switch fields[0] {
		case "Purg", "Remv", "Inst", "Conf":
			broken = append(broken, aptBrokenAtStep(strings.TrimSpace(line))...)
		}
		switch fields[0] {
		case "Purg", "Remv":
			if !seen["r:"+fields[1]] {
				seen["r:"+fields[1]] = true
				sim.Removed = append(sim.Removed, fields[1])
			}
		case "Inst":
			if !seen["i:"+fields[1]] {
				seen["i:"+fields[1]] = true
				sim.Installed = append(sim.Installed, fields[1])
				if len(fields) >= 3 {
					version := fields[2]
					if strings.HasPrefix(version, "[") && len(fields) >= 4 {
						version = fields[3]
					}
					version = strings.TrimPrefix(version, "(")
					if sim.Versions == nil {
						sim.Versions = map[string]aptUpgrade{}
					}
					sim.Versions[fields[1]] = aptUpgrade{To: version, Origins: aptInstOrigins(line, version)}
				}
				if len(fields) >= 4 && strings.HasPrefix(fields[2], "[") && strings.HasSuffix(fields[2], "]") && strings.HasPrefix(fields[3], "(") {
					if sim.Upgrades == nil {
						sim.Upgrades = map[string]aptUpgrade{}
					}
					to := strings.TrimPrefix(fields[3], "(")
					sim.Upgrades[fields[1]] = aptUpgrade{
						From:    strings.TrimSuffix(strings.TrimPrefix(fields[2], "["), "]"),
						To:      to,
						Origins: aptInstOrigins(line, to),
					}
				}
			}
		}
	}
	changed := map[string]bool{}
	for _, name := range append(append([]string{}, sim.Removed...), sim.Installed...) {
		changed[packageBaseName(name)] = true
	}
	for _, name := range broken {
		if !changed[name] && !slices.Contains(sim.KeptBy, name) {
			sim.KeptBy = append(sim.KeptBy, name)
		}
	}
	return sim
}

// validRemovalTarget accepts a package name, optionally qualified with an
// architecture as APT prints foreign-architecture packages ("libc6:i386").
func validRemovalTarget(name string) bool {
	base, arch, qualified := strings.Cut(name, ":")
	if !validPackageName(base) {
		return false
	}
	if !qualified {
		return true
	}
	if arch == "" || len(arch) > 32 {
		return false
	}
	for _, r := range arch {
		if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-') {
			return false
		}
	}
	return true
}

func packageBaseName(name string) string {
	base, _, _ := strings.Cut(name, ":")
	return base
}

func aptSimulateArgs(args []string) []string {
	return append([]string{"-s"}, args...)
}

// aptFinalRemovalArgs is the one argument list of the real removal; its
// simulation is the same list behind "-s".
func aptFinalRemovalArgs(packages []string) []string {
	return aptFinalRemovalArgsFor(packages, false)
}

// aptRemovalVerb is "purge", or "remove" for a removal that keeps the data
// (alpha.107: a database engine).
func aptRemovalVerb(keepData bool) string {
	if keepData {
		return "remove"
	}
	return "purge"
}

func aptFinalRemovalArgsFor(packages []string, keepData bool) []string {
	return append([]string{aptRemovalVerb(keepData), "-y", "-o", "APT::Get::AutomaticRemove=false"}, packages...)
}

func runAptSimulation(ctx context.Context, run packageSimulationRunner, aptGet string, args []string) (aptSimulation, error) {
	simCtx, cancel := context.WithTimeout(ctx, packageRemovalSimulationBound)
	defer cancel()
	out, err := run(simCtx, packageCommandEnv(), aptGet, aptSimulateArgs(args)...)
	if err != nil {
		code, packages := classifyAptFailure(string(out), simCtx.Err() != nil)
		message := fmt.Sprintf("APT simulation failed: %v: %s", err, firstLine(lastLines(string(out), 3)))
		// Beta-1 lab (17 Dec 2026): apt's last line ("held broken packages")
		// names nothing; the packages it could not meet are said too, so an
		// install refused over a vendor library not on the repository's list
		// names that library.
		// Karşılanamayan bağımlılıklar da adıyla söylenir.
		if code == aptFailureUnmetDependencies && len(packages) > 0 {
			message += " Unmet dependencies: " + strings.Join(packages, ", ") + "."
		}
		return aptSimulation{}, &aptSimulationError{
			message:  message,
			Code:     code,
			Packages: packages,
			repair:   hostcmd.ReadPackageRepair(string(out)),
		}
	}
	return parseAptSimulation(out), nil
}

// Why a simulation failed, as a stable code the screen can say (alpha.121,
// D-024: the install preview said "could not be checked" with no reason).
// Only these codes and package names leave the Agent, never apt's text.
// Benzetimin neden başarısız olduğu, kararlı bir kodla.
const (
	aptFailureUnmetDependencies = "unmet_dependencies"
	aptFailurePackageNotFound   = "package_not_found"
	aptFailurePackageManager    = "package_manager_busy"
	aptFailureTimedOut          = "timed_out"
	aptFailureOther             = "other"
	aptFailurePackageCap        = 8
)

// aptSimulationError is a failed simulation with its classified cause; its
// text is the one the Agent always gave.
type aptSimulationError struct {
	message  string
	Code     string
	Packages []string
	// repair is set when apt refuses even to simulate until an installation
	// that was cut off is finished. It is read from apt's whole answer: apt 3
	// prints further lines after the one that says it.
	repair hostcmd.PackageRepair
}

func (e *aptSimulationError) Error() string {
	if e.repair.Needed() {
		// The Panel reads the state and the command out of this sentence.
		return e.message + "\n" + e.repair.Sentence()
	}
	return e.message
}

func (e *aptSimulationError) OperatorSentence() string { return e.repair.Sentence() }

// classifyAptFailure reads apt's output: the packages whose dependencies it
// could not meet, the packages (or versions) it could not find, or the lock
// another program holds. The packages are valid package names only, at most
// aptFailurePackageCap, in apt's order.
func classifyAptFailure(out string, timedOut bool) (string, []string) {
	var unmet, missing []string
	seen := map[string]bool{}
	add := func(list *[]string, name string) {
		name = strings.Trim(strings.TrimSpace(name), "'\"‘’")
		if colon := strings.Index(name, ":"); colon > 0 {
			name = name[:colon]
		}
		if !validPackageName(name) || seen[name] || len(*list) >= aptFailurePackageCap {
			return
		}
		seen[name] = true
		*list = append(*list, name)
	}
	busy := false
	inUnmet := false
	for _, raw := range strings.Split(out, "\n") {
		line := strings.TrimSpace(raw)
		switch {
		case strings.HasPrefix(line, "The following packages have unmet dependencies"):
			inUnmet = true
			continue
		case strings.HasPrefix(line, "E: Unable to locate package "):
			add(&missing, strings.TrimPrefix(line, "E: Unable to locate package "))
		case strings.HasPrefix(line, "E: Package '") && strings.Contains(line, "has no installation candidate"):
			add(&missing, strings.SplitN(strings.TrimPrefix(line, "E: Package '"), "'", 2)[0])
		case strings.HasPrefix(line, "E: Version '") && strings.Contains(line, "' was not found"):
			if _, rest, ok := strings.Cut(line, "' for '"); ok {
				add(&missing, strings.SplitN(rest, "'", 2)[0])
			}
		case strings.Contains(line, "Could not get lock") || strings.Contains(line, "Unable to acquire the dpkg frontend lock") || strings.Contains(line, "Unable to lock directory"):
			busy = true
		}
		if !inUnmet {
			continue
		}
		if line == "" || strings.HasPrefix(line, "E:") {
			inUnmet = false
			continue
		}
		// " postgresql-18 : Depends: libpq5 (>= 17~~) but 16.15 is to be installed"
		// "                 Depends: postgresql-common (>= 275~) but …"
		for _, field := range []string{"PreDepends:", "Pre-Depends:", "Depends:", "Breaks:", "Conflicts:"} {
			if _, rest, ok := strings.Cut(line, field); ok {
				name := strings.Fields(strings.TrimSpace(rest))
				if len(name) > 0 {
					add(&unmet, name[0])
				}
				break
			}
		}
	}
	switch {
	case timedOut:
		return aptFailureTimedOut, nil
	case busy:
		return aptFailurePackageManager, nil
	case len(missing) > 0:
		return aptFailurePackageNotFound, missing
	case len(unmet) > 0:
		return aptFailureUnmetDependencies, unmet
	}
	return aptFailureOther, nil
}

func lastLines(text string, n int) string {
	lines := strings.Split(strings.TrimSpace(text), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	for i := len(lines) - 1; i >= 0; i-- {
		if strings.TrimSpace(lines[i]) != "" && (strings.HasPrefix(lines[i], "E:") || strings.HasPrefix(lines[i], "error")) {
			return lines[i]
		}
	}
	return strings.Join(lines, " ")
}

func (r packageRemovalRequest) belongsToRemovedVersion(name string) bool {
	base := packageBaseName(name)
	for _, prefix := range r.VersionPrefixes {
		if prefix != "" && strings.HasPrefix(base, prefix+"-") {
			return true
		}
	}
	return false
}

func (r packageRemovalRequest) protectedComponent(name string) string {
	if r.ProtectedComponent == nil {
		return ""
	}
	return r.ProtectedComponent(packageBaseName(name))
}

func validateRemovalRequest(request packageRemovalRequest) error {
	if len(request.Packages) == 0 {
		return fmt.Errorf("no packages to remove")
	}
	for _, p := range request.Packages {
		if !validPackageName(p) {
			return fmt.Errorf("invalid package name: %q", p)
		}
	}
	return nil
}

// planAptRemoval asks APT what removing request.Packages would do and
// classifies every package against the expected set.
func planAptRemoval(ctx context.Context, run packageSimulationRunner, aptGet string, request packageRemovalRequest) (packageRemovalPlan, error) {
	if err := validateRemovalRequest(request); err != nil {
		return packageRemovalPlan{}, err
	}
	requested := uniquePackageNames(request.Packages)
	plan := packageRemovalPlan{Family: "apt", Requested: requested, KeepData: request.KeepData}
	verb := aptRemovalVerb(request.KeepData)
	isRequested := map[string]bool{}
	for _, p := range requested {
		isRequested[p] = true
	}

	// 1. Without autoremove: the requested packages and their reverse
	// dependencies (everything that depends on them).
	// The packages the removal takes along on a confirmation, when installed,
	// are named with them (ConfirmableInstalled); classified below as
	// Confirmable, never as requested.
	simulated := append(append([]string{}, requested...), request.namedConfirmable(isRequested)...)
	plain, err := runAptSimulation(ctx, run, aptGet, append([]string{verb, "-o", "APT::Get::AutomaticRemove=false"}, simulated...))
	if err != nil {
		return plan, err
	}
	// 2. With autoremove: plus every automatically installed package that is
	// unused afterwards.
	full, err := runAptSimulation(ctx, run, aptGet, append([]string{verb, "--auto-remove"}, simulated...))
	if err != nil {
		return plan, err
	}
	// 3. What was already autoremovable before: never this removal's to take.
	before, err := runAptSimulation(ctx, run, aptGet, []string{"autoremove", "--purge"})
	if err != nil {
		return plan, err
	}

	inPlain := map[string]bool{}
	for _, p := range plain.Removed {
		inPlain[p] = true
	}
	alreadyOrphan := map[string]bool{}
	for _, p := range before.Removed {
		alreadyOrphan[p] = true
	}

	// A requested package APT does not remove (not installed) is left out of
	// the final command: naming it changes nothing.
	removedByAPT := map[string]bool{}
	for _, name := range append(append([]string{}, plain.Removed...), full.Removed...) {
		removedByAPT[packageBaseName(name)] = true
	}
	remove := []string{}
	for _, p := range requested {
		if removedByAPT[p] {
			remove = append(remove, p)
		}
	}
	extra := []string{}
	addCollateral := func(name, reason, component string) {
		plan.Collateral = append(plan.Collateral, transport.PackageRemovalCollateral{Package: name, Reason: reason, Component: component})
	}
	seen := map[string]bool{}
	for _, name := range append(append([]string{}, plain.Removed...), full.Removed...) {
		if seen[name] || isRequested[packageBaseName(name)] {
			continue
		}
		seen[name] = true
		if !validRemovalTarget(name) {
			return plan, fmt.Errorf("APT simulation named an unexpected package %q", name)
		}
		if inPlain[name] {
			// Removed because it depends on what is removed: only a package
			// of the removed version may go with it.
			if component := request.protectedComponent(name); component != "" {
				addCollateral(name, removalReasonComponent, component)
			} else if request.belongsToRemovedVersion(name) {
				extra = append(extra, name)
			} else if request.confirmable(name) {
				// Taken with it only on the owner's confirmation naming it
				// (guardedRemovePackagesLocked checks that).
				plan.Confirmable = append(plan.Confirmable, packageBaseName(name))
				extra = append(extra, name)
			} else {
				addCollateral(name, removalReasonReverseDependency, "")
			}
			continue
		}
		// An orphan is never a reason to refuse: it is removed only when it
		// became unused because of this removal and is not something the
		// server may still want — an orphan that was already unused, a
		// catalogue component's package, or a PHP extension package of
		// another PHP version (a site may load it: removing phpMyAdmin must
		// not take php8.4-mysql) is left alone.
		// Öksüz paket asla ret nedeni değildir; şüpheli olan yerinde bırakılır.
		if alreadyOrphan[name] || request.protectedComponent(name) != "" ||
			(phpVersionedPackage.MatchString(packageBaseName(name)) && !request.belongsToRemovedVersion(name)) {
			plan.LeftAlone = append(plan.LeftAlone, name)
			continue
		}
		extra = append(extra, name)
	}
	// What the package manager would INSTALL is never a removal (the fix of
	// 19 December 2026): each is named with the installed packages that need
	// it, as APT's own answer shows them (aptSimulation.KeptBy).
	// Kurulacaklar kaldırma değildir; onlara ihtiyaç duyan kurulu paketlerle
	// birlikte adlandırılır.
	var keptBy []string
	if names := uniquePackageNames(append(append([]string{}, plain.KeptBy...), full.KeptBy...)); len(names) > 0 {
		sort.Strings(names)
		keptBy = names[:min(len(names), packageRemovalCollateralCap)]
	}
	for _, sim := range []aptSimulation{plain, full} {
		for _, name := range sim.Installed {
			if !seen["inst:"+name] {
				seen["inst:"+name] = true
				plan.Collateral = append(plan.Collateral, transport.PackageRemovalCollateral{Package: name, Reason: removalReasonWouldInstall, NeededBy: keptBy})
			}
		}
	}
	sort.Strings(extra)
	plan.Remove = append(remove, extra...)
	sortCollateral(plan.Collateral)
	if len(plan.Collateral) > 0 {
		return plan, nil
	}
	// 4. The exact final command, simulated: it must remove exactly the
	// planned list and install nothing.
	if err := verifyAptFinalSimulation(ctx, run, aptGet, plan.Remove, plan.KeepData); err != nil {
		return plan, err
	}
	return plan, nil
}

func sortCollateral(items []transport.PackageRemovalCollateral) {
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].Reason != items[j].Reason {
			return collateralReasonRank(items[i].Reason) < collateralReasonRank(items[j].Reason)
		}
		return items[i].Package < items[j].Package
	})
}

func collateralReasonRank(reason string) int {
	switch reason {
	case removalReasonComponent:
		return 0
	case removalReasonReverseDependency:
		return 1
	default:
		return 2
	}
}

func sameNameSet(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	set := map[string]bool{}
	for _, name := range a {
		set[packageBaseName(name)] = true
	}
	for _, name := range b {
		if !set[packageBaseName(name)] {
			return false
		}
	}
	return true
}

func verifyAptFinalSimulation(ctx context.Context, run packageSimulationRunner, aptGet string, remove []string, keepData bool) error {
	if len(remove) == 0 {
		return nil
	}
	final, err := runAptSimulation(ctx, run, aptGet, aptFinalRemovalArgsFor(remove, keepData))
	if err != nil {
		return err
	}
	if len(final.Installed) > 0 || !sameNameSet(final.Removed, remove) {
		return &packageRemovalRefusal{
			Code: errCodeRemovalPlanChanged,
			Message: fmt.Sprintf(
				"the package manager's answer changed while the removal was being checked (it would now remove %s); nothing was removed — check again",
				strings.Join(capNames(final.Removed, 12), ", "),
			),
		}
	}
	return nil
}

// phpVersionedPackage matches a package of one PHP version ("php8.4-mysql").
var phpVersionedPackage = regexp.MustCompile(`^php[0-9]+\.[0-9]+-`)

// pacmanBreaksDependency matches pacman's refusal line
// ":: removing php breaks dependency 'php' required by phpmyadmin".
var pacmanBreaksDependency = regexp.MustCompile(`^:: removing (\S+) breaks dependency '[^']*' required by (\S+)$`)

func pacmanPrintRemovalArgs(packages []string) []string {
	return append([]string{"-Rns", "--print", "--print-format", "%n"}, packages...)
}

func pacmanRemovalArgs(packages []string) []string {
	return append([]string{"-Rns", "--noconfirm"}, packages...)
}

// planPacmanRemoval: pacman -Rns never removes a package that something else
// still requires (it refuses and names it) nor an explicitly installed
// dependency; its print mode lists the exact targets.
func planPacmanRemoval(ctx context.Context, run packageSimulationRunner, pacman string, request packageRemovalRequest) (packageRemovalPlan, error) {
	if err := validateRemovalRequest(request); err != nil {
		return packageRemovalPlan{}, err
	}
	requested := uniquePackageNames(request.Packages)
	plan := packageRemovalPlan{Family: "pacman", Requested: requested}
	targets, collateral, err := runPacmanPrint(ctx, run, pacman, requested)
	if err != nil {
		return plan, err
	}
	plan.Collateral = collateral
	isRequested := map[string]bool{}
	for _, p := range requested {
		isRequested[p] = true
	}
	for _, name := range targets {
		if isRequested[name] {
			continue
		}
		if component := request.protectedComponent(name); component != "" {
			plan.Collateral = append(plan.Collateral, transport.PackageRemovalCollateral{Package: name, Reason: removalReasonComponent, Component: component})
		}
	}
	sortCollateral(plan.Collateral)
	// pacman's own command names the requested packages; -s adds exactly the
	// printed dependencies.
	plan.Remove = append([]string{}, requested...)
	for _, name := range targets {
		if !isRequested[name] {
			plan.Remove = append(plan.Remove, name)
		}
	}
	return plan, nil
}

func runPacmanPrint(ctx context.Context, run packageSimulationRunner, pacman string, requested []string) ([]string, []transport.PackageRemovalCollateral, error) {
	simCtx, cancel := context.WithTimeout(ctx, packageRemovalSimulationBound)
	defer cancel()
	out, err := run(simCtx, packageCommandEnv(), pacman, pacmanPrintRemovalArgs(requested)...)
	var collateral []transport.PackageRemovalCollateral
	var targets []string
	seen := map[string]bool{}
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if match := pacmanBreaksDependency.FindStringSubmatch(line); match != nil {
			if !seen["c:"+match[2]] && validPackageName(match[2]) {
				seen["c:"+match[2]] = true
				collateral = append(collateral, transport.PackageRemovalCollateral{Package: match[2], Reason: removalReasonReverseDependency})
			}
			continue
		}
		if err == nil && validPackageName(line) && !seen[line] {
			seen[line] = true
			targets = append(targets, line)
		}
	}
	if err != nil {
		if len(collateral) > 0 {
			return nil, collateral, nil
		}
		return nil, nil, fmt.Errorf("pacman simulation failed: %v: %s", err, firstLine(lastLines(string(out), 3)))
	}
	return targets, nil, nil
}

func capNames(names []string, n int) []string {
	if len(names) <= n {
		return names
	}
	out := append([]string{}, names[:n]...)
	return append(out, fmt.Sprintf("+%d more", len(names)-n))
}

// collateralRefusal turns a plan with collateral into the typed refusal.
func collateralRefusal(plan packageRemovalPlan) *packageRemovalRefusal {
	names := make([]string, 0, len(plan.Collateral))
	for _, item := range plan.Collateral {
		names = append(names, item.Package)
	}
	collateral := plan.Collateral
	if len(collateral) > packageRemovalCollateralCap {
		collateral = collateral[:packageRemovalCollateralCap]
	}
	// Installs are said as installs, with the installed packages that need
	// them (the fix of 19 December 2026: Ubuntu's postfix and ssl-cert were
	// said as packages the removal "would also remove").
	// Kurulacaklar kurulacak diye, onlara ihtiyaç duyanlarla söylenir.
	var installs, removes, keptBy []string
	for _, item := range plan.Collateral {
		if item.Reason == removalReasonWouldInstall {
			installs = append(installs, item.Package)
			for _, name := range item.NeededBy {
				if !slices.Contains(keptBy, name) {
					keptBy = append(keptBy, name)
				}
			}
		} else {
			removes = append(removes, item.Package)
		}
	}
	if len(installs) == 0 {
		return &packageRemovalRefusal{
			Code: errCodeRemovalWouldRemoveOthers,
			Message: fmt.Sprintf(
				"removing %s would also remove packages it did not name: %s; nothing was changed",
				strings.Join(plan.Requested, ", "),
				strings.Join(capNames(names, 12), ", "),
			),
			Collateral: collateral,
		}
	}
	message := fmt.Sprintf("removing %s would make the package manager install %s", strings.Join(plan.Requested, ", "), strings.Join(capNames(installs, 12), ", "))
	if len(keptBy) > 0 {
		verb := "needs"
		if len(keptBy) > 1 {
			verb = "need"
		}
		message += fmt.Sprintf(" to keep %s, which %s what is removed", strings.Join(capNames(keptBy, 12), ", "), verb)
	}
	message += "; a removal never installs anything"
	if len(removes) > 0 {
		message += fmt.Sprintf(", and it would also remove packages it did not name: %s", strings.Join(capNames(removes, 12), ", "))
	}
	message += "; nothing was changed"
	return &packageRemovalRefusal{Code: errCodeRemovalWouldInstall, Message: message, Collateral: collateral}
}

// confirmationRefusal: the packages the plan takes along on a confirmation
// must be exactly the ones the owner confirmed. Without a confirmation the
// removal is refused as soon as one would go (as any package it did not
// name); a confirmation that no longer matches the package manager's answer
// (it changed after the owner read it) is refused with nothing changed, to
// be read again. The re-checks under the lock compare the final simulation
// with plan.Remove, which holds exactly these packages.
// Onayla birlikte gidecekler tam olarak sahibin onayladıkları olmalıdır.
func confirmationRefusal(plan packageRemovalPlan, request packageRemovalRequest) *packageRemovalRefusal {
	if sameNameSet(plan.Confirmable, request.Confirmed) {
		return nil
	}
	if len(request.Confirmed) == 0 {
		collateral := make([]transport.PackageRemovalCollateral, 0, len(plan.Confirmable))
		for _, name := range plan.Confirmable {
			collateral = append(collateral, transport.PackageRemovalCollateral{Package: name, Reason: removalReasonReverseDependency})
		}
		return &packageRemovalRefusal{
			Code: errCodeRemovalWouldRemoveOthers,
			Message: fmt.Sprintf("removing %s would also remove %s, which goes with it only on a confirmation that names it; nothing was changed",
				strings.Join(plan.Requested, ", "), strings.Join(plan.Confirmable, ", ")),
			Collateral: collateral,
		}
	}
	now := "nothing else"
	if len(plan.Confirmable) > 0 {
		now = strings.Join(plan.Confirmable, ", ")
	}
	return &packageRemovalRefusal{
		Code: errCodeRemovalPlanChanged,
		Message: fmt.Sprintf("what removing %s takes with it changed after it was confirmed (confirmed: %s; now: %s); nothing was changed — read it again",
			strings.Join(plan.Requested, ", "), strings.Join(request.Confirmed, ", "), now),
	}
}

// confirmedRemovals checks the packages a request names as confirmed to go
// with the removal against the Agent's own list for it: each must be on the
// list, once. A request that names none takes none.
// İstekte onaylı denilen paketler Agent'ın kendi listesine göre denetlenir.
func confirmedRemovals(asked, confirmable []string) ([]string, string) {
	if len(asked) == 0 {
		return nil, ""
	}
	seen := map[string]bool{}
	out := make([]string, 0, len(asked))
	for _, name := range asked {
		if !slices.Contains(confirmable, name) || seen[name] {
			if len(confirmable) == 0 {
				return nil, "this removal takes no package along on a confirmation; nothing was changed"
			}
			return nil, fmt.Sprintf("this removal takes along on a confirmation only %s, once; nothing was changed", strings.Join(confirmable, ", "))
		}
		seen[name] = true
		out = append(out, name)
	}
	return out, ""
}

// packageRemovalExecutor is the narrow seam the removal uses; production
// fills it from the verified host profile.
type packageRemovalExecutor struct {
	family string
	tool   string // verified apt-get or pacman path
	run    packageSimulationRunner
	mutate packageSimulationRunner
	// unfinished reads what dpkg itself lists as unfinished; it is asked once,
	// after a removal that failed.
	unfinished func(context.Context) unfinishedPackages
}

func (e packageRemovalExecutor) plan(ctx context.Context, request packageRemovalRequest) (packageRemovalPlan, error) {
	switch e.family {
	case "apt":
		return planAptRemoval(ctx, e.run, e.tool, request)
	case "pacman":
		return planPacmanRemoval(ctx, e.run, e.tool, request)
	case "dnf":
		return packageRemovalPlan{}, errDNFMutationCertificationPending
	default:
		return packageRemovalPlan{}, fmt.Errorf("unrecognised distribution; remove %s manually", strings.Join(request.Packages, ", "))
	}
}

// reverify repeats the final simulation right before the real removal.
func (e packageRemovalExecutor) reverify(ctx context.Context, plan packageRemovalPlan) error {
	switch e.family {
	case "apt":
		return verifyAptFinalSimulation(ctx, e.run, e.tool, plan.Remove, plan.KeepData)
	case "pacman":
		targets, collateral, err := runPacmanPrint(ctx, e.run, e.tool, plan.Requested)
		if err != nil {
			return err
		}
		if len(collateral) > 0 || !sameNameSet(uniquePackageNames(append(append([]string{}, plan.Requested...), targets...)), plan.Remove) {
			return &packageRemovalRefusal{
				Code:    errCodeRemovalPlanChanged,
				Message: "the package manager's answer changed while the removal was being checked; nothing was removed — check again",
			}
		}
		return nil
	default:
		return fmt.Errorf("unsupported package manager %q", e.family)
	}
}

func (e packageRemovalExecutor) remove(ctx context.Context, plan packageRemovalPlan) (string, error) {
	switch e.family {
	case "apt":
		if len(plan.Remove) == 0 {
			return "", nil
		}
		out, err := e.mutate(ctx, packageCommandEnv(), e.tool, aptFinalRemovalArgsFor(plan.Remove, plan.KeepData)...)
		if err != nil {
			// dpkg refuses a removal for the same states as an install, and a
			// removal that was cut off leaves them too; the owner reads the
			// same sentence and command.
			var state unfinishedPackages
			if e.unfinished != nil {
				state = e.unfinished(ctx)
			}
			if repair, onlyListed := repairAfterFailedRun(out, state); repair.Needed() {
				failure := packageManagerCommandFailure(plan.Remove, out, err, repair)
				failure.onlyListed = onlyListed
				return "", failure
			}
			return "", fmt.Errorf("%v: %s", err, strings.TrimSpace(string(out)))
		}
		return string(out), nil
	case "pacman":
		out, err := e.mutate(ctx, packageCommandEnv(), e.tool, pacmanRemovalArgs(plan.Requested)...)
		if err != nil {
			return "", fmt.Errorf("%v: %s", err, strings.TrimSpace(string(out)))
		}
		return string(out), nil
	default:
		return "", fmt.Errorf("unsupported package manager %q", e.family)
	}
}

func hostPackageRemovalExecutor(family string) (packageRemovalExecutor, error) {
	profile, err := verifiedHostProfile(family)
	if err != nil {
		return packageRemovalExecutor{}, err
	}
	return packageRemovalExecutorFor(profile, family)
}

func packageRemovalExecutorFor(profile hostplatform.Profile, family string) (packageRemovalExecutor, error) {
	var err error
	executor := packageRemovalExecutor{family: family, run: runPackageSimulationCommand, mutate: runServiceMutationCombinedOutputEnv}
	switch family {
	case "apt":
		executor.unfinished = func(ctx context.Context) unfinishedPackages { return unfinishedAfterFailedRun(ctx, profile) }
		executor.tool, err = executableForProfile(profile, family, "apt-get")
	case "pacman":
		executor.tool, err = executableForProfile(profile, family, "pacman")
	case "dnf":
		return packageRemovalExecutor{}, errDNFMutationCertificationPending
	default:
		return packageRemovalExecutor{}, fmt.Errorf("unrecognised distribution")
	}
	return executor, err
}

// guardedRemovePackagesWith holds the package lock across the plan, the
// caller's pre-removal step (stopping units), the second simulation and the
// real removal. A plan with collateral refuses before beforeRemoval runs.
func guardedRemovePackagesWith(
	ctx context.Context,
	executor packageRemovalExecutor,
	request packageRemovalRequest,
	hooks removalHooks,
) (packageRemovalPlan, string, error) {
	packageOperationMu.Lock()
	defer packageOperationMu.Unlock()
	return guardedRemovePackagesLocked(ctx, executor, request, hooks)
}

func guardedRemovePackagesLocked(
	ctx context.Context,
	executor packageRemovalExecutor,
	request packageRemovalRequest,
	hooks removalHooks,
) (packageRemovalPlan, string, error) {
	plan, err := executor.plan(ctx, request)
	if err != nil {
		var refusal *packageRemovalRefusal
		if errors.As(err, &refusal) {
			return plan, "", err
		}
		if errors.Is(err, errDNFMutationCertificationPending) {
			return plan, "", err
		}
		return plan, "", &packageRemovalRefusal{
			Code:    errCodeRemovalSimulationFailed,
			Message: fmt.Sprintf("the package manager could not show what removing %s would take, so nothing was removed: %v", strings.Join(request.Packages, ", "), err),
		}
	}
	if len(plan.Collateral) > 0 {
		return plan, "", collateralRefusal(plan)
	}
	if refusal := confirmationRefusal(plan, request); refusal != nil {
		return plan, "", refusal
	}
	// The same answer once more before anything changes: a refusal here
	// means nothing was stopped or removed.
	// Hiçbir şey değişmeden önce aynı yanıt bir kez daha.
	if err := executor.reverify(ctx, plan); err != nil {
		return plan, "", err
	}
	if err := hooks.runStop(); err != nil {
		return plan, "", err
	}
	// And again right before the real removal, now that the units are
	// stopped; a changed answer starts them again and says so.
	// Ve unit'ler durduktan sonra, gerçek kaldırmadan hemen önce bir kez daha.
	if err := executor.reverify(ctx, plan); err != nil {
		var refusal *packageRemovalRefusal
		if !errors.As(err, &refusal) {
			refusal = &packageRemovalRefusal{Code: errCodeRemovalSimulationFailed, Message: err.Error()}
		}
		refusal.AfterStop = true
		if restartErr := hooks.runRestart(); restartErr != nil {
			refusal.RestartFailed = restartErr.Error()
			refusal.Message += fmt.Sprintf("; the services stopped for it could not be started again (%v): start them in Components", restartErr)
		} else {
			refusal.Message += "; the services stopped for it were started again"
		}
		return plan, "", refusal
	}
	out, err := executor.remove(ctx, plan)
	return plan, out, err
}

// guardedRemovePackagesContext is the production removal used by every
// package removal path.
func guardedRemovePackagesContext(ctx context.Context, family string, request packageRemovalRequest, hooks removalHooks) (packageRemovalPlan, string, error) {
	if err := validateRemovalRequest(request); err != nil {
		return packageRemovalPlan{}, "", err
	}
	profile, err := hostFamilyProfileForChange(ctx, family)
	if err != nil {
		return packageRemovalPlan{}, "", err
	}
	executor, err := packageRemovalExecutorFor(profile, family)
	if err != nil {
		return packageRemovalPlan{}, "", err
	}
	return guardedRemovePackagesWith(ctx, executor, request, hooks)
}

// catalogueProtectedComponent returns the catalogue component that owns a
// package on this family, other than the packages being removed: every
// component's distribution packages and every versioned package matching a
// component's repository pattern. For a single-version removal the removed
// component's own distribution package (php-fpm, postgresql) is protected
// too: losing it means this version is the system default.
func catalogueProtectedComponent(family string, removing map[string]bool) func(string) string {
	type pattern struct {
		id string
		re *regexp.Regexp
	}
	owners := map[string]string{}
	var patterns []pattern
	for i := range core.ManagedServices {
		svc := &core.ManagedServices[i]
		for _, pkg := range svc.Packages[family] {
			if _, ok := owners[pkg]; !ok {
				owners[pkg] = svc.ID
			}
		}
		if family == "apt" && svc.Repo != nil && svc.Repo.PackagePattern != "" {
			if re, err := regexp.Compile(svc.Repo.PackagePattern); err == nil {
				patterns = append(patterns, pattern{svc.ID, re})
			}
		}
	}
	return func(pkg string) string {
		if removing[pkg] {
			return ""
		}
		if id, ok := owners[pkg]; ok {
			return id
		}
		for _, p := range patterns {
			if p.re.MatchString(pkg) {
				return p.id
			}
		}
		return ""
	}
}
