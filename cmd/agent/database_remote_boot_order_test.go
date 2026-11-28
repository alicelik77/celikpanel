//go:build linux

package main

import (
	"fmt"
	"net/netip"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/dbremote"
	"github.com/alicelik/celikpanel/internal/transport"
)

// alpha.151 (boot ordering): the corrected filter timer reaches a server
// that has an earlier one by itself, at the Agent's start; a text the
// server's owner changed is never overwritten; the filter is never touched.

// timerUpgradeHost is the filter's host with a loaded filter, the update's
// gate and systemd's state set by the test.
func timerUpgradeHost(t *testing.T, update, systemd string) *fakeNFT {
	t.Helper()
	host := fakeFilterHost(t)
	host.loaded = true
	if err := os.WriteFile(databaseRemoteFilterFiles.nftPath, []byte("# the filter as it is loaded\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	oldUpdate, oldSystemd := dbRemoteTimerUpdateState, dbRemoteTimerSystemdState
	dbRemoteTimerUpdateState = func() string { return update }
	dbRemoteTimerSystemdState = func() string { return systemd }
	t.Cleanup(func() { dbRemoteTimerUpdateState, dbRemoteTimerSystemdState = oldUpdate, oldSystemd })
	return host
}

func writeTimer(t *testing.T, text string) {
	t.Helper()
	if err := os.WriteFile(databaseRemoteFilterFiles.timerPath, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func readTimer(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile(databaseRemoteFilterFiles.timerPath)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// requireFilterUntouched: no nft call at all (nothing loaded, listed,
// deleted), the filter's file as it was, the table still loaded, and no
// systemctl call but the ones allowed.
func requireFilterUntouched(t *testing.T, host *fakeNFT, allowed ...string) {
	t.Helper()
	if raw, _ := os.ReadFile(databaseRemoteFilterFiles.nftPath); string(raw) != "# the filter as it is loaded\n" || !host.loaded {
		t.Fatal("the filter's file or table was changed")
	}
	for _, call := range host.calls {
		if call == "lock" || call == "unlock" {
			continue
		}
		ok := false
		for _, a := range allowed {
			ok = ok || call == a
		}
		if !ok {
			t.Fatalf("unexpected call %q (calls %v)", call, host.calls)
		}
	}
}

func TestTheAgentsStartCorrectsEveryEarlierFilterTimer(t *testing.T) {
	for i, earlier := range dbremote.NFTTimerEarlierRenderings() {
		t.Run(fmt.Sprintf("earlier-%d", i), func(t *testing.T) {
			host := timerUpgradeHost(t, "", "running")
			writeTimer(t, earlier)
			decided, waiting := upgradeDatabaseRemoteTimerAttempt(0)
			if !decided || waiting != "" {
				t.Fatalf("not decided: %q", waiting)
			}
			if readTimer(t) != dbremote.NFTTimer() {
				t.Fatalf("the timer was not corrected:\n%s", readTimer(t))
			}
			info, err := os.Stat(databaseRemoteFilterFiles.timerPath)
			if err != nil || info.Mode().Perm() != 0o644 {
				t.Fatalf("mode %v, %v", info.Mode(), err)
			}
			// Only the reload: no restart, start, stop or enable of the
			// service or the timer, no nft call.
			requireFilterUntouched(t, host, "systemctl daemon-reload")
			if strings.Count(strings.Join(host.calls, "\n"), "systemctl daemon-reload") != 1 {
				t.Fatalf("calls %v", host.calls)
			}
			// The lock was held around the write.
			if host.calls[0] != "lock" || host.calls[len(host.calls)-1] != "unlock" {
				t.Fatalf("calls %v", host.calls)
			}
			// Safe at every start: the next start finds the current text and
			// does nothing.
			host.calls = nil
			if decided, _ := upgradeDatabaseRemoteTimerAttempt(0); !decided {
				t.Fatal("not decided at the second start")
			}
			requireFilterUntouched(t, host)
			if strings.Contains(strings.Join(host.calls, "\n"), "systemctl") {
				t.Fatalf("the second start called systemctl: %v", host.calls)
			}
		})
	}
}

func TestTheAgentsStartLeavesAnOwnersTimerAndSaysSo(t *testing.T) {
	for _, c := range []struct {
		name, text, status string
	}{
		{"owner changed it", dbremote.NFTTimerAlpha129 + "# mine\n", transport.DatabaseRemoteFilterTimerOwnerChanged},
		{"owner corrected it", strings.Replace(dbremote.NFTTimerAlpha129, "[Unit]\n", "[Unit]\nDefaultDependencies=no\n", 1), ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			host := timerUpgradeHost(t, "", "running")
			writeTimer(t, c.text)
			if decided, _ := upgradeDatabaseRemoteTimerAttempt(0); !decided {
				t.Fatal("not decided")
			}
			if readTimer(t) != c.text {
				t.Fatal("the owner's timer was overwritten")
			}
			requireFilterUntouched(t, host)
			var resp transport.DatabaseRemoteResponse
			if err := (&Agent{}).DatabaseRemoteStatusV1(&transport.DatabaseRemoteStatusRequest{}, &resp); err != nil || resp.FilterTimer != c.status {
				t.Fatalf("status FilterTimer %q, want %q (%v)", resp.FilterTimer, c.status, err)
			}
			// The ordinary writer leaves it as well.
			ports := []dbremote.NFTPort{{Port: 5432, V4: []netip.Prefix{netip.MustParsePrefix("203.0.113.7/32")}}}
			if err := writeDatabaseRemoteFilter("/usr/sbin/nft", ports); err != nil {
				t.Fatal(err)
			}
			if readTimer(t) != c.text {
				t.Fatal("the ordinary writer overwrote the owner's timer")
			}
		})
	}
}

func TestTheAgentsStartWithNoTimerOrTheCurrentOneDoesNothing(t *testing.T) {
	t.Run("no file", func(t *testing.T) {
		host := timerUpgradeHost(t, "", "running")
		if decided, _ := upgradeDatabaseRemoteTimerAttempt(0); !decided {
			t.Fatal("not decided")
		}
		if _, err := os.Stat(databaseRemoteFilterFiles.timerPath); !os.IsNotExist(err) {
			t.Fatal("a timer was written where there was none")
		}
		requireFilterUntouched(t, host)
		var resp transport.DatabaseRemoteResponse
		_ = (&Agent{}).DatabaseRemoteStatusV1(&transport.DatabaseRemoteStatusRequest{}, &resp)
		if resp.FilterTimer != "" {
			t.Fatalf("status %q", resp.FilterTimer)
		}
	})
	t.Run("current", func(t *testing.T) {
		host := timerUpgradeHost(t, "", "degraded")
		writeTimer(t, dbremote.NFTTimer())
		if decided, _ := upgradeDatabaseRemoteTimerAttempt(0); !decided {
			t.Fatal("not decided")
		}
		requireFilterUntouched(t, host)
		if strings.Contains(strings.Join(host.calls, "\n"), "systemctl") {
			t.Fatalf("calls %v", host.calls)
		}
	})
}

func TestTheAgentsStartWaitsForSystemdAndTheUpdate(t *testing.T) {
	for _, c := range []struct {
		name, update, systemd string
		waited                time.Duration
	}{
		{"systemd does not answer", "", "", time.Hour},
		{"systemd initializing", "", "initializing", time.Hour},
		{"systemd stopping", "", "stopping", time.Hour},
		{"systemd starting, still within the grace", "", "starting", time.Minute},
		{"the update is running", "update_running", "running", 0},
		{"the update is finishing", "update_finishing", "running", 0},
		{"the update's record cannot be read", "update_unreadable", "running", 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			host := timerUpgradeHost(t, c.update, c.systemd)
			writeTimer(t, dbremote.NFTTimerAlpha129)
			decided, waiting := upgradeDatabaseRemoteTimerAttempt(c.waited)
			if decided || waiting == "" {
				t.Fatalf("decided %v, waiting %q", decided, waiting)
			}
			if readTimer(t) != dbremote.NFTTimerAlpha129 || len(host.calls) != 0 {
				t.Fatalf("something was done: %v", host.calls)
			}
			// The status read says the earlier text is still there.
			var resp transport.DatabaseRemoteResponse
			_ = (&Agent{}).DatabaseRemoteStatusV1(&transport.DatabaseRemoteStatusRequest{}, &resp)
			if resp.FilterTimer != transport.DatabaseRemoteFilterTimerEarlier {
				t.Fatalf("status %q", resp.FilterTimer)
			}
		})
	}
	// A boot that stays "starting" (the fault itself) is corrected after
	// the grace, for the next boot.
	host := timerUpgradeHost(t, "", "starting")
	writeTimer(t, dbremote.NFTTimerAlpha129)
	if decided, _ := upgradeDatabaseRemoteTimerAttempt(dbRemoteTimerStartingGrace); !decided || readTimer(t) != dbremote.NFTTimer() {
		t.Fatal("a boot that stays starting was not corrected after the grace")
	}
	requireFilterUntouched(t, host, "systemctl daemon-reload")
}

// TestTheTimerUpgradeRunsUntilDecided: the start-up loop waits out the update
// and then corrects the file once; a window that closes leaves it.
func TestTheTimerUpgradeRunsUntilDecided(t *testing.T) {
	host := timerUpgradeHost(t, "update_running", "running")
	writeTimer(t, dbremote.NFTTimerAlpha129)
	sleeps := 0
	runDatabaseRemoteTimerUpgrade(time.Now(), func(time.Duration) {
		sleeps++
		if sleeps == 3 {
			dbRemoteTimerUpdateState = func() string { return "" }
		}
	})
	if sleeps != 3 || readTimer(t) != dbremote.NFTTimer() {
		t.Fatalf("sleeps %d, timer corrected %v", sleeps, readTimer(t) == dbremote.NFTTimer())
	}
	requireFilterUntouched(t, host, "systemctl daemon-reload")

	old := dbRemoteTimerUpgradeWindow
	dbRemoteTimerUpgradeWindow = 0
	t.Cleanup(func() { dbRemoteTimerUpgradeWindow = old })
	dbRemoteTimerUpdateState = func() string { return "update_running" }
	writeTimer(t, dbremote.NFTTimerAlpha129)
	runDatabaseRemoteTimerUpgrade(time.Now(), func(time.Duration) { t.Fatal("slept after the window closed") })
	if readTimer(t) != dbremote.NFTTimerAlpha129 {
		t.Fatal("written after the window closed")
	}
}

// TestTheOrdinaryWriterCorrectsAnEarlierTimer: a full apply writes the
// corrected text over CelikPanel's earlier one, as before over any of its
// own texts.
func TestTheOrdinaryWriterCorrectsAnEarlierTimer(t *testing.T) {
	fakeFilterHost(t)
	writeTimer(t, dbremote.NFTTimerAlpha129)
	ports := []dbremote.NFTPort{{Port: 5432, V4: []netip.Prefix{netip.MustParsePrefix("203.0.113.7/32")}}}
	if err := writeDatabaseRemoteFilter("/usr/sbin/nft", ports); err != nil {
		t.Fatal(err)
	}
	if readTimer(t) != dbremote.NFTTimer() {
		t.Fatal("the earlier timer was not corrected by the apply")
	}
}
