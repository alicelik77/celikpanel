//go:build celikpanel_dbmanager_carried

package main

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

// A carrying build serves exactly the files deploy/dbmanager/carry placed
// from the verified release: the same names and the same bytes.
func TestDBManagerCarriedScreensAreThePlacedRelease(t *testing.T) {
	if dbManagerScreens == nil {
		t.Fatal("a carrying build has no screens")
	}
	placed := map[string][]byte{}
	root := "dbmanagerscreens"
	if err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		raw, err := os.ReadFile(path)
		rel, _ := filepath.Rel(root, path)
		placed[filepath.ToSlash(rel)] = raw
		return err
	}); err != nil {
		t.Fatal(err)
	}
	embedded := 0
	if err := fs.WalkDir(dbManagerScreens, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		raw, err := fs.ReadFile(dbManagerScreens, path)
		if err != nil || !bytes.Equal(raw, placed[path]) {
			t.Errorf("%s differs from the placed release", path)
		}
		embedded++
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if embedded != len(placed) || placed["index.html"] == nil {
		t.Fatalf("embedded %d files, placed %d (index.html present: %t)", embedded, len(placed), placed["index.html"] != nil)
	}
}
