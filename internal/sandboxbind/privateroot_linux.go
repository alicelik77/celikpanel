//go:build linux

package sandboxbind

import (
	"errors"
	"fmt"
	"os"
	"strconv"

	"golang.org/x/sys/unix"
)

// rootOps is everything EnsurePrivateRoot touches (tests replace it).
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
	table: func() ([]MountLine, error) {
		raw, err := os.ReadFile("/proc/self/mountinfo")
		if err != nil {
			return nil, err
		}
		return ParseMountLines(string(raw)), nil
	},
	mount: func(source, target string, flags uintptr) error {
		return unix.Mount(source, target, "", flags, "")
	},
	detach: func(path string) error { return unix.Unmount(path, unix.MNT_DETACH) },
	openOld: func(root string) (int, error) {
		return unix.Open(root, unix.O_PATH|unix.O_DIRECTORY|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
	},
	closeOld: func(fd int) { _ = unix.Close(fd) },
}

// LockRoot takes the root's exclusive lock: a flock of its folder, which is
// the same inode in every layer bound onto it. Every helper that binds below
// the root holds it from its EnsurePrivateRoot to the end of its bind, so a
// bind never lands on a layer that is being replaced. The folder must exist.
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

// EnsurePrivateRoot makes root a private mount point of its own under its
// lock (LockRoot); see EnsurePrivateRootLocked.
func EnsurePrivateRoot(root string) (RootStep, error) {
	unlock, err := LockRoot(root)
	if err != nil {
		return RootAlreadyPrivate, err
	}
	defer unlock()
	return EnsurePrivateRootLocked(root)
}

// EnsurePrivateRootLocked makes root a private mount point of its own
// (PlanPrivateRoot says how); the caller holds the root's lock. It is
// idempotent: a second call finds RootAlreadyPrivate and does nothing. On a
// failure it leaves the root as it found it where it can (a layer it added is
// taken away again) and says so; the caller goes on without it.
func EnsurePrivateRootLocked(root string) (RootStep, error) {
	return ensurePrivateRoot(kernelRootOps, root)
}

func ensurePrivateRoot(ops rootOps, root string) (RootStep, error) {
	table, err := ops.table()
	if err != nil {
		return RootAlreadyPrivate, fmt.Errorf("read the mount table: %w", err)
	}
	step := PlanPrivateRoot(table, root)
	switch step {
	case RootAlreadyPrivate:
		return step, nil
	case RootMakePrivate:
		if err := ops.mount("", root, unix.MS_PRIVATE); err != nil {
			return step, fmt.Errorf("make %s private: %w", root, err)
		}
	case RootBindSelf:
		if err := ops.mount(root, root, unix.MS_BIND); err != nil {
			return step, fmt.Errorf("bind %s onto itself: %w", root, err)
		}
		if err := ops.mount("", root, unix.MS_PRIVATE); err != nil {
			_ = ops.detach(root)
			return step, fmt.Errorf("make %s private (its new layer was taken away again): %w", root, err)
		}
	case RootBindSelfRecursive:
		old, err := ops.openOld(root)
		if err != nil {
			return step, fmt.Errorf("open %s: %w", root, err)
		}
		defer ops.closeOld(old)
		if err := ops.mount(root, root, unix.MS_BIND|unix.MS_REC); err != nil {
			return step, fmt.Errorf("bind %s onto itself with the binds below it: %w", root, err)
		}
		if err := ops.mount("", root, unix.MS_PRIVATE); err != nil {
			_ = ops.detach(root)
			return step, fmt.Errorf("make %s private (its new layer was taken away again): %w", root, err)
		}
		// The old layer is read after the new one is in place, so a bind that
		// landed on it meanwhile is detached too (it has its copy on the new
		// layer only if it was there before the recursive bind; the lock keeps
		// the helper's own binds out of that moment).
		if err := detachOldLayer(ops, root, old); err != nil {
			return step, err
		}
	}
	after, err := ops.table()
	if err != nil {
		return step, fmt.Errorf("read the mount table again: %w", err)
	}
	if PlanPrivateRoot(after, root) != RootAlreadyPrivate {
		return step, fmt.Errorf("%s is still not a private mount point of its own", root)
	}
	return step, nil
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

// GuardPrivateRoot is the helper's call before a bind below root: it takes
// the root's lock and makes the root a private mount point of its own. The
// lock is held until unlock is called (the end of the bind), also when the
// root could not be made private; err then says why, and the caller binds as
// before (a site never stops starting for it). unlock is never nil.
func GuardPrivateRoot(root string) (unlock func(), err error) {
	unlock, err = LockRoot(root)
	if err != nil {
		return func() {}, err
	}
	if _, err := EnsurePrivateRootLocked(root); err != nil {
		return unlock, err
	}
	return unlock, nil
}

// privateRootFailure is what the journal says when a root could not be made
// private: the reason, that the unit starts as before, who looks and how it
// goes on (D-024), in English and Turkish.
func privateRootFailure(prefix, root, unit string, err error) []string {
	return []string{
		fmt.Sprintf("%s: %s could not be made a mount point of its own (%v), so the folders bound below it can show by name in the mount table of other sites' programs, PHP and tasks; %s starts as before. "+
			"The server's administrator looks with: findmnt -o TARGET,PROPAGATION %s ; every start tries again, and the panel's Problems now names it until it holds.", prefix, root, err, unit, root),
		fmt.Sprintf("%s: %s kendi bağlama noktası yapılamadı (%v); bu yüzden altına bağlanan klasörler diğer sitelerin programlarının, PHP'sinin ve görevlerinin bağlama tablosunda adlarıyla görünebilir; %s eskisi gibi başlar. "+
			"Sunucu yöneticisi şu komutla bakar: findmnt -o TARGET,PROPAGATION %s ; her başlangıç yeniden dener ve panelin Şu anki sorunlar bölümü bu tutana dek onu adlandırır.", prefix, root, err, unit, root),
	}
}
