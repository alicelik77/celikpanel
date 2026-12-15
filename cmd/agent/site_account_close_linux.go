//go:build linux

package main

import (
	"errors"
	"syscall"

	"golang.org/x/sys/unix"
)

// signalSiteAccountProcess sends sig to one process through a descriptor of
// it (pidfd), after reading the process again through its pid: a pid the
// kernel gave to another process meanwhile, or a process that no longer runs
// as uid, is left alone. A process that is gone already is not an error.
func signalSiteAccountProcess(process fileAccessProcess, uid int, sig syscall.Signal) error {
	pidfd, err := unix.PidfdOpen(process.PID, 0)
	if err != nil {
		if errors.Is(err, unix.ESRCH) {
			return nil
		}
		return err
	}
	defer unix.Close(pidfd)
	again, ok := readFileAccessProcess(process.PID)
	if !ok || !runsAsUID(again, uid) {
		return nil
	}
	if err := unix.PidfdSendSignal(pidfd, sig, nil, 0); err != nil && !errors.Is(err, unix.ESRCH) {
		return err
	}
	return nil
}
