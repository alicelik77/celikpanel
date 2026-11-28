//go:build linux

package main

import (
	"context"
	"errors"
	"net"
	"net/rpc"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

// TestTheUpdatesAbandonWhileTheHostPolicyFailsOnTheRealPath (alpha.150 fifth
// fix round): while the host is still starting (or its package-manager policy
// cannot be verified) a start is refused and writes nothing, but the exact
// abandon still answers its negative receipt, because the receipt is only a
// record in the Agent's own request store. The real Agent handler, its real
// request store on a test root and the real transport (net/rpc, gob, over a
// pipe):
//   - the start is refused with the host's words and no record is written;
//   - the abandon answers the receipt;
//   - a later start with that id is refused, while the host still fails and
//     after it has recovered (then by the receipt itself);
//   - an attempt that exists is returned unchanged by the abandon.
func TestTheUpdatesAbandonWhileTheHostPolicyFailsOnTheRealPath(t *testing.T) {
	withSystemUpdateBuild(t, "v0.1.0-alpha.13", strings.Repeat("c", 40))
	root := linuxSystemUpdateTestRoot(t)
	backend := newLinuxSystemUpdateBackend()
	backend.stateRoot = root
	backend.floorPath = filepath.Join(root, "missing-floor")
	backend.unitState = nil
	backend.resetFailedUnit = nil
	backend.observe = nil
	launched := 0
	backend.launch = func(context.Context, string) error { launched++; return nil }
	backend.acquireIdle = func() (systemUpdateIdleLease, error) { return &testSystemUpdateIdleLease{}, nil }
	service := newSystemUpdateService(&fakeSystemUpdateFetcher{}, backend, "linux", "amd64")
	at := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	service.now = func() time.Time { return at }
	hostFails := true
	policyAsked := 0
	service.hostPolicyCheck = func() error {
		policyAsked++
		if hostFails {
			return errors.New("host is still starting; check for updates again after startup completes: systemd reports starting")
		}
		return nil
	}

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
	exact := request(receiptID)

	// The start is refused by the host policy and writes nothing.
	var refused transport.SystemUpdateStartResponse
	if err := client.Call("Agent.StartSystemUpdate", &exact, &refused); err != nil {
		t.Fatal(err)
	}
	if refused.Accepted || !strings.HasPrefix(refused.Error, "host is still starting") {
		t.Fatalf("the start while the host still starts: %+v", refused)
	}
	if policyAsked == 0 {
		t.Fatal("the start did not ask the host policy")
	}
	if _, err := os.Stat(systemUpdateStatePath(root, receiptID)); !os.IsNotExist(err) {
		t.Fatalf("the refused start wrote a record: %v", err)
	}
	if launched != 0 {
		t.Fatalf("the refused start launched %d workers", launched)
	}

	// The abandon answers the negative receipt in the same host state.
	var receipt transport.SystemUpdateStatusResponse
	if err := client.Call("Agent.AbandonSystemUpdate", &exact, &receipt); err != nil {
		t.Fatal(err)
	}
	if receipt.Error != transport.SystemUpdateAbandonedError || !receipt.Found || receipt.Status != systemUpdateFailed ||
		receipt.RequestID != receiptID {
		t.Fatalf("the abandon while the host still starts: %+v", receipt)
	}
	kept, err := readSystemUpdateState(root, receiptID)
	if err != nil || !systemUpdateStateIsAbandonReceipt(kept) {
		t.Fatalf("the receipt is not in the store: %+v %v", kept, err)
	}

	// A later start with that id is refused: while the host still fails ...
	var lateFailing transport.SystemUpdateStartResponse
	if err := client.Call("Agent.StartSystemUpdate", &exact, &lateFailing); err != nil {
		t.Fatal(err)
	}
	if lateFailing.Accepted {
		t.Fatalf("a later start while the host still starts: %+v", lateFailing)
	}
	// ... and once the host has started, by the receipt itself.
	hostFails = false
	var lateReady transport.SystemUpdateStartResponse
	if err := client.Call("Agent.StartSystemUpdate", &exact, &lateReady); err != nil {
		t.Fatal(err)
	}
	if lateReady.Accepted || lateReady.Error != transport.SystemUpdateAbandonedError {
		t.Fatalf("a later start after the host started: %+v", lateReady)
	}
	if launched != 0 {
		t.Fatalf("a fenced start launched %d workers", launched)
	}
	hostFails = true

	// An attempt that exists is returned unchanged in the failing host state.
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
	before, err := os.ReadFile(systemUpdateStatePath(root, attemptID))
	if err != nil {
		t.Fatal(err)
	}
	var existing transport.SystemUpdateStatusResponse
	abandonAttempt := request(attemptID)
	if err := client.Call("Agent.AbandonSystemUpdate", &abandonAttempt, &existing); err != nil {
		t.Fatal(err)
	}
	if !existing.Found || existing.Status != systemUpdateQueued || existing.Error != "" ||
		existing.CreatedAt != queued.CreatedAt || existing.UpdatedAt != queued.UpdatedAt {
		t.Fatalf("the existing attempt: %+v", existing)
	}
	after, err := os.ReadFile(systemUpdateStatePath(root, attemptID))
	if err != nil || string(after) != string(before) {
		t.Fatalf("the attempt's record was changed: %v", err)
	}
}
