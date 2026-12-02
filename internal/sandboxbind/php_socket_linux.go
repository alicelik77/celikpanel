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

// The socket folder of a site's own PHP service (R3a fix round, A-B1,
// 3 Dec 2026). systemd makes /run/celikphp/<id> for the service
// (RuntimeDirectory=) and gives it to the unit's account, whose FPM master
// binds php.sock in it. Left the account's, the site's own PHP code could
// replace php.sock with a link to another pool's socket: the web server and
// the Agent connect by the fixed path and follow links. So, right after the
// master signals that it is ready, the unit's root step
//
//	ExecStartPost=+/usr/lib/celikpanel-sandbox/sandbox-site-helper php-socket-lock --site=<id>
//
// gives the folder to root, and only then looks inside it, without following
// a link at any point (descriptors and *at calls): exactly one entry,
// php.sock, a socket (not a link) owned by the unit's account; root connects
// to it and reads from the kernel who listens there (SO_PEERCRED): it must be
// the service's main process, as the unit's account. It sends nothing.
// Anything else fails the step with one fixed reason line, so the start
// fails; nothing in the folder is followed or removed by root. The folder is
// given to root FIRST, so that nothing in it can change between the check and
// the lock: after that the account cannot create, rename or remove an entry
// there. Its master keeps the socket it already listens on (a reload passes it
// to the re-executed master; nothing is written in the folder), and a stop
// lets systemd remove the folder, which it makes anew, the account's, at the
// next start.
//
// Sitenin kendi PHP hizmetinin soket klasörü: ana süreç hazır olunca klasör
// root'a verilir, sonra bağlantı izlenmeden içi denetlenir.

// PHPSocketName is the one entry of a site's socket folder (the name in
// services.PerSitePHPSocketPath).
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
type PHPSocketRefusal struct{ Reason string }

func (r *PHPSocketRefusal) Error() string { return r.Reason }

func socketRefused(format string, args ...any) error {
	return &PHPSocketRefusal{Reason: fmt.Sprintf(format, args...)}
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
		return socketRefused("%s names no site account or has no main process", unit)
	}
	account, err := l.LookupUser(name)
	if err != nil {
		return fmt.Errorf("the site's account %s could not be found: %v", name, err)
	}
	uid := account.UID

	rootFD, err := unix.Open(l.Root, unix.O_RDONLY|unix.O_DIRECTORY|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
	if err != nil {
		return socketRefused("%s is not a folder (%v)", l.Root, err)
	}
	defer unix.Close(rootFD)
	var st unix.Stat_t
	if err := unix.Fstat(rootFD, &st); err != nil {
		return err
	}
	if st.Uid != l.RootUID || st.Mode&0o022 != 0 {
		return socketRefused("%s does not belong to root alone", l.Root)
	}
	dir := strconv.Itoa(siteID)
	folder := l.Root + "/" + dir
	fd, err := unix.Openat(rootFD, dir, unix.O_RDONLY|unix.O_DIRECTORY|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
	if err != nil {
		return socketRefused("%s is not a folder (a link or missing: %v)", folder, err)
	}
	defer unix.Close(fd)
	if err := unix.Fstat(fd, &st); err != nil {
		return err
	}
	if st.Uid != uid && !(st.Uid == l.RootUID && st.Mode&0o7777 == phpSocketFolderMode) {
		return socketRefused("%s belongs neither to the service's account nor to root", folder)
	}
	// The lock first: from here on the account cannot change an entry.
	if err := unix.Fchown(fd, int(l.RootUID), int(l.RootGID)); err != nil {
		return fmt.Errorf("give %s to root: %v", folder, err)
	}
	if err := unix.Fchmod(fd, phpSocketFolderMode); err != nil {
		return fmt.Errorf("set the mode of %s: %v", folder, err)
	}
	names, err := readDirNames(fd)
	if err != nil {
		return fmt.Errorf("list %s: %v", folder, err)
	}
	if len(names) != 1 || names[0] != PHPSocketName {
		return socketRefused("%s holds %d entries, not only %s", folder, len(names), PHPSocketName)
	}
	if err := unix.Fstatat(fd, PHPSocketName, &st, unix.AT_SYMLINK_NOFOLLOW); err != nil {
		return err
	}
	if st.Mode&unix.S_IFMT != unix.S_IFSOCK {
		return socketRefused("%s/%s is not a socket", folder, PHPSocketName)
	}
	if st.Uid != uid {
		return socketRefused("%s/%s does not belong to the service's account", folder, PHPSocketName)
	}
	pid, peerUID, err := listenerOf("/proc/self/fd/" + strconv.Itoa(fd) + "/" + PHPSocketName)
	if err != nil {
		return socketRefused("%s/%s accepts no connection (%v)", folder, PHPSocketName, err)
	}
	if pid != mainPID || peerUID != uid {
		return socketRefused("%s/%s is not the socket of the service's main process", folder, PHPSocketName)
	}
	return nil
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
// own PHP socket (the Agent's ping, its state read): without following a
// link, the folder root/<id> is root's with mode 0711 and its php.sock is a
// socket (not a link) of the site's account uid. A failed check is its own
// cause, never "not answering".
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
	if st.Mode&unix.S_IFMT != unix.S_IFDIR || st.Uid != rootUID || st.Mode&0o7777 != phpSocketFolderMode {
		return socketRefused("%s is not root's folder with mode 0711", folder)
	}
	if err := unix.Lstat(folder+"/"+PHPSocketName, &st); err != nil {
		return socketRefused("%s/%s is missing (%v)", folder, PHPSocketName, err)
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
	if r, ok := AsPHPSocketRefusal(err); ok {
		fmt.Fprintf(stderr, "celikpanel-sandbox: %s was stopped because its socket folder is not as the service made it: %s. Nothing in it was followed or removed.\n", unit, r.Reason)
	} else {
		fmt.Fprintf(stderr, "celikpanel-sandbox: %s was stopped because its socket folder could not be checked: %v.\n", unit, err)
	}
	fmt.Fprintln(stderr, "celikpanel-sandbox: the server's administrator starts it again with: systemctl restart "+unit+" (systemd makes the folder anew). If this line comes back, the site's own files put something there: look at them before the next start.")
	fmt.Fprintln(stderr, "celikpanel-sandbox: "+unit+" soket klasörü hizmetin kurduğu gibi olmadığı için durduruldu; içindeki hiçbir şey izlenmedi ya da silinmedi. Sunucu yöneticisi onu systemctl restart "+unit+" ile yeniden başlatır (systemd klasörü yeniden kurar). Bu satır yeniden gelirse oraya bir şey koyan sitenin kendi dosyalarıdır: bir sonraki başlatmadan önce onlara bakın.")
	return 1
}
