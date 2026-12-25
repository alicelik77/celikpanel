package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/alicelik/celikpanel/internal/auth"
	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/passwordpolicy"
)

// Account management: the layer that makes the role hierarchy usable.
// Admins create resellers and customers; resellers create their own
// customers (parent_id = reseller). Visibility everywhere reuses the same
// ownership rules the authz layer already enforces for resources.
//
// Hesap yönetimi: rol hiyerarşisini kullanılabilir yapan katman. Yöneticiler
// bayi ve müşteri oluşturur; bayiler kendi müşterilerini oluşturur
// (parent_id = bayi). Görünürlük her yerde, authz katmanının kaynaklar için
// zaten uyguladığı sahiplik kurallarını yeniden kullanır.

// checkAccountPassword applies the owner's password rule to a panel
// account's new password (create, change, reset or invitation link, team
// member, admin CLI): 8 characters to 1024 bytes, an uppercase and a
// lowercase letter and a special character. A sign-in or a "current
// password" is never checked against it.
// checkAccountPassword, panel hesabinin yeni parolasina kurali uygular.
func checkAccountPassword(password string) *passwordpolicy.Error {
	return passwordpolicy.CheckField(password, "account")
}

type userResponse struct {
	ID            int    `json:"id"`
	Username      string `json:"username"`
	Email         string `json:"email"`
	Role          string `json:"role"`
	Status        string `json:"status"`
	ParentID      *int   `json:"parent_id,omitempty"`
	ParentName    string `json:"parent_name,omitempty"`
	AccountType   string `json:"account_type,omitempty"` // "additional_user" for a person added to a customer's account
	Subscriptions int    `json:"subscriptions"`
	Domains       int    `json:"domains"`
	CreatedAt     string `json:"created_at"`
	// Invitation: invited, not signed in yet (alpha.114); absent otherwise.
	Invitation *accountInvitationState `json:"invitation,omitempty"`
	// Rights: where a reseller's or a customer's rights come from (D-042 P3);
	// absent for the administrator and additional users, or when unreadable.
	Rights *accountRightsSummary `json:"rights,omitempty"`
}

// accountRightsSummary is the Accounts list's small rights field: state is
// "unlimited", "plan" (plan_name set) or "custom"; a customer whose
// subscriptions differ reads "mixed".
type accountRightsSummary struct {
	State    string `json:"state"`
	PlanName string `json:"plan_name,omitempty"`
}

// accountRightsSummaryFor reads one listed account's rights state.
func accountRightsSummaryFor(ctx context.Context, q sqlQueryer, u userResponse) (*accountRightsSummary, error) {
	if u.AccountType != "" && u.AccountType != "account" {
		return nil, nil
	}
	switch u.Role {
	case roleReseller:
		state, err := resellerRightsState(ctx, q, u.ID)
		if err != nil {
			return nil, err
		}
		return &accountRightsSummary{State: state.State, PlanName: state.PlanName}, nil
	case roleCustomer:
		ids, err := accountSubscriptionIDs(ctx, q, u.ID, false)
		if err != nil {
			return nil, err
		}
		// No subscription yet: Unlimited (P3, K4).
		summary := &accountRightsSummary{State: rightsStateUnlimited}
		for i, id := range ids {
			state, err := subscriptionRightsState(ctx, q, id)
			if err != nil {
				return nil, err
			}
			next := accountRightsSummary{State: state.State, PlanName: state.PlanName}
			if i > 0 && next != *summary {
				return &accountRightsSummary{State: "mixed"}, nil
			}
			*summary = next
		}
		return summary, nil
	}
	return nil, nil
}

// requireManager rejects callers that are not admin or reseller.
// requireManager, admin ya da bayi olmayan çağıranları reddeder.
func (p *Panel) requireManager(w http.ResponseWriter, r *http.Request) *Caller {
	c := currentCaller(r)
	if c == nil || (c.Role != roleAdmin && c.Role != roleReseller) {
		writeClientError(w, http.StatusForbidden, "administrator or reseller access required")
		return nil
	}
	return c
}

// canManageUser reports whether the caller may act on the target account.
// Admin-role targets are never manageable through this API: the panel's
// single administrator is managed via the CLI only.
// canManageUser, çağıranın hedef hesap üzerinde işlem yapıp yapamayacağını
// bildirir. Admin rollü hedefler bu API üzerinden asla yönetilemez: panelin
// tek yöneticisi yalnızca CLI ile yönetilir.
func canManageUser(c *Caller, target *core.User) bool {
	if target.Role == roleAdmin {
		return false
	}
	if c.Role == roleAdmin {
		return true
	}
	return target.ParentID != nil && *target.ParentID == c.ID
}

// handleSubscriptions lists subscriptions visible to a full account, with
// their owner — used by the import wizard and subscription pickers.
// handleSubscriptions, çağıranın görebildiği abonelikleri sahipleriyle
// listeler — içe aktarım sihirbazı ve gelecekteki abonelik seçicileri için.
func (p *Panel) handleSubscriptions(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodGet {
		rejectRouteMethod(w, []string{http.MethodGet})
		return
	}
	c := currentCaller(r)
	if c == nil || (!c.hasAccountRole(roleAdmin) &&
		!c.hasAccountRole(roleReseller) && !c.hasAccountRole(roleCustomer)) {
		writeClientError(w, http.StatusForbidden, "account access required")
		return
	}

	query := `
		SELECT s.id, s.name, u.username
		FROM subscriptions s JOIN users u ON s.owner_id = u.id`
	args := []any{}
	switch {
	case c.hasAccountRole(roleAdmin):
	case c.hasAccountRole(roleReseller):
		// Own subscriptions plus those of the reseller's customers.
		// Kendi abonelikleri artı bayinin müşterilerinin abonelikleri.
		query += ` WHERE s.owner_id = ? OR s.owner_id IN (SELECT id FROM users WHERE parent_id = ?)`
		args = append(args, c.ID, c.ID)
	case c.hasAccountRole(roleCustomer):
		query += ` WHERE s.owner_id = ?`
		args = append(args, c.ID)
	}
	query += ` ORDER BY u.username, s.name`

	rows, err := p.db.GetDB().QueryContext(r.Context(), query, args...)
	if err != nil {
		writeServerError(w, err)
		return
	}
	defer rows.Close()

	type sub struct {
		ID    int                `json:"id"`
		Name  string             `json:"name"`
		Owner string             `json:"owner"`
		Usage *subscriptionUsage `json:"usage,omitempty"`
	}
	subs := []sub{}
	for rows.Next() {
		var s sub
		if rows.Scan(&s.ID, &s.Name, &s.Owner) == nil {
			subs = append(subs, s)
		}
	}
	// Attach the real usage picture per subscription (measured disk + counts
	// vs the plan limits). The list is short (a customer has one or a few),
	// and the numbers are cached reads — no probing.
	// Her aboneliğe gerçek kullanım tablosunu ekle (ölçülen disk + sayılar vs
	// plan limitleri). Liste kısadır ve sayılar önbellekli okumadır.
	for i := range subs {
		if u, err := p.subscriptionUsageFor(r.Context(), subs[i].ID); err == nil {
			subs[i].Usage = u
		}
	}
	json.NewEncoder(w).Encode(map[string]any{"subscriptions": subs})
}

func (p *Panel) handleUsers(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	c := p.requireManager(w, r)
	if c == nil {
		return
	}

	switch r.Method {
	case http.MethodGet:
		p.handleListUsers(w, r, c)
	case http.MethodPost:
		p.handleCreateUser(w, r, c)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// handleUserByID routes /api/v1/users/{id}[/impersonate].
// handleUserByID, /api/v1/users/{id}[/impersonate] yönlendirmesini yapar.
func (p *Panel) handleUserByID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	c := p.requireManager(w, r)
	if c == nil {
		return
	}

	rest := strings.TrimPrefix(r.URL.Path, "/api/v1/users/")
	idStr, action, _ := strings.Cut(rest, "/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		writeClientError(w, http.StatusBadRequest, "invalid user id")
		return
	}

	target, err := p.users.GetByID(r.Context(), id)
	if err != nil || !canManageUser(c, target) {
		// Same 404 for "missing" and "not yours" — no probing.
		// "Yok" ile "senin değil" aynı 404 — yoklamaya izin yok.
		writeClientError(w, http.StatusNotFound, "user not found")
		return
	}

	switch {
	case action == "impersonate" && r.Method == http.MethodPost:
		p.handleImpersonate(w, r, c, target)
	case action == "plan":
		p.handleAssignPlan(w, r, c, target)
	case action == "suspension":
		p.handleUserSuspension(w, r, c, target)
	case action == "pool":
		p.handleResellerPool(w, r, c, target.ID, target.Role, target.Username)
	case action == "rights" || action == "rights/preview":
		// alpha.117 (D-042): a reseller's rights state; a customer's list.
		p.handleResellerRights(w, r, c, target, action == "rights/preview")
	case action == "username" && r.Method == http.MethodPut:
		// 19 December 2026: the account's user name (account_username_handler.go).
		p.handleRenameManagedUser(w, r, target)
	case action == "" && r.Method == http.MethodPut:
		p.handleUpdateUser(w, r, target)
	case action == "" && r.Method == http.MethodDelete:
		p.handleDeleteUser(w, r, target)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (p *Panel) handleListUsers(w http.ResponseWriter, r *http.Request, c *Caller) {
	// One query with parent name and resource counts; filtered by the same
	// visibility rule as everything else.
	// Üst kullanıcı adı ve kaynak sayılarıyla tek sorgu; diğer her şeyle aynı
	// görünürlük kuralıyla süzülür.
	query := `
		SELECT u.id, u.username, u.email, u.role, COALESCE(u.status,'active'),
		       u.parent_id, COALESCE(pu.username,''), COALESCE(NULLIF(u.account_type,''),'account'),
		       (SELECT COUNT(*) FROM subscriptions s WHERE s.owner_id = u.id),
		       (SELECT COUNT(*) FROM domains d JOIN subscriptions s2 ON d.subscription_id = s2.id WHERE s2.owner_id = u.id),
		       COALESCE(u.created_at,'')
		FROM users u
		LEFT JOIN users pu ON u.parent_id = pu.id`
	args := []any{}
	if c.Role != roleAdmin {
		query += ` WHERE u.parent_id = ?`
		args = append(args, c.ID)
	}
	query += ` ORDER BY u.created_at DESC`

	rows, err := p.db.GetDB().QueryContext(r.Context(), query, args...)
	if err != nil {
		writeServerError(w, err)
		return
	}
	defer rows.Close()

	users := make([]userResponse, 0)
	for rows.Next() {
		var u userResponse
		var parentID *int
		if err := rows.Scan(&u.ID, &u.Username, &u.Email, &u.Role, &u.Status,
			&parentID, &u.ParentName, &u.AccountType, &u.Subscriptions, &u.Domains, &u.CreatedAt); err != nil {
			continue
		}
		u.ParentID = parentID
		users = append(users, u)
	}
	ids := make([]int, 0, len(users))
	for _, u := range users {
		ids = append(ids, u.ID)
	}
	invited, err := p.invitedAccounts(r.Context(), ids)
	if err != nil {
		writeServerError(w, err)
		return
	}
	for i := range users {
		users[i].Invitation = invited[users[i].ID]
		// A rights state that cannot be read is left out (unknown), never
		// shown as Unlimited.
		if summary, err := accountRightsSummaryFor(r.Context(), p.db.GetDB(), users[i]); err == nil {
			users[i].Rights = summary
		}
	}
	json.NewEncoder(w).Encode(map[string]any{"users": users})
}

func (p *Panel) handleCreateUser(w http.ResponseWriter, r *http.Request, c *Caller) {
	var req struct {
		Username string `json:"username"`
		Email    string `json:"email"`
		Password string `json:"password"`
		Role     string `json:"role"`
		PlanID   int    `json:"plan_id,omitempty"`
		// Pool: a new reseller's allowance, set by the administrator (alpha.114).
		Pool *resellerPool `json:"pool,omitempty"`
		// Rights (alpha.117, D-042 6.1): Unlimited, a plan or Custom. Absent:
		// Unlimited (or the plan of plan_id), and the answer names the state.
		Rights *accountRightsChoice `json:"rights,omitempty"`
		// Invite: no password; the person chooses theirs by a link (P6).
		Invite bool   `json:"invite,omitempty"`
		Lang   string `json:"lang,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeClientError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if !invitationPassword(w, req.Invite, &req.Password) {
		return
	}

	// Role rules: admins create resellers or customers; resellers create
	// customers only (scope narrows going down, never widens — ROLES.md).
	// Rol kuralları: yöneticiler bayi ya da müşteri oluşturur; bayiler yalnız
	// müşteri oluşturur (kapsam aşağı indikçe daralır — ROLES.md).
	switch {
	case c.Role == roleAdmin && (req.Role == roleReseller || req.Role == roleCustomer):
	case c.Role == roleReseller && req.Role == roleCustomer:
	default:
		writeClientError(w, http.StatusBadRequest, "role not allowed for your account")
		return
	}

	if err := auth.ValidateUsername(req.Username); err != nil {
		writeUsernameError(w, err)
		return
	}
	// An invited account's password is the unusable one made above; the
	// person chooses theirs by the link, where the rule applies.
	if !req.Invite {
		if refusal := checkAccountPassword(req.Password); refusal != nil {
			writePasswordRefusal(w, refusal)
			return
		}
	}
	if !strings.Contains(req.Email, "@") {
		writeClientError(w, http.StatusBadRequest, "valid email required")
		return
	}
	planned, ok := p.precheckNewAccount(w, r, c, req.Role, req.PlanID, req.Pool, req.Rights)
	if !ok {
		return
	}

	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		writeServerError(w, err)
		return
	}

	parent := c.ID
	user := &core.User{
		Username:     req.Username,
		PasswordHash: hash,
		Email:        req.Email,
		Role:         req.Role,
		ParentID:     &parent,
	}
	if err := p.users.Create(r.Context(), user); err != nil {
		// UNIQUE violations are the caller's mistake, not a server fault.
		// UNIQUE ihlalleri sunucu hatası değil, çağıranın hatasıdır.
		if strings.Contains(err.Error(), "UNIQUE") {
			writeClientError(w, http.StatusConflict, "username or email already exists")
			return
		}
		writeServerError(w, err)
		return
	}

	// The account's rights in the same step: a customer's first subscription
	// (Unlimited, from a plan, or Custom), a reseller's state and pool.
	// Aynı adımda hesabın hakları: müşterinin ilk aboneliği, bayinin durumu.
	if !p.finishNewAccount(w, r, user, planned) {
		return
	}

	log.Printf("[audit] user %d (%s) created user %d (%s, role=%s)", c.ID, c.Role, user.ID, user.Username, user.Role)
	p.auditDetailed(r, "user.create:"+user.Username+"/"+user.Role, "user", user.ID, map[string]any{"rights": planned.State})
	response := map[string]any{"success": true, "id": user.ID, "rights": planned.State}
	if req.Invite {
		response["invitation"] = p.issueInvitation(r, c.ID, user.ID, req.Lang, true)
	}
	json.NewEncoder(w).Encode(response)
}

func (p *Panel) handleUpdateUser(w http.ResponseWriter, r *http.Request, target *core.User) {
	var req struct {
		Email    *string `json:"email,omitempty"`
		Password *string `json:"password,omitempty"`
		Status   *string `json:"status,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeClientError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Email != nil {
		if !strings.Contains(*req.Email, "@") {
			writeClientError(w, http.StatusBadRequest, "valid email required")
			return
		}
		target.Email = *req.Email
	}
	if req.Password != nil {
		if refusal := checkAccountPassword(*req.Password); refusal != nil {
			writePasswordRefusal(w, refusal)
			return
		}
		hash, err := auth.HashPassword(*req.Password)
		if err != nil {
			writeServerError(w, err)
			return
		}
		target.PasswordHash = hash
	}
	if req.Status != nil {
		if *req.Status != "active" && *req.Status != "suspended" {
			writeClientError(w, http.StatusBadRequest, "status must be active or suspended")
			return
		}
		target.Status = *req.Status
	}

	revokeSessions := req.Password != nil || (req.Status != nil && *req.Status == "suspended")
	var err error
	if revokeSessions {
		err = p.users.UpdateAndRevokeSessions(r.Context(), target)
	} else {
		err = p.users.Update(r.Context(), target)
	}
	if err != nil {
		writeServerError(w, err)
		return
	}
	if revokeSessions {
		revokePendingLogins(target.ID)
	}
	// The database tool's windows are checked again at once (design C.5):
	// a revoked sign-in or a suspended account ends them with its page.
	p.dbManager.endWhere(dbmFilter{All: true}, dbmRecheck)
	// Suspend/resume and password resets by an operator are on the record
	// (alpha.114; a reseller acts on its own customers only — canManageUser).
	// Askıya alma/sürdürme ve operatörün parola sıfırlaması kayda geçer.
	if req.Status != nil {
		action := "user.resume:"
		if *req.Status == "suspended" {
			action = "user.suspend:"
		}
		p.audit(r, action+target.Username, "user", target.ID)
	}
	if req.Password != nil {
		p.audit(r, "user.password_reset:"+target.Username, "user", target.ID)
	}

	// Password resets and suspensions take effect immediately: the transaction
	// above has already removed the target's sessions.
	// Askıya alma anında etkilidir: hedefin oturumlarını öldür.
	json.NewEncoder(w).Encode(map[string]bool{"success": true})
}

func (p *Panel) handleDeleteUser(w http.ResponseWriter, r *http.Request, target *core.User) {
	// alpha.127: one real step - the account is checked for what it still
	// owns and removed in one transaction (operation_steps.go).
	reportOperationPlan(r.Context(), "delete")
	reportOperationStep(r.Context(), "delete")
	dependencies, deleted, err := p.deleteUserWhenEmpty(r.Context(), target.ID)
	if deleted {
		p.dbManager.endWhere(dbmFilter{Account: target.ID}, dbmRecheck)
	}
	if err != nil {
		writeServerError(w, err)
		return
	}
	if dependencies.ChildAccounts > 0 {
		writeClientError(w, http.StatusConflict, "this account still has sub-accounts; delete or move them first")
		return
	}
	if resources := dependencies.liveResourceNames(); len(resources) > 0 {
		writeClientError(w, http.StatusConflict,
			"this account still owns live resources ("+strings.Join(resources, ", ")+"); delete them through their management screens first")
		return
	}
	if !deleted {
		writeServerError(w, errors.New("account deletion did not remove the target user"))
		return
	}

	log.Printf("[audit] deleted user %d (%s, role=%s)", target.ID, target.Username, target.Role)
	p.audit(r, "user.delete:"+target.Username, "user", target.ID)
	if err := json.NewEncoder(w).Encode(map[string]bool{"success": true}); err != nil {
		log.Printf("encode delete-user response: %v", err)
	}
}

// accountDeletionDependencies lists state whose lifecycle cannot safely be
// completed by an SQLite foreign-key cascade. Empty subscription and
// entitlement rows are metadata and may cascade; the resources below have
// operating-system, database-engine, DNS or VPN counterparts which must be
// removed through their own handlers first.
type accountDeletionDependencies struct {
	ChildAccounts    int
	Domains          int
	FTPAccounts      int
	DatabaseUsers    int
	ManagedDatabases int
	LegacyDatabases  int
	VPNPeers         int
}

func (d accountDeletionDependencies) liveResourceNames() []string {
	resources := make([]string, 0, 6)
	if d.Domains > 0 {
		resources = append(resources, "domains")
	}
	if d.FTPAccounts > 0 {
		resources = append(resources, "FTP accounts")
	}
	if d.DatabaseUsers > 0 {
		resources = append(resources, "database users")
	}
	if d.ManagedDatabases > 0 || d.LegacyDatabases > 0 {
		resources = append(resources, "databases")
	}
	if d.VPNPeers > 0 {
		resources = append(resources, "VPN peers")
	}
	return resources
}

// deleteUserWhenEmpty holds an SQLite write reservation while it proves that
// the account owns no live resources and deletes it. BEGIN IMMEDIATE is
// deliberate: a concurrent resource create cannot slip between the proof and
// the cascading user delete. Sessions are removed by their foreign key.
func (p *Panel) deleteUserWhenEmpty(ctx context.Context, userID int) (
	accountDeletionDependencies,
	bool,
	error,
) {
	var dependencies accountDeletionDependencies
	connection, err := p.db.GetDB().Conn(ctx)
	if err != nil {
		return dependencies, false, fmt.Errorf("reserve account deletion connection: %w", err)
	}
	defer connection.Close()

	if _, err := connection.ExecContext(ctx, `BEGIN IMMEDIATE`); err != nil {
		return dependencies, false, fmt.Errorf("begin account deletion transaction: %w", err)
	}
	transactionOpen := true
	defer func() {
		if transactionOpen {
			_, _ = connection.ExecContext(context.Background(), `ROLLBACK`)
		}
	}()

	err = connection.QueryRowContext(ctx, `
		SELECT
			(SELECT COUNT(*) FROM users WHERE parent_id = ?),
			(SELECT COUNT(*) FROM domains d
			 JOIN subscriptions s ON s.id = d.subscription_id
			 WHERE s.owner_id = ?),
			(SELECT COUNT(*) FROM ftp_accounts f
			 JOIN subscriptions s ON s.id = f.subscription_id
			 WHERE s.owner_id = ?),
			(SELECT COUNT(*) FROM database_users du
			 JOIN subscriptions s ON s.id = du.subscription_id
			 WHERE s.owner_id = ?),
			(SELECT COUNT(*) FROM databases_v2 d
			 JOIN subscriptions s ON s.id = d.subscription_id
			 WHERE s.owner_id = ?),
			(SELECT COUNT(*) FROM databases d
			 JOIN subscriptions s ON s.id = d.subscription_id
			 WHERE s.owner_id = ?),
			(SELECT COUNT(*) FROM vpn_peers vp
			 JOIN subscriptions s ON s.id = vp.subscription_id
			 WHERE s.owner_id = ?)
	`, userID, userID, userID, userID, userID, userID, userID).Scan(
		&dependencies.ChildAccounts,
		&dependencies.Domains,
		&dependencies.FTPAccounts,
		&dependencies.DatabaseUsers,
		&dependencies.ManagedDatabases,
		&dependencies.LegacyDatabases,
		&dependencies.VPNPeers,
	)
	if err != nil {
		return dependencies, false, fmt.Errorf("inspect account deletion dependencies: %w", err)
	}

	if dependencies.ChildAccounts > 0 || len(dependencies.liveResourceNames()) > 0 {
		if _, err := connection.ExecContext(ctx, `ROLLBACK`); err != nil {
			return dependencies, false, fmt.Errorf("release blocked account deletion: %w", err)
		}
		transactionOpen = false
		return dependencies, false, nil
	}

	result, err := connection.ExecContext(ctx, `DELETE FROM users WHERE id = ?`, userID)
	if err != nil {
		return dependencies, false, fmt.Errorf("delete empty account: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return dependencies, false, fmt.Errorf("verify account deletion: %w", err)
	}
	if affected != 1 {
		return dependencies, false, sql.ErrNoRows
	}
	if _, err := connection.ExecContext(ctx, `COMMIT`); err != nil {
		return dependencies, false, fmt.Errorf("commit account deletion: %w", err)
	}
	transactionOpen = false
	return dependencies, true, nil
}

// handleImpersonate switches the session to the target account while
// keeping the original session in a second HttpOnly cookie so the operator
// can come back. Plesk's "log in as customer" — the support killer-feature.
// handleImpersonate, oturumu hedef hesaba geçirir; asıl oturumu ikinci bir
// HttpOnly çerezde tutar ki operatör geri dönebilsin. Plesk'in "müşteri
// olarak giriş"i — destek için kilit özellik.
func (p *Panel) handleImpersonate(w http.ResponseWriter, r *http.Request, c *Caller, target *core.User) {
	// A session from before the sign-in proof's first start, carried (the
	// rule's carry branch let it through), cannot be given a proof: refused
	// before anything is created (no session, no cookie, no audit row of a
	// "Log in as"); the carried session's own use is recorded as for any
	// request it makes (requireAuth). One sign-in ends it (signin_proof.go).
	if refuseCarriedSigninProof(w, r) {
		return
	}
	if target.Status == "suspended" {
		writeClientError(w, http.StatusConflict, "account is suspended")
		return
	}
	// One step at a time: from inside "Log in as", return to your own
	// account before opening another one.
	// Adım adım: "Farklı giriş yap" içindeyken başka hesaba geçmeden önce
	// kendi hesabınıza dönün.
	if c.ImpersonatorID > 0 {
		writeClientError(w, http.StatusConflict, "you are already browsing as another account; return to your own account first")
		return
	}

	// The session records its operator (migration 48): the audit trail names
	// the real person for every action inside it, and the session ends when
	// the operator may no longer manage this account.
	// Oturum operatörünü kaydeder: denetim izi içindeki her eylemde gerçek
	// kişiyi adlandırır.
	token, err := p.sessions.CreateImpersonation(r.Context(), target.ID, c.ID)
	if err != nil {
		writeServerError(w, err)
		return
	}
	p.describeNewSession(r, token)
	p.writeAuditRow(r, c.ID, target.ID, "impersonate.start:"+target.Username, "user", target.ID, nil)

	// Preserve the operator's own session for the way back.
	// Operatörün kendi oturumunu dönüş yolu için sakla.
	if orig := currentSessionToken(r); orig != "" {
		p.setImpersonatorCookie(w, orig)
		// The operator's open database tools (their sessions and the
		// tools' sign-ins the door keeps) end here (slice B1).
		p.endDBToolsForSession(orig, dbToolsReasonEndedLogInAs)
		p.dbManager.endWhere(dbmFilter{SessionHash: dbToolsHash(orig)}, dbmCodeLogInAs)
	}
	// A browser-session cookie (no expiry); the new session's proof only for
	// a request that carried its own session's proof.
	p.issueSessionCookieToSignedIn(w, r, token, time.Time{})
	p.expirePlainSigninCookiesSent(w, r)

	log.Printf("[audit] user %d (%s) impersonated user %d (%s)", c.ID, c.Role, target.ID, target.Username)
	json.NewEncoder(w).Encode(map[string]any{"success": true, "username": target.Username, "role": target.Role})
}

// handleUnimpersonate restores the operator's original session.
// handleUnimpersonate, operatörün asıl oturumunu geri yükler.
func (p *Panel) handleUnimpersonate(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodPost {
		writeClientError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	impValue, err := p.impersonatorCookieValue(r)
	if errors.Is(err, errSigninCookieDuplicate) {
		p.refuseDuplicateSigninCookies(w)
		return
	}
	if err != nil {
		writeClientError(w, http.StatusBadRequest, "not impersonating")
		return
	}
	curValue := currentSessionToken(r)
	if curValue == "" {
		p.clearSessionCookie(w)
		p.clearImpersonatorCookie(w)
		writeClientError(w, http.StatusUnauthorized, "impersonated session missing; sign in again")
		return
	}
	// Only a "Log in as" session has a way back. A return cookie beside any
	// other session (left by a sign-out, a sign-in after it, or a duplicated
	// cookie) leads nowhere: it is removed and the current session is kept.
	// Yalnız "Farklı giriş yap" oturumunun dönüş yolu vardır; başka bir
	// oturumun yanındaki dönüş çerezi silinir, mevcut oturum korunur.
	c := currentCaller(r)
	if c == nil || c.ImpersonatorID <= 0 || curValue == impValue {
		p.clearImpersonatorCookie(w)
		writeClientError(w, http.StatusBadRequest, "not impersonating")
		return
	}
	// The stored token must still be a valid session, and the way back leads
	// only to the operator who opened this session, to their own session.
	// Saklanan token hâlâ geçerli bir oturum olmalı; dönüş yolu yalnız bu
	// oturumu açan operatörün kendi oturumuna çıkar.
	original, err := p.sessions.ValidateIdentity(r.Context(), impValue)
	if err == nil && (original.UserID != c.ImpersonatorID || original.ImpersonatorID != 0) {
		err = auth.ErrSessionInvalid
	}
	if err != nil {
		if !errors.Is(err, auth.ErrSessionInvalid) {
			writeServerError(w, err)
			return
		}

		revokeCtx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 5*time.Second)
		revokeErr := p.sessions.Delete(revokeCtx, curValue)
		cancel()
		p.clearSessionCookie(w)
		p.clearImpersonatorCookie(w)
		if revokeErr != nil {
			writeServerError(w, fmt.Errorf("revoke impersonated session after original session expired: %w", revokeErr))
			return
		}
		writeClientError(w, http.StatusUnauthorized, "original session expired; sign in again")
		return
	}

	// Drop the impersonated session, restore the original.
	// Taklit oturumu bırak, aslını geri yükle.
	revokeCtx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 5*time.Second)
	revokeErr := p.sessions.Delete(revokeCtx, curValue)
	cancel()
	// What the database tools' door kept for the "Log in as" session ends
	// with it (slice B1).
	p.endDBToolsForSession(curValue, dbToolsReasonEndedReturn)
	p.dbManager.endWhere(dbmFilter{SessionHash: dbToolsHash(curValue)}, dbmCodeReturn)
	if revokeErr != nil {
		// The browser must not keep a token whose server-side revocation is
		// uncertain. Do not claim that the original session was restored.
		p.clearSessionCookie(w)
		p.clearImpersonatorCookie(w)
		writeServerError(w, fmt.Errorf("revoke impersonated session: %w", revokeErr))
		return
	}
	p.audit(r, "impersonate.stop", "user", c.ID)
	// The operator's own session back in the cookie (a browser-session
	// cookie, as before); its proof only for a request that carried the
	// "Log in as" session's proof, never for the cookies alone.
	p.issueSessionCookieToSignedIn(w, r, impValue, time.Time{})
	p.clearImpersonatorCookie(w)
	json.NewEncoder(w).Encode(map[string]bool{"success": true})
}

// handleChangeOwnPassword lets the signed-in user rotate their password
// after proving the current one.
// handleChangeOwnPassword, oturumdaki kullanıcının mevcut parolasını
// kanıtladıktan sonra parolasını değiştirmesini sağlar.
func (p *Panel) handleChangeOwnPassword(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		CurrentPassword string `json:"current_password"`
		NewPassword     string `json:"new_password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeClientError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	// Only the new password meets the rule; the current one is only proved.
	if refusal := checkAccountPassword(req.NewPassword); refusal != nil {
		writePasswordRefusal(w, refusal)
		return
	}

	userID := currentUserID(r)
	if !p.allowSensitiveAuthAttempt(r, userID, reauthAttemptAction) {
		writeClientError(w, http.StatusTooManyRequests, "too many attempts, try again later")
		return
	}
	user, err := p.users.GetByID(r.Context(), userID)
	if err != nil {
		writeServerError(w, err)
		return
	}
	ok, err := auth.VerifyPassword(req.CurrentPassword, user.PasswordHash)
	if err != nil || !ok {
		writeClientError(w, http.StatusForbidden, "current password is incorrect")
		return
	}

	hash, err := auth.HashPassword(req.NewPassword)
	if err != nil {
		writeServerError(w, err)
		return
	}
	user.PasswordHash = hash
	if err := p.users.UpdateAndRevokeSessions(r.Context(), user); err != nil {
		writeServerError(w, err)
		return
	}
	revokePendingLogins(user.ID)
	p.dbManager.endWhere(dbmFilter{Account: user.ID}, dbmRecheck)
	// The transaction revokes this request's session too. Clear the browser
	// cookies so the client immediately returns to sign-in. This browser stays a
	// known one: the person proved the old password in it and has to sign in
	// again now, also while the account is being guessed (signin_brake.go).
	p.clearSessionCookie(w)
	p.clearImpersonatorCookie(w)
	p.markKnownBrowser(w, r, user.ID, user.AuthEpoch+1)
	json.NewEncoder(w).Encode(map[string]bool{"success": true})
}
