package main

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/dbmanagerpin"
	"github.com/alicelik/celikpanel/internal/hostcmd"
	"github.com/alicelik/celikpanel/internal/sitesandbox"
	"github.com/alicelik/celikpanel/internal/transport"
)

// The Agent's calls for the database tool's units
// (docs/DBMANAGER-JOIN-DESIGN.md §D.4, §D.5, §D.7, §D.10; slice S1, parts 3
// and 4).
//
//   - Install, Remove and Render write /etc/systemd/system. They run under the
//     server-wide service mutation lease as a recorded step (Install and
//     Remove are the catalogue's carried-program kind, inside
//     Agent.InstallService/UninstallService; Render runs at the end of an
//     engine's catalogue operation inside the lease that operation holds, and
//     in the first Prepare after an Agent start under a lease of its own taken
//     without waiting), then take the tool lock exclusively.
//   - Prepare, Stop and StopInstances change only transient unit state, under
//     the tool lock taken shared (Prepare never waits for it) and, where they
//     name one, the subscription's own lock. State only reads.
//   - The Agent's start writes nothing (dbManagerRendered starts false).
//   - With no carried program (every S1 build, dbmanagerpin), Install and
//     Prepare refuse with DBM_NOT_CARRIED before they write or start
//     anything and Render writes nothing; Stop, StopInstances and Remove
//     still work, for a return from a later release.
//
// Ajan'ın veritabanı aracı çağrıları: yazanlar sunucu çapındaki kira ve araç
// kilidi altında, geçici durumu değiştirenler paylaşılan kilit ve abonelik
// kilidi altında çalışır; Ajan'ın başlangıcı hiçbir şey yazmaz.

// The codes this file answers besides §C.7's (amendment of 9 December 2026).
const (
	dbmNotCarried          = "DBM_NOT_CARRIED"
	dbmNoEngine            = "DBM_NO_ENGINE"
	dbmInvalidSubscription = "DBM_INVALID_SUBSCRIPTION"
	dbmHostUnreadable      = "DBM_HOST_UNREADABLE"
	dbmOff                 = "DBM_OFF"
	dbmInstalling          = "DBM_INSTALLING"
	dbmRemoving            = "DBM_REMOVING"
	dbmPreparing           = "DBM_PREPARING"
	dbmProgramChanged      = "DBM_PROGRAM_CHANGED"
	dbmStaticAccount       = "DBM_STATIC_ACCOUNT_CONFLICT"
	dbmStopFailed          = "DBM_STOP_FAILED"
	dbmDidNotStart         = "DBM_DID_NOT_START"
	dbmStartUnknown        = "DBM_START_UNKNOWN"
)

// dbManagerSystem is everything the calls read or run on the host; tests
// supply their own, and no test starts a unit.
type dbManagerSystem struct {
	unitDir    string
	etcDir     string
	socketDir  string
	recordPath string
	program    string
	release    string
	systemctl  func(args ...string) ([]byte, error)
	caps       func(ctx context.Context) sitesandbox.Caps
	memTotal   func() (int, error)
	engines    func(ctx context.Context) dbManagerEngines
	probe      func(ctx context.Context) (string, string)
	carried    func() (dbmanagerpin.Carried, bool)
	// withLease runs fn under a fresh server-wide lease taken without
	// waiting; busy reports a lease held by another operation.
	withLease func(fn func(ctx context.Context) error) (busy bool, err error)
	now       func() time.Time
}

// dbManagerEngines is what Prepare step 6 read.
type dbManagerEngines struct {
	MariaDB    bool
	PostgreSQL bool
	List       []transport.DBManagerEngine
	Unreadable string
}

var dbManagerSys = productionDBManagerSystem()

func productionDBManagerSystem() *dbManagerSystem {
	return &dbManagerSystem{
		unitDir:    "/etc/systemd/system",
		etcDir:     "/etc",
		socketDir:  sitesandbox.DBManagerSocketDir,
		recordPath: dbManagerRecordPath,
		program:    sitesandbox.DBManagerProgram,
		release:    strings.TrimSpace(buildVersion),
		systemctl:  func(args ...string) ([]byte, error) { return appUnitSystemctl(args...) },
		caps:       sandboxCaps,
		memTotal:   readMemTotalMiB,
		engines:    readDBManagerEngines,
		probe:      runDBManagerProbe,
		carried:    dbmanagerpin.Current,
		withLease:  dbManagerWithOwnLease,
		now:        time.Now,
	}
}

// The tool lock and the per-subscription locks (§D.5, §D.10).
var (
	dbManagerTool     sync.RWMutex
	dbManagerHolder   atomic.Value // "install", "remove" or "render" while held exclusively
	dbManagerRendered atomic.Bool  // a Render ran since this Agent started
	dbManagerSubsMu   sync.Mutex
	dbManagerSubs     = map[int64]*sync.Mutex{}
)

func dbManagerSubLock(sub int64) *sync.Mutex {
	dbManagerSubsMu.Lock()
	defer dbManagerSubsMu.Unlock()
	if dbManagerSubs[sub] == nil {
		dbManagerSubs[sub] = &sync.Mutex{}
	}
	return dbManagerSubs[sub]
}

// dbManagerBusyCode is Prepare's refusal while the tool lock is held
// exclusively: what holds it decides the code.
func dbManagerBusyCode() string {
	switch dbManagerHolder.Load() {
	case "install":
		return dbmInstalling
	case "remove":
		return dbmRemoving
	}
	return dbmPreparing
}

func dbmRefuse(code, kind, format string, args ...any) transport.DBManagerResponse {
	return transport.DBManagerResponse{Code: code, Kind: kind, Detail: fmt.Sprintf(format, args...)}
}

func (s *dbManagerSystem) path(name string) string { return filepath.Join(s.unitDir, name) }

func (s *dbManagerSystem) socketFile(which string, sub int64) string {
	return filepath.Join(s.socketDir, strconv.FormatInt(sub, 10)+"-"+which+".sock")
}

// texts renders the four files for this host: its systemd, its memory, the
// engines present and the last proven probe verdict.
func (s *dbManagerSystem) texts(ctx context.Context, carried dbmanagerpin.Carried, engines dbManagerEngines, record sitesandbox.DBManagerRecord) ([]dbManagerFile, sitesandbox.DBManagerNetwork, error) {
	network := sitesandbox.DBManagerNetwork{PostgreSQL: engines.PostgreSQL, AddressRules: record.AddressRules()}
	caps := s.caps(ctx)
	service, err := sitesandbox.DBManagerServiceText(caps, carried.LargeAnswers, carried.MemoryMaxMiB, network)
	if err != nil {
		return nil, network, err
	}
	mem, err := s.memTotal()
	if err != nil {
		return nil, network, fmt.Errorf("the server's memory could not be read: %v", err)
	}
	slice, err := sitesandbox.DBManagerSliceText(mem, carried.MemoryMaxMiB)
	if err != nil {
		return nil, network, err
	}
	httpSocket, _ := sitesandbox.DBManagerSocketText("http")
	controlSocket, _ := sitesandbox.DBManagerSocketText("control")
	return []dbManagerFile{
		{Path: s.path(sitesandbox.DBManagerServiceTemplate), Body: service},
		{Path: s.path(sitesandbox.DBManagerSocketTemplate("http", "")), Body: httpSocket},
		{Path: s.path(sitesandbox.DBManagerSocketTemplate("control", "")), Body: controlSocket},
		{Path: s.path(sitesandbox.DBManagerSlice), Body: slice},
	}, network, nil
}

// fileNames are the four files' paths, for removal and reading.
func (s *dbManagerSystem) fileNames() []dbManagerFile {
	var out []dbManagerFile
	for _, name := range sitesandbox.DBManagerUnitFiles() {
		out = append(out, dbManagerFile{Path: s.path(name)})
	}
	return out
}

// installed says whether the tool is installed: CelikPanel sealed its files.
func (s *dbManagerSystem) installed(record sitesandbox.DBManagerRecord) bool {
	for _, f := range s.fileNames() {
		if record.HasSeals(f.Path) {
			return true
		}
	}
	return false
}

func fileStates(states []dbManagerFileState) []transport.DBManagerFileState {
	out := make([]transport.DBManagerFileState, len(states))
	for i, st := range states {
		out[i] = transport.DBManagerFileState{Path: st.Path, State: st.State, Outcome: st.Outcome, Detail: st.Detail}
	}
	return out
}

// write is Install (create) and Render under the tool lock held exclusively:
// the probe where PostgreSQL is present, the render, the seal rule, and the
// stops a changed template needs (§D.7, §D.10).
func (s *dbManagerSystem) write(ctx context.Context, create bool) transport.DBManagerResponse {
	carried, ok := s.carried()
	if !ok || !carried.Valid() {
		return dbmRefuse(dbmNotCarried, transport.DBManagerKindPrerequisite, "this build of CelikPanel carries no database tool program; nothing was written")
	}
	record, err := loadDBManagerRecord(s.recordPath)
	if err != nil {
		return dbmRefuse(dbmHostUnreadable, transport.DBManagerKindVerified, "%v", err)
	}
	if !create && !s.installed(record) {
		return transport.DBManagerResponse{OK: true, Detail: "the database tool is not installed; nothing was written"}
	}
	engines := s.engines(ctx)
	if engines.Unreadable != "" {
		return dbmRefuse(dbmHostUnreadable, transport.DBManagerKindUnknown, "the database engines could not be read: %s", engines.Unreadable)
	}
	if create && !engines.MariaDB && !engines.PostgreSQL {
		return dbmRefuse(dbmNoEngine, transport.DBManagerKindPrerequisite, "the database tool needs MariaDB or PostgreSQL on this server")
	}
	at := s.now().UTC().Format(time.RFC3339)
	if engines.PostgreSQL {
		verdict, evidence := s.probe(ctx)
		if record, err = updateDBManagerRecord(s.recordPath, func(r *sitesandbox.DBManagerRecord) bool {
			r.SetProbe(verdict, evidence, at)
			return true
		}); err != nil {
			return dbmRefuse(dbmHostUnreadable, transport.DBManagerKindVerified, "%v", err)
		}
	}
	files, _, err := s.texts(ctx, carried, engines, record)
	if err != nil {
		return dbmRefuse(dbmHostUnreadable, transport.DBManagerKindVerified, "%v", err)
	}
	states, changed, err := applyDBManagerFiles(s.recordPath, files, s.release, at, create)
	resp := transport.DBManagerResponse{OK: err == nil, Files: fileStates(states)}
	resp.Probe, resp.ProbeProven, resp.ProbeEvidence = record.Probe.Last, record.Probe.Proven, record.Probe.Evidence
	if err != nil {
		resp.Code, resp.Kind, resp.Detail = dbmHostUnreadable, transport.DBManagerKindVerified, err.Error()
		return resp
	}
	if !changed {
		return resp
	}
	if out, err := s.systemctl("daemon-reload"); err != nil {
		return dbmRefuse(dbmHostUnreadable, transport.DBManagerKindVerified, "systemctl daemon-reload: %v: %s", err, bytes.TrimSpace(out))
	}
	if create {
		return resp
	}
	// Socket settings apply only when a socket starts: a rewritten socket
	// template stops every subscription's sockets and instances; a rewritten
	// service template stops the instances, so their next start uses it.
	sockets, service := false, false
	for i, st := range states {
		if st.Outcome != "written" {
			continue
		}
		switch filepath.Base(files[i].Path) {
		case sitesandbox.DBManagerServiceTemplate:
			service = true
		case sitesandbox.DBManagerSocketTemplate("http", ""), sitesandbox.DBManagerSocketTemplate("control", ""):
			sockets = true
		}
	}
	switch {
	case sockets:
		if err := s.stopAll(true); err != nil {
			resp.OK, resp.Code, resp.Kind, resp.Detail = false, dbmStopFailed, transport.DBManagerKindVerified, err.Error()
		}
	case service:
		if err := s.stopAll(false); err != nil {
			resp.OK, resp.Code, resp.Kind, resp.Detail = false, dbmStopFailed, transport.DBManagerKindVerified, err.Error()
		}
	}
	return resp
}

// dbManagerPatterns are the unit patterns of every instance.
var dbManagerPatterns = struct{ services, sockets []string }{
	services: []string{"celikpanel-dbmanager@*.service"},
	sockets:  []string{"celikpanel-dbmanager-http@*.socket", "celikpanel-dbmanager-control@*.socket"},
}

// dbManagerStopped is the one place that decides whether a unit is stopped
// after OUR stop (decision of 8 December 2026, design §D.2): inactive, or a
// service that ended with Result=signal. Under PrivatePIDs=yes on systemd
// 257 a stop of the one-process unit sends SIGTERM and SIGKILL at once, so
// the kill is how our stop ends it: a successful stop, never a failure the
// screens show.
func dbManagerStopped(u transport.DBManagerUnit) bool {
	if u.ActiveState == "inactive" {
		return true
	}
	return u.ActiveState == "failed" && u.Result == "signal" && strings.HasSuffix(u.Unit, ".service")
}

// unitStates reads ActiveState, SubState and Result of units.
func (s *dbManagerSystem) unitStates(units ...string) ([]transport.DBManagerUnit, error) {
	var out []transport.DBManagerUnit
	for _, unit := range units {
		raw, err := s.systemctl("show", unit, "-p", "ActiveState,SubState,Result")
		if err != nil {
			return out, fmt.Errorf("systemctl show %s: %v", unit, err)
		}
		p := sitesandbox.ParseShow(string(raw))
		out = append(out, transport.DBManagerUnit{Unit: unit, ActiveState: p["ActiveState"], SubState: p["SubState"], Result: p["Result"]})
	}
	return out, nil
}

// settle confirms a stop: every unit stopped by dbManagerStopped; a service
// that ended by our signal is reset so it is not left "failed".
func (s *dbManagerSystem) settle(units []transport.DBManagerUnit) error {
	var still []string
	for _, u := range units {
		if !dbManagerStopped(u) {
			still = append(still, u.Unit+" "+u.ActiveState+"/"+u.Result)
			continue
		}
		if u.ActiveState == "failed" {
			_, _ = s.systemctl("reset-failed", u.Unit)
		}
	}
	if len(still) > 0 {
		return fmt.Errorf("not stopped: %s", strings.Join(still, ", "))
	}
	return nil
}

// listed are the loaded units matching the patterns (systemctl list-units).
func (s *dbManagerSystem) listed(patterns []string) ([]string, error) {
	args := append([]string{"list-units", "--all", "--plain", "--no-legend", "--no-pager"}, patterns...)
	raw, err := s.systemctl(args...)
	if err != nil {
		return nil, fmt.Errorf("systemctl list-units: %v", err)
	}
	var out []string
	sc := bufio.NewScanner(bytes.NewReader(raw))
	for sc.Scan() {
		if f := strings.Fields(strings.TrimPrefix(strings.TrimSpace(sc.Text()), "●")); len(f) > 0 {
			out = append(out, f[0])
		}
	}
	return out, nil
}

// stopAll stops every instance (and, with sockets, every socket) and
// confirms it.
func (s *dbManagerSystem) stopAll(sockets bool) error {
	patterns := dbManagerPatterns.services
	if sockets {
		patterns = append(append([]string{}, patterns...), dbManagerPatterns.sockets...)
	}
	if out, err := s.systemctl(append([]string{"stop"}, patterns...)...); err != nil {
		return fmt.Errorf("systemctl stop: %v: %s", err, bytes.TrimSpace(out))
	}
	units, err := s.listed(patterns)
	if err != nil {
		return err
	}
	states, err := s.unitStates(units...)
	if err != nil {
		return err
	}
	return s.settle(states)
}

// Install is the carried-program install (§F): templates, slice, seals and
// probe, daemon-reload. The caller holds the catalogue's install step.
func (s *dbManagerSystem) Install(ctx context.Context) transport.DBManagerResponse {
	if _, ok := s.carried(); !ok {
		return dbmRefuse(dbmNotCarried, transport.DBManagerKindPrerequisite, "this build of CelikPanel carries no database tool program; nothing was written")
	}
	dbManagerTool.Lock()
	dbManagerHolder.Store("install")
	defer func() { dbManagerHolder.Store(""); dbManagerTool.Unlock() }()
	resp := s.write(ctx, true)
	if resp.OK {
		dbManagerRendered.Store(true)
	}
	return resp
}

// Remove stops every instance and socket, then removes CelikPanel's own
// files (a file the owner changed is kept and reported) and reloads. It works
// with no carried program. The caller holds the catalogue's removal step.
func (s *dbManagerSystem) Remove(context.Context) transport.DBManagerResponse {
	dbManagerTool.Lock()
	dbManagerHolder.Store("remove")
	defer func() { dbManagerHolder.Store(""); dbManagerTool.Unlock() }()
	if err := s.stopAll(true); err != nil {
		return dbmRefuse(dbmStopFailed, transport.DBManagerKindVerified, "%v; no file was removed", err)
	}
	states, err := removeDBManagerFiles(s.recordPath, s.fileNames())
	resp := transport.DBManagerResponse{OK: err == nil, Files: fileStates(states)}
	if err != nil {
		resp.Code, resp.Kind, resp.Detail = dbmHostUnreadable, transport.DBManagerKindVerified, err.Error()
		return resp
	}
	if out, err := s.systemctl("daemon-reload"); err != nil {
		return dbmRefuse(dbmHostUnreadable, transport.DBManagerKindVerified, "systemctl daemon-reload: %v: %s", err, bytes.TrimSpace(out))
	}
	return resp
}

// Render renders for the engines present (the end of an engine's catalogue
// operation, inside the lease that operation holds). wait false: the tool
// lock is tried, never waited for (the first Prepare's Render).
func (s *dbManagerSystem) Render(ctx context.Context, wait bool) transport.DBManagerResponse {
	if wait {
		dbManagerTool.Lock()
	} else if !dbManagerTool.TryLock() {
		return dbmRefuse(dbManagerBusyCode(), transport.DBManagerKindPrerequisite, "the database tool's files are being changed; try again in a moment")
	}
	dbManagerHolder.Store("render")
	defer func() { dbManagerHolder.Store(""); dbManagerTool.Unlock() }()
	resp := s.write(ctx, false)
	if resp.OK || resp.Code == dbmNotCarried {
		dbManagerRendered.Store(true)
	}
	return resp
}

// renderAfterEngine is the Render at the end of an engine's catalogue
// operation (§D.7, §D.10): it runs only where the tool is installed, and its
// result is a note for the operation's detail; the engine's own result
// stands.
func (s *dbManagerSystem) renderAfterEngine(ctx context.Context, serviceID string) string {
	if serviceID != "mariadb" && serviceID != "postgresql" {
		return ""
	}
	record, err := loadDBManagerRecord(s.recordPath)
	if err != nil || !s.installed(record) {
		return ""
	}
	resp := s.Render(ctx, true)
	if !resp.OK {
		return "the database tool's units were not rendered for the engines now present (" + resp.Code + ": " + resp.Detail + "); the next Open renders them"
	}
	return ""
}

// staticAccount says whether /etc/passwd or /etc/group names the instance's
// account: with DynamicUser= systemd would use that account instead. The
// files are read themselves, never the system's lookup, which would also
// return the running instance's dynamic account (§D.4 step 4).
func (s *dbManagerSystem) staticAccount(name string) (string, error) {
	for _, file := range []string{"passwd", "group"} {
		raw, err := os.ReadFile(filepath.Join(s.etcDir, file))
		if err != nil {
			return "", err
		}
		for _, line := range strings.Split(string(raw), "\n") {
			if field, _, _ := strings.Cut(line, ":"); field == name {
				return "/etc/" + file, nil
			}
		}
	}
	return "", nil
}

// read reads one subscription's three units back and applies §D.6's rule.
func (s *dbManagerSystem) read(ctx context.Context, sub int64, carried dbmanagerpin.Carried, engines dbManagerEngines, record sitesandbox.DBManagerRecord) ([]transport.DBManagerFinding, error) {
	caps := s.caps(ctx)
	network := sitesandbox.DBManagerNetwork{PostgreSQL: engines.PostgreSQL, AddressRules: record.AddressRules()}
	files, _, err := s.texts(ctx, carried, engines, record)
	if err != nil {
		return nil, err
	}
	changed := map[string]bool{}
	for _, f := range files {
		changed[f.Path] = inspectDBManagerFile(record, f).State == "owner"
	}
	reads := []struct {
		unit, template string
		props          []string
		expected       map[string]sitesandbox.Expectation
		socket         bool
	}{
		{sitesandbox.DBManagerInstanceUnit(sub), s.path(sitesandbox.DBManagerServiceTemplate), sitesandbox.DBManagerShowProperties(),
			sitesandbox.DBManagerExpected(caps, carried.LargeAnswers, carried.MemoryMaxMiB, network, sub), false},
		{sitesandbox.DBManagerInstanceSocket("http", sub), s.path(sitesandbox.DBManagerSocketTemplate("http", "")), sitesandbox.DBManagerSocketShowProperties(),
			sitesandbox.DBManagerSocketExpected("http", sub), true},
		{sitesandbox.DBManagerInstanceSocket("control", sub), s.path(sitesandbox.DBManagerSocketTemplate("control", "")), sitesandbox.DBManagerSocketShowProperties(),
			sitesandbox.DBManagerSocketExpected("control", sub), true},
	}
	var out []transport.DBManagerFinding
	for _, r := range reads {
		raw, err := s.systemctl("show", r.unit, "-p", strings.Join(r.props, ","))
		if err != nil {
			return out, fmt.Errorf("systemctl show %s: %v", r.unit, err)
		}
		show := sitesandbox.ParseShow(string(raw))
		dropIns := map[string]string{}
		for _, path := range strings.Fields(show["DropInPaths"]) {
			text, err := os.ReadFile(path)
			if err != nil {
				return out, fmt.Errorf("read the drop-in %s: %v", path, err)
			}
			dropIns[path] = string(text)
		}
		for _, f := range sitesandbox.AssessDBManagerUnit(sitesandbox.DBManagerUnitRead{
			Unit: r.unit, Show: show, Expected: r.expected, AllBreaking: r.socket,
			Template: r.template, TemplateChanged: changed[r.template], DropIns: dropIns,
		}) {
			out = append(out, transport.DBManagerFinding(f))
		}
	}
	return out, nil
}

// Prepare is §D.4's preparation of one subscription's sockets, run once per
// Open: it answers a typed state with the engines read.
func (s *dbManagerSystem) Prepare(ctx context.Context, sub int64) transport.DBManagerResponse {
	carried, ok := s.carried()
	if !ok || !carried.Valid() {
		return dbmRefuse(dbmNotCarried, transport.DBManagerKindPrerequisite, "this build of CelikPanel carries no database tool program; nothing was started")
	}
	if !sitesandbox.ValidDBManagerSubscription(sub) {
		return dbmRefuse(dbmInvalidSubscription, transport.DBManagerKindVerified, "a subscription is a positive whole number")
	}
	// The first Prepare after an Agent start renders first, under a lease of
	// its own taken without waiting (§D.5).
	if !dbManagerRendered.Load() {
		var rendered transport.DBManagerResponse
		busy, err := s.withLease(func(leaseCtx context.Context) error {
			rendered = s.Render(leaseCtx, false)
			return nil
		})
		switch {
		case busy:
			return dbmRefuse(dbmPreparing, transport.DBManagerKindPrerequisite, "another operation holds the server's changes; try again in a moment")
		case err != nil:
			return dbmRefuse(dbmStartUnknown, transport.DBManagerKindUnknown, "the database tool's files could not be rendered: %v", err)
		case !rendered.OK:
			return rendered
		}
	}
	if !dbManagerTool.TryRLock() {
		return dbmRefuse(dbManagerBusyCode(), transport.DBManagerKindPrerequisite, "the database tool's files are being changed; try again in a moment")
	}
	defer dbManagerTool.RUnlock()
	lock := dbManagerSubLock(sub)
	lock.Lock()
	defer lock.Unlock()

	record, err := loadDBManagerRecord(s.recordPath)
	if err != nil {
		return dbmRefuse(dbmHostUnreadable, transport.DBManagerKindVerified, "%v", err)
	}
	if !s.installed(record) {
		return dbmRefuse(dbmOff, transport.DBManagerKindPrerequisite, "the database tool is not installed on this server")
	}
	user := sitesandbox.DBManagerUser(sub)
	file, err := s.staticAccount(user)
	if err != nil {
		return dbmRefuse(dbmHostUnreadable, transport.DBManagerKindUnknown, "the account files could not be read: %v", err)
	}
	if file != "" {
		return dbmRefuse(dbmStaticAccount, transport.DBManagerKindVerified, "%s names the account %s, which the tool's instance needs", file, user)
	}
	raw, err := os.ReadFile(s.program)
	if err != nil {
		return dbmRefuse(dbmProgramChanged, transport.DBManagerKindVerified, "the program %s could not be read: %v", s.program, err)
	}
	if sha256HexOf(raw) != carried.ProgramSHA256 {
		return dbmRefuse(dbmProgramChanged, transport.DBManagerKindVerified, "the program %s is not the one this panel carries", s.program)
	}
	engines := s.engines(ctx)
	if engines.Unreadable != "" {
		return dbmRefuse(dbmHostUnreadable, transport.DBManagerKindUnknown, "the database engines could not be read: %s", engines.Unreadable)
	}
	findings, err := s.read(ctx, sub, carried, engines, record)
	if err != nil {
		return dbmRefuse(dbmHostUnreadable, transport.DBManagerKindUnknown, "%v", err)
	}
	resp := transport.DBManagerResponse{OK: true, Engines: engines.List, Findings: findings,
		Probe: record.Probe.Last, ProbeProven: record.Probe.Proven, ProbeEvidence: record.Probe.Evidence}
	for _, f := range findings {
		if f.Code == sitesandbox.DBMBreakingSetting {
			resp.OK, resp.Code, resp.Kind = false, sitesandbox.DBMBreakingSetting, transport.DBManagerKindVerified
			resp.Detail = fmt.Sprintf("the setting %s in %s stops the database tool from working", f.Setting, f.File)
			return resp
		}
	}
	units := []string{sitesandbox.DBManagerInstanceSocket("http", sub), sitesandbox.DBManagerInstanceSocket("control", sub), sitesandbox.DBManagerInstanceUnit(sub)}
	// A start limit hit before is cleared, so "try again" is true (§D.4 step 7).
	if out, err := s.systemctl(append([]string{"reset-failed"}, units...)...); err != nil && !bytes.Contains(out, []byte("not loaded")) {
		return dbmRefuse(dbmStartUnknown, transport.DBManagerKindUnknown, "systemctl reset-failed: %v: %s", err, bytes.TrimSpace(out))
	}
	if out, err := s.systemctl("start", units[0], units[1]); err != nil {
		states, _ := s.unitStates(units...)
		resp = dbmRefuse(dbmDidNotStart, transport.DBManagerKindVerified, "systemctl start: %v: %s", err, bytes.TrimSpace(out))
		resp.Units = states
		return resp
	}
	resp.Units, _ = s.unitStates(units...)
	return resp
}

// Stop is the real stop of one subscription (§D.4): both sockets and the
// service; RemoveOnStop= takes the socket files away. It is confirmed by the
// units' states and the files' absence.
func (s *dbManagerSystem) Stop(_ context.Context, sub int64) transport.DBManagerResponse {
	if !sitesandbox.ValidDBManagerSubscription(sub) {
		return dbmRefuse(dbmInvalidSubscription, transport.DBManagerKindVerified, "a subscription is a positive whole number")
	}
	dbManagerTool.RLock()
	defer dbManagerTool.RUnlock()
	lock := dbManagerSubLock(sub)
	lock.Lock()
	defer lock.Unlock()
	units := []string{sitesandbox.DBManagerInstanceSocket("http", sub), sitesandbox.DBManagerInstanceSocket("control", sub), sitesandbox.DBManagerInstanceUnit(sub)}
	if out, err := s.systemctl(append([]string{"stop"}, units...)...); err != nil {
		return dbmRefuse(dbmStopFailed, transport.DBManagerKindVerified, "systemctl stop: %v: %s", err, bytes.TrimSpace(out))
	}
	states, err := s.unitStates(units...)
	resp := transport.DBManagerResponse{OK: true, Units: states}
	if err == nil {
		err = s.settle(states)
	}
	if err == nil {
		for _, which := range []string{"http", "control"} {
			if _, statErr := os.Lstat(s.socketFile(which, sub)); statErr == nil {
				err = errors.New(s.socketFile(which, sub) + " is still there")
			}
		}
	}
	if err != nil {
		resp.OK, resp.Code, resp.Kind, resp.Detail = false, dbmStopFailed, transport.DBManagerKindVerified, err.Error()
	}
	return resp
}

// StopInstances stops every instance and leaves the sockets listening (the
// panel's start, §C.6).
func (s *dbManagerSystem) StopInstances(context.Context) transport.DBManagerResponse {
	dbManagerTool.RLock()
	defer dbManagerTool.RUnlock()
	if err := s.stopAll(false); err != nil {
		return dbmRefuse(dbmStopFailed, transport.DBManagerKindVerified, "%v", err)
	}
	return transport.DBManagerResponse{OK: true}
}

// State only reads: the files and the seal rule, the probe, and for a
// subscription its units and their settings read back.
func (s *dbManagerSystem) State(ctx context.Context, sub int64) transport.DBManagerResponse {
	record, err := loadDBManagerRecord(s.recordPath)
	if err != nil {
		return dbmRefuse(dbmHostUnreadable, transport.DBManagerKindVerified, "%v", err)
	}
	resp := transport.DBManagerResponse{OK: true, Probe: record.Probe.Last, ProbeProven: record.Probe.Proven, ProbeEvidence: record.Probe.Evidence}
	for _, f := range s.fileNames() {
		st := inspectDBManagerFile(record, f)
		if st.State == "ours" && !record.Sealed(f.Path, st.SHA256) {
			st.State = "owner"
		}
		resp.Files = append(resp.Files, transport.DBManagerFileState{Path: st.Path, State: st.State})
	}
	if !s.installed(record) {
		resp.Code, resp.Kind = dbmOff, transport.DBManagerKindPrerequisite
		return resp
	}
	carried, ok := s.carried()
	if !ok || !carried.Valid() {
		resp.Code, resp.Kind = dbmNotCarried, transport.DBManagerKindPrerequisite
		return resp
	}
	if sub == 0 {
		return resp
	}
	if !sitesandbox.ValidDBManagerSubscription(sub) {
		return dbmRefuse(dbmInvalidSubscription, transport.DBManagerKindVerified, "a subscription is a positive whole number")
	}
	engines := s.engines(ctx)
	resp.Engines = engines.List
	if resp.Findings, err = s.read(ctx, sub, carried, engines, record); err != nil {
		resp.Code, resp.Kind, resp.Detail = dbmHostUnreadable, transport.DBManagerKindUnknown, err.Error()
	}
	resp.Units, _ = s.unitStates(sitesandbox.DBManagerInstanceSocket("http", sub), sitesandbox.DBManagerInstanceSocket("control", sub), sitesandbox.DBManagerInstanceUnit(sub))
	return resp
}

// carriedSelectionRefusal: the carried-program kind (core.DBManagerComponent,
// §F) runs under the catalogue's own held step, the same claim as a package
// install (service_install or service_uninstall with the entry's id), with
// no package selection and no PHP version.
func carriedSelectionRefusal(req *InstallServiceRequest) string {
	if req.Package != "" || strings.TrimSpace(req.PHPVersion) != "" {
		return "the database tool comes with the panel; no package or version is chosen"
	}
	return ""
}

// dbManagerOutcomeText is a response in one line for the catalogue's detail:
// the code and its detail, or the files written.
func dbManagerOutcomeText(r transport.DBManagerResponse) string {
	if !r.OK {
		return strings.TrimSpace(r.Code + ": " + r.Detail)
	}
	var parts []string
	for _, f := range r.Files {
		parts = append(parts, filepath.Base(f.Path)+" "+f.Outcome)
	}
	if len(parts) == 0 {
		return r.Detail
	}
	return strings.Join(parts, ", ")
}

// DBManager is the Agent's RPC service "DBManager" (§D.5). Install and Remove
// are reached through the catalogue's carried-program kind and Render is the
// Agent's own (§D.7), so the service offers the calls the door makes.
type DBManager struct{}

// Prepare prepares a subscription's sockets.
func (DBManager) Prepare(req *transport.DBManagerRequest, resp *transport.DBManagerResponse) error {
	*resp = dbManagerSys.Prepare(context.Background(), dbmSub(req))
	return nil
}

// Stop stops a subscription's sockets and instance.
func (DBManager) Stop(req *transport.DBManagerRequest, resp *transport.DBManagerResponse) error {
	*resp = dbManagerSys.Stop(context.Background(), dbmSub(req))
	return nil
}

// StopInstances stops every instance and keeps the sockets.
func (DBManager) StopInstances(_ *transport.DBManagerRequest, resp *transport.DBManagerResponse) error {
	*resp = dbManagerSys.StopInstances(context.Background())
	return nil
}

// State reads the tool's state.
func (DBManager) State(req *transport.DBManagerRequest, resp *transport.DBManagerResponse) error {
	*resp = dbManagerSys.State(context.Background(), dbmSub(req))
	return nil
}

func dbmSub(req *transport.DBManagerRequest) int64 {
	if req == nil {
		return 0
	}
	return req.Subscription
}

// readMemTotalMiB reads MemTotal from /proc/meminfo.
func readMemTotalMiB() (int, error) {
	raw, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0, err
	}
	for _, line := range strings.Split(string(raw), "\n") {
		if rest, ok := strings.CutPrefix(line, "MemTotal:"); ok {
			f := strings.Fields(rest)
			if len(f) >= 1 {
				kb, err := strconv.Atoi(f[0])
				if err == nil && kb > 0 {
					return kb / 1024, nil
				}
			}
		}
	}
	return 0, errors.New("no MemTotal in /proc/meminfo")
}

// dbManagerDefaultMariaDBSocket is the distribution's default socket.
const dbManagerDefaultMariaDBSocket = "/run/mysqld/mysqld.sock"

// mariaDBConfiguredSocket reads the socket the engine is configured with, as
// its own my_print_defaults --mysqld prints the server's groups; the last
// value wins; with none it is the distribution's default.
var mariaDBConfiguredSocket = func(ctx context.Context) (string, error) {
	tool, err := exec.LookPath("my_print_defaults")
	if err != nil {
		return dbManagerDefaultMariaDBSocket, nil
	}
	readCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(readCtx, tool, "--mysqld")
	cmd.Env = dbManagerCommandEnvironment
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", hostcmd.Fail("my_print_defaults", stderr.Bytes(), err, nil)
	}
	return lastMariaDBSocket(string(out)), nil
}

func lastMariaDBSocket(out string) string {
	socket := dbManagerDefaultMariaDBSocket
	for _, line := range strings.Split(out, "\n") {
		if value, ok := strings.CutPrefix(strings.TrimSpace(line), "--socket="); ok && value != "" {
			socket = value
		}
	}
	return socket
}

// readDBManagerEngines reads the engines present: MariaDB with its socket,
// and every PostgreSQL cluster with its port (Prepare step 6).
func readDBManagerEngines(ctx context.Context) dbManagerEngines {
	var out dbManagerEngines
	agent := &Agent{}
	if svc := core.GetManagedServiceByID("mariadb"); svc != nil && agent.serviceInstalled(svc) {
		out.MariaDB = true
		socket, err := mariaDBConfiguredSocket(ctx)
		if err != nil {
			out.Unreadable = err.Error()
			return out
		}
		e := transport.DBManagerEngine{Engine: "mariadb", Socket: socket, SocketProblem: sitesandbox.DBManagerSocketHidden(socket)}
		if e.SocketProblem == "" {
			if info, err := os.Stat(socket); err != nil {
				e.SocketProblem = "missing"
			} else if info.Mode()&os.ModeSocket == 0 {
				e.SocketProblem = "not a socket"
			}
		}
		out.List = append(out.List, e)
	}
	if svc := core.GetManagedServiceByID("postgresql"); svc != nil && agent.serviceInstalled(svc) {
		out.PostgreSQL = true
		readCtx, cancel := context.WithTimeout(ctx, pgReadBound)
		text, err := defaultPGClusterHost().lsclusters(readCtx)
		cancel()
		if err != nil && !errors.Is(err, errPGLsclustersMissing) {
			out.Unreadable = "pg_lsclusters: " + boundedText(err.Error(), 120)
			return out
		}
		clusters := parsePGLsClusters(text)
		sort.Slice(clusters, func(i, j int) bool { return clusters[i].Port < clusters[j].Port })
		for _, c := range clusters {
			out.List = append(out.List, transport.DBManagerEngine{Engine: "postgresql", Version: c.Version, Cluster: c.Name, Port: c.Port, Online: c.Online})
		}
	}
	return out
}

// serviceMutationStepDBManagerRender is the first Prepare's own Render step.
const (
	serviceMutationStepDBManagerRender serviceMutationStepMethod = "DBManager.Render"
	dbManagerRenderKind                                          = "dbmanager-render"
	dbManagerRenderTarget                                        = "dbmanager"
)

// dbManagerWithOwnLease runs fn under a fresh server-wide lease of its own,
// as the panel certificate's activation does (panel_cert_reconcile.go): taken
// without waiting, held with a heartbeat, finished with its outcome.
func dbManagerWithOwnLease(fn func(ctx context.Context) error) (bool, error) {
	manager, err := agentServiceMutationManager()
	if err != nil {
		if errors.Is(err, errServiceMutationHostBusy) {
			return true, nil
		}
		return false, err
	}
	requestID, err := newMutationOwnerID()
	if err != nil {
		return false, err
	}
	ownerID, err := newMutationOwnerID()
	if err != nil {
		return false, err
	}
	if _, err := manager.begin(&ServiceMutationBeginRequest{RequestID: requestID, OwnerID: ownerID, Kind: dbManagerRenderKind, Target: dbManagerRenderTarget}); err != nil {
		if errors.Is(err, errServiceMutationBusy) || errors.Is(err, errServiceMutationHostBusy) {
			return true, nil
		}
		return false, err
	}
	finish := func(err error) error {
		req := &ServiceMutationFinishRequest{RequestID: requestID, OwnerID: ownerID, Success: err == nil}
		if err != nil {
			req.FailureCode, req.Message = "dbmanager_render_failed", boundedText(err.Error(), 200)
		}
		_, finishErr := manager.finish(req)
		return errors.Join(err, finishErr)
	}
	stepCtx, finishStep, err := manager.acquireStep(ServiceMutationBinding{MutationRequestID: requestID, MutationOwnerID: ownerID},
		newServiceMutationStepClaim(serviceMutationStepDBManagerRender, dbManagerRenderTarget, "", "render"))
	if err != nil {
		return false, finish(err)
	}
	done := make(chan struct{})
	go func() {
		ticker := time.NewTicker(serviceMutationLeaseDuration / 3)
		defer ticker.Stop()
		for {
			select {
			case <-done:
				return
			case <-ticker.C:
				_, _ = manager.heartbeat(&ServiceMutationHeartbeatRequest{RequestID: requestID, OwnerID: ownerID, Phase: dbManagerRenderKind})
			}
		}
	}()
	runErr := fn(stepCtx)
	close(done)
	finishStep()
	return false, finish(runErr)
}
