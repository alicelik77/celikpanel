//go:build linux

package main

import (
	"errors"
	"log"
	"os"
	"time"

	"golang.org/x/sys/unix"
)

// reachFileLockWait bounds the wait for the boot unit's nft steps (each is
// one nft -f): a unit that hangs never stops the Agent's writes for good.
var reachFileLockWait = 2 * time.Minute

// reachFileLock takes the shared lock of the reach table (review L-M2): the
// boot unit runs its nft steps under "flock" on the same file.
func reachFileLock(path string) func() {
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		log.Printf("site reach: the lock %s: %v; going on with the Agent's own lock", path, err)
		return func() {}
	}
	deadline := time.Now().Add(reachFileLockWait)
	for {
		err = unix.Flock(int(f.Fd()), unix.LOCK_EX|unix.LOCK_NB)
		if err == nil {
			break
		}
		if !errors.Is(err, unix.EWOULDBLOCK) || time.Now().After(deadline) {
			log.Printf("site reach: the lock %s: %v; going on with the Agent's own lock", path, err)
			f.Close()
			return func() {}
		}
		time.Sleep(100 * time.Millisecond)
	}
	return func() {
		_ = unix.Flock(int(f.Fd()), unix.LOCK_UN)
		f.Close()
	}
}
