//go:build linux

package main

import (
	"errors"
	"fmt"
	"net/netip"
	"os"
	"path/filepath"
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
	// A loaded filter has its service unit (the status read's lines need it).
	if err := os.WriteFile(databaseRemoteFilterFiles.unitPath, []byte("# the filter's service\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	oldUpdate, oldSystemd, oldNow := dbRemoteTimerUpdateState, dbRemoteTimerSystemdState, dbRemoteTimerNow
	dbRemoteTimerUpdateState = func() string { return update }
	dbRemoteTimerSystemdState = func() string { return systemd }
	resetTimerProgress := func() {
		dbRemoteTimerProgress.mu.Lock()
		dbRemoteTimerProgress.earlierSince, dbRemoteTimerProgress.writeFailed = time.Time{}, false
		dbRemoteTimerProgress.mu.Unlock()
	}
	resetTimerProgress()
	t.Cleanup(func() {
		dbRemoteTimerUpdateState, dbRemoteTimerSystemdState, dbRemoteTimerNow = oldUpdate, oldSystemd, oldNow
		resetTimerProgress()
	})
	return host
}

func timerStatus(t *testing.T) string {
	t.Helper()
	var resp transport.DatabaseRemoteResponse
	_ = (&Agent{}).DatabaseRemoteStatusV1(&transport.DatabaseRemoteStatusRequest{}, &resp)
	return resp.FilterTimer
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
			decided, waiting, _ := upgradeDatabaseRemoteTimerAttempt(0)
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
			if decided, _, _ := upgradeDatabaseRemoteTimerAttempt(0); !decided {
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
			if decided, _, _ := upgradeDatabaseRemoteTimerAttempt(0); !decided {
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
		if decided, _, _ := upgradeDatabaseRemoteTimerAttempt(0); !decided {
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
		if decided, _, _ := upgradeDatabaseRemoteTimerAttempt(0); !decided {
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
		{"the update's record cannot be read", "update_unreadable", "running", 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			host := timerUpgradeHost(t, c.update, c.systemd)
			writeTimer(t, dbremote.NFTTimerAlpha129)
			decided, waiting, _ := upgradeDatabaseRemoteTimerAttempt(c.waited)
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
	if decided, _, _ := upgradeDatabaseRemoteTimerAttempt(dbRemoteTimerStartingGrace); !decided || readTimer(t) != dbremote.NFTTimer() {
		t.Fatal("a boot that stays starting was not corrected after the grace")
	}
	requireFilterUntouched(t, host, "systemctl daemon-reload")
}

// TestTheTimerIsCorrectedWhileOnlyTheRenewalStepOfTheUpdateIsLeft (fix
// round, review finding 4b): "update_finishing" is an update that is
// installed and complete; only turning Certbot's renewal back on is
// repeated, forward, and that marker can linger. It cannot return the
// server, so the step does not wait for it.
func TestTheTimerIsCorrectedWhileOnlyTheRenewalStepOfTheUpdateIsLeft(t *testing.T) {
	host := timerUpgradeHost(t, "update_finishing", "running")
	writeTimer(t, dbremote.NFTTimerAlpha129)
	if decided, waiting, failure := upgradeDatabaseRemoteTimerAttempt(0); !decided || waiting != "" || failure != "" {
		t.Fatalf("decided %v, waiting %q, failure %q", decided, waiting, failure)
	}
	if readTimer(t) != dbremote.NFTTimer() {
		t.Fatal("not corrected while only the renewal step was left")
	}
	requireFilterUntouched(t, host, "systemctl daemon-reload")
}

// timerClock is the loop's clock, moved by its sleeps.
type timerClock struct {
	at     time.Time
	sleeps []time.Duration
}

func (c *timerClock) now() time.Time { return c.at }

// TestTheTimerUpgradeRunsUntilDecided: the start-up loop waits out the update
// and then corrects the file once; after the first window it keeps trying at
// the slow pace and corrects the file when the update has finished.
func TestTheTimerUpgradeRunsUntilDecided(t *testing.T) {
	host := timerUpgradeHost(t, "update_running", "running")
	writeTimer(t, dbremote.NFTTimerAlpha129)
	clock := &timerClock{at: time.Date(2026, 11, 29, 8, 0, 0, 0, time.UTC)}
	started := clock.at
	runDatabaseRemoteTimerUpgrade(started, clock.now, func(d time.Duration) bool {
		clock.sleeps = append(clock.sleeps, d)
		clock.at = clock.at.Add(d)
		if len(clock.sleeps) == 3 {
			dbRemoteTimerUpdateState = func() string { return "" }
		}
		return len(clock.sleeps) < 10
	})
	if len(clock.sleeps) != 3 || readTimer(t) != dbremote.NFTTimer() {
		t.Fatalf("sleeps %v, timer corrected %v", clock.sleeps, readTimer(t) == dbremote.NFTTimer())
	}
	requireFilterUntouched(t, host, "systemctl daemon-reload")

	// The window closes while the update still runs: the loop does not give
	// up, it tries every ten minutes, and corrects the file once the update
	// has finished.
	dbRemoteTimerUpdateState = func() string { return "update_running" }
	writeTimer(t, dbremote.NFTTimerAlpha129)
	clock = &timerClock{at: started}
	runDatabaseRemoteTimerUpgrade(started, clock.now, func(d time.Duration) bool {
		clock.sleeps = append(clock.sleeps, d)
		clock.at = clock.at.Add(d)
		if clock.at.Sub(started) >= 3*time.Hour {
			dbRemoteTimerUpdateState = func() string { return "" }
		}
		return len(clock.sleeps) < 1000
	})
	if readTimer(t) != dbremote.NFTTimer() {
		t.Fatal("the loop gave up before the update finished")
	}
	fast := int(dbRemoteTimerUpgradeWindow / dbRemoteTimerUpgradeInterval)
	for i, d := range clock.sleeps {
		want := dbRemoteTimerUpgradeInterval
		if i >= fast {
			want = dbRemoteTimerSlowInterval
		}
		if d != want {
			t.Fatalf("sleep %d was %s, want %s (%d fast)", i, d, want, fast)
		}
	}
	if last := clock.sleeps[len(clock.sleeps)-1]; last != 10*time.Minute {
		t.Fatalf("the slow pace is %s", last)
	}
}

// TestAFailedCorrectionIsTriedAgainAndTheAdministratorIsTold (fix round,
// review finding 4a/4c): a write that fails (a full or read-only /etc) is
// not the end: the status read says "uncorrected" at once, the loop tries
// again at the slow pace, and the file is corrected by itself once the cause
// is gone; the word goes away with it.
func TestAFailedCorrectionIsTriedAgainAndTheAdministratorIsTold(t *testing.T) {
	host := timerUpgradeHost(t, "", "running")
	writeTimer(t, dbremote.NFTTimerAlpha129)
	full := true
	oldWrite := dbRemoteTimerWrite
	dbRemoteTimerWrite = func(path string, data []byte, mode os.FileMode) error {
		if full {
			return errors.New("write " + filepath.Base(path) + ": no space left on device")
		}
		return oldWrite(path, data, mode)
	}
	t.Cleanup(func() { dbRemoteTimerWrite = oldWrite })
	if timerStatus(t) != transport.DatabaseRemoteFilterTimerEarlier {
		t.Fatal("before any attempt the earlier text is only earlier")
	}
	decided, waiting, failure := upgradeDatabaseRemoteTimerAttempt(0)
	if decided || waiting != "" || failure == "" {
		t.Fatalf("a failed write: decided %v, waiting %q, failure %q", decided, waiting, failure)
	}
	if readTimer(t) != dbremote.NFTTimerAlpha129 {
		t.Fatal("the earlier text was not kept")
	}
	if got := timerStatus(t); got != transport.DatabaseRemoteFilterTimerUncorrected {
		t.Fatalf("status after a failed write %q", got)
	}
	// The loop goes to the slow pace at once and heals when the cause is
	// gone.
	clock := &timerClock{at: time.Date(2026, 11, 29, 8, 0, 0, 0, time.UTC)}
	runDatabaseRemoteTimerUpgrade(clock.at, clock.now, func(d time.Duration) bool {
		clock.sleeps = append(clock.sleeps, d)
		clock.at = clock.at.Add(d)
		if len(clock.sleeps) == 2 {
			full = false
		}
		return len(clock.sleeps) < 10
	})
	if len(clock.sleeps) != 2 || clock.sleeps[0] != dbRemoteTimerSlowInterval || clock.sleeps[1] != dbRemoteTimerSlowInterval {
		t.Fatalf("sleeps %v", clock.sleeps)
	}
	if readTimer(t) != dbremote.NFTTimer() {
		t.Fatal("not corrected once the folder could be written")
	}
	if got := timerStatus(t); got != "" {
		t.Fatalf("status after the correction %q", got)
	}
	// Besides the reload only the status reads' listing of the filter.
	requireFilterUntouched(t, host, "systemctl daemon-reload", "/usr/sbin/nft list chain inet celikpanel_dbremote input")
}

// TestTheEarlierTextAfterAnHourIsSaid: the earlier text still there an hour
// after this Agent first saw it (an update that never finishes, a boot that
// never answers) is "uncorrected" too.
func TestTheEarlierTextAfterAnHourIsSaid(t *testing.T) {
	timerUpgradeHost(t, "update_running", "running")
	writeTimer(t, dbremote.NFTTimerAlpha129)
	at := time.Date(2026, 11, 29, 8, 0, 0, 0, time.UTC)
	dbRemoteTimerNow = func() time.Time { return at }
	if got := timerStatus(t); got != transport.DatabaseRemoteFilterTimerEarlier {
		t.Fatalf("at first %q", got)
	}
	at = at.Add(59 * time.Minute)
	if got := timerStatus(t); got != transport.DatabaseRemoteFilterTimerEarlier {
		t.Fatalf("after 59 minutes %q", got)
	}
	at = at.Add(time.Minute)
	if got := timerStatus(t); got != transport.DatabaseRemoteFilterTimerUncorrected {
		t.Fatalf("after an hour %q", got)
	}
}

// TestAnUnreadableTimerIsTriedAgainAndSaid: a file that cannot be read is
// not decided (the step reads it again), and the status read says so.
func TestAnUnreadableTimerIsTriedAgainAndSaid(t *testing.T) {
	host := timerUpgradeHost(t, "", "running")
	if err := os.Mkdir(databaseRemoteFilterFiles.timerPath, 0o755); err != nil {
		t.Fatal(err)
	}
	decided, waiting, failure := upgradeDatabaseRemoteTimerAttempt(0)
	if decided || waiting == "" || failure != "" {
		t.Fatalf("decided %v, waiting %q, failure %q", decided, waiting, failure)
	}
	requireFilterUntouched(t, host)
	if got := timerStatus(t); got != transport.DatabaseRemoteFilterTimerUnreadable {
		t.Fatalf("status %q", got)
	}
}

// TestAMaskedTimerIsTheOwnersDecision (fix round, review finding 5): a timer
// file that is a symlink to /dev/null or empty is what systemd loads as
// masked: it closes no cycle, so no line; the start-up step and the ordinary
// writer leave it as it is (D-022), and an apply does not fail at
// `systemctl enable --now` of it (systemd refuses that for a masked unit):
// it is not asked, and the apply goes on with the filter loaded.
func TestAMaskedTimerIsTheOwnersDecision(t *testing.T) {
	for name, mask := range map[string]func(path string) error{
		"symlink to /dev/null": func(path string) error { return os.Symlink("/dev/null", path) },
		"empty file":           func(path string) error { return os.WriteFile(path, nil, 0o644) },
	} {
		t.Run(name, func(t *testing.T) {
			host := timerUpgradeHost(t, "", "running")
			path := databaseRemoteFilterFiles.timerPath
			if err := mask(path); err != nil {
				t.Fatal(err)
			}
			before, _ := os.Lstat(path)
			if decided, waiting, failure := upgradeDatabaseRemoteTimerAttempt(0); !decided || waiting != "" || failure != "" {
				t.Fatalf("decided %v, waiting %q, failure %q", decided, waiting, failure)
			}
			requireFilterUntouched(t, host)
			if got := timerStatus(t); got != "" {
				t.Fatalf("a masked timer is a line: %q", got)
			}
			// The ordinary writer: systemd refuses to enable a masked unit.
			fake := databaseRemoteRun
			databaseRemoteRun = func(name string, args []string, stdin string) ([]byte, error) {
				if name == "systemctl" && len(args) > 0 && args[0] == "enable" && args[len(args)-1] == dbremote.NFTTimerName {
					host.calls = append(host.calls, name+" "+strings.Join(args, " "))
					return []byte("Failed to enable unit: Unit file " + path + " is masked."), errors.New("exit status 1")
				}
				return fake(name, args, stdin)
			}
			t.Cleanup(func() { databaseRemoteRun = fake })
			ports := []dbremote.NFTPort{{Port: 5432, V4: []netip.Prefix{netip.MustParsePrefix("203.0.113.7/32")}}}
			if err := writeDatabaseRemoteFilter("/usr/sbin/nft", ports); err != nil {
				t.Fatalf("the apply failed on the masked timer: %v", err)
			}
			after, err := os.Lstat(path)
			if err != nil || after.Mode() != before.Mode() || after.Size() != before.Size() {
				t.Fatalf("the masked timer was replaced: %v %v", after, err)
			}
			for _, call := range host.calls {
				if strings.Contains(call, "enable") && strings.Contains(call, dbremote.NFTTimerName) {
					t.Fatalf("the masked timer was enabled: %v", host.calls)
				}
			}
			if !host.loaded {
				t.Fatal("the filter is not loaded")
			}
		})
	}
}

// TestTheOwnersDropInsAreReadWithTheTimer (fix round, review finding 5): a
// drop-in under <timer>.d/ that sets DefaultDependencies counts, the last
// assignment by the order of the names; one that cannot be read is the line.
func TestTheOwnersDropInsAreReadWithTheTimer(t *testing.T) {
	owners := dbremote.NFTTimerAlpha129 + "# mine\n"
	for _, c := range []struct {
		name, file string
		dropIns    map[string]string
		want       string
	}{
		{"current text, a drop-in turns the default order back on", dbremote.NFTTimer(), map[string]string{"10-order.conf": "[Unit]\nDefaultDependencies=yes\n"}, transport.DatabaseRemoteFilterTimerOwnerChanged},
		{"owner's text, corrected by a drop-in", owners, map[string]string{"10-order.conf": "[Unit]\nDefaultDependencies=no\n"}, ""},
		{"the later name counts (yes)", owners, map[string]string{"10-a.conf": "[Unit]\nDefaultDependencies=no\n", "20-b.conf": "[Unit]\nDefaultDependencies=yes\n"}, transport.DatabaseRemoteFilterTimerOwnerChanged},
		{"the later name counts (no)", owners, map[string]string{"10-a.conf": "[Unit]\nDefaultDependencies=yes\n", "20-b.conf": "[Unit]\nDefaultDependencies=no\n"}, ""},
		{"a drop-in that says nothing of it", dbremote.NFTTimer(), map[string]string{"10-x.conf": "[Timer]\nOnUnitActiveSec=60s\n"}, ""},
		{"not a .conf file", dbremote.NFTTimer(), map[string]string{"10-x.conf.off": "[Unit]\nDefaultDependencies=yes\n"}, ""},
		// Second fix round (review finding 2a, 2b): a drop-in that orders the
		// timer after something, or holds a line systemd joins with the
		// next, may close the cycle whatever else it says.
		{"current text, a drop-in orders it after sysinit.target", dbremote.NFTTimer(), map[string]string{"10-order.conf": "[Unit]\nAfter=sysinit.target\n"}, transport.DatabaseRemoteFilterTimerOwnerChanged},
		{"owner's text, a drop-in turns it off but orders it after something", owners, map[string]string{"10-order.conf": "[Unit]\nDefaultDependencies=no\nAfter=network-online.target\n"}, transport.DatabaseRemoteFilterTimerOwnerChanged},
		{"owner's text, a drop-in's line is joined to the next", owners, map[string]string{"10-order.conf": "[Unit]\nDescription=x \\\nDefaultDependencies=no\n"}, transport.DatabaseRemoteFilterTimerOwnerChanged},
		{"owner's text off with After=, a drop-in cannot make it safe", strings.Replace(owners, "[Unit]\n", "[Unit]\nAfter=sysinit.target\n", 1), map[string]string{"10-order.conf": "[Unit]\nDefaultDependencies=no\n"}, transport.DatabaseRemoteFilterTimerOwnerChanged},
	} {
		t.Run(c.name, func(t *testing.T) {
			timerUpgradeHost(t, "", "running")
			writeTimer(t, c.file)
			dir := databaseRemoteFilterFiles.timerPath + ".d"
			if err := os.Mkdir(dir, 0o755); err != nil {
				t.Fatal(err)
			}
			for name, text := range c.dropIns {
				if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			if got := timerStatus(t); got != c.want {
				t.Fatalf("status %q, want %q", got, c.want)
			}
			if readTimer(t) != c.file {
				t.Fatal("the file was changed")
			}
		})
	}
	t.Run("a drop-in that cannot be read", func(t *testing.T) {
		timerUpgradeHost(t, "", "running")
		writeTimer(t, dbremote.NFTTimer())
		if err := os.MkdirAll(filepath.Join(databaseRemoteFilterFiles.timerPath+".d", "10-x.conf"), 0o755); err != nil {
			t.Fatal(err)
		}
		if got := timerStatus(t); got != transport.DatabaseRemoteFilterTimerUnreadable {
			t.Fatalf("status %q", got)
		}
	})
}

// TestTheTimersPrefixDropInsAreReadInSystemdsOrder (second fix round, review
// finding 2c): systemd also reads celikpanel-database-remote-.timer.d/,
// celikpanel-database-.timer.d/ and celikpanel-.timer.d/; a name in a more
// specific folder hides the same name in a less specific one, and all are
// applied in the order of their names.
func TestTheTimersPrefixDropInsAreReadInSystemdsOrder(t *testing.T) {
	const own, remote, database, prefix = "celikpanel-database-remote-firewall.timer.d", "celikpanel-database-remote-.timer.d", "celikpanel-database-.timer.d", "celikpanel-.timer.d"
	yes, no := "[Unit]\nDefaultDependencies=yes\n", "[Unit]\nDefaultDependencies=no\n"
	owners := strings.Replace(dbremote.NFTTimerAlpha129+"# mine\n", "[Unit]\n", "[Unit]\nDefaultDependencies=no\n", 1)
	for _, c := range []struct {
		name, file string
		dropIns    map[string]string // folder/file -> text
		want       string
	}{
		{"current text, celikpanel-.timer.d turns the order back on", dbremote.NFTTimer(), map[string]string{prefix + "/10-x.conf": yes}, transport.DatabaseRemoteFilterTimerOwnerChanged},
		{"current text, celikpanel-database-.timer.d orders it after sysinit.target", dbremote.NFTTimer(), map[string]string{database + "/10-x.conf": "[Unit]\nAfter=sysinit.target\n"}, transport.DatabaseRemoteFilterTimerOwnerChanged},
		{"owner's safe text, celikpanel-database-remote-.timer.d turns it on", owners, map[string]string{remote + "/50-x.conf": yes}, transport.DatabaseRemoteFilterTimerOwnerChanged},
		{"the same name in the own folder hides the prefix folder's", dbremote.NFTTimer(), map[string]string{own + "/10-x.conf": no, prefix + "/10-x.conf": yes}, ""},
		{"the same name in a more specific prefix folder hides the less specific", dbremote.NFTTimer(), map[string]string{remote + "/10-x.conf": "", prefix + "/10-x.conf": yes}, ""},
		{"a later name in a prefix folder counts", dbremote.NFTTimer(), map[string]string{own + "/10-a.conf": no, prefix + "/20-b.conf": yes}, transport.DatabaseRemoteFilterTimerOwnerChanged},
		{"a later name in the own folder counts", dbremote.NFTTimer(), map[string]string{prefix + "/10-a.conf": yes, own + "/20-b.conf": no}, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			timerUpgradeHost(t, "", "running")
			databaseRemoteFilterFiles.timerPath = filepath.Join(filepath.Dir(databaseRemoteFilterFiles.timerPath), dbremote.NFTTimerName)
			writeTimer(t, c.file)
			for name, text := range c.dropIns {
				path := filepath.Join(filepath.Dir(databaseRemoteFilterFiles.timerPath), name)
				if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			if got := timerStatus(t); got != c.want {
				t.Fatalf("status %q, want %q", got, c.want)
			}
		})
	}
	t.Run("a prefix folder that cannot be read", func(t *testing.T) {
		timerUpgradeHost(t, "", "running")
		databaseRemoteFilterFiles.timerPath = filepath.Join(filepath.Dir(databaseRemoteFilterFiles.timerPath), dbremote.NFTTimerName)
		writeTimer(t, dbremote.NFTTimer())
		if err := os.WriteFile(filepath.Join(filepath.Dir(databaseRemoteFilterFiles.timerPath), prefix), []byte("not a folder"), 0o644); err != nil {
			t.Fatal(err)
		}
		if got := timerStatus(t); got != transport.DatabaseRemoteFilterTimerUnreadable {
			t.Fatalf("status %q", got)
		}
	})
	if got := databaseRemoteTimerDropInDirs("/etc/systemd/system/" + dbremote.NFTTimerName); strings.Join(got, " ") != "/etc/systemd/system/"+own+" /etc/systemd/system/"+remote+" /etc/systemd/system/"+database+" /etc/systemd/system/"+prefix {
		t.Fatalf("folders %v", got)
	}
}

// TestRemovingTheLastRuleLeavesAnOwnersTimer (fix round, review finding 6):
// the last rule's removal deletes the timer file only when it is
// CelikPanel's text; an owner's file (changed or masked) stays where it is,
// stopped and disabled, while the service, the guard and the filter go.
func TestRemovingTheLastRuleLeavesAnOwnersTimer(t *testing.T) {
	ports := []dbremote.NFTPort{{Port: 5432, V4: []netip.Prefix{netip.MustParsePrefix("203.0.113.7/32")}}}
	for _, c := range []struct {
		name, text string
		masked     bool
		removed    bool
	}{
		{"CelikPanel's current text", dbremote.NFTTimer(), false, true},
		{"CelikPanel's earlier text", dbremote.NFTTimerAlpha129, false, true},
		{"the owner's text", dbremote.NFTTimerAlpha129 + "# mine\n", false, false},
		{"masked by the owner", "", true, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			host := fakeFilterHost(t)
			if err := writeDatabaseRemoteFilter("/usr/sbin/nft", ports); err != nil {
				t.Fatal(err)
			}
			path := databaseRemoteFilterFiles.timerPath
			if err := os.Remove(path); err != nil {
				t.Fatal(err)
			}
			if c.masked {
				if err := os.Symlink("/dev/null", path); err != nil {
					t.Fatal(err)
				}
			} else {
				writeTimer(t, c.text)
			}
			host.calls = nil
			if err := writeDatabaseRemoteFilter("/usr/sbin/nft", nil); err != nil {
				t.Fatal(err)
			}
			_, err := os.Lstat(path)
			if gone := errors.Is(err, os.ErrNotExist); gone != c.removed {
				t.Fatalf("removed %v, want %v (%v)", gone, c.removed, err)
			}
			if !c.removed && !c.masked && readTimer(t) != c.text {
				t.Fatal("the owner's timer was changed")
			}
			calls := strings.Join(host.calls, "\n")
			if !strings.Contains(calls, "systemctl disable --now "+dbremote.NFTTimerName) {
				t.Fatalf("the timer was not stopped and disabled: %v", host.calls)
			}
			for _, gone := range []string{databaseRemoteFilterFiles.unitPath, databaseRemoteFilterFiles.guardPath, databaseRemoteFilterFiles.nftPath} {
				if _, err := os.Stat(gone); !errors.Is(err, os.ErrNotExist) {
					t.Fatalf("%s is still there", gone)
				}
			}
			if host.loaded {
				t.Fatal("the filter is still loaded")
			}
			// Second fix round (review finding 1): without the filter's
			// service the timer closes no cycle, so the status read gives no
			// word the panel shows a line for, for as long as the file stays.
			if got := timerStatus(t); got != "" {
				t.Fatalf("status after the last rule's removal %q", got)
			}
			if !c.removed && !c.masked {
				// A rule added again writes the service: the owner's timer
				// is its line again.
				if err := writeDatabaseRemoteFilter("/usr/sbin/nft", ports); err != nil {
					t.Fatal(err)
				}
				if readTimer(t) != c.text {
					t.Fatal("the owner's timer was overwritten")
				}
				if got := timerStatus(t); got != transport.DatabaseRemoteFilterTimerOwnerChanged {
					t.Fatalf("status after a rule was added again %q", got)
				}
			}
		})
	}
	// The service unit's existence cannot be read: the line rather than
	// silence.
	t.Run("the unit cannot be read", func(t *testing.T) {
		timerUpgradeHost(t, "", "running")
		writeTimer(t, dbremote.NFTTimerAlpha129+"# mine\n")
		dir := t.TempDir()
		databaseRemoteFilterFiles.unitPath = filepath.Join(dir, "closed", "unit.service")
		if err := os.Mkdir(filepath.Join(dir, "closed"), 0o000); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(filepath.Join(dir, "closed"), 0o755) })
		if _, err := os.Stat(databaseRemoteFilterFiles.unitPath); err == nil || errors.Is(err, os.ErrNotExist) {
			t.Skipf("the folder can be read by this user (root?): %v", err)
		}
		if got := timerStatus(t); got != transport.DatabaseRemoteFilterTimerOwnerChanged {
			t.Fatalf("status %q", got)
		}
	})
	// CelikPanel's earlier text without the unit (its last rule removed by
	// an earlier release that left it): "earlier", which is no line, even
	// after an hour.
	t.Run("the earlier text without the unit", func(t *testing.T) {
		timerUpgradeHost(t, "update_running", "running")
		writeTimer(t, dbremote.NFTTimerAlpha129)
		if err := os.Remove(databaseRemoteFilterFiles.unitPath); err != nil {
			t.Fatal(err)
		}
		at := time.Date(2026, 11, 29, 8, 0, 0, 0, time.UTC)
		dbRemoteTimerNow = func() time.Time { return at }
		_ = timerStatus(t)
		at = at.Add(2 * time.Hour)
		if got := timerStatus(t); got != transport.DatabaseRemoteFilterTimerEarlier {
			t.Fatalf("status %q", got)
		}
	})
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
