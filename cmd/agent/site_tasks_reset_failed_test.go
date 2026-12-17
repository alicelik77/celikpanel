package main

import (
	"bytes"
	"errors"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Beta lab A.8 (17 December 2026): a task whose unit had failed was removed
// through the screen, and `systemctl --failed` kept "celikcron-2-3.service
// not-found failed" (the server read "degraded") until the owner ran
// reset-failed by hand. A removed task's service now has its failed state
// reset with the removal, after its file is gone and systemd reloaded; a
// failure of that reset is a journal line, never a failed removal.
func TestARemovedTaskLeavesNoFailedUnit(t *testing.T) {
	for _, test := range []struct {
		name    string
		answer  string
		fail    bool
		journal bool
	}{
		{"the reset succeeds", "", false, false},
		{"systemd holds nothing for the unit", "Failed to reset failed state of unit celikcron-7-1.service: Unit celikcron-7-1.service not loaded.", true, false},
		{"the reset fails", "Failed to reset failed state of unit celikcron-7-1.service: Access denied", true, true},
		{"the reset fails without a word", "", true, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			host := useTaskTestHost(t)
			inner := siteTaskSystemctl
			var resets []string
			siteTaskSystemctl = func(args ...string) ([]byte, error) {
				if len(args) > 0 && args[0] == "reset-failed" {
					host.mu.Lock()
					host.calls = append(host.calls, strings.Join(args, " "))
					host.mu.Unlock()
					resets = append(resets, strings.Join(args[1:], " "))
					if test.fail {
						return []byte(test.answer), errors.New("exit status 1")
					}
					return nil, nil
				}
				return inner(args...)
			}
			var journal bytes.Buffer
			oldOut, oldFlags := log.Writer(), log.Flags()
			log.SetOutput(&journal)
			log.SetFlags(0)
			t.Cleanup(func() { log.SetOutput(oldOut); log.SetFlags(oldFlags) })

			target := taskTestTarget()
			both := "17 3 * * * php artisan schedule:run\n*/30 * * * * /usr/bin/true\n"
			if _, err := applySiteTimers(target, both); err != nil {
				t.Fatal(err)
			}
			if len(resets) != 0 {
				t.Fatalf("a save that removed nothing reset %v", resets)
			}
			if _, err := applySiteTimers(target, "*/30 * * * * /usr/bin/true\n"); err != nil {
				t.Fatalf("the removal failed: %v", err)
			}
			if len(resets) != 1 || resets[0] != "celikcron-7-1.service" {
				t.Fatalf("resets %v, want the removed task's service once", resets)
			}
			if _, err := os.Stat(filepath.Join(host.unitDir, "celikcron-7-1.service")); !os.IsNotExist(err) {
				t.Fatalf("the removed task's unit stayed: %v", err)
			}
			// The reset comes after the file is gone and systemd reloaded:
			// nothing can make the unit failed again before it.
			joined := strings.Join(host.calls, "|")
			if !strings.Contains(joined, "daemon-reload|reset-failed celikcron-7-1.service") {
				t.Fatalf("calls %v", host.calls)
			}
			if logged := strings.Contains(journal.String(), "could not be reset (the removal is done)"); logged != test.journal {
				t.Fatalf("journal line %v, want %v: %q", logged, test.journal, journal.String())
			}

			// Deleting the site resets every task service it had, in one call.
			resets = nil
			if _, err := removeSiteTasks(taskTestSite); err != nil {
				t.Fatal(err)
			}
			if len(resets) != 1 || resets[0] != "celikcron-7-2.service" {
				t.Fatalf("site deletion resets %v", resets)
			}
			if files := host.unitFiles(t); len(files) != 0 {
				t.Fatalf("units left %v", files)
			}
		})
	}
}
