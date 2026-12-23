package main

// The support form's process (package support), started by site alone. Before it takes a request it
// shuts itself off from everything it does not need (confine), above all from the folder with the
// signing key; where that is not possible it does not start, and the member service goes on.

import (
	"context"
	"errors"
	"flag"
	"io/fs"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"runtime/debug"
	"strconv"
	"syscall"

	"github.com/alicelik/celikpanel/support"
)

// formMemory is where this process, and it alone, is refused more memory and ends (RLIMIT_DATA). It
// counts what Go has set aside, about 70 MB more than what is in use, and the kernel lets the one step
// through that crosses it (64 MB as Go grows). The panel's limit ends the whole program at 512 MB.
// Measured with a flood of heavy pictures and one of sign-ins at once: the form 200 MB, the member service
// 215 MB (its own limit is in runServe), all together 407 MB at the highest.
const formMemory = 300 << 20

func runForm(args []string) int {
	fail := func(code int, err error) int { logLine("membership form: " + err.Error()); return code }
	flags := flag.NewFlagSet("form", flag.ContinueOnError)
	private := flags.String("private", "", "the member service's folder, which this process must not be able to open")
	listening := flags.Int("listening", 0, "the open socket to answer on: the limits are in place")
	if flags.Parse(args) != nil || flags.NArg() != 0 || !filepath.IsAbs(*private) {
		return exitSettings
	}
	config, err := support.Load(os.Getenv)
	if err != nil {
		return fail(exitSettings, err)
	}
	if config.Socket == "" {
		return fail(exitSettings, errors.New("no socket was named"))
	}
	if *listening == 0 {
		// Now, because afterwards no file's mode can be changed: folders that came back from a copy may
		// have any.
		for _, folder := range []string{config.DataDir, filepath.Join(config.DataDir, "reports")} {
			if err := os.Chmod(folder, 0o700); err != nil && !errors.Is(err, fs.ErrNotExist) {
				return fail(1, errors.New("the form's folder cannot be shut to others"))
			}
		}
		// Opened now, because afterwards no Unix socket can be made.
		listener, err := support.Listen(config)
		if err != nil {
			return fail(1, err)
		}
		defer listener.Close()
		socket, err := keepOpen(listener)
		if err != nil {
			return fail(1, err)
		}
		_, port, _ := net.SplitHostPort(config.SMTPAddr)
		mail, _ := strconv.ParseUint(port, 10, 16)
		err = confine(config.DataDir, mail, "form", "-private="+*private, "-listening="+strconv.Itoa(socket))
		return fail(exitNotConfined, errors.New("the form is closed: it cannot be shut off from the member service's files on this system: "+err.Error()))
	}
	// Seen, not assumed: the folder with the key is shut.
	for _, path := range []string{*private, filepath.Join(*private, "signing.key")} {
		if f, err := os.Open(path); !errors.Is(err, fs.ErrPermission) {
			if err == nil {
				_ = f.Close()
			}
			return fail(exitNotConfined, errors.New("the form is closed: the member service's files are not shut to it"))
		}
	}
	if !callsRefused() {
		return fail(exitNotConfined, errors.New("the form is closed: it could reach other programs on this system"))
	}
	debug.SetMemoryLimit(support.MemoryLimit)
	socket := os.NewFile(uintptr(*listening), "socket")
	listener, err := net.FileListener(socket)
	_ = socket.Close()
	if err != nil {
		return fail(1, err)
	}
	stop, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	logLine("membership form: shut off from the member service; answering")
	if err := support.Run(stop, config, listener, os.Stderr); err != nil {
		return fail(1, errors.New("the form does not run"))
	}
	return 0
}
