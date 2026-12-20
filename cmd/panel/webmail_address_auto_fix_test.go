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

// Correction round of PR #517 (20 Dec 2026): the reviews' findings, each
// driven through passes and the clock.

func webmailAutoReady(t *testing.T) *webmailAutoTestWorld {
	t.Helper()
	return newWebmailAutoTestWorld(t, webmailAddressTestResolver{"mail.celikhost.com": {"203.0.113.10"}}, FirewallStatusResp{})
}

func setWebmailAutoBeforeAdmit(t *testing.T, hook func()) {
	t.Helper()
	keep := webmailAutoBeforeAdmit
	t.Cleanup(func() { webmailAutoBeforeAdmit = keep })
	webmailAutoBeforeAdmit = hook
}

// Must fix 1 (review A1 = B S7): what changes between the pass's first read
// and the admission starts nothing and records nothing that claims progress.
func TestWebmailAutoReadsAgainUnderTheLeaseAndStartsNothingThatChanged(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		name   string
		change func(*webmailAutoTestWorld)
	}{
		{"the owner removed it", func(w *webmailAutoTestWorld) {
			if err := w.panel.recordWebmailOwnerRemoved(ctx, "mail.celikhost.com"); err != nil {
				w.t.Fatal(err)
			}
		}},
		{"a person gave webmail an address", func(w *webmailAutoTestWorld) {
			if err := w.panel.saveWebmailAddress(ctx, "post.celikhost.com"); err != nil {
				w.t.Fatal(err)
			}
		}},
		{"a person's operation was recorded", func(w *webmailAutoTestWorld) {
			if _, err := w.panel.createServiceOperationRequestWithState(ctx, serviceOperationKindWebmailAddressRemove, "roundcube", "mail.celikhost.com", mustServiceOperationRequestID(w.t), serviceOperationActor{UserID: w.userID}, "queued", `{}`); err != nil {
				w.t.Fatal(err)
			}
			if _, err := w.panel.db.GetDB().Exec(`UPDATE service_operations SET status = ?, finished_at = ? WHERE kind = ?`, serviceOperationFailed, "2026-12-20T01:00:00Z", serviceOperationKindWebmailAddressRemove); err != nil {
				w.t.Fatal(err)
			}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			world := webmailAutoReady(t)
			setWebmailAutoBeforeAdmit(t, func() { tc.change(world) })
			wait, record := world.pass()
			if world.enableCount() != 0 || world.operations() != 0 {
				t.Fatalf("an enable started after %s: %d", tc.name, world.enableCount())
			}
			if record.State == webmailAutoWorking || record.RequestID != "" || record.Requests != 0 || wait != webmailAutoBusyWait {
				t.Fatalf("progress was recorded: %v %+v", wait, record)
			}
		})
	}
	// Without a change between the reads, the same pass starts the enable.
	world := webmailAutoReady(t)
	setWebmailAutoBeforeAdmit(t, func() {})
	world.pass()
	if world.enableCount() != 1 {
		t.Fatalf("no enable without a change: %d", world.enableCount())
	}
}

// Must fix 1: a read that fails never looks like "no address" or "not
// removed": the pass stops and tries later; the view claims nothing.
func TestWebmailAutoStopsWhenItCannotRead(t *testing.T) {
	ctx := context.Background()
	for _, key := range []string{settingWebmailAddress, settingWebmailOwnerChoice, settingWebmailAddressAuto, settingMailHostname} {
		t.Run(key, func(t *testing.T) {
			world := webmailAutoReady(t)
			keep := webmailAutoSetting
			t.Cleanup(func() { webmailAutoSetting = keep })
			webmailAutoSetting = func(p *Panel, ctx context.Context, asked string) (string, error) {
				if asked == key {
					return "", errors.New("database is locked")
				}
				return keep(p, ctx, asked)
			}
			wait, record := world.pass()
			if world.enableCount() != 0 || world.operations() != 0 || wait != webmailAutoBusyWait || record.State != "" {
				t.Fatalf("a pass that could not read %s acted: %v %+v %d", key, wait, record, world.enableCount())
			}
			if key != settingMailHostname {
				if view := world.panel.webmailAutoViewFor(ctx); view.State != webmailAutoOff {
					t.Fatalf("the view claims %+v", view)
				}
			}
			// A failure between the first read and the admission: nothing.
			webmailAutoSetting = keep
			failing := false
			webmailAutoSetting = func(p *Panel, ctx context.Context, asked string) (string, error) {
				if failing && asked == settingWebmailOwnerChoice {
					return "", errors.New("database is locked")
				}
				return keep(p, ctx, asked)
			}
			setWebmailAutoBeforeAdmit(t, func() { failing = true })
			world.pass()
			if world.enableCount() != 0 {
				t.Fatalf("an enable after a failed read under the lease: %d", world.enableCount())
			}
		})
	}
}

// Must fix 1: only a person's own action ends the owner's removal; the
// panel's own enable (and its recovery) never does.
func TestThePanelsOwnEnableNeverEndsTheOwnersRemoval(t *testing.T) {
	world := webmailAutoReady(t)
	ctx := context.Background()
	if err := world.panel.recordWebmailOwnerRemoved(ctx, "mail.celikhost.com"); err != nil {
		t.Fatal(err)
	}
	outcome := &transport.WebmailAddressResponse{}
	if _, failure := world.panel.runWebmailAddressEnable(serviceOperationBoundContext(), "mail.celikhost.com", "", "", true, outcome); failure != nil {
		t.Fatalf("enable: %+v", failure)
	}
	if _, removed := world.panel.webmailOwnerRemoved(ctx); !removed {
		t.Fatal("the panel's own enable ended the owner's removal")
	}
	// The recovery of an interrupted automatic enable neither.
	keepStatus := readWebmailAddressStatusFromAgent
	t.Cleanup(func() { readWebmailAddressStatusFromAgent = keepStatus })
	readWebmailAddressStatusFromAgent = func(*Panel, context.Context, string, bool) (transport.WebmailAddressStatusResponse, error) {
		return transport.WebmailAddressStatusResponse{Present: true, Managed: true, Proved: true}, nil
	}
	op := serviceOperation{Kind: serviceOperationKindWebmailAddress, PackageName: "mail.celikhost.com", OperationData: `{"replace":"","automatic":true}`}
	if _, failure := world.panel.reconcileInterruptedWebmailAddress(ctx, op); failure != nil {
		t.Fatalf("recovery: %+v", failure)
	}
	if _, removed := world.panel.webmailOwnerRemoved(ctx); !removed {
		t.Fatal("the recovery of the panel's own enable ended the owner's removal")
	}
	// A person's own enable does.
	if _, failure := world.panel.runWebmailAddressEnable(serviceOperationBoundContext(), "mail.celikhost.com", "", "", false, outcome); failure != nil {
		t.Fatalf("enable: %+v", failure)
	}
	if _, removed := world.panel.webmailOwnerRemoved(ctx); removed {
		t.Fatal("the person's own enable did not end the removal")
	}
}

// Must fix 3 (review A3): anything in the owner's choice that is not exactly
// the panel's own record of the known version reads as removed; the card
// says the record could not be read. The worker's record likewise starts
// nothing.
func TestWebmailAutoMalformedRecordsStartNothing(t *testing.T) {
	ctx := context.Background()
	for _, raw := range []string{`{"choice":"set"}`, `{"version":2,"choice":"set"}`, `{"version":1,"choice":"later"}`, `not json`, `{"version":1,"choice":"removed"`} {
		world := webmailAutoReady(t)
		if err := world.panel.setSetting(ctx, settingWebmailOwnerChoice, raw); err != nil {
			t.Fatal(err)
		}
		world.pass()
		if world.enableCount() != 0 || world.operations() != 0 {
			t.Fatalf("%s: an enable started", raw)
		}
		view := world.panel.webmailAutoViewFor(ctx)
		if view.State != webmailAutoRemoved || view.Reason != "choice_unreadable" {
			t.Fatalf("%s: view %+v", raw, view)
		}
	}
	// The panel's own "set" of the known version decides nothing against it.
	world := webmailAutoReady(t)
	world.panel.clearWebmailOwnerRemoved(ctx)
	world.pass()
	if world.enableCount() != 1 {
		t.Fatalf("a recorded set blocked the panel: %d", world.enableCount())
	}
	for _, raw := range []string{`{"version":2,"state":"waiting"}`, `{"state":"waiting"}`, `garbage`} {
		world := webmailAutoReady(t)
		if err := world.panel.setSetting(ctx, settingWebmailAddressAuto, raw); err != nil {
			t.Fatal(err)
		}
		world.pass()
		world.pass()
		if world.enableCount() != 0 {
			t.Fatalf("%s: an enable started from an unreadable record", raw)
		}
		if view := world.panel.webmailAutoViewFor(ctx); view.State != webmailAutoStopped || view.Reason != "record_unreadable" || view.Who != webmailAutoWhoOwner {
			t.Fatalf("%s: view %+v", raw, view)
		}
		if raw, _ := webmailAutoSetting(world.panel, ctx, settingWebmailAddressAuto); raw == "" {
			t.Fatal("the unreadable record was overwritten")
		}
	}
}

// Must fix 4 (review B M1): the card is told that the last operation was the
// panel's own, so it says that state in one voice.
func TestTheLastOperationSaysItWasThePanelsOwn(t *testing.T) {
	world := newWebmailAutoTestWorld(t, webmailAddressTestResolver{"mail.celikhost.com": {"203.0.113.10"}}, FirewallStatusResp{})
	world.answer = func(request transport.WebmailAddressEnableRequest) transport.WebmailAddressResponse {
		return transport.WebmailAddressResponse{Host: request.Host, ErrorCode: "CERTIFICATE_FAILED", Error: "certbot could not obtain a certificate"}
	}
	world.pass()
	world.pass()
	read := func() map[string]any {
		recorder := httptest.NewRecorder()
		world.panel.handleWebmailAddress(recorder, serviceStateAtomicRequest(http.MethodGet, webmailAddressPath, "", world.userID))
		var body map[string]any
		if recorder.Code != http.StatusOK || json.Unmarshal(recorder.Body.Bytes(), &body) != nil {
			t.Fatalf("GET: %d %s", recorder.Code, recorder.Body.String())
		}
		return body
	}
	last, _ := read()["last_operation"].(map[string]any)
	if last == nil || last["automatic"] != true || last["kind"] != serviceOperationKindWebmailAddress || last["status"] != serviceOperationFailed {
		t.Fatalf("last operation: %+v", last)
	}
	// A person's operation carries no such mark.
	if _, err := world.panel.createServiceOperationRequestWithState(context.Background(), serviceOperationKindWebmailAddress, "roundcube", "mail.celikhost.com", mustServiceOperationRequestID(t), serviceOperationActor{UserID: world.userID}, "queued", `{"replace":"","automatic":false}`); err != nil {
		t.Fatal(err)
	}
	last, _ = read()["last_operation"].(map[string]any)
	if _, marked := last["automatic"]; marked || last["id"] == nil {
		t.Fatalf("a person's operation: %+v", last)
	}
}

// Must fix 5 (review B M2): this server's own address unknown is the owner's
// at once; public DNS that cannot be asked is nobody's for a day, then his.
func TestWebmailAutoSaysWhoActsWhenNothingCanBeAsked(t *testing.T) {
	ctx := context.Background()
	world := newWebmailAutoTestWorld(t, webmailAddressTestResolver{}, FirewallStatusResp{})
	// This server's public IPv4 address cannot be read.
	t.Setenv("CELIKPANEL_SERVER_IP", "not-an-address")
	_, record := world.pass()
	if record.Reason != "server_address_unknown" || record.Who != webmailAutoWhoOwner {
		t.Fatalf("server address: %+v", record)
	}
	if problems := world.panel.webmailAutoProblems(ctx); len(problems) != 1 || problems[0].Reason != "server_address_unknown" {
		t.Fatalf("problems: %+v", problems)
	}
	// Public DNS that cannot be asked (a resolver that times out).
	world2 := newWebmailAutoTestWorld(t, webmailAddressTestResolver{}, FirewallStatusResp{})
	webmailAddressResolvers = func() []hostResolver { return []hostResolver{failingWebmailResolver{}} }
	_, record = world2.pass()
	if record.Reason != "dns_unknown" || record.Who != webmailAutoWhoNobody {
		t.Fatalf("first look: %+v", record)
	}
	if problems := world2.panel.webmailAutoProblems(ctx); len(problems) != 0 {
		t.Fatalf("a problem within the day: %+v", problems)
	}
	world2.advance(23 * time.Hour)
	_, record = world2.pass()
	if record.Who != webmailAutoWhoNobody {
		t.Fatalf("before the day: %+v", record)
	}
	world2.advance(2 * time.Hour)
	_, record = world2.pass()
	if record.Reason != "dns_unknown" || record.Who != webmailAutoWhoOwner {
		t.Fatalf("after the day: %+v", record)
	}
	if problems := world2.panel.webmailAutoProblems(ctx); len(problems) != 1 || problems[0].Reason != "dns_unknown" || problems[0].Value != 1 {
		t.Fatalf("problems after the day: %+v", problems)
	}
}

type failingWebmailResolver struct{}

func (failingWebmailResolver) LookupHost(context.Context, string) ([]string, error) {
	return nil, errors.New("i/o timeout")
}

// Item 7 (review A5): a customer's zone is never written by the panel itself;
// an administrator's domain zone is.
func TestWebmailAutoWritesOnlyIntoZonesOfTheAdministrator(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		role  string
		write bool
	}{{"customer", false}, {"reseller", false}, {"admin", true}} {
		t.Run(tc.role, func(t *testing.T) {
			world := newWebmailAutoTestWorld(t, webmailAddressTestResolver{}, FirewallStatusResp{})
			owner := int64(world.userID)
			if tc.role != "admin" {
				result, err := world.panel.db.GetDB().Exec(`INSERT INTO users (username, password_hash, email, role) VALUES ('owner', 'x', 'owner@example.test', ?)`, tc.role)
				if err != nil {
					t.Fatal(err)
				}
				owner, _ = result.LastInsertId()
			}
			// The database already refuses a customer's domain above the
			// server's mail host name (migration 080); the panel's own rule
			// is tested beside it, with the domain made before the name.
			if err := world.panel.setSetting(ctx, settingMailHostname, ""); err != nil {
				t.Fatal(err)
			}
			if _, err := world.panel.db.GetDB().Exec(`
				INSERT INTO subscriptions (id, owner_id, name, status) VALUES (8801, ?, 'one', 'active');
				INSERT INTO domains (id, subscription_id, name, status, dns_management) VALUES (8811, 8801, 'celikhost.com', 'active', 'local');
				INSERT INTO pdns_domains (name, type) VALUES ('celikhost.com', 'NATIVE');`, owner); err != nil {
				t.Fatal(err)
			}
			if err := world.panel.setSetting(ctx, settingMailHostname, "mail.celikhost.com"); err != nil {
				t.Fatal(err)
			}
			_, record := world.pass()
			if tc.write {
				if len(world.added) != 2 || record.Reason != "dns_spreading" {
					t.Fatalf("an administrator's zone: %+v %d", record, len(world.added))
				}
				return
			}
			if len(world.added) != 0 || record.State != webmailAutoWaiting || record.Reason != "record_needed_zone" || record.Who != webmailAutoWhoOwner || record.Zone != "celikhost.com" || len(record.Records) != 2 {
				t.Fatalf("a %s's zone: %+v %d", tc.role, record, len(world.added))
			}
			view := world.panel.webmailAutoViewFor(ctx)
			if view.Zone != "celikhost.com" || len(view.Records) != 2 {
				t.Fatalf("view: %+v", view)
			}
			if problems := world.panel.webmailAutoProblems(ctx); len(problems) != 1 || problems[0].Reason != "record_needed_zone" {
				t.Fatalf("problems: %+v", problems)
			}
		})
	}
}

// Item 8 (review A6): no zone write while the first setup changes the server.
func TestWebmailAutoWritesNoZoneWhileTheSetupRuns(t *testing.T) {
	world := newWebmailAutoTestWorld(t, webmailAddressTestResolver{}, FirewallStatusResp{})
	seedWebmailAutoZone(t, world.panel)
	conn, err := world.panel.db.GetDB().Conn(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, statement := range []string{`PRAGMA foreign_keys = OFF`,
		`INSERT INTO server_setup_executions (id, request_id, plan_id, status, execution_json, created_at, updated_at) VALUES ('` + strings.Repeat("e", 32) + `', '` + strings.Repeat("e", 32) + `', 'plan', 'running', '{"steps":[]}', 'x', 'x')`,
		`PRAGMA foreign_keys = ON`} {
		if _, err := conn.ExecContext(context.Background(), statement); err != nil {
			t.Fatal(err)
		}
	}
	conn.Close()
	_, record := world.pass()
	if len(world.added) != 0 || record.Reason != "busy" || record.Who != webmailAutoWhoNobody {
		t.Fatalf("during the setup: %+v %d", record, len(world.added))
	}
	if _, err := world.panel.db.GetDB().Exec(`DELETE FROM server_setup_executions`); err != nil {
		t.Fatal(err)
	}
	world.pass()
	if len(world.added) != 2 {
		t.Fatalf("after the setup: %d", len(world.added))
	}
}

// Item 9 (review A7) and 16: only a SAVED mail host name is taken; the
// system's own host name, the certificate's or a name server's never.
func TestWebmailAutoTakesOnlyTheSavedMailHostName(t *testing.T) {
	world := newWebmailAutoTestWorld(t, webmailAddressTestResolver{"mail.other.test": {"203.0.113.10"}}, FirewallStatusResp{})
	if err := world.panel.setSetting(context.Background(), settingMailHostname, ""); err != nil {
		t.Fatal(err)
	}
	readMailProfileHostname = func() (string, error) { return "mail.other.test", nil }
	_, record := world.pass()
	if record.Host == "mail.other.test" || world.enableCount() != 0 {
		t.Fatalf("an unsaved name was taken: %+v", record)
	}
	// The saved one equal to the system's own host name is the panel's own.
	if err := world.panel.setSetting(context.Background(), settingMailHostname, "mail.other.test"); err != nil {
		t.Fatal(err)
	}
	_, record = world.pass()
	if record.Host == "mail.other.test" || world.enableCount() != 0 {
		t.Fatalf("the system's own host name was given to webmail: %+v", record)
	}
}

// Item 10 (review B S1): only a request that reached the certificate
// authority counts against the day; the count is the automatic way's, not a
// name's; "three times today" is said only when true.
func TestWebmailAutoCountsOnlyRequestsThatReachedTheAuthority(t *testing.T) {
	world := webmailAutoReady(t)
	world.answer = func(request transport.WebmailAddressEnableRequest) transport.WebmailAddressResponse {
		return transport.WebmailAddressResponse{Host: request.Host, RolledBack: true, ErrorCode: "CHALLENGE_UNREACHABLE", Error: "port 80 on this server did not answer the certificate check; nothing was asked of Let's Encrypt"}
	}
	for range 6 {
		world.pass()
		_, record := world.pass()
		if record.Requests != 0 || record.Reason == "limit_today" {
			t.Fatalf("a try that never reached the authority was counted: %+v", record)
		}
		world.advance(3 * time.Hour)
	}
	if world.enableCount() < 3 {
		t.Fatalf("tries: %d", world.enableCount())
	}
	// The web server stopped: its own wait, not counted.
	world2 := webmailAutoReady(t)
	world2.answer = func(request transport.WebmailAddressEnableRequest) transport.WebmailAddressResponse {
		return transport.WebmailAddressResponse{Host: request.Host, ErrorCode: "NGINX_UNAVAILABLE", Error: "nginx is not active"}
	}
	for range 5 {
		world2.pass()
		_, record := world2.pass()
		if record.Requests != 0 || record.Reason != "web_server" {
			t.Fatalf("a stopped web server was counted: %+v", record)
		}
		world2.advance(31 * time.Minute)
	}
	// Results that are not known: bounded by their own count.
	world3 := webmailAutoReady(t)
	keep := enableWebmailAddressThroughAgent
	t.Cleanup(func() { enableWebmailAddressThroughAgent = keep })
	unknown := 0
	enableWebmailAddressThroughAgent = func(*Panel, context.Context, transport.WebmailAddressEnableRequest) (transport.WebmailAddressResponse, error) {
		unknown++
		return transport.WebmailAddressResponse{}, errors.New("the agent's answer did not arrive")
	}
	for range 12 {
		world3.pass()
		world3.pass()
		world3.advance(11 * time.Minute)
		if world3.now.Day() != 20 {
			break
		}
	}
	if unknown != webmailAutoUnknownsPerDay {
		t.Fatalf("tries with an unknown result in a day: %d", unknown)
	}
	enableWebmailAddressThroughAgent = keep
	// A refusal that reached the authority counts, and a changed name does
	// not reset the day's count.
	world4 := webmailAutoReady(t)
	world4.answer = func(request transport.WebmailAddressEnableRequest) transport.WebmailAddressResponse {
		return transport.WebmailAddressResponse{Host: request.Host, RolledBack: true, ErrorCode: "CERTIFICATE_FAILED", Error: "certbot could not obtain a certificate"}
	}
	world4.pass()
	_, record := world4.pass()
	if record.Requests != 1 {
		t.Fatalf("a refusal of the authority was not counted: %+v", record)
	}
	answers := webmailAddressTestResolver{"post.celikhost.com": {"203.0.113.10"}}
	webmailAddressResolvers = func() []hostResolver { return []hostResolver{answers} }
	if err := world4.panel.setSetting(context.Background(), settingMailHostname, "post.celikhost.com"); err != nil {
		t.Fatal(err)
	}
	_, record = world4.pass()
	_, record = world4.pass()
	if record.Host != "post.celikhost.com" || record.Requests != 2 {
		t.Fatalf("a changed name reset the day's count: %+v", record)
	}
}

// Item 11 (review B S2): a temporary refusal of the zone editor waits and is
// tried again, within a bound; a set that got in only partly is completed
// without a duplicate.
func TestWebmailAutoZoneEditorRefusalsThatPassWait(t *testing.T) {
	world := newWebmailAutoTestWorld(t, webmailAddressTestResolver{}, FirewallStatusResp{})
	seedWebmailAutoZone(t, world.panel)
	calls := 0
	webmailAutoAddRecord = func(p *Panel, _ context.Context, _ *webmailAddressZone, record webmailAddressDNSRecord) (int, string) {
		calls++
		// The A record gets in; the AAAA meets a busy editor the first time.
		if record.Type == "AAAA" && calls == 2 {
			return http.StatusConflict, "Nothing was changed: the backup DNS server has not yet confirmed this server's current zone list"
		}
		world.added = append(world.added, record)
		if _, err := p.db.GetDB().Exec(`INSERT INTO pdns_records (domain_id, name, type, content, ttl) VALUES (1, 'mail.celikhost.com', ?, ?, ?)`, record.Type, record.Content, record.TTL); err != nil {
			t.Fatal(err)
		}
		return http.StatusCreated, ""
	}
	wait, record := world.pass()
	if record.State != webmailAutoWaiting || record.Reason != "zone_busy" || record.Who != webmailAutoWhoNobody || wait <= 0 || record.RecordAddedAt != "" {
		t.Fatalf("busy editor: %v %+v", wait, record)
	}
	world.advance(wait)
	_, record = world.pass()
	if record.Reason != "dns_spreading" || len(world.added) != 2 || world.added[0].Type != "A" || world.added[1].Type != "AAAA" {
		t.Fatalf("completed: %+v %+v", record, world.added)
	}
	var count int
	world.panel.db.GetDB().QueryRow(`SELECT COUNT(*) FROM pdns_records WHERE name = 'mail.celikhost.com'`).Scan(&count)
	if count != 2 {
		t.Fatalf("records in the zone: %d", count)
	}
	// A temporary refusal that keeps coming ends with the owner, bounded.
	world2 := newWebmailAutoTestWorld(t, webmailAddressTestResolver{}, FirewallStatusResp{})
	seedWebmailAutoZone(t, world2.panel)
	world2.addCode = http.StatusServiceUnavailable
	var last webmailAutoRecord
	for range webmailAutoZoneTries + 3 {
		_, last = world2.pass()
		world2.advance(time.Hour)
	}
	if last.State != webmailAutoStopped || last.Reason != "record_refused" || len(world2.added) != webmailAutoZoneTries+1 {
		t.Fatalf("bounded: %+v %d", last, len(world2.added))
	}
}

// Item 15 (review B S6): "Leave webmail without an address" is recorded
// exactly like a removal; it ends the Problems now line; the person's own
// address brings it back.
func TestLeaveWebmailWithoutAnAddress(t *testing.T) {
	ctx := context.Background()
	world := newWebmailAutoTestWorld(t, webmailAddressTestResolver{}, FirewallStatusResp{})
	world.pass()
	if problems := world.panel.webmailAutoProblems(ctx); len(problems) != 1 {
		t.Fatalf("before: %+v", problems)
	}
	audited := observeServiceOperationAudits(world.panel)
	recorder := httptest.NewRecorder()
	world.panel.handleWebmailAddressLeave(recorder, serviceStateAtomicRequest(http.MethodPost, webmailAddressLeavePath, `{}`, world.userID))
	if recorder.Code != http.StatusOK {
		t.Fatalf("leave: %d %s", recorder.Code, recorder.Body.String())
	}
	waitForServiceOperationAudit(t, audited, "webmail.address.leave:mail.celikhost.com")
	choice, removed := world.panel.webmailOwnerRemoved(ctx)
	if !removed || choice.Host != "mail.celikhost.com" || choice.Version != webmailOwnerChoiceVersion {
		t.Fatalf("choice: %+v %v", choice, removed)
	}
	if problems := world.panel.webmailAutoProblems(ctx); len(problems) != 0 {
		t.Fatalf("after: %+v", problems)
	}
	if view := world.panel.webmailAutoViewFor(ctx); view.State != webmailAutoRemoved {
		t.Fatalf("view: %+v", view)
	}
	world.advance(48 * time.Hour)
	world.pass()
	if world.enableCount() != 0 || len(world.added) != 0 {
		t.Fatal("the panel acted after the owner left webmail without an address")
	}
	// Only a POST, and never beside an address.
	recorder = httptest.NewRecorder()
	world.panel.handleWebmailAddressLeave(recorder, serviceStateAtomicRequest(http.MethodGet, webmailAddressLeavePath, ``, world.userID))
	if recorder.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET: %d", recorder.Code)
	}
	if err := world.panel.saveWebmailAddress(ctx, "post.celikhost.com"); err != nil {
		t.Fatal(err)
	}
	recorder = httptest.NewRecorder()
	world.panel.handleWebmailAddressLeave(recorder, serviceStateAtomicRequest(http.MethodPost, webmailAddressLeavePath, `{}`, world.userID))
	if recorder.Code != http.StatusConflict {
		t.Fatalf("beside an address: %d", recorder.Code)
	}
	// "Give webmail an address": the person's own enable ends the choice.
	if err := world.panel.clearWebmailAddress(ctx); err != nil {
		t.Fatal(err)
	}
	if _, failure := world.panel.runWebmailAddressEnable(serviceOperationBoundContext(), "mail.celikhost.com", "", "", false, &transport.WebmailAddressResponse{}); failure != nil {
		t.Fatalf("enable: %+v", failure)
	}
	if _, removed := world.panel.webmailOwnerRemoved(ctx); removed {
		t.Fatal("the person's own address did not end the choice")
	}
}

// Item 14 (review B S5) and 17: the problem says whether the panel goes on by
// itself; a gone operation row is a result that is not known with its
// bounded wait; the firewall that cannot be read is said.
func TestWebmailAutoSmallerCorrections(t *testing.T) {
	ctx := context.Background()
	world := webmailAutoReady(t)
	if err := world.panel.saveWebmailAutoRecord(ctx, webmailAutoRecord{State: webmailAutoWorking, Host: "mail.celikhost.com", Source: webmailAutoSourceMail, RequestID: strings.Repeat("a", 32), Day: "2026-12-20", Requests: 1}); err != nil {
		t.Fatal(err)
	}
	wait, record := world.pass()
	if record.Reason != "result_unknown" || record.Who != webmailAutoWhoNobody || record.RequestID != "" || record.Requests != 0 || wait <= 0 || wait > webmailAutoUnknownWait || world.enableCount() != 0 {
		t.Fatalf("a gone row: %v %+v", wait, record)
	}
	world.advance(webmailAutoUnknownWait)
	world.pass()
	if world.enableCount() != 1 {
		t.Fatalf("after the bounded wait: %d", world.enableCount())
	}
	// A stopped refusal: Value 0 (the alert does not say "by itself").
	world2 := webmailAutoReady(t)
	world2.answer = func(request transport.WebmailAddressEnableRequest) transport.WebmailAddressResponse {
		return transport.WebmailAddressResponse{Host: request.Host, ErrorCode: "NAME_IN_USE", Error: "another server block answers this name"}
	}
	world2.pass()
	world2.pass()
	problems := world2.panel.webmailAutoProblems(ctx)
	if len(problems) != 1 || problems[0].Value != 0 || problems[0].Reason != "refused" || strings.Contains(problems[0].Name, "NAME_IN_USE") {
		t.Fatalf("stopped: %+v", problems)
	}
	en, tr := alertLine(pendingAlertMail{kind: "webmail_address_waiting", subject: "mail.celikhost.com", value: 0})
	if strings.Contains(en, "finishes by itself") || strings.Contains(tr, "kendiliğinden bitirir") {
		t.Fatalf("a stopped state's alert: %s / %s", en, tr)
	}
	en, _ = alertLine(pendingAlertMail{kind: "webmail_address_waiting", subject: "mail.celikhost.com", value: 1})
	if !strings.Contains(en, "finishes by itself") {
		t.Fatalf("a waiting state's alert: %s", en)
	}
	// The firewall's state could not be read: said on the card.
	world3 := webmailAutoReady(t)
	webmailAddressFirewallStatus = func(*Panel) (FirewallStatusResp, error) { return FirewallStatusResp{}, errors.New("nft list failed") }
	world3.answer = func(request transport.WebmailAddressEnableRequest) transport.WebmailAddressResponse {
		return transport.WebmailAddressResponse{Host: request.Host, RolledBack: true, ErrorCode: "CERTIFICATE_FAILED", Error: "refused"}
	}
	world3.pass()
	world3.pass()
	world3.advance(time.Minute)
	world3.pass()
	if view := world3.panel.webmailAutoViewFor(ctx); !view.FirewallUnknown {
		t.Fatalf("firewall unknown not said: %+v", view)
	}
}
