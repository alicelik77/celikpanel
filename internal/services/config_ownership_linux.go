//go:build linux

package services

import (
	"fmt"
	"os"
	"syscall"
)

type managedFileOwnership struct {
	present bool
	uid     int
	gid     int
}

// rootFileOwnership is root:root when the process runs as root (the Agent);
// a test run by another user keeps its own.
func rootFileOwnership() managedFileOwnership {
	if os.Geteuid() != 0 {
		return managedFileOwnership{}
	}
	return managedFileOwnership{present: true}
}

// rootGroupFileOwnership is root:<gid> when the process runs as root and gid
// is positive; otherwise nothing is set (a new file keeps the writer's own).
func rootGroupFileOwnership(gid int) managedFileOwnership {
	if gid <= 0 || os.Geteuid() != 0 {
		return managedFileOwnership{}
	}
	return managedFileOwnership{present: true, gid: gid}
}

func managedOwnershipFromInfo(info os.FileInfo) (managedFileOwnership, error) {
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return managedFileOwnership{}, fmt.Errorf("unsupported file ownership metadata")
	}
	return managedFileOwnership{present: true, uid: int(stat.Uid), gid: int(stat.Gid)}, nil
}

func applyManagedOwnership(file *os.File, ownership managedFileOwnership) error {
	if !ownership.present {
		return nil
	}
	return file.Chown(ownership.uid, ownership.gid)
}

func syncManagedConfigDirectory(path string) error {
	directory, err := os.Open(path)
	if err != nil {
		return err
	}
	if err := directory.Sync(); err != nil {
		_ = directory.Close()
		return err
	}
	return directory.Close()
}
