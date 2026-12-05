package main

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/alicelik/celikpanel/internal/transport"
)

// The copy of a PostgreSQL database to another cluster, the check of its
// source before a switch and the drop of that source count and load the
// database as its own user (alpha.158, security): the panel sends the
// database's own account with the three requests, as it sends a restore's
// (databaseLoadCredential: the user recorded first for it and its stored
// password). The password goes only into the Agent request; it is never
// logged, audited or answered.
//
// Taşıma, kaynak denetimi ve kaynağın silinmesi veritabanının kendi
// kullanıcısıyla yapılır; panel o kullanıcıyı ve saklı parolasını gönderir.

// pgMoveOwnerAccount is the database's own account from the panel's record;
// "" when the panel has no record of the database, no user for it or no
// stored password.
func (p *Panel) pgMoveOwnerAccount(ctx context.Context, databaseID *int) (string, string, error) {
	if databaseID == nil || *databaseID < 1 {
		return "", "", nil
	}
	user, password, err := p.databaseLoadCredential(ctx, *databaseID)
	if err != nil || user == "" || password == "" {
		return "", "", err
	}
	return user, password, nil
}

// pgOwnerAccountWords is the refusal of a move step for a database the panel
// holds no user with a stored password for; done is what did not happen
// ("copied", "switched", "removed").
func pgOwnerAccountWords(database string, recorded bool, done string) string {
	if !recorded {
		return "CelikPanel has no record of database " + database + ", so it holds no user and password to count it as its own user; nothing was " + done +
			". The server's administrator moves or removes this database on the server himself"
	}
	return "CelikPanel holds no user with a stored password for database " + database + ", so it cannot count it as its own user; nothing was " + done +
		". Set the password of the database's user in the panel (Databases), then try again; or the server's administrator does this step on the server himself"
}

// writePGOwnerAccountRefusal answers that refusal, named for the screen.
func writePGOwnerAccountRefusal(w http.ResponseWriter, code, database string, recorded bool, done string) {
	writePGMoveRefusal(w, code, pgOwnerAccountWords(database, recorded, done), &transport.PostgreSQLMoveRefusal{Database: database})
}

// writePGMoveRefusal answers a refused move step: the API's error body with
// what the refusal names.
func writePGMoveRefusal(w http.ResponseWriter, code, message string, refusal *transport.PostgreSQLMoveRefusal) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusConflict)
	_ = json.NewEncoder(w).Encode(struct {
		Error   string                           `json:"error"`
		Code    string                           `json:"code,omitempty"`
		Refusal *transport.PostgreSQLMoveRefusal `json:"refusal,omitempty"`
	}{Error: message, Code: code, Refusal: refusal})
}
