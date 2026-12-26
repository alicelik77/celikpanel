package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/alicelik/celikpanel/internal/binddns"
	"github.com/alicelik/celikpanel/internal/bindroot"
	"github.com/alicelik/celikpanel/internal/checkresult"
	"github.com/alicelik/celikpanel/internal/hostplatform"
	"github.com/alicelik/celikpanel/internal/mutationpayload"
	"github.com/alicelik/celikpanel/internal/transport"
)

// slowBINDProofOps answers the proof's questions the way a slow server does:
// every small program takes its time and is killed when the limit ends. The
// package manager is asked through the product's own proof (two files, before
// and after the files are read, in both captures), systemd between them.
func slowBINDProofOps(query, systemd time.Duration) func(context.Context) bindActiveProofOps {
	active := bindInstallUnitState{loadState: "loaded", activeState: "active", unitFileState: "enabled"}
	run := func(ctx context.Context, takes time.Duration) error {
		select {
		case <-time.After(takes):
			return nil
		case <-ctx.Done():
			return errors.New("signal: killed")
		}
	}
	return func(ctx context.Context) bindActiveProofOps {
		lookup := func(lookupCtx context.Context, path string) ([]byte, error) {
			if err := run(lookupCtx, query); err != nil {
				return nil, err
			}
			return []byte("bind9: " + path + "\n"), nil
		}
		return bindActiveProofOps{
			inspectTopology: func() (bindRuntimeTopologySnapshot, error) {
				for range 6 {
					if err := run(ctx, systemd); err != nil {
						return bindRuntimeTopologySnapshot{}, err
					}
				}
				for range 2 {
					if err := bindroot.VerifyAPTVendorPackageOwnership(ctx, lookup, false); err != nil {
						return bindRuntimeTopologySnapshot{}, fmt.Errorf("verify BIND vendor unit files: %w", err)
					}
				}
				return bindRuntimeTopologySnapshot{namedState: active, aliasState: active,
					namedProcesses: dnsUnitProcesses{MainPID: 10, SubState: "running"}}, nil
			},
			inspectPowerDNS: func() (bindInstallUnitState, error) {
				return bindInstallUnitState{loadState: "not-found", activeState: "inactive"}, run(ctx, systemd)
			},
			inspectListeners: func() (string, error) {
				return "udp UNCONN 0 0 0.0.0.0:53 0.0.0.0:* users:((\"named\",pid=10,fd=1))\n" +
					"tcp LISTEN 0 4096 0.0.0.0:53 0.0.0.0:* users:((\"named\",pid=10,fd=2))", nil
			},
		}
	}
}

// Real-system check of 26 December 2026, 24 % of one processor: the setup's
// own DNS records were published for 253 s and then undone, with a killed
// question to the package manager as the reason. With questions that slow, the
// limit that ends it is the proof's own 45 s, four times over with its pauses
// (230 s). The two minutes written on the publication's lease end nothing: the
// tries go on past them, and the text is only compared for equality.
func TestSlowServerEndsTheActiveProofAtItsOwnLimit(t *testing.T) {
	profile := hostplatform.Profile{PackageManager: hostplatform.PackageManagerAPT}
	const query, systemd = 5 * time.Second, 700 * time.Millisecond // 49.8 s for one whole proof
	synctest.Test(t, func(t *testing.T) {
		began := time.Now()
		err := verifyOnlyBINDActiveWithin(context.Background(), 45*time.Second, profile, slowBINDProofOps(query, systemd))
		if took := time.Since(began); took != 4*45*time.Second+50*time.Second {
			t.Fatalf("the four tries took %s", took)
		}
		if !checkresult.Is(err) || !strings.Contains(err.Error(),
			"verify BIND vendor unit files: ") || !strings.Contains(err.Error(), "/etc/default/named: signal: killed") {
			t.Fatalf("not the lab's failure: %v", err)
		}
	})
	synctest.Test(t, func(t *testing.T) {
		began := time.Now()
		if err := verifyOnlyBINDActiveWithin(context.Background(), bindActiveProofTimeout, profile, slowBINDProofOps(query, systemd)); err != nil {
			t.Fatalf("the same server under the new limit: %v", err)
		}
		if took := time.Since(began); took > time.Minute {
			t.Fatalf("one try was enough and took %s", took)
		}
	})
	// A server slower than any limit still ends with an unknown result.
	synctest.Test(t, func(t *testing.T) {
		if err := verifyOnlyBINDActiveWithin(context.Background(), bindActiveProofTimeout, profile, slowBINDProofOps(time.Minute, systemd)); !checkresult.Is(err) {
			t.Fatalf("an unfinished proof must stay unknown: %v", err)
		}
	})
}

// What waits for the proof waits longer than one whole proof.
func TestLimitsAroundTheActiveProofAreLonger(t *testing.T) {
	for name, limit := range map[string]time.Duration{
		"engine recovery": dnsEngineSwitchRecoveryLimit, "zone recovery at start": dnsZoneStartRecoveryLimit,
	} {
		if limit < bindActiveProofTimeout+time.Minute {
			t.Fatalf("%s (%s) must be longer than the proof it contains (%s)", name, limit, bindActiveProofTimeout)
		}
	}
}

// The reviewed reason is said only for a check that ran out of time AND an undo
// that was finished and checked.
func TestSyncDNSZoneV3SaysUndoneOnlyWhenBothAreProven(t *testing.T) {
	unfinished := checkresult.Incomplete(errors.New("verify BIND vendor unit files: signal: killed"))
	for _, test := range []struct {
		name   string
		err    error
		reason string
	}{
		{"check unfinished, undo proven", errors.Join(fmt.Errorf("activate BIND generation x: %w", unfinished), binddns.ErrPreviousGenerationRestored), transport.DNSPublicationFailureUndoneInTime},
		{"check unfinished, undo not checked", errors.Join(unfinished, fmt.Errorf("prior BIND generation restored; BIND keeps running because checking it could not finish: %w", unfinished)), ""},
		{"check refused, undo proven", errors.Join(errors.New("named.service is not exactly loaded, active, and enabled"), binddns.ErrPreviousGenerationRestored), ""},
		{"check unfinished alone", unfinished, ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			manager, _ := newMutationTestManager(t)
			installGlobalMutationTestManager(t, manager)
			request, commitment := dnsZoneV3LifecycleRequest(t)
			beginDNSZoneV3LifecycleJob(t, manager, commitment)
			useFakeDNSEngineBackend(t, &dnsZoneV3LifecycleBackend{
				syncFn: func(context.Context, mutationpayload.DNSZoneSyncV3Commitment, transport.ServiceMutationBinding) (string, error) {
					return "", test.err
				},
			})
			var response SyncDNSZoneV3Response
			if err := (&Agent{}).SyncDNSZoneV3(&request, &response); err != nil {
				t.Fatal(err)
			}
			if response.FailureReason != test.reason || response.Error == "" || response.Synced {
				t.Fatalf("response=%+v", response)
			}
		})
	}
}
