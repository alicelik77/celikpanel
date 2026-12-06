package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

// The local sign-in rule of CelikPanel's PostgreSQL cluster on Arch (6 Dec
// 2026): the step after a start and the administrator's Try again leave one
// activity line each, and nothing else is kept.

func pgLocalAuthAuditRows(t *testing.T, panel *Panel) []string {
	t.Helper()
	rows, err := panel.db.GetDB().Query(`SELECT action || '|' || COALESCE(user_id, 0) || '|' || COALESCE(details, '') FROM audit_logs WHERE action LIKE 'postgresql.local_auth.%' OR action LIKE 'side_doors.reclose%' ORDER BY id`)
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

func TestPGLocalAuthDoor(t *testing.T) {
	for _, tc := range []struct {
		answer *transport.PostgreSQLLocalAuth
		closed bool
		state  string
	}{
		{nil, true, ""},
		{&transport.PostgreSQLLocalAuth{State: transport.PostgreSQLLocalAuthChanged}, true, "changed"},
		{&transport.PostgreSQLLocalAuth{State: transport.PostgreSQLLocalAuthFailed}, false, "failed"},
		{&transport.PostgreSQLLocalAuth{State: transport.PostgreSQLLocalAuthOwner}, false, "owner"},
	} {
		if closed, state := pgLocalAuthDoor(tc.answer); closed != tc.closed || state != tc.state {
			t.Errorf("%+v: (%v, %q), want (%v, %q)", tc.answer, closed, state, tc.closed, tc.state)
		}
	}
}

func TestPGLocalAuthStepAfterAStartLeavesOneActivityLine(t *testing.T) {
	panel, _, _, _ := newServiceStateAtomicPanel(t)
	panel.auditPGLocalAuth(auditRecord{}, &transport.PostgreSQLLocalAuth{State: transport.PostgreSQLLocalAuthChanged,
		Path: "/var/lib/postgres/data/pg_hba.conf", HostMethod: "scram-sha-256"}, true)
	panel.auditPGLocalAuth(auditRecord{}, &transport.PostgreSQLLocalAuth{State: transport.PostgreSQLLocalAuthOwner, Path: "/var/lib/postgres/data/pg_hba.conf", Line: 3}, true)
	panel.auditPGLocalAuth(auditRecord{}, nil, true)
	rows := pgLocalAuthAuditRows(t, panel)
	if len(rows) != 1 || !strings.HasPrefix(rows[0], "postgresql.local_auth.changed|0|") ||
		!strings.Contains(rows[0], "scram-sha-256") || !strings.Contains(rows[0], "/var/lib/postgres/data/pg_hba.conf") {
		t.Fatalf("rows = %q", rows)
	}
	panel.auditPGLocalAuth(auditRecord{}, &transport.PostgreSQLLocalAuth{State: transport.PostgreSQLLocalAuthFailed, Path: "/var/lib/postgres/data/pg_hba.conf", Detail: "PostgreSQL did not answer"}, true)
	rows = pgLocalAuthAuditRows(t, panel)
	if len(rows) != 2 || !strings.HasPrefix(rows[1], "postgresql.local_auth.failed|0|") || !strings.Contains(rows[1], "PostgreSQL did not answer") {
		t.Fatalf("rows = %q", rows)
	}
}

func TestPGLocalAuthTryAgainIsTheAdministratorsAndSaysWhatItIsAbout(t *testing.T) {
	restartPanelProcess(t)
	t.Cleanup(func() { restartPanelProcess(t) })
	panel, _, _, userID := newServiceStateAtomicPanel(t)
	saved := closeSideDoorsThroughAgent
	t.Cleanup(func() { closeSideDoorsThroughAgent = saved })

	answers := []struct {
		response transport.SideDoorsResponse
		err      error
	}{
		{response: transport.SideDoorsResponse{State: &transport.SideDoorsState{Scope: transport.SideDoorsScopeReClose},
			PGLocalAuth: &transport.PostgreSQLLocalAuth{State: transport.PostgreSQLLocalAuthFailed, Path: "/var/lib/postgres/data/pg_hba.conf", Detail: "PostgreSQL did not answer"}}},
		{err: errors.New("the server could not be reached")},
		{response: transport.SideDoorsResponse{State: &transport.SideDoorsState{Scope: transport.SideDoorsScopeReClose},
			PGLocalAuth: &transport.PostgreSQLLocalAuth{State: transport.PostgreSQLLocalAuthChanged, Path: "/var/lib/postgres/data/pg_hba.conf", HostMethod: "md5"}}},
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
	// none says an undo of the server owner was closed again.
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
}
