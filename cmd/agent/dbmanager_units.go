package main

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/dbmanagerpin"
	"github.com/alicelik/celikpanel/internal/hostcmd"
	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/sitesandbox"
	"github.com/alicelik/celikpanel/internal/transport"
)

// The Agent's calls for the database tool's units
// (docs/DBMANAGER-JOIN-DESIGN.md §D.4, §D.5, §D.7, §D.10; slice S1, parts 3
// and 4, and its fix round 1).
//
//   - Install, Remove and Render write /etc/systemd/system. They run under the
//     server-wide service mutation lease as a recorded step (Install and
//     Remove are the catalogue's carried-program kind, inside
//     Agent.InstallService/UninstallService; Render runs at the end of an
//     engine's catalogue operation inside the lease that operation holds, and
//     in a Prepare that finds a Render owed under a lease of its own taken
//     without waiting), then take the tool lock exclusively.
//   - What a write owes afterwards (daemon-reload, and the stops a changed
//     template needs) is recorded before its first file is written and
//     cleared only when done, so a failed reload, a failed stop or a crash is
//     made good by the next Install, Render, Remove or Open.
//   - Prepare, Stop and StopInstances change only transient unit state, under
//     the tool lock taken shared (Prepare never waits for it) and, where they
//     name one, the subscription's own lock. State only reads.
//   - The Agent's start writes nothing (dbManagerRendered starts false).
//   - With no carried program (a build without the release's carrying step:
//     make build, the tests, a source install; dbmanagerpin), Install and
//     Prepare refuse with DBM_NOT_CARRIED before they write or start anything
//     and Render writes nothing; Stop, StopInstances and Remove still work,
//     for a return from a later release. A release build carries the
//     program; there no panel route offers Install (the catalogue hides the
//     tool and the install routes refuse its id), so the tool stays not
//     installed and the door, which binds only when State reads it
//     installed, stays shut.
//
// Ajan'ın veritabanı aracı çağrıları: yazanlar sunucu çapındaki kira ve araç
// kilidi altında, geçici durumu değiştirenler paylaşılan kilit ve abonelik
// kilidi altında çalışır; Ajan'ın başlangıcı hiçbir şey yazmaz. Bir yazmanın
// borçlu kaldığı yeniden yükleme ve durdurmalar kayda yazılır ve ancak
// yapıldıklarında silinir.

// The codes this file answers besides §C.7's (amendments of 9 December 2026).
// Each code always has the same kind (D-024): dbmCodeKind.
const (
	dbmNotCarried          = "DBM_NOT_CARRIED"
	dbmNoEngine            = "DBM_NO_ENGINE"
	dbmInvalidSubscription = "DBM_INVALID_SUBSCRIPTION"
	dbmRecordUnreadable    = "DBM_RECORD_UNREADABLE"
	dbmHostUnreadable      = "DBM_HOST_UNREADABLE"
	dbmOff                 = "DBM_OFF"
	dbmPartlyInstalled     = "DBM_PARTLY_INSTALLED"
	dbmInstalling          = "DBM_INSTALLING"
	dbmRemoving            = "DBM_REMOVING"
	dbmPreparing           = "DBM_PREPARING"
	dbmProgramChanged      = "DBM_PROGRAM_CHANGED"
	dbmProgramMissing      = "DBM_PROGRAM_MISSING"
	dbmStaticAccount       = "DBM_STATIC_ACCOUNT_CONFLICT"
	dbmStopFailed          = "DBM_STOP_FAILED"
	dbmStopUnknown         = "DBM_STOP_UNKNOWN"
	dbmDidNotStart         = "DBM_DID_NOT_START"
	dbmStartUnknown        = "DBM_START_UNKNOWN"
	dbmWriteFailed         = "DBM_WRITE_FAILED"
	dbmReloadFailed        = "DBM_RELOAD_FAILED"
	dbmRenderFailed        = "DBM_RENDER_FAILED"
	dbmLeaseUnknown        = "DBM_LEASE_UNKNOWN"
	dbmReducedProtection   = "DBM_REDUCED_PROTECTION"
	dbmProtectionUnknown   = "DBM_PROTECTION_UNKNOWN"
	dbmOwnerFile           = "DBM_OWNER_FILE"
	dbmRunsWithoutTemplate = "DBM_RUNS_WITHOUT_TEMPLATE"
	// dbmUnitFailed (fix round 3 after the real-system step, D2): State's and
	// Prepare's finding for a failed unit of a subscription's instance.
	dbmUnitFailed = "DBM_UNIT_FAILED"
	// dbmNoMailBlock (fix round 1 of part D, 11 December 2026): this server
	// verifiably cannot hold the SMTP block, so the instances get no network
	// and the tool is not opened for PostgreSQL databases (a PostgreSQL
	// engine's Closed); MariaDB databases open as before.
	dbmNoMailBlock = "DBM_NO_MAIL_BLOCK"
)

// dbmCodeKind is the one kind of every code the Agent answers or finds
// (D-024: verified failure, unmet prerequisite, unknown result).
var dbmCodeKind = map[string]string{
	dbmNotCarried:                  transport.DBManagerKindPrerequisite,
	dbmNoEngine:                    transport.DBManagerKindPrerequisite,
	dbmInvalidSubscription:         transport.DBManagerKindVerified,
	dbmRecordUnreadable:            transport.DBManagerKindVerified,
	dbmHostUnreadable:              transport.DBManagerKindUnknown,
	dbmOff:                         transport.DBManagerKindPrerequisite,
	dbmPartlyInstalled:             transport.DBManagerKindPrerequisite,
	dbmInstalling:                  transport.DBManagerKindPrerequisite,
	dbmRemoving:                    transport.DBManagerKindPrerequisite,
	dbmPreparing:                   transport.DBManagerKindPrerequisite,
	dbmProgramChanged:              transport.DBManagerKindVerified,
	dbmProgramMissing:              transport.DBManagerKindVerified,
	dbmStaticAccount:               transport.DBManagerKindVerified,
	dbmStopFailed:                  transport.DBManagerKindVerified,
	dbmStopUnknown:                 transport.DBManagerKindUnknown,
	dbmDidNotStart:                 transport.DBManagerKindVerified,
	dbmStartUnknown:                transport.DBManagerKindUnknown,
	dbmWriteFailed:                 transport.DBManagerKindVerified,
	dbmReloadFailed:                transport.DBManagerKindVerified,
	dbmRenderFailed:                transport.DBManagerKindVerified,
	dbmLeaseUnknown:                transport.DBManagerKindUnknown,
	dbmReducedProtection:           transport.DBManagerKindVerified,
	dbmProtectionUnknown:           transport.DBManagerKindUnknown,
	dbmOwnerFile:                   transport.DBManagerKindVerified,
	dbmRunsWithoutTemplate:         transport.DBManagerKindVerified,
	dbmUnitFailed:                  transport.DBManagerKindVerified,
	dbmNoMailBlock:                 transport.DBManagerKindPrerequisite,
	sitesandbox.DBMBreakingSetting: transport.DBManagerKindVerified,
	sitesandbox.DBMUnitsDiffer:     transport.DBManagerKindUnknown,
	sitesandbox.DBMTemplateChanged: transport.DBManagerKindVerified,
	sitesandbox.DBMReducedByOwner:  transport.DBManagerKindVerified,
	sitesandbox.DBMOwnerSetting:    transport.DBManagerKindVerified,
	dbmSettingUnread:               transport.DBManagerKindUnknown,
	dbmSettingsMore:                transport.DBManagerKindUnknown,
}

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
	// version is the carried release's version, as the pin names it.
	version func() string
	// withLease runs fn under a fresh server-wide lease taken without
	// waiting; busy reports a lease held by another operation. fn's error
	// is the step's recorded outcome.
	withLease func(fn func(ctx context.Context) error) (busy bool, err error)
	now       func() time.Time
	// egress puts the sandbox helper and the SMTP block's native files in
	// place (part D): run before a service template that names them is
	// written.
	egress func(ctx context.Context, caps sitesandbox.Caps) error
	// Fix round 1 of part D. capsFresh reads the host's answer anew, past
	// the one-minute cache (nil: caps); tableLoaded says whether the SMTP
	// block's table is loaded now (nil: not known, read as no);
	// keptGuard names the block's guard when it is a file of the server
	// owner's that lacks the tool's part, with CelikPanel's text beside it
	// when that is there (nil: none).
	capsFresh   func(ctx context.Context) sitesandbox.Caps
	tableLoaded func(ctx context.Context) bool
	keptGuard   func() (path, pending string)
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
		version:    dbmanagerpin.Version,
		withLease:  dbManagerWithOwnLease,
		now:        time.Now,
		egress:     ensureDBManagerEgress,
		capsFresh: func(ctx context.Context) sitesandbox.Caps {
			resetSandboxCapsCache()
			return sandboxCaps(ctx)
		},
		tableLoaded: dbManagerTableLoaded,
		keptGuard:   dbManagerKeptGuard,
	}
}

// dbmAdminStep is a failure of putting the SMTP block's files in place that
// only the server's administrator can clear (fix round 1 of part D, review
// A minor 2): its text names the file and the step, and no "the same
// operation completes it" follows it.
type dbmAdminStep struct{ text string }

func (e *dbmAdminStep) Error() string { return e.text }

// ensureDBManagerEgress puts the sandbox helper's copy and the SMTP block's
// files (the table, its guard and the guard's timer, started) in place, as
// every sandboxed write does before it writes a unit that names them
// (runtime_apps.go). A server where no site program ever ran has neither, and
// an instance whose helper line names a missing helper would never start.
// The bind templates are not needed by the tool and are not written here.
//
// Fix round 1 of part D (review A minor 2): the copy at the helper's path
// must then be this Agent's own (the ledger's rule: CelikPanel's own older
// copy is replaced by ensureSandboxHelperBinary, a file of the server
// owner's is kept). A kept copy, an older copy CelikPanel has no record of,
// or a ledger that cannot be read refuses, so no template that names the
// helper is written over a helper that may refuse the instance's name.
func ensureDBManagerEgress(_ context.Context, caps sitesandbox.Caps) error {
	sandboxHelperMu.Lock()
	err := ensureSandboxHelperBinary()
	self := sandboxHelperSelfSum
	sandboxHelperMu.Unlock()
	if err != nil {
		return err
	}
	if err := dbManagerHelperIsOurs(filepath.Join(sandboxEgressDir, sitesandbox.HelperName), self); err != nil {
		return err
	}
	return ensureSandboxEgress(caps)
}

// dbManagerHelperIsOurs checks that the helper copy at path is this Agent's
// (digest self) and that the Agent's record of its files can be read.
func dbManagerHelperIsOurs(path, self string) error {
	if _, err := loadSandboxLedger(); err != nil {
		return &dbmAdminStep{text: fmt.Sprintf("the Agent's record of its sandbox files (%s) could not be read, so whether %s is CelikPanel's copy is not known: %v. The server's administrator checks or removes that record; the next Open tries again by itself", sandboxLedgerPath, path, err)}
	}
	sum, err := fileSHA256(path)
	if err != nil {
		return fmt.Errorf("%s could not be read: %v", path, err)
	}
	if self == "" || sum != self {
		return &dbmAdminStep{text: fmt.Sprintf("%s is not this release's copy of the sandbox helper (a file of the server owner's, or a copy CelikPanel has no record of), so it was kept as it is. The server's administrator moves it aside; the next Open then puts this release's copy in place by itself", path)}
	}
	return nil
}

// dbManagerTableLoaded says whether the SMTP block's table is loaded: its
// output chain names the set (as SandboxCapsV1 reads it).
func dbManagerTableLoaded(ctx context.Context) bool {
	out, err := sandboxRunner.Run(ctx, "", sitesandbox.NFT, "list", "chain", "inet", sitesandbox.EgressTable, "output")
	return err == nil && strings.Contains(string(out), "@"+sitesandbox.EgressSet)
}

// dbManagerGuardToolMark is a line of the guard's text that only a guard
// carrying the tool's part has (sitesandbox.EgressGuardScriptText).
const dbManagerGuardToolMark = "'celikpanel-dbmanager@*.service'"

// dbManagerKeptGuard names the SMTP block's guard when the file on disk is
// the server owner's (kept, never overwritten: D-022) and lacks the tool's
// part (fix round 1 of part D, review A minor 1), with CelikPanel's text
// beside it when ensureSandboxEgress left it there. It only reads.
func dbManagerKeptGuard() (string, string) {
	files, err := sandboxNativeFiles(false)
	if err != nil {
		return "", ""
	}
	for _, f := range files {
		if f.Kind != "sandbox_egress_guard" {
			continue
		}
		result, _, _ := services.InspectManagedSiteFile(f.managed(readSandboxLedger()[f.Path].RenderSHA256))
		switch result.State {
		case transport.SiteFileOwnerEdited, transport.SiteFileForeign, transport.SiteFileUnknownOrigin:
		default:
			return "", ""
		}
		raw, err := os.ReadFile(f.Path)
		if err != nil || strings.Contains(string(raw), dbManagerGuardToolMark) {
			return "", ""
		}
		return f.Path, result.PendingPath
	}
	return "", ""
}

// The SMTP block's answer for the tool's render (fix round 1 of part D,
// review B SHOULD FIX 1, and the planner's decision of 11 December 2026 that
// a server that verifiably cannot hold the block does not open the tool for
// PostgreSQL databases).
type dbmBlock struct {
	Caps   sitesandbox.Caps
	Answer string // sitesandbox.EgressHolds, EgressCannot or EgressUnknown
	Reason string
	// ByTemplate: the answer is unknown only because the tool's own template
	// still carries the block's lines.
	ByTemplate bool
}

// dbmBlockUnknownWords is the refusal of a write when whether the server can
// hold the SMTP block is not known: the reason, who acts, the next step, and
// that the next Open tries again by itself.
func dbmBlockUnknownWords(b dbmBlock) string {
	words := fmt.Sprintf("whether this server can hold the SMTP block, which keeps the database tool's instances away from the mail ports, could not be found out: %s. Nothing was written; the tool's files and instances stay as they are. "+
		"The server's administrator checks it with: nft -c -f %s (and nft list table inet %s); the next Open tries again by itself",
		b.Reason, sitesandbox.EgressFile, sitesandbox.EgressTable)
	if b.ByTemplate {
		words += ". If this server can no longer hold the block, turning the database tool off and on again lets the panel take that answer"
	}
	return words
}

// block is the host's answer, from the cache or read anew (fresh). A
// "cannot" while this server shows the block (its table is loaded, or the
// tool's sealed service template on disk carries the helper's lines) is no
// answer: a check that failed once must never take the block away. Without
// the unified hierarchy nothing of the block can work, so that "cannot"
// stands.
func (s *dbManagerSystem) block(ctx context.Context, record sitesandbox.DBManagerRecord, fresh bool) dbmBlock {
	caps := s.caps(ctx)
	if fresh && s.capsFresh != nil {
		caps = s.capsFresh(ctx)
	}
	answer, reason := caps.EgressAnswer()
	b := dbmBlock{Caps: caps, Answer: answer, Reason: reason}
	if answer == sitesandbox.EgressCannot && caps.CgroupV2 {
		if shown, template := s.blockShown(ctx, record); shown != "" {
			b.Answer, b.Reason, b.ByTemplate = sitesandbox.EgressUnknown, "the check answered that this server cannot hold it ("+reason+"), but "+shown, template
		}
	}
	return b
}

// dbmTemplateMark is the helper line's command as the service template
// writes it.
var dbmTemplateMark = "ExecStartPre=+" + sitesandbox.HelperCommand(sitesandbox.EgressAddArgs("celikpanel-dbmanager@%i.service"))

// blockShown says what on this server shows the block ("" for nothing), and
// whether that is the tool's own template alone.
func (s *dbManagerSystem) blockShown(ctx context.Context, record sitesandbox.DBManagerRecord) (string, bool) {
	if s.tableLoaded != nil && s.tableLoaded(ctx) {
		return "its table " + sitesandbox.EgressTable + " is loaded", false
	}
	path := s.path(sitesandbox.DBManagerServiceTemplate)
	if raw, err := os.ReadFile(path); err == nil && record.Sealed(path, sha256HexOf(raw)) && strings.Contains(string(raw), dbmTemplateMark) {
		return "the tool's template " + path + " still carries the block's lines from when this server held it", true
	}
	return "", false
}

// dbmRender is what the last successful write rendered from: the host's
// answer, and NoBlock when PostgreSQL is present but the server cannot hold
// the block, so the instances got no network.
type dbmRender struct {
	Caps    sitesandbox.Caps
	NoBlock bool
	Reason  string
}

// dbManagerLastRender is the last successful write's basis in this Agent's
// life (nil after its start, when the first Prepare renders first).
var dbManagerLastRender atomic.Pointer[dbmRender]

// basis is what the files on disk were rendered from: the last successful
// write's, or, before one in this Agent's life (State), the host's answer
// now from the cache.
func (s *dbManagerSystem) basis(ctx context.Context, record sitesandbox.DBManagerRecord, engines dbManagerEngines) dbmRender {
	if last := dbManagerLastRender.Load(); last != nil {
		return *last
	}
	b := s.block(ctx, record, false)
	return dbmRender{Caps: b.Caps, NoBlock: engines.PostgreSQL && b.Answer == sitesandbox.EgressCannot, Reason: b.Reason}
}

// dbmNetwork is the instances' network: PostgreSQL's, unless the server
// cannot hold the SMTP block (then none, as with MariaDB alone).
func dbmNetwork(engines dbManagerEngines, record sitesandbox.DBManagerRecord, noBlock bool) sitesandbox.DBManagerNetwork {
	return sitesandbox.DBManagerNetwork{PostgreSQL: engines.PostgreSQL && !noBlock, AddressRules: record.AddressRules()}
}

// closeWithoutBlock marks every PostgreSQL engine closed where the server
// cannot hold the block: the door refuses Open for those databases.
func closeWithoutBlock(list []transport.DBManagerEngine, noBlock bool) []transport.DBManagerEngine {
	if !noBlock {
		return list
	}
	out := append([]transport.DBManagerEngine(nil), list...)
	for i := range out {
		if out[i].Engine == "postgresql" {
			out[i].Closed = dbmNoMailBlock
		}
	}
	return out
}

// The tool lock and the per-subscription locks (§D.5, §D.10).
var (
	dbManagerTool     sync.RWMutex
	dbManagerHolder   atomic.Value // "install", "remove" or "render" while held exclusively
	dbManagerRendered atomic.Bool  // a Render succeeded since this Agent started
	dbManagerSubsMu   sync.Mutex
	dbManagerSubs     = map[int64]*sync.Mutex{}
)

// dbManagerRenderRetry bounds how often a Prepare takes the server-wide lease
// (and runs the probe) for a Render that keeps failing: once per this period
// (fix round 1, A minor 3); in between, a Prepare answers the last failure
// with the time of the next attempt, without the lease.
const dbManagerRenderRetry = time.Minute

var dbManagerRenderFailure struct {
	sync.Mutex
	at   time.Time
	resp transport.DBManagerResponse
}

func dbManagerRenderFailed(at time.Time, resp transport.DBManagerResponse) {
	dbManagerRenderFailure.Lock()
	defer dbManagerRenderFailure.Unlock()
	dbManagerRenderFailure.at, dbManagerRenderFailure.resp = at, resp
}

func dbManagerRenderSucceeded() {
	dbManagerRenderFailure.Lock()
	defer dbManagerRenderFailure.Unlock()
	dbManagerRenderFailure.at = time.Time{}
}

// dbManagerRecentRenderFailure is the last failed Prepare Render while it is
// younger than dbManagerRenderRetry.
func dbManagerRecentRenderFailure(now time.Time) (transport.DBManagerResponse, time.Time, bool) {
	dbManagerRenderFailure.Lock()
	defer dbManagerRenderFailure.Unlock()
	at := dbManagerRenderFailure.at
	if at.IsZero() || now.Sub(at) >= dbManagerRenderRetry || now.Before(at) {
		return transport.DBManagerResponse{}, time.Time{}, false
	}
	return dbManagerRenderFailure.resp, at.Add(dbManagerRenderRetry), true
}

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

// dbmKind is a code's one kind; a code the table does not hold is unknown.
func dbmKind(code string) string {
	if kind, ok := dbmCodeKind[code]; ok {
		return kind
	}
	return transport.DBManagerKindUnknown
}

func dbmRefuse(code, format string, args ...any) transport.DBManagerResponse {
	return transport.DBManagerResponse{Code: code, Kind: dbmKind(code), Detail: fmt.Sprintf(format, args...)}
}

// fail turns a response into a refusal with code, keeping what it carries.
func dbmFail(resp transport.DBManagerResponse, code, format string, args ...any) transport.DBManagerResponse {
	resp.OK, resp.Code, resp.Kind, resp.Detail = false, code, dbmKind(code), fmt.Sprintf(format, args...)
	return resp
}

func (s *dbManagerSystem) path(name string) string { return filepath.Join(s.unitDir, name) }

func (s *dbManagerSystem) socketFile(which string, sub int64) string {
	return filepath.Join(s.socketDir, strconv.FormatInt(sub, 10)+"-"+which+".sock")
}

// texts renders the four files for this host: its systemd, its memory, the
// engines present and the last proven probe verdict. On failure it answers
// the code: the server's memory unreadable is DBM_HOST_UNREADABLE, a render
// refused is DBM_RENDER_FAILED. noBlock: the server cannot hold the SMTP
// block, so the instances get no network (fix round 1 of part D).
func (s *dbManagerSystem) texts(caps sitesandbox.Caps, noBlock bool, carried dbmanagerpin.Carried, engines dbManagerEngines, record sitesandbox.DBManagerRecord) ([]dbManagerFile, string, error) {
	network := dbmNetwork(engines, record, noBlock)
	service, err := sitesandbox.DBManagerServiceText(caps, carried.LargeAnswers, carried.MemoryMaxMiB, network)
	if err != nil {
		return nil, dbmRenderFailed, err
	}
	mem, err := s.memTotal()
	if err != nil {
		return nil, dbmHostUnreadable, fmt.Errorf("the server's memory could not be read: %v", err)
	}
	slice, err := sitesandbox.DBManagerSliceText(mem, carried.MemoryMaxMiB)
	if err != nil {
		return nil, dbmRenderFailed, err
	}
	httpSocket, _ := sitesandbox.DBManagerSocketText("http")
	controlSocket, _ := sitesandbox.DBManagerSocketText("control")
	return []dbManagerFile{
		{Path: s.path(sitesandbox.DBManagerServiceTemplate), Body: service},
		{Path: s.path(sitesandbox.DBManagerSocketTemplate("http", "")), Body: httpSocket},
		{Path: s.path(sitesandbox.DBManagerSocketTemplate("control", "")), Body: controlSocket},
		{Path: s.path(sitesandbox.DBManagerSlice), Body: slice},
	}, "", nil
}

// fileNames are the four files' paths, for removal and reading.
func (s *dbManagerSystem) fileNames() []dbManagerFile {
	var out []dbManagerFile
	for _, name := range sitesandbox.DBManagerUnitFiles() {
		out = append(out, dbManagerFile{Path: s.path(name)})
	}
	return out
}

// The installation states (§D.7; fix round 1, B6).
const (
	dbmStateOff       = "off"
	dbmStateInstalled = "installed"
	dbmStatePartly    = "partly"
)

// dbmInstallation is what the record and the disk say of the tool.
type dbmInstallation struct {
	State string
	// Absent are the managed files that are not there: turning the tool on
	// writes them (fix round 2, SHOULD FIX 3).
	Absent []string
	// Foreign are the managed paths that hold a file that is not
	// CelikPanel's (no seal of that path: the server owner's own file, or
	// one he changed and Remove left with him) or not a regular file:
	// turning the tool on keeps it, so only the server's owner can complete
	// the tool, by moving it away.
	Foreign []string
}

// installation reads §D.7's state: "installed" is every one of the four
// files present and sealed; "off" is no seal at all; anything between is
// "partly". Seals are recorded before the files are written, so a crash
// between them reads "partly", never "installed" with a file absent. A
// partly installed tool always has a way out: Install writes an absent
// file, the server's owner moves a foreign one away, and Remove clears it.
func (s *dbManagerSystem) installation(record sitesandbox.DBManagerRecord) dbmInstallation {
	out := dbmInstallation{State: dbmStateOff}
	sealed := 0
	for _, f := range s.fileNames() {
		has := record.HasSeals(f.Path)
		if has {
			sealed++
		}
		info, err := os.Lstat(f.Path)
		switch {
		case errors.Is(err, os.ErrNotExist):
			out.Absent = append(out.Absent, f.Path)
		case err != nil || !info.Mode().IsRegular() || !has:
			out.Foreign = append(out.Foreign, f.Path)
		}
	}
	switch {
	case sealed == 0:
		out.Absent, out.Foreign = nil, nil
	case len(out.Absent) == 0 && len(out.Foreign) == 0:
		out.State = dbmStateInstalled
	default:
		out.State = dbmStatePartly
	}
	return out
}

// installedForDiscovery is the catalogue's installed question for the tool
// (core.EvidenceCarried, slice S3): true only when all four files are present
// and sealed; a partly installed tool is not installed (its door does not
// bind and its port is not let in). Fix round 1 of S3 (decision 3): a record
// that cannot be read reads "not installed" here, logged once per change, so
// the strict scans answer every other service and do not name the tool (its
// port leaves CelikPanel's firewall; every other rule stays), and the tool's
// own reading (State) carries DBM_RECORD_UNREADABLE.
func (s *dbManagerSystem) installedForDiscovery() (bool, error) {
	record, err := loadDBManagerRecord(s.recordPath)
	if err != nil {
		if !dbmDiscoveryUnreadable.Swap(true) {
			log.Printf("[dbmanager] the database tool's record could not be read, so the component scans read the tool as not installed until it can be read: %v", err)
		}
		return false, nil
	}
	if dbmDiscoveryUnreadable.Swap(false) {
		log.Printf("[dbmanager] the database tool's record can be read again")
	}
	return s.installation(record).State == dbmStateInstalled, nil
}

// dbmDiscoveryUnreadable: the scans' last reading of the record failed (the
// log line is written once per change).
var dbmDiscoveryUnreadable atomic.Bool

// carriedInstalled answers the strict scans' carried question for one
// catalogue id; swapped by tests. It is set in init: the production system
// itself reads installed services (readDBManagerEngines), so a package-level
// initializer would be an initialization cycle.
var carriedInstalled func(id string) (bool, error)

func init() {
	carriedInstalled = func(id string) (bool, error) {
		if id != core.DBManagerServiceID {
			return false, fmt.Errorf("%s is not a program the panel carries", id)
		}
		return dbManagerSys.installedForDiscovery()
	}
}

// refusal answers a state that is not "installed": nil when installed. The
// text says, for each kind of gap, what is true and who acts.
func (i dbmInstallation) refusal() *transport.DBManagerResponse {
	switch i.State {
	case dbmStateInstalled:
		return nil
	case dbmStatePartly:
		var parts []string
		if len(i.Absent) > 0 {
			parts = append(parts, fmt.Sprintf("%s %s missing, which turning the tool on again writes", strings.Join(i.Absent, ", "), plural(len(i.Absent), "is", "are")))
		}
		if len(i.Foreign) > 0 {
			parts = append(parts, fmt.Sprintf("%s %s not CelikPanel's (the server owner's own file, or one he changed); turning the tool on writes nothing while it is there, so the server's owner moves it away and then turns the tool on, which writes CelikPanel's text", strings.Join(i.Foreign, ", "), plural(len(i.Foreign), "is", "are")))
		}
		r := dbmRefuse(dbmPartlyInstalled, "the database tool is partly installed: %s; turning the tool off clears what is CelikPanel's and leaves the server owner's files where they are", strings.Join(parts, "; "))
		return &r
	}
	r := dbmRefuse(dbmOff, "the database tool is not installed on this server")
	return &r
}

// dbmOwnerFiles are the paths among files that hold a file of the server
// owner's (no seal of that path: his own file, or one he changed that Remove
// left with him) or one that is not a regular file. Install refuses with
// DBM_OWNER_FILE while one is there (fix round 2, SHOULD FIX 3), and State
// names them where the tool is off (fix round 3, lab defect 2): one rule for
// both, read from the four paths only.
func dbmOwnerFiles(record sitesandbox.DBManagerRecord, files []dbManagerFile) []string {
	var out []string
	for _, f := range files {
		if st := inspectDBManagerFile(record, f); st.State == "unreadable" || st.State == "owner" && !record.HasSeals(f.Path) {
			out = append(out, f.Path)
		}
	}
	return out
}

// dbmOwnerFileWords and dbmOwnerFileWay are DBM_OWNER_FILE's meaning: what is
// there, and who acts and how the tool goes on.
func dbmOwnerFileWords(paths []string) string {
	return fmt.Sprintf("%s %s a file of the server owner's, not CelikPanel's (or not a regular file); CelikPanel writes nothing over it",
		strings.Join(paths, ", "), plural(len(paths), "is", "are"))
}

const dbmOwnerFileWay = "the server's owner moves it away and then turns the tool on, which writes CelikPanel's text, or keeps it and leaves the tool off"

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

func fileStates(states []dbManagerFileState) []transport.DBManagerFileState {
	out := make([]transport.DBManagerFileState, len(states))
	for i, st := range states {
		out[i] = transport.DBManagerFileState{Path: st.Path, State: st.State, Outcome: st.Outcome, Detail: st.Detail}
	}
	return out
}

// write is Install (create) and Render under the tool lock held exclusively:
// the probe where PostgreSQL is present, the render, the seal rule, then the
// work the record says is owed: the reload and the stops a changed template
// needs (§D.7, §D.10). A Render where the tool is off does only owed work.
func (s *dbManagerSystem) write(ctx context.Context, create bool) transport.DBManagerResponse {
	carried, ok := s.carried()
	if !ok || !carried.Valid() {
		return dbmRefuse(dbmNotCarried, "this build of CelikPanel carries no database tool program; nothing was written")
	}
	record, err := loadDBManagerRecord(s.recordPath)
	if err != nil {
		return dbmRefuse(dbmRecordUnreadable, "%v", err)
	}
	if !create && s.installation(record).State == dbmStateOff {
		if record.Pending.Any() {
			return s.settlePending(transport.DBManagerResponse{OK: true, Detail: "the database tool is not installed; only the work an earlier change owed was done"})
		}
		return transport.DBManagerResponse{OK: true, Detail: "the database tool is not installed; nothing was written"}
	}
	engines := s.engines(ctx)
	if engines.Unreadable != "" {
		return dbmRefuse(dbmHostUnreadable, "the database engines could not be read: %s; nothing was written", engines.Unreadable)
	}
	if create && !engines.MariaDB && !engines.PostgreSQL {
		return dbmRefuse(dbmNoEngine, "the database tool needs MariaDB or PostgreSQL on this server")
	}
	// The SMTP block's answer (fix round 1 of part D): read anew when the
	// cache does not say "holds"; no answer writes nothing; "cannot" renders
	// the instances without a network and closes the tool for PostgreSQL
	// databases (dbmNoMailBlock).
	blk := dbmBlock{Caps: s.caps(ctx), Answer: sitesandbox.EgressHolds}
	if engines.PostgreSQL {
		if blk = s.block(ctx, record, false); blk.Answer != sitesandbox.EgressHolds {
			blk = s.block(ctx, record, true)
		}
		if blk.Answer == sitesandbox.EgressUnknown {
			return dbmRefuse(dbmHostUnreadable, "%s", dbmBlockUnknownWords(blk))
		}
	}
	noBlock := engines.PostgreSQL && blk.Answer == sitesandbox.EgressCannot
	at := s.now().UTC().Format(time.RFC3339)
	if engines.PostgreSQL {
		verdict, evidence := s.probe(ctx)
		if record, err = updateDBManagerRecord(s.recordPath, func(r *sitesandbox.DBManagerRecord) bool {
			r.SetProbe(verdict, evidence, at)
			return true
		}); err != nil {
			return dbmRefuse(dbmWriteFailed, "the probe's result could not be recorded: %v; no unit file was written", err)
		}
	}
	caps := blk.Caps
	files, code, err := s.texts(caps, noBlock, carried, engines, record)
	if err != nil {
		return dbmRefuse(code, "%v; no unit file was written", err)
	}
	// Install never writes over, or around, a file of the server owner's at
	// one of the four paths: it would keep it and leave the tool partly
	// installed for good (fix round 2, SHOULD FIX 3). A changed file at a
	// sealed path is the owner's change of CelikPanel's template (§D.6), not
	// this case.
	if create {
		if foreign := dbmOwnerFiles(record, files); len(foreign) > 0 {
			return dbmRefuse(dbmOwnerFile, "%s, so no unit file was written: %s", dbmOwnerFileWords(foreign), dbmOwnerFileWay)
		}
	}
	// The SMTP block (part D): a service template whose helper lines name the
	// sandbox helper and the block's table is written only once both are in
	// place, so no instance ever starts from it without them (its start would
	// be refused, fail closed, but the tool would not open).
	if len(sitesandbox.DBManagerEgressLines(caps, dbmNetwork(engines, record, noBlock))) > 0 {
		if s.egress == nil {
			return dbmRefuse(dbmWriteFailed, "the SMTP block's files could not be put in place: this Agent has no way to write them; no unit file was written")
		}
		if err := s.egress(ctx, caps); err != nil {
			var step *dbmAdminStep
			if errors.As(err, &step) {
				return dbmRefuse(dbmWriteFailed, "the SMTP block's files could not be put in place, so no unit file was written: %v", err)
			}
			return dbmRefuse(dbmWriteFailed, "the SMTP block's files (the sandbox helper, the table %s and its guard) could not be put in place: %v; no unit file was written, and the same operation completes it", sitesandbox.EgressFile, err)
		}
	}
	states, err := applyDBManagerFiles(s.recordPath, files, s.release, at, create)
	resp := transport.DBManagerResponse{OK: true, Files: fileStates(states)}
	resp.Probe, resp.ProbeProven, resp.ProbeEvidence = record.Probe.Last, record.Probe.Proven, record.Probe.Evidence
	if err != nil {
		if errors.Is(err, errDBManagerRecordUnreadable) {
			return dbmFail(resp, dbmRecordUnreadable, "%v", err)
		}
		return dbmFail(resp, dbmWriteFailed, "%v; the files above say what was written, and the same operation completes it", err)
	}
	// What the files on disk now are rendered from; a changed service
	// template (a network given or taken away) owes the instances' stop,
	// which settlePending does, as for an engine's change.
	dbManagerLastRender.Store(&dbmRender{Caps: caps, NoBlock: noBlock, Reason: blk.Reason})
	return s.settlePending(resp)
}

// settlePending does the work the record says is owed (DBManagerPending):
// daemon-reload, then the stops; it clears the mark only when every part is
// confirmed. resp is the answer so far; a failure turns it into a refusal
// that keeps what it carries.
func (s *dbManagerSystem) settlePending(resp transport.DBManagerResponse) transport.DBManagerResponse {
	record, err := loadDBManagerRecord(s.recordPath)
	if err != nil {
		return dbmFail(resp, dbmRecordUnreadable, "%v", err)
	}
	owed := record.Pending
	if !owed.Any() {
		return resp
	}
	if owed.Reload {
		if out, err := s.systemctl("daemon-reload"); err != nil {
			return dbmFail(resp, dbmReloadFailed, "systemctl daemon-reload: %v: %s; the unit files are written and the reload stays owed: the next change of the tool or Open does it", err, bytes.TrimSpace(out))
		}
	}
	// Socket settings apply only when a socket starts: a rewritten socket
	// template stops every subscription's sockets and instances; a rewritten
	// service template stops the instances, so their next start uses it.
	if owed.StopSockets || owed.StopInstances {
		stopped := s.stopAll(owed.StopSockets)
		resp.Found, resp.Units = stopped.Found, stopped.Units
		if stopped.Code != "" {
			return dbmFail(resp, stopped.Code, "%s; the stop stays owed: the next change of the tool or Open does it", stopped.Detail)
		}
	}
	if _, err := updateDBManagerRecord(s.recordPath, func(r *sitesandbox.DBManagerRecord) bool { return r.Settle() }); err != nil {
		return dbmFail(resp, dbmWriteFailed, "the owed work was done but could not be recorded as done: %v; it is done again next time", err)
	}
	return resp
}

// dbManagerPatterns are the unit patterns of every instance.
var dbManagerPatterns = struct{ services, sockets []string }{
	services: []string{"celikpanel-dbmanager@*.service"},
	sockets:  []string{"celikpanel-dbmanager-http@*.socket", "celikpanel-dbmanager-control@*.socket"},
}

// dbmUnitProperties are what a stop and Prepare read of a unit.
const dbmUnitProperties = "LoadState,ActiveState,SubState,Result,ControlGroup,NRestarts"

// dbmUnitRead is one unit as systemd showed it.
type dbmUnitRead struct {
	transport.DBManagerUnit
	ControlGroup string
}

// unitStates reads the units (one systemctl show each).
func (s *dbManagerSystem) unitStates(units ...string) ([]dbmUnitRead, error) {
	var out []dbmUnitRead
	for _, unit := range units {
		raw, err := s.systemctl("show", unit, "-p", dbmUnitProperties)
		if err != nil {
			return out, fmt.Errorf("systemctl show %s: %v: %s", unit, err, bytes.TrimSpace(raw))
		}
		p := sitesandbox.ParseShow(string(raw))
		if p["ActiveState"] == "" {
			return out, fmt.Errorf("systemctl show %s: no state shown", unit)
		}
		out = append(out, dbmUnitRead{DBManagerUnit: transport.DBManagerUnit{Unit: unit, LoadState: p["LoadState"],
			ActiveState: p["ActiveState"], SubState: p["SubState"], Result: p["Result"], Restarts: p["NRestarts"]}, ControlGroup: p["ControlGroup"]})
	}
	return out, nil
}

func dbmUnits(reads []dbmUnitRead) []transport.DBManagerUnit {
	out := make([]transport.DBManagerUnit, len(reads))
	for i, r := range reads {
		out[i] = r.DBManagerUnit
	}
	return out
}

// The verdicts of a stop on one unit (fix round 1, B2).
const (
	dbmStopped    = "stopped"
	dbmNotStopped = "not stopped"
	dbmStopUnread = "unknown"
)

func dbmRunning(state string) bool {
	switch state {
	case "active", "activating", "deactivating", "reloading", "refreshing":
		return true
	}
	return false
}

// dbManagerStopVerdict is the one place that decides what a stop did to one
// unit (decision of 8 December 2026, design §D.2; fix round 1, B2). before is
// the unit as this call found it (nil when it could not be read), after as
// it is now (nil when it could not be read). As a table:
//
//	after unreadable                                  -> unknown
//	after running (whether or not its file is found)  -> not stopped
//	after in any other state but inactive or failed   -> not stopped
//	after inactive or failed with a process left      -> not stopped
//	after not loaded (its file gone), inactive        -> stopped:
//	  found running (or with a process left)          -> "was running, stopped"
//	  found not running                               -> "nothing to stop"
//	  found unreadable                                -> said so
//	after inactive, no process in its cgroup          -> stopped
//	after failed, no process in its cgroup            -> stopped:
//	  failed, Result=signal, a service this call saw running
//	                                                  -> our stop (PrivatePIDs=yes on 257
//	                                                     sends SIGTERM and SIGKILL at once)
//	  failed, and already failed when this call came  -> found failed: its result is reported
//	  failed otherwise                                -> ended with its result: reported
//
// A unit that is not running is stopped whatever its last result: a crash,
// an out-of-memory kill or a start-limit hit before the stop never makes
// Remove refuse or StopInstances fail. A unit whose file is gone is judged
// by its state first: systemd keeps a running unit after its file is
// deleted and shows it "not-found" and still active (fix round 2, SHOULD FIX
// 1), so "not found" means nothing to stop only when it is not running and
// no process is left.
func dbManagerStopVerdict(before, after *dbmUnitRead) (verdict, note string) {
	gone := ""
	if after != nil && after.LoadState == "not-found" {
		gone = "; its unit file is gone"
	}
	switch {
	case after == nil:
		return dbmStopUnread, "its state could not be read"
	case dbmRunning(after.ActiveState):
		return dbmNotStopped, "still " + after.ActiveState + gone
	case after.ActiveState != "inactive" && after.ActiveState != "failed":
		return dbmNotStopped, "in the state " + after.ActiveState + gone
	case after.ControlGroup != "":
		return dbmNotStopped, "a process is left in " + after.ControlGroup + gone
	case after.LoadState == "not-found" && after.ActiveState == "inactive":
		// The words follow what this call found, not only the state after
		// the stop (fix round 3, lab defect 1): systemd lets a unit whose
		// file is gone go once it stops, so after the stop it reads "not
		// loaded" also when this call stopped it.
		switch {
		case before == nil:
			return dbmStopped, "not loaded and not running after the stop; its state before the stop could not be read"
		case dbmRunning(before.ActiveState):
			return dbmStopped, "was running, stopped; its unit file is gone"
		case before.ControlGroup != "":
			return dbmStopped, "a process was left in " + before.ControlGroup + ", stopped; its unit file is gone"
		}
		return dbmStopped, "not loaded: nothing to stop"
	case after.ActiveState == "inactive":
		return dbmStopped, ""
	}
	switch {
	case before != nil && before.ActiveState == "failed":
		return dbmStopped, "found failed before this stop (result " + before.Result + ")"
	case before != nil && dbmRunning(before.ActiveState) && after.Result == "signal" && strings.HasSuffix(after.Unit, ".service"):
		return dbmStopped, "ended by this stop's signal"
	case before != nil && dbmRunning(before.ActiveState):
		return dbmStopped, "ended during this stop with result " + after.Result
	}
	return dbmStopped, "failed with result " + after.Result
}

// dbmStopResult is a stop's answer: the units as found and after, and a
// code when not every unit is stopped.
type dbmStopResult struct {
	Found, Units []transport.DBManagerUnit
	Code, Detail string
}

// confirm applies the verdict to every unit, records each failed unit's
// evidence in the answer and the log, and only then resets the failed ones,
// so the next start is not refused.
func (s *dbManagerSystem) confirm(units []string, before, after map[string]*dbmUnitRead, stopOut string) dbmStopResult {
	var r dbmStopResult
	var still, unread []string
	for _, unit := range units {
		if b := before[unit]; b != nil {
			r.Found = append(r.Found, b.DBManagerUnit)
		}
		verdict, note := dbManagerStopVerdict(before[unit], after[unit])
		if a := after[unit]; a != nil {
			u := a.DBManagerUnit
			u.Note = note
			r.Units = append(r.Units, u)
		}
		switch verdict {
		case dbmNotStopped:
			still = append(still, unit+" ("+note+")")
		case dbmStopUnread:
			unread = append(unread, unit)
		}
	}
	for _, u := range r.Units {
		if u.ActiveState == "failed" {
			log.Printf("celikpanel-dbmanager: %s stopped; it was %s/%s with result %s%s (%s)", u.Unit, u.ActiveState, u.SubState, u.Result, dbmRestartsWords(u.Restarts), u.Note)
			_, _ = s.systemctl("reset-failed", u.Unit)
		}
	}
	tail := ""
	if stopOut != "" {
		tail = "; systemctl stop answered: " + stopOut
	}
	switch {
	case len(still) > 0:
		r.Code, r.Detail = dbmStopFailed, "not stopped: "+strings.Join(still, ", ")+tail
	case len(unread) > 0:
		r.Code, r.Detail = dbmStopUnknown, "whether "+strings.Join(unread, ", ")+" stopped could not be read"+tail
	}
	return r
}

func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

// readMap reads units into a map; a unit that cannot be read is absent.
func (s *dbManagerSystem) readMap(units []string) (map[string]*dbmUnitRead, error) {
	out := map[string]*dbmUnitRead{}
	var firstErr error
	for _, unit := range units {
		reads, err := s.unitStates(unit)
		if err != nil {
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		read := reads[0]
		out[unit] = &read
	}
	return out, firstErr
}

// dbmListedUnit is one line of systemctl list-units: the unit, its
// LoadState and its ActiveState.
type dbmListedUnit struct{ Unit, Load, Active string }

// listUnits are the units systemd holds that match the patterns (systemctl
// list-units --all), with their load and active states.
func (s *dbManagerSystem) listUnits(patterns []string) ([]dbmListedUnit, error) {
	args := append([]string{"list-units", "--all", "--plain", "--no-legend", "--no-pager"}, patterns...)
	raw, err := s.systemctl(args...)
	if err != nil {
		return nil, fmt.Errorf("systemctl list-units: %v: %s", err, bytes.TrimSpace(raw))
	}
	var out []dbmListedUnit
	sc := bufio.NewScanner(bytes.NewReader(raw))
	for sc.Scan() {
		f := strings.Fields(strings.TrimPrefix(strings.TrimSpace(sc.Text()), "●"))
		if len(f) == 0 {
			continue
		}
		u := dbmListedUnit{Unit: f[0]}
		if len(f) >= 3 {
			u.Load, u.Active = f[1], f[2]
		}
		out = append(out, u)
	}
	return out, nil
}

// listed are the names of the units systemd holds that match the patterns.
func (s *dbManagerSystem) listed(patterns []string) ([]string, error) {
	units, err := s.listUnits(patterns)
	if err != nil {
		return nil, err
	}
	out := make([]string, len(units))
	for i, u := range units {
		out[i] = u.Unit
	}
	return out, nil
}

// stopAll stops every instance (and, with sockets, every socket) and
// confirms it: the loaded units are listed first, and with none loaded there
// is nothing to stop and systemctl stop is not run at all, so the answer
// never depends on what systemctl stop says of patterns that match nothing.
func (s *dbManagerSystem) stopAll(sockets bool) dbmStopResult {
	patterns := dbManagerPatterns.services
	if sockets {
		patterns = append(append([]string{}, patterns...), dbManagerPatterns.sockets...)
	}
	units, err := s.listed(patterns)
	if err != nil {
		return dbmStopResult{Code: dbmStopUnknown, Detail: err.Error()}
	}
	if len(units) == 0 {
		return dbmStopResult{}
	}
	before, _ := s.readMap(units)
	stopOut := ""
	if out, err := s.systemctl(append([]string{"stop"}, patterns...)...); err != nil {
		stopOut = fmt.Sprintf("%v: %s", err, bytes.TrimSpace(out))
	}
	// A unit started meanwhile is listed again and must be stopped too.
	again, err := s.listed(patterns)
	if err != nil {
		return dbmStopResult{Code: dbmStopUnknown, Detail: err.Error()}
	}
	seen := map[string]bool{}
	var all []string
	for _, u := range append(units, again...) {
		if !seen[u] {
			seen[u] = true
			all = append(all, u)
		}
	}
	after, _ := s.readMap(all)
	return s.confirm(all, before, after, stopOut)
}

// Install is the carried-program install (§F): templates, slice, seals and
// probe, daemon-reload. The caller holds the catalogue's install step. A
// partly installed tool whose files are absent is completed by the same
// call; a file of the server owner's at one of the four paths refuses it
// (DBM_OWNER_FILE) before any unit file is written, and Install answers OK
// only when the tool then reads installed (fix round 2, SHOULD FIX 3).
func (s *dbManagerSystem) Install(ctx context.Context) transport.DBManagerResponse {
	if _, ok := s.carried(); !ok {
		return dbmRefuse(dbmNotCarried, "this build of CelikPanel carries no database tool program; nothing was written")
	}
	dbManagerTool.Lock()
	dbManagerHolder.Store("install")
	defer func() { dbManagerHolder.Store(""); dbManagerTool.Unlock() }()
	resp := s.write(ctx, true)
	if resp.OK {
		record, err := loadDBManagerRecord(s.recordPath)
		if err != nil {
			return dbmFail(resp, dbmRecordUnreadable, "%v", err)
		}
		if r := s.installation(record).refusal(); r != nil {
			return dbmFail(resp, r.Code, "%s", r.Detail)
		}
	}
	if resp.OK {
		dbManagerRendered.Store(true)
		dbManagerRenderSucceeded()
	}
	return resp
}

// Remove stops every instance and socket, then removes CelikPanel's own
// files (a file the owner changed is kept, named and no longer counted as
// the tool's) and reloads. It works with no carried program. On a server
// where the tool never was it writes nothing and reloads nothing. The caller
// holds the catalogue's removal step.
func (s *dbManagerSystem) Remove(context.Context) transport.DBManagerResponse {
	dbManagerTool.Lock()
	dbManagerHolder.Store("remove")
	defer func() { dbManagerHolder.Store(""); dbManagerTool.Unlock() }()
	stopped := s.stopAll(true)
	if stopped.Code != "" {
		r := dbmRefuse(stopped.Code, "%s; no file was removed", stopped.Detail)
		r.Found, r.Units = stopped.Found, stopped.Units
		return r
	}
	states, wrote, err := removeDBManagerFiles(s.recordPath, s.fileNames())
	resp := transport.DBManagerResponse{OK: true, Files: fileStates(states), Found: stopped.Found, Units: stopped.Units}
	if err != nil {
		if errors.Is(err, errDBManagerRecordUnreadable) {
			return dbmFail(resp, dbmRecordUnreadable, "%v", err)
		}
		return dbmFail(resp, dbmWriteFailed, "%v; the files above say what was removed, and turning the tool off again completes it", err)
	}
	var kept []string
	for _, st := range states {
		if st.Outcome == "kept" {
			kept = append(kept, st.Path)
		}
	}
	if !wrote {
		resp.Detail = "the database tool was not installed; nothing was removed"
		// Nothing was stopped and nothing written: the catalogue answers
		// MutationApplied false, as for a package that is not installed
		// (fix round 3, lab defect 3).
		resp.NothingToRemove = len(stopped.Found) == 0 && len(stopped.Units) == 0
		return resp
	}
	var parts []string
	if len(kept) > 0 {
		parts = append(parts, "left with the server's owner, who changed or replaced them: "+strings.Join(kept, ", "))
	}
	resp.Detail = strings.Join(append(parts, s.keptOnPurpose()), "; ")
	return s.settlePending(resp)
}

// keptOnPurpose names what turning the tool off leaves on the server on
// purpose, and why, one clause each (fix round 3, lab defect 3). Remove
// deletes only CelikPanel's unit files; it reads here only whether each of
// these is there.
func (s *dbManagerSystem) keptOnPurpose() string {
	var clauses []string
	if _, err := os.Lstat(s.recordPath); err == nil {
		clauses = append(clauses, s.recordPath+" (the Agent's own record: it holds no seal of these files now, and it keeps the address-rule probe's verdict and what a newer release recorded)")
	}
	if _, err := os.Lstat(s.program); err == nil {
		clauses = append(clauses, s.program+" (the program is one of the panel's own release files, which turning the tool off does not change)")
	}
	if _, err := os.Lstat(s.socketDir); err == nil {
		clauses = append(clauses, s.socketDir+" (the sockets' folder under /run, which the server's next restart clears)")
	}
	clauses = append(clauses, sitesandbox.DBManagerSlice+" (systemd may keep the slice loaded without its file, with nothing in it, until it lets it go or the server restarts; it starts nothing)")
	return "kept on purpose: " + strings.Join(clauses, "; ")
}

// Render renders for the engines present (the end of an engine's catalogue
// operation, inside the lease that operation holds). wait false: the tool
// lock is tried, never waited for (a Prepare's Render). A Render that fails
// leaves the next Open to render again (fix round 1, B4).
func (s *dbManagerSystem) Render(ctx context.Context, wait bool) transport.DBManagerResponse {
	if wait {
		dbManagerTool.Lock()
	} else if !dbManagerTool.TryLock() {
		return dbmRefuse(dbManagerBusyCode(), "the database tool's files are being changed; try again in a moment")
	}
	dbManagerHolder.Store("render")
	defer func() { dbManagerHolder.Store(""); dbManagerTool.Unlock() }()
	resp := s.write(ctx, false)
	switch {
	case resp.OK:
		dbManagerRendered.Store(true)
		dbManagerRenderSucceeded()
	case resp.Code == dbmNotCarried:
		// Prepare refuses first on such a build; nothing is left to render.
		dbManagerRendered.Store(true)
	default:
		dbManagerRendered.Store(false)
	}
	return resp
}

// renderAfterEngine is the Render at the end of an engine's catalogue
// operation (§D.7, §D.10): it runs where the tool is installed (or partly,
// or owes work), and its result is a note for the operation's detail; the
// engine's own result stands. Every note says what is true.
func (s *dbManagerSystem) renderAfterEngine(ctx context.Context, serviceID string) string {
	if serviceID != "mariadb" && serviceID != "postgresql" {
		return ""
	}
	record, err := loadDBManagerRecord(s.recordPath)
	if err != nil {
		return "the database tool's units were not rendered for the engines now present: " + err.Error()
	}
	if s.installation(record).State == dbmStateOff && !record.Pending.Any() {
		return ""
	}
	resp := s.Render(ctx, true)
	switch {
	case resp.OK:
		return ""
	case resp.Code == dbmNotCarried:
		return "the database tool's units were left as they are: this build of CelikPanel carries no database tool program"
	}
	return "the database tool's units were not rendered for the engines now present (" + resp.Code + ": " + resp.Detail + "); the next Open of the tool renders them again"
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

// dbmRead is what reading one subscription's units back found.
type dbmRead struct {
	Findings []transport.DBManagerFinding
	// NeedReload: systemd says a unit's file changed since it was loaded.
	NeedReload bool
}

// read reads one subscription's three units back and applies §D.6's rule.
// The render it compares with is the one the files on disk were written from
// (basis, fix round 1 of part D).
func (s *dbManagerSystem) read(ctx context.Context, sub int64, carried dbmanagerpin.Carried, engines dbManagerEngines, record sitesandbox.DBManagerRecord, basis dbmRender) (dbmRead, error) {
	var out dbmRead
	caps := basis.Caps
	network := dbmNetwork(engines, record, basis.NoBlock)
	files, _, err := s.texts(caps, basis.NoBlock, carried, engines, record)
	if err != nil {
		return out, err
	}
	changed, render := map[string]bool{}, map[string]string{}
	for _, f := range files {
		changed[f.Path] = inspectDBManagerFile(record, f).State == "owner"
		render[f.Path] = f.Body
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
	for _, r := range reads {
		raw, err := s.systemctl("show", r.unit, "-p", strings.Join(r.props, ","))
		if err != nil {
			return out, fmt.Errorf("systemctl show %s: %v", r.unit, err)
		}
		show := sitesandbox.ParseShow(string(raw))
		out.NeedReload = out.NeedReload || show["NeedDaemonReload"] == "yes"
		dropIns := map[string]string{}
		for _, path := range strings.Fields(show["DropInPaths"]) {
			text, err := os.ReadFile(path)
			if err != nil {
				return out, fmt.Errorf("read the drop-in %s: %v", path, err)
			}
			dropIns[path] = string(text)
		}
		fragmentText := ""
		if fragment := show["FragmentPath"]; fragment != "" && (fragment != r.template || changed[r.template]) {
			text, err := os.ReadFile(fragment)
			if err != nil {
				return out, fmt.Errorf("read the unit file %s: %v", fragment, err)
			}
			fragmentText = string(text)
		}
		for _, f := range sitesandbox.AssessDBManagerUnit(sitesandbox.DBManagerUnitRead{
			Unit: r.unit, Show: show, Expected: r.expected, AllBreaking: r.socket,
			Template: r.template, TemplateChanged: changed[r.template], DropIns: dropIns, FragmentText: fragmentText,
			TemplateText: render[r.template],
		}) {
			out.Findings = append(out.Findings, transport.DBManagerFinding(f))
		}
	}
	return out, nil
}

// protectionFinding says, where PostgreSQL gives the instances a network and
// the address rules are not proven enforced, that they run without
// IPAddressDeny=any and IPAddressAllow=localhost (§D.3; fix round 1, A5):
// DBM_REDUCED_PROTECTION when the probe proved the rules are not enforced
// here, DBM_PROTECTION_UNKNOWN when it never gave a verdict.
//
// Where a verdict was proven and the latest probe could not confirm it
// (another connection to its listeners, a failed run: "unknown"), a
// DBM_PROTECTION_UNKNOWN note that does not close Open says when the verdict
// was proven and when the latest run could not confirm it, with that run's
// evidence; the rules stay as proven (fix round 2, minor 3).
//
// Fix round 1 of part D (11 December 2026, the planner's decision): where
// PostgreSQL is present and the server verifiably cannot hold the SMTP block
// (basis.NoBlock), the instances have no network, so the address rules say
// nothing; DBM_NO_MAIL_BLOCK (an unmet prerequisite, not closing Open for
// MariaDB databases) says why the tool is not opened for PostgreSQL
// databases, who acts and how it resumes. Where the instances carry the
// block's lines and the block's guard is a file of the server owner's that
// lacks the tool's part, DBM_PROTECTION_REDUCED_BY_OWNER names it (review A
// minor 1); Open is not closed and the file is never overwritten.
func (s *dbManagerSystem) protectionFinding(basis dbmRender, engines dbManagerEngines, record sitesandbox.DBManagerRecord) []transport.DBManagerFinding {
	if !engines.PostgreSQL {
		return nil
	}
	if basis.NoBlock {
		return []transport.DBManagerFinding{{Code: dbmNoMailBlock, Setting: dbmMailPortSetting, Want: dbmNoMailBlockWant,
			Got: "this server cannot hold the SMTP block (" + basis.Reason + "), so the database tool is not opened for PostgreSQL databases here and its instances run without a network; MariaDB databases open as before, and PostgreSQL and its databases run as before"}}
	}
	var out []transport.DBManagerFinding
	if s.keptGuard != nil && len(sitesandbox.DBManagerEgressLines(basis.Caps, dbmNetwork(engines, record, false))) > 0 {
		if guard, pending := s.keptGuard(); guard != "" {
			way := "move it aside: CelikPanel writes its own text the next time it renders the database tool's files (the first Open after the Agent's next start, or a change of a database engine)"
			if pending != "" {
				way = "put CelikPanel's text in its place (it is beside it, in " + pending + "), or " + way
			}
			out = append(out, transport.DBManagerFinding{Code: sitesandbox.DBMReducedByOwner, File: guard, Setting: "the SMTP block's guard",
				Got:  "this file was changed on this server and is kept as it is; it lacks the database tool's part, so after the firewall's rules are reloaded a running instance is put back into the block only at its next start, not within the guard's half minute",
				Want: "the way back: " + way})
		}
	}
	const setting = "IPAddressDeny=any IPAddressAllow=localhost"
	switch record.Probe.Proven {
	case sitesandbox.DBMProbeEnforced:
	case sitesandbox.DBMProbeNotEnforced:
		out = append(out, transport.DBManagerFinding{Code: dbmReducedProtection, Setting: setting, Want: "enforced on this server",
			Got: "not enforced on this server: the instances can open network connections beyond it"})
	default:
		out = append(out, transport.DBManagerFinding{Code: dbmProtectionUnknown, Setting: setting, Want: "enforced on this server",
			Got: "never proven on this server: left out, so the instances can open network connections beyond it"})
	}
	if record.Probe.Proven != "" && record.Probe.Last == sitesandbox.DBMProbeUnknown {
		out = append(out, transport.DBManagerFinding{Code: dbmProtectionUnknown, Setting: setting, Want: "confirmed by the latest probe",
			Got: fmt.Sprintf("the verdict %q was last proven at %s; the probe at %s could not confirm it (%s), and it has not been confirmed since; the rules stay as proven",
				record.Probe.Proven, record.Probe.ProvenAt, record.Probe.LastAt, orDash(record.Probe.Evidence))})
	}
	return out
}

// dbmMailPortSetting names, in the finding, what the SMTP block refuses
// (internal/sitesandbox/egress.go): port 25 on every address, ports 465 and
// 587 at this server's own addresses.
const dbmMailPortSetting = "SMTP block: port 25 on every address, ports 465 and 587 at this server's own addresses"

// dbmNoMailBlockWant is DBM_NO_MAIL_BLOCK's who acts and how it resumes.
const dbmNoMailBlockWant = "the server's administrator gives this server what the block needs: an nftables that can match a program's group, and the unified cgroup hierarchy mounted; the next Open then sees it by itself, renders the tool's files again and opens PostgreSQL databases"

// unitsDifferDetail words a blocking DBM_UNITS_DIFFER for Prepare.
func unitsDifferDetail(f transport.DBManagerFinding, needReload bool, owed bool) string {
	what := fmt.Sprintf("%s of %s shows %q where CelikPanel's render gives %s, and no file of the server owner's sets it", f.Setting, f.Unit, f.Got, f.Want)
	if dbmEgressKey(f.Setting) {
		// Fix round 1 of part D (review B SHOULD FIX 1 c).
		what = fmt.Sprintf("%s of %s lacks the SMTP block's line (CelikPanel's render gives %s), and no file of the server owner's takes it out, so the instance would run with a network outside the block. Open stays closed for this subscription until CelikPanel's render has put the line back; the next Open renders the tool's files again first", f.Setting, f.Unit, f.Want)
	}
	switch {
	case owed:
		return what + "; CelikPanel still owes the reload of its files, which the next Open does first. Nothing was started"
	case needReload:
		return what + "; systemd says the unit files changed since it last read them (NeedDaemonReload=yes) and CelikPanel owes no reload, so someone changed them: systemctl daemon-reload makes systemd read them. Nothing was started"
	}
	// S3 fix round 1 (decision 7): this difference is read only for one
	// subscription's instance, at its Open; the tool-wide reading Components
	// shows does not make it, so the sentence says who looks and how.
	return what + "; systemd shows no pending reload, so the cause is not known: the server's administrator compares the unit with systemctl cat " + f.Unit + ". Nothing was started"
}

// dbmEgressKey: the setting is one of the SMTP block's helper lines.
func dbmEgressKey(setting string) bool { return setting == "ExecStartPre" || setting == "ExecStopPost" }

// dbmPrepareVerdict is the one place that decides whether what the reading
// found closes Open: a blocking DBM_BREAKING_SETTING first, then any other
// blocking finding as DBM_UNITS_DIFFER. Prepare refuses on it, and State
// answers it (fix round 3, lab defect 5), so the two never disagree.
func dbmPrepareVerdict(findings []transport.DBManagerFinding, needReload, owed bool) transport.DBManagerPrepareVerdict {
	for _, f := range findings {
		if f.Blocking && f.Code == sitesandbox.DBMBreakingSetting {
			return transport.DBManagerPrepareVerdict{Refuses: true, Code: sitesandbox.DBMBreakingSetting, Kind: dbmKind(sitesandbox.DBMBreakingSetting),
				Detail: fmt.Sprintf("the setting %s in %s stops the database tool from working", f.Setting, f.File), Finding: &f}
		}
	}
	for _, f := range findings {
		if f.Blocking {
			return transport.DBManagerPrepareVerdict{Refuses: true, Code: sitesandbox.DBMUnitsDiffer, Kind: dbmKind(sitesandbox.DBMUnitsDiffer),
				Detail: unitsDifferDetail(f, needReload, owed), Finding: &f}
		}
	}
	return transport.DBManagerPrepareVerdict{}
}

// Prepare is §D.4's preparation of one subscription's sockets, run once per
// Open: it answers a typed state with the engines read.
func (s *dbManagerSystem) Prepare(ctx context.Context, sub int64) transport.DBManagerResponse {
	carried, ok := s.carried()
	if !ok || !carried.Valid() {
		return dbmRefuse(dbmNotCarried, "this build of CelikPanel carries no database tool program; nothing was started")
	}
	if !sitesandbox.ValidDBManagerSubscription(sub) {
		return dbmRefuse(dbmInvalidSubscription, "a subscription is a positive whole number")
	}
	// A Render first, under a lease of its own taken without waiting (§D.5):
	// after each Agent start, after a Render that failed, and while the
	// record says work is owed. One that keeps failing takes the lease at
	// most once per dbManagerRenderRetry.
	peek, err := loadDBManagerRecord(s.recordPath)
	if err != nil {
		return dbmRefuse(dbmRecordUnreadable, "%v", err)
	}
	// Fix round 1 of part D (1b): what the server can hold is one of the
	// render's inputs. Where the last render found that it cannot hold the
	// SMTP block, every Open reads the answer anew, and "holds" renders
	// again, as an engine's change does: nobody presses anything.
	if !dbManagerRendered.Load() || peek.Pending.Any() || s.blockReturned(ctx, peek) {
		if last, next, recent := dbManagerRecentRenderFailure(s.now()); recent {
			last.Detail += fmt.Sprintf(" (the last attempt; the next Open from %s renders again)", next.UTC().Format(time.RFC3339))
			return last
		}
		var rendered transport.DBManagerResponse
		ran := false
		busy, err := s.withLease(func(leaseCtx context.Context) error {
			ran = true
			rendered = s.Render(leaseCtx, false)
			if !rendered.OK {
				return fmt.Errorf("%s: %s", rendered.Code, rendered.Detail)
			}
			return nil
		})
		switch {
		case busy:
			return dbmRefuse(dbmPreparing, "another operation holds the server's changes; try again in a moment")
		case !ran && err != nil:
			return dbmRefuse(dbmLeaseUnknown, "the server's change lease could not be taken: %v; the database tool's files were not rendered and nothing was started; try again", err)
		case rendered.OK && err != nil:
			// Fix round 2, minor 5: the Render is known to have succeeded;
			// only the lease's end could not be recorded.
			return dbmRefuse(dbmLeaseUnknown, "the database tool's files were rendered, but the end of the server's change lease could not be recorded: %v; nothing was started; try again", err)
		case !rendered.OK:
			if rendered.Code != dbmPreparing && rendered.Code != dbmInstalling && rendered.Code != dbmRemoving {
				// Fix round 2, minor 7: the once-a-minute bound counts from
				// the end of the failing attempt, not from its start.
				dbManagerRenderFailed(s.now(), rendered)
			}
			return rendered
		}
	}
	if !dbManagerTool.TryRLock() {
		return dbmRefuse(dbManagerBusyCode(), "the database tool's files are being changed; try again in a moment")
	}
	defer dbManagerTool.RUnlock()
	lock := dbManagerSubLock(sub)
	lock.Lock()
	defer lock.Unlock()

	record, err := loadDBManagerRecord(s.recordPath)
	if err != nil {
		return dbmRefuse(dbmRecordUnreadable, "%v", err)
	}
	// Fix round 2, minor 1: work owed again since the first reading (an
	// engine's Render took the tool lock in between and failed at its
	// reload) means systemd may not have read the files these units start
	// from; nothing starts until the next Open does that work first.
	if record.Pending.Any() {
		return dbmRefuse(dbmPreparing, "a change of the database tool's files is still being completed; nothing was started; try again in a moment")
	}
	if r := s.installation(record).refusal(); r != nil {
		return *r
	}
	user := sitesandbox.DBManagerUser(sub)
	file, err := s.staticAccount(user)
	if err != nil {
		return dbmRefuse(dbmHostUnreadable, "the account files could not be read: %v", err)
	}
	if file != "" {
		return dbmRefuse(dbmStaticAccount, "%s names the account %s, which the tool's instance needs", file, user)
	}
	raw, err := os.ReadFile(s.program)
	switch {
	case errors.Is(err, os.ErrNotExist):
		return dbmRefuse(dbmProgramMissing, "the program %s is not on this server", s.program)
	case err != nil:
		return dbmRefuse(dbmHostUnreadable, "the program %s could not be read: %v", s.program, err)
	case sha256HexOf(raw) != carried.ProgramSHA256:
		return dbmRefuse(dbmProgramChanged, "the program %s is not the one this panel carries", s.program)
	}
	engines := s.engines(ctx)
	if engines.Unreadable != "" {
		return dbmRefuse(dbmHostUnreadable, "the database engines could not be read: %s", engines.Unreadable)
	}
	if !engines.MariaDB && !engines.PostgreSQL {
		return dbmRefuse(dbmNoEngine, "neither MariaDB nor PostgreSQL is installed on this server any more; nothing was started")
	}
	basis := s.basis(ctx, record, engines)
	read, err := s.read(ctx, sub, carried, engines, record, basis)
	if err != nil {
		return dbmRefuse(dbmHostUnreadable, "%v", err)
	}
	findings := append(read.Findings, s.protectionFinding(basis, engines, record)...)
	resp := transport.DBManagerResponse{OK: true, Engines: closeWithoutBlock(engines.List, basis.NoBlock), Findings: findings,
		Probe: record.Probe.Last, ProbeProven: record.Probe.Proven, ProbeEvidence: record.Probe.Evidence}
	if v := dbmPrepareVerdict(findings, read.NeedReload, record.Pending.Any()); v.Refuses {
		if v.Finding != nil && dbmEgressKey(v.Finding.Setting) {
			// The SMTP block's line is missing with nothing of the owner's
			// to explain it (1c): the next Open renders first.
			dbManagerRendered.Store(false)
		}
		return dbmFail(resp, v.Code, "%s", v.Detail)
	}
	units := []string{sitesandbox.DBManagerInstanceSocket("http", sub), sitesandbox.DBManagerInstanceSocket("control", sub), sitesandbox.DBManagerInstanceUnit(sub)}
	// What a failed instance left (its result and restarts) is read and
	// returned before reset-failed erases it (fix round 1, B9).
	found, err := s.unitStates(units...)
	if err != nil {
		return dbmFail(resp, dbmHostUnreadable, "%v; nothing was started", err)
	}
	resp.Found = dbmUnits(found)
	resp.Findings = append(resp.Findings, dbmFailedUnitFindings(found, true)...)
	var failed []string
	for _, u := range found {
		if u.ActiveState == "failed" {
			log.Printf("celikpanel-dbmanager: %s found %s/%s with result %s%s before an Open reset it", u.Unit, u.ActiveState, u.SubState, u.Result, dbmRestartsWords(u.Restarts))
			failed = append(failed, u.Unit)
		}
	}
	// A start limit hit before is cleared, so "try again" is true (§D.4
	// step 7). Only failed units are reset: systemd answers "not loaded" for
	// an instance that never ran.
	if len(failed) > 0 {
		if out, err := s.systemctl(append([]string{"reset-failed"}, failed...)...); err != nil {
			// Fix round 2, minor 5: known, not unknown: start was not run.
			return dbmFail(resp, dbmDidNotStart, "systemctl reset-failed: %v: %s; start was not run, so nothing was started", err, bytes.TrimSpace(out))
		}
	}
	if out, err := s.systemctl("start", units[0], units[1]); err != nil {
		after, readErr := s.unitStates(units...)
		if readErr != nil {
			return dbmFail(resp, dbmStartUnknown, "systemctl start: %v: %s; the units' states could not be read: %v", err, bytes.TrimSpace(out), readErr)
		}
		resp.Units = dbmUnits(after)
		return dbmFail(resp, dbmDidNotStart, "systemctl start: %v: %s", err, bytes.TrimSpace(out))
	}
	after, err := s.unitStates(units...)
	if err != nil {
		return dbmFail(resp, dbmStartUnknown, "the sockets were started, but their states could not be read: %v", err)
	}
	resp.Units = dbmUnits(after)
	// The program's checksum was compared above, so the installed tool is
	// this release; the panel sends it only what it takes.
	resp.Tool = s.version()
	return resp
}

// dbmRestartsWords names a unit's restart count only where systemd gives one:
// a service's NRestarts; a socket has none, so its words name its result
// alone (fix round 4, after the real-system step of 12 December 2026: a
// socket read "after - restarts").
func dbmRestartsWords(restarts string) string {
	if restarts == "" {
		return ""
	}
	return " after " + restarts + " " + plural(dbmRestartCount(restarts), "restart", "restarts")
}

// dbmRestartCount is the count systemd printed, or 0 when it is not a number
// (the plural then reads "restarts").
func dbmRestartCount(restarts string) int {
	n, err := strconv.Atoi(restarts)
	if err != nil {
		return 0
	}
	return n
}

// dbmFailedUnitFindings names each failed unit of a subscription's instance
// (fix round 3 after the real-system step, D2: State answered OK with no
// finding while all three units had hit their start limit). A verified
// failure that does not close Open: the server's administrator reads why in
// the unit's log, and the next Open resets the failed units (systemctl
// reset-failed) and starts the sockets again. atOpen words it for Prepare,
// which does exactly that right after; State only reads.
func dbmFailedUnitFindings(units []dbmUnitRead, atOpen bool) []transport.DBManagerFinding {
	var out []transport.DBManagerFinding
	for _, u := range units {
		if u.ActiveState != "failed" {
			continue
		}
		got := "failed with result " + orDash(u.Result) + dbmRestartsWords(u.Restarts)
		want := "the server's administrator reads why in its log (journalctl -u " + u.Unit + "); the next Open of the database tool for this subscription resets the failed units (systemctl reset-failed) and starts its sockets again; this read changed nothing"
		if atOpen {
			got = "was " + got + " when this Open came"
			want = "this Open resets the failed units (systemctl reset-failed) and starts its sockets again; if it fails again, the server's administrator reads why in its log (journalctl -u " + u.Unit + ")"
		}
		out = append(out, transport.DBManagerFinding{Code: dbmUnitFailed, Unit: u.Unit, Setting: "ActiveState", Got: got, Want: want})
	}
	return out
}

// blockReturned: the last render found that this server cannot hold the SMTP
// block, and the answer read anew now is that it holds it.
func (s *dbManagerSystem) blockReturned(ctx context.Context, record sitesandbox.DBManagerRecord) bool {
	last := dbManagerLastRender.Load()
	return last != nil && last.NoBlock && s.block(ctx, record, true).Answer == sitesandbox.EgressHolds
}

// dbmNothingToStop: systemd does not hold the unit (its file is gone) and it
// neither runs nor has a process left, so a stop has nothing to do. A unit
// whose file is gone while it still runs is stopped like any other (fix
// round 2, SHOULD FIX 1).
func dbmNothingToStop(u *dbmUnitRead) bool {
	return u != nil && u.LoadState == "not-found" && (u.ActiveState == "inactive" || u.ActiveState == "failed") && u.ControlGroup == ""
}

// Stop is the real stop of one subscription (§D.4): both sockets and the
// service; RemoveOnStop= takes the socket files away. The units are read
// before and after the stop and judged by dbManagerStopVerdict; with none
// held by systemd and none running there is nothing to stop (also where the
// templates are gone); a unit that runs although its file is gone is
// stopped.
func (s *dbManagerSystem) Stop(_ context.Context, sub int64) transport.DBManagerResponse {
	if !sitesandbox.ValidDBManagerSubscription(sub) {
		return dbmRefuse(dbmInvalidSubscription, "a subscription is a positive whole number")
	}
	dbManagerTool.RLock()
	defer dbManagerTool.RUnlock()
	lock := dbManagerSubLock(sub)
	lock.Lock()
	defer lock.Unlock()
	units := []string{sitesandbox.DBManagerInstanceSocket("http", sub), sitesandbox.DBManagerInstanceSocket("control", sub), sitesandbox.DBManagerInstanceUnit(sub)}
	before, beforeErr := s.readMap(units)
	var loaded []string
	for _, unit := range units {
		if !dbmNothingToStop(before[unit]) {
			loaded = append(loaded, unit)
		}
	}
	if len(loaded) == 0 && beforeErr == nil {
		return transport.DBManagerResponse{OK: true, Detail: "no unit of this subscription is loaded or running; nothing to stop", Found: dbmUnits(mapValues(before, units))}
	}
	stopOut := ""
	if out, err := s.systemctl(append([]string{"stop"}, loaded...)...); err != nil {
		stopOut = fmt.Sprintf("%v: %s", err, bytes.TrimSpace(out))
	}
	after, _ := s.readMap(units)
	stopped := s.confirm(units, before, after, stopOut)
	resp := transport.DBManagerResponse{OK: stopped.Code == "", Found: stopped.Found, Units: stopped.Units}
	if stopped.Code != "" {
		return dbmFail(resp, stopped.Code, "%s", stopped.Detail)
	}
	for _, which := range []string{"http", "control"} {
		if _, statErr := os.Lstat(s.socketFile(which, sub)); statErr == nil {
			return dbmFail(resp, dbmStopFailed, "%s is still there", s.socketFile(which, sub))
		}
	}
	if stopOut != "" {
		resp.Detail = "every unit reads stopped; systemctl stop answered: " + stopOut
	}
	return resp
}

func mapValues(m map[string]*dbmUnitRead, keys []string) []dbmUnitRead {
	var out []dbmUnitRead
	for _, k := range keys {
		if v := m[k]; v != nil {
			out = append(out, *v)
		}
	}
	return out
}

// StopInstances stops every instance and leaves the sockets listening (the
// panel's start, §C.6).
func (s *dbManagerSystem) StopInstances(context.Context) transport.DBManagerResponse {
	dbManagerTool.RLock()
	defer dbManagerTool.RUnlock()
	stopped := s.stopAll(false)
	resp := transport.DBManagerResponse{OK: stopped.Code == "", Found: stopped.Found, Units: stopped.Units}
	if stopped.Code != "" {
		return dbmFail(resp, stopped.Code, "%s", stopped.Detail)
	}
	return resp
}

// dbmOwedWork words the work the record owes and who does it (fix round 2,
// minor 2): on a build that carries the program the next Install, Render,
// Remove or Open; on a build without it only Remove (turning the tool off),
// which works on every build.
func dbmOwedWork(p sitesandbox.DBManagerPending, carries bool) (owed []string, note string) {
	if !p.Any() {
		return nil, ""
	}
	var words []string
	if p.Reload {
		owed, words = append(owed, "reload"), append(words, "systemctl daemon-reload")
	}
	if p.StopSockets {
		owed, words = append(owed, "stop_sockets"), append(words, "the stop of every socket and instance of the tool")
	}
	if p.StopInstances {
		owed, words = append(owed, "stop_instances"), append(words, "the stop of every instance of the tool")
	}
	note = "CelikPanel owes " + strings.Join(words, " and ") + " since " + orDash(p.Since) + " (an earlier change of the tool's files): "
	if carries {
		return owed, note + "the next turning on, Render, turning off or Open of the tool does it first"
	}
	return owed, note + "this build carries no program of the tool, so on this build only turning the tool off does it"
}

// dbmTemplateFile is the template file a unit instance comes from.
func dbmTemplateFile(unit string) string {
	name, rest, ok := strings.Cut(unit, "@")
	if !ok {
		return unit
	}
	_, suffix, _ := strings.Cut(rest, ".")
	return name + "@." + suffix
}

// runningWithoutTemplate names every unit of the tool that runs although
// systemd no longer finds its file (fix round 2, SHOULD FIX 1): the server's
// owner removed a template while an instance ran (D-022). It is stopped by
// the tool's Stop or by systemctl stop. A listing that cannot be read is
// said, never read as "none".
func (s *dbManagerSystem) runningWithoutTemplate(failed bool) []transport.DBManagerFinding {
	units, err := s.listUnits(append(append([]string{}, dbManagerPatterns.services...), dbManagerPatterns.sockets...))
	if err != nil {
		return []transport.DBManagerFinding{{Code: dbmHostUnreadable, Setting: "systemctl list-units",
			Got: "whether a unit of the tool runs without its unit file could not be read: " + err.Error()}}
	}
	var out []transport.DBManagerFinding
	for _, u := range units {
		if u.Load == "not-found" && u.Active != "inactive" && u.Active != "failed" {
			out = append(out, transport.DBManagerFinding{Code: dbmRunsWithoutTemplate, Unit: u.Unit, File: s.path(dbmTemplateFile(u.Unit)),
				Got: "its unit file is gone and it is " + u.Active, Want: "stopped: the tool's Stop of its subscription, or systemctl stop " + u.Unit})
		}
		// S3 fix round 1 (decision 7): the tool-wide reading (no
		// subscription) names every failed instance from the same list; a
		// subscription's reading names its own units' (dbmFailedUnitFindings).
		if failed && u.Active == "failed" {
			out = append(out, transport.DBManagerFinding{Code: dbmUnitFailed, Unit: u.Unit, Setting: "ActiveState", Got: "failed",
				Want: "the server's administrator reads why in its log (journalctl -u " + u.Unit + "); the next Open of the database tool for its subscription resets the failed units (systemctl reset-failed) and starts its sockets again; this read changed nothing"})
		}
	}
	return out
}

// dbmDropInsMax and dbmDropInMaxBytes bound the tool-wide reading of the
// owner's drop-ins on the template units (decision 7): at most this many
// files per directory, each read up to this size. dbmDropInNamesMax bounds
// the listing of one directory itself (fix round 2, decision 5: the names
// are read up to it, never the whole directory first).
const (
	dbmDropInsMax     = 16
	dbmDropInMaxBytes = 64 << 10
	dbmDropInNamesMax = 64
)

// dbmRuntimeUnitDir is systemd's runtime unit directory, where drop-ins of
// the template units may also be (a variable so tests can point it away).
var dbmRuntimeUnitDir = "/run/systemd/system"

// dbmControlUnitDirs are where "systemctl set-property" writes its drop-ins
// (fix round 2 of S3, decision 5): read like the other two places.
var dbmControlUnitDirs = []string{"/etc/systemd/system.control", "/run/systemd/system.control"}

// The tool-wide reading's findings about drop-ins it did not read (fix round
// 2 of S3, decision 5): a path where a drop-in may be that is not a real
// directory or a regular file (a link, a pipe), or one it could not read; a
// directory that holds more than the reading reads. Both name the path, never
// any content.
const (
	dbmSettingUnread = "DBM_SETTING_UNREAD"
	dbmSettingsMore  = "DBM_SETTINGS_MORE"
)

// templateFindings is the tool-wide reading of the template units (S3 fix
// round 1, decision 7), for the reading with no subscription while the tool
// is installed: each of CelikPanel's files changed on this server
// (DBM_TEMPLATE_CHANGED; for a changed template also a key of the fixed
// lists it changes), and each drop-in of the server owner's on the three
// template units, in the unit directory and the runtime one, judged by the
// same rule as an instance's (sitesandbox.AssessDBManagerTemplateFile). It
// only reads, bounded; a drop-in it cannot read is named as an owner's file.
// A drop-in of one instance (celikpanel-dbmanager@7.service.d) is the
// subscription's reading's, as is an effective value that differs.
func (s *dbManagerSystem) templateFindings(record sitesandbox.DBManagerRecord, files []dbManagerFile) []transport.DBManagerFinding {
	var out []transport.DBManagerFinding
	socket := func(name string) bool { return strings.HasSuffix(name, ".socket") }
	template := func(name string) bool {
		return strings.HasSuffix(name, "@.service") || strings.HasSuffix(name, "@.socket")
	}
	for _, f := range files {
		if inspectDBManagerFile(record, f).State != "owner" {
			continue
		}
		out = append(out, transport.DBManagerFinding{Code: sitesandbox.DBMTemplateChanged, File: f.Path,
			Got: "changed on this server: CelikPanel keeps it and does not overwrite it", Want: "the server's owner moves it away, then the tool is turned on again and CelikPanel writes its own text"})
		name := filepath.Base(f.Path)
		if f.Body == "" || !template(name) {
			continue
		}
		if text, err := dbmReadUnitFile(f.Path); err == nil {
			if finding, ok := sitesandbox.AssessDBManagerTemplateFile(f.Path, text, f.Body, true, socket(name)); ok {
				out = append(out, transport.DBManagerFinding(finding))
			}
		}
	}
	for _, f := range files {
		name := filepath.Base(f.Path)
		// alpha.169 fix round (S3 (b)): the tool's slice too, whose drop-ins
		// "systemctl set-property" writes in system.control.
		if !template(name) && name != sitesandbox.DBManagerSlice {
			continue
		}
		dirs := []string{f.Path + ".d", filepath.Join(dbmRuntimeUnitDir, name+".d")}
		for _, control := range dbmControlUnitDirs {
			dirs = append(dirs, filepath.Join(control, name+".d"))
		}
		for _, dir := range dirs {
			names, more, err := dbmListDropIns(dir)
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			if err != nil {
				// Not a real directory (a link, a file), or not listed: not
				// read, and said (fix round 2, decision 5).
				out = append(out, transport.DBManagerFinding{Code: dbmSettingUnread, File: dir})
				continue
			}
			for _, entry := range names {
				path := filepath.Join(dir, entry)
				text, err := dbmReadUnitFile(path)
				if err != nil {
					out = append(out, transport.DBManagerFinding{Code: dbmSettingUnread, File: path})
					continue
				}
				if f.Body == "" {
					out = append(out, transport.DBManagerFinding{Code: sitesandbox.DBMOwnerSetting, File: path})
					continue
				}
				if finding, ok := sitesandbox.AssessDBManagerTemplateFile(path, text, f.Body, false, socket(name)); ok {
					out = append(out, transport.DBManagerFinding(finding))
				}
			}
			if more {
				out = append(out, transport.DBManagerFinding{Code: dbmSettingsMore, File: dir})
			}
		}
	}
	return out
}

// dbmListDropIns lists a drop-in directory with a bound (fix round 2 of S3,
// decision 5): the directory itself is opened without following a link and
// must be a directory; at most dbmDropInNamesMax names are read from it, of
// which the ".conf" ones are taken in systemd's order, at most dbmDropInsMax.
// more: the directory holds more names, or more ".conf" files, than were
// taken. An absent directory answers an error that is fs.ErrNotExist.
func dbmListDropIns(dir string) (names []string, more bool, err error) {
	info, err := os.Lstat(dir)
	if err != nil {
		return nil, false, err
	}
	if !info.IsDir() {
		return nil, false, fmt.Errorf("%s is not a directory", dir)
	}
	// A link put in its place after Lstat is not followed (ELOOP); a
	// directory gone meanwhile reads as absent.
	d, err := os.OpenFile(dir, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_DIRECTORY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, false, err
	}
	defer d.Close()
	listed, err := d.Readdirnames(dbmDropInNamesMax)
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, false, err
	}
	if len(listed) == dbmDropInNamesMax {
		if extra, _ := d.Readdirnames(1); len(extra) > 0 {
			more = true
		}
	}
	for _, name := range listed {
		if strings.HasSuffix(name, ".conf") {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	if len(names) > dbmDropInsMax {
		names, more = names[:dbmDropInsMax], true
	}
	return names, more, nil
}

// dbmReadUnitFile reads a regular file of at most dbmDropInMaxBytes: it is
// opened without following a link and without waiting (a pipe never blocks
// the reading), and read only when the opened file is a regular one (fix
// round 2 of S3, decision 5); a larger file is not judged on a part of it.
func dbmReadUnitFile(path string) (string, error) {
	file, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return "", err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("%s is not a regular file", path)
	}
	raw, err := io.ReadAll(io.LimitReader(file, dbmDropInMaxBytes+1))
	if err != nil {
		return "", err
	}
	if len(raw) > dbmDropInMaxBytes {
		return "", fmt.Errorf("%s is larger than the panel reads", path)
	}
	return string(raw), nil
}

// State only reads: the files and the seal rule (the same rule as the write
// path), the installation state, the work still owed, the probe, the units
// that run without their file, and for a subscription its units and their
// settings read back. OK is false whenever it answers a code (fix round 2,
// minor 5); OK true means only that the state could be read, and for a
// subscription the answer's Prepare says whether Prepare would refuse on what
// was read (fix round 3). Where the tool is off, a file of the server owner's
// at one of the four paths is named with DBM_OWNER_FILE's meaning.
func (s *dbManagerSystem) State(ctx context.Context, sub int64) transport.DBManagerResponse {
	if sub != 0 && !sitesandbox.ValidDBManagerSubscription(sub) {
		return dbmRefuse(dbmInvalidSubscription, "a subscription is a positive whole number")
	}
	record, err := loadDBManagerRecord(s.recordPath)
	if err != nil {
		return dbmRefuse(dbmRecordUnreadable, "%v", err)
	}
	resp := transport.DBManagerResponse{OK: true, Probe: record.Probe.Last, ProbeProven: record.Probe.Proven, ProbeEvidence: record.Probe.Evidence}
	carried, carries := s.carried()
	carries = carries && carried.Valid()
	owedNote := ""
	resp.Owed, owedNote = dbmOwedWork(record.Pending, carries)
	resp.OwedSince = record.Pending.Since
	if len(resp.Owed) == 0 {
		resp.OwedSince = ""
	}
	fail := func(code, detail string) transport.DBManagerResponse {
		resp.OK, resp.Code, resp.Kind, resp.Detail = false, code, dbmKind(code), detail
		if owedNote != "" {
			resp.Detail += "; " + owedNote
		}
		return resp
	}
	files := s.fileNames()
	var engines dbManagerEngines
	var basis dbmRender
	if carries {
		engines = s.engines(ctx)
		if engines.Unreadable == "" {
			basis = s.basis(ctx, record, engines)
			if rendered, _, err := s.texts(basis.Caps, basis.NoBlock, carried, engines, record); err == nil {
				files = rendered
			}
		}
	}
	for _, f := range files {
		st := inspectDBManagerFile(record, f)
		resp.Files = append(resp.Files, transport.DBManagerFileState{Path: st.Path, State: st.State, Detail: st.Detail})
	}
	// The tool-wide reading (no subscription, the panel timer's) also names
	// every failed instance from the same read-only list (S3 fix round 1,
	// decision 7); a subscription's reading names its own units' below.
	resp.Findings = s.runningWithoutTemplate(sub == 0)
	installation := s.installation(record)
	if installation.State == dbmStatePartly {
		// An owner's file in the tool's place is named in the partly
		// state too (decision 7), with DBM_OWNER_FILE's meaning.
		for _, path := range installation.Foreign {
			resp.Findings = append(resp.Findings, transport.DBManagerFinding{Code: dbmOwnerFile, File: path,
				Got: "a file of the server owner's, not CelikPanel's (or not a regular file); turning the tool on writes nothing over it", Want: dbmOwnerFileWay})
		}
	}
	if r := installation.refusal(); r != nil {
		// Where the tool is off, a file of the server owner's at one of the
		// four paths makes turning it on refuse (DBM_OWNER_FILE): State says
		// so in the same answer, with Install's meaning, and it closes
		// nothing else (fix round 3, lab defect 2).
		if installation.State == dbmStateOff {
			if owner := dbmOwnerFiles(record, files); len(owner) > 0 {
				for _, path := range owner {
					resp.Findings = append(resp.Findings, transport.DBManagerFinding{Code: dbmOwnerFile, File: path,
						Got:  "a file of the server owner's, not CelikPanel's (or not a regular file); turning the tool on writes nothing over it and is refused while it is there",
						Want: dbmOwnerFileWay})
				}
				return fail(r.Code, r.Detail+"; "+dbmOwnerFileWords(owner)+", so turning the tool on is refused while it is there: "+dbmOwnerFileWay)
			}
		}
		return fail(r.Code, r.Detail)
	}
	if !carries {
		return fail(dbmNotCarried, "this build of CelikPanel carries no database tool program")
	}
	if engines.Unreadable != "" {
		return fail(dbmHostUnreadable, "the database engines could not be read: "+engines.Unreadable)
	}
	resp.Engines = closeWithoutBlock(engines.List, basis.NoBlock)
	resp.Findings = append(resp.Findings, s.protectionFinding(basis, engines, record)...)
	resp.Detail = owedNote
	if sub == 0 {
		// The tool-wide findings of the template units (decision 7): a
		// subscription's reading has them from its instance's own read.
		resp.Findings = append(resp.Findings, s.templateFindings(record, files)...)
		return resp
	}
	read, err := s.read(ctx, sub, carried, engines, record, basis)
	resp.Findings = append(read.Findings, resp.Findings...)
	if units, unitErr := s.unitStates(sitesandbox.DBManagerInstanceSocket("http", sub), sitesandbox.DBManagerInstanceSocket("control", sub), sitesandbox.DBManagerInstanceUnit(sub)); unitErr == nil {
		resp.Units = dbmUnits(units)
		// A failed unit is named (fix round 3 after the real-system step,
		// D2); this read changes nothing, the next Open resets it.
		resp.Findings = append(resp.Findings, dbmFailedUnitFindings(units, false)...)
	}
	if err != nil {
		return fail(dbmHostUnreadable, err.Error())
	}
	// OK says only that the state could be read; whether Prepare would
	// refuse on what was read is answered here, by Prepare's own function
	// (fix round 3, lab defect 5).
	verdict := dbmPrepareVerdict(resp.Findings, read.NeedReload, record.Pending.Any())
	resp.Prepare = &verdict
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
// the code and its detail, or the files and what was done to each.
func dbManagerOutcomeText(r transport.DBManagerResponse) string {
	if !r.OK {
		return strings.TrimSpace(r.Code + ": " + r.Detail)
	}
	var parts []string
	for _, f := range r.Files {
		parts = append(parts, filepath.Base(f.Path)+" "+f.Outcome)
	}
	if r.Detail != "" {
		parts = append(parts, r.Detail)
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

// serviceMutationStepDBManagerRender is a Prepare's own Render step.
const (
	serviceMutationStepDBManagerRender serviceMutationStepMethod = "DBManager.Render"
	dbManagerRenderKind                                          = "dbmanager-render"
	dbManagerRenderTarget                                        = "dbmanager"
)

// dbManagerWithOwnLease runs fn under a fresh server-wide lease of its own,
// as the panel certificate's activation does (panel_cert_reconcile.go): taken
// without waiting, held with a heartbeat, finished with fn's outcome, so a
// Render that refused or failed is recorded as failed, never as a success
// (fix round 1, B5).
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
