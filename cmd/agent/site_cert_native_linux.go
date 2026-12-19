//go:build linux

package main

import (
	"errors"
	"path/filepath"

	"golang.org/x/sys/unix"
)

// publishNativeSiteDeployHook writes the deploy hook content root-owned 0755
// into certbot's own renewal-hooks/deploy directory, only when no file of
// that name exists (an owner's file is never replaced), or, with replace,
// over CelikPanel's own text for the other web server (the caller read it
// as such under certbot's lock, A1b).
func publishNativeSiteDeployHook(content string, replace bool) error {
	dir := filepath.Dir(nativeSiteHookPath)
	if err := ensureRootOwnedPanelCertHookDirectory(dir); err != nil {
		return err
	}
	if replace {
		return publishPanelCertDeployHookMode(dir, filepath.Base(nativeSiteHookPath), []byte(content), 0, 0, false)
	}
	err := publishPanelCertDeployHookAbsent(dir, filepath.Base(nativeSiteHookPath), []byte(content))
	if errors.Is(err, unix.EEXIST) {
		return nil
	}
	return err
}
