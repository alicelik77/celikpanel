//go:build linux

package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"

	"golang.org/x/sys/unix"
)

// publishNativeSiteDeployHook writes the deploy hook content root-owned 0755
// into certbot's own renewal-hooks/deploy directory, only when no file of
// that name exists (an owner's file is never replaced), or, with replaceOld
// (A1b), over CelikPanel's own text for the other web server: the file is
// compared with replaceOld again right before the rename, so an owner's edit
// made after the caller read it is kept (fix round 1, review A S3; D-022)
// and errNativeSiteHookChangedMeanwhile is answered.
func publishNativeSiteDeployHook(content, replaceOld string) error {
	dir := filepath.Dir(nativeSiteHookPath)
	if err := ensureRootOwnedPanelCertHookDirectory(dir); err != nil {
		return err
	}
	if replaceOld != "" {
		return publishPanelCertDeployHookChecked(dir, filepath.Base(nativeSiteHookPath), []byte(content), 0, 0, false, nativeSiteHookStillReads(replaceOld))
	}
	err := publishPanelCertDeployHookAbsent(dir, filepath.Base(nativeSiteHookPath), []byte(content))
	if errors.Is(err, unix.EEXIST) {
		return nil
	}
	return err
}

// nativeSiteHookStillReads is the check right before the rename of a
// rewritten hook: the file is still exactly old (no link, nothing appended),
// else errNativeSiteHookChangedMeanwhile and nothing is published.
func nativeSiteHookStillReads(old string) func(dirFD int, base string) error {
	return func(dirFD int, base string) error {
		fd, err := unix.Openat(dirFD, base, unix.O_RDONLY|unix.O_CLOEXEC|unix.O_NOFOLLOW, 0)
		if err != nil {
			return errNativeSiteHookChangedMeanwhile
		}
		file := os.NewFile(uintptr(fd), base)
		defer file.Close()
		now, err := io.ReadAll(io.LimitReader(file, int64(len(old))+1))
		if err != nil || !bytes.Equal(now, []byte(old)) {
			return errNativeSiteHookChangedMeanwhile
		}
		return nil
	}
}
