package main

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/alicelik/celikpanel/internal/mutationpayload"
	"github.com/alicelik/celikpanel/internal/transport"
)

// Lab of 17 December 2026 (Ubuntu 26.04 and Debian 13): a zone deleted under
// PowerDNS keeps its V3 receipt with action "delete" while the Panel retires
// the zone's row, so the switch manifest no longer names it and the switch to
// BIND was refused for good ("authority outside the switch manifest"). The
// receipt of a finished deletion is accepted; every other difference is still
// refused, with the owner's sentence.

// retiredReceiptSourceFixture builds the PowerDNS database the way a server
// has it after "deleted.test" was deleted under PowerDNS (testPDNSSwitchManifest
// stages that zone as a deletion, so its receipt says "delete" and no domain
// row exists), and the BIND switch manifest the Panel builds afterwards: only
// example.test, without the retired zone.
func retiredReceiptSourceFixture(t *testing.T) (string, func() error) {
	t.Helper()
	candidate := testPDNSSwitchManifest(t)
	path := filepath.Join(t.TempDir(), "retired-receipt-source.sqlite3")
	binding := testPDNSEngineBinding()
	if err := buildPDNSSwitchCandidate(
		context.Background(), path, candidate, binding,
	); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CELIKPANEL_PDNS_DB", path)
	prepareManagedDNSReadinessTest(t, path)
	var sourceZones []transport.DNSEngineSwitchZoneSnapshot
	for _, zone := range candidate.Zones {
		if zone.Delete {
			// The Panel's row for this zone was retired with the deletion.
			continue
		}
		target, err := mutationpayload.CanonicalDNSZoneSyncV3(
			transport.DNSEngineBIND, 2, zone.DesiredGeneration,
			zone.Domain, zone.Delete, zone.ZoneType, zone.Records,
		)
		if err != nil {
			t.Fatal(err)
		}
		sourceZones = append(sourceZones, transport.DNSEngineSwitchZoneSnapshot{
			Ordinal: len(sourceZones), Domain: zone.Domain,
			DesiredGeneration: zone.DesiredGeneration, Delete: zone.Delete,
			ZoneType: zone.ZoneType, Records: target.Records,
			ZoneQualifier: target.Qualifier,
		})
	}
	if len(sourceZones) != 1 || sourceZones[0].Domain != "example.test" {
		t.Fatalf("fixture manifest zones = %+v", sourceZones)
	}
	manifest, err := mutationpayload.CanonicalDNSEngineSwitchManifest(
		transport.DNSEngineSwitchModeSwitch,
		transport.DNSEnginePowerDNS, transport.DNSEngineBIND,
		1, 2, 12, transport.DNSTopologyStandalone, sourceZones,
	)
	if err != nil {
		t.Fatal(err)
	}
	state := dnsEngineStateReceipt{
		Schema: dnsEngineStateSchema, Mode: candidate.Mode,
		Engine: transport.DNSEnginePowerDNS, EngineEpoch: candidate.TargetEpoch,
		SourceRevision:    candidate.SourceRevision,
		ManifestQualifier: candidate.Qualifier,
		MutationRequestID: binding.MutationRequestID,
		MutationOwnerID:   binding.MutationOwnerID,
	}
	return path, func() error {
		return verifyUnsignedPowerDNSForManifest(context.Background(), manifest, state)
	}
}

// The wire text the Panel classifies (cmd/panel dns_engine_named_rejection_test.go
// pins the same text as dnsEngineReasonPDNSOutsideManifest).
func TestPDNSOutsideManifestSentenceWire(t *testing.T) {
	const wire = "PowerDNS serves a zone, record or key that CelikPanel did not publish (for example one added on the server outside CelikPanel), so the switch would leave it behind; nothing was changed and PowerDNS keeps answering. The server owner adds that zone in CelikPanel or removes it from PowerDNS, then starts the change again."
	if pdnsAuthorityOutsideManifestSentence != wire {
		t.Fatal("Agent sentence drifted from the Panel's wire text")
	}
}

func execPDNSFixture(t *testing.T, path, query string, args ...any) {
	t.Helper()
	db, err := openPDNSEngineDB(path, false)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(query, args...); err != nil {
		t.Fatal(err)
	}
}

// A zone deleted under PowerDNS, then the switch to BIND: the source proof
// passes. Mutation: the strict count (receiptCount != len(manifest.Zones))
// fails this test with "authority outside the switch manifest".
func TestPDNSToBINDSourceAcceptsReceiptOfZoneDeletedUnderPowerDNS(t *testing.T) {
	path, verify := retiredReceiptSourceFixture(t)
	db, err := openPDNSEngineDB(path, true)
	if err != nil {
		t.Fatal(err)
	}
	var action string
	var domains int
	if err := db.QueryRow(`SELECT action FROM celikpanel_dns_zone_sync_v3_receipts WHERE domain = 'deleted.test'`).Scan(&action); err != nil {
		db.Close()
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM domains WHERE name = 'deleted.test'`).Scan(&domains); err != nil {
		db.Close()
		t.Fatal(err)
	}
	db.Close()
	if action != dnsZoneSyncActionDelete || domains != 0 {
		t.Fatalf("fixture is not a deleted zone: action=%q domains=%d", action, domains)
	}
	if err := verify(); err != nil {
		t.Fatalf("switch source with a deleted zone's receipt refused: %v", err)
	}
}

// Every other difference is refused as before, and the refusal carries the
// owner's sentence (the Panel shows it in place of "Refresh state").
func TestPDNSToBINDSourceRefusesAuthorityBesideARetiredReceipt(t *testing.T) {
	for _, test := range []struct {
		name     string
		mutation string // what, removed from the code, lets this case through
		query    string
		args     []any
	}{
		{
			// The zone still exists: refused by the domains count (unchanged)
			// and, behind it, by the receipt check's own domain lookup.
			name:     "the deleted zone's domain row is back",
			mutation: "domainCount != expectedDomains (the receipt check's domain lookup is the second guard)",
			query:    `INSERT INTO domains(name, type) VALUES ('deleted.test', 'NATIVE')`,
		},
		{
			name:     "a receipt outside the manifest that is not a deletion",
			mutation: "r.action != dnsZoneSyncActionDelete in countRetiredPDNSDeletionReceiptsTx",
			query:    `UPDATE celikpanel_dns_zone_sync_v3_receipts SET action = 'sync' WHERE domain = 'deleted.test'`,
		},
		{
			name:     "a deletion's receipt beside leftover records",
			mutation: "the records term of auxiliaryAuthority",
			query: `INSERT INTO records(domain_id, name, type, content, ttl, prio, disabled, auth)
				VALUES (9999, 'deleted.test', 'A', '192.0.2.7', 300, 0, 0, 1)`,
		},
		{
			name:     "a deletion's receipt beside a leftover key",
			mutation: "the cryptokeys term of auxiliaryAuthority",
			query: `INSERT INTO cryptokeys(domain_id, flags, active, published, content)
				VALUES (9999, 257, 1, 1, 'leftover-key')`,
		},
		{
			name:     "a deletion's receipt beside leftover metadata",
			mutation: "the domainmetadata term of auxiliaryAuthority",
			query:    `INSERT INTO domainmetadata(domain_id, kind, content) VALUES (9999, 'SOA-EDIT', 'INCEPTION-INCREMENT')`,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			path, verify := retiredReceiptSourceFixture(t)
			execPDNSFixture(t, path, test.query, test.args...)
			err := verify()
			if err == nil {
				t.Fatalf("refusal lost (mutation: %s)", test.mutation)
			}
			if sentence := operatorSentenceOf(err); sentence != pdnsAuthorityOutsideManifestSentence {
				t.Fatalf("refusal %v carries sentence %q, want the owner's sentence", err, sentence)
			}
		})
	}
}
