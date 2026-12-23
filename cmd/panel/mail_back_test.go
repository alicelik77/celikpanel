package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/transport"
)

// Bringing mail back: who may ask, for which mailboxes, and what the activity
// log keeps.

const backPath = "/api/v1/domains/9902/mail/restore"

type mailBackFixture struct {
	*mailNightFixture
	mu     sync.Mutex
	calls  []string
	look   transport.MailBackLookRequest
	put    transport.MailBackPutRequest
	status transport.MailBackStatusResponse
	refuse string
}

func newMailBackFixture(t *testing.T) *mailBackFixture {
	t.Helper()
	f := &mailBackFixture{mailNightFixture: newMailNightFixture(t)}
	f.status = transport.MailBackStatusResponse{Known: true, State: transport.MailBackReady, Parts: []transport.MailBackPart{
		{AccountID: nightBoxOne, Address: "info@customer.matrix.test", Missing: 3, Detail: "technical", Folders: []transport.MailBackFolder{{Name: "", Missing: 3}}}}}
	saved, savedEvery, savedLost := mailBackAgent, mailBackFollowEvery, mailBackFollowLost
	mailBackFollowEvery = time.Millisecond
	mailBackAgent = func(_ *Panel, _ context.Context, call string, req, resp any) error {
		f.mu.Lock()
		defer f.mu.Unlock()
		if call != "status" {
			f.calls = append(f.calls, call)
		}
		answer := transport.MailBackAnswer{Accepted: f.refuse == "", Code: f.refuse}
		switch call {
		case "copies":
			*resp.(*transport.MailBackCopiesResponse) = transport.MailBackCopiesResponse{Copies: []transport.MailBackCopy{{At: "2026-12-22T02:30:00Z", Messages: 5}}}
			f.look.Mailboxes = req.(*transport.MailBackCopiesRequest).Mailboxes
		case "look":
			f.look = *req.(*transport.MailBackLookRequest)
			*resp.(*transport.MailBackAnswer) = answer
		case "status":
			got := f.status
			got.Parts = slices.Clone(f.status.Parts)
			*resp.(*transport.MailBackStatusResponse) = got
		case "messages":
			*resp.(*transport.MailBackMessagesResponse) = transport.MailBackMessagesResponse{Messages: []transport.MailBackMessage{
				{At: "2026-12-20T10:00:00Z", From: "Ada <ada@example.test>", Subject: "Private words", Bytes: 9}}}
		case "put":
			f.put = *req.(*transport.MailBackPutRequest)
			answer.Chosen = 2
			f.status.State = transport.MailBackPutting
			*resp.(*transport.MailBackAnswer) = answer
		case "stop":
			*resp.(*transport.MailBackAnswer) = answer
		default:
			return errors.New(call)
		}
		return nil
	}
	t.Cleanup(func() {
		// No follower may outlive the test's database.
		f.set(func() { f.status = transport.MailBackStatusResponse{} })
		time.Sleep(30 * time.Millisecond)
		mailBackAgent, mailBackFollowEvery, mailBackFollowLost = saved, savedEvery, savedLost
	})
	return f
}

func (f *mailBackFixture) set(change func()) {
	f.mu.Lock()
	defer f.mu.Unlock()
	change()
}

// start makes a comparison as a user and returns its job.
func (f *mailBackFixture) start(t *testing.T, user int, body string) string {
	t.Helper()
	recorder := f.as(t, user, http.MethodPost, backPath, body)
	wantStatus(t, recorder, http.StatusOK, "")
	var answer struct {
		Job      string `json:"job"`
		Accepted bool   `json:"accepted"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &answer); err != nil || !answer.Accepted || !transport.ValidMailBackJobID(answer.Job) {
		t.Fatalf("answer = %s, %v", recorder.Body.String(), err)
	}
	return answer.Job
}

const backLookOne = `{"mailbox":9931,"until":"2026-12-22T02:30:00Z"}`

func TestMailBackFromTheListToTheLog(t *testing.T) {
	f := newMailBackFixture(t)
	wantStatus(t, f.as(t, authzMatrixCustomerID, http.MethodGet, backPath+"?mailbox=0", ""), http.StatusOK, "")
	if len(f.look.Mailboxes) != 2 {
		t.Fatalf("every mailbox of the domain: %+v", f.look.Mailboxes)
	}
	job := f.start(t, authzMatrixCustomerID, backLookOne)
	if f.look.JobID != job || f.look.DomainID != 9902 || !slices.Equal(f.look.Mailboxes, []transport.MailBackMailbox{{AccountID: nightBoxOne, Address: "info@customer.matrix.test"}}) {
		t.Fatalf("look = %+v", f.look)
	}
	status := f.as(t, authzMatrixCustomerID, http.MethodGet, backPath+"/status?job="+job, "")
	if body := status.Body.String(); status.Code != http.StatusOK || !strings.Contains(body, `"missing":3`) || strings.Contains(body, "technical") {
		t.Fatalf("status = %d %s", status.Code, body)
	}
	page := backPath + "/messages?part=0&folder=0&from=0&job=" + job
	if got := f.as(t, authzMatrixCustomerID, http.MethodGet, page, ""); !strings.Contains(got.Body.String(), "Private words") {
		t.Fatalf("messages = %s", got.Body.String())
	}
	// The administrator may look too, but not through the customer's look:
	// each look is logged with the person who looks.
	if got := f.as(t, authzMatrixAdminID, http.MethodGet, page, ""); strings.Contains(got.Body.String(), "Private words") || !strings.Contains(got.Body.String(), transport.MailBackCodeGone) {
		t.Fatalf("another person's list: %s", got.Body.String())
	}
	if got := f.as(t, authzMatrixAdminID, http.MethodGet, backPath+"/status?job="+job, ""); !strings.Contains(got.Body.String(), `"known":false`) {
		t.Fatalf("another person's status: %s", got.Body.String())
	}
	put := `{"job":"` + job + `","choices":[{"part":0,"folder":0,"rows":[0,2]}]}`
	if got := f.as(t, authzMatrixAdminID, http.MethodPost, backPath+"/put", put); !strings.Contains(got.Body.String(), transport.MailBackCodeGone) || slices.Contains(f.calls, "put") {
		t.Fatalf("another person's return: %s", got.Body.String())
	}
	wantStatus(t, f.as(t, authzMatrixCustomerID, http.MethodPost, backPath+"/put", put), http.StatusOK, "")
	if f.put.JobID != job || len(f.put.Choices) != 1 || !slices.Equal(f.put.Choices[0].Rows, []int{0, 2}) {
		t.Fatalf("put = %+v", f.put)
	}
	// While mail comes back everyone who may manage the domain sees it.
	if got := f.as(t, authzMatrixAdminID, http.MethodGet, backPath+"/status?job="+job, ""); !strings.Contains(got.Body.String(), `"known":true`) {
		t.Fatalf("a running return is hidden: %s", got.Body.String())
	}
	f.set(func() {
		f.status.State = transport.MailBackDone
		f.status.Parts[0].Restored, f.status.Parts[0].Skipped = 1, 1
	})
	for i := 0; f.count(t, `SELECT COUNT(*) FROM audit_logs WHERE action = 'mail.back.end'`) == 0; i++ {
		if i > 200 {
			t.Fatal("how it ended is not in the log")
		}
		time.Sleep(10 * time.Millisecond)
	}
	for action, want := range map[string]string{"mail.back.look": `"mailbox":"info@customer.matrix.test"`, "mail.back.start": `"messages":2`, "mail.back.end": `"messages":1`} {
		var details string
		var user int
		if err := f.panel.db.GetDB().QueryRow(`SELECT user_id, details FROM audit_logs WHERE action = ? AND resource_type = 'domain' AND resource_id = 9902`, action).
			Scan(&user, &details); err != nil {
			t.Fatalf("%s: %v", action, err)
		}
		if user != authzMatrixCustomerID || !strings.Contains(details, want) {
			t.Fatalf("%s: user %d, %s", action, user, details)
		}
	}
	if f.count(t, `SELECT COUNT(*) FROM audit_logs WHERE details LIKE '%Private%' OR details LIKE '%ada@%'`) != 0 {
		t.Fatal("a sender or a subject is in the log")
	}
}

func TestMailBackAsksForTheMailboxAgain(t *testing.T) {
	f := newMailBackFixture(t)
	// A mailbox of another domain is nobody's here.
	wantStatus(t, f.as(t, authzMatrixCustomerID, http.MethodPost, backPath, `{"mailbox":9933,"until":"2026-12-22T02:30:00Z"}`), http.StatusNotFound, errCodeMailBackNoBox)
	job := f.start(t, authzMatrixCustomerID, backLookOne)
	put := `{"job":"` + job + `","choices":[{"part":0,"folder":0,"all":true}]}`
	f.exec(t, `UPDATE email_accounts SET address = 'other@customer.matrix.test' WHERE id = ?`, nightBoxOne)
	wantStatus(t, f.as(t, authzMatrixCustomerID, http.MethodPost, backPath+"/put", put), http.StatusConflict, errCodeMailBackNotNow)
	if slices.Contains(f.calls, "put") {
		t.Fatal("mail came back into a mailbox that is no longer the same")
	}
	f.refuse = transport.MailBackCodeBusy
	if got := f.as(t, authzMatrixCustomerID, http.MethodPost, backPath, backLookOne); got.Code != http.StatusOK || !strings.Contains(got.Body.String(), `"accepted":false`) ||
		!strings.Contains(got.Body.String(), transport.MailBackCodeBusy) {
		t.Fatalf("a refusal: %d %s", got.Code, got.Body.String())
	}
	if n := f.count(t, `SELECT COUNT(*) FROM audit_logs WHERE action = 'mail.back.look'`); n != 1 {
		t.Fatalf("%d looks in the log, want 1", n)
	}
	for _, body := range []string{`{}`, `{"mailbox":-1,"until":"2026-12-22T02:30:00Z"}`, `{"mailbox":0,"until":"yesterday"}`} {
		wantStatus(t, f.as(t, authzMatrixCustomerID, http.MethodPost, backPath, body), http.StatusBadRequest, "")
	}
	wantStatus(t, f.as(t, authzMatrixCustomerID, http.MethodGet, backPath+"/messages?part=0&folder=0&from=-1&job="+job, ""), http.StatusBadRequest, "")
}

// Reading senders and subjects is managing the mailbox: every call needs both
// rights, and an additional user the management of both.
func TestMailBackNeedsBothRightsToReadToo(t *testing.T) {
	f := newMailBackFixture(t)
	job := f.start(t, authzMatrixCustomerID, backLookOne)
	all := []struct{ method, path, body string }{
		{http.MethodGet, backPath + "?mailbox=0", ""},
		{http.MethodPost, backPath, backLookOne},
		{http.MethodGet, backPath + "/status?job=" + job, ""},
		{http.MethodGet, backPath + "/messages?part=0&folder=0&from=0&job=" + job, ""},
		{http.MethodPost, backPath + "/put", `{"job":"` + job + `","choices":[{"part":0,"folder":0,"all":true}]}`},
		{http.MethodPost, backPath + "/stop", `{"job":"` + job + `"}`},
	}
	before := len(f.calls)
	closed := func(who, token string) {
		t.Helper()
		for _, one := range all {
			if got := f.send(t, one.method, one.path, token, one.body); got.Code == http.StatusOK {
				t.Fatalf("%s: %s %s answered %s", who, one.method, one.path, got.Body.String())
			}
		}
		if len(f.calls) != before {
			t.Fatalf("%s: the Agent was asked: %v", who, f.calls[before:])
		}
	}
	closed("another customer", f.tokens[authzMatrixOutsiderID])
	closed("a member without a grant", f.memberToken)
	grantTeamMemberDomainCapability(t, &f.authzMatrixFixture, authzMatrixCustomerDomainID, core.TeamCapabilityMail, core.TeamPermissionManage)
	closed("a member with mail only", f.memberToken)
	grantTeamMemberDomainCapability(t, &f.authzMatrixFixture, authzMatrixCustomerDomainID, core.TeamCapabilityBackups, core.TeamPermissionView)
	closed("a member who may only see backups", f.memberToken)
	if got := f.as(t, authzMatrixResellerID, http.MethodGet, all[0].path, ""); got.Code != http.StatusOK {
		t.Fatalf("the reseller of the customer: %d %s", got.Code, got.Body.String())
	}
	before = len(f.calls)
	for _, right := range []string{rightMail, rightBackups} {
		rightsFixture{accountsFixture: f.accountsFixture}.setCustom(t, 9802, newRightsSet(false, true, everyPermissionBut(right)...))
		closed("a plan without "+right, f.tokens[authzMatrixCustomerID])
	}
}
