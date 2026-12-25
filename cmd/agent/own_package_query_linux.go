//go:build linux

package main

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// The Agent's own package queries (25 December 2026). To show versions,
// waiting updates and what an installation would bring, the Agent runs
// apt-get -s, apt-cache and apt-config; the last two start "dpkg
// --print-foreign-architectures". The busy check below counts by process name,
// so such a query, which changes nothing and holds no package lock, refused the
// owner's installation as "the package manager is busy".
//
// Only the admission of a new operation asks whether a counted process is one
// of these. It is one only when its chain of parents leads to this very Agent
// process and the command the Agent started there is one of the fixed read-only
// forms. Anything else, and every question without a definite answer, counts as
// before; the package locks count as before in every case. The checks of an
// update, of a recovery and of an interrupted operation do not use this.
//
// Ajanın kendi salt-okur paket sorguları yalnız yeni işlemin kabulünde, süreç
// soyu ve komutuyla tanınır; belirsiz olan eskisi gibi sayılır.

// packageQueryParentLimit bounds the walk; a query's child is one or two steps
// below the Agent.
const packageQueryParentLimit = 8

// linuxOwnReadOnlyPackageQuery reports that the counted process name is such a
// query of the process self, or that it has ended since it was listed.
func linuxOwnReadOnlyPackageQuery(procRoot, name string, self int) bool {
	current := name
	for step := 0; step < packageQueryParentLimit; step++ {
		parent, err := linuxProcessParent(procRoot, current)
		if err != nil {
			return current == name && linuxProcessEnded(filepath.Join(procRoot, name), err)
		}
		if parent == self {
			return linuxReadOnlyPackageCommand(procRoot, current)
		}
		if parent <= 1 {
			return false
		}
		current = strconv.Itoa(parent)
	}
	return false
}

func linuxProcessParent(procRoot, name string) (int, error) {
	raw, err := linuxProcReadFile(filepath.Join(procRoot, name, "status"))
	if err != nil {
		return 0, err
	}
	for _, line := range strings.Split(string(raw), "\n") {
		if value, ok := strings.CutPrefix(line, "PPid:"); ok {
			return strconv.Atoi(strings.TrimSpace(value))
		}
	}
	return 0, errors.New("process status has no parent")
}

func linuxReadOnlyPackageCommand(procRoot, name string) bool {
	raw, err := linuxProcReadFile(filepath.Join(procRoot, name, "cmdline"))
	if err != nil || len(raw) == 0 || raw[len(raw)-1] != 0 {
		return false
	}
	return readOnlyPackageCommand(strings.Split(string(raw[:len(raw)-1]), "\x00"))
}

// readOnlyPackageCommand is the closed set of read-only forms the Agent itself
// uses, by the command and its first argument.
func readOnlyPackageCommand(argv []string) bool {
	if len(argv) < 2 {
		return false
	}
	switch filepath.Base(argv[0]) {
	case "apt-get":
		return argv[1] == "-s"
	case "apt-cache":
		return argv[1] == "policy" || argv[1] == "show" || argv[1] == "search"
	case "apt-config":
		return argv[1] == "dump"
	case "pacman":
		return strings.HasPrefix(argv[1], "-Q")
	}
	return false
}

func realPackageManagerAdmissionBusy() (bool, error) {
	self := os.Getpid()
	return packageManagerBusyExcept(func(name string) bool {
		return linuxOwnReadOnlyPackageQuery("/proc", name, self)
	})
}
