//go:build linux

package main

import (
	"os"
	"syscall"
)

// fileOwnerIDs is a file's owner and group (slice C2: the database tools'
// key file must be root's, in the panel's group).
func fileOwnerIDs(info os.FileInfo) (uid, gid uint32, ok bool) {
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return 0, 0, false
	}
	return stat.Uid, stat.Gid, true
}
