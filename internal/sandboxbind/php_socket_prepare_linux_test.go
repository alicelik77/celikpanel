//go:build linux

package sandboxbind

import (
	"bytes"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"

	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/sitesandbox"
)

// alpha.157 seventh fix round (4 Dec 2026): the lab found that the unit's
// RuntimeDirectory= made the lock's hard link fail across systemd's separate
// mount of the account's folder, and that a reload gave that folder back to
// the account. The unit now has no runtime folder; its root step
// php-socket-prepare (ExecStartPre=+) makes /run/celikphp/<id>/fpm itself.
// Run here as an ordinary account on temporary folders: "root" is this
// test's own account; the unit's account is the same number, told apart by
// its group where this account has a second one (os.Getgroups).

type prepareFixture struct {
	base, root, site, folder string
	me                       uint32
	rootGID, accountGID      uint32
	// groups: whether the root's and the account's groups differ here (then
	// who owns the listening folder is seen by its group).
	groups bool
}

func newPrepareFixture(t *testing.T) prepareFixture {
	t.Helper()
	// A short base: a socket's path has at most 107 bytes.
	base, err := os.MkdirTemp("", "cpp")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(base) })
	if err := os.Chmod(base, 0o755); err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(base, "celikphp")
	site := filepath.Join(root, "12")
	f := prepareFixture{base: base, root: root, site: site, folder: filepath.Join(site, sitesandbox.PHPListenFolder),
		me: uint32(os.Getuid()), rootGID: uint32(os.Getgid())}
	f.accountGID = f.rootGID
	if groups, err := os.Getgroups(); err == nil {
		for _, g := range groups {
			if uint32(g) != f.rootGID {
				f.accountGID, f.groups = uint32(g), true
				break
			}
		}
	}
	return f
}

// step is the step with this test's account as root and as the unit's
// account; mainPID is what systemd would say (0 before the master runs).
func (f prepareFixture) step(mainPID int) PHPSocketLock {
	return PHPSocketLock{
		Root: f.root, RootUID: f.me, RootGID: f.rootGID,
		Service: func(unit string) (string, int, error) {
			if unit != services.PerSitePHPUnit(12) {
				return "", 0, os.ErrNotExist
			}
			return "shop_example_com", mainPID, nil
		},
		LookupUser: func(string) (Account, error) { return Account{UID: f.me, GID: f.accountGID}, nil },
	}
}

func (f prepareFixture) published() string { return filepath.Join(f.site, PHPSocketName) }

func statOf(t *testing.T, path string) *syscall.Stat_t {
	t.Helper()
	info, err := os.Lstat(path)
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	return info.Sys().(*syscall.Stat_t)
}

// prepared checks the state a successful prepare step leaves: root's folders
// 0755, the listening folder empty, 0711 and the account's, nothing published.
func (f prepareFixture) prepared(t *testing.T) {
	t.Helper()
	for _, dir := range []string{f.root, f.site} {
		st := statOf(t, dir)
		if st.Mode&syscall.S_IFMT != syscall.S_IFDIR || st.Mode&0o7777 != 0o755 || st.Uid != f.me {
			t.Fatalf("%s: mode %o owner %d, want a folder 0755 of root", dir, st.Mode, st.Uid)
		}
	}
	st := statOf(t, f.folder)
	if st.Mode&syscall.S_IFMT != syscall.S_IFDIR || st.Mode&0o7777 != 0o711 || st.Uid != f.me || st.Gid != f.accountGID {
		t.Fatalf("the listening folder: mode %o owner %d:%d, want the account's 0711 (%d:%d)", st.Mode, st.Uid, st.Gid, f.me, f.accountGID)
	}
	if entries, err := os.ReadDir(f.folder); err != nil || len(entries) != 0 {
		t.Fatalf("the listening folder is not empty: %v %v", entries, err)
	}
	if _, err := os.Lstat(f.published()); !os.IsNotExist(err) {
		t.Fatalf("a published name is left: %v", err)
	}
}

func TestThePrepareStepMakesTheFoldersAndGivesOnlyTheListeningFolderToTheAccount(t *testing.T) {
	f := newPrepareFixture(t)
	// Nothing there (a reboot emptied /run): everything is made. There is no
	// main process yet; the step does not ask for one.
	if err := f.step(0).Prepare(12); err != nil {
		t.Fatalf("the step refused an empty /run: %v", err)
	}
	f.prepared(t)
	// Another site's folder is never made or touched.
	if _, err := os.Lstat(filepath.Join(f.root, "13")); !os.IsNotExist(err) {
		t.Fatalf("another site's folder: %v", err)
	}
	// Run twice: the same state.
	if err := f.step(0).Prepare(12); err != nil {
		t.Fatalf("a second run refused: %v", err)
	}
	f.prepared(t)
	if err := f.step(0).Prepare(0); err == nil {
		t.Fatal("site 0 was accepted")
	}
}

// What an earlier start, or the account's own programs while the folder was
// theirs, left in the listening folder is removed, never followed; a link's
// target is never touched.
func TestThePrepareStepEmptiesALeftoverListeningFolderAndFollowsNothing(t *testing.T) {
	f := newPrepareFixture(t)
	if err := f.step(0).Prepare(12); err != nil {
		t.Fatal(err)
	}
	// The lock's state after a start, then a crash: fpm root's 0711 holding the
	// stale socket, and the published name left.
	stale := listenAt(t, filepath.Join(f.folder, PHPSocketName))
	_ = stale.Close()
	if err := os.Link(filepath.Join(f.folder, PHPSocketName), f.published()); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(f.folder, 0o711); err != nil {
		t.Fatal(err)
	}
	// What the account put there: a link to another pool's socket and to a
	// file outside, a file, a folder within the bound.
	other := listenAt(t, filepath.Join(f.base, "pool.sock"))
	outside := filepath.Join(f.base, "outside")
	if err := os.WriteFile(outside, []byte("kept"), 0o600); err != nil {
		t.Fatal(err)
	}
	for name, target := range map[string]string{"pool": filepath.Join(f.base, "pool.sock"), "file-link": outside, "dir-link": f.base} {
		if err := os.Symlink(target, filepath.Join(f.folder, name)); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(f.folder, "fill"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	nested := filepath.Join(f.folder, "a", "b", "c", "d")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(nested, "x"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(f.folder, "a", "out")); err != nil {
		t.Fatal(err)
	}
	if err := f.step(0).Prepare(12); err != nil {
		t.Fatalf("a leftover within the bound was refused: %v", err)
	}
	f.prepared(t)
	if got, err := os.ReadFile(outside); err != nil || string(got) != "kept" {
		t.Fatalf("a link's target was touched: %q %v", got, err)
	}
	if reaches(t, filepath.Join(f.base, "pool.sock"), other) != other {
		t.Fatal("the other pool's socket was touched")
	}
	if entries, err := os.ReadDir(f.base); err != nil || len(entries) != 3 {
		t.Fatalf("the base folder changed: %v %v", entries, err)
	}
}

// A folder inside the listening folder past the bound is not removed: the step
// refuses (the refusal's status, about the account's folder) and names it.
func TestThePrepareStepRefusesAFolderPastItsBound(t *testing.T) {
	for name, plant := range map[string]func(t *testing.T, folder string){
		"too deep": func(t *testing.T, folder string) {
			path := folder
			for i := 0; i <= phpSocketPrepareDepth; i++ {
				path = filepath.Join(path, "d"+strconv.Itoa(i))
			}
			if err := os.MkdirAll(path, 0o755); err != nil {
				t.Fatal(err)
			}
		},
		"too many entries": func(t *testing.T, folder string) {
			many := filepath.Join(folder, "many")
			if err := os.Mkdir(many, 0o755); err != nil {
				t.Fatal(err)
			}
			for i := 0; i <= phpSocketPrepareEntries; i++ {
				if err := os.WriteFile(filepath.Join(many, strconv.Itoa(i)), nil, 0o600); err != nil {
					t.Fatal(err)
				}
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			f := newPrepareFixture(t)
			if err := f.step(0).Prepare(12); err != nil {
				t.Fatal(err)
			}
			plant(t, f.folder)
			before, _ := os.ReadDir(f.folder)
			err := f.step(0).Prepare(12)
			r, ok := AsPHPSocketRefusal(err)
			if !ok || !r.InAccountFolder || !strings.Contains(r.Reason, strconv.Quote(filepath.Join(f.folder, before[0].Name()))) || !strings.Contains(r.Reason, "administrator removes that folder") {
				t.Fatalf("got %v, want a refusal naming the folder", err)
			}
			if phpSocketLockStatus(err) != PHPSocketRefusedStatus {
				t.Fatalf("status %d", phpSocketLockStatus(err))
			}
			if after, _ := os.ReadDir(f.folder); len(after) != len(before) {
				t.Fatalf("the folder past the bound was touched: %v", after)
			}
		})
	}
}

// The folders only root changes: a link or anything that is not root's alone
// is refused, and nothing in it is touched.
func TestThePrepareStepRefusesFoldersThatAreNotRootsAndTouchesNothing(t *testing.T) {
	cases := map[string]struct {
		setup  func(t *testing.T, f prepareFixture) string // returns a file that must stay
		rootIs func(f prepareFixture) uint32
	}{
		"the site's folder is a link": {setup: func(t *testing.T, f prepareFixture) string {
			elsewhere := filepath.Join(f.base, "elsewhere")
			if err := os.MkdirAll(filepath.Join(elsewhere, sitesandbox.PHPListenFolder), 0o755); err != nil {
				t.Fatal(err)
			}
			keep := filepath.Join(elsewhere, sitesandbox.PHPListenFolder, "keep")
			if err := os.WriteFile(keep, nil, 0o600); err != nil {
				t.Fatal(err)
			}
			if err := os.Mkdir(f.root, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(elsewhere, f.site); err != nil {
				t.Fatal(err)
			}
			return keep
		}},
		"root's folder is a link": {setup: func(t *testing.T, f prepareFixture) string {
			elsewhere := filepath.Join(f.base, "elsewhere")
			if err := os.MkdirAll(filepath.Join(elsewhere, "12"), 0o755); err != nil {
				t.Fatal(err)
			}
			keep := filepath.Join(elsewhere, "12", PHPSocketName)
			if err := os.WriteFile(keep, nil, 0o600); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(elsewhere, f.root); err != nil {
				t.Fatal(err)
			}
			return keep
		}},
		"the site's folder is writable by others": {setup: func(t *testing.T, f prepareFixture) string {
			if err := os.MkdirAll(f.folder, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(f.site, 0o777); err != nil {
				t.Fatal(err)
			}
			keep := f.published()
			if err := os.WriteFile(keep, nil, 0o600); err != nil {
				t.Fatal(err)
			}
			return keep
		}},
		"root's folder is writable by others": {setup: func(t *testing.T, f prepareFixture) string {
			if err := os.MkdirAll(f.folder, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(f.root, 0o777); err != nil {
				t.Fatal(err)
			}
			keep := filepath.Join(f.folder, "keep")
			if err := os.WriteFile(keep, nil, 0o600); err != nil {
				t.Fatal(err)
			}
			return keep
		}},
		"the folders are not root's": {setup: func(t *testing.T, f prepareFixture) string {
			if err := os.MkdirAll(f.folder, 0o755); err != nil {
				t.Fatal(err)
			}
			keep := filepath.Join(f.folder, "keep")
			if err := os.WriteFile(keep, nil, 0o600); err != nil {
				t.Fatal(err)
			}
			return keep
		}, rootIs: func(f prepareFixture) uint32 { return f.me + 1 }},
		"the listening folder is a link": {setup: func(t *testing.T, f prepareFixture) string {
			elsewhere := filepath.Join(f.base, "elsewhere")
			if err := os.MkdirAll(elsewhere, 0o755); err != nil {
				t.Fatal(err)
			}
			keep := filepath.Join(elsewhere, "keep")
			if err := os.WriteFile(keep, nil, 0o600); err != nil {
				t.Fatal(err)
			}
			if err := os.MkdirAll(f.site, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(elsewhere, f.folder); err != nil {
				t.Fatal(err)
			}
			return keep
		}},
		"the listening folder is a file": {setup: func(t *testing.T, f prepareFixture) string {
			if err := os.MkdirAll(f.site, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(f.folder, []byte("x"), 0o600); err != nil {
				t.Fatal(err)
			}
			return f.folder
		}},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			f := newPrepareFixture(t)
			keep := c.setup(t, f)
			step := f.step(0)
			if c.rootIs != nil {
				step.RootUID = c.rootIs(f)
			}
			err := step.Prepare(12)
			r, ok := AsPHPSocketRefusal(err)
			if !ok || r.InAccountFolder {
				t.Fatalf("got %v, want a refusal of a folder only root changes", err)
			}
			if phpSocketLockStatus(err) != PHPSocketRefusedStatus {
				t.Fatalf("status %d", phpSocketLockStatus(err))
			}
			if _, err := os.Lstat(keep); err != nil {
				t.Fatalf("the step touched %s: %v", keep, err)
			}
		})
	}
}

// The whole start on temporary folders: prepare, the master (this test, as
// the account) listens in the listening folder, the lock publishes it - the
// same inode, and the folder is root's from then on. A reload runs no step of
// the unit any more: nothing gives the folder back, and the published name
// stays the same socket. The next start's prepare step gives it back.
func TestAStartPreparesLocksAndPublishesAndAReloadChangesNoOwner(t *testing.T) {
	f := newPrepareFixture(t)
	if err := f.step(0).Prepare(12); err != nil {
		t.Fatal(err)
	}
	master := listenAt(t, filepath.Join(f.folder, PHPSocketName))
	lock := f.step(os.Getpid())
	if err := lock.Lock(12); err != nil {
		t.Fatalf("the lock after the prepare step refused: %v", err)
	}
	locked := func(when string) {
		t.Helper()
		st := statOf(t, f.folder)
		if st.Mode&0o7777 != 0o711 || st.Uid != f.me || st.Gid != f.rootGID {
			t.Fatalf("%s: the listening folder is %o %d:%d, want root's 0711", when, st.Mode&0o7777, st.Uid, st.Gid)
		}
		if !sameFile(t, f.published(), filepath.Join(f.folder, PHPSocketName)) || reaches(t, f.published(), master) != master {
			t.Fatalf("%s: the published name is not the master's socket", when)
		}
	}
	locked("after the lock")
	if !f.groups {
		t.Log("this account has one group: root's and the account's ownership look the same here")
	}
	// A reload: the master keeps its listening socket; no step runs.
	locked("after a reload")
	if err := checkPHPSocket(f.root, 12, f.me, f.me); err != nil {
		t.Fatalf("the readers' check refused: %v", err)
	}
	// The stop: the unpublish step removes both names and the empty folder.
	said, err := lock.Unpublish(12)
	if err != nil || !strings.Contains(said, "the empty folder "+f.folder+" was removed") {
		t.Fatalf("unpublish: %q %v", said, err)
	}
	if entries, err := os.ReadDir(f.site); err != nil || len(entries) != 0 {
		t.Fatalf("after a stop the site's folder holds %v (%v)", entries, err)
	}
	// The next start.
	if err := f.step(0).Prepare(12); err != nil {
		t.Fatal(err)
	}
	f.prepared(t)
}

// The unpublish step removes the published name, the master's socket and the
// empty listening folder; a folder that holds anything else stays for the
// next start's prepare step, and nothing is followed.
func TestUnpublishAlsoRemovesTheMastersSocketAndAnEmptyListeningFolder(t *testing.T) {
	f := newPrepareFixture(t)
	if err := f.step(0).Prepare(12); err != nil {
		t.Fatal(err)
	}
	master := listenAt(t, filepath.Join(f.folder, PHPSocketName))
	step := f.step(os.Getpid())
	if err := step.Lock(12); err != nil {
		t.Fatal(err)
	}
	// Something else in the folder: the names go, the folder and that stay.
	if err := os.Chmod(f.folder, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(f.folder, "other"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	said, err := step.Unpublish(12)
	if err != nil || !strings.Contains(said, "/"+PHPSocketName+" was removed") || !strings.Contains(said, "left for the next start's prepare step") {
		t.Fatalf("unpublish: %q %v", said, err)
	}
	for _, gone := range []string{f.published(), filepath.Join(f.folder, PHPSocketName)} {
		if _, err := os.Lstat(gone); !os.IsNotExist(err) {
			t.Fatalf("%s is left: %v", gone, err)
		}
	}
	if _, err := os.Lstat(filepath.Join(f.folder, "other")); err != nil {
		t.Fatalf("the other entry was removed: %v", err)
	}
	if reaches(t, f.published(), master) != nil {
		t.Fatal("the web server's path still reaches the master")
	}
	// A link in the master's socket's place: removed, its target untouched.
	outside := filepath.Join(f.base, "outside")
	if err := os.WriteFile(outside, []byte("kept"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(f.folder, "other")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(f.folder, PHPSocketName)); err != nil {
		t.Fatal(err)
	}
	said, err = step.Unpublish(12)
	if err != nil || !strings.Contains(said, "was not there; ") || !strings.Contains(said, "the empty folder "+f.folder+" was removed") {
		t.Fatalf("unpublish: %q %v", said, err)
	}
	if got, err := os.ReadFile(outside); err != nil || !bytes.Equal(got, []byte("kept")) {
		t.Fatalf("the link's target was touched: %q %v", got, err)
	}
	// Nothing there any more: it says so.
	said, err = step.Unpublish(12)
	if err != nil || !strings.Contains(said, f.folder+" is not there") {
		t.Fatalf("unpublish: %q %v", said, err)
	}
}

// The prepare step's journal lines have the lock's who, press and commands,
// in English and Turkish, with the prepare step's reason; only a refusal of
// what the account's folder holds names the site's own code.
func TestThePrepareStepsLinesSayWhatIsTrue(t *testing.T) {
	f := newPrepareFixture(t)
	if err := f.step(0).Prepare(12); err != nil {
		t.Fatal(err)
	}
	deep := f.folder
	for i := 0; i <= phpSocketPrepareDepth; i++ {
		deep = filepath.Join(deep, "d")
	}
	if err := os.MkdirAll(deep, 0o755); err != nil {
		t.Fatal(err)
	}
	inAccount := f.step(0).Prepare(12)
	if err := os.Chmod(f.site, 0o777); err != nil {
		t.Fatal(err)
	}
	rootFolder := f.step(0).Prepare(12)
	for name, c := range map[string]struct {
		err      error
		siteCode bool
	}{
		"a folder past the bound":    {err: inAccount, siteCode: true},
		"a folder only root changes": {err: rootFolder},
		"an error, not a refusal":    {err: os.ErrPermission},
	} {
		t.Run(name, func(t *testing.T) {
			lines := phpSocketPrepareLines("celikphp-12", c.err)
			text := strings.Join(lines, "\n")
			if len(lines) != 3 || !strings.HasPrefix(lines[0], "celikphp-12 was not started because its socket folder could not be prepared") {
				t.Fatalf("lines %q", lines)
			}
			for _, want := range []string{
				"Apply beside the site's PHP version",
				"systemctl reset-failed celikphp-12 and then systemctl restart celikphp-12",
				"celikphp-12 soket klasörü güvenle hazırlanamadığı için başlatılmadı",
				"önce systemctl reset-failed celikphp-12, sonra systemctl restart celikphp-12",
			} {
				if !strings.Contains(text, want) {
					t.Errorf("missing %q in\n%s", want, text)
				}
			}
			if got := strings.Contains(text, "the site's own PHP code") && strings.Contains(text, "sitenin kendi PHP kodudur"); got != c.siteCode {
				t.Errorf("names the site's own code: %v, want %v\n%s", got, c.siteCode, text)
			}
		})
	}
	// The command line takes the site's number only.
	var out bytes.Buffer
	for _, bad := range []string{"", "0", "012", "-1", "12/../13", "x"} {
		out.Reset()
		if got := phpSocketPrepareMain(bad, &out); got != 2 {
			t.Errorf("%q: status %d", bad, got)
		}
	}
	if os.Geteuid() != 0 {
		out.Reset()
		if got := phpSocketPrepareMain("12", &out); got != 1 || !strings.Contains(out.String(), "runs as root") {
			t.Errorf("not root: %d %q", got, out.String())
		}
	}
}
