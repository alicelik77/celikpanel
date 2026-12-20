package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

// Copying mail from another server (20 Dec 2026): the Panel's side.
//
//	GET  /api/v1/domains/{id}/mail/copy        the domain's latest runs (read only)
//	POST /api/v1/domains/{id}/mail/copy/check  one mailbox: sign-in, folders, size, fits (reads only)
//	POST /api/v1/domains/{id}/mail/copy/start  the mailboxes that passed: one run each
//	POST /api/v1/domains/{id}/mail/copy/stop   {batch_id}: stop its runs
//
// Who may: whoever may manage the domain's mailboxes (route kind "mail": a
// team member needs the mail right; read-only access only reads). A run
// copies only into a mailbox of this domain, named by the Panel's own record
// of the mailbox. The old password is passed straight to the Agent in the
// same request and is never stored, logged or audited. The runs' state lives
// in mail_copy_runs; one worker mirrors the Agent's state into it, so a
// screen that polls only reads the table and never starts or changes a run
// (the long-work pattern of the remote backup worker, remote_backup_worker.go).
//
// Başka sunucudan posta kopyalama: Panel tarafı. Eski parola aynı istekte
// Agent'a geçer, hiçbir yerde saklanmaz.

const (
	mailCopyPollEvery    = 2 * time.Second
	mailCopyIdleEvery    = time.Minute
	mailCopyMaxLines     = 200
	mailCopyLostAfter    = 10 * time.Minute
	mailCopyDetailMax    = 400
	mailCopyCertNamesMax = 20
)

var (
	// mailCopyAgentCall is the Agent call (a test seam).
	mailCopyAgentCall = func(p *Panel, ctx context.Context, method string, args, reply any) error {
		return p.callAgentContext(ctx, method, args, reply)
	}
	mailCopyCheckSlots = make(chan struct{}, transport.MailCopyParallel)
	mailCopyWake       = make(chan struct{}, 1)
	mailCopyWorkerOnce sync.Once
)

func wakeMailCopyWorker() {
	select {
	case mailCopyWake <- struct{}{}:
	default:
	}
}

func newMailCopyID(prefix string) (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return prefix + hex.EncodeToString(b), nil
}

// handleMailCopy routes the copy's requests (kind "mail").
func (p *Panel) handleMailCopy(w http.ResponseWriter, r *http.Request, domainID int) {
	switch {
	case strings.HasSuffix(r.URL.Path, "/mail/copy") && r.Method == http.MethodGet:
		p.handleMailCopyRuns(w, r, domainID)
	case strings.HasSuffix(r.URL.Path, "/mail/copy/check") && r.Method == http.MethodPost:
		p.handleMailCopyCheck(w, r, domainID)
	case strings.HasSuffix(r.URL.Path, "/mail/copy/start") && r.Method == http.MethodPost:
		p.handleMailCopyStart(w, r, domainID)
	case strings.HasSuffix(r.URL.Path, "/mail/copy/stop") && r.Method == http.MethodPost:
		p.handleMailCopyStop(w, r, domainID)
	default:
		writeClientError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

// mailCopyOwnAddresses: this server's addresses the Panel knows (the Agent
// adds its network cards'). The Agent refuses them all.
func (p *Panel) mailCopyOwnAddresses(ctx context.Context) []string {
	own, _ := p.serverOwnAddresses(ctx)
	out := make([]string, 0, len(own))
	for _, addr := range own {
		if len(out) == transport.MailCopyMaxOwnAddresses {
			break
		}
		out = append(out, addr.String())
	}
	return out
}

// mailCopyMailbox is the domain's mailbox with this id (its stored address).
func (p *Panel) mailCopyMailbox(ctx context.Context, domainID, accountID int) (string, int, error) {
	var stored, domain string
	var quota sql.NullInt64
	err := p.db.GetDB().QueryRowContext(ctx, `
		SELECT a.address, d.name, a.quota_mb FROM email_accounts a JOIN domains d ON d.id = a.domain_id
		WHERE a.id = ? AND a.domain_id = ?`, accountID, domainID).Scan(&stored, &domain, &quota)
	if err != nil {
		return "", 0, err
	}
	address, err := transport.CanonicalMailboxForDomain(stored, domain)
	if err != nil {
		return "", 0, errors.New("stored mailbox identity is invalid")
	}
	return address, int(quota.Int64), nil
}

type mailCopyCheckRequest struct {
	Host      string `json:"host"`
	AccountID int    `json:"account_id"`
	Address   string `json:"address"`
	OldUser   string `json:"old_user"`
	Password  string `json:"password"`
	QuotaMB   int    `json:"quota_mb"`
}

// handleMailCopyCheck reads one mailbox at the old server and here.
func (p *Panel) handleMailCopyCheck(w http.ResponseWriter, r *http.Request, domainID int) {
	var request mailCopyCheckRequest
	if err := decodeStrictJSON(w, r, &request); err != nil {
		writeClientError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	password := transport.MailCopySecret(request.Password)
	request.Password = ""
	defer password.Clear()
	ctx := r.Context()
	host, err := transport.CanonicalMailCopyHost(request.Host)
	if err != nil {
		writeCodedError(w, http.StatusBadRequest, transport.MailCopyCodeHostInvalid, err.Error(),
			"Type the old provider's mail server name, as its certificate names it (for example imap.example.com).")
		return
	}
	target := transport.MailCopyTarget{OldUser: strings.TrimSpace(request.OldUser), Password: password}
	if request.AccountID > 0 {
		address, quota, err := p.mailCopyMailbox(ctx, domainID, request.AccountID)
		if errors.Is(err, sql.ErrNoRows) {
			writeClientError(w, http.StatusNotFound, "mailbox not found")
			return
		}
		if err != nil {
			writeServerError(w, err)
			return
		}
		target.Address, target.Exists, target.QuotaMB = address, true, quota
	} else {
		domain, err := p.domainNameByIDStrict(ctx, domainID)
		if err != nil {
			writeServerError(w, err)
			return
		}
		address, err := transport.CanonicalMailboxForDomain(request.Address, domain)
		if err != nil {
			writeClientError(w, http.StatusBadRequest, err.Error())
			return
		}
		exists, err := p.emailAccountExists(ctx, address)
		if err != nil {
			writeServerError(w, err)
			return
		}
		if exists {
			writeMailAccountExists(w, address)
			return
		}
		if request.QuotaMB <= 0 || request.QuotaMB > transport.MaxMailboxQuotaMB {
			writeClientError(w, http.StatusBadRequest, "quota is outside the allowed range")
			return
		}
		if p.refuseMailboxAbovePlan(w, r, domainID, request.QuotaMB) {
			return
		}
		target.Address, target.QuotaMB = address, request.QuotaMB
	}
	if err := transport.ValidateMailCopyTarget(target); err != nil {
		writeClientError(w, http.StatusBadRequest, err.Error())
		return
	}
	select {
	case mailCopyCheckSlots <- struct{}{}:
	case <-ctx.Done():
		return
	}
	defer func() { <-mailCopyCheckSlots }()
	var resp transport.MailCopyCheckResponse
	err = mailCopyAgentCall(p, ctx, "Agent.CheckMailCopyV1", &transport.MailCopyCheckRequest{
		ExpectedBuildCommit: strings.TrimSpace(buildCommit), Host: host,
		OwnAddresses: p.mailCopyOwnAddresses(ctx), Target: target,
	}, &resp)
	if err != nil {
		writeCodedError(w, http.StatusBadGateway, "AGENT_UNREACHABLE",
			"The server's agent could not be asked, so nothing was checked and nothing was changed.",
			"Check again in a minute. If it keeps failing, the server administrator checks the agent (systemctl status celikpanel-agent).")
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]any{
		"address": target.Address, "exists": target.Exists, "signed_in": resp.SignedIn,
		"class": resp.Class, "code": resp.Code, "detail": resp.Detail, "cert_names": resp.CertNames,
		"folders": resp.Folders, "messages": resp.Messages, "bytes": resp.Bytes, "needed_bytes": resp.NeededBytes,
		"here_used_bytes": resp.HereUsedBytes, "here_limit_bytes": resp.HereLimitBytes, "fits": resp.Fits,
	})
}

type mailCopyStartLine struct {
	AccountID int    `json:"account_id"`
	OldUser   string `json:"old_user"`
	Password  string `json:"password"`
}

// mailCopyRunView is one run as the screen reads it.
type mailCopyRunView struct {
	ID             string   `json:"id"`
	BatchID        string   `json:"batch_id"`
	AccountID      int      `json:"account_id"`
	Address        string   `json:"address"`
	OldHost        string   `json:"old_host"`
	State          string   `json:"state"`
	Class          string   `json:"class"`
	Code           string   `json:"code"`
	Detail         string   `json:"detail"`
	CertNames      []string `json:"cert_names"`
	FoldersDone    int      `json:"folders_done"`
	FoldersTotal   int      `json:"folders_total"`
	MessagesCopied int      `json:"messages_copied"`
	MessagesTotal  int      `json:"messages_total"`
	CreatedAt      string   `json:"created_at"`
	StartedAt      string   `json:"started_at"`
	FinishedAt     string   `json:"finished_at"`
}

// handleMailCopyStart starts one run per mailbox. Each line's mailbox must be
// this domain's; a mailbox already copying is refused for that line.
func (p *Panel) handleMailCopyStart(w http.ResponseWriter, r *http.Request, domainID int) {
	var request struct {
		Host  string              `json:"host"`
		Lines []mailCopyStartLine `json:"lines"`
	}
	if err := decodeStrictJSON(w, r, &request); err != nil {
		writeClientError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	passwords := make([]transport.MailCopySecret, len(request.Lines))
	for i := range request.Lines {
		passwords[i] = transport.MailCopySecret(request.Lines[i].Password)
		request.Lines[i].Password = ""
	}
	defer func() {
		for _, pw := range passwords {
			pw.Clear()
		}
	}()
	ctx := r.Context()
	host, err := transport.CanonicalMailCopyHost(request.Host)
	if err != nil {
		writeCodedError(w, http.StatusBadRequest, transport.MailCopyCodeHostInvalid, err.Error(),
			"Type the old provider's mail server name, as its certificate names it (for example imap.example.com).")
		return
	}
	if len(request.Lines) == 0 || len(request.Lines) > mailCopyMaxLines {
		writeClientError(w, http.StatusBadRequest, "choose between 1 and 200 mailboxes")
		return
	}
	if err := p.ensureMailDomainMutable(ctx, domainID); err != nil {
		writeMailDomainMutationError(w, err)
		return
	}
	type planned struct {
		accountID int
		target    transport.MailCopyTarget
	}
	plans := make([]planned, 0, len(request.Lines))
	seen := map[int]bool{}
	for i, line := range request.Lines {
		if line.AccountID <= 0 || seen[line.AccountID] {
			writeClientError(w, http.StatusBadRequest, "each line names one mailbox of this domain, once")
			return
		}
		seen[line.AccountID] = true
		address, quota, err := p.mailCopyMailbox(ctx, domainID, line.AccountID)
		if errors.Is(err, sql.ErrNoRows) {
			writeClientError(w, http.StatusNotFound, "mailbox not found")
			return
		}
		if err != nil {
			writeServerError(w, err)
			return
		}
		target := transport.MailCopyTarget{Address: address, Exists: true, QuotaMB: quota,
			OldUser: strings.TrimSpace(line.OldUser), Password: passwords[i]}
		if err := transport.ValidateMailCopyTarget(target); err != nil {
			writeClientError(w, http.StatusBadRequest, address+": "+err.Error())
			return
		}
		plans = append(plans, planned{accountID: line.AccountID, target: target})
	}
	batch, err := newMailCopyID("mcb-")
	if err != nil {
		writeServerError(w, err)
		return
	}
	startedBy, _ := auditPerson(r)
	own := p.mailCopyOwnAddresses(ctx)
	db := p.db.GetDB()
	var started int
	for _, plan := range plans {
		id, err := newMailCopyID("mc-")
		if err != nil {
			writeServerError(w, err)
			return
		}
		var by any
		if startedBy > 0 {
			by = startedBy
		}
		if _, err := db.ExecContext(ctx, `
			INSERT INTO mail_copy_runs (id, batch_id, domain_id, email_account_id, address, old_host, started_by, state)
			VALUES (?, ?, ?, ?, ?, ?, ?, 'waiting')`,
			id, batch, domainID, plan.accountID, plan.target.Address, host, by); err != nil {
			if !strings.Contains(err.Error(), "UNIQUE") {
				writeServerError(w, err)
				return
			}
			// The unique index: this mailbox is already waiting or copying.
			_, _ = db.ExecContext(ctx, `
				INSERT INTO mail_copy_runs (id, batch_id, domain_id, email_account_id, address, old_host, started_by, state,
				    failure_class, reason_code, finished_at)
				VALUES (?, ?, ?, ?, ?, ?, ?, 'stopped', 'prerequisite', ?, datetime('now'))`,
				id, batch, domainID, plan.accountID, plan.target.Address, host, by, transport.MailCopyCodeBusy)
			continue
		}
		var resp transport.MailCopyStartResponse
		callErr := mailCopyAgentCall(p, context.WithoutCancel(ctx), "Agent.StartMailCopyV1", &transport.MailCopyStartRequest{
			ExpectedBuildCommit: strings.TrimSpace(buildCommit), RunID: id, Host: host, OwnAddresses: own, Target: plan.target,
		}, &resp)
		switch {
		case callErr != nil:
			p.endMailCopyRun(ctx, id, transport.MailCopyUnknown, transport.MailCopyCodeInterrupted,
				"the server's agent could not be asked to start the copy")
		case !resp.Accepted:
			class := resp.Class
			if class == "" {
				class = transport.MailCopyClassOf(resp.Code)
			}
			p.endMailCopyRun(ctx, id, class, resp.Code, resp.Detail)
		default:
			started++
		}
	}
	p.auditDetailed(r, "mail.copy.start", "domain", domainID, map[string]any{
		"old_server": host, "mailboxes": len(plans), "started": started,
	})
	wakeMailCopyWorker()
	runs, err := p.mailCopyRuns(ctx, domainID, batch)
	if err != nil {
		writeServerError(w, err)
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"batch_id": batch, "runs": runs})
}

// endMailCopyRun records a run's end as stopped with its reason.
func (p *Panel) endMailCopyRun(ctx context.Context, id, class, code, detail string) {
	if class == "" && code != transport.MailCopyCodeStoppedByPerson {
		class = transport.MailCopyUnknown
	}
	_, err := p.db.GetDB().ExecContext(context.WithoutCancel(ctx), `
		UPDATE mail_copy_runs SET state = 'stopped', failure_class = ?, reason_code = ?, detail = ?,
		    finished_at = COALESCE(finished_at, datetime('now'))
		WHERE id = ? AND state IN ('waiting', 'copying')`,
		class, boundText(code, 64), boundText(detail, mailCopyDetailMax), id)
	if err != nil {
		log.Printf("mail copy: recording the end of run %s: %v", id, err)
	}
}

func boundText(value string, max int) string {
	value = strings.ToValidUTF8(value, "")
	for len(value) > max {
		value = value[:max]
		value = strings.ToValidUTF8(value, "")
	}
	return value
}

// handleMailCopyStop stops a batch's runs that wait or copy.
func (p *Panel) handleMailCopyStop(w http.ResponseWriter, r *http.Request, domainID int) {
	var request struct {
		BatchID string `json:"batch_id"`
	}
	if err := decodeStrictJSON(w, r, &request); err != nil || !transport.ValidMailCopyRunID(request.BatchID) {
		writeClientError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	ctx := r.Context()
	rows, err := p.db.GetDB().QueryContext(ctx, `
		SELECT id FROM mail_copy_runs WHERE batch_id = ? AND domain_id = ? AND state IN ('waiting', 'copying')`,
		request.BatchID, domainID)
	if err != nil {
		writeServerError(w, err)
		return
	}
	var ids []string
	for rows.Next() {
		var id string
		if rows.Scan(&id) == nil {
			ids = append(ids, id)
		}
	}
	rows.Close()
	if len(ids) > 0 {
		var resp transport.MailCopyStopResponse
		if err := mailCopyAgentCall(p, ctx, "Agent.StopMailCopyV1", &transport.MailCopyStopRequest{
			ExpectedBuildCommit: strings.TrimSpace(buildCommit), RunIDs: ids}, &resp); err != nil {
			writeCodedError(w, http.StatusBadGateway, "AGENT_UNREACHABLE",
				"The server's agent could not be asked to stop the copy; it may still be running.",
				"Press Stop again in a minute.")
			return
		}
		p.auditDetailed(r, "mail.copy.stop", "domain", domainID, map[string]any{"runs": len(ids)})
	}
	wakeMailCopyWorker()
	_ = json.NewEncoder(w).Encode(map[string]any{"stopping": len(ids)})
}

// handleMailCopyRuns: the runs of the domain's latest batch, and any run
// still waiting or copying. Reads only.
func (p *Panel) handleMailCopyRuns(w http.ResponseWriter, r *http.Request, domainID int) {
	runs, err := p.mailCopyRuns(r.Context(), domainID, "")
	if err != nil {
		writeServerError(w, err)
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"runs": runs})
}

const mailCopyRunColumns = `id, batch_id, COALESCE(email_account_id, 0), address, old_host, state, failure_class,
	reason_code, detail, cert_names, folders_done, folders_total, messages_copied, messages_total, created_at,
	COALESCE(started_at, ''), COALESCE(finished_at, '')`

func (p *Panel) mailCopyRuns(ctx context.Context, domainID int, batch string) ([]mailCopyRunView, error) {
	db := p.db.GetDB()
	if batch == "" {
		err := db.QueryRowContext(ctx, `SELECT batch_id FROM mail_copy_runs WHERE domain_id = ?
			ORDER BY created_at DESC, rowid DESC LIMIT 1`, domainID).Scan(&batch)
		if errors.Is(err, sql.ErrNoRows) {
			return []mailCopyRunView{}, nil
		}
		if err != nil {
			return nil, err
		}
	}
	rows, err := db.QueryContext(ctx, `SELECT `+mailCopyRunColumns+` FROM mail_copy_runs
		WHERE domain_id = ? AND (batch_id = ? OR state IN ('waiting', 'copying'))
		ORDER BY created_at, address`, domainID, batch)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []mailCopyRunView{}
	for rows.Next() {
		var v mailCopyRunView
		var names string
		if err := rows.Scan(&v.ID, &v.BatchID, &v.AccountID, &v.Address, &v.OldHost, &v.State, &v.Class, &v.Code,
			&v.Detail, &names, &v.FoldersDone, &v.FoldersTotal, &v.MessagesCopied, &v.MessagesTotal, &v.CreatedAt,
			&v.StartedAt, &v.FinishedAt); err != nil {
			return nil, err
		}
		v.CertNames = []string{}
		if names != "" {
			v.CertNames = strings.Split(names, "\n")
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

// ----- the worker: mirrors the Agent's runs into mail_copy_runs -----

func (p *Panel) startMailCopyWorker() {
	mailCopyWorkerOnce.Do(func() {
		go func() {
			ctx := context.Background()
			lostSince := map[string]time.Time{}
			for {
				active := p.mirrorMailCopyRuns(ctx, lostSince)
				every := mailCopyIdleEvery
				if active {
					every = mailCopyPollEvery
				}
				select {
				case <-time.After(every):
				case <-mailCopyWake:
				}
			}
		}()
	})
}

// mirrorMailCopyRuns asks the Agent about every run that waits or copies and
// writes what it says. A run the Agent does not know (it was restarted, and
// the copy tool stopped with it) ends as interrupted: its result is unknown,
// and starting it again copies only what is not here yet. When the Agent
// cannot be asked, the runs keep their state; after mailCopyLostAfter they end
// as interrupted too.
func (p *Panel) mirrorMailCopyRuns(ctx context.Context, lostSince map[string]time.Time) bool {
	db := p.db.GetDB()
	rows, err := db.QueryContext(ctx, `SELECT id FROM mail_copy_runs WHERE state IN ('waiting', 'copying') ORDER BY created_at LIMIT ?`,
		transport.MailCopyMaxStatusRuns)
	if err != nil {
		log.Printf("mail copy worker: %v", err)
		return false
	}
	var ids []string
	for rows.Next() {
		var id string
		if rows.Scan(&id) == nil {
			ids = append(ids, id)
		}
	}
	rows.Close()
	if len(ids) == 0 {
		clear(lostSince)
		return false
	}
	var resp transport.MailCopyStatusResponse
	if err := mailCopyAgentCall(p, ctx, "Agent.MailCopyStatusV1", &transport.MailCopyStatusRequest{RunIDs: ids}, &resp); err != nil {
		now := time.Now()
		for _, id := range ids {
			first, ok := lostSince[id]
			if !ok {
				lostSince[id] = now
				continue
			}
			if now.Sub(first) > mailCopyLostAfter {
				p.endMailCopyRun(ctx, id, transport.MailCopyUnknown, transport.MailCopyCodeInterrupted,
					"the server's agent could not be reached for ten minutes")
				delete(lostSince, id)
			}
		}
		return true
	}
	for _, status := range resp.Runs {
		delete(lostSince, status.RunID)
		p.applyMailCopyStatus(ctx, status)
	}
	return true
}

func (p *Panel) applyMailCopyStatus(ctx context.Context, s transport.MailCopyRunStatus) {
	if !s.Known {
		p.endMailCopyRun(ctx, s.RunID, transport.MailCopyUnknown, transport.MailCopyCodeInterrupted,
			"the server's agent was restarted during the copy")
		return
	}
	names := s.CertNames
	if len(names) > mailCopyCertNamesMax {
		names = names[:mailCopyCertNamesMax]
	}
	var started, finished any
	if s.StartedAt != "" {
		if t, err := time.Parse(time.RFC3339, s.StartedAt); err == nil {
			started = t.UTC().Format("2006-01-02 15:04:05")
		}
	}
	if s.FinishedAt != "" {
		if t, err := time.Parse(time.RFC3339, s.FinishedAt); err == nil {
			finished = t.UTC().Format("2006-01-02 15:04:05")
		}
	}
	state := s.State
	switch state {
	case transport.MailCopyWaiting, transport.MailCopyCopying, transport.MailCopyDone, transport.MailCopyStopped:
	default:
		return
	}
	class := ""
	if state == transport.MailCopyStopped {
		class = transport.MailCopyClassOf(s.Code)
	}
	_, err := p.db.GetDB().ExecContext(ctx, `
		UPDATE mail_copy_runs SET state = ?, failure_class = ?, reason_code = ?, detail = ?, cert_names = ?,
		    folders_done = ?, folders_total = ?, messages_copied = ?, messages_total = ?,
		    started_at = COALESCE(started_at, ?), finished_at = COALESCE(finished_at, ?)
		WHERE id = ? AND state IN ('waiting', 'copying')`,
		state, class, boundText(s.Code, 64), boundText(s.Detail, mailCopyDetailMax),
		boundText(strings.Join(names, "\n"), 2000), max(s.FolderIndex, 0), max(s.FolderTotal, 0),
		max(s.MessagesCopied, 0), max(s.MessagesTotal, 0), started, finished, s.RunID)
	if err != nil {
		log.Printf("mail copy worker: run %s: %v", s.RunID, err)
	}
}
