package main

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/panellisten"
	"github.com/alicelik/celikpanel/internal/transport"
)

// Slice S3, fix round 4 (13 December 2026), decision 4: turning the tool off
// through the panel no longer logs "the panel could not take port 1925 out
// ... the server was busy" when the operation's own firewall sync takes the
// port out. The ten-line port rule of fix round 2 is unchanged: the step
// never adds 1925 and takes it out only when it is the single difference.
// Test values only.

const dbmBusyLine = "could not take port"

func dbmFollowCounts(p *Panel) (gen, ended uint64, tries int, holding bool) {
	f := &p.dbManager.fwFollow
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.gen, f.ended, f.tries, f.holding
}

// The turn-off as the uninstall route runs it: the removal (the server busy
// with this very operation, its beats included), the kick's beat with the
// door closed while the firewall still lets 1925 in, then the operation's own
// sync. No try, no count, no line; after the sync the change has ended, and
// later beats change nothing.
func TestDBManagerTurnOffOwnSyncLogsNoBusyStep(t *testing.T) {
	panel, agent, start := dbmStepPanel(t)
	seams := swapDBMStep(t)
	dbmSetApplied(agent, 22, 1923, panellisten.DBManagerPort)
	dbmSetListener(panel, dbmListenerListening, "", "")
	dbmBeat(panel, start)
	panel.dbmFirewallSaw(dbToolsFirewallApplied, time.Now())
	logged := captureLog(t)
	// The uninstall holds the server for the whole operation.
	seams.quiet.Store(false)
	seams.begin.Store(false)

	var resp transport.UninstallServiceResponse
	if err := panel.dbmRemovalCall(context.Background(), &resp, func(context.Context, *transport.UninstallServiceResponse) error {
		if _, _, _, holding := dbmFollowCounts(panel); !holding {
			t.Error("no hold while the removal runs")
		}
		swapDBMVar(t, &dbManagerInstalledRead, func(*Panel, context.Context) (bool, error) { return false, nil })
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	dbmSetListener(panel, dbmListenerClosed, string(dbmCodeOff), "")
	// The kick's beat and the timer's, before the operation's sync.
	dbmBeat(panel, start.Add(time.Second))
	dbmBeat(panel, start.Add(30*time.Second))
	gen, ended, tries, holding := dbmFollowCounts(panel)
	if gen == 0 || ended >= gen || tries != 0 || !holding || seams.takeOuts.Load() != 0 {
		t.Fatalf("before the operation's sync: gen %d ended %d tries %d holding %v take-outs %d", gen, ended, tries, holding, seams.takeOuts.Load())
	}
	// The operation's own sync (the route's syncFirewallLocked) takes 1925
	// out with the door closed.
	if err := panel.syncFirewall(context.Background()); err != nil {
		t.Fatal(err)
	}
	applies := dbmApplies(agent)
	if len(applies) != 1 || slices.Contains(applies[0], panellisten.DBManagerPort) {
		t.Fatalf("the operation's sync: %v", applies)
	}
	for i := 1; i < 40; i++ {
		dbmBeat(panel, start.Add(time.Duration(i)*time.Minute))
	}
	gen, ended, tries, holding = dbmFollowCounts(panel)
	if ended != gen || tries != 0 || holding || seams.takeOuts.Load() != 0 || len(dbmApplies(agent)) != 1 {
		t.Fatalf("after the operation's sync: gen %d ended %d tries %d holding %v take-outs %d applies %v", gen, ended, tries, holding, seams.takeOuts.Load(), dbmApplies(agent))
	}
	if strings.Contains(logged.String(), dbmBusyLine) {
		t.Fatalf("a busy line after the person's own turn-off: %q", logged.String())
	}
	if note, action := panel.dbmFirewallNote(context.Background(), true, true); note != nil || action != "" {
		t.Fatalf("a note after the turn-off: %+v %q", note, action)
	}
}

// The control: the same closed door on a busy server without a removal of
// the tool (a lost port, say) is a real try that could not run; it is counted
// and logged once, as before.
func TestDBManagerDoorStepBusyWithoutRemovalStillLogs(t *testing.T) {
	panel, agent, start := dbmStepPanel(t)
	seams := swapDBMStep(t)
	dbmSetApplied(agent, 22, 1923, panellisten.DBManagerPort)
	dbmSetListener(panel, dbmListenerListening, "", "")
	dbmBeat(panel, start)
	panel.dbmFirewallSaw(dbToolsFirewallApplied, time.Now())
	logged := captureLog(t)
	seams.quiet.Store(false)
	dbmSetListener(panel, dbmListenerClosed, string(dbmCodePortInUse), "")
	dbmBeat(panel, start.Add(time.Second))
	if _, _, tries, _ := dbmFollowCounts(panel); tries != 1 || strings.Count(logged.String(), dbmBusyLine) != 1 {
		t.Fatalf("a busy server without a removal: %d tries, log %q", tries, logged.String())
	}
}

// A hold that no sync ends (the operation's sync failed) passes after its
// bound: the step then tries as before, and takes out only the one port.
func TestDBManagerTurnOffHoldIsBounded(t *testing.T) {
	panel, agent, start := dbmStepPanel(t)
	seams := swapDBMStep(t)
	dbmSetApplied(agent, 22, 1923, panellisten.DBManagerPort)
	dbmSetListener(panel, dbmListenerListening, "", "")
	dbmBeat(panel, start)
	panel.dbmFirewallSaw(dbToolsFirewallApplied, time.Now())
	var resp transport.UninstallServiceResponse
	if err := panel.dbmRemovalCall(context.Background(), &resp, func(context.Context, *transport.UninstallServiceResponse) error {
		swapDBMVar(t, &dbManagerInstalledRead, func(*Panel, context.Context) (bool, error) { return false, nil })
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	dbmSetListener(panel, dbmListenerClosed, string(dbmCodeOff), "")
	dbmBeat(panel, start.Add(time.Second))
	if seams.takeOuts.Load() != 0 {
		t.Fatal("a try while the hold stands")
	}
	panel.dbmFirewallSaw(dbToolsFirewallApplied, time.Now())
	dbmBeat(panel, start.Add(dbmFirewallOwnSyncWait+time.Minute))
	applies := dbmApplies(agent)
	if seams.takeOuts.Load() != 1 || len(applies) != 1 || slices.Contains(applies[0], panellisten.DBManagerPort) || !slices.Contains(applies[0], 1923) {
		t.Fatalf("after the bound: %d take-outs, applies %v", seams.takeOuts.Load(), applies)
	}
}

// A try already under way when a sync takes 1925 out (its quiet check finds
// the server busy with that sync) is no try: not counted, not logged, and the
// change ends.
func TestDBManagerDoorStepTryOvertakenBySyncIsNoTry(t *testing.T) {
	panel, agent, start := dbmStepPanel(t)
	seams := swapDBMStep(t)
	dbmSetApplied(agent, 22, 1923, panellisten.DBManagerPort)
	dbmSetListener(panel, dbmListenerListening, "", "")
	dbmBeat(panel, start)
	panel.dbmFirewallSaw(dbToolsFirewallApplied, time.Now())
	logged := captureLog(t)
	dbmSetListener(panel, dbmListenerClosed, string(dbmCodePortInUse), "")
	swapDBMVar(t, &dbmFirewallQuiet, func(p *Panel, ctx context.Context) bool {
		if err := p.syncFirewall(ctx); err != nil {
			t.Error(err)
		}
		return false
	})
	dbmBeat(panel, start.Add(time.Second))
	gen, ended, tries, _ := dbmFollowCounts(panel)
	if ended != gen || tries != 0 || seams.takeOuts.Load() != 0 || strings.Contains(logged.String(), dbmBusyLine) {
		t.Fatalf("a try overtaken by a sync: gen %d ended %d tries %d take-outs %d log %q", gen, ended, tries, seams.takeOuts.Load(), logged.String())
	}
	if applies := dbmApplies(agent); len(applies) != 1 || slices.Contains(applies[0], panellisten.DBManagerPort) {
		t.Fatalf("the sync: %v", applies)
	}
}
