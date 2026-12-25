package main

import (
	"context"
	"os"
	"testing"
)

// Prepare names the tool's release only when it answers OK, after it compared
// the installed program with the one this build carries; the panel sends the
// panel's look only to a release that takes it (cmd/panel/dbmanager_look.go).
func TestDBManagerPrepareNamesTheInstalledRelease(t *testing.T) {
	f := newDBMFake(t, true, dbmMariaDB)
	dbmInstalled(t, f)
	if resp := f.sys.Prepare(context.Background(), 7); !resp.OK || resp.Tool != "v0.1.0-beta.9" {
		t.Fatalf("ok %v, tool %q", resp.OK, resp.Tool)
	}
	if err := os.WriteFile(f.sys.program, []byte("another program"), 0o755); err != nil {
		t.Fatal(err)
	}
	if resp := f.sys.Prepare(context.Background(), 7); resp.Code != dbmProgramChanged || resp.Tool != "" {
		t.Fatalf("a program that is not the carried one: %s, tool %q", resp.Code, resp.Tool)
	}
}
