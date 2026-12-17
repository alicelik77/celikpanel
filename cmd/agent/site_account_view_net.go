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
// useradd fail, until a reboot. So each pass first reads the server's own two
// mount tables (the Agent's and PID 1's) and keeps what is mounted; after each
// unit it looked at and at its end it reads them again. A mount on one of
// those files that was not there when the pass began:
//   - is taken off at once, in the Agent's own namespace, the server's
//     (umount2 with MNT_DETACH, never inside a unit), the uppermost first,
//     until the uppermost is one that was there before (the owner's own,
//     never touched) or none is left, at most accountViewTakeOffTries times
//     per file; then the tables are read again;
//   - switches the repair off for the rest of the Agent's life: no later
//     pass enters any namespace (the views are still written);
//   - is said in one journal line, and the site view step's answer carries
//     it (ServerAccountFiles), so Problems now names it as critical: put
//     right, or not (then the server's owner restarts the server).
// Taking it off in the server's namespace takes the same mount off the
// units' namespaces too (the kernel propagates the umount to the slaves of
// the server's mount): running sites then read every account's name after
// the next account change, until they are restarted or the Agent is started
// again. A pass whose first read of the tables fails binds nothing.
//
// L7, the bound. A unit the site view step follows is restarted for a failed
// repair at most once in accountViewRestartWindow (ten minutes, the
// backstop's rhythm: a site's own panel user can cause passes at will, so a
// structural failure in another customer's unit must not restart it again
// and again). A failure that comes again within the window is said in the
// journal each time and not restarted; one that lasts beyond a window (from
// its first failure, through restarts, until a pass repairs the unit) is
// named once in Problems now through the site view step (reason
// account_view_repair_failed) and stays named until a pass repairs it, the
// unit is no longer running, or the Agent starts again.

import (
	"log"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/alicelik/celikpanel/internal/sandboxbind"
	"github.com/alicelik/celikpanel/internal/transport"
)

// accountViewNet is one pass's net: the server's mounts when the pass began
// and the files it watches.
type accountViewNet struct {
	ops    accountViewRepairOps
	before map[string]bool
	files  map[string]bool
}

// startAccountViewNet reads the server's tables when a pass begins (nil when
// the pass has no net).
func startAccountViewNet(ops accountViewRepairOps) (*accountViewNet, error) {
	if ops.server == nil {
		return nil, nil
	}
	mounts, err := ops.server()
	if err != nil {
		return nil, err
	}
	n := &accountViewNet{ops: ops, before: map[string]bool{}, files: map[string]bool{"/etc/passwd": true, "/etc/group": true}}
	for _, m := range mounts {
		n.before[m.Key()] = true
	}
	return n, nil
}

// watch adds a target's files (its hidden single files among them).
func (n *accountViewNet) watch(t accountViewTarget) {
	if n == nil {
		return
	}
	for _, b := range t.Binds {
		n.files[b.Target] = true
	}
}

// newMounts are the mounts on the watched files that were not there when the
// pass began.
func (n *accountViewNet) newMounts() ([]sandboxbind.ServerMount, error) {
	mounts, err := n.ops.server()
	if err != nil {
		return nil, err
	}
	var out []sandboxbind.ServerMount
	for _, m := range mounts {
		if n.files[m.Line.MountPoint] && !n.before[m.Key()] {
			out = append(out, m)
		}
	}
	return out, nil
}

// after is the net's look after one target (outcome) or at the pass's end:
// true when the pass may go on.
func (n *accountViewNet) after(outcome, trigger string) bool {
	if n == nil || outcome == accountViewHeld {
		return true
	}
	found, err := n.newMounts()
	if err != nil {
		log.Printf("site account views (%s): the server's own mount tables could not be read after a repair, so this pass binds nothing more; the next pass looks again: %v", trigger, err)
		return false
	}
	if len(found) == 0 {
		return true
	}
	n.takeOff(found)
	left, err := n.newMounts()
	putRight := err == nil && len(left) == 0
	files := mountPoints(found)
	switchAccountViewRepairOff(files, putRight)
	if putRight {
		log.Printf("site account views (%s): CRITICAL: a mount appeared on the server's own %s during the repair; it was taken off at once and the server's files are its own again. The repair is switched off until the Agent starts again: running sites read every account's name after the next account change until they are restarted or the Agent is started again. Problems now says what to do.", trigger, strings.Join(files, ", "))
	} else {
		detail := "it is still there"
		if err != nil {
			detail = "the tables could not be read again: " + err.Error()
		} else {
			detail = "still there: " + strings.Join(mountPoints(left), ", ")
		}
		log.Printf("site account views (%s): CRITICAL: a mount appeared on the server's own %s during the repair and could NOT be taken off (%s). Accounts other than one site's may not be found and adding or removing an account may fail until the server is restarted: the server's owner restarts it. The repair is switched off until the Agent starts again. Problems now says what to do.", trigger, strings.Join(files, ", "), detail)
	}
	return false
}

// takeOff detaches, file by file, the uppermost mount while it is one that
// was not there when the pass began.
func (n *accountViewNet) takeOff(found []sandboxbind.ServerMount) {
	if n.ops.takeOff == nil {
		return
	}
	for _, file := range mountPoints(found) {
		for try := 0; try < accountViewTakeOffTries; try++ {
			mounts, err := n.ops.server()
			if err != nil {
				break
			}
			var agent []sandboxbind.MountLine
			for _, m := range mounts {
				if m.Table == "agent" {
					agent = append(agent, m.Line)
				}
			}
			top := sandboxbind.TopMountAt(agent, file)
			if top == nil || n.before[(sandboxbind.ServerMount{Table: "agent", Line: *top}).Key()] {
				break // none left, or the owner's own: never touched
			}
			if err := n.ops.takeOff(file); err != nil {
				log.Printf("site account views: the mount on the server's own %s could not be taken off: %v", file, err)
				break
			}
		}
	}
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

// accountViewEpisode is one unit's failing repair: since its first failure,
// its last restart for it, and whether Problems now names it.
type accountViewEpisode struct {
	since, restarted time.Time
	named            bool
}

// settleAccountViewEpisodes is the host's settle: a unit a pass repaired, and
// one systemd no longer lists as running, ends its episode.
func settleAccountViewEpisodes(listed []string, listOK bool, repaired []string) {
	accountViewOwingMu.Lock()
	defer accountViewOwingMu.Unlock()
	for _, unit := range repaired {
		delete(accountViewEpisodes, unit)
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
