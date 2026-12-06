package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

// The local sign-in rule of CelikPanel's PostgreSQL cluster on Arch (6 Dec
// 2026): the change made on the server leaves one activity line, at the time
// the Agent made it, whoever brings it; the administrator's Try again leaves
// one line per press; the hourly round tries only what is due; CelikPanel's
// own account is opened first.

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
		HostMethod: "scram-sha-256", Backup: "pg_hba.conf.celikpanel-backup-20261206T030000Z", At: "2026-12-06T03:00:00Z"}
	panel.auditPGLocalAuth(auditRecord{}, change, true)
	// The step's answer and the hourly read bring the same change: once.
	panel.auditPGLocalAuth(auditRecord{}, change, true)
	panel.auditPGLocalAuth(auditRecord{}, &transport.PostgreSQLLocalAuth{State: transport.PostgreSQLLocalAuthOwner, Path: change.Path, Line: 3}, true)
	panel.auditPGLocalAuth(auditRecord{}, &transport.PostgreSQLLocalAuth{State: transport.PostgreSQLLocalAuthPending, Path: change.Path}, true)
	panel.auditPGLocalAuth(auditRecord{}, nil, true)
	rows := pgLocalAuthAuditRows(t, panel)
	if len(rows) != 1 || !strings.HasPrefix(rows[0], "postgresql.local_auth.changed|0|2026-12-06 03:00:00|") ||
		!strings.Contains(rows[0], "scram-sha-256") || !strings.Contains(rows[0], change.Path) || !strings.Contains(rows[0], change.Backup) ||
		!strings.Contains(rows[0], "sudo -u postgres psql") {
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
	if _, err := panel.db.GetDB().Exec(`DELETE FROM audit_logs WHERE action = 'postgresql.local_auth.changed'`); err != nil {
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

// CelikPanel's own account: only this machine's PostgreSQL records in use
// without it are opened; other families send no word.
func TestPGLocalAccountsListsThisMachinesRecordsWithoutTheAccount(t *testing.T) {
	f := newAccountsFixture(t)
	var pgType int
	if err := f.panel.db.GetDB().QueryRow(`SELECT id FROM database_server_types WHERE name = 'postgresql'`).Scan(&pgType); err != nil {
		t.Fatal(err)
	}
	f.exec(t, `INSERT INTO database_servers (id, subscription_id, type_id, name, host, port, admin_username) VALUES (9931, 9802, ?, 'local-with', '127.0.0.1', 5432, 'celikpanel')`, pgType)
	f.exec(t, `INSERT INTO database_servers (id, subscription_id, type_id, name, host, port) VALUES (9932, 9802, ?, 'remote', '198.51.100.9', 5432)`, pgType)
	ctx := context.Background()
	if got, err := f.panel.localPGRecordsWithoutAccount(ctx); err != nil || len(got) != 0 {
		t.Fatalf("records = %v (%v), want none", got, err)
	}
	f.panel.pkgFamilyMu.Lock()
	f.panel.pkgFamilyVal = "pacman"
	f.panel.pkgFamilyMu.Unlock()
	if got := pgLocalAccounts(f.panel, ctx); got == nil || !got.Ready {
		t.Fatalf("nothing to open: %+v, want ready", got)
	}
	f.exec(t, `INSERT INTO database_servers (id, subscription_id, type_id, name, host, port) VALUES (9933, 9802, ?, 'local-without', 'localhost', 5432)`, pgType)
	if got, err := f.panel.localPGRecordsWithoutAccount(ctx); err != nil || !reflect.DeepEqual(got, []int{9802}) {
		t.Fatalf("records = %v (%v), want [9802]", got, err)
	}
	f.panel.pkgFamilyMu.Lock()
	f.panel.pkgFamilyVal = "apt"
	f.panel.pkgFamilyMu.Unlock()
	if got := pgLocalAccounts(f.panel, ctx); got != nil {
		t.Fatalf("another family: %+v, want no word", got)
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
