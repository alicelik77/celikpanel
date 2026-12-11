package main

import (
	"context"
	"encoding/json"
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
// over, and named "owner" (D-022, D-031). Removal keeps it, forgets its
// seals and names it (fix round 1, B6).
func TestDBManagerSealKeptOnOwnerChange(t *testing.T) {
	dir := t.TempDir()
	record := filepath.Join(dir, "record.json")
	files := dbmTestFiles(dir, "/opt/celikpanel/bin/celikdbmanager -panel")
	if states, err := applyDBManagerFiles(record, files, "N", "t1", true); err != nil || states[0].Outcome != "written" {
		t.Fatalf("install: %+v %v", states, err)
	}
	owner := services.SealManagedTextWith(services.ManagedHeaderPrefixHash, "[Service]\nExecStart=/opt/celikpanel/bin/celikdbmanager -panel\nNice=5\n")
	if err := os.WriteFile(files[0].Path, []byte(owner), 0o644); err != nil {
		t.Fatal(err)
	}
	next := dbmTestFiles(dir, "/opt/celikpanel/bin/celikdbmanager -panel -large-answers 2")
	states, err := applyDBManagerFiles(record, next, "N", "t2", false)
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
	// Removal keeps the owner's file and forgets every seal.
	removed, wrote, err := removeDBManagerFiles(record, next)
	if err != nil || !wrote || removed[0].Outcome != "kept" || removed[1].Outcome != "removed" {
		t.Fatalf("%+v %v %v", removed, wrote, err)
	}
	if _, err := os.Stat(files[0].Path); err != nil {
		t.Fatal("the owner's file was removed")
	}
	if r, _ := loadDBManagerRecord(record); r.HasAnySeal() || !r.Pending.Reload {
		t.Fatalf("after removal: %+v", r)
	}
}

// TestDBManagerReturnFromNewerReleaseNamesNoOwnerChange: release N+1 wrote
// its text with a changed ExecStart; after a return the older release N takes
// it back as CelikPanel's own and rewrites it, naming no owner change (§D.6).
func TestDBManagerReturnFromNewerReleaseNamesNoOwnerChange(t *testing.T) {
	dir := t.TempDir()
	record := filepath.Join(dir, "record.json")
	if _, err := applyDBManagerFiles(record, dbmTestFiles(dir, "/opt/celikpanel/bin/celikdbmanager -panel"), "N", "t1", true); err != nil {
		t.Fatal(err)
	}
	newer := dbmTestFiles(dir, "/opt/celikpanel/bin/celikdbmanager -panel -large-answers 2")
	if states, err := applyDBManagerFiles(record, newer, "N+1", "t2", false); err != nil || states[0].Outcome != "written" {
		t.Fatalf("update: %+v %v", states, err)
	}
	older := dbmTestFiles(dir, "/opt/celikpanel/bin/celikdbmanager -panel")
	states, err := applyDBManagerFiles(record, older, "N", "t3", false)
	if err != nil || states[0].Outcome != "written" {
		t.Fatalf("%+v %v", states, err)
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

// TestDBManagerSealsArePrunedAndKeepNewerFields: after a write each path
// keeps only the seal of the text on disk, the seal of a path this release
// does not manage (a newer release's file) is kept by the write and by
// Remove (fix round 2, minor 4), and the fields a newer release wrote (at the
// top, in a seal, the probe and the pending work) survive the write (fix
// round 1, B7).
func TestDBManagerSealsArePrunedAndKeepNewerFields(t *testing.T) {
	dir := t.TempDir()
	record := filepath.Join(dir, "record.json")
	files := dbmTestFiles(dir, "/opt/celikpanel/bin/celikdbmanager -panel")
	if _, err := applyDBManagerFiles(record, files, "N", "t1", true); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		next := dbmTestFiles(dir, "/opt/celikpanel/bin/celikdbmanager -panel -large-answers "+string(rune('2'+i)))
		if _, err := applyDBManagerFiles(record, next, "N", "t", false); err != nil {
			t.Fatal(err)
		}
	}
	raw, _ := os.ReadFile(record)
	// A newer release's record: fields this release does not know, and a seal
	// of a path it no longer manages.
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	doc["later"] = map[string]any{"x": 1}
	seals := doc["seals"].([]any)
	seals[0].(map[string]any)["signer"] = "k1"
	doc["seals"] = append(seals, map[string]any{"path": filepath.Join(dir, "gone.conf"), "sha256": "ab", "release": "N", "written_at": "t"})
	doc["probe"] = map[string]any{"rounds": 3}
	doc["pending"] = map[string]any{"restart_door": true}
	raw, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(record, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := applyDBManagerFiles(record, files, "N", "t9", false); err != nil {
		t.Fatal(err)
	}
	r, err := loadDBManagerRecord(record)
	if err != nil {
		t.Fatal(err)
	}
	perPath := map[string]int{}
	for _, s := range r.Seals {
		perPath[s.Path]++
	}
	gone := filepath.Join(dir, "gone.conf")
	if len(perPath) != 3 || perPath[files[0].Path] != 1 || perPath[files[1].Path] != 1 || !r.Sealed(gone, "ab") {
		t.Fatalf("seals: %+v", r.Seals)
	}
	if !r.Sealed(files[0].Path, sha256HexOf([]byte(files[0].sealedText()))) {
		t.Fatal("the text on disk is not sealed")
	}
	after, _ := os.ReadFile(record)
	for _, field := range []string{`"later"`, `"signer"`, `"rounds"`, `"restart_door"`} {
		if !strings.Contains(string(after), field) {
			t.Errorf("the field %s of a newer release was dropped:\n%s", field, after)
		}
	}
	// Remove forgets this release's paths only.
	if _, _, err := removeDBManagerFiles(record, files); err != nil {
		t.Fatal(err)
	}
	if r, _ := loadDBManagerRecord(record); !r.Sealed(gone, "ab") || r.HasSeals(files[0].Path) || r.HasSeals(files[1].Path) {
		t.Fatalf("after Remove: %+v", r.Seals)
	}
}

// TestDBManagerOwedWorkIsRecordedBeforeTheFiles: the seals and the reload
// and stops a write owes are in the record before any file is written, so a
// write that fails half way (or a crash) leaves them owed (fix round 1, B3).
func TestDBManagerOwedWorkIsRecordedBeforeTheFiles(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("a read-only directory does not stop root")
	}
	dir := t.TempDir()
	record := filepath.Join(dir, "record.json")
	units := filepath.Join(dir, "units")
	if err := os.MkdirAll(units, 0o755); err != nil {
		t.Fatal(err)
	}
	files := dbmTestFiles(units, "/opt/celikpanel/bin/celikdbmanager -panel")
	if err := os.Chmod(units, 0o555); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chmod(units, 0o755) }()
	// The write fails (an error, or the file refused): either way no file is
	// there, and the record already says what is owed.
	states, err := applyDBManagerFiles(record, files, "N", "t1", true)
	if err == nil && (len(states) == 0 || states[0].Outcome == "written") {
		t.Fatalf("the write did not fail: %+v", states)
	}
	if _, statErr := os.Stat(files[0].Path); statErr == nil {
		t.Fatal("a file was written into a read-only directory")
	}
	r, err := loadDBManagerRecord(record)
	if err != nil {
		t.Fatal(err)
	}
	if !r.Pending.Reload || !r.Pending.StopInstances || r.Pending.StopSockets || !r.HasSeals(files[0].Path) {
		t.Fatalf("%+v", r)
	}
}

// TestDBManagerRemoveWhereTheToolNeverWasWritesNothing: no seal and no owed
// work: nothing is written, not even the record (fix round 1).
func TestDBManagerRemoveWhereTheToolNeverWasWritesNothing(t *testing.T) {
	dir := t.TempDir()
	record := filepath.Join(dir, "record.json")
	states, wrote, err := removeDBManagerFiles(record, dbmTestFiles(dir, "x"))
	if err != nil || wrote || states[0].Outcome != "absent" {
		t.Fatalf("%+v %v %v", states, wrote, err)
	}
	if _, err := os.Stat(record); err == nil {
		t.Fatal("a record was written")
	}
}

// TestDBManagerRenderDoesNotRecreateADeletedFile: a file the owner deleted
// stays missing at a Render (offered back, never recreated by itself, §D.7).
func TestDBManagerRenderDoesNotRecreateADeletedFile(t *testing.T) {
	dir := t.TempDir()
	record := filepath.Join(dir, "record.json")
	files := dbmTestFiles(dir, "/opt/celikpanel/bin/celikdbmanager -panel")
	if _, err := applyDBManagerFiles(record, files, "N", "t1", true); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(files[1].Path); err != nil {
		t.Fatal(err)
	}
	states, err := applyDBManagerFiles(record, files, "N", "t2", false)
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
	if _, err := applyDBManagerFiles(record, files, "N", "t1", true); !errors.Is(err, errDBManagerRecordUnreadable) {
		t.Fatalf("%v", err)
	}
	if _, _, err := removeDBManagerFiles(record, files); !errors.Is(err, errDBManagerRecordUnreadable) {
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

// dbmProbeStandIn stands for systemd-run: it reads the fixed script's two
// connections and makes them as the transient unit would, presenting what
// it was handed on standard input; enforced decides whether the rule run
// reaches the server's own address. extra runs after each run's connections
// with the run's secret (a foreign connection, a replayed secret).
type dbmProbeStandIn struct {
	t                 *testing.T
	enforced          bool
	controlReachesOwn bool
	fail              error
	extra             func(rule bool, secret string, loop, own string)
	secrets           []string
}

func (s *dbmProbeStandIn) run(_ context.Context, unit string, props []string, argv []string, stdin string) error {
	if !strings.HasPrefix(unit, "celikpanel-dbm-probe-") || len(argv) != 3 || argv[0] != "/usr/bin/bash" {
		s.t.Fatalf("unit %s argv %q", unit, argv)
	}
	if strings.Contains(strings.Join(props, " ")+strings.Join(argv, " "), strings.TrimSpace(stdin)) {
		s.t.Fatal("the secret is in the unit's properties or command line")
	}
	if strings.Contains(argv[2], "$") {
		s.t.Fatal("systemd would expand a $ in the command line")
	}
	secret := strings.TrimSpace(stdin)
	s.secrets = append(s.secrets, secret)
	rule := strings.Contains(strings.Join(props, " "), "IPAddressDeny=any")
	var addrs []string
	for _, field := range strings.Split(argv[2], "/dev/tcp/")[1:] {
		hostPort, _, _ := strings.Cut(field, ";")
		host, port, _ := strings.Cut(hostPort, "/")
		addrs = append(addrs, net.JoinHostPort(host, port))
		if host != "127.0.0.1" && ((rule && s.enforced) || (!rule && !s.controlReachesOwn)) {
			continue
		}
		if c, err := net.Dial("tcp", net.JoinHostPort(host, port)); err == nil {
			_, _ = c.Write([]byte(stdin))
			_ = c.Close()
		}
	}
	if s.extra != nil && len(addrs) == 2 {
		s.extra(rule, secret, addrs[0], addrs[1])
	}
	return s.fail
}

func dbmSend(addr, text string) {
	if c, err := net.Dial("tcp", addr); err == nil {
		_, _ = c.Write([]byte(text))
		_ = c.Close()
	}
}

// TestDBManagerProbeReadsTheListeners runs the probe with a stand-in for
// systemd-run that connects as the transient unit would, enforcing or not
// the rule; nothing is started on the host. Only a connection that presents
// the run's own secret counts; any other connection and a failed run make
// the verdict unknown, never "not enforced" (fix round 1, A1).
func TestDBManagerProbeReadsTheListeners(t *testing.T) {
	saved := []any{dbManagerTransient, dbManagerOwnAddresses, dbManagerProbeTools, dbManagerProbeAddress}
	defer func() {
		dbManagerTransient = saved[0].(func(context.Context, string, []string, []string, string) error)
		dbManagerOwnAddresses = saved[1].(func() ([]net.IP, error))
		dbManagerProbeTools = saved[2].(func() (string, string, error))
		dbManagerProbeAddress = saved[3].(func([]net.IP) net.IP)
	}()
	dbManagerProbeTools = func() (string, string, error) { return "/usr/bin/bash", "/usr/bin/timeout", nil }
	// 127.0.0.2 stands for the server's own non-loopback address: on Linux
	// the whole 127/8 answers locally, and it is not "localhost" to the
	// stand-in's rule.
	dbManagerOwnAddresses = func() ([]net.IP, error) {
		return []net.IP{net.ParseIP("127.0.0.1"), net.ParseIP("127.0.0.2")}, nil
	}
	dbManagerProbeAddress = func([]net.IP) net.IP { return net.ParseIP("127.0.0.2") }
	if probeAddress([]net.IP{net.ParseIP("127.0.0.1"), net.ParseIP("fe80::1"), net.ParseIP("2001:db8::5"), net.ParseIP("192.0.2.7")}).String() != "192.0.2.7" {
		t.Fatal("an IPv4 global address is preferred")
	}
	probe := func(s *dbmProbeStandIn) (string, string) {
		s.t = t
		dbManagerTransient = s.run
		return runDBManagerProbe(context.Background())
	}
	if v, ev := probe(&dbmProbeStandIn{enforced: true, controlReachesOwn: true}); v != sitesandbox.DBMProbeEnforced {
		t.Fatalf("enforced: %s (%s)", v, ev)
	}
	s := &dbmProbeStandIn{enforced: false, controlReachesOwn: true}
	if v, ev := probe(s); v != sitesandbox.DBMProbeNotEnforced {
		t.Fatalf("not enforced: %s (%s)", v, ev)
	}
	if len(s.secrets) != 2 || s.secrets[0] == s.secrets[1] || len(s.secrets[0]) != 48 {
		t.Fatalf("each run has a secret of its own: %q", s.secrets)
	}
	if v, ev := probe(&dbmProbeStandIn{enforced: true, controlReachesOwn: false}); v != sitesandbox.DBMProbeUnknown || !strings.Contains(ev, "control run reached loopback=true own=false") {
		t.Fatalf("control failing: %s (%s)", v, ev)
	}
	// Another account on the server connects to the own-address listener
	// during the rule run (as a "not enforced" run would look without the
	// secret): unknown.
	foreign := &dbmProbeStandIn{enforced: true, controlReachesOwn: true, extra: func(rule bool, _ string, _, own string) {
		if rule {
			dbmSend(own, "\n")
		}
	}}
	if v, ev := probe(foreign); v != sitesandbox.DBMProbeUnknown || !strings.Contains(ev, "without the run's secret") {
		t.Fatalf("a foreign connection: %s (%s)", v, ev)
	}
	// The control run's secret replayed during the rule run: unknown.
	var first string
	replay := &dbmProbeStandIn{enforced: true, controlReachesOwn: true, extra: func(rule bool, secret string, _, own string) {
		if !rule {
			first = secret
			return
		}
		dbmSend(own, first+"\n")
	}}
	if v, ev := probe(replay); v != sitesandbox.DBMProbeUnknown {
		t.Fatalf("a replayed secret: %s (%s)", v, ev)
	}
	// A run that failed: unknown, even where the listeners read "not enforced".
	failed := &dbmProbeStandIn{enforced: false, controlReachesOwn: true, fail: errors.New("systemd-run: exit status 1")}
	if v, ev := probe(failed); v != sitesandbox.DBMProbeUnknown || !strings.Contains(ev, "a run failed") {
		t.Fatalf("a failed run: %s (%s)", v, ev)
	}
}
