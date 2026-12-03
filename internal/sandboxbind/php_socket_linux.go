//go:build linux

package sandboxbind

import (
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"strconv"
	"strings"
	"time"

	"golang.org/x/sys/unix"

	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/sitesandbox"
)

// The socket of a site's own PHP service (R3a fix round, A-B1; second fix
// round, N-B1, 3 Dec 2026; alpha.157 seventh fix round, 4 Dec 2026). The
// unit's root prepare step (Prepare, below) makes /run/celikphp/<id> root's
// (0755) and in it the listening folder fpm, empty, given to the unit's
// account (0711); systemd makes, owns and gives back nothing there (the unit
// has no RuntimeDirectory=; its one writable path is the whole site folder,
// one mount, so every step's link stays inside one file system). The FPM
// master binds fpm/php.sock. Until the root step below runs, the site's own
// PHP code can rename that entry and put a link to another pool's socket in
// its place, so nothing outside the step ever uses it: the web server, the
// panel's record and every root reader name /run/celikphp/<id>/php.sock, a
// name in root's folder that only the step makes. Right after the master
// signals that it is ready, the unit's root step
//
//	ExecStartPost=+/usr/lib/celikpanel-sandbox/sandbox-site-helper php-socket-lock --site=<id>
//
// works by descriptors and *at calls, never following a link:
//  1. /run/celikphp/<id> must be root's and writable by nobody else (the
//     prepare step makes it so; whatever made it, anything else is refused,
//     and nothing in it is touched);
//  2. a published php.sock left there (only root can have put it there) is
//     removed first, whatever it is, so a refused start leaves no path for
//     the web server at all;
//  3. fpm (the account's, or already root's 0711) is given to root FIRST,
//     0711, so that the account cannot change what is in it between the
//     check and the publication. It stays root's 0711 from here until the
//     next start's prepare step gives it to the account again: a reload
//     runs no step and changes no owner. What the boundary rests on is
//     still the published name in root's folder: it is the socket checked
//     here (same device and inode), and the account can neither rename nor
//     replace it;
//  4. it must hold exactly one entry, php.sock, a socket (not a link) owned by
//     the unit's account; root connects to it through the locked folder's
//     descriptor and reads from the kernel who listens there (SO_PEERCRED):
//     the service's main process, as the unit's account; nothing is sent;
//  5. only then is that entry published: a hard link of the same socket as
//     /run/celikphp/<id>/php.sock (linkat, no link followed), and the name is
//     read back (fstatat) to be the same device and inode.
//
// Anything else fails the step with one fixed reason line, so the start fails
// and nothing is published. The unit's
//
//	ExecStopPost=+/usr/lib/celikpanel-sandbox/sandbox-site-helper php-socket-unpublish --site=<id>
//
// removes the published name at every stop, restart and refused start (the
// web server then gets "no such file", never another socket), then the
// master's socket in fpm and fpm itself when it is empty. A reload passes the
// master's listening socket to the re-executed master: nothing is bound again
// and the published name stays the same socket.
//
// Sitenin kendi PHP hizmetinin soketi: ana süreç hesabın klasöründe dinler;
// root klasörü kilitleyip denetledikten sonra soketi kendi klasöründe yayımlar.
// Web sunucusu yalnız yayımlanan adı kullanır.

// PHPSocketName is the socket's name in the account's listening folder and the
// published name in root's folder (services.PerSitePHPSocketPath).
const PHPSocketName = "php.sock"

// PHPSocketLock is the step with everything it reads on the host.
type PHPSocketLock struct {
	// Root is the services' runtime root (services.PerSitePHPSocketRoot).
	Root string
	// RootUID and RootGID own the locked folder (0 and 0 in production).
	RootUID, RootGID uint32
	// Service reads the unit's account and its main process from systemd.
	Service func(unit string) (user string, mainPID int, err error)
	// LookupUser resolves the account.
	LookupUser func(name string) (Account, error)
}

// PHPSocketRefusal is why the step refused (one fixed reason line).
// InAccountFolder (R3a third fix round, S3) says that what was refused is
// an entry of the account's own listening folder fpm (what the site's own
// PHP code can have put there before the lock); every other refusal is
// about a folder only root changes.
type PHPSocketRefusal struct {
	Reason          string
	InAccountFolder bool
}

func (r *PHPSocketRefusal) Error() string { return r.Reason }

func socketRefused(format string, args ...any) error {
	return &PHPSocketRefusal{Reason: fmt.Sprintf(format, args...)}
}

// entryRefused is a refusal of what the account's own folder holds.
func entryRefused(format string, args ...any) error {
	return &PHPSocketRefusal{Reason: fmt.Sprintf(format, args...), InAccountFolder: true}
}

// phpSocketFolderMode is the locked folder's mode: the web server's account
// passes through to the socket, nobody lists or changes the folder.
const phpSocketFolderMode = 0o711

// Lock is the step for site siteID.
func (l PHPSocketLock) Lock(siteID int) error {
	if siteID < 1 {
		return errors.New("a positive site number is required")
	}
	unit := services.PerSitePHPUnit(siteID)
	name, mainPID, err := l.Service(unit)
	if err != nil {
		return fmt.Errorf("the settings of %s could not be read: %v", unit, err)
	}
	if !userName.MatchString(name) || name == "root" || mainPID < 2 {
		// R3a fourth fix round (minor 2): not a refusal of what a folder
		// holds, so not the refusal's exit status: the step could not check,
		// and the start reads as an ordinary failed start (its journal says
		// why).
		return fmt.Errorf("%s names no site account or has no main process", unit)
	}
	account, err := l.LookupUser(name)
	if err != nil {
		return fmt.Errorf("the site's account %s could not be found: %v", name, err)
	}
	uid := account.UID

	rootFD, err := unix.Open(l.Root, unix.O_RDONLY|unix.O_DIRECTORY|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
	if err != nil {
		return phpSocketFolderOpenFailed(l.Root, err)
	}
	defer unix.Close(rootFD)
	var st unix.Stat_t
	if err := unix.Fstat(rootFD, &st); err != nil {
		return err
	}
	if st.Uid != l.RootUID || st.Mode&0o022 != 0 {
		return socketRefused("%s does not belong to root alone", l.Root)
	}
	// 1. The site's folder: root's, writable by nobody else (N-B1).
	dir := strconv.Itoa(siteID)
	site := l.Root + "/" + dir
	siteFD, err := unix.Openat(rootFD, dir, unix.O_RDONLY|unix.O_DIRECTORY|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
	if err != nil {
		return phpSocketFolderOpenFailed(site, err)
	}
	defer unix.Close(siteFD)
	if err := unix.Fstat(siteFD, &st); err != nil {
		return err
	}
	if st.Uid != l.RootUID || st.Mode&0o022 != 0 {
		return socketRefused("%s does not belong to root alone", site)
	}
	// 2. Nothing stays published while this start is checked.
	if _, err := removePublishedPHPSocket(siteFD, site); err != nil {
		return err
	}
	// 3. The account's listening folder, locked first: from here on the
	// account cannot change an entry, and the folder stays root's until the
	// next start's prepare step (no reload gives it back).
	folder := site + "/" + sitesandbox.PHPListenFolder
	fd, err := unix.Openat(siteFD, sitesandbox.PHPListenFolder, unix.O_RDONLY|unix.O_DIRECTORY|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
	if err != nil {
		return phpSocketFolderOpenFailed(folder, err)
	}
	defer unix.Close(fd)
	if err := unix.Fstat(fd, &st); err != nil {
		return err
	}
	if st.Uid != uid && !(st.Uid == l.RootUID && st.Mode&0o7777 == phpSocketFolderMode) {
		return socketRefused("%s belongs neither to the service's account nor to root", folder)
	}
	if err := unix.Fchown(fd, int(l.RootUID), int(l.RootGID)); err != nil {
		return fmt.Errorf("give %s to root: %v", folder, err)
	}
	if err := unix.Fchmod(fd, phpSocketFolderMode); err != nil {
		return fmt.Errorf("set the mode of %s: %v", folder, err)
	}
	// 4. Exactly the master's own socket.
	names, err := readDirNames(fd)
	if err != nil {
		return fmt.Errorf("list %s: %v", folder, err)
	}
	if len(names) != 1 || names[0] != PHPSocketName {
		return entryRefused("%s holds %d entries, not only %s", folder, len(names), PHPSocketName)
	}
	var verified unix.Stat_t
	if err := unix.Fstatat(fd, PHPSocketName, &verified, unix.AT_SYMLINK_NOFOLLOW); err != nil {
		return err
	}
	if verified.Mode&unix.S_IFMT != unix.S_IFSOCK {
		return entryRefused("%s/%s is not a socket", folder, PHPSocketName)
	}
	if verified.Uid != uid {
		return entryRefused("%s/%s does not belong to the service's account", folder, PHPSocketName)
	}
	pid, peerUID, err := listenerOf("/proc/self/fd/" + strconv.Itoa(fd) + "/" + PHPSocketName)
	if err != nil {
		return entryRefused("%s/%s accepts no connection (%v)", folder, PHPSocketName, err)
	}
	if pid != mainPID || peerUID != uid {
		return entryRefused("%s/%s is not the socket of the service's main process", folder, PHPSocketName)
	}
	// 5. Published: the same socket, by a hard link in root's folder.
	if err := unix.Linkat(fd, PHPSocketName, siteFD, PHPSocketName, 0); err != nil {
		return fmt.Errorf("publish %s/%s: %v", site, PHPSocketName, err)
	}
	var published unix.Stat_t
	if err := unix.Fstatat(siteFD, PHPSocketName, &published, unix.AT_SYMLINK_NOFOLLOW); err != nil || published.Dev != verified.Dev || published.Ino != verified.Ino {
		_, _ = removePublishedPHPSocket(siteFD, site)
		return socketRefused("%s/%s is not the checked socket after its publication", site, PHPSocketName)
	}
	return nil
}

// phpSocketFolderOpenFailed is why opening one of the folders the step checks
// (root's folder, the site's folder, the listening folder) failed (R3a fifth
// fix round, minor 6). Only a link (ELOOP: they are opened with O_NOFOLLOW) or
// something that is not a folder (ENOTDIR) in its place is a refusal of what
// the place holds (the refusal's exit status); every other error, a folder
// that is missing among them, is an ordinary failed start whose journal line
// says why, never "something CelikPanel did not put there".
func phpSocketFolderOpenFailed(path string, err error) error {
	if errors.Is(err, unix.ELOOP) || errors.Is(err, unix.ENOTDIR) {
		return socketRefused("%s is not a folder (a link or another kind of file: %v)", path, err)
	}
	return fmt.Errorf("open the folder %s: %v", path, err)
}

// removePublishedPHPSocket removes the published name in a site's root-owned
// folder (by its descriptor; a link is removed, never followed), whatever it
// is; absent is fine. It says whether there was one.
func removePublishedPHPSocket(siteFD int, site string) (bool, error) {
	err := unix.Unlinkat(siteFD, PHPSocketName, 0)
	if errors.Is(err, unix.EISDIR) || errors.Is(err, unix.EPERM) {
		// A folder of that name: only an empty one is removed.
		err = unix.Unlinkat(siteFD, PHPSocketName, unix.AT_REMOVEDIR)
	}
	switch {
	case err == nil:
		return true, nil
	case errors.Is(err, unix.ENOENT):
		return false, nil
	}
	return false, fmt.Errorf("remove %s/%s: %v", site, PHPSocketName, err)
}

// The prepare step (alpha.157 seventh fix round, 4 Dec 2026). The lab found
// that with RuntimeDirectory= systemd binds the account's folder as a mount of
// its own in every step's mount namespace, so the lock's hard link into the
// folder above it failed ("invalid cross-device link"), and that a reload gave
// the folder back to the account and dropped the socket's ACL. The unit no
// longer asks systemd for a runtime folder: it names the whole site folder
// writable (ReadWritePaths=-/run/celikphp/<id>, one mount) and its root step
//
//	ExecStartPre=+/usr/lib/celikpanel-sandbox/sandbox-site-helper php-socket-prepare --site=<id>
//
// makes, before the master starts, by descriptors and *at calls, never
// following a link:
//  1. /run/celikphp (made root's 0755 if missing): a folder, root's, writable
//     by nobody else, or the step refuses and touches nothing;
//  2. /run/celikphp/<id> (made the same way), with the same checks;
//  3. a published php.sock left there is removed;
//  4. fpm: made if missing; if there, a folder (not a link) of root or of the
//     unit's account, taken by root first (0700), and emptied: what an earlier
//     start left (its socket) and anything the account's own programs put
//     there while the folder was theirs (files and links are removed, never
//     followed; a folder inside it only within phpSocketPrepareDepth levels
//     and phpSocketPrepareEntries entries, else the step refuses and names it);
//  5. fpm given to the unit's account and its group, 0711: the master binds
//     its socket there; the lock takes the folder back after the master is
//     ready.
//
// Run twice, the step changes nothing but the folder's owner back to the
// account. It never touches another site's folder.
//
// Hazırlık adımı: ana süreç başlamadan önce root, sitenin soket klasörlerini
// bağlantı izlemeden yapar, hesabın klasörünü boşaltır ve hesaba verir.

// phpSocketPrepareDepth and phpSocketPrepareEntries bound what the prepare
// step removes of a folder found inside fpm: at most this many levels of
// folders and this many entries in them, together. Past either, the step
// removes nothing of that folder and refuses; the administrator removes it.
const (
	phpSocketPrepareDepth   = 4
	phpSocketPrepareEntries = 256
)

// phpSocketRootFolderMode is the mode of /run/celikphp and /run/celikphp/<id>
// when the prepare step makes them.
const phpSocketRootFolderMode = 0o755

// errPastPrepareBound is a folder inside fpm deeper or larger than the bound.
var errPastPrepareBound = errors.New("past the bound")

// Prepare is the prepare step for site siteID (the unit's ExecStartPre=+).
// There is no main process yet: only the unit's account is read.
func (l PHPSocketLock) Prepare(siteID int) error {
	if siteID < 1 {
		return errors.New("a positive site number is required")
	}
	unit := services.PerSitePHPUnit(siteID)
	name, _, err := l.Service(unit)
	if err != nil {
		return fmt.Errorf("the settings of %s could not be read: %v", unit, err)
	}
	if !userName.MatchString(name) || name == "root" {
		return fmt.Errorf("%s names no site account", unit)
	}
	account, err := l.LookupUser(name)
	if err != nil {
		return fmt.Errorf("the site's account %s could not be found: %v", name, err)
	}
	// 1. Root's folder of every site's socket folder.
	rootFD, err := l.openOrMakeRootsFolder(unix.AT_FDCWD, l.Root, l.Root)
	if err != nil {
		return err
	}
	defer unix.Close(rootFD)
	// 2. The site's folder.
	dir := strconv.Itoa(siteID)
	site := l.Root + "/" + dir
	siteFD, err := l.openOrMakeRootsFolder(rootFD, dir, site)
	if err != nil {
		return err
	}
	defer unix.Close(siteFD)
	// 3. Nothing stays published from an earlier start.
	if _, err := removePublishedPHPSocket(siteFD, site); err != nil {
		return err
	}
	// 4. The listening folder: made, or taken by root and emptied.
	folder := site + "/" + sitesandbox.PHPListenFolder
	flags := unix.O_RDONLY | unix.O_DIRECTORY | unix.O_NOFOLLOW | unix.O_CLOEXEC
	fd, err := unix.Openat(siteFD, sitesandbox.PHPListenFolder, flags, 0)
	if errors.Is(err, unix.ENOENT) {
		if err := unix.Mkdirat(siteFD, sitesandbox.PHPListenFolder, 0o700); err != nil && !errors.Is(err, unix.EEXIST) {
			return fmt.Errorf("make the folder %s: %v", folder, err)
		}
		fd, err = unix.Openat(siteFD, sitesandbox.PHPListenFolder, flags, 0)
	}
	if err != nil {
		return phpSocketFolderOpenFailed(folder, err)
	}
	defer unix.Close(fd)
	var st unix.Stat_t
	if err := unix.Fstat(fd, &st); err != nil {
		return err
	}
	if st.Uid != l.RootUID && st.Uid != account.UID {
		return socketRefused("%s belongs neither to the service's account nor to root", folder)
	}
	if err := unix.Fchown(fd, int(l.RootUID), int(l.RootGID)); err != nil {
		return fmt.Errorf("give %s to root: %v", folder, err)
	}
	if err := unix.Fchmod(fd, 0o700); err != nil {
		return fmt.Errorf("set the mode of %s: %v", folder, err)
	}
	if err := emptyPHPListenFolder(fd, folder); err != nil {
		return err
	}
	// 5. The account's, for the master's socket.
	if err := unix.Fchown(fd, int(account.UID), int(account.GID)); err != nil {
		return fmt.Errorf("give %s to the service's account: %v", folder, err)
	}
	if err := unix.Fchmod(fd, phpSocketFolderMode); err != nil {
		return fmt.Errorf("set the mode of %s: %v", folder, err)
	}
	return nil
}

// openOrMakeRootsFolder opens the folder name under dirFD (path is how it is
// named in a reason), making it root's 0755 when it is missing. It must be a
// folder (a link or another file is a refusal), root's and writable by nobody
// else; otherwise it is refused and nothing in it is touched.
func (l PHPSocketLock) openOrMakeRootsFolder(dirFD int, name, path string) (int, error) {
	flags := unix.O_RDONLY | unix.O_DIRECTORY | unix.O_NOFOLLOW | unix.O_CLOEXEC
	fd, err := unix.Openat(dirFD, name, flags, 0)
	made := false
	if errors.Is(err, unix.ENOENT) {
		if err := unix.Mkdirat(dirFD, name, phpSocketRootFolderMode); err != nil && !errors.Is(err, unix.EEXIST) {
			return -1, fmt.Errorf("make the folder %s: %v", path, err)
		}
		made = true
		fd, err = unix.Openat(dirFD, name, flags, 0)
	}
	if err != nil {
		return -1, phpSocketFolderOpenFailed(path, err)
	}
	var st unix.Stat_t
	if err := unix.Fstat(fd, &st); err != nil {
		unix.Close(fd)
		return -1, err
	}
	if st.Uid != l.RootUID || st.Mode&0o022 != 0 {
		unix.Close(fd)
		return -1, socketRefused("%s does not belong to root alone", path)
	}
	if made {
		// The mode is set, never left to the umask.
		if err := unix.Fchown(fd, int(l.RootUID), int(l.RootGID)); err != nil {
			unix.Close(fd)
			return -1, fmt.Errorf("give %s to root: %v", path, err)
		}
		if err := unix.Fchmod(fd, phpSocketRootFolderMode); err != nil {
			unix.Close(fd)
			return -1, fmt.Errorf("set the mode of %s: %v", path, err)
		}
	}
	return fd, nil
}

// emptyPHPListenFolder removes everything in the listening folder (fd, root's
// by now) by descriptor: files, sockets and links are unlinked, never
// followed; a folder is first measured within the bound, then removed.
func emptyPHPListenFolder(fd int, folder string) error {
	names, err := readDirNames(fd)
	if err != nil {
		return fmt.Errorf("list %s: %v", folder, err)
	}
	for _, name := range names {
		// The name is the site's code's choice: it is quoted in every line.
		path := folder + "/" + name
		var st unix.Stat_t
		if err := unix.Fstatat(fd, name, &st, unix.AT_SYMLINK_NOFOLLOW); err != nil {
			if errors.Is(err, unix.ENOENT) {
				continue
			}
			return fmt.Errorf("read %q: %v", path, err)
		}
		if st.Mode&unix.S_IFMT != unix.S_IFDIR {
			if err := unix.Unlinkat(fd, name, 0); err != nil && !errors.Is(err, unix.ENOENT) {
				return fmt.Errorf("remove %q: %v", path, err)
			}
			continue
		}
		for _, remove := range []bool{false, true} {
			entries := 0
			err := walkPHPListenSubfolder(fd, name, 1, &entries, remove)
			if errors.Is(err, errPastPrepareBound) {
				return entryRefused("the folder %q holds folders more than %d levels deep or more than %d entries, so it was not removed; the server's administrator removes that folder on the server (rm -r) before the next start",
					path, phpSocketPrepareDepth, phpSocketPrepareEntries)
			}
			if err != nil {
				return fmt.Errorf("remove the folder %q: %v", path, err)
			}
		}
	}
	return nil
}

// walkPHPListenSubfolder walks the folder name under parentFD (at depth, 1 for
// a folder in fpm) by descriptors, never following a link, counting its
// entries; with remove it unlinks them and then the folder. Past the bound it
// stops with errPastPrepareBound.
func walkPHPListenSubfolder(parentFD int, name string, depth int, entries *int, remove bool) error {
	if depth > phpSocketPrepareDepth {
		return errPastPrepareBound
	}
	fd, err := unix.Openat(parentFD, name, unix.O_RDONLY|unix.O_DIRECTORY|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
	if err != nil {
		if remove && (errors.Is(err, unix.ELOOP) || errors.Is(err, unix.ENOTDIR)) {
			// Changed into something else meanwhile: the name itself goes.
			if err := unix.Unlinkat(parentFD, name, 0); err != nil && !errors.Is(err, unix.ENOENT) {
				return err
			}
			return nil
		}
		if errors.Is(err, unix.ENOENT) {
			return nil
		}
		return err
	}
	defer unix.Close(fd)
	names, err := readDirNames(fd)
	if err != nil {
		return err
	}
	for _, child := range names {
		*entries++
		if *entries > phpSocketPrepareEntries {
			return errPastPrepareBound
		}
		var st unix.Stat_t
		if err := unix.Fstatat(fd, child, &st, unix.AT_SYMLINK_NOFOLLOW); err != nil {
			if errors.Is(err, unix.ENOENT) {
				continue
			}
			return err
		}
		if st.Mode&unix.S_IFMT == unix.S_IFDIR {
			if err := walkPHPListenSubfolder(fd, child, depth+1, entries, remove); err != nil {
				return err
			}
			continue
		}
		if remove {
			if err := unix.Unlinkat(fd, child, 0); err != nil && !errors.Is(err, unix.ENOENT) {
				return err
			}
		}
	}
	if remove {
		if err := unix.Unlinkat(parentFD, name, unix.AT_REMOVEDIR); err != nil && !errors.Is(err, unix.ENOENT) {
			return err
		}
	}
	return nil
}

// clearPHPListenFolder is the unpublish step's second part: the master's
// socket in fpm (whatever it is, never followed) and then fpm itself when it
// is empty. Anything else is left for the next start's prepare step. It
// says what it did.
func clearPHPListenFolder(siteFD int, site string) string {
	folder := site + "/" + sitesandbox.PHPListenFolder
	fd, err := unix.Openat(siteFD, sitesandbox.PHPListenFolder, unix.O_RDONLY|unix.O_DIRECTORY|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
	switch {
	case errors.Is(err, unix.ENOENT):
		return folder + " is not there"
	case err != nil:
		return folder + " is not a folder; it is left for the next start's prepare step"
	}
	err = unix.Unlinkat(fd, PHPSocketName, 0)
	if errors.Is(err, unix.EISDIR) || errors.Is(err, unix.EPERM) {
		err = unix.Unlinkat(fd, PHPSocketName, unix.AT_REMOVEDIR)
	}
	unix.Close(fd)
	socket := folder + "/" + PHPSocketName + " was removed"
	switch {
	case errors.Is(err, unix.ENOENT):
		socket = folder + "/" + PHPSocketName + " was not there"
	case err != nil:
		return folder + "/" + PHPSocketName + " could not be removed (" + err.Error() + "); it is left for the next start's prepare step"
	}
	if err := unix.Unlinkat(siteFD, sitesandbox.PHPListenFolder, unix.AT_REMOVEDIR); err != nil {
		if errors.Is(err, unix.ENOENT) {
			return socket
		}
		return socket + "; " + folder + " holds other entries; they and the folder are left for the next start's prepare step"
	}
	return socket + "; the empty folder " + folder + " was removed"
}

// Unpublish is the unit's ExecStopPost=+ step for site siteID: it removes the
// published name from the site's root-owned folder, then (alpha.157 seventh
// fix round: systemd no longer removes it) the master's socket in fpm and fpm
// itself when it is empty. A folder that is missing, a link or not root's
// alone is left as it is (nothing in it was published by this step). It says
// what it did.
func (l PHPSocketLock) Unpublish(siteID int) (string, error) {
	if siteID < 1 {
		return "", errors.New("a positive site number is required")
	}
	site := l.Root + "/" + strconv.Itoa(siteID)
	rootFD, err := unix.Open(l.Root, unix.O_RDONLY|unix.O_DIRECTORY|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
	if errors.Is(err, unix.ENOENT) {
		return l.Root + " is not there; nothing was published", nil
	}
	if err != nil {
		return l.Root + " is not a folder; it was left as it is", nil
	}
	defer unix.Close(rootFD)
	siteFD, err := unix.Openat(rootFD, strconv.Itoa(siteID), unix.O_RDONLY|unix.O_DIRECTORY|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
	if errors.Is(err, unix.ENOENT) {
		return site + " is not there; nothing was published", nil
	}
	if err != nil {
		return site + " is not a folder; it was left as it is", nil
	}
	defer unix.Close(siteFD)
	var st unix.Stat_t
	if err := unix.Fstat(siteFD, &st); err != nil {
		return "", err
	}
	if st.Uid != l.RootUID || st.Mode&0o022 != 0 {
		return site + " does not belong to root alone; nothing in it was removed", nil
	}
	removed, err := removePublishedPHPSocket(siteFD, site)
	switch {
	case err != nil:
		return "", err
	case removed:
		return site + "/" + PHPSocketName + " was removed; the web server reaches no PHP of this site until the service has started and been checked again; " + clearPHPListenFolder(siteFD, site), nil
	}
	return site + "/" + PHPSocketName + " was not there; " + clearPHPListenFolder(siteFD, site), nil
}

// readDirNames lists a folder by its descriptor (a duplicate: the caller's
// stays open).
func readDirNames(fd int) ([]string, error) {
	dup, err := unix.Dup(fd)
	if err != nil {
		return nil, err
	}
	f := os.NewFile(uintptr(dup), "folder")
	defer f.Close()
	return f.Readdirnames(-1)
}

// listenerOf connects to a socket and reads, from the kernel, the process
// and account that listen on it. Nothing is sent.
func listenerOf(path string) (int, uint32, error) {
	conn, err := net.DialTimeout("unix", path, 3*time.Second)
	if err != nil {
		return 0, 0, err
	}
	defer conn.Close()
	raw, err := conn.(*net.UnixConn).SyscallConn()
	if err != nil {
		return 0, 0, err
	}
	var cred *unix.Ucred
	var credErr error
	if err := raw.Control(func(fd uintptr) {
		cred, credErr = unix.GetsockoptUcred(int(fd), unix.SOL_SOCKET, unix.SO_PEERCRED)
	}); err != nil {
		return 0, 0, err
	}
	if credErr != nil {
		return 0, 0, credErr
	}
	return int(cred.Pid), cred.Uid, nil
}

// CheckPHPSocket is every root reader's check before it connects to a site's
// own PHP socket (the Agent's ping, its state read), on the PUBLISHED path
// (N-B1): without following a link, the folder root/<id> is root's and
// writable by nobody else, and its php.sock is a socket (not a link) of the
// site's account uid. Only root can change an entry of that folder, so the
// path stays what was checked until root's own step changes it. A failed
// check is its own cause, never "not answering"; a socket not published yet
// (a start in progress, a refused step) is "missing".
func CheckPHPSocket(root string, siteID int, uid uint32) error {
	return checkPHPSocket(root, siteID, uid, 0)
}

func checkPHPSocket(root string, siteID int, uid, rootUID uint32) error {
	folder := root + "/" + strconv.Itoa(siteID)
	var st unix.Stat_t
	if err := unix.Lstat(root, &st); err != nil || st.Mode&unix.S_IFMT != unix.S_IFDIR || st.Uid != rootUID || st.Mode&0o022 != 0 {
		return socketRefused("%s is not root's own folder", root)
	}
	if err := unix.Lstat(folder, &st); err != nil {
		return socketRefused("%s is missing (%v)", folder, err)
	}
	if st.Mode&unix.S_IFMT != unix.S_IFDIR || st.Uid != rootUID || st.Mode&0o022 != 0 {
		return socketRefused("%s is not root's folder, writable by nobody else", folder)
	}
	if err := unix.Lstat(folder+"/"+PHPSocketName, &st); err != nil {
		return socketRefused("%s/%s is not published (%v)", folder, PHPSocketName, err)
	}
	if st.Mode&unix.S_IFMT != unix.S_IFSOCK || st.Uid != uid {
		return socketRefused("%s/%s is not a socket of the site's account", folder, PHPSocketName)
	}
	return nil
}

// AsPHPSocketRefusal returns the refusal inside err, if any.
func AsPHPSocketRefusal(err error) (*PHPSocketRefusal, bool) {
	var r *PHPSocketRefusal
	ok := errors.As(err, &r)
	return r, ok
}

// readServiceOf asks systemd for the unit's account and main process.
func readServiceOf(unit string) (string, int, error) {
	out, err := runClean(systemctlPath, "show", unit, "--property=User,MainPID")
	if err != nil {
		return "", 0, fmt.Errorf("systemctl show: %v", err)
	}
	props := sitesandbox.ParseShow(string(out))
	pid, err := strconv.Atoi(props["MainPID"])
	if err != nil {
		return "", 0, fmt.Errorf("MainPID %q", props["MainPID"])
	}
	return props["User"], pid, nil
}

// ProductionPHPSocketLock is the step as the units run it.
func ProductionPHPSocketLock() PHPSocketLock {
	return PHPSocketLock{Root: services.PerSitePHPSocketRoot, Service: readServiceOf, LookupUser: lookupAccount}
}

// phpSocketLockMain is "php-socket-lock --site=<id>".
func phpSocketLockMain(site string, stderr io.Writer) int {
	id, err := strconv.Atoi(site)
	if err != nil || id < 1 || strconv.Itoa(id) != site {
		fmt.Fprintln(stderr, "usage: sandbox-site-helper php-socket-lock --site=<site number>")
		return 2
	}
	if unix.Geteuid() != 0 {
		fmt.Fprintln(stderr, "celikpanel-sandbox: the helper runs as root")
		return 1
	}
	err = ProductionPHPSocketLock().Lock(id)
	if err == nil {
		return 0
	}
	unit := strings.TrimSuffix(services.PerSitePHPUnit(id), ".service")
	for _, line := range phpSocketLockLines(unit, err) {
		fmt.Fprintln(stderr, "celikpanel-sandbox: "+line)
	}
	return phpSocketLockStatus(err)
}

// phpSocketLockStatus is the step's exit status for its error (R3a third fix
// round, M6): a verified refusal has its own, so the Agent can tell it from a
// step that could not check. R3a fourth fix round (minor 2): a refusal is
// only ever about what the service's socket folder holds or about a folder
// only root changes (PHPSocketRefusal); every other failure, the unit's
// account or main process unread or unusable included, exits 1.
func phpSocketLockStatus(err error) int {
	var refusal *PHPSocketRefusal
	if errors.As(err, &refusal) {
		return PHPSocketRefusedStatus
	}
	return 1
}

// phpSocketLockLines are the step's lines in the service's journal when it
// refuses or fails (read by the server's administrator alone). R3a third fix
// round (S3): what is true in every case - the reason; who acts (the
// administrator); the press (Apply beside the site's PHP version, which
// clears a failed state and starts the service, or restarts a running one
// whose socket fails the check); on the server, systemctl reset-failed then
// restart (a plain restart is refused once the start limit is reached); the
// panel's line goes away at its next reading. Only a refusal of what the
// account's own folder holds names the site's own code; a folder only root
// changes says so instead.
func phpSocketLockLines(unit string, err error) []string {
	refusal, refused := AsPHPSocketRefusal(err)
	reason := fmt.Sprintf("%s was stopped because its socket could not be checked or published: %v. No socket was published.", unit, err)
	if refused {
		reason = unit + " was stopped because its socket could not be published safely: " + refusal.Reason + ". Nothing in it was followed, and no socket was published."
	}
	turkish := unit + " soketi denetlenip güvenle yayımlanamadığı için durduruldu (nedeni yukarıdaki satırda); içindeki hiçbir şey izlenmedi ve hiçbir soket yayımlanmadı. "
	return phpSocketStepLines(unit, reason, turkish, refusal, refused)
}

// phpSocketPrepareLines are the prepare step's lines in the service's journal
// when it refuses or fails (alpha.157 seventh fix round): the same who, press
// and commands as the lock's (phpSocketLockLines), with the prepare step's
// reason.
func phpSocketPrepareLines(unit string, err error) []string {
	refusal, refused := AsPHPSocketRefusal(err)
	reason := fmt.Sprintf("%s was not started because its socket folder could not be prepared: %v. No socket was published.", unit, err)
	if refused {
		reason = unit + " was not started because its socket folder could not be prepared safely: " + refusal.Reason + ". Nothing in it was followed, and no socket was published."
	}
	turkish := unit + " soket klasörü güvenle hazırlanamadığı için başlatılmadı (nedeni yukarıdaki satırda); içindeki hiçbir şey izlenmedi ve hiçbir soket yayımlanmadı. "
	return phpSocketStepLines(unit, reason, turkish, refusal, refused)
}

// phpSocketStepLines completes a socket step's lines: who acts, the press
// and the commands, in English and in Turkish (turkish is the Turkish line's
// beginning, the step's own reason).
func phpSocketStepLines(unit, reason, turkish string, refusal *PHPSocketRefusal, refused bool) []string {
	action := "Until it starts, the web server answers this site's PHP pages with an error and reaches no other site's PHP. The server's administrator presses Apply beside the site's PHP version in the panel, or runs on the server systemctl reset-failed " + unit + " and then systemctl restart " + unit + "; the socket is checked again before it is published, and the panel's line about it goes away at its next reading."
	turkish += "Başlayana kadar web sunucusu bu sitenin PHP sayfalarına hata verir ve başka hiçbir sitenin PHP'sine ulaşmaz. Sunucu yöneticisi panelde sitenin PHP sürümünün yanındaki Uygula'ya basar ya da sunucuda önce systemctl reset-failed " + unit + ", sonra systemctl restart " + unit + " çalıştırır; soket yayımlanmadan önce yeniden denetlenir ve paneldeki satır bir sonraki okumada kalkar."
	switch {
	case refused && refusal.InAccountFolder:
		action += " If this comes back, the site's own PHP code put something in the service's socket folder: look at the site's files before the next start."
		turkish += " Bu yine gelirse hizmetin soket klasörüne bir şey koyan sitenin kendi PHP kodudur: bir sonraki başlatmadan önce sitenin dosyalarına bakın."
	case refused:
		action += " The folder named here is root's, and only root changes it: if this comes back, the administrator finds what changed it on the server before the next start."
		turkish += " Burada adı geçen klasör root'undur ve onu yalnız root değiştirir: bu yine gelirse yönetici bir sonraki başlatmadan önce onu sunucuda neyin değiştirdiğini bulur."
	}
	return []string{reason, action, turkish}
}

// phpSocketPrepareMain is "php-socket-prepare --site=<id>" (the unit's
// ExecStartPre=+, alpha.157 seventh fix round). A refusal exits with the
// lock's refusal status, any other failure 1; either fails the start.
func phpSocketPrepareMain(site string, stderr io.Writer) int {
	id, err := strconv.Atoi(site)
	if err != nil || id < 1 || strconv.Itoa(id) != site {
		fmt.Fprintln(stderr, "usage: sandbox-site-helper php-socket-prepare --site=<site number>")
		return 2
	}
	if unix.Geteuid() != 0 {
		fmt.Fprintln(stderr, "celikpanel-sandbox: the helper runs as root")
		return 1
	}
	err = ProductionPHPSocketLock().Prepare(id)
	if err == nil {
		return 0
	}
	unit := strings.TrimSuffix(services.PerSitePHPUnit(id), ".service")
	for _, line := range phpSocketPrepareLines(unit, err) {
		fmt.Fprintln(stderr, "celikpanel-sandbox: "+line)
	}
	return phpSocketLockStatus(err)
}

// phpSocketUnpublishMain is "php-socket-unpublish --site=<id>" (the unit's
// ExecStopPost=+): it says what it did and always exits 0 for a valid site
// number (a stop is never held by it).
func phpSocketUnpublishMain(site string, stderr io.Writer) int {
	id, err := strconv.Atoi(site)
	if err != nil || id < 1 || strconv.Itoa(id) != site {
		fmt.Fprintln(stderr, "usage: sandbox-site-helper php-socket-unpublish --site=<site number>")
		return 2
	}
	if unix.Geteuid() != 0 {
		fmt.Fprintln(stderr, "celikpanel-sandbox: the helper runs as root; nothing was removed")
		return 0
	}
	said, err := ProductionPHPSocketLock().Unpublish(id)
	if err != nil {
		fmt.Fprintf(stderr, "celikpanel-sandbox: the published PHP socket of site %d could not be removed: %v. The next start of the service removes it before anything is published.\n", id, err)
		return 0
	}
	fmt.Fprintln(stderr, "celikpanel-sandbox: "+said+".")
	return 0
}
