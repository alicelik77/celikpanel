package main

// The site view for units written before R4b (16 December 2026).
//
// R4b gives every unit that runs a site's code the one hidden-paths list and
// the account's filtered /etc/passwd and /etc/group (sitesandbox.SiteViewForm).
// A unit made fresh for each run (a tool step, a build, an install) and a
// scheduled task (siteTaskRenderVersion 5) follow by themselves. R5a
// (17 December 2026): the same write gives a unit the line that refuses
// io_uring (sitesandbox.NoIOURingLine) right after the family's call deny
// line, also a unit that already had the view. The
// long-running units (programs, Python apps, service apps, Node.js sites, a
// site's own PHP service) are written again only by an operation on them, so
// this step, run with the address block part (after each Panel start, and by
// the Panel's hourly check while something is left to look at), brings them
// in place to this release's form:
//
//   - only CelikPanel's own unchanged unit (its seal verifies) of the current
//     sandbox generation, in a form an earlier release wrote; the new body is
//     sealed again and its ledger entry follows, as the address block step
//     does; a unit the owner changed, one without CelikPanel's header and one
//     of an earlier generation are named and left as they are;
//   - the account's filtered files are written first; where they cannot be,
//     the unit is left as it was and named (a unit that binds a missing file
//     would not start);
//   - each unit is changed under the lock every other change of it takes; the
//     move's claim keeps a move and the panel's update away meanwhile;
//   - then ONE daemon-reload, then each written unit that was running is
//     restarted ONCE (systemctl try-restart: a stopped program stays stopped),
//     since the view holds only from a unit's start. A unit is written once,
//     so it is restarted at most once by this step;
//   - the restart is owed before the write (the correction round, the
//     lifecycle review's 3): a running unit is recorded "owed" in
//     site-view-restarts.json beside the sandbox ledger before its file is
//     written, so an Agent stop between the write and the restart, or a
//     daemon-reload systemd refused, is finished by the next check (reload,
//     then the restart of what is still running and owed);
//   - a restarted unit stays in the record until a LATER check still sees it
//     running (the lifecycle review's 5): one still starting is looked at
//     again and not named; one that is not running (or died after the first
//     look) is named start_failed at each check until it runs, so it never
//     stays down silently; the Panel's Problems now line names it;
//   - an entry leaves the record when its unit's file is gone or systemd does
//     not know the unit, when an operation wrote the file again (its own flow
//     says whether it started), and when the unit was switched off since (an
//     operation's stop disables it) (the lifecycle review's 2).
//
// R4c (17 December 2026): the step first makes the roots below which sites'
// folders are bound mount points of their own, each shared in a peer group of
// its own (siteViewRootMounts), and the one hidden-paths list it writes names
// the sandbox helper's root, so a unit it restarts sees no other site's bind in
// its mount table, neither one made before its start nor one made after. Only alpha.170's lines and this
// release's line exist (the R4b forms of this branch were never published), so
// sitesandbox.earlierHiddenLines is unchanged.
//
// H1 (19 December 2026): the one list grew by Apache's and Exim's folders
// (/etc/apache2, /etc/httpd, /etc/exim4, /var/lib/exim4, /var/spool/exim4,
// /etc/exim, /etc/mail, /var/spool/exim). The lines published releases
// wrote are frozen text (sitesandbox.publishedHiddenLines: alpha.170's two and
// the one of beta.1 and beta.2), so a unit beta.1 or beta.2 wrote is
// recognised and given this release's line by this step, sealed again, and
// restarted once if it ran, exactly as alpha.170's units are; nothing else of
// the step changes.
//
// Going back (D-025): an earlier release renders its own text for a unit at
// its next operation on it, and its own address block step leaves a unit in
// this form as it is (it changes only its one line). The filtered files stay
// in /etc/celikpanel-passwd, unused by its units' new text; a unit in this
// form keeps binding them until it is written again.
//
// Going back to v0.1.0-beta.2 (or beta.1) after this step ran (H1 fix round,
// 19 December 2026): the units keep this release's wider line, under a valid
// seal, and stay protected until an operation writes them again. beta.2's own
// step recognises only its own line, so it names every site unit
// "unexpected_form" at each Panel start and every hour, and its Problems line
// (a warning for the administrator, group "failed") advises writing the
// program again from its page; that would bring the unit back to beta.2's
// narrower line. Nothing needs to be done: updating again clears the line
// (the units are then already in this release's form). Scheduled tasks are
// rendered back to beta.2's line by beta.2 (render version 5 is not 6). Such
// a return is always the owner's own: update.sh marks completion.pending
// before it starts the verified Agent and Panel (update.sh, "Completion is
// marked: a start failure is completed forward, not rolled back"), the
// candidate's start check before it (panel --check-startup-readiness) returns
// before the side doors start, and this step runs only from the side doors of
// a Panel started normally, about three minutes after its start; after
// completion.pending an update is completed forward, never rolled back
// automatically. From this release on, a newer release's line (this line
// with further paths after it) is left as it is (sitesandbox.SiteViewForm),
// so the next growth of the list does not repeat this on a return here.

import (
	"bytes"
	"encoding/json"
	"errors"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/alicelik/celikpanel/internal/fileaccess"
	"github.com/alicelik/celikpanel/internal/sandboxbind"
	"github.com/alicelik/celikpanel/internal/serviceapps"
	"github.com/alicelik/celikpanel/internal/sitesandbox"
	"github.com/alicelik/celikpanel/internal/transport"
)

var (
	// siteViewBeforeWrite runs between the step's reading of a file and its
	// check just before the write (a test seam: an owner's edit there).
	siteViewBeforeWrite = func(string) {}
	// siteViewAccountView writes the account's filtered files (a seam).
	siteViewAccountView = prepareSiteAccountView
	// siteViewSettle is how long the step waits after its restarts before it
	// asks systemd whether they run.
	siteViewSettle = 3 * time.Second
	// siteViewSleep waits (a seam).
	siteViewSleep = time.Sleep
	// siteViewWrite writes a unit file (a seam: a test looks at the record at
	// the moment of the write).
	siteViewWrite = writeUnitBytes
	// siteViewRoots are the roots below which sites' folders are bound (R4c):
	// the sandbox helper's, the logins' jails' and the file-access views'.
	siteViewRoots = func() []siteViewRoot {
		return []siteViewRoot{{Path: sitesandbox.MountRoot}, {Path: fileaccess.LoginJailRoot}, {Path: fileaccess.AccessRoot(), OnlyWhenUsed: true}}
	}
	// siteViewEnsureRoot makes one of them a mount point of its own in a
	// group of its own under its lock (a seam).
	siteViewEnsureRoot = sandboxbind.EnsureRootMount
	// siteViewRootInUse says whether the views' root is to be a mount point
	// of its own now (a seam): it lies on the owner's own file system and is
	// left an ordinary folder while no view is mounted below it and no
	// account's folder waits there for one (review B's S1).
	siteViewRootInUse = sandboxbind.RootWanted
	// fileAccessEnsureRoot makes the views' root a mount point of its own
	// before a view is mounted below it (file_access_view.go; a seam).
	fileAccessEnsureRoot = sandboxbind.EnsureRootMount
)

// siteViewRoot is one root of siteViewRoots. OnlyWhenUsed: the root lies on
// the owner's own file system (the views' root) and is made a mount point
// only when something is mounted below it or an account's folder waits there
// for its view (review B's S1).
type siteViewRoot struct {
	Path         string
	OnlyWhenUsed bool
}

// siteViewRootMounts (R4c, 17 December 2026) makes every root of
// siteViewRoots that exists a mount point of its own, shared in a peer group
// of its own, before the step restarts any unit (the views' root only when
// something is mounted below it): a running server updated from alpha.170 gets
// it here without a reboot (its binds are kept, at their paths, on the new
// layer), and each unit the step restarts then starts with the view that hides
// every other site's bind (sitesandbox.SiteHiddenPaths names MountRoot). The
// helper does the same before each bind, so a server without CelikPanel keeps
// it (D-022). The roots that could not be made so, or below which binds stay
// hidden, are returned; the Panel's Problems now line names them (sites run as
// before).
func siteViewRootMounts() []string {
	var open []string
	for _, r := range siteViewRoots() {
		root := r.Path
		if fi, err := os.Lstat(root); err != nil || !fi.IsDir() {
			continue // nothing is bound below a root that does not exist
		}
		if r.OnlyWhenUsed && !siteViewRootInUse(root) {
			continue // no view: the owner's folder stays an ordinary folder
		}
		step, err := siteViewEnsureRoot(root)
		if err != nil {
			log.Printf("site view: %s could not be made a mount point of its own, or binds stay hidden below it, so what is bound below it can show by name in other site units' mount tables; sites run as before: %v", root, err)
			open = append(open, root)
			continue
		}
		if step != sandboxbind.RootInOwnGroup {
			log.Printf("site view: %s: %s", root, step)
		}
	}
	return open
}

// siteViewRestartRecordPath keeps the units this step owes a restart, has
// restarted and not yet seen running at a later check, or left not running
// (beside the sandbox ledger).
func siteViewRestartRecordPath() string {
	return filepath.Join(filepath.Dir(sandboxLedgerPath), "site-view-restarts.json")
}

// States of a unit in the record.
const (
	// siteViewOwed: written while it ran; restarted at this or the next check.
	siteViewOwed = "owed"
	// siteViewRestarted: restarted; a later check that sees it running clears it.
	siteViewRestarted = "restarted"
	// siteViewNotRunning: restarted and not running; named until it runs.
	siteViewNotRunning = "not_running"
)

// siteViewEntry is one unit in the record: its state, the digest of the file
// this step wrote (another text means an operation wrote it again) and its
// UnitFileState when it was written (a unit switched off since was stopped
// on purpose).
type siteViewEntry struct {
	State     string `json:"state"`
	File      string `json:"file_sha256,omitempty"`
	FileState string `json:"unit_file_state,omitempty"`
}

// Outcomes of one unit.
const (
	siteViewWritten = "written"
	siteViewAlready = "already"
	siteViewNamed   = "named"
)

// bringSiteViewToUnits is the step.
func bringSiteViewToUnits() *transport.SideDoorsSiteView {
	// R7 (site_account_view_repair.go): a running unit whose account files
	// were detached by a replaced /etc/passwd or /etc/group gets them back
	// first. One that cannot, for a reason the next pass cannot cure, is owed
	// a restart in the background after the pass (S1): it waits for this
	// step's lock on the record, then records it owed and asks systemd for
	// the restart without waiting for it; this step's next check sees it.
	repairAccountViews("site view step")
	siteViewRecordMu.Lock()
	defer siteViewRecordMu.Unlock()
	out := &transport.SideDoorsSiteView{CheckedAt: sideDoorsNow()}
	out.MountTable = siteViewRootMounts()
	// R7 second fix round: what the account-file repair has to say, in every
	// answer of the step (also one that stops early): units whose repair
	// failed for longer than a window (L7), and the net's finding (B2.3).
	for _, unit := range accountViewFailingUnits() {
		out.Units = append(out.Units, transport.SideDoorsAddressBlockUnit{Unit: unit, Reason: transport.SiteViewAccountViewRepairFailed})
	}
	out.ServerAccountFiles = accountViewOffReport()
	release, refusal := claimAddressBlockStep()
	if release == nil {
		out.Run = addressBlockClaimReason(refusal)
		log.Printf("site view: not tried now: %s", siteMoveRefusalText(refusal))
		return out
	}
	units, err := addressBlockUnits()
	listed := err == nil
	if err != nil {
		out.Run = transport.AddressBlockFolderUnreadable
		log.Printf("site view: the unit folder could not be read: %v", err)
	}
	files := map[string]string{}
	for _, u := range units {
		files[u.unit] = u.file
	}
	inMove := map[string]bool{}
	if journal, err := readSiteMoveJournal(); err == nil {
		for _, u := range journal.Units {
			inMove[u.Unit] = true
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		release()
		out.Run = transport.AddressBlockJournalUnreadable
		log.Printf("site view: not tried now: the record of an earlier move into a site's limits could not be read: %v", err)
		return out
	}
	name := func(unit, reason string) {
		out.Units = append(out.Units, transport.SideDoorsAddressBlockUnit{Unit: unit, Reason: reason})
	}
	record := readSiteViewRecord()
	for _, u := range units {
		if inMove[u.unit] {
			name(u.unit, transport.AddressBlockInMove)
			continue
		}
		outcome, reason := bringSiteView(u, record)
		switch outcome {
		case siteViewWritten:
			out.Written++
		case siteViewAlready:
			out.Already++
		default:
			name(u.unit, reason)
		}
	}
	owed := false
	for _, entry := range record {
		owed = owed || entry.State == siteViewOwed
	}
	if out.Written > 0 || owed {
		if err := siteSliceDaemonReload(); err != nil {
			out.ReloadFailed = boundedDetail(err.Error(), nil)
			log.Printf("site view: systemd did not read the changed unit files again: %v", err)
		}
	}
	release()
	// The record: entries that are no longer this step's to follow leave it;
	// what is owed is restarted (once systemd read the files again).
	restartedNow := map[string]bool{}
	for _, unit := range sortedRecordUnits(record) {
		entry := record[unit]
		st := siteViewStatus(unit)
		switch {
		case listed && files[unit] == "", st.Load == "not-found":
			delete(record, unit)
			continue
		case entry.File != "" && files[unit] != "" && siteViewFileDigest(files[unit]) != entry.File:
			log.Printf("site view: %s was written again by an operation; its own step says whether it runs", unit)
			delete(record, unit)
			continue
		case entry.FileState != "disabled" && st.FileState == "disabled":
			delete(record, unit)
			continue
		}
		if entry.State != siteViewOwed {
			continue
		}
		if out.ReloadFailed != "" {
			out.Pending = append(out.Pending, unit)
			continue
		}
		if !siteViewRunning(st.Active) {
			// Stopped meanwhile: it gets the view at its next start.
			delete(record, unit)
			continue
		}
		if _, err := appUnitSystemctl(systemctlArgs("try-restart", unit)...); err != nil {
			log.Printf("site view: %s did not restart with the view: %v", unit, err)
		}
		out.Restarted = append(out.Restarted, unit)
		restartedNow[unit] = true
		entry.State = siteViewRestarted
		record[unit] = entry
	}
	writeSiteViewRecord(record)
	if len(restartedNow) > 0 {
		siteViewSleep(siteViewSettle)
	}
	// A restarted unit is looked at: one restarted now that runs, and one
	// still starting, wait for a later check; one restarted earlier that runs
	// leaves the record; one not running is named until it runs.
	for _, unit := range sortedRecordUnits(record) {
		entry := record[unit]
		if entry.State == siteViewOwed {
			continue
		}
		active := siteViewStatus(unit).Active
		switch {
		case siteViewRunning(active) && active != "activating" && !restartedNow[unit]:
			delete(record, unit)
		case siteViewRunning(active):
			entry.State = siteViewRestarted
			record[unit] = entry
			out.Pending = append(out.Pending, unit)
		default:
			entry.State = siteViewNotRunning
			record[unit] = entry
			name(unit, transport.SiteViewStartFailed)
			log.Printf("site view: %s was restarted with the view and is not running; systemctl status %s and journalctl -u %s say why", unit, unit, unit)
		}
	}
	writeSiteViewRecord(record)
	if out.Written > 0 || len(out.Units) > 0 || out.ReloadFailed != "" || len(out.Restarted) > 0 || len(out.MountTable) > 0 {
		log.Printf("site view: %d units given the view, %d already in it, %d restarted, %d to look at again, %d named, %d roots not in a group of their own",
			out.Written, out.Already, len(out.Restarted), len(out.Pending), len(out.Units), len(out.MountTable))
	}
	return out
}

// bringSiteView brings one unit to the view, or says why not. The file is
// replaced whole through the durable writer; just before the write it is
// read again and compared byte for byte with the text inspected under the
// lock (an owner's edit meanwhile is kept, D-022).
func bringSiteView(u addressBlockUnit, record map[string]siteViewEntry) (outcome, reason string) {
	if u.lock == nil {
		return siteViewNamed, transport.AddressBlockUnexpectedForm
	}
	if !tryLockWithin(u.lock, addressBlockLockWait) {
		log.Printf("site view: %s: an operation on this program or site was running; the next check tries again", u.unit)
		return siteViewNamed, transport.AddressBlockBusy
	}
	defer u.lock.Unlock()
	info, err := os.Lstat(u.file)
	if err != nil {
		log.Printf("site view: %s could not be read: %v", u.file, err)
		return siteViewNamed, transport.AddressBlockReadFailed
	}
	if !info.Mode().IsRegular() || info.Size() > addressBlockUnitReadCap {
		return siteViewNamed, transport.SiteViewOwnerChanged
	}
	raw, err := os.ReadFile(u.file)
	if err != nil {
		log.Printf("site view: %s could not be read: %v", u.file, err)
		return siteViewNamed, transport.AddressBlockReadFailed
	}
	text := string(raw)
	body, ours := siteUnitSealedBody(u.unit, text)
	if !ours {
		if !siteUnitHasHeader(u.unit, text) {
			return siteViewNamed, transport.AddressBlockNoHeader
		}
		return siteViewNamed, transport.SiteViewOwnerChanged
	}
	if serviceapps.UnitGeneration(text) < sitesandbox.Generation {
		return siteViewNamed, transport.AddressBlockOlder
	}
	next, changed, err := sitesandbox.SiteViewForm(body)
	if err != nil {
		log.Printf("site view: %s: %v; it is left as it is", u.file, err)
		return siteViewNamed, transport.AddressBlockUnexpectedForm
	}
	account, _ := sitesandbox.SiteViewAccount(body)
	// The files are written (or confirmed) also for a unit already in the
	// form: its next start needs them.
	if err := siteViewAccountView(account); err != nil {
		log.Printf("site view: the filtered account files of %s could not be written; %s is left as it was: %v", account, u.unit, err)
		return siteViewNamed, transport.SiteViewAccountViewFailed
	}
	if !changed {
		return siteViewAlready, ""
	}
	siteViewBeforeWrite(u.file)
	if again, err := os.ReadFile(u.file); err != nil {
		log.Printf("site view: %s could not be read again before the write: %v", u.file, err)
		return siteViewNamed, transport.AddressBlockReadFailed
	} else if !bytes.Equal(again, raw) {
		log.Printf("site view: %s changed on the server while the step read it; it is left as it is", u.file)
		return siteViewNamed, transport.SiteViewOwnerChanged
	}
	sealed := siteUnitSeal(u.unit, next)
	// A running unit's restart is owed before its file changes (the record is
	// written first): an Agent stop right after the write leaves it owed, and
	// the next check restarts it.
	if st := siteViewStatus(u.unit); siteViewRunning(st.Active) {
		record[u.unit] = siteViewEntry{State: siteViewOwed, File: sha256Text(sealed), FileState: st.FileState}
		if err := writeSiteViewRecordErr(record); err != nil {
			delete(record, u.unit)
			log.Printf("site view: the restart %s will need could not be recorded, so it is left as it was: %v", u.unit, err)
			return siteViewNamed, transport.AddressBlockWriteFailed
		}
	}
	if err := siteViewWrite(u.file, sealed, info.Mode().Perm()); err != nil {
		log.Printf("site view: %s could not be written; it is left as it was: %v", u.file, err)
		if _, ok := record[u.unit]; ok {
			delete(record, u.unit)
			writeSiteViewRecord(record)
		}
		return siteViewNamed, transport.AddressBlockWriteFailed
	}
	if err := updateSandboxLedger(func(l map[string]sandboxLedgerEntry) bool {
		entry, ok := l[u.file]
		if !ok {
			return false
		}
		entry.RenderSHA256, entry.WrittenAt = sha256Text(next), time.Now().UTC().Format(time.RFC3339)
		l[u.file] = entry
		return true
	}); err != nil {
		log.Printf("site view: the record of %s: %v", u.file, err)
	}
	return siteViewWritten, ""
}

// siteUnitFileCarriesAccountView says whether a unit file binds its
// account's filtered account files (the line this release writes); known is
// false when the file cannot be read as a unit of one account. A reader that
// proves a running unit uses it so a file of the earlier form is not proven
// against a line it does not carry (sitesandbox.Caps.UnitWithoutAccountView).
func siteUnitFileCarriesAccountView(path string) (carries, known bool) {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > addressBlockUnitReadCap {
		return false, false
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return false, false
	}
	account, err := sitesandbox.SiteViewAccount(string(raw))
	if err != nil {
		return false, false
	}
	view := sitesandbox.AccountViewLine(account)
	for _, line := range strings.Split(string(raw), "\n") {
		if strings.TrimRight(line, "\r") == view {
			return true, true
		}
	}
	return false, true
}

// siteViewUnitStatus is what systemd says of a unit.
type siteViewUnitStatus struct {
	Active, Load, FileState string
}

// siteViewStatus reads a unit's ActiveState, LoadState and UnitFileState.
func siteViewStatus(unit string) siteViewUnitStatus {
	raw, _ := appUnitSystemctl(systemctlArgs("show", unit, "--property=ActiveState,LoadState,UnitFileState")...)
	var st siteViewUnitStatus
	for _, line := range strings.Split(string(raw), "\n") {
		key, value, _ := strings.Cut(strings.TrimSpace(line), "=")
		switch key {
		case "ActiveState":
			st.Active = value
		case "LoadState":
			st.Load = value
		case "UnitFileState":
			st.FileState = value
		}
	}
	return st
}

// siteViewRunning: the unit runs or is starting (active, reloading,
// activating; a unit waiting to be started again after a crash is
// "activating" too, until its start limit stops it).
func siteViewRunning(active string) bool {
	return active == "active" || active == "reloading" || active == "activating"
}

// siteViewFileDigest is the digest of a unit file as it is now ("" when it
// cannot be read).
func siteViewFileDigest(path string) string {
	raw, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return sha256Text(string(raw))
}

func readSiteViewRecord() map[string]siteViewEntry {
	out := map[string]siteViewEntry{}
	raw, err := os.ReadFile(siteViewRestartRecordPath())
	if err != nil {
		return out
	}
	var all map[string]siteViewEntry
	if json.Unmarshal(raw, &all) != nil {
		return out
	}
	for unit, entry := range all {
		if siteSliceUnitPattern.MatchString(unit) || perSitePHPUnit(unit) {
			out[unit] = entry
		}
	}
	return out
}

// writeSiteViewRecordErr writes the record (removes it when empty).
func writeSiteViewRecordErr(record map[string]siteViewEntry) error {
	path := siteViewRestartRecordPath()
	if len(record) == 0 {
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return nil
	}
	raw, err := json.Marshal(record)
	if err != nil {
		return err
	}
	return writePrivateFile(path, raw)
}

func writeSiteViewRecord(record map[string]siteViewEntry) {
	if err := writeSiteViewRecordErr(record); err != nil {
		log.Printf("site view: the record of the units it restarts could not be written: %v", err)
	}
}

func sortedRecordUnits(record map[string]siteViewEntry) []string {
	out := make([]string, 0, len(record))
	for unit := range record {
		out = append(out, unit)
	}
	sort.Strings(out)
	return out
}
