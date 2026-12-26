package main

import (
	"context"
	"testing"
	"time"
)

// 25 December 2026: on a slow server one apt simulation took 20 to 60 s. The
// runner here needs 60 s and answers only when its caller leaves it that time.
func TestInstallPreviewLeavesASlowSimulationTheSixtySecondsItNeeds(t *testing.T) {
	const needs = 60 * time.Second
	runs := 0
	slow := func(ctx context.Context, _ []string, _ string, _ ...string) ([]byte, error) {
		runs++
		deadline, bounded := ctx.Deadline()
		if !bounded {
			t.Fatal("a simulation that hangs would never end")
		}
		if time.Until(deadline) < needs {
			return nil, context.DeadlineExceeded
		}
		return []byte("Inst nginx (1.26.3-3 Debian:13.1/stable [amd64])\n"), nil
	}
	whole, cancel := context.WithTimeout(context.Background(), serviceInstallPreviewWhole)
	defer cancel()
	sim, err := simulatePreviewInstall(whole, slow, "/usr/bin/apt-get", []string{"nginx"})
	if err != nil || len(sim.Installed) != 1 || runs != 1 {
		t.Fatalf("a simulation of 60 s was given up: %+v %v (runs %d)", sim, err, runs)
	}
	// The answer leaves room for both simulations and the one list refresh.
	if serviceInstallPreviewWhole < 2*needs+repoListsRefreshBound {
		t.Fatalf("the whole answer is bounded at %s", serviceInstallPreviewWhole)
	}
}
