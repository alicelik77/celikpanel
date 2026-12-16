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

// TestTheBindStepMakesTheRootsPrivateBeforeItBinds (R4c): before a site
// unit's bind, the logins' root and the views' root are made private mount
// points of their own, and the sandbox root's lock is held from its own
// guard to the end of the bind below it.
func TestTheBindStepMakesTheRootsPrivateBeforeItBinds(t *testing.T) {
	tr := newTree(t)
	var events []string
	h := tr.helper(tr.uid)
	h.LoginJailRoot = filepath.Join(t.TempDir(), "celikpanel-ftp")
	h.AccessRoot = t.TempDir()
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
	// A views' root that does not exist is left alone (nothing is mounted
	// below it, and the Agent makes it before the first view).
	events = nil
	h.AccessRoot = filepath.Join(t.TempDir(), "access")
	if err := h.Start(startReq()); err != nil {
		t.Fatal(err)
	}
	for _, e := range events {
		if strings.Contains(e, h.AccessRoot) {
			t.Fatalf("a missing views' root was guarded: %q", events)
		}
	}
}

// TestARootThatCannotBePrivateStillLetsTheUnitStart (R4c): the unit starts as
// before (D-022, the site keeps running), and its journal says the reason, that
// it starts as before, who looks and how, in English and Turkish.
func TestARootThatCannotBePrivateStillLetsTheUnitStart(t *testing.T) {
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
		"celikpanel-sandbox: " + tr.mountRoot + " could not be made a mount point of its own (operation not permitted)",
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

// TestTheLoginsJailIsMadeBelowAPrivateRoot (R4c): ftp-bind guards the jails'
// root before it binds below it and holds the lock to the end of the bind; a
// failure is said and the jail is made as before.
func TestTheLoginsJailIsMadeBelowAPrivateRoot(t *testing.T) {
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
