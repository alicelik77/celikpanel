//go:build linux

package main

import (
	"bufio"
	"errors"
	"os"
	"strconv"
	"strings"

	"golang.org/x/sys/unix"
)

// listFileAccessProcesses reads every process's user ids and control group
// from /proc. A process that ends while it is read is left out.
func listFileAccessProcesses() ([]fileAccessProcess, error) {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return nil, err
	}
	var out []fileAccessProcess
	for _, entry := range entries {
		pid, err := strconv.Atoi(entry.Name())
		if err != nil || pid <= 0 {
			continue
		}
		process, ok := readFileAccessProcess(pid)
		if ok {
			out = append(out, process)
		}
	}
	return out, nil
}

func readFileAccessProcess(pid int) (fileAccessProcess, bool) {
	process := fileAccessProcess{PID: pid}
	status, err := os.Open("/proc/" + strconv.Itoa(pid) + "/status")
	if err != nil {
		return process, false
	}
	scanner := bufio.NewScanner(status)
	zombie, threads := false, 0
	for scanner.Scan() {
		if rest, ok := strings.CutPrefix(scanner.Text(), "State:"); ok {
			zombie = strings.HasPrefix(strings.TrimSpace(rest), "Z")
			continue
		}
		if rest, ok := strings.CutPrefix(scanner.Text(), "Uid:"); ok {
			for _, field := range strings.Fields(rest) {
				if id, err := strconv.Atoi(field); err == nil {
					process.UIDs = append(process.UIDs, id)
				}
			}
			continue
		}
		if rest, ok := strings.CutPrefix(scanner.Text(), "Threads:"); ok {
			threads, _ = strconv.Atoi(strings.TrimSpace(rest))
			break
		}
	}
	_ = status.Close()
	// Review SF3 (14 December 2026): "Z (zombie)" with one thread is a
	// process that has ended and holds nothing; only its parent's wait is
	// left. A thread-group leader whose own thread exited shows Z too while
	// its other threads still run, keep files open and can start processes:
	// that one (Threads: more than one, or not read) lives and is ended
	// like any other.
	process.Ended = zombie && threads == 1
	if len(process.UIDs) == 0 {
		return process, false
	}
	cgroup, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/cgroup")
	if err != nil {
		return process, false
	}
	process.CGroup = fileAccessCGroupPath(string(cgroup))
	return process, true
}

// fileAccessCGroupPath is the unified hierarchy's path ("0::/..."), or the
// systemd hierarchy's on a host without it.
func fileAccessCGroupPath(content string) string {
	fallback := ""
	for _, line := range strings.Split(content, "\n") {
		if rest, ok := strings.CutPrefix(line, "0::"); ok {
			return rest
		}
		if parts := strings.SplitN(line, ":", 3); len(parts) == 3 && parts[1] == "name=systemd" {
			fallback = parts[2]
		}
	}
	return fallback
}

// killFileAccessProcess sends SIGKILL through a process descriptor, after
// reading the process again through it: a number that was given to another
// process in the meantime is never signalled.
func killFileAccessProcess(process fileAccessProcess, uid int) error {
	pidfd, err := unix.PidfdOpen(process.PID, 0)
	if err != nil {
		if errors.Is(err, unix.ESRCH) {
			return nil
		}
		return err
	}
	defer unix.Close(pidfd)
	again, ok := readFileAccessProcess(process.PID)
	if !ok || !fileAccessSessionProcess(uid, again) {
		return nil
	}
	if err := unix.PidfdSendSignal(pidfd, unix.SIGKILL, nil, 0); err != nil && !errors.Is(err, unix.ESRCH) {
		return err
	}
	return nil
}
