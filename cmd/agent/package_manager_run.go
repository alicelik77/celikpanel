package main

import (
	"context"
	"path/filepath"
	"strings"
)

// A running package manager is never stopped by the panel's own clock
// (25 December 2026: on a slow server a lease renewal stayed unanswered for
// 15 s, the worker was stopped, its dpkg was killed in the middle of an
// install, and the owner's next try met "dpkg was interrupted").
//
// A command that changes packages or their lists therefore runs outside the
// operation's context: a lease that ends, a cancellation, a deadline and a
// caller that gave up do not reach it. They are recorded as before, no
// further command of the operation starts, and when the package manager has
// ended by itself the operation ends with its recorded reason; the Panel
// finds that result and goes on from it (settleAbandonedServiceOperation). A
// cancelled operation starts no new package run. Read-only calls (a
// simulation, a query) change nothing and keep their limits.
//
// Çalışan paket yöneticisi panelin kendi saatiyle asla durdurulmaz; kira ya
// da süre dolarsa kaydedilir, yeni komut başlamaz, paket işlemi kendisi biter
// ve sonucu sonradan bulunur. Salt-okur çağrılar sınırlarını korur.

// aptReadOnlyFlags make apt-get and apt print what they would do.
var aptReadOnlyFlags = map[string]bool{
	"-s": true, "--simulate": true, "--just-print": true, "--dry-run": true,
	"--recon": true, "--no-act": true, "--print-uris": true,
	"-v": true, "--version": true, "-h": true, "--help": true,
}

var aptReadOnlyVerbs = map[string]bool{
	"check": true, "indextargets": true, "changelog": true, "list": true,
	"show": true, "search": true, "policy": true, "depends": true,
	"rdepends": true, "madison": true,
}

// aptOptionsWithValue take the next argument as their value.
var aptOptionsWithValue = map[string]bool{
	"-o": true, "--option": true, "-c": true, "--config-file": true,
	"-t": true, "--target-release": true, "--default-release": true,
	"-a": true, "--host-architecture": true, "-P": true, "--build-profiles": true,
}

var dpkgChangingActions = map[string]bool{
	"-i": true, "--install": true, "--unpack": true, "--configure": true,
	"--triggers-only": true, "-r": true, "--remove": true, "-P": true,
	"--purge": true, "--set-selections": true, "--clear-selections": true,
	"--update-avail": true, "--merge-avail": true, "--clear-avail": true,
	"--add-architecture": true, "--remove-architecture": true,
}

var dnfChangingVerbs = map[string]bool{
	"install": true, "reinstall": true, "upgrade": true, "update": true,
	"upgrade-minimal": true, "downgrade": true, "remove": true, "erase": true,
	"autoremove": true, "swap": true, "distro-sync": true, "group": true,
	"module": true, "makecache": true,
}

// changesPackages reports whether the command is a package manager changing
// packages or their lists. An apt or pacman form it does not know counts as
// changing, so a new call is protected before anyone classifies it.
func changesPackages(name string, args []string) bool {
	switch filepath.Base(strings.TrimSpace(name)) {
	case "apt-get", "apt":
		verb := ""
		for i := 0; i < len(args); i++ {
			arg := args[i]
			if aptReadOnlyFlags[arg] {
				return false
			}
			if aptOptionsWithValue[arg] {
				i++
				continue
			}
			if verb == "" && !strings.HasPrefix(arg, "-") {
				verb = arg
			}
		}
		return verb != "" && !aptReadOnlyVerbs[verb]
	case "dpkg":
		for _, arg := range args {
			if dpkgChangingActions[arg] {
				return true
			}
		}
		return false
	case "dpkg-reconfigure":
		return true
	case "pacman":
		return pacmanChangesPackages(args)
	case "dnf", "dnf5", "yum", "microdnf":
		changing := false
		for _, arg := range args {
			if arg == "--assumeno" {
				return false
			}
			changing = changing || dnfChangingVerbs[arg]
		}
		return changing
	}
	return false
}

// pacmanChangesPackages reads pacman's operation and its modifiers: -Q, -T, a
// plain -F, and -S with search, info, list, groups or print change nothing.
func pacmanChangesPackages(args []string) bool {
	operation, refresh, reads := byte(0), false, false
	long := map[string]byte{
		"--sync": 'S', "--upgrade": 'U', "--remove": 'R', "--database": 'D',
		"--query": 'Q', "--deptest": 'T', "--files": 'F',
	}
	for _, arg := range args {
		if arg == "--" {
			break
		}
		switch {
		case long[arg] != 0:
			operation = long[arg]
		case arg == "--print" || arg == "--help" || arg == "--version" || arg == "-V" || arg == "-h":
			return false
		case arg == "--search" || arg == "--info" || arg == "--list" || arg == "--groups":
			reads = true
		case arg == "--refresh":
			refresh = true
		case strings.HasPrefix(arg, "-") && !strings.HasPrefix(arg, "--"):
			for _, letter := range []byte(arg[1:]) {
				switch letter {
				case 'S', 'U', 'R', 'D', 'Q', 'T', 'F':
					operation = letter
				case 'y':
					refresh = true
				case 'p':
					// --print of a transaction; -Qp only names a file.
					return false
				case 's', 'i', 'l', 'g':
					// For -R these mean recursive and cascade forms.
					reads = true
				}
			}
		}
	}
	switch operation {
	case 'S':
		return refresh || !reads
	case 'U', 'R', 'D':
		return true
	case 'F':
		return refresh
	}
	return false
}

// uninterruptedPackageRunContext is the context a package change runs on: the
// operation's values and its durable worker record, without its cancellation
// and deadline. The worker may still be recorded when the operation began to
// end between the check in execute and the start of the process.
func uninterruptedPackageRunContext(ctx context.Context) context.Context {
	run := context.WithoutCancel(ctx)
	tracker, _ := ctx.Value(serviceMutationExecutionTrackerKey{}).(*serviceMutationExecutionTracker)
	if tracker == nil {
		return run
	}
	kept := *tracker
	kept.allowCancellingRecovery = true
	kept.neverStop = true
	return context.WithValue(run, serviceMutationExecutionTrackerKey{}, &kept)
}
