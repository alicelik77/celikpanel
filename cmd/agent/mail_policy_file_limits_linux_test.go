//go:build linux

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

// The real check of 19 Dec 2026, on a throwaway Debian 13 or Ubuntu 26.04 VM
// whose Postfix serves the virtual mailbox box@example.test (Postfix's
// virtual agent, as configurePostfixVirtual sets it up) and the local account
// alba, and which can send nothing off the machine. Set
// CELIKPANEL_MAILBOX_LIMIT_LAB=1 and run as root:
//
//  1. Before the fix: a 60 MB limit set the old way (message_size_limit
//     alone, with Postfix's default virtual_mailbox_limit) and a
//     mailbox_size_limit of 51200000 set by hand leave a message for the
//     virtual mailbox and one for the local account in the queue, and the log
//     has both of Postfix's fatal lines.
//  2. The read says so (delivery_blocked, naming both), the screen's repair
//     (a save with repair_delivery) raises both, and both queued messages
//     arrive.
//  3. A limit of 200 MB set through the Agent's own save delivers a small
//     message to the virtual mailbox and to the local account.
//  4. Fix round 1, through the real postconf: mailbox_size_limit =
//     $virtual_mailbox_limit is repaired by raising virtual_mailbox_limit
//     alone and both deliver; virtual_mailbox_limit = $message_size_limit
//     lets a size change save; 50M is reported as refused by Postfix and is
//     left by a size save.
//
// How the waiting mail leaves (measured before this test, Debian 13): it
// stays in the active queue, not the deferred one, also after five minutes;
// master retries the throttled agent every service_throttle_time (60 s), and
// after the repair's reload the next retry delivers it (3 s and 39 s in two
// runs). No flush and no restart are needed, so the repair does neither.
//
// Tek kullanımlık bir VM'de gerçek deneme: eski yolla 60 MB kuyrukta bırakır;
// okuma bunu söyler, onarım düzeltir ve bekleyen posta ulaşır; Agent'ın kendi
// kaydıyla 200 MB küçük postayı sanal kutuya ve yerel hesaba teslim eder.

const (
	labVirtualMaildir = "/var/mail/vhosts/example.test/box"
	labLocalMailbox   = "/var/mail/alba"
	labFatal          = "virtual_mailbox_limit is smaller than message_size_limit"
	labLocalFatal     = "mailbox_size_limit is smaller than message_size_limit"
)

func labRun(t *testing.T, name string, args ...string) string {
	t.Helper()
	out, err := exec.Command(name, args...).CombinedOutput()
	if err != nil {
		t.Fatalf("%s %s: %v\n%s", name, strings.Join(args, " "), err, out)
	}
	return string(out)
}

func labSend(t *testing.T, to, subject string) {
	t.Helper()
	cmd := exec.Command("/usr/sbin/sendmail", "-f", "root@mx.example.test", to)
	cmd.Stdin = strings.NewReader("From: root@mx.example.test\nTo: " + to + "\nSubject: " + subject + "\n\nsmall message\n")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("sendmail %s: %v\n%s", to, err, out)
	}
}

func labVirtualCount(t *testing.T) int {
	t.Helper()
	count := 0
	for _, sub := range []string{"new", "cur"} {
		entries, _ := os.ReadDir(filepath.Join(labVirtualMaildir, sub))
		count += len(entries)
	}
	return count
}

func labLocalCount(t *testing.T, subject string) int {
	t.Helper()
	data, _ := os.ReadFile(labLocalMailbox)
	return strings.Count(string(data), "\nSubject: "+subject+"\n")
}

// labWait polls until done() or the limit; it answers how long it took.
func labWait(limit time.Duration, done func() bool) (time.Duration, bool) {
	start := time.Now()
	for time.Since(start) < limit {
		if done() {
			return time.Since(start), true
		}
		time.Sleep(time.Second)
	}
	return time.Since(start), done()
}

func labJournalSince(t *testing.T, since time.Time) string {
	t.Helper()
	out, _ := exec.Command("journalctl", "-q", "--no-pager", "-o", "cat", "--since", "@"+strconv.FormatInt(since.Unix(), 10)).CombinedOutput()
	return string(out)
}

func TestMailboxFileLimitFollowsTheMessageSizeOnARealPostfix(t *testing.T) {
	if os.Getenv("CELIKPANEL_MAILBOX_LIMIT_LAB") != "1" || os.Geteuid() != 0 {
		t.Skip("set CELIKPANEL_MAILBOX_LIMIT_LAB=1 and run as root on a throwaway VM prepared for it")
	}
	if _, err := exec.LookPath("postconf"); err != nil {
		t.Skip("Postfix is not installed")
	}
	t.Logf("postfix %s", strings.TrimSpace(labRun(t, "postconf", "-h", "mail_version")))

	// 1. The old way: only message_size_limit, Postfix's default
	// virtual_mailbox_limit, and the local limit set below it by hand.
	labRun(t, "postconf", "-X", "virtual_mailbox_limit")
	labRun(t, "postconf", "-e", "message_size_limit=62914560", "mailbox_size_limit=51200000")
	labRun(t, "postfix", "check")
	labRun(t, "postfix", "reload")
	time.Sleep(2 * time.Second)
	before, localBefore := labVirtualCount(t), labLocalCount(t, "q2 queued")
	start := time.Now()
	labSend(t, "box@example.test", "q2 queued")
	labSend(t, "alba@mx.example.test", "q2 queued")
	if _, seen := labWait(30*time.Second, func() bool {
		log := labJournalSince(t, start)
		return strings.Contains(log, labFatal) && strings.Contains(log, labLocalFatal)
	}); !seen {
		t.Fatalf("the fatal lines did not appear:\n%s", labJournalSince(t, start))
	}
	time.Sleep(3 * time.Second)
	if labVirtualCount(t) != before || labLocalCount(t, "q2 queued") != localBefore {
		t.Fatal("a message was delivered although its delivery agent cannot start")
	}
	queue := labRun(t, "postqueue", "-p")
	if !strings.Contains(queue, "box@example.test") || !strings.Contains(queue, "alba@mx.example.test") {
		t.Fatalf("the messages are not in the queue:\n%s", queue)
	}
	t.Logf("before the fix: both queued, log has %q and %q", labFatal, labLocalFatal)

	// 2. The read says so; the repair raises the limit; the message arrives.
	var read MailPolicyResponse
	if err := (&Agent{}).GetMailPolicy(&transport.Empty{}, &read); err != nil || read.Code != "" {
		t.Fatalf("read: %v %+v", err, read)
	}
	if read.Policy.DeliveryBlocked != transport.MailPolicyBlockedFileLimit || strings.Join(read.Policy.BlockedBy, ",") != "virtual_mailbox_limit,mailbox_size_limit" {
		t.Fatalf("the read did not report the blocked delivery: %+v", read.Policy)
	}
	repair := read.Policy
	repair.RepairDelivery = true
	var saved MailPolicyResponse
	if err := (&Agent{}).SetMailPolicy(&repair, &saved); err != nil || saved.Code != "" || saved.Error != "" {
		t.Fatalf("repair: %v %+v", err, saved)
	}
	fixed := time.Now()
	for _, name := range mailboxFileLimitParameters {
		if got := strings.TrimSpace(labRun(t, "postconf", "-h", name)); got != "62914560" {
			t.Fatalf("%s = %s after the repair", name, got)
		}
	}
	if saved.Policy.DeliveryBlocked != "" {
		t.Fatalf("the answer after the repair still reports a blocked delivery: %+v", saved.Policy)
	}
	took, arrived := labWait(150*time.Second, func() bool {
		return labVirtualCount(t) > before && labLocalCount(t, "q2 queued") > localBefore
	})
	if !arrived {
		t.Fatalf("the queued messages did not arrive within %s; queue:\n%s", took, labRun(t, "postqueue", "-p"))
	}
	t.Logf("repair applied %q; both queued messages arrived %s after it", saved.Applied, took.Round(time.Second))
	t.Logf("log after the repair:\n%s", labJournalSince(t, fixed))

	// 3. 200 MB through the Agent's own save: virtual and local deliver.
	if err := (&Agent{}).GetMailPolicy(&transport.Empty{}, &read); err != nil || read.Code != "" {
		t.Fatalf("read: %v %+v", err, read)
	}
	wide := read.Policy
	wide.MessageSizeMB = 200
	if err := (&Agent{}).SetMailPolicy(&wide, &saved); err != nil || saved.Code != "" || saved.Error != "" {
		t.Fatalf("200 MB save: %v %+v", err, saved)
	}
	for name, want := range map[string]string{
		"message_size_limit": "209715200", "virtual_mailbox_limit": "209715200", "mailbox_size_limit": "209715200",
	} {
		if got := strings.TrimSpace(labRun(t, "postconf", "-h", name)); got != want {
			t.Fatalf("%s = %s, want %s", name, got, want)
		}
	}
	t.Logf("after the 200 MB save: %s", strings.ReplaceAll(labRun(t, "postconf", "message_size_limit", "virtual_mailbox_limit", "mailbox_size_limit"), "\n", "; "))
	before = labVirtualCount(t)
	localBefore = labLocalCount(t, "q2 wide")
	start = time.Now()
	labSend(t, "box@example.test", "q2 wide")
	labSend(t, "alba@mx.example.test", "q2 wide")
	took, arrived = labWait(60*time.Second, func() bool {
		return labVirtualCount(t) > before && labLocalCount(t, "q2 wide") > localBefore
	})
	if !arrived {
		t.Fatalf("not delivered within %s (virtual %d→%d, local %d→%d); queue:\n%s\nlog:\n%s", took, before, labVirtualCount(t),
			localBefore, labLocalCount(t, "q2 wide"), labRun(t, "postqueue", "-p"), labJournalSince(t, start))
	}
	if log := labJournalSince(t, start); strings.Contains(log, "fatal") {
		t.Fatalf("a fatal line after the 200 MB save:\n%s", log)
	}
	t.Logf("200 MB: delivered to the virtual mailbox and the local account in %s", took.Round(time.Second))

	// 4. Fix round 1: limits written as expressions or refused by Postfix,
	// through the real postconf.
	labSet := func(assignments ...string) MailPolicy {
		t.Helper()
		labRun(t, "postconf", append([]string{"-e"}, assignments...)...)
		labRun(t, "postfix", "reload")
		var answer MailPolicyResponse
		if err := (&Agent{}).GetMailPolicy(&transport.Empty{}, &answer); err != nil || answer.Code != "" {
			t.Fatalf("read after %q: %v %+v", assignments, err, answer)
		}
		return answer.Policy
	}
	written := func(name string) string { return strings.TrimSpace(labRun(t, "postconf", "-h", name)) }

	// A: the repair raises virtual_mailbox_limit, and mailbox_size_limit
	// (= $virtual_mailbox_limit) follows it; the owner's expression stays.
	policy := labSet("message_size_limit=62914560", "virtual_mailbox_limit=51200000", "mailbox_size_limit=$virtual_mailbox_limit")
	if policy.DeliveryBlocked != transport.MailPolicyBlockedFileLimit || strings.Join(policy.BlockedBy, ",") != "virtual_mailbox_limit,mailbox_size_limit" {
		t.Fatalf("A: read %+v", policy)
	}
	policy.RepairDelivery = true
	if err := (&Agent{}).SetMailPolicy(&policy, &saved); err != nil || saved.Code != "" || saved.Policy.DeliveryBlocked != "" {
		t.Fatalf("A: repair %v %+v", err, saved)
	}
	if written("virtual_mailbox_limit") != "62914560" || written("mailbox_size_limit") != "$virtual_mailbox_limit" ||
		len(saved.Raised) != 1 || saved.Raised[0] != (transport.MailPolicyRaise{Name: "virtual_mailbox_limit", From: "51200000", FromBytes: 51200000, To: 62914560}) {
		t.Fatalf("A: after the repair %q %q raised %+v", written("virtual_mailbox_limit"), written("mailbox_size_limit"), saved.Raised)
	}
	before, localBefore, start = labVirtualCount(t), labLocalCount(t, "q2 follows"), time.Now()
	labSend(t, "box@example.test", "q2 follows")
	labSend(t, "alba@mx.example.test", "q2 follows")
	if took, arrived = labWait(60*time.Second, func() bool {
		return labVirtualCount(t) > before && labLocalCount(t, "q2 follows") > localBefore
	}); !arrived || strings.Contains(labJournalSince(t, start), "fatal") {
		t.Fatalf("A: not delivered within %s; log:\n%s", took, labJournalSince(t, start))
	}
	t.Logf("A: repaired by raising virtual_mailbox_limit alone (%+v); both delivered in %s", saved.Raised, took.Round(time.Second))

	// B: virtual_mailbox_limit = $message_size_limit never blocks, and a
	// size change saves and leaves it.
	policy = labSet("virtual_mailbox_limit=$message_size_limit", "mailbox_size_limit=0")
	if policy.DeliveryBlocked != "" {
		t.Fatalf("B: read %+v", policy)
	}
	policy.MessageSizeMB = 30
	if err := (&Agent{}).SetMailPolicy(&policy, &saved); err != nil || saved.Code != "" || len(saved.Raised) != 0 {
		t.Fatalf("B: size save %v %+v", err, saved)
	}
	if written("message_size_limit") != "31457280" || written("virtual_mailbox_limit") != "$message_size_limit" {
		t.Fatalf("B: after the save %q %q", written("message_size_limit"), written("virtual_mailbox_limit"))
	}
	t.Logf("B: the 30 MB save wrote only the size; virtual_mailbox_limit stays $message_size_limit")

	// A unit suffix: Postfix refuses it; the read says which, and a size
	// save neither refuses nor writes over it.
	policy = labSet("virtual_mailbox_limit=50M")
	if policy.DeliveryBlocked != transport.MailPolicyBlockedFileLimitInvalid || strings.Join(policy.BlockedBy, ",") != "virtual_mailbox_limit" {
		t.Fatalf("50M: read %+v", policy)
	}
	policy.MessageSizeMB = 40
	if err := (&Agent{}).SetMailPolicy(&policy, &saved); err != nil || saved.Code != "" || len(saved.Raised) != 0 {
		t.Fatalf("50M: size save %v %+v", err, saved)
	}
	if written("virtual_mailbox_limit") != "50M" || saved.Policy.DeliveryBlocked != transport.MailPolicyBlockedFileLimitInvalid {
		t.Fatalf("50M: after the save %q %+v", written("virtual_mailbox_limit"), saved.Policy)
	}
	t.Logf("50M: reported as %s by %v; the 40 MB save left it", saved.Policy.DeliveryBlocked, saved.Policy.BlockedBy)
	labSet("virtual_mailbox_limit=209715200", "message_size_limit=209715200", "mailbox_size_limit=0")
}
