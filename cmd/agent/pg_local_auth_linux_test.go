//go:build linux

package main

import (
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// The step through the configuration editor's real write
// (applyDatabaseConfigUpdate) on a real file: only PostgreSQL and the reload
// are stand-ins.
func archPGLocalAuthOnDisk(t *testing.T, content string) (*dbConfigFakes, string, archPGLocalAuthOps) {
	t.Helper()
	fake := installDBConfigFakes(t)
	path := writeOwnerFile(t, "pg_hba.conf", content, 0o600)
	oldPath := archPGHBAPath
	t.Cleanup(func() { archPGHBAPath = oldPath; archPGLocalAuthRemember(nil, "") })
	archPGHBAPath = path
	archPGLocalAuthRemember(nil, "")
	fake.queryAnswer = func(statement string) (string, error) {
		if strings.Contains(statement, "pg_authid") {
			return "file=" + path + "\nmd5=0\n", nil
		}
		return "file=" + path + "\n", nil
	}
	ops := hostArchPGLocalAuthOps(fake.reload)
	ops.family = func() string { return "pacman" }
	return fake, path, ops
}

func TestArchPGLocalAuthWritesTheFileTheWayTheEditorDoes(t *testing.T) {
	before := initdbPGHBA(t, "pg_hba.conf.sample-18", "trust", "trust", true)
	fake, path, ops := archPGLocalAuthOnDisk(t, before)
	infoBefore, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}

	got := closeArchPGLocalAuth(ops)
	if got == nil || got.State != transport.PostgreSQLLocalAuthChanged || got.HostMethod != "scram-sha-256" {
		t.Fatalf("step = %+v, want changed", got)
	}
	want, _ := pgHBAInitdbRewrite(before, "scram-sha-256")
	if now := readFileForTest(t, path); now != want {
		t.Fatalf("file =\n%s\nwant\n%s", now, want)
	}
	infoAfter, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if infoAfter.Mode().Perm() != 0o600 || infoAfter.Mode().Perm() != infoBefore.Mode().Perm() {
		t.Fatalf("mode %v, was %v", infoAfter.Mode().Perm(), infoBefore.Mode().Perm())
	}
	// A reload, never a restart, of the unit dbConfigTargetFor names for Arch.
	if strings.Join(fake.reloads, ",") != "postgresql" {
		t.Fatalf("reloads = %q", fake.reloads)
	}
	if target, ok := dbConfigTargetFor(archPGDataDir + "/pg_hba.conf"); !ok || target.kind != dbConfigHBA || target.unit != "postgresql" {
		t.Fatalf("the editor's target for Arch's file = %+v (%v)", target, ok)
	}
	// The editor's backup of the previous file stands beside it.
	backups := 0
	for _, name := range namesBeside(t, path) {
		if strings.HasPrefix(name, "pg_hba.conf.celikpanel-backup-") {
			backups++
		}
	}
	if backups != 1 {
		t.Fatalf("beside the file: %q", namesBeside(t, path))
	}

	// Once.
	if again := closeArchPGLocalAuth(ops); again != nil {
		t.Fatalf("second run = %+v", again)
	}
	if len(fake.reloads) != 1 || readFileForTest(t, path) != want {
		t.Fatal("the second run changed something")
	}
}

func TestArchPGLocalAuthAFailingReloadLeavesTheFile(t *testing.T) {
	before := initdbPGHBA(t, "pg_hba.conf.sample-16-17", "trust", "trust", false)
	fake, path, ops := archPGLocalAuthOnDisk(t, before)
	fake.reloadErrors = []error{errors.New("reload failed"), errors.New("reload failed")}

	got := closeArchPGLocalAuth(ops)
	if got == nil || got.State != transport.PostgreSQLLocalAuthFailed || got.Detail == "" {
		t.Fatalf("step = %+v, want failed with a reason", got)
	}
	if now := readFileForTest(t, path); now != before {
		t.Fatalf("the file is not as it was:\n%s", now)
	}
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("mode after the failure: %v %v", info, err)
	}
	if page := readArchPGLocalAuth(ops); page == nil || page.State != transport.PostgreSQLLocalAuthFailed || page.Detail != got.Detail {
		t.Fatalf("page = %+v, want the failure", page)
	}
}

func TestArchPGLocalAuthAFailingWriteLeavesTheFile(t *testing.T) {
	before := initdbPGHBA(t, "pg_hba.conf.sample-18", "trust", "trust", true)

	// The file changes between the read and the write: the owner's newer file
	// stays, and nothing is reloaded.
	fake, path, ops := archPGLocalAuthOnDisk(t, before)
	ownerEdit := before + "# the owner, meanwhile\n"
	read := ops.read
	ops.read = func(p string) ([]byte, dnsSnapshotMetadata, error) {
		data, metadata, err := read(p)
		if err == nil {
			if writeErr := os.WriteFile(path, []byte(ownerEdit), 0o600); writeErr != nil {
				t.Fatal(writeErr)
			}
		}
		return data, metadata, err
	}
	got := closeArchPGLocalAuth(ops)
	if got == nil || got.State != transport.PostgreSQLLocalAuthFailed {
		t.Fatalf("step = %+v, want failed", got)
	}
	if now := readFileForTest(t, path); now != ownerEdit {
		t.Fatalf("the owner's file was replaced:\n%s", now)
	}
	if len(fake.reloads) != 0 {
		t.Fatalf("reloads = %q", fake.reloads)
	}

	// An owner that cannot be read: refused before anything is written.
	fake, path, ops = archPGLocalAuthOnDisk(t, before)
	read = ops.read
	ops.read = func(p string) ([]byte, dnsSnapshotMetadata, error) {
		data, metadata, err := read(p)
		metadata.OwnerKnown = false
		return data, metadata, err
	}
	if got := closeArchPGLocalAuth(ops); got == nil || got.State != transport.PostgreSQLLocalAuthFailed || !strings.Contains(got.Detail, "owner") {
		t.Fatalf("unknown owner: step = %+v", got)
	}
	if now := readFileForTest(t, path); now != before || len(fake.reloads) != 0 {
		t.Fatalf("unknown owner: the file or the service was touched")
	}
}
