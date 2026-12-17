//go:build !linux

package sandboxbind

import (
	"errors"
	"fmt"
	"io"
)

// CheckAppFolder needs Linux (openat2).
func CheckAppFolder(appDir string, uid uint32) error {
	if _, err := PlanFor(appDir, uid); err != nil {
		return err
	}
	return errors.New("the app folder check runs only on Linux")
}

// CheckLoginFolder needs Linux (openat2).
func CheckLoginFolder(req FTPRequest) error {
	if err := ValidFTPRequest(req); err != nil {
		return err
	}
	return errors.New("the login folder check runs only on Linux")
}

// CheckSiteFolder needs Linux (openat2).
func CheckSiteFolder(site, folder string) error {
	return errors.New("the folder check runs only on Linux")
}

// CheckPHPSocket needs Linux (lstat of the owner and the kind).
func CheckPHPSocket(root string, siteID int, uid uint32) error {
	return errors.New("the socket check runs only on Linux")
}

// RemovePHPSocketFolder needs Linux (removal by descriptors, never following
// a link); nothing is removed.
func RemovePHPSocketFolder(root string, siteID int) (string, error) {
	return "", errors.New("the socket folder's removal runs only on Linux")
}

// Main needs Linux.
func Main(_ []string, stderr io.Writer) int {
	fmt.Fprintln(stderr, "celikpanel-sandbox: the helper runs only on Linux")
	return 1
}

// LockRoot needs Linux (flock of the root's folder).
func LockRoot(root string) (func(), error) {
	return nil, errors.New("the root's lock is taken only on Linux")
}

// EnsureRootMount needs Linux (mount propagation); nothing is changed.
func EnsureRootMount(root string) (RootStep, error) {
	return RootInOwnGroup, errors.New("a mount point of its own is made only on Linux")
}

// RootInUseNow needs Linux (the kernel's mount table); nothing is mounted.
func RootInUseNow(root string) bool { return false }

// RootWanted needs Linux; no root is made a mount point.
func RootWanted(root string) bool { return false }
