//go:build linux

package sandboxbind

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"golang.org/x/sys/unix"

	"github.com/alicelik/celikpanel/internal/sitesandbox"
)

// The account view's repair in a running unit (R7, 17 December 2026;
// cmd/agent/site_account_view_repair.go, docs/SITE-SANDBOX.md §2.4).
//
// A unit that runs a site's code binds its account's filtered files over
// /etc/passwd and /etc/group (sitesandbox.AccountViewLine), and the run-as-site
// step binds the same files in its own namespace (runassite_view_linux.go). A
// bind on a single file sits on that file's directory entry: when /etc/passwd
// or /etc/group is replaced by rename (useradd, userdel, usermod, groupadd, a
// package that adds a system user, chsh, chfn), the kernel detaches the mounts
// on the replaced entry in every mount namespace, and the unit's processes
// read the real file from then on. A Process puts the account's current file
// back in place inside that process's own mount namespace, read-only, without
// a restart:
//
//  1. the source is opened on the host without following a link and checked
//     (a regular file root owns and only root can change, below the account
//     views' root) and cloned as a detached mount (open_tree), made read-only,
//     without set-uid, devices or programs before it is attached anywhere
//     (mount_setattr);
//  2. a goroutine locks itself to its thread, gives that thread a file-system
//     state of its own (unshare CLONE_FS: Go's threads share one, and setns
//     into a mount namespace refuses a shared one), enters the process's
//     mount namespace and moves the detached mount onto the target, without
//     following a link at the target. Once it changed anything the thread is
//     never unlocked, so the Go runtime ends it with the goroutine: no other
//     goroutine ever runs in that namespace. The process's main thread is
//     never used (the runtime would keep it, and /proc/self is the main
//     thread's): a goroutine that lands there holds it, unchanged, while a
//     second goroutine makes the move on another thread (onThreadOfItsOwn);
//  3. the mount is read back from the process's own mountinfo, and the target
//     seen through the process's root is the very file that was checked.
//
// The process is held by its /proc folder, opened once: if it ends and its
// number is given to another process, every read through the folder fails
// (ESRCH) instead of reading the newcomer.

// accountFileTargets are the only two targets a repair binds an account file
// over (a hidden file may be any file the unit hides);
// accountFileSourceRoot is where every source lies (a seam for the tests).
var (
	accountFileTargets    = map[string]bool{"/etc/passwd": true, "/etc/group": true}
	accountFileSourceRoot = sitesandbox.AccountViewRoot
)

// Process is one running process, held by its /proc folder.
type Process struct {
	PID int
	dir int
}

// OpenProcess holds pid's /proc folder.
func OpenProcess(pid int) (*Process, error) {
	if pid <= 1 {
		return nil, fmt.Errorf("process %d is not a site's", pid)
	}
	fd, err := unix.Open("/proc/"+strconv.Itoa(pid), unix.O_RDONLY|unix.O_DIRECTORY|unix.O_CLOEXEC, 0)
	if errors.Is(err, unix.ENOENT) || errors.Is(err, unix.ESRCH) {
		return nil, ErrProcessEnded
	}
	if err != nil {
		return nil, fmt.Errorf("/proc/%d: %v", pid, err)
	}
	return &Process{PID: pid, dir: fd}, nil
}

// Close lets the folder go.
func (p *Process) Close() {
	if p != nil && p.dir >= 0 {
		unix.Close(p.dir)
		p.dir = -1
	}
}

// read reads one file of the process's /proc folder (at most 4 MiB).
func (p *Process) read(name string) ([]byte, error) {
	fd, err := unix.Openat(p.dir, name, unix.O_RDONLY|unix.O_CLOEXEC, 0)
	if err != nil {
		if errors.Is(err, unix.ESRCH) || errors.Is(err, unix.ENOENT) {
			return nil, ErrProcessEnded
		}
		// The kernel answers EINVAL for the mount table of a process that has
		// already let its namespaces go on its way out (measured with short
		// units ending during a pass).
		if name == "mountinfo" && errors.Is(err, unix.EINVAL) {
			return nil, ErrProcessEnded
		}
		return nil, fmt.Errorf("/proc/%d/%s: %v", p.PID, name, err)
	}
	f := os.NewFile(uintptr(fd), name)
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, 4<<20))
	if err != nil {
		if errors.Is(err, unix.ESRCH) || (name == "mountinfo" && errors.Is(err, unix.EINVAL)) {
			return nil, ErrProcessEnded
		}
		return nil, fmt.Errorf("/proc/%d/%s: %v", p.PID, name, err)
	}
	return raw, nil
}

// ControlGroup is the process's cgroup (v2: the path after "0::"; on v1, the
// systemd hierarchy's).
func (p *Process) ControlGroup() (string, error) {
	raw, err := p.read("cgroup")
	if err != nil {
		return "", err
	}
	var v1 string
	for _, line := range strings.Split(string(raw), "\n") {
		if rest, ok := strings.CutPrefix(line, "0::"); ok {
			return rest, nil
		}
		if _, rest, ok := strings.Cut(line, ":name=systemd:"); ok {
			v1 = rest
		}
	}
	if v1 != "" {
		return v1, nil
	}
	return "", fmt.Errorf("/proc/%d/cgroup names no control group", p.PID)
}

// MountTable is the process's mount table.
func (p *Process) MountTable() ([]MountLine, error) {
	raw, err := p.read("mountinfo")
	if err != nil {
		return nil, err
	}
	return ParseMountLines(string(raw)), nil
}

// UID is the process's real user id.
func (p *Process) UID() (int, error) {
	raw, err := p.read("status")
	if err != nil {
		return -1, err
	}
	for _, line := range strings.Split(string(raw), "\n") {
		if rest, ok := strings.CutPrefix(line, "Uid:"); ok {
			f := strings.Fields(rest)
			if len(f) > 0 {
				return strconv.Atoi(f[0])
			}
		}
	}
	return -1, fmt.Errorf("/proc/%d/status names no uid", p.PID)
}

// MountNamespace is the inode of the process's mount namespace.
func (p *Process) MountNamespace() (uint64, error) {
	var st unix.Stat_t
	if err := unix.Fstatat(p.dir, "ns/mnt", &st, 0); err != nil {
		if errors.Is(err, unix.ESRCH) || errors.Is(err, unix.ENOENT) {
			return 0, ErrProcessEnded
		}
		return 0, err
	}
	return st.Ino, nil
}

// accountFileSource is one checked source: its detached read-only clone and
// its identity on the host.
type accountFileSource struct {
	bind     sitesandbox.StepBind
	tree     int
	dev, ino uint64
}

// openAccountFileSource checks a source and clones it as a detached mount,
// read-only, nosuid, nodev, noexec.
func openAccountFileSource(b sitesandbox.StepBind) (accountFileSource, error) {
	hide := b.Source == HiddenFileNode
	switch {
	case hide && (!filepath.IsAbs(b.Target) || filepath.Clean(b.Target) != b.Target || b.Target == "/"):
		return accountFileSource{}, fmt.Errorf("%s cannot be hidden", b.Target)
	case !hide && (!accountFileTargets[b.Target] || !strings.HasPrefix(b.Source, accountFileSourceRoot+"/") || strings.Contains(b.Source, "/../")):
		return accountFileSource{}, fmt.Errorf("%s over %s is not an account file's bind", b.Source, b.Target)
	}
	fd, err := unix.Open(b.Source, unix.O_RDONLY|unix.O_NOFOLLOW|unix.O_CLOEXEC|unix.O_NONBLOCK, 0)
	if err != nil {
		return accountFileSource{}, fmt.Errorf("%s: %v", b.Source, err)
	}
	defer unix.Close(fd)
	var st unix.Stat_t
	if err := unix.Fstat(fd, &st); err != nil {
		return accountFileSource{}, fmt.Errorf("%s: %v", b.Source, err)
	}
	if st.Mode&unix.S_IFMT != unix.S_IFREG || st.Uid != 0 || st.Mode&0o022 != 0 {
		return accountFileSource{}, fmt.Errorf("%s is not a file only root can change", b.Source)
	}
	if hide && st.Mode&0o7777 != 0 {
		return accountFileSource{}, fmt.Errorf("%s is not a node of mode 0", b.Source)
	}
	tree, err := unix.OpenTree(fd, "", unix.OPEN_TREE_CLONE|unix.OPEN_TREE_CLOEXEC|unix.AT_EMPTY_PATH)
	if err != nil {
		return accountFileSource{}, fmt.Errorf("open_tree %s: %v", b.Source, err)
	}
	attrs := unix.MountAttr{Attr_set: unix.MOUNT_ATTR_RDONLY | unix.MOUNT_ATTR_NOSUID | unix.MOUNT_ATTR_NODEV | unix.MOUNT_ATTR_NOEXEC}
	if err := unix.MountSetattr(tree, "", unix.AT_EMPTY_PATH, &attrs); err != nil {
		unix.Close(tree)
		return accountFileSource{}, fmt.Errorf("mount_setattr %s: %v", b.Source, err)
	}
	return accountFileSource{bind: b, tree: tree, dev: uint64(st.Dev), ino: uint64(st.Ino)}, nil
}

// Rebind binds each source over its target in the process's mount namespace
// (read-only) and reads the result back. An account file goes only over
// /etc/passwd or /etc/group and only from below sitesandbox.AccountViewRoot;
// a hidden file gets only HiddenFileNode.
func (p *Process) Rebind(binds []sitesandbox.StepBind) error {
	if len(binds) == 0 {
		return nil
	}
	var sources []accountFileSource
	defer func() {
		for _, s := range sources {
			unix.Close(s.tree)
		}
	}()
	for _, b := range binds {
		s, err := openAccountFileSource(b)
		if err != nil {
			return err
		}
		sources = append(sources, s)
	}
	ns, err := unix.Openat(p.dir, "ns/mnt", unix.O_RDONLY|unix.O_CLOEXEC, 0)
	if err != nil {
		if errors.Is(err, unix.ESRCH) || errors.Is(err, unix.ENOENT) {
			return ErrProcessEnded
		}
		return fmt.Errorf("the mount namespace of process %d: %v", p.PID, err)
	}
	defer unix.Close(ns)
	if err := ownUserNamespace(ns); err != nil {
		return err
	}
	if err := onThreadOfItsOwn(func() error { return moveAccountFiles(ns, sources) }); err != nil {
		return err
	}
	return p.checkAccountFiles(sources)
}

// ErrForeignUserNamespace: the process's mount namespace belongs to a user
// namespace other than the Agent's. A site's units hold no capability, so
// only a namespace the site's own code made (a scheduled task or a step's
// command may) is owned so; its mounts are the site's to make, among them a
// file system that never answers, and it could undo a repair there. It is
// never entered.
var ErrForeignUserNamespace = errors.New("the process runs in a mount namespace of a user namespace of its own; it is not entered")

// nsGetUserNS is NS_GET_USERNS (linux/nsfs.h): the owning user namespace of
// a namespace file.
const nsGetUserNS = 0xb701

// ownUserNamespace checks that the mount namespace ns belongs to the
// Agent's own user namespace, asked of the namespace itself (no race with
// the process changing).
func ownUserNamespace(ns int) error {
	ufd, err := unix.IoctlRetInt(ns, nsGetUserNS)
	if err != nil {
		return fmt.Errorf("the owner of the mount namespace: %v", err)
	}
	defer unix.Close(ufd)
	var owner, self unix.Stat_t
	if err := unix.Fstat(ufd, &owner); err != nil {
		return fmt.Errorf("the owner of the mount namespace: %v", err)
	}
	if err := unix.Stat("/proc/self/ns/user", &self); err != nil {
		return fmt.Errorf("the Agent's own user namespace: %v", err)
	}
	if owner.Dev != self.Dev || owner.Ino != self.Ino {
		return ErrForeignUserNamespace
	}
	return nil
}

// onThreadOfItsOwn runs f on a thread locked to it that the Go runtime ends
// afterwards (a goroutine that exits locked ends its thread), never on the
// process's main thread: the runtime cannot end that one and would keep it,
// changed, for good, and /proc/self (the Agent's own mount table and
// namespace) is the main thread's. A goroutine that lands on the main thread
// keeps it locked while a second goroutine runs f, so the runtime has to give
// that one another thread, then lets the main thread go unchanged.
func onThreadOfItsOwn(f func() error) error {
	done := make(chan error, 1)
	go func() {
		runtime.LockOSThread()
		if unix.Gettid() != unix.Getpid() {
			done <- f()
			return // locked: the runtime ends this thread
		}
		inner := make(chan error, 1)
		go func() {
			runtime.LockOSThread()
			if unix.Gettid() == unix.Getpid() {
				// Cannot happen while the outer goroutine holds it.
				runtime.UnlockOSThread()
				inner <- errors.New("no thread other than the process's main thread")
				return
			}
			inner <- f()
		}()
		err := <-inner
		runtime.UnlockOSThread() // the main thread, unchanged
		done <- err
	}()
	return <-done
}

// moveAccountFiles runs on its own locked thread.
func moveAccountFiles(ns int, sources []accountFileSource) error {
	if err := unix.Unshare(unix.CLONE_FS); err != nil {
		return fmt.Errorf("a file-system state of its own: %v", err)
	}
	if err := unix.Setns(ns, unix.CLONE_NEWNS); err != nil {
		return fmt.Errorf("enter the mount namespace: %v", err)
	}
	for _, s := range sources {
		var st unix.Stat_t
		if err := unix.Lstat(s.bind.Target, &st); err != nil {
			return fmt.Errorf("%s in the unit: %v", s.bind.Target, err)
		}
		if st.Mode&unix.S_IFMT != unix.S_IFREG {
			return fmt.Errorf("%s in the unit is not a file", s.bind.Target)
		}
		// No MOVE_MOUNT_T_SYMLINKS: a link at the target is not followed.
		if err := unix.MoveMount(s.tree, "", unix.AT_FDCWD, s.bind.Target, unix.MOVE_MOUNT_F_EMPTY_PATH); err != nil {
			return fmt.Errorf("move_mount over %s: %v", s.bind.Target, err)
		}
	}
	return nil
}

// checkAccountFiles is the read-back: each target is a read-only mount in the
// process's own table, and the file the process sees there is the source.
func (p *Process) checkAccountFiles(sources []accountFileSource) error {
	table, err := p.MountTable()
	if err != nil {
		return err
	}
	root, err := unix.Openat(p.dir, "root", unix.O_PATH|unix.O_DIRECTORY|unix.O_CLOEXEC, 0)
	if err != nil {
		if errors.Is(err, unix.ESRCH) || errors.Is(err, unix.ENOENT) {
			return ErrProcessEnded
		}
		return fmt.Errorf("the root of process %d: %v", p.PID, err)
	}
	defer unix.Close(root)
	for _, s := range sources {
		top := topMount(table, s.bind.Target)
		if top == nil || !hasOption(top.Options, "ro") {
			return fmt.Errorf("%s is not bound read-only in the unit's table", s.bind.Target)
		}
		var st unix.Stat_t
		if err := unix.Fstatat(root, strings.TrimPrefix(s.bind.Target, "/"), &st, unix.AT_SYMLINK_NOFOLLOW); err != nil {
			return fmt.Errorf("%s in the unit: %v", s.bind.Target, err)
		}
		if uint64(st.Dev) != s.dev || uint64(st.Ino) != s.ino {
			return fmt.Errorf("%s in the unit is not the account's own copy %s", s.bind.Target, s.bind.Source)
		}
	}
	return nil
}
