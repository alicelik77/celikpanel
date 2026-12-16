package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/fileaccess"
	"github.com/alicelik/celikpanel/internal/sandboxbind"
	"github.com/alicelik/celikpanel/internal/sitesandbox"
)

// TestTheSiteViewStepMakesTheRootsPrivateBeforeItRestartsAnything (R4c, 17
// December 2026): on a server updated from alpha.170, the step makes every
// root that exists a private mount point of its own before it writes or
// restarts any unit, so a unit it restarts starts with no other site's bind in
// its mount table; a root that does not exist is left alone; a root that
// cannot be made private is returned for the Problems now line, and the step
// goes on (the units are still brought and restarted).
func TestTheSiteViewStepMakesTheRootsPrivateBeforeItRestartsAnything(t *testing.T) {
	h := newSiteViewHost(t)
	unit := "celikrt-5.service"
	writeAddressBlockUnit(t, h.units, unit, siteUnitSeal(unit, alpha170UnitBody(unit, "shop_test", false, 3)))
	h.active[unit] = true

	sandbox, ftp := t.TempDir(), t.TempDir()
	missing := filepath.Join(t.TempDir(), "access")
	oldRoots, oldEnsure, oldWrite := siteViewRoots, siteViewEnsureRoot, siteViewWrite
	t.Cleanup(func() { siteViewRoots, siteViewEnsureRoot, siteViewWrite = oldRoots, oldEnsure, oldWrite })
	siteViewRoots = func() []string { return []string{sandbox, ftp, missing} }
	var events []string
	siteViewEnsureRoot = func(root string) (sandboxbind.RootStep, error) {
		events = append(events, "ensure "+root)
		if root == ftp {
			return sandboxbind.RootAlreadyPrivate, errors.New("operation not permitted")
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
		t.Fatalf("roots not private = %q, want only %s", got.MountTable, ftp)
	}
	// the restart came after the roots
	if restarts := h.verbs("try-restart"); len(restarts) != 1 {
		t.Fatalf("restarts %v", restarts)
	}
}

// TestTheSiteViewStepsRootsAreTheHelpersRoots (R4c): the roots the step makes
// private are the ones below which the helper binds sites' folders.
func TestTheSiteViewStepsRootsAreTheHelpersRoots(t *testing.T) {
	got := strings.Join(siteViewRoots(), " ")
	if got != strings.Join([]string{sitesandbox.MountRoot, fileaccess.LoginJailRoot, fileaccess.AccessRoot()}, " ") {
		t.Fatalf("roots %q", got)
	}
}
