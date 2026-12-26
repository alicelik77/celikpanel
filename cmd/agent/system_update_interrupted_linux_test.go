//go:build linux

package main

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/recoveryobs"
)

// Real-system check of 26 Dec 2026, first cut: the power went during the
// download and check, nothing was exchanged, and the screen told the owner to
// read the server's log. The record now says that nothing was changed, and only
// when every part of that is proven.
func TestSystemUpdateCutOffBeforeAnyChangeSaysNothingWasChanged(t *testing.T) {
	const generic = "system update worker stopped before proving the target build"
	type world struct {
		phase   string
		known   bool
		version string
		present bool
		txnErr  error
		unit    systemUpdateUnitState
		unitErr error
	}
	for name, test := range map[string]struct {
		change func(*world)
		want   string
	}{
		"cut off while running":          {func(*world) {}, systemUpdateInterruptedUnchangedLine},
		"cut off just after the press":   {func(w *world) { w.phase = "accepted" }, systemUpdateInterruptedUnchangedLine},
		"a release transaction is open":  {func(w *world) { w.present = true }, generic},
		"the transaction is unreadable":  {func(w *world) { w.txnErr = errors.New("unreadable") }, generic},
		"another release is installed":   {func(w *world) { w.version = "v1.2.1" }, generic},
		"the recovery took the request":  {func(w *world) { w.phase = "recovering" }, generic},
		"the server was returned":        {func(w *world) { w.phase = "recovered" }, generic},
		"the request's record is unread": {func(w *world) { w.known = false }, generic},
		"the worker's end is unproven": {func(w *world) {
			w.unit, w.unitErr = systemUpdateUnitAmbiguous, errors.New("no answer")
		}, generic},
	} {
		t.Run(name, func(t *testing.T) {
			state := linuxSystemUpdateTestState(strings.Repeat("9", 32))
			state.Status = systemUpdateRunning
			w := world{phase: "running", known: true, version: state.ExpectedCurrentVersion, unit: systemUpdateUnitInactive}
			test.change(&w)
			previous := systemUpdateReleaseTransactionPresent
			systemUpdateReleaseTransactionPresent = func() (bool, error) { return w.present, w.txnErr }
			t.Cleanup(func() { systemUpdateReleaseTransactionPresent = previous })

			root := linuxSystemUpdateTestRoot(t)
			if err := writeSystemUpdateState(root, state, nil); err != nil {
				t.Fatal(err)
			}
			created, err := time.Parse(time.RFC3339Nano, state.CreatedAt)
			if err != nil {
				t.Fatal(err)
			}
			backend := newLinuxSystemUpdateBackend()
			backend.stateRoot, backend.floorPath = root, filepath.Join(root, "missing-floor")
			backend.now = func() time.Time { return created.Add(24 * time.Hour) }
			backend.unitState = func(context.Context, string) (systemUpdateUnitState, error) { return w.unit, w.unitErr }
			backend.installedBuild = func(context.Context) (string, string, error) {
				return w.version, state.ExpectedCurrentCommit, nil
			}
			backend.ownRecovery = func(requestID string) recoveryobs.Status {
				if !w.known {
					return recoveryobs.Status{RequestID: requestID, Observation: "unavailable"}
				}
				return recoveryobs.Status{RequestID: requestID, Observation: "known", Phase: w.phase}
			}
			for read := 0; read < 2; read++ { // the record is final
				got, err := backend.Status(context.Background(), state.RequestID)
				if err != nil {
					t.Fatal(err)
				}
				if got.Status != systemUpdateFailed || got.Error != test.want {
					t.Fatalf("read %d: status=%q error=%q", read, got.Status, got.Error)
				}
				if systemUpdateStoppedUnchanged(got) != (test.want != generic) {
					t.Fatal("the record is not read back as a stop that changed nothing")
				}
			}
		})
	}
}
