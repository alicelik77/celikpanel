//go:build linux

package main

import (
	"bytes"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// Only what a release up to beta.10 made itself is removed; everything that
// differs in one thing stays.
func TestOldWireGuardTempFilesAreRemovedExactly(t *testing.T) {
	var logged bytes.Buffer
	previous := log.Writer()
	log.SetOutput(&logged)
	t.Cleanup(func() { log.SetOutput(previous) })

	directory := t.TempDir()
	started := time.Now()
	age := func(path string, at time.Time) {
		t.Helper()
		if err := os.Chtimes(path, at, at); err != nil {
			t.Fatal(err)
		}
	}
	before := started.Add(-time.Hour)
	file := func(name string, mode os.FileMode, at time.Time) {
		t.Helper()
		path := filepath.Join(directory, name)
		if err := os.WriteFile(path, []byte("PrivateKey = secret-of-the-test"), mode); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(path, mode); err != nil {
			t.Fatal(err)
		}
		age(path, at)
	}
	folder := func(name string, mode os.FileMode, at time.Time, files ...string) {
		t.Helper()
		path := filepath.Join(directory, name)
		if err := os.Mkdir(path, 0o700); err != nil {
			t.Fatal(err)
		}
		for _, inner := range files {
			file(filepath.Join(name, inner), 0o600, before)
		}
		if err := os.Chmod(path, mode); err != nil {
			t.Fatal(err)
		}
		age(path, at)
	}

	// The names as the earlier releases made them.
	made, err := os.CreateTemp(directory, "celikpanel-wg-*.conf")
	if err != nil {
		t.Fatal(err)
	}
	_ = made.Close()
	age(made.Name(), before)
	madeDir, err := os.MkdirTemp(directory, "celikpanel-wg-strip-*")
	if err != nil {
		t.Fatal(err)
	}
	file(filepath.Join(filepath.Base(madeDir), "wg0.conf"), 0o600, before)
	age(madeDir, before)
	folder("celikpanel-wg-strip-12", 0o700, before) // cut off before the copy

	kept := []string{
		"celikpanel-wg-1.conf", "celikpanel-wg-2.conf", "celikpanel-wg-3.conf", "celikpanel-wg-4.conf",
		"celikpanel-wg-05.conf", "celikpanel-wg-x.conf", "celikpanel-wg-6.conf.bak", "my-celikpanel-wg-7.conf",
		"celikpanel-wg-12345678901.conf", "celikpanel-wg-8.conf", "linked",
		"celikpanel-wg-strip-1", "celikpanel-wg-strip-2", "celikpanel-wg-strip-3", "celikpanel-wg-strip-a", "wg0.conf",
	}
	file("celikpanel-wg-1.conf", 0o600, started.Add(time.Second)) // not older than the start
	file("celikpanel-wg-2.conf", 0o644, before)                   // not private
	if err := os.Symlink("wg0.conf", filepath.Join(directory, "celikpanel-wg-3.conf")); err != nil {
		t.Fatal(err)
	}
	folder("celikpanel-wg-4.conf", 0o700, before) // a folder under a file's name
	for _, name := range []string{"celikpanel-wg-05.conf", "celikpanel-wg-x.conf", "celikpanel-wg-6.conf.bak",
		"my-celikpanel-wg-7.conf", "celikpanel-wg-12345678901.conf", "celikpanel-wg-8.conf", "wg0.conf"} {
		file(name, 0o600, before)
	}
	if err := os.Link(filepath.Join(directory, "celikpanel-wg-8.conf"), filepath.Join(directory, "linked")); err != nil {
		t.Fatal(err)
	}
	folder("celikpanel-wg-strip-1", 0o700, before, "wg0.conf", "notes.txt")
	folder("celikpanel-wg-strip-2", 0o755, before, "wg0.conf")
	folder("celikpanel-wg-strip-3", 0o700, before, "other.conf")
	folder("celikpanel-wg-strip-a", 0o700, before, "wg0.conf")
	if os.Geteuid() == 0 {
		file("celikpanel-wg-9.conf", 0o600, before)
		if err := os.Chown(filepath.Join(directory, "celikpanel-wg-9.conf"), 65534, 65534); err != nil {
			t.Fatal(err)
		}
		kept = append(kept, "celikpanel-wg-9.conf")
	}

	if got := removeOldWireGuardTempFiles(directory, started); got != 3 {
		t.Errorf("removed %d, want 3", got)
	}
	entries, err := os.ReadDir(directory)
	if err != nil {
		t.Fatal(err)
	}
	var left []string
	for _, entry := range entries {
		left = append(left, entry.Name())
	}
	slices.Sort(kept)
	if !slices.Equal(left, kept) {
		t.Errorf("left:\n%s\nwant:\n%s", strings.Join(left, "\n"), strings.Join(kept, "\n"))
	}
	for _, inner := range []string{"celikpanel-wg-strip-1/wg0.conf", "celikpanel-wg-strip-2/wg0.conf", "celikpanel-wg-strip-3/other.conf"} {
		if _, err := os.Lstat(filepath.Join(directory, inner)); err != nil {
			t.Errorf("%s is gone: %v", inner, err)
		}
	}
	if text := logged.String(); !strings.Contains(text, "removed 3 temporary WireGuard file(s)") || strings.Contains(text, "secret-of-the-test") {
		t.Errorf("log: %q", text)
	}
	logged.Reset()
	if got := removeOldWireGuardTempFiles(directory, started); got != 0 || logged.Len() != 0 {
		t.Errorf("a second start removed %d and wrote %q", got, logged.String())
	}
}
