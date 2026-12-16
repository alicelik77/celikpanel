package main

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/sitecron"
	"github.com/alicelik/celikpanel/internal/sitesandbox"
)

// The R4b correction round's tests of a site's task units (the security
// review's S2, the lifecycle review's 1).

// r4bFixTimerBody is the timer text applySiteTimers renders for task.
func r4bFixTimerBody(t *testing.T, task siteTimerTask) string {
	t.Helper()
	target := taskTestTarget()
	body, err := sitecron.TimerText(sitecron.Unit{SiteID: target.SiteID, N: task.N, TaskID: task.Key, Domain: target.Domain,
		Account: target.Account, Group: target.Group, Home: target.Home, Shell: "/bin/sh", Spec: task.Entry.Spec, Line: task.Entry.Line,
		SliceFile: "/etc/systemd/system/" + sitesandbox.SliceName(target.SiteID)})
	if err != nil {
		t.Fatal(err)
	}
	return body
}

// TestARewriteThatChangesOnlyATimersDescriptionRestartsNoTimer (the lifecycle
// review's 1): the update renders every task again (render version 4) and the
// timer's comment and Description change (the site's number in place of its
// domain). systemd reads the new text at the daemon-reload; the timer is not
// restarted, so an @reboot task's elapsed timer does not run the task a second
// time, nor does an ordinary task's timer start over. A changed schedule (its
// [Timer] section) still restarts a running timer.
func TestARewriteThatChangesOnlyATimersDescriptionRestartsNoTimer(t *testing.T) {
	host := useTaskTestHost(t)
	target := taskTestTarget()
	crontab := "17 3 * * * php artisan schedule:run\n@reboot /usr/bin/true\n"
	result, err := applySiteTimers(target, crontab)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Tasks) != 2 || !result.Tasks[1].Entry.Spec.Reboot {
		t.Fatalf("tasks %+v", result.Tasks)
	}
	// What an earlier release wrote: the same schedule, the domain in the
	// comment and Description (written as CelikPanel's own unchanged file).
	earlier := func(change func(string) string) {
		for _, task := range result.Tasks {
			body := r4bFixTimerBody(t, task)
			old := change(body)
			if old == body {
				t.Fatalf("the earlier text of %s is the same as this release's", task.Unit)
			}
			f := managedTaskFile{kind: siteTaskTimerKind, path: filepath.Join(host.unitDir, task.Unit+".timer"), body: old, unit: true, header: true}
			if _, _, err := applyTaskFile(f, target.GID); err != nil {
				t.Fatal(err)
			}
		}
	}
	earlier(func(body string) string {
		body = strings.Replace(body, "of site 7", "of shop.example.test", -1)
		return strings.Replace(body, "Description=CelikPanel task", "Description=CelikPanel scheduled task", 1)
	})
	before := host.count("try-restart")
	reloads := host.count("daemon-reload")
	if _, err := applySiteTimers(target, crontab); err != nil {
		t.Fatal(err)
	}
	if got := host.count("try-restart") - before; got != 0 {
		t.Fatalf("a rewrite of the Description restarted %d timers: %v", got, host.calls)
	}
	if host.count("daemon-reload") == reloads {
		t.Fatal("the rewritten timers were not read again by systemd")
	}
	for _, task := range result.Tasks {
		if text := readTaskFile(t, filepath.Join(host.unitDir, task.Unit+".timer")); strings.Contains(text, "shop.example.test") {
			t.Fatalf("%s kept the domain:\n%s", task.Unit, text)
		}
	}
	// A changed schedule: both running timers are restarted, once each.
	earlier(func(body string) string { return strings.Replace(body, "AccuracySec=1s", "AccuracySec=1min", 1) })
	before = host.count("try-restart")
	if _, err := applySiteTimers(target, crontab); err != nil {
		t.Fatal(err)
	}
	for _, task := range result.Tasks {
		if host.count("try-restart "+task.Unit+".timer") != 1 {
			t.Fatalf("%s.timer with a changed schedule was not restarted once: %v", task.Unit, host.calls)
		}
	}
	if got := host.count("try-restart") - before; got != 2 {
		t.Fatalf("%d restarts, want 2", got)
	}
}

// TestTheTimerSectionIsTheScheduleOnly: the compared part is the [Timer]
// section's lines, not the comments, the Description or [Install].
func TestTheTimerSectionIsTheScheduleOnly(t *testing.T) {
	a := "# one\n[Unit]\nDescription=a\n\n[Timer]\nOnBootSec=1min\nAccuracySec=1s\n\n[Install]\nWantedBy=timers.target\n"
	b := "# two\r\n[Unit]\r\nDescription=b\r\n\r\n[Timer]\r\n# comment\r\nOnBootSec=1min\r\nAccuracySec=1s\r\n[Install]\r\nWantedBy=x\r\n"
	if timerSection(a) != timerSection(b) || timerSection(a) != "OnBootSec=1min\nAccuracySec=1s\n" {
		t.Fatalf("%q / %q", timerSection(a), timerSection(b))
	}
	if timerSection(a) == timerSection(strings.Replace(a, "OnBootSec=1min", "OnCalendar=daily", 1)) {
		t.Fatal("a changed schedule is not seen")
	}
}

// TestATasksTimersAreNotWrittenWhenItsAccountFilesCannotBe (the security
// review's S2): the Agent writes the account's filtered files before a task's
// units; when it cannot, no unit or timer of the site is written, nothing is
// switched on and the save names the reason.
func TestATasksTimersAreNotWrittenWhenItsAccountFilesCannotBe(t *testing.T) {
	host := useTaskTestHost(t)
	old := siteTaskAccountView
	t.Cleanup(func() { siteTaskAccountView = old })
	var asked []string
	siteTaskAccountView = func(account string) error {
		asked = append(asked, account)
		return errors.New("read-only file system")
	}
	_, err := applySiteTimers(taskTestTarget(), "17 3 * * * php artisan schedule:run\n")
	if err == nil || !strings.Contains(err.Error(), "account_view_unwritten") || !strings.Contains(err.Error(), "read-only file system") {
		t.Fatalf("err = %v", err)
	}
	if strings.Join(asked, ",") != taskTestAccount {
		t.Fatalf("asked for %v", asked)
	}
	if units := host.unitFiles(t); len(units) != 0 {
		t.Fatalf("units written: %v", units)
	}
	if host.count("enable") != 0 || host.count("daemon-reload") != 0 {
		t.Fatalf("something was switched on: %v", host.calls)
	}
}

// TestATaskServiceDeniesEveryPortWhereTheAgentSaysSystemdEnforcesIt (the
// security review's S2): the Agent passes its capability read to the task's
// unit: SocketBindDeny=any where systemd enforces it, no SocketBind line where
// it does not.
func TestATaskServiceDeniesEveryPortWhereTheAgentSaysSystemdEnforcesIt(t *testing.T) {
	for _, enforced := range []bool{true, false} {
		t.Run(map[bool]string{true: "enforced", false: "not enforced"}[enforced], func(t *testing.T) {
			host := useTaskTestHost(t)
			old := siteTaskSocketBind
			t.Cleanup(func() { siteTaskSocketBind = old })
			siteTaskSocketBind = func() bool { return enforced }
			if _, err := applySiteTimers(taskTestTarget(), "17 3 * * * php artisan schedule:run\n"); err != nil {
				t.Fatal(err)
			}
			service := readTaskFile(t, filepath.Join(host.unitDir, "celikcron-7-1.service"))
			if got := strings.Contains(service, "\nSocketBindDeny=any\n"); got != enforced {
				t.Fatalf("SocketBindDeny=any written %v:\n%s", got, service)
			}
			if !enforced && strings.Contains(service, "SocketBind") {
				t.Fatalf("a SocketBind line was written:\n%s", service)
			}
		})
	}
}
