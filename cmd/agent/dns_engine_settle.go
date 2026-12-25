package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"time"

	"github.com/alicelik/celikpanel/internal/binddns"
)

// What a check of the DNS program meets while CelikPanel itself publishes a
// zone (lab of beta.11, 25 December 2026: the list of domains, opened in the
// seconds after a new domain, said that BIND does not run).
//
//   - systemd says "reloading" for as long as the reload takes. Only a running
//     unit reloads and it goes on answering, but the exact proofs accept a
//     settled state only. The check therefore asks again until the reload is
//     over: the answer is then what the unit really is, running or failed.
//     "activating" and "deactivating" are not waited for: nothing says that
//     such a unit serves.
//   - The new generation is served before the engine's receipt names it. Until
//     the publication has ended the two differ, and that is not a finding.
//
// Out of time is an unknown result (context.DeadlineExceeded), never "not
// running".
//
// Panel bir DNS bolgesini yayimlarken "reloading" ve gecici kayit farki
// beklenir; sure biterse sonuc bilinmiyordur, "calismiyor" degildir.
var (
	dnsReloadWait      = 10 * time.Second
	dnsPublicationWait = 10 * time.Second
	dnsSettlePause     = 200 * time.Millisecond
)

// dnsUnitReloading: ActiveState of a running unit that reads its
// configuration again.
func dnsUnitReloading(activeState string) bool {
	return activeState == "reloading" || activeState == "refreshing"
}

// dnsProcessReloading is the same for SubState ("reload", "reload-signal",
// "reload-notify", "reload-post", "refresh-extensions", ...).
func dnsProcessReloading(subState string) bool {
	return strings.HasPrefix(subState, "reload") || strings.HasPrefix(subState, "refresh-")
}

// dnsSettlePauses says whether to ask once more: it waits a moment, and is
// false once limit is over or ctx has ended.
func dnsSettlePauses(ctx context.Context, limit time.Duration) func() bool {
	until := time.Now().Add(limit)
	return func() bool {
		if ctx.Err() != nil || !time.Now().Before(until) {
			return false
		}
		timer := time.NewTimer(dnsSettlePause)
		defer timer.Stop()
		select {
		case <-ctx.Done():
			return false
		case <-timer.C:
			return true
		}
	}
}

// settledDNSRunner is a systemctl runner whose "show" answers after a reload
// that is under way.
func settledDNSRunner(run bindInstallSystemdRunner) bindInstallSystemdRunner {
	return func(ctx context.Context, executable string, args ...string) ([]byte, error) {
		if len(args) == 0 || args[0] != "show" {
			return run(ctx, executable, args...)
		}
		again := dnsSettlePauses(ctx, dnsReloadWait)
		for {
			output, err := run(ctx, executable, args...)
			if err != nil || !dnsShowsReload(string(output)) {
				return output, err
			}
			if !again() {
				return output, fmt.Errorf("%s is still reloading its configuration: %w", args[1], context.DeadlineExceeded)
			}
		}
	}
}

func dnsShowsReload(output string) bool {
	for _, line := range strings.Split(output, "\n") {
		if state, ok := strings.CutPrefix(line, "ActiveState="); ok && dnsUnitReloading(state) {
			return true
		}
		if state, ok := strings.CutPrefix(line, "SubState="); ok && dnsProcessReloading(state) {
			return true
		}
	}
	return false
}

// bindPublications counts the zone changes this Agent has begun and ended.
var bindPublications struct{ begun, ended atomic.Int64 }

func beginBINDPublication() (end func()) {
	bindPublications.begun.Add(1)
	return func() { bindPublications.ended.Add(1) }
}

var errBINDPublicationNotFinished = fmt.Errorf("a zone change of BIND did not finish while its state was read: %w", context.DeadlineExceeded)

// settledBINDGeneration reads the engine's receipt and the served tree until
// they name the same generation. A difference is returned as it is once no
// zone change ran while the two were read: then it is a finding.
func settledBINDGeneration(
	ctx context.Context,
	readState func() (dnsEngineStateReceipt, bool, error),
	loadTree func() (binddns.VerifiedTree, error),
) (state dnsEngineStateReceipt, exists bool, tree binddns.VerifiedTree, treeErr, err error) {
	again := dnsSettlePauses(ctx, dnsPublicationWait)
	for {
		ended, begun := bindPublications.ended.Load(), bindPublications.begun.Load()
		state, exists, err = readState()
		if err != nil || !exists {
			return state, exists, tree, nil, err
		}
		tree, treeErr = loadTree()
		if treeErr == nil {
			receipt := tree.CurrentReceipt()
			if receipt.EngineEpoch == state.EngineEpoch && receipt.Generation == state.Generation {
				return state, exists, tree, nil, nil
			}
		}
		if ended == begun && begun == bindPublications.begun.Load() {
			return state, exists, tree, treeErr, nil
		}
		if !again() {
			return state, exists, tree, treeErr, errors.Join(errBINDPublicationNotFinished, ctx.Err())
		}
	}
}
