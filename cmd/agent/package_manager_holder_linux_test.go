//go:build linux

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// A fake /proc: uptime, and per process comm, status (Uid), stat (start time
// in field 22) and cgroup, as the kernel writes them.
type fakeHolderProc struct{ root string }

func newFakeHolderProc(t *testing.T, uptimeSeconds float64) *fakeHolderProc {
	t.Helper()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "uptime"), []byte(fmt.Sprintf("%.2f 1234.00\n", uptimeSeconds)), 0o644); err != nil {
		t.Fatal(err)
	}
	return &fakeHolderProc{root: root}
}

// process adds one; startSeconds is after boot, cgroup the unit's path.
func (p *fakeHolderProc) process(t *testing.T, pid, comm string, uid int, startSeconds int, cgroup string) {
	t.Helper()
	dir := filepath.Join(p.root, pid)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	// Field 2 holds spaces and a ')' to prove the fields are counted after the last one.
	stat := fmt.Sprintf("%s (%s) x) S 1 1 1 0 -1 4194560 0 0 0 0 0 0 0 0 20 0 1 0 %d 0 0\n", pid, comm, startSeconds*procClockTicks)
	files := map[string]string{
		"comm":   comm + "\n",
		"status": fmt.Sprintf("Name:\t%s\nUid:\t%d\t%d\t%d\t%d\n", comm, uid, uid, uid, uid),
		"stat":   stat,
		"cgroup": "0::" + cgroup + "\n",
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestPackageManagerHolderNamesTheUnitAndHowLongInClosedValues(t *testing.T) {
	t.Run("a hung list refresh", func(t *testing.T) {
		proc := newFakeHolderProc(t, 10_000)
		// apt.systemd.daily starts the unit; apt-get runs the refresh under it.
		proc.process(t, "700", "apt.systemd.dai", 0, 4_000, "/system.slice/apt-daily.service")
		proc.process(t, "701", "apt-get", 0, 4_010, "/system.slice/apt-daily.service")
		// A non-root process that only carries the name is not counted.
		proc.process(t, "702", "apt", 1000, 100, "/user.slice/user-1000.slice/session-1.scope")
		holder := packageManagerHolderAt(proc.root)
		want := transport.PackageManagerHolder{Kind: transport.PackageManagerHolderListRefresh, Unit: "apt-daily.service", Command: "apt.systemd.dai", RunningSeconds: 6_000}
		if holder == nil || *holder != want {
			t.Fatalf("holder = %+v, want %+v", holder, want)
		}
	})
	t.Run("an automatic upgrade", func(t *testing.T) {
		proc := newFakeHolderProc(t, 10_000)
		proc.process(t, "800", "apt.systemd.dai", 0, 9_000, "/system.slice/apt-daily-upgrade.service")
		proc.process(t, "801", "dpkg", 0, 9_500, "/system.slice/apt-daily-upgrade.service")
		holder := packageManagerHolderAt(proc.root)
		want := transport.PackageManagerHolder{Kind: transport.PackageManagerHolderAutomaticUpgrade, Unit: "apt-daily-upgrade.service", Command: "dpkg", RunningSeconds: 1_000}
		if holder == nil || *holder != want {
			t.Fatalf("holder = %+v, want %+v", holder, want)
		}
	})
	t.Run("dpkg wins over an older list refresh", func(t *testing.T) {
		proc := newFakeHolderProc(t, 10_000)
		proc.process(t, "900", "apt.systemd.dai", 0, 1_000, "/system.slice/apt-daily.service")
		proc.process(t, "901", "dpkg", 0, 9_400, "/user.slice/user-0.slice/session-3.scope")
		holder := packageManagerHolderAt(proc.root)
		want := transport.PackageManagerHolder{Kind: transport.PackageManagerHolderCommand, Command: "dpkg", RunningSeconds: 600}
		if holder == nil || *holder != want {
			t.Fatalf("holder = %+v, want %+v", holder, want)
		}
	})
	t.Run("dpkg inside the list refresh unit is not called a list refresh", func(t *testing.T) {
		proc := newFakeHolderProc(t, 10_000)
		proc.process(t, "950", "dpkg", 0, 9_000, "/system.slice/apt-daily.service")
		holder := packageManagerHolderAt(proc.root)
		if holder == nil || holder.Kind != transport.PackageManagerHolderCommand || holder.Unit != "" {
			t.Fatalf("holder = %+v", holder)
		}
	})
	t.Run("a unit outside the closed set is not named", func(t *testing.T) {
		proc := newFakeHolderProc(t, 10_000)
		proc.process(t, "990", "pacman", 0, 9_900, "/system.slice/my-own-script.service")
		holder := packageManagerHolderAt(proc.root)
		want := transport.PackageManagerHolder{Kind: transport.PackageManagerHolderCommand, Command: "pacman", RunningSeconds: 100}
		if holder == nil || *holder != want {
			t.Fatalf("holder = %+v, want %+v", holder, want)
		}
	})
	t.Run("nothing counted, or no uptime: no holder", func(t *testing.T) {
		proc := newFakeHolderProc(t, 10_000)
		proc.process(t, "10", "sshd", 0, 5, "/system.slice/ssh.service")
		if holder := packageManagerHolderAt(proc.root); holder != nil {
			t.Fatalf("holder = %+v", holder)
		}
		empty := t.TempDir()
		if holder := packageManagerHolderAt(empty); holder != nil {
			t.Fatalf("holder without uptime = %+v", holder)
		}
	})
}

// The readiness answer carries the holder only for package_manager_active,
// and only a valid one.
func TestServiceMutationReadinessNamesThePackageHolder(t *testing.T) {
	_, root := newMutationTestManager(t)
	busy, holderProbe := packageManagerMutationBusyProbe, packageManagerHolderProbe
	t.Cleanup(func() { packageManagerMutationBusyProbe, packageManagerHolderProbe = busy, holderProbe })
	packageManagerMutationBusyProbe = func() (bool, error) { return true, nil }

	listRefresh := &transport.PackageManagerHolder{Kind: transport.PackageManagerHolderListRefresh, Unit: "apt-daily.service", Command: "apt-get", RunningSeconds: 6000}
	packageManagerHolderProbe = func() *transport.PackageManagerHolder { return listRefresh }
	response := readMutationReadinessForRoot(t, root)
	if response.Reason != transport.HostMutationReasonPackageManager || response.Holder == nil || *response.Holder != *listRefresh {
		t.Fatalf("readiness = %+v holder %+v", response, response.Holder)
	}

	// A value outside the closed sets never leaves the Agent.
	packageManagerHolderProbe = func() *transport.PackageManagerHolder {
		return &transport.PackageManagerHolder{Kind: transport.PackageManagerHolderCommand, Command: "rm -rf /", RunningSeconds: 5}
	}
	if response := readMutationReadinessForRoot(t, root); response.Holder != nil {
		t.Fatalf("an invalid holder left the Agent: %+v", response.Holder)
	}

	// Another cause of busy asks nothing about package processes.
	packageManagerMutationBusyProbe = func() (bool, error) { return false, nil }
	asked := false
	packageManagerHolderProbe = func() *transport.PackageManagerHolder { asked = true; return listRefresh }
	manager, root2 := newMutationTestManager(t)
	beginMutationTestJob(t, manager)
	response = readMutationReadinessForRoot(t, root2)
	if response.Reason != transport.HostMutationReasonAgentMutation || response.Holder != nil || asked {
		t.Fatalf("agent-mutation readiness = %+v holder %+v asked=%t", response, response.Holder, asked)
	}
	if strings.Contains(fmt.Sprint(response), "rm -rf") {
		t.Fatal("free text in the answer")
	}
}
