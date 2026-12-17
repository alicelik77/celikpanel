//go:build linux

package sandboxbind

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

// runAsSiteTestRoots carries the kernel tests' own roots to the test binary
// started as the step.
const runAsSiteTestRoots = "SANDBOXBIND_RUN_AS_SITE_ROOTS"

// TestMain runs the step itself when the kernel tests start this binary with
// its words (the roots are the test's folders, never the server's; a root
// written "?<path>" is the views' root, made a mount point only when wanted).
func TestMain(m *testing.M) {
	if len(os.Args) > 1 && os.Args[1] == RunAsSiteCommand {
		var roots []RunAsSiteRoot
		for _, r := range strings.Split(os.Getenv(runAsSiteTestRoots), ":") {
			if p, views := strings.CutPrefix(r, "?"); p != "" {
				roots = append(roots, RunAsSiteRoot{Path: p, OnlyWhenWanted: views})
			}
		}
		os.Exit(RunAsSiteWithRoots(os.Args[2:], os.Stderr, roots))
	}
	os.Exit(m.Run())
}

// fakeRunAsSite records the step's calls; each field set fails that call.
type fakeRunAsSite struct {
	calls                                              []string
	tables                                             [][]MountLine
	ensureErr, unshareErr, detachErr, dropErr, execErr error
	chdirErr, rootErr, droppedErr                      error
	ppidAfterDrop                                      int
	dropped                                            bool
	// unwanted are the roots RootWanted says no for.
	unwanted map[string]bool
}

// plainRoots are roots none of which is the views' root.
func plainRoots(paths ...string) []RunAsSiteRoot {
	var out []RunAsSiteRoot
	for _, p := range paths {
		out = append(out, RunAsSiteRoot{Path: p})
	}
	return out
}

func (f *fakeRunAsSite) ops() runAsSiteOps {
	return runAsSiteOps{
		euid: func() int { return 0 },
		ppid: func() int {
			if f.dropped && f.ppidAfterDrop != 0 {
				return f.ppidAfterDrop
			}
			return 4242
		},
		lockThread: func() { f.calls = append(f.calls, "lock") },
		rootState: func(root string) (bool, error) {
			if f.rootErr != nil {
				return false, f.rootErr
			}
			return root != "/missing", nil
		},
		ensure: func(root string) (RootStep, error) {
			f.calls = append(f.calls, "ensure "+root)
			return RootInOwnGroup, f.ensureErr
		},
		wanted: func(root string) bool {
			f.calls = append(f.calls, "wanted "+root)
			return !f.unwanted[root]
		},
		unshare: func() error { f.calls = append(f.calls, "unshare"); return f.unshareErr },
		slave:   func() error { f.calls = append(f.calls, "slave"); return nil },
		table: func() ([]MountLine, error) {
			if len(f.tables) == 0 {
				return nil, nil
			}
			t := f.tables[0]
			if len(f.tables) > 1 {
				f.tables = f.tables[1:]
			}
			return t, nil
		},
		detach: func(p string) error { f.calls = append(f.calls, "detach "+p); return f.detachErr },
		drop: func(uid, gid uint32) error {
			f.calls = append(f.calls, "drop "+strconv.Itoa(int(uid))+":"+strconv.Itoa(int(gid)))
			f.dropped = f.dropErr == nil
			return f.dropErr
		},
		dropped:        func(uint32, uint32) error { return f.droppedErr },
		armParentDeath: func() error { f.calls = append(f.calls, "pdeathsig"); return nil },
		chdir:          func(d string) error { f.calls = append(f.calls, "chdir "+d); return f.chdirErr },
		environ:        func() []string { return []string{"MYSQL_PWD=kept"} },
		exec: func(p string, argv, env []string) error {
			f.calls = append(f.calls, "exec "+p+" "+strings.Join(argv, " ")+" env="+strings.Join(env, ","))
			return f.execErr
		},
	}
}

var runAsSiteWords = []string{"--uid=1005", "--gid=1006", "--dir=/srv/site", "--program=/usr/bin/mariadb", "--", "mariadb", "--", "db"}

// The order: the roots made mount points of their own in the host's
// namespace (the views' root once RootWanted says yes), the namespace, the
// detach, the check, the account, the parent-death signal, the folder, the
// command with the environment it was given.
func TestRunAsSiteDoesItsStepsInOrder(t *testing.T) {
	f := &fakeRunAsSite{tables: [][]MountLine{
		{{ID: 1, MountPoint: "/"}, {ID: 2, Parent: 1, MountPoint: "/r1"}, {ID: 3, Parent: 2, MountPoint: "/r1/u2/app"}},
		{{ID: 1, MountPoint: "/"}},
	}}
	var out bytes.Buffer
	roots := append(plainRoots("/r1", "/missing", "/r2"), RunAsSiteRoot{Path: "/views", OnlyWhenWanted: true})
	code := runAsSite(runAsSiteWords, &out, roots, f.ops())
	want := []string{"lock", "ensure /r1", "ensure /r2", "wanted /views", "ensure /views", "unshare", "slave", "detach /r1", "detach /r1/u2/app",
		"drop 1005:1006", "pdeathsig", "chdir /srv/site", "exec /usr/bin/mariadb mariadb -- db env=MYSQL_PWD=kept"}
	if strings.Join(f.calls, "|") != strings.Join(want, "|") {
		t.Fatalf("calls\n%q\nwant\n%q", f.calls, want)
	}
	// The fake exec returned: the step says so and gives the status.
	if code != RunAsSiteCannotRun || !strings.Contains(out.String(), "could not be started") {
		t.Fatalf("%d %q", code, out.String())
	}
}

// The views' root lies on the owner's own file system: while no view is
// mounted below it and no account's folder waits there (RootWanted says no),
// the step leaves it an ordinary folder, as the bind step and the Agent's
// site view step do (review B's S1), and still detaches and checks it in the
// command's namespace; the other two roots are made mount points of their own
// either way.
func TestRunAsSiteLeavesTheViewsRootAloneWhenNotWanted(t *testing.T) {
	f := &fakeRunAsSite{unwanted: map[string]bool{"/views": true}, tables: [][]MountLine{{{ID: 1, MountPoint: "/"}}}}
	var out bytes.Buffer
	roots := []RunAsSiteRoot{{Path: "/r1"}, {Path: "/views", OnlyWhenWanted: true}, {Path: "/r2"}}
	code := runAsSite(runAsSiteWords, &out, roots, f.ops())
	got := strings.Join(f.calls, "|")
	if strings.Contains(got, "ensure /views") {
		t.Fatalf("the views' root was made a mount point without a view: %q", f.calls)
	}
	if !strings.Contains(got, "ensure /r1|wanted /views|ensure /r2|unshare") || !strings.Contains(got, "|exec ") {
		t.Fatalf("calls %q", f.calls)
	}
	if code != RunAsSiteCannotRun {
		t.Fatalf("%d %q", code, out.String())
	}
	// Only the views' root is asked: the other two are never left ordinary.
	f = &fakeRunAsSite{unwanted: map[string]bool{"/r1": true}, tables: [][]MountLine{{{ID: 1, MountPoint: "/"}}}}
	runAsSite(runAsSiteWords, &out, plainRoots("/r1"), f.ops())
	if got := strings.Join(f.calls, "|"); strings.Contains(got, "wanted ") || !strings.Contains(got, "ensure /r1") {
		t.Fatalf("calls %q", f.calls)
	}
	// A view that lands below the ordinary folder after that answer (one
	// mounted by hand, without the Agent's call) is detached in the command's
	// namespace and checked like every other.
	f = &fakeRunAsSite{unwanted: map[string]bool{"/views": true}, tables: [][]MountLine{
		{{ID: 1, MountPoint: "/"}, {ID: 5, Parent: 1, MountPoint: "/views/acct/d2.example"}},
		{{ID: 1, MountPoint: "/"}},
	}}
	runAsSite(runAsSiteWords, &out, roots, f.ops())
	if got := strings.Join(f.calls, "|"); !strings.Contains(got, "slave|detach /views/acct/d2.example|drop ") {
		t.Fatalf("calls %q", f.calls)
	}
}

// Every failure before the command runs nothing, says why in one line, and
// exits RunAsSiteRefused; a usage error exits 2.
func TestRunAsSiteFailsClosed(t *testing.T) {
	left := [][]MountLine{{{ID: 1, MountPoint: "/"}, {ID: 9, Parent: 1, MountPoint: "/r1/u7/app"}}}
	for name, f := range map[string]*fakeRunAsSite{
		"root cannot be checked": {rootErr: errors.New("a link")},
		"root not its own mount": {ensureErr: errors.New("EPERM")},
		"no namespace":           {unshareErr: unix.EPERM},
		"detach refused":         {detachErr: unix.EBUSY, tables: left},
		"a mount stays":          {tables: left},
		"account refused":        {dropErr: unix.EPERM},
		"agent ended":            {ppidAfterDrop: 1},
		"folder refused":         {chdirErr: unix.EACCES},
		"account did not hold":   {droppedErr: errors.New("uid 0/1005/0")},
	} {
		var out bytes.Buffer
		code := runAsSite(runAsSiteWords, &out, plainRoots("/r1"), f.ops())
		lines := strings.Split(strings.TrimSpace(out.String()), "\n")
		if code != RunAsSiteRefused || len(lines) != 1 || !strings.HasPrefix(lines[0], "celikpanel-sandbox: nothing was run as the site's account: ") {
			t.Errorf("%s: %d %q", name, code, out.String())
		}
		for _, c := range f.calls {
			if strings.HasPrefix(c, "exec ") {
				t.Errorf("%s: the command ran", name)
			}
		}
	}
	if f := (&fakeRunAsSite{tables: left}); true {
		var out bytes.Buffer
		runAsSite(runAsSiteWords, &out, plainRoots("/r1"), f.ops())
		if !strings.Contains(out.String(), "/r1/u7/app") || !strings.Contains(out.String(), "findmnt -R /r1/u7/app") {
			t.Errorf("the line does not name what stays: %q", out.String())
		}
	}
	// The views' root, once wanted, is held to the same rule: if it cannot be
	// made a mount point of its own, nothing is run and the line names it.
	if f := (&fakeRunAsSite{ensureErr: errors.New("binds stay hidden")}); true {
		var out bytes.Buffer
		code := runAsSite(runAsSiteWords, &out, []RunAsSiteRoot{{Path: "/views", OnlyWhenWanted: true}}, f.ops())
		if code != RunAsSiteRefused || !strings.Contains(out.String(), "/views could not be made a mount point of its own") || strings.Contains(strings.Join(f.calls, "|"), "unshare") {
			t.Errorf("the views' root: %d %q %q", code, out.String(), f.calls)
		}
	}
	f := &fakeRunAsSite{}
	var out bytes.Buffer
	if code := runAsSite([]string{"--uid=0", "--", "true"}, &out, nil, f.ops()); code != 2 || len(f.calls) != 0 {
		t.Fatalf("usage: %d %q", code, f.calls)
	}
	f = &fakeRunAsSite{execErr: unix.ENOENT}
	if code := runAsSite(runAsSiteWords, &out, nil, f.ops()); code != RunAsSiteNotFound {
		t.Fatalf("a missing program: %d", code)
	}
	ops := (&fakeRunAsSite{}).ops()
	ops.euid = func() int { return 1000 }
	if code := runAsSite(runAsSiteWords, &out, nil, ops); code != RunAsSiteRefused {
		t.Fatalf("not root: %d", code)
	}
}

// The helper's Main gives the step the environment as it is: the dispatch
// comes before the environment is dropped.
func TestMainKeepsTheStepsEnvironment(t *testing.T) {
	t.Setenv("R4C3_KEPT", "yes")
	var out bytes.Buffer
	if code := Main([]string{RunAsSiteCommand, "--uid=1"}, &out); code != 2 {
		t.Fatalf("%d %q", code, out.String())
	}
	if os.Getenv("R4C3_KEPT") != "yes" {
		t.Fatal("the environment was dropped before the run-as-site step")
	}
}

// startRunAsSite starts this test binary as the step with roots and argv,
// as the Agent does (own process group, SIGKILL at the parent's death).
func startRunAsSite(t *testing.T, roots []string, uid int, env []string, argv ...string) *exec.Cmd {
	t.Helper()
	args, err := RunAsSiteArgs(RunAsSiteRequest{UID: uint32(uid), GID: uint32(uid), Dir: "/", Program: argv[0], Argv: argv})
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("/proc/self/exe")
	cmd.Args = append([]string{"sandbox-helper"}, args...)
	cmd.Env = append([]string{runAsSiteTestRoots + "=" + strings.Join(roots, ":")}, env...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true, Pdeathsig: syscall.SIGKILL}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = unix.Kill(-cmd.Process.Pid, unix.SIGKILL)
		_ = cmd.Wait()
		if t.Failed() {
			t.Logf("the step said: %s", stderr.String())
		}
	})
	return cmd
}

// waitExec waits until pid runs program (the step has replaced itself).
func waitExec(t *testing.T, pid int, program string) {
	t.Helper()
	for i := 0; i < 200; i++ {
		if exe, err := os.Readlink("/proc/" + strconv.Itoa(pid) + "/exe"); err == nil && exe == program {
			return
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatalf("pid %d never ran %s", pid, program)
}

// readAs reads a file as uid (no supplementary groups), as a site's PHP or
// task of the same account would.
func readAs(t *testing.T, uid int, path string) string {
	t.Helper()
	cmd := exec.Command("/bin/cat", path)
	cmd.SysProcAttr = &syscall.SysProcAttr{Credential: &syscall.Credential{Uid: uint32(uid), Gid: uint32(uid), Groups: []uint32{}}}
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("read %s as %d: %v: %s", path, uid, err, out)
	}
	return string(out)
}

func mountOrFail(t *testing.T, source, target, fstype string, flags uintptr) {
	t.Helper()
	if err := os.MkdirAll(target, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := unix.Mount(source, target, fstype, flags, ""); err != nil {
		t.Fatalf("mount %s on %s: %v", source, target, err)
	}
}

const runAsSiteTestUID = 61009

// The kernel test, in the shared form of the roots (rootmount.go): the
// wrapped process's table, read from outside by the same uid, names no other
// site, no view and no jail, neither one bound before its start (below a root
// that was no mount point then, as alpha.170 leaves it, and below one that
// already was a mount point of its own) nor one bound after it, also below
// the views' root that was an ordinary folder at the start and below a root
// that did not exist then, each made a mount point of its own later in the
// order the Agent and the helper do it (only that root's own empty mount
// may arrive); an owner's mount made after the start reaches it and an
// owner's unmount leaves it (slave, not private); it runs as the account with
// no group and no capability left, and with exactly the environment it was
// given.
func TestRunAsSiteTableFromOutside(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("needs root: it mounts, enters a mount namespace and runs a process as another uid (CI runs as an ordinary account)")
	}
	base := t.TempDir()
	mountOrFail(t, "r4c3", base, "tmpfs", 0)
	t.Cleanup(func() { _ = unix.Unmount(base, unix.MNT_DETACH) })
	// The roots' parent is shared, as /run and / are on the server.
	if err := unix.Mount("", base, "", unix.MS_SHARED, ""); err != nil {
		t.Fatal(err)
	}
	sb, ftp, acc, late := base+"/sandbox", base+"/ftp", base+"/access", base+"/late"
	for _, d := range []string{sb, ftp, acc} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	site := func(name string) string {
		d := base + "/sites/" + name
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
		return d
	}
	two, three := site("two.example.test"), site("three.example.test")
	// Before: sb is no mount point and holds a bind (alpha.170's state); ftp
	// already is a mount point of its own in a group of its own with a bind
	// below (the helper's form); acc is the owner's ordinary folder with no
	// account's folder (not wanted); late does not exist.
	mountOrFail(t, two, sb+"/celikrt-2/app", "", unix.MS_BIND)
	if _, err := EnsureRootMount(ftp); err != nil {
		t.Fatal(err)
	}
	mountOrFail(t, two, ftp+"/login2/files", "", unix.MS_BIND)
	mountOrFail(t, "r4c3disk", base+"/disk", "tmpfs", 0)
	roots := []string{sb, ftp, acc, late}

	cmd := startRunAsSite(t, []string{sb, ftp, "?" + acc, late}, runAsSiteTestUID, []string{"MYSQL_PWD=exactly this", "HOME=/"}, "/usr/bin/sleep", "300")
	pid := cmd.Process.Pid
	waitExec(t, pid, "/usr/bin/sleep")
	// The step left the owner's views folder an ordinary folder.
	if RootInUseNow(acc) {
		t.Errorf("the views' root was made a mount point without a view")
	}
	// After: a site unit and a login of site three below the roots that are
	// mount points already; the first view: the Agent makes the views' root
	// a mount point of its own right before the view's unit mounts it
	// (file_access_view.go); a root made only now (the first site unit or
	// login of a server): the helper makes it so before its bind; an owner's
	// mount.
	for _, r := range []string{sb, ftp} {
		// The helper's guard before its bind (found done).
		if _, err := EnsureRootMount(r); err != nil {
			t.Fatal(err)
		}
	}
	mountOrFail(t, three, sb+"/celikrt-3/app", "", unix.MS_BIND)
	mountOrFail(t, three, ftp+"/login3/files", "", unix.MS_BIND)
	if err := os.MkdirAll(acc+"/acct3", 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := EnsureRootMount(acc); err != nil {
		t.Fatal(err)
	}
	mountOrFail(t, three, acc+"/acct3/three.example.test", "", unix.MS_BIND)
	if err := os.MkdirAll(late, 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := EnsureRootMount(late); err != nil {
		t.Fatal(err)
	}
	mountOrFail(t, three, late+"/celikrt-3/app", "", unix.MS_BIND)
	mountOrFail(t, "r4c3later", base+"/later", "tmpfs", 0)
	time.Sleep(100 * time.Millisecond)

	table := readAs(t, runAsSiteTestUID, "/proc/"+strconv.Itoa(pid)+"/mountinfo")
	for _, m := range MountsAtOrBelow(ParseMountLines(table), roots) {
		// Only the empty mount of a root made after the start may arrive.
		if m.MountPoint != acc && m.MountPoint != late {
			t.Errorf("the table read from outside holds %s", m.MountPoint)
		}
	}
	if strings.Contains(table, "two.example.test") || strings.Contains(table, "three.example.test") {
		t.Errorf("the table names another site:\n%s", table)
	}
	if !strings.Contains(table, " "+base+"/later ") || !strings.Contains(table, " "+base+"/disk ") {
		t.Errorf("the owner's mounts did not reach the command:\n%s", table)
	}
	// The owner unmounts his disk while the command runs: it leaves.
	if err := unix.Unmount(base+"/disk", 0); err != nil {
		t.Fatal(err)
	}
	time.Sleep(100 * time.Millisecond)
	if table := readAs(t, runAsSiteTestUID, "/proc/"+strconv.Itoa(pid)+"/mountinfo"); strings.Contains(table, " "+base+"/disk ") {
		t.Errorf("the owner's unmount did not reach the command")
	}
	// The host's own table: every root is now a mount point of its own,
	// shared in a group of its own, and holds its binds.
	raw, err := os.ReadFile("/proc/self/mountinfo")
	if err != nil {
		t.Fatal(err)
	}
	host := ParseMountLines(string(raw))
	for _, r := range roots {
		if step := PlanRootMount(host, r); step != RootInOwnGroup {
			t.Errorf("%s in the host: %s", r, step)
		}
	}
	for _, p := range []string{sb + "/celikrt-2/app", sb + "/celikrt-3/app", ftp + "/login3/files", acc + "/acct3/three.example.test", late + "/celikrt-3/app"} {
		if topMount(host, p) == nil {
			t.Errorf("the host lost %s", p)
		}
	}
	// The account, no supplementary group, no capability.
	status, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/status")
	if err != nil {
		t.Fatal(err)
	}
	id := strconv.Itoa(runAsSiteTestUID)
	for _, want := range []string{
		"Uid:\t" + id + "\t" + id + "\t" + id + "\t" + id + "\n", "Gid:\t" + id + "\t" + id + "\t" + id + "\t" + id + "\n",
		"CapInh:\t0000000000000000\n", "CapPrm:\t0000000000000000\n", "CapEff:\t0000000000000000\n", "CapAmb:\t0000000000000000\n",
	} {
		if !strings.Contains(string(status), want) {
			t.Errorf("status lacks %q:\n%s", want, status)
		}
	}
	groups := ""
	for _, line := range strings.Split(string(status), "\n") {
		if strings.HasPrefix(line, "Groups:") {
			groups = "[" + strings.TrimSpace(strings.TrimPrefix(line, "Groups:")) + "]"
		}
	}
	if groups != "[]" {
		t.Errorf("supplementary groups %s", groups)
	}
	environ, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/environ")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := strings.Split(strings.TrimSuffix(string(environ), "\x00"), "\x00"), cmd.Env; strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("environment %q, want %q", got, want)
	}
}

// The kernel test of the views' root when it is wanted: views were mounted
// below the owner's ordinary folder before any helper ran (the boot order),
// so RootWanted says yes and the step makes it a mount point of its own
// before its namespace (the recursive way, the views kept on the new layer);
// the Agent's ensure before the next view then finds it done, and neither
// the earlier views nor the later one reach the command. Without the step's
// ensure the Agent's recursive bind after the start would copy the earlier
// views into the command's table.
func TestRunAsSiteMakesAWantedViewsRootItsOwnMount(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("needs root: it mounts, enters a mount namespace and runs a process as another uid (CI runs as an ordinary account)")
	}
	base := t.TempDir()
	mountOrFail(t, "r4c4", base, "tmpfs", 0)
	t.Cleanup(func() { _ = unix.Unmount(base, unix.MNT_DETACH) })
	if err := unix.Mount("", base, "", unix.MS_SHARED, ""); err != nil {
		t.Fatal(err)
	}
	acc := base + "/access"
	for _, name := range []string{"two.example.test", "three.example.test"} {
		if err := os.MkdirAll(base+"/sites/"+name, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	mountOrFail(t, base+"/sites/two.example.test", acc+"/acct2/two.example.test", "", unix.MS_BIND)
	if !RootWanted(acc) || RootInOwnGroup == PlanRootMount(ParseMountLines(readFile(t, "/proc/self/mountinfo")), acc) {
		t.Fatal("the start state is not a wanted ordinary folder")
	}

	cmd := startRunAsSite(t, []string{"?" + acc}, runAsSiteTestUID, nil, "/usr/bin/sleep", "300")
	pid := cmd.Process.Pid
	waitExec(t, pid, "/usr/bin/sleep")
	if step := PlanRootMount(ParseMountLines(readFile(t, "/proc/self/mountinfo")), acc); step != RootInOwnGroup {
		t.Errorf("the step left the wanted views' root as %s", step)
	}
	// The next view, in the Agent's order.
	if _, err := EnsureRootMount(acc); err != nil {
		t.Fatal(err)
	}
	mountOrFail(t, base+"/sites/three.example.test", acc+"/acct3/three.example.test", "", unix.MS_BIND)
	time.Sleep(100 * time.Millisecond)
	table := readAs(t, runAsSiteTestUID, "/proc/"+strconv.Itoa(pid)+"/mountinfo")
	if strings.Contains(table, "two.example.test") || strings.Contains(table, "three.example.test") {
		t.Errorf("the table names another site:\n%s", table)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// Where the kernel refuses a mount namespace (a container without the right:
// here CAP_SYS_ADMIN taken from the bounding set), nothing is run and one
// line says why and who acts.
func TestRunAsSiteWithoutTheRightRunsNothing(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("needs root to take a capability away (CI runs as an ordinary account)")
	}
	setpriv, err := exec.LookPath("setpriv")
	if err != nil {
		t.Skip("setpriv is not installed")
	}
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(t.TempDir(), "ran")
	args, err := RunAsSiteArgs(RunAsSiteRequest{UID: runAsSiteTestUID, GID: runAsSiteTestUID, Dir: "/", Program: "/usr/bin/touch", Argv: []string{"touch", marker}})
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(setpriv, append([]string{"--bounding-set=-sys_admin", "--inh-caps=-sys_admin", "--", self}, args...)...)
	cmd.Env = []string{runAsSiteTestRoots + "="}
	out, err := cmd.CombinedOutput()
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != RunAsSiteRefused {
		t.Fatalf("%v: %s", err, out)
	}
	if !strings.Contains(string(out), "does not let the command have a mount table of its own") || strings.Count(strings.TrimSpace(string(out)), "\n") != 0 {
		t.Fatalf("%s", out)
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("the command ran")
	}
}
