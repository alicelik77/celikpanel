//go:build linux

package sandboxbind

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// R3a third fix round (M6): the socket step's verified refusal exits with a
// status of its own, which the Agent reads from the unit's result
// (ExecStartPost's status=3); a step that could not check exits 1, so its
// start's failure stays "not started". Before this round both exited 1.
func TestTheSocketStepsRefusalHasItsOwnExitStatus(t *testing.T) {
	refusal := socketRefused("/run/celikphp/12/php.sock is not a socket")
	for _, c := range []struct {
		name string
		err  error
		want int
	}{
		{"a refusal", refusal, PHPSocketRefusedStatus},
		{"a wrapped refusal", fmt.Errorf("site 12: %w", refusal), PHPSocketRefusedStatus},
		{"a refusal in the account's folder", entryRefused("fpm/php.sock is a link"), PHPSocketRefusedStatus},
		{"a step that could not check", errors.New("systemctl show: exit status 1"), 1},
	} {
		if got := phpSocketLockStatus(c.err); got != c.want {
			t.Errorf("%s: status %d, want %d", c.name, got, c.want)
		}
	}
	// The status is none of the step's others: 0 (published), 1 (could not
	// check) and 2 (usage).
	if PHPSocketRefusedStatus < 3 {
		t.Fatalf("the refusal's status %d is one the step uses for something else", PHPSocketRefusedStatus)
	}
}

// R3a fourth fix round (minor 2): the step's own run, one case per class.
// Status 3 only for a refusal of what the service's socket folder holds or of
// a folder only root changes; a unit whose settings name no site account or
// no main process is no such refusal and exits 1 (the ordinary failed start,
// whose line points to the journal). Before this round it exited 3, and the
// administrator's line then said the socket folder held something else.
func TestTheSocketStepsExitStatusPerClass(t *testing.T) {
	for _, c := range []struct {
		name    string
		user    string
		mainPID int
		setup   func(t *testing.T, f socketFixture)
		want    int
	}{
		{"what the socket folder holds", "shop_example_com", os.Getpid(), func(t *testing.T, f socketFixture) {
			f.listen(t, PHPSocketName)
			if err := os.WriteFile(filepath.Join(f.folder, "fill"), []byte("x"), 0o600); err != nil {
				t.Fatal(err)
			}
		}, PHPSocketRefusedStatus},
		{"a folder only root changes", "shop_example_com", os.Getpid(), func(t *testing.T, f socketFixture) {
			f.listen(t, PHPSocketName)
			if err := os.Chmod(f.site, 0o777); err != nil {
				t.Fatal(err)
			}
		}, PHPSocketRefusedStatus},
		{"no main process", "shop_example_com", 0, func(t *testing.T, f socketFixture) { f.listen(t, PHPSocketName) }, 1},
		{"no site account", "root", os.Getpid(), func(t *testing.T, f socketFixture) { f.listen(t, PHPSocketName) }, 1},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := newSocketFixture(t)
			c.setup(t, f)
			lock := f.lock(f.me, c.mainPID)
			lock.Service = func(string) (string, int, error) { return c.user, c.mainPID, nil }
			err := lock.Lock(12)
			if err == nil {
				t.Fatal("the step did not fail")
			}
			if got := phpSocketLockStatus(err); got != c.want {
				t.Fatalf("status %d, want %d (%v)", got, c.want, err)
			}
			if _, refused := AsPHPSocketRefusal(err); refused != (c.want == PHPSocketRefusedStatus) {
				t.Fatalf("refusal %v for %v", refused, err)
			}
			if _, err := os.Lstat(f.published()); !os.IsNotExist(err) {
				t.Fatalf("a failed step left a published name: %v", err)
			}
		})
	}
}
