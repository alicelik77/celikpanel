package main

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/fileaccess"
	"github.com/alicelik/celikpanel/internal/sandboxbind"
	"github.com/alicelik/celikpanel/internal/sitesandbox"
	"github.com/alicelik/celikpanel/internal/transport"
)

// TestTheSiteViewStepGivesTheRootsTheirOwnMountsBeforeItRestartsAnything
// (R4c, 17 December 2026): on a server updated from alpha.170, the step makes
// every root that exists a mount point of its own in a group of its own
// before it writes or restarts any unit, so a unit it restarts starts with no
// other site's bind in its mount table; a root that does not exist is left
// alone, and so is the views' root while nothing is mounted below it (review
// B's S1); a root that cannot be made so is returned for the Problems now
// line, and the step goes on (the units are still brought and restarted).
func TestTheSiteViewStepGivesTheRootsTheirOwnMountsBeforeItRestartsAnything(t *testing.T) {
	h := newSiteViewHost(t)
	unit := "celikrt-5.service"
	writeAddressBlockUnit(t, h.units, unit, siteUnitSeal(unit, alpha170UnitBody(unit, "shop_test", false, 3)))
	h.active[unit] = true

	sandbox, ftp := t.TempDir(), t.TempDir()
	missing := filepath.Join(t.TempDir(), "access")
	oldRoots, oldEnsure, oldWrite, oldUse := siteViewRoots, siteViewEnsureRoot, siteViewWrite, siteViewRootInUse
	t.Cleanup(func() {
		siteViewRoots, siteViewEnsureRoot, siteViewWrite, siteViewRootInUse = oldRoots, oldEnsure, oldWrite, oldUse
	})
	siteViewRoots = func() []siteViewRoot {
		return []siteViewRoot{{Path: sandbox}, {Path: ftp}, {Path: missing, OnlyWhenUsed: true}}
	}
	siteViewRootInUse = func(root string) bool {
		t.Errorf("%s was asked whether it is in use", root)
		return false
	}
	var events []string
	siteViewEnsureRoot = func(root string) (sandboxbind.RootStep, error) {
		events = append(events, "ensure "+root)
		if root == ftp {
			return sandboxbind.RootInOwnGroup, errors.New("operation not permitted")
		}
		return sandboxbind.RootBindSelfRecursive, nil
	}
	siteViewWrite = func(path, text string, mode os.FileMode) error {
		events = append(events, "write "+filepath.Base(path))
		return oldWrite(path, text, mode)
	}

	got := bringSiteViewToUnits()
	if got.Written != 1 || len(got.Restarted) != 1 {
		t.Fatalf("the step did not go on: %+v", got)
	}
	want := []string{"ensure " + sandbox, "ensure " + ftp, "write " + unit}
	if strings.Join(events, "|") != strings.Join(want, "|") {
		t.Fatalf("events %q, want %q", events, want)
	}
	if len(got.MountTable) != 1 || got.MountTable[0] != ftp {
		t.Fatalf("roots not in a group of their own = %q, want only %s", got.MountTable, ftp)
	}
	// the restart came after the roots
	if restarts := h.verbs("try-restart"); len(restarts) != 1 {
		t.Fatalf("restarts %v", restarts)
	}
}

// TestTheSiteViewStepLeavesTheViewsRootAloneWithoutAView (review B's S1): the
// views' root lies on the owner's own file system; with nothing mounted below
// it the step does not make it a mount point, and with a view below it it
// does.
func TestTheSiteViewStepLeavesTheViewsRootAloneWithoutAView(t *testing.T) {
	oldRoots, oldEnsure, oldUse := siteViewRoots, siteViewEnsureRoot, siteViewRootInUse
	t.Cleanup(func() { siteViewRoots, siteViewEnsureRoot, siteViewRootInUse = oldRoots, oldEnsure, oldUse })
	access := t.TempDir()
	siteViewRoots = func() []siteViewRoot { return []siteViewRoot{{Path: access, OnlyWhenUsed: true}} }
	for _, inUse := range []bool{false, true} {
		var ensured []string
		siteViewRootInUse = func(root string) bool { return root == access && inUse }
		siteViewEnsureRoot = func(root string) (sandboxbind.RootStep, error) {
			ensured = append(ensured, root)
			return sandboxbind.RootInOwnGroup, nil
		}
		if open := siteViewRootMounts(); len(open) != 0 {
			t.Fatalf("open %q", open)
		}
		if inUse != (len(ensured) == 1) {
			t.Fatalf("in use %v: ensured %q", inUse, ensured)
		}
	}
}

// TestTheSiteViewStepsRootsAreTheHelpersRoots (R4c): the roots the step makes
// mount points of their own are the ones below which the helper binds sites'
// folders.
func TestTheSiteViewStepsRootsAreTheHelpersRoots(t *testing.T) {
	want := []siteViewRoot{{Path: sitesandbox.MountRoot}, {Path: fileaccess.LoginJailRoot}, {Path: fileaccess.AccessRoot(), OnlyWhenUsed: true}}
	if got := siteViewRoots(); !reflect.DeepEqual(got, want) {
		t.Fatalf("roots %+v, want %+v", got, want)
	}
}

// TestTheViewsRootIsGuardedRightBeforeAViewIsMounted (review B's L2, review
// A's F4): the Agent makes the views' root a mount point of its own in a
// group of its own after it wrote the view's unit and before it starts it (the
// start mounts the view); a failure leaves the view working as before.
func TestTheViewsRootIsGuardedRightBeforeAViewIsMounted(t *testing.T) {
	for _, fail := range []bool{false, true} {
		fake := installFileAccessViewFake(t)
		host := fake.host
		old := fileAccessEnsureRoot
		fileAccessEnsureRoot = func(root string) (sandboxbind.RootStep, error) {
			host.mu.Lock()
			defer host.mu.Unlock()
			host.commands = append(host.commands, "ensure "+root)
			if fail {
				return sandboxbind.RootInOwnGroup, errors.New("operation not permitted")
			}
			return sandboxbind.RootBindSelf, nil
		}
		response := fileAccessApply(t, transport.ApplyFileAccessRequest{Site: exampleSite, Enabled: true, Password: "a long secret"})
		fileAccessEnsureRoot = old
		if !response.Applied || response.Refusal != "" || fake.mounts[examplePoint] == "" {
			t.Fatalf("fail %v: the view was not made: %+v", fail, response)
		}
		last := -1
		for _, step := range []string{"write " + exampleUnit, "ensure " + fileaccess.AccessRoot(), "systemctl start celikpanel-files-example_com.service"} {
			at := host.index(step)
			if at < 0 || at < last {
				t.Fatalf("fail %v: %q at %d after %d: %v", fail, step, at, last, host.commands)
			}
			last = at
		}
	}
}
