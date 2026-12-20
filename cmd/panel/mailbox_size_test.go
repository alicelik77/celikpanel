package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

// A mailbox's size in GB with "no limit" (20 Dec 2026): 0 is a mailbox
// without a size limit in every Panel reader, a plan's largest mailbox refuses
// it for everyone but the administrator, and the copy tool shares the disk
// between the mailboxes of one Start.

func TestMailboxSizeWords(t *testing.T) {
	for mb, want := range map[int]string{0: "no limit", 512: "512 MB", 1024: "1 GB", 1536: "1.5 GB", 102400: "100 GB", 1000: "1000 MB", 10291: "10 GB", 10342: "10.1 GB"} {
		if got := mailboxSizeWords(mb); got != want {
			t.Fatalf("%d MB = %q, want %q", mb, got, want)
		}
	}
}

func TestMailboxSizeCeilingRefusesNoLimitButNotTheAdministrator(t *testing.T) {
	f := newOutgoingFixture(t)
	admin := &Caller{ID: 9601, Role: roleAdmin}
	customer := &Caller{ID: 9602, Role: roleCustomer}
	// No plan limit yet: a customer may choose no limit (an Unlimited plan).
	if f.p.refuseMailboxAbovePlan(httptest.NewRecorder(), outgoingRequest(http.MethodPost, "/", "", customer), 9801, transport.MailboxNoLimit) {
		t.Fatal("no limit was refused without a plan limit")
	}
	if _, err := f.db.Exec(`INSERT INTO mail_plan_limits (owner_kind, owner_id, mailbox_size_mb) VALUES ('plan', 9651, 10240)`); err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	if !f.p.refuseMailboxAbovePlan(w, outgoingRequest(http.MethodPost, "/", "", customer), 9801, transport.MailboxNoLimit) || w.Code != http.StatusForbidden {
		t.Fatalf("no limit under a 10 GB plan: %d %s", w.Code, w.Body)
	}
	var body apiErrorBody
	_ = json.Unmarshal(w.Body.Bytes(), &body)
	if body.Code != errCodeMailboxSizeAbovePlan || body.Reason != "no_limit" || body.Vars["limit"] != "10 GB" || !strings.Contains(body.Error, "at most 10 GB") {
		t.Fatalf("%+v", body)
	}
	w = httptest.NewRecorder()
	if !f.p.refuseMailboxAbovePlan(w, outgoingRequest(http.MethodPost, "/", "", customer), 9801, 20480) {
		t.Fatal("20 GB under a 10 GB plan passed")
	}
	body = apiErrorBody{}
	_ = json.Unmarshal(w.Body.Bytes(), &body)
	if body.Reason != "" || body.Vars["limit"] != "10 GB" {
		t.Fatalf("%+v", body)
	}
	if f.p.refuseMailboxAbovePlan(httptest.NewRecorder(), outgoingRequest(http.MethodPost, "/", "", admin), 9801, transport.MailboxNoLimit) {
		t.Fatal("the administrator was held to the plan")
	}
}

// sizeAgent is the mail test agent that also changes a mailbox's size.
type sizeAgent struct {
	mailMutationPanelAgent
	sizeMu sync.Mutex
	sizes  []transport.UpdateMailQuotaRequest
}

func (a *sizeAgent) UpdateMailQuota(request *transport.UpdateMailQuotaRequest, response *transport.MailMutationResponse) error {
	a.sizeMu.Lock()
	defer a.sizeMu.Unlock()
	a.sizes = append(a.sizes, *request)
	response.Applied = true
	return nil
}

func TestMailboxWithoutLimitIsCreatedAndChangedOnlyWhenAskedFor(t *testing.T) {
	agent := &sizeAgent{mailMutationPanelAgent: mailMutationPanelAgent{addApplied: true}}
	panel2, domainID := newMailMutationPanel(t, agent)
	post := func(body string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		panel2.handleAddEmailAccount(w, httptest.NewRequest(http.MethodPost, "/mail/accounts", strings.NewReader(body)), domainID)
		return w
	}
	// Without a size the request is refused: it is never read as "no limit".
	if w := post(`{"address":"one","password":"Long-enough-1"}`); w.Code != http.StatusBadRequest {
		t.Fatalf("no size: %d %s", w.Code, w.Body)
	}
	if w := post(`{"address":"one","password":"Long-enough-1","quota_mb":-1}`); w.Code != http.StatusBadRequest {
		t.Fatalf("a negative size: %d", w.Code)
	}
	if w := post(`{"address":"one","password":"Long-enough-1","quota_mb":0}`); w.Code != http.StatusOK {
		t.Fatalf("no limit: %d %s", w.Code, w.Body)
	}
	var id, stored int
	if err := panel2.db.GetDB().QueryRow(`SELECT id, quota_mb FROM email_accounts WHERE address = 'one@example.com'`).Scan(&id, &stored); err != nil || stored != 0 {
		t.Fatalf("stored %d %v", stored, err)
	}
	agent.mu.Lock()
	sent := agent.addRequests[len(agent.addRequests)-1]
	agent.mu.Unlock()
	if sent.QuotaMB != transport.MailboxNoLimit {
		t.Fatalf("the Agent was told %d MB", sent.QuotaMB)
	}
	put := func(body string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		panel2.handleUpdateEmailQuota(w, httptest.NewRequest(http.MethodPut, "/mail/accounts", strings.NewReader(body)), domainID)
		return w
	}
	if w := put(fmt.Sprintf(`{"id":%d}`, id)); w.Code != http.StatusBadRequest {
		t.Fatalf("a change without a size: %d", w.Code)
	}
	if w := put(fmt.Sprintf(`{"id":%d,"quota_mb":512}`, id)); w.Code != http.StatusOK {
		t.Fatalf("512 MB: %d %s", w.Code, w.Body)
	}
	if w := put(fmt.Sprintf(`{"id":%d,"quota_mb":0}`, id)); w.Code != http.StatusOK {
		t.Fatalf("back to no limit: %d %s", w.Code, w.Body)
	}
	_ = panel2.db.GetDB().QueryRow(`SELECT quota_mb FROM email_accounts WHERE id = ?`, id).Scan(&stored)
	agent.sizeMu.Lock()
	defer agent.sizeMu.Unlock()
	if stored != 0 || len(agent.sizes) != 2 || agent.sizes[0].QuotaMB != 512 || agent.sizes[1].QuotaMB != 0 {
		t.Fatalf("stored %d, sent %+v", stored, agent.sizes)
	}
}

func TestMailCopyDiskSum(t *testing.T) {
	gb := int64(1 << 30)
	proofs := []mailCopyProof{{needed: 6 * gb, onDisk: 10 * gb}, {needed: 6 * gb, onDisk: 10 * gb}, {needed: 3 * gb, onDisk: 12 * gb}, {needed: 50 * gb}}
	got := mailCopyDiskSum(proofs, []bool{true, true, true, true})
	// 6 fits; 6 more would be 12 > 10: refused; 3 more is 9: fits; the last
	// has no disk reading: not counted.
	if fmt.Sprint(got) != "[false true false false]" {
		t.Fatalf("%v", got)
	}
	if got := mailCopyDiskSum(proofs, []bool{false, true, true, false}); fmt.Sprint(got) != "[false false false false]" {
		t.Fatalf("lines without a Check: %v", got)
	}
}

func TestMailCopyCheckOfANewMailboxWithoutLimit(t *testing.T) {
	f := newMailCopyFixture(t)
	f.reply = func(_ string, _ any, reply any) error {
		if r, ok := reply.(*transport.MailCopyCheckResponse); ok {
			*r = transport.MailCopyCheckResponse{SignedIn: true, NeededBytes: 9 << 30, HereRoomBytes: 4 << 30, HereDiskRoomBytes: 4 << 30,
				RoomReason: transport.MailCopyRoomDisk}
		}
		return nil
	}
	rec := f.do(t, http.MethodPost, "/check", `{"host":"imap.example.com","address":"yeni@magaza.example","password":"x"}`, nil)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "MAIL_COPY_SIZE_INVALID") {
		t.Fatalf("a new mailbox without a size: %d %s", rec.Code, rec.Body)
	}
	rec = f.do(t, http.MethodPost, "/check", `{"host":"imap.example.com","address":"yeni@magaza.example","quota_mb":0,"password":"x"}`, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if last := f.reqs[len(f.reqs)-1].(*transport.MailCopyCheckRequest); last.Target.Exists || last.Target.QuotaMB != transport.MailboxNoLimit {
		t.Fatalf("%+v", last.Target)
	}
	var answer map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &answer)
	if answer["room_reason"] != "disk" || answer["here_disk_room_bytes"] != float64(4<<30) {
		t.Fatalf("%v", answer)
	}
}

func TestMailCopyStartRefusesWhatTheDiskCannotTakeTogether(t *testing.T) {
	f := newMailCopyFixture(t)
	f.reply = func(_ string, _ any, reply any) error {
		switch r := reply.(type) {
		case *transport.MailCopyCheckResponse:
			*r = transport.MailCopyCheckResponse{SignedIn: true, NeededBytes: 6 << 30, HereRoomBytes: 10 << 30, HereDiskRoomBytes: 10 << 30, Fits: true}
		case *transport.MailCopyStartResponse:
			r.Accepted = true
		}
		return nil
	}
	for _, id := range []int{7704, 7705} {
		if rec := f.do(t, http.MethodPost, "/check", fmt.Sprintf(`{"host":"imap.example.com","account_id":%d,"password":"x"}`, id), nil); rec.Code != http.StatusOK {
			t.Fatalf("%d %s", rec.Code, rec.Body)
		}
	}
	rec := f.do(t, http.MethodPost, "/start", `{"host":"imap.example.com","lines":[{"account_id":7704,"password":"x"},{"account_id":7705,"password":"x"}]}`, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	var answer struct {
		Runs []mailCopyRunView `json:"runs"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &answer)
	byAddress := map[string]mailCopyRunView{}
	for _, run := range answer.Runs {
		byAddress[run.Address] = run
	}
	if r := byAddress["bilgi@magaza.example"]; r.State != transport.MailCopyWaiting {
		t.Fatalf("the first line: %+v", r)
	}
	if r := byAddress["satis@magaza.example"]; r.State != transport.MailCopyStopped || r.Code != transport.MailCopyCodeDiskLow || r.Class != transport.MailCopyPrerequisite {
		t.Fatalf("the second line: %+v", r)
	}
	starts := 0
	for _, req := range f.reqs {
		if start, ok := req.(*transport.MailCopyStartRequest); ok {
			starts++
			if start.Target.Address != "bilgi@magaza.example" {
				t.Fatalf("a refused line was sent: %+v", start.Target)
			}
		}
	}
	if starts != 1 {
		t.Fatalf("%d starts", starts)
	}
}

func TestMailCopyRunsShowTheAmountRead(t *testing.T) {
	f := newMailCopyFixture(t)
	rec := f.do(t, http.MethodPost, "/start", `{"host":"imap.example.com","lines":[{"account_id":7704,"password":"x"}]}`, nil)
	var answer struct {
		Runs []mailCopyRunView `json:"runs"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &answer)
	if len(answer.Runs) != 1 {
		t.Fatalf("%s", rec.Body)
	}
	id := answer.Runs[0].ID
	t.Cleanup(func() { forgetMailCopyBytes(nil) })
	f.reply = func(_ string, _ any, reply any) error {
		if r, ok := reply.(*transport.MailCopyStatusResponse); ok {
			r.Runs = []transport.MailCopyRunStatus{{RunID: id, Known: true, State: transport.MailCopyCopying, FolderIndex: 7, FolderTotal: 19,
				MessagesTotal: 34779, BytesRead: 85 << 20}}
		}
		return nil
	}
	f.panel.mirrorMailCopyRuns(context.Background(), map[string]time.Time{})
	runs, err := f.panel.mailCopyRuns(context.Background(), 7703, "")
	if err != nil || len(runs) != 1 || runs[0].State != transport.MailCopyCopying || runs[0].BytesRead != 85<<20 || runs[0].MessagesCopied != 0 {
		t.Fatalf("%+v %v", runs, err)
	}
	// Done: no amount is shown any more.
	f.reply = func(_ string, _ any, reply any) error {
		if r, ok := reply.(*transport.MailCopyStatusResponse); ok {
			r.Runs = []transport.MailCopyRunStatus{{RunID: id, Known: true, State: transport.MailCopyDone, FolderIndex: 19, FolderTotal: 19,
				MessagesCopied: 34779, MessagesTotal: 34779, BytesRead: 900 << 20}}
		}
		return nil
	}
	f.panel.mirrorMailCopyRuns(context.Background(), map[string]time.Time{})
	runs, _ = f.panel.mailCopyRuns(context.Background(), 7703, "")
	if len(runs) != 1 || runs[0].State != transport.MailCopyDone || runs[0].BytesRead != 0 || mailCopyBytesOf(id) != 0 {
		t.Fatalf("%+v", runs)
	}
}
