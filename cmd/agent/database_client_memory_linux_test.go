//go:build linux

package main

import (
	"os/exec"
	"testing"
)

// A client ended by SIGKILL is "killed"; one that exited with a status, or
// ended by another signal, is not (database_client_memory.go).
func TestDatabaseClientKilledIsSIGKILLOnly(t *testing.T) {
	for _, c := range []struct {
		script string
		want   bool
	}{
		{"kill -KILL $$", true},
		{"kill -TERM $$", false},
		{"exit 1", false},
		{"exit 137", false},
	} {
		err := exec.Command("/bin/sh", "-c", c.script).Run()
		if got := databaseClientKilled(err); got != c.want {
			t.Fatalf("%q (%v): killed = %v, want %v", c.script, err, got, c.want)
		}
	}
	if databaseClientKilled(nil) {
		t.Fatal("no error was taken for a kill")
	}
}
