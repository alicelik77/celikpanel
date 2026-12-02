//go:build linux

package main

import (
	"log"
	"os"

	"golang.org/x/sys/unix"
)

// reachFileLock takes the shared lock of the reach table (review L-M2): the
// boot unit runs its nft steps under "flock" on the same file.
func reachFileLock(path string) func() {
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		log.Printf("site reach: the lock %s: %v; going on with the Agent's own lock", path, err)
		return func() {}
	}
	if err := unix.Flock(int(f.Fd()), unix.LOCK_EX); err != nil {
		log.Printf("site reach: the lock %s: %v; going on with the Agent's own lock", path, err)
		f.Close()
		return func() {}
	}
	return func() {
		_ = unix.Flock(int(f.Fd()), unix.LOCK_UN)
		f.Close()
	}
}
