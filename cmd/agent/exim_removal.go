package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/transport"
)

// What the removal of Exim takes besides its packages, said before the owner
// confirms it (D-055 slice S2, fix round 1, M3; D-022). The removal empties
// and removes /etc/exim4 (componentOwnDirs), copying first any file the owner
// may have added there to a new folder under /var/backups/celikpanel/kept;
// the purge of exim4-base removes /var/spool/exim4 only when no message is
// waiting: Debian's own purge leaves the files of every waiting message in
// /var/spool/exim4/input, never delivered (measured on Debian 13 on
// 2026-12-19 with one queued message; an empty queue was measured removed
// on Debian 13 and Ubuntu 26.04 in slice S2). The panel deletes no mail.
//
// Exim'in kaldırılması paketlerinden başka neyi alır: onaydan önce söylenir.

// eximRemovalConfirmable is the one package the removal of Exim takes along
// on the owner's confirmation, on the apt family only (the ruling on the
// first setup's removal of Exim, 19 December 2026): bsd-mailx, which Debian
// and Ubuntu install with Exim (a Recommends of exim4-base) and which needs a
// mail server on the server (Depends: default-mta | mail-transport-agent).
// Not named, the package manager removes it with Exim on Debian 13 but
// INSTALLS postfix and ssl-cert to keep it on Ubuntu 26.04 (both measured on
// 2026-12-19), so the removal names it in the purge itself when it is
// installed (packageRemovalRequest.ConfirmableInstalled): it goes only when
// the confirmation names it; any other package still stops the removal. The
// list is the catalogue's fixed one (core.RemovalConfirmable), compiled into
// the Agent: never read from the Panel or a request, no pattern, no second
// package, and no other component's removal has such a list.
// Exim'in kaldırılmasının sahibin onayıyla birlikte götürdüğü tek paket
// (yalnız apt): bsd-mailx. Sabit listedir; istekten okunmaz.
func eximRemovalConfirmable(family string) []string {
	return core.RemovalConfirmable(core.GetManagedServiceByID(core.EximServiceID), family)
}

// eximSpoolDir is Exim's spool (a variable for tests).
var eximSpoolDir = core.EximQueueDir

// eximQueueWalkCap bounds how many entries the count looks at.
const eximQueueWalkCap = 200000

// eximQueuedMessages counts the messages in Exim's queue without running
// Exim: one header file ("<id>-H") per message in input/ and, with
// split_spool_directory, in its one-character subfolders. No spool or no
// input folder: none waits. known false: the count could not be read, and
// also when the spool, its input folder or anything in it is a link or not
// what a queue holds there (review R3: a link at input once read as "No
// message is waiting" while the folder it pointed to held two). Nothing is
// followed through a link.
// Kuyruktaki iletiler Exim çalıştırılmadan sayılır; bağlantı izlenmez,
// bağlantı ya da klasör olmayan bir şey "bilinmiyor"dur.
func eximQueuedMessages(spool string) (count int, known bool, unread string) {
	notFolder := func(path string, info fs.FileInfo) (int, bool, string) {
		if info.Mode()&fs.ModeSymlink != 0 {
			return 0, false, path + " is a link, which this count does not follow"
		}
		return 0, false, path + " is not a folder"
	}
	info, err := os.Lstat(spool)
	if errors.Is(err, fs.ErrNotExist) {
		return 0, true, ""
	}
	if err != nil {
		return 0, false, err.Error()
	}
	if !info.IsDir() {
		return notFolder(spool, info)
	}
	input := filepath.Join(spool, "input")
	info, err = os.Lstat(input)
	if errors.Is(err, fs.ErrNotExist) {
		return 0, true, ""
	}
	if err != nil {
		return 0, false, err.Error()
	}
	if !info.IsDir() {
		return notFolder(input, info)
	}
	seen := 0
	err = filepath.WalkDir(input, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		seen++
		if seen > eximQueueWalkCap {
			return errors.New("the queue holds more entries than this count reads")
		}
		if entry.Type()&fs.ModeSymlink != 0 {
			return errors.New(path + " is a link, which this count does not follow")
		}
		if entry.IsDir() {
			if path != input && filepath.Dir(path) != input {
				return fs.SkipDir
			}
			return nil
		}
		if entry.Type().IsRegular() && strings.HasSuffix(entry.Name(), "-H") {
			count++
		}
		return nil
	})
	if err != nil {
		return 0, false, err.Error()
	}
	return count, true, ""
}

// eximRemovalFacts is the preview's answer for a removal that purges these
// packages.
func eximRemovalFacts(packages []string) *transport.MailServerRemovalFacts {
	facts := &transport.MailServerRemovalFacts{
		Server:       core.EximServiceID,
		Packages:     append([]string{}, packages...),
		ConfigDir:    core.EximConfigDir,
		KeptFilesDir: keptFilesRoot,
		QueueDir:     eximSpoolDir,
	}
	count, known, unread := eximQueuedMessages(eximSpoolDir)
	facts.QueueKnown, facts.QueuedMessages = known, count
	if !known {
		facts.QueueUnread = fmt.Sprintf("%s could not be read: %s", eximSpoolDir, unread)
	}
	return facts
}

// eximForgetFailedUnit resets systemd's failed record of exim4 after Exim's
// purge only when systemd knows no exim4 unit any more (LoadState
// "not-found"): a unit that is still loaded, such as one the owner wrote,
// keeps its failed state for him to read. A LoadState that cannot be read
// resets nothing. It reports whether the reset ran.
// Exim kaldırıldıktan sonra başarısız kaydı yalnız birim yoksa silinir.
func eximForgetFailedUnit(loadState func() (string, error), reset func()) bool {
	load, err := loadState()
	if err != nil || load != "not-found" {
		return false
	}
	reset()
	return true
}
