package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

// 20 Dec 2026: webmail gets its address by itself (webmail_address_auto.go).
// The name comes from the panel's records; the work is the person's own check
// and enable; waiting says who acts; requests are bounded; nothing that reads
// starts anything; the owner's removal and his own address win.

func TestWebmailAutoNameComesFromThePanelsOwnRecords(t *testing.T) {
	// own: what the panel answers on (its certificate, the setup's panel
	// name, the system's own host name); owned: the domains it has a record
	// of owning.
	own := []string{"panel.example.com", "webmail.taken.test", "host.example.com"}
	owned := []string{"example.com", "taken.test"}
	for _, tc := range []struct {
		name, mail, panel, want, source string
	}{
		{"the mail server's own host name", "mail.example.com", "panel.example.com", "mail.example.com", webmailAutoSourceMail},
		{"case and the final dot are the name's", "Mail.Example.COM.", "panel.example.com", "mail.example.com", webmailAutoSourceMail},
		{"the mail host name is the panel's own name", "panel.example.com", "panel.example.com", "webmail.example.com", webmailAutoSourcePanel},
		{"the mail host name is the system's own host name", "host.example.com", "panel.example.com", "webmail.example.com", webmailAutoSourcePanel},
		{"no mail host name", "", "panel.example.com", "webmail.example.com", webmailAutoSourcePanel},
		{"a mail host name that is no host name", "localhost", "panel.example.com", "webmail.example.com", webmailAutoSourcePanel},
		{"a panel on its domain itself", "", "example.com", "webmail.example.com", webmailAutoSourcePanel},
		{"webmail.<domain> is the panel's own name", "panel.example.com", "x.taken.test", "", ""},
		{"no panel host name either", "panel.example.com", "", "", ""},
		{"nothing at all", "", "", "", ""},
	} {
		host, source := webmailAutoName(webmailAutoNames{mail: tc.mail, panel: tc.panel, owned: owned, own: own})
		if host != tc.want || source != tc.source {
			t.Errorf("%s: got %q %q, want %q %q", tc.name, host, source, tc.want, tc.source)
		}
	}
}

// Review A2: "webmail." + the panel's domain only under a domain the panel
// has a record of owning, never a name nobody here owns (a public suffix).
func TestWebmailAutoNameNeverLeavesTheOwnersDomain(t *testing.T) {
	for _, tc := range []struct {
		name, panel string
		owned       []string
		want        string
	}{
		{"example.com.tr, nothing recorded", "example.com.tr", nil, ""},
		{"example.com.tr recorded: com.tr is not it", "example.com.tr", []string{"example.com.tr"}, ""},
		{"a panel host under example.com.tr", "panel.example.com.tr", []string{"example.com.tr"}, "webmail.example.com.tr"},
		{"example.co.uk, nothing recorded", "example.co.uk", nil, ""},
		{"example.co.uk recorded: co.uk is not it", "example.co.uk", []string{"example.co.uk"}, ""},
		{"a two-label panel host that is recorded", "example.com", []string{"example.com"}, "webmail.example.com"},
		{"a two-label panel host nothing records", "example.com", nil, ""},
		{"a panel host under a domain nobody recorded", "panel.example.com", []string{"other.test"}, ""},
		{"a panel host three labels under a recorded domain", "panel.east.eu.example.com", []string{"example.com"}, "webmail.east.eu.example.com"},
	} {
		host, _ := webmailAutoName(webmailAutoNames{panel: tc.panel, owned: tc.owned, own: []string{tc.panel}})
		if host != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, host, tc.want)
		}
	}
}

// webmailAutoTestWorld is one panel with Roundcube installed, a licence, the
// mail host name mail.celikhost.com and a clock the test moves.
type webmailAutoTestWorld struct {
	t        *testing.T
	panel    *Panel
	userID   int
	mu       sync.Mutex
	now      time.Time
	enables  []transport.WebmailAddressEnableRequest
	answer   func(transport.WebmailAddressEnableRequest) transport.WebmailAddressResponse
	added    []webmailAddressDNSRecord
	addCode  int
	licensed bool
	present  bool
	apache   bool
}

func newWebmailAutoTestWorld(t *testing.T, answers webmailAddressTestResolver, firewall FirewallStatusResp) *webmailAutoTestWorld {
	t.Helper()
	panel, _, _, userID := newServiceStateAtomicPanel(t)
	world := &webmailAutoTestWorld{t: t, panel: panel, userID: userID, now: time.Date(2026, 12, 20, 1, 0, 0, 0, time.UTC), licensed: true, present: true, addCode: http.StatusOK}
	world.answer = func(request transport.WebmailAddressEnableRequest) transport.WebmailAddressResponse {
		return transport.WebmailAddressResponse{Enabled: true, Proved: true, Host: request.Host, CertificateIssued: true, CertificateExpires: "2027-03-20T00:00:00Z"}
	}
	stubWebmailAddressWorld(t, answers, firewall)
	restore := []func(){}
	keepNow, keepLicensed, keepInstalled, keepCert, keepAdd, keepEnable, keepHostname :=
		webmailAutoNow, webmailAutoLicensed, webmailAutoInstalled, webmailAutoPanelCertHost, webmailAutoAddRecord, enableWebmailAddressThroughAgent, readMailProfileHostname
	restore = append(restore, func() {
		webmailAutoNow, webmailAutoLicensed, webmailAutoInstalled, webmailAutoPanelCertHost, webmailAutoAddRecord, enableWebmailAddressThroughAgent, readMailProfileHostname =
			keepNow, keepLicensed, keepInstalled, keepCert, keepAdd, keepEnable, keepHostname
	})
	t.Cleanup(func() {
		for _, undo := range restore {
			undo()
		}
	})
	webmailAutoNow = func() time.Time { world.mu.Lock(); defer world.mu.Unlock(); return world.now }
	webmailAutoLicensed = func(*Panel, context.Context) bool { world.mu.Lock(); defer world.mu.Unlock(); return world.licensed }
	webmailAutoInstalled = func(*Panel, context.Context) map[string]bool {
		world.mu.Lock()
		defer world.mu.Unlock()
		return map[string]bool{"roundcube": world.present, "nginx": !world.apache, "apache": world.apache}
	}
	webmailAutoPanelCertHost = func() string { return "panel.celikhost.com" }
	readMailProfileHostname = func() (string, error) { return "panel.celikhost.com", nil }
	webmailAutoAddRecord = func(_ *Panel, _ context.Context, _ *webmailAddressZone, record webmailAddressDNSRecord) (int, string) {
		world.mu.Lock()
		defer world.mu.Unlock()
		world.added = append(world.added, record)
		if world.addCode != http.StatusOK {
			return world.addCode, "CNAME records cannot coexist with other records at the same name"
		}
		return world.addCode, ""
	}
	enableWebmailAddressThroughAgent = func(_ *Panel, ctx context.Context, request transport.WebmailAddressEnableRequest) (transport.WebmailAddressResponse, error) {
		if _, err := panelMutationBinding(ctx); err != nil {
			t.Errorf("the panel's own enable runs without the operation's lease: %v", err)
		}
		world.mu.Lock()
		world.enables = append(world.enables, request)
		answer := world.answer
		world.mu.Unlock()
		return answer(request), nil
	}
	if err := panel.setSetting(context.Background(), settingMailHostname, "mail.celikhost.com"); err != nil {
		t.Fatal(err)
	}
	return world
}

func (w *webmailAutoTestWorld) advance(d time.Duration) {
	w.mu.Lock()
	w.now = w.now.Add(d)
	w.mu.Unlock()
}

func (w *webmailAutoTestWorld) enableCount() int {
	w.mu.Lock()
	defer w.mu.Unlock()
	return len(w.enables)
}

// pass runs one pass and, when it started an enable, waits for that
// operation's end and for the lease it held.
func (w *webmailAutoTestWorld) pass() (time.Duration, webmailAutoRecord) {
	w.t.Helper()
	wait := w.panel.webmailAutoPass(context.Background())
	record := w.panel.readWebmailAutoRecord(context.Background())
	if record.RequestID != "" {
		deadline := time.Now().Add(3 * time.Second)
		for time.Now().Before(deadline) {
			op, err := w.panel.serviceOperationByRequestID(context.Background(), record.RequestID)
			if err == nil && op.Status != serviceOperationQueued && op.Status != serviceOperationRunning {
				break
			}
			time.Sleep(5 * time.Millisecond)
		}
		w.panel.serviceMutationMu.Lock()
		w.panel.serviceMutationMu.Unlock()
	}
	return wait, record
}

func (w *webmailAutoTestWorld) operations() int {
	var count int
	if err := w.panel.db.GetDB().QueryRow(`SELECT COUNT(*) FROM service_operations WHERE kind = ?`, serviceOperationKindWebmailAddress).Scan(&count); err != nil {
		w.t.Fatal(err)
	}
	return count
}

func TestWebmailAutoGivesTheAddressThroughThePersonsOwnEnable(t *testing.T) {
	world := newWebmailAutoTestWorld(t, webmailAddressTestResolver{"mail.celikhost.com": {"203.0.113.10", "2001:db8::10"}}, FirewallStatusResp{Enabled: true, EngineAvailable: true, TCPPorts: []int{22, 80, 443}})
	audited := observeServiceOperationAudits(world.panel)
	ctx := context.Background()
	// Before the first pass (a server updated a moment ago): the screens say
	// the panel looks shortly; nothing was started by reading.
	if view := world.panel.webmailAutoViewFor(ctx); view.State != webmailAutoPending {
		t.Fatalf("before the first pass: %+v", view)
	}
	wait, record := world.pass()
	if record.RequestID == "" || record.Host != "mail.celikhost.com" || record.Source != webmailAutoSourceMail || record.Requests != 1 || wait != webmailAutoWorkingWait {
		t.Fatalf("first pass: %v %+v", wait, record)
	}
	op, err := world.panel.serviceOperationByRequestID(ctx, record.RequestID)
	if err != nil || op.Kind != serviceOperationKindWebmailAddress || op.PackageName != "mail.celikhost.com" || op.Status != serviceOperationSucceeded || !strings.Contains(op.OperationData, `"automatic":true`) {
		t.Fatalf("the enable: %+v %v", op, err)
	}
	waitForServiceOperationAudit(t, audited, "webmail.address:mail.celikhost.com")
	if len(world.enables) != 1 || world.enables[0].Email != "state@example.test" || world.enables[0].Replace != "" {
		t.Fatalf("enable requests: %+v", world.enables)
	}
	if address, ok := world.panel.webmailAddress(ctx); !ok || address.Host != "mail.celikhost.com" {
		t.Fatalf("address: %+v %v", address, ok)
	}
	_, record = world.pass()
	if record.State != webmailAutoDone || record.RequestID != "" {
		t.Fatalf("after: %+v", record)
	}
	if view := world.panel.webmailAutoViewFor(ctx); view.State != webmailAutoDone {
		t.Fatalf("view: %+v", view)
	}
	// An address the panel holds is never given again or replaced.
	world.advance(48 * time.Hour)
	world.pass()
	if world.enableCount() != 1 {
		t.Fatalf("a second enable: %d", world.enableCount())
	}
}

func TestWebmailAutoFallsBackToWebmailOfThePanelsDomain(t *testing.T) {
	world := newWebmailAutoTestWorld(t, webmailAddressTestResolver{"webmail.celikhost.com": {"203.0.113.10"}}, FirewallStatusResp{})
	// celikhost.com is an infrastructure zone of this panel: a record of owning it.
	seedWebmailAutoZone(t, world.panel)
	// The mail host name is the panel's own name: refused as webmail's name.
	if err := world.panel.setSetting(context.Background(), settingMailHostname, "panel.celikhost.com"); err != nil {
		t.Fatal(err)
	}
	_, record := world.pass()
	if record.Host != "webmail.celikhost.com" || record.Source != webmailAutoSourcePanel || world.enableCount() != 1 {
		t.Fatalf("fallback: %+v %d", record, world.enableCount())
	}
}

func TestWebmailAutoWithNoUsableNameAsksTheOwner(t *testing.T) {
	world := newWebmailAutoTestWorld(t, webmailAddressTestResolver{}, FirewallStatusResp{})
	webmailAutoPanelCertHost = func() string { return "" }
	readMailProfileHostname = func() (string, error) { return "localhost", nil }
	if err := world.panel.setSetting(context.Background(), settingMailHostname, ""); err != nil {
		t.Fatal(err)
	}
	wait, record := world.pass()
	if record.State != webmailAutoNone || record.Reason != "no_name" || record.Who != webmailAutoWhoOwner || wait != webmailAutoIdleWait || world.operations() != 0 {
		t.Fatalf("no name: %v %+v", wait, record)
	}
	problems := world.panel.webmailAutoProblems(context.Background())
	if len(problems) != 1 || problems[0].Kind != "webmail_address_waiting" || problems[0].Subject != "" || problems[0].Reason != "no_name" || problems[0].Actor != "server_owner" {
		t.Fatalf("problems: %+v", problems)
	}
}

func TestWebmailAutoWaitsAndSaysWhoActs(t *testing.T) {
	answers := webmailAddressTestResolver{}
	world := newWebmailAutoTestWorld(t, answers, FirewallStatusResp{Enabled: true, EngineAvailable: true, TCPPorts: []int{22, 80, 443}})
	ctx := context.Background()
	for _, tc := range []struct {
		name    string
		answer  []string
		set     bool
		ports   []int
		reason  string
		who     string
		problem bool
	}{
		// Not in a zone served here: the record the owner adds at his DNS provider.
		{"no record", nil, false, []int{80, 443}, "record_needed", webmailAutoWhoOwner, true},
		// Public DNS could not be asked: nobody acts; the panel looks again.
		{"DNS not known", nil, true, []int{80, 443}, "dns_unknown", webmailAutoWhoNobody, false},
		{"another server", []string{"198.51.100.7"}, true, []int{80, 443}, "points_elsewhere", webmailAutoWhoOwner, true},
		{"closed ports", []string{"203.0.113.10"}, true, []int{22}, "firewall_closed", webmailAutoWhoOwner, true},
	} {
		if tc.set {
			answers["mail.celikhost.com"] = tc.answer
		} else {
			delete(answers, "mail.celikhost.com")
		}
		webmailAddressFirewallStatus = func(*Panel) (FirewallStatusResp, error) {
			return FirewallStatusResp{Enabled: true, EngineAvailable: true, TCPPorts: tc.ports}, nil
		}
		wait, record := world.pass()
		if record.State != webmailAutoWaiting || record.Reason != tc.reason || record.Who != tc.who || wait <= 0 || wait > webmailAutoLookupSlow {
			t.Fatalf("%s: %v %+v", tc.name, wait, record)
		}
		if tc.reason == "record_needed" && (len(record.Records) != 2 || record.Records[0].Text != "mail.celikhost.com. 3600 IN A 203.0.113.10") {
			t.Fatalf("%s: the record to add: %+v", tc.name, record.Records)
		}
		problems := world.panel.webmailAutoProblems(ctx)
		if tc.problem != (len(problems) == 1) || (tc.problem && (problems[0].Reason != tc.reason || problems[0].Subject != "mail.celikhost.com")) {
			t.Fatalf("%s: problems %+v", tc.name, problems)
		}
		if world.operations() != 0 {
			t.Fatalf("%s: an enable started before the name reached this server", tc.name)
		}
	}
	// The look-ups slow down while nothing changes, within their bound.
	first, _ := world.pass()
	world.pass()
	world.pass()
	later, _ := world.pass()
	if !(later > first) || later > webmailAutoLookupWaits[len(webmailAutoLookupWaits)-1] {
		t.Fatalf("look-up pace: %v then %v", first, later)
	}
	// The name resolves and the ports open: it completes by itself.
	webmailAddressFirewallStatus = func(*Panel) (FirewallStatusResp, error) {
		return FirewallStatusResp{Enabled: true, EngineAvailable: true, TCPPorts: []int{80, 443}}, nil
	}
	world.pass()
	if _, ok := world.panel.webmailAddress(ctx); !ok || world.enableCount() != 1 {
		t.Fatalf("not completed: %d", world.enableCount())
	}
	if problems := world.panel.webmailAutoProblems(ctx); len(problems) != 0 {
		t.Fatalf("a problem after the address: %+v", problems)
	}
}

func seedWebmailAutoZone(t *testing.T, panel *Panel) {
	t.Helper()
	if _, err := panel.db.GetDB().Exec(`INSERT INTO pdns_domains (name, type) VALUES ('celikhost.com', 'NATIVE')`); err != nil {
		t.Fatal(err)
	}
	if _, err := panel.db.GetDB().Exec(`INSERT INTO panel_settings (key, value) VALUES ('server_setup_infrastructure_zone:celikhost.com', '{"zone":"celikhost.com","zone_id":1}')`); err != nil {
		t.Fatal(err)
	}
}

func TestWebmailAutoAddsTheRecordToAZoneServedHereOnce(t *testing.T) {
	answers := webmailAddressTestResolver{}
	world := newWebmailAutoTestWorld(t, answers, FirewallStatusResp{})
	seedWebmailAutoZone(t, world.panel)
	audited := observeServiceOperationAudits(world.panel)
	_, record := world.pass()
	if record.Reason != "dns_spreading" || record.Who != webmailAutoWhoNobody || record.Zone != "celikhost.com" || record.RecordAddedAt == "" {
		t.Fatalf("after the add: %+v", record)
	}
	// Review A4: every record the panel added has its own audit row.
	waitForServiceOperationAudit(t, audited, "webmail.address.dns_record.added:mail.celikhost.com")
	waitForServiceOperationAudit(t, audited, "webmail.address.dns_record.added:mail.celikhost.com")
	if len(world.added) != 2 || world.added[0].Name != "mail" || world.added[0].Type != "A" || world.added[0].Content != "203.0.113.10" || world.added[1].Type != "AAAA" {
		t.Fatalf("records added: %+v", world.added)
	}
	if problems := world.panel.webmailAutoProblems(context.Background()); len(problems) != 0 {
		t.Fatalf("waiting for DNS is no problem: %+v", problems)
	}
	// It is never added twice; after a long wait the owner is told.
	world.advance(30 * time.Minute)
	world.pass()
	world.advance(2 * time.Hour)
	_, record = world.pass()
	if len(world.added) != 2 || record.Reason != "zone_not_seen" || record.Who != webmailAutoWhoOwner {
		t.Fatalf("later: %+v %d", record, len(world.added))
	}
	// Public DNS shows it now: the address is given.
	answers["mail.celikhost.com"] = []string{"203.0.113.10", "2001:db8::10"}
	world.pass()
	if _, ok := world.panel.webmailAddress(context.Background()); !ok {
		t.Fatal("not completed after DNS showed the record")
	}
}

func TestWebmailAutoAddsNothingBesideARecordTheZoneHolds(t *testing.T) {
	world := newWebmailAutoTestWorld(t, webmailAddressTestResolver{}, FirewallStatusResp{})
	seedWebmailAutoZone(t, world.panel)
	if _, err := world.panel.db.GetDB().Exec(`INSERT INTO pdns_records (domain_id, name, type, content, ttl) VALUES (1, 'mail.celikhost.com', 'CNAME', 'elsewhere.example.net', 300)`); err != nil {
		t.Fatal(err)
	}
	_, record := world.pass()
	if record.Reason != "zone_has_record" || record.Who != webmailAutoWhoOwner || len(world.added) != 0 {
		t.Fatalf("held: %+v %+v", record, world.added)
	}
	// The zone editor's refusal that does not pass by itself stops the
	// automatic way with its words (a temporary one waits: the next test).
	if _, err := world.panel.db.GetDB().Exec(`DELETE FROM pdns_records`); err != nil {
		t.Fatal(err)
	}
	world.addCode = http.StatusBadRequest
	wait, record := world.pass()
	if record.State != webmailAutoStopped || record.Reason != "record_refused" || !strings.Contains(record.Detail, "CNAME") || wait != webmailAutoIdleWait || len(world.added) != 1 {
		t.Fatalf("refused: %+v %d", record, len(world.added))
	}
	world.addCode = http.StatusOK
	world.pass()
	if len(world.added) != 1 {
		t.Fatal("a stopped record was sent again")
	}
}

func TestWebmailAutoRecordGoesThroughTheZoneEditorsOwnGate(t *testing.T) {
	p := newDNSPanelForTest(t)
	d := seedSetupInfrastructureZone(t, p)
	zone := &webmailAddressZone{Name: d.InfrastructureDNS.Zone, RecordsURL: infrastructureDNSZonesPath + "/" + d.InfrastructureDNS.Zone + "/records"}
	status, words := p.addWebmailRecordThroughZoneEditor(context.Background(), zone, webmailAddressDNSRecord{Type: "A", Name: "webmail", Content: "203.0.113.10", TTL: 3600})
	// This fixture has no DNS engine: the zone editor's own publisher gate
	// refuses, exactly as it refuses the card's "Add to the zone".
	if status < 400 || words == "" {
		t.Fatalf("gate: %d %q", status, words)
	}
	var count int
	p.db.GetDB().QueryRow(`SELECT COUNT(*) FROM pdns_records WHERE name = ?`, "webmail."+d.InfrastructureDNS.Zone).Scan(&count)
	if count != 0 {
		t.Fatal("the record was written past the gate")
	}
	if status, _ := p.addWebmailRecordThroughZoneEditor(context.Background(), &webmailAddressZone{Name: "x.test", RecordsURL: "/elsewhere"}, webmailAddressDNSRecord{}); status != http.StatusBadRequest {
		t.Fatalf("an unknown editor: %d", status)
	}
}

func TestWebmailAutoAsksTheAuthorityAFewTimesADayAtMost(t *testing.T) {
	world := newWebmailAutoTestWorld(t, webmailAddressTestResolver{"mail.celikhost.com": {"203.0.113.10"}}, FirewallStatusResp{})
	world.answer = func(request transport.WebmailAddressEnableRequest) transport.WebmailAddressResponse {
		return transport.WebmailAddressResponse{Host: request.Host, RolledBack: true, ErrorCode: "CERTIFICATE_FAILED", Error: "certbot could not obtain a certificate for mail.celikhost.com"}
	}
	ctx := context.Background()
	world.pass()
	_, record := world.pass()
	if world.enableCount() != 1 || record.Reason != "certificate_refused" || record.Who != webmailAutoWhoNobody || record.Refusals != 1 {
		t.Fatalf("first refusal: %+v", record)
	}
	// Reading (the card, the row, Problems now) and passes before the pause
	// end start nothing.
	for range 5 {
		world.panel.webmailAutoViewFor(ctx)
		world.panel.webmailAutoSummary(ctx)
		world.panel.webmailAutoProblems(ctx)
		recorder := httptest.NewRecorder()
		world.panel.handleWebmailAddress(recorder, serviceStateAtomicRequest(http.MethodGet, webmailAddressPath, "", world.userID))
		var body struct {
			Auto webmailAutoView `json:"auto"`
		}
		if recorder.Code != http.StatusOK || json.Unmarshal(recorder.Body.Bytes(), &body) != nil || body.Auto.Reason != "certificate_refused" || body.Auto.NextAt == "" {
			t.Fatalf("GET: %d %s", recorder.Code, recorder.Body.String())
		}
		world.advance(time.Minute)
		world.pass()
	}
	if world.enableCount() != 1 {
		t.Fatalf("asked again within the pause: %d", world.enableCount())
	}
	world.advance(30 * time.Minute)
	world.pass()
	_, record = world.pass()
	if world.enableCount() != 2 || record.Who != webmailAutoWhoOwner || record.Refusals != 2 {
		t.Fatalf("second refusal: %d %+v", world.enableCount(), record)
	}
	if problems := world.panel.webmailAutoProblems(ctx); len(problems) != 1 || problems[0].Reason != "certificate_refused" {
		t.Fatalf("the owner's part: %+v", problems)
	}
	world.advance(2 * time.Hour)
	world.pass()
	world.pass()
	if world.enableCount() != 3 {
		t.Fatalf("third: %d", world.enableCount())
	}
	// The day's bound: nothing more until the next day.
	for range 20 {
		world.advance(30 * time.Minute)
		world.pass()
		if world.now.Day() != 20 {
			break
		}
	}
	if world.enableCount() != 3 {
		t.Fatalf("more than %d requests a day: %d", webmailAutoRequestsPerDay, world.enableCount())
	}
	world.advance(24 * time.Hour)
	world.pass()
	if world.enableCount() != 4 {
		t.Fatalf("the next day: %d", world.enableCount())
	}
}

func TestWebmailAutoStopsOnARefusalThatDoesNotPassByItself(t *testing.T) {
	world := newWebmailAutoTestWorld(t, webmailAddressTestResolver{"mail.celikhost.com": {"203.0.113.10"}}, FirewallStatusResp{})
	world.answer = func(request transport.WebmailAddressEnableRequest) transport.WebmailAddressResponse {
		return transport.WebmailAddressResponse{Host: request.Host, ErrorCode: "CONFIG_OWNER_EDITED", Error: "/etc/nginx/conf.d/celikpanel-webmail-mail.celikhost.com.conf was changed outside CelikPanel, so it is left as it is"}
	}
	world.pass()
	wait, record := world.pass()
	// The code is kept apart from the server's words (review B S4): the
	// screens word the code; no code reaches the person.
	if record.State != webmailAutoStopped || record.Who != webmailAutoWhoOwner || record.Code != "CONFIG_OWNER_EDITED" || strings.Contains(record.Detail, "CONFIG_OWNER_EDITED") || !strings.Contains(record.Detail, "was changed outside CelikPanel") || wait != webmailAutoIdleWait {
		t.Fatalf("stopped: %v %+v", wait, record)
	}
	for range 3 {
		world.advance(24 * time.Hour)
		world.pass()
	}
	if world.enableCount() != 1 {
		t.Fatalf("a kept file was tried again: %d", world.enableCount())
	}
	// A new install of webmail looks again.
	world.answer = func(request transport.WebmailAddressEnableRequest) transport.WebmailAddressResponse {
		return transport.WebmailAddressResponse{Enabled: true, Proved: true, Host: request.Host}
	}
	world.panel.pokeWebmailAddressAutoAfterInstall()
	world.pass()
	if _, ok := world.panel.webmailAddress(context.Background()); !ok || world.enableCount() != 2 {
		t.Fatalf("after a new install: %d", world.enableCount())
	}
}

func TestWebmailAutoRespectsTheOwnersRemovalAcrossARestart(t *testing.T) {
	world := newWebmailAutoTestWorld(t, webmailAddressTestResolver{"mail.celikhost.com": {"203.0.113.10"}}, FirewallStatusResp{})
	ctx := context.Background()
	world.pass()
	if _, ok := world.panel.webmailAddress(ctx); !ok {
		t.Fatal("no address")
	}
	restoreRemove := removeWebmailAddressThroughAgent
	t.Cleanup(func() { removeWebmailAddressThroughAgent = restoreRemove })
	removeWebmailAddressThroughAgent = func(*Panel, context.Context, transport.WebmailAddressRemoveRequest) (transport.WebmailAddressRemoveResponse, error) {
		return transport.WebmailAddressRemoveResponse{Removed: true}, nil
	}
	recorder := httptest.NewRecorder()
	world.panel.handleWebmailAddressRemove(recorder, serviceStateAtomicRequest(http.MethodPost, webmailAddressRemovePath, `{"host":"mail.celikhost.com","request_id":"`+mustServiceOperationRequestID(t)+`"}`, world.userID))
	waitForServiceOperation(t, world.panel, world.userID, decodeServiceOperationEnvelope(t, recorder).ID, serviceOperationSucceeded)
	world.panel.serviceMutationMu.Lock()
	world.panel.serviceMutationMu.Unlock()

	// A restart: a new panel process on the same database.
	restarted := &Panel{db: world.panel.db, agentClient: world.panel.agentClient, pkgFamilyVal: "apt"}
	for range 3 {
		world.advance(24 * time.Hour)
		restarted.webmailAutoPass(ctx)
	}
	if world.enableCount() != 1 {
		t.Fatalf("the removed address was given again: %d", world.enableCount())
	}
	view := restarted.webmailAutoViewFor(ctx)
	if view.State != webmailAutoRemoved || view.Host != "mail.celikhost.com" {
		t.Fatalf("view: %+v", view)
	}
	if problems := restarted.webmailAutoProblems(ctx); len(problems) != 0 {
		t.Fatalf("the owner's own choice is no problem: %+v", problems)
	}
	// A server whose removal happened before this record existed: the last
	// operation, a removal that succeeded, decides the same.
	if _, err := world.panel.db.GetDB().Exec(`DELETE FROM panel_settings WHERE key = ?`, settingWebmailOwnerChoice); err != nil {
		t.Fatal(err)
	}
	if _, removed := restarted.webmailOwnerRemoved(ctx); !removed {
		t.Fatal("an earlier removal is not respected")
	}
	// His own new address ends the choice; the panel never replaces it.
	if err := restarted.saveWebmailAddress(ctx, "post.celikhost.com"); err != nil {
		t.Fatal(err)
	}
	restarted.clearWebmailOwnerRemoved(ctx)
	if _, removed := restarted.webmailOwnerRemoved(ctx); removed {
		t.Fatal("still removed after an address was set")
	}
	restarted.webmailAutoPass(ctx)
	if address, _ := restarted.webmailAddress(ctx); address.Host != "post.celikhost.com" || world.enableCount() != 1 {
		t.Fatalf("the owner's address was replaced: %+v %d", address, world.enableCount())
	}
}

func TestWebmailAutoCarriesOnFromItsRecordAfterARestart(t *testing.T) {
	world := newWebmailAutoTestWorld(t, webmailAddressTestResolver{"mail.celikhost.com": {"203.0.113.10"}}, FirewallStatusResp{})
	ctx := context.Background()
	// An enable the panel started is still running when the panel restarts.
	op, err := world.panel.createServiceOperationRequestWithState(ctx, serviceOperationKindWebmailAddress, "roundcube", "mail.celikhost.com", mustServiceOperationRequestID(t), serviceOperationActor{}, "queued", `{"replace":"","automatic":true}`)
	if err != nil {
		t.Fatal(err)
	}
	if err := world.panel.saveWebmailAutoRecord(ctx, webmailAutoRecord{State: webmailAutoWorking, Host: "mail.celikhost.com", Source: webmailAutoSourceMail, RequestID: op.RequestID, Day: "2026-12-20", Requests: 1}); err != nil {
		t.Fatal(err)
	}
	restarted := &Panel{db: world.panel.db, agentClient: world.panel.agentClient, pkgFamilyVal: "apt"}
	if wait := restarted.webmailAutoPass(ctx); wait != webmailAutoWorkingWait || world.enableCount() != 0 {
		t.Fatalf("a running enable was doubled: %v %d", wait, world.enableCount())
	}
	// The recovery settled it as interrupted (the server's state did not
	// prove): said as interrupted, nobody acts, read again later; it did not
	// reach the certificate authority, so it is not counted against the day.
	if _, err := world.panel.db.GetDB().Exec(`UPDATE service_operations SET status = ?, result_json = ?, error_code = 'webmail_address_interrupted', finished_at = ? WHERE id = ?`,
		serviceOperationFailed, `{"success":false,"outcome":"interrupted"}`, "2026-12-20T01:00:00Z", op.ID); err != nil {
		t.Fatal(err)
	}
	restarted.webmailAutoPass(ctx)
	record := restarted.readWebmailAutoRecord(ctx)
	if record.Reason != "interrupted" || record.Who != webmailAutoWhoNobody || record.RequestID != "" || world.enableCount() != 0 || record.Requests != 0 || record.Unknowns != 1 {
		t.Fatalf("after the recovery: %+v %d", record, world.enableCount())
	}
	world.advance(15 * time.Minute)
	restarted.webmailAutoPass(ctx)
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if _, ok := restarted.webmailAddress(ctx); ok {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if _, ok := restarted.webmailAddress(ctx); !ok || world.enableCount() != 1 {
		t.Fatalf("not carried on: %d", world.enableCount())
	}
}

func TestWebmailAutoDoesNothingWithoutLicenceOrWebmail(t *testing.T) {
	world := newWebmailAutoTestWorld(t, webmailAddressTestResolver{"mail.celikhost.com": {"203.0.113.10"}}, FirewallStatusResp{})
	world.licensed = false
	world.pass()
	if view := world.panel.webmailAutoViewFor(context.Background()); view.State != webmailAutoOff || world.operations() != 0 {
		t.Fatalf("closed licence: %+v", view)
	}
	world.licensed, world.present = true, false
	world.pass()
	if world.operations() != 0 {
		t.Fatal("an address for webmail that is not installed")
	}
	if view := world.panel.webmailAutoViewFor(context.Background()); view.State != webmailAutoOff {
		t.Fatalf("webmail not installed is said as %+v", view)
	}
	if problems := world.panel.webmailAutoProblems(context.Background()); len(problems) != 0 {
		t.Fatalf("problems without webmail: %+v", problems)
	}
}

// D-055: on a server whose web server is Apache, webmail stays refused with
// its reason; nothing is checked, added or enabled, and Problems now does not
// ask the owner for something he cannot finish here.
func TestWebmailAutoAssignsNothingOnApache(t *testing.T) {
	world := newWebmailAutoTestWorld(t, webmailAddressTestResolver{"mail.celikhost.com": {"203.0.113.10"}}, FirewallStatusResp{})
	world.apache = true
	world.pass()
	world.pass()
	view := world.panel.webmailAutoViewFor(context.Background())
	if view.State != webmailAutoNone || view.Reason != "apache" || world.operations() != 0 || len(world.added) != 0 {
		t.Fatalf("Apache: %+v, %d operations, %d records", view, world.operations(), len(world.added))
	}
	if problems := world.panel.webmailAutoProblems(context.Background()); len(problems) != 0 {
		t.Fatalf("problems on Apache: %+v", problems)
	}
	if _, ok := world.panel.webmailAddress(context.Background()); ok {
		t.Fatal("an address was assigned on Apache")
	}
}

func TestARoundcubeInstallAsksForWebmailsAddress(t *testing.T) {
	fixture := newServiceOperationTestFixture(t)
	seedInstalledServices(fixture.agent, "nginx", "php-fpm", "dovecot", "postfix")
	if _, failure := fixture.panel.runServiceInstall(serviceOperationBoundContext(), serviceInstallRequest{ServiceID: "roundcube"}, func(string) error { return nil }); failure != nil {
		t.Fatalf("install: %+v", failure)
	}
	select {
	case <-fixture.panel.webmailAuto.channel():
	default:
		t.Fatal("the install did not ask for webmail's address")
	}
	if !fixture.panel.takeWebmailAutoFresh() {
		t.Fatal("the install's pass is not a fresh look")
	}
}

func TestTheRoundcubeRowReadsTheAutomaticAddress(t *testing.T) {
	panel, _, _, userID := newServiceStateAtomicPanel(t)
	keep := webmailAutoLicensed
	t.Cleanup(func() { webmailAutoLicensed = keep })
	webmailAutoLicensed = func(*Panel, context.Context) bool { return true }
	if err := panel.saveWebmailAutoRecord(context.Background(), webmailAutoRecord{State: webmailAutoWaiting, Host: "mail.celikhost.com", Reason: "dns_spreading", Who: webmailAutoWhoNobody}); err != nil {
		t.Fatal(err)
	}
	keepRead := readRoundcubeUpdateFromAgent
	t.Cleanup(func() { readRoundcubeUpdateFromAgent = keepRead })
	readRoundcubeUpdateFromAgent = func(*Panel, context.Context) (transport.RoundcubeUpdateCheckResponse, error) {
		return transport.RoundcubeUpdateCheckResponse{}, nil
	}
	recorder := httptest.NewRecorder()
	panel.handleRoundcubeUpdate(recorder, serviceStateAtomicRequest(http.MethodGet, "/api/v1/service/roundcube/update", "", userID))
	if !strings.Contains(recorder.Body.String(), `"webmail_address":{"host":"mail.celikhost.com","reason":"dns_spreading","state":"waiting","who":"nobody"}`) {
		t.Fatalf("row: %s", recorder.Body.String())
	}
}

func TestWebmailAutoWaitsForTheOwnerWhileTheWebServerIsStopped(t *testing.T) {
	world := newWebmailAutoTestWorld(t, webmailAddressTestResolver{"mail.celikhost.com": {"203.0.113.10"}}, FirewallStatusResp{})
	world.answer = func(request transport.WebmailAddressEnableRequest) transport.WebmailAddressResponse {
		return transport.WebmailAddressResponse{Host: request.Host, ErrorCode: "NGINX_UNAVAILABLE", Error: "nginx is not active"}
	}
	world.pass()
	wait, record := world.pass()
	if record.State != webmailAutoWaiting || record.Reason != "web_server" || record.Who != webmailAutoWhoOwner || wait != webmailAutoRefusalWaits[0] || record.Refusals != 0 {
		t.Fatalf("stopped web server: %v %+v", wait, record)
	}
	if problems := world.panel.webmailAutoProblems(context.Background()); len(problems) != 1 || problems[0].Reason != "web_server" {
		t.Fatalf("problems: %+v", problems)
	}
	// Nothing again before the pause ends; then once more, and it completes.
	world.advance(10 * time.Minute)
	world.pass()
	if world.enableCount() != 1 {
		t.Fatalf("asked again within the pause: %d", world.enableCount())
	}
	world.answer = func(request transport.WebmailAddressEnableRequest) transport.WebmailAddressResponse {
		return transport.WebmailAddressResponse{Enabled: true, Proved: true, Host: request.Host}
	}
	world.advance(25 * time.Minute)
	world.pass()
	if _, ok := world.panel.webmailAddress(context.Background()); !ok || world.enableCount() != 2 {
		t.Fatalf("not completed after nginx started: %d", world.enableCount())
	}
}
