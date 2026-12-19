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
// the purge of exim4-base deletes /var/spool/exim4 (measured on Debian 13
// and Ubuntu 26.04), and with it every message waiting in Exim's queue.
//
// Exim'in kaldırılması paketlerinden başka neyi alır: onaydan önce söylenir.

// eximSpoolDir is Exim's spool (a variable for tests).
var eximSpoolDir = core.EximQueueDir

// eximQueueWalkCap bounds how many entries the count looks at.
const eximQueueWalkCap = 200000

// eximQueuedMessages counts the messages in Exim's queue without running
// Exim: one header file ("<id>-H") per message in input/ and, with
// split_spool_directory, in its one-character subfolders. No spool or no
// input folder: none waits. known false: the count could not be read.
func eximQueuedMessages(spool string) (count int, known bool, unread string) {
	input := filepath.Join(spool, "input")
	if _, err := os.Lstat(input); errors.Is(err, fs.ErrNotExist) {
		if _, err := os.Lstat(spool); err == nil || errors.Is(err, fs.ErrNotExist) {
			return 0, true, ""
		}
	}
	seen := 0
	err := filepath.WalkDir(input, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		seen++
		if seen > eximQueueWalkCap {
			return errors.New("the queue holds more entries than this count reads")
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
