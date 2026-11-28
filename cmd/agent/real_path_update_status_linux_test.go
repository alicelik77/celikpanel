//go:build linux

package main

import (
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

// TestTheUpdatesStatusReadOnTheRealPath (alpha.150 fifth fix round, review
// finding 2): the Agent's own answers to the exact status read the page sends
// while it follows a request, from its real handler and its real request
// store (a test root) through the real transport (net/rpc, gob, over a pipe):
//   - not_found: nothing exists for the request id;
//   - store_unreadable: a record in the store cannot be read, so the store
//     cannot say whether this request exists.
//
// cmd/panel's real_path_update_status_test.go sends exactly these answers into
// the panel's real status handler. They are kept in
// web/tests/fixtures/real-path/agent-update-status.json;
// CELIKPANEL_WRITE_REAL_PATH=1 writes the fixture instead of comparing it.
func TestTheUpdatesStatusReadOnTheRealPath(t *testing.T) {
	withSystemUpdateBuild(t, "v0.1.0-alpha.13", strings.Repeat("c", 40))
	root := linuxSystemUpdateTestRoot(t)
	backend := newLinuxSystemUpdateBackend()
	backend.stateRoot = root
	backend.floorPath = filepath.Join(root, "missing-floor")
	backend.unitState = nil
	backend.resetFailedUnit = nil
	backend.observe = nil
	service := newSystemUpdateService(&fakeSystemUpdateFetcher{}, backend, "linux", "amd64")
	service.now = func() time.Time { return time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC) }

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

	const requestID = "0123456789abcdef0123456789abcdef"
	read := func() transport.SystemUpdateStatusResponse {
		t.Helper()
		var reply transport.SystemUpdateStatusResponse
		if err := client.Call("Agent.SystemUpdateStatus", &transport.SystemUpdateStatusRequest{RequestID: requestID}, &reply); err != nil {
			t.Fatal(err)
		}
		return reply
	}
	notFound := read()
	if notFound.Found || notFound.Error != "" {
		t.Fatalf("not found: %+v", notFound)
	}

	// Another request's record cannot be read (not canonical).
	if err := os.WriteFile(systemUpdateStatePath(root, strings.Repeat("e", 32)), []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	unreadable := read()
	if unreadable.Found || unreadable.Error == "" {
		t.Fatalf("store unreadable: %+v", unreadable)
	}

	path := filepath.Join("../../web/tests/fixtures/real-path", "agent-update-status.json")
	got, err := json.MarshalIndent(map[string]any{"not_found": notFound, "store_unreadable": unreadable}, "", "  ")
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
