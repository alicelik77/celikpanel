//go:build linux

package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
)

const ownQueryAgentPID = 700

func (f *packageKitFixture) command(t *testing.T, pid, comm string, parent int, argv ...string) {
	t.Helper()
	f.process(t, pid, comm, parent)
	f.file(t, pid+"/cmdline", strings.Join(argv, "\x00")+"\x00")
}

func (f *packageKitFixture) admissionBusy(t *testing.T) bool {
	t.Helper()
	f.file(t, "locks", strings.Join(f.lines, "\n")+"\n")
	busy, err := linuxPackageProcessBusyExcept(f.root, f.locks, func(name string) bool {
		return linuxOwnReadOnlyPackageQuery(f.root, name, ownQueryAgentPID)
	})
	if err != nil {
		t.Fatalf("package process probe: %v", err)
	}
	return busy
}

// 25 December 2026: an installation was refused as "the package manager is
// busy" with no installation or update running. The Agent's own read-only
// queries carry the names the busy check counts.
func TestAdmissionDoesNotCountTheAgentsOwnReadOnlyPackageQuery(t *testing.T) {
	for _, tc := range []struct {
		name  string
		setup func(*testing.T, *packageKitFixture)
	}{
		{"simulation", func(t *testing.T, f *packageKitFixture) {
			f.command(t, "810", "apt-get", ownQueryAgentPID, "/usr/bin/apt-get", "-s", "-o", "Debug::NoLocking=1", "dist-upgrade")
		}},
		{"dpkg started by the simulation", func(t *testing.T, f *packageKitFixture) {
			f.command(t, "810", "apt-get", ownQueryAgentPID, "/usr/bin/apt-get", "-s", "install", "nginx")
			f.command(t, "811", "dpkg", 810, "/usr/bin/dpkg", "--print-foreign-architectures")
		}},
		{"dpkg started by apt-cache policy", func(t *testing.T, f *packageKitFixture) {
			f.command(t, "810", "apt-cache", ownQueryAgentPID, "/usr/bin/apt-cache", "policy", "nginx")
			f.command(t, "811", "dpkg", 810, "/usr/bin/dpkg", "--print-foreign-architectures")
		}},
		{"dpkg started by apt-config dump", func(t *testing.T, f *packageKitFixture) {
			f.command(t, "810", "apt-config", ownQueryAgentPID, "/usr/bin/apt-config", "dump")
			f.command(t, "811", "dpkg", 810, "/usr/bin/dpkg", "--print-foreign-architectures")
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newPackageKitFixture(t)
			f.process(t, strconv.Itoa(ownQueryAgentPID), "agent", 1)
			tc.setup(t, f)
			if f.admissionBusy(t) {
				t.Fatal("the Agent's own read-only query refused a new operation")
			}
			if !f.busy(t) {
				t.Fatal("the strict check no longer counts the query")
			}
		})
	}
}

func TestAdmissionStillCountsEveryOtherPackageProcess(t *testing.T) {
	ownSimulation := func(t *testing.T, f *packageKitFixture) {
		f.command(t, "810", "apt-get", ownQueryAgentPID, "/usr/bin/apt-get", "-s", "install", "nginx")
	}
	for _, tc := range []struct {
		name  string
		setup func(*testing.T, *packageKitFixture)
	}{
		{"an installation the Agent started", func(t *testing.T, f *packageKitFixture) {
			f.command(t, "810", "apt-get", ownQueryAgentPID, "/usr/bin/apt-get", "install", "-y", "nginx")
		}},
		{"dpkg of an installation the Agent started", func(t *testing.T, f *packageKitFixture) {
			f.command(t, "809", "sh", ownQueryAgentPID, "sh", "-c", "x")
			f.command(t, "811", "dpkg", 809, "/usr/bin/dpkg", "--unpack", "x.deb")
		}},
		{"a list refresh the Agent started", func(t *testing.T, f *packageKitFixture) {
			f.command(t, "810", "apt-get", ownQueryAgentPID, "/usr/bin/apt-get", "update")
		}},
		{"somebody else's installation", func(t *testing.T, f *packageKitFixture) {
			f.command(t, "820", "apt", 900, "apt", "install", "nginx")
		}},
		{"somebody else's simulation", func(t *testing.T, f *packageKitFixture) {
			f.command(t, "820", "apt-get", 900, "apt-get", "-s", "install", "nginx")
		}},
		{"an installation beside the Agent's own query", func(t *testing.T, f *packageKitFixture) {
			ownSimulation(t, f)
			f.command(t, "820", "apt", 900, "apt", "install", "nginx")
		}},
		{"a dpkg whose query has gone", func(t *testing.T, f *packageKitFixture) {
			f.command(t, "811", "dpkg", 1, "/usr/bin/dpkg", "--print-foreign-architectures")
		}},
		{"a dpkg whose parent cannot be read", func(t *testing.T, f *packageKitFixture) {
			f.command(t, "811", "dpkg", 812, "/usr/bin/dpkg", "--print-foreign-architectures")
		}},
		{"an unreadable command line", func(t *testing.T, f *packageKitFixture) {
			f.process(t, "810", "apt-get", ownQueryAgentPID)
		}},
		{"a parent chain that never ends", func(t *testing.T, f *packageKitFixture) {
			f.command(t, "830", "dpkg", 831, "dpkg")
			f.command(t, "831", "sh", 830, "sh")
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newPackageKitFixture(t)
			f.process(t, strconv.Itoa(ownQueryAgentPID), "agent", 1)
			tc.setup(t, f)
			if !f.admissionBusy(t) {
				t.Fatal("package activity was not counted at admission")
			}
		})
	}
	t.Run("a query that ended while it was read is not counted", func(t *testing.T) {
		f := newPackageKitFixture(t)
		f.command(t, "820", "apt-get", 900, "apt-get", "install", "nginx")
		withProcReaders(t, map[string]error{"/820/status": syscall.ESRCH})
		if f.admissionBusy(t) {
			t.Fatal("a process that has ended was counted")
		}
	})
}

// The same with real processes: a shell under the name of a package command,
// so its name, parent and command line are the kernel's.
func TestOwnPackageQueryIsRecognisedOnRealProcesses(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("only a root process counts as package activity")
	}
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("no bash on this machine")
	}
	raw, err := os.ReadFile(bash)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	for _, name := range []string{"apt-get", "dpkg"} {
		if err := os.WriteFile(filepath.Join(dir, name), raw, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	// start runs argv, whose shell prints the pid of the process to look at.
	start := func(t *testing.T, script string, argv ...string) string {
		t.Helper()
		cmd := exec.Command(argv[0], argv[1:]...)
		stdin, err := cmd.StdinPipe()
		if err != nil {
			t.Fatal(err)
		}
		stdout, err := cmd.StdoutPipe()
		if err != nil {
			t.Fatal(err)
		}
		if err := cmd.Start(); err != nil {
			if errors.Is(err, syscall.EACCES) {
				t.Skipf("the test folder does not run programs: %v", err)
			}
			t.Fatal(err)
		}
		t.Cleanup(func() {
			_ = stdin.Close()
			_ = cmd.Wait()
		})
		if _, err := io.WriteString(stdin, script); err != nil {
			t.Fatal(err)
		}
		line, err := bufio.NewReader(stdout).ReadString('\n')
		if err != nil {
			t.Fatal(err)
		}
		return strings.TrimSpace(line)
	}
	apt, dpkg := filepath.Join(dir, "apt-get"), filepath.Join(dir, "dpkg")
	holdOpen := fmt.Sprintf("%s -c 'echo $$; read x; true'\n", dpkg)
	for _, tc := range []struct {
		name string
		pid  string
		own  bool
	}{
		{"own simulation", start(t, "echo $$\n", apt, "-s"), true},
		{"dpkg under the own simulation", start(t, holdOpen, apt, "-s"), true},
		{"own command that is not a query", start(t, "", apt, "-c", "echo $$; read x; true"), false},
		{"a simulation somebody else's shell started", start(t, fmt.Sprintf("%s -s <<'X'\necho $$\nread y </proc/$PPID/fd/0\ntrue\nX\n", apt), bash), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			comm, err := os.ReadFile(filepath.Join("/proc", tc.pid, "comm"))
			if name := strings.TrimSpace(string(comm)); err != nil || (name != "apt-get" && name != "dpkg") {
				t.Fatalf("process %s is %q (%v)", tc.pid, name, err)
			}
			if busy, err := linuxPackageProcessBusyAt("/proc"); err != nil || !busy {
				t.Fatalf("the strict check: busy=%v err=%v", busy, err)
			}
			if own := linuxOwnReadOnlyPackageQuery("/proc", tc.pid, os.Getpid()); own != tc.own {
				t.Fatalf("recognised as the Agent's own query: %v, want %v", own, tc.own)
			}
		})
	}
}

// Only a new operation asks the admission question; the continuation of an
// interrupted one asks the strict one.
func TestOnlyANewOperationIsAdmittedBesideAnOwnPackageQuery(t *testing.T) {
	manager, _ := newMutationTestManager(t)
	strict := packageManagerMutationBusyProbe
	packageManagerMutationBusyProbe = func() (bool, error) { return true, nil }
	t.Cleanup(func() { packageManagerMutationBusyProbe = strict })
	request := ServiceMutationBeginRequest{
		RequestID: testMutationRequestID, OwnerID: testMutationOwnerID, Kind: "service_install", Target: "nginx",
	}
	if job, err := manager.begin(&request); err != nil || job == nil || job.Status != serviceMutationStatusRunning {
		t.Fatalf("a new operation beside an own query: job=%+v err=%v", job, err)
	}
	if _, err := manager.finish(&ServiceMutationFinishRequest{
		RequestID: testMutationRequestID, OwnerID: testMutationOwnerID, Success: false, FailureCode: "interrupted", Message: "interrupted",
	}); err != nil {
		t.Fatal(err)
	}
	again := request
	again.Resume = true
	if _, err := manager.begin(&again); !errors.Is(err, errServiceMutationHostBusy) {
		t.Fatalf("the continuation of an interrupted operation: %v", err)
	}
}
