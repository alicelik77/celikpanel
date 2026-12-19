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
	"strings"

	"github.com/alicelik/celikpanel/internal/hostingpath"
	"github.com/alicelik/celikpanel/internal/transport"
)

// Review 1, M1 (D-022): readiness never reconfigures an Apache CelikPanel
// did not set up. It may change the server in exactly two cases, decided
// before any change (apacheReadyAuthorityAt):
//
//   - apacheAuthorityFreshInstall: this very job installed the apache2
//     package (it was absent when the job's install step began: the install
//     step's evidence, apacheFreshInstallEvidence), and what is there is the
//     package's own state: every entry of mods-enabled, conf-enabled and
//     sites-enabled is the package's own link (apachePackageEnabled*, measured
//     on both systems) or one readiness itself makes, and every conffile of
//     the package in /etc/apache2 is as dpkg installed it. Anything else
//     (leftovers of an earlier Apache that was removed but not purged, an
//     owner's module or site) is a coded refusal naming them: nothing is
//     turned off and nothing is served.
//   - apacheAuthorityCelikPanel: CelikPanel's own earlier readiness is
//     provably there (zz-celikpanel.conf with CelikPanel's exact text and its
//     link). Readiness puts its own state back (a repair) and every change it
//     makes, the restart included, is reported in Changes.
//
// Anything else (an Apache that was on the server before) is
// transport.ApacheReadyNotTakenOver before anything is changed.
//
// Kurulumdan önce sunucuda olan bir Apache'ye dokunulmaz; yalnız bu işin
// kendi kurduğu paket ya da CelikPanel'in önceki hazırlığı değiştirilir.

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

// apacheFreshInstallDir holds the install step's evidence, one file per job
// (root only, beside the service mutation ledger; a test seam).
var apacheFreshInstallDir = filepath.Join(hostingpath.ServiceMutationStateRoot(), "apache-fresh-install")

func apacheFreshInstallPath(requestID string) string {
	return filepath.Join(apacheFreshInstallDir, sha256HexOf([]byte(requestID)))
}

func apacheFreshInstallText(requestID string) string {
	return "apache2 was not installed when this job's install step began\njob " + requestID + "\n"
}

// recordApacheFreshInstall is the install step's evidence: called before the
// package is installed, when it is absent. Earlier jobs' evidence goes (one
// Apache install runs at a time).
func recordApacheFreshInstall(requestID string) error {
	if strings.TrimSpace(requestID) == "" {
		return errors.New("an Apache install without a job cannot record that it installed Apache")
	}
	if err := os.MkdirAll(apacheFreshInstallDir, 0o700); err != nil {
		return err
	}
	if err := os.Chmod(apacheFreshInstallDir, 0o700); err != nil {
		return err
	}
	if entries, err := os.ReadDir(apacheFreshInstallDir); err == nil {
		for _, entry := range entries {
			_ = os.Remove(filepath.Join(apacheFreshInstallDir, entry.Name()))
		}
	}
	path := apacheFreshInstallPath(requestID)
	pending := path + ".pending"
	if err := os.WriteFile(pending, []byte(apacheFreshInstallText(requestID)), 0o600); err != nil {
		return err
	}
	return os.Rename(pending, path)
}

// apacheFreshInstallEvidence says whether this job's install step installed
// the package.
func apacheFreshInstallEvidence(requestID string) bool {
	if strings.TrimSpace(requestID) == "" {
		return false
	}
	data, err := os.ReadFile(apacheFreshInstallPath(requestID))
	return err == nil && string(data) == apacheFreshInstallText(requestID)
}

// forgetApacheFreshInstall removes the job's evidence once readiness used it.
func forgetApacheFreshInstall(requestID string) {
	_ = os.Remove(apacheFreshInstallPath(requestID))
	_ = os.Remove(apacheFreshInstallDir) // only when empty: nothing is left behind
}

// apacheReadyRefusal is a coded refusal of readiness before any change, in
// D-024's four parts.
type apacheReadyRefusal struct {
	code, reason, who, next string
}

func (e *apacheReadyRefusal) Error() string {
	return e.code + ": " + e.reason + "; nothing was changed. Who acts: " + e.who + ". Next: " + e.next
}

// apacheCelikPanelReadinessThere is CelikPanel's own earlier readiness as
// written: its configuration with the exact text and its link.
func apacheCelikPanelReadinessThere(root string) bool {
	data, err := os.ReadFile(filepath.Join(root, "conf-available", apacheReadyConfName))
	if err != nil || !bytes.Equal(data, []byte(apacheReadyConf)) {
		return false
	}
	target, err := os.Readlink(filepath.Join(root, "conf-enabled", apacheReadyConfName))
	return err == nil && target == "../conf-available/"+apacheReadyConfName
}

// apacheReadyAuthorityAt decides, by reads only, whether readiness may change
// this Apache (see above). freshInstall is the install step's evidence for
// this job.
func apacheReadyAuthorityAt(ctx context.Context, env apacheReadyEnv, run apacheReadyRunner, freshInstall bool) (apacheReadyAuthority, error) {
	if apacheCelikPanelReadinessThere(env.root) {
		return apacheAuthorityCelikPanel, nil
	}
	if !freshInstall {
		reason := "this Apache was on the server before CelikPanel's install of it began, and CelikPanel did not set it up"
		if _, err := os.Stat(filepath.Join(env.root, "conf-available", apacheReadyConfName)); err == nil {
			reason += " (" + filepath.Join(env.root, "conf-available", apacheReadyConfName) + " is not CelikPanel's text, or its link is not CelikPanel's)"
		}
		return apacheAuthorityNone, &apacheReadyRefusal{code: transport.ApacheReadyNotTakenOver,
			reason: reason + ": an Apache that was there before is not taken over, and it keeps serving as it does",
			who:    "the server's administrator",
			next: "keep this Apache as your own and serve CelikPanel's sites with Nginx; or, to let CelikPanel run Apache, " +
				"remove it (`apt-get purge apache2`, after saving anything of yours in /etc/apache2) and install Apache again from Components, " +
				"which then sets it up from the start"}
	}
	foreign, err := apacheNotThePackagesOwn(ctx, env.root, run)
	if err != nil {
		return apacheAuthorityNone, err
	}
	if len(foreign) > 0 {
		return apacheAuthorityNone, &apacheReadyRefusal{code: transport.ApacheReadyNotThePackagesState,
			reason: "Apache was installed by this job, but its configuration is not the package's own: " + strings.Join(foreign, "; ") +
				" (left from an earlier Apache that was removed without purging, or changed since); none of it was turned off or served by CelikPanel",
			who: "the server's administrator",
			next: "save anything of yours in /etc/apache2, then remove Apache in Components (which purges it) and install it again; " +
				"or remove the entries named here yourself and install Apache again from Components"}
	}
	return apacheAuthorityFreshInstall, nil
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
			return nil, fmt.Errorf("read %s: %w; nothing was changed", filepath.Join(root, dir), err)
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
		return nil, fmt.Errorf("the package's own files could not be read (%s): %w; nothing was changed", apacheReadyFirstLine(output), err)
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
		return nil, errors.New("dpkg lists no file of apache2 in " + apacheReadyRoot + "; nothing was changed")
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
		next: "set fs.protected_hardlinks = 1 (the default of Debian and Ubuntu; look for a file in /etc/sysctl.d that sets it to 0), then install or repair Apache from Components"}
}
