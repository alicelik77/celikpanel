package main

import (
	"bufio"
	"context"
	"encoding/json"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/alicelik/celikpanel/internal/hostingpath"
	"github.com/alicelik/celikpanel/internal/sitesandbox"
	"github.com/alicelik/celikpanel/internal/transport"
)

// Whether the SMTP block may let sites reach this server's own submission
// services (S4 R2b fix round, 22 Nov 2026; docs/SITE-SANDBOX.md section 3).
//
// The exception (ports 465 and 587 at this server's own addresses) is
// written into the block only while those ports are CelikPanel's own,
// unchanged submission entries that take nothing but a mailbox's login:
//
//   - master.cf has submission/inet and smtps/inet in the form
//     ConfigureMailSubmission writes (submissionEntryPanelForm), each with
//     smtpd_sasl_auth_enable=yes and
//     smtpd_client_restrictions=permit_sasl_authenticated,reject, and (second
//     fix round) reject_sender_login_mismatch before any permit and a
//     smtpd_sender_login_maps;
//   - no other master.cf inet entry listens on 465 or 587 (a "587", a
//     "127.0.0.1:submission", a "submissions" entry is the owner's);
//   - every process holding a socket that listens on 465 or 587 is Postfix's
//     own: its master process, or (alpha.153 lab, 30 Nov 2026) a process
//     that master started and that holds the same socket - the smtpd a
//     submission service runs inherits master's listening socket and holds
//     it while it serves a connection and for its idle time after (an
//     msmtpd, an stunnel, another MTA, a program merely named smtpd whose
//     parent is not that master, an orphan there is the owner's;
//     postfixOwnHolder). A process that ends while it is being read is left
//     out; a listening socket left without any holder, and a process that
//     cannot be read, count as another program (submissionListeners).
//
// Otherwise the block keeps this server's own 465 and 587 closed to sites at
// the addresses configured on its interfaces, and the screens say that
// CelikPanel opened nothing there for sites' tasks and programs, and why (a
// port a container publishes is reached through the runtime's NAT whatever
// the block says: docs/SITE-SANDBOX.md section 3). Either way 465 and 587 at every other server stay open to
// them (an outside mail provider, where they sign in with an account of their
// own; 2 December 2026) and port 25 stays closed everywhere
// (internal/sitesandbox/egress.go). Password guessing over this path is not
// limited by CelikPanel yet
// (a known limit, a precondition of the reach slice R4: section 3). The
// decision is taken at each Panel start and after the mail sending step; it
// stays as last decided until the next start, and for good without the
// panel (the block's own header says so).
//
// Site görevleri ve programları bu sunucunun posta gönderim hizmetine yalnız
// o hizmet CelikPanel'in kendi, parola isteyen girdisiyken ulaşabilir.

// siteSubmissionPostconf runs postconf with fixed read-only flags (a test
// seam).
var siteSubmissionPostconf = func(args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "postconf", args...)
	cmd.Env = []string{"PATH=/usr/sbin:/usr/bin:/sbin:/bin", "LC_ALL=C"}
	return cmd.Output()
}

// siteSubmissionListeners lists the processes that hold a socket listening
// on 465 or 587 (a test seam).
var siteSubmissionListeners = submissionListeners

// submissionListener is one process holding one socket that listens on 465
// or 587: its PID, its parent's PID and its command (the two taken from one
// read of /proc/<pid>/stat), and the socket's inode.
type submissionListener struct {
	PID   int
	PPID  int
	Comm  string
	Inode string
}

// submissionHolding is one process holding one listening socket.
type submissionHolding struct {
	pid   int
	inode string
}

// postfixOwnHolder: a holder is Postfix's own when its command is master (as
// before alpha.153), or when its parent is a holder of the SAME socket whose
// command is master. Postfix's master(8) forks each service process itself
// (master_spawn: fork, then exec of the master.cf command; the chroot is
// entered by the child after the exec) and passes it the service's
// listening sockets, so a submission smtpd's parent is that master, and the
// socket it holds is one master holds too - on Debian 13 and Ubuntu 24.04
// alike (Debian 13: postfix.service, ExecStart=postfix debian-systemd-start;
// Ubuntu 24.04: postfix@-.service through postmulti, mail_service_verify.go;
// either way master's own parent does not matter). Nothing weaker is
// accepted: a
// process whose parent is not that master (an orphan after master went, a
// program merely named smtpd, a child of a master that does not hold the
// socket) stays the owner's, so a moment in which Postfix stops or
// restarts closes the exception rather than opening it.
func postfixOwnHolder(l submissionListener, masterHolds map[submissionHolding]bool) bool {
	if l.Comm == "master" {
		return true
	}
	return l.PPID > 0 && masterHolds[submissionHolding{l.PPID, l.Inode}]
}

// foreignSubmissionListeners names the holders that are not Postfix's own
// (each command once, in the order read).
func foreignSubmissionListeners(listeners []submissionListener) []string {
	masterHolds := map[submissionHolding]bool{}
	for _, l := range listeners {
		if l.Comm == "master" && l.PID > 0 {
			masterHolds[submissionHolding{l.PID, l.Inode}] = true
		}
	}
	var foreign []submissionListener
	for _, l := range listeners {
		if !postfixOwnHolder(l, masterHolds) {
			foreign = append(foreign, l)
		}
	}
	return submissionListenerNames(foreign)
}

// submissionListenerNames: each holder's command once, in the order read.
func submissionListenerNames(listeners []submissionListener) []string {
	seen := map[string]bool{}
	var out []string
	for _, l := range listeners {
		if !seen[l.Comm] {
			seen[l.Comm] = true
			out = append(out, l.Comm)
		}
	}
	return out
}

// siteSubmissionState decides MailSubmission* now (read-only).
func siteSubmissionState() (string, string) {
	listeners, listenErr := siteSubmissionListeners()
	if listenErr != nil {
		return transport.MailSubmissionOwner, "the listeners on 465 and 587 could not be read: " + listenErr.Error()
	}
	run := func(name string, args ...string) ([]byte, error) { return siteSubmissionPostconf(args...) }
	master, err := siteSubmissionPostconf("-M")
	if err != nil {
		if len(listeners) == 0 {
			return transport.MailSubmissionAbsent, "Postfix is not installed or its services cannot be read"
		}
		return transport.MailSubmissionOwner, "a program other than CelikPanel's Postfix listens on 465 or 587: " + strings.Join(submissionListenerNames(listeners), ", ")
	}
	ours := map[string]bool{}
	for _, line := range strings.Split(string(master), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 8 || fields[1] != "inet" {
			continue
		}
		service := fields[0]
		port := service
		if i := strings.LastIndexByte(service, ':'); i >= 0 {
			port = service[i+1:]
		}
		switch submissionPortOf(port) {
		case 0:
			continue
		default:
			if service != "submission" && service != "smtps" {
				return transport.MailSubmissionOwner, "the server owner's master.cf entry " + service + " listens on a submission port"
			}
			ours[service] = true
		}
	}
	if foreign := foreignSubmissionListeners(listeners); len(foreign) > 0 {
		return transport.MailSubmissionOwner, "a program other than Postfix listens on 465 or 587 (" + foreign[0] + ")"
	}
	if len(ours) == 0 {
		return transport.MailSubmissionAbsent, "no submission service is set up on this server"
	}
	chroot := distributionSubmissionChroot(run)
	params, err := siteSubmissionPostconf("-P")
	if err != nil {
		return transport.MailSubmissionOwner, "the submission services' settings could not be read"
	}
	for _, service := range submissionServices {
		fields, ok := masterServiceFields(run, service+"/inet")
		if !ok || !submissionEntryPanelForm(fields, legacySubmissionChroot, chroot) {
			return transport.MailSubmissionOwner, "the server owner changed (or made) the " + service + " entry in /etc/postfix/master.cf"
		}
		if postconfParam(string(params), service+"/inet/smtpd_client_restrictions") != "permit_sasl_authenticated,reject" ||
			postconfParam(string(params), service+"/inet/smtpd_sasl_auth_enable") != "yes" {
			return transport.MailSubmissionOwner, "the " + service + " entry does not take only a mailbox's login (smtpd_client_restrictions, smtpd_sasl_auth_enable)"
		}
		// Second fix round: a logged-in mailbox may send only as its own
		// addresses (otherwise any site's code with one login could send as
		// other customers): reject_sender_login_mismatch in force before any
		// permit, and the login map set. Missing or unreadable: no exception.
		if !rejectsSenderMismatch(postconfParam(string(params), service+"/inet/smtpd_sender_restrictions")) &&
			!rejectsSenderMismatch(postconfParam(string(params), service+"/inet/smtpd_recipient_restrictions")) {
			return transport.MailSubmissionOwner, "the " + service + " entry does not refuse a sender address that is not the logged-in mailbox's (reject_sender_login_mismatch)"
		}
		if postconfParam(string(params), service+"/inet/smtpd_sender_login_maps") == "" {
			return transport.MailSubmissionOwner, "the " + service + " entry names no map of which mailbox may send as which address (smtpd_sender_login_maps)"
		}
	}
	return transport.MailSubmissionOurs, ""
}

// rejectsSenderMismatch: a Postfix restriction list puts
// reject_sender_login_mismatch before any permit (so it applies to every
// logged-in client).
func rejectsSenderMismatch(list string) bool {
	for _, item := range strings.FieldsFunc(list, func(r rune) bool { return r == ',' || r == ' ' || r == '\t' }) {
		switch {
		case item == "reject_sender_login_mismatch":
			return true
		case strings.HasPrefix(item, "permit"), strings.HasPrefix(item, "check_"), strings.HasPrefix(item, "$"), strings.ContainsAny(item, "{}"):
			return false
		}
	}
	return false
}

// submissionPortOf maps a master.cf service port to 465, 587 or 0.
func submissionPortOf(port string) int {
	switch port {
	case "submission", "587":
		return 587
	case "smtps", "submissions", "urd", "ssmtp", "465":
		return 465
	}
	return 0
}

// postconfParam reads "name = value" from postconf's output.
func postconfParam(out, name string) string {
	for _, line := range strings.Split(out, "\n") {
		if key, value, ok := strings.Cut(line, "="); ok && strings.TrimSpace(key) == name {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

// submissionHolderStat reads a holder's /proc/<pid>/stat (a test seam: a
// test makes the process go between the reads).
var submissionHolderStat = os.ReadFile

// submissionListeners reads /proc/net/tcp and tcp6 for sockets listening on
// 465 or 587 and, from /proc/<pid>/fd, each process holding one, with its
// command and parent from /proc/<pid>/stat. No program is started.
//
// A holder that is gone by the time its stat is read (no /proc/<pid> any
// more) holds nothing now and is left out: a Postfix smtpd ending between
// the two reads neither counts as another program nor makes anything
// Postfix's. A holder still there whose stat cannot be read (or parsed) is
// "unknown" (the owner's). Each listening socket left without any holder
// in the scan is "unknown" too (the owner's), whatever the other sockets'
// holders are.
func submissionListeners() ([]submissionListener, error) {
	inodes := map[string]bool{}
	for _, table := range []string{"net/tcp", "net/tcp6"} {
		f, err := os.Open(filepath.Join(procRoot, table))
		if err != nil {
			continue
		}
		scanner := bufio.NewScanner(f)
		for scanner.Scan() {
			fields := strings.Fields(scanner.Text())
			if len(fields) < 10 || fields[3] != "0A" { // LISTEN
				continue
			}
			_, portHex, ok := strings.Cut(fields[1], ":")
			if !ok {
				continue
			}
			port, err := strconv.ParseUint(portHex, 16, 16)
			if err != nil || (port != 465 && port != 587) {
				continue
			}
			inodes[fields[9]] = true
		}
		f.Close()
	}
	if len(inodes) == 0 {
		return nil, nil
	}
	entries, err := os.ReadDir(procRoot)
	if err != nil {
		return nil, err
	}
	var out []submissionListener
	for _, e := range entries {
		pid, err := strconv.Atoi(e.Name())
		if err != nil || pid <= 0 {
			continue
		}
		fds, err := os.ReadDir(filepath.Join(procRoot, e.Name(), "fd"))
		if err != nil {
			continue
		}
		var held []string
		heldSeen := map[string]bool{}
		for _, fd := range fds {
			link, err := os.Readlink(filepath.Join(procRoot, e.Name(), "fd", fd.Name()))
			if err != nil || !strings.HasPrefix(link, "socket:[") {
				continue
			}
			inode := strings.TrimSuffix(strings.TrimPrefix(link, "socket:["), "]")
			if inodes[inode] && !heldSeen[inode] {
				heldSeen[inode] = true
				held = append(held, inode)
			}
		}
		if len(held) == 0 {
			continue
		}
		comm, ppid := "unknown", 0
		raw, err := submissionHolderStat(filepath.Join(procRoot, e.Name(), "stat"))
		if err == nil {
			if c, p, ok := procStatCommPPID(string(raw)); ok {
				comm, ppid = c, p
			}
		} else if _, gone := os.Stat(filepath.Join(procRoot, e.Name())); os.IsNotExist(gone) {
			continue
		}
		for _, inode := range held {
			out = append(out, submissionListener{PID: pid, PPID: ppid, Comm: comm, Inode: inode})
		}
	}
	// Review of #387: every listening socket left without a holder (its only
	// holder ended between the reads, or its fd folder could not be read)
	// is "unknown", also while other sockets have holders - a foreign
	// listener restarting during the scan never ends in "ours".
	covered := map[string]bool{}
	for _, l := range out {
		covered[l.Inode] = true
	}
	var orphaned []string
	for inode := range inodes {
		if !covered[inode] {
			orphaned = append(orphaned, inode)
		}
	}
	sort.Strings(orphaned)
	for _, inode := range orphaned {
		out = append(out, submissionListener{Comm: "unknown", Inode: inode})
	}
	return out, nil
}

// procStatCommPPID takes the command and the parent's PID from one
// /proc/<pid>/stat line ("pid (comm) state ppid ..."; the command may hold
// spaces and parentheses, so it ends at the last ')').
func procStatCommPPID(stat string) (string, int, bool) {
	open, end := strings.IndexByte(stat, '('), strings.LastIndexByte(stat, ')')
	if open < 0 || end <= open {
		return "", 0, false
	}
	rest := strings.Fields(stat[end+1:])
	if len(rest) < 2 {
		return "", 0, false
	}
	ppid, err := strconv.Atoi(rest[1])
	if err != nil || ppid < 0 {
		return "", 0, false
	}
	return stat[open+1 : end], ppid, true
}

// siteSubmissionRecordPath keeps what the Agent last decided (and wrote into
// the SMTP block), so the screens can say it without asking Postfix again.
var siteSubmissionRecordPath = filepath.Join(hostingpath.ServiceMutationStateRoot(), "sandbox", "mail-submission.json")

type siteSubmissionRecord struct {
	State  string `json:"state"`
	Detail string `json:"detail,omitempty"`
	At     string `json:"at"`
}

func recordMailSubmission(state, detail string) {
	raw, err := json.Marshal(siteSubmissionRecord{State: state, Detail: detail, At: time.Now().UTC().Format(time.RFC3339)})
	if err == nil {
		err = writePrivateFile(siteSubmissionRecordPath, raw)
	}
	if err != nil {
		log.Printf("site sandbox: record the mail submission state: %v", err)
	}
}

// recordedMailSubmission is the state the SMTP block was last written with
// ("" when it never was).
func recordedMailSubmission() string {
	raw, err := os.ReadFile(siteSubmissionRecordPath)
	if err != nil {
		return ""
	}
	var r siteSubmissionRecord
	if json.Unmarshal(raw, &r) != nil {
		return ""
	}
	return r.State
}

// refreshSandboxEgressIfPresent writes the SMTP block again where it is in
// use (its file exists): the submission exception follows the mail
// services' state (each Panel start, and after the mail submission step).
func refreshSandboxEgressIfPresent(ctx context.Context) {
	if _, err := os.Stat(filepath.Join(sandboxEgressDir, filepath.Base(sitesandbox.EgressFile))); err != nil {
		return
	}
	if err := ensureSandboxEgress(sandboxCaps(ctx)); err != nil {
		log.Printf("site sandbox: the SMTP block could not be brought up to date: %v", err)
	}
}
