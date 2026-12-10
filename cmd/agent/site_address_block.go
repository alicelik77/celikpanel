package main

import (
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
	"github.com/alicelik/celikpanel/internal/sitesandbox"
	"github.com/alicelik/celikpanel/internal/transport"
)

// The address block for units written before it (10 Dec 2026). Until this
// release a site unit carried IPAddressDeny= (sitesandbox.AddressBlockLine)
// only where systemd was built with its BPF framework, so on Ubuntu 22.04 and
// 24.04 and on Debian 12 no unit had it. The line needs only the unified
// cgroup hierarchy (sitesandbox.Caps.AddressBlockEnforced). A unit made fresh
// for each run (a tool step, a build, an install) gets it at its next run;
// the long-running units (programs, Python apps, service apps, Node.js sites,
// a site's own PHP service) are written again only by an operation on that
// program or site, so this step, run by the side doors step once after each
// Panel start, adds the ONE fixed line in place:
//
//   - only to CelikPanel's own unchanged unit (its seal verifies) of the
//     current sandbox generation; the new body is sealed again the way the
//     move into a site's limits seals its Slice= change;
//   - a unit the server's owner changed is never changed; it is named;
//   - a unit of an earlier generation is left to the sandbox refresh, which
//     writes it again in full (docs/SITE-SANDBOX.md §6);
//   - a unit a kept move record names is left to that record's put-back
//     (it compares the file's bytes);
//   - each unit is changed under the lock every other change of it takes;
//     the move's claim keeps a move and the panel's update away meanwhile;
//   - then ONE daemon-reload. Nothing is stopped, started or restarted: a
//     unit started after the reload carries the line from that start.
//
// Safe to repeat: a unit that carries the line is counted and left. A unit
// that could not be changed stays as it was, is named, and the next start
// tries again. Scheduled tasks are rendered again once by the reconcile of the
// same step (siteTaskRenderVersion).
//
// Adres engeli: önceki sürümlerin yazdığı birimlere tek satır, yerinde ve
// yalnız CelikPanel'in değişmemiş birimlerine eklenir; hiçbir şey yeniden
// başlatılmaz.

var (
	// addressBlockLockWait bounds the wait for one unit's lock (an operation
	// on that program or site holds it); a unit still held is tried again at
	// the next start.
	addressBlockLockWait = 30 * time.Second
	// addressBlockClaimWait bounds the wait for a move into a site's limits
	// to finish before the step.
	addressBlockClaimWait = 60 * time.Second
	// addressBlockClaim is the move's claim (a seam).
	addressBlockClaim = claimSiteMove
)

// addressBlockUnitReadCap bounds one unit file's read.
const addressBlockUnitReadCap = 1 << 20

// addAddressBlockToSiteUnits is the step. It answers nil where the host does
// not enforce the line (no unified hierarchy: the cgroup_v2_missing gap says
// so).
func addAddressBlockToSiteUnits(caps sitesandbox.Caps) *transport.SideDoorsAddressBlock {
	if !caps.AddressBlockEnforced() {
		return nil
	}
	out := &transport.SideDoorsAddressBlock{}
	release, refusal := claimAddressBlockStep()
	if release == nil {
		out.Failed = append(out.Failed, transport.SideDoorsAddressBlockFailed{Unit: "*",
			Detail: "not tried now: " + siteMoveRefusalText(refusal)})
		return out
	}
	defer release()
	units, err := addressBlockUnits()
	if err != nil {
		out.Failed = append(out.Failed, transport.SideDoorsAddressBlockFailed{Unit: "*", Detail: boundedDetail("the unit folder could not be read", err)})
	}
	inMove := map[string]bool{}
	if journal, err := readSiteMoveJournal(); err == nil {
		for _, u := range journal.Units {
			inMove[u.Unit] = true
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		// A record that exists but cannot be read may name any unit: none is
		// changed until it is settled.
		out.Failed = append(out.Failed, transport.SideDoorsAddressBlockFailed{Unit: "*",
			Detail: boundedDetail("not tried now: the record of an earlier move into a site's limits could not be read", err)})
		return out
	}
	var carrying []string
	for _, u := range units {
		if inMove[u.unit] {
			out.Failed = append(out.Failed, transport.SideDoorsAddressBlockFailed{Unit: u.unit,
				Detail: "an earlier move into the site's limits keeps a record of this unit; it is given the line at the start after that record is settled"})
			continue
		}
		outcome, detail := addAddressBlockToUnit(u)
		switch outcome {
		case addressBlockAdded:
			out.Added++
			carrying = append(carrying, u.unit)
		case addressBlockAlready:
			out.Already++
			carrying = append(carrying, u.unit)
		case addressBlockOlder:
			out.Older++
		case addressBlockOwnerChanged:
			out.OwnerChanged = append(out.OwnerChanged, u.file)
		default:
			out.Failed = append(out.Failed, transport.SideDoorsAddressBlockFailed{Unit: u.unit, Detail: detail})
		}
	}
	// One reload for every file written now, or for a file an earlier start
	// wrote whose reload did not happen.
	if out.Added > 0 || addressBlockReloadOwed(carrying) {
		if err := siteSliceDaemonReload(); err != nil {
			out.ReloadFailed = boundedDetail(err.Error(), nil)
		}
	}
	if out.Added > 0 || len(out.Failed) > 0 || len(out.OwnerChanged) > 0 || out.ReloadFailed != "" {
		log.Printf("address block: %d units given the line, %d had it, %d of an earlier generation, %d changed by the owner (kept), %d not changed now",
			out.Added, out.Already, out.Older, len(out.OwnerChanged), len(out.Failed))
	}
	return out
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
	addressBlockAlready      = "already"
	addressBlockOlder        = "older"
	addressBlockOwnerChanged = "owner_changed"
	addressBlockFailed       = "failed"
)

// addressBlockUnit is one unit file the step reads.
type addressBlockUnit struct {
	unit string
	file string
	lock *sync.Mutex
}

// addressBlockUnits lists the long-running site units on this host, sorted:
// programs, Python apps, service apps and Node.js sites in the sandbox's unit
// folder, a site's own PHP service in its own (regular files only).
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
		if !siteSliceUnitPattern.MatchString(name) || !entry.Type().IsRegular() {
			continue
		}
		out = append(out, addressBlockUnit{unit: name, file: filepath.Join(dir, name), lock: addressBlockUnitLock(name)})
	}
	php, err := perSitePHPServiceUnits()
	if err != nil {
		return out, err
	}
	for _, name := range php {
		id, _ := services.PerSitePHPUnitSiteID(name)
		out = append(out, addressBlockUnit{unit: name, file: filepath.Join(perSitePHPUnitDir, name), lock: siteMutationMutex(id)})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].unit < out[j].unit })
	return out, nil
}

// addressBlockUnitLock is the lock every other change of the program takes
// (siteUnitLock's, as a mutex the step can try).
func addressBlockUnitLock(unit string) *sync.Mutex {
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

// addAddressBlockToUnit gives one unit the line, or says why not. The file is
// replaced whole through the durable writer (the old text or the new, never
// half), only while it is still the text read under the lock.
func addAddressBlockToUnit(u addressBlockUnit) (outcome, detail string) {
	if u.lock == nil {
		return addressBlockFailed, "not a site unit"
	}
	if !tryLockWithin(u.lock, addressBlockLockWait) {
		return addressBlockFailed, "an operation on this program or site was running; the next start tries again"
	}
	defer u.lock.Unlock()
	info, err := os.Lstat(u.file)
	if err != nil {
		return addressBlockFailed, boundedDetail("the unit file could not be read", err)
	}
	if !info.Mode().IsRegular() || info.Size() > addressBlockUnitReadCap {
		return addressBlockFailed, "the unit file is not a regular file of a unit's size; it is left as it is"
	}
	raw, err := os.ReadFile(u.file)
	if err != nil {
		return addressBlockFailed, boundedDetail("the unit file could not be read", err)
	}
	text := string(raw)
	body, ours := siteUnitSealedBody(u.unit, text)
	if ours && unitBodyCarriesAddressBlock(body) {
		return addressBlockAlready, ""
	}
	if !ours {
		if unitBodyCarriesAddressBlock(text) {
			return addressBlockAlready, ""
		}
		return addressBlockOwnerChanged, ""
	}
	if serviceapps.UnitGeneration(text) < sitesandbox.Generation {
		return addressBlockOlder, ""
	}
	next, err := unitBodyWithAddressBlock(body)
	if err != nil {
		return addressBlockFailed, err.Error()
	}
	sealed := siteUnitSeal(u.unit, next)
	if err := writeUnitBytes(u.file, sealed, info.Mode().Perm()); err != nil {
		return addressBlockFailed, boundedDetail("the unit file could not be written; it is left as it was", err)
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
	return addressBlockAdded, ""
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

// addressBlockReloadOwed: systemd says a unit that carries the line has a
// changed file it has not read (an earlier start's reload failed). One read.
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
