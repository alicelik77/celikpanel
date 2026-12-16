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
		{"not resolving, IPv6 record", report("dns", "DNS problem: NXDOMAIN looking up AAAA for panel.example.com - check that a DNS record exists for this domain"), transport.CertificateNameUnresolvedErrorCode, "", ""},
		{"no address", report("dns", "No valid IP addresses found for panel.example.com"), transport.CertificateNameUnresolvedErrorCode, "", ""},
		{"old certbot, no type", report("None", "DNS problem: NXDOMAIN looking up A for panel.example.com"), "", "", ""},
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
		{"authority name not resolved", "An unexpected error occurred:\nrequests.exceptions.ConnectionError: HTTPSConnectionPool(host='acme-v02.api.letsencrypt.org', port=443): Max retries exceeded with url: /directory (Caused by NameResolutionError(\"<urllib3.connection.HTTPSConnection object>: Failed to resolve 'acme-v02.api.letsencrypt.org' ([Errno -3] Temporary failure in name resolution)\"))\n", transport.CertificateAuthorityUnreachableErrorCode, "", ""},
		{"port 80 in use here", "Could not bind TCP port 80 because it is already in use by another process on this system (such as a web server). Please stop the program in question and then try again.\n", "", "", ""},
		{"empty", "", "", "", ""},
	} {
		code, reason, address := certbotIssueCause(test.out)
		if code != test.code || reason != test.reason || address != test.address {
			t.Errorf("%s: got %q %q %q, want %q %q %q", test.name, code, reason, address, test.code, test.reason, test.address)
		}
	}
}

// Bag 1 correction round, B1: a DNS problem the authority reports is "the
// name does not resolve" only for NXDOMAIN on its address record or "no
// valid IP addresses". The setup's own check proved the name resolves here
// before the certificate step, so a SERVFAIL, a timeout or a DNSSEC failure
// is something else. The review's inputs, in certbot's report form.
func TestCertbotDNSProblemIsUnresolvedOnlyWhenTheNameDoesNotExist(t *testing.T) {
	report := func(detail string) string {
		return "Certbot failed to authenticate some domains (authenticator: standalone). The Certificate Authority reported these problems:\n" +
			"  Domain: panel.example.com\n  Type:   dns\n  Detail: " + detail + "\n"
	}
	for _, test := range []struct {
		name, detail, code, reason string
	}{
		{"CAA lookup failed", "DNS problem: SERVFAIL looking up CAA for example.com - the domain's nameservers may be malfunctioning", transport.CertificateDNSFailedErrorCode, transport.CertificateDNSCAALookup},
		{"CAA lookup timed out, second vantage point", "During secondary validation: DNS problem: query timed out looking up CAA for example.com", transport.CertificateDNSFailedErrorCode, transport.CertificateDNSCAALookup},
		{"DNSSEC", "DNS problem: looking up A for panel.example.com: DNSSEC: DNSKEY Missing: validation failure <panel.example.com. A IN>: No DNSKEY record", transport.CertificateDNSFailedErrorCode, transport.CertificateDNSDNSSEC},
		{"DNSSEC on the CAA lookup", "DNS problem: looking up CAA for example.com: DNSSEC: Bogus", transport.CertificateDNSFailedErrorCode, transport.CertificateDNSDNSSEC},
		{"name server timeout", "DNS problem: query timed out looking up A for panel.example.com", "", ""},
		{"SERVFAIL on the address", "DNS problem: SERVFAIL looking up A for panel.example.com - the domain's nameservers may be malfunctioning", "", ""},
		{"network error", "DNS problem: networking error looking up AAAA for panel.example.com", "", ""},
		{"NXDOMAIN on a TXT record", "DNS problem: NXDOMAIN looking up TXT for _acme-challenge.panel.example.com - check that a DNS record exists for this domain", "", ""},
		// Text after the name never moves the decision.
		{"NXDOMAIN said after the name", "DNS problem: SERVFAIL looking up A for panel.example.com - NXDOMAIN looking up A for panel.example.com", "", ""},
		{"DNSSEC said after a failure", "DNS problem: SERVFAIL looking up A for panel.example.com: DNSSEC: Bogus", "", ""},
		{"not the authority's form", "The name panel.example.com: NXDOMAIN", "", ""},
	} {
		code, reason, address := certbotIssueCause(report(test.detail))
		if code != test.code || reason != test.reason || address != "" {
			t.Errorf("%s: got %q %q %q, want %q %q", test.name, code, reason, address, test.code, test.reason)
		}
	}
}

// Bag 1 correction round, S1: the authority's detail repeats what the server
// it reached answered, so no word in it chooses a cause; the problem list
// decides. A read timeout may come after the order was placed: not known.
// The review's inputs.
func TestCertbotIssueCauseIsNotChosenByEchoedText(t *testing.T) {
	report := func(kind, detail string) string {
		return "Certbot failed to authenticate some domains (authenticator: standalone). The Certificate Authority reported these problems:\n" +
			"  Domain: panel.example.com\n  Type:   " + kind + "\n  Detail: " + detail + "\n"
	}
	for _, test := range []struct {
		name, out, code, address string
	}{
		{"echoed connection words", report("unauthorized", `203.0.113.10: Invalid response from http://panel.example.com/.well-known/acme-challenge/x: "<html>Max retries exceeded</html>"`), transport.CertificateChallengeFailedErrorCode, "203.0.113.10"},
		{"echoed connection pool", report("incorrectResponse", `203.0.113.10: The key authorization file from the server did not match this challenge (got "HTTPSConnectionPool(")`), transport.CertificateChallengeFailedErrorCode, "203.0.113.10"},
		{"echoed refusal words", report("serverInternal", "203.0.113.10: too many certificates; rateLimited; CAA record prevents issuance"), "", ""},
		{"echoed DNS words", report("unauthorized", `203.0.113.10: Invalid response: "DNS problem: NXDOMAIN looking up A for panel.example.com"`), transport.CertificateChallengeFailedErrorCode, "203.0.113.10"},
		{"read timeout", "An unexpected error occurred:\nrequests.exceptions.ReadTimeout: HTTPSConnectionPool(host='acme-v02.api.letsencrypt.org', port=443): Read timed out. (read timeout=45)\n", "", ""},
		{"read timeout after retries", "An unexpected error occurred:\nrequests.exceptions.ConnectionError: HTTPSConnectionPool(host='acme-v02.api.letsencrypt.org', port=443): Max retries exceeded with url: /acme/new-order (Caused by ReadTimeoutError(\"HTTPSConnectionPool(host='acme-v02.api.letsencrypt.org', port=443): Read timed out. (read timeout=45)\"))\n", "", ""},
		{"a detail line without a type", "An unexpected error occurred:\n  Detail: Max retries exceeded; too many certificates\n", "", ""},
	} {
		code, reason, address := certbotIssueCause(test.out)
		if code != test.code || reason != "" || address != test.address {
			t.Errorf("%s: got %q %q %q, want %q %q", test.name, code, reason, address, test.code, test.address)
		}
	}
}
