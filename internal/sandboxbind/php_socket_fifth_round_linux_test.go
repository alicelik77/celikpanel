//go:build linux

package sandboxbind

import (
	"os"
	"path/filepath"
	"testing"
)

// R3a fifth fix round (minor 6): opening root's folder, the site's folder or
// the listening folder is a refusal (status 3) only when a link (ELOOP) or
// something that is not a folder (ENOTDIR) is in its place; any other error,
// a missing folder among them, is the ordinary failed start (status 1, not a
// refusal), so the customer is never told that something CelikPanel did not
// put there was found. Before this round every error opening them exited 3.
func TestOnlyALinkOrANonFolderInAFoldersPlaceIsARefusal(t *testing.T) {
	replace := func(t *testing.T, path string, with func(string) error) {
		t.Helper()
		if err := os.RemoveAll(path); err != nil {
			t.Fatal(err)
		}
		if err := with(path); err != nil {
			t.Fatal(err)
		}
	}
	link := func(f socketFixture) func(string) error {
		return func(path string) error {
			elsewhere := filepath.Join(f.root, "elsewhere-"+filepath.Base(path))
			if err := os.MkdirAll(elsewhere, 0o755); err != nil {
				return err
			}
			return os.Symlink(elsewhere, path)
		}
	}
	file := func(path string) error { return os.WriteFile(path, []byte("x"), 0o600) }
	gone := func(string) error { return nil }
	for _, c := range []struct {
		name  string
		setup func(t *testing.T, f socketFixture)
		want  int
	}{
		{"the site's folder is a link", func(t *testing.T, f socketFixture) { replace(t, f.site, link(f)) }, PHPSocketRefusedStatus},
		{"the site's folder is a file", func(t *testing.T, f socketFixture) { replace(t, f.site, file) }, PHPSocketRefusedStatus},
		{"the listening folder is a link", func(t *testing.T, f socketFixture) { replace(t, f.folder, link(f)) }, PHPSocketRefusedStatus},
		{"the listening folder is a file", func(t *testing.T, f socketFixture) { replace(t, f.folder, file) }, PHPSocketRefusedStatus},
		{"root's folder is a link", func(t *testing.T, f socketFixture) {
			real := f.root + "-real"
			if err := os.Rename(f.root, real); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = os.RemoveAll(real); _ = os.Remove(f.root) })
			if err := os.Symlink(real, f.root); err != nil {
				t.Fatal(err)
			}
		}, PHPSocketRefusedStatus},
		{"the site's folder is missing", func(t *testing.T, f socketFixture) { replace(t, f.site, gone) }, 1},
		{"the listening folder is missing", func(t *testing.T, f socketFixture) { replace(t, f.folder, gone) }, 1},
		{"root's folder is missing", func(t *testing.T, f socketFixture) { replace(t, f.root, gone) }, 1},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := newSocketFixture(t)
			c.setup(t, f)
			err := f.lock(f.me, os.Getpid()).Lock(12)
			if err == nil {
				t.Fatal("the step did not fail")
			}
			if got := phpSocketLockStatus(err); got != c.want {
				t.Fatalf("status %d, want %d (%v)", got, c.want, err)
			}
			if _, refused := AsPHPSocketRefusal(err); refused != (c.want == PHPSocketRefusedStatus) {
				t.Fatalf("refusal %v for %v", refused, err)
			}
		})
	}
}
