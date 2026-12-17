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
//     namespace of its own, already the site's account), is looked at in its
//     main process's /proc/<pid>/mountinfo; where the mount on /etc/passwd or
//     /etc/group is gone, the account's current file is bound there again,
//     read-only, inside that process's mount namespace, and read back. Every
//     process of a unit shares that namespace, so one repair serves them all
//     (a site's units refuse new namespaces, RestrictNamespaces=yes; a
//     scheduled task and what a run-as-site step runs do not: a namespace
//     such a process made of its own, with a user namespace of its own where
//     the kernel allows one, loses the binds at a replacement like every
//     other and is not repaired, and it could undo a repair there anyway, so
//     a process in it reads the real file until it ends, with the task's run
//     or the step);
//   - the same holds for a single file the unit hides (InaccessiblePaths=):
//     useradd replaces /etc/subuid and /etc/subgid too, and the real ones
//     list every account that has a range, sites included; where such a hide
//     is gone, systemd's own empty node (sandboxbind.HiddenFileNode, mode 0)
//     is bound over the file again the same way;
//   - a unit that holds its view is left as it is (nothing stacks): a view
//     file rewritten while the unit kept its mount reaches it at its next
//     start or at its next repair;
//   - where the repair cannot be done (the kernel refuses, the namespace
//     cannot be entered, the read-back does not hold), a unit of the site
//     view step's kinds is recorded "owed" in the step's record
//     (site-view-restarts.json) and restarted once at once when no operation
//     holds it (otherwise the step's next check restarts it); the step's later
//     check sees it running or names it start_failed in Problems now. A tool
//     step, an install, a scheduled task's run and a run-as-site step are not
//     restarted (that would break the work they do): the journal names each
//     one and it runs without its view until it ends; its next start has it.
//     The journal says why in every case.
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
	"time"

	"github.com/alicelik/celikpanel/internal/sandboxbind"
	"github.com/alicelik/celikpanel/internal/sitesandbox"
)

// accountViewProcess is one running process as the pass sees it (a seam:
// sandboxbind.Process on Linux, a fake in the tests).
type accountViewProcess interface {
	ControlGroup() (string, error)
	MountTable() ([]sandboxbind.MountLine, error)
	Rebind(binds []sitesandbox.StepBind) error
	Close()
}

// accountViewTarget is one running unit or step that carries the view.
type accountViewTarget struct {
	// Name is the unit, or "run-as-site step <pid>".
	Name string
	PID  int
	// ControlGroup is the unit's; the process must still be in it ("" for a
	// step, which the Agent itself started).
	ControlGroup string
	Binds        []sitesandbox.StepBind
	// FileState is the unit's UnitFileState (the site view step's record).
	FileState string
	// Step: a run-as-site step, not a unit.
	Step bool
}

// accountViewRepairOps are the pass's seams.
type accountViewRepairOps struct {
	refresh func() error
	units   func(ctx context.Context) ([]accountViewTarget, error)
	steps   func() []accountViewTarget
	open    func(pid int) (accountViewProcess, error)
	owe     func(t accountViewTarget, reason error)
}

// accountViewRepairResult counts one pass.
type accountViewRepairResult struct {
	Checked, Held, Repaired, Failed, Ended int
	Repairs                                []string
}

var (
	// accountViewRepairMu: one pass at a time.
	accountViewRepairMu sync.Mutex
	// accountViewKnown are the units and steps the last pass listed (under
	// the pass's lock).
	accountViewKnown []accountViewTarget
	// accountViewRepairOn is set in main: the sync trigger and the watcher
	// run nothing before (component tests run no pass of their own unless
	// they ask for it).
	accountViewRepairOn bool
	// accountViewRepairWith is the pass with the host's seams (a seam).
	accountViewRepairWith = func(trigger string) accountViewRepairResult {
		return repairAccountViewsWith(hostAccountViewRepairOps(), trigger)
	}
	// accountViewRepairTimeout bounds systemd's answers in one pass.
	accountViewRepairTimeout = 20 * time.Second
)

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

// repairAccountViewsWith is the pass.
func repairAccountViewsWith(ops accountViewRepairOps, trigger string) accountViewRepairResult {
	accountViewRepairMu.Lock()
	defer accountViewRepairMu.Unlock()
	var res accountViewRepairResult
	if ops.refresh != nil {
		if err := ops.refresh(); err != nil {
			log.Printf("site account views (%s): not all could be written again; each unit is given the file it has: %v", trigger, err)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), accountViewRepairTimeout)
	defer cancel()
	// First the units and steps the last pass found, before systemd is asked (the
	// list takes it tens of milliseconds, during which a site reads the
	// real file): each one still running is repaired now; one that ended or
	// was started again is found by the list below, with the units started
	// since. A failure here is tried again there.
	early := map[string]bool{}
	for _, t := range accountViewKnown {
		if outcome, _ := repairAccountViewTarget(ops, t); outcome == accountViewRepaired {
			early[t.Name] = true
		}
	}
	var targets []accountViewTarget
	if ops.steps != nil {
		targets = append(targets, ops.steps()...)
	}
	if ops.units != nil {
		units, err := ops.units(ctx)
		if err != nil {
			log.Printf("site account views (%s): systemd's list of running site units could not be read, so they were not looked at; the next pass looks again: %v", trigger, err)
		}
		targets = append(targets, units...)
	}
	accountViewKnown = targets
	for _, t := range targets {
		outcome, err := repairAccountViewTarget(ops, t)
		if outcome == accountViewHeld && early[t.Name] {
			outcome = accountViewRepaired
		}
		res.Checked++
		switch outcome {
		case accountViewHeld:
			res.Held++
		case accountViewRepaired:
			res.Repaired++
			res.Repairs = append(res.Repairs, t.Name)
		case accountViewEnded:
			res.Ended++
		default:
			res.Failed++
			log.Printf("site account views (%s): %s (process %d) reads the server's real /etc/passwd or /etc/group, and its own copy could not be bound there again: %v", trigger, t.Name, t.PID, err)
			if ops.owe != nil {
				ops.owe(t, err)
			}
		}
	}
	if res.Repaired > 0 || res.Failed > 0 {
		log.Printf("site account views (%s): %d running site units and steps looked at, %d given their own /etc/passwd and /etc/group again (%s), %d could not be, %d held them",
			trigger, res.Checked, res.Repaired, strings.Join(res.Repairs, ", "), res.Failed, res.Held)
	}
	return res
}

// Outcomes of one target.
const (
	accountViewHeld     = "held"
	accountViewRepaired = "repaired"
	accountViewEnded    = "ended"
	accountViewFailed   = "failed"
)

// repairAccountViewTarget looks at one target and repairs what is gone.
func repairAccountViewTarget(ops accountViewRepairOps, t accountViewTarget) (string, error) {
	p, err := ops.open(t.PID)
	if errors.Is(err, sandboxbind.ErrProcessEnded) {
		return accountViewEnded, nil
	}
	if err != nil {
		return accountViewFailed, err
	}
	defer p.Close()
	if t.ControlGroup != "" {
		cg, err := p.ControlGroup()
		if errors.Is(err, sandboxbind.ErrProcessEnded) {
			return accountViewEnded, nil
		}
		if err != nil {
			return accountViewFailed, err
		}
		if cg != t.ControlGroup && !strings.HasPrefix(cg, strings.TrimSuffix(t.ControlGroup, "/")+"/") {
			// The number now names another process: the unit's ended.
			return accountViewEnded, nil
		}
	}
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
		if errors.Is(last, sandboxbind.ErrProcessEnded) {
			return accountViewEnded, nil
		}
		if last == nil {
			return accountViewRepaired, nil
		}
		if errors.Is(last, sandboxbind.ErrForeignUserNamespace) {
			break // never entered; trying again changes nothing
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
		if (target == "/etc/passwd" || target == "/etc/group") && strings.HasPrefix(source, sitesandbox.AccountViewRoot+"/") && !strings.Contains(source, "/../") {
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
// separated by a blank line) into the running ones that carry the view.
func parseAccountViewUnits(show string, readProcs func(cgroup string) []int) []accountViewTarget {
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
		if pid <= 0 && cg != "" && readProcs != nil {
			if procs := readProcs(cg); len(procs) > 0 {
				pid = procs[0]
			}
		}
		if pid <= 1 || cg == "" {
			continue // nothing runs in it yet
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
	// accountViewRestart restarts a running unit once (a seam).
	accountViewRestart = func(unit string) error {
		_, err := appUnitSystemctl(systemctlArgs("try-restart", unit)...)
		return err
	}
)

// oweAccountView is the pass's answer to a repair that could not be done (see
// the file's comment).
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
	if lock != nil {
		defer lock.Unlock()
	}
	if rerr := accountViewRestart(t.Name); rerr != nil {
		log.Printf("site account views: %s did not restart with its view: %v; it stays owed a restart", t.Name, rerr)
		return
	}
	log.Printf("site account views: %s was restarted once so that it starts with its own /etc/passwd and /etc/group; the site view step's next check sees it running or names it", t.Name)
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
