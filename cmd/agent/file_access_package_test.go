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

// Beta bag (16 Dec 2026): where vsftpd was installed before CelikPanel
// configured it, the package's untouched /etc/vsftpd.conf was taken for the
// server owner's own file, and the FTP card said "configured by hand".

// The texts stand in for the vsftpd package's own files (a few lines of
// Debian's defaults); only their MD5 in the package manager's record matters
// here. The proof itself is tested with a real package file in
// opendkim_package_original_test.go.
const (
	vsftpdPackageConf = "# Example config file /etc/vsftpd.conf\nlisten=NO\nlisten_ipv6=YES\nanonymous_enable=NO\nlocal_enable=YES\n" +
		"dirmessage_enable=YES\nuse_localtime=YES\nxferlog_enable=YES\nconnect_from_port_20=YES\nsecure_chroot_dir=/var/run/vsftpd/empty\n" +
		"pam_service_name=vsftpd\nrsa_cert_file=/etc/ssl/certs/ssl-cert-snakeoil.pem\nrsa_private_key_file=/etc/ssl/private/ssl-cert-snakeoil.key\nssl_enable=NO\n"
	vsftpdPackagePAM = "# Standard behaviour for ftpd(8).\nauth\trequired\tpam_listfile.so item=user sense=deny file=/etc/ftpusers onerr=succeed\n" +
		"@include common-account\n@include common-session\n@include common-auth\nauth\trequired\tpam_shells.so\n"
)

// vsftpdDpkgRecord is what dpkg answers for vsftpd's two files, owned by the
// vsftpd package with the given MD5s.
func vsftpdDpkgRecord(confMD5, pamMD5 string) map[string]recordAnswer {
	conffiles := " /etc/ftpusers 2b0e1d4ef5c3d40e8c3f1c2b4a5d6e7f\n " + fileaccess.VsftpdPAMPath + " " + pamMD5 + "\n " +
		fileaccess.VsftpdConfPath + " " + confMD5 + "\n"
	return map[string]recordAnswer{
		"dpkg-query -S -- " + fileaccess.VsftpdConfPath: {out: "vsftpd: " + fileaccess.VsftpdConfPath + "\n"},
		"dpkg-query -S -- " + fileaccess.VsftpdPAMPath:  {out: "vsftpd: " + fileaccess.VsftpdPAMPath + "\n"},
		"dpkg-query -W -f ${Conffiles}\n -- vsftpd":     {out: conffiles},
		"dpkg-query -S -- " + fileaccess.VsftpdUserList: {out: "dpkg-query: no path found matching pattern " + fileaccess.VsftpdUserList + "\n", err: errors.New("exit status 1")},
	}
}

// answerPackageRecord puts the package manager's answers in front of the fake
// host's commands.
func answerPackageRecord(t *testing.T, answers map[string]recordAnswer) {
	t.Helper()
	inner := fileAccessRun
	fileAccessRun = func(ctx context.Context, stdin []byte, name string, args ...string) ([]byte, error) {
		if answer, ok := answers[name+" "+strings.Join(args, " ")]; ok {
			return []byte(answer.out), answer.err
		}
		return inner(ctx, stdin, name, args...)
	}
}

// vsftpdPackageHost is a fake host where vsftpd was installed before
// CelikPanel configured it: both files are the package's own.
func vsftpdPackageHost(t *testing.T) *fileAccessFakeHost {
	t.Helper()
	host := installFileAccessFakeHost(t)
	host.files[fileaccess.VsftpdConfPath] = vsftpdPackageConf
	host.files[fileaccess.VsftpdPAMPath] = vsftpdPackagePAM
	return host
}

// fileAccessCommandIndex is the place of exactly this command (host.index
// matches a prefix, and "write /etc/vsftpd.conf" is one of its copy's).
func fileAccessCommandIndex(host *fileAccessFakeHost, command string) int {
	host.mu.Lock()
	defer host.mu.Unlock()
	for i, c := range host.commands {
		if c == command {
			return i
		}
	}
	return -1
}

func fileAccessKeptCopy(host *fileAccessFakeHost, path string) (string, bool) {
	host.mu.Lock()
	defer host.mu.Unlock()
	content, ok := host.files[path+opendkimPackageOriginalSuffix]
	return content, ok
}

// Debian's record: the install of a vsftpd that was already there adopts the
// package's own files; each original is kept once beside its file before
// CelikPanel's text is written over it.
func TestVsftpdPackageFilesAreAdoptedAtInstallByDebiansRecord(t *testing.T) {
	host := vsftpdPackageHost(t)
	answerPackageRecord(t, vsftpdDpkgRecord(md5Hex([]byte(vsftpdPackageConf)), md5Hex([]byte(vsftpdPackagePAM))))
	if err := prepareInstalledVsftpd(context.Background(), false, false); err != nil {
		t.Fatal(err)
	}
	if state, _ := fileaccess.Classify([]byte(host.files[fileaccess.VsftpdConfPath]), true); state != fileaccess.FileManaged ||
		!strings.Contains(host.files[fileaccess.VsftpdConfPath], "force_local_logins_ssl=YES") {
		t.Fatalf("vsftpd.conf is not CelikPanel's:\n%s", host.files[fileaccess.VsftpdConfPath])
	}
	if state, _ := fileaccess.Classify([]byte(host.files[fileaccess.VsftpdPAMPath]), true); state != fileaccess.FileManaged {
		t.Fatalf("the PAM file is not CelikPanel's:\n%s", host.files[fileaccess.VsftpdPAMPath])
	}
	for path, original := range map[string]string{fileaccess.VsftpdConfPath: vsftpdPackageConf, fileaccess.VsftpdPAMPath: vsftpdPackagePAM} {
		if kept, ok := fileAccessKeptCopy(host, path); !ok || kept != original {
			t.Fatalf("%s: the package's original was not kept beside it", path)
		}
		if keep, write := fileAccessCommandIndex(host, "write "+path+opendkimPackageOriginalSuffix), fileAccessCommandIndex(host, "write "+path); keep < 0 || keep > write {
			t.Fatalf("%s: the copy was not kept before the file was written: %v", path, host.commands)
		}
	}
	if _, ok := host.files[fileaccess.VsftpdConfPath+".distro"]; ok {
		t.Fatal("a .distro copy was written for a vsftpd that was already there")
	}
	if host.index("systemctl try-restart vsftpd.service") < 0 {
		t.Fatalf("vsftpd was not restarted with CelikPanel's configuration: %v", host.commands)
	}
	// What the FTP card reads afterwards: CelikPanel's.
	if state := fileAccessState(t); state.Server.FTPConfig != transport.FileAccessFileManaged {
		t.Fatalf("FTP card %q", state.Server.FTPConfig)
	}
}

// A copy that already exists is never overwritten, whatever it holds.
func TestVsftpdPackageOriginalCopyIsNeverOverwritten(t *testing.T) {
	host := vsftpdPackageHost(t)
	answerPackageRecord(t, vsftpdDpkgRecord(md5Hex([]byte(vsftpdPackageConf)), md5Hex([]byte(vsftpdPackagePAM))))
	host.files[fileaccess.VsftpdConfPath+opendkimPackageOriginalSuffix] = "kept by the owner\n"
	if err := prepareInstalledVsftpd(context.Background(), false, true); err != nil {
		t.Fatal(err)
	}
	if kept, _ := fileAccessKeptCopy(host, fileaccess.VsftpdConfPath); kept != "kept by the owner\n" {
		t.Fatalf("a copy already beside the file was overwritten:\n%s", kept)
	}
	if fileAccessCommandIndex(host, "write "+fileaccess.VsftpdConfPath+opendkimPackageOriginalSuffix) >= 0 {
		t.Fatal("the copy was written again")
	}
	if !strings.Contains(host.files[fileaccess.VsftpdConfPath], "force_local_logins_ssl=YES") {
		t.Fatal("the package's file was not replaced")
	}
	// held: the unit stays masked, nothing is restarted.
	if host.index("systemctl try-restart") >= 0 {
		t.Fatal("a held vsftpd was restarted")
	}
	// The journal's words for each case.
	if note := vsftpdPackageOriginalKeptNote(fileaccess.VsftpdConfPath, false); !strings.Contains(note, "was already there and was left as it is") || strings.Contains(note, "is kept in") {
		t.Fatalf("note %q", note)
	}
	if note := vsftpdPackageOriginalKeptNote(fileaccess.VsftpdConfPath, true); !strings.Contains(note, "is kept in /etc/vsftpd.conf.package-original") {
		t.Fatalf("note %q", note)
	}
}

// Only a proven match counts: a changed file, another hash, a record that
// cannot be read or is not there keep everything as before (D-022): nothing is
// written, nothing is kept beside it, and the FTP card says "owner".
func TestVsftpdFileNotProvenStaysTheOwners(t *testing.T) {
	confMD5, pamMD5 := md5Hex([]byte(vsftpdPackageConf)), md5Hex([]byte(vsftpdPackagePAM))
	for name, c := range map[string]struct {
		conf    string
		answers map[string]recordAnswer
	}{
		"changed file": {vsftpdPackageConf + "write_enable=YES\n", vsftpdDpkgRecord(confMD5, pamMD5)},
		"another hash": {vsftpdPackageConf, vsftpdDpkgRecord("0123456789abcdef0123456789abcdef", pamMD5)},
		"no record":    {vsftpdPackageConf, nil},
		"owner unknown": {vsftpdPackageConf, func() map[string]recordAnswer {
			a := vsftpdDpkgRecord(confMD5, pamMD5)
			a["dpkg-query -S -- "+fileaccess.VsftpdConfPath] = recordAnswer{out: "vsftpd: " + fileaccess.VsftpdConfPath + "\n", err: errors.New("exit status 2")}
			return a
		}()},
		"record cannot be read": {vsftpdPackageConf, func() map[string]recordAnswer {
			a := vsftpdDpkgRecord(confMD5, pamMD5)
			a["dpkg-query -W -f ${Conffiles}\n -- vsftpd"] = recordAnswer{err: errors.New("exit status 1")}
			return a
		}()},
	} {
		t.Run(name, func(t *testing.T) {
			host := vsftpdPackageHost(t)
			host.files[fileaccess.VsftpdConfPath] = c.conf
			answerPackageRecord(t, c.answers)
			if err := prepareInstalledVsftpd(context.Background(), false, false); err != nil {
				t.Fatal(err)
			}
			if host.files[fileaccess.VsftpdConfPath] != c.conf || host.files[fileaccess.VsftpdPAMPath] != vsftpdPackagePAM || host.index("write") >= 0 {
				t.Fatalf("the owner's vsftpd was changed: %v", host.commands)
			}
			if state := fileAccessState(t); state.Server.FTPConfig != transport.FileAccessFileOwner {
				t.Fatalf("FTP card %q", state.Server.FTPConfig)
			}
			response := fileAccessApply(t, transport.ApplyFileAccessRequest{Site: exampleSite, Enabled: true})
			if !response.Applied || !strings.Contains(strings.Join(response.Warnings, ","), transport.FileAccessWarnFTPOwnerConfig) {
				t.Fatalf("response %+v", response)
			}
			if host.files[fileaccess.VsftpdConfPath] != c.conf || host.index("write "+fileaccess.VsftpdUserList) >= 0 {
				t.Fatalf("the owner's vsftpd was changed: %v", host.commands)
			}
			for _, path := range []string{fileaccess.VsftpdConfPath, fileaccess.VsftpdPAMPath} {
				if _, ok := fileAccessKeptCopy(host, path); ok {
					t.Fatalf("%s: a copy was kept of a file that stays", path)
				}
			}
		})
	}
}

// The Access tab's save on a server where vsftpd was installed first: the
// card first says the file is the package's (not "configured by hand"), the
// save adopts it the same way, and vsftpd answering FTP over TLS is checked;
// when it does not answer, the package's own files are put back.
func TestVsftpdPackageFilesAreAdoptedByTheAccessSave(t *testing.T) {
	host := vsftpdPackageHost(t)
	answerPackageRecord(t, vsftpdDpkgRecord(md5Hex([]byte(vsftpdPackageConf)), md5Hex([]byte(vsftpdPackagePAM))))
	if state := fileAccessState(t); state.Server.FTPConfig != transport.FileAccessFilePackage {
		t.Fatalf("FTP card %q", state.Server.FTPConfig)
	}
	if ftpState := readFTPLoginsState(context.Background(), exampleSite); ftpState.FTPConfig != transport.FileAccessFilePackage {
		t.Fatalf("FTP logins card %q", ftpState.FTPConfig)
	}
	if host.index("write") >= 0 {
		t.Fatalf("reading changed something: %v", host.commands)
	}
	// vsftpd does not answer with CelikPanel's text: both package files are back.
	host.probe = errors.New("no greeting")
	response := fileAccessApply(t, transport.ApplyFileAccessRequest{Site: exampleSite, Enabled: true})
	if !response.Applied || !strings.Contains(strings.Join(response.Warnings, ","), transport.FileAccessWarnFTPRejected) ||
		strings.Contains(strings.Join(response.Warnings, ","), transport.FileAccessWarnFTPOwnerConfig) || response.FTPTakenOver {
		t.Fatalf("response %+v", response)
	}
	if host.files[fileaccess.VsftpdConfPath] != vsftpdPackageConf || host.files[fileaccess.VsftpdPAMPath] != vsftpdPackagePAM {
		t.Fatal("the package's own files were not put back")
	}
	if kept, _ := fileAccessKeptCopy(host, fileaccess.VsftpdConfPath); kept != vsftpdPackageConf {
		t.Fatal("the package's original was not kept before the file was replaced")
	}
	// It answers: CelikPanel's configuration stays; no "configured by hand".
	host.probe = nil
	host.commands = nil
	response = fileAccessApply(t, transport.ApplyFileAccessRequest{Site: exampleSite, Enabled: true})
	warnings := strings.Join(response.Warnings, ",")
	// The answer says vsftpd was taken over, so the Panel opens FTP's ports.
	if !response.Applied || strings.Contains(warnings, transport.FileAccessWarnFTPOwnerConfig) || strings.Contains(warnings, transport.FileAccessWarnFTPRejected) ||
		!response.FTPTakenOver {
		t.Fatalf("response %+v", response)
	}
	if !strings.Contains(host.files[fileaccess.VsftpdConfPath], "force_local_logins_ssl=YES") || host.index("systemctl restart vsftpd.service") < 0 {
		t.Fatalf("vsftpd not configured: %v", host.commands)
	}
	if state, _ := fileaccess.Classify([]byte(host.files[fileaccess.VsftpdPAMPath]), true); state != fileaccess.FileManaged {
		t.Fatal("the PAM file is not CelikPanel's")
	}
	if fileAccessCommandIndex(host, "write "+fileaccess.VsftpdConfPath+opendkimPackageOriginalSuffix) >= 0 {
		t.Fatal("the copy already kept was written again")
	}
	if state := fileAccessState(t); state.Server.FTPConfig != transport.FileAccessFileManaged {
		t.Fatalf("FTP card after the save %q", state.Server.FTPConfig)
	}
	// vsftpd is CelikPanel's already: the next save takes nothing over.
	if response = fileAccessApply(t, transport.ApplyFileAccessRequest{Site: exampleSite, Enabled: true}); !response.Applied || response.FTPTakenOver {
		t.Fatalf("second save %+v", response)
	}
}

// When the copy cannot be kept, the file is not replaced: the save leaves the
// package's file in place (FTP reported as not changed); the install refuses
// with the reason.
func TestVsftpdPackageFileIsNotReplacedWhenItsCopyCannotBeKept(t *testing.T) {
	host := vsftpdPackageHost(t)
	answerPackageRecord(t, vsftpdDpkgRecord(md5Hex([]byte(vsftpdPackageConf)), md5Hex([]byte(vsftpdPackagePAM))))
	inner := fileAccessWriteFile
	fileAccessWriteFile = func(path string, content []byte, mode os.FileMode) error {
		if strings.HasSuffix(path, opendkimPackageOriginalSuffix) {
			return errors.New("read-only file system")
		}
		return inner(path, content, mode)
	}
	response := fileAccessApply(t, transport.ApplyFileAccessRequest{Site: exampleSite, Enabled: true})
	if !response.Applied || !strings.Contains(strings.Join(response.Warnings, ","), transport.FileAccessWarnFTPRejected) {
		t.Fatalf("response %+v", response)
	}
	if host.files[fileaccess.VsftpdConfPath] != vsftpdPackageConf || fileAccessCommandIndex(host, "write "+fileaccess.VsftpdConfPath) >= 0 {
		t.Fatalf("the package's file was replaced without its copy: %v", host.commands)
	}
	host.commands = nil
	err := prepareInstalledVsftpd(context.Background(), false, false)
	if err == nil || !strings.Contains(err.Error(), "could not keep the vsftpd package's own") {
		t.Fatalf("install: %v", err)
	}
	if host.files[fileaccess.VsftpdConfPath] != vsftpdPackageConf || host.index("systemctl") >= 0 {
		t.Fatalf("the install changed vsftpd.conf or restarted vsftpd: %v", host.commands)
	}
}

// Arch's record form: pacman names the owning package, its local database
// entry holds the backup list with each file's MD5. A PAM file the record
// does not list stays the owner's on its own; vsftpd.conf is adopted.
func TestVsftpdPackageFileProvenByPacmansBackupRecord(t *testing.T) {
	host := vsftpdPackageHost(t)
	fileAccessFamily = func() string { return "pacman" }
	files := "%FILES%\netc/\netc/vsftpd.conf\nusr/bin/vsftpd\n\n%BACKUP%\netc/xinetd.d/vsftpd\t0123456789abcdef0123456789abcdef\n" +
		"etc/vsftpd.conf\t" + md5Hex([]byte(vsftpdPackageConf)) + "\n\n"
	savedRead := opendkimPackageRecordRead
	t.Cleanup(func() { opendkimPackageRecordRead = savedRead })
	var readPath string
	var readErr error
	opendkimPackageRecordRead = func(path string) ([]byte, error) {
		readPath = path
		return []byte(files), readErr
	}
	answerPackageRecord(t, map[string]recordAnswer{
		"pacman -Qqo -- " + fileaccess.VsftpdConfPath: {out: "vsftpd\n"},
		"pacman -Qqo -- " + fileaccess.VsftpdPAMPath:  {out: "vsftpd\n"},
		"pacman -Q -- vsftpd":                         {out: "vsftpd 3.0.5-6\n"},
	})
	// The record cannot be read: not proven, everything stays.
	readErr = errors.New("permission denied")
	if err := prepareInstalledVsftpd(context.Background(), false, false); err != nil {
		t.Fatal(err)
	}
	if host.files[fileaccess.VsftpdConfPath] != vsftpdPackageConf || host.index("write") >= 0 {
		t.Fatalf("an unreadable record changed something: %v", host.commands)
	}
	readErr = nil
	if err := prepareInstalledVsftpd(context.Background(), false, false); err != nil {
		t.Fatal(err)
	}
	if readPath != "/var/lib/pacman/local/vsftpd-3.0.5-6/files" {
		t.Fatalf("record read from %q", readPath)
	}
	if !strings.Contains(host.files[fileaccess.VsftpdConfPath], "force_local_logins_ssl=YES") {
		t.Fatalf("vsftpd.conf not adopted:\n%s", host.files[fileaccess.VsftpdConfPath])
	}
	if kept, _ := fileAccessKeptCopy(host, fileaccess.VsftpdConfPath); kept != vsftpdPackageConf {
		t.Fatal("the package's original was not kept")
	}
	if host.files[fileaccess.VsftpdPAMPath] != vsftpdPackagePAM {
		t.Fatal("a PAM file the record does not prove was replaced")
	}
	if _, ok := fileAccessKeptCopy(host, fileaccess.VsftpdPAMPath); ok {
		t.Fatal("a copy was kept of a PAM file that stays")
	}
}

// An FTP login's save can be what takes the package's vsftpd over (17
// December 2026): its answer says so as the Access tab's does, so the Panel
// opens FTP's ports on that path too; the next login takes nothing over.
func TestAnFTPLoginsSaveSaysItTookThePackagesVsftpdOver(t *testing.T) {
	host := vsftpdPackageHost(t)
	installFTPLoginSeams(t, host)
	answerPackageRecord(t, vsftpdDpkgRecord(md5Hex([]byte(vsftpdPackageConf)), md5Hex([]byte(vsftpdPackagePAM))))
	response := ftpLoginApply(t, transport.ApplyFTPLoginRequest{Site: exampleSite, Action: transport.FTPLoginAdd,
		Login: "anna-up", Folder: "public_html/uploads", Password: "a long secret"})
	if !response.Applied || !response.FTPTakenOver || !strings.Contains(host.files[fileaccess.VsftpdConfPath], "force_local_logins_ssl=YES") {
		t.Fatalf("first login %+v", response)
	}
	response = ftpLoginApply(t, transport.ApplyFTPLoginRequest{Site: exampleSite, Action: transport.FTPLoginAdd,
		Login: "bert-up", Folder: "public_html", Password: "another long secret"})
	if !response.Applied || response.FTPTakenOver {
		t.Fatalf("second login %+v", response)
	}
}
