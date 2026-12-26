package main

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

// An empty log is shown as empty: journalctl is asked quietly, so its own
// English "-- No entries --" never stands on the screen as a log line.
func TestAnEmptyJournalHasNoLines(t *testing.T) {
	dir := t.TempDir()
	standIn := "#!/bin/sh\ncase \" $* \" in *\" -q \"*) ;; *) echo '-- No entries --' ;; esac\n"
	if err := os.WriteFile(filepath.Join(dir, "journalctl"), []byte(standIn), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	var resp ServiceJournalResponse
	if err := (&Agent{}).ServiceJournal(&ServiceJournalRequest{Unit: "redis-server.service"}, &resp); err != nil || resp.Error != "" || len(resp.Lines) != 0 {
		t.Fatalf("resp=%+v err=%v", resp, err)
	}
	// The build and deploy logs that reach a page unfiltered ask the same way.
	unquiet := regexp.MustCompile(`"-n", "[0-9]+", "--no-pager"`)
	for _, file := range []string{"git_deploy.go", "node_site_install.go", "runtime_python.go", "sandbox_units.go"} {
		source, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if unquiet.Match(source) {
			t.Errorf("%s asks for a journal without -q", file)
		}
	}
}
