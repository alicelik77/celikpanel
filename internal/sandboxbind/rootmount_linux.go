//go:build linux

package sandboxbind

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"golang.org/x/sys/unix"
)

// rootOps is everything EnsureRootMount touches (tests replace it).
type rootOps struct {
	// table reads /proc/self/mountinfo.
	table func() ([]MountLine, error)
	// mount is mount(2) without a file system type or data.
	mount func(source, target string, flags uintptr) error
	// detach is umount2(path, MNT_DETACH).
	detach func(path string) error
	// openOld opens the root's old layer (O_PATH) and closes it.
	openOld  func(root string) (int, error)
	closeOld func(fd int)
}

var kernelRootOps = rootOps{
	table: readKernelTable,
	mount: func(source, target string, flags uintptr) error {
		return unix.Mount(source, target, "", flags, "")
	},
	detach: func(path string) error { return unix.Unmount(path, unix.MNT_DETACH) },
	openOld: func(root string) (int, error) {
		return unix.Open(root, unix.O_PATH|unix.O_DIRECTORY|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
	},
	closeOld: func(fd int) { _ = unix.Close(fd) },
}

func readKernelTable() ([]MountLine, error) {
	raw, err := os.ReadFile("/proc/self/mountinfo")
	if err != nil {
		return nil, err
	}
	return ParseMountLines(string(raw)), nil
}

// LockRoot takes the root's exclusive lock: a flock of its folder, which is
// the same inode in every layer bound onto it. Every helper that binds below
// the root holds it from its EnsureRootMount to the end of its bind, and the
// native file-access view units take it with util-linux flock around their
// mount and unmount lines, so a mount never lands on a layer that is being
// replaced. The folder must exist.
func LockRoot(root string) (unlock func(), err error) {
	fd, err := unix.Open(root, unix.O_RDONLY|unix.O_DIRECTORY|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", root, err)
	}
	for {
		err = unix.Flock(fd, unix.LOCK_EX)
		if !errors.Is(err, unix.EINTR) {
			break
		}
	}
	if err != nil {
		unix.Close(fd)
		return nil, fmt.Errorf("lock %s: %w", root, err)
	}
	return func() { unix.Close(fd) }, nil
}

// EnsureRootMount makes root a mount point of its own, shared in a group of
// its own, under its lock (LockRoot); see EnsureRootMountLocked.
func EnsureRootMount(root string) (RootStep, error) {
	unlock, err := LockRoot(root)
	if err != nil {
		return RootInOwnGroup, err
	}
	defer unlock()
	return EnsureRootMountLocked(root)
}

// EnsureRootMountLocked makes root a mount point of its own, shared in a
// group of its own (PlanRootMount says how); the caller holds the root's lock.
// It is idempotent: a second call finds RootInOwnGroup and does nothing. On a
// failure it leaves the root as it found it where it can (a layer it added is
// taken away again) and says so; the caller goes on without it.
func EnsureRootMountLocked(root string) (RootStep, error) {
	return ensureRootMount(kernelRootOps, root)
}

// RootInUseNow reads the kernel's table: is anything mounted at root or
// below it? A table that cannot be read counts as in use (the ensure that
// follows then says why).
func RootInUseNow(root string) bool {
	table, err := readKernelTable()
	return err != nil || RootInUse(table, root)
}

// RootWanted says whether a root that lies on the owner's own file system
// (the file-access views' root) is to be a mount point of its own now:
// something is mounted at or below it, or a folder below it waits for a view
// (an account's folder: its view unit mounts it at boot, under the root's
// lock, perhaps after a site's program started). A server without file
// access has no such folder and keeps an ordinary folder there (review B's
// S1); a root that cannot be read counts as wanted (the ensure then says
// why).
func RootWanted(root string) bool {
	if RootInUseNow(root) {
		return true
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return !os.IsNotExist(err)
	}
	for _, e := range entries {
		if e.IsDir() {
			return true
		}
	}
	return false
}

func ensureRootMount(ops rootOps, root string) (RootStep, error) {
	table, err := ops.table()
	if err != nil {
		return RootInOwnGroup, fmt.Errorf("read the mount table: %w", err)
	}
	first := PlanRootMount(table, root)
	step := first
	// A repair detaches the top layer and plans again; two layers left by
	// two killed helpers take two rounds. Every other step ends the loop.
	for round := 0; step == RootRepairHidden; round++ {
		if round == 3 {
			return first, fmt.Errorf("%s: binds stay hidden below it after %d repairs: %s", root, round, strings.Join(HiddenBelow(table, root), ", "))
		}
		if err := leaveTheOwnersMount(table, root); err != nil {
			return first, err
		}
		if lost := TopOnly(table, root); len(lost) > 0 {
			return first, fmt.Errorf("%s has binds hidden below its top mount (%s), and the top mount alone holds %s, so it is not detached; they stay until the server restarts",
				root, strings.Join(HiddenBelow(table, root), ", "), strings.Join(lost, ", "))
		}
		// The top is made private first: while it is a peer of the mount
		// below the root (a helper killed right after its recursive bind),
		// the unmount of its copies would reach that mount's own binds at
		// the same paths and take the hidden binds with it (measured in the
		// correction round). Its own removal still reaches every other
		// namespace through the mount below it, its copies with it.
		if err := ops.mount("", root, unix.MS_PRIVATE); err != nil {
			return first, fmt.Errorf("make the top mount of %s private before it is detached: %w", root, err)
		}
		if err := ops.detach(root); err != nil {
			return first, fmt.Errorf("detach the top mount of %s to show its hidden binds again: %w", root, err)
		}
		if table, err = ops.table(); err != nil {
			return first, fmt.Errorf("read the mount table again: %w", err)
		}
		step = PlanRootMount(table, root)
	}
	if step == RootJoinOwnGroup || step == RootMakeShared {
		if err := leaveTheOwnersMount(table, root); err != nil {
			return first, err
		}
	}
	if err := applyRootStep(ops, root, step); err != nil {
		return first, err
	}
	if step == RootInOwnGroup {
		return first, nil
	}
	after, err := ops.table()
	if err != nil {
		return first, fmt.Errorf("read the mount table again: %w", err)
	}
	if got := PlanRootMount(after, root); got != RootInOwnGroup {
		return first, fmt.Errorf("%s is still not a mount point of its own in a group of its own (the table now calls for: %s)", root, got)
	}
	return first, nil
}

// leaveTheOwnersMount is the repair's and the propagation changes' rule (R4c6,
// N6): they touch only a layer CelikPanel made, the root's own folder bound
// onto itself. A top mount that is something else is the server owner's
// (OwnersTopMount): it is not made private, shared or detached, and the error
// names it (the journal line and Problems now follow from it; every unit
// still starts, every step with a site's account is refused).
func leaveTheOwnersMount(table []MountLine, root string) error {
	top, owners := OwnersTopMount(table, root)
	if !owners {
		return nil
	}
	return fmt.Errorf("the mount at %s (%s %s, folder %s of its device) is not that folder bound onto itself by CelikPanel but the server owner's, so CelikPanel leaves it as it is (it is not made private, shared or detached)",
		root, top.FSType, top.Device, top.Root)
}

// applyRootStep does one step of PlanRootMount (not RootRepairHidden).
func applyRootStep(ops rootOps, root string, step RootStep) error {
	switch step {
	case RootInOwnGroup:
		return nil
	case RootMakeShared:
		if err := ops.mount("", root, unix.MS_SHARED); err != nil {
			return fmt.Errorf("make %s shared: %w", root, err)
		}
	case RootJoinOwnGroup:
		if err := ops.mount("", root, unix.MS_PRIVATE); err != nil {
			return fmt.Errorf("make %s private: %w", root, err)
		}
		if err := ops.mount("", root, unix.MS_SHARED); err != nil {
			return fmt.Errorf("make %s shared again: %w", root, err)
		}
	case RootBindSelf:
		if err := ops.mount(root, root, unix.MS_BIND); err != nil {
			return fmt.Errorf("bind %s onto itself: %w", root, err)
		}
		if err := ownGroup(ops, root); err != nil {
			_ = ops.detach(root)
			return fmt.Errorf("%w (its new layer was taken away again)", err)
		}
	case RootBindSelfRecursive:
		old, err := ops.openOld(root)
		if err != nil {
			return fmt.Errorf("open %s: %w", root, err)
		}
		defer ops.closeOld(old)
		if err := ops.mount(root, root, unix.MS_BIND|unix.MS_REC); err != nil {
			return fmt.Errorf("bind %s onto itself with the binds below it: %w", root, err)
		}
		if err := ops.mount("", root, unix.MS_PRIVATE); err != nil {
			// The new layer is still a peer of the mount below the root:
			// detaching it would take the old binds with it, so both layers
			// stay (every bind is on both); the next run repairs it.
			return fmt.Errorf("make %s private: %w (its new layer stays above the old one; the next run tries again)", root, err)
		}
		if err := ops.mount("", root, unix.MS_SHARED); err != nil {
			// Private now, so its removal takes only its copies: the old
			// binds below it put the root back as it was.
			_ = ops.detach(root)
			return fmt.Errorf("make %s shared: %w (its new layer was taken away again)", root, err)
		}
		// The old layer is read after the new one is in place, so a bind that
		// landed on it meanwhile is detached too (it has its copy on the new
		// layer only if it was there before the recursive bind; the lock keeps
		// the helpers' and the view units' own mounts out of that moment).
		return detachOldLayer(ops, root, old)
	default:
		return fmt.Errorf("%s: no step for %v", root, step)
	}
	return nil
}

// ownGroup makes the new layer at root private, then shared: a peer group of
// its own.
func ownGroup(ops rootOps, root string) error {
	if err := ops.mount("", root, unix.MS_PRIVATE); err != nil {
		return fmt.Errorf("make %s private: %w", root, err)
	}
	if err := ops.mount("", root, unix.MS_SHARED); err != nil {
		return fmt.Errorf("make %s shared: %w", root, err)
	}
	return nil
}

// detachOldLayer detaches every mount the new layer hides, through the old
// layer's descriptor (/proc/self/fd/<fd>/<path below the root>: the walk
// starts on the old layer and enters each old bind). Two rounds at most;
// whatever is still hidden after them is named.
func detachOldLayer(ops rootOps, root string, old int) error {
	for round := 0; round < 2; round++ {
		table, err := ops.table()
		if err != nil {
			return fmt.Errorf("read the mount table: %w", err)
		}
		hidden := OldLayer(table, root)
		if len(hidden) == 0 {
			return nil
		}
		for _, rel := range hidden {
			path := "/proc/self/fd/" + strconv.Itoa(old) + "/" + rel
			if err := ops.detach(path); err != nil && !errors.Is(err, unix.EINVAL) && !errors.Is(err, unix.ENOENT) {
				return fmt.Errorf("detach the old bind at %s/%s: %w", root, rel, err)
			}
		}
	}
	table, err := ops.table()
	if err != nil {
		return fmt.Errorf("read the mount table: %w", err)
	}
	if hidden := OldLayer(table, root); len(hidden) > 0 {
		return fmt.Errorf("%d old binds stay hidden below %s (the first: %s)", len(hidden), root, hidden[0])
	}
	return nil
}

// GuardRootMount is the helper's call before a mount below root: it takes the
// root's lock and makes the root a mount point of its own in a group of its
// own. The lock is held until unlock is called (the end of the bind), also
// when that failed; err then says why, and the caller binds as before (a site
// never stops starting for it). unlock is never nil.
func GuardRootMount(root string) (unlock func(), err error) {
	unlock, err = LockRoot(root)
	if err != nil {
		return func() {}, err
	}
	if _, err := EnsureRootMountLocked(root); err != nil {
		return unlock, err
	}
	return unlock, nil
}

// rootMountFailure is what the journal says when a root could not be made a
// mount point of its own in a group of its own, or binds stay hidden below
// it: the reason, that the unit starts as before, who looks and how it goes
// on (D-024), in English and Turkish.
func rootMountFailure(prefix, root, unit string, err error) []string {
	return []string{
		fmt.Sprintf("%s: %s could not be made a mount point of its own, or binds stayed hidden below it (%v), so the folders bound below it can show by name in the mount table of other sites' programs, PHP and tasks; %s starts as before. "+
			"The server's administrator looks with: findmnt -o TARGET,PROPAGATION %s ; every start tries again, and the panel's Problems now names it until it holds.", prefix, root, err, unit, root),
		fmt.Sprintf("%s: %s kendi bağlama noktası yapılamadı ya da altında gizli bağlamalar kaldı (%v); bu yüzden altına bağlanan klasörler diğer sitelerin programlarının, PHP'sinin ve görevlerinin bağlama tablosunda adlarıyla görünebilir; %s eskisi gibi başlar. "+
			"Sunucu yöneticisi şu komutla bakar: findmnt -o TARGET,PROPAGATION %s ; her başlangıç yeniden dener ve panelin Şu anki sorunlar bölümü bu tutana dek onu adlandırır.", prefix, root, err, unit, root),
	}
}
