//go:build linux

package sandboxbind

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

// alpha.157 eighth fix round (4 Dec 2026): the Agent removed a stopped
// service's socket folder /run/celikphp/<id> with os.RemoveAll while the site's
// account could still write inside fpm (a program whose current folder or open
// descriptor is there). os.RemoveAll re-reads a folder as long as it finds
// names, and holds a descriptor per level: a refill kept the Agent's call
// running without end (holding the security emergency lock's mutex in an
// undo), a deep chain exhausted it. RemoveSiteFolder removes by descriptors,
// never following a link, with ONE budget (1024 entries, 4 levels), each
// folder read once per pass; past it, or refilled, it leaves fpm root's 0700
// and says so. Run here as an ordinary account on temporary folders: "root"
// is this test's own account.

// remover is the removal with this test's account as root.
func (f prepareFixture) remover() PHPSocketLock {
	return PHPSocketLock{Root: f.root, RootUID: f.me, RootGID: f.rootGID}
}

// plantSite makes root/12/fpm as a start leaves it (root's folders 0755, fpm
// 0755 for the test to fill) and returns fpm.
func (f prepareFixture) plantSite(t *testing.T) string {
	t.Helper()
	if err := os.MkdirAll(f.folder, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{f.root, f.site, f.folder} {
		if err := os.Chmod(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return f.folder
}

// closedToTheAccount checks that fpm is left root's, 0700.
func (f prepareFixture) closedToTheAccount(t *testing.T) {
	t.Helper()
	st := statOf(t, f.folder)
	if st.Mode&unix.S_IFMT != unix.S_IFDIR || st.Mode&0o7777 != 0o700 || st.Uid != f.me || st.Gid != f.rootGID {
		t.Fatalf("fpm: mode %o owner %d:%d, want root's 0700 (%d:%d)", st.Mode, st.Uid, st.Gid, f.me, f.rootGID)
	}
}

// countBelow counts every entry below path, at every level.
func countBelow(t *testing.T, path string) int {
	t.Helper()
	n := -1 // path itself
	if err := filepath.WalkDir(path, func(_ string, _ fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		n++
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	return n
}

func writeFiles(t *testing.T, dir string, n int) {
	t.Helper()
	for i := 0; i < n; i++ {
		if err := os.WriteFile(filepath.Join(dir, "f"+strconv.Itoa(i)), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

// removedWhole calls the removal and checks that nothing of root/12 is left.
func (f prepareFixture) removedWhole(t *testing.T) {
	t.Helper()
	left, err := f.remover().RemoveSiteFolder(12)
	if left != "" || err != nil {
		t.Fatalf("left %q, err %v; want the folder removed whole", left, err)
	}
	if _, err := os.Lstat(f.site); !os.IsNotExist(err) {
		t.Fatalf("root/12 is left: %v", err)
	}
}

// The ordinary states are removed whole; a link is removed as a name, never
// followed. Without the change there is no such removal (the Agent's
// os.RemoveAll had no bound and no owner check).
func TestTheSocketFolderRemovalRemovesTheOrdinaryStatesWhole(t *testing.T) {
	t.Run("nothing there", func(t *testing.T) {
		f := newPrepareFixture(t)
		if left, err := f.remover().RemoveSiteFolder(12); left != "" || err != nil {
			t.Fatalf("no root folder: %q %v", left, err)
		}
		if err := os.Mkdir(f.root, 0o755); err != nil {
			t.Fatal(err)
		}
		if left, err := f.remover().RemoveSiteFolder(12); left != "" || err != nil {
			t.Fatalf("no site folder: %q %v", left, err)
		}
		if _, err := os.Lstat(f.root); err != nil {
			t.Fatalf("the root folder was touched: %v", err)
		}
		if _, err := f.remover().RemoveSiteFolder(0); err == nil {
			t.Fatal("site 0 was accepted")
		}
	})
	t.Run("a locked fpm with the socket and the published name", func(t *testing.T) {
		f := newPrepareFixture(t)
		fpm := f.plantSite(t)
		_ = listenAt(t, filepath.Join(fpm, PHPSocketName))
		if err := os.Link(filepath.Join(fpm, PHPSocketName), f.published()); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(fpm, 0o711); err != nil {
			t.Fatal(err)
		}
		f.removedWhole(t)
		if _, err := os.Lstat(f.root); err != nil {
			t.Fatalf("the root folder was touched: %v", err)
		}
	})
	t.Run("the account's fpm with files, links to outside and nested folders", func(t *testing.T) {
		f := newPrepareFixture(t)
		fpm := f.plantSite(t)
		outside := filepath.Join(f.base, "outside")
		if err := os.WriteFile(outside, []byte("kept"), 0o600); err != nil {
			t.Fatal(err)
		}
		for name, target := range map[string]string{"file-link": outside, "dir-link": f.base} {
			if err := os.Symlink(target, filepath.Join(fpm, name)); err != nil {
				t.Fatal(err)
			}
		}
		writeFiles(t, fpm, 3)
		nested := filepath.Join(fpm, "a", "b", "c", "d") // 4 levels: inside the bound
		if err := os.MkdirAll(nested, 0o755); err != nil {
			t.Fatal(err)
		}
		writeFiles(t, nested, 2)
		if err := os.Symlink(f.base, filepath.Join(nested, "up")); err != nil {
			t.Fatal(err)
		}
		f.removedWhole(t)
		if got, err := os.ReadFile(outside); err != nil || string(got) != "kept" {
			t.Fatalf("a link's target was touched: %q %v", got, err)
		}
		if entries, err := os.ReadDir(f.base); err != nil || len(entries) != 2 {
			t.Fatalf("the base folder changed: %v %v", entries, err)
		}
	})
	t.Run("exactly the bound of entries", func(t *testing.T) {
		f := newPrepareFixture(t)
		fpm := f.plantSite(t)
		for i := 0; i < 4; i++ {
			dir := filepath.Join(fpm, "d"+strconv.Itoa(i))
			if err := os.Mkdir(dir, 0o755); err != nil {
				t.Fatal(err)
			}
			writeFiles(t, dir, 255)
		}
		if n := countBelow(t, fpm); n != phpSocketRemoveEntries {
			t.Fatalf("planted %d entries", n)
		}
		f.removedWhole(t)
	})
	t.Run("the site folder is a link", func(t *testing.T) {
		f := newPrepareFixture(t)
		if err := os.Mkdir(f.root, 0o755); err != nil {
			t.Fatal(err)
		}
		target := filepath.Join(f.base, "target")
		if err := os.MkdirAll(filepath.Join(target, "fpm"), 0o755); err != nil {
			t.Fatal(err)
		}
		writeFiles(t, filepath.Join(target, "fpm"), 2)
		if err := os.Symlink(target, f.site); err != nil {
			t.Fatal(err)
		}
		f.removedWhole(t)
		if n := countBelow(t, target); n != 3 {
			t.Fatalf("the link's target was touched: %d entries", n)
		}
	})
	t.Run("fpm is a link", func(t *testing.T) {
		f := newPrepareFixture(t)
		if err := os.MkdirAll(f.site, 0o755); err != nil {
			t.Fatal(err)
		}
		writeFiles(t, f.base, 2)
		if err := os.Symlink(f.base, f.folder); err != nil {
			t.Fatal(err)
		}
		f.removedWhole(t)
		if entries, err := os.ReadDir(f.base); err != nil || len(entries) != 3 {
			t.Fatalf("the link's target was touched: %v %v", entries, err)
		}
	})
}

// A folder that is not root's alone is not touched, and the sentence names it.
func TestTheSocketFolderRemovalTouchesNothingThatIsNotRootsAlone(t *testing.T) {
	for name, open := range map[string]func(f prepareFixture) string{
		"the site folder writable by others": func(f prepareFixture) string { _ = os.Chmod(f.site, 0o777); return f.site },
		"the root folder writable by others": func(f prepareFixture) string { _ = os.Chmod(f.root, 0o757); return f.root },
	} {
		t.Run(name, func(t *testing.T) {
			f := newPrepareFixture(t)
			fpm := f.plantSite(t)
			writeFiles(t, fpm, 3)
			named := open(f)
			before := countBelow(t, f.root)
			left, err := f.remover().RemoveSiteFolder(12)
			if err != nil || !strings.Contains(left, "the folder "+named+" was left untouched") || !strings.Contains(left, "rm -r "+named) {
				t.Fatalf("left %q, err %v", left, err)
			}
			if after := countBelow(t, f.root); after != before {
				t.Fatalf("%d entries before, %d after", before, after)
			}
			if st := statOf(t, fpm); st.Mode&0o7777 != 0o755 {
				t.Fatalf("fpm was changed: %o", st.Mode)
			}
		})
	}
}

// Past the bound nothing in fpm is removed; fpm is left root's 0700 and named.
// Without the change the whole folder went (no bound): a deep chain cost one
// descriptor per level, and a refilled folder was read again without end.
func TestTheSocketFolderRemovalLeavesAFolderPastTheBoundClosed(t *testing.T) {
	for name, plant := range map[string]func(t *testing.T, fpm string){
		"a chain 5 deep": func(t *testing.T, fpm string) {
			path := fpm
			for i := 0; i <= phpSocketPrepareDepth; i++ {
				path = filepath.Join(path, "d"+strconv.Itoa(i))
			}
			if err := os.MkdirAll(path, 0o755); err != nil {
				t.Fatal(err)
			}
		},
		"1025 entries spread over folders": func(t *testing.T, fpm string) {
			for i := 0; i < 5; i++ {
				dir := filepath.Join(fpm, "d"+strconv.Itoa(i), "e")
				if err := os.MkdirAll(dir, 0o755); err != nil {
					t.Fatal(err)
				}
				writeFiles(t, dir, 200)
			}
			if n := countBelow(t, fpm); n != 1010 {
				t.Fatalf("planted %d entries", n)
			}
			writeFiles(t, fpm, 15) // 1025
		},
		"2000 files directly in fpm": func(t *testing.T, fpm string) { writeFiles(t, fpm, 2000) },
	} {
		t.Run(name, func(t *testing.T) {
			f := newPrepareFixture(t)
			fpm := f.plantSite(t)
			plant(t, fpm)
			if err := os.WriteFile(f.published(), nil, 0o600); err != nil {
				t.Fatal(err)
			}
			before := countBelow(t, fpm)
			left, err := f.remover().RemoveSiteFolder(12)
			if err != nil || !strings.Contains(left, "the folder "+fpm+" was left because it holds more than 1024 entries or folders more than 4 levels deep") ||
				!strings.Contains(left, "rm -r "+fpm) || !strings.Contains(left, "closed to the site's account") || !strings.Contains(left, "a restart of the server clears it") {
				t.Fatalf("left %q, err %v", left, err)
			}
			if after := countBelow(t, fpm); after != before {
				t.Fatalf("%d entries before, %d after: something in fpm was removed", before, after)
			}
			f.closedToTheAccount(t)
			if _, err := os.Lstat(f.published()); !os.IsNotExist(err) {
				t.Fatalf("the published name is left: %v", err)
			}
		})
	}
}

// A program of the account holding a descriptor of fpm/a keeps creating
// entries there (openat by that descriptor) while the removal runs: the call
// returns within seconds, leaves fpm root's 0700 and says so. Each read of a
// waits until one more entry was made after it, so an entry always appears
// meanwhile. Without the change (os.RemoveAll) the call re-read a without end.
func TestTheSocketFolderRemovalStopsWhenAProgramKeepsRefillingIt(t *testing.T) {
	f := newPrepareFixture(t)
	fpm := f.plantSite(t)
	a := filepath.Join(fpm, "a")
	if err := os.Mkdir(a, 0o755); err != nil {
		t.Fatal(err)
	}
	held, err := unix.Open(a, unix.O_RDONLY|unix.O_DIRECTORY|unix.O_CLOEXEC, 0)
	if err != nil {
		t.Fatal(err)
	}
	aIno := statOf(t, a).Ino
	var made atomic.Int64
	stop, done := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		for i := 0; ; i++ {
			select {
			case <-stop:
				return
			default:
			}
			fd, err := unix.Openat(held, "f"+strconv.Itoa(i), unix.O_CREAT|unix.O_EXCL|unix.O_WRONLY|unix.O_CLOEXEC, 0o600)
			if errors.Is(err, unix.ENOENT) {
				return // a was removed
			}
			if err == nil {
				unix.Close(fd)
				made.Add(1)
			}
		}
	}()
	t.Cleanup(func() {
		close(stop)
		<-done
		unix.Close(held)
	})
	old := readFolderNamesAtMost
	readFolderNamesAtMost = func(fd, atMost int) ([]string, error) {
		names, err := old(fd, atMost)
		var st unix.Stat_t
		if unix.Fstat(fd, &st) == nil && st.Ino == aIno {
			n := made.Load()
			for deadline := time.Now().Add(2 * time.Second); made.Load() == n && time.Now().Before(deadline); {
				time.Sleep(time.Millisecond)
			}
		}
		return names, err
	}
	t.Cleanup(func() { readFolderNamesAtMost = old })
	for deadline := time.Now().Add(5 * time.Second); made.Load() < 20; {
		if time.Now().After(deadline) {
			t.Fatal("the refilling program made nothing")
		}
		time.Sleep(time.Millisecond)
	}
	type result struct {
		left string
		err  error
	}
	returned := make(chan result, 1)
	go func() {
		left, err := f.remover().RemoveSiteFolder(12)
		returned <- result{left, err}
	}()
	var r result
	select {
	case r = <-returned:
	case <-time.After(15 * time.Second):
		t.Fatal("the removal did not return within 15 seconds while the folder was refilled")
	}
	if r.err != nil || !strings.Contains(r.left, "the folder "+fpm+" was left because") || !strings.Contains(r.left, "closed to the site's account") {
		t.Fatalf("left %q, err %v", r.left, r.err)
	}
	f.closedToTheAccount(t)
	if _, err := os.Lstat(a); err != nil {
		t.Fatalf("fpm/a: %v", err)
	}
}

// A folder holding 20,000 entries: no more than the budget + 1 names are read
// from it, and nothing is removed. Without the change every name was read
// (and removed).
func TestTheSocketFolderRemovalReadsABigFolderBoundedly(t *testing.T) {
	f := newPrepareFixture(t)
	fpm := f.plantSite(t)
	big := filepath.Join(fpm, "big")
	if err := os.Mkdir(big, 0o755); err != nil {
		t.Fatal(err)
	}
	writeFiles(t, big, 20000)
	bigIno := statOf(t, big).Ino
	read, largest := 0, 0
	old := readFolderNamesAtMost
	readFolderNamesAtMost = func(fd, atMost int) ([]string, error) {
		names, err := old(fd, atMost)
		var st unix.Stat_t
		if unix.Fstat(fd, &st) == nil && st.Ino == bigIno {
			read += len(names)
			largest = max(largest, atMost)
		}
		return names, err
	}
	t.Cleanup(func() { readFolderNamesAtMost = old })
	left, err := f.remover().RemoveSiteFolder(12)
	if err != nil || !strings.Contains(left, "more than 1024 entries") {
		t.Fatalf("left %q, err %v", left, err)
	}
	if read == 0 || read > phpSocketRemoveEntries+1 || largest > phpSocketRemoveEntries+1 {
		t.Fatalf("%d names read from the big folder (at most %d asked); want at most %d", read, largest, phpSocketRemoveEntries+1)
	}
	if n := countBelow(t, big); n != 20000 {
		t.Fatalf("%d entries left of 20000", n)
	}
	f.closedToTheAccount(t)
}

// alpha.157 tenth fix round (4 Dec 2026): below fpm the site's account can
// change anything at any moment (a program whose current folder or descriptor
// is in fpm/a). A folder removed before its read was read as a dead folder
// (ENOENT, returned as an error); a folder moved away with a file put at its
// name before its removal gave ENOTDIR (an error): the deletion or the undo
// failed. Now any failure below fpm ends the walk as a change, in both passes:
// fpm is left root's 0700, the sentence says it changed, err is nil.

// leftBecauseItChanged runs the removal with change made just before the nth
// read of the folder at path, and checks the result: fpm left root's 0700, the
// "changed" sentence (not the bound's), no error.
func (f prepareFixture) leftBecauseItChanged(t *testing.T, path string, nth int, change func()) {
	t.Helper()
	ino, reads := statOf(t, path).Ino, 0
	old := readFolderNamesAtMost
	readFolderNamesAtMost = func(fd, atMost int) ([]string, error) {
		var st unix.Stat_t
		if unix.Fstat(fd, &st) == nil && st.Ino == ino {
			if reads++; reads == nth {
				change()
			}
		}
		return old(fd, atMost)
	}
	t.Cleanup(func() { readFolderNamesAtMost = old })
	left, err := f.remover().RemoveSiteFolder(12)
	if err != nil || reads < nth {
		t.Fatalf("left %q, err %v, %d reads of %s; want the folder left as changed, no error", left, err, reads, path)
	}
	want := "the folder " + f.folder + " was left because it changed while it was being removed (a program of the site's account is still writing there)"
	if !strings.Contains(left, want) || strings.Contains(left, "more than") {
		t.Fatalf("left %q, want %q", left, want)
	}
	f.closedToTheAccount(t)
}

// (a) fpm/a/b is removed by the account just before the remove pass reads it.
// Without the change: "empty …: readdirent …: no such file or directory".
func TestTheSocketFolderRemovalLeavesAFolderRemovedBeforeItsRead(t *testing.T) {
	f := newPrepareFixture(t)
	b := filepath.Join(f.plantSite(t), "a", "b")
	if err := os.MkdirAll(b, 0o755); err != nil {
		t.Fatal(err)
	}
	writeFiles(t, b, 3)
	f.leftBecauseItChanged(t, b, 2, func() {
		if err := os.RemoveAll(b); err != nil {
			t.Fatal(err)
		}
	})
}

// (b) In the remove pass, fpm/a/b's last entry (the empty folder c) is being
// read when the account moves b away and puts a file at its name: b's removal
// meets the file. Without the change: "empty …: not a directory".
func TestTheSocketFolderRemovalLeavesAFolderReplacedByAFileBeforeItsRemoval(t *testing.T) {
	f := newPrepareFixture(t)
	a := filepath.Join(f.plantSite(t), "a")
	c := filepath.Join(a, "b", "c")
	if err := os.MkdirAll(c, 0o755); err != nil {
		t.Fatal(err)
	}
	f.leftBecauseItChanged(t, c, 2, func() {
		if err := os.Rename(filepath.Join(a, "b"), filepath.Join(a, "moved")); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(a, "b"), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	})
	if info, err := os.Lstat(filepath.Join(a, "b")); err != nil || !info.Mode().IsRegular() {
		t.Fatalf("fpm/a/b: %v %v, want the account's file left", info, err)
	}
}

// (c) The measure pass's twin of (a): fpm/a/b is removed just before the
// measure pass reads it. The sentence is the change's, not the bound's.
// Without the change: "empty …: readdirent …: no such file or directory".
func TestTheSocketFolderRemovalLeavesAFolderRemovedBeforeItsMeasure(t *testing.T) {
	f := newPrepareFixture(t)
	b := filepath.Join(f.plantSite(t), "a", "b")
	if err := os.MkdirAll(b, 0o755); err != nil {
		t.Fatal(err)
	}
	f.leftBecauseItChanged(t, b, 1, func() {
		if err := os.Remove(b); err != nil {
			t.Fatal(err)
		}
	})
	if _, err := os.Lstat(filepath.Join(f.folder, "a")); err != nil {
		t.Fatalf("fpm/a: %v (nothing is removed after a change in the measure pass)", err)
	}
}
