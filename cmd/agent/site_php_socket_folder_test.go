//go:build linux

package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/sandboxbind"
)

// removeSocketFolderAsThisTest is the Agent's removal of the socket folder
// (sandboxbind's, by descriptors and bounded) with this test's account as
// root (alpha.157 eighth fix round).
func removeSocketFolderAsThisTest(root string, siteID int) (string, error) {
	return sandboxbind.PHPSocketLock{Root: root, RootUID: uint32(os.Getuid()), RootGID: uint32(os.Getgid())}.RemoveSiteFolder(siteID)
}

// alpha.157 seventh fix round (4 Dec 2026): the unit has no RuntimeDirectory=
// any more, so systemd removes nothing under /run/celikphp/<id>; its root
// steps make, lock and clear it. The lab's D2: after a refused creation
// "Nothing was left behind" left an empty /run/celikphp/<id>. A creation's
// rollback and a deletion now leave no /run/celikphp/<id>, also with a
// listening folder fpm inside, root's (locked, holding the master's socket and
// the published name) or the account's (holding what the site's programs put
// there: files, links, folders). Here everything belongs to this test's
// account; on a server the Agent is root, which removes either owner's
// entries. No link is followed: its target stays.

// plantSocketFolder makes h.runtime/12 as a start leaves it and returns a file
// outside it that links inside point at.
func plantSocketFolder(t *testing.T, h *perSitePHPHost, accountFilled bool) string {
	t.Helper()
	site := filepath.Join(h.runtime, "12")
	fpm := filepath.Join(site, "fpm")
	if err := os.MkdirAll(fpm, 0o755); err != nil {
		t.Fatal(err)
	}
	elsewhere := t.TempDir()
	outside := filepath.Join(elsewhere, "outside")
	if err := os.WriteFile(outside, []byte("kept"), 0o600); err != nil {
		t.Fatal(err)
	}
	if !accountFilled {
		// The lock's state: fpm root's 0711 with the master's socket, and the
		// published name (a regular file stands for the socket here).
		if err := os.WriteFile(filepath.Join(fpm, "php.sock"), nil, 0o660); err != nil {
			t.Fatal(err)
		}
		if err := os.Link(filepath.Join(fpm, "php.sock"), filepath.Join(site, "php.sock")); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(fpm, 0o711); err != nil {
			t.Fatal(err)
		}
		return outside
	}
	// The account's folder, filled by the site's programs.
	if err := os.WriteFile(filepath.Join(fpm, "fill"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	for name, target := range map[string]string{"link": outside, "dirlink": elsewhere} {
		if err := os.Symlink(target, filepath.Join(fpm, name)); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Join(fpm, "a", "b"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(elsewhere, filepath.Join(fpm, "a", "b", "up")); err != nil {
		t.Fatal(err)
	}
	return outside
}

func noSocketFolderLeft(t *testing.T, h *perSitePHPHost, outside string) {
	t.Helper()
	if _, err := os.Lstat(filepath.Join(h.runtime, "12")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the socket folder is left: %v", err)
	}
	if got, err := os.ReadFile(outside); err != nil || string(got) != "kept" {
		t.Fatalf("a link's target was touched: %q %v", got, err)
	}
}

func TestACreationsRollbackLeavesNoSocketFolder(t *testing.T) {
	for _, failure := range []struct {
		name string
		set  func(*perSitePHPHost)
	}{
		{"the start fails", func(h *perSitePHPHost) { h.failOn = "start" }},
		{"the proof fails", func(h *perSitePHPHost) { h.proofFails = true }},
		{"the ping does not answer", func(h *perSitePHPHost) { h.pingFails = true }},
	} {
		for _, accountFilled := range []bool{false, true} {
			name := failure.name + map[bool]string{false: ", fpm locked by root", true: ", fpm filled by the account"}[accountFilled]
			t.Run(name, func(t *testing.T) {
				h := fakePerSitePHPHost(t)
				failure.set(h)
				outside := plantSocketFolder(t, h, accountFilled)
				err := writePerSitePHPService(context.Background(), perSitePHPFixtureRequest())
				var e *perSitePHPError
				if !errors.As(err, &e) || !e.Undone {
					t.Fatalf("error = %v, want an undone failure", err)
				}
				noSocketFolderLeft(t, h, outside)
			})
		}
	}
	// A service whose stop failed in the undo keeps its folder (it may run).
	h := fakePerSitePHPHost(t)
	h.proofFails, h.failOn = true, "disable"
	plantSocketFolder(t, h, false)
	if err := writePerSitePHPService(context.Background(), perSitePHPFixtureRequest()); err == nil {
		t.Fatal("the failure was not reported")
	}
	if _, err := os.Lstat(filepath.Join(h.runtime, "12", "php.sock")); err != nil {
		t.Fatalf("the folder of a service that may still run was removed: %v", err)
	}
	// A running service that Apply did not start keeps its folder when Apply
	// fails (the undo stops nothing it did not start).
	h = fakePerSitePHPHost(t)
	if err := writePerSitePHPService(context.Background(), perSitePHPFixtureRequest()); err != nil {
		t.Fatal(err)
	}
	h.active, h.unitFileState, h.pingFails = "active", "enabled", true
	plantSocketFolder(t, h, false)
	if err := writePerSitePHPService(context.Background(), perSitePHPFixtureRequest()); err == nil {
		t.Fatal("the failure was not reported")
	}
	if _, err := os.Lstat(filepath.Join(h.runtime, "12", "php.sock")); err != nil {
		t.Fatalf("a running service's folder was removed: %v", err)
	}
}

func TestADeletionLeavesNoSocketFolderWithItsListeningFolder(t *testing.T) {
	for _, accountFilled := range []bool{false, true} {
		t.Run(map[bool]string{false: "fpm locked by root", true: "fpm filled by the account"}[accountFilled], func(t *testing.T) {
			h := fakePerSitePHPHost(t)
			if err := writePerSitePHPService(context.Background(), perSitePHPFixtureRequest()); err != nil {
				t.Fatal(err)
			}
			outside := plantSocketFolder(t, h, accountFilled)
			if _, err := removePerSitePHPService(12); err != nil {
				t.Fatal(err)
			}
			noSocketFolderLeft(t, h, outside)
		})
	}
	// The rollback's removal after an undo that already took the files back:
	// the folder still goes, with no systemctl call that changes anything...
	h := fakePerSitePHPHost(t)
	outside := plantSocketFolder(t, h, true)
	if aside, err := removePerSitePHPService(12); err != nil || aside != nil || len(h.calls) != 0 {
		t.Fatalf("no files, a socket folder: %v %v %q", aside, err, h.calls)
	}
	noSocketFolderLeft(t, h, outside)
	// ...but never under a service that still runs.
	h = fakePerSitePHPHost(t)
	plantSocketFolder(t, h, false)
	h.active = "active"
	if _, err := removePerSitePHPService(12); err == nil || !strings.Contains(err.Error(), "still active") {
		t.Fatalf("error = %v", err)
	}
	if _, err := os.Lstat(filepath.Join(h.runtime, "12", "php.sock")); err != nil {
		t.Fatalf("a running service's socket folder was removed: %v", err)
	}
}
