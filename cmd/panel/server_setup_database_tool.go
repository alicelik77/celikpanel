package main

import (
	"context"
	"errors"
	"log"
	"slices"
	"time"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/panellisten"
)

// The database tool on by default on a NEW server (slice S4, 13 December
// 2026; design J.2 and F, D-050 amendment; the owner's words: "yeni kurulan
// sunucularda veritabanı aracı kendiliğinden açık gelsin.").
//
// A NEW server is told by records that already exist, never by a guess:
//
//   - server_setup_state.origin is "fresh": the panel's database was empty
//     when this installation first opened it (internal/db/sqlite.go sets it
//     only then; an installation that existed before setup existed is
//     "legacy");
//   - server_setup_state.completed_at is empty: its first setup has not
//     finished (an extension of a finished setup keeps completed_at);
//   - this setup run itself installs MariaDB or PostgreSQL (a "service" step
//     of the engine in the reviewed plan), and the tool is not installed at
//     review;
//   - this build carries the tool (dbmBuildRefusal is empty).
//
// Then the reviewed plan holds one "database_tool" step, after every other
// step but the final check: the catalogue install of the tool, the SAME
// operation as the administrator's "Turn on" in Components (runServiceInstall:
// its progress steps, its kick of the door and its bounded wait, its own
// firewall sync, which lets port 1925 in only when the door listens), with the
// setup child's audit line. The administrator's review and start of the plan,
// which names the step and its port, is the person's action; nothing else
// turns the tool on. Port 1925 is never in the plan's own port list, so the
// setup's firewall step never opens it.
//
// The step never fails setup (D-024): when the tool cannot be turned on, the
// engine stays installed, setup finishes, and the step's outcome says the tool
// is off, why, and the one action that turns it on (Turn on in Components).
// When the tool was turned on or off in Components while setup ran, setup
// leaves it as it is. An update, a restart, a recovery, an import, an
// extension of a finished setup, or an engine installed later never adds the
// step; a plan reviewed before an update is bound to its build and is never
// changed (the plan's steps are immutable and its build is checked).
//
// Yeni sunucuda veritabanı aracı kendiliğinden açık gelir: kurulum motoru
// kurduğunda aynı çalıştırmada, Bileşenler'deki "Çalıştır" ile aynı işlemle;
// adım kurulumu hiçbir zaman başarısız kılmaz.

const (
	serverSetupDatabaseToolOn  = "on"
	serverSetupDatabaseToolOff = "off"
)

// serverSetupDatabaseToolOutcome is what the step came to, additive on the
// execution step (an older page ignores it). State is "on" or "off".
// Listening says whether the tool's door listened when the step ended (on
// only). Code names why it is off; Words say it to the administrator with the
// action that turns it on (EN and TR; no path, no secret).
type serverSetupDatabaseToolOutcome struct {
	State     string       `json:"state"`
	Listening bool         `json:"listening,omitempty"`
	Code      string       `json:"code,omitempty"`
	Words     *dbmWordsOut `json:"words,omitempty"`
}

// The step's own off codes (the tool's codes keep their dbm names).
const (
	serverSetupDatabaseToolLeftCode   = "server_setup_database_tool_left"
	serverSetupDatabaseToolFailedCode = "server_setup_database_tool_failed"
)

// serverSetupDatabaseToolLeftWords: the tool was turned on or off in
// Components on this server before the step ran, and is not on now.
var serverSetupDatabaseToolLeftWords = dbmWordsOut{
	EN: "Setup left the database tool off, because it had already been turned on or off in Components on this server. Turn it on in Components when you want it.",
	TR: "Kurulum veritabanı aracını kapalı bıraktı, çünkü araç bu sunucuda Bileşenler'de zaten çalıştırılmış ya da kapatılmıştı. İstediğinizde Bileşenler'de çalıştırın.",
}

// serverSetupDatabaseToolFailedWords: the turn-on did not finish for a cause
// the tool's own codes do not name.
var serverSetupDatabaseToolFailedWords = dbmWordsOut{
	EN: "Turning it on did not finish; the panel's log says why: sudo journalctl -u celikpanel-panel. Turn the tool on in Components.",
	TR: "Çalıştırma tamamlanmadı; nedenini panelin günlüğü söyler: sudo journalctl -u celikpanel-panel. Aracı Bileşenler'de çalıştırın.",
}

// serverSetupTurnsOnDatabaseTool decides whether a reviewed plan holds the
// step (the table of cases is in dbmanager_s4_setup_test.go).
func serverSetupTurnsOnDatabaseTool(state serverSetupState, steps []serverSetupPlanStep, installed map[string]bool) bool {
	if state.Origin != "fresh" || state.CompletedAt != "" || state.Extension || state.ExtensionScope != "" {
		return false
	}
	if installed[core.DBManagerServiceID] || dbmBuildRefusal() != "" {
		return false
	}
	for _, step := range steps {
		if step.Kind == "service" && (step.Target == "mariadb" || step.Target == "postgresql") {
			return true
		}
	}
	return false
}

// serverSetupDatabaseToolOffFor is the off outcome for code: for the turn-on
// refusals of the tool (no screens, no program, no engine) the tool's own
// sentence for the administrator, which ends with the turn-on; for any other
// cause the step's general one (the code is kept; "" becomes the step's own).
func serverSetupDatabaseToolOffFor(code string) *serverSetupDatabaseToolOutcome {
	outcome := &serverSetupDatabaseToolOutcome{State: serverSetupDatabaseToolOff, Code: code}
	var words dbmWordsOut
	switch dbmCode(code) {
	case serverSetupDatabaseToolLeftCode:
		words = serverSetupDatabaseToolLeftWords
	case dbmCodeNoScreens, dbmCodeNotCarried, dbmCodeNoEngine:
		words = dbmStateOf(dbmCode(code), dbmReaderAdmin, 0, 0).Words
	default:
		if code == "" {
			outcome.Code = serverSetupDatabaseToolFailedCode
		}
		words = serverSetupDatabaseToolFailedWords
	}
	outcome.Words = &words
	return outcome
}

// serverSetupDatabaseToolDecided: an install operation of the tool exists
// other than this step's own, so the administrator has turned it on or off
// in Components on this server; installed says whether it is installed now
// (the last scan).
var serverSetupDatabaseToolDecided = func(p *Panel, ctx context.Context, requestID string) (bool, bool, error) {
	var count int
	if err := p.db.GetDB().QueryRowContext(ctx,
		`SELECT COUNT(*) FROM service_operations WHERE service_id = ? AND kind = ? AND request_id <> ?`,
		core.DBManagerServiceID, serviceOperationKindInstall, requestID).Scan(&count); err != nil {
		return false, false, err
	}
	installed := dbmCachedInstalled(p, ctx)
	return count > 0, installed != nil && installed[core.DBManagerServiceID], nil
}

// runServerSetupDatabaseTool runs the step. It returns done with the outcome
// recorded on the step, false while the tool's install runs, or an error the
// run's common handling waits on (busy, licence, the panel's database); a
// verified failure there is recorded as "off" too (serverSetupSoftStep).
func (p *Panel) runServerSetupDatabaseTool(ctx context.Context, plan serverSetupPlan, step *serverSetupExecutionStep) (bool, error) {
	if step.Target != core.DBManagerServiceID {
		return false, errors.New("the database tool step names another component")
	}
	if code := dbmBuildRefusal(); code != "" {
		step.DatabaseTool = serverSetupDatabaseToolOffFor(string(code))
		return true, nil
	}
	decided, installed, err := serverSetupDatabaseToolDecided(p, ctx, step.RequestID)
	if err != nil {
		return false, err
	}
	if decided {
		if installed {
			step.DatabaseTool = &serverSetupDatabaseToolOutcome{State: serverSetupDatabaseToolOn, Listening: p.dbmDoorListening()}
		} else {
			step.DatabaseTool = serverSetupDatabaseToolOffFor(serverSetupDatabaseToolLeftCode)
		}
		return true, nil
	}
	retry := step.BusyRetry
	op, err := p.ensureServerSetupChild(ctx, plan, *step)
	if err != nil {
		return false, err
	}
	if retry && op.Status != serviceOperationFailed {
		step.BusyRetry = false
	}
	step.OperationID = op.ID
	switch op.Status {
	case serviceOperationSucceeded:
		step.DatabaseTool = &serverSetupDatabaseToolOutcome{State: serverSetupDatabaseToolOn, Listening: p.dbmDoorListening()}
		return true, nil
	case serviceOperationFailed:
		if p.serverSetupChildRefusedAtAdmission(ctx, op) {
			// Proven that nothing ran: the same bounded wait as a component.
			return false, serverSetupHostBusyAttempt(step, op, time.Now())
		}
		code := ""
		if op.Error != nil {
			code = op.Error.Code
		}
		step.DatabaseTool = serverSetupDatabaseToolOffFor(code)
		log.Printf("server setup step %s: the database tool was not turned on (%s); the database engine stays installed and setup continues", step.ID, step.DatabaseTool.Code)
		return true, nil
	default:
		return false, nil
	}
}

// serverSetupSoftStep: a verified failure of the step is its outcome, never
// the setup's failure. It records the off outcome and reports true.
func serverSetupSoftStep(step *serverSetupExecutionStep, cause error) bool {
	if step.Kind != "database_tool" {
		return false
	}
	step.DatabaseTool = serverSetupDatabaseToolOffFor("")
	log.Printf("server setup step %s: the database tool was not turned on: %v; the database engine stays installed and setup continues", step.ID, cause)
	return true
}

// serverSetupDatabaseToolPortAllowed: a setup child's firewall sync may keep
// port 1925 only for the turn-on step itself, or after that step turned the
// tool on, and only when the door listens (the caller's desired set holds
// it). Port 1925 is never in the plan's own port list.
func serverSetupDatabaseToolPortAllowed(execution serverSetupExecution, step serverSetupExecutionStep, desiredTCP []int) bool {
	if !slices.Contains(desiredTCP, panellisten.DBManagerPort) {
		return false
	}
	if step.Kind == "database_tool" {
		return true
	}
	for _, other := range execution.Steps {
		if other.Kind == "database_tool" && other.Status == "succeeded" && other.DatabaseTool != nil && other.DatabaseTool.State == serverSetupDatabaseToolOn {
			return true
		}
	}
	return false
}
