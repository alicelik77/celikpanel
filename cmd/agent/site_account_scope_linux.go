//go:build linux

package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/alicelik/celikpanel/internal/sandboxbind"
	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/sitesandbox"
)

// Where a step with a site's account runs (R4c8, 17 December 2026;
// internal/sandboxbind/runassite_scope_linux.go, docs/SITE-SANDBOX.md §2.3).
//
// A step is never more than the site's scheduled task, in limits too. On a
// server that holds a site's limits (siteSliceHostSupport, the test the tasks
// and the per-site PHP service use) every step runs in a transient scope of
// its own that the step itself joins and proves:
//
//   - the account's site has a slice its programs run in (a unit of the
//     account names Slice=celiksite_<id>.slice): the scope goes into that
//     slice, so the site's memory, CPU and process limits hold for it. If that
//     slice's file is missing, the step is refused (systemd would make an
//     empty slice without limits);
//   - an account no unit of which runs in a site's slice (nobody for a domain
//     without hosting; a new PHP site's sessions folder and configuration
//     check, which run before the site's first unit is written; a site whose
//     programs never ran in a slice): the fixed scope, with a memory and a
//     process limit of its own (sandboxbind.StepFixedMemoryMax,
//     StepFixedTasksMax);
//   - either way no IP network and, where systemd enforces it, no port.
//
// On a server that cannot hold a site's limits (a container without the
// controllers, a development Agent) the step runs as before, without a scope:
// docs/SITE-SANDBOX.md names those servers.
//
// When the command ended, siteAccountEnd kills whatever is still in its scope
// (a program it left behind in a session of its own included); at its start
// the Agent kills what is left in the scopes of steps an earlier Agent ran
// (cleanLeftStepScopes).
//
// Adım her zaman sitenin sınırları içinde: sitenin diliminde kendi kapsamında
// ya da sabit sınırlı kapsamda; IP ağı yok; bittiğinde geride hiçbir şey kalmaz.

// siteAccountScopeHost reports whether this server holds a site's limits.
var siteAccountScopeHost = func() bool { return !systemdUserMode && siteSliceHostSupport() == "" }

// siteAccountDenyPorts reports whether systemd enforces SocketBindDeny= here.
var siteAccountDenyPorts = func() bool {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	return sandboxCaps(ctx).SocketBindEnforced()
}

// siteAccountSliceFile reports whether a site's slice file is there.
var siteAccountSliceFile = func(siteID int) bool {
	file, err := siteSliceFile(siteID)
	if err != nil {
		return false
	}
	info, err := os.Lstat(file)
	return err == nil && info.Mode().IsRegular()
}

// siteAccountUnitPattern: the units of a site that run as its account in its
// slice: its Node.js program (celikapp-<site>), its runtime and service apps
// (celikrt-<app>, celiksvc-<app>: an app's number, not the site's), its PHP
// service, its tasks. The site is read from the unit's Slice=, never from its
// name.
var siteAccountUnitPattern = regexp.MustCompile(`^(?:celikapp|celikrt|celiksvc|` + regexp.QuoteMeta(services.PerSitePHPUnitPrefix) + `)-?[1-9][0-9]{0,9}\.service$|^celikcron-[1-9][0-9]{0,9}-[1-9][0-9]{0,3}\.service$`)

// siteAccountSites reads the unit folders once: the sites in whose slice the
// account's units run. One system account belongs to one site: the account
// is named after the site's domain (services.SiteUsername) and CreateSite
// refuses a site whose account already exists (transport.SiteIdentityExists,
// site_rpc.go), so more than one site here is an owner's edit of a unit.
var siteAccountSites = func(account string) map[int]bool {
	dirs := map[string]bool{perSitePHPUnitDir: true}
	if dir, err := sandboxUnitDir(); err == nil {
		dirs[dir] = true
	}
	out := map[int]bool{}
	for dir := range dirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if !siteAccountUnitPattern.MatchString(e.Name()) || !e.Type().IsRegular() {
				continue
			}
			text := readSmallFile(filepath.Join(dir, e.Name()))
			if siteAccountUnitUser(text) != account {
				continue
			}
			if id, ok := sitesandbox.ParseSliceName(sitesandbox.UnitFileSlice(text)); ok {
				out[id] = true
			}
		}
	}
	return out
}

// siteAccountUnitUser is a unit file's last User= (as systemd reads it).
func siteAccountUnitUser(text string) string {
	user := ""
	for _, line := range strings.Split(text, "\n") {
		if rest, ok := strings.CutPrefix(strings.TrimSpace(line), "User="); ok {
			user = strings.TrimSpace(rest)
		}
	}
	return user
}

// siteAccountScope decides where a step for account runs: the scope's name,
// the slice (a site's, or sandboxbind.StepFixedSlice) and the port rule; all
// empty where the server cannot hold a site's limits. An error is the
// step's refusal (newSiteAccountRefusal).
func siteAccountScope(account string) (scope, slice string, denyPorts bool, err error) {
	if !siteAccountScopeHost() {
		return "", "", false, nil
	}
	raw := make([]byte, 8)
	if _, err := rand.Read(raw); err != nil {
		return "", "", false, fmt.Errorf("a name for the step's scope: %v", err)
	}
	scope = sandboxbind.StepScopePrefix + hex.EncodeToString(raw) + ".scope"
	denyPorts = siteAccountDenyPorts()
	slice = sandboxbind.StepFixedSlice
	if account == sandboxbind.NobodyAccount {
		return scope, slice, denyPorts, nil
	}
	sites := siteAccountSites(account)
	switch {
	case len(sites) > 1:
		nums := make([]int, 0, len(sites))
		for id := range sites {
			nums = append(nums, id)
		}
		sort.Ints(nums)
		ids := make([]string, 0, len(nums))
		for _, id := range nums {
			ids = append(ids, strconv.Itoa(id))
		}
		return "", "", false, newSiteAccountRefusal(fmt.Sprintf("units of more than one site (%s) run as the account %s, so the step does not know whose limits hold for it. "+
			"The server's administrator looks with: grep -l '^User=%s$' /etc/systemd/system/celik*.service ; %s", strings.Join(ids, ", "), account, account, siteAccountAgain))
	case len(sites) == 1:
		for id := range sites {
			if !siteAccountSliceFile(id) {
				return "", "", false, newSiteAccountRefusal(fmt.Sprintf("the site's programs run in %s, but its limits file is missing, so the step would run without the site's limits. "+
					"The server's administrator saves the site's limits again in the panel (Sites, the site, Limits), which writes the file; "+
					"by hand: ls -l /etc/systemd/system/%s ; %s", sitesandbox.SliceName(id), sitesandbox.SliceName(id), siteAccountAgain))
			}
			slice = sitesandbox.SliceName(id)
		}
	}
	return scope, slice, denyPorts, nil
}

// siteAccountScopeWords reads the step's scope and slice from cmd's words
// ("" when it has none).
func siteAccountScopeWords(cmd *exec.Cmd) (scope, slice string) {
	if cmd == nil {
		return "", ""
	}
	for _, word := range cmd.Args {
		if word == "--" {
			break
		}
		if v, ok := strings.CutPrefix(word, "--scope="); ok {
			scope = v
		}
		if v, ok := strings.CutPrefix(word, "--slice="); ok {
			slice = v
		}
	}
	if !sandboxbind.StepScopePattern.MatchString(scope) {
		return "", ""
	}
	return scope, slice
}

// siteAccountScopeWait bounds how long siteAccountEnd waits for the scope to
// be empty.
var siteAccountScopeWait = 10 * time.Second

// siteAccountEnd ends the step of cmd after its Run: everything still in its
// scope (a program the command left behind, in a session of its own too) is
// killed, and the Agent waits until the scope is empty; systemd then removes
// it (CollectMode=inactive-or-failed). Every caller of siteAccountCommand
// calls it after the command ended (success, failure, cancel or time limit).
func siteAccountEnd(cmd *exec.Cmd) {
	scope, slice := siteAccountScopeWords(cmd)
	if scope == "" {
		return
	}
	dir := filepath.Join(siteSliceCgroupRoot, sandboxbind.StepScopeSlice(slice), scope)
	if err := killStepScope(dir); err != nil {
		log.Printf("site step: %s: %v", scope, err)
	}
}

// killStepScope kills every process in the cgroup dir and waits until it is
// empty (a cgroup that is gone is empty).
func killStepScope(dir string) error {
	deadline := time.Now().Add(siteAccountScopeWait)
	for {
		raw, err := os.ReadFile(filepath.Join(dir, "cgroup.procs"))
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		pids := strings.Fields(string(raw))
		if len(pids) == 0 {
			return nil
		}
		// cgroup.kill (kernel 5.14 and newer: every supported system) kills
		// the whole group at once, also a process forking meanwhile; each
		// process is killed by itself too, for an older kernel.
		_ = os.WriteFile(filepath.Join(dir, "cgroup.kill"), []byte("1"), 0)
		for _, p := range pids {
			if pid, err := strconv.Atoi(p); err == nil && pid > 1 {
				_ = syscall.Kill(pid, syscall.SIGKILL)
			}
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("%d processes stay in %s", len(pids), dir)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// cleanLeftStepScopes kills what is left in the scopes of steps an earlier
// Agent ran (it ended while a step ran, or a program a step left behind
// outlived siteAccountEnd's wait). It runs at the Agent's start, before any
// request is served, so no step of this Agent runs yet.
func cleanLeftStepScopes() {
	if !siteAccountScopeHost() {
		return
	}
	slices, err := os.ReadDir(siteSliceCgroupRoot)
	if err != nil {
		return
	}
	for _, s := range slices {
		if !s.IsDir() || (s.Name() != "system.slice" && !strings.HasPrefix(s.Name(), "celiksite_")) {
			continue
		}
		entries, err := os.ReadDir(filepath.Join(siteSliceCgroupRoot, s.Name()))
		if err != nil {
			continue
		}
		for _, e := range entries {
			if e.IsDir() && sandboxbind.StepScopePattern.MatchString(e.Name()) {
				if err := killStepScope(filepath.Join(siteSliceCgroupRoot, s.Name(), e.Name())); err != nil {
					log.Printf("site step: a step scope an earlier Agent left: %v", err)
				} else {
					log.Printf("site step: ended %s/%s, left by an earlier Agent", s.Name(), e.Name())
				}
			}
		}
	}
}
