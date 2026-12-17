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

func calls(steps ...string) string { return strings.Join(steps, "|") }

func mountCall(source string, flags uintptr) string {
	return fmt.Sprintf("mount %q %s %#x", source, r4cRoot, flags)
}

func TestEnsureRootMountInItsOwnGroupDoesNothing(t *testing.T) {
	f := &fakeRootOps{tables: []string{r4cTableOwnGroup}}
	step, err := ensureRootMount(f.ops(), r4cRoot)
	if err != nil || step != RootInOwnGroup || len(f.calls) != 0 {
		t.Fatalf("step %v err %v calls %q", step, err, f.calls)
	}
}

func TestEnsureRootMountMakesAMountPointOfAFolder(t *testing.T) {
	f := &fakeRootOps{tables: []string{r4cTableBoot, r4cTableOwnGroup}}
	step, err := ensureRootMount(f.ops(), r4cRoot)
	want := calls(mountCall(r4cRoot, unix.MS_BIND), mountCall("", unix.MS_PRIVATE), mountCall("", unix.MS_SHARED))
	if err != nil || step != RootBindSelf || calls(f.calls...) != want {
		t.Fatalf("step %v err %v calls %q", step, err, f.calls)
	}
}

// TestEnsureRootMountFinishesWhatAKilledHelperLeft: a top mount that is still
// a peer of /run's group is made private, then shared; a private one is only
// made shared.
func TestEnsureRootMountFinishesWhatAKilledHelperLeft(t *testing.T) {
	f := &fakeRootOps{tables: []string{r4cTablePeerOfRun, r4cTableOwnGroup}}
	step, err := ensureRootMount(f.ops(), r4cRoot)
	if err != nil || step != RootJoinOwnGroup || calls(f.calls...) != calls(mountCall("", unix.MS_PRIVATE), mountCall("", unix.MS_SHARED)) {
		t.Fatalf("step %v err %v calls %q", step, err, f.calls)
	}
	f = &fakeRootOps{tables: []string{r4cTablePrivate, r4cTableOwnGroup}}
	step, err = ensureRootMount(f.ops(), r4cRoot)
	if err != nil || step != RootMakeShared || calls(f.calls...) != calls(mountCall("", unix.MS_SHARED)) {
		t.Fatalf("step %v err %v calls %q", step, err, f.calls)
	}
}

func TestEnsureRootMountKeepsTheBindsOfARunningServer(t *testing.T) {
	// alpha.170's state, then both layers after the recursive bind, then the
	// new layer alone once the old binds are detached.
	f := &fakeRootOps{tables: []string{r4cTableAlpha170, r4cTableBothLayers, r4cTableOwnGroup}}
	step, err := ensureRootMount(f.ops(), r4cRoot)
	if err != nil || step != RootBindSelfRecursive {
		t.Fatalf("step %v err %v calls %q", step, err, f.calls)
	}
	want := []string{
		"open old",
		mountCall(r4cRoot, unix.MS_BIND|unix.MS_REC),
		mountCall("", unix.MS_PRIVATE),
		mountCall("", unix.MS_SHARED),
		"detach /proc/self/fd/9/celikrt-1.service/app",
		"detach /proc/self/fd/9/celikphp-2/app",
		"close old",
	}
	if calls(f.calls...) != calls(want...) {
		t.Fatalf("calls\n%q\nwant\n%q", f.calls, want)
	}
}

// TestEnsureRootMountTakesItsLayerAwayWhenItCannotGiveItAGroup: a new layer
// that could not be given a group of its own is taken away again where that
// takes only its copies; a recursive layer that is still a peer of the mount
// below the root stays (its removal would take the old binds with it,
// measured), and the next run repairs it.
func TestEnsureRootMountTakesItsLayerAwayWhenItCannotGiveItAGroup(t *testing.T) {
	f := &fakeRootOps{tables: []string{r4cTableAlpha170}, failOn: fmt.Sprintf("%#x", unix.MS_PRIVATE)}
	if _, err := ensureRootMount(f.ops(), r4cRoot); err == nil || !strings.Contains(err.Error(), "stays above the old one") || len(f.detached) != 0 {
		t.Fatalf("a recursive layer that is not private must stay: err %v calls %q", err, f.calls)
	}
	f = &fakeRootOps{tables: []string{r4cTableAlpha170}, failOn: fmt.Sprintf("%#x", unix.MS_SHARED)}
	if _, err := ensureRootMount(f.ops(), r4cRoot); err == nil || !strings.Contains(err.Error(), "taken away again") {
		t.Fatalf("err %v", err)
	}
	if last := f.calls[len(f.calls)-1]; last != "close old" || len(f.detached) != 1 || f.detached[0] != r4cRoot {
		t.Fatalf("the private new layer must be detached by its path, and no old bind: %q", f.calls)
	}
	for _, fail := range []uintptr{unix.MS_PRIVATE, unix.MS_SHARED} {
		f = &fakeRootOps{tables: []string{r4cTableBoot}, failOn: fmt.Sprintf("%#x", fail)}
		if _, err := ensureRootMount(f.ops(), r4cRoot); err == nil || len(f.detached) != 1 || f.detached[0] != r4cRoot {
			t.Fatalf("%#x: a boot's new layer (nothing below it) must be taken away again: err %v calls %q", fail, err, f.calls)
		}
	}
	f = &fakeRootOps{tables: []string{r4cTableBoot}, failOn: fmt.Sprintf("%#x", unix.MS_BIND)}
	if _, err := ensureRootMount(f.ops(), r4cRoot); err == nil || len(f.detached) != 0 {
		t.Fatalf("a refused bind changes nothing: err %v calls %q", err, f.calls)
	}
}

func TestEnsureRootMountNamesABindThatStaysHidden(t *testing.T) {
	f := &fakeRootOps{tables: []string{r4cTableAlpha170, r4cTableBothLayers}}
	if _, err := ensureRootMount(f.ops(), r4cRoot); err == nil || !strings.Contains(err.Error(), "stay hidden") {
		t.Fatalf("err %v calls %q", err, f.calls)
	}
}

// TestEnsureRootMountChecksTheTableAfterItsChange (review B's L2): a change
// the kernel took without an error but that did not hold (the table read
// afterwards still shows the root in /run's group) is an error, so the
// Problems now line appears.
func TestEnsureRootMountChecksTheTableAfterItsChange(t *testing.T) {
	f := &fakeRootOps{tables: []string{r4cTablePeerOfRun, r4cTablePeerOfRun}}
	if _, err := ensureRootMount(f.ops(), r4cRoot); err == nil || !strings.Contains(err.Error(), "still not a mount point of its own") {
		t.Fatalf("err %v calls %q", err, f.calls)
	}
	f = &fakeRootOps{tables: []string{r4cTableBoot, r4cTablePrivate}}
	if _, err := ensureRootMount(f.ops(), r4cRoot); err == nil {
		t.Fatalf("a root left private passed: calls %q", f.calls)
	}
}

// TestEnsureRootMountRepairsAHiddenLayer (review B's L1): a helper killed
// before the old layer's detach left every bind on both layers; the next run
// detaches the top layer (copies only) and does the recursive way again. A
// top layer that alone holds a bind is not detached: the hidden binds are
// named and nothing changes.
func TestEnsureRootMountRepairsAHiddenLayer(t *testing.T) {
	f := &fakeRootOps{tables: []string{r4cTableBothLayers, r4cTableAlpha170, r4cTableBothLayers, r4cTableOwnGroup}}
	step, err := ensureRootMount(f.ops(), r4cRoot)
	if err != nil || step != RootRepairHidden {
		t.Fatalf("step %v err %v calls %q", step, err, f.calls)
	}
	want := []string{
		mountCall("", unix.MS_PRIVATE),
		"detach " + r4cRoot,
		"open old",
		mountCall(r4cRoot, unix.MS_BIND|unix.MS_REC),
		mountCall("", unix.MS_PRIVATE),
		mountCall("", unix.MS_SHARED),
		"detach /proc/self/fd/9/celikrt-1.service/app",
		"detach /proc/self/fd/9/celikphp-2/app",
		"close old",
	}
	if calls(f.calls...) != calls(want...) {
		t.Fatalf("calls\n%q\nwant\n%q", f.calls, want)
	}
	f = &fakeRootOps{tables: []string{r4cTableHalfDetached}}
	_, err = ensureRootMount(f.ops(), r4cRoot)
	if err == nil || len(f.calls) != 0 || !strings.Contains(err.Error(), r4cRoot+"/celikphp-2/app") ||
		!strings.Contains(err.Error(), "the top mount alone holds "+r4cRoot+"/celikrt-1.service/app") {
		t.Fatalf("err %v calls %q", err, f.calls)
	}
}

// TestEnsureRootMountLeavesTheOwnersMount (R4c6, N6): a top mount at the root
// that is not the root's own folder bound onto itself is the owner's: whatever
// the table would call for (a repair of hidden binds, a group of its own, a
// shared mount), nothing is made private, shared or detached, and the error
// names it; an owner's mount already in a group of its own is used as it is.
func TestEnsureRootMountLeavesTheOwnersMount(t *testing.T) {
	const run = "25 1 0:22 / /run rw,nosuid,nodev shared:5 - tmpfs tmpfs rw\n"
	for _, c := range []struct {
		name, table string
		want        RootStep
	}{
		{"a peer of /run's group", run + "50 25 0:40 / /run/celikpanel-sandbox rw shared:5 - tmpfs owners rw\n", RootJoinOwnGroup},
		{"private", run + "50 25 0:22 /elsewhere /run/celikpanel-sandbox rw - tmpfs tmpfs rw\n", RootMakeShared},
		{"over hidden binds", run +
			"40 25 8:1 /var/www/celikpanel/sites/one.example/app /run/celikpanel-sandbox/celikrt-1.service/app rw shared:1 - ext4 /dev/sda1 rw\n" +
			"60 25 0:40 / /run/celikpanel-sandbox rw shared:7 - tmpfs owners rw\n", RootRepairHidden},
	} {
		f := &fakeRootOps{tables: []string{c.table}}
		step, err := ensureRootMount(f.ops(), r4cRoot)
		if step != c.want || err == nil || len(f.calls) != 0 || !strings.Contains(err.Error(), "the server owner's") ||
			!strings.Contains(err.Error(), "the mount at "+r4cRoot+" (tmpfs ") {
			t.Errorf("%s: step %v err %v calls %q", c.name, step, err, f.calls)
		}
	}
	f := &fakeRootOps{tables: []string{run + "50 25 0:40 / /run/celikpanel-sandbox rw shared:9 - tmpfs owners rw\n"}}
	if step, err := ensureRootMount(f.ops(), r4cRoot); err != nil || step != RootInOwnGroup || len(f.calls) != 0 {
		t.Fatalf("an owner's mount in a group of its own: step %v err %v calls %q", step, err, f.calls)
	}
}

// TestEnsureRootMountLeavesTheOwnersMountOnTheKernel (R4c6, N6, as root): an
// owner's tmpfs at the root, a peer of the mount below it, over a bind it
// hides: the ensure names it, and the table afterwards is the table before
// (the tmpfs still a peer, the hidden bind still there, the owner's file
// still readable).
func TestEnsureRootMountLeavesTheOwnersMountOnTheKernel(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("needs root (real mounts)")
	}
	dir := t.TempDir()
	run := filepath.Join(dir, "run")
	root := filepath.Join(run, "sandbox")
	sites := filepath.Join(dir, "sites")
	for _, p := range []string{run, sites} {
		if err := os.MkdirAll(p, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := unix.Mount("tmpfs", run, "tmpfs", 0, "mode=0700"); err != nil {
		t.Fatalf("tmpfs: %v", err)
	}
	t.Cleanup(func() {
		for i := 0; i < 8; i++ {
			for _, m := range readTable(t) {
				if m.MountPoint == root || below(m.MountPoint, root) {
					_ = unix.Unmount(m.MountPoint, unix.MNT_DETACH)
				}
			}
		}
		_ = unix.Unmount(run, unix.MNT_DETACH)
	})
	if err := unix.Mount("", run, "", unix.MS_SHARED, ""); err != nil {
		t.Fatalf("make the parent shared: %v", err)
	}
	if err := os.MkdirAll(root+"/u1/app", 0o700); err != nil {
		t.Fatal(err)
	}
	if err := unix.Mount(sites, root+"/u1/app", "", unix.MS_BIND, ""); err != nil {
		t.Fatalf("bind: %v", err)
	}
	// the owner's own file system at the root, over the bind: the bind it
	// hides makes the table call for the repair, whatever its propagation.
	if err := unix.Mount("owners", root, "tmpfs", 0, "mode=0755"); err != nil {
		t.Fatalf("the owner's tmpfs: %v", err)
	}
	if err := os.WriteFile(root+"/owners-file", []byte("owner"), 0o600); err != nil {
		t.Fatal(err)
	}
	before := dumpBelow(readTable(t), root)
	if PlanRootMount(readTable(t), root) != RootRepairHidden {
		t.Fatalf("not the state under test:\n%s", before)
	}
	_, err := EnsureRootMount(root)
	if err == nil || !strings.Contains(err.Error(), "the server owner's") {
		t.Fatalf("err %v", err)
	}
	if after := dumpBelow(readTable(t), root); after != before {
		t.Fatalf("the owner's mount was changed:\nbefore\n%s\nafter\n%s", before, after)
	}
	if raw, err := os.ReadFile(root + "/owners-file"); err != nil || string(raw) != "owner" {
		t.Fatalf("the owner's file: %q %v", raw, err)
	}
}

// TestEnsureRootMountOnTheKernel runs the real calls (as root): a folder
// with two binds below it, as alpha.170 leaves /run/celikpanel-sandbox,
// becomes a mount point of its own in a group of its own with each bind once
// at its own path and nothing hidden; a second call does nothing; the stop
// path's unmount finds its bind; nothing is left at the end. Then the state a
// helper killed before the old layer's detach leaves (both layers) is
// repaired the same way.
func TestEnsureRootMountOnTheKernel(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("needs root (real mounts)")
	}
	dir := t.TempDir()
	// The root hangs on a shared tmpfs, as /run/celikpanel-sandbox hangs on
	// /run: a top that is a peer of that group is what the repair must make
	// private before its detach.
	run := filepath.Join(dir, "run")
	root := filepath.Join(run, "sandbox")
	sites := filepath.Join(dir, "sites")
	if err := os.MkdirAll(run, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := unix.Mount("tmpfs", run, "tmpfs", 0, "mode=0700"); err != nil {
		t.Fatalf("tmpfs: %v", err)
	}
	t.Cleanup(func() {
		for i := 0; i < 8; i++ {
			for _, m := range readTable(t) {
				if m.MountPoint == root || below(m.MountPoint, root) {
					_ = unix.Unmount(m.MountPoint, unix.MNT_DETACH)
				}
			}
		}
		_ = unix.Unmount(run, unix.MNT_DETACH)
	})
	if err := unix.Mount("", run, "", unix.MS_SHARED, ""); err != nil {
		t.Fatalf("make the parent shared: %v", err)
	}
	for _, p := range []string{root + "/u1/app", root + "/u2/app", sites + "/one", sites + "/two"} {
		if err := os.MkdirAll(p, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(sites+"/one/data", []byte("one"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, b := range [][2]string{{sites + "/one", root + "/u1/app"}, {sites + "/two", root + "/u2/app"}} {
		if err := unix.Mount(b[0], b[1], "", unix.MS_BIND, ""); err != nil {
			t.Fatalf("bind: %v", err)
		}
	}
	step, err := EnsureRootMount(root)
	if err != nil || step != RootBindSelfRecursive {
		t.Fatalf("step %v err %v", step, err)
	}
	table := readTable(t)
	if PlanRootMount(table, root) != RootInOwnGroup {
		t.Fatalf("not in a group of its own:\n%s", dumpBelow(table, root))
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
	if step, err := EnsureRootMount(root); err != nil || step != RootInOwnGroup {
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
	// A helper killed before the old layer's detach, after its recursive
	// bind, after the private step and after the shared step: the next run
	// puts every bind back on one layer and loses none (after the recursive
	// bind alone the top is a peer of the mount below the root, and detaching
	// it as it was took the old binds with it: measured).
	if err := unix.Unmount(root, unix.MNT_DETACH); err != nil {
		t.Fatal(err)
	}
	for kill := 1; kill <= 3; kill++ {
		for _, b := range [][2]string{{sites + "/one", root + "/u1/app"}, {sites + "/two", root + "/u2/app"}} {
			if err := unix.Mount(b[0], b[1], "", unix.MS_BIND, ""); err != nil {
				t.Fatalf("bind: %v", err)
			}
		}
		for _, c := range []struct {
			source string
			flags  uintptr
		}{{root, unix.MS_BIND | unix.MS_REC}, {"", unix.MS_PRIVATE}, {"", unix.MS_SHARED}}[:kill] {
			if err := unix.Mount(c.source, root, "", c.flags, ""); err != nil {
				t.Fatal(err)
			}
		}
		if table := readTable(t); PlanRootMount(table, root) != RootRepairHidden || len(TopOnly(table, root)) != 0 {
			t.Fatalf("kill %d: not the killed helper's state:\n%s", kill, dumpBelow(table, root))
		}
		if step, err := EnsureRootMount(root); err != nil || step != RootRepairHidden {
			t.Fatalf("kill %d: repair: step %v err %v\n%s", kill, step, err, dumpBelow(readTable(t), root))
		}
		table = readTable(t)
		if PlanRootMount(table, root) != RootInOwnGroup || countAt(table, root) != 1 || countAt(table, root+"/u1/app") != 1 || countAt(table, root+"/u2/app") != 1 {
			t.Fatalf("kill %d: after the repair:\n%s", kill, dumpBelow(table, root))
		}
		if raw, err := os.ReadFile(root + "/u1/app/data"); err != nil || !bytes.Equal(raw, []byte("one")) {
			t.Fatalf("kill %d: the bind no longer shows its folder after the repair: %q %v", kill, raw, err)
		}
		for _, p := range []string{root + "/u1/app", root + "/u2/app", root} {
			if err := unix.Unmount(p, unix.MNT_DETACH); err != nil {
				t.Fatalf("kill %d: take %s away: %v", kill, p, err)
			}
		}
		if n := countAt(readTable(t), root); n != 0 || RootInUse(readTable(t), root) {
			t.Fatalf("kill %d: left behind:\n%s", kill, dumpBelow(readTable(t), root))
		}
	}
}

// TestRootWantedWaitsForAnAccountsFolder (review B's S1, the boot order): the
// views' root with only its README is left an ordinary folder; with an
// account's folder below it (its view unit mounts at boot, perhaps after a
// site's program started) it is wanted before the view is there; a missing
// root is not.
func TestRootWantedWaitsForAnAccountsFolder(t *testing.T) {
	root := filepath.Join(t.TempDir(), "access")
	if RootWanted(root) {
		t.Fatal("a missing root is wanted")
	}
	if err := os.Mkdir(root, 0o711); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "README"), []byte("views\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if RootWanted(root) {
		t.Fatal("a root with only its README is wanted")
	}
	if err := os.Mkdir(filepath.Join(root, "acct"), 0o750); err != nil {
		t.Fatal(err)
	}
	if !RootWanted(root) {
		t.Fatal("a root with an account's folder is not wanted")
	}
}

// TestGuardRootMountGivesAnEmptyRootAGroupOfItsOwn: a boot's /run: the root
// has nothing below it; a bind made below it afterwards hangs on the new
// layer.
func TestGuardRootMountGivesAnEmptyRootAGroupOfItsOwn(t *testing.T) {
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
	unlock, err := GuardRootMount(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := unix.Mount(source, root+"/u/app", "", unix.MS_BIND, ""); err != nil {
		t.Fatal(err)
	}
	unlock()
	table := readTable(t)
	if PlanRootMount(table, root) != RootInOwnGroup || len(OldLayer(table, root)) != 0 {
		t.Fatalf("the bind is not on a layer of its own:\n%s", dumpBelow(table, root))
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
