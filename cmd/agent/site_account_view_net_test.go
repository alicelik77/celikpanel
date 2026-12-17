package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"reflect"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/sandboxbind"
	"github.com/alicelik/celikpanel/internal/sitesandbox"
	"github.com/alicelik/celikpanel/internal/transport"
)

// resetAccountViewRepairState starts a test with the repair on and no
// episode, and leaves it so.
func resetAccountViewRepairState(t *testing.T) {
	t.Helper()
	reset := func() {
		accountViewOff.Lock()
		accountViewOff.report = nil
		accountViewOff.Unlock()
		accountViewOwingMu.Lock()
		accountViewEpisodes = map[string]*accountViewEpisode{}
		accountViewOwingMu.Unlock()
		accountViewOthersNamed = map[string]bool{}
	}
	reset()
	t.Cleanup(reset)
}

// fakeRepairMarks are the marks of the fake server (third fix round, B3):
// its views lie on its root file system (8:1), so a view's mount shows its
// path below sitesandbox.AccountViewRoot as its root, and the hidden-file
// node lies on /run's file system (0:25).
var fakeRepairMarks = sandboxbind.RepairMarks{
	ViewsDevice: "8:1", ViewsRoot: sitesandbox.AccountViewRoot,
	NodeDevice: "0:25", NodeRoot: strings.TrimPrefix(sandboxbind.HiddenFileNode, "/run"),
}

// fakeServerTables are the server's two mount tables of the net's tests.
// Third fix round: read marks the repair's own mounts with the product's
// RepairMarks.Owns and fakeRepairMarks, as sandboxbind.ServerMounts does on
// a server (before, the net needed no mark: it took every new mount), and
// off checks the id it is given as TakeOffServerMount does.
type fakeServerTables struct {
	mu        sync.Mutex
	mounts    []sandboxbind.ServerMount
	next      int
	takeOff   []string
	refuse    bool
	failReads int
}

// add stacks a mount on path of the root file system (8:1) showing root.
func (f *fakeServerTables) add(table, path, root string) int {
	return f.addOn(table, path, "8:1", root)
}

// addNode stacks the hidden-file node on path.
func (f *fakeServerTables) addNode(table, path string) int {
	return f.addOn(table, path, fakeRepairMarks.NodeDevice, fakeRepairMarks.NodeRoot)
}

func (f *fakeServerTables) addOn(table, path, device, root string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.next++
	// Stacked as the kernel stacks them: on the uppermost mount at path.
	parent := 20
	for _, m := range f.mounts {
		if m.Table == table && m.Line.MountPoint == path {
			parent = m.Line.ID
		}
	}
	f.mounts = append(f.mounts, sandboxbind.ServerMount{Table: table, Line: sandboxbind.MountLine{ID: 1000 + f.next, Parent: parent, MountPoint: path, Device: device, Root: root}})
	return 1000 + f.next
}

// setRoot changes a mount's root as the kernel does when its source is
// replaced ("//deleted" added).
func (f *fakeServerTables) setRoot(id int, root string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for i := range f.mounts {
		if f.mounts[i].Line.ID == id {
			f.mounts[i].Line.Root = root
		}
	}
}

func (f *fakeServerTables) read() ([]sandboxbind.ServerMount, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.failReads > 0 {
		f.failReads--
		return nil, errors.New("/proc/self/mountinfo: cannot allocate memory")
	}
	out := append([]sandboxbind.ServerMount{}, f.mounts...)
	for i := range out {
		out[i].Repairs = fakeRepairMarks.Owns(out[i].Line)
	}
	return out, nil
}

// on are the roots of the mounts on path in table, lowest first.
func (f *fakeServerTables) on(table, path string) []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []string
	for _, m := range f.mounts {
		if m.Table == table && m.Line.MountPoint == path {
			out = append(out, m.Line.Root)
		}
	}
	return out
}

// off takes the uppermost "agent" mount at path off (the last one added
// there), as umount2 does, only while it is the mount id names.
func (f *fakeServerTables) off(path string, id int) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.takeOff = append(f.takeOff, path)
	if f.refuse {
		return syscall.EBUSY
	}
	for i := len(f.mounts) - 1; i >= 0; i-- {
		if f.mounts[i].Table == "agent" && f.mounts[i].Line.MountPoint == path {
			if f.mounts[i].Line.ID != id {
				return sandboxbind.ErrNotTheRepairsMount
			}
			f.mounts = append(f.mounts[:i], f.mounts[i+1:]...)
			return nil
		}
	}
	return syscall.EINVAL
}

// journal catches the log of the code under test.
func journal(t *testing.T) *strings.Builder {
	t.Helper()
	var out strings.Builder
	var mu sync.Mutex
	old := log.Writer()
	log.SetOutput(writerFunc(func(p []byte) (int, error) {
		mu.Lock()
		defer mu.Unlock()
		return out.Write(p)
	}))
	t.Cleanup(func() { log.SetOutput(old) })
	return &out
}

type writerFunc func([]byte) (int, error)

func (w writerFunc) Write(p []byte) (int, error) { return w(p) }

// TestTheNetTakesOffWhatAppearedOnTheServersFilesAndSwitchesTheRepairOff
// (R7 second fix round, B2.3): a repair after which the server's own table
// shows the repair's mounts on /etc/passwd (two, stacked on the owner's own)
// has them taken off, the uppermost first, until the uppermost is not the
// repair's; the owner's own mounts on /etc/passwd and /etc/group are never
// touched; the pass stops at once (the next unit is not entered), the repair
// is off for the rest of the Agent's life (a later pass writes the views and
// enters nothing), and the step's answer carries the finding, put right.
// Third fix round: the repair's mounts show a view's path as their root, as
// on a server (they were "/celikpanel-passwd/a/passwd" of a file system
// "0:42" before, which only the time of their appearance told apart).
func TestTheNetTakesOffWhatAppearedOnTheServersFilesAndSwitchesTheRepairOff(t *testing.T) {
	forgetKnownAccountViewUnits(t)
	noRepairPause(t)
	resetAccountViewRepairState(t)
	server := &fakeServerTables{}
	server.add("agent", "/etc/group", "/owner")
	server.add("init", "/etc/group", "/owner")
	server.add("agent", "/etc/passwd", "/owner-passwd")
	covering := &racingProcess{fakeAccountViewProcess: &fakeAccountViewProcess{cgroup: "/a", table: viewRootLine}}
	covering.rebind = func([]sitesandbox.StepBind) error {
		covering.table = viewRootLine + viewPasswdLine + viewGroupLine
		server.add("agent", "/etc/passwd", sitesandbox.AccountViewPasswd("a"))
		server.add("agent", "/etc/passwd", sitesandbox.AccountViewPasswd("a")+"//deleted")
		return nil
	}
	next := &fakeAccountViewProcess{cgroup: "/b", table: viewRootLine}
	refreshed, opened := 0, 0
	ops := accountViewRepairOps{
		refresh: func() error { refreshed++; return nil },
		units: func(context.Context) ([]accountViewTarget, error) {
			return []accountViewTarget{
				{Name: "celikapp-1.service", PID: 10, ControlGroup: "/a", Binds: viewBinds("a")},
				{Name: "celikapp-2.service", PID: 11, ControlGroup: "/b", Binds: viewBinds("b")},
			}, nil
		},
		open: func(pid int) (accountViewProcess, error) {
			opened++
			if pid == 10 {
				return covering, nil
			}
			return next, nil
		},
		server:  server.read,
		takeOff: server.off,
	}
	repairAccountViewsWith(ops, "test")
	if !reflect.DeepEqual(server.takeOff, []string{"/etc/passwd", "/etc/passwd"}) {
		t.Fatalf("taken off %v, want /etc/passwd twice (the stack)", server.takeOff)
	}
	left, _ := server.read()
	if len(left) != 3 || left[2].Line.Root != "/owner-passwd" {
		t.Fatalf("the server's tables now: %+v, want only the owner's three lines", left)
	}
	if len(next.rebound) != 0 {
		t.Fatal("the pass went on to the next unit after the net found a mount on the server's files")
	}
	if !accountViewRepairIsOff() {
		t.Fatal("the repair is still on")
	}
	report := accountViewOffReport()
	if report == nil || !report.PutRight || !reflect.DeepEqual(report.Files, []string{"/etc/passwd"}) || report.At == "" {
		t.Fatalf("the step's finding = %+v, want /etc/passwd put right", report)
	}
	if !accountViewNeedsCheck() {
		t.Fatal("the Agent's read would not ask the Panel to run the step")
	}
	opened = 0
	repairAccountViewsWith(ops, "test")
	if refreshed != 2 || opened != 0 {
		t.Fatalf("a later pass: views written %d times (want 2), %d processes opened (want 0)", refreshed, opened)
	}
}

// TestTheNetSaysWhenItCannotPutTheServersFilesRight (B2.3): a mount the
// Agent cannot take off (umount2 refused, or one in PID 1's table, which is
// not the Agent's namespace) leaves the finding "not put right".
func TestTheNetSaysWhenItCannotPutTheServersFilesRight(t *testing.T) {
	for _, c := range []struct {
		name   string
		table  string
		refuse bool
	}{{"umount2 refused", "agent", true}, {"in PID 1's table only", "init", false}} {
		t.Run(c.name, func(t *testing.T) {
			forgetKnownAccountViewUnits(t)
			resetAccountViewRepairState(t)
			server := &fakeServerTables{refuse: c.refuse}
			p := &racingProcess{fakeAccountViewProcess: &fakeAccountViewProcess{cgroup: "/a", table: viewRootLine}}
			p.rebind = func([]sitesandbox.StepBind) error {
				p.table = viewRootLine + viewPasswdLine + viewGroupLine
				server.add(c.table, "/etc/group", sitesandbox.AccountViewGroup("a"))
				return nil
			}
			repairAccountViewsWith(accountViewRepairOps{
				units: func(context.Context) ([]accountViewTarget, error) {
					return []accountViewTarget{{Name: "celikapp-1.service", PID: 10, ControlGroup: "/a", Binds: viewBinds("a")}}, nil
				},
				open:    func(int) (accountViewProcess, error) { return p, nil },
				server:  server.read,
				takeOff: server.off,
			}, "test")
			report := accountViewOffReport()
			if report == nil || report.PutRight || !reflect.DeepEqual(report.Files, []string{"/etc/group"}) {
				t.Fatalf("the finding = %+v, want /etc/group not put right", report)
			}
		})
	}
}

// TestAPassWithoutTheServersTablesBindsNothing (B2.3): without the server's
// tables at the pass's start the net could not see a mount there, so the
// pass enters no namespace (and the repair stays on for the next pass).
func TestAPassWithoutTheServersTablesBindsNothing(t *testing.T) {
	forgetKnownAccountViewUnits(t)
	resetAccountViewRepairState(t)
	opened := 0
	repairAccountViewsWith(accountViewRepairOps{
		units: func(context.Context) ([]accountViewTarget, error) {
			return []accountViewTarget{{Name: "celikapp-1.service", PID: 10, ControlGroup: "/a", Binds: viewBinds("a")}}, nil
		},
		open: func(int) (accountViewProcess, error) {
			opened++
			return &fakeAccountViewProcess{table: viewRootLine}, nil
		},
		server: func() ([]sandboxbind.ServerMount, error) { return nil, errors.New("no /proc") },
	}, "test")
	if opened != 0 || accountViewRepairIsOff() {
		t.Fatalf("opened %d processes, repair off %v; want none and on", opened, accountViewRepairIsOff())
	}
}

// TestTheNetLeavesEveryOtherMountAndNamesItOnce (R7 third fix round, B3): a
// mount on a watched file that is not the repair's (the owner's bind made
// while a pass runs; the owner's bind from before whose source the owner
// replaced by rename during a pass, so its root changes) is never taken off,
// the repair stays on, nothing is critical, and the journal names each such
// mount once, not at every pass.
func TestTheNetLeavesEveryOtherMountAndNamesItOnce(t *testing.T) {
	forgetKnownAccountViewUnits(t)
	noRepairPause(t)
	resetAccountViewRepairState(t)
	out := journal(t)
	server := &fakeServerTables{}
	before := server.add("agent", "/etc/group", "/root/owner-group")
	held := &fakeAccountViewProcess{cgroup: "/a", table: viewRootLine + viewPasswdLine + viewGroupLine}
	passes := 0
	ops := accountViewRepairOps{
		units: func(context.Context) ([]accountViewTarget, error) {
			passes++
			if passes == 1 {
				server.add("agent", "/etc/passwd", "/root/owner-passwd")
				server.setRoot(before, "/root/owner-group//deleted")
			}
			return []accountViewTarget{{Name: "celikapp-1.service", PID: 10, ControlGroup: "/a", Binds: viewBinds("a")}}, nil
		},
		open:    func(int) (accountViewProcess, error) { return held, nil },
		server:  server.read,
		takeOff: server.off,
	}
	for i := 0; i < 3; i++ {
		repairAccountViewsWith(ops, "test")
	}
	if len(server.takeOff) != 0 || len(server.on("agent", "/etc/passwd")) != 1 || len(server.on("agent", "/etc/group")) != 1 {
		t.Fatalf("taken off %v; the owner's mounts now: passwd %v, group %v", server.takeOff, server.on("agent", "/etc/passwd"), server.on("agent", "/etc/group"))
	}
	if accountViewRepairIsOff() || accountViewOffReport() != nil {
		t.Fatalf("the repair is off (%+v) for the owner's own mounts", accountViewOffReport())
	}
	text := out.String()
	if strings.Contains(text, "CRITICAL") {
		t.Fatalf("the journal blames the repair:\n%s", text)
	}
	for _, file := range []string{"/etc/passwd", "/etc/group"} {
		if n := strings.Count(text, "a mount that is not CelikPanel's lies on the server's own "+file+" "); n != 1 {
			t.Fatalf("the owner's mount on %s is named %d times in three passes, want once:\n%s", file, n, text)
		}
	}
}

// TestTheNetNeverTakesOffAnOwnersMountAboveTheRepairs (R7 third fix round,
// B3): with an owner's mount above the repair's on the server's /etc/passwd,
// the uppermost is not the repair's: nothing is detached, neither above nor
// below; the finding is "not put right" (true: the repair's mount is still
// there) and says why.
func TestTheNetNeverTakesOffAnOwnersMountAboveTheRepairs(t *testing.T) {
	forgetKnownAccountViewUnits(t)
	noRepairPause(t)
	resetAccountViewRepairState(t)
	out := journal(t)
	server := &fakeServerTables{}
	p := &racingProcess{fakeAccountViewProcess: &fakeAccountViewProcess{cgroup: "/a", table: viewRootLine}}
	p.rebind = func([]sitesandbox.StepBind) error {
		p.table = viewRootLine + viewPasswdLine + viewGroupLine
		server.add("agent", "/etc/passwd", sitesandbox.AccountViewPasswd("a"))
		server.add("agent", "/etc/passwd", "/root/owner-passwd")
		return nil
	}
	repairAccountViewsWith(accountViewRepairOps{
		units: func(context.Context) ([]accountViewTarget, error) {
			return []accountViewTarget{{Name: "celikapp-1.service", PID: 10, ControlGroup: "/a", Binds: viewBinds("a")}}, nil
		},
		open:    func(int) (accountViewProcess, error) { return p, nil },
		server:  server.read,
		takeOff: server.off,
	}, "test")
	if got := server.on("agent", "/etc/passwd"); len(server.takeOff) != 0 || !reflect.DeepEqual(got, []string{sitesandbox.AccountViewPasswd("a"), "/root/owner-passwd"}) {
		t.Fatalf("taken off %v; /etc/passwd now %v, want both mounts left", server.takeOff, got)
	}
	report := accountViewOffReport()
	if report == nil || report.PutRight || !reflect.DeepEqual(report.Files, []string{"/etc/passwd"}) {
		t.Fatalf("the finding = %+v, want /etc/passwd not put right", report)
	}
	if !strings.Contains(out.String(), "it lies under a mount that is not CelikPanel's, which is left as it is") {
		t.Fatalf("the journal does not say why:\n%s", out.String())
	}
}

// TestAPassFindsALeftoverOfTheRepairAtItsStart (R7 third fix round, S6 and
// S7, the review's X5 and X4): a mount of the repair's that is on the
// server's file when a pass begins is found before anything is bound, never
// taken for the owner's: after a read that failed right after a repair (the
// repair stayed on), and after an Agent started again following a finding it
// could not put right (no state is kept: the mount is found again).
func TestAPassFindsALeftoverOfTheRepairAtItsStart(t *testing.T) {
	forgetKnownAccountViewUnits(t)
	noRepairPause(t)
	resetAccountViewRepairState(t)
	server := &fakeServerTables{}
	p := &racingProcess{fakeAccountViewProcess: &fakeAccountViewProcess{cgroup: "/a", table: viewRootLine}}
	rebinds := 0
	p.rebind = func([]sitesandbox.StepBind) error {
		rebinds++
		if rebinds == 1 {
			// The walls failed somehow and the net's read right after fails.
			server.add("agent", "/etc/passwd", sitesandbox.AccountViewPasswd("a"))
			server.failReads = 1
		}
		p.table = viewRootLine + viewPasswdLine + viewGroupLine
		return nil
	}
	ops := accountViewRepairOps{
		units: func(context.Context) ([]accountViewTarget, error) {
			return []accountViewTarget{{Name: "celikapp-1.service", PID: 10, ControlGroup: "/a", Binds: viewBinds("a")}}, nil
		},
		open:    func(int) (accountViewProcess, error) { return p, nil },
		server:  server.read,
		takeOff: server.off,
	}
	repairAccountViewsWith(ops, "pass 1")
	if accountViewRepairIsOff() {
		t.Fatal("a failed read switched the repair off")
	}
	p.table = viewRootLine // the next rename
	res := repairAccountViewsWith(ops, "pass 2")
	report := accountViewOffReport()
	if rebinds != 1 || res.Checked != 0 || !reflect.DeepEqual(server.takeOff, []string{"/etc/passwd"}) || report == nil || !report.PutRight {
		t.Fatalf("X5: pass 2 = %+v, rebinds %d, taken off %v, finding %+v; want the leftover found and taken off before anything is bound", res, rebinds, server.takeOff, report)
	}

	// X4: a leftover the net could not take off, and the Agent starts again.
	resetAccountViewRepairState(t)
	forgetKnownAccountViewUnits(t)
	server.add("agent", "/etc/passwd", sitesandbox.AccountViewPasswd("a")+"//deleted")
	server.refuse = true
	for _, start := range []string{"the Agent's start", "the next Agent's start"} {
		accountViewOff.Lock()
		accountViewOff.report = nil // what a new Agent process starts with
		accountViewOff.Unlock()
		res := repairAccountViewsWith(ops, start)
		report := accountViewOffReport()
		if rebinds != 1 || res.Checked != 0 || report == nil || report.PutRight || !reflect.DeepEqual(report.Files, []string{"/etc/passwd"}) {
			t.Fatalf("X4, %s: pass %+v, rebinds %d, finding %+v; want the leftover found, not put right, nothing bound", start, res, rebinds, report)
		}
	}
	server.refuse = false
	accountViewOff.Lock()
	accountViewOff.report = nil
	accountViewOff.Unlock()
	repairAccountViewsWith(ops, "an Agent's start once it can be taken off")
	if report := accountViewOffReport(); report == nil || !report.PutRight || len(server.on("agent", "/etc/passwd")) != 0 {
		t.Fatalf("X4: finding %+v, /etc/passwd %v; want it taken off", report, server.on("agent", "/etc/passwd"))
	}
}

// TestALeftoverOnAHiddenFileIsFoundBeforeItsUnit (R7 third fix round, S6):
// a hidden file the pass did not watch when it began (a unit systemd listed
// now) is looked at before that unit is bound: a leftover node of the
// repair's on the server's /etc/subuid is found and taken off first.
func TestALeftoverOnAHiddenFileIsFoundBeforeItsUnit(t *testing.T) {
	forgetKnownAccountViewUnits(t)
	noRepairPause(t)
	resetAccountViewRepairState(t)
	server := &fakeServerTables{}
	server.addNode("agent", "/etc/subuid")
	p := &fakeAccountViewProcess{cgroup: "/a", table: viewRootLine}
	repairAccountViewsWith(accountViewRepairOps{
		units: func(context.Context) ([]accountViewTarget, error) {
			binds := append(viewBinds("a"), sitesandbox.StepBind{Source: sandboxbind.HiddenFileNode, Target: "/etc/subuid"})
			return []accountViewTarget{{Name: "celikapp-1.service", PID: 10, ControlGroup: "/a", Binds: binds}}, nil
		},
		open:    func(int) (accountViewProcess, error) { return p, nil },
		server:  server.read,
		takeOff: server.off,
	}, "test")
	report := accountViewOffReport()
	if len(p.rebound) != 0 || !reflect.DeepEqual(server.takeOff, []string{"/etc/subuid"}) || report == nil || !report.PutRight || !reflect.DeepEqual(report.Files, []string{"/etc/subuid"}) {
		t.Fatalf("bound %v, taken off %v, finding %+v; want the node found and taken off before the unit", p.rebound, server.takeOff, report)
	}
}

// TestThePassSkipsARootCandidateAndANumberOfAnotherUnit (R7 second fix
// round, B2.2, and the first fix round's missing case): a candidate still
// root outside the server's namespace (systemd's own process of the unit in
// its set-up) is skipped and the next one of the group that qualifies is
// chosen; a number now in another unit's control group is skipped; a group
// with only a root process is starting or stopping, owes nothing.
func TestThePassSkipsARootCandidateAndANumberOfAnotherUnit(t *testing.T) {
	forgetKnownAccountViewUnits(t)
	noRepairPause(t)
	const cgA, cgB = "/system.slice/celikapp-1.service", "/system.slice/celikphp-2.service"
	procs := map[int]*fakeAccountViewProcess{
		20: {cgroup: cgA, table: viewRootLine, root: true},                    // systemd's own process, still root
		21: {cgroup: "/system.slice/celikapp-9.service", table: viewRootLine}, // the number now names another unit's process
		22: {cgroup: cgA, table: viewRootLine},                                // the unit's own
		30: {cgroup: cgB, table: viewRootLine, root: true},
	}
	var owed []string
	res := repairAccountViewsWith(accountViewRepairOps{
		units: func(context.Context) ([]accountViewTarget, error) {
			return []accountViewTarget{
				{Name: "celikapp-1.service", PID: 20, ControlGroup: cgA, Binds: viewBinds("a")},
				{Name: "celikphp-2.service", PID: 30, ControlGroup: cgB, Binds: viewBinds("b")},
			}, nil
		},
		open:  fakeProcs(procs),
		procs: func(cg string) []int { return map[string][]int{cgA: {20, 21, 22}, cgB: {30}}[cg] },
		owe:   func(t accountViewTarget, _ error) { owed = append(owed, t.Name) },
	}, "test")
	for _, pid := range []int{20, 21, 30} {
		if len(procs[pid].rebound) != 0 {
			t.Fatalf("process %d was given a site's files: %v", pid, procs[pid].rebound)
		}
	}
	if len(procs[22].rebound) != 1 || res.Repaired != 1 || res.NotYet != 1 || res.Failed != 0 || len(owed) != 0 {
		t.Fatalf("pass = %+v, unit's own process rebound %d times, owed %v", res, len(procs[22].rebound), owed)
	}
	// The walls below the pass are "starting or stopping", never owed.
	for _, err := range []error{sandboxbind.ErrStillRoot, fmt.Errorf("x: %w", sandboxbind.ErrPropagatesToServer)} {
		if accountViewRestartCures(err) {
			t.Fatalf("%v is owed a restart", err)
		}
		forgetKnownAccountViewUnits(t)
		p := &fakeAccountViewProcess{cgroup: cgA, table: viewRootLine, fail: err}
		res := repairAccountViewsWith(accountViewRepairOps{
			units: func(context.Context) ([]accountViewTarget, error) {
				return []accountViewTarget{{Name: "celikapp-1.service", PID: 22, ControlGroup: cgA, Binds: viewBinds("a")}}, nil
			},
			open: func(int) (accountViewProcess, error) { return p, nil },
			owe:  func(t accountViewTarget, _ error) { owed = append(owed, t.Name) },
		}, "test")
		if res.NotYet != 1 || res.Failed != 0 || len(owed) != 0 || len(p.rebound) != 1 {
			t.Fatalf("%v: pass %+v, owed %v, tried %d times", err, res, owed, len(p.rebound))
		}
	}
}

// TestAnOwedRestartIsBoundedPerUnit (R7 second fix round, L7): a unit is
// restarted for a failed repair at most once in ten minutes, however often
// passes owe it; after the window it may be restarted again; a failure that
// lasted beyond a window is named for Problems now (once, as one line) until
// a pass repairs the unit or systemd no longer lists it running.
func TestAnOwedRestartIsBoundedPerUnit(t *testing.T) {
	resetAccountViewRepairState(t)
	oldLedger, oldRestart, oldNow := sandboxLedgerPath, accountViewRestart, accountViewNow
	t.Cleanup(func() { sandboxLedgerPath, accountViewRestart, accountViewNow = oldLedger, oldRestart, oldNow })
	// The background owes end before the seams above are restored (cleanups
	// run last first).
	t.Cleanup(accountViewOwingRuns.Wait)
	sandboxLedgerPath = t.TempDir() + "/native-files.json"
	restarted := make(chan string, 10)
	accountViewRestart = func(unit string) error { restarted <- unit; return nil }
	clock := time.Date(2026, 12, 17, 16, 0, 0, 0, time.UTC)
	accountViewNow = func() time.Time { return clock }
	unit := accountViewTarget{Name: "celikapp-90.service"}
	count := func() int {
		n := 0
		for {
			select {
			case <-restarted:
				n++
			case <-time.After(300 * time.Millisecond):
				return n
			}
		}
	}
	owe := func() {
		queueAccountViewOwed(unit, syscall.EPERM)
		// The background restart ends before the next owe (the queue drops
		// a unit while its restart is being handled).
		deadline := time.Now().Add(5 * time.Second)
		for time.Now().Before(deadline) {
			accountViewOwingMu.Lock()
			busy := accountViewOwing[unit.Name]
			accountViewOwingMu.Unlock()
			if !busy {
				return
			}
			time.Sleep(5 * time.Millisecond)
		}
		t.Fatal("the owed restart never ended")
	}
	for i := 0; i < 5; i++ {
		owe()
		clock = clock.Add(time.Minute)
	}
	if n := count(); n != 1 {
		t.Fatalf("restarted %d times in five minutes, want once", n)
	}
	if got := accountViewFailingUnits(); len(got) != 0 {
		t.Fatalf("named %v before the failure lasted a window", got)
	}
	clock = clock.Add(6 * time.Minute) // eleven minutes after the first failure
	owe()
	if n := count(); n != 1 {
		t.Fatalf("restarted %d times after the window, want once more", n)
	}
	if got := accountViewFailingUnits(); !reflect.DeepEqual(got, []string{unit.Name}) {
		t.Fatalf("named %v, want the unit whose failure lasted beyond a window", got)
	}
	if !accountViewNeedsCheck() {
		t.Fatal("the Agent's read would not ask the Panel to run the step")
	}
	owe()
	if got := accountViewFailingUnits(); len(got) != 1 {
		t.Fatalf("named %v, want one line", got)
	}
	// A pass that repairs the unit ends the episode; so does one whose list
	// no longer has it.
	settleAccountViewEpisodes([]string{unit.Name}, true, []string{unit.Name}, nil)
	if got := accountViewFailingUnits(); len(got) != 0 {
		t.Fatalf("still named after its repair: %v", got)
	}
	owe()
	clock = clock.Add(11 * time.Minute)
	owe()
	if len(accountViewFailingUnits()) != 1 {
		t.Fatal("a new failure that lasted a window is not named")
	}
	// L14: a pass that finds the unit holding its view (its restart cured
	// it) ends the failure's ten minutes and its name; a later failure a
	// minute on is a new one, not named, and the unit is not restarted again
	// within the bound's window.
	_ = count()
	settleAccountViewEpisodes([]string{unit.Name}, true, nil, []string{unit.Name})
	if got := accountViewFailingUnits(); len(got) != 0 {
		t.Fatalf("still named after a pass found it holding its view: %v", got)
	}
	clock = clock.Add(time.Minute)
	owe()
	if got := accountViewFailingUnits(); len(got) != 0 {
		t.Fatalf("a new failure a minute after the unit held its view is named at once: %v", got)
	}
	if n := count(); n != 0 {
		t.Fatalf("restarted %d times within the window after its last restart, want none", n)
	}
	clock = clock.Add(11 * time.Minute)
	owe()
	if len(accountViewFailingUnits()) != 1 {
		t.Fatal("the new failure that lasted a window is not named")
	}
	settleAccountViewEpisodes(nil, false, nil, nil)
	if len(accountViewFailingUnits()) != 1 {
		t.Fatal("an unread list ended the episode")
	}
	settleAccountViewEpisodes([]string{"celikapp-91.service"}, true, nil, nil)
	if len(accountViewFailingUnits()) != 0 {
		t.Fatal("a unit no longer running is still named")
	}
	_ = count()
	// A tool step, a task and a run-as-site step are never restarted and
	// never named: no episode.
	for _, other := range []accountViewTarget{{Name: "celiktool-1.service"}, {Name: "run-as-site step 9", Step: true}} {
		for i := 0; i < 3; i++ {
			queueAccountViewOwed(other, syscall.EPERM)
			clock = clock.Add(11 * time.Minute)
			time.Sleep(20 * time.Millisecond)
		}
	}
	if n := count(); n != 0 || len(accountViewFailingUnits()) != 0 {
		t.Fatalf("restarted %d, named %v for kinds that are not restarted", n, accountViewFailingUnits())
	}
}

// TestTheSiteViewStepCarriesWhatTheRepairHasToSay (R7 second fix round):
// the step's answer names a unit whose repair failed beyond a window
// (account_view_repair_failed) and carries the net's finding, so the Panel's
// Problems now shows them.
func TestTheSiteViewStepCarriesWhatTheRepairHasToSay(t *testing.T) {
	resetAccountViewRepairState(t)
	newSiteViewHost(t)
	accountViewOwingMu.Lock()
	accountViewEpisodes["celikapp-77.service"] = &accountViewEpisode{since: time.Now(), named: true}
	accountViewEpisodes["celikapp-78.service"] = &accountViewEpisode{since: time.Now()}
	accountViewOwingMu.Unlock()
	switchAccountViewRepairOff([]string{"/etc/passwd"}, true)
	got := bringSiteViewToUnits()
	var named []string
	for _, u := range got.Units {
		if u.Reason == transport.SiteViewAccountViewRepairFailed {
			named = append(named, u.Unit)
		}
	}
	if !reflect.DeepEqual(named, []string{"celikapp-77.service"}) {
		t.Fatalf("named %v (units %+v), want celikapp-77", named, got.Units)
	}
	if got.ServerAccountFiles == nil || !got.ServerAccountFiles.PutRight || got.ServerAccountFiles.Files[0] != "/etc/passwd" {
		t.Fatalf("the net's finding = %+v", got.ServerAccountFiles)
	}
}
