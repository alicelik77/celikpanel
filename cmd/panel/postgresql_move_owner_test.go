package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/secrets"
	"github.com/alicelik/celikpanel/internal/transport"
)

// alpha.158 (security): the copy of a PostgreSQL database to another
// cluster, the check of its source before a switch and the drop of that
// source are counted and loaded by the Agent as the database's own user. The
// panel sends that user and its stored password from the database's record;
// a database it holds none for is refused here, before the Agent is asked.

const pgTestOwnerPassword = "owner-stored-pw"

// pgSealOwnerPassword gives the panel a secrets box and stores the password
// of the database's user sealed, as the panel stores it.
func pgSealOwnerPassword(t *testing.T, panel *Panel, db *sql.DB) {
	t.Helper()
	if panel.secrets == nil {
		box, err := secrets.LoadOrCreate(filepath.Join(t.TempDir(), "panel.key"))
		if err != nil {
			t.Fatal(err)
		}
		panel.secrets = box
	}
	sealed, err := panel.secrets.Encrypt(pgTestOwnerPassword)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE database_users SET password = ? WHERE username = 'shop_user'`, sealed); err != nil {
		t.Fatal(err)
	}
}

type pgRefusalBody struct {
	Error   string                           `json:"error"`
	Code    string                           `json:"code"`
	Refusal *transport.PostgreSQLMoveRefusal `json:"refusal"`
}

func TestPGMoveStepsCarryTheOwnersAccountAndRefuseWithoutIt(t *testing.T) {
	panel, _, database, userID := newServiceStateAtomicPanel(t)
	_, databaseID := pgTestRecords(t, database.GetDB(), userID)
	clusters := pgTestClusters(false)
	clusters.Clusters[0].Databases = []string{"shop", "loose"}
	pgStubAgent(t, &clusters)
	restoreCheck := checkPGSourceThroughAgent
	t.Cleanup(func() { checkPGSourceThroughAgent = restoreCheck })
	asked := 0
	copyPGThroughAgent = func(*Panel, context.Context, transport.PostgreSQLCopyRequest) (transport.PostgreSQLCopyResponse, error) {
		asked++
		return transport.PostgreSQLCopyResponse{}, nil
	}
	checkPGSourceThroughAgent = func(*Panel, context.Context, transport.PostgreSQLSourceCheckRequest) (transport.PostgreSQLSourceCheckResponse, error) {
		asked++
		return transport.PostgreSQLSourceCheckResponse{Unchanged: true}, nil
	}
	dropPGThroughAgent = func(*Panel, context.Context, transport.PostgreSQLDropRequest) (transport.PostgreSQLDropResponse, error) {
		asked++
		return transport.PostgreSQLDropResponse{Dropped: true}, nil
	}
	refusedWith := func(recorderBody []byte, code, words string) {
		t.Helper()
		var body pgRefusalBody
		if err := json.Unmarshal(recorderBody, &body); err != nil || body.Code != code || !strings.Contains(body.Error, words) || body.Refusal == nil || body.Refusal.Database == "" {
			t.Fatalf("refusal = %s", recorderBody)
		}
	}

	// The record's user has no stored password (the panel cannot open it).
	recorder := pgCall(t, panel, http.MethodPost, pgServiceAPIPrefix+"moves", `{"database":"shop","source_port":5432,"target_port":5433}`, userID)
	if recorder.Code != http.StatusConflict {
		t.Fatalf("copy without a stored password: %d %s", recorder.Code, recorder.Body.String())
	}
	refusedWith(recorder.Body.Bytes(), "PG_COPY_OWNER_ACCOUNT", "holds no user with a stored password for database shop")
	// A database the panel has no record of.
	recorder = pgCall(t, panel, http.MethodPost, pgServiceAPIPrefix+"moves", `{"database":"loose","source_port":5432,"target_port":5433}`, userID)
	refusedWith(recorder.Body.Bytes(), "PG_COPY_OWNER_ACCOUNT", "has no record of database loose")
	if asked != 0 {
		t.Fatalf("the Agent was asked %d times without an account", asked)
	}
	var moves int
	database.GetDB().QueryRow(`SELECT COUNT(*) FROM postgresql_database_moves`).Scan(&moves)
	if moves != 0 {
		t.Fatalf("%d moves recorded after refusals", moves)
	}

	// A move made by the earlier release: switch and drop need the account too.
	var targetServer int
	database.GetDB().QueryRow(`SELECT id FROM database_servers ORDER BY id LIMIT 1`).Scan(&targetServer)
	proof := `{"equal":true,"tables_total":0,"tables":[],"mismatches":0,"roles_created":[],"roles_kept":[],"source_writes":{"inserted":1,"updated":0,"deleted":0}}`
	result, err := database.GetDB().Exec(`INSERT INTO postgresql_database_moves (database_id, database_name, source_cluster, target_cluster, source_port, target_port, source_server_id, target_server_id, state, proof, created_by)
		VALUES (?, 'shop', '17/main', '18/main', 5432, 5433, ?, ?, 'copied', ?, ?)`, databaseID, targetServer, targetServer, proof, userID)
	if err != nil {
		t.Fatal(err)
	}
	moveID, _ := result.LastInsertId()
	clusters.Clusters[1].Databases = []string{"shop"}
	recorder = pgCall(t, panel, http.MethodPost, pgServiceAPIPrefix+"moves/"+itoaTest(int(moveID))+"/switch", "", userID)
	refusedWith(recorder.Body.Bytes(), "PG_OWNER_ACCOUNT", "nothing was switched")
	unrecorded, err := database.GetDB().Exec(`INSERT INTO postgresql_database_moves (database_id, database_name, source_cluster, target_cluster, source_port, target_port, state, proof, created_by)
		VALUES (NULL, 'loose', '17/main', '18/main', 5432, 5433, 'copied', ?, ?)`, proof, userID)
	if err != nil {
		t.Fatal(err)
	}
	looseID, _ := unrecorded.LastInsertId()
	recorder = pgCall(t, panel, http.MethodPost, pgServiceAPIPrefix+"moves/"+itoaTest(int(looseID))+"/drop-source", "", userID)
	refusedWith(recorder.Body.Bytes(), "PG_DROP_OWNER_ACCOUNT", "The server's administrator moves or removes this database on the server himself")
	if asked != 0 {
		t.Fatalf("the Agent was asked %d times without an account", asked)
	}

	// With the stored password every request carries the record's account.
	pgSealOwnerPassword(t, panel, database.GetDB())
	var copied transport.PostgreSQLCopyRequest
	copyPGThroughAgent = func(_ *Panel, _ context.Context, req transport.PostgreSQLCopyRequest) (transport.PostgreSQLCopyResponse, error) {
		copied = req
		return transport.PostgreSQLCopyResponse{ErrorCode: "FOREIGN_OWNED_OBJECTS", Error: "database shop holds objects that belong to another user than its owner shop_user: relation public.t (postgres)",
			Refusal: &transport.PostgreSQLMoveRefusal{Database: "shop", User: "shop_user", Owner: "shop_user", Names: []string{"relation public.t (postgres)"}}}, nil
	}
	database.GetDB().Exec(`DELETE FROM postgresql_database_moves`)
	recorder = pgCall(t, panel, http.MethodPost, pgServiceAPIPrefix+"moves", `{"database":"shop","source_port":5432,"target_port":5433}`, userID)
	if copied.OwnerUser != "shop_user" || copied.OwnerPassword != pgTestOwnerPassword {
		t.Fatalf("copy request = %+v", copied)
	}
	var body pgRefusalBody
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil || body.Code != "PG_COPY_FOREIGN_OWNED_OBJECTS" || body.Refusal == nil || len(body.Refusal.Names) != 1 {
		t.Fatalf("the Agent's refusal did not travel: %s", recorder.Body.String())
	}
	if strings.Contains(recorder.Body.String(), pgTestOwnerPassword) {
		t.Fatal("the password is in the answer")
	}
	rows, _ := database.GetDB().Query(`SELECT action || ' ' || COALESCE(details, '') FROM audit_logs`)
	for rows.Next() {
		var line string
		rows.Scan(&line)
		if strings.Contains(line, pgTestOwnerPassword) {
			t.Fatalf("the password is in the audit: %s", line)
		}
	}
	rows.Close()
}
