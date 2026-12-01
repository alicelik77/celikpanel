package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// alpha.153 lab (30 Nov 2026): a decision taken while Postfix's own
// submission smtpd held master's listening socket called Postfix "a program
// other than Postfix" and took the sites' submission exception away until
// the next Panel start. These tests read a fake /proc (procRoot) through the
// real listener scan.

// submissionProcess is one fake process: its parent, command and the socket
// inodes it holds.
type submissionProcess struct {
	pid, ppid int
	comm      string
	sockets   []string
}

// fakeSubmissionProc writes net/tcp (587 on inode 4242, 465 on 4343, plus a
// port 25 listener and an established 587 connection that do not count),
// net/tcp6 (465 on inode 4545, listed only when a process holds it: a
// listening socket without holder is "unknown") and the processes, and
// points procRoot at it.
func fakeSubmissionProc(t *testing.T, procs ...submissionProcess) string {
	t.Helper()
	root := filepath.Join(t.TempDir(), "proc")
	tcp6 := "  sl  local_address                         remote_address                        st tx_queue rx_queue tr tm->when retrnsmt   uid  timeout inode\n"
	for _, p := range procs {
		if slices.Contains(p.sockets, "4545") {
			tcp6 += "   0: 00000000000000000000000000000000:01D1 00000000000000000000000000000000:0000 0A 00000000:00000000 00:00000000 00000000     0        0 4545 1 0000000000000000 100 0 0 10 0\n"
			break
		}
	}
	tcp := "  sl  local_address rem_address   st tx_queue rx_queue tr tm->when retrnsmt   uid  timeout inode\n" +
		"   0: 00000000:024B 00000000:0000 0A 00000000:00000000 00:00000000 00000000     0        0 4242 1 0000000000000000 100 0 0 10 0\n" +
		"   1: 00000000:01D1 00000000:0000 0A 00000000:00000000 00:00000000 00000000     0        0 4343 1 0000000000000000 100 0 0 10 0\n" +
		"   2: 00000000:0019 00000000:0000 0A 00000000:00000000 00:00000000 00000000     0        0 2525 1 0000000000000000 100 0 0 10 0\n" +
		"   3: 0100007F:024B 0100007F:C350 01 00000000:00000000 00:00000000 00000000     0        0 7777 1 0000000000000000 20 4 30 10 -1\n"
	writeTaskFile(t, filepath.Join(root, "net", "tcp"), tcp)
	writeTaskFile(t, filepath.Join(root, "net", "tcp6"), tcp6)
	for _, p := range procs {
		dir := filepath.Join(root, fmt.Sprint(p.pid))
		writeTaskFile(t, filepath.Join(dir, "stat"), fmt.Sprintf("%d (%s) S %d %d %d 0 -1 4194560 100 0 0 0 0 0 0 0 20 0 1 0 100 1000 100\n", p.pid, p.comm, p.ppid, p.pid, p.pid))
		if err := os.MkdirAll(filepath.Join(dir, "fd"), 0o755); err != nil {
			t.Fatal(err)
		}
		for i, inode := range append([]string{"1", "7777", "2525"}, p.sockets...) {
			if err := os.Symlink("socket:["+inode+"]", filepath.Join(dir, "fd", fmt.Sprint(3+i))); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.Symlink("/dev/null", filepath.Join(dir, "fd", "0")); err != nil {
			t.Fatal(err)
		}
	}
	procRoot = root
	return root
}

// useOursPostconf answers postconf as on a server with CelikPanel's own,
// unchanged submission entries (as TestSubmissionExceptionOnlyForCelikPanelsOwnEntries).
func useOursPostconf(t *testing.T) {
	t.Helper()
	oldPostconf, oldListeners, oldRoot, oldStat := siteSubmissionPostconf, siteSubmissionListeners, procRoot, submissionHolderStat
	t.Cleanup(func() {
		siteSubmissionPostconf, siteSubmissionListeners, procRoot, submissionHolderStat = oldPostconf, oldListeners, oldRoot, oldStat
	})
	siteSubmissionListeners = submissionListeners
	master := "smtp inet n - y - - smtpd\nsubmission inet n - y - - smtpd\n  -o syslog_name=postfix/submission\nsmtps inet n - y - - smtpd\npickup unix n - y 60 1 pickup\n"
	var params strings.Builder
	for _, s := range submissionServices {
		params.WriteString(s + "/inet/smtpd_client_restrictions = permit_sasl_authenticated,reject\n" +
			s + "/inet/smtpd_sasl_auth_enable = yes\n" +
			s + "/inet/smtpd_recipient_restrictions = reject_sender_login_mismatch,permit_sasl_authenticated,reject\n" +
			s + "/inet/smtpd_sender_login_maps = regexp:/etc/postfix/celikpanel_login_maps\n")
	}
	siteSubmissionPostconf = func(args ...string) ([]byte, error) {
		switch args[0] {
		case "-M":
			return []byte(master), nil
		case "-P":
			return []byte(params.String()), nil
		case "-F":
			name := strings.TrimSuffix(args[1], "/inet")
			return []byte(name + "/inet/service = " + name + "\n" + name + "/inet/type = inet\n" + name + "/inet/private = n\n" + name + "/inet/unprivileged = -\n" +
				name + "/inet/chroot = y\n" + name + "/inet/wakeup = -\n" + name + "/inet/process_limit = -\n" + name + "/inet/command = smtpd\n"), nil
		}
		return nil, errors.New("unexpected")
	}
}

var submissionTestMaster = submissionProcess{pid: 1200, ppid: 1, comm: "master", sockets: []string{"4242", "4343"}}

// TestSubmissionPostfixChildIsPostfixsOwn: master and the smtpd it started
// for the submission service, holding master's listening socket, are
// Postfix's own: the exception stays (on bf7af8985: "owner", "a program
// other than Postfix listens on 465 or 587 (smtpd)").
func TestSubmissionPostfixChildIsPostfixsOwn(t *testing.T) {
	useOursPostconf(t)
	fakeSubmissionProc(t, submissionTestMaster,
		submissionProcess{pid: 1300, ppid: 1200, comm: "smtpd", sockets: []string{"4242"}},
		submissionProcess{pid: 1301, ppid: 1200, comm: "smtpd", sockets: []string{"4343"}},
		// Postfix's other children (pickup, qmgr) hold no submission socket.
		submissionProcess{pid: 1302, ppid: 1200, comm: "qmgr"},
		// A site's process holds a connection to 587, not the listener.
		submissionProcess{pid: 5000, ppid: 4999, comm: "php"},
	)
	if state, why := siteSubmissionState(); state != transport.MailSubmissionOurs {
		t.Fatalf("master and its submission smtpd: %s %q", state, why)
	}
}

// TestSubmissionForeignHoldersStayTheOwners: everything that is not master or
// a child of the master holding the same socket stays the owner's, and the
// reason names it.
func TestSubmissionForeignHoldersStayTheOwners(t *testing.T) {
	cases := map[string]struct {
		procs []submissionProcess
		named string
	}{
		// A program merely named smtpd whose parent is not a holder (an
		// orphan after master went is the same case).
		"smtpd_not_masters_child": {[]submissionProcess{submissionTestMaster, {pid: 1400, ppid: 1, comm: "smtpd", sockets: []string{"4242"}}}, "smtpd"},
		// Its parent is named master but does not hold the socket.
		"child_of_a_master_without_the_socket": {[]submissionProcess{submissionTestMaster,
			{pid: 1500, ppid: 1, comm: "master"},
			{pid: 1501, ppid: 1500, comm: "smtpd", sockets: []string{"4242"}}}, "smtpd"},
		// The child holds a listening socket its master does not hold.
		"child_holds_another_socket": {[]submissionProcess{{pid: 1200, ppid: 1, comm: "master", sockets: []string{"4242"}},
			{pid: 1300, ppid: 1200, comm: "smtpd", sockets: []string{"4343"}}}, "smtpd"},
		// A foreign program beside master, and the children it forks.
		"stunnel_beside_master": {[]submissionProcess{submissionTestMaster,
			{pid: 1600, ppid: 1, comm: "stunnel4", sockets: []string{"4545"}},
			{pid: 1601, ppid: 1600, comm: "stunnel4", sockets: []string{"4545"}}}, "stunnel4"},
		"msmtpd_beside_master_and_child": {[]submissionProcess{submissionTestMaster,
			{pid: 1300, ppid: 1200, comm: "smtpd", sockets: []string{"4242"}},
			{pid: 1700, ppid: 1, comm: "msmtpd", sockets: []string{"4545"}}}, "msmtpd"},
		// No master at all (Postfix stopped, its last smtpd still there).
		"orphan_smtpd_only": {[]submissionProcess{{pid: 1300, ppid: 1, comm: "smtpd", sockets: []string{"4242", "4343"}}}, "smtpd"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			useOursPostconf(t)
			fakeSubmissionProc(t, c.procs...)
			state, why := siteSubmissionState()
			if state != transport.MailSubmissionOwner || why != "a program other than Postfix listens on 465 or 587 ("+c.named+")" {
				t.Fatalf("%s %q", state, why)
			}
		})
	}
}

// TestSubmissionHolderGoneBetweenReads: a holder that ends between the read
// of its sockets and the read of its stat holds nothing any more and is left
// out (on bf7af8985 it was named "" and made the exception "owner"); one
// still there whose stat cannot be read is "unknown" (the owner's); when no
// holder is left at all, "unknown" (TestSubmissionSocketWithoutHolderIsUnknown
// for a socket without holder beside held ones).
func TestSubmissionHolderGoneBetweenReads(t *testing.T) {
	useOursPostconf(t)
	root := fakeSubmissionProc(t, submissionTestMaster, submissionProcess{pid: 1300, ppid: 1200, comm: "smtpd", sockets: []string{"4242"}})
	gone := map[string]bool{"1300": true}
	submissionHolderStat = func(path string) ([]byte, error) {
		pid := filepath.Base(filepath.Dir(path))
		if gone[pid] {
			if err := os.RemoveAll(filepath.Join(root, pid)); err != nil {
				t.Fatal(err)
			}
		}
		return os.ReadFile(path)
	}
	if state, why := siteSubmissionState(); state != transport.MailSubmissionOurs {
		t.Fatalf("the smtpd ended between the reads: %s %q", state, why)
	}

	// Still there, its stat unreadable: the owner's.
	root = fakeSubmissionProc(t, submissionTestMaster, submissionProcess{pid: 1300, ppid: 1200, comm: "smtpd", sockets: []string{"4242"}})
	gone = map[string]bool{}
	if err := os.Remove(filepath.Join(root, "1300", "stat")); err != nil {
		t.Fatal(err)
	}
	if state, why := siteSubmissionState(); state != transport.MailSubmissionOwner || why != "a program other than Postfix listens on 465 or 587 (unknown)" {
		t.Fatalf("unreadable stat: %s %q", state, why)
	}

	// Every holder ended between the reads: nobody is known to hold the
	// listening sockets.
	root = fakeSubmissionProc(t, submissionTestMaster, submissionProcess{pid: 1300, ppid: 1200, comm: "smtpd", sockets: []string{"4242"}})
	gone = map[string]bool{"1200": true, "1300": true}
	if state, why := siteSubmissionState(); state != transport.MailSubmissionOwner || why != "a program other than Postfix listens on 465 or 587 (unknown)" {
		t.Fatalf("all holders gone: %s %q", state, why)
	}
}

// TestSubmissionSocketWithoutHolderIsUnknown (review of #387): a listening
// socket left without any holder in the scan is "unknown" (the owner's) also
// while master's sockets keep their holders; on c76a16b08 it was dropped and
// the answer was "ours".
func TestSubmissionSocketWithoutHolderIsUnknown(t *testing.T) {
	procs := []submissionProcess{submissionTestMaster,
		{pid: 1300, ppid: 1200, comm: "smtpd", sockets: []string{"4242"}},
		{pid: 1600, ppid: 1, comm: "stunnel4", sockets: []string{"4545"}}}
	const unknown = "a program other than Postfix listens on 465 or 587 (unknown)"

	// The foreign listener's only holder ends between the reads.
	useOursPostconf(t)
	root := fakeSubmissionProc(t, procs...)
	submissionHolderStat = func(path string) ([]byte, error) {
		if filepath.Base(filepath.Dir(path)) == "1600" {
			if err := os.RemoveAll(filepath.Join(root, "1600")); err != nil {
				t.Fatal(err)
			}
		}
		return os.ReadFile(path)
	}
	if state, why := siteSubmissionState(); state != transport.MailSubmissionOwner || why != unknown {
		t.Errorf("foreign holder gone: %s %q", state, why)
	}

	// The foreign listener's fd folder cannot be read.
	useOursPostconf(t)
	submissionHolderStat = os.ReadFile
	root = fakeSubmissionProc(t, procs...)
	if err := os.RemoveAll(filepath.Join(root, "1600", "fd")); err != nil {
		t.Fatal(err)
	}
	if state, why := siteSubmissionState(); state != transport.MailSubmissionOwner || why != unknown {
		t.Errorf("fd folder unreadable: %s %q", state, why)
	}
}

// TestSubmissionHolderPins (review of #387): master and its child sharing a
// tcp6 socket are ours; a stat that is there but cannot be parsed is
// "unknown"; when master's own stat cannot be read, its children count as
// another program.
func TestSubmissionHolderPins(t *testing.T) {
	const unknown = "a program other than Postfix listens on 465 or 587 (unknown)"
	useOursPostconf(t)
	fakeSubmissionProc(t, submissionProcess{pid: 1200, ppid: 1, comm: "master", sockets: []string{"4242", "4343", "4545"}},
		submissionProcess{pid: 1300, ppid: 1200, comm: "smtpd", sockets: []string{"4545"}})
	if state, why := siteSubmissionState(); state != transport.MailSubmissionOurs {
		t.Fatalf("tcp6 child: %s %q", state, why)
	}

	useOursPostconf(t)
	root := fakeSubmissionProc(t, submissionTestMaster, submissionProcess{pid: 1300, ppid: 1200, comm: "smtpd", sockets: []string{"4242"}})
	writeTaskFile(t, filepath.Join(root, "1300", "stat"), "garbage\n")
	if state, why := siteSubmissionState(); state != transport.MailSubmissionOwner || why != unknown {
		t.Fatalf("unparseable stat: %s %q", state, why)
	}

	useOursPostconf(t)
	root = fakeSubmissionProc(t, submissionTestMaster, submissionProcess{pid: 1300, ppid: 1200, comm: "smtpd", sockets: []string{"4242"}})
	if err := os.Remove(filepath.Join(root, "1200", "stat")); err != nil {
		t.Fatal(err)
	}
	listeners, err := submissionListeners()
	if err != nil {
		t.Fatal(err)
	}
	if foreign := foreignSubmissionListeners(listeners); len(foreign) != 2 || foreign[0] != "unknown" || foreign[1] != "smtpd" {
		t.Fatalf("master's stat unreadable: foreign %q", foreign)
	}
	if state, why := siteSubmissionState(); state != transport.MailSubmissionOwner || why != unknown {
		t.Fatalf("master's stat unreadable: %s %q", state, why)
	}
}

// TestProcStatCommPPID: the command ends at the last ')'.
func TestProcStatCommPPID(t *testing.T) {
	for stat, want := range map[string]struct {
		comm string
		ppid int
		ok   bool
	}{
		"1300 (smtpd) S 1200 1200 1200 0 -1\n": {"smtpd", 1200, true},
		"1400 (a) (b) S 7 7 7\n":               {"a) (b", 7, true},
		"1500 (x y) R 1":                       {"x y", 1, true},
		"1600 (smtpd) S":                       {"", 0, false},
		"1700 (smtpd) S x":                     {"", 0, false},
		"garbage":                              {"", 0, false},
	} {
		comm, ppid, ok := procStatCommPPID(stat)
		if comm != want.comm || ppid != want.ppid || ok != want.ok {
			t.Errorf("%q: %q %d %v", stat, comm, ppid, ok)
		}
	}
}
