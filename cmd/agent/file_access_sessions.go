package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Sign-in sessions end when the access ends (14 December 2026, review A-M3;
// docs/FILE-ACCESS-VIEW.md "The ends"). When file access or the command line
// is turned off and when a subscription passes to another customer, the
// account's OPEN sign-in sessions are ended before the
// site's folder is detached from its root and before anything there is
// removed: its SSH and SFTP sessions and the FTP server's processes that run
// as the account. The site's own programs run as the same account (its PHP
// service, its Node.js and service applications, its scheduled tasks) and
// are not touched: a process is told apart by where it lives (its control
// group: a sign-in session's own scope, the SSH server's unit, the FTP
// server's unit), never by the account alone. A session that cannot be ended
// is a typed failure of the step, and nothing is removed while it holds the
// tree. A site's deletion ends every process of the account instead, after
// it closed sign-in (site_account_close.go).
//
// Erişim bittiğinde açık oturumlar biter: SSH/SFTP oturumları ve hesap olarak
// çalışan FTP süreçleri. Sitenin kendi programları (PHP hizmeti, Node.js ve
// hizmet uygulamaları, zamanlanmış görevler) dokunulmadan kalır; süreç,
// hesabına göre değil yaşadığı denetim grubuna göre ayrılır.

// fileAccessProcess is one process as /proc shows it: its user ids (real,
// effective, saved, file system) and its control group path.
type fileAccessProcess struct {
	PID    int
	UIDs   []int
	CGroup string
	// Ended: the process has ended and waits only for its parent to read
	// its exit (a zombie with a single thread); it holds no file, folder or
	// mount. A zombie leader whose other threads still run is not ended.
	Ended bool
}

// errFileAccessSessionsOpen: a sign-in session of the account could not be
// ended.
var errFileAccessSessionsOpen = errors.New("an open sign-in session of the account could not be ended")

// Seams: production values, replaced by component tests.
var (
	// fileAccessProcesses lists the server's processes.
	fileAccessProcesses = listFileAccessProcesses
	// fileAccessKillProcess ends one process (SIGKILL) if it is still the
	// process that was listed.
	fileAccessKillProcess = killFileAccessProcess
	// fileAccessEndSessions is the step every end of an access calls before
	// the site's folder is detached; tests record its calls.
	fileAccessEndSessions = endFileAccessSignInSessions
	// fileAccessSessionWait is the pause between two readings while the
	// ended sessions go.
	fileAccessSessionWait = 100 * time.Millisecond
)

// fileAccessSessionUnits are the units whose processes of an account are
// sign-in sessions: the SSH server (Debian and Ubuntu name it ssh, other
// systems sshd; a socket-started server runs each connection in an instance)
// and the FTP server.
var fileAccessSessionUnits = []string{"ssh.service", "sshd.service", "vsftpd.service"}

// fileAccessSessionProcess says whether a process is an open sign-in session
// of the account uid: it runs as the account (any of its user ids) and lives
// in a sign-in session's own scope (session-<n>.scope), in the SSH server's
// unit (or an instance of it) or in the FTP server's unit. A process of the
// account anywhere else (the site's PHP service, its applications, its
// scheduled tasks, the account's own service manager) is not a session.
func fileAccessSessionProcess(uid int, process fileAccessProcess) bool {
	runsAs := false
	for _, id := range process.UIDs {
		runsAs = runsAs || id == uid
	}
	if !runsAs || uid <= 0 {
		return false
	}
	for _, part := range strings.Split(process.CGroup, "/") {
		switch {
		case strings.HasPrefix(part, "session-") && strings.HasSuffix(part, ".scope"):
			return true
		case part == "":
		default:
			for _, unit := range fileAccessSessionUnits {
				base := strings.TrimSuffix(unit, ".service")
				if part == unit || (strings.HasPrefix(part, base+"@") && strings.HasSuffix(part, ".service")) {
					return true
				}
			}
		}
	}
	return false
}

// endFileAccessSignInSessions ends every open sign-in session of the account
// and reads again until none is left (bounded). The site's own programs are
// left running.
func endFileAccessSignInSessions(ctx context.Context, username string) error {
	account, err := fileAccessLookupAccount(username)
	if errors.Is(err, errFileAccessNoAccount) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read the account %s: %w", username, err)
	}
	if account.UID < 1000 {
		return fmt.Errorf("refusing to end the sessions of %s (uid %d)", username, account.UID)
	}
	for attempt := 0; attempt < 30; attempt++ {
		processes, err := fileAccessProcesses()
		if err != nil {
			return fmt.Errorf("%w: list the processes: %v", errFileAccessSessionsOpen, err)
		}
		var open []fileAccessProcess
		for _, process := range processes {
			if fileAccessSessionProcess(account.UID, process) {
				open = append(open, process)
			}
		}
		if len(open) == 0 {
			return nil
		}
		for _, process := range open {
			if err := fileAccessKillProcess(process, account.UID); err != nil {
				return fmt.Errorf("%w: process %d: %v", errFileAccessSessionsOpen, process.PID, err)
			}
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("%w: %v", errFileAccessSessionsOpen, ctx.Err())
		case <-time.After(fileAccessSessionWait):
		}
	}
	return fmt.Errorf("%w: a session of %s is still there", errFileAccessSessionsOpen, username)
}
