package main

import (
	"context"
	"errors"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// The lab of 25 December 2026: the first BIND install stopped at a systemd
// question that was not answered in time and was undone cleanly, but the setup
// page stayed paused for good. The host that rollback leaves is now proven.
func TestDNSEngineRollbackEvidenceProvesABINDInstallUndoneAfterItsActivationBegan(t *testing.T) {
	withRollbackEvidenceReadersForTest(t)
	request, manifest := rollbackEvidenceRequestForTest(t, "", 0)
	receipt := installOwnershipForEvidenceTest(request, manifest)
	journalExists, installExists := false, true
	readRollbackEvidenceJournal = func() (dnsEngineSwitchJournal, bool, error) {
		return dnsEngineSwitchJournal{}, journalExists, nil
	}
	readRollbackEvidenceState = func() (dnsEngineStateReceipt, bool, error) { return dnsEngineStateReceipt{}, false, nil }
	readRollbackEvidenceOwnership = func(transport.DNSEngine) (dnsEngineStateReceipt, bool, error) {
		return dnsEngineStateReceipt{}, false, nil
	}
	readRollbackEvidenceInstallOwnership = func(transport.DNSEngine) (dnsEngineInstallOwnershipReceipt, bool, error) {
		return receipt, installExists, nil
	}
	verifyRollbackEvidenceTargetSeal = func(context.Context, transport.DNSEngine, dnsEngineRollbackTargetHost) error {
		return errors.New("BIND target is not exactly persistently masked and inactive")
	}
	stoppedAgain, proofErr := true, error(nil)
	readRollbackEvidenceStoppedAgain = func(_ context.Context, target transport.DNSEngine, install dnsEngineInstallOwnershipReceipt, _ dnsEngineRollbackTargetHost) (bool, error) {
		if target != transport.DNSEngineBIND || install.MutationRequestID != request.MutationRequestID {
			t.Fatalf("proved the wrong install: %s %+v", target, install)
		}
		return stoppedAgain, proofErr
	}
	classify := func(name, want string) {
		t.Helper()
		if outcome, _ := classifyDNSEngineRollbackHostEvidence(context.Background(), request, manifest); outcome != want {
			t.Fatalf("%s: outcome=%q want %q", name, outcome, want)
		}
	}
	classify("undone after activation", transport.DNSEngineRollbackSafe)
	stoppedAgain = false
	classify("not proven", transport.DNSEngineRollbackRuntimeUnsealed)
	stoppedAgain, proofErr = true, errors.New("systemctl did not answer in time")
	classify("a reading that did not come", transport.DNSEngineRollbackUnverified)
	proofErr, journalExists = nil, true
	classify("the rollback is not finished", transport.DNSEngineRollbackJournalPresent)
	journalExists, installExists = false, false
	classify("no receipt of this request", transport.DNSEngineRollbackRuntimeUnsealed)
}

func TestBINDInstallStoppedAgainProofRefusesEverythingElse(t *testing.T) {
	receipt := dnsEngineInstallOwnershipReceipt{Engine: transport.DNSEngineBIND, PackageManager: "apt", Packages: []string{"bind9"}, MissingBefore: []string{"bind9"}}
	unit := func(name, load, active, file string) bindInstallUnitState {
		return bindInstallUnitState{name: name, loadState: load, activeState: active, unitFileState: file}
	}
	named, alias := unit("named.service", "loaded", "inactive", "disabled"), unit("bind9.service", "not-found", "inactive", "")
	undone := []bindInstallUnitState{named, alias}
	for _, test := range []struct {
		name          string
		receipt       func(*dnsEngineInstallOwnershipReceipt)
		before, after []bindInstallUnitState
		notStopped    bool
		want          bool
	}{
		{name: "stopped, disabled, no mask", before: undone, after: undone, want: true},
		{name: "the alias still loads the same unit", before: []bindInstallUnitState{named, unit("bind9.service", "loaded", "inactive", "disabled")}, after: undone, want: true},
		{name: "a process or a listener is left", before: undone, after: undone, notStopped: true},
		{name: "running", before: []bindInstallUnitState{unit("named.service", "loaded", "active", "disabled"), alias}, after: undone},
		{name: "failed", before: []bindInstallUnitState{unit("named.service", "loaded", "failed", "disabled"), alias}, after: undone},
		{name: "enabled at boot", before: []bindInstallUnitState{unit("named.service", "loaded", "inactive", "enabled"), alias}, after: undone},
		{name: "enabled through the alias", before: []bindInstallUnitState{named, unit("bind9.service", "loaded", "inactive", "enabled")}, after: undone},
		{name: "one mask left", before: []bindInstallUnitState{named, unit("bind9.service", "masked", "inactive", "masked")}, after: undone},
		{name: "enabled during the proof", before: undone, after: []bindInstallUnitState{unit("named.service", "loaded", "inactive", "enabled"), alias}},
		{name: "no BIND at all", before: []bindInstallUnitState{unit("named.service", "not-found", "inactive", ""), alias}, after: undone},
		{name: "a server that had its own BIND", receipt: func(r *dnsEngineInstallOwnershipReceipt) { r.AdoptedPresent = true }, before: undone, after: undone},
		{name: "nothing was missing before", receipt: func(r *dnsEngineInstallOwnershipReceipt) { r.MissingBefore = nil }, before: undone, after: undone},
		{name: "another engine", receipt: func(r *dnsEngineInstallOwnershipReceipt) { r.Engine = transport.DNSEnginePowerDNS }, before: undone, after: undone},
	} {
		t.Run(test.name, func(t *testing.T) {
			install := receipt
			if test.receipt != nil {
				test.receipt(&install)
			}
			reads := 0
			got, err := verifyBINDInstallStoppedAgainWithOps(install, dnsEngineStoppedAgainOps{
				targetUnits: func() ([]bindInstallUnitState, error) {
					reads++
					if reads == 1 {
						return test.before, nil
					}
					return test.after, nil
				},
				stopped: func() error {
					if test.notStopped {
						return errors.New("a public port-53 listener is present")
					}
					return nil
				},
			})
			if err != nil || got != test.want {
				t.Fatalf("got %v %v, want %v", got, err, test.want)
			}
		})
	}
}
