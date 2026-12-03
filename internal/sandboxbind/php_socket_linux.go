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
// round, N-B1, 3 Dec 2026). systemd makes the service's runtime folder
// /run/celikphp/<id>/fpm (RuntimeDirectory=celikphp/<id>/fpm) and gives that
// innermost folder alone to the unit's account; the folders above it it makes
// root's (0755). The FPM master binds fpm/php.sock. Until the root step below
// runs, the site's own PHP code can rename that entry and put a link to
// another pool's socket in its place, so nothing outside the step ever uses
// it: the web server, the panel's record and every root reader name
// /run/celikphp/<id>/php.sock, a name in root's folder that only the step
// makes. Right after the master signals that it is ready, the unit's root step
//
//	ExecStartPost=+/usr/lib/celikpanel-sandbox/sandbox-site-helper php-socket-lock --site=<id>
//
// works by descriptors and *at calls, never following a link:
//  1. /run/celikphp/<id> must be root's and writable by nobody else (systemd
//     makes it so; whatever made it, anything else is refused, and nothing in
//     it is touched);
//  2. a published php.sock left there (only root can have put it there) is
//     removed first, whatever it is, so a refused start leaves no path for
//     the web server at all;
//  3. fpm (the account's, or already root's 0711) is given to root FIRST,
//     0711, so that the account cannot change what is in it between the
//     check and the publication. That is all the lock is relied on for (R3a
//     third fix round, MINOR-1): systemd may give fpm back to the account
//     when a later control process of the unit starts (a reload), so nothing
//     assumes the folder stays root's afterwards. What the boundary rests on
//     is the published name in root's folder: it is the socket checked here
//     (same device and inode), and the account can neither rename nor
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
// web server then gets "no such file", never another socket); systemd removes
// fpm itself. A reload passes the master's listening socket to the
// re-executed master: nothing is bound again and the published name stays the
// same socket.
//
// Sitenin kendi PHP hizmetinin soketi: ana süreç hesabın klasöründe dinler;
// root klasörü kilitleyip denetledikten sonra soketi kendi klasöründe yayımlar.
// Web sunucusu yalnız yayımlanan adı kullanır.

// PHPSocketName is the socket's name in the account's runtime folder and the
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
// an entry of the account's own runtime folder fpm (what the site's own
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
	// 3. The account's runtime folder, locked first: from here on the
	// account cannot change an entry.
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

// Unpublish is the unit's ExecStopPost=+ step for site siteID: it removes the
// published name from the site's root-owned folder. A folder that is missing,
// a link or not root's alone is left as it is (nothing in it was published by
// this step). It says what it did.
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
		return site + "/" + PHPSocketName + " was removed; the web server reaches no PHP of this site until the service has started and been checked again", nil
	}
	return site + "/" + PHPSocketName + " was not there", nil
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
	action := "Until it starts, the web server answers this site's PHP pages with an error and reaches no other site's PHP. The server's administrator presses Apply beside the site's PHP version in the panel, or runs on the server systemctl reset-failed " + unit + " and then systemctl restart " + unit + "; the socket is checked again before it is published, and the panel's line about it goes away at its next reading."
	turkish := unit + " soketi denetlenip güvenle yayımlanamadığı için durduruldu (nedeni yukarıdaki satırda); içindeki hiçbir şey izlenmedi ve hiçbir soket yayımlanmadı. Başlayana kadar web sunucusu bu sitenin PHP sayfalarına hata verir ve başka hiçbir sitenin PHP'sine ulaşmaz. Sunucu yöneticisi panelde sitenin PHP sürümünün yanındaki Uygula'ya basar ya da sunucuda önce systemctl reset-failed " + unit + ", sonra systemctl restart " + unit + " çalıştırır; soket yayımlanmadan önce yeniden denetlenir ve paneldeki satır bir sonraki okumada kalkar."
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
