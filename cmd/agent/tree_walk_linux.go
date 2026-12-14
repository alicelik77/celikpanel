//go:build linux

package main

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"golang.org/x/sys/unix"
)

// Root's walks over a tree an account can write to (14 December 2026,
// docs/FILE-ACCESS-VIEW.md "The ends"). An account's own root holds the
// command-line jail's /tmp, which the account writes to, and a site's
// staging folder can hold files of the site's account. Root never follows
// anything there by path: the parent of the tree is opened by a trusted walk
// (every folder on the way root's and not writable by others, no link), then
// every step is relative to an open folder. Each folder is opened with
// O_NOFOLLOW|O_DIRECTORY and RESOLVE_NO_SYMLINKS|RESOLVE_NO_XDEV beneath its
// parent and compared with what was listed (device, inode, type); a folder
// that is the root of a mount, or on another device, is never entered; a mode
// is changed only on the open descriptor; every removal is unlinkat relative
// to the open parent. Depth and entries are bounded. An entry that changed
// under the walk ends it with a typed failure and what is left stays for the
// next attempt.
//
// Root, hesabın yazabildiği bir ağaçta yol izlemez: üst klasör güvenilir bir
// yürüyüşle açılır, her adım açık bir klasöre göre yapılır; bağlantı ve bağlama
// noktası asla izlenmez; değişen bir giriş yürüyüşü tipli bir hatayla bitirir.

const (
	// treeWalkMaxDepth bounds how deep a walk goes below the folder it
	// removes or measures.
	treeWalkMaxDepth = 64
	// treeWalkMaxEntries bounds how many entries one walk looks at; a larger
	// tree is removed over several attempts.
	treeWalkMaxEntries = 250000
	// treeWalkRelists bounds how often a folder is listed again when new
	// entries appear in it while it is being emptied.
	treeWalkRelists = 3
)

// Typed failures of a walk. Each leaves what is not yet removed in place.
var (
	// errTreeWalkChanged: an entry was replaced between being listed and
	// being opened (a folder swapped for a link, a file or another folder).
	errTreeWalkChanged = errors.New("an entry changed while it was being removed")
	// errTreeWalkAttached: something is attached (a mount, or another device).
	errTreeWalkAttached = errors.New("something is attached")
	// errTreeWalkBounds: the tree is deeper or larger than one walk goes.
	errTreeWalkBounds = errors.New("the folder is deeper or larger than one removal goes")
	// errTreeWalkUntrusted: a folder above the tree is not root's or can be
	// changed by others.
	errTreeWalkUntrusted = errors.New("a folder above it is not root's or can be changed by others")
)

// treeWalkError names where a typed failure happened.
type treeWalkError struct {
	kind  error
	where string
}

func (e *treeWalkError) Error() string { return e.where + ": " + e.kind.Error() }
func (e *treeWalkError) Unwrap() error { return e.kind }

// Seams for tests.
var (
	// treeWalkListed is called after an entry was listed and before it is
	// opened: a test replaces a folder by a link here.
	treeWalkListed = func(parentFD int, name string) {}
	// treeWalkTrustedOwner is the owner every folder of the trusted walk must
	// have besides root; root alone in production.
	treeWalkTrustedOwner = uint32(0)
	// treeWalkOpenat2 opens one entry beneath an open folder.
	treeWalkOpenat2 = unix.Openat2
)

const treeWalkResolve = unix.RESOLVE_BENEATH | unix.RESOLVE_NO_SYMLINKS | unix.RESOLVE_NO_MAGICLINKS | unix.RESOLVE_NO_XDEV

// openTrustedDir opens dir (absolute) one folder at a time from "/": no
// link anywhere, and every folder root's (or the test's owner) and not
// writable by group or others unless it is sticky (a sticky folder's
// entries of another owner cannot be renamed or removed by others).
func openTrustedDir(dir string) (int, error) {
	clean := filepath.Clean(dir)
	if !filepath.IsAbs(clean) {
		return -1, fmt.Errorf("%s is not an absolute path", dir)
	}
	fd, err := unix.Open("/", unix.O_PATH|unix.O_DIRECTORY|unix.O_CLOEXEC, 0)
	if err != nil {
		return -1, err
	}
	check := func(fd int, where string) error {
		var stat unix.Stat_t
		if err := unix.Fstat(fd, &stat); err != nil {
			return err
		}
		if stat.Uid != 0 && stat.Uid != treeWalkTrustedOwner {
			return &treeWalkError{errTreeWalkUntrusted, where}
		}
		if stat.Mode&0o022 != 0 && stat.Mode&unix.S_ISVTX == 0 {
			return &treeWalkError{errTreeWalkUntrusted, where}
		}
		return nil
	}
	if err := check(fd, "/"); err != nil {
		_ = unix.Close(fd)
		return -1, err
	}
	current := "/"
	for _, part := range strings.Split(strings.TrimPrefix(clean, "/"), "/") {
		if part == "" {
			continue
		}
		current = filepath.Join(current, part)
		next, err := treeWalkOpenat2(fd, part, &unix.OpenHow{
			Flags:   unix.O_PATH | unix.O_DIRECTORY | unix.O_NOFOLLOW | unix.O_CLOEXEC,
			Resolve: unix.RESOLVE_BENEATH | unix.RESOLVE_NO_SYMLINKS | unix.RESOLVE_NO_MAGICLINKS,
		})
		_ = unix.Close(fd)
		if err != nil {
			if errors.Is(err, unix.ELOOP) || errors.Is(err, unix.ENOTDIR) {
				return -1, &treeWalkError{errTreeWalkUntrusted, current}
			}
			return -1, fmt.Errorf("open %s: %w", current, err)
		}
		fd = next
		if err := check(fd, current); err != nil {
			_ = unix.Close(fd)
			return -1, err
		}
	}
	return fd, nil
}

// treeWalk is one walk's bounds and the device it stays on.
type treeWalk struct {
	dev     uint64
	entries int
	// bytes and seen are a measurement's sum and the inodes it counted.
	bytes int64
	seen  map[[2]uint64]bool
}

func (w *treeWalk) count(where string) error {
	w.entries++
	if w.entries > treeWalkMaxEntries {
		return &treeWalkError{errTreeWalkBounds, where}
	}
	return nil
}

// openListed opens the folder name beneath parentFD and proves it is the
// folder that was listed: not a link, not a mount point, the same device and
// inode, on the walk's device.
func (w *treeWalk) openListed(parentFD int, name, where string, listed *unix.Stat_t) (int, error) {
	treeWalkListed(parentFD, name)
	fd, err := treeWalkOpenat2(parentFD, name, &unix.OpenHow{
		Flags:   unix.O_RDONLY | unix.O_DIRECTORY | unix.O_NOFOLLOW | unix.O_CLOEXEC,
		Resolve: treeWalkResolve,
	})
	switch {
	case err == nil:
	case errors.Is(err, unix.EXDEV):
		return -1, &treeWalkError{errTreeWalkAttached, where}
	case errors.Is(err, unix.ELOOP), errors.Is(err, unix.ENOTDIR), errors.Is(err, unix.ENOENT):
		return -1, &treeWalkError{errTreeWalkChanged, where}
	default:
		return -1, fmt.Errorf("open %s: %w", where, err)
	}
	var opened unix.Stat_t
	if err := unix.Fstat(fd, &opened); err != nil {
		_ = unix.Close(fd)
		return -1, err
	}
	if opened.Dev != listed.Dev || opened.Ino != listed.Ino || opened.Mode&unix.S_IFMT != unix.S_IFDIR {
		_ = unix.Close(fd)
		return -1, &treeWalkError{errTreeWalkChanged, where}
	}
	if uint64(opened.Dev) != w.dev {
		_ = unix.Close(fd)
		return -1, &treeWalkError{errTreeWalkAttached, where}
	}
	// A bind mount of the same file system has the same device: the folder's
	// mount attribute, read on the descriptor, says whether it is the root
	// of a mount (Linux 5.8 and later; RESOLVE_NO_XDEV above already refused
	// one on every kernel that has openat2).
	var sx unix.Statx_t
	if err := unix.Statx(fd, "", unix.AT_EMPTY_PATH, unix.STATX_TYPE, &sx); err == nil &&
		sx.Attributes_mask&unix.STATX_ATTR_MOUNT_ROOT != 0 && sx.Attributes&unix.STATX_ATTR_MOUNT_ROOT != 0 {
		_ = unix.Close(fd)
		return -1, &treeWalkError{errTreeWalkAttached, where}
	}
	return fd, nil
}

// listDir reads up to the walk's bound of names from an open folder.
func (w *treeWalk) listDir(fd int, where string) ([]string, error) {
	if _, err := unix.Seek(fd, 0, 0); err != nil {
		return nil, err
	}
	var names []string
	buf := make([]byte, 32*1024)
	for {
		n, err := unix.Getdents(fd, buf)
		if err != nil {
			return nil, fmt.Errorf("list %s: %w", where, err)
		}
		if n <= 0 {
			return names, nil
		}
		_, _, names = unix.ParseDirent(buf[:n], -1, names)
		if len(names) > treeWalkMaxEntries {
			return nil, &treeWalkError{errTreeWalkBounds, where}
		}
	}
}

// removeEntry removes name in the open folder parentFD and everything below
// it, by descriptor only.
func (w *treeWalk) removeEntry(parentFD int, name, where string, depth int) error {
	var listed unix.Stat_t
	if err := unix.Fstatat(parentFD, name, &listed, unix.AT_SYMLINK_NOFOLLOW); err != nil {
		if errors.Is(err, unix.ENOENT) {
			return nil
		}
		return fmt.Errorf("inspect %s: %w", where, err)
	}
	if err := w.count(where); err != nil {
		return err
	}
	if uint64(listed.Dev) != w.dev {
		return &treeWalkError{errTreeWalkAttached, where}
	}
	if listed.Mode&unix.S_IFMT != unix.S_IFDIR {
		// A file, a link or a device: the name itself goes, never what a
		// link points to.
		if err := unix.Unlinkat(parentFD, name, 0); err != nil && !errors.Is(err, unix.ENOENT) {
			if errors.Is(err, unix.EBUSY) {
				return &treeWalkError{errTreeWalkAttached, where}
			}
			if errors.Is(err, unix.EISDIR) {
				return &treeWalkError{errTreeWalkChanged, where}
			}
			return fmt.Errorf("remove %s: %w", where, err)
		}
		return nil
	}
	if depth >= treeWalkMaxDepth {
		return &treeWalkError{errTreeWalkBounds, where}
	}
	fd, err := w.openListed(parentFD, name, where, &listed)
	if err != nil {
		return err
	}
	if listed.Mode&0o700 != 0o700 {
		// The closed folder named after the domain (0000), or a folder the
		// account closed: opened on its own descriptor only.
		if err := unix.Fchmod(fd, 0o700); err != nil {
			_ = unix.Close(fd)
			return fmt.Errorf("open up %s: %w", where, err)
		}
	}
	for round := 0; ; round++ {
		names, err := w.listDir(fd, where)
		if err != nil {
			_ = unix.Close(fd)
			return err
		}
		if len(names) == 0 {
			break
		}
		if round >= treeWalkRelists {
			_ = unix.Close(fd)
			return &treeWalkError{errTreeWalkChanged, where}
		}
		for _, child := range names {
			if err := w.removeEntry(fd, child, where+"/"+child, depth+1); err != nil {
				_ = unix.Close(fd)
				return err
			}
		}
	}
	_ = unix.Close(fd)
	if err := unix.Unlinkat(parentFD, name, unix.AT_REMOVEDIR); err != nil && !errors.Is(err, unix.ENOENT) {
		switch {
		case errors.Is(err, unix.EBUSY):
			return &treeWalkError{errTreeWalkAttached, where}
		case errors.Is(err, unix.ENOTDIR), errors.Is(err, unix.ENOTEMPTY), errors.Is(err, unix.EEXIST):
			return &treeWalkError{errTreeWalkChanged, where}
		}
		return fmt.Errorf("remove %s: %w", where, err)
	}
	return nil
}

// removeTreeBeneath removes the entry name of the folder parent (absolute,
// opened by the trusted walk) and everything in it on the parent's device,
// by descriptor only. An absent entry is not an error.
func removeTreeBeneath(parent, name string) error {
	if name == "" || name == "." || name == ".." || strings.Contains(name, "/") {
		return fmt.Errorf("refusing to remove %q in %s", name, parent)
	}
	parentFD, err := openTrustedDir(parent)
	if err != nil {
		return err
	}
	defer unix.Close(parentFD)
	var parentStat unix.Stat_t
	if err := unix.Fstat(parentFD, &parentStat); err != nil {
		return err
	}
	walk := &treeWalk{dev: uint64(parentStat.Dev)}
	return walk.removeEntry(parentFD, name, filepath.Join(parent, name), 0)
}

// measureEntry adds the allocated bytes of name and everything below it.
func (w *treeWalk) measureEntry(parentFD int, name, where string, depth int) error {
	var listed unix.Stat_t
	if err := unix.Fstatat(parentFD, name, &listed, unix.AT_SYMLINK_NOFOLLOW); err != nil {
		if errors.Is(err, unix.ENOENT) {
			return nil
		}
		return fmt.Errorf("inspect %s: %w", where, err)
	}
	if err := w.count(where); err != nil {
		return err
	}
	if uint64(listed.Dev) != w.dev {
		return nil
	}
	key := [2]uint64{uint64(listed.Dev), uint64(listed.Ino)}
	if !w.seen[key] {
		w.seen[key] = true
		w.bytes += int64(listed.Blocks) * 512
	}
	if listed.Mode&unix.S_IFMT != unix.S_IFDIR {
		return nil
	}
	if depth >= treeWalkMaxDepth {
		return &treeWalkError{errTreeWalkBounds, where}
	}
	fd, err := w.openListed(parentFD, name, where, &listed)
	if err != nil {
		var typed *treeWalkError
		if errors.As(err, &typed) && (typed.kind == errTreeWalkAttached || typed.kind == errTreeWalkChanged) {
			// Not counted: an attached folder is counted where it belongs, an
			// entry that changed is counted at the next measurement.
			return nil
		}
		return err
	}
	defer unix.Close(fd)
	names, err := w.listDir(fd, where)
	if err != nil {
		return err
	}
	for _, child := range names {
		if err := w.measureEntry(fd, child, where+"/"+child, depth+1); err != nil {
			return err
		}
	}
	return nil
}

// measureTreeBeneath sums the allocated bytes of the entries of the folder
// dir (opened by the trusted walk) except those skip names, never crossing a
// mount (a bind of the same file system included) and never following a
// link. An absent folder measures 0.
func measureTreeBeneath(dir string, skip func(name string) bool) (int64, error) {
	fd, err := openTrustedDir(dir)
	if err != nil {
		if errors.Is(err, unix.ENOENT) {
			return 0, nil
		}
		return 0, err
	}
	readFD, err := unix.Openat(fd, ".", unix.O_RDONLY|unix.O_DIRECTORY|unix.O_CLOEXEC, 0)
	_ = unix.Close(fd)
	if err != nil {
		return 0, err
	}
	defer unix.Close(readFD)
	var stat unix.Stat_t
	if err := unix.Fstat(readFD, &stat); err != nil {
		return 0, err
	}
	walk := &treeWalk{dev: uint64(stat.Dev), seen: map[[2]uint64]bool{}}
	names, err := walk.listDir(readFD, dir)
	if err != nil {
		return 0, err
	}
	for _, name := range names {
		if skip != nil && skip(name) {
			continue
		}
		if err := walk.measureEntry(readFD, name, filepath.Join(dir, name), 1); err != nil {
			return walk.bytes, err
		}
	}
	return walk.bytes, nil
}
