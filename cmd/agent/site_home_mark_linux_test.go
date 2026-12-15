//go:build linux

package main

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"golang.org/x/sys/unix"
)

// Review A-M6: a deletion removes its own domain's staging folders only.
func TestSiteStagingNamesAreKeyedByTheDomainID(t *testing.T) {
	for name, want := range map[string]bool{
		".wordpress-stage-11-123456": true, ".app-stage-11-abc": true,
		".wordpress-stage-111-123456": false, ".app-stage-1-abc": false, ".app-stage-11-": false,
		"example.test": false, ".restore-stage-11-x": false, ".app-stage-11": false,
	} {
		if siteStagingNameOf(name, "11") != want {
			t.Errorf("%s: %t", name, !want)
		}
	}
}

// The mark is root's alone (D-053): the site's account owns its home, and
// still cannot read, set, change or remove the mark. Run as root: the account
// is played by one thread of the test that has given up root (its other
// threads keep it), so nothing outside the test's own folder is touched.
func TestSiteHomeMarkIsOutOfTheSiteAccountsReach(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("needs root: a trusted extended attribute and a changed thread identity")
	}
	const account = 65534
	// The account can reach the folder (the test's folders are root's 0700).
	parent := t.TempDir()
	for _, dir := range []string{filepath.Dir(parent), parent} {
		if err := os.Chmod(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	home := filepath.Join(parent, "example.test")
	if err := os.Mkdir(home, 0o750); err != nil {
		t.Fatal(err)
	}
	mark := siteHomeMark{DomainID: 11, Creation: testCreationID}
	if err := writeSiteHomeMark(home, mark); err != nil {
		if errors.Is(err, unix.ENOTSUP) || errors.Is(err, unix.EOPNOTSUPP) {
			t.Skipf("this file system holds no trusted attributes: %v", err)
		}
		t.Fatal(err)
	}
	// The site's account owns its home, as on a server.
	if err := os.Chown(home, account, account); err != nil {
		t.Fatal(err)
	}
	// A second mark is never written over the first.
	if err := writeSiteHomeMark(home, siteHomeMark{DomainID: 12, Creation: testCreationID}); !errors.Is(err, unix.EEXIST) {
		t.Fatalf("a second mark: %v", err)
	}

	type outcome struct{ read, set, replace, remove error }
	done := make(chan outcome)
	go func() {
		// This thread becomes the account and is never given back: the
		// runtime ends it when the goroutine returns while it is locked.
		runtime.LockOSThread()
		var got outcome
		if _, _, errno := unix.RawSyscall(unix.SYS_SETRESGID, account, account, account); errno != 0 {
			got.read = errno
			done <- got
			return
		}
		if _, _, errno := unix.RawSyscall(unix.SYS_SETRESUID, account, account, account); errno != 0 {
			got.read = errno
			done <- got
			return
		}
		buf := make([]byte, 256)
		_, got.read = unix.Lgetxattr(home, siteHomeMarkAttr, buf)
		got.set = unix.Lsetxattr(home, "trusted.celikpanel.other", []byte("v1 domain=12 creation="+testCreationID), unix.XATTR_CREATE)
		got.replace = unix.Lsetxattr(home, siteHomeMarkAttr, []byte("v1 domain=12 creation="+testCreationID), unix.XATTR_REPLACE)
		got.remove = unix.Lremovexattr(home, siteHomeMarkAttr)
		done <- got
	}()
	got := <-done
	if !errors.Is(got.read, unix.ENODATA) {
		t.Fatalf("the account read the mark: %v", got.read)
	}
	for name, err := range map[string]error{"set": got.set, "replace": got.replace, "remove": got.remove} {
		if !errors.Is(err, unix.EPERM) {
			t.Fatalf("%s as the account: %v", name, err)
		}
	}
	if read, err := readSiteHomeMark(home); err != nil || read != mark {
		t.Fatalf("after the account's attempts: %+v %v", read, err)
	}
}
