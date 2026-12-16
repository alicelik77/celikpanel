package main

// The site view for units written before R4b (16 December 2026).
//
// R4b gives every unit that runs a site's code the one hidden-paths list and
// the account's filtered /etc/passwd and /etc/group (sitesandbox.SiteViewForm).
// A unit made fresh for each run (a tool step, a build, an install) and a
// scheduled task (siteTaskRenderVersion 4) follow by themselves. The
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
//   - a restarted unit that is not running a few seconds later is named
//     (start_failed) at this and every later check until it runs, so it never
//     stays down silently; the Panel's Problems now line names it.
//
// Going back (D-025): an earlier release renders its own text for a unit at
// its next operation on it, and its own address block step leaves a unit in
// this form as it is (it changes only its one line). The filtered files stay
// in /etc/celikpanel-passwd, unused by its units' new text; a unit in this
// form keeps binding them until it is written again.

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
)

// siteViewRestartRecordPath keeps the units a restart of this step left not
// running, so they stay named until they run (beside the sandbox ledger).
func siteViewRestartRecordPath() string {
	return filepath.Join(filepath.Dir(sandboxLedgerPath), "site-view-not-running.json")
}

// Outcomes of one unit.
const (
	siteViewWritten = "written"
	siteViewAlready = "already"
	siteViewNamed   = "named"
)

// bringSiteViewToUnits is the step.
func bringSiteViewToUnits() *transport.SideDoorsSiteView {
	out := &transport.SideDoorsSiteView{CheckedAt: sideDoorsNow()}
	release, refusal := claimAddressBlockStep()
	if release == nil {
		out.Run = addressBlockClaimReason(refusal)
		log.Printf("site view: not tried now: %s", siteMoveRefusalText(refusal))
		return out
	}
	units, err := addressBlockUnits()
	if err != nil {
		out.Run = transport.AddressBlockFolderUnreadable
		log.Printf("site view: the unit folder could not be read: %v", err)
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
	var written []string
	for _, u := range units {
		if inMove[u.unit] {
			name(u.unit, transport.AddressBlockInMove)
			continue
		}
		outcome, reason := bringSiteView(u)
		switch outcome {
		case siteViewWritten:
			out.Written++
			written = append(written, u.unit)
		case siteViewAlready:
			out.Already++
		default:
			name(u.unit, reason)
		}
	}
	if len(written) > 0 {
		if err := siteSliceDaemonReload(); err != nil {
			out.ReloadFailed = boundedDetail(err.Error(), nil)
			log.Printf("site view: systemd did not read the changed unit files again: %v", err)
		}
	}
	release()
	notRunning := readSiteViewNotRunning()
	if out.ReloadFailed == "" {
		for _, unit := range written {
			if siteViewUnitActive(unit) {
				if _, err := appUnitSystemctl(systemctlArgs("try-restart", unit)...); err != nil {
					log.Printf("site view: %s did not restart with the view: %v", unit, err)
				}
				out.Restarted = append(out.Restarted, unit)
				notRunning[unit] = true
			}
		}
	}
	if len(out.Restarted) > 0 {
		siteViewSleep(siteViewSettle)
	}
	// A unit a restart of this step (now or at an earlier check) left not
	// running stays named until it runs.
	for _, unit := range sortedKeys(notRunning) {
		if siteViewUnitActive(unit) {
			delete(notRunning, unit)
			continue
		}
		name(unit, transport.SiteViewStartFailed)
		log.Printf("site view: %s was restarted with the view and is not running; systemctl status %s and journalctl -u %s say why", unit, unit, unit)
	}
	writeSiteViewNotRunning(notRunning)
	if out.Written > 0 || len(out.Units) > 0 || out.ReloadFailed != "" {
		log.Printf("site view: %d units given the view, %d already in it, %d restarted, %d named",
			out.Written, out.Already, len(out.Restarted), len(out.Units))
	}
	return out
}

// bringSiteView brings one unit to the view, or says why not. The file is
// replaced whole through the durable writer; just before the write it is
// read again and compared byte for byte with the text inspected under the
// lock (an owner's edit meanwhile is kept, D-022).
func bringSiteView(u addressBlockUnit) (outcome, reason string) {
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
	if err := writeUnitBytes(u.file, siteUnitSeal(u.unit, next), info.Mode().Perm()); err != nil {
		log.Printf("site view: %s could not be written; it is left as it was: %v", u.file, err)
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

// siteViewUnitActive: systemd says the unit runs (active or reloading).
func siteViewUnitActive(unit string) bool {
	raw, _ := appUnitSystemctl(systemctlArgs("show", unit, "--property=ActiveState")...)
	state := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(string(raw)), "ActiveState="))
	return state == "active" || state == "reloading"
}

func readSiteViewNotRunning() map[string]bool {
	out := map[string]bool{}
	raw, err := os.ReadFile(siteViewRestartRecordPath())
	if err != nil {
		return out
	}
	var units []string
	if json.Unmarshal(raw, &units) != nil {
		return out
	}
	for _, u := range units {
		if siteSliceUnitPattern.MatchString(u) || perSitePHPUnit(u) {
			out[u] = true
		}
	}
	return out
}

func writeSiteViewNotRunning(units map[string]bool) {
	path := siteViewRestartRecordPath()
	if len(units) == 0 {
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			log.Printf("site view: %s: %v", path, err)
		}
		return
	}
	raw, _ := json.Marshal(sortedKeys(units))
	if err := writePrivateFile(path, raw); err != nil {
		log.Printf("site view: the record of units not running could not be written: %v", err)
	}
}

func sortedKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
