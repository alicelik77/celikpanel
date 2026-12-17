//go:build linux

package sandboxbind

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"unsafe"

	"golang.org/x/sys/unix"

	"github.com/alicelik/celikpanel/internal/sitesandbox"
)

// The answer a unit's SystemCallFilter=~io_uring_setup io_uring_enter
// io_uring_register with SystemCallErrorNumber=EPERM gives, written out here.
const filterRefusesEPERM = uint32(0x00050000 | 1) // SECCOMP_RET_ERRNO | EPERM

// (R5a) The step's filter refuses the three io_uring calls by their numbers,
// written out here (amd64: arch/x86/entry/syscalls/syscall_64.tbl; arm64:
// include/uapi/asm-generic/unistd.h), with EPERM whatever their arguments; the
// numbers around them pass; an x32 io_uring call ends its thread as every x32
// call does. The names are the units' (sitesandbox.NoIOURingCalls) and the
// answer is the units' (sitesandbox.DeniedCallErrorNumber).
func TestTheStepsFilterRefusesIOURing(t *testing.T) {
	if sitesandbox.NoIOURingCalls != "io_uring_setup io_uring_enter io_uring_register" {
		t.Fatalf("the refused calls %q", sitesandbox.NoIOURingCalls)
	}
	if sitesandbox.DeniedCallErrorNumber != "EPERM" {
		t.Fatalf("the answer %q", sitesandbox.DeniedCallErrorNumber)
	}
	for goarch, arch := range map[string]uint32{"amd64": unix.AUDIT_ARCH_X86_64, "arm64": unix.AUDIT_ARCH_AARCH64} {
		prog, err := stepFamilyFilter(goarch)
		if err != nil {
			t.Fatalf("%s: %v", goarch, err)
		}
		for _, nr := range []uint32{425, 426, 427} {
			for _, arg := range []uint64{0, 1, 0xffffffff, 1 << 40} {
				if got := runStepFilter(t, prog, nr, arch, arg); got != filterRefusesEPERM {
					t.Errorf("%s call %d with %#x: %#x, want %#x", goarch, nr, arg, got, filterRefusesEPERM)
				}
			}
		}
		for _, nr := range []uint32{424, 428, 0} {
			if got := runStepFilter(t, prog, nr, arch, unix.AF_ALG); got != filterAllows {
				t.Errorf("%s call %d: %#x, want allowed", goarch, nr, got)
			}
		}
		if goarch == "amd64" {
			for _, nr := range []uint32{x32SyscallBit | 425, x32SyscallBit | 426, x32SyscallBit | 427} {
				if got := runStepFilter(t, prog, nr, arch, 0); got != filterKills {
					t.Errorf("x32 call %#x: %#x, want the thread ended", nr, got)
				}
			}
		}
	}
	// The build's own numbers are the kernel's, as Go's tables know them.
	if runtime.GOARCH == "amd64" || runtime.GOARCH == "arm64" {
		want := map[string]uint32{"io_uring_setup": unix.SYS_IO_URING_SETUP, "io_uring_enter": unix.SYS_IO_URING_ENTER, "io_uring_register": unix.SYS_IO_URING_REGISTER}
		if !reflect.DeepEqual(stepFilterArchs[runtime.GOARCH].numbers, want) {
			t.Errorf("the step's numbers %v, Go's %v", stepFilterArchs[runtime.GOARCH].numbers, want)
		}
	}
}

// (R5a) One source: every kind of unit that runs a site's code carries the
// line made of sitesandbox.NoIOURingCalls, and the step refuses exactly those
// names; a name the step does not know, or another answer, refuses the step.
func TestTheStepAndTheUnitsRefuseTheSameCalls(t *testing.T) {
	if sitesandbox.NoIOURingLine != "SystemCallFilter=~"+sitesandbox.NoIOURingCalls {
		t.Fatalf("the units' line %q", sitesandbox.NoIOURingLine)
	}
	for goarch, native := range stepFilterArchs {
		got, answer, err := stepDeniedCalls(native)
		if err != nil {
			t.Fatalf("%s: %v", goarch, err)
		}
		var want []uint32
		for _, name := range strings.Fields(sitesandbox.NoIOURingCalls) {
			want = append(want, native.numbers[name])
		}
		if !reflect.DeepEqual(got, want) || len(native.numbers) != len(want) || answer != filterRefusesEPERM {
			t.Errorf("%s: %v %#x, want %v (every number the step knows is a unit's name)", goarch, got, answer, want)
		}
		short := native
		short.numbers = map[string]uint32{"io_uring_setup": 425}
		if _, _, err := stepDeniedCalls(short); err == nil {
			t.Errorf("%s: a name without a number was accepted", goarch)
		}
	}
}

// stepIOURingProbeWord makes this test binary, started as a command, the
// io_uring probe: io_uring_setup with one entry, io_uring_enter and
// io_uring_register on fd -1; each answer by name.
const stepIOURingProbeWord = "r5a-io-uring-probe"

func stepIOURingProbe(w io.Writer) int {
	name := func(errno syscall.Errno) string {
		if errno == 0 {
			return "ok"
		}
		return unix.ErrnoName(errno)
	}
	var params [120]byte // struct io_uring_params
	fd, _, errno := unix.RawSyscall(unix.SYS_IO_URING_SETUP, 1, uintptr(unsafe.Pointer(&params[0])), 0)
	if errno == 0 {
		_ = unix.Close(int(fd))
	}
	fmt.Fprintf(w, "io_uring_setup %s\n", name(errno))
	_, _, errno = unix.RawSyscall6(unix.SYS_IO_URING_ENTER, ^uintptr(0), 0, 0, 0, 0, 0)
	fmt.Fprintf(w, "io_uring_enter %s\n", name(errno))
	_, _, errno = unix.RawSyscall6(unix.SYS_IO_URING_REGISTER, ^uintptr(0), 0, 0, 0, 0, 0)
	fmt.Fprintf(w, "io_uring_register %s\n", name(errno))
	return 0
}

// (R5a, kernel) In the step's command io_uring_setup, io_uring_enter and
// io_uring_register fail with EPERM, as in a unit that runs a site's code; the
// same account outside the step gets the kernel's own answers.
func TestRunAsSiteRefusesIOURing(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("needs root: it mounts, enters a mount namespace and runs a process as another uid (CI runs as an ordinary account)")
	}
	base := t.TempDir()
	mountOrFail(t, "r5a", base, "tmpfs", 0)
	t.Cleanup(func() { _ = unix.Unmount(base, unix.MNT_DETACH) })
	for _, d := range []string{base, filepath.Dir(base)} {
		if err := os.Chmod(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	self, err := os.ReadFile("/proc/self/exe")
	if err != nil {
		t.Fatal(err)
	}
	probe := base + "/probe"
	if err := os.WriteFile(probe, self, 0o755); err != nil {
		t.Fatal(err)
	}
	outside := exec.Command(probe, stepIOURingProbeWord)
	outside.SysProcAttr = &syscall.SysProcAttr{Credential: &syscall.Credential{Uid: runAsSiteTestUID, Gid: runAsSiteTestUID, Groups: []uint32{}}}
	plain, err := outside.Output()
	if err != nil {
		t.Fatalf("the probe outside the step: %v", err)
	}
	view := testStepView(t, base)
	inside, err := runAsSiteCmd(t, nil, view, runAsSiteTestUID, nil, probe, stepIOURingProbeWord).CombinedOutput()
	if err != nil {
		t.Fatalf("the step: %v\n%s", err, inside)
	}
	want := "io_uring_setup EPERM\nio_uring_enter EPERM\nio_uring_register EPERM\n"
	if string(inside) != want {
		t.Errorf("in the step:\n%s\nwant:\n%s", inside, want)
	}
	if string(plain) == want {
		t.Errorf("outside the step the kernel answers %q too: the probe cannot tell the filter from the kernel", plain)
	}
	t.Logf("outside the step:\n%s", plain)
}
