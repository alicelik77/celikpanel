//go:build linux

package sandboxbind

import (
	"bytes"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/fileaccess"
	"github.com/alicelik/celikpanel/internal/sitesandbox"
)

// orderMounter records the bind among the guard's events.
type orderMounter struct {
	inner  *fakeMounter
	events *[]string
}

func (m orderMounter) Bind(fd int, target string) error {
	*m.events = append(*m.events, "bind "+target)
	return m.inner.Bind(fd, target)
}
func (m orderMounter) Unmount(target string) error { return m.inner.Unmount(target) }

func recordingGuard(events *[]string, fail map[string]error) func(string) (func(), error) {
	return func(root string) (func(), error) {
		*events = append(*events, "guard "+root)
		return func() { *events = append(*events, "unlock "+root) }, fail[root]
	}
}

// useRoots makes rootInUse answer from a fixed set for the test.
func useRoots(t *testing.T, used ...string) {
	old := rootInUse
	t.Cleanup(func() { rootInUse = old })
	rootInUse = func(root string) bool {
		for _, u := range used {
			if u == root {
				return true
			}
		}
		return false
	}
}

// TestTheBindStepGuardsTheRootsBeforeItBinds (R4c): before a site unit's
// bind, the logins' root and, when something is mounted below it, the views'
// root are made mount points of their own in groups of their own, and the
// sandbox root's lock is held from its own guard to the end of the bind below
// it.
func TestTheBindStepGuardsTheRootsBeforeItBinds(t *testing.T) {
	tr := newTree(t)
	var events []string
	h := tr.helper(tr.uid)
	h.LoginJailRoot = filepath.Join(t.TempDir(), "celikpanel-ftp")
	h.AccessRoot = t.TempDir()
	useRoots(t, h.AccessRoot)
	h.GuardRoot = recordingGuard(&events, nil)
	h.Mounter = orderMounter{inner: tr.mounter, events: &events}
	if err := h.Start(startReq()); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(tr.mountRoot, "celiksvc-4.service", "app")
	want := []string{
		"guard " + h.LoginJailRoot, "unlock " + h.LoginJailRoot,
		"guard " + h.AccessRoot, "unlock " + h.AccessRoot,
		"guard " + tr.mountRoot, "bind " + target, "unlock " + tr.mountRoot,
	}
	if strings.Join(events, "\n") != strings.Join(want, "\n") {
		t.Fatalf("events\n%s\nwant\n%s", strings.Join(events, "\n"), strings.Join(want, "\n"))
	}
	// A views' root with nothing mounted below it (a server without file
	// access, review B's S1) and one that does not exist are left alone: the
	// owner's file system keeps an ordinary folder there.
	for _, root := range []string{t.TempDir(), filepath.Join(t.TempDir(), "access")} {
		events = nil
		h.AccessRoot = root
		if err := h.Start(startReq()); err != nil {
			t.Fatal(err)
		}
		for _, e := range events {
			if strings.Contains(e, h.AccessRoot) {
				t.Fatalf("a views' root with no view was guarded: %q", events)
			}
		}
		if len(events) == 0 || events[len(events)-1] != "unlock "+tr.mountRoot {
			t.Fatalf("the sandbox root was not guarded: %q", events)
		}
	}
}

// TestARootThatCannotBeItsOwnMountStillLetsTheUnitStart (R4c): the unit starts as
// before (D-022, the site keeps running), and its journal says the reason, that
// it starts as before, who looks and how, in English and Turkish.
func TestARootThatCannotBeItsOwnMountStillLetsTheUnitStart(t *testing.T) {
	tr := newTree(t)
	var events []string
	h := tr.helper(tr.uid)
	log := &bytes.Buffer{}
	h.Log = log
	h.GuardRoot = recordingGuard(&events, map[string]error{tr.mountRoot: errors.New("operation not permitted")})
	if err := h.Start(startReq()); err != nil {
		t.Fatalf("the unit was not let start: %v", err)
	}
	target := filepath.Join(tr.mountRoot, "celiksvc-4.service", "app")
	if tr.mounter.bound[target] != tr.app {
		t.Fatalf("not bound: %v", tr.mounter.bound)
	}
	if events[len(events)-1] != "unlock "+tr.mountRoot {
		t.Fatalf("the lock was not given back: %q", events)
	}
	words := log.String()
	for _, want := range []string{
		"celikpanel-sandbox: " + tr.mountRoot + " could not be made a mount point of its own, or binds stayed hidden below it (operation not permitted)",
		"celiksvc-4.service starts as before",
		"findmnt -o TARGET,PROPAGATION " + tr.mountRoot,
		"Problems now names it",
		"kendi bağlama noktası yapılamadı",
		"eskisi gibi başlar",
	} {
		if !strings.Contains(words, want) {
			t.Errorf("the journal lacks %q:\n%s", want, words)
		}
	}
}

// TestTheLoginsJailIsMadeBelowARootOfItsOwn (R4c): ftp-bind guards the jails'
// root before it binds below it and holds the lock to the end of the bind; a
// failure is said and the jail is made as before.
func TestTheLoginsJailIsMadeBelowARootOfItsOwn(t *testing.T) {
	tr := newFTPTree(t)
	var events []string
	h := tr.helper()
	log := &bytes.Buffer{}
	h.Log = log
	h.GuardRoot = recordingGuard(&events, map[string]error{tr.jailRoot: errors.New("operation not permitted")})
	h.Mounter = orderMounter{inner: tr.mounter, events: &events}
	if err := h.Bind(ftpReq()); err != nil {
		t.Fatal(err)
	}
	files := filepath.Join(tr.jailRoot, "anna-uploads", "files")
	want := []string{"guard " + tr.jailRoot, "bind " + files, "unlock " + tr.jailRoot}
	if strings.Join(events, "\n") != strings.Join(want, "\n") {
		t.Fatalf("events %q, want %q", events, want)
	}
	if tr.mounter.bound[files] != tr.folder {
		t.Fatalf("not bound: %v", tr.mounter.bound)
	}
	if !strings.Contains(log.String(), "celikpanel-ftp: "+tr.jailRoot+" could not be made a mount point of its own") ||
		!strings.Contains(log.String(), fileaccess.LoginUnit("anna-uploads")+" starts as before") {
		t.Fatalf("journal:\n%s", log.String())
	}
}

// TestProductionHelpersGuardTheRoots (R4c): the units' helper and the logins'
// helper guard the roots, and the bind step knows the views' root.
func TestProductionHelpersGuardTheRoots(t *testing.T) {
	p := ProductionHelper(nil)
	if p.GuardRoot == nil || p.AccessRoot != fileaccess.AccessRoot() || p.MountRoot != sitesandbox.MountRoot {
		t.Fatalf("the bind step: guard %v, views' root %q, root %q", p.GuardRoot != nil, p.AccessRoot, p.MountRoot)
	}
	if ProductionFTPHelper(nil).GuardRoot == nil {
		t.Fatal("ftp-bind does not guard the jails' root")
	}
}
