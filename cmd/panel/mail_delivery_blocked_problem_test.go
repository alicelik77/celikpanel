package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/transport"
)

// Fix round 1 (19 Dec 2026): mail Postfix cannot deliver because of its
// limits on one mailbox file waits in the active queue, which the deferred
// count never sees. Problems now names it from one read of the mail policy in
// the mail queue's round; that read only reads.

func TestMailDeliveryBlockedIsAProblemAndAFailedReadKeepsIt(t *testing.T) {
	restoreRead, restoreStart, restorePolicy := readMailQueueSummary, startMailQueueRead, readMailPolicyBlocked
	mailQueueProblemReading = mailQueueReading{}
	t.Cleanup(func() {
		readMailQueueSummary, startMailQueueRead, readMailPolicyBlocked = restoreRead, restoreStart, restorePolicy
		mailQueueProblemReading = mailQueueReading{}
	})
	installed := true
	readMailQueueSummary = func(*Panel, context.Context) (core.PostfixQueueResult, error) {
		return core.PostfixQueueResult{Installed: installed, Summary: core.PostfixSummary{Active: 3}}, nil
	}
	policyReads := 0
	var answer transport.MailPolicyResponse
	var failure error
	readMailPolicyBlocked = func(*Panel, context.Context) (transport.MailPolicyResponse, error) {
		policyReads++
		return answer, failure
	}
	var pending func()
	startMailQueueRead = func(run func()) { pending = run }
	p := &Panel{}
	postfix := []serviceObservation{{ID: "postfix", IsInstalled: true}}
	round := func() ([]monitoringProblem, *monitoringUnknown) {
		t.Helper()
		mailQueueProblemReading.mu.Lock()
		mailQueueProblemReading.at = time.Time{}
		mailQueueProblemReading.mu.Unlock()
		pending = nil
		p.mailQueueProblems(postfix, time.Now())
		if pending == nil {
			t.Fatal("no round started")
		}
		pending()
		return mailDeliveryProblems(postfix)
	}

	// Not installed: no read and no line.
	if problems, unknown := mailDeliveryProblems([]serviceObservation{{ID: "nginx", IsInstalled: true}}); problems != nil || unknown != nil {
		t.Fatalf("without Postfix: %+v %+v", problems, unknown)
	}
	// Before the first round: checking, never fine.
	if problems, unknown := mailDeliveryProblems(postfix); problems != nil || unknown == nil || unknown.Source != "mail_policy" || unknown.Reason != "checking" {
		t.Fatalf("before a read: %+v %+v", problems, unknown)
	}
	// Healthy: no line.
	if problems, unknown := round(); problems != nil || unknown != nil || policyReads != 1 {
		t.Fatalf("healthy: %+v %+v reads %d", problems, unknown, policyReads)
	}
	// Blocked: one critical line for the administrator, opening the Postfix page.
	answer = transport.MailPolicyResponse{Policy: transport.MailPolicy{
		DeliveryBlocked: transport.MailPolicyBlockedFileLimit, BlockedBy: []string{"virtual_mailbox_limit", "mailbox_size_limit"},
	}}
	problems, unknown := round()
	want := monitoringProblem{Key: "mail_delivery_blocked:mailbox_file_limit", Kind: "mail_delivery_blocked", Severity: "critical", Actor: "administrator",
		Subject: "mailbox_file_limit", Reason: "mailbox_file_limit", Name: "virtual_mailbox_limit, mailbox_size_limit",
		Action: monitoringProblemAction{Kind: "open", To: "/components/postfix"}}
	if unknown != nil || len(problems) != 1 {
		t.Fatalf("blocked: %+v %+v", problems, unknown)
	}
	problems[0].ObservedAt = ""
	if !reflect.DeepEqual(problems[0], want) {
		t.Fatalf("blocked line = %+v, want %+v", problems[0], want)
	}
	// A value Postfix refuses: the server owner corrects it on the server.
	answer = transport.MailPolicyResponse{Policy: transport.MailPolicy{
		DeliveryBlocked: transport.MailPolicyBlockedFileLimitInvalid, BlockedBy: []string{"virtual_mailbox_limit"},
	}}
	if problems, unknown := round(); unknown != nil || len(problems) != 1 || problems[0].Actor != "server_owner" ||
		problems[0].Reason != transport.MailPolicyBlockedFileLimitInvalid {
		t.Fatalf("refused value: %+v %+v", problems, unknown)
	}
	// A read that fails is unknown and keeps the known problem.
	failure = errors.New("agent unreachable")
	if problems, unknown := round(); len(problems) != 1 || unknown == nil || unknown.Reason != "unreadable" {
		t.Fatalf("failed read after blocked: %+v %+v", problems, unknown)
	}
	// A refused read (unreadable policy) is the same.
	failure = nil
	answer = transport.MailPolicyResponse{Code: transport.MailPolicyUnreadable, Error: "x"}
	readMailPolicyBlocked = func(*Panel, context.Context) (transport.MailPolicyResponse, error) {
		policyReads++
		return answer, errors.New("refused: " + answer.Code)
	}
	if problems, unknown := round(); len(problems) != 1 || unknown == nil || unknown.Reason != "unreadable" {
		t.Fatalf("refused read after blocked: %+v %+v", problems, unknown)
	}
	// Fixed: the next good read clears it.
	readMailPolicyBlocked = func(*Panel, context.Context) (transport.MailPolicyResponse, error) {
		policyReads++
		return transport.MailPolicyResponse{}, nil
	}
	if problems, unknown := round(); problems != nil || unknown != nil {
		t.Fatalf("after the fix: %+v %+v", problems, unknown)
	}
	// The queue says Postfix is not installed: the policy is not read.
	installed = false
	before := policyReads
	if problems, unknown := round(); problems != nil || unknown != nil || policyReads != before {
		t.Fatalf("queue without Postfix: %+v %+v reads %d→%d", problems, unknown, before, policyReads)
	}
}

// Review of #501, should-fix 1: the alert's mail is chosen from the subject
// the row was opened with, so each case has its own key. A change of case
// opens a new alert with the right words, and the row an earlier release
// stored under the bare kind closes as any alert that is gone does.
func TestMailDeliveryBlockedAlertKeyCarriesTheCase(t *testing.T) {
	_, db := metricsTestDB(t)
	ctx := context.Background()
	settings := alertSettings{DelayMinutes: 5, Email: true}
	now := time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)
	step := func(at time.Time, problems ...monitoringProblem) {
		t.Helper()
		if err := applyAlertProblems(ctx, db, problemsWith(problems...), settings, at, nil); err != nil {
			t.Fatal(err)
		}
	}
	mailQueueProblemReading = mailQueueReading{}
	t.Cleanup(func() { mailQueueProblemReading = mailQueueReading{} })
	line := func(code string) monitoringProblem {
		t.Helper()
		c := &mailQueueProblemReading
		c.mu.Lock()
		c.at, c.installed, c.policyAt, c.policyFailed = now, true, now, false
		c.blocked, c.blockedBy = code, []string{"virtual_mailbox_limit"}
		c.mu.Unlock()
		problems, unknown := mailDeliveryProblems([]serviceObservation{{ID: "postfix", IsInstalled: true}})
		if len(problems) != 1 || unknown != nil {
			t.Fatalf("%s: %+v %+v", code, problems, unknown)
		}
		return problems[0]
	}
	fileLimit, invalid := line(transport.MailPolicyBlockedFileLimit), line(transport.MailPolicyBlockedFileLimitInvalid)
	if fileLimit.Key == invalid.Key {
		t.Fatalf("both cases share the key %q", fileLimit.Key)
	}
	// An earlier release's row: the bare kind as its key, open.
	old := fileLimit
	old.Key = "mail_delivery_blocked"
	step(now, old)
	step(now.Add(6*time.Minute), old)
	if state, _ := alertState(t, db, "mail_delivery_blocked"); state != "open" {
		t.Fatalf("old row: %q", state)
	}
	// After the update the read says the value is refused: a new row with
	// that subject; the old row clears and resolves after the clear delay.
	at := now.Add(7 * time.Minute)
	for minute := 0; minute <= 16; minute++ {
		step(at.Add(time.Duration(minute)*time.Minute), invalid)
	}
	if state, _ := alertState(t, db, "mail_delivery_blocked"); state != "resolved" {
		t.Fatalf("the old key stayed %q", state)
	}
	var subject, state string
	if err := db.QueryRow(`SELECT subject, state FROM monitoring_alerts WHERE key = ?`, invalid.Key).Scan(&subject, &state); err != nil {
		t.Fatal(err)
	}
	if subject != transport.MailPolicyBlockedFileLimitInvalid || state != "open" {
		t.Fatalf("new row: %q %q", subject, state)
	}
	refused, _ := alertLine(pendingAlertMail{kind: "mail_delivery_blocked", subject: subject})
	repairable, _ := alertLine(pendingAlertMail{kind: "mail_delivery_blocked", subject: transport.MailPolicyBlockedFileLimit})
	if refused == "" || refused == repairable {
		t.Fatalf("the refused case's mail names the other case: %q", refused)
	}
}

func TestMailDeliveryBlockedHasAnAlertSourceAndWords(t *testing.T) {
	if problemSource["mail_delivery_blocked"] != "mail_policy" {
		t.Fatal("a failed read would clear the alert")
	}
	if _, ok := problemKindOrder["mail_delivery_blocked"]; !ok {
		t.Fatal("no order for the kind")
	}
	for _, subject := range []string{transport.MailPolicyBlockedFileLimit, transport.MailPolicyBlockedFileLimitInvalid} {
		en, tr := alertLine(pendingAlertMail{kind: "mail_delivery_blocked", subject: subject, name: "virtual_mailbox_limit"})
		if en == "" || tr == "" || en == "A monitored problem lasts. Open Monitoring for details." {
			t.Fatalf("%s: %q %q", subject, en, tr)
		}
	}
}

// A save that raised a limit says so in its answer and in the audit row;
// nothing is said when none was. The repair has its own step.
func TestMailPolicySaveSaysWhatItRaised(t *testing.T) {
	raised := []transport.MailPolicyRaise{
		{Name: "virtual_mailbox_limit", From: "51200000", FromBytes: 51200000, To: 62914560},
		{Name: "mailbox_size_limit", From: "$my_limit", FromBytes: 40000000, To: 62914560},
	}
	if got := mailPolicyRaisedDetails(raised); !reflect.DeepEqual(got, map[string]any{
		"mailbox_file_limit_raised":       "51200000 → 62914560",
		"local_mailbox_file_limit_raised": "$my_limit (40000000) → 62914560",
	}) {
		t.Fatalf("details = %v", got)
	}
	if mailPolicyRaisedDetails(nil) != nil {
		t.Fatal("details without a raise")
	}
	// Review of #501, should-fix 2: a message size of 0 sets the limits to 0,
	// which is "no limit"; the row says so and never "→ 0".
	if got := mailPolicyRaisedDetails([]transport.MailPolicyRaise{
		{Name: "virtual_mailbox_limit", From: "51200000", FromBytes: 51200000, To: 0},
		{Name: "mailbox_size_limit", From: "$my_limit", FromBytes: 40000000, To: 0},
	}); !reflect.DeepEqual(got, map[string]any{
		"mailbox_file_limit_unlimited":       "51200000",
		"local_mailbox_file_limit_unlimited": "$my_limit (40000000)",
	}) {
		t.Fatalf("details for no limit = %v", got)
	}
	for _, tc := range []struct {
		raised []transport.MailPolicyRaise
		repair bool
	}{{raised: raised}, {repair: true}} {
		agent := &mailPolicyTestAgent{set: transport.MailPolicyResponse{
			Policy: transport.MailPolicy{MessageSizeMB: 60, Version: "mp1-def"}, Applied: transport.MailPolicyAppliedReloaded, Raised: tc.raised,
		}}
		panel := newMailPolicyTestPanel(t, agent)
		body := `{"message_size_mb":60,"dnsbl_zones":[],"outbound_rate_limit":0,"version":"mp1-abc"}`
		if tc.repair {
			body = `{"message_size_mb":60,"dnsbl_zones":[],"outbound_rate_limit":0,"version":"mp1-abc","repair_delivery":true}`
		}
		recorder := httptest.NewRecorder()
		panel.handleMailPolicy(recorder, mailPolicyRequest("PUT", body))
		if recorder.Code != 200 {
			t.Fatalf("answer = %d %s", recorder.Code, recorder.Body.String())
		}
		var got struct {
			Raised []transport.MailPolicyRaise `json:"raised"`
		}
		if err := json.Unmarshal(recorder.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got.Raised, tc.raised) {
			t.Fatalf("raised = %+v, want %+v", got.Raised, tc.raised)
		}
		// The row as recorded: in the table, or waiting to be saved (this
		// fixture has no user 1, so the table can refuse it).
		var details sql.NullString
		err := panel.db.GetDB().QueryRow(`SELECT details FROM audit_logs WHERE action = 'mail.policy' ORDER BY id DESC LIMIT 1`).Scan(&details)
		if err == sql.ErrNoRows {
			panel.auditPending.mu.Lock()
			for _, entry := range panel.auditPending.entries {
				if entry.Record.Action == "mail.policy" {
					details, err = sql.NullString{String: entry.Record.Details, Valid: entry.Record.Details != ""}, nil
				}
			}
			panel.auditPending.mu.Unlock()
		}
		if err != nil {
			t.Fatal(err)
		}
		if details.Valid != (tc.raised != nil) || (tc.raised != nil && details.String != `{"local_mailbox_file_limit_raised":"$my_limit (40000000) → 62914560","mailbox_file_limit_raised":"51200000 → 62914560"}`) {
			t.Fatalf("audit details = %+v for raised %+v", details, tc.raised)
		}
	}
}
