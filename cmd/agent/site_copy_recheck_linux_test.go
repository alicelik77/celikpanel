//go:build linux

package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// 13 Dec 2026 (review M1): a site copy onto a site that holds only
// CelikPanel's welcome page (or nothing) removed the previous folder after
// the publish without checking it again, so a file the site's programs or
// FTP wrote between the last check and the publish was deleted. Now the
// folder moved aside is inspected again before it is removed: the very same
// folder with the very same page (or none), or the publish is undone and
// nothing of the target is removed. The real staged restore is used.
// Kopya yayımlandıktan sonra kenara alınan klasör yeniden incelenir;
// değiştiyse yayım geri alınır ve hedeften hiçbir şey silinmez.

func siteCopyStageFor(t *testing.T, target string) *stagedFilesRestore {
	t.Helper()
	source := filepath.Join(t.TempDir(), "source")
	if err := os.MkdirAll(source, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, "copied.html"), []byte("the copy"), 0o644); err != nil {
		t.Fatal(err)
	}
	archive := filepath.Join(t.TempDir(), "files.tar.gz")
	if err := safeCreateFilesArchive(source, archive); err != nil {
		t.Fatal(err)
	}
	staged, err := prepareFilesRestore(archive, target)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(staged.Cleanup)
	return staged
}

func judgeSiteCopyTarget(t *testing.T, target string) *wordpressDocumentRootSnapshot {
	t.Helper()
	snapshot, err := inspectInstallableDocumentRoot(target, staticWelcomeDomain)
	if err != nil {
		t.Fatalf("the target was not judged installable: %v", err)
	}
	return &snapshot
}

func siteCopyLeftovers(t *testing.T, target string) []string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Dir(target))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, entry := range entries {
		if entry.Name() != filepath.Base(target) {
			names = append(names, entry.Name())
		}
	}
	return names
}

func TestSiteCopyPublishesWhenTheJudgedFolderIsUnchanged(t *testing.T) {
	for _, withPage := range []bool{true, false} {
		target := staticWelcomeRoot(t)
		if withPage {
			_, page := celikPanelSitePlaceholder(staticWelcomeDomain, "static")
			writeStaticWelcome(t, target, page)
		}
		staged := siteCopyStageFor(t, target)
		changed, commitErr, err := publishSiteCopy(staged, judgeSiteCopyTarget(t, target), staticWelcomeDomain)
		if changed || commitErr != nil || err != nil {
			t.Fatalf("page %v: changed=%v commit=%v err=%v", withPage, changed, commitErr, err)
		}
		if data, err := os.ReadFile(filepath.Join(target, "copied.html")); err != nil || string(data) != "the copy" {
			t.Fatalf("page %v: the copy is not published: %q %v", withPage, data, err)
		}
		if left := siteCopyLeftovers(t, target); len(left) != 0 {
			t.Fatalf("page %v: the previous folder was not removed: %v", withPage, left)
		}
	}
}

func TestSiteCopyKeepsAFolderThatChangedAfterItWasJudged(t *testing.T) {
	_, page := celikPanelSitePlaceholder(staticWelcomeDomain, "static")
	cases := []struct {
		name     string
		withPage bool
		change   func(t *testing.T, target string)
	}{
		{"a file written beside the welcome page", true, func(t *testing.T, target string) {
			if err := os.WriteFile(filepath.Join(target, "upload.txt"), []byte("mine"), 0o644); err != nil {
				t.Fatal(err)
			}
		}},
		{"a file written into the empty folder", false, func(t *testing.T, target string) {
			if err := os.WriteFile(filepath.Join(target, "upload.txt"), []byte("mine"), 0o644); err != nil {
				t.Fatal(err)
			}
		}},
		// The same bytes, but another file for certain: the replacement is
		// written while the judged page still exists (two files that exist at
		// the same time never share an inode) and then renamed over it. A
		// remove followed by a new write may get the removed file's inode back,
		// which is the very same file by identity on some file systems.
		{"the welcome page replaced by the same bytes", true, func(t *testing.T, target string) {
			path := filepath.Join(target, "index.html")
			judged, err := os.Lstat(path)
			if err != nil {
				t.Fatal(err)
			}
			replacement := filepath.Join(target, ".replacement")
			if err := os.WriteFile(replacement, page, 0o640); err != nil {
				t.Fatal(err)
			}
			if err := os.Rename(replacement, path); err != nil {
				t.Fatal(err)
			}
			if now, err := os.Lstat(path); err != nil || os.SameFile(judged, now) {
				t.Fatalf("the replacement is not another file: %v", err)
			}
		}},
	}
	for _, tc := range cases {
		target := staticWelcomeRoot(t)
		if tc.withPage {
			writeStaticWelcome(t, target, page)
		}
		staged := siteCopyStageFor(t, target)
		judged := judgeSiteCopyTarget(t, target)
		tc.change(t, target)
		changed, commitErr, err := publishSiteCopy(staged, judged, staticWelcomeDomain)
		if !changed || commitErr != nil || err != nil {
			t.Fatalf("%s: changed=%v commit=%v err=%v", tc.name, changed, commitErr, err)
		}
		if _, err := os.Stat(filepath.Join(target, "copied.html")); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("%s: the copy stayed published: %v", tc.name, err)
		}
		if tc.name != "the welcome page replaced by the same bytes" {
			if data, err := os.ReadFile(filepath.Join(target, "upload.txt")); err != nil || string(data) != "mine" {
				t.Fatalf("%s: the site's own file was lost: %q %v", tc.name, data, err)
			}
		}
		if tc.withPage {
			if data, err := os.ReadFile(filepath.Join(target, "index.html")); err != nil || string(data) != string(page) {
				t.Fatalf("%s: the welcome page was lost: %v", tc.name, err)
			}
		}
		if left := siteCopyLeftovers(t, target); len(left) != 0 {
			t.Fatalf("%s: folders left beside the target: %v", tc.name, left)
		}
	}
}

// Overwrite (the Panel made the target's backup first) judges nothing: the
// previous folder is removed as before.
func TestSiteCopyOverwriteDoesNotJudgeTheFolder(t *testing.T) {
	target := staticWelcomeRoot(t)
	if err := os.WriteFile(filepath.Join(target, "own.html"), []byte("own"), 0o644); err != nil {
		t.Fatal(err)
	}
	staged := siteCopyStageFor(t, target)
	changed, commitErr, err := publishSiteCopy(staged, nil, staticWelcomeDomain)
	if changed || commitErr != nil || err != nil {
		t.Fatalf("changed=%v commit=%v err=%v", changed, commitErr, err)
	}
	if _, err := os.Stat(filepath.Join(target, "copied.html")); err != nil {
		t.Fatalf("the copy is not published: %v", err)
	}
}
