package main

// The net under the account-file repair, and the bound on its restarts (R7
// second fix round, 17 December 2026; site_account_view_repair.go,
// docs/SITE-SANDBOX.md §2.4).
//
// B2.3, the net. Whatever the cause (the walls below are internal/sandboxbind's:
// never the server's namespace, never a process still root, never a mount
// that is a peer of the server's), a repair must never leave a mount on the
// server's own /etc/passwd, /etc/group or a hidden single file: one site's
// filtered copy there makes every other account's lookup fail and every later
// useradd fail, until a reboot. So the pass reads the server's own two mount
// tables (the Agent's and PID 1's, sandboxbind.ServerMounts): when it begins,
// once it knows the files it watches and before it binds anything (the
// Agent's start pass too); before a unit whose files were not watched yet;
// after each unit it repaired or failed; and at its end.
//
// Only the repair's own mount is the net's (third fix round, B3). A mount is
// the repair's by what it is, never by when it appeared
// (sandboxbind.RepairMarks.Owns: on the views' file system with its root
// below sitesandbox.AccountViewRoot, or the hidden-file node). A mount of the
// repair's on one of those files:
//   - is taken off in the Agent's own namespace, the server's (umount2 with
//     MNT_DETACH, never inside a unit): the uppermost mount there is named
//     again from the tables just before each detach and detached only while
//     it is the repair's (and still the one named, sandboxbind checks); a
//     mount that is not the repair's above it or below it is never touched
//     (then the repair's mount cannot be taken off and the finding says so),
//     at most accountViewTakeOffTries times per file; then the tables are
//     read again;
//   - switches the repair off for the rest of the Agent's life: no later
//     pass enters any namespace (the views are still written);
//   - is said in one journal line, and the site view step's answer carries
//     it (ServerAccountFiles), so Problems now names it as critical: put
//     right, or not (then the server's owner restarts the server).
// One found when a pass begins is a leftover of an earlier repair (a read
// after it that failed, or an Agent started again after a finding it could
// not put right): it is found the same way, never taken for the owner's. No
// state is kept for it: the mount itself is the evidence.
//
// Any other mount on those files is the owner's (or the owner's tools'): it
// is left as it is, the repair stays on, and the journal names it once per
// mount in each of the two tables (two lines on a server, where the Agent
// and PID 1 share one mount namespace), not once per pass (a site's own
// panel user can cause passes at will). The one exception is what the marks
// cannot tell apart: a bind of systemd's hidden-file node, or of a file from
// inside the views' folder, that someone else made on one of those files is
// taken for the repair's and taken off, whoever made it.
//
// Taking the repair's mount off in the server's namespace takes the same
// mount off the units' namespaces too (the kernel propagates the umount to
// the slaves of the server's mount): running sites then read every account's
// name after the next account change, until they are restarted or the Agent
// is started again. A pass whose read of the tables fails at its start, or
// before a unit whose files were not watched yet, binds nothing (more).
//
// L7, the bound. A unit the site view step follows is restarted for a failed
// repair at most once in accountViewRestartWindow (ten minutes, the
// backstop's rhythm: a site's own panel user can cause passes at will, so a
// structural failure in another customer's unit must not restart it again
// and again). A failure that comes again within the window is said in the
// journal each time and not restarted; one that lasts beyond a window (from
// its first failure, through restarts, until a pass finds the unit holding
// its view or repairs it) is named once in Problems now through the site
// view step (reason account_view_repair_failed) and stays named until a pass
// finds the unit holding its view or repairs it, the unit is no longer
// running, or the Agent starts again. A pass that finds the unit holding its
// view ends the failure's ten minutes (L14: a later failure starts new ones),
// not the bound on its restarts.

import (
	"fmt"
	"log"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/alicelik/celikpanel/internal/sandboxbind"
	"github.com/alicelik/celikpanel/internal/transport"
)

// accountViewNet is one pass's net: the files it watches.
type accountViewNet struct {
	ops   accountViewRepairOps
	files map[string]bool
}

// newAccountViewNet is a pass's net (nil when the pass has none).
func newAccountViewNet(ops accountViewRepairOps) *accountViewNet {
	if ops.server == nil {
		return nil
	}
	return &accountViewNet{ops: ops, files: map[string]bool{"/etc/passwd": true, "/etc/group": true}}
}

// watch adds a target's files (its hidden single files among them) and
// reports whether one of them was not watched yet.
func (n *accountViewNet) watch(t accountViewTarget) bool {
	if n == nil {
		return false
	}
	added := false
	for _, b := range t.Binds {
		if !n.files[b.Target] {
			n.files[b.Target] = true
			added = true
		}
	}
	return added
}

// When the net looks: when the pass begins, before a unit whose files were
// not watched yet, after a unit it repaired or failed and at the pass's end.
const (
	accountViewNetStart  = "start"
	accountViewNetBefore = "before"
	accountViewNetAfter  = "after"
)

// after is the net's look after one target (outcome) or at the pass's end:
// true when the pass may go on.
func (n *accountViewNet) after(outcome, trigger string) bool {
	if n == nil || outcome == accountViewHeld {
		return true
	}
	return n.look(accountViewNetAfter, trigger)
}

// look reads the server's tables (see the file's comment): true when the
// pass may go on; false when they could not be read, or when a mount of the
// repair's lay on a watched file (then the repair is off).
func (n *accountViewNet) look(when, trigger string) bool {
	if n == nil {
		return true
	}
	mounts, err := n.ops.server()
	if err != nil {
		switch when {
		case accountViewNetStart:
			log.Printf("site account views (%s): the server's own mount tables could not be read, so this pass binds nothing in any unit (without them a mount of the repair's on the server's own /etc/passwd could not be seen and taken off); the next pass tries again: %v", trigger, err)
		case accountViewNetBefore:
			log.Printf("site account views (%s): the server's own mount tables could not be read before a unit whose hidden files were not looked at yet, so this pass binds nothing more; the next pass looks again: %v", trigger, err)
		default:
			log.Printf("site account views (%s): the server's own mount tables could not be read after a repair, so this pass binds nothing more; the next pass looks again: %v", trigger, err)
		}
		return false
	}
	n.nameOthers(mounts, trigger)
	found := n.repairs(mounts)
	if len(found) == 0 {
		return true
	}
	blocked := n.takeOff(found)
	again, err := n.ops.server()
	left := n.repairs(again)
	putRight := err == nil && len(left) == 0
	files := mountPoints(found)
	switchAccountViewRepairOff(files, putRight)
	what := fmt.Sprintf("a mount appeared on the server's own %s during the repair", strings.Join(files, ", "))
	if when != accountViewNetAfter {
		what = fmt.Sprintf("a mount of the repair's own lay on the server's own %s when this pass looked, left by an earlier repair (a check after it that could not be made, or an Agent started again after a finding it could not put right)", strings.Join(files, ", "))
	}
	if putRight {
		log.Printf("site account views (%s): CRITICAL: %s; it was taken off at once and the server's files are its own again. The repair is switched off until the Agent starts again: running sites read every account's name after the next account change until they are restarted or the Agent is started again. Problems now says what to do.", trigger, what)
		return false
	}
	detail := "the tables could not be read again"
	if err != nil {
		detail += ": " + err.Error()
	} else {
		still := mountPoints(left)
		detail = "still there: " + strings.Join(still, ", ")
		var under []string
		for _, file := range blocked {
			if slices.Contains(still, file) {
				under = append(under, file)
			}
		}
		if len(under) > 0 {
			detail += "; on " + strings.Join(under, ", ") + " it lies under a mount that is not CelikPanel's, which is left as it is"
		}
	}
	log.Printf("site account views (%s): CRITICAL: %s and could NOT be taken off (%s). Accounts other than one site's may not be found and adding or removing an account may fail until the server is restarted: the server's owner restarts it. The repair is switched off until the Agent starts again. Problems now says what to do.", trigger, what, detail)
	return false
}

// repairs are the repair's own mounts on the watched files.
func (n *accountViewNet) repairs(mounts []sandboxbind.ServerMount) []sandboxbind.ServerMount {
	var out []sandboxbind.ServerMount
	for _, m := range mounts {
		if m.Repairs && n.files[m.Line.MountPoint] {
			out = append(out, m)
		}
	}
	return out
}

// accountViewOthersNamed are the mounts on the watched files that are not
// the repair's and that the journal has named (under the pass's lock; a
// mount no longer in the tables is forgotten).
var accountViewOthersNamed = map[string]bool{}

// nameOthers names in the journal, once per mount, each mount on a watched
// file that is not the repair's: it is left as it is.
func (n *accountViewNet) nameOthers(mounts []sandboxbind.ServerMount, trigger string) {
	present := map[string]bool{}
	for _, m := range mounts {
		// Not the root: the kernel changes it when the mount's source is
		// replaced (an editor's rename), and the mount is the same.
		key := m.Table + "|" + strconv.Itoa(m.Line.ID) + "|" + m.Line.Device + "|" + m.Line.MountPoint
		present[key] = true
		if m.Repairs || !n.files[m.Line.MountPoint] || accountViewOthersNamed[key] {
			continue
		}
		accountViewOthersNamed[key] = true
		log.Printf("site account views (%s): a mount that is not CelikPanel's lies on the server's own %s (%s of file system %s, mount %d in the %s table): it is left as it is, and the repair stays on", trigger, m.Line.MountPoint, m.Line.Root, m.Line.Device, m.Line.ID, m.Table)
	}
	for key := range accountViewOthersNamed {
		if !present[key] {
			delete(accountViewOthersNamed, key)
		}
	}
}

// takeOff detaches, file by file, the uppermost mount in the Agent's own
// table while it is the repair's, named again from the tables just before
// each detach (and by its id, which sandboxbind checks once more). It answers
// the files where the uppermost mount is not the repair's: those are left
// as they are, whatever lies below.
func (n *accountViewNet) takeOff(found []sandboxbind.ServerMount) (blocked []string) {
	if n.ops.takeOff == nil {
		return nil
	}
	for _, file := range mountPoints(found) {
		for try := 0; try < accountViewTakeOffTries; try++ {
			mounts, err := n.ops.server()
			if err != nil {
				break
			}
			var agent []sandboxbind.MountLine
			repairs := map[int]bool{}
			for _, m := range mounts {
				if m.Table == "agent" {
					agent = append(agent, m.Line)
					repairs[m.Line.ID] = m.Repairs
				}
			}
			top := sandboxbind.TopMountAt(agent, file)
			if top == nil {
				break
			}
			if !repairs[top.ID] {
				blocked = append(blocked, file) // never anyone else's
				break
			}
			if err := n.ops.takeOff(file, top.ID); err != nil {
				log.Printf("site account views: the repair's mount on the server's own %s could not be taken off: %v", file, err)
				break
			}
		}
	}
	return blocked
}

// mountPoints are the files of mounts, sorted, once each.
func mountPoints(mounts []sandboxbind.ServerMount) []string {
	seen := map[string]bool{}
	var out []string
	for _, m := range mounts {
		if !seen[m.Line.MountPoint] {
			seen[m.Line.MountPoint] = true
			out = append(out, m.Line.MountPoint)
		}
	}
	sort.Strings(out)
	return out
}

// accountViewOff is the net's switch and what it found (for the rest of the
// Agent's life).
var accountViewOff struct {
	sync.Mutex
	report *transport.SideDoorsServerAccountFiles
}

// switchAccountViewRepairOff switches the repair off and keeps what the net
// found for the site view step's answer.
func switchAccountViewRepairOff(files []string, putRight bool) {
	accountViewOff.Lock()
	defer accountViewOff.Unlock()
	accountViewOff.report = &transport.SideDoorsServerAccountFiles{
		At: time.Now().UTC().Format(time.RFC3339), Files: files, PutRight: putRight,
	}
}

// accountViewRepairIsOff reports whether the net switched the repair off.
func accountViewRepairIsOff() bool {
	accountViewOff.Lock()
	defer accountViewOff.Unlock()
	return accountViewOff.report != nil
}

// accountViewOffReport is what the net found (nil while the repair is on).
func accountViewOffReport() *transport.SideDoorsServerAccountFiles {
	accountViewOff.Lock()
	defer accountViewOff.Unlock()
	if accountViewOff.report == nil {
		return nil
	}
	r := *accountViewOff.report
	r.Files = append([]string{}, r.Files...)
	return &r
}

// L7: the bound on restarts.
var (
	// accountViewRestartWindow: a unit is restarted for a failed repair at
	// most once in it.
	accountViewRestartWindow = 10 * time.Minute
	// accountViewNow is the clock (a seam).
	accountViewNow = time.Now
	// accountViewEpisodes are the units whose repair failed and was owed,
	// until a pass repairs them (under accountViewOwingMu).
	accountViewEpisodes = map[string]*accountViewEpisode{}
)

// accountViewEpisode is one unit's failing repair: since its first failure
// (zero after a pass found the unit holding its view), its last restart for
// it, and whether Problems now names it.
type accountViewEpisode struct {
	since, restarted time.Time
	named            bool
}

// settleAccountViewEpisodes is the host's settle: a unit a pass repaired, and
// one systemd no longer lists as running, ends its episode; one a pass found
// holding its view ends its failure's ten minutes and its name in Problems
// now, and keeps the bound on its restarts (L14).
func settleAccountViewEpisodes(listed []string, listOK bool, repaired, held []string) {
	accountViewOwingMu.Lock()
	defer accountViewOwingMu.Unlock()
	for _, unit := range repaired {
		delete(accountViewEpisodes, unit)
	}
	for _, unit := range held {
		if ep := accountViewEpisodes[unit]; ep != nil {
			ep.since, ep.named = time.Time{}, false
		}
	}
	if !listOK {
		return
	}
	running := map[string]bool{}
	for _, unit := range listed {
		running[unit] = true
	}
	for unit := range accountViewEpisodes {
		if !running[unit] {
			delete(accountViewEpisodes, unit)
		}
	}
}

// accountViewFailingUnits are the units whose failure lasted beyond a window
// (the site view step names them in Problems now).
func accountViewFailingUnits() []string {
	accountViewOwingMu.Lock()
	defer accountViewOwingMu.Unlock()
	var out []string
	for unit, ep := range accountViewEpisodes {
		if ep.named {
			out = append(out, unit)
		}
	}
	sort.Strings(out)
	return out
}

// accountViewNeedsCheck reports whether the site view step has something of
// the repair's to say (the Agent's read then asks the Panel's hourly check
// to run it).
func accountViewNeedsCheck() bool {
	return accountViewRepairIsOff() || len(accountViewFailingUnits()) > 0
}
