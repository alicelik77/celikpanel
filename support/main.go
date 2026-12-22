// Command support receives problem reports about CelikPanel: a public form that needs no account, a
// private status page for each reporter, and one page (/desk) where the operator reads and answers.
//
// It is not part of the panel: nothing imports it, and no release archive carries it. It runs as an
// "uploaded program" of a CelikPanel server: it listens on 127.0.0.1 at the port in PORT, and the
// domain's web server passes every request to it. Pages, styles and fonts are inside the program.
//
//	app/bin/support   this program
//	app/data/         the reports and the program's own key (store.go); never served as files
//
// A missing or wrong setting closes only the part that needs it; the log and the desk name it
// (config.go). README.md has the settings, the limits and where the code came from.
//
// Log: the time, an outcome in fixed words and how often it has occurred since the start. Never a
// text, an e-mail address, a visitor's network address, a report number or a status key.
package main

import (
	"context"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"runtime/debug"
	"syscall"
	"time"
)

func main() {
	// The hosting panel stops the program at 512 MB; the collector works harder well before that.
	debug.SetMemoryLimit(320 << 20)

	events := newEventLog(os.Stderr)
	cfg, err := loadConfig(os.Getenv)
	if err != nil { // only a port nobody can listen on: the panel always gives a right one
		events.line("outcome=config_error " + err.Error())
		os.Exit(2)
	}
	srv, err := newServer(cfg, newSMTPMailer(cfg), events)
	if err != nil { // texts and pages are built in; the tests load the same ones
		events.line("outcome=config_error pages")
		os.Exit(2)
	}
	srv.start()

	ln, err := net.Listen("tcp", cfg.Listen)
	if err != nil {
		events.line("outcome=listen_error")
		os.Exit(1)
	}
	hs := newHTTPServer(srv.routes())

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { srv.background(ctx); close(done) }()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM, syscall.SIGINT)
	drained := make(chan struct{})
	go func() {
		defer close(drained)
		<-stop
		cancel()
		c, cancelShutdown := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancelShutdown()
		_ = hs.Shutdown(c)
	}()
	if err := hs.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
		events.line("outcome=serve_error")
		os.Exit(1)
	}
	<-drained
	// A hand-over to the mail server that has begun is finished, so that its result is recorded. The
	// panel waits 30 seconds before it ends the program.
	select {
	case <-done:
	case <-time.After(15 * time.Second):
	}
	events.line("outcome=stopped")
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
