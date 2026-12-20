//go:build linux

package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// With Dovecot 2.4 and the distribution's index package installed and
// CELIKPANEL_DOVECOT_LAB=1 (the Debian 13 development guest, as root):
// CelikPanel's settings for on are accepted by Dovecot; the mailbox command
// builds the index; a search answers from the index (a word's other form is
// found, which reading the messages does not find); the settings for off turn
// both plugins off; and the removal command deletes the index files and
// leaves every message.
func TestDovecotSearchIndexAnswersFromTheIndex(t *testing.T) {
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
	dir, err := os.MkdirTemp("/tmp", "cpnl")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	if err := os.Chmod(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	root := filepath.Join(dir, "vhosts")
	users := filepath.Join(dir, "users")
	turkish := mailSearchTurkish()
	base := "dovecot_config_version = 2.4.1\ndovecot_storage_version = 2.4.1\n" +
		"base_dir = " + dir + "/run\nstate_dir = " + dir + "/statedir\nprotocols =\nlog_path = " + dir + "/log\n" +
		"default_internal_user = dovecot\ndefault_login_user = dovenull\n" + dovecotVirtualBody(true, root)
	base = strings.ReplaceAll(base, dovecotUsersPath, users)
	base = strings.ReplaceAll(base, "user = "+vmailUser, "user = root")
	conf := filepath.Join(dir, "dovecot.conf")
	offConf := filepath.Join(dir, "off.conf")
	must(os.WriteFile(conf, []byte(base+mailSearchBody(true, turkish)), 0o644))
	must(os.WriteFile(offConf, []byte(base+mailSearchBody(false, turkish)), 0o644))
	for _, sub := range []string{"run", "statedir"} {
		must(os.MkdirAll(filepath.Join(dir, sub), 0o755))
	}
	box := filepath.Join(root, "ex.test", "box")
	for _, folder := range []string{"new", "cur", "tmp"} {
		must(os.MkdirAll(filepath.Join(box, folder), 0o755))
	}
	must(os.WriteFile(users, []byte("box@ex.test:{PLAIN}x::::::\n"), 0o644))
	const english = "The payment for the order was received yesterday and the invoice is attached to this message for your records."
	const turkishText = "Kütüphanedeki kitaplar çok eski ve değerli olduğu için okuyucular onları dikkatle inceliyor ve öğrenciler her gün yeni bilgiler öğreniyor."
	for i := range 40 {
		body := english
		if i%2 == 1 {
			body = turkishText
		}
		message := fmt.Sprintf("From: a@ex.test\nTo: box@ex.test\nSubject: message %d\nMessage-ID: <%d@ex.test>\nContent-Type: text/plain; charset=utf-8\n\n%s\n", i, i, body)
		must(os.WriteFile(filepath.Join(box, "new", fmt.Sprintf("17000000%02d.M%dP1.lab", i, i)), []byte(message), 0o644))
	}
	must(exec.Command("chown", "-R", vmailUID+":"+vmailGID, root).Run())
	if out, err := exec.Command("doveconf", "-c", conf, "-h", "mail_plugins").CombinedOutput(); err != nil || !mailSearchPluginsOn(out) {
		t.Fatalf("Dovecot read the settings for on as: %v %s", err, out)
	}
	if out, err := exec.Command("doveconf", "-c", offConf, "-h", "mail_plugins").CombinedOutput(); err != nil || mailSearchPluginsOn(out) {
		t.Fatalf("Dovecot read the settings for off as: %v %s", err, out)
	}
	// Run, not CombinedOutput: the daemon keeps a captured pipe open forever.
	if err := exec.Command("dovecot", "-c", conf).Run(); err != nil {
		t.Fatalf("start dovecot: %v", err)
	}
	t.Cleanup(func() { _ = exec.Command("doveadm", "-c", conf, "stop").Run(); time.Sleep(500 * time.Millisecond) })
	time.Sleep(time.Second)

	previous := mailSearchDoveadmBase
	mailSearchDoveadmBase = []string{mailStoreDoveadm, "-c", conf}
	t.Cleanup(func() { mailSearchDoveadmBase = previous })
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	if line, err := mailSearchExec(ctx, dovecot24Search{}.mailboxCommand("box@ex.test", false)); err != nil {
		log, _ := os.ReadFile(filepath.Join(dir, "log"))
		t.Fatalf("index: %v %s\n%s", err, line, log)
	}
	indexDir := filepath.Join(box, "fts-flatcurve")
	if _, err := os.Stat(indexDir); err != nil {
		t.Fatalf("no index was written: %v", err)
	}
	search := func(off bool, word string) int {
		t.Helper()
		args := []string{"-c", conf}
		if off {
			args = append(args, "-o", "mail_plugins/fts=no", "-o", "mail_plugins/fts_flatcurve=no")
		}
		args = append(args, "search", "-u", "box@ex.test", "mailbox", "INBOX", "body", word)
		out, err := exec.Command("doveadm", args...).Output()
		if err != nil {
			t.Fatalf("search %q (off=%v): %v", word, off, err)
		}
		return len(strings.Fields(string(out))) / 2
	}
	// "payments" is not in any message; the index keeps the stem "payment".
	if withIndex, reading := search(false, "payments"), search(true, "payments"); withIndex != 20 || reading != 0 {
		t.Fatalf("payments: %d from the index (want 20), %d by reading (want 0)", withIndex, reading)
	}
	if turkish {
		if withIndex, reading := search(false, "kitaplarda"), search(true, "kitaplarda"); withIndex != 20 || reading != 0 {
			t.Fatalf("kitaplarda: %d from the index (want 20), %d by reading (want 0)", withIndex, reading)
		}
	} else {
		t.Log("this build has no Turkish stop words or language data: Turkish is not checked")
	}

	if line, err := mailSearchExec(ctx, dovecot24Search{}.mailboxCommand("box@ex.test", true)); err != nil {
		t.Fatalf("remove: %v %s", err, line)
	}
	if _, err := os.Stat(indexDir); !os.IsNotExist(err) {
		t.Fatalf("the index is still there after the removal: %v", err)
	}
	count := 0
	for _, folder := range []string{"new", "cur"} {
		entries, _ := os.ReadDir(filepath.Join(box, folder))
		count += len(entries)
	}
	if count != 40 {
		t.Fatalf("%d messages after the removal, want 40", count)
	}
}
