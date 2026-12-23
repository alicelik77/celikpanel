package main

import (
	"context"
	"encoding/json"
	"testing"
)

// 23 Dec 2026: the first setup prepares the AAAA record beside the A record
// for the panel's and the mail server's name. Older drafts plan as before, and
// an owner's address there is kept.
func TestServerSetupPreparesTheIPv6AddressOfItsNames(t *testing.T) {
	p := newDNSPanelForTest(t)
	d := infrastructureDNSTestDraft()
	d.Purpose, d.MailHostname = "web_mail", "mail.frankfurt.example.test"
	plain, err := p.buildServerSetupInfrastructureDNSPlan(context.Background(), d)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range plain.Records {
		if r.Type == "AAAA" {
			t.Fatalf("an AAAA record without an IPv6 address: %+v", r)
		}
	}
	if raw, _ := json.Marshal(d); containsJSONKey(raw, "local_ipv6") {
		t.Fatal("an older draft gained local_ipv6")
	}

	d.LocalIPv6 = "2001:db8::10"
	plan, err := p.buildServerSetupInfrastructureDNSPlan(context.Background(), d)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, r := range plan.Records {
		if r.Type == "AAAA" {
			got[r.Name] = r.Content + " " + r.Action
		}
	}
	if len(got) != 2 || got[d.PanelDomain] != "2001:db8::10 add" || got[d.MailHostname] != "2001:db8::10 add" || len(plan.Records) != len(plain.Records)+2 {
		t.Fatalf("AAAA records = %v (%d records, %d before)", got, len(plan.Records), len(plain.Records))
	}

	base := []serverSetupInfrastructureDNSStoredRecord{
		{ID: 1, Name: "example.test", Type: "SOA", Content: "ns1.example.test hostmaster.example.test 2026122301 3600 600 604800 300", TTL: 3600},
		{ID: 2, Name: "example.test", Type: "NS", Content: "ns1.example.test", TTL: 3600},
		{ID: 3, Name: "example.test", Type: "NS", Content: "ns2.example.test", TTL: 3600},
	}
	for content, want := range map[string]string{"2001:db8::10": "keep", "2001:DB8:0::10": "keep", "2001:db8::99": ""} {
		snapshot := serverSetupInfrastructureDNSSnapshot{Zone: "example.test", ZoneID: 7, ZoneType: "MASTER",
			Records: append(append([]serverSetupInfrastructureDNSStoredRecord(nil), base...), serverSetupInfrastructureDNSStoredRecord{ID: 9, Name: d.MailHostname, Type: "AAAA", Content: content, TTL: 600})}
		plan, err := buildServerSetupInfrastructureDNSAgainstSnapshot(d, snapshot)
		if err != nil {
			t.Fatal(err)
		}
		action := ""
		for _, r := range plan.Records {
			if r.Name == d.MailHostname && r.Type == "AAAA" {
				action = r.Action
			}
		}
		if action != want {
			t.Fatalf("%s: action %q, want %q", content, action, want)
		}
	}
}

func TestServerSetupDraftIPv6IsTheServersOnFirstSetupOnly(t *testing.T) {
	saved := setupMailIPv6
	t.Cleanup(func() { setupMailIPv6 = saved })
	setupMailIPv6 = func() string { return "2001:db8::10" }
	if got := serverSetupDraftIPv6("", `{"local_ipv6":"2001:db8::66"}`); got != "2001:db8::10" {
		t.Fatalf("first setup: %q", got)
	}
	if got := serverSetupDraftIPv6("2026-12-01T10:00:00Z", `{}`); got != "" {
		t.Fatalf("extension of an older install: %q", got)
	}
	if got := serverSetupDraftIPv6("2026-12-24T10:00:00Z", `{"local_ipv6":"2001:db8::66"}`); got != "2001:db8::66" {
		t.Fatalf("extension keeps the stored address: %q", got)
	}
	setupMailIPv6 = func() string { return "fd00::1" }
	if got := serverSetupDraftIPv6("", `{}`); got != "" {
		t.Fatalf("a private address: %q", got)
	}
}
