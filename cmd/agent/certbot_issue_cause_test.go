package main

import (
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// Bag 1: the certificate stop names its real cause. certbot's report is read
// into closed values; what is not recognised stays unknown.
func TestCertbotIssueCauseNamesTheRealCause(t *testing.T) {
	report := func(kind, detail string) string {
		return "Saving debug log to /var/log/letsencrypt/letsencrypt.log\n" +
			"Certbot failed to authenticate some domains (authenticator: standalone). The Certificate Authority reported these problems:\n" +
			"  Domain: panel.example.com\n  Type:   " + kind + "\n  Detail: " + detail + "\n\n" +
			"Hint: The Certificate Authority failed to download the temporary challenge files created by Certbot.\n"
	}
	for _, test := range []struct {
		name, out, code, reason, address string
	}{
		{"not resolving", report("dns", "DNS problem: NXDOMAIN looking up A for panel.example.com - check that a DNS record exists for this domain"), transport.CertificateNameUnresolvedErrorCode, "", ""},
		{"old certbot, dns in the detail", report("None", "DNS problem: SERVFAIL looking up A for panel.example.com"), transport.CertificateNameUnresolvedErrorCode, "", ""},
		{"timeout at an address", report("connection", "203.0.113.5: Fetching http://panel.example.com/.well-known/acme-challenge/x: Timeout during connect (likely firewall problem)"), transport.CertificateChallengeFailedErrorCode, "", "203.0.113.5"},
		{"wrong answer at an IPv6 address", report("unauthorized", "2001:db8::5: Invalid response from http://panel.example.com/.well-known/acme-challenge/x: 404"), transport.CertificateChallengeFailedErrorCode, "", "2001:db8::5"},
		{"no address printed", report("urn:ietf:params:acme:error:connection", "Fetching http://panel.example.com/.well-known/acme-challenge/x: Connection refused"), transport.CertificateChallengeFailedErrorCode, "", ""},
		{"not an address", report("connection", "panel.example.com: Fetching ..."), transport.CertificateChallengeFailedErrorCode, "", ""},
		{"caa", report("caa", "CAA record for example.com prevents issuance"), transport.CertificateAuthorityRefusedErrorCode, transport.CertificateRefusedCAA, ""},
		{"rate limit", "An unexpected error occurred:\nError creating new order :: too many certificates (5) already issued for this exact set of domains in the last 168 hours: panel.example.com\n", transport.CertificateAuthorityRefusedErrorCode, transport.CertificateRefusedRateLimited, ""},
		{"rate limit type", "An unexpected error occurred:\nurn:ietf:params:acme:error:rateLimited :: Your account is temporarily prevented from requesting certificates\n", transport.CertificateAuthorityRefusedErrorCode, transport.CertificateRefusedRateLimited, ""},
		{"policy", "An unexpected error occurred:\nError creating new order :: Cannot issue for \"panel.example\": Domain name does not end with a valid public suffix (TLD) (rejectedIdentifier)\n", transport.CertificateAuthorityRefusedErrorCode, transport.CertificateRefusedRejectedName, ""},
		{"contact", "An unexpected error occurred:\nurn:ietf:params:acme:error:invalidContact :: Error validating contact(s) :: contact email has forbidden domain \"example.com\"\n", transport.CertificateAuthorityRefusedErrorCode, transport.CertificateRefusedContact, ""},
		{"authority unreachable", "An unexpected error occurred:\nrequests.exceptions.ConnectionError: HTTPSConnectionPool(host='acme-v02.api.letsencrypt.org', port=443): Max retries exceeded with url: /directory (Caused by NewConnectionError('<urllib3.connection.HTTPSConnection object>: Failed to establish a new connection: [Errno 101] Network is unreachable'))\n", transport.CertificateAuthorityUnreachableErrorCode, "", ""},
		{"port 80 in use here", "Could not bind TCP port 80 because it is already in use by another process on this system (such as a web server). Please stop the program in question and then try again.\n", "", "", ""},
		{"empty", "", "", "", ""},
	} {
		code, reason, address := certbotIssueCause(test.out)
		if code != test.code || reason != test.reason || address != test.address {
			t.Errorf("%s: got %q %q %q, want %q %q %q", test.name, code, reason, address, test.code, test.reason, test.address)
		}
	}
}
