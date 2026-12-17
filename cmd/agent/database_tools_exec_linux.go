//go:build linux

package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"os/user"
	"strconv"
	"strings"
	"syscall"
)

// runDatabaseClientAsSiteUser runs a database client as the site's own
// account (its uid and primary group, no supplementary groups), with a
// minimal environment plus env, reading stdin. The client never runs as
// root: a file it reads belongs to the customer (alpha.128, G7). It returns
// the first 64 KiB of the combined output (the error comes first).
//
// Veritabanı istemcisini sitenin kendi hesabıyla çalıştırır; asla root değil.
var runDatabaseClientAsSiteUser = func(ctx context.Context, username string, argv []string, env []string, stdin io.Reader) (string, error) {
	if len(argv) == 0 {
		return "", errors.New("empty command")
	}
	account, err := user.Lookup(username)
	if err != nil {
		return "", fmt.Errorf("the site user %s was not found", username)
	}
	uid, err := strconv.Atoi(account.Uid)
	if err != nil || uid < 1000 {
		return "", errors.New("the site user is not a hosting account")
	}
	gid, err := strconv.Atoi(account.Gid)
	if err != nil || gid < 1 {
		return "", errors.New("the site user's group is not valid")
	}
	// R4c3: in a mount namespace of its own whose table names no other
	// site (site_account_exec_linux.go); the process group, its kill and the
	// parent-death signal as before.
	cmd := siteAccountCommand(ctx, username, uid, gid, "/", argv, true)
	cmd.Env = databaseClientEnv(username, account.HomeDir, env)
	cmd.Stdin = stdin
	out := &limitedBuffer{left: 64 << 10}
	cmd.Stdout, cmd.Stderr = out, out
	// 17 December 2026: in a site's slice, its counters before and after the
	// run tell a client the site's own memory limit stopped
	// (database_client_memory.go).
	_, slice := siteAccountScopeWords(cmd)
	siteID, inSlice := databaseClientSiteSlice(slice)
	var before siteToolSliceCounters
	if inSlice {
		before = siteToolCounters(siteID)
	}
	err = cmd.Run()
	after := before
	if inSlice && err != nil {
		after = siteToolCounters(siteID)
	}
	// R4c8: nothing of the step is left (its scope ended, siteAccountEnd).
	siteAccountEnd(cmd)
	text := strings.TrimSpace(out.buffer.String())
	// R4c6: a refused step ran nothing; its line is the server
	// administrator's, never the client's output.
	if refusal := siteAccountRefused(cmd, err, text); refusal != nil {
		return "", refusal
	}
	if ctx.Err() != nil {
		return text, errors.New("it did not finish in time")
	}
	return text, databaseClientEnd(err, databaseClientKilled(err), siteID, before, after)
}

// databaseClientKilled reports whether the client ended by SIGKILL (the
// kernel's out-of-memory kill is one; so is any other).
func databaseClientKilled(err error) bool {
	var exit *exec.ExitError
	if !errors.As(err, &exit) {
		return false
	}
	status, ok := exit.Sys().(syscall.WaitStatus)
	return ok && status.Signaled() && status.Signal() == syscall.SIGKILL
}

// databaseClientNoProgram is what every database client's environment ends
// with, whatever the caller gave (R4c8, 17 December 2026; the later of two
// equal names wins). A loaded file is the customer's: its "\e" line (edit,
// which MariaDB's --sandbox still allows) writes the statement to a
// temporary file and starts $EDITOR, else $VISUAL, else vi, which then reads
// the rest of the file as keystrokes, so a ":!" line ran the customer's
// command. TMPDIR names a folder that cannot exist, so the client cannot make
// that file and starts nothing (measured with Debian 13's client 11.8.9:
// "Can't create/write to file '/nonexistent/sql...'"); EDITOR and VISUAL are
// a program that does nothing, should a client start one anyway. Measured
// for every command the client's help lists (R4c8 hand-back): in batch mode
// it starts no pager, even with PAGER set and after "\P"; "\!", "source",
// "tee" and "pager <program>" are refused by --sandbox; it reads no option
// file (--no-defaults) and writes no history. One command still reaches
// outside: "connect <db> <host>" opens a connection to port 3306 of any host
// the file names; where the server holds a site's limits the step's scope has
// no IP network (site_account_scope_linux.go).
//
// Yüklenen dosya veridir: istemcinin ortamı düzenleyici başlatamaz, geçici
// dosya yazamaz.
var databaseClientNoProgram = []string{"TMPDIR=/nonexistent", "EDITOR=/bin/false", "VISUAL=/bin/false"}

// databaseClientEnv is a database client's whole environment: the account's
// minimal one, the caller's (the password), then databaseClientNoProgram,
// which a caller's word of the same name never overrides (a word of the
// same name is left out).
func databaseClientEnv(username, home string, env []string) []string {
	out := []string{
		"PATH=/usr/local/bin:/usr/bin:/bin", "HOME=" + home, "USER=" + username,
		"LOGNAME=" + username, "LANG=C.UTF-8", "LC_ALL=C.UTF-8",
	}
	for _, e := range env {
		if name, _, _ := strings.Cut(e, "="); !databaseClientFixedName(name) {
			out = append(out, e)
		}
	}
	return append(out, databaseClientNoProgram...)
}

// databaseClientFixedName reports whether name is one databaseClientNoProgram
// sets.
func databaseClientFixedName(name string) bool {
	for _, e := range databaseClientNoProgram {
		if fixed, _, _ := strings.Cut(e, "="); fixed == name {
			return true
		}
	}
	return false
}
