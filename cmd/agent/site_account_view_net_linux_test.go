//go:build linux

package main

import (
	"context"
	"os"
	"os/exec"
	"reflect"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"golang.org/x/sys/unix"

	"github.com/alicelik/celikpanel/internal/sandboxbind"
	"github.com/alicelik/celikpanel/internal/sitesandbox"
)

// accountViewStandInEnv names, in the run inside the stand-in, the mount
// namespace of the run that started it.
const accountViewStandInEnv = "CELIKPANEL_R7G_STAND_IN"

// inAccountViewStandIn runs the calling test again in a mount namespace of
// its own (private) whose /etc is a tmpfs, shared, that stands for the
// server's; it reports true there. Nothing is ever mounted in the namespace
// of the machine that runs the tests.
func inAccountViewStandIn(t *testing.T) bool {
	t.Helper()
	if os.Geteuid() != 0 {
		t.Skip("needs root (mount namespaces)")
	}
	own, err := os.Readlink("/proc/self/ns/mnt")
	if err != nil {
		t.Fatal(err)
	}
	if outer := os.Getenv(accountViewStandInEnv); outer != "" {
		if init, err := os.Readlink("/proc/1/ns/mnt"); outer == own || err != nil || init == own {
			t.Fatal("the stand-in is not in a mount namespace of its own; nothing is tried")
		}
		if err := unix.Mount("r7gstandin", "/etc", "tmpfs", unix.MS_NOSUID|unix.MS_NODEV, "mode=0755"); err != nil {
			t.Fatalf("the stand-in's /etc: %v", err)
		}
		if err := unix.Mount("none", "/etc", "", unix.MS_SHARED, ""); err != nil {
			t.Fatalf("the stand-in's /etc shared: %v", err)
		}
		files := map[string]string{
			"/etc/passwd": "root:x:0:0:root:/root:/bin/sh\nshop:x:5001:5001::/var/www/shop:/bin/sh\nother:x:5002:5002::/var/www/other:/bin/sh\n",
			"/etc/group":  "root:x:0:\nshop:x:5001:\nother:x:5002:\n",
		}
		for path, text := range files {
			if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		return true
	}
	cmd := exec.Command(os.Args[0], "-test.run=^"+t.Name()+"$", "-test.count=1", "-test.v")
	cmd.Env = append(os.Environ(), accountViewStandInEnv+"="+own)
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

// TestTheNetPutsTheServersFilesRightAfterAForcedPropagation (R7 second fix
// round, B2.3, as root, in the stand-in): the pass's "repair" of a unit is a
// mount made in a namespace of the server's peers, which reaches the server's
// own /etc/passwd by propagation (what the walls below the pass refuse; forced
// here without them). The pass's net, with the host's own seams (the Agent's
// and PID 1's tables, umount2 in the Agent's namespace), finds it, takes it
// off: the server's table is as the pass found it and a later rename over its
// /etc/passwd works; the owner's own mount on /etc/group is never touched;
// the repair is off and the step's finding is set (put right); the next unit
// and the next pass enter nothing.
func TestTheNetPutsTheServersFilesRightAfterAForcedPropagation(t *testing.T) {
	if !inAccountViewStandIn(t) {
		return
	}
	for _, tool := range []string{"unshare", "nsenter", "mount"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("util-linux %s is not installed", tool)
		}
	}
	forgetKnownAccountViewUnits(t)
	noRepairPause(t)
	resetAccountViewRepairState(t)
	view := writeStandInAccountView(t)
	if err := os.WriteFile("/etc/owner-group", []byte("root:x:0:\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := unix.Mount("/etc/owner-group", "/etc/group", "", unix.MS_BIND, ""); err != nil {
		t.Fatal(err)
	}
	peer := startServerPeer(t)
	table := func() string { return standInTable(t) }
	before := table()
	unit := &racingProcess{fakeAccountViewProcess: &fakeAccountViewProcess{cgroup: "/a", table: viewRootLine}}
	unit.rebind = func([]sitesandbox.StepBind) error {
		unit.table = viewRootLine + viewPasswdLine + viewGroupLine
		out, err := exec.Command("nsenter", "-t", strconv.Itoa(peer.Process.Pid), "-m", "mount", "--bind", view, "/etc/passwd").CombinedOutput()
		if err != nil {
			t.Errorf("the forced propagation: %v %s", err, out)
		}
		if !strings.Contains(table(), " /etc/passwd ") {
			t.Errorf("the forced mount did not reach the stand-in's table")
		}
		return nil
	}
	next := &fakeAccountViewProcess{cgroup: "/b", table: viewRootLine}
	opened := 0
	ops := accountViewRepairOps{
		units: func(context.Context) ([]accountViewTarget, error) {
			return []accountViewTarget{
				{Name: "celikapp-1.service", PID: 10, ControlGroup: "/a", Binds: viewBinds("shop")},
				{Name: "celikapp-2.service", PID: 11, ControlGroup: "/b", Binds: viewBinds("other")},
			}, nil
		},
		open: func(pid int) (accountViewProcess, error) {
			opened++
			if pid == 10 {
				return unit, nil
			}
			return next, nil
		},
		server:  sandboxbind.ServerMounts,
		takeOff: sandboxbind.TakeOffServerMount,
	}
	repairAccountViewsWith(ops, "test")
	if after := table(); after != before {
		t.Fatalf("the server's table is not as the pass found it:\n%s\nwas:\n%s", after, before)
	}
	if !strings.Contains(table(), " /etc/group ") {
		t.Fatal("the owner's own mount on /etc/group was touched")
	}
	raw, _ := os.ReadFile("/etc/passwd")
	if err := os.WriteFile("/etc/passwd.r7g", raw, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename("/etc/passwd.r7g", "/etc/passwd"); err != nil {
		t.Fatalf("a rename over the server's /etc/passwd after the net: %v", err)
	}
	if now, _ := os.ReadFile("/etc/passwd"); !strings.Contains(string(now), "other:x:5002") {
		t.Fatalf("the server reads %q", now)
	}
	report := accountViewOffReport()
	if !accountViewRepairIsOff() || report == nil || !report.PutRight || !reflect.DeepEqual(report.Files, []string{"/etc/passwd"}) {
		t.Fatalf("repair off %v, finding %+v; want off, /etc/passwd put right", accountViewRepairIsOff(), report)
	}
	if len(next.rebound) != 0 {
		t.Fatal("the pass went on to the next unit")
	}
	opened = 0
	repairAccountViewsWith(ops, "test")
	if opened != 0 {
		t.Fatalf("a later pass opened %d processes", opened)
	}
	if peerTable, _ := os.ReadFile("/proc/" + strconv.Itoa(peer.Process.Pid) + "/mountinfo"); strings.Contains(string(peerTable), " /etc/passwd ") {
		t.Log("the peer namespace still has its mount on /etc/passwd")
	} else {
		t.Log("the take-off in the server's namespace took the peer's mount off too (umount propagation)")
	}
}

// writeStandInAccountView writes the shop account's view where the product
// keeps it (below the stand-in's /etc) and returns its path.
func writeStandInAccountView(t *testing.T) string {
	t.Helper()
	if err := os.MkdirAll(sitesandbox.AccountViewDir("shop"), 0o700); err != nil {
		t.Fatal(err)
	}
	view := sitesandbox.AccountViewPasswd("shop")
	if err := os.WriteFile(view, []byte("root:x:0:0:root:/root:/bin/sh\nshop:x:5001:5001::/var/www/shop:/bin/sh\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return view
}

// startServerPeer starts a process in a mount namespace whose mounts are
// still the stand-in server's peers (what the walls refuse; here a mount
// made in it reaches the server by propagation).
func startServerPeer(t *testing.T) *exec.Cmd {
	t.Helper()
	for _, tool := range []string{"unshare", "nsenter", "mount"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("util-linux %s is not installed", tool)
		}
	}
	peer := exec.Command("unshare", "--mount", "--propagation", "unchanged", "--", "sleep", "60")
	if err := peer.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = peer.Process.Kill(); _ = peer.Wait() })
	deadline := time.Now().Add(5 * time.Second)
	for {
		ns, _ := os.Readlink("/proc/" + strconv.Itoa(peer.Process.Pid) + "/ns/mnt")
		own, _ := os.Readlink("/proc/self/ns/mnt")
		if ns != "" && ns != own {
			return peer
		}
		if time.Now().After(deadline) {
			t.Fatal("the peer namespace did not start")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// standInTable is the stand-in server's own mount table.
func standInTable(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile("/proc/self/mountinfo")
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// standInMountsOn are the stand-in server's own table's lines on path.
func standInMountsOn(t *testing.T, path string) []string {
	t.Helper()
	var out []string
	for _, l := range strings.Split(standInTable(t), "\n") {
		if strings.Contains(l, " "+path+" ") {
			out = append(out, l)
		}
	}
	return out
}

// TestTheNetLeavesTheOwnersMountsOnTheServersFiles (R7 third fix round, B3,
// the review's X1 and X2, as root, in the stand-in, with the product's pass
// and the host's own ServerMounts and TakeOffServerMount): an owner's bind on
// /etc/group made while a pass runs, and an owner's bind on /etc/group from
// before the pass whose source the owner replaces by rename during it (its
// root then shows "//deleted"), both stay; the repair stays on; nothing is
// critical; the journal names the owner's mount once over two passes.
func TestTheNetLeavesTheOwnersMountsOnTheServersFiles(t *testing.T) {
	if !inAccountViewStandIn(t) {
		return
	}
	for _, c := range []string{"X1 made during the pass", "X2 its source renamed during the pass"} {
		forgetKnownAccountViewUnits(t)
		noRepairPause(t)
		resetAccountViewRepairState(t)
		out := journal(t)
		writeStandInAccountView(t)
		if err := os.WriteFile("/etc/owner-group", []byte("root:x:0:\nowner:x:7000:\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		x1 := strings.HasPrefix(c, "X1")
		if !x1 {
			if err := unix.Mount("/etc/owner-group", "/etc/group", "", unix.MS_BIND, ""); err != nil {
				t.Fatal(err)
			}
		}
		held := &fakeAccountViewProcess{cgroup: "/a", table: viewRootLine + viewPasswdLine + viewGroupLine}
		passes := 0
		ops := accountViewRepairOps{
			units: func(context.Context) ([]accountViewTarget, error) {
				passes++
				if passes == 1 && x1 {
					if err := unix.Mount("/etc/owner-group", "/etc/group", "", unix.MS_BIND, ""); err != nil {
						t.Fatal(err)
					}
				}
				if passes == 1 && !x1 {
					if err := os.WriteFile("/etc/owner-group.new", []byte("root:x:0:\nowner:x:7000:\nowner2:x:7001:\n"), 0o644); err != nil {
						t.Fatal(err)
					}
					if err := os.Rename("/etc/owner-group.new", "/etc/owner-group"); err != nil {
						t.Fatal(err)
					}
				}
				t.Logf("%s, pass %d: %s", c, passes, strings.Join(standInMountsOn(t, "/etc/group"), " | "))
				return []accountViewTarget{{Name: "celikapp-1.service", PID: 10, ControlGroup: "/a", Binds: viewBinds("shop")}}, nil
			},
			open:    func(int) (accountViewProcess, error) { return held, nil },
			server:  sandboxbind.ServerMounts,
			takeOff: sandboxbind.TakeOffServerMount,
		}
		repairAccountViewsWith(ops, "x")
		repairAccountViewsWith(ops, "x")
		on := standInMountsOn(t, "/etc/group")
		if len(on) != 1 || !strings.Contains(on[0], "/owner-group") {
			t.Fatalf("%s: the server's /etc/group after two passes: %q, want the owner's mount", c, on)
		}
		if !x1 && !strings.Contains(on[0], "/owner-group//deleted") {
			t.Fatalf("%s: the owner's source was not replaced under the mount: %q", c, on)
		}
		if accountViewRepairIsOff() || accountViewOffReport() != nil {
			t.Fatalf("%s: the repair is off, finding %+v", c, accountViewOffReport())
		}
		text := out.String()
		if strings.Contains(text, "CRITICAL") || strings.Count(text, "a mount that is not CelikPanel's lies on the server's own /etc/group ") != 1 {
			t.Fatalf("%s: the journal:\n%s\nwant the owner's mount named once and nothing critical", c, text)
		}
		if err := unix.Unmount("/etc/group", 0); err != nil {
			t.Fatal(err)
		}
	}
}

// TestTheNetLeavesAnOwnersMountAboveTheRepairs (R7 third fix round, B3, as
// root, in the stand-in): the repair's mount reaches the server's own
// /etc/passwd by propagation (forced, as above) and the owner then binds a
// file of his own over it there. The uppermost mount is the owner's: the net
// detaches nothing, neither it nor the repair's below it, and its finding is
// "not put right", which is true: the repair's mount is still there.
func TestTheNetLeavesAnOwnersMountAboveTheRepairs(t *testing.T) {
	if !inAccountViewStandIn(t) {
		return
	}
	forgetKnownAccountViewUnits(t)
	noRepairPause(t)
	resetAccountViewRepairState(t)
	view := writeStandInAccountView(t)
	if err := os.WriteFile("/etc/owner-passwd", []byte("root:x:0:0:root:/root:/bin/sh\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	peer := startServerPeer(t)
	unit := &racingProcess{fakeAccountViewProcess: &fakeAccountViewProcess{cgroup: "/a", table: viewRootLine}}
	unit.rebind = func([]sitesandbox.StepBind) error {
		unit.table = viewRootLine + viewPasswdLine + viewGroupLine
		if out, err := exec.Command("nsenter", "-t", strconv.Itoa(peer.Process.Pid), "-m", "mount", "--bind", view, "/etc/passwd").CombinedOutput(); err != nil {
			t.Errorf("the forced propagation: %v %s", err, out)
		}
		if err := unix.Mount("/etc/owner-passwd", "/etc/passwd", "", unix.MS_BIND, ""); err != nil {
			t.Errorf("the owner's mount: %v", err)
		}
		return nil
	}
	repairAccountViewsWith(accountViewRepairOps{
		units: func(context.Context) ([]accountViewTarget, error) {
			return []accountViewTarget{{Name: "celikapp-1.service", PID: 10, ControlGroup: "/a", Binds: viewBinds("shop")}}, nil
		},
		open:    func(int) (accountViewProcess, error) { return unit, nil },
		server:  sandboxbind.ServerMounts,
		takeOff: sandboxbind.TakeOffServerMount,
	}, "test")
	on := standInMountsOn(t, "/etc/passwd")
	// The stand-in's /etc is a file system of its own: a view's mount shows
	// its path below /etc as its root.
	if len(on) != 2 || !strings.Contains(on[0], " "+strings.TrimPrefix(view, "/etc")+" ") || !strings.Contains(on[1], " /owner-passwd ") {
		t.Fatalf("the server's /etc/passwd now: %q, want the repair's mount with the owner's above it", on)
	}
	report := accountViewOffReport()
	if !accountViewRepairIsOff() || report == nil || report.PutRight || !reflect.DeepEqual(report.Files, []string{"/etc/passwd"}) {
		t.Fatalf("repair off %v, finding %+v; want off, /etc/passwd not put right", accountViewRepairIsOff(), report)
	}
}
