//go:build linux

package main

import (
	"errors"
	"os"
	"os/exec"
	"syscall"
	"testing"
	"time"
)

// Review S6 on a real process: a program of the account that ignores SIGTERM
// is ended all the same (through its descriptor, SIGKILL after the grace),
// read from /proc. Root only: the program runs as an unused uid.
func TestSiteAccountProcessThatIgnoresSIGTERMIsEndedForReal(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("needs root to run a program as another uid")
	}
	const uid = 64917
	savedLookup, savedGrace, savedLimit := fileAccessLookupAccount, siteProcessGrace, siteProcessLimit
	t.Cleanup(func() {
		fileAccessLookupAccount, siteProcessGrace, siteProcessLimit = savedLookup, savedGrace, savedLimit
	})
	siteProcessGrace, siteProcessLimit = 300*time.Millisecond, 10*time.Second
	fileAccessLookupAccount = func(name string) (fileAccessAccount, error) {
		return fileAccessAccount{Name: name, UID: uid}, nil
	}
	cmd := exec.Command("/bin/sh", "-c", "trap '' TERM; while :; do sleep 1; done")
	cmd.SysProcAttr = &syscall.SysProcAttr{Credential: &syscall.Credential{Uid: uid, Gid: uid}}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	t.Cleanup(func() { _ = cmd.Process.Kill() })
	// Let the shell set its trap before the first signal.
	time.Sleep(200 * time.Millisecond)
	if err := endSiteAccountProcesses("example_test"); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		var exit *exec.ExitError
		if !errors.As(err, &exit) {
			t.Fatalf("the program ended with %v", err)
		}
		if status, ok := exit.Sys().(syscall.WaitStatus); !ok || !status.Signaled() || status.Signal() != syscall.SIGKILL {
			t.Fatalf("the program was not ended by SIGKILL: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the program still runs")
	}
	processes, err := fileAccessProcesses()
	if err != nil {
		t.Fatal(err)
	}
	for _, process := range processes {
		if runsAsUID(process, uid) {
			t.Fatalf("process %d of the uid is left", process.PID)
		}
	}
}
