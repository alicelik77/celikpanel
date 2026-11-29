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
		// Fix round (review finding 3): only while systemd reports the boot
		// states themselves (starting, initializing), not while it is
		// stopping or its probe timed out, which are tagged "not yet" too.
		if hostplatform.StillStarting(err) && hostBootStateRefusal(err.Error()) {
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

// hostBootStateRefusal: the refusal names systemd's boot states
// (hostplatform's "systemd state %q exited with status %d").
func hostBootStateRefusal(message string) bool {
	return strings.Contains(message, `systemd state "starting"`) || strings.Contains(message, `systemd state "initializing"`)
}

// hostBootCycleUnits reads this boot's journal for the start jobs systemd
// deleted to break an ordering cycle; swapped by tests.
var hostBootCycleUnits = readHostBootCycleUnits

// hostBootCycleJournalLimit bounds what is read of the journal.
const hostBootCycleJournalLimit = 256 << 10

// hostBootCycleJournalArgs select the service manager's own warnings and
// errors of this boot, wherever journald stored them (alpha.151 fix round,
// review finding 1). The boot transaction, and so its "Found ordering
// cycle" and "Job <unit>/start deleted to break ordering cycle" lines
// (src/core/transaction.c, LOG_WARNING and LOG_ERR), is computed before
// journald runs; PID 1 then logs to /dev/kmsg (src/core/manager.c
// manager_recheck_journal; src/basic/log.c write_to_kmsg writes
// "<prio>systemd[1]: <message>"), and journald imports those records later
// (src/journal/journald-kmsg.c dev_kmsg_record) with _TRANSPORT=kernel,
// SYSLOG_IDENTIFIER=systemd and SYSLOG_PID=1 parsed from that prefix and no
// _PID field (no client context). So two groups, OR-ed by "+" and each
// AND-ed with -p (journalctl adds the priority before the matches):
//
//   - _PID=1: lines PID 1 sent to journald itself once it runs. _PID is a
//     trusted field journald takes from the sender's credentials; a client
//     cannot set a field that begins with "_" (journald-native.c,
//     journal_field_valid(..., false)).
//   - _TRANSPORT=kernel SYSLOG_IDENTIFIER=systemd SYSLOG_PID=1: the kernel
//     transport's copy of what PID 1 wrote to /dev/kmsg. _TRANSPORT is
//     journald's own field; the identifier and pid come from the record's
//     text, and only root can write /dev/kmsg (crw-r--r-- root), so neither
//     an unprivileged local user nor a hosted site can put a record there.
//     The kernel's own records have facility LOG_KERN and get
//     SYSLOG_IDENTIFIER=kernel; journald's ForwardToKMsg copies carry the
//     sender's real pid from its credentials, never a chosen one.
//
// -o cat prints the MESSAGE field, which is the same text for both
// ("sysinit.target: Job ... deleted to break ordering cycle ...").
var hostBootCycleJournalArgs = []string{
	"-b", "-q", "--no-pager", "-o", "cat", "-p", "warning",
	"_PID=1", "+", "_TRANSPORT=kernel", "SYSLOG_IDENTIFIER=systemd", "SYSLOG_PID=1",
}

func readHostBootCycleUnits() []string {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "journalctl", hostBootCycleJournalArgs...)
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
	// hostBootCycleLine is the whole line systemd writes (second fix round,
	// review finding 4b; src/core/transaction.c transaction_verify_order_one:
	// LOG_UNIT_MESSAGE(j->unit, "Job %s/%s deleted to break ordering cycle
	// starting with %s/%s", ...), so "<j's unit>: Job <unit>/start deleted to
	// break ordering cycle starting with <j's unit>/<j's type>"), as -o cat
	// prints its MESSAGE for both transports; the unit before the colon and
	// the one after "starting with" are the same (checked below). Only a
	// deleted start job is named.
	hostBootCycleLine = regexp.MustCompile(`^([^ /:]+): Job ([^ /]+)/start deleted to break ordering cycle starting with ([^ /]+)/[a-z-]+$`)
	// A unit name that is safe to repeat in a shell command (systemd's
	// escapes such as \x2d are not); anything else is not repeated.
	hostBootCycleUnitName = regexp.MustCompile(`^[A-Za-z0-9:_.@][A-Za-z0-9:_.@-]{0,199}\.(service|timer|socket|target|mount|path|swap|device|scope|slice)$`)
)

// parseHostBootCycleUnits answers the deleted start jobs' units, each once,
// sorted, at most four.
func parseHostBootCycleUnits(raw []byte) []string {
	seen := map[string]bool{}
	for _, line := range bytes.Split(raw, []byte("\n")) {
		match := hostBootCycleLine.FindSubmatch(line)
		if match == nil || !bytes.Equal(match[1], match[3]) {
			continue
		}
		unit := string(match[2])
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
