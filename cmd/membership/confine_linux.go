package main

import (
	"errors"
	"fmt"
	"net"
	"os"
	"runtime"
	"syscall"
	"unsafe"

	"golang.org/x/sys/unix"
)

// landlockABI is what the kernel can shut off (0: nothing). A test sets it to an older kernel's.
var landlockABI = func() int {
	abi, _, e := unix.Syscall(unix.SYS_LANDLOCK_CREATE_RULESET, 0, 0, unix.LANDLOCK_CREATE_RULESET_VERSION)
	if e != 0 {
		return 0
	}
	return int(abi)
}

// Version 6 (Linux 6.12) is the first that also keeps a process from signalling those outside.
const landlockNeeded = 6

const (
	landlockRead = unix.LANDLOCK_ACCESS_FS_READ_FILE | unix.LANDLOCK_ACCESS_FS_READ_DIR
	landlockOwn  = landlockRead | unix.LANDLOCK_ACCESS_FS_WRITE_FILE | unix.LANDLOCK_ACCESS_FS_TRUNCATE |
		unix.LANDLOCK_ACCESS_FS_MAKE_REG | unix.LANDLOCK_ACCESS_FS_MAKE_DIR |
		unix.LANDLOCK_ACCESS_FS_REMOVE_FILE | unix.LANDLOCK_ACCESS_FS_REMOVE_DIR | unix.LANDLOCK_ACCESS_FS_REFER
	landlockAllFiles = 1<<16 - 1 // every right of version 6: what no rule gives is refused
	landlockNetPort  = 2         // LANDLOCK_RULE_NET_PORT
)

// confine shuts this process off and starts the program's own file in its place with args; it comes
// back only with an error. Left open are: the form's data, reading /etc and the system's shared files
// (certificate authorities, name lookup, time zones), its own file, TCP to the mail server's port, and
// UDP (name lookup). Shut are every other file of the site's account (the signing key, the
// sessions, the website, the program folder) and what other processes show of themselves under /proc,
// where the database password stands; TCP to anything else, the database included; every other kind of
// connection and listening anew, changing any file's mode, owner or attributes, and other processes' limits
// (refuseCalls); and signals to the other processes. A file that is already open, as the form's socket is,
// stays open.
//
// A new start of the file is needed: the kernel shuts off the one thread that asks, and only what that
// thread starts inherits it. Go has more threads than one.
func confine(data string, mailPort uint64, args ...string) error {
	runtime.LockOSThread() // never given back: this thread ends with the new start
	if abi := landlockABI(); abi < landlockNeeded {
		return fmt.Errorf("the kernel's Landlock is version %d, %d is needed", abi, landlockNeeded)
	}
	self, err := os.Executable()
	if err != nil {
		return err
	}
	ruleset := unix.LandlockRulesetAttr{Access_fs: landlockAllFiles,
		Access_net: unix.LANDLOCK_ACCESS_NET_BIND_TCP | unix.LANDLOCK_ACCESS_NET_CONNECT_TCP,
		Scoped:     unix.LANDLOCK_SCOPE_ABSTRACT_UNIX_SOCKET | unix.LANDLOCK_SCOPE_SIGNAL}
	set, _, e := unix.Syscall(unix.SYS_LANDLOCK_CREATE_RULESET, uintptr(unsafe.Pointer(&ruleset)), unsafe.Sizeof(ruleset), 0)
	if e != 0 {
		return e
	}
	unix.CloseOnExec(int(set))
	add := func(kind uintptr, rule unsafe.Pointer) error {
		if _, _, e := unix.Syscall6(unix.SYS_LANDLOCK_ADD_RULE, set, kind, uintptr(rule), 0, 0, 0); e != 0 {
			return e
		}
		return nil
	}
	for _, open := range []struct {
		path     string
		rights   uint64
		optional bool
	}{
		{data, landlockOwn, false},
		{self, unix.LANDLOCK_ACCESS_FS_READ_FILE | unix.LANDLOCK_ACCESS_FS_EXECUTE, false},
		{"/etc", landlockRead, false}, {"/usr/share", landlockRead, true}, {"/run/systemd/resolve", landlockRead, true},
	} {
		fd, err := unix.Open(open.path, unix.O_PATH|unix.O_CLOEXEC, 0)
		if errors.Is(err, unix.ENOENT) && open.optional {
			continue
		}
		if err != nil {
			return err
		}
		rule := unix.LandlockPathBeneathAttr{Allowed_access: open.rights, Parent_fd: int32(fd)}
		err = add(unix.LANDLOCK_RULE_PATH_BENEATH, unsafe.Pointer(&rule))
		_ = unix.Close(fd)
		if err != nil {
			return err
		}
	}
	if mailPort != 0 {
		rule := struct{ access, port uint64 }{unix.LANDLOCK_ACCESS_NET_CONNECT_TCP, mailPort}
		if err := add(landlockNetPort, unsafe.Pointer(&rule)); err != nil {
			return err
		}
	}
	if err := unix.Setrlimit(unix.RLIMIT_DATA, &unix.Rlimit{Cur: formMemory, Max: formMemory}); err != nil {
		return err
	}
	if err := unix.Prctl(unix.PR_SET_NO_NEW_PRIVS, 1, 0, 0, 0); err != nil {
		return err
	}
	if _, _, e := unix.Syscall(unix.SYS_LANDLOCK_RESTRICT_SELF, set, 0, 0); e != 0 {
		return e
	}
	if err := refuseCalls(); err != nil {
		return err
	}
	return syscall.Exec(self, append([]string{self}, args...), os.Environ())
}

// keepOpen gives the number under which the new start of the program finds the listener.
func keepOpen(l net.Listener) (int, error) {
	unixListener, ok := l.(*net.UnixListener)
	if !ok {
		return 0, errors.New("the form answers on a Unix socket only")
	}
	file, err := unixListener.File()
	if err != nil {
		return 0, err
	}
	number, err := unix.Dup(int(file.Fd())) // one that a new start keeps
	_ = file.Close()
	return number, err
}
