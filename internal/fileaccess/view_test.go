package fileaccess

import (
	"fmt"
	"strings"
	"testing"
)

// File access under the domain name (13 December 2026,
// docs/FILE-ACCESS-VIEW.md): the account's own root is the only layout.

func viewEntry() Entry {
	return Entry{Username: "peptamino_net", SubscriptionID: 3, DomainID: 7, Domain: "peptamino.net"}
}

func TestValidDomainNameRefusesEveryUnsafeName(t *testing.T) {
	for _, name := range []string{
		"peptamino.net", "a.b", "shop.example.com", "xn--bcher-kva.example", "a-b.c-d.net",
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
		// Names of the jail and the README in the root, and a number.
		"7", "bin", "etc", "README",
		// An address is never a site's name (hostingpath.ValidSiteName).
		"1.2.3.4",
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
		{AccessReadmePath(), "/var/www/celikpanel/access/README"},
	} {
		if pair[0] != pair[1] {
			t.Errorf("got %q, want %q", pair[0], pair[1])
		}
	}
	// The one place the bound folder's host path is taken: the site's home,
	// named after its domain (D-053).
	if folder, err := SiteFolder(e); err != nil || folder != "/var/www/celikpanel/sites/peptamino.net" {
		t.Fatalf("site folder %q %v", folder, err)
	}
	bad := e
	bad.Domain = "Peptamino.net"
	if folder, err := SiteFolder(bad); err == nil {
		t.Fatalf("a name that is not canonical gave the folder %q", folder)
	}
}

func TestEntryNeedsAValidDomainName(t *testing.T) {
	good := viewEntry()
	if err := good.Validate(); err != nil {
		t.Fatal(err)
	}
	for _, domain := range []string{"", "../x.net", "Upper.net", "7"} {
		bad := good
		bad.Domain = domain
		if err := bad.Validate(); err == nil {
			t.Errorf("domain %q accepted", domain)
		}
	}
}

// Every rendering of the drop-in: SFTP only, read-only, command line.
func TestSSHDropInRendersEveryAccount(t *testing.T) {
	entries := []Entry{
		{Username: "readonly_net", SubscriptionID: 4, DomainID: 6, ReadOnly: true, Domain: "readonly.net"},
		{Username: "shell_net", SubscriptionID: 3, DomainID: 9, SSH: true, Domain: "shell.net"},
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
		"# File access for hosting accounts (SFTP, and SSH with the ssh right).\n" +
			"# Every account below is confined to its own root under /var/www/celikpanel/access,\n" +
			"# where its site's folder carries the domain's name; any other\n" +
			"# hosting account in group celikpanel-site cannot sign in over SSH.\n",
		"# celikpanel-entry user=readonly_net subscription=4 domain=6 ssh=0 readonly=1 name=readonly.net\nMatch User readonly_net\n\tChrootDirectory /var/www/celikpanel/access/readonly_net\n\tAuthorizedKeysFile /etc/ssh/celikpanel-keys/%u\n\tForceCommand internal-sftp -R -d /readonly.net -u 0027\n",
		"# celikpanel-entry user=shell_net subscription=3 domain=9 ssh=1 name=shell.net\nMatch User shell_net\n\tChrootDirectory /var/www/celikpanel/access/shell_net\n\tAuthorizedKeysFile /etc/ssh/celikpanel-keys/%u\n\tDisableForwarding yes\n",
		"# celikpanel-entry user=peptamino_net subscription=3 domain=7 ssh=0 name=peptamino.net\nMatch User peptamino_net\n\tChrootDirectory /var/www/celikpanel/access/peptamino_net\n\tAuthorizedKeysFile /etc/ssh/celikpanel-keys/%u\n\tForceCommand internal-sftp -d /peptamino.net -u 0027\n",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("drop-in lacks %q:\n%s", want, body)
		}
	}
	// No Subsystem inside a Match block (sshd refuses it there), and no
	// folder named after the site's number.
	if strings.Contains(body, "Subsystem") || strings.Contains(body, "/var/www/celikpanel/subscriptions") || strings.Contains(body, " -d /7 ") {
		t.Fatalf("drop-in:\n%s", body)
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

// A record line without a valid name= is not a line of this version: the
// whole record is unreadable, so nothing is rendered back from it.
func TestSSHDropInRefusesALineWithoutAValidName(t *testing.T) {
	for _, line := range []string{
		"# celikpanel-entry user=a subscription=1 domain=1 ssh=0",
		"# celikpanel-entry user=a subscription=1 domain=1 ssh=1 readonly=1",
		"# celikpanel-entry user=a subscription=1 domain=1 ssh=0 name=",
		"# celikpanel-entry user=a subscription=1 domain=1 ssh=0 name=../a.net",
		"# celikpanel-entry user=a subscription=1 domain=1 ssh=0 name=A.NET",
		"# celikpanel-entry user=a subscription=1 domain=1 ssh=0 name=7",
		"# celikpanel-entry user=a subscription=1 domain=1 ssh=0 name=a.net stray",
	} {
		if _, err := parseSSHDropInEntries(line + "\n"); err == nil {
			t.Errorf("%q accepted", line)
		}
	}
	entries, err := parseSSHDropInEntries("# celikpanel-entry user=a_net subscription=2 domain=4 ssh=1 readonly=1 name=a.net\n")
	if err != nil || len(entries) != 1 || entries[0] != (Entry{Username: "a_net", SubscriptionID: 2, DomainID: 4, SSH: true, ReadOnly: true, Domain: "a.net"}) {
		t.Fatalf("line read as %+v %v", entries, err)
	}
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
	// sshd applying another root is not this one.
	if err := CheckSSHDEffective(strings.Replace(output, "access/peptamino_net", "access/other_net", 1), want); err == nil {
		t.Fatal("another root was accepted")
	}
}

func TestFTPFolderFileIsTheOwnRoot(t *testing.T) {
	for _, tc := range []struct {
		entry Entry
		want  string
	}{
		{viewEntry(), "local_root=/var/www/celikpanel/access/peptamino_net\n"},
		{Entry{Username: "ro_net", SubscriptionID: 3, DomainID: 7, Domain: "ro.net", ReadOnly: true}, "local_root=/var/www/celikpanel/access/ro_net\nwrite_enable=NO\n"},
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
	if _, err := RenderVsftpdUserConf(Entry{Username: "a_net", SubscriptionID: 3, DomainID: 7}); err == nil {
		t.Fatal("an entry without a domain name rendered an FTP folder file")
	}
}

func TestJailFilesUseTheDomainAsHome(t *testing.T) {
	users := []JailUser{{Name: "shell_net", UID: 1001, GID: 1001, Group: "shell_net", Home: "/shell.net"}}
	if got := RenderJailPasswd(users); !strings.Contains(got, "shell_net:x:1001:1001::/shell.net:/bin/bash\n") {
		t.Fatalf("passwd:\n%s", got)
	}
	profile := RenderJailProfile(users)
	if !strings.Contains(profile, "\tshell_net) HOME=/shell.net ;;\n") || !strings.HasPrefix(profile, "# Command line of a hosting account, closed to a root of its own.\n") {
		t.Fatalf("profile:\n%s", profile)
	}
}

func TestViewUnitIsNativeAndSealed(t *testing.T) {
	text, err := RenderViewUnit(viewEntry(), "/usr/bin/mount", "/usr/bin/umount", "/usr/bin/flock")
	if err != nil {
		t.Fatal(err)
	}
	state, body := Classify([]byte(text), true)
	if state != FileManaged {
		t.Fatalf("unit not sealed: %s", state)
	}
	folder, err := SiteFolder(viewEntry())
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"[Unit]\nDescription=Site folder of peptamino_net for file access\n",
		"RequiresMountsFor=" + folder + " /var/www/celikpanel/access/peptamino_net\n",
		"Before=ssh.service sshd.service vsftpd.service\n",
		"AssertPathIsDirectory=/var/www/celikpanel/access\n",
		"Type=oneshot\nRemainAfterExit=yes\n",
		// R4c (review A's F2): every mount and unmount under the views' root's lock
		"ExecStart=/usr/bin/flock /var/www/celikpanel/access /usr/bin/mount --bind -o nosuid,nodev " + folder + " /var/www/celikpanel/access/peptamino_net/peptamino.net\n",
		"ExecStart=/usr/bin/flock /var/www/celikpanel/access /usr/bin/mount -o remount,bind,nosuid,nodev /var/www/celikpanel/access/peptamino_net/peptamino.net\n",
		"ExecStop=/usr/bin/flock /var/www/celikpanel/access /usr/bin/umount /var/www/celikpanel/access/peptamino_net/peptamino.net\n",
		"ExecStopPost=-/usr/bin/flock /var/www/celikpanel/access /usr/bin/umount -q /var/www/celikpanel/access/peptamino_net/peptamino.net\n",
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
	if _, err := RenderViewUnit(Entry{Username: "a", SubscriptionID: 1, DomainID: 1}, "/usr/bin/mount", "/usr/bin/umount", "/usr/bin/flock"); err == nil {
		t.Fatal("an entry without a domain name rendered a unit")
	}
	if _, err := RenderViewUnit(viewEntry(), "mount", "/usr/bin/umount", "/usr/bin/flock"); err == nil {
		t.Fatal("a relative program accepted")
	}
	if _, err := RenderViewUnit(viewEntry(), "/usr/bin/mount", "/usr/bin/umount", "flock"); err == nil {
		t.Fatal("a relative flock accepted")
	}
	// No mount or unmount line runs without the lock.
	for _, line := range strings.Split(body, "\n") {
		if strings.HasPrefix(line, "Exec") && (strings.Contains(line, "mount ") || strings.Contains(line, "umount ")) &&
			!strings.Contains(line, "=/usr/bin/flock /var/www/celikpanel/access /usr/bin/") && !strings.Contains(line, "=-/usr/bin/flock /var/www/celikpanel/access /usr/bin/") {
			t.Fatalf("a mount line without the views' root's lock: %s", line)
		}
	}
	readme := RenderAccessReadme()
	if !strings.Contains(readme, "not copies") || !strings.Contains(readme, "kopyaları değildir") || strings.Contains(readme, "subscriptions") {
		t.Fatal("the README does not say what the folders are")
	}
}

func TestViewMountProof(t *testing.T) {
	point := ViewDir("peptamino_net", "peptamino.net")
	line := func(mountPoint, options string) string {
		return "120 30 8:1 /srv/site " + mountPoint + " " + options + " shared:1 - ext4 /dev/sda1 rw\n"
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
