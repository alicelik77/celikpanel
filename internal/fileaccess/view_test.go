package fileaccess

import (
	"fmt"
	"strconv"
	"strings"
	"testing"
)

// The file access view (13 December 2026, docs/FILE-ACCESS-VIEW.md).

func viewEntry() Entry {
	return Entry{Username: "peptamino_net", SubscriptionID: 3, DomainID: 7, View: true, Domain: "peptamino.net"}
}

func TestValidDomainNameRefusesEveryUnsafeName(t *testing.T) {
	for _, name := range []string{
		"peptamino.net", "a.b", "shop.example.com", "xn--bcher-kva.example", "a-b.c-d.net", "1.2.3.4",
		strings.Repeat("a", 63) + ".net",
	} {
		if !ValidDomainName(name) {
			t.Errorf("%q refused", name)
		}
	}
	for _, name := range []string{
		"", "a", "ab", "localhost", "peptamino", // no dot
		"..", "a..b", ".a.b", "a.b.", ".", // empty labels
		"-a.b", "a-.b", "a.-b", "a.b-", // hyphen at a label's edge
		"Peptamino.net", "PEPTAMINO.NET", // upper case
		"a_b.net", "a b.net", "a/b.net", "../etc.net", "a\\b.net", "a\x00.net", "a\n.net", "a*.net", "a,b.net", "a!b.net",
		"ünlü.com", "a.b;", "a.b/", "/a.b",
		// A label too long, and 256 characters in all.
		strings.Repeat("a", 64) + ".net", strings.Repeat("a.", 127) + "aa",
		// The names the root already holds.
		"7", "bin", "etc", "README",
	} {
		if ValidDomainName(name) {
			t.Errorf("%q accepted", name)
		}
	}
}

func TestViewPaths(t *testing.T) {
	e := viewEntry()
	for _, pair := range [][2]string{
		{AccessRoot(), "/var/www/celikpanel/access"},
		{ViewRoot(e.Username), "/var/www/celikpanel/access/peptamino_net"},
		{ViewDir(e.Username, e.Domain), "/var/www/celikpanel/access/peptamino_net/peptamino.net"},
		{ViewUnitName(e.Username), "celikpanel-files-peptamino_net.service"},
		{ViewUnitPath(e.Username), "/etc/systemd/system/celikpanel-files-peptamino_net.service"},
		{ChrootFor(e), "/var/www/celikpanel/access/peptamino_net"},
		{StartDirFor(e), "/peptamino.net"},
		{OldLinkName(e), "7"},
		{AccessReadmePath(), "/var/www/celikpanel/access/README"},
		{ChrootFor(Entry{SubscriptionID: 3}), "/var/www/celikpanel/subscriptions/3/sites"},
		{StartDirFor(Entry{DomainID: 7}), "/7"},
	} {
		if pair[0] != pair[1] {
			t.Errorf("got %q, want %q", pair[0], pair[1])
		}
	}
	// The site's real home does not change.
	if SiteHome(3, 7) != "/var/www/celikpanel/subscriptions/3/sites/7" {
		t.Fatalf("site home moved: %s", SiteHome(3, 7))
	}
}

func TestEntryValidatesTheViewFields(t *testing.T) {
	good := viewEntry()
	if err := good.Validate(); err != nil {
		t.Fatal(err)
	}
	// No name, an unsafe name, a name or an old link without the view, upper case.
	for _, bad := range []Entry{
		{Username: "a", SubscriptionID: 1, DomainID: 1, View: true},
		{Username: "a", SubscriptionID: 1, DomainID: 1, View: true, Domain: "../x.net"},
		{Username: "a", SubscriptionID: 1, DomainID: 1, Domain: "a.net"},
		{Username: "a", SubscriptionID: 1, DomainID: 1, Old: true},
		{Username: "a", SubscriptionID: 1, DomainID: 1, View: true, Domain: "Upper.net", Old: true},
	} {
		if err := bad.Validate(); err == nil {
			t.Errorf("%+v accepted", bad)
		}
	}
	if _, err := AsView(Entry{Username: "a", SubscriptionID: 1, DomainID: 1}, "a.b/c", true); err == nil {
		t.Fatal("AsView accepted an unsafe name")
	}
	moved, err := AsView(Entry{Username: "a", SubscriptionID: 1, DomainID: 1, SSH: true, ReadOnly: true}, "a.net", true)
	if err != nil || !moved.View || !moved.Old || moved.Domain != "a.net" || !moved.SSH || !moved.ReadOnly {
		t.Fatalf("AsView: %+v %v", moved, err)
	}
}

// Every rendering of the drop-in: new, moved (old link), numbered, read-only,
// command line.
func TestSSHDropInRendersEveryLayout(t *testing.T) {
	entries := []Entry{
		{Username: "numbered_net", SubscriptionID: 3, DomainID: 5},
		{Username: "readonly_net", SubscriptionID: 4, DomainID: 6, ReadOnly: true, View: true, Domain: "readonly.net"},
		{Username: "moved_net", SubscriptionID: 3, DomainID: 8, View: true, Domain: "moved.net", Old: true},
		{Username: "shell_net", SubscriptionID: 3, DomainID: 9, SSH: true, View: true, Domain: "shell.net"},
		viewEntry(),
	}
	text, err := RenderSSHDropIn(entries, nil)
	if err != nil {
		t.Fatal(err)
	}
	state, body := Classify([]byte(text), true)
	if state != FileManaged {
		t.Fatalf("not sealed: %s", state)
	}
	for _, want := range []string{
		"# celikpanel-entry user=numbered_net subscription=3 domain=5 ssh=0\nMatch User numbered_net\n\tChrootDirectory /var/www/celikpanel/subscriptions/3/sites\n\tAuthorizedKeysFile /etc/ssh/celikpanel-keys/%u\n\tForceCommand internal-sftp -d /5 -u 0027\n",
		"# celikpanel-entry user=readonly_net subscription=4 domain=6 ssh=0 readonly=1 name=readonly.net view=1\nMatch User readonly_net\n\tChrootDirectory /var/www/celikpanel/access/readonly_net\n\tAuthorizedKeysFile /etc/ssh/celikpanel-keys/%u\n\tForceCommand internal-sftp -R -d /readonly.net -u 0027\n",
		"# celikpanel-entry user=moved_net subscription=3 domain=8 ssh=0 name=moved.net view=1 old=1\nMatch User moved_net\n\tChrootDirectory /var/www/celikpanel/access/moved_net\n\tAuthorizedKeysFile /etc/ssh/celikpanel-keys/%u\n\tForceCommand internal-sftp -d /moved.net -u 0027\n",
		"# celikpanel-entry user=shell_net subscription=3 domain=9 ssh=1 name=shell.net view=1\nMatch User shell_net\n\tChrootDirectory /var/www/celikpanel/access/shell_net\n\tAuthorizedKeysFile /etc/ssh/celikpanel-keys/%u\n\tDisableForwarding yes\n",
		"# celikpanel-entry user=peptamino_net subscription=3 domain=7 ssh=0 name=peptamino.net view=1\nMatch User peptamino_net\n\tChrootDirectory /var/www/celikpanel/access/peptamino_net\n",
		"# Every account below is confined to its own root under /var/www/celikpanel/access\n",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("drop-in lacks %q:\n%s", want, body)
		}
	}
	// No Subsystem inside a Match block (sshd refuses it there).
	if strings.Contains(body, "Subsystem") {
		t.Fatalf("a Subsystem line:\n%s", body)
	}
	read, _, err := ParseSSHDropIn(body)
	if err != nil {
		t.Fatal(err)
	}
	sorted, _ := sortedEntries(entries)
	if fmt.Sprint(read) != fmt.Sprint(sorted) {
		t.Fatalf("read back\n%+v\nwant\n%+v", read, sorted)
	}
}

// A line without the new keys renders exactly as earlier releases wrote it,
// and the header stays alpha.117's text while no account has a root of its own.
func TestSSHDropInWithoutViewsIsTheEarlierText(t *testing.T) {
	text, err := RenderSSHDropIn([]Entry{{Username: "example_com", SubscriptionID: 3, DomainID: 5}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	_, body := Classify([]byte(text), true)
	want := "# File access for hosting accounts (SFTP, and SSH with the ssh right).\n" +
		"# Every account below is confined to its subscription's folder; any other\n" +
		"# hosting account in group celikpanel-site cannot sign in over SSH.\n"
	if !strings.HasPrefix(body, want) {
		t.Fatalf("header changed:\n%s", body)
	}
	if !strings.Contains(body, "\n# celikpanel-entry user=example_com subscription=3 domain=5 ssh=0\nMatch User example_com\n") {
		t.Fatalf("entry line changed:\n%s", body)
	}
	// The record lines of earlier releases are read unchanged.
	entries, err := parseSSHDropInEntries("# celikpanel-entry user=a_net subscription=2 domain=4 ssh=1 readonly=1\n")
	if err != nil || len(entries) != 1 || entries[0] != (Entry{Username: "a_net", SubscriptionID: 2, DomainID: 4, SSH: true, ReadOnly: true}) {
		t.Fatalf("old line read as %+v %v", entries, err)
	}
}

func TestSSHDropInRefusesMalformedViewKeys(t *testing.T) {
	// No name, a name without view, an unsafe name, view or old not 1, old
	// without view, a malformed field, upper case.
	for _, line := range []string{
		"# celikpanel-entry user=a subscription=1 domain=1 ssh=0 view=1",
		"# celikpanel-entry user=a subscription=1 domain=1 ssh=0 name=a.net",
		"# celikpanel-entry user=a subscription=1 domain=1 ssh=0 name=../a.net view=1",
		"# celikpanel-entry user=a subscription=1 domain=1 ssh=0 name=a.net view=2",
		"# celikpanel-entry user=a subscription=1 domain=1 ssh=0 name=a.net view=1 old=yes",
		"# celikpanel-entry user=a subscription=1 domain=1 ssh=0 old=1",
		"# celikpanel-entry user=a subscription=1 domain=1 ssh=0 name=a.net view=1 stray",
		"# celikpanel-entry user=a subscription=1 domain=1 ssh=0 name=A.NET view=1",
	} {
		if _, err := parseSSHDropInEntries(line + "\n"); err == nil {
			t.Errorf("%q accepted", line)
		}
	}
}

// What the reader of the previous release (alpha.168) makes of a new line:
// it keeps the known keys and ignores name, view and old, so it reads the
// account in the numbered layout with the same identity; a drop-in it
// renders again closes the account into its subscription's folder (the
// rollback docs/FILE-ACCESS-VIEW.md describes).
func TestThePreviousReaderReadsANewLineAsNumbered(t *testing.T) {
	text, err := RenderSSHDropIn([]Entry{{Username: "moved_net", SubscriptionID: 3, DomainID: 8, SSH: true, View: true, Domain: "moved.net", Old: true}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	_, body := Classify([]byte(text), true)
	old, err := previousReleaseParse(body)
	if err != nil {
		t.Fatalf("the previous reader refused the new line: %v", err)
	}
	if len(old) != 1 || old[0] != (Entry{Username: "moved_net", SubscriptionID: 3, DomainID: 8, SSH: true}) {
		t.Fatalf("the previous reader read %+v", old)
	}
	again, err := RenderSSHDropIn(old, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(again, "\tChrootDirectory /var/www/celikpanel/subscriptions/3/sites\n") {
		t.Fatalf("rendered back:\n%s", again)
	}
}

// previousReleaseParse is alpha.168's parseSSHDropInEntries, as it was.
func previousReleaseParse(body string) ([]Entry, error) {
	var entries []Entry
	for _, line := range strings.Split(body, "\n") {
		if !strings.HasPrefix(line, entryMarker) {
			continue
		}
		fields := map[string]string{}
		for _, field := range strings.Fields(strings.TrimPrefix(line, entryMarker)) {
			key, value, ok := strings.Cut(field, "=")
			if !ok {
				return nil, fmt.Errorf("malformed entry %q", line)
			}
			fields[key] = value
		}
		subscription, err1 := strconv.Atoi(fields["subscription"])
		domain, err2 := strconv.Atoi(fields["domain"])
		if err1 != nil || err2 != nil || (fields["ssh"] != "0" && fields["ssh"] != "1") ||
			(fields["readonly"] != "" && fields["readonly"] != "1") {
			return nil, fmt.Errorf("malformed entry %q", line)
		}
		entries = append(entries, Entry{Username: fields["user"], SubscriptionID: subscription, DomainID: domain, SSH: fields["ssh"] == "1", ReadOnly: fields["readonly"] == "1"})
	}
	return entries, nil
}

func TestExpectedEffectiveConfigNamesTheOwnRoot(t *testing.T) {
	e := viewEntry()
	want := ExpectedSSHDEffective(e, true)
	if want["chrootdirectory"] != "/var/www/celikpanel/access/peptamino_net" || want["forcecommand"] != "internal-sftp -d /peptamino.net -u 0027" {
		t.Fatalf("expected %v", want)
	}
	output := "chrootdirectory /var/www/celikpanel/access/peptamino_net\nauthorizedkeysfile /etc/ssh/celikpanel-keys/%u\n" +
		"disableforwarding yes\npermittunnel no\nforcecommand internal-sftp -d /peptamino.net -u 0027\n"
	if err := CheckSSHDEffective(output, want); err != nil {
		t.Fatal(err)
	}
	// sshd still applying the numbered layout is not the new root.
	if err := CheckSSHDEffective(strings.Replace(output, "access/peptamino_net", "subscriptions/3/sites", 1), want); err == nil {
		t.Fatal("the numbered root was accepted as the new one")
	}
}

func TestFTPFolderFileOfEveryLayout(t *testing.T) {
	for _, tc := range []struct {
		entry Entry
		want  string
	}{
		{viewEntry(), "local_root=/var/www/celikpanel/access/peptamino_net\n"},
		{Entry{Username: "ro_net", SubscriptionID: 3, DomainID: 7, View: true, Domain: "ro.net", ReadOnly: true}, "local_root=/var/www/celikpanel/access/ro_net\nwrite_enable=NO\n"},
		{Entry{Username: "old_net", SubscriptionID: 3, DomainID: 7}, "local_root=/var/www/celikpanel/subscriptions/3/sites\n"},
	} {
		text, err := RenderVsftpdUserConf(tc.entry)
		if err != nil {
			t.Fatal(err)
		}
		state, body := Classify([]byte(text), true)
		if state != FileManaged || body != tc.want {
			t.Fatalf("%+v: %s %q", tc.entry, state, body)
		}
		// hide_file is not written (docs/FILE-ACCESS-VIEW.md: it matches
		// names in every folder, the site's own folders included).
		if strings.Contains(body, "hide_file") {
			t.Fatalf("hide_file written: %q", body)
		}
	}
}

func TestJailFilesUseTheDomainAsHome(t *testing.T) {
	users := []JailUser{{Name: "shell_net", UID: 1001, GID: 1001, Group: "shell_net", DomainID: 9, Home: "/shell.net"}}
	if got := RenderJailPasswd(users); !strings.Contains(got, "shell_net:x:1001:1001::/shell.net:/bin/bash\n") {
		t.Fatalf("passwd:\n%s", got)
	}
	profile := RenderJailProfile(users)
	if !strings.Contains(profile, "\tshell_net) HOME=/shell.net ;;\n") || !strings.HasPrefix(profile, "# Command line of a hosting account, closed to a root of its own.\n") {
		t.Fatalf("profile:\n%s", profile)
	}
	// The numbered layout keeps its text.
	numbered := []JailUser{{Name: "old_net", UID: 1002, GID: 1002, Group: "old_net", DomainID: 4}}
	if got := RenderJailPasswd(numbered); !strings.Contains(got, "old_net:x:1002:1002::/4:/bin/bash\n") {
		t.Fatalf("numbered passwd:\n%s", got)
	}
	if got := RenderJailProfile(numbered); !strings.HasPrefix(got, "# Command line of a hosting account, closed to its subscription's folder.\n") {
		t.Fatalf("numbered profile:\n%s", got)
	}
}

func TestViewUnitIsNativeAndSealed(t *testing.T) {
	text, err := RenderViewUnit(viewEntry(), "/usr/bin/mount", "/usr/bin/umount")
	if err != nil {
		t.Fatal(err)
	}
	state, body := Classify([]byte(text), true)
	if state != FileManaged {
		t.Fatalf("unit not sealed: %s", state)
	}
	for _, want := range []string{
		"[Unit]\nDescription=Site folder of peptamino_net for file access\n",
		"RequiresMountsFor=/var/www/celikpanel/subscriptions/3/sites/7 /var/www/celikpanel/access/peptamino_net\n",
		"Before=ssh.service sshd.service vsftpd.service\n",
		"Type=oneshot\nRemainAfterExit=yes\n",
		"ExecStart=/usr/bin/mount --bind -o nosuid,nodev /var/www/celikpanel/subscriptions/3/sites/7 /var/www/celikpanel/access/peptamino_net/peptamino.net\n",
		"ExecStart=/usr/bin/mount -o remount,bind,nosuid,nodev /var/www/celikpanel/access/peptamino_net/peptamino.net\n",
		"ExecStop=/usr/bin/umount /var/www/celikpanel/access/peptamino_net/peptamino.net\n",
		"[Install]\nWantedBy=multi-user.target\n",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("unit lacks %q:\n%s", want, body)
		}
	}
	// Nothing of CelikPanel runs at boot.
	for _, line := range strings.Split(body, "\n") {
		if strings.HasPrefix(line, "Exec") && strings.Contains(strings.ToLower(line), "celikpanel-") && !strings.Contains(line, "/var/www/celikpanel/") {
			t.Fatalf("a CelikPanel program in the unit: %s", line)
		}
	}
	if _, err := RenderViewUnit(Entry{Username: "a", SubscriptionID: 1, DomainID: 1}, "/usr/bin/mount", "/usr/bin/umount"); err == nil {
		t.Fatal("a numbered entry rendered a unit")
	}
	if _, err := RenderViewUnit(viewEntry(), "mount", "/usr/bin/umount"); err == nil {
		t.Fatal("a relative program accepted")
	}
	if !strings.Contains(RenderAccessReadme(), "not copies") || !strings.Contains(RenderAccessReadme(), "kopyaları değildir") {
		t.Fatal("the README does not say what the folders are")
	}
}

func TestViewMountProof(t *testing.T) {
	point := ViewDir("peptamino_net", "peptamino.net")
	line := func(mountPoint, options string) string {
		return "120 30 8:1 /var/www/celikpanel/subscriptions/3/sites/7 " + mountPoint + " " + options + " shared:1 - ext4 /dev/sda1 rw\n"
	}
	good := ParseMountInfo("22 1 8:1 / / rw,relatime shared:1 - ext4 /dev/sda1 rw\n" + line(point, "rw,nosuid,nodev,relatime"))
	if err := CheckViewMountFlags(good, point); err != nil {
		t.Fatal(err)
	}
	for name, table := range map[string]string{
		"missing":      "22 1 8:1 / / rw,relatime shared:1 - ext4 /dev/sda1 rw\n",
		"wrong target": line(point+"x", "rw,nosuid,nodev"),
		"no nosuid":    line(point, "rw,nodev,relatime"),
		"no nodev":     line(point, "rw,nosuid,relatime"),
		// The top mount is the one that counts: a later mount without the
		// flags over a good one.
		"covered": line(point, "rw,nosuid,nodev") + line(point, "rw,relatime"),
	} {
		if err := CheckViewMountFlags(ParseMountInfo(table), point); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
	// Spaces in a mount point are escaped in the table.
	spaced := ParseMountInfo("1 1 8:1 / /a\\040b rw,nosuid,nodev - ext4 x rw\n")
	if _, ok := MountAt(spaced, "/a b"); !ok {
		t.Fatal("escaped mount point not read")
	}
}
