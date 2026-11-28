package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os/exec"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/alicelik/celikpanel/internal/hostplatform"
	"github.com/alicelik/celikpanel/internal/transport"
)

// HostPlatform exposes only the non-secret identity fields from the same
// verified profile used by privileged package operations. Executable paths are
// intentionally omitted. The panel needs distro ID and version because a
// package-manager family is compatibility evidence, not product authorization.
func (a *Agent) HostPlatform(_ *transport.Empty, reply *transport.HostPlatformResponse) error {
	if reply == nil {
		return fmt.Errorf("host platform response is required")
	}
	*reply = transport.HostPlatformResponse{}
	profile, err := verifiedHostProfileForAnyFamily()
	if err != nil {
		// alpha.151 (boot ordering): a boot that stays "starting" because
		// systemd broke an ordering cycle says which start jobs it deleted,
		// so the panel's refusal can name the cause and the one command that
		// lets the boot finish. Read only; the refusal itself is unchanged.
		if hostplatform.StillStarting(err) {
			if units := hostBootCycleUnits(); len(units) > 0 {
				return fmt.Errorf("%w; %s %s", err, transport.HostBootCycleMarker, strings.Join(units, " "))
			}
		}
		return err
	}
	*reply = transport.HostPlatformResponse{
		DistroFamily:   string(profile.DistroFamily),
		PackageManager: string(profile.PackageManager),
		ServiceManager: string(profile.ServiceManager),
		DistroID:       profile.ID,
		VersionID:      profile.Version,
		Architecture:   profile.Arch,
	}
	return nil
}

// hostBootCycleUnits reads this boot's journal for the start jobs systemd
// deleted to break an ordering cycle; swapped by tests.
var hostBootCycleUnits = readHostBootCycleUnits

// hostBootCycleJournalLimit bounds what is read of the journal.
const hostBootCycleJournalLimit = 256 << 10

func readHostBootCycleUnits() []string {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	// Only the service manager's own warnings of this boot (PID 1): the
	// lines "Job <unit>/start deleted to break ordering cycle starting with
	// <unit>/start" are among them.
	cmd := exec.CommandContext(ctx, "journalctl", "-b", "-q", "--no-pager", "-o", "cat", "_PID=1", "-p", "warning")
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil
	}
	if err := cmd.Start(); err != nil {
		return nil
	}
	raw, _ := io.ReadAll(io.LimitReader(stdout, hostBootCycleJournalLimit))
	_ = cmd.Process.Kill()
	_ = cmd.Wait()
	return parseHostBootCycleUnits(raw)
}

var (
	hostBootCycleLine = regexp.MustCompile(`Job ([^ /]+)/start deleted to break ordering cycle`)
	// A unit name that is safe to repeat in a shell command (systemd's
	// escapes such as \x2d are not); anything else is not repeated.
	hostBootCycleUnitName = regexp.MustCompile(`^[A-Za-z0-9:_.@-]{1,200}\.(service|timer|socket|target|mount|path|swap|device|scope|slice)$`)
)

// parseHostBootCycleUnits answers the deleted start jobs' units, each once,
// sorted, at most four.
func parseHostBootCycleUnits(raw []byte) []string {
	seen := map[string]bool{}
	for _, line := range bytes.Split(raw, []byte("\n")) {
		match := hostBootCycleLine.FindSubmatch(line)
		if match == nil {
			continue
		}
		unit := string(match[1])
		if hostBootCycleUnitName.MatchString(unit) {
			seen[unit] = true
		}
	}
	units := make([]string, 0, len(seen))
	for unit := range seen {
		units = append(units, unit)
	}
	sort.Strings(units)
	if len(units) > 4 {
		units = units[:4]
	}
	return units
}
