package main

import (
	"errors"
	"fmt"
	"io/fs"
	"log"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/alicelik/celikpanel/internal/hostingpath"
	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/sitesandbox"
	"github.com/alicelik/celikpanel/internal/transport"
)

// A site account's sign-in sessions run within the site's limits (17
// December 2026; docs/SITE-SANDBOX.md section 9.6).
//
// An SSH or SFTP sign-in of a site account goes through sshd with UsePAM and
// pam_systemd: its processes live in user-<uid>.slice/session-<n>.scope
// below user.slice, not in the site's slice celiksite_<id>.slice. So that
// unit, systemd's own unit for the account's sessions, gets the SAME three
// limits as the site's slice (MemoryMax= with MemorySwapMax=0, TasksMax=,
// CPUQuota=) by a drop-in of CelikPanel's own,
// /etc/systemd/system/user-<uid>.slice.d/40-celikpanel-site-limits.conf. It
// is a budget of its own beside the site's slice: what the sessions use and
// what the site's programs use are not added together. Nothing is moved:
// no process is moved by the Agent, no command is forced, PAM is not
// changed. It is a native unit setting, so it keeps working with the panel
// stopped or removed (D-022); `systemctl cat user-<uid>.slice` shows it.
//
//   - Written for every site account whose site's limits the Agent receives
//     (the request's slice, the same condition under which the site's slice
//     file is written), on a host that can hold a site's limits: at a site's
//     creation, after each Panel start by the side doors step (so a server
//     updated from an earlier release gets it with no action of the owner),
//     and rewritten when the limits change (ApplySiteSlicesV1). An account
//     without the SSH right gets it too: its SFTP sessions land in the same
//     unit, and the right can be given later. The additional FTP/SFTP logins
//     have the site's uid, so their SFTP sessions are in the same unit.
//   - Removed when the uid is no longer a site account's (the site was
//     deleted), by DeleteSite and by every later pass.
//   - The owner's rights (D-031, as for the slice file and the service
//     manager's mask): another file in that folder is his and untouched;
//     CelikPanel's file changed by him is kept, said, and CelikPanel's text
//     waits beside it (.celikpanel-pending, which systemd does not load); his
//     removal of it stands and is said; a uid an administrator account
//     shares (sudo, admin, wheel) or root never gets one.
//   - On systemd 257 a reload does not apply a changed file to a slice that
//     is loaded (an open session), as for a site's slice (measured 17
//     December 2026 on Debian 13): the Agent then pushes the effective values
//     (pushSlicesToKernel), so an open session gets the new numbers without
//     being cut, and reads back what systemd applies; a mismatch is said in
//     the journal and in the step's answer.
//
// Sitenin hesabının SSH ve SFTP oturumları, sitenin diliminin yanında ayrı
// bir payda, sitenin aynı üç sınırıyla çalışır: user-<uid>.slice için
// CelikPanel'in kendi ek dosyası. Sahibin dosyası korunur, silmesi geçerli
// kalır; yöneticinin uid'ine asla yazılmaz.

const (
	siteSessionLimitsKind = "site_session_limits"
	// siteSessionLimitsName sorts after the distribution's 10-defaults.conf
	// (TasksMax=33%), so its numbers win; an owner's file that sorts later
	// wins over it (systemd reads the drop-ins of all folders by name). It
	// sorts before the 50-<Key>.conf files the owner's own `systemctl
	// set-property` writes (in /etc/systemd/system.control or
	// /run/systemd/system.control), so his setting decides, and the read
	// back says another drop-in decides (D-022; the 17 December 2026
	// review: "50-celikpanel-..." sorted after "50-MemoryMax.conf" and
	// silently won). Nothing was ever released under the earlier name.
	siteSessionLimitsName = "40-celikpanel-site-limits.conf"
)

var siteSessionLimitsMu sync.Mutex

// siteSessionSlice is systemd's unit of an account's sign-in sessions.
func siteSessionSlice(uid int) string { return "user-" + strconv.Itoa(uid) + ".slice" }

// siteSessionSliceUID reads the uid back from user-<uid>.slice.
func siteSessionSliceUID(name string) (int, bool) {
	rest, ok := strings.CutPrefix(name, "user-")
	if !ok {
		return 0, false
	}
	digits, ok := strings.CutSuffix(rest, ".slice")
	if !ok {
		return 0, false
	}
	uid, err := strconv.Atoi(digits)
	if err != nil || uid < 0 || strconv.Itoa(uid) != digits {
		return 0, false
	}
	return uid, true
}

// siteSessionLimitsPath is CelikPanel's drop-in for the uid.
func siteSessionLimitsPath(dir string, uid int) string {
	return filepath.Join(dir, siteSessionSlice(uid)+".d", siteSessionLimitsName)
}

// siteSessionLimitsPathUID reads the uid back from a drop-in's path.
func siteSessionLimitsPathUID(path string) (int, bool) {
	if filepath.Base(path) != siteSessionLimitsName {
		return 0, false
	}
	folder, ok := strings.CutSuffix(filepath.Base(filepath.Dir(path)), ".d")
	if !ok {
		return 0, false
	}
	return siteSessionSliceUID(folder)
}

// siteSessionLimitsText is the drop-in's text (CelikPanel's header is added
// when it is written). It names the uid and the site's number, never the
// account or the domain: every local account can read it.
func siteSessionLimitsText(uid int, path string, s *transport.SiteSlice) (string, error) {
	l := siteSliceLimits(s)
	if err := l.Validate(); err != nil {
		return "", err
	}
	if uid < 1000 || s.SiteID <= 0 {
		return "", errors.New("a site account's uid and its site's number are required")
	}
	unit := siteSessionSlice(uid)
	var b strings.Builder
	fmt.Fprintf(&b, "# The sign-in sessions of uid %d (the account of site %d), written by CelikPanel (docs/SITE-SANDBOX.md section 9.6).\n", uid, s.SiteID)
	b.WriteString("# Everything this account runs in an SSH or SFTP session (its shell, its commands, its SFTP server) may use\n")
	b.WriteString("# no more than the limits below together: at the memory limit the kernel stops one of its processes, at the\n")
	b.WriteString("# process limit no new process starts, and the processor limit slows it down. They are the site's limits,\n")
	fmt.Fprintf(&b, "# as a budget of its own beside the site's slice %s: the two are not added together.\n", sitesandbox.SliceName(s.SiteID))
	fmt.Fprintf(&b, "# It works without CelikPanel: systemctl cat %s\n", unit)
	fmt.Fprintf(&b, "# To remove it: rm %s && systemctl daemon-reload\n", path)
	b.WriteString("# Your own settings go in another file of this folder (one whose name sorts later wins); CelikPanel never\n")
	b.WriteString("# writes or removes it. An edit to this file is kept: CelikPanel then reports it and does not write it again.\n")
	b.WriteString("# Bu hesabin SSH ve SFTP oturumlari birlikte asagidaki sinirlari asamaz: sitenin sinirlari, dilimin yaninda ayri bir pay.\n")
	b.WriteString("[Slice]\n")
	fmt.Fprintf(&b, "MemoryMax=%dM\n", l.MemoryMB)
	b.WriteString("MemorySwapMax=0\n")
	fmt.Fprintf(&b, "TasksMax=%d\n", l.Tasks)
	fmt.Fprintf(&b, "CPUQuota=%d%%\n", l.CPUPercent)
	return b.String(), nil
}

// siteSessionTarget is one site account whose sessions get the limits.
type siteSessionTarget struct {
	uid     int
	account string
	slice   *transport.SiteSlice
}

// siteSessionAccounts reads the account list: the site accounts' uids that
// may carry the drop-in (keep: a home in the sites tree, uid 1000 or above,
// not shared with an administrator or root), and the passwd entries by name.
func siteSessionAccounts() (keep map[int]bool, admin map[int]bool, byName map[string]passwdEntry, err error) {
	entries, _, err := readPasswd(sideDoorsPasswd)
	if err != nil {
		return nil, nil, nil, err
	}
	groupText, _ := os.ReadFile(sideDoorsGroup)
	admins := administratorNames(string(groupText))
	keep, admin, byName = map[int]bool{}, map[int]bool{0: true}, map[string]passwdEntry{}
	for _, e := range entries {
		if admins[e.Name] {
			admin[e.UID] = true
		}
		if _, seen := byName[e.Name]; !seen {
			byName[e.Name] = e
		}
		if hostingpath.InSitesTree(e.Home) && e.UID >= 1000 {
			keep[e.UID] = true
		}
	}
	for uid := range admin {
		delete(keep, uid)
	}
	return keep, admin, byName, nil
}

// siteSessionAccountOf is the site account a slice's site has on this server:
// the account named from its domain (services.SiteUsername, as the Panel
// names it) whose home is that domain's site home. ok false: no such account
// (not made yet, or gone).
func siteSessionAccountOf(s *transport.SiteSlice, byName map[string]passwdEntry) (passwdEntry, bool) {
	home, err := hostingpath.SiteHome(strings.ToLower(strings.TrimSpace(s.Domain)))
	if err != nil {
		return passwdEntry{}, false
	}
	e, ok := byName[services.SiteUsername(strings.ToLower(strings.TrimSpace(s.Domain)))]
	if !ok || filepath.Clean(e.Home) != home || e.UID < 1000 {
		return passwdEntry{}, false
	}
	return e, true
}

// syncSiteSessionLimits writes the drop-in for the site of each slice given
// (its account found as siteSessionAccountOf says), and removes CelikPanel's
// drop-ins of uids that are no longer a site account's. With no slices it
// only removes (DeleteSite). It answers what it did; every line it says is
// also in the journal.
func syncSiteSessionLimits(slices []transport.SiteSlice) *transport.SideDoorsSessionLimits {
	out := &transport.SideDoorsSessionLimits{}
	if systemdUserMode {
		return out // a development Agent runs user units: no user slices
	}
	siteSessionLimitsMu.Lock()
	defer siteSessionLimitsMu.Unlock()
	dir, err := sandboxUnitDir()
	if err != nil {
		out.Detail = err.Error()
		return out
	}
	keep, admin, byName, err := siteSessionAccounts()
	if err != nil {
		out.Detail = "the account list could not be read: " + err.Error()
		log.Printf("session limits: %s", out.Detail)
		return out
	}
	ledger, err := loadSandboxLedger()
	if err != nil {
		out.Detail = err.Error() // nothing is written or removed on that reading
		log.Printf("session limits: %s", out.Detail)
		return out
	}
	reload := false
	var targets []siteSessionTarget
	if reason := siteSliceHostSupport(); reason != "" {
		// Nothing new is promised where the server cannot hold a site's
		// limits: the site limits' own notice covers it.
		out.Unsupported = reason
	} else {
		targets = siteSessionTargets(slices, byName, admin, out)
	}
	for _, t := range targets {
		if siteSessionWrite(dir, t, ledger, out) {
			reload = true
		}
	}
	// CelikPanel's files of uids that are no longer a site account's (a
	// deleted site; a uid an administrator now shares) go.
	var gone []string
	for path, entry := range ledger {
		if entry.Kind != siteSessionLimitsKind {
			continue
		}
		uid, ok := siteSessionLimitsPathUID(path)
		if ok && keep[uid] {
			continue
		}
		if removed, ok := siteSessionRemove(path, ledger[path].RenderSHA256, out); removed {
			reload = true
			if ok {
				gone = append(gone, siteSessionSlice(uid))
			}
		}
	}
	if !reload {
		return out
	}
	if err := sandboxDaemonReload(); err != nil {
		out.Detail = strings.TrimPrefix(out.Detail+"; "+err.Error(), "; ")
		log.Printf("session limits: %v", err)
		return out
	}
	siteSessionReadBack(targets, gone, out)
	return out
}

// siteSessionTargets finds the site account of each slice; an account an
// administrator shares is named and left out.
func siteSessionTargets(slices []transport.SiteSlice, byName map[string]passwdEntry, admin map[int]bool, out *transport.SideDoorsSessionLimits) []siteSessionTarget {
	sorted := append([]transport.SiteSlice(nil), slices...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].SiteID < sorted[j].SiteID })
	seen := map[int]int{}
	var targets []siteSessionTarget
	for i := range sorted {
		s := &sorted[i]
		if siteSliceFor(s, s.SiteID) == nil {
			continue // out of range: the site's slice is not written either
		}
		e, ok := siteSessionAccountOf(s, byName)
		if !ok {
			continue
		}
		if admin[e.UID] {
			out.Administrator = append(out.Administrator, e.Name)
			log.Printf("session limits: %s shares its uid %d with an administrator account; its sessions get no limits from CelikPanel", e.Name, e.UID)
			continue
		}
		if first, dup := seen[e.UID]; dup {
			log.Printf("session limits: sites %d and %d name the same account uid %d; the limits of site %d are kept", first, s.SiteID, e.UID, first)
			continue
		}
		seen[e.UID] = s.SiteID
		targets = append(targets, siteSessionTarget{uid: e.UID, account: e.Name, slice: s})
	}
	return targets
}

// siteSessionWrite applies one drop-in under the D-031 rule and records it;
// it reports whether a file was written (a reload is needed).
func siteSessionWrite(dir string, t siteSessionTarget, ledger map[string]sandboxLedgerEntry, out *transport.SideDoorsSessionLimits) bool {
	path := siteSessionLimitsPath(dir, t.uid)
	body, err := siteSessionLimitsText(t.uid, path, t.slice)
	if err != nil {
		out.Failed = append(out.Failed, t.account)
		out.Detail = err.Error()
		return false
	}
	recorded, wrote := ledger[path]
	trigger := transport.SiteFileTriggerChange
	if !wrote {
		// Never written by CelikPanel: an absent file is written. Once it
		// was, its absence is the owner's removal, which stands.
		trigger = transport.SiteFileTriggerCreate
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			out.Failed = append(out.Failed, t.account)
			out.Detail = err.Error()
			log.Printf("session limits: %s: %v", path, err)
			return false
		}
	}
	result, err := services.ApplyManagedSiteFile(services.ManagedSiteFile{
		Kind: siteSessionLimitsKind, Path: path, HeaderPrefix: services.ManagedHeaderPrefixHash, Body: body,
		Trigger: trigger, RecordedSHA256: recorded.RenderSHA256, IncludeDir: filepath.Dir(path),
	}, nil, nil)
	switch {
	case err != nil || result.Outcome == transport.SiteFileOutcomeFailed || result.Outcome == transport.SiteFileOutcomeRefused:
		out.Failed = append(out.Failed, t.account)
		out.Detail = strings.TrimSpace(fmt.Sprintf("%s: %s %s %s %v", path, result.Outcome, result.Reason, result.Detail, err))
		log.Printf("session limits: %s could not be written: %s", path, out.Detail)
		return false
	case result.Outcome == transport.SiteFileOutcomeMissing:
		out.Removed = append(out.Removed, t.account)
		log.Printf("session limits: %s was removed on this server and is not written again; the sessions of %s run without the site's limits", path, t.account)
		return false
	case result.Outcome == transport.SiteFileOutcomeKept:
		out.Owner = append(out.Owner, t.account)
		log.Printf("session limits: %s was changed on this server and is kept (%s); CelikPanel's text is in %s", path, result.State, result.PendingPath)
		return false
	}
	if recorded.RenderSHA256 != result.RenderSHA256 || recorded.Kind != siteSessionLimitsKind {
		ledger[path] = sandboxLedgerEntry{Kind: siteSessionLimitsKind, RenderSHA256: result.RenderSHA256}
		if err := setSandboxLedgerEntry(path, siteSessionLimitsKind, result.RenderSHA256); err != nil {
			log.Printf("session limits: record %s: %v", path, err)
		}
	}
	if result.Outcome == transport.SiteFileOutcomeUnchanged {
		out.Current++
		return false
	}
	out.Written++
	log.Printf("session limits: %s written (%d MB, %d processes, %d%% of a processor)", path, t.slice.MemoryMB, t.slice.Tasks, t.slice.CPUPercent)
	return true
}

// siteSessionRemove removes CelikPanel's unchanged drop-in of a uid that is
// no longer a site account's and forgets it. A file the owner changed is
// his now: kept, forgotten, said. ok is false when the path is not one of
// this kind's (it is only forgotten).
func siteSessionRemove(path, recorded string, out *transport.SideDoorsSessionLimits) (removed, ok bool) {
	forget := func() {
		if err := updateSandboxLedger(func(l map[string]sandboxLedgerEntry) bool {
			if _, ok := l[path]; !ok {
				return false
			}
			delete(l, path)
			return true
		}); err != nil {
			log.Printf("session limits: forget %s: %v", path, err)
		}
	}
	if _, isOurs := siteSessionLimitsPathUID(path); !isOurs {
		forget()
		return false, false
	}
	state, _, _ := services.InspectManagedSiteFile(services.ManagedSiteFile{Kind: siteSessionLimitsKind, Path: path,
		HeaderPrefix: services.ManagedHeaderPrefixHash, RecordedSHA256: recorded})
	switch state.State {
	case transport.SiteFileAbsent:
	case transport.SiteFileManagedUnchanged:
		if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
			log.Printf("session limits: remove %s: %v", path, err)
			return false, true
		}
		removed = true
		out.Gone++
	case transport.SiteFileUnreadable:
		log.Printf("session limits: %s could not be read; it is left as it is", path)
		return false, true
	default:
		log.Printf("session limits: %s was changed on this server; its uid is no longer a site account's, and the file is left as it is", path)
	}
	services.RemoveSiteFilePending(path)
	_ = os.Remove(filepath.Dir(path)) // only when empty: another file there is the owner's
	forget()
	return removed, true
}

// siteSessionReadBack makes the loaded session units hold what systemd
// applies now (the push), then compares what systemd applies with the
// file's numbers. A unit that is not loaded (no session open) takes the
// file at its next sign-in. Differs names the accounts with a mismatch.
func siteSessionReadBack(targets []siteSessionTarget, gone []string, out *transport.SideDoorsSessionLimits) {
	var names []string
	byName := map[string]siteSessionTarget{}
	for _, t := range targets {
		name := siteSessionSlice(t.uid)
		if info, err := os.Stat(sliceCgroupDir(name)); err == nil && info.IsDir() {
			names = append(names, name)
			byName[name] = t
		}
	}
	for _, name := range gone {
		if info, err := os.Stat(sliceCgroupDir(name)); err == nil && info.IsDir() {
			names = append(names, name)
		}
	}
	if len(names) == 0 {
		return
	}
	failed := pushSlicesToKernel(names)
	effective, err := readSiteSliceEffective(names)
	for _, name := range names {
		t, ours := byName[name]
		why := failed[name]
		if ours && why == "" {
			switch {
			case err != nil:
				why = "systemd could not be read: " + err.Error()
			case !siteSessionApplies(effective[name], t.slice):
				why = "systemd applies other limits than the file's (" + strings.TrimSpace(fmt.Sprintf("MemoryMax=%s TasksMax=%s CPUQuotaPerSecUSec=%s",
					effective[name]["MemoryMax"], effective[name]["TasksMax"], effective[name]["CPUQuotaPerSecUSec"])) + "); another drop-in of " + name + " decides (systemctl cat " + name + ")"
			}
		}
		if why == "" {
			continue
		}
		if ours {
			out.Differs = append(out.Differs, t.account)
		}
		out.Detail = strings.TrimPrefix(out.Detail+"; "+name+": "+why, "; ")
		log.Printf("session limits: %s: %s", name, why)
	}
}

// siteSessionApplies: systemd's effective values of the unit are the slice's
// numbers.
func siteSessionApplies(props map[string]string, s *transport.SiteSlice) bool {
	if props == nil {
		return false
	}
	usec, limited := systemdTimespanUSec(props["CPUQuotaPerSecUSec"])
	return systemdBytes(props["MemoryMax"]) == int64(s.MemoryMB)<<20 && systemdBytes(props["TasksMax"]) == int64(s.Tasks) &&
		limited && int64(math.Round(usec/1e4)) == int64(s.CPUPercent)
}
