package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
)

// Where the two private files of one WireGuard apply live: the copy of the
// configuration `wg-quick strip` reads, and the stripped configuration
// `wg syncconf` reads. Both hold the interface's private key.
//
// They were in /tmp until 25 December 2026. Ubuntu 26.04 runs both tools under
// AppArmor profiles whose only rule for a configuration is /etc/wireguard and
// what is below it, so there every change of the VPN's users was refused
// before it began (the kernel log: apparmor="DENIED" profile="wg-quick",
// /tmp/celikpanel-wg-strip-*/wg0.conf). The system's profiles are the
// distribution's and are never changed: the files go where the tools may read
// them, in one folder of CelikPanel's own, mode 0700, below the folder that is
// already 0700.
//
// The folder has one fixed name and exists only while an apply runs (the
// Agent's mutation ledger lets one run at a time). What a crash left is removed
// by the next VPN setup, change of users, startup recovery or removal. Its name
// does not begin like a stage (".wg0.conf.tmp-"), so the scan of recovery
// stages never sees it, and the VPN rules guard reads only wg0.conf. Only the
// two files named here are ever removed; a file someone else put into the
// folder is kept, and the folder with it.
const (
	wgApplyDirName      = ".celikpanel-wg-apply"
	wgApplyStrippedName = "stripped.conf"
)

func wgApplyDir() string { return filepath.Join(wgConfDir, wgApplyDirName) }

// wgApplySourcePath must be "<interface>.conf": wg-quick reads the interface's
// name from the file's.
func wgApplySourcePath() string { return filepath.Join(wgApplyDir(), wgIface+".conf") }

func wgApplyStrippedPath() string { return filepath.Join(wgApplyDir(), wgApplyStrippedName) }

// removeWireGuardApplyDirectory removes CelikPanel's two files and then the
// folder, if nothing else is in it. An error means one of the two files, or
// something that is not CelikPanel's folder, is still there.
func removeWireGuardApplyDirectory() error {
	directory := wgApplyDir()
	info, err := os.Lstat(directory)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("inspect the VPN's working folder: %w", err)
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		return fmt.Errorf("%s is not a folder CelikPanel made; it was left as it is", directory)
	}
	for _, path := range []string{wgApplySourcePath(), wgApplyStrippedPath()} {
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("remove a file of the VPN's working folder: %w", err)
		}
	}
	if err := os.Remove(directory); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Printf("VPN: %s was kept, it holds something CelikPanel did not put there", directory)
	}
	return nil
}

// cleanWireGuardApplyDirectory is the removal where nothing depends on it:
// what cannot be removed is logged, and the next apply says it.
func cleanWireGuardApplyDirectory() {
	if err := removeWireGuardApplyDirectory(); err != nil {
		log.Printf("VPN: leftovers of an earlier run were not removed: %v", err)
	}
}

// makeWireGuardApplyDirectory begins an apply: the leftovers go and the folder
// is made anew. A folder that stayed because of someone else's file is used
// only while it is root's with mode 0700.
func makeWireGuardApplyDirectory() error {
	if err := removeWireGuardApplyDirectory(); err != nil {
		return err
	}
	err := os.Mkdir(wgApplyDir(), 0o700)
	if errors.Is(err, os.ErrExist) {
		return validateVPNDirectory(wgApplyDir())
	}
	return err
}

// writeWireGuardApplyFile creates one of the two files, mode 0600; it never
// opens a file that is already there.
func writeWireGuardApplyFile(path string, content []byte) error {
	file, err := openPrivateExclusive(path)
	if err != nil {
		return err
	}
	if _, err := file.Write(content); err != nil {
		_ = file.Close()
		return err
	}
	return file.Close()
}
