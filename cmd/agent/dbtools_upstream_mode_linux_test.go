//go:build linux

package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// Slice C2, first fix round, point 1: the keyed file through the REAL writer
// on a temporary folder (the test's own account stands for root there).

// testDBToolsTempFiles lists the writer's temporary files beside path.
func testDBToolsTempFiles(t *testing.T, path string) []os.FileInfo {
	t.Helper()
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	var out []os.FileInfo
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), "."+filepath.Base(path)+".celikpanel-") {
			info, err := entry.Info()
			if err != nil {
				t.Fatal(err)
			}
			out = append(out, info)
		}
	}
	return out
}

func TestDBToolsKeyedFileIsRootOnlyOverAnEarlierFile(t *testing.T) {
	tools, roots, sockets := testDBToolsParts()
	path := filepath.Join(t.TempDir(), "celikpanel-dbtools.conf")
	earlier := renderDBToolsConfig(tools, roots, sockets)
	if err := os.WriteFile(path, []byte(earlier), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0o644); err != nil {
		t.Fatal(err)
	}
	// The temporary file that holds the key, as it is just before it is
	// renamed into place (its mode at creation is the writer's own test).
	seen := 0
	secureWriteExactModeHook = func() {
		for _, info := range testDBToolsTempFiles(t, path) {
			seen++
			if info.Mode().Perm() != 0o600 {
				t.Errorf("a file with the key existed with mode %04o", uint32(info.Mode().Perm()))
			}
		}
	}
	t.Cleanup(func() { secureWriteExactModeHook = nil })
	keyed := renderDBToolsKeyedConfig(tools, roots, sockets, testDBToolsKeyA, dbToolsServerLimits{})
	if err := writeDBToolsConfFile(path, []byte(keyed)); err != nil {
		t.Fatalf("the keyed form is written: %v", err)
	}
	if seen != 1 {
		t.Fatalf("the temporary file was looked at %d times", seen)
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("over an existing 0644 file the keyed form ends 0600: %v %v", info.Mode().Perm(), err)
	}

	// The put-back: a keyed form put back over an earlier 0644 file is 0600
	// too; an earlier form put back keeps the mode it had.
	keyedSnapshot, err := snapshotMailFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(earlier), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0o644); err != nil {
		t.Fatal(err)
	}
	earlierSnapshot, err := snapshotMailFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := restoreDBToolsConfFile(keyedSnapshot); err != nil {
		t.Fatalf("the keyed form is put back: %v", err)
	}
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("a keyed form put back is 0600: %v %v", info.Mode().Perm(), err)
	}
	if err := restoreDBToolsConfFile(earlierSnapshot); err != nil {
		t.Fatalf("the earlier form is put back: %v", err)
	}
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0o644 {
		t.Fatalf("an earlier form put back keeps its 0644: %v %v", info.Mode().Perm(), err)
	}
	if len(testDBToolsTempFiles(t, path)) != 0 {
		t.Fatalf("no temporary file is left")
	}
}

// First fix round, point 5: a tool installed on a server with no tools' file
// and no key file: the key is made and the file is written keyed, 0600
// (dbToolsNextForm then the real writer, as configureDBToolsWith does).
func TestDBToolsFirstInstallIsKeyed(t *testing.T) {
	tools, roots, sockets := testDBToolsParts()
	path := filepath.Join(t.TempDir(), "celikpanel-dbtools.conf")
	key, _ := testDBToolsKeyOps(t)
	keyed, made, limits, err := dbToolsNextForm("", key)
	if err != nil || !keyed {
		t.Fatalf("a first install is keyed: %v %v", keyed, err)
	}
	if _, err := os.Stat(key.path); err != nil {
		t.Fatalf("the key is made at the first install: %v", err)
	}
	if err := writeDBToolsConfFile(path, []byte(renderDBToolsKeyedConfig(tools, roots, sockets, made, limits))); err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got, _, ok := dbToolsKeyedForm(string(content)); !ok || got != made {
		t.Fatalf("the file asks for the key file's key")
	}
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("written 0600: %v %v", info.Mode().Perm(), err)
	}
	// A bad key file still stops the write (its Problems line says why).
	if err := os.Chmod(key.path, 0o644); err != nil {
		t.Fatal(err)
	}
	var bad *errDBToolsKey
	if _, _, _, err := dbToolsNextForm("", key); !errors.As(err, &bad) {
		t.Fatalf("a bad key file stops the write: %v", err)
	}
}

// The step run twice through the real writer: written once (0600), then
// left alone; nginx reloaded once.
func TestDBToolsServerStepRealWriterWritesOnce(t *testing.T) {
	tools, roots, sockets := testDBToolsParts()
	path := filepath.Join(t.TempDir(), "celikpanel-dbtools.conf")
	if err := os.WriteFile(path, []byte(renderDBToolsConfig(tools, roots, sockets)), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0o644); err != nil {
		t.Fatal(err)
	}
	key, _ := testDBToolsKeyOps(t)
	host := testDBToolsHost("", 0)
	ops := host.ops(t, key)
	writes := 0
	ops.snapshot = func() (mailFileSnapshot, error) { return snapshotMailFile(path) }
	ops.write = func(content []byte) error { writes++; return writeDBToolsConfFile(path, content) }
	ops.restore = restoreDBToolsConfFile
	ops.fileOwner = os.Geteuid()
	for run := 1; run <= 2; run++ {
		row := closeDBToolsServerWith(context.Background(), ops)
		want := transport.SideDoorsDBToolsWritten
		if run == 2 {
			want = transport.SideDoorsDBToolsKeyed
		}
		if row.State != want {
			t.Fatalf("run %d: %+v", run, row)
		}
	}
	if writes != 1 || host.reloads != 1 {
		t.Fatalf("the step writes once and reloads once: writes=%d reloads=%d", writes, host.reloads)
	}
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("the keyed file is 0600: %v %v", info.Mode().Perm(), err)
	}
}
