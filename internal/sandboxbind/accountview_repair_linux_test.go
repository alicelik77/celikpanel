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

	"golang.org/x/sys/unix"

	"github.com/alicelik/celikpanel/internal/sitesandbox"
)

// The repair's root tests never mount anything in the namespace of the
// machine that runs them (R7 fix round, S3): each runs again, alone, in a
// mount namespace of its own (private: Go's unshare marks every mount of it
// so), whose /etc is a tmpfs that stands for the server's /etc, shared as the
// server's root is on Debian 13 and Ubuntu 26.04. A unit stands in as systemd
// makes one: a namespace of its own whose mounts are slaves of the server's,
// then shared again.

// standInEnv names, in the run inside the stand-in, the mount namespace of
// the run that started it (the stand-in must not be in it).
const standInEnv = "CELIKPANEL_R7_STAND_IN"

// inServerStandIn runs the calling test again inside the stand-in and
// reports true there; in the first run it reports false once the run inside
// passed (it fails or skips with it).
func inServerStandIn(t *testing.T) bool {
	t.Helper()
	if os.Geteuid() != 0 {
		t.Skip("needs root (mount namespaces)")
	}
	own, err := os.Readlink("/proc/self/ns/mnt")
	if err != nil {
		t.Fatal(err)
	}
	if outer := os.Getenv(standInEnv); outer != "" {
		if outer == own {
			t.Fatal("the stand-in is not in a mount namespace of its own; nothing is tried")
		}
		if init, err := os.Readlink("/proc/1/ns/mnt"); err != nil || init == own {
			t.Fatalf("the stand-in is PID 1's namespace (%v); nothing is tried", err)
		}
		if err := unix.Mount("r7standin", "/etc", "tmpfs", unix.MS_NOSUID|unix.MS_NODEV, "mode=0755"); err != nil {
			t.Fatalf("the stand-in's /etc: %v", err)
		}
		if err := unix.Mount("none", "/etc", "", unix.MS_SHARED, ""); err != nil {
			t.Fatalf("the stand-in's /etc shared: %v", err)
		}
		for name, text := range map[string]string{
			"passwd":   "root:x:0:0:root:/root:/bin/sh\nshop:x:5001:5001::/var/www/shop:/bin/sh\nother:x:5002:5002::/var/www/other:/bin/sh\n",
			"group":    "root:x:0:\nshop:x:5001:\nother:x:5002:\n",
			"hostname": "standin\n",
		} {
			if err := os.WriteFile("/etc/"+name, []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		return true
	}
	cmd := exec.Command(os.Args[0], "-test.run=^"+t.Name()+"$", "-test.count=1", "-test.v")
	cmd.Env = append(os.Environ(), standInEnv+"="+own)
	cmd.SysProcAttr = &syscall.SysProcAttr{Unshareflags: syscall.CLONE_NEWNS, Pdeathsig: syscall.SIGKILL}
	out, err := cmd.CombinedOutput()
	t.Logf("in the stand-in:\n%s", out)
	switch {
	case err != nil:
		t.Fatalf("the run in the stand-in failed: %v", err)
	case strings.Contains(string(out), "--- SKIP: "+t.Name()):
		t.Skip("skipped in the stand-in")
	case !strings.Contains(string(out), "--- PASS: "+t.Name()):
		t.Fatal("the run in the stand-in did not pass")
	}
	return false
}

// writeStandInView writes the shop account's view files where the product
// keeps them (below the stand-in's /etc).
func writeStandInView(t *testing.T) (passwd, group string) {
	t.Helper()
	dir := filepath.Join(accountFileSourceRoot, "shop")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	passwd, group = filepath.Join(dir, "passwd"), filepath.Join(dir, "group")
	if err := os.WriteFile(passwd, []byte("root:x:0:0:root:/root:/bin/sh\nshop:x:5001:5001::/var/www/shop:/bin/sh\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(group, []byte("root:x:0:\nshop:x:5001:\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return passwd, group
}

// startUnitStandIn starts a process in a mount namespace made as systemd
// makes a unit's (util-linux's unshare and mount).
func startUnitStandIn(t *testing.T) *exec.Cmd {
	t.Helper()
	unshare, err := exec.LookPath("unshare")
	if err != nil {
		t.Skip("util-linux unshare is not installed")
	}
	if _, err := exec.LookPath("mount"); err != nil {
		t.Skip("util-linux mount is not installed")
	}
	cmd := exec.Command(unshare, "--mount", "--propagation", "slave", "--", "/bin/sh", "-c", "mount --make-rshared / && exec sleep 60")
	return startAndWait(t, cmd)
}

// startServerProcess starts a process in the stand-in's own namespace (what
// a unit's + helper is: the server's namespace).
func startServerProcess(t *testing.T) *exec.Cmd {
	t.Helper()
	return startAndWait(t, exec.Command("sleep", "60"))
}

// startAndWait starts cmd and waits until it runs sleep.
func startAndWait(t *testing.T, cmd *exec.Cmd) *exec.Cmd {
	t.Helper()
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		comm, _ := os.ReadFile("/proc/" + strconv.Itoa(cmd.Process.Pid) + "/comm")
		if strings.TrimSpace(string(comm)) == "sleep" {
			return cmd
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("the stand-in process did not start")
	return nil
}

// ownTable is the stand-in's (the server's) own mount table.
func ownTable(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile("/proc/self/mountinfo")
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// TestTheRepairBindsTheAccountFileInsideTheProcesssNamespace (R7, as root,
// in the stand-in): a unit's process without a mount on /etc/passwd is given
// the account's file there, read-only, read back from its own table; the
// server's own table and /etc/passwd are untouched, after one repair and
// after 200 stacked ones; a source that is not root's, a link, a path that
// is not clean, a target other than the two files and an ended process are
// refused.
func TestTheRepairBindsTheAccountFileInsideTheProcesssNamespace(t *testing.T) {
	if !inServerStandIn(t) {
		return
	}
	source, _ := writeStandInView(t)
	unit := startUnitStandIn(t)
	p, err := OpenProcess(unit.Process.Pid)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	table, err := p.MountTable()
	if err != nil {
		t.Fatal(err)
	}
	if HasMountAt(table, "/etc/passwd") {
		t.Fatal("the unit stand-in already has a mount on /etc/passwd")
	}
	refused := []sitesandbox.StepBind{
		{Source: source, Target: "/etc/shadow"},
		{Source: "/etc/passwd", Target: "/etc/passwd"},
		{Source: accountFileSourceRoot + "/../passwd", Target: "/etc/passwd"},
		{Source: accountFileSourceRoot + "/shop/..", Target: "/etc/passwd"},
	}
	link := filepath.Join(accountFileSourceRoot, "shop", "link")
	_ = os.Symlink(source, link)
	refused = append(refused, sitesandbox.StepBind{Source: link, Target: "/etc/passwd"})
	other := filepath.Join(accountFileSourceRoot, "shop", "other")
	_ = os.WriteFile(other, []byte("x"), 0o666)
	_ = os.Chmod(other, 0o666)
	refused = append(refused, sitesandbox.StepBind{Source: other, Target: "/etc/passwd"})
	server := ownTable(t)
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
	// is, never enters the other namespace, and the server's table never
	// grows (a clone in the server's peer group would put a mount on the
	// server's view file at the second one, then double them).
	for i := 0; i < 200; i++ {
		if err := p.Rebind([]sitesandbox.StepBind{{Source: source, Target: "/etc/passwd"}}); err != nil {
			t.Fatal(err)
		}
		if now, _ := os.Readlink("/proc/self/ns/mnt"); now != ownNS {
			t.Fatalf("after %d repairs the main thread is in %s, not %s", i+1, now, ownNS)
		}
		if now := ownTable(t); now != server {
			t.Fatalf("after %d repairs the server's own table changed:\n%s\nwas:\n%s", i+1, now, server)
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
	seen, err := os.ReadFile("/proc/" + strconv.Itoa(unit.Process.Pid) + "/root/etc/passwd")
	if err != nil || !strings.Contains(string(seen), "shop:x:5001") || strings.Contains(string(seen), "other:") {
		t.Fatalf("the process reads %q (%v)", seen, err)
	}
	host, _ := os.ReadFile("/etc/passwd")
	if !strings.Contains(string(host), "other:x:5002") {
		t.Fatal("the server's own /etc/passwd shows the copy")
	}
	// A hidden file is covered by a node of mode 0, and only by one.
	oldNode := HiddenFileNode
	t.Cleanup(func() { HiddenFileNode = oldNode })
	HiddenFileNode = source // mode 0644: refused
	if err := p.Rebind([]sitesandbox.StepBind{{Source: HiddenFileNode, Target: "/etc/hostname"}}); err == nil {
		t.Fatal("a node that is not of mode 0 was bound")
	}
	node := filepath.Join(t.TempDir(), "node")
	if err := os.WriteFile(node, nil, 0); err != nil {
		t.Fatal(err)
	}
	_ = os.Chmod(node, 0)
	HiddenFileNode = node
	if err := p.Rebind([]sitesandbox.StepBind{{Source: node, Target: "/etc/hostname"}}); err != nil {
		t.Fatal(err)
	}
	fi, err := os.Stat("/proc/" + strconv.Itoa(unit.Process.Pid) + "/root/etc/hostname")
	if err != nil || fi.Mode().Perm() != 0 {
		t.Fatalf("the hidden file in the process: %v %v", fi, err)
	}
	if host, _ := os.Stat("/etc/hostname"); host.Mode().Perm() == 0 {
		t.Fatal("the server's own file was hidden")
	}
	if now := ownTable(t); now != server {
		t.Fatalf("the server's own table changed:\n%s", now)
	}
	_ = unit.Process.Kill()
	_ = unit.Wait()
	if err := p.Rebind([]sitesandbox.StepBind{{Source: source, Target: "/etc/passwd"}}); !errors.Is(err, ErrProcessEnded) {
		t.Fatalf("an ended process: %v, want ErrProcessEnded", err)
	}
	if _, err := p.MountTable(); !errors.Is(err, ErrProcessEnded) {
		t.Fatalf("an ended process's table: %v", err)
	}
}

// TestTheRepairNeverEntersTheServersOwnNamespace (R7 fix round, B1, as root,
// in the stand-in): a process in the server's own mount namespace (what a
// unit's ExecStartPre=+ or ExecStopPost=+ helper is, or systemd's process
// before it built the unit's namespace) is refused with ErrHostNamespace,
// and nothing is mounted: the table of the namespace that stands for the
// server and its /etc/passwd are as they were. The wall holds at the lowest
// level too (the thread that enters), compares with PID 1's namespace as
// well as the Agent's, and refuses when a comparison cannot be made.
func TestTheRepairNeverEntersTheServersOwnNamespace(t *testing.T) {
	if !inServerStandIn(t) {
		return
	}
	passwd, group := writeStandInView(t)
	helper := startServerProcess(t)
	p, err := OpenProcess(helper.Process.Pid)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	before := ownTable(t)
	beforeFile, _ := os.ReadFile("/etc/passwd")
	err = p.Rebind([]sitesandbox.StepBind{{Source: passwd, Target: "/etc/passwd"}, {Source: group, Target: "/etc/group"}})
	if !errors.Is(err, ErrHostNamespace) {
		t.Fatalf("a repair in the server's own namespace: %v, want ErrHostNamespace", err)
	}
	if err := p.OutsideServerNamespace(); !errors.Is(err, ErrHostNamespace) {
		t.Fatalf("the server's namespace is called outside it: %v", err)
	}
	// The lowest level: the thread that enters refuses by itself.
	src, err := openAccountFileSource(sitesandbox.StepBind{Source: passwd, Target: "/etc/passwd"})
	if err != nil {
		t.Fatal(err)
	}
	defer unix.Close(src.tree)
	ns, err := p.openMountNamespace()
	if err != nil {
		t.Fatal(err)
	}
	defer unix.Close(ns)
	if err := onThreadOfItsOwn(func() error { return moveAccountFiles(ns, []accountFileSource{src}) }); !errors.Is(err, ErrHostNamespace) {
		t.Fatalf("the move in the server's own namespace: %v, want ErrHostNamespace", err)
	}
	if after := ownTable(t); after != before {
		t.Fatalf("the server's own table changed:\n%s\nwas:\n%s", after, before)
	}
	if after, _ := os.ReadFile("/etc/passwd"); string(after) != string(beforeFile) || !strings.Contains(string(after), "other:x:5002") {
		t.Fatalf("the server's own /etc/passwd now reads %q", after)
	}
	// A unit's process is outside it; PID 1's namespace (here: the unit's,
	// standing for it) is compared as well; a comparison that cannot be made
	// refuses.
	unit := startUnitStandIn(t)
	u, err := OpenProcess(unit.Process.Pid)
	if err != nil {
		t.Fatal(err)
	}
	defer u.Close()
	if err := u.OutsideServerNamespace(); err != nil {
		t.Fatalf("a unit's own namespace: %v", err)
	}
	uns, err := u.openMountNamespace()
	if err != nil {
		t.Fatal(err)
	}
	defer unix.Close(uns)
	if err := refuseNamespaces(uns, "/proc/self/ns/mnt", "/proc/"+strconv.Itoa(unit.Process.Pid)+"/ns/mnt"); !errors.Is(err, ErrHostNamespace) {
		t.Fatalf("the second comparison: %v", err)
	}
	if err := refuseNamespaces(uns, "/proc/self/ns/mnt", filepath.Join(t.TempDir(), "gone")); !errors.Is(err, ErrHostNamespace) {
		t.Fatalf("a comparison that cannot be made: %v", err)
	}
	if err := refuseNamespaces(uns, "/proc/self/ns/mnt"); err != nil {
		t.Fatalf("a namespace other than the given ones: %v", err)
	}
}

// TestARepairedFileJoinsNoPeerGroupOfTheServer (R7 fix round, S3, as root,
// in the stand-in): the repair's mount is private. In a unit made as systemd
// makes one, the repaired /etc/passwd belongs to no peer group, and a second
// repair on top of it leaves the server's table as it was (a clone in the
// server's group would put a mount on the server's own view file).
func TestARepairedFileJoinsNoPeerGroupOfTheServer(t *testing.T) {
	if !inServerStandIn(t) {
		return
	}
	passwd, _ := writeStandInView(t)
	unit := startUnitStandIn(t)
	p, err := OpenProcess(unit.Process.Pid)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	before := ownTable(t)
	// The server's own peer group: its /etc's.
	var serverGroup string
	if etc := topMount(ParseMountLines(before), "/etc"); etc != nil {
		for _, o := range etc.Optional {
			if strings.HasPrefix(o, "shared:") {
				serverGroup = strings.TrimPrefix(o, "shared:")
			}
		}
	}
	if serverGroup == "" {
		t.Fatal("the stand-in's /etc is not shared")
	}
	for i := 0; i < 2; i++ {
		if err := p.Rebind([]sitesandbox.StepBind{{Source: passwd, Target: "/etc/passwd"}}); err != nil {
			t.Fatal(err)
		}
		table, err := p.MountTable()
		if err != nil {
			t.Fatal(err)
		}
		top := topMount(table, "/etc/passwd")
		if top == nil {
			t.Fatal("nothing bound")
		}
		// Attached below the unit's shared /etc, the mount is made shared in
		// a group of the unit's own; it must never be the server's group,
		// nor its slave.
		for _, o := range top.Optional {
			if o == "shared:"+serverGroup || o == "master:"+serverGroup {
				t.Fatalf("the repaired file is in the server's peer group %s (%v)", serverGroup, top.Optional)
			}
		}
		t.Logf("repair %d: the unit's /etc/passwd is %v, the server's /etc shared:%s", i+1, top.Optional, serverGroup)
		if after := ownTable(t); after != before {
			t.Fatalf("after repair %d the server's own table holds a new mount:\n%s\nwas:\n%s", i+1, after, before)
		}
	}
}

// TestTheRepairNeverEntersANamespaceTheSiteOwns (R7, as root, in the
// stand-in): a process in a mount namespace of a user namespace of its own
// (what a scheduled task's code may make on a kernel that allows it) is
// never entered: its mounts are its own to make, a file system among them
// that never answers.
func TestTheRepairNeverEntersANamespaceTheSiteOwns(t *testing.T) {
	if !inServerStandIn(t) {
		return
	}
	source, _ := writeStandInView(t)
	cmd := exec.Command("sleep", "60")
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
