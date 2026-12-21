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

	"github.com/alicelik/celikpanel/internal/transport"
)

// Search inside messages (21 Dec 2026), administrator only (the /api/v1/mail/
// prefix), server-wide:
//
//	GET  /api/v1/mail/search  the wish, the background pass and what the
//	                          server holds
//	POST /api/v1/mail/search  {"op": "on"}       steps: check, settings
//	                                             (off while preparing),
//	                                             package, mailboxes
//	                          {"op": "off"}      steps: check, stop, settings,
//	                                             mailboxes (index files go)
//	                          {"op": "stop"}     the pass waits
//	                          {"op": "continue"} the pass goes on
//
// Index first, then switch on. While the server's settings say on, a search
// in a mailbox whose index is far behind waits for it and fails after the
// mail store's search timeout (it does not fall back to reading the messages;
// measured), and the indexing processes are shared by everybody. So On
// writes the server's settings in their off form, installs the package (searches read the
// messages, as before); the pass then builds every mailbox's index with the
// index settings given to its one command; and only when the pass has looked
// at every mailbox does the worker write the on form (checked, reloaded, put
// back when refused). active records that the on form is written.
//
// The pass is the long-work pattern of the remote backup worker: one
// goroutine takes the mailboxes one at a time in the order of their ids and
// keeps where it is in mail_search_index, so a screen that polls only reads
// the row and never starts a second pass, and a restart continues after the
// last mailbox it finished. A mailbox whose call did not answer is asked again
// at the next turn: the Agent indexes one mailbox at a time on the whole
// server and answers "busy" while an earlier call still runs, so the same
// mailbox never runs twice; a mailbox asked again after the Agent restarted
// continues from what the index already holds (the mail store indexes only
// what it has not indexed yet). A mailbox that could not be indexed is counted
// and passed; it is not asked again within the same pass.
//
// A second goroutine looks once a minute: while the on form is active and the
// disk that keeps the mail has less than the floor free, it writes the off
// form and keeps the index files (the administrator frees space and presses
// Continue); while the row says the pass waits and the Agent still reports a
// run, it sends Stop again (a Stop that arrived before the run began).
//
// An update turns nothing on: the part waits for the administrator's press,
// because it installs a package and reads every existing message once. A new
// mail setup turns it on (runMailProfileInstall), but not on a server whose
// mail programs were already installed.
//
// İleti içinde arama: yalnız yönetici, sunucu geneli. Önce dizin, sonra açma:
// sunucunun ayarları kutular dizinlenirken kapalı kalır, bütün kutulara
// bakıldığında açılır. Disk dolmaya yaklaşırsa açık ayarlar kapatılır.

const (
	mailSearchPath = "/api/v1/mail/search"

	mailSearchModeIndex  = "index"
	mailSearchModeRemove = "remove"

	mailSearchIdle    = "idle"
	mailSearchRunning = "running"
	mailSearchHeld    = "held"

	errCodeMailSearchOp = "MAIL_SEARCH_OP_INVALID"
)

var (
	// mailSearchTick is how often the worker and the guard look.
	mailSearchTick = time.Minute
	// mailSearchRecheckEvery: once a day the pass looks at every mailbox
	// again, so mail delivered or copied in since is indexed before anybody
	// searches it (a mailbox with nothing new costs a few hundredths of a
	// second: measured).
	mailSearchRecheckEvery = 24 * time.Hour
)

// Seams for tests.
var (
	mailSearchAgentStatus = func(p *Panel, ctx context.Context) (transport.MailSearchStatus, error) {
		var status transport.MailSearchStatus
		err := p.callAgentContext(ctx, "Agent.MailSearchStatusV1", &transport.Empty{}, &status)
		return status, err
	}
	mailSearchAgentPackage = func(p *Panel, ctx context.Context) (transport.MailSearchApplyResponse, error) {
		var resp transport.MailSearchApplyResponse
		err := p.callAgentContext(ctx, "Agent.MailSearchPackageV1", &transport.MailSearchPackageRequest{ExpectedBuildCommit: strings.TrimSpace(buildCommit)}, &resp)
		return resp, err
	}
	mailSearchAgentApply = func(p *Panel, ctx context.Context, enabled bool) (transport.MailSearchApplyResponse, error) {
		var resp transport.MailSearchApplyResponse
		err := p.callAgentContext(ctx, "Agent.MailSearchApplyV1", &transport.MailSearchApplyRequest{ExpectedBuildCommit: strings.TrimSpace(buildCommit), Enabled: enabled}, &resp)
		return resp, err
	}
	mailSearchAgentMailbox = func(p *Panel, ctx context.Context, address string, remove bool) (transport.MailSearchMailboxResponse, error) {
		var resp transport.MailSearchMailboxResponse
		err := p.callAgentContext(ctx, "Agent.MailSearchMailboxV1", &transport.MailSearchMailboxRequest{ExpectedBuildCommit: strings.TrimSpace(buildCommit), Address: address, Remove: remove}, &resp)
		return resp, err
	}
	mailSearchAgentStop = func(p *Panel, ctx context.Context) (transport.MailSearchStopResponse, error) {
		var resp transport.MailSearchStopResponse
		err := p.callAgentContext(ctx, "Agent.MailSearchStopV1", &transport.MailSearchStopRequest{ExpectedBuildCommit: strings.TrimSpace(buildCommit)}, &resp)
		return resp, err
	}
)

// mailSearchMu serialises the administrator's presses (On, Off, Stop,
// Continue) and the worker's writes of the row.
var mailSearchMu sync.Mutex

// mailSearchRow is the server's one row.
type mailSearchRow struct {
	Enabled      bool
	Active       bool
	Mode         string
	State        string
	Pass         int64
	Cursor       int64
	Current      int64
	Failed       int
	FailureClass string
	ReasonCode   string
	Detail       string
	ApplyState   string
	ApplyCode    string
	ApplyDetail  string
	StartedAt    string
	FinishedAt   string
}

func (p *Panel) readMailSearchRow(ctx context.Context) (mailSearchRow, error) {
	var row mailSearchRow
	var enabled, active int
	err := p.db.GetDB().QueryRowContext(ctx, `
		SELECT enabled, active, mode, state, pass, cursor, COALESCE(current_account_id, 0), failed, failure_class, reason_code, detail,
		       apply_state, apply_code, apply_detail, COALESCE(started_at, ''), COALESCE(finished_at, '')
		FROM mail_search_index WHERE id = 1`).Scan(&enabled, &active, &row.Mode, &row.State, &row.Pass, &row.Cursor, &row.Current, &row.Failed,
		&row.FailureClass, &row.ReasonCode, &row.Detail, &row.ApplyState, &row.ApplyCode, &row.ApplyDetail, &row.StartedAt, &row.FinishedAt)
	row.Enabled, row.Active = enabled == 1, active == 1
	return row, err
}

// mailSearchView is what the screen reads.
type mailSearchView struct {
	Enabled bool `json:"enabled"`
	// Active: the server's settings say on (the index is ready).
	Active       bool   `json:"active"`
	Mode         string `json:"mode"`
	State        string `json:"state"`
	Done         int    `json:"done"`
	Total        int    `json:"total"`
	Current      string `json:"current,omitempty"`
	Failed       int    `json:"failed"`
	FailureClass string `json:"failure_class,omitempty"`
	ReasonCode   string `json:"reason_code,omitempty"`
	Detail       string `json:"detail,omitempty"`
	Apply        struct {
		State  string `json:"state,omitempty"`
		Code   string `json:"code,omitempty"`
		Detail string `json:"detail,omitempty"`
	} `json:"apply"`
	StartedAt     string                      `json:"started_at,omitempty"`
	FinishedAt    string                      `json:"finished_at,omitempty"`
	Server        *transport.MailSearchStatus `json:"server,omitempty"`
	ServerUnknown string                      `json:"server_unknown,omitempty"`
}

func (p *Panel) mailSearchView(ctx context.Context) (mailSearchView, error) {
	row, err := p.readMailSearchRow(ctx)
	if err != nil {
		return mailSearchView{}, err
	}
	view := mailSearchView{Enabled: row.Enabled, Active: row.Active, Mode: row.Mode, State: row.State, Failed: row.Failed,
		FailureClass: row.FailureClass, ReasonCode: row.ReasonCode, Detail: row.Detail,
		StartedAt: row.StartedAt, FinishedAt: row.FinishedAt}
	view.Apply.State, view.Apply.Code, view.Apply.Detail = row.ApplyState, row.ApplyCode, row.ApplyDetail
	db := p.db.GetDB()
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*), COALESCE(SUM(CASE WHEN id <= ? THEN 1 ELSE 0 END), 0) FROM email_accounts`, row.Cursor).
		Scan(&view.Total, &view.Done); err != nil {
		return view, err
	}
	if row.State == mailSearchRunning && row.Current > 0 {
		if err := db.QueryRowContext(ctx, `SELECT address FROM email_accounts WHERE id = ?`, row.Current).Scan(&view.Current); err != nil && !errors.Is(err, sql.ErrNoRows) {
			return view, err
		}
	}
	return view, nil
}

func (p *Panel) handleMailSearch(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	switch r.Method {
	case http.MethodGet:
		view, err := p.mailSearchView(r.Context())
		if err != nil {
			writeServerError(w, err)
			return
		}
		status, err := mailSearchAgentStatus(p, r.Context())
		if err != nil {
			view.ServerUnknown = "the server's search settings could not be read just now"
		} else {
			view.Server = &status
		}
		_ = json.NewEncoder(w).Encode(view)
	case http.MethodPost:
		var request struct {
			Op string `json:"op"`
		}
		if err := decodeStrictJSON(w, r, &request); err != nil {
			writeClientError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		switch request.Op {
		case "on":
			p.turnMailSearchOn(w, r)
		case "off":
			p.turnMailSearchOff(w, r)
		case "stop", "continue":
			p.holdMailSearch(w, r, request.Op == "stop")
		default:
			writeCodedError(w, http.StatusBadRequest, errCodeMailSearchOp, "op must be on, off, stop or continue", "")
		}
	default:
		w.Header().Set("Allow", "GET, POST")
		writeClientError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

// recordMailSearchApply stores how the server took the last On or Off.
func (p *Panel) recordMailSearchApply(ctx context.Context, resp transport.MailSearchApplyResponse, callErr error) string {
	state, code, detail := "applied", "", ""
	switch {
	case callErr != nil:
		state, code, detail = "unknown", transport.MailSearchCodeInterrupted, "the server did not answer; whether it took the change is not known"
	case resp.Applied:
	case resp.Class == transport.MailSearchPrerequisite:
		state, code, detail = "refused", resp.Code, resp.Error
	case resp.Class == transport.MailSearchUnknownResult:
		state, code, detail = "unknown", resp.Code, resp.Error
	default:
		state, code, detail = "failed", resp.Code, resp.Error
	}
	if _, err := p.db.GetDB().ExecContext(ctx, `UPDATE mail_search_index SET apply_state = ?, apply_code = ?, apply_detail = ?,
		updated_at = datetime('now') WHERE id = 1`, state, boundText(code, 64), boundText(detail, 1000)); err != nil {
		log.Printf("[mail-search] record the apply: %v", err)
	}
	return state
}

// mailSearchAnswer writes the press's answer: the state of the apply and the
// server's own answer (its code and words for the screen).
func mailSearchAnswer(w http.ResponseWriter, state string, resp transport.MailSearchApplyResponse, callErr error) {
	answer := map[string]any{"state": state, "result": resp}
	if callErr != nil {
		answer["unknown"] = "the server did not answer; whether it took the change is not known"
	}
	_ = json.NewEncoder(w).Encode(answer)
}

// mailSearchDiskLow: the disk that keeps the mail has no more than the floor
// free (a space that could not be read is not taken as low here; the
// mailbox runs refuse it themselves).
func mailSearchDiskLow(status transport.MailSearchStatus) bool {
	return status.FreeKnown && status.FreeBytes <= transport.MailSearchDiskFloorBytes
}

// mailSearchDiskDetail is the short technical line kept with the refusal.
func mailSearchDiskDetail(free int64) string {
	return fmt.Sprintf("%.1f GB free on the disk that keeps the mail; at least %d GB is needed", float64(free)/(1<<30), transport.MailSearchDiskFloorBytes>>30)
}

// writeMailSearchDiskLow refuses On or Continue while the disk is near full,
// with the same reason the switch-off gives.
func writeMailSearchDiskLow(w http.ResponseWriter, free int64) {
	writeCodedErrorVars(w, http.StatusConflict, transport.MailSearchCodeDiskLow,
		"the disk that keeps the mail is nearly full; nothing was changed: "+mailSearchDiskDetail(free), "",
		nil, map[string]string{"free_gb": fmt.Sprintf("%.1f", float64(free)/(1<<30))})
}

// turnMailSearchOn: the settings in their off form, the package, then the
// pass over the mailboxes; the worker writes the on form when the pass has
// looked at every mailbox. Nothing is saved as wished until the server took
// the off form.
func (p *Panel) turnMailSearchOn(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	reportOperationPlan(ctx, "check", "settings", "package", "mailboxes")
	reportOperationStep(ctx, "check")
	if !mailSearchMu.TryLock() {
		writeCodedError(w, http.StatusConflict, transport.MailSearchCodeBusy, "another change of search inside messages is running; nothing was changed", "")
		return
	}
	defer mailSearchMu.Unlock()
	row, err := p.readMailSearchRow(ctx)
	if err != nil {
		writeServerError(w, err)
		return
	}
	if row.Enabled {
		// Already on or being prepared (a screen that was not refreshed).
		mailSearchAnswer(w, "applied", transport.MailSearchApplyResponse{Applied: true}, nil)
		return
	}
	status, err := mailSearchAgentStatus(p, ctx)
	if err != nil {
		writeCodedError(w, http.StatusServiceUnavailable, transport.MailSearchCodeUnreadable, "the server's search settings could not be read; nothing was changed", "")
		return
	}
	if status.State == transport.MailSearchUnsupported || status.State == transport.MailSearchEdited {
		resp := transport.MailSearchApplyResponse{Code: status.Code, Error: status.Detail, Class: transport.MailSearchClassOf(status.Code)}
		mailSearchAnswer(w, p.recordMailSearchApply(ctx, resp, nil), resp, nil)
		return
	}
	if mailSearchDiskLow(status) {
		writeMailSearchDiskLow(w, status.FreeBytes)
		return
	}
	// The settings say off first and stay off while the mailboxes are
	// prepared: the package's own file turns the index on, and installing it
	// may restart the mail store at once (Ubuntu), so the off form must be on
	// disk before it. Searches keep reading the messages until every mailbox
	// was looked at.
	reportOperationStep(ctx, "settings")
	resp, err := mailSearchAgentApply(p, ctx, false)
	if err != nil || !resp.Applied {
		mailSearchAnswer(w, p.recordMailSearchApply(ctx, resp, err), resp, err)
		return
	}
	reportOperationStep(ctx, "package")
	resp, err = mailSearchAgentPackage(p, ctx)
	state := p.recordMailSearchApply(ctx, resp, err)
	if err != nil || !resp.Applied {
		mailSearchAnswer(w, state, resp, err)
		return
	}
	reportOperationStep(ctx, "mailboxes")
	if err := p.startMailSearchPass(ctx, true, mailSearchModeIndex); err != nil {
		writeServerError(w, err)
		return
	}
	p.auditDetailed(r, "mail.search.on", "mail_search_index", 1, nil)
	mailSearchAnswer(w, state, resp, nil)
}

// turnMailSearchOff: the mailbox being indexed stops, the settings say off,
// then the pass deletes every mailbox's index files (no message is touched).
// The package stays: removing it would leave its own settings file naming a
// module that is gone, and the mail store would not start (measured).
func (p *Panel) turnMailSearchOff(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	reportOperationPlan(ctx, "check", "stop", "settings", "mailboxes")
	reportOperationStep(ctx, "check")
	if !mailSearchMu.TryLock() {
		writeCodedError(w, http.StatusConflict, transport.MailSearchCodeBusy, "another change of search inside messages is running; nothing was changed", "")
		return
	}
	defer mailSearchMu.Unlock()
	status, err := mailSearchAgentStatus(p, ctx)
	if err != nil {
		writeCodedError(w, http.StatusServiceUnavailable, transport.MailSearchCodeUnreadable, "the server's search settings could not be read; nothing was changed", "")
		return
	}
	if status.State == transport.MailSearchEdited {
		resp := transport.MailSearchApplyResponse{Code: status.Code, Error: status.Detail, Class: transport.MailSearchClassOf(status.Code)}
		mailSearchAnswer(w, p.recordMailSearchApply(ctx, resp, nil), resp, nil)
		return
	}
	if status.State == transport.MailSearchUnsupported {
		// No mail store here keeps an index any more: only the wish goes.
		if _, err := p.db.GetDB().ExecContext(ctx, `UPDATE mail_search_index SET enabled = 0, active = 0, state = 'idle', pass = pass + 1,
			current_account_id = NULL, reason_code = '', failure_class = '', detail = '', updated_at = datetime('now') WHERE id = 1`); err != nil {
			writeServerError(w, err)
			return
		}
		resp := transport.MailSearchApplyResponse{Applied: true}
		p.auditDetailed(r, "mail.search.off", "mail_search_index", 1, nil)
		mailSearchAnswer(w, p.recordMailSearchApply(ctx, resp, nil), resp, nil)
		return
	}
	reportOperationStep(ctx, "stop")
	if _, err := p.db.GetDB().ExecContext(ctx, `UPDATE mail_search_index SET state = 'held', reason_code = ?, failure_class = '',
		detail = '', updated_at = datetime('now') WHERE id = 1 AND state = 'running'`, transport.MailSearchCodeStopped); err != nil {
		writeServerError(w, err)
		return
	}
	if _, err := mailSearchAgentStop(p, ctx); err != nil {
		log.Printf("[mail-search] stop before turning off: %v", err)
	}
	reportOperationStep(ctx, "settings")
	resp, err := mailSearchAgentApply(p, ctx, false)
	state := p.recordMailSearchApply(ctx, resp, err)
	if err != nil || !resp.Applied {
		mailSearchAnswer(w, state, resp, err)
		return
	}
	if _, err := p.db.GetDB().ExecContext(ctx, `UPDATE mail_search_index SET active = 0, updated_at = datetime('now') WHERE id = 1`); err != nil {
		writeServerError(w, err)
		return
	}
	reportOperationStep(ctx, "mailboxes")
	if status.PackageInstalled {
		err = p.startMailSearchPass(ctx, false, mailSearchModeRemove)
	} else {
		_, err = p.db.GetDB().ExecContext(ctx, `UPDATE mail_search_index SET enabled = 0, state = 'idle', pass = pass + 1, current_account_id = NULL,
			reason_code = '', failure_class = '', detail = '', updated_at = datetime('now') WHERE id = 1`)
	}
	if err != nil {
		writeServerError(w, err)
		return
	}
	p.auditDetailed(r, "mail.search.off", "mail_search_index", 1, nil)
	mailSearchAnswer(w, state, resp, nil)
}

// startMailSearchPass saves the wish and starts a pass from the first
// mailbox. A pass that prepares the index starts with the on form not active.
func (p *Panel) startMailSearchPass(ctx context.Context, enabled bool, mode string) error {
	value := 0
	if enabled {
		value = 1
	}
	_, err := p.db.GetDB().ExecContext(ctx, `UPDATE mail_search_index SET enabled = ?, active = 0, mode = ?, state = 'running', pass = pass + 1, cursor = 0,
		current_account_id = NULL, failed = 0, failure_class = '', reason_code = '', detail = '', started_at = datetime('now'),
		finished_at = NULL, updated_at = datetime('now') WHERE id = 1`, value, mode)
	if err == nil {
		wakeMailSearchWorker()
	}
	return err
}

// holdMailSearch: Stop makes the pass wait (the mailbox being indexed stops;
// what it indexed stays); Continue lets it go on after the last mailbox it
// finished. Continue is refused while the disk that keeps the mail is near
// full, as On is. The answer says whether anything changed, or why not.
func (p *Panel) holdMailSearch(w http.ResponseWriter, r *http.Request, stop bool) {
	ctx := r.Context()
	if !stop {
		row, err := p.readMailSearchRow(ctx)
		if err != nil {
			writeServerError(w, err)
			return
		}
		if row.State == mailSearchHeld && row.Mode == mailSearchModeIndex {
			status, err := mailSearchAgentStatus(p, ctx)
			if err != nil {
				writeCodedError(w, http.StatusServiceUnavailable, transport.MailSearchCodeUnreadable, "the server's search settings could not be read; nothing was changed", "")
				return
			}
			if mailSearchDiskLow(status) {
				writeMailSearchDiskLow(w, status.FreeBytes)
				return
			}
		}
	}
	mailSearchMu.Lock()
	var res sql.Result
	var err error
	if stop {
		res, err = p.db.GetDB().ExecContext(ctx, `UPDATE mail_search_index SET state = 'held', reason_code = ?, failure_class = '',
			detail = '', updated_at = datetime('now') WHERE id = 1 AND state = 'running'`, transport.MailSearchCodeStopped)
	} else {
		res, err = p.db.GetDB().ExecContext(ctx, `UPDATE mail_search_index SET state = 'running', reason_code = '', failure_class = '',
			detail = '', updated_at = datetime('now') WHERE id = 1 AND state = 'held'`)
	}
	mailSearchMu.Unlock()
	if err != nil {
		writeServerError(w, err)
		return
	}
	changed, _ := res.RowsAffected()
	answer := map[string]any{"changed": changed > 0}
	if stop && changed > 0 {
		if _, err := mailSearchAgentStop(p, ctx); err != nil {
			// The guard sends Stop again within a minute while a run is seen.
			log.Printf("[mail-search] stop: %v", err)
			answer["unknown"] = "the server did not answer the stop; it is sent again within a minute"
		}
		p.auditDetailed(r, "mail.search.stop", "mail_search_index", 1, nil)
	}
	if !stop && changed > 0 {
		wakeMailSearchWorker()
		p.auditDetailed(r, "mail.search.continue", "mail_search_index", 1, nil)
	}
	_ = json.NewEncoder(w).Encode(answer)
}

// ----- the worker -----

var (
	mailSearchWake       = make(chan struct{}, 1)
	mailSearchWorkerOnce sync.Once
)

func wakeMailSearchWorker() {
	select {
	case mailSearchWake <- struct{}{}:
	default:
	}
}

func (p *Panel) startMailSearchWorker() {
	mailSearchWorkerOnce.Do(func() {
		// Both live as long as the panel process (started once, from main
		// only); the interval is read here, not inside them.
		every := mailSearchTick
		go func() {
			ctx := context.Background()
			ticker := time.NewTicker(every)
			defer ticker.Stop()
			for {
				p.runMailSearchPass(ctx, time.Now())
				select {
				case <-ticker.C:
				case <-mailSearchWake:
				}
			}
		}()
		// The guard has its own goroutine: the worker waits inside one
		// mailbox's call for as long as that mailbox takes.
		go func() {
			ctx := context.Background()
			ticker := time.NewTicker(every)
			defer ticker.Stop()
			for range ticker.C {
				p.guardMailSearch(ctx)
			}
		}()
	})
}

// runMailSearchPass works through the mailboxes until the pass ends, waits
// or a call needs asking again at the next turn.
func (p *Panel) runMailSearchPass(ctx context.Context, now time.Time) {
	for {
		row, err := p.readMailSearchRow(ctx)
		if err != nil {
			log.Printf("[mail-search] read: %v", err)
			return
		}
		if row.State != mailSearchRunning {
			if !p.mailSearchRecheckDue(ctx, row, now) || !p.startMailSearchRecheck(ctx, row) {
				return
			}
			continue
		}
		if !p.mailSearchStep(ctx, row) {
			return
		}
	}
}

// mailSearchRecheckDue: the index is on, the last pass ended a day ago or
// more, or a mail copy finished after it began.
func (p *Panel) mailSearchRecheckDue(ctx context.Context, row mailSearchRow, now time.Time) bool {
	if !row.Enabled || !row.Active || row.State != mailSearchIdle || row.Mode != mailSearchModeIndex || row.FinishedAt == "" {
		return false
	}
	finished, err := time.Parse(time.DateTime, row.FinishedAt)
	if err != nil {
		return true
	}
	if now.UTC().Sub(finished) >= mailSearchRecheckEvery {
		return true
	}
	var copied int
	err = p.db.GetDB().QueryRowContext(ctx, `SELECT COUNT(*) FROM mail_copy_runs WHERE state = 'done' AND datetime(finished_at) > datetime(?)`, row.StartedAt).Scan(&copied)
	return err == nil && copied > 0
}

// startMailSearchRecheck starts the daily look while nothing was pressed
// since the row was read (the same pass, still idle, still on).
func (p *Panel) startMailSearchRecheck(ctx context.Context, row mailSearchRow) bool {
	mailSearchMu.Lock()
	defer mailSearchMu.Unlock()
	res, err := p.db.GetDB().ExecContext(ctx, `UPDATE mail_search_index SET mode = 'index', state = 'running', pass = pass + 1,
		cursor = 0, current_account_id = NULL, failed = 0, failure_class = '', reason_code = '', detail = '',
		started_at = datetime('now'), finished_at = NULL, updated_at = datetime('now')
		WHERE id = 1 AND enabled = 1 AND active = 1 AND state = 'idle' AND pass = ?`, row.Pass)
	if err != nil {
		log.Printf("[mail-search] start the daily look: %v", err)
		return false
	}
	changed, _ := res.RowsAffected()
	return changed > 0
}

// mailSearchStep does one mailbox. It answers whether the worker goes on at
// once (false: wait for the next turn).
func (p *Panel) mailSearchStep(ctx context.Context, row mailSearchRow) bool {
	db := p.db.GetDB()
	var id int64
	var address string
	err := db.QueryRowContext(ctx, `SELECT id, address FROM email_accounts WHERE id > ? ORDER BY id LIMIT 1`, row.Cursor).Scan(&id, &address)
	if errors.Is(err, sql.ErrNoRows) {
		if row.Mode == mailSearchModeIndex && row.Enabled && !row.Active {
			p.switchMailSearchOn(ctx, row)
			return false
		}
		p.mailSearchWrite(ctx, row, `state = 'idle', current_account_id = NULL, finished_at = datetime('now')`)
		return false
	}
	if err != nil {
		log.Printf("[mail-search] next mailbox: %v", err)
		return false
	}
	if !p.mailSearchWrite(ctx, row, `current_account_id = ?`, id) {
		return true
	}
	remove := row.Mode == mailSearchModeRemove
	resp, callErr := mailSearchAgentMailbox(p, ctx, address, remove)
	// The answer is written only while the pass is still the one that asked:
	// a Stop, an Off or an On pressed meanwhile decides instead.
	switch {
	case callErr != nil:
		// Unknown: asked again at the next turn (the Agent refuses a second
		// run while one runs, and an index continues where it stopped).
		p.mailSearchWrite(ctx, row, `failure_class = 'unknown', reason_code = ?, detail = ?`, transport.MailSearchCodeInterrupted,
			"the server did not answer about the mailbox being indexed; it is asked again in a minute")
		return false
	case resp.Done:
		// A lost answer's note goes; why an earlier mailbox of the pass could
		// not be indexed stays for the screen.
		return p.mailSearchWrite(ctx, row, `cursor = ?,
			reason_code = CASE WHEN failure_class = 'unknown' THEN '' ELSE reason_code END,
			detail = CASE WHEN failure_class = 'unknown' THEN '' ELSE detail END,
			failure_class = CASE WHEN failure_class = 'unknown' THEN '' ELSE failure_class END`, id)
	case resp.Code == transport.MailSearchCodeBusy:
		return false
	case resp.Code == transport.MailSearchCodeMailboxUnknown || resp.Code == transport.MailSearchCodeIndexFailed ||
		resp.Code == transport.MailSearchCodeTimeLimit:
		// Counted and passed: not asked again within this pass.
		return p.mailSearchWrite(ctx, row, `cursor = ?, failed = failed + 1, failure_class = ?, reason_code = ?, detail = ?`, id,
			transport.MailSearchClassOf(resp.Code), resp.Code, boundText(mailSearchWithoutAddress(resp.Detail, address), 400))
	default:
		// Stopped, a disk near full, settings that are not CelikPanel's: the
		// pass waits for the administrator's Continue.
		p.mailSearchWrite(ctx, row, `state = 'held', failure_class = ?, reason_code = ?, detail = ?`,
			transport.MailSearchClassOf(resp.Code), boundText(resp.Code, 64), boundText(mailSearchWithoutAddress(resp.Detail, address), 400))
		return false
	}
}

// switchMailSearchOn writes the on form once the preparing pass has looked at
// every mailbox: through the same checked apply step (the mail store checks
// it, reloads, and the off form is put back when it is refused or its reload
// failed or is not known). Under the presses' lock, and only while the row is
// still that pass, so an Off pressed meanwhile is never undone. Refused or
// unknown: the pass waits with the reason, the settings stay off and mail
// works as before; Continue asks again. A lost answer while the server took
// the on form is found by the one-minute look (guardMailSearch).
func (p *Panel) switchMailSearchOn(ctx context.Context, row mailSearchRow) {
	mailSearchMu.Lock()
	defer mailSearchMu.Unlock()
	now, err := p.readMailSearchRow(ctx)
	if err != nil || now.State != mailSearchRunning || now.Pass != row.Pass || now.Mode != mailSearchModeIndex || !now.Enabled || now.Active {
		return
	}
	held := func(code, detail string) {
		if _, err := p.db.GetDB().ExecContext(ctx, `UPDATE mail_search_index SET state = 'held', current_account_id = NULL,
			failure_class = ?, reason_code = ?, detail = ?, updated_at = datetime('now')
			WHERE id = 1 AND state = 'running' AND pass = ?`, transport.MailSearchClassOf(code), boundText(code, 64), boundText(detail, 400), row.Pass); err != nil {
			log.Printf("[mail-search] hold before on: %v", err)
		}
	}
	status, err := mailSearchAgentStatus(p, ctx)
	if err != nil {
		held(transport.MailSearchCodeUnreadable, "the server's search settings could not be read before switching on; Continue asks again")
		return
	}
	if mailSearchDiskLow(status) {
		held(transport.MailSearchCodeDiskLow, mailSearchDiskDetail(status.FreeBytes))
		return
	}
	resp, callErr := mailSearchAgentApply(p, ctx, true)
	switch p.recordMailSearchApply(ctx, resp, callErr) {
	case "applied":
		if _, err := p.db.GetDB().ExecContext(ctx, `UPDATE mail_search_index SET active = 1, state = 'idle', current_account_id = NULL,
			reason_code = CASE WHEN failure_class = 'unknown' THEN '' ELSE reason_code END,
			detail = CASE WHEN failure_class = 'unknown' THEN '' ELSE detail END,
			failure_class = CASE WHEN failure_class = 'unknown' THEN '' ELSE failure_class END,
			finished_at = datetime('now'), updated_at = datetime('now')
			WHERE id = 1 AND state = 'running' AND pass = ?`, row.Pass); err != nil {
			log.Printf("[mail-search] record on: %v", err)
		}
	default:
		code, detail := resp.Code, resp.Error
		if callErr != nil {
			code, detail = transport.MailSearchCodeInterrupted, "the server did not answer the switch to on; Continue asks again"
		}
		held(firstNonEmptyString(code, transport.MailSearchCodeRefused), detail)
	}
}

// guardMailSearch is the one-minute look (its own goroutine). It goes by what
// the server holds, not by the row's active: after the answer of the switch
// to on was lost the server searches from the index while the row says 0.
func (p *Panel) guardMailSearch(ctx context.Context) {
	row, err := p.readMailSearchRow(ctx)
	if err != nil || (!row.Enabled && row.State != mailSearchHeld) {
		return
	}
	status, err := mailSearchAgentStatus(p, ctx)
	if err != nil {
		return
	}
	// A Stop that arrived before the Agent's run began found nothing to stop.
	if row.State == mailSearchHeld && status.Running {
		if _, err := mailSearchAgentStop(p, ctx); err != nil {
			log.Printf("[mail-search] stop again: %v", err)
		}
	}
	if !row.Enabled || status.State != transport.MailSearchOn {
		return
	}
	if mailSearchDiskLow(status) {
		p.switchMailSearchOffForDisk(ctx, row, status.FreeBytes)
		return
	}
	if !row.Active {
		p.recordMailSearchOnInForce(ctx)
	}
}

// mailSearchSwitchHolds are the holds of the switch to on (switchMailSearchOn):
// when the server is found holding the on form after one of them, the switch
// happened and only its answer was lost.
var mailSearchSwitchHolds = map[string]bool{
	transport.MailSearchCodeInterrupted: true, transport.MailSearchCodeReloadUnknown: true,
	transport.MailSearchCodeReloadFailed: true, transport.MailSearchCodeUnreadable: true, transport.MailSearchCodeRefused: true,
}

// recordMailSearchOnInForce writes active = 1 while the wish is on and the
// server holds CelikPanel's on form, so the screen says "on" truthfully and
// the daily look takes over. A hold of the switch to on ends (idle); another
// hold (a Stop) stays as it is.
func (p *Panel) recordMailSearchOnInForce(ctx context.Context) {
	mailSearchMu.Lock()
	defer mailSearchMu.Unlock()
	now, err := p.readMailSearchRow(ctx)
	if err != nil || !now.Enabled || now.Active || now.Mode != mailSearchModeIndex {
		return
	}
	if now.State == mailSearchHeld && mailSearchSwitchHolds[now.ReasonCode] {
		_, err = p.db.GetDB().ExecContext(ctx, `UPDATE mail_search_index SET active = 1, state = 'idle', current_account_id = NULL,
			failure_class = '', reason_code = '', detail = '', finished_at = datetime('now'), updated_at = datetime('now')
			WHERE id = 1 AND enabled = 1 AND active = 0 AND state = 'held' AND pass = ?`, now.Pass)
	} else {
		_, err = p.db.GetDB().ExecContext(ctx, `UPDATE mail_search_index SET active = 1, updated_at = datetime('now')
			WHERE id = 1 AND enabled = 1 AND active = 0 AND pass = ?`, now.Pass)
	}
	if err != nil {
		log.Printf("[mail-search] record the on form in force: %v", err)
		return
	}
	log.Printf("[mail-search] the server holds the on form; recorded as on")
}

// switchMailSearchOffForDisk writes the off form while the disk that keeps
// the mail is near full: an index must never fill the disk. The index files
// stay; mail itself is not affected (searches read the messages again). The
// wish stays on and the pass waits with the reason; nothing switches on again
// by itself: the administrator frees space and presses Continue, which looks
// at every mailbox again and then writes the on form.
func (p *Panel) switchMailSearchOffForDisk(ctx context.Context, row mailSearchRow, free int64) {
	mailSearchMu.Lock()
	defer mailSearchMu.Unlock()
	// The caller saw the server hold the on form; the row's active is not
	// asked (a lost answer leaves it 0 while the index is in force).
	now, err := p.readMailSearchRow(ctx)
	if err != nil || !now.Enabled || now.Pass != row.Pass {
		return
	}
	resp, callErr := mailSearchAgentApply(p, ctx, false)
	if p.recordMailSearchApply(ctx, resp, callErr) != "applied" {
		log.Printf("[mail-search] the disk is near full and the off settings were not taken: %s %s", resp.Code, resp.Error)
		return
	}
	if _, err := p.db.GetDB().ExecContext(ctx, `UPDATE mail_search_index SET active = 0, mode = 'index', state = 'held', pass = pass + 1,
		cursor = 0, current_account_id = NULL, failed = 0, failure_class = ?, reason_code = ?, detail = ?,
		started_at = datetime('now'), finished_at = NULL, updated_at = datetime('now') WHERE id = 1 AND pass = ?`,
		transport.MailSearchPrerequisite, transport.MailSearchCodeDiskLow, mailSearchDiskDetail(free), now.Pass); err != nil {
		log.Printf("[mail-search] record the switch-off: %v", err)
		return
	}
	log.Printf("[mail-search] switched off: %s", mailSearchDiskDetail(free))
}

// mailSearchWrite changes the row while the pass is still the one the
// worker read (same mode, running, the same pass).
func (p *Panel) mailSearchWrite(ctx context.Context, row mailSearchRow, set string, args ...any) bool {
	mailSearchMu.Lock()
	defer mailSearchMu.Unlock()
	args = append(args, row.Mode, row.Pass)
	// set is one of this file's constants, never input.
	res, err := p.db.GetDB().ExecContext(ctx, `UPDATE mail_search_index SET `+set+`, updated_at = datetime('now')
		WHERE id = 1 AND state = 'running' AND mode = ? AND pass = ?`, args...)
	if err != nil {
		log.Printf("[mail-search] write: %v", err)
		return false
	}
	changed, _ := res.RowsAffected()
	return changed > 0
}

// mailSearchWithoutAddress keeps a mailbox's address out of the stored words
// (the mail store's tool names the mailbox it worked on).
func mailSearchWithoutAddress(detail, address string) string {
	if address == "" {
		return detail
	}
	return strings.ReplaceAll(detail, address, "the mailbox")
}

// turnMailSearchOnForNewMail is the mail setup's step: a new mail setup gets
// the index with it (the off form, the package, then the preparing pass; the
// worker switches it on when every mailbox was looked at), unless the
// administrator already chose here or the server's mail programs were already
// installed when the setup began (mailWasInstalled). It answers "" when the
// preparation started, or why it did not (the part on the mail server page
// then shows the reason and its button). It never fails the mail setup.
func (p *Panel) turnMailSearchOnForNewMail(ctx context.Context, mailWasInstalled bool) string {
	mailSearchMu.Lock()
	defer mailSearchMu.Unlock()
	row, err := p.readMailSearchRow(ctx)
	if err != nil {
		return err.Error()
	}
	if row.Enabled {
		return ""
	}
	if row.ApplyState != "" {
		return "left as chosen before on the mail server page"
	}
	if mailWasInstalled {
		return "left for the administrator: the mail server's programs were already installed when this setup began"
	}
	// A server that already keeps mailboxes is not a new mail setup either:
	// reading all its mail once is the administrator's press.
	var mailboxes int
	if err := p.db.GetDB().QueryRowContext(ctx, `SELECT COUNT(*) FROM email_accounts`).Scan(&mailboxes); err != nil {
		return err.Error()
	}
	if mailboxes > 0 {
		return "left for the administrator: this server already keeps mailboxes"
	}
	status, err := mailSearchAgentStatus(p, ctx)
	if err == nil && mailSearchDiskLow(status) {
		return "left for the administrator: " + mailSearchDiskDetail(status.FreeBytes)
	}
	resp, err := mailSearchAgentApply(p, ctx, false)
	if err == nil && resp.Applied {
		resp, err = mailSearchAgentPackage(p, ctx)
	}
	p.recordMailSearchApply(ctx, resp, err)
	switch {
	case err != nil:
		return err.Error()
	case !resp.Applied:
		return firstNonEmptyString(resp.Error, resp.Code)
	}
	if err := p.startMailSearchPass(ctx, true, mailSearchModeIndex); err != nil {
		return err.Error()
	}
	return ""
}

func firstNonEmptyString(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}
