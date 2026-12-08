package main

import (
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/sitesandbox"
)

func dbmTestFiles(dir, execStart string) []dbManagerFile {
	return []dbManagerFile{
		{Path: filepath.Join(dir, sitesandbox.DBManagerServiceTemplate), Body: "[Service]\nExecStart=" + execStart + "\n"},
		{Path: filepath.Join(dir, sitesandbox.DBManagerSlice), Body: "[Slice]\nMemoryMax=307M\n"},
	}
}

// TestDBManagerSealKeptOnOwnerChange: an owner's edit that carries a
// consistent render header (the family's own rule would take it for
// CelikPanel's unchanged text) matches no seal, so it is kept, not written
// over, and named "owner" (D-022, D-031).
func TestDBManagerSealKeptOnOwnerChange(t *testing.T) {
	dir := t.TempDir()
	record := filepath.Join(dir, "record.json")
	files := dbmTestFiles(dir, "/opt/celikpanel/bin/celikdbmanager -panel")
	if states, changed, err := applyDBManagerFiles(record, files, "N", "t1", true); err != nil || !changed || states[0].Outcome != "written" {
		t.Fatalf("install: %+v %v %v", states, changed, err)
	}
	owner := services.SealManagedTextWith(services.ManagedHeaderPrefixHash, "[Service]\nExecStart=/opt/celikpanel/bin/celikdbmanager -panel\nNice=5\n")
	if err := os.WriteFile(files[0].Path, []byte(owner), 0o644); err != nil {
		t.Fatal(err)
	}
	next := dbmTestFiles(dir, "/opt/celikpanel/bin/celikdbmanager -panel -large-answers 2")
	states, _, err := applyDBManagerFiles(record, next, "N", "t2", false)
	if err != nil {
		t.Fatal(err)
	}
	if states[0].State != "owner" || states[0].Outcome != "kept" {
		t.Fatalf("%+v", states[0])
	}
	if raw, _ := os.ReadFile(files[0].Path); string(raw) != owner {
		t.Fatal("the owner's file was written over")
	}
	if _, err := os.Stat(files[0].Path + ".celikpanel-pending"); err == nil {
		t.Fatal("no pending file is left beside the owner's file")
	}
	if states[1].Outcome != "unchanged" {
		t.Fatalf("the slice: %+v", states[1])
	}
	// The owner's file is never re-sealed as accepted.
	r, _ := loadDBManagerRecord(record)
	if r.Sealed(files[0].Path, sha256HexOf([]byte(owner))) {
		t.Fatal("the owner's text was sealed")
	}
	// Removal keeps the owner's file.
	removed, err := removeDBManagerFiles(record, next)
	if err != nil || removed[0].Outcome != "kept" || removed[1].Outcome != "removed" {
		t.Fatalf("%+v %v", removed, err)
	}
	if _, err := os.Stat(files[0].Path); err != nil {
		t.Fatal("the owner's file was removed")
	}
}

// TestDBManagerReturnFromNewerReleaseNamesNoOwnerChange: release N+1 wrote
// its text with a changed ExecStart; after a return the older release N takes
// it back as CelikPanel's own and rewrites it, naming no owner change (§D.6).
func TestDBManagerReturnFromNewerReleaseNamesNoOwnerChange(t *testing.T) {
	dir := t.TempDir()
	record := filepath.Join(dir, "record.json")
	if _, _, err := applyDBManagerFiles(record, dbmTestFiles(dir, "/opt/celikpanel/bin/celikdbmanager -panel"), "N", "t1", true); err != nil {
		t.Fatal(err)
	}
	newer := dbmTestFiles(dir, "/opt/celikpanel/bin/celikdbmanager -panel -large-answers 2")
	if states, _, err := applyDBManagerFiles(record, newer, "N+1", "t2", false); err != nil || states[0].Outcome != "written" {
		t.Fatalf("update: %+v %v", states, err)
	}
	older := dbmTestFiles(dir, "/opt/celikpanel/bin/celikdbmanager -panel")
	states, changed, err := applyDBManagerFiles(record, older, "N", "t3", false)
	if err != nil || !changed {
		t.Fatalf("%v %v", changed, err)
	}
	for _, s := range states {
		if s.State == "owner" || s.Outcome == "kept" {
			t.Fatalf("a return named an owner change: %+v", s)
		}
	}
	if raw, _ := os.ReadFile(older[0].Path); string(raw) != older[0].sealedText() {
		t.Fatal("the older release's text is not back")
	}
}

// TestDBManagerRenderDoesNotRecreateADeletedFile: a file the owner deleted
// stays missing at a Render (offered back, never recreated by itself, §D.7).
func TestDBManagerRenderDoesNotRecreateADeletedFile(t *testing.T) {
	dir := t.TempDir()
	record := filepath.Join(dir, "record.json")
	files := dbmTestFiles(dir, "/opt/celikpanel/bin/celikdbmanager -panel")
	if _, _, err := applyDBManagerFiles(record, files, "N", "t1", true); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(files[1].Path); err != nil {
		t.Fatal(err)
	}
	states, _, err := applyDBManagerFiles(record, files, "N", "t2", false)
	if err != nil || states[1].Outcome != "missing" {
		t.Fatalf("%+v %v", states, err)
	}
	if _, err := os.Stat(files[1].Path); err == nil {
		t.Fatal("recreated")
	}
}

// TestDBManagerUnreadableRecordIsNeverWrittenOver: a record that is not the
// record's JSON stops the write; the record and the files stay as they are.
func TestDBManagerUnreadableRecordIsNeverWrittenOver(t *testing.T) {
	dir := t.TempDir()
	record := filepath.Join(dir, "record.json")
	if err := os.WriteFile(record, []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	files := dbmTestFiles(dir, "/opt/celikpanel/bin/celikdbmanager -panel")
	if _, _, err := applyDBManagerFiles(record, files, "N", "t1", true); !errors.Is(err, errDBManagerRecordUnreadable) {
		t.Fatalf("%v", err)
	}
	if raw, _ := os.ReadFile(record); string(raw) != "{not json" {
		t.Fatal("the record was written over")
	}
	if _, err := os.Stat(files[0].Path); err == nil {
		t.Fatal("a file was written on an unreadable record")
	}
	if err := os.WriteFile(record, []byte(`{"seals":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadDBManagerRecord(record); !errors.Is(err, errDBManagerRecordUnreadable) {
		t.Fatal("a record without a format is not ours")
	}
}

// TestDBManagerProbeReadsTheListeners runs the probe with a stand-in for
// systemd-run that connects as the transient unit would, enforcing or not
// the rule; nothing is started on the host.
func TestDBManagerProbeReadsTheListeners(t *testing.T) {
	saved := []any{dbManagerTransient, dbManagerOwnAddresses, dbManagerProbeTools}
	defer func() {
		dbManagerTransient = saved[0].(func(context.Context, string, []string, []string) error)
		dbManagerOwnAddresses = saved[1].(func() ([]net.IP, error))
		dbManagerProbeTools = saved[2].(func() (string, string, error))
	}()
	dbManagerProbeTools = func() (string, string, error) { return "/usr/bin/bash", "/usr/bin/timeout", nil }
	// 127.0.0.2 stands for the server's own non-loopback address: on Linux
	// the whole 127/8 answers locally, and it is not "localhost" to the
	// stand-in's rule below.
	dbManagerOwnAddresses = func() ([]net.IP, error) {
		return []net.IP{net.ParseIP("127.0.0.1"), net.ParseIP("127.0.0.2")}, nil
	}
	run := func(enforced, controlReachesOwn bool) (string, string) {
		dbManagerTransient = func(_ context.Context, unit string, props []string, argv []string) error {
			if !strings.HasPrefix(unit, "celikpanel-dbm-probe-") || len(argv) != 3 || argv[0] != "/usr/bin/bash" {
				t.Fatalf("unit %s argv %q", unit, argv)
			}
			rule := strings.Contains(strings.Join(props, " "), "IPAddressDeny=any")
			for _, field := range strings.Split(argv[2], "/dev/tcp/")[1:] {
				hostPort := strings.SplitN(field, "'", 2)[0]
				host, port, _ := strings.Cut(hostPort, "/")
				if host != "127.0.0.1" && ((rule && enforced) || (!rule && !controlReachesOwn)) {
					continue
				}
				if c, err := net.Dial("tcp", net.JoinHostPort(host, port)); err == nil {
					_ = c.Close()
				}
			}
			return nil
		}
		return runDBManagerProbe(context.Background())
	}
	savedAddress := dbManagerProbeAddress
	defer func() { dbManagerProbeAddress = savedAddress }()
	dbManagerProbeAddress = func([]net.IP) net.IP { return net.ParseIP("127.0.0.2") }
	if probeAddress([]net.IP{net.ParseIP("127.0.0.1"), net.ParseIP("fe80::1"), net.ParseIP("2001:db8::5"), net.ParseIP("192.0.2.7")}).String() != "192.0.2.7" {
		t.Fatal("an IPv4 global address is preferred")
	}
	if v, ev := run(true, true); v != sitesandbox.DBMProbeEnforced {
		t.Fatalf("enforced: %s (%s)", v, ev)
	}
	if v, ev := run(false, true); v != sitesandbox.DBMProbeNotEnforced {
		t.Fatalf("not enforced: %s (%s)", v, ev)
	}
	if v, ev := run(true, false); v != sitesandbox.DBMProbeUnknown || !strings.Contains(ev, "control run reached loopback=true own=false") {
		t.Fatalf("control failing: %s (%s)", v, ev)
	}
}
