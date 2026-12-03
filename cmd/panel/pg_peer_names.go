package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"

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

// siteAccountDatabaseRoleClaim refuses a new site whose account would be a
// PostgreSQL user's name on this server, or whose name cannot be checked.
func (p *Panel) siteAccountDatabaseRoleClaim(ctx context.Context, name, account string) (*hostnameClaimRefusal, error) {
	recorded, err := p.localPGRecordedUsers(ctx)
	if err != nil {
		return nil, err
	}
	if len(recorded[account]) > 0 {
		return &hostnameClaimRefusal{Reason: hostnameClaimDatabaseRole, Name: name, Other: account, Holder: "this server's PostgreSQL (in CelikPanel's records)"}, nil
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
	if refused.Unread {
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
	var engine, host string
	err := p.db.GetDB().QueryRowContext(ctx, `SELECT t.name, COALESCE(ds.host, '') FROM database_servers ds
		JOIN database_server_types t ON t.id = ds.type_id WHERE ds.id = ?`, serverID).Scan(&engine, &host)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if engine != "postgresql" || !databaseEngineIsOnThisMachine(host) {
		return false, nil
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
