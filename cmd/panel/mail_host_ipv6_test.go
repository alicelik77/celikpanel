package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/transport"
)

const mailHostIPv6ForTest = "2001:db8::10"

type mailHostIPv6Fixture struct {
	p     *Panel
	agent *strictDNSRPCAgent
	host  string
	ipv4  string
}

// newMailHostIPv6Fixture is a server set up before the setup prepared the
// AAAA record: every condition of the panel's own step holds.
func newMailHostIPv6Fixture(t *testing.T) *mailHostIPv6Fixture {
	t.Helper()
	p := newDNSPanelForTest(t)
	setDNSIdentityForTest(t, p, "standalone")
	d := seedSetupInfrastructureZone(t, p)
	saved := setupMailIPv6
	t.Cleanup(func() { setupMailIPv6 = saved })
	setupMailIPv6 = func() string { return mailHostIPv6ForTest }
	f := &mailHostIPv6Fixture{p: p, host: d.MailHostname, ipv4: d.LocalIP}
	f.agent = &strictDNSRPCAgent{mailHealth: transport.MailHealthResponse{
		ServerIP: d.LocalIP, Myhostname: d.MailHostname, HostnameFQDN: true, MailPortsIPv6: transport.MailPortsIPv6Listen,
		Addresses: []transport.MailSendingAddress{
			{Family: "ipv4", IP: d.LocalIP, Lookup: transport.MailDNSLookupDone, PTR: d.MailHostname, PTRAligned: true, LeadsBack: "yes", HostLookup: transport.MailDNSLookupDone, HostAddresses: []string{d.LocalIP}},
			{Family: "ipv6", IP: mailHostIPv6ForTest, Lookup: transport.MailDNSLookupDone, PTR: d.MailHostname, PTRAligned: true, LeadsBack: "no", HostLookup: transport.MailDNSLookupDone},
		},
	}}
	attachStrictDNSRPCAgent(t, p, f.agent)
	return f
}

func (f *mailHostIPv6Fixture) count(t *testing.T, query string, args ...any) int {
	t.Helper()
	var n int
	if err := f.p.db.GetDB().QueryRow(query, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func (f *mailHostIPv6Fixture) aaaa(t *testing.T) int {
	return f.count(t, `SELECT COUNT(*) FROM pdns_records WHERE type='AAAA'`)
}

func (f *mailHostIPv6Fixture) published(t *testing.T) int {
	f.agent.mu.Lock()
	defer f.agent.mu.Unlock()
	return len(f.agent.syncCalls) + len(f.agent.syncV3Requests)
}

func (f *mailHostIPv6Fixture) exec(t *testing.T, query string, args ...any) {
	t.Helper()
	if _, err := f.p.db.GetDB().Exec(query, args...); err != nil {
		t.Fatal(err)
	}
}

func TestThePanelAddsTheMissingAAAAOnce(t *testing.T) {
	f := newMailHostIPv6Fixture(t)
	outcome := f.p.addMailHostIPv6(context.Background())
	if !strings.Contains(outcome, "is published") || f.aaaa(t) != 1 ||
		f.count(t, `SELECT COUNT(*) FROM pdns_records WHERE name=? AND type='AAAA' AND content=?`, f.host, mailHostIPv6ForTest) != 1 {
		t.Fatalf("%s; %d records", outcome, f.aaaa(t))
	}
	if n := f.count(t, `SELECT COUNT(*) FROM audit_logs WHERE action='dns.infrastructure.record_add'`); n != 1 {
		t.Fatalf("audit lines = %d", n)
	}
	var report mailHealthReport
	if err := f.p.mailAddressReport(context.Background(), &report, f.agent.mailHealth, "", ""); err != nil {
		t.Fatal(err)
	}
	if report.HostAdded == nil || report.HostAdded.Content != mailHostIPv6ForTest || report.HostRecords[0].State != mailHostRecordPending {
		t.Fatalf("the card = %+v %+v", report.HostAdded, report.HostRecords)
	}

	// The next start does nothing.
	published := f.published(t)
	if outcome := f.p.addMailHostIPv6(context.Background()); outcome != "" || f.aaaa(t) != 1 || f.published(t) != published {
		t.Fatalf("second start: %q", outcome)
	}

	// The owner changes it, then removes it: neither is undone.
	f.exec(t, `UPDATE pdns_records SET content='2001:db8::77' WHERE type='AAAA'`)
	f.p.addMailHostIPv6(context.Background())
	if f.count(t, `SELECT COUNT(*) FROM pdns_records WHERE type='AAAA' AND content='2001:db8::77'`) != 1 || f.aaaa(t) != 1 {
		t.Fatal("the owner's change was undone")
	}
	f.exec(t, `DELETE FROM pdns_records WHERE type='AAAA'`)
	f.p.addMailHostIPv6(context.Background())
	if f.aaaa(t) != 0 {
		t.Fatal("the removed record was put back")
	}
	if added, err := f.p.mailHostAddressAddedByPanel(context.Background(), f.host); err != nil || added != nil {
		t.Fatalf("the card still says it was added: %+v %v", added, err)
	}
}

func TestThePanelAddsNoAAAAUnlessEveryConditionHolds(t *testing.T) {
	v6 := func(f *mailHostIPv6Fixture) *transport.MailSendingAddress { return &f.agent.mailHealth.Addresses[1] }
	for _, tc := range []struct {
		name   string
		change func(*testing.T, *mailHostIPv6Fixture)
	}{
		{"the zone is not the setup's", func(t *testing.T, f *mailHostIPv6Fixture) {
			f.exec(t, `DELETE FROM panel_settings WHERE key LIKE ?`, serverSetupInfrastructureDNSOwnerPrefix+"%")
		}},
		{"DNS is not on this server", func(t *testing.T, f *mailHostIPv6Fixture) {
			f.exec(t, `UPDATE server_setup_state SET draft_json=json_set(draft_json,'$.dns_mode','external') WHERE id=1`)
		}},
		{"the setup is not finished", func(t *testing.T, f *mailHostIPv6Fixture) {
			f.exec(t, `UPDATE server_setup_state SET status='draft' WHERE id=1`)
		}},
		{"the DNS server is not ready to publish", func(_ *testing.T, f *mailHostIPv6Fixture) {
			f.agent.publisher = transport.DNSEngineBIND
		}},
		{"the name is not in the zone", func(_ *testing.T, f *mailHostIPv6Fixture) {
			f.agent.mailHealth.Myhostname = "mail.other.test"
		}},
		{"no A record", func(t *testing.T, f *mailHostIPv6Fixture) {
			f.exec(t, `DELETE FROM pdns_records WHERE name=? AND type='A'`, f.host)
		}},
		{"another A record", func(t *testing.T, f *mailHostIPv6Fixture) {
			f.exec(t, `UPDATE pdns_records SET content='198.51.100.99' WHERE name=? AND type='A'`, f.host)
		}},
		{"a second A record", func(t *testing.T, f *mailHostIPv6Fixture) {
			f.exec(t, `INSERT INTO pdns_records(domain_id,name,type,content,ttl) SELECT domain_id,name,'A','198.51.100.99',300 FROM pdns_records WHERE name=? AND type='A'`, f.host)
		}},
		{"a CNAME", func(t *testing.T, f *mailHostIPv6Fixture) {
			f.exec(t, `UPDATE pdns_records SET type='CNAME', content='www.example.test' WHERE name=? AND type='A'`, f.host)
		}},
		{"mail leaves over IPv4 only", func(_ *testing.T, f *mailHostIPv6Fixture) {
			f.agent.mailHealth.Addresses = f.agent.mailHealth.Addresses[:1]
		}},
		{"an older Agent", func(_ *testing.T, f *mailHostIPv6Fixture) {
			f.agent.mailHealth.Addresses, f.agent.mailHealth.MailPortsIPv6 = nil, ""
		}},
		{"not the server's own address", func(*testing.T, *mailHostIPv6Fixture) {
			setupMailIPv6 = func() string { return "" }
		}},
		{"a private address", func(_ *testing.T, f *mailHostIPv6Fixture) {
			v6(f).IP = "fd00::10"
			setupMailIPv6 = func() string { return "fd00::10" }
		}},
		{"a mail service without IPv6", func(_ *testing.T, f *mailHostIPv6Fixture) {
			f.agent.mailHealth.MailPortsIPv6 = transport.MailPortsIPv6Missing
		}},
		{"the ports are not known", func(_ *testing.T, f *mailHostIPv6Fixture) { f.agent.mailHealth.MailPortsIPv6 = "" }},
		{"public DNS did not answer", func(_ *testing.T, f *mailHostIPv6Fixture) {
			v6(f).HostLookup = transport.MailDNSLookupFailed
		}},
		{"public DNS has another address", func(_ *testing.T, f *mailHostIPv6Fixture) {
			v6(f).HostAddresses = []string{"2001:db8::99"}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newMailHostIPv6Fixture(t)
			tc.change(t, f)
			outcome := f.p.addMailHostIPv6(context.Background())
			if f.aaaa(t) != 0 || f.published(t) != 0 || f.count(t, `SELECT COUNT(*) FROM panel_settings WHERE key LIKE ?`, mailHostAddressNotePrefix+"%") != 0 {
				t.Fatalf("something was done: %q", outcome)
			}
		})
	}
}

// A record the owner made is the owner's from then on, also when it goes.
func TestAnAAAAThatIsThereIsNeverReplaced(t *testing.T) {
	f := newMailHostIPv6Fixture(t)
	f.exec(t, `INSERT INTO pdns_records(domain_id,name,type,content,ttl) SELECT domain_id,name,'AAAA','2001:db8::99',300 FROM pdns_records WHERE name=? AND type='A'`, f.host)
	f.p.addMailHostIPv6(context.Background())
	if f.aaaa(t) != 1 || f.published(t) != 0 {
		t.Fatal("the owner's record was touched")
	}
	f.exec(t, `DELETE FROM pdns_records WHERE type='AAAA'`)
	f.p.addMailHostIPv6(context.Background())
	if f.aaaa(t) != 0 {
		t.Fatal("a record was put where the owner removed one")
	}
}

func TestACutOffRunIsPublishedAndNeverDoubled(t *testing.T) {
	f := newMailHostIPv6Fixture(t)
	// Saved, and the panel stopped before publishing.
	note := mailHostAddressNote{Zone: "example.test", Name: f.host, Content: mailHostIPv6ForTest, By: mailHostAddressByPanel}
	if err := f.p.saveMailHostAddress(context.Background(), note, f.ipv4); err != nil {
		t.Fatal(err)
	}
	f.agent.mu.Lock()
	f.agent.failZone = "example.test"
	f.agent.mu.Unlock()
	if outcome := f.p.addMailHostIPv6(context.Background()); !strings.Contains(outcome, "publication waits") || f.aaaa(t) != 1 {
		t.Fatalf("a failed publication: %q", outcome)
	}
	f.agent.mu.Lock()
	f.agent.failZone = ""
	f.agent.mu.Unlock()
	if outcome := f.p.addMailHostIPv6(context.Background()); !strings.Contains(outcome, "is published") || f.aaaa(t) != 1 {
		t.Fatalf("the next start: %q", outcome)
	}
	published := f.published(t)
	if outcome := f.p.addMailHostIPv6(context.Background()); outcome != "" || f.published(t) != published || f.aaaa(t) != 1 {
		t.Fatalf("the start after it: %q", outcome)
	}
}

func TestTheSetupsEndReadsTheSendingAddresses(t *testing.T) {
	f := newMailHostIPv6Fixture(t)
	read := func(role string) (int, map[string]any) {
		r := httptest.NewRequest(http.MethodGet, serverSetupPath+"/mail-addresses", nil)
		r = r.WithContext(context.WithValue(r.Context(), callerKey, &Caller{ID: 1, Role: role, AccountType: core.AccountTypeAccount}))
		w := httptest.NewRecorder()
		f.p.handleServerSetupMailAddresses(w, r)
		answer := map[string]any{}
		_ = json.Unmarshal(w.Body.Bytes(), &answer)
		return w.Code, answer
	}
	if code, _ := read(roleCustomer); code != http.StatusForbidden {
		t.Fatalf("customer = %d", code)
	}
	codes := func() string {
		t.Helper()
		code, answer := read(roleAdmin)
		if code != http.StatusOK || answer["expected_ptr"] != f.host {
			t.Fatalf("%d %v", code, answer)
		}
		var out []string
		for _, a := range answer["addresses"].([]any) {
			out = append(out, a.(map[string]any)["code"].(string))
		}
		return strings.Join(out, " ")
	}
	set := func(change func(v6 *transport.MailSendingAddress)) {
		f.agent.mu.Lock()
		defer f.agent.mu.Unlock()
		change(&f.agent.mailHealth.Addresses[1])
	}
	set(func(v6 *transport.MailSendingAddress) {
		v6.LeadsBack, v6.HostAddresses = "yes", []string{mailHostIPv6ForTest}
	})
	if got := codes(); got != "ok ok" {
		t.Fatalf("both right = %s", got)
	}
	set(func(v6 *transport.MailSendingAddress) {
		v6.PTR, v6.PTRAligned, v6.LeadsBack = "old.example.test", false, "no"
	})
	if got := codes(); got != "ok wrong_name" {
		t.Fatalf("one wrong = %s", got)
	}
	set(func(v6 *transport.MailSendingAddress) {
		*v6 = transport.MailSendingAddress{Family: "ipv6", IP: mailHostIPv6ForTest, Lookup: transport.MailDNSLookupFailed, HostLookup: transport.MailDNSLookupFailed}
	})
	if got := codes(); got != "ok unknown" {
		t.Fatalf("not known = %s", got)
	}
}
