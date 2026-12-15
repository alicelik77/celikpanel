//go:build linux

package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/alicelik/celikpanel/internal/fileaccess"
)

// killFTPLoginSessions ends every open session of a login. A login shares
// the site's uid, so its processes are found by their root: sshd's
// internal-sftp and vsftpd's session run chrooted in the login's jail. The
// site's own processes (PHP, Node) are never touched.
func killFTPLoginSessions(login string) error {
	if err := fileaccess.ValidateLoginName(login); err != nil {
		return err
	}
	jail := fileaccess.LoginJail(login)
	for round := 0; round < 5; round++ {
		pids, err := processesRootedAt(jail)
		if err != nil {
			return err
		}
		if len(pids) == 0 {
			return nil
		}
		for _, pid := range pids {
			_ = syscall.Kill(pid, syscall.SIGKILL)
		}
		time.Sleep(200 * time.Millisecond)
	}
	return fmt.Errorf("sessions of %s are still running", login)
}

func processesRootedAt(root string) ([]int, error) {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return nil, err
	}
	var pids []int
	for _, entry := range entries {
		pid, err := strconv.Atoi(entry.Name())
		if err != nil || pid <= 1 || pid == os.Getpid() {
			continue
		}
		target, err := os.Readlink("/proc/" + entry.Name() + "/root")
		if err != nil {
			continue
		}
		if target == root || strings.HasPrefix(target, root+"/") {
			pids = append(pids, pid)
		}
	}
	return pids, nil
}

// ftpLoginMountPresent reports whether the login's folder is mounted on its
// jail (the host's mount table).
func ftpLoginMountPresent(login string) bool {
	content, err := os.ReadFile("/proc/self/mountinfo")
	if err != nil {
		return false
	}
	want := fileaccess.LoginFilesDir(login)
	for _, line := range strings.Split(string(content), "\n") {
		fields := strings.Fields(line)
		if len(fields) > 4 && fields[4] == want {
			return true
		}
	}
	return false
}

// ftpLoginBindIsStale reports whether the folder bound onto the login's jail
// is no longer the folder at its path (F3): the kernel's mount table marks a
// bind of a removed folder "//deleted", and a folder moved away (or with
// nothing in its place) is another directory than the one at the path. No
// bind is not stale (the unit's state says that).
func ftpLoginBindIsStale(login, folder string) bool {
	return bindIsStaleAt(fileaccess.LoginFilesDir(login), folder)
}

// bindIsStaleAt is ftpLoginBindIsStale for the mount point want.
func bindIsStaleAt(want, folder string) bool {
	content, err := os.ReadFile("/proc/self/mountinfo")
	if err != nil {
		return false
	}
	root, bound := "", false
	for _, line := range strings.Split(string(content), "\n") {
		// The last line for the point is the mount on top.
		if fields := strings.Fields(line); len(fields) > 4 && fields[4] == want {
			root, bound = fields[3], true
		}
	}
	if !bound {
		return false
	}
	if strings.HasSuffix(root, "//deleted") {
		return true
	}
	same, err := sameFileAccessDir(want, folder)
	if err != nil {
		var st syscall.Stat_t
		// The bound folder is readable but nothing is at the folder's path.
		return syscall.Stat(want, &st) == nil
	}
	return !same
}
