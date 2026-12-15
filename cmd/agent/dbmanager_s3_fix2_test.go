package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/sitesandbox"
	"github.com/alicelik/celikpanel/internal/transport"
)

// S3 fix round 2 (13 December 2026), decision 5: the tool-wide reading of the
// owner's drop-ins is bounded and says what it did not read. Test values only.

// dbmToolWideState is the reading with no subscription of an installed tool.
func dbmToolWideState(t *testing.T, f *dbmFake) transport.DBManagerResponse {
	t.Helper()
	done := make(chan transport.DBManagerResponse, 1)
	go func() { done <- f.sys.State(context.Background(), 0) }()
	select {
	case s := <-done:
		if !s.OK {
			t.Fatalf("%+v", s)
		}
		return s
	case <-time.After(20 * time.Second):
		t.Fatal("the reading blocked")
	}
	return transport.DBManagerResponse{}
}

// TestDBManagerDropInReadingIsBoundedAndSaysWhatItSkips: a `.d` path that is
// a link or a file, a drop-in that is a link or a pipe, and a directory with
// more names than the reading lists are each said with their path and never
// read; the system.control places are read like the other two; no value of a
// setting is in the answer.
func TestDBManagerDropInReadingIsBoundedAndSaysWhatItSkips(t *testing.T) {
	runtime := swapDBMRuntimeDir(t)
	f := newDBMFake(t, true, dbmMariaDB)
	dbmInstalled(t, f)
	if s := dbmToolWideState(t, f); len(s.Findings) != 0 {
		t.Fatalf("a clean tool: %s", dbmFindingCodes(s.Findings))
	}
	service := sitesandbox.DBManagerServiceTemplate
	template := filepath.Join(f.sys.unitDir, service)

	// A `.d` path that is a link to a real directory: not followed, said.
	elsewhere := t.TempDir()
	writeDBMTestFile(t, filepath.Join(elsewhere, "home.conf"), "[Service]\nBindPaths=/home\n")
	if err := os.Symlink(elsewhere, template+".d"); err != nil {
		t.Fatal(err)
	}
	if got := dbmFindingCodes(dbmToolWideState(t, f).Findings); got != dbmSettingUnread+":@"+template+".d#" {
		t.Fatalf("a linked .d: %s", got)
	}
	_ = os.Remove(template + ".d")
	// A `.d` path that is a file.
	writeDBMTestFile(t, template+".d", "not a directory\n")
	if got := dbmFindingCodes(dbmToolWideState(t, f).Findings); got != dbmSettingUnread+":@"+template+".d#" {
		t.Fatalf("a .d file: %s", got)
	}
	_ = os.Remove(template + ".d")

	// A drop-in that is a pipe: opened without waiting, not read, said.
	runtimeDir := filepath.Join(runtime, service+".d")
	if err := os.MkdirAll(runtimeDir, 0o755); err != nil {
		t.Fatal(err)
	}
	pipe := filepath.Join(runtimeDir, "pipe.conf")
	if err := syscall.Mkfifo(pipe, 0o644); err != nil {
		t.Fatal(err)
	}
	if got := dbmFindingCodes(dbmToolWideState(t, f).Findings); got != dbmSettingUnread+":@"+pipe+"#" {
		t.Fatalf("a pipe: %s", got)
	}
	_ = os.RemoveAll(runtimeDir)

	// More names than the reading lists: said, with the directory.
	crowded := template + ".d"
	for i := 0; i < dbmDropInNamesMax+6; i++ {
		writeDBMTestFile(t, filepath.Join(crowded, fmt.Sprintf("note-%03d.txt", i)), "x\n")
	}
	if got := dbmFindingCodes(dbmToolWideState(t, f).Findings); got != dbmSettingsMore+":@"+crowded+"#" {
		t.Fatalf("a crowded .d: %s", got)
	}
	_ = os.RemoveAll(crowded)
	// Exactly the cap of names: nothing more to say.
	for i := 0; i < dbmDropInNamesMax; i++ {
		writeDBMTestFile(t, filepath.Join(crowded, fmt.Sprintf("note-%03d.txt", i)), "x\n")
	}
	if s := dbmToolWideState(t, f); len(s.Findings) != 0 {
		t.Fatalf("a full .d: %s", dbmFindingCodes(s.Findings))
	}
	_ = os.RemoveAll(crowded)

	// The system.control places are read like the other two.
	var want []string
	for _, control := range dbmControlUnitDirs {
		path := filepath.Join(control, service+".d", "50-home.conf")
		writeDBMTestFile(t, path, "[Service]\nBindPaths=/home\n")
		want = append(want, sitesandbox.DBMReducedByOwner+":BindPaths@"+path+"#")
	}
	if got := dbmFindingCodes(dbmToolWideState(t, f).Findings); got != strings.Join(want, " ") {
		t.Fatalf("system.control:\n got %s\nwant %s", got, strings.Join(want, " "))
	}
	for _, control := range dbmControlUnitDirs {
		_ = os.RemoveAll(filepath.Join(control, service+".d"))
	}

	// No value of a setting is in the answer, whatever the reading names.
	const value = "dbm-test-value-not-to-be-returned"
	writeDBMTestFile(t, filepath.Join(template+".d", "env.conf"), "[Service]\nEnvironment=X="+value+"\nBindPaths=/srv/"+value+"\n")
	s := dbmToolWideState(t, f)
	raw, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Findings) == 0 || strings.Contains(string(raw), value) {
		t.Fatalf("a value in the answer, or nothing named: %s", dbmFindingCodes(s.Findings))
	}
}
