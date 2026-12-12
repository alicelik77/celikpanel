package main

import (
	"context"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// Fix round 3 after the real-system step of 11 December 2026, D2: State and
// Prepare name the failed units of a subscription's instance. In the lab the
// Agent's State answered OK with no finding while the three units had hit
// their start limit.

func TestDBManagerStateAndPrepareNameFailedUnits(t *testing.T) {
	const svc, web, control = "celikpanel-dbmanager@7.service", "celikpanel-dbmanager-http@7.socket", "celikpanel-dbmanager-control@7.socket"
	f := newDBMFake(t, true, dbmMariaDB)
	dbmInstalled(t, f)
	f.states[svc] = "failed/failed/start-limit-hit"
	f.states[web] = "failed/failed/service-start-limit-hit"
	f.states[control] = "failed/failed/service-start-limit-hit"
	f.restarts[svc] = "15"

	state := f.sys.State(context.Background(), 7)
	if !state.OK || state.Code != "" || state.Prepare == nil || state.Prepare.Refuses {
		t.Fatalf("State: %+v", state)
	}
	named := map[string]string{}
	for _, finding := range state.Findings {
		if finding.Code == dbmUnitFailed {
			if finding.Blocking {
				t.Fatalf("a failed unit closes Open: %+v", finding)
			}
			named[finding.Unit] = finding.Got + " / " + finding.Want
		}
	}
	if len(named) != 3 {
		t.Fatalf("State names %d failed units: %+v", len(named), state.Findings)
	}
	if words := named[svc]; !strings.Contains(words, "start-limit-hit") || !strings.Contains(words, "15 restarts") ||
		!strings.Contains(words, "journalctl -u "+svc) || !strings.Contains(words, "the next Open") ||
		!strings.Contains(words, "reset-failed") || !strings.Contains(words, "this read changed nothing") {
		t.Fatalf("State's words: %s", words)
	}
	if dbmCodeKind[dbmUnitFailed] != "verified" {
		t.Fatalf("kind: %q", dbmCodeKind[dbmUnitFailed])
	}
	// The read changed nothing: no reset, no start.
	if len(f.called("reset-failed")) != 0 || len(f.called("start")) != 0 {
		t.Fatalf("State changed units: %q", f.calls)
	}

	// Prepare names them too, says it resets them, and does so.
	prepare := f.sys.Prepare(context.Background(), 7)
	if !prepare.OK {
		t.Fatalf("Prepare: %+v", prepare)
	}
	count := 0
	for _, finding := range prepare.Findings {
		if finding.Code == dbmUnitFailed {
			count++
			if !strings.Contains(finding.Got, "when this Open came") || !strings.Contains(finding.Want, "this Open resets") {
				t.Fatalf("Prepare's words: %+v", finding)
			}
		}
	}
	if count != 3 || len(f.called("reset-failed")) != 1 || len(f.called("start")) != 1 {
		t.Fatalf("Prepare named %d, calls %q", count, f.calls)
	}

	// Nothing failed: nothing named.
	g := newDBMFake(t, true, dbmMariaDB)
	dbmInstalled(t, g)
	for _, resp := range []struct {
		name     string
		findings int
	}{{"State", dbmCountCode(g.sys.State(context.Background(), 7).Findings)}, {"Prepare", dbmCountCode(g.sys.Prepare(context.Background(), 7).Findings)}} {
		if resp.findings != 0 {
			t.Fatalf("%s names a failed unit where none failed", resp.name)
		}
	}
}

func dbmCountCode(findings []transport.DBManagerFinding) int {
	n := 0
	for _, finding := range findings {
		if finding.Code == dbmUnitFailed {
			n++
		}
	}
	return n
}
