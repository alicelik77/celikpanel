package main

import (
	"fmt"
	"runtime"
	"unsafe"

	"golang.org/x/sys/unix"
)

// Landlock looks at bind() and connect() of plain TCP sockets, and at nothing else on the network. What
// goes past it is refused here by a filter over the system calls themselves (seccomp): MPTCP, which
// reaches any TCP server; Unix sockets, PostgreSQL's among them; listening without bind(); SMC, which
// carries TCP inside; and io_uring, whose requests are no system calls and so pass a filter unseen. All
// of these were open on Linux 7.0 with Landlock alone. Connecting in the first send (MSG_FASTOPEN) that
// kernel refuses itself; older ones may not.
//
// The form opens connections to the mail server and to name servers, and answers on the one socket it
// was given. So it may make TCP and UDP sockets, and never bind or listen.

//
// Landlock does not look either at what is done to a file by its name alone, and the key is this account's
// own file: with another mode or owner the member service refuses to start. So the calls that change a
// file's mode, owner or attributes are refused, whatever the file. And another process of this account can
// be given limits or a place in the queue under which it cannot work: refused too; a process's own limits
// may be set, as Go does.
//
// What stays possible: to see that a file of a known name is there, how large it is and whose, and to set
// its times.

const x32Call = 0x40000000 // amd64: a call in the x32 form, with numbers of its own

var auditArch = map[string]uint32{"amd64": unix.AUDIT_ARCH_X86_64, "arm64": unix.AUDIT_ARCH_AARCH64}

// Where struct seccomp_data keeps the call's number, its architecture and the low half of argument n
// (amd64 and arm64 are little-endian; the kernel reads these arguments as 32 bits).
const callNumber, callArch = 0, 4

func argument(n uint32) uint32 { return 16 + 8*n }

// callFilter answers EPERM to what is named above and lets everything else through.
func callFilter(goarch string) ([]unix.SockFilter, error) {
	arch, ok := auditArch[goarch]
	if !ok {
		return nil, fmt.Errorf("there is no call filter for %s", goarch)
	}
	const (
		load    = unix.BPF_LD | unix.BPF_W | unix.BPF_ABS
		and     = unix.BPF_ALU | unix.BPF_AND | unix.BPF_K
		equal   = unix.BPF_JMP | unix.BPF_JEQ | unix.BPF_K
		atLeast = unix.BPF_JMP | unix.BPF_JGE | unix.BPF_K
		bits    = unix.BPF_JMP | unix.BPF_JSET | unix.BPF_K
		answer  = unix.BPF_RET | unix.BPF_K
		allow   = unix.SECCOMP_RET_ALLOW
		refuse  = unix.SECCOMP_RET_ERRNO | uint32(unix.EPERM)
	)
	op := func(code uint16, k uint32) unix.SockFilter { return unix.SockFilter{Code: code, K: k} }
	// when runs the next n instructions if the test holds, and skips them otherwise.
	when := func(code uint16, k uint32, n uint8) unix.SockFilter {
		return unix.SockFilter{Code: code, K: k, Jf: n}
	}
	// unless skips the next n instructions if the test holds.
	unless := func(code uint16, k uint32, n uint8) unix.SockFilter {
		return unix.SockFilter{Code: code, K: k, Jt: n}
	}
	filter := []unix.SockFilter{
		op(load, callArch), unless(equal, arch, 1), op(answer, refuse),
		op(load, callNumber), when(atLeast, x32Call, 1), op(answer, refuse),
	}
	refused := []uint32{unix.SYS_IO_URING_SETUP, unix.SYS_IO_URING_ENTER, unix.SYS_IO_URING_REGISTER, unix.SYS_BIND, unix.SYS_LISTEN,
		unix.SYS_FCHMOD, unix.SYS_FCHMODAT, unix.SYS_FCHMODAT2, unix.SYS_FCHOWN, unix.SYS_FCHOWNAT, unix.SYS_FILE_SETATTR,
		unix.SYS_SETXATTR, unix.SYS_LSETXATTR, unix.SYS_FSETXATTR, unix.SYS_SETXATTRAT,
		unix.SYS_REMOVEXATTR, unix.SYS_LREMOVEXATTR, unix.SYS_FREMOVEXATTR, unix.SYS_REMOVEXATTRAT,
		unix.SYS_SETPRIORITY, unix.SYS_IOPRIO_SET, unix.SYS_SCHED_SETAFFINITY, unix.SYS_SCHED_SETSCHEDULER,
		unix.SYS_SCHED_SETPARAM, unix.SYS_SCHED_SETATTR}
	if goarch == "amd64" {
		refused = append(refused, 90, 92, 94) // chmod, chown, lchown: arm64 never had them
	}
	for _, call := range refused {
		filter = append(filter, when(equal, call, 1), op(answer, refuse))
	}
	filter = append(filter, when(equal, unix.SYS_PRLIMIT64, 4),
		op(load, argument(0)), unless(equal, 0, 1), op(answer, refuse), op(answer, allow))
	for _, call := range [][2]uint32{{unix.SYS_SENDTO, 3}, {unix.SYS_SENDMSG, 2}, {unix.SYS_SENDMMSG, 3}} {
		filter = append(filter, when(equal, call[0], 4),
			op(load, argument(call[1])), when(bits, unix.MSG_FASTOPEN, 1), op(answer, refuse), op(answer, allow))
	}
	filter = append(filter, when(equal, unix.SYS_SETSOCKOPT, 6),
		op(load, argument(1)), when(equal, unix.SOL_TCP, 3), op(load, argument(2)), when(equal, unix.TCP_ULP, 1), op(answer, refuse),
		op(answer, allow))
	return append(filter, unless(equal, unix.SYS_SOCKET, 1), op(answer, allow),
		op(load, argument(0)), unless(equal, unix.AF_INET, 2), unless(equal, unix.AF_INET6, 1), op(answer, refuse),
		op(load, argument(1)), op(and, 0xf), // the rest of the type are flags
		when(equal, unix.SOCK_STREAM, 5),
		op(load, argument(2)), unless(equal, 0, 1), when(equal, unix.IPPROTO_TCP, 1), op(answer, allow), op(answer, refuse),
		when(equal, unix.SOCK_DGRAM, 4),
		op(load, argument(2)), unless(equal, 0, 1), when(equal, unix.IPPROTO_UDP, 1), op(answer, allow),
		op(answer, refuse)), nil
}

// refuseCalls puts the filter on this thread and what it starts, for good.
func refuseCalls() error {
	filter, err := callFilter(runtime.GOARCH)
	if err != nil {
		return err
	}
	program := unix.SockFprog{Len: uint16(len(filter)), Filter: &filter[0]}
	if _, _, e := unix.Syscall(unix.SYS_SECCOMP, unix.SECCOMP_SET_MODE_FILTER, 0, uintptr(unsafe.Pointer(&program))); e != 0 {
		return fmt.Errorf("the call filter: %w", e)
	}
	return nil
}

// callsRefused says whether the filter is in place, by trying.
func callsRefused() bool {
	for _, try := range [][3]int{{unix.AF_UNIX, unix.SOCK_STREAM, 0}, {unix.AF_INET, unix.SOCK_STREAM, unix.IPPROTO_MPTCP}} {
		fd, err := unix.Socket(try[0], try[1]|unix.SOCK_CLOEXEC, try[2])
		if err == nil {
			_ = unix.Close(fd)
		}
		if err != unix.EPERM {
			return false
		}
	}
	return unix.Fchmod(-1, 0) == unix.EPERM // without the filter: no such file
}
