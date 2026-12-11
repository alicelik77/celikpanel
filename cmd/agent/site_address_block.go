package main

import (
	"bytes"
	"errors"
	"log"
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
//     in its place) is never written; where the block holds and the unit does
//     not carry the line (its drop-ins counted, read only) it is named;
//   - a unit of an earlier generation, and a file with no CelikPanel header
//     at all, are not this step's to write; where the block holds they are
//     named for what they are;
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
// reconcile when the condition changes (siteTaskAppliedDigest); a task unit
// the owner changed that lacks the line is named here.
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

// addressBlockUnitReadCap bounds one unit file's read (and each drop-in's).
const addressBlockUnitReadCap = 1 << 20

// addressBlockDropInCap bounds how many drop-ins of one unit are read.
const addressBlockDropInCap = 64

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
	for _, u := range units {
		if inMove[u.unit] {
			name(u.unit, transport.AddressBlockInMove)
			continue
		}
		outcome, reason := bringAddressBlockLine(u, want)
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
			out.Older++
			if want {
				name(u.unit, transport.AddressBlockOlder)
			}
		case addressBlockNoHeader:
			if want {
				name(u.unit, transport.AddressBlockNoHeader)
			}
		case addressBlockOwnerChanged:
			if want {
				out.OwnerChanged = append(out.OwnerChanged, u.file)
			}
		case addressBlockOwnerKept:
		default:
			name(u.unit, reason)
		}
	}
	if want {
		// A scheduled task's unit the owner changed: the reconcile keeps it
		// (D-031) and its applied record does not say so; named here at
		// every check.
		out.OwnerChanged = append(out.OwnerChanged, keptTaskServicesWithoutAddressBlock()...)
	}
	// One reload for every file written now, or for a file an earlier run
	// wrote whose reload did not happen.
	if out.Added > 0 || out.Removed > 0 || addressBlockReloadOwed(settled) {
		if err := siteSliceDaemonReload(); err != nil {
			out.ReloadFailed = boundedDetail(err.Error(), nil)
			log.Printf("address block: systemd did not read the changed unit files again: %v", err)
		}
	}
	if out.Added > 0 || out.Removed > 0 || len(out.Units) > 0 || len(out.OwnerChanged) > 0 || out.ReloadFailed != "" {
		log.Printf("address block (written here: %v): %d units given the line, %d had the line taken out, %d already in this release's form, %d of an earlier generation, %d changed by the owner (kept), %d named",
			want, out.Added, out.Removed, out.Already, out.Older, len(out.OwnerChanged), len(out.Units))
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
	addressBlockAdded        = "added"
	addressBlockRemoved      = "removed"
	addressBlockAlready      = "already"
	addressBlockOlder        = "older"
	addressBlockNoHeader     = "no_header"
	addressBlockOwnerChanged = "owner_changed"
	// addressBlockOwnerKept: the owner's unit where the block is not written
	// on this host; it is the owner's and is not named.
	addressBlockOwnerKept = "owner_kept"
	addressBlockFailed    = "failed"
)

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
// the line belongs in the unit on this host), or says why not. The file is
// replaced whole through the durable writer (the old text or the new, never
// half). Just before the write the file is read again and compared byte for
// byte with the text inspected under the lock: if it changed meanwhile (the
// owner's hand, D-022), it is left and treated as changed by the owner.
func bringAddressBlockLine(u addressBlockUnit, want bool) (outcome, reason string) {
	if u.lock == nil {
		log.Printf("address block: %s is not a site unit; it is left as it is", u.file)
		return addressBlockFailed, transport.AddressBlockUnexpectedForm
	}
	if !tryLockWithin(u.lock, addressBlockLockWait) {
		log.Printf("address block: %s: an operation on this program or site was running; the next check tries again", u.unit)
		return addressBlockFailed, transport.AddressBlockBusy
	}
	defer u.lock.Unlock()
	info, err := os.Lstat(u.file)
	if err != nil {
		log.Printf("address block: %s could not be read: %v", u.file, err)
		return addressBlockFailed, transport.AddressBlockReadFailed
	}
	if !info.Mode().IsRegular() {
		// A link or another kind of file in the place of CelikPanel's unit is
		// the owner's; nothing follows it.
		return addressBlockOwnerOrKept(want, false), ""
	}
	if info.Size() > addressBlockUnitReadCap {
		log.Printf("address block: %s is larger than a unit; it is left as it is", u.file)
		return addressBlockFailed, transport.AddressBlockUnexpectedForm
	}
	raw, err := os.ReadFile(u.file)
	if err != nil {
		log.Printf("address block: %s could not be read: %v", u.file, err)
		return addressBlockFailed, transport.AddressBlockReadFailed
	}
	text := string(raw)
	body, ours := siteUnitSealedBody(u.unit, text)
	if !ours {
		carries := unitCarriesAddressBlockWithDropIns(u.file, text)
		switch {
		case want && carries:
			return addressBlockAlready, ""
		case !siteUnitHasHeader(u.unit, text):
			return addressBlockNoHeader, ""
		}
		return addressBlockOwnerOrKept(want, carries), ""
	}
	if unitBodyCarriesAddressBlock(body) == want {
		return addressBlockAlready, ""
	}
	if serviceapps.UnitGeneration(text) < sitesandbox.Generation {
		return addressBlockOlder, ""
	}
	next, err := unitBodyWithAddressBlock(body)
	if !want {
		next, err = unitBodyWithoutAddressBlock(body)
	}
	if err != nil {
		log.Printf("address block: %s: %v", u.file, err)
		return addressBlockFailed, transport.AddressBlockUnexpectedForm
	}
	addressBlockBeforeWrite(u.file)
	if again, err := os.ReadFile(u.file); err != nil {
		log.Printf("address block: %s could not be read again before the write: %v", u.file, err)
		return addressBlockFailed, transport.AddressBlockReadFailed
	} else if !bytes.Equal(again, raw) {
		log.Printf("address block: %s changed on the server while the step read it; it is left as it is", u.file)
		return addressBlockOwnerOrKept(want, unitCarriesAddressBlockWithDropIns(u.file, string(again))), ""
	}
	if err := writeUnitBytes(u.file, siteUnitSeal(u.unit, next), info.Mode().Perm()); err != nil {
		log.Printf("address block: %s could not be written; it is left as it was: %v", u.file, err)
		return addressBlockFailed, transport.AddressBlockWriteFailed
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
	if want {
		return addressBlockAdded, ""
	}
	return addressBlockRemoved, ""
}

// addressBlockOwnerOrKept: where the block holds, the owner's unit without
// the line is named; otherwise (or when it carries the line) it is the
// owner's and is left unnamed.
func addressBlockOwnerOrKept(want, carries bool) string {
	if want && !carries {
		return addressBlockOwnerChanged
	}
	if want {
		return addressBlockAlready
	}
	return addressBlockOwnerKept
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

// unitCarriesAddressBlockWithDropIns decides "carries the line" for a unit
// that is not CelikPanel's: its main file's text and its drop-ins
// (<file>.d/*.conf, read in systemd's order, regular files only, bounded, no
// link followed) hold the exact line, and no later empty IPAddressDeny=
// resets it. Read only; nothing is written.
func unitCarriesAddressBlockWithDropIns(file, text string) bool {
	carries := false
	follow := func(t string) {
		for _, l := range strings.Split(t, "\n") {
			switch strings.TrimSpace(l) {
			case sitesandbox.AddressBlockLine():
				carries = true
			case "IPAddressDeny=":
				carries = false
			}
		}
	}
	follow(text)
	entries, err := os.ReadDir(file + ".d")
	if err != nil {
		return carries
	}
	names := []string{}
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".conf") && e.Type().IsRegular() {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	if len(names) > addressBlockDropInCap {
		names = names[:addressBlockDropInCap]
	}
	for _, name := range names {
		path := filepath.Join(file+".d", name)
		info, err := os.Lstat(path)
		if err != nil || !info.Mode().IsRegular() || info.Size() > addressBlockUnitReadCap {
			continue
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		follow(string(raw))
	}
	return carries
}

// keptTaskServicesWithoutAddressBlock are the scheduled tasks' service files
// (celikcron-<site>-<n>.service) that are not CelikPanel's unchanged text and
// do not carry the line (drop-ins counted): the server's owner changed them,
// and the reconcile keeps them as they are. Read only.
func keptTaskServicesWithoutAddressBlock() []string {
	dir, err := sandboxUnitDir()
	if err != nil {
		return nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		if _, _, suffix, ok := sitecron.ParseUnit(e.Name()); !ok || suffix != "service" {
			continue
		}
		path := filepath.Join(dir, e.Name())
		info, err := os.Lstat(path)
		if err != nil {
			continue
		}
		if !info.Mode().IsRegular() {
			out = append(out, path)
			continue
		}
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
		if !unitCarriesAddressBlockWithDropIns(path, string(raw)) {
			out = append(out, path)
		}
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
