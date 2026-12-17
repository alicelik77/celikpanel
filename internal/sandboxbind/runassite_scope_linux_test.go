//go:build linux

package sandboxbind

import (
	"bufio"
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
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

// The call the step sends is one whole D-Bus method call that names
// StartTransientUnit and carries the scope's properties; nothing follows it.
func TestStepScopeMessageIsOneStartTransientUnit(t *testing.T) {
	for _, r := range []RunAsSiteRequest{
		{Scope: testScope, Slice: "celiksite_7.slice", DenyPorts: true},
		{Scope: testScope, Slice: StepFixedSlice},
	} {
		msg := stepScopeMessage(r, 4242)
		reader := bufio.NewReader(bytes.NewReader(msg))
		m, err := readDBusMessage(reader)
		if err != nil || m.kind != dbusMethodCall {
			t.Fatalf("%+v: %+v %v", r, m, err)
		}
		if _, err := reader.ReadByte(); !errors.Is(err, io.EOF) {
			t.Fatalf("%+v: bytes after the message", r)
		}
		for _, want := range []string{"StartTransientUnit", "ssa(sv)a(sa(sv))", testScope, "IPAddressDeny", "a(iayu)", "PIDs", "CollectMode", "inactive-or-failed",
			StepScopeSlice(r.Slice)} {
			if !bytes.Contains(msg, []byte(want)) {
				t.Errorf("%+v: %q is missing", r, want)
			}
		}
		if bytes.Contains(msg, []byte("SocketBindDeny")) != r.DenyPorts {
			t.Errorf("%+v: the port rule", r)
		}
		if bytes.Contains(msg, []byte("MemoryMax")) != (r.Slice == StepFixedSlice) || bytes.Contains(msg, []byte("TasksMax")) != (r.Slice == StepFixedSlice) {
			t.Errorf("%+v: the fixed limits belong to the fixed scope only", r)
		}
	}
}

// testDBusAnswer is a message as systemd sends one: kind, an error name
// (none: ""), the serial it replies to (0: no such field) and a body text
// (none: ""; else signature "s").
func testDBusAnswer(kind byte, errorName string, replySerial uint32, text string) []byte {
	var body dbusWriter
	if text != "" {
		body.str(text)
	}
	var h dbusWriter
	h.b = append(h.b, 'l', kind, 1, 1)
	h.u32(uint32(len(body.b)))
	h.u32(7)
	h.array(8, func() {
		if errorName != "" {
			h.align(8)
			h.b = append(h.b, 4)
			h.sig("s")
			h.str(errorName)
		}
		if replySerial != 0 {
			h.align(8)
			h.b = append(h.b, 5)
			h.sig("u")
			h.u32(replySerial)
		}
		if text != "" {
			h.align(8)
			h.b = append(h.b, 8)
			h.sig("g")
			h.sig("s")
		}
	})
	h.align(8)
	return append(h.b, body.b...)
}

// testDBusSignal is a signal (systemd sends JobNew, UnitNew and the like
// before its reply) with a path, an interface, a member and size bytes of
// body.
func testDBusSignal(size int) []byte {
	var h dbusWriter
	h.b = append(h.b, 'l', 4, 1, 1)
	h.u32(uint32(size))
	h.u32(9)
	h.array(8, func() {
		for _, f := range []struct {
			code      byte
			sig, text string
		}{{1, "o", "/org/freedesktop/systemd1"}, {2, "s", "org.freedesktop.systemd1.Manager"}, {3, "s", "JobNew"}} {
			h.align(8)
			h.b = append(h.b, f.code)
			h.sig(f.sig)
			h.str(f.text)
		}
		h.align(8)
		h.b = append(h.b, 8)
		h.sig("g")
		h.sig("ay")
	})
	h.align(8)
	return append(h.b, make([]byte, size)...)
}

// systemd's answers: an error with its name and text, a return; another
// message before them is skipped by the caller (its reply serial).
func TestStepScopeReadsSystemdsAnswer(t *testing.T) {
	answer := func(kind byte, errorName, text string) []byte { return testDBusAnswer(kind, errorName, 1, text) }
	m, err := readDBusMessage(bufio.NewReader(bytes.NewReader(answer(dbusError, "org.freedesktop.systemd1.UnitExists", "Unit celikstep-x.scope already exists."))))
	if err != nil || m.kind != dbusError || m.replySerial != 1 || m.errorName != "org.freedesktop.systemd1.UnitExists" || m.errorText != "Unit celikstep-x.scope already exists." {
		t.Fatalf("%+v %v", m, err)
	}
	m, err = readDBusMessage(bufio.NewReader(bytes.NewReader(answer(dbusMethodReturn, "", ""))))
	if err != nil || m.kind != dbusMethodReturn || m.replySerial != 1 {
		t.Fatalf("%+v %v", m, err)
	}
	big := answer(dbusMethodReturn, "", "")
	big[0] = 'B'
	if _, err := readDBusMessage(bufio.NewReader(bytes.NewReader(big))); err == nil {
		t.Fatal("a big-endian answer was read")
	}
}

// The proof: the process's cgroup line is exactly the scope's, and the
// limits hold: the fixed scope's own, a site's slice with a memory and a
// process limit. Anything else is refused.
func TestStepScopeProofRefusesWhatIsNotTheScope(t *testing.T) {
	oldRoot, oldWait := stepCgroupRoot, stepScopeWait
	t.Cleanup(func() { stepCgroupRoot, stepScopeWait = oldRoot, oldWait })
	stepCgroupRoot, stepScopeWait = t.TempDir(), 100*time.Millisecond
	write := func(rel, content string) {
		p := filepath.Join(stepCgroupRoot, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	site := RunAsSiteRequest{Scope: testScope, Slice: "celiksite_7.slice"}
	fixed := RunAsSiteRequest{Scope: testScope, Slice: StepFixedSlice}
	cgroup := filepath.Join(t.TempDir(), "cgroup")
	for line, want := range map[string]RunAsSiteRequest{"0::/celiksite_7.slice/" + testScope: site, "0::/system.slice/" + testScope: fixed} {
		_ = os.WriteFile(cgroup, []byte(line+"\n"), 0o644)
		if err := waitInStepScope(want, cgroup); err != nil {
			t.Fatalf("%s: %v", line, err)
		}
	}
	for _, line := range []string{"0::/system.slice/celikpanel-agent.service", "0::/celiksite_7.slice/" + testScope + "/x", "0::/celiksite_8.slice/" + testScope, "", "0::/init.scope"} {
		_ = os.WriteFile(cgroup, []byte(line+"\n"), 0o644)
		if err := waitInStepScope(site, cgroup); err == nil {
			t.Errorf("%q taken", line)
		}
	}
	// A site's slice: its file is the proof (as a task's
	// ConditionPathExists=), never a number: the owner's own drop-in may lift
	// a limit (D-022, D-031), and a task of the site has no more then.
	oldUnits := stepSliceUnitDir
	t.Cleanup(func() { stepSliceUnitDir = oldUnits })
	stepSliceUnitDir = t.TempDir()
	write("celiksite_7.slice/memory.max", "max")
	write("celiksite_7.slice/pids.max", "max")
	if err := checkStepScopeLimits(site); err == nil || !strings.Contains(err.Error(), "has no file") {
		t.Errorf("a slice without its file: %v", err)
	}
	if err := os.Mkdir(filepath.Join(stepSliceUnitDir, "celiksite_7.slice"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := checkStepSliceFile(site); err == nil {
		t.Error("a folder was taken for the slice's file")
	}
	_ = os.Remove(filepath.Join(stepSliceUnitDir, "celiksite_7.slice"))
	if err := os.WriteFile(filepath.Join(stepSliceUnitDir, "celiksite_7.slice"), []byte("[Slice]\nMemoryMax=256M\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := checkStepScopeLimits(site); err != nil {
		t.Fatalf("a site's slice with its file, a limit lifted by the owner's drop-in: %v", err)
	}
	if err := checkStepSliceFile(fixed); err != nil {
		t.Fatalf("the fixed scope has no slice file to prove: %v", err)
	}
	if err := checkStepScopeLimits(RunAsSiteRequest{Scope: testScope, Slice: "celiksite_9.slice"}); err == nil {
		t.Error("a slice that is not there was taken")
	}
	write("system.slice/"+testScope+"/memory.max", strconv.Itoa(StepFixedMemoryMax))
	write("system.slice/"+testScope+"/pids.max", strconv.Itoa(StepFixedTasksMax))
	if err := checkStepScopeLimits(fixed); err != nil {
		t.Fatalf("the fixed scope: %v", err)
	}
	write("system.slice/"+testScope+"/memory.max", "max")
	if err := checkStepScopeLimits(fixed); err == nil {
		t.Error("a fixed scope without its memory limit was taken")
	}
}

// requireSystemdForScope skips where the step cannot ask systemd itself.
func requireSystemdForScope(t *testing.T) {
	t.Helper()
	if os.Geteuid() != 0 {
		t.Skip("needs root: the step asks systemd for a scope (CI runs as an ordinary account)")
	}
	if _, err := os.Stat(systemdPrivateSocket); err != nil {
		t.Skip("systemd does not run this system")
	}
	if raw, err := os.ReadFile("/sys/fs/cgroup/cgroup.controllers"); err != nil || !strings.Contains(string(raw), "memory") || !strings.Contains(string(raw), "pids") {
		t.Skip("no unified hierarchy with the memory and pids controllers")
	}
}

// stepNetProbe sends one UDP packet to 127.0.0.1 (IPAddressDeny=any: EPERM;
// a TCP connection would only hang, its packets dropped) and binds a TCP port
// of 127.0.0.1 (SocketBindDeny=any: EPERM).
const stepNetProbe = `import socket, errno
def probe(name, f):
    try:
        f()
        print(name, "ok")
    except OSError as e:
        print(name, errno.errorcode.get(e.errno, e.errno))
probe("udp", lambda: socket.socket(socket.AF_INET, socket.SOCK_DGRAM).sendto(b"x", ("127.0.0.1", 9)))
probe("bind", lambda: socket.socket().bind(("127.0.0.1", 18099)))`

// newTestScope is a fresh step scope's name.
func newTestScope() string {
	raw := make([]byte, 8)
	_, _ = rand.Read(raw)
	return StepScopePrefix + hex.EncodeToString(raw) + ".scope"
}

// scopedStepCmd is the step with a scope (no roots, the account's view below
// base) running argv as the kernel tests' account.
func scopedStepCmd(t *testing.T, base string, scope, slice string, argv ...string) *exec.Cmd {
	t.Helper()
	view := testStepView(t, base)
	view.Hidden = nil
	args, err := RunAsSiteArgs(RunAsSiteRequest{UID: runAsSiteTestUID, GID: runAsSiteTestUID, Account: runAsSiteTestAccount, Dir: "/", Program: argv[0], Argv: argv, Mark: testMark,
		Scope: scope, Slice: slice, DenyPorts: true})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(view)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("/proc/self/exe")
	cmd.Args = append([]string{"sandbox-helper"}, args...)
	cmd.Env = []string{runAsSiteTestRoots + "=", runAsSiteTestView + "=" + string(raw)}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true, Pdeathsig: syscall.SIGKILL}
	return cmd
}

// (R4c8) With the real systemd: the step joins the fixed scope before it
// runs anything; the command finds itself there, with NoNewPrivileges and the
// scope's own memory and process limits; the scope is gone once the step
// ended. A site's slice whose file is missing is refused before systemd is
// asked (it would make an empty one), and nothing runs.
func TestRunAsSiteJoinsItsScope(t *testing.T) {
	requireSystemdForScope(t)
	if _, err := os.Stat("/usr/bin/python3"); err != nil {
		t.Skip("the network probe needs /usr/bin/python3")
	}
	base := t.TempDir()
	mountOrFail(t, "r4c8scope", base, "tmpfs", 0)
	t.Cleanup(func() { _ = unix.Unmount(base, unix.MNT_DETACH) })
	scope := newTestScope()
	dir := "/sys/fs/cgroup/system.slice/" + scope
	out, err := scopedStepCmd(t, base, scope, StepFixedSlice, "/bin/sh", "-c",
		"cat /proc/self/cgroup; grep ^NoNewPrivs /proc/self/status; cat "+dir+"/memory.max "+dir+"/pids.max; "+
			"/usr/bin/python3 -c \"$1\"; grep -F ' "+base+"/tmp ' /proc/self/mountinfo | grep -o 'size=[0-9]*k'", "sh", stepNetProbe).CombinedOutput()
	want := "0::/system.slice/" + scope + "\nNoNewPrivs:\t1\n" + strconv.Itoa(StepFixedMemoryMax) + "\n" + strconv.Itoa(StepFixedTasksMax) + "\n" +
		"udp EPERM\nbind EPERM\nsize=65536k\n"
	if err != nil || string(out) != want {
		t.Fatalf("%v\n%s\nwant\n%s", err, out, want)
	}
	for i := 0; i < 100; i++ {
		if _, err := os.Stat(dir); errors.Is(err, os.ErrNotExist) {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if _, err := os.Stat(dir); err == nil {
		t.Errorf("the scope %s stayed after the step", scope)
	}

	slice := "celiksite_1999912.slice"
	t.Cleanup(func() { _ = exec.Command("systemctl", "stop", slice).Run() })
	base2 := t.TempDir()
	mountOrFail(t, "r4c8scope2", base2, "tmpfs", 0)
	t.Cleanup(func() { _ = unix.Unmount(base2, unix.MNT_DETACH) })
	marker := base2 + "/ran"
	out, err = scopedStepCmd(t, base2, newTestScope(), slice, "/usr/bin/touch", marker).CombinedOutput()
	var exit *exec.ExitError
	line, ok := RunAsSiteRefusalLine(string(out), testMark)
	if !errors.As(err, &exit) || exit.ExitCode() != RunAsSiteRefused || !ok || !strings.Contains(line, "has no file") {
		t.Fatalf("a slice without its file: %v %s", err, out)
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("the command ran")
	}
	if _, err := os.Stat("/sys/fs/cgroup/" + slice); err == nil {
		t.Error("systemd was asked for a slice without its file (it made it empty)")
	}
}

// (R4c8, the R4c7 re-read's F7) A hidden path below another hidden folder is
// covered once, by that folder, in either order; the same path twice once; a
// file is no folder, and a name that only begins like a folder is not below
// it.
func TestTheStepCoversAHiddenPathOnce(t *testing.T) {
	dir, file := "/n/d", "/n/f"
	for _, tc := range []struct {
		in   []hiddenStepPath
		want string
	}{
		{[]hiddenStepPath{{"/srv/a/b", dir}, {"/srv/a", dir}}, "/srv/a"},
		{[]hiddenStepPath{{"/srv/a", dir}, {"/srv/a/b/c", file}}, "/srv/a"},
		{[]hiddenStepPath{{"/srv/a", dir}, {"/srv/a", dir}}, "/srv/a"},
		{[]hiddenStepPath{{"/srv/a", file}, {"/srv/a/b", dir}}, "/srv/a /srv/a/b"},
		{[]hiddenStepPath{{"/srv/a", dir}, {"/srv/ab", dir}}, "/srv/a /srv/ab"},
	} {
		var got []string
		for _, h := range stepHiddenOnce(tc.in, dir) {
			got = append(got, h.real)
		}
		if strings.Join(got, " ") != tc.want {
			t.Errorf("%v: %v, want %s", tc.in, got, tc.want)
		}
	}
}
