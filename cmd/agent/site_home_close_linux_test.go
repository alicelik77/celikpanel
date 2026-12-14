//go:build linux

package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/unix"
)

// Review SF2 on the real file system (root only): the home's top folder is
// made root's 0700 on a descriptor, a link at the home's name is never
// followed, the mark is still read afterwards (a retried deletion proves it),
// and a home the walk cannot remove (a mount inside) stays root's 0700.

const siteHomeCloseTestUID = 64918

func siteHomeCloseFixture(t *testing.T) (parent, home string) {
	t.Helper()
	if os.Geteuid() != 0 {
		t.Skip("needs root to give folders to another uid and to root")
	}
	parent = t.TempDir()
	home = filepath.Join(parent, "example.test")
	if err := os.MkdirAll(filepath.Join(home, "public_html"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, "public_html", "index.php"), []byte("<?php\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{home, filepath.Join(home, "public_html"), filepath.Join(home, "public_html", "index.php")} {
		if err := os.Chown(path, siteHomeCloseTestUID, siteHomeCloseTestUID); err != nil {
			t.Fatal(err)
		}
	}
	return parent, home
}

func requireRootClosed(t *testing.T, home string) {
	t.Helper()
	var st unix.Stat_t
	if err := unix.Lstat(home, &st); err != nil {
		t.Fatal(err)
	}
	if st.Uid != 0 || st.Gid != 0 || st.Mode&0o7777 != 0o700 || st.Mode&unix.S_IFMT != unix.S_IFDIR {
		t.Fatalf("%s is uid %d gid %d mode %o, not root's 0700", home, st.Uid, st.Gid, st.Mode&0o7777)
	}
}

func TestTheHomeOfADeletedSiteBecomesRootsAndClosed(t *testing.T) {
	_, home := siteHomeCloseFixture(t)
	mark := siteHomeMark{DomainID: 11, Creation: testCreationID}
	markable := true
	if err := writeSiteHomeMark(home, mark); err != nil {
		if !errors.Is(err, unix.ENOTSUP) && !errors.Is(err, unix.EOPNOTSUPP) {
			t.Fatal(err)
		}
		markable = false
	}
	if err := closeSiteHomeToRoot(home); err != nil {
		t.Fatal(err)
	}
	requireRootClosed(t, home)
	// What is inside keeps its owner; only the top is closed.
	var inner unix.Stat_t
	if err := unix.Lstat(filepath.Join(home, "public_html"), &inner); err != nil || inner.Uid != siteHomeCloseTestUID {
		t.Fatalf("inside: %+v %v", inner, err)
	}
	if markable {
		// A retried deletion proves the mark of a closed home.
		if got := proveSiteHome(siteStepExists, readSiteHomeMark, home, 11, ""); got != siteHomeOurs {
			t.Fatalf("the closed home's proof: %v", got)
		}
	}
	// Closing again is harmless; a home that is gone is not an error.
	if err := closeSiteHomeToRoot(home); err != nil {
		t.Fatal(err)
	}
	if err := removeSiteHomeByWalk(home); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(home); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the home is still there: %v", err)
	}
	if err := closeSiteHomeToRoot(home); err != nil {
		t.Fatalf("an absent home: %v", err)
	}
}

func TestClosingTheHomeNeverFollowsALinkAtItsName(t *testing.T) {
	parent, home := siteHomeCloseFixture(t)
	elsewhere := filepath.Join(parent, "elsewhere")
	if err := os.Mkdir(elsewhere, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chown(elsewhere, siteHomeCloseTestUID, siteHomeCloseTestUID); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(home); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(elsewhere, home); err != nil {
		t.Fatal(err)
	}
	if err := closeSiteHomeToRoot(home); err == nil {
		t.Fatal("a link at the home's name was accepted")
	}
	var st unix.Stat_t
	if err := unix.Lstat(elsewhere, &st); err != nil || st.Uid != siteHomeCloseTestUID || st.Mode&0o7777 != 0o755 {
		t.Fatalf("the link's target was changed: %+v %v", st, err)
	}
}

func TestAHomeThatCannotBeRemovedStaysRootsAndClosed(t *testing.T) {
	_, home := siteHomeCloseFixture(t)
	attached := filepath.Join(home, "public_html", "attached")
	if err := os.Mkdir(attached, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := unix.Mount("tmpfs", attached, "tmpfs", 0, "size=1m"); err != nil {
		t.Skipf("cannot mount a test file system here: %v", err)
	}
	t.Cleanup(func() { _ = unix.Unmount(attached, unix.MNT_DETACH) })
	if err := os.WriteFile(filepath.Join(attached, "kept"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := closeSiteHomeToRoot(home); err != nil {
		t.Fatal(err)
	}
	err := removeSiteHomeByWalk(home)
	if !errors.Is(err, errTreeWalkAttached) {
		t.Fatalf("the walk over a mount: %v", err)
	}
	requireRootClosed(t, home)
	if _, err := os.Stat(filepath.Join(attached, "kept")); err != nil {
		t.Fatalf("the walk went into the mount: %v", err)
	}
}
