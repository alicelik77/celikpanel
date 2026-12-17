//go:build linux

package sandboxbind

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"
	"unsafe"

	"golang.org/x/sys/unix"

	"github.com/alicelik/celikpanel/internal/sitesandbox"
)

// The step's address-family rule (R4c10, 17 December 2026; runassite.go
// step 4).
//
// A scheduled task's unit carries RestrictAddressFamilies= with
// sitesandbox.TaskAddressFamilies; the step had no such rule, so on a kernel
// that lets a process attach to another of the same account (Debian), a
// site's own task that took over a step's command could open socket kinds
// its task may not (AF_ALG, AF_VSOCK, measured). The step therefore gives its
// command, after NoNewPrivileges and before the account changes, on the one
// thread that becomes the command, one system-call filter that answers every
// call as the filters systemd builds for that line and for
// SystemCallArchitectures=native together answer it (src/shared/seccomp-util.c,
// seccomp_restrict_address_families and seccomp_restrict_archs, systemd 249 to
// 257), and reads it back:
//
//   - only the server's own call form passes (R4c12, 17 December 2026: a
//     task's SystemCallArchitectures=, sitesandbox.TaskSystemCallArchitectures,
//     which the step knows only as "native"): a call of another architecture
//     (on amd64 a 32-bit x86 call through int $0x80, on arm64 a 32-bit ARM
//     call) and, on amd64, an x32 call (a number with x32SyscallBit set, -1
//     excepted) ends the calling thread with SIGSYS (SECCOMP_RET_KILL_THREAD),
//     as the filter systemd loads for that line does (libseccomp's answer for
//     a foreign architecture; measured on systemd 257 with libseccomp 2.6:
//     killed, a second thread of the process kept running, the numbers -1
//     and 0x3fffffff let through, 0x40000000 to 0xfffffffe killed);
//   - the native io_uring calls (sitesandbox.NoIOURingCalls: io_uring_setup,
//     io_uring_enter, io_uring_register; R5a, 17 December 2026) fail with
//     sitesandbox.DeniedCallErrorNumber (EPERM), as the units' line
//     SystemCallFilter=~ with those names and SystemCallErrorNumber=EPERM
//     answers them: an io_uring socket request is no socket() call, and
//     through io_uring a task and the step's command opened sockets of
//     families outside the list (AF_ALG, AF_VSOCK; measured);
//   - of the other native calls only socket() is looked at; every other call
//     (socketpair() included, as in systemd) is allowed;
//   - a socket() whose family is not in the list fails with EAFNOSUPPORT, as
//     systemd's rule makes it fail; the whole 64-bit argument is compared, as
//     libseccomp does on a 64-bit ABI, so a family with any upper bit set
//     fails too;
//   - a GOARCH without a table here refuses the step: it never runs without
//     the rule.
//
// Before R4c12 a task's unit had no SystemCallArchitectures= line, and the
// step let a 32-bit x86 call through as systemd did: through it a task, and
// the step's command, opened AF_ALG and AF_VSOCK sockets (R4c10's
// measurement). Both now end such a call the same way.
//
// Adımın adres ailesi kuralı: komut, zamanlanmış görevin
// RestrictAddressFamilies= ve SystemCallArchitectures= satırlarının ve
// io_uring'i kapatan satırının aynısını taşır; kurulamazsa hiçbir şey çalışmaz.

// stepFilterArch is the server's own call form for one GOARCH.
type stepFilterArch struct {
	// arch is the native AUDIT_ARCH_ value, socket the native socket() number.
	arch, socket uint32
	// x32: the architecture value is shared with the x32 calls (amd64), told
	// apart by x32SyscallBit in the number.
	x32 bool
	// numbers are the native numbers of the calls the step refuses by name
	// (sitesandbox.NoIOURingCalls); a name without a number here refuses the
	// step (and its test) until it has one.
	numbers map[string]uint32
}

// x32SyscallBit marks an x32 call's number on amd64.
const x32SyscallBit = 0x40000000

// ioURingNumbers are the io_uring calls' numbers, the same on amd64
// (arch/x86/entry/syscalls/syscall_64.tbl) and arm64 (include/uapi/asm-generic/
// unistd.h): io_uring_setup 425, io_uring_enter 426, io_uring_register 427.
var ioURingNumbers = map[string]uint32{"io_uring_setup": 425, "io_uring_enter": 426, "io_uring_register": 427}

// stepFilterArchs are, for each GOARCH a release is built for (amd64; arm64 is
// compiled in CI), its native call form.
var stepFilterArchs = map[string]stepFilterArch{
	"amd64": {arch: unix.AUDIT_ARCH_X86_64, socket: 41, x32: true, numbers: ioURingNumbers},
	"arm64": {arch: unix.AUDIT_ARCH_AARCH64, socket: 198, numbers: ioURingNumbers},
}

// stepDeniedErrnos are the answers the step knows by name for a refused call
// (sitesandbox.DeniedCallErrorNumber); another name refuses the step.
var stepDeniedErrnos = map[string]unix.Errno{"EPERM": unix.EPERM}

// stepDeniedCalls are the numbers of sitesandbox.NoIOURingCalls for native,
// and the answer they get.
func stepDeniedCalls(native stepFilterArch) ([]uint32, uint32, error) {
	errno, ok := stepDeniedErrnos[sitesandbox.DeniedCallErrorNumber]
	if !ok {
		return nil, 0, fmt.Errorf("the step knows no answer %s for a refused call", sitesandbox.DeniedCallErrorNumber)
	}
	var out []uint32
	for _, name := range strings.Fields(sitesandbox.NoIOURingCalls) {
		n, ok := native.numbers[name]
		if !ok {
			return nil, 0, fmt.Errorf("the step knows no number for the refused call %s", name)
		}
		out = append(out, n)
	}
	if len(out) == 0 {
		return nil, 0, errors.New("the list of refused calls is empty")
	}
	return out, unix.SECCOMP_RET_ERRNO | (uint32(errno) & unix.SECCOMP_RET_DATA), nil
}

// stepFamilyNumbers are the address families the step knows by name; a name
// in sitesandbox.TaskAddressFamilies the step does not know refuses the step
// (and its test) until it does.
var stepFamilyNumbers = map[string]uint32{
	"AF_UNIX": unix.AF_UNIX, "AF_INET": unix.AF_INET, "AF_INET6": unix.AF_INET6, "AF_NETLINK": unix.AF_NETLINK,
}

// stepAddressFamilies are the numbers of a task's families.
func stepAddressFamilies() ([]uint32, error) {
	var out []uint32
	for _, name := range strings.Fields(sitesandbox.TaskAddressFamilies) {
		n, ok := stepFamilyNumbers[name]
		if !ok {
			return nil, fmt.Errorf("the step knows no number for a task's address family %s", name)
		}
		out = append(out, n)
	}
	if len(out) == 0 {
		return nil, errors.New("a task's address-family list is empty")
	}
	return out, nil
}

// Offsets in struct seccomp_data (little-endian: amd64, arm64).
const (
	seccompDataNr     = 0
	seccompDataArch   = 4
	seccompDataArg0Lo = 16
	seccompDataArg0Hi = 20
)

// stepFilterIns is one instruction with its jump targets named.
type stepFilterIns struct {
	label  string
	code   uint16
	k      uint32
	jt, jf string
}

// stepFamilyFilter is the filter program for goarch.
func stepFamilyFilter(goarch string) ([]unix.SockFilter, error) {
	native, ok := stepFilterArchs[goarch]
	if !ok {
		return nil, fmt.Errorf("this build (%s) has no address-family filter", goarch)
	}
	if sitesandbox.TaskSystemCallArchitectures != "native" {
		return nil, fmt.Errorf("the step knows no filter for a task's SystemCallArchitectures=%s", sitesandbox.TaskSystemCallArchitectures)
	}
	families, err := stepAddressFamilies()
	if err != nil {
		return nil, err
	}
	refused, refusedAnswer, err := stepDeniedCalls(native)
	if err != nil {
		return nil, err
	}
	const (
		ld  = unix.BPF_LD | unix.BPF_W | unix.BPF_ABS
		jeq = unix.BPF_JMP | unix.BPF_JEQ | unix.BPF_K
		jge = unix.BPF_JMP | unix.BPF_JGE | unix.BPF_K
		ret = unix.BPF_RET | unix.BPF_K
	)
	p := []stepFilterIns{
		{code: ld, k: seccompDataArch},
		{code: jeq, k: native.arch, jf: "kill"},
		{code: ld, k: seccompDataNr},
		{code: jeq, k: native.socket, jt: "family"},
	}
	// R5a: the io_uring calls fail with the units' answer, whatever their
	// arguments.
	for i, n := range refused {
		miss := ""
		if i == len(refused)-1 && !native.x32 {
			miss = "allow"
		}
		p = append(p, stepFilterIns{code: jeq, k: n, jt: "refused", jf: miss})
	}
	if native.x32 {
		p = append(p,
			stepFilterIns{code: jeq, k: 0xffffffff, jt: "allow"},
			stepFilterIns{code: jge, k: x32SyscallBit, jt: "kill", jf: "allow"},
		)
	}
	p = append(p,
		stepFilterIns{label: "family", code: ld, k: seccompDataArg0Hi},
		stepFilterIns{code: jeq, k: 0, jf: "deny"},
		stepFilterIns{code: ld, k: seccompDataArg0Lo},
	)
	for i, f := range families {
		miss := ""
		if i == len(families)-1 {
			miss = "deny"
		}
		p = append(p, stepFilterIns{code: jeq, k: f, jt: "allow", jf: miss})
	}
	p = append(p,
		stepFilterIns{label: "deny", code: ret, k: unix.SECCOMP_RET_ERRNO | (uint32(unix.EAFNOSUPPORT) & unix.SECCOMP_RET_DATA)},
		stepFilterIns{label: "refused", code: ret, k: refusedAnswer},
		stepFilterIns{label: "allow", code: ret, k: unix.SECCOMP_RET_ALLOW},
		stepFilterIns{label: "kill", code: ret, k: unix.SECCOMP_RET_KILL_THREAD},
	)
	at := map[string]int{}
	for i, ins := range p {
		if ins.label != "" {
			at[ins.label] = i
		}
	}
	jump := func(from int, label string) (uint8, error) {
		if label == "" {
			return 0, nil
		}
		to, ok := at[label]
		if !ok || to <= from || to-from-1 > 255 {
			return 0, fmt.Errorf("the filter's jump to %s", label)
		}
		return uint8(to - from - 1), nil
	}
	out := make([]unix.SockFilter, len(p))
	for i, ins := range p {
		jt, err := jump(i, ins.jt)
		if err != nil {
			return nil, err
		}
		jf, err := jump(i, ins.jf)
		if err != nil {
			return nil, err
		}
		out[i] = unix.SockFilter{Code: ins.code, Jt: jt, Jf: jf, K: ins.k}
	}
	return out, nil
}

// setStepAddressFamilies installs the filter of this build's GOARCH on the
// calling thread (the step's locked thread, which becomes the command) and
// reads it back from that thread's status.
func setStepAddressFamilies() error {
	return installStepFamilyFilter(runtime.GOARCH, seccompFilterThread, func() (string, error) {
		raw, err := os.ReadFile("/proc/thread-self/status")
		return string(raw), err
	})
}

// seccompFilterThread is seccomp(SECCOMP_SET_MODE_FILTER) for the calling
// thread only (no TSYNC). NoNewPrivileges is already set; the step is root.
func seccompFilterThread(prog []unix.SockFilter) error {
	fprog := unix.SockFprog{Len: uint16(len(prog)), Filter: &prog[0]}
	if _, _, errno := unix.RawSyscall(unix.SYS_SECCOMP, unix.SECCOMP_SET_MODE_FILTER, 0, uintptr(unsafe.Pointer(&fprog))); errno != 0 {
		return errno
	}
	return nil
}

// installStepFamilyFilter builds goarch's filter, installs it and proves it
// from the thread's status: "Seccomp: 2" afterwards and, where the kernel
// counts filters (5.9 and newer), one filter more than before (a filter the
// Agent's own unit gave the process already shows "Seccomp: 2").
func installStepFamilyFilter(goarch string, install func([]unix.SockFilter) error, status func() (string, error)) error {
	prog, err := stepFamilyFilter(goarch)
	if err != nil {
		return err
	}
	before, err := status()
	if err != nil {
		return fmt.Errorf("the thread's status: %v", err)
	}
	if err := install(prog); err != nil {
		return fmt.Errorf("seccomp: %v", err)
	}
	after, err := status()
	if err != nil {
		return fmt.Errorf("the thread's status: %v", err)
	}
	if mode := statusField(after, "Seccomp"); mode != "2" {
		return fmt.Errorf("the thread's status says Seccomp: %q after the filter, not 2", mode)
	}
	was, now := statusField(before, "Seccomp_filters"), statusField(after, "Seccomp_filters")
	if was == "" && now == "" {
		return nil
	}
	n, err1 := strconv.Atoi(was)
	m, err2 := strconv.Atoi(now)
	if err1 != nil || err2 != nil || m != n+1 {
		return fmt.Errorf("the thread's status counts %q filters before and %q after, not one more", was, now)
	}
	return nil
}

// statusField is a field's value in a /proc status text, or "".
func statusField(status, name string) string {
	for _, line := range strings.Split(status, "\n") {
		if value, ok := strings.CutPrefix(line, name+":"); ok {
			return strings.TrimSpace(value)
		}
	}
	return ""
}
