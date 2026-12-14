//go:build linux

package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/unix"
)

// Removing an account's root never enters the site's folder attached in it,
// even when the mount appears after the mount table was read: a bind mount
// of the same file system has the same device number, so the walk's
// RESOLVE_NO_XDEV and the folder's mount attribute on its descriptor are what
// stop it (docs/FILE-ACCESS-VIEW.md, the ends). Needs root to make a real
// bind mount; skipped otherwise.
func TestRemoveTreeBeneathNeverEntersAnAttachedFolder(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("a bind mount needs root")
	}
	trustTestOwner(t)
	base := t.TempDir()
	home := filepath.Join(base, "home")
	root := filepath.Join(base, "root")
	point := filepath.Join(root, "example.com")
	for _, dir := range []string{home, point} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	precious := filepath.Join(home, "index.html")
	if err := os.WriteFile(precious, []byte("site"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := unix.Mount(home, point, "", unix.MS_BIND, ""); err != nil {
		t.Skipf("bind mount not possible here: %v", err)
	}
	t.Cleanup(func() { _ = unix.Unmount(point, unix.MNT_DETACH) })
	if err := removeTreeBeneath(base, "root"); !errors.Is(err, errTreeWalkAttached) {
		t.Fatalf("the removal went on through an attached folder: %v", err)
	}
	if _, err := os.Stat(precious); err != nil {
		t.Fatalf("the site's file is gone: %v", err)
	}
	// Once nothing is attached, the root goes.
	if err := unix.Unmount(point, 0); err != nil {
		t.Fatal(err)
	}
	if err := removeTreeBeneath(base, "root"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(root); !os.IsNotExist(err) {
		t.Fatalf("the root stayed: %v", err)
	}
	if _, err := os.Stat(precious); err != nil {
		t.Fatalf("the site's file is gone: %v", err)
	}
}
