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
	"github.com/alicelik/celikpanel/internal/transport"
)

// The file access view (13 December 2026; docs/FILE-ACCESS-VIEW.md). An
// account with file access is closed into a root of its own,
// /var/www/celikpanel/access/<account>, where the site's folder is named
// after its domain: SFTP and the command line start in /<domain>, FTP in the
// root that holds it. The site's real home and every host path stay as they
// are; a plain systemd unit (util-linux mount, nothing of CelikPanel) binds
// the home onto the folder named after the domain, nosuid and nodev.
//
// Order for one account: the root is made, the site's folder is attached and
// the mount table proves it (the folder is the site's home, with both flags),
// then the sshd drop-in names the root and is proved (sshd -t, sshd -T) and
// reloaded, then the FTP folder file. A failure puts back what this change
// made: an account that had access keeps the layout it had, a new account's
// access is not opened.
//
// Dosya erişimi görünümü: hesap kendi köküne kapanır, sitenin klasörü alan
// adıyla görünür. Önce kök ve bağlama yapılır ve kanıtlanır, sonra sshd eki,
// sonra FTP dosyası; bir adım başarısız olursa önceki adımlar geri alınır.

// errFileAccessViewUnitOwner: the view unit is not CelikPanel's unchanged
// text; it is kept and nothing is done with it.
var errFileAccessViewUnitOwner = errors.New("the unit was changed by hand")

// Seams: production values, replaced by component tests.
var (
	// fileAccessViewPrepare makes the account's root, the folder named after
	// the domain (closed while nothing is attached) and, for an account that
	// had access before, the link from the site's number.
	fileAccessViewPrepare = prepareFileAccessViewRoot
	// fileAccessViewRemoveRoot removes an account's root once nothing is
	// attached under it.
	fileAccessViewRemoveRoot = removeFileAccessViewRoot
	// fileAccessRemoveJailDir removes one of a jail's own top-level folders.
	fileAccessRemoveJailDir = removeFileAccessJailDir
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
	// fileAccessViewPrograms are util-linux's mount and umount, by their
	// trusted paths.
	fileAccessViewPrograms = func() (string, string, error) {
		mount, err := fileAccessCommandPath("mount")
		if err != nil {
			return "", "", err
		}
		umount, err := fileAccessCommandPath("umount")
		if err != nil {
			return "", "", err
		}
		return mount, umount, nil
	}
	// fileAccessRootInUse says whether a running process has its root in
	// (or below) a folder: an open command-line or SFTP session.
	fileAccessRootInUse = fileAccessProcessRootIn
	// fileAccessOldJailPresent says whether a subscription's sites folder
	// still holds the command-line jail of the numbered layout.
	fileAccessOldJailPresent = func(chroot string) bool {
		for _, name := range fileAccessJailTopNames() {
			if _, err := os.Lstat(filepath.Join(chroot, name)); err == nil {
				return true
			}
		}
		return false
	}
)

// fileAccessJailTopNames are every top-level name a jail has: its folders
// and the links of a merged-/usr host. None has a dot and none is a number,
// so none is ever a site's folder, a domain's name or the old link.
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

// proveFileAccessView is the proof before anything names the account's
// root: the mount table has the folder named after the domain, with nosuid
// and nodev, and it is the site's home.
func proveFileAccessView(e fileaccess.Entry) error {
	point := fileaccess.ViewDir(e.Username, e.Domain)
	table, err := fileAccessMountTable()
	if err != nil {
		return fmt.Errorf("read the mount table: %w", err)
	}
	if err := fileaccess.CheckViewMountFlags(table, point); err != nil {
		return err
	}
	home := fileaccess.SiteHome(e.SubscriptionID, e.DomainID)
	same, err := fileAccessSameDir(point, home)
	if err != nil {
		return err
	}
	if !same {
		return fmt.Errorf("the folder attached on %s is not the site's folder %s", point, home)
	}
	return nil
}

// attachFileAccessView writes the account's unit (an owner's unit is kept
// and refused), enables and starts it, and proves the attachment. The unit
// file write is returned for a put-back.
func attachFileAccessView(ctx context.Context, e fileaccess.Entry) (*fileAccessFileWrite, error) {
	mountPath, umountPath, err := fileAccessViewPrograms()
	if err != nil {
		return nil, err
	}
	text, err := fileaccess.RenderViewUnit(e, mountPath, umountPath)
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
	start := "start"
	if write != nil && write.existed {
		// CelikPanel's own unit with other text (another site's folder):
		// attached again with the new text.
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

// detachFileAccessView takes an account's view away: the unit stopped,
// disabled and removed, nothing attached under the root any more, the root
// removed. An owner's unit is kept and the error says so; nothing else is
// touched then. Absent parts are not an error, so it can be repeated.
func detachFileAccessView(ctx context.Context, account string) error {
	if !fileaccess.ValidUsername(account) {
		return fmt.Errorf("invalid account name %q", account)
	}
	unit := fileaccess.ViewUnitName(account)
	unitPath := fileaccess.ViewUnitPath(account)
	before, exists, err := fileAccessReadFile(unitPath)
	if err != nil {
		return fmt.Errorf("read %s: %w", unitPath, err)
	}
	switch state, _ := fileaccess.Classify(before, exists); state {
	case fileaccess.FileOwner:
		return fmt.Errorf("%s: %w; CelikPanel keeps it and the folder it attaches (systemctl disable --now %s, then remove the file and %s)",
			unitPath, errFileAccessViewUnitOwner, unit, fileaccess.ViewRoot(account))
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
	return fileAccessViewRemoveRoot(account)
}

// unmountUnderFileAccessRoot takes off every mount at or below root, the
// deepest first; one an open session holds is detached lazily (the session
// keeps what it has open, nothing below root reaches the site any more).
// The table is read again afterwards: nothing may be left.
func unmountUnderFileAccessRoot(ctx context.Context, root string) error {
	for attempt := 0; attempt < 2; attempt++ {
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

// removeFileAccessJailTop removes a jail's own top-level names from dir (an
// account's root or a subscription's sites folder), never anything attached.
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

// fileAccessViewFor is the entry an apply gives an account: the layout it
// has keeps (a numbered account moves only with the move after an update);
// a new account gets its own root when the Panel named the domain and the
// account's group is its own.
func fileAccessViewFor(entry fileaccess.Entry, prior fileaccess.Entry, hadPrior bool, site transport.FileAccessSite, account fileAccessAccount) (fileaccess.Entry, string) {
	samePlace := hadPrior && prior.SubscriptionID == site.SubscriptionID && prior.DomainID == site.DomainID
	switch {
	case samePlace && prior.View:
		entry.View, entry.Domain, entry.Old = true, prior.Domain, prior.Old
		return entry, ""
	case samePlace:
		return entry, ""
	case !fileaccess.ValidDomainName(site.Domain):
		return entry, ""
	}
	if err := fileAccessGroupPrivate(account.GID, account.UID); err != nil {
		return entry, transport.FileAccessKeptGroupShared
	}
	entry.View, entry.Domain, entry.Old = true, site.Domain, false
	return entry, ""
}

// fileAccessLayoutOf reads an account's layout for the state: attached,
// detached or numbered, and for a numbered account why it was kept.
func fileAccessLayoutOf(e fileaccess.Entry, account fileAccessAccount, haveAccount bool) (string, string) {
	if e.View {
		if err := proveFileAccessView(e); err != nil {
			return transport.FileAccessLayoutViewDetached, ""
		}
		return transport.FileAccessLayoutView, ""
	}
	return transport.FileAccessLayoutNumbered, fileAccessKeptReason(e, account, haveAccount)
}

// fileAccessKeptReason says why a numbered account cannot move: the FTP
// configuration or the view unit was changed by hand, or its group is not
// its own. Empty: nothing stops the move.
func fileAccessKeptReason(e fileaccess.Entry, account fileAccessAccount, haveAccount bool) string {
	if fileAccessCommandPresent("vsftpd") {
		for _, path := range []string{fileaccess.VsftpdConfPath, filepath.Join(fileaccess.VsftpdUserConfDir, e.Username)} {
			before, exists, err := fileAccessReadFile(path)
			if err != nil {
				return transport.FileAccessKeptFTPOwner
			}
			if state, _ := fileaccess.Classify(before, exists); state == fileaccess.FileOwner {
				return transport.FileAccessKeptFTPOwner
			}
		}
	}
	before, exists, err := fileAccessReadFile(fileaccess.ViewUnitPath(e.Username))
	if err != nil {
		return transport.FileAccessKeptUnitOwner
	}
	if state, _ := fileaccess.Classify(before, exists); state == fileaccess.FileOwner {
		return transport.FileAccessKeptUnitOwner
	}
	if haveAccount && fileAccessGroupPrivate(account.GID, account.UID) != nil {
		return transport.FileAccessKeptGroupShared
	}
	return ""
}

// forgetFileAccessView takes a deleted site's view away before its account
// is removed, so no root is left with the group id of an account that is
// gone. An owner's unit is kept and logged; the deletion goes on.
func forgetFileAccessView(username string) error {
	if !fileaccess.ValidUsername(username) {
		return nil
	}
	fileAccessMu.Lock()
	defer fileAccessMu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if err := detachFileAccessView(ctx, username); err != nil {
		if errors.Is(err, errFileAccessViewUnitOwner) {
			log.Printf("file access: %v", err)
			return nil
		}
		return err
	}
	return nil
}

// ---------------------------------------------------------------------------
// The move after an update

// MoveFileAccessViewsV1 moves every account with access in the numbered
// layout to a root of its own, one account at a time, in its own job
// (file_access_view), never while an update is being installed. An account
// already moved is left as it is (the drop-in's record says view=1), so the
// call can be repeated. An account whose FTP configuration or view unit the
// owner changed, or whose group is not its own, keeps the numbered layout.
// A failure puts that account back as it was. The old command-line jail of a
// subscription goes once no account of it is in the numbered layout and no
// running process has its root there; otherwise a later pass removes it.
func (a *Agent) MoveFileAccessViewsV1(req *transport.MoveFileAccessViewsRequest, resp *transport.MoveFileAccessViewsResponse) error {
	*resp = transport.MoveFileAccessViewsResponse{}
	if req == nil {
		resp.Error = "file access view request is required"
		return nil
	}
	if state := siteMoveUpdateState(); state != "" {
		resp.UpdateState, resp.Pending = state, true
		resp.Error = "an update is being installed; the move waits for the next start"
		return nil
	}
	ctx, finishStep, err := a.requiredServiceMutationStep(
		req.ServiceMutationBinding,
		newServiceMutationStepClaim(serviceMutationStepMoveFileAccessViews, fileAccessViewMutationTarget, "", "move"),
	)
	if err != nil {
		resp.Error = err.Error()
		return nil
	}
	defer finishStep()
	fileAccessMu.Lock()
	defer fileAccessMu.Unlock()
	*resp = moveFileAccessViews(ctx, req.Sites)
	return nil
}

const (
	fileAccessViewMutationKind   = "file_access_view"
	fileAccessViewMutationTarget = "file-access"
)

func moveFileAccessViews(ctx context.Context, sites []transport.FileAccessSite) transport.MoveFileAccessViewsResponse {
	var resp transport.MoveFileAccessViewsResponse
	if !fileAccessCommandPresent("sshd") {
		return resp
	}
	entries, _, state, _, exists, err := readFileAccessEntries()
	switch {
	case err != nil:
		resp.Error, resp.Pending = fmt.Sprintf("read %s: %v", fileaccess.SSHDropInPath, err), true
		return resp
	case !exists:
		return resp
	case state == fileaccess.FileOwner:
		// The owner's drop-in: nobody's layout is changed; the Access tab
		// already says what to do with it.
		return resp
	}
	bySite := map[string]transport.FileAccessSite{}
	for _, site := range sites {
		bySite[site.Username] = site
	}
	subscriptions := map[int]bool{}
	for _, e := range entries {
		subscriptions[e.SubscriptionID] = true
		if e.View {
			resp.Moves = append(resp.Moves, transport.FileAccessViewMove{Username: e.Username, Outcome: transport.FileAccessViewAlready})
			continue
		}
		site, known := bySite[e.Username]
		if !known || site.SubscriptionID != e.SubscriptionID || site.DomainID != e.DomainID || !fileaccess.ValidDomainName(site.Domain) {
			continue
		}
		move := moveOneFileAccessView(ctx, e, site.Domain)
		if move.Outcome == transport.FileAccessViewFailed {
			resp.Pending = true
		}
		resp.Moves = append(resp.Moves, move)
	}
	for _, site := range sites {
		subscriptions[site.SubscriptionID] = true
	}
	// The old jails: read the record again, it changed with every move.
	entries, _, _, _, _, err = readFileAccessEntries()
	if err != nil {
		resp.Pending = true
		return resp
	}
	numbered := map[int]bool{}
	for _, e := range entries {
		if !e.View {
			numbered[e.SubscriptionID] = true
		}
	}
	var ids []int
	for id := range subscriptions {
		if id > 0 && !numbered[id] {
			ids = append(ids, id)
		}
	}
	sort.Ints(ids)
	for _, id := range ids {
		chroot := fileaccess.ChrootDir(id)
		if !fileAccessOldJailPresent(chroot) {
			continue
		}
		if fileAccessRootInUse(chroot) {
			resp.JailsKept, resp.Pending = append(resp.JailsKept, id), true
			continue
		}
		if err := removeFileAccessJailTop(chroot); err != nil {
			log.Printf("file access: the old command-line jail in %s: %v", chroot, err)
			resp.JailsKept, resp.Pending = append(resp.JailsKept, id), true
			continue
		}
		resp.JailsGone = append(resp.JailsGone, id)
	}
	return resp
}

// moveOneFileAccessView moves one numbered account: root, attachment,
// proof, the drop-in naming the root (proved and reloaded), the FTP folder
// file. Any failure puts back every earlier step.
func moveOneFileAccessView(ctx context.Context, e fileaccess.Entry, domain string) transport.FileAccessViewMove {
	move := transport.FileAccessViewMove{Username: e.Username}
	kept := func(reason, detail string) transport.FileAccessViewMove {
		move.Outcome, move.Kept, move.Detail = transport.FileAccessViewKept, reason, detail
		return move
	}
	account, err := fileAccessLookupAccount(e.Username)
	if err != nil || filepath.Clean(account.Home) != fileaccess.SiteHome(e.SubscriptionID, e.DomainID) {
		return kept("", "the account is not this site's hosting account any more")
	}
	if reason := fileAccessKeptReason(e, account, true); reason != "" {
		return kept(reason, "")
	}
	next, err := fileaccess.AsView(e, domain, true)
	if err != nil {
		return kept("", err.Error())
	}
	failed := func(format string, args ...any) transport.FileAccessViewMove {
		move.Outcome, move.Kept, move.Detail = transport.FileAccessViewFailed, transport.FileAccessKeptFailed, fmt.Sprintf(format, args...)
		return move
	}
	putBackView := func() string {
		if err := detachFileAccessView(ctx, e.Username); err != nil {
			return "; taking the new root away failed: " + err.Error()
		}
		return ""
	}

	// 1. The root and the attachment, proved.
	if err := fileAccessViewPrepare(next, account.GID); err != nil {
		return failed("prepare %s: %v%s", fileaccess.ViewRoot(e.Username), err, putBackView())
	}
	if _, err := attachFileAccessView(ctx, next); err != nil {
		return failed("attach the site's folder: %v%s", err, putBackView())
	}
	// 2. The command line's jail in the new root.
	if next.SSH {
		users := []fileaccess.JailUser{{Name: next.Username, UID: account.UID, GID: account.GID, Group: account.Group, DomainID: next.DomainID, Home: fileaccess.StartDirFor(next)}}
		if _, _, err := fileAccessEnsureJail(fileaccess.ViewRoot(next.Username), users); err != nil {
			return failed("prepare the command-line jail: %v%s", err, putBackView())
		}
	}
	// 3. The drop-in names the root: proved, reloaded; put back on failure.
	entries, logins, state, before, exists, err := readFileAccessEntries()
	if err != nil || state != fileaccess.FileManaged {
		return failed("read %s again: %v%s", fileaccess.SSHDropInPath, err, putBackView())
	}
	current, ok := fileaccess.FindEntry(entries, e.Username)
	if !ok || current != e {
		return failed("the record of %s changed during the move%s", e.Username, putBackView())
	}
	next.ReadOnly = current.ReadOnly
	merged := fileaccess.MergeEntry(entries, next, true)
	text, err := fileaccess.RenderSSHDropIn(merged, logins)
	if err != nil {
		return failed("%v%s", err, putBackView())
	}
	plan := &fileAccessPlan{req: transport.ApplyFileAccessRequest{Enabled: true, SSH: next.SSH, ReadOnly: next.ReadOnly}, entry: next, entries: merged, logins: logins}
	plan.dropIn = &fileAccessFileWrite{path: fileaccess.SSHDropInPath, content: text, mode: 0o644, before: before, existed: exists}
	if refusal := applyFileAccessDropIn(ctx, plan); refusal != nil {
		return failed("%s%s", refusal.detail, putBackView())
	}
	putBackDropIn := func() string {
		if err := restoreFileAccessFile(plan.dropIn); err != nil {
			return "; putting the previous " + fileaccess.SSHDropInPath + " back failed: " + err.Error()
		}
		if out, err := fileAccessRun(ctx, nil, "sshd", "-t"); err != nil {
			return "; the previous drop-in is back but sshd -t reports: " + firstLine(string(out))
		}
		for _, unit := range fileAccessSSHUnits {
			if fileAccessUnitActive(ctx, unit) {
				_, _ = fileAccessRun(ctx, nil, "systemctl", "reload", unit)
			}
		}
		return ""
	}
	// 4. The FTP folder file (vsftpd reads it at each sign-in).
	if fileAccessCommandPresent("vsftpd") {
		conf, confExists, err := fileAccessReadFile(fileaccess.VsftpdConfPath)
		confState, _ := fileaccess.Classify(conf, confExists)
		if err == nil && confState == fileaccess.FileManaged {
			userConf, renderErr := fileaccess.RenderVsftpdUserConf(next)
			if renderErr != nil {
				return failed("%v%s%s", renderErr, putBackDropIn(), putBackView())
			}
			path := filepath.Join(fileaccess.VsftpdUserConfDir, next.Username)
			write, writeState, err := planFileWrite(path, userConf, 0o600)
			switch {
			case err != nil:
				return failed("read %s: %v%s%s", path, err, putBackDropIn(), putBackView())
			case writeState == fileaccess.FileOwner:
				return failed("%s was changed by hand during the move%s%s", path, putBackDropIn(), putBackView())
			case write != nil:
				_ = fileAccessEnsureDir(fileaccess.VsftpdUserConfDir, 0o755)
				if err := writeFileAccessFile(write); err != nil {
					_ = restoreFileAccessFile(write)
					return failed("write %s: %v%s%s", path, err, putBackDropIn(), putBackView())
				}
			}
		}
	}
	move.Outcome = transport.FileAccessViewMoved
	return move
}

// fileAccessGroupIsPrivate: the account's primary group holds no other
// account (useradd's own group per account).
func fileAccessGroupIsPrivate(gid, uid int) error {
	if gid <= 0 || uid <= 0 {
		return errors.New("the account has no group of its own")
	}
	return localFileAccessGroupPrivate(uint32(gid), uint32(uid))
}
