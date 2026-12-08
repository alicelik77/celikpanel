package db

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

// A test whose subject is not the migration path still needs a database at
// the current schema. Applying every embedded migration costs seconds under
// the race detector and is paid again by each such test, so the cost grew
// with every migration. The real migration code instead builds one database
// per test binary through NewSQLiteDB, closes it cleanly, and every test gets
// its own file copy of those bytes, opened again through NewSQLiteDB: same
// DSN pragmas (WAL, foreign keys, busy timeout), same pool limits, and the
// same ledger verification on open. The copy finds every migration already
// recorded and its schema not empty, exactly as a second start of the panel
// finds the file. A test whose subject is the migration path (an older
// database brought forward, the ledger integrity checks, fresh provenance)
// keeps calling NewSQLiteDB on an empty path or its own older database.
//
// Bir testin konusu migration yolu değilse, güncel şemada bir veritabanı
// yeterlidir: gerçek migration kodu bu test ikilisi için bir kez kurar, temiz
// kapatır; her test o baytların kendi kopyasını NewSQLiteDB ile açar.

var migratedTemplate struct {
	once  sync.Once
	bytes []byte
	err   error
}

// migratedTemplateBytes builds the template once and returns its bytes. The
// template's folder is removed as soon as its bytes are read, so a test
// binary leaves nothing behind.
func migratedTemplateBytes() ([]byte, error) {
	migratedTemplate.once.Do(func() {
		migratedTemplate.bytes, migratedTemplate.err = buildMigratedTemplate()
	})
	return migratedTemplate.bytes, migratedTemplate.err
}

func buildMigratedTemplate() (content []byte, err error) {
	dir, err := os.MkdirTemp("", "celikpanel-db-template-")
	if err != nil {
		return nil, fmt.Errorf("create migrated template folder: %w", err)
	}
	defer func() {
		if removeErr := os.RemoveAll(dir); removeErr != nil && err == nil {
			err = fmt.Errorf("remove migrated template folder: %w", removeErr)
		}
	}()
	path := filepath.Join(dir, "panel.sqlite")
	database, err := NewSQLiteDB(path)
	if err != nil {
		return nil, fmt.Errorf("build migrated template: %w", err)
	}
	// Move every committed page into the main file, then close every pooled
	// connection. The last close of a WAL database checkpoints again and
	// deletes the -wal and -shm files; the check below refuses a template
	// whose main file would not hold the whole database.
	if _, err := database.db.Exec(`PRAGMA wal_checkpoint(TRUNCATE)`); err != nil {
		_ = database.db.Close()
		return nil, fmt.Errorf("checkpoint migrated template: %w", err)
	}
	if err := database.db.Close(); err != nil {
		return nil, fmt.Errorf("close migrated template: %w", err)
	}
	for _, suffix := range []string{"-wal", "-journal"} {
		info, statErr := os.Stat(path + suffix)
		if errors.Is(statErr, fs.ErrNotExist) {
			continue
		}
		if statErr != nil {
			return nil, fmt.Errorf("inspect migrated template %s file: %w", suffix, statErr)
		}
		if info.Size() != 0 {
			return nil, fmt.Errorf("migrated template left a %d-byte %s file after a clean close", info.Size(), suffix)
		}
	}
	content, err = os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read migrated template: %w", err)
	}
	return content, nil
}

// copyMigratedTemplate writes a private copy of the migrated template to
// path, which must not exist yet.
func copyMigratedTemplate(path string) error {
	content, err := migratedTemplateBytes()
	if err != nil {
		return err
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return fmt.Errorf("create migrated test copy: %w", err)
	}
	if _, err := file.Write(content); err != nil {
		_ = file.Close()
		return fmt.Errorf("write migrated test copy: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("close migrated test copy: %w", err)
	}
	return nil
}

// openMigratedTestCopyAt copies the migrated template to path and opens it
// through NewSQLiteDB, as the panel opens an existing database.
func openMigratedTestCopyAt(path string) (*SQLiteDB, error) {
	if err := copyMigratedTemplate(path); err != nil {
		return nil, err
	}
	return NewSQLiteDB(path)
}

// openMigratedTestCopy is openMigratedTestCopyAt in a folder of the test's
// own, under the name the tests used before.
func openMigratedTestCopy(t testing.TB) (*SQLiteDB, error) {
	t.Helper()
	return openMigratedTestCopyAt(filepath.Join(t.TempDir(), "panel.sqlite"))
}

// OpenMigratedTestCopy serves the package's external tests (package db_test).
// It exists only in test builds.
func OpenMigratedTestCopy(t testing.TB) (*SQLiteDB, error) {
	t.Helper()
	return openMigratedTestCopy(t)
}
