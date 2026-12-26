//go:build linux

package main

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/recoveryobs"
)

// Real-system re-check of 26 Dec 2026: the updater undid everything and still
// said that recovery was required. The Agent says that nothing follows such a
// request only when its worker, its transaction and its own record prove it.
func TestSystemUpdateSaysNothingIsOpenOnlyWhenItIsProven(t *testing.T) {
	const began = "reviewed updater failed: exit status 1: !! CELIKPANEL_UPDATE_FAILURE code=update_failed state=recovery_required reason=agent identity changed before freeze detail="
	type world struct {
		status  string
		unit    systemUpdateUnitState
		unitErr error
		present bool
		txnErr  error
		record  recoveryobs.Status
	}
	id := strings.Repeat("7", 32)
	for name, test := range map[string]struct {
		change func(*world)
		want   bool
	}{
		"nothing is left":                 {func(*world) {}, true},
		"a release transaction is open":   {func(w *world) { w.present = true }, false},
		"the transaction is unreadable":   {func(w *world) { w.txnErr = errors.New("unreadable") }, false},
		"the worker still runs":           {func(w *world) { w.unit = systemUpdateUnitActive }, false},
		"the worker's end is unproven":    {func(w *world) { w.unitErr = errors.New("no answer") }, false},
		"recovery is working on it":       {func(w *world) { w.record.Phase, w.record.Reason = "recovering", "recovery_running" }, false},
		"recovery gave up":                {func(w *world) { w.record.Phase, w.record.Reason = "recovery_required", "recovery_failed" }, false},
		"its record cannot be read":       {func(w *world) { w.record.Observation = "unavailable" }, false},
		"the record is another request's": {func(w *world) { w.record.RequestID = strings.Repeat("8", 32) }, false},
		"the request is still running":    {func(w *world) { w.status = systemUpdateRunning }, false},
	} {
		t.Run(name, func(t *testing.T) {
			w := world{status: systemUpdateFailed, unit: systemUpdateUnitInactive,
				record: recoveryobs.Status{RequestID: id, Observation: "known", Phase: "failed", Reason: "update_failed", TerminalProof: "none"}}
			test.change(&w)
			previous := systemUpdateReleaseTransactionPresent
			systemUpdateReleaseTransactionPresent = func() (bool, error) { return w.present, w.txnErr }
			t.Cleanup(func() { systemUpdateReleaseTransactionPresent = previous })
			state := linuxSystemUpdateTestState(id)
			state.Status, state.Error = w.status, began
			backend := newLinuxSystemUpdateBackend()
			backend.unitState = func(context.Context, string) (systemUpdateUnitState, error) { return w.unit, w.unitErr }
			backend.ownRecovery = func(string) recoveryobs.Status { return w.record }
			if got := backend.NothingOpen(context.Background(), state); got != test.want {
				t.Fatalf("NothingOpen = %v", got)
			}
			if state.Error != began {
				t.Fatal("the request's own record was changed")
			}
		})
	}
}
