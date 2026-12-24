package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/dnswire"
	"github.com/alicelik/celikpanel/internal/transport"
)

const (
	healthMailHost = "mail.example.test"
	healthMailIPv4 = "192.0.2.15"
	healthMailIPv6 = "2001:db8::15"
)

func (a *strictDNSRPCAgent) MailHealth(_ *transport.Empty, resp *transport.MailHealthResponse) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	*resp = a.mailHealth
	return nil
}

// mailAnswer is the Agent's answer when both addresses are right.
func mailAnswer(change func(v4, v6 *transport.MailSendingAddress)) transport.MailHealthResponse {
	right := func(family, ip string) transport.MailSendingAddress {
		return transport.MailSendingAddress{Family: family, IP: ip, Lookup: transport.MailDNSLookupDone, PTR: healthMailHost, PTRAligned: true,
			LeadsBack: transport.MailNameLeadsBack, HostLookup: transport.MailDNSLookupDone, HostAddresses: []string{ip}}
	}
	v4, v6 := right(transport.MailFamilyIPv4, healthMailIPv4), right(transport.MailFamilyIPv6, healthMailIPv6)
	if change != nil {
		change(&v4, &v6)
	}
	return transport.MailHealthResponse{ServerIP: healthMailIPv4, Myhostname: healthMailHost, HostnameFQDN: true, PTR: healthMailHost, PTRAligned: true, FCrDNS: true,
		TLSEnabled: true, OutboundPort25: "open", ReverseDNSLookup: transport.MailDNSLookupDone, Addresses: []transport.MailSendingAddress{v4, v6}}
}

func noAAAA(_, v6 *transport.MailSendingAddress) {
	v6.LeadsBack, v6.HostAddresses = transport.MailNameLeadsElsewhere, nil
}

// noPublicDNS replaces the public resolvers of the SPF check.
func noPublicDNS(t *testing.T, lookup setupProviderRecordLookup) {
	t.Helper()
	previous := setupProviderRecordResolvers
	setupProviderRecordResolvers = func() []setupProviderRecordLookup { return []setupProviderRecordLookup{lookup} }
	t.Cleanup(func() { setupProviderRecordResolvers = previous })
}

func notFound(context.Context, string, uint16) ([]string, error) {
	return nil, &net.DNSError{IsNotFound: true}
}

func TestMailHealthGivesEveryAddressItsOwnVerdict(t *testing.T) {
	p := newDNSPanelForTest(t)
	noPublicDNS(t, notFound)
	for _, tc := range []struct {
		name         string
		mh           transport.MailHealthResponse
		codes        string
		statuses     string
		record       string
		recordStatus string
	}{
		{"both right", mailAnswer(nil), "ok ok", "ok ok", "", ""},
		{"only IPv6 wrong: no reverse name", mailAnswer(func(_, v6 *transport.MailSendingAddress) { v6.PTR, v6.PTRAligned, v6.LeadsBack = "", false, "" }), "ok missing", "ok fail", "", ""},
		{"reverse name that no longer exists", mailAnswer(func(v4, v6 *transport.MailSendingAddress) {
			for _, a := range []*transport.MailSendingAddress{v4, v6} {
				a.PTR, a.PTRAligned, a.LeadsBack = "old.example.test", false, transport.MailNameLeadsElsewhere
			}
		}), "wrong_name wrong_name", "fail fail", "", ""},
		{"another name that leads back", mailAnswer(func(_, v6 *transport.MailSendingAddress) { v6.PTR, v6.PTRAligned = "vps.example.test", false }), "ok other_name", "ok warn", "", ""},
		{"no AAAA, zone elsewhere", mailAnswer(noAAAA), "ok host_record", "ok fail", "AAAA " + healthMailIPv6, mailHostRecordMissing},
		{"another AAAA", mailAnswer(func(_, v6 *transport.MailSendingAddress) {
			v6.LeadsBack, v6.HostAddresses = transport.MailNameLeadsElsewhere, []string{"2001:db8::99"}
		}), "ok host_record", "ok fail", "AAAA " + healthMailIPv6, mailHostRecordOther},
		{"IPv6 lookup failed", mailAnswer(func(_, v6 *transport.MailSendingAddress) {
			*v6 = transport.MailSendingAddress{Family: "ipv6", IP: healthMailIPv6, Lookup: transport.MailDNSLookupFailed, HostLookup: transport.MailDNSLookupFailed}
		}), "ok unknown", "ok unknown", "", ""},
		{"behind a private IPv4 address", mailAnswer(func(v4, _ *transport.MailSendingAddress) {
			*v4 = transport.MailSendingAddress{Family: "ipv4", IP: "10.0.0.5", Lookup: transport.MailDNSLookupDone, HostLookup: transport.MailDNSLookupDone, HostAddresses: []string{healthMailIPv4}}
		}), "not_public ok", "unknown ok", "", ""},
		{"no IPv6, or IPv4 only", func() transport.MailHealthResponse { mh := mailAnswer(nil); mh.Addresses = mh.Addresses[:1]; return mh }(), "ok", "ok", "", ""},
		{"older Agent", func() transport.MailHealthResponse { mh := mailAnswer(nil); mh.Addresses = nil; return mh }(), "", "", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var report mailHealthReport
			if err := p.mailAddressReport(context.Background(), &report, tc.mh); err != nil {
				t.Fatal(err)
			}
			var codes, statuses []string
			for _, a := range report.Addresses {
				codes, statuses = append(codes, a.Code), append(statuses, mailAddressStatus(a.Code))
			}
			if strings.Join(codes, " ") != tc.codes || strings.Join(statuses, " ") != tc.statuses {
				t.Fatalf("codes %v statuses %v", codes, statuses)
			}
			if tc.record == "" {
				if len(report.HostRecords) != 0 {
					t.Fatalf("records = %+v", report.HostRecords)
				}
				return
			}
			if len(report.HostRecords) != 1 || report.HostRecords[0].Type+" "+report.HostRecords[0].Content != tc.record || report.HostRecords[0].State != tc.recordStatus || report.HostRecords[0].CanAdd {
				t.Fatalf("records = %+v", report.HostRecords)
			}
		})
	}
}

// The whole report: an older Agent keeps the one line it had, and a lookup
// that failed is unknown there too.
func TestMailHealthReportLinesPerAddress(t *testing.T) {
	p := newDNSPanelForTest(t)
	noPublicDNS(t, notFound)
	agent := &strictDNSRPCAgent{}
	attachStrictDNSRPCAgent(t, p, agent)
	read := func(mh transport.MailHealthResponse) string {
		t.Helper()
		agent.mu.Lock()
		agent.mailHealth = mh
		agent.mu.Unlock()
		report, err := p.mailHealthReport(context.Background(), 1, "customer.invalid", "none")
		if err != nil {
			t.Fatal(err)
		}
		lines := ""
		for _, c := range report.Checks {
			if strings.HasPrefix(c.ID, "ptr") {
				lines += fmt.Sprintf("%s=%s ", c.ID, c.Status)
			}
		}
		return strings.TrimSpace(lines)
	}
	if got := read(mailAnswer(noAAAA)); got != "ptr=ok ptr6=fail" {
		t.Fatalf("lines = %s", got)
	}
	older := mailAnswer(nil)
	older.Addresses = nil
	if got := read(older); got != "ptr=ok" {
		t.Fatalf("older Agent = %s", got)
	}
	older.PTR, older.ReverseDNSLookup = "", transport.MailDNSLookupFailed
	if got := read(older); got != "ptr=unknown" {
		t.Fatalf("older Agent, lookup failed = %s", got)
	}
}

func TestSPFIsReadForTheIPv6Address(t *testing.T) {
	records := map[string][]string{
		"six.example.test/AAAA":   {healthMailIPv6},
		"customer.test/MX":        {"10 mail.customer.test"},
		"mail.customer.test/AAAA": {healthMailIPv6},
		"viahost.test/MX":         {"10 " + healthMailHost},
		"has.example.test/TXT":    {"token", "v=spf1 ip6:2001:db8::/64 ?all"},
		"hasnot.example.test/TXT": {"v=spf1 -ip6:2001:db8::15 ip4:192.0.2.0/24 ~all"},
		"loop.example.test/TXT":   {"v=spf1 include:loop.example.test -all"},
	}
	types := map[uint16]string{dnswire.TypeAAAA: "AAAA", dnswire.TypeMX: "MX", dnswire.TypeTXT: "TXT"}
	lookup := func(_ context.Context, name string, qtype uint16) ([]string, error) {
		if name == "down.example.test" {
			return nil, errors.New("timeout")
		}
		if got := records[name+"/"+types[qtype]]; got != nil {
			return got, nil
		}
		return nil, &net.DNSError{IsNotFound: true}
	}
	for _, tc := range []struct {
		spf, domain string
		hostHasIt   bool
		want        string
	}{
		{"v=spf1 ip4:192.0.2.15 -all", "customer.test", true, spfNotCovered},
		{"v=spf1 ip4:192.0.2.15", "customer.test", true, spfNotCovered},
		{"v=spf1 a:four.example.test ~all", "customer.test", true, spfNotCovered},
		{"v=spf1 a mx ~all", "customer.test", false, spfCovered},
		{"v=spf1 a:six.example.test -all", "other.test", false, spfCovered},
		{"v=spf1 ip6:2001:db8::/32 -all", "other.test", false, spfCovered},
		{"v=spf1 ip6:2001:db9::1 -all", "other.test", false, spfNotCovered},
		// The missing AAAA has its own button: SPF is not a second step.
		{"v=spf1 a:mail.example.test ~all", "other.test", true, spfCovered},
		{"v=spf1 a:mail.example.test ~all", "other.test", false, spfNotCovered},
		{"v=spf1 mx ~all", "viahost.test", true, spfCovered},
		// Not for this check to say.
		{"v=spf1 include:_spf.example.test ~all", "other.test", false, spfUnknown},
		{"v=spf1 ip4:192.0.2.15 redirect=_spf.example.test", "other.test", false, spfUnknown},
		{"v=spf1 a:down.example.test ~all", "other.test", false, spfUnknown},
		{"v=spf1 a/24//64 -all", "six.example.test", false, spfCovered},
		// What another name publishes is read.
		{"v=spf1 include:has.example.test ~all", "other.test", false, spfCovered},
		{"v=spf1 include:hasnot.example.test ~all", "other.test", false, spfNotCovered},
		{"v=spf1 redirect=has.example.test", "other.test", false, spfCovered},
		{"v=spf1 redirect=hasnot.example.test", "other.test", false, spfNotCovered},
		{"v=spf1 include:has.example.test include:loop.example.test ~all", "other.test", false, spfCovered},
		{"v=spf1 include:loop.example.test ~all", "other.test", false, spfUnknown},
		{"v=spf1 exists:%{i}.example.test ~all", "other.test", false, spfUnknown},
	} {
		walk := &spfWalk{asker: &spfAsker{lookups: []setupProviderRecordLookup{lookup}}, want: net.ParseIP(healthMailIPv6), mailHost: healthMailHost, hostHas: tc.hostHasIt}
		if got := walk.coverage(context.Background(), tc.spf, tc.domain, false); got != tc.want {
			t.Errorf("%q of %s (host %v) = %s, want %s", tc.spf, tc.domain, tc.hostHasIt, got, tc.want)
		}
	}
	if got := completeSPF("v=spf1 ip4:192.0.2.15 -all", "ip6:"+healthMailIPv6); got != "v=spf1 ip4:192.0.2.15 ip6:2001:db8::15 -all" {
		t.Fatalf("suggested = %s", got)
	}
}

func postMailHostAddress(p *Panel, caller *Caller, name, content string) (int, map[string]any) {
	body := fmt.Sprintf(`{"name":%q,"content":%q}`, name, content)
	r := httptest.NewRequest(http.MethodPost, mailHostAddressPath, strings.NewReader(body))
	r = r.WithContext(context.WithValue(r.Context(), callerKey, caller))
	w := httptest.NewRecorder()
	p.handleMailHostAddress(w, r)
	answer := map[string]any{}
	_ = json.Unmarshal(w.Body.Bytes(), &answer)
	return w.Code, answer
}

func TestTheButtonAddsExactlyTheMissingAAAA(t *testing.T) {
	p := newDNSPanelForTest(t)
	setDNSIdentityForTest(t, p, "standalone")
	seedSetupInfrastructureZone(t, p)
	agent := &strictDNSRPCAgent{mailHealth: mailAnswer(noAAAA)}
	attachStrictDNSRPCAgent(t, p, agent)
	admin := &Caller{ID: 1, Role: roleAdmin, AccountType: core.AccountTypeAccount}
	if _, err := p.db.GetDB().Exec(`INSERT OR IGNORE INTO users (id, username, password_hash, email, role) VALUES (1, 'admin', 'x', 'admin@example.test', 'admin')`); err != nil {
		t.Fatal(err)
	}
	records := func() string {
		t.Helper()
		var all string
		if err := p.db.GetDB().QueryRow(`SELECT COALESCE(group_concat(name||' '||type||' '||content, '; '), '') FROM (SELECT * FROM pdns_records WHERE type <> 'SOA' ORDER BY id)`).Scan(&all); err != nil {
			t.Fatal(err)
		}
		return all
	}
	before := records()

	if !isAdminOnlyPath(mailHostAddressPath) {
		t.Fatal("the route is not the administrator's")
	}
	for _, role := range []string{roleReseller, roleCustomer} {
		if code, _ := postMailHostAddress(p, &Caller{ID: 2, Role: role, AccountType: core.AccountTypeAccount}, healthMailHost, healthMailIPv6); code != http.StatusForbidden {
			t.Fatalf("%s = %d", role, code)
		}
	}
	for _, wrong := range [][2]string{{"www.example.test", healthMailIPv6}, {healthMailHost, "2001:db8::99"}} {
		if code, answer := postMailHostAddress(p, admin, wrong[0], wrong[1]); code != http.StatusConflict || answer["code"] != errCodeMailHostAddressChanged {
			t.Fatalf("%v = %d %v", wrong, code, answer)
		}
	}
	if records() != before {
		t.Fatal("a refused request changed the zone")
	}

	var report mailHealthReport
	if err := p.mailAddressReport(context.Background(), &report, agent.mailHealth); err != nil {
		t.Fatal(err)
	}
	if len(report.HostRecords) != 1 || !report.HostRecords[0].CanAdd || report.HostRecords[0].Zone != "example.test" {
		t.Fatalf("the button is not offered: %+v", report.HostRecords)
	}
	if code, answer := postMailHostAddress(p, admin, healthMailHost, healthMailIPv6); code != http.StatusOK || answer["publication"] != dnsPublicationPublished {
		t.Fatalf("add = %d %v", code, answer)
	}
	after := records()
	if after != before+"; "+healthMailHost+" AAAA "+healthMailIPv6 {
		t.Fatalf("records:\n%s\n%s", before, after)
	}
	var audits int
	if err := p.db.GetDB().QueryRow(`SELECT COUNT(*) FROM audit_logs WHERE action = 'dns.infrastructure.record_add'`).Scan(&audits); err != nil || audits != 1 {
		t.Fatalf("audit lines = %d %v", audits, err)
	}

	// A second press is harmless.
	if code, answer := postMailHostAddress(p, admin, healthMailHost, healthMailIPv6); code != http.StatusOK || answer["already"] != true {
		t.Fatalf("second = %d %v", code, answer)
	}
	if records() != after {
		t.Fatal("the second press changed the zone")
	}
	// Public DNS does not have it yet: said as on its way, not as missing.
	report = mailHealthReport{}
	if err := p.mailAddressReport(context.Background(), &report, agent.mailHealth); err != nil {
		t.Fatal(err)
	}
	if report.Addresses[1].Code != mailAddressHostPending || report.HostRecords[0].State != mailHostRecordPending || report.HostRecords[0].CanAdd {
		t.Fatalf("after = %+v %+v", report.Addresses, report.HostRecords)
	}
}

func TestTheButtonLeavesAnotherAAAAAndAForeignZoneAlone(t *testing.T) {
	admin := &Caller{ID: 1, Role: roleAdmin, AccountType: core.AccountTypeAccount}
	count := func(p *Panel) (n int) {
		if err := p.db.GetDB().QueryRow(`SELECT COUNT(*) FROM pdns_records WHERE type = 'AAAA'`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	p := newDNSPanelForTest(t)
	setDNSIdentityForTest(t, p, "standalone")
	seedSetupInfrastructureZone(t, p)
	attachStrictDNSRPCAgent(t, p, &strictDNSRPCAgent{mailHealth: mailAnswer(noAAAA)})
	if _, err := p.db.GetDB().Exec(`INSERT INTO pdns_records(domain_id,name,type,content,ttl) SELECT id,?,'AAAA','2001:db8::99',300 FROM pdns_domains WHERE name='example.test'`, healthMailHost); err != nil {
		t.Fatal(err)
	}
	if code, answer := postMailHostAddress(p, admin, healthMailHost, healthMailIPv6); code != http.StatusConflict || answer["code"] != errCodeMailHostAddressOther {
		t.Fatalf("another AAAA = %d %v", code, answer)
	}
	// Even when the check above it missed the record.
	if err := p.saveMailHostAddress(context.Background(), mailHostAddressNote{Zone: "example.test", Name: healthMailHost, Content: healthMailIPv6}, ""); !errors.Is(err, errMailHostAddressOther) {
		t.Fatalf("under the lock = %v", err)
	}
	if count(p) != 1 {
		t.Fatal("a record was added beside the owner's")
	}

	// A zone that is here but is no website's and not setup's, and no zone.
	q := newDNSPanelForTest(t)
	setDNSIdentityForTest(t, q, "standalone")
	attachStrictDNSRPCAgent(t, q, &strictDNSRPCAgent{mailHealth: mailAnswer(noAAAA)})
	for range 2 {
		if code, answer := postMailHostAddress(q, admin, healthMailHost, healthMailIPv6); code != http.StatusConflict || answer["code"] != errCodeMailHostAddressElsewhere {
			t.Fatalf("foreign zone = %d %v", code, answer)
		}
		if _, err := q.db.GetDB().Exec(`INSERT OR IGNORE INTO pdns_domains(name,type) VALUES('example.test','NATIVE')`); err != nil {
			t.Fatal(err)
		}
	}
	if count(q) != 0 {
		t.Fatal("a record was added to a foreign zone")
	}
}

func TestTheHealthStripNamesTheRefusedAddress(t *testing.T) {
	fixture := newAuthzMatrixFixture(t)
	previous := displayChecksEnabled.Load()
	displayChecksEnabled.Store(true)
	t.Cleanup(func() { displayChecksEnabled.Store(previous) })
	admin := &Caller{ID: authzMatrixAdminID, Role: roleAdmin, AccountType: core.AccountTypeAccount}
	customer := &Caller{ID: authzMatrixCustomerID, Role: roleCustomer, AccountType: core.AccountTypeAccount, CustomerID: authzMatrixCustomerID}
	key := fmt.Sprintf("%d|%s|%s", authzMatrixCustomerDomainID, "customer.matrix.test", setupDNSModeLocal)
	for _, tc := range []struct {
		report      mailHealthReport
		state, code string
	}{
		{mailHealthReport{Addresses: []mailAddressView{{IP: healthMailIPv4, Code: mailAddressOK}, {IP: healthMailIPv6, Code: mailAddressWrongName}}}, "problem", "ptr_refused"},
		{mailHealthReport{Addresses: []mailAddressView{{IP: healthMailIPv6, Code: mailAddressHostRecord}}}, "problem", "host_address_missing"},
		{mailHealthReport{Addresses: []mailAddressView{{IP: healthMailIPv6, Code: mailAddressHostPending}}}, "waiting", "host_address_spreading"},
		{mailHealthReport{SPFIPv6: &mailSPFIPv6View{}, Checks: []healthCheck{{ID: "spf", Status: "warn", Detail: mailSPFNeedsWork}}}, "problem", "spf_ipv6"},
		{mailHealthReport{Addresses: []mailAddressView{{IP: healthMailIPv6, Code: mailAddressUnknown}}}, "ok", "complete"},
	} {
		fixture.panel.displayChecks = displayChecks{}
		if _, _, err := fixture.panel.displayChecks.ready().mailHealth.get(context.Background(), key,
			func(context.Context) (mailHealthReport, error) { return tc.report, nil }); err != nil {
			t.Fatal(err)
		}
		_, body := readDomainHealth(t, fixture, admin, authzMatrixCustomerDomainID)
		mail := body.check("mail")
		if mail == nil || mail.State != tc.state || mail.Code != tc.code {
			t.Fatalf("%s: %+v", tc.code, mail)
		}
		if tc.code == "ptr_refused" {
			if len(mail.Items) != 1 || mail.Items[0] != healthMailIPv6 || mail.Fix == nil || mail.Fix.Kind != "tab" {
				t.Fatalf("admin = %+v", mail)
			}
			_, body = readDomainHealth(t, fixture, customer, authzMatrixCustomerDomainID)
			if mail := body.check("mail"); mail == nil || mail.Fix == nil || mail.Fix.Kind != "contact" {
				t.Fatalf("customer = %+v", mail)
			}
		}
	}
}
