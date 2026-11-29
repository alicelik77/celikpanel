package main

import (
	"errors"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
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
//   - it waits while the panel's own update can still return the server to
//     the release it ran before (the moves' gate, siteMoveUpdateState:
//     "update_running" and "update_unreadable"), and while systemd does not
//     answer; a boot that stays "starting" (the very fault this corrects) is
//     waited for dbRemoteTimerStartingGrace, then the file is corrected
//     anyway so the next boot does not repeat it. It does not wait on
//     "update_finishing" (fix round, review finding 4): only an update's
//     scheduler-restore.pending is left, the update is installed and
//     complete, and the recovery runner only repeats turning Certbot's
//     renewal back on, forward (release-recovery-runner.sh,
//     update:scheduler -> ACTION=update); that marker can linger while the
//     owner's Certbot scheduler cannot be switched on, and nothing of it
//     can return the server;
//   - it does not give up while the file is CelikPanel's earlier text or
//     cannot be read (fix round, review finding 4): a write that fails (a
//     full or read-only /etc) is tried again, at once every
//     dbRemoteTimerUpgradeInterval while it waits for the update or the
//     boot during the first dbRemoteTimerUpgradeWindow, then (and after a
//     failed write) every dbRemoteTimerSlowInterval for as long as the Agent
//     runs; each try begins with one read of the file and ends there when
//     the file is no longer the earlier text. The status read says when the
//     earlier text is still there after a failed write or after
//     dbRemoteTimerUncorrectedAfter (FilterTimer "uncorrected"), so the
//     administrator is told;
//   - it holds the remote access lock and the filter's lock, so it never
//     interleaves with an apply or the guard script, and it never starts an
//     apply. Safe at every start: the second start finds the current text.
//
// Uzak erişim süzgecinin zamanlayıcısı güncellemeden sonra kendiliğinden
// düzeltilir: yalnız CelikPanel'in önceki metniyle bayt bayt aynı dosya
// değişir, sahibin değiştirdiği dosyaya dokunulmaz; süzgeç hiç kaldırılmaz.
// Yazılamazsa vazgeçmez, yavaşça yeniden dener ve yönetici bilgilendirilir.

var (
	// dbRemoteTimerUpgradeWindow is how long the step tries at the fast
	// pace while it waits for the update or the boot; the update's request
	// records stop counting after 31 minutes by themselves.
	dbRemoteTimerUpgradeWindow   = 45 * time.Minute
	dbRemoteTimerUpgradeInterval = 10 * time.Second
	// dbRemoteTimerSlowInterval is the pace after the first window and
	// after a write that failed, for as long as the Agent runs.
	dbRemoteTimerSlowInterval = 10 * time.Minute
	// dbRemoteTimerUncorrectedAfter: the earlier text still there this long
	// after this Agent first saw it is said to the administrator.
	dbRemoteTimerUncorrectedAfter = time.Hour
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
	dbRemoteTimerNow = time.Now
	// dbRemoteTimerWrite writes the corrected file atomically (tests make it fail).
	dbRemoteTimerWrite = secureWriteConfig
	// dbRemoteTimerLoop: whether the Agent's start has run the step, and
	// whether its loop runs now.
	dbRemoteTimerLoop struct{ started, running atomic.Bool }
	// dbRemoteTimerProgress is what this Agent knows of its correction, for
	// the status read: since when it has seen CelikPanel's earlier text, and
	// whether its last write of the corrected text failed.
	dbRemoteTimerProgress struct {
		mu           sync.Mutex
		earlierSince time.Time
		writeFailed  bool
	}
)

// noteDatabaseRemoteTimer records what was found of the file: earlier says
// whether it is CelikPanel's earlier text; failed is the outcome of a write
// of the corrected text (nil when none was tried). It answers whether the
// administrator is to be told.
func noteDatabaseRemoteTimer(earlier bool, failed *bool) bool {
	p := &dbRemoteTimerProgress
	p.mu.Lock()
	defer p.mu.Unlock()
	if !earlier {
		p.earlierSince, p.writeFailed = time.Time{}, false
		return false
	}
	now := dbRemoteTimerNow()
	if p.earlierSince.IsZero() {
		p.earlierSince = now
	}
	if failed != nil {
		p.writeFailed = *failed
	}
	return p.writeFailed || now.Sub(p.earlierSince) >= dbRemoteTimerUncorrectedAfter
}

// startDatabaseRemoteTimerUpgrade runs the step at the Agent's start, in the
// background: the Agent's socket does not wait for it.
func startDatabaseRemoteTimerUpgrade() {
	dbRemoteTimerLoop.started.Store(true)
	resumeDatabaseRemoteTimerUpgrade()
}

// resumeDatabaseRemoteTimerUpgrade runs the step again when it is not
// running: the status read calls it whenever it finds the earlier text or an
// unreadable file, so the step tries again by itself whatever happened since
// it last ended. One loop at a time; nothing before the Agent's start
// (tests never start it).
func resumeDatabaseRemoteTimerUpgrade() {
	if !dbRemoteTimerLoop.started.Load() || !dbRemoteTimerLoop.running.CompareAndSwap(false, true) {
		return
	}
	go func() {
		defer dbRemoteTimerLoop.running.Store(false)
		runDatabaseRemoteTimerUpgrade(time.Now(), time.Now, func(d time.Duration) bool {
			time.Sleep(d)
			return true
		})
	}()
}

// runDatabaseRemoteTimerUpgrade repeats the attempt until it is decided:
// at the fast pace while it waits during the first window, then (and after a
// write that failed) at the slow pace, for as long as the Agent runs. sleep
// answers false only in tests, to end the loop.
func runDatabaseRemoteTimerUpgrade(started time.Time, now func() time.Time, sleep func(time.Duration) bool) {
	logged, failedLogged, slow := "", "", false
	for {
		decided, waiting, failure := upgradeDatabaseRemoteTimerAttempt(now().Sub(started))
		if decided {
			return
		}
		if failure != "" && failure != failedLogged {
			log.Printf("database remote access: the corrected filter timer could not be written to %s (%s); the earlier text stays, and CelikPanel tries again every %s (the panel tells the administrator)",
				databaseRemoteFilterFiles.timerPath, failure, dbRemoteTimerSlowInterval)
			failedLogged = failure
		}
		if waiting != "" && waiting != logged {
			log.Printf("database remote access: the filter's timer is checked once %s", waiting)
			logged = waiting
		}
		if !slow && (failure != "" || now().Sub(started) >= dbRemoteTimerUpgradeWindow) {
			if failure == "" {
				log.Printf("database remote access: the filter's timer was not corrected within %s (%s); CelikPanel keeps trying every %s", dbRemoteTimerUpgradeWindow, waiting, dbRemoteTimerSlowInterval)
			}
			slow = true
		}
		pace := dbRemoteTimerUpgradeInterval
		if slow {
			pace = dbRemoteTimerSlowInterval
		}
		if !sleep(pace) {
			return
		}
	}
}

// The timer file as the step and the status read find it.
const (
	dbRemoteTimerAbsent     = "absent"
	dbRemoteTimerUnreadable = "unreadable"
)

// readDatabaseRemoteTimer is one read of the timer file: its class
// (dbremote.ClassifyNFTTimer's, or dbRemoteTimerAbsent, or
// dbRemoteTimerUnreadable with the error). A symlink to /dev/null reads as
// empty: dbremote.NFTTimerMasked, the owner's decision (fix round, review
// finding 5).
//
// The owner's drop-ins (*.conf) in /etc/systemd/system are read with the
// file in systemd's own order (second fix round, review finding 2c; systemd
// v257 src/shared/dropin.c unit_file_find_dirs and
// unit_file_find_dropin_paths, src/basic/conf-files.c files_add and
// copy_and_sort_files_from_hashmap): the folders are the timer's own
// celikpanel-database-remote-firewall.timer.d/ and then its name's prefix
// folders, the more specific first (celikpanel-database-remote-.timer.d/,
// celikpanel-database-.timer.d/, celikpanel-.timer.d/); a file name found in
// an earlier folder hides the same name in a later one; the files are then
// applied in the order of their names, the last DefaultDependencies
// assignment counting. A current or owner's text whose effective
// DefaultDependencies is on, or with a drop-in that holds an After= or a
// line ending in a backslash (dbremote.UnitMayOrderAfter), is
// dbremote.NFTTimerOwnerCycle; an owner's text that a drop-in turns off is
// dbremote.NFTTimerOwnerSafe only when neither the text nor any drop-in may
// order it after something. A drop-in folder or file that cannot be read is
// dbRemoteTimerUnreadable (the line rather than silence). Drop-ins
// elsewhere (/run/systemd/system, /usr/lib/systemd/system, the top-level
// timer.d/ of every timer) are not read.
func readDatabaseRemoteTimer() (string, error) {
	path := databaseRemoteFilterFiles.timerPath
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return dbRemoteTimerAbsent, nil
	}
	if err != nil {
		return dbRemoteTimerUnreadable, err
	}
	class := dbremote.ClassifyNFTTimer(raw)
	switch class {
	case dbremote.NFTTimerCurrent, dbremote.NFTTimerOwnerSafe, dbremote.NFTTimerOwnerCycle:
	default:
		// Masked: no drop-in applies. Earlier: the step replaces the file;
		// the drop-ins count at the next read.
		return class, nil
	}
	off, unsure := true, false
	if class != dbremote.NFTTimerCurrent {
		off = dbremote.UnitTurnsOffDefaultDependencies(string(raw))
		unsure = dbremote.UnitMayOrderAfter(string(raw))
	}
	dropIns := map[string]string{}
	for _, dir := range databaseRemoteTimerDropInDirs(path) {
		entries, err := os.ReadDir(dir)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return dbRemoteTimerUnreadable, err
		}
		for _, entry := range entries {
			if _, hidden := dropIns[entry.Name()]; !hidden && strings.HasSuffix(entry.Name(), ".conf") {
				dropIns[entry.Name()] = filepath.Join(dir, entry.Name())
			}
		}
	}
	names := make([]string, 0, len(dropIns))
	for name := range dropIns {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		text, err := os.ReadFile(dropIns[name])
		if err != nil {
			return dbRemoteTimerUnreadable, err
		}
		if set, dropInOff := dbremote.UnitDefaultDependencies(string(text)); set {
			off = dropInOff
		}
		unsure = unsure || dbremote.UnitMayOrderAfter(string(text))
	}
	switch {
	case !off || unsure:
		return dbremote.NFTTimerOwnerCycle, nil
	case class == dbremote.NFTTimerOwnerCycle:
		return dbremote.NFTTimerOwnerSafe, nil
	}
	return class, nil
}

// databaseRemoteTimerDropInDirs are the timer's drop-in folders in
// /etc/systemd/system in systemd's order: its own <name>.d, then the prefix
// folders of its name, the more specific first ("a-b-c.timer" has
// a-b-.timer.d and a-.timer.d).
func databaseRemoteTimerDropInDirs(path string) []string {
	dir, name := filepath.Split(path)
	dirs := []string{path + ".d"}
	stem, suffix, ok := strings.Cut(name, ".")
	if !ok {
		return dirs
	}
	stem = strings.TrimSuffix(stem, "-")
	for {
		i := strings.LastIndex(stem, "-")
		if i <= 0 {
			return dirs
		}
		stem = stem[:i]
		dirs = append(dirs, filepath.Join(dir, stem+"-."+suffix+".d"))
	}
}

// upgradeDatabaseRemoteTimerAttempt is one attempt: decided when there is
// nothing more to do, else what it waits for (waiting) or why the corrected
// text could not be written (failure). It begins with one read of the file.
func upgradeDatabaseRemoteTimerAttempt(waited time.Duration) (decided bool, waiting, failure string) {
	path := databaseRemoteFilterFiles.timerPath
	switch class, err := readDatabaseRemoteTimer(); class {
	case dbremote.NFTTimerEarlier:
		noteDatabaseRemoteTimer(true, nil)
	case dbRemoteTimerUnreadable:
		noteDatabaseRemoteTimer(false, nil)
		return false, "the file can be read (" + err.Error() + ")", ""
	default:
		noteDatabaseRemoteTimer(false, nil)
		if class == dbremote.NFTTimerOwnerCycle {
			log.Printf("database remote access: %s was changed outside CelikPanel and still keeps its default dependencies; it is left as it is (the panel shows what to do)", path)
		}
		return true, "", ""
	}
	// Only while the update can still return the server (update_running,
	// update_unreadable); not on update_finishing, which is complete.
	if state := dbRemoteTimerUpdateState(); state != "" && state != "update_finishing" {
		return false, "the panel's update has finished (" + state + ")", ""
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
		return false, "systemd has finished starting (now: " + state + ")", ""
	}
	databaseRemoteMu.Lock()
	defer databaseRemoteMu.Unlock()
	unlock, err := databaseRemoteLockFilter()
	if err != nil {
		return false, "the filter's lock is free (" + err.Error() + ")", ""
	}
	defer unlock()
	// Again under the locks: an apply may have written the file meanwhile.
	if class, _ := readDatabaseRemoteTimer(); class != dbremote.NFTTimerEarlier {
		noteDatabaseRemoteTimer(false, nil)
		return class != dbRemoteTimerUnreadable, "", ""
	}
	if err := dbRemoteTimerWrite(path, []byte(dbremote.NFTTimer()), 0o644); err != nil {
		failed := true
		noteDatabaseRemoteTimer(true, &failed)
		return false, "", err.Error()
	}
	noteDatabaseRemoteTimer(false, nil)
	if out, err := databaseRemoteRun("systemctl", []string{"daemon-reload"}, ""); err != nil {
		log.Printf("database remote access: %s was corrected, but systemctl daemon-reload failed (%s); systemd uses the corrected text at the next boot", path, firstLine(string(out)))
		return true, "", ""
	}
	log.Printf("database remote access: %s was CelikPanel's earlier text and is corrected (no default dependencies, so no ordering cycle at boot); nothing was restarted and the filter stayed loaded", path)
	return true, "", ""
}

// databaseRemoteFilterTimerState is the status read's word for the timer
// file (transport.DatabaseRemoteResponse FilterTimer). The caller holds
// databaseRemoteMu. It reads only.
//
// The words the panel shows a line for (owner_changed, uncorrected,
// unreadable) are answered only while the filter's service unit file exists
// (second fix round, review finding 1). The cycle runs through that service:
// it is ordered Before=network-pre.target and the timer Before= the service
// it starts, so with the timer after sysinit.target the boot's order loops.
// Without the unit the timer has nothing to start and no edge to the
// network: it can close no cycle, and nothing of CelikPanel pulls it into a
// boot (the last rule's removal stopped and disabled it and deleted the
// unit; an owner's timer file is left where it is). The line would then be
// false for as long as the file exists, so the word is not given; CelikPanel's
// earlier text still reads "earlier", which is no line. When the unit's
// existence itself cannot be read (any error but "does not exist"), the word
// is given: the line rather than silence. The start-up step is not changed
// by this.
func databaseRemoteFilterTimerState() string {
	word := databaseRemoteFilterTimerWord()
	switch word {
	case transport.DatabaseRemoteFilterTimerOwnerChanged, transport.DatabaseRemoteFilterTimerUncorrected, transport.DatabaseRemoteFilterTimerUnreadable:
		if _, err := os.Stat(databaseRemoteFilterFiles.unitPath); errors.Is(err, os.ErrNotExist) {
			if word == transport.DatabaseRemoteFilterTimerUncorrected {
				return transport.DatabaseRemoteFilterTimerEarlier
			}
			return ""
		}
	}
	return word
}

// databaseRemoteFilterTimerWord is the word for the timer file alone.
func databaseRemoteFilterTimerWord() string {
	switch class, _ := readDatabaseRemoteTimer(); class {
	case dbremote.NFTTimerEarlier:
		resumeDatabaseRemoteTimerUpgrade()
		if noteDatabaseRemoteTimer(true, nil) {
			return transport.DatabaseRemoteFilterTimerUncorrected
		}
		return transport.DatabaseRemoteFilterTimerEarlier
	case dbRemoteTimerUnreadable:
		resumeDatabaseRemoteTimerUpgrade()
		noteDatabaseRemoteTimer(false, nil)
		return transport.DatabaseRemoteFilterTimerUnreadable
	case dbremote.NFTTimerOwnerCycle:
		noteDatabaseRemoteTimer(false, nil)
		return transport.DatabaseRemoteFilterTimerOwnerChanged
	}
	noteDatabaseRemoteTimer(false, nil)
	return ""
}

// databaseRemoteTimerIsOwners: the timer file holds a text that is not
// CelikPanel's (neither the current nor an earlier one), or it is masked (a
// symlink to /dev/null or an empty file). The ordinary writer then leaves it
// as it is (D-022).
func databaseRemoteTimerIsOwners(path string) bool {
	raw, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	switch dbremote.ClassifyNFTTimer(raw) {
	case dbremote.NFTTimerOwnerCycle, dbremote.NFTTimerOwnerSafe, dbremote.NFTTimerMasked:
		return true
	}
	return false
}

// databaseRemoteTimerMasked: the timer file is masked by the server's owner.
func databaseRemoteTimerMasked(path string) bool {
	raw, err := os.ReadFile(path)
	return err == nil && dbremote.ClassifyNFTTimer(raw) == dbremote.NFTTimerMasked
}
