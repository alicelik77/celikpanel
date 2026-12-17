//go:build linux

package main

// The account view's repair on Linux (R7, 17 December 2026;
// site_account_view_repair.go): the host's seams, the run-as-site steps the
// Agent runs, and the watcher on /etc.

import (
	"context"
	"errors"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/sys/unix"

	"github.com/alicelik/celikpanel/internal/hostcmd"
	"github.com/alicelik/celikpanel/internal/sandboxbind"
	"github.com/alicelik/celikpanel/internal/sitesandbox"
)

// hostAccountViewRepairOps are the pass's host seams.
func hostAccountViewRepairOps() accountViewRepairOps {
	return accountViewRepairOps{
		refresh: func() error {
			_, _, err := refreshSiteAccountViews()
			return err
		},
		units: listAccountViewUnits,
		steps: listAccountViewSteps,
		open: func(pid int) (accountViewProcess, error) {
			p, err := sandboxbind.OpenProcess(pid)
			if err != nil {
				return nil, err
			}
			return p, nil
		},
		procs:   accountViewCgroupProcs,
		owe:     queueAccountViewOwed,
		settle:  settleAccountViewEpisodes,
		server:  sandboxbind.ServerMounts,
		takeOff: sandboxbind.TakeOffServerMount,
	}
}

// accountViewSystemctl asks systemd (its standard output only; a seam),
// through the Agent's one launcher, under the pass's time limit.
var accountViewSystemctl = func(ctx context.Context, args ...string) ([]byte, error) {
	out, err := serviceMutationCommand(ctx, "systemctl", systemctlArgs(args...)...).Output()
	if err != nil {
		return nil, hostcmd.Fail("systemd's list of site units could not be read", out, err, nil)
	}
	return out, nil
}

// listAccountViewUnits: CelikPanel's running units (celik*), then their
// settings in one call; the ones that bind an account view.
func listAccountViewUnits(ctx context.Context) ([]accountViewTarget, error) {
	raw, err := accountViewSystemctl(ctx, "list-units", "--plain", "--no-legend", "--no-pager", "--state=active,activating,deactivating,reloading", "celik*")
	if err != nil {
		return nil, err
	}
	var units []string
	for _, line := range strings.Split(string(raw), "\n") {
		if f := strings.Fields(line); len(f) > 0 && strings.HasPrefix(f[0], "celik") && (strings.HasSuffix(f[0], ".service") || strings.HasSuffix(f[0], ".scope")) {
			units = append(units, f[0])
		}
	}
	if len(units) == 0 {
		return nil, nil
	}
	args := append([]string{"show", "--property=Id,ActiveState,MainPID,ControlGroup,UnitFileState,BindReadOnlyPaths,InaccessiblePaths", "--"}, units...)
	show, err := accountViewSystemctl(ctx, args...)
	if err != nil {
		return nil, err
	}
	return parseAccountViewUnits(string(show)), nil
}

// listAccountViewSteps: the Agent's own children in a mount namespace of
// their own (not the server's) that already run as a site's account (the
// run-as-site step after its drop; before it, the step is root and still
// builds its view, which it reads back itself). Each is listed with its
// parent and start time, read through its held /proc folder; the pass proves
// both again before it repairs the step.
func listAccountViewSteps() []accountViewTarget {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return nil
	}
	me := os.Getpid()
	var out []accountViewTarget
	for _, e := range entries {
		pid, err := strconv.Atoi(e.Name())
		if err != nil || pid <= 1 || pid == me || accountViewParent(pid) != me {
			continue
		}
		p, err := sandboxbind.OpenProcess(pid)
		if err != nil {
			continue
		}
		parent, start, ierr := p.Identity()
		outside := p.OutsideServerNamespace()
		uid, uerr := p.UID()
		p.Close()
		if ierr != nil || parent != me || outside != nil || uerr != nil || uid <= 0 {
			continue
		}
		account, why := accountViewAccountOf(uid)
		if account == "" {
			log.Printf("site account views: the run-as-site step %d (uid %d) is not looked at: %s", pid, uid, why)
			continue
		}
		view, err := sitesandbox.TaskStepView(account)
		if err != nil || len(view.ReadOnlyBinds) == 0 {
			log.Printf("site account views: the run-as-site step %d of %s is not looked at: its view could not be built: %v", pid, account, err)
			continue
		}
		binds := append(append([]sitesandbox.StepBind{}, view.ReadOnlyBinds...), accountViewHiddenBinds(view.Hidden)...)
		out = append(out, accountViewTarget{Name: "run-as-site step " + strconv.Itoa(pid) + " of " + account, PID: pid, Binds: binds, Step: true, Parent: me, Start: start})
	}
	return out
}

// accountViewParent is a process's parent (0 when unread).
func accountViewParent(pid int) int {
	raw, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	if err != nil {
		return 0
	}
	// The name is in parentheses and may hold anything: read after the last ")".
	s := string(raw)
	i := strings.LastIndexByte(s, ')')
	if i < 0 {
		return 0
	}
	f := strings.Fields(s[i+1:])
	if len(f) < 2 {
		return 0
	}
	ppid, _ := strconv.Atoi(f[1])
	return ppid
}

// accountViewAccountOf is the site account a step's uid belongs to, or why
// there is none. Additional FTP and SFTP logins share the site's uid
// (useradd -o -u, ftp_logins.go), so the first /etc/passwd line with the uid
// need not be the site's: the site's account is the one of those names the
// product keeps a view folder for (site_account_view.go writes one for each
// site account and none for a login).
func accountViewAccountOf(uid int) (string, string) {
	raw, err := os.ReadFile(accountViewPasswdSrc)
	if err != nil {
		return "", "the server's account list could not be read: " + err.Error()
	}
	want := strconv.Itoa(uid)
	var names, sites []string
	for _, f := range accountLines(raw) {
		if len(f) != 7 || f[2] != want {
			continue
		}
		names = append(names, f[0])
		if !accountViewNamePattern.MatchString(f[0]) || f[0] == "root" {
			continue
		}
		if fi, err := os.Lstat(filepath.Join(accountViewRoot, f[0])); err == nil && fi.IsDir() {
			sites = append(sites, f[0])
		}
	}
	switch {
	case len(sites) == 1:
		return sites[0], ""
	case len(names) == 0:
		return "", "no account has that uid"
	case len(sites) == 0:
		return "", "none of its accounts (" + strings.Join(names, ", ") + ") is a site account with a view folder"
	}
	return "", "more than one of its accounts has a view folder (" + strings.Join(sites, ", ") + "); which site it is cannot be told"
}

// The watcher's bounds.
var (
	// accountViewBackstop is the pass every ten minutes.
	accountViewBackstop = 10 * time.Minute
	// accountViewWatchFolder is watched (a seam).
	accountViewWatchFolder = "/etc"
)

// startAccountViewWatcher starts the watcher; without inotify the backstop
// still runs. stop ends it and returns once its goroutines have ended (and a
// pass they ran with it); the Agent runs it for its whole life, a test stops
// it before it restores the seams the watcher reads.
func startAccountViewWatcher() (stop func()) {
	folder := accountViewWatchFolder
	// Non-blocking, read through the runtime's poller, so that closing the
	// file ends a read that waits.
	fd, err := unix.InotifyInit1(unix.IN_CLOEXEC | unix.IN_NONBLOCK)
	if err == nil {
		if _, werr := unix.InotifyAddWatch(fd, folder, unix.IN_MOVED_TO|unix.IN_CREATE|unix.IN_DELETE|unix.IN_ONLYDIR); werr != nil {
			unix.Close(fd)
			err = werr
		}
	}
	events := make(chan struct{}, 1)
	done := make(chan struct{})
	var running sync.WaitGroup
	var watch *os.File
	if err != nil {
		log.Printf("site account views: %s cannot be watched (%v); a replaced /etc/passwd or /etc/group is repaired after the Agent's own operations and every %s", folder, err, accountViewBackstop)
	} else {
		watch = os.NewFile(uintptr(fd), "inotify")
		running.Add(1)
		go func() {
			defer running.Done()
			readAccountViewEvents(watch, folder, events, done)
		}()
	}
	backstop := accountViewBackstop
	running.Add(1)
	go func() {
		defer running.Done()
		tick := time.NewTicker(backstop)
		defer tick.Stop()
		for {
			select {
			case <-done:
				return
			case <-events:
				// At once: a site reads the real file until the pass. What
				// comes during a pass waits as one signal (the channel holds
				// one), so a burst makes one more pass, never one per event.
				repairAccountViews("watch")
			case <-tick.C:
				repairAccountViews("backstop")
			}
		}
	}()
	var once sync.Once
	return func() {
		once.Do(func() {
			close(done)
			if watch != nil {
				watch.Close()
			}
			running.Wait()
		})
	}
}

// readAccountViewEvents turns the watch's events on passwd and group (and an
// overflow) into one waiting signal, until the watch ends or done is closed.
func readAccountViewEvents(watch *os.File, folder string, events chan<- struct{}, done <-chan struct{}) {
	buf := make([]byte, 64*1024)
	for {
		n, err := watch.Read(buf)
		if errors.Is(err, unix.EINTR) {
			continue
		}
		if err != nil || n <= 0 {
			select {
			case <-done:
			default:
				log.Printf("site account views: the watch on %s ended (%v); the backstop goes on", folder, err)
			}
			watch.Close()
			return
		}
		if accountViewEventsMatter(buf[:n]) {
			select {
			case events <- struct{}{}:
			default:
			}
		}
	}
}

// accountViewWatchedNames are the names in /etc whose replacement takes a
// unit's mount of one file away: passwd and group (the account view), and
// each hidden path of the one list that lies directly in /etc (subuid and
// subgid, which useradd replaces too, cron.allow and at.allow, which the
// Agent's side doors step writes by rename, and the rest). The pass's own
// files lie in /etc/celikpanel-passwd/<account>/, below the watched folder,
// and wake nothing.
var accountViewWatchedNames = func() map[string]bool {
	names := map[string]bool{"passwd": true, "group": true}
	for _, p := range sitesandbox.SiteHiddenPaths() {
		if filepath.Dir(p) == "/etc" {
			names[filepath.Base(p)] = true
		}
	}
	return names
}()

// accountViewEventsMatter reads inotify events: one of the watched names, or
// a lost event (an overflow).
func accountViewEventsMatter(buf []byte) bool {
	for off := 0; off+unix.SizeofInotifyEvent <= len(buf); {
		mask := uint32(buf[off+4]) | uint32(buf[off+5])<<8 | uint32(buf[off+6])<<16 | uint32(buf[off+7])<<24
		length := int(uint32(buf[off+12]) | uint32(buf[off+13])<<8 | uint32(buf[off+14])<<16 | uint32(buf[off+15])<<24)
		start := off + unix.SizeofInotifyEvent
		end := start + length
		if end > len(buf) {
			return true
		}
		name := strings.TrimRight(string(buf[start:end]), "\x00")
		if mask&unix.IN_Q_OVERFLOW != 0 || accountViewWatchedNames[name] {
			return true
		}
		off = end
	}
	return false
}
