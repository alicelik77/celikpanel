//go:build linux

package main

import (
	"context"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

// mailMapTestGroup is the group the test gives the maps in place of Postfix's:
// a group the test process may give a file to (its own when it is not root).
func mailMapTestGroup(t *testing.T) int {
	t.Helper()
	gid := os.Getgid()
	if os.Geteuid() == 0 {
		gid = 113
	}
	old := postfixMapGroupID
	t.Cleanup(func() { postfixMapGroupID = old })
	postfixMapGroupID = func() (int, bool) { return gid, true }
	return gid
}

func mailMapOwner(t *testing.T, path string) (os.FileMode, int, int) {
	t.Helper()
	info, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	st := info.Sys().(*syscall.Stat_t)
	return info.Mode().Perm(), int(st.Uid), int(st.Gid)
}

// TestThePrivateMailMapsAreWrittenRootPostfix0640 (R4b, e): the mailbox, the
// forwarding and the mail-domain maps are published root:postfix 0640 from
// their first byte by every write of the mail mutation (an earlier 0644 file
// too), and every postmap leaves source and index so; any other mail file
// keeps its mode as before.
func TestThePrivateMailMapsAreWrittenRootPostfix0640(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("giving a file to root needs root")
	}
	dir := configureMailMutationTest(t)
	gid := mailMapTestGroup(t)
	mailMutationWrite = writeMailMutationFile
	writeMailTestFile(t, postfixVirtualPath, "old@example.test a@example.test\n", 0o644)
	if err := applyMailFileMutation(context.Background(), []mailFileWrite{
		{path: postfixVBoxPath, content: []byte("box@example.test example.test/box/\n"), mode: 0o644},
		{path: postfixVirtualPath, content: []byte("fwd@example.test far@example.net\n"), mode: 0o644},
		{path: postfixDomainsPath, content: []byte("example.test OK\n"), mode: 0o644},
	}, nil, nil); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{postfixVBoxPath, postfixVirtualPath, postfixDomainsPath} {
		if mode, uid, g := mailMapOwner(t, path); mode != 0o640 || uid != 0 || g != gid {
			t.Fatalf("%s: %v %d:%d, want 0640 0:%d", path, mode, uid, g, gid)
		}
	}
	// Another mail file keeps its mode (the earlier behaviour).
	other := filepath.Join(dir, "celikpanel_transport")
	writeMailTestFile(t, other, "", 0o644)
	if err := writeMailMutationFile(other, []byte("x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if mode, _, _ := mailMapOwner(t, other); mode != 0o644 {
		t.Fatalf("another map's mode changed: %v", mode)
	}

	// postmap's last step: with an index already current, source and index
	// become root:postfix 0640; another map stays 0644.
	withMapTypeProbe(t, func(context.Context) ([]byte, error) { return []byte("hash\ntexthash\n"), nil }, map[string]bool{"hash": true})
	if err := os.Chmod(postfixVBoxPath, 0o644); err != nil {
		t.Fatal(err)
	}
	writeMailTestFile(t, postfixVBoxPath+".db", "index", 0o644)
	writeMailTestFile(t, other+".db", "index", 0o644)
	if err := os.Chmod(other, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{postfixVBoxPath, other} {
		if err := postmapReadableContext(context.Background(), path); err != nil {
			t.Fatal(err)
		}
	}
	for _, path := range []string{postfixVBoxPath, postfixVBoxPath + ".db"} {
		if mode, uid, g := mailMapOwner(t, path); mode != 0o640 || uid != 0 || g != gid {
			t.Fatalf("%s after postmap: %v %d:%d", path, mode, uid, g)
		}
	}
	for _, path := range []string{other, other + ".db"} {
		if mode, _, _ := mailMapOwner(t, path); mode != 0o644 {
			t.Fatalf("%s after postmap: %v, want 0644", path, mode)
		}
	}
}

// TestTheAgentsStartCorrectsTheMailMapsOfAnEarlierRelease (R4b, e): a server
// updated from an earlier release has the three maps and their index at 0644;
// the start makes each root:postfix 0640 without touching its content, and a
// second start changes nothing.
func TestTheAgentsStartCorrectsTheMailMapsOfAnEarlierRelease(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("giving a file to root needs root")
	}
	configureMailMutationTest(t)
	gid := mailMapTestGroup(t)
	files := map[string]string{
		postfixVBoxPath: "box@example.test example.test/box/\n", postfixVBoxPath + ".db": "index",
		postfixVirtualPath: "fwd@example.test far@example.net\n", postfixDomainsPath: "example.test OK\n",
		postfixDomainsPath + ".lmdb": "index",
	}
	for path, content := range files {
		writeMailTestFile(t, path, content, 0o644)
	}
	corrected, err := correctPrivateMailMapModes(gid)
	if err != nil || corrected != len(files) {
		t.Fatalf("corrected %d, %v; want %d", corrected, err, len(files))
	}
	for path, content := range files {
		if mode, uid, g := mailMapOwner(t, path); mode != 0o640 || uid != 0 || g != gid {
			t.Fatalf("%s: %v %d:%d", path, mode, uid, g)
		}
		if raw, _ := os.ReadFile(path); string(raw) != content {
			t.Fatalf("%s: content changed", path)
		}
	}
	if again, err := correctPrivateMailMapModes(gid); err != nil || again != 0 {
		t.Fatalf("second start corrected %d, %v", again, err)
	}
}

// TestAFreshPostmapIndexOfAPrivateMapIsLeft0640 (the security review's M3):
// with no index yet, postmap builds a new one (here a stand-in postmap that
// leaves it 0644, as a postmap run with a wide umask would); the source and
// that new index are left root:postfix 0640, never readable by other
// accounts. Run as an ordinary account the owner is the test's own (the
// TestMain seam) and the mode is checked.
func TestAFreshPostmapIndexOfAPrivateMapIsLeft0640(t *testing.T) {
	configureMailMutationTest(t)
	gid := mailMapTestGroup(t)
	bin := t.TempDir()
	script := "#!/bin/sh\nset -e\nmap=\"${1#*:}\"\nprintf index > \"$map.db\"\nchmod 0644 \"$map.db\"\n"
	if err := os.WriteFile(filepath.Join(bin, "postmap"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	withMapTypeProbe(t, func(context.Context) ([]byte, error) { return []byte("hash\ntexthash\n"), nil }, map[string]bool{"hash": true})
	writeMailTestFile(t, postfixVBoxPath, "box@example.test example.test/box/\n", 0o644)
	if _, err := os.Lstat(postfixVBoxPath + ".db"); !os.IsNotExist(err) {
		t.Fatalf("an index is already there: %v", err)
	}
	if err := postmapReadableContext(context.Background(), postfixVBoxPath); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{postfixVBoxPath, postfixVBoxPath + ".db"} {
		mode, uid, g := mailMapOwner(t, path)
		if mode != 0o640 {
			t.Fatalf("%s after a fresh postmap: %v, want 0640", path, mode)
		}
		if os.Geteuid() == 0 && (uid != 0 || g != gid) {
			t.Fatalf("%s after a fresh postmap: %d:%d, want 0:%d", path, uid, g, gid)
		}
	}
}
