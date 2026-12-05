package main

import (
	"context"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

// A program that has just been started is not called a problem (5 Dec 2026):
// the owner pressed Restart on a healthy program and the Programs tab showed
// "does not listen … who acts: you" for the one second before it listened.
// Within the start wait a deploy gives (runtimeAppStartTimeout) an active
// program that does not listen yet reads as starting; after it, or when its
// age is not known, not_listening stands as before. A read starts nothing.
// Yeni başlatılan program sorun sayılmaz; okuma hiçbir şey başlatmaz.

func TestRuntimeAppStartingWithinTheStartWaitIsNotAProblem(t *testing.T) {
	wait := runtimeAppStartTimeout
	active := func(ms int64) *transport.RuntimeAppStatusResponse {
		return &transport.RuntimeAppStatusResponse{Unit: transport.AppUnitState{Present: true, Active: true}, ActiveForMS: ms}
	}
	cases := []struct {
		name     string
		status   *transport.RuntimeAppStatusResponse
		starting bool
		states   string
	}{
		{"one second after the start", active(1000), true, ""},
		{"just inside the wait", active(wait.Milliseconds() - 1), true, ""},
		{"the wait has passed", active(wait.Milliseconds()), false, "not_listening"},
		{"its age is not known", active(0), false, "not_listening"},
		{"it listens", func() *transport.RuntimeAppStatusResponse { s := active(1000); s.Serving = true; return s }(), false, ""},
		{"another program holds the port", func() *transport.RuntimeAppStatusResponse { s := active(1000); s.Squatted = true; return s }(), false, "port_taken"},
		{"it listens beyond loopback", func() *transport.RuntimeAppStatusResponse {
			s := active(1000)
			s.Exposed = []string{"0.0.0.0:30001"}
			return s
		}(), false, "listens_elsewhere"},
		{"it is stopped", &transport.RuntimeAppStatusResponse{Unit: transport.AppUnitState{Present: true}, ActiveForMS: 1000}, false, ""},
	}
	for _, c := range cases {
		if got := runtimeAppStarting(c.status); got != c.starting {
			t.Errorf("%s: starting %v, want %v", c.name, got, c.starting)
		}
		got := runtimeAppStates(runtimeGuidanceInput{Status: c.status})
		joined := ""
		for i, code := range got {
			if i > 0 {
				joined += ","
			}
			joined += code
		}
		if joined != c.states {
			t.Errorf("%s: states %q, want %q", c.name, joined, c.states)
		}
	}
	if runtimeAppStarting(nil) {
		t.Fatal("no status is not starting")
	}
}

// startingRuntimeNative answers like the fake, except that an active program
// does not listen yet and has been up for activeForMS.
type startingRuntimeNative struct {
	*fakeRuntimeNative
	activeForMS int64
}

func (s *startingRuntimeNative) status(ctx context.Context, req transport.RuntimeAppStatusRequest) (transport.RuntimeAppStatusResponse, error) {
	resp, err := s.fakeRuntimeNative.status(ctx, req)
	if resp.Unit.Active {
		resp.Serving, resp.Health, resp.ActiveForMS = false, transport.RuntimeAppHealth{}, s.activeForMS
	}
	return resp, err
}

func TestRuntimeViewSaysStartingAndTheReadStartsNothing(t *testing.T) {
	f := newRuntimeFixture(t)
	runtimeAppStartTimeout = 2 * time.Minute
	f.offerRuntime(t, "")
	f.create(t)
	a, _, err := f.panel.runtimeAppForDomain(context.Background(), 9902)
	if err != nil {
		t.Fatal(err)
	}
	f.rt.mu.Lock()
	f.rt.units[a.ID] = transport.AppUnitState{Present: true, Active: true, Enabled: true}
	f.rt.mu.Unlock()
	native := &startingRuntimeNative{fakeRuntimeNative: f.rt, activeForMS: 1000}
	runtimeAppNativeOverride = native

	before := f.rt.mutations()
	for i := 0; i < 3; i++ {
		v := f.view(t, 9703)
		if v.App == nil || !v.App.Starting || containsString(v.App.States, "not_listening") {
			t.Fatalf("one second after the start: %+v", v.App)
		}
	}
	if f.rt.mutations() != before {
		t.Fatalf("a status read changed something: %v", f.rt.calls)
	}

	native.activeForMS = (2 * time.Minute).Milliseconds() + 1
	if v := f.view(t, 9703); v.App.Starting || !containsString(v.App.States, "not_listening") {
		t.Fatalf("after the start wait the notice stands: %+v", v.App)
	}
	native.activeForMS = 0
	if v := f.view(t, 9703); v.App.Starting || !containsString(v.App.States, "not_listening") {
		t.Fatalf("an unknown age is not starting: %+v", v.App)
	}
}
