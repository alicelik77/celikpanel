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
		case unix.BPF_RET | unix.BPF_K:
			return ins.K
		default:
			t.Fatalf("an instruction %#x", ins.Code)
		}
	}
	t.Fatal("the program ends without an answer")
	return 0
}

// The answers systemd's RestrictAddressFamilies=AF_INET AF_INET6 AF_UNIX
// AF_NETLINK gives (seccomp-util.c: the allowed list, for each ABI systemd
// filters on the architecture, a 64-bit compare on a 64-bit ABI), written out
// here and not taken from the code under test.
var (
	taskFamilies  = map[uint64]bool{unix.AF_UNIX: true, unix.AF_INET: true, unix.AF_INET6: true, unix.AF_NETLINK: true}
	filterRefuses = uint32(unix.SECCOMP_RET_ERRNO | unix.EAFNOSUPPORT)
	filterAllows  = uint32(unix.SECCOMP_RET_ALLOW)
)

// (R4c10) The step's filter is a task's rule: for each ABI systemd filters, a
// socket() of a family outside the list fails with EAFNOSUPPORT, one inside
// is allowed (a 64-bit ABI compares the upper bits too, a 32-bit one the
// lower 32 only); every other call and every call of another ABI is allowed,
// as systemd allows it. A build for another GOARCH has no filter.
func TestTheStepsFilterIsATasksAddressFamilyRule(t *testing.T) {
	type abi struct {
		name         string
		arch, socket uint32
		wide         bool
	}
	for goarch, tc := range map[string]struct {
		filtered []abi
		// others are calls the filter must let through whatever the family.
		others []abi
	}{
		"amd64": {
			filtered: []abi{{"x86-64 socket", unix.AUDIT_ARCH_X86_64, 41, true}, {"x32 socket", unix.AUDIT_ARCH_X86_64, 0x40000000 | 41, false}},
			others: []abi{{"x86-64 socketpair", unix.AUDIT_ARCH_X86_64, 53, true}, {"x86-64 connect", unix.AUDIT_ARCH_X86_64, 42, true},
				{"x32 socketpair", unix.AUDIT_ARCH_X86_64, 0x40000000 | 53, false}, {"i386 socket", unix.AUDIT_ARCH_I386, 359, false},
				{"i386 socketcall", unix.AUDIT_ARCH_I386, 102, false}, {"i386 call 41 (dup)", unix.AUDIT_ARCH_I386, 41, false},
				{"aarch64 call 41", unix.AUDIT_ARCH_AARCH64, 41, true}},
		},
		"arm64": {
			filtered: []abi{{"aarch64 socket", unix.AUDIT_ARCH_AARCH64, 198, true}, {"arm socket", unix.AUDIT_ARCH_ARM, 281, false}},
			others: []abi{{"aarch64 socketpair", unix.AUDIT_ARCH_AARCH64, 199, true}, {"arm socketpair", unix.AUDIT_ARCH_ARM, 288, false},
				{"aarch64 call 41", unix.AUDIT_ARCH_AARCH64, 41, true}, {"x86-64 socket", unix.AUDIT_ARCH_X86_64, 41, true}},
		},
	} {
		prog, err := stepFamilyFilter(goarch)
		if err != nil {
			t.Fatalf("%s: %v", goarch, err)
		}
		for _, a := range tc.filtered {
			for fam := uint64(0); fam <= 64; fam++ {
				want := filterRefuses
				if taskFamilies[fam] {
					want = filterAllows
				}
				if got := runStepFilter(t, prog, a.socket, a.arch, fam); got != want {
					t.Errorf("%s %s family %d: %#x, want %#x", goarch, a.name, fam, got, want)
				}
				// An upper bit: a 64-bit compare refuses it; a 32-bit ABI's
				// compare reads the lower half only.
				want = filterRefuses
				if !a.wide && taskFamilies[fam] {
					want = filterAllows
				}
				for _, high := range []uint64{1 << 32, 0xffffffff << 32} {
					if got := runStepFilter(t, prog, a.socket, a.arch, high|fam); got != want {
						t.Errorf("%s %s family %#x: %#x, want %#x", goarch, a.name, high|fam, got, want)
					}
				}
			}
		}
		for _, a := range tc.others {
			for _, fam := range []uint64{0, unix.AF_UNIX, unix.AF_PACKET, unix.AF_ALG, unix.AF_VSOCK, 1 << 40} {
				if got := runStepFilter(t, prog, a.socket, a.arch, fam); got != filterAllows {
					t.Errorf("%s %s with %#x: %#x, the filter is only for socket()", goarch, a.name, fam, got)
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
