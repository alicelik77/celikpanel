//go:build linux

package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"golang.org/x/sys/unix"

	"github.com/alicelik/celikpanel/internal/sandboxbind"
	"github.com/alicelik/celikpanel/internal/sitesandbox"
)

// siteAccountTestUID has no account: the kernel needs none.
const siteAccountTestUID = 61009

// siteAccountFakeAgent makes this test binary a stand-in Agent that starts
// one command through siteAccountCommand and waits to be killed.
const siteAccountFakeAgent = "CELIKPANEL_TEST_SITE_ACCOUNT_FAKE_AGENT"

func init() {
	// siteAccountCommand starts /proc/self/exe, here this test binary, under
	// the helper's name: it runs the step, with no root of this machine.
	if sandboxHelperMode() && len(os.Args) > 1 && os.Args[1] == sandboxbind.RunAsSiteCommand {
		os.Exit(sandboxbind.RunAsSiteWithRoots(os.Args[2:], os.Stderr, nil))
	}
	if os.Getenv(siteAccountFakeAgent) == "1" {
		cmd := siteAccountCommand(context.Background(), siteAccountTestUID, siteAccountTestUID, "/", []string{"/usr/bin/sleep", "300"}, true)
		cmd.Env = []string{}
		if err := cmd.Start(); err != nil {
			fmt.Println("start:", err)
			os.Exit(1)
		}
		fmt.Println(cmd.Process.Pid)
		time.Sleep(time.Hour)
		os.Exit(0)
	}
}

// The words: the Agent's own program under the helper's name, the step, the
// account, the folder, the program, "--" and the command as it is; the
// parent-death signal always, the process group and its kill when asked; no
// Credential (the step changes the account), no Dir (the step enters it).
func TestSiteAccountCommandWords(t *testing.T) {
	argv := []string{"/bin/sh", "-c", `umask 027; exec "$@"`, "sh", "--uid=0", "--", "--program=/x", "$(id)"}
	cmd := siteAccountCommand(context.Background(), 1005, 1006, "/var/www/celikpanel/sites/shop.example.com", argv, true)
	if cmd.Err != nil {
		t.Fatal(cmd.Err)
	}
	want := append([]string{sitesandbox.HelperName, sandboxbind.RunAsSiteCommand, "--uid=1005", "--gid=1006",
		"--dir=/var/www/celikpanel/sites/shop.example.com", "--program=/bin/sh", "--"}, argv...)
	if !reflect.DeepEqual(cmd.Args, want) || cmd.Path != "/proc/self/exe" || cmd.Dir != "" {
		t.Fatalf("path %s dir %q args %q", cmd.Path, cmd.Dir, cmd.Args)
	}
	a := cmd.SysProcAttr
	if a == nil || a.Credential != nil || a.Pdeathsig != syscall.SIGKILL || !a.Setpgid || cmd.Cancel == nil || cmd.WaitDelay != 5*time.Second {
		t.Fatalf("process attributes %+v cancel %v delay %v", a, cmd.Cancel != nil, cmd.WaitDelay)
	}
	plain := siteAccountCommand(context.Background(), 1005, 1005, "/", []string{"/bin/mkdir", "-p", "--", "/x"}, false)
	if plain.Err != nil || plain.SysProcAttr.Setpgid || plain.SysProcAttr.Pdeathsig != syscall.SIGKILL || plain.SysProcAttr.Credential != nil || plain.WaitDelay != 0 {
		t.Fatalf("without the group: %+v %v", plain.SysProcAttr, plain.Err)
	}
}

// The program is the Agent's own running binary, never a helper copy on
// disk: an earlier or an owner's helper is never asked (the old-helper case).
func TestSiteAccountCommandIsTheAgentsOwnProgram(t *testing.T) {
	if siteAccountHelperProgram != "/proc/self/exe" {
		t.Fatalf("the step's program is %s", siteAccountHelperProgram)
	}
	cmd := siteAccountCommand(context.Background(), 1005, 1005, "/", []string{"/bin/true"}, false)
	if strings.HasPrefix(cmd.Path, sitesandbox.EgressDir) || filepath.Base(cmd.Args[0]) != sitesandbox.HelperName {
		t.Fatalf("%s %q", cmd.Path, cmd.Args)
	}
}

// A bare name is looked up in the Agent's PATH as exec.Command does, with
// the same error; a request that can never be a site's never starts.
func TestSiteAccountCommandLooksUpAndRefuses(t *testing.T) {
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("no sh")
	}
	if cmd := siteAccountCommand(context.Background(), 1005, 1005, "/", []string{"sh", "-c", "true"}, false); cmd.Err != nil || cmd.Args[5] != "--program="+sh {
		t.Fatalf("%q %v", cmd.Args, cmd.Err)
	}
	missing := "no-such-program-r4c3"
	cmd := siteAccountCommand(context.Background(), 1005, 1005, "/", []string{missing}, false)
	if cmd.Err == nil || cmd.Err.Error() != exec.Command(missing).Err.Error() {
		t.Fatalf("%v", cmd.Err)
	}
	for name, c := range map[string]*exec.Cmd{
		"root":             siteAccountCommand(context.Background(), 0, 0, "/", []string{"/bin/true"}, false),
		"system account":   siteAccountCommand(context.Background(), 999, 999, "/", []string{"/bin/true"}, false),
		"relative program": siteAccountCommand(context.Background(), 1005, 1005, "/", []string{"bin/true"}, false),
		"relative folder":  siteAccountCommand(context.Background(), 1005, 1005, "site", []string{"/bin/true"}, false),
		"empty":            siteAccountCommand(context.Background(), 1005, 1005, "/", nil, false),
	} {
		if c.Err == nil || c.Start() == nil || c.Process != nil {
			t.Errorf("%s: started", name)
		}
	}
}

// No file of the Agent starts a process with a site's account by itself any
// more: the five runners go through the step, and the only Credentials left
// are root's (certbot), the panel's own service account (the password check)
// and the PostgreSQL cluster's owner.
func TestNoSiteAccountCredentialOutsideTheStep(t *testing.T) {
	allowed := map[string]bool{
		"certbot_process_identity_linux.go": true, "database_password_check_linux.go": true, "pg_exec_linux.go": true,
	}
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	credential := regexp.MustCompile(`Credential\s*(:|=)\s*&?\s*syscall\.Credential|Credential:\s*\w+Credential\(`)
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if credential.Match(raw) && !allowed[f] {
			t.Errorf("%s starts a process with a Credential of its own; a site's account goes through siteAccountCommand", f)
		}
	}
	for _, f := range []string{"database_tools_exec_linux.go", "apps_catalog_exec_linux.go", "runtime_apps_linux.go", "service_apps_linux.go", "wordpress_site_linux.go"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(raw), "siteAccountCommand(") {
			t.Errorf("%s does not use siteAccountCommand", f)
		}
	}
}

func requireRootForSiteAccount(t *testing.T) {
	t.Helper()
	if os.Geteuid() != 0 {
		t.Skip("needs root: the step enters a mount namespace and changes to another uid (CI runs as an ordinary account)")
	}
}

// As the account, in the folder, with the Agent's umask and exactly the
// environment the caller set; the input streams through.
func TestSiteAccountCommandRunsAsTheAccount(t *testing.T) {
	requireRootForSiteAccount(t)
	env := []string{"PATH=/usr/bin:/bin", "HOME=/", "MYSQL_PWD=a b=c", "LC_ALL=C"}
	cmd := siteAccountCommand(context.Background(), siteAccountTestUID, siteAccountTestUID, "/", []string{"/usr/bin/env"}, true)
	cmd.Env = env
	out, err := cmd.CombinedOutput()
	if err != nil || strings.TrimSpace(string(out)) != strings.Join(env, "\n") {
		t.Fatalf("env: %v %q", err, out)
	}
	mask := unix.Umask(0o027)
	unix.Umask(mask)
	cmd = siteAccountCommand(context.Background(), siteAccountTestUID, siteAccountTestUID, "/usr", []string{"/bin/sh", "-c", "pwd; umask; id -u; id -g; id -G; grep ^CapEff /proc/self/status"}, true)
	cmd.Env = env
	out, err = cmd.CombinedOutput()
	want := fmt.Sprintf("/usr\n%04o\n%d\n%d\n%d\nCapEff:\t0000000000000000", mask, siteAccountTestUID, siteAccountTestUID, siteAccountTestUID)
	if err != nil || strings.TrimSpace(string(out)) != want {
		t.Fatalf("%v\n%s\nwant\n%s", err, out, want)
	}
	// The first line comes back before the second is written: nothing holds
	// the whole input.
	cmd = siteAccountCommand(context.Background(), siteAccountTestUID, siteAccountTestUID, "/", []string{"/bin/cat"}, true)
	cmd.Env = env
	in, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(in, "first\n"); err != nil {
		t.Fatal(err)
	}
	lines := bufio.NewReader(stdout)
	got := make(chan string, 1)
	go func() { line, _ := lines.ReadString('\n'); got <- line }()
	select {
	case line := <-got:
		if line != "first\n" {
			t.Fatalf("%q", line)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the first line did not come back before the input ended")
	}
	_, _ = io.WriteString(in, "second\n")
	in.Close()
	rest, _ := io.ReadAll(lines)
	if err := cmd.Wait(); err != nil || string(rest) != "second\n" {
		t.Fatalf("%v %q", err, rest)
	}
	// The command's own exit status comes back as it is.
	cmd = siteAccountCommand(context.Background(), siteAccountTestUID, siteAccountTestUID, "/", []string{"/bin/sh", "-c", "exit 7"}, true)
	cmd.Env = env
	var exit *exec.ExitError
	if err := cmd.Run(); !errors.As(err, &exit) || exit.ExitCode() != 7 {
		t.Fatalf("%v", err)
	}
}

// gone waits until pid has left (or is a zombie its parent has not reaped).
func gone(pid int) bool {
	for i := 0; i < 200; i++ {
		stat, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
		if err != nil {
			return true
		}
		if fields := strings.Fields(string(stat[strings.LastIndexByte(string(stat), ')')+1:])); len(fields) > 0 && fields[0] == "Z" {
			return true
		}
		time.Sleep(25 * time.Millisecond)
	}
	return false
}

// startWithChild runs `sh -c 'sleep 300 & echo $!; wait'` through the step
// and returns the command and the child's pid.
func startWithChild(t *testing.T, ctx context.Context) (*exec.Cmd, int) {
	t.Helper()
	cmd := siteAccountCommand(ctx, siteAccountTestUID, siteAccountTestUID, "/", []string{"/bin/sh", "-c", "sleep 300 & echo $!; wait"}, true)
	cmd.Env = []string{"PATH=/usr/bin:/bin"}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	line, err := bufio.NewReader(stdout).ReadString('\n')
	child, convErr := strconv.Atoi(strings.TrimSpace(line))
	if err != nil || convErr != nil {
		_ = unix.Kill(-cmd.Process.Pid, unix.SIGKILL)
		_ = cmd.Wait()
		t.Fatalf("the child's pid: %q %v", line, err)
	}
	return cmd, child
}

// Cancelling kills the wrapped command and its children (the process group).
func TestSiteAccountCommandKillsTheGroupOnCancel(t *testing.T) {
	requireRootForSiteAccount(t)
	ctx, cancel := context.WithCancel(context.Background())
	cmd, child := startWithChild(t, ctx)
	cancel()
	_ = cmd.Wait()
	if !gone(cmd.Process.Pid) || !gone(child) {
		t.Fatalf("left behind: command %d %v, child %d %v", cmd.Process.Pid, gone(cmd.Process.Pid), child, gone(child))
	}
}

// The time limit kills the wrapped command and its children.
func TestSiteAccountCommandKillsTheGroupAtTheTimeLimit(t *testing.T) {
	requireRootForSiteAccount(t)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	start := time.Now()
	cmd, child := startWithChild(t, ctx)
	_ = cmd.Wait()
	if time.Since(start) > 30*time.Second || ctx.Err() == nil {
		t.Fatalf("the limit did not end it (%v)", time.Since(start))
	}
	if !gone(cmd.Process.Pid) || !gone(child) {
		t.Fatalf("left behind: command %d, child %d", cmd.Process.Pid, child)
	}
}

// An Agent that dies leaves no site-account command behind: the step sets
// the parent-death signal again after the change of account.
func TestSiteAccountCommandEndsWithTheAgent(t *testing.T) {
	requireRootForSiteAccount(t)
	agent := exec.Command("/proc/self/exe", "-test.run=^$")
	agent.Env = append(os.Environ(), siteAccountFakeAgent+"=1")
	stdout, err := agent.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := agent.Start(); err != nil {
		t.Fatal(err)
	}
	line, err := bufio.NewReader(stdout).ReadString('\n')
	pid, convErr := strconv.Atoi(strings.TrimSpace(line))
	if err != nil || convErr != nil {
		_ = agent.Process.Kill()
		_ = agent.Wait()
		t.Fatalf("the stand-in Agent said %q (%v)", line, err)
	}
	// The command runs as the account before the Agent dies.
	for i := 0; i < 200; i++ {
		if exe, _ := os.Readlink("/proc/" + strconv.Itoa(pid) + "/exe"); exe == "/usr/bin/sleep" {
			break
		}
		time.Sleep(25 * time.Millisecond)
	}
	if err := agent.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_ = agent.Wait()
	if !gone(pid) {
		_ = unix.Kill(pid, unix.SIGKILL)
		t.Fatalf("the command %d outlived the Agent", pid)
	}
}
