//go:build linux

package sandboxbind

import (
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/services"
)

// R3a fix round (A-B1, A-S1): the root step of a site's own PHP service,
// run here as an ordinary account on temporary folders: "root" is this
// test's own account, the unit's account this account or another number.

type socketFixture struct {
	root, folder string
	me           uint32
}

func newSocketFixture(t *testing.T) socketFixture {
	t.Helper()
	// A short root: a socket's path has at most 107 bytes.
	root, err := os.MkdirTemp("", "cps")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(root) })
	if err := os.Chmod(root, 0o755); err != nil {
		t.Fatal(err)
	}
	folder := filepath.Join(root, "12")
	if err := os.Mkdir(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	return socketFixture{root: root, folder: folder, me: uint32(os.Getuid())}
}

func (f socketFixture) listen(t *testing.T, name string) {
	t.Helper()
	l, err := net.Listen("unix", filepath.Join(f.folder, name))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = l.Close() })
}

func (f socketFixture) lock(accountUID uint32, mainPID int) PHPSocketLock {
	return PHPSocketLock{
		Root: f.root, RootUID: f.me, RootGID: uint32(os.Getgid()),
		Service: func(unit string) (string, int, error) {
			if unit != services.PerSitePHPUnit(12) {
				return "", 0, os.ErrNotExist
			}
			return "shop_example_com", mainPID, nil
		},
		LookupUser: func(name string) (Account, error) { return Account{UID: accountUID}, nil },
	}
}

func TestThePHPSocketStepLocksTheFolderOfTheMastersOwnSocket(t *testing.T) {
	f := newSocketFixture(t)
	f.listen(t, PHPSocketName)
	if err := f.lock(f.me, os.Getpid()).Lock(12); err != nil {
		t.Fatalf("the master's own socket was refused: %v", err)
	}
	info, err := os.Lstat(f.folder)
	if err != nil || info.Mode().Perm() != 0o711 {
		t.Fatalf("the folder was not locked to 0711: %v %v", info.Mode(), err)
	}
	// Every root reader's check then accepts it (root = this account here).
	if err := checkPHPSocket(f.root, 12, f.me, f.me); err != nil {
		t.Fatalf("the readers' check refused the locked folder: %v", err)
	}
	// Run again by hand on the locked folder: the same answer.
	if err := f.lock(f.me, os.Getpid()).Lock(12); err != nil {
		t.Fatalf("a second run refused the locked folder: %v", err)
	}
}

func TestThePHPSocketStepRefusesEverythingElse(t *testing.T) {
	cases := map[string]struct {
		setup   func(t *testing.T, f socketFixture)
		account func(f socketFixture) uint32
		mainPID int
		want    string
	}{
		"a link to another pool's socket": {
			setup: func(t *testing.T, f socketFixture) {
				other := filepath.Join(f.root, "pool.sock")
				l, err := net.Listen("unix", other)
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { _ = l.Close() })
				if err := os.Symlink(other, filepath.Join(f.folder, PHPSocketName)); err != nil {
					t.Fatal(err)
				}
			},
			want: "is not a socket",
		},
		"a socket of another account": {
			setup: func(t *testing.T, f socketFixture) {
				f.listen(t, PHPSocketName)
				// The folder is already root's: only the socket's owner differs.
				if err := os.Chmod(f.folder, 0o711); err != nil {
					t.Fatal(err)
				}
			},
			account: func(f socketFixture) uint32 { return f.me + 1 },
			want:    "does not belong to the service's account",
		},
		"a regular file": {
			setup: func(t *testing.T, f socketFixture) {
				if err := os.WriteFile(filepath.Join(f.folder, PHPSocketName), nil, 0o600); err != nil {
					t.Fatal(err)
				}
			},
			want: "is not a socket",
		},
		// A-S1: what the site's code wrote into the folder before the step
		// (a second socket of its own, a file filling /run) is refused.
		"a second entry": {
			setup: func(t *testing.T, f socketFixture) {
				f.listen(t, PHPSocketName)
				if err := os.WriteFile(filepath.Join(f.folder, "fill"), []byte("x"), 0o600); err != nil {
					t.Fatal(err)
				}
			},
			want: "holds 2 entries",
		},
		"a folder that is itself a link": {
			setup: func(t *testing.T, f socketFixture) {
				elsewhere := filepath.Join(f.root, "elsewhere")
				if err := os.Rename(f.folder, elsewhere); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(elsewhere, f.folder); err != nil {
					t.Fatal(err)
				}
				l, err := net.Listen("unix", filepath.Join(elsewhere, PHPSocketName))
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { _ = l.Close() })
			},
			want: "is not a folder",
		},
		"a socket a worker listens on, not the main process": {
			setup:   func(t *testing.T, f socketFixture) { f.listen(t, PHPSocketName) },
			mainPID: 99999999,
			want:    "is not the socket of the service's main process",
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			f := newSocketFixture(t)
			c.setup(t, f)
			account := f.me
			if c.account != nil {
				account = c.account(f)
			}
			pid := os.Getpid()
			if c.mainPID != 0 {
				pid = c.mainPID
			}
			err := f.lock(account, pid).Lock(12)
			r, ok := AsPHPSocketRefusal(err)
			if !ok || !strings.Contains(r.Reason, c.want) {
				t.Fatalf("got %v, want a refusal %q", err, c.want)
			}
			// Nothing in the folder was removed by the step.
			if _, err := os.Lstat(filepath.Join(f.folder, PHPSocketName)); err != nil {
				t.Errorf("the step removed what it refused: %v", err)
			}
		})
	}
}

func TestTheReadersCheckRefusesALinkOrAFolderThatIsNotRoots(t *testing.T) {
	f := newSocketFixture(t)
	f.listen(t, PHPSocketName)
	// Not locked yet (the account's 0700): refused before any connection.
	if _, ok := AsPHPSocketRefusal(checkPHPSocket(f.root, 12, f.me, f.me)); !ok {
		t.Fatal("an unlocked folder was accepted")
	}
	if err := os.Chmod(f.folder, 0o711); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(filepath.Join(f.folder, PHPSocketName), filepath.Join(f.root, "real.sock")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(f.root, "real.sock"), filepath.Join(f.folder, PHPSocketName)); err != nil {
		t.Fatal(err)
	}
	if _, ok := AsPHPSocketRefusal(checkPHPSocket(f.root, 12, f.me, f.me)); !ok {
		t.Fatal("a link in place of the socket was accepted")
	}
	if _, ok := AsPHPSocketRefusal(CheckPHPSocket(f.root, 12, f.me)); !ok {
		t.Fatal("a folder that is not root's was accepted")
	}
}
