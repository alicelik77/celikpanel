//go:build linux

package sandboxbind

import (
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/sitesandbox"
)

// R3a fix round (A-B1, A-S1) and second fix round (N-B1): the root step of a
// site's own PHP service, run here as an ordinary account on temporary
// folders: "root" is this test's own account, the unit's account this
// account or another number. The layout is the one the unit's root prepare
// step makes (alpha.157 seventh fix round; before it, systemd's
// RuntimeDirectory=): <root>/12 is root's (0755), <root>/12/fpm the account's;
// the master listens in fpm, the web server uses <root>/12/php.sock.

type socketFixture struct {
	root, site, folder string
	me                 uint32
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
	site := filepath.Join(root, "12")
	if err := os.Mkdir(site, 0o755); err != nil {
		t.Fatal(err)
	}
	folder := filepath.Join(site, sitesandbox.PHPListenFolder)
	if err := os.Mkdir(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	return socketFixture{root: root, site: site, folder: folder, me: uint32(os.Getuid())}
}

// listen binds a socket in the account's folder (the master's).
func (f socketFixture) listen(t *testing.T, name string) net.Listener {
	t.Helper()
	return listenAt(t, filepath.Join(f.folder, name))
}

func listenAt(t *testing.T, path string) net.Listener {
	t.Helper()
	l, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	// The test removes and links names itself; Close must not unlink them.
	l.(*net.UnixListener).SetUnlinkOnClose(false)
	t.Cleanup(func() { _ = l.Close() })
	return l
}

// published is the web server's path.
func (f socketFixture) published() string { return filepath.Join(f.site, PHPSocketName) }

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

// reaches says which listener a connection by path lands on (nil: none).
func reaches(t *testing.T, path string, listeners ...net.Listener) net.Listener {
	t.Helper()
	conn, err := net.DialTimeout("unix", path, time.Second)
	if err != nil {
		return nil
	}
	defer conn.Close()
	for _, l := range listeners {
		_ = l.(*net.UnixListener).SetDeadline(time.Now().Add(200 * time.Millisecond))
		if accepted, err := l.Accept(); err == nil {
			accepted.Close()
			return l
		}
	}
	t.Fatalf("%s accepted a connection on none of the test's listeners", path)
	return nil
}

func sameFile(t *testing.T, a, b string) bool {
	t.Helper()
	ia, errA := os.Lstat(a)
	ib, errB := os.Lstat(b)
	return errA == nil && errB == nil && os.SameFile(ia, ib)
}

func TestThePHPSocketStepLocksTheFolderAndPublishesTheMastersOwnSocket(t *testing.T) {
	f := newSocketFixture(t)
	master := f.listen(t, PHPSocketName)
	if err := f.lock(f.me, os.Getpid()).Lock(12); err != nil {
		t.Fatalf("the master's own socket was refused: %v", err)
	}
	info, err := os.Lstat(f.folder)
	if err != nil || info.Mode().Perm() != 0o711 {
		t.Fatalf("the account's folder was not locked to 0711: %v %v", info.Mode(), err)
	}
	// Published: the same socket (device and inode) in root's folder.
	if !sameFile(t, f.published(), filepath.Join(f.folder, PHPSocketName)) {
		t.Fatal("the published name is not the checked socket")
	}
	if reaches(t, f.published(), master) != master {
		t.Fatal("the published path does not reach the master's socket")
	}
	// Every root reader's check accepts the published path.
	if err := checkPHPSocket(f.root, 12, f.me, f.me); err != nil {
		t.Fatalf("the readers' check refused the published socket: %v", err)
	}
	// Run again by hand: the same answer, the same socket published.
	if err := f.lock(f.me, os.Getpid()).Lock(12); err != nil {
		t.Fatalf("a second run refused: %v", err)
	}
	if !sameFile(t, f.published(), filepath.Join(f.folder, PHPSocketName)) {
		t.Fatal("a second run published another socket")
	}
}

// The reviewer's sequence (N-B1): between the master's bind and the step, a
// worker renames the master's socket away in the account's folder and puts a
// link to another pool's socket in its place. The web server's path never
// reaches that pool: before the step nothing is published; a step that finds
// the link refuses and publishes nothing; a worker that puts the real socket
// back before the step gets exactly the master's socket published. On the
// first fix round's layout (the web server's path WAS the entry of the
// account's folder) this test fails at its first connection.
func TestALinkPutInTheAccountsFolderBeforeTheStepIsNeverReachedThroughThePublishedPath(t *testing.T) {
	for _, putBack := range []bool{false, true} {
		name := "the link left"
		if putBack {
			name = "the real socket put back before the step"
		}
		t.Run(name, func(t *testing.T) {
			f := newSocketFixture(t)
			master := f.listen(t, PHPSocketName)
			other := listenAt(t, filepath.Join(f.root, "pool.sock")) // another site's pool
			entry := filepath.Join(f.folder, PHPSocketName)
			if err := os.Rename(entry, filepath.Join(f.folder, "real")); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(filepath.Join(f.root, "pool.sock"), entry); err != nil {
				t.Fatal(err)
			}
			// The window before the step: the web server's path.
			if got := reaches(t, f.published(), master, other); got != nil {
				t.Fatalf("before the step the web server's path reached a socket (the other pool: %v)", got == other)
			}
			if putBack {
				if err := os.Rename(filepath.Join(f.folder, "real"), entry); err != nil {
					t.Fatal(err)
				}
			}
			err := f.lock(f.me, os.Getpid()).Lock(12)
			if !putBack {
				if _, ok := AsPHPSocketRefusal(err); !ok {
					t.Fatalf("the step accepted a folder holding a link: %v", err)
				}
				if _, err := os.Lstat(f.published()); !os.IsNotExist(err) {
					t.Fatalf("a refused step left a published name: %v", err)
				}
				if got := reaches(t, f.published(), master, other); got != nil {
					t.Fatal("after a refused step the web server's path reached a socket")
				}
				return
			}
			if err != nil {
				t.Fatalf("the master's own socket, put back, was refused: %v", err)
			}
			if reaches(t, f.published(), master, other) != master {
				t.Fatal("the published path is not the master's socket")
			}
		})
	}
}

func TestThePHPSocketStepRefusesEverythingElseAndPublishesNothing(t *testing.T) {
	cases := map[string]struct {
		setup   func(t *testing.T, f socketFixture)
		account func(f socketFixture) uint32
		mainPID int
		want    string
	}{
		"a link to another pool's socket": {
			setup: func(t *testing.T, f socketFixture) {
				other := filepath.Join(f.root, "pool.sock")
				listenAt(t, other)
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
		"the account's folder that is itself a link": {
			setup: func(t *testing.T, f socketFixture) {
				elsewhere := filepath.Join(f.root, "elsewhere")
				if err := os.Rename(f.folder, elsewhere); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(elsewhere, f.folder); err != nil {
					t.Fatal(err)
				}
				listenAt(t, filepath.Join(elsewhere, PHPSocketName))
			},
			want: "is not a folder",
		},
		"a socket a worker listens on, not the main process": {
			setup:   func(t *testing.T, f socketFixture) { f.listen(t, PHPSocketName) },
			mainPID: 99999999,
			want:    "is not the socket of the service's main process",
		},
		// N-B1: the folder above the account's must be root's alone,
		// whatever made it; nothing in it is touched then.
		"the site's folder writable by others": {
			setup: func(t *testing.T, f socketFixture) {
				f.listen(t, PHPSocketName)
				if err := os.Chmod(f.site, 0o777); err != nil {
					t.Fatal(err)
				}
			},
			want: "does not belong to root alone",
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
			// Nothing in the account's folder was removed by the step, and
			// nothing is published.
			if _, err := os.Lstat(filepath.Join(f.folder, PHPSocketName)); err != nil {
				t.Errorf("the step removed what it refused: %v", err)
			}
			if _, err := os.Lstat(f.published()); !os.IsNotExist(err) {
				t.Errorf("a refused step left a published name: %v", err)
			}
		})
	}
}

// N-B1: a published name left in root's folder (a file, a link, an empty
// folder, another listener's socket) is removed before anything is checked:
// a refused start leaves none, an accepted one replaces it by the checked
// socket.
func TestALeftoverPublishedNameIsRemovedAndReplacedByTheCheckedSocket(t *testing.T) {
	leftovers := map[string]func(t *testing.T, f socketFixture){
		"a file": func(t *testing.T, f socketFixture) {
			if err := os.WriteFile(f.published(), []byte("x"), 0o600); err != nil {
				t.Fatal(err)
			}
		},
		"a link": func(t *testing.T, f socketFixture) {
			listenAt(t, filepath.Join(f.root, "pool.sock"))
			if err := os.Symlink(filepath.Join(f.root, "pool.sock"), f.published()); err != nil {
				t.Fatal(err)
			}
		},
		"an empty folder": func(t *testing.T, f socketFixture) {
			if err := os.Mkdir(f.published(), 0o755); err != nil {
				t.Fatal(err)
			}
		},
		"another listener's socket": func(t *testing.T, f socketFixture) { listenAt(t, f.published()) },
	}
	for name, leave := range leftovers {
		for _, refused := range []bool{false, true} {
			t.Run(name+map[bool]string{false: ", accepted", true: ", refused"}[refused], func(t *testing.T) {
				f := newSocketFixture(t)
				master := f.listen(t, PHPSocketName)
				leave(t, f)
				pid := os.Getpid()
				if refused {
					pid = 99999999
				}
				err := f.lock(f.me, pid).Lock(12)
				if refused {
					if _, ok := AsPHPSocketRefusal(err); !ok {
						t.Fatalf("want a refusal, got %v", err)
					}
					if _, err := os.Lstat(f.published()); !os.IsNotExist(err) {
						t.Fatalf("the leftover is still published after a refused step: %v", err)
					}
					return
				}
				if err != nil {
					t.Fatalf("refused: %v", err)
				}
				if !sameFile(t, f.published(), filepath.Join(f.folder, PHPSocketName)) || reaches(t, f.published(), master) != master {
					t.Fatal("the leftover was not replaced by the master's socket")
				}
			})
		}
	}
	// A pool's socket the leftover link pointed at is never touched.
	f := newSocketFixture(t)
	f.listen(t, PHPSocketName)
	other := listenAt(t, filepath.Join(f.root, "pool.sock"))
	if err := os.Symlink(filepath.Join(f.root, "pool.sock"), f.published()); err != nil {
		t.Fatal(err)
	}
	if err := f.lock(f.me, os.Getpid()).Lock(12); err != nil {
		t.Fatal(err)
	}
	if reaches(t, filepath.Join(f.root, "pool.sock"), other) != other {
		t.Fatal("the link's target was removed or changed")
	}
}

func TestUnpublishRemovesThePublishedNameWhateverItIsAndFollowsNothing(t *testing.T) {
	f := newSocketFixture(t)
	step := f.lock(f.me, os.Getpid())
	// Absent: the site's folder without the name, and no site folder at all.
	if said, err := step.Unpublish(12); err != nil || !strings.Contains(said, "was not there") {
		t.Fatalf("absent name: %q %v", said, err)
	}
	if said, err := step.Unpublish(13); err != nil || !strings.Contains(said, "is not there") {
		t.Fatalf("absent folder: %q %v", said, err)
	}
	// A link: removed, its target untouched.
	other := listenAt(t, filepath.Join(f.root, "pool.sock"))
	if err := os.Symlink(filepath.Join(f.root, "pool.sock"), f.published()); err != nil {
		t.Fatal(err)
	}
	if said, err := step.Unpublish(12); err != nil || !strings.Contains(said, "was removed") {
		t.Fatalf("link: %q %v", said, err)
	}
	if _, err := os.Lstat(f.published()); !os.IsNotExist(err) {
		t.Fatalf("the link is still there: %v", err)
	}
	if reaches(t, filepath.Join(f.root, "pool.sock"), other) != other {
		t.Fatal("the link's target was touched")
	}
	// The published socket of a running master: the name goes. alpha.157
	// seventh fix round: systemd no longer removes the locked folder, so the
	// step also removes the master's own entry and then the empty folder
	// (before this round both stayed for systemd).
	// The runs above removed the fixture's empty listening folder (the
	// prepare step makes it at a start).
	if err := os.Mkdir(f.folder, 0o700); err != nil {
		t.Fatal(err)
	}
	master := f.listen(t, PHPSocketName)
	if err := step.Lock(12); err != nil {
		t.Fatal(err)
	}
	if said, err := step.Unpublish(12); err != nil || !strings.Contains(said, "was removed") {
		t.Fatalf("socket: %q %v", said, err)
	}
	if got := reaches(t, f.published(), master); got != nil {
		t.Fatal("the web server's path still reaches the master after the unpublish")
	}
	if _, err := os.Lstat(f.folder); !os.IsNotExist(err) {
		t.Fatalf("the master's entry and the empty locked folder are left: %v", err)
	}
	// A site's folder that is not root's alone: nothing in it is removed.
	if err := os.WriteFile(f.published(), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(f.site, 0o777); err != nil {
		t.Fatal(err)
	}
	if said, err := step.Unpublish(12); err != nil || !strings.Contains(said, "nothing in it was removed") {
		t.Fatalf("not root's: %q %v", said, err)
	}
	if _, err := os.Lstat(f.published()); err != nil {
		t.Fatalf("a name in a folder that is not root's was removed: %v", err)
	}
}

// R3a third fix round (S3): the step's lines in the journal say what is true
// in every case - the press (Apply) and, on the server, reset-failed before
// restart (a plain restart is refused once the start limit is reached); the
// site's own code is named only for an entry of the account's own folder;
// nothing says systemd makes a folder anew.
func TestTheSocketStepsLinesSayWhatIsTrue(t *testing.T) {
	f := newSocketFixture(t)
	f.listen(t, PHPSocketName)
	if err := os.WriteFile(filepath.Join(f.folder, "fill"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	entry := f.lock(f.me, os.Getpid()).Lock(12)
	g := newSocketFixture(t)
	g.listen(t, PHPSocketName)
	if err := os.Chmod(g.site, 0o777); err != nil {
		t.Fatal(err)
	}
	rootFolder := g.lock(g.me, os.Getpid()).Lock(12)
	if r, ok := AsPHPSocketRefusal(entry); !ok || !r.InAccountFolder {
		t.Fatalf("a second entry in the account's folder: %v", entry)
	}
	if r, ok := AsPHPSocketRefusal(rootFolder); !ok || r.InAccountFolder {
		t.Fatalf("the site's folder writable by others: %v", rootFolder)
	}
	cases := map[string]struct {
		err                error
		siteCode, onlyRoot bool
	}{
		"an entry of the account's folder": {err: entry, siteCode: true},
		"a folder only root changes":       {err: rootFolder, onlyRoot: true},
		"an error, not a refusal":          {err: os.ErrPermission},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			lines := phpSocketLockLines("celikphp-12", c.err)
			text := strings.Join(lines, "\n")
			if len(lines) != 3 {
				t.Fatalf("lines %q", lines)
			}
			for _, want := range []string{
				"Apply beside the site's PHP version",
				"systemctl reset-failed celikphp-12 and then systemctl restart celikphp-12",
				"önce systemctl reset-failed celikphp-12, sonra systemctl restart celikphp-12",
				"the panel's line about it goes away at its next reading",
			} {
				if !strings.Contains(text, want) {
					t.Errorf("missing %q in\n%s", want, text)
				}
			}
			if strings.Contains(text, "anew") || strings.Contains(text, "yeniden kurar") {
				t.Errorf("says systemd makes the folder anew:\n%s", text)
			}
			if got := strings.Contains(text, "the site's own PHP code") && strings.Contains(text, "sitenin kendi PHP kodudur"); got != c.siteCode {
				t.Errorf("names the site's own code: %v, want %v\n%s", got, c.siteCode, text)
			}
			if got := strings.Contains(text, "only root changes it") && strings.Contains(text, "yalnız root değiştirir"); got != c.onlyRoot {
				t.Errorf("says only root changes the folder: %v, want %v\n%s", got, c.onlyRoot, text)
			}
		})
	}
}

func TestTheReadersCheckThePublishedPathAndRefuseAFolderThatIsNotRoots(t *testing.T) {
	f := newSocketFixture(t)
	f.listen(t, PHPSocketName)
	// Not published yet (a start in progress): refused, no connection.
	if r, ok := AsPHPSocketRefusal(checkPHPSocket(f.root, 12, f.me, f.me)); !ok || !strings.Contains(r.Reason, "is not published") {
		t.Fatalf("an unpublished socket: %v", r)
	}
	if err := f.lock(f.me, os.Getpid()).Lock(12); err != nil {
		t.Fatal(err)
	}
	if err := checkPHPSocket(f.root, 12, f.me, f.me); err != nil {
		t.Fatalf("the published socket was refused: %v", err)
	}
	// The site's folder writable by others: refused.
	if err := os.Chmod(f.site, 0o777); err != nil {
		t.Fatal(err)
	}
	if _, ok := AsPHPSocketRefusal(checkPHPSocket(f.root, 12, f.me, f.me)); !ok {
		t.Fatal("a published socket in a folder writable by others was accepted")
	}
	if err := os.Chmod(f.site, 0o755); err != nil {
		t.Fatal(err)
	}
	// A link in place of the published socket: refused.
	if err := os.Remove(f.published()); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(f.folder, PHPSocketName), f.published()); err != nil {
		t.Fatal(err)
	}
	if _, ok := AsPHPSocketRefusal(checkPHPSocket(f.root, 12, f.me, f.me)); !ok {
		t.Fatal("a link in place of the published socket was accepted")
	}
	// Root is uid 0 in production: this account's folder is not root's.
	if _, ok := AsPHPSocketRefusal(CheckPHPSocket(f.root, 12, f.me)); !ok && f.me != 0 {
		t.Fatal("a folder that is not root's was accepted")
	}
}
