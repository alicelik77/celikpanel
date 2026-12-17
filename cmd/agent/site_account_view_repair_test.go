package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/sandboxbind"
	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/sitesandbox"
)

// fakeAccountViewProcess is one process of the pass's tests.
type fakeAccountViewProcess struct {
	cgroup  string
	table   string
	ended   bool
	fail    error
	rebound [][]sitesandbox.StepBind
}

func (p *fakeAccountViewProcess) ControlGroup() (string, error) {
	if p.ended {
		return "", sandboxbind.ErrProcessEnded
	}
	return p.cgroup, nil
}

func (p *fakeAccountViewProcess) MountTable() ([]sandboxbind.MountLine, error) {
	if p.ended {
		return nil, sandboxbind.ErrProcessEnded
	}
	return sandboxbind.ParseMountLines(p.table), nil
}

func (p *fakeAccountViewProcess) Rebind(binds []sitesandbox.StepBind) error {
	p.rebound = append(p.rebound, binds)
	return p.fail
}

func (p *fakeAccountViewProcess) Close() {}

// Mount lines of a unit that holds both files, and of each one alone.
const (
	viewRootLine   = "20 1 8:1 / / rw,relatime shared:1 - ext4 /dev/sda1 rw\n"
	viewPasswdLine = "30 20 8:1 /etc/celikpanel-passwd/shop/passwd /etc/passwd ro,relatime shared:2 - ext4 /dev/sda1 rw\n"
	viewGroupLine  = "31 20 8:1 /etc/celikpanel-passwd/shop/group /etc/group ro,relatime shared:3 - ext4 /dev/sda1 rw\n"
)

// noRepairPause makes the retries' pause nothing.
func noRepairPause(t *testing.T) {
	t.Helper()
	old := accountViewRepairSleep
	t.Cleanup(func() { accountViewRepairSleep = old })
	accountViewRepairSleep = func(time.Duration) {}
}

// TestARepairThatRacesTheRenameIsTriedAgain (R7): a move that fails while the
// tool is still replacing the files (ENOENT under the move) is tried again
// with what is still gone, and is no failure when that succeeds.
func TestARepairThatRacesTheRenameIsTriedAgain(t *testing.T) {
	forgetKnownAccountViewUnits(t)
	noRepairPause(t)
	p := &fakeAccountViewProcess{table: viewRootLine}
	calls := 0
	racing := &racingProcess{fakeAccountViewProcess: p, rebind: func(b []sitesandbox.StepBind) error {
		calls++
		if calls == 1 {
			// passwd went in, group was taken away under the move.
			p.table = viewRootLine + viewPasswdLine
			return errors.New("move_mount over /etc/group: no such file or directory")
		}
		p.table = viewRootLine + viewPasswdLine + viewGroupLine
		return nil
	}}
	owed := 0
	var second []sitesandbox.StepBind
	ops := accountViewRepairOps{
		steps: func() []accountViewTarget {
			return []accountViewTarget{{Name: "step", PID: 3, Binds: viewBinds("a"), Step: true}}
		},
		open: func(int) (accountViewProcess, error) { return racing, nil },
		owe:  func(accountViewTarget, error) { owed++ },
	}
	racing.seen = &second
	res := repairAccountViewsWith(ops, "test")
	if res.Repaired != 1 || res.Failed != 0 || owed != 0 || calls != 2 {
		t.Fatalf("pass = %+v, owed %d, %d moves", res, owed, calls)
	}
	if len(second) != 1 || second[0].Target != "/etc/group" {
		t.Fatalf("the second move bound %v, want only /etc/group", second)
	}
}

// racingProcess is a fake whose Rebind is a function.
type racingProcess struct {
	*fakeAccountViewProcess
	rebind func([]sitesandbox.StepBind) error
	seen   *[]sitesandbox.StepBind
}

func (r *racingProcess) Rebind(b []sitesandbox.StepBind) error {
	if r.seen != nil {
		*r.seen = b
	}
	return r.rebind(b)
}

// forgetKnownAccountViewUnits starts a test without the last pass's list.
func forgetKnownAccountViewUnits(t *testing.T) {
	t.Helper()
	accountViewKnown = nil
	t.Cleanup(func() { accountViewKnown = nil })
}

// TestTheNextPassRepairsTheKnownUnitsBeforeAskingSystemd (R7): a unit the
// last pass listed is repaired before systemd's list is read (that list
// takes tens of milliseconds, while the site reads the real file), and still
// counts once, as repaired.
func TestTheNextPassRepairsTheKnownUnitsBeforeAskingSystemd(t *testing.T) {
	forgetKnownAccountViewUnits(t)
	p := &fakeAccountViewProcess{cgroup: "/system.slice/celikapp-1.service", table: viewRootLine + viewPasswdLine + viewGroupLine}
	unit := accountViewTarget{Name: "celikapp-1.service", PID: 10, ControlGroup: "/system.slice/celikapp-1.service", Binds: viewBinds("a")}
	reboundAtList := -1
	ops := accountViewRepairOps{
		units: func(context.Context) ([]accountViewTarget, error) {
			reboundAtList = len(p.rebound)
			return []accountViewTarget{unit}, nil
		},
		open: func(int) (accountViewProcess, error) { return p, nil },
	}
	if res := repairAccountViewsWith(ops, "first"); res.Held != 1 || reboundAtList != 0 {
		t.Fatalf("first pass = %+v (rebound at the list %d)", res, reboundAtList)
	}
	// The rename: the mounts are gone; after the repair the table has them.
	p.table = viewRootLine
	ops.open = func(int) (accountViewProcess, error) {
		if len(p.rebound) > 0 {
			p.table = viewRootLine + viewPasswdLine + viewGroupLine
		}
		return p, nil
	}
	res := repairAccountViewsWith(ops, "second")
	if reboundAtList != 1 {
		t.Fatalf("the known unit was repaired %d times before systemd's list was read, want once", reboundAtList)
	}
	if res.Repaired != 1 || res.Checked != 1 || len(p.rebound) != 1 {
		t.Fatalf("second pass = %+v, rebound %d times", res, len(p.rebound))
	}
}

func viewBinds(account string) []sitesandbox.StepBind {
	return []sitesandbox.StepBind{
		{Source: sitesandbox.AccountViewPasswd(account), Target: "/etc/passwd"},
		{Source: sitesandbox.AccountViewGroup(account), Target: "/etc/group"},
	}
}

// TestTheRepairPassBindsWhatIsGoneAndOnlyThat (R7): a unit that holds both
// files is left as it is; one that lost /etc/passwd, /etc/group or both gets
// exactly what it lost; a step is repaired the same way; an ended process
// (or a number that now names another unit's process) is no failure; a
// repair that fails is owed, once, with its reason.
func TestTheRepairPassBindsWhatIsGoneAndOnlyThat(t *testing.T) {
	forgetKnownAccountViewUnits(t)
	noRepairPause(t)
	procs := map[int]*fakeAccountViewProcess{
		10: {cgroup: "/system.slice/celikapp-1.service", table: viewRootLine + viewPasswdLine + viewGroupLine},
		11: {cgroup: "/celikpanel.slice/celikphp-2.service", table: viewRootLine + viewGroupLine},
		12: {cgroup: "/system.slice/celikcron-3-1.service", table: viewRootLine + viewPasswdLine},
		13: {cgroup: "/system.slice/celiktool-4.service", table: viewRootLine},
		14: {ended: true},
		15: {cgroup: "/user.slice/other.service", table: viewRootLine},
		16: {cgroup: "/system.slice/celikrt-5.service", table: viewRootLine, fail: errors.New("move_mount: operation not permitted")},
		17: {table: viewRootLine},
	}
	targets := []accountViewTarget{
		{Name: "celikapp-1.service", PID: 10, ControlGroup: "/system.slice/celikapp-1.service", Binds: viewBinds("a")},
		{Name: "celikphp-2.service", PID: 11, ControlGroup: "/celikpanel.slice/celikphp-2.service", Binds: viewBinds("b")},
		{Name: "celikcron-3-1.service", PID: 12, ControlGroup: "/system.slice/celikcron-3-1.service", Binds: viewBinds("c")},
		{Name: "celiktool-4.service", PID: 13, ControlGroup: "/system.slice/celiktool-4.service", Binds: viewBinds("d")},
		{Name: "celiksvc-6.service", PID: 14, ControlGroup: "/system.slice/celiksvc-6.service", Binds: viewBinds("e")},
		{Name: "celikapp-7.service", PID: 15, ControlGroup: "/system.slice/celikapp-7.service", Binds: viewBinds("f")},
		{Name: "celikrt-5.service", PID: 16, ControlGroup: "/system.slice/celikrt-5.service", Binds: viewBinds("g")},
	}
	steps := []accountViewTarget{{Name: "run-as-site step 17 of h", PID: 17, Binds: viewBinds("h"), Step: true}}
	refreshed := 0
	var owed []string
	ops := accountViewRepairOps{
		refresh: func() error { refreshed++; return nil },
		units:   func(context.Context) ([]accountViewTarget, error) { return targets, nil },
		steps:   func() []accountViewTarget { return steps },
		open: func(pid int) (accountViewProcess, error) {
			p := procs[pid]
			if p == nil {
				return nil, sandboxbind.ErrProcessEnded
			}
			return p, nil
		},
		owe: func(t accountViewTarget, reason error) { owed = append(owed, t.Name+": "+reason.Error()) },
	}
	res := repairAccountViewsWith(ops, "test")
	if refreshed != 1 {
		t.Fatalf("the views were written again %d times, want 1 (a system account added meanwhile)", refreshed)
	}
	if res.Checked != 8 || res.Held != 1 || res.Repaired != 4 || res.Ended != 2 || res.Failed != 1 {
		t.Fatalf("pass = %+v, want 8 checked, 1 held, 4 repaired, 2 ended, 1 failed", res)
	}
	want := map[int][]string{
		10: nil,
		11: {"/etc/passwd"},
		12: {"/etc/group"},
		13: {"/etc/passwd", "/etc/group"},
		15: nil,
		16: {"/etc/passwd", "/etc/group", "/etc/passwd", "/etc/group", "/etc/passwd", "/etc/group"},
		17: {"/etc/passwd", "/etc/group"},
	}
	for pid, targetsWanted := range want {
		var got []string
		for _, call := range procs[pid].rebound {
			for _, b := range call {
				got = append(got, b.Target)
				if !strings.HasPrefix(b.Source, sitesandbox.AccountViewRoot+"/") {
					t.Fatalf("process %d was given %s", pid, b.Source)
				}
			}
		}
		if !reflect.DeepEqual(got, targetsWanted) {
			t.Fatalf("process %d rebound %v, want %v", pid, got, targetsWanted)
		}
	}
	if len(owed) != 1 || !strings.HasPrefix(owed[0], "celikrt-5.service: move_mount") {
		t.Fatalf("owed = %v, want only celikrt-5 with its reason", owed)
	}
}

// TestTheRepairPassGoesOnWithoutSystemd: a list systemd did not answer is
// said and the steps are still looked at.
func TestTheRepairPassGoesOnWithoutSystemd(t *testing.T) {
	forgetKnownAccountViewUnits(t)
	p := &fakeAccountViewProcess{table: viewRootLine}
	ops := accountViewRepairOps{
		units: func(context.Context) ([]accountViewTarget, error) { return nil, errors.New("timeout") },
		steps: func() []accountViewTarget {
			return []accountViewTarget{{Name: "step", PID: 3, Binds: viewBinds("a"), Step: true}}
		},
		open: func(int) (accountViewProcess, error) { return p, nil },
	}
	if res := repairAccountViewsWith(ops, "test"); res.Repaired != 1 {
		t.Fatalf("pass = %+v, want the step repaired", res)
	}
}

// TestAccountViewBindsReadSystemdsOwnValue: the words of systemd's
// BindReadOnlyPaths= that put an account view over the two files.
func TestAccountViewBindsReadSystemdsOwnValue(t *testing.T) {
	got := accountViewBinds("/etc/celikpanel-passwd/shop/passwd:/etc/passwd:rbind -/etc/celikpanel-passwd/shop/group:/etc/group:rbind /etc/ssl:/etc/ssl:rbind /etc/other/passwd:/etc/passwd /etc/celikpanel-passwd/../shadow:/etc/passwd")
	want := []sitesandbox.StepBind{{Source: "/etc/celikpanel-passwd/shop/passwd", Target: "/etc/passwd"}, {Source: "/etc/celikpanel-passwd/shop/group", Target: "/etc/group"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("binds = %v, want %v", got, want)
	}
	if got := accountViewBinds(sitesandbox.AccountViewLine("shop")[len("BindReadOnlyPaths="):]); len(got) != 2 {
		t.Fatalf("the product's own line gives %v", got)
	}
}

// TestEveryRunningKindThatCarriesTheLineIsLookedAt: whatever its name (a
// program, an app, a Node.js site, a site's PHP, a tool step, an install, a
// task), a running unit whose settings bind the view is a target; one that
// does not, or does not run, is not; a unit whose main process is not set
// yet is looked at in its first process.
func TestEveryRunningKindThatCarriesTheLineIsLookedAt(t *testing.T) {
	block := func(id, active, pid, cg, binds string) string {
		return "Id=" + id + "\nActiveState=" + active + "\nMainPID=" + pid + "\nControlGroup=" + cg + "\nUnitFileState=static\nBindReadOnlyPaths=" + binds + "\n"
	}
	line := sitesandbox.AccountViewLine("shop")[len("BindReadOnlyPaths="):]
	kinds := []string{"celikapp-1.service", "celikrt-2.service", "celiksvc-3.service", "celikphp-4.service", "celiktool-5.service", "celiksvcinst-6.service", "celikcron-7-1.service"}
	var blocks []string
	for i, unit := range kinds {
		blocks = append(blocks, block(unit, "active", strings.Repeat("1", 1)+string(rune('0'+i))+"0", "/system.slice/"+unit, line))
	}
	blocks = append(blocks,
		block("celikapp-8.service", "inactive", "0", "", line),
		block("celikpanel-agent.service", "active", "99", "/system.slice/celikpanel-agent.service", ""),
		block("celikcron-9-1.service", "activating", "0", "/system.slice/celikcron-9-1.service", line))
	got := parseAccountViewUnits(strings.Join(blocks, "\n"), func(cg string) []int {
		if cg == "/system.slice/celikcron-9-1.service" {
			return []int{4242, 4243}
		}
		return nil
	})
	var names []string
	for _, u := range got {
		names = append(names, u.Name)
		if len(u.Binds) != 2 || u.PID <= 1 || u.ControlGroup == "" {
			t.Fatalf("%s: %+v", u.Name, u)
		}
		if u.Name == "celikcron-9-1.service" && u.PID != 4242 {
			t.Fatalf("a task still starting is looked at in its first process, got %d", u.PID)
		}
	}
	want := append(append([]string{}, kinds...), "celikcron-9-1.service")
	if len(names) != len(want) {
		t.Fatalf("targets = %v, want %v", names, want)
	}
	for _, w := range want {
		found := false
		for _, n := range names {
			found = found || n == w
		}
		if !found {
			t.Fatalf("%s is left out: %v", w, names)
		}
	}
}

// TestTheCommandsThatReplaceTheAccountFiles: the account tools and a package
// manager's changes; not a read or a list.
func TestTheCommandsThatReplaceTheAccountFiles(t *testing.T) {
	yes := [][]string{
		{"/usr/sbin/useradd", "-r", "x"}, {"userdel", "x"}, {"/usr/sbin/usermod", "-L", "x"}, {"groupadd", "-r", "-f", "g"},
		{"gpasswd", "-d", "a", "b"}, {"chsh"}, {"/usr/bin/apt-get", "install", "-y", "p"}, {"apt-get", "purge", "p"},
		{"dpkg", "-i", "f.deb"}, {"pacman", "-S", "p"}, {"dnf", "remove", "p"}, {"apt-get", "dist-upgrade"},
	}
	no := [][]string{
		{"systemctl", "restart", "x"}, {"apt-get", "update"}, {"apt-cache", "policy", "p"}, {"dpkg-query", "-W"},
		{"pacman", "-Q"}, {"chpasswd"}, {"/usr/bin/id", "x"},
	}
	for _, c := range yes {
		if !accountFilesCommand(c[0], c[1:]) {
			t.Fatalf("%v can replace /etc/passwd or /etc/group", c)
		}
	}
	for _, c := range no {
		if accountFilesCommand(c[0], c[1:]) {
			t.Fatalf("%v replaces neither file", c)
		}
	}
}

// TestTheAgentsOwnAccountCommandRunsThePassBeforeItAnswers: a command run
// through the one runner of mutation commands (FTP logins, file access, the
// mail account, the tools' accounts, packages) runs the pass before the call
// returns; another command does not; nothing runs before the Agent turns
// the repair on.
func TestTheAgentsOwnAccountCommandRunsThePassBeforeItAnswers(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell scripts")
	}
	dir := t.TempDir()
	for _, name := range []string{"useradd", "systemctl"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	oldOn, oldWith := accountViewRepairOn, accountViewRepairWith
	t.Cleanup(func() { accountViewRepairOn, accountViewRepairWith = oldOn, oldWith })
	var passes []string
	accountViewRepairWith = func(trigger string) accountViewRepairResult {
		passes = append(passes, trigger)
		return accountViewRepairResult{}
	}
	accountViewRepairOn = false
	if _, err := serviceMutationCommand(context.Background(), filepath.Join(dir, "useradd"), "x").CombinedOutput(); err != nil {
		t.Fatal(err)
	}
	if len(passes) != 0 {
		t.Fatalf("a pass ran before the Agent turned the repair on: %v", passes)
	}
	accountViewRepairOn = true
	if _, err := serviceMutationCommand(context.Background(), filepath.Join(dir, "useradd"), "x").CombinedOutput(); err != nil {
		t.Fatal(err)
	}
	if _, err := serviceMutationCommand(context.Background(), filepath.Join(dir, "systemctl"), "restart", "x").Output(); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(passes, []string{"useradd"}) {
		t.Fatalf("passes = %v, want one after useradd", passes)
	}
}

// TestTheAgentsOwnSiteAccountRunsThePassBeforeTheSiteAnswers: the site's
// account is made and removed with useradd and userdel run directly (not
// through serviceMutationCommand); each runs the pass before the operation
// answers, a failed userdel too.
func TestTheAgentsOwnSiteAccountRunsThePassBeforeTheSiteAnswers(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell scripts")
	}
	dir := t.TempDir()
	for name, body := range map[string]string{
		"groupadd": "#!/bin/sh\nexit 0\n",
		"useradd":  "#!/bin/sh\nexit 0\n",
		"userdel":  "#!/bin/sh\nexit 1\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", dir)
	oldOn, oldWith := accountViewRepairOn, accountViewRepairWith
	t.Cleanup(func() { accountViewRepairOn, accountViewRepairWith = oldOn, oldWith })
	var passes []string
	accountViewRepairWith = func(trigger string) accountViewRepairResult {
		passes = append(passes, trigger)
		return accountViewRepairResult{}
	}
	accountViewRepairOn = true
	a := &Agent{userManager: services.NewUserManager()}
	ops := a.resolvedSiteLifecycleOps()
	if _, err := ops.createUser("cpt7none", filepath.Join(dir, "home"), ""); err != nil {
		t.Fatal(err)
	}
	if err := ops.deleteUser("cpt7none"); err == nil {
		t.Fatal("the failing userdel was not reported")
	}
	if !reflect.DeepEqual(passes, []string{"site account created", "site account deleted"}) {
		t.Fatalf("passes = %v, want one after the account's creation and one after its removal", passes)
	}
}

// TestARepairThatCannotBeDoneIsOwedAndRestarted: a unit the site view step
// follows is recorded owed before anything else, restarted once when no
// operation holds it, then recorded restarted (the step's later check sees
// it running or names it); one an operation holds stays owed for the step;
// a tool step, a task or a run-as-site step is named in the journal and not
// restarted.
func TestARepairThatCannotBeDoneIsOwedAndRestarted(t *testing.T) {
	dir := t.TempDir()
	oldLedger, oldRestart := sandboxLedgerPath, accountViewRestart
	t.Cleanup(func() { sandboxLedgerPath, accountViewRestart = oldLedger, oldRestart })
	sandboxLedgerPath = filepath.Join(dir, "native-files.json")
	var restarted []string
	var atRestart map[string]siteViewEntry
	accountViewRestart = func(unit string) error {
		restarted = append(restarted, unit)
		atRestart = readSiteViewRecord()
		return nil
	}
	oweAccountView(accountViewTarget{Name: "celikapp-41.service", FileState: "enabled"}, errors.New("x"))
	if atRestart["celikapp-41.service"].State != siteViewOwed {
		t.Fatalf("the restart was not owed before it was made: %v", atRestart)
	}
	if got := readSiteViewRecord()["celikapp-41.service"]; got.State != siteViewRestarted || got.FileState != "enabled" {
		t.Fatalf("record = %+v, want restarted", got)
	}
	if !siteViewRecordOwesSomething() {
		t.Fatal("the Agent's read does not tell the Panel to run the step's check")
	}
	lock := addressBlockUnitLock("celikphp-42.service")
	lock.Lock()
	oweAccountView(accountViewTarget{Name: "celikphp-42.service"}, errors.New("x"))
	lock.Unlock()
	if got := readSiteViewRecord()["celikphp-42.service"]; got.State != siteViewOwed {
		t.Fatalf("a held unit's record = %+v, want owed", got)
	}
	for _, other := range []accountViewTarget{{Name: "celiktool-43.service"}, {Name: "celikcron-43-1.service"}, {Name: "run-as-site step 9", Step: true}} {
		oweAccountView(other, errors.New("x"))
	}
	if !reflect.DeepEqual(restarted, []string{"celikapp-41.service"}) {
		t.Fatalf("restarted = %v, want only celikapp-41", restarted)
	}
	if len(readSiteViewRecord()) != 2 {
		t.Fatalf("record = %v, want the two units of the step's kinds", readSiteViewRecord())
	}
}

// TestAHiddenSingleFileIsCoveredAgain (R7): a unit's hidden single files
// that exist on the server (/etc/subuid and /etc/subgid name every account
// with subordinate ids, and useradd replaces them by rename) are targets with
// systemd's node of mode 0; a hidden folder, a missing file and a link are
// not (only a bind on a single file is detached by a rename).
func TestAHiddenSingleFileIsCoveredAgain(t *testing.T) {
	old := accountViewHiddenFile
	t.Cleanup(func() { accountViewHiddenFile = old })
	files := map[string]bool{"/etc/subuid": true, "/etc/subgid": true, "/etc/passwd-": true}
	accountViewHiddenFile = func(path string) bool { return files[path] }
	line := sitesandbox.AccountViewLine("shop")[len("BindReadOnlyPaths="):]
	show := "Id=celikapp-1.service\nActiveState=active\nMainPID=50\nControlGroup=/x\nBindReadOnlyPaths=" + line + "\n" + sitesandbox.SiteHiddenPathsLine() + "\n"
	got := parseAccountViewUnits(show, nil)
	if len(got) != 1 {
		t.Fatalf("targets = %+v", got)
	}
	var hidden []string
	for _, b := range got[0].Binds {
		if b.Source == sandboxbind.HiddenFileNode {
			hidden = append(hidden, b.Target)
		}
	}
	if !reflect.DeepEqual(hidden, []string{"/etc/passwd-", "/etc/subuid", "/etc/subgid"}) {
		t.Fatalf("hidden files = %v, want the three that exist, in the line's order", hidden)
	}
	// A unit without the account view is no site's: nothing of it is touched.
	if got := parseAccountViewUnits("Id=other.service\nActiveState=active\nMainPID=50\nControlGroup=/x\n"+sitesandbox.SiteHiddenPathsLine()+"\n", nil); len(got) != 0 {
		t.Fatalf("a unit without the view: %+v", got)
	}
}
