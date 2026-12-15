package main

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/fileaccess"
	"github.com/alicelik/celikpanel/internal/transport"
)

// The real-system check of 14 December 2026 (F6 part 2): with an SSH
// configuration sshd -t refuses, the change was refused in words, but
// usermod had already given the account the no-login shell and it was not
// put back, so SFTP and SSH were broken while both pages said "Access is
// open". A refused change now leaves the account's shell, lock, command-line
// tools and drop-in exactly as they were, in both directions, and the state
// answer names the refusal for the administrator's page.

// trackLocks follows usermod -L and -U on the fake host (the fake keeps the
// shell and the group, not the lock).
func trackLocks(t *testing.T) map[string]bool {
	t.Helper()
	locked := map[string]bool{}
	run := fileAccessRun
	t.Cleanup(func() { fileAccessRun = run })
	fileAccessRun = func(ctx context.Context, stdin []byte, name string, args ...string) ([]byte, error) {
		out, err := run(ctx, stdin, name, args...)
		if err == nil && name == "usermod" && len(args) == 2 {
			switch args[0] {
			case "-L":
				locked[args[1]] = true
			case "-U":
				delete(locked, args[1])
			}
		}
		return out, err
	}
	return locked
}

// refusedAsBefore applies a change while sshd -t refuses every configuration
// and checks that nothing of the account changed.
func refusedAsBefore(t *testing.T, fake *fileAccessViewFake, locked map[string]bool, restricts bool, request transport.ApplyFileAccessRequest) {
	t.Helper()
	host := fake.host
	shell := host.accounts["example_com"].Shell
	dropIn, hadDropIn := host.files[fileaccess.SSHDropInPath]
	jail := fake.jailHere[exampleRoot]
	root := fake.roots[exampleRoot]
	host.sshdTest = errors.New("Bad configuration option: F6BrokenDirective")
	response := fileAccessApply(t, request)
	host.sshdTest = nil
	if response.Applied || response.Refusal != transport.FileAccessRefusedSSHDRejected {
		t.Fatalf("response %+v", response)
	}
	if got := host.accounts["example_com"].Shell; got != shell {
		t.Errorf("the login shell is %s, it was %s", got, shell)
	}
	if locked["example_com"] {
		t.Error("the account stays locked")
	}
	if got, has := host.files[fileaccess.SSHDropInPath]; got != dropIn || has != hadDropIn {
		t.Errorf("the drop-in changed:\n%s", got)
	}
	if fake.jailHere[exampleRoot] != jail {
		t.Errorf("the command-line tools in the root: %v, they were %v", fake.jailHere[exampleRoot], jail)
	}
	if fake.roots[exampleRoot] != root {
		t.Errorf("the account's root: %v, it was %v", fake.roots[exampleRoot], root)
	}
	if restricts != strings.Contains(response.Detail, "login shells and passwords are as they were") {
		t.Errorf("detail %q", response.Detail)
	}
	if response.State.Account.LastRefused != transport.FileAccessRefusedSSHDRejected {
		t.Errorf("the state does not name the refusal: %+v", response.State.Account)
	}
}

func TestARefusedClosingLeavesTheAccountAsItWas(t *testing.T) {
	fake := installFileAccessViewFake(t)
	locked := trackLocks(t)
	if r := fileAccessApply(t, transport.ApplyFileAccessRequest{Site: exampleSite, Enabled: true, SSH: true, Password: "a long secret"}); !r.Applied {
		t.Fatalf("open: %+v", r)
	}
	if fake.host.accounts["example_com"].Shell != fileaccess.JailShell {
		t.Fatalf("shell %s", fake.host.accounts["example_com"].Shell)
	}
	// The command line off (the lab's case), then access off (the lock too).
	refusedAsBefore(t, fake, locked, true, transport.ApplyFileAccessRequest{Site: exampleSite, Enabled: true, SSH: false})
	refusedAsBefore(t, fake, locked, true, transport.ApplyFileAccessRequest{Site: exampleSite, Enabled: false})
	if fake.host.index("usermod -L example_com") < 0 || fake.host.index("usermod -U example_com") < 0 {
		t.Fatalf("the lock was not made and put back: %v", fake.host.commands)
	}
	// A change that goes through clears the note.
	if r := fileAccessApply(t, transport.ApplyFileAccessRequest{Site: exampleSite, Enabled: true, SSH: false}); !r.Applied || r.State.Account.LastRefused != "" {
		t.Fatalf("after a change that went through: %+v", r)
	}
}

func TestARefusedOpeningLeavesTheAccountAsItWas(t *testing.T) {
	fake := installFileAccessViewFake(t)
	locked := trackLocks(t)
	// Access off: the account's shell is a real shell, nothing of the root.
	refusedAsBefore(t, fake, locked, true, transport.ApplyFileAccessRequest{Site: exampleSite, Enabled: true, Password: "a long secret"})
	if r := fileAccessApply(t, transport.ApplyFileAccessRequest{Site: exampleSite, Enabled: true, Password: "a long secret"}); !r.Applied {
		t.Fatalf("open: %+v", r)
	}
	// SFTP only, then the command line: its tools made in the root are
	// taken away again.
	refusedAsBefore(t, fake, locked, false, transport.ApplyFileAccessRequest{Site: exampleSite, Enabled: true, SSH: true})
	if fake.host.index("remove-jail "+exampleRoot) < 0 {
		t.Fatalf("the new command-line tools were not taken away: %v", fake.host.commands)
	}
}
