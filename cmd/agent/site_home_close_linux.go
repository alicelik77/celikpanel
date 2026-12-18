//go:build linux

package main

import (
	"errors"
	"fmt"
	"path/filepath"

	"golang.org/x/sys/unix"
)

// A home that stays after its account is gone is never reachable through a
// reused uid (14 December 2026, D-053, review SF2). useradd gives a new
// account the smallest free uid above the others, so the next site of any
// customer can get the uid of an account just removed; files keep their owner
// by number. Before the deletion removes the account, the home's top folder
// is made root's and closed (0700), on a descriptor opened beneath the
// trusted sites folder the way the tree walk opens folders (tree_walk_linux.go):
// no path step, no link followed. Whatever then stays inside, nothing of it
// can be reached by any account. The home's mark is a root-only attribute and
// stays, so a retried deletion still proves it. The home is then removed by
// the same descriptor walk.
//
// Hesap silinmeden önce sitenin klasörü root'a verilir ve kapatılır (0700);
// klasör kalsa bile aynı uid'yi alan yeni bir hesap içine giremez.

// closeSiteHomeToRoot makes the home's top folder root's, mode 0700. A home
// that is not there, or whose sites folder is not there, is not an error.
func closeSiteHomeToRoot(home string) error {
	parent, name := filepath.Dir(home), filepath.Base(home)
	if name == "" || name == "." || name == ".." || name == "/" {
		return fmt.Errorf("refusing to close %q", home)
	}
	parentFD, err := openTrustedDir(parent)
	if treeWalkParentAbsent(err) {
		// No sites folder, so no home in it (a link or a file in a folder's
		// place is still refused).
		return nil
	}
	if err != nil {
		return err
	}
	defer unix.Close(parentFD)
	fd, err := treeWalkOpenat2(parentFD, name, &unix.OpenHow{
		Flags:   unix.O_RDONLY | unix.O_DIRECTORY | unix.O_NOFOLLOW | unix.O_CLOEXEC,
		Resolve: unix.RESOLVE_BENEATH | unix.RESOLVE_NO_SYMLINKS | unix.RESOLVE_NO_MAGICLINKS,
	})
	if errors.Is(err, unix.ENOENT) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("open %s: %w", home, err)
	}
	defer unix.Close(fd)
	if err := unix.Fchown(fd, 0, 0); err != nil {
		return fmt.Errorf("give %s to root: %w", home, err)
	}
	if err := unix.Fchmod(fd, 0o700); err != nil {
		return fmt.Errorf("close %s: %w", home, err)
	}
	return nil
}

// siteHomeRemovalPasses bounds how many walks one removal of a home makes. A
// walk looks at treeWalkMaxEntries entries and removes them; the account is
// gone and the folder root's 0700, so nobody adds entries and each pass makes
// progress.
const siteHomeRemovalPasses = 400

// removeSiteHomeByWalk removes a deleted site's home by the descriptor walk
// beneath the trusted sites folder: never a link followed, never into a
// mount. A home larger than one walk is removed over several passes in the
// same run.
func removeSiteHomeByWalk(home string) error {
	parent, name := filepath.Dir(home), filepath.Base(home)
	var err error
	for pass := 0; pass < siteHomeRemovalPasses; pass++ {
		err = removeTreeBeneath(parent, name)
		if !errors.Is(err, errTreeWalkBounds) {
			return err
		}
	}
	return err
}
