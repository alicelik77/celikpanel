package main

// The filtered account files of the site accounts (R4b, 16 December 2026;
// design addendum §6.2, internal/sitesandbox AccountViewLine).
//
// Every unit that runs a site's code (its programs, Python and service apps,
// Node.js site, own PHP service, tool steps, install and build steps and its
// scheduled tasks) binds two files of root's over /etc/passwd and /etc/group:
// a copy holding the system's accounts and groups (an id below the system's
// UID_MIN or GID_MIN of /etc/login.defs, and "nobody") and the site's own
// account and group, and nothing of any other customer. A member list of a
// kept group is cut down to the accounts kept: the group of every site account
// (celikpanel-site, a system group) names no other site. So `getent passwd`,
// `id another_site`, `ls -l` on a shared folder or /etc/group show no other
// customer's account from a site; an owner that is not in the copy shows as a
// number.
//
// Root writes them: in /etc/celikpanel-passwd/<account>/ (the folder and its
// parent root's own, 0700, so no account lists the names), each file 0644
// root:root as /etc/passwd itself, written to a temporary name and renamed
// over the old one only when its content changed. When:
//   - before any unit that binds them is rendered (sitesandbox.PrepareAccountView,
//     set in main): a write that fails refuses that unit with a plain reason;
//   - when the Agent creates a site's account (its own files) or deletes one
//     (its folder goes);
//   - at every start of the Agent (refreshSiteAccountViews): each kept folder
//     rewritten from today's /etc/passwd and /etc/group, a folder of an account
//     that is gone removed.
// Another account's creation or deletion changes no other site's files: they
// hold only the system's accounts and their own.
//
// A unit that runs binds the file it found at its start. A bind of one file
// sits on that file, so a rename over /etc/passwd or /etc/group (useradd,
// userdel, usermod, groupadd, chsh, a package that adds a system account, the
// Agent's own account creation) takes it away in every running unit, and the
// unit would read the real file again. R7 (site_account_view_repair.go) binds
// it again inside each running unit's own mount namespace, read-only, and reads
// the mount back: at once after the Agent's own commands that replace the
// files, when the watch on /etc sees them replaced by anyone, and at the
// Agent's start and every ten minutes as a backstop. A repair binds today's
// view file, so a rewrite reaches a running unit with it. Between the rename
// and the repair (tens of milliseconds when the watch sees it, measured in
// docs/SITE-SANDBOX.md §2.4) a unit reads the real file. Going back (D-025): a
// release before R4b neither reads nor removes the folder; its units bind
// nothing from it.

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"github.com/alicelik/celikpanel/internal/fileaccess"
	"github.com/alicelik/celikpanel/internal/hostingpath"
	"github.com/alicelik/celikpanel/internal/sitesandbox"
)

// Seams for the tests: where the files are written and read from.
var (
	accountViewRoot      = sitesandbox.AccountViewRoot
	accountViewPasswdSrc = "/etc/passwd"
	accountViewGroupSrc  = "/etc/group"
	accountViewLoginDefs = "/etc/login.defs"
	// accountViewChown gives a written file and folder to root (0:0); a seam so
	// that component tests, which do not run as root everywhere, can check the
	// call instead.
	accountViewChown = os.Chown
)

var accountViewMu sync.Mutex

var accountViewNamePattern = regexp.MustCompile(`^[a-z_][a-z0-9_-]{0,31}$`)

// prepareSiteAccountView writes (or confirms) the filtered files of one site
// account. It is the function sitesandbox.PrepareAccountView calls.
func prepareSiteAccountView(account string) error {
	accountViewMu.Lock()
	defer accountViewMu.Unlock()
	return writeSiteAccountViewLocked(account)
}

func writeSiteAccountViewLocked(account string) error {
	if !accountViewNamePattern.MatchString(account) || account == "root" {
		return fmt.Errorf("%q is not a site account", account)
	}
	passwd, err := os.ReadFile(accountViewPasswdSrc)
	if err != nil {
		return fmt.Errorf("read %s: %w", accountViewPasswdSrc, err)
	}
	group, err := os.ReadFile(accountViewGroupSrc)
	if err != nil {
		return fmt.Errorf("read %s: %w", accountViewGroupSrc, err)
	}
	uidMin, gidMin := readLoginDefsMinimums(accountViewLoginDefs)
	fp, fg, own := filterAccountView(passwd, group, account, uidMin, gidMin)
	if !own {
		return fmt.Errorf("%s: %w", account, errAccountViewNoOwnLine)
	}
	if err := ensureAccountViewFolder(accountViewRoot); err != nil {
		return err
	}
	dir := filepath.Join(accountViewRoot, account)
	if err := ensureAccountViewFolder(dir); err != nil {
		return err
	}
	if err := writeAccountViewFile(filepath.Join(dir, "passwd"), fp); err != nil {
		return err
	}
	return writeAccountViewFile(filepath.Join(dir, "group"), fg)
}

// removeSiteAccountView removes a deleted account's folder.
func removeSiteAccountView(account string) error {
	if !accountViewNamePattern.MatchString(account) || account == "root" {
		return fmt.Errorf("%q is not a site account", account)
	}
	accountViewMu.Lock()
	defer accountViewMu.Unlock()
	if err := os.RemoveAll(filepath.Join(accountViewRoot, account)); err != nil {
		return fmt.Errorf("remove the filtered account files of %s: %w", account, err)
	}
	return nil
}

// refreshSiteAccountViews runs at the Agent's start: every folder of an
// account that still exists is written again from today's files, the folder of
// an account that is gone is removed. It answers how many were written and
// removed; a folder that fails is logged and the others go on.
func refreshSiteAccountViews() (written, removed int, err error) {
	accountViewMu.Lock()
	defer accountViewMu.Unlock()
	entries, rerr := os.ReadDir(accountViewRoot)
	if errors.Is(rerr, os.ErrNotExist) {
		return 0, 0, nil
	}
	if rerr != nil {
		return 0, 0, rerr
	}
	passwd, perr := os.ReadFile(accountViewPasswdSrc)
	if perr != nil {
		return 0, 0, perr
	}
	present := map[string]bool{}
	for _, f := range accountLines(passwd) {
		present[f[0]] = true
	}
	var errs []error
	for _, entry := range entries {
		name := entry.Name()
		path := filepath.Join(accountViewRoot, name)
		if !accountViewNamePattern.MatchString(name) || name == "root" || !present[name] {
			if err := os.RemoveAll(path); err != nil {
				errs = append(errs, err)
				continue
			}
			removed++
			continue
		}
		if err := writeSiteAccountViewLocked(name); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", name, err))
			continue
		}
		written++
	}
	return written, removed, errors.Join(errs...)
}

// startSiteAccountViews is the start's call: logged, never fatal (a unit that
// needs a folder that could not be written refuses plainly when it is rendered).
func startSiteAccountViews() {
	written, removed, err := refreshSiteAccountViews()
	if err != nil {
		log.Printf("site account views: %d written, %d removed; not all could be written: %v", written, removed, err)
		return
	}
	if written+removed > 0 {
		log.Printf("site account views: %d written, %d removed", written, removed)
	}
}

func ensureAccountViewFolder(dir string) error {
	info, err := os.Lstat(dir)
	switch {
	case errors.Is(err, os.ErrNotExist):
		if err := os.Mkdir(dir, 0o700); err != nil && !errors.Is(err, os.ErrExist) {
			return fmt.Errorf("make %s: %w", dir, err)
		}
		info, err = os.Lstat(dir)
		if err != nil {
			return err
		}
	case err != nil:
		return fmt.Errorf("read %s: %w", dir, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("%s is not a folder", dir)
	}
	if err := accountViewChown(dir, 0, 0); err != nil {
		return fmt.Errorf("give %s to root: %w", dir, err)
	}
	if info.Mode().Perm() != 0o700 {
		if err := os.Chmod(dir, 0o700); err != nil {
			return fmt.Errorf("close %s: %w", dir, err)
		}
	}
	return nil
}

func writeAccountViewFile(path string, content []byte) error {
	if old, err := os.ReadFile(path); err == nil && bytes.Equal(old, content) {
		if info, err := os.Lstat(path); err == nil && info.Mode().IsRegular() && info.Mode().Perm() == 0o644 {
			return accountViewChown(path, 0, 0)
		}
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".new-")
	if err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	name := tmp.Name()
	defer os.Remove(name)
	if _, err := tmp.Write(content); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write %s: %w", path, err)
	}
	if err := tmp.Chmod(0o644); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write %s: %w", path, err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write %s: %w", path, err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	if err := accountViewChown(name, 0, 0); err != nil {
		return fmt.Errorf("give %s to root: %w", path, err)
	}
	if err := os.Rename(name, path); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}

// readLoginDefsMinimums reads UID_MIN and GID_MIN (1000 when unset or unread,
// the value of every supported system).
func readLoginDefsMinimums(path string) (uidMin, gidMin int) {
	uidMin, gidMin = 1000, 1000
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	scanner := bufio.NewScanner(bytes.NewReader(data))
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 2 || strings.HasPrefix(fields[0], "#") {
			continue
		}
		n, err := strconv.Atoi(fields[1])
		if err != nil || n < 1 {
			continue
		}
		switch fields[0] {
		case "UID_MIN":
			uidMin = n
		case "GID_MIN":
			gidMin = n
		}
	}
	return
}

// accountLines are the well-formed lines of a passwd or group file, split at
// ":" (NIS "+" and "-" lines and comments are left out).
func accountLines(data []byte) [][]string {
	var out [][]string
	for _, line := range strings.Split(string(data), "\n") {
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "+") || strings.HasPrefix(line, "-") {
			continue
		}
		out = append(out, strings.Split(line, ":"))
	}
	return out
}

// nobodyID is the overflow account and group every system has.
const nobodyID = 65534

// accountViewSitesRoots are the folders a site account's home lies under (the
// sites' homes and the file-access views' roots); accountViewSiteGroup is the
// group every site account is a member of. A seam for the tests.
var (
	accountViewSitesRoots = []string{hostingpath.SitesRoot(), fileaccess.AccessRoot()}
	accountViewSiteGroup  = fileaccess.SiteGroup
)

// errAccountViewNoOwnLine: the account has no line in /etc/passwd (an account
// from another source of accounts): its units would run nameless, so no file
// is written and the unit is refused plainly.
var errAccountViewNoOwnLine = errors.New("the account has no line in /etc/passwd")

// filterAccountView is the pure filter: the system's accounts (uid below
// uidMin, or nobody) and the site's own account; the system's groups (gid
// below gidMin, or nogroup), the account's own primary group and any group
// that names it, with every member list cut down to the accounts kept.
//
// R4b correction round (the security review's S5): whatever its id, an
// account other than the site's own is left out when it is a site's (a member
// of the sites' group, by its primary group or the group's list, or its home
// under the sites' or the access views' root), and so is a group of the same
// name as an account left out: a customer's account made below UID_MIN (by
// hand, an import, a changed login.defs) or its group below GID_MIN is not
// kept as a "system" one. ownFound is false when the account itself has no
// line.
func filterAccountView(passwd, group []byte, account string, uidMin, gidMin int) (fp, fg []byte, ownFound bool) {
	groups := accountLines(group)
	siteGID, siteMembers := -1, map[string]bool{}
	for _, f := range groups {
		if len(f) == 4 && f[0] == accountViewSiteGroup {
			if gid, err := strconv.Atoi(f[2]); err == nil {
				siteGID = gid
			}
			for _, m := range strings.Split(f[3], ",") {
				if m != "" {
					siteMembers[m] = true
				}
			}
		}
	}
	siteAccount := func(name string, gid int, home string) bool {
		if siteMembers[name] || (siteGID >= 0 && gid == siteGID) {
			return true
		}
		for _, root := range accountViewSitesRoots {
			if root != "" && (home == root || strings.HasPrefix(home, strings.TrimSuffix(root, "/")+"/")) {
				return true
			}
		}
		return false
	}
	kept, dropped := map[string]bool{}, map[string]bool{}
	ownGID := -1
	var p bytes.Buffer
	for _, f := range accountLines(passwd) {
		if len(f) != 7 {
			continue
		}
		uid, err1 := strconv.Atoi(f[2])
		gid, err2 := strconv.Atoi(f[3])
		if err1 != nil || err2 != nil {
			continue
		}
		own := f[0] == account
		if !own && ((uid >= uidMin && uid != nobodyID) || siteAccount(f[0], gid, f[5])) {
			dropped[f[0]] = true
			continue
		}
		if own {
			ownGID = gid
			ownFound = true
		}
		kept[f[0]] = true
		p.WriteString(strings.Join(f, ":") + "\n")
	}
	var g bytes.Buffer
	for _, f := range groups {
		if len(f) != 4 {
			continue
		}
		gid, err := strconv.Atoi(f[2])
		if err != nil {
			continue
		}
		var members []string
		named := false
		for _, m := range strings.Split(f[3], ",") {
			if m == "" {
				continue
			}
			if m == account {
				named = true
			}
			if kept[m] {
				members = append(members, m)
			}
		}
		if gid != ownGID && !named && (dropped[f[0]] || (gid >= gidMin && gid != nobodyID)) {
			continue
		}
		g.WriteString(f[0] + ":" + f[1] + ":" + f[2] + ":" + strings.Join(members, ",") + "\n")
	}
	return p.Bytes(), g.Bytes(), ownFound
}
