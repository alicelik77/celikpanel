//go:build linux

package main

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
)

// A power cut in the middle of a write leaves one of two things beside the
// panel's database: a rollback journal, or a WAL whose last records are
// incomplete. SQLite's own answer is to put the unfinished write back when the
// database is next opened, but the idle check never opens the source for
// writing and refuses both, and nothing else opens it while a pending
// completion keeps the panel stopped. This step does it on purpose: only with
// panel and Agent proven stopped, only through SQLite, under the panel's own
// account. It never removes a file itself and never replaces the idle check,
// which runs unchanged afterwards.
// Yazmanın ortasında kesilen elektrik, panel veritabanının yanında yarım kalmış
// bir yazma bırakır. Bu adım onu yalnız panel ve Agent durmuşken, yalnız SQLite
// ile ve panelin kendi hesabıyla geri aldırır; dosyayı kendisi silmez. Boşta
// denetimi sonra değişmeden çalışır.

// sqliteRollbackJournalMagic opens every rollback journal SQLite writes.
var sqliteRollbackJournalMagic = []byte{0xd9, 0xd5, 0x05, 0xf9, 0x20, 0xa1, 0x63, 0xd7}

type interruptedWriteStep struct {
	databasePath  string
	owner         serviceOperationRestoreOwner
	verifyStopped func() error
	rejectUsers   func(unix.Stat_t) error
	becomeOwner   func(serviceOperationRestoreOwner) error
	out           io.Writer
}

func settleInterruptedPanelDatabaseWrite(out io.Writer) error {
	if os.Geteuid() != 0 {
		return fmt.Errorf("putting back an interrupted database write must start as root")
	}
	owner, err := lookupServiceOperationRestoreOwner()
	if err != nil {
		return err
	}
	return interruptedWriteStep{
		databasePath:  databaseFile(),
		owner:         owner,
		verifyStopped: verifyCelikPanelServicesStopped,
		rejectUsers: func(database unix.Stat_t) error {
			return rejectDatabaseQuarantineUsersAndHandles("/proc", owner.uid, database)
		},
		becomeOwner: becomePanelDatabaseOwner,
		out:         out,
	}.run()
}

// run does nothing at all when the database has no such leftover. It ends as
// the panel's account, so the caller must not need root afterwards.
func (step interruptedWriteStep) run() error {
	leftover, err := findInterruptedPanelDatabaseWrite(step.databasePath)
	if err != nil || leftover == "" {
		return err
	}
	refuse := func(cause error) error {
		return fmt.Errorf(
			"%s was left beside the panel database by an interrupted write and could not be put back; the database is not used: %w",
			leftover, cause,
		)
	}
	if err := step.verifyStopped(); err != nil {
		return refuse(err)
	}
	source, err := openInterruptedWriteSource(step.databasePath, step.owner)
	if err != nil {
		return refuse(err)
	}
	defer source.parent.Close()
	if err := step.rejectUsers(source.initial); err != nil {
		return refuse(err)
	}
	// The same recovery on a private copy first: when it does not give a sound
	// database, the real files stay byte for byte as the interruption left them.
	if err := rehearseInterruptedWrite(source); err != nil {
		return refuse(fmt.Errorf("the trial on a private copy failed and nothing was changed: %w", err))
	}
	if err := source.returnParentToOwner(); err != nil {
		return refuse(err)
	}
	if err := step.rejectUsers(source.initial); err != nil {
		return refuse(err)
	}
	unix.Umask(0o077)
	if err := step.becomeOwner(step.owner); err != nil {
		return refuse(err)
	}
	if err := putBackInterruptedSQLiteWrite(step.databasePath); err != nil {
		return refuse(err)
	}
	current, err := source.entry("")
	if err != nil {
		return refuse(err)
	}
	if !sameUnixFileIdentity(source.initial, *current) {
		return refuse(fmt.Errorf("the panel database file was replaced while the write was put back"))
	}
	if err := errors.Join(syncLiveIdleSnapshotFile(step.databasePath), source.parent.Sync()); err != nil {
		return refuse(err)
	}
	_, err = fmt.Fprintf(step.out,
		"==> A leftover of an interrupted write (%s) was found beside the panel database and put back; the database is as it was before that write and its check passed\n"+
			"==> Panel veritabanının yanında yarım kalmış bir yazmanın kalıntısı (%s) bulundu ve geri alındı; veritabanı o yazmadan önceki hâlinde ve denetimi geçti\n",
		leftover, leftover)
	return err
}

// findInterruptedPanelDatabaseWrite names the leftover file, or nothing. A WAL
// that reads cleanly to its end is not a leftover: the idle check reads it.
func findInterruptedPanelDatabaseWrite(databasePath string) (string, error) {
	if _, err := os.Lstat(databasePath + "-journal"); err == nil {
		return filepath.Base(databasePath) + "-journal", nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", fmt.Errorf("inspect the panel database rollback journal: %w", err)
	}
	walPath := databasePath + "-wal"
	fd, err := unix.Open(walPath, unix.O_RDONLY|unix.O_CLOEXEC|unix.O_NOFOLLOW|unix.O_NONBLOCK, 0)
	if errors.Is(err, unix.ENOENT) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("open the panel database WAL: %w", err)
	}
	wal := os.NewFile(uintptr(fd), walPath)
	defer wal.Close()
	info, err := wal.Stat()
	if err != nil {
		return "", fmt.Errorf("inspect the panel database WAL: %w", err)
	}
	if !info.Mode().IsRegular() || info.Size() == 0 {
		return "", nil
	}
	if _, err := recoverPinnedLiveSQLiteWAL(&pinnedSQLiteSidecar{file: wal, info: info}); errors.Is(err, errSQLiteWALUnfinishedWrite) {
		return filepath.Base(databasePath) + "-wal", nil
	}
	// Any other reason stays with the idle check, which names and refuses it.
	return "", nil
}

type interruptedWriteSource struct {
	*quarantinedServiceOperationSnapshotSource
}

func openInterruptedWriteSource(databasePath string, owner serviceOperationRestoreOwner) (interruptedWriteSource, error) {
	none := interruptedWriteSource{}
	if !filepath.IsAbs(databasePath) || filepath.Clean(databasePath) != databasePath ||
		filepath.Base(databasePath) != serviceOperationSnapshotBasename {
		return none, fmt.Errorf("the panel database path must be a clean absolute %s path", serviceOperationSnapshotBasename)
	}
	parentPath := filepath.Dir(databasePath)
	parentFD, err := unix.Open(parentPath, unix.O_RDONLY|unix.O_DIRECTORY|unix.O_CLOEXEC|unix.O_NOFOLLOW, 0)
	if err != nil {
		return none, fmt.Errorf("open the panel database directory: %w", err)
	}
	source := interruptedWriteSource{&quarantinedServiceOperationSnapshotSource{
		parentPath: parentPath,
		baseName:   filepath.Base(databasePath),
		parent:     os.NewFile(uintptr(parentFD), parentPath),
		owner:      owner,
	}}
	fail := func(cause error) (interruptedWriteSource, error) {
		return none, errors.Join(cause, source.parent.Close())
	}
	if err := source.verifyParent(false); err != nil {
		return fail(err)
	}
	database, err := source.entry("")
	if err != nil {
		return fail(err)
	}
	if database == nil {
		return fail(fmt.Errorf("the panel database is missing"))
	}
	source.initial = *database
	for _, suffix := range []string{"-wal", "-shm", "-journal"} {
		if _, err := source.entry(suffix); err != nil {
			return fail(err)
		}
	}
	return source, nil
}

// entry inspects one file of the database without following a link. Every
// file SQLite will be given must be the panel's own single regular file.
func (s interruptedWriteSource) entry(suffix string) (*unix.Stat_t, error) {
	var stat unix.Stat_t
	name := s.baseName + suffix
	err := unix.Fstatat(int(s.parent.Fd()), name, &stat, unix.AT_SYMLINK_NOFOLLOW)
	if errors.Is(err, unix.ENOENT) && suffix != "" {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("inspect %s: %w", name, err)
	}
	if err := validateNormalizablePanelOwnedDatabaseFile(stat, s.owner, name); err != nil {
		return nil, err
	}
	return &stat, nil
}

// returnParentToOwner ends the root-only state an interrupted snapshot leaves
// on the database directory; the panel's account could not open the database
// there. The snapshot and restore helpers accept and set both states.
func (s interruptedWriteSource) returnParentToOwner() error {
	info, err := s.parent.Stat()
	if err != nil {
		return fmt.Errorf("inspect the panel database directory: %w", err)
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return fmt.Errorf("the owner of the panel database directory is unavailable")
	}
	if stat.Uid == s.owner.uid {
		return nil
	}
	if err := errors.Join(
		unix.Fchown(int(s.parent.Fd()), int(s.owner.uid), int(s.owner.gid)),
		unix.Fchmod(int(s.parent.Fd()), 0o750),
		s.parent.Sync(),
	); err != nil {
		return fmt.Errorf("return the panel database directory to its account: %w", err)
	}
	return s.verifyParent(false)
}

func rehearseInterruptedWrite(source interruptedWriteSource) (returnErr error) {
	workspace, err := createSecureLiveIdleTemporaryDirectory()
	if err != nil {
		return err
	}
	defer func() { returnErr = errors.Join(returnErr, os.RemoveAll(workspace)) }()
	for _, suffix := range []string{"", "-wal", "-journal"} {
		stat, err := source.entry(suffix)
		if err != nil {
			return err
		}
		if stat == nil {
			continue
		}
		name := source.baseName + suffix
		fd, err := unix.Openat(int(source.parent.Fd()), name, unix.O_RDONLY|unix.O_CLOEXEC|unix.O_NOFOLLOW, 0)
		if err != nil {
			return fmt.Errorf("open %s: %w", name, err)
		}
		file := os.NewFile(uintptr(fd), name)
		info, err := file.Stat()
		if err == nil {
			err = copyPinnedLiveSQLiteFile(file, info, filepath.Join(workspace, name))
		}
		if err := errors.Join(err, file.Close()); err != nil {
			return fmt.Errorf("copy %s: %w", name, err)
		}
	}
	return putBackInterruptedSQLiteWrite(filepath.Join(workspace, source.baseName))
}

// requireSQLiteRollbackJournal refuses a journal that is not SQLite's. SQLite
// would discard it in silence and take the database as it is. An empty or
// zero-filled file is what a cut leaves before the journal became valid; the
// database itself was not written yet then.
func requireSQLiteRollbackJournal(path string) error {
	fd, err := unix.Open(path, unix.O_RDONLY|unix.O_CLOEXEC|unix.O_NOFOLLOW|unix.O_NONBLOCK, 0)
	if errors.Is(err, unix.ENOENT) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("open the rollback journal: %w", err)
	}
	file := os.NewFile(uintptr(fd), path)
	defer file.Close()
	head := make([]byte, len(sqliteRollbackJournalMagic))
	count, err := io.ReadFull(file, head)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return fmt.Errorf("read the rollback journal: %w", err)
	}
	head = head[:count]
	if bytes.Equal(head, sqliteRollbackJournalMagic) || len(bytes.Trim(head, "\x00")) == 0 {
		return nil
	}
	return fmt.Errorf("the rollback journal is damaged: it does not begin as SQLite writes it")
}

// putBackInterruptedSQLiteWrite lets SQLite recover the database by opening
// it, checks the result, and requires that nothing of the write is left.
func putBackInterruptedSQLiteWrite(databasePath string) error {
	if err := requireSQLiteRollbackJournal(databasePath + "-journal"); err != nil {
		return err
	}
	if err := recoverAndCheckSQLiteDatabase(databasePath); err != nil {
		return err
	}
	return requireSQLiteSidecarsAbsent(databasePath, "panel database after the interrupted write was put back")
}

func recoverAndCheckSQLiteDatabase(databasePath string) (returnErr error) {
	uri := &url.URL{Scheme: "file", Path: databasePath}
	query := uri.Query()
	query.Set("mode", "rw") // never create a missing database
	query.Add("_pragma", "busy_timeout(5000)")
	query.Add("_pragma", "synchronous(FULL)")
	uri.RawQuery = query.Encode()
	database, err := sql.Open("sqlite", uri.String())
	if err != nil {
		return fmt.Errorf("open the panel database: %w", err)
	}
	defer func() { returnErr = errors.Join(returnErr, database.Close()) }()
	database.SetMaxOpenConns(1)
	database.SetMaxIdleConns(1)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	// The first read is where SQLite rolls a journal back or recovers a WAL.
	var objects int
	if err := database.QueryRowContext(ctx, "SELECT count(*) FROM sqlite_schema").Scan(&objects); err != nil {
		return fmt.Errorf("read the panel database: %w", err)
	}
	var mode string
	if err := database.QueryRowContext(ctx, "PRAGMA journal_mode").Scan(&mode); err != nil {
		return fmt.Errorf("read the journal mode: %w", err)
	}
	if strings.EqualFold(mode, "wal") {
		var busy, frames, copied int
		if err := database.QueryRowContext(ctx, "PRAGMA wal_checkpoint(TRUNCATE)").Scan(&busy, &frames, &copied); err != nil {
			return fmt.Errorf("bring the finished writes into the database: %w", err)
		}
		if busy != 0 || frames != copied {
			return fmt.Errorf("the finished writes could not all be brought into the database")
		}
	}
	// An empty or zero-filled journal holds nothing to put back and SQLite
	// leaves it alone. Leaving PERSIST for DELETE is SQLite's own way to
	// remove such a journal under its lock.
	if _, err := os.Lstat(databasePath + "-journal"); err == nil {
		for _, wanted := range []string{"persist", "delete"} {
			if err := database.QueryRowContext(ctx, "PRAGMA journal_mode="+wanted).Scan(&mode); err != nil {
				return fmt.Errorf("clear the empty rollback journal: %w", err)
			}
			if !strings.EqualFold(mode, wanted) {
				return fmt.Errorf("clear the empty rollback journal: journal mode is %q", mode)
			}
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("inspect the rollback journal: %w", err)
	}
	var result string
	if err := database.QueryRowContext(ctx, "PRAGMA integrity_check(1)").Scan(&result); err != nil {
		return fmt.Errorf("check the panel database: %w", err)
	}
	if result != "ok" {
		return fmt.Errorf("the panel database did not pass its check: %q", result)
	}
	return nil
}

// becomePanelDatabaseOwner gives up root for the whole process and proves that
// it cannot come back.
func becomePanelDatabaseOwner(owner serviceOperationRestoreOwner) error {
	uid, gid := int(owner.uid), int(owner.gid)
	if uid == 0 || gid == 0 {
		return fmt.Errorf("the panel account must not be root")
	}
	if err := syscall.Setgroups([]int{gid}); err != nil {
		return fmt.Errorf("take the panel account's groups: %w", err)
	}
	if err := syscall.Setgid(gid); err != nil {
		return fmt.Errorf("take the panel account's group: %w", err)
	}
	if err := syscall.Setuid(uid); err != nil {
		return fmt.Errorf("take the panel account: %w", err)
	}
	if os.Getuid() != uid || os.Geteuid() != uid || os.Getgid() != gid || os.Getegid() != gid || syscall.Setuid(0) == nil {
		return fmt.Errorf("the panel account was not taken for good")
	}
	return nil
}
