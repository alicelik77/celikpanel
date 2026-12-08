package main

import (
	"context"
	"os"
	"path/filepath"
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
// call; nothing reaches the host's systemd.
type dbmFake struct {
	t       *testing.T
	sys     *dbManagerSystem
	mu      sync.Mutex
	calls   []string
	states  map[string]string // unit -> "ActiveState/SubState/Result"
	dropIns map[string]string // unit -> drop-in paths
	leases  int
	busy    bool
	program []byte
	// onStop runs at every systemctl stop (the units' end).
	onStop func(args []string)
}

func newDBMFake(t *testing.T, carried bool, engines dbManagerEngines) *dbmFake {
	t.Helper()
	dir := t.TempDir()
	f := &dbmFake{t: t, states: map[string]string{}, dropIns: map[string]string{}, program: []byte("the program")}
	for _, d := range []string{"units", "etc", "run", "bin"} {
		if err := os.MkdirAll(filepath.Join(dir, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	_ = os.WriteFile(filepath.Join(dir, "etc", "passwd"), []byte("root:x:0:0::/root:/bin/sh\ncelikpanel:x:990:990::/:/usr/sbin/nologin\n"), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "etc", "group"), []byte("root:x:0:\ncelikpanel:x:990:\n"), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "bin", "celikdbmanager"), f.program, 0o755)
	pin := dbmanagerpin.Carried{ProgramSHA256: sha256HexOf(f.program), MemoryMaxMiB: 256, LargeAnswers: 2}
	f.sys = &dbManagerSystem{
		unitDir: filepath.Join(dir, "units"), etcDir: filepath.Join(dir, "etc"), socketDir: filepath.Join(dir, "run"),
		recordPath: filepath.Join(dir, "record.json"), program: filepath.Join(dir, "bin", "celikdbmanager"), release: "N",
		systemctl: f.systemctl,
		caps: func(context.Context) sitesandbox.Caps {
			return sitesandbox.Caps{SystemdVersion: 257, BPFFramework: true, CgroupV2: true}
		},
		memTotal: func() (int, error) { return 2048, nil },
		engines:  func(context.Context) dbManagerEngines { return engines },
		probe:    func(context.Context) (string, string) { return sitesandbox.DBMProbeEnforced, "test" },
		carried:  func() (dbmanagerpin.Carried, bool) { return pin, carried },
		withLease: func(fn func(context.Context) error) (bool, error) {
			f.leases++
			if f.busy {
				return true, nil
			}
			return false, fn(context.Background())
		},
		now: func() time.Time { return time.Unix(0, 0) },
	}
	dbManagerRendered.Store(false)
	t.Cleanup(func() { dbManagerRendered.Store(false) })
	return f
}

func (f *dbmFake) systemctl(args ...string) ([]byte, error) {
	f.mu.Lock()
	f.calls = append(f.calls, strings.Join(args, " "))
	f.mu.Unlock()
	switch args[0] {
	case "stop":
		if f.onStop != nil {
			f.onStop(args[1:])
		}
	case "list-units":
		var out []string
		for unit := range f.states {
			out = append(out, unit+" loaded "+strings.Split(f.states[unit], "/")[0]+" x description")
		}
		return []byte(strings.Join(out, "\n")), nil
	case "show":
		unit, props := args[1], args[3]
		if props == "ActiveState,SubState,Result" {
			st := f.states[unit]
			if st == "" {
				st = "inactive/dead/success"
			}
			p := strings.Split(st, "/")
			return []byte("ActiveState=" + p[0] + "\nSubState=" + p[1] + "\nResult=" + p[2] + "\n"), nil
		}
		return []byte(f.show(unit)), nil
	}
	return nil, nil
}

// show renders what systemd would show for a unit written by this release.
func (f *dbmFake) show(unit string) string {
	_, rest, _ := strings.Cut(unit, "@")
	id, _, _ := strings.Cut(rest, ".")
	sub, _ := strconv.ParseInt(id, 10, 64)
	var e map[string]sitesandbox.Expectation
	template := sitesandbox.DBManagerServiceTemplate
	switch {
	case strings.HasPrefix(unit, "celikpanel-dbmanager-http@"):
		e, template = sitesandbox.DBManagerSocketExpected("http", sub), sitesandbox.DBManagerSocketTemplate("http", "")
	case strings.HasPrefix(unit, "celikpanel-dbmanager-control@"):
		e, template = sitesandbox.DBManagerSocketExpected("control", sub), sitesandbox.DBManagerSocketTemplate("control", "")
	default:
		record, _ := loadDBManagerRecord(f.sys.recordPath)
		engines := f.sys.engines(context.Background())
		e = sitesandbox.DBManagerExpected(f.sys.caps(context.Background()), 2, 256,
			sitesandbox.DBManagerNetwork{PostgreSQL: engines.PostgreSQL, AddressRules: record.AddressRules()}, sub)
	}
	var b strings.Builder
	b.WriteString("FragmentPath=" + filepath.Join(f.sys.unitDir, template) + "\n")
	b.WriteString("DropInPaths=" + f.dropIns[unit] + "\n")
	for name, want := range e {
		value := want.Value
		switch {
		case len(want.Set) > 0:
			value = strings.Join(want.Set, " ")
		case len(want.Either) > 0:
			value = want.Either[0]
		}
		b.WriteString(name + "=" + value + "\n")
	}
	return b.String()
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

var dbmMariaDB = dbManagerEngines{MariaDB: true, List: []transport.DBManagerEngine{{Engine: "mariadb", Socket: "/run/mysqld/mysqld.sock"}}}

func dbmInstalled(t *testing.T, f *dbmFake) {
	t.Helper()
	if resp := f.sys.Install(context.Background()); !resp.OK {
		t.Fatalf("install: %+v", resp)
	}
	f.calls = nil
}

// TestDBManagerNotCarriedRefusesBeforeAnything: a build that carries no
// program (every S1 build) refuses Install and Prepare before writing or
// starting anything, Render writes nothing, and Stop, StopInstances and
// Remove still work (decision of 9 December 2026).
func TestDBManagerNotCarriedRefusesBeforeAnything(t *testing.T) {
	if _, ok := dbmanagerpin.Current(); ok {
		t.Fatal("an S1 build carries no program")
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
	entries, _ := os.ReadDir(f.sys.unitDir)
	if len(entries) != 0 {
		t.Fatal("a file was written")
	}
	if resp := f.sys.Stop(context.Background(), 7); !resp.OK {
		t.Fatalf("stop: %+v", resp)
	}
	if resp := f.sys.StopInstances(context.Background()); !resp.OK {
		t.Fatalf("stop instances: %+v", resp)
	}
	if resp := f.sys.Remove(context.Background()); !resp.OK {
		t.Fatalf("remove: %+v", resp)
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
	if f.leases != 1 {
		t.Fatalf("leases %d", f.leases)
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

func TestDBManagerPrepareResetsTheStartLimitThenStartsTheSockets(t *testing.T) {
	f := newDBMFake(t, true, dbmMariaDB)
	dbmInstalled(t, f)
	resp := f.sys.Prepare(context.Background(), 7)
	if !resp.OK || len(resp.Engines) != 1 || len(resp.Units) != 3 {
		t.Fatalf("%+v", resp)
	}
	order := strings.Join(append(f.called("reset-failed"), f.called("start")...), " | ")
	want := "reset-failed celikpanel-dbmanager-http@7.socket celikpanel-dbmanager-control@7.socket celikpanel-dbmanager@7.service | start celikpanel-dbmanager-http@7.socket celikpanel-dbmanager-control@7.socket"
	if order != want {
		t.Fatalf("%s", order)
	}
	var idx [2]int
	for i, c := range f.calls {
		if strings.HasPrefix(c, "reset-failed") {
			idx[0] = i
		}
		if strings.HasPrefix(c, "start") {
			idx[1] = i
		}
	}
	if idx[0] > idx[1] {
		t.Fatal("reset-failed after start")
	}
}

func TestDBManagerPrepareChecksTheFormBeforeAnySystemctl(t *testing.T) {
	f := newDBMFake(t, true, dbmMariaDB)
	dbmInstalled(t, f)
	for _, sub := range []int64{0, -3, sitesandbox.DBManagerMaxSubscription + 1} {
		for name, resp := range map[string]transport.DBManagerResponse{
			"prepare": f.sys.Prepare(context.Background(), sub),
			"stop":    f.sys.Stop(context.Background(), sub),
		} {
			if resp.Code != dbmInvalidSubscription {
				t.Fatalf("%s %d: %+v", name, sub, resp)
			}
		}
	}
	if len(f.calls) != 0 {
		t.Fatalf("%q", f.calls)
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

func TestDBManagerPrepareRefusesAChangedProgram(t *testing.T) {
	f := newDBMFake(t, true, dbmMariaDB)
	dbmInstalled(t, f)
	_ = os.WriteFile(f.sys.program, []byte("another program"), 0o755)
	if resp := f.sys.Prepare(context.Background(), 7); resp.Code != dbmProgramChanged {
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
	base := f.systemctl
	f.sys.systemctl = func(args ...string) ([]byte, error) {
		out, err := base(args...)
		if args[0] == "show" && args[1] == "celikpanel-dbmanager@7.service" && args[3] != "ActiveState,SubState,Result" {
			out = []byte(strings.Replace(string(out), "PrivateUsers=no", "PrivateUsers=yes", 1))
		}
		return out, err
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
	f.sys.systemctl = base
	resp = f.sys.Prepare(context.Background(), 7)
	if !resp.OK || len(resp.Findings) != 1 || resp.Findings[0].Code != sitesandbox.DBMOwnerSetting || resp.Findings[0].File != drop {
		t.Fatalf("%+v", resp)
	}
}

// TestDBManagerStopLeavesNoSocket: the real stop names all three units and
// is confirmed only when the socket files are gone.
func TestDBManagerStopLeavesNoSocket(t *testing.T) {
	f := newDBMFake(t, true, dbmMariaDB)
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
}

// TestDBManagerStopReadsSignalAsStopped: under PrivatePIDs=yes a stop ends
// the service with Result=signal; that is our stop succeeding, and the unit
// is reset so it is not left failed. Any other failed result is a failure.
func TestDBManagerStopReadsSignalAsStopped(t *testing.T) {
	f := newDBMFake(t, true, dbmMariaDB)
	f.states["celikpanel-dbmanager@7.service"] = "failed/failed/signal"
	if resp := f.sys.Stop(context.Background(), 7); !resp.OK {
		t.Fatalf("%+v", resp)
	}
	if got := f.called("reset-failed"); len(got) != 1 || got[0] != "reset-failed celikpanel-dbmanager@7.service" {
		t.Fatalf("%q", got)
	}
	f.states["celikpanel-dbmanager@7.service"] = "failed/failed/exit-code"
	if resp := f.sys.Stop(context.Background(), 7); resp.OK || resp.Code != dbmStopFailed {
		t.Fatalf("%+v", resp)
	}
	f.states["celikpanel-dbmanager@7.service"] = "inactive/dead/success"
	f.states["celikpanel-dbmanager-http@7.socket"] = "failed/failed/signal"
	if resp := f.sys.Stop(context.Background(), 7); resp.OK {
		t.Fatal("a socket that failed is not a stopped socket")
	}
}

// TestDBManagerServiceStopLeavesSockets: the panel's start stops every
// instance and names no socket.
func TestDBManagerServiceStopLeavesSockets(t *testing.T) {
	f := newDBMFake(t, true, dbmMariaDB)
	f.states["celikpanel-dbmanager@7.service"] = "failed/failed/signal"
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
	f.sys.engines = func(context.Context) dbManagerEngines {
		return dbManagerEngines{MariaDB: true, PostgreSQL: true, List: dbmMariaDB.List}
	}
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
	record, _ := loadDBManagerRecord(f.sys.recordPath)
	if !record.AddressRules() {
		t.Fatal("the probe's verdict was not recorded")
	}
	// Not installed: an engine's operation renders nothing.
	g := newDBMFake(t, true, dbmMariaDB)
	if note := g.sys.renderAfterEngine(context.Background(), "postgresql"); note != "" || len(g.calls) != 0 {
		t.Fatal("rendered without the tool")
	}
}

func TestDBManagerRemoveStopsEverythingBeforeRemovingFiles(t *testing.T) {
	f := newDBMFake(t, true, dbmMariaDB)
	dbmInstalled(t, f)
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
	if resp := f.sys.Prepare(context.Background(), 7); resp.Code != dbmOff {
		t.Fatalf("%+v", resp)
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
