//go:build linux

package main

import (
	"context"
	"errors"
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
// in the Agent's PATH as exec.Command does) to run as uid with its primary
// group gid and no supplementary groups, in dir. The caller sets the
// environment, the input and the output as before. The Agent's death kills
// it (SIGKILL). With killGroup it runs in a process group of its own that is
// killed whole when ctx ends, and Wait gives up 5 seconds later. A lookup
// failure or a request that can never be a site's is the command's Err.
func siteAccountCommand(ctx context.Context, uid, gid int, dir string, argv []string, killGroup bool) *exec.Cmd {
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
		cmd.WaitDelay = 5 * time.Second
	}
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
	args, err := sandboxbind.RunAsSiteArgs(sandboxbind.RunAsSiteRequest{
		UID: uint32(uid), GID: uint32(gid), Dir: dir, Program: filepath.Clean(program), Argv: argv,
	})
	if err != nil {
		cmd.Err = err
		return cmd
	}
	cmd.Args = append([]string{sitesandbox.HelperName}, args...)
	return cmd
}
