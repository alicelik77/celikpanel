//go:build linux

package sandboxbind

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/unix"
)

// fakeRootOps plays the mount table through a list of tables: each table()
// returns the next one (the last one again at the end) and every call is
// recorded.
type fakeRootOps struct {
	tables   []string
	calls    []string
	failOn   string
	detached []string
}

func (f *fakeRootOps) ops() rootOps {
	return rootOps{
		table: func() ([]MountLine, error) {
			t := f.tables[0]
			if len(f.tables) > 1 {
				f.tables = f.tables[1:]
			}
			return ParseMountLines(t), nil
		},
		mount: func(source, target string, flags uintptr) error {
			call := fmt.Sprintf("mount %q %s %#x", source, target, flags)
			f.calls = append(f.calls, call)
			if f.failOn != "" && strings.Contains(call, f.failOn) {
				return unix.EPERM
			}
			return nil
		},
		detach: func(path string) error {
			f.calls = append(f.calls, "detach "+path)
			f.detached = append(f.detached, path)
			return nil
		},
		openOld:  func(string) (int, error) { f.calls = append(f.calls, "open old"); return 9, nil },
		closeOld: func(int) { f.calls = append(f.calls, "close old") },
	}
}

func TestEnsurePrivateRootAlreadyPrivateDoesNothing(t *testing.T) {
	f := &fakeRootOps{tables: []string{r4cTablePrivate}}
	step, err := ensurePrivateRoot(f.ops(), r4cRoot)
	if err != nil || step != RootAlreadyPrivate || len(f.calls) != 0 {
		t.Fatalf("step %v err %v calls %q", step, err, f.calls)
	}
}

func TestEnsurePrivateRootMakesAMountPointOfAFolder(t *testing.T) {
	f := &fakeRootOps{tables: []string{r4cTableBoot, r4cTablePrivate}}
	step, err := ensurePrivateRoot(f.ops(), r4cRoot)
	want := []string{
		fmt.Sprintf("mount %q %s %#x", r4cRoot, r4cRoot, unix.MS_BIND),
		fmt.Sprintf("mount %q %s %#x", "", r4cRoot, unix.MS_PRIVATE),
	}
	if err != nil || step != RootBindSelf || strings.Join(f.calls, "|") != strings.Join(want, "|") {
		t.Fatalf("step %v err %v calls %q", step, err, f.calls)
	}
}

func TestEnsurePrivateRootKeepsTheBindsOfARunningServer(t *testing.T) {
	// alpha.170's state, then both layers after the recursive bind, then the
	// new layer alone once the old binds are detached.
	f := &fakeRootOps{tables: []string{r4cTableAlpha170, r4cTableBothLayers, r4cTablePrivate}}
	step, err := ensurePrivateRoot(f.ops(), r4cRoot)
	if err != nil || step != RootBindSelfRecursive {
		t.Fatalf("step %v err %v calls %q", step, err, f.calls)
	}
	want := []string{
		"open old",
		fmt.Sprintf("mount %q %s %#x", r4cRoot, r4cRoot, unix.MS_BIND|unix.MS_REC),
		fmt.Sprintf("mount %q %s %#x", "", r4cRoot, unix.MS_PRIVATE),
		"detach /proc/self/fd/9/celikrt-1.service/app",
		"detach /proc/self/fd/9/celikphp-2/app",
		"close old",
	}
	if strings.Join(f.calls, "|") != strings.Join(want, "|") {
		t.Fatalf("calls\n%q\nwant\n%q", f.calls, want)
	}
}

func TestEnsurePrivateRootTakesItsLayerAwayWhenItCannotMakeItPrivate(t *testing.T) {
	f := &fakeRootOps{tables: []string{r4cTableAlpha170}, failOn: fmt.Sprintf("%#x", unix.MS_PRIVATE)}
	if _, err := ensurePrivateRoot(f.ops(), r4cRoot); err == nil || !strings.Contains(err.Error(), "taken away again") {
		t.Fatalf("err %v", err)
	}
	if last := f.calls[len(f.calls)-1]; last != "close old" || f.detached[0] != r4cRoot || len(f.detached) != 1 {
		t.Fatalf("the new layer must be detached by its path, and no old bind: %q", f.calls)
	}
	f = &fakeRootOps{tables: []string{r4cTableBoot}, failOn: fmt.Sprintf("%#x", unix.MS_BIND)}
	if _, err := ensurePrivateRoot(f.ops(), r4cRoot); err == nil || len(f.detached) != 0 {
		t.Fatalf("a refused bind changes nothing: err %v calls %q", err, f.calls)
	}
}

func TestEnsurePrivateRootNamesABindThatStaysHidden(t *testing.T) {
	f := &fakeRootOps{tables: []string{r4cTableAlpha170, r4cTableBothLayers}}
	if _, err := ensurePrivateRoot(f.ops(), r4cRoot); err == nil || !strings.Contains(err.Error(), "stay hidden") {
		t.Fatalf("err %v calls %q", err, f.calls)
	}
}

// TestEnsurePrivateRootOnTheKernel runs the real calls (as root): a folder
// with two binds below it, as alpha.170 leaves /run/celikpanel-sandbox,
// becomes a private mount point with each bind once at its own path and
// nothing hidden; a second call does nothing; the stop path's unmount finds
// its bind; nothing is left at the end.
func TestEnsurePrivateRootOnTheKernel(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("needs root (real mounts)")
	}
	dir := t.TempDir()
	root := filepath.Join(dir, "sandbox")
	sites := filepath.Join(dir, "sites")
	for _, p := range []string{root + "/u1/app", root + "/u2/app", sites + "/one", sites + "/two"} {
		if err := os.MkdirAll(p, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(sites+"/one/data", []byte("one"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		for i := 0; i < 8; i++ {
			for _, m := range readTable(t) {
				if m.MountPoint == root || below(m.MountPoint, root) {
					_ = unix.Unmount(m.MountPoint, unix.MNT_DETACH)
				}
			}
		}
	})
	for _, b := range [][2]string{{sites + "/one", root + "/u1/app"}, {sites + "/two", root + "/u2/app"}} {
		if err := unix.Mount(b[0], b[1], "", unix.MS_BIND, ""); err != nil {
			t.Fatalf("bind: %v", err)
		}
	}
	step, err := EnsurePrivateRoot(root)
	if err != nil || step != RootBindSelfRecursive {
		t.Fatalf("step %v err %v", step, err)
	}
	table := readTable(t)
	if PlanPrivateRoot(table, root) != RootAlreadyPrivate {
		t.Fatalf("not private:\n%s", dumpBelow(table, root))
	}
	if hidden := OldLayer(table, root); len(hidden) != 0 {
		t.Fatalf("hidden binds left: %q\n%s", hidden, dumpBelow(table, root))
	}
	for _, p := range []string{root + "/u1/app", root + "/u2/app"} {
		if n := countAt(table, p); n != 1 {
			t.Fatalf("%s is mounted %d times\n%s", p, n, dumpBelow(table, root))
		}
	}
	if raw, err := os.ReadFile(root + "/u1/app/data"); err != nil || !bytes.Equal(raw, []byte("one")) {
		t.Fatalf("the bind no longer shows its folder: %q %v", raw, err)
	}
	if step, err := EnsurePrivateRoot(root); err != nil || step != RootAlreadyPrivate {
		t.Fatalf("second call: step %v err %v", step, err)
	}
	if n := countAt(readTable(t), root); n != 1 {
		t.Fatalf("the second call added a layer: %d", n)
	}
	// the stop path (KernelMounter.Unmount, as Helper.Stop calls it)
	if err := (KernelMounter{}).Unmount(root + "/u1/app"); err != nil {
		t.Fatalf("the stop path did not find its bind: %v", err)
	}
	if err := (KernelMounter{}).Unmount(root + "/u1/app"); !errors.Is(err, ErrNotMounted) {
		t.Fatalf("a second unmount: %v", err)
	}
	if n := countAt(readTable(t), root+"/u1/app"); n != 0 {
		t.Fatalf("a mount is left behind at u1: %d", n)
	}
}

// TestGuardPrivateRootMakesAnEmptyRootPrivate: a boot's /run: the root has
// nothing below it; a bind made below it afterwards hangs on the new layer.
func TestGuardPrivateRootMakesAnEmptyRootPrivate(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("needs root (real mounts)")
	}
	root := filepath.Join(t.TempDir(), "sandbox")
	source := t.TempDir()
	if err := os.MkdirAll(root+"/u/app", 0o700); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		for i := 0; i < 4; i++ {
			_ = unix.Unmount(root+"/u/app", unix.MNT_DETACH)
			_ = unix.Unmount(root, unix.MNT_DETACH)
		}
	})
	unlock, err := GuardPrivateRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := unix.Mount(source, root+"/u/app", "", unix.MS_BIND, ""); err != nil {
		t.Fatal(err)
	}
	unlock()
	table := readTable(t)
	if PlanPrivateRoot(table, root) != RootAlreadyPrivate || len(OldLayer(table, root)) != 0 {
		t.Fatalf("the bind is not on a private layer:\n%s", dumpBelow(table, root))
	}
}

func readTable(t *testing.T) []MountLine {
	t.Helper()
	raw, err := os.ReadFile("/proc/self/mountinfo")
	if err != nil {
		t.Fatal(err)
	}
	return ParseMountLines(string(raw))
}

func countAt(table []MountLine, path string) int {
	n := 0
	for _, m := range table {
		if m.MountPoint == path {
			n++
		}
	}
	return n
}

func dumpBelow(table []MountLine, root string) string {
	var b strings.Builder
	for _, m := range table {
		if m.MountPoint == root || below(m.MountPoint, root) {
			fmt.Fprintf(&b, "%d %d %s %v\n", m.ID, m.Parent, m.MountPoint, m.Optional)
		}
	}
	return b.String()
}
