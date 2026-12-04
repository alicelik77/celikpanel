//go:build linux

package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/sandboxbind"
)

// removeSocketFolderAsThisTest is the Agent's removal of the socket folder
// (sandboxbind's, by descriptors and bounded) with this test's account as
// root (alpha.157 eighth fix round).
func removeSocketFolderAsThisTest(root string, siteID int) (string, error) {
	return sandboxbind.PHPSocketLock{Root: root, RootUID: uint32(os.Getuid()), RootGID: uint32(os.Getgid())}.RemoveSiteFolder(siteID)
}

// alpha.157 seventh fix round (4 Dec 2026): the unit has no RuntimeDirectory=
// any more, so systemd removes nothing under /run/celikphp/<id>; its root
// steps make, lock and clear it. The lab's D2: after a refused creation
// "Nothing was left behind" left an empty /run/celikphp/<id>. A creation's
// rollback and a deletion now leave no /run/celikphp/<id>, also with a
// listening folder fpm inside, root's (locked, holding the master's socket and
// the published name) or the account's (holding what the site's programs put
// there: files, links, folders). Here everything belongs to this test's
// account; on a server the Agent is root, which removes either owner's
// entries. No link is followed: its target stays.

// plantSocketFolder makes h.runtime/12 as a start leaves it and returns a file
// outside it that links inside point at.
func plantSocketFolder(t *testing.T, h *perSitePHPHost, accountFilled bool) string {
	t.Helper()
	site := filepath.Join(h.runtime, "12")
	fpm := filepath.Join(site, "fpm")
	if err := os.MkdirAll(fpm, 0o755); err != nil {
		t.Fatal(err)
	}
	elsewhere := t.TempDir()
	outside := filepath.Join(elsewhere, "outside")
	if err := os.WriteFile(outside, []byte("kept"), 0o600); err != nil {
		t.Fatal(err)
	}
	if !accountFilled {
		// The lock's state: fpm root's 0711 with the master's socket, and the
		// published name (a regular file stands for the socket here).
		if err := os.WriteFile(filepath.Join(fpm, "php.sock"), nil, 0o660); err != nil {
			t.Fatal(err)
		}
		if err := os.Link(filepath.Join(fpm, "php.sock"), filepath.Join(site, "php.sock")); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(fpm, 0o711); err != nil {
			t.Fatal(err)
		}
		return outside
	}
	// The account's folder, filled by the site's programs.
	if err := os.WriteFile(filepath.Join(fpm, "fill"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	for name, target := range map[string]string{"link": outside, "dirlink": elsewhere} {
		if err := os.Symlink(target, filepath.Join(fpm, name)); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Join(fpm, "a", "b"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(elsewhere, filepath.Join(fpm, "a", "b", "up")); err != nil {
		t.Fatal(err)
	}
	return outside
}

func noSocketFolderLeft(t *testing.T, h *perSitePHPHost, outside string) {
	t.Helper()
	if _, err := os.Lstat(filepath.Join(h.runtime, "12")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the socket folder is left: %v", err)
	}
	if got, err := os.ReadFile(outside); err != nil || string(got) != "kept" {
		t.Fatalf("a link's target was touched: %q %v", got, err)
	}
}

func TestACreationsRollbackLeavesNoSocketFolder(t *testing.T) {
	for _, failure := range []struct {
		name string
		set  func(*perSitePHPHost)
	}{
		{"the start fails", func(h *perSitePHPHost) { h.failOn = "start" }},
		{"the proof fails", func(h *perSitePHPHost) { h.proofFails = true }},
		{"the ping does not answer", func(h *perSitePHPHost) { h.pingFails = true }},
	} {
		for _, accountFilled := range []bool{false, true} {
			name := failure.name + map[bool]string{false: ", fpm locked by root", true: ", fpm filled by the account"}[accountFilled]
			t.Run(name, func(t *testing.T) {
				h := fakePerSitePHPHost(t)
				failure.set(h)
				outside := plantSocketFolder(t, h, accountFilled)
				err := writePerSitePHPService(context.Background(), perSitePHPFixtureRequest())
				var e *perSitePHPError
				if !errors.As(err, &e) || !e.Undone {
					t.Fatalf("error = %v, want an undone failure", err)
				}
				noSocketFolderLeft(t, h, outside)
			})
		}
	}
	// A service whose stop failed in the undo keeps its folder (it may run).
	h := fakePerSitePHPHost(t)
	h.proofFails, h.failOn = true, "disable"
	plantSocketFolder(t, h, false)
	if err := writePerSitePHPService(context.Background(), perSitePHPFixtureRequest()); err == nil {
		t.Fatal("the failure was not reported")
	}
	if _, err := os.Lstat(filepath.Join(h.runtime, "12", "php.sock")); err != nil {
		t.Fatalf("the folder of a service that may still run was removed: %v", err)
	}
	// A running service that Apply did not start keeps its folder when Apply
	// fails (the undo stops nothing it did not start).
	h = fakePerSitePHPHost(t)
	if err := writePerSitePHPService(context.Background(), perSitePHPFixtureRequest()); err != nil {
		t.Fatal(err)
	}
	h.active, h.unitFileState, h.pingFails = "active", "enabled", true
	plantSocketFolder(t, h, false)
	if err := writePerSitePHPService(context.Background(), perSitePHPFixtureRequest()); err == nil {
		t.Fatal("the failure was not reported")
	}
	if _, err := os.Lstat(filepath.Join(h.runtime, "12", "php.sock")); err != nil {
		t.Fatalf("a running service's folder was removed: %v", err)
	}
}

func TestADeletionLeavesNoSocketFolderWithItsListeningFolder(t *testing.T) {
	for _, accountFilled := range []bool{false, true} {
		t.Run(map[bool]string{false: "fpm locked by root", true: "fpm filled by the account"}[accountFilled], func(t *testing.T) {
			h := fakePerSitePHPHost(t)
			if err := writePerSitePHPService(context.Background(), perSitePHPFixtureRequest()); err != nil {
				t.Fatal(err)
			}
			outside := plantSocketFolder(t, h, accountFilled)
			if _, err := removePerSitePHPService(12); err != nil {
				t.Fatal(err)
			}
			noSocketFolderLeft(t, h, outside)
		})
	}
	// The rollback's removal after an undo that already took the files back:
	// the folder still goes, with no systemctl call that changes anything...
	h := fakePerSitePHPHost(t)
	outside := plantSocketFolder(t, h, true)
	if aside, err := removePerSitePHPService(12); err != nil || aside != nil || len(h.calls) != 0 {
		t.Fatalf("no files, a socket folder: %v %v %q", aside, err, h.calls)
	}
	noSocketFolderLeft(t, h, outside)
	// ...but never under a service that still runs.
	h = fakePerSitePHPHost(t)
	plantSocketFolder(t, h, false)
	h.active = "active"
	if _, err := removePerSitePHPService(12); err == nil || !strings.Contains(err.Error(), "still active") {
		t.Fatalf("error = %v", err)
	}
	if _, err := os.Lstat(filepath.Join(h.runtime, "12", "php.sock")); err != nil {
		t.Fatalf("a running service's socket folder was removed: %v", err)
	}
}

// alpha.157 eighth fix round (4 Dec 2026): the removal had no bound
// (os.RemoveAll re-read a refilled folder without end and held a descriptor
// per level), while a deletion's other steps and an undo's emergency-lock
// mutex waited behind it. Now what the site's account planted past the bound
// is left root's 0700, closed to the account, named in one log line, and the
// deletion or the undo succeeds at once.

// plantPastTheBound fills h.runtime/12/fpm past the removal's bound: 1100
// files, or a chain of 5,000 folders (made through os.Root: its path is far
// longer than any path the kernel takes whole).
func plantPastTheBound(t *testing.T, h *perSitePHPHost, deep bool) string {
	t.Helper()
	fpm := filepath.Join(h.runtime, "12", "fpm")
	if err := os.MkdirAll(fpm, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(h.runtime, "12", "php.sock"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if !deep {
		for i := 0; i < 1100; i++ {
			if err := os.WriteFile(filepath.Join(fpm, "f"+strconv.Itoa(i)), nil, 0o600); err != nil {
				t.Fatal(err)
			}
		}
		return fpm
	}
	r, err := os.OpenRoot(fpm)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 5000; i++ {
		if err := r.Mkdir("d", 0o755); err != nil {
			t.Fatal(err)
		}
		next, err := r.OpenRoot("d")
		r.Close()
		if err != nil {
			t.Fatal(err)
		}
		r = next
	}
	r.Close()
	return fpm
}

// promptly runs call and fails the test (it does not hang the suite) when it
// has not returned within 20 seconds.
func promptly(t *testing.T, call func()) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		defer close(done)
		call()
	}()
	select {
	case <-done:
	case <-time.After(20 * time.Second):
		t.Fatal("the call did not return within 20 seconds")
	}
}

// leftClosedAndLoggedOnce checks the folder left: fpm root's 0700 (this
// test's account is root here), the published name gone, one log line that
// names it.
func leftClosedAndLoggedOnce(t *testing.T, h *perSitePHPHost, fpm string, logged *bytes.Buffer) {
	t.Helper()
	info, err := os.Lstat(fpm)
	if err != nil {
		t.Fatalf("fpm: %v", err)
	}
	st := info.Sys().(*syscall.Stat_t)
	if !info.IsDir() || info.Mode().Perm() != 0o700 || st.Uid != uint32(os.Getuid()) {
		t.Fatalf("fpm: %v owner %d, want root's 0700", info.Mode(), st.Uid)
	}
	if _, err := os.Lstat(filepath.Join(h.runtime, "12", "php.sock")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the published name is left: %v", err)
	}
	var lines []string
	for _, line := range strings.Split(logged.String(), "\n") {
		if strings.Contains(line, "socket folder was not removed whole") {
			lines = append(lines, line)
		}
	}
	if len(lines) != 1 || !strings.Contains(lines[0], "site 12: ") || !strings.Contains(lines[0], "rm -r "+fpm) {
		t.Fatalf("log lines about the folder left: %q", lines)
	}
}

func TestADeletionAndAnUndoSucceedAndLeaveAFolderPastTheBoundClosed(t *testing.T) {
	for _, deep := range []bool{false, true} {
		fill := map[bool]string{false: "1100 files", true: "a chain of 5000 folders"}[deep]
		t.Run("a deletion, "+fill, func(t *testing.T) {
			h := fakePerSitePHPHost(t)
			if err := writePerSitePHPService(context.Background(), perSitePHPFixtureRequest()); err != nil {
				t.Fatal(err)
			}
			fpm := plantPastTheBound(t, h, deep)
			logged := captureAgentLog(t)
			var err error
			promptly(t, func() { _, err = removePerSitePHPService(12) })
			if err != nil {
				t.Fatalf("the deletion failed: %v", err)
			}
			if _, err := os.Lstat(h.unitFile()); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("the unit file is left: %v", err)
			}
			leftClosedAndLoggedOnce(t, h, fpm, logged)
		})
		t.Run("a deletion's early path, "+fill, func(t *testing.T) {
			h := fakePerSitePHPHost(t)
			fpm := plantPastTheBound(t, h, deep)
			logged := captureAgentLog(t)
			var err error
			promptly(t, func() { _, err = removePerSitePHPService(12) })
			if err != nil {
				t.Fatalf("the deletion failed: %v", err)
			}
			leftClosedAndLoggedOnce(t, h, fpm, logged)
		})
		t.Run("an undo, "+fill, func(t *testing.T) {
			h := fakePerSitePHPHost(t)
			h.proofFails = true
			fpm := plantPastTheBound(t, h, deep)
			logged := captureAgentLog(t)
			var err error
			promptly(t, func() { err = writePerSitePHPService(context.Background(), perSitePHPFixtureRequest()) })
			var e *perSitePHPError
			if !errors.As(err, &e) || !e.Undone || strings.Contains(err.Error(), "socket folder") {
				t.Fatalf("error = %v, want the proof's failure, undone", err)
			}
			leftClosedAndLoggedOnce(t, h, fpm, logged)
		})
	}
}

// alpha.157 tenth fix round (4 Dec 2026): a program of the site's account
// removed fpm/a/b just before the removal read it; the read of the dead folder
// failed, and the deletion stopped as incomplete, the undo said it could not
// take everything back. Now any change below fpm leaves the folder closed and
// named, and both succeed.

// removedBeforeItsRead plants h.runtime/12/fpm/a/b with files and makes the
// removal's remove pass (b's second read) find b removed by the account.
func removedBeforeItsRead(t *testing.T, h *perSitePHPHost) string {
	t.Helper()
	fpm := filepath.Join(h.runtime, "12", "fpm")
	b := filepath.Join(fpm, "a", "b")
	if err := os.MkdirAll(b, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"one", "two"} {
		if err := os.WriteFile(filepath.Join(b, name), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(h.runtime, "12", "php.sock"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	info, err := os.Lstat(b)
	if err != nil {
		t.Fatal(err)
	}
	ino, reads := info.Sys().(*syscall.Stat_t).Ino, 0
	t.Cleanup(sandboxbind.WrapFolderReadForTest(func(read func(fd, atMost int) ([]string, error)) func(fd, atMost int) ([]string, error) {
		return func(fd, atMost int) ([]string, error) {
			var st syscall.Stat_t
			if syscall.Fstat(fd, &st) == nil && st.Ino == ino {
				if reads++; reads == 2 {
					if err := os.RemoveAll(b); err != nil {
						t.Error(err)
					}
				}
			}
			return read(fd, atMost)
		}
	}))
	return fpm
}

func TestADeletionAndAnUndoSucceedWhenTheAccountChangesTheFolderDuringItsRemoval(t *testing.T) {
	changedOnce := func(t *testing.T, h *perSitePHPHost, fpm string, logged *bytes.Buffer) {
		t.Helper()
		leftClosedAndLoggedOnce(t, h, fpm, logged)
		if !strings.Contains(logged.String(), "it changed while it was being removed") {
			t.Fatalf("log: %q, want the folder named as changed while it was being removed", logged.String())
		}
	}
	t.Run("a deletion", func(t *testing.T) {
		h := fakePerSitePHPHost(t)
		if err := writePerSitePHPService(context.Background(), perSitePHPFixtureRequest()); err != nil {
			t.Fatal(err)
		}
		fpm := removedBeforeItsRead(t, h)
		logged := captureAgentLog(t)
		var err error
		promptly(t, func() { _, err = removePerSitePHPService(12) })
		if err != nil {
			t.Fatalf("the deletion failed: %v", err)
		}
		if _, err := os.Lstat(h.unitFile()); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("the unit file is left: %v", err)
		}
		changedOnce(t, h, fpm, logged)
	})
	t.Run("an undo", func(t *testing.T) {
		h := fakePerSitePHPHost(t)
		h.proofFails = true
		fpm := removedBeforeItsRead(t, h)
		logged := captureAgentLog(t)
		var err error
		promptly(t, func() { err = writePerSitePHPService(context.Background(), perSitePHPFixtureRequest()) })
		var e *perSitePHPError
		if !errors.As(err, &e) || !e.Undone || strings.Contains(err.Error(), "socket folder") {
			t.Fatalf("error = %v, want the proof's failure, undone", err)
		}
		changedOnce(t, h, fpm, logged)
	})
}
