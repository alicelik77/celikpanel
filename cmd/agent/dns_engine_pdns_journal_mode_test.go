package main

import (
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/pdnsmanagedconf"
)

// Lab of 17 Dec 2026: the PowerDNS -> BIND switch was refused on Debian 13
// and Ubuntu 26.04 because pdns.sqlite3-wal and pdns.sqlite3-shm sat beside
// the database while PowerDNS served: the gsqlite3 backend sets WAL on every
// connection unless gsqlite3-pragma-journal-mode says otherwise.

// renderedJournalMode is the journal mode PowerDNS applies under the managed
// drop-in: the directive's value, or the vendor default WAL without one.
func renderedJournalMode(t *testing.T) string {
	t.Helper()
	config, err := pdnsmanagedconf.Standalone("/var/lib/powerdns/pdns.sqlite3", []string{"192.0.2.53"})
	if err != nil {
		t.Fatal(err)
	}
	mode := "WAL"
	for _, line := range strings.Split(string(config), "\n") {
		if value, ok := strings.CutPrefix(line, "gsqlite3-pragma-journal-mode="); ok {
			mode = value
		}
	}
	return mode
}

// openLikePowerDNS opens the database the way a serving PowerDNS holds it:
// one open connection with the journal mode set and a committed write.
func openLikePowerDNS(t *testing.T, path, mode string) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(path)+"?_busy_timeout=5000")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })
	if _, err := db.Exec(`PRAGMA journal_mode=` + mode); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS t (v TEXT)`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO t (v) VALUES ('served')`); err != nil {
		t.Fatal(err)
	}
	return db
}

func journalModeOf(t *testing.T, db *sql.DB) string {
	t.Helper()
	var mode string
	if err := db.QueryRow(`PRAGMA journal_mode`).Scan(&mode); err != nil {
		t.Fatal(err)
	}
	return strings.ToLower(mode)
}

func TestManagedPowerDNSJournalModeLeavesNoSideFilesWhileServing(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pdns.sqlite3")
	mode := renderedJournalMode(t)
	db := openLikePowerDNS(t, path, mode)
	if got := journalModeOf(t, db); got != "delete" {
		t.Fatalf("journal mode under the managed drop-in = %q, want delete", got)
	}
	if err := requireNoPDNSDatabaseSidecars(path); err != nil {
		t.Fatalf("serving PowerDNS under the managed drop-in: %v", err)
	}
}

// A side file left by a crashed or still running writer still stops the
// switch, now with the sentence the panel shows.
func TestPowerDNSDatabaseSideFileStopsTheSwitchWithGuidance(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pdns.sqlite3")
	db := openLikePowerDNS(t, path, "WAL")
	if got := journalModeOf(t, db); got != "wal" {
		t.Fatalf("journal mode = %q, want wal", got)
	}
	if _, err := os.Lstat(path + "-wal"); err != nil {
		t.Fatalf("WAL writer left no -wal file: %v", err)
	}
	err := requireNoPDNSDatabaseSidecars(path)
	if err == nil || !strings.Contains(err.Error(), "sidecar") {
		t.Fatalf("side file accepted: %v", err)
	}
	if got, want := dnsEngineSwitchIncompleteText(err), dnsEngineSwitchIncompleteNamedPrefix+pdnsDatabaseSideFileSentence; got != want {
		t.Fatalf("switch text = %q\nwant %q", got, want)
	}
	// Wire contract with the panel (cmd/panel dns_engine_named_rejection_test.go
	// pins the same text and maps it to the screen's words).
	if pdnsDatabaseSideFileSentence != "PowerDNS's database has SQLite side files beside it (pdns.sqlite3-wal, -shm or -journal) from an unfinished write, so CelikPanel cannot prove its zones; nothing was changed and PowerDNS keeps answering. The server owner restarts PowerDNS on the server (sudo systemctl restart pdns), checks that only pdns.sqlite3 is left in /var/lib/powerdns, then starts the same change again." {
		t.Fatal("side-file sentence drifted from the panel's wire text")
	}
	if n := len([]rune(pdnsDatabaseSideFileSentence)); n > 400 {
		t.Fatalf("sentence has %d runes; the panel keeps 400", n)
	}

	// A journal left by an interrupted DELETE-mode write stops it too.
	_ = db.Close()
	if err := removePDNSDatabaseSidecars(path); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path+"-journal", []byte("hot journal"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := requireNoPDNSDatabaseSidecars(path); operatorSentenceOf(err) != pdnsDatabaseSideFileSentence {
		t.Fatalf("hot journal = %v", err)
	}

	// Any other inspection failure stays a plain error, not the side-file
	// sentence.
	_ = os.Remove(path + "-journal")
	blocked := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(blocked, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	err = requireNoPDNSDatabaseSidecars(filepath.Join(blocked, "pdns.sqlite3"))
	if err == nil || errors.Is(err, os.ErrNotExist) || operatorSentenceOf(err) != "" {
		t.Fatalf("inspection failure = %v (sentence %q)", err, operatorSentenceOf(err))
	}
}

// A database a WAL-mode PowerDNS left behind converts to DELETE when the
// managed PowerDNS opens it alone, and leaves no side file after it.
// SQLite refuses the change while another connection holds the database;
// then the side files remain and the switch keeps refusing (measured on
// PowerDNS itself before the beta).
func TestWALDatabaseConvertsToDeleteUnderSoleConnection(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pdns.sqlite3")
	old := openLikePowerDNS(t, path, "WAL")
	other, err := sql.Open("sqlite", "file:"+filepath.ToSlash(path))
	if err != nil {
		t.Fatal(err)
	}
	other.SetMaxOpenConns(1)
	var refused string
	if err := other.QueryRow(`PRAGMA journal_mode=DELETE`).Scan(&refused); err == nil && strings.ToLower(refused) != "wal" {
		t.Fatalf("conversion with another connection open = %q, want a refusal", refused)
	}
	_ = other.Close()
	if err := requireNoPDNSDatabaseSidecars(path); err == nil {
		t.Fatal("side files of the still open WAL connection were accepted")
	}
	if err := old.Close(); err != nil {
		t.Fatal(err)
	}
	managed := openLikePowerDNS(t, path, renderedJournalMode(t))
	if got := journalModeOf(t, managed); got != "delete" {
		t.Fatalf("sole managed connection left journal mode %q", got)
	}
	if err := requireNoPDNSDatabaseSidecars(path); err != nil {
		t.Fatalf("converted database: %v", err)
	}
	header := make([]byte, 20)
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if _, err := file.ReadAt(header, 0); err != nil {
		t.Fatal(err)
	}
	if header[18] != 1 || header[19] != 1 {
		t.Fatalf("file format bytes = %d/%d, want 1/1 (rollback journal)", header[18], header[19])
	}
}
