//go:build linux

package sandboxbind

import (
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
	"sort"
	"strings"
	"syscall"

	"golang.org/x/sys/unix"

	"github.com/alicelik/celikpanel/internal/fileaccess"
	"github.com/alicelik/celikpanel/internal/sitesandbox"
)

// RunAsSiteRoot is one of the roots the step empties. OnlyWhenWanted marks
// the file-access views' root: it lies on the owner's own file system and is
// made a mount point of its own only when RootWanted says so (a view mounted
// below it or an account's folder waiting there; review B's S1), as the bind
// step (helper_linux.go) and the Agent's site view step do.
type RunAsSiteRoot struct {
	Path           string
	OnlyWhenWanted bool
}

// RunAsSiteRoots are the three roots the step empties: the site binds', the
// logins' jails' and the file-access views'.
func RunAsSiteRoots() []RunAsSiteRoot {
	return []RunAsSiteRoot{{Path: sitesandbox.MountRoot}, {Path: fileaccess.LoginJailRoot}, {Path: fileaccess.AccessRoot(), OnlyWhenWanted: true}}
}

// RunAsSiteSetup is what the step works on: the roots it empties and the view
// it builds for an account. The server's are RunAsSiteRoots and
// sitesandbox.TaskStepView; the tests give their own folders.
type RunAsSiteSetup struct {
	Roots []RunAsSiteRoot
	View  func(account string) (sitesandbox.StepView, error)
}

// RunAsSiteMain is the step's command line (the words after its name) with
// the server's three roots and a scheduled task's view of the account. It
// returns only when nothing was run or the command could not be started;
// otherwise the process is the command.
func RunAsSiteMain(args []string, stderr io.Writer) int {
	return RunAsSiteWith(args, stderr, RunAsSiteSetup{Roots: RunAsSiteRoots(), View: sitesandbox.TaskStepView})
}

// RunAsSiteWith is RunAsSiteMain with another setup (the tests').
func RunAsSiteWith(args []string, stderr io.Writer, setup RunAsSiteSetup) int {
	ops := kernelRunAsSiteOps()
	if setup.View != nil {
		ops.view = setup.View
	}
	return runAsSite(args, stderr, setup.Roots, ops)
}

// runAsSiteOps is everything the step does to the process and the kernel
// (tests replace it).
type runAsSiteOps struct {
	euid func() int
	ppid func() int
	// lockThread keeps the step on one thread: the namespace, the folder
	// and the exec are that thread's.
	lockThread func()
	// rootState says whether a root exists as a folder (a link or a file is
	// an error).
	rootState func(root string) (bool, error)
	// ensure makes a root a mount point of its own in the host's namespace,
	// shared in a peer group of its own, under the root's lock
	// (EnsureRootMount).
	ensure func(root string) (RootStep, error)
	// wanted says whether the views' root is to be a mount point of its own
	// now (RootWanted).
	wanted func(root string) bool
	// unshare gives the thread a mount namespace of its own; slave makes
	// every mount in it a slave.
	unshare func() error
	slave   func() error
	// table reads the thread's own mount table.
	table func() ([]MountLine, error)
	// detach is umount2(path, MNT_DETACH | UMOUNT_NOFOLLOW).
	detach func(path string) error
	// view is the account's task view (sitesandbox.TaskStepView); procKernel
	// refuses a kernel whose /proc options are not per mount (before 5.8);
	// sources checks the view's bind sources in the host's namespace (root's
	// own regular files, the account file naming the account); build builds
	// the view in the step's namespace and reads it back (runassite_view_linux.go).
	view       func(account string) (sitesandbox.StepView, error)
	procKernel func() error
	sources    func(v sitesandbox.StepView, req RunAsSiteRequest) ([]stepSource, error)
	build      func(v sitesandbox.StepView, sources []stepSource) error
	// joinScope (R4c8) asks systemd for the request's scope with this
	// process in it and proves it from /proc/self/cgroup and the limits
	// (runassite_scope_linux.go); noNewPrivs sets NoNewPrivileges and reads
	// it back.
	joinScope  func(req RunAsSiteRequest) error
	noNewPrivs func() error
	// addressFamilies (R4c10) gives the thread a scheduled task's
	// address-family rule as a system-call filter and reads it back
	// (runassite_families_linux.go); since R4c12 the filter also ends a call
	// in a form other than the server's own (SystemCallArchitectures=native).
	addressFamilies func() error
	// drop changes to the account; dropped reads back what the thread is.
	drop    func(uid, gid uint32) error
	dropped func(uid, gid uint32) error
	// armParentDeath sets SIGKILL as the thread's parent-death signal.
	armParentDeath func() error
	chdir          func(dir string) error
	environ        func() []string
	exec           func(program string, argv, env []string) error
}

func kernelRunAsSiteOps() runAsSiteOps {
	return runAsSiteOps{
		euid:       os.Geteuid,
		ppid:       os.Getppid,
		lockThread: runtime.LockOSThread,
		rootState: func(root string) (bool, error) {
			fi, err := os.Lstat(root)
			switch {
			case errors.Is(err, os.ErrNotExist):
				return false, nil
			case err != nil:
				return false, err
			case !fi.IsDir():
				return false, fmt.Errorf("%s is not a folder", root)
			}
			return true, nil
		},
		ensure:  EnsureRootMount,
		wanted:  RootWanted,
		unshare: func() error { return unix.Unshare(unix.CLONE_NEWNS) },
		slave:   func() error { return unix.Mount("", "/", "", unix.MS_SLAVE|unix.MS_REC, "") },
		table: func() ([]MountLine, error) {
			// thread-self: the namespace is this thread's, not the process
			// leader's (/proc/self is the leader).
			raw, err := os.ReadFile("/proc/thread-self/mountinfo")
			if err != nil {
				return nil, err
			}
			return ParseMountLines(string(raw)), nil
		},
		detach:          func(path string) error { return unix.Unmount(path, unix.MNT_DETACH|unix.UMOUNT_NOFOLLOW) },
		view:            sitesandbox.TaskStepView,
		procKernel:      procOptionsPerMount,
		sources:         checkStepSources,
		build:           buildStepView,
		joinScope:       joinStepScope,
		noNewPrivs:      setNoNewPrivs,
		addressFamilies: setStepAddressFamilies,
		drop: func(uid, gid uint32) error {
			// Every thread changes (Go's setgroups/setresgid/setresuid), so
			// no thread of this process keeps root.
			if err := syscall.Setgroups([]int{}); err != nil {
				return fmt.Errorf("setgroups: %w", err)
			}
			if err := syscall.Setresgid(int(gid), int(gid), int(gid)); err != nil {
				return fmt.Errorf("setresgid: %w", err)
			}
			if err := syscall.Setresuid(int(uid), int(uid), int(uid)); err != nil {
				return fmt.Errorf("setresuid: %w", err)
			}
			return nil
		},
		dropped: func(uid, gid uint32) error {
			ruid, euid, suid := unix.Getresuid()
			rgid, egid, sgid := unix.Getresgid()
			groups, err := unix.Getgroups()
			if err != nil {
				return err
			}
			if ruid != int(uid) || euid != int(uid) || suid != int(uid) || rgid != int(gid) || egid != int(gid) || sgid != int(gid) || len(groups) != 0 {
				return fmt.Errorf("the process is uid %d/%d/%d gid %d/%d/%d with %d supplementary groups", ruid, euid, suid, rgid, egid, sgid, len(groups))
			}
			return nil
		},
		armParentDeath: func() error { return unix.Prctl(unix.PR_SET_PDEATHSIG, uintptr(unix.SIGKILL), 0, 0, 0) },
		chdir:          unix.Chdir,
		environ:        os.Environ,
		exec:           syscall.Exec,
	}
}

// runAsSiteRefusal is the one line the step writes when it runs nothing: the
// reason, who acts and what comes next (D-024), with the start's mark
// (RunAsSiteRefusalLine).
func runAsSiteRefusal(stderr io.Writer, mark, reason, action string) int {
	fmt.Fprintf(stderr, "%s%s. %s\n", runAsSiteMarkedPrefix(mark), reason, action)
	return RunAsSiteRefused
}

const runAsSiteAgain = "The operation can be started again from the panel once that is corrected."

func runAsSite(args []string, stderr io.Writer, rootList []RunAsSiteRoot, ops runAsSiteOps) int {
	roots := make([]string, 0, len(rootList))
	for _, r := range rootList {
		roots = append(roots, r.Path)
	}
	req, err := ParseRunAsSite(args)
	if err != nil {
		fmt.Fprintf(stderr, "celikpanel-sandbox: %v\n%s\n", err, runAsSiteUsage)
		return 2
	}
	refuse := func(reason, action string) int { return runAsSiteRefusal(stderr, req.Mark, reason, action) }
	if ops.euid() != 0 {
		return refuse("the helper runs as root", "The Agent starts it; "+runAsSiteAgain)
	}
	// The Agent started this process with SIGKILL as its parent-death
	// signal, so while this thread is still root the Agent is alive: its pid
	// is the parent's now.
	agent := ops.ppid()
	ops.lockThread()

	// 0'. (R4c8) Before anything else: the step's own scope, in the site's
	// slice or the fixed one, joined and proved. A step whose scope cannot
	// be proved runs nothing.
	if req.Scope != "" {
		if err := ops.joinScope(req); err != nil {
			return refuse(fmt.Sprintf("the step could not be placed inside the site's limits and network rules (%v)", err),
				"The server's administrator looks with: systemctl status "+StepScopeSlice(req.Slice)+" ; journalctl -b _PID=1 | grep "+StepScopePrefix+" ; "+runAsSiteAgain)
		}
	}

	// 0. (R4c6) The view a scheduled task of the site has, from the one
	// source (sitesandbox.TaskStepView), checked as far as it can be before
	// anything changes: a kernel whose /proc options are the whole server's,
	// and the account's own filtered files (root's, naming this account),
	// refuse here.
	view, err := ops.view(req.Account)
	if err != nil {
		return refuse(fmt.Sprintf("a scheduled task's view of the site could not be read (%v)", err),
			"This is a fault in CelikPanel: the server's administrator reports it with this line. "+runAsSiteAgain)
	}
	if view.ProcHidePID != "" {
		if err := ops.procKernel(); err != nil {
			return refuse(fmt.Sprintf("this server's kernel cannot give the command a /proc of its own that shows only the site's processes (%v)", err),
				"The server's administrator updates the kernel to 5.8 or newer (every supported system ships one) and restarts the server. "+runAsSiteAgain)
		}
	}
	sources, err := ops.sources(view, req)
	if err != nil {
		return refuse(fmt.Sprintf("the site account's own copy of the account files is not ready (%v), and the server's whole list is never shown instead", err),
			"The CelikPanel Agent writes it at its start: the server's administrator restarts it (sudo systemctl restart celikpanel-agent; websites keep running) and looks with: sudo ls -l "+sitesandbox.AccountViewRoot+"/"+req.Account+" ; "+runAsSiteAgain)
	}

	// 1. In the host's namespace: each root a mount point of its own, shared
	// in a peer group of its own (rootmount.go), as the bind step makes it
	// before a bind: a bind made below it later then lands only on copies of
	// that mount, which step 3 detaches here.
	for _, r := range rootList {
		root := r.Path
		present, err := ops.rootState(root)
		if err != nil {
			return refuse(fmt.Sprintf("%s could not be checked (%v)", root, err),
				"The server's administrator looks with: ls -ld "+root+" ; it must be root's folder. "+runAsSiteAgain)
		}
		if !present {
			// Nothing is mounted below a folder that does not exist; whoever
			// makes it makes it a mount point of its own before the first
			// bind below it.
			continue
		}
		if r.OnlyWhenWanted && !ops.wanted(root) {
			// No view and no account's folder: the owner's folder stays an
			// ordinary folder (review B's S1); the Agent makes it a mount
			// point of its own before it mounts the first view below it.
			continue
		}
		if _, err := ops.ensure(root); err != nil {
			return refuse(fmt.Sprintf("%s could not be made a mount point of its own, or binds stayed hidden below it (%v), so the folders bound below it later would show by name in the command's mount table", root, err),
				"The server's administrator looks with: findmnt -o TARGET,PROPAGATION "+root+" ; "+runAsSiteAgain)
		}
	}

	// 2. A namespace of its own whose mounts are slaves.
	if err := ops.unshare(); err != nil {
		return refuse(fmt.Sprintf("this system does not let the command have a mount table of its own (%v), so the other sites' folders would show in it", err),
			"The server's administrator gives the system the right to make mount namespaces (a container: CAP_SYS_ADMIN, the same right the sites' own units need) or runs the step on the server itself. "+runAsSiteAgain)
	}
	if err := ops.slave(); err != nil {
		return refuse(fmt.Sprintf("the command's mount table could not be made to follow the server's (%v)", err),
			"The server's administrator reads the kernel's log (journalctl -k). "+runAsSiteAgain)
	}

	// 3. The three roots detached there, then the table read again.
	if err := detachRunAsSiteRoots(ops, roots); err != nil {
		return refuse(err.Error(), "The server's administrator looks with: findmnt -R <that folder> ; "+runAsSiteAgain)
	}
	table, err := ops.table()
	if err != nil {
		return refuse(fmt.Sprintf("the command's own mount table could not be read (%v)", err), "The server's administrator checks that /proc is mounted. "+runAsSiteAgain)
	}
	if left := MountsAtOrBelow(table, roots); len(left) > 0 {
		return refuse(fmt.Sprintf("%d mounts stay at or below the hidden folders in the command's own mount table (the first: %s)", len(left), left[0].MountPoint),
			"The server's administrator looks with: findmnt -R "+left[0].MountPoint+" ; "+runAsSiteAgain)
	}

	// 3a. (R4c6) A scheduled task's view of the site in this namespace, read
	// back from its own table: nothing the command's root, folder, table or
	// /proc shows is more than a task of the site sees.
	if err := ops.build(view, sources); err != nil {
		return refuse(fmt.Sprintf("the command's view could not be made a scheduled task's view of the site (%v)", err),
			"The server's administrator reads the kernel's log (journalctl -k) and looks with: findmnt -R /proc /tmp /var/tmp ; "+runAsSiteAgain)
	}

	// 4. (R4c8) NoNewPrivileges, as a task has it, read back; (R4c10) a
	// task's address-family rule on this thread, read back; then the site's
	// account, as before; the parent-death signal again.
	if err := ops.noNewPrivs(); err != nil {
		return refuse(fmt.Sprintf("NoNewPrivileges could not be set for the command (%v)", err), runAsSiteAgain)
	}
	if err := ops.addressFamilies(); err != nil {
		return refuse(fmt.Sprintf("the command could not be given a scheduled task's address-family rule (%v)", err),
			"This is a fault in CelikPanel or in this server's kernel (it needs seccomp filters, which every supported system has): the server's administrator reports it with this line. "+runAsSiteAgain)
	}
	if err := ops.drop(req.UID, req.GID); err != nil {
		return refuse(fmt.Sprintf("the change to the site's account failed (%v)", err), runAsSiteAgain)
	}
	if err := ops.dropped(req.UID, req.GID); err != nil {
		return refuse(fmt.Sprintf("the change to the site's account did not hold (%v)", err), runAsSiteAgain)
	}
	if err := ops.armParentDeath(); err != nil {
		return refuse(fmt.Sprintf("the parent-death signal could not be set (%v)", err), runAsSiteAgain)
	}
	if ops.ppid() != agent {
		return refuse("the Agent that started the command has ended", "The Agent starts again by itself; "+runAsSiteAgain)
	}

	// 5. The folder as the account, then the command in this process.
	if err := ops.chdir(req.Dir); err != nil {
		return refuse(fmt.Sprintf("the site's account cannot enter %s (%v)", req.Dir, err), runAsSiteAgain)
	}
	err = ops.exec(req.Program, req.Argv, ops.environ())
	fmt.Fprintf(stderr, "celikpanel-sandbox: %s could not be started as the site's account: %v\n", req.Program, err)
	if errors.Is(err, unix.ENOENT) {
		return RunAsSiteNotFound
	}
	return RunAsSiteCannotRun
}

// detachRunAsSiteRoots detaches, in the step's own namespace, every mount at
// or below a root: the shallowest first (a detach takes what hangs on it
// along), then again for what a detached layer hid. Whatever is left after
// the rounds is named by the caller's check.
func detachRunAsSiteRoots(ops runAsSiteOps, roots []string) error {
	for round := 0; round < 8; round++ {
		table, err := ops.table()
		if err != nil {
			return fmt.Errorf("the command's own mount table could not be read (%v)", err)
		}
		left := MountsAtOrBelow(table, roots)
		if len(left) == 0 {
			return nil
		}
		sort.SliceStable(left, func(i, j int) bool {
			return strings.Count(left[i].MountPoint, "/") < strings.Count(left[j].MountPoint, "/")
		})
		for _, m := range left {
			if err := ops.detach(m.MountPoint); err != nil && !errors.Is(err, unix.EINVAL) && !errors.Is(err, unix.ENOENT) {
				return fmt.Errorf("%s could not be detached from the command's own mount table (%v)", m.MountPoint, err)
			}
		}
	}
	return nil
}
