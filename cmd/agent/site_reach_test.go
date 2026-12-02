package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/sitesandbox"
	"github.com/alicelik/celikpanel/internal/transport"
)

// reachHost is a fake server for the reach table's writer: its files in a
// test folder, nft and systemctl recorded.
type reachHost struct {
	dir        string
	calls      []string
	stdins     []string
	loaded     bool
	refuse     map[string]string // an nft argument line -> nft's words when it refuses
	enabled    string
	listeners  map[[2]int]bool
	unresolved map[string]bool
}

func newReachHost(t *testing.T) *reachHost {
	t.Helper()
	h := &reachHost{dir: t.TempDir(), refuse: map[string]string{}, enabled: "enabled", listeners: map[[2]int]bool{}, unresolved: map[string]bool{}}
	for _, d := range []string{"lib", "units", "etc", "state"} {
		if err := os.MkdirAll(filepath.Join(h.dir, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	saved := []func(){}
	keep := func(restore func()) { saved = append(saved, restore) }
	egressDir, unitDirFn, ledger, model, owner := sandboxEgressDir, sandboxUnitDir, sandboxLedgerPath, reachModelPath, reachOwnerDir
	nft, supported, loaded, listeners, lookup, systemctl := reachNFT, reachSupported, reachLoaded, reachListeners, reachLookupSite, appUnitSystemctl
	ensure, forget, addDB := reachEnsurePorts, reachForgetPorts, reachAddDatabasePorts
	facts := reachHostFacts
	keep(func() { reachHostFacts = facts })
	reachHostFacts = func() ([]string, int, bool) { return []string{"127.0.0.53"}, 1024, true }
	keep(func() { reachClock = time.Now })
	keep(func() {
		sandboxEgressDir, sandboxUnitDir, sandboxLedgerPath, reachModelPath, reachOwnerDir = egressDir, unitDirFn, ledger, model, owner
		reachNFT, reachSupported, reachLoaded, reachListeners, reachLookupSite, appUnitSystemctl = nft, supported, loaded, listeners, lookup, systemctl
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
	reachEnsurePorts, reachForgetPorts, reachAddDatabasePorts = reachEnsurePortsOnHost, reachForgetPortsOnHost, reachAddDatabasePortsOnHost
	reachSupported = func() bool { return true }
	reachLoaded = func() bool { return h.loaded }
	reachListeners = func() map[[2]int]bool { return h.listeners }
	reachLookupSite = func(site transport.ReachSiteRecord) (reachAccount, error) {
		if h.unresolved[site.Domain] {
			return reachAccount{}, errors.New("the site's system account is missing")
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
		if len(args) == 2 && args[0] == "-f" && args[1] == reachFilePath() {
			h.loaded = true
		}
		return nil, nil
	}
	appUnitSystemctl = func(args ...string) ([]byte, error) {
		h.calls = append(h.calls, "systemctl "+strings.Join(args, " "))
		h.stdins = append(h.stdins, "")
		if len(args) > 0 && args[0] == "is-enabled" {
			return []byte(h.enabled + "\n"), nil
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
	raw, err := os.ReadFile(reachFilePath())
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	// Root alone reads it (review A, minor): it names every site's account.
	if info, err := os.Stat(reachFilePath()); err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("the file's mode: %v %v", info.Mode(), err)
	}
	if !strings.Contains(text, "add element inet celikpanel_reach dns_v4 { 127.0.0.0/8 }\n") {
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
	unit, err := os.ReadFile(filepath.Join(h.dir, "units", sitesandbox.ReachUnit))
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
	if err != nil || !model.Installed || len(model.Sites) != 3 {
		t.Fatalf("record: %+v %v", model, err)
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
	// The owner's file is never rewritten.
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
	if state.State != transport.ReachNotInstalled || len(h.calls) != 0 {
		t.Fatalf("state %+v, calls %q", state, h.calls)
	}
	if _, err := os.Stat(reachFilePath()); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("a file was written before the step")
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
// table is installed is only recorded (the step renders it); afterwards it
// is written to the file and added to the loaded table by "add element" in
// one transaction, without loading the whole table again.
func TestReachEnsurePortsBeforeAndAfterInstall(t *testing.T) {
	h := newReachHost(t)
	if err := reachEnsurePorts(reachAccount{Name: "new_test", UID: 1020}, 30000); err != nil {
		t.Fatal(err)
	}
	if len(h.calls) != 0 {
		t.Fatalf("nothing is installed yet, yet: %q", h.calls)
	}
	req := reachRecords()
	state := syncReach(req)
	if state.State != transport.ReachInPlace {
		t.Fatalf("%+v", state)
	}
	raw, _ := os.ReadFile(reachFilePath())
	if !strings.Contains(string(raw), "1020 . 30000") {
		t.Fatal("a port a start path added a moment ago was lost by a step whose records do not name it yet")
	}
	// Long after, with no record and no listener, it goes.
	reachClock = func() time.Time { return time.Now().Add(time.Hour) }
	syncReach(req)
	raw, _ = os.ReadFile(reachFilePath())
	if strings.Contains(string(raw), "1020 . 30000") {
		t.Fatal("an entry no record and no listener holds stayed")
	}
	reachClock = time.Now
	h.calls, h.stdins = nil, nil
	if err := reachEnsurePorts(reachAccount{Name: "new_test", UID: 1020}, 30000); err != nil {
		t.Fatal(err)
	}
	raw, _ = os.ReadFile(reachFilePath())
	if !strings.Contains(string(raw), "1020 . 30000") {
		t.Fatalf("the file lacks the entry:\n%s", raw)
	}
	add := h.has("nft -f -")
	if add < 0 || h.stdins[add] != "add element inet celikpanel_reach site_uids { 1020 }\nadd element inet celikpanel_reach own_ports { 1020 . 30000 }\n" {
		t.Fatalf("calls %q stdins %q", h.calls, h.stdins)
	}
	if h.has("nft -f "+reachFilePath()) >= 0 {
		t.Fatal("one site's entry reloaded the whole table")
	}
	// Not loaded (flushed): the file has it; the program still starts.
	h.loaded, h.calls = false, nil
	if err := reachEnsurePorts(reachAccount{Name: "new_test", UID: 1020}, 30002); err != nil {
		t.Fatal(err)
	}
	if h.has("nft -f -") >= 0 {
		t.Fatal("added to a table that is not loaded")
	}
}

// TestReachEnsurePortsFailsWhenNotWritten: an entry that cannot be written
// is the program's start failing with the reason.
func TestReachEnsurePortsFailsWhenNotWritten(t *testing.T) {
	h := newReachHost(t)
	syncReach(reachRecords())
	h.refuse["-f -"] = "Error: Could not process rule: No buffer space available\n"
	err := reachEnsurePorts(reachAccount{Name: "shop_test", UID: 1012}, 3002)
	if err == nil || !strings.Contains(err.Error(), "No buffer space available") {
		t.Fatalf("err %v", err)
	}
	// The file was put back: it does not promise what is not loaded.
	raw, _ := os.ReadFile(reachFilePath())
	if strings.Contains(string(raw), "1012 . 3002") {
		t.Fatal("the file kept an entry the table refused")
	}
	if err := reachEnsurePorts(reachAccount{Name: "root", UID: 0}, 3002); err == nil {
		t.Fatal("a system account was accepted")
	}
}

// TestReachOwnerChangedFile: CelikPanel's file changed by the server owner
// is kept and loaded as it is; a new port not in it fails the start with
// the commands; a port it already holds starts.
func TestReachOwnerChangedFile(t *testing.T) {
	newReachHost(t)
	syncReach(reachRecords())
	raw, _ := os.ReadFile(reachFilePath())
	changed := strings.Replace(string(raw), "1012 . 3001", "1012 . 3001, 1012 . 3003", 1) + "# mine\n"
	if err := os.WriteFile(reachFilePath(), []byte(changed), 0o644); err != nil {
		t.Fatal(err)
	}
	err := reachEnsurePorts(reachAccount{Name: "shop_test", UID: 1012}, 3009)
	var kept errReachFileKept
	if !errors.As(err, &kept) || !strings.Contains(err.Error(), "cp ") {
		t.Fatalf("err %v", err)
	}
	if err := reachEnsurePorts(reachAccount{Name: "shop_test", UID: 1012}, 3003); err != nil {
		t.Fatalf("a port the owner's file holds: %v", err)
	}
	after, _ := os.ReadFile(reachFilePath())
	if string(after) != changed {
		t.Fatal("the owner's version was overwritten")
	}
	state := syncReach(reachRecords())
	if !state.FileKept || state.PendingPath == "" || state.State != transport.ReachInPlace {
		t.Fatalf("state %+v", state)
	}
}

// TestReachSyncKeepsListenedPorts: a step that read the records a moment
// before a port was recorded never takes the entry of a program that runs.
func TestReachSyncKeepsListenedPorts(t *testing.T) {
	h := newReachHost(t)
	syncReach(reachRecords())
	if err := reachEnsurePorts(reachAccount{Name: "shop_test", UID: 1012}, 3005, 3006); err != nil {
		t.Fatal(err)
	}
	h.listeners[[2]int{1012, 3005}] = true
	h.listeners[[2]int{1013, 3006}] = true // another account on that port: no entry for shop_test
	reachClock = func() time.Time { return time.Now().Add(time.Hour) }
	syncReach(reachRecords())
	raw, _ := os.ReadFile(reachFilePath())
	if !strings.Contains(string(raw), "1012 . 3005") || strings.Contains(string(raw), "1012 . 3006") {
		t.Fatalf("own_ports:\n%s", raw)
	}
	// Removing: a listened port stays, a free one goes.
	if err := reachForgetPorts("shop_test", false, 3005, 3001); err != nil {
		t.Fatal(err)
	}
	raw, _ = os.ReadFile(reachFilePath())
	if !strings.Contains(string(raw), "1012 . 3005") || strings.Contains(string(raw), "1012 . 3001") {
		t.Fatalf("after removal:\n%s", raw)
	}
	if h.has("nft -f "+reachFilePath()) < 0 {
		t.Fatal("a removal loads the whole file (one transaction)")
	}
}

// TestReachUnresolvedSite: a site whose account cannot be proved gets no
// entry and is named.
func TestReachUnresolvedSite(t *testing.T) {
	h := newReachHost(t)
	h.unresolved["app.test"] = true
	state := syncReach(reachRecords())
	if len(state.Unresolved) != 1 || state.Unresolved[0] != "app.test" {
		t.Fatalf("%+v", state)
	}
}

// TestReachTurnedOffByOwner: the owner's "systemctl disable" is kept: no
// load, no enable.
func TestReachTurnedOffByOwner(t *testing.T) {
	h := newReachHost(t)
	syncReach(reachRecords())
	h.enabled, h.calls = "disabled", nil
	state := syncReach(reachRecords())
	if state.State != transport.ReachTurnedOff || h.has("nft -f "+reachFilePath()) >= 0 || h.has("systemctl enable "+sitesandbox.ReachUnit) >= 0 {
		t.Fatalf("state %+v calls %q", state, h.calls)
	}
	if read := readReachState(); read.State != transport.ReachTurnedOff {
		t.Fatalf("read %+v", read)
	}
	// While it is off, the file keeps up (nothing is loaded), so the table
	// the owner turns on again holds every port given meanwhile.
	h.calls = nil
	if err := reachEnsurePorts(reachAccount{Name: "new_test", UID: 1020}, 30000); err != nil {
		t.Fatal(err)
	}
	if err := reachAddDatabasePorts(5440); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(reachFilePath())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "1020 . 30000") || !strings.Contains(string(raw), "5440") {
		t.Fatalf("the file did not keep up while the table was off:\n%s", raw)
	}
	for _, c := range h.calls {
		if strings.HasPrefix(c, "nft -f") {
			t.Fatalf("loaded while turned off: %q", h.calls)
		}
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
	raw, _ := os.ReadFile(reachFilePath())
	if !strings.Contains(string(raw), "3306, 5432, 5440 }") {
		t.Fatalf("file:\n%s", raw)
	}
}

func TestParseResolvConf(t *testing.T) {
	got := parseResolvConf("# comment\nnameserver 127.0.0.53\noptions edns0\nnameserver   192.0.2.10 \nsearch test\nnameserver\n")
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
