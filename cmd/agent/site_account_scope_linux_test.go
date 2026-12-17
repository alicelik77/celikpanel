//go:build linux

package main

import (
	"bufio"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/sandboxbind"
)

// stepScopeSeams sets where steps run for a test (R4c8): whether the server
// holds a site's limits, whether ports are denied, the sites whose units run
// as each account and the slice files that are there.
func stepScopeSeams(t *testing.T, host, ports bool, sites map[string][]int, sliceFiles map[int]bool) {
	t.Helper()
	oldHost, oldPorts, oldSites, oldFile := siteAccountScopeHost, siteAccountDenyPorts, siteAccountSites, siteAccountSliceFile
	t.Cleanup(func() {
		siteAccountScopeHost, siteAccountDenyPorts, siteAccountSites, siteAccountSliceFile = oldHost, oldPorts, oldSites, oldFile
	})
	siteAccountScopeHost = func() bool { return host }
	siteAccountDenyPorts = func() bool { return ports }
	siteAccountSites = func(account string) map[int]bool {
		out := map[int]bool{}
		for _, id := range sites[account] {
			out[id] = true
		}
		return out
	}
	siteAccountSliceFile = func(id int) bool { return sliceFiles[id] }
}

// Where a step runs: the site's slice when the account's units run in it and
// its file is there; the fixed scope for nobody and an account no unit of
// which runs in a site's slice; the step's typed refusal when that slice's
// file is missing or units of two sites run as the account; no scope where
// the server cannot hold a site's limits.
func TestSiteAccountScopeDecides(t *testing.T) {
	stepScopeSeams(t, true, true, map[string][]int{"shop": {7}, "gone": {8}, "both": {7, 9}, "nobody": {7}}, map[int]bool{7: true, 9: true})
	for account, want := range map[string]string{"shop": "celiksite_7.slice", "nobody": sandboxbind.StepFixedSlice, "fresh": sandboxbind.StepFixedSlice} {
		scope, slice, ports, err := siteAccountScope(account)
		if err != nil || slice != want || !ports || !sandboxbind.StepScopePattern.MatchString(scope) {
			t.Errorf("%s: %q %q %v %v", account, scope, slice, ports, err)
		}
	}
	for account, says := range map[string]string{"gone": "limits file is missing", "both": "more than one site (7, 9)"} {
		_, _, _, err := siteAccountScope(account)
		refusal, ok := siteAccountRefusalOf(err)
		if !ok || !strings.Contains(refusal.Line, says) || !strings.Contains(refusal.Line, siteAccountAgain) {
			t.Errorf("%s: %v", account, err)
		}
		cmd := siteAccountCommand(context.Background(), account, 1005, 1005, "/", []string{"/bin/true"}, false)
		if r, ok := siteAccountRefusalOf(cmd.Err); !ok || r.Line != refusal.Line {
			t.Errorf("%s: the command was not refused: %v", account, cmd.Err)
		}
	}
	first, _, _, _ := siteAccountScope("shop")
	if second, _, _, _ := siteAccountScope("shop"); second == first {
		t.Error("two steps share a scope's name")
	}
	stepScopeSeams(t, true, false, nil, nil)
	if _, _, ports, _ := siteAccountScope("fresh"); ports {
		t.Error("a port rule where systemd does not enforce it")
	}
	stepScopeSeams(t, false, true, map[string][]int{"shop": {7}}, map[int]bool{7: true})
	if scope, slice, ports, err := siteAccountScope("shop"); scope != "" || slice != "" || ports || err != nil {
		t.Errorf("a server without a site's limits: %q %q %v %v", scope, slice, ports, err)
	}
	cmd := siteAccountCommand(context.Background(), "shop", 1005, 1005, "/", []string{"/bin/true"}, false)
	if words := strings.Join(cmd.Args, " "); cmd.Err != nil || !strings.Contains(words, " --scope=none --slice=none --ports=open -- ") {
		t.Errorf("%q %v", cmd.Args, cmd.Err)
	}
}

// The account's sites are read from the unit files: the slice a program, an
// app, the PHP service or a task names when it runs as the account (never the
// number in the unit's name); another account's unit, one in the system
// slice and a unit that is none of CelikPanel's do not count.
func TestSiteAccountSitesReadsTheUnits(t *testing.T) {
	units := t.TempDir()
	php := t.TempDir()
	oldDir, oldPHP := sandboxUnitDir, perSitePHPUnitDir
	t.Cleanup(func() { sandboxUnitDir, perSitePHPUnitDir = oldDir, oldPHP })
	sandboxUnitDir = func() (string, error) { return units, nil }
	perSitePHPUnitDir = php
	unit := func(dir, name, user, slice string) {
		text := "[Service]\nUser=" + user + "\nSlice=" + slice + "\n"
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	unit(php, "celikphp-7.service", "shop", "celiksite_7.slice")
	unit(units, "celikcron-7-1.service", "shop", "celiksite_7.slice")
	// An app's unit carries the app's number, not the site's: the site is
	// its Slice=.
	unit(units, "celiksvc-11.service", "shop", "celiksite_7.slice")
	unit(units, "celikrt-9.service", "other", "celiksite_9.slice")
	unit(units, "celikapp-10.service", "shop", "system.slice")
	unit(units, "something-13.service", "shop", "celiksite_13.slice")
	got := siteAccountSites("shop")
	if len(got) != 1 || !got[7] {
		t.Fatalf("%v", got)
	}
	// An owner's edit: a unit of the account in another site's slice.
	unit(units, "celikrt-21.service", "shop", "celiksite_8.slice")
	if got := siteAccountSites("shop"); len(got) != 2 || !got[7] || !got[8] {
		t.Fatalf("%v", got)
	}
	if got := siteAccountSites("other"); len(got) != 1 || !got[9] {
		t.Fatalf("%v", got)
	}
	// (R4c10, the R4c9 re-read's N3) A site whose only units are its tasks:
	// the task's unit is read, so its steps run in its slice.
	unit(units, "celikcron-12-3.service", "tasks", "celiksite_12.slice")
	if got := siteAccountSites("tasks"); len(got) != 1 || !got[12] {
		t.Fatalf("a site with tasks only: %v", got)
	}
}

// (R4c10, the R4c9 re-read's N3) The Agent's start ends what steps an earlier
// Agent left in their scopes in the system slice and below a site's slice,
// and nothing else: a scope of another name and a step scope in another
// slice are not touched.
func TestTheStartEndsStepScopesInSiteSlices(t *testing.T) {
	stepScopeSeams(t, true, true, nil, nil)
	oldRoot, oldWait := siteSliceCgroupRoot, siteAccountScopeWait
	t.Cleanup(func() { siteSliceCgroupRoot, siteAccountScopeWait = oldRoot, oldWait })
	siteSliceCgroupRoot, siteAccountScopeWait = t.TempDir(), 100*time.Millisecond
	scope := sandboxbind.StepScopePrefix + "0123456789abcdef.scope"
	left := map[string]bool{
		"celiksite_7.slice/" + scope:              true,
		"system.slice/" + scope:                   true,
		"user.slice/" + scope:                     false,
		"celiksite_7.slice/celikstep-other.scope": false,
		"celiksite_7.slice/celikphp-7.service":    false,
	}
	pids := map[string]*exec.Cmd{}
	for dir := range left {
		cmd := exec.Command("/bin/sleep", "300")
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
		pids[dir] = cmd
		path := filepath.Join(siteSliceCgroupRoot, dir)
		if err := os.MkdirAll(path, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(path, "cgroup.procs"), []byte(strconv.Itoa(cmd.Process.Pid)+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cleanLeftStepScopes()
	// A killed child that is not waited for yet is a zombie ("Z").
	for dir, ended := range left {
		raw, err := os.ReadFile("/proc/" + strconv.Itoa(pids[dir].Process.Pid) + "/stat")
		_, rest, _ := strings.Cut(string(raw), ") ")
		if killed := err == nil && strings.HasPrefix(rest, "Z"); killed != ended {
			t.Errorf("%s: ended %v, want %v (%q)", dir, killed, ended, raw)
		}
	}
}

// (R4c8, F1) A loaded file's "\e" finds no folder for its temporary file and
// no editor, whatever the caller's words say: the three names are written out
// here, so the test fails when one of them is taken out of the client's
// environment, and the client is started with that environment.
func TestDatabaseClientStartsNoProgram(t *testing.T) {
	env := databaseClientEnv("shop", "/home/shop", []string{"MYSQL_PWD=secret", "TMPDIR=/tmp", "EDITOR=/usr/bin/vi", "VISUAL=/usr/bin/vi", "PAGER=/usr/bin/less"})
	last := map[string]string{}
	for _, e := range env {
		name, value, _ := strings.Cut(e, "=")
		last[name] = value
	}
	for name, want := range map[string]string{"TMPDIR": "/nonexistent", "EDITOR": "/bin/false", "VISUAL": "/bin/false", "MYSQL_PWD": "secret", "HOME": "/home/shop"} {
		if last[name] != want {
			t.Errorf("%s=%q, want %q (%q)", name, last[name], want, env)
		}
	}
	for _, e := range env {
		if e == "TMPDIR=/tmp" || strings.HasSuffix(e, "=/usr/bin/vi") {
			t.Errorf("the caller's %q is in the client's environment", e)
		}
	}
	raw, err := os.ReadFile("database_tools_exec_linux.go")
	if err != nil {
		t.Fatal(err)
	}
	if text := string(raw); strings.Count(text, "cmd.Env = ") != 1 || !strings.Contains(text, "cmd.Env = databaseClientEnv(username, account.HomeDir, env)") {
		t.Error("the database client is not started with databaseClientEnv")
	}
}

// requireStepScopeHost skips where the step cannot join a scope here.
func requireStepScopeHost(t *testing.T) {
	t.Helper()
	requireRootForSiteAccount(t)
	if _, err := os.Stat("/run/systemd/private"); err != nil || systemdUserMode || siteSliceHostSupport() != "" {
		t.Skip("systemd does not hold a site's limits on this system")
	}
}

// leaveAProgram runs, through the step, a shell that leaves a program behind
// in a session of its own and ends; it returns the command and that
// program's pid, after checking it runs in the step's scope.
func leaveAProgram(t *testing.T) (int, string) {
	t.Helper()
	cmd := siteAccountCommand(context.Background(), siteAccountTestName, siteAccountTestUID, siteAccountTestUID, "/",
		[]string{"/bin/sh", "-c", "setsid /usr/bin/sleep 300 </dev/null >/dev/null 2>&1 & echo $!"}, true)
	if cmd.Err != nil {
		t.Fatal(cmd.Err)
	}
	cmd.Env = []string{"PATH=/usr/bin:/bin"}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	line, _ := bufio.NewReader(stdout).ReadString('\n')
	_ = cmd.Wait()
	pid, err := strconv.Atoi(strings.TrimSpace(line))
	if err != nil {
		t.Fatalf("the program's pid: %q", line)
	}
	scope, slice := siteAccountScopeWords(cmd)
	raw, _ := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/cgroup")
	if want := "0::/" + sandboxbind.StepScopeSlice(slice) + "/" + scope; strings.TrimSpace(string(raw)) != want {
		_ = os.WriteFile(filepath.Join(siteSliceCgroupRoot, sandboxbind.StepScopeSlice(slice), scope, "cgroup.kill"), []byte("1"), 0)
		t.Fatalf("the program left behind runs in %q, not %q", raw, want)
	}
	if syscall.Kill(pid, 0) != nil {
		t.Fatal("the program left behind did not run")
	}
	return pid, scope
}

// (R4c8, kernel) Nothing of a step is left: a program the command left
// behind in a session of its own (outside the process group the Agent kills)
// is in the step's scope, and siteAccountEnd kills it; the scope is gone.
// What an earlier Agent left is killed at the start.
func TestSiteAccountStepLeavesNothingBehind(t *testing.T) {
	requireStepScopeHost(t)
	pid, scope := leaveAProgram(t)
	start := time.Now()
	siteAccountEnd(&exec.Cmd{Args: []string{"agent", "--scope=" + scope, "--slice=fixed", "--"}})
	if !gone(pid) {
		t.Fatalf("the program %d outlived the step", pid)
	}
	t.Logf("ended in %v", time.Since(start))
	for i := 0; i < 100; i++ {
		if _, err := os.Stat(filepath.Join(siteSliceCgroupRoot, "system.slice", scope)); os.IsNotExist(err) {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if _, err := os.Stat(filepath.Join(siteSliceCgroupRoot, "system.slice", scope)); err == nil {
		t.Errorf("the scope %s stayed", scope)
	}
	// An earlier Agent's step: nobody ended it; the start does.
	pid, _ = leaveAProgram(t)
	cleanLeftStepScopes()
	if !gone(pid) {
		t.Fatalf("the program %d an earlier Agent's step left outlived the start", pid)
	}
}
