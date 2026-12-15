//go:build linux

package main

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
)

// passwordCheckClientCommand is the MariaDB client of a password check as it
// is started: as the panel's own service account (its uid and primary group,
// no supplementary groups), in "/", with the minimal environment plus env
// (the password in MYSQL_PWD and nowhere else), in a process group of its
// own that is killed when ctx ends or the Agent dies. It never runs as a
// hosting account or "nobody": a process of such an account could read the
// client's environment while it runs.
//
// Parola denetiminin MariaDB istemcisi panelin kendi hizmet hesabıyla, ek
// grupsuz, en küçük ortamla çalışır; asla bir barındırma hesabıyla değil.
func passwordCheckClientCommand(ctx context.Context, account passwordCheckAccount, argv []string, env []string, stdin io.Reader, out io.Writer) *exec.Cmd {
	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
	cmd.Dir = "/"
	cmd.Env = append([]string{
		"PATH=/usr/local/bin:/usr/bin:/bin", "HOME=" + account.Home, "USER=" + account.Name,
		"LOGNAME=" + account.Name, "LANG=C.UTF-8", "LC_ALL=C.UTF-8",
	}, env...)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setpgid:    true,
		Credential: &syscall.Credential{Uid: account.UID, Gid: account.GID, Groups: []uint32{}},
		Pdeathsig:  syscall.SIGKILL,
	}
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
	cmd.WaitDelay = 2 * time.Second
	cmd.Stdin = stdin
	cmd.Stdout, cmd.Stderr = out, out
	return cmd
}

// runPasswordCheckClient runs the client and returns the first 64 KiB of its
// combined output (the error comes first). A test replaces it.
var runPasswordCheckClient = func(ctx context.Context, account passwordCheckAccount, argv []string, env []string, stdin io.Reader) (string, error) {
	if len(argv) == 0 {
		return "", errors.New("empty command")
	}
	if account.UID == 0 || account.UID >= 1000 || account.GID == 0 {
		return "", errors.New("the password check never runs as root or as a hosting account")
	}
	out := &limitedBuffer{left: 64 << 10}
	err := passwordCheckClientCommand(ctx, account, argv, env, stdin, out).Run()
	text := strings.TrimSpace(out.buffer.String())
	if ctx.Err() != nil {
		return text, errors.New("it did not finish in time")
	}
	return text, err
}
