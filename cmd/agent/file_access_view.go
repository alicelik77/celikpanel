package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/alicelik/celikpanel/internal/fileaccess"
	"github.com/alicelik/celikpanel/internal/sandboxbind"
	"github.com/alicelik/celikpanel/internal/transport"
)

// File access under the domain name (13 December 2026;
// docs/FILE-ACCESS-VIEW.md). An account with file access is closed into a
// root of its own, /var/www/celikpanel/access/<account>, where the site's
// folder is named after its domain: SFTP and the command line start in
// /<domain>, FTP in the root that holds it. It is the only layout of file
// access. A plain systemd unit (util-linux mount, nothing of CelikPanel)
// binds the site's folder onto the folder named after the domain, nosuid and
// nodev.
//
// Order for one account: the root is made, the site's folder is attached and
// the mount table proves it (the folder is the site's, with both flags),
// then the sshd drop-in names the root and is proved (sshd -t, sshd -T) and
// reloaded, then the FTP folder file. When the root cannot be made (the
// domain's name, a shared group, an owner's unit, the attachment) access is
// refused, nothing is opened and nothing this change made is left behind.
//
// Dosya erişimi: hesap kendi köküne kapanır, sitenin klasörü alan adıyla
// görünür. Önce kök ve bağlama yapılır ve kanıtlanır, sonra sshd eki, sonra
// FTP dosyası; kök yapılamazsa erişim açılmaz ve geride bir şey kalmaz.

// errFileAccessViewUnitOwner: the account's unit is not CelikPanel's
// unchanged text; it is kept and nothing is done with it.
var errFileAccessViewUnitOwner = errors.New("the unit was changed by hand")

// fileAccessUnmountRounds bounds how often the mounts under an account's root
// are taken off and the table read again.
const fileAccessUnmountRounds = 8

// Seams: production values, replaced by component tests.
var (
	// fileAccessViewPrepare makes the account's root and the folder named
	// after the domain (closed while nothing is attached).
	fileAccessViewPrepare = prepareFileAccessViewRoot
	// fileAccessViewRemoveRoot removes an account's root once nothing is
	// attached under it.
	fileAccessViewRemoveRoot = removeFileAccessViewRoot
	// fileAccessRemoveJailDir removes one of a jail's own top-level folders.
	fileAccessRemoveJailDir = removeFileAccessJailDir
	// fileAccessJailLeft says whether a jail's top-level names are still in
	// an account's root (an earlier command-line end that a session stopped).
	fileAccessJailLeft = fileAccessJailIsLeft
	// fileAccessMountTable reads /proc/self/mountinfo.
	fileAccessMountTable = func() ([]fileaccess.MountEntry, error) {
		content, err := os.ReadFile("/proc/self/mountinfo")
		if err != nil {
			return nil, err
		}
		return fileaccess.ParseMountInfo(string(content)), nil
	}
	// fileAccessSameDir says whether two paths are the same directory
	// (device and inode).
	fileAccessSameDir = sameFileAccessDir
	// fileAccessGroupPrivate proves the account's own group has no other
	// account in it.
	fileAccessGroupPrivate = fileAccessGroupIsPrivate
	// fileAccessViewLeft says whether an account's root or CelikPanel's unit
	// for it is still on the host (an end that could not finish).
	fileAccessViewLeft = func(account string) bool {
		if _, err := os.Lstat(fileaccess.ViewRoot(account)); err == nil {
			return true
		}
		content, exists, err := fileAccessReadFile(fileaccess.ViewUnitPath(account))
		if err != nil || !exists {
			return false
		}
		state, _ := fileaccess.Classify(content, exists)
		return state == fileaccess.FileManaged
	}
	// fileAccessViewPrograms are util-linux's mount, umount and flock, by
	// their trusted paths.
	fileAccessViewPrograms = func() (string, string, string, error) {
		var paths [3]string
		for i, name := range []string{"mount", "umount", "flock"} {
			path, err := fileAccessCommandPath(name)
			if err != nil {
				return "", "", "", err
			}
			paths[i] = path
		}
		return paths[0], paths[1], paths[2], nil
	}
)

// fileAccessJailTopNames are every top-level name a jail has: its folders
// and the links of a merged-/usr host. None has a dot, so none is ever the
// folder named after the domain.
func fileAccessJailTopNames() []string {
	names := append([]string(nil), fileaccess.JailDirs...)
	// The links mirrored from a merged-/usr host (fileAccessTopLevelLinks).
	for _, name := range []string{"bin", "sbin", "lib", "lib32", "lib64", "libx32"} {
		known := false
		for _, existing := range names {
			known = known || existing == name
		}
		if !known {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	return names
}

// fileAccessOwnRootRefusal says why access cannot be opened or saved in the
// account's own root, before anything changes: the site's domain name is
// missing or cannot name a folder, the record names the account for another
// site, the account's group has other members, or its unit was changed by
// hand. Nil: nothing stops it.
func fileAccessOwnRootRefusal(site transport.FileAccessSite, account fileAccessAccount, prior fileaccess.Entry, hadPrior bool) *fileAccessRefusal {
	if !fileaccess.ValidDomainName(site.Domain) {
		return refuseFileAccess(transport.FileAccessRefusedViewName,
			"the site's domain name %q cannot name the folder of its file access", site.Domain)
	}
	if hadPrior && (prior.SubscriptionID != site.SubscriptionID || prior.DomainID != site.DomainID || prior.Domain != site.Domain) {
		return refuseFileAccess(transport.FileAccessRefusedView,
			"the access record names %s for another site (%s); turn this access off, then on again", site.Username, prior.Domain)
	}
	if err := fileAccessGroupPrivate(account.GID, account.UID); err != nil {
		return refuseFileAccess(transport.FileAccessRefusedViewGroupShared,
			"the group of %s has other accounts in it (%v); take them out of the group", site.Username, err)
	}
	unitPath := fileaccess.ViewUnitPath(site.Username)
	before, exists, err := fileAccessReadFile(unitPath)
	if err != nil {
		return refuseFileAccess(transport.FileAccessRefusedView, "read %s: %v", unitPath, err)
	}
	if state, _ := fileaccess.Classify(before, exists); state == fileaccess.FileOwner {
		return refuseFileAccess(transport.FileAccessRefusedViewUnitOwner,
			"%s was changed by hand; CelikPanel keeps it. Remove it or put CelikPanel's version back", unitPath)
	}
	return nil
}

// proveFileAccessView is the proof before anything names the account's
// root: the mount table has the folder named after the domain, with nosuid
// and nodev, and it is the site's folder.
func proveFileAccessView(e fileaccess.Entry) error {
	point := fileaccess.ViewDir(e.Username, e.Domain)
	table, err := fileAccessMountTable()
	if err != nil {
		return fmt.Errorf("read the mount table: %w", err)
	}
	if err := fileaccess.CheckViewMountFlags(table, point); err != nil {
		return err
	}
	folder, err := fileaccess.SiteFolder(e)
	if err != nil {
		return err
	}
	same, err := fileAccessSameDir(point, folder)
	if err != nil {
		return err
	}
	if !same {
		return fmt.Errorf("the folder attached on %s is not the site's folder %s", point, folder)
	}
	return nil
}

// attachFileAccessView writes the account's unit (an owner's unit is kept
// and refused), enables and starts it, and proves the attachment. The unit
// file write is returned for a put-back.
func attachFileAccessView(ctx context.Context, e fileaccess.Entry) (*fileAccessFileWrite, error) {
	mountPath, umountPath, flockPath, err := fileAccessViewPrograms()
	if err != nil {
		return nil, err
	}
	text, err := fileaccess.RenderViewUnit(e, mountPath, umountPath, flockPath)
	if err != nil {
		return nil, err
	}
	unitPath := fileaccess.ViewUnitPath(e.Username)
	write, state, err := planFileWrite(unitPath, text, 0o644)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", unitPath, err)
	}
	if state == fileaccess.FileOwner {
		return nil, fmt.Errorf("%s: %w; CelikPanel keeps it", unitPath, errFileAccessViewUnitOwner)
	}
	unit := fileaccess.ViewUnitName(e.Username)
	if write != nil {
		if err := writeFileAccessFile(write); err != nil {
			return nil, fmt.Errorf("write %s: %w", unitPath, err)
		}
		if out, err := fileAccessRun(ctx, nil, "systemctl", "daemon-reload"); err != nil {
			return write, fmt.Errorf("systemctl daemon-reload: %s", firstLine(string(out)))
		}
	}
	if out, err := fileAccessRun(ctx, nil, "systemctl", "enable", unit); err != nil {
		return write, fmt.Errorf("systemctl enable %s: %s", unit, firstLine(string(out)))
	}
	// R4c: the views' root becomes a mount point of its own in a group of its
	// own right before the unit mounts a view below it (it is left an
	// ordinary folder while no view exists: review B's S1).
	guardFileAccessViewsRoot()
	start := "start"
	if write != nil && write.existed {
		// CelikPanel's own unit with other text: attached again with the
		// new text.
		start = "restart"
	}
	if out, err := fileAccessRun(ctx, nil, "systemctl", start, unit); err != nil {
		return write, fmt.Errorf("systemctl %s %s: %s", start, unit, firstLine(string(out)))
	}
	if err := proveFileAccessView(e); err != nil {
		// A unit that stays active after its mount was taken away by hand
		// attaches nothing on start: once more with a restart.
		if out, restartErr := fileAccessRun(ctx, nil, "systemctl", "restart", unit); restartErr != nil {
			return write, fmt.Errorf("%v; systemctl restart %s: %s", err, unit, firstLine(string(out)))
		}
		if err := proveFileAccessView(e); err != nil {
			return write, err
		}
	}
	return write, nil
}

// guardFileAccessViewsRoot makes the views' root a mount point of its own in
// a group of its own before a view is mounted below it, so the view never
// reaches the mount table of a unit that hides the root (R4c, 17 December
// 2026). A failure leaves the view working as before; the site view check
// names the root in Problems now.
func guardFileAccessViewsRoot() {
	root := fileaccess.AccessRoot()
	if step, err := fileAccessEnsureRoot(root); err != nil {
		log.Printf("file access: %s could not be made a mount point of its own; the view is made as before: %v", root, err)
	} else if step != sandboxbind.RootInOwnGroup {
		log.Printf("file access: %s: %s", root, step)
	}
}

// detachFileAccessView takes an account's own root away: the unit stopped,
// disabled and removed, nothing attached under the root any more, the root
// removed. An owner's unit is kept and the error says so; nothing else is
// touched then, except when the account itself goes (evenOwnerUnit, a site's
// deletion, review B-M1): the owner's unit file is kept, the site's folder is
// detached and the root removed all the same, and the error still names the
// kept unit. Absent parts are not an error, so it can be repeated.
func detachFileAccessView(ctx context.Context, account string, evenOwnerUnit ...bool) error {
	if !fileaccess.ValidUsername(account) {
		return fmt.Errorf("invalid account name %q", account)
	}
	unit := fileaccess.ViewUnitName(account)
	unitPath := fileaccess.ViewUnitPath(account)
	before, exists, err := fileAccessReadFile(unitPath)
	if err != nil {
		return fmt.Errorf("read %s: %w", unitPath, err)
	}
	var keptUnit error
	switch state, _ := fileaccess.Classify(before, exists); state {
	case fileaccess.FileOwner:
		keptUnit = fmt.Errorf("%s: %w; CelikPanel keeps it and the folder it attaches (systemctl disable --now %s, then remove the file and %s)",
			unitPath, errFileAccessViewUnitOwner, unit, fileaccess.ViewRoot(account))
		if len(evenOwnerUnit) == 0 || !evenOwnerUnit[0] {
			return keptUnit
		}
		keptUnit = fmt.Errorf("%s: %w; the account's folder was detached and its root removed; the unit file can be removed (systemctl disable %s, then remove the file)",
			unitPath, errFileAccessViewUnitOwner, unit)
	case fileaccess.FileManaged:
		if out, err := fileAccessRun(ctx, nil, "systemctl", "disable", "--now", unit); err != nil {
			log.Printf("file access: systemctl disable --now %s: %s", unit, firstLine(string(out)))
		}
		if err := fileAccessRemoveFile(unitPath); err != nil {
			return fmt.Errorf("remove %s: %w", unitPath, err)
		}
		if out, err := fileAccessRun(ctx, nil, "systemctl", "daemon-reload"); err != nil {
			log.Printf("file access: systemctl daemon-reload: %s", firstLine(string(out)))
		}
	}
	if err := unmountUnderFileAccessRoot(ctx, fileaccess.ViewRoot(account)); err != nil {
		return err
	}
	if err := fileAccessViewRemoveRoot(account); err != nil {
		return err
	}
	return keptUnit
}

// unmountUnderFileAccessRoot takes off every mount at or below root, the
// deepest first; one an open session holds is detached lazily (the session
// keeps what it has open, nothing below root reaches the site any more).
// The table is read again afterwards: nothing may be left. Mounts stacked on
// one point (a restart of the unit while a session held the earlier one) come
// off one per round, so the rounds repeat until none is left (review B-M2;
// fileAccessUnmountRounds bounds them).
func unmountUnderFileAccessRoot(ctx context.Context, root string) error {
	for attempt := 0; attempt < fileAccessUnmountRounds; attempt++ {
		mounts, err := fileAccessMountsUnder(root)
		if err != nil {
			return err
		}
		if len(mounts) == 0 {
			return nil
		}
		for _, point := range mounts {
			if out, err := fileAccessRun(ctx, nil, "umount", point); err != nil {
				if out2, err2 := fileAccessRun(ctx, nil, "umount", "-l", point); err2 != nil {
					return fmt.Errorf("take the site's folder off %s: %s; %s", point, firstLine(string(out)), firstLine(string(out2)))
				}
			}
		}
	}
	mounts, err := fileAccessMountsUnder(root)
	if err != nil {
		return err
	}
	if len(mounts) > 0 {
		return fmt.Errorf("something is still attached at %s", mounts[0])
	}
	return nil
}

// fileAccessMountsUnder lists the mount points at or below root, deepest
// first.
func fileAccessMountsUnder(root string) ([]string, error) {
	table, err := fileAccessMountTable()
	if err != nil {
		return nil, fmt.Errorf("read the mount table: %w", err)
	}
	root = filepath.Clean(root)
	seen := map[string]bool{}
	var out []string
	for _, entry := range table {
		if (entry.MountPoint == root || strings.HasPrefix(entry.MountPoint, root+"/")) && !seen[entry.MountPoint] {
			seen[entry.MountPoint] = true
			out = append(out, entry.MountPoint)
		}
	}
	sort.Slice(out, func(i, j int) bool { return len(out[i]) > len(out[j]) })
	return out, nil
}

// removeFileAccessJailTop removes a jail's own top-level names from an
// account's root, never anything attached.
func removeFileAccessJailTop(dir string) error {
	for _, name := range fileAccessJailTopNames() {
		target := filepath.Join(dir, name)
		mounts, err := fileAccessMountsUnder(target)
		if err != nil {
			return err
		}
		if len(mounts) > 0 {
			return fmt.Errorf("%s has something attached at %s; it is left as it is", target, mounts[0])
		}
		if err := fileAccessRemoveJailDir(target); err != nil {
			return fmt.Errorf("remove %s: %w", target, err)
		}
	}
	return nil
}

// fileAccessJailIsLeft says whether any of a jail's top-level names is in the
// account's root (read without following a link).
func fileAccessJailIsLeft(dir string) bool {
	for _, name := range fileAccessJailTopNames() {
		if _, err := os.Lstat(filepath.Join(dir, name)); err == nil {
			return true
		}
	}
	return false
}

// fileAccessLayoutOf reads whether the site's folder is attached in the
// account's root, for the state.
func fileAccessLayoutOf(e fileaccess.Entry) string {
	if err := proveFileAccessView(e); err != nil {
		return transport.FileAccessLayoutViewDetached
	}
	return transport.FileAccessLayoutView
}

// fileAccessUnitKeptError: a site's deletion detached the account's folder
// and removed its root, and kept the owner's unit file (review B-M1).
type fileAccessUnitKeptError struct {
	Path string
	err  error
}

func (e *fileAccessUnitKeptError) Error() string { return e.err.Error() }
func (e *fileAccessUnitKeptError) Unwrap() error { return e.err }

// forgetFileAccessView takes a deleted site's root away before its account
// is removed, so no root is left with the group id of an account that is
// gone. An owner's unit file is kept, but the site's folder is detached and
// the root removed all the same (review B-M1); the answer names the kept
// unit (fileAccessUnitKeptError) and the deletion goes on.
func forgetFileAccessView(username string) error {
	if !fileaccess.ValidUsername(username) {
		return nil
	}
	fileAccessMu.Lock()
	defer fileAccessMu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if err := detachFileAccessView(ctx, username, true); err != nil {
		if errors.Is(err, errFileAccessViewUnitOwner) {
			log.Printf("file access: %v", err)
			return &fileAccessUnitKeptError{Path: fileaccess.ViewUnitPath(username), err: err}
		}
		return err
	}
	return nil
}

// fileAccessGoing are the accounts a site's deletion is removing (review
// A-M2 b): an access change for one is refused from the moment the deletion
// takes its folder away until the account and its access records are gone,
// so no access change makes the root and unit again in between. Guarded by
// fileAccessMu.
var fileAccessGoing = map[string]int{}

// holdFileAccessGoing marks an account as going; the returned function
// releases it.
func holdFileAccessGoing(username string) func() {
	fileAccessMu.Lock()
	fileAccessGoing[username]++
	fileAccessMu.Unlock()
	return func() {
		fileAccessMu.Lock()
		defer fileAccessMu.Unlock()
		if fileAccessGoing[username]--; fileAccessGoing[username] <= 0 {
			delete(fileAccessGoing, username)
		}
	}
}

// clearFileAccessLeftOf takes away, before a new site's account is made, a
// file access root and unit of that account name left on the server (reviews
// A-M2 c, B-M1): CelikPanel's own unit is stopped and removed, a root with
// nothing attached is removed by descriptor. A unit the owner changed, or a
// root with something attached, is left, and its path is returned with the
// error: the site is refused and the administrator reads what is in the way.
func clearFileAccessLeftOf(username string) (string, error) {
	if !fileaccess.ValidUsername(username) {
		return "", nil
	}
	fileAccessMu.Lock()
	defer fileAccessMu.Unlock()
	unitPath := fileaccess.ViewUnitPath(username)
	before, exists, err := fileAccessReadFile(unitPath)
	if err != nil {
		return unitPath, fmt.Errorf("read %s: %w", unitPath, err)
	}
	if state, _ := fileaccess.Classify(before, exists); state == fileaccess.FileOwner {
		return unitPath, fmt.Errorf("%s: %w", unitPath, errFileAccessViewUnitOwner)
	}
	root := fileaccess.ViewRoot(username)
	mounts, err := fileAccessMountsUnder(root)
	if err != nil {
		return root, err
	}
	if len(mounts) > 0 {
		return mounts[0], fmt.Errorf("something is attached at %s", mounts[0])
	}
	// Review MINOR 10: a record line of the name, with its keys and FTP files,
	// left by an earlier site goes too, so the new account never inherits them.
	if err := forgetFileAccessAccountLineLocked(username); err != nil {
		return fileaccess.SSHDropInPath, err
	}
	if !fileAccessViewLeft(username) {
		return "", nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if err := detachFileAccessView(ctx, username); err != nil {
		return root, err
	}
	return "", nil
}

// fileAccessGroupIsPrivate: the account's primary group holds no other
// account (useradd's own group per account).
func fileAccessGroupIsPrivate(gid, uid int) error {
	if gid <= 0 || uid <= 0 {
		return errors.New("the account has no group of its own")
	}
	return localFileAccessGroupPrivate(uint32(gid), uint32(uid))
}
