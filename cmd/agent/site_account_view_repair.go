package main

// The account view survives a replaced /etc/passwd (R7, 17 December 2026;
// docs/SITE-SANDBOX.md §2.4, internal/sandboxbind/accountview_repair_linux.go).
//
// Every unit that runs a site's code binds its account's filtered files over
// /etc/passwd and /etc/group (sitesandbox.AccountViewLine; site_account_view.go)
// and the run-as-site step binds them in its own namespace. A bind on a single
// file sits on that file's directory entry. useradd, userdel, usermod,
// groupadd, a package that adds a system user, chsh, chfn and CelikPanel's own
// account creation and deletion replace /etc/passwd or /etc/group by rename,
// and the kernel then detaches the mounts on the replaced entry in every other
// mount namespace: from that moment a site's running programs, PHP service,
// tasks and steps read the real file, every other customer's account name and
// folder (measured on Ubuntu 26.04 and Debian 13). A unit's next start binds
// the file again; this pass puts it back in the running unit at once:
//
//   - the account views are written again from today's files first
//     (refreshSiteAccountViews), so a system account added meanwhile (a
//     package's) is in them;
//   - every running unit whose systemd settings bind a file below
//     sitesandbox.AccountViewRoot over /etc/passwd or /etc/group (whatever its
//     kind: a program, a Python or service app, a Node.js site, a site's own
//     PHP service, a tool step, an install, a scheduled task; read from
//     systemd's own BindReadOnlyPaths=, so no kind can be left out), and every
//     run-as-site step the Agent is running (its own child in a mount
//     namespace of its own, already the site's account), is looked at in one
//     process of its, in that process's /proc/<pid>/mountinfo; where the
//     mount on /etc/passwd or /etc/group is gone, the account's current file
//     is bound there again, read-only, inside that process's mount namespace,
//     and read back;
//   - the process is chosen by its namespace, never by its place in a list
//     (R7 fix round, B1): a unit's control group also holds, while the unit
//     starts or stops, its ExecStartPre=+, ExecStartPost=+ and
//     ExecStopPost=+ helpers, which run as root in the SERVER's own mount
//     namespace, and systemd's own process of the unit is there until it has
//     built the unit's namespace. A process qualifies only when it is in the
//     unit's control group and its mount namespace is not the server's (the
//     Agent's or PID 1's): the unit's main process when it qualifies,
//     otherwise the first of its control group's processes (at most
//     accountViewCandidates of them) that does. A unit with none is
//     "starting or stopping": neither repaired nor owed a restart, named once
//     in the pass's journal line, and looked at again by the next pass (one
//     still starting binds the view file at its namespace's set-up anyway).
//     internal/sandboxbind refuses the server's namespace a second time
//     itself (ErrHostNamespace), whatever the caller asks;
//   - the processes of a unit outside the server's namespace share the
//     unit's one namespace (a site's units refuse new namespaces,
//     RestrictNamespaces=yes), so one repair serves them all. A scheduled
//     task and what a run-as-site step runs do not refuse them: a namespace
//     such a process made of its own (with a user namespace of its own where
//     the kernel allows one) is never entered; what reaches it is
//     docs/SITE-SANDBOX.md §2.4's;
//   - a run-as-site step is never repaired by a number alone: it is listed
//     afresh by every pass (no step is remembered from one pass to the next)
//     with its parent and start time, and before it is repaired the held
//     process must still be the Agent's child with that start time, outside
//     the server's namespace;
//   - the same holds for a single file the unit hides (InaccessiblePaths=):
//     useradd replaces /etc/subuid and /etc/subgid too, and the real ones
//     list every account that has a range, sites included; where such a hide
//     is gone, systemd's own empty node (sandboxbind.HiddenFileNode, mode 0)
//     is bound over the file again the same way;
//   - a unit that holds its view is left as it is (nothing stacks): a view
//     file rewritten while the unit kept its mount reaches it at its next
//     start or at its next repair;
//   - where the repair fails for a reason the next pass cannot cure
//     (accountViewRestartCures: the kernel refuses, a namespace of another
//     user namespace, a mount there that is not the checked copy), a unit of
//     the site view step's kinds is recorded "owed" in the step's record
//     (site-view-restarts.json) and restarted once when no operation holds
//     it (otherwise the step's next check restarts it); the step's later
//     check sees it running or names it start_failed in Problems now. That is
//     done after the pass's lock is released, in the background, and the
//     restart is only queued with systemd (--no-block) under a time limit
//     (S1): no operation's answer and no later pass waits for a unit's stop
//     and start. A file replaced again during the repair (a rename still
//     going on; a site's own panel user can cause such renames at will) is
//     never a reason to restart anything: that rename has already woken the
//     next pass (S2). A tool step, an install, a scheduled task's run and a
//     run-as-site step are not restarted (that would break the work they
//     do): the journal names each one and it runs without its view until it
//     ends; its next start has it. The journal says why in every case.
//
// When (never from a status read or a page's polling, D-024):
//   - synchronously, before an operation of the Agent answers, after each
//     command that can replace the two files (accountFilesCommand: the account
//     tools and a package manager's install, removal or upgrade, through the
//     one runner of mutation commands) and after a site account's creation
//     and deletion (site_rpc.go);
//   - by a watcher on /etc (site_account_view_watch_linux.go): an inotify
//     watch of the folder itself, not below it, for passwd and group, and the
//     hidden single files that lie in /etc (subuid, subgid, cron.allow,
//     at.allow, ...), moved, made or removed there; one pass at once, and the
//     events that come during a pass wait as one signal, so a burst makes one
//     more pass, never one per
//     event (bounded, never a loop that feeds itself: the pass writes only
//     below /etc/celikpanel-passwd, which the watch does not see); and every
//     ten minutes as the backstop. A pass first repairs the units the last
//     pass listed, then asks systemd for the list (units started since);
//   - at the Agent's start and at the start of the site view step.
//
// What remains: between the rename and the repair a site's process that
// reads the file in that instant sees the other accounts' names (never their
// files): measured as milliseconds (docs/SITE-SANDBOX.md §2.4). While the
// Agent is stopped or removed (D-022) nothing repairs: a running unit that
// loses its mount then reads the real files until its next start (each start
// binds the view, as before) or until the Agent runs again.

import (
	"context"
	"errors"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/alicelik/celikpanel/internal/hostcmd"
	"github.com/alicelik/celikpanel/internal/sandboxbind"
	"github.com/alicelik/celikpanel/internal/sitesandbox"
)

// accountViewProcess is one running process as the pass sees it (a seam:
// sandboxbind.Process on Linux, a fake in the tests).
type accountViewProcess interface {
	ControlGroup() (string, error)
	// Enterable is nil only when the process's mount namespace is not the
	// server's own (sandboxbind.ErrHostNamespace otherwise) and, read after
	// that namespace is held, the process no longer runs as root
	// (sandboxbind.ErrStillRoot otherwise).
	Enterable() error
	// Identity is the process's parent and start time.
	Identity() (parent int, start uint64, err error)
	MountTable() ([]sandboxbind.MountLine, error)
	Rebind(binds []sitesandbox.StepBind) error
	Close()
}

// accountViewTarget is one running unit or step that carries the view.
type accountViewTarget struct {
	// Name is the unit, or "run-as-site step <pid>".
	Name string
	// PID is a unit's main process as systemd named it (0 while it has none),
	// or the step's process.
	PID int
	// ControlGroup is the unit's; the process must still be in it ("" for a
	// step, which the Agent itself started).
	ControlGroup string
	Binds        []sitesandbox.StepBind
	// FileState is the unit's UnitFileState (the site view step's record).
	FileState string
	// Step: a run-as-site step, not a unit. Parent and Start are its
	// identity when it was listed (the Agent's own process and the step's
	// start time), proved again before it is repaired.
	Step   bool
	Parent int
	Start  uint64
}

// accountViewRepairOps are the pass's seams.
type accountViewRepairOps struct {
	refresh func() error
	units   func(ctx context.Context) ([]accountViewTarget, error)
	steps   func() []accountViewTarget
	open    func(pid int) (accountViewProcess, error)
	// procs lists a control group's processes.
	procs func(cgroup string) []int
	// owe is called after the pass's lock is released.
	owe func(t accountViewTarget, reason error)
	// settle is called after the pass's lock is released with the units
	// systemd listed (listed false when the list could not be read), the
	// units this pass repaired (L7: a failure that was repaired ends) and
	// those it found holding their view (L14).
	settle func(listed []string, listOK bool, repaired, held []string)
	// server reads the server's own mount tables, the Agent's and PID 1's,
	// each mount marked when it is the repair's own, and takeOff detaches
	// the uppermost mount on a path in the Agent's own namespace while it is
	// the mount id names (B2.3 and B3, the net; nil: no net, the tests that
	// do not ask for it).
	server  func() ([]sandboxbind.ServerMount, error)
	takeOff func(path string, id int) error
}

// accountViewRepairResult counts one pass.
type accountViewRepairResult struct {
	Checked, Held, Repaired, Failed, Ended, NotYet int
	// Owed are the failures accountViewRestartCures owes a restart.
	Owed    int
	Repairs []string
}

var (
	// accountViewRepairMu: one pass at a time.
	accountViewRepairMu sync.Mutex
	// accountViewKnown are the units the last pass listed (under the pass's
	// lock). Never a step: a step is listed afresh by every pass.
	accountViewKnown []accountViewTarget
	// accountViewRepairOn is set in main: the sync trigger and the watcher
	// run nothing before (component tests run no pass of their own unless
	// they ask for it).
	accountViewRepairOn bool
	// accountViewRepairWith is the pass with the host's seams (a seam; set in
	// init: the pass runs commands through the one launcher, which runs the
	// pass after an account command).
	accountViewRepairWith func(trigger string) accountViewRepairResult
	// accountViewRepairTimeout bounds systemd's answers in one pass.
	accountViewRepairTimeout = 20 * time.Second
	// accountViewCandidates bounds the processes of one control group looked
	// at for one that runs in the unit's namespace.
	accountViewCandidates = 64
	// accountViewTakeOffTries bounds the net's umounts of one file (a stack
	// of mounts that appeared there).
	accountViewTakeOffTries = 16
)

func init() {
	accountViewRepairWith = func(trigger string) accountViewRepairResult {
		return repairAccountViewsWith(hostAccountViewRepairOps(), trigger)
	}
}

// repairAccountViews runs one pass (see the file's comment) when the Agent
// turned the repair on.
func repairAccountViews(trigger string) {
	if !accountViewRepairOn {
		return
	}
	accountViewRepairWith(trigger)
}

// accountFilesCommandWords are the programs that can replace /etc/passwd or
// /etc/group; accountFilesPackageWords the package managers, which do so
// when a package adds or removes a system account, and their verbs that
// install, remove or upgrade.
var (
	accountFilesCommandWords = map[string]bool{
		"useradd": true, "userdel": true, "usermod": true, "groupadd": true, "groupdel": true, "groupmod": true,
		"gpasswd": true, "chsh": true, "chfn": true, "adduser": true, "deluser": true, "addgroup": true,
		"delgroup": true, "newusers": true, "vipw": true, "vigr": true, "pwconv": true, "grpconv": true,
		"systemd-sysusers": true,
	}
	accountFilesPackageWords = map[string]bool{
		"apt-get": true, "apt": true, "dpkg": true, "dnf": true, "yum": true, "rpm": true, "pacman": true,
	}
	accountFilesPackageVerbs = map[string]bool{
		"install": true, "reinstall": true, "remove": true, "purge": true, "autoremove": true, "upgrade": true,
		"dist-upgrade": true, "full-upgrade": true, "erase": true, "downgrade": true, "swap": true, "--configure": true,
		"-i": true, "--install": true, "-r": true, "--remove": true, "-P": true, "--purge": true, "-U": true,
		"-S": true, "-R": true, "-Syu": true, "-Su": true, "-Rns": true, "-Rs": true, "-e": true,
	}
)

// accountFilesCommand reports whether a command (its path or name and its
// arguments) can replace /etc/passwd or /etc/group.
func accountFilesCommand(name string, args []string) bool {
	base := filepath.Base(strings.TrimSpace(name))
	if accountFilesCommandWords[base] {
		return true
	}
	if !accountFilesPackageWords[base] {
		return false
	}
	for _, a := range args {
		if accountFilesPackageVerbs[a] {
			return true
		}
	}
	return false
}

// afterAccountFilesCommand is the runner's call after a command: a pass when
// the command can have replaced the files (whatever its exit status: a failed
// command can have renamed them all the same).
func afterAccountFilesCommand(name string, args []string) {
	if accountViewRepairOn && accountFilesCommand(name, args) {
		repairAccountViews(filepath.Base(name))
	}
}

// accountViewOwedTarget is one failure the pass owes a restart for.
type accountViewOwedTarget struct {
	target accountViewTarget
	reason error
}

// repairAccountViewsWith is the pass. What it owes is handed to ops.owe only
// after its lock is released (S1).
func repairAccountViewsWith(ops accountViewRepairOps, trigger string) accountViewRepairResult {
	res, owed, settled := passAccountViews(ops, trigger)
	if ops.settle != nil && settled != nil {
		ops.settle(settled.listed, settled.listOK, settled.repaired, settled.held)
	}
	if ops.owe != nil {
		for _, o := range owed {
			ops.owe(o.target, o.reason)
		}
	}
	return res
}

// accountViewSettled is what a pass hands to ops.settle.
type accountViewSettled struct {
	listed         []string
	listOK         bool
	repaired, held []string
}

// passAccountViews is the pass under its lock.
func passAccountViews(ops accountViewRepairOps, trigger string) (accountViewRepairResult, []accountViewOwedTarget, *accountViewSettled) {
	accountViewRepairMu.Lock()
	defer accountViewRepairMu.Unlock()
	var res accountViewRepairResult
	var owed []accountViewOwedTarget
	if ops.refresh != nil {
		if err := ops.refresh(); err != nil {
			log.Printf("site account views (%s): not all could be written again; each unit is given the file it has: %v", trigger, err)
		}
	}
	// B2.3: after the net found a mount on the server's own files, no pass
	// enters any namespace again while this Agent runs (the views are still
	// written above, for every unit's next start).
	if accountViewRepairIsOff() {
		return res, nil, nil
	}
	// B3, S6, S7: before anything is bound, the net looks at the files the
	// pass knows now (the two files and the last list's hidden ones); a
	// mount of the repair's there is found, never taken for the owner's.
	net := newAccountViewNet(ops)
	for _, t := range accountViewKnown {
		if !t.Step {
			net.watch(t)
		}
	}
	if !net.look(accountViewNetStart, trigger) {
		return res, nil, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), accountViewRepairTimeout)
	defer cancel()
	settled := &accountViewSettled{}
	// First the units the last pass found, before systemd is asked (the list
	// takes it tens of milliseconds, during which a site reads the real
	// file): each one still running is repaired now; one that ended or was
	// started again is found by the list below, with the units started since.
	// A failure here is tried again there.
	early := map[string]bool{}
	for _, t := range accountViewKnown {
		if t.Step {
			continue // never remembered (the list below has them afresh)
		}
		outcome, _ := repairAccountViewTarget(ops, t)
		if outcome == accountViewRepaired {
			early[t.Name] = true
		}
		if !net.after(outcome, trigger) {
			return res, owed, settled
		}
	}
	var targets []accountViewTarget
	if ops.steps != nil {
		targets = append(targets, ops.steps()...)
	}
	var units []accountViewTarget
	if ops.units != nil {
		listed, err := ops.units(ctx)
		if err != nil {
			log.Printf("site account views (%s): systemd's list of running site units could not be read, so they were not looked at; the next pass looks again: %v", trigger, err)
		}
		settled.listOK = err == nil
		for _, u := range listed {
			if !u.Step {
				units = append(units, u)
				settled.listed = append(settled.listed, u.Name)
			}
		}
		targets = append(targets, units...)
	}
	accountViewKnown = units
	var notYet []string
	for _, t := range targets {
		if net.watch(t) && !net.look(accountViewNetBefore, trigger) {
			return res, owed, settled
		}
		outcome, err := repairAccountViewTarget(ops, t)
		if outcome == accountViewHeld && early[t.Name] {
			outcome = accountViewRepaired
		}
		res.Checked++
		switch outcome {
		case accountViewHeld:
			res.Held++
			if !t.Step {
				settled.held = append(settled.held, t.Name)
			}
		case accountViewRepaired:
			res.Repaired++
			res.Repairs = append(res.Repairs, t.Name)
			if !t.Step {
				settled.repaired = append(settled.repaired, t.Name)
			}
		case accountViewEnded:
			res.Ended++
		case accountViewNotYet:
			res.NotYet++
			notYet = append(notYet, t.Name)
		default:
			res.Failed++
			if accountViewRestartCures(err) {
				res.Owed++
				log.Printf("site account views (%s): %s (process %d) reads the server's real /etc/passwd or /etc/group, and its own copy could not be bound there again: %v", trigger, t.Name, t.PID, err)
				owed = append(owed, accountViewOwedTarget{target: t, reason: err})
			} else {
				log.Printf("site account views (%s): %s (process %d) did not get its own /etc/passwd and /etc/group back in this pass: %v; it is no reason to restart it: the next pass binds them (a rename wakes it, the backstop runs every ten minutes)", trigger, t.Name, t.PID, err)
			}
		}
		if !net.after(outcome, trigger) {
			return res, owed, settled
		}
	}
	if !net.after(accountViewFailed, trigger) {
		return res, owed, settled
	}
	if len(notYet) > 0 {
		log.Printf("site account views (%s): starting or stopping, left as they are: %s (no process of theirs runs as the site's account in a namespace of the unit's own now: their root helpers or systemd's own process run in them); nothing was bound there, nothing is owed, and the next pass looks again",
			trigger, strings.Join(notYet, ", "))
	}
	if res.Repaired > 0 || res.Failed > 0 {
		log.Printf("site account views (%s): %d running site units and steps looked at, %d given their own /etc/passwd and /etc/group again (%s), %d could not be (%d owed a restart), %d held them",
			trigger, res.Checked, res.Repaired, strings.Join(res.Repairs, ", "), res.Failed, res.Owed, res.Held)
	}
	return res, owed, settled
}

// Outcomes of one target.
const (
	accountViewHeld     = "held"
	accountViewRepaired = "repaired"
	accountViewEnded    = "ended"
	accountViewFailed   = "failed"
	// accountViewNotYet: a unit starting or stopping (nothing of it runs in
	// its own namespace now), or a step not yet in its own.
	accountViewNotYet = "starting or stopping"
)

// accountViewRestartCures is the one place that says which failed repair is
// owed a restart (S2): only a failure the next pass cannot cure, because the
// kernel refuses it or the unit's namespace is not as the repair needs it:
// the kernel's refusals (EPERM, EACCES, EINVAL, ENOSYS, EOPNOTSUPP), a
// namespace of another user namespace, a mount on the target that is not the
// checked read-only copy, a target that is not a file. Everything else is
// not: a file replaced again during the repair (ENOENT under the move, no
// mount there when read back), which a site's own panel user can cause at
// will (FTP logins added and removed, SSH switched on and off) and which has
// already woken the next pass; the server's own namespace (a unit starting
// or stopping); an ended process; a view file that could not be opened (the
// next pass writes the views again first, and a restart would not bind a
// missing file either); and anything unknown, which the journal names.
func accountViewRestartCures(err error) bool {
	switch {
	case err == nil,
		errors.Is(err, sandboxbind.ErrTargetReplacedAgain),
		errors.Is(err, sandboxbind.ErrHostNamespace),
		errors.Is(err, sandboxbind.ErrStillRoot),
		errors.Is(err, sandboxbind.ErrPropagatesToServer),
		errors.Is(err, sandboxbind.ErrProcessEnded):
		return false
	case errors.Is(err, sandboxbind.ErrForeignUserNamespace),
		errors.Is(err, sandboxbind.ErrNotTheSource),
		errors.Is(err, sandboxbind.ErrTargetNotAFile):
		return true
	}
	for _, structural := range []syscall.Errno{syscall.EPERM, syscall.EACCES, syscall.EINVAL, syscall.ENOSYS, syscall.EOPNOTSUPP} {
		if errors.Is(err, structural) {
			return true
		}
	}
	return false
}

// openAccountViewTarget holds the process a target is repaired in, or says
// why there is none: a step only when it is still the very process that was
// listed; a unit only in a process of its control group outside the server's
// own namespace (the main process when it qualifies, else the first of the
// group's processes that does).
func openAccountViewTarget(ops accountViewRepairOps, t accountViewTarget) (accountViewProcess, string, error) {
	if t.Step {
		p, err := ops.open(t.PID)
		if errors.Is(err, sandboxbind.ErrProcessEnded) {
			return nil, accountViewEnded, nil
		}
		if err != nil {
			return nil, accountViewFailed, err
		}
		parent, start, err := p.Identity()
		if err != nil || parent != t.Parent || start != t.Start {
			// Ended, or the number now names another process.
			p.Close()
			return nil, accountViewEnded, nil
		}
		if err := p.Enterable(); err != nil {
			p.Close()
			if errors.Is(err, sandboxbind.ErrProcessEnded) {
				return nil, accountViewEnded, nil
			}
			return nil, accountViewNotYet, nil
		}
		return p, "", nil
	}
	candidates := []int{}
	if t.PID > 1 {
		candidates = append(candidates, t.PID)
	}
	if ops.procs != nil && t.ControlGroup != "" {
		for _, pid := range ops.procs(t.ControlGroup) {
			if pid > 1 && pid != t.PID {
				candidates = append(candidates, pid)
			}
		}
	}
	if len(candidates) > accountViewCandidates {
		candidates = candidates[:accountViewCandidates]
	}
	inServer := false
	var lastErr error
	for _, pid := range candidates {
		p, err := ops.open(pid)
		if errors.Is(err, sandboxbind.ErrProcessEnded) {
			continue
		}
		if err != nil {
			lastErr = err
			continue
		}
		if t.ControlGroup != "" {
			cg, err := p.ControlGroup()
			if err != nil || (cg != t.ControlGroup && !strings.HasPrefix(cg, strings.TrimSuffix(t.ControlGroup, "/")+"/")) {
				// Ended, or the number now names another unit's process.
				p.Close()
				continue
			}
		}
		if err := p.Enterable(); err != nil {
			// The server's namespace, or still root (B2.2: systemd's own
			// process of the unit in its set-up, a root helper): the next
			// candidate of the group is looked at.
			p.Close()
			if !errors.Is(err, sandboxbind.ErrProcessEnded) {
				inServer = true
			}
			continue
		}
		return p, "", nil
	}
	switch {
	case inServer:
		return nil, accountViewNotYet, nil
	case lastErr != nil:
		return nil, accountViewFailed, lastErr
	}
	return nil, accountViewEnded, nil
}

// repairAccountViewTarget looks at one target and repairs what is gone.
func repairAccountViewTarget(ops accountViewRepairOps, t accountViewTarget) (string, error) {
	p, outcome, err := openAccountViewTarget(ops, t)
	if p == nil {
		return outcome, err
	}
	defer p.Close()
	// A replacement still going on (the tool renames passwd, then group,
	// subuid, subgid) can take a target away under the move (ENOENT): the
	// table is read again and what is still gone is bound again, at most
	// accountViewRepairTries times.
	var last error
	for try := 0; try < accountViewRepairTries; try++ {
		if try > 0 {
			accountViewRepairSleep(accountViewRepairRetry)
		}
		table, err := p.MountTable()
		if errors.Is(err, sandboxbind.ErrProcessEnded) {
			return accountViewEnded, nil
		}
		if err != nil {
			return accountViewFailed, err
		}
		var lost []sitesandbox.StepBind
		for _, b := range t.Binds {
			if !sandboxbind.HasMountAt(table, b.Target) {
				lost = append(lost, b)
			}
		}
		if len(lost) == 0 {
			if try == 0 {
				return accountViewHeld, nil
			}
			return accountViewRepaired, nil
		}
		last = p.Rebind(lost)
		switch {
		case errors.Is(last, sandboxbind.ErrProcessEnded):
			return accountViewEnded, nil
		case last == nil:
			return accountViewRepaired, nil
		case errors.Is(last, sandboxbind.ErrHostNamespace), errors.Is(last, sandboxbind.ErrStillRoot),
			errors.Is(last, sandboxbind.ErrPropagatesToServer):
			// The walls below the pass (B1, B2.2, B2.1): nothing was moved,
			// nothing is owed; the unit is starting or stopping.
			log.Printf("site account views: %s was not entered now: %v", t.Name, last)
			return accountViewNotYet, nil
		case errors.Is(last, sandboxbind.ErrForeignUserNamespace):
			return accountViewFailed, last // never entered; trying again changes nothing
		}
	}
	return accountViewFailed, last
}

// The repair's retries (seams for the tests).
var (
	accountViewRepairTries = 3
	accountViewRepairRetry = 20 * time.Millisecond
	accountViewRepairSleep = time.Sleep
)

// accountViewBinds reads systemd's BindReadOnlyPaths= value: the words whose
// source lies below the account views' root and whose target is /etc/passwd
// or /etc/group ("-" before an optional source, ":rbind" or other options
// after the target are read past).
func accountViewBinds(value string) []sitesandbox.StepBind {
	var out []sitesandbox.StepBind
	for _, word := range strings.Fields(value) {
		parts := strings.Split(strings.TrimPrefix(word, "-"), ":")
		if len(parts) < 2 {
			continue
		}
		source, target := parts[0], parts[1]
		if (target == "/etc/passwd" || target == "/etc/group") && strings.HasPrefix(source, sitesandbox.AccountViewRoot+"/") && filepath.Clean(source) == source {
			out = append(out, sitesandbox.StepBind{Source: source, Target: target})
		}
	}
	return out
}

// accountViewHiddenFile reports whether a hidden path is a regular file on
// the server now (a seam): only a bind on a single file is detached when the
// file is replaced; a hidden folder's mount stays whatever is renamed in it.
var accountViewHiddenFile = func(path string) bool {
	fi, err := os.Lstat(path)
	return err == nil && fi.Mode().IsRegular()
}

// accountViewHiddenBinds are the hidden single files of a unit or a step
// ("-" before an optional path read past), each to be covered again by
// systemd's node of mode 0 where its cover is gone.
func accountViewHiddenBinds(words []string) []sitesandbox.StepBind {
	var out []sitesandbox.StepBind
	for _, word := range words {
		path := strings.TrimPrefix(word, "-")
		if filepath.IsAbs(path) && filepath.Clean(path) == path && path != "/" && accountViewHiddenFile(path) {
			out = append(out, sitesandbox.StepBind{Source: sandboxbind.HiddenFileNode, Target: path})
		}
	}
	return out
}

// parseAccountViewUnits reads `systemctl show` of several units (blocks
// separated by a blank line) into the running ones that carry the view. The
// main process is kept as systemd names it (0 while there is none); the pass
// chooses the process to look at (openAccountViewTarget).
func parseAccountViewUnits(show string) []accountViewTarget {
	var out []accountViewTarget
	for _, block := range strings.Split(strings.ReplaceAll(show, "\r", ""), "\n\n") {
		props := map[string]string{}
		for _, line := range strings.Split(block, "\n") {
			if k, v, ok := strings.Cut(line, "="); ok {
				props[k] = v
			}
		}
		if props["Id"] == "" || !siteViewRunning(props["ActiveState"]) {
			continue
		}
		binds := accountViewBinds(props["BindReadOnlyPaths"])
		if len(binds) == 0 {
			continue
		}
		binds = append(binds, accountViewHiddenBinds(strings.Fields(props["InaccessiblePaths"]))...)
		pid, _ := strconv.Atoi(props["MainPID"])
		cg := props["ControlGroup"]
		if cg == "" {
			continue // nothing runs in it yet
		}
		if pid < 0 {
			pid = 0
		}
		out = append(out, accountViewTarget{Name: props["Id"], PID: pid, ControlGroup: cg, Binds: binds, FileState: props["UnitFileState"]})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// accountViewRecordedKind: the site view step follows the unit in its record
// (a unit with a file it keeps: a program, an app, a Node.js site, a site's
// own PHP service).
func accountViewRecordedKind(unit string) bool {
	return siteSliceUnitPattern.MatchString(unit) || perSitePHPUnit(unit)
}

var (
	// siteViewRecordMu: the site view step and the repair's owed entries
	// change the step's record one at a time.
	siteViewRecordMu sync.Mutex
	// accountViewRestartTimeout bounds the restart's call: systemctl only
	// queues the job (--no-block) and returns at once.
	accountViewRestartTimeout = 15 * time.Second
	// accountViewRestart asks systemd to restart a running unit once,
	// without waiting for its stop and start (a seam).
	accountViewRestart = func(unit string) error {
		ctx, cancel := context.WithTimeout(context.Background(), accountViewRestartTimeout)
		defer cancel()
		out, err := serviceMutationCommand(ctx, "systemctl", systemctlArgs("--no-block", "try-restart", unit)...).CombinedOutput()
		return hostcmd.Fail("systemd did not take the restart of "+unit, out, err, nil)
	}
	// accountViewOwing are the units whose owed restart is being handled
	// (one at a time per unit: a burst of passes owes it once).
	accountViewOwing   = map[string]bool{}
	accountViewOwingMu sync.Mutex
	// accountViewOwingRuns counts the owed restarts being handled in the
	// background (a test waits for them before it restores a seam they read).
	accountViewOwingRuns sync.WaitGroup
)

// queueAccountViewOwed is the host's owe: the record and the restart run in
// the background, so neither the operation that ran the pass nor the next
// pass waits for them (S1), and a unit already being handled is not handed
// on again. L7 (site_account_view_net.go): a unit the step follows is
// restarted for this at most once in accountViewRestartWindow; a failure
// that lasts beyond a window is named once in Problems now.
func queueAccountViewOwed(t accountViewTarget, reason error) {
	accountViewOwingMu.Lock()
	if accountViewOwing[t.Name] {
		accountViewOwingMu.Unlock()
		return
	}
	if !t.Step && accountViewRecordedKind(t.Name) {
		now := accountViewNow()
		ep := accountViewEpisodes[t.Name]
		if ep == nil {
			ep = &accountViewEpisode{}
			accountViewEpisodes[t.Name] = ep
		}
		if ep.since.IsZero() {
			ep.since = now
		}
		if !ep.named && now.Sub(ep.since) >= accountViewRestartWindow {
			ep.named = true
			log.Printf("site account views: %s has not had its own /etc/passwd and /etc/group bound again since %s, through its restart, and reads the server's real ones: Problems now names it; the next pass tries again: %v", t.Name, ep.since.UTC().Format(time.RFC3339), reason)
		}
		if !ep.restarted.IsZero() && now.Sub(ep.restarted) < accountViewRestartWindow {
			accountViewOwingMu.Unlock()
			log.Printf("site account views: %s is not restarted again for this: a unit is restarted for its own account files at most once in %s (the last at %s); it reads the server's real /etc/passwd and /etc/group until a pass binds them or it starts again: %v", t.Name, accountViewRestartWindow, ep.restarted.UTC().Format(time.RFC3339), reason)
			return
		}
		ep.restarted = now
	}
	accountViewOwing[t.Name] = true
	accountViewOwingMu.Unlock()
	accountViewOwingRuns.Add(1)
	go func() {
		defer accountViewOwingRuns.Done()
		defer func() {
			accountViewOwingMu.Lock()
			delete(accountViewOwing, t.Name)
			accountViewOwingMu.Unlock()
		}()
		oweAccountView(t, reason)
	}()
}

// oweAccountView is the answer to a repair that could not be done for a
// reason the next pass cannot cure (see the file's comment).
func oweAccountView(t accountViewTarget, reason error) {
	if t.Step || !accountViewRecordedKind(t.Name) {
		log.Printf("site account views: %s is not restarted (that would break the work it does); it runs without its own /etc/passwd and /etc/group until it ends, and its next start has them", t.Name)
		return
	}
	lock := addressBlockUnitLock(t.Name)
	siteViewRecordMu.Lock()
	record := readSiteViewRecord()
	record[t.Name] = siteViewEntry{State: siteViewOwed, FileState: t.FileState}
	err := writeSiteViewRecordErr(record)
	siteViewRecordMu.Unlock()
	if err != nil {
		log.Printf("site account views: the restart %s owes could not be recorded: %v", t.Name, err)
	}
	if lock != nil && !lock.TryLock() {
		log.Printf("site account views: an operation on %s is running; it stays owed a restart, which the site view step's next check makes", t.Name)
		return
	}
	rerr := accountViewRestart(t.Name)
	if lock != nil {
		lock.Unlock()
	}
	if rerr != nil {
		log.Printf("site account views: %s was not restarted with its view: %v; it stays owed a restart, which the site view step's next check makes", t.Name, rerr)
		return
	}
	log.Printf("site account views: systemd was asked to restart %s once so that it starts with its own /etc/passwd and /etc/group; the site view step's next check sees it running or names it", t.Name)
	siteViewRecordMu.Lock()
	defer siteViewRecordMu.Unlock()
	record = readSiteViewRecord()
	if entry, ok := record[t.Name]; ok && entry.State == siteViewOwed {
		entry.State = siteViewRestarted
		record[t.Name] = entry
		writeSiteViewRecord(record)
	}
}

// siteViewRecordOwesSomething reports whether the step's record holds an
// entry (the Agent's read tells the Panel to run the step's check).
func siteViewRecordOwesSomething() bool {
	siteViewRecordMu.Lock()
	defer siteViewRecordMu.Unlock()
	return len(readSiteViewRecord()) > 0
}

// accountViewCgroupProcs reads a unit's processes (cgroup v2, then v1's
// systemd hierarchy).
func accountViewCgroupProcs(cgroup string) []int {
	for _, base := range []string{"/sys/fs/cgroup", "/sys/fs/cgroup/systemd"} {
		raw, err := os.ReadFile(filepath.Join(base, filepath.Clean("/"+cgroup), "cgroup.procs"))
		if err != nil {
			continue
		}
		var out []int
		for _, f := range strings.Fields(string(raw)) {
			if pid, err := strconv.Atoi(f); err == nil && pid > 1 {
				out = append(out, pid)
			}
		}
		return out
	}
	return nil
}
