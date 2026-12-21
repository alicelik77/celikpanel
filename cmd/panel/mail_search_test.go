package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

// Search inside messages: the presses, what is recorded, and the background
// pass over the mailboxes.

type mailSearchFixture struct {
	p        *Panel
	status   transport.MailSearchStatus
	statusE  error
	pkg      transport.MailSearchApplyResponse
	apply    transport.MailSearchApplyResponse
	calls    []string
	boxes    []string
	answer   func(address string, remove bool) (transport.MailSearchMailboxResponse, error)
	stops    int
	accounts []int64
}

func newMailSearchFixture(t *testing.T) *mailSearchFixture {
	t.Helper()
	database, err := openTemplatePanelDatabase(filepath.Join(t.TempDir(), "panel.sqlite"))
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	t.Cleanup(database.Close)
	f := &mailSearchFixture{
		p:      &Panel{db: database},
		status: transport.MailSearchStatus{State: transport.MailSearchOff, Store: "Dovecot 2.4.1"},
		pkg:    transport.MailSearchApplyResponse{Applied: true, Changed: true},
		apply:  transport.MailSearchApplyResponse{Applied: true, Changed: true, State: transport.MailSearchOn},
		answer: func(string, bool) (transport.MailSearchMailboxResponse, error) {
			return transport.MailSearchMailboxResponse{Done: true}, nil
		},
	}
	savedStatus, savedPackage, savedApply, savedMailbox, savedStop := mailSearchAgentStatus, mailSearchAgentPackage, mailSearchAgentApply, mailSearchAgentMailbox, mailSearchAgentStop
	t.Cleanup(func() {
		mailSearchAgentStatus, mailSearchAgentPackage, mailSearchAgentApply, mailSearchAgentMailbox, mailSearchAgentStop = savedStatus, savedPackage, savedApply, savedMailbox, savedStop
	})
	mailSearchAgentStatus = func(*Panel, context.Context) (transport.MailSearchStatus, error) {
		f.calls = append(f.calls, "status")
		return f.status, f.statusE
	}
	mailSearchAgentPackage = func(*Panel, context.Context) (transport.MailSearchApplyResponse, error) {
		f.calls = append(f.calls, "package")
		return f.pkg, nil
	}
	mailSearchAgentApply = func(_ *Panel, _ context.Context, enabled bool) (transport.MailSearchApplyResponse, error) {
		f.calls = append(f.calls, map[bool]string{true: "apply-on", false: "apply-off"}[enabled])
		return f.apply, nil
	}
	mailSearchAgentMailbox = func(_ *Panel, _ context.Context, address string, remove bool) (transport.MailSearchMailboxResponse, error) {
		f.boxes = append(f.boxes, map[bool]string{true: "remove ", false: "index "}[remove]+address)
		return f.answer(address, remove)
	}
	mailSearchAgentStop = func(*Panel, context.Context) (transport.MailSearchStopResponse, error) {
		f.stops++
		return transport.MailSearchStopResponse{Stopped: true}, nil
	}
	for _, stmt := range []string{
		`INSERT INTO users (id, username, password_hash, email, role) VALUES (9602, 'cust1', 'x', 'cust1@example.test', 'customer')`,
		`INSERT INTO subscriptions (id, owner_id, name) VALUES (9701, 9602, 'cust1-sub')`,
		`INSERT INTO domains (id, subscription_id, name) VALUES (9801, 9701, 'hosted.example.test')`,
		`INSERT INTO email_accounts (id, domain_id, address, password_hash, quota_mb) VALUES (11, 9801, 'a@hosted.example.test', 'h', 1024)`,
		`INSERT INTO email_accounts (id, domain_id, address, password_hash, quota_mb) VALUES (12, 9801, 'b@hosted.example.test', 'h', 1024)`,
		`INSERT INTO email_accounts (id, domain_id, address, password_hash, quota_mb) VALUES (13, 9801, 'c@hosted.example.test', 'h', 1024)`,
	} {
		if _, err := database.GetDB().Exec(stmt); err != nil {
			t.Fatalf("%s: %v", stmt, err)
		}
	}
	return f
}

func (f *mailSearchFixture) post(t *testing.T, op string) *httptest.ResponseRecorder {
	t.Helper()
	raw, _ := json.Marshal(map[string]string{"op": op})
	recorder := httptest.NewRecorder()
	f.p.handleMailSearch(recorder, httptest.NewRequest(http.MethodPost, mailSearchPath, bytes.NewReader(raw)))
	return recorder
}

func (f *mailSearchFixture) row(t *testing.T) mailSearchRow {
	t.Helper()
	row, err := f.p.readMailSearchRow(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return row
}

func (f *mailSearchFixture) view(t *testing.T) mailSearchView {
	t.Helper()
	recorder := httptest.NewRecorder()
	f.p.handleMailSearch(recorder, httptest.NewRequest(http.MethodGet, mailSearchPath, nil))
	var view mailSearchView
	if err := json.Unmarshal(recorder.Body.Bytes(), &view); err != nil {
		t.Fatalf("%v: %s", err, recorder.Body)
	}
	return view
}

func (f *mailSearchFixture) exec(t *testing.T, query string, args ...any) {
	t.Helper()
	if _, err := f.p.db.GetDB().Exec(query, args...); err != nil {
		t.Fatalf("%s: %v", query, err)
	}
}

func TestMailSearchOnPreparesEveryMailboxBeforeSwitchingOn(t *testing.T) {
	f := newMailSearchFixture(t)
	rec := f.post(t, "on")
	// The settings in their off form first (the package's own file turns the
	// index on, and installing it may restart the mail store), then the
	// package: searches keep reading the messages while the mailboxes are
	// prepared.
	if rec.Code != http.StatusOK || strings.Join(f.calls, ",") != "status,apply-off,package" {
		t.Fatalf("on: %d %s %v", rec.Code, rec.Body, f.calls)
	}
	row := f.row(t)
	if !row.Enabled || row.Active || row.Mode != mailSearchModeIndex || row.State != mailSearchRunning || row.Pass != 1 || row.ApplyState != "applied" {
		t.Fatalf("after on: %+v", row)
	}
	if view := f.view(t); view.Total != 3 || view.Done != 0 || view.Active || view.Server == nil {
		t.Fatalf("view: %+v", view)
	}
	// The pass looks at every mailbox, and only then is the on form written.
	f.calls = nil
	f.answer = func(string, bool) (transport.MailSearchMailboxResponse, error) {
		if len(f.calls) != 0 {
			t.Fatalf("the settings changed before every mailbox was prepared: %v", f.calls)
		}
		return transport.MailSearchMailboxResponse{Done: true}, nil
	}
	f.p.runMailSearchPass(context.Background(), time.Now())
	if len(f.boxes) != 3 || strings.Join(f.calls, ",") != "status,apply-on" {
		t.Fatalf("pass: %v %v", f.boxes, f.calls)
	}
	if row := f.row(t); !row.Active || row.State != mailSearchIdle || row.FinishedAt == "" {
		t.Fatalf("after the pass: %+v", row)
	}
	// On again on a stale screen changes nothing.
	f.calls = nil
	if rec := f.post(t, "on"); rec.Code != http.StatusOK || len(f.calls) != 0 {
		t.Fatalf("on again: %d %v", rec.Code, f.calls)
	}
}

func TestMailSearchOnSettingsTheServerRefusesKeepItOff(t *testing.T) {
	f := newMailSearchFixture(t)
	f.post(t, "on")
	// A newer mail store refuses one of the on settings: the off form stays
	// (the Agent put the previous file back), the pass waits with the reason.
	f.apply = transport.MailSearchApplyResponse{Code: transport.MailSearchCodeRefused, Class: transport.MailSearchVerifiedFailure, Error: "unknown setting"}
	f.p.runMailSearchPass(context.Background(), time.Now())
	row := f.row(t)
	if !row.Enabled || row.Active || row.State != mailSearchHeld || row.ReasonCode != transport.MailSearchCodeRefused ||
		row.FailureClass != transport.MailSearchVerifiedFailure || row.ApplyState != "failed" {
		t.Fatalf("refused on: %+v", row)
	}
	// Continue asks again; nothing is indexed twice.
	f.apply = transport.MailSearchApplyResponse{Applied: true, Changed: true, State: transport.MailSearchOn}
	f.boxes, f.calls = nil, nil
	if rec := f.post(t, "continue"); rec.Code != http.StatusOK {
		t.Fatalf("continue: %d %s", rec.Code, rec.Body)
	}
	f.p.runMailSearchPass(context.Background(), time.Now())
	if len(f.boxes) != 0 || !f.row(t).Active || f.row(t).ReasonCode != "" {
		t.Fatalf("after continue: %v %+v", f.boxes, f.row(t))
	}
	// An answer that was lost: unknown, the pass waits.
	f.post(t, "off")
	f.post(t, "on")
	saved := mailSearchAgentApply
	mailSearchAgentApply = func(_ *Panel, _ context.Context, enabled bool) (transport.MailSearchApplyResponse, error) {
		if enabled {
			return transport.MailSearchApplyResponse{}, errors.New("connection reset")
		}
		return transport.MailSearchApplyResponse{Applied: true}, nil
	}
	defer func() { mailSearchAgentApply = saved }()
	f.p.runMailSearchPass(context.Background(), time.Now())
	if row := f.row(t); row.Active || row.State != mailSearchHeld || row.ReasonCode != transport.MailSearchCodeInterrupted || row.ApplyState != "unknown" {
		t.Fatalf("lost on: %+v", row)
	}
}

func TestMailSearchANearlyFullDiskSwitchesItOffAndRefusesOnAndContinue(t *testing.T) {
	f := newMailSearchFixture(t)
	ctx := context.Background()
	f.status = transport.MailSearchStatus{State: transport.MailSearchOff, PackageInstalled: true, FreeKnown: true, FreeBytes: 1 << 30}
	rec := f.post(t, "on")
	if rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), transport.MailSearchCodeDiskLow) || strings.Join(f.calls, ",") != "status" {
		t.Fatalf("on with a full disk: %d %s %v", rec.Code, rec.Body, f.calls)
	}
	if f.row(t).Enabled {
		t.Fatal("the wish was saved")
	}
	f.status.FreeBytes = 50 << 30
	f.post(t, "on")
	f.p.runMailSearchPass(ctx, time.Now())
	if !f.row(t).Active {
		t.Fatalf("not on: %+v", f.row(t))
	}
	// Plenty of space: the guard changes nothing.
	f.status.State = transport.MailSearchOn
	f.calls = nil
	f.p.guardMailSearch(ctx)
	if strings.Join(f.calls, ",") != "status" {
		t.Fatalf("guard with space: %v", f.calls)
	}
	// The disk comes near full: the off form, the index files stay, the
	// wish stays on and the pass waits for the administrator.
	f.status.FreeBytes = (2 << 30) - 1
	f.calls = nil
	f.p.guardMailSearch(ctx)
	if strings.Join(f.calls, ",") != "status,apply-off" {
		t.Fatalf("guard near full: %v", f.calls)
	}
	row := f.row(t)
	if !row.Enabled || row.Active || row.State != mailSearchHeld || row.Mode != mailSearchModeIndex || row.Cursor != 0 ||
		row.ReasonCode != transport.MailSearchCodeDiskLow || row.FailureClass != transport.MailSearchPrerequisite || !strings.Contains(row.Detail, "GB free") {
		t.Fatalf("after the switch-off: %+v", row)
	}
	if len(f.boxes) != 3 {
		t.Fatalf("a mailbox's index was touched: %v", f.boxes)
	}
	// Nothing switches on by itself, and the guard does not write off twice.
	f.status.State = transport.MailSearchOff
	f.calls = nil
	f.p.guardMailSearch(ctx)
	f.p.runMailSearchPass(ctx, time.Now().Add(48*time.Hour))
	if strings.Contains(strings.Join(f.calls, ","), "apply") || f.row(t).Active {
		t.Fatalf("switched on by itself: %v %+v", f.calls, f.row(t))
	}
	// Continue is refused with the same reason while the space is low.
	if rec := f.post(t, "continue"); rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), transport.MailSearchCodeDiskLow) ||
		f.row(t).State != mailSearchHeld {
		t.Fatalf("continue near full: %d %s", rec.Code, rec.Body)
	}
	// Space freed: Continue looks at every mailbox again, then switches on.
	f.status.FreeBytes = 20 << 30
	f.boxes = nil
	if rec := f.post(t, "continue"); rec.Code != http.StatusOK {
		t.Fatalf("continue: %d %s", rec.Code, rec.Body)
	}
	f.p.runMailSearchPass(ctx, time.Now())
	if len(f.boxes) != 3 || !f.row(t).Active || f.row(t).State != mailSearchIdle {
		t.Fatalf("after continue: %v %+v", f.boxes, f.row(t))
	}
}

// The one-minute look goes by what the server holds, not by the row's active:
// the answer of the switch to on can be lost while the server already searches
// from the index, and the Agent's on form can stay on disk when it could not
// put the off form back after a failed reload.
func TestMailSearchGuardGoesByWhatTheServerHolds(t *testing.T) {
	ctx := context.Background()
	switchOnWith := func(t *testing.T, on func() (transport.MailSearchApplyResponse, error)) *mailSearchFixture {
		t.Helper()
		f := newMailSearchFixture(t)
		f.status = transport.MailSearchStatus{State: transport.MailSearchOff, PackageInstalled: true, Managed: true, FreeKnown: true, FreeBytes: 50 << 30}
		if rec := f.post(t, "on"); rec.Code != http.StatusOK {
			t.Fatalf("on: %d %s", rec.Code, rec.Body)
		}
		saved := mailSearchAgentApply
		t.Cleanup(func() { mailSearchAgentApply = saved })
		mailSearchAgentApply = func(_ *Panel, _ context.Context, enabled bool) (transport.MailSearchApplyResponse, error) {
			f.calls = append(f.calls, map[bool]string{true: "apply-on", false: "apply-off"}[enabled])
			if enabled {
				return on()
			}
			return transport.MailSearchApplyResponse{Applied: true, Changed: true, State: transport.MailSearchOff}, nil
		}
		f.p.runMailSearchPass(ctx, time.Now())
		if row := f.row(t); row.Active || row.State != mailSearchHeld {
			t.Fatalf("the switch to on was not held: %+v", row)
		}
		f.calls = nil
		return f
	}
	lost := func() (transport.MailSearchApplyResponse, error) {
		return transport.MailSearchApplyResponse{}, errors.New("connection reset")
	}

	t.Run("lost answer, the on form in force: recorded as on", func(t *testing.T) {
		f := switchOnWith(t, lost)
		if row := f.row(t); row.ReasonCode != transport.MailSearchCodeInterrupted {
			t.Fatalf("lost: %+v", row)
		}
		f.status.State = transport.MailSearchOn
		f.p.guardMailSearch(ctx)
		row := f.row(t)
		if strings.Join(f.calls, ",") != "status" || !row.Active || row.State != mailSearchIdle || row.ReasonCode != "" || row.FinishedAt == "" {
			t.Fatalf("after the look: %v %+v", f.calls, row)
		}
		if view := f.view(t); !view.Active || !view.Enabled {
			t.Fatalf("the screen does not say on: %+v", view)
		}
		// From then on the daily look and the disk floor work as usual.
		f.status.FreeBytes = 1 << 30
		f.calls = nil
		f.p.guardMailSearch(ctx)
		if strings.Join(f.calls, ",") != "status,apply-off" || f.row(t).ReasonCode != transport.MailSearchCodeDiskLow {
			t.Fatalf("disk after the record: %v %+v", f.calls, f.row(t))
		}
	})

	t.Run("lost answer, the disk near full: switched off at once", func(t *testing.T) {
		f := switchOnWith(t, lost)
		f.status.State, f.status.FreeBytes = transport.MailSearchOn, (2<<30)-1
		f.p.guardMailSearch(ctx)
		row := f.row(t)
		if strings.Join(f.calls, ",") != "status,apply-off" || row.Active || row.State != mailSearchHeld ||
			row.ReasonCode != transport.MailSearchCodeDiskLow || !strings.Contains(row.Detail, "GB free") {
			t.Fatalf("lost answer near full: %v %+v", f.calls, row)
		}
	})

	t.Run("reload failed, the Agent put the off form back: nothing to do", func(t *testing.T) {
		f := switchOnWith(t, func() (transport.MailSearchApplyResponse, error) {
			return transport.MailSearchApplyResponse{Code: transport.MailSearchCodeReloadFailed, Class: transport.MailSearchVerifiedFailure,
				Error: "the mail store did not reload; CelikPanel wrote the off settings back"}, nil
		})
		f.status.FreeBytes = 1 << 30
		f.p.guardMailSearch(ctx)
		row := f.row(t)
		if strings.Join(f.calls, ",") != "status" || row.Active || row.State != mailSearchHeld || row.ReasonCode != transport.MailSearchCodeReloadFailed {
			t.Fatalf("reload failed, off on disk: %v %+v", f.calls, row)
		}
	})

	t.Run("reload failed, the on form stayed: the disk floor still applies", func(t *testing.T) {
		f := switchOnWith(t, func() (transport.MailSearchApplyResponse, error) {
			return transport.MailSearchApplyResponse{Code: transport.MailSearchCodeReloadFailed, Class: transport.MailSearchVerifiedFailure,
				Error: "the off settings could not be written back"}, nil
		})
		f.status.State, f.status.FreeBytes = transport.MailSearchOn, 1<<30
		f.p.guardMailSearch(ctx)
		if row := f.row(t); strings.Join(f.calls, ",") != "status,apply-off" || row.Active || row.ReasonCode != transport.MailSearchCodeDiskLow {
			t.Fatalf("on form stayed near full: %v %+v", f.calls, row)
		}
	})

	t.Run("a Stop's hold stays while the on form is in force", func(t *testing.T) {
		f := switchOnWith(t, lost)
		f.exec(t, `UPDATE mail_search_index SET reason_code = ?, failure_class = '' WHERE id = 1`, transport.MailSearchCodeStopped)
		f.status.State = transport.MailSearchOn
		f.p.guardMailSearch(ctx)
		if row := f.row(t); !row.Active || row.State != mailSearchHeld || row.ReasonCode != transport.MailSearchCodeStopped {
			t.Fatalf("stop's hold: %+v", row)
		}
	})

	t.Run("the wish is off: the look changes nothing", func(t *testing.T) {
		f := newMailSearchFixture(t)
		f.status = transport.MailSearchStatus{State: transport.MailSearchOn, PackageInstalled: true, FreeKnown: true, FreeBytes: 1 << 30}
		f.p.guardMailSearch(ctx)
		if len(f.calls) != 0 || f.row(t).Active {
			t.Fatalf("wish off: %v %+v", f.calls, f.row(t))
		}
	})
}

func TestMailSearchGuardSendsAStopAgainWhileARunIsSeen(t *testing.T) {
	f := newMailSearchFixture(t)
	f.post(t, "on")
	f.post(t, "stop")
	if f.row(t).State != mailSearchHeld || f.stops != 1 {
		t.Fatalf("stop: %+v %d", f.row(t), f.stops)
	}
	// The Stop arrived before the Agent's run began: the run is still seen.
	f.status.Running = true
	f.p.guardMailSearch(context.Background())
	if f.stops != 2 {
		t.Fatalf("stop was not sent again: %d", f.stops)
	}
	f.status.Running = false
	f.p.guardMailSearch(context.Background())
	if f.stops != 2 {
		t.Fatalf("stop sent without a run: %d", f.stops)
	}
}

func TestMailSearchOnRefusalsChangeNothingAndAreKept(t *testing.T) {
	f := newMailSearchFixture(t)
	f.pkg = transport.MailSearchApplyResponse{Code: transport.MailSearchCodeUpdateFirst, Class: transport.MailSearchPrerequisite, Error: "pending updates first"}
	if rec := f.post(t, "on"); rec.Code != http.StatusOK || strings.Join(f.calls, ",") != "status,apply-off,package" {
		t.Fatalf("package refused: %d %v", rec.Code, f.calls)
	}
	row := f.row(t)
	if row.Enabled || row.State != mailSearchIdle || row.ApplyState != "refused" || row.ApplyCode != transport.MailSearchCodeUpdateFirst {
		t.Fatalf("after a refusal: %+v", row)
	}

	f.calls = nil
	f.status = transport.MailSearchStatus{State: transport.MailSearchEdited, Code: transport.MailSearchCodeEdited, Detail: "kept"}
	f.post(t, "on")
	if strings.Join(f.calls, ",") != "status" || f.row(t).ApplyCode != transport.MailSearchCodeEdited {
		t.Fatalf("edited: %v %+v", f.calls, f.row(t))
	}

	f.calls = nil
	f.status = transport.MailSearchStatus{State: transport.MailSearchUnsupported, Code: transport.MailSearchCodeOldMailStore}
	f.post(t, "on")
	if strings.Join(f.calls, ",") != "status" || f.row(t).ApplyCode != transport.MailSearchCodeOldMailStore || f.row(t).Enabled {
		t.Fatalf("unsupported: %v %+v", f.calls, f.row(t))
	}

	f.calls = nil
	f.statusE = errors.New("agent down")
	if rec := f.post(t, "on"); rec.Code != http.StatusServiceUnavailable || len(f.calls) != 1 {
		t.Fatalf("unreadable: %d %v", rec.Code, f.calls)
	}

	f.calls, f.statusE = nil, nil
	f.status = transport.MailSearchStatus{State: transport.MailSearchOff}
	f.pkg = transport.MailSearchApplyResponse{Applied: true}
	f.apply = transport.MailSearchApplyResponse{Code: transport.MailSearchCodeReloadUnknown, Class: transport.MailSearchUnknownResult, Error: "not known"}
	f.post(t, "on")
	if row := f.row(t); row.Enabled || row.ApplyState != "unknown" {
		t.Fatalf("reload unknown: %+v", row)
	}
}

func TestMailSearchOffStopsWritesAndDeletesTheIndex(t *testing.T) {
	f := newMailSearchFixture(t)
	f.post(t, "on")
	f.status = transport.MailSearchStatus{State: transport.MailSearchOn, PackageInstalled: true}
	f.calls = nil
	f.apply = transport.MailSearchApplyResponse{Applied: true, Changed: true, State: transport.MailSearchOff}
	if rec := f.post(t, "off"); rec.Code != http.StatusOK || strings.Join(f.calls, ",") != "status,apply-off" || f.stops != 1 {
		t.Fatalf("off: %d %v %d", rec.Code, f.calls, f.stops)
	}
	row := f.row(t)
	if row.Enabled || row.Mode != mailSearchModeRemove || row.State != mailSearchRunning || row.Pass != 2 {
		t.Fatalf("after off: %+v", row)
	}
	f.p.runMailSearchPass(context.Background(), time.Now())
	if strings.Join(f.boxes, ",") != "remove a@hosted.example.test,remove b@hosted.example.test,remove c@hosted.example.test" {
		t.Fatalf("removal pass: %v", f.boxes)
	}
	if row := f.row(t); row.State != mailSearchIdle || row.FinishedAt == "" {
		t.Fatalf("after the removal pass: %+v", row)
	}

	// Without the package there is no index to delete.
	f.post(t, "on")
	f.status = transport.MailSearchStatus{State: transport.MailSearchOn}
	f.post(t, "off")
	if row := f.row(t); row.Enabled || row.State != mailSearchIdle {
		t.Fatalf("off without the package: %+v", row)
	}
	// An off the server refused keeps the wish on.
	f.post(t, "on")
	f.apply = transport.MailSearchApplyResponse{Code: transport.MailSearchCodeRefused, Class: transport.MailSearchVerifiedFailure, Error: "refused"}
	f.post(t, "off")
	if row := f.row(t); !row.Enabled || row.ApplyState != "failed" {
		t.Fatalf("refused off: %+v", row)
	}
}

func TestMailSearchPassIndexesEachMailboxOnceAndKeepsNoAddress(t *testing.T) {
	f := newMailSearchFixture(t)
	f.post(t, "on")
	f.answer = func(address string, _ bool) (transport.MailSearchMailboxResponse, error) {
		if strings.HasPrefix(address, "b@") {
			return transport.MailSearchMailboxResponse{Code: transport.MailSearchCodeIndexFailed, Detail: "doveadm(" + address + "): Error: broken"}, nil
		}
		return transport.MailSearchMailboxResponse{Done: true}, nil
	}
	f.p.runMailSearchPass(context.Background(), time.Now())
	if len(f.boxes) != 3 {
		t.Fatalf("boxes: %v", f.boxes)
	}
	row := f.row(t)
	if !row.Active || row.State != mailSearchIdle || row.Cursor != 13 || row.Failed != 1 || row.ReasonCode != transport.MailSearchCodeIndexFailed ||
		row.FailureClass != transport.MailSearchVerifiedFailure || row.Current != 0 {
		t.Fatalf("after the pass: %+v", row)
	}
	if strings.Contains(row.Detail, "@") || !strings.Contains(row.Detail, "the mailbox") {
		t.Fatalf("an address was stored: %q", row.Detail)
	}
	// A pass that ended a moment ago is not started again.
	f.boxes = nil
	f.p.runMailSearchPass(context.Background(), time.Now())
	if len(f.boxes) != 0 {
		t.Fatalf("a finished pass ran again: %v", f.boxes)
	}
}

func TestMailSearchPassWaitsAndContinuesWhereItWas(t *testing.T) {
	f := newMailSearchFixture(t)
	f.post(t, "on")
	ctx := context.Background()
	// The first answer is lost: unknown, asked again at the next turn.
	f.answer = func(string, bool) (transport.MailSearchMailboxResponse, error) {
		return transport.MailSearchMailboxResponse{}, errors.New("connection reset")
	}
	f.p.runMailSearchPass(ctx, time.Now())
	if row := f.row(t); row.State != mailSearchRunning || row.Cursor != 0 || row.FailureClass != transport.MailSearchUnknownResult ||
		row.ReasonCode != transport.MailSearchCodeInterrupted || row.Current != 11 {
		t.Fatalf("lost answer: %+v", row)
	}
	// Busy: the Agent still runs the earlier call; nothing is written.
	f.answer = func(string, bool) (transport.MailSearchMailboxResponse, error) {
		return transport.MailSearchMailboxResponse{Code: transport.MailSearchCodeBusy}, nil
	}
	f.p.runMailSearchPass(ctx, time.Now())
	if row := f.row(t); row.State != mailSearchRunning || row.Cursor != 0 {
		t.Fatalf("busy: %+v", row)
	}
	// One done, then the disk comes near full: the pass is held.
	n := 0
	f.answer = func(string, bool) (transport.MailSearchMailboxResponse, error) {
		n++
		if n == 1 {
			return transport.MailSearchMailboxResponse{Done: true}, nil
		}
		return transport.MailSearchMailboxResponse{Code: transport.MailSearchCodeDiskLow, Detail: "near full"}, nil
	}
	f.p.runMailSearchPass(ctx, time.Now())
	row := f.row(t)
	if row.State != mailSearchHeld || row.Cursor != 11 || row.ReasonCode != transport.MailSearchCodeDiskLow || row.FailureClass != transport.MailSearchPrerequisite {
		t.Fatalf("disk low: %+v", row)
	}
	if view := f.view(t); view.Done != 1 || view.Total != 3 || view.Current != "" {
		t.Fatalf("held view: %+v", view)
	}
	// A held pass does nothing until Continue.
	f.boxes = nil
	f.p.runMailSearchPass(ctx, time.Now())
	if len(f.boxes) != 0 {
		t.Fatalf("a held pass ran: %v", f.boxes)
	}
	f.answer = func(string, bool) (transport.MailSearchMailboxResponse, error) {
		return transport.MailSearchMailboxResponse{Done: true}, nil
	}
	if rec := f.post(t, "continue"); rec.Code != http.StatusOK || f.row(t).State != mailSearchRunning {
		t.Fatalf("continue: %d %+v", rec.Code, f.row(t))
	}
	f.p.runMailSearchPass(ctx, time.Now())
	if strings.Join(f.boxes, ",") != "index b@hosted.example.test,index c@hosted.example.test" || f.row(t).State != mailSearchIdle {
		t.Fatalf("after continue: %v %+v", f.boxes, f.row(t))
	}
}

func TestMailSearchAnAnswerAfterStopIsNotWritten(t *testing.T) {
	f := newMailSearchFixture(t)
	f.post(t, "on")
	f.answer = func(string, bool) (transport.MailSearchMailboxResponse, error) {
		// The administrator presses Stop while the mailbox runs.
		if rec := f.post(t, "stop"); rec.Code != http.StatusOK {
			t.Fatalf("stop: %d", rec.Code)
		}
		return transport.MailSearchMailboxResponse{Done: true}, nil
	}
	f.p.runMailSearchPass(context.Background(), time.Now())
	row := f.row(t)
	if row.State != mailSearchHeld || row.Cursor != 0 || row.ReasonCode != transport.MailSearchCodeStopped || f.stops != 1 || len(f.boxes) != 1 {
		t.Fatalf("after stop: %+v %d %v", row, f.stops, f.boxes)
	}
	// Stop on a pass that is not running changes nothing.
	var answer map[string]bool
	rec := f.post(t, "stop")
	if err := json.Unmarshal(rec.Body.Bytes(), &answer); err != nil || answer["changed"] || f.stops != 1 {
		t.Fatalf("second stop: %s %d", rec.Body, f.stops)
	}
	if rec := f.post(t, "pause"); rec.Code != http.StatusBadRequest {
		t.Fatalf("unknown op: %d", rec.Code)
	}
}

func TestMailSearchLooksAgainDailyAndAfterACopy(t *testing.T) {
	f := newMailSearchFixture(t)
	f.post(t, "on")
	ctx := context.Background()
	f.p.runMailSearchPass(ctx, time.Now())
	if f.row(t).State != mailSearchIdle || len(f.boxes) != 3 {
		t.Fatalf("first pass: %v", f.boxes)
	}
	f.boxes = nil
	f.p.runMailSearchPass(ctx, time.Now().Add(25*time.Hour))
	if len(f.boxes) != 3 || f.row(t).Pass != 2 {
		t.Fatalf("daily look: %v %+v", f.boxes, f.row(t))
	}
	// A copy that finished after the last pass began brings a look at once.
	f.boxes = nil
	f.exec(t, `INSERT INTO mail_copy_runs (id, batch_id, domain_id, email_account_id, address, old_host, state, finished_at)
		VALUES ('mc-0000000000000001', 'mcb-0123456789abcdef', 9801, 11, 'a@hosted.example.test', 'imap.example.test', 'done', ?)`,
		time.Now().UTC().Add(time.Minute).Format(time.RFC3339))
	f.p.runMailSearchPass(ctx, time.Now())
	if len(f.boxes) != 3 || f.row(t).Pass != 3 {
		t.Fatalf("after a copy: %v %+v", f.boxes, f.row(t))
	}
	// The same finished copy does not bring another look.
	f.boxes = nil
	f.exec(t, `UPDATE mail_search_index SET started_at = datetime('now', '+2 minutes')`)
	f.p.runMailSearchPass(ctx, time.Now())
	if len(f.boxes) != 0 {
		t.Fatalf("the same copy looked again: %v", f.boxes)
	}
	// Off: no look at all.
	f.exec(t, `UPDATE mail_search_index SET enabled = 0`)
	f.p.runMailSearchPass(ctx, time.Now().Add(72*time.Hour))
	if len(f.boxes) != 0 {
		t.Fatalf("a look while off: %v", f.boxes)
	}
}

func TestMailSearchComesWithANewMailSetupOnce(t *testing.T) {
	f := newMailSearchFixture(t)
	ctx := context.Background()
	// A server whose mail programs were already installed waits for the
	// administrator (a repeated or resumed mail setup).
	if reason := f.p.turnMailSearchOnForNewMail(ctx, true); !strings.Contains(reason, "already installed") || len(f.calls) != 0 {
		t.Fatalf("mail already installed: %q %v", reason, f.calls)
	}
	// A server that already keeps mailboxes waits for the administrator.
	if reason := f.p.turnMailSearchOnForNewMail(ctx, false); !strings.Contains(reason, "already keeps mailboxes") || len(f.calls) != 0 || f.row(t).ApplyState != "" {
		t.Fatalf("existing mailboxes: %q %v", reason, f.calls)
	}
	f.exec(t, `DELETE FROM email_accounts`)
	if reason := f.p.turnMailSearchOnForNewMail(ctx, false); reason != "" || strings.Join(f.calls, ",") != "status,apply-off,package" {
		t.Fatalf("new mail setup: %q %v", reason, f.calls)
	}
	if row := f.row(t); !row.Enabled || row.Active || row.State != mailSearchRunning {
		t.Fatalf("after the setup: %+v", row)
	}
	f.calls = nil
	if reason := f.p.turnMailSearchOnForNewMail(ctx, false); reason != "" || len(f.calls) != 0 {
		t.Fatalf("already on: %q %v", reason, f.calls)
	}
	// The administrator turned it off: a second mail setup leaves it off.
	f.exec(t, `UPDATE mail_search_index SET enabled = 0, state = 'idle'`)
	if reason := f.p.turnMailSearchOnForNewMail(ctx, false); reason == "" || len(f.calls) != 0 {
		t.Fatalf("chosen before: %q %v", reason, f.calls)
	}
	// A system without the package: the setup goes on and the reason stays.
	f.exec(t, `UPDATE mail_search_index SET apply_state = ''`)
	f.pkg = transport.MailSearchApplyResponse{Code: transport.MailSearchCodeNoPackage, Class: transport.MailSearchPrerequisite, Error: "no package"}
	if reason := f.p.turnMailSearchOnForNewMail(ctx, false); reason != "no package" {
		t.Fatalf("no package: %q", reason)
	}
	if row := f.row(t); row.Enabled || row.ApplyCode != transport.MailSearchCodeNoPackage {
		t.Fatalf("after no package: %+v", row)
	}
}

// 21 Dec 2026 (beta.5 check on a real system): the first setup installs the
// web server and PHP before the mail step, so a new server with webmail must
// still count as a new mail setup; only a mail transfer program or a mail
// store that is already there makes it an existing one.
func TestOnlyMailProgramsMakeAMailSetupAnExistingOne(t *testing.T) {
	yes, no := true, false
	scan := func(installed ...string) []ManagedServiceResponse {
		all := []string{"postfix", "dovecot", "nginx", "php-fpm", "roundcube", "rspamd"}
		out := make([]ManagedServiceResponse, 0, len(all))
		for _, id := range all {
			state := &no
			for _, have := range installed {
				if have == id {
					state = &yes
				}
			}
			out = append(out, ManagedServiceResponse{ID: id, IsInstalled: state})
		}
		return out
	}
	for _, c := range []struct {
		installed []string
		want      bool
	}{
		{nil, false},
		{[]string{"nginx", "php-fpm"}, false},
		{[]string{"nginx", "php-fpm", "roundcube", "rspamd"}, false},
		{[]string{"dovecot"}, true},
		{[]string{"postfix"}, true},
		{[]string{"nginx", "php-fpm", "postfix", "dovecot"}, true},
	} {
		if got := mailProgramsWereInstalled(scan(c.installed...)); got != c.want {
			t.Errorf("installed %v: existing mail setup = %v, want %v", c.installed, got, c.want)
		}
	}
}
