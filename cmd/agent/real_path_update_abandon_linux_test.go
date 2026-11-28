//go:build linux

package main

import (
	"context"
	"encoding/json"
	"net"
	"net/rpc"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

// TestTheUpdatesAbandonOnTheRealPath (alpha.150 fourth fix round): the
// Agent's own answers to the exact abandon the page asks for after a refused
// start, from its real handler and its real request store (a test root)
// through the real transport (net/rpc, gob, over a pipe):
//   - receipt: nothing exists for the request id, so the negative receipt is
//     written and returned;
//   - attempt_exists: an attempt of the same id is already queued, so it is
//     returned unchanged (the store never overwrites an attempt);
//   - late_start: a start of the same id after the receipt is refused.
//
// The identity is the panel tests' request (cmd/panel
// system_update_handlers_test.go), so cmd/panel's real_path_update_abandon_test.go
// sends exactly these answers into the panel's real abandon. They are kept in
// web/tests/fixtures/real-path/agent-update-abandon.json;
// CELIKPANEL_WRITE_REAL_PATH=1 writes the fixture instead of comparing it.
func TestTheUpdatesAbandonOnTheRealPath(t *testing.T) {
	withSystemUpdateBuild(t, "v0.1.0-alpha.13", strings.Repeat("c", 40))
	root := linuxSystemUpdateTestRoot(t)
	backend := newLinuxSystemUpdateBackend()
	backend.stateRoot = root
	backend.floorPath = filepath.Join(root, "missing-floor")
	backend.unitState = nil
	backend.resetFailedUnit = nil
	backend.observe = nil
	backend.launch = func(context.Context, string) error { return nil }
	backend.acquireIdle = func() (systemUpdateIdleLease, error) { return &testSystemUpdateIdleLease{}, nil }
	service := newSystemUpdateService(&fakeSystemUpdateFetcher{}, backend, "linux", "amd64")
	at := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	service.now = func() time.Time { return at }

	globalSystemUpdateMu.Lock()
	oldService, oldErr := globalSystemUpdateService, globalSystemUpdateErr
	globalSystemUpdateService, globalSystemUpdateErr = service, nil
	globalSystemUpdateMu.Unlock()
	t.Cleanup(func() {
		globalSystemUpdateMu.Lock()
		globalSystemUpdateService, globalSystemUpdateErr = oldService, oldErr
		globalSystemUpdateMu.Unlock()
	})

	server := rpc.NewServer()
	if err := server.RegisterName("Agent", &Agent{}); err != nil {
		t.Fatal(err)
	}
	serverConn, clientConn := net.Pipe()
	go server.ServeConn(serverConn)
	client := rpc.NewClient(clientConn)
	defer client.Close()

	request := func(id string) transport.SystemUpdateAbandonRequest {
		return transport.SystemUpdateAbandonRequest{
			RequestID: id, TargetVersion: "v0.1.0-alpha.14", TargetCommit: strings.Repeat("d", 40),
			TargetSequence: "14", TargetOS: "linux", TargetArch: "amd64",
			TargetArchiveSHA256: strings.Repeat("b", 64), TargetArchiveSize: "1048576",
			ExpectedCurrentVersion: "v0.1.0-alpha.13", ExpectedCurrentCommit: strings.Repeat("c", 40),
		}
	}
	const receiptID, attemptID = "0123456789abcdef0123456789abcdef", "fedcba9876543210fedcba9876543210"

	var receipt transport.SystemUpdateStatusResponse
	abandonReceipt := request(receiptID)
	if err := client.Call("Agent.AbandonSystemUpdate", &abandonReceipt, &receipt); err != nil {
		t.Fatal(err)
	}
	if !receipt.Found || receipt.Status != systemUpdateFailed || receipt.Error != transport.SystemUpdateAbandonedError {
		t.Fatalf("the receipt: %+v", receipt)
	}

	// An attempt of the same id already exists (queued by a copy of the start).
	queued := &systemUpdateState{
		Version: systemUpdateStateVersion, RequestID: attemptID, Status: systemUpdateQueued,
		TargetVersion: "v0.1.0-alpha.14", TargetCommit: strings.Repeat("d", 40), TargetSequence: "14",
		TargetOS: "linux", TargetArch: "amd64", TargetArchiveSHA256: strings.Repeat("b", 64), TargetArchiveSize: "1048576",
		ExpectedCurrentVersion: "v0.1.0-alpha.13", ExpectedCurrentCommit: strings.Repeat("c", 40),
		CreatedAt: "2026-11-28T11:59:00Z", UpdatedAt: "2026-11-28T11:59:00Z",
	}
	if err := writeSystemUpdateState(root, queued, nil); err != nil {
		t.Fatal(err)
	}
	var existing transport.SystemUpdateStatusResponse
	abandonAttempt := request(attemptID)
	if err := client.Call("Agent.AbandonSystemUpdate", &abandonAttempt, &existing); err != nil {
		t.Fatal(err)
	}
	if !existing.Found || existing.Status != systemUpdateQueued || existing.Error != "" {
		t.Fatalf("the existing attempt: %+v", existing)
	}
	if kept, err := readSystemUpdateState(root, attemptID); err != nil || kept.Status != systemUpdateQueued {
		t.Fatalf("the attempt was changed: %+v %v", kept, err)
	}

	// A later copy of the start with the receipt's id is refused.
	var late transport.SystemUpdateStartResponse
	if err := client.Call("Agent.StartSystemUpdate", &abandonReceipt, &late); err != nil {
		t.Fatal(err)
	}
	if late.Accepted || late.Error != transport.SystemUpdateAbandonedError {
		t.Fatalf("the late start: %+v", late)
	}

	path := filepath.Join("../../web/tests/fixtures/real-path", "agent-update-abandon.json")
	got, err := json.MarshalIndent(map[string]any{"receipt": receipt, "attempt_exists": existing, "late_start": late}, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if os.Getenv("CELIKPANEL_WRITE_REAL_PATH") == "1" {
		if err := os.WriteFile(path, append(got, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var want, have any
	if json.Unmarshal(raw, &want) != nil || json.Unmarshal(got, &have) != nil || !reflect.DeepEqual(want, have) {
		t.Fatalf("the Agent's answer on the real path is not the kept one (%s):\n%s", path, got)
	}
}
