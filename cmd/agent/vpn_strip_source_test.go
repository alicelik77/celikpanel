package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func newVPNStripSourceTestConfigDir(t *testing.T) string {
	t.Helper()
	directory := t.TempDir()
	previous := wgConfDir
	wgConfDir = directory
	t.Cleanup(func() { wgConfDir = previous })
	return directory
}

// wg-quick derives the interface name from the config basename, so it must
// only ever be handed "wg0.conf". Handing it the staging name
// ".wg0.conf.tmp-1234567890.conf" made every apply fail with "the config file
// must be a valid interface name, followed by .conf".
func TestApplyWireGuardConfigStripsCanonicalInterfaceBasename(t *testing.T) {
	configDirectory := newVPNStripSourceTestConfigDir(t)
	content := []byte("[Interface]\nAddress = 10.8.0.1/24\nListenPort = 51820\n")
	staged, err := stageAtomicFile(wgConfPath(), content, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(staged)
	if filepath.Base(staged) == wgIface+".conf" {
		t.Fatalf("staged basename %q is already canonical; the regression cannot be observed", staged)
	}

	capturedPath := ""
	var capturedContent []byte
	previousStrip := runWireGuardStrip
	runWireGuardStrip = func(_ context.Context, source string) ([]byte, error) {
		capturedPath = source
		capturedContent, _ = os.ReadFile(source)
		// Stop before "wg syncconf": this test only inspects the strip argv.
		return nil, errors.New("strip stopped by the test runner")
	}
	t.Cleanup(func() { runWireGuardStrip = previousStrip })

	syncStarted, err := applyWireGuardConfig(context.Background(), staged)
	if err == nil || !strings.Contains(err.Error(), "wg-quick strip failed") {
		t.Fatalf("applyWireGuardConfig error=%v, want the strip failure", err)
	}
	if syncStarted {
		t.Fatal("a failure of wg-quick strip was reported as a touched interface")
	}
	if capturedPath == "" {
		t.Fatal("wg-quick strip was never invoked")
	}
	if got := filepath.Base(capturedPath); got != wgIface+".conf" {
		t.Fatalf("wg-quick strip received %q (basename %q), want basename %q",
			capturedPath, got, wgIface+".conf")
	}
	if !bytes.Equal(capturedContent, content) {
		t.Fatalf("wg-quick strip read %q, want the staged bytes %q", capturedContent, content)
	}
	stripDirectory := filepath.Dir(capturedPath)
	if filepath.Dir(stripDirectory) != configDirectory {
		t.Fatalf("strip source %q is not in a folder below %q, where the tools may read it", capturedPath, configDirectory)
	}
	if _, err := os.Stat(stripDirectory); !os.IsNotExist(err) {
		t.Fatalf("private strip directory %q survived the apply: %v", stripDirectory, err)
	}
	if _, err := os.Stat(staged); err != nil {
		t.Fatalf("the durable stage did not survive the apply: %v", err)
	}
}

// The private key is in both files while wg-quick and wg read them: the folder
// is 0700 and the files are 0600, whatever a crash or somebody else left there.
func TestWireGuardApplyDirectoryIsPrivateAndTakesLeftoversAway(t *testing.T) {
	newVPNStripSourceTestConfigDir(t)
	if runtime.GOOS != "windows" {
		previousOwner := repoFileOwnerUID
		repoFileOwnerUID = func(os.FileInfo) (uint32, bool) { return 0, true }
		t.Cleanup(func() { repoFileOwnerUID = previousOwner })
	}
	// What a crash leaves: the folder with both files.
	if err := os.Mkdir(wgApplyDir(), 0o700); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{wgApplySourcePath(), wgApplyStrippedPath()} {
		if err := os.WriteFile(path, []byte("left by a crash"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := makeWireGuardApplyDirectory(); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(wgApplyDir())
	if err != nil || len(entries) != 0 {
		t.Fatalf("a new run began with %v (%v)", entries, err)
	}
	if err := writeWireGuardApplyFile(wgApplySourcePath(), []byte("one")); err != nil {
		t.Fatal(err)
	}
	if err := writeWireGuardApplyFile(wgApplySourcePath(), []byte("two")); err == nil {
		t.Fatal("a file that is already there was opened again")
	}
	if runtime.GOOS != "windows" {
		for path, want := range map[string]os.FileMode{wgApplyDir(): 0o700, wgApplySourcePath(): 0o600} {
			info, err := os.Stat(path)
			if err != nil {
				t.Fatal(err)
			}
			if info.Mode().Perm() != want {
				t.Fatalf("%s mode=%o, want %o", path, info.Mode().Perm(), want)
			}
		}
	}

	// Somebody else's file is kept, and the folder with it; ours goes.
	foreign := filepath.Join(wgApplyDir(), "mine.txt")
	if err := os.WriteFile(foreign, []byte("mine"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := removeWireGuardApplyDirectory(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(foreign); err != nil {
		t.Fatalf("a file CelikPanel did not write was removed: %v", err)
	}
	if _, err := os.Stat(wgApplySourcePath()); !os.IsNotExist(err) {
		t.Fatalf("CelikPanel's own file stayed: %v", err)
	}
	if runtime.GOOS != "windows" {
		if err := makeWireGuardApplyDirectory(); err != nil {
			t.Fatalf("a folder with somebody else's file stopped the VPN: %v", err)
		}
	}
	if err := os.Remove(foreign); err != nil {
		t.Fatal(err)
	}
	if err := removeWireGuardApplyDirectory(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(wgApplyDir()); !os.IsNotExist(err) {
		t.Fatalf("the folder stayed: %v", err)
	}

	// A link in the folder's place is never followed.
	elsewhere := t.TempDir()
	kept := filepath.Join(elsewhere, wgIface+".conf")
	if err := os.WriteFile(kept, []byte("elsewhere"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(elsewhere, wgApplyDir()); err != nil {
		t.Logf("no symbolic links here: %v", err)
		return
	}
	if err := makeWireGuardApplyDirectory(); err == nil {
		t.Fatal("a symbolic link was used as the private folder")
	}
	if _, err := os.Stat(kept); err != nil {
		t.Fatalf("a file behind the link was removed: %v", err)
	}
}

// The staging name is load-bearing for crash recovery: findVPNPeerSyncRecoveryStage
// only recognises ".wg0.conf.tmp-*.conf" in the config directory. The strip fix
// must not have changed it, nor what the commit publishes.
func TestStageAtomicFileKeepsDurableWireGuardOutput(t *testing.T) {
	configDirectory := newVPNStripSourceTestConfigDir(t)
	previousSync := syncAtomicParentDirectory
	syncedPath := ""
	syncAtomicParentDirectory = func(path string) error {
		syncedPath = path
		return nil
	}
	t.Cleanup(func() { syncAtomicParentDirectory = previousSync })

	content := []byte("[Interface]\nListenPort = 51820\n")
	staged, err := stageAtomicFile(wgConfPath(), content, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	if directory := filepath.Dir(staged); directory != configDirectory {
		t.Fatalf("stage directory=%q, want the config directory %q", directory, configDirectory)
	}
	name := filepath.Base(staged)
	prefix := "." + wgIface + ".conf.tmp-"
	if !strings.HasPrefix(name, prefix) || !strings.HasSuffix(name, ".conf") {
		t.Fatalf("stage name=%q, want %q...%q so recovery still finds it", name, prefix, ".conf")
	}
	stagedContent, err := os.ReadFile(staged)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(stagedContent, content) {
		t.Fatalf("stage content=%q, want %q", stagedContent, content)
	}
	if runtime.GOOS != "windows" {
		info, err := os.Stat(staged)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0o600 {
			t.Fatalf("stage mode=%o, want 600", info.Mode().Perm())
		}
	}

	if err := commitAtomicFile(staged, wgConfPath()); err != nil {
		t.Fatal(err)
	}
	if syncedPath != configDirectory {
		t.Fatalf("committed fsync path=%q, want %q", syncedPath, configDirectory)
	}
	published, err := os.ReadFile(wgConfPath())
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(published, content) {
		t.Fatalf("published content=%q, want %q", published, content)
	}
	if _, err := os.Stat(staged); !os.IsNotExist(err) {
		t.Fatalf("the stage survived the commit rename: %v", err)
	}
}
