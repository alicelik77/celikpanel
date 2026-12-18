package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

// Lab of 17 December 2026 (Debian 13): PowerDNS installed from Server -> DNS
// while unattended-upgrades held dpkg. The switch committed, its firewall step
// was refused as busy, port 53 stayed closed after apt ended, and a new switch
// answered 500. These tests pin the three corrections.

func busyFollowUpResult() dnsEnginePostCommitResult {
	return dnsEnginePostCommitResult{
		FirewallErr: fmt.Errorf("apply firewall policy: %w", &hostMutationBusyError{reason: "package_manager_active"}),
	}
}

// installPDNSWithPendingFollowUp installs PowerDNS whose firewall step fails,
// so the change is committed and its follow-up stays pending.
func installPDNSWithPendingFollowUp(t *testing.T) (*Panel, *dnsEngineTestAgent) {
	t.Helper()
	panel := newDNSPanelForTest(t)
	setDNSIdentityForTest(t, panel, "standalone")
	agent := newDNSEngineTestAgent()
	agent.firewallEnabled = true
	agent.firewallError = "firewall step refused"
	attachDNSEngineTestAgent(t, panel, agent)
	scheduler := panel.dnsPendingPublications()
	scheduler.jitter = func(d time.Duration) time.Duration { return d }
	preview, recorder := requestDNSEnginePreview(t, panel, transport.DNSEnginePowerDNS, nil, 0)
	if recorder.Code != http.StatusOK || len(preview.Blockers) != 0 {
		t.Fatalf("preview status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	commit := commitDNSEngineSwitch(
		t, panel, strings.Repeat("f", 32), transport.DNSEnginePowerDNS, nil, 0, preview.PreviewToken, false,
	)
	if commit.Code != http.StatusBadGateway {
		t.Fatalf("install status=%d body=%s", commit.Code, commit.Body.String())
	}
	requirePendingFollowUp(t, panel, true)
	return panel, agent
}

func requirePendingFollowUp(t *testing.T, panel *Panel, want bool) {
	t.Helper()
	marker, err := readDNSEngineOperationMarker(context.Background(), panel.db.GetDB())
	if err != nil {
		t.Fatal(err)
	}
	pending := marker != nil && marker.Phase == dnsEngineOperationPostCommit
	if pending != want {
		t.Fatalf("pending follow-up = %t, want %t (marker %+v)", pending, want, marker)
	}
}

// pendingFollowUpSwitchID is the change the pending marker names.
func pendingFollowUpSwitchID(t *testing.T, panel *Panel) string {
	t.Helper()
	marker, err := readDNSEngineOperationMarker(context.Background(), panel.db.GetDB())
	if err != nil || marker == nil || marker.SwitchID == "" {
		t.Fatalf("pending marker = %+v, %v", marker, err)
	}
	return marker.SwitchID
}

func agentCalls(agent *dnsEngineTestAgent) (firewall, switches int) {
	agent.mu.Lock()
	defer agent.mu.Unlock()
	return agent.firewallCalls, agent.switchCalls
}

// Only a follow-up refused because the host was busy is re-run by itself.
// Mutation: returning true for any failure in dnsEngineFollowUpRefusedBusy
// fails the second and third cases; the looser hostMutationRefusedAsBusy
// alone (the rule before the review's S1) fails the joined case.
func TestDNSEngineFollowUpBusyClassification(t *testing.T) {
	other := errors.New("apply firewall policy: nft: syntax error")
	for _, test := range []struct {
		name   string
		result dnsEnginePostCommitResult
		want   bool
	}{
		{"firewall refused as busy", busyFollowUpResult(), true},
		{"firewall failed otherwise", dnsEnginePostCommitResult{FirewallErr: other}, false},
		{"busy firewall beside a failed scan", dnsEnginePostCommitResult{FirewallErr: busyFollowUpResult().FirewallErr, ScanErr: other}, false},
		{"busy refusal joined with another failure", dnsEnginePostCommitResult{FirewallErr: errors.Join(busyFollowUpResult().FirewallErr, other)}, false},
		{"nothing failed", dnsEnginePostCommitResult{}, false},
	} {
		if got := dnsEngineFollowUpRefusedBusy(test.result); got != test.want {
			t.Errorf("%s: busy = %t, want %t", test.name, got, test.want)
		}
	}
}

// A new DNS server change while the follow-up is pending is refused with a
// coded sentence, not 500, and starts nothing; once the follow-up can finish,
// the next request finishes it first and goes on. Mutation: removing the
// finishPendingDNSEngineFollowUpLocked step in handleDNSEngineSwitch brings
// back the 500 ("persist DNS engine switch: another DNS engine post-commit
// operation is pending").
func TestDNSEngineNewSwitchFinishesOrNamesThePendingFollowUp(t *testing.T) {
	panel, agent := installPDNSWithPendingFollowUp(t)
	state, err := readDNSEngineDBState(context.Background(), panel.db.GetDB())
	if err != nil {
		t.Fatal(err)
	}
	_, switchesBefore := agentCalls(agent)
	preview, recorder := requestDNSEnginePreview(t, panel, transport.DNSEngineBIND, transport.DNSEnginePowerDNS, state.Revision)
	if recorder.Code != http.StatusOK {
		t.Fatalf("preview status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	refused := commitDNSEngineSwitch(
		t, panel, strings.Repeat("1", 32), transport.DNSEngineBIND, transport.DNSEnginePowerDNS,
		state.Revision, preview.PreviewToken, true,
	)
	var body apiErrorBody
	if refused.Code != http.StatusConflict ||
		json.Unmarshal(refused.Body.Bytes(), &body) != nil ||
		body.Code != errCodeDNSEngineFollowUpPending ||
		body.Error != dnsEngineFollowUpPendingMessage || body.Reason != "" {
		t.Fatalf("switch during pending follow-up status=%d body=%s", refused.Code, refused.Body.String())
	}
	if _, switches := agentCalls(agent); switches != switchesBefore {
		t.Fatalf("refused request started a switch (%d -> %d)", switchesBefore, switches)
	}
	requirePendingFollowUp(t, panel, true)

	agent.mu.Lock()
	agent.firewallError = ""
	agent.mu.Unlock()
	state, err = readDNSEngineDBState(context.Background(), panel.db.GetDB())
	if err != nil {
		t.Fatal(err)
	}
	preview, recorder = requestDNSEnginePreview(t, panel, transport.DNSEngineBIND, transport.DNSEnginePowerDNS, state.Revision)
	if recorder.Code != http.StatusOK {
		t.Fatalf("second preview status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	switched := commitDNSEngineSwitch(
		t, panel, strings.Repeat("2", 32), transport.DNSEngineBIND, transport.DNSEnginePowerDNS,
		state.Revision, preview.PreviewToken, true,
	)
	if switched.Code != http.StatusOK {
		t.Fatalf("switch after the follow-up could finish status=%d body=%s", switched.Code, switched.Body.String())
	}
	requirePendingFollowUp(t, panel, false)
	state, err = readDNSEngineDBState(context.Background(), panel.db.GetDB())
	if err != nil {
		t.Fatal(err)
	}
	if state.ActiveEngine != transport.DNSEngineBIND {
		t.Fatalf("state after the switch = %+v", state)
	}
}

// The refusal names the busy host when that was the follow-up's last cause.
// Mutation: dropping the busy branch in writeDNSEngineFollowUpPending.
func TestDNSEngineFollowUpPendingRefusalNamesTheBusyHost(t *testing.T) {
	panel := newDNSPanelForTest(t)
	panel.noteDNSEngineFollowUpResult("a-change", busyFollowUpResult())
	recorder := httptest.NewRecorder()
	panel.writeDNSEngineFollowUpPending(recorder)
	var body apiErrorBody
	if recorder.Code != http.StatusConflict ||
		json.Unmarshal(recorder.Body.Bytes(), &body) != nil ||
		body.Code != errCodeDNSEngineFollowUpPending ||
		body.Reason != dnsEngineFollowUpReasonHostBusy ||
		body.Error != dnsEngineFollowUpPendingBusyMessage {
		t.Fatalf("busy refusal status=%d body=%s", recorder.Code, recorder.Body.String())
	}
}

// A follow-up refused because the host was busy is run again by itself once
// it is due and the host lock is free; one attempt at a time, bounded.
// Mutation: an automatic attempt that does not run the follow-up fails the
// "server is free" step (the lab's state: it waited for a reboot). Without
// the TryLock the held-lock step would block instead of passing.
func TestDNSEngineBusyFollowUpFinishesByItselfWhenTheServerIsFree(t *testing.T) {
	panel, agent := installPDNSWithPendingFollowUp(t)
	scheduler := panel.dnsPendingPublications()
	clock := time.Now()
	scheduler.now = func() time.Time { return clock }

	// Not busy: not re-run by itself (repeating would not change it).
	firewallBefore, _ := agentCalls(agent)
	panel.resumeDNSEngineFollowUpOnce(context.Background())
	if firewall, _ := agentCalls(agent); firewall != firewallBefore {
		t.Fatal("a follow-up that failed for another reason was re-run by itself")
	}

	// Busy: armed, due after the first pause only.
	panel.noteDNSEngineFollowUpResult(pendingFollowUpSwitchID(t, panel), busyFollowUpResult())
	snapshot, err := panel.dnsEngineSnapshot(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.FollowUp == nil || !snapshot.FollowUp.WaitsForServer || snapshot.FollowUp.NextCheckAt == "" {
		t.Fatalf("card does not say the follow-up waits for the server: %+v", snapshot.FollowUp)
	}
	panel.resumeDNSEngineFollowUpOnce(context.Background())
	if firewall, _ := agentCalls(agent); firewall != firewallBefore {
		t.Fatal("re-run before its pause")
	}

	// Another change holds the host lock: no attempt, nothing blocks.
	clock = clock.Add(time.Minute)
	panel.serviceMutationMu.Lock()
	panel.resumeDNSEngineFollowUpOnce(context.Background())
	panel.serviceMutationMu.Unlock()
	if firewall, _ := agentCalls(agent); firewall != firewallBefore {
		t.Fatal("re-run while another change held the host lock")
	}

	// The server is free: the follow-up finishes by itself, no switch starts.
	agent.mu.Lock()
	agent.firewallError = ""
	agent.mu.Unlock()
	_, switchesBefore := agentCalls(agent)
	clock = clock.Add(time.Minute)
	panel.resumeDNSEngineFollowUpOnce(context.Background())
	firewall, switches := agentCalls(agent)
	if firewall != firewallBefore+1 || switches != switchesBefore {
		t.Fatalf("automatic attempt: firewall %d -> %d, switches %d -> %d", firewallBefore, firewall, switchesBefore, switches)
	}
	requirePendingFollowUp(t, panel, false)
	snapshot, err = panel.dnsEngineSnapshot(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.FollowUp != nil {
		t.Fatalf("finished follow-up still shown: %+v", snapshot.FollowUp)
	}
}

// Bounded: past dnsEngineFollowUpMaxAttempts nothing is tried by itself; the
// card's Refresh state or the next panel start finishes it. Mutation: without
// the bound the firewall is called again.
//
// Review of PR #489, C1: once no automatic attempt is due, the card and the
// 409 no longer say that CelikPanel finishes it by itself; they name the
// administrator and Refresh state. Mutation: dnsEngineFollowUpWaiting
// returning followUpBusy alone (as before) fails both checks below, and the
// note of the last attempt no longer disarming fails the second case.
func TestDNSEngineBusyFollowUpStopsAfterItsAttempts(t *testing.T) {
	for _, test := range []struct {
		name string
		// exhaust ends the attempts: through the reconciler's guard, or
		// through the note of the last attempt that was refused as busy.
		exhaust func(panel *Panel, switchID string)
	}{
		{"reconciler guard", func(panel *Panel, _ string) {
			panel.resumeDNSEngineFollowUpOnce(context.Background())
		}},
		{"last attempt refused as busy", func(panel *Panel, switchID string) {
			panel.noteDNSEngineFollowUpResult(switchID, busyFollowUpResult())
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			panel, agent := installPDNSWithPendingFollowUp(t)
			scheduler := panel.dnsPendingPublications()
			clock := time.Now()
			scheduler.now = func() time.Time { return clock }
			switchID := pendingFollowUpSwitchID(t, panel)
			panel.noteDNSEngineFollowUpResult(switchID, busyFollowUpResult())
			scheduler.mu.Lock()
			scheduler.followUpAttempts = dnsEngineFollowUpMaxAttempts
			scheduler.mu.Unlock()
			firewallBefore, _ := agentCalls(agent)
			clock = clock.Add(time.Hour)
			test.exhaust(panel, switchID)
			panel.resumeDNSEngineFollowUpOnce(context.Background())
			if firewall, _ := agentCalls(agent); firewall != firewallBefore {
				t.Fatal("attempt past the bound")
			}
			if _, waits, nextAt := panel.dnsEngineFollowUpWaiting(); waits || !nextAt.IsZero() {
				t.Fatalf("exhausted waiter still waits=%t, due at %s", waits, nextAt)
			}
			requirePendingFollowUp(t, panel, true)

			snapshot, err := panel.dnsEngineSnapshot(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			if snapshot.FollowUp == nil || snapshot.FollowUp.WaitsForServer || snapshot.FollowUp.NextCheckAt != "" {
				t.Fatalf("card after the last attempt = %+v, want the administrator's Refresh state", snapshot.FollowUp)
			}
			recorder := httptest.NewRecorder()
			panel.writeDNSEngineFollowUpPending(recorder)
			var body apiErrorBody
			if json.Unmarshal(recorder.Body.Bytes(), &body) != nil ||
				body.Reason != "" || body.Error != dnsEngineFollowUpPendingMessage {
				t.Fatalf("409 after the last attempt still says it finishes by itself: %s", recorder.Body.String())
			}
		})
	}
}

// Review of PR #489, C2: the card's notice appears only after a run of the
// last step has ENDED still pending for that exact change. A status read in
// the commit window of a change that fully succeeds (the marker is
// post_commit while the firewall step runs) shows nothing. Mutation: dropping
// the switch identity comparison in dnsEngineFollowUpViewFor shows "did not
// finish" in that window (the false notice the review found).
func TestDNSEngineFollowUpNoticeIsNotShownWhileTheStepStillRuns(t *testing.T) {
	panel := newDNSPanelForTest(t)
	setDNSIdentityForTest(t, panel, "standalone")
	agent := newDNSEngineTestAgent()
	agent.firewallEnabled = true
	attachDNSEngineTestAgent(t, panel, agent)
	var (
		mu          sync.Mutex
		windowReads int
		shown       []dnsEngineFollowUpView
		readErr     error
	)
	agent.onFirewallApply = func() {
		ctx := context.Background()
		state, err := readDNSEngineDBState(ctx, panel.db.GetDB())
		if err != nil {
			return
		}
		marker, err := readDNSEngineOperationMarker(ctx, panel.db.GetDB())
		if err != nil || marker == nil || marker.Phase != dnsEngineOperationPostCommit || state.CurrentSwitchID != "" {
			return
		}
		view, err := panel.dnsEngineFollowUpViewFor(ctx, state)
		mu.Lock()
		defer mu.Unlock()
		windowReads++
		if err != nil {
			readErr = err
		} else if view != nil {
			shown = append(shown, *view)
		}
	}
	preview, recorder := requestDNSEnginePreview(t, panel, transport.DNSEnginePowerDNS, nil, 0)
	if recorder.Code != http.StatusOK || len(preview.Blockers) != 0 {
		t.Fatalf("preview status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	commit := commitDNSEngineSwitch(
		t, panel, strings.Repeat("e", 32), transport.DNSEnginePowerDNS, nil, 0, preview.PreviewToken, false,
	)
	if commit.Code != http.StatusOK {
		t.Fatalf("install status=%d body=%s", commit.Code, commit.Body.String())
	}
	requirePendingFollowUp(t, panel, false)
	mu.Lock()
	defer mu.Unlock()
	if readErr != nil {
		t.Fatal(readErr)
	}
	if windowReads == 0 {
		t.Fatal("no status read happened in the commit window; the test proves nothing")
	}
	if len(shown) != 0 {
		t.Fatalf("a change that succeeded showed the follow-up notice while its last step ran: %+v", shown)
	}
}

// After a panel restart nothing is noted in memory. Until the start-up
// recovery has run the step no notice is shown (no false "did not finish");
// that run notes its result, and from then on the card names the pending
// step. Mutation: dropping the note in reconcileDNSEnginePostCommitLocked
// leaves the card silent after the start-up run.
func TestDNSEngineFollowUpNoticeAfterAPanelRestart(t *testing.T) {
	panel, _ := installPDNSWithPendingFollowUp(t)
	panel.forgetDNSEngineFollowUp() // the restart: memory is empty
	snapshot, err := panel.dnsEngineSnapshot(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.FollowUp != nil {
		t.Fatalf("notice before any run ended since the restart: %+v", snapshot.FollowUp)
	}
	if _, err := panel.recoverInterruptedServiceOperations(context.Background()); err != nil {
		t.Fatal(err)
	}
	requirePendingFollowUp(t, panel, true)
	snapshot, err = panel.dnsEngineSnapshot(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.FollowUp == nil || snapshot.FollowUp.WaitsForServer {
		t.Fatalf("after the start-up run the card = %+v, want the administrator's Refresh state", snapshot.FollowUp)
	}
}
