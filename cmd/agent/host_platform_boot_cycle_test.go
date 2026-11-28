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

func TestTheBootJournalNamesTheDeletedStartJobs(t *testing.T) {
	if got := parseHostBootCycleUnits([]byte(labBootJournal)); len(got) != 1 || got[0] != "cloud-init-network.service" {
		t.Fatalf("units %v", got)
	}
	// Twice, another one, and names that are not safe in a command.
	raw := labBootJournal + labBootJournal +
		"sysinit.target: Job cloud-init.service/start deleted to break ordering cycle starting with sysinit.target/start\n" +
		"x: Job $(reboot).service/start deleted to break ordering cycle starting with x/start\n" +
		"x: Job a\\x2db.service/start deleted to break ordering cycle starting with x/start\n" +
		"x: Job ;id/start deleted to break ordering cycle starting with x/start\n"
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
	// Any other refusal does not read the journal.
	reads := journalReads
	detectHostPlatform = func() (hostplatform.Profile, error) {
		return hostplatform.Profile{}, errors.New("read /etc/os-release: no such file")
	}
	if err := (&Agent{}).HostPlatform(&transport.Empty{}, &reply); err == nil || journalReads != reads {
		t.Fatalf("another refusal: %v (journal reads %d)", err, journalReads-reads)
	}
}
