package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/transport"
)

// The nightly copies of mailboxes: when they are made, what is recorded, who
// may see and start them, and what a deletion does with them.

type mailNightFixture struct {
	accountsFixture
	now    time.Time
	made   []transport.MailNightMakeRequest
	ended  []transport.MailNightFinishRequest
	copies map[int]int
	answer func(transport.MailNightMakeRequest) (transport.MailNightMakeResponse, error)
	finish func(transport.MailNightFinishRequest) (transport.MailNightFinishResponse, error)
}

const (
	nightBoxOne   = 9931
	nightBoxTwo   = 9932
	nightBoxOther = 9933
)

func newMailNightFixture(t *testing.T) *mailNightFixture {
	t.Helper()
	f := &mailNightFixture{accountsFixture: newAccountsFixture(t), now: time.Date(2026, 12, 23, 14, 0, 0, 0, time.UTC), copies: map[int]int{}}
	f.exec(t, `INSERT INTO email_accounts (id, domain_id, address, password_hash, quota_mb) VALUES
		(?, 9902, 'info@customer.matrix.test', '{SCHEME}one', 1024), (?, 9902, 'sales@customer.matrix.test', '{SCHEME}two', 0),
		(?, 9903, 'box@outsider.matrix.test', '{SCHEME}three', 500)`, nightBoxOne, nightBoxTwo, nightBoxOther)
	f.answer = func(req transport.MailNightMakeRequest) (transport.MailNightMakeResponse, error) {
		return transport.MailNightMakeResponse{Token: "000001-20261223T140000Z-" + req.Kind, Messages: 5, Webmail: "none"}, nil
	}
	f.finish = func(req transport.MailNightFinishRequest) (transport.MailNightFinishResponse, error) {
		if !req.Keep {
			return transport.MailNightFinishResponse{}, nil
		}
		f.copies[req.AccountID]++
		return transport.MailNightFinishResponse{Kept: true, MailNightHeld: transport.MailNightHeld{Copies: f.copies[req.AccountID],
			NewestAt: mailNightStamp(f.now), OldestAt: mailNightStamp(f.now), Bytes: 4096}}, nil
	}
	savedMake, savedFinish, savedNow := mailNightAgent, mailNightAgentFinish, mailNightNow
	mailNightAgent = func(_ *Panel, _ context.Context, req transport.MailNightMakeRequest) (transport.MailNightMakeResponse, error) {
		f.made = append(f.made, req)
		return f.answer(req)
	}
	mailNightAgentFinish = func(_ *Panel, _ context.Context, req transport.MailNightFinishRequest) (transport.MailNightFinishResponse, error) {
		f.ended = append(f.ended, req)
		return f.finish(req)
	}
	mailNightNow = func() time.Time { return f.now }
	t.Cleanup(func() { mailNightAgent, mailNightAgentFinish, mailNightNow = savedMake, savedFinish, savedNow })
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/domains/", f.panel.handleDomainSubroute)
	mux.HandleFunc(mailNightsPath, f.panel.handleMailNights)
	f.handler = provingAuth(f.panel, mux)
	return f
}

func (f *mailNightFixture) run() { f.panel.runMailNights(context.Background()) }

func (f *mailNightFixture) accounts() []int {
	out := []int{}
	for _, one := range f.made {
		out = append(out, one.AccountID)
	}
	return out
}

func (f *mailNightFixture) row(t *testing.T, accountID int, column string) string {
	t.Helper()
	var value string
	if err := f.panel.db.GetDB().QueryRow(`SELECT CAST(`+column+` AS TEXT) FROM mail_night_copies WHERE account_id = ?`, accountID).Scan(&value); err != nil {
		t.Fatal(err)
	}
	return value
}

func TestMailNightsStartByThemselvesAndOnceANight(t *testing.T) {
	f := newMailNightFixture(t)
	f.exec(t, `INSERT INTO email_forwardings (domain_id, source, destination, keep_in_mailbox) VALUES (9902, 'info@customer.matrix.test', 'a@example.test,b@example.test', 1)`)
	f.exec(t, `INSERT INTO mail_catch_all (domain_id, destination) VALUES (9902, 'info@customer.matrix.test')`)
	f.exec(t, `INSERT INTO mailbox_recovery_addresses (email_account_id, address, subscription_id, owner_user_id, set_at) VALUES (?, 'me@example.test', 9802, 9703, '2026-12-01')`, nightBoxOne)
	f.exec(t, `INSERT INTO email_autoresponders (account_id, enabled, subject, message, addresses) VALUES (?, 1, 'Away', 'Back on Monday', '["info@customer.matrix.test"]')`, nightBoxOne)
	// Nothing was pressed: the first run after the update copies all.
	f.run()
	if got := f.accounts(); !slices.Equal(got, []int{nightBoxOne, nightBoxTwo, nightBoxOther}) {
		t.Fatalf("copied %v", got)
	}
	one := f.made[0]
	if one.Kind != transport.MailNightKindNight || one.DomainID != 9902 || one.Account.PasswordHash != "{SCHEME}one" || one.Account.QuotaMB != 1024 ||
		!slices.Equal(one.Account.ForwardTo, []string{"a@example.test", "b@example.test"}) || !one.Account.KeepInMailbox || !one.Account.CatchAll ||
		one.Account.Recovery == nil || one.Account.Recovery.Address != "me@example.test" || one.Account.OutOfOffice == nil || one.Account.OutOfOffice.Message != "Back on Monday" {
		t.Fatalf("account data = %+v", one.Account)
	}
	if f.made[1].Account.CatchAll || f.made[1].Account.Recovery != nil || f.made[1].Account.OutOfOffice != nil {
		t.Fatalf("another mailbox's data = %+v", f.made[1].Account)
	}
	if f.ended[0].Nights != 14 || !f.ended[0].Keep {
		t.Fatalf("finish = %+v", f.ended[0])
	}
	// The same day nothing more; after half past two once more.
	f.run()
	f.now = time.Date(2026, 12, 24, 2, 29, 0, 0, time.UTC)
	f.run()
	if len(f.made) != 3 {
		t.Fatalf("copied again before the night: %v", f.accounts())
	}
	f.now = time.Date(2026, 12, 24, 2, 31, 0, 0, time.UTC)
	f.run()
	f.run()
	if len(f.made) != 6 || f.row(t, nightBoxOne, "copies") != "2" {
		t.Fatalf("the second night: %v", f.accounts())
	}
	// The clock was set back a month: the nights go on, once.
	f.now = time.Date(2026, 11, 24, 12, 0, 0, 0, time.UTC)
	f.run()
	f.run()
	if len(f.made) != 9 {
		t.Fatalf("after the clock was set back: %d", len(f.made))
	}
}

func TestMailNightGoesOnAfterARestartWhereItWas(t *testing.T) {
	f := newMailNightFixture(t)
	f.answer = func(req transport.MailNightMakeRequest) (transport.MailNightMakeResponse, error) {
		if req.AccountID == nightBoxTwo {
			return transport.MailNightMakeResponse{Code: transport.MailNightCodeBusy}, nil
		}
		return transport.MailNightMakeResponse{Token: "000001-20261223T140000Z-night"}, nil
	}
	f.run() // stops at the second: the Agent still works on an earlier call
	if got := f.accounts(); !slices.Equal(got, []int{nightBoxOne, nightBoxTwo}) {
		t.Fatalf("copied %v", got)
	}
	if n := f.count(t, `SELECT COUNT(*) FROM mail_night_copies WHERE account_id = ?`, nightBoxTwo); n != 0 {
		t.Fatal("a busy Agent was recorded as a failure")
	}
	f.answer = func(transport.MailNightMakeRequest) (transport.MailNightMakeResponse, error) {
		return transport.MailNightMakeResponse{Token: "000001-20261223T140000Z-night"}, nil
	}
	f.made = nil
	f.run()
	if got := f.accounts(); !slices.Equal(got, []int{nightBoxTwo, nightBoxOther}) {
		t.Fatalf("went on with %v", got)
	}
}

// A mailbox deleted, or deleted and made again under the same address, while
// its copy was being made: the copy is thrown away and nothing is recorded.
func TestMailNightOfAnAccountThatIsNoLongerTheSameIsThrownAway(t *testing.T) {
	f := newMailNightFixture(t)
	f.exec(t, `DELETE FROM email_accounts WHERE id IN (?, ?)`, nightBoxTwo, nightBoxOther)
	f.answer = func(req transport.MailNightMakeRequest) (transport.MailNightMakeResponse, error) {
		if req.AccountID == nightBoxOne {
			f.exec(t, `DELETE FROM email_accounts WHERE id = ?`, nightBoxOne)
			f.exec(t, `INSERT INTO email_accounts (domain_id, address, password_hash) VALUES (9902, 'info@customer.matrix.test', 'new')`)
		}
		return transport.MailNightMakeResponse{Token: "000001-20261223T140000Z-night"}, nil
	}
	f.run()
	if len(f.ended) != 2 || f.ended[0].Keep || f.ended[0].AccountID != nightBoxOne || !f.ended[1].Keep || f.ended[1].AccountID == nightBoxOne {
		t.Fatalf("finish = %+v", f.ended)
	}
	if n := f.count(t, `SELECT COUNT(*) FROM mail_night_copies WHERE account_id = ?`, nightBoxOne); n != 0 {
		t.Fatal("the deleted account has a row")
	}
}

func TestMailNightReasonsAreKeptApart(t *testing.T) {
	f := newMailNightFixture(t)
	codes := map[int]string{nightBoxOne: transport.MailNightCodeMailboxBusy, nightBoxTwo: transport.MailNightCodeFailed}
	down := 0
	f.answer = func(req transport.MailNightMakeRequest) (transport.MailNightMakeResponse, error) {
		if code := codes[req.AccountID]; code != "" {
			return transport.MailNightMakeResponse{Code: code, Detail: "line"}, nil
		}
		down++
		return transport.MailNightMakeResponse{}, errors.New("connection reset")
	}
	f.run()
	f.run()
	if down != 2 {
		t.Fatalf("a mailbox without an answer was asked %d times in a row, want 2", down)
	}
	if s, _ := f.panel.readMailNightSettings(context.Background()); s.State != "running" || s.Cursor != nightBoxOther {
		f.run()
	}
	recorder := f.as(t, authzMatrixAdminID, http.MethodGet, mailNightsPath, "")
	wantStatus(t, recorder, http.StatusOK, "")
	var view struct {
		Running  bool               `json:"running"`
		Problems []mailNightProblem `json:"problems"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &view); err != nil {
		t.Fatal(err)
	}
	classes := map[string]string{}
	for _, one := range view.Problems {
		classes[one.ReasonCode] = one.Class
	}
	if view.Running || classes[transport.MailNightCodeMailboxBusy] != "prerequisite" || classes[transport.MailNightCodeFailed] != "failed" ||
		classes[transport.MailNightCodeUnanswered] != "unknown" {
		t.Fatalf("view = %s", recorder.Body.String())
	}
	// After an hour what may have passed is asked again, a failure of the
	// copying itself is not.
	f.made = nil
	f.now = f.now.Add(61 * time.Minute)
	delete(codes, nightBoxOne)
	f.answer = func(transport.MailNightMakeRequest) (transport.MailNightMakeResponse, error) {
		return transport.MailNightMakeResponse{Token: "000001-20261223T140000Z-night"}, nil
	}
	f.run()
	if got := f.accounts(); !slices.Equal(got, []int{nightBoxOne, nightBoxOther}) || f.row(t, nightBoxOne, "reason_code") != "" {
		t.Fatalf("asked again: %v", got)
	}
}

func TestMailNightPausesForTheWholeServer(t *testing.T) {
	f := newMailNightFixture(t)
	good := f.answer
	f.answer = func(req transport.MailNightMakeRequest) (transport.MailNightMakeResponse, error) {
		return transport.MailNightMakeResponse{Code: transport.MailNightCodeDiskLow, Detail: "less than 2 GB is free",
			Evicted: []transport.MailNightEvicted{{AccountID: nightBoxTwo, MailNightHeld: transport.MailNightHeld{Copies: 3, Bytes: -1}}}}, nil
	}
	f.exec(t, `INSERT INTO mail_night_copies (account_id, domain_id, copies, bytes) VALUES (?, 9902, 9, 77)`, nightBoxTwo)
	f.run()
	f.run()
	if len(f.made) != 1 {
		t.Fatalf("asked %d mailboxes while the disk is full", len(f.made))
	}
	if f.row(t, nightBoxTwo, "copies") != "3" || f.row(t, nightBoxTwo, "bytes") != "77" {
		t.Fatal("what the disk floor took is not recorded")
	}
	// The customer reads why, without the technical line; the press asks at
	// once and does not lose its place.
	path := "/api/v1/domains/9902/mail/backups"
	recorder := f.as(t, authzMatrixCustomerID, http.MethodGet, path, "")
	if body := recorder.Body.String(); !strings.Contains(body, `"code":"disk_low"`) || strings.Contains(body, "less than") || !strings.Contains(body, `"may_start":true`) {
		t.Fatalf("view = %s", body)
	}
	wantStatus(t, f.as(t, authzMatrixCustomerID, http.MethodPost, path, `{}`), http.StatusOK, "")
	f.run()
	if len(f.made) != 2 || f.count(t, `SELECT COUNT(*) FROM mail_night_copies WHERE requested_at <> ''`) != 2 {
		t.Fatalf("made %d", len(f.made))
	}
	f.answer = good
	f.now = f.now.Add(61 * time.Minute)
	f.run()
	if s, _ := f.panel.readMailNightSettings(context.Background()); s.PauseCode != "" || s.State != "idle" {
		t.Fatalf("settings = %+v", s)
	}
	kinds := []string{}
	for _, one := range f.made[2:] {
		kinds = append(kinds, one.Kind)
	}
	if !slices.Equal(kinds, []string{"now", "now", "night", "night", "night"}) {
		t.Fatalf("after the pause: %v", kinds)
	}
}

func TestMailNightScreensFollowBothRights(t *testing.T) {
	f := newMailNightFixture(t)
	path := "/api/v1/domains/9902/mail/backups"
	// Reading starts nothing.
	wantStatus(t, f.as(t, authzMatrixCustomerID, http.MethodGet, path, ""), http.StatusOK, "")
	if len(f.made) != 0 || f.count(t, `SELECT COUNT(*) FROM mail_night_copies`) != 0 {
		t.Fatal("reading started a copy")
	}
	if recorder := f.as(t, authzMatrixOutsiderID, http.MethodGet, path, ""); recorder.Code == http.StatusOK || strings.Contains(recorder.Body.String(), "info@") {
		t.Fatalf("another customer reads: %d %s", recorder.Code, recorder.Body.String())
	}
	wantStatus(t, f.as(t, authzMatrixResellerID, http.MethodGet, path, ""), http.StatusOK, "")
	for _, one := range []struct {
		capability core.TeamCapability
		mode       core.TeamPermissionMode
		get, post  int
	}{
		{core.TeamCapabilityMail, core.TeamPermissionManage, http.StatusForbidden, http.StatusForbidden},
		{core.TeamCapabilityBackups, core.TeamPermissionView, http.StatusOK, http.StatusForbidden},
	} {
		grantTeamMemberDomainCapability(t, &f.authzMatrixFixture, authzMatrixCustomerDomainID, one.capability, one.mode)
		if got := f.send(t, http.MethodGet, path, f.memberToken, ""); got.Code != one.get {
			t.Fatalf("member GET with %s: %d %s", one.capability, got.Code, got.Body.String())
		}
		if got := f.send(t, http.MethodPost, path, f.memberToken, `{}`); got.Code != one.post {
			t.Fatalf("member POST with %s: %d %s", one.capability, got.Code, got.Body.String())
		}
	}
	// The server's page is the administrator's.
	for _, user := range []int{authzMatrixCustomerID, authzMatrixResellerID} {
		if got := f.as(t, user, http.MethodGet, mailNightsPath, ""); got.Code != http.StatusForbidden {
			t.Fatalf("user %d reads the server page: %d", user, got.Code)
		}
	}
	wantStatus(t, f.as(t, authzMatrixAdminID, http.MethodPut, mailNightsPath, `{"nights":2}`), http.StatusBadRequest, errCodeMailNightNights)
	wantStatus(t, f.as(t, authzMatrixAdminID, http.MethodPut, mailNightsPath, `{"nights":61}`), http.StatusBadRequest, errCodeMailNightNights)
	wantStatus(t, f.as(t, authzMatrixAdminID, http.MethodPut, mailNightsPath, `{"nights":7}`), http.StatusOK, "")
	f.run()
	if f.ended[0].Nights != 7 {
		t.Fatalf("finish = %+v", f.ended[0])
	}
	f.exec(t, `DELETE FROM email_accounts WHERE domain_id = 9902`)
	wantStatus(t, f.as(t, authzMatrixCustomerID, http.MethodPost, path, `{}`), http.StatusConflict, errCodeMailNightNone)
}

func TestMailNightsOfDeletedMailboxesAndDomainsAreHeld(t *testing.T) {
	now := time.Date(2026, 12, 23, 15, 0, 0, 0, time.UTC)
	f := newMailNightFixture(t)
	fake := fakeHolding(t, now)
	f.run()
	ctx := context.Background()
	request := httptest.NewRequest(http.MethodDelete, "/", nil)
	f.exec(t, `DELETE FROM email_accounts WHERE id = ?`, nightBoxOne)
	kept := f.panel.holdMailNights(ctx, request, 9902, "customer.matrix.test", nightBoxOne, "info@customer.matrix.test")
	if kept == nil || kept.Files != 1 || kept.Bytes != 4096 || kept.RemoveAfter != now.Add(holdingKeep).Format(time.RFC3339) {
		t.Fatalf("kept = %+v", kept)
	}
	if none := f.panel.holdMailNights(ctx, request, 9902, "customer.matrix.test", 777, "none@customer.matrix.test"); none != nil {
		t.Fatalf("a mailbox without copies: %+v", none)
	}
	id := holdingNightsID(9902, nightBoxOne)
	rec, ok := f.panel.readHoldingRecord(ctx, id)
	if !ok || rec.Mailbox != "info@customer.matrix.test" || rec.Kind != transport.HeldItemMailNights {
		t.Fatalf("record = %+v %v", rec, ok)
	}
	// Live mailboxes' copies are not leftovers; a domain being deleted is no
	// longer live.
	f.exec(t, `INSERT INTO domain_deletion_operations (domain_id, previous_status) VALUES (9903, 'active')`)
	domains, accounts, err := f.panel.mailNightsLive(ctx)
	if err != nil || slices.Contains(domains, 9903) || !slices.Contains(domains, 9902) || slices.Contains(accounts, nightBoxOne) || !slices.Contains(accounts, nightBoxTwo) {
		t.Fatalf("live = %v %v %v", domains, accounts, err)
	}
	// What the Agent finds and no record names is taken into the list, but
	// not while its owner exists.
	fake.inventory.Items = []transport.HeldItemInfo{
		{Kind: transport.HeldItemMailNights, DomainID: 9902, AccountID: nightBoxOne, Bytes: 5000, Files: 1},
		{Kind: transport.HeldItemMailNights, DomainID: 7000, Bytes: 10, Files: 4},
		{Kind: transport.HeldItemMailNights, DomainID: 9903, Bytes: 10, Files: 1},
	}
	if err := f.panel.adoptHeldItems(ctx); err != nil {
		t.Fatal(err)
	}
	if rec, _ := f.panel.readHoldingRecord(ctx, id); rec.Bytes != 5000 || rec.Adopted {
		t.Fatalf("record = %+v", rec)
	}
	if rec, ok := f.panel.readHoldingRecord(ctx, "nights.d7000"); !ok || !rec.Adopted || rec.Files != 4 {
		t.Fatalf("adopted = %+v %v", rec, ok)
	}
	if _, ok := f.panel.readHoldingRecord(ctx, "nights.d9903"); ok {
		t.Fatal("copies of a domain whose deletion has not finished were taken")
	}
	// A place that could not be read drops nothing.
	fake.inventory = transport.DeletionHoldingInventoryResponse{MailNightsError: "locked"}
	if err := f.panel.adoptHeldItems(ctx); err != nil {
		t.Fatal(err)
	}
	if _, ok := f.panel.readHoldingRecord(ctx, id); !ok {
		t.Fatal("a record was dropped although the place could not be read")
	}
	// "Delete now" on the mailbox's mail deletes its copies too.
	mail := holdingRecord{Kind: transport.HeldItemMail, Name: fmt.Sprintf("mailbox-%d-0123456789abcdef", nightBoxOne), DomainID: 9902, AccountID: nightBoxOne}
	mail.ID = holdingMailID(mail.Name)
	seedHoldingRecord(t, f.panel, mail, now.Add(time.Hour))
	recorder := httptest.NewRecorder()
	f.panel.handleDeletionHoldingItem(recorder, holdingRequestAs(t, http.MethodDelete, holdingPath+"/"+mail.ID, roleAdmin))
	if recorder.Code != http.StatusOK || len(fake.removed) != 2 || fake.removed[1].Kind != transport.HeldItemMailNights ||
		fake.removed[1].DomainID != 9902 || fake.removed[1].AccountID != nightBoxOne {
		t.Fatalf("%d %s removed %+v", recorder.Code, recorder.Body.String(), fake.removed)
	}
	if _, ok := f.panel.readHoldingRecord(ctx, id); ok {
		t.Fatal("the record of the removed copies stayed")
	}
}

func TestMailNightWaitsNeverLongerThanItsHour(t *testing.T) {
	now := time.Date(2026, 12, 23, 14, 0, 0, 0, time.UTC)
	for raw, want := range map[string]bool{"": false, "nonsense": false, mailNightStamp(now.Add(time.Hour)): true,
		mailNightStamp(now.Add(-time.Second)): false, mailNightStamp(now.Add(48 * time.Hour)): false} {
		if got := mailNightWaits(raw, now); got != want {
			t.Fatalf("%q: %v", raw, got)
		}
	}
	zone := time.FixedZone("here", 3*3600)
	at := time.Date(2026, 12, 23, 1, 0, 0, 0, zone)
	if got := mailNightBegin(at); !got.Equal(time.Date(2026, 12, 22, 2, 30, 0, 0, zone)) {
		t.Fatalf("begin = %v", got)
	}
	if got := mailNightNext(at); !got.Equal(time.Date(2026, 12, 23, 2, 30, 0, 0, zone)) {
		t.Fatalf("next = %v", got)
	}
}
