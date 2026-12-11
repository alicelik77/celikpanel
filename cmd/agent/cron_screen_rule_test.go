package main

import (
	"errors"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// TestATaskWithoutACommandOrWithAnAtWordTouchesNothing (alpha.164, the
// alpha.163 lab): the Agent refuses an empty command (or one of white space
// only) and a time with an "@" word before its store is decided, read or
// written, for a new and a changed task; the Panel answers both in words.
func TestATaskWithoutACommandOrWithAnAtWordTouchesNothing(t *testing.T) {
	touched := errors.New("the store was touched")
	store := cronStore{
		resolve: func() (cronStore, error) { t.Error("resolved"); return cronStore{}, touched },
		read:    func() (string, error) { t.Error("read"); return "", touched },
		write:   func(string, string, []string) error { t.Error("written"); return touched },
	}
	for _, command := range []string{"", " ", "\t", "  \t "} {
		add := addCronJobIn(store, "site_user", &AddCronJobRequest{Schedule: "* * * * *", Command: command, Version: "v"})
		change := updateCronJobIn(store, "site_user", &UpdateCronJobRequest{ID: "x", Schedule: "* * * * *", Command: command, Version: "v"})
		for name, err := range map[string]error{"add": add, "change": change} {
			if err == nil || err.Error() != transport.CronCommandEmpty {
				t.Fatalf("%s %q: %v", name, command, err)
			}
		}
	}
	for _, schedule := range []string{"@reboot", "@daily"} {
		add := addCronJobIn(store, "site_user", &AddCronJobRequest{Schedule: schedule, Command: "/usr/bin/true", Version: "v"})
		change := updateCronJobIn(store, "site_user", &UpdateCronJobRequest{ID: "x", Schedule: schedule, Command: "/usr/bin/true", Version: "v"})
		for name, err := range map[string]error{"add": add, "change": change} {
			if err == nil || !strings.HasPrefix(err.Error(), "invalid cron schedule:") {
				t.Fatalf("%s %q: %v", name, schedule, err)
			}
		}
	}
}
