//go:build linux

package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"log"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// The fault found on Ubuntu 26.04 on 25 December 2026: AppArmor lets wg-quick
// and wg read a configuration below /etc/wireguard only, and CelikPanel gave
// them files in /tmp. The fake tools of newVPNRPCTestHost refuse the same way,
// so every test of the VPN's users runs under that rule.

var vpnApplyTestPrivateKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{77}, 32))

// vpnApplyTestHost is a server whose VPN runs, with a private key in its
// configuration, and the panel's log caught.
func vpnApplyTestHost(t *testing.T) (vpnRPCTestHost, []byte, *bytes.Buffer) {
	t.Helper()
	host := newVPNRPCTestHost(t)
	config := bytes.Replace(managedVPNTestConfig("original"),
		[]byte("[Interface]\n"), []byte("[Interface]\nPrivateKey = "+vpnApplyTestPrivateKey+"\n"), 1)
	for path, content := range map[string][]byte{
		host.configPath: config, host.liveConfigPath: config, host.interfacePath: []byte("1\n"),
	} {
		if err := os.WriteFile(path, content, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	var logged bytes.Buffer
	previous := log.Writer()
	log.SetOutput(&logged)
	t.Cleanup(func() { log.SetOutput(previous) })
	return host, config, &logged
}

func leaveVPNApplyLeftovers(t *testing.T) {
	t.Helper()
	if err := os.Mkdir(wgApplyDir(), 0o700); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{wgApplySourcePath(), wgApplyStrippedPath()} {
		if err := os.WriteFile(path, []byte("left by a crash"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func requireNoVPNApplyDirectory(t *testing.T) {
	t.Helper()
	if _, err := os.Lstat(wgApplyDir()); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the VPN's working folder stayed: %v", err)
	}
}

func requireVPNFile(t *testing.T, path string, want []byte) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(got, want) {
		t.Fatalf("%s changed (%v): %q", path, err, got)
	}
}

func requireNoVPNTestKey(t *testing.T, texts ...string) {
	t.Helper()
	for _, text := range texts {
		if strings.Contains(text, vpnApplyTestPrivateKey) || strings.Contains(text, "PrivateKey") {
			t.Fatalf("the private key's line reached a log or an answer: %q", text)
		}
	}
}

func syncVPNApplyTestPeers(t *testing.T, generation int64) (SyncVPNPeersResponse, *serviceMutationManager, string) {
	t.Helper()
	peers, commitment := vpnPeerSyncRecoveryPayload(t, generation)
	binding, manager := beginVPNRPCTestMutationWithManager(t, "vpn_peer_sync", commitment.Qualifier)
	var response SyncVPNPeersResponse
	if err := (&Agent{}).SyncVPNPeersV2(&SyncVPNPeersRequest{
		ServiceMutationBinding: binding, DesiredGeneration: generation, Peers: peers,
	}, &response); err != nil {
		t.Fatal(err)
	}
	return response, manager, commitment.Qualifier
}

func TestSyncVPNPeersV2WorksWhereTheToolsReadOnlyTheirOwnFolder(t *testing.T) {
	host, original, logged := vpnApplyTestHost(t)
	leaveVPNApplyLeftovers(t)
	response, manager, _ := syncVPNApplyTestPeers(t, 61)
	if response.Error != "" || !response.Applied || response.AppliedGeneration != 61 {
		t.Fatalf("the user list was not applied: %+v", response)
	}
	if job := manager.status(testMutationRequestID); job == nil || job.Status != serviceMutationStatusSucceeded {
		t.Fatalf("job=%+v", job)
	}
	published, err := os.ReadFile(host.configPath)
	if err != nil || bytes.Equal(published, original) {
		t.Fatalf("the new configuration was not published (%v)", err)
	}
	requireVPNFile(t, host.liveConfigPath, published)
	requireNoVPNApplyDirectory(t)
	requireNoVPNTestKey(t, logged.String())
}

// Nothing before `wg syncconf` can change the interface: such a failure is
// clean, says why, and leaves the server free.
func TestSyncVPNPeersV2FailureBeforeTheInterfaceIsTouchedHoldsNothing(t *testing.T) {
	host, original, logged := vpnApplyTestHost(t)
	t.Setenv("VPN_TEST_STRIP_DENIED", "1")
	response, manager, _ := syncVPNApplyTestPeers(t, 62)
	if response.Applied || !strings.Contains(response.Error, "abandoned without changing anything on this server") ||
		!strings.Contains(response.Error, "Reason: wg-quick strip failed") ||
		!strings.Contains(response.Error, "not permitted") {
		t.Fatalf("answer = %+v", response)
	}
	job := manager.status(testMutationRequestID)
	requireVPNPeerSyncCleanFailure(t, job, vpnPeerSyncFailedUntouchedCode, "wg-quick strip failed", false)
	requireVPNFile(t, host.configPath, original)
	requireVPNFile(t, host.liveConfigPath, original)
	requireNoVPNApplyDirectory(t)
	requireNoVPNTestKey(t, response.Error, job.ErrorMessage, logged.String())
	requireReleasedVPNHost(t, manager)
}

// Once `wg syncconf` began, the caution stays, and the answer says why.
func TestSyncVPNPeersV2FailureOfTheInterfaceItselfStillHolds(t *testing.T) {
	_, _, logged := vpnApplyTestHost(t)
	t.Setenv("VPN_TEST_SYNCCONF_FAIL_ALWAYS", "1")
	response, manager, qualifier := syncVPNApplyTestPeers(t, 63)
	if response.Applied || !strings.Contains(response.Error, "automatic recovery is required. Reason: wg syncconf failed") {
		t.Fatalf("answer = %+v", response)
	}
	assertVPNPeerSyncRollbackPoisoned(t, manager, qualifier)
	requireNoVPNApplyDirectory(t)
	requireNoVPNTestKey(t, response.Error, logged.String())
}

func TestVPNPeerSyncRecoveryBeforeTheInterfaceIsTouchedReleasesTheLedger(t *testing.T) {
	for _, legacy := range []bool{false, true} {
		host, original, logged := vpnApplyTestHost(t)
		t.Setenv("VPN_TEST_STRIP_DENIED", "1")
		var root string
		if legacy {
			root = stageLegacyVPNPeerSyncRecovery(t)
		} else {
			root, _ = stageCommittedVPNPeerSyncRecovery(t, host, original)
		}
		leaveVPNApplyLeftovers(t)
		reloaded := reloadVPNPeerSyncTestManager(t, root)
		job := reloaded.status(testMutationRequestID)
		if job == nil || job.Status != serviceMutationStatusFailed ||
			!strings.Contains(job.ErrorMessage, "wg-quick strip failed") {
			t.Fatalf("legacy %v: job=%+v", legacy, job)
		}
		requireVPNFile(t, host.configPath, original)
		requireVPNFile(t, host.liveConfigPath, original)
		requireNoVPNApplyDirectory(t)
		requireNoVPNTestKey(t, job.ErrorMessage, logged.String())
		requireReleasedVPNHost(t, reloaded)
	}
}

// stageLegacyVPNPeerSyncRecovery leaves an active job without a commitment.
func stageLegacyVPNPeerSyncRecovery(t *testing.T) string {
	t.Helper()
	_, commitment := vpnPeerSyncRecoveryPayload(t, 55)
	manager, root := newMutationTestManager(t)
	beginMutationTestJobWithIdentity(t, manager, "vpn_peer_sync", "wireguard", commitment.Qualifier)
	manager.mu.Lock()
	before := cloneServiceMutationLedger(manager.ledger)
	manager.active.job.PackageName = ""
	manager.active.job.UpdatedAt = manager.now()
	err := manager.persistLedgerMutationLocked(before)
	manager.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	abandonVPNPeerSyncTestRuntime(t, manager)
	return root
}

// The server the fault was found on: the job of the earlier release still runs
// in the ledger and the VPN is up. The new Agent's start completes the recovery
// and the server is free, with the VPN as its saved configuration says.
func TestVPNPeerSyncRecoveryReleasesAServerHeldByTheEarlierRelease(t *testing.T) {
	host, original, logged := vpnApplyTestHost(t)
	root, commitment := stageCommittedVPNPeerSyncRecovery(t, host, original)
	stage, err := stageAtomicFile(host.configPath,
		markedVPNPeerSyncTestConfig(t, testMutationRequestID, commitment.Qualifier), 0o600)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(host.liveConfigPath, []byte("half applied"), 0o600); err != nil {
		t.Fatal(err)
	}
	leaveVPNApplyLeftovers(t)
	reloaded := reloadVPNPeerSyncTestManager(t, root)
	if job := reloaded.status(testMutationRequestID); job == nil || serviceMutationStatusActive(job.Status) {
		t.Fatalf("job=%+v", job)
	}
	requireVPNFile(t, host.configPath, original)
	requireVPNFile(t, host.liveConfigPath, original)
	if _, err := os.Lstat(stage); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the stage stayed: %v", err)
	}
	requireNoVPNApplyDirectory(t)
	requireNoVPNTestKey(t, logged.String())
	requireReleasedVPNHost(t, reloaded)
}

// Removing WireGuard takes the folder a crash left, and nothing of the owner's.
func TestVPNRemovalTakesTheWorkingFolderAndNothingOfTheOwners(t *testing.T) {
	useTempVPNGuardPaths(t)
	host, original, _ := vpnApplyTestHost(t)
	leaveVPNApplyLeftovers(t)
	mine := filepath.Join(wgConfDir, "office.conf")
	if err := os.WriteFile(mine, []byte("mine"), 0o600); err != nil {
		t.Fatal(err)
	}
	removed, kept, notes := runRemovalCleanup(context.Background(), removalCleanupFor("wireguard", "apt"), removalCleanupOps{})
	if len(kept) != 0 || len(notes) != 0 ||
		!reflect.DeepEqual(removed, []string{wgApplySourcePath(), wgApplyStrippedPath(), wgApplyDir()}) {
		t.Fatalf("removed %v kept %v notes %v", removed, kept, notes)
	}
	requireVPNFile(t, mine, []byte("mine"))
	requireVPNFile(t, host.configPath, original)

	// A link in the folder's place is not followed.
	if err := os.Symlink(wgConfDir, wgApplyDir()); err != nil {
		t.Fatal(err)
	}
	runRemovalCleanup(context.Background(), removalCleanupFor("wireguard", "apt"), removalCleanupOps{})
	requireVPNFile(t, host.configPath, original)
}
