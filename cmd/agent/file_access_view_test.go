package main

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/fileaccess"
	"github.com/alicelik/celikpanel/internal/transport"
)

// The file access view (13 December 2026, docs/FILE-ACCESS-VIEW.md): order,
// proof, put-backs, ends and the move after an update, on the fake host of
// file_access_test.go.

// fileAccessViewFake adds the view's seams to the fake host: a mount table
// the fake systemd fills when it starts a view unit, roots that exist, and
// what a test makes fail.
type fileAccessViewFake struct {
	host *fileAccessFakeHost
	// mounts is the mount table: point -> options.
	mounts map[string]string
	roots  map[string]bool
	// mountOptions are the options a started unit gets; empty: nosuid,nodev.
	mountOptions string
	// noMount: the unit starts but attaches nothing.
	noMount bool
	// otherFolder: what is attached is not the site's home.
	otherFolder bool
	// prepareErr fails making the root.
	prepareErr error
	// shared are the accounts whose group is not their own.
	shared map[string]bool
	// busy are the folders a running process has its root in.
	busy map[string]bool
	// oldJails are the sites folders that still hold a jail.
	oldJails map[string]bool
	prepared []fileaccess.Entry
	jailDirs []string
	jails    []fileAccessJailPlan
}

func installFileAccessViewFake(t *testing.T) *fileAccessViewFake {
	t.Helper()
	host := installFileAccessFakeHost(t)
	fake := &fileAccessViewFake{host: host, mounts: map[string]string{}, roots: map[string]bool{}, shared: map[string]bool{},
		busy: map[string]bool{}, oldJails: map[string]bool{}}
	savedPrepare, savedRemoveRoot, savedRemoveJail := fileAccessViewPrepare, fileAccessViewRemoveRoot, fileAccessRemoveJailDir
	savedTable, savedSame, savedGroup, savedPrograms := fileAccessMountTable, fileAccessSameDir, fileAccessGroupPrivate, fileAccessViewPrograms
	savedBusy, savedOldJail, savedRun, savedEnsureJail := fileAccessRootInUse, fileAccessOldJailPresent, fileAccessRun, fileAccessEnsureJail
	savedUpdate := siteMoveUpdateState
	t.Cleanup(func() {
		fileAccessViewPrepare, fileAccessViewRemoveRoot, fileAccessRemoveJailDir = savedPrepare, savedRemoveRoot, savedRemoveJail
		fileAccessMountTable, fileAccessSameDir, fileAccessGroupPrivate, fileAccessViewPrograms = savedTable, savedSame, savedGroup, savedPrograms
		fileAccessRootInUse, fileAccessOldJailPresent, fileAccessRun, fileAccessEnsureJail = savedBusy, savedOldJail, savedRun, savedEnsureJail
		siteMoveUpdateState = savedUpdate
	})
	siteMoveUpdateState = func() string { return "" }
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
	fileAccessViewPrograms = func() (string, string, error) { return "/usr/bin/mount", "/usr/bin/umount", nil }
	fileAccessRootInUse = func(dir string) bool { return fake.busy[dir] }
	fileAccessOldJailPresent = func(chroot string) bool { return fake.oldJails[chroot] }
	fileAccessEnsureJail = func(chroot string, users []fileaccess.JailUser) ([]string, bool, error) {
		host.mu.Lock()
		defer host.mu.Unlock()
		host.jailCalls++
		host.commands = append(host.commands, "jail "+chroot)
		fake.jails = append(fake.jails, fileAccessJailPlan{chroot: chroot, users: users})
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

var viewSite = transport.FileAccessSite{SubscriptionID: 3, DomainID: 5, Username: "example_com", Domain: "example.com"}

const exampleRoot = "/var/www/celikpanel/access/example_com"
const examplePoint = exampleRoot + "/example.com"
const exampleUnit = "/etc/systemd/system/celikpanel-files-example_com.service"

func TestFileAccessNewAccountGetsItsOwnRootProvedBeforeTheDropInNamesIt(t *testing.T) {
	fake := installFileAccessViewFake(t)
	host := fake.host
	response := fileAccessApply(t, transport.ApplyFileAccessRequest{Site: viewSite, Enabled: true, Password: "a long secret"})
	if !response.Applied || response.Refusal != "" {
		t.Fatalf("response %+v", response)
	}
	_, body := fileaccess.Classify([]byte(host.files[fileaccess.SSHDropInPath]), true)
	for _, want := range []string{
		"# celikpanel-entry user=example_com subscription=3 domain=5 ssh=0 name=example.com view=1\n",
		"\tChrootDirectory " + exampleRoot + "\n",
		"\tForceCommand internal-sftp -d /example.com -u 0027\n",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("drop-in lacks %q:\n%s", want, body)
		}
	}
	// A new account's root has no link from the site's number.
	if len(fake.prepared) != 1 || fake.prepared[0].Old || fake.prepared[0].Domain != "example.com" {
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
			response := fileAccessApply(t, transport.ApplyFileAccessRequest{Site: viewSite, Enabled: true, Password: "a long secret"})
			if response.Applied || response.Refusal != transport.FileAccessRefusedView {
				t.Fatalf("response %+v", response)
			}
			// Nothing names the root and nothing was opened.
			if host.index("write "+fileaccess.SSHDropInPath) >= 0 || host.index("chpasswd") >= 0 {
				t.Fatalf("something was opened: %v", host.commands)
			}
			// The new root and its unit were taken away again.
			if _, ok := host.files[exampleUnit]; ok || fake.roots[exampleRoot] || len(fake.mounts) != 0 {
				t.Fatalf("left behind: unit=%v roots=%v mounts=%v", ok, fake.roots, fake.mounts)
			}
		})
	}
}

func TestFileAccessDropInFailurePutsTheNewRootBack(t *testing.T) {
	fake := installFileAccessViewFake(t)
	host := fake.host
	host.sshdEffective = "port 22\nchrootdirectory none\n"
	response := fileAccessApply(t, transport.ApplyFileAccessRequest{Site: viewSite, Enabled: true, Password: "a long secret"})
	if response.Applied || response.Refusal != transport.FileAccessRefusedSSHDInclude {
		t.Fatalf("response %+v", response)
	}
	if _, ok := host.files[fileaccess.SSHDropInPath]; ok {
		t.Fatal("the drop-in was not put back")
	}
	if _, ok := host.files[exampleUnit]; ok || fake.roots[exampleRoot] || len(fake.mounts) != 0 {
		t.Fatalf("the new root stayed: unit=%v roots=%v mounts=%v", ok, fake.roots, fake.mounts)
	}
	if host.index("chpasswd") >= 0 {
		t.Fatal("the password was set")
	}
}

func TestFileAccessPrepareFailureOpensNothing(t *testing.T) {
	fake := installFileAccessViewFake(t)
	fake.prepareErr = errors.New("the hosting base is a link")
	response := fileAccessApply(t, transport.ApplyFileAccessRequest{Site: viewSite, Enabled: true})
	if response.Refusal != transport.FileAccessRefusedView || fake.host.index("write "+fileaccess.SSHDropInPath) >= 0 {
		t.Fatalf("response %+v commands %v", response, fake.host.commands)
	}
}

func TestFileAccessOwnerUnitIsKeptAndRefused(t *testing.T) {
	fake := installFileAccessViewFake(t)
	host := fake.host
	host.files[exampleUnit] = "[Service]\nExecStart=/bin/true\n"
	response := fileAccessApply(t, transport.ApplyFileAccessRequest{Site: viewSite, Enabled: true})
	if response.Refusal != transport.FileAccessRefusedView {
		t.Fatalf("response %+v", response)
	}
	if host.files[exampleUnit] != "[Service]\nExecStart=/bin/true\n" {
		t.Fatal("the owner's unit was changed")
	}
	if host.index("write "+fileaccess.SSHDropInPath) >= 0 {
		t.Fatal("the drop-in was written")
	}
}

func TestFileAccessKeepsTheNumberedLayoutWhereItMust(t *testing.T) {
	// An earlier Panel names no domain; an account whose group is shared;
	// an account that already has access in the numbered layout.
	for name, setup := range map[string]func(*fileAccessViewFake) transport.FileAccessSite{
		"earlier panel": func(*fileAccessViewFake) transport.FileAccessSite { return exampleSite },
		"shared group": func(f *fileAccessViewFake) transport.FileAccessSite {
			f.shared["example_com"] = true
			return viewSite
		},
		"numbered access": func(f *fileAccessViewFake) transport.FileAccessSite {
			text, _ := fileaccess.RenderSSHDropIn([]fileaccess.Entry{{Username: "example_com", SubscriptionID: 3, DomainID: 5}}, nil)
			f.host.files[fileaccess.SSHDropInPath] = text
			return viewSite
		},
	} {
		t.Run(name, func(t *testing.T) {
			fake := installFileAccessViewFake(t)
			site := setup(fake)
			response := fileAccessApply(t, transport.ApplyFileAccessRequest{Site: site, Enabled: true})
			if !response.Applied {
				t.Fatalf("response %+v", response)
			}
			if len(fake.prepared) != 0 || len(fake.mounts) != 0 {
				t.Fatalf("a root was made: %+v", fake.prepared)
			}
			_, body := fileaccess.Classify([]byte(fake.host.files[fileaccess.SSHDropInPath]), true)
			if !strings.Contains(body, "\tChrootDirectory "+fileaccess.ChrootDir(3)+"\n") || strings.Contains(body, "view=1") {
				t.Fatalf("drop-in:\n%s", body)
			}
			if response.State.Account.StartDir != "/5" || response.State.Account.Layout != transport.FileAccessLayoutNumbered {
				t.Fatalf("state %+v", response.State.Account)
			}
		})
	}
}

func TestFileAccessOffTakesTheRootAwayAfterTheDropIn(t *testing.T) {
	fake := installFileAccessViewFake(t)
	host := fake.host
	if response := fileAccessApply(t, transport.ApplyFileAccessRequest{Site: viewSite, Enabled: true}); !response.Applied {
		t.Fatalf("enable %+v", response)
	}
	host.commands = nil
	response := fileAccessApply(t, transport.ApplyFileAccessRequest{Site: viewSite, Enabled: false})
	if !response.Applied {
		t.Fatalf("disable %+v", response)
	}
	dropIn, disable, root := host.index("write "+fileaccess.SSHDropInPath), host.index("systemctl disable --now celikpanel-files-example_com.service"), host.index("remove-root "+exampleRoot)
	if dropIn < 0 || disable < dropIn || root < disable {
		t.Fatalf("order drop-in=%d disable=%d root=%d: %v", dropIn, disable, root, host.commands)
	}
	if _, ok := host.files[exampleUnit]; ok || len(fake.mounts) != 0 || fake.roots[exampleRoot] {
		t.Fatalf("left behind: unit=%v mounts=%v roots=%v", ok, fake.mounts, fake.roots)
	}
	// Opening it again makes a new root without the old link.
	fake.prepared = nil
	if response := fileAccessApply(t, transport.ApplyFileAccessRequest{Site: viewSite, Enabled: true}); !response.Applied || len(fake.prepared) != 1 || fake.prepared[0].Old {
		t.Fatalf("again %+v %+v", response, fake.prepared)
	}
}

// A subscription transfer closes access with RevokeCredentials: the same
// end, the root goes.
func TestFileAccessTransferTakesTheRootAway(t *testing.T) {
	fake := installFileAccessViewFake(t)
	if response := fileAccessApply(t, transport.ApplyFileAccessRequest{Site: viewSite, Enabled: true}); !response.Applied {
		t.Fatalf("enable %+v", response)
	}
	response := fileAccessApply(t, transport.ApplyFileAccessRequest{Site: viewSite, Enabled: false, RevokeCredentials: true})
	if !response.Applied || fake.roots[exampleRoot] || len(fake.mounts) != 0 {
		t.Fatalf("response %+v roots %v mounts %v", response, fake.roots, fake.mounts)
	}
}

func TestFileAccessCommandLineJailIsInTheOwnRoot(t *testing.T) {
	fake := installFileAccessViewFake(t)
	host := fake.host
	response := fileAccessApply(t, transport.ApplyFileAccessRequest{Site: viewSite, Enabled: true, SSH: true})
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
	if response := fileAccessApply(t, transport.ApplyFileAccessRequest{Site: viewSite, Enabled: true, SSH: false}); !response.Applied {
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
	if response := fileAccessApply(t, transport.ApplyFileAccessRequest{Site: viewSite, Enabled: true}); !response.Applied {
		t.Fatalf("enable %+v", response)
	}
	delete(fake.mounts, examplePoint)
	state := readFileAccessState(context.Background(), viewSite)
	if state.Account.Layout != transport.FileAccessLayoutViewDetached || state.Account.StartDir != "/example.com" {
		t.Fatalf("state %+v", state.Account)
	}
	// Reading the state changes nothing.
	if len(fake.mounts) != 0 {
		t.Fatal("a read attached the folder")
	}
	// The next save attaches it again.
	if response := fileAccessApply(t, transport.ApplyFileAccessRequest{Site: viewSite, Enabled: true}); !response.Applied || response.State.Account.Layout != transport.FileAccessLayoutView {
		t.Fatalf("save %+v", response)
	}
}

func TestFileAccessStateOfAnAccountWithoutAccessSaysWhereItWouldStart(t *testing.T) {
	installFileAccessViewFake(t)
	state := readFileAccessState(context.Background(), viewSite)
	if state.Account.StartDir != "/example.com" || state.Account.Enabled {
		t.Fatalf("state %+v", state.Account)
	}
	if old := readFileAccessState(context.Background(), exampleSite); old.Account.StartDir != "/5" {
		t.Fatalf("earlier panel %+v", old.Account)
	}
}

// ---------------------------------------------------------------------------
// The move after an update

func numberedDropIn(t *testing.T, entries ...fileaccess.Entry) string {
	t.Helper()
	text, err := fileaccess.RenderSSHDropIn(entries, nil)
	if err != nil {
		t.Fatal(err)
	}
	return text
}

func moveViews(t *testing.T, sites ...transport.FileAccessSite) transport.MoveFileAccessViewsResponse {
	t.Helper()
	return moveFileAccessViews(context.Background(), sites)
}

var shopSite = transport.FileAccessSite{SubscriptionID: 3, DomainID: 6, Username: "shop_test", Domain: "shop.test"}

func TestMoveFileAccessViewsMovesEveryNumberedAccountOnce(t *testing.T) {
	fake := installFileAccessViewFake(t)
	host := fake.host
	host.files[fileaccess.SSHDropInPath] = numberedDropIn(t,
		fileaccess.Entry{Username: "example_com", SubscriptionID: 3, DomainID: 5, ReadOnly: true},
		fileaccess.Entry{Username: "shop_test", SubscriptionID: 3, DomainID: 6, SSH: true})
	host.files[fileaccess.VsftpdConfPath] = fileaccess.Seal("vsftpd", "listen=YES\n")
	fake.oldJails[fileaccess.ChrootDir(3)] = true
	answer := moveViews(t, viewSite, shopSite)
	if answer.Error != "" || answer.Pending || len(answer.Moves) != 2 {
		t.Fatalf("answer %+v", answer)
	}
	for _, move := range answer.Moves {
		if move.Outcome != transport.FileAccessViewMoved {
			t.Fatalf("move %+v", move)
		}
	}
	_, body := fileaccess.Classify([]byte(host.files[fileaccess.SSHDropInPath]), true)
	for _, want := range []string{
		"user=example_com subscription=3 domain=5 ssh=0 readonly=1 name=example.com view=1 old=1\n",
		"user=shop_test subscription=3 domain=6 ssh=1 name=shop.test view=1 old=1\n",
		"\tForceCommand internal-sftp -R -d /example.com -u 0027\n",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("drop-in lacks %q:\n%s", want, body)
		}
	}
	// Each moved account keeps a link from the site's number.
	for _, e := range fake.prepared {
		if !e.Old {
			t.Fatalf("prepared without the old link: %+v", e)
		}
	}
	_, ftp := fileaccess.Classify([]byte(host.files[fileaccess.VsftpdUserConfDir+"/example_com"]), true)
	if ftp != "local_root="+exampleRoot+"\nwrite_enable=NO\n" {
		t.Fatalf("FTP folder file %q", ftp)
	}
	// The command-line account's jail is in its own root, and the old jail
	// of the subscription goes: nobody of it is in the numbered layout now.
	if len(fake.jails) != 1 || fake.jails[0].chroot != "/var/www/celikpanel/access/shop_test" {
		t.Fatalf("jails %+v", fake.jails)
	}
	if len(answer.JailsGone) != 1 || answer.JailsGone[0] != 3 {
		t.Fatalf("old jails %+v", answer)
	}
	for _, dir := range fake.jailDirs {
		if !strings.HasPrefix(dir, fileaccess.ChrootDir(3)+"/") || strings.Trim(dir[len(fileaccess.ChrootDir(3))+1:], "0123456789") == "" {
			t.Fatalf("removed %s", dir)
		}
	}
	// Again: nothing is moved twice and nothing is written.
	host.commands, fake.prepared, fake.oldJails = nil, nil, map[string]bool{}
	again := moveViews(t, viewSite, shopSite)
	if again.Pending || len(again.Moves) != 2 || again.Moves[0].Outcome != transport.FileAccessViewAlready || again.Moves[1].Outcome != transport.FileAccessViewAlready {
		t.Fatalf("again %+v", again)
	}
	if host.index("write") >= 0 || len(fake.prepared) != 0 {
		t.Fatalf("the second pass changed something: %v", host.commands)
	}
}

func TestMoveFileAccessViewsLeavesOwnerFilesAlone(t *testing.T) {
	for name, setup := range map[string]func(*fileAccessViewFake){
		"vsftpd.conf": func(f *fileAccessViewFake) { f.host.files[fileaccess.VsftpdConfPath] = "listen=YES\n" },
		"FTP folder file": func(f *fileAccessViewFake) {
			f.host.files[fileaccess.VsftpdConfPath] = fileaccess.Seal("vsftpd", "listen=YES\n")
			f.host.files[fileaccess.VsftpdUserConfDir+"/example_com"] = "local_root=/srv\n"
		},
		"unit": func(f *fileAccessViewFake) { f.host.files[exampleUnit] = "[Service]\n" },
		"shared group": func(f *fileAccessViewFake) {
			f.shared["example_com"] = true
		},
	} {
		t.Run(name, func(t *testing.T) {
			fake := installFileAccessViewFake(t)
			host := fake.host
			before := numberedDropIn(t, fileaccess.Entry{Username: "example_com", SubscriptionID: 3, DomainID: 5})
			host.files[fileaccess.SSHDropInPath] = before
			setup(fake)
			files := map[string]string{}
			for path, content := range host.files {
				files[path] = content
			}
			answer := moveViews(t, viewSite)
			if len(answer.Moves) != 1 || answer.Moves[0].Outcome != transport.FileAccessViewKept || answer.Moves[0].Kept == "" {
				t.Fatalf("answer %+v", answer)
			}
			for path, content := range files {
				if host.files[path] != content {
					t.Fatalf("%s changed", path)
				}
			}
			if len(fake.prepared) != 0 {
				t.Fatal("a root was made")
			}
			state := readFileAccessState(context.Background(), viewSite)
			if state.Account.Layout != transport.FileAccessLayoutNumbered || state.Account.LayoutKept != answer.Moves[0].Kept || state.Account.StartDir != "/5" {
				t.Fatalf("state %+v", state.Account)
			}
		})
	}
}

func TestMoveFileAccessViewsPutsAFailedAccountBack(t *testing.T) {
	fake := installFileAccessViewFake(t)
	host := fake.host
	before := numberedDropIn(t, fileaccess.Entry{Username: "example_com", SubscriptionID: 3, DomainID: 5})
	host.files[fileaccess.SSHDropInPath] = before
	// sshd keeps applying the numbered root: the proof of the drop-in fails.
	host.sshdEffective = "port 22\nchrootdirectory " + fileaccess.ChrootDir(3) + "\n"
	answer := moveViews(t, viewSite)
	if !answer.Pending || len(answer.Moves) != 1 || answer.Moves[0].Outcome != transport.FileAccessViewFailed {
		t.Fatalf("answer %+v", answer)
	}
	if host.files[fileaccess.SSHDropInPath] != before {
		t.Fatal("the drop-in was not put back")
	}
	if _, ok := host.files[exampleUnit]; ok || fake.roots[exampleRoot] || len(fake.mounts) != 0 {
		t.Fatalf("the new root stayed: unit=%v roots=%v mounts=%v", ok, fake.roots, fake.mounts)
	}
}

func TestMoveFileAccessViewsPutsBackWhenTheFTPFileCannotBeWritten(t *testing.T) {
	fake := installFileAccessViewFake(t)
	host := fake.host
	before := numberedDropIn(t, fileaccess.Entry{Username: "example_com", SubscriptionID: 3, DomainID: 5})
	host.files[fileaccess.SSHDropInPath] = before
	host.files[fileaccess.VsftpdConfPath] = fileaccess.Seal("vsftpd", "listen=YES\n")
	savedWrite := fileAccessWriteFile
	t.Cleanup(func() { fileAccessWriteFile = savedWrite })
	fileAccessWriteFile = func(path string, content []byte, mode os.FileMode) error {
		if strings.HasPrefix(path, fileaccess.VsftpdUserConfDir+"/") {
			return errors.New("disk full")
		}
		return savedWrite(path, content, mode)
	}
	answer := moveViews(t, viewSite)
	if len(answer.Moves) != 1 || answer.Moves[0].Outcome != transport.FileAccessViewFailed || !answer.Pending {
		t.Fatalf("answer %+v", answer)
	}
	if host.files[fileaccess.SSHDropInPath] != before {
		t.Fatal("the drop-in was not put back")
	}
	// The SSH server reads the previous drop-in again: one reload for the
	// move, one for the put-back.
	reloads := 0
	for _, command := range host.commands {
		if strings.HasPrefix(command, "systemctl reload ") {
			reloads++
		}
	}
	if reloads < 2 {
		t.Fatalf("no reload after the put-back: %v", host.commands)
	}
	if fake.roots[exampleRoot] || len(fake.mounts) != 0 {
		t.Fatalf("the new root stayed: %v %v", fake.roots, fake.mounts)
	}
}

func TestMoveFileAccessViewsKeepsAnOldJailASessionUses(t *testing.T) {
	fake := installFileAccessViewFake(t)
	fake.host.files[fileaccess.SSHDropInPath] = numberedDropIn(t, fileaccess.Entry{Username: "example_com", SubscriptionID: 3, DomainID: 5, SSH: true})
	fake.oldJails[fileaccess.ChrootDir(3)] = true
	fake.busy[fileaccess.ChrootDir(3)] = true
	answer := moveViews(t, viewSite)
	if !answer.Pending || len(answer.JailsKept) != 1 || len(answer.JailsGone) != 0 || len(fake.jailDirs) != 0 {
		t.Fatalf("answer %+v removed %v", answer, fake.jailDirs)
	}
}

// A subscription with an account still in the numbered layout keeps its jail.
func TestMoveFileAccessViewsKeepsTheJailOfANumberedAccount(t *testing.T) {
	fake := installFileAccessViewFake(t)
	fake.host.files[fileaccess.SSHDropInPath] = numberedDropIn(t,
		fileaccess.Entry{Username: "example_com", SubscriptionID: 3, DomainID: 5, SSH: true})
	fake.shared["example_com"] = true
	fake.oldJails[fileaccess.ChrootDir(3)] = true
	if answer := moveViews(t, viewSite); len(answer.JailsGone) != 0 || len(answer.JailsKept) != 0 || len(fake.jailDirs) != 0 {
		t.Fatalf("answer %+v removed %v", answer, fake.jailDirs)
	}
}

func TestMoveFileAccessViewsWaitsForAnUpdate(t *testing.T) {
	fake := installFileAccessViewFake(t)
	fake.host.files[fileaccess.SSHDropInPath] = numberedDropIn(t, fileaccess.Entry{Username: "example_com", SubscriptionID: 3, DomainID: 5})
	siteMoveUpdateState = func() string { return "update_running" }
	var answer transport.MoveFileAccessViewsResponse
	if err := (&Agent{}).MoveFileAccessViewsV1(&transport.MoveFileAccessViewsRequest{Sites: []transport.FileAccessSite{viewSite}}, &answer); err != nil {
		t.Fatal(err)
	}
	if answer.Error == "" || !answer.Pending || answer.UpdateState != "update_running" || len(fake.prepared) != 0 {
		t.Fatalf("answer %+v", answer)
	}
}

func TestMoveFileAccessViewsNeedsItsOwnJob(t *testing.T) {
	installFileAccessViewFake(t)
	var answer transport.MoveFileAccessViewsResponse
	if err := (&Agent{}).MoveFileAccessViewsV1(&transport.MoveFileAccessViewsRequest{}, &answer); err != nil {
		t.Fatal(err)
	}
	if answer.Error == "" {
		t.Fatal("the move ran without a bound job")
	}
}

func TestMoveFileAccessViewsLeavesTheOwnersDropInAlone(t *testing.T) {
	fake := installFileAccessViewFake(t)
	fake.host.files[fileaccess.SSHDropInPath] = "Match User example_com\n\tChrootDirectory /srv\n"
	answer := moveViews(t, viewSite)
	if len(answer.Moves) != 0 || fake.host.index("write") >= 0 {
		t.Fatalf("answer %+v commands %v", answer, fake.host.commands)
	}
}

// Deleting a site takes its view away; an owner's unit is kept and logged,
// and the deletion goes on.
func TestForgetFileAccessViewTakesTheRootAway(t *testing.T) {
	fake := installFileAccessViewFake(t)
	if response := fileAccessApply(t, transport.ApplyFileAccessRequest{Site: viewSite, Enabled: true}); !response.Applied {
		t.Fatalf("enable %+v", response)
	}
	if err := forgetFileAccessView("example_com"); err != nil {
		t.Fatal(err)
	}
	if _, ok := fake.host.files[exampleUnit]; ok || fake.roots[exampleRoot] || len(fake.mounts) != 0 {
		t.Fatalf("left behind: %v %v %v", ok, fake.roots, fake.mounts)
	}
	// Again: nothing is left, nothing fails.
	if err := forgetFileAccessView("example_com"); err != nil {
		t.Fatal(err)
	}
	fake.host.files[exampleUnit] = "[Service]\n"
	if err := forgetFileAccessView("example_com"); err != nil || fake.host.files[exampleUnit] != "[Service]\n" {
		t.Fatalf("owner unit: %v", err)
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
