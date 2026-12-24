package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

const cardDKIMKey = "OURKEY"

func (a *strictDNSRPCAgent) GetDKIMStatus(_ *transport.DKIMStatusRequest, resp *transport.DKIMStatusResponse) error {
	resp.HasKey, resp.PublicKeyB64, resp.SigningInstalled, resp.Signed = true, cardDKIMKey, true, true
	return nil
}

// cardFixture is a zone here with the records given ("name|content|disabled").
type cardFixture struct {
	p    *Panel
	zone int
	id   int
}

func newCardFixture(t *testing.T, records ...string) cardFixture {
	t.Helper()
	noPublicDNS(t, notFound)
	p := newDNSPanelForTest(t)
	setDNSIdentityForTest(t, p, "standalone")
	seedStrictDNSZone(t, p, "customer.test")
	attachStrictDNSRPCAgent(t, p, &strictDNSRPCAgent{mailHealth: mailAnswer(nil)})
	f := cardFixture{p: p, id: 1}
	if err := p.db.GetDB().QueryRow(`SELECT id FROM pdns_domains WHERE name = 'customer.test'`).Scan(&f.zone); err != nil {
		t.Fatal(err)
	}
	for _, record := range records {
		fields := strings.Split(record, "|")
		disabled := 0
		if len(fields) > 2 {
			disabled = 1
		}
		if _, err := p.db.GetDB().Exec(`INSERT INTO pdns_records (domain_id, name, type, content, ttl, disabled) VALUES (?, ?, 'TXT', ?, 1200, ?)`, f.zone, fields[0], fields[1], disabled); err != nil {
			t.Fatal(err)
		}
	}
	return f
}

// txt is every TXT record as it is stored, disabled ones marked.
func (f cardFixture) txt(t *testing.T) string {
	t.Helper()
	rows, err := f.p.db.GetDB().Query(`SELECT name, content, COALESCE(disabled, 0) FROM pdns_records WHERE domain_id = ? AND type = 'TXT' ORDER BY id`, f.zone)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var all []string
	for rows.Next() {
		var name, content string
		var disabled int
		if err := rows.Scan(&name, &content, &disabled); err != nil {
			t.Fatal(err)
		}
		line := name + "|" + content
		if disabled != 0 {
			line += "|disabled"
		}
		all = append(all, line)
	}
	return strings.Join(all, "\n")
}

func (f cardFixture) press(t *testing.T, body string) (int, map[string]any) {
	t.Helper()
	w := httptest.NewRecorder()
	f.p.handleMailAuthApply(w, httptest.NewRequest(http.MethodPost, "/api/v1/domains/1/mail/auth/apply", strings.NewReader(body)), "customer.test")
	answer := map[string]any{}
	_ = json.Unmarshal(w.Body.Bytes(), &answer)
	return w.Code, answer
}

func (f cardFixture) card(t *testing.T) map[string]map[string]any {
	t.Helper()
	w := httptest.NewRecorder()
	f.p.handleMailAuthStatus(w, httptest.NewRequest(http.MethodGet, "/api/v1/domains/1/mail/auth", nil), f.id, "customer.test")
	if w.Code != http.StatusOK {
		t.Fatalf("card = %d %s", w.Code, w.Body.String())
	}
	raw := map[string]json.RawMessage{}
	if err := json.Unmarshal(w.Body.Bytes(), &raw); err != nil {
		t.Fatal(err)
	}
	card := map[string]map[string]any{}
	for _, id := range []string{"spf", "dkim", "dmarc"} {
		record := map[string]any{}
		if err := json.Unmarshal(raw[id], &record); err != nil {
			t.Fatal(err)
		}
		card[id] = record
	}
	return card
}

// The button changes the one record it is for. The owner's other TXT records
// at the domain's name, disabled ones too, stay byte for byte.
func TestMailCardButtonKeepsEveryOtherTXTRecord(t *testing.T) {
	others := []string{
		`customer.test|"google-site-verification=abc"`,
		`customer.test|MS=ms123456`,
		`customer.test|"long-token=" "in two parts"`,
		`customer.test|"v=spf1 include:old.example -all"|disabled`,
		`customer.test|"not v=spf1 at all"`,
	}
	for _, tc := range []struct{ name, spf, want string }{
		{"no SPF yet", "", spfRecommended()},
		{"the owner's policy is completed", `"v=spf1 include:_spf.provider.example ip4:198.51.100.7 -all"`, "v=spf1 include:_spf.provider.example ip4:198.51.100.7 ip4:192.0.2.15 ip6:2001:db8::15 -all"},
		{"in segments, another letter case", `"V=SPF1 ip4:198.51.100.7" " ?all"`, "V=SPF1 ip4:198.51.100.7 ip4:192.0.2.15 ip6:2001:db8::15 ?all"},
		{"unquoted", `v=spf1 ip4:192.0.2.15 ~all`, "v=spf1 ip4:192.0.2.15 ip6:2001:db8::15 ~all"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			records := others
			if tc.spf != "" {
				records = append(append([]string{}, others[:2]...), append([]string{"customer.test|" + tc.spf}, others[2:]...)...)
			}
			f := newCardFixture(t, records...)
			// The provider's own record is read, so its answer is certain.
			noPublicDNS(t, func(_ context.Context, name string, qtype uint16) ([]string, error) {
				if name == "_spf.provider.example" && qtype == 16 {
					return []string{"v=spf1 ip4:203.0.113.0/24 ~all"}, nil
				}
				return notFound(context.Background(), name, qtype)
			})
			before := f.txt(t)
			if code, answer := f.press(t, `{"record":"spf"}`); code != http.StatusOK {
				t.Fatalf("press = %d %v", code, answer)
			}
			want := before + "\n" + `customer.test|"` + tc.want + `"`
			if tc.spf != "" {
				want = strings.Replace(before, "customer.test|"+tc.spf, `customer.test|"`+tc.want+`"`, 1)
			}
			if got := f.txt(t); got != want {
				t.Fatalf("records:\n%s\nwant:\n%s", got, want)
			}
			// A second press finds the record right and changes nothing.
			if code, answer := f.press(t, `{"record":"spf"}`); code != http.StatusOK || tc.spf != "" && f.txt(t) != want {
				t.Fatalf("second press = %d %v\n%s", code, answer, f.txt(t))
			}
		})
	}
}

func TestMailCardButtonRefusesWhatItCannotCompleteSafely(t *testing.T) {
	var tooMany strings.Builder
	for i := range 11 {
		fmt.Fprintf(&tooMany, " a:h%d.example", i)
	}
	for _, tc := range []struct {
		name, body, code, problem string
		records                   []string
	}{
		{"two policies", `{"record":"spf"}`, "MAIL_RECORD_REVIEW", "several", []string{`customer.test|"v=spf1 mx -all"`, `customer.test|"v=spf1 a -all"`}},
		{"a redirect", `{"record":"spf"}`, "MAIL_RECORD_REVIEW", "redirect", []string{`customer.test|"v=spf1 ip4:198.51.100.7 redirect=_spf.provider.example"`}},
		{"too many lookups", `{"record":"spf"}`, "MAIL_RECORD_REVIEW", "lookups", []string{`customer.test|"v=spf1` + tooMany.String() + ` ~all"`}},
		{"not SPF grammar", `{"record":"spf"}`, "MAIL_RECORD_REVIEW", "unreadable", []string{`customer.test|"v=spf1 server 192.0.2.1 -all"`}},
		{"a value that cannot be read", `{"record":"spf"}`, "MAIL_RECORD_REVIEW", "unreadable", []string{`customer.test|"v=spf1 mx -all`}},
		{"two DMARC policies", `{"record":"dmarc","dmarc_policy":"reject"}`, "MAIL_RECORD_REVIEW", "several", []string{`_dmarc.customer.test|"v=DMARC1; p=none"`, `_dmarc.customer.test|"v=DMARC1; p=reject"`}},
		{"the owner's DKIM record", `{"record":"dkim"}`, "MAIL_RECORD_OWNERS", "", []string{`celik._domainkey.customer.test|"v=DKIM1; k=rsa; p=THEIRS"`}},
		{"anything else at the DKIM name", `{"record":"dkim"}`, "MAIL_RECORD_OWNERS", "", []string{`celik._domainkey.customer.test|"k=rsa; p=THEIRS"`}},
		{"not the record that was shown", `{"record":"spf","value":"v=spf1 -all"}`, "MAIL_RECORD_CHANGED", "", []string{`customer.test|"v=spf1 ip4:198.51.100.7 -all"`}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newCardFixture(t, tc.records...)
			noPublicDNS(t, func(_ context.Context, name string, qtype uint16) ([]string, error) {
				if name == "_spf.provider.example" && qtype == 16 {
					return []string{"v=spf1 ip4:203.0.113.0/24 ~all"}, nil
				}
				return notFound(context.Background(), name, qtype)
			})
			before := f.txt(t)
			code, answer := f.press(t, tc.body)
			if code != http.StatusConflict || answer["code"] != tc.code {
				t.Fatalf("press = %d %v", code, answer)
			}
			if got := f.txt(t); got != before {
				t.Fatalf("a refused press changed the zone:\n%s", got)
			}
			if tc.problem != "" {
				id := "spf"
				if strings.Contains(tc.body, "dmarc") {
					id = "dmarc"
				}
				if card := f.card(t)[id]; card["problem"] != tc.problem || card["new"] != nil || card["current"] == nil {
					t.Fatalf("card = %v", card)
				}
			}
		})
	}
}

func TestMailCardButtonKeepsTheOwnersDMARCTags(t *testing.T) {
	const owners = `v=DMARC1;p=none; sp=reject; pct=50;  rua=mailto:a@example.test,mailto:b@example.test; ruf=mailto:c@example.test; adkim=s`
	f := newCardFixture(t, `_dmarc.customer.test|"other"`, `_dmarc.customer.test|"`+owners+`"`)
	card := f.card(t)["dmarc"]
	want := strings.Replace(owners, "p=none", "p=quarantine", 1)
	if choices, _ := card["choices"].(map[string]any); choices["quarantine"] != want || card["policy"] != "none" {
		t.Fatalf("card = %v", card)
	}
	if code, answer := f.press(t, `{"record":"dmarc","dmarc_policy":"quarantine"}`); code != http.StatusOK {
		t.Fatalf("press = %d %v", code, answer)
	}
	if got := f.txt(t); got != "_dmarc.customer.test|\"other\"\n_dmarc.customer.test|\""+want+`"` {
		t.Fatalf("records:\n%s", got)
	}
	// No policy named: the one there is stays.
	if code, _ := f.press(t, `{"record":"dmarc"}`); code != http.StatusOK || !strings.Contains(f.txt(t), "p=quarantine") {
		t.Fatalf("no choice changed the policy: %d\n%s", code, f.txt(t))
	}
}

// The card and the mail health line answer the same question the same way,
// and a policy that covers the server is right whatever its wording: the one
// the first setup writes too.
func TestMailCardAndMailHealthAgreeOnSPF(t *testing.T) {
	setup := mergeServerSetupSPF("", healthMailHost)
	for _, tc := range []struct{ name, spf, status, health, value string }{
		{"the first setup's record", setup, "pending", "warn pending", ""},
		{"by address", "v=spf1 ip4:192.0.2.0/24 ip6:2001:db8::/32 -all", "pending", "warn pending", ""},
		{"without the IPv6 address", "v=spf1 ip4:192.0.2.15 -all", "incomplete", "warn addresses", "v=spf1 ip4:192.0.2.15 ip6:2001:db8::15 -all"},
		{"without the server", "v=spf1 ip4:198.51.100.7 -all", "incomplete", "warn addresses", "v=spf1 ip4:198.51.100.7 ip4:192.0.2.15 ip6:2001:db8::15 -all"},
		{"none", "", "missing", "fail ", spfRecommended()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			records := []string{`customer.test|"site-verification=1"`}
			if tc.spf != "" {
				records = append(records, `customer.test|"`+tc.spf+`"`)
			}
			f := newCardFixture(t, records...)
			card := f.card(t)["spf"]
			value, _ := card["new"].(string)
			if card["status"] != tc.status || value != tc.value {
				t.Fatalf("card = %v", card)
			}
			report, err := f.p.mailHealthReport(context.Background(), f.id, "customer.test", setupDNSModeLocal)
			if err != nil {
				t.Fatal(err)
			}
			for _, check := range report.Checks {
				if check.ID == "spf" && check.Status+" "+check.Detail != tc.health {
					t.Fatalf("health = %+v", check)
				}
			}
			if tc.status == "incomplete" && (report.SPFIPv6 == nil || report.SPFIPv6.Suggested != tc.value) {
				t.Fatalf("health suggests %+v", report.SPFIPv6)
			}
		})
	}
}
