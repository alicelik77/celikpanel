package main

import (
	"context"
	"fmt"
	"os"

	"github.com/alicelik/celikpanel/internal/fileaccess"
	"github.com/alicelik/celikpanel/internal/transport"
)

// The FTP server's package file is not the owner's change (16 Dec 2026, beta
// bag).
//
// Where vsftpd was installed before CelikPanel configured it, its untouched
// /etc/vsftpd.conf (and /etc/pam.d/vsftpd) were taken for the server owner's
// own files, because every text that is not CelikPanel's sealed one was: the
// install kept them, every change of file access left FTP alone, and the FTP
// card said "configured by hand". It is the defect that left mail unsigned
// (opendkim_package_original.go), and it gets the same proof: a file is the
// package's original only when the package manager's own record says so
// (packageOriginal). Such a file is handled as one CelikPanel may replace: its
// bytes are kept once beside it as <file>.package-original (never
// overwritten), then CelikPanel's text is written through the same checked
// path, and it is put back when vsftpd does not answer FTP over TLS with it. A
// file that is not proven (changed, no record, a record that cannot be read)
// stays the owner's, exactly as before (D-022).
//
// vsftpd paketinin kendi dosyası sahibin değişikliği değildir: paket
// yöneticisinin kaydıyla bayt bayt aynı olduğu kanıtlanan dosya, özgün hali bir
// kez yanında tutularak CelikPanel'in metniyle değiştirilir; kanıtlanamayan
// dosya eskisi gibi sahibindir.

// fileAccessFilePackage is the plan's state of a file proven to be the
// package's original (transport.FileAccessFilePackage); fileaccess.Classify
// never returns it.
const fileAccessFilePackage = fileaccess.ManagedState(transport.FileAccessFilePackage)

// fileAccessPackageOriginal reports whether content, the bytes read from path,
// are the installed package's untouched original, as the package manager
// recorded it; false also when that is not known. It only reads: dpkg-query or
// pacman, and pacman's local database entry.
func fileAccessPackageOriginal(ctx context.Context, path string, content []byte) bool {
	run := func(name string, args ...string) ([]byte, error) {
		return fileAccessRun(ctx, nil, name, args...)
	}
	return packageOriginal(run, fileAccessFamily(), path, content)
}

// planPackageFileWrite is planFileWrite for a file the vsftpd package ships:
// a file that is not CelikPanel's but is proven to be the package's original
// is planned as one CelikPanel may replace (state fileAccessFilePackage, the
// write marked packageOriginal: applyFileAccessFTP keeps the original beside
// it first). Every other file is planned exactly as planFileWrite plans it;
// an owner's file stays out of the plan.
func planPackageFileWrite(ctx context.Context, path, content string, mode os.FileMode) (*fileAccessFileWrite, fileaccess.ManagedState, error) {
	before, exists, err := fileAccessReadFile(path)
	if err != nil {
		return nil, "", err
	}
	write, state := planFileWriteOver(path, content, mode, before, exists)
	if state != fileaccess.FileOwner || !fileAccessPackageOriginal(ctx, path, before) {
		return write, state, nil
	}
	return &fileAccessFileWrite{path: path, content: content, mode: mode, before: before, existed: true, packageOriginal: true}, fileAccessFilePackage, nil
}

// keepFileAccessPackageOriginal keeps the package's original bytes beside
// path once, through the file-access seams (keepPackageOriginalCopy). held:
// the copy holds these bytes; false when a file of that name with other
// content was already there and was left as it is.
func keepFileAccessPackageOriginal(path string, content []byte, mode os.FileMode) (held bool, err error) {
	read := func(name string) ([]byte, error) {
		existing, exists, err := fileAccessReadFile(name)
		if err == nil && !exists {
			return nil, os.ErrNotExist
		}
		return existing, err
	}
	return keepPackageOriginalCopy(path, content, mode, read, fileAccessWriteFile)
}

// vsftpdPackageOriginalKeptNote is the journal line when the package's file
// is about to be replaced; held is keepFileAccessPackageOriginal's answer.
func vsftpdPackageOriginalKeptNote(path string, held bool) string {
	if !held {
		return fmt.Sprintf("CelikPanel's text replaces the vsftpd package's own %s (proved by the package manager's record); "+
			"a file named %s%s was already there and was left as it is, so it does not hold the file replaced", path, path, opendkimPackageOriginalSuffix)
	}
	return fmt.Sprintf("CelikPanel's text replaces the vsftpd package's own %s (proved by the package manager's record); the package's file is kept in %s%s",
		path, path, opendkimPackageOriginalSuffix)
}

// vsftpdPackageOriginalNotKeptNote is the refusal when the copy could not be
// kept: the file is not changed.
func vsftpdPackageOriginalNotKeptNote(path string, err error) string {
	return fmt.Sprintf("CelikPanel could not keep the vsftpd package's own %s beside it as %s%s (%v), so it was not changed",
		path, path, opendkimPackageOriginalSuffix, err)
}

// fileAccessFTPConfig is what the FTP card is told about vsftpd.conf (read
// only): absent, managed, owner, unreadable, or package when the file is the
// package's proven original (the next change of file access replaces it).
func fileAccessFTPConfig(ctx context.Context) string {
	before, exists, err := fileAccessReadFile(fileaccess.VsftpdConfPath)
	if err != nil {
		return transport.FileAccessFileUnreadable
	}
	state, _ := fileaccess.Classify(before, exists)
	if state == fileaccess.FileOwner && fileAccessPackageOriginal(ctx, fileaccess.VsftpdConfPath, before) {
		return transport.FileAccessFilePackage
	}
	return string(state)
}
