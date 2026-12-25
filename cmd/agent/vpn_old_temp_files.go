package main

import (
	"log"
	"os"
	"path/filepath"
	"regexp"
	"syscall"
	"time"
)

// Up to v0.1.0-beta.10 a WireGuard change kept its two private files in /tmp:
// the folder celikpanel-wg-strip-<number> with wg0.conf in it, and the file
// celikpanel-wg-<number>.conf (vpn_apply_directory.go has today's place). A
// change that was cut off there left them, with the interface's private key in
// them. The Agent removes them at its start; no release after that one makes
// such a name.
const oldWireGuardTempDir = "/tmp"

// The numbers are those of os.MkdirTemp and os.CreateTemp: a 32-bit number in
// decimal digits.
var (
	oldWireGuardStripDirName = regexp.MustCompile(`^celikpanel-wg-strip-(0|[1-9][0-9]{0,9})$`)
	oldWireGuardConfName     = regexp.MustCompile(`^celikpanel-wg-(0|[1-9][0-9]{0,9})\.conf$`)
)

// oldWireGuardLeftover: the Agent's own, private (nobody else could have put it
// there or changed it) and from before this start.
func oldWireGuardLeftover(path string, mode os.FileMode, started time.Time) bool {
	info, err := os.Lstat(path)
	if err != nil || info.Mode() != mode || !info.ModTime().Before(started) {
		return false
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	return ok && int(stat.Uid) == os.Geteuid() && (mode.IsDir() || stat.Nlink == 1)
}

// removeOldWireGuardTempFiles removes exactly those leftovers from directory
// and says in the log how many. Anything that differs in name, owner, kind,
// rights or age stays, and so does a folder that holds more than wg0.conf.
func removeOldWireGuardTempFiles(directory string, started time.Time) int {
	entries, err := os.ReadDir(directory)
	if err != nil {
		log.Printf("VPN: %s could not be read for the leftovers of an earlier release: %v", directory, err)
		return 0
	}
	removed := 0
	remove := func(path string) bool {
		if err := os.Remove(path); err != nil {
			log.Printf("VPN: a leftover of an earlier release was not removed: %v", err)
			return false
		}
		return true
	}
	for _, entry := range entries {
		path := filepath.Join(directory, entry.Name())
		switch {
		case oldWireGuardConfName.MatchString(entry.Name()):
			if oldWireGuardLeftover(path, 0o600, started) && remove(path) {
				removed++
			}
		case oldWireGuardStripDirName.MatchString(entry.Name()):
			if !oldWireGuardLeftover(path, os.ModeDir|0o700, started) {
				continue
			}
			inside, err := os.ReadDir(path)
			source := filepath.Join(path, wgIface+".conf")
			if err != nil || len(inside) > 1 || (len(inside) == 1 &&
				(inside[0].Name() != wgIface+".conf" || !oldWireGuardLeftover(source, 0o600, started) || !remove(source))) {
				continue
			}
			if remove(path) {
				removed++
			}
		}
	}
	if removed > 0 {
		log.Printf("VPN: removed %d temporary WireGuard file(s) an earlier release left in %s", removed, directory)
	}
	return removed
}
