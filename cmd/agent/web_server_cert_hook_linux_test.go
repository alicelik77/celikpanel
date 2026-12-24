//go:build linux

package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// A1b fix round 1 (review A, S3): the rewrite of an "outdated" hook compares
// the file again right before its rename; an owner's edit made after the
// read is kept (D-022).
func TestAnOutdatedHookRewriteKeepsAnOwnersEditMadeAfterTheRead(t *testing.T) {
	saved, savedPublish, savedInstalled := nativeSiteHookPath, nativeSiteHookPublish, installedWebServer
	t.Cleanup(func() {
		nativeSiteHookPath, nativeSiteHookPublish, installedWebServer = saved, savedPublish, savedInstalled
	})
	nativeSiteHookPath = filepath.Join(t.TempDir(), "renewal-hooks", "deploy", "celikpanel-site-certificates")
	if err := os.MkdirAll(filepath.Dir(nativeSiteHookPath), 0o755); err != nil {
		t.Fatal(err)
	}
	write := func(text string) {
		t.Helper()
		if err := os.WriteFile(nativeSiteHookPath, []byte(text), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	read := func() string {
		t.Helper()
		data, err := os.ReadFile(nativeSiteHookPath)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	installedWebServer = func() string { return webServerApache }
	// publishNativeSiteDeployHook without its check of the directory chain
	// (a test folder under /tmp is not root-only); the rewrite is the same.
	dir, base := filepath.Dir(nativeSiteHookPath), filepath.Base(nativeSiteHookPath)
	publish := func(content, old string) error {
		if old == "" {
			return publishPanelCertDeployHookMode(dir, base, []byte(content), os.Getuid(), os.Getgid(), true)
		}
		return publishPanelCertDeployHookChecked(dir, base, []byte(content), os.Getuid(), os.Getgid(), false, nativeSiteHookStillReads(old))
	}
	nativeSiteHookPublish = publish

	// CelikPanel's nginx text on an Apache server: rewritten.
	write(nativeSiteDeployHook)
	if state, err := ensureNativeSiteDeployHook(); err != nil || state != "installed" || read() != nativeSiteDeployHookApache {
		t.Fatalf("the outdated hook is rewritten: %s %v", state, err)
	}

	// The owner edits the file between the Agent's read and its rename.
	write(nativeSiteDeployHook)
	owner := nativeSiteDeployHook + "# the owner's line\n"
	nativeSiteHookPublish = func(content, old string) error {
		write(owner)
		return publish(content, old)
	}
	state, err := ensureNativeSiteDeployHook()
	if err != nil || state != "changed" || read() != owner {
		t.Fatalf("an owner's edit after the read is kept: %s %v\n%s", state, err, read())
	}
	if err := publish(nativeSiteDeployHookApache, nativeSiteDeployHook); !errors.Is(err, errNativeSiteHookChangedMeanwhile) || read() != owner {
		t.Fatalf("a rewrite over a file that is not the text read: %v", err)
	}
	entries, err := os.ReadDir(filepath.Dir(nativeSiteHookPath))
	if err != nil || len(entries) != 1 {
		t.Fatalf("nothing is left beside the hook: %v %v", entries, err)
	}
}
