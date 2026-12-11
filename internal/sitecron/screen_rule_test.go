package sitecron

import "testing"

// TestScreenScheduleAccepted (alpha.164): the screen's time is five fields of
// the screen's forms; no "@" word, whatever cron itself would make of it.
func TestScreenScheduleAccepted(t *testing.T) {
	for _, schedule := range []string{"* * * * *", "*/15 * * * *", "0 3 * * *", "*/7 2-22 * * 1,3,5", "0\t3 * * *"} {
		if !ScreenScheduleAccepted(schedule) {
			t.Fatalf("%q refused", schedule)
		}
	}
	for _, schedule := range []string{"", "@reboot", "@daily", "@hourly", "@weekly", "@monthly", "@yearly", "@annually", "@midnight",
		"* * * *", "* * * * * *", "61x * * * *", "mon * * * *", "* * * * *", "0 3 * * *\n* * * * *"} {
		if ScreenScheduleAccepted(schedule) {
			t.Fatalf("%q accepted", schedule)
		}
	}
}

// TestScreenCommandGiven: an empty command or one of white space only is no
// command.
func TestScreenCommandGiven(t *testing.T) {
	for _, command := range []string{"", " ", "\t", " \t  "} {
		if ScreenCommandGiven(command) {
			t.Fatalf("%q counted as a command", command)
		}
	}
	if !ScreenCommandGiven(" /usr/bin/true") {
		t.Fatal("a command was not counted")
	}
}

// TestAnEmptyCommandLineAlreadyInTheFileDoesNotStopTheOthers: the line the
// alpha.163 lab's slip left in a task file ("* * * * * ") is kept as it is
// (nothing deletes an owner's line), is not a task and is reported among the
// lines that do not run (reason "empty"); every other line is rendered as
// before.
func TestAnEmptyCommandLineAlreadyInTheFileDoesNotStopTheOthers(t *testing.T) {
	text := "MAILTO=\n0 3 * * * /usr/bin/backup\n* * * * * \n*/5 * * * * /usr/bin/php /srv/cron.php\n@reboot /usr/bin/start-once\n"
	c := Parse(text)
	jobs := c.Jobs()
	if len(jobs) != 3 || jobs[0].Command != "/usr/bin/backup" || jobs[1].Command != "/usr/bin/php /srv/cron.php" || !jobs[2].Spec.Reboot {
		t.Fatalf("jobs=%+v", jobs)
	}
	bad := c.Untranslatable()
	if len(bad) != 1 || bad[0].Line != 3 || bad[0].Raw != "* * * * * " || bad[0].Reason != ReasonEmpty {
		t.Fatalf("not run=%+v", bad)
	}
}
