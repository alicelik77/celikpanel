package main

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/fileaccess"
	"github.com/alicelik/celikpanel/internal/transport"
)

// Sign-in sessions end when the access ends (review A-M3): only the
// account's sign-in processes, told apart by their control group, never the
// site's own programs that run as the same account.
func TestFileAccessSessionProcessesAreToldApartByWhereTheyLive(t *testing.T) {
	const uid = 1001
	for _, c := range []struct {
		name    string
		process fileAccessProcess
		session bool
	}{
		{"an SSH session in its scope", fileAccessProcess{PID: 10, UIDs: []int{uid, uid, uid, uid}, CGroup: "/user.slice/user-1001.slice/session-7.scope"}, true},
		{"an SFTP session without logind (in the SSH server's unit)", fileAccessProcess{PID: 11, UIDs: []int{uid, uid, uid, uid}, CGroup: "/system.slice/ssh.service"}, true},
		{"an SSH session of a socket-started server", fileAccessProcess{PID: 12, UIDs: []int{uid, uid, uid, uid}, CGroup: "/system.slice/system-sshd.slice/sshd@3-10.0.0.1:22-10.0.0.2:5000.service"}, true},
		{"an FTP session", fileAccessProcess{PID: 13, UIDs: []int{uid, uid, uid, uid}, CGroup: "/system.slice/vsftpd.service"}, true},
		{"a background loop left by an SSH session", fileAccessProcess{PID: 14, UIDs: []int{uid, uid, uid, uid}, CGroup: "/user.slice/user-1001.slice/session-7.scope"}, true},
		{"the site's PHP worker", fileAccessProcess{PID: 20, UIDs: []int{uid, uid, uid, uid}, CGroup: "/celiksites.slice/celiksite-13.slice/celikphp-13.service"}, false},
		{"a shared PHP-FPM pool worker", fileAccessProcess{PID: 21, UIDs: []int{uid, uid, uid, uid}, CGroup: "/system.slice/php8.3-fpm.service"}, false},
		{"the site's Node.js program", fileAccessProcess{PID: 22, UIDs: []int{uid, uid, uid, uid}, CGroup: "/celiksites.slice/celiksite-13.slice/celikapp-13.service"}, false},
		{"a scheduled task", fileAccessProcess{PID: 23, UIDs: []int{uid, uid, uid, uid}, CGroup: "/celiksites.slice/celiksite-13.slice/celiktask-13-1.service"}, false},
		{"a cron job", fileAccessProcess{PID: 24, UIDs: []int{uid, uid, uid, uid}, CGroup: "/system.slice/cron.service"}, false},
		{"the account's service manager", fileAccessProcess{PID: 25, UIDs: []int{uid, uid, uid, uid}, CGroup: "/user.slice/user-1001.slice/user@1001.service/init.scope"}, false},
		{"the FTP server's own root process", fileAccessProcess{PID: 30, UIDs: []int{0, 0, 0, 0}, CGroup: "/system.slice/vsftpd.service"}, false},
		{"another account's SSH session", fileAccessProcess{PID: 31, UIDs: []int{1002, 1002, 1002, 1002}, CGroup: "/user.slice/user-1002.slice/session-9.scope"}, false},
		{"an FTP process that switched to the account", fileAccessProcess{PID: 32, UIDs: []int{0, uid, uid, uid}, CGroup: "/system.slice/vsftpd.service"}, true},
		{"a unit whose name only begins like the SSH server's", fileAccessProcess{PID: 33, UIDs: []int{uid, uid, uid, uid}, CGroup: "/system.slice/sshguard.service"}, false},
	} {
		if got := fileAccessSessionProcess(uid, c.process); got != c.session {
			t.Errorf("%s: session=%t, want %t", c.name, got, c.session)
		}
	}
}

// Ending the sessions signals exactly the session processes of the account,
// from a process list with a PHP worker, a Node program, an sshd session and
// an FTP session of the same account, and reads again until they are gone.
func TestEndFileAccessSessionsEndsOnlySessionProcesses(t *testing.T) {
	host := installFileAccessBareHost(t)
	_ = host
	fileAccessEndSessions = endFileAccessSignInSessions
	savedWait := fileAccessSessionWait
	fileAccessSessionWait = time.Millisecond
	t.Cleanup(func() { fileAccessSessionWait = savedWait })
	alive := map[int]fileAccessProcess{
		20: {PID: 20, UIDs: []int{1001, 1001, 1001, 1001}, CGroup: "/celiksites.slice/celiksite-13.slice/celikphp-13.service"},
		22: {PID: 22, UIDs: []int{1001, 1001, 1001, 1001}, CGroup: "/celiksites.slice/celiksite-13.slice/celikapp-13.service"},
		40: {PID: 40, UIDs: []int{1001, 1001, 1001, 1001}, CGroup: "/user.slice/user-1001.slice/session-3.scope"},
		41: {PID: 41, UIDs: []int{0, 1001, 1001, 1001}, CGroup: "/system.slice/vsftpd.service"},
	}
	var killed []int
	fileAccessProcesses = func() ([]fileAccessProcess, error) {
		var out []fileAccessProcess
		for _, p := range alive {
			out = append(out, p)
		}
		return out, nil
	}
	fileAccessKillProcess = func(p fileAccessProcess, uid int) error {
		killed = append(killed, p.PID)
		delete(alive, p.PID)
		return nil
	}
	if err := endFileAccessSignInSessions(context.Background(), "example_com"); err != nil {
		t.Fatal(err)
	}
	if len(killed) != 2 || (killed[0] != 40 && killed[0] != 41) || (killed[1] != 40 && killed[1] != 41) {
		t.Fatalf("ended %v, want exactly the SSH and FTP sessions", killed)
	}
	if _, ok := alive[20]; !ok {
		t.Fatal("the site's PHP worker was ended")
	}
	if _, ok := alive[22]; !ok {
		t.Fatal("the site's Node.js program was ended")
	}
	// A session that does not go is a typed failure.
	alive[42] = fileAccessProcess{PID: 42, UIDs: []int{1001, 1001, 1001, 1001}, CGroup: "/system.slice/ssh.service"}
	fileAccessKillProcess = func(fileAccessProcess, int) error { return nil }
	if err := endFileAccessSignInSessions(context.Background(), "example_com"); !errors.Is(err, errFileAccessSessionsOpen) {
		t.Fatalf("a session that stays: %v", err)
	}
}

// The session-ending step runs before the site's folder is detached and
// before anything of the root is removed, in each end of an access: access
// off, the command line off, a transfer's revocation (and a site's deletion,
// TestDeleteSiteEndsEveryProcessBeforeTheFolderIsForgotten). A failure stops
// the end as an incomplete change (D-053, 14 December 2026): every step that
// closes NEW sign-ins ran before it (the lock, the drop-in, FTP's own files),
// the answer says which closing applies, the state read from the server says
// the closing is not finished, and nothing of the root is removed.
func TestFileAccessEndsSessionsBeforeTheFolderIsDetached(t *testing.T) {
	for name, c := range map[string]struct {
		open    transport.ApplyFileAccessRequest
		end     transport.ApplyFileAccessRequest
		before  string
		closed  string
		closing string
	}{
		"access off": {transport.ApplyFileAccessRequest{Site: exampleSite, Enabled: true},
			transport.ApplyFileAccessRequest{Site: exampleSite, Enabled: false}, "systemctl disable --now celikpanel-files-example_com.service",
			transport.FileAccessClosedSignIn, transport.FileAccessClosedSignIn},
		"command line off": {transport.ApplyFileAccessRequest{Site: exampleSite, Enabled: true, SSH: true},
			transport.ApplyFileAccessRequest{Site: exampleSite, Enabled: true, SSH: false}, "remove-jail",
			transport.FileAccessClosedCommandLine, transport.FileAccessClosedCommandLine},
		"transfer": {transport.ApplyFileAccessRequest{Site: exampleSite, Enabled: true},
			transport.ApplyFileAccessRequest{Site: exampleSite, Enabled: false, RevokeCredentials: true}, "systemctl disable --now celikpanel-files-example_com.service",
			transport.FileAccessClosedCredentials, transport.FileAccessClosedSignIn},
	} {
		t.Run(name, func(t *testing.T) {
			fake := installFileAccessViewFake(t)
			host := fake.host
			if response := fileAccessApply(t, c.open); !response.Applied {
				t.Fatalf("open %+v", response)
			}
			host.commands = nil
			response := fileAccessApply(t, c.end)
			if !response.Applied {
				t.Fatalf("end %+v", response)
			}
			end, detach := host.index("end-sessions example_com"), host.index(c.before)
			if end < 0 || detach < 0 || end > detach {
				t.Fatalf("end-sessions=%d %s=%d: %v", end, c.before, detach, host.commands)
			}

			// A session that cannot be ended: the change is incomplete, typed
			// with the closing that applies, and nothing of the root is
			// removed.
			fake2 := installFileAccessViewFake(t)
			host2 := fake2.host
			if response := fileAccessApply(t, c.open); !response.Applied {
				t.Fatalf("open %+v", response)
			}
			host2.commands = nil
			host2.sessionsErr = errFileAccessSessionsOpen
			incomplete := fileAccessApply(t, c.end)
			if incomplete.Applied || incomplete.Refusal != "" || incomplete.Incomplete != transport.FileAccessIncompleteSessionsOpen ||
				incomplete.IncompleteClosed != c.closed {
				t.Fatalf("incomplete %+v", incomplete)
			}
			if host2.index("remove-jail") >= 0 || host2.index("remove-root") >= 0 || host2.index("systemctl disable --now celikpanel-files") >= 0 || fake2.mounts[examplePoint] == "" {
				t.Fatalf("something was removed while a session held the tree: %v", host2.commands)
			}
			// Every step that closes new sign-ins ran before the sessions
			// step: the drop-in, the account's change and FTP's own files.
			end2 := host2.index("end-sessions example_com")
			closings := []string{"write " + fileaccess.SSHDropInPath, "usermod"}
			if !c.end.Enabled {
				// The FTP account list no longer names the account.
				closings = append(closings, "write "+fileaccess.VsftpdUserList)
			}
			for _, closing := range closings {
				if at := host2.index(closing); at < 0 || at > end2 {
					t.Fatalf("%q at %d, sessions at %d: %v", closing, at, end2, host2.commands)
				}
			}
			// The state read from the server says the closing is not
			// finished: access is shown neither as open nor as fully closed.
			if incomplete.State.Account.Closing != c.closing {
				t.Fatalf("state closing %q, want %q", incomplete.State.Account.Closing, c.closing)
			}
			// The next attempt, once the session is gone, finishes the end.
			host2.sessionsErr = nil
			again := fileAccessApply(t, c.end)
			if !again.Applied || again.Incomplete != "" || again.State.Account.Closing != "" {
				t.Fatalf("again %+v", again)
			}
			if c.end.Enabled {
				if fake2.jailHere[exampleRoot] || host2.index("remove-jail") < 0 {
					t.Fatal("the jail stayed after the repeated save")
				}
			} else if left := fake2.leftBehind(); left != "" {
				t.Fatalf("left behind after the repeated close: %s", left)
			}
		})
	}
}

// fileAccessChangingCommands drops the readings (the state an answer
// carries) from a fake host's commands.
func fileAccessChangingCommands(commands []string) []string {
	var out []string
	for _, command := range commands {
		if !strings.HasPrefix(command, "sshd -T") && !strings.HasPrefix(command, "fail2ban-client status") {
			out = append(out, command)
		}
	}
	return out
}

// An access change for an account a deletion is removing is refused until
// the deletion is done (review A-M2 b).
func TestFileAccessIsRefusedWhileTheSiteIsBeingDeleted(t *testing.T) {
	fake := installFileAccessViewFake(t)
	release := holdFileAccessGoing("example_com")
	response := fileAccessApply(t, transport.ApplyFileAccessRequest{Site: exampleSite, Enabled: true})
	// Review MINOR 4: its own reason, not "the account is missing".
	if response.Applied || response.Refusal != transport.FileAccessRefusedSiteGoing || len(fake.prepared) != 0 {
		t.Fatalf("response %+v prepared %v", response, fake.prepared)
	}
	release()
	if response := fileAccessApply(t, transport.ApplyFileAccessRequest{Site: exampleSite, Enabled: true}); !response.Applied {
		t.Fatalf("after the deletion %+v", response)
	}
}

// File access proves the home's mark (D-053): a request whose domain id is
// not the one the home's mark holds (a later site of the same name) is
// refused for every action and changes nothing.
func TestFileAccessRefusesARequestForAnotherSiteOfTheSameName(t *testing.T) {
	for name, request := range map[string]transport.ApplyFileAccessRequest{
		"open":   {Site: exampleSite, Enabled: true, Password: "a long secret"},
		"close":  {Site: exampleSite, Enabled: false},
		"revoke": {Site: exampleSite, Enabled: false, RevokeCredentials: true},
	} {
		t.Run(name, func(t *testing.T) {
			fake := installFileAccessViewFake(t)
			host := fake.host
			if response := fileAccessApply(t, transport.ApplyFileAccessRequest{Site: exampleSite, Enabled: true}); !response.Applied {
				t.Fatalf("open %+v", response)
			}
			// The domain was deleted and added again by another customer: the
			// home now carries the new domain's id.
			host.marks["/var/www/celikpanel/sites/example.com"] = 77
			dropIn, keys := host.files[fileaccess.SSHDropInPath], host.files[fileaccess.KeysDir+"/example_com"]
			host.commands = nil
			response := fileAccessApply(t, request)
			// Review MINOR 11: a typed reason of its own.
			if response.Applied || response.Refusal != transport.FileAccessRefusedHomeNotProved {
				t.Fatalf("response %+v", response)
			}
			if changing := fileAccessChangingCommands(host.commands); len(changing) != 0 || host.files[fileaccess.SSHDropInPath] != dropIn || host.files[fileaccess.KeysDir+"/example_com"] != keys || fake.leftBehind() != "unit,root,mount" {
				t.Fatalf("something changed: %v left %s", changing, fake.leftBehind())
			}
			// A home without a mark is refused the same way.
			delete(host.marks, "/var/www/celikpanel/sites/example.com")
			if again := fileAccessApply(t, request); again.Applied || again.Refusal != transport.FileAccessRefusedHomeNotProved || !strings.Contains(again.Detail, "not proved") {
				t.Fatalf("no mark %+v", again)
			}
		})
	}
}
