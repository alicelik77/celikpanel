package main

import (
	"bytes"
	"context"
	"crypto/md5" // #nosec G501 -- dpkg records conffiles by MD5; this only compares with it
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"syscall"

	"github.com/alicelik/celikpanel/internal/hostingpath"
	"github.com/alicelik/celikpanel/internal/transport"
)

// Review 1, M1, review 2, M1 to M3 (D-022): readiness never reconfigures an
// Apache CelikPanel did not set up. It may change the server in exactly two
// cases, decided by reads before any change (apacheReadyAuthorityAt):
//
//   - apacheAuthorityFreshInstall: CelikPanel's install record says an
//     install job of Apache began to install the package while dpkg said it
//     was truly absent, the record was completed with the identity of that
//     very installation after the package install returned, that identity is
//     the installed package's now, and what is there is the package's own
//     state: every entry of mods-enabled, conf-enabled and sites-enabled is
//     the package's own link (apachePackageEnabled*, measured on both
//     systems) or one readiness itself makes, and every conffile of the
//     package in /etc/apache2 is as dpkg installed it. The record is one per
//     server, not per job: any later install job of Apache uses it, so a retry
//     after a refusal or a put-back finds it. It is removed only when
//     readiness succeeds, or when the Agent's own removal of Apache has
//     removed the package; never on a refusal or a failure.
//   - apacheAuthorityCelikPanel: CelikPanel's own earlier readiness is
//     provably there (one of its files with CelikPanel's exact text). A repair
//     then only puts CelikPanel's own missing pieces back (review 2, M2):
//     anything it would turn off, unlink or switch is a refusal naming each
//     entry with its command (apacheRepairRefusal).
//
// Anything else is a coded refusal before anything is changed, each with
// its own truthful reason (apacheReadyAuthorityAt).
//
// Kurulumdan önce sunucuda olan bir Apache'ye dokunulmaz; yalnız CelikPanel'in
// kurduğu ve kaydını tuttuğu paket ya da CelikPanel'in önceki hazırlığı
// değiştirilir. Kayıt sunucu başınadır; yeniden denemede de geçerlidir.

type apacheReadyAuthority int

const (
	apacheAuthorityNone apacheReadyAuthority = iota
	apacheAuthorityFreshInstall
	apacheAuthorityCelikPanel
)

// The apache2 package's own enabled set, measured on 19 December 2026 on
// Debian 13 and Ubuntu 26.04 (identical) after `apt-get install -y
// --no-install-recommends apache2`, alone and after php-fpm: php-fpm
// enables nothing of Apache's by itself. Pinned in
// TestApachePackageEnabledSetIsTheMeasuredOne.
var (
	apachePackageEnabledModules = []string{
		"access_compat", "alias", "auth_basic", "authn_core", "authn_file", "authz_core", "authz_host", "authz_user",
		"autoindex", "deflate", "dir", "env", "filter", "mime", "mpm_event", "negotiation", "reqtimeout", "setenvif", "status",
	}
	apachePackageEnabledConfs = []string{"charset", "localized-error-pages", "other-vhosts-access-log", "security", "serve-cgi-bin"}
	apachePackageEnabledSites = []string{"000-default"}
)

// apacheInstallRecordDir holds CelikPanel's install record of Apache: root
// only (0700, the file 0600), beside the service mutation ledger; a test
// seam.
var apacheInstallRecordDir = filepath.Join(hostingpath.ServiceMutationStateRoot(), "apache-install")

func apacheInstallRecordPath() string { return filepath.Join(apacheInstallRecordDir, "record") }

const apacheInstallRecordHead = "CelikPanel's install job began to install apache2 here, and readiness has not finished\n"

// apacheInstallRecord is the record as read: present, the job that began it,
// and the identity of the installation once the package install returned
// ("" while only begun).
type apacheInstallRecord struct {
	present  bool
	job      string
	identity string
}

func readApacheInstallRecord() (apacheInstallRecord, error) {
	data, err := os.ReadFile(apacheInstallRecordPath())
	if errors.Is(err, os.ErrNotExist) {
		return apacheInstallRecord{}, nil
	}
	if err != nil {
		return apacheInstallRecord{}, err
	}
	record := apacheInstallRecord{present: true}
	text, ok := strings.CutPrefix(string(data), apacheInstallRecordHead)
	if !ok {
		// Not the record's own text: read as begun and never completed.
		return record, nil
	}
	for _, line := range strings.Split(text, "\n") {
		if job, ok := strings.CutPrefix(line, "job "); ok {
			record.job = job
		}
		if identity, ok := strings.CutPrefix(line, "installed "); ok {
			record.identity = identity
		}
	}
	return record, nil
}

func writeApacheInstallRecord(text string) error {
	if err := os.MkdirAll(apacheInstallRecordDir, 0o700); err != nil {
		return err
	}
	if err := os.Chmod(apacheInstallRecordDir, 0o700); err != nil {
		return err
	}
	path := apacheInstallRecordPath()
	pending := path + ".pending"
	_ = os.Remove(pending)
	file, err := os.OpenFile(pending, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	if _, err := file.WriteString(text); err != nil {
		_ = file.Close()
		_ = os.Remove(pending)
		return err
	}
	if err := file.Sync(); err != nil {
		_ = file.Close()
		_ = os.Remove(pending)
		return err
	}
	if err := file.Close(); err != nil {
		_ = os.Remove(pending)
		return err
	}
	return os.Rename(pending, path)
}

// beginApacheInstallRecord is written by an Apache install job's install
// step before the package is installed, only when dpkg says it is absent; it
// replaces any earlier record.
func beginApacheInstallRecord(job string) error {
	if strings.TrimSpace(job) == "" || strings.ContainsAny(job, "\r\n") {
		return errors.New("an Apache install without a job cannot record that it installs Apache")
	}
	return writeApacheInstallRecord(apacheInstallRecordHead + "job " + job + "\n")
}

// completeApacheInstallRecord adds the identity of the installation the
// package install just made.
func completeApacheInstallRecord(identity string) error {
	record, err := readApacheInstallRecord()
	if err != nil {
		return err
	}
	if !record.present || record.job == "" {
		return errors.New("no begun install record to complete")
	}
	return writeApacheInstallRecord(apacheInstallRecordHead + "job " + record.job + "\ninstalled " + identity + "\n")
}

// forgetApacheInstallRecord removes the record (readiness finished, or the
// package was removed by the Agent) and its folder when empty.
func forgetApacheInstallRecord() error {
	if err := os.Remove(apacheInstallRecordPath()); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	_ = os.Remove(apacheInstallRecordPath() + ".pending")
	_ = os.Remove(apacheInstallRecordDir) // only when empty: nothing is left behind
	return nil
}

// apachePackageState is what dpkg says of apache2.
type apachePackageState int

const (
	apachePackageAbsent apachePackageState = iota
	apachePackageInstalled
)

// apacheDpkgStatusArgs reads dpkg's three words directly (want, error flag,
// status); packageInstalledForProfile is not used: it counts a held or
// half-configured package as absent (review 2, M1).
var apacheDpkgStatusArgs = []string{"-W", "-f=${db:Status-Want} ${db:Status-Eflag} ${db:Status-Status}", "apache2"}

// apachePackageStateAt reads apache2's state. Absent: no such package
// (measured: "dpkg-query: no packages found matching apache2", exit 1, on
// Debian 13 and Ubuntu 26.04), or the status not-installed or config-files,
// whatever the want word. Installed: the status installed, whatever the want
// word (hold, deinstall, purge, install): the package is there. Any other
// status, or an error flag other than ok, is a refusal before apt.
func apachePackageStateAt(ctx context.Context, run apacheReadyRunner) (apachePackageState, error) {
	output, err := run(ctx, "dpkg-query", apacheDpkgStatusArgs...)
	text := strings.TrimSpace(string(output))
	if err != nil {
		if strings.Contains(text, "no packages found matching") || strings.Contains(text, "no package named") {
			return apachePackageAbsent, nil
		}
		return 0, &apacheReadyRefusal{code: transport.ApacheReadyReadFailed,
			reason: "dpkg could not say whether apache2 is installed (" + apacheReadyFirstLine(output) + ": " + err.Error() + ")",
			who:    "the server's administrator",
			next:   "run `dpkg-query -W apache2` and `dpkg --audit` to see why dpkg cannot answer, fix that, then install Apache from Components"}
	}
	fields := strings.Fields(text)
	if len(fields) != 3 {
		return 0, &apacheReadyRefusal{code: transport.ApacheReadyReadFailed,
			reason: "dpkg answered " + strconv.Quote(apacheReadyFirstLine(output)) + " for apache2's state, not its three words",
			who:    "the server's administrator",
			next:   "run `dpkg-query -W apache2` and `dpkg --audit`, fix what they show, then install Apache from Components"}
	}
	state := strings.Join(fields, " ")
	if fields[1] == "ok" {
		switch fields[2] {
		case "not-installed", "config-files":
			return apachePackageAbsent, nil
		case "installed":
			return apachePackageInstalled, nil
		}
	}
	return 0, &apacheReadyRefusal{code: transport.ApacheInstallPackageUnfinished,
		reason: "dpkg says apache2 is \"" + state + "\": an earlier package operation on it did not finish, so it is neither installed nor absent; " +
			"nothing was installed and CelikPanel recorded nothing",
		who:  "the server's administrator",
		next: "finish the package operation (`apt-get install -f`, or `dpkg --configure -a`) or remove the package (`apt-get purge apache2`), then install Apache from Components"}
}

// apacheDpkgInfoDir is dpkg's own folder of package lists (a test seam).
var apacheDpkgInfoDir = "/var/lib/dpkg/info"

// apacheInstalledIdentity is the identity of the apache2 installation that
// is there: its version, and the inode and the modification time to the
// nanosecond of dpkg's list of its files. Measured on 19 December 2026 on
// Debian 13 (dpkg 1.22.22) and Ubuntu 26.04 (dpkg 1.23.7): the list is
// written again, with a new inode and time, on every install, reinstall,
// removal and purge followed by an install; a hold or a selection change
// leaves it. (dpkg's own ${db-fsys:Last-Modified} is the same time in
// seconds.) An upgrade changes it too, which is accepted: readiness then
// refuses as "installed again".
func apacheInstalledIdentity(ctx context.Context, run apacheReadyRunner) (string, error) {
	output, err := run(ctx, "dpkg-query", "-W", "-f=${Version}", "apache2")
	version := strings.TrimSpace(string(output))
	if err != nil || version == "" || strings.ContainsAny(version, " \n") {
		return "", fmt.Errorf("dpkg could not say apache2's version (%s): %v", apacheReadyFirstLine(output), err)
	}
	info, err := os.Stat(filepath.Join(apacheDpkgInfoDir, "apache2.list"))
	if err != nil {
		return "", fmt.Errorf("dpkg's list of apache2's files could not be read: %w", err)
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return "", errors.New("dpkg's list of apache2's files has no inode")
	}
	return fmt.Sprintf("version=%s list-inode=%d list-mtime=%d.%09d", version, stat.Ino, info.ModTime().Unix(), info.ModTime().Nanosecond()), nil
}

// apacheHostRunner runs a command on the server for the install step and
// the removal (the durable step's supervised runner).
func apacheHostRunner(ctx context.Context, name string, args ...string) ([]byte, error) {
	return runServiceMutationCombinedOutput(ctx, name, args...)
}

// apacheInstallStepBegin is the install step's part before apt: begun says
// CelikPanel's record was begun (apache2 truly absent), installed that the
// package is there (not missing for this job; no record); an unfinished
// state or a failed read is the refusal.
func apacheInstallStepBegin(ctx context.Context, run apacheReadyRunner, job string) (begun, installed bool, err error) {
	state, err := apachePackageStateAt(ctx, run)
	if err != nil {
		return false, false, err
	}
	if state == apachePackageInstalled {
		return false, true, nil
	}
	if err := beginApacheInstallRecord(job); err != nil {
		return false, false, fmt.Errorf("Apache was not installed: CelikPanel could not record that it installs Apache (%v). "+
			"Who acts: the server's administrator. Next: check that %s is writable by root, then install Apache from Components", err, apacheInstallRecordDir)
	}
	return true, false, nil
}

// completeApacheInstallStep completes the record after the package install
// returned, with the identity of the installation it made.
func completeApacheInstallStep(ctx context.Context, run apacheReadyRunner) error {
	identity, err := apacheInstalledIdentity(ctx, run)
	if err == nil {
		err = completeApacheInstallRecord(identity)
	}
	if err != nil {
		return fmt.Errorf("Apache's package was installed, but CelikPanel could not record which installation it made (%v), so it does not set it up. "+
			"Who acts: the server's administrator. Next: %s", err, apacheRemoveAndInstallAgain)
	}
	return nil
}

// apacheAfterRemoval removes the install record once the package is gone;
// a note when it could not.
func apacheAfterRemoval(ctx context.Context, run apacheReadyRunner) string {
	state, err := apachePackageStateAt(ctx, run)
	if err != nil || state != apachePackageAbsent {
		return ""
	}
	if err := forgetApacheInstallRecord(); err != nil {
		return "CelikPanel's install record of Apache (" + apacheInstallRecordPath() + ") could not be removed: " + err.Error() +
			"; the next install of Apache replaces it"
	}
	return ""
}

// apacheReadyRefusal is a coded refusal of readiness before any change, in
// D-024's four parts.
type apacheReadyRefusal struct {
	code, reason, who, next string
}

func (e *apacheReadyRefusal) Error() string {
	return e.code + ": " + e.reason + "; nothing was changed. Who acts: " + e.who + ". Next: " + e.next
}

// apacheReadyReadRefusal is a plain read that failed, with who acts and next.
func apacheReadyReadRefusal(path string, err error) error {
	return &apacheReadyRefusal{code: transport.ApacheReadyReadFailed,
		reason: path + " could not be read (" + err.Error() + ")",
		who:    "the server's administrator",
		next:   "check `ls -la " + filepath.Dir(path) + "` as root and make it readable again, then repair Apache from Components"}
}

// apacheCelikPanelFiles are CelikPanel's own texts for Apache: its
// configuration, the view's configuration and the view's systemd drop-in.
func apacheCelikPanelFiles(env apacheReadyEnv) map[string]string {
	files := map[string]string{
		filepath.Join(env.root, "conf-available", apacheReadyConfName):    apacheReadyConf,
		filepath.Join(env.root, "conf-available", apacheLinkViewConfName): apacheLinkViewConf(env.sitesRoot),
	}
	if dropIn, err := apacheLinkViewDropIn(env.sitesRoot); err == nil {
		files[filepath.Join(env.dropInDir, apacheLinkViewDropInName)] = dropIn
	}
	return files
}

// apacheCelikPanelReadinessThere is CelikPanel's own earlier readiness: one
// of its files with CelikPanel's exact text. changed names those of its
// files that are there with another text.
func apacheCelikPanelReadinessThere(env apacheReadyEnv) (there bool, changed []string, err error) {
	for path, text := range apacheCelikPanelFiles(env) {
		data, readErr := os.ReadFile(path)
		switch {
		case readErr == nil && bytes.Equal(data, []byte(text)):
			there = true
		case readErr == nil:
			changed = append(changed, path)
		case !errors.Is(readErr, os.ErrNotExist):
			return false, nil, apacheReadyReadRefusal(path, readErr)
		}
	}
	sort.Strings(changed)
	return there, changed, nil
}

// apacheRemoveAndInstallAgain is the next action where whether CelikPanel
// installed this Apache cannot be shown any more.
const apacheRemoveAndInstallAgain = "remove Apache in Components (its removal purges the package and keeps your own files aside), " +
	"then install it again from Components, which records the new installation and sets it up from the start"

// apacheReadyAuthorityAt decides, by reads only, whether readiness may change
// this Apache (see above). The install record comes first: while it is
// there, readiness has not finished on the installation it names.
func apacheReadyAuthorityAt(ctx context.Context, env apacheReadyEnv, run apacheReadyRunner) (apacheReadyAuthority, error) {
	record, err := readApacheInstallRecord()
	if err != nil {
		return apacheAuthorityNone, apacheReadyReadRefusal(apacheInstallRecordPath(), err)
	}
	if record.present {
		if record.identity == "" {
			return apacheAuthorityNone, &apacheReadyRefusal{code: transport.ApacheReadyInstallInterrupted,
				reason: "CelikPanel's install record says an install job began to install apache2 and did not record which installation it made " +
					"(the job was interrupted, or the package install failed), and apache2 is installed now: whether CelikPanel installed this Apache is not known",
				who:  "the server's administrator",
				next: apacheRemoveAndInstallAgain}
		}
		now, err := apacheInstalledIdentity(ctx, run)
		if err != nil {
			return apacheAuthorityNone, &apacheReadyRefusal{code: transport.ApacheReadyReadFailed,
				reason: "which apache2 installation is there could not be read (" + err.Error() + ")",
				who:    "the server's administrator",
				next:   "run `dpkg-query -W apache2` and `ls -l /var/lib/dpkg/info/apache2.list`, fix what they show, then repair Apache from Components"}
		}
		if now != record.identity {
			return apacheAuthorityNone, &apacheReadyRefusal{code: transport.ApacheReadyInstalledAgain,
				reason: "apache2 was installed again or upgraded since CelikPanel installed it, before its setup finished (recorded " +
					record.identity + ", now " + now + "): CelikPanel cannot show that what is there now is what it installed",
				who:  "the server's administrator",
				next: apacheRemoveAndInstallAgain}
		}
		foreign, err := apacheNotThePackagesOwn(ctx, env.root, run)
		if err != nil {
			return apacheAuthorityNone, err
		}
		if len(foreign) > 0 {
			return apacheAuthorityNone, &apacheReadyRefusal{code: transport.ApacheReadyNotThePackagesState,
				reason: "CelikPanel installed this Apache, but its configuration is not the package's own: " + strings.Join(foreign, "; ") +
					" (left from an earlier Apache that was removed without purging, or changed since); none of it was turned off or served by CelikPanel",
				who: "the server's administrator",
				next: "keep a copy of anything of yours, then turn off or remove the enabled entries named here yourself " +
					"(`a2dismod`, `a2disconf`, `a2dissite`) and repair Apache from Components; where a file is named as changed or missing, " +
					apacheRemoveAndInstallAgain + "; or, if they are yours and should stay, keep this Apache as your own and serve CelikPanel's sites with Nginx"}
		}
		return apacheAuthorityFreshInstall, nil
	}
	there, changed, err := apacheCelikPanelReadinessThere(env)
	if err != nil {
		return apacheAuthorityNone, err
	}
	if there {
		return apacheAuthorityCelikPanel, nil
	}
	if len(changed) > 0 {
		return apacheAuthorityNone, &apacheReadyRefusal{code: transport.ApacheReadyOwnFileChanged,
			reason: strings.Join(changed, ", ") + " carry CelikPanel's names but not CelikPanel's text (changed on the server), and no other file shows " +
				"that CelikPanel set this Apache up; they were kept as they are",
			who: "the server's administrator",
			next: "if this Apache is yours, keep it and serve CelikPanel's sites with Nginx; to let CelikPanel run it, " +
				"remove Apache in Components, delete the files named here, then install Apache from Components"}
	}
	return apacheAuthorityNone, &apacheReadyRefusal{code: transport.ApacheReadyNotTakenOver,
		reason: "CelikPanel has no record that it installed this Apache, and its own setup is not there: an Apache that was on the server " +
			"before (or installed by hand) is not taken over, and it keeps serving as it does",
		who: "the server's administrator",
		next: "keep this Apache as your own and serve CelikPanel's sites with Nginx; or, to let CelikPanel run Apache, " +
			"save anything of yours in /etc/apache2, remove it yourself (`apt-get purge apache2`), then install Apache from Components, " +
			"which then sets it up from the start"}
}

// apacheReadinessOwnNames are entries readiness itself turns on (allowed in a
// fresh install, where a replay may find them).
func apacheReadinessOwnName(dir, base string) bool {
	switch dir {
	case "mods-enabled":
		return slices.Contains(apacheReadyModules, base)
	case "conf-enabled":
		return base+".conf" == apacheReadyConfName || base+".conf" == apacheLinkViewConfName
	}
	return false
}

// apacheNotThePackagesOwn names every entry of the enabled folders that is
// neither the package's own link nor readiness's, and every conffile of the
// package under Apache's folder that is not as dpkg installed it.
func apacheNotThePackagesOwn(ctx context.Context, root string, run apacheReadyRunner) ([]string, error) {
	var foreign []string
	sets := map[string][]string{
		"mods-enabled":  apachePackageEnabledModules,
		"conf-enabled":  apachePackageEnabledConfs,
		"sites-enabled": apachePackageEnabledSites,
	}
	for _, dir := range []string{"mods-enabled", "conf-enabled", "sites-enabled"} {
		entries, err := os.ReadDir(filepath.Join(root, dir))
		if err != nil {
			return nil, apacheReadyReadRefusal(filepath.Join(root, dir), err)
		}
		available := strings.TrimSuffix(dir, "-enabled") + "-available"
		for _, entry := range entries {
			name := entry.Name()
			base := strings.TrimSuffix(strings.TrimSuffix(name, ".load"), ".conf")
			path := filepath.Join(root, dir, name)
			target, err := os.Readlink(path)
			switch {
			case err != nil:
				foreign = append(foreign, path+" (not a link)")
			case target != "../"+available+"/"+name:
				foreign = append(foreign, path+" (points to "+target+")")
			case !slices.Contains(sets[dir], base) && !apacheReadinessOwnName(dir, base):
				foreign = append(foreign, path+" (enabled, not by the package)")
			}
		}
	}
	changed, err := apacheChangedConffiles(ctx, root, run)
	if err != nil {
		return nil, err
	}
	foreign = append(foreign, changed...)
	sort.Strings(foreign)
	return foreign, nil
}

// apacheChangedConffiles compares the package's conffiles under Apache's
// folder with the MD5 dpkg recorded for them.
func apacheChangedConffiles(ctx context.Context, root string, run apacheReadyRunner) ([]string, error) {
	output, err := run(ctx, "dpkg-query", "-W", "-f=${Conffiles}\\n", "apache2")
	if err != nil {
		return nil, &apacheReadyRefusal{code: transport.ApacheReadyReadFailed,
			reason: "dpkg could not list the package's own files (" + apacheReadyFirstLine(output) + ": " + err.Error() + ")",
			who:    "the server's administrator",
			next:   "run `dpkg-query -W -f='${Conffiles}' apache2` and `dpkg --audit`, fix what they show, then repair Apache from Components"}
	}
	var changed []string
	seen := 0
	for _, line := range strings.Split(string(output), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 || len(fields) > 2 && fields[2] == "obsolete" {
			continue
		}
		rel, ok := strings.CutPrefix(fields[0], apacheReadyRoot+"/")
		if !ok {
			continue
		}
		seen++
		path := filepath.Join(root, filepath.FromSlash(rel))
		data, err := os.ReadFile(path)
		if err != nil {
			changed = append(changed, path+" (the package's file is missing)")
			continue
		}
		sum := md5.Sum(data) // #nosec G401 -- compared with dpkg's own record
		if hex.EncodeToString(sum[:]) != fields[1] {
			changed = append(changed, path+" (changed from the package's file)")
		}
	}
	if seen == 0 {
		return nil, &apacheReadyRefusal{code: transport.ApacheReadyReadFailed,
			reason: "dpkg lists no file of apache2 in " + apacheReadyRoot + ", so the package's own state cannot be shown",
			who:    "the server's administrator",
			next:   "reinstall the package's files from Components (remove Apache in Components, then install it again)"}
	}
	return changed, nil
}

// apacheProtectedHardlinks is fs.protected_hardlinks (a test seam). It is
// read, never set (review 1, S5).
var apacheProtectedHardlinks = func() (string, error) {
	data, err := os.ReadFile("/proc/sys/fs/protected_hardlinks")
	return strings.TrimSpace(string(data)), err
}

// apacheHardlinksRefusal refuses readiness when the kernel lets a site's
// account hard-link a file it does not own: nosymfollow stops links that
// are symbolic, not hard links.
func apacheHardlinksRefusal(read func() (string, error)) error {
	value, err := read()
	if err == nil && value == "1" {
		return nil
	}
	if err != nil {
		value = "unreadable (" + err.Error() + ")"
	}
	return &apacheReadyRefusal{code: transport.ApacheReadyHardlinksUnprotected,
		reason: "fs.protected_hardlinks is " + value + ", not 1: a site's account could hard-link another account's file into its folder, " +
			"which Apache's protected view does not stop (it stops symbolic links only)",
		who:  "the server's administrator",
		next: "set fs.protected_hardlinks = 1 (the default of Debian and Ubuntu; look for a file in /etc/sysctl.d that sets it to 0), then repair Apache from Components"}
}
