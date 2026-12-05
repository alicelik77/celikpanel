package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// alpha.108: PostgreSQL majors side by side. The panel's record of where a
// database lives changes only after the Agent's proof; a move's record switch
// is its own step after the copy's proof, reversible until the source is
// dropped; the drop is explicit; every step is audited.

func pgTestClusters(onTarget bool) transport.PostgreSQLClustersResponse {
	target := []string{}
	if onTarget {
		target = []string{"shop"}
	}
	return transport.PostgreSQLClustersResponse{Supported: true, Clusters: []transport.PostgreSQLCluster{
		{Version: "17", Name: "main", Port: 5432, Status: "online", Online: true, Owner: "postgres", Databases: []string{"shop"}, DatabasesKnown: true},
		{Version: "18", Name: "main", Port: 5433, Status: "online", Online: true, Owner: "postgres", Databases: target, DatabasesKnown: true},
	}, Offers: []transport.PostgreSQLMajorOffer{}, UsedPorts: []int{5432, 5433}}
}

// pgTestRecords makes a subscription with one PostgreSQL record (as before
// schema 46: cluster NULL, port 5432) holding database shop with its user.
func pgTestRecords(t *testing.T, db *sql.DB, userID int) (serverID, databaseID int) {
	t.Helper()
	exec := func(query string, args ...any) int {
		result, err := db.Exec(query, args...)
		if err != nil {
			t.Fatalf("%s: %v", query, err)
		}
		id, _ := result.LastInsertId()
		return int(id)
	}
	subscription := exec(`INSERT INTO subscriptions (owner_id, name) VALUES (?, 'pg')`, userID)
	domain := exec(`INSERT INTO domains (subscription_id, name, status) VALUES (?, 'shop.example.test', 'active')`, subscription)
	serverID = exec(`INSERT INTO database_servers (subscription_id, type_id, name, version, host, port, is_default, status)
		SELECT ?, id, 'PostgreSQL', '17', 'localhost', 5432, 1, 'active' FROM database_server_types WHERE name = 'postgresql'`, subscription)
	databaseID = exec(`INSERT INTO databases_v2 (server_id, subscription_id, domain_id, name) VALUES (?, ?, ?, 'shop')`, serverID, subscription, domain)
	user := exec(`INSERT INTO database_users (server_id, subscription_id, username, password) VALUES (?, ?, 'shop_user', 'sealed')`, serverID, subscription)
	exec(`INSERT INTO database_user_grants (database_id, user_id) VALUES (?, ?)`, databaseID, user)
	return serverID, databaseID
}

func pgStubAgent(t *testing.T, clusters *transport.PostgreSQLClustersResponse) {
	t.Helper()
	restoreRead, restorePort, restoreCopy, restoreDrop, restoreAccount := readPGClustersFromAgent, setPGPortThroughAgent, copyPGThroughAgent, dropPGThroughAgent, provisionPGTargetAccount
	t.Cleanup(func() {
		readPGClustersFromAgent, setPGPortThroughAgent, copyPGThroughAgent, dropPGThroughAgent, provisionPGTargetAccount = restoreRead, restorePort, restoreCopy, restoreDrop, restoreAccount
	})
	readPGClustersFromAgent = func(*Panel, context.Context) (transport.PostgreSQLClustersResponse, error) {
		if clusters == nil {
			return transport.PostgreSQLClustersResponse{}, errors.New("agent unreachable")
		}
		return *clusters, nil
	}
	provisionPGTargetAccount = func(*Panel, context.Context, int) error { return nil }
}

func pgCall(t *testing.T, panel *Panel, method, target, body string, userID int) *httptest.ResponseRecorder {
	t.Helper()
	recorder := httptest.NewRecorder()
	panel.handlePostgreSQLService(recorder, serviceStateAtomicRequest(method, target, body, userID))
	return recorder
}

func TestPGClustersViewNamesThePanelsRecordsAndTiesOldRecords(t *testing.T) {
	panel, _, database, userID := newServiceStateAtomicPanel(t)
	serverID, _ := pgTestRecords(t, database.GetDB(), userID)
	pgStubAgent(t, nil)
	if recorder := pgCall(t, panel, http.MethodGet, pgClustersAPIPath, "", userID); !strings.Contains(recorder.Body.String(), `"state":"unknown"`) {
		t.Fatalf("unknown: %s", recorder.Body.String())
	}
	clusters := pgTestClusters(false)
	pgStubAgent(t, &clusters)
	recorder := pgCall(t, panel, http.MethodGet, pgClustersAPIPath, "", userID)
	var view pgClustersView
	if err := json.Unmarshal(recorder.Body.Bytes(), &view); err != nil || view.State != "read" {
		t.Fatalf("view: %v %s", err, recorder.Body.String())
	}
	if records := view.Records["17/main"]; len(records) != 1 || records[0].Name != "shop" || records[0].Port != 5432 || records[0].Users[0] != "shop_user" || records[0].Domain != "shop.example.test" {
		t.Fatalf("records = %+v", view.Records)
	}
	var cluster sql.NullString
	database.GetDB().QueryRow(`SELECT cluster FROM database_servers WHERE id = ?`, serverID).Scan(&cluster)
	if cluster.String != "17/main" {
		t.Fatalf("the record made before schema 46 was not tied to its cluster: %v", cluster)
	}
	// Changed outside CelikPanel: the cluster now runs on 5440.
	clusters.Clusters[0].Port = 5440
	recorder = pgCall(t, panel, http.MethodGet, pgClustersAPIPath, "", userID)
	json.Unmarshal(recorder.Body.Bytes(), &view)
	if len(view.Mismatches) != 1 || view.Mismatches[0].RecordPort != 5432 || view.Mismatches[0].ClusterPort != 5440 {
		t.Fatalf("mismatch = %+v", view.Mismatches)
	}
	recorder = pgCall(t, panel, http.MethodPost, pgClustersAPIPath+"/records", `{"version":"17","name":"main"}`, userID)
	var port int
	database.GetDB().QueryRow(`SELECT port FROM database_servers WHERE id = ?`, serverID).Scan(&port)
	if recorder.Code != http.StatusOK || port != 5440 {
		t.Fatalf("records sync: %d %s port=%d", recorder.Code, recorder.Body.String(), port)
	}
}

func TestPGPortChangeUpdatesTheRecordsOnlyAfterProof(t *testing.T) {
	panel, _, database, userID := newServiceStateAtomicPanel(t)
	serverID, _ := pgTestRecords(t, database.GetDB(), userID)
	clusters := pgTestClusters(false)
	pgStubAgent(t, &clusters)
	sha := strings.Repeat("a", 64)
	setPGPortThroughAgent = func(_ *Panel, _ context.Context, req transport.PostgreSQLSetPortRequest) (transport.PostgreSQLSetPortResponse, error) {
		return transport.PostgreSQLSetPortResponse{From: 5432, To: req.Port, RolledBack: true, Restored: true, ErrorCode: "PROOF_FAILED", Error: "cluster 17/main did not answer on port 5440; the previous configuration was written back and it answers on port 5432 again"}, nil
	}
	recorder := pgCall(t, panel, http.MethodPost, pgClustersAPIPath+"/port", `{"version":"17","name":"main","port":5440,"expected_sha256":"`+sha+`"}`, userID)
	var port int
	database.GetDB().QueryRow(`SELECT port FROM database_servers WHERE id = ?`, serverID).Scan(&port)
	if recorder.Code != http.StatusConflict || !strings.Contains(recorder.Body.String(), `"rolled_back":true`) || port != 5432 {
		t.Fatalf("rolled back: %d %s port=%d", recorder.Code, recorder.Body.String(), port)
	}
	if recorder := pgCall(t, panel, http.MethodPost, pgClustersAPIPath+"/port", `{"version":"17","name":"main","port":80,"expected_sha256":"`+sha+`"}`, userID); recorder.Code != http.StatusBadRequest {
		t.Fatalf("port 80: %d", recorder.Code)
	}
	setPGPortThroughAgent = func(_ *Panel, _ context.Context, req transport.PostgreSQLSetPortRequest) (transport.PostgreSQLSetPortResponse, error) {
		if req.ExpectedSHA256 != sha || req.Version != "17" || req.Name != "main" {
			t.Fatalf("request = %+v", req)
		}
		return transport.PostgreSQLSetPortResponse{Changed: true, Proved: true, From: 5432, To: req.Port}, nil
	}
	recorder = pgCall(t, panel, http.MethodPost, pgClustersAPIPath+"/port", `{"version":"17","name":"main","port":5440,"expected_sha256":"`+sha+`"}`, userID)
	database.GetDB().QueryRow(`SELECT port FROM database_servers WHERE id = ?`, serverID).Scan(&port)
	if recorder.Code != http.StatusOK || port != 5440 || !strings.Contains(recorder.Body.String(), `"records":1`) {
		t.Fatalf("proved: %d %s port=%d", recorder.Code, recorder.Body.String(), port)
	}
	var action, details string
	database.GetDB().QueryRow(`SELECT action, details FROM audit_logs ORDER BY id DESC LIMIT 1`).Scan(&action, &details)
	if action != "postgresql.cluster.port:17/main 5432->5440" || !strings.Contains(details, `"cluster":"17/main"`) {
		t.Fatalf("audit = %q %s", action, details)
	}
}

// alpha.158: the copy is closed, so a move exists only when an earlier
// release made it; the test plants such a row (state copied, with its proof
// and the target's server record) and finishes it as before.
func pgPlantEarlierMove(t *testing.T, db *sql.DB, databaseID, sourceServer int, proof transport.PostgreSQLCopyProof) (moveID, targetServer int) {
	t.Helper()
	var subscription int
	if err := db.QueryRow(`SELECT subscription_id FROM databases_v2 WHERE id = ?`, databaseID).Scan(&subscription); err != nil {
		t.Fatal(err)
	}
	result, err := db.Exec(`INSERT INTO database_servers (subscription_id, type_id, name, version, host, port, is_default, status, cluster)
		SELECT ?, id, 'PostgreSQL 18', '18', 'localhost', 5433, 0, 'active', '18/main' FROM database_server_types WHERE name = 'postgresql'`, subscription)
	if err != nil {
		t.Fatal(err)
	}
	id, _ := result.LastInsertId()
	targetServer = int(id)
	result, err = db.Exec(`INSERT INTO postgresql_database_moves (database_id, database_name, source_cluster, target_cluster, source_port, target_port, source_server_id, target_server_id, state, proof, created_by)
		VALUES (?, 'shop', '17/main', '18/main', 5432, 5433, ?, ?, 'copied', ?, NULL)`, databaseID, sourceServer, targetServer, pgBoundedProof(proof))
	if err != nil {
		t.Fatal(err)
	}
	id, _ = result.LastInsertId()
	return int(id), targetServer
}

func TestPGMoveMadeEarlierIsSwitchedAsItsOwnStepAndDroppedExplicitlyWhileTheCopyIsClosed(t *testing.T) {
	panel, _, database, userID := newServiceStateAtomicPanel(t)
	sourceServer, databaseID := pgTestRecords(t, database.GetDB(), userID)
	clusters := pgTestClusters(true)
	pgStubAgent(t, &clusters)
	writes := transport.PostgreSQLWriteMark{Inserted: 100, Updated: 20, Deleted: 3, StatsReset: "2026-10-01 00:00:00+00"}
	proof := transport.PostgreSQLCopyProof{Equal: true, TablesTotal: 2, Tables: []transport.PostgreSQLTableCount{{Schema: "public", Table: "orders", Source: 10, Target: 10}}, RolesCreated: []string{"shop_user"}, RolesKept: []string{}, SourceWrites: &writes}
	// alpha.108 review: a switch and the drop of the source ask whether the
	// source was written after the copy.
	restoreCheck := checkPGSourceThroughAgent
	t.Cleanup(func() { checkPGSourceThroughAgent = restoreCheck })
	sourceChanged := true
	checkPGSourceThroughAgent = func(_ *Panel, _ context.Context, req transport.PostgreSQLSourceCheckRequest) (transport.PostgreSQLSourceCheckResponse, error) {
		if req.Database != "shop" || req.Port != 5432 || req.Expect.Writes != writes || req.Expect.TablesTotal != 2 {
			t.Fatalf("source check = %+v", req)
		}
		if sourceChanged {
			return transport.PostgreSQLSourceCheckResponse{Code: "SOURCE_CHANGED", Error: "shop on cluster 17/main was written after the copy"}, nil
		}
		return transport.PostgreSQLSourceCheckResponse{Unchanged: true}, nil
	}
	copyPGThroughAgent = func(*Panel, context.Context, transport.PostgreSQLCopyRequest) (transport.PostgreSQLCopyResponse, error) {
		t.Fatal("the closed copy asked the Agent")
		return transport.PostgreSQLCopyResponse{}, nil
	}
	// No copy can make a move now: the request is refused and nothing is recorded.
	recorder := pgCall(t, panel, http.MethodPost, pgServiceAPIPrefix+"moves", `{"database":"shop","source_port":5432,"target_port":5433}`, userID)
	if recorder.Code != http.StatusConflict || !strings.Contains(recorder.Body.String(), transport.PostgreSQLCopyClosedPanelCode) {
		t.Fatalf("copy: %d %s", recorder.Code, recorder.Body.String())
	}
	var planted int
	database.GetDB().QueryRow(`SELECT COUNT(*) FROM postgresql_database_moves`).Scan(&planted)
	if planted != 0 {
		t.Fatalf("a refused copy recorded %d moves", planted)
	}
	moveID, targetServer := pgPlantEarlierMove(t, database.GetDB(), databaseID, sourceServer, proof)
	var state string
	var recordServer int
	// A copy while this one is open is still refused as closed; the source cannot be dropped before the switch.
	if recorder := pgCall(t, panel, http.MethodPost, pgServiceAPIPrefix+"moves", `{"database":"shop","source_port":5432,"target_port":5433}`, userID); !strings.Contains(recorder.Body.String(), transport.PostgreSQLCopyClosedPanelCode) {
		t.Fatalf("second copy: %s", recorder.Body.String())
	}
	moves := pgServiceAPIPrefix + "moves/" + itoaTest(moveID)
	if recorder := pgCall(t, panel, http.MethodPost, moves+"/drop-source", "", userID); !strings.Contains(recorder.Body.String(), "PG_MOVE_STATE") {
		t.Fatalf("drop before the switch: %s", recorder.Body.String())
	}
	if recorder := pgCall(t, panel, http.MethodPost, moves+"/switch", "", userID); recorder.Code != http.StatusConflict || !strings.Contains(recorder.Body.String(), "PG_SOURCE_CHANGED") {
		t.Fatalf("switch to a copy whose source changed: %d %s", recorder.Code, recorder.Body.String())
	}
	database.GetDB().QueryRow(`SELECT server_id FROM databases_v2 WHERE id = ?`, databaseID).Scan(&recordServer)
	if recordServer != sourceServer {
		t.Fatalf("a refused switch moved the record to %d", recordServer)
	}
	sourceChanged = false
	if recorder := pgCall(t, panel, http.MethodPost, moves+"/switch", "", userID); recorder.Code != http.StatusOK {
		t.Fatalf("switch: %d %s", recorder.Code, recorder.Body.String())
	}
	var grantUserServer int
	database.GetDB().QueryRow(`SELECT server_id FROM databases_v2 WHERE id = ?`, databaseID).Scan(&recordServer)
	database.GetDB().QueryRow(`SELECT u.server_id FROM database_user_grants g JOIN database_users u ON u.id = g.user_id WHERE g.database_id = ?`, databaseID).Scan(&grantUserServer)
	if recordServer != targetServer || grantUserServer != targetServer {
		t.Fatalf("switched: record on %d, user on %d, want %d", recordServer, grantUserServer, targetServer)
	}
	if recorder := pgCall(t, panel, http.MethodPost, moves+"/switch-back", "", userID); recorder.Code != http.StatusOK {
		t.Fatalf("switch back: %d %s", recorder.Code, recorder.Body.String())
	}
	database.GetDB().QueryRow(`SELECT server_id FROM databases_v2 WHERE id = ?`, databaseID).Scan(&recordServer)
	if recordServer != sourceServer {
		t.Fatalf("switched back: record on %d", recordServer)
	}
	if recorder := pgCall(t, panel, http.MethodPost, moves+"/switch", "", userID); recorder.Code != http.StatusOK {
		t.Fatalf("switch again: %d %s", recorder.Code, recorder.Body.String())
	}
	dropPGThroughAgent = func(_ *Panel, _ context.Context, req transport.PostgreSQLDropRequest) (transport.PostgreSQLDropResponse, error) {
		if req.Database != "shop" || req.Port != 5432 || req.KeepPort != 5433 || req.ExpectSource == nil || req.ExpectSource.Writes != writes {
			t.Fatalf("drop request = %+v", req)
		}
		return transport.PostgreSQLDropResponse{Dropped: true}, nil
	}
	if recorder := pgCall(t, panel, http.MethodPost, moves+"/drop-source", "", userID); recorder.Code != http.StatusOK {
		t.Fatalf("drop source: %d %s", recorder.Code, recorder.Body.String())
	}
	var status string
	database.GetDB().QueryRow(`SELECT state FROM postgresql_database_moves WHERE id = ?`, moveID).Scan(&state)
	database.GetDB().QueryRow(`SELECT status FROM database_servers WHERE id = ?`, sourceServer).Scan(&status)
	if state != "source_dropped" || status != "retired" {
		t.Fatalf("after the drop: move %s, source record %s", state, status)
	}
	if recorder := pgCall(t, panel, http.MethodPost, moves+"/switch-back", "", userID); !strings.Contains(recorder.Body.String(), "PG_MOVE_STATE") {
		t.Fatalf("switch back after the drop: %s", recorder.Body.String())
	}
	rows, _ := database.GetDB().Query(`SELECT action FROM audit_logs WHERE action LIKE 'postgresql.%' ORDER BY id`)
	var actions []string
	for rows.Next() {
		var action string
		rows.Scan(&action)
		actions = append(actions, strings.SplitN(action, ":", 2)[0])
	}
	rows.Close()
	want := "postgresql.database.copy.refused postgresql.database.copy.refused postgresql.database.switch.failed postgresql.database.switch postgresql.database.switch_back postgresql.database.switch postgresql.database.drop_source"
	if strings.Join(actions, " ") != want {
		t.Fatalf("audit = %v", actions)
	}
}

// R4a third review S1: a copy the Agent refuses because a database user it
// needs has a system account's name travels as the move's other coded
// failures do (PG_COPY_ + the Agent's code), with the roles for the screen's
// words; no move is recorded and no server record is made. alpha.158: that
// code is closed and called from nowhere (it is rebuilt before it is opened
// again); this test keeps it honest by calling it directly.
func TestPGCopyRefusedForARoleNamedLikeAnAccountCarriesItsCodeAndRoles(t *testing.T) {
	panel, _, database, userID := newServiceStateAtomicPanel(t)
	pgTestRecords(t, database.GetDB(), userID)
	clusters := pgTestClusters(false)
	pgStubAgent(t, &clusters)
	copyPGThroughAgent = func(*Panel, context.Context, transport.PostgreSQLCopyRequest) (transport.PostgreSQLCopyResponse, error) {
		return transport.PostgreSQLCopyResponse{Proof: transport.PostgreSQLCopyProof{Tables: []transport.PostgreSQLTableCount{}, RolesCreated: []string{}, RolesKept: []string{}},
			ErrorCode: "ROLE_NAME_IS_ACCOUNT", Error: "the database users celikpanel_admin that shop needs are not on cluster 18/main", RolesNamedLikeAccounts: []string{"celikpanel_admin"}}, nil
	}
	closedCopy := func() *httptest.ResponseRecorder {
		recorder := httptest.NewRecorder()
		panel.pgCopyToCluster(recorder, serviceStateAtomicRequest(http.MethodPost, pgServiceAPIPrefix+"moves", "", userID), pgCopyBody{Database: "shop", SourcePort: 5432, TargetPort: 5433})
		return recorder
	}
	recorder := closedCopy()
	var body struct {
		Code  string   `json:"code"`
		Roles []string `json:"roles"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil || recorder.Code != http.StatusConflict || body.Code != "PG_COPY_ROLE_NAME_IS_ACCOUNT" || len(body.Roles) != 1 || body.Roles[0] != "celikpanel_admin" {
		t.Fatalf("refusal: %d %s", recorder.Code, recorder.Body.String())
	}
	var moves, servers int
	database.GetDB().QueryRow(`SELECT COUNT(*) FROM postgresql_database_moves`).Scan(&moves)
	database.GetDB().QueryRow(`SELECT COUNT(*) FROM database_servers`).Scan(&servers)
	if moves != 0 || servers != 1 {
		t.Fatalf("after a refused copy: %d moves, %d server records", moves, servers)
	}
	// Any other refusal carries no roles.
	copyPGThroughAgent = func(*Panel, context.Context, transport.PostgreSQLCopyRequest) (transport.PostgreSQLCopyResponse, error) {
		return transport.PostgreSQLCopyResponse{ErrorCode: "ROLES_FAILED", Error: "cluster 18/main refused to create the roles shop needs; nothing was copied"}, nil
	}
	recorder = closedCopy()
	if recorder.Code != http.StatusConflict || !strings.Contains(recorder.Body.String(), "PG_COPY_ROLES_FAILED") || strings.Contains(recorder.Body.String(), `"roles"`) {
		t.Fatalf("other refusal: %d %s", recorder.Code, recorder.Body.String())
	}
}

// alpha.158: the copy to another cluster is refused with PG_COPY_CLOSED
// after the request's shape is checked, before a service mutation begins and
// before the Agent is asked, for a session and for an API token alike; the
// audit line names the database and the clusters' ports only.
func TestPGCopyIsRefusedAsClosedBeforeAMutationAndBeforeTheAgent(t *testing.T) {
	panel, _, database, userID := newServiceStateAtomicPanel(t)
	pgTestRecords(t, database.GetDB(), userID)
	pgStubAgent(t, nil)
	asked := 0
	readPGClustersFromAgent = func(*Panel, context.Context) (transport.PostgreSQLClustersResponse, error) {
		asked++
		return transport.PostgreSQLClustersResponse{}, errors.New("not asked")
	}
	copyPGThroughAgent = func(*Panel, context.Context, transport.PostgreSQLCopyRequest) (transport.PostgreSQLCopyResponse, error) {
		asked++
		return transport.PostgreSQLCopyResponse{}, errors.New("not asked")
	}
	// The service-mutation lock is held: a handler that began a mutation
	// would answer "busy", not the refusal.
	panel.serviceMutationMu.Lock()
	defer panel.serviceMutationMu.Unlock()
	session := serviceStateAtomicRequest(http.MethodPost, pgServiceAPIPrefix+"moves", `{"database":"shop","source_port":5432,"target_port":5433}`, userID)
	token := serviceStateAtomicRequest(http.MethodPost, pgServiceAPIPrefix+"moves", `{"database":"shop","source_port":5432,"target_port":5433}`, userID)
	token = token.WithContext(context.WithValue(token.Context(), callerKey, &Caller{ID: userID, Role: roleAdmin, APIToken: &apiTokenUse{ID: 1, TokenID: "pgclosed", Scope: apiTokenScopeManage}}))
	for name, request := range map[string]*http.Request{"session": session, "token": token} {
		recorder := httptest.NewRecorder()
		panel.handlePostgreSQLService(recorder, request)
		var body apiErrorBody
		if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil || recorder.Code != http.StatusConflict || body.Code != transport.PostgreSQLCopyClosedPanelCode || body.Error != pgCopyClosedWords {
			t.Fatalf("%s: %d %s", name, recorder.Code, recorder.Body.String())
		}
	}
	if asked != 0 {
		t.Fatalf("the closed copy asked the Agent %d times", asked)
	}
	var moves int
	database.GetDB().QueryRow(`SELECT COUNT(*) FROM postgresql_database_moves`).Scan(&moves)
	if moves != 0 {
		t.Fatalf("a refused copy recorded %d moves", moves)
	}
	rows, err := database.GetDB().Query(`SELECT action, details FROM audit_logs WHERE action LIKE 'postgresql.%' ORDER BY id`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	lines := 0
	for rows.Next() {
		var action, details string
		rows.Scan(&action, &details)
		lines++
		if action != "postgresql.database.copy.refused:shop — closed" || !strings.Contains(details, `"database":"shop"`) ||
			!strings.Contains(details, `"from":"port 5432"`) || !strings.Contains(details, `"to":"port 5433"`) || !strings.Contains(details, `"code":"PG_COPY_CLOSED"`) {
			t.Fatalf("audit = %q %s", action, details)
		}
	}
	if lines != 2 {
		t.Fatalf("audit lines = %d, want one per refusal", lines)
	}
	// A request of the wrong shape is still refused as such.
	recorder := pgCall(t, panel, http.MethodPost, pgServiceAPIPrefix+"moves", `{"database":"shop","source_port":5432,"target_port":5432}`, userID)
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("wrong shape: %d %s", recorder.Code, recorder.Body.String())
	}
}

// alpha.158: the Panel and the Agent say the same sentences, and the code
// that made the copy is called from no production code of the Panel.
func TestPGCopyClosedWordsMatchTheAgentAndTheOldCopyIsNotCalled(t *testing.T) {
	agent, err := os.ReadFile(filepath.Join("..", "agent", "pg_move.go"))
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range []string{
		"const pgCopyClosedWords = " + strconv.Quote(pgCopyClosedWords),
		"const pgMoveWayOn = " + strconv.Quote(pgMoveWayOn),
		"const pgDropSourceWayOn = " + strconv.Quote(pgDropSourceWayOn),
	} {
		if !strings.Contains(string(agent), line) {
			t.Fatalf("the Agent does not say %s", line)
		}
	}
	// No call and no use as a value (p.pgCopyToCluster as a method value, a
	// handler table): only its own definition names it. Comments are not code.
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	definitions := 0
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(file, func(node ast.Node) bool {
			switch node := node.(type) {
			case *ast.FuncDecl:
				if node.Name.Name == "pgCopyToCluster" {
					definitions++
					if node.Body != nil {
						ast.Inspect(node.Body, func(inner ast.Node) bool {
							if ident, ok := inner.(*ast.Ident); ok && ident.Name == "pgCopyToCluster" {
								t.Errorf("pgCopyToCluster names itself at %s", fset.Position(ident.Pos()))
							}
							return true
						})
					}
					return false
				}
			case *ast.Ident:
				if node.Name == "pgCopyToCluster" {
					t.Errorf("%s uses the closed pgCopyToCluster at %s", name, fset.Position(node.Pos()))
				}
			}
			return true
		})
	}
	if definitions != 1 {
		t.Fatalf("pgCopyToCluster is defined %d times, want 1", definitions)
	}
}

// alpha.158 review: removing the source is offered while the copy may already
// be in use (state switched, or a copied move CelikPanel has no record of), so
// its refusal never says "Remove the copy". For a proof without a record of the
// source's writes the Panel never decides by itself that the source is gone
// (its cluster list is capped, sorted and leaves templates out, so a source
// can look absent while it exists): the Agent IS asked, with an EMPTY
// expectation (a write mark of zeros, which the Agent never takes as proof),
// its refusal travels as PG_DROP_ + its code, and the move is recorded
// source_dropped only on the Agent's Dropped — also when the list would not
// have shown the source.
func TestPGRemovingTheSourceWithoutAWriteRecordNamesItsOwnWayOnAndRecordsARemovalMadeOnTheServer(t *testing.T) {
	const unknownWords = "the copy's proof counted no writes on the source, which cannot be told from statistics lost since, so whether shop on cluster 17/main was written after the copy cannot be proved; nothing was changed. " + pgDropSourceWayOn
	for _, setup := range []string{"switched", "unrecorded copied"} {
		t.Run(setup, func(t *testing.T) {
			panel, _, database, userID := newServiceStateAtomicPanel(t)
			sourceServer, databaseID := pgTestRecords(t, database.GetDB(), userID)
			clusters := pgTestClusters(true)
			pgStubAgent(t, &clusters)
			var answer transport.PostgreSQLDropResponse
			asked := 0
			dropPGThroughAgent = func(_ *Panel, _ context.Context, req transport.PostgreSQLDropRequest) (transport.PostgreSQLDropResponse, error) {
				asked++
				if req.Database != "shop" || req.Port != 5432 || req.KeepPort != 5433 || req.ExpectSource == nil {
					t.Fatalf("drop request = %+v", req)
				}
				if expect := *req.ExpectSource; expect.Writes != (transport.PostgreSQLWriteMark{}) || len(expect.Tables) != 0 || expect.TablesTotal != 0 {
					t.Fatalf("the expectation for a proof without write counters is not the empty one: %+v", expect)
				}
				return answer, nil
			}
			proof := transport.PostgreSQLCopyProof{Equal: true, TablesTotal: 1, Tables: []transport.PostgreSQLTableCount{{Schema: "public", Table: "orders", Source: 1, Target: 1}}, RolesCreated: []string{}, RolesKept: []string{}}
			moveID, targetServer := pgPlantEarlierMove(t, database.GetDB(), databaseID, sourceServer, proof)
			if setup == "switched" {
				if _, err := database.GetDB().Exec(`UPDATE postgresql_database_moves SET state = 'switched' WHERE id = ?`, moveID); err != nil {
					t.Fatal(err)
				}
				if _, err := database.GetDB().Exec(`UPDATE databases_v2 SET server_id = ? WHERE id = ?`, targetServer, databaseID); err != nil {
					t.Fatal(err)
				}
			} else if _, err := database.GetDB().Exec(`UPDATE postgresql_database_moves SET database_id = NULL WHERE id = ?`, moveID); err != nil {
				t.Fatal(err)
			}
			wantState := "switched"
			if setup != "switched" {
				wantState = "copied"
			}
			moves := pgServiceAPIPrefix + "moves/" + itoaTest(moveID)
			state := func() string {
				var state string
				database.GetDB().QueryRow(`SELECT state FROM postgresql_database_moves WHERE id = ?`, moveID).Scan(&state)
				return state
			}
			for i, step := range []struct {
				name        string
				listsSource bool
				answer      transport.PostgreSQLDropResponse
				code        string
			}{
				{"the source is there", true, transport.PostgreSQLDropResponse{ErrorCode: "SOURCE_UNKNOWN", Error: unknownWords}, "PG_DROP_SOURCE_UNKNOWN"},
				// The list is capped, sorted and leaves templates out: a source
				// it does not show may still exist, and only the Agent's exact
				// check decides.
				{"the list would not have shown the source", false, transport.PostgreSQLDropResponse{ErrorCode: "SOURCE_UNKNOWN", Error: unknownWords}, "PG_DROP_SOURCE_UNKNOWN"},
				{"the copy is gone", true, transport.PostgreSQLDropResponse{ErrorCode: "COPY_MISSING", Error: "cluster 18/main has no database shop, so the one on cluster 17/main is not dropped; nothing was changed"}, "PG_DROP_COPY_MISSING"},
				{"a cluster does not answer", true, transport.PostgreSQLDropResponse{ErrorCode: "CLUSTER_DOWN", Error: "both clusters must be running so the copy can be seen before the drop; nothing was changed"}, "PG_DROP_CLUSTER_DOWN"},
			} {
				if step.listsSource {
					clusters.Clusters[0].Databases = []string{"shop"}
				} else {
					clusters.Clusters[0].Databases = []string{}
				}
				answer = step.answer
				recorder := pgCall(t, panel, http.MethodPost, moves+"/drop-source", "", userID)
				var body struct {
					Code  string `json:"code"`
					Error string `json:"error"`
				}
				if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil || recorder.Code != http.StatusConflict || body.Code != step.code || body.Error != step.answer.Error {
					t.Fatalf("%s: %d %s", step.name, recorder.Code, recorder.Body.String())
				}
				if asked != i+1 {
					t.Fatalf("%s: the Agent was asked %d times, want %d", step.name, asked, i+1)
				}
				if step.code == "PG_DROP_SOURCE_UNKNOWN" && (!strings.HasSuffix(body.Error, pgDropSourceWayOn) || strings.Contains(strings.ToLower(body.Error), "remove the copy")) {
					t.Fatalf("%s: the refusal does not name the source's own way on: %s", step.name, body.Error)
				}
				if got := state(); got != wantState {
					t.Fatalf("%s: a refused removal changed the move to %s", step.name, got)
				}
			}
			// The administrator removed the source on the server and the Agent
			// sees it gone, with the copy there: Remove the source records it.
			clusters.Clusters[0].Databases = []string{}
			answer = transport.PostgreSQLDropResponse{Dropped: true}
			if recorder := pgCall(t, panel, http.MethodPost, moves+"/drop-source", "", userID); recorder.Code != http.StatusOK {
				t.Fatalf("recording a source removed on the server: %d %s", recorder.Code, recorder.Body.String())
			}
			if asked != 5 {
				t.Fatalf("the Agent was asked %d times, want 5", asked)
			}
			if got := state(); got != "source_dropped" {
				t.Fatalf("after the removal on the server: move %s", got)
			}
		})
	}
}

func TestPGRemovalPreviewRefusesWhileAClusterHoldsDatabases(t *testing.T) {
	simulation := removalSimulationFrom("postgresql", transport.ServiceRemovalPreviewResponse{State: "checked", HoldsDatabases: []string{"17/main: shop"}}, nil)
	if !simulation.Refuses || len(simulation.HoldsDatabases) != 1 {
		t.Fatalf("simulation = %+v", simulation)
	}
	simulation = removalSimulationFrom("postgresql", transport.ServiceRemovalPreviewResponse{State: "checked", DatabasesUnknown: []string{"16/main"}}, nil)
	if !simulation.Refuses {
		t.Fatalf("unknown = %+v", simulation)
	}
}

func itoaTest(n int) string {
	data, _ := json.Marshal(n)
	return string(data)
}
