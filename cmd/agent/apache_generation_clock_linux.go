//go:build linux

package main

import "golang.org/x/sys/unix"

// apacheBootOffsetNS is CLOCK_REALTIME minus CLOCK_BOOTTIME in nanoseconds:
// what turns a process's start time in /proc (clock ticks since boot) into
// the wall time a file's modification time is written in (A1b, RB2).
func apacheBootOffsetNS() (int64, bool) {
	var real, boot unix.Timespec
	if err := unix.ClockGettime(unix.CLOCK_REALTIME, &real); err != nil {
		return 0, false
	}
	if err := unix.ClockGettime(unix.CLOCK_BOOTTIME, &boot); err != nil {
		return 0, false
	}
	return real.Nano() - boot.Nano(), true
}
