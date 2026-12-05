package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"

	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/transport"
)

// PostgreSQL users and site accounts keep apart (R4a, 3 December 2026;
// cmd/agent/pg_role_names.go, docs/TENANT-ISOLATION.md).
//
// PostgreSQL's own access file on Debian and Ubuntu gives local socket
// connections the "peer" rule: a system account named X signs in over the
// socket as the PostgreSQL user X without a password. A site's account is
// its domain with "." and "-" as "_" (services.SiteUsername), and database
// users are <domain as a name>_<database>_user, <database>_<name> and
// s<subscription>_<name>, so a new domain can be chosen whose account is
// another customer's database user (shop-com-main.user is the account
// shop_com_main_user, the user of the database "main" of shop.com). The
// names are therefore kept apart both ways, before anything is written, here
// and again in the Agent (neither trusts the other):
//
//   - a new site whose account is the name of a PostgreSQL user on this
//     server (CelikPanel's records of this machine's PostgreSQL, or a role
//     the Agent reads on any cluster) is refused; an ordinary account reads
//     the one name rule's answer, which says nothing of other accounts; the
//     administrator reads why. When the roles cannot be read, the site is
//     refused with that reason and can be tried again;
//   - a new PostgreSQL user of this machine whose name is a system account's
//     (any account of the server, or a site's account) is refused.
//
// CelikPanel does not change PostgreSQL's access file (the owner's file,
// D-022) and renames or removes nothing that exists; existing collisions are
// listed in Problems now (pg_peer_audit.go).
//
// Site hesabı ile PostgreSQL kullanıcısı aynı adı taşıyamaz: iki yönde de,
// hiçbir şey yazılmadan reddedilir; müşteri başka hesaplar hakkında bir şey
// öğrenmez.

// pgNamesInCreation (review S3) is the register of names being made right
// now by this panel process: the ACCOUNT names of new sites and the names of
// new PostgreSQL users of this machine that the panel makes alone (the
// account-level users, database_v2_handlers.go). The Agent keeps its own
// paths apart under one lock (cmd/agent/pg_role_names.go), but an
// account-level user is checked and made by the panel, outside that lock:
// without the register, a site's role check could pass before the user
// exists while the user's account check passes before the site's account
// exists, and both would then be made.
//
// Each side puts its name in before its check and takes it out when the
// creation has ended (made or failed, on every return), and is refused while
// the OTHER side holds the same name; that refusal says "try again in a
// moment" (the name may free itself), never "taken". The same name twice on
// one side is counted, not refused: the ordinary checks answer that. The
// mutex guards the register only; it is never held across an Agent call, a
// statement or a request. One panel process serves every request, so one
// register in memory is the whole of it; nothing is written.
//
// Yapılmakta olan adlar kaydı: yeni sitenin hesap adı ve panelin tek başına
// yaptığı yeni PostgreSQL kullanıcısının adı, denetimden önce girer ve iş
// bitince (başarılı ya da başarısız) çıkar; öbür tarafta aynı ad varken
// "biraz sonra yeniden deneyin" yanıtı verilir.
var pgNamesInCreation = struct {
	sync.Mutex
	sites map[string]int
	users map[string]int
}{sites: map[string]int{}, users: map[string]int{}}

// beginPGNameCreation puts name in own unless other holds it; release takes
// it out once, whatever number of times it is called.
func beginPGNameCreation(own, other map[string]int, name string) (release func(), free bool) {
	pgNamesInCreation.Lock()
	defer pgNamesInCreation.Unlock()
	if other[name] > 0 {
		return func() {}, false
	}
	own[name]++
	var once sync.Once
	return func() {
		once.Do(func() {
			pgNamesInCreation.Lock()
			defer pgNamesInCreation.Unlock()
			if own[name]--; own[name] <= 0 {
				delete(own, name)
			}
		})
	}, true
}

// beginNewSiteAccount: a new site's account name, before its checks; refused
// (free false) while a new PostgreSQL user of that name is being made.
func beginNewSiteAccount(account string) (release func(), free bool) {
	return beginPGNameCreation(pgNamesInCreation.sites, pgNamesInCreation.users, account)
}

// beginNewPGUserName: a new PostgreSQL user of this machine made by the
// panel alone, before pgUserNameIsAccount; refused (free false) while a new
// site whose account has that name is being made.
func beginNewPGUserName(user string) (release func(), free bool) {
	return beginPGNameCreation(pgNamesInCreation.users, pgNamesInCreation.sites, user)
}

// holdNewSiteAccount is the site side for a domain add or an import: the
// account of domain is put in the register, or the person reads "try again
// in a moment" (written here; ok false). The caller releases it when the
// site's creation has ended, and defers the release for every other return.
func holdNewSiteAccount(w http.ResponseWriter, caller *Caller, domain string) (release func(), ok bool) {
	account := services.SiteUsername(domain)
	release, free := beginNewSiteAccount(account)
	if !free {
		log.Printf("one name rule: %s: a PostgreSQL user named %s is being made at this moment; the site was not added (try again)", domain, account)
		writeHostnameClaimRefusal(w, caller, &hostnameClaimRefusal{Reason: hostnameClaimDatabaseNameBusy, Name: domain, Other: account})
		return release, false
	}
	return release, true
}

// pgServerIsThisMachine: serverID is a PostgreSQL engine of this machine.
func (p *Panel) pgServerIsThisMachine(ctx context.Context, serverID int) (bool, error) {
	var engine, host string
	err := p.db.GetDB().QueryRowContext(ctx, `SELECT t.name, COALESCE(ds.host, '') FROM database_servers ds
		JOIN database_server_types t ON t.id = ds.type_id WHERE ds.id = ?`, serverID).Scan(&engine, &host)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return engine == "postgresql" && databaseEngineIsOnThisMachine(host), nil
}

// holdNewPGUserName is the user side for the account-level handlers: user
// is put in the register when serverID is a PostgreSQL of this machine, or
// the person reads "try again in a moment" (written here; ok false). The
// caller releases it when driver.CreateUser has returned, and defers the
// release for every other return.
func (p *Panel) holdNewPGUserName(w http.ResponseWriter, r *http.Request, serverID int, user string) (release func(), ok bool) {
	release = func() {}
	if user == "" {
		return release, true
	}
	local, err := p.pgServerIsThisMachine(r.Context(), serverID)
	if err != nil {
		writeServerError(w, err)
		return release, false
	}
	if !local {
		return release, true
	}
	release, free := beginNewPGUserName(user)
	if !free {
		log.Printf("database users: %s: a site whose system account has that name is being added at this moment; the user was not made (try again)", user)
		writeDatabaseUserNameBusy(w, r, user)
		return release, false
	}
	return release, true
}

// claimDatabaseRoles asks the Agent which names are PostgreSQL roles on
// this server (a seam: tests never ask a real Agent).
var claimDatabaseRoles = func(p *Panel, ctx context.Context, names []string) (transport.PostgreSQLRoleNamesResponse, error) {
	var resp transport.PostgreSQLRoleNamesResponse
	err := p.callAgentContext(ctx, "Agent.PostgreSQLRoleNamesV1", &transport.PostgreSQLRoleNamesRequest{Names: names}, &resp)
	return resp, err
}

// localPGRecordedUsers: every database user CelikPanel records on a
// PostgreSQL of this machine, by name, with the subscriptions recording it.
func (p *Panel) localPGRecordedUsers(ctx context.Context) (map[string][]int, error) {
	rows, err := p.db.GetDB().QueryContext(ctx, `
		SELECT u.username, COALESCE(u.subscription_id, ds.subscription_id, 0), COALESCE(ds.host, '')
		FROM database_users u
		JOIN database_servers ds ON ds.id = u.server_id
		JOIN database_server_types t ON t.id = ds.type_id
		WHERE t.name = 'postgresql'`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	users := map[string][]int{}
	for rows.Next() {
		var name, host string
		var subscription int
		if err := rows.Scan(&name, &subscription, &host); err != nil {
			return nil, err
		}
		if databaseEngineIsOnThisMachine(host) {
			users[name] = append(users[name], subscription)
		}
	}
	return users, rows.Err()
}

// localPGRecordedUserHolder says, for the administrator's refusal, where a
// recorded PostgreSQL user of this machine named user is ("PostgreSQL, port
// N") and the domain it belongs to (the domain of a database it may use; ""
// for a user of no domain's database).
func (p *Panel) localPGRecordedUserHolder(ctx context.Context, user string) (where, domain string, err error) {
	rows, err := p.db.GetDB().QueryContext(ctx, `
		SELECT u.id, COALESCE(ds.host, ''), COALESCE(ds.port, 0)
		FROM database_users u
		JOIN database_servers ds ON ds.id = u.server_id
		JOIN database_server_types t ON t.id = ds.type_id
		WHERE t.name = 'postgresql' AND u.username = ? ORDER BY u.id`, user)
	if err != nil {
		return "", "", err
	}
	var ids []int
	for rows.Next() {
		var id, port int
		var host string
		if err := rows.Scan(&id, &host, &port); err != nil {
			rows.Close()
			return "", "", err
		}
		if databaseEngineIsOnThisMachine(host) {
			ids = append(ids, id)
			if where == "" {
				where = "PostgreSQL"
				if port > 0 {
					where += ", port " + strconv.Itoa(port)
				}
			}
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return "", "", err
	}
	for _, id := range ids {
		err := p.db.GetDB().QueryRowContext(ctx, `
			SELECT d.name FROM database_user_grants g
			JOIN databases_v2 db ON db.id = g.database_id
			JOIN domains d ON d.id = db.domain_id
			WHERE g.user_id = ? ORDER BY db.id LIMIT 1`, id).Scan(&domain)
		if err == nil {
			break
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return "", "", err
		}
	}
	return where, domain, nil
}

// siteAccountDatabaseRoleClaim refuses a new site whose account would be a
// PostgreSQL user's name on this server, or whose name cannot be checked.
func (p *Panel) siteAccountDatabaseRoleClaim(ctx context.Context, name, account string) (*hostnameClaimRefusal, error) {
	recorded, err := p.localPGRecordedUsers(ctx)
	if err != nil {
		return nil, err
	}
	if len(recorded[account]) > 0 {
		where, domain, err := p.localPGRecordedUserHolder(ctx, account)
		if err != nil {
			return nil, err
		}
		return &hostnameClaimRefusal{Reason: hostnameClaimDatabaseRole, Name: name, Other: account, Holder: where, OwnerDomain: domain}, nil
	}
	read, err := claimDatabaseRoles(p, ctx, []string{account})
	unread := func(why string) *hostnameClaimRefusal {
		log.Printf("one name rule: %s: the PostgreSQL users could not be read to check the account %s: %s", name, account, why)
		return &hostnameClaimRefusal{Reason: hostnameClaimDatabaseRolesUnread, Name: name, Other: account, Holder: why}
	}
	switch {
	case err != nil:
		return unread("CelikPanel's Agent did not answer"), nil
	case read.Error != "":
		return unread(read.Error), nil
	}
	for _, hit := range read.Found {
		if hit.Name == account {
			return &hostnameClaimRefusal{Reason: hostnameClaimDatabaseRole, Name: name, Other: account, Holder: hit.Cluster}, nil
		}
	}
	if len(read.Unread) > 0 {
		var lines []string
		for _, u := range read.Unread {
			lines = append(lines, u.Cluster+": "+u.Reason)
		}
		return unread(strings.Join(lines, "; ")), nil
	}
	return nil, nil
}

// siteAccountRoleRefusal turns the Agent's refusal of a new site (its own
// check, after the Panel's) into the one name rule's answer.
func siteAccountRoleRefusal(err error, domain string) (*hostnameClaimRefusal, bool) {
	var refused *services.SiteAccountRoleError
	if !errors.As(err, &refused) {
		return nil, false
	}
	refusal := &hostnameClaimRefusal{Reason: hostnameClaimDatabaseRole, Name: domain, Other: services.SiteUsername(domain), Holder: refused.Detail}
	switch {
	case refused.Kept:
		refusal.Reason, refusal.Holder = hostnameClaimAccountKept, ""
	case refused.Unread:
		refusal.Reason = hostnameClaimDatabaseRolesUnread
	}
	return refusal, true
}

// siteAccountNames: the system account of every site CelikPanel records.
func (p *Panel) siteAccountNames(ctx context.Context) (map[string]bool, error) {
	rows, err := p.db.GetDB().QueryContext(ctx, `SELECT d.name FROM domains d JOIN sites s ON s.domain_id = d.id WHERE s.project_type <> 'dnsonly'`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	accounts := map[string]bool{}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		accounts[services.SiteUsername(strings.ToLower(name))] = true
	}
	return accounts, rows.Err()
}

// pgUserNameIsAccount: user would be a PostgreSQL user of this machine
// (serverID is such an engine) whose name is a system account's or a site's
// account.
func (p *Panel) pgUserNameIsAccount(ctx context.Context, serverID int, user string) (bool, error) {
	if user == "" {
		return false, nil
	}
	if local, err := p.pgServerIsThisMachine(ctx, serverID); err != nil || !local {
		return false, err
	}
	if claimSystemAccountExists(user) {
		return true, nil
	}
	accounts, err := p.siteAccountNames(ctx)
	if err != nil {
		return false, err
	}
	return accounts[user], nil
}

// errCodeDatabaseUserNameReserved: a new database user's name is a system
// account's name on this server; nothing was changed.
const errCodeDatabaseUserNameReserved = "DATABASE_USER_NAME_RESERVED"

// writeDatabaseUserNameReserved is that refusal. An ordinary account reads
// only that the name cannot be used; the administrator reads why.
func writeDatabaseUserNameReserved(w http.ResponseWriter, r *http.Request, name string) {
	body := apiErrorBody{Code: errCodeDatabaseUserNameReserved, Vars: map[string]string{"name": name},
		Error: "The name " + name + " cannot be used for a database user on this server. Choose another name; nothing was changed."}
	if caller := currentCaller(r); caller != nil && caller.hasAccountRole(roleAdmin) {
		body.Reason = "system_account"
		body.Error = name + " is also the name of a system account on this server (a site's account or the system's own). " +
			"PostgreSQL lets that account sign in as the database user of the same name without a password, so the name is refused. Choose another name; nothing was changed."
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusConflict)
	_ = json.NewEncoder(w).Encode(body)
}

// errCodeDatabaseAdminAccountNameTaken (second review B1): the Agent did not
// open CelikPanel's own PostgreSQL account because a system account of this
// server has its name (transport.ProvisionDatabaseAdminAccountResponse
// NameIsSystemAccount). Nothing was created or changed; hosted databases and
// sites keep running, and only CelikPanel's management of that PostgreSQL
// waits until the administrator has moved the site and opens the account
// again. Administrator only (the admin-account endpoints are).
const errCodeDatabaseAdminAccountNameTaken = "DATABASE_ADMIN_ACCOUNT_NAME_TAKEN"

// adminAccountNameSite: the domain of the site whose system account has the
// name of CelikPanel's own PostgreSQL account ("" when no recorded site's
// account has it: a system account made on the server).
func (p *Panel) adminAccountNameSite(ctx context.Context) (string, error) {
	rows, err := p.db.GetDB().QueryContext(ctx, `SELECT name FROM domains ORDER BY id`)
	if err != nil {
		return "", err
	}
	defer rows.Close()
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return "", err
		}
		if services.SiteUsername(strings.ToLower(name)) == transport.DatabaseAdminAccountName {
			return name, nil
		}
	}
	return "", rows.Err()
}

// adminAccountNameTaken: a system account of this server has the name of
// CelikPanel's own PostgreSQL account, and the site it belongs to ("" when
// none). Reads only; the same account look-up the name rule uses.
func (p *Panel) adminAccountNameTaken(ctx context.Context) (taken bool, site string, err error) {
	if !claimSystemAccountExists(transport.DatabaseAdminAccountName) {
		return false, "", nil
	}
	site, err = p.adminAccountNameSite(ctx)
	return true, site, err
}

// databaseAdminAccountNameTakenText is the administrator's words for that
// refusal: the reason, who acts, the action and how it resumes.
func (p *Panel) databaseAdminAccountNameTakenText(ctx context.Context) (reason, message string, vars map[string]string) {
	account := transport.DatabaseAdminAccountName
	vars = map[string]string{"account": account}
	site, err := p.adminAccountNameSite(ctx)
	if err != nil {
		log.Printf("database admin account: the site whose account is %s could not be read: %v", account, err)
	}
	const waits = "Nothing was created or changed: hosted databases and sites keep running, and only CelikPanel's management of this PostgreSQL waits. "
	if site != "" {
		vars["domain"] = site
		return "site", account + ", the name of CelikPanel's own PostgreSQL account, is the system account of the site " + site +
			". PostgreSQL would let that site sign in as the account over the local socket without a password, so CelikPanel does not make or change that account. " + waits +
			"The server's administrator acts: take a backup of " + site + ", remove it, and add it again under another name; then press the button again.", vars
	}
	return "", account + ", the name of CelikPanel's own PostgreSQL account, is a system account of this server that is not a site's. " +
		"PostgreSQL would let whatever runs as it sign in as the account over the local socket without a password, so CelikPanel does not make or change that account. " + waits +
		"The server's owner removes that system account on the server or gives it another name; then press the button again.", vars
}

// writeDatabaseAdminAccountNameTaken answers 409 with that refusal.
func (p *Panel) writeDatabaseAdminAccountNameTaken(w http.ResponseWriter, r *http.Request) {
	reason, message, vars := p.databaseAdminAccountNameTakenText(r.Context())
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusConflict)
	_ = json.NewEncoder(w).Encode(apiErrorBody{Error: message, Code: errCodeDatabaseAdminAccountNameTaken, Reason: reason, Vars: vars})
}

// errCodeDatabaseUserNameBusy (review S3): a site whose system account has
// the new database user's name is being added at this moment; nothing was
// changed, and the user can be asked for again in a moment.
const errCodeDatabaseUserNameBusy = "DATABASE_USER_NAME_BUSY"

// writeDatabaseUserNameBusy is that answer. An ordinary account reads only
// that the name could not be checked just now; the administrator reads why.
func writeDatabaseUserNameBusy(w http.ResponseWriter, r *http.Request, name string) {
	body := apiErrorBody{Code: errCodeDatabaseUserNameBusy, Vars: map[string]string{"name": name},
		Error: "The name " + name + " could not be checked for a database user just now. Nothing was changed. Try again in a moment."}
	if caller := currentCaller(r); caller != nil && caller.hasAccountRole(roleAdmin) {
		body.Reason = "site_account"
		body.Error = "A site whose system account is " + name + " is being added on this server at this moment, so the database user was not made. " +
			"Nothing was changed. Try again in a moment: once that site exists the name is refused for a database user; if the site is not added, the name can be used."
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusConflict)
	_ = json.NewEncoder(w).Encode(body)
}
