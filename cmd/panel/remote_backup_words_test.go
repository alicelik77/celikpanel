package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/core"
)

// remoteWordFiles reads every part of the web's word files in one language.
func remoteWordFiles(t *testing.T, language string) string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join("..", "..", "web", "src", "i18n", "screens", "*", language+".ts"))
	if err != nil || len(files) == 0 {
		t.Fatalf("%s: no word files (%v)", language, err)
	}
	var all strings.Builder
	for _, file := range files {
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		all.Write(raw)
		all.WriteByte('\n')
	}
	return all.String()
}

// Every code the remote backup routes can answer has its own words in both
// languages: the codes written in the remote backup code (a new code without
// words fails here), the set the server withholds its English for, and the
// screen's rbak.code.* keys are one and the same; the product's shared
// refusals these routes answer have their err.* sentence.
func TestRemoteBackupCodesHaveWords(t *testing.T) {
	literal := regexp.MustCompile(`"([A-Z][A-Z0-9]*(?:_[A-Z0-9]+)+)"`)
	written := map[string]bool{}
	for _, file := range []string{"remote_backup_handlers.go", "remote_backup_model.go", "remote_backup_worker.go", "remote_backup_words.go"} {
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range literal.FindAllStringSubmatch(string(raw), -1) {
			written[m[1]] = true
		}
	}
	var unworded []string
	for code := range written {
		if !remoteWordedCodes[code] {
			unworded = append(unworded, code)
		}
	}
	sort.Strings(unworded)
	if len(unworded) > 0 {
		t.Fatalf("codes in the remote backup code without words of their own (remoteWordedCodes and rbak.code.*): %v", unworded)
	}
	key := regexp.MustCompile(`'rbak\.code\.([A-Z0-9_]+)\.(what|todo)'\s*:`)
	for _, language := range []string{"en", "tr"} {
		words := remoteWordFiles(t, language)
		found := map[string]map[string]bool{}
		for _, m := range key.FindAllStringSubmatch(words, -1) {
			if found[m[1]] == nil {
				found[m[1]] = map[string]bool{}
			}
			found[m[1]][m[2]] = true
		}
		var missing, extra []string
		for code := range remoteWordedCodes {
			if !found[code]["what"] || !found[code]["todo"] {
				missing = append(missing, code)
			}
		}
		for code := range found {
			if !remoteWordedCodes[code] {
				extra = append(extra, code)
			}
		}
		sort.Strings(missing)
		sort.Strings(extra)
		if len(missing) > 0 || len(extra) > 0 {
			t.Fatalf("%s: without both sentences: %v; worded on the screen but not in remoteWordedCodes: %v", language, missing, extra)
		}
		for _, code := range remoteSharedRefusalCodes {
			if !strings.Contains(words, "'err."+code+"':") {
				t.Fatalf("%s: the shared refusal %s has no sentence", language, code)
			}
		}
	}
}

// The server's English (the reason, the next action, the resume line, the
// operation's stored detail, a coded refusal's message) reaches only the
// administrator; a customer, a reseller, a team member and the administrator
// in "Log in as" read the code's words. The stored records keep it.
func TestRemoteBackupTechnicalDetailIsTheAdministrators(t *testing.T) {
	f := newRemoteFixture(t)
	ctx := context.Background()
	db := f.panel.db.GetDB()
	cfg, _ := json.Marshal(remoteDestinationConfig{Endpoint: "https://10.1.2.3", Bucket: "b", AccessKeyID: "AKIDTESTKEY1234"})
	if _, err := db.Exec(`UPDATE remote_backup_destinations SET config_json = ? WHERE id = ?`, string(cfg), f.ownDest); err != nil {
		t.Fatal(err)
	}
	opID, _, err := f.panel.queueRemoteOperation(ctx, remoteOperationRequest{Kind: "upload", DestinationID: f.ownDest,
		Site: f.site(t), BackupName: f.agent.name, RequestedBy: int64(f.customerID)})
	if err != nil {
		t.Fatal(err)
	}
	f.panel.runRemoteBackupQueue(ctx)
	stored, _ := f.panel.loadRemoteOperation(ctx, opID)
	if stored.FailureCode != errCodeRemoteDestinationNotAllowed || !strings.Contains(stored.FailureDetail, "nothing was sent") {
		t.Fatalf("the stored operation: %+v", stored)
	}

	readers := []struct {
		name   string
		caller *Caller
		admin  bool
	}{
		{"customer", &Caller{ID: f.customerID, Role: roleCustomer}, false},
		{"reseller", &Caller{ID: f.resellerID, Role: roleReseller}, false},
		{"team member", &Caller{ID: 990001, Role: core.EffectiveRoleAdditionalUser, AccountType: core.AccountTypeAdditionalUser, CustomerID: f.customerID}, false},
		{"administrator", &Caller{ID: f.adminID, Role: roleAdmin}, true},
		{"administrator in Log in as", &Caller{ID: f.customerID, Role: roleCustomer, ImpersonatorID: f.adminID}, false},
	}
	site := func(c *Caller, kind, query string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		f.panel.handleDomainRemoteBackup(w, remoteRouteRequest(http.MethodGet, "/api/v1/domains/x/backups/remote"+query, "", c), f.domainID, kind)
		return w
	}
	for _, reader := range readers {
		// One operation.
		w := site(reader.caller, "backup-remote-operation", "/operation?id="+opID)
		var view remoteOperationView
		if err := json.Unmarshal(w.Body.Bytes(), &view); err != nil || w.Code != http.StatusOK {
			t.Fatalf("%s: operation %d %s", reader.name, w.Code, w.Body.String())
		}
		g := view.Guidance
		if g.Code != errCodeRemoteDestinationNotAllowed || g.Result != remoteFailurePrerequisite || g.WhoActs != "destination_owner" {
			t.Fatalf("%s: guidance %+v", reader.name, g)
		}
		carries := g.Reason != "" && g.NextAction != "" && g.Resumes != "" && view.Detail != ""
		blank := g.Reason == "" && g.NextAction == "" && g.Resumes == "" && view.Detail == ""
		if (reader.admin && !carries) || (!reader.admin && !blank) {
			t.Fatalf("%s: the operation's English: %s", reader.name, w.Body.String())
		}
		// The site's overview lists the same operation.
		w = site(reader.caller, "backup-remote", "")
		if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), opID) {
			t.Fatalf("%s: overview %d %s", reader.name, w.Code, w.Body.String())
		}
		if got := strings.Contains(w.Body.String(), "nothing was sent"); got != reader.admin {
			t.Fatalf("%s: the overview carries the English %v: %s", reader.name, got, w.Body.String())
		}
		// The copies at the destination: refused with the code.
		w = site(reader.caller, "backup-remote-objects", "/objects?destination_id="+strconv.FormatInt(f.ownDest, 10))
		var refusal apiErrorBody
		if err := json.Unmarshal(w.Body.Bytes(), &refusal); err != nil || w.Code != http.StatusBadGateway || refusal.Code != errCodeRemoteDestinationNotAllowed {
			t.Fatalf("%s: copies %d %s", reader.name, w.Code, w.Body.String())
		}
		if (refusal.Error != "") != reader.admin {
			t.Fatalf("%s: the copies' refusal carries %q", reader.name, refusal.Error)
		}
	}

	// The destination routes: a coded refusal and the connection test. A team
	// member never reaches them.
	body := s3DestinationBody(t, "https://10.0.0.5", false)
	noBucket := strings.Replace(body, `"bucket":"b"`, `"bucket":""`, 1)
	for _, reader := range readers {
		w := httptest.NewRecorder()
		f.panel.handleRemoteBackupRoutes(w, remoteRouteRequest(http.MethodPost, "/api/v1/remote-backup/destinations/test", noBucket, reader.caller))
		if reader.caller.AccountType == core.AccountTypeAdditionalUser {
			if w.Code != http.StatusForbidden {
				t.Fatalf("team member: %d %s", w.Code, w.Body.String())
			}
			continue
		}
		var refusal apiErrorBody
		if err := json.Unmarshal(w.Body.Bytes(), &refusal); err != nil || w.Code != http.StatusBadRequest || refusal.Code != "REMOTE_SETTINGS" {
			t.Fatalf("%s: settings %d %s", reader.name, w.Code, w.Body.String())
		}
		if (refusal.Error != "") != reader.admin {
			t.Fatalf("%s: the settings refusal carries %q", reader.name, refusal.Error)
		}
		if reader.admin {
			continue // the administrator's own destination at a private address is not refused
		}
		w = httptest.NewRecorder()
		f.panel.handleRemoteBackupRoutes(w, remoteRouteRequest(http.MethodPost, "/api/v1/remote-backup/destinations/test", body, reader.caller))
		var result remoteTestResult
		if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil || result.Guidance == nil || result.Guidance.Code != errCodeRemoteDestinationNotAllowed {
			t.Fatalf("%s: test %s", reader.name, w.Body.String())
		}
		if strings.Contains(w.Body.String(), "nothing was sent") || result.Guidance.NextAction != "" {
			t.Fatalf("%s: the test carries the English: %s", reader.name, w.Body.String())
		}
	}
	// The administrator's own refused test (an unchecked address) carries it.
	if g := remoteGuidanceFor(true, remoteGuidance{Code: errCodeRemoteAddressUnchecked, Reason: "r", NextAction: "n", Resumes: "s"}); g.Reason == "" || g.NextAction == "" {
		t.Fatalf("administrator: %+v", g)
	}
	// A code without words keeps the server's text for every reader.
	if g := remoteGuidanceFor(false, remoteGuidance{Result: "unknown", Code: "SOMETHING_NEW", Reason: "r", NextAction: "n"}); g.Reason != "r" || g.NextAction != "n" {
		t.Fatalf("unworded: %+v", g)
	}
	// The record keeps the detail.
	if again, _ := f.panel.loadRemoteOperation(ctx, opID); again.FailureDetail != stored.FailureDetail {
		t.Fatalf("the stored detail changed: %q", again.FailureDetail)
	}
}
