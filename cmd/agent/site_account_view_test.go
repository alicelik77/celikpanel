package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/alicelik/celikpanel/internal/sitesandbox"
)

const accountViewTestPasswd = `root:x:0:0:root:/root:/bin/bash
daemon:x:1:1:daemon:/usr/sbin:/usr/sbin/nologin
www-data:x:33:33:www-data:/var/www:/usr/sbin/nologin
postfix:x:107:113::/var/spool/postfix:/usr/sbin/nologin
nobody:x:65534:65534:nobody:/nonexistent:/usr/sbin/nologin
debian:x:1000:1000:Server owner:/home/debian:/bin/bash
shop_example_com:x:1001:1001::/var/www/celikpanel/sites/shop.example.com:/usr/sbin/nologin
other_example_net:x:1002:1002::/var/www/celikpanel/sites/other.example.net:/usr/sbin/nologin
+nisuser::::::
# a comment
broken:line
`

const accountViewTestGroup = `root:x:0:
daemon:x:1:
www-data:x:33:shop_example_com,other_example_net
postfix:x:113:
celikpanel-site:x:998:shop_example_com,other_example_net
nogroup:x:65534:
debian:x:1000:
shop_example_com:x:1001:
other_example_net:x:1002:
shared_team:x:1500:shop_example_com,other_example_net
`

// accountViewTestHost points the Agent's account files at a test folder.
func accountViewTestHost(t *testing.T) (root string) {
	t.Helper()
	base := t.TempDir()
	root = filepath.Join(base, "celikpanel-passwd")
	oldRoot, oldPasswd, oldGroup, oldDefs, oldChown := accountViewRoot, accountViewPasswdSrc, accountViewGroupSrc, accountViewLoginDefs, accountViewChown
	t.Cleanup(func() {
		accountViewRoot, accountViewPasswdSrc, accountViewGroupSrc, accountViewLoginDefs, accountViewChown = oldRoot, oldPasswd, oldGroup, oldDefs, oldChown
	})
	accountViewRoot = root
	accountViewPasswdSrc = filepath.Join(base, "passwd")
	accountViewGroupSrc = filepath.Join(base, "group")
	accountViewLoginDefs = filepath.Join(base, "login.defs")
	for path, text := range map[string]string{
		accountViewPasswdSrc: accountViewTestPasswd, accountViewGroupSrc: accountViewTestGroup,
		accountViewLoginDefs: "# login.defs\nUID_MIN 1000\nGID_MIN\t\t1000\n",
	} {
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// TestTheFilteredAccountFilesHoldTheSystemAndTheSitesOwnAccountOnly (R4b, a
// and b): the system's accounts and groups are in, the site's own account and
// group are in, another site's account and group and the server owner's are
// out, and a member list names no other site; a NIS line, a comment and a
// malformed line are left out.
func TestTheFilteredAccountFilesHoldTheSystemAndTheSitesOwnAccountOnly(t *testing.T) {
	root := accountViewTestHost(t)
	if err := prepareSiteAccountView("shop_example_com"); err != nil {
		t.Fatal(err)
	}
	passwd, err := os.ReadFile(filepath.Join(root, "shop_example_com", "passwd"))
	if err != nil {
		t.Fatal(err)
	}
	group, err := os.ReadFile(filepath.Join(root, "shop_example_com", "group"))
	if err != nil {
		t.Fatal(err)
	}
	wantPasswd := "root:x:0:0:root:/root:/bin/bash\ndaemon:x:1:1:daemon:/usr/sbin:/usr/sbin/nologin\n" +
		"www-data:x:33:33:www-data:/var/www:/usr/sbin/nologin\npostfix:x:107:113::/var/spool/postfix:/usr/sbin/nologin\n" +
		"nobody:x:65534:65534:nobody:/nonexistent:/usr/sbin/nologin\n" +
		"shop_example_com:x:1001:1001::/var/www/celikpanel/sites/shop.example.com:/usr/sbin/nologin\n"
	if string(passwd) != wantPasswd {
		t.Fatalf("passwd:\n%s", passwd)
	}
	wantGroup := "root:x:0:\ndaemon:x:1:\nwww-data:x:33:shop_example_com\npostfix:x:113:\n" +
		"celikpanel-site:x:998:shop_example_com\nnogroup:x:65534:\nshop_example_com:x:1001:\nshared_team:x:1500:shop_example_com\n"
	if string(group) != wantGroup {
		t.Fatalf("group:\n%s", group)
	}
	for _, other := range []string{"other_example_net", "debian", "nisuser"} {
		if strings.Contains(string(passwd)+string(group), other) {
			t.Fatalf("%s is in the filtered files", other)
		}
	}
}

// TestTheFilteredAccountFilesAreRootsAndRewrittenAtCreateAndDelete (R4b, b):
// the folders are 0700, the files 0644, both root's (checked through the
// chown seam, and on disk when the tests run as root); a file is replaced only
// when its content changes; a deleted account's folder goes; the start's
// refresh rewrites the kept ones and removes those of accounts that are gone.
func TestTheFilteredAccountFilesAreRootsAndRewrittenAtCreateAndDelete(t *testing.T) {
	root := accountViewTestHost(t)
	var chowned []string
	accountViewChown = func(path string, uid, gid int) error {
		if uid != 0 || gid != 0 {
			t.Fatalf("%s given to %d:%d", path, uid, gid)
		}
		chowned = append(chowned, path)
		if os.Geteuid() == 0 {
			return os.Chown(path, uid, gid)
		}
		return nil
	}
	if err := prepareSiteAccountView("shop_example_com"); err != nil {
		t.Fatal(err)
	}
	for path, mode := range map[string]os.FileMode{
		root: 0o700, filepath.Join(root, "shop_example_com"): 0o700,
		filepath.Join(root, "shop_example_com", "passwd"): 0o644, filepath.Join(root, "shop_example_com", "group"): 0o644,
	} {
		info, err := os.Lstat(path)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != mode {
			t.Fatalf("%s: mode %v, want %v", path, info.Mode().Perm(), mode)
		}
		if st, ok := info.Sys().(*syscall.Stat_t); ok && os.Geteuid() == 0 && (st.Uid != 0 || st.Gid != 0) {
			t.Fatalf("%s: owner %d:%d", path, st.Uid, st.Gid)
		}
		found := false
		for _, c := range chowned {
			found = found || c == path || filepath.Dir(c) == filepath.Dir(path) && strings.Contains(filepath.Base(c), "."+filepath.Base(path)+".new-")
		}
		if !found {
			t.Fatalf("%s was not given to root: %v", path, chowned)
		}
	}
	// Unchanged content: the file is not replaced.
	passwdPath := filepath.Join(root, "shop_example_com", "passwd")
	before, _ := os.Stat(passwdPath)
	if err := prepareSiteAccountView("shop_example_com"); err != nil {
		t.Fatal(err)
	}
	after, _ := os.Stat(passwdPath)
	if !os.SameFile(before, after) {
		t.Fatal("an unchanged file was replaced")
	}
	// A second site's account is created: its own files; the first site's do
	// not name it.
	if err := prepareSiteAccountView("other_example_net"); err != nil {
		t.Fatal(err)
	}
	if raw, _ := os.ReadFile(passwdPath); strings.Contains(string(raw), "other_example_net") {
		t.Fatal("the first site's files name the second site")
	}
	if raw, _ := os.ReadFile(filepath.Join(root, "other_example_net", "passwd")); !strings.Contains(string(raw), "other_example_net:x:1002") || strings.Contains(string(raw), "shop_example_com") {
		t.Fatalf("the second site's files:\n%s", raw)
	}
	// A deleted account's folder goes.
	if err := removeSiteAccountView("other_example_net"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "other_example_net")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the deleted account's folder stayed: %v", err)
	}
	// At the start: a folder of an account that is gone is removed, a kept one
	// is written again from today's files.
	if err := os.MkdirAll(filepath.Join(root, "gone_example_org"), 0o700); err != nil {
		t.Fatal(err)
	}
	newer := strings.Replace(accountViewTestPasswd, "/var/www/celikpanel/sites/shop.example.com", "/var/www/celikpanel/sites/shop.example.com-moved", 1)
	if err := os.WriteFile(accountViewPasswdSrc, []byte(newer), 0o644); err != nil {
		t.Fatal(err)
	}
	written, removed, err := refreshSiteAccountViews()
	if err != nil || written != 1 || removed != 1 {
		t.Fatalf("refresh = %d written, %d removed, %v", written, removed, err)
	}
	if raw, _ := os.ReadFile(passwdPath); !strings.Contains(string(raw), "shop.example.com-moved") {
		t.Fatalf("the kept folder was not written again:\n%s", raw)
	}
	if _, err := os.Stat(filepath.Join(root, "gone_example_org")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("the gone account's folder stayed")
	}
	// Names that are not a site account's are refused, never a path.
	for _, bad := range []string{"root", "../etc", "a/b", "", "UPPER"} {
		if err := prepareSiteAccountView(bad); err == nil {
			t.Fatalf("%q accepted", bad)
		}
	}
}

// TestAUnitWhoseAccountFilesCannotBeWrittenIsRefusedPlainly (R4b, b): with
// the Agent's hook set, a render whose filtered files cannot be written is
// refused with a plain reason, for a unit file and for a transient step;
// nothing that binds a missing file or the real one is rendered.
func TestAUnitWhoseAccountFilesCannotBeWrittenIsRefusedPlainly(t *testing.T) {
	root := accountViewTestHost(t)
	old := sitesandbox.PrepareAccountView
	t.Cleanup(func() { sitesandbox.PrepareAccountView = old })
	sitesandbox.PrepareAccountView = prepareSiteAccountView
	// The folder's place is taken by a file: nothing can be written there.
	if err := os.WriteFile(root, []byte("not a folder"), 0o600); err != nil {
		t.Fatal(err)
	}
	p := sitesandbox.Profile{Kind: sitesandbox.KindProgram, Unit: "celikrt-5.service", User: "shop_example_com", Group: "shop_example_com",
		AppDir: "/var/www/celikpanel/sites/shop.example.com/app", Port: 30010,
		Limits: sitesandbox.Limits{MemoryMB: 512, CPUPercent: 100, Tasks: 128}, Level: sitesandbox.LevelFull}
	caps := sitesandbox.Caps{SystemdVersion: 257, BPFFramework: true, CgroupV2: true, NFTSocketCgroup: true}
	for name, render := range map[string]func(sitesandbox.Profile, sitesandbox.Caps) ([]string, error){
		"unit": sitesandbox.Directives, "transient": sitesandbox.TransientDirectives,
	} {
		lines, err := render(p, caps)
		if err == nil || lines != nil || !strings.Contains(err.Error(), "account_view_unwritten") || !strings.Contains(err.Error(), "shop_example_com") {
			t.Fatalf("%s: lines %v, error %v", name, lines, err)
		}
	}
	// Once the place is free, the same render writes the files and binds them.
	if err := os.Remove(root); err != nil {
		t.Fatal(err)
	}
	lines, err := sitesandbox.Directives(p, caps)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.Join(lines, "\n"), sitesandbox.AccountViewLine("shop_example_com")) {
		t.Fatalf("the unit does not bind the files: %v", lines)
	}
	if _, err := os.Stat(filepath.Join(root, "shop_example_com", "passwd")); err != nil {
		t.Fatalf("the render did not write the files first: %v", err)
	}
}

// TestTheFilterLeavesOutACustomerWhateverItsIDAndRefusesAMissingOwnLine (the
// R4b correction round, the security review's S5): a customer's account made
// below UID_MIN (by hand, an import, a changed login.defs), whose home is a
// site's or a file-access view's, or that is a member of the sites' group, and
// a customer's group below GID_MIN of the same name, are left out of every
// other site's files as they would be above it; the system's accounts and the
// site's own stay. An account without its own line in /etc/passwd gets no
// files: the render is refused plainly instead of a unit that runs nameless.
func TestTheFilterLeavesOutACustomerWhateverItsIDAndRefusesAMissingOwnLine(t *testing.T) {
	root := accountViewTestHost(t)
	low := accountViewTestPasswd +
		"old_example_org:x:900:900::/var/www/celikpanel/sites/old.example.org:/usr/sbin/nologin\n" +
		"view_example_org:x:901:901::/var/www/celikpanel/access/view_example_org:/usr/sbin/nologin\n" +
		"member_example_org:x:902:902::/srv/elsewhere:/usr/sbin/nologin\n" +
		"primary_example_org:x:903:998::/srv/elsewhere2:/usr/sbin/nologin\n"
	lowGroups := strings.Replace(accountViewTestGroup, "celikpanel-site:x:998:shop_example_com,other_example_net",
		"celikpanel-site:x:998:shop_example_com,other_example_net,member_example_org", 1) +
		"old_example_org:x:900:\nview_example_org:x:901:\nmember_example_org:x:902:\nother_team:x:950:old_example_org,shop_example_com\n"
	if err := os.WriteFile(accountViewPasswdSrc, []byte(low), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(accountViewGroupSrc, []byte(lowGroups), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := prepareSiteAccountView("shop_example_com"); err != nil {
		t.Fatal(err)
	}
	passwd, _ := os.ReadFile(filepath.Join(root, "shop_example_com", "passwd"))
	group, _ := os.ReadFile(filepath.Join(root, "shop_example_com", "group"))
	for _, other := range []string{"old_example_org", "view_example_org", "member_example_org", "primary_example_org", "other_example_net"} {
		if strings.Contains(string(passwd)+string(group), other) {
			t.Fatalf("%s is in the filtered files:\n%s\n%s", other, passwd, group)
		}
	}
	for _, kept := range []string{"root:x:0:0:", "www-data:x:33:", "postfix:x:107:", "nobody:x:65534:", "shop_example_com:x:1001:"} {
		if !strings.Contains(string(passwd), kept) {
			t.Fatalf("%s is missing:\n%s", kept, passwd)
		}
	}
	if !strings.Contains(string(group), "\nother_team:x:950:shop_example_com\n") || !strings.Contains(string(group), "\ncelikpanel-site:x:998:shop_example_com\n") {
		t.Fatalf("a kept group's members:\n%s", group)
	}
	// An account without its own line: refused, nothing written for it.
	err := prepareSiteAccountView("ldap_only_account")
	if !errors.Is(err, errAccountViewNoOwnLine) {
		t.Fatalf("err = %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "ldap_only_account")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("files were written for it: %v", err)
	}
}
