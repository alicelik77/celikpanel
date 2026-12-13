package main

import (
	"bytes"
	"errors"
	"log"
	"net/netip"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/alicelik/celikpanel/internal/serviceapps"
	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/sitecron"
	"github.com/alicelik/celikpanel/internal/sitesandbox"
	"github.com/alicelik/celikpanel/internal/transport"
)

// The address block for units written before it (10 Dec 2026). Until this
// release a site unit carried IPAddressDeny= (sitesandbox.AddressBlockLine)
// only where systemd was built with its BPF framework, so on Ubuntu 22.04 and
// 24.04 and on Debian 12 no unit had it. The line needs only the unified
// cgroup hierarchy; it is written only where no name server /etc/resolv.conf
// names lies inside the refused addresses (11 Dec 2026: the line has no port
// and would stop the programs' name lookups). sitesandbox.Caps.
// AddressBlockEnforced decides both. A unit made fresh for each run (a tool
// step, a build, an install) follows it at its next run; the long-running
// units (programs, Python apps, service apps, Node.js sites, a site's own PHP
// service) are written again only by an operation on that program or site, so
// this step, run by the side doors step after each Panel start and again by
// the Panel's hourly check while something is left to look at (11 Dec 2026),
// brings the ONE fixed line to what this release renders, in both directions:
//
//   - where the block holds it adds the line; where a named resolver lies
//     inside the refused addresses it removes exactly that line (any other
//     IPAddressDeny= is left, and that unit is not touched);
//   - only in CelikPanel's own unchanged unit (its seal verifies) of the
//     current sandbox generation; the new body is sealed again the way the
//     move into a site's limits seals its Slice= change;
//   - a unit the server's owner changed (or a link, or another kind of file
//     in its place), a file with no CelikPanel header and a scheduled task's
//     service file the owner changed are never written; whether they carry
//     the line is decided from what systemd loaded (one read-only systemctl
//     show, fix round 2): where the block holds, one without it is named;
//     where it does not, one that still carries it is named for the server's
//     owner; one systemd could not be asked about now is named as such;
//   - a unit of an earlier generation is not this step's to write; it is
//     named for what it is in both directions;
//   - a unit a kept move record names is left to that record's put-back
//     (it compares the file's bytes);
//   - each unit is changed under the lock every other change of it takes;
//     the move's claim keeps a move and the panel's update away meanwhile;
//   - then ONE daemon-reload. Nothing is stopped, started or restarted: a
//     unit started after the reload carries the new text from that start.
//
// Safe to repeat: a unit already in this release's form is counted and left.
// A unit that could not be changed stays as it was and is named by a reason
// code (the Panel words it; the English detail goes to this journal only);
// the next check tries again. Scheduled tasks are rendered again once by the
// reconcile each time the condition changes (siteTaskAppliedDigest); a task
// unit the owner changed is judged here like the owner's other units.
//
// The additional logins' closed-in folders (13 December 2026). The same pass,
// under the same claim and locks, in the same write and the same one reload,
// also gives the one InaccessiblePaths= line of these units its last word,
// sitesandbox.LoginJailsHidden, where this release renders it (the end of the
// line), wherever the unit is CelikPanel's own unchanged text of the current
// generation. Everything this step reports is the address block's, as before:
// a unit whose block is in this release's form but whose hidden path could not
// be written now (an earlier generation, the owner's text, a form this step
// does not change, a failed write) is named in this journal only, counted as
// in form for the block, and tried again at the next run. A scheduled task's
// unit has no file system sandbox (sitecron.ServiceText) and is not changed.
// Nothing is restarted: a unit carries the hidden path from its next start.
//
// Adres engeli: önceki sürümlerin yazdığı birimlerde tek satır, yerinde ve
// yalnız CelikPanel'in değişmemiş birimlerinde bu sürümün yazdığı biçime
// getirilir (eklenir ya da çözücü engellenen adreslerin içindeyse çıkarılır);
// hiçbir şey yeniden başlatılmaz.

var (
	// addressBlockLockWait bounds the wait for one unit's lock (an operation
	// on that program or site holds it); a unit still held is tried again at
	// the next check.
	addressBlockLockWait = 30 * time.Second
	// addressBlockClaimWait bounds the wait for a move into a site's limits
	// to finish before the step.
	addressBlockClaimWait = 60 * time.Second
	// addressBlockClaim is the move's claim (a seam).
	addressBlockClaim = claimSiteMove
	// addressBlockBeforeWrite runs between the step's reading of a file and
	// its check just before the write (a test seam: an owner's edit there).
	addressBlockBeforeWrite = func(string) {}
)

// addressBlockUnitReadCap bounds one unit file's read.
const addressBlockUnitReadCap = 1 << 20

// addAddressBlockToSiteUnits is the step. It answers nil where the host has
// no unified hierarchy (the line never takes effect there; the gap
// cgroup_v2_missing says so).
func addAddressBlockToSiteUnits(caps sitesandbox.Caps) *transport.SideDoorsAddressBlock {
	if !caps.CgroupV2 {
		return nil
	}
	want := caps.AddressBlockEnforced()
	out := &transport.SideDoorsAddressBlock{Off: !want, CheckedAt: sideDoorsNow()}
	release, refusal := claimAddressBlockStep()
	if release == nil {
		out.Run = addressBlockClaimReason(refusal)
		log.Printf("address block: not tried now: %s", siteMoveRefusalText(refusal))
		return out
	}
	defer release()
	units, err := addressBlockUnits()
	if err != nil {
		out.Run = transport.AddressBlockFolderUnreadable
		log.Printf("address block: the unit folder could not be read: %v", err)
	}
	inMove := map[string]bool{}
	if journal, err := readSiteMoveJournal(); err == nil {
		for _, u := range journal.Units {
			inMove[u.Unit] = true
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		// A record that exists but cannot be read may name any unit: none is
		// changed until it is settled.
		out.Run = transport.AddressBlockJournalUnreadable
		log.Printf("address block: not tried now: the record of an earlier move into a site's limits could not be read: %v", err)
		return out
	}
	name := func(unit, reason string) {
		out.Units = append(out.Units, transport.SideDoorsAddressBlockUnit{Unit: unit, Reason: reason})
	}
	var settled []string
	var theirs []addressBlockTheirs
	// hidden: units given the logins' hidden path now (the journal's count).
	hidden := 0
	for _, u := range units {
		if inMove[u.unit] {
			name(u.unit, transport.AddressBlockInMove)
			continue
		}
		outcome, reason, hid := bringAddressBlockLine(u, want)
		if hid {
			hidden++
		}
		switch outcome {
		case addressBlockAdded:
			out.Added++
			settled = append(settled, u.unit)
		case addressBlockRemoved:
			out.Removed++
			settled = append(settled, u.unit)
		case addressBlockAlready:
			out.Already++
			settled = append(settled, u.unit)
		case addressBlockOlder:
			// An earlier generation is not this step's to write; it is named
			// in both directions (fix round 2): where the block holds it lacks
			// the line, where it does not it still carries it (its body did
			// not match what this host wants), and its name lookups may fail.
			out.Older++
			name(u.unit, transport.AddressBlockOlder)
		case addressBlockNoHeader, addressBlockOwnerChanged:
			theirs = append(theirs, addressBlockTheirs{unit: u.unit, file: u.file, noHeader: outcome == addressBlockNoHeader})
		default:
			name(u.unit, reason)
		}
	}
	// A scheduled task's unit the owner changed: the reconcile keeps it (D-031)
	// and its applied record does not say so; looked at here at every check,
	// in both directions.
	theirs = append(theirs, keptTaskServices()...)
	// What is not CelikPanel's to write is judged from what systemd loaded
	// (fix round 2, decision 3): every drop-in folder systemd reads and its
	// reset rule count, and an owner's change counts once they reloaded.
	loaded := addressBlockLoaded(theirs)
	for _, u := range theirs {
		carries, known := loaded[u.unit]
		switch {
		case !known:
			// Not "changed by the owner": systemd could not be asked now.
			name(u.unit, transport.AddressBlockNotReadNow)
		case want && carries:
			if !u.task {
				out.Already++
			}
		case want && u.noHeader:
			name(u.unit, transport.AddressBlockNoHeader)
		case want:
			out.OwnerChanged = append(out.OwnerChanged, u.file)
		case carries:
			// Where the block is not written: a unit the step may not write
			// that still carries the line keeps cutting its own name lookups;
			// the server's owner takes the line out (or points the server's
			// name lookups at a local resolver). Named by its file.
			name(u.file, transport.AddressBlockStillCarries)
		}
	}
	// One reload for every file written now, or for a file an earlier run
	// wrote whose reload did not happen.
	if out.Added > 0 || out.Removed > 0 || hidden > 0 || addressBlockReloadOwed(settled) {
		if err := siteSliceDaemonReload(); err != nil {
			out.ReloadFailed = boundedDetail(err.Error(), nil)
			log.Printf("address block: systemd did not read the changed unit files again: %v", err)
		}
	}
	if out.Added > 0 || out.Removed > 0 || len(out.Units) > 0 || len(out.OwnerChanged) > 0 || out.ReloadFailed != "" {
		log.Printf("address block (written here: %v): %d units given the line, %d had the line taken out, %d already in this release's form, %d of an earlier generation, %d changed by the owner (kept), %d named",
			want, out.Added, out.Removed, out.Already, out.Older, len(out.OwnerChanged), len(out.Units))
	}
	if hidden > 0 {
		log.Printf("logins' folders: %d units hide %s from their next start", hidden, sitesandbox.LoginJailsHidden)
	}
	return out
}

// addressBlockClaimReason is the code of a claim's refusal.
func addressBlockClaimReason(refusal string) string {
	switch refusal {
	case "another_move":
		return transport.AddressBlockMoveRunning
	case "update_unreadable":
		return transport.AddressBlockUpdateUnknown
	}
	// update_running, update_finishing: the panel's update holds the server.
	return transport.AddressBlockUpdateRunning
}

// claimAddressBlockStep takes the move's claim, waiting a bounded time for a
// move that runs.
func claimAddressBlockStep() (release func(), refusal string) {
	deadline := time.Now().Add(addressBlockClaimWait)
	for {
		refusal, release = addressBlockClaim()
		if refusal == "" {
			return release, ""
		}
		if refusal != "another_move" || time.Now().After(deadline) {
			return nil, refusal
		}
		time.Sleep(time.Second)
	}
}

// Outcomes of one unit.
const (
	addressBlockAdded    = "added"
	addressBlockRemoved  = "removed"
	addressBlockAlready  = "already"
	addressBlockOlder    = "older"
	addressBlockNoHeader = "no_header"
	// addressBlockOwnerChanged: not CelikPanel's unchanged text (the owner
	// changed it, or a link or another kind of file stands in its place);
	// with addressBlockNoHeader it is judged from systemd's view.
	addressBlockOwnerChanged = "owner_changed"
	addressBlockFailed       = "failed"
)

// addressBlockTheirs is a unit file the step may not write: the owner's
// changed unit (or a link in its place), one with no CelikPanel header, or a
// scheduled task's service file the owner changed. Whether it carries the
// line is systemd's word.
type addressBlockTheirs struct {
	unit     string
	file     string
	noHeader bool
	task     bool
}

// addressBlockUnit is one unit file the step reads.
type addressBlockUnit struct {
	unit string
	file string
	lock *sync.Mutex
}

// addressBlockUnits lists the long-running site units on this host, sorted:
// programs, Python apps, service apps and Node.js sites in the sandbox's unit
// folder, a site's own PHP service in its own. A link or another kind of
// file under such a name is listed too, so it is named, not skipped.
func addressBlockUnits() ([]addressBlockUnit, error) {
	var out []addressBlockUnit
	dir, err := sandboxUnitDir()
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(dir)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	for _, entry := range entries {
		name := entry.Name()
		if !siteSliceUnitPattern.MatchString(name) {
			continue
		}
		out = append(out, addressBlockUnit{unit: name, file: filepath.Join(dir, name), lock: addressBlockUnitLock(name)})
	}
	php, err := os.ReadDir(perSitePHPUnitDir)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return out, err
	}
	for _, entry := range php {
		name := entry.Name()
		if !strings.HasSuffix(name, ".service") || !perSitePHPUnit(name) {
			continue
		}
		out = append(out, addressBlockUnit{unit: name, file: filepath.Join(perSitePHPUnitDir, name), lock: addressBlockUnitLock(name)})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].unit < out[j].unit })
	return out, nil
}

// addressBlockUnitLock is the lock every other change of the program takes
// (siteUnitLock's, as a mutex the step can try); a site's own PHP service
// takes its site's (the PHP writers').
func addressBlockUnitLock(unit string) *sync.Mutex {
	if id, ok := services.PerSitePHPUnitSiteID(unit); ok {
		return siteMutationMutex(id)
	}
	kind, idText, _ := strings.Cut(strings.TrimSuffix(unit, ".service"), "-")
	id, err := strconv.Atoi(idText)
	if err != nil {
		return nil
	}
	switch kind {
	case "celikapp":
		return appUnitMutationLocks.of(id)
	case "celikrt":
		return runtimeAppLocks.of(id)
	case "celiksvc":
		return serviceAppLocks.of(id)
	}
	return nil
}

// tryLockWithin takes the lock unless it stays held for wait.
func tryLockWithin(lock *sync.Mutex, wait time.Duration) bool {
	deadline := time.Now().Add(wait)
	for {
		if lock.TryLock() {
			return true
		}
		if time.Now().After(deadline) {
			return false
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// bringAddressBlockLine brings one unit's line to this release's form (want:
// the line belongs in the unit on this host), or says why not, and gives the
// unit's InaccessiblePaths= line the logins' hidden path in the same write
// (hid: written now). The file is replaced whole through the durable writer
// (the old text or the new, never half). Just before the write the file is
// read again and compared byte for byte with the text inspected under the
// lock: if it changed meanwhile (the owner's hand, D-022), it is left and
// treated as changed by the owner. The outcome and reason are the address
// block's only: where the block is in this release's form and only the hidden
// path could not be written, the outcome is addressBlockAlready and the
// journal says why.
func bringAddressBlockLine(u addressBlockUnit, want bool) (outcome, reason string, hid bool) {
	if u.lock == nil {
		log.Printf("address block: %s is not a site unit; it is left as it is", u.file)
		return addressBlockFailed, transport.AddressBlockUnexpectedForm, false
	}
	if !tryLockWithin(u.lock, addressBlockLockWait) {
		log.Printf("address block: %s: an operation on this program or site was running; the next check tries again", u.unit)
		return addressBlockFailed, transport.AddressBlockBusy, false
	}
	defer u.lock.Unlock()
	info, err := os.Lstat(u.file)
	if err != nil {
		log.Printf("address block: %s could not be read: %v", u.file, err)
		return addressBlockFailed, transport.AddressBlockReadFailed, false
	}
	if !info.Mode().IsRegular() {
		// A link or another kind of file in the place of CelikPanel's unit is
		// the owner's; the step follows nothing and writes nothing. Whether
		// it carries the line is systemd's word (addressBlockLoaded).
		log.Printf("logins' folders: %s is not a regular file; CelikPanel does not give it %s", u.file, sitesandbox.LoginJailsHidden)
		return addressBlockOwnerChanged, "", false
	}
	if info.Size() > addressBlockUnitReadCap {
		log.Printf("address block: %s is larger than a unit; it is left as it is", u.file)
		return addressBlockFailed, transport.AddressBlockUnexpectedForm, false
	}
	raw, err := os.ReadFile(u.file)
	if err != nil {
		log.Printf("address block: %s could not be read: %v", u.file, err)
		return addressBlockFailed, transport.AddressBlockReadFailed, false
	}
	text := string(raw)
	body, ours := siteUnitSealedBody(u.unit, text)
	if !ours {
		// Not CelikPanel's unchanged text: never written; whether it carries
		// the line is decided from what systemd loaded (addressBlockLoaded).
		// The hidden path is the server owner's to add there (a drop-in may
		// already add it; the file is all this read sees).
		if !unitBodyHidesLoginJails(text) {
			log.Printf("logins' folders: %s is not CelikPanel's unchanged text, so CelikPanel does not give it %s; its file does not name it (the server owner adds -%s to its InaccessiblePaths= line or a drop-in, then runs systemctl daemon-reload)",
				u.file, sitesandbox.LoginJailsHidden, sitesandbox.LoginJailsHidden)
		}
		if !siteUnitHasHeader(u.unit, text) {
			return addressBlockNoHeader, "", false
		}
		return addressBlockOwnerChanged, "", false
	}
	blockInForm := unitBodyCarriesAddressBlock(body) == want
	hides := unitBodyHidesLoginJails(body)
	if blockInForm && hides {
		return addressBlockAlready, "", false
	}
	if serviceapps.UnitGeneration(text) < sitesandbox.Generation {
		if blockInForm {
			log.Printf("logins' folders: %s is of an earlier sandbox generation, so CelikPanel does not give it %s by itself; the administrator's sandbox refresh writes it in this release's form", u.file, sitesandbox.LoginJailsHidden)
			return addressBlockAlready, "", false
		}
		return addressBlockOlder, "", false
	}
	next := body
	if !blockInForm {
		if want {
			next, err = unitBodyWithAddressBlock(body)
		} else {
			next, err = unitBodyWithoutAddressBlock(body)
		}
		if err != nil {
			log.Printf("address block: %s: %v", u.file, err)
			return addressBlockFailed, transport.AddressBlockUnexpectedForm, false
		}
	}
	if !hides {
		if withHidden, err := unitBodyHidingLoginJails(next); err != nil {
			log.Printf("logins' folders: %s: %v", u.file, err)
			if blockInForm {
				return addressBlockAlready, "", false
			}
		} else {
			next, hid = withHidden, true
		}
	}
	addressBlockBeforeWrite(u.file)
	if again, err := os.ReadFile(u.file); err != nil {
		log.Printf("address block: %s could not be read again before the write: %v", u.file, err)
		if blockInForm {
			return addressBlockAlready, "", false
		}
		return addressBlockFailed, transport.AddressBlockReadFailed, false
	} else if !bytes.Equal(again, raw) {
		log.Printf("address block: %s changed on the server while the step read it; it is left as it is", u.file)
		return addressBlockOwnerChanged, "", false
	}
	if err := writeUnitBytes(u.file, siteUnitSeal(u.unit, next), info.Mode().Perm()); err != nil {
		log.Printf("address block: %s could not be written; it is left as it was: %v", u.file, err)
		if blockInForm {
			return addressBlockAlready, "", false
		}
		return addressBlockFailed, transport.AddressBlockWriteFailed, false
	}
	// A ledger entry of the file (a site's own PHP service has one) follows
	// the new body, as every other writer of the file records it.
	if err := updateSandboxLedger(func(l map[string]sandboxLedgerEntry) bool {
		entry, ok := l[u.file]
		if !ok {
			return false
		}
		entry.RenderSHA256, entry.WrittenAt = sha256Text(next), time.Now().UTC().Format(time.RFC3339)
		l[u.file] = entry
		return true
	}); err != nil {
		log.Printf("address block: the record of %s: %v", u.file, err)
	}
	switch {
	case blockInForm:
		return addressBlockAlready, "", hid
	case want:
		return addressBlockAdded, "", hid
	}
	return addressBlockRemoved, "", hid
}

// unitBodyHidesLoginJails: the unit's InaccessiblePaths= line names
// sitesandbox.LoginJailsHidden.
func unitBodyHidesLoginJails(body string) bool {
	for _, l := range strings.Split(body, "\n") {
		if value, ok := strings.CutPrefix(l, "InaccessiblePaths="); ok && sitesandbox.HidesLoginJails(value) {
			return true
		}
	}
	return false
}

// unitBodyHidingLoginJails is the body with "-" + sitesandbox.LoginJailsHidden
// added at the end of its one InaccessiblePaths= line, where this release
// renders it. A body with no such line or more than one is not the form
// CelikPanel writes and is left as it is.
func unitBodyHidingLoginJails(body string) (string, error) {
	lines := strings.Split(body, "\n")
	at := -1
	for i, l := range lines {
		if strings.HasPrefix(l, "InaccessiblePaths=") {
			if at >= 0 {
				return "", errors.New("the unit has more than one InaccessiblePaths= line; it is left as it is")
			}
			at = i
		}
	}
	if at < 0 {
		return "", errors.New("the unit has no InaccessiblePaths= line to add the logins' folders to; it is left as it is")
	}
	lines[at] = strings.TrimRight(lines[at], " ") + " -" + sitesandbox.LoginJailsHidden
	return strings.Join(lines, "\n"), nil
}

// siteUnitFileHidesLoginJails reads a unit file (bounded, no link followed):
// whether it names the logins' hidden path, and whether that is known.
func siteUnitFileHidesLoginJails(path string) (hides, known bool) {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > addressBlockUnitReadCap {
		return false, false
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return false, false
	}
	return unitBodyHidesLoginJails(string(raw)), true
}

// siteUnitHasHeader: the text's first line is the header of the unit's kind
// (CelikPanel wrote it, whether or not it was changed since). A file with
// none was written by an early release or by hand.
func siteUnitHasHeader(unit, text string) bool {
	prefix := services.ManagedHeaderPrefixHash
	if strings.HasPrefix(unit, "celiksvc-") {
		prefix = serviceapps.RenderHeader
	}
	first, _, _ := strings.Cut(text, "\n")
	return strings.HasPrefix(first, prefix)
}

// unitBodyCarriesAddressBlock: the unit's text has the exact line.
func unitBodyCarriesAddressBlock(body string) bool {
	line := sitesandbox.AddressBlockLine()
	for _, l := range strings.Split(body, "\n") {
		if l == line {
			return true
		}
	}
	return false
}

// addressBlockLoaded decides "carries the line" for the units the step may
// not write from systemd's own view, not from reading files (fix round 2,
// decision 3): ONE read-only `systemctl show` of those units (Id, Names and
// IPAddressDeny). That covers every drop-in folder systemd reads and its
// reset rule, and an owner's change counts once they ran daemon-reload. The
// property is one space-separated list in an order of systemd's choosing
// (systemd 255 and 257, 10 Dec 2026), so it is judged as a set
// (addressBlockDenyCarries). A unit whose block is missing or does not name
// it is absent from the answer: "could not be read now", never "changed by
// the owner".
func addressBlockLoaded(units []addressBlockTheirs) map[string]bool {
	out := map[string]bool{}
	if len(units) == 0 {
		return out
	}
	args := []string{"show"}
	for _, u := range units {
		args = append(args, u.unit)
	}
	args = append(args, "--property=Id,Names,IPAddressDeny")
	raw, err := appUnitSystemctl(systemctlArgs(args...)...)
	if err != nil {
		log.Printf("address block: systemd could not be asked about %d unit files it does not write: %v: %s", len(units), err, boundedDetail(string(raw), nil))
		return out
	}
	blocks := strings.Split(strings.Trim(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n"), "\n\n")
	if len(blocks) != len(units) {
		log.Printf("address block: systemd answered %d blocks for %d units; none is judged now", len(blocks), len(units))
		return out
	}
	for i, block := range blocks {
		names, deny := map[string]bool{}, ""
		for _, line := range strings.Split(block, "\n") {
			key, value, _ := strings.Cut(line, "=")
			switch key {
			case "Id", "Names":
				for _, n := range strings.Fields(value) {
					names[n] = true
				}
			case "IPAddressDeny":
				deny = value
			}
		}
		if !names[units[i].unit] {
			continue
		}
		out[units[i].unit] = addressBlockDenyCarries(deny)
	}
	return out
}

// addressBlockDenyCarries: every address of DeniedAddresses lies inside the
// set systemd printed (whatever its order and whatever else is in it; a
// wider prefix the owner wrote, such as "any", covers it).
func addressBlockDenyCarries(value string) bool {
	var set []netip.Prefix
	for _, field := range strings.Fields(value) {
		if p, err := netip.ParsePrefix(field); err == nil {
			set = append(set, p.Masked())
		} else if a, err := netip.ParseAddr(field); err == nil {
			set = append(set, netip.PrefixFrom(a, a.BitLen()))
		}
	}
	for _, denied := range sitesandbox.DeniedAddresses {
		want, err := netip.ParsePrefix(denied)
		if err != nil {
			return false
		}
		covered := false
		for _, p := range set {
			if p.Addr().Is4() == want.Addr().Is4() && p.Bits() <= want.Bits() && p.Contains(want.Addr()) {
				covered = true
				break
			}
		}
		if !covered {
			return false
		}
	}
	return true
}

// keptTaskServices are the scheduled tasks' service files
// (celikcron-<site>-<n>.service) that are not CelikPanel's unchanged text (a
// link in the place of one included): the server's owner changed them, and
// the reconcile keeps them as they are. Read only; whether each carries the
// line is systemd's word (addressBlockLoaded). A file that cannot be read is
// left to the next check.
func keptTaskServices() []addressBlockTheirs {
	dir, err := sandboxUnitDir()
	if err != nil {
		return nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []addressBlockTheirs
	for _, e := range entries {
		if _, _, suffix, ok := sitecron.ParseUnit(e.Name()); !ok || suffix != "service" {
			continue
		}
		path := filepath.Join(dir, e.Name())
		info, err := os.Lstat(path)
		if err != nil {
			continue
		}
		if info.Mode().IsRegular() {
			if info.Size() > addressBlockUnitReadCap {
				continue
			}
			raw, err := os.ReadFile(path)
			if err != nil {
				continue
			}
			if _, ours := siteUnitSealedBody(e.Name(), string(raw)); ours {
				continue
			}
		}
		out = append(out, addressBlockTheirs{unit: e.Name(), file: path, task: true})
	}
	return out
}

// unitBodyWithAddressBlock is the body with the line right after its one
// InaccessiblePaths= line, where this release renders it. A body with no such
// line, more than one, or an IPAddressDeny= of another value is not the form
// CelikPanel writes and is left as it is.
func unitBodyWithAddressBlock(body string) (string, error) {
	lines := strings.Split(body, "\n")
	at := -1
	for i, l := range lines {
		switch {
		case strings.HasPrefix(l, "IPAddressDeny="):
			return "", errors.New("the unit names other addresses to block; it is left as it is")
		case strings.HasPrefix(l, "InaccessiblePaths="):
			if at >= 0 {
				return "", errors.New("the unit has more than one InaccessiblePaths= line; it is left as it is")
			}
			at = i
		}
	}
	if at < 0 {
		return "", errors.New("the unit has no InaccessiblePaths= line to place the line after; it is left as it is")
	}
	out := make([]string, 0, len(lines)+1)
	out = append(out, lines[:at+1]...)
	out = append(out, sitesandbox.AddressBlockLine())
	out = append(out, lines[at+1:]...)
	return strings.Join(out, "\n"), nil
}

// unitBodyWithoutAddressBlock is the mirror (11 Dec 2026): the body without
// its one exact line. A body with that line more than once, or with any other
// IPAddressDeny= line, is not the form CelikPanel writes and is left as it is.
func unitBodyWithoutAddressBlock(body string) (string, error) {
	lines := strings.Split(body, "\n")
	at := -1
	for i, l := range lines {
		switch {
		case l == sitesandbox.AddressBlockLine():
			if at >= 0 {
				return "", errors.New("the unit carries the address block line more than once; it is left as it is")
			}
			at = i
		case strings.HasPrefix(l, "IPAddressDeny="):
			return "", errors.New("the unit names other addresses to block; it is left as it is")
		}
	}
	if at < 0 {
		return "", errors.New("the unit does not carry the address block line; it is left as it is")
	}
	return strings.Join(append(append([]string{}, lines[:at]...), lines[at+1:]...), "\n"), nil
}

// addressBlockReloadOwed: systemd says a unit already in this release's form
// has a changed file it has not read (an earlier run's reload failed). One
// read.
func addressBlockReloadOwed(units []string) bool {
	if len(units) == 0 {
		return false
	}
	args := append(append([]string{"show"}, units...), "--property=NeedDaemonReload")
	out, err := appUnitSystemctl(systemctlArgs(args...)...)
	if err != nil {
		return false
	}
	for _, line := range strings.Split(string(out), "\n") {
		if strings.TrimSpace(line) == "NeedDaemonReload=yes" {
			return true
		}
	}
	return false
}

// siteUnitFileCarriesAddressBlock reads a unit file (bounded, no link
// followed): whether it carries the line, and whether that is known.
func siteUnitFileCarriesAddressBlock(path string) (carries, known bool) {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > addressBlockUnitReadCap {
		return false, false
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return false, false
	}
	return unitBodyCarriesAddressBlock(string(raw)), true
}
