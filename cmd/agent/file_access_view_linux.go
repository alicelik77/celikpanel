//go:build linux

package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/alicelik/celikpanel/internal/fileaccess"
	"github.com/alicelik/celikpanel/internal/hostingpath"
	"github.com/alicelik/celikpanel/internal/sandboxbind"
	"golang.org/x/sys/unix"
)

// The file access view's folders (docs/FILE-ACCESS-VIEW.md). Every folder
// here is root's: the account's root is readable by the account's own group
// and writable by nobody but root, the folder named after the domain is
// closed (0000) while nothing is attached, and the link from the site's
// number is root's too. The account can change nothing on its way to the
// site's folder.

// prepareFileAccessViewRoot makes access/ (0711), its README, the account's
// root (root:<its group> 0750), the folder named after the domain (root
// 0000, untouched while something is attached on it) and, for an account
// that had access before, the link <domain id> -> <domain>.
func prepareFileAccessViewRoot(e fileaccess.Entry, gid int) error {
	if !e.View || gid <= 0 {
		return errors.New("the entry is not in the view layout")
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
	link := filepath.Join(root, fileaccess.OldLinkName(e))
	current, readErr := os.Readlink(link)
	switch {
	case e.Old && readErr == nil && current == e.Domain:
	case readErr == nil:
		// A link CelikPanel made for another name, or one not wanted now.
		if err := os.Remove(link); err != nil {
			return fmt.Errorf("remove %s: %w", link, err)
		}
	default:
		if info, err := os.Lstat(link); err == nil {
			return fmt.Errorf("%s exists and is not a link (%s)", link, info.Mode().Type())
		}
	}
	if e.Old && !(readErr == nil && current == e.Domain) {
		if err := os.Symlink(e.Domain, link); err != nil {
			return fmt.Errorf("make the link %s: %w", link, err)
		}
		if err := os.Lchown(link, 0, 0); err != nil {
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
// nothing is attached under it; it is proved again here, so a removal never
// reaches a site's files.
func removeFileAccessViewRoot(account string) error {
	root := fileaccess.ViewRoot(account)
	if filepath.Dir(root) != fileaccess.AccessRoot() || !fileaccess.ValidUsername(account) {
		return fmt.Errorf("refusing to remove %s", root)
	}
	info, err := os.Lstat(root)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		return fmt.Errorf("%s is not a folder", root)
	}
	mounts, err := fileAccessMountsUnder(root)
	if err != nil {
		return err
	}
	if len(mounts) > 0 {
		return fmt.Errorf("something is still attached at %s", mounts[0])
	}
	return removeTreeOnOneDevice(root)
}

// removeFileAccessJailDir removes one jail top-level name (a folder or a
// link) on the same device as its parent.
func removeFileAccessJailDir(target string) error {
	info, err := os.Lstat(target)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		return os.Remove(target)
	}
	return removeTreeOnOneDevice(target)
}

// removeTreeOnOneDevice removes dir and everything in it, refusing to go
// into anything on another device (an attachment the mount table did not
// show).
func removeTreeOnOneDevice(dir string) error {
	var top unix.Stat_t
	if err := unix.Lstat(dir, &top); err != nil {
		return err
	}
	var walk func(string) error
	walk = func(current string) error {
		var stat unix.Stat_t
		if err := unix.Lstat(current, &stat); err != nil {
			if errors.Is(err, unix.ENOENT) {
				return nil
			}
			return err
		}
		if stat.Dev != top.Dev {
			return fmt.Errorf("%s is on another device; it is left as it is", current)
		}
		// A bind mount of the same file system has the same device: a folder
		// that is the root of a mount (the site's folder attached after the
		// mount table was read) is never entered. A kernel without statx's
		// mount attribute relies on the mount table's check alone.
		if current != dir && stat.Mode&unix.S_IFMT == unix.S_IFDIR && fileAccessIsMountRoot(current) {
			return fmt.Errorf("%s has something attached; it is left as it is", current)
		}
		if stat.Mode&unix.S_IFMT == unix.S_IFDIR {
			if stat.Mode&0o700 != 0o700 {
				// The closed folder named after the domain (0000).
				if err := os.Chmod(current, 0o700); err != nil {
					return err
				}
			}
			entries, err := os.ReadDir(current)
			if err != nil {
				return err
			}
			for _, entry := range entries {
				if err := walk(filepath.Join(current, entry.Name())); err != nil {
					return err
				}
			}
		}
		if err := os.Remove(current); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return nil
	}
	return walk(dir)
}

// fileAccessIsMountRoot says whether a folder is the root of a mount
// (statx's STATX_ATTR_MOUNT_ROOT, Linux 5.8 and later).
func fileAccessIsMountRoot(path string) bool {
	var sx unix.Statx_t
	if err := unix.Statx(unix.AT_FDCWD, path, unix.AT_SYMLINK_NOFOLLOW, unix.STATX_TYPE, &sx); err != nil {
		return false
	}
	return sx.Attributes_mask&unix.STATX_ATTR_MOUNT_ROOT != 0 && sx.Attributes&unix.STATX_ATTR_MOUNT_ROOT != 0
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

// fileAccessProcessRootIn says whether a running process has its root at or
// below dir (sshd's chroot of an open session shows there).
func fileAccessProcessRootIn(dir string) bool {
	dir = filepath.Clean(dir)
	entries, err := os.ReadDir("/proc")
	if err != nil {
		// Unknown: the jail is kept for a later pass.
		return true
	}
	for _, entry := range entries {
		name := entry.Name()
		if name == "" || name[0] < '0' || name[0] > '9' {
			continue
		}
		root, err := os.Readlink(filepath.Join("/proc", name, "root"))
		if err != nil {
			continue
		}
		if root == dir || strings.HasPrefix(root, dir+"/") {
			return true
		}
	}
	return false
}

func localFileAccessGroupPrivate(gid, uid uint32) error {
	return sandboxbind.LocalGroupPrivate(gid, uid)
}
