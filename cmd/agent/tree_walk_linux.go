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
// to the open parent. A removal goes to any depth with a bounded number of
// open descriptors (a verified chain, treeChain); the entries one walk looks
// at are bounded, and every entry it looked at is removed, so the next
// attempt goes on. An entry that changed under the walk ends it with a typed
// failure and what is left stays for the next attempt.
//
// Root, hesabın yazabildiği bir ağaçta yol izlemez: üst klasör güvenilir bir
// yürüyüşle açılır, her adım açık bir klasöre göre yapılır; bağlantı ve bağlama
// noktası asla izlenmez; değişen bir giriş yürüyüşü tipli bir hatayla bitirir.

const (
	// treeWalkOpenChain bounds how many folders of a removal's chain are
	// open at once; the others are opened again when the walk comes back up.
	treeWalkOpenChain = 16
	// treeWalkBatch is how many names a removal reads from a folder before
	// it removes them and reads again.
	treeWalkBatch = 1024
)

// Typed failures of a walk. Each leaves what is not yet removed in place.
var (
	// errTreeWalkChanged: an entry was replaced between being listed and
	// being opened (a folder swapped for a link, a file or another folder).
	errTreeWalkChanged = errors.New("an entry changed while it was being removed")
	// errTreeWalkAttached: something is attached (a mount, or another device).
	errTreeWalkAttached = errors.New("something is attached")
	// errTreeWalkBounds: the tree holds more entries than one walk looks at
	// (a removal removed those it looked at; the next one goes on).
	errTreeWalkBounds = errors.New("the folder holds more entries than one walk goes through")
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

// treeWalkMaxEntries bounds how many entries one walk looks at. A removal
// removes every entry it looked at, so a larger tree (or one the account
// keeps filling) is removed over several attempts, each going on from where
// the last stopped. A variable only so that a test can make it small.
var treeWalkMaxEntries = 250000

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
	return w.countListed(1, where)
}

// countListed adds n entries to the walk's count.
func (w *treeWalk) countListed(n int, where string) error {
	w.entries += n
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

// listBatch reads at most limit names from an open folder, from its start.
// A removal reads a batch, removes it and reads again, so a folder of any
// size is emptied in steps that each remove what they read.
func (w *treeWalk) listBatch(fd int, where string, limit int) ([]string, error) {
	if _, err := unix.Seek(fd, 0, 0); err != nil {
		return nil, err
	}
	var names []string
	buf := make([]byte, 32*1024)
	for len(names) < limit {
		n, err := unix.Getdents(fd, buf)
		if err != nil {
			return nil, fmt.Errorf("list %s: %w", where, err)
		}
		if n <= 0 {
			break
		}
		_, _, names = unix.ParseDirent(buf[:n], limit-len(names), names)
	}
	return names, nil
}

// treeChainLevel is one folder of a removal's chain from the tree's top to
// the folder being emptied: its name in the folder above, what it was when it
// was opened (device and inode), and its descriptor while it is open.
type treeChainLevel struct {
	name string
	dev  uint64
	ino  uint64
	fd   int
	// names and next: a measurement's listing of the folder and how far it
	// got (a removal reads its folders again instead).
	names []string
	next  int
}

// treeChain is a removal's verified chain. At most treeWalkOpenChain of its
// folders are open at once; a folder whose descriptor was closed is opened
// again from the nearest open folder above it (or from the trusted parent),
// one folder at a time beneath the one above, each compared with the device
// and inode it had: never a path, never "..", never a link.
type treeChain struct {
	w        *treeWalk
	parentFD int
	top      string
	levels   []treeChainLevel
}

// where names a folder of the chain for a typed failure: the tree's top and
// how far down it is (a path thousands of folders deep is not written out).
func (c *treeChain) where(depth int, name string) string {
	if depth == 0 {
		return c.top
	}
	return fmt.Sprintf("%s (%d folders down, %q)", c.top, depth, name)
}

// fdAbove is the open descriptor of the folder above level i: the trusted
// parent for the top.
func (c *treeChain) fdAbove(i int) int {
	if i == 0 {
		return c.parentFD
	}
	return c.levels[i-1].fd
}

// trim closes the descriptors of the folders above the newest
// treeWalkOpenChain ones.
func (c *treeChain) trim() {
	open := 0
	for i := len(c.levels) - 1; i >= 0; i-- {
		if c.levels[i].fd < 0 {
			continue
		}
		open++
		if open > treeWalkOpenChain {
			_ = unix.Close(c.levels[i].fd)
			c.levels[i].fd = -1
		}
	}
}

// ensureOpen opens level i again if its descriptor was closed: from the
// nearest open folder above it, each folder beneath the one above and
// compared with what it was.
func (c *treeChain) ensureOpen(i int) error {
	_, err := c.ensureOpenAt(i)
	return err
}

// ensureOpenAt is ensureOpen that also says which level could not be opened
// again.
func (c *treeChain) ensureOpenAt(i int) (int, error) {
	if c.levels[i].fd >= 0 {
		return i, nil
	}
	start := i
	for start > 0 && c.levels[start-1].fd < 0 {
		start--
	}
	for k := start; k <= i; k++ {
		level := &c.levels[k]
		listed := unix.Stat_t{Dev: level.dev, Ino: level.ino, Mode: unix.S_IFDIR}
		fd, err := c.w.openListed(c.fdAbove(k), level.name, c.where(k, level.name), &listed)
		if err != nil {
			return k, err
		}
		level.fd = fd
		c.trim()
	}
	return i, nil
}

// close closes every descriptor the chain holds.
func (c *treeChain) close() {
	for i := range c.levels {
		if c.levels[i].fd >= 0 {
			_ = unix.Close(c.levels[i].fd)
			c.levels[i].fd = -1
		}
	}
}

// removeName removes one entry of the open folder fd that is not a folder,
// or opens the folder and adds it to the chain.
func (c *treeChain) removeName(fd int, name string, depth int) (descended bool, err error) {
	where := c.where(depth, name)
	// Every name looked at counts, also one that is gone when it is
	// inspected: an account that keeps making and removing names cannot keep
	// the walk going.
	if err := c.w.count(where); err != nil {
		return false, err
	}
	var listed unix.Stat_t
	if err := unix.Fstatat(fd, name, &listed, unix.AT_SYMLINK_NOFOLLOW); err != nil {
		if errors.Is(err, unix.ENOENT) {
			return false, nil
		}
		return false, fmt.Errorf("inspect %s: %w", where, err)
	}
	if uint64(listed.Dev) != c.w.dev {
		return false, &treeWalkError{errTreeWalkAttached, where}
	}
	if listed.Mode&unix.S_IFMT != unix.S_IFDIR {
		// A file, a link or a device: the name itself goes, never what a
		// link points to.
		if err := unix.Unlinkat(fd, name, 0); err != nil && !errors.Is(err, unix.ENOENT) {
			if errors.Is(err, unix.EBUSY) {
				return false, &treeWalkError{errTreeWalkAttached, where}
			}
			if errors.Is(err, unix.EISDIR) {
				return false, &treeWalkError{errTreeWalkChanged, where}
			}
			return false, fmt.Errorf("remove %s: %w", where, err)
		}
		return false, nil
	}
	opened, err := c.w.openListed(fd, name, where, &listed)
	if err != nil {
		return false, err
	}
	if listed.Mode&0o700 != 0o700 {
		// The closed folder named after the domain (0000), or a folder the
		// account closed: opened on its own descriptor only.
		if err := unix.Fchmod(opened, 0o700); err != nil {
			_ = unix.Close(opened)
			return false, fmt.Errorf("open up %s: %w", where, err)
		}
	}
	c.levels = append(c.levels, treeChainLevel{name: name, dev: uint64(listed.Dev), ino: uint64(listed.Ino), fd: opened})
	c.trim()
	return true, nil
}

// removeEntry removes name in the open folder parentFD and everything below
// it, by descriptor only, at any depth: the walk keeps a verified chain of
// the folders it is in (treeChain) instead of one open descriptor per level,
// empties the deepest folder a batch at a time, removes it beneath the folder
// above and goes on there. Every batch removes what it read, so a walk that
// stops at the entries bound has made progress and the next one goes on.
func (w *treeWalk) removeEntry(parentFD int, name, where string) error {
	c := &treeChain{w: w, parentFD: parentFD, top: where}
	defer c.close()
	descended, err := c.removeName(parentFD, name, 0)
	if err != nil || !descended {
		return err
	}
	for len(c.levels) > 0 {
		i := len(c.levels) - 1
		if err := c.ensureOpen(i); err != nil {
			return err
		}
		names, err := w.listBatch(c.levels[i].fd, c.where(i, c.levels[i].name), treeWalkBatch)
		if err != nil {
			return err
		}
		if len(names) > 0 {
			for _, child := range names {
				down, err := c.removeName(c.levels[i].fd, child, i+1)
				if err != nil {
					return err
				}
				if down {
					break
				}
			}
			continue
		}
		// The folder is empty: it goes beneath the folder above, which is
		// opened again first when its descriptor was closed.
		level := c.levels[i]
		_ = unix.Close(level.fd)
		c.levels = c.levels[:i]
		if i > 0 {
			if err := c.ensureOpen(i - 1); err != nil {
				return err
			}
		}
		levelWhere := c.where(i, level.name)
		if err := unix.Unlinkat(c.fdAbove(i), level.name, unix.AT_REMOVEDIR); err != nil && !errors.Is(err, unix.ENOENT) {
			switch {
			case errors.Is(err, unix.EBUSY):
				return &treeWalkError{errTreeWalkAttached, levelWhere}
			case errors.Is(err, unix.ENOTDIR), errors.Is(err, unix.ENOTEMPTY), errors.Is(err, unix.EEXIST):
				return &treeWalkError{errTreeWalkChanged, levelWhere}
			}
			return fmt.Errorf("remove %s: %w", levelWhere, err)
		}
	}
	return nil
}

// removeTreeBeneath removes the entry name of the folder parent (absolute,
// opened by the trusted walk) and everything in it on the parent's device,
// by descriptor only. An absent entry is not an error, and neither is an
// absent parent: nothing can be beneath a folder that does not exist (18
// December 2026: on a fresh server the file access folder exists only once
// file access was first saved, and a site's deletion stopped there).
func removeTreeBeneath(parent, name string) error {
	if name == "" || name == "." || name == ".." || strings.Contains(name, "/") {
		return fmt.Errorf("refusing to remove %q in %s", name, parent)
	}
	parentFD, err := openTrustedDir(parent)
	if treeWalkParentAbsent(err) {
		return nil
	}
	if err != nil {
		return err
	}
	defer unix.Close(parentFD)
	var parentStat unix.Stat_t
	if err := unix.Fstat(parentFD, &parentStat); err != nil {
		return err
	}
	walk := &treeWalk{dev: uint64(parentStat.Dev)}
	return walk.removeEntry(parentFD, name, filepath.Join(parent, name))
}

// treeWalkParentAbsent says whether openTrustedDir failed only because a
// folder on the way does not exist. The walk opens each step without
// following a link (RESOLVE_NO_SYMLINKS, O_NOFOLLOW), so a link in a step's
// place, live or dangling, is refused as untrusted (ELOOP), a file in its
// place too (ENOTDIR), and any other failure (a folder that cannot be read,
// one others can change) stays the error it is: only a step that is not
// there at all is ENOENT.
func treeWalkParentAbsent(err error) bool {
	return err != nil && errors.Is(err, unix.ENOENT) && !errors.Is(err, errTreeWalkUntrusted)
}

// skippedByMeasure says whether a failure to open a folder only leaves that
// folder out of a measurement: an attached folder is counted where it
// belongs, an entry that changed is counted at the next measurement.
func skippedByMeasure(err error) bool {
	var typed *treeWalkError
	return errors.As(err, &typed) && (typed.kind == errTreeWalkAttached || typed.kind == errTreeWalkChanged)
}

// measureName adds the allocated bytes of the entry name of the open folder
// fd; a folder is opened, listed and added to the chain, to be measured
// next. It never renames, removes or changes anything.
func (c *treeChain) measureName(fd int, name string, depth int) error {
	where := c.where(depth, name)
	var listed unix.Stat_t
	if err := unix.Fstatat(fd, name, &listed, unix.AT_SYMLINK_NOFOLLOW); err != nil {
		if errors.Is(err, unix.ENOENT) {
			return nil
		}
		return fmt.Errorf("inspect %s: %w", where, err)
	}
	if uint64(listed.Dev) != c.w.dev {
		return nil
	}
	key := [2]uint64{uint64(listed.Dev), uint64(listed.Ino)}
	if !c.w.seen[key] {
		c.w.seen[key] = true
		c.w.bytes += int64(listed.Blocks) * 512
	}
	if listed.Mode&unix.S_IFMT != unix.S_IFDIR {
		return nil
	}
	opened, err := c.w.openListed(fd, name, where, &listed)
	if err != nil {
		if skippedByMeasure(err) {
			return nil
		}
		return err
	}
	names, err := c.w.listDir(opened, where)
	if err == nil {
		// A measurement counts the names it listed: every entry is listed
		// once, in its folder, and what the chain holds stays bounded.
		err = c.w.countListed(len(names), where)
	}
	if err != nil {
		_ = unix.Close(opened)
		return err
	}
	c.levels = append(c.levels, treeChainLevel{name: name, dev: uint64(listed.Dev), ino: uint64(listed.Ino), fd: opened, names: names})
	c.trim()
	return nil
}

// measureChain measures every folder the chain holds, the deepest first, at
// any depth: each level keeps the names it listed and how far it got, and a
// level whose descriptor was closed is opened again from above and compared
// with what it was. A folder that cannot be opened again (it changed, or
// something is attached there now) is left out with what is below it; what
// was counted stays counted.
func (c *treeChain) measureChain() error {
	for len(c.levels) > 0 {
		i := len(c.levels) - 1
		if failed, err := c.ensureOpenAt(i); err != nil {
			if !skippedByMeasure(err) {
				return err
			}
			for k := failed; k < len(c.levels); k++ {
				if c.levels[k].fd >= 0 {
					_ = unix.Close(c.levels[k].fd)
				}
			}
			c.levels = c.levels[:failed]
			continue
		}
		level := &c.levels[i]
		if level.next >= len(level.names) {
			_ = unix.Close(level.fd)
			c.levels = c.levels[:i]
			continue
		}
		name := level.names[level.next]
		level.next++
		if err := c.measureName(level.fd, name, i+1); err != nil {
			return err
		}
	}
	return nil
}

// measureTreeBeneath sums the allocated bytes of the entries of the folder
// dir (opened by the trusted walk) except those skip names, never crossing a
// mount (a bind of the same file system included), never following a link
// and never changing anything, at any depth. When the walk stops (the
// entries bound, an error) the bytes counted so far are returned with the
// error: they are never dropped. An absent folder measures 0.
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
		if err := walk.count(filepath.Join(dir, name)); err != nil {
			return walk.bytes, err
		}
		chain := &treeChain{w: walk, parentFD: readFD, top: filepath.Join(dir, name)}
		err := chain.measureName(readFD, name, 0)
		if err == nil {
			err = chain.measureChain()
		}
		chain.close()
		if err != nil {
			return walk.bytes, err
		}
	}
	return walk.bytes, nil
}
