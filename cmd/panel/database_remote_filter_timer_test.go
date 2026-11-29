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
			if strings.HasPrefix(problem.Kind, "database_remote_filter_timer") {
				out = append(out, problem)
			}
		}
		return out
	}
	admin := dbrCaller(dbrAdmin, roleAdmin)
	for _, c := range []struct {
		state, kind string
	}{
		{"", ""},
		// The correction waits for the update or the boot: no line yet.
		{transport.DatabaseRemoteFilterTimerEarlier, ""},
		// Fix round (review finding 4c): CelikPanel's earlier text it could
		// not correct, and a file that cannot be read, are lines too.
		{transport.DatabaseRemoteFilterTimerUncorrected, "database_remote_filter_timer_uncorrected"},
		{transport.DatabaseRemoteFilterTimerUnreadable, "database_remote_filter_timer_unreadable"},
		{transport.DatabaseRemoteFilterTimerOwnerChanged, "database_remote_filter_timer"},
		// A word this panel does not know is no line.
		{"a_later_word", ""},
		{"", ""}, // the owner corrected it: the line goes by itself
	} {
		state = c.state
		p.probeDatabaseRemoteFilter(context.Background())
		got := lines()
		if (c.kind != "") != (len(got) == 1) || len(got) > 1 {
			t.Fatalf("state %q: lines %+v", c.state, got)
		}
		view := dbrCall(p, admin, http.MethodGet, "/api/v1/database-remote/server", "")
		wantView := `"filter_timer":""`
		if c.kind != "" {
			wantView = `"filter_timer":"` + c.state + `"`
			problem := got[0]
			if problem.Key != c.kind || problem.Kind != c.kind || problem.Actor != "administrator" || problem.Severity != "warning" ||
				problem.Subject != "/etc/systemd/system/celikpanel-database-remote-firewall.timer" ||
				problem.Action.Kind != "open" || problem.Action.To != "/security#outside-connections" {
				t.Fatalf("the line: %+v", problem)
			}
		}
		if view.Code != http.StatusOK || !strings.Contains(view.Body.String(), wantView) {
			t.Fatalf("state %q: view %d %s", c.state, view.Code, view.Body.String())
		}
	}
	for _, kind := range databaseRemoteFilterTimerKinds {
		if _, ordered := problemKindOrder[kind]; !ordered {
			t.Fatalf("the kind %s has no place in the order", kind)
		}
		// The alert mail says it in both languages, not the general sentence.
		en, tr := alertLine(pendingAlertMail{kind: kind, subject: "/etc/systemd/system/celikpanel-database-remote-firewall.timer"})
		if !strings.Contains(en, "half-started") || !strings.Contains(en, "celikpanel-database-remote-firewall.timer") || !strings.Contains(tr, "yarı açılmış") {
			t.Fatalf("the alert of %s: %q / %q", kind, en, tr)
		}
	}
	// What each says it does by itself is what the Agent does.
	en, tr := alertLine(pendingAlertMail{kind: "database_remote_filter_timer_uncorrected", subject: "/x.timer"})
	if !strings.Contains(en, "every ten minutes") || !strings.Contains(en, "journalctl -u celikpanel-agent") || !strings.Contains(tr, "her on dakikada bir") {
		t.Fatalf("the uncorrected alert: %q / %q", en, tr)
	}
	en, tr = alertLine(pendingAlertMail{kind: "database_remote_filter_timer_unreadable", subject: "/x.timer"})
	// Second fix round (review finding 4a): it may be one of its drop-in files.
	if !strings.Contains(en, "not known") || !strings.Contains(tr, "bilinmiyor") ||
		!strings.Contains(en, "timer file /x.timer or one of its drop-in files") || !strings.Contains(tr, "ek dosyalarından (drop-in) birini") {
		t.Fatalf("the unreadable alert: %q / %q", en, tr)
	}
}
