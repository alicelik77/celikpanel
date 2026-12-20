//go:build linux

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// With Dovecot 2.4 installed and CELIKPANEL_DOVECOT_LAB=1 (the Debian 13
// development guest, as root): the users line written for a mailbox without a
// size limit (20 Dec 2026) really has no limit in Dovecot, although
// CelikPanel's drop-in sets 1024M as the default; Dovecot's own quota answer
// reads as no limit; and the hourly 90% warning leaves such a mailbox alone
// while it warns a sized one.
func TestDovecotNoLimitLineHasNoLimit(t *testing.T) {
	if os.Getenv("CELIKPANEL_DOVECOT_LAB") != "1" || os.Geteuid() != 0 {
		t.Skip("set CELIKPANEL_DOVECOT_LAB=1 and run as root in a guest with Dovecot 2.4")
	}
	version, err := exec.Command("dovecot", "--version").Output()
	if err != nil || !strings.HasPrefix(strings.TrimSpace(string(version)), "2.4") {
		t.Skip("Dovecot 2.4 is not installed")
	}
	dir, err := os.MkdirTemp("/tmp", "cpnl")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	if err := os.Chmod(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(dir, "vhosts")
	state := filepath.Join(dir, "state")
	conf := filepath.Join(dir, "dovecot.conf")
	users := filepath.Join(dir, "users")
	script := filepath.Join(dir, "warn.sh")
	previous := quotaWarningScriptPath
	quotaWarningScriptPath = script
	t.Cleanup(func() { quotaWarningScriptPath = previous })

	text := "dovecot_config_version = 2.4.1\ndovecot_storage_version = 2.4.1\n" +
		"base_dir = " + dir + "/run\nstate_dir = " + dir + "/statedir\nprotocols =\nlog_path = " + dir + "/log\n" +
		"default_internal_user = dovecot\ndefault_login_user = dovenull\n" +
		dovecotVirtualBody(true, root) + dovecotQuotaBody(true)
	text = strings.ReplaceAll(text, dovecotUsersPath, users)
	text = strings.ReplaceAll(text, "user = "+vmailUser, "user = root")
	text = strings.ReplaceAll(text, "/var/spool/postfix/"+mailQuotaPolicySocket, dir+"/run/quota-status")
	if !strings.Contains(text, "quota_storage_size = 1024M") {
		t.Fatalf("the drop-in no longer sets the 1024M default this test proves is overridden:\n%s", text)
	}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, sub := range []string{"run", "statedir", state} {
		if !filepath.IsAbs(sub) {
			sub = filepath.Join(dir, sub)
		}
		must(os.MkdirAll(sub, 0o755))
	}
	for _, box := range []string{"box", "free"} {
		for _, folder := range []string{"new", "cur", "tmp"} {
			must(os.MkdirAll(filepath.Join(root, "ex.test", box, folder), 0o755))
		}
	}
	must(os.WriteFile(conf, []byte(text), 0o644))
	must(os.WriteFile(users, []byte("box@ex.test:{PLAIN}x::::::"+dovecotQuotaFields(2)+"\n"+
		"free@ex.test:{PLAIN}x::::::"+dovecotQuotaFields(0)+"\n"), 0o644))
	must(os.WriteFile(script, []byte(sealQuotaWarning("#!/bin/sh\n", quotaWarningScriptBody(true, quotaWarningLDA(), "-c "+conf, "-c "+conf, state))), 0o755))
	// 1.9 MB straight into each maildir: over 90% of 2 MB.
	payload := strings.Repeat("0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcde\n", 30000)
	for _, box := range []string{"box", "free"} {
		must(os.WriteFile(filepath.Join(root, "ex.test", box, "new/1700000000.M1P1.host"), []byte("Subject: big\n\n"+payload), 0o644))
	}
	must(exec.Command("chown", "-R", vmailUID+":"+vmailGID, root).Run())
	// Run, not CombinedOutput: the daemon keeps a captured pipe open forever.
	if err := exec.Command("dovecot", "-c", conf).Run(); err != nil {
		t.Fatalf("start dovecot: %v", err)
	}
	t.Cleanup(func() { _ = exec.Command("doveadm", "-c", conf, "stop").Run(); time.Sleep(500 * time.Millisecond) })
	time.Sleep(time.Second)

	limitOf := func(address string) (int64, int64, string) {
		t.Helper()
		// The copy tool's own reading (dovecot24Copier.usage), with this test's settings.
		out, err := exec.Command("doveadm", "-c", conf, "-f", "flow", "quota", "get", "-u", address).Output()
		if err != nil {
			t.Fatalf("quota get %s: %v %s", address, err, out)
		}
		used, limit, err := parseDovecotQuota(out)
		if err != nil {
			t.Fatalf("quota get %s: %v %s", address, err, out)
		}
		return used, limit, string(out)
	}
	if used, limit, out := limitOf("free@ex.test"); limit != 0 || used < 1<<20 {
		t.Fatalf("the no-limit mailbox: used %d, limit %d\n%s", used, limit, out)
	}
	if _, limit, out := limitOf("box@ex.test"); limit != 2<<20 {
		t.Fatalf("the 2 MB mailbox: limit %d\n%s", limit, out)
	}

	if out, err := exec.Command("/bin/sh", script, "scan").CombinedOutput(); err != nil {
		t.Fatalf("scan: %v %s", err, out)
	}
	warnings := func(box string) int {
		n := 0
		for _, folder := range []string{"new", "cur"} {
			entries, _ := os.ReadDir(filepath.Join(root, "ex.test", box, folder))
			for _, entry := range entries {
				content, _ := os.ReadFile(filepath.Join(root, "ex.test", box, folder, entry.Name()))
				if strings.Contains(string(content), "Subject: Your mailbox is") {
					n++
				}
			}
		}
		return n
	}
	if warnings("box") != 1 || warnings("free") != 0 {
		log, _ := os.ReadFile(filepath.Join(dir, "log"))
		t.Fatalf("warnings: sized %d (want 1), no limit %d (want 0)\n%s", warnings("box"), warnings("free"), log)
	}
}
