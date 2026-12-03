//go:build linux

package sandboxbind

import (
	"errors"
	"fmt"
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
