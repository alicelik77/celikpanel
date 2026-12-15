//go:build linux

package main

import (
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// Review SF3 on a real process (root only): a program whose main thread
// exits while another thread runs shows "State: Z" for its thread-group
// leader, but it lives, keeps its files open and can start processes. It is
// not "ended": the deletion's loop sends it the signal through its
// descriptor and it ends for real.
func TestAProgramWhoseMainThreadExitedIsNotTakenAsEnded(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("needs root to run a program as another uid")
	}
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 is not installed here")
	}
	exitNumber := map[string]string{"amd64": "60", "arm64": "93"}[runtime.GOARCH]
	if exitNumber == "" {
		t.Skipf("no exit system call number for %s", runtime.GOARCH)
	}
	const uid = 64919
	savedLookup, savedGrace, savedLimit := fileAccessLookupAccount, siteProcessGrace, siteProcessLimit
	t.Cleanup(func() {
		fileAccessLookupAccount, siteProcessGrace, siteProcessLimit = savedLookup, savedGrace, savedLimit
	})
	siteProcessGrace, siteProcessLimit = 300*time.Millisecond, 10*time.Second
	fileAccessLookupAccount = func(name string) (fileAccessAccount, error) {
		return fileAccessAccount{Name: name, UID: uid}, nil
	}
	// The main thread leaves through the raw exit system call (not
	// exit_group): the process goes on in its second thread.
	script := "import threading, time, ctypes\n" +
		"threading.Thread(target=time.sleep, args=(600,)).start()\n" +
		"ctypes.CDLL(None).syscall(" + exitNumber + ", 0)\n"
	cmd := exec.Command(python, "-c", script)
	cmd.SysProcAttr = &syscall.SysProcAttr{Credential: &syscall.Credential{Uid: uid, Gid: uid}}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	t.Cleanup(func() { _ = cmd.Process.Kill() })

	// Wait until the leader shows Z with its other thread alive.
	status := "/proc/" + strconv.Itoa(cmd.Process.Pid) + "/status"
	deadline := time.Now().Add(5 * time.Second)
	for {
		text, err := os.ReadFile(status)
		if err == nil && strings.Contains(string(text), "\nState:\tZ") && !strings.Contains(string(text), "\nThreads:\t1\n") {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("the program never reached a zombie leader with a live thread: %s %v", text, err)
		}
		time.Sleep(20 * time.Millisecond)
	}
	process, ok := readFileAccessProcess(cmd.Process.Pid)
	if !ok || process.Ended {
		t.Fatalf("a zombie leader with a live thread read as %+v (ok %t)", process, ok)
	}

	if err := endSiteAccountProcesses("example_test"); err != nil {
		t.Fatal(err)
	}
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("the program still runs after the loop said none was left")
	}
}
