package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/mutationpayload"
	"github.com/alicelik/celikpanel/internal/transport"
)

// newStandalonePDNSCreationFixture is the alpha.163 lab's held case on a
// standalone PowerDNS: a new zone written to the PowerDNS database (the
// publication done), its check not yet passed.
func newStandalonePDNSCreationFixture(t *testing.T, stateDir string) standalonePDNSDeletionFixture {
	t.Helper()
	ctx := context.Background()
	t.Setenv("CELIKPANEL_AGENT_STATE_DIR", stateDir)
	previousConf := dnsClusterConf
	previousProbe := probeDNSZoneSOA
	dnsClusterConf = filepath.Join(t.TempDir(), "absent-celikpanel-cluster.conf")
	t.Cleanup(func() {
		dnsClusterConf = previousConf
		probeDNSZoneSOA = previousProbe
	})
	state := legacyDurableDNSState(transport.DNSEnginePowerDNS)
	if err := writeDNSEngineState(state); err != nil {
		t.Fatalf("write standalone PowerDNS state: %v", err)
	}
	dbPath := filepath.Join(t.TempDir(), "pdns.sqlite3")
	db, err := initializePDNSEngineDB(ctx, dbPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := initializePDNSEngineReceipts(ctx, db); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `
		INSERT INTO celikpanel_dns_engine_manifest_receipt
		 (singleton, engine, engine_epoch, request_id, owner_id, qualifier,
		  source_revision, zone_count, snapshot_bytes, schema)
		VALUES (1, 'pdns', ?, ?, ?, ?, ?, 0, 0, ?)`,
		state.EngineEpoch, state.MutationRequestID, state.MutationOwnerID,
		state.ManifestQualifier, state.SourceRevision, pdnsManifestSchema,
	); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CELIKPANEL_PDNS_DB", dbPath)
	const domain = "a163n.test"
	binding := transport.ServiceMutationBinding{
		MutationRequestID: strings.Repeat("c", 32),
		MutationOwnerID:   strings.Repeat("d", 32),
	}
	create, err := mutationpayload.CanonicalDNSZoneSyncV3(
		transport.DNSEnginePowerDNS, 1, 1, domain, false, "NATIVE",
		testPDNSEngineRecords(domain),
	)
	if err != nil {
		t.Fatal(err)
	}
	if err := applyPDNSV3ZoneDatabaseForState(ctx, dbPath, create, binding, state); err != nil {
		t.Fatalf("publish the new zone: %v", err)
	}
	return standalonePDNSDeletionFixture{
		state: state, binding: binding, dbPath: dbPath,
		zone: transport.DNSEngineSwitchZoneSnapshot{
			Domain: domain, DesiredGeneration: create.DesiredGeneration,
			ZoneType: create.ZoneType, Records: create.Records,
			ZoneQualifier: create.Qualifier,
		},
	}
}

// TestDNSNotListeningIsRefusedWithoutAHold: the refusal made before the change
// crosses the wire as the reviewed reason, the attempt ends as a failure and
// nothing else on the server is held.
func TestDNSNotListeningIsRefusedWithoutAHold(t *testing.T) {
	manager, _ := newMutationTestManager(t)
	installGlobalMutationTestManager(t, manager)
	request, commitment := dnsZoneV3LifecycleRequest(t)
	beginDNSZoneV3LifecycleJob(t, manager, commitment)
	useFakeDNSEngineBackend(t, &dnsZoneV3LifecycleBackend{
		syncFn: func(context.Context, mutationpayload.DNSZoneSyncV3Commitment, transport.ServiceMutationBinding) (string, error) {
			return "", requireDNSZoneAuthorityAnswerAddressWith(errDNSAuthorityNotListening)
		},
	})
	var response SyncDNSZoneV3Response
	if err := (&Agent{}).SyncDNSZoneV3(&request, &response); err != nil {
		t.Fatal(err)
	}
	if response.FailureReason != transport.DNSPublicationFailureDNSNotListening || response.Error == "" ||
		response.Synced || response.RecoveryPending || response.EngineEpoch != 0 {
		t.Fatalf("response=%+v", response)
	}
	manager.mu.Lock()
	health := manager.healthErrorLocked()
	manager.mu.Unlock()
	if health != nil {
		t.Fatalf("the refusal held the server: %v", health)
	}
	failed, err := manager.finish(&ServiceMutationFinishRequest{
		RequestID: testMutationRequestID, OwnerID: testMutationOwnerID, Success: false,
	})
	if err != nil || failed == nil || failed.Status != serviceMutationStatusFailed {
		t.Fatalf("terminal=%+v err=%v", failed, err)
	}
}

// requireDNSZoneAuthorityAnswerAddressWith wraps cause as the pre-change check
// does.
func requireDNSZoneAuthorityAnswerAddressWith(cause error) error {
	previous := dnsZoneAuthorityAnswerAddress
	defer func() { dnsZoneAuthorityAnswerAddress = previous }()
	dnsZoneAuthorityAnswerAddress = func(context.Context) (string, error) { return "", cause }
	return requireDNSZoneAuthorityAnswerAddress(context.Background())
}

// TestAServerHeldByTheFirstAddressLetsGoAtStart: the lab's receipt (the zone
// published, the check refused at the VPN address that sorts first) is all a
// held server keeps; the hold is recomputed at every start. With the bound
// address chosen, the start's recovery asks 192.0.3.210, finds the zone's
// exact SOA over UDP and TCP, completes the same operation and lets the server
// go; the VPN address is never asked. Where PowerDNS answers nowhere the hold
// stays (an unknown result is never turned into a pass).
func TestAServerHeldByTheFirstAddressLetsGoAtStart(t *testing.T) {
	manager, root := newMutationTestManager(t)
	stateDir := filepath.Join(root, "state")
	lockPath := filepath.Join(root, "service-mutation.lock")
	if err := os.MkdirAll(stateDir, 0o700); err != nil && !errors.Is(err, os.ErrExist) {
		t.Fatal(err)
	}
	fixture := newStandalonePDNSCreationFixture(t, stateDir)
	persistAppliedDNSZoneV3StartupLedger(t, manager, fixture)
	backend := &standaloneRecoveryBackend{}
	useFakeDNSEngineBackend(t, backend)
	expected, err := expectedDNSZoneAuthorities([]transport.DNSEngineSwitchZoneSnapshot{fixture.zone})
	if err != nil {
		t.Fatal(err)
	}
	var asked []string
	probeDNSZoneSOA = func(_ context.Context, network, address, domain string) (dnsSOAProbeResult, error) {
		asked = append(asked, network+" "+address)
		if address != dnsAuthorityLabPublic || domain != fixture.zone.Domain {
			return dnsSOAProbeResult{}, errors.New("read udp " + address + ":53: connection refused")
		}
		return dnsSOAProbeResult{
			LocalIP: address, Authoritative: true, RCode: dnsRCodeNoError,
			AnswerCount: 1, SOASerials: []uint32{expected[0].Serial}, AnswerSOAOwners: []string{domain},
		}, nil
	}
	// The cause: the first address in text order is the VPN's.
	if err := verifyDNSZoneAuthoritiesAt(context.Background(), dnsAuthorityLabVPN, expected, probeDNSZoneSOA); err == nil {
		t.Fatal("the VPN address answered in the fixture")
	}

	// PowerDNS bound nowhere: the result stays unknown and the hold stays.
	useDNSAuthorityLabHost(t, "")
	asked = nil
	held, err := newServiceMutationManager(stateDir, lockPath)
	if err == nil || held == nil || held.poisoned == nil {
		t.Fatalf("an unprovable publication did not hold: manager=%v err=%v", held != nil, err)
	}
	if len(asked) != 0 {
		t.Fatalf("asked %v although no address qualifies", asked)
	}
	releasePoisonedFirewallApplyTestManager(held)

	// The update's start: PowerDNS bound at the public address only.
	useDNSAuthorityLabHost(t, dnsAuthorityLabInventory)
	asked = nil
	recovered, err := newServiceMutationManager(stateDir, lockPath)
	if err != nil || recovered == nil {
		t.Fatalf("start did not recover the held publication: %v", err)
	}
	recovered.mu.Lock()
	healthErr := recovered.healthErrorLocked()
	active := recovered.ledger.ActiveRequestID
	recovered.mu.Unlock()
	if healthErr != nil || active != "" {
		t.Fatalf("recovered manager still held: health=%v active=%q", healthErr, active)
	}
	if strings.Join(asked, ",") != "udp "+dnsAuthorityLabPublic+",tcp "+dnsAuthorityLabPublic {
		t.Fatalf("recovery asked %v", asked)
	}
	wantPhase, err := formatDNSZoneSyncV3PublishedPhase(
		fixture.binding.MutationRequestID, fixture.zone.Domain, fixture.zone.ZoneQualifier,
	)
	if err != nil {
		t.Fatal(err)
	}
	job := recovered.status(fixture.binding.MutationRequestID)
	if job == nil || job.Status != serviceMutationStatusSucceeded || job.Phase != wantPhase {
		t.Fatalf("recovered job=%+v", job)
	}
}
