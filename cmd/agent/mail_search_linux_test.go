//go:build linux

package main

import (
	"context"
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

// With Dovecot 2.4 and the distribution's index package installed and
// CELIKPANEL_DOVECOT_LAB=1 (the Debian 13 development guest, as root), on a
// private Dovecot instance under its own folder (never the server's own):
//
//   - the package's own file turns the index on; Off writes CelikPanel's off
//     form through the real checked apply step and reload;
//   - (a) with the off form active a search reads the messages and writes no
//     index;
//   - (b) the per-mailbox command builds the index under the off form with its
//     private settings, while a search still reads the messages;
//   - a 17 MB message of random words and a message of exactly the size
//     limit are indexed within the command's memory limit, the text after the
//     limit is not indexed, and the other messages are;
//   - (c) after On through the same apply step, a search answers from the
//     index (a word's other form is found, which reading does not find);
//   - (d) with On, a search in a large mailbox that is not indexed does not
//     make a second user's small search wait or fail;
//   - the indexing worker indexes the 17 MB message under its own limit with
//     no "Out of memory";
//   - an on block the mail store refuses (a deliberately wrong setting, as a
//     newer version might) leaves the off form and mail as before;
//   - the removal command deletes the index files and leaves every message.
func TestDovecotSearchIndexFirstThenOn(t *testing.T) {
	if os.Getenv("CELIKPANEL_DOVECOT_LAB") != "1" || os.Geteuid() != 0 {
		t.Skip("set CELIKPANEL_DOVECOT_LAB=1 and run as root in a guest with Dovecot 2.4")
	}
	version, err := exec.Command("dovecot", "--version").Output()
	if err != nil || !strings.HasPrefix(strings.TrimSpace(string(version)), "2.4") {
		t.Skip("Dovecot 2.4 is not installed")
	}
	if !(dovecot24Search{}).moduleInstalled() {
		t.Skip("the search index's package is not installed")
	}
	dir, err := os.MkdirTemp("/var/tmp", "cpnl-search")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(os.Chmod(dir, 0o755))
	root := filepath.Join(dir, "vhosts")
	users := filepath.Join(dir, "users")
	confD := filepath.Join(dir, "conf.d")
	mainConf := filepath.Join(dir, "dovecot.conf")
	logPath := filepath.Join(dir, "log")
	base := "dovecot_config_version = 2.4.1\ndovecot_storage_version = 2.4.1\n" +
		"base_dir = " + dir + "/run\nstate_dir = " + dir + "/statedir\nprotocols =\nlog_path = " + logPath + "\n" +
		"default_internal_user = dovecot\ndefault_login_user = dovenull\n" + dovecotVirtualBody(true, root)
	base = strings.ReplaceAll(base, dovecotUsersPath, users)
	base = strings.ReplaceAll(base, "user = "+vmailUser, "user = root")
	for _, sub := range []string{"run", "statedir", "conf.d"} {
		must(os.MkdirAll(filepath.Join(dir, sub), 0o755))
	}
	must(os.WriteFile(mainConf, []byte(base+"!include_try "+confD+"/*.conf\n"), 0o644))
	// The package's own file, as on a server: it turns the index on by itself.
	if packaged, err := os.ReadFile("/etc/dovecot/conf.d/90-fts-flatcurve.conf"); err == nil {
		must(os.WriteFile(filepath.Join(confD, "90-fts-flatcurve.conf"), packaged, 0o644))
	} else {
		must(os.WriteFile(filepath.Join(confD, "90-fts-flatcurve.conf"), []byte("mail_plugins {\n  fts = yes\n  fts_flatcurve = yes\n}\nfts flatcurve {\n  substring_search = yes\n}\n"), 0o644))
	}

	// Mailboxes: box (word forms), big (not indexed, many messages), small
	// (another user), huge (a 17 MB message of random words and one of
	// exactly the size limit beside ordinary messages), flood (150 messages of
	// 2 MB of random words: what a stranger can send to one mailbox).
	writeBox := func(user string, messages []string) {
		t.Helper()
		box := filepath.Join(root, "ex.test", user)
		for _, folder := range []string{"new", "cur", "tmp"} {
			must(os.MkdirAll(filepath.Join(box, folder), 0o755))
		}
		for i, body := range messages {
			message := fmt.Sprintf("From: a@ex.test\nTo: %s@ex.test\nSubject: message %d\nMessage-ID: <%s%d@ex.test>\nContent-Type: text/plain; charset=utf-8\n\n%s\n", user, i, user, i, body)
			must(os.WriteFile(filepath.Join(box, "new", fmt.Sprintf("17000%05d.M%dP1.lab", i, i)), []byte(message), 0o644))
		}
	}
	const english = "The payment for the order was received yesterday and the invoice is attached to this message for your records."
	const turkishText = "Kütüphanedeki kitaplar çok eski ve değerli olduğu için okuyucular onları dikkatle inceliyor ve öğrenciler her gün yeni bilgiler öğreniyor."
	var boxMessages []string
	for i := range 40 {
		boxMessages = append(boxMessages, map[bool]string{true: turkishText, false: english}[i%2 == 1])
	}
	writeBox("box", boxMessages)
	words := []string{"garden", "window", "river", "harbour", "meeting", "letter", "budget", "season", "market", "travel", "pencil", "orange"}
	var big []string
	for i := range 15000 {
		var text strings.Builder
		for j := range 1200 {
			text.WriteString(words[(i*7+j*13)%len(words)])
			text.WriteString(map[bool]string{true: "\n", false: " "}[j%15 == 14])
		}
		big = append(big, text.String())
	}
	writeBox("big", big)
	var small []string
	for range 50 {
		small = append(small, english)
	}
	writeBox("small", small)
	writeBox("sub", small)
	random := rand.New(rand.NewSource(21))
	randomWords := func(size int, first, last string) string {
		var text strings.Builder
		text.WriteString(first + "\n")
		for text.Len() < size {
			n := 3 + random.Intn(8)
			for range n {
				text.WriteByte(byte('a' + random.Intn(26)))
			}
			if random.Intn(12) == 0 {
				text.WriteByte('\n')
			} else {
				text.WriteByte(' ')
			}
		}
		// Exactly size bytes, the last word on its own line.
		return text.String()[:size-len(last)-1] + "\n" + last
	}
	var huge []string
	for i := range 10 {
		huge = append(huge, fmt.Sprintf("ordinary text normalmarker%d for the record", i))
	}
	huge = append(huge, randomWords(17<<20, "hugestartmarker", "hugeendmarker"))
	writeBox("huge", huge)
	var flood []string
	for i := range 150 {
		flood = append(flood, randomWords(2<<20, fmt.Sprintf("floodmarker%d", i), "floodend"))
	}
	writeBox("flood", flood)
	// Exactly the limit (512 KiB) as a whole file.
	limitHeader := "From: a@ex.test\nTo: huge@ex.test\nSubject: at the limit\nMessage-ID: <limit@ex.test>\nContent-Type: text/plain; charset=utf-8\n\n"
	limitBody := randomWords((512<<10)-len(limitHeader), "limitstartmarker", "limitendmarker")
	must(os.WriteFile(filepath.Join(root, "ex.test", "huge", "new", "1700099999.M1P1.lab"), []byte(limitHeader+limitBody), 0o644))
	if info, err := os.Stat(filepath.Join(root, "ex.test", "huge", "new", "1700099999.M1P1.lab")); err != nil || info.Size() != 512<<10 {
		t.Fatalf("the message at the limit is %d bytes: %v", info.Size(), err)
	}
	must(os.WriteFile(users, []byte("box@ex.test:{PLAIN}x::::::\nbig@ex.test:{PLAIN}x::::::\nsmall@ex.test:{PLAIN}x::::::\nsub@ex.test:{PLAIN}x::::::\nhuge@ex.test:{PLAIN}x::::::\nflood@ex.test:{PLAIN}x::::::\n"), 0o644))
	must(exec.Command("chown", "-R", vmailUID+":"+vmailGID, root).Run())

	// The one place points at the private instance.
	saved := struct {
		path, conf string
		dir        func() string
		plugins    func() ([]byte, error)
		applyConf  func(string, string) error
		reload     func(context.Context) (string, error)
		onBlock    func(bool) string
	}{mailSearchDropInPath, mailStoreDovecotConf, mailSearchPrivateDir, mailSearchPlugins, mailSearchApplyConf, mailSearchReload, mailSearchOnBlock}
	t.Cleanup(func() {
		mailSearchDropInPath, mailStoreDovecotConf, mailSearchPrivateDir = saved.path, saved.conf, saved.dir
		mailSearchPlugins, mailSearchApplyConf, mailSearchReload, mailSearchOnBlock = saved.plugins, saved.applyConf, saved.reload, saved.onBlock
	})
	mailSearchDropInPath = filepath.Join(confD, "95-celikpanel-search.conf")
	mailStoreDovecotConf = mainConf
	mailSearchPrivateDir = func() string { return filepath.Join(dir, "private") }
	mailSearchPlugins = func() ([]byte, error) {
		return exec.Command("doveconf", "-c", mainConf, "-h", "mail_plugins").CombinedOutput()
	}
	// The checked apply step of applyDovecotConf, against this instance's
	// settings: write, let the mail store check them all, put back if refused.
	mailSearchApplyConf = func(path, content string) error {
		snapshot, err := snapshotMailFile(path)
		if err != nil {
			return err
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			return err
		}
		if out, err := exec.Command("doveconf", "-c", mainConf, "-n").CombinedOutput(); err != nil {
			if rollback := restoreMailFile(snapshot); rollback != nil {
				return fmt.Errorf("refused and not put back: %v", rollback)
			}
			return fmt.Errorf("dovecot rejected the configuration: %s", dovecotFirstError(string(out)))
		}
		return nil
	}
	mailSearchReload = func(context.Context) (string, error) {
		out, err := exec.Command("doveadm", "-c", mainConf, "reload").CombinedOutput()
		if err != nil {
			return "", fmt.Errorf("reload: %v %s", err, out)
		}
		time.Sleep(time.Second)
		return "reloaded", nil
	}

	// The off form is accepted where the module is not installed yet (On
	// writes it before the package): an empty module folder stands for it.
	must(os.MkdirAll(filepath.Join(dir, "nomodules"), 0o755))
	noModule := filepath.Join(dir, "nomodule.conf")
	must(os.WriteFile(noModule, []byte(base+"mail_plugin_dir = "+dir+"/nomodules\n"+mailSearchBody(false, mailSearchTurkish())), 0o644))
	if out, err := exec.Command("doveconf", "-c", noModule, "-n").CombinedOutput(); err != nil {
		t.Fatalf("the off form without the module: %v %s", err, out)
	}

	// Run, not CombinedOutput: the daemon keeps a captured pipe open forever.
	if err := exec.Command("dovecot", "-c", mainConf).Run(); err != nil {
		t.Fatalf("start dovecot: %v", err)
	}
	t.Cleanup(func() { _ = exec.Command("doveadm", "-c", mainConf, "stop").Run(); time.Sleep(time.Second) })
	time.Sleep(time.Second)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	search := dovecot24Search{}
	if got := search.status(ctx); got.State != transport.MailSearchOutside {
		t.Fatalf("with the package's own file: %+v", got)
	}

	// Off with the module installed and no file of CelikPanel's: the off form.
	if changed, _, err := search.apply(ctx, false); !changed || err != nil {
		t.Fatalf("off: %v %v", changed, err)
	}
	if got := search.status(ctx); got.State != transport.MailSearchOff || !got.Managed {
		t.Fatalf("after off: %+v", got)
	}

	count := func(conf, user, word string) int {
		t.Helper()
		out, err := exec.Command("doveadm", "-c", conf, "search", "-u", user+"@ex.test", "mailbox", "INBOX", "body", word).Output()
		if err != nil {
			log, _ := os.ReadFile(logPath)
			t.Fatalf("search %s %q with %s: %v\n%s", user, word, conf, err, mailSearchLogTail(string(log)))
		}
		return strings.Count(string(out), "\n")
	}
	indexOf := func(user string) string { return filepath.Join(root, "ex.test", user, "fts-flatcurve") }

	// (a) Off: the search reads the messages; nothing is indexed.
	if payments, payment := count(mainConf, "box", "payments"), count(mainConf, "box", "payment"); payments != 0 || payment != 20 {
		t.Fatalf("(a) off: payments %d (want 0), payment %d (want 20)", payments, payment)
	}
	if _, err := os.Stat(indexOf("box")); !os.IsNotExist(err) {
		t.Fatalf("(a) an index was written while off: %v", err)
	}

	// (b) The command builds the index while the settings stay off.
	run := func(user string, remove bool) {
		t.Helper()
		command, err := search.mailboxCommand(user+"@ex.test", remove)
		if err != nil {
			t.Fatal(err)
		}
		started := time.Now()
		if line, err := mailSearchExec(ctx, command); err != nil {
			log, _ := os.ReadFile(logPath)
			t.Fatalf("%s (remove=%v): %v %s\n%s", user, remove, err, line, mailSearchLogTail(string(log)))
		}
		t.Logf("%s (remove=%v): %.2f s", user, remove, time.Since(started).Seconds())
	}
	run("box", false)
	if _, err := os.Stat(indexOf("box")); err != nil {
		t.Fatalf("(b) no index was written: %v", err)
	}
	private := filepath.Join(dir, "private", mailSearchPrivateName)
	if count(mainConf, "box", "payments") != 0 || count(private, "box", "payments") != 20 {
		t.Fatal("(b) under off a search must read the messages, the private settings must answer from the index")
	}
	if mailSearchTurkish() {
		if count(private, "box", "kitaplarda") != 20 || count(mainConf, "box", "kitaplarda") != 0 {
			t.Fatal("(b) Turkish word forms are not found from the index")
		}
	} else {
		t.Log("this build has no Turkish stop words or language data: Turkish is not checked")
	}

	// The index the pass built has no substring terms, although the
	// package's own file (in this instance's settings) turns substring search
	// on: the command carries every index setting itself. A control index
	// built with substring search finds a piece from the middle of a word;
	// the pass's index does not, even when asked with substring search.
	control := filepath.Join(dir, "control.conf")
	privateText, err := os.ReadFile(private)
	must(err)
	must(os.WriteFile(control, append(privateText, []byte("fts flatcurve {\n  substring_search = yes\n}\n")...), 0o600))
	if out, err := exec.Command("doveadm", "-c", control, "index", "-u", "sub@ex.test", "*").CombinedOutput(); err != nil {
		t.Fatalf("control index: %v %s", err, out)
	}
	if count(control, "sub", "aymen") != 50 {
		t.Fatal("the control index with substring search does not find a piece of a word; the proof is not sensitive")
	}
	if count(control, "box", "aymen") != 0 || count(private, "box", "aymen") != 0 {
		t.Fatal("the pass's index holds substring terms")
	}
	t.Logf("index sizes: the pass's (40 messages) %s, the control with substring search (50 messages) %s", mailSearchDu(indexOf("box")), mailSearchDu(indexOf("sub")))

	// The 17 MB message and the one at the limit, under the command's limit.
	run("huge", false)
	for i := range 10 {
		if count(private, "huge", fmt.Sprintf("normalmarker%d", i)) != 1 {
			t.Fatalf("normalmarker%d is not found", i)
		}
	}
	if count(private, "huge", "hugestartmarker") != 1 || count(private, "huge", "limitstartmarker") != 1 {
		t.Fatal("the beginning of a large message is not found")
	}
	if count(private, "huge", "hugeendmarker") != 0 {
		t.Fatal("text after the first 512 KB of a message was indexed")
	}
	// A sender cannot make a mailbox impossible to index: 150 messages of 2 MB
	// of random words pass under the command's memory limit (with the
	// default commit limit of 500 the same command ran out of memory).
	run("flood", false)
	if count(private, "flood", "floodmarker77") != 1 || count(private, "flood", "floodmarker149") != 1 {
		t.Fatal("the flood mailbox was not indexed whole")
	}
	t.Logf("index size of the flood mailbox (150 messages of 2 MB of random words): %s", mailSearchDu(indexOf("flood")))

	// (c) On through the same checked step: the search answers from the index.
	if changed, _, err := search.apply(ctx, true); !changed || err != nil {
		t.Fatalf("on: %v %v", changed, err)
	}
	if got := search.status(ctx); got.State != transport.MailSearchOn {
		t.Fatalf("after on: %+v", got)
	}
	if count(mainConf, "box", "payments") != 20 {
		t.Fatal("(c) after on the search does not answer from the index")
	}

	// (d) A search in a large mailbox that is not indexed, and another user's
	// small search at the same time.
	bigDone := make(chan time.Duration, 1)
	go func() {
		started := time.Now()
		_, _ = exec.Command("doveadm", "-c", mainConf, "search", "-u", "big@ex.test", "mailbox", "INBOX", "body", "kumquat").Output()
		bigDone <- time.Since(started)
	}()
	time.Sleep(2 * time.Second)
	started := time.Now()
	if count(mainConf, "small", "payment") != 50 {
		t.Fatal("(d) the small search did not answer")
	}
	smallTook := time.Since(started)
	select {
	case took := <-bigDone:
		t.Fatalf("(d) the large search ended (%.1f s) before the small one was asked; the proof needs a larger mailbox", took.Seconds())
	default:
	}
	if smallTook > 10*time.Second {
		t.Fatalf("(d) the small search waited %.1f s behind the large one", smallTook.Seconds())
	}
	took := <-bigDone
	t.Logf("(d) small search %.2f s while the large one ran; the large one %.1f s", smallTook.Seconds(), took.Seconds())

	// The worker indexes the 17 MB message under its own limit.
	run("huge", true)
	if count(mainConf, "huge", "normalmarker8") != 1 {
		t.Fatal("the indexing worker did not index the mailbox with the large message")
	}
	// And the flood mailbox through a search: the worker (256 MiB) indexes it
	// whole without running out of memory.
	run("flood", true)
	started = time.Now()
	if count(mainConf, "flood", "floodmarker149") != 1 {
		t.Fatal("the indexing worker did not index the flood mailbox")
	}
	t.Logf("the worker indexed the flood mailbox through a search in %.1f s", time.Since(started).Seconds())
	if log, _ := os.ReadFile(logPath); strings.Contains(string(log), "Out of memory") {
		t.Fatalf("an indexing process ran out of memory:\n%s", mailSearchLogTail(string(log)))
	}

	// A wrong on block (as a newer mail store might refuse one of its
	// settings): refused, the off form stays, mail works as before.
	if _, _, err := search.apply(ctx, false); err != nil {
		t.Fatal(err)
	}
	mailSearchOnBlock = func(turkish bool) string { return saved.onBlock(turkish) + "fts_no_such_setting = yes\n" }
	if _, _, err := search.apply(ctx, true); mailSearchFailureOf(err, "").code != transport.MailSearchCodeRefused {
		t.Fatalf("a wrong setting was not refused: %v", err)
	}
	if content, _ := os.ReadFile(mailSearchDropInPath); classifyMailSearchFile(content, true) != mailSearchFileOff {
		t.Fatal("the refused on settings were not put back")
	}
	if got := search.status(ctx); got.State != transport.MailSearchOff || count(mainConf, "box", "payment") != 20 {
		t.Fatalf("after the refusal: %+v", got)
	}
	mailSearchOnBlock = saved.onBlock

	// The removal deletes the index files and keeps every message.
	run("box", true)
	if _, err := os.Stat(indexOf("box")); !os.IsNotExist(err) {
		t.Fatalf("the index is still there after the removal: %v", err)
	}
	messages := 0
	for _, folder := range []string{"new", "cur"} {
		entries, _ := os.ReadDir(filepath.Join(root, "ex.test", "box", folder))
		messages += len(entries)
	}
	if messages != 40 {
		t.Fatalf("%d messages after the removal, want 40", messages)
	}
}

// mailSearchDu is the size of a folder for the log.
func mailSearchDu(path string) string {
	out, _ := exec.Command("du", "-sh", path).Output()
	return strings.TrimSpace(strings.SplitN(string(out), "\t", 2)[0])
}

// mailSearchLogTail is the end of a log for a failure message.
func mailSearchLogTail(text string) string {
	if len(text) > 2000 {
		return text[len(text)-2000:]
	}
	return text
}
