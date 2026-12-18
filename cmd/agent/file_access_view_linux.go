//go:build linux

package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/alicelik/celikpanel/internal/fileaccess"
	"github.com/alicelik/celikpanel/internal/hostingpath"
	"github.com/alicelik/celikpanel/internal/sandboxbind"
	"golang.org/x/sys/unix"
)

// The folders of an account's own root (docs/FILE-ACCESS-VIEW.md). Every
// folder here is root's: the account's root is readable by the account's own
// group and writable by nobody but root, and the folder named after the
// domain is closed (0000) while nothing is attached. The account can change
// nothing on its way to the site's folder.

// prepareFileAccessViewRoot makes access/ (0711), its README, the account's
// root (root:<its group> 0750) and the folder named after the domain (root
// 0000, untouched while something is attached on it).
func prepareFileAccessViewRoot(e fileaccess.Entry, gid int) error {
	if err := e.Validate(); err != nil {
		return err
	}
	if gid <= 0 {
		return errors.New("the account has no group of its own")
	}
	base := hostingpath.HostingBase()
	if info, err := os.Lstat(base); err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("%s is not a folder", base)
	}
	if err := ensureFileAccessRootDir(fileaccess.AccessRoot(), 0, 0o711); err != nil {
		return err
	}
	readme := fileaccess.AccessReadmePath()
	content := fileaccess.RenderAccessReadme()
	if existing, err := os.ReadFile(readme); err != nil || string(existing) != content {
		if info, err := os.Lstat(readme); err == nil && !info.Mode().IsRegular() {
			return fmt.Errorf("%s is not a file", readme)
		}
		if err := writeJailFile(readme, []byte(content), 0o644); err != nil {
			return fmt.Errorf("write %s: %w", readme, err)
		}
	}
	root := fileaccess.ViewRoot(e.Username)
	if err := ensureFileAccessRootDir(root, gid, 0o750); err != nil {
		return err
	}
	point := fileaccess.ViewDir(e.Username, e.Domain)
	attached, err := fileAccessAttachedOn(root, point)
	if err != nil {
		return err
	}
	if !attached {
		if err := ensureFileAccessRootDir(point, 0, 0); err != nil {
			return err
		}
	}
	return nil
}

// ensureFileAccessRootDir makes dir a real folder owned by root and gid with
// mode, refusing a link or a file in its place.
func ensureFileAccessRootDir(dir string, gid int, mode os.FileMode) error {
	info, err := os.Lstat(dir)
	switch {
	case errors.Is(err, os.ErrNotExist):
		if err := os.Mkdir(dir, 0o700); err != nil {
			return fmt.Errorf("make %s: %w", dir, err)
		}
	case err != nil:
		return err
	case info.Mode()&os.ModeSymlink != 0 || !info.IsDir():
		return fmt.Errorf("%s exists and is not a folder", dir)
	}
	if err := os.Lchown(dir, 0, gid); err != nil {
		return fmt.Errorf("set the owner of %s: %w", dir, err)
	}
	if err := os.Chmod(dir, mode); err != nil {
		return fmt.Errorf("set the mode of %s: %w", dir, err)
	}
	return nil
}

// fileAccessAttachedOn says whether point is a mount point: its device is not
// its parent's. Its mode and owner are then the site's and are not touched.
func fileAccessAttachedOn(parent, point string) (bool, error) {
	var parentStat, pointStat unix.Stat_t
	if err := unix.Lstat(parent, &parentStat); err != nil {
		return false, err
	}
	if err := unix.Lstat(point, &pointStat); err != nil {
		if errors.Is(err, unix.ENOENT) {
			return false, nil
		}
		return false, err
	}
	if pointStat.Dev != parentStat.Dev {
		return true, nil
	}
	mounts, err := fileAccessMountsUnder(point)
	if err != nil {
		return false, err
	}
	return len(mounts) > 0, nil
}

// removeFileAccessViewRoot removes an account's root. The caller proved that
// nothing is attached under it; it is proved again here, and the removal goes
// by descriptor only (tree_walk_linux.go): the jail's /tmp in it is the
// account's, so nothing in the root is ever followed by path, and a folder
// that is the root of a mount is never entered. On a server where file
// access was never saved the access folder does not exist: there is nothing
// to remove and that is done (a link or a file in its place is refused).
func removeFileAccessViewRoot(account string) error {
	root := fileaccess.ViewRoot(account)
	if filepath.Dir(root) != fileaccess.AccessRoot() || !fileaccess.ValidUsername(account) {
		return fmt.Errorf("refusing to remove %s", root)
	}
	mounts, err := fileAccessMountsUnder(root)
	if err != nil {
		return err
	}
	if len(mounts) > 0 {
		return fmt.Errorf("something is still attached at %s", mounts[0])
	}
	return removeAccountRootBeneath(fileaccess.AccessRoot(), account)
}

// removeAccountRootBeneath removes an account's root from the access folder
// access. An access folder that does not exist holds no account's root, so
// that is done (18 December 2026: on a fresh server the folder exists only
// once file access was first saved, and every site's deletion stopped there).
// Only "does not exist" is done (treeWalkParentAbsent): a link in the
// folder's place, live or dangling, or a file there is refused as untrusted,
// and any other failure stays the error it is. The rule is this folder's
// only; removeTreeBeneath keeps an absent parent an error for every other
// caller.
func removeAccountRootBeneath(access, account string) error {
	accessFD, err := openTrustedDir(access)
	if treeWalkParentAbsent(err) {
		return nil
	}
	if err != nil {
		return err
	}
	_ = unix.Close(accessFD)
	return removeTreeBeneath(access, account)
}

// removeFileAccessJailDir removes one jail top-level name (a folder or a
// link) of an account's root, by descriptor only.
func removeFileAccessJailDir(target string) error {
	root := filepath.Dir(target)
	if filepath.Dir(root) != fileaccess.AccessRoot() || !fileaccess.ValidUsername(filepath.Base(root)) {
		return fmt.Errorf("refusing to remove %s", target)
	}
	return removeTreeBeneath(root, filepath.Base(target))
}

// sameFileAccessDir compares two folders by device and inode.
func sameFileAccessDir(a, b string) (bool, error) {
	var first, second unix.Stat_t
	if err := unix.Stat(a, &first); err != nil {
		return false, fmt.Errorf("inspect %s: %w", a, err)
	}
	if err := unix.Stat(b, &second); err != nil {
		return false, fmt.Errorf("inspect %s: %w", b, err)
	}
	return first.Dev == second.Dev && first.Ino == second.Ino, nil
}

func localFileAccessGroupPrivate(gid, uid uint32) error {
	return sandboxbind.LocalGroupPrivate(gid, uid)
}
