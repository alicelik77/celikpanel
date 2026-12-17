//go:build linux

package sandboxbind

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/sitesandbox"
)

// TestTheRepairBindsTheAccountFileInsideTheProcesssNamespace (R7, as root): a
// process in a mount namespace of its own without a mount on /etc/passwd is
// given the account's file there, read-only, read back from its own table;
// the server's own /etc/passwd and the Agent's namespace are untouched; a
// source that is not root's, a link, a target other than the two files and
// an ended process are refused.
func TestTheRepairBindsTheAccountFileInsideTheProcesssNamespace(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("needs root (mount namespaces)")
	}
	dir := t.TempDir()
	old := accountFileSourceRoot
	t.Cleanup(func() { accountFileSourceRoot = old })
	accountFileSourceRoot = dir
	source := filepath.Join(dir, "shop", "passwd")
	if err := os.MkdirAll(filepath.Dir(source), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(source, []byte("root:x:0:0:root:/root:/bin/sh\nshop:x:5001:5001::/var/www:/bin/sh\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("sleep", "30")
	cmd.SysProcAttr = &syscall.SysProcAttr{Unshareflags: syscall.CLONE_NEWNS}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
	time.Sleep(100 * time.Millisecond)
	p, err := OpenProcess(cmd.Process.Pid)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	table, err := p.MountTable()
	if err != nil {
		t.Fatal(err)
	}
	if HasMountAt(table, "/etc/passwd") {
		t.Skip("this system already mounts something on /etc/passwd")
	}
	refused := []sitesandbox.StepBind{
		{Source: source, Target: "/etc/shadow"},
		{Source: "/etc/passwd", Target: "/etc/passwd"},
		{Source: dir + "/../passwd", Target: "/etc/passwd"},
	}
	link := filepath.Join(dir, "shop", "link")
	_ = os.Symlink(source, link)
	refused = append(refused, sitesandbox.StepBind{Source: link, Target: "/etc/passwd"})
	other := filepath.Join(dir, "shop", "other")
	_ = os.WriteFile(other, []byte("x"), 0o666)
	_ = os.Chmod(other, 0o666)
	refused = append(refused, sitesandbox.StepBind{Source: other, Target: "/etc/passwd"})
	for _, b := range refused {
		if err := p.Rebind([]sitesandbox.StepBind{b}); err == nil {
			t.Fatalf("%v was bound", b)
		}
	}
	ownNS, err := os.Readlink("/proc/self/ns/mnt")
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Rebind([]sitesandbox.StepBind{{Source: source, Target: "/etc/passwd"}}); err != nil {
		t.Fatal(err)
	}
	// Many more (stacked) binds: the process's main thread, which /proc/self
	// is, never enters the other namespace.
	for i := 0; i < 200; i++ {
		if err := p.Rebind([]sitesandbox.StepBind{{Source: source, Target: "/etc/passwd"}}); err != nil {
			t.Fatal(err)
		}
		if now, _ := os.Readlink("/proc/self/ns/mnt"); now != ownNS {
			t.Fatalf("after %d repairs the main thread is in %s, not %s", i+1, now, ownNS)
		}
	}
	table, err = p.MountTable()
	if err != nil {
		t.Fatal(err)
	}
	top := topMount(table, "/etc/passwd")
	if top == nil || !hasOption(top.Options, "ro") || !hasOption(top.Options, "nosuid") || !hasOption(top.Options, "noexec") {
		t.Fatalf("the process's table: %+v", top)
	}
	seen, err := os.ReadFile("/proc/" + strconv.Itoa(cmd.Process.Pid) + "/root/etc/passwd")
	if err != nil || !strings.Contains(string(seen), "shop:x:5001") {
		t.Fatalf("the process reads %q (%v)", seen, err)
	}
	own, _ := os.ReadFile("/proc/self/mountinfo")
	if strings.Contains(string(own), " /etc/passwd ") && !strings.Contains(string(own), "celikpanel-passwd") {
		t.Fatal("the bind reached the test's own namespace")
	}
	host, _ := os.ReadFile("/etc/passwd")
	if strings.Contains(string(host), "shop:x:5001") {
		t.Fatal("the server's own /etc/passwd shows the copy")
	}
	// A hidden file is covered by a node of mode 0, and only by one.
	oldNode := HiddenFileNode
	t.Cleanup(func() { HiddenFileNode = oldNode })
	HiddenFileNode = source // mode 0644: refused
	if err := p.Rebind([]sitesandbox.StepBind{{Source: HiddenFileNode, Target: "/etc/hostname"}}); err == nil {
		t.Fatal("a node that is not of mode 0 was bound")
	}
	node := filepath.Join(dir, "node")
	if err := os.WriteFile(node, nil, 0); err != nil {
		t.Fatal(err)
	}
	_ = os.Chmod(node, 0)
	HiddenFileNode = node
	if _, err := os.Stat("/etc/hostname"); err == nil {
		if err := p.Rebind([]sitesandbox.StepBind{{Source: node, Target: "/etc/hostname"}}); err != nil {
			t.Fatal(err)
		}
		fi, err := os.Stat("/proc/" + strconv.Itoa(cmd.Process.Pid) + "/root/etc/hostname")
		if err != nil || fi.Mode().Perm() != 0 {
			t.Fatalf("the hidden file in the process: %v %v", fi, err)
		}
		if host, _ := os.Stat("/etc/hostname"); host.Mode().Perm() == 0 {
			t.Fatal("the server's own file was hidden")
		}
	}
	_ = cmd.Process.Kill()
	_ = cmd.Wait()
	if err := p.Rebind([]sitesandbox.StepBind{{Source: source, Target: "/etc/passwd"}}); !errors.Is(err, ErrProcessEnded) {
		t.Fatalf("an ended process: %v, want ErrProcessEnded", err)
	}
	if _, err := p.MountTable(); !errors.Is(err, ErrProcessEnded) {
		t.Fatalf("an ended process's table: %v", err)
	}
}

// TestTheRepairNeverEntersANamespaceTheSiteOwns (R7, as root): a process in a
// mount namespace of a user namespace of its own (what a scheduled task's
// code may make on a kernel that allows it) is never entered: its mounts are
// its own to make, a file system among them that never answers.
func TestTheRepairNeverEntersANamespaceTheSiteOwns(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("needs root (user and mount namespaces)")
	}
	dir := t.TempDir()
	old := accountFileSourceRoot
	t.Cleanup(func() { accountFileSourceRoot = old })
	accountFileSourceRoot = dir
	source := filepath.Join(dir, "shop", "passwd")
	if err := os.MkdirAll(filepath.Dir(source), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(source, []byte("root:x:0:0:root:/root:/bin/sh\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("sleep", "30")
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Cloneflags:  syscall.CLONE_NEWUSER | syscall.CLONE_NEWNS,
		UidMappings: []syscall.SysProcIDMap{{ContainerID: 0, HostID: 65534, Size: 1}},
		GidMappings: []syscall.SysProcIDMap{{ContainerID: 0, HostID: 65534, Size: 1}},
	}
	if err := cmd.Start(); err != nil {
		t.Skipf("this kernel refuses a user namespace here: %v", err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
	time.Sleep(100 * time.Millisecond)
	p, err := OpenProcess(cmd.Process.Pid)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	before, _ := os.Readlink("/proc/" + strconv.Itoa(cmd.Process.Pid) + "/ns/mnt")
	if err := p.Rebind([]sitesandbox.StepBind{{Source: source, Target: "/etc/passwd"}}); !errors.Is(err, ErrForeignUserNamespace) {
		t.Fatalf("the repair in a namespace of the site's own: %v, want ErrForeignUserNamespace", err)
	}
	table, err := p.MountTable()
	if err != nil {
		t.Fatal(err)
	}
	if HasMountAt(table, "/etc/passwd") {
		t.Fatal("something was bound in the site's own namespace")
	}
	if after, _ := os.Readlink("/proc/" + strconv.Itoa(cmd.Process.Pid) + "/ns/mnt"); after != before {
		t.Fatal("the process's namespace changed")
	}
}
