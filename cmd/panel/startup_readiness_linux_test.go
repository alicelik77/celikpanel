//go:build linux

package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"testing"
	"time"

	paneldb "github.com/alicelik/celikpanel/internal/db"
	"github.com/alicelik/celikpanel/internal/secrets"
)

type startupReadinessFixture struct {
	root, data, web string
}

func newStartupReadinessFixture(t *testing.T, withUser bool) startupReadinessFixture {
	t.Helper()
	repository, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	latest, err := paneldb.HighestEmbeddedMigrationVersion()
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	f := startupReadinessFixture{root: root, data: filepath.Join(root, "data"), web: filepath.Join(root, "web")}
	for _, directory := range []string{f.data, f.web} {
		if err := os.MkdirAll(directory, 0o750); err != nil {
			t.Fatal(err)
		}
	}
	database := filepath.Join(f.data, "celikpanel.db")
	seedRecoveryCheckerDatabase(t, repository, database, latest)
	if withUser {
		handle, err := sql.Open("sqlite", sqliteSnapshotURI(database, false))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := handle.Exec(`INSERT INTO users (username, password_hash, email, role) VALUES ('owner', 'fixture', 'owner@example.invalid', 'admin')`); err != nil {
			handle.Close()
			t.Fatal(err)
		}
		if err := handle.Close(); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := secrets.LoadOrCreate(filepath.Join(f.data, "secret.key")); err != nil {
		t.Fatal(err)
	}
	if err := generateSelfSigned(filepath.Join(f.data, "tls", "panel.crt"), filepath.Join(f.data, "tls", "panel.key")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(f.web, "index.html"), []byte("<!doctype html><title>CelikPanel</title>"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CELIKPANEL_DATA_DIR", f.data)
	t.Setenv("CELIKPANEL_WEB_DIR", f.web)
	t.Setenv("CELIKPANEL_LISTEN", ":2083")
	t.Setenv("CELIKPANEL_TLS", "1")
	for _, name := range []string{"CELIKPANEL_TLS_CERT", "CELIKPANEL_TLS_KEY", "CELIKPANEL_TLS_DIR", "CELIKPANEL_PANEL_INSECURE_COOKIES_FLAG", "CELIKPANEL_PANEL_DEMO_FLAG"} {
		t.Setenv(name, "")
	}
	return f
}

// Every entry's path, type, mode, size, modification time and content. Access
// time is deliberately excluded: reading is not a write.
func startupReadinessTreeState(t *testing.T, root string) []string {
	t.Helper()
	var state []string
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := os.Lstat(path)
		if err != nil {
			return err
		}
		line := fmt.Sprintf("%s|%s|%d|%d", strings.TrimPrefix(path, root), info.Mode(), info.Size(), info.ModTime().UnixNano())
		if info.Mode().IsRegular() {
			raw, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			line += fmt.Sprintf("|%x", sha256.Sum256(raw))
		}
		state = append(state, line)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(state)
	return state
}

func startupTestDeps(licenseErr error) startupReadinessDeps {
	deps := defaultStartupReadinessDeps()
	deps.license = func(string) error { return licenseErr }
	return deps
}

func TestStartupReadinessPassesOnInstalledLayoutWithoutWriting(t *testing.T) {
	f := newStartupReadinessFixture(t, true)
	before := startupReadinessTreeState(t, f.root)
	report, err := checkStartupReadiness(startupTestDeps(nil))
	if err != nil {
		t.Fatalf("valid fixture refused: %v", err)
	}
	if after := startupReadinessTreeState(t, f.root); !reflect.DeepEqual(before, after) {
		t.Fatalf("startup readiness check changed the tree\nbefore=%v\nafter=%v", before, after)
	}
	if report.scheme != "https" || report.listen != ":2083" || len(report.pins) == 0 {
		t.Fatalf("unexpected report: %+v", report)
	}
	for _, pin := range report.pins {
		if !strings.HasPrefix(pin, "sha256//") || len(pin) != len("sha256//")+44 {
			t.Fatalf("pin is not a curl SPKI pin: %q", pin)
		}
	}
	if !reflect.DeepEqual(report.wouldCreate, []string{"sqlite-wal", "sqlite-shm"}) {
		t.Fatalf("would-create report = %v", report.wouldCreate)
	}
	var out bytes.Buffer
	writeStartupReadinessReport(&out, report)
	if !strings.HasSuffix(out.String(), "ready\n") || !strings.Contains(out.String(), "scheme=https\n") {
		t.Fatalf("report output = %q", out.String())
	}
}

func TestStartupReadinessFailsWithTypedReasonAndNoWrite(t *testing.T) {
	for _, test := range []struct {
		name, code string
		withUser   bool
		licenseErr error
		mutate     func(t *testing.T, f startupReadinessFixture)
	}{
		{name: "mismatched-tls-pair", code: "tls_pair_invalid", withUser: true, mutate: func(t *testing.T, f startupReadinessFixture) {
			other := t.TempDir()
			if err := generateSelfSigned(filepath.Join(other, "panel.crt"), filepath.Join(other, "panel.key")); err != nil {
				t.Fatal(err)
			}
			raw, err := os.ReadFile(filepath.Join(other, "panel.key"))
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(f.data, "tls", "panel.key"), raw, 0o600); err != nil {
				t.Fatal(err)
			}
		}},
		{name: "missing-tls-pair", code: "tls_pair_missing", withUser: true, mutate: func(t *testing.T, f startupReadinessFixture) {
			if err := os.RemoveAll(filepath.Join(f.data, "tls")); err != nil {
				t.Fatal(err)
			}
		}},
		{name: "incomplete-tls-pair", code: "tls_settings_invalid", withUser: true, mutate: func(t *testing.T, f startupReadinessFixture) {
			if err := os.Remove(filepath.Join(f.data, "tls", "panel.key")); err != nil {
				t.Fatal(err)
			}
		}},
		{name: "unreadable-database", code: "database_unverified", withUser: true, mutate: func(t *testing.T, f startupReadinessFixture) {
			if err := os.WriteFile(filepath.Join(f.data, "celikpanel.db"), bytes.Repeat([]byte("not sqlite "), 64), 0o600); err != nil {
				t.Fatal(err)
			}
		}},
		{name: "missing-database", code: "database_missing", withUser: true, mutate: func(t *testing.T, f startupReadinessFixture) {
			if err := os.Remove(filepath.Join(f.data, "celikpanel.db")); err != nil {
				t.Fatal(err)
			}
		}},
		{name: "foreign-table", code: "database_unverified", withUser: true, mutate: func(t *testing.T, f startupReadinessFixture) {
			handle, err := sql.Open("sqlite", sqliteSnapshotURI(filepath.Join(f.data, "celikpanel.db"), false))
			if err != nil {
				t.Fatal(err)
			}
			defer handle.Close()
			if _, err := handle.Exec("CREATE TABLE owner_extra(value TEXT)"); err != nil {
				t.Fatal(err)
			}
		}},
		{name: "no-users", code: "no_users", withUser: false},
		{name: "missing-web-index", code: "web_index_missing", withUser: true, mutate: func(t *testing.T, f startupReadinessFixture) {
			if err := os.Remove(filepath.Join(f.web, "index.html")); err != nil {
				t.Fatal(err)
			}
		}},
		{name: "missing-secret-key", code: "secret_key_missing", withUser: true, mutate: func(t *testing.T, f startupReadinessFixture) {
			if err := os.Remove(filepath.Join(f.data, "secret.key")); err != nil {
				t.Fatal(err)
			}
		}},
		{name: "license-configuration", code: "license_configuration_failed", withUser: true, licenseErr: errors.New("machine identity unavailable")},
		{name: "plain-http-secure-cookies", code: "tls_required", withUser: true, mutate: func(t *testing.T, f startupReadinessFixture) {
			t.Setenv("CELIKPANEL_TLS", "0")
		}},
		{name: "invalid-listen", code: "listen_address_invalid", withUser: true, mutate: func(t *testing.T, f startupReadinessFixture) {
			t.Setenv("CELIKPANEL_LISTEN", "2083")
		}},
		{name: "missing-data-directory", code: "data_directory_missing", withUser: true, mutate: func(t *testing.T, f startupReadinessFixture) {
			t.Setenv("CELIKPANEL_DATA_DIR", filepath.Join(f.root, "absent"))
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			f := newStartupReadinessFixture(t, test.withUser)
			if test.mutate != nil {
				test.mutate(t, f)
			}
			before := startupReadinessTreeState(t, f.root)
			_, err := checkStartupReadiness(startupTestDeps(test.licenseErr))
			var failure *startupReadinessFailure
			if !errors.As(err, &failure) || failure.code != test.code {
				t.Fatalf("error = %v, want typed code %s", err, test.code)
			}
			line := failure.Error()
			if strings.Contains(line, "\n") || len(line) > 240 || strings.Contains(line, f.root) ||
				!strings.HasPrefix(line, "panel startup check failed: "+test.code+": ") {
				t.Fatalf("reason line is not one bounded, path-free product line: %q", line)
			}
			if after := startupReadinessTreeState(t, f.root); !reflect.DeepEqual(before, after) {
				t.Fatalf("failed check changed the tree\nbefore=%v\nafter=%v", before, after)
			}
		})
	}
}

// alpha.171 pre-candidate, Ubuntu 26.04: one of three updates was rolled back
// by the start check with an empty detail. The refusal now names its part with
// a closed token and a fixed sentence, printed on its own line after the
// unchanged reason line.
func TestStartupReadinessDatabaseRefusalNamesItsPart(t *testing.T) {
	for _, test := range []struct {
		name, detail string
		mutate       func(t *testing.T, handle *sql.DB)
	}{
		{"foreign-table", "schema: the database schema does not match this release", func(t *testing.T, handle *sql.DB) {
			if _, err := handle.Exec("CREATE TABLE owner_extra(value TEXT)"); err != nil {
				t.Fatal(err)
			}
		}},
		{"changed-migration-file", "migration_history: the database migration history does not match this release", func(t *testing.T, handle *sql.DB) {
			if _, err := handle.Exec("UPDATE schema_migrations SET sha256 = 'changed' WHERE version = 1"); err != nil {
				t.Fatal(err)
			}
		}},
		{"missing-migration", "migration_history: the database migration history does not match this release", func(t *testing.T, handle *sql.DB) {
			if _, err := handle.Exec("DELETE FROM schema_migrations WHERE version = 2"); err != nil {
				t.Fatal(err)
			}
		}},
		{"queued-operation", "operation_active: a panel operation of kind service_install is still queued or running", func(t *testing.T, handle *sql.DB) {
			if _, err := handle.Exec(`INSERT INTO service_operations (id, kind, service_id, status, phase, started_at, created_at, updated_at)
				VALUES ('op-start', 'service_install', 'postfix', 'queued', 'queued', 'x', 'x', 'x')`); err != nil {
				t.Fatal(err)
			}
		}},
		{"operation-kind-outside-the-grammar", "operation_active: a panel operation of kind unknown is still queued or running", func(t *testing.T, handle *sql.DB) {
			if _, err := handle.Exec(`INSERT INTO service_operations (id, kind, service_id, status, phase, started_at, created_at, updated_at)
				VALUES ('op-start', '/etc/passwd', 'postfix', 'running', 'running', 'x', 'x', 'x')`); err != nil {
				t.Fatal(err)
			}
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			f := newStartupReadinessFixture(t, true)
			handle, err := sql.Open("sqlite", sqliteSnapshotURI(filepath.Join(f.data, "celikpanel.db"), false))
			if err != nil {
				t.Fatal(err)
			}
			test.mutate(t, handle)
			if err := handle.Close(); err != nil {
				t.Fatal(err)
			}
			_, err = checkStartupReadiness(startupTestDeps(nil))
			var failure *startupReadinessFailure
			if !errors.As(err, &failure) || failure.code != "database_unverified" || failure.detail != test.detail {
				t.Fatalf("error = %v, detail = %q, want %q", err, failureDetail(failure), test.detail)
			}
			requireStartupDetailLine(t, failure.detail, f.root)
		})
	}
	t.Run("time-limit-is-named-before-the-part", func(t *testing.T) {
		err := refusePanelDatabasePart(panelDatabasePartSchema, fmt.Errorf("inspect schema: %v", context.DeadlineExceeded))
		if got := startupDatabaseRefusalDetail(err); got != "timed_out: a read-only database read did not finish within its time limit" {
			t.Fatalf("detail = %q", got)
		}
		if got := startupDatabaseRefusalDetail(errors.New("pin: path changed")); !strings.HasPrefix(got, "unverified: ") {
			t.Fatalf("untyped refusal detail = %q", got)
		}
		requireStartupDetailLine(t, startupDatabaseRefusalDetail(errors.New("x")), "/")
	})
	t.Run("entry-prints-the-detail-after-the-reason", func(t *testing.T) {
		f := newStartupReadinessFixture(t, true)
		handle, err := sql.Open("sqlite", sqliteSnapshotURI(filepath.Join(f.data, "celikpanel.db"), false))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := handle.Exec("CREATE TABLE owner_extra(value TEXT)"); err != nil {
			t.Fatal(err)
		}
		handle.Close()
		var out, errOut bytes.Buffer
		handled, status := runStartupReadinessEntry([]string{startupReadinessFlag}, &out, &errOut)
		want := "panel startup check failed: database_unverified: the panel database does not match this release's schema, migration history and idle operation queue\n" +
			"panel startup check detail: schema: the database schema does not match this release\n"
		if !handled || status != 1 || out.Len() != 0 || errOut.String() != want {
			t.Fatalf("handled=%v status=%d stdout=%q stderr=%q", handled, status, out.String(), errOut.String())
		}
	})
}

func failureDetail(failure *startupReadinessFailure) string {
	if failure == nil {
		return ""
	}
	return failure.detail
}

// The updater forwards a detail only in this grammar (update.sh
// run_panel_startup_readiness_check): a token, then a fixed sentence without
// a path, an assignment or a colon.
func requireStartupDetailLine(t *testing.T, detail, root string) {
	t.Helper()
	line := startupReadinessDetailPrefix + detail
	if len(line) > 240 || strings.Contains(line, root) ||
		!regexp.MustCompile(`^panel startup check detail: [a-z_]+: [A-Za-z0-9 ,.()_-]+$`).MatchString(line) {
		t.Fatalf("detail line is outside the updater's grammar: %q", line)
	}
}

// The database changing while the start check reads it (a write by something
// other than the stopped panel, or a checkpoint) is read again, each time as a
// complete new proof, a bounded number of times; a database that keeps
// changing is still refused, and a real refusal is final on the first read.
func TestStartupReadinessRereadsOnlyADatabaseThatChangedWhileRead(t *testing.T) {
	oldAttempts, oldDelay, oldSleep, oldProof := startupDatabaseReadAttempts, startupDatabaseReadDelay, startupDatabaseReadSleep, startupDatabaseProof
	t.Cleanup(func() {
		startupDatabaseReadAttempts, startupDatabaseReadDelay, startupDatabaseReadSleep, startupDatabaseProof = oldAttempts, oldDelay, oldSleep, oldProof
	})
	startupDatabaseReadAttempts, startupDatabaseReadDelay = 3, 2*time.Second
	for _, test := range []struct {
		name               string
		writes             int
		busy               bool
		wantCalls, rereads int
		wantDetail         string
	}{
		{name: "settles-after-two-writes", writes: 2, wantCalls: 3, rereads: 2},
		{name: "never-settles", writes: 99, wantCalls: 3, rereads: 2,
			wantDetail: "database_changed_while_read: the database changed while it was being read, on each of 3 read-only reads about 2 seconds apart"},
		{name: "busy-queue-is-final", busy: true, wantCalls: 1,
			wantDetail: "operation_active: a panel operation of kind service_install is still queued or running"},
		{name: "busy-queue-after-a-write-is-still-refused", writes: 1, busy: true, wantCalls: 2, rereads: 1,
			wantDetail: "operation_active: a panel operation of kind service_install is still queued or running"},
	} {
		t.Run(test.name, func(t *testing.T) {
			f := newStartupReadinessFixture(t, true)
			database := filepath.Join(f.data, "celikpanel.db")
			if test.busy {
				handle, err := sql.Open("sqlite", sqliteSnapshotURI(database, false))
				if err != nil {
					t.Fatal(err)
				}
				if _, err := handle.Exec(`INSERT INTO service_operations (id, kind, service_id, status, phase, started_at, created_at, updated_at)
					VALUES ('op-start', 'service_install', 'postfix', 'running', 'running', 'x', 'x', 'x')`); err != nil {
					t.Fatal(err)
				}
				handle.Close()
			}
			calls, sleeps := 0, 0
			startupDatabaseReadSleep = func(delay time.Duration) {
				if delay != 2*time.Second {
					t.Fatalf("delay %s", delay)
				}
				sleeps++
			}
			stamp := time.Now().Add(time.Hour)
			startupDatabaseProof = func(path string, check func(string) error) error {
				return checkWALAwareServiceOperationsIdleWith(path, func(copy string) error {
					calls++
					if calls <= test.writes {
						// Same file, written while the private copy is read:
						// whatever this copy says is discarded by the proof.
						stamp = stamp.Add(time.Second)
						if err := os.Chtimes(path, stamp, stamp); err != nil {
							t.Fatal(err)
						}
						return nil
					}
					return check(copy)
				})
			}
			report, err := checkStartupReadiness(startupTestDeps(nil))
			if calls != test.wantCalls || sleeps != test.rereads || report.databaseRereads != test.rereads {
				t.Fatalf("calls=%d sleeps=%d rereads=%d err=%v", calls, sleeps, report.databaseRereads, err)
			}
			if test.wantDetail == "" {
				if err != nil {
					t.Fatalf("settled database refused: %v", err)
				}
				var out bytes.Buffer
				writeStartupReadinessReport(&out, report)
				if !strings.Contains(out.String(), "database_rereads=2\nready\n") {
					t.Fatalf("report does not carry the re-reads last before ready: %q", out.String())
				}
				return
			}
			var failure *startupReadinessFailure
			if !errors.As(err, &failure) || failure.code != "database_unverified" || failure.detail != test.wantDetail {
				t.Fatalf("error = %v, detail = %q", err, failureDetail(failure))
			}
			requireStartupDetailLine(t, failure.detail, f.root)
		})
	}
}

// A host name and a leading-zero port are valid installed listen values
// (install.sh valid_panel_listen; net.Listen binds them). The check reports the
// value unchanged, so the updater's listen comparison still matches.
func TestStartupReadinessAcceptsInstalledHostNameAndLeadingZeroPort(t *testing.T) {
	for _, listen := range []string{"panel.example.test:2083", "0.0.0.0:02083"} {
		t.Run(listen, func(t *testing.T) {
			newStartupReadinessFixture(t, true)
			t.Setenv("CELIKPANEL_LISTEN", listen)
			report, err := checkStartupReadiness(startupTestDeps(nil))
			if err != nil || report.listen != listen {
				t.Fatalf("listen %q: report=%+v err=%v", listen, report, err)
			}
		})
	}
}

func TestStartupListenAddressFollowsTheInstallGrammar(t *testing.T) {
	for _, listen := range []string{":2083", ":02083", "0.0.0.0:2083", "127.0.0.1:08443", "localhost:2083",
		"panel.example.test:2083", "panel_host:2083", "[::]:2083", "[::1]:2083", "[2001:db8::1]:00443", "host:65535"} {
		if !validStartupListenAddress(listen) {
			t.Errorf("installed listen value refused: %q", listen)
		}
	}
	for _, listen := range []string{"", "2083", ":", ":0", ":00000", ":65536", ":123456", "host:+80", "host: 80",
		"host name:2083", "::1:2083", "[panel.example.test]:2083", "[::1]", "[fe80::1%eth0]:2083", "host:2083/x", "ho/st:2083"} {
		if validStartupListenAddress(listen) {
			t.Errorf("invalid listen value accepted: %q", listen)
		}
	}
}

func TestStartupReadinessEntryIsAClosedMode(t *testing.T) {
	var out, errOut bytes.Buffer
	if handled, _ := runStartupReadinessEntry([]string{"--migrate-only"}, &out, &errOut); handled {
		t.Fatal("unrelated arguments were handled")
	}
	for _, args := range [][]string{
		{startupReadinessFlag, "--demo"},
		{"--insecure-cookies", startupReadinessFlag},
		{startupReadinessFlag + "=true"},
		{startupReadinessFlag, startupReadinessFlag},
	} {
		out.Reset()
		errOut.Reset()
		handled, status := runStartupReadinessEntry(args, &out, &errOut)
		if !handled || status != 2 || out.Len() != 0 ||
			errOut.String() != "panel startup check failed: usage: the startup readiness check accepts no other argument\n" {
			t.Fatalf("%v: handled=%v status=%d stdout=%q stderr=%q", args, handled, status, out.String(), errOut.String())
		}
	}
}
