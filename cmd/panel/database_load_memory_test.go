package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/backupspec"
	"github.com/alicelik/celikpanel/internal/transport"
)

// 17 December 2026: an import or a restore whose database load the site's
// memory limit stopped (the Agent's Cause) is one plain sentence: the
// customer's, or the administrator's (reason "admin", with the Agent's own
// line). Without the cause, or where the database was not put back, the
// earlier answer stands.

func decodeMemoryAnswer(t *testing.T, recorder *httptest.ResponseRecorder) apiErrorBody {
	t.Helper()
	var body apiErrorBody
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatalf("%v: %s", err, recorder.Body.String())
	}
	return body
}

func TestAnImportTheSiteMemoryLimitStoppedIsOnePlainSentence(t *testing.T) {
	p := &Panel{}
	stopped := transport.DBToolsImportResponse{Code: transport.DBImportCodeLoadFailed, RolledBack: true,
		Cause: transport.DBImportCauseSiteMemory, Error: "signal: killed"}
	for _, c := range []struct {
		role, message, reason string
		details               int
	}{
		{roleCustomer, dbImportSiteMemoryMessage, "", 0},
		{roleReseller, dbImportSiteMemoryMessage, "", 0},
		{roleAdmin, dbImportSiteMemoryAdminMessage, "admin", 1},
	} {
		recorder := httptest.NewRecorder()
		p.writeDatabaseImportFailure(recorder, toolStepRequestAs(c.role), stopped, "database-3-x")
		body := decodeMemoryAnswer(t, recorder)
		if recorder.Code != http.StatusConflict || body.Code != errCodeDBImportSiteMemory || body.Error != c.message || body.Reason != c.reason || len(body.Details) != c.details {
			t.Fatalf("%s: %d %+v", c.role, recorder.Code, body)
		}
		if c.role != roleAdmin && strings.Contains(recorder.Body.String(), "signal") {
			t.Fatalf("%s reads the technical line: %s", c.role, recorder.Body.String())
		}
	}
	for name, resp := range map[string]transport.DBToolsImportResponse{
		"an older Agent (no cause)":      {Code: transport.DBImportCodeLoadFailed, RolledBack: true, Error: "signal: killed"},
		"the database was not put back":  {Code: transport.DBImportCodeRollbackFailed, Cause: transport.DBImportCauseSiteMemory, Error: "signal: killed; putting the database back ..."},
		"load_failed, not rolled back":   {Code: transport.DBImportCodeLoadFailed, Cause: transport.DBImportCauseSiteMemory, Error: "x"},
		"a cause this Panel cannot read": {Code: transport.DBImportCodeLoadFailed, RolledBack: true, Cause: "other", Error: "signal: killed"},
	} {
		recorder := httptest.NewRecorder()
		p.writeDatabaseImportFailure(recorder, toolStepRequestAs(roleAdmin), resp, "database-3-x")
		if body := decodeMemoryAnswer(t, recorder); body.Code == errCodeDBImportSiteMemory {
			t.Fatalf("%s: answered as the memory limit: %+v", name, body)
		}
	}
	recorder := httptest.NewRecorder()
	p.writeDatabaseImportFailure(recorder, toolStepRequestAs(roleCustomer), transport.DBToolsImportResponse{Code: transport.DBImportCodeLoadFailed, RolledBack: true, Error: "signal: killed"}, "database-3-x")
	if body := decodeMemoryAnswer(t, recorder); body.Code != errCodeDBImportLoad {
		t.Fatalf("without the cause the earlier code changed: %+v", body)
	}
}

func TestARestoreTheSiteMemoryLimitStoppedIsOnePlainSentence(t *testing.T) {
	stopped := backupspec.RestoreResponse{Code: backupspec.RestoreCodeLoadReverted, Cause: backupspec.RestoreCauseSiteMemory, Detail: "signal: killed"}
	for _, c := range []struct {
		role, message, reason string
		details               int
	}{
		{roleCustomer, restoreSiteMemoryMessage, "", 0},
		{roleAdmin, restoreSiteMemoryAdminMessage, "admin", 1},
	} {
		recorder := httptest.NewRecorder()
		if !writeRestoreSiteMemory(recorder, toolStepRequestAs(c.role), stopped) {
			t.Fatalf("%s: nothing written", c.role)
		}
		body := decodeMemoryAnswer(t, recorder)
		if recorder.Code != http.StatusConflict || body.Code != errCodeRestoreSiteMemory || body.Error != c.message || body.Reason != c.reason || len(body.Details) != c.details {
			t.Fatalf("%s: %d %+v", c.role, recorder.Code, body)
		}
	}
	for name, resp := range map[string]backupspec.RestoreResponse{
		"an older Agent (no cause)":      {Code: backupspec.RestoreCodeLoadReverted, Detail: "signal: killed"},
		"the safety copy did not load":   {Code: backupspec.RestoreCodeRollbackFailed, Cause: backupspec.RestoreCauseSiteMemory},
		"a cause this Panel cannot read": {Code: backupspec.RestoreCodeLoadReverted, Cause: "other"},
	} {
		recorder := httptest.NewRecorder()
		if writeRestoreSiteMemory(recorder, toolStepRequestAs(roleAdmin), resp) || recorder.Body.Len() != 0 {
			t.Fatalf("%s: answered as the memory limit", name)
		}
	}
}

// The restore's route answers it, and the program is started again as after
// any restore that put the site back.
func TestTheRestoreRouteAnswersTheSiteMemoryLimit(t *testing.T) {
	f := newProgramRestoreFixture(t, true, "app")
	f.agent.restoreResp = backupspec.RestoreResponse{Code: backupspec.RestoreCodeLoadReverted, Cause: backupspec.RestoreCauseSiteMemory,
		Error: "restore failed and safety backup was reapplied: signal: killed", Detail: "signal: killed"}
	rec := f.restore(t)
	body := decodeRestoreAnswer(t, rec)
	if rec.Code != http.StatusConflict || body["code"] != errCodeRestoreSiteMemory || body["error"] != restoreSiteMemoryMessage || errorVars(body)["program"] != backupProgramStarted {
		t.Fatalf("answer = %d %s", rec.Code, rec.Body.String())
	}
	if got := f.controls(); strings.Join(got, ",") != "control:stop,control:start" {
		t.Fatalf("controls = %v", got)
	}
}

// The sentences say what the code does: the database is put back from the
// safety copy taken just before; who acts; the next action; how work resumes.
func TestTheSiteMemorySentencesNameWhoActsAndWhatNext(t *testing.T) {
	for _, m := range []string{dbImportSiteMemoryMessage, dbImportSiteMemoryAdminMessage, restoreSiteMemoryMessage, restoreSiteMemoryAdminMessage} {
		for _, want := range []string{"memory limit", "safety copy taken just before", "Who acts:", "Next:", "again"} {
			if !strings.Contains(m, want) {
				t.Fatalf("%q lacks %q", m, want)
			}
		}
	}
	for _, m := range []string{dbImportSiteMemoryMessage, restoreSiteMemoryMessage} {
		if !strings.Contains(m, "your provider") || strings.Contains(m, "you, the administrator") {
			t.Fatalf("a customer's sentence: %q", m)
		}
	}
	for _, m := range []string{dbImportSiteMemoryAdminMessage, restoreSiteMemoryAdminMessage} {
		if !strings.Contains(m, "you, the administrator") || !strings.Contains(m, "site's page or in its plan") {
			t.Fatalf("the administrator's sentence: %q", m)
		}
	}
	for _, m := range []string{dbImportSiteMemoryMessage, dbImportSiteMemoryAdminMessage} {
		if !strings.Contains(m, "smaller statements") || !strings.Contains(m, "start the import again") {
			t.Fatalf("an import's sentence: %q", m)
		}
	}
}
