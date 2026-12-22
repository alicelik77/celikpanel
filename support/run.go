// Package support receives problem reports about CelikPanel: a public form that needs no account, a
// private status page for each reporter, and one page (the desk) where the operator reads and answers.
//
// It is not part of the panel: nothing of the panel imports it, it imports nothing of the panel, and no
// release archive carries it. It is a program of its own (cmd/support), and another program can start it
// too, as a process of its own: Load reads the settings, Listen opens the socket or the port, Run serves
// until its context ends. Pages, styles and fonts are inside. Everything it keeps is in one folder of its
// own (store.go).
//
// A missing or wrong setting closes only the part that needs it; the log and the desk name it
// (config.go). README.md has the settings, the limits and where the code came from.
//
// Log: the time, an outcome in fixed words and how often it has occurred since the start. Never a
// text, an e-mail address, a visitor's network address, a report number or a status key.
package support

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"syscall"
	"time"
)

// MemoryLimit is what the process of this program sets with debug.SetMemoryLimit: the collector works
// harder well before the 300 MB at which the system would stop it.
const MemoryLimit = 200 << 20

// Listen opens the Unix socket of the settings, or else the port. The socket is for this account alone;
// keep it in a folder that only this account can enter.
func Listen(cfg Config) (net.Listener, error) {
	if cfg.Socket == "" {
		return net.Listen("tcp", cfg.Listen)
	}
	if fi, err := os.Lstat(cfg.Socket); err == nil {
		if fi.Mode()&fs.ModeSocket == 0 {
			return nil, errors.New("something else stands where the socket belongs")
		}
		// Left over from a program that was ended hard: nobody answers on it.
		conn, err := net.DialTimeout("unix", cfg.Socket, time.Second)
		if err == nil {
			_ = conn.Close()
		}
		if !errors.Is(err, syscall.ECONNREFUSED) {
			return nil, errors.New("another program uses the socket")
		}
		if err := os.Remove(cfg.Socket); err != nil {
			return nil, err
		}
	}
	ln, err := net.Listen("unix", cfg.Socket)
	if err != nil {
		return nil, err
	}
	if err := os.Chmod(cfg.Socket, 0o600); err != nil {
		_ = ln.Close()
		return nil, err
	}
	return ln, nil
}

// Run serves on ln until ctx ends, then finishes what has begun (at most 25 seconds) and gives nil. Its
// log lines go to logTo. It takes ln over and closes it.
func Run(ctx context.Context, cfg Config, ln net.Listener, logTo io.Writer) error {
	return run(ctx, cfg, ln, newSMTPMailer(cfg), newEventLog(logTo))
}

func run(ctx context.Context, cfg Config, ln net.Listener, m mailer, events *eventLog) error {
	srv, err := newServer(cfg, m, events)
	if err != nil { // texts and pages are built in; the tests load the same ones
		_ = ln.Close()
		return err
	}
	srv.start()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	done := make(chan struct{})
	go func() { srv.background(ctx); close(done) }()

	hs := newHTTPServer(srv.routes())
	drained := make(chan struct{})
	go func() {
		defer close(drained)
		<-ctx.Done()
		c, cancelShutdown := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancelShutdown()
		_ = hs.Shutdown(c)
	}()
	if err := hs.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
		events.line("outcome=serve_error")
		return err
	}
	<-drained
	// A hand-over to the mail server that has begun is finished, so that its result is recorded.
	select {
	case <-done:
	case <-time.After(15 * time.Second):
	}
	events.line("outcome=stopped")
	return nil
}

func newHTTPServer(h http.Handler) *http.Server {
	return &http.Server{
		Handler:           h,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       60 * time.Second, // three pictures; the web server in front collects them first
		WriteTimeout:      2 * time.Minute,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    16 << 10,
		// The server's own error lines can name a visitor's address: they are not written.
		ErrorLog: log.New(io.Discard, "", 0),
	}
}
