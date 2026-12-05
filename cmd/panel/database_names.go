package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/alicelik/celikpanel/internal/services"
)

// Database and user names are unique per engine, not per account
// (alpha.129). Every subscription has its own record of the same local
// engine (database_servers is unique per subscription, host and port), and
// the names two schemes make can meet on that engine: a domain database is
// <domain with . and - as _>_<name> (a.b and a-b give the same prefix; the
// domain s5.com gives s5_com_...), an account-level one s<subscription>_<name>.
// Before this, the account-level create took over a database or user that
// was already there ("IF NOT EXISTS", or an existing PostgreSQL role
// returned as success) and granted its new user on it; the domain create
// checked only its own record and stopped at the Agent with an unexplained
// error. Now both look at every record of the same engine first and refuse
// with the reason, and the drivers create exclusively. Two databases of
// different engines may share a name (owner, 7 Nov 2026): the engine is part
// of the comparison.
//
// Ad tekliği motor başınadır, hesap başına değil: aynı motorun her kaydına
// bakılır; farklı motorlar aynı adı taşıyabilir.

const errCodeDatabaseNameTaken = "DATABASE_NAME_TAKEN"

// databaseNameTakenOnEngine answers which of the names is already recorded on
// the engine of serverID, under any account: "database", "user" or "";
// "account" when the engine is a PostgreSQL of this machine and the user's
// name is a system account's (R4a).
// userMayBeOwn: a user recorded on serverID itself is not "taken" (the domain
// create reuses its own subscription's user of that name).
func (p *Panel) databaseNameTakenOnEngine(ctx context.Context, serverID int, database, user string, userMayBeOwn bool) (string, error) {
	const sameEngine = `
		JOIN database_servers mine ON mine.id = ? AND mine.type_id = ds.type_id AND mine.port = ds.port
		 AND (CASE WHEN mine.host IN ('localhost', '127.0.0.1', '::1') THEN '' ELSE mine.host END)
		   = (CASE WHEN ds.host IN ('localhost', '127.0.0.1', '::1') THEN '' ELSE ds.host END)`
	ownUser := ""
	if userMayBeOwn {
		ownUser = ` AND u.server_id <> mine.id`
	}
	checks := []struct{ what, name, query string }{
		{"database", database, `SELECT EXISTS(SELECT 1 FROM databases_v2 d JOIN database_servers ds ON ds.id = d.server_id` + sameEngine + ` WHERE d.name = ?)`},
		{"user", user, `SELECT EXISTS(SELECT 1 FROM database_users u JOIN database_servers ds ON ds.id = u.server_id` + sameEngine + ` WHERE u.username = ?` + ownUser + `)`},
	}
	for _, check := range checks {
		if check.name == "" {
			continue
		}
		var taken bool
		if err := p.db.GetDB().QueryRowContext(ctx, check.query, serverID, check.name).Scan(&taken); err != nil {
			return "", err
		}
		if taken {
			return check.what, nil
		}
	}
	// R4a (pg_peer_names.go): a PostgreSQL user of this machine never has a
	// system account's name ("account"; writeDatabaseUserNameReserved).
	if reserved, err := p.pgUserNameIsAccount(ctx, serverID, user); err != nil {
		return "", err
	} else if reserved {
		return "account", nil
	}
	return "", nil
}

// writeDatabaseNameTaken is the refusal: what is taken, that nothing was
// changed, and what to do.
func writeDatabaseNameTaken(w http.ResponseWriter, what, name string) {
	message := "A database named " + name + " already exists on this database server (it may belong to another account, or have been made outside CelikPanel). Choose another name; nothing was changed."
	if what == "user" {
		message = "A database user named " + name + " already exists on this database server (it may belong to another account, or have been made outside CelikPanel). Choose another name; nothing was changed."
	}
	writeCodedError(w, http.StatusConflict, errCodeDatabaseNameTaken, message, "")
}

// errCodeDatabaseNameTooLong (alpha.134): the database or a user made with it
// does not fit the engine (services.DatabaseNamesOver, the one rule the Agent
// checks too): 63 characters a name, and on MariaDB a right is written by the
// database's exact name, each `_` with a backslash before it, in the 64
// characters MariaDB stores for a right - longer would keep it cut short, a
// right on another name. Nothing was changed.
const errCodeDatabaseNameTooLong = "DATABASE_NAME_TOO_LONG"

// databaseNameTooLongPlain is the refusal's reason when underscores do not
// count twice for the limit exceeded (PostgreSQL, or a user name).
const databaseNameTooLongPlain = "length"

// writeDatabaseNameTooLong is that refusal: what to do (a shorter name) and
// by how much, counted as the rule counts. A reply from an Agent of another
// build that refused a name this rule lets through still says "shorter".
func writeDatabaseNameTooLong(w http.ResponseWriter, name string, over services.NameOver) {
	by := strconv.Itoa(max(over.By, 1))
	vars := map[string]string{"name": name, "over": by}
	if over.Underscores {
		writeCodedErrorVars(w, http.StatusConflict, errCodeDatabaseNameTooLong,
			"The database name "+name+" is "+by+" over the engine's length limit (each underscore in it counts twice), so nothing was changed. Choose a shorter name, or one with fewer underscores.",
			"", nil, vars)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusConflict)
	_ = json.NewEncoder(w).Encode(apiErrorBody{Code: errCodeDatabaseNameTooLong, Reason: databaseNameTooLongPlain, Vars: vars,
		Error: "The database name " + name + " is " + by + " over the engine's length limit, so nothing was changed. Choose a shorter name."})
}

// errCodeDatabaseCreateLeftOver (alpha.134 fix round): a create stopped, and
// its clean-up could not take back everything this request had made on the
// engine (D-024: a verified failure that left something, said with what is
// left, who acts and how to go on). What it made is never in CelikPanel's
// records, so the same name is refused until it is removed.
const errCodeDatabaseCreateLeftOver = "DATABASE_CREATE_LEFT_OVER"

// writeDatabaseCreateLeftOver names what is left: only names this request
// made itself, either still found on the engine or not checkable there.
// An administrator removes them; anyone else is told the administrator does.
func writeDatabaseCreateLeftOver(w http.ResponseWriter, r *http.Request, name string, left []string, cause error) {
	listed := strings.Join(left, ", ")
	log.Printf("[409][database] %s %s: left %s: %v", errCodeDatabaseCreateLeftOver, name, listed, cause)
	body := apiErrorBody{Code: errCodeDatabaseCreateLeftOver, Vars: map[string]string{"name": name, "left": listed},
		Error: "Creating " + name + " stopped, and CelikPanel could not take back what it had made: " + listed +
			". They are not in CelikPanel's list, and the same name is refused until they are gone. The server's administrator removes them on the database server; meanwhile choose another name."}
	if caller := currentCaller(r); caller != nil && caller.hasAccountRole(roleAdmin) {
		body.Reason = "administrator"
		body.Error = "Creating " + name + " stopped, and CelikPanel could not take back what it had made: " + listed +
			". They are not in CelikPanel's list, and the same name is refused until they are gone. Remove them on the database server, or choose another name."
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusConflict)
	_ = json.NewEncoder(w).Encode(body)
}

// databaseCreateLeftOver asks the engine which of the names a failed create
// made are still there after its clean-up: a name found, or one the engine
// could not be asked about, is left. user is "" when this request made no
// user (an existing one is never counted, never removed).
func databaseCreateLeftOver(driver services.DatabaseDriver, database, user string) []string {
	var left []string
	if databases, err := driver.ListDatabases(); err != nil || slices.Contains(databases, database) {
		left = append(left, database)
	}
	if user != "" {
		if users, err := driver.ListUsers(); err != nil || slices.Contains(users, user) {
			left = append(left, user)
		}
	}
	return left
}

// databaseNameTakenByEngine: the driver found the name on the engine itself.
func databaseNameTakenByEngine(err error) bool {
	return errors.Is(err, services.ErrDatabaseNameTaken)
}
