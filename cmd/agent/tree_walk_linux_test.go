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

// makeDeepChain makes <base>/root/d/d/... depth folders deep by descriptor
// (a path that long cannot be named), with a file in the deepest folder.
func makeDeepChain(t *testing.T, base string, depth int) {
	t.Helper()
	if err := os.Mkdir(filepath.Join(base, "root"), 0o755); err != nil {
		t.Fatal(err)
	}
	fd, err := unix.Open(filepath.Join(base, "root"), unix.O_RDONLY|unix.O_DIRECTORY|unix.O_CLOEXEC, 0)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < depth; i++ {
		if err := unix.Mkdirat(fd, "d", 0o755); err != nil {
			unix.Close(fd)
			t.Fatal(err)
		}
		next, err := unix.Openat(fd, "d", unix.O_RDONLY|unix.O_DIRECTORY|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
		unix.Close(fd)
		if err != nil {
			t.Fatal(err)
		}
		fd = next
	}
	file, err := unix.Openat(fd, "deepest", unix.O_CREAT|unix.O_WRONLY|unix.O_CLOEXEC, 0o644)
	unix.Close(fd)
	if err != nil {
		t.Fatal(err)
	}
	unix.Close(file)
}

// openDescriptors counts this process's open descriptors.
func openDescriptors(t *testing.T) int {
	entries, err := os.ReadDir("/proc/self/fd")
	if err != nil {
		t.Fatal(err)
	}
	return len(entries)
}

// S1 (14 December 2026): there is no depth at which a removal stops for
// good. A tree 200 deep and one 5000 deep are removed completely in one
// call, and the walk never holds more than a bounded number of descriptors.
func TestRemoveTreeBeneathRemovesAnyDepthWithBoundedDescriptors(t *testing.T) {
	trustTestOwner(t)
	for _, depth := range []int{200, 5000} {
		base := t.TempDir()
		makeDeepChain(t, base, depth)
		before := openDescriptors(t)
		most, calls := 0, 0
		saved := treeWalkListed
		treeWalkListed = func(int, string) {
			// Every open of the walk passes here; the deep tree is sampled
			// (every 7th) so that reading /proc does not dominate the test.
			calls++
			if depth > 200 && calls%7 != 0 {
				return
			}
			if n := openDescriptors(t); n > most {
				most = n
			}
		}
		err := removeTreeBeneath(base, "root")
		treeWalkListed = saved
		if err != nil {
			t.Fatalf("depth %d: %v", depth, err)
		}
		if _, err := os.Lstat(filepath.Join(base, "root")); !os.IsNotExist(err) {
			t.Fatalf("depth %d: the root stayed: %v", depth, err)
		}
		// The trusted parent, the chain's open folders and the listing of
		// /proc/self/fd itself.
		if limit := before + treeWalkOpenChain + 4; most > limit {
			t.Fatalf("depth %d: %d descriptors open during the walk, more than %d", depth, most, limit)
		}
		if after := openDescriptors(t); after > before {
			t.Fatalf("depth %d: %d descriptors left open", depth, after-before)
		}
	}
}

// A walk stopped by the entries bound removed every entry it looked at:
// the next attempt goes on, and the attempts finish.
func TestRemoveTreeBeneathMakesProgressAtTheEntriesBound(t *testing.T) {
	trustTestOwner(t)
	base, _, _ := makeJailTmp(t)
	many := filepath.Join(base, "root", "tmp", "many")
	if err := os.Mkdir(many, 0o755); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 40; i++ {
		if err := os.WriteFile(filepath.Join(many, "f"+strings.Repeat("x", i)), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	saved := treeWalkMaxEntries
	treeWalkMaxEntries = 10
	t.Cleanup(func() { treeWalkMaxEntries = saved })
	count := func() int {
		n := 0
		_ = filepath.Walk(filepath.Join(base, "root"), func(string, os.FileInfo, error) error { n++; return nil })
		return n
	}
	left := count()
	for attempt := 1; ; attempt++ {
		err := removeTreeBeneath(base, "root")
		if err == nil {
			break
		}
		if !errors.Is(err, errTreeWalkBounds) {
			t.Fatalf("attempt %d: %v", attempt, err)
		}
		now := count()
		if now >= left {
			t.Fatalf("attempt %d removed nothing: %d entries left", attempt, now)
		}
		left = now
		if attempt > 20 {
			t.Fatal("the attempts do not finish")
		}
	}
	if _, err := os.Lstat(filepath.Join(base, "root")); !os.IsNotExist(err) {
		t.Fatalf("the root stayed: %v", err)
	}
}

// MINOR 7: a folder swapped for ANOTHER REAL folder between being listed
// and being opened is not entered: the device and inode comparison catches
// it, the walk is typed "changed", and the folder swapped in is untouched.
func TestRemoveTreeBeneathRefusesAFolderSwappedForAnotherRealFolder(t *testing.T) {
	trustTestOwner(t)
	base, outside, precious := makeJailTmp(t)
	a := filepath.Join(base, "root", "tmp", "a")
	swapped := false
	saved := treeWalkListed
	treeWalkListed = func(parentFD int, name string) {
		if name == "b" && !swapped {
			swapped = true
			if err := os.Rename(filepath.Join(a, "b"), filepath.Join(base, "b-moved")); err != nil {
				t.Errorf("rename: %v", err)
			}
			if err := os.Rename(outside, filepath.Join(a, "b")); err != nil {
				t.Errorf("swap: %v", err)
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
	moved := filepath.Join(a, "b", "passwd")
	if content, readErr := os.ReadFile(moved); readErr != nil || string(content) != "precious" {
		t.Fatalf("the folder swapped in was touched: %q %v (%s)", content, readErr, precious)
	}
	if info, statErr := os.Stat(filepath.Join(a, "b")); statErr != nil || info.Mode().Perm() != 0o750 {
		t.Fatalf("the folder swapped in changed: %v %v", info, statErr)
	}
}

// A folder of the chain swapped for another real folder while the walk is
// deeper down is caught when the walk comes back up to it (it is opened
// again from above and compared): typed "changed", the folder swapped in
// and its file untouched.
func TestRemoveTreeBeneathCatchesASwapAboveTheOpenChain(t *testing.T) {
	trustTestOwner(t)
	base := t.TempDir()
	makeDeepChain(t, base, treeWalkOpenChain*3)
	marker := filepath.Join(base, "marker")
	if err := os.Mkdir(marker, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(marker, "keep"), []byte("keep"), 0o640); err != nil {
		t.Fatal(err)
	}
	// The folder swapped in has the same shape as the chain down to the last
	// closed folder (levels 3 to 32 of root/d/...: the 16 deepest stay open),
	// so names alone lead the walk through it: only the device and inode
	// comparison of every folder opened again tells it apart.
	replica := marker
	for i := 0; i < treeWalkOpenChain*3-treeWalkOpenChain-2; i++ {
		replica = filepath.Join(replica, "d")
	}
	if err := os.MkdirAll(replica, 0o750); err != nil {
		t.Fatal(err)
	}
	// root/d/d: the second folder of the chain, closed while the walk is at
	// the bottom.
	second := filepath.Join(base, "root", "d", "d")
	seen := 0
	swapped := false
	saved := treeWalkListed
	treeWalkListed = func(int, string) {
		seen++
		if seen == treeWalkOpenChain*3 && !swapped {
			swapped = true
			if err := os.Rename(second, filepath.Join(base, "second-moved")); err != nil {
				t.Errorf("rename: %v", err)
			}
			if err := os.Rename(marker, second); err != nil {
				t.Errorf("swap: %v", err)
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
	if content, readErr := os.ReadFile(filepath.Join(second, "keep")); readErr != nil || string(content) != "keep" {
		t.Fatalf("the folder swapped in was touched: %q %v", content, readErr)
	}
	swappedReplica := filepath.Join(second, strings.TrimPrefix(replica, marker))
	if _, statErr := os.Stat(swappedReplica); statErr != nil {
		t.Fatalf("the folders in the folder swapped in were touched: %v", statErr)
	}
}

// MINOR 7: a bind mount inside the tree is never entered and never removed:
// the walk answers "attached" and the bind's source is untouched.
func TestRemoveTreeBeneathLeavesABindMountInside(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("a bind mount needs root")
	}
	trustTestOwner(t)
	base, outside, precious := makeJailTmp(t)
	point := filepath.Join(base, "root", "tmp", "bound")
	if err := os.Mkdir(point, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := unix.Mount(outside, point, "", unix.MS_BIND, ""); err != nil {
		t.Skipf("bind mount: %v", err)
	}
	t.Cleanup(func() { _ = unix.Unmount(point, unix.MNT_DETACH) })
	if err := removeTreeBeneath(base, "root"); !errors.Is(err, errTreeWalkAttached) {
		t.Fatalf("want the typed attached failure, got %v", err)
	}
	if content, err := os.ReadFile(precious); err != nil || string(content) != "precious" {
		t.Fatalf("the bind's source was touched: %q %v", content, err)
	}
	if content, err := os.ReadFile(filepath.Join(point, "passwd")); err != nil || string(content) != "precious" {
		t.Fatalf("the bind was entered: %q %v", content, err)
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
