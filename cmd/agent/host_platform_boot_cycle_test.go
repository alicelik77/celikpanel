package main

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/hostplatform"
	"github.com/alicelik/celikpanel/internal/transport"
)

// alpha.151 (boot ordering): a host that stays "starting" because systemd
// broke an ordering cycle says which start jobs it deleted, read from this
// boot's journal (the lab's lines, a2-A-cloudinit.txt).

const labBootJournal = `sysinit.target: Found ordering cycle on cloud-init-network.service/start
sysinit.target: Found dependency on systemd-networkd-wait-online.service/start
sysinit.target: Found dependency on systemd-networkd.service/start
sysinit.target: Found dependency on network-pre.target/start
sysinit.target: Found dependency on celikpanel-database-remote-firewall.service/start
sysinit.target: Found dependency on celikpanel-database-remote-firewall.timer/start
sysinit.target: Found dependency on sysinit.target/start
sysinit.target: Job cloud-init-network.service/start deleted to break ordering cycle starting with sysinit.target/start
`

// labBootJournalShort is the same two lines as the lab printed them with
// `journalctl -b` (a2-A-cloudinit.txt lines 12-13, short format): the
// records journald imported from /dev/kmsg, written by PID 1 before journald
// ran (_TRANSPORT=kernel, SYSLOG_IDENTIFIER=systemd, SYSLOG_PID=1, no _PID).
// With -o cat both transports print only the MESSAGE, which is the text of
// labBootJournal; the short format adds the time, host and "systemd[1]:".
const labBootJournalShort = `2026-11-28T08:42:47+00:00 host1.dr.test systemd[1]: sysinit.target: Found ordering cycle on cloud-init-network.service/start
2026-11-28T08:42:47+00:00 host1.dr.test systemd[1]: sysinit.target: Job cloud-init-network.service/start deleted to break ordering cycle starting with sysinit.target/start
`

// TestTheBootJournalIsReadWhereTheCycleLinesAre (alpha.151 fix round,
// review finding 1): the read selects PID 1's own lines AND the kernel
// transport's copy of what PID 1 wrote to /dev/kmsg before journald ran,
// where the lab's lines were. The earlier `_PID=1` alone found nothing there.
func TestTheBootJournalIsReadWhereTheCycleLinesAre(t *testing.T) {
	want := []string{"-b", "-q", "--no-pager", "-o", "cat", "-p", "warning",
		"_PID=1", "+", "_TRANSPORT=kernel", "SYSLOG_IDENTIFIER=systemd", "SYSLOG_PID=1"}
	if strings.Join(hostBootCycleJournalArgs, " ") != strings.Join(want, " ") {
		t.Fatalf("journalctl %v", hostBootCycleJournalArgs)
	}
	// Every match group is bound to PID 1: never an identifier alone, which
	// any local user can set through syslog or the native protocol.
	groups := strings.Split(strings.Join(hostBootCycleJournalArgs[7:], " "), " + ")
	if len(groups) != 2 || groups[0] != "_PID=1" || groups[1] != "_TRANSPORT=kernel SYSLOG_IDENTIFIER=systemd SYSLOG_PID=1" {
		t.Fatalf("match groups %q", groups)
	}
	for _, raw := range []string{labBootJournal, labBootJournalShort} {
		if got := parseHostBootCycleUnits([]byte(raw)); len(got) != 1 || got[0] != "cloud-init-network.service" {
			t.Fatalf("units %v from\n%s", got, raw)
		}
	}
}

func TestTheBootJournalNamesTheDeletedStartJobs(t *testing.T) {
	if got := parseHostBootCycleUnits([]byte(labBootJournal)); len(got) != 1 || got[0] != "cloud-init-network.service" {
		t.Fatalf("units %v", got)
	}
	// Twice, another one, and names that are not safe in a command.
	raw := labBootJournal + labBootJournal +
		"sysinit.target: Job cloud-init.service/start deleted to break ordering cycle starting with sysinit.target/start\n" +
		"x: Job $(reboot).service/start deleted to break ordering cycle starting with x/start\n" +
		"x: Job a\\x2db.service/start deleted to break ordering cycle starting with x/start\n" +
		"x: Job ;id/start deleted to break ordering cycle starting with x/start\n" +
		// Fix round (review finding 7): never a name that reads as an option.
		"x: Job --root=x.service/start deleted to break ordering cycle starting with x/start\n" +
		"x: Job -x.service/start deleted to break ordering cycle starting with x/start\n"
	if got := parseHostBootCycleUnits([]byte(raw)); strings.Join(got, " ") != "cloud-init-network.service cloud-init.service" {
		t.Fatalf("units %v", got)
	}
	if got := parseHostBootCycleUnits([]byte("sysinit.target: Found ordering cycle on x.service/start\n")); len(got) != 0 {
		t.Fatalf("a cycle without a deleted job: %v", got)
	}
}

func TestHostPlatformNamesTheBootCycleWhileTheHostIsStarting(t *testing.T) {
	oldDetect, oldUnits := detectHostPlatform, hostBootCycleUnits
	t.Cleanup(func() { detectHostPlatform, hostBootCycleUnits = oldDetect, oldUnits })
	starting := fmt.Errorf("systemd is not ready: %w", fmt.Errorf("systemd state %q exited with status 1: %w", "starting", hostplatform.ErrStillStarting))
	detectHostPlatform = func() (hostplatform.Profile, error) { return hostplatform.Profile{}, starting }
	journalReads := 0
	hostBootCycleUnits = func() []string {
		journalReads++
		return parseHostBootCycleUnits([]byte(labBootJournal))
	}
	var reply transport.HostPlatformResponse
	err := (&Agent{}).HostPlatform(&transport.Empty{}, &reply)
	if err == nil || !hostplatform.StillStarting(err) || !strings.Contains(err.Error(), "systemd is not ready") ||
		!strings.HasSuffix(err.Error(), "; "+transport.HostBootCycleMarker+" cloud-init-network.service") {
		t.Fatalf("the refusal: %v", err)
	}
	// No cycle in the journal: the refusal as before.
	hostBootCycleUnits = func() []string { journalReads++; return nil }
	if err := (&Agent{}).HostPlatform(&transport.Empty{}, &reply); err == nil || strings.Contains(err.Error(), transport.HostBootCycleMarker) {
		t.Fatalf("the refusal without a cycle: %v", err)
	}
	// Any other refusal does not read the journal (fix round: neither the
	// other "not yet" states, stopping and a probe that timed out).
	for _, other := range []error{
		errors.New("read /etc/os-release: no such file"),
		fmt.Errorf("systemd is not ready: %w", fmt.Errorf("systemd state %q exited with status 1: %w", "stopping", hostplatform.ErrStillStarting)),
		fmt.Errorf("systemd is not ready: %w", fmt.Errorf("systemd readiness probe timed out: context deadline exceeded: %w", hostplatform.ErrStillStarting)),
	} {
		reads := journalReads
		detectHostPlatform = func() (hostplatform.Profile, error) { return hostplatform.Profile{}, other }
		if err := (&Agent{}).HostPlatform(&transport.Empty{}, &reply); err == nil || journalReads != reads || strings.Contains(err.Error(), transport.HostBootCycleMarker) {
			t.Fatalf("another refusal: %v (journal reads %d)", err, journalReads-reads)
		}
	}
}
