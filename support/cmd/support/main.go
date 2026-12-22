// Command support is the support form as a program of its own; package support has what it does.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"runtime/debug"
	"syscall"

	"github.com/alicelik/celikpanel/support"
)

func main() {
	debug.SetMemoryLimit(support.MemoryLimit)
	cfg, err := support.Load(os.Getenv)
	if err != nil {
		stop(2, "outcome=config_error "+err.Error())
	}
	ln, err := support.Listen(cfg)
	if err != nil {
		stop(1, "outcome=listen_error "+err.Error())
	}
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer cancel()
	if err := support.Run(ctx, cfg, ln, os.Stderr); err != nil {
		stop(1, "outcome=not_running")
	}
}

func stop(code int, line string) {
	fmt.Fprintln(os.Stderr, line)
	os.Exit(code)
}
