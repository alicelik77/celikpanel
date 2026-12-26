//go:build linux

package main

import (
	"bytes"
	"database/sql"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	paneldb "github.com/alicelik/celikpanel/internal/db"
	"golang.org/x/sys/unix"
)

const (
	interruptedWriteDatabaseEnv = "CP_INTERRUPTED_WRITE_DB"
	interruptedWriteKindEnv     = "CP_INTERRUPTED_WRITE_KIND"
	interruptedStepDatabaseEnv  = "CP_INTERRUPTED_STEP_DB"
	interruptedStepRunningEnv   = "CP_INTERRUPTED_STEP_RUNNING"
)

// 65534 is never the account of a running panel on a test machine.
var interruptedWriteTestOwner = serviceOperationRestoreOwner{uid: 65534, gid: 65534}

// Child: a real SQLite writer that dies in the middle of its write.
func TestInterruptedWriteWriterProcess(t *testing.T) {
	path := os.Getenv(interruptedWriteDatabaseEnv)
	if path == "" {
		t.Skip("only the isolated SQLite writer child")
	}
	database, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	database.SetMaxOpenConns(1)
	statements := []string{
		`PRAGMA journal_mode=DELETE`, `PRAGMA synchronous=FULL`, `PRAGMA cache_size=1`, `PRAGMA cache_spill=1`, `BEGIN IMMEDIATE`,
		`UPDATE panel_settings SET value=upper(hex(zeroblob(1500))) WHERE key LIKE 'interrupted_%'`,
	}
	if os.Getenv(interruptedWriteKindEnv) == "wal" {
		statements = []string{
			`PRAGMA journal_mode=WAL`, `PRAGMA wal_autocheckpoint=0`,
			`INSERT INTO panel_settings(key,value) VALUES('finished_in_wal','kept')`,
			`UPDATE panel_settings SET value='unfinished' WHERE key='finished_in_wal'`,
		}
	}
	for _, statement := range statements {
		if _, err := database.Exec(statement); err != nil {
			t.Fatalf("%s: %v", statement, err)
		}
	}
	_ = unix.Kill(os.Getpid(), unix.SIGKILL)
}

// Child: the step itself. It gives up root for its whole process.
func TestInterruptedWriteStepProcess(t *testing.T) {
	path := os.Getenv(interruptedStepDatabaseEnv)
	if path == "" {
		t.Skip("only the isolated recovery step child")
	}
	var log bytes.Buffer
	err := interruptedWriteStep{
		databasePath: path,
		owner:        interruptedWriteTestOwner,
		verifyStopped: func() error {
			if os.Getenv(interruptedStepRunningEnv) != "" {
				return errors.New("celikpanel-panel.service must be stopped")
			}
			return nil
		},
		rejectUsers: func(stat unix.Stat_t) error {
			return rejectDatabaseQuarantineUsersAndHandles("/proc", interruptedWriteTestOwner.uid, stat)
		},
		becomeOwner: becomePanelDatabaseOwner,
		out:         &log,
	}.run()
	os.Stdout.Write(log.Bytes())
	if err != nil {
		os.Stdout.WriteString("REFUSED: " + err.Error() + "\n")
		os.Exit(3)
	}
	if log.Len() != 0 && os.Geteuid() == 0 {
		os.Stdout.WriteString("STILL ROOT\n")
	}
	os.Exit(0)
}

func newInterruptedWriteDatabase(t *testing.T, kind string) string {
	t.Helper()
	if os.Geteuid() != 0 {
		t.Skip("the step starts as root and changes to the panel's account")
	}
	root, err := os.MkdirTemp("/var/lib", "celikpanel-interrupted-write-test-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(root) })
	directory := filepath.Join(root, "data")
	path := filepath.Join(directory, serviceOperationSnapshotBasename)
	for _, err := range []error{os.Chmod(root, 0o755), os.Mkdir(directory, 0o750)} {
		if err != nil {
			t.Fatal(err)
		}
	}
	database, err := paneldb.NewSQLiteDB(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := database.GetDB().Exec(`
		WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i+1 FROM n WHERE i<200)
		INSERT INTO panel_settings(key,value) SELECT 'interrupted_'||i, hex(zeroblob(1000)) FROM n`); err != nil {
		t.Fatal(err)
	}
	database.Close()
	// Every update publishes a standalone database in this mode.
	if err := normalizeCanonicalSQLiteDatabase(path); err != nil {
		t.Fatal(err)
	}
	if kind != "" {
		writer := exec.Command(os.Args[0], "-test.run=^TestInterruptedWriteWriterProcess$")
		writer.Env = append(os.Environ(), interruptedWriteDatabaseEnv+"="+path, interruptedWriteKindEnv+"="+kind)
		output, err := writer.CombinedOutput()
		var exit *exec.ExitError
		if !errors.As(err, &exit) || !exit.Sys().(syscall.WaitStatus).Signaled() {
			t.Fatalf("the writer must die in the middle of its write: %v\n%s", err, output)
		}
	}
	giveInterruptedWriteDatabaseToPanel(t, path)
	return path
}

func giveInterruptedWriteDatabaseToPanel(t *testing.T, path string) {
	t.Helper()
	uid, gid := int(interruptedWriteTestOwner.uid), int(interruptedWriteTestOwner.gid)
	if err := os.Chown(filepath.Dir(path), uid, gid); err != nil {
		t.Fatal(err)
	}
	for _, suffix := range []string{"", "-wal", "-shm", "-journal"} {
		if err := errors.Join(os.Chown(path+suffix, uid, gid), os.Chmod(path+suffix, 0o600)); err != nil && !errors.Is(err, os.ErrNotExist) {
			t.Fatal(err)
		}
	}
}

func runInterruptedWriteStep(t *testing.T, path string, wantSuccess bool, env ...string) string {
	t.Helper()
	step := exec.Command(os.Args[0], "-test.run=^TestInterruptedWriteStepProcess$")
	step.Env = append(append(os.Environ(), interruptedStepDatabaseEnv+"="+path), env...)
	output, err := step.CombinedOutput()
	if (err == nil) != wantSuccess || strings.Contains(string(output), "STILL ROOT") {
		t.Fatalf("step success=%v want=%v\n%s", err == nil, wantSuccess, output)
	}
	return string(output)
}

func interruptedWriteFiles(t *testing.T, path string) map[string][]byte {
	t.Helper()
	files := map[string][]byte{}
	for _, suffix := range []string{"", "-wal", "-shm", "-journal"} {
		content, err := os.ReadFile(path + suffix)
		if err == nil {
			files[suffix] = content
		} else if !errors.Is(err, os.ErrNotExist) {
			t.Fatal(err)
		}
	}
	return files
}

func requireInterruptedWriteFilesUnchanged(t *testing.T, path string, before map[string][]byte) {
	t.Helper()
	after := interruptedWriteFiles(t, path)
	if len(after) != len(before) {
		t.Fatalf("a refused step changed which files exist: %d -> %d", len(before), len(after))
	}
	for suffix, content := range before {
		if !bytes.Equal(after[suffix], content) {
			t.Fatalf("a refused step changed the file %q", suffix)
		}
	}
}

func interruptedWriteValue(t *testing.T, path, query string) string {
	t.Helper()
	database, err := sql.Open("sqlite", "file:"+path+"?mode=ro")
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	var value string
	if err := database.QueryRow(query).Scan(&value); err != nil {
		t.Fatal(err)
	}
	return value
}

func requireSettledPanelDatabase(t *testing.T, path string) {
	t.Helper()
	if err := requireSQLiteSidecarsAbsent(path, "settled database"); err != nil {
		t.Fatal(err)
	}
	if err := checkWALAwareServiceOperationsIdle(path); err != nil {
		t.Fatalf("the unchanged idle check still refuses: %v", err)
	}
	if err := checkCompletedUpdateDatabaseWALAware(path); err != nil {
		t.Fatalf("the unchanged completion check still refuses: %v", err)
	}
	var stat unix.Stat_t
	if err := unix.Stat(path, &stat); err != nil || stat.Uid != interruptedWriteTestOwner.uid {
		t.Fatalf("database owner=%d: %v", stat.Uid, err)
	}
	if err := unix.Stat(filepath.Dir(path), &stat); err != nil || stat.Uid != interruptedWriteTestOwner.uid || stat.Mode&0o777 != 0o750 {
		t.Fatalf("directory owner=%d mode=%o: %v", stat.Uid, stat.Mode&0o777, err)
	}
}

// The real-system check's third cut: a write to the panel's database died and
// its rollback journal stayed. The idle check refuses it for ever.
func TestInterruptedWriteIsPutBackBeforeTheUnchangedIdleCheck(t *testing.T) {
	for _, quarantined := range []bool{false, true} {
		path := newInterruptedWriteDatabase(t, "journal")
		files := interruptedWriteFiles(t, path)
		if len(files["-journal"]) <= 512 || !bytes.HasPrefix(files["-journal"], sqliteRollbackJournalMagic) {
			t.Fatalf("no real leftover journal: %d bytes", len(files["-journal"]))
		}
		if !bytes.Contains(files[""], bytes.Repeat([]byte("0"), 2500)) {
			t.Fatal("the unfinished write never reached the database file; the fixture proves nothing")
		}
		if err := checkWALAwareServiceOperationsIdle(path); err == nil || !strings.Contains(err.Error(), "rollback journal is present") {
			t.Fatalf("the idle check must refuse the leftover itself: %v", err)
		}
		if quarantined {
			// A cut inside the update's own database preparation.
			if err := errors.Join(os.Chown(filepath.Dir(path), 0, 0), os.Chmod(filepath.Dir(path), 0o700)); err != nil {
				t.Fatal(err)
			}
		}
		output := runInterruptedWriteStep(t, path, true)
		if !strings.Contains(output, "leftover of an interrupted write (celikpanel.db-journal) was found") || !strings.Contains(output, "yarım kalmış bir yazmanın") {
			t.Fatalf("the log does not say what was done:\n%s", output)
		}
		if got := interruptedWriteValue(t, path, `SELECT count(*) FROM panel_settings WHERE key LIKE 'interrupted_%' AND length(value)=2000`); got != "200" {
			t.Fatalf("%s of 200 rows hold the state before the unfinished write", got)
		}
		requireSettledPanelDatabase(t, path)
	}
}

func TestInterruptedWriteStepRefusesWhileAWriterMayRun(t *testing.T) {
	path := newInterruptedWriteDatabase(t, "journal")
	before := interruptedWriteFiles(t, path)
	output := runInterruptedWriteStep(t, path, false, interruptedStepRunningEnv+"=1")
	if !strings.Contains(output, "must be stopped") {
		t.Fatalf("refusal does not name the running service:\n%s", output)
	}
	requireInterruptedWriteFilesUnchanged(t, path, before)

	holder, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer holder.Close()
	output = runInterruptedWriteStep(t, path, false)
	if !strings.Contains(output, "still holds the canonical panel database open") {
		t.Fatalf("refusal does not name the open database:\n%s", output)
	}
	requireInterruptedWriteFilesUnchanged(t, path, before)
}

func TestInterruptedWriteThatCannotBePutBackStillStops(t *testing.T) {
	for name, damage := range map[string]func(string) error{
		"journal-not-from-sqlite": func(path string) error {
			return os.WriteFile(path+"-journal", bytes.Repeat([]byte("damaged!"), 600), 0o600)
		},
		"database-check-fails": func(path string) error {
			info, err := os.Stat(path)
			if err != nil {
				return err
			}
			file, err := os.OpenFile(path, os.O_WRONLY, 0)
			if err != nil {
				return err
			}
			for offset := int64(8 * 4096); offset < info.Size(); offset += 4096 {
				if _, err := file.WriteAt(bytes.Repeat([]byte{0x5a}, 64), offset); err != nil {
					return err
				}
			}
			return file.Close()
		},
		"journal-is-a-link": func(path string) error {
			return errors.Join(os.Rename(path+"-journal", path+".kept"), os.Symlink(path+".kept", path+"-journal"))
		},
	} {
		t.Run(name, func(t *testing.T) {
			path := newInterruptedWriteDatabase(t, "journal")
			if err := damage(path); err != nil {
				t.Fatal(err)
			}
			before := interruptedWriteFiles(t, path)
			output := runInterruptedWriteStep(t, path, false)
			if !strings.Contains(output, "celikpanel.db-journal was left beside the panel database by an interrupted write and could not be put back") {
				t.Fatalf("the plain reason is missing:\n%s", output)
			}
			requireInterruptedWriteFilesUnchanged(t, path, before)
			if err := checkWALAwareServiceOperationsIdle(path); err == nil {
				t.Fatal("the idle check accepted the damaged state")
			}
		})
	}
}

// The same trap beside it: a cut while a WAL record is written.
func TestUnfinishedWALWriteIsPutBack(t *testing.T) {
	for name, cut := range map[string]func(string) error{
		"half-record": func(path string) error {
			info, err := os.Stat(path + "-wal")
			if err != nil {
				return err
			}
			return os.Truncate(path+"-wal", info.Size()-1000)
		},
		"record-without-its-content": func(path string) error {
			info, err := os.Stat(path + "-wal")
			if err != nil {
				return err
			}
			file, err := os.OpenFile(path+"-wal", os.O_WRONLY, 0)
			if err != nil {
				return err
			}
			_, err = file.WriteAt(make([]byte, 4000), info.Size()-4000)
			return errors.Join(err, file.Close())
		},
	} {
		t.Run(name, func(t *testing.T) {
			path := newInterruptedWriteDatabase(t, "wal")
			if err := cut(path); err != nil {
				t.Fatal(err)
			}
			if err := checkWALAwareServiceOperationsIdle(path); err == nil {
				t.Fatal("the idle check must refuse the unfinished record itself")
			}
			output := runInterruptedWriteStep(t, path, true)
			if !strings.Contains(output, "(celikpanel.db-wal) was found") {
				t.Fatalf("the log does not name the leftover:\n%s", output)
			}
			requireSettledPanelDatabase(t, path)
			if got := interruptedWriteValue(t, path, `SELECT value FROM panel_settings WHERE key='finished_in_wal'`); got != "kept" {
				t.Fatalf("the finished write before the cut was lost: %q", got)
			}
		})
	}
}

// Nothing is written, said or required where there is no leftover: not for a
// clean database, a readable WAL, nor a WAL whose header is damaged (that is
// not an unfinished write; the idle check names it).
func TestInterruptedWriteStepLeavesEveryOtherStateAlone(t *testing.T) {
	for name, prepare := range map[string]func(string) error{
		"clean":        nil,
		"readable-wal": func(string) error { return nil },
		"damaged-wal-header": func(path string) error {
			file, err := os.OpenFile(path+"-wal", os.O_WRONLY, 0)
			if err != nil {
				return err
			}
			_, err = file.WriteAt([]byte{0}, 0)
			return errors.Join(err, file.Close())
		},
	} {
		t.Run(name, func(t *testing.T) {
			kind := ""
			if prepare != nil {
				kind = "wal"
			}
			path := newInterruptedWriteDatabase(t, kind)
			if prepare != nil {
				if err := prepare(path); err != nil {
					t.Fatal(err)
				}
			}
			before := interruptedWriteFiles(t, path)
			if output := runInterruptedWriteStep(t, path, true, interruptedStepRunningEnv+"=1"); strings.TrimSpace(output) != "" {
				t.Fatalf("a state without a leftover was touched or reported:\n%s", output)
			}
			requireInterruptedWriteFilesUnchanged(t, path, before)
		})
	}
}

// A cut before the journal held anything leaves an empty or zero-filled file.
func TestEmptyRollbackJournalIsCleared(t *testing.T) {
	for _, size := range []int{0, 512} {
		path := newInterruptedWriteDatabase(t, "")
		if err := os.WriteFile(path+"-journal", make([]byte, size), 0o600); err != nil {
			t.Fatal(err)
		}
		giveInterruptedWriteDatabaseToPanel(t, path)
		runInterruptedWriteStep(t, path, true)
		requireSettledPanelDatabase(t, path)
	}
}
