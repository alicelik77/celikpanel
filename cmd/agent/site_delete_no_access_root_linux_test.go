//go:build linux

package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/alicelik/celikpanel/internal/fileaccess"
	"golang.org/x/sys/unix"
)

// 18 December 2026, first-setup check on a fresh Ubuntu 26.04 server: until
// file access had been saved once, /var/www/celikpanel/access did not exist,
// and a site's deletion stopped at "file access folder" every time, Retry
// too. An absent access folder holds nothing of the site: the removal is
// done. Only "does not exist" is done, and only for the access folder; a link
// (live or dangling) or a file in the folder's place is refused as before,
// and an absent sites folder stays an error (its disk may not be mounted).

// The real path: on a machine without the access folder (a test runner, or a
// fresh server) the account's root is removed without an error, and the
// whole step a site's deletion takes (forgetFileAccessView) passes.
func TestASiteDeletionWithoutTheAccessFolderIsDone(t *testing.T) {
	if _, err := os.Lstat(fileaccess.AccessRoot()); !errors.Is(err, os.ErrNotExist) {
		t.Skipf("%s exists here (%v); the case needs a machine without it", fileaccess.AccessRoot(), err)
	}
	if err := removeFileAccessViewRoot("delx2604_test"); err != nil {
		t.Fatalf("the account's root on a server without the access folder: %v", err)
	}
	if err := forgetFileAccessView("delx2604_test"); err != nil {
		t.Fatalf("the deletion's file access step on a server without the access folder: %v", err)
	}
	if _, err := os.Lstat(fileaccess.AccessRoot()); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the removal made %s: %v", fileaccess.AccessRoot(), err)
	}
}

// The same rule on a folder the test owns: an absent access folder (and an
// absent folder above it) is nothing to remove.
func TestAnAbsentAccessFolderIsNothingToRemove(t *testing.T) {
	trustTestOwner(t)
	base := t.TempDir()
	for _, access := range []string{
		filepath.Join(base, "access"),
		filepath.Join(base, "celikpanel", "access"),
	} {
		if err := removeAccountRootBeneath(access, "delx2604_test"); err != nil {
			t.Fatalf("%s: %v", access, err)
		}
		if _, err := os.Lstat(access); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("%s was made: %v", access, err)
		}
	}
}

// The rule is the access folder's only. An absent sites folder stays an
// error: closing the home to root stops there, so the deletion keeps the
// account while the disk that holds the sites may not be mounted (D-053,
// review SF2), and the home's removal does not answer "removed" for files it
// could not see. The guarded removal walk answers an absent parent as before.
func TestAnAbsentSitesFolderStaysAnError(t *testing.T) {
	trustTestOwner(t)
	base := t.TempDir()
	home := filepath.Join(base, "sites", "delx2604.test")
	if err := closeSiteHomeToRoot(home); !errors.Is(err, unix.ENOENT) {
		t.Fatalf("closing a home whose sites folder is absent: want the error, got %v", err)
	}
	if err := removeSiteHomeByWalk(home); !errors.Is(err, unix.ENOENT) {
		t.Fatalf("removing a home whose sites folder is absent: want the error, got %v", err)
	}
	if err := removeTreeBeneath(filepath.Join(base, "access"), "delx2604_test"); !errors.Is(err, unix.ENOENT) {
		t.Fatalf("the guarded removal under an absent parent: want the error, got %v", err)
	}
}

// A link in the access folder's place, dangling or to a real folder, is
// refused and nothing behind it is removed; a file in its place is refused.
func TestAnAccessFolderReplacedByALinkOrAFileIsRefused(t *testing.T) {
	trustTestOwner(t)
	base := t.TempDir()
	elsewhere := filepath.Join(base, "elsewhere")
	kept := filepath.Join(elsewhere, "delx2604_test")
	if err := os.MkdirAll(kept, 0o750); err != nil {
		t.Fatal(err)
	}
	precious := filepath.Join(kept, "keep")
	if err := os.WriteFile(precious, []byte("precious"), 0o640); err != nil {
		t.Fatal(err)
	}
	live := filepath.Join(base, "access-live")
	if err := os.Symlink(elsewhere, live); err != nil {
		t.Fatal(err)
	}
	dangling := filepath.Join(base, "access-dangling")
	if err := os.Symlink(filepath.Join(base, "nowhere"), dangling); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(base, "access-file")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	for name, access := range map[string]string{"live link": live, "dangling link": dangling, "file": file} {
		if err := removeAccountRootBeneath(access, "delx2604_test"); !errors.Is(err, errTreeWalkUntrusted) {
			t.Fatalf("%s in the access folder's place: want the untrusted refusal, got %v", name, err)
		}
	}
	if content, err := os.ReadFile(precious); err != nil || string(content) != "precious" {
		t.Fatalf("a file behind the link was touched: %q %v", content, err)
	}
	if _, err := os.Lstat(filepath.Join(base, "nowhere")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the dangling link's target was made: %v", err)
	}
	if err := closeSiteHomeToRoot(filepath.Join(dangling, "delx2604.test")); !errors.Is(err, errTreeWalkUntrusted) {
		t.Fatalf("a dangling link in the sites folder's place: want the untrusted refusal, got %v", err)
	}
}

// Only "does not exist" counts as absent: a folder that cannot be read, or
// the untrusted refusal, stays the error it is.
func TestOnlyANotExistingFolderCountsAsAbsent(t *testing.T) {
	for name, c := range map[string]struct {
		err  error
		want bool
	}{
		"not there":  {fmt.Errorf("open /x: %w", unix.ENOENT), true},
		"unreadable": {fmt.Errorf("open /x: %w", unix.EACCES), false},
		"no openat2": {fmt.Errorf("open /x: %w", unix.ENOSYS), false},
		"untrusted":  {&treeWalkError{errTreeWalkUntrusted, "/x"}, false},
		"no error":   {nil, false},
	} {
		if got := treeWalkParentAbsent(c.err); got != c.want {
			t.Fatalf("%s: absent %v, want %v", name, got, c.want)
		}
	}
	if os.Geteuid() == 0 {
		return // root passes the folder's permissions; the real case needs another account
	}
	trustTestOwner(t)
	base := t.TempDir()
	closed := filepath.Join(base, "closed")
	if err := os.Mkdir(closed, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(closed, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(closed, 0o700) })
	if err := removeAccountRootBeneath(filepath.Join(closed, "access"), "delx2604_test"); err == nil {
		t.Fatal("an access folder behind a folder that cannot be read was taken as absent")
	}
}

// An account folder that exists in the access folder is removed as before.
func TestAnExistingAccountRootIsRemoved(t *testing.T) {
	trustTestOwner(t)
	base := t.TempDir()
	access := filepath.Join(base, "access")
	account := filepath.Join(access, "delx2604_test")
	if err := os.MkdirAll(filepath.Join(account, "tmp"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(account, "tmp", "f"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	other := filepath.Join(access, "other_test")
	if err := os.Mkdir(other, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := removeAccountRootBeneath(access, "delx2604_test"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(account); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the account folder stayed: %v", err)
	}
	if _, err := os.Lstat(other); err != nil {
		t.Fatalf("another account's folder was touched: %v", err)
	}
}
