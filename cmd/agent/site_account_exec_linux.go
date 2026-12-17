//go:build linux

package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sys/unix"

	"github.com/alicelik/celikpanel/internal/sandboxbind"
	"github.com/alicelik/celikpanel/internal/sitesandbox"
)

// What the Agent runs with a site's account outside a unit (R4c3, 17
// December 2026; internal/sandboxbind/runassite.go, docs/SITE-SANDBOX.md
// §2.3): a database load, an application's install steps, mkdir/rm/mv in an
// app's folder, a service app's shell steps and a WordPress tool of a site in
// the earlier PHP form. Each one is started through siteAccountCommand: the
// Agent starts its own program under the sandbox helper's name with the
// run-as-site step, as root; the step makes the three roots mount points of
// their own in the server's namespace, shared in groups of their own, as the
// bind step does (the views' root only where a view or an account's folder
// is), empties them in a mount namespace of its own, changes to the account
// and becomes the command. A site's PHP or task that reads that process's
// /proc/<pid>/mountinfo finds no other site's folder, view or login there,
// neither one bound before the command started nor one bound while it runs.
//
// The program is the Agent's own running binary (/proc/self/exe), never a
// helper copy on disk: the step is always this Agent's own version, also
// during an update, after a return to an earlier release, or where the server
// owner keeps a helper copy of his own (D-031). An earlier helper does not
// know the step and answers it with its usage line and status 2, running
// nothing; this Agent never asks one.
//
// Agent'ın bir sitenin hesabıyla birim dışında başlattığı her komut kendi bağlama
// ad alanında, üç kök boşken çalışır.

// siteAccountHelperProgram is the program started as the helper: the
// Agent's own running binary.
var siteAccountHelperProgram = "/proc/self/exe"

// siteAccountCommand prepares argv[0] (an absolute path, or a name looked up
// in the Agent's PATH as exec.Command does) to run as account (uid, its
// primary group gid, no supplementary groups) in dir. The caller sets the
// environment, the input and the output as before. The Agent's death kills
// it (SIGKILL). With killGroup it runs in a process group of its own that is
// killed whole when ctx ends, and Wait gives up 5 seconds later. A lookup
// failure or a request that can never be a site's is the command's Err.
//
// R4c6 (17 December 2026): the step gives the command a scheduled task's view
// of the site (sitesandbox.TaskStepView): the account's own copy of the
// account files, which the Agent writes here first (as before a unit that
// binds them; a write that fails is a siteAccountRefusal and nothing starts),
// private /tmp and /var/tmp, the hidden paths and a /proc of its own. Each
// start carries a mark of its own (--mark): only the step's line with that
// mark is the step's refusal (siteAccountRefused); a command cannot print it,
// because the mark is no word of the command's and the step is root's until
// the command replaces it.
//
// R4c8 (17 December 2026): the step first joins a transient scope of its own
// in the site's slice, or a fixed one, with no IP network and no port
// (siteAccountScope, site_account_scope_linux.go). Every caller calls
// siteAccountEnd(cmd) once the command ended: nothing of the step is left.
func siteAccountCommand(ctx context.Context, account string, uid, gid int, dir string, argv []string, killGroup bool) *exec.Cmd {
	cmd := exec.CommandContext(ctx, siteAccountHelperProgram)
	cmd.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGKILL}
	if killGroup {
		cmd.SysProcAttr.Setpgid = true
		cmd.Cancel = func() error {
			if cmd.Process == nil {
				return os.ErrProcessDone
			}
			err := unix.Kill(-cmd.Process.Pid, unix.SIGKILL)
			if errors.Is(err, unix.ESRCH) {
				return os.ErrProcessDone
			}
			return err
		}
	}
	// R4c8: Wait gives up 5 seconds after the time ran out, and 5 seconds
	// after the command ended while a program it left behind still holds its
	// output open (siteAccountEnd then kills that program).
	cmd.WaitDelay = 5 * time.Second
	if len(argv) == 0 {
		cmd.Err = errors.New("empty command")
		return cmd
	}
	program := argv[0]
	if !strings.Contains(program, "/") {
		found, err := exec.LookPath(program)
		if err != nil {
			cmd.Err = err
			return cmd
		}
		program = found
	}
	if uid < 0 || gid < 0 || !filepath.IsAbs(program) {
		cmd.Err = errors.New("the command is not one a site's account runs")
		return cmd
	}
	mark, err := siteAccountMark()
	if err != nil {
		cmd.Err = err
		return cmd
	}
	// R4c8: the scope the step joins first (site_account_scope_linux.go); a
	// site whose limits should hold and cannot is refused here.
	scope, slice, denyPorts, err := siteAccountScope(account)
	if err != nil {
		cmd.Err = err
		return cmd
	}
	args, err := sandboxbind.RunAsSiteArgs(sandboxbind.RunAsSiteRequest{
		UID: uint32(uid), GID: uint32(gid), Account: account, Dir: dir, Program: filepath.Clean(program), Argv: argv, Mark: mark,
		Scope: scope, Slice: slice, DenyPorts: denyPorts,
	})
	if err != nil {
		cmd.Err = err
		return cmd
	}
	// The account's own copy of the account files, written (or confirmed)
	// as before a unit that binds them is rendered; the step refuses without
	// it, so a write that fails is said here as the step would say it.
	if prepare := sitesandbox.PrepareAccountView; prepare != nil {
		if err := prepare(account); err != nil {
			cmd.Err = newSiteAccountRefusal(fmt.Sprintf("the site account's own copy of the account files could not be written (%v), and the server's whole list is never shown instead. "+
				"The server's administrator looks with: sudo ls -la %s ; the account must have its line in /etc/passwd. %s",
				err, sitesandbox.AccountViewRoot, siteAccountAgain))
			return cmd
		}
	}
	cmd.Args = append([]string{sitesandbox.HelperName}, args...)
	return cmd
}

// siteAccountAgain is the step's own last sentence (runassite_linux.go).
const siteAccountAgain = "The operation can be started again from the panel once that is corrected."

// siteAccountMark is a start's mark: 16 random bytes in hex.
func siteAccountMark() (string, error) {
	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		return "", fmt.Errorf("a mark for the step: %w", err)
	}
	return hex.EncodeToString(raw), nil
}

// siteAccountRefused is the one place a run of siteAccountCommand's command
// is read as the step's refusal: the command's Err that is one (the Agent
// refused before the start), or the step's exit status 125 with its line
// marked with this start's mark in output (the step's standard error, alone
// or with the output). Anything else, the command's own 125 among it, is nil:
// the caller reads it as before.
func siteAccountRefused(cmd *exec.Cmd, err error, output string) *siteAccountRefusal {
	if err == nil || cmd == nil {
		return nil
	}
	if refusal, ok := siteAccountRefusalOf(err); ok {
		return refusal
	}
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != sandboxbind.RunAsSiteRefused {
		return nil
	}
	mark := ""
	for _, word := range cmd.Args {
		if value, ok := strings.CutPrefix(word, "--mark="); ok {
			mark = value
			break
		}
		if word == "--" {
			break
		}
	}
	if line, ok := sandboxbind.RunAsSiteRefusalLine(output, mark); ok && mark != "" {
		return newSiteAccountRefusal(line)
	}
	return nil
}
