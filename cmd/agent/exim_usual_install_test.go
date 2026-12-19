package main

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/transport"
)

// The removal of Exim installed the usual way (`apt-get install exim4`), the
// fix of 19 December 2026 (the beta.3 check, findings F-1 and F-2): the
// package exim4 is Exim's own and named; bsd-mailx is named in the purge
// itself when it is installed, so the package manager has no reason to
// install another mail server to keep it, and it still goes only on the
// owner's confirmation; an answer that would INSTALL anything refuses the
// removal and says so as an install, with the installed packages it would be
// installed for.
// Exim'in olağan kurulumunun kaldırılması: exim4 adıyla geçer; bsd-mailx
// kuruluysa purge'de adıyla geçer; bir şey kuracak yanıt kurulum diye söylenir.

var ubuntuEximPackages = []string{"exim4", "exim4-base", "exim4-config", "exim4-daemon-light"}

// ubuntuEximLibraries are what the purge's --auto-remove adds there.
var ubuntuEximLibraries = []string{"libevent-2.1-7t64", "libfile-fcntllock-perl", "libgnutls-dane0t64", "libidn12", "libunbound8"}

// ubuntuAPTAnswer is Ubuntu 26.04's own answer, measured on 2026-12-19
// (.claude/handover/beta3-lab/evidence/f3-window.txt): without bsd-mailx in
// the purge the package manager installs postfix and ssl-cert to keep it.
const ubuntuAPTAnswer = `Purg exim4 [4.99.1-1ubuntu1.7]
Purg exim4-daemon-light [4.99.1-1ubuntu1.7] [bsd-mailx:amd64 ]
Purg exim4-config [4.99.1-1ubuntu1.7] [exim4-base:amd64 bsd-mailx:amd64 ]
Inst postfix (3.10.6-4ubuntu2.2 Ubuntu:26.04/resolute-updates [amd64]) [exim4-base:amd64 ]
Purg exim4-base [4.99.1-1ubuntu1.7]
Inst ssl-cert (1.1.3ubuntu2 Ubuntu:26.04/resolute [all])
`

// ubuntuEximAPT answers like Ubuntu 26.04: bsd-mailx named in the purge goes
// with it and nothing is installed; not named, postfix and ssl-cert are.
type ubuntuEximAPT struct {
	calls     [][]string
	mutations [][]string
	// extraNeeder: another installed package that needs a mail server
	// (it keeps the install even when bsd-mailx is named).
	extraNeeder string
}

func (f *ubuntuEximAPT) answer(names []string, autoRemove bool) string {
	var b strings.Builder
	named := slices.Contains(names, "bsd-mailx")
	if !named {
		b.WriteString(ubuntuAPTAnswer)
	} else {
		for _, name := range names {
			if f.extraNeeder != "" && name == "exim4-config" {
				fmt.Fprintf(&b, "Purg %s [4.99.1-1ubuntu1.7] [%s:amd64 ]\n", name, f.extraNeeder)
				continue
			}
			fmt.Fprintf(&b, "Purg %s [1.0-1]\n", name)
		}
		if f.extraNeeder != "" {
			b.WriteString("Inst postfix (3.10.6-4ubuntu2.2 Ubuntu:26.04/resolute-updates [amd64])\nInst ssl-cert (1.1.3ubuntu2 Ubuntu:26.04/resolute [all])\n")
		}
	}
	if autoRemove {
		for _, lib := range ubuntuEximLibraries {
			fmt.Fprintf(&b, "Purg %s [1.0-1]\n", lib)
		}
	}
	return b.String()
}

func (f *ubuntuEximAPT) run(_ context.Context, env []string, _ string, args ...string) ([]byte, error) {
	f.calls = append(f.calls, append([]string{}, args...))
	if !slices.Contains(env, "LC_ALL=C") {
		return nil, errors.New("simulation without LC_ALL=C")
	}
	joined := strings.Join(args, " ")
	switch {
	case strings.HasPrefix(joined, "-s autoremove"):
		return []byte(aptSimulationHeader), nil
	case strings.HasPrefix(joined, "-s purge --auto-remove "):
		return []byte(aptSimulationHeader + f.answer(args[3:], true)), nil
	case strings.HasPrefix(joined, "-s purge -o APT::Get::AutomaticRemove=false "):
		return []byte(aptSimulationHeader + f.answer(args[4:], false)), nil
	case strings.HasPrefix(joined, "-s purge -y -o APT::Get::AutomaticRemove=false "):
		return []byte(aptSimulationHeader + purgLines(args[5:]...)), nil
	}
	return nil, fmt.Errorf("unexpected simulation %q", joined)
}

func (f *ubuntuEximAPT) mutate(_ context.Context, _ []string, _ string, args ...string) ([]byte, error) {
	f.mutations = append(f.mutations, append([]string{}, args...))
	return []byte("done"), nil
}

func ubuntuEximRequest(confirmed ...string) packageRemovalRequest {
	return packageRemovalRequest{
		Packages:             ubuntuEximPackages,
		ProtectedComponent:   catalogueProtectedComponent("apt", packageNameSet(ubuntuEximPackages)),
		Confirmable:          eximRemovalConfirmable("apt"),
		ConfirmableInstalled: []string{"bsd-mailx"},
		Confirmed:            confirmed,
	}
}

// Ruling 1: exim4 is Exim's own; the removal names it when it is installed.
func TestEximRemovalNamesThePackageExim4WhenInstalled(t *testing.T) {
	exim := core.GetManagedServiceByID(core.EximServiceID)
	for name, test := range map[string]struct {
		installed   map[string]bool
		want        []string
		confirmable []string
	}{
		"Ubuntu's apt-get install exim4": {
			installed:   map[string]bool{"exim4": true, "exim4-base": true, "exim4-config": true, "exim4-daemon-light": true, "bsd-mailx": true},
			want:        []string{"exim4", "exim4-base", "exim4-config", "exim4-daemon-light"},
			confirmable: []string{"bsd-mailx"},
		},
		"Debian's light daemon alone, bsd-mailx with it": {
			installed:   map[string]bool{"exim4-base": true, "exim4-config": true, "exim4-daemon-light": true, "bsd-mailx": true},
			want:        []string{"exim4-base", "exim4-config", "exim4-daemon-light"},
			confirmable: []string{"bsd-mailx"},
		},
		"without bsd-mailx": {
			installed: map[string]bool{"exim4": true, "exim4-base": true, "exim4-config": true, "exim4-daemon-heavy": true},
			want:      []string{"exim4", "exim4-base", "exim4-config", "exim4-daemon-heavy"},
		},
	} {
		installed := test.installed
		ops := serviceUninstallOps{
			detectPackageFamily: func() string { return "apt" },
			packageInstalled:    func(pkg string) bool { return installed[pkg] },
			unitExists:          func(unit string) bool { return unit == "exim4" },
			unitsMatching:       func(string) []string { return nil },
		}
		work, refusal := planServiceRemovalWork(exim, "", ops)
		if refusal != "" || !reflect.DeepEqual(work.request.Packages, test.want) {
			t.Fatalf("%s: refusal %q packages %v", name, refusal, work.request.Packages)
		}
		if !reflect.DeepEqual(work.request.Confirmable, []string{"bsd-mailx"}) || !reflect.DeepEqual(work.request.ConfirmableInstalled, test.confirmable) {
			t.Fatalf("%s: confirmable %v installed %v", name, work.request.Confirmable, work.request.ConfirmableInstalled)
		}
	}
	// No other removal names anything it did not ask for.
	ops := serviceUninstallOps{
		detectPackageFamily: func() string { return "apt" },
		packageInstalled:    func(pkg string) bool { return pkg == "postfix" || pkg == "bsd-mailx" },
		unitExists:          func(string) bool { return false },
		unitsMatching:       func(string) []string { return nil },
		installedRepoPackages: func(*core.ManagedService) ([]string, error) {
			return nil, nil
		},
	}
	if work, refusal := planServiceRemovalWork(core.GetManagedServiceByID("postfix"), "", ops); refusal != "" || work.request.Confirmable != nil || work.request.ConfirmableInstalled != nil {
		t.Fatalf("Postfix's removal: %q %+v", refusal, work.request)
	}
}

// Ruling 1 and 4: the catalogue's lists, and the owner's command names what
// the button names.
func TestEximOwnerCommandNamesWhatTheButtonNames(t *testing.T) {
	exim := core.GetManagedServiceByID(core.EximServiceID)
	if got := core.OwnerRemovalCommand(exim, "apt"); got != "apt-get purge exim4 exim4-base exim4-config exim4-daemon-light exim4-daemon-heavy bsd-mailx" {
		t.Fatalf("owner command %q", got)
	}
	// Every package the button may name is in the command: Exim's own set and
	// what it takes along on the confirmation, and nothing else.
	command := strings.Fields(core.OwnerRemovalCommand(exim, "apt"))[2:]
	button := append(append([]string{}, exim.RemovalPackages["apt"]...), eximRemovalConfirmable("apt")...)
	if !reflect.DeepEqual(command, button) {
		t.Fatalf("command %v, button %v", command, button)
	}
	if got := core.OwnerRemovalCommand(exim, "pacman"); got != "pacman -R exim" {
		t.Fatalf("Arch changed: %q", got)
	}
	if got := core.OwnerRemovalCommand(core.GetManagedServiceByID("postfix"), "apt"); strings.Contains(got, "bsd-mailx") {
		t.Fatalf("another component's command took bsd-mailx along: %q", got)
	}
}

// Ruling 2: named in the purge, bsd-mailx goes with it and nothing is
// installed (Ubuntu 26.04's answer); it goes only on the confirmation.
func TestUbuntuEximRemovalNamesBsdMailxAndInstallsNothing(t *testing.T) {
	apt := &ubuntuEximAPT{}
	plan, err := planAptRemoval(context.Background(), apt.run, "/usr/bin/apt-get", ubuntuEximRequest())
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Collateral) != 0 || !reflect.DeepEqual(plan.Confirmable, []string{"bsd-mailx"}) {
		t.Fatalf("plan %+v", plan)
	}
	want := append(append(append([]string{}, ubuntuEximPackages...), "bsd-mailx"), ubuntuEximLibraries...)
	if !sameNameSet(plan.Remove, want) || !reflect.DeepEqual(plan.Requested, ubuntuEximPackages) {
		t.Fatalf("remove %v requested %v", plan.Remove, plan.Requested)
	}
	for _, call := range apt.calls[:2] {
		if !slices.Contains(call, "bsd-mailx") {
			t.Fatalf("a simulation did not name bsd-mailx: %v", call)
		}
	}

	// The real removal: only with the confirmation naming it, and the
	// purge's final list names it.
	for name, test := range map[string]struct {
		confirmed []string
		code      string
	}{
		"confirmed":       {confirmed: []string{"bsd-mailx"}},
		"no confirmation": {code: errCodeRemovalWouldRemoveOthers},
	} {
		apt := &ubuntuEximAPT{}
		executor := packageRemovalExecutor{family: "apt", tool: "/usr/bin/apt-get", run: apt.run, mutate: apt.mutate}
		stopped := 0
		_, _, err := guardedRemovePackagesWith(context.Background(), executor, ubuntuEximRequest(test.confirmed...), removalHooks{stop: func() error { stopped++; return nil }})
		if test.code == "" {
			if err != nil || len(apt.mutations) != 1 || !slices.Contains(apt.mutations[0], "bsd-mailx") || !slices.Contains(apt.mutations[0], "exim4") {
				t.Fatalf("%s: err %v mutations %v", name, err, apt.mutations)
			}
			for _, args := range apt.mutations {
				if slices.Contains(args, "postfix") || slices.Contains(args, "install") {
					t.Fatalf("%s: the removal installed something: %v", name, args)
				}
			}
			continue
		}
		var refusal *packageRemovalRefusal
		if !errors.As(err, &refusal) || refusal.Code != test.code || stopped != 0 || len(apt.mutations) != 0 {
			t.Fatalf("%s: err %v stopped %d mutations %v", name, err, stopped, apt.mutations)
		}
	}

	// A name that is not on the Agent's list is never named.
	request := ubuntuEximRequest()
	request.ConfirmableInstalled = []string{"bsd-mailx", "nginx"}
	apt = &ubuntuEximAPT{}
	if _, err := planAptRemoval(context.Background(), apt.run, "/usr/bin/apt-get", request); err != nil {
		t.Fatal(err)
	}
	for _, call := range apt.calls {
		if slices.Contains(call, "nginx") {
			t.Fatalf("a name off the list was simulated: %v", call)
		}
	}
	// Without the Agent's list (any other removal) nothing extra is named.
	request = ubuntuEximRequest()
	request.Confirmable = nil
	apt = &ubuntuEximAPT{}
	if _, err := planAptRemoval(context.Background(), apt.run, "/usr/bin/apt-get", request); err != nil {
		t.Fatal(err)
	}
	if slices.Contains(apt.calls[0], "bsd-mailx") {
		t.Fatalf("bsd-mailx named without the Agent's list: %v", apt.calls[0])
	}
}

// Ruling 3: the reader tells "would install" from "would remove" and names
// the installed packages an install is for.
func TestAptSimulationReadsWhatAnInstallKeeps(t *testing.T) {
	sim := parseAptSimulation([]byte(aptSimulationHeader + ubuntuAPTAnswer))
	if !reflect.DeepEqual(sim.Removed, []string{"exim4", "exim4-daemon-light", "exim4-config", "exim4-base"}) {
		t.Fatalf("removed %v", sim.Removed)
	}
	if !reflect.DeepEqual(sim.Installed, []string{"postfix", "ssl-cert"}) {
		t.Fatalf("installed %v", sim.Installed)
	}
	if !reflect.DeepEqual(sim.KeptBy, []string{"bsd-mailx"}) {
		t.Fatalf("kept by %v", sim.KeptBy)
	}
	// A version in brackets is never read as a broken package, nor an
	// upgrade's old version, nor a removal without breaks.
	for _, line := range []string{
		"Purg exim4 [4.99.1-1ubuntu1.7]",
		"Inst libc6 [2.41-11] (2.41-12 Debian:13.6/stable [amd64])",
		"Remv curl [8.14.1-2+deb13u4]",
		"Conf postfix (3.10.6-4ubuntu2.2 Ubuntu:26.04/resolute-updates [amd64])",
	} {
		if got := parseAptSimulation([]byte(line + "\n")).KeptBy; got != nil {
			t.Fatalf("%q read as broken: %v", line, got)
		}
	}
	// A broken package that the change removes or installs is not one it keeps.
	if got := parseAptSimulation([]byte("Purg a [1] [b:amd64 c:amd64 ]\nPurg b [1]\nInst d (1 X:1/y [all]) [c:amd64 d:amd64 ]\n")).KeptBy; !reflect.DeepEqual(got, []string{"c"}) {
		t.Fatalf("kept by %v", got)
	}
	// A name the package manager would not write is not read.
	if got := parseAptSimulation([]byte("Purg a [1] [B;rm:amd64 ok:amd64 ]\n")).KeptBy; !reflect.DeepEqual(got, []string{"ok"}) {
		t.Fatalf("kept by %v", got)
	}
}

// Ruling 3: a test per case of the refusal, for every component's removal
// that uses this reader (no confirmable list here).
func TestARemovalThatWouldInstallIsRefusedAsAnInstall(t *testing.T) {
	base := []string{"exim4-base", "exim4-config", "exim4-daemon-light"}
	request := packageRemovalRequest{Packages: base, ProtectedComponent: catalogueProtectedComponent("apt", packageNameSet(base))}
	for name, test := range map[string]struct {
		answer   string
		code     string
		want     []string
		not      []string
		installs []string
		needed   []string
	}{
		"an install for a package that stays": {
			answer:   "Purg exim4-daemon-light [1] [bsd-mailx:amd64 ]\nPurg exim4-config [1]\nInst postfix (3.10 U:26.04/r [amd64]) [exim4-base:amd64 ]\nPurg exim4-base [1]\nInst ssl-cert (1.1 U:26.04/r [all])\n",
			code:     errCodeRemovalWouldInstall,
			want:     []string{"would make the package manager install postfix, ssl-cert to keep bsd-mailx, which needs what is removed", "a removal never installs anything", "nothing was changed"},
			not:      []string{"would also remove"},
			installs: []string{"postfix", "ssl-cert"},
			needed:   []string{"bsd-mailx"},
		},
		"an install whose reason is not in the answer": {
			answer:   purgLines(base...) + "Inst postfix (3.10 U:26.04/r [amd64])\n",
			code:     errCodeRemovalWouldInstall,
			want:     []string{"would make the package manager install postfix; a removal never installs anything; nothing was changed"},
			not:      []string{"to keep", "would also remove"},
			installs: []string{"postfix"},
		},
		"an install and a removal it did not name": {
			answer:   purgLines(base...) + "Purg mailutils [1] [s-nail:amd64 ]\nInst postfix (3.10 U:26.04/r [amd64])\n",
			code:     errCodeRemovalWouldInstall,
			want:     []string{"install postfix to keep s-nail", "and it would also remove packages it did not name: mailutils", "nothing was changed"},
			installs: []string{"postfix"},
			needed:   []string{"s-nail"},
		},
		"a removal only, as before": {
			answer: purgLines(append(append([]string{}, base...), "bsd-mailx")...),
			code:   errCodeRemovalWouldRemoveOthers,
			want:   []string{"would also remove packages it did not name: bsd-mailx; nothing was changed"},
			not:    []string{"install"},
		},
	} {
		apt := &fakeAPT{plain: test.answer, full: test.answer, final: exactFinal}
		executor := packageRemovalExecutor{family: "apt", tool: "/usr/bin/apt-get", run: apt.run, mutate: apt.mutate}
		stopped := 0
		plan, _, err := guardedRemovePackagesWith(context.Background(), executor, request, removalHooks{stop: func() error { stopped++; return nil }})
		var refusal *packageRemovalRefusal
		if !errors.As(err, &refusal) || refusal.Code != test.code || stopped != 0 || len(apt.mutations) != 0 {
			t.Fatalf("%s: err %v stopped %d mutations %v", name, err, stopped, apt.mutations)
		}
		for _, want := range test.want {
			if !strings.Contains(refusal.Message, want) {
				t.Fatalf("%s: %q lacks %q", name, refusal.Message, want)
			}
		}
		for _, not := range test.not {
			if strings.Contains(refusal.Message, not) {
				t.Fatalf("%s: %q says %q", name, refusal.Message, not)
			}
		}
		var installs []string
		for _, item := range refusal.Collateral {
			if item.Reason == removalReasonWouldInstall {
				installs = append(installs, item.Package)
				if !reflect.DeepEqual(item.NeededBy, test.needed) {
					t.Fatalf("%s: %s needed by %v", name, item.Package, item.NeededBy)
				}
			} else if item.NeededBy != nil {
				t.Fatalf("%s: a removal carries needed_by: %+v", name, item)
			}
		}
		if !reflect.DeepEqual(installs, test.installs) || !reflect.DeepEqual(plan.Collateral, refusal.Collateral) {
			t.Fatalf("%s: installs %v collateral %+v", name, installs, refusal.Collateral)
		}
	}
}

// Ruling 3 on Exim: another installed package that needs a mail server keeps
// the install although bsd-mailx is named: refused, nothing changed, the
// sentence names it, and the confirmable list is not widened.
func TestEximRemovalRefusedForAnotherPackageThatNeedsAMailServer(t *testing.T) {
	apt := &ubuntuEximAPT{extraNeeder: "mailutils"}
	executor := packageRemovalExecutor{family: "apt", tool: "/usr/bin/apt-get", run: apt.run, mutate: apt.mutate}
	stopped := 0
	_, _, err := guardedRemovePackagesWith(context.Background(), executor, ubuntuEximRequest("bsd-mailx"), removalHooks{stop: func() error { stopped++; return nil }})
	var refusal *packageRemovalRefusal
	if !errors.As(err, &refusal) || refusal.Code != errCodeRemovalWouldInstall || stopped != 0 || len(apt.mutations) != 0 {
		t.Fatalf("err %v stopped %d mutations %v", err, stopped, apt.mutations)
	}
	if !strings.Contains(refusal.Message, "install postfix, ssl-cert to keep mailutils") {
		t.Fatalf("message %q", refusal.Message)
	}
	if !reflect.DeepEqual(eximRemovalConfirmable("apt"), []string{"bsd-mailx"}) {
		t.Fatal("the confirmable list changed")
	}
	// After the owner removed it, the same removal goes ahead.
	apt = &ubuntuEximAPT{}
	executor = packageRemovalExecutor{family: "apt", tool: "/usr/bin/apt-get", run: apt.run, mutate: apt.mutate}
	if _, _, err := guardedRemovePackagesWith(context.Background(), executor, ubuntuEximRequest("bsd-mailx"), removalHooks{}); err != nil || len(apt.mutations) != 1 {
		t.Fatalf("after the owner's command: %v %v", err, apt.mutations)
	}
}

// The preview carries the install with the packages it is for, and the
// uninstall's answer carries the refusal's code and collateral.
func TestEximPreviewAndUninstallCarryTheInstallAndItsReason(t *testing.T) {
	oldSpool, oldTraces := eximSpoolDir, removalTraceReader
	t.Cleanup(func() { eximSpoolDir, removalTraceReader = oldSpool, oldTraces })
	eximSpoolDir, removalTraceReader = t.TempDir(), nil
	installed := map[string]bool{"exim4": true, "exim4-base": true, "exim4-config": true, "exim4-daemon-light": true, "bsd-mailx": true}
	ops := serviceUninstallOps{
		detectPackageFamily: func() string { return "apt" },
		packageInstalled:    func(pkg string) bool { return installed[pkg] },
		unitExists:          func(unit string) bool { return unit == "exim4" },
		unitsMatching:       func(string) []string { return nil },
	}
	for name, test := range map[string]struct {
		extra    string
		confirm  []string
		installs []string
	}{
		"Ubuntu's usual install":       {confirm: []string{"bsd-mailx"}},
		"with mailutils that needs it": {extra: "mailutils", confirm: []string{"bsd-mailx"}, installs: []string{"postfix", "ssl-cert"}},
	} {
		apt := &ubuntuEximAPT{extraNeeder: test.extra}
		executorFor := func(string) (packageRemovalExecutor, error) {
			return packageRemovalExecutor{family: "apt", tool: "/usr/bin/apt-get", run: apt.run, mutate: apt.mutate}, nil
		}
		resp := emptyServiceRemovalPreview()
		serviceRemovalPreviewWithOps(context.Background(), &transport.ServiceRemovalPreviewRequest{ID: core.EximServiceID}, &resp, ops, executorFor)
		var installs []string
		for _, item := range resp.Collateral {
			if item.Reason == removalReasonWouldInstall {
				installs = append(installs, item.Package)
				if !reflect.DeepEqual(item.NeededBy, []string{test.extra}) {
					t.Fatalf("%s: needed by %v", name, item.NeededBy)
				}
			}
		}
		if resp.State != "checked" || !reflect.DeepEqual(resp.ConfirmRemovals, test.confirm) || !reflect.DeepEqual(installs, test.installs) || len(apt.mutations) != 0 {
			t.Fatalf("%s: preview %+v", name, resp)
		}
		if resp.MailServerRemoval == nil || !reflect.DeepEqual(resp.MailServerRemoval.Packages, ubuntuEximPackages) {
			t.Fatalf("%s: facts %+v", name, resp.MailServerRemoval)
		}
	}
}
