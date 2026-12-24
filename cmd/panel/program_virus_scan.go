package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/alicelik/celikpanel/internal/nodesite"
	"github.com/alicelik/celikpanel/internal/serviceapps"
	"github.com/alicelik/celikpanel/internal/siteruntime"
	"github.com/alicelik/celikpanel/internal/transport"
)

// "This program may have uploaded files checked for viruses" (beta.10, D-058;
// the door itself is cmd/agent/virus_door.go).
//
//	GET /api/v1/domains/{id}/program/virus-scan   the switch and what is true on the server
//	PUT /api/v1/domains/{id}/program/virus-scan   {"allowed": true|false}
//
// The record is the site's (program_virus_scan); the server is brought to all
// records together (syncVirusDoor), so one lost answer is put right by the
// next change, by the switch's "try again" or by the step after the panel's
// next start. A program that is started or removed takes the switch with it
// through virusDoorBeforeStart and virusDoorAfterChange; neither ever keeps
// a program from starting.
//
// "Bu program yüklenen dosyaları virüse karşı taratabilsin": izin sitenindir;
// sunucu her zaman bütün kayıtlara birlikte getirilir. Bir programın
// başlamasını hiçbir zaman engellemez.

// virusDoorMayChange is the one place that says who may switch it: everyone who
// may open the site's program page. For the administrator alone, return
// callerIsAdministrator(r).
func virusDoorMayChange(r *http.Request) bool { return true }

var requestIdentityRouteProgramVirusScan = requestIdentityRoute{
	pattern: "/api/v1/domains/{id}/program/virus-scan", optional: true,
	timeout: 2*agentRPCMutationTimeout + time.Minute,
}

// Seams (tests replace them).
var (
	virusDoorSyncCall = func(p *Panel, ctx context.Context, programs []transport.VirusDoorProgram) (transport.VirusDoorSyncResponse, error) {
		var resp transport.VirusDoorSyncResponse
		err := p.callAgentContext(ctx, "Agent.SyncVirusDoorV1",
			&transport.VirusDoorSyncRequest{ExpectedBuildCommit: strings.TrimSpace(buildCommit), Programs: programs}, &resp)
		return resp, err
	}
	virusDoorStateCall = func(p *Panel, ctx context.Context, program transport.VirusDoorProgram) (transport.VirusDoorState, error) {
		var state transport.VirusDoorState
		err := p.callAgentContext(ctx, "Agent.VirusDoorStateV1", &transport.VirusDoorStateRequest{Program: program}, &state)
		return state, err
	}
	virusDoorRestart = (*Panel).restartSiteProgram

	virusDoorFirstWait = 5 * time.Minute
	virusDoorRetry     = 5 * time.Minute
	virusDoorAttempts  = 12
)

// virusDoorMu keeps two syncs from sending an older set after a newer one.
var virusDoorMu sync.Mutex

const (
	siteProgramRuntime = "runtime"
	siteProgramService = "service"
	siteProgramNode    = "node"
)

// siteProgram is the one program a site can have.
type siteProgram struct {
	SiteID int
	ID     int
	Kind   string
	transport.VirusDoorProgram
}

// siteProgramsQuery reads the programs of the sites, or of those the switch is on
// for. A site has one: a runtime app, a service app or its own Node.js app.
const siteProgramsQuery = `
	SELECT s.id, d.id, d.name, COALESCE(ra.id, 0), COALESCE(sa.id, 0), COALESCE(s.project_type, 'php')
	FROM sites s
	JOIN domains d ON d.id = s.domain_id
	LEFT JOIN runtime_apps ra ON ra.site_id = s.id
	LEFT JOIN service_app_installs sa ON sa.site_id = s.id`

func scanSiteProgram(row interface{ Scan(...any) error }) (siteProgram, error) {
	var out siteProgram
	var runtimeID, serviceID int
	var projectType string
	if err := row.Scan(&out.SiteID, &out.DomainID, &out.Domain, &runtimeID, &serviceID, &projectType); err != nil {
		return out, err
	}
	switch {
	case runtimeID > 0:
		out.Kind, out.ID, out.Unit = siteProgramRuntime, runtimeID, siteruntime.UnitName(runtimeID)
	case serviceID > 0:
		out.Kind, out.ID, out.Unit = siteProgramService, serviceID, serviceapps.UnitName(serviceID)+".service"
	case projectType == "node":
		out.Kind, out.ID, out.Unit = siteProgramNode, out.SiteID, nodesite.UnitName(out.SiteID)
	}
	return out, nil
}

// allowedPrograms are the programs that may pass now. starting stands in for
// its site's program, for a Node.js app is started before its site's record
// names it; like every other it passes only while the switch is on.
func (p *Panel) allowedPrograms(ctx context.Context, starting *transport.VirusDoorProgram) ([]transport.VirusDoorProgram, error) {
	rows, err := p.db.GetDB().QueryContext(ctx, siteProgramsQuery+` JOIN program_virus_scan v ON v.site_id = s.id ORDER BY s.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []transport.VirusDoorProgram{}
	for rows.Next() {
		program, err := scanSiteProgram(rows)
		if err != nil {
			return nil, err
		}
		if starting != nil && program.DomainID == starting.DomainID {
			program.VirusDoorProgram = *starting
		}
		if program.Unit != "" {
			out = append(out, program.VirusDoorProgram)
		}
	}
	return out, rows.Err()
}

// syncVirusDoor brings the server to the records. A record that cannot be
// read sends nothing: an empty list would close the door to everyone.
func (p *Panel) syncVirusDoor(ctx context.Context, starting *transport.VirusDoorProgram) error {
	virusDoorMu.Lock()
	defer virusDoorMu.Unlock()
	programs, err := p.allowedPrograms(ctx, starting)
	if err != nil {
		return err
	}
	resp, err := virusDoorSyncCall(p, ctx, programs)
	if err != nil {
		return err
	}
	if resp.Note != "" {
		log.Printf("virus door: %s", resp.Note)
	}
	if resp.Error != "" {
		return &virusDoorRefused{resp.Error}
	}
	return nil
}

// virusDoorRefused is the Agent's own answer, as against no answer.
type virusDoorRefused struct{ message string }

func (e *virusDoorRefused) Error() string { return e.message }

func (p *Panel) virusScanAllowed(ctx context.Context, siteID int) (bool, error) {
	var one int
	err := p.db.GetDB().QueryRowContext(ctx, `SELECT 1 FROM program_virus_scan WHERE site_id = ?`, siteID).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

// virusDoorBeforeStart gives a program that is about to start what its site's
// switch says. A failure is logged and never stops the start.
func (p *Panel) virusDoorBeforeStart(ctx context.Context, siteID int, program transport.VirusDoorProgram) {
	if p == nil || p.db == nil {
		return
	}
	allowed, err := p.virusScanAllowed(ctx, siteID)
	if err == nil && allowed {
		err = p.syncVirusDoor(ctx, &program)
	}
	if err != nil {
		log.Printf("virus door: %s starts without it: %v", program.Unit, err)
	}
}

// virusDoorAfterChange follows a site's record that changed: it takes back what
// a program that is gone was given (the site's switch stays for the next one),
// and gives a Node.js app again what another site's sync took while the record
// did not name it yet.
func (p *Panel) virusDoorAfterChange(ctx context.Context, siteID int) {
	if p == nil || p.db == nil {
		return
	}
	allowed, err := p.virusScanAllowed(ctx, siteID)
	if err == nil && allowed {
		err = p.syncVirusDoor(ctx, nil)
	}
	if err != nil {
		log.Printf("virus door: after the change of site %d's program: %v", siteID, err)
	}
}

// startVirusDoorStep brings the door to this release and to the records some
// minutes after the start, while the server is quiet, never inside an update.
func (p *Panel) startVirusDoorStep() {
	go func() {
		time.Sleep(virusDoorFirstWait)
		for attempt := 0; attempt < virusDoorAttempts; attempt++ {
			ctx, cancel := context.WithTimeout(context.Background(), agentRPCMutationTimeout+time.Minute)
			done := p.virusDoorOnce(ctx)
			cancel()
			if done {
				return
			}
			time.Sleep(virusDoorRetry)
		}
		log.Printf("virus door: the step after the start did not finish; it runs again at the next start")
	}()
}

func (p *Panel) virusDoorOnce(ctx context.Context) bool {
	release, ok := p.tryBackgroundServiceMutation(ctx)
	if !ok {
		return false
	}
	defer release()
	if err := p.syncVirusDoor(ctx, nil); err != nil {
		log.Printf("virus door: the step after the start: %v", err)
		return false
	}
	return true
}

// restartSiteProgram restarts a running program through its own page's way.
func (p *Panel) restartSiteProgram(ctx context.Context, program siteProgram) (restarted bool, err error) {
	switch program.Kind {
	case siteProgramNode:
		return nodeSiteEnvRestart(p, ctx, program.SiteID)
	case siteProgramRuntime:
		a, err := p.runtimeAppByID(ctx, program.ID)
		if err != nil {
			return false, err
		}
		state, err := p.runtimeAppNativeOps().unitState(ctx, a.ID)
		if err != nil || state.Error != "" || !state.State.Active {
			return false, answerError(err, state.Error)
		}
		resp, err := p.runtimeAppNativeOps().control(ctx, a.control("restart"))
		return true, answerError(err, resp.Error)
	case siteProgramService:
		in, err := p.serviceAppInstallByID(ctx, program.ID)
		if err != nil {
			return false, err
		}
		state, err := p.serviceAppNativeOps().unitState(ctx, in.ID)
		if err != nil || state.Error != "" || !state.State.Active {
			return false, answerError(err, state.Error)
		}
		resp, err := p.serviceAppNativeOps().control(ctx, in.control("restart"))
		return true, answerError(err, resp.Error)
	}
	return false, nil
}

func answerError(err error, refusal string) error {
	if err == nil && refusal != "" {
		return errors.New(refusal)
	}
	return err
}

// programVirusScanRefusals are the reasons of the route; the screen words
// each (err.PROGRAM_VIRUS_SCAN.<reason>), held equal by a test.
var programVirusScanRefusals = map[string]bool{
	"invalid_request": true, "not_allowed": true, "no_program": true, "busy": true,
	"server_unknown": true, "server_refused": true, "restart": true,
}

func writeProgramVirusScanRefusal(w http.ResponseWriter, r *http.Request, status int, reason, message string) {
	if !callerIsAdministrator(r) {
		message = ""
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(apiErrorBody{Error: message, Code: "PROGRAM_VIRUS_SCAN", Reason: reason})
}

// programVirusScanView is the switch and, when the server answered, what is
// true there.
type programVirusScanView struct {
	// Program is false for a site without a program: there is nothing to show.
	Program   bool `json:"program"`
	Allowed   bool `json:"allowed"`
	MayChange bool `json:"may_change"`
	// Known: the server answered; the fields below are its answer.
	Known bool `json:"known"`
	// Applied: the server does what the switch says.
	Applied bool `json:"applied"`
	// AllowedByOwner: the server's owner put the account on the door's list by
	// hand, so it passes whatever the switch says.
	AllowedByOwner bool   `json:"allowed_by_owner"`
	Socket         string `json:"socket,omitempty"`
	Variable       string `json:"variable,omitempty"`
	OwnVariable    bool   `json:"own_variable"`
	FileLimitBytes int64  `json:"file_limit_bytes,omitempty"`
	Door           string `json:"door,omitempty"`
	Scanner        string `json:"scanner,omitempty"`
	// ScannerProgram and ScannerComponent name the antivirus and its page.
	ScannerProgram   string `json:"scanner_program,omitempty"`
	ScannerComponent string `json:"scanner_component,omitempty"`
}

// virusDoorDoes: the server does for this program what the switch says.
func virusDoorDoes(state transport.VirusDoorState, allowed bool) bool {
	return state.Error == "" && state.Allowed == allowed && (state.Given == allowed || state.Kept)
}

func (p *Panel) programVirusScan(ctx context.Context, r *http.Request, program siteProgram, allowed bool) programVirusScanView {
	view := programVirusScanView{Program: program.Unit != "", Allowed: allowed, MayChange: virusDoorMayChange(r)}
	if !view.Program {
		return view
	}
	state, err := virusDoorStateCall(p, ctx, program.VirusDoorProgram)
	if err != nil || state.Error != "" {
		log.Printf("virus door: the state of %s: %v", program.Unit, answerError(err, state.Error))
		return view
	}
	view.Known = true
	view.Applied, view.AllowedByOwner = virusDoorDoes(state, allowed), state.AllowedByOwner
	view.Socket, view.Variable, view.OwnVariable, view.FileLimitBytes = state.Socket, state.Variable, state.OwnVariable, state.FileLimitBytes
	view.Door, view.Scanner, view.ScannerProgram, view.ScannerComponent = state.Door, state.Scanner, state.Program, state.Component
	return view
}

func (p *Panel) handleProgramVirusScan(w http.ResponseWriter, r *http.Request, domainID int) {
	ctx := r.Context()
	program, err := scanSiteProgram(p.db.GetDB().QueryRowContext(ctx, siteProgramsQuery+` WHERE d.id = ?`, domainID))
	if errors.Is(err, sql.ErrNoRows) {
		writeProgramVirusScanRefusal(w, r, http.StatusNotFound, "no_program", "this domain has no website")
		return
	}
	if err != nil {
		writeServerError(w, err)
		return
	}
	allowed, err := p.virusScanAllowed(ctx, program.SiteID)
	if err != nil {
		writeServerError(w, err)
		return
	}
	if r.Method == http.MethodGet {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(p.programVirusScan(ctx, r, program, allowed))
		return
	}
	if !virusDoorMayChange(r) {
		writeProgramVirusScanRefusal(w, r, http.StatusForbidden, "not_allowed", "")
		return
	}
	var req struct {
		Allowed *bool `json:"allowed"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<10)).Decode(&req); err != nil || req.Allowed == nil {
		writeProgramVirusScanRefusal(w, r, http.StatusBadRequest, "invalid_request", "allowed must be true or false")
		return
	}
	if program.Unit == "" && *req.Allowed {
		writeProgramVirusScanRefusal(w, r, http.StatusConflict, "no_program", "Nothing was changed: this website has no program.")
		return
	}
	if busy, err := p.siteProgramBusy(ctx, program); err != nil {
		writeServerError(w, err)
		return
	} else if busy {
		writeProgramVirusScanRefusal(w, r, http.StatusConflict, "busy", "Nothing was changed: an operation of this program is still running.")
		return
	}
	reportOperationPlan(ctx, "save", "server", "restart")
	reportOperationStep(ctx, "save")
	opCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*agentRPCMutationTimeout)
	defer cancel()
	// What the program was given is asked before the record changes: from then
	// on another site's sync carries this choice out too.
	before, beforeErr := transport.VirusDoorState{}, error(nil)
	if program.Unit != "" {
		before, beforeErr = virusDoorStateCall(p, opCtx, program.VirusDoorProgram)
	}
	statement := `DELETE FROM program_virus_scan WHERE site_id = ?`
	if *req.Allowed {
		statement = `INSERT INTO program_virus_scan (site_id) VALUES (?) ON CONFLICT(site_id) DO NOTHING`
	}
	if _, err := p.db.GetDB().ExecContext(opCtx, statement, program.SiteID); err != nil {
		writeServerError(w, err)
		return
	}
	if *req.Allowed != allowed {
		p.auditDetailed(r, "domain.program.virus_scan", "domain", domainID, map[string]any{"allowed": *req.Allowed})
	}
	reportOperationStep(ctx, "server")
	if err := p.syncVirusDoor(opCtx, nil); err != nil {
		var refused *virusDoorRefused
		if errors.As(err, &refused) {
			// The Agent brings what it can and names the rest: another site's
			// trouble is not this save's.
			if state, stateErr := virusDoorStateCall(p, opCtx, program.VirusDoorProgram); program.Unit != "" && stateErr == nil && virusDoorDoes(state, *req.Allowed) {
				log.Printf("virus door: %v", err)
				err = nil
			}
		}
		if err != nil {
			reason, message := "server_unknown", "The choice is saved, but the server did not answer, so it is not known whether it counts there yet ("
			if errors.As(err, &refused) {
				reason, message = "server_refused", "The choice is saved, but the server could not carry it out ("
			}
			writeProgramVirusScanRefusal(w, r, http.StatusConflict, reason, message+firstLineOf(err.Error())+"). Look at this page again; a running program needs a restart.")
			return
		}
	}
	reportOperationStep(ctx, "restart")
	restarted := false
	// Only a program that runs without the variable, or still with it, needs
	// the restart; one with a value of its own never does.
	if program.Unit != "" && !before.OwnVariable && (beforeErr != nil || before.Error != "" || before.Given != *req.Allowed) {
		if restarted, err = virusDoorRestart(p, opCtx, program); err != nil {
			writeProgramVirusScanRefusal(w, r, http.StatusConflict, "restart",
				fmt.Sprintf("The choice is saved and counts on the server, but the program could not be restarted (%s). Restart it with its own button.", firstLineOf(err.Error())))
			return
		}
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(struct {
		programVirusScanView
		Restarted bool `json:"restarted"`
	}{p.programVirusScan(opCtx, r, program, *req.Allowed), restarted})
}

func (p *Panel) siteProgramBusy(ctx context.Context, program siteProgram) (bool, error) {
	switch program.Kind {
	case siteProgramRuntime:
		op, ok, err := p.latestRuntimeAppOperation(ctx, program.ID)
		return ok && op.State == "running", err
	case siteProgramService:
		op, ok, err := p.latestServiceAppOperation(ctx, program.ID)
		return ok && op.State == "running", err
	}
	return false, nil
}
