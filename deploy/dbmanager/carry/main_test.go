package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/dbmanagerrelease"
)

// fetchedFolder makes a folder holding one file whose text says whether it
// "verifies" for the stand-in check below.
func fetchedFolder(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(path, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(path, "files"), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func folderText(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(path, "files"))
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// standInCheck stands for the full verification of a folder: it passes when
// the folder's one file reads "good".
func standInCheck(dir string) error {
	raw, err := os.ReadFile(filepath.Join(dir, "files"))
	if err != nil {
		return err
	}
	if string(raw) != "good" && !strings.HasPrefix(string(raw), "good ") {
		return errors.New("does not verify")
	}
	return nil
}

// TestTwoFetchesAtOnce (review A, M3): the second of two fetches at the same
// time finds the cache folder the first one kept. It verifies that folder in
// full and uses it; a folder there that does not verify stops the fetch with
// a sentence and is left as it is; a folder already there is never replaced.
func TestTwoFetchesAtOnce(t *testing.T) {
	t.Run("the cache folder is free: the download is kept", func(t *testing.T) {
		root := t.TempDir()
		work, dir := filepath.Join(root, ".fetch-1"), filepath.Join(root, "sum")
		fetchedFolder(t, work, "good mine")
		other, err := keepFetched(work, dir, standInCheck)
		if err != nil || other {
			t.Fatalf("other=%v err=%v", other, err)
		}
		if folderText(t, dir) != "good mine" {
			t.Fatal("the download was not kept")
		}
		if _, err := os.Lstat(work); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("the download folder is still there: %v", err)
		}
	})
	t.Run("another fetch kept a verified copy first: it is used, not replaced", func(t *testing.T) {
		root := t.TempDir()
		work, dir := filepath.Join(root, ".fetch-2"), filepath.Join(root, "sum")
		fetchedFolder(t, dir, "good theirs")
		fetchedFolder(t, work, "good mine")
		other, err := keepFetched(work, dir, standInCheck)
		if err != nil || !other {
			t.Fatalf("other=%v err=%v; want the other fetch's copy used", other, err)
		}
		if folderText(t, dir) != "good theirs" {
			t.Fatal("the other fetch's verified copy was replaced")
		}
	})
	t.Run("a folder there that does not verify stops the fetch and stays", func(t *testing.T) {
		root := t.TempDir()
		work, dir := filepath.Join(root, ".fetch-3"), filepath.Join(root, "sum")
		fetchedFolder(t, dir, "half written")
		fetchedFolder(t, work, "good mine")
		other, err := keepFetched(work, dir, standInCheck)
		if err == nil || other {
			t.Fatalf("other=%v err=%v; want a refusal", other, err)
		}
		for _, want := range []string{dir, "does not verify", "remove that folder and run make dbmanager-fetch again"} {
			if !strings.Contains(err.Error(), want) {
				t.Fatalf("the sentence %q does not name %q", err, want)
			}
		}
		if folderText(t, dir) != "half written" {
			t.Fatal("the folder that does not verify was changed")
		}
	})
}

// A plain address that gives no file says what to do next; the build without
// files names both ways.
func TestAFailedDownloadSaysWhatToDo(t *testing.T) {
	text := notDownloaded("https://example.test/x", errors.New("the server answered 404 Not Found")).Error()
	for _, want := range []string{"https://example.test/x", "404 Not Found", "make dbmanager-fetch-gh", "gh auth login", "DBM_FILES"} {
		if !strings.Contains(text, want) {
			t.Errorf("%q does not name %q", text, want)
		}
	}
	if text := noFiles(dbmanagerrelease.Pin{}, "cache").Error(); !strings.Contains(text, "make dbmanager-fetch-gh") || !strings.Contains(text, "DBM_FILES") {
		t.Errorf("%q does not name both ways", text)
	}
}
