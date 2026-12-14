//go:build linux

package main

import (
	"errors"
	"fmt"

	"golang.org/x/sys/unix"
)

// writeSiteHomeMark puts the mark on a home this request has just made (no
// mark there yet: XATTR_CREATE). The home's parent, the sites root, is
// root's and not writable by any account, so the name cannot be swapped; the
// call never follows a link.
func writeSiteHomeMark(home string, mark siteHomeMark) error {
	if err := unix.Lsetxattr(home, siteHomeMarkAttr, []byte(mark.encode()), unix.XATTR_CREATE); err != nil {
		return fmt.Errorf("mark %s: %w", home, err)
	}
	return nil
}

// readSiteHomeMark reads a home's mark without following a link.
func readSiteHomeMark(home string) (siteHomeMark, error) {
	buf := make([]byte, 256)
	n, err := unix.Lgetxattr(home, siteHomeMarkAttr, buf)
	if err != nil {
		switch {
		case errors.Is(err, unix.ENODATA):
			return siteHomeMark{}, errSiteHomeMarkAbsent
		case errors.Is(err, unix.ERANGE):
			// Longer than any mark this version writes: someone else's.
			return siteHomeMark{}, fmt.Errorf("%w: %s", errSiteHomeMarkForeign, home)
		}
		return siteHomeMark{}, fmt.Errorf("read the mark of %s: %w", home, err)
	}
	mark, err := parseSiteHomeMark(string(buf[:n]))
	if err != nil {
		return siteHomeMark{}, fmt.Errorf("%w: %s: %v", errSiteHomeMarkForeign, home, err)
	}
	return mark, nil
}
