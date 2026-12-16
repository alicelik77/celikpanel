package main

import (
	"bytes"
	"crypto/md5" //nolint:gosec // dpkg and pacman record configuration files by MD5; this only compares with it.
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"
)

// The package's own original is not the owner's text (16 Dec 2026, bag 1).
//
// A newly installed Debian 13 server (alpha.170) did not sign its mail. Its
// /etc/opendkim.conf was the opendkim package's untouched file (its MD5 was the
// one dpkg records for that conffile), yet openDKIMConfKind took every text that
// is not one of CelikPanel's for the server owner's, so the file was kept and
// Problems now said it "was changed by hand". With the package's file OpenDKIM
// listens on its own unix socket and has no key or signing table, while Postfix
// hands mail to inet:127.0.0.1:8891 with milter_default_action = accept: every
// outgoing message left unsigned.
//
// A file is the package's original only when the package manager's own record
// proves it, never by a list of texts kept here: dpkg's recorded conffile MD5
// for that exact path in the package that owns it, or pacman's recorded backup
// MD5 in its local database. The file is read once and those bytes are hashed
// and compared. A query that fails, no record, an obsolete or not yet installed
// conffile, a diverted path, a path two packages name, another package manager:
// "not known", which is treated as before (the file is kept and reported).
//
// Such a file is replaced by CelikPanel's text through the same checked path as
// an absent or earlier file. Before it is replaced, its bytes are kept once
// beside it (path + ".package-original", never overwritten), because getting a
// conffile back from the package is not one plain command on every system
// (dpkg restores a missing conffile only with --force-confmiss on a reinstall;
// pacman writes a .pacnew beside a changed backup file instead).
//
// Paketin kendi özgün dosyası sahibin değişikliği değildir: paket yöneticisinin
// kaydıyla bayt bayt aynı olduğu kanıtlanan opendkim.conf, yokmuş ya da önceki
// sürümün metniymiş gibi denetlenerek CelikPanel'in metniyle değiştirilir; özgün
// dosyanın bir kopyası bir kez yanında tutulur.

// opendkimPackageOriginalSuffix names the copy of the package's original kept
// beside the file before CelikPanel's text replaced it.
const opendkimPackageOriginalSuffix = ".package-original"

// opendkimPackageRecordRead reads a package manager's local record file
// (pacman's files list); a seam for tests.
var opendkimPackageRecordRead = secureReadConfig

// dpkgPackageName and pacmanPackageName are the package names a record is
// asked for; anything else is not known.
var (
	dpkgPackageName   = regexp.MustCompile(`^[a-z0-9][a-z0-9+.-]*(:[a-z0-9-]+)?$`)
	pacmanPackageName = regexp.MustCompile(`^[a-z0-9@_+][a-z0-9@._+-]*$`)
)

// openDKIMPackageOriginal reports whether content, the bytes read from
// layout.confPath, are byte-for-byte what the installed package that owns the
// path shipped, as the package manager recorded it. false also when that is not
// known.
func openDKIMPackageOriginal(run postconfRunner, layout opendkimLayout, content []byte) bool {
	return packageOriginal(run, layout.family, layout.confPath, content)
}

// packageOriginal is that proof for any one file (16 Dec 2026, beta bag: also
// vsftpd's own files, file_access_package.go): content, the bytes read from
// path, are byte-for-byte what the installed package that owns path shipped, as
// the package manager of family ("apt" or "pacman") recorded it. false also when
// that is not known.
func packageOriginal(run postconfRunner, family, path string, content []byte) bool {
	var recorded string
	var known bool
	switch family {
	case "apt":
		recorded, known = dpkgConffileRecord(run, path)
	case "pacman":
		recorded, known = pacmanBackupRecord(run, path)
	}
	if !known {
		return false
	}
	sum := md5.Sum(content) //nolint:gosec
	return hex.EncodeToString(sum[:]) == recorded
}

// dpkgConffileRecord asks dpkg which package owns path and the MD5 it recorded
// for it as a conffile.
func dpkgConffileRecord(run postconfRunner, path string) (string, bool) {
	out, err := run("dpkg-query", "-S", "--", path)
	if err != nil {
		return "", false
	}
	pkg, ok := dpkgSearchOwner(string(out), path)
	if !ok {
		return "", false
	}
	out, err = run("dpkg-query", "-W", "-f", "${Conffiles}\n", "--", pkg)
	if err != nil {
		return "", false
	}
	recorded, ok := conffileMD5From(string(out), path)
	if !ok || !isMD5Hex(recorded) {
		// "newconffile" (not installed yet) and every other form: not known.
		return "", false
	}
	return recorded, true
}

// dpkgSearchOwner reads `dpkg-query -S` for one path: exactly one line
// "<package>: <path>" naming one package. A diversion, several packages or
// several lines are not known.
func dpkgSearchOwner(out, path string) (string, bool) {
	owner, found := "", 0
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "diversion ") {
			return "", false
		}
		name, ok := strings.CutSuffix(line, ": "+path)
		if !ok {
			continue
		}
		found++
		owner = name
	}
	if found != 1 || !dpkgPackageName.MatchString(owner) {
		return "", false
	}
	return owner, true
}

// pacmanBackupRecord asks pacman which package owns path and reads the MD5 its
// local database recorded for it in the package's backup list. `pacman -Qii`
// prints only whether a backup file is modified, not the hash, so the record is
// read where pacman keeps it, the package's entry of the local database (the
// same entry archDovecotPackageDigest reads).
func pacmanBackupRecord(run postconfRunner, path string) (string, bool) {
	out, err := run("pacman", "-Qqo", "--", path)
	if err != nil {
		return "", false
	}
	names := strings.Fields(string(out))
	if len(names) != 1 || !pacmanPackageName.MatchString(names[0]) {
		return "", false
	}
	out, err = run("pacman", "-Q", "--", names[0])
	if err != nil {
		return "", false
	}
	dir, err := pacmanLocalPackageDir(names[0], out)
	if err != nil {
		return "", false
	}
	files, err := opendkimPackageRecordRead(dir + "/files")
	if err != nil {
		return "", false
	}
	return pacmanBackupMD5From(string(files), path)
}

// pacmanBackupMD5From reads one path's MD5 from the %BACKUP% section of a
// local database files list ("etc/opendkim/opendkim.conf\t<md5>").
func pacmanBackupMD5From(files, path string) (string, bool) {
	want := strings.TrimPrefix(path, "/")
	inBackup := false
	for _, line := range strings.Split(files, "\n") {
		line = strings.TrimRight(line, "\r")
		if strings.HasPrefix(line, "%") {
			inBackup = line == "%BACKUP%"
			continue
		}
		if !inBackup {
			continue
		}
		name, hash, ok := strings.Cut(line, "\t")
		if ok && name == want {
			if !isMD5Hex(hash) {
				return "", false
			}
			return hash, true
		}
	}
	return "", false
}

// isMD5Hex reports an MD5 written the way dpkg and pacman record it: 32
// lowercase hexadecimal characters.
func isMD5Hex(value string) bool {
	if len(value) != 2*md5.Size {
		return false
	}
	for _, r := range value {
		if (r < '0' || r > '9') && (r < 'a' || r > 'f') {
			return false
		}
	}
	return true
}

// keepOpenDKIMPackageOriginal keeps the package's original bytes beside the
// file before CelikPanel's text replaces it: once, never overwritten (a copy
// that is already there, whatever it holds, stays). held (correction round,
// review L1) says whether the copy beside the file holds these bytes: false
// when a file of that name with other content was already there.
func keepOpenDKIMPackageOriginal(path string, content []byte) (held bool, err error) {
	return keepPackageOriginalCopy(path, content, 0o644, opendkimConfRead, opendkimConfWrite)
}

// keepPackageOriginalCopy is that keeping for any one file, through the
// caller's own read (os.ErrNotExist when there is no file) and write: the
// bytes go to path + ".package-original" with mode only when no file of that
// name is there.
func keepPackageOriginalCopy(path string, content []byte, mode os.FileMode,
	read func(string) ([]byte, error), write func(string, []byte, os.FileMode) error) (held bool, err error) {
	copyPath := path + opendkimPackageOriginalSuffix
	existing, err := read(copyPath)
	if err == nil {
		return bytes.Equal(existing, content), nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return false, err
	}
	if err := write(copyPath, content, mode); err != nil {
		return false, err
	}
	return true, nil
}

// packageOriginalNote says what the package's own file in place means for
// mail, read as OpenDKIM reads it.
func packageOriginalNote(path string, content []byte) string {
	if serves, judged := ownerOpenDKIMConfServesPostfix(content); judged && !serves {
		return path + " is the opendkim package's own file: OpenDKIM does not listen with it where Postfix hands it mail, or has no key and signing table, " +
			"so outgoing mail leaves unsigned until CelikPanel's text is in place; the next panel start tries again"
	}
	return path + " is the opendkim package's own file and stays in use until CelikPanel's text is in place; the next panel start tries again"
}

// packageOriginalReplacedNote is the journal line after the package's file was
// replaced; held is keepOpenDKIMPackageOriginal's answer (review L1: a copy
// of that name that holds something else is not said to hold the package's
// file).
func packageOriginalReplacedNote(path string, held bool) string {
	if !held {
		return fmt.Sprintf("CelikPanel's text replaced the opendkim package's own %s (proved by the package manager's record); "+
			"a file named %s%s was already there and was left as it is, so it does not hold the file just replaced",
			path, path, opendkimPackageOriginalSuffix)
	}
	return fmt.Sprintf("CelikPanel's text replaced the opendkim package's own %s (proved by the package manager's record); the package's file is kept in %s%s",
		path, path, opendkimPackageOriginalSuffix)
}

// packageOriginalNotKeptNote is the refusal when the copy could not be kept.
func packageOriginalNotKeptNote(path string, err error) string {
	return fmt.Sprintf("CelikPanel could not keep the opendkim package's own %s beside it as %s%s (%v), so the file was not changed",
		path, path, opendkimPackageOriginalSuffix, err)
}
