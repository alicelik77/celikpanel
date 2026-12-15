package fileaccess

import (
	"strings"
	"testing"
)

func TestSealAndClassifyDetectOwnerEdits(t *testing.T) {
	sealed := Seal("x", "a=1\n")
	if state, body := Classify([]byte(sealed), true); state != FileManaged || body != "a=1\n" {
		t.Fatalf("sealed text classified %s %q", state, body)
	}
	if state, _ := Classify([]byte(sealed+"b=2\n"), true); state != FileOwner {
		t.Fatalf("edited text classified %s", state)
	}
	if state, _ := Classify([]byte("listen=YES\n"), true); state != FileOwner {
		t.Fatalf("distro text classified %s", state)
	}
	if state, _ := Classify(nil, false); state != FileAbsent {
		t.Fatalf("missing file classified %s", state)
	}
}

func TestSSHDropInConfinesEveryAccountAndDeniesTheRest(t *testing.T) {
	text, err := RenderSSHDropIn([]Entry{
		{Username: "shop_test", SubscriptionID: 7, DomainID: 12, SSH: true, Domain: "shop.test"},
		{Username: "example_com", SubscriptionID: 3, DomainID: 5, Domain: "example.com"},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	state, body := Classify([]byte(text), true)
	if state != FileManaged {
		t.Fatalf("rendered drop-in is not sealed: %s", state)
	}
	for _, want := range []string{
		"Match User example_com\n\tChrootDirectory /var/www/celikpanel/access/example_com\n\tAuthorizedKeysFile /etc/ssh/celikpanel-keys/%u\n\tForceCommand internal-sftp -d /example.com -u 0027\n\tPermitTTY no\n\tDisableForwarding yes\n",
		"Match User shop_test\n\tChrootDirectory /var/www/celikpanel/access/shop_test\n\tAuthorizedKeysFile /etc/ssh/celikpanel-keys/%u\n\tDisableForwarding yes\n",
		"Match Group celikpanel-site User !example_com,!shop_test,*\n\tDenyGroups celikpanel-site\n",
		"\nMatch all\n",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("drop-in lacks %q:\n%s", want, body)
		}
	}
	// The command-line account has no ForceCommand: its block ends before
	// the next marker without one.
	shop := body[strings.Index(body, "Match User shop_test"):]
	shop = shop[:strings.Index(shop, "\n\n")]
	if strings.Contains(shop, "ForceCommand") {
		t.Fatalf("ssh account is forced to SFTP:\n%s", shop)
	}
	entries, err := parseSSHDropInEntries(body)
	if err != nil || len(entries) != 2 || entries[0].Username != "example_com" || entries[1].SSH != true || entries[1].DomainID != 12 {
		t.Fatalf("entries read back %+v %v", entries, err)
	}
}

func TestSSHDropInWithoutAccountsStillDeniesHostingAccounts(t *testing.T) {
	text, err := RenderSSHDropIn(nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(text, "Match Group celikpanel-site\n\tDenyGroups celikpanel-site\n") {
		t.Fatalf("empty drop-in:\n%s", text)
	}
}

func TestSSHDropInRefusesUnsafeNamesAndDuplicates(t *testing.T) {
	for _, name := range []string{"a*", "!root", "a,b", "a b", "", "UPPER", strings.Repeat("a", 33)} {
		if _, err := RenderSSHDropIn([]Entry{{Username: name, SubscriptionID: 1, DomainID: 1, Domain: "a.net"}}, nil); err == nil {
			t.Fatalf("name %q accepted", name)
		}
	}
	if _, err := RenderSSHDropIn([]Entry{{Username: "a", SubscriptionID: 1, DomainID: 1, Domain: "a.net"}, {Username: "a", SubscriptionID: 1, DomainID: 2, Domain: "b.net"}}, nil); err == nil {
		t.Fatal("duplicate accepted")
	}
}

func TestEffectiveConfigCheck(t *testing.T) {
	entry := Entry{Username: "example_com", SubscriptionID: 3, DomainID: 5, Domain: "example.com"}
	output := "port 22\nchrootdirectory /var/www/celikpanel/access/example_com\nauthorizedkeysfile /etc/ssh/celikpanel-keys/%u\n" +
		"disableforwarding yes\npermittunnel no\nforcecommand internal-sftp -d /example.com -u 0027\n"
	if err := CheckSSHDEffective(output, ExpectedSSHDEffective(entry, true)); err != nil {
		t.Fatal(err)
	}
	// A server whose sshd_config does not include the drop-in folder.
	if err := CheckSSHDEffective("port 22\nchrootdirectory none\n", ExpectedSSHDEffective(entry, true)); err == nil {
		t.Fatal("missing chroot accepted")
	}
	if err := CheckSSHDEffective("denygroups other celikpanel-site\n", ExpectedSSHDEffective(entry, false)); err != nil {
		t.Fatal(err)
	}
}

func TestMergeEntry(t *testing.T) {
	entries := []Entry{{Username: "a", SubscriptionID: 1, DomainID: 1}}
	added := MergeEntry(entries, Entry{Username: "b", SubscriptionID: 1, DomainID: 2, SSH: true}, true)
	if len(added) != 2 {
		t.Fatalf("add: %+v", added)
	}
	changed := MergeEntry(added, Entry{Username: "b", SubscriptionID: 1, DomainID: 2}, true)
	if e, _ := FindEntry(changed, "b"); e.SSH {
		t.Fatalf("change: %+v", changed)
	}
	removed := MergeEntry(changed, Entry{Username: "a"}, false)
	if _, ok := FindEntry(removed, "a"); ok || len(removed) != 1 {
		t.Fatalf("remove: %+v", removed)
	}
}

func TestShellAndPasswordDecisions(t *testing.T) {
	if ShellFor(true, true) != JailShell || ShellFor(true, false) != NoLoginShell || ShellFor(false, true) != NoLoginShell {
		t.Fatal("shell decision")
	}
	for shell, usable := range map[string]bool{"/bin/bash": true, "/usr/sbin/nologin": false, "/bin/false": false, "": false, "/bin/sh": true} {
		if UsableShell(shell) != usable {
			t.Fatalf("UsableShell(%q)", shell)
		}
	}
	for field, want := range map[string]PasswordState{
		"": PasswordEmpty, "*": PasswordNone, "!": PasswordDisabled, "!!": PasswordDisabled,
		"$y$j9T$abc": PasswordSet, "!$6$abc": PasswordLocked,
	} {
		if got := ClassifyShadowPassword(field); got != want {
			t.Fatalf("shadow %q = %s, want %s", field, got, want)
		}
	}
	for _, bad := range []string{"short", "line\nbreak", "tab\there!!", strings.Repeat("x", 129)} {
		if ValidatePassword(bad) == nil {
			t.Fatalf("password %q accepted", bad)
		}
	}
	if err := ValidatePassword("correct horse: battery"); err != nil {
		t.Fatal(err)
	}
}

func TestChrootSafety(t *testing.T) {
	chain := ChrootChain("/var/www/celikpanel/access/example_com")
	if len(chain) != 6 || chain[0] != "/" || chain[5] != "/var/www/celikpanel/access/example_com" {
		t.Fatalf("chain %v", chain)
	}
	safe := []DirInfo{{Path: "/", IsDir: true, Mode: 0o755}, {Path: "/var", IsDir: true, Mode: 0o751}}
	if dir, _ := UnsafeChrootComponent(safe); dir != "" {
		t.Fatalf("safe chain refused at %s", dir)
	}
	if dir, reason := UnsafeChrootComponent(append(safe, DirInfo{Path: "/var/www", IsDir: true, UID: 33, Mode: 0o755})); dir != "/var/www" || reason != "not owned by root" {
		t.Fatalf("foreign owner: %s %s", dir, reason)
	}
	if dir, _ := UnsafeChrootComponent(append(safe, DirInfo{Path: "/var/www", IsDir: true, Mode: 0o775})); dir != "/var/www" {
		t.Fatal("group-writable accepted")
	}
}

// alpha.118 (D-044): a full disk makes FTP and SFTP read-only; the record
// lives in the drop-in's own entry lines and reads back.
func TestReadOnlyEntriesCloseUploadsAndReadBack(t *testing.T) {
	entries := []Entry{
		{Username: "full_example", SubscriptionID: 7, DomainID: 70, Domain: "full.example", ReadOnly: true},
		{Username: "free_example", SubscriptionID: 8, DomainID: 80, Domain: "free.example"},
	}
	text, err := RenderSSHDropIn(entries, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(text, "ForceCommand internal-sftp -R -d /full.example -u 0027") || !strings.Contains(text, "ForceCommand internal-sftp -d /free.example -u 0027") {
		t.Fatalf("drop-in:\n%s", text)
	}
	_, body := Classify([]byte(text), true)
	parsed, err := parseSSHDropInEntries(body)
	if err != nil || len(parsed) != 2 || parsed[0].ReadOnly == parsed[1].ReadOnly {
		t.Fatalf("parsed %+v %v", parsed, err)
	}
	if ExpectedSSHDEffective(entries[0], true)["forcecommand"] != "internal-sftp -R -d /full.example -u 0027" {
		t.Fatal("the effective check does not expect read-only")
	}
	ftp, err := RenderVsftpdUserConf(entries[0])
	if err != nil || !strings.Contains(ftp, "write_enable=NO") {
		t.Fatalf("vsftpd user conf: %q %v", ftp, err)
	}
	if open, _ := RenderVsftpdUserConf(entries[1]); strings.Contains(open, "write_enable") {
		t.Fatal("a free subscription is read-only")
	}
	// A line without the readonly field reads as writable.
	plain, err := parseSSHDropInEntries(entryMarker + "user=plain_example subscription=1 domain=2 ssh=0 name=plain.example\n")
	if err != nil || len(plain) != 1 || plain[0].ReadOnly {
		t.Fatalf("an entry line without readonly: %+v %v", plain, err)
	}
	if _, err := parseSSHDropInEntries(entryMarker + "user=plain_example subscription=1 domain=2 ssh=0 readonly=yes name=plain.example\n"); err == nil {
		t.Fatal("a malformed readonly field was accepted")
	}
}
