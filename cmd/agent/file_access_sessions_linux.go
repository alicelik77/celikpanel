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
	for scanner.Scan() {
		if rest, ok := strings.CutPrefix(scanner.Text(), "State:"); ok {
			// "Z (zombie)": the process has ended and holds nothing; only
			// its parent's wait is left.
			process.Ended = strings.HasPrefix(strings.TrimSpace(rest), "Z")
			continue
		}
		if rest, ok := strings.CutPrefix(scanner.Text(), "Uid:"); ok {
			for _, field := range strings.Fields(rest) {
				if id, err := strconv.Atoi(field); err == nil {
					process.UIDs = append(process.UIDs, id)
				}
			}
			break
		}
	}
	_ = status.Close()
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
