package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

// Slice C1 (1 December 2026), part 5: the first minutes after a start. Every
// role's status says "opening" while the step that lets 1924 in has not
// ended and CelikPanel's firewall does not let it in yet, and "not let in"
// after the step ended without it; the retry is one minute. Test values only.
func TestDBToolsStatusSaysOpeningForEveryRole(t *testing.T) {
	f := newDoorFixture(t)
	var reads atomic.Int32
	applied := false
	enabled := true
	status := dbToolsFirewallStatus
	dbToolsFirewallStatus = func(*Panel, context.Context) (transport.FirewallStatusResponse, error) {
		reads.Add(1)
		answer := transport.FirewallStatusResponse{Enabled: enabled, TCPPorts: []int{22, 443, 1923}}
		if applied {
			answer.TCPPorts = append(answer.TCPPorts, 1924)
		}
		return answer, nil
	}
	t.Cleanup(func() { dbToolsFirewallStatus = status })
	read := func(user int) dbToolsStatusAnswer {
		request := httptest.NewRequest(http.MethodGet, "https://"+doorHost+":1923"+dbToolsAPIRoot+"/status", nil)
		request.AddCookie(panelCookie(f.tokens[user]))
		recorder := httptest.NewRecorder()
		f.api.ServeHTTP(recorder, request)
		var answer dbToolsStatusAnswer
		if recorder.Code != http.StatusOK || json.Unmarshal(recorder.Body.Bytes(), &answer) != nil {
			t.Fatalf("status for %d: %d", user, recorder.Code)
		}
		return answer
	}
	fresh := func() {
		f.panel.dbTools.firewall.mu.Lock()
		f.panel.dbTools.firewall.observedAt = time.Time{}
		f.panel.dbTools.firewall.mu.Unlock()
	}
	roles := []int{doorAdminID, doorResellerID, doorCustomerID}

	// Before the step starts (or with nothing to say): nothing, no read.
	for _, user := range roles[1:] {
		if got := read(user); got.Opening || got.NotLetIn {
			t.Fatalf("before the step, %d: %+v", user, got)
		}
	}
	if reads.Load() != 0 {
		t.Fatalf("a customer's or reseller's status read the firewall %d times with nothing to say", reads.Load())
	}
	// The step runs and 1924 is not let in yet: "opening", for every role;
	// the firewall is read at most once a minute for all of them.
	f.panel.dbTools.firewall.setStepRunning(true)
	for _, user := range roles {
		if got := read(user); !got.Opening || got.NotLetIn {
			t.Fatalf("opening, %d: %+v", user, got)
		}
	}
	if reads.Load() != 1 {
		t.Fatalf("the firewall was read %d times for three statuses within a minute", reads.Load())
	}
	// Let in meanwhile (or the firewall off): not "opening".
	applied = true
	fresh()
	if got := read(doorCustomerID); got.Opening {
		t.Fatalf("let in: %+v", got)
	}
	applied, enabled = false, false
	fresh()
	if got := read(doorCustomerID); got.Opening {
		t.Fatalf("firewall off: %+v", got)
	}
	enabled = true
	// The step ended without letting 1924 in: "not let in", for every role,
	// until a read shows it let in.
	f.panel.dbTools.firewall.setStepRunning(false)
	f.panel.dbTools.firewall.set(dbToolsFirewallNotOpened, time.Now())
	fresh()
	for _, user := range roles {
		if got := read(user); got.Opening || !got.NotLetIn {
			t.Fatalf("not let in, %d: %+v", user, got)
		}
	}
	applied = true
	fresh()
	if got := read(doorCustomerID); got.NotLetIn {
		t.Fatalf("let in by the administrator: %+v", got)
	}
	// While the door does not listen the conflict's own line speaks.
	f.panel.dbTools.firewall.setStepRunning(true)
	applied = false
	fresh()
	f.panel.dbTools.listener.state, f.panel.dbTools.listener.cause = dbToolsStateConflict, dbToolsCauseOther
	if got := read(doorCustomerID); got.Opening || got.NotLetIn {
		t.Fatalf("door held: %+v", got)
	}
}

// The step says it runs from its start to its end; its retry is five minutes
// again (fix round 1 after the first review, point 7: an attempt holds the
// panel's mutation lock, so a person's change may be told "busy"), its first
// wait three, its window about an hour.
func TestDBToolsFirewallStepSaysWhileItRuns(t *testing.T) {
	if dbToolsFirewallRetry != 5*time.Minute || dbToolsFirewallFirstWait != 3*time.Minute ||
		time.Duration(dbToolsFirewallAttempts)*dbToolsFirewallRetry < time.Hour {
		t.Fatalf("retry %v, first wait %v, attempts %d", dbToolsFirewallRetry, dbToolsFirewallFirstWait, dbToolsFirewallAttempts)
	}
	p := &Panel{}
	release := make(chan struct{})
	sleep, quiet := dbToolsFirewallSleep, dbToolsFirewallQuiet
	dbToolsFirewallSleep = func(time.Duration) { <-release }
	dbToolsFirewallQuiet = func(*Panel, context.Context) bool { return false }
	t.Cleanup(func() { dbToolsFirewallSleep, dbToolsFirewallQuiet = sleep, quiet })
	p.startDBToolsFirewallStep(time.Now().Add(-time.Hour))
	if !p.dbTools.firewall.running() {
		t.Fatal("the step does not say it runs")
	}
	close(release)
	deadline := time.Now().Add(5 * time.Second)
	for p.dbTools.firewall.running() && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if p.dbTools.firewall.running() {
		t.Fatal("the step still says it runs after it ended")
	}
}
