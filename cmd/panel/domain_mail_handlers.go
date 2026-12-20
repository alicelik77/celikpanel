package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/alicelik/celikpanel/internal/passwordpolicy"
	"github.com/alicelik/celikpanel/internal/transport"
)

type EmailAccount struct {
	ID      int    `json:"id"`
	Address string `json:"address"`
	QuotaMB int    `json:"quota_mb"`
}

type EmailForwarding struct {
	ID          int    `json:"id"`
	Source      string `json:"source"`
	Destination string `json:"destination"`
}

func (p *Panel) handleDomainMail(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 5 {
		http.NotFound(w, r)
		return
	}
	domainID, err := strconv.Atoi(parts[4])
	if err != nil || domainID <= 0 {
		http.NotFound(w, r)
		return
	}

	switch {
	case strings.Contains(r.URL.Path, "/mail/copy"):
		p.handleMailCopy(w, r, domainID)
	case strings.Contains(r.URL.Path, "/mail/auth"):
		p.handleMailAuth(w, r, domainID)
	case strings.HasSuffix(r.URL.Path, "/mail/rbl"):
		p.handleMailRBL(w, r)
	case strings.HasSuffix(r.URL.Path, "/mail/setup"):
		domain, err := p.domainNameByIDStrict(r.Context(), domainID)
		if err != nil {
			writeServerError(w, err)
			return
		}
		view := p.mailAutoconfigView(r.Context(), domainID, domain)
		p.handleMailClientSetupWith(w, r, domain, &view)
	case strings.HasSuffix(r.URL.Path, "/mail/autoconfig"):
		p.handleMailAutoconfig(w, r, domainID)
	case strings.HasSuffix(r.URL.Path, "/mail/catch-all"):
		p.handleMailCatchAll(w, r, domainID)
	case strings.HasSuffix(r.URL.Path, "/mail/autoresponder"):
		p.handleMailAutoresponder(w, r, domainID)
	case strings.HasSuffix(r.URL.Path, "/mail/options"):
		p.handleDomainMailOptions(w, r, domainID)
	case strings.HasSuffix(r.URL.Path, "/mail/delivery"):
		p.handleMailDelivery(w, r, domainID)
	case strings.HasSuffix(r.URL.Path, "/mail/outgoing"):
		p.handleDomainMailOutgoing(w, r, domainID)
	case strings.HasSuffix(r.URL.Path, "/quota"):
		p.handleMailQuotaStatus(w, r, domainID)
	case strings.HasSuffix(r.URL.Path, "/mail/accounts/empty"):
		p.handleEmptyMailbox(w, r, domainID)
	case strings.HasSuffix(r.URL.Path, "/mail/accounts/password"):
		p.handleUpdateEmailPassword(w, r, domainID)
	case strings.HasSuffix(r.URL.Path, "/mail/accounts/recovery"):
		p.handleMailboxRecovery(w, r, domainID)
	case strings.HasSuffix(r.URL.Path, "/mail/accounts/adopt"):
		p.handleAdoptEmailAccount(w, r, domainID)
	case strings.HasSuffix(r.URL.Path, "/accounts"):
		switch r.Method {
		case http.MethodGet:
			p.handleListEmailAccounts(w, r, domainID)
		case http.MethodPost:
			p.handleAddEmailAccount(w, r, domainID)
		case http.MethodPut:
			p.handleUpdateEmailQuota(w, r, domainID)
		case http.MethodDelete:
			p.handleDeleteEmailAccount(w, r, domainID)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	case strings.HasSuffix(r.URL.Path, "/forwardings"):
		switch r.Method {
		case http.MethodGet:
			p.handleListEmailForwardings(w, r, domainID)
		case http.MethodPost:
			p.handleAddEmailForwarding(w, r, domainID)
		case http.MethodDelete:
			p.handleDeleteEmailForwarding(w, r, domainID)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	default:
		http.NotFound(w, r)
	}
}

func (p *Panel) domainNameByIDStrict(ctx context.Context, domainID int) (string, error) {
	var domain string
	if err := p.db.GetDB().QueryRowContext(ctx, "SELECT name FROM domains WHERE id = ?", domainID).Scan(&domain); err != nil {
		return "", err
	}
	if _, err := transport.CanonicalMailAddress("postmaster@" + domain); err != nil {
		return "", fmt.Errorf("stored domain is invalid: %w", err)
	}
	return strings.ToLower(domain), nil
}

func (p *Panel) handleListEmailAccounts(w http.ResponseWriter, r *http.Request, domainID int) {
	rows, err := p.db.GetDB().QueryContext(r.Context(),
		"SELECT id, address, quota_mb FROM email_accounts WHERE domain_id = ? ORDER BY id", domainID)
	if err != nil {
		writeServerError(w, err)
		return
	}
	defer rows.Close()
	accounts := make([]EmailAccount, 0)
	for rows.Next() {
		var account EmailAccount
		if err := rows.Scan(&account.ID, &account.Address, &account.QuotaMB); err != nil {
			writeServerError(w, err)
			return
		}
		accounts = append(accounts, account)
	}
	if err := rows.Err(); err != nil {
		writeServerError(w, err)
		return
	}
	// alpha.128 (G12): the plan's largest mailbox (0 = no plan limit).
	ceiling, err := p.mailboxSizeCeiling(r.Context(), domainID)
	if err != nil {
		writeServerError(w, err)
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"accounts": accounts, "mailbox_size_ceiling_mb": ceiling})
}

func (p *Panel) handleListEmailForwardings(w http.ResponseWriter, r *http.Request, domainID int) {
	rows, err := p.db.GetDB().QueryContext(r.Context(),
		"SELECT id, source, destination FROM email_forwardings WHERE domain_id = ? ORDER BY id", domainID)
	if err != nil {
		writeServerError(w, err)
		return
	}
	defer rows.Close()
	forwardings := make([]EmailForwarding, 0)
	for rows.Next() {
		var forwarding EmailForwarding
		if err := rows.Scan(&forwarding.ID, &forwarding.Source, &forwarding.Destination); err != nil {
			writeServerError(w, err)
			return
		}
		forwardings = append(forwardings, forwarding)
	}
	if err := rows.Err(); err != nil {
		writeServerError(w, err)
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"forwardings": forwardings})
}

func (p *Panel) callMailMutation(ctx context.Context, method string, request any) error {
	_, err := p.callMailMutationAnswer(ctx, method, request)
	return err
}

// callMailMutationAnswer is callMailMutation with the Agent's answer
// (alpha.135: a deleted mailbox's holding folder).
func (p *Panel) callMailMutationAnswer(ctx context.Context, method string, request any) (transport.MailMutationResponse, error) {
	var response transport.MailMutationResponse
	if err := p.callAgentContext(ctx, method, request, &response); err != nil {
		return response, err
	}
	if !response.Applied {
		return response, fmt.Errorf("%s did not confirm a complete mutation", method)
	}
	return response, nil
}

func rollbackMailTx(tx *sql.Tx, cause error) error {
	if err := tx.Rollback(); err != nil && !errors.Is(err, sql.ErrTxDone) {
		return errors.Join(cause, fmt.Errorf("database rollback failed: %w", err))
	}
	return cause
}

const mailCompensationTimeout = 30 * time.Second

func mailCompensationContext(parent context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.WithoutCancel(parent), mailCompensationTimeout)
}

// errCodeMailAccountExists: the mailbox asked for already exists; nothing was
// changed. A typed 409 with the next step, never a 500 (a124 lab; D-024).
// İstenen posta kutusu zaten var; hiçbir şey değiştirilmedi.
const errCodeMailAccountExists = "MAIL_ACCOUNT_EXISTS"

func writeMailAccountExists(w http.ResponseWriter, address string) {
	writeCodedErrorVars(w, http.StatusConflict, errCodeMailAccountExists,
		"the mailbox "+address+" already exists, so nothing was changed. Use the existing mailbox "+
			"(change its password in the list if it is not known), or choose another name.",
		"", nil, map[string]string{"address": address})
}

// emailAccountExists compares the canonical address case-insensitively, so a
// row written before addresses were canonical still counts.
func (p *Panel) emailAccountExists(ctx context.Context, address string) (bool, error) {
	var count int
	if err := p.db.GetDB().QueryRowContext(ctx,
		"SELECT COUNT(*) FROM email_accounts WHERE lower(address) = lower(?)", address,
	).Scan(&count); err != nil {
		return false, err
	}
	return count > 0, nil
}

// isEmailAccountAddressTaken recognizes the address UNIQUE constraint by its
// text: SQLite's driver exposes no portable constraint name.
func isEmailAccountAddressTaken(err error) bool {
	return err != nil && strings.Contains(strings.ToLower(err.Error()),
		"unique constraint failed: email_accounts.address")
}

func (p *Panel) handleAddEmailAccount(w http.ResponseWriter, r *http.Request, domainID int) {
	var request struct {
		Address  string `json:"address"`
		Password string `json:"password"`
		// QuotaMB must be sent: 0 is a mailbox without a size limit
		// (transport.MailboxNoLimit), so a request without it is refused
		// rather than read as "no limit".
		QuotaMB *int `json:"quota_mb"`
	}
	if err := decodeStrictJSON(w, r, &request); err != nil {
		writeClientError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	domain, err := p.domainNameByIDStrict(r.Context(), domainID)
	if err != nil {
		writeServerError(w, err)
		return
	}
	address, err := transport.CanonicalMailboxForDomain(request.Address, domain)
	if err != nil {
		writeClientError(w, http.StatusBadRequest, err.Error())
		return
	}
	if refusal := passwordpolicy.CheckField(request.Password, "mailbox"); refusal != nil {
		writePasswordRefusal(w, refusal)
		return
	}
	// The wire check the Agent repeats (bytes, line delimiters).
	if err := transport.ValidateMailboxPassword(request.Password); err != nil {
		writeClientError(w, http.StatusBadRequest, err.Error())
		return
	}
	if request.QuotaMB == nil || !transport.ValidMailboxQuotaMB(*request.QuotaMB) {
		writeClientError(w, http.StatusBadRequest, "quota is outside the allowed range")
		return
	}
	quotaMB := *request.QuotaMB
	// alpha.128 (G12): within the plan's largest mailbox.
	if p.refuseMailboxAbovePlan(w, r, domainID, quotaMB) {
		return
	}
	// A mailbox that already exists is the person's to use, not a server
	// fault: answered before the plan limit and the Agent are asked, nothing
	// changed (a124 lab: it was a 500 from the UNIQUE constraint). A row
	// written between this read and the insert is caught there.
	exists, err := p.emailAccountExists(r.Context(), address)
	if err != nil {
		writeServerError(w, err)
		return
	}
	if exists {
		writeMailAccountExists(w, address)
		return
	}
	if !p.enforceDomainQuota(w, r, domainID, quotaMail) {
		return
	}

	p.mailMutationMu.Lock()
	defer p.mailMutationMu.Unlock()
	if err := p.ensureMailDomainMutable(r.Context(), domainID); err != nil {
		writeMailDomainMutationError(w, err)
		return
	}
	tx, err := p.db.GetDB().BeginTx(r.Context(), nil)
	if err != nil {
		writeServerError(w, err)
		return
	}
	result, err := tx.ExecContext(r.Context(),
		"INSERT INTO email_accounts (domain_id, address, password_hash, quota_mb) VALUES (?, ?, ?, ?)",
		domainID, address, "managed-by-agent", quotaMB)
	if err != nil {
		rollbackErr := rollbackMailTx(tx, err)
		if rollbackErr == err && isEmailAccountAddressTaken(err) {
			// Another path (an import) made it between the read and the write.
			writeMailAccountExists(w, address)
			return
		}
		writeServerError(w, rollbackErr)
		return
	}
	newID, err := result.LastInsertId()
	if err != nil {
		writeServerError(w, rollbackMailTx(tx, err))
		return
	}
	// alpha.135: mail an earlier deletion left at this address is put into
	// the holding list (30 days) first, so the new mailbox starts empty.
	added, err := p.callMailMutationAnswer(r.Context(), "Agent.AddMailAccount", &transport.MailAccount{
		Email: address, Password: request.Password, QuotaMB: quotaMB, LeftDomainID: domainID,
	})
	if err != nil {
		rollbackErr := rollbackMailTx(tx, err)
		if rollbackErr == err && agentAnsweredExactly(err, transport.MailAccountExistsOnServer) {
			// alpha.144 (alpha.143 lab): the server already holds this
			// mailbox and the Panel has no row for it. Nothing was changed;
			// who can do what is said, never an internal error.
			writeMailAccountOnServerOnly(w, r, address)
			return
		}
		writeServerError(w, rollbackErr)
		return
	}
	if err := tx.Commit(); err != nil {
		if added.HeldName != "" {
			// The earlier folder was moved all the same: it stays in the list.
			p.holdLeftMail(context.WithoutCancel(r.Context()), r, domainID, domain, address, added.HeldName, added.HeldBytes)
		}
		compensationCtx, cancel := mailCompensationContext(r.Context())
		compensation := p.callMailMutation(compensationCtx, "Agent.DeleteMailAccount",
			&transport.DeleteMailAccountRequest{Email: address})
		cancel()
		if compensation != nil {
			err = errors.Join(err, fmt.Errorf("agent compensation failed: %w", compensation))
		}
		writeServerError(w, err)
		return
	}
	// 22 Nov 2026 (B2): an address the domain's catch-all delivered to
	// another mailbox is now this new mailbox's; a reply that named it is
	// rewritten now (the mail lock is held).
	p.reconcileAutoresponderAddressesLocked(context.WithoutCancel(r.Context()), "mailbox_added")
	// The domain's first mailbox: its DKIM key and signing follow by
	// themselves, without blocking this answer (domain_dkim_automatic.go).
	p.queueAutomaticDKIMForMailbox(context.WithoutCancel(r.Context()), domainID, domain)
	// Its size limit is enforced from now on, not at the next hourly check.
	p.requestMailQuotaReconcile()
	// alpha.128: its first-day sending limit is held by postfwd right away.
	p.requestOutgoingApply()
	p.requestDomainMailOptionsApply(r.Context())
	answer := map[string]any{"success": true, "id": newID}
	if added.HeldName != "" {
		// The administrator is told in one line where it went. Nobody else
		// is: the address may now belong to another person, and the old
		// mail is not theirs to ask for.
		kept := p.holdLeftMail(r.Context(), r, domainID, domain, address, added.HeldName, added.HeldBytes)
		if callerIsAdmin(r) {
			answer["left_held"] = kept
		}
	}
	_ = json.NewEncoder(w).Encode(answer)
}

func (p *Panel) handleUpdateEmailPassword(w http.ResponseWriter, r *http.Request, domainID int) {
	w.Header().Set("Cache-Control", "no-store")
	var request struct {
		ID          int    `json:"id"`
		NewPassword string `json:"new_password"`
	}
	if err := decodeStrictJSON(w, r, &request); err != nil || request.ID <= 0 {
		writeClientError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if refusal := passwordpolicy.CheckField(request.NewPassword, "mailbox"); refusal != nil {
		writePasswordRefusal(w, refusal)
		return
	}
	if err := transport.ValidateMailboxPassword(request.NewPassword); err != nil {
		writeClientError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	p.mailMutationMu.Lock()
	defer p.mailMutationMu.Unlock()
	if err := p.ensureMailDomainMutable(r.Context(), domainID); err != nil {
		writeMailDomainMutationError(w, err)
		return
	}

	var storedAddress, domain string
	err := p.db.GetDB().QueryRowContext(r.Context(), `
		SELECT account.address, domain.name
		FROM email_accounts account
		JOIN domains domain ON domain.id = account.domain_id
		WHERE account.id = ? AND account.domain_id = ?`,
		request.ID, domainID,
	).Scan(&storedAddress, &domain)
	if errors.Is(err, sql.ErrNoRows) {
		writeClientError(w, http.StatusNotFound, "account not found")
		return
	}
	if err != nil {
		writeServerError(w, err)
		return
	}
	address, err := transport.CanonicalMailboxForDomain(storedAddress, domain)
	if err != nil {
		writeServerError(w, errors.New("stored mailbox identity is invalid"))
		return
	}
	// After a transfer: an unfinished rotation step for this mailbox becomes
	// the new owner's own change, so the worker cannot overwrite it.
	claimed, err := p.claimReplacedCredential(r.Context(), rotationEffectMailbox, strings.ToLower(address))
	if errors.Is(err, errRotationStepRunning) {
		writeCodedError(w, http.StatusConflict, errCodeTransferRotationRunning,
			"the transfer's change of this mailbox's password is running right now; nothing was changed. Try again in a minute.", "")
		return
	}
	if err != nil {
		writeServerError(w, err)
		return
	}
	succeeded := false
	defer func() {
		if claimed && !succeeded {
			p.releaseReplacedCredential(context.WithoutCancel(r.Context()), rotationEffectMailbox, strings.ToLower(address))
		}
	}()

	var response transport.MailMutationResponse
	if err := p.callAgentContext(r.Context(), "Agent.UpdateMailPassword", &transport.UpdateMailPasswordRequest{
		ExpectedBuildCommit: strings.TrimSpace(buildCommit),
		Email:               address,
		NewPassword:         request.NewPassword,
	}, &response); err != nil {
		// Do not pass a remote error through the logger: an untrusted agent
		// message must not be able to echo the mailbox address or password.
		// Preserve only the two local platform-policy sentinels, stripped of
		// any wrapper text, so their stable operator-facing codes survive.
		switch {
		case isPureWrappedError(err, errAgentRPCPlatformCapabilityDenied):
			writeServerError(w, errAgentRPCPlatformCapabilityDenied)
		case isPureWrappedError(err, errAgentRPCPlatformIdentityUnavailable):
			writeServerError(w, errAgentRPCPlatformIdentityUnavailable)
		case agentAnsweredExactly(err, transport.MailConfigurationBusy):
			// A fixed Agent text that carries no mailbox data: another mail
			// change holds the lock, nothing was changed, retry afterwards.
			writeServerError(w, agentMutationBusy())
		default:
			writeServerError(w, errors.New("mail password rotation RPC failed"))
		}
		return
	}
	if !response.Applied {
		writeServerError(w, errors.New("mail password rotation was not confirmed"))
		return
	}

	succeeded = true
	answer := map[string]any{"success": true}
	// alpha.128: a mailbox paused for security sends again only after its
	// password changed (owner decision of 7 Nov 2026); this is that change.
	if resumed, err := p.resumeOutgoingAfterPassword(context.WithoutCancel(r.Context()), request.ID); resumed {
		answer["sending_resumed"] = err == nil
		if err != nil {
			// The pause is lifted; postfwd takes it within minutes by
			// itself (the screen says so, not "open again").
			answer["sending_resume_pending"] = true
		}
	} else if p.mailboxPauseReason(r.Context(), request.ID) == "manual" {
		// alpha.130: a pause set by hand stays; the screen says who lifts it.
		answer["sending_paused"] = true
	}
	if claimed {
		// The previous owner's open mail sessions end with the transfer's step.
		ended, endErr := p.rotationNativeOps().endMailSessions(r.Context(), address)
		if endErr != nil || !ended.Applied {
			answer["warning"] = "the new password is set, but mail programs that were already signed in could not be disconnected; they stop when they reconnect"
		}
	}
	p.audit(r, "mail.account.password.rotate", "email_account", request.ID)
	_ = json.NewEncoder(w).Encode(answer)
}

func (p *Panel) handleDeleteEmailAccount(w http.ResponseWriter, r *http.Request, domainID int) {
	id, err := strconv.Atoi(r.URL.Query().Get("id"))
	if err != nil || id <= 0 {
		writeClientError(w, http.StatusBadRequest, "invalid account id")
		return
	}
	p.mailMutationMu.Lock()
	defer p.mailMutationMu.Unlock()
	if err := p.ensureMailDomainMutable(r.Context(), domainID); err != nil {
		writeMailDomainMutationError(w, err)
		return
	}
	if p.refuseWhileMailCopyActive(w, r.Context(), "email_account_id = ?", id) {
		return
	}
	var address, passwordHash string
	var quotaMB int
	err = p.db.GetDB().QueryRowContext(r.Context(),
		"SELECT address, password_hash, quota_mb FROM email_accounts WHERE id = ? AND domain_id = ?",
		id, domainID).Scan(&address, &passwordHash, &quotaMB)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "account not found", http.StatusNotFound)
		return
	}
	if err != nil {
		writeServerError(w, err)
		return
	}
	tx, err := p.db.GetDB().BeginTx(r.Context(), nil)
	if err != nil {
		writeServerError(w, err)
		return
	}
	if _, err := tx.ExecContext(r.Context(), "DELETE FROM email_accounts WHERE id = ? AND domain_id = ?", id, domainID); err != nil {
		writeServerError(w, rollbackMailTx(tx, err))
		return
	}
	if err := tx.Commit(); err != nil {
		writeServerError(w, err)
		return
	}
	// alpha.135: the mailbox's stored mail goes into the holding list (30
	// days, then removed), so a mailbox made again starts empty.
	answer, err := p.callMailMutationAnswer(r.Context(), "Agent.DeleteMailAccount",
		&transport.DeleteMailAccountRequest{Email: address, AccountID: id})
	if err != nil {
		compensationCtx, cancel := mailCompensationContext(r.Context())
		_, restoreErr := p.db.GetDB().ExecContext(compensationCtx,
			"INSERT INTO email_accounts (id, domain_id, address, password_hash, quota_mb) VALUES (?, ?, ?, ?, ?)",
			id, domainID, address, passwordHash, quotaMB)
		cancel()
		if restoreErr != nil {
			err = errors.Join(err, fmt.Errorf("database compensation failed: %w", restoreErr))
		}
		writeServerError(w, err)
		return
	}
	p.requestOutgoingApply()
	p.requestDomainMailOptionsApply(r.Context())
	result := map[string]any{"success": true}
	if answer.HeldName != "" {
		var domainName string
		_ = p.db.GetDB().QueryRowContext(r.Context(), `SELECT name FROM domains WHERE id = ?`, domainID).Scan(&domainName)
		result["held"] = p.holdDomainDeletionItem(r.Context(), r, holdingRecord{
			ID: holdingMailID(answer.HeldName), Kind: transport.HeldItemMail, Name: answer.HeldName,
			DomainID: domainID, Domain: domainName, AccountID: id, Mailbox: address, Bytes: answer.HeldBytes,
		})
	}
	_ = json.NewEncoder(w).Encode(result)
}

func (p *Panel) handleUpdateEmailQuota(w http.ResponseWriter, r *http.Request, domainID int) {
	var body struct {
		ID int `json:"id"`
		// Must be sent: 0 is transport.MailboxNoLimit.
		QuotaMB *int `json:"quota_mb"`
	}
	if err := decodeStrictJSON(w, r, &body); err != nil ||
		body.ID <= 0 || body.QuotaMB == nil || !transport.ValidMailboxQuotaMB(*body.QuotaMB) {
		writeClientError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	request := struct{ ID, QuotaMB int }{body.ID, *body.QuotaMB}
	// alpha.128 (G12): within the plan's largest mailbox.
	if p.refuseMailboxAbovePlan(w, r, domainID, request.QuotaMB) {
		return
	}
	p.mailMutationMu.Lock()
	defer p.mailMutationMu.Unlock()
	if err := p.ensureMailDomainMutable(r.Context(), domainID); err != nil {
		writeMailDomainMutationError(w, err)
		return
	}
	tx, err := p.db.GetDB().BeginTx(r.Context(), nil)
	if err != nil {
		writeServerError(w, err)
		return
	}
	var address string
	var oldQuota int
	err = tx.QueryRowContext(r.Context(),
		"SELECT address, quota_mb FROM email_accounts WHERE id = ? AND domain_id = ?",
		request.ID, domainID).Scan(&address, &oldQuota)
	if errors.Is(err, sql.ErrNoRows) {
		_ = tx.Rollback()
		http.Error(w, "account not found", http.StatusNotFound)
		return
	}
	if err != nil {
		writeServerError(w, rollbackMailTx(tx, err))
		return
	}
	if _, err := tx.ExecContext(r.Context(),
		"UPDATE email_accounts SET quota_mb = ?, updated_at = datetime('now') WHERE id = ? AND domain_id = ?",
		request.QuotaMB, request.ID, domainID); err != nil {
		writeServerError(w, rollbackMailTx(tx, err))
		return
	}
	if err := p.callMailMutation(r.Context(), "Agent.UpdateMailQuota",
		&transport.UpdateMailQuotaRequest{Email: address, QuotaMB: request.QuotaMB}); err != nil {
		writeServerError(w, rollbackMailTx(tx, err))
		return
	}
	if err := tx.Commit(); err != nil {
		compensationCtx, cancel := mailCompensationContext(r.Context())
		compensation := p.callMailMutation(compensationCtx, "Agent.UpdateMailQuota",
			&transport.UpdateMailQuotaRequest{Email: address, QuotaMB: oldQuota})
		cancel()
		if compensation != nil {
			err = errors.Join(err, fmt.Errorf("agent compensation failed: %w", compensation))
		}
		writeServerError(w, err)
		return
	}
	p.requestMailQuotaReconcile()
	_ = json.NewEncoder(w).Encode(map[string]bool{"success": true})
}

func (p *Panel) handleMailQuotaStatus(w http.ResponseWriter, r *http.Request, domainID int) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	rows, err := p.db.GetDB().QueryContext(r.Context(),
		"SELECT address FROM email_accounts WHERE domain_id = ? ORDER BY id", domainID)
	if err != nil {
		writeServerError(w, err)
		return
	}
	defer rows.Close()
	emails := make([]string, 0)
	for rows.Next() {
		var address string
		if err := rows.Scan(&address); err != nil {
			writeServerError(w, err)
			return
		}
		emails = append(emails, address)
	}
	if err := rows.Err(); err != nil {
		writeServerError(w, err)
		return
	}
	var response transport.MailQuotaStatusResponse
	if err := p.callAgentContext(r.Context(), "Agent.GetMailQuotaStatus",
		&transport.MailQuotaStatusRequest{Emails: emails}, &response); err != nil {
		writeServerError(w, err)
		return
	}
	if response.Usages == nil {
		response.Usages = []transport.MailQuotaUsage{}
	}
	_ = json.NewEncoder(w).Encode(response)
}

type mailForwardingQueryer interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

func loadAllForwardings(ctx context.Context, queryer mailForwardingQueryer) ([]transport.MailForwarding, error) {
	all := make([]transport.MailForwarding, 0)
	rows, err := queryer.QueryContext(ctx, `
		SELECT f.source, f.destination
		FROM email_forwardings f
		LEFT JOIN domain_deletion_operations op ON op.domain_id = f.domain_id
		WHERE op.domain_id IS NULL
		ORDER BY f.id`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var forwarding transport.MailForwarding
		if err := rows.Scan(&forwarding.Source, &forwarding.Destination); err != nil {
			_ = rows.Close()
			return nil, err
		}
		source, err := transport.CanonicalForwardSource(forwarding.Source)
		if err != nil {
			_ = rows.Close()
			return nil, fmt.Errorf("invalid stored forwarding source: %w", err)
		}
		destination, err := transport.CanonicalMailAddress(forwarding.Destination)
		if err != nil {
			_ = rows.Close()
			return nil, fmt.Errorf("invalid stored forwarding destination: %w", err)
		}
		all = append(all, transport.MailForwarding{Source: source, Destination: destination})
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return nil, err
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}

	catchAllRows, err := queryer.QueryContext(ctx, `
		SELECT '@' || d.name, c.destination
		FROM mail_catch_all c
		JOIN domains d ON d.id = c.domain_id
		LEFT JOIN domain_deletion_operations op ON op.domain_id = c.domain_id
		WHERE op.domain_id IS NULL
		ORDER BY c.domain_id`)
	if err != nil {
		return nil, err
	}
	defer catchAllRows.Close()
	for catchAllRows.Next() {
		var forwarding transport.MailForwarding
		if err := catchAllRows.Scan(&forwarding.Source, &forwarding.Destination); err != nil {
			return nil, err
		}
		source, err := transport.CanonicalForwardSource(forwarding.Source)
		if err != nil {
			return nil, fmt.Errorf("invalid stored catch-all source: %w", err)
		}
		destination, err := transport.CanonicalMailAddress(forwarding.Destination)
		if err != nil {
			return nil, fmt.Errorf("invalid stored catch-all destination: %w", err)
		}
		all = append(all, transport.MailForwarding{Source: source, Destination: destination})
	}
	if err := catchAllRows.Err(); err != nil {
		return nil, err
	}
	return all, nil
}

func (p *Panel) applyForwardingState(ctx context.Context, forwardings []transport.MailForwarding) error {
	return p.callMailMutation(ctx, "Agent.UpdateMailForwarding",
		&transport.UpdateMailForwardingRequest{Forwardings: forwardings})
}

func (p *Panel) mutateForwardings(
	ctx context.Context,
	domainID int,
	mutation func(*sql.Tx) error,
) error {
	if err := p.ensureMailDomainMutable(ctx, domainID); err != nil {
		return err
	}
	previous, err := loadAllForwardings(ctx, p.db.GetDB())
	if err != nil {
		return err
	}
	tx, err := p.db.GetDB().BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if err := mutation(tx); err != nil {
		return rollbackMailTx(tx, err)
	}
	next, err := loadAllForwardings(ctx, tx)
	if err != nil {
		return rollbackMailTx(tx, err)
	}
	if err := p.applyForwardingState(ctx, next); err != nil {
		return rollbackMailTx(tx, err)
	}
	if err := tx.Commit(); err != nil {
		compensationCtx, cancel := mailCompensationContext(ctx)
		compensation := p.applyForwardingState(compensationCtx, previous)
		cancel()
		if compensation != nil {
			err = errors.Join(err, fmt.Errorf("agent compensation failed: %w", compensation))
		}
		return err
	}
	// 22 Nov 2026 (second review of alpha.143, B2): a forwarder or catch-all
	// that was added, changed or removed can change where an address an
	// out-of-office reply names delivers; such a reply is rewritten now. Every
	// caller holds p.mailMutationMu.
	p.reconcileAutoresponderAddressesLocked(context.WithoutCancel(ctx), "forwarding_changed")
	return nil
}

func (p *Panel) handleAddEmailForwarding(w http.ResponseWriter, r *http.Request, domainID int) {
	var request struct {
		Source      string `json:"source"`
		Destination string `json:"destination"`
	}
	if err := decodeStrictJSON(w, r, &request); err != nil {
		writeClientError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	domain, err := p.domainNameByIDStrict(r.Context(), domainID)
	if err != nil {
		writeServerError(w, err)
		return
	}
	source, err := transport.CanonicalMailboxForDomain(request.Source, domain)
	if err != nil {
		writeClientError(w, http.StatusBadRequest, err.Error())
		return
	}
	destination, err := transport.CanonicalMailAddress(request.Destination)
	if err != nil {
		writeClientError(w, http.StatusBadRequest, err.Error())
		return
	}
	p.mailMutationMu.Lock()
	defer p.mailMutationMu.Unlock()
	var newID int64
	err = p.mutateForwardings(r.Context(), domainID, func(tx *sql.Tx) error {
		result, err := tx.ExecContext(r.Context(),
			"INSERT INTO email_forwardings (domain_id, source, destination) VALUES (?, ?, ?)",
			domainID, source, destination)
		if err != nil {
			return err
		}
		newID, err = result.LastInsertId()
		return err
	})
	if err != nil {
		writeMailDomainMutationError(w, err)
		return
	}
	p.requestDomainMailOptionsApply(r.Context())
	_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "id": newID})
}

func (p *Panel) handleDeleteEmailForwarding(w http.ResponseWriter, r *http.Request, domainID int) {
	id, err := strconv.Atoi(r.URL.Query().Get("id"))
	if err != nil || id <= 0 {
		writeClientError(w, http.StatusBadRequest, "invalid forwarding id")
		return
	}
	p.mailMutationMu.Lock()
	defer p.mailMutationMu.Unlock()
	err = p.mutateForwardings(r.Context(), domainID, func(tx *sql.Tx) error {
		result, err := tx.ExecContext(r.Context(),
			"DELETE FROM email_forwardings WHERE id = ? AND domain_id = ?", id, domainID)
		if err != nil {
			return err
		}
		count, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if count != 1 {
			return sql.ErrNoRows
		}
		return nil
	})
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "forwarding not found", http.StatusNotFound)
		return
	}
	if err != nil {
		writeMailDomainMutationError(w, err)
		return
	}
	p.requestDomainMailOptionsApply(r.Context())
	_ = json.NewEncoder(w).Encode(map[string]bool{"success": true})
}

func (p *Panel) pushForwardingsToAgent(ctx context.Context) error {
	all, err := loadAllForwardings(ctx, p.db.GetDB())
	if err != nil {
		return err
	}
	return p.applyForwardingState(ctx, all)
}
