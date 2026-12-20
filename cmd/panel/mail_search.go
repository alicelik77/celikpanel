package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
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
//	POST /api/v1/mail/search  {"op": "on"}       steps: check, package,
//	                                             settings, mailboxes
//	                          {"op": "off"}      steps: check, stop, settings,
//	                                             mailboxes (index files go)
//	                          {"op": "stop"}     the pass waits
//	                          {"op": "continue"} the pass goes on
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
// what it has not indexed yet). An update turns nothing on: the part waits for
// the administrator's press, because it installs a package and reads every
// existing message once. A new mail setup turns it on (runMailProfileInstall).
//
// İleti içinde arama: yalnız yönetici, sunucu geneli. Arka plan geçişi kutu
// kutu ilerler; ekran yalnız okur, ikinci geçiş başlatmaz.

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
	// mailSearchTick is how often the worker looks at the row.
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
	var enabled int
	err := p.db.GetDB().QueryRowContext(ctx, `
		SELECT enabled, mode, state, pass, cursor, COALESCE(current_account_id, 0), failed, failure_class, reason_code, detail,
		       apply_state, apply_code, apply_detail, COALESCE(started_at, ''), COALESCE(finished_at, '')
		FROM mail_search_index WHERE id = 1`).Scan(&enabled, &row.Mode, &row.State, &row.Pass, &row.Cursor, &row.Current, &row.Failed,
		&row.FailureClass, &row.ReasonCode, &row.Detail, &row.ApplyState, &row.ApplyCode, &row.ApplyDetail, &row.StartedAt, &row.FinishedAt)
	row.Enabled = enabled == 1
	return row, err
}

// mailSearchView is what the screen reads.
type mailSearchView struct {
	Enabled      bool   `json:"enabled"`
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
	view := mailSearchView{Enabled: row.Enabled, Mode: row.Mode, State: row.State, Failed: row.Failed,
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

// turnMailSearchOn: the package, the settings, then the pass over the
// mailboxes. Nothing is saved as wished until the server took the settings.
func (p *Panel) turnMailSearchOn(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	reportOperationPlan(ctx, "check", "package", "settings", "mailboxes")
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
	if status.State == transport.MailSearchUnsupported || status.State == transport.MailSearchEdited {
		resp := transport.MailSearchApplyResponse{Code: status.Code, Error: status.Detail, Class: transport.MailSearchClassOf(status.Code)}
		mailSearchAnswer(w, p.recordMailSearchApply(ctx, resp, nil), resp, nil)
		return
	}
	reportOperationStep(ctx, "package")
	resp, err := mailSearchAgentPackage(p, ctx)
	if err != nil || !resp.Applied {
		mailSearchAnswer(w, p.recordMailSearchApply(ctx, resp, err), resp, err)
		return
	}
	reportOperationStep(ctx, "settings")
	resp, err = mailSearchAgentApply(p, ctx, true)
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
		if _, err := p.db.GetDB().ExecContext(ctx, `UPDATE mail_search_index SET enabled = 0, state = 'idle', pass = pass + 1,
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

// startMailSearchPass saves the wish and starts a pass from the first mailbox.
func (p *Panel) startMailSearchPass(ctx context.Context, enabled bool, mode string) error {
	value := 0
	if enabled {
		value = 1
	}
	_, err := p.db.GetDB().ExecContext(ctx, `UPDATE mail_search_index SET enabled = ?, mode = ?, state = 'running', pass = pass + 1, cursor = 0,
		current_account_id = NULL, failed = 0, failure_class = '', reason_code = '', detail = '', started_at = datetime('now'),
		finished_at = NULL, updated_at = datetime('now') WHERE id = 1`, value, mode)
	if err == nil {
		wakeMailSearchWorker()
	}
	return err
}

// holdMailSearch: Stop makes the pass wait (the mailbox being indexed stops;
// what it indexed stays); Continue lets it go on after the last mailbox it
// finished.
func (p *Panel) holdMailSearch(w http.ResponseWriter, r *http.Request, stop bool) {
	ctx := r.Context()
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
	if stop && changed > 0 {
		if _, err := mailSearchAgentStop(p, ctx); err != nil {
			log.Printf("[mail-search] stop: %v", err)
		}
		p.auditDetailed(r, "mail.search.stop", "mail_search_index", 1, nil)
	}
	if !stop && changed > 0 {
		wakeMailSearchWorker()
		p.auditDetailed(r, "mail.search.continue", "mail_search_index", 1, nil)
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"changed": changed > 0})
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
		go func() {
			ctx := context.Background()
			ticker := time.NewTicker(mailSearchTick)
			defer ticker.Stop()
			for {
				p.runMailSearchPass(ctx, time.Now())
				select {
				case <-ticker.C:
				case <-mailSearchWake:
				}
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
	if !row.Enabled || row.State != mailSearchIdle || row.Mode != mailSearchModeIndex || row.FinishedAt == "" {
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
// since the row was read (the same pass, still idle).
func (p *Panel) startMailSearchRecheck(ctx context.Context, row mailSearchRow) bool {
	mailSearchMu.Lock()
	defer mailSearchMu.Unlock()
	res, err := p.db.GetDB().ExecContext(ctx, `UPDATE mail_search_index SET mode = 'index', state = 'running', pass = pass + 1,
		cursor = 0, current_account_id = NULL, failed = 0, failure_class = '', reason_code = '', detail = '',
		started_at = datetime('now'), finished_at = NULL, updated_at = datetime('now')
		WHERE id = 1 AND enabled = 1 AND state = 'idle' AND pass = ?`, row.Pass)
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
		return p.mailSearchWrite(ctx, row, `cursor = ?, failed = failed + 1, failure_class = ?, reason_code = ?, detail = ?`, id,
			transport.MailSearchClassOf(resp.Code), resp.Code, boundText(mailSearchWithoutAddress(resp.Detail, address), 400))
	default:
		// Stopped, a disk near full, settings that do not say on: the pass
		// waits for the administrator's Continue.
		p.mailSearchWrite(ctx, row, `state = 'held', failure_class = ?, reason_code = ?, detail = ?`,
			transport.MailSearchClassOf(resp.Code), boundText(resp.Code, 64), boundText(mailSearchWithoutAddress(resp.Detail, address), 400))
		return false
	}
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

// turnMailSearchOnForNewMail is the mail setup's step: a server that sets up
// mail gets the index with it, unless the administrator already chose here.
// It answers "" when it is on, or why it is not (the part on the mail server
// page then shows the reason and its button). It never fails the mail setup.
func (p *Panel) turnMailSearchOnForNewMail(ctx context.Context) string {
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
	// A server that already keeps mailboxes is not a new mail setup (for
	// example webmail added later): reading all its mail once is the
	// administrator's press on the mail server page.
	var mailboxes int
	if err := p.db.GetDB().QueryRowContext(ctx, `SELECT COUNT(*) FROM email_accounts`).Scan(&mailboxes); err != nil {
		return err.Error()
	}
	if mailboxes > 0 {
		return "left for the administrator: this server already keeps mailboxes"
	}
	resp, err := mailSearchAgentPackage(p, ctx)
	if err == nil && resp.Applied {
		resp, err = mailSearchAgentApply(p, ctx, true)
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
