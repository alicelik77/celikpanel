//go:build linux

package sandboxbind

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"testing"

	"golang.org/x/sys/unix"
)

// runStepFilter runs a program of the instructions stepFamilyFilter writes on
// one struct seccomp_data (little-endian) and gives its answer.
func runStepFilter(t *testing.T, prog []unix.SockFilter, nr, arch uint32, arg0 uint64) uint32 {
	t.Helper()
	data := make([]byte, 64)
	binary.LittleEndian.PutUint32(data[0:], nr)
	binary.LittleEndian.PutUint32(data[4:], arch)
	binary.LittleEndian.PutUint64(data[16:], arg0)
	var a uint32
	for pc := 0; pc < len(prog); pc++ {
		ins := prog[pc]
		switch ins.Code {
		case unix.BPF_LD | unix.BPF_W | unix.BPF_ABS:
			if ins.K%4 != 0 || int(ins.K)+4 > len(data) {
				t.Fatalf("a load at %d", ins.K)
			}
			a = binary.LittleEndian.Uint32(data[ins.K:])
		case unix.BPF_JMP | unix.BPF_JEQ | unix.BPF_K:
			if a == ins.K {
				pc += int(ins.Jt)
			} else {
				pc += int(ins.Jf)
			}
		case unix.BPF_JMP | unix.BPF_JGE | unix.BPF_K:
			if a >= ins.K {
				pc += int(ins.Jt)
			} else {
				pc += int(ins.Jf)
			}
		case unix.BPF_RET | unix.BPF_K:
			return ins.K
		default:
			t.Fatalf("an instruction %#x", ins.Code)
		}
	}
	t.Fatal("the program ends without an answer")
	return 0
}

// The answers a unit with the product's task lines gives, written out here and
// not taken from the code under test: RestrictAddressFamilies=AF_INET
// AF_INET6 AF_UNIX AF_NETLINK (seccomp-util.c: the allowed list, a 64-bit
// compare on a 64-bit ABI) and SystemCallArchitectures=native (R4c12, measured
// on systemd 257 with libseccomp 2.6 on amd64: a 32-bit x86 call of any kind,
// getpid through int $0x80, socket 359 and socketcall 102 among them, and an
// x32 call of any number end the calling thread with SIGSYS, a second thread
// of the same process running on; the native numbers -1 and 0x3fffffff give
// ENOSYS as without a filter, 0x80000027 ends the thread as an x32 number).
var (
	taskFamilies  = map[uint64]bool{unix.AF_UNIX: true, unix.AF_INET: true, unix.AF_INET6: true, unix.AF_NETLINK: true}
	filterRefuses = uint32(0x00050000 | 97) // SECCOMP_RET_ERRNO | EAFNOSUPPORT
	filterAllows  = uint32(0x7fff0000)      // SECCOMP_RET_ALLOW
	filterKills   = uint32(0x00000000)      // SECCOMP_RET_KILL_THREAD: SIGSYS for the calling thread
)

// (R4c10, R4c12) The step's filter is a task's two rules: a call in any form
// but the server's own ends its thread; of the native calls, a socket() of a
// family outside the list fails with EAFNOSUPPORT (the whole 64-bit argument
// compared), one inside is allowed, and every other call is allowed. A build
// for another GOARCH has no filter.
func TestTheStepsFilterIsATasksAddressFamilyRule(t *testing.T) {
	type call struct {
		name     string
		arch, nr uint32
	}
	for goarch, tc := range map[string]struct {
		socket call
		// others are calls the filter must let through whatever the argument.
		others []call
		// foreign are calls in another form: the thread ends.
		foreign []call
	}{
		"amd64": {
			socket: call{"x86-64 socket", unix.AUDIT_ARCH_X86_64, 41},
			others: []call{{"x86-64 socketpair", unix.AUDIT_ARCH_X86_64, 53}, {"x86-64 connect", unix.AUDIT_ARCH_X86_64, 42},
				{"x86-64 getpid", unix.AUDIT_ARCH_X86_64, 39}, {"x86-64 call 0", unix.AUDIT_ARCH_X86_64, 0},
				{"x86-64 number 0x3fffffff", unix.AUDIT_ARCH_X86_64, 0x3fffffff}, {"x86-64 number -1", unix.AUDIT_ARCH_X86_64, 0xffffffff}},
			foreign: []call{{"x32 socket", unix.AUDIT_ARCH_X86_64, 0x40000029}, {"x32 socketpair", unix.AUDIT_ARCH_X86_64, 0x40000035},
				{"x32 getpid", unix.AUDIT_ARCH_X86_64, 0x40000027}, {"x32 call 0", unix.AUDIT_ARCH_X86_64, 0x40000000},
				{"x32 number 0x40000200", unix.AUDIT_ARCH_X86_64, 0x40000200}, {"x32 number 0x7fffffff", unix.AUDIT_ARCH_X86_64, 0x7fffffff},
				{"x86-64 number 0x80000027", unix.AUDIT_ARCH_X86_64, 0x80000027}, {"x86-64 number 0xfffffffe", unix.AUDIT_ARCH_X86_64, 0xfffffffe},
				{"i386 getpid", unix.AUDIT_ARCH_I386, 20}, {"i386 socket", unix.AUDIT_ARCH_I386, 359},
				{"i386 socketcall", unix.AUDIT_ARCH_I386, 102}, {"i386 call 41 (dup)", unix.AUDIT_ARCH_I386, 41},
				{"i386 number -1", unix.AUDIT_ARCH_I386, 0xffffffff}, {"aarch64 call 41", unix.AUDIT_ARCH_AARCH64, 41},
				{"no architecture", 0, 41}},
		},
		"arm64": {
			socket: call{"aarch64 socket", unix.AUDIT_ARCH_AARCH64, 198},
			others: []call{{"aarch64 socketpair", unix.AUDIT_ARCH_AARCH64, 199}, {"aarch64 call 41", unix.AUDIT_ARCH_AARCH64, 41},
				{"aarch64 getpid", unix.AUDIT_ARCH_AARCH64, 172}, {"aarch64 number -1", unix.AUDIT_ARCH_AARCH64, 0xffffffff}},
			foreign: []call{{"arm socket", unix.AUDIT_ARCH_ARM, 281}, {"arm socketpair", unix.AUDIT_ARCH_ARM, 288},
				{"arm getpid", unix.AUDIT_ARCH_ARM, 20}, {"x86-64 socket", unix.AUDIT_ARCH_X86_64, 41}, {"i386 socket", unix.AUDIT_ARCH_I386, 359}},
		},
	} {
		prog, err := stepFamilyFilter(goarch)
		if err != nil {
			t.Fatalf("%s: %v", goarch, err)
		}
		a := tc.socket
		for fam := uint64(0); fam <= 64; fam++ {
			want := filterRefuses
			if taskFamilies[fam] {
				want = filterAllows
			}
			if got := runStepFilter(t, prog, a.nr, a.arch, fam); got != want {
				t.Errorf("%s %s family %d: %#x, want %#x", goarch, a.name, fam, got, want)
			}
			// An upper bit: the 64-bit compare refuses it.
			for _, high := range []uint64{1 << 32, 0xffffffff << 32} {
				if got := runStepFilter(t, prog, a.nr, a.arch, high|fam); got != filterRefuses {
					t.Errorf("%s %s family %#x: %#x, want %#x", goarch, a.name, high|fam, got, filterRefuses)
				}
			}
		}
		for _, a := range tc.others {
			for _, fam := range []uint64{0, unix.AF_UNIX, unix.AF_PACKET, unix.AF_ALG, unix.AF_VSOCK, 1 << 40} {
				if got := runStepFilter(t, prog, a.nr, a.arch, fam); got != filterAllows {
					t.Errorf("%s %s with %#x: %#x, the filter is only for socket()", goarch, a.name, fam, got)
				}
			}
		}
		for _, a := range tc.foreign {
			for _, fam := range []uint64{0, unix.AF_UNIX, unix.AF_INET, unix.AF_ALG, unix.AF_VSOCK} {
				if got := runStepFilter(t, prog, a.nr, a.arch, fam); got != filterKills {
					t.Errorf("%s %s with %#x: %#x, want the thread ended (%#x) as SystemCallArchitectures=native ends it", goarch, a.name, fam, got, filterKills)
				}
			}
		}
	}
	for _, goarch := range []string{"386", "arm", "riscv64", "ppc64le", "s390x", ""} {
		if _, err := stepFamilyFilter(goarch); err == nil {
			t.Errorf("%q: a build without a filter of its own was given one", goarch)
		}
	}
	// The one list is a task's, by number.
	got, err := stepAddressFamilies()
	if err != nil || len(got) != len(taskFamilies) {
		t.Fatalf("%v %v", got, err)
	}
	for _, n := range got {
		if !taskFamilies[uint64(n)] {
			t.Errorf("family %d is no task's", n)
		}
	}
}

// (R4c10) The filter is proved from the thread's status: Seccomp 2 and one
// filter more than before; a filter that did not land, a status that does not
// say so and a build without a filter are refusals, and nothing is installed
// for the last.
func TestTheStepsFilterIsReadBack(t *testing.T) {
	status := func(texts ...string) func() (string, error) {
		return func() (string, error) {
			s := texts[0]
			if len(texts) > 1 {
				texts = texts[1:]
			}
			return s, nil
		}
	}
	installs := 0
	install := func([]unix.SockFilter) error { installs++; return nil }
	for name, tc := range map[string]struct {
		goarch  string
		install func([]unix.SockFilter) error
		status  func() (string, error)
		ok      bool
	}{
		"landed":                           {"amd64", install, status("Seccomp:\t0\nSeccomp_filters:\t0\n", "Seccomp:\t2\nSeccomp_filters:\t1\n"), true},
		"landed on a filtered agent":       {"amd64", install, status("Seccomp:\t2\nSeccomp_filters:\t3\n", "Seccomp:\t2\nSeccomp_filters:\t4\n"), true},
		"a kernel without the count":       {"arm64", install, status("Seccomp:\t0\n", "Seccomp:\t2\n"), true},
		"did not land":                     {"amd64", install, status("Seccomp:\t0\nSeccomp_filters:\t0\n"), false},
		"did not land on a filtered agent": {"amd64", install, status("Seccomp:\t2\nSeccomp_filters:\t3\n"), false},
		"no mode after":                    {"amd64", install, status("Seccomp:\t0\n", "Name:\tx\n"), false},
		"the count lost":                   {"amd64", install, status("Seccomp:\t0\nSeccomp_filters:\t0\n", "Seccomp:\t2\n"), false},
		"filterRefuses by the kernel":      {"amd64", func([]unix.SockFilter) error { return unix.EINVAL }, status("Seccomp:\t0\n", "Seccomp:\t2\n"), false},
		"status unreadable":                {"amd64", install, func() (string, error) { return "", errors.New("no /proc") }, false},
	} {
		if err := installStepFamilyFilter(tc.goarch, tc.install, tc.status); (err == nil) != tc.ok {
			t.Errorf("%s: %v", name, err)
		}
	}
	before := installs
	if err := installStepFamilyFilter("riscv64", install, status("Seccomp:\t0\n", "Seccomp:\t2\n")); err == nil || installs != before {
		t.Errorf("a build without a filter: %v, %d installs", err, installs-before)
	}
}

// stepFamilyProbeWord makes this test binary, started as a command, the
// family probe: socket(family, SOCK_DGRAM, 0) for each family 0 to 46 and
// for AF_UNIX with an upper bit set, then its own status lines.
const stepFamilyProbeWord = "r4c10-family-probe"

func stepFamilyProbe(w io.Writer) int {
	try := func(family uintptr) string {
		fd, _, errno := unix.RawSyscall(unix.SYS_SOCKET, family, unix.SOCK_DGRAM, 0)
		if errno != 0 {
			return unix.ErrnoName(errno)
		}
		_ = unix.Close(int(fd))
		return "ok"
	}
	for family := 0; family <= 46; family++ {
		fmt.Fprintf(w, "family %d %s\n", family, try(uintptr(family)))
	}
	var high uint64 = 1 << 32
	fmt.Fprintf(w, "family high|1 %s\n", try(uintptr(high|unix.AF_UNIX)))
	raw, _ := os.ReadFile("/proc/self/status")
	for _, name := range []string{"NoNewPrivs", "Seccomp"} {
		fmt.Fprintf(w, "%s %s\n", name, statusField(string(raw), name))
	}
	return 0
}

// (R4c10, kernel) The step's command opens no socket of a family outside a
// task's list (EAFNOSUPPORT, as in a task: AF_PACKET, AF_ALG and AF_VSOCK
// among them), and every family of the list exactly as the same account
// outside the step; NoNewPrivs and Seccomp read 1 and 2 in its own status.
func TestRunAsSiteGivesATasksAddressFamilies(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("needs root: it mounts, enters a mount namespace and runs a process as another uid (CI runs as an ordinary account)")
	}
	base := t.TempDir()
	mountOrFail(t, "r4c10", base, "tmpfs", 0)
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
	outside := exec.Command(probe, stepFamilyProbeWord)
	outside.SysProcAttr = &syscall.SysProcAttr{Credential: &syscall.Credential{Uid: runAsSiteTestUID, Gid: runAsSiteTestUID, Groups: []uint32{}}}
	plain, err := outside.Output()
	if err != nil {
		t.Fatalf("the probe outside the step: %v", err)
	}
	view := testStepView(t, base)
	inside, err := runAsSiteCmd(t, nil, view, runAsSiteTestUID, nil, probe, stepFamilyProbeWord).CombinedOutput()
	if err != nil {
		t.Fatalf("the step: %v\n%s", err, inside)
	}
	was := strings.Split(strings.TrimSpace(string(plain)), "\n")
	got := strings.Split(strings.TrimSpace(string(inside)), "\n")
	if len(got) != len(was) || len(got) != 50 {
		t.Fatalf("the probe's lines:\n%s\noutside:\n%s", inside, plain)
	}
	differs := 0
	for i := 0; i <= 46; i++ {
		want := was[i]
		if !taskFamilies[uint64(i)] {
			want = "family " + strconv.Itoa(i) + " EAFNOSUPPORT"
		}
		if got[i] != want {
			t.Errorf("in the step %q, want %q (outside %q)", got[i], want, was[i])
		}
		if got[i] != was[i] {
			differs++
		}
	}
	if got[16] != "family 16 ok" || got[1] != "family 1 ok" {
		t.Errorf("a local or netlink socket: %q %q", got[1], got[16])
	}
	if was[17] == "family 17 EAFNOSUPPORT" || differs == 0 {
		t.Errorf("outside the step AF_PACKET says %q: the probe cannot tell the filter from the kernel", was[17])
	}
	if got[47] != "family high|1 EAFNOSUPPORT" || got[48] != "NoNewPrivs 1" || got[49] != "Seccomp 2" {
		t.Errorf("%q", got[47:])
	}
}

// tinyELF is a static x86 program of one loaded segment holding code: a
// 32-bit x86 one (class32) or an x86-64 one. Made here, so the kernel test
// needs no compiler and no 32-bit libraries.
func tinyELF(class32 bool, code []byte) []byte {
	le := binary.LittleEndian
	if class32 {
		const base, hdr = 0x08048000, 52 + 32
		b := make([]byte, hdr+len(code))
		copy(b, []byte{0x7f, 'E', 'L', 'F', 1, 1, 1})
		le.PutUint16(b[16:], 2) // ET_EXEC
		le.PutUint16(b[18:], 3) // EM_386
		le.PutUint32(b[20:], 1)
		le.PutUint32(b[24:], base+hdr)
		le.PutUint32(b[28:], 52)
		le.PutUint16(b[40:], 52)
		le.PutUint16(b[42:], 32)
		le.PutUint16(b[44:], 1)
		ph := b[52:]
		le.PutUint32(ph[0:], 1) // PT_LOAD
		le.PutUint32(ph[8:], base)
		le.PutUint32(ph[12:], base)
		le.PutUint32(ph[16:], uint32(len(b)))
		le.PutUint32(ph[20:], uint32(len(b)))
		le.PutUint32(ph[24:], 5) // read and execute
		le.PutUint32(ph[28:], 0x1000)
		copy(b[hdr:], code)
		return b
	}
	const base, hdr = 0x400000, 64 + 56
	b := make([]byte, hdr+len(code))
	copy(b, []byte{0x7f, 'E', 'L', 'F', 2, 1, 1})
	le.PutUint16(b[16:], 2)  // ET_EXEC
	le.PutUint16(b[18:], 62) // EM_X86_64
	le.PutUint32(b[20:], 1)
	le.PutUint64(b[24:], base+hdr)
	le.PutUint64(b[32:], 64)
	le.PutUint16(b[52:], 64)
	le.PutUint16(b[54:], 56)
	le.PutUint16(b[56:], 1)
	ph := b[64:]
	le.PutUint32(ph[0:], 1) // PT_LOAD
	le.PutUint32(ph[4:], 5) // read and execute
	le.PutUint64(ph[16:], base)
	le.PutUint64(ph[24:], base)
	le.PutUint64(ph[32:], uint64(len(b)))
	le.PutUint64(ph[40:], uint64(len(b)))
	le.PutUint64(ph[48:], 0x1000)
	copy(b[hdr:], code)
	return b
}

// The x86 programs of the kernel test: each makes one call, then exits with
// status 42 (whatever the call answered).
var (
	// mov eax,39 (getpid); syscall; mov edi,42; mov eax,60 (exit); syscall
	elfNativeGetpid = []byte{0xb8, 0x27, 0, 0, 0, 0x0f, 0x05, 0xbf, 0x2a, 0, 0, 0, 0xb8, 0x3c, 0, 0, 0, 0x0f, 0x05}
	// mov eax,0x40000027 (x32 getpid); syscall; exit 42 as above
	elfX32Getpid = []byte{0xb8, 0x27, 0, 0, 0x40, 0x0f, 0x05, 0xbf, 0x2a, 0, 0, 0, 0xb8, 0x3c, 0, 0, 0, 0x0f, 0x05}
	// mov eax,20 (i386 getpid); int 0x80; exit 42 as above (a 64-bit program)
	elfInt80Getpid = []byte{0xb8, 0x14, 0, 0, 0, 0xcd, 0x80, 0xbf, 0x2a, 0, 0, 0, 0xb8, 0x3c, 0, 0, 0, 0x0f, 0x05}
	// a 32-bit program: mov eax,20; int 0x80; mov eax,1 (exit); mov ebx,42; int 0x80
	elf32Getpid = []byte{0xb8, 0x14, 0, 0, 0, 0xcd, 0x80, 0xb8, 1, 0, 0, 0, 0xbb, 0x2a, 0, 0, 0, 0xcd, 0x80}
)

// (R4c12, kernel) The step's command ends a call in a form other than the
// server's own as a task's unit with SystemCallArchitectures=native does
// (measured: status=31/SYS): a 64-bit program's 32-bit x86 call (int $0x80),
// its x32 call and a 32-bit program are killed by SIGSYS at their first
// call; a 64-bit program's own call runs as outside the step.
func TestRunAsSiteEndsACallInAnotherForm(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("needs root: it mounts, enters a mount namespace and runs a process as another uid (CI runs as an ordinary account)")
	}
	if runtime.GOARCH != "amd64" {
		t.Skip("the programs are x86 code")
	}
	base := t.TempDir()
	mountOrFail(t, "r4c12", base, "tmpfs", 0)
	t.Cleanup(func() { _ = unix.Unmount(base, unix.MNT_DETACH) })
	for _, d := range []string{base, filepath.Dir(base)} {
		if err := os.Chmod(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	view := testStepView(t, base)
	for _, p := range []struct {
		name    string
		class32 bool
		code    []byte
		killed  bool
	}{
		{"native", false, elfNativeGetpid, false},
		{"x32", false, elfX32Getpid, true},
		{"int80", false, elfInt80Getpid, true},
		{"elf32", true, elf32Getpid, true},
	} {
		path := base + "/call-" + p.name
		if err := os.WriteFile(path, tinyELF(p.class32, p.code), 0o755); err != nil {
			t.Fatal(err)
		}
		outside := exec.Command(path)
		outside.SysProcAttr = &syscall.SysProcAttr{Credential: &syscall.Credential{Uid: runAsSiteTestUID, Gid: runAsSiteTestUID, Groups: []uint32{}}}
		err := outside.Run()
		if outside.ProcessState == nil || outside.ProcessState.ExitCode() != 42 {
			if p.killed {
				// A kernel without the 32-bit x86 calls has nothing to end.
				t.Logf("%s outside the step: %v; this kernel does not run it, nothing to compare", p.name, err)
				continue
			}
			t.Fatalf("%s outside the step: %v", p.name, err)
		}
		out, err := runAsSiteCmd(t, nil, view, runAsSiteTestUID, nil, path).CombinedOutput()
		st, _ := exitStatus(err)
		if p.killed {
			if !st.Signaled() || st.Signal() != syscall.SIGSYS {
				t.Errorf("%s in the step: %v %s, want SIGSYS as in a task", p.name, err, out)
			}
			continue
		}
		if err == nil || st.Signaled() || st.ExitStatus() != 42 {
			t.Errorf("%s in the step: %v %s, want exit status 42 as outside", p.name, err, out)
		}
	}
}

// exitStatus is the wait status in an *exec.ExitError.
func exitStatus(err error) (syscall.WaitStatus, bool) {
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		if st, ok := exit.Sys().(syscall.WaitStatus); ok {
			return st, true
		}
	}
	return 0, false
}
