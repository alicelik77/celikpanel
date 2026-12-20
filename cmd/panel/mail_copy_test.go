package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sort"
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
	mailCopySignIns.reset()
	resetMailCopySignedIn()
	t.Cleanup(func() { mailCopySignIns.reset(); resetMailCopySignedIn() })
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
	// The Agent was restarted: it no longer knows the run. Within two
	// minutes of its start that is not yet an end (a start reply may still
	// be on its way); after them it is.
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
		if run.Address == "bilgi@magaza.example" && run.State != transport.MailCopyCopying {
			t.Fatalf("an unknown run ended within the grace time: %+v", run)
		}
	}
	mcopyAge(t, f, "-3 minutes")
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

// mcopyAge moves every run's recorded start back (a SQLite time modifier).
func mcopyAge(t *testing.T, f *mcopyFixture, by string) {
	t.Helper()
	if _, err := f.panel.db.GetDB().Exec(`UPDATE mail_copy_runs SET created_at = datetime('now', ?)`, by); err != nil {
		t.Fatal(err)
	}
}

// Stop stops every run of the domain that waits or copies, whatever Start
// recorded it; another domain's run is not touched. Nothing to stop says so.
func TestMailCopyStopStopsEveryActiveRunOfTheDomain(t *testing.T) {
	f := newMailCopyFixture(t)
	if _, err := f.panel.db.GetDB().Exec(`
		INSERT INTO mail_copy_runs (id, batch_id, domain_id, email_account_id, address, old_host, state)
		VALUES ('mc-stop-0000000000000001', 'mcb-stop-000000000001', 7703, 7704, 'bilgi@magaza.example', 'imap.example.com', 'copying'),
		       ('mc-stop-0000000000000002', 'mcb-stop-000000000002', 7703, 7705, 'satis@magaza.example', 'imap.example.com', 'waiting'),
		       ('mc-stop-0000000000000004', 'mcb-stop-000000000002', 7703, 7705, 'satis@magaza.example', 'imap.example.com', 'done'),
		       ('mc-stop-0000000000000003', 'mcb-stop-000000000003', 7713, 7714, 'x@other.example', 'imap.example.com', 'copying')`); err != nil {
		t.Fatal(err)
	}
	rec := f.do(t, http.MethodPost, "/stop", `{}`, nil)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"stopping":2`) {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	req := f.reqs[0].(*transport.MailCopyStopRequest)
	ids := append([]string(nil), req.RunIDs...)
	sort.Strings(ids)
	if f.calls[0] != "Agent.StopMailCopyV1" || strings.Join(ids, ",") != "mc-stop-0000000000000001,mc-stop-0000000000000002" {
		t.Fatalf("%v %+v", f.calls, req)
	}
	if _, err := f.panel.db.GetDB().Exec(`UPDATE mail_copy_runs SET state = 'stopped' WHERE domain_id = 7703`); err != nil {
		t.Fatal(err)
	}
	calls := len(f.calls)
	rec = f.do(t, http.MethodPost, "/stop", `{}`, nil)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"stopping":0`) || len(f.calls) != calls {
		t.Fatalf("nothing to stop: %d %s", rec.Code, rec.Body)
	}
	if rec := f.do(t, http.MethodPost, "/stop", `{"batch_id":"x"}`, nil); rec.Code != http.StatusBadRequest {
		t.Fatalf("%d", rec.Code)
	}
}

// A status read never sees a run between its insert and its start call, a
// lost start reply leaves the run waiting for the worker to settle, and a run
// the Panel ended while the Agent did not know it follows the Agent again
// when the Agent does know it; Stop then reaches it.
func TestMailCopyStartAndWorkerNeverInterleave(t *testing.T) {
	f := newMailCopyFixture(t)
	var statusDuringStart, statusCalls int
	var inStart sync.Mutex
	starting := false
	mirrored := make(chan struct{})
	f.reply = func(method string, args, reply any) error {
		switch r := reply.(type) {
		case *transport.MailCopyStartResponse:
			inStart.Lock()
			starting = true
			inStart.Unlock()
			go func() {
				f.panel.mirrorMailCopyRuns(context.Background(), map[string]time.Time{})
				close(mirrored)
			}()
			time.Sleep(300 * time.Millisecond)
			inStart.Lock()
			starting = false
			inStart.Unlock()
			// The reply is lost on its way back.
			return errors.New("the start reply was lost")
		case *transport.MailCopyStatusResponse:
			inStart.Lock()
			statusCalls++
			if starting {
				statusDuringStart++
			}
			inStart.Unlock()
			for _, id := range args.(*transport.MailCopyStatusRequest).RunIDs {
				r.Runs = append(r.Runs, transport.MailCopyRunStatus{RunID: id})
			}
		}
		return nil
	}
	rec := f.do(t, http.MethodPost, "/start", fmt.Sprintf(`{"host":"imap.example.com","lines":[{"account_id":7704,"password":%q}]}`, mcopyMarker), nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	<-mirrored
	if statusCalls != 1 || statusDuringStart != 0 {
		t.Fatalf("status reads %d, during the start call %d", statusCalls, statusDuringStart)
	}
	var state, code string
	read := func() {
		t.Helper()
		if err := f.panel.db.GetDB().QueryRow(`SELECT state, reason_code FROM mail_copy_runs`).Scan(&state, &code); err != nil {
			t.Fatal(err)
		}
	}
	read()
	if state != transport.MailCopyWaiting {
		t.Fatalf("a lost start reply ended the run: %s %s", state, code)
	}
	// Two minutes later the Agent still does not know it: interrupted.
	mcopyAge(t, f, "-3 minutes")
	f.panel.mirrorMailCopyRuns(context.Background(), map[string]time.Time{})
	read()
	if state != transport.MailCopyStopped || code != transport.MailCopyCodeInterrupted {
		t.Fatalf("%s %s", state, code)
	}
	// The Agent knows it after all and is copying: the row follows it again.
	f.reply = func(method string, args, reply any) error {
		if r, ok := reply.(*transport.MailCopyStatusResponse); ok {
			for _, id := range args.(*transport.MailCopyStatusRequest).RunIDs {
				r.Runs = append(r.Runs, transport.MailCopyRunStatus{RunID: id, Known: true, State: transport.MailCopyCopying,
					FolderIndex: 1, FolderTotal: 3, MessagesCopied: 5, MessagesTotal: 50})
			}
		}
		return nil
	}
	f.panel.mirrorMailCopyRuns(context.Background(), map[string]time.Time{})
	read()
	if state != transport.MailCopyCopying || code != "" {
		t.Fatalf("the row did not follow the agent: %s %s", state, code)
	}
	var finished sql.NullString
	_ = f.panel.db.GetDB().QueryRow(`SELECT finished_at FROM mail_copy_runs`).Scan(&finished)
	if finished.Valid {
		t.Fatalf("a copying run keeps an end time: %v", finished)
	}
	f.calls, f.reqs = nil, nil
	rec = f.do(t, http.MethodPost, "/stop", `{}`, nil)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"stopping":1`) || f.calls[0] != "Agent.StopMailCopyV1" {
		t.Fatalf("Stop did not reach the run: %d %s %v", rec.Code, rec.Body, f.calls)
	}
}

// A run the Panel ended because the Agent stayed away is stopped once the
// Agent answers again.
func TestMailCopyLostRunIsStoppedWhenTheAgentIsBack(t *testing.T) {
	f := newMailCopyFixture(t)
	if _, err := f.panel.db.GetDB().Exec(`INSERT INTO mail_copy_runs (id, batch_id, domain_id, email_account_id, address, old_host, state, reason_code, failure_class, detail)
		VALUES ('mc-lost-0000000000000009', 'mcb-lost-000000000009', 7703, 7704, 'bilgi@magaza.example', 'imap.example.com', 'stopped', ?, 'unknown', ?),
		       ('mc-live-0000000000000001', 'mcb-live-000000000001', 7703, 7705, 'satis@magaza.example', 'imap.example.com', 'copying', '', '', '')`,
		transport.MailCopyCodeInterrupted, mailCopyDetailLost); err != nil {
		t.Fatal(err)
	}
	var stopped []string
	f.reply = func(method string, args, reply any) error {
		switch r := reply.(type) {
		case *transport.MailCopyStatusResponse:
			for _, id := range args.(*transport.MailCopyStatusRequest).RunIDs {
				r.Runs = append(r.Runs, transport.MailCopyRunStatus{RunID: id, Known: true, State: transport.MailCopyCopying})
			}
		case *transport.MailCopyStopResponse:
			stopped = append(stopped, args.(*transport.MailCopyStopRequest).RunIDs...)
			r.Stopped = 1
		}
		return nil
	}
	f.panel.mirrorMailCopyRuns(context.Background(), map[string]time.Time{})
	f.panel.mirrorMailCopyRuns(context.Background(), map[string]time.Time{})
	if strings.Join(stopped, ",") != "mc-lost-0000000000000009" {
		t.Fatalf("stopped %v (once, only the lost run)", stopped)
	}
	var state string
	_ = f.panel.db.GetDB().QueryRow(`SELECT state FROM mail_copy_runs WHERE id = 'mc-lost-0000000000000009'`).Scan(&state)
	if state != transport.MailCopyStopped {
		t.Fatalf("the lost run came back as %s", state)
	}
}

// Deleting a mailbox or a domain while mail is copied into it is refused;
// a suspended subscription's runs are stopped.
func TestMailCopyRefusesDeletesAndStopsSuspendedRuns(t *testing.T) {
	f := newMailCopyFixture(t)
	if _, err := f.panel.db.GetDB().Exec(`INSERT INTO mail_copy_runs (id, batch_id, domain_id, email_account_id, address, old_host, state)
		VALUES ('mc-del-00000000000000001', 'mcb-del-00000000000001', 7703, 7704, 'bilgi@magaza.example', 'imap.example.com', 'copying')`); err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodDelete, "/api/v1/domains/7703/mail/accounts?id=7704", nil)
	request = request.WithContext(context.WithValue(request.Context(), callerKey, &Caller{ID: 7701, Role: roleCustomer, AccountType: core.AccountTypeAccount}))
	rec := httptest.NewRecorder()
	f.panel.handleDeleteEmailAccount(rec, request, 7703)
	if rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), errCodeMailCopyActive) {
		t.Fatalf("mailbox: %d %s", rec.Code, rec.Body)
	}
	var n int
	_ = f.panel.db.GetDB().QueryRow(`SELECT COUNT(*) FROM email_accounts WHERE id = 7704`).Scan(&n)
	if n != 1 {
		t.Fatal("the mailbox was deleted")
	}
	rec = httptest.NewRecorder()
	if !f.panel.refuseWhileMailCopyActive(rec, context.Background(), "domain_id = ?", 7703) || rec.Code != http.StatusConflict {
		t.Fatalf("domain: %d", rec.Code)
	}
	if f.panel.refuseWhileMailCopyActive(httptest.NewRecorder(), context.Background(), "domain_id = ?", 7713) {
		t.Fatal("a domain without a copy was refused")
	}
	if _, err := f.panel.db.GetDB().Exec(`UPDATE subscriptions SET status = 'suspended' WHERE id = 7702`); err != nil {
		t.Fatal(err)
	}
	f.panel.mirrorMailCopyRuns(context.Background(), map[string]time.Time{})
	stops := 0
	for i, call := range f.calls {
		if call == "Agent.StopMailCopyV1" && strings.Join(f.reqs[i].(*transport.MailCopyStopRequest).RunIDs, ",") == "mc-del-00000000000000001" {
			stops++
		}
	}
	if stops != 1 {
		t.Fatalf("the suspended subscription's run was not stopped: %v", f.calls)
	}
}

// Refused sign-ins are limited per person and per old server.
func TestMailCopyCheckLimitsRefusedSignIns(t *testing.T) {
	mailCopySignIns.reset()
	t.Cleanup(mailCopySignIns.reset)
	f := newMailCopyFixture(t)
	f.reply = func(method string, args, reply any) error {
		if r, ok := reply.(*transport.MailCopyCheckResponse); ok {
			*r = transport.MailCopyCheckResponse{Code: transport.MailCopyCodeSignInRefused, Class: transport.MailCopyVerifiedFailure}
		}
		return nil
	}
	for i := 0; i < 10; i++ {
		if rec := f.do(t, http.MethodPost, "/check", `{"host":"imap.example.com","account_id":7704,"password":"x"}`, nil); rec.Code != http.StatusOK {
			t.Fatalf("%d: %d", i, rec.Code)
		}
	}
	calls := len(f.calls)
	rec := f.do(t, http.MethodPost, "/check", `{"host":"imap.example.com","account_id":7704,"password":"x"}`, nil)
	if rec.Code != http.StatusTooManyRequests || !strings.Contains(rec.Body.String(), errCodeMailCopySignInLimit) ||
		!strings.Contains(rec.Body.String(), `"minutes"`) || len(f.calls) != calls {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	// Another person at the same old server is refused too (per old server).
	other := &Caller{ID: 7711, Role: roleCustomer, AccountType: core.AccountTypeAccount}
	if rec := f.do(t, http.MethodPost, "/start", `{"host":"imap.example.com","lines":[{"account_id":7704,"password":"x"}]}`, other); rec.Code != http.StatusTooManyRequests {
		t.Fatalf("start at the same old server: %d", rec.Code)
	}
}

// Copying a mailbox again also deletes here what was deleted at the old
// server since the last copy: a Start must carry the person's confirmation
// for a mailbox copied before. A first copy needs none, a run that never left
// waiting does not count, and the other mailboxes of the Start go on.
func TestMailCopyCopyingAgainNeedsTheConfirmation(t *testing.T) {
	f := newMailCopyFixture(t)
	if _, err := f.panel.db.GetDB().Exec(`
		INSERT INTO mail_copy_runs (id, batch_id, domain_id, email_account_id, address, old_host, state, messages_copied, messages_total, started_at, finished_at)
		VALUES ('mc-done-0000000000000001', 'mcb-done-000000000001', 7703, 7704, 'bilgi@magaza.example', 'imap.example.com', 'done', 10, 10,
		        datetime('now', '-1 day'), datetime('now', '-1 day'));
		INSERT INTO mail_copy_runs (id, batch_id, domain_id, email_account_id, address, old_host, state, failure_class, reason_code, finished_at)
		VALUES ('mc-wait-0000000000000001', 'mcb-done-000000000001', 7703, 7705, 'satis@magaza.example', 'imap.example.com', 'stopped',
		        'prerequisite', 'ALREADY_COPYING', datetime('now', '-1 day'));`); err != nil {
		t.Fatal(err)
	}
	copiedBefore := func(account int) any {
		rec := f.do(t, http.MethodPost, "/check", fmt.Sprintf(`{"host":"imap.example.com","account_id":%d,"password":%q}`, account, mcopyMarker), nil)
		var answer map[string]any
		_ = json.Unmarshal(rec.Body.Bytes(), &answer)
		return answer["copied_before"]
	}
	if copiedBefore(7704) != true || copiedBefore(7705) != false {
		t.Fatalf("copied before: %v %v", copiedBefore(7704), copiedBefore(7705))
	}
	starts := func() []string {
		var out []string
		for i, call := range f.calls {
			if call == "Agent.StartMailCopyV1" {
				out = append(out, f.reqs[i].(*transport.MailCopyStartRequest).Target.Address)
			}
		}
		return out
	}
	runOf := func(body []byte, address string) mailCopyRunView {
		var answer struct {
			Runs []mailCopyRunView `json:"runs"`
		}
		_ = json.Unmarshal(body, &answer)
		for _, run := range answer.Runs {
			if run.Address == address {
				return run
			}
		}
		return mailCopyRunView{}
	}
	// Without the confirmation: refused for the copied mailbox only.
	rec := f.do(t, http.MethodPost, "/start", fmt.Sprintf(`{"host":"imap.example.com","lines":[{"account_id":7704,"password":%q},{"account_id":7705,"password":%q}]}`,
		mcopyMarker, mcopyMarker), nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if r := runOf(rec.Body.Bytes(), "bilgi@magaza.example"); r.State != transport.MailCopyStopped ||
		r.Code != transport.MailCopyCodeAgainUnconfirmed || r.Class != transport.MailCopyPrerequisite {
		t.Fatalf("an unconfirmed second copy: %+v", r)
	}
	if r := runOf(rec.Body.Bytes(), "satis@magaza.example"); r.State != transport.MailCopyWaiting {
		t.Fatalf("a first copy beside it: %+v", r)
	}
	if got := starts(); len(got) != 1 || got[0] != "satis@magaza.example" {
		t.Fatalf("the Agent was asked to start %v", got)
	}
	// A refused line does not make a mailbox "copied before" either.
	if copiedBefore(7705) != false {
		t.Fatal("a waiting run counted as a copy")
	}
	// With the confirmation: it starts.
	rec = f.do(t, http.MethodPost, "/start", fmt.Sprintf(`{"host":"imap.example.com","lines":[{"account_id":7704,"password":%q,"copy_again":true}]}`,
		mcopyMarker), nil)
	if r := runOf(rec.Body.Bytes(), "bilgi@magaza.example"); rec.Code != http.StatusOK || r.State != transport.MailCopyWaiting {
		t.Fatalf("a confirmed second copy: %d %s", rec.Code, rec.Body)
	}
	if got := starts(); len(got) != 2 || got[1] != "bilgi@magaza.example" {
		t.Fatalf("the Agent was asked to start %v", got)
	}
}

// The sign-in limit cannot be outrun: Checks sent together against an old
// server that refuses every sign-in reach it at most the limit's number of
// times, and a Start with more unchecked lines than the limit sends at most
// that many runs. Lines a Check proved take no place of the limit, and a
// sign-in that was not refused gives its place back.
func TestMailCopySignInLimitCannotBeOutrun(t *testing.T) {
	f := newMailCopyFixture(t)
	const lines = 12
	for i := 0; i < lines; i++ {
		if _, err := f.panel.db.GetDB().Exec(`INSERT INTO email_accounts (id, domain_id, address, password_hash, quota_mb)
			VALUES (?, 7703, ?, 'managed-by-agent', 100)`, 7720+i, fmt.Sprintf("kutu%d@magaza.example", i)); err != nil {
			t.Fatal(err)
		}
	}
	count := func(method string) int {
		f.mu.Lock()
		defer f.mu.Unlock()
		n := 0
		for _, call := range f.calls {
			if call == method {
				n++
			}
		}
		return n
	}
	// Checks sent together against a refusing old server.
	f.reply = func(method string, args, reply any) error {
		if r, ok := reply.(*transport.MailCopyCheckResponse); ok {
			time.Sleep(20 * time.Millisecond)
			*r = transport.MailCopyCheckResponse{Code: transport.MailCopyCodeSignInRefused, Class: transport.MailCopyVerifiedFailure}
		}
		return nil
	}
	var wg sync.WaitGroup
	codes := make([]int, 30)
	for i := range codes {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			codes[i] = f.do(t, http.MethodPost, "/check", `{"host":"imap.example.com","account_id":7704,"password":"x"}`, nil).Code
		}(i)
	}
	wg.Wait()
	refusedByLimit := 0
	for _, code := range codes {
		if code == http.StatusTooManyRequests {
			refusedByLimit++
		}
	}
	if got := count("Agent.CheckMailCopyV1"); got != 10 || refusedByLimit != 20 {
		t.Fatalf("checks sent together: %d sign-ins, %d refused by the limit", got, refusedByLimit)
	}

	// Lines a Check proved: twelve sign-ins that were not refused give their
	// places back, and the Start of all twelve sends all twelve.
	mailCopySignIns.reset()
	f.reply = nil
	body := func() string {
		var parts []string
		for i := 0; i < lines; i++ {
			parts = append(parts, fmt.Sprintf(`{"account_id":%d,"password":%q}`, 7720+i, mcopyMarker))
		}
		return `{"host":"imap.example.com","lines":[` + strings.Join(parts, ",") + `]}`
	}
	for i := 0; i < lines; i++ {
		if rec := f.do(t, http.MethodPost, "/check", fmt.Sprintf(`{"host":"imap.example.com","account_id":%d,"password":%q}`, 7720+i, mcopyMarker), nil); rec.Code != http.StatusOK {
			t.Fatalf("check %d: %d %s", i, rec.Code, rec.Body)
		}
	}
	if rec := f.do(t, http.MethodPost, "/start", body(), nil); rec.Code != http.StatusOK {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if got := count("Agent.StartMailCopyV1"); got != lines {
		t.Fatalf("checked lines: %d of %d started", got, lines)
	}

	// The same twelve lines unchecked: only the limit's number is sent.
	if _, err := f.panel.db.GetDB().Exec(`UPDATE mail_copy_runs SET state = 'stopped'`); err != nil {
		t.Fatal(err)
	}
	resetMailCopySignedIn()
	rec := f.do(t, http.MethodPost, "/start", body(), nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	var answer struct {
		Runs []mailCopyRunView `json:"runs"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &answer)
	checkFirst := 0
	for _, run := range answer.Runs {
		if run.Code == errCodeMailCopyCheckFirst && run.State == transport.MailCopyStopped && run.Class == transport.MailCopyPrerequisite {
			checkFirst++
		}
	}
	if got := count("Agent.StartMailCopyV1") - lines; got != 10 || checkFirst != 2 {
		t.Fatalf("unchecked lines: %d sent, %d refused (%s)", got, checkFirst, rec.Body)
	}
}

// A run the ten-minute rule ended is stopped once the Agent answers again,
// also when it was the server's only run.
func TestMailCopyOnlyLostRunIsStoppedWhenTheAgentIsBack(t *testing.T) {
	f := newMailCopyFixture(t)
	if _, err := f.panel.db.GetDB().Exec(`INSERT INTO mail_copy_runs (id, batch_id, domain_id, email_account_id, address, old_host, state)
		VALUES ('mc-only-0000000000000001', 'mcb-only-000000000001', 7703, 7704, 'bilgi@magaza.example', 'imap.example.com', 'copying')`); err != nil {
		t.Fatal(err)
	}
	f.reply = func(string, any, any) error { return errors.New("agent unreachable") }
	lost := map[string]time.Time{"mc-only-0000000000000001": time.Now().Add(-mailCopyLostAfter - time.Minute)}
	f.panel.mirrorMailCopyRuns(context.Background(), lost)
	var state, detail string
	_ = f.panel.db.GetDB().QueryRow(`SELECT state, detail FROM mail_copy_runs`).Scan(&state, &detail)
	if state != transport.MailCopyStopped || detail != mailCopyDetailLost {
		t.Fatalf("the ten-minute rule: %s %q", state, detail)
	}
	var stopped []string
	f.reply = func(method string, args, reply any) error {
		if r, ok := reply.(*transport.MailCopyStopResponse); ok {
			stopped = append(stopped, args.(*transport.MailCopyStopRequest).RunIDs...)
			r.Stopped = 1
		}
		return nil
	}
	if f.panel.mirrorMailCopyRuns(context.Background(), lost) {
		t.Fatal("an ended run counted as active")
	}
	f.panel.mirrorMailCopyRuns(context.Background(), lost)
	if strings.Join(stopped, ",") != "mc-only-0000000000000001" {
		t.Fatalf("stopped %v (once)", stopped)
	}
	_ = f.panel.db.GetDB().QueryRow(`SELECT detail FROM mail_copy_runs`).Scan(&detail)
	if detail != mailCopyDetailLostSent {
		t.Fatalf("%q", detail)
	}
}
