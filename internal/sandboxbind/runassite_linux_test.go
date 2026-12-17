//go:build linux

package sandboxbind

import (
	"bytes"
	"encoding/json"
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

	"github.com/alicelik/celikpanel/internal/sitesandbox"
)

// runAsSiteTestRoots carries the kernel tests' own roots to the test binary
// started as the step; runAsSiteTestView its view (JSON of a
// sitesandbox.StepView whose folders are the test's own).
const (
	runAsSiteTestRoots = "SANDBOXBIND_RUN_AS_SITE_ROOTS"
	runAsSiteTestView  = "SANDBOXBIND_RUN_AS_SITE_VIEW"
)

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
		var view sitesandbox.StepView
		viewErr := json.Unmarshal([]byte(os.Getenv(runAsSiteTestView)), &view)
		os.Exit(RunAsSiteWith(os.Args[2:], os.Stderr, RunAsSiteSetup{Roots: roots, View: func(string) (sitesandbox.StepView, error) {
			return view, viewErr
		}}))
	}
	if len(os.Args) > 1 && os.Args[1] == stepFamilyProbeWord {
		os.Exit(stepFamilyProbe(os.Stdout))
	}
	if len(os.Args) > 1 && os.Args[1] == stepIOURingProbeWord {
		os.Exit(stepIOURingProbe(os.Stdout))
	}
	os.Exit(m.Run())
}

// fakeRunAsSite records the step's calls; each field set fails that call.
type fakeRunAsSite struct {
	calls                                              []string
	tables                                             [][]MountLine
	ensureErr, unshareErr, detachErr, dropErr, execErr error
	chdirErr, rootErr, droppedErr                      error
	viewErr, kernelErr, sourcesErr, buildErr           error
	scopeErr, nnpErr, familiesErr                      error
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
		view: func(account string) (sitesandbox.StepView, error) {
			f.calls = append(f.calls, "view "+account)
			return sitesandbox.StepView{ProcHidePID: "invisible", PrivateTmp: []string{"/tmp"}}, f.viewErr
		},
		procKernel: func() error { f.calls = append(f.calls, "kernel"); return f.kernelErr },
		sources: func(sitesandbox.StepView, RunAsSiteRequest) ([]stepSource, error) {
			f.calls = append(f.calls, "sources")
			return nil, f.sourcesErr
		},
		build: func(sitesandbox.StepView, []stepSource) error { f.calls = append(f.calls, "build"); return f.buildErr },
		joinScope: func(r RunAsSiteRequest) error {
			f.calls = append(f.calls, "scope "+r.Scope+" "+r.Slice+" "+strconv.FormatBool(r.DenyPorts))
			return f.scopeErr
		},
		noNewPrivs: func() error { f.calls = append(f.calls, "nnp"); return f.nnpErr },
		addressFamilies: func() error {
			f.calls = append(f.calls, "families")
			return f.familiesErr
		},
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

var runAsSiteWords = []string{"--uid=1005", "--gid=1006", "--account=shop", "--dir=/srv/site", "--program=/usr/bin/mariadb", "--mark=" + testMark,
	"--scope=none", "--slice=none", "--ports=open", "--", "mariadb", "--", "db"}

// runAsSiteScopedWords are runAsSiteWords with a scope in a site's slice
// (R4c8).
var runAsSiteScopedWords = []string{"--uid=1005", "--gid=1006", "--account=shop", "--dir=/srv/site", "--program=/usr/bin/mariadb", "--mark=" + testMark,
	"--scope=" + testScope, "--slice=celiksite_7.slice", "--ports=deny", "--", "mariadb", "--", "db"}

// The order: the account's task view read and checked (the kernel, the bind
// sources) before anything changes, the roots made mount points of their own
// in the host's namespace (the views' root once RootWanted says yes), the
// namespace, the detach, the check, the view built in the namespace, the
// account, the parent-death signal, the folder, the command with the
// environment it was given.
func TestRunAsSiteDoesItsStepsInOrder(t *testing.T) {
	f := &fakeRunAsSite{tables: [][]MountLine{
		{{ID: 1, MountPoint: "/"}, {ID: 2, Parent: 1, MountPoint: "/r1"}, {ID: 3, Parent: 2, MountPoint: "/r1/u2/app"}},
		{{ID: 1, MountPoint: "/"}},
	}}
	var out bytes.Buffer
	roots := append(plainRoots("/r1", "/missing", "/r2"), RunAsSiteRoot{Path: "/views", OnlyWhenWanted: true})
	code := runAsSite(runAsSiteWords, &out, roots, f.ops())
	want := []string{"lock", "view shop", "kernel", "sources", "ensure /r1", "ensure /r2", "wanted /views", "ensure /views", "unshare", "slave", "detach /r1", "detach /r1/u2/app",
		"build", "nnp", "families", "drop 1005:1006", "pdeathsig", "chdir /srv/site", "exec /usr/bin/mariadb mariadb -- db env=MYSQL_PWD=kept"}
	if strings.Join(f.calls, "|") != strings.Join(want, "|") {
		t.Fatalf("calls\n%q\nwant\n%q", f.calls, want)
	}
	// R4c8: with a scope, the step joins it before anything else, the
	// account's view included.
	f = &fakeRunAsSite{tables: [][]MountLine{{{ID: 1, MountPoint: "/"}}}}
	runAsSite(runAsSiteScopedWords, &out, plainRoots("/r1"), f.ops())
	if len(f.calls) < 3 || f.calls[0] != "lock" || f.calls[1] != "scope "+testScope+" celiksite_7.slice true" || f.calls[2] != "view shop" {
		t.Fatalf("the scope is not the first step: %q", f.calls)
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
	if got := strings.Join(f.calls, "|"); !strings.Contains(got, "slave|detach /views/acct/d2.example|build|nnp|families|drop ") {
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
		"no task view":           {viewErr: errors.New("the step cannot build a task's rule X=y")},
		"proc not per mount":     {kernelErr: errors.New("kernel 5.4.0 is older than 5.8")},
		"account files not made": {sourcesErr: errors.New("/run/celikpanel-passwd/shop/passwd: no such file")},
		"view not built":         {buildErr: errors.New("/tmp is not empty")},
		"no new privileges":      {nnpErr: errors.New("EINVAL")},
		"no address-family rule": {familiesErr: errors.New("this build (riscv64) has no address-family filter")},
	} {
		var out bytes.Buffer
		code := runAsSite(runAsSiteWords, &out, plainRoots("/r1"), f.ops())
		lines := strings.Split(strings.TrimSpace(out.String()), "\n")
		if code != RunAsSiteRefused || len(lines) != 1 || !strings.HasPrefix(lines[0], runAsSiteMarkedPrefix(testMark)) {
			t.Errorf("%s: %d %q", name, code, out.String())
		}
		// The Agent reads it back as the step's own line, whole.
		if got, ok := RunAsSiteRefusalLine(out.String(), testMark); !ok || got != RunAsSiteRefusalPrefix+strings.TrimPrefix(lines[0], runAsSiteMarkedPrefix(testMark)) {
			t.Errorf("%s: the marked line was not read back: %q", name, got)
		}
		for _, c := range f.calls {
			if strings.HasPrefix(c, "exec ") {
				t.Errorf("%s: the command ran", name)
			}
		}
	}
	// What the view needs is checked before anything changes on the server.
	for name, f := range map[string]*fakeRunAsSite{
		"no task view":           {viewErr: errors.New("x")},
		"proc not per mount":     {kernelErr: errors.New("x")},
		"account files not made": {sourcesErr: errors.New("x")},
	} {
		var out bytes.Buffer
		runAsSite(runAsSiteWords, &out, plainRoots("/r1"), f.ops())
		if got := strings.Join(f.calls, "|"); strings.Contains(got, "ensure ") || strings.Contains(got, "unshare") {
			t.Errorf("%s: something changed before the refusal: %q", name, f.calls)
		}
	}
	// The view is built only in the step's own namespace, after the roots
	// were detached there.
	if f := (&fakeRunAsSite{buildErr: errors.New("x")}); true {
		var out bytes.Buffer
		runAsSite(runAsSiteWords, &out, plainRoots("/r1"), f.ops())
		if got := strings.Join(f.calls, "|"); !strings.Contains(got, "unshare|slave|") || strings.Index(got, "build") < strings.Index(got, "slave") {
			t.Errorf("the view was built outside the step's namespace: %q", f.calls)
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
	// R4c8: a scope that cannot be joined and proved runs nothing and
	// changes nothing else: no view read, no root, no namespace.
	if f := (&fakeRunAsSite{scopeErr: errors.New("the process is in \"0::/init.scope\"")}); true {
		var out bytes.Buffer
		code := runAsSite(runAsSiteScopedWords, &out, plainRoots("/r1"), f.ops())
		line, ok := RunAsSiteRefusalLine(out.String(), testMark)
		if code != RunAsSiteRefused || !ok || !strings.Contains(line, "inside the site's limits") || !strings.Contains(line, "systemctl status celiksite_7.slice") ||
			strings.Join(f.calls, "|") != "lock|scope "+testScope+" celiksite_7.slice true" {
			t.Errorf("the scope: %d %q %q", code, out.String(), f.calls)
		}
	}
	// NoNewPrivileges comes before the account changes.
	if f := (&fakeRunAsSite{nnpErr: errors.New("x"), tables: [][]MountLine{{{ID: 1, MountPoint: "/"}}}}); true {
		var out bytes.Buffer
		runAsSite(runAsSiteWords, &out, plainRoots("/r1"), f.ops())
		if got := strings.Join(f.calls, "|"); strings.Contains(got, "drop ") || !strings.HasSuffix(got, "build|nnp") {
			t.Errorf("no new privileges: %q", f.calls)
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

// runAsSiteTestAccount is the kernel tests' account name (uid and group
// runAsSiteTestUID); testSecret is what the hidden paths hold.
const (
	runAsSiteTestAccount = "r4ctest"
	testSecret           = "r4c6-secret-content"
)

// testStepView makes a task view of the kernel tests' account whose folders
// are below base (never the server's /tmp or /var/tmp): two private folders
// holding a file each before the start, the account's own passwd and group
// files (root's, mode 0644) bound over /etc/passwd and /etc/group (in the
// step's namespace only), and four hidden paths: a folder holding a file and
// a mount of its own, a file, a link to a folder and one that does not exist.
func testStepView(t *testing.T, base string) sitesandbox.StepView {
	t.Helper()
	id := strconv.Itoa(runAsSiteTestUID)
	v := sitesandbox.StepView{PrivateTmp: []string{base + "/tmp", base + "/vartmp"}, ProcHidePID: "invisible"}
	for _, p := range v.PrivateTmp {
		if err := os.MkdirAll(p, 0o1777); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p+"/server-file", []byte("the server's"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	files := map[string]string{
		base + "/acct/passwd":                 "root:x:0:0:root:/root:/usr/sbin/nologin\n" + runAsSiteTestAccount + ":x:" + id + ":" + id + "::/:/usr/sbin/nologin\n",
		base + "/acct/group":                  "root:x:0:\n" + runAsSiteTestAccount + ":x:" + id + ":\n",
		base + "/hidden/folder/secret":        testSecret,
		base + "/hidden/file":                 testSecret,
		base + "/hidden/linked-target/secret": testSecret,
	}
	for p, content := range files {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(base+"/hidden/linked-target", base+"/hidden/link"); err != nil {
		t.Fatal(err)
	}
	mountOrFail(t, "r4c6below", base+"/hidden/folder/mounted", "tmpfs", 0)
	if err := os.WriteFile(base+"/hidden/folder/mounted/secret", []byte(testSecret), 0o644); err != nil {
		t.Fatal(err)
	}
	v.ReadOnlyBinds = []sitesandbox.StepBind{{Source: base + "/acct/passwd", Target: "/etc/passwd"}, {Source: base + "/acct/group", Target: "/etc/group"}}
	v.Hidden = []string{base + "/hidden/folder", base + "/hidden/file", base + "/hidden/link", base + "/hidden/none"}
	return v
}

// runAsSiteCmd is this test binary as the step with roots, a view and argv,
// as the Agent starts it (own process group, SIGKILL at the parent's death).
func runAsSiteCmd(t *testing.T, roots []string, view sitesandbox.StepView, uid int, env []string, argv ...string) *exec.Cmd {
	t.Helper()
	args, err := RunAsSiteArgs(RunAsSiteRequest{UID: uint32(uid), GID: uint32(uid), Account: runAsSiteTestAccount, Dir: "/", Program: argv[0], Argv: argv, Mark: testMark})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(view)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("/proc/self/exe")
	cmd.Args = append([]string{"sandbox-helper"}, args...)
	cmd.Env = append([]string{runAsSiteTestRoots + "=" + strings.Join(roots, ":"), runAsSiteTestView + "=" + string(raw)}, env...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true, Pdeathsig: syscall.SIGKILL}
	return cmd
}

// startRunAsSite starts runAsSiteCmd and ends it with the test.
func startRunAsSite(t *testing.T, roots []string, view sitesandbox.StepView, uid int, env []string, argv ...string) *exec.Cmd {
	t.Helper()
	cmd := runAsSiteCmd(t, roots, view, uid, env, argv...)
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

	cmd := startRunAsSite(t, []string{sb, ftp, "?" + acc, late}, testStepView(t, base), runAsSiteTestUID, []string{"MYSQL_PWD=exactly this", "HOME=/"}, "/usr/bin/sleep", "300")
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

	cmd := startRunAsSite(t, []string{"?" + acc}, testStepView(t, base), runAsSiteTestUID, nil, "/usr/bin/sleep", "300")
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

// runShellAs runs a shell script as uid (no supplementary groups) in the
// server's namespace, as a site's PHP or task of the same account would, and
// returns what it wrote (its failures are the test's to read).
func runShellAs(t *testing.T, uid int, script string, args ...string) string {
	t.Helper()
	cmd := exec.Command("/bin/sh", append([]string{"-c", script, "sh"}, args...)...)
	cmd.Env = []string{"PATH=/usr/bin:/bin"}
	cmd.Dir = "/"
	cmd.SysProcAttr = &syscall.SysProcAttr{Credential: &syscall.Credential{Uid: uint32(uid), Gid: uint32(uid), Groups: []uint32{}}}
	out, _ := cmd.CombinedOutput()
	return string(out)
}

// The kernel test of part 1 of R4c6: through the command's root and folder,
// read from outside by a process of the same account in the server's
// namespace, the command sees what a scheduled task of the site sees and no
// more: no /proc/1/mountinfo (a /proc of its own showing only the account's
// processes), the account's own passwd and group files, every hidden path
// (a folder with a mount below it, a file, a link to a folder) a node no one
// but root can open, and private /tmp and /var/tmp that start empty and whose
// files never land on the server's. The command's own table holds the view.
func TestRunAsSiteGivesATasksView(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("needs root: it mounts, enters a mount namespace and runs a process as another uid (CI runs as an ordinary account)")
	}
	base := t.TempDir()
	mountOrFail(t, "r4c6", base, "tmpfs", 0)
	t.Cleanup(func() { _ = unix.Unmount(base, unix.MNT_DETACH) })
	// The account reaches base from outside (t.TempDir's own folder is
	// root's 0700; TMPDIR itself must let others pass).
	for _, d := range []string{base, filepath.Dir(base)} {
		if err := os.Chmod(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if out := runShellAs(t, runAsSiteTestUID, `test -x "$1" && echo yes`, base); strings.TrimSpace(out) != "yes" {
		t.Fatalf("the test account cannot reach %s: TMPDIR must be a folder others may pass through", base)
	}
	hostProc := topMount(ParseMountLines(readFile(t, "/proc/self/mountinfo")), "/proc").SuperOptions
	view := testStepView(t, base)
	cmd := startRunAsSite(t, nil, view, runAsSiteTestUID, nil, "/usr/bin/sleep", "300")
	pid := strconv.Itoa(cmd.Process.Pid)
	waitExec(t, cmd.Process.Pid, "/usr/bin/sleep")
	root := "/proc/" + pid + "/root"

	// The server's own first process and its table: absent, through the
	// command's root and its folder.
	for _, door := range []string{root, "/proc/" + pid + "/cwd"} {
		if out := runShellAs(t, runAsSiteTestUID, `cat "$1/proc/1/mountinfo" >/dev/null 2>&1 && echo READ; ls "$1/proc" | grep -c '^1$'`, door); strings.Contains(out, "READ") || strings.TrimSpace(out) != "0" {
			t.Errorf("the server's first process shows through %s: %q", door, out)
		}
		if got, want := runShellAs(t, runAsSiteTestUID, `cat "$1/etc/passwd"`, door), readFile(t, base+"/acct/passwd"); got != want {
			t.Errorf("/etc/passwd through %s:\n%s\nwant\n%s", door, got, want)
		}
	}
	// Only the account's processes are listed.
	out := runShellAs(t, runAsSiteTestUID, `for p in "$1"/proc/[0-9]*; do awk '/^Uid:/{print $2}' "$p/status" 2>/dev/null; done | sort -u`, root)
	if strings.TrimSpace(out) != strconv.Itoa(runAsSiteTestUID) {
		t.Errorf("the command's /proc lists other accounts' processes: %q", out)
	}
	// The account's own view of the groups.
	if got, want := runShellAs(t, runAsSiteTestUID, `cat "$1/etc/group"`, root), readFile(t, base+"/acct/group"); got != want {
		t.Errorf("/etc/group through the command's root:\n%s", got)
	}
	// The hidden paths answer as in a task: refused, nothing listed, nothing
	// read. (The link itself is not followed here: an absolute link read
	// through /proc/<pid>/root resolves in the reader's own root; the folder
	// it names is the one covered.)
	for _, p := range []string{"/hidden/folder", "/hidden/folder/secret", "/hidden/folder/mounted/secret", "/hidden/file", "/hidden/linked-target", "/hidden/linked-target/secret"} {
		out := runShellAs(t, runAsSiteTestUID, `cat "$1" 2>&1; ls -A "$1" 2>&1`, root+base+p)
		if strings.Contains(out, testSecret) || strings.Contains(out, "\nsecret\n") || strings.HasPrefix(out, "secret\n") || !strings.Contains(out, "ermission denied") {
			t.Errorf("%s through the command's root: %q", p, out)
		}
	}
	// Private /tmp and /var/tmp: empty at the start, written there, never on
	// the server's.
	for _, p := range view.PrivateTmp {
		out := runShellAs(t, runAsSiteTestUID, `ls -A "$1"; echo from-the-command > "$1/x" && cat "$1/x"`, root+p)
		if strings.TrimSpace(out) != "from-the-command" {
			t.Errorf("%s through the command's root: %q", p, out)
		}
		if _, err := os.Stat(p + "/x"); err == nil {
			t.Errorf("a file written to %s through the command landed on the server's", p)
		}
		if _, err := os.Stat(p + "/server-file"); err != nil {
			t.Errorf("the server's %s lost its file: %v", p, err)
		}
	}
	// The command's own table holds the view (read by the same account).
	table := ParseMountLines(readAs(t, runAsSiteTestUID, "/proc/"+pid+"/mountinfo"))
	for _, p := range append([]string{"/proc", "/etc/passwd", "/etc/group", base + "/hidden/folder", base + "/hidden/file", base + "/hidden/linked-target"}, view.PrivateTmp...) {
		if topMount(table, p) == nil || topMount(table, p).MountPoint != p {
			t.Errorf("%s is not a mount of the command's view", p)
		}
	}
	if top := topMount(table, "/proc"); top == nil || !hasOption(top.SuperOptions, "hidepid=invisible") {
		t.Errorf("the command's /proc: %+v", top)
	}
	for _, m := range table {
		if m.MountPoint == base+"/hidden/folder/mounted" {
			t.Errorf("a mount below a hidden path stays in the command's table")
		}
	}
	// The server's own view is unchanged.
	host := ParseMountLines(readFile(t, "/proc/self/mountinfo"))
	for _, p := range append([]string{base + "/hidden/folder", base + "/hidden/file", "/etc/passwd"}, view.PrivateTmp...) {
		if top := topMount(host, p); top != nil && top.MountPoint == p {
			t.Errorf("the command's view reached the server at %s", p)
		}
	}
	if got := topMount(host, "/proc").SuperOptions; got != hostProc {
		t.Errorf("the server's /proc changed: %q, was %q", got, hostProc)
	}
	if readFile(t, base+"/hidden/folder/secret") != testSecret {
		t.Errorf("the server's hidden folder changed")
	}
}

// A view that cannot be held runs nothing: an account file that does not
// name the account, one another account can change, and a link where the
// file should be are refused with the marked line before anything changes.
func TestRunAsSiteRefusesAViewItCannotHold(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("needs root: it runs the step (CI runs as an ordinary account)")
	}
	base := t.TempDir()
	mountOrFail(t, "r4c6bad", base, "tmpfs", 0)
	t.Cleanup(func() { _ = unix.Unmount(base, unix.MNT_DETACH) })
	for name, spoil := range map[string]func(v sitesandbox.StepView){
		"another account": func(v sitesandbox.StepView) {
			_ = os.WriteFile(v.ReadOnlyBinds[0].Source, []byte("someone:x:61099:61099::/:/bin/sh\n"), 0o644)
		},
		"writable by others": func(v sitesandbox.StepView) { _ = os.Chmod(v.ReadOnlyBinds[0].Source, 0o666) },
		"a link": func(v sitesandbox.StepView) {
			_ = os.Remove(v.ReadOnlyBinds[1].Source)
			_ = os.Symlink("/etc/group", v.ReadOnlyBinds[1].Source)
		},
		"missing": func(v sitesandbox.StepView) { _ = os.Remove(v.ReadOnlyBinds[0].Source) },
		// R4c8 (the re-read's M3): a file another account owns, though no one
		// but its owner can write it.
		"another account's file": func(v sitesandbox.StepView) { _ = os.Chown(v.ReadOnlyBinds[0].Source, 61099, 61099) },
	} {
		dir := base + "/" + strings.ReplaceAll(name, " ", "-")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		view := testStepView(t, dir)
		spoil(view)
		marker := dir + "/ran"
		out, err := runAsSiteCmd(t, nil, view, runAsSiteTestUID, nil, "/usr/bin/touch", marker).CombinedOutput()
		var exit *exec.ExitError
		line, ok := RunAsSiteRefusalLine(string(out), testMark)
		if !errors.As(err, &exit) || exit.ExitCode() != RunAsSiteRefused || !ok || !strings.Contains(line, "own copy of the account files is not ready") {
			t.Errorf("%s: %v: %s", name, err, out)
		}
		// Nothing changed on the server before the refusal: no private
		// folder was mounted (the check comes before the namespace).
		if _, err := os.Stat(view.PrivateTmp[0] + "/server-file"); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		if _, err := os.Stat(marker); err == nil {
			t.Errorf("%s: the command ran", name)
		}
	}
}

// (R4c6) The read-back is the step's own table, not what the build meant to
// do: a /proc whose options the kernel shows otherwise than asked (hidepid=2
// is shown as hidepid=invisible) is refused, and nothing runs.
func TestRunAsSiteRefusesAViewItsTableDoesNotShow(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("needs root: it runs the step (CI runs as an ordinary account)")
	}
	base := t.TempDir()
	mountOrFail(t, "r4c6back", base, "tmpfs", 0)
	t.Cleanup(func() { _ = unix.Unmount(base, unix.MNT_DETACH) })
	view := testStepView(t, base)
	view.ProcHidePID = "2"
	marker := base + "/ran"
	out, err := runAsSiteCmd(t, nil, view, runAsSiteTestUID, nil, "/usr/bin/touch", marker).CombinedOutput()
	var exit *exec.ExitError
	line, ok := RunAsSiteRefusalLine(string(out), testMark)
	if !errors.As(err, &exit) || exit.ExitCode() != RunAsSiteRefused || !ok || !strings.Contains(line, "/proc is not a new instance with hidepid=2") {
		t.Errorf("%v: %s", err, out)
	}
	if _, err := os.Stat(marker); err == nil {
		t.Error("the command ran")
	}
}

// (R4c6) checkStepView refuses each table that is not the view: a hidden
// path not covered by the step's node, covered writable, with a mount left
// below it, and a /proc that is the old instance or lacks the option.
func TestTheStepViewsReadBackRefusesWhatIsNotTheView(t *testing.T) {
	const nodes = "0:99"
	v := sitesandbox.StepView{ProcHidePID: "invisible"}
	hidden := []hiddenStepPath{{real: "/srv/hidden", node: "/tmp/d"}}
	line := func(id, parent int, dev, root, at, opts, fs, super string) MountLine {
		return MountLine{ID: id, Parent: parent, Device: dev, Root: root, MountPoint: at, Options: opts, FSType: fs, SuperOptions: super}
	}
	good := []MountLine{
		line(1, 0, "8:1", "/", "/", "rw", "ext4", "rw"),
		line(2, 1, nodes, "/d", "/srv/hidden", "ro,nosuid,nodev,noexec", "tmpfs", "rw"),
		line(9, 1, "0:50", "/", "/proc", "rw,nosuid,nodev,noexec", "proc", "rw,hidepid=invisible"),
	}
	if err := checkStepView(good, v, nil, hidden, nodes, 3); err != nil {
		t.Fatalf("the view itself: %v", err)
	}
	for name, table := range map[string][]MountLine{
		"not covered":    {good[0], good[2]},
		"another device": {good[0], line(2, 1, "0:98", "/d", "/srv/hidden", "ro", "tmpfs", "rw"), good[2]},
		"another node":   {good[0], line(2, 1, nodes, "/f", "/srv/hidden", "ro", "tmpfs", "rw"), good[2]},
		"writable":       {good[0], line(2, 1, nodes, "/d", "/srv/hidden", "rw,nosuid", "tmpfs", "rw"), good[2]},
		"mount below":    {good[0], good[1], line(4, 2, "8:1", "/x", "/srv/hidden/x", "rw", "ext4", "rw"), good[2]},
		"old /proc":      {good[0], good[1], line(3, 1, "0:50", "/", "/proc", "rw", "proc", "rw,hidepid=invisible")},
		"no option":      {good[0], good[1], line(9, 1, "0:50", "/", "/proc", "rw", "proc", "rw")},
		"mount in /proc": {good[0], good[1], good[2], line(10, 9, "0:51", "/", "/proc/sys/fs/binfmt_misc", "rw", "binfmt_misc", "rw")},
	} {
		if err := checkStepView(table, v, nil, hidden, nodes, 3); err == nil {
			t.Errorf("%s: taken", name)
		}
	}
	// R4c8 (the re-read's M4): a private folder must be empty: a memory file
	// system that already holds a file is not the step's own.
	if os.Geteuid() != 0 {
		return
	}
	tmp := filepath.Join(t.TempDir(), "tmp")
	if err := os.Mkdir(tmp, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(tmp, 0o777|os.ModeSticky); err != nil {
		t.Fatal(err)
	}
	pv := sitesandbox.StepView{PrivateTmp: []string{tmp}}
	withTmp := []MountLine{good[0], line(5, 1, "0:60", "/", tmp, "rw,nosuid,nodev", "tmpfs", "rw,mode=1777")}
	if err := checkStepView(withTmp, pv, nil, nil, nodes, 3); err != nil {
		t.Fatalf("an empty private folder: %v", err)
	}
	if err := os.WriteFile(filepath.Join(tmp, "left"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := checkStepView(withTmp, pv, nil, nil, nodes, 3); err == nil || !strings.Contains(err.Error(), "is not empty") {
		t.Fatalf("a private folder that holds a file: %v", err)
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
	args, err := RunAsSiteArgs(RunAsSiteRequest{UID: runAsSiteTestUID, GID: runAsSiteTestUID, Account: runAsSiteTestAccount, Dir: "/", Program: "/usr/bin/touch", Argv: []string{"touch", marker}, Mark: testMark})
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(setpriv, append([]string{"--bounding-set=-sys_admin", "--inh-caps=-sys_admin", "--", self}, args...)...)
	cmd.Env = []string{runAsSiteTestRoots + "=", runAsSiteTestView + `={"PrivateTmp":["/nonexistent-r4c6"]}`}
	out, err := cmd.CombinedOutput()
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != RunAsSiteRefused {
		t.Fatalf("%v: %s", err, out)
	}
	if line, ok := RunAsSiteRefusalLine(string(out), testMark); !ok || !strings.Contains(line, "does not let the command have a mount table of its own") || strings.Count(strings.TrimSpace(string(out)), "\n") != 0 {
		t.Fatalf("%s", out)
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("the command ran")
	}
}
