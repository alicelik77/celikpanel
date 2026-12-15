//go:build linux

package main

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/alicelik/celikpanel/internal/fileaccess"
	"github.com/alicelik/celikpanel/internal/sandboxbind"
)

// F3 with a real bind (root): the helper the login's unit runs at its start
// binds a site's folder onto the login's jail; a restore's exchange moves that
// folder aside, puts another in its place and removes the old one. The bind
// is read as stale while it holds the moved and then the removed folder, and
// the unit's next start (the refresh) makes the login's root follow.
func TestALoginsRootFollowsAFolderAStepPutInItsPlace(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("needs root: a real bind")
	}
	const siteUID = 4242
	base := t.TempDir()
	root := filepath.Join(base, "www")
	home := filepath.Join(root, "sites", "example.com")
	folder := filepath.Join(home, "public_html")
	makeDir := func(dir string, uid int) {
		t.Helper()
		if err := os.Mkdir(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Lchown(dir, uid, uid); err != nil {
			t.Fatal(err)
		}
	}
	makeDir(root, 0)
	makeDir(filepath.Join(root, "sites"), 0)
	makeDir(home, siteUID)
	makeDir(folder, siteUID)
	if err := os.WriteFile(filepath.Join(folder, "page"), []byte("before"), 0o644); err != nil {
		t.Fatal(err)
	}
	site := sandboxbind.FTPAccount{Name: "example_com", UID: siteUID, GID: siteUID, Home: home, Shell: fileaccess.NoLoginShell}
	login := sandboxbind.FTPAccount{Name: "anna-web", UID: siteUID, GID: siteUID, Home: fileaccess.LoginHome("anna-web"), Shell: fileaccess.NoLoginShell}
	helper := sandboxbind.FTPHelper{
		JailRoot: filepath.Join(base, "run-ftp"), RootUID: 0, Mounter: sandboxbind.KernelMounter{},
		Plan: func(string, uint32) (sandboxbind.Plan, error) {
			return sandboxbind.Plan{Start: root, StartUID: 0, Home: home, AppDir: folder, Steps: []sandboxbind.Step{
				{Name: "sites", UID: 0, Private: true},
				{Name: "example.com", UID: siteUID},
				{Name: "public_html", UID: siteUID, SameMount: true},
			}}, nil
		},
		LookupAccount: func(name string) (sandboxbind.FTPAccount, error) {
			switch name {
			case site.Name:
				return site, nil
			case login.Name:
				return login, nil
			}
			return sandboxbind.FTPAccount{}, errors.New("no such account")
		},
		GroupPrivate: func(uint32, uint32) error { return nil },
		Log:          io.Discard,
	}
	request := sandboxbind.FTPRequest{Login: login.Name, Site: site.Name, Folder: "/var/www/celikpanel/sites/example.com/public_html"}
	if err := helper.Bind(request); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = helper.Unbind(login.Name) })
	files := filepath.Join(base, "run-ftp", login.Name, "files")
	seen := func() string {
		content, _ := os.ReadFile(filepath.Join(files, "page"))
		return string(content)
	}
	if seen() != "before" || bindIsStaleAt(files, folder) {
		t.Fatalf("the first bind: %q, stale %v", seen(), bindIsStaleAt(files, folder))
	}

	old := filepath.Join(home, ".restore-old-1")
	if err := os.Rename(folder, old); err != nil {
		t.Fatal(err)
	}
	makeDir(folder, siteUID)
	if err := os.WriteFile(filepath.Join(folder, "page"), []byte("after"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !bindIsStaleAt(files, folder) {
		t.Fatalf("a bind of the folder moved aside was read as current (it shows %q)", seen())
	}
	if err := os.RemoveAll(old); err != nil {
		t.Fatal(err)
	}
	if !bindIsStaleAt(files, folder) {
		t.Fatalf("a bind of the removed folder was read as current (it shows %q)", seen())
	}

	// The refresh: the unit's start binds the login again.
	if err := helper.Bind(request); err != nil {
		t.Fatal(err)
	}
	if seen() != "after" || bindIsStaleAt(files, folder) {
		t.Fatalf("after the refresh the login shows %q, stale %v", seen(), bindIsStaleAt(files, folder))
	}
}
