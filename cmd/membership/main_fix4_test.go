package main

// The fourth fix round, after the check of the third (29 November 2026): each test fails without
// its fix.

import (
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/membership"
)

// 4a. The refused refund of an unmatched order whose money arrived names `membership grant` only
// when a grant can work: a payment recorded as paid, the licence there and not revoked, and (in
// test mode) an account still flagged for test purchases. Otherwise it names only the provider's
// Dashboard. Before the fix every such line advised `membership grant`.
func TestARefusedRefundNamesGrantOnlyWhenItCanWork(t *testing.T) {
	f := newFixture(t, "https://account.example")
	env := []string{"CELIKPANEL_MEMBERSHIP_PRIVATE=" + f.dir}
	key := " -test-signing-public-key " + hex.EncodeToString(f.public)
	if code, _, _ := run(t, env, "migrate-store -operator test"+key, nil); code != 0 {
		t.Fatal("migrate-store")
	}
	raw, err := os.ReadFile(filepath.Join(f.dir, "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	withPayment := strings.TrimSuffix(strings.TrimSpace(string(raw)), "}") + `,"charging":"test","payment":{"provider":"stripe","mode":"test","secret_key":"sk_test_` +
		strings.Repeat("q", 24) + `","webhook_secret":"whsec_` + strings.Repeat("r", 24) + `"}}`
	if err := os.WriteFile(filepath.Join(f.dir, "config.json"), []byte(withPayment), 0o600); err != nil {
		t.Fatal(err)
	}
	s, err := membership.OpenExisting(filepath.Join(f.dir, "members.sqlite"), f.secret, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	member, _ := s.MemberIDByEmail("owner@example.com")
	licences, _ := s.Licenses(member)
	licence := licences[0].ID
	if err := s.SetTestAccount("operator:test", "test purchases", member, true); err != nil {
		t.Fatal(err)
	}
	unmatched := "CPC" + licence + "abcdefabcdf9"
	now := time.Now().Unix()
	if _, err := s.DB().Exec("INSERT INTO store_orders(id,member_id,license_id,kind,amount_minor,currency,live,state,provider,provider_ref,created,expires,updated) VALUES(?,?,?,?,?,?,0,'mismatch','stripe','cs_test_m',?,?,?)",
		unmatched, member, licence, "first_year", 9900, "USD", now, now+3600, now); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DB().Exec("INSERT INTO store_payments(provider,payment_id,order_id,outcome,paid_minor,refunded_minor,currency,live,disputed,confirmed,updated) VALUES('stripe','pi_m',?,'paid',9900,0,'USD',0,0,?,?)",
		unmatched, now, now); err != nil {
		t.Fatal(err)
	}
	s.Close()
	const grant = "membership refund works only for a paid order: grant it (membership grant) or refund it in the provider's Dashboard, which settles the order; nothing was sent"
	const dashboard = "membership refund works only for a paid order: refund it in the provider's Dashboard, which settles the order; nothing was sent"
	refused := func(name, want string) {
		t.Helper()
		code, out, stderr := run(t, env, "refund -operator test -order "+unmatched+" -reason again"+key, nil)
		line := "refund_not_possible: order " + unmatched + " could not be granted (not matched), but its payment arrived at the provider; " + want
		if code != 1 || out != "" || !strings.Contains(stderr, line) {
			t.Fatalf("%s: %d\nstdout %q\nstderr %q\nwant %q", name, code, out, stderr, line)
		}
	}
	change := func(statements ...string) {
		t.Helper()
		s, err := membership.OpenExisting(filepath.Join(f.dir, "members.sqlite"), f.secret, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		defer s.Close()
		for _, statement := range statements {
			if _, err := s.DB().Exec(statement); err != nil {
				t.Fatal(err)
			}
		}
	}
	refused("a grant can work", grant)
	change("UPDATE store_payments SET outcome='partly_refunded',refunded_minor=1000 WHERE payment_id='pi_m'")
	refused("the payment is partly refunded", dashboard)
	change("UPDATE store_payments SET outcome='paid',refunded_minor=0 WHERE payment_id='pi_m'", "UPDATE licenses SET revoked=1 WHERE id='"+licence+"'")
	refused("the licence is revoked", dashboard)
	change("UPDATE licenses SET revoked=NULL,removed=1 WHERE id='" + licence + "'")
	refused("the licence is removed", dashboard)
	change("UPDATE licenses SET removed=NULL WHERE id='" + licence + "'")
	refused("the licence is back", grant)
	change("DELETE FROM store_test_accounts")
	refused("no longer a test account", dashboard)
}
