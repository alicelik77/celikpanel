package main

import (
	"net"
	"regexp"
	"strings"

	"github.com/alicelik/celikpanel/internal/transport"
)

// certbotIssueCause reads why certbot could not obtain a certificate from its
// own output (Bag 1, 16 Dec 2026). The lab's panel certificate stop told the
// owner to point the name at this server although the cause was not known.
// Only closed values leave: a code, a reason from a closed list and an
// address the authority reached (parsed as an IP); certbot's text never
// leaves the Agent. Anything not recognised returns empty: the cause is not
// known, and the screen says so instead of guessing.
//
// certbot's report of the authority's problems (certbot 1.x and later):
//
//	Domain: panel.example.com
//	Type:   connection
//	Detail: 203.0.113.5: Fetching http://panel.example.com/...: Timeout during connect (likely firewall problem)
//
// Its own connection to the authority fails inside Python requests:
//
//	requests.exceptions.ConnectionError: HTTPSConnectionPool(host='acme-v02.api.letsencrypt.org', port=443): Max retries exceeded ...
//
// The problem list is read first and alone decides when it is there (Bag 1
// correction round, S1): the authority's detail can repeat what the server
// it reached answered, so no word in it chooses a cause. Only a DNS
// problem's detail is read, and only in the fixed form the authority writes
// it, from its start (certbotDNSProblemCause). Without a problem list the
// text outside any "Detail:" line is searched for the connection errors and
// the authority's own refusals.
//
// certbot ciktisindan sertifikanin neden alinamadigi; yalniz kapali degerler.
func certbotIssueCause(out string) (code, reason, address string) {
	if problems := certbotProblems(out); len(problems) > 0 {
		problem := problems[0]
		switch problem.kind {
		case "dns":
			return certbotDNSProblemCause(problem.detail)
		case "caa":
			return transport.CertificateAuthorityRefusedErrorCode, transport.CertificateRefusedCAA, ""
		case "rejectedidentifier":
			return transport.CertificateAuthorityRefusedErrorCode, transport.CertificateRefusedRejectedName, ""
		case "ratelimited":
			return transport.CertificateAuthorityRefusedErrorCode, transport.CertificateRefusedRateLimited, ""
		case "connection", "unauthorized", "incorrectresponse", "tls":
			return transport.CertificateChallengeFailedErrorCode, "", certbotProblemAddress(problem.detail)
		}
		return "", "", ""
	}
	lower := strings.ToLower(certbotTextOutsideDetails(out))
	switch {
	// A read timeout can come after the order was placed: not known.
	case strings.Contains(lower, "read timed out") || strings.Contains(lower, "readtimeout"):
		return "", "", ""
	// This server did not reach the authority: no order was placed.
	case strings.Contains(lower, "max retries exceeded") || strings.Contains(lower, "failed to establish a new connection") ||
		strings.Contains(lower, "failed to resolve"):
		return transport.CertificateAuthorityUnreachableErrorCode, "", ""
	// Refusals certbot prints as "An unexpected error occurred" with the
	// authority's message.
	case strings.Contains(lower, "ratelimited") || strings.Contains(lower, "too many certificates") ||
		strings.Contains(lower, "too many failed authorizations") || strings.Contains(lower, "too many new orders") ||
		strings.Contains(lower, "too many registrations"):
		return transport.CertificateAuthorityRefusedErrorCode, transport.CertificateRefusedRateLimited, ""
	case strings.Contains(lower, "rejectedidentifier") || strings.Contains(lower, "policy forbids issuing"):
		return transport.CertificateAuthorityRefusedErrorCode, transport.CertificateRefusedRejectedName, ""
	case strings.Contains(lower, "invalidcontact") || strings.Contains(lower, "invalidemail") ||
		strings.Contains(lower, "unsupportedcontact"):
		return transport.CertificateAuthorityRefusedErrorCode, transport.CertificateRefusedContact, ""
	case strings.Contains(lower, "caa record") && strings.Contains(lower, "prevents issuance"):
		return transport.CertificateAuthorityRefusedErrorCode, transport.CertificateRefusedCAA, ""
	}
	return "", "", ""
}

// The authority's DNS problem detail, in the form it writes it:
//
//	DNS problem: NXDOMAIN looking up A for panel.example.com - check that a DNS record exists for this domain
//	DNS problem: SERVFAIL looking up CAA for example.com - the domain's nameservers may be malfunctioning
//	DNS problem: query timed out looking up A for panel.example.com
//	DNS problem: looking up A for panel.example.com: DNSSEC: DNSKEY Missing: ...
//	No valid IP addresses found for panel.example.com
//
// A check made from another vantage point carries the authority's prefix
// "During secondary validation: ". The first "looking up" decides: the part
// before it holds no colon, so text after the name never moves it.
var (
	certbotDNSProblemPattern = regexp.MustCompile(`^(?:During secondary (?:remote )?validation: )?DNS problem: ([^:]*?) ?looking up ([A-Z]+) for ([A-Za-z0-9.*_-]+)(.*)$`)
	certbotNoAddressPattern  = regexp.MustCompile(`^(?:During secondary (?:remote )?validation: )?No valid IP addresses found for [A-Za-z0-9.*_-]+$`)
)

// certbotDNSProblemCause: only "the name does not exist" (NXDOMAIN for its
// address record) and "no IP address" say the name does not resolve (Bag 1
// correction round, B1). A failed CAA lookup and a DNSSEC failure, which the
// detail names for certain, have their own reason; every other DNS problem
// (a name server's timeout, SERVFAIL, a network error) is not known.
func certbotDNSProblemCause(detail string) (code, reason, address string) {
	detail = strings.TrimSpace(detail)
	if certbotNoAddressPattern.MatchString(detail) {
		return transport.CertificateNameUnresolvedErrorCode, "", ""
	}
	match := certbotDNSProblemPattern.FindStringSubmatch(detail)
	if match == nil {
		return "", "", ""
	}
	failure, kind, rest := match[1], match[2], match[4]
	switch {
	case failure == "" && strings.HasPrefix(rest, ": DNSSEC"):
		return transport.CertificateDNSFailedErrorCode, transport.CertificateDNSDNSSEC, ""
	case kind == "CAA":
		return transport.CertificateDNSFailedErrorCode, transport.CertificateDNSCAALookup, ""
	case failure == "NXDOMAIN" && (kind == "A" || kind == "AAAA") && (rest == "" || strings.HasPrefix(rest, " - ")):
		return transport.CertificateNameUnresolvedErrorCode, "", ""
	}
	return "", "", ""
}

type certbotProblem struct{ kind, detail string }

// certbotProblems lists the "Type:" and "Detail:" pairs of certbot's report,
// in order. The type is lower-cased; "urn:ietf:params:acme:error:" is
// dropped, so a type printed whole reads like a short one.
func certbotProblems(out string) []certbotProblem {
	problems := []certbotProblem{}
	for _, line := range strings.Split(out, "\n") {
		text := strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(text, "Type:"):
			kind := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(text, "Type:")))
			kind = strings.TrimPrefix(kind, "urn:ietf:params:acme:error:")
			problems = append(problems, certbotProblem{kind: kind})
		case strings.HasPrefix(text, "Detail:") && len(problems) > 0 && problems[len(problems)-1].detail == "":
			problems[len(problems)-1].detail = strings.TrimSpace(strings.TrimPrefix(text, "Detail:"))
		}
	}
	return problems
}

// certbotTextOutsideDetails is certbot's output without its "Detail:"
// lines, which can repeat what an answering server sent.
func certbotTextOutsideDetails(out string) string {
	kept := []string{}
	for _, line := range strings.Split(out, "\n") {
		if !strings.HasPrefix(strings.TrimSpace(line), "Detail:") {
			kept = append(kept, line)
		}
	}
	return strings.Join(kept, "\n")
}

var certbotProblemAddressPattern = regexp.MustCompile(`^\[?([0-9A-Fa-f:.]+)\]?:\s`)

// certbotProblemAddress is the address the authority reached, the way its
// detail begins ("203.0.113.5: Fetching ..."); empty when none is printed or
// it is not an IP address.
func certbotProblemAddress(detail string) string {
	match := certbotProblemAddressPattern.FindStringSubmatch(detail)
	if match == nil {
		return ""
	}
	ip := net.ParseIP(match[1])
	if ip == nil {
		return ""
	}
	return ip.String()
}
