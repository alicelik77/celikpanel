package main

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/mutationpayload"
	"github.com/alicelik/celikpanel/internal/transport"
)

// Lab of 17 Dec 2026 (pdns 4.9.20 on Debian 13, 5.0.2 on Ubuntu 26.04,
// .claude/handover/pd26-evidence/25): after `pdnsutil zone rectify` a signed
// zone with the default _autodiscover._tcp SRV record holds one more row,
// "_tcp.<zone>", whose type, content, ttl and prio are NULL (auth 1,
// ordername NULL). Reading it failed with "converting NULL to string is
// unsupported", so the signing answer was 409 and every later change and the
// deletion failed.

const signedTestZone = "pd26walk.test"

// signedTestRecords are the rows of evidence file 25 (the zone's own
// records; the NULL row is PowerDNS's and is added by the fake rectify).
func signedTestRecords(extra ...transport.ZoneRecord) []transport.ZoneRecord {
	zone := signedTestZone
	records := []transport.ZoneRecord{
		{Name: "_autodiscover._tcp." + zone, Type: "SRV", Content: "0 443 autodiscover." + zone, TTL: 3600, Prio: 0},
		{Name: "_dmarc." + zone, Type: "TXT", Content: `"v=DMARC1; p=none; rua=mailto:dmarc@` + zone + `"`, TTL: 3600},
		{Name: "autoconfig." + zone, Type: "CNAME", Content: "mail." + zone, TTL: 3600},
		{Name: "autodiscover." + zone, Type: "CNAME", Content: "mail." + zone, TTL: 3600},
		{Name: "mail." + zone, Type: "A", Content: "192.0.6.30", TTL: 3600},
		{Name: zone, Type: "A", Content: "192.0.6.30", TTL: 3600},
		{Name: zone, Type: "MX", Content: "mail." + zone, TTL: 3600, Prio: 10},
		{Name: zone, Type: "NS", Content: "ns1.pd26.test", TTL: 3600},
		{Name: zone, Type: "NS", Content: "ns2.pd26.test", TTL: 3600},
		{Name: zone, Type: "SOA", Content: "ns1.pd26.test hostmaster." + zone + " 2026121704 10800 3600 604800 3600", TTL: 3600},
		{Name: zone, Type: "TXT", Content: `"v=spf1 a mx ~all"`, TTL: 3600},
		{Name: "walk." + zone, Type: "A", Content: "192.0.2.20", TTL: 300},
		{Name: "www." + zone, Type: "CNAME", Content: zone, TTL: 3600},
	}
	return append(records, extra...)
}

// fakePDNSRectify does to the database what `pdnsutil zone rectify` did on
// the lab machines: ordering names on the zone's records and PowerDNS's own
// row for the empty non-terminal _tcp.<zone>.
func fakePDNSRectify(t *testing.T, path, zone string) {
	t.Helper()
	db, err := openPDNSEngineDB(path, false)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var domainID int64
	if err := db.QueryRow(`SELECT id FROM domains WHERE name = ?`, zone).Scan(&domainID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`DELETE FROM records WHERE domain_id = ? AND type IS NULL`, domainID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`
		UPDATE records SET auth = 1,
		 ordername = CASE WHEN name = ? THEN '' ELSE lower(name) END
		WHERE domain_id = ?
	`, zone, domainID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`
		INSERT INTO records (domain_id, name, type, content, ttl, prio, disabled, ordername, auth)
		VALUES (?, ?, NULL, NULL, NULL, NULL, 0, NULL, 1)
	`, domainID, "_tcp."+zone); err != nil {
		t.Fatal(err)
	}
}

func countTypelessRows(t *testing.T, path string) int {
	t.Helper()
	db, err := openPDNSEngineDB(path, true)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM records WHERE type IS NULL`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	return count
}

func signedTestCommitment(t *testing.T, generation int64, deleted bool, records []transport.ZoneRecord) mutationpayload.DNSZoneSyncV3Commitment {
	t.Helper()
	commitment, err := mutationpayload.CanonicalDNSZoneSyncV3(
		transport.DNSEnginePowerDNS, 1, generation, signedTestZone, deleted, "NATIVE", records,
	)
	if err != nil {
		t.Fatal(err)
	}
	return commitment
}

func signedTestBinding(letter string) transport.ServiceMutationBinding {
	return transport.ServiceMutationBinding{
		MutationRequestID: strings.Repeat(letter, 32),
		MutationOwnerID:   strings.Repeat("b", 32),
	}
}

// installFakeRectify replaces pdnsutil: "zone rectify <zone>" rewrites the
// database as the real command did; every other command fails.
func installFakeRectify(t *testing.T, path string) *[]string {
	t.Helper()
	calls := []string{}
	previous := dnsSyncCommand
	dnsSyncCommand = func(_ context.Context, name string, args ...string) ([]byte, error) {
		calls = append(calls, name+" "+strings.Join(args, " "))
		if name == "pdnsutil" && len(args) == 3 && args[0] == "zone" && args[1] == "rectify" {
			fakePDNSRectify(t, path, args[2])
			return []byte("Adding empty non-terminals for non-DNSSEC zone"), nil
		}
		return []byte("unexpected command"), errors.New("unexpected command")
	}
	t.Cleanup(func() { dnsSyncCommand = previous })
	return &calls
}

// Sign -> publication read-back -> the ownership read before a write -> a
// record change -> the read of the zone -> the deletion, on one database
// built by the Agent's own schema function.
func TestSignedPDNSZoneStaysChangeableAndDeletable(t *testing.T) {
	previousClusterConf := dnsClusterConf
	dnsClusterConf = filepath.Join(t.TempDir(), "celikpanel-cluster.conf")
	t.Cleanup(func() { dnsClusterConf = previousClusterConf })
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "pdns.sqlite3")
	db, err := initializePDNSEngineDB(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	calls := installFakeRectify(t, path)

	first := signedTestCommitment(t, 1, false, signedTestRecords())
	firstBinding := signedTestBinding("a")
	if err := applyPDNSV3ZoneDatabase(ctx, path, first, firstBinding); err != nil {
		t.Fatalf("publish the unsigned zone: %v", err)
	}
	// An unsigned zone is never rectified by the publication.
	reverifyFirst := func() error {
		exact, err := verifyPDNSV3ZoneDatabase(ctx, path, first, firstBinding)
		if err == nil && !exact {
			err = errors.New("not exact")
		}
		return err
	}
	if err := rectifySignedPDNSV3Zone(ctx, path, signedTestZone, false, reverifyFirst); err != nil {
		t.Fatal(err)
	}
	if len(*calls) != 0 {
		t.Fatalf("unsigned zone ran %v", *calls)
	}

	// Signing: pdnsutil stores a key, then rectifies (dnssec_rpc.go).
	db, err = openPDNSEngineDB(path, false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`
		INSERT INTO cryptokeys (domain_id, flags, active, published, content)
		SELECT id, 257, 1, 1, 'key material' FROM domains WHERE name = ?
	`, signedTestZone); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	fakePDNSRectify(t, path, signedTestZone)
	if got := countTypelessRows(t, path); got != 1 {
		t.Fatalf("rectified signed zone has %d PowerDNS rows, want 1", got)
	}

	// The publication's read-back and the reads that run before the next
	// write (ownership, recovery snapshot) accept the rectified zone.
	if err := reverifyFirst(); err != nil {
		t.Fatalf("read-back of the signed zone: %v", err)
	}
	db, err = openPDNSEngineDB(path, true)
	if err != nil {
		t.Fatal(err)
	}
	tx, err := db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	if err := requirePDNSV3ZoneOwnershipTx(ctx, tx, signedTestZone); err != nil {
		t.Fatalf("ownership read of the signed zone: %v", err)
	}
	_ = tx.Rollback()
	_ = db.Close()
	state := dnsEngineStateReceipt{Engine: transport.DNSEnginePowerDNS, EngineEpoch: 1}
	snapshot, exact, err := readPDNSV3ZoneSnapshot(ctx, path, state, signedTestZone, first.Qualifier, firstBinding)
	if err != nil || !exact || !reflect.DeepEqual(snapshot.Records, first.Records) {
		t.Fatalf("recovery snapshot of the signed zone: exact=%t err=%v", exact, err)
	}

	// A record change: the write replaces every row (PowerDNS's included),
	// rectify puts PowerDNS's row back, the read-back is still exact.
	second := signedTestCommitment(t, 2, false, signedTestRecords(
		transport.ZoneRecord{Name: "after." + signedTestZone, Type: "A", Content: "192.0.2.30", TTL: 300},
	))
	secondBinding := signedTestBinding("c")
	if err := applyPDNSV3ZoneDatabase(ctx, path, second, secondBinding); err != nil {
		t.Fatalf("change a record of the signed zone: %v", err)
	}
	if got := countTypelessRows(t, path); got != 0 {
		t.Fatalf("the write kept %d PowerDNS rows", got)
	}
	reverifySecond := func() error {
		exact, err := verifyPDNSV3ZoneDatabase(ctx, path, second, secondBinding)
		if err == nil && !exact {
			err = errors.New("not exact")
		}
		return err
	}
	if err := rectifySignedPDNSV3Zone(ctx, path, signedTestZone, false, reverifySecond); err != nil {
		t.Fatalf("rectify after the change: %v", err)
	}
	if want := []string{"pdnsutil zone rectify " + signedTestZone}; !reflect.DeepEqual(*calls, want) {
		t.Fatalf("commands = %v, want %v", *calls, want)
	}
	if got := countTypelessRows(t, path); got != 1 {
		t.Fatalf("rectify after the change left %d PowerDNS rows", got)
	}
	snapshot, exact, err = readPDNSV3ZoneSnapshot(ctx, path, state, signedTestZone, second.Qualifier, secondBinding)
	if err != nil || !exact || !reflect.DeepEqual(snapshot.Records, second.Records) {
		t.Fatalf("read of the changed signed zone: exact=%t err=%v", exact, err)
	}

	// The deletion removes the zone, its keys and PowerDNS's rows.
	deletion := signedTestCommitment(t, 3, true, nil)
	deletionBinding := signedTestBinding("d")
	if err := applyPDNSV3ZoneDatabase(ctx, path, deletion, deletionBinding); err != nil {
		t.Fatalf("delete the signed zone: %v", err)
	}
	if err := rectifySignedPDNSV3Zone(ctx, path, signedTestZone, true, nil); err != nil {
		t.Fatal(err)
	}
	if len(*calls) != 1 {
		t.Fatalf("deletion ran %v", *calls)
	}
	exact, err = verifyPDNSV3ZoneDatabase(ctx, path, deletion, deletionBinding)
	if err != nil || !exact {
		t.Fatalf("deletion tombstone: exact=%t err=%v", exact, err)
	}
	db, err = openPDNSEngineDB(path, true)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, table := range []string{"domains", "records", "cryptokeys"} {
		var count int
		if err := db.QueryRow(`SELECT COUNT(*) FROM ` + table).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 0 {
			t.Fatalf("deletion left %d %s rows", count, table)
		}
	}
}

func TestRectifySignedPDNSV3ZoneFailureKinds(t *testing.T) {
	previousClusterConf := dnsClusterConf
	dnsClusterConf = filepath.Join(t.TempDir(), "celikpanel-cluster.conf")
	t.Cleanup(func() { dnsClusterConf = previousClusterConf })
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "pdns.sqlite3")
	db, err := initializePDNSEngineDB(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	commitment := signedTestCommitment(t, 1, false, signedTestRecords())
	if err := applyPDNSV3ZoneDatabase(ctx, path, commitment, signedTestBinding("a")); err != nil {
		t.Fatal(err)
	}
	db, err = openPDNSEngineDB(path, false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`
		INSERT INTO cryptokeys (domain_id, flags, active, published, content)
		SELECT id, 257, 1, 1, 'key material' FROM domains WHERE name = ?
	`, signedTestZone); err != nil {
		t.Fatal(err)
	}
	_ = db.Close()
	previous := dnsSyncCommand
	t.Cleanup(func() { dnsSyncCommand = previous })

	// A failed rectify is retried by recovery: the records are committed.
	dnsSyncCommand = func(context.Context, string, ...string) ([]byte, error) {
		return []byte("Error: database is locked"), errors.New("exit status 1")
	}
	err = rectifySignedPDNSV3Zone(ctx, path, signedTestZone, false, func() error { return nil })
	var pending *dnsZoneV3RecoveryPendingError
	if !errors.As(err, &pending) || !strings.Contains(err.Error(), "rectify signed zone") {
		t.Fatalf("failed rectify = %v, want a pending recovery", err)
	}

	// A read-back that differs after rectify is not retried as if nothing
	// happened.
	dnsSyncCommand = func(context.Context, string, ...string) ([]byte, error) { return nil, nil }
	err = rectifySignedPDNSV3Zone(ctx, path, signedTestZone, false, func() error {
		return errors.New("records differ")
	})
	var ambiguous *dnsZoneV3RecoveryAmbiguousError
	if !errors.As(err, &ambiguous) || !errors.Is(err, errPDNSV3RectifiedZoneDiffers) {
		t.Fatalf("differing read-back = %v, want an ambiguous publication", err)
	}

	// The legacy syntax is used only after a syntax refusal (pdnsutil 4.x).
	var commands []string
	dnsSyncCommand = func(_ context.Context, name string, args ...string) ([]byte, error) {
		commands = append(commands, strings.Join(args, " "))
		if args[0] == "zone" {
			return []byte("Unknown command 'zone'"), errors.New("exit status 1")
		}
		return nil, nil
	}
	if err := rectifySignedPDNSV3Zone(ctx, path, signedTestZone, false, func() error { return nil }); err != nil {
		t.Fatal(err)
	}
	if want := []string{"zone rectify " + signedTestZone, "rectify-zone " + signedTestZone}; !reflect.DeepEqual(commands, want) {
		t.Fatalf("commands = %v, want %v", commands, want)
	}
}

// Every other reader of PowerDNS's records table skips PowerDNS's own rows.
func TestPDNSRecordReadersSkipPowerDNSEmptyNonTerminalRows(t *testing.T) {
	previousClusterConf := dnsClusterConf
	dnsClusterConf = filepath.Join(t.TempDir(), "celikpanel-cluster.conf")
	t.Cleanup(func() { dnsClusterConf = previousClusterConf })
	ctx := context.Background()

	t.Run("primary source projection before a switch", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "pdns.sqlite3")
		db, err := initializePDNSEngineDB(ctx, path)
		if err != nil {
			t.Fatal(err)
		}
		_ = db.Close()
		commitment := signedTestCommitment(t, 1, false, signedTestRecords())
		if err := applyPDNSV3ZoneDatabase(ctx, path, commitment, signedTestBinding("a")); err != nil {
			t.Fatal(err)
		}
		db, err = openPDNSEngineDB(path, false)
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		if _, err := db.Exec(`
			INSERT INTO records (domain_id, name, type, content, ttl, prio, disabled, ordername, auth)
			SELECT id, '_tcp.' || name, NULL, NULL, NULL, NULL, 0, '_tcp', 1 FROM domains
		`); err != nil {
			t.Fatal(err)
		}
		tx, err := db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback()
		if err := verifyPDNSSourceZoneTx(ctx, tx, commitment, "", false); err != nil {
			t.Fatalf("PowerDNS's own row made the source noncanonical: %v", err)
		}
	})

	t.Run("legacy publication receipt", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "pdns.sqlite3")
		db, err := initializePDNSEngineDB(ctx, path)
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		commitment, err := mutationpayload.CanonicalDNSZoneSync(4, signedTestZone, false, "NATIVE", signedTestRecords())
		if err != nil {
			t.Fatal(err)
		}
		result, err := db.Exec(`INSERT INTO domains (name, type) VALUES (?, 'NATIVE')`, signedTestZone)
		if err != nil {
			t.Fatal(err)
		}
		domainID, _ := result.LastInsertId()
		for _, record := range commitment.Records {
			if _, err := db.Exec(`
				INSERT INTO records (domain_id, name, type, content, ttl, prio, disabled, auth)
				VALUES (?, ?, ?, ?, ?, ?, 0, 1)
			`, domainID, record.Name, record.Type, record.Content, record.TTL, record.Prio); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := db.Exec(`
			INSERT INTO records (domain_id, name, type, content, ttl, prio, disabled, ordername, auth)
			VALUES (?, ?, NULL, NULL, NULL, NULL, 0, NULL, 1)
		`, domainID, "_tcp."+signedTestZone); err != nil {
			t.Fatal(err)
		}
		verified, err := verifiedDNSZoneCommitment(ctx, db, dnsZoneSyncReceipt{
			Domain: signedTestZone, RequestID: strings.Repeat("a", 32),
			Qualifier: commitment.Qualifier, DesiredGeneration: 4,
			Action: dnsZoneSyncActionSync, ZoneType: "NATIVE", Schema: dnsZoneSyncReceiptSchema,
		})
		if err != nil || verified.Qualifier != commitment.Qualifier {
			t.Fatalf("legacy receipt read with PowerDNS's row: %v", err)
		}
	})

	t.Run("catalog records", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "pdns.sqlite3")
		db, err := initializePDNSEngineDB(ctx, path)
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		catalog := "catalog.invalid"
		result, err := db.Exec(`INSERT INTO domains (name, type) VALUES (?, 'MASTER')`, catalog)
		if err != nil {
			t.Fatal(err)
		}
		domainID, _ := result.LastInsertId()
		if _, err := db.Exec(`
			INSERT INTO records (domain_id, name, type, content, ttl, prio, disabled, ordername, auth) VALUES
			 (?, ?, 'SOA', 'invalid invalid 7 60 30 3600 30', 0, 0, 0, NULL, 1),
			 (?, ?, 'NS', 'invalid', 0, 0, 0, NULL, 1),
			 (?, ?, NULL, NULL, NULL, NULL, 0, NULL, 1)
		`, domainID, catalog, domainID, catalog, domainID, "zones."+catalog); err != nil {
			t.Fatal(err)
		}
		tx, err := db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback()
		records, serial, err := readPDNSBINDCatalogRecordsTx(ctx, tx, domainID, catalog)
		if err != nil || serial != 7 || len(records) != 2 {
			t.Fatalf("catalog read with PowerDNS's row: records=%d serial=%d err=%v", len(records), serial, err)
		}
	})
}

// The publication and its recovery rectify a signed zone after the commit and
// before the cache purge and NOTIFY. Both run only on a host with PowerDNS and
// systemd, so their order is checked in the source.
func TestPDNSV3PublicationRectifiesSignedZoneBeforePropagation(t *testing.T) {
	raw, err := os.ReadFile("dns_engine_host.go")
	if err != nil {
		t.Fatal(err)
	}
	source := string(raw)
	for _, site := range []struct{ function, before string }{
		{"func syncPDNSV3Zone(", "markDNSZoneSyncV3Applied("},
		{"func recoverPDNSV3Zone(", "verifyOnlyPDNSActive("},
	} {
		start := strings.Index(source, site.function)
		if start < 0 {
			t.Fatalf("%s is missing", site.function)
		}
		body := source[start+len(site.function):]
		if end := strings.Index(body, "\nfunc "); end > 0 {
			body = body[:end]
		}
		committed := strings.Index(body, site.before)
		rectify := strings.Index(body, "rectifySignedPDNSV3Zone(")
		propagation := strings.Index(body, "prepareManagedPDNSV3Propagation(")
		if committed < 0 || rectify < committed || propagation < rectify {
			t.Fatalf("%s: %s at %d, rectify at %d, propagation at %d", site.function, site.before, committed, rectify, propagation)
		}
	}
}
