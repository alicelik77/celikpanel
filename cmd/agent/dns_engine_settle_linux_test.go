//go:build linux

package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/binddns"
	"github.com/alicelik/celikpanel/internal/mutationpayload"
	"github.com/alicelik/celikpanel/internal/transport"
)

// 25 December 2026: the list of domains, opened in the seconds after a new
// domain, said that the DNS program does not run and closed "Add domain".

func fastDNSSettle(t *testing.T, limit time.Duration) {
	t.Helper()
	reload, publication, pause := dnsReloadWait, dnsPublicationWait, dnsSettlePause
	dnsReloadWait, dnsPublicationWait, dnsSettlePause = limit, limit, time.Millisecond
	t.Cleanup(func() { dnsReloadWait, dnsPublicationWait, dnsSettlePause = reload, publication, pause })
}

// fakeDNSSystemctl answers "show" with active and sub for its first times
// answers, and as a running unit afterwards. It returns how often it was asked.
func fakeDNSSystemctl(t *testing.T, active, sub string, times int) (path string, asked func() int) {
	t.Helper()
	dir := t.TempDir()
	path = filepath.Join(dir, "systemctl")
	count := filepath.Join(dir, "count")
	script := fmt.Sprintf(`#!/bin/sh
echo x >> '%s'
active=active; sub=running; control=0
if [ "$(wc -l < '%s')" -le %d ]; then active='%s'; sub='%s'; control=77; fi
case "$*" in
*MainPID*) printf 'MainPID=42\nControlPID=%%s\nSubState=%%s\n' "$control" "$sub" ;;
*) printf 'LoadState=loaded\nActiveState=%%s\nUnitFileState=enabled\n' "$active" ;;
esac
`, count, count, times, active, sub)
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return path, func() int {
		data, _ := os.ReadFile(count)
		return strings.Count(string(data), "x")
	}
}

func TestADNSUnitThatReloadsIsReadAfterItsReload(t *testing.T) {
	for _, unit := range []string{"named.service", "pdns.service"} {
		for _, state := range [][2]string{{"reloading", "reload"}, {"reloading", "reload-notify"}, {"refreshing", "refresh-extensions"}} {
			t.Run(unit+" "+state[1], func(t *testing.T) {
				fastDNSSettle(t, 5*time.Second)
				systemctl, asked := fakeDNSSystemctl(t, state[0], state[1], 3)
				got, err := captureDNSUnitState(context.Background(), systemctl, unit)
				if err != nil || !got.active() || asked() != 4 {
					t.Fatalf("%+v after %d questions: %v", got, asked(), err)
				}
				systemctl, asked = fakeDNSSystemctl(t, state[0], state[1], 3)
				processes, err := inspectDNSUnitProcesses(context.Background(), systemctl, unit)
				if err != nil || processes.SubState != "running" || processes.ControlPID != 0 || asked() != 4 {
					t.Fatalf("%+v after %d questions: %v", processes, asked(), err)
				}
			})
		}
	}
}

func TestAReloadThatDoesNotEndIsUnknownAndNeverStopped(t *testing.T) {
	fastDNSSettle(t, 30*time.Millisecond)
	systemctl, _ := fakeDNSSystemctl(t, "reloading", "reload", 1<<20)
	if got, err := captureDNSUnitState(context.Background(), systemctl, "pdns.service"); !errors.Is(err, context.DeadlineExceeded) || got != (dnsUnitState{}) {
		t.Fatalf("%+v %v", got, err)
	}
}

// Only a running unit reloads. The other states are answered at once and none
// of them counts as serving. "failed" and the states on the way are refused by
// the inspection itself, as before.
func TestOnlyAReloadIsWaitedFor(t *testing.T) {
	fastDNSSettle(t, 5*time.Second)
	for state, sub := range map[string]string{"activating": "start", "deactivating": "stop-sigterm", "failed": "failed", "inactive": "dead", "maintenance": "running"} {
		systemctl, asked := fakeDNSSystemctl(t, state, sub, 1<<20)
		got, err := captureDNSUnitState(context.Background(), systemctl, "named.service")
		if got.active() || asked() != 1 || errors.Is(err, context.DeadlineExceeded) || (err == nil) != (state == "inactive") {
			t.Errorf("%s: %+v after %d questions: %v", state, got, asked(), err)
		}
	}
}

func TestAZoneChangeUnderWayIsNotAFinding(t *testing.T) {
	served := func() (binddns.VerifiedTree, error) { return binddns.VerifiedTree{}, nil }
	settled, ahead := dnsEngineStateReceipt{}, dnsEngineStateReceipt{Generation: "earlier"}
	read := func(reads *int, states ...dnsEngineStateReceipt) func() (dnsEngineStateReceipt, bool, error) {
		return func() (dnsEngineStateReceipt, bool, error) {
			state := states[min(*reads, len(states)-1)]
			*reads++
			return state, true, nil
		}
	}
	t.Run("the receipt follows", func(t *testing.T) {
		fastDNSSettle(t, 5*time.Second)
		defer beginBINDPublication()()
		reads := 0
		state, exists, _, treeErr, err := settledBINDGeneration(context.Background(), read(&reads, ahead, ahead, settled), served)
		if state != settled || !exists || treeErr != nil || err != nil || reads != 3 {
			t.Fatalf("%+v %v %v %v after %d reads", state, exists, treeErr, err, reads)
		}
	})
	t.Run("a change that ended between the two reads", func(t *testing.T) {
		fastDNSSettle(t, 5*time.Second)
		reads := 0
		receipt := read(&reads, ahead, settled)
		state, _, _, _, err := settledBINDGeneration(context.Background(), receipt, func() (binddns.VerifiedTree, error) {
			if reads == 1 {
				beginBINDPublication()()
			}
			return served()
		})
		if state != settled || err != nil || reads != 2 {
			t.Fatalf("%+v %v after %d reads", state, err, reads)
		}
	})
	t.Run("without a change the difference is the answer, at once", func(t *testing.T) {
		fastDNSSettle(t, 5*time.Second)
		reads := 0
		state, _, _, treeErr, err := settledBINDGeneration(context.Background(), read(&reads, ahead), served)
		if state != ahead || treeErr != nil || err != nil || reads != 1 {
			t.Fatalf("%+v %v %v after %d reads", state, treeErr, err, reads)
		}
		reads = 0
		if _, _, _, treeErr, err = settledBINDGeneration(context.Background(), read(&reads, ahead), func() (binddns.VerifiedTree, error) {
			return binddns.VerifiedTree{}, binddns.ErrGenerationChanged
		}); !errors.Is(treeErr, binddns.ErrGenerationChanged) || err != nil || reads != 1 {
			t.Fatalf("an owner's change: %v %v after %d reads", treeErr, err, reads)
		}
	})
	t.Run("a change that does not end is unknown", func(t *testing.T) {
		fastDNSSettle(t, 30*time.Millisecond)
		defer beginBINDPublication()()
		reads := 0
		if _, _, _, _, err := settledBINDGeneration(context.Background(), read(&reads, ahead), served); !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("%v", err)
		}
	})
}

func TestEveryBINDZoneChangeIsCountedWhileItRuns(t *testing.T) {
	counts := func() [2]int64 { return [2]int64{bindPublications.begun.Load(), bindPublications.ended.Load()} }
	before := counts()
	// No DNS program here: both end with a refusal, and are counted all the same.
	_, _ = hostDNSEngineBackend{}.Sync(context.Background(), mutationpayload.DNSZoneSyncV3Commitment{Engine: string(transport.DNSEngineBIND)}, transport.ServiceMutationBinding{})
	if got := counts(); got != [2]int64{before[0] + 1, before[1] + 1} {
		t.Fatalf("a publication: %v after %v", got, before)
	}
	_, _ = hostDNSEngineBackend{}.RecoverZone(context.Background(), "example.test", "", transport.ServiceMutationBinding{})
	if got := counts(); got != [2]int64{before[0] + 2, before[1] + 2} {
		t.Fatalf("a recovery: %v after %v", got, before)
	}
}
