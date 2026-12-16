//go:build linux

package main

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/alicelik/celikpanel/internal/fileaccess"
)

// The file access sshd drop-in is root:root (16 Dec 2026): the Agent runs as
// User=root Group=celikpanel, and the pinned reader of SSH's settings refuses
// a file whose group is not root, so the Security page could not say whether
// passwords can sign in once a site's file access was opened.

const fileAccessOwnerTestGID = 4242

func fileAccessOwnerOf(t *testing.T, path string) (uint32, uint32) {
	t.Helper()
	info, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	stat := info.Sys().(*syscall.Stat_t)
	return stat.Uid, stat.Gid
}

// fileAccessOwnerTestDir is a folder whose every parent is root:root and not
// writable by others, as the pinned reader demands of /etc/ssh.
func fileAccessOwnerTestDir(t *testing.T) string {
	t.Helper()
	if os.Geteuid() != 0 {
		t.Skip("needs root: the published owner and the group change are the point")
	}
	dir, err := os.MkdirTemp("/root", "cp-ssh-owner-")
	if err != nil {
		t.Skipf("no root-owned folder for the reader: %v", err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	if err := os.Chmod(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestTheSSHDropInIsWrittenRootRootAndTheReaderAcceptsIt(t *testing.T) {
	dir := fileAccessOwnerTestDir(t)
	saved := fileAccessSSHDir
	fileAccessSSHDir = dir
	t.Cleanup(func() { fileAccessSSHDir = saved })
	dropIn := filepath.Join(dir, "sshd_config.d", "60-celikpanel-file-access.conf")
	content := []byte(fileaccess.Seal("sshd drop-in", "Match User site_example\n    ChrootDirectory /srv\n"))

	// A new file, written by a process whose group is not root (the unit's
	// Group=celikpanel), in /etc/ssh's root:root folder.
	if err := os.MkdirAll(filepath.Dir(dropIn), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := syscall.Setegid(fileAccessOwnerTestGID); err != nil {
		t.Fatal(err)
	}
	err := writeFileAccessFileOnDisk(dropIn, content, 0o644)
	if restoreErr := syscall.Setegid(0); restoreErr != nil {
		t.Fatal(restoreErr)
	}
	if err != nil {
		t.Fatal(err)
	}
	if uid, gid := fileAccessOwnerOf(t, dropIn); uid != 0 || gid != 0 {
		t.Fatalf("new drop-in owned by %d:%d, want 0:0", uid, gid)
	}
	raw, err := readPinnedSecurityAuditSSHDFile(dropIn)
	if err != nil || string(raw) != string(content) {
		t.Fatalf("the Security page's reader: %q, %v", raw, err)
	}

	// An earlier file of group celikpanel is put right by the next write.
	if err := os.Chown(dropIn, 0, fileAccessOwnerTestGID); err != nil {
		t.Fatal(err)
	}
	if _, err := readPinnedSecurityAuditSSHDFile(dropIn); err == nil {
		t.Fatal("the reader accepted a drop-in whose group is not root")
	}
	if err := writeFileAccessFileOnDisk(dropIn, append(content, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
	if uid, gid := fileAccessOwnerOf(t, dropIn); uid != 0 || gid != 0 {
		t.Fatalf("rewritten drop-in owned by %d:%d, want 0:0", uid, gid)
	}

	// Outside /etc/ssh nothing changes: the file keeps the writer's group.
	other := filepath.Join(dir+"-other", "vsftpd.conf")
	t.Cleanup(func() { _ = os.RemoveAll(filepath.Dir(other)) })
	if err := os.MkdirAll(filepath.Dir(other), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(other, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chown(other, 0, fileAccessOwnerTestGID); err != nil {
		t.Fatal(err)
	}
	if err := writeFileAccessFileOnDisk(other, []byte("y"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, gid := fileAccessOwnerOf(t, other); gid != fileAccessOwnerTestGID {
		t.Fatalf("a file outside the SSH folder changed group to %d", gid)
	}
}

func TestAnEarlierDropInOfGroupCelikpanelIsPutRightAtTheStart(t *testing.T) {
	dir := fileAccessOwnerTestDir(t)
	path := filepath.Join(dir, "60-celikpanel-file-access.conf")
	saved := fileAccessDropInOwnerPath
	fileAccessDropInOwnerPath = path
	t.Cleanup(func() { fileAccessDropInOwnerPath = saved })

	if line := reconcileFileAccessDropInOwnerAtStartup(); line != "" {
		t.Fatalf("no file: %q", line)
	}

	ours := fileaccess.Seal("sshd drop-in", "Match User site_example\n    ChrootDirectory /srv\n")
	if err := os.WriteFile(path, []byte(ours), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chown(path, 0, fileAccessOwnerTestGID); err != nil {
		t.Fatal(err)
	}
	before, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	line := reconcileFileAccessDropInOwnerAtStartup()
	if !strings.Contains(line, "group set to root") {
		t.Fatalf("CelikPanel's file: %q", line)
	}
	if uid, gid := fileAccessOwnerOf(t, path); uid != 0 || gid != 0 {
		t.Fatalf("owned by %d:%d after the start, want 0:0", uid, gid)
	}
	after, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(path)
	if string(raw) != ours || !after.ModTime().Equal(before.ModTime()) || after.Mode() != before.Mode() {
		t.Fatal("the start changed more than the group")
	}
	if _, err := readPinnedSecurityAuditSSHDFile(path); err != nil {
		t.Fatalf("the reader refuses the corrected file: %v", err)
	}
	if line := reconcileFileAccessDropInOwnerAtStartup(); line != "" {
		t.Fatalf("second start: %q", line)
	}

	// The owner's text: kept as it is, and named.
	owners := ours + "PasswordAuthentication yes\n"
	if err := os.WriteFile(path, []byte(owners), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chown(path, 0, fileAccessOwnerTestGID); err != nil {
		t.Fatal(err)
	}
	line = reconcileFileAccessDropInOwnerAtStartup()
	if !strings.Contains(line, "changed by hand") {
		t.Fatalf("owner's file: %q", line)
	}
	if _, gid := fileAccessOwnerOf(t, path); gid != fileAccessOwnerTestGID {
		t.Fatalf("the owner's file was changed to group %d", gid)
	}
	if raw, _ := os.ReadFile(path); string(raw) != owners {
		t.Fatal("the owner's file content changed")
	}
}
