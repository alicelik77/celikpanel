package main

import (
	"bytes"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/sitesandbox"
	"github.com/alicelik/celikpanel/internal/transport"
)

// reachHost is a fake server for the reach table's writer: its files in a
// test folder, nft and systemctl recorded, and the LOADED table's two
// CelikPanel sets kept as nft would keep them (a file load replaces them;
// "add element" and "delete element" lines change them).
type reachHost struct {
	dir        string
	calls      []string
	stdins     []string
	loaded     bool
	loadedUIDs map[string]bool
	loadedOwn  map[string]bool
	refuse     map[string]string // an nft argument line -> nft's words when it refuses
	refuseOnce map[string]string // the same, for the next call only
	enabled    string
	enableFail bool
	timer      string
	listeners  map[[2]int]bool
	unresolved map[string]bool
	names      map[string]int
	// lists: what "nft list set inet celikpanel_reach <set>" prints.
	lists map[string]string
}

var reachTestElement = regexp.MustCompile(`^(add|delete) element inet celikpanel_reach ([a-z_]+) \{ (.*) \}$`)

func newReachHost(t *testing.T) *reachHost {
	t.Helper()
	h := &reachHost{dir: t.TempDir(), refuse: map[string]string{}, refuseOnce: map[string]string{}, enabled: "enabled", listeners: map[[2]int]bool{}, unresolved: map[string]bool{},
		loadedUIDs: map[string]bool{}, loadedOwn: map[string]bool{}, lists: map[string]string{},
		names: map[string]int{"shop_test": 1012, "app_test": 1013, "blog_test": 1014, "new_test": 1020, "other_test": 1021}}
	for _, d := range []string{"lib", "units", "etc", "state", "run"} {
		if err := os.MkdirAll(filepath.Join(h.dir, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	saved := []func(){}
	keep := func(restore func()) { saved = append(saved, restore) }
	egressDir, unitDirFn, ledger, model, owner, lock := sandboxEgressDir, sandboxUnitDir, sandboxLedgerPath, reachModelPath, reachOwnerDir, reachLockPath
	nft, supported, loaded, listeners, lookup, lookupName, systemctl := reachNFT, reachSupported, reachLoaded, reachListeners, reachLookupSite, reachLookupName, appUnitSystemctl
	ensure, forget, addDB := reachEnsurePorts, reachForgetPorts, reachAddDatabasePorts
	facts := reachHostFacts
	keep(func() { reachHostFacts = facts })
	byUID := reachLookupUID
	keep(func() { reachLookupUID = byUID })
	reachLookupUID = func(uid int) (string, error) {
		for name, id := range h.names {
			if id == uid {
				return name, nil
			}
		}
		return "", errors.New("unknown uid")
	}
	reachHostFacts = func() reachFacts {
		return reachFacts{Resolvers: []string{"127.0.0.53"}, UnprivilegedStart: 1024, UnprivilegedKnown: true}
	}
	keep(func() { reachClock = time.Now })
	keep(func() {
		sandboxEgressDir, sandboxUnitDir, sandboxLedgerPath, reachModelPath, reachOwnerDir, reachLockPath = egressDir, unitDirFn, ledger, model, owner, lock
		reachNFT, reachSupported, reachLoaded, reachListeners, reachLookupSite, reachLookupName, appUnitSystemctl = nft, supported, loaded, listeners, lookup, lookupName, systemctl
		reachEnsurePorts, reachForgetPorts, reachAddDatabasePorts = ensure, forget, addDB
	})
	t.Cleanup(func() {
		for _, restore := range saved {
			restore()
		}
	})
	sandboxEgressDir = filepath.Join(h.dir, "lib")
	sandboxUnitDir = func() (string, error) { return filepath.Join(h.dir, "units"), nil }
	sandboxLedgerPath = filepath.Join(h.dir, "state", "native-files.json")
	reachModelPath = filepath.Join(h.dir, "state", "reach-model.json")
	reachOwnerDir = filepath.Join(h.dir, "etc")
	reachLockPath = filepath.Join(h.dir, "run", "celikpanel-reach.lock")
	reachEnsurePorts, reachForgetPorts, reachAddDatabasePorts = reachEnsurePortsOnHost, reachForgetPortsOnHost, reachAddDatabasePortsOnHost
	reachLoaded = loaded // the real reader, over the fake nft below
	reachSupported = func() bool { return true }
	reachListeners = func() map[[2]int]bool { return h.listeners }
	reachLookupName = func(name string) (reachAccount, error) {
		if uid, ok := h.names[name]; ok {
			return reachAccount{Name: name, UID: uid}, nil
		}
		return reachAccount{}, errors.New("the account " + name + " could not be read")
	}
	reachLookupSite = func(site transport.ReachSiteRecord) (reachAccount, error) {
		if h.unresolved[site.Domain] {
			return reachAccount{}, errors.New("the account does not belong to this site")
		}
		return reachAccount{Name: strings.ReplaceAll(site.Domain, ".", "_"), UID: 1000 + site.DomainID}, nil
	}
	reachNFT = func(stdin string, args ...string) ([]byte, error) {
		line := strings.Join(args, " ")
		h.calls = append(h.calls, "nft "+line)
		h.stdins = append(h.stdins, stdin)
		if words, ok := h.refuse[line]; ok {
			return []byte(words), errors.New("exit status 1")
		}
		if words, ok := h.refuseOnce[line]; ok {
			delete(h.refuseOnce, line)
			return []byte(words), errors.New("exit status 1")
		}
		switch {
		case len(args) == 2 && args[0] == "-f" && args[1] == reachFilePath():
			// One transaction: the file's sets replace the loaded ones.
			els, err := reachFileElements(reachFilePath())
			if err != nil {
				return []byte(err.Error()), err
			}
			h.loaded, h.loadedUIDs, h.loadedOwn = true, map[string]bool{}, map[string]bool{}
			for el := range els[sitesandbox.ReachSiteSet] {
				h.loadedUIDs[el] = true
			}
			for el := range els[sitesandbox.ReachOwnSet] {
				h.loadedOwn[el] = true
			}
		case len(args) == 2 && args[0] == "-f" && args[1] == "-":
			if !h.loaded {
				return []byte("Error: No such file or directory; did you mean table 'celikpanel_egress' in family inet?\n"), errors.New("exit status 1")
			}
			for _, l := range strings.Split(strings.TrimSpace(stdin), "\n") {
				m := reachTestElement.FindStringSubmatch(l)
				if m == nil {
					continue
				}
				for _, el := range strings.Split(m[3], ", ") {
					set := map[string]map[string]bool{sitesandbox.ReachSiteSet: h.loadedUIDs, sitesandbox.ReachOwnSet: h.loadedOwn}[m[2]]
					if set == nil {
						continue
					}
					if m[1] == "add" {
						set[el] = true
					} else {
						delete(set, el)
					}
				}
			}
		case len(args) == 5 && args[0] == "list" && args[1] == "set":
			return []byte(h.lists[args[4]]), nil
		case len(args) >= 3 && args[0] == "list" && args[1] == "chain":
			if !h.loaded {
				return []byte("Error: No such file or directory\nlist chain inet celikpanel_reach output\n"), errors.New("exit status 1")
			}
			return []byte("table inet celikpanel_reach {\n\tchain output {\n\t\tmeta skuid != @site_uids accept\n\t}\n}\n"), nil
		}
		return nil, nil
	}
	appUnitSystemctl = func(args ...string) ([]byte, error) {
		h.calls = append(h.calls, "systemctl "+strings.Join(args, " "))
		h.stdins = append(h.stdins, "")
		if len(args) > 0 && args[0] == "is-enabled" {
			// N-M6, N-M8: the guard's timer answers apart when a test says so.
			if len(args) > 1 && args[1] == sitesandbox.ReachGuardTimer && h.timer != "" {
				return []byte(h.timer + "\n"), nil
			}
			return []byte(h.enabled + "\n"), nil
		}
		if len(args) > 0 && args[0] == "enable" {
			if h.enableFail {
				return []byte("Failed to enable unit\n"), errors.New("exit status 1")
			}
			h.enabled = "enabled"
		}
		return nil, nil
	}
	return h
}

func (h *reachHost) has(call string) int {
	for i, c := range h.calls {
		if c == call {
			return i
		}
	}
	return -1
}

func (h *reachHost) hasPrefix(prefix string) bool {
	for _, c := range h.calls {
		if strings.HasPrefix(c, prefix) {
			return true
		}
	}
	return false
}

func (h *reachHost) unitPath() string { return filepath.Join(h.dir, "units", sitesandbox.ReachUnit) }

func reachRecords() *transport.ReachSyncRequest {
	return &transport.ReachSyncRequest{
		Sites: []transport.ReachSiteRecord{
			{SubscriptionID: 1, DomainID: 12, Domain: "shop.test", Ports: []int{3001}},
			{SubscriptionID: 1, DomainID: 13, Domain: "app.test", Ports: []int{21000, 21001}},
			{SubscriptionID: 2, DomainID: 14, Domain: "blog.test"},
		},
		DatabasePorts: []int{3306, 5432},
		Install:       true,
	}
}

func fileText(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile(reachFilePath())
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// TestReachKernelSettingsFollowed (second boundary review S-1, M-6): the
// file is rendered for net.ipv4.tcp_syncookies and
// net.ipv4.ip_unprivileged_port_start as they are when it is written; at 2
// the socketless drop is left out and the state says so; a value that
// changes after the load makes the read say the file is stale (the read
// changes nothing), and the next sync writes and loads it for the new value.
func TestReachKernelSettingsFollowed(t *testing.T) {
	h := newReachHost(t)
	facts := reachFacts{Resolvers: []string{"127.0.0.53"}, UnprivilegedStart: 1024, UnprivilegedKnown: true}
	reachHostFacts = func() reachFacts { return facts }
	drop := `counter name "synack_nosocket_dropped" drop`
	loads := func() int {
		n := 0
		for _, c := range h.calls {
			if c == "nft -f "+reachFilePath() {
				n++
			}
		}
		return n
	}

	// tcp_syncookies 1: the drop is there; nothing to say.
	state := syncReach(reachRecords())
	if state.State != transport.ReachInPlace || state.SynCookiesAlways || !strings.Contains(fileText(t), drop) {
		t.Fatalf("tcp_syncookies 1: %+v\n%s", state, fileText(t))
	}
	if read := readReachState(); read.RenderStale || read.SynCookiesAlways {
		t.Fatalf("tcp_syncookies 1, read: %+v", read)
	}

	// Set to 2 after the load: the read says so and that the file is stale,
	// and writes and loads nothing.
	facts.SynCookiesAlways = true
	before, written := loads(), fileText(t)
	read := readReachState()
	if !read.RenderStale || !read.SynCookiesAlways || loads() != before || fileText(t) != written {
		t.Fatalf("tcp_syncookies 2 after the load, read: %+v (loads %d -> %d)", read, before, loads())
	}
	// The sync renders without the drop and loads it; the read is quiet.
	state = syncReach(reachRecords())
	if state.State != transport.ReachInPlace || !state.SynCookiesAlways || strings.Contains(fileText(t), drop) || loads() != before+1 {
		t.Fatalf("tcp_syncookies 2, sync: %+v\n%s", state, fileText(t))
	}
	if read := readReachState(); read.RenderStale || !read.SynCookiesAlways {
		t.Fatalf("tcp_syncookies 2, read after the sync: %+v", read)
	}

	// Back to 1: stale again, and the sync puts the drop back.
	facts.SynCookiesAlways = false
	if read := readReachState(); !read.RenderStale || read.SynCookiesAlways {
		t.Fatalf("tcp_syncookies back to 1, read: %+v", read)
	}
	if state := syncReach(reachRecords()); !strings.Contains(fileText(t), "tcp sport 1024-65535 fib daddr type { local, anycast } "+drop) || state.SynCookiesAlways {
		t.Fatalf("tcp_syncookies back to 1, sync: %+v\n%s", state, fileText(t))
	}

	// ip_unprivileged_port_start lowered after the load (M-6): stale; the
	// sync moves the guard's start with it.
	facts.UnprivilegedStart = 80
	if read := readReachState(); !read.RenderStale {
		t.Fatalf("ip_unprivileged_port_start 80 after the load, read: %+v", read)
	}
	syncReach(reachRecords())
	if !strings.Contains(fileText(t), "tcp sport 80-65535 fib daddr type") {
		t.Fatalf("ip_unprivileged_port_start 80, sync:\n%s", fileText(t))
	}
	if read := readReachState(); read.RenderStale {
		t.Fatalf("ip_unprivileged_port_start 80, read after the sync: %+v", read)
	}

	// A file the owner changed is theirs: never stale, whatever the kernel.
	if err := os.WriteFile(reachFilePath(), []byte(fileText(t)+"# the owner's line\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	facts.SynCookiesAlways = true
	if read := readReachState(); read.RenderStale || !read.FileKept {
		t.Fatalf("the owner's file: %+v", read)
	}
}

// TestReachSyncOnePortOneAccount (second boundary review M-4): records that
// name one port for two sites give it to one account - the one the earlier
// record of the Agent gave it to, else the site first in the Panel's records
// - and the other gets the port-taken line, never both entries.
func TestReachSyncOnePortOneAccount(t *testing.T) {
	h := newReachHost(t)
	req := reachRecords()
	req.Sites[2].Ports = []int{3001, 4000} // blog.test names shop.test's port too
	state := syncReach(req)
	text := fileText(t)
	if state.State != transport.ReachInPlace || !strings.Contains(text, "1012 . 3001") || strings.Contains(text, "1014 . 3001") || !strings.Contains(text, "1014 . 4000") {
		t.Fatalf("both records name 3001: %+v\n%s", state, text)
	}
	if r := state.LastRefused; r == nil || r.Account != "blog_test" || r.Cause != transport.ReachCausePortHeld || len(r.Ports) != 1 || r.Ports[0] != 3001 || strings.Contains(r.Detail, "shop") {
		t.Fatalf("the port-taken line: %+v", state.LastRefused)
	}
	if !h.loadedOwn["1012 . 3001"] || h.loadedOwn["1014 . 3001"] {
		t.Fatalf("the loaded table: %v", h.loadedOwn)
	}
	// Fourth fix round (N-M11): blog.test's start does not take it either -
	// refused with the port-taken words - and the next sync keeps it with
	// shop.test: no flipping back and forth.
	var held errReachPortHeld
	if err := reachEnsurePorts(reachAccount{Name: "blog_test", UID: 1014}, 3001); !errors.As(err, &held) || held.holder != transport.ReachHolderSite || strings.Contains(err.Error(), "shop") {
		t.Fatalf("the later record's start: %v", err)
	}
	if !h.loadedOwn["1012 . 3001"] || h.loadedOwn["1014 . 3001"] {
		t.Fatalf("the start took it: %v", h.loadedOwn)
	}
	syncReach(req)
	if text := fileText(t); !strings.Contains(text, "1012 . 3001") || strings.Contains(text, "1014 . 3001") || !h.loadedOwn["1012 . 3001"] || h.loadedOwn["1014 . 3001"] {
		t.Fatalf("after the refused start's sync: %v\n%s", h.loadedOwn, text)
	}
	// The same uid under an earlier name is the same account: its start is
	// not refused, and the earlier name's entry leaves the record only.
	renamed, _ := loadReachModel()
	renamed.Sites = append(renamed.Sites, reachModelSite{Account: "shop_old", UID: 1012, Ports: []int{3005}})
	if err := saveReachModel(renamed); err != nil {
		t.Fatal(err)
	}
	if err := reachEnsurePorts(reachAccount{Name: "shop_test", UID: 1012}, 3005); err != nil || !h.loadedOwn["1012 . 3005"] {
		t.Fatalf("the same uid: %v %v", err, h.loadedOwn)
	}
	if m, _ := loadReachModel(); m.site("shop_old") != nil && containsReachPort(m.site("shop_old").Ports, 3005) {
		t.Fatalf("the earlier name keeps it: %+v", m.Sites)
	}

	// The Agent's earlier record gave 3001 to blog.test: it keeps it, though
	// shop.test comes first in the records.
	model, _ := loadReachModel()
	for i := range model.Sites {
		switch model.Sites[i].Account {
		case "shop_test":
			model.Sites[i].Ports = nil
		case "blog_test":
			model.Sites[i].Ports = []int{3001, 4000}
		}
	}
	model.Refused = nil
	if err := saveReachModel(model); err != nil {
		t.Fatal(err)
	}
	state = syncReach(req)
	text = fileText(t)
	if !strings.Contains(text, "1014 . 3001") || strings.Contains(text, "1012 . 3001") {
		t.Fatalf("the earlier holder keeps it:\n%s", text)
	}
	if r := state.LastRefused; r == nil || r.Account != "shop_test" || r.Ports[0] != 3001 {
		t.Fatalf("the port-taken line names the other: %+v", state.LastRefused)
	}

	// The records name it once again: nothing is left out.
	req.Sites[2].Ports = []int{4000}
	syncReach(req)
	if text := fileText(t); !strings.Contains(text, "1012 . 3001") || strings.Contains(text, "1014 . 3001") {
		t.Fatalf("named once:\n%s", text)
	}
}

// TestReachNewSiteAccountRefusedOnlyWhileOn (R4a second fix round, M-8): a
// new site's account that cannot be put in the table while it is ON (put in
// place, not turned off) is an error, and CreateSite refuses the site; when
// the table is not installed or the owner turned it off, the site is made as
// before and the record holds the account.
func TestReachNewSiteAccountRefusedOnlyWhileOn(t *testing.T) {
	h := newReachHost(t)
	refused := "Error: Could not process rule: No buffer space available\n"
	// Not installed yet (a table loaded anyway refuses): made.
	h.loaded = true
	h.refuse["-f -"] = refused
	if err := reachSiteAccount("new_test", false); err != nil {
		t.Fatalf("not installed: %v", err)
	}
	if m, _ := loadReachModel(); m.site("new_test") == nil {
		t.Fatalf("not installed: the record lacks the new account: %+v", m.Sites)
	}
	delete(h.refuse, "-f -")

	// On: a refused entry and an account that cannot be read refuse the site.
	syncReach(reachRecords())
	h.refuse["-f -"] = refused
	if err := reachSiteAccount("new_test", false); err == nil {
		t.Fatal("the table is on and refused the entry, and the site was made")
	}
	if err := reachSiteAccount("unknown_test", false); err == nil {
		t.Fatal("the table is on and the account cannot be read, and the site was made")
	}
	// On, and the table flushed (not loaded): the file and the record hold
	// it, nothing refuses.
	delete(h.refuse, "-f -")
	h.loaded = false
	if err := reachSiteAccount("other_test", false); err != nil {
		t.Fatalf("on, not loaded: %v", err)
	}
	if !strings.Contains(fileText(t), "1021") {
		t.Fatalf("on, not loaded: the file lacks the new account:\n%s", fileText(t))
	}

	// Turned off by the owner (still loaded and refusing): made as before.
	h.loaded, h.enabled = true, "disabled"
	h.refuse["-f -"] = refused
	if err := reachSiteAccount("unknown_test", false); err != nil {
		t.Fatalf("turned off: %v", err)
	}

	// On and accepted: the entry is in the loaded table.
	delete(h.refuse, "-f -")
	h.enabled = "enabled"
	if err := reachSiteAccount("new_test", false); err != nil || !h.loadedUIDs["1020"] {
		t.Fatalf("on and accepted: %v, %v", err, h.loadedUIDs)
	}
}

// TestReachSyncInstallsBaseThenOwner: the step writes CelikPanel's file
// (checked by nft before it replaces anything), loads it, creates the
// owner's file once, writes and enables the boot unit, and loads the
// owner's file as the second step.
func TestReachSyncInstallsBaseThenOwner(t *testing.T) {
	h := newReachHost(t)
	state := syncReach(reachRecords())
	if state.State != transport.ReachInPlace || state.LoadError != "" || state.OwnerError != "" {
		t.Fatalf("state: %+v", state)
	}
	text := fileText(t)
	// Root alone reads it (review A, minor): it names every site's account.
	if info, err := os.Stat(reachFilePath()); err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("the file's mode: %v %v", info.Mode(), err)
	}
	if !strings.Contains(text, "add element inet celikpanel_reach dns_v4 { 127.0.0.53 }\n") || strings.Contains(text, "127.0.0.0/8") {
		t.Fatalf("the DNS set from the host's resolvers:\n%s", text)
	}
	if !strings.HasPrefix(text, "#") || !strings.Contains(text, "add element inet celikpanel_reach own_ports { 1012 . 3001, 1013 . 21000, 1013 . 21001 }\n") ||
		!strings.Contains(text, "add element inet celikpanel_reach site_uids { 1012, 1013, 1014 }\n") || !strings.Contains(text, "3306, 5432 }") {
		t.Fatalf("the file:\n%s", text)
	}
	owner, err := os.ReadFile(reachOwnerFilePath())
	if err != nil || string(owner) != sitesandbox.ReachOwnerTemplate() {
		t.Fatalf("the owner's file: %v\n%s", err, owner)
	}
	unit, err := os.ReadFile(h.unitPath())
	if err != nil || !strings.Contains(string(unit), sitesandbox.ReachUnitText()) {
		t.Fatalf("the unit: %v\n%s", err, unit)
	}
	check, base, ownerLoad := h.has("nft --check -f "+reachFilePath()), h.has("nft -f "+reachFilePath()), h.has("nft -f "+reachOwnerFilePath())
	enable := h.has("systemctl enable " + sitesandbox.ReachUnit)
	if check < 0 || base < 0 || ownerLoad < 0 || enable < 0 || !(check < base && base < ownerLoad) {
		t.Fatalf("order of the steps: %q", h.calls)
	}
	if h.has("systemctl enable --now "+sitesandbox.ReachUnit) >= 0 {
		t.Fatal("the unit is enabled for boot only; the table was loaded directly")
	}
	model, err := loadReachModel()
	if err != nil || !model.Installed || !model.EnabledOnce || !model.GuardEnabledOnce || len(model.Sites) != 3 {
		t.Fatalf("record: %+v %v", model, err)
	}
	if !h.loadedOwn["1013 . 21001"] || !h.loadedUIDs["1014"] {
		t.Fatalf("loaded: %v %v", h.loadedUIDs, h.loadedOwn)
	}
	// The table's own guard (decision D-2): its script, unit and timer are
	// written and the timer is enabled and started, after the units' reload.
	for path, body := range h.guardFiles() {
		raw, err := os.ReadFile(path)
		if err != nil || !strings.Contains(string(raw), body) {
			t.Fatalf("the guard's %s: %v\n%s", path, err, raw)
		}
	}
	reload, timer := h.has("systemctl daemon-reload"), h.has("systemctl enable --now "+sitesandbox.ReachGuardTimer)
	if reload < 0 || timer < reload {
		t.Fatalf("the guard's timer: %q", h.calls)
	}
}

// guardFiles are the reach guard's files in the test folder with CelikPanel's
// text for each.
func (h *reachHost) guardFiles() map[string]string {
	return map[string]string{
		filepath.Join(h.dir, "lib", "reach-guard.sh"):              sitesandbox.ReachGuardScriptText(),
		filepath.Join(h.dir, "units", sitesandbox.ReachGuardUnit):  sitesandbox.ReachGuardServiceText(),
		filepath.Join(h.dir, "units", sitesandbox.ReachGuardTimer): sitesandbox.ReachGuardTimerText(),
	}
}

// TestReachGuardPutInPlaceOnce (decision D-2): the guard is put in place and
// its timer started once; afterwards a guard file the owner removed is not
// made again, a guard file the owner changed is kept, the timer is not
// enabled again - until the administrator's "Turn on again", which writes
// and starts it again. A record without the mark (an earlier build of this
// branch) gets the guard at the next step.
func TestReachGuardPutInPlaceOnce(t *testing.T) {
	h := newReachHost(t)
	syncReach(reachRecords())
	timer := filepath.Join(h.dir, "units", sitesandbox.ReachGuardTimer)
	script := filepath.Join(h.dir, "lib", "reach-guard.sh")
	if err := os.Remove(timer); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(script, []byte("# the owner's own guard\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	h.calls = nil
	if state := syncReach(reachRecords()); state.State != transport.ReachInPlace {
		t.Fatalf("%+v", state)
	}
	if _, err := os.Stat(timer); !errors.Is(err, os.ErrNotExist) || h.has("systemctl enable --now "+sitesandbox.ReachGuardTimer) >= 0 {
		t.Fatalf("the owner's removed timer came back: %q", h.calls)
	}
	if raw := mustRead(t, script); string(raw) != "# the owner's own guard\nexit 0\n" {
		t.Fatalf("the owner's guard was overwritten:\n%s", raw)
	}
	req := reachRecords()
	req.TurnOn = true
	h.calls = nil
	if state := syncReach(req); state.State != transport.ReachInPlace {
		t.Fatalf("%+v", state)
	}
	if _, err := os.Stat(timer); err != nil || h.has("systemctl enable --now "+sitesandbox.ReachGuardTimer) < 0 {
		t.Fatalf("Turn on again did not put the timer back: %v %q", err, h.calls)
	}
	// An earlier build's record (no mark): the next step starts the timer.
	model, _ := loadReachModel()
	model.GuardEnabledOnce = false
	if err := saveReachModel(model); err != nil {
		t.Fatal(err)
	}
	h.calls = nil
	syncReach(reachRecords())
	if h.has("systemctl enable --now "+sitesandbox.ReachGuardTimer) < 0 {
		t.Fatalf("a record without the mark did not get the guard: %q", h.calls)
	}
	// The owner turned the table off: the guard is not touched.
	h.enabled, h.calls = "disabled", nil
	syncReach(reachRecords())
	if h.hasPrefix("systemctl enable") {
		t.Fatalf("an off table's guard was enabled: %q", h.calls)
	}
}

// TestReachOwnerFileBrokenKeepsBase: a broken owner's file never leaves the
// server without the base table; its first line is reported.
func TestReachOwnerFileBrokenKeepsBase(t *testing.T) {
	h := newReachHost(t)
	if err := os.WriteFile(filepath.Join(h.dir, "etc", "allow.nft"), []byte("add elemnt inet celikpanel_reach owner_any { 9300 }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	h.refuse["-f "+reachOwnerFilePath()] = "/etc/celikpanel-reach/allow.nft:1:12-15: Error: syntax error, unexpected inet\nadd elemnt inet\n"
	state := syncReach(reachRecords())
	if state.State != transport.ReachInPlace || !h.loaded {
		t.Fatalf("the base table must be loaded: %+v", state)
	}
	if state.OwnerError != "/etc/celikpanel-reach/allow.nft:1:12-15: Error: syntax error, unexpected inet" {
		t.Fatalf("owner error: %q", state.OwnerError)
	}
	raw, _ := os.ReadFile(reachOwnerFilePath())
	if string(raw) != "add elemnt inet celikpanel_reach owner_any { 9300 }\n" {
		t.Fatalf("the owner's file was changed:\n%s", raw)
	}
}

// TestReachBaseRefusedPutsBack: nft refuses the new text: the earlier file
// stays (none, at a first install), nothing is loaded, nft's first line is
// the reason; the record does not say "installed".
func TestReachBaseRefusedPutsBack(t *testing.T) {
	h := newReachHost(t)
	h.refuse["--check -f "+reachFilePath()] = "reach.nft:62:3-20: Error: Could not process rule: No such file or directory\n"
	state := syncReach(reachRecords())
	if state.State != transport.ReachNotInstalled || !strings.Contains(state.LoadError, "No such file or directory") {
		t.Fatalf("state: %+v", state)
	}
	if _, err := os.Stat(reachFilePath()); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("a refused first file must not stay: %v", err)
	}
	if h.has("nft -f "+reachFilePath()) >= 0 || h.loaded {
		t.Fatal("a refused file was loaded")
	}
	if model, _ := loadReachModel(); model.Installed {
		t.Fatal("the record says installed")
	}
}

// TestReachSyncWithoutInstall: before the step installs it, a sync only
// records (an update that returns by itself leaves no table behind).
func TestReachSyncWithoutInstall(t *testing.T) {
	h := newReachHost(t)
	req := reachRecords()
	req.Install = false
	state := syncReach(req)
	if state.State != transport.ReachNotInstalled || h.hasPrefix("nft -f") || h.hasPrefix("systemctl") {
		t.Fatalf("state %+v, calls %q", state, h.calls)
	}
	if _, err := os.Stat(reachFilePath()); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("a file was written before the step")
	}
}

// TestReachLoadedButNotRecorded (review L-B1 rule 1, L-S6): a step cut
// between its load and its record leaves a loaded table the record calls
// "not installed"; a start path and a sync add their entries to it.
func TestReachLoadedButNotRecorded(t *testing.T) {
	h := newReachHost(t)
	h.loaded = true
	if err := reachEnsurePorts(reachAccount{Name: "new_test", UID: 1020}, 30000); err != nil {
		t.Fatal(err)
	}
	if !h.loadedOwn["1020 . 30000"] || !h.loadedUIDs["1020"] {
		t.Fatalf("the loaded table did not get the entry: %v %v", h.loadedUIDs, h.loadedOwn)
	}
	if _, err := os.Stat(reachFilePath()); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("no file before the step")
	}
	req := reachRecords()
	req.Install = false
	// Third fix round (N-M9): the per-site lines are read whenever the table
	// is loaded, whatever the record says.
	h.lists[sitesandbox.ReachSeenSet] = "table inet celikpanel_reach {\n\tset reach_seen {\n\t\telements = { 1012 . 6379 timeout 1d expires 1h }\n\t}\n}\n"
	state := syncReach(req)
	if !h.loadedOwn["1012 . 3001"] {
		t.Fatalf("a sync did not add the records' entries to the loaded table: %v", h.loadedOwn)
	}
	// Fix round 9 (lab D5): the answer says the table is loaded.
	if state.State != transport.ReachNotInstalled || !state.Loaded || len(state.Seen) != 1 || state.Seen[0].Account != "shop_test" {
		t.Fatalf("sync: %+v", state)
	}
	if read := readReachState(); read.State != transport.ReachNotInstalled || !read.Loaded || len(read.Seen) != 1 {
		t.Fatalf("read: %+v", read)
	}
	h.loaded = false
	if read := readReachState(); len(read.Seen) != 0 || read.Loaded {
		t.Fatalf("not loaded: %+v", read)
	}
	if state := syncReach(req); state.Loaded {
		t.Fatalf("sync, not loaded: %+v", state)
	}
}

// TestReachUnwritableRecordWhileLoaded (fix round 9, lab D5): with the
// table in place and loaded, a sync whose record cannot be written loads
// nothing and answers "not installed" with the record's error; it says that
// the table is loaded, and the per-site lines stay.
func TestReachUnwritableRecordWhileLoaded(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root writes into a folder without write permission")
	}
	h := newReachHost(t)
	if state := syncReach(reachRecords()); state.State != transport.ReachInPlace || !h.loaded {
		t.Fatalf("the first load: %+v", state)
	}
	h.lists[sitesandbox.ReachSeenSet] = "table inet celikpanel_reach {\n\tset reach_seen {\n\t\telements = { 1012 . 6379 timeout 1d expires 1h }\n\t}\n}\n"
	dir := filepath.Dir(reachModelPath)
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
	req := reachRecords()
	req.Install = false
	state := syncReach(req)
	if state.State != transport.ReachNotInstalled || !state.Loaded || !strings.Contains(state.LoadError, "record could not be written") ||
		len(state.Seen) != 1 || state.Seen[0].Account != "shop_test" {
		t.Fatalf("an unwritable record while loaded: %+v", state)
	}
	h.loaded = false
	if state := syncReach(req); state.State != transport.ReachNotInstalled || state.Loaded || len(state.Seen) != 0 {
		t.Fatalf("an unwritable record, not loaded: %+v", state)
	}
}

// TestReachEnsureRunAs: a Node.js site's unit runs as the site's account
// (its entry is written) or as the shared web account below uid 1000 (no
// entry needed); an account that cannot be read stops the start.
func TestReachEnsureRunAs(t *testing.T) {
	newReachHost(t)
	saved := reachLookupName
	t.Cleanup(func() { reachLookupName = saved })
	reachLookupName = func(name string) (reachAccount, error) {
		switch name {
		case "shop_test":
			return reachAccount{Name: name, UID: 1012}, nil
		case "www-data":
			return reachAccount{Name: name, UID: 33}, nil
		}
		return reachAccount{}, errors.New("the account " + name + " could not be read")
	}
	if err := reachEnsureRunAs("shop_test", 3001); err != nil {
		t.Fatal(err)
	}
	model, err := loadReachModel()
	if err != nil || model.site("shop_test") == nil || len(model.site("shop_test").Ports) != 1 || model.site("shop_test").Ports[0] != 3001 {
		t.Fatalf("%+v %v", model, err)
	}
	if err := reachEnsureRunAs("www-data", 3002); err != nil || model.site("www-data") != nil {
		t.Fatal("the shared web account needs no entry")
	}
	if reachEnsureRunAs("", 3003) != nil {
		t.Fatal("no account named: nothing to write")
	}
	if reachEnsureRunAs("gone_test", 3004) == nil {
		t.Fatal("an account that cannot be read must stop the start")
	}
}

// TestReachEnsurePortsBeforeAndAfterInstall: a program's port before the
// table is installed is recorded and offered to a loaded table (none here);
// afterwards it is written to the file and added to the loaded table by
// "add element" in one transaction, without loading the whole table again.
func TestReachEnsurePortsBeforeAndAfterInstall(t *testing.T) {
	h := newReachHost(t)
	if err := reachEnsurePorts(reachAccount{Name: "new_test", UID: 1020}, 30000); err != nil {
		t.Fatal(err)
	}
	if h.hasPrefix("systemctl") || h.has("nft -f -") < 0 {
		t.Fatalf("before the step: only the record and an add to a loaded table: %q", h.calls)
	}
	req := reachRecords()
	if state := syncReach(req); state.State != transport.ReachInPlace {
		t.Fatalf("%+v", state)
	}
	if !strings.Contains(fileText(t), "1020 . 30000") {
		t.Fatal("a port a start path added a moment ago was lost by a step whose records do not name it yet")
	}
	// Long after, with no record, it goes (whatever listens: review A-B2).
	h.listeners[[2]int{1020, 30000}] = true
	reachClock = func() time.Time { return time.Now().Add(time.Hour) }
	syncReach(req)
	if strings.Contains(fileText(t), "1020 . 30000") || h.loadedOwn["1020 . 30000"] {
		t.Fatal("an entry no record names stayed after the keep because something listens")
	}
	reachClock = time.Now
	delete(h.listeners, [2]int{1020, 30000})
	h.calls, h.stdins = nil, nil
	if err := reachEnsurePorts(reachAccount{Name: "new_test", UID: 1020}, 30000); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(fileText(t), "1020 . 30000") {
		t.Fatal("the file lacks the entry")
	}
	add := h.has("nft -f -")
	if add < 0 || h.stdins[add] != "add element inet celikpanel_reach site_uids { 1020 }\nadd element inet celikpanel_reach own_ports { 1020 . 30000 }\n" {
		t.Fatalf("calls %q stdins %q", h.calls, h.stdins)
	}
	if h.has("nft -f "+reachFilePath()) >= 0 {
		t.Fatal("one site's entry reloaded the whole table")
	}
	// Not loaded (flushed): the file has it, the add's "no such table" is no
	// failure; the program still starts.
	h.loaded = false
	if err := reachEnsurePorts(reachAccount{Name: "new_test", UID: 1020}, 30002); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(fileText(t), "1020 . 30002") {
		t.Fatal("the file lacks the entry")
	}
}

// TestReachEnsurePortsFailsWhenNotWritten: an entry that cannot be written
// is the program's start failing with the reason, kept for the
// administrator (review L-S7).
func TestReachEnsurePortsFailsWhenNotWritten(t *testing.T) {
	h := newReachHost(t)
	syncReach(reachRecords())
	h.refuse["-f -"] = "Error: Could not process rule: No buffer space available\n"
	err := reachEnsurePorts(reachAccount{Name: "shop_test", UID: 1012}, 3002)
	// The caller (and a customer) reads one fixed sentence; the Agent's
	// words are kept for the administrator (review L-M9).
	if err == nil || err.Error() != reachEntryRefusedSentence || !strings.Contains(errors.Unwrap(err).Error(), "No buffer space available") {
		t.Fatalf("err %v", err)
	}
	if strings.Contains(fileText(t), "1012 . 3002") {
		t.Fatal("the file kept an entry the table refused")
	}
	model, _ := loadReachModel()
	if note := model.refusedOf("shop_test"); note == nil || note.Cause != transport.ReachCauseSet {
		t.Fatalf("the refused start: %+v", model.Refused)
	}
	if state := readReachState(); state.LastRefused == nil {
		t.Fatal("the state does not carry the refused start")
	}
	delete(h.refuse, "-f -")
	// Refused once: putting the earlier file back does not add the refused
	// entry by the same lines a second time.
	h.refuseOnce["-f -"] = "Error: Could not process rule: No buffer space available\n"
	if err := reachEnsurePorts(reachAccount{Name: "shop_test", UID: 1012}, 3005); err == nil || h.loadedOwn["1012 . 3005"] {
		t.Fatalf("err %v; loaded %v", err, h.loadedOwn)
	}
	if err := reachEnsurePorts(reachAccount{Name: "shop_test", UID: 1012}, 3002); err != nil {
		t.Fatal(err)
	}
	if model, _ := loadReachModel(); len(model.Refused) != 0 {
		t.Fatal("a later write for that site did not clear the line")
	}
	if err := reachEnsurePorts(reachAccount{Name: "root", UID: 0}, 3002); err == nil {
		t.Fatal("a system account was accepted")
	}
}

// TestReachTryAgainClearsARefusedStart (review L-S7): the administrator's
// Try again loads the table from the records; a refused start whose ports
// the records name for its site has its entry then, and its line leaves. A
// port another program held stays named until a start succeeds.
func TestReachTryAgainClearsARefusedStart(t *testing.T) {
	h := newReachHost(t)
	syncReach(reachRecords())
	h.refuse["-f -"] = "Error: Could not process rule: No buffer space available\n"
	if err := reachEnsurePorts(reachAccount{Name: "shop_test", UID: 1012}, 3001); err == nil {
		t.Fatal("the refusal was not made")
	}
	delete(h.refuse, "-f -")
	if state := syncReach(reachRecords()); state.State != transport.ReachInPlace || state.LastRefused != nil {
		t.Fatalf("the line stays after a load that holds the port: %+v", state.LastRefused)
	}
	if model, _ := loadReachModel(); len(model.Refused) != 0 {
		t.Fatal("the record keeps the line")
	}
	// A port neither the records nor a recent start name for the site: the
	// line stays.
	model, _ := loadReachModel()
	model.Refused = []transport.ReachRefusedStart{{Account: "shop_test", UID: 1012, Ports: []int{3999}, Cause: transport.ReachCauseSet}}
	if err := saveReachModel(model); err != nil {
		t.Fatal(err)
	}
	if state := syncReach(reachRecords()); state.LastRefused == nil {
		t.Fatal("a port the records do not name cleared the line")
	}
	// A held port: named until a start succeeds.
	model, _ = loadReachModel()
	model.Refused = []transport.ReachRefusedStart{{Account: "shop_test", UID: 1012, Ports: []int{3001}, Cause: transport.ReachCausePortHeld}}
	if err := saveReachModel(model); err != nil {
		t.Fatal(err)
	}
	if state := syncReach(reachRecords()); state.LastRefused == nil {
		t.Fatal("a held port's line left without a start")
	}
	// Third fix round (N-M3): it leaves when the program is found running
	// with its entry.
	h.listeners[[2]int{1012, 3001}] = true
	if state := syncReach(reachRecords()); state.LastRefused != nil || len(state.Refused) != 0 {
		t.Fatalf("a held port's line stayed while its program runs with its entry: %+v", state.Refused)
	}
}

// TestReachOneNotePerSite (third fix round, N-M3): a refused start is one
// note PER SITE - a second site's refusal does not hide the first's; each
// leaves on its own (a later write for its site), and with its site; an
// earlier build's one slot is read as its site's note.
func TestReachOneNotePerSite(t *testing.T) {
	h := newReachHost(t)
	syncReach(reachRecords())
	h.refuse["-f -"] = "Error: Could not process rule: No buffer space available\n"
	if err := reachEnsurePorts(reachAccount{Name: "shop_test", UID: 1012}, 3005); err == nil {
		t.Fatal("the refusal was not made")
	}
	if err := reachEnsurePorts(reachAccount{Name: "blog_test", UID: 1014}, 4005); err == nil {
		t.Fatal("the refusal was not made")
	}
	if read := readReachState(); len(read.Refused) != 2 || read.Refused[0].Account != "blog_test" || read.Refused[1].Account != "shop_test" {
		t.Fatalf("one note per site: %+v", read.Refused)
	}
	delete(h.refuse, "-f -")
	if err := reachEnsurePorts(reachAccount{Name: "blog_test", UID: 1014}, 4005); err != nil {
		t.Fatal(err)
	}
	if read := readReachState(); len(read.Refused) != 1 || read.Refused[0].Account != "shop_test" {
		t.Fatalf("blog's write cleared only blog's note: %+v", read.Refused)
	}
	// The site is deleted: its note goes with it.
	if err := reachForgetPorts("shop_test", true); err != nil {
		t.Fatal(err)
	}
	if read := readReachState(); len(read.Refused) != 0 {
		t.Fatalf("a deleted site's note stayed: %+v", read.Refused)
	}
	// An earlier build's record: its one slot is its site's note.
	raw := `{"installed": true, "enabled_once": true, "guard_enabled_once": true, "sites": [{"account": "shop_test", "uid": 1012, "ports": [3001]}], "last_refused": {"account": "shop_test", "uid": 1012, "ports": [3009], "cause": "set", "at": "2026-12-01T10:00:00Z"}}`
	if err := os.WriteFile(reachModelPath, []byte(raw), 0o600); err != nil {
		t.Fatal(err)
	}
	m, _ := loadReachModel()
	if note := m.refusedOf("shop_test"); note == nil || note.Ports[0] != 3009 || m.LastRefused != nil {
		t.Fatalf("the earlier slot: %+v", m)
	}
}

// TestReachStoppedUnitWrittenAnyway (review L-S5): a program that is to
// stay stopped is not refused for a failed entry; the failure is kept.
func TestReachStoppedUnitWrittenAnyway(t *testing.T) {
	h := newReachHost(t)
	syncReach(reachRecords())
	h.refuse["-f -"] = "Error: Could not process rule: No buffer space available\n"
	reachEnsureRunAsStopped("shop_test", 3007)
	model, _ := loadReachModel()
	if note := model.refusedOf("shop_test"); note == nil || !note.Stopped {
		t.Fatalf("%+v", model.Refused)
	}
}

// TestReachOwnerChangedFile: CelikPanel's file changed by the server owner
// is kept and loaded as it is; a new port not in it fails the start with
// the commands; a port it already holds starts.
func TestReachOwnerChangedFile(t *testing.T) {
	h := newReachHost(t)
	syncReach(reachRecords())
	changed := strings.Replace(fileText(t), "1012 . 3001", "1012 . 3001, 1012 . 3003", 1) + "# mine\n"
	if err := os.WriteFile(reachFilePath(), []byte(changed), 0o600); err != nil {
		t.Fatal(err)
	}
	err := reachEnsurePorts(reachAccount{Name: "shop_test", UID: 1012}, 3009)
	var kept errReachFileKept
	if !errors.As(err, &kept) || !strings.Contains(kept.Error(), "cp ") || err.Error() != reachEntryRefusedSentence {
		t.Fatalf("err %v", err)
	}
	if model, _ := loadReachModel(); model.latestRefused() == nil || model.latestRefused().Cause != transport.ReachCauseKeptFile {
		t.Fatalf("%+v", model.Refused)
	}
	if err := reachEnsurePorts(reachAccount{Name: "shop_test", UID: 1012}, 3003); err != nil {
		t.Fatalf("a port the owner's file holds: %v", err)
	}
	// Exactly (review L-M3): "1012 . 30030" is not "1012 . 3003", and a
	// uid inside another number is not the account.
	if reachFileHolds(reachFilePath(), 1012, []int{300}) || reachFileHolds(reachFilePath(), 101, nil) {
		t.Fatal("reachFileHolds matched a part of an element")
	}
	// Membership alone only narrows: a new site joins the loaded table
	// whatever the owner's file says (review A-S1).
	if err := reachEnsurePorts(reachAccount{Name: "other_test", UID: 1021}); err != nil || !h.loadedUIDs["1021"] {
		t.Fatalf("membership in the kept-file case: %v %v", err, h.loadedUIDs)
	}
	if string(mustRead(t, reachFilePath())) != changed {
		t.Fatal("the owner's version was overwritten")
	}
	// The step loads the owner's text, then the sets get the records'
	// elements (review A-S1).
	req := reachRecords()
	req.Sites = append(req.Sites, transport.ReachSiteRecord{SubscriptionID: 3, DomainID: 21, Domain: "other.test"})
	state := syncReach(req)
	if !state.FileKept || state.PendingPath == "" || state.State != transport.ReachInPlace || state.KeptSetsMissing != "" {
		t.Fatalf("state %+v", state)
	}
	if !h.loadedUIDs["1021"] {
		t.Fatal("the records' elements were not applied after the owner's text")
	}
	// An owner's text without the sets CelikPanel keeps current: its own line.
	h.refuse["-f -"] = "Error: Could not process rule: No such file or directory\nadd element inet celikpanel_reach own_ports\n"
	if state := syncReach(req); !strings.Contains(state.KeptSetsMissing, "No such file or directory") {
		t.Fatalf("state %+v", state)
	}
	// Third fix round (N-S1): the five-minute read keeps saying it until a
	// sync finds it cured.
	if read := readReachState(); !strings.Contains(read.KeptSetsMissing, "No such file or directory") {
		t.Fatalf("the read dropped the line: %+v", read)
	}
	delete(h.refuse, "-f -")
	if state := syncReach(req); state.KeptSetsMissing != "" {
		t.Fatalf("cured: %+v", state)
	}
	if read := readReachState(); read.KeptSetsMissing != "" {
		t.Fatalf("cured, read: %+v", read)
	}
	// A database port (review L-M4): the owner's file must hold it.
	if err := reachAddDatabasePorts(5440); err == nil {
		t.Fatal("a database port the owner's file lacks was given")
	}
	if err := reachAddDatabasePorts(5432); err != nil {
		t.Fatalf("a database port the owner's file holds: %v", err)
	}
}

func mustRead(t *testing.T, path string) []byte {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

// TestReachFreedPortGivenToAnotherSite is review A-B2's sequence: site A
// frees port P and a process of A keeps listening on it; site B is given P.
// B's write takes A's P out of the loaded table in the same transaction,
// and no later sync gives it back to A.
func TestReachFreedPortGivenToAnotherSite(t *testing.T) {
	h := newReachHost(t)
	syncReach(reachRecords())
	// A (shop_test, 1012) frees 3001; its process still listens there.
	h.listeners[[2]int{1012, 3001}] = true
	reachClock = func() time.Time { return time.Now().Add(time.Hour) }
	if err := reachForgetPorts("shop_test", false, 3001); err != nil {
		t.Fatal(err)
	}
	if h.loadedOwn["1012 . 3001"] {
		t.Fatal("a listener alone kept a freed port past the keep")
	}
	// Even if A's entry were still there (its forget lost) while A no longer
	// listens: B (app_test, 1013) asking for 3001 is refused with the
	// port-taken words - the earlier record keeps a port (fourth fix round,
	// N-M11, as the sync's M-4) - and both are never given it.
	delete(h.listeners, [2]int{1012, 3001})
	h.loadedOwn["1012 . 3001"] = true
	m, _ := loadReachModel()
	m.site("shop_test").Ports = []int{3001}
	if err := saveReachModel(m); err != nil {
		t.Fatal(err)
	}
	var held errReachPortHeld
	if err := reachEnsurePorts(reachAccount{Name: "app_test", UID: 1013}, 3001); !errors.As(err, &held) || held.holder != transport.ReachHolderSite || held.port != 3001 {
		t.Fatalf("a port the record gives to another site: %v", err)
	}
	if h.loadedOwn["1013 . 3001"] {
		t.Fatalf("both hold it: %v", h.loadedOwn)
	}
	// The records decide: a sync whose records give 3001 to B alone takes
	// A's entry out, and B's next start gets it.
	req := reachRecords()
	req.Sites[0].Ports, req.Sites[1].Ports = nil, []int{21000, 21001, 3001}
	syncReach(req)
	if err := reachEnsurePorts(reachAccount{Name: "app_test", UID: 1013}, 3001); err != nil {
		t.Fatal(err)
	}
	if h.loadedOwn["1012 . 3001"] || !h.loadedOwn["1013 . 3001"] {
		t.Fatalf("one port, one account: %v", h.loadedOwn)
	}
	if strings.Contains(fileText(t), "1012 . 3001") {
		t.Fatal("the file still gives 3001 to the first site")
	}
	// A's process listens again; the records give 3001 to B: a sync never
	// gives it back to A.
	h.listeners[[2]int{1012, 3001}] = true
	syncReach(req)
	if h.loadedOwn["1012 . 3001"] || !h.loadedOwn["1013 . 3001"] {
		t.Fatalf("after the sync: %v", h.loadedOwn)
	}
	// A port a start path added a moment ago is kept by a sync whose
	// records do not name it yet, but not when another site's record names
	// it: the records decide who holds it.
	reachClock = time.Now
	if err := reachEnsurePorts(reachAccount{Name: "new_test", UID: 1020}, 30010); err != nil {
		t.Fatal(err)
	}
	req.Sites[2].Ports = []int{30010}
	syncReach(req)
	if h.loadedOwn["1020 . 30010"] || !h.loadedOwn["1014 . 30010"] {
		t.Fatalf("a recent entry of one site kept a port another site's record names: %v", h.loadedOwn)
	}
}

// TestReachPortHeldByAnotherAccount (review A-S6): a port another
// account's program listens on is not given; the words name the kind of
// account, never another customer.
func TestReachPortHeldByAnotherAccount(t *testing.T) {
	h := newReachHost(t)
	syncReach(reachRecords())
	codes := map[int]string{0: transport.ReachHolderRoot, 115: transport.ReachHolderService, 1013: transport.ReachHolderSite, 1500: transport.ReachHolderAccount}
	for uid, kind := range map[int]string{0: "root", 115: "a system service", 1013: "another website's program", 1500: "another account's program"} {
		h.listeners = map[[2]int]bool{{uid, 3010}: true}
		err := reachEnsurePorts(reachAccount{Name: "shop_test", UID: 1012}, 3010)
		var held errReachPortHeld
		if !errors.As(err, &held) || !strings.Contains(err.Error(), kind) || strings.Contains(err.Error(), "app_test") {
			t.Fatalf("uid %d: %v", uid, err)
		}
		// Fourth fix round (N-M7): what a refused Node.js start answers the
		// Panel carries the port and the holder's kind as codes.
		if r := reachRefusalResult(err); r.Reason != "reach_entry" || r.Port != 3010 || r.Holder != codes[uid] || r.Detail != err.Error() {
			t.Fatalf("uid %d: the answer %+v", uid, r)
		}
	}
	if r := reachRefusalResult(errReachEntryRefused{detail: errors.New("nft: busy")}); r.Reason != "reach_entry" || r.Port != 0 || r.Holder != "" || r.Detail != reachEntryRefusedSentence {
		t.Fatalf("the fixed refusal: %+v", r)
	}
	if m, _ := loadReachModel(); m.latestRefused() == nil || m.latestRefused().Cause != transport.ReachCausePortHeld {
		t.Fatalf("%+v", m.Refused)
	}
	// Its own earlier instance on the port is no other account.
	h.listeners = map[[2]int]bool{{1012, 3010}: true}
	if err := reachEnsurePorts(reachAccount{Name: "shop_test", UID: 1012}, 3010); err != nil {
		t.Fatal(err)
	}
	held := readReachHeld()
	if len(held.Listening) != 1 || held.Listening[0] != 3010 || !containsInt(held.Recorded, 3010) || !containsInt(held.Recorded, 21001) {
		t.Fatalf("%+v", held)
	}
}

func containsInt(list []int, v int) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

// TestReachSyncNamesEveryUnresolvedSite (review A-S1): membership rests on
// the account lookup alone; a site whose account fails the proof is a
// member without ports and is named; one whose account cannot be read at
// all is named too.
func TestReachSyncNamesEveryUnresolvedSite(t *testing.T) {
	h := newReachHost(t)
	h.unresolved["app.test"] = true
	req := reachRecords()
	req.Sites = append(req.Sites, transport.ReachSiteRecord{SubscriptionID: 4, DomainID: 30, Domain: "gone.test"})
	state := syncReach(req)
	// Third fix round (N-S2): two kinds - not a member (gone.test: its account
	// could not be read, it is not limited) and a member without its ports
	// (app.test: limited, its programs answer no one until the proof passes).
	if strings.Join(state.Unresolved, ",") != "gone.test" {
		t.Fatalf("%+v", state.Unresolved)
	}
	if len(state.Unproven) != 1 || state.Unproven[0].Domain != "app.test" || state.Unproven[0].Account != "app_test" || !strings.Contains(state.Unproven[0].Detail, "does not belong") {
		t.Fatalf("%+v", state.Unproven)
	}
	if !h.loadedUIDs["1013"] || h.loadedOwn["1013 . 21000"] {
		t.Fatalf("a site whose proof fails is a member without ports: %v %v", h.loadedUIDs, h.loadedOwn)
	}
	// Third fix round (N-S1): the read between syncs says the same; the
	// lines leave when a sync finds them cured.
	if read := readReachState(); strings.Join(read.Unresolved, ",") != "gone.test" || len(read.Unproven) != 1 {
		t.Fatalf("the read dropped the lines: %+v %+v", read.Unresolved, read.Unproven)
	}
	delete(h.unresolved, "app.test")
	if state := syncReach(reachRecords()); len(state.Unresolved) != 0 || len(state.Unproven) != 0 {
		t.Fatalf("cured: %+v %+v", state.Unresolved, state.Unproven)
	}
	if read := readReachState(); len(read.Unresolved) != 0 || len(read.Unproven) != 0 {
		t.Fatalf("cured, read: %+v %+v", read.Unresolved, read.Unproven)
	}
}

// TestReachTurnedOffByOwner: the owner's "systemctl disable" is kept: no
// load of the file, no enable. While the table stays loaded the state says
// so and new entries reach the loaded table (review L-B1); "turned off" is
// said only when it is not loaded.
func TestReachTurnedOffByOwner(t *testing.T) {
	h := newReachHost(t)
	syncReach(reachRecords())
	h.enabled, h.calls = "disabled", nil
	state := syncReach(reachRecords())
	if state.State != transport.ReachOffLoaded || state.OffReason != transport.ReachOffDisabled || h.has("nft -f "+reachFilePath()) >= 0 || h.has("systemctl enable "+sitesandbox.ReachUnit) >= 0 {
		t.Fatalf("state %+v calls %q", state, h.calls)
	}
	if read := readReachState(); read.State != transport.ReachOffLoaded {
		t.Fatalf("read %+v", read)
	}
	// A Node.js site switched on meanwhile: the file keeps up AND the loaded
	// table gets the entry, so its program is not cut off.
	h.calls = nil
	if err := reachEnsurePorts(reachAccount{Name: "new_test", UID: 1020}, 30000); err != nil {
		t.Fatal(err)
	}
	if err := reachAddDatabasePorts(5440); err != nil {
		t.Fatal(err)
	}
	if text := fileText(t); !strings.Contains(text, "1020 . 30000") || !strings.Contains(text, "5440") {
		t.Fatalf("the file did not keep up while the table was off:\n%s", text)
	}
	if !h.loadedOwn["1020 . 30000"] {
		t.Fatal("a loaded table did not get the entry while the unit is off")
	}
	if h.has("nft -f "+reachFilePath()) >= 0 {
		t.Fatalf("the file was loaded while turned off: %q", h.calls)
	}
	// After the restart of the server the table is not loaded: turned off.
	h.loaded = false
	if read := readReachState(); read.State != transport.ReachTurnedOff || read.OffReason != transport.ReachOffDisabled {
		t.Fatalf("read %+v", read)
	}
	// The administrator's press turns it on: enabled, loaded, line gone.
	req := reachRecords()
	req.TurnOn = true
	if state := syncReach(req); state.State != transport.ReachInPlace || h.enabled != "enabled" || !h.loaded {
		t.Fatalf("turn on: %+v %s", state, h.enabled)
	}
	if again := syncReach(req); again.State != transport.ReachInPlace {
		t.Fatalf("a second press: %+v", again)
	}
}

// TestReachMissingSaysWhetherTheGuardRuns (third fix round, N-M8): a table
// that is gone says the guard's timer is off when it is, so the line does
// not promise a reload nothing will do.
func TestReachMissingSaysWhetherTheGuardRuns(t *testing.T) {
	h := newReachHost(t)
	syncReach(reachRecords())
	h.loaded = false
	for _, c := range []struct{ timer, want string }{{"", ""}, {"disabled", "disabled"}, {"masked", "masked"}, {"not-found", "not-found"}} {
		h.timer = c.timer
		read := readReachState()
		if read.State != transport.ReachMissing || read.GuardOff != c.want {
			t.Fatalf("timer %q: %+v", c.timer, read)
		}
	}
	// In place: nothing said about the guard.
	h.timer, h.loaded = "disabled", true
	if read := readReachState(); read.State != transport.ReachInPlace || read.GuardOff != "" {
		t.Fatalf("in place: %+v", read)
	}
}

// TestReachDeletedFileIsNotOff (third fix round, N-M5): CelikPanel's file
// deleted is not the owner's "off": the read asks the Panel for the sync
// (RenderStale), which writes it again and loads it.
func TestReachDeletedFileIsNotOff(t *testing.T) {
	h := newReachHost(t)
	syncReach(reachRecords())
	if err := os.Remove(reachFilePath()); err != nil {
		t.Fatal(err)
	}
	h.loaded = false
	read := readReachState()
	if read.OffReason != "" || read.State == transport.ReachTurnedOff || !read.RenderStale {
		t.Fatalf("a deleted file read: %+v", read)
	}
	if state := syncReach(reachRecords()); state.State != transport.ReachInPlace || !h.loaded {
		t.Fatalf("the sync after a deleted file: %+v", state)
	}
	if _, err := os.Stat(reachFilePath()); err != nil {
		t.Fatalf("the file was not written again: %v", err)
	}
	if read := readReachState(); read.RenderStale {
		t.Fatalf("still stale after the sync: %+v", read)
	}
}

// TestReachUnitFileRemovedIsOff (review L-S2): after the installation, a
// unit file the owner removed is the owner's "off": not recreated; an
// owner's file they removed is not recreated either.
func TestReachUnitFileRemovedIsOff(t *testing.T) {
	h := newReachHost(t)
	syncReach(reachRecords())
	if err := os.Remove(h.unitPath()); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(reachOwnerFilePath()); err != nil {
		t.Fatal(err)
	}
	h.loaded = false
	state := syncReach(reachRecords())
	if state.State != transport.ReachTurnedOff || state.OffReason != transport.ReachOffUnitRemoved {
		t.Fatalf("%+v", state)
	}
	if _, err := os.Stat(h.unitPath()); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("the unit file was made again without the administrator's press")
	}
	// The owner puts a unit of their own back: the table is on again; the
	// owner's file they removed is still not made again.
	if err := os.WriteFile(h.unitPath(), []byte("# the owner put a unit back by hand\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	h.enabled = "enabled"
	syncReach(reachRecords())
	if _, err := os.Stat(reachOwnerFilePath()); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("the owner's removed file was made again")
	}
}

// TestReachUnfinishedEnableIsFinished (review L-S1): a unit CelikPanel
// wrote but never enabled is an unfinished installation, not the owner's
// "off": the next step enables it.
func TestReachUnfinishedEnableIsFinished(t *testing.T) {
	h := newReachHost(t)
	h.enableFail, h.enabled = true, "disabled"
	state := syncReach(reachRecords())
	if state.State != transport.ReachNotInstalled || !strings.Contains(state.LoadError, "enable") {
		t.Fatalf("%+v", state)
	}
	if m, _ := loadReachModel(); !m.Installed || m.EnabledOnce {
		t.Fatalf("%+v", m)
	}
	if read := readReachState(); read.State == transport.ReachTurnedOff || read.State == transport.ReachOffLoaded {
		t.Fatalf("an unfinished installation was blamed on the owner: %+v", read)
	}
	h.enableFail = false
	if state := syncReach(reachRecords()); state.State != transport.ReachInPlace || h.enabled != "enabled" {
		t.Fatalf("%+v %s", state, h.enabled)
	}
	if m, _ := loadReachModel(); !m.EnabledOnce {
		t.Fatal("the record does not say CelikPanel enabled it")
	}
}

// TestReachMaskedTurnOnChangesNothing (third fix round, N-M6): the boot unit
// or the guard's timer masked is its own "off", naming what is masked; Turn
// on again enables nothing and loads nothing until they are unmasked, then
// it works.
func TestReachMaskedTurnOnChangesNothing(t *testing.T) {
	h := newReachHost(t)
	syncReach(reachRecords())
	press := reachRecords()
	press.TurnOn = true
	for _, c := range []struct {
		unit, timer string
		masked      []string
	}{
		{"masked", "", []string{sitesandbox.ReachUnit, sitesandbox.ReachGuardTimer}},
		{"disabled", "masked", []string{sitesandbox.ReachGuardTimer}},
	} {
		h.enabled, h.timer, h.loaded, h.calls = c.unit, c.timer, false, nil
		read := readReachState()
		if read.State != transport.ReachTurnedOff || read.OffReason != transport.ReachOffMasked || strings.Join(read.Masked, " ") != strings.Join(c.masked, " ") {
			t.Fatalf("%s/%s: read %+v", c.unit, c.timer, read)
		}
		state := syncReach(press)
		if state.State != transport.ReachTurnedOff || state.OffReason != transport.ReachOffMasked || strings.Join(state.Masked, " ") != strings.Join(c.masked, " ") {
			t.Fatalf("%s/%s: the press %+v", c.unit, c.timer, state)
		}
		if h.loaded || h.hasPrefix("systemctl enable") || h.hasPrefix("systemctl restart") || h.has("nft -f "+reachFilePath()) >= 0 {
			t.Fatalf("%s/%s: the press did something: %q", c.unit, c.timer, h.calls)
		}
	}
	// Unmasked by the owner (the unit is then disabled): the press works.
	h.enabled, h.timer = "disabled", ""
	if state := syncReach(press); state.State != transport.ReachInPlace || h.enabled != "enabled" || !h.loaded || len(state.Masked) != 0 {
		t.Fatalf("after unmask: %+v %s", state, h.enabled)
	}
}

// TestReachLostRecordKeepsTheOwnersOff (third fix round, N-S4): a record
// that is lost, or an earlier build's without enabled_once, does not turn on
// what the owner turned off: CelikPanel's unit file (its ledger entry) that
// systemd says is disabled or masked is the owner's "off" - nothing is
// enabled or loaded, the turned_off line shows, and the record says so from
// then on.
func TestReachLostRecordKeepsTheOwnersOff(t *testing.T) {
	h := newReachHost(t)
	syncReach(reachRecords())
	for _, record := range []string{"", `{"installed": true, "sites": []}`} {
		for _, said := range []string{"disabled", "masked"} {
			// The owner turned it off; the server restarted; the record is lost
			// (or is an earlier build's).
			h.enabled, h.loaded, h.calls = said, false, nil
			if record == "" {
				if err := os.Remove(reachModelPath); err != nil && !errors.Is(err, os.ErrNotExist) {
					t.Fatal(err)
				}
			} else if err := os.WriteFile(reachModelPath, []byte(record), 0o600); err != nil {
				t.Fatal(err)
			}
			// N-M6: masked is a state of its own.
			want := transport.ReachOffDisabled
			if said == "masked" {
				want = transport.ReachOffMasked
			}
			if read := readReachState(); read.State != transport.ReachTurnedOff || read.OffReason != want {
				t.Fatalf("%q %s: read %+v", record, said, read)
			}
			state := syncReach(reachRecords())
			if state.State != transport.ReachTurnedOff || state.OffReason != want {
				t.Fatalf("%q %s: sync %+v", record, said, state)
			}
			if h.loaded || h.has("nft -f "+reachFilePath()) >= 0 || h.hasPrefix("systemctl enable") {
				t.Fatalf("%q %s: the owner's off was turned on: %q", record, said, h.calls)
			}
			if m, err := loadReachModel(); err != nil || !m.Installed || !m.EnabledOnce {
				t.Fatalf("%q %s: the record does not say it now: %+v %v", record, said, m, err)
			}
		}
	}
	// A unit file CelikPanel wrote and the owner removed, record lost: off too
	// (nothing masked: N-M6).
	h.enabled = "disabled"
	os.Remove(reachModelPath)
	if err := os.Remove(h.unitPath()); err != nil {
		t.Fatal(err)
	}
	h.calls = nil
	if state := syncReach(reachRecords()); state.State != transport.ReachTurnedOff || state.OffReason != transport.ReachOffUnitRemoved || h.loaded {
		t.Fatalf("removed unit: %+v %q", state, h.calls)
	}
	if _, err := os.Stat(h.unitPath()); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("the removed unit was written again")
	}
}

// TestReachUnreadableRecordIsRebuilt (third fix round, N-S5): an unreadable
// record refused every program start and the read said "not yet limited".
// Now it is moved aside (one kept copy) and rebuilt in the same call from
// CelikPanel's file: the start goes ahead, every other site's entry stays in
// the file and the loaded table; the read derives it without moving
// anything.
func TestReachUnreadableRecordIsRebuilt(t *testing.T) {
	h := newReachHost(t)
	syncReach(reachRecords())
	if err := os.WriteFile(reachModelPath, []byte("{ not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	// The read: in place, nothing moved.
	if read := readReachState(); read.State != transport.ReachInPlace {
		t.Fatalf("read %+v", read)
	}
	if _, err := os.Stat(reachModelKeptCopy()); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("the read moved the record")
	}
	if err := reachEnsurePorts(reachAccount{Name: "new_test", UID: 1020}, 30000); err != nil {
		t.Fatalf("a start was refused for the unreadable record: %v", err)
	}
	if kept, err := os.ReadFile(reachModelKeptCopy()); err != nil || string(kept) != "{ not json" {
		t.Fatalf("the unreadable record was not kept aside: %q %v", kept, err)
	}
	m, err := loadReachModel()
	if err != nil || !m.Installed || !m.EnabledOnce || !m.GuardEnabledOnce {
		t.Fatalf("rebuilt %+v %v", m, err)
	}
	text := fileText(t)
	for _, el := range []string{"1012 . 3001", "1013 . 21000", "1013 . 21001", "1020 . 30000", "5432"} {
		if !strings.Contains(text, el) {
			t.Fatalf("the rebuilt record lost %s:\n%s", el, text)
		}
	}
	if !h.loadedOwn["1012 . 3001"] || !h.loadedOwn["1020 . 30000"] || !h.loadedUIDs["1014"] {
		t.Fatalf("the loaded table lost entries: %v %v", h.loadedOwn, h.loadedUIDs)
	}
	if s := m.site("shop_test"); s == nil || !s.recent(3001, time.Now()) || !containsInt(m.DatabasePorts, 3306) {
		t.Fatalf("rebuilt sites %+v", m)
	}
	// The sync rebuilds it from the panel's records as always.
	if state := syncReach(reachRecords()); state.State != transport.ReachInPlace {
		t.Fatalf("sync %+v", state)
	}
}

// TestReachLoadedReadsOnlyNoTableAsNotLoaded (review L-M1): only nft's "no
// such table" answer means "not loaded"; another error is a failure with
// its reason, also for a start path's add.
func TestReachLoadedReadsOnlyNoTableAsNotLoaded(t *testing.T) {
	h := newReachHost(t)
	syncReach(reachRecords())
	h.refuse["list chain inet celikpanel_reach output"] = "netlink: Error: cache initialization failed: Operation not permitted\n"
	if loaded, err := reachLoaded(); loaded || err == nil || !strings.Contains(err.Error(), "Operation not permitted") {
		t.Fatalf("%v %v", loaded, err)
	}
	if read := readReachState(); read.State != transport.ReachNotLoadable || !strings.Contains(read.LoadError, "Operation not permitted") {
		t.Fatalf("%+v", read)
	}
	h.refuse["-f -"] = "netlink: Error: Operation not permitted\n"
	if err := reachEnsurePorts(reachAccount{Name: "shop_test", UID: 1012}, 3004); err == nil {
		t.Fatal("an add the kernel refused for another reason passed")
	}
}

// TestReachReadState: missing table, refused file, owner's broken file.
func TestReachReadState(t *testing.T) {
	h := newReachHost(t)
	if s := readReachState(); s.State != transport.ReachNotInstalled {
		t.Fatalf("%+v", s)
	}
	syncReach(reachRecords())
	h.loaded = false
	if s := readReachState(); s.State != transport.ReachMissing {
		t.Fatalf("%+v", s)
	}
	h.refuse["--check -f "+reachFilePath()] = "reach.nft:3:1: Error: syntax error\n"
	if s := readReachState(); s.State != transport.ReachNotLoadable || s.LoadError != "reach.nft:3:1: Error: syntax error" {
		t.Fatalf("%+v", s)
	}
	delete(h.refuse, "--check -f "+reachFilePath())
	h.loaded = true
	h.refuse["--check -f "+reachOwnerFilePath()] = "allow.nft:2:1: Error: bad\n"
	if s := readReachState(); s.State != transport.ReachInPlace || s.OwnerError != "allow.nft:2:1: Error: bad" {
		t.Fatalf("%+v", s)
	}
}

// TestReachDatabasePortBeforeEngine: a cluster's new port is open to sites
// before the cluster listens there.
func TestReachDatabasePortBeforeEngine(t *testing.T) {
	h := newReachHost(t)
	syncReach(reachRecords())
	h.calls, h.stdins = nil, nil
	if err := reachAddDatabasePorts(5440); err != nil {
		t.Fatal(err)
	}
	add := h.has("nft -f -")
	if add < 0 || h.stdins[add] != "add element inet celikpanel_reach server_tcp { 5440 }\n" {
		t.Fatalf("calls %q stdins %q", h.calls, h.stdins)
	}
	if !strings.Contains(fileText(t), "3306, 5432, 5440 }") {
		t.Fatalf("file:\n%s", fileText(t))
	}
}

func TestParseResolvConf(t *testing.T) {
	got := sitesandbox.ParseResolvConf("# comment\nnameserver 127.0.0.53\noptions edns0\nnameserver   192.0.2.10 \nsearch test\nnameserver\n")
	if len(got) != 2 || got[0] != "127.0.0.53" || got[1] != "192.0.2.10" {
		t.Fatalf("%q", got)
	}
}

func TestParseProcNetListener(t *testing.T) {
	uid, port, ok := parseProcNetListener("   1: 0100007F:0BB9 00000000:0000 0A 00000000:00000000 00:00000000 00000000  1012        0 12345 1 0000000000000000 100 0 0 10 0")
	if !ok || uid != 1012 || port != 3001 {
		t.Fatalf("%d %d %v", uid, port, ok)
	}
	if _, _, ok := parseProcNetListener("   2: 0100007F:0BB9 0100007F:9C40 01 00000000:00000000 00:00000000 00000000  1012        0 1 1"); ok {
		t.Fatal("an established socket is not a listener")
	}
}

// TestReachDNSEngineHeldIsUDPOnly (second boundary review S-2): a named
// resolver that is this server's own address where the product's DNS
// engine listens on 53 (on it, or on every address) is UDP only; another
// named resolver (Ubuntu's stub, another server) keeps UDP and TCP; a
// loopback address nobody named is in no set.
func TestReachDNSEngineHeldIsUDPOnly(t *testing.T) {
	ip, port, uid, ok := parseProcNetLocal("   0: 0100007F:0035 00000000:0000 0A 00000000:00000000 00:00000000 00000000   108        0 1 1")
	if !ok || !ip.Equal(net.ParseIP("127.0.0.1")) || port != 53 || uid != 108 {
		t.Fatalf("%v %d %d %v", ip, port, uid, ok)
	}
	ip6, _, _, ok := parseProcNetLocal("   1: 00000000000000000000000001000000:0035 00000000000000000000000000000000:0000 0A 00000000:00000000 00:00000000 00000000   108        0 1 1")
	if !ok || !ip6.Equal(net.ParseIP("::1")) {
		t.Fatalf("%v %v", ip6, ok)
	}
	own := []net.IP{net.ParseIP("192.0.2.10")}
	// A BIND secondary on 127.0.0.1 and the public address; resolv.conf names
	// Ubuntu's stub, the public address and another server.
	engine := []net.IP{net.ParseIP("127.0.0.1"), net.ParseIP("192.0.2.10")}
	resolvers := []string{"127.0.0.53", "192.0.2.10", "203.0.113.53"}
	if got := fmt.Sprint(reachDNSEngineHeld(resolvers, engine, own)); got != "[192.0.2.10]" {
		t.Fatalf("held: %s", got)
	}
	// On every IPv4 address: every own IPv4 resolver is held, not another server's.
	if got := fmt.Sprint(reachDNSEngineHeld([]string{"127.0.0.1", "203.0.113.53", "::1"}, []net.IP{net.IPv4zero}, own)); got != "[127.0.0.1]" {
		t.Fatalf("0.0.0.0: %s", got)
	}
	if got := fmt.Sprint(reachDNSEngineHeld([]string{"127.0.0.1", "::1"}, []net.IP{net.IPv6unspecified}, own)); got != "[127.0.0.1 ::1]" {
		t.Fatalf("::: %s", got)
	}
	// Rendered: 127.0.0.1 nowhere, 192.0.2.10 UDP only, the stub both ways.
	text := sitesandbox.ReachRuleset(sitesandbox.ReachInput{Resolvers: resolvers, DNSUDPOnly: reachDNSEngineHeld(resolvers, engine, own)})
	for _, want := range []string{"add element inet celikpanel_reach dns_v4 { 127.0.0.53, 203.0.113.53 }\n", "add element inet celikpanel_reach dns_udp_v4 { 192.0.2.10 }\n"} {
		if !strings.Contains(text, want) {
			t.Fatalf("lacks %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "127.0.0.1") || strings.Contains(text, "add element inet celikpanel_reach dns_v6") {
		t.Fatalf("a resolver nobody named is in a set:\n%s", text)
	}
}

// TestReachDNSEngineKept (fourth fix round, m1): the addresses last seen held
// by the DNS engine are kept in the record; a render while the engine is
// restarting (not listening at that moment) keeps them UDP only. They leave
// the record when /etc/resolv.conf no longer names them or they are no longer
// this server's; an earlier build's record (no such field) and a rebuilt one
// read them as the file had them.
func TestReachDNSEngineKept(t *testing.T) {
	newReachHost(t)
	own := []net.IP{net.ParseIP("192.0.2.10")}
	facts := reachFacts{Resolvers: []string{"192.0.2.10", "203.0.113.53"}, DNSUDPOnly: []string{"192.0.2.10"}, Own: own, UnprivilegedStart: 1024, UnprivilegedKnown: true}
	reachHostFacts = func() reachFacts { return facts }
	udpOnly := "add element inet celikpanel_reach dns_udp_v4 { 192.0.2.10 }\n"
	both := "add element inet celikpanel_reach dns_v4 { 192.0.2.10, 203.0.113.53 }\n"
	held := func() string {
		m, err := loadReachModel()
		if err != nil {
			t.Fatal(err)
		}
		return fmt.Sprint(m.DNSEngineHeld)
	}

	// Held now: UDP only, and kept.
	syncReach(reachRecords())
	if text := fileText(t); !strings.Contains(text, udpOnly) || strings.Contains(text, both) || held() != "[192.0.2.10]" {
		t.Fatalf("held: %s\n%s", held(), text)
	}
	// The engine restarting at the moment of the render: still UDP only.
	facts.DNSUDPOnly = nil
	syncReach(reachRecords())
	if text := fileText(t); !strings.Contains(text, udpOnly) || strings.Contains(text, both) || held() != "[192.0.2.10]" {
		t.Fatalf("restarting: %s\n%s", held(), text)
	}
	// Fifth fix round (M-6): not seen held for 24 hours - dropped, TCP and
	// UDP again; seen again, kept again with the new time. The read's render
	// drops it too, so the file is stale and the panel asks for a sync.
	clock := reachClock
	t.Cleanup(func() { reachClock = clock })
	start := time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC)
	reachClock = func() time.Time { return start }
	facts.DNSUDPOnly = []string{"192.0.2.10"}
	syncReach(reachRecords())
	facts.DNSUDPOnly = nil
	reachClock = func() time.Time { return start.Add(23 * time.Hour) }
	syncReach(reachRecords())
	if text := fileText(t); !strings.Contains(text, udpOnly) || held() != "[192.0.2.10]" {
		t.Fatalf("23 hours unseen: %s\n%s", held(), text)
	}
	if m, _ := loadReachModel(); m.DNSEngineSeenAt["192.0.2.10"] != "2026-12-03T10:00:00Z" {
		t.Fatalf("the time kept is the last time seen: %v", m.DNSEngineSeenAt)
	}
	reachClock = func() time.Time { return start.Add(24 * time.Hour) }
	if state := readReachState(); !state.RenderStale {
		t.Fatalf("24 hours unseen: the read's render must differ from the file")
	}
	syncReach(reachRecords())
	if text := fileText(t); strings.Contains(text, udpOnly) || !strings.Contains(text, both) || held() != "[]" {
		t.Fatalf("24 hours unseen: %s\n%s", held(), text)
	}
	facts.DNSUDPOnly = []string{"192.0.2.10"}
	syncReach(reachRecords())
	facts.DNSUDPOnly = nil
	if m, _ := loadReachModel(); held() != "[192.0.2.10]" || m.DNSEngineSeenAt["192.0.2.10"] != "2026-12-04T10:00:00Z" {
		t.Fatalf("seen again: %s %v", held(), m.DNSEngineSeenAt)
	}
	reachClock = clock
	// An earlier build's record has no such field: the file the next rebuild
	// reads gives it back.
	m, err := loadReachModel()
	if err != nil {
		t.Fatal(err)
	}
	if got := fmt.Sprint(reachRebuildModel().DNSEngineHeld); got != "[192.0.2.10]" {
		t.Fatalf("rebuilt: %s", got)
	}
	m.DNSEngineHeld = nil
	if err := saveReachModel(m); err != nil {
		t.Fatal(err)
	}
	if text := sitesandbox.ReachRuleset(m.input()); strings.Contains(text, udpOnly) || !strings.Contains(text, both) {
		t.Fatalf("an earlier record with the engine down renders TCP and UDP (the case m1 closes for every later render):\n%s", text)
	}
	facts.DNSUDPOnly = []string{"192.0.2.10"}
	syncReach(reachRecords())
	facts.DNSUDPOnly = nil

	// No longer this server's: TCP and UDP, and forgotten.
	facts.Own = nil
	syncReach(reachRecords())
	if text := fileText(t); strings.Contains(text, udpOnly) || !strings.Contains(text, both) || held() != "[]" {
		t.Fatalf("not this server's: %s\n%s", held(), text)
	}
	// Named no longer: forgotten likewise (seen held again first).
	facts.Own, facts.DNSUDPOnly = own, []string{"192.0.2.10"}
	syncReach(reachRecords())
	facts.DNSUDPOnly = nil
	facts.Resolvers = []string{"203.0.113.53"}
	syncReach(reachRecords())
	if text := fileText(t); strings.Contains(text, "192.0.2.10") || held() != "[]" {
		t.Fatalf("not named: %s\n%s", held(), text)
	}
	// A loopback address counts as this server's by itself.
	facts = reachFacts{Resolvers: []string{"127.0.0.1"}, DNSUDPOnly: []string{"127.0.0.1"}, UnprivilegedStart: 1024, UnprivilegedKnown: true}
	syncReach(reachRecords())
	facts.DNSUDPOnly = nil
	syncReach(reachRecords())
	if text := fileText(t); !strings.Contains(text, "add element inet celikpanel_reach dns_udp_v4 { 127.0.0.1 }\n") || held() != "[127.0.0.1]" {
		t.Fatalf("loopback: %s\n%s", held(), text)
	}
}

// TestReachLocalPortRange (fourth fix round, N4): the first port of
// /proc/sys/net/ipv4/ip_local_port_range, read as a file.
func TestReachLocalPortRange(t *testing.T) {
	for text, want := range map[string]int{"32768\t60999\n": 32768, "1024 65000": 1024, "": -1, "0\t100": -1, "x 1": -1} {
		n, ok := parseLocalPortRange(text)
		if (want < 0 && ok) || (want >= 0 && (!ok || n != want)) {
			t.Errorf("%q: %d %v, want %d", text, n, ok, want)
		}
	}
}

// TestReachStateCarriesTheLocalRange (fifth fix round, S-2): the read gives
// the panel the first port of the local port range as the kernel's file says
// it, and nothing when it could not be read.
func TestReachStateCarriesTheLocalRange(t *testing.T) {
	newReachHost(t)
	syncReach(reachRecords())
	reachHostFacts = func() reachFacts {
		return reachFacts{Resolvers: []string{"127.0.0.53"}, UnprivilegedStart: 1024, UnprivilegedKnown: true, LocalPortStart: 1024, LocalPortKnown: true}
	}
	if state := readReachState(); !state.LocalPortKnown || state.LocalPortStart != 1024 {
		t.Fatalf("%+v", state)
	}
	reachHostFacts = func() reachFacts {
		return reachFacts{Resolvers: []string{"127.0.0.53"}, UnprivilegedStart: 1024, UnprivilegedKnown: true}
	}
	if state := readReachState(); state.LocalPortKnown || state.LocalPortStart != 0 {
		t.Fatalf("%+v", state)
	}
}

// TestReachSeenPerSite (review L-B2 (b)): the read names, per site account,
// the ports its code was refused here and the answers of its program that
// were dropped, in the last 24 hours; what the site may use now (its own
// port, the owner's entries) and accounts that are not a site's are left
// out. Nothing is changed by the read.
func TestReachSeenPerSite(t *testing.T) {
	h := newReachHost(t)
	syncReach(reachRecords())
	set := func(name, elements string) {
		h.lists[name] = "table inet celikpanel_reach {\n\tset " + name + " {\n\t\ttypeof meta skuid . th dport\n\t\tsize 4096\n\t\tflags dynamic,timeout\n\t\ttimeout 1d\n\t\telements = { " + elements + " }\n\t}\n}\n"
	}
	// Fourth fix round (N4): the panel's configured port is closed like the list.
	reachHostFacts = func() reachFacts {
		return reachFacts{Resolvers: []string{"127.0.0.53"}, UnprivilegedStart: 1024, UnprivilegedKnown: true, PanelPorts: []int{8443}}
	}
	set(sitesandbox.ReachSeenSet, "1012 . 6379 timeout 1d expires 23h59m58s120ms, 1012 . 25 timeout 1d expires 2h1m, 1012 . 3001 timeout 1d expires 1h, 1013 . 9200 timeout 1d expires 10s, 1013 . 11211 timeout 1d expires 5m, 1099 . 6379 timeout 1d expires 1m, 1012 . 8443 timeout 1d expires 1h, "+
		"1012 . 21000 timeout 1d expires 1h, 1012 . 9300 timeout 1d expires 1h, 1012 . 9400 timeout 1d expires 1h, 1012 . 9500 timeout 1d expires 1h, 1012 . 9600 timeout 1d expires 1h, 1012 . 9700 timeout 1d expires 1h")
	// Fourth fix round (N1/N3): 1013 . 50000 is a client's packet of a flow
	// conntrack picked up from the server's side (its source port is the
	// client's ephemeral port; nothing of 1013 listens there): never a
	// "answered on a port that is not its own" line. 1012 . 9100: the site
	// answered there once and no longer listens - below the local port
	// range's start no client's ephemeral port is there, so it is shown
	// (fifth fix round, M-4).
	set(sitesandbox.ReachGuardSeenSet, "1013 . 4000 timeout 1d expires 3h, 1013 . 4001 timeout 1d expires 3h, 1013 . 21000 timeout 1d expires 3h, 1013 . 8891 timeout 1d expires 3h, 1013 . 3001 timeout 1d expires 3h, "+
		"1013 . 50000 timeout 1d expires 3h, 1012 . 9100 timeout 1d expires 3h")
	set(sitesandbox.ReachOwnerAllowSet, "1013 . 9200")
	set(sitesandbox.ReachOwnerListenSet, "1013 . 4001")
	h.lists[sitesandbox.ReachOwnerAnySet] = "table inet celikpanel_reach {\n\tset owner_any {\n\t\ttype inet_service\n\t\tflags interval\n\t\telements = { 11000-11300 }\n\t}\n}\n"
	// Who listens now (second boundary review, B-1): root on 9300, an
	// account that is not a site's on 9400, the other site on 9600, the site
	// itself on 9700 (its own listener does not count) and on 4000.
	// The other site listens on 3001, 4000 and 8891 now (its dropped answers
	// there are shown).
	h.listeners = map[[2]int]bool{{0, 9300}: true, {1500, 9400}: true, {1013, 9600}: true, {1012, 9700}: true, {1013, 4000}: true, {1013, 3001}: true, {1013, 8891}: true}
	calls := len(h.calls)
	state := readReachState()
	want := []transport.ReachSeen{
		{Account: "shop_test", UID: 1012, Refused: []int{25, 6379, 8443, 9300, 9400, 9500, 9600, 9700, 21000}, Dropped: []int{9100}},
		// Round 5c (S-A2): owner_any's 11000-11300 does not hide 11211 - the
		// table refused it (owner_any opens no closed port).
		{Account: "app_test", UID: 1013, Refused: []int{11211}, Dropped: []int{3001, 4000, 8891}},
	}
	if len(state.Seen) != len(want) {
		t.Fatalf("%+v", state.Seen)
	}
	for i := range want {
		got := state.Seen[i]
		if got.Account != want[i].Account || got.UID != want[i].UID || fmt.Sprint(got.Refused) != fmt.Sprint(want[i].Refused) || fmt.Sprint(got.Dropped) != fmt.Sprint(want[i].Dropped) {
			t.Fatalf("%d: %+v, want %+v", i, got, want[i])
		}
	}
	// Each port named from the records and the listeners, never from the site.
	kinds := func(s transport.ReachSeen) string {
		words := []string{}
		for _, p := range s.Ports {
			words = append(words, fmt.Sprintf("%s:%d:%s:%s", p.Way, p.Port, p.Kind, p.Holder))
		}
		return strings.Join(words, " ")
	}
	// Round 5c (S-A3): a closed port nothing in the owner's file opens (25, the
	// panel's 8443, OpenDKIM's 8891) is a kind of its own; Redis and Memcached
	// stay "closed" (the owner's exact entry may open them).
	if got := kinds(state.Seen[0]); got != "refused:25:closed_never: refused:6379:closed: refused:8443:closed_never: refused:9300:service: refused:9400:account: refused:9500:nothing: refused:9600:site:app_test refused:9700:nothing: refused:21000:site:app_test dropped:9100:nothing:" {
		t.Fatalf("shop_test: %s", got)
	}
	if got := kinds(state.Seen[1]); got != "refused:11211:closed: dropped:3001:site:shop_test dropped:4000:nothing: dropped:8891:closed_never:" {
		t.Fatalf("app_test: %s", got)
	}
	for _, call := range h.calls[calls:] {
		if !strings.HasPrefix(call, "nft list ") && !strings.HasPrefix(call, "nft --check ") && !strings.HasPrefix(call, "systemctl is-enabled ") {
			t.Fatalf("the read changed something: %s", call)
		}
	}
	// The sync's answer carries them too (the step and Try again).
	if state := syncReach(reachRecords()); len(state.Seen) != 2 {
		t.Fatalf("sync: %+v", state.Seen)
	}
	// M-4: on a range lowered to start at 1024, 9100 may be a client's
	// ephemeral port: shown only while the site listens there.
	reachHostFacts = func() reachFacts {
		return reachFacts{Resolvers: []string{"127.0.0.53"}, UnprivilegedStart: 1024, UnprivilegedKnown: true, PanelPorts: []int{8443}, LocalPortStart: 1024, LocalPortKnown: true}
	}
	if state := readReachState(); len(state.Seen) != 2 || len(state.Seen[0].Dropped) != 0 {
		t.Fatalf("a lowered range: %+v", state.Seen)
	}
}

// TestReachSeenClosedNotHiddenByOwnerEntries (round 5c, S-A2): a refused
// attempt on a closed port is shown even where an owner_any port or range
// covers it (the table refuses it: owner_any opens no closed port), and even
// where the site's account has an exact entry for it when the port is one
// nothing in the owner's file opens (its refusal is real). An exact entry for
// an openable closed port (Redis) or for a port that is not closed, and an
// owner_any range over a port that is not closed, still hide what was refused
// before the entry. The panel's configured port is closed like the list.
func TestReachSeenClosedNotHiddenByOwnerEntries(t *testing.T) {
	h := newReachHost(t)
	syncReach(reachRecords())
	reachHostFacts = func() reachFacts {
		return reachFacts{Resolvers: []string{"127.0.0.53"}, UnprivilegedStart: 1024, UnprivilegedKnown: true, PanelPorts: []int{40000}}
	}
	set := func(name, elements string) {
		h.lists[name] = "table inet celikpanel_reach {\n\tset " + name + " {\n\t\ttypeof meta skuid . th dport\n\t\telements = { " + elements + " }\n\t}\n}\n"
	}
	set(sitesandbox.ReachSeenSet, "1012 . 6379 timeout 1d expires 1h, 1012 . 8306 timeout 1d expires 1h, 1012 . 40000 timeout 1d expires 1h, 1012 . 9250 timeout 1d expires 1h, "+
		"1013 . 8891 timeout 1d expires 1h, 1013 . 6379 timeout 1d expires 1h, 1013 . 9200 timeout 1d expires 1h, 1013 . 40000 timeout 1d expires 1h")
	set(sitesandbox.ReachOwnerAllowSet, "1013 . 8891, 1013 . 6379, 1013 . 9200, 1013 . 40000")
	h.lists[sitesandbox.ReachOwnerAnySet] = "table inet celikpanel_reach {\n\tset owner_any {\n\t\ttype inet_service\n\t\tflags interval\n\t\telements = { 6000-9999, 30000-50000 }\n\t}\n}\n"
	got := []string{}
	for _, s := range readReachState().Seen {
		got = append(got, fmt.Sprintf("%s:%v", s.Account, s.Refused))
	}
	if strings.Join(got, " ") != "shop_test:[6379 8306 40000] app_test:[8891 40000]" {
		t.Fatalf("seen: %v", got)
	}
}

// TestReachDroppedNotHiddenByNeverListen (round 5d, M6): an owner_listen
// entry on a port nothing in the owner's file opens (OpenDKIM's 8891, the
// panel's configured port) gives nothing, so the guard's drop there is shown;
// an entry on a port that is not closed still hides it.
func TestReachDroppedNotHiddenByNeverListen(t *testing.T) {
	h := newReachHost(t)
	syncReach(reachRecords())
	reachHostFacts = func() reachFacts {
		return reachFacts{Resolvers: []string{"127.0.0.53"}, UnprivilegedStart: 1024, UnprivilegedKnown: true, PanelPorts: []int{8443}}
	}
	set := func(name, elements string) {
		h.lists[name] = "table inet celikpanel_reach {\n\tset " + name + " {\n\t\ttypeof meta skuid . th dport\n\t\telements = { " + elements + " }\n\t}\n}\n"
	}
	set(sitesandbox.ReachGuardSeenSet, "1013 . 8891 timeout 1d expires 1h, 1013 . 8443 timeout 1d expires 1h, 1013 . 4001 timeout 1d expires 1h")
	set(sitesandbox.ReachOwnerListenSet, "1013 . 8891, 1013 . 8443, 1013 . 4001")
	got := []string{}
	for _, s := range readReachState().Seen {
		got = append(got, fmt.Sprintf("%s:%v", s.Account, s.Dropped))
	}
	if strings.Join(got, " ") != "app_test:[8443 8891]" {
		t.Fatalf("dropped: %v", got)
	}
}

// TestReachOwnerFileCreatedPrivate (round 5c, M-b): the owner's file is
// created readable by root alone (it names the accounts that hold entries);
// an existing file's mode is the owner's and is never changed.
func TestReachOwnerFileCreatedPrivate(t *testing.T) {
	newReachHost(t)
	syncReach(reachRecords())
	info, err := os.Stat(reachOwnerFilePath())
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("the owner's file at its creation: %v %v", info, err)
	}
	if err := os.Chmod(reachOwnerFilePath(), 0o644); err != nil {
		t.Fatal(err)
	}
	syncReach(reachRecords())
	if info, err := os.Stat(reachOwnerFilePath()); err != nil || info.Mode().Perm() != 0o644 {
		t.Fatalf("the owner's own mode was changed: %v %v", info, err)
	}
}

// TestReachClosedRecordsJournalNamesThePanelOnly (round 5c, M-g): the
// journal line about a record that names a closed port says "(the panel's
// port)" only when it is one of the panel's ports.
func TestReachClosedRecordsJournalNamesThePanelOnly(t *testing.T) {
	var buffer bytes.Buffer
	previous, flags := log.Writer(), log.Flags()
	log.SetOutput(&buffer)
	log.SetFlags(0)
	closedPorts := sitesandbox.ReachClosedPorts
	t.Cleanup(func() {
		log.SetOutput(previous)
		log.SetFlags(flags)
		sitesandbox.ReachClosedPorts = closedPorts
	})
	model := reachModel{Sites: []reachModelSite{{Account: "app_test", UID: 1013, Ports: []int{25000}}}}
	reachClosedRecords(&model, reachModel{}, []int{25000})
	if line := buffer.String(); !strings.Contains(line, "port 25000, which is closed to every site (the panel's port)") {
		t.Fatalf("the panel's port: %q", line)
	}
	// A fixed closed port inside the programs' range (none today; the list
	// may gain one): no word about the panel.
	buffer.Reset()
	sitesandbox.ReachClosedPorts = append(append([]int{}, closedPorts...), 26000)
	model = reachModel{Sites: []reachModelSite{{Account: "app_test", UID: 1013, Ports: []int{26000}}}}
	reachClosedRecords(&model, reachModel{}, []int{25000})
	if line := buffer.String(); !strings.Contains(line, "port 26000, which is closed to every site;") || strings.Contains(line, "panel") {
		t.Fatalf("a fixed closed port: %q", line)
	}
}

// TestReachSeenUnlistedAndFull (fifth fix round, S-5): a site account in
// seen_uids with no pair in either detail set (they were full) is shown with
// Unlisted; one with a pair - even a pair not shown - is not; an account that
// is not a site's never shows. A detail set at 90 % of its size or more
// names the site account holding most of it; below, nothing.
func TestReachSeenUnlistedAndFull(t *testing.T) {
	h := newReachHost(t)
	syncReach(reachRecords())
	set := func(name, typ, elements string) {
		h.lists[name] = "table inet celikpanel_reach {\n\tset " + name + " {\n\t\ttypeof " + typ + "\n\t\tsize 4096\n\t\tflags dynamic,timeout\n\t\ttimeout 1d\n\t\telements = { " + elements + " }\n\t}\n}\n"
	}
	set(sitesandbox.ReachSeenUIDsSet, "meta skuid", "1012 timeout 1d expires 3h, 1013 timeout 1d expires 3h, 1014 timeout 1d expires 3h, 1099 timeout 1d expires 3h")
	set(sitesandbox.ReachSeenSet, "meta skuid . th dport", "1012 . 6379 timeout 1d expires 3h")
	// 1013's only pair is a client's port where nothing of it listens: not
	// shown, yet its ports were recorded, so it is not "unlisted".
	set(sitesandbox.ReachGuardSeenSet, "meta skuid . th dport", "1013 . 50000 timeout 1d expires 3h")
	state := readReachState()
	got := []string{}
	for _, s := range state.Seen {
		got = append(got, fmt.Sprintf("%s:%v:%v", s.Account, s.Refused, s.Unlisted))
	}
	if strings.Join(got, " ") != "shop_test:[6379]:false blog_test:[]:true" {
		t.Fatalf("seen: %v", got)
	}
	if state.SeenFull != nil {
		t.Fatalf("not full: %+v", state.SeenFull)
	}
	// 90 % of 4096 is 3686.4: 3686 entries are below, 3687 are at it.
	fill := func(n int) {
		parts := []string{"1012 . 6379 timeout 1d expires 3h", "1014 . 9100 timeout 1d expires 3h"}
		for i := 0; len(parts) < n; i++ {
			parts = append(parts, fmt.Sprintf("1013 . %d timeout 1d expires 3h", 20000+i))
		}
		set(sitesandbox.ReachGuardSeenSet, "meta skuid . th dport", strings.Join(parts, ", "))
	}
	fill(3686)
	if state := readReachState(); state.SeenFull != nil {
		t.Fatalf("3686: %+v", state.SeenFull)
	}
	fill(3687)
	full := readReachState().SeenFull
	if full == nil || *full != (transport.ReachSeenFull{Set: sitesandbox.ReachGuardSeenSet, Account: "app_test", UID: 1013, Count: 3685, Total: 3687, Size: 4096}) {
		t.Fatalf("3687: %+v", full)
	}
}

// TestReachClosedRecordedPorts (fifth fix round, S-3): a record that names a
// closed port puts no own_ports entry for it - 1924 kept for a site recorded
// on it from before - in the file, the loaded table and a start's lines; a
// start of a program on such a port is refused with the port-taken words
// (the holder "a system service"); a program of the apps' range recorded on
// the panel's own port gets the records' port-taken note (a Node.js site's
// port has the panel's own line), which keeps its time and leaves with the
// record; what the site was refused on that port is shown, not hidden as
// "its own"; the panel-port choice reads the record's ports.
func TestReachClosedRecordedPorts(t *testing.T) {
	h := newReachHost(t)
	panel := agentPanelPort
	t.Cleanup(func() { agentPanelPort = panel })
	agentPanelPort = func() int { return 25000 }
	reachHostFacts = func() reachFacts {
		return reachFacts{Resolvers: []string{"127.0.0.53"}, UnprivilegedStart: 1024, UnprivilegedKnown: true, PanelPorts: []int{25000}}
	}
	req := reachRecords()
	req.Sites[2].Ports = []int{1924} // blog.test, kept on the tools' door from before
	req.Sites = append(req.Sites,
		transport.ReachSiteRecord{SubscriptionID: 3, DomainID: 20, Domain: "new.test", Ports: []int{6379, 3002}},
		transport.ReachSiteRecord{SubscriptionID: 3, DomainID: 21, Domain: "other.test", Ports: []int{25000}})
	reachClock = func() time.Time { return time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC) }
	state := syncReach(req)
	text := fileText(t)
	if state.State != transport.ReachInPlace || !strings.Contains(text, "1014 . 1924") || !strings.Contains(text, "1020 . 3002") || strings.Contains(text, "1020 . 6379") || strings.Contains(text, "1021 . 25000") {
		t.Fatalf("own_ports: %+v\n%s", state, text)
	}
	if h.loadedOwn["1020 . 6379"] || h.loadedOwn["1021 . 25000"] || !h.loadedOwn["1014 . 1924"] {
		t.Fatalf("the loaded table: %v", h.loadedOwn)
	}
	note := func(s transport.ReachState, account string) *transport.ReachRefusedStart {
		for i := range s.Refused {
			if s.Refused[i].Account == account {
				return &s.Refused[i]
			}
		}
		return nil
	}
	if n := note(state, "other_test"); n == nil || !n.Records || n.Cause != transport.ReachCausePortHeld || fmt.Sprint(n.Ports) != "[25000]" || !strings.Contains(n.Detail, "a system service") {
		t.Fatalf("the app on the panel's port: %+v", state.Refused)
	}
	if n := note(state, "new_test"); n != nil {
		t.Fatalf("a Node.js site's closed port has the panel's own line, not a note: %+v", n)
	}
	at := note(state, "other_test").At
	reachClock = func() time.Time { return time.Date(2026, 12, 3, 10, 5, 0, 0, time.UTC) }
	// Its program runs on that port: the note stays (the port is not held for it).
	h.listeners = map[[2]int]bool{{1021, 25000}: true}
	if n := note(syncReach(req), "other_test"); n == nil || n.At != at {
		t.Fatalf("the next sync: %+v (at %s)", n, at)
	}
	// The record no longer names the panel's port: the note leaves.
	req.Sites[4].Ports = []int{21005}
	if n := note(syncReach(req), "other_test"); n != nil {
		t.Fatalf("after the move: %+v", n)
	}
	// A start on a closed port is refused; on the kept 1924 it is not.
	var held errReachPortHeld
	if err := reachEnsurePorts(reachAccount{Name: "new_test", UID: 1020}, 6379); !errors.As(err, &held) || held.holder != transport.ReachHolderService || held.port != 6379 {
		t.Fatalf("a start on 6379: %v", err)
	}
	if err := reachEnsurePorts(reachAccount{Name: "other_test", UID: 1021}, 25000); !errors.As(err, &held) || held.port != 25000 {
		t.Fatalf("a start on the panel's port: %v", err)
	}
	if err := reachEnsurePorts(reachAccount{Name: "blog_test", UID: 1014}, 1924); err != nil || !h.loadedOwn["1014 . 1924"] {
		t.Fatalf("a start on the kept 1924: %v %v", err, h.loadedOwn)
	}
	// What it was refused on its recorded closed port is shown.
	h.lists[sitesandbox.ReachSeenSet] = "table inet celikpanel_reach {\n\tset reach_seen {\n\t\ttypeof meta skuid . th dport\n\t\telements = { 1020 . 6379 timeout 1d expires 1h, 1014 . 1924 timeout 1d expires 1h }\n\t}\n}\n"
	seen := readReachState().Seen
	if len(seen) != 1 || seen[0].Account != "new_test" || fmt.Sprint(seen[0].Refused) != "[6379]" {
		t.Fatalf("seen: %+v", seen)
	}
	// The panel-port choice reads the record's ports.
	if names := reachRecordedPortNames(); names[3002] == "" || names[1924] == "" || names[3306] != "" {
		t.Fatalf("the recorded ports: %v", names)
	}
}

// TestReachHostLines (second boundary review S-5, S-6): per site account,
// the ports it listens on now that are not its own (its record's, or the
// owner's owner_listen entries for it), counted with the first ten; the
// unprivileged start as read now. Read only; the sync's answer has them too.
func TestReachHostLines(t *testing.T) {
	h := newReachHost(t)
	reachHostFacts = func() reachFacts {
		return reachFacts{Resolvers: []string{"127.0.0.53"}, UnprivilegedStart: 80, UnprivilegedKnown: true}
	}
	syncReach(reachRecords())
	h.lists[sitesandbox.ReachOwnerListenSet] = "table inet celikpanel_reach {\n\tset owner_listen {\n\t\ttypeof meta skuid . th dport\n\t\telements = { 1012 . 9400 }\n\t}\n}\n"
	h.listeners = map[[2]int]bool{
		{1012, 3001}: true, {1012, 9300}: true, {1012, 9400}: true, // its own, a stray one, one the owner allowed
		{1013, 21000}: true, {0, 9300}: true, {1500, 9301}: true, // its own; root and an account that is not a site's
	}
	for p := 5000; p < 5012; p++ {
		h.listeners[[2]int{1013, p}] = true
	}
	calls := len(h.calls)
	state := readReachState()
	if !state.UnprivilegedKnown || state.UnprivilegedStart != 80 {
		t.Fatalf("the start: %+v", state)
	}
	got := fmt.Sprint(state.Wide)
	if got != "[{app_test 1013 12 [5000 5001 5002 5003 5004 5005 5006 5007 5008 5009]} {shop_test 1012 1 [9300]}]" {
		t.Fatalf("wide: %s", got)
	}
	for _, call := range h.calls[calls:] {
		if !strings.HasPrefix(call, "nft list ") && !strings.HasPrefix(call, "nft --check ") && !strings.HasPrefix(call, "systemctl is-enabled ") {
			t.Fatalf("the read changed something: %s", call)
		}
	}
	if state := syncReach(reachRecords()); fmt.Sprint(state.Wide) != got || state.UnprivilegedStart != 80 {
		t.Fatalf("sync: %+v", state)
	}
}

// TestReachRefusalWordsACustomerMayRead (review L-M9): what a refused start
// answers its caller names no path, no table and no command; a held port
// names only the holder's kind.
func TestReachRefusalWordsACustomerMayRead(t *testing.T) {
	for _, no := range []string{"/", "nft", "reach table", "celikpanel_reach", "sudo", "systemctl"} {
		if strings.Contains(reachEntryRefusedSentence, no) {
			t.Fatalf("the sentence names %q", no)
		}
	}
	h := newReachHost(t)
	syncReach(reachRecords())
	h.refuse["-f -"] = "Error: Could not process rule: No buffer space available\n"
	if err := reachEnsurePorts(reachAccount{Name: "shop_test", UID: 1012}, 3002); err == nil || err.Error() != reachEntryRefusedSentence {
		t.Fatalf("%v", err)
	}
	if model, _ := loadReachModel(); model.latestRefused() == nil || !strings.Contains(model.latestRefused().Detail, "No buffer space available") {
		t.Fatalf("the administrator's words were not kept: %+v", model.Refused)
	}
	if err := reachEnsurePorts(reachAccount{Name: "root", UID: 0}, 3002); err == nil || err.Error() != reachEntryRefusedSentence {
		t.Fatalf("a system account: %v", err)
	}
}
