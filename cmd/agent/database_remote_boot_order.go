package main

import (
	"errors"
	"log"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/alicelik/celikpanel/internal/dbremote"
	"github.com/alicelik/celikpanel/internal/transport"
)

// The address filter's guard timer after an update (alpha.151, boot ordering).
//
// alpha.129 to alpha.150 wrote celikpanel-database-remote-firewall.timer with
// default dependencies; with the filter's service ordered before
// network-pre.target that closed an ordering cycle on cloud images
// (dbremote.NFTTimer). The corrected text reaches a server that already has
// the earlier one by itself, at the Agent's start, without a change of the
// rules (the ordinary writer runs only inside a full apply):
//
//   - only a file byte-identical to an earlier CelikPanel text is replaced
//     (dbremote.NFTTimerEarlierRenderings); a text the server's owner changed
//     is left as it is (D-022) and the status read says so, so the panel
//     shows one line for the administrator; no file: nothing is done;
//   - the replacement is the file, written atomically, and one
//     `systemctl daemon-reload`. Nothing is started, stopped, restarted,
//     enabled or loaded: the filter's table, its file, the service, the
//     timer's run and the databases are not touched, so the filter is never
//     unloaded. The corrected ordering is what systemd uses at the next boot
//     (the reload only makes the running manager read the same text);
//   - it waits while the panel's own update has not finished (the moves'
//     gate, siteMoveUpdateState) and while systemd does not answer; a boot
//     that stays "starting" (the very fault this corrects) is waited for
//     dbRemoteTimerStartingGrace, then the file is corrected anyway so the
//     next boot does not repeat it;
//   - it holds the remote access lock and the filter's lock, so it never
//     interleaves with an apply or the guard script, and it never starts an
//     apply. Safe at every start: the second start finds the current text.
//
// Uzak erişim süzgecinin zamanlayıcısı güncellemeden sonra kendiliğinden
// düzeltilir: yalnız CelikPanel'in önceki metniyle bayt bayt aynı dosya
// değişir, sahibin değiştirdiği dosyaya dokunulmaz; süzgeç hiç kaldırılmaz.

var (
	// dbRemoteTimerUpgradeWindow bounds the wait of one Agent start; the
	// update's request records stop counting after 31 minutes by themselves.
	dbRemoteTimerUpgradeWindow   = 45 * time.Minute
	dbRemoteTimerUpgradeInterval = 10 * time.Second
	// dbRemoteTimerStartingGrace: how long a boot that still says
	// "starting" is waited for before the file is corrected anyway.
	dbRemoteTimerStartingGrace = 3 * time.Minute
	// dbRemoteTimerUpdateState is the update's gate (tests replace it).
	dbRemoteTimerUpdateState = func() string { return siteMoveUpdateState() }
	// dbRemoteTimerSystemdState answers `systemctl is-system-running`'s
	// state, "" when systemd did not answer (tests replace it).
	dbRemoteTimerSystemdState = func() string {
		out, _ := databaseRemoteRun("systemctl", []string{"is-system-running"}, "")
		return strings.TrimSpace(firstLine(string(out)))
	}
	dbRemoteTimerUpgradeOnce sync.Once
)

// startDatabaseRemoteTimerUpgrade runs the step once per Agent process, in
// the background: the Agent's socket does not wait for it.
func startDatabaseRemoteTimerUpgrade() {
	dbRemoteTimerUpgradeOnce.Do(func() {
		go runDatabaseRemoteTimerUpgrade(time.Now(), time.Sleep)
	})
}

// runDatabaseRemoteTimerUpgrade repeats the attempt until it is decided or
// the window closes.
func runDatabaseRemoteTimerUpgrade(started time.Time, sleep func(time.Duration)) {
	logged := ""
	for {
		decided, waiting := upgradeDatabaseRemoteTimerAttempt(time.Since(started))
		if decided {
			return
		}
		if waiting != logged {
			log.Printf("database remote access: the filter's timer is checked once %s", waiting)
			logged = waiting
		}
		if time.Since(started) >= dbRemoteTimerUpgradeWindow {
			log.Printf("database remote access: the filter's timer was not checked within %s (%s); the next Agent start tries again", dbRemoteTimerUpgradeWindow, waiting)
			return
		}
		sleep(dbRemoteTimerUpgradeInterval)
	}
}

// upgradeDatabaseRemoteTimerAttempt is one attempt: decided when there is
// nothing more to do this start, else what it waits for.
func upgradeDatabaseRemoteTimerAttempt(waited time.Duration) (decided bool, waiting string) {
	if state := dbRemoteTimerUpdateState(); state != "" {
		return false, "the panel's update has finished (" + state + ")"
	}
	switch state := dbRemoteTimerSystemdState(); {
	case state == "running" || state == "degraded":
	case state == "starting" && waited >= dbRemoteTimerStartingGrace:
		// The fault this corrects keeps a boot "starting": correct the file
		// for the next boot rather than wait for a boot that cannot end.
	default:
		if state == "" {
			state = "no answer"
		}
		return false, "systemd has finished starting (now: " + state + ")"
	}
	databaseRemoteMu.Lock()
	defer databaseRemoteMu.Unlock()
	unlock, err := databaseRemoteLockFilter()
	if err != nil {
		return false, "the filter's lock is free (" + err.Error() + ")"
	}
	defer unlock()
	path := databaseRemoteFilterFiles.timerPath
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return true, ""
	}
	if err != nil {
		log.Printf("database remote access: the filter's timer %s could not be read (%v); it is left as it is", path, err)
		return true, ""
	}
	switch dbremote.ClassifyNFTTimer(raw) {
	case dbremote.NFTTimerEarlier:
	case dbremote.NFTTimerOwnerCycle:
		log.Printf("database remote access: %s was changed outside CelikPanel and still keeps its default dependencies; it is left as it is (the panel shows what to do)", path)
		return true, ""
	default:
		return true, ""
	}
	if err := secureWriteConfig(path, []byte(dbremote.NFTTimer()), 0o644); err != nil {
		log.Printf("database remote access: the corrected filter timer could not be written to %s (%v); the earlier text stays until the next Agent start", path, err)
		return true, ""
	}
	if out, err := databaseRemoteRun("systemctl", []string{"daemon-reload"}, ""); err != nil {
		log.Printf("database remote access: %s was corrected, but systemctl daemon-reload failed (%s); systemd uses the corrected text at the next boot", path, firstLine(string(out)))
		return true, ""
	}
	log.Printf("database remote access: %s was CelikPanel's earlier text and is corrected (no default dependencies, so no ordering cycle at boot); nothing was restarted and the filter stayed loaded", path)
	return true, ""
}

// databaseRemoteFilterTimerState is the status read's word for the timer
// file (transport.DatabaseRemoteResponse FilterTimer). The caller holds
// databaseRemoteMu. It reads only.
func databaseRemoteFilterTimerState() string {
	raw, err := os.ReadFile(databaseRemoteFilterFiles.timerPath)
	if errors.Is(err, os.ErrNotExist) {
		return ""
	}
	if err != nil {
		return transport.DatabaseRemoteFilterTimerUnreadable
	}
	switch dbremote.ClassifyNFTTimer(raw) {
	case dbremote.NFTTimerEarlier:
		return transport.DatabaseRemoteFilterTimerEarlier
	case dbremote.NFTTimerOwnerCycle:
		return transport.DatabaseRemoteFilterTimerOwnerChanged
	}
	return ""
}

// databaseRemoteTimerIsOwners: the timer file holds a text that is not
// CelikPanel's (neither the current nor an earlier one). The ordinary writer
// then leaves it as it is (D-022).
func databaseRemoteTimerIsOwners(path string) bool {
	raw, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	switch dbremote.ClassifyNFTTimer(raw) {
	case dbremote.NFTTimerOwnerCycle, dbremote.NFTTimerOwnerSafe:
		return true
	}
	return false
}
