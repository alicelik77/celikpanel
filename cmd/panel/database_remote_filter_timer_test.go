package main

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

// alpha.151: a filter timer the server's owner changed (and that keeps the
// boot ordering cycle) is one line in Problems now and on the card of
// connections from outside; every other state of the timer is no line.
func TestAnOwnersFilterTimerIsOneLineForTheAdministrator(t *testing.T) {
	p := newDatabaseRemotePanel(t)
	recorder := &databaseRemoteRecorder{}
	recorder.install(t)
	t.Cleanup(func() {
		databaseRemoteMemory.mu.Lock()
		databaseRemoteMemory.filterTimer = ""
		databaseRemoteMemory.mu.Unlock()
	})
	state := ""
	databaseRemoteStatusFromAgent = func(*Panel, context.Context, transport.DatabaseRemoteStatusRequest) (transport.DatabaseRemoteResponse, error) {
		return transport.DatabaseRemoteResponse{NFTAvailable: true, FilterTimer: state}, nil
	}
	lines := func() []monitoringProblem {
		var out []monitoringProblem
		for _, problem := range p.collectMonitoringProblems(context.Background(), time.Now()).Problems {
			if problem.Kind == "database_remote_filter_timer" {
				out = append(out, problem)
			}
		}
		return out
	}
	admin := dbrCaller(dbrAdmin, roleAdmin)
	for _, c := range []struct {
		state string
		line  bool
	}{
		{"", false},
		{transport.DatabaseRemoteFilterTimerEarlier, false},
		{transport.DatabaseRemoteFilterTimerUnreadable, false},
		{transport.DatabaseRemoteFilterTimerOwnerChanged, true},
		{"", false}, // the owner corrected it: the line goes by itself
	} {
		state = c.state
		p.probeDatabaseRemoteFilter(context.Background())
		got := lines()
		if c.line != (len(got) == 1) || len(got) > 1 {
			t.Fatalf("state %q: lines %+v", c.state, got)
		}
		view := dbrCall(p, admin, http.MethodGet, "/api/v1/database-remote/server", "")
		wantView := `"filter_timer":""`
		if c.line {
			wantView = `"filter_timer":"owner_changed"`
			problem := got[0]
			if problem.Key != "database_remote_filter_timer" || problem.Actor != "administrator" || problem.Severity != "warning" ||
				problem.Subject != "/etc/systemd/system/celikpanel-database-remote-firewall.timer" ||
				problem.Action.Kind != "open" || problem.Action.To != "/security#outside-connections" {
				t.Fatalf("the line: %+v", problem)
			}
		}
		if view.Code != http.StatusOK || !strings.Contains(view.Body.String(), wantView) {
			t.Fatalf("state %q: view %d %s", c.state, view.Code, view.Body.String())
		}
	}
	if _, ordered := problemKindOrder["database_remote_filter_timer"]; !ordered {
		t.Fatal("the kind has no place in the order")
	}
	// The alert mail says it in both languages, not the general sentence.
	en, tr := alertLine(pendingAlertMail{kind: "database_remote_filter_timer", subject: "/etc/systemd/system/celikpanel-database-remote-firewall.timer"})
	if !strings.Contains(en, "half-started") || !strings.Contains(en, "celikpanel-database-remote-firewall.timer") || !strings.Contains(tr, "yarı açılmış") {
		t.Fatalf("the alert: %q / %q", en, tr)
	}
}
