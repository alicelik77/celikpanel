package main

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

// The move after an update (13 December 2026, docs/FILE-ACCESS-VIEW.md):
// which attempts are final, and what reaches the audit trail.

type fileAccessViewMoveSeams struct {
	offered  bool
	offerErr error
	updating bool
	leased   bool
	answer   transport.MoveFileAccessViewsResponse
	callErr  error
	calls    [][]transport.FileAccessSite
	released int
}

func installFileAccessViewMoveSeams(t *testing.T) *fileAccessViewMoveSeams {
	t.Helper()
	seams := &fileAccessViewMoveSeams{offered: true, leased: true}
	savedBegin, savedUpdating, savedOffered, savedThrough := fileAccessViewMoveBegin, fileAccessViewMoveUpdating, fileAccessViewMoveOffered, fileAccessViewMoveThroughAgent
	savedSleep := fileAccessViewMoveSleep
	t.Cleanup(func() {
		fileAccessViewMoveBegin, fileAccessViewMoveUpdating, fileAccessViewMoveOffered, fileAccessViewMoveThroughAgent = savedBegin, savedUpdating, savedOffered, savedThrough
		fileAccessViewMoveSleep = savedSleep
	})
	fileAccessViewMoveSleep = func(time.Duration) {}
	fileAccessViewMoveBegin = func(*Panel, context.Context) (func(), bool) {
		if !seams.leased {
			return nil, false
		}
		return func() { seams.released++ }, true
	}
	fileAccessViewMoveUpdating = func(*Panel, context.Context) bool { return seams.updating }
	fileAccessViewMoveOffered = func(*Panel, context.Context) (bool, error) { return seams.offered, seams.offerErr }
	fileAccessViewMoveThroughAgent = func(_ *Panel, _ context.Context, sites []transport.FileAccessSite) (transport.MoveFileAccessViewsResponse, error) {
		seams.calls = append(seams.calls, sites)
		return seams.answer, seams.callErr
	}
	return seams
}

func TestFileAccessViewMoveSendsEveryHostingSiteWithItsDomain(t *testing.T) {
	seams := installFileAccessViewMoveSeams(t)
	panel := newFileAccessPanel(t, &fileAccessPanelAgent{})
	seams.answer = transport.MoveFileAccessViewsResponse{Moves: []transport.FileAccessViewMove{
		{Username: "example_com", Outcome: transport.FileAccessViewMoved},
		{Username: "shop_example_com", Outcome: transport.FileAccessViewKept, Kept: transport.FileAccessKeptFTPOwner},
		{Username: "paused_test", Outcome: transport.FileAccessViewAlready},
	}}
	if !panel.fileAccessViewMoveOnce(context.Background()) {
		t.Fatal("a finished move was not final")
	}
	if len(seams.calls) != 1 || seams.released != 1 {
		t.Fatalf("calls %d released %d", len(seams.calls), seams.released)
	}
	got := map[int]transport.FileAccessSite{}
	for _, site := range seams.calls[0] {
		got[site.DomainID] = site
	}
	// The DNS-only domain has no files and is not sent.
	if len(got) != 3 || got[7105].Username != "" {
		t.Fatalf("sites %+v", seams.calls[0])
	}
	if site := got[7103]; site.Domain != "example.com" || site.Username != "example_com" || site.SubscriptionID != 7102 {
		t.Fatalf("site %+v", site)
	}
	// Moved and kept accounts are in the audit trail; an account already
	// moved writes nothing.
	rows, err := panel.db.GetDB().Query(`SELECT action FROM audit_logs WHERE action LIKE 'file_access.view_%' ORDER BY id`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var actions []string
	for rows.Next() {
		var action string
		if err := rows.Scan(&action); err != nil {
			t.Fatal(err)
		}
		actions = append(actions, action)
	}
	if len(actions) != 2 || actions[0] != "file_access.view_moved" || actions[1] != "file_access.view_kept" {
		t.Fatalf("audit %v", actions)
	}
}

func TestFileAccessViewMoveAttemptsEndOnlyWhenNothingIsLeft(t *testing.T) {
	cases := []struct {
		name  string
		setup func(*fileAccessViewMoveSeams)
		final bool
		calls int
	}{
		{"an earlier Agent changes nothing", func(s *fileAccessViewMoveSeams) { s.offered = false }, true, 0},
		{"the Agent cannot be asked", func(s *fileAccessViewMoveSeams) { s.offerErr = errors.New("not connected") }, false, 0},
		{"an update is being installed", func(s *fileAccessViewMoveSeams) { s.updating = true }, false, 0},
		{"the server is busy", func(s *fileAccessViewMoveSeams) { s.leased = false }, false, 0},
		{"the Agent waits for an update", func(s *fileAccessViewMoveSeams) {
			s.answer = transport.MoveFileAccessViewsResponse{Error: "an update is being installed", Pending: true, UpdateState: "update_running"}
		}, false, 1},
		{"something is left for later", func(s *fileAccessViewMoveSeams) {
			s.answer = transport.MoveFileAccessViewsResponse{Pending: true, JailsKept: []int{7102}}
		}, false, 1},
		{"an Agent without the method", func(s *fileAccessViewMoveSeams) {
			s.callErr = errors.New("rpc: can't find method Agent.MoveFileAccessViewsV1")
		}, true, 1},
		{"the call failed", func(s *fileAccessViewMoveSeams) { s.callErr = errors.New("connection reset") }, false, 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			seams := installFileAccessViewMoveSeams(t)
			panel := newFileAccessPanel(t, &fileAccessPanelAgent{})
			c.setup(seams)
			if got := panel.fileAccessViewMoveOnce(context.Background()); got != c.final {
				t.Fatalf("final %v, want %v", got, c.final)
			}
			if len(seams.calls) != c.calls {
				t.Fatalf("calls %d, want %d", len(seams.calls), c.calls)
			}
			if c.calls > 0 && seams.released != 1 {
				t.Fatalf("the lease was not given back: %d", seams.released)
			}
		})
	}
}

func TestFileAccessViewMoveRecordsAFailure(t *testing.T) {
	seams := installFileAccessViewMoveSeams(t)
	panel := newFileAccessPanel(t, &fileAccessPanelAgent{})
	seams.answer = transport.MoveFileAccessViewsResponse{Pending: true, Moves: []transport.FileAccessViewMove{
		{Username: "example_com", Outcome: transport.FileAccessViewFailed, Kept: transport.FileAccessKeptFailed, Detail: "sshd refused the configuration"},
	}}
	if panel.fileAccessViewMoveOnce(context.Background()) {
		t.Fatal("a failed account was final")
	}
	var action, resource string
	if err := panel.db.GetDB().QueryRow(`SELECT action, COALESCE(resource_type, '') FROM audit_logs ORDER BY id DESC LIMIT 1`).Scan(&action, &resource); err != nil {
		t.Fatal(err)
	}
	if action != "file_access.view_failed" || resource != "file_access" {
		t.Fatalf("audit %q %q", action, resource)
	}
}

func TestFileAccessViewMoveRunsUntilAnAttemptIsFinal(t *testing.T) {
	seams := installFileAccessViewMoveSeams(t)
	panel := newFileAccessPanel(t, &fileAccessPanelAgent{})
	seams.answer = transport.MoveFileAccessViewsResponse{Pending: true}
	savedAttempts := fileAccessViewMoveAttempts
	t.Cleanup(func() { fileAccessViewMoveAttempts = savedAttempts })
	fileAccessViewMoveAttempts = 3
	panel.runFileAccessViewMoveAttempts()
	if len(seams.calls) != 3 {
		t.Fatalf("attempts %d", len(seams.calls))
	}
	seams.calls, seams.answer = nil, transport.MoveFileAccessViewsResponse{}
	panel.runFileAccessViewMoveAttempts()
	if len(seams.calls) != 1 {
		t.Fatalf("attempts after a final one %d", len(seams.calls))
	}
}
