//go:build linux

package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

// TestReachFileLockIsShared (review L-M2): the Agent's lock is flock(2) on
// the file the boot unit's "flock" takes: while another holder has it the
// Agent waits; a holder that never lets go stops the wait at its bound.
func TestReachFileLockIsShared(t *testing.T) {
	path := filepath.Join(t.TempDir(), "celikpanel-reach.lock")
	release := reachFileLock(path)
	other, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	if err := unix.Flock(int(other.Fd()), unix.LOCK_EX|unix.LOCK_NB); err == nil {
		t.Fatal("a second holder got the lock the Agent holds")
	}
	release()
	if err := unix.Flock(int(other.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		t.Fatalf("the Agent did not let go: %v", err)
	}
	saved := reachFileLockWait
	t.Cleanup(func() { reachFileLockWait = saved })
	reachFileLockWait = 300 * time.Millisecond
	start := time.Now()
	reachFileLock(path)()
	if waited := time.Since(start); waited < 250*time.Millisecond || waited > 5*time.Second {
		t.Fatalf("waited %v for a holder that never lets go", waited)
	}
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("the lock file: %v %v", info, err)
	}
}
