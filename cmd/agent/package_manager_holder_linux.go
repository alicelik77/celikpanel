//go:build linux

package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/alicelik/celikpanel/internal/transport"
)

// What holds the package system (16 December 2026; read-only diagnosis on
// Boston, 29 November: the update screen said only "wait" while the system's
// own apt-daily.service had hung for more than 100 minutes on a list refresh
// whose mirror connections were in CLOSE-WAIT).
//
// When the readiness check finds the package manager active, the Agent names
// the holder for the update screen: the oldest root process whose name is one
// the busy check counts, the systemd unit it runs in (from its cgroup) and how
// long it has run (from its start time). Only fixed files under /proc are
// read, and only closed values leave: a unit from the closed set, a process
// name from the closed set, a kind and a number of seconds. No command line,
// path or other text of the host is sent. A dpkg process wins over every
// other: whatever runs dpkg is installing or removing packages, never a list
// refresh. Nothing here stops, signals or changes anything.
//
// Paket sistemini tutan: en eski kök paket süreci, birimi ve süresi; yalnız
// kapalı değerler. Hiçbir şey durdurulmaz.

// packageManagerHolderProbe is replaced by tests.
var packageManagerHolderProbe = func() *transport.PackageManagerHolder {
	return packageManagerHolderAt("/proc")
}

// procClockTicks is USER_HZ, the unit of /proc/<pid>/stat's start time. Linux
// fixes it at 100 for user space on every architecture CelikPanel supports.
const procClockTicks = 100

type packageHolderCandidate struct {
	command string
	unit    string
	start   uint64 // clock ticks after boot
}

func packageManagerHolderAt(procRoot string) *transport.PackageManagerHolder {
	uptime, ok := procUptimeTicks(procRoot)
	if !ok {
		return nil
	}
	entries, err := os.ReadDir(procRoot)
	if err != nil {
		return nil
	}
	var candidates []packageHolderCandidate
	for _, entry := range entries {
		name := entry.Name()
		if !entry.IsDir() || name == "" || name[0] < '0' || name[0] > '9' {
			continue
		}
		raw, err := linuxProcReadFile(filepath.Join(procRoot, name, "comm"))
		if err != nil {
			continue
		}
		command := strings.TrimRight(string(raw), "\r\n")
		if _, counted := transport.PackageManagerHolderCommands[command]; !counted {
			continue
		}
		if packageHolderProcessNotRoot(procRoot, name) {
			continue
		}
		start, ok := procStartTicks(procRoot, name)
		if !ok {
			continue
		}
		candidates = append(candidates, packageHolderCandidate{
			command: command, unit: procSystemdUnit(procRoot, name), start: start,
		})
	}
	return choosePackageManagerHolder(candidates, uptime)
}

// choosePackageManagerHolder picks the holder: a dpkg process first (it
// changes packages), otherwise the oldest; its age is that of the oldest
// candidate in the same unit (the unit's runner started first).
func choosePackageManagerHolder(candidates []packageHolderCandidate, uptime uint64) *transport.PackageManagerHolder {
	if len(candidates) == 0 {
		return nil
	}
	chosen := -1
	for i, c := range candidates {
		if c.command == "dpkg" || c.command == "dpkg-deb" {
			if chosen < 0 || c.start < candidates[chosen].start {
				chosen = i
			}
		}
	}
	if chosen < 0 {
		for i, c := range candidates {
			if chosen < 0 || c.start < candidates[chosen].start {
				chosen = i
			}
		}
	}
	holder := candidates[chosen]
	oldest := holder.start
	if holder.unit != "" {
		for _, c := range candidates {
			if c.unit == holder.unit && c.start < oldest {
				oldest = c.start
			}
		}
	}
	running := int64(0)
	if uptime > oldest {
		running = int64((uptime - oldest) / procClockTicks)
	}
	answer := &transport.PackageManagerHolder{Kind: transport.PackageManagerHolderCommand, Command: holder.command, RunningSeconds: running}
	if kind, ok := transport.PackageManagerHolderUnits[holder.unit]; ok {
		answer.Kind, answer.Unit = kind, holder.unit
		dpkg := holder.command == "dpkg" || holder.command == "dpkg-deb"
		if kind == transport.PackageManagerHolderListRefresh && dpkg {
			// A list refresh never runs dpkg; one that does is not said as a
			// list refresh (and is never offered a stop command).
			answer.Kind, answer.Unit = transport.PackageManagerHolderCommand, ""
		}
	}
	if !transport.ValidPackageManagerHolder(answer) {
		return nil
	}
	return answer
}

// packageHolderProcessNotRoot is the busy check's own rule (a process that
// only carries a package manager's name is not counted).
func packageHolderProcessNotRoot(procRoot, name string) bool {
	return linuxPackageProcessNotRoot(procRoot, name)
}

// procUptimeTicks reads /proc/uptime as clock ticks.
func procUptimeTicks(procRoot string) (uint64, bool) {
	raw, err := linuxProcReadFile(filepath.Join(procRoot, "uptime"))
	if err != nil {
		return 0, false
	}
	fields := strings.Fields(string(raw))
	if len(fields) == 0 {
		return 0, false
	}
	seconds, err := strconv.ParseFloat(fields[0], 64)
	if err != nil || seconds < 0 {
		return 0, false
	}
	return uint64(seconds * procClockTicks), true
}

// procStartTicks is field 22 of /proc/<pid>/stat (start time after boot, in
// clock ticks). The process name (field 2) may hold spaces and parentheses, so
// the fields are counted after its last ')'.
func procStartTicks(procRoot, name string) (uint64, bool) {
	raw, err := linuxProcReadFile(filepath.Join(procRoot, name, "stat"))
	if err != nil {
		return 0, false
	}
	text := string(raw)
	end := strings.LastIndexByte(text, ')')
	if end < 0 {
		return 0, false
	}
	fields := strings.Fields(text[end+1:])
	// fields[0] is field 3 (state); field 22 is fields[19].
	if len(fields) < 20 {
		return 0, false
	}
	start, err := strconv.ParseUint(fields[19], 10, 64)
	return start, err == nil
}

// procSystemdUnit is the unit of the process's cgroup when it is one of the
// closed set, else "". cgroup v2 ("0::/system.slice/apt-daily.service") and
// v1 lines are read; only the last path element is compared.
func procSystemdUnit(procRoot, name string) string {
	raw, err := linuxProcReadFile(filepath.Join(procRoot, name, "cgroup"))
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(raw), "\n") {
		parts := strings.SplitN(line, ":", 3)
		if len(parts) != 3 {
			continue
		}
		path := strings.TrimSpace(parts[2])
		unit := path[strings.LastIndexByte(path, '/')+1:]
		if _, ok := transport.PackageManagerHolderUnits[unit]; ok {
			return unit
		}
	}
	return ""
}
