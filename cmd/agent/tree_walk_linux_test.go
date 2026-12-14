//go:build linux

package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/unix"
)

// trustTestOwner lets the trusted walk accept the folders the test itself
// made (t.TempDir is the test user's, below a sticky /tmp).
func trustTestOwner(t *testing.T) {
	t.Helper()
	saved := treeWalkTrustedOwner
	treeWalkTrustedOwner = uint32(os.Geteuid())
	t.Cleanup(func() { treeWalkTrustedOwner = saved })
}

// makeJailTmp makes <base>/root/tmp/a/b with two files in b and, beside the
// root, a folder outside it with a precious file.
func makeJailTmp(t *testing.T) (base, outside, precious string) {
	t.Helper()
	base = t.TempDir()
	b := filepath.Join(base, "root", "tmp", "a", "b")
	if err := os.MkdirAll(b, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"passwd", "shadow"} {
		if err := os.WriteFile(filepath.Join(b, name), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	outside = filepath.Join(base, "outside")
	if err := os.Mkdir(outside, 0o750); err != nil {
		t.Fatal(err)
	}
	precious = filepath.Join(outside, "passwd")
	if err := os.WriteFile(precious, []byte("precious"), 0o640); err != nil {
		t.Fatal(err)
	}
	return base, outside, precious
}

// The race of review A-B1 / B-B1: between the moment a folder of the jail's
// /tmp is listed and the moment root opens it, the account renames it and
// puts a link to a folder outside the root in its place. The walk opens
// nothing through the link, changes no mode and removes nothing outside;
// it ends with the typed "changed" failure and what is left stays for the
// next attempt.
func TestRemoveTreeBeneathNeverFollowsAFolderSwappedForALink(t *testing.T) {
	trustTestOwner(t)
	base, outside, precious := makeJailTmp(t)
	a := filepath.Join(base, "root", "tmp", "a")
	swapped := false
	saved := treeWalkListed
	treeWalkListed = func(parentFD int, name string) {
		if name == "b" && !swapped {
			swapped = true
			if err := os.Rename(filepath.Join(a, "b"), filepath.Join(a, "b-moved")); err != nil {
				t.Errorf("rename: %v", err)
			}
			if err := os.Symlink(outside, filepath.Join(a, "b")); err != nil {
				t.Errorf("link: %v", err)
			}
		}
	}
	t.Cleanup(func() { treeWalkListed = saved })
	err := removeTreeBeneath(base, "root")
	if !swapped {
		t.Fatal("the seam was not reached")
	}
	if !errors.Is(err, errTreeWalkChanged) {
		t.Fatalf("want the typed changed failure, got %v", err)
	}
	if content, readErr := os.ReadFile(precious); readErr != nil || string(content) != "precious" {
		t.Fatalf("a file outside the root was touched: %q %v", content, readErr)
	}
	if info, statErr := os.Stat(outside); statErr != nil || info.Mode().Perm() != 0o750 {
		t.Fatalf("the folder outside the root changed: %v %v", info, statErr)
	}
	if info, statErr := os.Stat(precious); statErr != nil || info.Mode().Perm() != 0o640 {
		t.Fatalf("the file outside the root changed: %v %v", info, statErr)
	}
	// The next attempt removes the link itself (never its target) and the
	// rest of the root.
	treeWalkListed = saved
	if err := removeTreeBeneath(base, "root"); err != nil {
		t.Fatalf("the next attempt: %v", err)
	}
	if _, statErr := os.Lstat(filepath.Join(base, "root")); !os.IsNotExist(statErr) {
		t.Fatalf("the root stayed: %v", statErr)
	}
	if content, readErr := os.ReadFile(precious); readErr != nil || string(content) != "precious" {
		t.Fatalf("a file outside the root was touched: %q %v", content, readErr)
	}
}

// A link in the tree is removed as a link: what it points to stays.
func TestRemoveTreeBeneathRemovesALinkNotItsTarget(t *testing.T) {
	trustTestOwner(t)
	base, outside, precious := makeJailTmp(t)
	if err := os.Symlink(outside, filepath.Join(base, "root", "tmp", "to-outside")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(precious, filepath.Join(base, "root", "tmp", "a", "to-file")); err != nil {
		t.Fatal(err)
	}
	if err := removeTreeBeneath(base, "root"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.ReadFile(precious); err != nil {
		t.Fatalf("the link's target went: %v", err)
	}
}

// A folder of the account that is closed (0000) is opened on its own
// descriptor and removed; nothing else changes mode.
func TestRemoveTreeBeneathOpensAClosedFolderOnItsDescriptor(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("listing a closed folder needs root")
	}
	trustTestOwner(t)
	base, _, _ := makeJailTmp(t)
	closed := filepath.Join(base, "root", "example.com")
	if err := os.Mkdir(closed, 0); err != nil {
		t.Fatal(err)
	}
	if err := removeTreeBeneath(base, "root"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(closed); !os.IsNotExist(err) {
		t.Fatalf("the closed folder stayed: %v", err)
	}
}

// Depth is bounded: a deeper tree ends the walk typed and stays.
func TestRemoveTreeBeneathIsBounded(t *testing.T) {
	trustTestOwner(t)
	base := t.TempDir()
	deep := filepath.Join(base, "root")
	for i := 0; i <= treeWalkMaxDepth+1; i++ {
		deep = filepath.Join(deep, "d")
	}
	if err := os.MkdirAll(deep, 0o755); err != nil {
		t.Skipf("cannot make a deep tree here: %v", err)
	}
	if err := removeTreeBeneath(base, "root"); !errors.Is(err, errTreeWalkBounds) {
		t.Fatalf("want the typed bounds failure, got %v", err)
	}
	if _, err := os.Lstat(filepath.Join(base, "root")); err != nil {
		t.Fatalf("the root went although the walk stopped: %v", err)
	}
}

// The trusted walk refuses a link or a folder others can change on the way
// to the tree.
func TestRemoveTreeBeneathRefusesAnUntrustedParent(t *testing.T) {
	trustTestOwner(t)
	base, outside, precious := makeJailTmp(t)
	link := filepath.Join(base, "via-link")
	if err := os.Symlink(outside, link); err != nil {
		t.Fatal(err)
	}
	if err := removeTreeBeneath(link, "passwd"); !errors.Is(err, errTreeWalkUntrusted) {
		t.Fatalf("a link on the way was followed: %v", err)
	}
	open := filepath.Join(base, "open")
	if err := os.Mkdir(open, 0o777); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(open, 0o777); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(open, "f"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := removeTreeBeneath(open, "f"); !errors.Is(err, errTreeWalkUntrusted) {
		t.Fatalf("a folder others can change was trusted: %v", err)
	}
	if _, err := os.ReadFile(precious); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"", ".", "..", "a/b"} {
		if err := removeTreeBeneath(base, name); err == nil || !strings.Contains(err.Error(), "refusing") {
			t.Fatalf("name %q: %v", name, err)
		}
	}
}

// The measurement of a root counts what is in it, never through a link and
// never the names it is told to skip (the folder named after the domain).
func TestMeasureTreeBeneathCountsWithoutFollowingOrCrossing(t *testing.T) {
	trustTestOwner(t)
	base, outside, _ := makeJailTmp(t)
	root := filepath.Join(base, "root")
	big := make([]byte, 256*1024)
	if err := os.WriteFile(filepath.Join(root, "tmp", "big"), big, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(outside, "huge"), make([]byte, 4*1024*1024), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "tmp", "to-outside")); err != nil {
		t.Fatal(err)
	}
	site := filepath.Join(root, "example.com")
	if err := os.Mkdir(site, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(site, "site-file"), make([]byte, 4*1024*1024), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := measureTreeBeneath(root, func(name string) bool { return name == "example.com" })
	if err != nil {
		t.Fatal(err)
	}
	if got < 256*1024 {
		t.Fatalf("the jail's /tmp was not counted: %d", got)
	}
	if got >= 4*1024*1024 {
		t.Fatalf("something outside or the site's folder was counted: %d", got)
	}
	if absent, err := measureTreeBeneath(filepath.Join(base, "absent"), nil); err != nil || absent != 0 {
		t.Fatalf("an absent root: %d %v", absent, err)
	}
	if os.Geteuid() == 0 {
		// A bind of the same file system inside the root is not crossed.
		point := filepath.Join(root, "tmp", "bound")
		if err := os.Mkdir(point, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := unix.Mount(outside, point, "", unix.MS_BIND, ""); err == nil {
			t.Cleanup(func() { _ = unix.Unmount(point, unix.MNT_DETACH) })
			again, err := measureTreeBeneath(root, func(name string) bool { return name == "example.com" })
			if err != nil || again >= 4*1024*1024 {
				t.Fatalf("a bind was crossed: %d %v", again, err)
			}
		}
	}
}

// Review A-S1: the disk count of an account's access root takes only what
// the account can write (the jail's tmp), never root's copies of the jail's
// tools and never the site's folder bound there.
func TestAccessStorageCountsOnlyTheJailsTemporaryFolder(t *testing.T) {
	trustTestOwner(t)
	base, _, _ := makeJailTmp(t)
	root := filepath.Join(base, "root")
	if err := os.WriteFile(filepath.Join(root, "tmp", "stored"), make([]byte, 512*1024), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, folder := range []string{"usr", "example.com"} {
		if err := os.Mkdir(filepath.Join(root, folder), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, folder, "large"), make([]byte, 4*1024*1024), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got, err := measureAccessStorageIn(root, "example.com")
	if err != nil {
		t.Fatal(err)
	}
	if got < 512*1024 || got >= 4*1024*1024 {
		t.Fatalf("access storage %d: only the jail's tmp is the account's", got)
	}
	if none, err := measureAccessStorage("not a name", "example.com"); err != nil || none != 0 {
		t.Fatalf("an account name that names no root: %d %v", none, err)
	}
}
