package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/alicelik/celikpanel/internal/appcatalog"
	"log"
	"strconv"
	"strings"

	"golang.org/x/crypto/bcrypt"

	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/transport"
)

// Rotation of a transferred subscription's passwords and keys (owner
// decision, 2 November 2026; docs/PLANS-AND-RIGHTS.md section 8).
//
// Order. The owner change commits first, in one transaction with the
// transfer row: the old owner loses panel access at once, and in the same
// transaction the subscription's VPN peers are marked revoked and this
// operation with its checkpoints is written. Then the worker changes the
// server. Doing it the other way round would leave a half-rotated
// subscription with its old owner still able to set passwords in the panel.
//
// Steps, in this order, one checkpoint row each:
//
//	site_account   file access closed, password removed, every SSH key removed
//	               (first: a shell could read the new passwords below)
//	vpn            the revoked peers leave the live WireGuard configuration
//	mailbox        a random password nobody knows; open IMAP/POP3 sessions end
//	database_user  a random password on the engine, its sessions end, and the
//	               wp-config.php of a WordPress CelikPanel installed gets it
//	protected_dir  every password-protected folder user gets a random password
//
// A step is pending -> running -> done | failed | manual | replaced
// (replaced: the new owner set that credential first). A crash leaves the
// operation running; the worker continues it from the first unfinished step.
// A GET only reads. No password is stored: each run makes a new one, and a
// database user's is kept sealed in database_users once the engine has it.
//
// Devirden sonra parola ve anahtar yenileme. Önce sahiplik değişir; sonra
// kalıcı işlem sunucuyu değiştirir. Parola saklanmaz.

const (
	rotationEffectSiteAccount  = "site_account"
	rotationEffectVPN          = "vpn"
	rotationEffectMailbox      = "mailbox"
	rotationEffectDatabaseUser = "database_user"
	rotationEffectProtected    = "protected_dir"

	rotationStepPending  = "pending"
	rotationStepRunning  = "running"
	rotationStepDone     = "done"
	rotationStepFailed   = "failed"
	rotationStepManual   = "manual"
	rotationStepReplaced = "replaced"

	rotationAutoAttempts = 3

	errCodeTransferRotationPending = "TRANSFER_ROTATION_PENDING"
	errCodeTransferRotationRunning = "TRANSFER_ROTATION_RUNNING"
	errCodeTransferRotationNothing = "TRANSFER_ROTATION_NOTHING_TO_RETRY"
)

// rotationRef identifies one step's resource. It carries no secret.
type rotationRef struct {
	SubscriptionID int    `json:"subscription_id,omitempty"`
	DomainID       int    `json:"domain_id,omitempty"`
	SiteID         int    `json:"site_id,omitempty"`
	Domain         string `json:"domain,omitempty"`
	MailboxID      int    `json:"mailbox_id,omitempty"`
	DBUserID       int    `json:"db_user_id,omitempty"`
	Engine         string `json:"engine,omitempty"`
	Host           string `json:"host,omitempty"`
	Port           int    `json:"port,omitempty"`
	Username       string `json:"username,omitempty"`
	// A WordPress CelikPanel installed reads this database user's password.
	AppDomainID int    `json:"app_domain_id,omitempty"`
	AppDomain   string `json:"app_domain,omitempty"`
	AppDBName   string `json:"app_db_name,omitempty"`
	// AppKind (alpha.118): which application ("wordpress" when empty, as an
	// older plan recorded it, or a catalog application id).
	AppKind string `json:"app_kind,omitempty"`
}

type rotationPlanItem struct {
	Kind   string
	Target string
	Ref    rotationRef
	Before map[string]any
	// Manual: CelikPanel cannot change it here; Detail says where.
	Manual bool
	Detail string
}

// rotationDBUserLine is one database user in the preview.
type rotationDBUserLine struct {
	Username string `json:"username"`
	// AppDomain: a WordPress CelikPanel installed uses it; its
	// wp-config.php is updated too.
	AppDomain string `json:"app_domain,omitempty"`
	// Host: on another server; CelikPanel cannot change it there.
	Host   string `json:"host,omitempty"`
	Legacy bool   `json:"legacy,omitempty"`
}

type rotationProtectedLine struct {
	Domain string `json:"domain"`
	Users  int    `json:"users"`
}

// transferRotationPreview lists every credential the transfer changes, and
// what the new owner does after.
type transferRotationPreview struct {
	SiteAccounts   []string                `json:"site_accounts"`
	VPNDevices     []string                `json:"vpn_devices"`
	Mailboxes      []string                `json:"mailboxes"`
	DatabaseUsers  []rotationDBUserLine    `json:"database_users"`
	ProtectedUsers []rotationProtectedLine `json:"protected_users"`
	// LegacyFTPAccounts: rows an older CelikPanel recorded; not changed.
	LegacyFTPAccounts int `json:"legacy_ftp_accounts"`
	Total             int `json:"total"`
	// After: what the new owner does (codes; the screen says them).
	After []string `json:"after"`
	// NotCovered: credentials CelikPanel does not hold (codes).
	NotCovered []string `json:"not_covered"`
}

// planTransferRotation reads the subscription's credentials (read only).
func planTransferRotation(ctx context.Context, q rowQueryer, subID int) ([]rotationPlanItem, transferRotationPreview, error) {
	preview := transferRotationPreview{SiteAccounts: []string{}, VPNDevices: []string{}, Mailboxes: []string{},
		DatabaseUsers: []rotationDBUserLine{}, ProtectedUsers: []rotationProtectedLine{}, After: []string{},
		NotCovered: []string{"app_admin_accounts", "own_app_secrets"}}
	var accounts, vpn, mail, dbs, protected []rotationPlanItem

	// Site (file access) accounts: one per site with files.
	rows, err := q.QueryContext(ctx, `
		SELECT d.id, d.name, MIN(si.id)
		FROM domains d JOIN sites si ON si.domain_id = d.id
		WHERE d.subscription_id = ? AND COALESCE(si.project_type, 'php') <> 'dnsonly'
		GROUP BY d.id, d.name ORDER BY d.name`, subID)
	if err != nil {
		return nil, preview, err
	}
	for rows.Next() {
		var domainID, siteID int
		var name string
		if err := rows.Scan(&domainID, &name, &siteID); err != nil {
			rows.Close()
			return nil, preview, err
		}
		accounts = append(accounts, rotationPlanItem{Kind: rotationEffectSiteAccount, Target: name,
			Ref: rotationRef{SubscriptionID: subID, DomainID: domainID, SiteID: siteID, Domain: name, Username: services.SiteUsername(name)}})
		preview.SiteAccounts = append(preview.SiteAccounts, services.SiteUsername(name))
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, preview, err
	}

	// VPN peers that are live or being issued.
	rows, err = q.QueryContext(ctx, `
		SELECT name FROM vpn_peers WHERE subscription_id = ? AND desired_state = 'active' ORDER BY id`, subID)
	if err != nil {
		return nil, preview, err
	}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			rows.Close()
			return nil, preview, err
		}
		preview.VPNDevices = append(preview.VPNDevices, name)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, preview, err
	}
	if len(preview.VPNDevices) > 0 {
		vpn = append(vpn, rotationPlanItem{Kind: rotationEffectVPN, Target: "wireguard",
			Ref: rotationRef{SubscriptionID: subID}, Before: map[string]any{"peers": append([]string{}, preview.VPNDevices...)}})
	}

	rows, err = q.QueryContext(ctx, `
		SELECT ea.id, ea.address, d.id FROM email_accounts ea JOIN domains d ON d.id = ea.domain_id
		WHERE d.subscription_id = ? ORDER BY ea.address`, subID)
	if err != nil {
		return nil, preview, err
	}
	for rows.Next() {
		var id, domainID int
		var address string
		if err := rows.Scan(&id, &address, &domainID); err != nil {
			rows.Close()
			return nil, preview, err
		}
		address = strings.ToLower(strings.TrimSpace(address))
		mail = append(mail, rotationPlanItem{Kind: rotationEffectMailbox, Target: address,
			Ref: rotationRef{SubscriptionID: subID, DomainID: domainID, MailboxID: id}})
		preview.Mailboxes = append(preview.Mailboxes, address)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, preview, err
	}

	// Database users, with the WordPress CelikPanel installed for each.
	rows, err = q.QueryContext(ctx, `
		SELECT du.id, du.server_id, du.username, LOWER(t.name), COALESCE(ds.host, ''), COALESCE(ds.port, 0),
		       COALESCE(app.domain_id, 0), COALESCE(app.domain_name, ''), COALESCE(app.database_name, ''),
		       COALESCE(app.app_kind, '')
		FROM database_users du
		JOIN database_servers ds ON ds.id = du.server_id
		JOIN database_server_types t ON t.id = ds.type_id
		LEFT JOIN (
			SELECT a.database_server_id, a.database_user, a.database_name, a.domain_id, d.name AS domain_name,
			       'wordpress' AS app_kind
			FROM application_install_operations a JOIN domains d ON d.id = a.domain_id
			WHERE a.status = 'applied' AND a.subscription_id = ?1
			UNION ALL
			SELECT c.database_server_id, c.database_user, c.database_name, c.domain_id, d.name AS domain_name,
			       c.app_id AS app_kind
			FROM app_catalog_operations c JOIN domains d ON d.id = c.domain_id
			WHERE c.status IN ('applied', 'setup_failed') AND c.subscription_id = ?1
		) app ON app.database_server_id = du.server_id AND app.database_user = du.username
		WHERE du.subscription_id = ?1
		ORDER BY du.username, du.id`, subID)
	if err != nil {
		return nil, preview, err
	}
	for rows.Next() {
		var id, serverID, port, appDomainID int
		var username, engine, host, appDomain, appDB, appKind string
		if err := rows.Scan(&id, &serverID, &username, &engine, &host, &port, &appDomainID, &appDomain, &appDB, &appKind); err != nil {
			rows.Close()
			return nil, preview, err
		}
		switch engine {
		case "mariadb", "mysql":
			engine, port = "mysql", 0
		case "postgresql", "postgres":
			engine = "postgresql"
		default:
			continue
		}
		ref := rotationRef{SubscriptionID: subID, DBUserID: id, Engine: engine, Host: host, Port: port, Username: username,
			AppDomainID: appDomainID, AppDomain: appDomain, AppDBName: appDB, AppKind: appKind}
		item := rotationPlanItem{Kind: rotationEffectDatabaseUser, Target: strconv.Itoa(serverID) + ":" + username, Ref: ref}
		line := rotationDBUserLine{Username: username, AppDomain: appDomain}
		if !localDatabaseHost(host) {
			item.Manual = true
			item.Detail = "on another server (" + host + "); its administrator changes this user's password there"
			line.Host = host
		}
		dbs = append(dbs, item)
		preview.DatabaseUsers = append(preview.DatabaseUsers, line)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, preview, err
	}
	// Rows an older CelikPanel recorded in the legacy table.
	rows, err = q.QueryContext(ctx, `SELECT db_user, COALESCE(host, '') FROM databases WHERE subscription_id = ? ORDER BY db_user`, subID)
	if err != nil {
		return nil, preview, err
	}
	for rows.Next() {
		var username, host string
		if err := rows.Scan(&username, &host); err != nil {
			rows.Close()
			return nil, preview, err
		}
		dbs = append(dbs, rotationPlanItem{Kind: rotationEffectDatabaseUser, Target: "legacy:" + username, Manual: true,
			Ref:    rotationRef{SubscriptionID: subID, Username: username, Host: host},
			Detail: "recorded by an older CelikPanel version; the administrator changes this user's password on the database server"})
		preview.DatabaseUsers = append(preview.DatabaseUsers, rotationDBUserLine{Username: username, Legacy: true})
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, preview, err
	}

	rows, err = q.QueryContext(ctx, `
		SELECT d.id, d.name, si.id, COUNT(u.id)
		FROM site_protected_users u
		JOIN site_protected_dirs pd ON pd.id = u.dir_id
		JOIN sites si ON si.id = pd.site_id
		JOIN domains d ON d.id = si.domain_id
		WHERE d.subscription_id = ?
		GROUP BY d.id, d.name, si.id ORDER BY d.name`, subID)
	if err != nil {
		return nil, preview, err
	}
	for rows.Next() {
		var domainID, siteID, users int
		var name string
		if err := rows.Scan(&domainID, &name, &siteID, &users); err != nil {
			rows.Close()
			return nil, preview, err
		}
		protected = append(protected, rotationPlanItem{Kind: rotationEffectProtected, Target: name,
			Ref: rotationRef{SubscriptionID: subID, DomainID: domainID, SiteID: siteID, Domain: name}, Before: map[string]any{"users": users}})
		preview.ProtectedUsers = append(preview.ProtectedUsers, rotationProtectedLine{Domain: name, Users: users})
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, preview, err
	}
	if err := q.QueryRowContext(ctx, `SELECT COUNT(*) FROM ftp_accounts WHERE subscription_id = ?`, subID).Scan(&preview.LegacyFTPAccounts); err != nil {
		return nil, preview, err
	}
	if preview.LegacyFTPAccounts > 0 {
		preview.NotCovered = append(preview.NotCovered, "legacy_ftp_accounts")
	}

	plan := append(append(append(append(accounts, vpn...), mail...), dbs...), protected...)
	preview.Total = len(preview.SiteAccounts) + len(preview.VPNDevices) + len(preview.Mailboxes) + len(preview.DatabaseUsers)
	for _, line := range preview.ProtectedUsers {
		preview.Total += line.Users
	}
	if len(preview.Mailboxes) > 0 {
		preview.After = append(preview.After, "mail_clients")
	}
	for _, line := range preview.DatabaseUsers {
		if line.AppDomain == "" && line.Host == "" && !line.Legacy {
			preview.After = append(preview.After, "database_apps")
			break
		}
	}
	if len(preview.SiteAccounts) > 0 {
		preview.After = append(preview.After, "file_access")
	}
	if len(preview.VPNDevices) > 0 {
		preview.After = append(preview.After, "vpn_devices")
	}
	if len(preview.ProtectedUsers) > 0 {
		preview.After = append(preview.After, "protected_folders")
	}
	return plan, preview, nil
}

// createTransferRotation writes the operation and its checkpoints inside the
// transfer's transaction and marks the VPN peers revoked there. It returns ""
// when the subscription holds no credential.
func createTransferRotation(ctx context.Context, tx *sql.Tx, transferID, subID, actorID int) (string, error) {
	plan, _, err := planTransferRotation(ctx, tx, subID)
	if err != nil {
		return "", err
	}
	if len(plan) == 0 {
		return "", nil
	}
	id, err := newServiceOperationID()
	if err != nil {
		return "", err
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO transfer_rotations (id, transfer_id, subscription_id, actor_id) VALUES (?, ?, ?, ?)`,
		id, transferID, subID, nullablePositiveInt(actorID)); err != nil {
		return "", err
	}
	for seq, item := range plan {
		ref, err := json.Marshal(item.Ref)
		if err != nil {
			return "", err
		}
		before := item.Before
		if before == nil {
			before = map[string]any{}
		}
		beforeJSON, err := json.Marshal(before)
		if err != nil {
			return "", err
		}
		state := rotationStepPending
		if item.Manual {
			state = rotationStepManual
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO transfer_rotation_effects (operation_id, seq, kind, target, ref, before, state, detail)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, id, seq, item.Kind, item.Target, string(ref), string(beforeJSON), state, nullIfEmpty(item.Detail)); err != nil {
			return "", err
		}
	}
	// The peers leave the desired state now; the vpn step proves the live
	// configuration followed.
	if _, err := tx.ExecContext(ctx, `
		UPDATE vpn_peers SET desired_state = 'revoked', sync_state = 'pending', sync_error = NULL, updated_at = datetime('now')
		WHERE subscription_id = ? AND desired_state = 'active'`, subID); err != nil {
		return "", err
	}
	return id, nil
}

// ---- running ----

// rotationNative is what a rotation does on the server; tests replace it.
type rotationNative interface {
	fileAccessState(ctx context.Context, site transport.FileAccessSite) (transport.FileAccessStateResponse, error)
	revokeFileAccess(ctx context.Context, req transport.ApplyFileAccessRequest) (transport.ApplyFileAccessResponse, error)
	setMailboxPassword(ctx context.Context, email, password string) (bool, error)
	endMailSessions(ctx context.Context, email string) (transport.EndMailSessionsResponse, error)
	rotateDatabaseUser(ctx context.Context, req transport.RotateDatabaseUserPasswordRequest) (transport.RotateDatabaseUserPasswordResponse, error)
	syncVPN(ctx context.Context) error
}

type panelRotationNative struct{ p *Panel }

// errRotationAgentSilent: the server's management service (the Agent) did not
// answer the version read before a file access step (the lab's F11): said as
// such, not as a panel update to finish.
var errRotationAgentSilent = errors.New("the server's management service did not answer")

func (n panelRotationNative) fileAccessState(ctx context.Context, site transport.FileAccessSite) (transport.FileAccessStateResponse, error) {
	var agent transport.AgentVersionResponse
	if err := n.p.callAgentContext(ctx, "Agent.Version", &transport.Empty{}, &agent); err != nil {
		return transport.FileAccessStateResponse{}, fmt.Errorf("%w (%v)", errRotationAgentSilent, err)
	}
	if err := requireKnownAgentCapabilities(agent.Capabilities, transport.AgentCapabilityFileAccessV1); err != nil {
		return transport.FileAccessStateResponse{}, errFileAccessAgentUpgrade
	}
	var state transport.FileAccessStateResponse
	err := n.p.callAgentContext(ctx, "Agent.FileAccessStateV1", &transport.FileAccessStateRequest{Site: site}, &state)
	return state, err
}

func (n panelRotationNative) revokeFileAccess(ctx context.Context, req transport.ApplyFileAccessRequest) (transport.ApplyFileAccessResponse, error) {
	req.ExpectedBuildCommit = strings.TrimSpace(buildCommit)
	var resp transport.ApplyFileAccessResponse
	err := n.p.callAgentContext(ctx, "Agent.ApplyFileAccessV1", &req, &resp)
	// The rotation's step reads no warnings: a failure is logged.
	_ = n.p.openFTPPortsAfterTakeOver(ctx, err == nil && resp.FTPTakenOver)
	return resp, err
}

func (n panelRotationNative) setMailboxPassword(ctx context.Context, email, password string) (bool, error) {
	var resp transport.MailMutationResponse
	err := n.p.callAgentContext(ctx, "Agent.UpdateMailPassword", &transport.UpdateMailPasswordRequest{
		ExpectedBuildCommit: strings.TrimSpace(buildCommit), Email: email, NewPassword: password,
	}, &resp)
	if err != nil {
		if agentAnsweredExactly(err, transport.MailConfigurationBusy) {
			return false, errors.New(transport.MailConfigurationBusy)
		}
		// An Agent's message is not passed on: it must not echo a password.
		return false, errors.New("the Agent did not confirm the mailbox password change")
	}
	return resp.Applied, nil
}

func (n panelRotationNative) endMailSessions(ctx context.Context, email string) (transport.EndMailSessionsResponse, error) {
	var resp transport.EndMailSessionsResponse
	err := n.p.callAgentContext(ctx, "Agent.EndMailSessionsV1", &transport.EndMailSessionsRequest{
		ExpectedBuildCommit: strings.TrimSpace(buildCommit), Email: email,
	}, &resp)
	return resp, err
}

func (n panelRotationNative) rotateDatabaseUser(ctx context.Context, req transport.RotateDatabaseUserPasswordRequest) (transport.RotateDatabaseUserPasswordResponse, error) {
	req.ExpectedBuildCommit = strings.TrimSpace(buildCommit)
	var resp transport.RotateDatabaseUserPasswordResponse
	err := n.p.callAgentContext(ctx, "Agent.RotateDatabaseUserPasswordV1", &req, &resp)
	resp.Error = withDatabaseAccountRefusal(resp.AccountRefused, req.User.Username, resp.Error)
	return resp, err
}

func (n panelRotationNative) syncVPN(ctx context.Context) error {
	return panelSuspensionNative(n).syncVPN(ctx)
}

func (p *Panel) rotationNativeOps() rotationNative {
	if p.rotationNative != nil {
		return p.rotationNative
	}
	return panelRotationNative{p: p}
}

type rotationOperationRow struct {
	ID             string
	TransferID     int
	SubscriptionID int
	ActorID        int
	State          string
	Attempts       int
	ErrorKind      string
	LastError      string
	CreatedAt      string
	FinishedAt     string
}

type rotationEffectRow struct {
	Seq    int
	Kind   string
	Target string
	Ref    rotationRef
	Before string
	State  string
	Detail string
}

func loadRotationOperation(ctx context.Context, q rowQueryer, where string, args ...any) (rotationOperationRow, error) {
	var op rotationOperationRow
	var actor sql.NullInt64
	var errKind, lastErr, finished sql.NullString
	err := q.QueryRowContext(ctx, `
		SELECT id, transfer_id, subscription_id, actor_id, state, attempts, error_kind, last_error, created_at, finished_at
		FROM transfer_rotations WHERE `+where, args...).
		Scan(&op.ID, &op.TransferID, &op.SubscriptionID, &actor, &op.State, &op.Attempts, &errKind, &lastErr, &op.CreatedAt, &finished)
	op.ActorID = int(actor.Int64)
	op.ErrorKind, op.LastError, op.FinishedAt = errKind.String, lastErr.String, finished.String
	return op, err
}

func loadRotationEffects(ctx context.Context, q rowQueryer, opID string) ([]rotationEffectRow, error) {
	rows, err := q.QueryContext(ctx, `
		SELECT seq, kind, target, ref, before, state, COALESCE(detail, '')
		FROM transfer_rotation_effects WHERE operation_id = ? ORDER BY seq`, opID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var effects []rotationEffectRow
	for rows.Next() {
		var e rotationEffectRow
		var ref string
		if err := rows.Scan(&e.Seq, &e.Kind, &e.Target, &ref, &e.Before, &e.State, &e.Detail); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(ref), &e.Ref); err != nil {
			return nil, fmt.Errorf("rotation step %d reference: %w", e.Seq, err)
		}
		effects = append(effects, e)
	}
	return effects, rows.Err()
}

func rotationStepFinished(state string) bool {
	return state == rotationStepDone || state == rotationStepManual || state == rotationStepReplaced
}

// claimRotationStep marks a step running; false when the new owner replaced
// it meanwhile.
func (p *Panel) claimRotationStep(ctx context.Context, opID string, seq int) (bool, error) {
	res, err := p.db.GetDB().ExecContext(ctx, `
		UPDATE transfer_rotation_effects SET state = 'running', updated_at = datetime('now')
		WHERE operation_id = ? AND seq = ? AND state IN ('pending', 'running', 'failed')`, opID, seq)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}

func (p *Panel) finishRotationStep(ctx context.Context, opID string, seq int, state, detail, before string) error {
	query := `UPDATE transfer_rotation_effects SET state = ?, detail = ?, updated_at = datetime('now')`
	args := []any{state, nullIfEmpty(detail)}
	if before != "" {
		query += `, before = ?`
		args = append(args, before)
	}
	query += ` WHERE operation_id = ? AND seq = ? AND state = 'running'`
	args = append(args, opID, seq)
	_, err := p.db.GetDB().ExecContext(ctx, query, args...)
	return err
}

// runTransferRotation continues one running operation. A failed first step
// (file access) stops the run: the later steps write new passwords that an
// open shell could read. Other failures do not stop the steps after them.
func (p *Panel) runTransferRotation(ctx context.Context, opID string) error {
	db := p.db.GetDB()
	op, err := loadRotationOperation(ctx, db, `id = ?`, opID)
	if err != nil {
		return err
	}
	if op.State != "running" {
		return nil
	}
	if _, err := db.ExecContext(ctx, `
		UPDATE transfer_rotations SET attempts = attempts + 1, updated_at = datetime('now') WHERE id = ? AND state = 'running'`, opID); err != nil {
		return err
	}
	op.Attempts++
	effects, err := loadRotationEffects(ctx, db, opID)
	if err != nil {
		return err
	}
	native := p.rotationNativeOps()
	var firstErr error
	var firstStep rotationEffectRow
	barrier := false
	for _, effect := range effects {
		if rotationStepFinished(effect.State) {
			continue
		}
		if barrier {
			continue
		}
		claimed, err := p.claimRotationStep(ctx, opID, effect.Seq)
		if err != nil {
			return err
		}
		if !claimed {
			continue
		}
		state, detail, before, stepErr := p.runRotationStep(ctx, native, op, effect)
		if stepErr != nil {
			if err := p.finishRotationStep(ctx, opID, effect.Seq, rotationStepFailed, stepErr.Error(), before); err != nil {
				return err
			}
			if firstErr == nil {
				firstErr, firstStep = stepErr, effect
			}
			if effect.Kind == rotationEffectSiteAccount {
				barrier = true
			}
			continue
		}
		if err := p.finishRotationStep(ctx, opID, effect.Seq, state, detail, before); err != nil {
			return err
		}
	}
	if firstErr != nil {
		kind := stepErrorKind(firstErr)
		message := fmt.Sprintf("%s %s: %v", firstStep.Kind, firstStep.Target, firstErr)
		// An unknown result is tried again by itself a bounded number of
		// times; a verified failure or an unmet prerequisite waits for a person.
		if kind == "unknown" && op.Attempts < rotationAutoAttempts {
			_, err := db.ExecContext(ctx, `
				UPDATE transfer_rotations SET error_kind = ?, last_error = ?, updated_at = datetime('now') WHERE id = ?`, kind, message, opID)
			return err
		}
		if _, err := db.ExecContext(ctx, `
			UPDATE transfer_rotations SET state = 'failed', error_kind = ?, last_error = ?, updated_at = datetime('now'), finished_at = datetime('now')
			WHERE id = ? AND state = 'running'`, kind, message, opID); err != nil {
			return err
		}
		p.auditRotationOutcome(ctx, op, "failed")
		return nil
	}
	// Terminal proof: every step reads done, manual or replaced.
	var open int
	if err := db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM transfer_rotation_effects WHERE operation_id = ? AND state NOT IN ('done', 'manual', 'replaced')`, opID).Scan(&open); err != nil {
		return err
	}
	if open > 0 {
		return nil
	}
	if _, err := db.ExecContext(ctx, `
		UPDATE transfer_rotations SET state = 'completed', error_kind = NULL, last_error = NULL,
		       updated_at = datetime('now'), finished_at = datetime('now')
		WHERE id = ? AND state = 'running'`, opID); err != nil {
		return err
	}
	p.auditRotationOutcome(ctx, op, "completed")
	return nil
}

// newRotationSecret: 24 random letters and digits (crypto/rand) that nobody
// is shown.
func newRotationSecret() (string, error) { return randomDBPassword() }

// siteHomeNotProvedReasons are the Agent's reasons of a site's folder that is
// missing, lacks the mark, carries another site's or cannot be read.
var siteHomeNotProvedReasons = map[string]bool{
	transport.SiteNotProvedAbsent: true, transport.SiteNotProvedNoMark: true,
	transport.SiteNotProvedOtherSite: true, transport.SiteNotProvedUnreadable: true,
	transport.SiteNotProvedLaterSite: true,
}

// rotationHomeNotProved (review MINOR 11): the file access step of a transfer
// stopped because the site's folder could not be proved this site's. It names
// that case and what to do; the new owner reads it too, so it has no command
// and no path.
func rotationHomeNotProved(account string) error {
	return &suspensionStepError{kind: "prerequisite", err: fmt.Errorf(
		"the earlier owner's password and SSH keys of %s still work: the site's folder is missing on the server or "+
			"does not carry CelikPanel's mark of this site, so nothing was changed; the server's administrator puts "+
			"the site's folder right (or deletes the site), then the step is retried", account)}
}

// rotationAccountUnread (review SF4): the server could not read its account
// list, so whether the earlier owner's account still exists is not known.
// An unknown result: CelikPanel tries again by itself; the step is never
// done on it. The new owner reads it too: no command, no path.
func rotationAccountUnread(account string) error {
	return unknownResult(fmt.Errorf(
		"whether the earlier owner's password and SSH keys of %s still work is not known: the server could not read "+
			"its list of accounts, so nothing was changed; CelikPanel tries again by itself", account))
}

// rotationRefusalCauses (review SF5): why the server refused the revocation
// of the earlier owner's password and keys, per refusal code, in fixed plain
// words. The new owner reads the step's reason, so it never carries the
// Agent's own line, a server path, a command or another customer's name; that
// line goes to the audit record (the administrator's details) only.
var rotationRefusalCauses = map[string]string{
	transport.FileAccessRefusedInvalid:         "the request CelikPanel sent to the server was not valid (a fault in CelikPanel, which the server's administrator reports)",
	transport.FileAccessRefusedAccountMismatch: "the system account of that name on the server is not this site's account",
	transport.FileAccessRefusedNoSSHD:          "the server has no SSH server, which file access needs",
	transport.FileAccessRefusedSSHDOwner:       "the server's SSH settings for file access were changed by hand, so CelikPanel does not change them",
	transport.FileAccessRefusedSSHDInclude:     "the server's SSH configuration does not read CelikPanel's file access settings",
	transport.FileAccessRefusedSSHDRejected:    "the server's SSH service did not accept the change, so it was put back",
	transport.FileAccessRefusedChrootUnsafe:    "a folder of the site's file access is not safe to use",
	transport.FileAccessRefusedKeysOwner:       "the account's SSH keys file was changed by hand, so CelikPanel does not change it",
	transport.FileAccessRefusedJail:            "the command line's folders could not be set up",
	transport.FileAccessRefusedAccountChange:   "the server could not change the site's system account",
	transport.FileAccessRefusedJailTools:       "the server lacks tools the command line needs",
	transport.FileAccessRefusedView:            "the account's own file access folder could not be made or checked",
	transport.FileAccessRefusedViewGroupShared: "the account's group has other members",
	transport.FileAccessRefusedViewUnitOwner:   "the service that attaches the site's folder was changed by hand",
	transport.FileAccessRefusedViewName:        "the site's name cannot name its folder",
}

// rotationRefused is the step's reason for a refused revocation: why, who
// acts and how the step goes on, without the Agent's line.
func rotationRefused(account, refusal string) error {
	if refusal == transport.FileAccessRefusedSiteGoing {
		return &suspensionStepError{kind: "prerequisite", err: fmt.Errorf(
			"the earlier owner's password and SSH keys of %s were not changed because the site is being deleted; "+
				"once the deletion has finished, press Retry: nothing of the account is left to change then", account)}
	}
	cause, known := rotationRefusalCauses[refusal]
	if !known {
		cause = "the server refused the change"
	}
	return &suspensionStepError{kind: "prerequisite", err: fmt.Errorf(
		"the earlier owner's password and SSH keys of %s still work: %s, so nothing was changed; the server's "+
			"administrator puts it right (the Audit log names the server's answer), then the step is retried", account, cause)}
}

// auditRotationRefusal keeps the Agent's own line of a refused revocation in
// the audit record, which only the administrator reads in full.
func (p *Panel) auditRotationRefusal(op rotationOperationRow, account, refusal, detail string) {
	details, _ := json.Marshal(map[string]any{"transfer_id": op.TransferID, "operation": op.ID,
		"account": account, "refusal": refusal, "detail": detail})
	p.recordAudit(auditRecord{UserID: op.ActorID, Action: "subscription.transfer_rotate_refused",
		ResourceType: "subscription", ResourceID: op.SubscriptionID, Details: string(details)})
}

// runRotationStep changes one resource. before is the native state found
// (no secret), stored with the step.
func (p *Panel) runRotationStep(ctx context.Context, native rotationNative, op rotationOperationRow, e rotationEffectRow) (string, string, string, error) {
	switch e.Kind {
	case rotationEffectSiteAccount:
		// Ref.Domain is the name this Panel's own row held when the step was
		// planned (a domain is never renamed); the site's home is named after it.
		// D-053 (review B-B2): the row is read again by its id before every
		// attempt; a domain deleted meanwhile (its name perhaps added again by
		// someone else) ends the step as for a site that no longer exists.
		if still, err := p.domainRowStill(ctx, e.Ref.DomainID, e.Ref.Domain, e.Ref.SubscriptionID); err != nil {
			return "", "", "", err
		} else if !still {
			return rotationStepDone, "the site no longer exists; nothing to change", "", nil
		}
		site := transport.FileAccessSite{SubscriptionID: e.Ref.SubscriptionID, DomainID: e.Ref.DomainID, Username: e.Ref.Username, Domain: e.Ref.Domain}
		state, err := native.fileAccessState(ctx, site)
		// The lab's F11: a management service that does not answer while no
		// panel update runs is said as such; the update sentence stays for an
		// update not finished. The dial's own words go to the log only.
		if errors.Is(err, errRotationAgentSilent) && !p.admittedPanelUpdateInProgress(ctx) {
			log.Printf("[transfer rotation] the Agent did not answer before the file access step of %s: %v", e.Ref.Username, err)
			return "", "", "", &suspensionStepError{kind: "prerequisite", err: errors.New("the server's management service is not answering, so nothing was changed; the server's administrator starts it again, then Retry goes on from this step")}
		}
		if errors.Is(err, errFileAccessAgentUpgrade) || errors.Is(err, errRotationAgentSilent) {
			return "", "", "", &suspensionStepError{kind: "prerequisite", err: errors.New("the server's Agent does not offer file access yet; finish the panel update, then retry")}
		}
		if err != nil {
			if reason, _, notProved := siteNotProvedFromText(err.Error()); notProved && siteHomeNotProvedReasons[reason] {
				return "", "", "", rotationHomeNotProved(e.Ref.Username)
			}
			return "", "", "", unknownResult(err)
		}
		// Review SF4: an account list the server could not read says nothing
		// about the account; the step is an unknown result, tried again, and
		// never done on it.
		if state.Account.Unreadable || state.Error != "" {
			log.Printf("[transfer rotation] the state of %s could not be read: %s", e.Ref.Username, state.Error)
			return "", "", "", rotationAccountUnread(e.Ref.Username)
		}
		if !state.Account.Exists {
			return rotationStepDone, "the site has no system account; nothing to change", "", nil
		}
		before, _ := json.Marshal(map[string]any{"enabled": state.Account.Enabled, "ssh": state.Account.SSH,
			"password": state.Account.Password, "keys": len(state.Account.Keys)})
		reconcile, err := p.fileAccessReconcileSites(ctx, fileAccessSite{DomainID: e.Ref.DomainID, SubscriptionID: e.Ref.SubscriptionID})
		if err != nil {
			return "", "", string(before), err
		}
		readOnly, err := subscriptionUploadsBlocked(ctx, p.db.GetDB(), e.Ref.SubscriptionID)
		if err != nil {
			return "", "", string(before), err
		}
		resp, err := native.revokeFileAccess(ctx, transport.ApplyFileAccessRequest{Site: site, Enabled: false, RevokeCredentials: true, Reconcile: reconcile, ReadOnly: readOnly})
		if err != nil {
			return "", "", string(before), unknownResult(err)
		}
		if resp.Refusal != "" {
			if resp.Refusal == transport.FileAccessRefusedNoAccount {
				return rotationStepDone, "the site has no system account; nothing to change", string(before), nil
			}
			if resp.Refusal == transport.FileAccessRefusedAccountUnreadable {
				log.Printf("[transfer rotation] %s: %s (%s)", e.Ref.Username, resp.Detail, resp.Refusal)
				return "", "", string(before), rotationAccountUnread(e.Ref.Username)
			}
			if resp.Refusal == transport.FileAccessRefusedHomeNotProved {
				return "", "", string(before), rotationHomeNotProved(e.Ref.Username)
			}
			// Review SF5: the step's reason is fixed words per code; the
			// Agent's line goes to the audit record only.
			p.auditRotationRefusal(op, e.Ref.Username, resp.Refusal, resp.Detail)
			return "", "", string(before), rotationRefused(e.Ref.Username, resp.Refusal)
		}
		if resp.Incomplete != "" {
			// D-053 (14 December 2026): the earlier owner's password and keys
			// are removed and new sign-ins are closed, but an open session of
			// the account could not be ended; the step stays open until it ends.
			// This reason is read by the new owner too: no command, no path.
			return "", "", string(before), verifiedFailure("the earlier owner's password and SSH keys of %s are removed and no new sign-in can start, but an open session of the account could not be ended; the server's administrator ends it, then the step is retried",
				e.Ref.Username)
		}
		after := resp.State.Account
		if !resp.Applied || after.Enabled || len(after.Keys) > 0 || after.Password == "set" || after.Password == "locked" || after.Password == "empty" {
			return "", "", string(before), verifiedFailure("the account still reads enabled=%t, keys=%d, password=%s after the change", after.Enabled, len(after.Keys), after.Password)
		}
		return rotationStepDone, fmt.Sprintf("file access closed, password removed, %d SSH key(s) removed", len(state.Account.Keys)), string(before), nil

	case rotationEffectVPN:
		if err := native.syncVPN(ctx); err != nil {
			if errors.Is(err, errVPNNotSetUp) {
				return rotationStepDone, "WireGuard is not set up on this server; the devices are revoked in CelikPanel", "", nil
			}
			return "", "", "", unknownResult(err)
		}
		return rotationStepDone, "the devices were removed from the live WireGuard configuration", "", nil

	case rotationEffectMailbox:
		// The address exactly as the mail files have it (the Agent refuses
		// another spelling), from the row, not from the step's target.
		var stored, domain string
		err := p.db.GetDB().QueryRowContext(ctx, `
			SELECT a.address, d.name FROM email_accounts a JOIN domains d ON d.id = a.domain_id WHERE a.id = ?`,
			e.Ref.MailboxID).Scan(&stored, &domain)
		if errors.Is(err, sql.ErrNoRows) {
			return rotationStepDone, "the mailbox no longer exists", "", nil
		}
		if err != nil {
			return "", "", "", err
		}
		address, err := transport.CanonicalMailboxForDomain(stored, domain)
		if err != nil {
			return "", "", "", verifiedFailure("the stored mailbox address is not valid; it was not changed")
		}
		secret, err := newRotationSecret()
		if err != nil {
			return "", "", "", err
		}
		// One mail change at a time, as the Mail screen does.
		p.mailMutationMu.Lock()
		applied, err := native.setMailboxPassword(ctx, address, secret)
		p.mailMutationMu.Unlock()
		if err != nil {
			return "", "", "", unknownResult(err)
		}
		if !applied {
			return "", "", "", unknownResult(errors.New("the Agent did not confirm the password change"))
		}
		ended, err := native.endMailSessions(ctx, address)
		if err != nil {
			return "", "", "", unknownResult(fmt.Errorf("password changed; ending open sessions: %w", err))
		}
		if !ended.Applied {
			return "", "", "", verifiedFailure("password changed, but open mail sessions were not ended: %s", ended.Error)
		}
		return rotationStepDone, "new password set (not shown to anyone); open mail sessions ended", "", nil

	case rotationEffectDatabaseUser:
		return p.runDatabaseUserRotation(ctx, native, e)

	case rotationEffectProtected:
		site, err := p.siteFeatureSite(ctx, e.Ref.DomainID)
		if errors.Is(err, sql.ErrNoRows) {
			return rotationStepDone, "the site no longer exists", "", nil
		}
		if err != nil {
			return "", "", "", err
		}
		changed := 0
		_, err = p.changeSiteFeatures(ctx, e.Ref.DomainID, site, func(state *siteFeatureState) (string, error) {
			for d := range state.Dirs {
				for u := range state.Dirs[d].Users {
					secret, err := newRotationSecret()
					if err != nil {
						return "", err
					}
					hash, err := bcrypt.GenerateFromPassword([]byte(secret), siteProtectBcryptCost)
					if err != nil {
						return "", err
					}
					state.Dirs[d].Users[u].Hash = "$2y$" + strings.TrimPrefix(string(hash), "$2a$")
					changed++
				}
			}
			return "", nil
		})
		if err != nil {
			var held *siteFileHeldError
			if errors.As(err, &held) {
				return "", "", "", &suspensionStepError{kind: "prerequisite", err: errors.New("the site's nginx file was changed on the server, so CelikPanel kept it; review it on the domain's Site configuration screen, then retry")}
			}
			return "", "", "", unknownResult(err)
		}
		return rotationStepDone, fmt.Sprintf("%d folder user(s) got a new password (not shown to anyone)", changed), "", nil
	}
	return "", "", "", verifiedFailure("unknown step kind %q", e.Kind)
}

func (p *Panel) runDatabaseUserRotation(ctx context.Context, native rotationNative, e rotationEffectRow) (string, string, string, error) {
	var exists int
	if err := p.db.GetDB().QueryRowContext(ctx, `SELECT COUNT(*) FROM database_users WHERE id = ?`, e.Ref.DBUserID).Scan(&exists); err != nil {
		return "", "", "", err
	}
	if exists == 0 {
		return rotationStepDone, "the database user no longer exists", "", nil
	}
	if p.secrets == nil {
		return "", "", "", &suspensionStepError{kind: "prerequisite", err: errors.New("the panel's secret storage is unavailable")}
	}
	secret, err := newRotationSecret()
	if err != nil {
		return "", "", "", err
	}
	sealed, err := p.secrets.Encrypt(secret)
	if err != nil {
		return "", "", "", err
	}
	req := transport.RotateDatabaseUserPasswordRequest{
		User:        transport.SuspensionDatabaseUser{Engine: e.Ref.Engine, Port: e.Ref.Port, Username: e.Ref.Username},
		NewPassword: secret,
	}
	// D-053 (review B-B2): the application's domain row is read again by its
	// id before every attempt. When it is gone (its name perhaps added again
	// by someone else), the user's password still changes, and no site's
	// configuration file is written.
	appStill := false
	if e.Ref.AppDomainID > 0 {
		still, err := p.domainRowStill(ctx, e.Ref.AppDomainID, e.Ref.AppDomain, e.Ref.SubscriptionID)
		if err != nil {
			return "", "", "", err
		}
		appStill = still
	}
	if appStill {
		kind := e.Ref.AppKind
		if kind == "" {
			kind = "wordpress"
		}
		req.App = &transport.DatabaseUserApp{Kind: kind, SubscriptionID: e.Ref.SubscriptionID, DomainID: e.Ref.AppDomainID,
			Domain: e.Ref.AppDomain, SiteUsername: services.SiteUsername(e.Ref.AppDomain), DBName: e.Ref.AppDBName, Required: true}
	}
	resp, err := native.rotateDatabaseUser(ctx, req)
	if err != nil {
		return "", "", "", unknownResult(err)
	}
	// The engine has the new password: keep it sealed, whatever came after.
	if resp.PasswordChanged {
		if _, err := p.db.GetDB().ExecContext(ctx, `UPDATE database_users SET password = ?, updated_at = datetime('now') WHERE id = ?`, sealed, e.Ref.DBUserID); err != nil {
			return "", "", "", err
		}
		// The database tool's windows as this user are checked at once, after
		// the write (design C.5; fix round 1): the engine's old password is gone.
		p.dbManager.endWhere(dbmFilter{DatabaseUserID: int64(e.Ref.DBUserID)}, dbmRecheck)
	}
	switch {
	case resp.Absent:
		return rotationStepDone, "the user does not exist on the database engine; nothing to change", "", nil
	case resp.AppConflict:
		return "", "", "", &suspensionStepError{kind: "prerequisite", err: fmt.Errorf(
			"%s on %s: %s. Its database password was not changed so the site keeps working; the new owner sets a new password for %s under Databases and puts it into the site's configuration",
			rotationAppName(e.Ref.AppKind), e.Ref.AppDomain, resp.AppDetail, e.Ref.Username)}
	case resp.Error != "":
		return "", "", "", verifiedFailure("%s", resp.Error)
	case !resp.Applied:
		return "", "", "", unknownResult(errors.New("the Agent confirmed nothing"))
	}
	if e.Ref.AppDomainID > 0 && !appStill {
		return rotationStepDone, "new password set on the engine (not shown to anyone); open sessions ended; the site of its application no longer exists", "", nil
	}
	if resp.AppUpdated {
		return rotationStepDone, "new password set on the engine (not shown to anyone), open sessions ended, " + rotationAppName(e.Ref.AppKind) + " on " + e.Ref.AppDomain + " updated", "", nil
	}
	return rotationStepDone, "new password set on the engine (not shown to anyone); open sessions ended", "", nil
}

// auditRotationOutcome writes subscription.transfer_rotate with counts only.
func (p *Panel) auditRotationOutcome(ctx context.Context, op rotationOperationRow, result string) {
	counts := map[string]any{}
	rows, err := p.db.GetDB().QueryContext(ctx, `
		SELECT kind, state, COUNT(*) FROM transfer_rotation_effects WHERE operation_id = ? GROUP BY kind, state`, op.ID)
	if err == nil {
		for rows.Next() {
			var kind, state string
			var n int
			if rows.Scan(&kind, &state, &n) == nil {
				counts[kind+"_"+state] = n
			}
		}
		rows.Close()
	}
	details, _ := json.Marshal(map[string]any{"transfer_id": op.TransferID, "operation": op.ID, "result": result, "counts": counts})
	p.recordAudit(auditRecord{UserID: op.ActorID, Action: "subscription.transfer_rotate", ResourceType: "subscription", ResourceID: op.SubscriptionID, Details: string(details)})
}

// runPendingTransferRotations runs every running rotation once, oldest
// first. It shares the suspension worker's lock: both change the same
// accounts, so they never run at the same time.
func (p *Panel) runPendingTransferRotations(ctx context.Context) error {
	p.suspensionWorker.mu.Lock()
	defer p.suspensionWorker.mu.Unlock()
	rows, err := p.db.GetDB().QueryContext(ctx, `SELECT id FROM transfer_rotations WHERE state = 'running' ORDER BY created_at, rowid`)
	if err != nil {
		return err
	}
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return err
		}
		ids = append(ids, id)
	}
	rows.Close()
	var errs []error
	for _, id := range ids {
		if err := p.runTransferRotation(ctx, id); err != nil {
			errs = append(errs, fmt.Errorf("transfer rotation %s: %w", id, err))
		}
	}
	return errors.Join(errs...)
}

// ---- view, retry and the new owner's own changes ----

type rotationEffectView struct {
	Kind   string `json:"kind"`
	Target string `json:"target"`
	State  string `json:"state"`
	Detail string `json:"detail,omitempty"`
}

type rotationCounts struct {
	Total    int `json:"total"`
	Done     int `json:"done"`
	Pending  int `json:"pending"`
	Failed   int `json:"failed"`
	Manual   int `json:"manual"`
	Replaced int `json:"replaced"`
}

type transferRotationView struct {
	ID         string               `json:"id"`
	State      string               `json:"state"`
	Attempts   int                  `json:"attempts"`
	CreatedAt  string               `json:"created_at"`
	FinishedAt string               `json:"finished_at,omitempty"`
	Guidance   suspensionGuidance   `json:"guidance"`
	Counts     rotationCounts       `json:"counts"`
	Effects    []rotationEffectView `json:"effects"`
}

func rotationGuidance(op rotationOperationRow, counts rotationCounts) suspensionGuidance {
	switch op.State {
	case "running":
		g := suspensionGuidance{Result: "in_progress", Reason: "Changing the subscription's passwords and keys on this server.",
			WhoActs: "none", NextAction: "Nothing to do; this page follows the operation.",
			Resumes: "If the panel restarts, the same operation continues where it stopped."}
		if op.LastError != "" {
			g.Reason = "Paused after a result that could not be confirmed: " + op.LastError
			g.WhoActs = "panel"
			g.NextAction = "CelikPanel tries again by itself within a minute (at most " + strconv.Itoa(rotationAutoAttempts) + " attempts)."
		}
		return g
	case "failed":
		g := suspensionGuidance{Reason: op.LastError, WhoActs: "approver_or_new_owner",
			NextAction: "Fix the cause named here, then press Retry. Until then the steps marked still to do keep the previous owner's credential.",
			Resumes:    "Retry runs the same operation from the steps that are not finished; finished steps are not repeated."}
		switch op.ErrorKind {
		case "prerequisite":
			g.Result = "prerequisite"
		case "verified_failure":
			g.Result = "verified_failure"
		default:
			g.Result = "unknown"
			g.NextAction = "The result of the last step is not known. Press Retry; each step reads the server before it changes anything."
		}
		return g
	}
	g := suspensionGuidance{Result: "done", Reason: "Every password and key the previous owner knew was changed or removed.",
		WhoActs: "new_owner", NextAction: "Set new passwords for the mailboxes, database users, file access and devices you use.", Resumes: ""}
	if counts.Manual > 0 {
		g.Reason = "Every credential on this server was changed; " + strconv.Itoa(counts.Manual) + " item(s) live elsewhere."
		g.WhoActs = "administrator"
		g.NextAction = "Change the items marked manual on their own server, then the new owner sets new passwords."
	}
	return g
}

func (p *Panel) transferRotationView(ctx context.Context, transferID int) (*transferRotationView, error) {
	db := p.db.GetDB()
	op, err := loadRotationOperation(ctx, db, `transfer_id = ?`, transferID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	effects, err := loadRotationEffects(ctx, db, op.ID)
	if err != nil {
		return nil, err
	}
	view := &transferRotationView{ID: op.ID, State: op.State, Attempts: op.Attempts, CreatedAt: op.CreatedAt,
		FinishedAt: op.FinishedAt, Effects: []rotationEffectView{}}
	for _, e := range effects {
		view.Effects = append(view.Effects, rotationEffectView{Kind: e.Kind, Target: rotationEffectLabel(e), State: e.State, Detail: e.Detail})
		view.Counts.Total++
		switch e.State {
		case rotationStepDone:
			view.Counts.Done++
		case rotationStepFailed:
			view.Counts.Failed++
		case rotationStepManual:
			view.Counts.Manual++
		case rotationStepReplaced:
			view.Counts.Replaced++
		default:
			view.Counts.Pending++
		}
	}
	view.Guidance = rotationGuidance(op, view.Counts)
	return view, nil
}

// rotationEffectLabel is what the screen names: an account, an address, a
// user (its server id stays out).
func rotationEffectLabel(e rotationEffectRow) string {
	switch e.Kind {
	case rotationEffectSiteAccount:
		return e.Ref.Username
	case rotationEffectDatabaseUser:
		return e.Ref.Username
	}
	return e.Target
}

var errRotationNothingToRetry = errors.New("nothing to retry")

// retryTransferRotation continues a failed rotation: the same operation from
// its unfinished steps. A running one is left alone (polling and repeated
// presses never start a second run).
func (p *Panel) retryTransferRotation(ctx context.Context, transferID int) (bool, error) {
	tx, err := p.db.GetDB().BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	var id, state string
	err = tx.QueryRowContext(ctx, `SELECT id, state FROM transfer_rotations WHERE transfer_id = ?`, transferID).Scan(&id, &state)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && state == "completed") {
		return false, errRotationNothingToRetry
	}
	if err != nil {
		return false, err
	}
	if state == "running" {
		return false, nil
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE transfer_rotations SET state = 'running', attempts = 0, error_kind = NULL, last_error = NULL, finished_at = NULL,
		       updated_at = datetime('now') WHERE id = ? AND state = 'failed'`, id); err != nil {
		return false, err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE transfer_rotation_effects SET state = 'pending', updated_at = datetime('now')
		WHERE operation_id = ? AND state IN ('failed', 'running')`, id); err != nil {
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	p.kickSuspensionWorker()
	return true, nil
}

var errRotationStepRunning = errors.New("the transfer's change of this credential is running now")

// claimReplacedCredential: the new owner is about to set this credential
// themselves; an unfinished rotation step for it is marked replaced first so
// the worker cannot overwrite the new password. found says a step was
// claimed (release it if the owner's change fails).
func (p *Panel) claimReplacedCredential(ctx context.Context, kind, target string) (bool, error) {
	db := p.db.GetDB()
	var running int
	if err := db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM transfer_rotation_effects e JOIN transfer_rotations o ON o.id = e.operation_id
		WHERE e.kind = ? AND e.target = ? AND e.state = 'running' AND o.state IN ('running', 'failed')`, kind, target).Scan(&running); err != nil {
		return false, err
	}
	if running > 0 {
		return false, errRotationStepRunning
	}
	res, err := db.ExecContext(ctx, `
		UPDATE transfer_rotation_effects SET state = 'replaced', detail = 'the new owner set a new one', updated_at = datetime('now')
		WHERE kind = ? AND target = ? AND state IN ('pending', 'failed')
		  AND operation_id IN (SELECT id FROM transfer_rotations WHERE state IN ('running', 'failed'))`, kind, target)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	if err != nil || n == 0 {
		return false, err
	}
	// A failed operation whose last open step this was is finished now.
	p.completeSatisfiedRotations(ctx)
	return true, nil
}

// releaseReplacedCredential undoes a claim when the owner's change failed.
func (p *Panel) releaseReplacedCredential(ctx context.Context, kind, target string) {
	if _, err := p.db.GetDB().ExecContext(ctx, `
		UPDATE transfer_rotation_effects SET state = 'pending', detail = NULL, updated_at = datetime('now')
		WHERE kind = ? AND target = ? AND state = 'replaced'
		  AND operation_id IN (SELECT id FROM transfer_rotations WHERE state IN ('running', 'failed'))`, kind, target); err != nil {
		log.Printf("[transfer rotation] release %s step: %v", kind, err)
	}
	p.kickSuspensionWorker()
}

// completeSatisfiedRotations ends failed operations with no open step.
func (p *Panel) completeSatisfiedRotations(ctx context.Context) {
	db := p.db.GetDB()
	rows, err := db.QueryContext(ctx, `
		SELECT o.id FROM transfer_rotations o WHERE o.state = 'failed' AND NOT EXISTS (
			SELECT 1 FROM transfer_rotation_effects e WHERE e.operation_id = o.id AND e.state NOT IN ('done', 'manual', 'replaced'))`)
	if err != nil {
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
	for _, id := range ids {
		res, err := db.ExecContext(ctx, `
			UPDATE transfer_rotations SET state = 'completed', error_kind = NULL, last_error = NULL, updated_at = datetime('now'), finished_at = datetime('now')
			WHERE id = ? AND state = 'failed'`, id)
		if err != nil {
			continue
		}
		if n, _ := res.RowsAffected(); n == 1 {
			if op, err := loadRotationOperation(ctx, db, `id = ?`, id); err == nil {
				p.auditRotationOutcome(ctx, op, "completed")
			}
		}
	}
}

// siteAccountRotationOpen: the site's file access step is not finished, so
// opening access must wait (the old owner's password or keys may still be
// on the account).
func (p *Panel) siteAccountRotationOpen(ctx context.Context, domainID int) (bool, error) {
	var n int
	err := p.db.GetDB().QueryRowContext(ctx, `
		SELECT COUNT(*) FROM transfer_rotation_effects e JOIN transfer_rotations o ON o.id = e.operation_id
		WHERE e.kind = 'site_account' AND json_extract(e.ref, '$.domain_id') = ?
		  AND e.state IN ('pending', 'running', 'failed') AND o.state IN ('running', 'failed')`, domainID).Scan(&n)
	return n > 0, err
}

// rotationAppName names the application of a database user ("WordPress"
// when an older plan did not record one).
func rotationAppName(kind string) string {
	if kind == "" {
		return "WordPress"
	}
	if app, ok := appcatalog.Lookup(kind); ok {
		return app.Name
	}
	return kind
}
