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
	if err := os.MkdirAll("/etc/celikpanel-passwd/shop", 0o700); err != nil {
		t.Fatal(err)
	}
	view := "/etc/celikpanel-passwd/shop/passwd"
	if err := os.WriteFile(view, []byte("root:x:0:0:root:/root:/bin/sh\nshop:x:5001:5001::/var/www/shop:/bin/sh\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("/etc/owner-group", []byte("root:x:0:\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := unix.Mount("/etc/owner-group", "/etc/group", "", unix.MS_BIND, ""); err != nil {
		t.Fatal(err)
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
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the peer namespace did not start")
		}
		time.Sleep(10 * time.Millisecond)
	}
	table := func() string {
		raw, err := os.ReadFile("/proc/self/mountinfo")
		if err != nil {
			t.Fatal(err)
		}
		return string(raw)
	}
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
