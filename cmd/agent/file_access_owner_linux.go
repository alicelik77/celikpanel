//go:build linux

package main

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/alicelik/celikpanel/internal/fileaccess"
	"golang.org/x/sys/unix"
)

// The sshd drop-in of file access was published root:celikpanel before 16 Dec
// 2026 (file_access.go, fileAccessSSHDir). A server that has it so is put
// right at the Agent's start: only the group changes (fchown on the file
// already open), the content is not touched and sshd is neither reloaded nor
// restarted, because nothing sshd reads changed. A file whose content is not
// what CelikPanel wrote is the owner's (D-022): it is kept as it is and named
// in the journal.
//
// Dosya erişiminin sshd eki eskiden root:celikpanel yazılıyordu. Agent
// başlarken yalnız grubu root yapılır; içerik değişmez, sshd yeniden
// yüklenmez. İçeriği CelikPanel'in yazdığı olmayan dosya sahibindir ve korunur.

// fileAccessDropInOwnerPath is the file put right at the start; tests point
// it elsewhere.
var fileAccessDropInOwnerPath = fileaccess.SSHDropInPath

const fileAccessDropInOwnerReadMax = 1 << 20

// reconcileFileAccessDropInOwnerAtStartup answers what it did for the
// journal ("" when there was nothing to do). It never fails the start.
func reconcileFileAccessDropInOwnerAtStartup() string {
	fileAccessMu.Lock()
	defer fileAccessMu.Unlock()
	return reconcileRootGroupOfManagedFile(fileAccessDropInOwnerPath)
}

func reconcileRootGroupOfManagedFile(path string) string {
	relative, err := secureConfigRelativePath(path)
	if err != nil {
		return err.Error()
	}
	rootFD, err := openSecureConfigRoot()
	if err != nil {
		return err.Error()
	}
	defer unix.Close(rootFD)
	fd, err := unix.Openat2(rootFD, relative, &unix.OpenHow{
		Flags:   uint64(unix.O_RDONLY | unix.O_CLOEXEC | unix.O_NOFOLLOW | unix.O_NONBLOCK),
		Resolve: secureConfigResolve,
	})
	if errors.Is(err, unix.ENOENT) {
		return ""
	}
	if err != nil {
		return secureConfigOpenError("check the owner of", path, err).Error()
	}
	file := os.NewFile(uintptr(fd), path)
	if file == nil {
		unix.Close(fd)
		return fmt.Sprintf("%s: invalid file descriptor", path)
	}
	defer file.Close()
	var before unix.Stat_t
	if err := unix.Fstat(fd, &before); err != nil {
		return fmt.Sprintf("%s: %v", path, err)
	}
	if before.Mode&unix.S_IFMT != unix.S_IFREG || before.Uid != 0 || before.Gid == 0 || before.Nlink != 1 {
		// Already root:root, or not a plain root-owned file CelikPanel
		// published: nothing of it is changed here.
		if before.Gid != 0 || before.Uid != 0 {
			return fmt.Sprintf("%s is owned by %d:%d and was kept as it is", path, before.Uid, before.Gid)
		}
		return ""
	}
	content, err := io.ReadAll(io.LimitReader(file, fileAccessDropInOwnerReadMax+1))
	if err != nil || len(content) > fileAccessDropInOwnerReadMax {
		return fmt.Sprintf("%s could not be read, so its group was kept", path)
	}
	if state, _ := fileaccess.Classify(content, true); state != fileaccess.FileManaged {
		return fmt.Sprintf("%s was changed by hand and is the server owner's, so it was kept as it is (group %d); sshd's settings in it cannot be read safely until the owner makes it root:root", path, before.Gid)
	}
	var again unix.Stat_t
	if err := unix.Fstat(fd, &again); err != nil || again.Ino != before.Ino || again.Size != before.Size ||
		again.Mtim != before.Mtim || again.Ctim != before.Ctim {
		return fmt.Sprintf("%s changed while it was checked, so its group was kept", path)
	}
	if err := unix.Fchown(fd, 0, 0); err != nil {
		return fmt.Sprintf("%s: setting its group to root failed: %v", path, err)
	}
	return fmt.Sprintf("%s: group set to root (was %d); its content was not changed and sshd was not reloaded", path, before.Gid)
}
