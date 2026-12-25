package main

import (
	"context"
	"errors"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/dbmanagerpin"
	"github.com/alicelik/celikpanel/internal/sitesandbox"
	"github.com/alicelik/celikpanel/internal/transport"
)

// dbmFake is a stand-in host: systemctl answers from maps and records every
// call; nothing reaches the host's systemd. It prints the forms systemd 257
// printed in the guest for running, stopped, failed and not-loaded units
// (fix round 1; see the hand-back for each form's source):
//
//   - an instance of a loaded template that never ran: LoadState=loaded,
//     ActiveState=inactive, SubState=dead, Result=success, ControlGroup=
//     (empty), MainPID=0; it is not in list-units;
//   - a running service: active/running, ControlGroup=/<slice>/<unit>;
//   - a stop of a running unit: inactive/dead/success, ControlGroup= empty;
//   - a unit killed by a signal: failed/failed/signal, ControlGroup= empty;
//     systemctl stop of a failed unit answers 0 and leaves it failed;
//   - a unit whose template is gone: LoadState=not-found,
//     inactive/dead/success; systemctl stop of it answers "Unit ... not
//     loaded." with status 5, reset-failed of a unit not loaded with 1;
//   - a unit that runs while its template is deleted and systemd reloaded
//     (notFound): LoadState=not-found with its active state and cgroup, and
//     a stop reaches it (inferred, not seen: on the real-system list);
//   - systemctl stop with patterns that match nothing answers 0.
type dbmFake struct {
	t     *testing.T
	sys   *dbManagerSystem
	mu    sync.Mutex
	calls []string
	// states are the units systemd has loaded: "ActiveState/SubState/Result".
	states   map[string]string
	restarts map[string]string
	// leftover: a process is left in the unit's cgroup.
	leftover map[string]bool
	// notFound: systemd still holds the unit (it runs, or ran) but no longer
	// finds its file: the owner deleted the template and reloaded (fix round
	// 2; inferred from systemd's behaviour, on the real-system list).
	notFound map[string]bool
	// stopTo: what a stop leaves of a running unit ("" is inactive).
	stopTo     map[string]string
	dropIns    map[string]string // unit -> drop-in paths
	needReload bool
	// fail makes a systemctl verb fail.
	fail      map[string]error
	leases    int
	leaseErrs []error
	busy      bool
	program   []byte
	// onStop runs at every systemctl stop (the units' end).
	onStop func(args []string)
	// showEdit changes a read-back show's text.
	showEdit func(unit, text string) string
	// egressCalls counts the SMTP block's files put in place (part D);
	// egressErr makes that fail.
	egressCalls int
	egressErr   error
}

func newDBMFake(t *testing.T, carried bool, engines dbManagerEngines) *dbmFake {
	t.Helper()
	dir := t.TempDir()
	f := &dbmFake{t: t, states: map[string]string{}, restarts: map[string]string{}, leftover: map[string]bool{}, notFound: map[string]bool{},
		stopTo: map[string]string{}, dropIns: map[string]string{}, fail: map[string]error{}, program: []byte("the program")}
	for _, d := range []string{"units", "etc", "run", "bin"} {
		if err := os.MkdirAll(filepath.Join(dir, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	_ = os.WriteFile(filepath.Join(dir, "etc", "passwd"), []byte("root:x:0:0::/root:/bin/sh\ncelikpanel:x:990:990::/:/usr/sbin/nologin\n"), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "etc", "group"), []byte("root:x:0:\ncelikpanel:x:990:\n"), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "bin", "celikdbmanager"), f.program, 0o755)
	pin := dbmanagerpin.Carried{ProgramSHA256: sha256HexOf(f.program), MemoryMaxMiB: 256, LargeAnswers: 2}
	now := time.Unix(1000, 0)
	f.sys = &dbManagerSystem{
		unitDir: filepath.Join(dir, "units"), etcDir: filepath.Join(dir, "etc"), socketDir: filepath.Join(dir, "run"),
		recordPath: filepath.Join(dir, "record.json"), program: filepath.Join(dir, "bin", "celikdbmanager"), release: "N",
		systemctl: f.systemctl,
		caps: func(context.Context) sitesandbox.Caps {
			return sitesandbox.Caps{SystemdVersion: 257, BPFFramework: true, CgroupV2: true, NFTSocketCgroup: true}
		},
		egress: func(context.Context, sitesandbox.Caps) error {
			f.egressCalls++
			return f.egressErr
		},
		memTotal: func() (int, error) { return 2048, nil },
		engines:  func(context.Context) dbManagerEngines { return engines },
		probe:    func(context.Context) (string, string) { return sitesandbox.DBMProbeEnforced, "test" },
		carried:  func() (dbmanagerpin.Carried, bool) { return pin, carried },
		version:  func() string { return "v0.1.0-beta.9" },
		withLease: func(fn func(context.Context) error) (bool, error) {
			f.leases++
			if f.busy {
				return true, nil
			}
			err := fn(context.Background())
			f.leaseErrs = append(f.leaseErrs, err)
			return false, err
		},
		now: func() time.Time { return now },
	}
	dbManagerRendered.Store(false)
	dbManagerLastRender.Store(nil)
	dbManagerRenderSucceeded()
	t.Cleanup(func() { dbManagerRendered.Store(false); dbManagerLastRender.Store(nil); dbManagerRenderSucceeded() })
	return f
}

// template is the template file a unit instance comes from.
func dbmTemplateOf(unit string) string {
	name, rest, ok := strings.Cut(unit, "@")
	if !ok {
		return unit
	}
	_, suffix, _ := strings.Cut(rest, ".")
	return name + "@." + suffix
}

// loaded: systemd can load the unit (its template is on disk, or it is held).
func (f *dbmFake) loaded(unit string) bool {
	if _, held := f.states[unit]; held {
		return true
	}
	_, err := os.Stat(filepath.Join(f.sys.unitDir, dbmTemplateOf(unit)))
	return err == nil
}

func (f *dbmFake) state(unit string) (active, sub, result string) {
	st := f.states[unit]
	if st == "" {
		st = "inactive/dead/success"
	}
	p := strings.Split(st, "/")
	return p[0], p[1], p[2]
}

// targets expands names and patterns over the loaded units.
func (f *dbmFake) targets(args []string) (out []string, notLoaded []string) {
	for _, a := range args {
		if strings.HasPrefix(a, "-") {
			continue
		}
		if strings.Contains(a, "*") {
			for unit := range f.states {
				if ok, _ := path.Match(a, unit); ok {
					out = append(out, unit)
				}
			}
			continue
		}
		if f.loaded(a) {
			out = append(out, a)
		} else {
			notLoaded = append(notLoaded, a)
		}
	}
	sort.Strings(out)
	return out, notLoaded
}

func (f *dbmFake) systemctl(args ...string) ([]byte, error) {
	f.mu.Lock()
	f.calls = append(f.calls, strings.Join(args, " "))
	f.mu.Unlock()
	if err := f.fail[args[0]]; err != nil {
		return []byte("Failed to " + args[0] + ": " + err.Error()), err
	}
	switch args[0] {
	case "list-units":
		var stateFilter []string
		for _, a := range args {
			if v, ok := strings.CutPrefix(a, "--state="); ok {
				stateFilter = strings.Split(v, ",")
			}
		}
		units, _ := f.targets(args[1:])
		var out []string
		for _, unit := range units {
			active, sub, _ := f.state(unit)
			if len(stateFilter) > 0 && !contains(stateFilter, active) {
				continue
			}
			load := "loaded"
			if f.notFound[unit] {
				load = "not-found"
			}
			out = append(out, unit+" "+load+" "+active+" "+sub+" description")
		}
		return []byte(strings.Join(out, "\n")), nil
	case "stop":
		units, notLoaded := f.targets(args[1:])
		for _, unit := range units {
			if active, _, _ := f.state(unit); dbmRunning(active) {
				if to := f.stopTo[unit]; to != "" {
					f.states[unit] = to
				} else {
					f.states[unit] = "inactive/dead/success"
				}
			}
		}
		if f.onStop != nil {
			f.onStop(args[1:])
		}
		if len(notLoaded) > 0 {
			return []byte("Failed to stop " + notLoaded[0] + ": Unit " + notLoaded[0] + " not loaded."), errors.New("exit status 5")
		}
	case "reset-failed":
		units, notLoaded := f.targets(args[1:])
		for _, unit := range units {
			if active, _, _ := f.state(unit); active == "failed" {
				delete(f.states, unit)
			} else {
				notLoaded = append(notLoaded, unit)
			}
		}
		if len(notLoaded) > 0 {
			return []byte("Failed to reset failed state of unit " + notLoaded[0] + ": Unit " + notLoaded[0] + " not loaded."), errors.New("exit status 1")
		}
	case "start":
		for _, unit := range args[1:] {
			f.states[unit] = "active/listening/success"
		}
	case "show":
		unit, props := args[1], strings.Split(args[3], ",")
		return []byte(f.show(unit, props)), nil
	}
	return nil, nil
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

// dbm257Deny and dbm257Allow are how systemd 257 printed the address rules
// with the metadata prefixes, "any" and "localhost" (seen in the guest).
const (
	dbm257Deny  = "fd00:ec2::254/128 100.100.100.200/32 fe80::/10 0.0.0.0/0 169.254.0.0/16 ::/0"
	dbm257Allow = "::1/128 127.0.0.0/8"
)

// show prints the requested properties as systemd would for a unit written
// by this release: every requested property, empty when unset.
func (f *dbmFake) show(unit string, props []string) string {
	_, rest, _ := strings.Cut(unit, "@")
	id, _, _ := strings.Cut(rest, ".")
	sub, _ := strconv.ParseInt(id, 10, 64)
	var e map[string]sitesandbox.Expectation
	template := sitesandbox.DBManagerServiceTemplate
	service := false
	switch {
	case strings.HasPrefix(unit, "celikpanel-dbmanager-http@"):
		e, template = sitesandbox.DBManagerSocketExpected("http", sub), sitesandbox.DBManagerSocketTemplate("http", "")
	case strings.HasPrefix(unit, "celikpanel-dbmanager-control@"):
		e, template = sitesandbox.DBManagerSocketExpected("control", sub), sitesandbox.DBManagerSocketTemplate("control", "")
	default:
		service = true
		record, _ := loadDBManagerRecord(f.sys.recordPath)
		engines := f.sys.engines(context.Background())
		// systemd shows what the files on disk were rendered from (part D
		// fix round 1: the last render's answer of the SMTP block).
		caps, noBlock := f.sys.caps(context.Background()), false
		if last := dbManagerLastRender.Load(); last != nil {
			caps, noBlock = last.Caps, last.NoBlock
		}
		e = sitesandbox.DBManagerExpected(caps, 2, 256,
			sitesandbox.DBManagerNetwork{PostgreSQL: engines.PostgreSQL && !noBlock, AddressRules: record.AddressRules()}, sub)
	}
	active, subState, result := f.state(unit)
	loaded := f.loaded(unit) && !f.notFound[unit]
	values := map[string]string{"LoadState": "not-found", "ActiveState": active, "SubState": subState, "Result": result,
		"NeedDaemonReload": "no", "ControlGroup": "", "FragmentPath": "", "DropInPaths": ""}
	if loaded {
		values["LoadState"] = "loaded"
		values["FragmentPath"] = filepath.Join(f.sys.unitDir, template)
		values["DropInPaths"] = f.dropIns[unit]
		if f.needReload {
			values["NeedDaemonReload"] = "yes"
		}
		for name, want := range e {
			value := want.Value
			switch {
			case name == "IPAddressDeny" && len(want.Sets) > 0:
				value = dbm257Deny
			case name == "IPAddressAllow" && len(want.Set) > 0:
				value = dbm257Allow
			case len(want.Sets) > 0:
				value = strings.Join(want.Sets[0], " ")
			case len(want.Set) > 0:
				value = strings.Join(want.Set, " ")
			case len(want.Either) > 0:
				value = want.Either[0]
			case len(want.Also) > 0:
				value = strings.Join(append([]string{want.Value}, want.Also...), " ")
			}
			values[name] = value
		}
	}
	if service {
		values["NRestarts"] = f.restarts[unit]
		if values["NRestarts"] == "" {
			values["NRestarts"] = "0"
		}
	}
	if dbmRunning(active) && service || f.leftover[unit] {
		values["ControlGroup"] = "/" + sitesandbox.DBManagerSlice + "/" + unit
	}
	var b strings.Builder
	for _, p := range props {
		if v, ok := values[p]; ok || service || p != "NRestarts" {
			b.WriteString(p + "=" + v + "\n")
		}
	}
	text := b.String()
	if f.showEdit != nil {
		text = f.showEdit(unit, text)
	}
	return text
}

func (f *dbmFake) called(prefix string) []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []string
	for _, c := range f.calls {
		if strings.HasPrefix(c, prefix) {
			out = append(out, c)
		}
	}
	return out
}

func (f *dbmFake) record() sitesandbox.DBManagerRecord {
	f.t.Helper()
	r, err := loadDBManagerRecord(f.sys.recordPath)
	if err != nil {
		f.t.Fatal(err)
	}
	return r
}

var dbmMariaDB = dbManagerEngines{MariaDB: true, List: []transport.DBManagerEngine{{Engine: "mariadb", Socket: "/run/mysqld/mysqld.sock"}}}

var dbmBoth = dbManagerEngines{MariaDB: true, PostgreSQL: true, List: dbmMariaDB.List}

func dbmInstalled(t *testing.T, f *dbmFake) {
	t.Helper()
	if resp := f.sys.Install(context.Background()); !resp.OK {
		t.Fatalf("install: %+v", resp)
	}
	f.calls = nil
}

// TestDBManagerNotCarriedRefusesBeforeAnything: a build that carries no
// program (every build of this slice) refuses Install and Prepare before
// writing or starting anything, Render writes nothing, and Stop,
// StopInstances and Remove still work (decision of 9 December 2026); on a
// server where the tool never was they write nothing, reload nothing and
// run no stop (fix round 1).
func TestDBManagerNotCarriedRefusesBeforeAnything(t *testing.T) {
	if _, ok := dbmanagerpin.Current(); ok {
		t.Fatal("a build without the release's carrying step carries no program")
	}
	f := newDBMFake(t, false, dbmMariaDB)
	for name, resp := range map[string]transport.DBManagerResponse{
		"install": f.sys.Install(context.Background()),
		"prepare": f.sys.Prepare(context.Background(), 7),
	} {
		if resp.OK || resp.Code != dbmNotCarried || resp.Kind != transport.DBManagerKindPrerequisite {
			t.Fatalf("%s: %+v", name, resp)
		}
	}
	if resp := f.sys.Render(context.Background(), true); resp.Code != dbmNotCarried {
		t.Fatalf("render: %+v", resp)
	}
	if len(f.calls) != 0 || f.leases != 0 {
		t.Fatalf("calls %q leases %d", f.calls, f.leases)
	}
	if resp := f.sys.Stop(context.Background(), 7); !resp.OK {
		t.Fatalf("stop: %+v", resp)
	}
	if resp := f.sys.StopInstances(context.Background()); !resp.OK {
		t.Fatalf("stop instances: %+v", resp)
	}
	resp := f.sys.Remove(context.Background())
	if !resp.OK || !strings.Contains(resp.Detail, "nothing was removed") {
		t.Fatalf("remove: %+v", resp)
	}
	if len(f.called("stop")) != 0 || len(f.called("daemon-reload")) != 0 {
		t.Fatalf("without the tool: %q", f.calls)
	}
	if _, err := os.Stat(f.sys.recordPath); err == nil {
		t.Fatal("Remove wrote a record on a server that never had the tool")
	}
	if entries, _ := os.ReadDir(f.sys.unitDir); len(entries) != 0 {
		t.Fatal("a file was written")
	}
}

func TestDBManagerInstallNeedsAnEngine(t *testing.T) {
	f := newDBMFake(t, true, dbManagerEngines{})
	resp := f.sys.Install(context.Background())
	if resp.OK || resp.Code != dbmNoEngine || resp.Kind != transport.DBManagerKindPrerequisite {
		t.Fatalf("%+v", resp)
	}
	if entries, _ := os.ReadDir(f.sys.unitDir); len(entries) != 0 {
		t.Fatal("written without an engine")
	}
}

// TestDBManagerPrepareRefusesWhenNoEngineIsLeft: the last engine removed
// after the tool, Prepare refuses with a code of its own (fix round 1).
func TestDBManagerPrepareRefusesWhenNoEngineIsLeft(t *testing.T) {
	f := newDBMFake(t, true, dbmMariaDB)
	dbmInstalled(t, f)
	f.sys.engines = func(context.Context) dbManagerEngines { return dbManagerEngines{} }
	resp := f.sys.Prepare(context.Background(), 7)
	if resp.OK || resp.Code != dbmNoEngine || resp.Kind != transport.DBManagerKindPrerequisite {
		t.Fatalf("%+v", resp)
	}
	if len(f.called("start")) != 0 {
		t.Fatal("started without an engine")
	}
}

// TestDBManagerAgentStartWritesNothing: nothing renders until the first
// Prepare, which takes a lease of its own once; later Prepares do not.
func TestDBManagerAgentStartWritesNothing(t *testing.T) {
	f := newDBMFake(t, true, dbmMariaDB)
	dbmInstalled(t, f)
	dbManagerRendered.Store(false) // an Agent start
	if f.leases != 0 || len(f.calls) != 0 {
		t.Fatal("the start did something")
	}
	if resp := f.sys.Prepare(context.Background(), 7); !resp.OK {
		t.Fatalf("%+v", resp)
	}
	if resp := f.sys.Prepare(context.Background(), 7); !resp.OK {
		t.Fatalf("%+v", resp)
	}
	if f.leases != 1 || f.leaseErrs[0] != nil {
		t.Fatalf("leases %d %v", f.leases, f.leaseErrs)
	}
}

func TestDBManagerFirstPrepareAnswersPreparingWhileTheLeaseIsHeld(t *testing.T) {
	f := newDBMFake(t, true, dbmMariaDB)
	dbmInstalled(t, f)
	dbManagerRendered.Store(false)
	f.busy = true
	if resp := f.sys.Prepare(context.Background(), 7); resp.Code != dbmPreparing || resp.Kind != transport.DBManagerKindPrerequisite {
		t.Fatalf("%+v", resp)
	}
	if len(f.called("start")) != 0 {
		t.Fatal("started while preparing")
	}
}

// TestDBManagerPrepareLeaseRecordsTheRendersResult: the lease of a Prepare's
// Render records the step's real result, never an unconditional success
// (fix round 1, B5), and a Render that keeps failing takes the lease (and
// would run the probe) at most once a minute (A minor 3).
func TestDBManagerPrepareLeaseRecordsTheRendersResult(t *testing.T) {
	f := newDBMFake(t, true, dbmMariaDB)
	dbmInstalled(t, f)
	dbManagerRendered.Store(false)
	f.sys.memTotal = func() (int, error) { return 0, errors.New("no meminfo") }
	resp := f.sys.Prepare(context.Background(), 7)
	if resp.OK || resp.Code != dbmHostUnreadable || resp.Kind != transport.DBManagerKindUnknown {
		t.Fatalf("%+v", resp)
	}
	if f.leases != 1 || f.leaseErrs[0] == nil || !strings.Contains(f.leaseErrs[0].Error(), dbmHostUnreadable) {
		t.Fatalf("the lease recorded %v", f.leaseErrs)
	}
	// Within the minute: the same answer, no lease.
	again := f.sys.Prepare(context.Background(), 7)
	if again.Code != dbmHostUnreadable || f.leases != 1 || !strings.Contains(again.Detail, "the next Open from") {
		t.Fatalf("%+v leases %d", again, f.leases)
	}
	// A minute later the lease is taken again, and a success clears it.
	later := time.Unix(1000, 0).Add(dbManagerRenderRetry)
	f.sys.now = func() time.Time { return later }
	f.sys.memTotal = func() (int, error) { return 2048, nil }
	if resp := f.sys.Prepare(context.Background(), 7); !resp.OK || f.leases != 2 || f.leaseErrs[1] != nil {
		t.Fatalf("%+v leases %d %v", resp, f.leases, f.leaseErrs)
	}
}

// TestDBManagerToolLockRefusesPrepareDuringRemoveAndRender: Prepare never
// waits for the tool lock; it answers what holds it.
func TestDBManagerToolLockRefusesPrepareDuringRemoveAndRender(t *testing.T) {
	f := newDBMFake(t, true, dbmMariaDB)
	dbmInstalled(t, f)
	for holder, want := range map[string]string{"remove": dbmRemoving, "render": dbmPreparing, "install": dbmInstalling} {
		dbManagerTool.Lock()
		dbManagerHolder.Store(holder)
		done := make(chan transport.DBManagerResponse)
		go func() { done <- f.sys.Prepare(context.Background(), 7) }()
		select {
		case resp := <-done:
			if resp.Code != want {
				t.Errorf("%s: %+v", holder, resp)
			}
		case <-time.After(5 * time.Second):
			t.Fatalf("%s: Prepare waited for the tool lock", holder)
		}
		dbManagerHolder.Store("")
		dbManagerTool.Unlock()
	}
	if len(f.called("start")) != 0 {
		t.Fatal("a socket was started while the lock was held")
	}
}

// TestDBManagerPrepareReadsAnInstanceThatIsNotRunning: the first Open of a
// subscription meets an instance that never ran, whose ControlGroup systemd
// prints empty; that is no finding (fix round 1, B blocking 1). A running
// instance and a failed one read the same way.
func TestDBManagerPrepareReadsAnInstanceThatIsNotRunning(t *testing.T) {
	for _, state := range []string{"", "active/running/success", "failed/failed/exit-code"} {
		f := newDBMFake(t, true, dbmMariaDB)
		dbmInstalled(t, f)
		if state != "" {
			f.states["celikpanel-dbmanager@7.service"] = state
		}
		resp := f.sys.Prepare(context.Background(), 7)
		// A failed instance is named (fix round 3, D2) and does not close Open.
		want := 0
		if strings.HasPrefix(state, "failed") {
			want = 1
		}
		if !resp.OK || len(resp.Findings) != want || (want == 1 && resp.Findings[0].Code != dbmUnitFailed) {
			t.Fatalf("%q: %+v", state, resp)
		}
	}
}

// TestDBManagerPrepareReturnsAFailedInstanceBeforeItsReset: what a failed
// instance left is in the answer, and only failed units are reset, before
// the sockets start (fix round 1, B9).
func TestDBManagerPrepareReturnsAFailedInstanceBeforeItsReset(t *testing.T) {
	f := newDBMFake(t, true, dbmMariaDB)
	dbmInstalled(t, f)
	f.states["celikpanel-dbmanager-http@7.socket"] = "failed/failed/service-start-limit-hit"
	f.states["celikpanel-dbmanager@7.service"] = "failed/failed/exit-code"
	f.restarts["celikpanel-dbmanager@7.service"] = "0"
	resp := f.sys.Prepare(context.Background(), 7)
	if !resp.OK || len(resp.Found) != 3 || resp.Found[0].Result != "service-start-limit-hit" || resp.Found[2].Result != "exit-code" || resp.Found[2].Restarts != "0" {
		t.Fatalf("%+v", resp)
	}
	order := strings.Join(append(f.called("reset-failed"), f.called("start")...), " | ")
	want := "reset-failed celikpanel-dbmanager-http@7.socket celikpanel-dbmanager@7.service | start celikpanel-dbmanager-http@7.socket celikpanel-dbmanager-control@7.socket"
	if order != want {
		t.Fatalf("%s", order)
	}
	var reset, start int
	for i, c := range f.calls {
		if strings.HasPrefix(c, "reset-failed") {
			reset = i
		}
		if strings.HasPrefix(c, "start") {
			start = i
		}
	}
	if reset > start {
		t.Fatal("reset-failed after start")
	}
	// Nothing failed: nothing is reset (systemd would answer "not loaded").
	g := newDBMFake(t, true, dbmMariaDB)
	dbmInstalled(t, g)
	if resp := g.sys.Prepare(context.Background(), 7); !resp.OK || len(g.called("reset-failed")) != 0 || len(g.called("start")) != 1 {
		t.Fatalf("%+v %q", resp, g.calls)
	}
}

func TestDBManagerPrepareChecksTheFormBeforeAnySystemctl(t *testing.T) {
	f := newDBMFake(t, true, dbmMariaDB)
	dbmInstalled(t, f)
	for _, sub := range []int64{0, -3, sitesandbox.DBManagerMaxSubscription + 1} {
		for name, resp := range map[string]transport.DBManagerResponse{
			"prepare": f.sys.Prepare(context.Background(), sub),
			"stop":    f.sys.Stop(context.Background(), sub),
			"state":   f.sys.State(context.Background(), sub),
		} {
			if sub == 0 && name == "state" {
				continue // State without a subscription reads the tool only
			}
			if resp.Code != dbmInvalidSubscription {
				t.Fatalf("%s %d: %+v", name, sub, resp)
			}
		}
	}
	for _, c := range f.calls {
		if strings.Contains(c, "@-3") || strings.Contains(c, "@0.") || strings.Contains(c, "@1000000000") {
			t.Fatalf("%q", c)
		}
	}
}

// TestDBManagerStaticAccountAndGroupAreRefused: a static account or group
// with the instance's name refuses Open; the running instance's dynamic
// account, which the files do not hold, does not.
func TestDBManagerStaticAccountAndGroupAreRefused(t *testing.T) {
	for _, c := range []struct{ file, line string }{
		{"passwd", "celikpanel-dbm-7:x:1500:1500::/:/usr/sbin/nologin\n"},
		{"group", "celikpanel-dbm-7:x:1500:\n"},
	} {
		f := newDBMFake(t, true, dbmMariaDB)
		dbmInstalled(t, f)
		path := filepath.Join(f.sys.etcDir, c.file)
		raw, _ := os.ReadFile(path)
		_ = os.WriteFile(path, append(raw, c.line...), 0o644)
		if resp := f.sys.Prepare(context.Background(), 7); resp.Code != dbmStaticAccount {
			t.Fatalf("%s: %+v", c.file, resp)
		}
		if resp := f.sys.Prepare(context.Background(), 70); !resp.OK {
			t.Fatalf("another subscription: %+v", resp)
		}
	}
}

// TestDBManagerPrepareRefusesAChangedOrMissingProgram: a changed program and
// a missing one have codes of their own (fix round 1, B8).
func TestDBManagerPrepareRefusesAChangedOrMissingProgram(t *testing.T) {
	f := newDBMFake(t, true, dbmMariaDB)
	dbmInstalled(t, f)
	_ = os.WriteFile(f.sys.program, []byte("another program"), 0o755)
	if resp := f.sys.Prepare(context.Background(), 7); resp.Code != dbmProgramChanged || resp.Kind != transport.DBManagerKindVerified {
		t.Fatalf("%+v", resp)
	}
	_ = os.Remove(f.sys.program)
	if resp := f.sys.Prepare(context.Background(), 7); resp.Code != dbmProgramMissing || resp.Kind != transport.DBManagerKindVerified {
		t.Fatalf("%+v", resp)
	}
	if len(f.called("start")) != 0 {
		t.Fatal("started a changed program")
	}
}

// TestDBManagerBreakingDropInClosesOpenWithoutAButton: a breaking drop-in is
// named and closes Open; the Agent never touches it.
func TestDBManagerBreakingDropInClosesOpenWithoutAButton(t *testing.T) {
	f := newDBMFake(t, true, dbmMariaDB)
	dbmInstalled(t, f)
	drop := filepath.Join(t.TempDir(), "users.conf")
	_ = os.WriteFile(drop, []byte("[Service]\nPrivateUsers=yes\n"), 0o644)
	f.dropIns["celikpanel-dbmanager@7.service"] = drop
	f.showEdit = func(unit, text string) string {
		if unit == "celikpanel-dbmanager@7.service" {
			return strings.Replace(text, "PrivateUsers=no", "PrivateUsers=yes", 1)
		}
		return text
	}
	resp := f.sys.Prepare(context.Background(), 7)
	if resp.OK || resp.Code != sitesandbox.DBMBreakingSetting || !strings.Contains(resp.Detail, drop) {
		t.Fatalf("%+v", resp)
	}
	if raw, _ := os.ReadFile(drop); string(raw) != "[Service]\nPrivateUsers=yes\n" {
		t.Fatal("the owner's drop-in was changed")
	}
	if len(f.called("start")) != 0 {
		t.Fatal("started with a breaking setting")
	}
	// A harmless drop-in is shown and Open works.
	_ = os.WriteFile(drop, []byte("[Service]\nNice=5\n"), 0o644)
	f.showEdit = nil
	resp = f.sys.Prepare(context.Background(), 7)
	if !resp.OK || len(resp.Findings) != 1 || resp.Findings[0].Code != sitesandbox.DBMOwnerSetting || resp.Findings[0].File != drop {
		t.Fatalf("%+v", resp)
	}
	// A drop-in that sets a key the reading does not compare but that
	// weakens the sandbox is "protection reduced" (fix round 1, A4).
	_ = os.WriteFile(drop, []byte("[Service]\nBindPaths=/var/lib/celikpanel\n"), 0o644)
	resp = f.sys.Prepare(context.Background(), 7)
	if !resp.OK || len(resp.Findings) != 1 || resp.Findings[0].Code != sitesandbox.DBMReducedByOwner || resp.Findings[0].Setting != "BindPaths" {
		t.Fatalf("%+v", resp)
	}
}

// TestDBManagerUnexplainedDifferenceIsCelikPanelsOwn: a difference no file of
// the owner's explains is never the owner's setting: DBM_UNITS_DIFFER, kind
// unknown; on a breaking property it closes Open and says whether systemd
// owes a reload (fix round 1, B1).
func TestDBManagerUnexplainedDifferenceIsCelikPanelsOwn(t *testing.T) {
	f := newDBMFake(t, true, dbmMariaDB)
	dbmInstalled(t, f)
	f.showEdit = func(unit, text string) string {
		return strings.Replace(text, "ProtectSystem=strict", "ProtectSystem=full", 1)
	}
	resp := f.sys.Prepare(context.Background(), 7)
	if !resp.OK || len(resp.Findings) != 1 || resp.Findings[0].Code != sitesandbox.DBMUnitsDiffer || resp.Findings[0].File != "" || resp.Findings[0].Blocking {
		t.Fatalf("%+v", resp)
	}
	f.needReload = true
	f.showEdit = func(unit, text string) string {
		return strings.Replace(text, "DynamicUser=yes", "DynamicUser=no", 1)
	}
	resp = f.sys.Prepare(context.Background(), 7)
	if resp.OK || resp.Code != sitesandbox.DBMUnitsDiffer || resp.Kind != transport.DBManagerKindUnknown ||
		!strings.Contains(resp.Detail, "NeedDaemonReload=yes") || strings.Contains(resp.Detail, "owner's setting") {
		t.Fatalf("%+v", resp)
	}
	if len(f.called("start")) != 1 {
		t.Fatalf("started with an unexplained breaking difference: %q", f.called("start"))
	}
}

// TestDBManagerProtectionFindings: where PostgreSQL gives the instances a
// network and the address rules are not proven, Prepare and State say so
// with a code of their own (fix round 1, A5).
func TestDBManagerProtectionFindings(t *testing.T) {
	for verdict, want := range map[string]string{
		sitesandbox.DBMProbeEnforced:    "",
		sitesandbox.DBMProbeNotEnforced: dbmReducedProtection,
		sitesandbox.DBMProbeUnknown:     dbmProtectionUnknown,
	} {
		f := newDBMFake(t, true, dbmBoth)
		f.sys.probe = func(context.Context) (string, string) { return verdict, "test" }
		dbmInstalled(t, f)
		for name, resp := range map[string]transport.DBManagerResponse{
			"prepare": f.sys.Prepare(context.Background(), 7),
			"state":   f.sys.State(context.Background(), 7),
		} {
			got := ""
			for _, finding := range resp.Findings {
				if finding.Code == dbmReducedProtection || finding.Code == dbmProtectionUnknown {
					got = finding.Code
				}
			}
			if !resp.OK || got != want {
				t.Fatalf("%s %s: %+v", verdict, name, resp)
			}
		}
	}
	// MariaDB only: a private network, nothing to say.
	f := newDBMFake(t, true, dbmMariaDB)
	dbmInstalled(t, f)
	if resp := f.sys.Prepare(context.Background(), 7); len(resp.Findings) != 0 {
		t.Fatalf("%+v", resp)
	}
}

// TestDBManagerInstancesCarryTheSMTPBlock (part D, 11 December 2026): where
// PostgreSQL gives the instances a network and the server holds the SMTP
// block, the block's files are put in place before the service template is
// written, the template carries the helper's two lines, and the read-back
// expects them; a failure to put the files in place writes no unit file.
// MariaDB alone (a private network) writes no line and needs no file.
func TestDBManagerInstancesCarryTheSMTPBlock(t *testing.T) {
	const pre = "ExecStartPre=+/usr/lib/celikpanel-sandbox/sandbox-helper egress-add --unit=celikpanel-dbmanager@%i.service\n"
	const post = "ExecStopPost=-+/usr/lib/celikpanel-sandbox/sandbox-helper egress-remove --unit=celikpanel-dbmanager@%i.service\n"
	template := func(f *dbmFake) string {
		raw, err := os.ReadFile(filepath.Join(f.sys.unitDir, sitesandbox.DBManagerServiceTemplate))
		if err != nil {
			t.Fatal(err)
		}
		return string(raw)
	}

	f := newDBMFake(t, true, dbmBoth)
	dbmInstalled(t, f)
	if text := template(f); !strings.Contains(text, pre) || !strings.Contains(text, post) || f.egressCalls != 1 {
		t.Fatalf("egress %d:\n%s", f.egressCalls, text)
	}
	for name, resp := range map[string]transport.DBManagerResponse{
		"prepare": f.sys.Prepare(context.Background(), 7),
		"state":   f.sys.State(context.Background(), 7),
	} {
		if !resp.OK || len(resp.Findings) != 0 {
			t.Fatalf("%s: %+v", name, resp)
		}
	}
	// The read-back compares the two lines: an instance that shows none,
	// with no file of the owner's to explain it, is CelikPanel's own state,
	// and it closes Open until the render has put the line back (fix round
	// 1 of part D, 1c): nothing is started, and the next Open renders first.
	f.showEdit = func(unit, text string) string {
		return dbmBlankProperty(text, "ExecStartPre")
	}
	starts := len(f.called("start"))
	resp := f.sys.Prepare(context.Background(), 7)
	if resp.OK || resp.Code != sitesandbox.DBMUnitsDiffer || resp.Kind != transport.DBManagerKindUnknown ||
		len(resp.Findings) != 1 || resp.Findings[0].Setting != "ExecStartPre" || !resp.Findings[0].Blocking ||
		!strings.Contains(resp.Detail, "lacks the SMTP block's line") || !strings.Contains(resp.Detail, "celikpanel-dbmanager@7.service") ||
		!strings.Contains(resp.Detail, "the next Open renders the tool's files again first") {
		t.Fatalf("%+v", resp)
	}
	if len(f.called("start")) != starts || dbManagerRendered.Load() {
		t.Fatalf("started, or no render owed: %q", f.called("start"))
	}
	f.showEdit = nil
	leases := f.leases
	if resp := f.sys.Prepare(context.Background(), 7); !resp.OK || f.leases != leases+1 {
		t.Fatalf("the next Open did not render first: %+v leases %d", resp, f.leases)
	}

	g := newDBMFake(t, true, dbmMariaDB)
	dbmInstalled(t, g)
	if text := template(g); strings.Contains(text, "sandbox-helper") || g.egressCalls != 0 {
		t.Fatalf("MariaDB only: egress %d:\n%s", g.egressCalls, text)
	}

	h := newDBMFake(t, true, dbmBoth)
	h.egressErr = errors.New("nft: no such file")
	resp = h.sys.Install(context.Background())
	if resp.OK || resp.Code != dbmWriteFailed || !strings.Contains(resp.Detail, "no unit file was written") || !strings.Contains(resp.Detail, "nft: no such file") {
		t.Fatalf("%+v", resp)
	}
	if entries, _ := os.ReadDir(h.sys.unitDir); len(entries) != 0 {
		t.Fatal("a unit file was written without the SMTP block's files")
	}
	h.egressErr = nil
	if resp := h.sys.Install(context.Background()); !resp.OK || h.egressCalls != 2 {
		t.Fatalf("the same operation completes it: %+v", resp)
	}
}

// dbmBlankProperty prints a property of a show's text empty.
func dbmBlankProperty(text, property string) string {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		if strings.HasPrefix(line, property+"=") {
			lines[i] = property + "="
		}
	}
	return strings.Join(lines, "\n")
}

// TestDBManagerOwnerRemovingTheSMTPBlockIsReducedProtection: a drop-in of
// the owner's that resets ExecStartPre= takes the instance out of the SMTP
// block; that is "protection reduced by your settings in {file}", named once,
// and Open stays open (§D.6's rule, part D).
func TestDBManagerOwnerRemovingTheSMTPBlockIsReducedProtection(t *testing.T) {
	f := newDBMFake(t, true, dbmBoth)
	dbmInstalled(t, f)
	drop := filepath.Join(t.TempDir(), "mail.conf")
	_ = os.WriteFile(drop, []byte("[Service]\nExecStartPre=\n"), 0o644)
	f.dropIns["celikpanel-dbmanager@7.service"] = drop
	f.showEdit = func(unit, text string) string {
		if unit == "celikpanel-dbmanager@7.service" {
			return dbmBlankProperty(text, "ExecStartPre")
		}
		return text
	}
	resp := f.sys.Prepare(context.Background(), 7)
	if !resp.OK || len(resp.Findings) != 1 || resp.Findings[0].Code != sitesandbox.DBMReducedByOwner ||
		resp.Findings[0].Setting != "ExecStartPre" || resp.Findings[0].File != drop || resp.Findings[0].Blocking {
		t.Fatalf("%+v", resp)
	}
	if len(f.called("start")) != 1 {
		t.Fatalf("Open was closed: %q", f.called("start"))
	}
	if raw, _ := os.ReadFile(drop); string(raw) != "[Service]\nExecStartPre=\n" {
		t.Fatal("the owner's drop-in was changed")
	}
}

// dbmBothListed is MariaDB and one PostgreSQL cluster, both listed.
var dbmBothListed = dbManagerEngines{MariaDB: true, PostgreSQL: true, List: []transport.DBManagerEngine{
	{Engine: "mariadb", Socket: "/run/mysqld/mysqld.sock"},
	{Engine: "postgresql", Version: "17", Cluster: "main", Port: 5432, Online: true},
}}

// dbmClosed is each engine's Closed code, "engine=code" in order.
func dbmClosed(list []transport.DBManagerEngine) string {
	var out []string
	for _, e := range list {
		out = append(out, e.Engine+"="+e.Closed)
	}
	return strings.Join(out, " ")
}

// TestDBManagerServerWithoutTheSMTPBlock (fix round 1 of part D, the
// planner's decision of 11 December 2026): where PostgreSQL is present and
// this server verifiably cannot hold the SMTP block, the instances get no
// network (the MariaDB-only form: PrivateNetwork=yes, no helper line, no
// block file), so no instance with a network can start; Prepare and State
// close Open for PostgreSQL databases (the engine's Closed,
// DBM_NO_MAIL_BLOCK, an unmet prerequisite) and say why, who acts and how it
// resumes; MariaDB databases open; the mail-port warning
// DBM_REDUCED_PROTECTION of the first build of part D is gone.
func TestDBManagerServerWithoutTheSMTPBlock(t *testing.T) {
	for _, caps := range []sitesandbox.Caps{
		{SystemdVersion: 257, BPFFramework: true, CgroupV2: true},
		{SystemdVersion: 257, BPFFramework: true, NFTSocketCgroup: true},
	} {
		f := newDBMFake(t, true, dbmBothListed)
		f.sys.caps = func(context.Context) sitesandbox.Caps { return caps }
		dbmInstalled(t, f)
		raw, _ := os.ReadFile(filepath.Join(f.sys.unitDir, sitesandbox.DBManagerServiceTemplate))
		if strings.Contains(string(raw), "sandbox-helper") || !strings.Contains(string(raw), "PrivateNetwork=yes") || f.egressCalls != 0 {
			t.Fatalf("%+v: egress %d:\n%s", caps, f.egressCalls, raw)
		}
		for name, resp := range map[string]transport.DBManagerResponse{
			"prepare": f.sys.Prepare(context.Background(), 7),
			"state":   f.sys.State(context.Background(), 7),
		} {
			if !resp.OK || dbmClosed(resp.Engines) != "mariadb= postgresql="+dbmNoMailBlock || len(resp.Findings) != 1 {
				t.Fatalf("%+v %s: %+v", caps, name, resp)
			}
			mail := resp.Findings[0]
			if mail.Code != dbmNoMailBlock || mail.Blocking || dbmKind(mail.Code) != transport.DBManagerKindPrerequisite ||
				!strings.Contains(mail.Got, "not opened for PostgreSQL databases") || !strings.Contains(mail.Got, "MariaDB databases open as before") ||
				!strings.Contains(mail.Want, "server's administrator") || !strings.Contains(mail.Want, "the next Open") {
				t.Fatalf("%+v %s: %+v", caps, name, mail)
			}
		}
		if len(f.called("start")) != 1 {
			t.Fatalf("MariaDB databases did not open: %q", f.called("start"))
		}
		g := newDBMFake(t, true, dbmMariaDB)
		g.sys.caps = f.sys.caps
		dbmInstalled(t, g)
		if resp := g.sys.Prepare(context.Background(), 7); !resp.OK || len(resp.Findings) != 0 || dbmClosed(resp.Engines) != "mariadb=" {
			t.Fatalf("%+v MariaDB only: %+v", caps, resp)
		}
	}
}

// TestDBManagerBlockReturnsByItself (1b): cannot, then holds: the next
// Prepare reads the answer anew, renders again (the template gets the lines
// and the network, the instances' stop is owed and done) and opens
// PostgreSQL databases, without anyone pressing anything. While the answer
// stays "cannot" no Prepare renders again.
func TestDBManagerBlockReturnsByItself(t *testing.T) {
	f := newDBMFake(t, true, dbmBothListed)
	cannot := sitesandbox.Caps{SystemdVersion: 257, BPFFramework: true, CgroupV2: true}
	holds := sitesandbox.Caps{SystemdVersion: 257, BPFFramework: true, CgroupV2: true, NFTSocketCgroup: true}
	current := cannot
	f.sys.caps = func(context.Context) sitesandbox.Caps { return cannot }
	fresh := 0
	f.sys.capsFresh = func(context.Context) sitesandbox.Caps { fresh++; return current }
	dbmInstalled(t, f)
	leases := f.leases
	if resp := f.sys.Prepare(context.Background(), 7); !resp.OK || f.leases != leases || dbmClosed(resp.Engines) != "mariadb= postgresql="+dbmNoMailBlock {
		t.Fatalf("still cannot: %+v leases %d", resp, f.leases)
	}
	f.states["celikpanel-dbmanager@7.service"] = "active/running/success"
	current = holds
	f.sys.caps = func(context.Context) sitesandbox.Caps { return holds }
	resp := f.sys.Prepare(context.Background(), 7)
	if !resp.OK || f.leases != leases+1 || dbmClosed(resp.Engines) != "mariadb= postgresql=" || len(resp.Findings) != 0 {
		t.Fatalf("holds again: %+v leases %d", resp, f.leases)
	}
	raw, _ := os.ReadFile(filepath.Join(f.sys.unitDir, sitesandbox.DBManagerServiceTemplate))
	if !strings.Contains(string(raw), "egress-add") || strings.Contains(string(raw), "PrivateNetwork=yes") || f.egressCalls != 1 {
		t.Fatalf("the render did not put the block back:\n%s", raw)
	}
	if active, _, _ := f.state("celikpanel-dbmanager@7.service"); active != "inactive" || f.record().Pending.Any() {
		t.Fatalf("the instance from the earlier template was not stopped: %s %+v", active, f.record().Pending)
	}
	if fresh == 0 {
		t.Fatal("the answer was not read anew")
	}
}

// TestDBManagerFailedCheckDoesNotTakeTheBlockAway (1a): on a server that
// held the block, a check that fails (no answer, or "cannot" while the block
// shows: its table is loaded, or the sealed template carries the lines)
// refuses the render with an unknown result: nothing is written, the
// template keeps its lines, and the words do not say "cannot hold" as a fact.
func TestDBManagerFailedCheckDoesNotTakeTheBlockAway(t *testing.T) {
	cases := []struct {
		name  string
		caps  sitesandbox.Caps
		table bool
		want  string
	}{
		{"no answer", sitesandbox.Caps{SystemdVersion: 257, BPFFramework: true, CgroupV2: true, NFTCheckUnanswered: "signal: killed"}, false, "gave no answer"},
		{"cannot, template carries the lines", sitesandbox.Caps{SystemdVersion: 257, BPFFramework: true, CgroupV2: true}, false, "still carries the block's lines"},
		{"cannot, table loaded", sitesandbox.Caps{SystemdVersion: 257, BPFFramework: true, CgroupV2: true}, true, "is loaded"},
	}
	for _, c := range cases {
		f := newDBMFake(t, true, dbmBothListed)
		dbmInstalled(t, f)
		path := filepath.Join(f.sys.unitDir, sitesandbox.DBManagerServiceTemplate)
		before, _ := os.ReadFile(path)
		record, _ := os.ReadFile(f.sys.recordPath)
		f.sys.caps = func(context.Context) sitesandbox.Caps { return c.caps }
		f.sys.capsFresh = f.sys.caps
		f.sys.tableLoaded = func(context.Context) bool { return c.table }
		probes := 0
		f.sys.probe = func(context.Context) (string, string) { probes++; return sitesandbox.DBMProbeEnforced, "test" }
		dbManagerRendered.Store(false) // an Agent start
		dbManagerLastRender.Store(nil)
		resp := f.sys.Prepare(context.Background(), 7)
		if resp.OK || resp.Code != dbmHostUnreadable || resp.Kind != transport.DBManagerKindUnknown ||
			!strings.Contains(resp.Detail, "could not be found out") || !strings.Contains(resp.Detail, c.want) ||
			!strings.Contains(resp.Detail, "server's administrator") || !strings.Contains(resp.Detail, "the next Open tries again by itself") ||
			strings.Contains(resp.Detail, "this server cannot hold the SMTP block") {
			t.Fatalf("%s: %+v", c.name, resp)
		}
		after, _ := os.ReadFile(path)
		recordAfter, _ := os.ReadFile(f.sys.recordPath)
		if string(after) != string(before) || string(recordAfter) != string(record) || probes != 0 || len(f.called("start")) != 0 || len(f.called("stop")) != 0 {
			t.Fatalf("%s: something was written or started", c.name)
		}
	}
	// A fresh server without the block, where nothing shows it, is a
	// verified "cannot": written without a network.
	f := newDBMFake(t, true, dbmBothListed)
	f.sys.caps = func(context.Context) sitesandbox.Caps {
		return sitesandbox.Caps{SystemdVersion: 257, BPFFramework: true, CgroupV2: true}
	}
	f.sys.tableLoaded = func(context.Context) bool { return false }
	dbmInstalled(t, f)
	if last := dbManagerLastRender.Load(); last == nil || !last.NoBlock {
		t.Fatalf("%+v", last)
	}
	// An unknown answer at the first turning on writes nothing.
	g := newDBMFake(t, true, dbmBothListed)
	g.sys.caps = func(context.Context) sitesandbox.Caps {
		return sitesandbox.Caps{SystemdVersion: 257, BPFFramework: true, CgroupV2: true, NFTCheckUnanswered: "context deadline exceeded"}
	}
	if resp := g.sys.Install(context.Background()); resp.OK || resp.Code != dbmHostUnreadable {
		t.Fatalf("%+v", resp)
	}
	if entries, _ := os.ReadDir(g.sys.unitDir); len(entries) != 0 {
		t.Fatal("a unit file was written on an unknown answer")
	}
}

// TestDBManagerOwnersGuardIsNamed (review A minor 1): where the instances
// carry the block's lines and the block's guard is a file of the server
// owner's without the tool's part, Prepare and State name it as reduced
// protection with what is not covered and the way back; Open is not closed.
func TestDBManagerOwnersGuardIsNamed(t *testing.T) {
	f := newDBMFake(t, true, dbmBoth)
	const guard = "/usr/lib/celikpanel-sandbox/egress-guard.sh"
	f.sys.keptGuard = func() (string, string) { return guard, guard + ".celikpanel-new" }
	dbmInstalled(t, f)
	for name, resp := range map[string]transport.DBManagerResponse{
		"prepare": f.sys.Prepare(context.Background(), 7),
		"state":   f.sys.State(context.Background(), 7),
	} {
		if !resp.OK || len(resp.Findings) != 1 {
			t.Fatalf("%s: %+v", name, resp)
		}
		g := resp.Findings[0]
		if g.Code != sitesandbox.DBMReducedByOwner || g.File != guard || g.Blocking ||
			!strings.Contains(g.Got, "put back into the block only at its next start") || !strings.Contains(g.Want, "the way back") ||
			!strings.Contains(g.Want, guard+".celikpanel-new") {
			t.Fatalf("%s: %+v", name, g)
		}
	}
	if len(f.called("start")) != 1 {
		t.Fatalf("Open was closed: %q", f.called("start"))
	}
	// MariaDB only: no lines, nothing to name.
	g := newDBMFake(t, true, dbmMariaDB)
	g.sys.keptGuard = f.sys.keptGuard
	dbmInstalled(t, g)
	if resp := g.sys.Prepare(context.Background(), 7); !resp.OK || len(resp.Findings) != 0 {
		t.Fatalf("MariaDB only: %+v", resp)
	}
}

// TestDBManagerHelperCopyMustBeThisAgents (review A minor 2): before a
// template with the lines is written, the copy at the helper's path must be
// this Agent's; a kept or unknown copy, or a ledger that cannot be read,
// refuses with words that name the file and the administrator's step, and no
// unit file is written.
func TestDBManagerHelperCopyMustBeThisAgents(t *testing.T) {
	dir := t.TempDir()
	oldLedger := sandboxLedgerPath
	sandboxLedgerPath = filepath.Join(dir, "native-files.json")
	t.Cleanup(func() { sandboxLedgerPath = oldLedger })
	helper := filepath.Join(dir, "sandbox-helper")
	_ = os.WriteFile(helper, []byte("this agent"), 0o755)
	self := sha256HexOf([]byte("this agent"))
	if err := dbManagerHelperIsOurs(helper, self); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(helper, []byte("the owner's helper"), 0o755)
	err := dbManagerHelperIsOurs(helper, self)
	var step *dbmAdminStep
	if !errors.As(err, &step) || !strings.Contains(err.Error(), helper) || !strings.Contains(err.Error(), "administrator moves it aside") {
		t.Fatalf("%v", err)
	}
	_ = os.WriteFile(helper, []byte("this agent"), 0o755)
	_ = os.WriteFile(sandboxLedgerPath, []byte("{not json"), 0o600)
	if err := dbManagerHelperIsOurs(helper, self); !errors.As(err, &step) || !strings.Contains(err.Error(), sandboxLedgerPath) {
		t.Fatalf("an unreadable ledger: %v", err)
	}
	if raw, _ := os.ReadFile(helper); string(raw) != "this agent" {
		t.Fatal("the helper was changed")
	}
	// The write refuses in the write-failed form, naming who acts, and
	// writes no unit file; "the same operation completes it" is not said.
	f := newDBMFake(t, true, dbmBoth)
	f.egressErr = &dbmAdminStep{text: helper + " is not this release's copy of the sandbox helper; the server's administrator moves it aside"}
	resp := f.sys.Install(context.Background())
	if resp.OK || resp.Code != dbmWriteFailed || !strings.Contains(resp.Detail, helper) || strings.Contains(resp.Detail, "the same operation completes it") {
		t.Fatalf("%+v", resp)
	}
	if entries, _ := os.ReadDir(f.sys.unitDir); len(entries) != 0 {
		t.Fatal("a unit file was written over a helper that is not this Agent's")
	}
}

// TestDBManagerStopVerdictTable is §B2's table (fix round 1): what a stop did
// to one unit, from the unit as found and as it is now.
func TestDBManagerStopVerdictTable(t *testing.T) {
	u := func(unit, state, cgroup string) *dbmUnitRead {
		p := strings.Split(state, "/")
		load := "loaded"
		if len(p) == 4 {
			load = p[3]
		}
		return &dbmUnitRead{DBManagerUnit: transport.DBManagerUnit{Unit: unit, LoadState: load, ActiveState: p[0], SubState: p[1], Result: p[2]}, ControlGroup: cgroup}
	}
	const svc, sock = "celikpanel-dbmanager@7.service", "celikpanel-dbmanager-http@7.socket"
	cases := []struct {
		name          string
		before, after *dbmUnitRead
		verdict, note string
	}{
		{"unreadable", u(svc, "active/running/success", "/x"), nil, dbmStopUnread, "could not be read"},
		{"not loaded", u(svc, "inactive/dead/success/not-found", ""), u(svc, "inactive/dead/success/not-found", ""), dbmStopped, "not loaded: nothing to stop"},
		// Fix round 3, lab defect 1: the words follow what this call found.
		{"not loaded, found running", u(svc, "active/running/success/not-found", "/x"), u(svc, "inactive/dead/success/not-found", ""), dbmStopped, "was running, stopped; its unit file is gone"},
		{"not loaded, found with a process left", u(svc, "inactive/dead/success/not-found", "/x"), u(svc, "inactive/dead/success/not-found", ""), dbmStopped, "a process was left in /x, stopped"},
		{"not loaded, found unread", nil, u(svc, "inactive/dead/success/not-found", ""), dbmStopped, "its state before the stop could not be read"},
		{"stopped clean", u(svc, "active/running/success", "/x"), u(svc, "inactive/dead/success", ""), dbmStopped, ""},
		{"our signal", u(svc, "active/running/success", "/x"), u(svc, "failed/failed/signal", ""), dbmStopped, "ended by this stop's signal"},
		{"a signal before we came", u(svc, "failed/failed/signal", ""), u(svc, "failed/failed/signal", ""), dbmStopped, "found failed before this stop (result signal)"},
		{"crashed before", u(svc, "failed/failed/exit-code", ""), u(svc, "failed/failed/exit-code", ""), dbmStopped, "result exit-code"},
		{"oom before", u(svc, "failed/failed/oom-kill", ""), u(svc, "failed/failed/oom-kill", ""), dbmStopped, "result oom-kill"},
		{"start limit before", u(sock, "failed/failed/service-start-limit-hit", ""), u(sock, "failed/failed/service-start-limit-hit", ""), dbmStopped, "service-start-limit-hit"},
		{"socket ended by signal", u(sock, "active/listening/success", ""), u(sock, "failed/failed/signal", ""), dbmStopped, "ended during this stop with result signal"},
		{"ended during our stop", u(svc, "active/running/success", "/x"), u(svc, "failed/failed/timeout", ""), dbmStopped, "ended during this stop with result timeout"},
		{"failed, before unread", nil, u(svc, "failed/failed/signal", ""), dbmStopped, "failed with result signal"},
		{"still running", u(svc, "active/running/success", "/x"), u(svc, "active/running/success", "/x"), dbmNotStopped, "still active"},
		{"deactivating", u(svc, "active/running/success", "/x"), u(svc, "deactivating/stop-sigterm/success", "/x"), dbmNotStopped, "still deactivating"},
		{"process left", u(svc, "active/running/success", "/x"), u(svc, "inactive/dead/success", "/x"), dbmNotStopped, "a process is left"},
		// Fix round 2, SHOULD FIX 1: a unit whose file is gone is judged by
		// its state first.
		{"file gone, still running", u(svc, "active/running/success/not-found", "/x"), u(svc, "active/running/success/not-found", "/x"), dbmNotStopped, "still active; its unit file is gone"},
		{"file gone, process left", u(svc, "active/running/success/not-found", "/x"), u(svc, "failed/failed/signal/not-found", "/x"), dbmNotStopped, "a process is left"},
		{"file gone, failed, nothing left", nil, u(svc, "failed/failed/exit-code/not-found", ""), dbmStopped, "failed with result exit-code"},
		{"refreshing", u(svc, "active/running/success", "/x"), u(svc, "refreshing/running/success", "/x"), dbmNotStopped, "still refreshing"},
	}
	for _, c := range cases {
		verdict, note := dbManagerStopVerdict(c.before, c.after)
		if verdict != c.verdict || c.note != "" && !strings.Contains(note, c.note) || c.note == "" && note != "" {
			t.Errorf("%s: %s %q", c.name, verdict, note)
		}
	}
}

// TestDBManagerStopReadsWhatItFound: a unit that is not running is stopped
// for Stop, StopInstances and Remove, whatever its last result; its result
// is in the answer before reset-failed; a signal is ours only after our
// stop (fix round 1, B2).
func TestDBManagerStopReadsWhatItFound(t *testing.T) {
	const svc = "celikpanel-dbmanager@7.service"
	// Crashed, killed by memory and killed by someone else before the stop.
	for _, result := range []string{"exit-code", "oom-kill", "signal"} {
		f := newDBMFake(t, true, dbmMariaDB)
		dbmInstalled(t, f)
		f.states[svc] = "failed/failed/" + result
		resp := f.sys.Stop(context.Background(), 7)
		if !resp.OK || len(resp.Found) != 3 || resp.Found[2].Result != result {
			t.Fatalf("%s: %+v", result, resp)
		}
		if !strings.Contains(resp.Units[2].Note, "found failed before this stop") {
			t.Fatalf("%s: %+v", result, resp.Units)
		}
		resets := f.called("reset-failed")
		if len(resets) != 1 || resets[0] != "reset-failed "+svc {
			t.Fatalf("%s: %q", result, resets)
		}
		f.states[svc] = "failed/failed/" + result
		if resp := f.sys.StopInstances(context.Background()); !resp.OK || resp.Found[0].Result != result {
			t.Fatalf("stop instances %s: %+v", result, resp)
		}
		f.states[svc] = "failed/failed/" + result
		if resp := f.sys.Remove(context.Background()); !resp.OK {
			t.Fatalf("remove %s: %+v", result, resp)
		}
	}
	// Running, and our stop ends it with a signal (PrivatePIDs=yes on 257).
	f := newDBMFake(t, true, dbmMariaDB)
	dbmInstalled(t, f)
	f.states[svc] = "active/running/success"
	f.stopTo[svc] = "failed/failed/signal"
	resp := f.sys.Stop(context.Background(), 7)
	if !resp.OK || resp.Units[2].Note != "ended by this stop's signal" {
		t.Fatalf("%+v", resp)
	}
}

// TestDBManagerStopFailuresSayWhatIsKnown: a unit left running is a verified
// failure; a state that could not be read is unknown, never a failure and
// never a success (fix round 1, B2, B8).
func TestDBManagerStopFailuresSayWhatIsKnown(t *testing.T) {
	const svc = "celikpanel-dbmanager@7.service"
	f := newDBMFake(t, true, dbmMariaDB)
	dbmInstalled(t, f)
	f.states[svc] = "active/running/success"
	f.stopTo[svc] = "active/running/success"
	if resp := f.sys.Stop(context.Background(), 7); resp.OK || resp.Code != dbmStopFailed || resp.Kind != transport.DBManagerKindVerified {
		t.Fatalf("%+v", resp)
	}
	f.stopTo[svc] = "inactive/dead/success"
	f.leftover[svc] = true
	if resp := f.sys.StopInstances(context.Background()); resp.OK || resp.Code != dbmStopFailed || !strings.Contains(resp.Detail, "a process is left") {
		t.Fatalf("%+v", resp)
	}
	f.leftover[svc] = false
	f.states[svc] = "active/running/success"
	f.fail["show"] = errors.New("Failed to connect to bus")
	for name, resp := range map[string]transport.DBManagerResponse{
		"stop":           f.sys.Stop(context.Background(), 7),
		"stop instances": f.sys.StopInstances(context.Background()),
	} {
		if resp.OK || resp.Code != dbmStopUnknown || resp.Kind != transport.DBManagerKindUnknown {
			t.Fatalf("%s: %+v", name, resp)
		}
	}
	delete(f.fail, "show")
	f.fail["list-units"] = errors.New("Failed to connect to bus")
	if resp := f.sys.Remove(context.Background()); resp.OK || resp.Code != dbmStopUnknown {
		t.Fatalf("%+v", resp)
	}
	if entries, _ := os.ReadDir(f.sys.unitDir); len(entries) != 4 {
		t.Fatal("Remove removed files although the stop was not confirmed")
	}
}

// TestDBManagerStopLeavesNoSocket: the real stop names the units that are
// loaded and is confirmed only when the socket files are gone; with the
// templates gone nothing is loaded and nothing is stopped.
func TestDBManagerStopLeavesNoSocket(t *testing.T) {
	f := newDBMFake(t, true, dbmMariaDB)
	dbmInstalled(t, f)
	for _, which := range []string{"http", "control"} {
		_ = os.WriteFile(f.sys.socketFile(which, 7), nil, 0o600)
	}
	f.onStop = func([]string) {}
	if resp := f.sys.Stop(context.Background(), 7); resp.OK || resp.Code != dbmStopFailed {
		t.Fatalf("a socket file left must not read as stopped: %+v", resp)
	}
	f.onStop = func([]string) {
		for _, which := range []string{"http", "control"} {
			_ = os.Remove(f.sys.socketFile(which, 7))
		}
	}
	if resp := f.sys.Stop(context.Background(), 7); !resp.OK {
		t.Fatalf("%+v", resp)
	}
	if got := f.called("stop"); got[len(got)-1] != "stop celikpanel-dbmanager-http@7.socket celikpanel-dbmanager-control@7.socket celikpanel-dbmanager@7.service" {
		t.Fatalf("%q", got)
	}
	// After Remove the templates are gone: systemd would answer "not
	// loaded" (status 5); the Agent reads that as nothing to stop.
	if resp := f.sys.Remove(context.Background()); !resp.OK {
		t.Fatalf("%+v", resp)
	}
	f.calls = nil
	if resp := f.sys.Stop(context.Background(), 7); !resp.OK || !strings.Contains(resp.Detail, "nothing to stop") || len(f.called("stop")) != 0 {
		t.Fatalf("%+v %q", resp, f.calls)
	}
}

// TestDBManagerServiceStopLeavesSockets: the panel's start stops every
// instance and names no socket.
func TestDBManagerServiceStopLeavesSockets(t *testing.T) {
	f := newDBMFake(t, true, dbmMariaDB)
	dbmInstalled(t, f)
	f.states["celikpanel-dbmanager@7.service"] = "active/running/success"
	f.states["celikpanel-dbmanager-http@7.socket"] = "active/listening/success"
	if resp := f.sys.StopInstances(context.Background()); !resp.OK {
		t.Fatalf("%+v", resp)
	}
	for _, c := range f.calls {
		if strings.Contains(c, ".socket") {
			t.Fatalf("a socket was named: %q", c)
		}
	}
	if got := f.called("stop"); len(got) != 1 || got[0] != "stop celikpanel-dbmanager@*.service" {
		t.Fatalf("%q", got)
	}
	if f.states["celikpanel-dbmanager-http@7.socket"] != "active/listening/success" {
		t.Fatal("the socket was stopped")
	}
}

// TestDBManagerRenderFollowsTheEngines: PostgreSQL installed after the tool
// changes the service template (address families, probe) and stops the
// running instances; the sockets are not touched.
func TestDBManagerRenderFollowsTheEngines(t *testing.T) {
	f := newDBMFake(t, true, dbmMariaDB)
	dbmInstalled(t, f)
	service := filepath.Join(f.sys.unitDir, sitesandbox.DBManagerServiceTemplate)
	if raw, _ := os.ReadFile(service); !strings.Contains(string(raw), "PrivateNetwork=yes") {
		t.Fatal("MariaDB only: a private network")
	}
	f.states["celikpanel-dbmanager@7.service"] = "active/running/success"
	f.states["celikpanel-dbmanager-http@7.socket"] = "active/listening/success"
	f.sys.engines = func(context.Context) dbManagerEngines { return dbmBoth }
	if note := f.sys.renderAfterEngine(context.Background(), "postgresql"); note != "" {
		t.Fatal(note)
	}
	raw, _ := os.ReadFile(service)
	if strings.Contains(string(raw), "PrivateNetwork=yes") || !strings.Contains(string(raw), "IPAddressAllow=localhost") ||
		!strings.Contains(string(raw), "RestrictAddressFamilies=AF_INET AF_INET6 AF_UNIX") {
		t.Fatalf("%s", raw)
	}
	if got := strings.Join(f.called("stop"), "|"); got != "stop celikpanel-dbmanager@*.service" {
		t.Fatalf("%q", got)
	}
	if f.states["celikpanel-dbmanager-http@7.socket"] != "active/listening/success" {
		t.Fatal("a socket was stopped for a service template change")
	}
	record := f.record()
	if !record.AddressRules() || record.Pending.Any() {
		t.Fatalf("%+v", record)
	}
	// Not installed: an engine's operation renders nothing.
	g := newDBMFake(t, true, dbmMariaDB)
	if note := g.sys.renderAfterEngine(context.Background(), "postgresql"); note != "" || len(g.calls) != 0 {
		t.Fatal("rendered without the tool")
	}
}

// TestDBManagerReloadAndStopsSurviveARetry: a daemon-reload that failed, and
// a stop that failed, after the files were written are done by the next
// call although no file changes then; no path answers OK having skipped
// them (fix round 1, B3).
func TestDBManagerReloadAndStopsSurviveARetry(t *testing.T) {
	const svc = "celikpanel-dbmanager@7.service"
	f := newDBMFake(t, true, dbmMariaDB)
	dbmInstalled(t, f)
	f.states[svc] = "active/running/success"
	f.sys.engines = func(context.Context) dbManagerEngines { return dbmBoth }
	f.fail["daemon-reload"] = errors.New("exit status 1")
	note := f.sys.renderAfterEngine(context.Background(), "postgresql")
	if !strings.Contains(note, dbmReloadFailed) || !strings.Contains(note, "the next Open of the tool renders them again") {
		t.Fatalf("%q", note)
	}
	if p := f.record().Pending; !p.Reload || !p.StopInstances || dbManagerRendered.Load() {
		t.Fatalf("%+v rendered %v", p, dbManagerRendered.Load())
	}
	if f.states[svc] != "active/running/success" {
		t.Fatal("stopped before the reload")
	}
	// The retry finds every file unchanged, and still reloads and stops.
	delete(f.fail, "daemon-reload")
	f.stopTo[svc] = "active/running/success" // the stop fails this time
	f.calls = nil
	resp := f.sys.Render(context.Background(), true)
	if resp.OK || resp.Code != dbmStopFailed || len(f.called("daemon-reload")) != 1 {
		t.Fatalf("%+v %q", resp, f.calls)
	}
	for _, file := range resp.Files {
		if file.Outcome == "written" {
			t.Fatalf("the retry wrote %s", file.Path)
		}
	}
	if p := f.record().Pending; !p.StopInstances {
		t.Fatalf("the stop is no longer owed: %+v", p)
	}
	// An Open while work is owed renders first, although a Render ran since
	// the Agent's start.
	dbManagerRendered.Store(true)
	delete(f.stopTo, svc)
	leases := f.leases
	if resp := f.sys.Prepare(context.Background(), 7); !resp.OK || f.leases != leases+1 {
		t.Fatalf("%+v leases %d", resp, f.leases)
	}
	if p := f.record().Pending; p.Any() || f.states[svc] == "active/running/success" {
		t.Fatalf("%+v %s", p, f.states[svc])
	}
}

// TestDBManagerFailedRenderNotesAreTrue: a Render that failed after an
// engine change leaves the next Open to render, and the note says so; a
// build without the program says the units were left as they are (fix
// round 1, B4).
func TestDBManagerFailedRenderNotesAreTrue(t *testing.T) {
	f := newDBMFake(t, true, dbmMariaDB)
	dbmInstalled(t, f)
	dbManagerRendered.Store(true)
	f.sys.memTotal = func() (int, error) { return 0, errors.New("no meminfo") }
	if note := f.sys.renderAfterEngine(context.Background(), "postgresql"); !strings.Contains(note, dbmHostUnreadable) || dbManagerRendered.Load() {
		t.Fatalf("%q %v", note, dbManagerRendered.Load())
	}
	f.sys.memTotal = func() (int, error) { return 2048, nil }
	leases := f.leases
	if resp := f.sys.Prepare(context.Background(), 7); !resp.OK || f.leases != leases+1 {
		t.Fatalf("the next Open did not render: %+v", resp)
	}
	g := newDBMFake(t, false, dbmMariaDB)
	if err := os.WriteFile(g.sys.recordPath, []byte(`{"format":1,"seals":[{"path":"`+filepath.Join(g.sys.unitDir, sitesandbox.DBManagerSlice)+`","sha256":"x"}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if note := g.sys.renderAfterEngine(context.Background(), "mariadb"); note != "the database tool's units were left as they are: this build of CelikPanel carries no database tool program" {
		t.Fatalf("%q", note)
	}
	// An unreadable record is said, not skipped.
	if err := os.WriteFile(g.sys.recordPath, []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if note := g.sys.renderAfterEngine(context.Background(), "mariadb"); !strings.Contains(note, "were not rendered") || !strings.Contains(note, "could not be read") {
		t.Fatalf("%q", note)
	}
}

// TestDBManagerInstalledMeansEveryFilePresentAndSealed: seals with a file
// absent (a crash between the seals and the files, or a file the owner
// deleted) read as partly installed, which Prepare refuses, Install
// completes and Remove clears (fix round 1, B6).
func TestDBManagerInstalledMeansEveryFilePresentAndSealed(t *testing.T) {
	f := newDBMFake(t, true, dbmMariaDB)
	// A crash after the seals, before any file.
	if _, err := updateDBManagerRecord(f.sys.recordPath, func(r *sitesandbox.DBManagerRecord) bool {
		for _, file := range f.sys.fileNames() {
			r.AddSeal(file.Path, "0000", "N", "t")
		}
		return true
	}); err != nil {
		t.Fatal(err)
	}
	if resp := f.sys.Prepare(context.Background(), 7); resp.Code != dbmPartlyInstalled || resp.Kind != transport.DBManagerKindPrerequisite {
		t.Fatalf("%+v", resp)
	}
	if resp := f.sys.State(context.Background(), 0); resp.Code != dbmPartlyInstalled {
		t.Fatalf("%+v", resp)
	}
	if resp := f.sys.Install(context.Background()); !resp.OK {
		t.Fatalf("%+v", resp)
	}
	if resp := f.sys.Prepare(context.Background(), 7); !resp.OK {
		t.Fatalf("%+v", resp)
	}
	// The owner deletes one file: partly installed, never recreated by a Render.
	slice := filepath.Join(f.sys.unitDir, sitesandbox.DBManagerSlice)
	_ = os.Remove(slice)
	if resp := f.sys.Render(context.Background(), true); !resp.OK {
		t.Fatalf("%+v", resp)
	}
	if _, err := os.Stat(slice); err == nil {
		t.Fatal("a Render recreated a deleted file")
	}
	if resp := f.sys.Prepare(context.Background(), 7); resp.Code != dbmPartlyInstalled || !strings.Contains(resp.Detail, slice) {
		t.Fatalf("%+v", resp)
	}
	if resp := f.sys.Remove(context.Background()); !resp.OK {
		t.Fatalf("%+v", resp)
	}
	if resp := f.sys.Prepare(context.Background(), 7); resp.Code != dbmOff {
		t.Fatalf("%+v", resp)
	}
}

// TestDBManagerRemoveKeepsAnOwnersFileAndReadsOff: after a Remove that kept
// a file the owner changed, the tool reads as not installed and the kept
// file is named (fix round 1, B6).
func TestDBManagerRemoveKeepsAnOwnersFileAndReadsOff(t *testing.T) {
	f := newDBMFake(t, true, dbmMariaDB)
	dbmInstalled(t, f)
	slice := filepath.Join(f.sys.unitDir, sitesandbox.DBManagerSlice)
	_ = os.WriteFile(slice, []byte("[Slice]\nMemoryMax=100M\n"), 0o644)
	resp := f.sys.Remove(context.Background())
	if !resp.OK || !strings.Contains(resp.Detail, slice) || !strings.Contains(resp.Detail, "left with the server's owner") {
		t.Fatalf("%+v", resp)
	}
	if _, err := os.Stat(slice); err != nil {
		t.Fatal("the owner's file was removed")
	}
	if r := f.record(); r.HasAnySeal() || r.Pending.Any() {
		t.Fatalf("%+v", r)
	}
	if resp := f.sys.Prepare(context.Background(), 7); resp.Code != dbmOff {
		t.Fatalf("%+v", resp)
	}
	if resp := f.sys.State(context.Background(), 0); resp.Code != dbmOff {
		t.Fatalf("%+v", resp)
	}
}

func TestDBManagerRemoveStopsEverythingBeforeRemovingFiles(t *testing.T) {
	f := newDBMFake(t, true, dbmMariaDB)
	dbmInstalled(t, f)
	f.states["celikpanel-dbmanager-http@7.socket"] = "active/listening/success"
	var filesAtStop int
	f.onStop = func([]string) {
		entries, _ := os.ReadDir(f.sys.unitDir)
		filesAtStop = len(entries)
	}
	resp := f.sys.Remove(context.Background())
	if !resp.OK || filesAtStop != 4 {
		t.Fatalf("%+v files at stop %d", resp, filesAtStop)
	}
	if entries, _ := os.ReadDir(f.sys.unitDir); len(entries) != 0 {
		t.Fatalf("%d files left", len(entries))
	}
	if got := f.called("stop"); len(got) != 1 || !strings.Contains(got[0], "celikpanel-dbmanager-http@*.socket") {
		t.Fatalf("%q", got)
	}
	if got := f.called("daemon-reload"); len(got) != 1 {
		t.Fatalf("%q", got)
	}
	if resp := f.sys.Prepare(context.Background(), 7); resp.Code != dbmOff {
		t.Fatalf("%+v", resp)
	}
}

// TestDBManagerRemoveReloadSurvivesARetry: a Remove whose reload failed
// owes it, and the retry (which finds no file) still reloads (fix round 1).
func TestDBManagerRemoveReloadSurvivesARetry(t *testing.T) {
	f := newDBMFake(t, true, dbmMariaDB)
	dbmInstalled(t, f)
	f.fail["daemon-reload"] = errors.New("exit status 1")
	if resp := f.sys.Remove(context.Background()); resp.OK || resp.Code != dbmReloadFailed || resp.Kind != transport.DBManagerKindVerified {
		t.Fatalf("%+v", resp)
	}
	delete(f.fail, "daemon-reload")
	f.calls = nil
	if resp := f.sys.Remove(context.Background()); !resp.OK || len(f.called("daemon-reload")) != 1 {
		t.Fatalf("%+v %q", resp, f.calls)
	}
	if f.record().Pending.Any() {
		t.Fatal("the reload is still owed")
	}
}

// TestDBManagerCarriedInstallNeedsTheCataloguesLease: the carried kind is
// reached only through InstallService and UninstallService under a held
// step; without one nothing is called.
func TestDBManagerCarriedInstallNeedsTheCataloguesLease(t *testing.T) {
	f := newDBMFake(t, true, dbmMariaDB)
	saved := dbManagerSys
	dbManagerSys = f.sys
	defer func() { dbManagerSys = saved }()
	a := &Agent{}
	var install InstallServiceResponse
	if err := a.InstallService(&InstallServiceRequest{ID: "dbmanager"}, &install); err != nil || install.Installed || install.Error == "" {
		t.Fatalf("%+v %v", install, err)
	}
	var remove UninstallServiceResponse
	if err := a.UninstallService(&InstallServiceRequest{ID: "dbmanager"}, &remove); err != nil || remove.Removed || remove.Error == "" {
		t.Fatalf("%+v %v", remove, err)
	}
	if err := a.InstallService(&InstallServiceRequest{ID: "dbmanager", Package: "x"}, &install); err != nil || install.Error == "" {
		t.Fatal("a package choice is refused")
	}
	if len(f.calls) != 0 {
		t.Fatalf("%q", f.calls)
	}
	if entries, _ := os.ReadDir(f.sys.unitDir); len(entries) != 0 {
		t.Fatal("written without a lease")
	}
	if dbManagerOutcomeText(transport.DBManagerResponse{Code: dbmNoEngine, Detail: "x"}) != "DBM_NO_ENGINE: x" {
		t.Fatal("outcome text")
	}
}

// TestDBManagerAgentSaysWhatItCarriesByCode: an Agent with the tool's calls
// says so in its capabilities, and the tool's install and removal answers
// carry their code as a code, so a Panel tells them and an older Agent apart
// without reading text (fix round 1, B8).
func TestDBManagerAgentSaysWhatItCarriesByCode(t *testing.T) {
	var version AgentVersionResponse
	if err := (&Agent{}).Version(&transport.Empty{}, &version); err != nil || !contains(version.Capabilities, transport.AgentCapabilityDBManagerV1) {
		t.Fatalf("%+v %v", version, err)
	}
	for code, want := range map[string]bool{dbmNotCarried: true, dbmStopFailed: true, "": false, "unknown service": false, "DBM_": false} {
		if transport.DBManagerCode(code) != want {
			t.Errorf("%q", code)
		}
	}
	src, err := os.ReadFile("install_rpc.go")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(src), "resp.Error, resp.ErrorCode = resp.Detail, r.Code") != 2 {
		t.Fatal("the carried kind's Install and Remove do not answer their code as a code")
	}
}

// TestDBManagerCodesHaveOneKind: every code the Agent's calls answer has
// exactly one kind (fix round 1, B8), and the design's list names it.
func TestDBManagerCodesHaveOneKind(t *testing.T) {
	src, err := os.ReadFile("dbmanager_units.go")
	if err != nil {
		t.Fatal(err)
	}
	design, err := os.ReadFile(filepath.Join("..", "..", "docs", "DBMANAGER-JOIN-DESIGN.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range regexp.MustCompile(`(dbm[A-Za-z]+)\s+= "(DBM_[A-Z_]+)"`).FindAllStringSubmatch(string(src), -1) {
		code := m[2]
		kind, ok := dbmCodeKind[code]
		if !ok {
			t.Errorf("%s has no kind", code)
		}
		if !strings.Contains(string(design), "`"+code+"` ("+kind) && !strings.Contains(string(design), "| `"+code+"` | "+kind) {
			t.Errorf("the design does not list %s as %s", code, kind)
		}
	}
	if resp := dbmRefuse(dbmStopUnknown, "x"); resp.Kind != transport.DBManagerKindUnknown {
		t.Fatalf("%+v", resp)
	}
}

// TestDBManagerStateAndTheWriteAgreeOnAnUnsealedFile: a file byte for byte
// the text this build renders, but not sealed (the record lost), is
// CelikPanel's own to State and to the write path alike (fix round 1).
func TestDBManagerStateAndTheWriteAgreeOnAnUnsealedFile(t *testing.T) {
	f := newDBMFake(t, true, dbmMariaDB)
	dbmInstalled(t, f)
	if err := os.Remove(f.sys.recordPath); err != nil {
		t.Fatal(err)
	}
	for _, file := range f.sys.State(context.Background(), 0).Files {
		if file.State != "ours" {
			t.Fatalf("State: %+v", file)
		}
	}
	resp := f.sys.Install(context.Background())
	if !resp.OK {
		t.Fatalf("%+v", resp)
	}
	for _, file := range resp.Files {
		if file.State != "ours" || file.Outcome != "unchanged" {
			t.Fatalf("Install: %+v", file)
		}
	}
	if f.sys.installation(f.record()).State != dbmStateInstalled {
		t.Fatal("not installed after the seals came back")
	}
}

// TestDBManagerStopStopsAnInstanceWhoseTemplateIsGone: systemd keeps a
// running unit after the owner deletes its template and reloads, and shows
// it "not-found" and active. Stop and StopInstances stop it and confirm it,
// a stop that leaves it running fails, and State names the case (fix round
// 2, SHOULD FIX 1).
func TestDBManagerStopStopsAnInstanceWhoseTemplateIsGone(t *testing.T) {
	const svc = "celikpanel-dbmanager@7.service"
	setup := func() *dbmFake {
		f := newDBMFake(t, true, dbmMariaDB)
		dbmInstalled(t, f)
		f.states[svc] = "active/running/success"
		if err := os.Remove(filepath.Join(f.sys.unitDir, sitesandbox.DBManagerServiceTemplate)); err != nil {
			t.Fatal(err)
		}
		f.notFound[svc] = true
		return f
	}
	f := setup()
	state := f.sys.State(context.Background(), 0)
	found := false
	for _, finding := range state.Findings {
		found = found || finding.Code == dbmRunsWithoutTemplate && finding.Unit == svc && strings.Contains(finding.Got, "active")
	}
	if !found || state.OK || state.Code != dbmPartlyInstalled {
		t.Fatalf("State: %+v", state)
	}
	resp := f.sys.Stop(context.Background(), 7)
	if !resp.OK || !strings.Contains(strings.Join(f.called("stop"), " "), svc) || f.states[svc] != "inactive/dead/success" {
		t.Fatalf("Stop: %+v %q", resp, f.calls)
	}
	// A stop that leaves it running is a failure, never "nothing to stop".
	for name, stop := range map[string]func() transport.DBManagerResponse{
		"stop":           func() transport.DBManagerResponse { return f.sys.Stop(context.Background(), 7) },
		"stop instances": func() transport.DBManagerResponse { return f.sys.StopInstances(context.Background()) },
	} {
		f = setup()
		f.stopTo[svc] = "active/running/success"
		if resp := stop(); resp.OK || resp.Code != dbmStopFailed || !strings.Contains(resp.Detail, "its unit file is gone") {
			t.Fatalf("%s: %+v", name, resp)
		}
	}
	// Not running and nothing left: nothing to stop.
	f = setup()
	f.states[svc] = "inactive/dead/success"
	f.calls = nil
	if resp := f.sys.Stop(context.Background(), 7); !resp.OK || strings.Contains(strings.Join(f.called("stop"), " "), svc) {
		t.Fatalf("%+v %q", resp, f.calls)
	}
}

// TestDBManagerRemoveThenInstall: Remove followed by Install brings an
// unchanged set back; an owner-changed file that Remove left with the owner,
// and an owner's own file at one of the four paths, make Install answer
// DBM_OWNER_FILE naming it, write nothing and never answer OK; once the
// owner moves it away Install completes (fix round 2, SHOULD FIX 3).
func TestDBManagerRemoveThenInstall(t *testing.T) {
	f := newDBMFake(t, true, dbmMariaDB)
	dbmInstalled(t, f)
	if resp := f.sys.Remove(context.Background()); !resp.OK {
		t.Fatalf("%+v", resp)
	}
	if resp := f.sys.Install(context.Background()); !resp.OK || f.sys.installation(f.record()).State != dbmStateInstalled {
		t.Fatalf("an unchanged set: %+v", resp)
	}
	refused := func(f *dbmFake, file string) {
		t.Helper()
		resp := f.sys.Install(context.Background())
		if resp.OK || resp.Code != dbmOwnerFile || resp.Kind != transport.DBManagerKindVerified || !strings.Contains(resp.Detail, file) ||
			!strings.Contains(resp.Detail, "moves it away") {
			t.Fatalf("%+v", resp)
		}
		entries, _ := os.ReadDir(f.sys.unitDir)
		if len(entries) != 1 {
			t.Fatalf("Install wrote beside the owner's file: %d files", len(entries))
		}
		if resp := f.sys.Prepare(context.Background(), 7); resp.Code != dbmOff {
			t.Fatalf("after the refusal: %+v", resp)
		}
	}
	// One file the owner changed, kept by Remove.
	slice := filepath.Join(f.sys.unitDir, sitesandbox.DBManagerSlice)
	owner := []byte("[Slice]\nMemoryMax=100M\n")
	_ = os.WriteFile(slice, owner, 0o644)
	if resp := f.sys.Remove(context.Background()); !resp.OK || !strings.Contains(resp.Detail, slice) {
		t.Fatalf("%+v", resp)
	}
	refused(f, slice)
	if raw, _ := os.ReadFile(slice); string(raw) != string(owner) {
		t.Fatal("the owner's file was written over")
	}
	_ = os.Remove(slice) // the owner moves it away
	if resp := f.sys.Install(context.Background()); !resp.OK || f.sys.installation(f.record()).State != dbmStateInstalled {
		t.Fatalf("after the owner moved it: %+v", resp)
	}
	// An owner's own file on a server where the tool never was.
	g := newDBMFake(t, true, dbmMariaDB)
	service := filepath.Join(g.sys.unitDir, sitesandbox.DBManagerServiceTemplate)
	_ = os.WriteFile(service, []byte("[Service]\nExecStart=/usr/local/bin/mine\n"), 0o644)
	refused(g, service)
}

// TestDBManagerPartlyInstalledSaysWhatIsTrue: a missing file is written by
// turning the tool on; a file that is not CelikPanel's is the owner's to
// move; the text says only what is true in each case (fix round 2, SHOULD
// FIX 3).
func TestDBManagerPartlyInstalledSaysWhatIsTrue(t *testing.T) {
	f := newDBMFake(t, true, dbmMariaDB)
	dbmInstalled(t, f)
	slice := filepath.Join(f.sys.unitDir, sitesandbox.DBManagerSlice)
	_ = os.Remove(slice)
	resp := f.sys.Prepare(context.Background(), 7)
	if resp.Code != dbmPartlyInstalled || !strings.Contains(resp.Detail, slice+" is missing, which turning the tool on again writes") || strings.Contains(resp.Detail, "moves it away") {
		t.Fatalf("absent: %+v", resp)
	}
	// A path whose seal is lost while another file's seal stays: the file there is not CelikPanel's.
	_ = os.WriteFile(slice, []byte("[Slice]\nMemoryMax=100M\n"), 0o644)
	if _, err := updateDBManagerRecord(f.sys.recordPath, func(r *sitesandbox.DBManagerRecord) bool { r.DropSeals(slice); return true }); err != nil {
		t.Fatal(err)
	}
	resp = f.sys.Prepare(context.Background(), 7)
	if resp.Code != dbmPartlyInstalled || !strings.Contains(resp.Detail, slice+" is not CelikPanel's") || !strings.Contains(resp.Detail, "moves it away") ||
		strings.Contains(resp.Detail, "missing") {
		t.Fatalf("foreign: %+v", resp)
	}
	if resp := f.sys.Install(context.Background()); resp.OK || resp.Code != dbmOwnerFile {
		t.Fatalf("Install into it: %+v", resp)
	}
}

// TestDBManagerPrepareRefusesWorkOwedSinceItsFirstReading: an engine's
// Render that takes the tool lock between a Prepare's first reading and its
// shared lock and fails at its reload leaves work owed; the Prepare starts
// nothing (fix round 2, minor 1).
func TestDBManagerPrepareRefusesWorkOwedSinceItsFirstReading(t *testing.T) {
	f := newDBMFake(t, true, dbmMariaDB)
	dbmInstalled(t, f)
	dbManagerRendered.Store(false)
	f.sys.withLease = func(fn func(context.Context) error) (bool, error) {
		err := fn(context.Background())
		if _, owe := updateDBManagerRecord(f.sys.recordPath, func(r *sitesandbox.DBManagerRecord) bool {
			return r.Owe(sitesandbox.DBManagerPending{Reload: true, StopInstances: true}, "t")
		}); owe != nil {
			t.Fatal(owe)
		}
		return false, err
	}
	resp := f.sys.Prepare(context.Background(), 7)
	if resp.OK || resp.Code != dbmPreparing || len(f.called("start")) != 0 {
		t.Fatalf("%+v %q", resp, f.calls)
	}
}

// TestDBManagerStateSaysOwedWorkAndWhoDoesIt: State answers the work still
// owed and since when, and on a build without the program says that only
// turning the tool off does it there (fix round 2, minor 2).
func TestDBManagerStateSaysOwedWorkAndWhoDoesIt(t *testing.T) {
	f := newDBMFake(t, true, dbmMariaDB)
	dbmInstalled(t, f)
	f.sys.engines = func(context.Context) dbManagerEngines { return dbmBoth }
	f.fail["daemon-reload"] = errors.New("exit status 1")
	_ = f.sys.renderAfterEngine(context.Background(), "postgresql")
	state := f.sys.State(context.Background(), 0)
	if strings.Join(state.Owed, ",") != "reload,stop_instances" || state.OwedSince == "" || !strings.Contains(state.Detail, "the next turning on, Render, turning off or Open") {
		t.Fatalf("%+v", state)
	}
	f.sys.carried = func() (dbmanagerpin.Carried, bool) { return dbmanagerpin.Carried{}, false }
	state = f.sys.State(context.Background(), 0)
	if state.OK || state.Code != dbmNotCarried || len(state.Owed) != 2 || !strings.Contains(state.Detail, "only turning the tool off does it") {
		t.Fatalf("%+v", state)
	}
	delete(f.fail, "daemon-reload")
	if resp := f.sys.Remove(context.Background()); !resp.OK {
		t.Fatalf("%+v", resp)
	}
	if state := f.sys.State(context.Background(), 0); len(state.Owed) != 0 || state.OwedSince != "" {
		t.Fatalf("%+v", state)
	}
}

// TestDBManagerUnconfirmedVerdictIsSaid: where a verdict was proven and the
// latest probe could not confirm it, Prepare and State say when it was
// proven and that it could not be confirmed since, without closing Open
// (fix round 2, minor 3).
func TestDBManagerUnconfirmedVerdictIsSaid(t *testing.T) {
	f := newDBMFake(t, true, dbmBoth)
	dbmInstalled(t, f)
	if _, err := updateDBManagerRecord(f.sys.recordPath, func(r *sitesandbox.DBManagerRecord) bool {
		r.Probe.ProvenAt = "2026-12-01T00:00:00Z"
		r.SetProbe(sitesandbox.DBMProbeUnknown, "a connection without the run's secret", "2026-12-09T00:00:00Z")
		return true
	}); err != nil {
		t.Fatal(err)
	}
	for name, resp := range map[string]transport.DBManagerResponse{
		"prepare": f.sys.Prepare(context.Background(), 7),
		"state":   f.sys.State(context.Background(), 7),
	} {
		note := ""
		for _, finding := range resp.Findings {
			if finding.Code == dbmProtectionUnknown {
				note = finding.Got
			}
		}
		if !resp.OK || !strings.Contains(note, "2026-12-01T00:00:00Z") || !strings.Contains(note, "2026-12-09T00:00:00Z") ||
			!strings.Contains(note, "has not been confirmed since") || !strings.Contains(note, "without the run's secret") {
			t.Fatalf("%s: %+v", name, resp)
		}
	}
}

// TestDBManagerAnswersSayWhatIsKnown: State is OK only without a code; a
// failed reset-failed is a verified "did not start"; a lease whose end could
// not be recorded after a Render that succeeded says the files were
// rendered, and one that could not be taken says they were not (fix round
// 2, minor 5).
func TestDBManagerAnswersSayWhatIsKnown(t *testing.T) {
	f := newDBMFake(t, true, dbmMariaDB)
	if s := f.sys.State(context.Background(), 0); s.OK || s.Code != dbmOff || s.Kind != transport.DBManagerKindPrerequisite {
		t.Fatalf("off: %+v", s)
	}
	dbmInstalled(t, f)
	if s := f.sys.State(context.Background(), 7); !s.OK || s.Code != "" {
		t.Fatalf("installed: %+v", s)
	}
	f.fail["show"] = errors.New("Failed to connect to bus")
	if s := f.sys.State(context.Background(), 7); s.OK || s.Code != dbmHostUnreadable {
		t.Fatalf("unreadable: %+v", s)
	}
	delete(f.fail, "show")
	f.states["celikpanel-dbmanager@7.service"] = "failed/failed/exit-code"
	f.fail["reset-failed"] = errors.New("exit status 1")
	if resp := f.sys.Prepare(context.Background(), 7); resp.OK || resp.Code != dbmDidNotStart || resp.Kind != transport.DBManagerKindVerified || len(f.called("start")) != 0 {
		t.Fatalf("reset-failed: %+v", resp)
	}
	delete(f.fail, "reset-failed")
	dbManagerRendered.Store(false)
	f.sys.withLease = func(fn func(context.Context) error) (bool, error) {
		if err := fn(context.Background()); err != nil {
			return false, err
		}
		return false, errors.New("the lease's end could not be recorded")
	}
	if resp := f.sys.Prepare(context.Background(), 7); resp.Code != dbmLeaseUnknown || !strings.Contains(resp.Detail, "files were rendered") {
		t.Fatalf("finish: %+v", resp)
	}
	dbManagerRendered.Store(false)
	f.sys.withLease = func(func(context.Context) error) (bool, error) { return false, errors.New("the ledger is unreadable") }
	if resp := f.sys.Prepare(context.Background(), 7); resp.Code != dbmLeaseUnknown || !strings.Contains(resp.Detail, "were not rendered") {
		t.Fatalf("begin: %+v", resp)
	}
}

// TestDBManagerRenderRetryCountsFromTheEndOfTheAttempt: the once-a-minute
// bound on a failing Render counts from the end of the failing attempt (fix
// round 2, minor 7).
func TestDBManagerRenderRetryCountsFromTheEndOfTheAttempt(t *testing.T) {
	f := newDBMFake(t, true, dbmMariaDB)
	dbmInstalled(t, f)
	dbManagerRendered.Store(false)
	start := time.Unix(1000, 0)
	clock := start
	f.sys.now = func() time.Time { return clock }
	f.sys.memTotal = func() (int, error) {
		clock = clock.Add(50 * time.Second) // a slow attempt
		return 0, errors.New("no meminfo")
	}
	if resp := f.sys.Prepare(context.Background(), 7); resp.Code != dbmHostUnreadable || f.leases != 1 {
		t.Fatalf("%+v leases %d", resp, f.leases)
	}
	clock = start.Add(65 * time.Second) // a minute after the start, 15 s after the end
	if resp := f.sys.Prepare(context.Background(), 7); resp.Code != dbmHostUnreadable || f.leases != 1 {
		t.Fatalf("the lease was taken again within a minute of the end: %+v leases %d", resp, f.leases)
	}
	clock = start.Add(50*time.Second + dbManagerRenderRetry)
	f.sys.memTotal = func() (int, error) { return 2048, nil }
	if resp := f.sys.Prepare(context.Background(), 7); !resp.OK || f.leases != 2 {
		t.Fatalf("%+v leases %d", resp, f.leases)
	}
}

func TestDBManagerMariaDBSocketSettingLastWins(t *testing.T) {
	if got := lastMariaDBSocket("--user=mysql\n--socket=/run/a.sock\n--port=3306\n--socket=/run/mysqld/b.sock\n"); got != "/run/mysqld/b.sock" {
		t.Fatal(got)
	}
	if got := lastMariaDBSocket("--user=mysql\n"); got != dbManagerDefaultMariaDBSocket {
		t.Fatal(got)
	}
	for path, hidden := range map[string]bool{"/run/mysqld/mysqld.sock": false, "/var/lib/celikpanel/x.sock": true, "/tmp/mysql.sock": true, "/var/www/celikpanel/s.sock": true} {
		if (sitesandbox.DBManagerSocketHidden(path) != "") != hidden {
			t.Errorf("%s", path)
		}
	}
}

// TestDBManagerStopSaysItStoppedAnInstanceRunningWithoutItsTemplate is the
// real-system step's order (fix round 3, lab defect 1): an instance runs, the
// owner moves its template away and reloads (not-found and active), State
// names it, then Stop. The verdict is stopped, and the words say that this
// call found it running and stopped it, never "nothing to stop".
func TestDBManagerStopSaysItStoppedAnInstanceRunningWithoutItsTemplate(t *testing.T) {
	const svc, http, control = "celikpanel-dbmanager@4.service", "celikpanel-dbmanager-http@4.socket", "celikpanel-dbmanager-control@4.socket"
	f := newDBMFake(t, true, dbmMariaDB)
	dbmInstalled(t, f)
	f.states[http], f.states[control], f.states[svc] = "active/listening/success", "active/listening/success", "active/running/success"
	if err := os.Remove(filepath.Join(f.sys.unitDir, sitesandbox.DBManagerServiceTemplate)); err != nil {
		t.Fatal(err)
	}
	f.notFound[svc] = true
	named := false
	for _, finding := range f.sys.State(context.Background(), 0).Findings {
		named = named || finding.Code == dbmRunsWithoutTemplate && finding.Unit == svc
	}
	if !named {
		t.Fatal("State did not name the instance that runs without its template")
	}
	resp := f.sys.Stop(context.Background(), 4)
	if !resp.OK || resp.Code != "" {
		t.Fatalf("%+v", resp)
	}
	note := ""
	for _, u := range resp.Units {
		if strings.Contains(u.Note, "nothing to stop") {
			t.Fatalf("%s: %q", u.Unit, u.Note)
		}
		if u.Unit == svc {
			note = u.Note
			if u.LoadState != "not-found" || u.ActiveState != "inactive" {
				t.Fatalf("after: %+v", u)
			}
		}
	}
	if note != "was running, stopped; its unit file is gone" {
		t.Fatalf("the service's words: %q", note)
	}
	found := false
	for _, u := range resp.Found {
		found = found || u.Unit == svc && u.ActiveState == "active"
	}
	if !found {
		t.Fatalf("found: %+v", resp.Found)
	}
}

// TestDBManagerStateNamesAnOwnersFileWhereTheToolIsOff: after Remove kept a
// file the owner changed (no seals left), State still answers "not
// installed" and, in the same answer, names that file with Install's
// DBM_OWNER_FILE meaning: who acts, what he does, how the tool goes on. It
// closes nothing else (fix round 3, lab defect 2).
func TestDBManagerStateNamesAnOwnersFileWhereTheToolIsOff(t *testing.T) {
	f := newDBMFake(t, true, dbmMariaDB)
	dbmInstalled(t, f)
	slice := filepath.Join(f.sys.unitDir, sitesandbox.DBManagerSlice)
	_ = os.WriteFile(slice, []byte("[Slice]\nMemoryMax=1G\n"), 0o644)
	if resp := f.sys.Remove(context.Background()); !resp.OK || !strings.Contains(resp.Detail, slice) {
		t.Fatalf("%+v", resp)
	}
	for _, sub := range []int64{0, 7} {
		s := f.sys.State(context.Background(), sub)
		if s.OK || s.Code != dbmOff || s.Kind != transport.DBManagerKindPrerequisite ||
			!strings.HasPrefix(s.Detail, "the database tool is not installed on this server; ") ||
			!strings.Contains(s.Detail, dbmOwnerFileWords([]string{slice})) ||
			!strings.Contains(s.Detail, "turning the tool on is refused while it is there: "+dbmOwnerFileWay) {
			t.Fatalf("State(%d): %+v", sub, s)
		}
		var named []transport.DBManagerFinding
		for _, finding := range s.Findings {
			if finding.Code == dbmOwnerFile {
				named = append(named, finding)
			}
		}
		if len(named) != 1 || named[0].File != slice || named[0].Blocking || named[0].Want != dbmOwnerFileWay {
			t.Fatalf("State(%d) findings: %+v", sub, s.Findings)
		}
	}
	install := f.sys.Install(context.Background())
	if install.Code != dbmOwnerFile || !strings.Contains(install.Detail, dbmOwnerFileWords([]string{slice})) || !strings.Contains(install.Detail, dbmOwnerFileWay) {
		t.Fatalf("Install: %+v", install)
	}
	// The owner moves it away: plain "not installed", nothing named.
	_ = os.Remove(slice)
	s := f.sys.State(context.Background(), 0)
	if s.Code != dbmOff || s.Detail != "the database tool is not installed on this server" {
		t.Fatalf("%+v", s)
	}
	for _, finding := range s.Findings {
		if finding.Code == dbmOwnerFile {
			t.Fatalf("%+v", s.Findings)
		}
	}
}

// TestDBManagerRemoveNamesWhatItKeeps: Remove names what it leaves on the
// server on purpose, one clause each, and deletes none of it; a second
// Remove that finds nothing answers MutationApplied false, as for a package
// that is not installed; a Remove that only stopped a unit changed the
// server (fix round 3, lab defect 3).
func TestDBManagerRemoveNamesWhatItKeeps(t *testing.T) {
	f := newDBMFake(t, true, dbmMariaDB)
	dbmInstalled(t, f)
	var first UninstallServiceResponse
	carriedRemoveAnswer(f.sys.Remove(context.Background()), &first)
	if !first.Removed || !first.MutationApplied || first.Error != "" || !strings.Contains(first.Detail, "kept on purpose: ") {
		t.Fatalf("%+v", first)
	}
	for _, kept := range []string{f.sys.recordPath + " (the Agent's own record", f.sys.program + " (the program", f.sys.socketDir + " (the sockets' folder", sitesandbox.DBManagerSlice + " (systemd may keep"} {
		if !strings.Contains(first.Detail, kept) {
			t.Errorf("not named: %s in %q", kept, first.Detail)
		}
	}
	for _, path := range []string{f.sys.recordPath, f.sys.program, f.sys.socketDir} {
		if _, err := os.Stat(path); err != nil {
			t.Errorf("%s was deleted", path)
		}
	}
	f.calls = nil
	var second UninstallServiceResponse
	carriedRemoveAnswer(f.sys.Remove(context.Background()), &second)
	if !second.Removed || second.MutationApplied || second.Error != "" || !strings.Contains(second.Detail, "nothing was removed") || strings.Contains(second.Detail, "kept on purpose") {
		t.Fatalf("%+v", second)
	}
	if len(f.called("stop")) != 0 || len(f.called("daemon-reload")) != 0 {
		t.Fatalf("%q", f.calls)
	}
	// No seal, but a unit of the tool still running: the stop changed the server.
	g := newDBMFake(t, true, dbmMariaDB)
	g.states["celikpanel-dbmanager@7.service"] = "active/running/success"
	var stopped UninstallServiceResponse
	carriedRemoveAnswer(g.sys.Remove(context.Background()), &stopped)
	if !stopped.Removed || !stopped.MutationApplied || len(g.called("stop")) != 1 {
		t.Fatalf("%+v %q", stopped, g.calls)
	}
}

// TestDBManagerStateAndPrepareAgreeOnOpen: State's OK means the state could
// be read; its Prepare answer is decided by Prepare's own function, so for a
// breaking owner setting both refuse with the same code and words, and in
// no case do they disagree (fix round 3, lab defect 5).
func TestDBManagerStateAndPrepareAgreeOnOpen(t *testing.T) {
	const svc, http = "celikpanel-dbmanager@7.service", "celikpanel-dbmanager-http@7.socket"
	cases := []struct {
		name, unit, dropIn string
		edit               func(text string) string
		needReload         bool
		refuses            string
	}{
		{name: "clean"},
		{name: "a breaking drop-in", unit: svc, dropIn: "[Service]\nPrivateUsers=yes\n",
			edit: func(text string) string { return strings.Replace(text, "PrivateUsers=no", "PrivateUsers=yes", 1) }, refuses: sitesandbox.DBMBreakingSetting},
		{name: "a breaking socket setting", unit: http, dropIn: "[Socket]\nFileDescriptorName=web\n", refuses: sitesandbox.DBMBreakingSetting},
		{name: "a harmless drop-in", unit: svc, dropIn: "[Service]\nNice=5\n"},
		{name: "protection reduced", unit: svc, dropIn: "[Service]\nBindPaths=/var/lib/celikpanel\n"},
		{name: "a tightening", unit: svc, dropIn: "[Service]\nMemoryMax=192M\n",
			edit: func(text string) string {
				return strings.Replace(text, "MemoryMax=268435456", "MemoryMax=201326592", 1)
			}},
		{name: "an unexplained breaking difference", unit: svc, needReload: true,
			edit: func(text string) string { return strings.Replace(text, "DynamicUser=yes", "DynamicUser=no", 1) }, refuses: sitesandbox.DBMUnitsDiffer},
	}
	for _, c := range cases {
		f := newDBMFake(t, true, dbmMariaDB)
		dbmInstalled(t, f)
		if c.dropIn != "" {
			drop := filepath.Join(t.TempDir(), "owner.conf")
			_ = os.WriteFile(drop, []byte(c.dropIn), 0o644)
			f.dropIns[c.unit] = drop
		}
		if c.edit != nil {
			f.showEdit = func(unit, text string) string {
				if unit == c.unit {
					return c.edit(text)
				}
				return text
			}
		}
		f.needReload = c.needReload
		state := f.sys.State(context.Background(), 7)
		if !state.OK || state.Code != "" || state.Prepare == nil {
			t.Fatalf("%s: State: %+v", c.name, state)
		}
		prepare := f.sys.Prepare(context.Background(), 7)
		v := state.Prepare
		if v.Refuses != !prepare.OK || v.Refuses != (c.refuses != "") {
			t.Fatalf("%s: State says refuses=%v, Prepare answered %+v", c.name, v.Refuses, prepare)
		}
		if v.Refuses && (v.Code != c.refuses || v.Code != prepare.Code || v.Kind != prepare.Kind || v.Detail != prepare.Detail || v.Finding == nil || !v.Finding.Blocking) {
			t.Fatalf("%s: State %+v, Prepare %+v", c.name, v, prepare)
		}
		if !v.Refuses && (v.Code != "" || v.Finding != nil) {
			t.Fatalf("%s: %+v", c.name, v)
		}
	}
	// Without a subscription, or where State answers a code, nothing is judged.
	f := newDBMFake(t, true, dbmMariaDB)
	if s := f.sys.State(context.Background(), 7); s.Prepare != nil {
		t.Fatalf("off: %+v", s)
	}
	dbmInstalled(t, f)
	if s := f.sys.State(context.Background(), 0); s.Prepare != nil {
		t.Fatalf("no subscription: %+v", s)
	}
}
