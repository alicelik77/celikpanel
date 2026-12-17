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
//     (mount_setattr), and private: it joins no peer group of the server's;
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
//
// The wall (R7 fix round, B1): the server's own mount namespace is never
// entered. A unit's ExecStartPre=+ and ExecStopPost=+ helpers run as root in
// the server's namespace inside the unit's control group, and systemd's own
// process of a unit is there too until it has built the unit's namespace; a
// repair there would bind one site's filtered files over the server's
// /etc/passwd and /etc/group (every other account's lookup and every later
// useradd would fail until a reboot). The held namespace is compared, device
// and inode, with the Agent's own (/proc/self/ns/mnt) and PID 1's
// (/proc/1/ns/mnt), read at the moment of the check, before anything is
// moved, in Rebind and again on the thread that enters; a comparison that
// cannot be made refuses too. No caller can turn it off.
//
// The property itself (R7 second fix round, B2.1): a namespace other than the
// server's can still reach the server's files. Mount propagation follows the
// mount a new mount is attached ON: attached under a mount that is a peer of
// one of the server's, it is copied onto the server's file too. A namespace
// systemd has just made for a unit (unshare(CLONE_NEWNS)) is such a one until
// systemd makes its mounts slaves (MS_SLAVE|MS_REC); so is any namespace whose
// mounts were copied without that. So the thread that enters, before it
// enters, reads every peer group of the server's own two tables (shared:N,
// and the groups a server mount receives from, master:N and
// propagate_from:N), and after it entered, for each target, finds the mount
// the target lies on there (statx's mount id of the target, looked up in the
// entered table) and refuses (ErrPropagatesToServer) when that mount is in
// one of those groups, or when any of this cannot be read or found. A mount
// never joins an existing peer group later (it can only leave one), so the
// answer cannot go stale before the move. A mount that is a slave of a
// server's group (master:N, every unit systemd finished) receives from the
// server and sends nothing back: it is accepted.
//
// Only a process that no longer runs as root is entered (B2.2, ErrStillRoot):
// systemd changes to the unit's User= only after the namespace is built and
// made a slave, and every kind that carries the view runs as the site's
// account; the uid is read through the held folder after the namespace is
// held. The Agent itself checks its own and PID 1's tables after each repair
// as well (cmd/agent, the net): neither of these is the only guard.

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

// Identity is the process's parent and its start time (field 22 of its stat,
// in clock ticks since boot), read through the held folder: a number given to
// another process later has another start time, or its reads fail (ESRCH).
func (p *Process) Identity() (parent int, start uint64, err error) {
	raw, err := p.read("stat")
	if err != nil {
		return 0, 0, err
	}
	// The name is in parentheses and may hold anything: read after the last ")".
	s := string(raw)
	i := strings.LastIndexByte(s, ')')
	if i < 0 {
		return 0, 0, fmt.Errorf("/proc/%d/stat cannot be read", p.PID)
	}
	f := strings.Fields(s[i+1:])
	// f[0] is field 3 (the state), so field 4 (the parent) is f[1] and field
	// 22 (the start time) is f[19].
	if len(f) < 20 {
		return 0, 0, fmt.Errorf("/proc/%d/stat is too short", p.PID)
	}
	parent, err = strconv.Atoi(f[1])
	if err != nil {
		return 0, 0, fmt.Errorf("/proc/%d/stat: %v", p.PID, err)
	}
	start, err = strconv.ParseUint(f[19], 10, 64)
	if err != nil {
		return 0, 0, fmt.Errorf("/proc/%d/stat: %v", p.PID, err)
	}
	return parent, start, nil
}

// OutsideServerNamespace answers nil only when the process's mount namespace
// is not the server's own (the Agent's or PID 1's): ErrHostNamespace when it
// is or when that cannot be ruled out, ErrProcessEnded when the process ended.
func (p *Process) OutsideServerNamespace() error {
	ns, err := p.openMountNamespace()
	if err != nil {
		return err
	}
	defer unix.Close(ns)
	return refuseServerNamespace(ns)
}

// Enterable answers nil only when the process may be repaired in: its mount
// namespace is not the server's own (ErrHostNamespace otherwise) and, read
// after that namespace is held, the process no longer runs as root
// (ErrStillRoot otherwise, also when its uid cannot be read);
// ErrProcessEnded when it ended.
func (p *Process) Enterable() error {
	ns, err := p.openMountNamespace()
	if err != nil {
		return err
	}
	defer unix.Close(ns)
	if err := refuseServerNamespace(ns); err != nil {
		return err
	}
	return p.refuseRoot()
}

// refuseRoot is B2.2: ErrStillRoot while the held process's real uid is 0 or
// cannot be read.
func (p *Process) refuseRoot() error {
	uid, err := p.UID()
	switch {
	case errors.Is(err, ErrProcessEnded):
		return err
	case err != nil:
		return fmt.Errorf("%w (its uid could not be read: %v)", ErrStillRoot, err)
	case uid == 0:
		return ErrStillRoot
	}
	return nil
}

// openMountNamespace opens the held process's ns/mnt.
func (p *Process) openMountNamespace() (int, error) {
	ns, err := unix.Openat(p.dir, "ns/mnt", unix.O_RDONLY|unix.O_CLOEXEC, 0)
	if err != nil {
		if errors.Is(err, unix.ESRCH) || errors.Is(err, unix.ENOENT) {
			return -1, ErrProcessEnded
		}
		return -1, fmt.Errorf("the mount namespace of process %d: %w", p.PID, err)
	}
	return ns, nil
}

// The server's own mount namespaces: the Agent's and PID 1's. Constants: no
// caller can point the wall elsewhere.
const (
	agentMountNamespace = "/proc/self/ns/mnt"
	initMountNamespace  = "/proc/1/ns/mnt"
)

// refuseServerNamespace is the wall: ErrHostNamespace when the held
// namespace ns is the Agent's or PID 1's, or when either comparison cannot be
// made.
func refuseServerNamespace(ns int) error {
	return refuseNamespaces(ns, agentMountNamespace, initMountNamespace)
}

// refuseNamespaces compares the held namespace ns, device and inode, with
// each of server, read now.
func refuseNamespaces(ns int, server ...string) error {
	var held unix.Stat_t
	if err := unix.Fstat(ns, &held); err != nil {
		return fmt.Errorf("%w (the namespace could not be compared: %v)", ErrHostNamespace, err)
	}
	for _, path := range server {
		var st unix.Stat_t
		if err := unix.Stat(path, &st); err != nil {
			return fmt.Errorf("%w (%s could not be read: %v)", ErrHostNamespace, path, err)
		}
		if st.Dev == held.Dev && st.Ino == held.Ino {
			return ErrHostNamespace
		}
	}
	return nil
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
	case !hide && (!accountFileTargets[b.Target] || !strings.HasPrefix(b.Source, accountFileSourceRoot+"/") || filepath.Clean(b.Source) != b.Source):
		return accountFileSource{}, fmt.Errorf("%s over %s is not an account file's bind", b.Source, b.Target)
	}
	fd, err := unix.Open(b.Source, unix.O_RDONLY|unix.O_NOFOLLOW|unix.O_CLOEXEC|unix.O_NONBLOCK, 0)
	if err != nil {
		// A view file missing or not a file is no failure of the unit's: the
		// next pass writes the views again first.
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
		return accountFileSource{}, fmt.Errorf("open_tree %s: %w", b.Source, err)
	}
	// Private (S3): a clone of a file on a shared mount (the server's root is
	// shared on Debian 13 and Ubuntu 26.04) would join the server's peer
	// group, and anything mounted on it later would reach the server's own
	// view file. A private clone belongs to no group: what happens on it stays
	// in the unit.
	attrs := unix.MountAttr{Attr_set: unix.MOUNT_ATTR_RDONLY | unix.MOUNT_ATTR_NOSUID | unix.MOUNT_ATTR_NODEV | unix.MOUNT_ATTR_NOEXEC, Propagation: unix.MS_PRIVATE}
	if err := unix.MountSetattr(tree, "", unix.AT_EMPTY_PATH, &attrs); err != nil {
		unix.Close(tree)
		return accountFileSource{}, fmt.Errorf("mount_setattr %s: %w", b.Source, err)
	}
	return accountFileSource{bind: b, tree: tree, dev: uint64(st.Dev), ino: uint64(st.Ino)}, nil
}

// Rebind binds each source over its target in the process's mount namespace
// (read-only) and reads the result back. An account file goes only over
// /etc/passwd or /etc/group and only from below sitesandbox.AccountViewRoot;
// a hidden file gets only HiddenFileNode. The server's own mount namespace
// is refused with ErrHostNamespace before anything is moved (the wall), a
// process still root with ErrStillRoot, and a target on a mount that is a
// peer of the server's with ErrPropagatesToServer.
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
	ns, err := p.openMountNamespace()
	if err != nil {
		return err
	}
	defer unix.Close(ns)
	if err := refuseServerNamespace(ns); err != nil {
		return err
	}
	if err := ownUserNamespace(ns); err != nil {
		return err
	}
	// B2.2: read after the namespace is held. A process that is no longer
	// root holds no capability in the server's user namespace, so it cannot
	// make or enter another mount namespace of it any more (one of a user
	// namespace of its own is refused above): the namespace held is final.
	if err := p.refuseRoot(); err != nil {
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
		return fmt.Errorf("the owner of the mount namespace: %w", err)
	}
	defer unix.Close(ufd)
	var owner, self unix.Stat_t
	if err := unix.Fstat(ufd, &owner); err != nil {
		return fmt.Errorf("the owner of the mount namespace: %w", err)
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

// The server's own mount tables (constants, like the namespaces: no caller
// can point the property's check elsewhere).
const (
	agentMountTable = "/proc/self/mountinfo"
	initMountTable  = "/proc/1/mountinfo"
)

// serverPeerGroups (B2.1) are the peer groups of the server's own two tables:
// each mount's shared:N, and the groups it receives from (master:N,
// propagate_from:N), since a mount attached under any mount of those groups
// is copied onto the server. An error when a table cannot be read.
func serverPeerGroups() (map[string]bool, error) {
	groups := map[string]bool{}
	for _, path := range []string{initMountTable, agentMountTable} {
		raw, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("%s: %v", path, err)
		}
		lines := ParseMountLines(string(raw))
		if len(lines) == 0 {
			return nil, fmt.Errorf("%s lists no mount", path)
		}
		for _, m := range lines {
			for _, o := range m.Optional {
				for _, kind := range []string{"shared:", "master:", "propagate_from:"} {
					if n, ok := strings.CutPrefix(o, kind); ok {
						groups[n] = true
					}
				}
			}
		}
	}
	return groups, nil
}

// refusePropagation (B2.1) is ErrPropagatesToServer when the mount a target
// lies on in table (the entered namespace's, read by the entering thread) is
// in one of the server's groups, or cannot be found.
func refusePropagation(table []MountLine, groups map[string]bool, target string, mountID uint64) error {
	for _, m := range table {
		if uint64(m.ID) != mountID {
			continue
		}
		for _, o := range m.Optional {
			if n, ok := strings.CutPrefix(o, "shared:"); ok && groups[n] {
				return fmt.Errorf("%w (%s lies on %s, %s, a peer group of the server's)", ErrPropagatesToServer, target, m.MountPoint, o)
			}
		}
		return nil
	}
	return fmt.Errorf("%w (the mount %d that %s lies on is not in the entered table)", ErrPropagatesToServer, mountID, target)
}

// refuseChangedMount (L12) is ErrPropagatesToServer when the mount mountID
// names in the later table is not, field for field, the one it named in the
// first (or is in only one of them).
func refuseChangedMount(first, later []MountLine, target string, mountID uint64) error {
	line := func(table []MountLine) string {
		for _, m := range table {
			if uint64(m.ID) == mountID {
				return fmt.Sprintf("%+v", m)
			}
		}
		return ""
	}
	if a := line(first); a == "" || a != line(later) {
		return fmt.Errorf("%w (the mount %d that %s lies on changed while it was checked)", ErrPropagatesToServer, mountID, target)
	}
	return nil
}

// moveAccountFiles runs on its own locked thread. It is the one place that
// enters a namespace for the repair, so the wall is asked here again, on the
// held namespace, before the thread changes anything, and the property
// (B2.1) is proved for every target before anything is moved. A refusal
// after setns returns like any other error: the thread is locked and has
// entered, so the runtime ends it with its goroutine (onThreadOfItsOwn).
func moveAccountFiles(ns int, sources []accountFileSource) error {
	if err := refuseServerNamespace(ns); err != nil {
		return err
	}
	groups, err := serverPeerGroups()
	if err != nil {
		return fmt.Errorf("%w (the server's own tables: %v)", ErrPropagatesToServer, err)
	}
	if err := unix.Unshare(unix.CLONE_FS); err != nil {
		return fmt.Errorf("a file-system state of its own: %w", err)
	}
	// This thread's own /proc folder, opened before it enters: its
	// mountinfo, opened after the entry, is the entered namespace's table,
	// whatever /proc the unit has.
	self, err := unix.Open("/proc/thread-self", unix.O_PATH|unix.O_DIRECTORY|unix.O_CLOEXEC, 0)
	if err != nil {
		return fmt.Errorf("%w (the thread's own /proc folder: %v)", ErrPropagatesToServer, err)
	}
	defer unix.Close(self)
	if err := unix.Setns(ns, unix.CLONE_NEWNS); err != nil {
		return fmt.Errorf("enter the mount namespace: %w", err)
	}
	table, err := threadMountTable(self)
	if err != nil {
		return fmt.Errorf("%w (the entered table: %v)", ErrPropagatesToServer, err)
	}
	ids := make([]uint64, len(sources))
	for i, s := range sources {
		var stx unix.Statx_t
		if err := unix.Statx(unix.AT_FDCWD, s.bind.Target, unix.AT_SYMLINK_NOFOLLOW|unix.AT_NO_AUTOMOUNT, unix.STATX_TYPE|unix.STATX_MNT_ID, &stx); err != nil {
			if errors.Is(err, unix.ENOENT) {
				return fmt.Errorf("%s in the unit: %w", s.bind.Target, ErrTargetReplacedAgain)
			}
			return fmt.Errorf("%s in the unit: %w", s.bind.Target, err)
		}
		if uint32(stx.Mode)&unix.S_IFMT != unix.S_IFREG {
			return fmt.Errorf("%s: %w", s.bind.Target, ErrTargetNotAFile)
		}
		if stx.Mask&unix.STATX_MNT_ID == 0 {
			return fmt.Errorf("%w (the kernel did not name the mount %s lies on)", ErrPropagatesToServer, s.bind.Target)
		}
		if err := refusePropagation(table, groups, s.bind.Target, stx.Mnt_id); err != nil {
			return err
		}
		ids[i] = stx.Mnt_id
	}
	// L12: a mount id the kernel gave again between the table's read and a
	// statx would name another mount: the table read again after them must
	// show each target's mount as the first read did.
	again, err := threadMountTable(self)
	if err != nil {
		return fmt.Errorf("%w (the entered table again: %v)", ErrPropagatesToServer, err)
	}
	for i, s := range sources {
		if err := refuseChangedMount(table, again, s.bind.Target, ids[i]); err != nil {
			return err
		}
	}
	for _, s := range sources {
		// No MOVE_MOUNT_T_SYMLINKS: a link at the target is not followed.
		if err := unix.MoveMount(s.tree, "", unix.AT_FDCWD, s.bind.Target, unix.MOVE_MOUNT_F_EMPTY_PATH); err != nil {
			if errors.Is(err, unix.ENOENT) {
				return fmt.Errorf("move_mount over %s: %w", s.bind.Target, ErrTargetReplacedAgain)
			}
			return fmt.Errorf("move_mount over %s: %w", s.bind.Target, err)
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
		if top == nil {
			// Taken away again by a rename after the move (S2).
			return fmt.Errorf("%s is not bound in the unit's table: %w", s.bind.Target, ErrTargetReplacedAgain)
		}
		if !hasOption(top.Options, "ro") {
			return fmt.Errorf("%s is bound in the unit's table, but not read-only: %w", s.bind.Target, ErrNotTheSource)
		}
		var st unix.Stat_t
		if err := unix.Fstatat(root, strings.TrimPrefix(s.bind.Target, "/"), &st, unix.AT_SYMLINK_NOFOLLOW); err != nil {
			if errors.Is(err, unix.ENOENT) {
				return fmt.Errorf("%s in the unit: %w", s.bind.Target, ErrTargetReplacedAgain)
			}
			return fmt.Errorf("%s in the unit: %w", s.bind.Target, err)
		}
		if uint64(st.Dev) != s.dev || uint64(st.Ino) != s.ino {
			// A rename between the table's read and this look takes the mount
			// away and shows the new real file: the table, read again, then
			// has no mount there, and that is a replacement, not a failure.
			if again, err := p.MountTable(); err == nil && topMount(again, s.bind.Target) == nil {
				return fmt.Errorf("%s: %w", s.bind.Target, ErrTargetReplacedAgain)
			}
			return fmt.Errorf("%s in the unit is not %s: %w", s.bind.Target, s.bind.Source, ErrNotTheSource)
		}
	}
	return nil
}

// threadMountTable reads the mount table of the thread whose /proc folder is
// dir (at most 4 MiB); an empty table is an error.
func threadMountTable(dir int) ([]MountLine, error) {
	fd, err := unix.Openat(dir, "mountinfo", unix.O_RDONLY|unix.O_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}
	f := os.NewFile(uintptr(fd), "mountinfo")
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, 4<<20))
	if err != nil {
		return nil, err
	}
	table := ParseMountLines(string(raw))
	if len(table) == 0 {
		return nil, errors.New("it lists no mount")
	}
	return table, nil
}

// ServerMounts (B2.3, the Agent's net) reads the server's own two mount
// tables, the Agent's and PID 1's, and marks each mount that is
// recognisably the repair's own (B3, RepairMarks, read from the Agent's
// table); an error when either table cannot be read or the marks cannot be
// told (then the net could not tell the repair's mounts from anyone else's).
func ServerMounts() ([]ServerMount, error) {
	var out []ServerMount
	var agent []MountLine
	for _, t := range []struct{ name, path string }{{"agent", agentMountTable}, {"init", initMountTable}} {
		raw, err := os.ReadFile(t.path)
		if err != nil {
			return nil, fmt.Errorf("%s: %v", t.path, err)
		}
		lines := ParseMountLines(string(raw))
		if len(lines) == 0 {
			return nil, fmt.Errorf("%s lists no mount", t.path)
		}
		if t.name == "agent" {
			agent = lines
		}
		for _, l := range lines {
			out = append(out, ServerMount{Table: t.name, Line: l})
		}
	}
	var marks RepairMarks
	var err error
	if marks.ViewsDevice, marks.ViewsRoot, err = placeOnFileSystem(agent, accountFileSourceRoot); err != nil {
		return nil, fmt.Errorf("the views' folder %s: %v", accountFileSourceRoot, err)
	}
	if marks.NodeDevice, marks.NodeRoot, err = placeOnFileSystem(agent, HiddenFileNode); err != nil {
		return nil, fmt.Errorf("the hidden-file node %s: %v", HiddenFileNode, err)
	}
	for i := range out {
		out[i].Repairs = marks.Owns(out[i].Line)
	}
	return out, nil
}

// placeOnFileSystem is the file system (major:minor) path lies on in the
// Agent's table and path's place on it (the mount's root joined with the
// rest of path below the mount point). A path not there (yet) lies where its
// nearest existing parent lies; path itself must not be a link (the
// repair's sources would then lie elsewhere).
func placeOnFileSystem(table []MountLine, path string) (device, root string, err error) {
	at := filepath.Clean(path)
	var stx unix.Statx_t
	for {
		err = unix.Statx(unix.AT_FDCWD, at, unix.AT_SYMLINK_NOFOLLOW|unix.AT_NO_AUTOMOUNT, unix.STATX_TYPE|unix.STATX_MNT_ID, &stx)
		if err == nil || !errors.Is(err, unix.ENOENT) || at == "/" {
			break
		}
		at = filepath.Dir(at)
	}
	switch {
	case err != nil:
		return "", "", err
	case stx.Mask&unix.STATX_MNT_ID == 0:
		return "", "", errors.New("the kernel did not name its mount")
	case at == filepath.Clean(path) && uint32(stx.Mode)&unix.S_IFMT == unix.S_IFLNK:
		return "", "", errors.New("it is a link")
	}
	for _, m := range table {
		if uint64(m.ID) != stx.Mnt_id {
			continue
		}
		rest := filepath.Clean(path)
		if m.MountPoint != "/" {
			if rest != m.MountPoint && !below(rest, m.MountPoint) {
				return "", "", fmt.Errorf("it is not below its mount %s", m.MountPoint)
			}
			rest = strings.TrimPrefix(rest, m.MountPoint)
		}
		return m.Device, filepath.Join(m.Root, rest), nil
	}
	return "", "", fmt.Errorf("its mount %d is not in the Agent's table", stx.Mnt_id)
}

// TakeOffServerMount (B2.3) detaches the uppermost mount on path in the
// Agent's own mount namespace, the server's (umount2 with MNT_DETACH, a link
// at path not followed), and only while that uppermost mount is the one the
// caller named (B3: id, read from the Agent's table): statx names the mount
// path lies on just before the detach; another one there is left as it is.
// It runs on a thread of its own that is first proved to be in the Agent's
// namespace, so it never acts inside a unit.
func TakeOffServerMount(path string, id int) error {
	if !filepath.IsAbs(path) || filepath.Clean(path) != path || path == "/" {
		return fmt.Errorf("%s is not a file's path", path)
	}
	return onThreadOfItsOwn(func() error {
		var thread, agent unix.Stat_t
		if err := unix.Stat("/proc/thread-self/ns/mnt", &thread); err != nil {
			return fmt.Errorf("this thread's mount namespace: %v", err)
		}
		if err := unix.Stat(agentMountNamespace, &agent); err != nil {
			return fmt.Errorf("the Agent's mount namespace: %v", err)
		}
		if thread.Dev != agent.Dev || thread.Ino != agent.Ino {
			return errors.New("this thread is not in the Agent's own mount namespace; nothing was taken off")
		}
		var stx unix.Statx_t
		if err := unix.Statx(unix.AT_FDCWD, path, unix.AT_SYMLINK_NOFOLLOW|unix.AT_NO_AUTOMOUNT, unix.STATX_MNT_ID, &stx); err != nil {
			return fmt.Errorf("statx %s: %w", path, err)
		}
		if stx.Mask&unix.STATX_MNT_ID == 0 || stx.Mnt_id != uint64(id) {
			return fmt.Errorf("%w (%s: the uppermost mount is %d now, not %d)", ErrNotTheRepairsMount, path, stx.Mnt_id, id)
		}
		if err := unix.Unmount(path, unix.MNT_DETACH|unix.UMOUNT_NOFOLLOW); err != nil {
			return fmt.Errorf("umount2 %s: %w", path, err)
		}
		return nil
	})
}
