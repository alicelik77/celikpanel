package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/rpc"
	"reflect"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

// The local sign-in rule of CelikPanel's PostgreSQL cluster on Arch (6 Dec
// 2026): the change made on the server leaves one activity line, at the time
// the Agent made it, whoever brings it; the administrator's Try again leaves
// one line per press; the hourly round tries only what is due; CelikPanel's
// own account is opened only when the change is about to run (third fix
// round).

func pgLocalAuthAuditRows(t *testing.T, panel *Panel) []string {
	t.Helper()
	rows, err := panel.db.GetDB().Query(`SELECT action || '|' || COALESCE(user_id, 0) || '|' || created_at || '|' || COALESCE(details, '') FROM audit_logs WHERE action LIKE 'postgresql.local_auth.%' OR action LIKE 'mariadb.first_run_defaults.%' OR action LIKE 'side_doors.reclose%' ORDER BY id`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var row string
		if err := rows.Scan(&row); err != nil {
			t.Fatal(err)
		}
		out = append(out, row)
	}
	return out
}

// forgetPGLocalAuthAudited stands for a new Panel process: what it wrote
// before is only in the table.
func forgetPGLocalAuthAudited(t *testing.T) {
	t.Helper()
	forget := func() {
		pgLocalAuthAudited.Range(func(key, _ any) bool { pgLocalAuthAudited.Delete(key); return true })
	}
	forget()
	t.Cleanup(forget)
}

func TestPGLocalAuthDoor(t *testing.T) {
	change := &transport.PostgreSQLLocalAuth{State: transport.PostgreSQLLocalAuthChanged}
	for _, tc := range []struct {
		answer, change *transport.PostgreSQLLocalAuth
		closed         bool
		state          string
	}{
		{nil, nil, false, ""},
		{nil, change, true, ""},
		{change, change, true, "changed"},
		{&transport.PostgreSQLLocalAuth{State: transport.PostgreSQLLocalAuthFailed}, nil, false, "failed"},
		{&transport.PostgreSQLLocalAuth{State: transport.PostgreSQLLocalAuthOwnerRestored}, change, false, "owner_restored"},
	} {
		if closed, state := pgLocalAuthDoor(tc.answer, tc.change); closed != tc.closed || state != tc.state {
			t.Errorf("%+v %+v: (%v, %q), want (%v, %q)", tc.answer, tc.change, closed, state, tc.closed, tc.state)
		}
	}
}

func TestPGLocalAuthChangeLeavesOneActivityLineAtTheTimeItWasMade(t *testing.T) {
	forgetPGLocalAuthAudited(t)
	panel, _, _, _ := newServiceStateAtomicPanel(t)
	change := &transport.PostgreSQLLocalAuth{State: transport.PostgreSQLLocalAuthChanged, Path: "/var/lib/postgres/data/pg_hba.conf",
		HostMethod: "scram-sha-256", Backup: "pg_hba.conf.celikpanel-backup-20261206T030000Z", At: "2026-12-06T03:00:00Z", Admin: "postgres"}
	panel.auditPGLocalAuth(auditRecord{}, change, true)
	// The step's answer and the hourly read bring the same change: once.
	panel.auditPGLocalAuth(auditRecord{}, change, true)
	panel.auditPGLocalAuth(auditRecord{}, &transport.PostgreSQLLocalAuth{State: transport.PostgreSQLLocalAuthOwner, Path: change.Path, Line: 3}, true)
	panel.auditPGLocalAuth(auditRecord{}, &transport.PostgreSQLLocalAuth{State: transport.PostgreSQLLocalAuthPending, Path: change.Path}, true)
	panel.auditPGLocalAuth(auditRecord{}, nil, true)
	rows := pgLocalAuthAuditRows(t, panel)
	// Fourth review, M1: the line names the administrator role as its target
	// and says what jobs that signed in without a password need. Fifth
	// review, M1: over the local socket, and the remedy split by job.
	if len(rows) != 1 || !strings.HasPrefix(rows[0], "postgresql.local_auth.changed:postgres|0|2026-12-06 03:00:00|") ||
		!strings.Contains(rows[0], "scram-sha-256") || !strings.Contains(rows[0], change.Path) || !strings.Contains(rows[0], change.Backup) ||
		!strings.Contains(rows[0], "sudo -u postgres psql") || !strings.Contains(rows[0], "over the local socket PostgreSQL's administrator postgres signs in only as the postgres system account") ||
		!strings.Contains(rows[0], "runs a job that signed in as postgres as that system account and gives any other job or program that signed in without a password its user's password") ||
		strings.Contains(rows[0], "on this server only") || strings.Contains(rows[0], "or runs it as") {
		t.Fatalf("rows = %q", rows)
	}
	// A new Panel process (or a database put back by a return to the previous
	// release, which then lacks the line) reads the change again: written only
	// when the table does not hold it.
	forgetPGLocalAuthAudited(t)
	panel.auditPGLocalAuth(auditRecord{}, change, true)
	if rows := pgLocalAuthAuditRows(t, panel); len(rows) != 1 {
		t.Fatalf("after a restart: rows = %q", rows)
	}
	forgetPGLocalAuthAudited(t)
	if _, err := panel.db.GetDB().Exec(`DELETE FROM audit_logs WHERE action LIKE 'postgresql.local_auth.changed%'`); err != nil {
		t.Fatal(err)
	}
	panel.auditPGLocalAuth(auditRecord{}, change, true)
	if rows := pgLocalAuthAuditRows(t, panel); len(rows) != 1 || !strings.Contains(rows[0], "|2026-12-06 03:00:00|") {
		t.Fatalf("a missed line: rows = %q", rows)
	}

	// A failure met again by the automatic step keeps its first time: one line.
	failure := &transport.PostgreSQLLocalAuth{State: transport.PostgreSQLLocalAuthFailed, Path: change.Path, Code: transport.PostgreSQLLocalAuthCodeNoPassword,
		Names: []string{"app"}, Detail: "database users that can sign in have no password; nothing was changed", At: "2026-12-06T02:00:00Z"}
	panel.auditPGLocalAuth(auditRecord{}, failure, true)
	panel.auditPGLocalAuth(auditRecord{}, failure, true)
	rows = pgLocalAuthAuditRows(t, panel)
	if len(rows) != 2 || !strings.HasPrefix(rows[1], "postgresql.local_auth.failed|0|2026-12-06 02:00:00|") ||
		!strings.Contains(rows[1], `"code":"nopassword_roles"`) || !strings.Contains(rows[1], `"app"`) {
		t.Fatalf("rows = %q", rows)
	}
	later := *failure
	later.At = "2026-12-06T05:00:00Z"
	panel.auditPGLocalAuth(auditRecord{}, &later, true)
	if rows := pgLocalAuthAuditRows(t, panel); len(rows) != 3 {
		t.Fatalf("a new failure: rows = %q", rows)
	}
}

func TestMariaDBFirstRunDefaultsLeaveActivityLines(t *testing.T) {
	panel, _, _, _ := newServiceStateAtomicPanel(t)
	panel.auditMariaDBFirstRun(nil)
	panel.auditMariaDBFirstRun(&transport.MariaDBFirstRunDefaults{Removed: []string{"PUBLIC on test", "''@'localhost'"}, Detail: "MariaDB refused: ''@'arch1': ERROR 1227"})
	rows := pgLocalAuthAuditRows(t, panel)
	if len(rows) != 2 || !strings.HasPrefix(rows[0], "mariadb.first_run_defaults.removed|0|") || !strings.Contains(rows[0], "PUBLIC on test") ||
		!strings.HasPrefix(rows[1], "mariadb.first_run_defaults.failed|0|") || !strings.Contains(rows[1], "ERROR 1227") {
		t.Fatalf("rows = %q", rows)
	}
}

// The hourly round tries the step only when the read says it is due, as its
// own automatic try.
func TestPGLocalAuthHourlyRoundTriesOnlyWhatIsDue(t *testing.T) {
	forgetPGLocalAuthAudited(t)
	panel, _, _, _ := newServiceStateAtomicPanel(t)
	saved, savedQuiet := closeSideDoorsThroughAgent, backgroundHostQuiet
	t.Cleanup(func() { closeSideDoorsThroughAgent, backgroundHostQuiet = saved, savedQuiet })
	backgroundHostQuiet = func(*Panel, context.Context) bool { return true }
	var asked []string
	closeSideDoorsThroughAgent = func(_ *Panel, _ context.Context, reclose, version string) (transport.SideDoorsResponse, error) {
		asked = append(asked, reclose+":"+version)
		change := &transport.PostgreSQLLocalAuth{State: transport.PostgreSQLLocalAuthChanged, Path: "/var/lib/postgres/data/pg_hba.conf", HostMethod: "md5", At: "2026-12-06T04:00:00Z"}
		return transport.SideDoorsResponse{PGLocalAuth: change, PGLocalAuthChange: change}, nil
	}
	for _, state := range []*transport.PostgreSQLLocalAuth{
		nil,
		{State: transport.PostgreSQLLocalAuthFailed, Code: transport.PostgreSQLLocalAuthCodeNoPassword},
		{State: transport.PostgreSQLLocalAuthFailed, Code: transport.PostgreSQLLocalAuthCodeAdminRole, Names: []string{"pgadmin"}},
		{State: transport.PostgreSQLLocalAuthOwner, Line: 3},
		{State: transport.PostgreSQLLocalAuthOwnerRestored},
		{State: transport.PostgreSQLLocalAuthUnknown, Code: transport.PostgreSQLLocalAuthCodePGDown},
	} {
		panel.retryPGLocalAuthIfDue(state)
	}
	if len(asked) != 0 {
		t.Fatalf("asked = %q, want nothing", asked)
	}
	panel.retryPGLocalAuthIfDue(&transport.PostgreSQLLocalAuth{State: transport.PostgreSQLLocalAuthPending, Retry: true})
	panel.retryPGLocalAuthIfDue(&transport.PostgreSQLLocalAuth{State: transport.PostgreSQLLocalAuthFailed, Code: transport.PostgreSQLLocalAuthCodePGDown, Retry: true})
	if !reflect.DeepEqual(asked, []string{"pg_local_auth_auto:", "pg_local_auth_auto:"}) {
		t.Fatalf("asked = %q", asked)
	}
	// The change both tries brought is one activity line.
	if rows := pgLocalAuthAuditRows(t, panel); len(rows) != 1 || !strings.HasPrefix(rows[0], "postgresql.local_auth.changed|0|2026-12-06 04:00:00|") {
		t.Fatalf("rows = %q", rows)
	}
}

// Third fix round (decisions 3 and 5): asked, CelikPanel opens its own
// account on this machine's PostgreSQL records in use that have none, with an
// activity line for each, and sends every such record's credential (the
// administrator's own included) for the Agent's check; remote and retired
// records are not sent, and a second call opens nothing.
func TestPGLocalAccountsOpensTheAccountWhereNoneAndSendsEveryLocalRecord(t *testing.T) {
	agent := &databaseAdminAccountAgent{services: adminAccountServices()}
	panel, database := newDatabaseAdminAccountFixture(t, agent)
	db := database.GetDB()
	var pgType int
	if err := db.QueryRow(`SELECT id FROM database_server_types WHERE name = 'postgresql'`).Scan(&pgType); err != nil {
		t.Fatal(err)
	}
	typed, err := panel.secrets.Encrypt("typed-by-the-administrator")
	if err != nil {
		t.Fatal(err)
	}
	for _, statement := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO database_servers (id, subscription_id, type_id, name, host, port, version, status) VALUES (9941, ?, ?, 'PostgreSQL', '127.0.0.1', 5432, '18', 'active')`, []any{adminAccountSubscriptionID, pgType}},
		{`INSERT INTO database_servers (id, subscription_id, type_id, name, host, port, version, status, admin_username, root_password_encrypted) VALUES (9942, ?, ?, 'Reports', 'localhost', 5432, '18', 'active', 'postgres', ?)`, []any{adminAccountSubscriptionID, pgType, typed}},
		{`INSERT INTO database_servers (id, subscription_id, type_id, name, host, port, version, status, admin_username, root_password_encrypted) VALUES (9943, ?, ?, 'Elsewhere', '198.51.100.9', 5432, '18', 'active', 'app', ?)`, []any{adminAccountSubscriptionID, pgType, typed}},
		{`INSERT INTO database_servers (id, subscription_id, type_id, name, host, port, version, status) VALUES (9944, ?, ?, 'Old', '127.0.0.1', 5433, '18', 'retired')`, []any{adminAccountSubscriptionID, pgType}},
		// Fourth review, L2: a record that names no host reaches PostgreSQL
		// over the local socket.
		{`INSERT INTO database_servers (id, subscription_id, type_id, name, host, port, version, status, admin_username, root_password_encrypted) VALUES (9945, ?, ?, 'Socket', '', 5432, '18', 'active', 'postgres', ?)`, []any{adminAccountSubscriptionID, pgType, typed}},
	} {
		if _, err := db.Exec(statement.sql, statement.args...); err != nil {
			t.Fatal(err)
		}
	}
	ctx := context.Background()
	got := pgLocalAccounts(panel, ctx)
	if got == nil || !got.Ready || len(agent.provisioned) != 1 || agent.provisioned[0].Engine != "postgresql" {
		t.Fatalf("accounts = %+v, provisioned %d", got, len(agent.provisioned))
	}
	opened := agent.provisioned[0].Password
	want := []transport.PGLocalRecord{
		{Name: "PostgreSQL", Role: transport.DatabaseAdminAccountName, Password: opened, Host: "127.0.0.1", Port: 5432},
		{Name: "Reports", Role: "postgres", Password: "typed-by-the-administrator", Host: "localhost", Port: 5432},
		{Name: "Socket", Role: "postgres", Password: "typed-by-the-administrator", Port: 5432, Socket: true},
	}
	if !reflect.DeepEqual(got.Records, want) {
		t.Fatalf("records = %+v, want %+v", got.Records, want)
	}
	countOpened := func() int {
		t.Helper()
		var n int
		if err := db.QueryRow(`SELECT COUNT(*) FROM audit_logs WHERE action = 'database.admin_account.provision:PostgreSQL' AND resource_type = 'database_server' AND resource_id = 9941 AND details LIKE '%"automatic":true%'`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if n := countOpened(); n != 1 {
		t.Fatalf("activity lines of the opening = %d, want 1", n)
	}
	// Asked again: nothing to open, no new line, the same records.
	again := pgLocalAccounts(panel, ctx)
	if again == nil || !again.Ready || len(agent.provisioned) != 1 || countOpened() != 1 || !reflect.DeepEqual(again.Records, want) {
		t.Fatalf("second call = %+v, provisioned %d, lines %d", again, len(agent.provisioned), countOpened())
	}
	// The opening refused: not ready, with the reason.
	agent.refuse = "role \"celikpanel\" could not be created"
	if _, err := db.Exec(`UPDATE database_servers SET admin_username = NULL, root_password_encrypted = NULL WHERE id = 9941`); err != nil {
		t.Fatal(err)
	}
	// Fourth review, L5: the record without an account is sent as such, with
	// its port, so the Agent judges it only on its own cluster's port.
	refused := pgLocalAccounts(panel, ctx)
	if refused == nil || refused.Ready || !strings.Contains(refused.Detail, "could not open its own account") || len(refused.Records) != 3 ||
		!reflect.DeepEqual(refused.Records[0], transport.PGLocalRecord{Name: "PostgreSQL", Port: 5432, Unopened: true}) {
		t.Fatalf("refused = %+v", refused)
	}
	// The records cannot be read: no word, so the step changes nothing and
	// the hourly round tries again (never a failure only a press clears).
	gone, cancel := context.WithCancel(ctx)
	cancel()
	if unread := pgLocalAccounts(panel, gone); unread != nil {
		t.Fatalf("records not read: %+v, want no word", unread)
	}
	// Fifth review, N7: the Agent does not answer the opening (its socket
	// refuses the dial): no word either, so the answer stays pending with no
	// failure line and the hourly round tries again.
	panel.agentClient = transport.NewReconnectingClientWithContextConnector(nil, func(context.Context) (*rpc.Client, error) {
		return nil, refusedAgentDial(syscall.ENOENT)
	})
	if unanswered := pgLocalAccounts(panel, ctx); unanswered != nil {
		t.Fatalf("the Agent did not answer the opening: %+v, want no word", unanswered)
	}
	if rows := pgLocalAuthAuditRows(t, panel); len(rows) != 0 || countOpened() != 1 {
		t.Fatalf("the Agent did not answer the opening: rows %q, opening lines %d", rows, countOpened())
	}
}

// sideDoorsTwoCallAgent answers the side doors step: NeedsAccounts (first)
// until the Panel sends its accounts.
type sideDoorsTwoCallAgent struct {
	*standaloneRenewalAgent
	mu       sync.Mutex
	requests []transport.SideDoorsRequest
	first    *transport.PostgreSQLLocalAuth
}

func (a *sideDoorsTwoCallAgent) HostPlatform(_ *transport.Empty, out *transport.HostPlatformResponse) error {
	*out = debianPolicyTestIdentity()
	return nil
}

func (a *sideDoorsTwoCallAgent) CloseSideDoorsV1(req *transport.SideDoorsRequest, resp *transport.SideDoorsResponse) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.requests = append(a.requests, *req)
	if req.PGAccounts == nil {
		*resp = transport.SideDoorsResponse{State: &transport.SideDoorsState{}, PGLocalAuth: a.first}
		return nil
	}
	change := &transport.PostgreSQLLocalAuth{State: transport.PostgreSQLLocalAuthChanged, Path: "/var/lib/postgres/data/pg_hba.conf", At: "2026-12-06T03:00:00Z"}
	*resp = transport.SideDoorsResponse{PGLocalAuth: change, PGLocalAuthChange: change}
	return nil
}

// Third fix round, decision 3 (review 3, M1): the Panel opens its own account
// only when the Agent answers, inside the same job, that the change is about
// to run; then it asks again with the accounts, in the same binding (the
// press stays a press, the start and the hourly round an automatic try).
func TestSideDoorsStepAsksForTheAccountsOnlyWhenTheChangeIsAboutToRun(t *testing.T) {
	saved := pgLocalAccounts
	t.Cleanup(func() { pgLocalAccounts = saved })
	needs := &transport.PostgreSQLLocalAuth{State: transport.PostgreSQLLocalAuthPending, Path: "/var/lib/postgres/data/pg_hba.conf", Retry: true, NeedsAccounts: true}
	for _, tc := range []struct {
		name      string
		reclose   string
		first     *transport.PostgreSQLLocalAuth
		accounts  *transport.PGLocalAccounts
		second    string
		wantState string
	}{
		{"the start step", "", needs, &transport.PGLocalAccounts{Ready: true}, transport.SideDoorsReClosePGLocalAuthAuto, transport.PostgreSQLLocalAuthChanged},
		{"the hourly round", transport.SideDoorsReClosePGLocalAuthAuto, needs, &transport.PGLocalAccounts{Ready: true}, transport.SideDoorsReClosePGLocalAuthAuto, transport.PostgreSQLLocalAuthChanged},
		{"the press", transport.SideDoorsReClosePGLocalAuth, needs, &transport.PGLocalAccounts{Ready: true}, transport.SideDoorsReClosePGLocalAuth, transport.PostgreSQLLocalAuthChanged},
		{"nothing to change", "", nil, &transport.PGLocalAccounts{Ready: true}, "", ""},
		{"the owner's file", "", &transport.PostgreSQLLocalAuth{State: transport.PostgreSQLLocalAuthOwner, Line: 3}, &transport.PGLocalAccounts{Ready: true}, "", transport.PostgreSQLLocalAuthOwner},
		{"a failure", transport.SideDoorsReClosePGLocalAuth, &transport.PostgreSQLLocalAuth{State: transport.PostgreSQLLocalAuthFailed, Code: transport.PostgreSQLLocalAuthCodeSockets}, &transport.PGLocalAccounts{Ready: true}, "", transport.PostgreSQLLocalAuthFailed},
		{"another door", transport.SideDoorsReCloseAt, needs, &transport.PGLocalAccounts{Ready: true}, "", transport.PostgreSQLLocalAuthPending},
		{"no word on the accounts", "", needs, nil, "", transport.PostgreSQLLocalAuthPending},
	} {
		agent := &sideDoorsTwoCallAgent{standaloneRenewalAgent: &standaloneRenewalAgent{standaloneFailureFinishAgent: &standaloneFailureFinishAgent{}}, first: tc.first}
		panel := newPolicyDispatchTestPanel(t, agent)
		asked := 0
		pgLocalAccounts = func(*Panel, context.Context) *transport.PGLocalAccounts {
			asked++
			return tc.accounts
		}
		response, err := closeSideDoorsThroughAgent(panel, context.Background(), tc.reclose, "")
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		wantCalls, wantAsked := 1, 0
		if tc.second != "" {
			wantCalls, wantAsked = 2, 1
		} else if tc.first != nil && tc.first.NeedsAccounts && tc.reclose != transport.SideDoorsReCloseAt {
			wantAsked = 1
		}
		if len(agent.requests) != wantCalls || asked != wantAsked {
			t.Fatalf("%s: %d calls, accounts asked %d times; want %d and %d", tc.name, len(agent.requests), asked, wantCalls, wantAsked)
		}
		if agent.requests[0].PGAccounts != nil || agent.requests[0].ReClose != tc.reclose {
			t.Fatalf("%s: first call = %+v", tc.name, agent.requests[0])
		}
		if tc.second != "" {
			second := agent.requests[1]
			if second.ReClose != tc.second || second.PGAccounts == nil || second.MutationRequestID != agent.requests[0].MutationRequestID || second.MutationRequestID == "" {
				t.Fatalf("%s: second call = %+v", tc.name, second)
			}
		}
		state := ""
		if response.PGLocalAuth != nil {
			state = response.PGLocalAuth.State
		}
		if state != tc.wantState {
			t.Fatalf("%s: answer = %+v, want %q", tc.name, response.PGLocalAuth, tc.wantState)
		}
	}
}

// Third fix round (review 3, L5): MariaDB's first-run step that has not
// finished is run again by the hourly round, as its own automatic try; a
// lasting failure is one activity line; databases called test or test_…
// that hold tables are named in the line of the removal.
func TestMariaDBFirstRunHourlyRoundAndOneLinePerFailure(t *testing.T) {
	forgetPGLocalAuthAudited(t)
	panel, _, _, _ := newServiceStateAtomicPanel(t)
	saved, savedQuiet := closeSideDoorsThroughAgent, backgroundHostQuiet
	t.Cleanup(func() { closeSideDoorsThroughAgent, backgroundHostQuiet = saved, savedQuiet })
	backgroundHostQuiet = func(*Panel, context.Context) bool { return true }
	var asked []string
	closeSideDoorsThroughAgent = func(_ *Panel, _ context.Context, reclose, version string) (transport.SideDoorsResponse, error) {
		asked = append(asked, reclose+":"+version)
		return transport.SideDoorsResponse{MariaDBFirstRun: &transport.MariaDBFirstRunDefaults{Detail: "MariaDB refused: FLUSH PRIVILEGES: ERROR 1227", At: "2026-12-06T03:00:00Z"}}, nil
	}
	panel.retryMariaDBFirstRunIfDue(false)
	if len(asked) != 0 {
		t.Fatalf("asked = %q, want nothing", asked)
	}
	panel.retryMariaDBFirstRunIfDue(true)
	panel.retryMariaDBFirstRunIfDue(true)
	if !reflect.DeepEqual(asked, []string{"mariadb_first_run_auto:", "mariadb_first_run_auto:"}) {
		t.Fatalf("asked = %q", asked)
	}
	// A new Panel process brings the same failure again (a start).
	forgetPGLocalAuthAudited(t)
	panel.auditMariaDBFirstRun(&transport.MariaDBFirstRunDefaults{Detail: "MariaDB refused: FLUSH PRIVILEGES: ERROR 1227", At: "2026-12-06T03:00:00Z"})
	rows := pgLocalAuthAuditRows(t, panel)
	if len(rows) != 1 || !strings.HasPrefix(rows[0], "mariadb.first_run_defaults.failed|0|2026-12-06 03:00:00|") {
		t.Fatalf("rows = %q, want one line at the first time", rows)
	}
	panel.auditMariaDBFirstRun(&transport.MariaDBFirstRunDefaults{Removed: []string{"PUBLIC on test"}, Left: []string{"elsewhere"},
		TestDatabases: []string{"test", "test_blog", "test_shop"}, TestMore: 2})
	rows = pgLocalAuthAuditRows(t, panel)
	if len(rows) != 2 || !strings.HasPrefix(rows[1], "mariadb.first_run_defaults.removed_test_used:test,test_blog,test_shop,+2|0|") ||
		!strings.Contains(rows[1], `"test_databases":["test","test_blog","test_shop"]`) || !strings.Contains(rows[1], `"left_hosts":["elsewhere"]`) {
		t.Fatalf("rows = %q", rows)
	}
}

func TestPGLocalAuthTryAgainIsTheAdministratorsAndSaysWhatItIsAbout(t *testing.T) {
	forgetPGLocalAuthAudited(t)
	restartPanelProcess(t)
	t.Cleanup(func() { restartPanelProcess(t) })
	panel, _, _, userID := newServiceStateAtomicPanel(t)
	saved := closeSideDoorsThroughAgent
	t.Cleanup(func() { closeSideDoorsThroughAgent = saved })

	failure := &transport.PostgreSQLLocalAuth{State: transport.PostgreSQLLocalAuthFailed, Path: "/var/lib/postgres/data/pg_hba.conf",
		Code: transport.PostgreSQLLocalAuthCodeNoPassword, Names: []string{"app"}, Detail: "database users that can sign in have no password; nothing was changed", At: "2026-12-06T02:00:00Z"}
	change := &transport.PostgreSQLLocalAuth{State: transport.PostgreSQLLocalAuthChanged, Path: "/var/lib/postgres/data/pg_hba.conf", HostMethod: "md5", At: "2026-12-06T03:00:00Z"}
	answers := []struct {
		response transport.SideDoorsResponse
		err      error
	}{
		{response: transport.SideDoorsResponse{State: &transport.SideDoorsState{Scope: transport.SideDoorsScopeReClose}, PGLocalAuth: failure}},
		{err: errors.New("the server could not be reached")},
		{response: transport.SideDoorsResponse{State: &transport.SideDoorsState{Scope: transport.SideDoorsScopeReClose}, PGLocalAuth: change, PGLocalAuthChange: change}},
	}
	var asked []string
	closeSideDoorsThroughAgent = func(_ *Panel, _ context.Context, reclose, version string) (transport.SideDoorsResponse, error) {
		asked = append(asked, reclose+":"+version)
		answer := answers[0]
		answers = answers[1:]
		return answer.response, answer.err
	}
	press := func() sideDoorsReclose {
		t.Helper()
		recorder := httptest.NewRecorder()
		panel.handleSideDoorsReClose(recorder, serviceStateAtomicRequest(http.MethodPost, "/api/v1/metrics/side-doors/reclose", `{"target":"pg_local_auth","version":"x"}`, userID))
		if recorder.Code != http.StatusAccepted {
			t.Fatalf("press: %d %s", recorder.Code, recorder.Body.String())
		}
		deadline := time.Now().Add(5 * time.Second)
		for sideDoorsRecloseStatus().Running && time.Now().Before(deadline) {
			time.Sleep(10 * time.Millisecond)
		}
		recorder = httptest.NewRecorder()
		panel.handleSideDoorsReClose(recorder, serviceStateAtomicRequest(http.MethodGet, "/api/v1/metrics/side-doors/reclose", "", userID))
		var status sideDoorsReclose
		if recorder.Code != http.StatusOK || json.Unmarshal(recorder.Body.Bytes(), &status) != nil {
			t.Fatalf("read: %d %s", recorder.Code, recorder.Body.String())
		}
		return status
	}

	if status := press(); status.Closed || status.Running || status.Target != "pg_local_auth" || status.State != "failed" {
		t.Fatalf("refused: %+v", status)
	}
	if status := press(); status.Closed || status.ErrorKind != sideDoorsRecloseNotRun {
		t.Fatalf("not run: %+v", status)
	}
	if status := press(); !status.Closed || status.State != "changed" {
		t.Fatalf("changed: %+v", status)
	}
	// Only that door, with no version.
	if strings.Join(asked, ",") != "pg_local_auth:,pg_local_auth:,pg_local_auth:" {
		t.Fatalf("asked = %q", asked)
	}
	// Each press leaves one line about local sign-ins, the administrator's;
	// the change the third press brought twice (its answer and the record) is
	// one line.
	rows := pgLocalAuthAuditRows(t, panel)
	want := []string{"postgresql.local_auth.failed|", "postgresql.local_auth.failed|", "postgresql.local_auth.changed|"}
	if len(rows) != len(want) {
		t.Fatalf("rows = %q", rows)
	}
	for i, prefix := range want {
		if !strings.HasPrefix(rows[i], prefix) || !strings.Contains(rows[i], `"automatic":false`) {
			t.Fatalf("row %d = %q, want %s…", i, rows[i], prefix)
		}
		if !strings.HasPrefix(rows[i], prefix+itoaForTest(userID)+"|") {
			t.Fatalf("row %d = %q is not the administrator's (%d)", i, rows[i], userID)
		}
	}
	if !strings.Contains(rows[0], `"code":"nopassword_roles"`) {
		t.Fatalf("row 0 = %q does not say why", rows[0])
	}
}
