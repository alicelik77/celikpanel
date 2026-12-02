//go:build linux

package secureconfigwriter

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/alicelik/celikpanel/internal/dnsengineartifact"
	"golang.org/x/sys/unix"
)

func TestWriteRequiresExactOwnedPreimage(t *testing.T) {
	path := filepath.Join(t.TempDir(), "named.conf")
	before := []byte("owner content\n")
	if err := os.WriteFile(path, before, 0o600); err != nil {
		t.Fatal(err)
	}
	owner := &Owner{UID: uint32(os.Geteuid()), GID: uint32(os.Getegid())}
	expected := dnsengineartifact.FileSnapshot{
		Path: path, Exists: true, Mode: 0o600, OwnerKnown: true,
		UID: owner.UID, GID: owner.GID,
		Data: before, SHA256: dnsengineartifact.DigestBytes(before),
	}
	if err := Write(path, []byte("managed\n"), 0o600, &expected, Options{RequiredOwner: owner}); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != "managed\n" {
		t.Fatalf("published %q: %v", got, err)
	}
	if err := Write(path, []byte("stale write\n"), 0o600, &expected, Options{RequiredOwner: owner}); err == nil {
		t.Fatal("stale preimage accepted")
	}
	got, err = os.ReadFile(path)
	if err != nil || string(got) != "managed\n" {
		t.Fatalf("stale write changed file to %q: %v", got, err)
	}
}

func TestWriteAbsentPreimageRefusesInterloper(t *testing.T) {
	path := filepath.Join(t.TempDir(), "named.conf")
	expected := dnsengineartifact.FileSnapshot{Path: path}
	owner := &Owner{UID: uint32(os.Geteuid()), GID: uint32(os.Getegid())}
	err := Write(path, []byte("managed\n"), 0o600, &expected, Options{
		RequiredOwner: owner,
		BeforeFinalParentProof: func() {
			if err := os.WriteFile(path, []byte("interloper\n"), 0o600); err != nil {
				t.Fatal(err)
			}
		},
	})
	if !errors.Is(err, unix.EEXIST) {
		t.Fatalf("publish error = %v, want EEXIST", err)
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != "interloper\n" {
		t.Fatalf("interloper changed to %q: %v", got, err)
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil || len(entries) != 1 {
		t.Fatalf("staging entries = %v: %v", entries, err)
	}
}

func TestWriteRefusesSymlinkParent(t *testing.T) {
	inside, outside := t.TempDir(), t.TempDir()
	link := filepath.Join(inside, "linked")
	if err := os.Symlink(outside, link); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(link, "named.conf")
	if err := Write(path, []byte("managed\n"), 0o600, nil, Options{}); err == nil {
		t.Fatal("symlink parent accepted")
	}
	if _, err := os.Lstat(filepath.Join(outside, "named.conf")); !os.IsNotExist(err) {
		t.Fatalf("outside target created: %v", err)
	}
}

// ForceMode (slice C2, first fix round, point 1): over an existing 0644 file
// the published file has exactly the asked 0600, and so has the temporary
// file from the moment it is created; without the option the existing mode
// is kept as before.
func TestWriteForceModeOverAnExistingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "celikpanel-dbtools.conf")
	if err := os.WriteFile(path, []byte("earlier\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0o644); err != nil {
		t.Fatal(err)
	}
	var created []uint32
	afterTempCreate = func(parentFD int, name string) {
		var st unix.Stat_t
		if err := unix.Fstatat(parentFD, name, &st, unix.AT_SYMLINK_NOFOLLOW); err != nil {
			t.Fatal(err)
		}
		created = append(created, st.Mode&0o777)
	}
	t.Cleanup(func() { afterTempCreate = nil })
	if err := Write(path, []byte("private\n"), 0o600, nil, Options{ForceMode: true}); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("published mode = %v (%v), want 0600", info.Mode().Perm(), err)
	}
	if len(created) != 1 || created[0]&0o077 != 0 {
		t.Fatalf("the temporary file was created with %04o, readable by others", created)
	}
	// The default is unchanged: an existing file's mode is kept.
	if err := os.Chmod(path, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Write(path, []byte("ordinary\n"), 0o600, nil, Options{}); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0o644 {
		t.Fatalf("without ForceMode the existing mode is kept: %v %v", info.Mode().Perm(), err)
	}
}
