package main

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/transport"
)

// The ruling on the first setup's removal of Exim (19 December 2026): on
// Debian the package manager removes bsd-mailx with Exim (it needs a mail
// server); the removal takes it along only when the owner's confirmation
// names exactly it, from the Agent's own list, and the plan and both
// re-checks under the package lock take exactly that set.
// bsd-mailx Exim ile yalnız sahibin onayı onu adıyla söylediğinde gider.

var debianEximPackages = []string{"exim4-base", "exim4-config", "exim4-daemon-light"}

func eximRemovalRequest(confirmed ...string) packageRemovalRequest {
	return packageRemovalRequest{
		Packages:           debianEximPackages,
		ProtectedComponent: catalogueProtectedComponent("apt", packageNameSet(debianEximPackages)),
		Confirmable:        eximRemovalConfirmable("apt"),
		Confirmed:          confirmed,
	}
}

func eximAPT(extra ...string) *fakeAPT {
	plain := purgLines(append(append([]string{}, debianEximPackages...), extra...)...)
	return &fakeAPT{plain: plain, full: plain, final: exactFinal}
}

func TestEximRemovalConfirmableIsTheAgentsOwnSingleList(t *testing.T) {
	if got := eximRemovalConfirmable("apt"); !reflect.DeepEqual(got, []string{"bsd-mailx"}) {
		t.Fatalf("apt list = %v", got)
	}
	for _, family := range []string{"pacman", "dnf", ""} {
		if got := eximRemovalConfirmable(family); got != nil {
			t.Fatalf("%q list = %v", family, got)
		}
	}
	// A caller changing its copy does not change the list.
	eximRemovalConfirmable("apt")[0] = "nginx"
	if got := eximRemovalConfirmable("apt"); got[0] != "bsd-mailx" {
		t.Fatalf("the list changed: %v", got)
	}
	installed := map[string]bool{"exim4-base": true, "exim4-config": true, "exim4-daemon-light": true, "postfix": true, "redis-server": true}
	ops := serviceUninstallOps{
		detectPackageFamily: func() string { return "apt" },
		packageInstalled:    func(pkg string) bool { return installed[pkg] },
		unitExists:          func(string) bool { return false },
		unitsMatching:       func(string) []string { return nil },
		installedRepoPackages: func(*core.ManagedService) ([]string, error) {
			return nil, nil
		},
	}
	work, refusal := planServiceRemovalWork(core.GetManagedServiceByID(core.EximServiceID), "", ops)
	if refusal != "" || !reflect.DeepEqual(work.request.Confirmable, []string{"bsd-mailx"}) {
		t.Fatalf("Exim's removal: refusal %q, confirmable %v", refusal, work.request.Confirmable)
	}
	// No other removal takes anything along.
	for _, id := range []string{"postfix", "redis"} {
		svc := core.GetManagedServiceByID(id)
		if svc == nil {
			t.Fatalf("no %s in the catalogue", id)
		}
		work, refusal := planServiceRemovalWork(svc, "", ops)
		if refusal == "" && len(work.request.Confirmable) != 0 {
			t.Fatalf("%s's removal may take along %v", id, work.request.Confirmable)
		}
	}
}

func TestConfirmedRemovalsAcceptOnlyTheListOnce(t *testing.T) {
	list := eximRemovalConfirmable("apt")
	for name, test := range map[string]struct {
		asked, list []string
		want        []string
		refused     bool
	}{
		"none asked":            {asked: nil, list: list},
		"the one on the list":   {asked: []string{"bsd-mailx"}, list: list, want: []string{"bsd-mailx"}},
		"another package":       {asked: []string{"nginx"}, list: list, refused: true},
		"a second package":      {asked: []string{"bsd-mailx", "mailutils"}, list: list, refused: true},
		"twice":                 {asked: []string{"bsd-mailx", "bsd-mailx"}, list: list, refused: true},
		"a removal with none":   {asked: []string{"bsd-mailx"}, list: nil, refused: true},
		"a near name":           {asked: []string{"bsd-mailx:amd64"}, list: list, refused: true},
		"an empty name":         {asked: []string{""}, list: list, refused: true},
		"a pattern, not a name": {asked: []string{"bsd-*"}, list: list, refused: true},
	} {
		got, refusal := confirmedRemovals(test.asked, test.list)
		if test.refused != (refusal != "") || !reflect.DeepEqual(got, test.want) {
			t.Fatalf("%s: got %v, refusal %q", name, got, refusal)
		}
		if test.refused && !strings.Contains(refusal, "nothing was changed") {
			t.Fatalf("%s: refusal %q does not say nothing changed", name, refusal)
		}
	}
}

func TestEximRemovalPlanNamesBsdMailxAsTakenOnConfirmation(t *testing.T) {
	apt := eximAPT("bsd-mailx")
	plan, err := planAptRemoval(context.Background(), apt.run, "/usr/bin/apt-get", eximRemovalRequest())
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Collateral) != 0 || !reflect.DeepEqual(plan.Confirmable, []string{"bsd-mailx"}) || !slices.Contains(plan.Remove, "bsd-mailx") {
		t.Fatalf("plan = %+v", plan)
	}
	// Without the Agent's list (any other removal) it is collateral, as before.
	request := eximRemovalRequest()
	request.Confirmable = nil
	plan, err = planAptRemoval(context.Background(), eximAPT("bsd-mailx").run, "/usr/bin/apt-get", request)
	if err != nil || len(plan.Confirmable) != 0 || len(plan.Collateral) != 1 || plan.Collateral[0].Package != "bsd-mailx" || plan.Collateral[0].Reason != removalReasonReverseDependency {
		t.Fatalf("plan = %+v (%v)", plan, err)
	}
}

func TestGuardedEximRemovalTakesExactlyTheConfirmedSet(t *testing.T) {
	everything := append(append([]string{}, debianEximPackages...), "bsd-mailx")
	for name, test := range map[string]struct {
		sim       []string
		confirmed []string
		code      string
		others    []string
	}{
		"no confirmation":                  {sim: []string{"bsd-mailx"}, code: errCodeRemovalWouldRemoveOthers, others: []string{"bsd-mailx"}},
		"confirmed":                        {sim: []string{"bsd-mailx"}, confirmed: []string{"bsd-mailx"}},
		"a different extra package":        {sim: []string{"s-nail"}, confirmed: []string{"bsd-mailx"}, code: errCodeRemovalWouldRemoveOthers, others: []string{"s-nail"}},
		"a second extra package":           {sim: []string{"bsd-mailx", "mailutils"}, confirmed: []string{"bsd-mailx"}, code: errCodeRemovalWouldRemoveOthers, others: []string{"mailutils"}},
		"bsd-mailx gone since it was read": {sim: nil, confirmed: []string{"bsd-mailx"}, code: errCodeRemovalPlanChanged},
	} {
		apt := eximAPT(test.sim...)
		executor := packageRemovalExecutor{family: "apt", tool: "/usr/bin/apt-get", run: apt.run, mutate: apt.mutate}
		stopped := 0
		_, _, err := guardedRemovePackagesWith(context.Background(), executor, eximRemovalRequest(test.confirmed...), removalHooks{stop: func() error { stopped++; return nil }})
		if test.code == "" {
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			if len(apt.mutations) != 1 || !reflect.DeepEqual(apt.mutations[0], aptFinalRemovalArgs(everything)) {
				t.Fatalf("%s: real removal %v", name, apt.mutations)
			}
			continue
		}
		var refusal *packageRemovalRefusal
		if !errors.As(err, &refusal) || refusal.Code != test.code {
			t.Fatalf("%s: err = %v", name, err)
		}
		if stopped != 0 || len(apt.mutations) != 0 {
			t.Fatalf("%s: changed something: stopped %d, mutations %v", name, stopped, apt.mutations)
		}
		var named []string
		for _, item := range refusal.Collateral {
			named = append(named, item.Package)
		}
		if !reflect.DeepEqual(named, test.others) || !strings.Contains(refusal.Message, "nothing was changed") {
			t.Fatalf("%s: refusal %+v", name, refusal)
		}
	}
}

// The package manager's answer changing at either re-check under the lock
// refuses with nothing removed; after the stop the units are started again.
func TestGuardedEximRemovalRefusesAChangeAtEitherRecheck(t *testing.T) {
	for _, at := range []int{2, 3} {
		for change, final := range map[string]func([]string) string{
			"bsd-mailx gone":    func(args []string) string { return purgLines(debianEximPackages...) },
			"another one added": func(args []string) string { return purgLines(append(args, "mailutils")...) },
		} {
			calls := 0
			apt := eximAPT("bsd-mailx")
			apt.final = func(args []string) string {
				calls++
				if calls == at {
					return final(args)
				}
				return exactFinal(args)
			}
			executor := packageRemovalExecutor{family: "apt", tool: "/usr/bin/apt-get", run: apt.run, mutate: apt.mutate}
			stopped, restarted := 0, 0
			_, _, err := guardedRemovePackagesWith(context.Background(), executor, eximRemovalRequest("bsd-mailx"), removalHooks{
				stop:    func() error { stopped++; return nil },
				restart: func() error { restarted++; return nil },
			})
			var refusal *packageRemovalRefusal
			if !errors.As(err, &refusal) || refusal.Code != errCodeRemovalPlanChanged {
				t.Fatalf("re-check %d, %s: err = %v", at-1, change, err)
			}
			if len(apt.mutations) != 0 {
				t.Fatalf("re-check %d, %s: removed %v", at-1, change, apt.mutations)
			}
			// The first re-check runs before the units stop, the second after.
			wantStopped := 0
			if at == 3 {
				wantStopped = 1
			}
			if stopped != wantStopped || restarted != wantStopped || refusal.AfterStop != (at == 3) {
				t.Fatalf("re-check %d, %s: stopped %d restarted %d after-stop %t", at-1, change, stopped, restarted, refusal.AfterStop)
			}
		}
	}
}

func eximUninstallOps(t *testing.T, removed *packageRemovalRequest, kept *[]string, stops *int) serviceUninstallOps {
	installed := map[string]bool{"exim4-base": true, "exim4-config": true, "exim4-daemon-light": true}
	return serviceUninstallOps{
		detectPackageFamily: func() string { return "apt" },
		packageInstalled:    func(pkg string) bool { return installed[pkg] },
		unitExists:          func(unit string) bool { return unit == "exim4" },
		unitsMatching:       func(string) []string { return nil },
		disableUnit:         func(string) error { *stops++; return nil },
		removePackages: func(_ string, request packageRemovalRequest, hooks removalHooks) (packageRemovalPlan, string, error) {
			*removed = request
			if err := hooks.runStop(); err != nil {
				return packageRemovalPlan{}, "", err
			}
			return packageRemovalPlan{Requested: request.Packages, Remove: append(append([]string{}, request.Packages...), request.Confirmed...), Confirmable: request.Confirmed}, "", nil
		},
		keepOwnerFiles: func(_ string, packages, _ []string) (*ownerFilesKeep, error) {
			*kept = append([]string{}, packages...)
			return nil, nil
		},
	}
}

func TestEximUninstallTakesBsdMailxOnTheOwnersConfirmationOnly(t *testing.T) {
	var removed packageRemovalRequest
	var kept []string
	stops := 0
	ops := eximUninstallOps(t, &removed, &kept, &stops)
	var resp UninstallServiceResponse
	if err := (&Agent{}).uninstallServiceWithOps(&InstallServiceRequest{ID: core.EximServiceID, ConfirmedRemovals: []string{"bsd-mailx"}}, &resp, ops); err != nil {
		t.Fatal(err)
	}
	if !resp.Removed || resp.Error != "" || !reflect.DeepEqual(resp.RemovedWithConfirmation, []string{"bsd-mailx"}) ||
		!strings.Contains(resp.Detail, "bsd-mailx went with it on the owner's confirmation") {
		t.Fatalf("resp = %+v", resp)
	}
	if !reflect.DeepEqual(removed.Confirmed, []string{"bsd-mailx"}) || !reflect.DeepEqual(removed.Confirmable, []string{"bsd-mailx"}) {
		t.Fatalf("request = %+v", removed)
	}
	// Its configuration files are kept first like Exim's own (/etc/mail.rc).
	if !reflect.DeepEqual(kept, append(append([]string{}, debianEximPackages...), "bsd-mailx")) {
		t.Fatalf("kept-files pass saw %v", kept)
	}

	// A set that is not the Agent's is refused before anything is asked or stopped.
	for _, asked := range [][]string{{"nginx"}, {"bsd-mailx", "mailutils"}, {"bsd-mailx", "bsd-mailx"}} {
		removed, kept, stops = packageRemovalRequest{}, nil, 0
		resp = UninstallServiceResponse{}
		if err := (&Agent{}).uninstallServiceWithOps(&InstallServiceRequest{ID: core.EximServiceID, ConfirmedRemovals: asked}, &resp, ops); err != nil {
			t.Fatal(err)
		}
		if resp.Removed || resp.ErrorCode != errCodeRemovalNotConfirmable || resp.MutationApplied || stops != 0 || removed.Packages != nil || kept != nil {
			t.Fatalf("%v: resp %+v, stops %d, removal asked %v", asked, resp, stops, removed.Packages)
		}
	}

	// Without a confirmation nothing is taken along: the request carries none.
	removed = packageRemovalRequest{}
	resp = UninstallServiceResponse{}
	if err := (&Agent{}).uninstallServiceWithOps(&InstallServiceRequest{ID: core.EximServiceID}, &resp, ops); err != nil {
		t.Fatal(err)
	}
	if len(removed.Confirmed) != 0 || len(resp.RemovedWithConfirmation) != 0 {
		t.Fatalf("taken along without a confirmation: %+v / %+v", removed, resp)
	}
}

// Components' removal of any other program gains no such opening.
func TestOtherRemovalsRefuseAConfirmedPackage(t *testing.T) {
	removeCalls := 0
	ops := serviceUninstallOps{
		detectPackageFamily: func() string { return "apt" },
		packageInstalled:    func(pkg string) bool { return pkg == "redis-server" },
		unitExists:          func(string) bool { return false },
		unitsMatching:       func(string) []string { return nil },
		disableUnit:         func(string) error { t.Fatal("unit stopped"); return nil },
		removePackages: func(string, packageRemovalRequest, removalHooks) (packageRemovalPlan, string, error) {
			removeCalls++
			return packageRemovalPlan{}, "", nil
		},
	}
	var resp UninstallServiceResponse
	if err := (&Agent{}).uninstallServiceWithOps(&InstallServiceRequest{ID: "redis", ConfirmedRemovals: []string{"bsd-mailx"}}, &resp, ops); err != nil {
		t.Fatal(err)
	}
	if resp.ErrorCode != errCodeRemovalNotConfirmable || removeCalls != 0 || resp.Removed {
		t.Fatalf("resp = %+v, removal calls %d", resp, removeCalls)
	}
}

func TestEximRemovalPreviewNamesBsdMailxAsAFactOfItsOwn(t *testing.T) {
	oldSpool, oldTraces := eximSpoolDir, removalTraceReader
	t.Cleanup(func() { eximSpoolDir, removalTraceReader = oldSpool, oldTraces })
	eximSpoolDir, removalTraceReader = t.TempDir(), nil
	var removed packageRemovalRequest
	var kept []string
	stops := 0
	ops := eximUninstallOps(t, &removed, &kept, &stops)
	ops.disableUnit, ops.removePackages = nil, nil
	for name, test := range map[string]struct {
		sim     []string
		confirm []string
		others  []string
	}{
		"Debian's default": {sim: []string{"bsd-mailx"}, confirm: []string{"bsd-mailx"}, others: []string{"bsd-mailx"}},
		"with another one": {sim: []string{"bsd-mailx", "mailutils"}, confirm: []string{"bsd-mailx"}, others: []string{"bsd-mailx", "mailutils"}},
		"nothing else":     {},
	} {
		apt := eximAPT(test.sim...)
		executorFor := func(string) (packageRemovalExecutor, error) {
			return packageRemovalExecutor{family: "apt", tool: "/usr/bin/apt-get", run: apt.run, mutate: apt.mutate}, nil
		}
		resp := emptyServiceRemovalPreview()
		serviceRemovalPreviewWithOps(context.Background(), &transport.ServiceRemovalPreviewRequest{ID: core.EximServiceID}, &resp, ops, executorFor)
		var named []string
		for _, item := range resp.Collateral {
			named = append(named, item.Package)
		}
		if resp.State != "checked" || !reflect.DeepEqual(resp.ConfirmRemovals, test.confirm) || !reflect.DeepEqual(named, test.others) {
			t.Fatalf("%s: preview %+v", name, resp)
		}
		if len(apt.mutations) != 0 {
			t.Fatalf("%s: the preview changed something", name)
		}
	}
}

// E1 fix round 2: the preview's checked list holds every package the purge
// names, the automatically installed ones the removal leaves unused too,
// and the answer of a removal names all it took (removed_packages).
// Önizlemenin listesi öksüz kalan paketleri de adlandırır; yanıt götürülenlerin tamamını söyler.
func TestEximRemovalNamesEveryPackageThePurgeTakes(t *testing.T) {
	oldSpool, oldTraces := eximSpoolDir, removalTraceReader
	t.Cleanup(func() { eximSpoolDir, removalTraceReader = oldSpool, oldTraces })
	eximSpoolDir, removalTraceReader = t.TempDir(), nil
	var removed packageRemovalRequest
	var kept []string
	stops := 0
	ops := eximUninstallOps(t, &removed, &kept, &stops)
	ops.disableUnit, ops.removePackages = nil, nil
	apt := eximAPT("bsd-mailx")
	// liblockfile1 became unused by this removal: the purge with
	// --auto-remove names it, the plain one does not.
	apt.full = purgLines(append(append([]string{}, debianEximPackages...), "bsd-mailx", "liblockfile1")...)
	executorFor := func(string) (packageRemovalExecutor, error) {
		return packageRemovalExecutor{family: "apt", tool: "/usr/bin/apt-get", run: apt.run, mutate: apt.mutate}, nil
	}
	resp := emptyServiceRemovalPreview()
	serviceRemovalPreviewWithOps(context.Background(), &transport.ServiceRemovalPreviewRequest{ID: core.EximServiceID}, &resp, ops, executorFor)
	want := append(append([]string{}, debianEximPackages...), "bsd-mailx", "liblockfile1")
	if resp.State != "checked" || !reflect.DeepEqual(resp.Remove, want) || !reflect.DeepEqual(resp.ConfirmRemovals, []string{"bsd-mailx"}) {
		t.Fatalf("preview %+v", resp)
	}

	ops = eximUninstallOps(t, &removed, &kept, &stops)
	ops.removePackages = func(_ string, request packageRemovalRequest, hooks removalHooks) (packageRemovalPlan, string, error) {
		if err := hooks.runStop(); err != nil {
			return packageRemovalPlan{}, "", err
		}
		return packageRemovalPlan{Requested: request.Packages, Remove: want, Confirmable: request.Confirmed}, "", nil
	}
	var answer UninstallServiceResponse
	if err := (&Agent{}).uninstallServiceWithOps(&InstallServiceRequest{ID: core.EximServiceID, ConfirmedRemovals: []string{"bsd-mailx"}}, &answer, ops); err != nil {
		t.Fatal(err)
	}
	if !answer.Removed || !reflect.DeepEqual(answer.RemovedPackages, want) || !reflect.DeepEqual(answer.RemovedWithConfirmation, []string{"bsd-mailx"}) {
		t.Fatalf("answer %+v", answer)
	}
	// A refused removal names nothing as removed.
	answer = UninstallServiceResponse{}
	if err := (&Agent{}).uninstallServiceWithOps(&InstallServiceRequest{ID: core.EximServiceID, ConfirmedRemovals: []string{"nginx"}}, &answer, ops); err != nil {
		t.Fatal(err)
	}
	if answer.Removed || len(answer.RemovedPackages) != 0 {
		t.Fatalf("refused answer %+v", answer)
	}
}
