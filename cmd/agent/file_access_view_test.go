package main

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/fileaccess"
	"github.com/alicelik/celikpanel/internal/transport"
)

// File access under the domain name (13 December 2026,
// docs/FILE-ACCESS-VIEW.md): order, proof, refusals, put-backs and ends of
// the account's own root, on the fake host of file_access_test.go.

// fileAccessViewFake adds the own root's seams to the fake host: a mount
// table the fake systemd fills when it starts an account's unit, roots that
// exist, and what a test makes fail.
type fileAccessViewFake struct {
	host *fileAccessFakeHost
	// mounts is the mount table: point -> options.
	mounts map[string]string
	roots  map[string]bool
	// mountOptions are the options a started unit gets; empty: nosuid,nodev.
	mountOptions string
	// noMount: the unit starts but attaches nothing.
	noMount bool
	// otherFolder: what is attached is not the site's folder.
	otherFolder bool
	// prepareErr fails making the root.
	prepareErr error
	// shared are the accounts whose group is not their own.
	shared   map[string]bool
	prepared []fileaccess.Entry
	jailDirs []string
	jails    []fileAccessJailPlan
	// jailHere are the roots that hold a jail's top-level names.
	jailHere map[string]bool
}

func installFileAccessViewFake(t *testing.T) *fileAccessViewFake {
	t.Helper()
	host := installFileAccessBareHost(t)
	fake := &fileAccessViewFake{host: host, mounts: map[string]string{}, roots: map[string]bool{}, shared: map[string]bool{}, jailHere: map[string]bool{}}
	savedPrepare, savedRemoveRoot, savedRemoveJail := fileAccessViewPrepare, fileAccessViewRemoveRoot, fileAccessRemoveJailDir
	savedTable, savedSame, savedGroup, savedPrograms := fileAccessMountTable, fileAccessSameDir, fileAccessGroupPrivate, fileAccessViewPrograms
	savedRun, savedEnsureJail, savedLeft, savedJailLeft := fileAccessRun, fileAccessEnsureJail, fileAccessViewLeft, fileAccessJailLeft
	t.Cleanup(func() {
		fileAccessViewPrepare, fileAccessViewRemoveRoot, fileAccessRemoveJailDir = savedPrepare, savedRemoveRoot, savedRemoveJail
		fileAccessMountTable, fileAccessSameDir, fileAccessGroupPrivate, fileAccessViewPrograms = savedTable, savedSame, savedGroup, savedPrograms
		fileAccessRun, fileAccessEnsureJail, fileAccessViewLeft, fileAccessJailLeft = savedRun, savedEnsureJail, savedLeft, savedJailLeft
	})
	fileAccessJailLeft = func(root string) bool {
		host.mu.Lock()
		defer host.mu.Unlock()
		return fake.jailHere[root]
	}
	fileAccessViewLeft = func(account string) bool {
		host.mu.Lock()
		defer host.mu.Unlock()
		_, unit := host.files[fileaccess.ViewUnitPath(account)]
		return fake.roots[fileaccess.ViewRoot(account)] || unit
	}
	fileAccessViewPrepare = func(e fileaccess.Entry, gid int) error {
		host.mu.Lock()
		defer host.mu.Unlock()
		host.commands = append(host.commands, "prepare "+fileaccess.ViewRoot(e.Username))
		fake.prepared = append(fake.prepared, e)
		if fake.prepareErr != nil {
			return fake.prepareErr
		}
		fake.roots[fileaccess.ViewRoot(e.Username)] = true
		return nil
	}
	fileAccessViewRemoveRoot = func(account string) error {
		host.mu.Lock()
		defer host.mu.Unlock()
		root := fileaccess.ViewRoot(account)
		for point := range fake.mounts {
			if strings.HasPrefix(point, root+"/") {
				return errors.New("something is still attached at " + point)
			}
		}
		host.commands = append(host.commands, "remove-root "+root)
		delete(fake.roots, root)
		return nil
	}
	fileAccessRemoveJailDir = func(target string) error {
		host.mu.Lock()
		defer host.mu.Unlock()
		fake.jailDirs = append(fake.jailDirs, target)
		host.commands = append(host.commands, "remove-jail "+target)
		delete(fake.jailHere, filepath.Dir(target))
		return nil
	}
	fileAccessMountTable = func() ([]fileaccess.MountEntry, error) {
		host.mu.Lock()
		defer host.mu.Unlock()
		var table []fileaccess.MountEntry
		for point, options := range fake.mounts {
			table = append(table, fileaccess.MountEntry{MountPoint: point, Options: strings.Split(options, ",")})
		}
		return table, nil
	}
	fileAccessSameDir = func(string, string) (bool, error) { return !fake.otherFolder, nil }
	fileAccessGroupPrivate = func(gid, uid int) error {
		for name, account := range host.accounts {
			if account.UID == uid && fake.shared[name] {
				return errors.New("the group has other members")
			}
		}
		return nil
	}
	fileAccessViewPrograms = func() (string, string, string, error) {
		return "/usr/bin/mount", "/usr/bin/umount", "/usr/bin/flock", nil
	}
	fileAccessEnsureJail = func(chroot string, users []fileaccess.JailUser) ([]string, bool, error) {
		host.mu.Lock()
		defer host.mu.Unlock()
		host.jailCalls++
		host.commands = append(host.commands, "jail "+chroot)
		fake.jails = append(fake.jails, fileAccessJailPlan{chroot: chroot, users: users})
		fake.jailHere[chroot] = true
		return nil, false, nil
	}
	hostRun := fileAccessRun
	fileAccessRun = func(ctx context.Context, stdin []byte, name string, args ...string) ([]byte, error) {
		out, err := hostRun(ctx, stdin, name, args...)
		host.mu.Lock()
		defer host.mu.Unlock()
		switch {
		case name == "systemctl" && len(args) == 2 && (args[0] == "start" || args[0] == "restart") && strings.HasPrefix(args[1], "celikpanel-files-"):
			if point := fakeViewUnitPoint(host.files, args[1]); point != "" && !fake.noMount {
				options := fake.mountOptions
				if options == "" {
					options = "rw,nosuid,nodev,relatime"
				}
				fake.mounts[point] = options
			}
		case name == "systemctl" && len(args) == 3 && args[0] == "disable" && args[1] == "--now":
			if point := fakeViewUnitPoint(host.files, args[2]); point != "" {
				delete(fake.mounts, point)
			}
		case name == "umount":
			delete(fake.mounts, args[len(args)-1])
		}
		return out, err
	}
	return fake
}

// fakeViewUnitPoint reads the mount point out of a unit's ExecStart line.
func fakeViewUnitPoint(files map[string]string, unit string) string {
	_, body := fileaccess.Classify([]byte(files["/etc/systemd/system/"+strings.TrimSuffix(unit, ".service")+".service"]), true)
	for _, line := range strings.Split(body, "\n") {
		if strings.HasPrefix(line, "ExecStart=") && strings.Contains(line, "--bind") {
			fields := strings.Fields(line)
			return fields[len(fields)-1]
		}
	}
	return ""
}

const exampleRoot = "/var/www/celikpanel/access/example_com"
const examplePoint = exampleRoot + "/example.com"
const exampleUnit = "/etc/systemd/system/celikpanel-files-example_com.service"

// leftBehind names what of the account's root is still on the fake host.
func (f *fileAccessViewFake) leftBehind() string {
	var out []string
	if _, ok := f.host.files[exampleUnit]; ok {
		out = append(out, "unit")
	}
	if f.roots[exampleRoot] {
		out = append(out, "root")
	}
	if len(f.mounts) != 0 {
		out = append(out, "mount")
	}
	return strings.Join(out, ",")
}

func TestFileAccessNewAccountGetsItsOwnRootProvedBeforeTheDropInNamesIt(t *testing.T) {
	fake := installFileAccessViewFake(t)
	host := fake.host
	response := fileAccessApply(t, transport.ApplyFileAccessRequest{Site: exampleSite, Enabled: true, Password: "a long secret"})
	if !response.Applied || response.Refusal != "" {
		t.Fatalf("response %+v", response)
	}
	_, body := fileaccess.Classify([]byte(host.files[fileaccess.SSHDropInPath]), true)
	for _, want := range []string{
		"# celikpanel-entry user=example_com subscription=3 domain=5 ssh=0 name=example.com\n",
		"\tChrootDirectory " + exampleRoot + "\n",
		"\tForceCommand internal-sftp -d /example.com -u 0027\n",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("drop-in lacks %q:\n%s", want, body)
		}
	}
	if len(fake.prepared) != 1 || fake.prepared[0].Domain != "example.com" {
		t.Fatalf("prepared %+v", fake.prepared)
	}
	if fake.mounts[examplePoint] == "" {
		t.Fatalf("nothing attached: %v", fake.mounts)
	}
	// Order: root, unit, start, (proof), drop-in, its proof, password, FTP file.
	order := []string{"prepare " + exampleRoot, "write " + exampleUnit, "systemctl daemon-reload", "systemctl enable celikpanel-files-example_com.service",
		"systemctl start celikpanel-files-example_com.service", "write " + fileaccess.SSHDropInPath, "sshd -T", "chpasswd",
		"write " + fileaccess.VsftpdUserConfDir + "/example_com"}
	last := -1
	for _, step := range order {
		at := host.index(step)
		if at < 0 || at < last {
			t.Fatalf("%q at %d after %d: %v", step, at, last, host.commands)
		}
		last = at
	}
	_, ftp := fileaccess.Classify([]byte(host.files[fileaccess.VsftpdUserConfDir+"/example_com"]), true)
	if ftp != "local_root="+exampleRoot+"\n" {
		t.Fatalf("FTP folder file %q", ftp)
	}
	state := response.State.Account
	if state.Layout != transport.FileAccessLayoutView || state.StartDir != "/example.com" || state.ChrootDir != exampleRoot {
		t.Fatalf("state %+v", state)
	}
	// Changes are named for the preview: the account's own folder.
	found := false
	for _, change := range response.Changes {
		found = found || (change.Kind == "view" && change.Action == "create" && change.Target == exampleRoot)
	}
	if !found {
		t.Fatalf("changes %+v", response.Changes)
	}
}

func TestFileAccessViewProofRefusesAWrongAttachment(t *testing.T) {
	for name, spoil := range map[string]func(*fileAccessViewFake){
		"missing":      func(f *fileAccessViewFake) { f.noMount = true },
		"no nosuid":    func(f *fileAccessViewFake) { f.mountOptions = "rw,nodev" },
		"no nodev":     func(f *fileAccessViewFake) { f.mountOptions = "rw,nosuid" },
		"wrong folder": func(f *fileAccessViewFake) { f.otherFolder = true },
	} {
		t.Run(name, func(t *testing.T) {
			fake := installFileAccessViewFake(t)
			host := fake.host
			spoil(fake)
			response := fileAccessApply(t, transport.ApplyFileAccessRequest{Site: exampleSite, Enabled: true, Password: "a long secret"})
			if response.Applied || response.Refusal != transport.FileAccessRefusedView {
				t.Fatalf("response %+v", response)
			}
			// Nothing names the root and nothing was opened.
			if host.index("write "+fileaccess.SSHDropInPath) >= 0 || host.index("chpasswd") >= 0 {
				t.Fatalf("something was opened: %v", host.commands)
			}
			// The new root and its unit were taken away again.
			if left := fake.leftBehind(); left != "" {
				t.Fatalf("left behind: %s", left)
			}
		})
	}
}

func TestFileAccessDropInFailurePutsTheNewRootBack(t *testing.T) {
	fake := installFileAccessViewFake(t)
	host := fake.host
	host.sshdEffective = "port 22\nchrootdirectory none\n"
	response := fileAccessApply(t, transport.ApplyFileAccessRequest{Site: exampleSite, Enabled: true, Password: "a long secret"})
	if response.Applied || response.Refusal != transport.FileAccessRefusedSSHDInclude {
		t.Fatalf("response %+v", response)
	}
	if _, ok := host.files[fileaccess.SSHDropInPath]; ok {
		t.Fatal("the drop-in was not put back")
	}
	if left := fake.leftBehind(); left != "" {
		t.Fatalf("the new root stayed: %s", left)
	}
	if host.index("chpasswd") >= 0 {
		t.Fatal("the password was set")
	}
}

func TestFileAccessPrepareFailureOpensNothing(t *testing.T) {
	fake := installFileAccessViewFake(t)
	fake.prepareErr = errors.New("the hosting base is a link")
	response := fileAccessApply(t, transport.ApplyFileAccessRequest{Site: exampleSite, Enabled: true})
	if response.Refusal != transport.FileAccessRefusedView || fake.host.index("write "+fileaccess.SSHDropInPath) >= 0 {
		t.Fatalf("response %+v commands %v", response, fake.host.commands)
	}
	// What was made of the root is taken away again.
	if fake.host.index("remove-root "+exampleRoot) < 0 || fake.leftBehind() != "" {
		t.Fatalf("left behind: %s %v", fake.leftBehind(), fake.host.commands)
	}
}

// What would stop the account's own root is refused before anything
// changes: no folder, no unit, no drop-in, no password; there is no other
// layout to fall back to.
func TestFileAccessRefusesWhatWouldStopTheOwnRoot(t *testing.T) {
	for name, c := range map[string]struct {
		setup func(*fileAccessViewFake) transport.FileAccessSite
		code  string
	}{
		"no domain name": {func(*fileAccessViewFake) transport.FileAccessSite {
			site := exampleSite
			site.Domain = ""
			return site
		}, transport.FileAccessRefusedViewName},
		"a name that cannot name a folder": {func(*fileAccessViewFake) transport.FileAccessSite {
			site := exampleSite
			site.Domain = "Example.com/.."
			return site
		}, transport.FileAccessRefusedViewName},
		"shared group": {func(f *fileAccessViewFake) transport.FileAccessSite {
			f.shared["example_com"] = true
			return exampleSite
		}, transport.FileAccessRefusedViewGroupShared},
		"owner's unit": {func(f *fileAccessViewFake) transport.FileAccessSite {
			f.host.files[exampleUnit] = "[Service]\nExecStart=/bin/true\n"
			return exampleSite
		}, transport.FileAccessRefusedViewUnitOwner},
		"a record of another site": {func(f *fileAccessViewFake) transport.FileAccessSite {
			text, err := fileaccess.RenderSSHDropIn([]fileaccess.Entry{{Username: "example_com", SubscriptionID: 3, DomainID: 5, Domain: "other.test"}}, nil)
			if err != nil {
				t.Fatal(err)
			}
			f.host.files[fileaccess.SSHDropInPath] = text
			return exampleSite
		}, transport.FileAccessRefusedAccountMismatch},
	} {
		t.Run(name, func(t *testing.T) {
			fake := installFileAccessViewFake(t)
			host := fake.host
			site := c.setup(fake)
			// What the host has before the request, after the case set it up.
			dropIn := host.files[fileaccess.SSHDropInPath]
			unit, hadUnit := host.files[exampleUnit]
			response := fileAccessApply(t, transport.ApplyFileAccessRequest{Site: site, Enabled: true, Password: "a long secret"})
			if response.Applied || response.Refusal != c.code {
				t.Fatalf("response %+v", response)
			}
			if len(fake.prepared) != 0 || len(fake.mounts) != 0 || len(fake.roots) != 0 {
				t.Fatalf("a root was made: %+v %v %v", fake.prepared, fake.mounts, fake.roots)
			}
			if host.files[fileaccess.SSHDropInPath] != dropIn || host.index("chpasswd") >= 0 || host.index("usermod") >= 0 || host.index("write") >= 0 {
				t.Fatalf("something changed: %v", host.commands)
			}
			if got, ok := host.files[exampleUnit]; ok != hadUnit || got != unit {
				t.Fatal("the unit was changed")
			}
		})
	}
}

// A record line without a valid name= is not a line of this version: the
// record is unreadable, nothing is rewritten and the state says so.
func TestFileAccessRecordWithoutANameIsNotRead(t *testing.T) {
	fake := installFileAccessViewFake(t)
	host := fake.host
	old := fileaccess.Seal("file access for hosting accounts", "# celikpanel-entry user=example_com subscription=3 domain=5 ssh=0\n"+
		"Match User example_com\n\tChrootDirectory /var/www/celikpanel/subscriptions/3/sites\n")
	host.files[fileaccess.SSHDropInPath] = old
	response := fileAccessApply(t, transport.ApplyFileAccessRequest{Site: exampleSite, Enabled: true})
	if response.Applied || response.Refusal != transport.FileAccessRefusedSSHDOwner {
		t.Fatalf("response %+v", response)
	}
	if host.files[fileaccess.SSHDropInPath] != old || host.index("write") >= 0 || len(fake.prepared) != 0 {
		t.Fatalf("something changed: %v", host.commands)
	}
	if state := readFileAccessState(context.Background(), exampleSite); state.Server.SSHDropIn != transport.FileAccessFileUnreadable || state.Account.Enabled {
		t.Fatalf("state %+v %+v", state.Server, state.Account)
	}
}

func TestFileAccessOffTakesTheRootAwayAfterTheDropIn(t *testing.T) {
	fake := installFileAccessViewFake(t)
	host := fake.host
	if response := fileAccessApply(t, transport.ApplyFileAccessRequest{Site: exampleSite, Enabled: true}); !response.Applied {
		t.Fatalf("enable %+v", response)
	}
	host.commands = nil
	response := fileAccessApply(t, transport.ApplyFileAccessRequest{Site: exampleSite, Enabled: false})
	if !response.Applied {
		t.Fatalf("disable %+v", response)
	}
	dropIn, disable, root := host.index("write "+fileaccess.SSHDropInPath), host.index("systemctl disable --now celikpanel-files-example_com.service"), host.index("remove-root "+exampleRoot)
	if dropIn < 0 || disable < dropIn || root < disable {
		t.Fatalf("order drop-in=%d disable=%d root=%d: %v", dropIn, disable, root, host.commands)
	}
	if left := fake.leftBehind(); left != "" {
		t.Fatalf("left behind: %s", left)
	}
	// Opening it again makes a new root.
	fake.prepared = nil
	if response := fileAccessApply(t, transport.ApplyFileAccessRequest{Site: exampleSite, Enabled: true}); !response.Applied || len(fake.prepared) != 1 {
		t.Fatalf("again %+v %+v", response, fake.prepared)
	}
}

// Review A-M2 (a): an account that is gone (its site was deleted) leaves the
// record at the next save of another site, and its unit and root go with it,
// after the drop-in no longer names it.
func TestFileAccessRecordOfAGoneAccountTakesItsRootAndUnitAway(t *testing.T) {
	fake := installFileAccessViewFake(t)
	host := fake.host
	shop := transport.FileAccessSite{SubscriptionID: 3, DomainID: 6, Username: "shop_test", Domain: "shop.test"}
	if response := fileAccessApply(t, transport.ApplyFileAccessRequest{Site: shop, Enabled: true}); !response.Applied {
		t.Fatalf("enable shop %+v", response)
	}
	shopRoot := fileaccess.ViewRoot("shop_test")
	shopUnit := fileaccess.ViewUnitPath("shop_test")
	if _, unit := host.files[shopUnit]; !unit || !fake.roots[shopRoot] || fake.mounts[shopRoot+"/shop.test"] == "" {
		t.Fatalf("shop's root was not made: %v %v", fake.roots, fake.mounts)
	}
	host.mu.Lock()
	delete(host.accounts, "shop_test")
	host.mu.Unlock()
	host.commands = nil
	response := fileAccessApply(t, transport.ApplyFileAccessRequest{Site: exampleSite, Enabled: true})
	if !response.Applied {
		t.Fatalf("enable example %+v", response)
	}
	if _, unit := host.files[shopUnit]; unit || fake.roots[shopRoot] || fake.mounts[shopRoot+"/shop.test"] != "" {
		t.Fatalf("the gone account's unit, root or mount stayed: %v %v %v", host.commands, fake.roots, fake.mounts)
	}
	dropIn, root := host.index("write "+fileaccess.SSHDropInPath), host.index("remove-root "+shopRoot)
	if dropIn < 0 || root < dropIn {
		t.Fatalf("the root went before the drop-in stopped naming it: %v", host.commands)
	}
	_, body := fileaccess.Classify([]byte(host.files[fileaccess.SSHDropInPath]), true)
	if strings.Contains(body, "user=shop_test") {
		t.Fatalf("the gone account is still in the record:\n%s", body)
	}
	named := false
	for _, change := range response.Changes {
		named = named || (change.Kind == "view" && change.Action == "remove" && change.Target == shopRoot)
	}
	if !named {
		t.Fatalf("the review does not name the root that goes: %+v", response.Changes)
	}
}

// Review MINOR 2: only an account the system's list does not have is gone.
// When the list cannot be read, the account's line, unit and root stay as
// they are, and the change list says that it is not known.
func TestFileAccessRecordOfAnAccountThatCannotBeReadIsKept(t *testing.T) {
	fake := installFileAccessViewFake(t)
	host := fake.host
	shop := transport.FileAccessSite{SubscriptionID: 3, DomainID: 6, Username: "shop_test", Domain: "shop.test"}
	if response := fileAccessApply(t, transport.ApplyFileAccessRequest{Site: shop, Enabled: true}); !response.Applied {
		t.Fatalf("enable shop %+v", response)
	}
	previous := fileAccessLookupAccount
	fileAccessLookupAccount = func(name string) (fileAccessAccount, error) {
		if name == "shop_test" {
			return fileAccessAccount{}, errors.New("read the account list: input/output error")
		}
		return previous(name)
	}
	t.Cleanup(func() { fileAccessLookupAccount = previous })
	shopRoot, shopUnit := fileaccess.ViewRoot("shop_test"), fileaccess.ViewUnitPath("shop_test")
	response := fileAccessApply(t, transport.ApplyFileAccessRequest{Site: exampleSite, Enabled: true})
	if !response.Applied {
		t.Fatalf("enable example %+v", response)
	}
	if _, unit := host.files[shopUnit]; !unit || !fake.roots[shopRoot] || fake.mounts[shopRoot+"/shop.test"] == "" {
		t.Fatalf("the unread account's unit, root or mount went: %v %v", fake.roots, fake.mounts)
	}
	if _, body := fileaccess.Classify([]byte(host.files[fileaccess.SSHDropInPath]), true); !strings.Contains(body, "user=shop_test") {
		t.Fatalf("the unread account left the record:\n%s", body)
	}
	unknown := false
	for _, change := range response.Changes {
		unknown = unknown || (change.Kind == "account" && change.Action == "unknown" && change.Target == "shop_test")
		if change.Target == "shop_test" && change.Action == "remove" {
			t.Fatalf("the unread account is said to go: %+v", response.Changes)
		}
	}
	if !unknown {
		t.Fatalf("the change list does not say that it is not known: %+v", response.Changes)
	}
}

// Review MINOR 10: a new site's account never inherits a record line, keys
// file or FTP file an earlier site of the same name left.
func TestClearingAccessLeftoversTakesAStaleRecordLineOfTheName(t *testing.T) {
	fake := installFileAccessViewFake(t)
	host := fake.host
	text, err := fileaccess.RenderSSHDropIn([]fileaccess.Entry{
		{Username: "shop_test", SubscriptionID: 3, DomainID: 6, Domain: "shop.test"},
		{Username: "example_com", SubscriptionID: 3, DomainID: 5, Domain: "example.com"},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	keys := fileaccess.KeysDir + "/shop_test"
	host.mu.Lock()
	host.files[fileaccess.SSHDropInPath] = text
	host.files[keys] = fileaccess.RenderKeysFile(nil, false)
	host.mu.Unlock()
	if inTheWay, err := clearFileAccessLeftOf("shop_test"); err != nil {
		t.Fatalf("%s: %v", inTheWay, err)
	}
	host.mu.Lock()
	_, body := fileaccess.Classify([]byte(host.files[fileaccess.SSHDropInPath]), true)
	_, keysLeft := host.files[keys]
	host.mu.Unlock()
	if strings.Contains(body, "user=shop_test") || !strings.Contains(body, "user=example_com") || keysLeft {
		t.Fatalf("keys left %v, record:\n%s", keysLeft, body)
	}
}

// A subscription transfer closes access with RevokeCredentials and, since
// D-053, the domain name (the home is named after it): the same end, the root
// goes. Without the name nothing is closed half-way: the request is refused.
func TestFileAccessTransferTakesTheRootAway(t *testing.T) {
	fake := installFileAccessViewFake(t)
	if response := fileAccessApply(t, transport.ApplyFileAccessRequest{Site: exampleSite, Enabled: true}); !response.Applied {
		t.Fatalf("enable %+v", response)
	}
	nameless := exampleSite
	nameless.Domain = ""
	if refused := fileAccessApply(t, transport.ApplyFileAccessRequest{Site: nameless, Enabled: false, RevokeCredentials: true}); refused.Applied || refused.Refusal == "" {
		t.Fatalf("a close without the name %+v", refused)
	}
	response := fileAccessApply(t, transport.ApplyFileAccessRequest{Site: exampleSite, Enabled: false, RevokeCredentials: true})
	if !response.Applied || fake.leftBehind() != "" {
		t.Fatalf("response %+v left %s", response, fake.leftBehind())
	}
}

func TestFileAccessCommandLineJailIsInTheOwnRoot(t *testing.T) {
	fake := installFileAccessViewFake(t)
	host := fake.host
	response := fileAccessApply(t, transport.ApplyFileAccessRequest{Site: exampleSite, Enabled: true, SSH: true})
	if !response.Applied {
		t.Fatalf("response %+v", response)
	}
	if len(fake.jails) != 1 || fake.jails[0].chroot != exampleRoot || len(fake.jails[0].users) != 1 || fake.jails[0].users[0].Home != "/example.com" {
		t.Fatalf("jails %+v", fake.jails)
	}
	// The jail is ready before the drop-in names the root, the shell after.
	if attach, jail, dropIn := host.index("systemctl start celikpanel-files"), host.index("jail "+exampleRoot), host.index("write "+fileaccess.SSHDropInPath); attach < 0 || jail < attach || dropIn < jail {
		t.Fatalf("order attach=%d jail=%d drop-in=%d: %v", attach, jail, dropIn, host.commands)
	}
	// The command line off: the tools leave the root after the drop-in.
	fake.jailDirs = nil
	if response := fileAccessApply(t, transport.ApplyFileAccessRequest{Site: exampleSite, Enabled: true, SSH: false}); !response.Applied {
		t.Fatalf("ssh off %+v", response)
	}
	if len(fake.jailDirs) == 0 {
		t.Fatal("the jail stayed in the root")
	}
	for _, dir := range fake.jailDirs {
		if !strings.HasPrefix(dir, exampleRoot+"/") || strings.Contains(dir[len(exampleRoot)+1:], ".") || dir == examplePoint {
			t.Fatalf("removed %s", dir)
		}
	}
}

func TestFileAccessStateReportsADetachedView(t *testing.T) {
	fake := installFileAccessViewFake(t)
	if response := fileAccessApply(t, transport.ApplyFileAccessRequest{Site: exampleSite, Enabled: true}); !response.Applied {
		t.Fatalf("enable %+v", response)
	}
	delete(fake.mounts, examplePoint)
	state := readFileAccessState(context.Background(), exampleSite)
	if state.Account.Layout != transport.FileAccessLayoutViewDetached || state.Account.StartDir != "/example.com" {
		t.Fatalf("state %+v", state.Account)
	}
	// Reading the state changes nothing.
	if len(fake.mounts) != 0 {
		t.Fatal("a read attached the folder")
	}
	// The next save attaches it again.
	if response := fileAccessApply(t, transport.ApplyFileAccessRequest{Site: exampleSite, Enabled: true}); !response.Applied || response.State.Account.Layout != transport.FileAccessLayoutView {
		t.Fatalf("save %+v", response)
	}
}

func TestFileAccessStateOfAnAccountWithoutAccessSaysWhereItWouldStart(t *testing.T) {
	installFileAccessViewFake(t)
	state := readFileAccessState(context.Background(), exampleSite)
	if state.Account.StartDir != "/example.com" || state.Account.ChrootDir != exampleRoot || state.Account.Enabled {
		t.Fatalf("state %+v", state.Account)
	}
	// Without the domain's name nothing is guessed, least of all a number.
	site := exampleSite
	site.Domain = ""
	if unnamed := readFileAccessState(context.Background(), site); unnamed.Account.StartDir != "" || unnamed.Account.ChrootDir != "" {
		t.Fatalf("without a name %+v", unnamed.Account)
	}
}

// Deleting a site takes its root away; an owner's unit is kept and logged,
// and the deletion goes on.
func TestForgetFileAccessViewTakesTheRootAway(t *testing.T) {
	fake := installFileAccessViewFake(t)
	if response := fileAccessApply(t, transport.ApplyFileAccessRequest{Site: exampleSite, Enabled: true}); !response.Applied {
		t.Fatalf("enable %+v", response)
	}
	if err := forgetFileAccessView("example_com"); err != nil {
		t.Fatal(err)
	}
	if left := fake.leftBehind(); left != "" {
		t.Fatalf("left behind: %s", left)
	}
	// Again: nothing is left, nothing fails.
	if err := forgetFileAccessView("example_com"); err != nil {
		t.Fatal(err)
	}
	// An owner's unit file is kept and named in the answer (review B-M1);
	// the site's folder is detached and the root removed all the same.
	fake.host.files[exampleUnit] = "[Service]\n"
	fake.roots[exampleRoot] = true
	fake.mounts[examplePoint] = "rw,nosuid,nodev"
	var kept *fileAccessUnitKeptError
	if err := forgetFileAccessView("example_com"); !errors.As(err, &kept) || kept.Path != exampleUnit || fake.host.files[exampleUnit] != "[Service]\n" {
		t.Fatalf("owner unit: %v", err)
	}
	if left := fake.leftBehind(); left != "unit" {
		t.Fatalf("left behind with the owner's unit: %s", left)
	}
}

// A mount an open session holds is detached lazily; one that cannot be
// taken off at all stops the removal before anything is deleted.
func TestDetachFileAccessViewNeverRemovesAnAttachedFolder(t *testing.T) {
	fake := installFileAccessViewFake(t)
	host := fake.host
	fake.mounts[examplePoint] = "rw,nosuid,nodev"
	hostRun := fileAccessRun
	fileAccessRun = func(ctx context.Context, stdin []byte, name string, args ...string) ([]byte, error) {
		if name == "umount" {
			host.mu.Lock()
			host.commands = append(host.commands, "umount "+strings.Join(args, " "))
			host.mu.Unlock()
			return []byte("target is busy"), errors.New("exit 32")
		}
		return hostRun(ctx, stdin, name, args...)
	}
	if err := detachFileAccessView(context.Background(), "example_com"); err == nil {
		t.Fatal("removal went on with the folder attached")
	}
	if host.index("remove-root") >= 0 || fake.mounts[examplePoint] == "" {
		t.Fatalf("something was removed: %v", host.commands)
	}
	if host.index("umount -l "+examplePoint) < 0 {
		t.Fatalf("no lazy detach was tried: %v", host.commands)
	}
}
