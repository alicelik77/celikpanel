package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/transport"
)

// Copying mail from another server: the Panel's routes, rights, rows and
// worker, with the Agent replaced at its one seam.

const mcopyMarker = "Copy-Marker-Pw-41c9!z"

type mcopyFixture struct {
	panel *Panel
	mu    sync.Mutex
	calls []string
	reqs  []any
	reply func(method string, args, reply any) error
}

func newMailCopyFixture(t *testing.T) *mcopyFixture {
	t.Helper()
	database, err := openTemplatePanelDatabase(filepath.Join(t.TempDir(), "panel.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(database.Close)
	if _, err := database.GetDB().Exec(`
		INSERT INTO users (id, username, password_hash, email, role) VALUES (7701, 'mcopy-customer', 'x', 'c@example.test', 'customer');
		INSERT INTO users (id, username, password_hash, email, role) VALUES (7711, 'mcopy-other', 'x', 'o@example.test', 'customer');
		INSERT INTO subscriptions (id, owner_id, name, status) VALUES (7702, 7701, 'S', 'active');
		INSERT INTO subscriptions (id, owner_id, name, status) VALUES (7712, 7711, 'O', 'active');
		INSERT INTO domains (id, subscription_id, name, status) VALUES (7703, 7702, 'magaza.example', 'active');
		INSERT INTO domains (id, subscription_id, name, status) VALUES (7713, 7712, 'other.example', 'active');
		INSERT INTO email_accounts (id, domain_id, address, password_hash, quota_mb) VALUES (7704, 7703, 'bilgi@magaza.example', 'managed-by-agent', 1024);
		INSERT INTO email_accounts (id, domain_id, address, password_hash, quota_mb) VALUES (7705, 7703, 'satis@magaza.example', 'managed-by-agent', 2048);
		INSERT INTO email_accounts (id, domain_id, address, password_hash, quota_mb) VALUES (7714, 7713, 'x@other.example', 'managed-by-agent', 100);`); err != nil {
		t.Fatal(err)
	}
	f := &mcopyFixture{panel: &Panel{db: database, pkgFamilyVal: "apt"}}
	oldCall, oldCommit := mailCopyAgentCall, buildCommit
	t.Cleanup(func() { mailCopyAgentCall, buildCommit = oldCall, oldCommit })
	buildCommit = "mail-copy-test"
	mailCopyAgentCall = func(_ *Panel, _ context.Context, method string, args, reply any) error {
		f.mu.Lock()
		f.calls = append(f.calls, method)
		f.reqs = append(f.reqs, args)
		answer := f.reply
		f.mu.Unlock()
		if answer != nil {
			return answer(method, args, reply)
		}
		switch r := reply.(type) {
		case *transport.MailCopyStartResponse:
			r.Accepted = true
		case *transport.MailCopyCheckResponse:
			*r = transport.MailCopyCheckResponse{SignedIn: true, Folders: 3, Messages: 10, Bytes: 10000, NeededBytes: 10000, Fits: true}
		}
		return nil
	}
	return f
}

func (f *mcopyFixture) do(t *testing.T, method, path, body string, caller *Caller) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(method, "/api/v1/domains/7703/mail/copy"+path, strings.NewReader(body))
	if caller == nil {
		caller = &Caller{ID: 7701, Role: roleCustomer, AccountType: core.AccountTypeAccount}
	}
	request = request.WithContext(context.WithValue(request.Context(), callerKey, caller))
	recorder := httptest.NewRecorder()
	f.panel.handleMailCopy(recorder, request, 7703)
	return recorder
}

func TestMailCopyRoutesNeedTheMailRight(t *testing.T) {
	for path, methods := range map[string][]string{
		"/api/v1/domains/7/mail/copy":       {http.MethodGet},
		"/api/v1/domains/7/mail/copy/check": {http.MethodPost},
		"/api/v1/domains/7/mail/copy/start": {http.MethodPost},
		"/api/v1/domains/7/mail/copy/stop":  {http.MethodPost},
	} {
		request := httptest.NewRequest(methods[0], path, nil)
		route, ok := matchDomainSubroute(request)
		if !ok || route.kind != "mail" || route.domainID != 7 || strings.Join(route.methods, ",") != strings.Join(methods, ",") {
			t.Fatalf("%s: %+v %v", path, route, ok)
		}
	}
	if right := domainSubrouteRightFor("mail", http.MethodPost); right != rightMail {
		t.Fatalf("a copy is not gated by the mail right: %q", right)
	}
	if right := domainSubrouteRightFor("mail", http.MethodGet); right != "" {
		t.Fatal("reading the last copy needs more than read access")
	}
	request := httptest.NewRequest(http.MethodGet, "/api/v1/domains/7/mail/copy/check", nil)
	if route, ok := matchDomainSubroute(request); ok && strings.Contains(strings.Join(route.methods, ","), http.MethodGet) {
		t.Fatal("a check is reachable with GET")
	}
}

func TestMailCopyCheckOnlyReadsAndKeepsNoPassword(t *testing.T) {
	logs := &bytes.Buffer{}
	old := log.Writer()
	log.SetOutput(logs)
	t.Cleanup(func() { log.SetOutput(old) })
	f := newMailCopyFixture(t)
	body := fmt.Sprintf(`{"host":"IMAP.Old-Provider.example.","account_id":7704,"password":%q}`, mcopyMarker)
	rec := f.do(t, http.MethodPost, "/check", body, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	var answer map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &answer)
	if answer["address"] != "bilgi@magaza.example" || answer["fits"] != true || answer["exists"] != true {
		t.Fatalf("%v", answer)
	}
	req := f.reqs[0].(*transport.MailCopyCheckRequest)
	if f.calls[0] != "Agent.CheckMailCopyV1" || req.Host != "imap.old-provider.example" || req.Target.Address != "bilgi@magaza.example" ||
		req.Target.QuotaMB != 1024 || req.ExpectedBuildCommit != "mail-copy-test" {
		t.Fatalf("%v %+v", f.calls, req)
	}
	// Another domain's mailbox: not found, and the Agent is not asked.
	rec = f.do(t, http.MethodPost, "/check", fmt.Sprintf(`{"host":"imap.example.com","account_id":7714,"password":%q}`, mcopyMarker), nil)
	if rec.Code != http.StatusNotFound || len(f.calls) != 1 {
		t.Fatalf("another domain's mailbox: %d %v", rec.Code, f.calls)
	}
	// A host that is an address, or a name without a dot.
	for _, host := range []string{"192.0.2.10", "localhost", "[::1]", "imap.example.com:143"} {
		rec = f.do(t, http.MethodPost, "/check", fmt.Sprintf(`{"host":%q,"account_id":7704,"password":"x"}`, host), nil)
		if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), transport.MailCopyCodeHostInvalid) {
			t.Fatalf("%s: %d %s", host, rec.Code, rec.Body)
		}
	}
	// A new address that already exists is refused; a free one is checked
	// with its chosen size.
	rec = f.do(t, http.MethodPost, "/check", `{"host":"imap.example.com","address":"satis@magaza.example","quota_mb":500,"password":"x"}`, nil)
	if rec.Code == http.StatusOK {
		t.Fatalf("an existing address was taken as new: %s", rec.Body)
	}
	rec = f.do(t, http.MethodPost, "/check", `{"host":"imap.example.com","address":"yeni@magaza.example","quota_mb":500,"password":"x"}`, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("a new address: %d %s", rec.Code, rec.Body)
	}
	if last := f.reqs[len(f.reqs)-1].(*transport.MailCopyCheckRequest); last.Target.Exists || last.Target.QuotaMB != 500 {
		t.Fatalf("%+v", last.Target)
	}
	rec = f.do(t, http.MethodPost, "/check", `{"host":"imap.example.com","address":"x@other.example","quota_mb":500,"password":"x"}`, nil)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("another domain's address as new: %d", rec.Code)
	}
	// The Agent cannot be asked.
	f.reply = func(string, any, any) error { return errors.New("connection refused " + mcopyMarker) }
	rec = f.do(t, http.MethodPost, "/check", body, nil)
	if rec.Code != http.StatusBadGateway || !strings.Contains(rec.Body.String(), "AGENT_UNREACHABLE") {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	mcopyNoMarker(t, f, logs.String()+rec.Body.String())
	var runs int
	_ = f.panel.db.GetDB().QueryRow(`SELECT COUNT(*) FROM mail_copy_runs`).Scan(&runs)
	if runs != 0 {
		t.Fatal("a check wrote a run")
	}
}

// mcopyNoMarker: the password is in no table, no audit row and no text.
func mcopyNoMarker(t *testing.T, f *mcopyFixture, texts ...string) {
	t.Helper()
	for _, text := range texts {
		if strings.Contains(text, mcopyMarker) {
			t.Fatal("the password appeared in an answer or a log")
		}
	}
	db := f.panel.db.GetDB()
	rows, err := db.Query(`SELECT name FROM sqlite_schema WHERE type = 'table' AND name NOT LIKE 'sqlite_%'`)
	if err != nil {
		t.Fatal(err)
	}
	var tables []string
	for rows.Next() {
		var name string
		_ = rows.Scan(&name)
		tables = append(tables, name)
	}
	rows.Close()
	for _, table := range tables {
		cols, err := db.Query(`SELECT * FROM "` + table + `"`)
		if err != nil {
			t.Fatal(err)
		}
		names, _ := cols.Columns()
		for cols.Next() {
			values := make([]any, len(names))
			pointers := make([]any, len(names))
			for i := range values {
				pointers[i] = &values[i]
			}
			_ = cols.Scan(pointers...)
			for _, v := range values {
				if fmt.Sprint(v) != "" && (strings.Contains(fmt.Sprintf("%s", v), mcopyMarker)) {
					cols.Close()
					t.Fatalf("the password is stored in %s", table)
				}
			}
		}
		cols.Close()
	}
}

func TestMailCopyStartRecordsRunsAndTheWorkerMirrorsThem(t *testing.T) {
	logs := &bytes.Buffer{}
	old := log.Writer()
	log.SetOutput(logs)
	t.Cleanup(func() { log.SetOutput(old) })
	f := newMailCopyFixture(t)
	refuseSecond := func(method string, args, reply any) error {
		if r, ok := reply.(*transport.MailCopyStartResponse); ok {
			if args.(*transport.MailCopyStartRequest).Target.Address == "satis@magaza.example" {
				*r = transport.MailCopyStartResponse{Code: transport.MailCopyCodeStoreUnsupported, Detail: "Dovecot 2.3"}
				return nil
			}
			r.Accepted = true
		}
		return nil
	}
	f.reply = refuseSecond
	body := fmt.Sprintf(`{"host":"imap.example.com","lines":[{"account_id":7704,"password":%q},{"account_id":7705,"old_user":"satis","password":%q}]}`,
		mcopyMarker, mcopyMarker)
	rec := f.do(t, http.MethodPost, "/start", body, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	var answer struct {
		BatchID string            `json:"batch_id"`
		Runs    []mailCopyRunView `json:"runs"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &answer)
	if len(answer.Runs) != 2 || !transport.ValidMailCopyRunID(answer.BatchID) {
		t.Fatalf("%s", rec.Body)
	}
	byAddress := map[string]mailCopyRunView{}
	for _, run := range answer.Runs {
		byAddress[run.Address] = run
	}
	if r := byAddress["bilgi@magaza.example"]; r.State != transport.MailCopyWaiting || r.OldHost != "imap.example.com" {
		t.Fatalf("%+v", r)
	}
	if r := byAddress["satis@magaza.example"]; r.State != transport.MailCopyStopped || r.Code != transport.MailCopyCodeStoreUnsupported ||
		r.Class != transport.MailCopyPrerequisite {
		t.Fatalf("%+v", r)
	}
	for _, req := range f.reqs {
		start := req.(*transport.MailCopyStartRequest)
		if start.Target.Address == "satis@magaza.example" && start.Target.OldUser != "satis" {
			t.Fatalf("%+v", start.Target)
		}
	}
	// The same mailbox again while it waits: refused for that line only.
	rec = f.do(t, http.MethodPost, "/start", fmt.Sprintf(`{"host":"imap.example.com","lines":[{"account_id":7704,"password":%q}]}`, mcopyMarker), nil)
	var again struct {
		Runs []mailCopyRunView `json:"runs"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &again)
	if rec.Code != http.StatusOK || len(again.Runs) != 2 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	busy := 0
	for _, run := range again.Runs {
		if run.Code == transport.MailCopyCodeBusy {
			busy++
		}
	}
	if busy != 1 {
		t.Fatalf("a second run of one mailbox: %s", rec.Body)
	}
	// Another domain's mailbox in a line: the whole request is refused.
	rec = f.do(t, http.MethodPost, "/start", fmt.Sprintf(`{"host":"imap.example.com","lines":[{"account_id":7714,"password":%q}]}`, mcopyMarker), nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("%d", rec.Code)
	}
	// The worker: copying, then done.
	f.reply = func(method string, args, reply any) error {
		if r, ok := reply.(*transport.MailCopyStatusResponse); ok {
			for _, id := range args.(*transport.MailCopyStatusRequest).RunIDs {
				r.Runs = append(r.Runs, transport.MailCopyRunStatus{RunID: id, Known: true, State: transport.MailCopyCopying,
					FolderIndex: 2, FolderTotal: 5, MessagesCopied: 40, MessagesTotal: 100,
					StartedAt: time.Now().UTC().Format(time.RFC3339)})
			}
		}
		return nil
	}
	lost := map[string]time.Time{}
	if !f.panel.mirrorMailCopyRuns(context.Background(), lost) {
		t.Fatal("the worker saw no active run")
	}
	runs, _ := f.panel.mailCopyRuns(context.Background(), 7703, answer.BatchID)
	for _, run := range runs {
		if run.Address == "bilgi@magaza.example" && (run.State != transport.MailCopyCopying || run.MessagesCopied != 40 || run.StartedAt == "") {
			t.Fatalf("%+v", run)
		}
	}
	// The Agent was restarted: it no longer knows the run.
	f.reply = func(method string, args, reply any) error {
		if r, ok := reply.(*transport.MailCopyStatusResponse); ok {
			for _, id := range args.(*transport.MailCopyStatusRequest).RunIDs {
				r.Runs = append(r.Runs, transport.MailCopyRunStatus{RunID: id})
			}
		}
		return nil
	}
	f.panel.mirrorMailCopyRuns(context.Background(), lost)
	runs, _ = f.panel.mailCopyRuns(context.Background(), 7703, answer.BatchID)
	for _, run := range runs {
		if run.Address == "bilgi@magaza.example" && (run.State != transport.MailCopyStopped || run.Code != transport.MailCopyCodeInterrupted ||
			run.Class != transport.MailCopyUnknown || run.FinishedAt == "") {
			t.Fatalf("an unknown run: %+v", run)
		}
	}
	if f.panel.mirrorMailCopyRuns(context.Background(), lost) {
		t.Fatal("finished runs are still asked about")
	}
	// The screen's read only reads: no Agent call.
	calls := len(f.calls)
	rec = f.do(t, http.MethodGet, "", "", nil)
	if rec.Code != http.StatusOK || len(f.calls) != calls {
		t.Fatalf("reading the runs called the Agent: %d", rec.Code)
	}
	mcopyNoMarker(t, f, logs.String(), rec.Body.String())
}

func TestMailCopyWorkerEndsRunsWhenTheAgentStaysAway(t *testing.T) {
	f := newMailCopyFixture(t)
	if _, err := f.panel.db.GetDB().Exec(`INSERT INTO mail_copy_runs (id, batch_id, domain_id, email_account_id, address, old_host, state)
		VALUES ('mc-lost-0000000000000001', 'mcb-lost-000000000001', 7703, 7704, 'bilgi@magaza.example', 'imap.example.com', 'copying')`); err != nil {
		t.Fatal(err)
	}
	f.reply = func(string, any, any) error { return errors.New("agent unreachable") }
	lost := map[string]time.Time{}
	f.panel.mirrorMailCopyRuns(context.Background(), lost)
	var state string
	_ = f.panel.db.GetDB().QueryRow(`SELECT state FROM mail_copy_runs`).Scan(&state)
	if state != transport.MailCopyCopying {
		t.Fatalf("one missed answer ended the run: %s", state)
	}
	lost["mc-lost-0000000000000001"] = time.Now().Add(-mailCopyLostAfter - time.Minute)
	f.panel.mirrorMailCopyRuns(context.Background(), lost)
	var code, class string
	_ = f.panel.db.GetDB().QueryRow(`SELECT state, reason_code, failure_class FROM mail_copy_runs`).Scan(&state, &code, &class)
	if state != transport.MailCopyStopped || code != transport.MailCopyCodeInterrupted || class != transport.MailCopyUnknown {
		t.Fatalf("%s %s %s", state, code, class)
	}
}

func TestMailCopyStopAsksTheAgentForTheBatchOnly(t *testing.T) {
	f := newMailCopyFixture(t)
	if _, err := f.panel.db.GetDB().Exec(`
		INSERT INTO mail_copy_runs (id, batch_id, domain_id, email_account_id, address, old_host, state)
		VALUES ('mc-stop-0000000000000001', 'mcb-stop-000000000001', 7703, 7704, 'bilgi@magaza.example', 'imap.example.com', 'copying'),
		       ('mc-stop-0000000000000002', 'mcb-stop-000000000001', 7703, 7705, 'satis@magaza.example', 'imap.example.com', 'done'),
		       ('mc-stop-0000000000000003', 'mcb-stop-000000000001', 7713, 7714, 'x@other.example', 'imap.example.com', 'copying')`); err != nil {
		t.Fatal(err)
	}
	rec := f.do(t, http.MethodPost, "/stop", `{"batch_id":"mcb-stop-000000000001"}`, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	req := f.reqs[0].(*transport.MailCopyStopRequest)
	if f.calls[0] != "Agent.StopMailCopyV1" || strings.Join(req.RunIDs, ",") != "mc-stop-0000000000000001" {
		t.Fatalf("%v %+v", f.calls, req)
	}
	if rec := f.do(t, http.MethodPost, "/stop", `{"batch_id":"x"}`, nil); rec.Code != http.StatusBadRequest {
		t.Fatalf("%d", rec.Code)
	}
}
