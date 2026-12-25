package main

import (
	"context"
	"strings"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

// What the domain list says of a domain's certificate (25 December 2026): its
// last day and, only when something is wrong, what. The judgement is the
// domain health strip's (certificateValidity), so the list and the domain's
// own page never disagree about how near the end is.
//
// Alan adı listesinin sertifika için söylediği: son günü ve yalnız sorun
// varsa ne olduğu. Yargı sağlık şeridininkidir.

// domainListCertificate is the active certificate of one domain, as the list
// answers it. Sent only to who may see the domain's SSL.
type domainListCertificate struct {
	ExpiresAt string `json:"expires_at"`
	// Problem: "expiring" or "expired"; absent when nothing is wrong.
	Problem string `json:"problem,omitempty"`
	// Days left, with "expiring" only; 0 is less than one day.
	Days *int `json:"days,omitempty"`
	// RenewalFailed: the last recorded renewal did not succeed.
	RenewalFailed bool `json:"renewal_failed,omitempty"`
	// RenewsItself: nobody has to renew it. False for an uploaded one, for
	// one whose renewal is switched off and for one whose renewal failed.
	RenewsItself bool `json:"renews_itself,omitempty"`
}

// certificateValidity judges a certificate by its last day: "expired",
// "expiring" (domainHealthCertificateDays or fewer left) or "valid", and the
// whole days left.
func certificateValidity(until, now time.Time) (string, int) {
	days := int(until.Sub(now).Hours() / 24)
	switch {
	case !until.After(now):
		return "expired", days
	case days <= domainHealthCertificateDays:
		return "expiring", days
	}
	return "valid", days
}

// certificateRenewalFailed reports whether a recorded renewal_status says
// that the renewal failed: the panel's own, or the operating system's certbot
// state that needs the administrator (D-040).
func certificateRenewalFailed(renewal string) bool {
	if state, native := strings.CutPrefix(renewal, nativeRenewalStatusPrefix); native {
		return transport.SiteRenewalStateIsProblem(state)
	}
	return renewal == "failed"
}

// domainListCertificates reads the active certificate of every domain in one
// query; of several, the one that lasts longest, as the health strip does.
func (p *Panel) domainListCertificates(ctx context.Context, now time.Time) (map[int]domainListCertificate, error) {
	rows, err := p.db.GetDB().QueryContext(ctx, `
		SELECT domain_id, type, expires_at, CASE WHEN COALESCE(auto_renew, 1) = 1 THEN 1 ELSE 0 END,
		       COALESCE(renewal_status, '')
		FROM ssl_certificates WHERE status = 'active'
		ORDER BY domain_id, expires_at`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	certificates := map[int]domainListCertificate{}
	for rows.Next() {
		var domainID int
		var kind, expires, renewal string
		var autoRenew bool
		if err := rows.Scan(&domainID, &kind, &expires, &autoRenew, &renewal); err != nil {
			return nil, err
		}
		until := parseDBTime(expires)
		if until.IsZero() {
			// Not readable is not a problem that is known; the health strip
			// says "unreadable" on the domain's page.
			delete(certificates, domainID)
			continue
		}
		failed := certificateRenewalFailed(renewal)
		certificate := domainListCertificate{
			ExpiresAt:     until.UTC().Format(time.RFC3339),
			RenewalFailed: failed,
			RenewsItself:  kind == "letsencrypt" && autoRenew && !failed,
		}
		if state, days := certificateValidity(until, now); state != "valid" {
			certificate.Problem = state
			if state == "expiring" {
				certificate.Days = &days
			}
		}
		certificates[domainID] = certificate
	}
	return certificates, rows.Err()
}
