package main

import (
	"context"
	"errors"
	"fmt"
	"syscall"
	"time"
)

// A site's deletion closes sign-in first and proves that nothing of the
// account runs before anything of it is detached or removed (14 December
// 2026, D-053, review S6; docs/FILE-ACCESS-VIEW.md "The ends"). In this
// order:
//
//  1. closeSiteAccountSignIn: the account is locked and expired (no password,
//     key or FTP sign-in passes the system's account check any more), its
//     line leaves the file access record (its keys, its FTP file, its SSH
//     line, the FTP user list) and its additional FTP logins lose their
//     passwords. No new SSH, SFTP or FTP session can start after it.
//  2. endSiteAccountProcesses: every process that runs as the account's uid
//     (its sessions, the FTP logins' sessions, which share the uid, and
//     anything else) is ended by the loop the sign-in sessions use: a
//     descriptor of the process (pidfd), the process read again through it,
//     a signal (SIGTERM, then SIGKILL after a grace), and the list read again
//     until no process of the uid is left, bounded.
//  3. Only then the detach, the account's root, the account and the home.
//
// A process that cannot be ended within the bound is errSiteProcessesLeft:
// the deletion stops there, incomplete, and a second deletion goes on from
// that point.
//
// Silme önce girişi kapatır (hesap kilitlenir, erişim kaydından çıkar, ek
// FTP girişlerinin parolası kalkar), sonra hesabın her sürecini kanıtlı
// döngüyle sonlandırır; ancak hiçbir süreç kalmadığında ayırma ve
// kaldırma yapılır.

// errSiteProcessesLeft: a process of the account could not be ended.
var errSiteProcessesLeft = errors.New("a process of the site's account could not be ended")

var (
	// siteAccountSignal sends sig to the process if it still runs as uid
	// (site_account_close_linux.go); tests replace it.
	siteAccountSignal = signalSiteAccountProcess
	// siteProcessGrace is how long processes get after SIGTERM before
	// SIGKILL; siteProcessLimit bounds the whole step; siteProcessWait is the
	// pause between two readings.
	siteProcessGrace = 2 * time.Second
	siteProcessLimit = 20 * time.Second
	siteProcessWait  = 100 * time.Millisecond
)

// runsAsUID: one of the process's user ids is uid.
func runsAsUID(process fileAccessProcess, uid int) bool {
	for _, id := range process.UIDs {
		if id == uid {
			return true
		}
	}
	return false
}

// endSiteAccountProcesses ends every process of the account's uid and reads
// again until none is left; a missing account has none.
func endSiteAccountProcesses(username string) error {
	account, err := fileAccessLookupAccount(username)
	if errors.Is(err, errFileAccessNoAccount) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read the account %s: %w", username, err)
	}
	if account.UID < 1000 {
		return fmt.Errorf("refusing to end the processes of %s (uid %d)", username, account.UID)
	}
	start := time.Now()
	for {
		processes, err := fileAccessProcesses()
		if err != nil {
			return fmt.Errorf("%w: list the processes: %v", errSiteProcessesLeft, err)
		}
		var left []fileAccessProcess
		for _, process := range processes {
			if runsAsUID(process, account.UID) && !process.Ended {
				left = append(left, process)
			}
		}
		if len(left) == 0 {
			return nil
		}
		elapsed := time.Since(start)
		if elapsed >= siteProcessLimit {
			return fmt.Errorf("%w: process %d of %s is still there", errSiteProcessesLeft, left[0].PID, username)
		}
		signal := syscall.SIGTERM
		if elapsed >= siteProcessGrace {
			signal = syscall.SIGKILL
		}
		for _, process := range left {
			if err := siteAccountSignal(process, account.UID, signal); err != nil {
				return fmt.Errorf("%w: process %d: %v", errSiteProcessesLeft, process.PID, err)
			}
		}
		time.Sleep(siteProcessWait)
	}
}

// closeSiteAccountSignIn is step 1: no new sign-in of the account or of its
// additional FTP logins can start after it. A missing account has nothing to
// close.
func closeSiteAccountSignIn(username string) error {
	if _, err := fileAccessLookupAccount(username); errors.Is(err, errFileAccessNoAccount) {
		return nil
	} else if err != nil {
		return fmt.Errorf("read the account %s: %w", username, err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	// Locked (no password matches) and expired (the account check refuses a
	// key and an FTP sign-in too).
	if out, err := fileAccessRun(ctx, nil, "usermod", "-L", "-e", "1", username); err != nil {
		return fmt.Errorf("lock the account %s: %v: %s", username, err, firstLine(string(out)))
	}
	if err := forgetFileAccessAccountLine(username); err != nil {
		return err
	}
	fileAccessMu.Lock()
	defer fileAccessMu.Unlock()
	if err := revokeFTPLoginsOfSite(ctx, username); err != nil {
		return fmt.Errorf("close the site's FTP logins: %w", err)
	}
	return nil
}
