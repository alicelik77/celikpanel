//go:build linux

package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/recoveryobs"
)

// alpha.151 (alpha.150 lab D14): the killed request 8152cbce... was returned
// by the server's recovery (17:33:36, rollback_verified) and was rewritten in
// the Agent's store as succeeded at 17:40:41, when the NEXT request for the
// same target (895cbacc...) succeeded: the promotion of a failed request
// matched the installed build and the final proof to the target only, not to
// the request. A request that ended keeps its result for ever.

const (
	endedAttemptID = "8152cbcef61cd238c0f9c44c37a5f2f1"
	laterAttemptID = "895cbacc0000000000000000000000aa"
	// The worker's line for the killed updater (the lab's agent journal).
	endedAttemptLine = "reviewed updater failed: exit status 137: !! CELIKPANEL_UPDATE_FAILURE code=update_failed state=recovery_required " +
		"reason=the updater stopped without its own summary while its release transaction was open detail=[path]: line 973: 52533 Killed"
)

type endedAttemptHost struct {
	backend  *linuxSystemUpdateBackend
	root     string
	observed []string
	records  map[string]recoveryobs.Status
}

// endedAttemptStore holds the ended request and the later one that installed
// the same target: the installed build, the floor and the final proof all say
// that target now.
func endedAttemptStore(t *testing.T, ended *systemUpdateState, withLater bool) *endedAttemptHost {
	t.Helper()
	root := linuxSystemUpdateTestRoot(t)
	states := []*systemUpdateState{ended}
	if withLater {
		later := linuxSystemUpdateTestState(laterAttemptID)
		later.Status = systemUpdateSucceeded
		later.CreatedAt, later.UpdatedAt = "2026-08-12T12:07:00Z", "2026-08-12T12:08:15Z"
		states = append(states, later)
	}
	for _, state := range states {
		if err := writeSystemUpdateState(root, state, nil); err != nil {
			t.Fatal(err)
		}
	}
	host := &endedAttemptHost{root: root, records: map[string]recoveryobs.Status{}}
	backend := newLinuxSystemUpdateBackend()
	backend.stateRoot = root
	backend.now = func() time.Time { return time.Date(2026, 8, 12, 12, 9, 0, 0, time.UTC) }
	backend.floorPath = filepath.Join(filepath.Dir(root), "sequence.floor")
	if err := os.WriteFile(backend.floorPath, canonicalSystemUpdateFloor(systemUpdateFloor{Sequence: ended.TargetSequence, Version: ended.TargetVersion}), 0o600); err != nil {
		t.Fatal(err)
	}
	backend.unitState = func(context.Context, string) (systemUpdateUnitState, error) { return systemUpdateUnitInactive, nil }
	backend.installedBuild = func(context.Context) (string, string, error) { return ended.TargetVersion, ended.TargetCommit, nil }
	backend.finalProof = func(context.Context, *systemUpdateState) error { return nil }
	backend.resetFailedUnit = func(context.Context, string) error { return nil }
	backend.observe = func(state *systemUpdateState, phase, proof, _ string) {
		host.observed = append(host.observed, state.RequestID+" "+phase+" "+proof)
	}
	backend.ownRecovery = func(id string) recoveryobs.Status {
		if record, ok := host.records[id]; ok {
			return record
		}
		return recoveryobs.Status{Schema: recoveryobs.StatusSchema, RequestID: id, Observation: "unavailable", TerminalProof: "none", Reason: "observation_unavailable"}
	}
	host.backend = backend
	return host
}

func endedAttempt(t *testing.T, line string) *systemUpdateState {
	t.Helper()
	state := linuxSystemUpdateTestState(endedAttemptID)
	state.Status = systemUpdateFailed
	state.Error = line
	state.UpdatedAt = "2026-08-12T12:00:25Z"
	return state
}

func readRaw(t *testing.T, root, id string) []byte {
	t.Helper()
	raw, err := os.ReadFile(systemUpdateStatePath(root, id))
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func TestAnEndedRequestKeepsItsResultWhenALaterOneInstallsItsTarget(t *testing.T) {
	for _, c := range []struct {
		name   string
		line   string
		record recoveryobs.Status
	}{
		{"returned by its recovery (the lab)", endedAttemptLine, recoveryobs.Status{Observation: "known", RequestID: endedAttemptID, Phase: "recovered", TerminalProof: "rollback_verified", Reason: "rollback_verified", PreviousFailure: "update_failed"}},
		{"its recovery stopped for the owner", endedAttemptLine, recoveryobs.Status{Observation: "known", RequestID: endedAttemptID, Phase: "recovery_required", TerminalProof: "none", Reason: "recovery_failed"}},
		{"stopped before changing anything", "!! CELIKPANEL_UPDATE_FAILURE code=package_manager_busy state=unchanged reason=the package manager is busy detail=", recoveryobs.Status{}},
	} {
		t.Run(c.name, func(t *testing.T) {
			host := endedAttemptStore(t, endedAttempt(t, c.line), true)
			if c.record.Observation != "" {
				host.records[endedAttemptID] = c.record
			}
			before := readRaw(t, host.root, endedAttemptID)
			// The update page's read of the ended request, and the Agent's
			// start-time reconciliation: both leave it as it ended.
			got, err := host.backend.Status(context.Background(), endedAttemptID)
			if err != nil {
				t.Fatal(err)
			}
			if got.Status != systemUpdateFailed || got.Error != c.line {
				t.Fatalf("the ended request reads %s %q", got.Status, got.Error)
			}
			if err := host.backend.Reconcile(context.Background()); err != nil {
				t.Fatal(err)
			}
			if after := readRaw(t, host.root, endedAttemptID); string(after) != string(before) {
				t.Fatalf("the ended request's record was rewritten:\n%s", after)
			}
			for _, observed := range host.observed {
				if strings.HasPrefix(observed, endedAttemptID) {
					t.Fatalf("its recovery record was rewritten: %v", host.observed)
				}
			}
			if host.backend.RecoveryPromotionPending() {
				t.Fatal("an ended request is waited for")
			}
			// The later request keeps its own success.
			later, err := host.backend.Status(context.Background(), laterAttemptID)
			if err != nil || later.Status != systemUpdateSucceeded {
				t.Fatalf("the later request: %+v %v", later, err)
			}
		})
	}
}

// TestAFailedRequestItsOwnRecoveryFinishesIsStillPromoted keeps alpha.124's
// rule (Boston, 123 -> 124): a worker that failed while release recovery then
// finished THIS request forward is promoted once the proof passes (its record
// running, finished forward, or not available); no later request exists.
func TestAFailedRequestItsOwnRecoveryFinishesIsStillPromoted(t *testing.T) {
	for _, record := range []recoveryobs.Status{
		{},
		{Observation: "known", RequestID: endedAttemptID, Phase: "recovering", TerminalProof: "none", Reason: "recovery_running"},
		{Observation: "known", RequestID: endedAttemptID, Phase: "succeeded", TerminalProof: "update_verified", Reason: "update_verified"},
		// A record of another request says nothing about this one.
		{Observation: "known", RequestID: laterAttemptID, Phase: "recovered", TerminalProof: "rollback_verified", Reason: "rollback_verified"},
	} {
		t.Run(record.Phase+"/"+record.RequestID, func(t *testing.T) {
			host := endedAttemptStore(t, endedAttempt(t, endedAttemptLine), false)
			if record.Observation != "" {
				host.records[endedAttemptID] = record
			}
			got, err := host.backend.Status(context.Background(), endedAttemptID)
			if err != nil {
				t.Fatal(err)
			}
			if got.Status != systemUpdateSucceeded || got.Error != "" {
				t.Fatalf("a request its own recovery finished: %s %q", got.Status, got.Error)
			}
		})
	}
}
