package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/sitecron"
	"github.com/alicelik/celikpanel/internal/transport"
)

// 16 December 2026, lab of 15 December (scheduled tasks, item 1): a task
// "date +%F ..." added on a moved site could not be edited (409 "not made in
// CelikPanel"), and "%" ended its command as cron would. A task added after
// the move is CelikPanel's and is edited; "%" is an ordinary character: the
// task is stored, listed, edited and run exactly as written.
func TestAPercentTaskRoundTripsOnAMovedSite(t *testing.T) {
	host := useTaskTestHost(t)
	host.startWith(t, moveTaskCrontab)
	if resp := moveTasks(t); resp.Outcome != transport.SiteTasksMoved {
		t.Fatalf("%+v", resp)
	}
	store := siteTaskStore(taskTestTarget())
	const command = `date +%F > "backup-$(date +%H%M).txt" \%literal`
	list := func() ListCronJobsResponse {
		var resp ListCronJobsResponse
		if err := listSiteTasks(taskTestTarget(), &resp); err != nil {
			t.Fatal(err)
		}
		return resp
	}
	find := func(resp ListCronJobsResponse) CronJob {
		for _, job := range resp.Jobs {
			if strings.HasPrefix(job.Command, "date ") {
				return job
			}
		}
		t.Fatalf("the task is not listed: %+v", resp.Jobs)
		return CronJob{}
	}
	if err := addCronJobIn(store, taskTestAccount, &AddCronJobRequest{Schedule: "0 5 * * *", Command: command, Version: list().Version}); err != nil {
		t.Fatal(err)
	}
	before := list()
	job := find(before)
	if job.Command != command || job.Schedule != "0 5 * * *" || job.OutsidePanel {
		t.Fatalf("listed %+v", job)
	}

	// The edit the lab could not make: the time changes, the command stays.
	if err := updateCronJobIn(store, taskTestAccount, &UpdateCronJobRequest{ID: job.ID, Schedule: "30 6 * * *", Command: job.Command, Enabled: true, Version: before.Version}); err != nil {
		t.Fatalf("a task added after the move could not be edited: %v", err)
	}
	after := list()
	edited := find(after)
	if edited.Command != command || edited.Schedule != "30 6 * * *" {
		t.Fatalf("after the edit %+v", edited)
	}
	source, _ := readSiteTaskSource(7)
	if !strings.Contains(source.Crontab, "\n30 6 * * * "+command+"\n") {
		t.Fatalf("task file:\n%s", source.Crontab)
	}

	// The rendered unit and script: the whole command, no standard input.
	// (The crontab's own rule for lines not made in CelikPanel is covered by
	// cron_outside_fix_test.go and cron_outside_round2_test.go.)
	n := 0
	for _, unit := range host.unitFiles(t) {
		if !strings.HasSuffix(unit, ".service") {
			continue
		}
		body := readTaskFile(t, filepath.Join(host.unitDir, unit))
		if strings.Contains(body, "Made from line ") && strings.Contains(body, "celikpanel-task: "+edited.ID) {
			if strings.Contains(body, "StandardInput=") {
				t.Fatalf("the task got a standard input:\n%s", body)
			}
			n, _ = strconv.Atoi(strings.TrimSuffix(strings.TrimPrefix(unit, "celikcron-7-"), ".service"))
		}
	}
	if n == 0 {
		t.Fatalf("no unit for the task: %v", host.unitFiles(t))
	}
	script := readTaskFile(t, sitecron.ScriptPath(7, n))
	if !strings.HasSuffix(script, "\n"+command+"\n") {
		t.Fatalf("script:\n%s", script)
	}
	if _, err := os.Stat(sitecron.InputPath(7, n)); !os.IsNotExist(err) {
		t.Fatalf("an input file was written: %v", err)
	}
}
