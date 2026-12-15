package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"slices"
	"strings"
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
//     of the engine in the reviewed plan, or in an earlier run of this setup
//     for an engine the draft still has and that run installed: a first
//     setup stopped once and reviewed again, alpha.169 fix round), and the
//     tool is not installed at review;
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
	// serverSetupDatabaseToolUnknown (fix round of 14 December 2026, B-S1):
	// the step ended with an error that is not a verified failure of the
	// turn-on, and neither its own operation nor the installed set shows the
	// tool on or its turn-on failed (D-024: an unknown result is not called a
	// failure).
	serverSetupDatabaseToolUnknown = "unknown"
)

// serverSetupDatabaseToolOutcome is what the step came to, additive on the
// execution step (an older page ignores it). State is "on", "off" or
// "unknown". Listening says whether the tool's door listened when the step
// ended (on only). Code names why it is off or not known; Words say why it is
// off to the administrator with the action that turns it on (EN and TR; no
// path, no secret). "Not known" carries no words: the ready screen has its
// own (the small last round of 14 December 2026).
type serverSetupDatabaseToolOutcome struct {
	State     string       `json:"state"`
	Listening bool         `json:"listening,omitempty"`
	Code      string       `json:"code,omitempty"`
	Words     *dbmWordsOut `json:"words,omitempty"`
}

// The step's own off codes (the tool's codes keep their dbm names).
const (
	serverSetupDatabaseToolLeftCode    = "server_setup_database_tool_left"
	serverSetupDatabaseToolFailedCode  = "server_setup_database_tool_failed"
	serverSetupDatabaseToolUnknownCode = "server_setup_database_tool_unknown"
	// serverSetupLicenceRequiredCode is the licence refusal's code (the
	// setup's and the door's, "license_required").
	serverSetupLicenceRequiredCode = "license_required"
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
// sentence for the administrator, which ends with the turn-on; for a reason
// whose code is at hand and has a sentence already (the licence, fix round of
// 14 December 2026, A-M7) that sentence; for any other cause the step's
// general one (the code is kept; "" becomes the step's own).
func serverSetupDatabaseToolOffFor(code string) *serverSetupDatabaseToolOutcome {
	outcome := &serverSetupDatabaseToolOutcome{State: serverSetupDatabaseToolOff, Code: code}
	var words dbmWordsOut
	switch dbmCode(code) {
	case serverSetupDatabaseToolLeftCode:
		words = serverSetupDatabaseToolLeftWords
	case dbmCodeNoScreens, dbmCodeNotCarried, dbmCodeNoEngine:
		words = dbmStateOf(dbmCode(code), dbmReaderAdmin, 0, 0).Words
	case serverSetupLicenceRequiredCode, dbmCodeLicence:
		words = dbmStateOf(dbmCodeLicence, dbmReaderAdmin, 0, 0).Words
	default:
		if code == "" {
			outcome.Code = serverSetupDatabaseToolFailedCode
		}
		words = serverSetupDatabaseToolFailedWords
	}
	outcome.Words = &words
	return outcome
}

// serverSetupDatabaseToolDecided: a PERSON has turned the tool on or off on
// this server (fix round of 14 December 2026, A-M6 and B-M2): an install of
// the tool that no setup started (Components, the Databases card's offer, a
// bundle), a removal of it from Components (its audit row, the only record a
// removal leaves, written or still waiting in the audit queue), or a removal
// that took it along with another component.
// The tool step of an earlier plan of this same first setup (abandoned,
// failed, refused at admission) is the setup's own attempt, not a person's
// decision: it is told by its request identity, which every setup execution
// keeps on its step. installed says whether the tool is installed now (the
// last scan).
var serverSetupDatabaseToolDecided = func(p *Panel, ctx context.Context, requestID string) (bool, bool, error) {
	setupChildren, err := p.serverSetupDatabaseToolChildRequests(ctx)
	if err != nil {
		return false, false, err
	}
	rows, err := p.db.GetDB().QueryContext(ctx,
		`SELECT COALESCE(request_id, '') FROM service_operations WHERE service_id = ? AND kind = ?`,
		core.DBManagerServiceID, serviceOperationKindInstall)
	if err != nil {
		return false, false, err
	}
	decided := false
	for rows.Next() {
		var request string
		if err := rows.Scan(&request); err != nil {
			rows.Close()
			return false, false, err
		}
		if request != requestID && !setupChildren[request] {
			decided = true
		}
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return false, false, err
	}
	if !decided {
		// A removal's row may still wait in the audit queue while the panel's
		// database is busy (recordAudit; the small last round of 14 December
		// 2026). The queue is asked before the table: a row leaves it only
		// after it was written there.
		decided = p.auditPendingHas(serverSetupDatabaseToolRemovalRow)
	}
	if !decided {
		var removals int
		if err := p.db.GetDB().QueryRowContext(ctx,
			`SELECT (SELECT COUNT(*) FROM audit_logs WHERE action = ? OR action LIKE ? OR action LIKE ?)
			      + (SELECT COUNT(*) FROM service_operations WHERE kind = ? AND (service_id = ? OR ',' || COALESCE(package_name, '') || ',' LIKE ?))`,
			"service.uninstall:"+core.DBManagerServiceID, "service.uninstall.partial:"+core.DBManagerServiceID+" %",
			"service.uninstall.failed:"+core.DBManagerServiceID+" %",
			serviceOperationKindRemoveTogether, core.DBManagerServiceID, "%,"+core.DBManagerServiceID+",%").Scan(&removals); err != nil {
			return false, false, err
		}
		decided = removals > 0
	}
	installed := dbmCachedInstalled(p, ctx)
	return decided, installed != nil && installed[core.DBManagerServiceID], nil
}

// serverSetupDatabaseToolRemovalRow: an audit action of the tool's removal
// from Components, as the table query above matches it.
func serverSetupDatabaseToolRemovalRow(action string) bool {
	id := core.DBManagerServiceID
	return action == "service.uninstall:"+id || strings.HasPrefix(action, "service.uninstall.partial:"+id+" ") ||
		strings.HasPrefix(action, "service.uninstall.failed:"+id+" ")
}

// serverSetupEarlierEngineSteps: the engine steps ("service" of MariaDB or
// PostgreSQL) that an earlier run of this server's setup held, for an engine
// that engines names (this draft plans it and it is installed now) (alpha.169
// fix round: a first setup stopped once and
// reviewed again finds that engine installed, so its plan has no engine step
// of its own, and the tool stayed off on a new server). The rest of the
// decision is serverSetupTurnsOnDatabaseTool's: a new server, its first
// setup not finished, the tool not installed.
func (p *Panel) serverSetupEarlierEngineSteps(ctx context.Context, engines map[string]bool) ([]serverSetupPlanStep, error) {
	rows, err := p.db.GetDB().QueryContext(ctx, `SELECT execution_json FROM server_setup_executions`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var steps []serverSetupPlanStep
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		var execution serverSetupExecution
		if err := json.Unmarshal([]byte(raw), &execution); err != nil {
			return nil, err
		}
		for _, step := range execution.Steps {
			if step.Kind == "service" && (step.Target == "mariadb" || step.Target == "postgresql") && engines[step.Target] {
				steps = append(steps, serverSetupPlanStep{Kind: step.Kind, Target: step.Target})
			}
		}
	}
	return steps, rows.Err()
}

// serverSetupDatabaseToolChildRequests: the request identities of every
// setup execution's database tool step on this server.
func (p *Panel) serverSetupDatabaseToolChildRequests(ctx context.Context) (map[string]bool, error) {
	rows, err := p.db.GetDB().QueryContext(ctx, `SELECT execution_json FROM server_setup_executions`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	children := map[string]bool{}
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		var execution serverSetupExecution
		if err := json.Unmarshal([]byte(raw), &execution); err != nil {
			return nil, err
		}
		for _, step := range execution.Steps {
			if step.Kind == "database_tool" && step.RequestID != "" {
				children[step.RequestID] = true
			}
		}
	}
	return children, rows.Err()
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

// serverSetupSoftStep: an error of the step is its outcome, never the
// setup's failure. It records what is known and reports true.
func (p *Panel) serverSetupSoftStep(ctx context.Context, step *serverSetupExecutionStep, cause error) bool {
	if step.Kind != "database_tool" {
		return false
	}
	step.DatabaseTool = p.serverSetupDatabaseToolAfterError(ctx, *step, cause)
	log.Printf("server setup step %s: the database tool step ended with an error: %v; recorded %s (%s); the database engine stays installed and setup continues",
		step.ID, cause, step.DatabaseTool.State, step.DatabaseTool.Code)
	return true
}

// serverSetupDatabaseToolAfterError reads what the step came to after an
// error that is not itself a verified failure of the turn-on (fix round of
// 14 December 2026, B-S1): the step's own operation by its request identity
// and the installed set. The tool is there (or its operation succeeded): on,
// with whether the door listens. Its turn-on failed, or a licence refusal
// kept it from starting: off with that reason. Anything else: not known.
func (p *Panel) serverSetupDatabaseToolAfterError(ctx context.Context, step serverSetupExecutionStep, cause error) *serverSetupDatabaseToolOutcome {
	var op *serviceOperation
	if step.RequestID != "" {
		if found, err := p.serviceOperationByRequestID(ctx, step.RequestID); err == nil {
			op = &found
		}
	}
	installed := dbmCachedInstalled(p, ctx)
	if (installed != nil && installed[core.DBManagerServiceID]) || (op != nil && op.Status == serviceOperationSucceeded) {
		return &serverSetupDatabaseToolOutcome{State: serverSetupDatabaseToolOn, Listening: p.dbmDoorListening()}
	}
	if op != nil && op.Status == serviceOperationFailed {
		code := ""
		if op.Error != nil {
			code = op.Error.Code
		}
		return serverSetupDatabaseToolOffFor(code)
	}
	if errors.Is(cause, errServerSetupLicenseRequired) {
		return serverSetupDatabaseToolOffFor(serverSetupLicenceRequiredCode)
	}
	// No words: the setup's ready screen says "not known" in its own words
	// (setup.v7.dbtool.unknown), and nothing else shows this record's.
	return &serverSetupDatabaseToolOutcome{State: serverSetupDatabaseToolUnknown, Code: serverSetupDatabaseToolUnknownCode}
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
