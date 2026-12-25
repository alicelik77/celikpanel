package main

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/transport"
)

// 25 December 2026: the domain list says the active certificate's last day
// and what is wrong with it, by the domain health strip's own rule, to
// nobody who may not see the domain's SSL.

func listedCertificate(t *testing.T, fixture authzMatrixFixture, caller *Caller) *domainListCertificate {
	t.Helper()
	for _, row := range domainListObjectsForCaller(t, fixture.panel, caller) {
		var id int
		if err := json.Unmarshal(row["id"], &id); err != nil {
			t.Fatal(err)
		}
		if id != authzMatrixCustomerDomainID {
			continue
		}
		raw, sent := row["certificate"]
		if !sent {
			return nil
		}
		var certificate domainListCertificate
		if err := json.Unmarshal(raw, &certificate); err != nil {
			t.Fatal(err)
		}
		return &certificate
	}
	t.Fatal("the domain is not listed")
	return nil
}

func TestDomainListSaysTheCertificatesLastDayByTheHealthRule(t *testing.T) {
	fixture := newAuthzMatrixFixture(t)
	now := time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC)
	previous := domainHealthNow
	domainHealthNow = func() time.Time { return now }
	t.Cleanup(func() { domainHealthNow = previous })
	db := fixture.panel.db.GetDB()
	customer := &Caller{ID: authzMatrixCustomerID, Role: roleCustomer, AccountType: core.AccountTypeAccount, CustomerID: authzMatrixCustomerID}

	if got := listedCertificate(t, fixture, customer); got != nil {
		t.Fatalf("a domain without a certificate answers %+v", got)
	}
	if _, err := db.Exec(`INSERT INTO sites (domain_id, document_root, php_version, project_type) VALUES (?, '/srv/customer.matrix.test', '8.3', 'php')`, authzMatrixCustomerDomainID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO ssl_certificates (domain_id, type, cert_path, key_path, expires_at, status) VALUES (?, 'letsencrypt', '/c/f.pem', '/c/k.pem', ?, 'active')`,
		authzMatrixCustomerDomainID, now.Format(time.RFC3339)); err != nil {
		t.Fatal(err)
	}

	day := 24 * time.Hour
	for _, c := range []struct {
		name, kind, renewal string
		autoRenew           int
		left                time.Duration
		problem             string
		days                int // -1: not sent
		failed, itself      bool
	}{
		{"well before its end", "letsencrypt", "", 1, 60 * day, "", -1, false, true},
		{"one day before the limit", "letsencrypt", "renewed", 1, (domainHealthCertificateDays + 1) * day, "", -1, false, true},
		{"at the limit", "letsencrypt", "", 1, domainHealthCertificateDays * day, "expiring", domainHealthCertificateDays, false, true},
		{"near its end, renewal failed", "letsencrypt", "failed", 1, 9 * day, "expiring", 9, true, false},
		{"near its end, the system's renewal failed", "letsencrypt", nativeRenewalStatusPrefix + transport.SiteRenewalFailed, 1, 9 * day, "expiring", 9, true, false},
		{"the system's state is not known", "letsencrypt", nativeRenewalStatusPrefix + transport.SiteRenewalUnknown, 1, 9 * day, "expiring", 9, false, true},
		{"less than a day", "letsencrypt", "", 1, time.Hour, "expiring", 0, false, true},
		{"expired", "letsencrypt", "", 1, -time.Hour, "expired", -1, false, true},
		{"expired, renewal failed", "letsencrypt", "failed", 1, -3 * day, "expired", -1, true, false},
		{"uploaded, near its end", "custom", "expiring", 1, 5 * day, "expiring", 5, false, false},
		{"renewal switched off", "letsencrypt", "", 0, 60 * day, "", -1, false, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			until := now.Add(c.left)
			if _, err := db.Exec(`UPDATE ssl_certificates SET type = ?, renewal_status = ?, auto_renew = ?, expires_at = ? WHERE domain_id = ?`,
				c.kind, c.renewal, c.autoRenew, until.Format(time.RFC3339), authzMatrixCustomerDomainID); err != nil {
				t.Fatal(err)
			}
			got := listedCertificate(t, fixture, customer)
			if got == nil {
				t.Fatal("no certificate in the answer")
			}
			days := -1
			if got.Days != nil {
				days = *got.Days
			}
			if got.ExpiresAt != until.Format(time.RFC3339) || got.Problem != c.problem || days != c.days || got.RenewalFailed != c.failed || got.RenewsItself != c.itself {
				t.Fatalf("answered %+v (days %d)", *got, days)
			}
			// The domain's own page says the same.
			_, body := readDomainHealth(t, fixture, customer, authzMatrixCustomerDomainID)
			check := body.check("certificate")
			if check == nil {
				t.Fatal("no certificate line on the health strip")
			}
			want := c.problem
			if want == "" {
				want = "valid"
			}
			if check.Code != want || (c.days >= 0 && (check.Days == nil || *check.Days != c.days)) {
				t.Fatalf("the health strip says %+v", *check)
			}
		})
	}

	if _, err := db.Exec(`UPDATE ssl_certificates SET expires_at = 'not a time' WHERE domain_id = ?`, authzMatrixCustomerDomainID); err != nil {
		t.Fatal(err)
	}
	if got := listedCertificate(t, fixture, customer); got != nil {
		t.Fatalf("an unreadable last day answers %+v", *got)
	}
}

func TestDomainListCertificateNeedsTheSSLRight(t *testing.T) {
	fixture := newAuthzMatrixFixture(t)
	seedAdditionalUserSession(t, &fixture)
	seedDomainHealthSite(t, fixture, time.Now())
	member := teamMemberAuthzTestCaller()
	grantTeamMemberDomainCapability(t, &fixture, authzMatrixCustomerDomainID, core.TeamCapabilityFiles, core.TeamPermissionView)
	if got := listedCertificate(t, fixture, member); got != nil {
		t.Fatalf("a member without the SSL right reads %+v", *got)
	}
	grantTeamMemberDomainCapability(t, &fixture, authzMatrixCustomerDomainID, core.TeamCapabilitySSL, core.TeamPermissionView)
	if got := listedCertificate(t, fixture, member); got == nil || got.Problem != "expiring" {
		t.Fatalf("a member with the SSL right reads %+v", got)
	}
}
