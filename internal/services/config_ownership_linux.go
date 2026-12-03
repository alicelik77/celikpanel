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
	uid, root := managedFileRoot()
	if gid <= 0 || !root {
		return managedFileOwnership{}
	}
	return managedFileOwnership{present: true, uid: uid, gid: gid}
}

// managedFileRoot is the owner a created root:<group> file is given and
// whether this process may give it: root, when the process runs as root. A
// test that runs as an ordinary account names its own account in root's
// place (the R3a fix round's test of a site's PHP configuration's group).
var managedFileRoot = func() (int, bool) { return 0, os.Geteuid() == 0 }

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
	return chownManagedFile(file, ownership.uid, ownership.gid)
}

// chownManagedFile gives a written file its owner and group (a test that
// runs as an ordinary account records the call instead).
var chownManagedFile = func(file *os.File, uid, gid int) error { return file.Chown(uid, gid) }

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
