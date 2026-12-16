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
// Only closed values leave: a code, a refusal reason from a closed list and an
// address the authority reached (parsed as an IP); certbot's text never
// leaves the Agent. Anything not recognised returns empty: the cause is not
// known, and the screen says so instead of guessing.
//
// certbot's report of the authority's problems (certbot 1.x and 2.x):
//
//	Domain: panel.example.com
//	Type:   connection
//	Detail: 203.0.113.5: Fetching http://panel.example.com/...: Timeout during connect (likely firewall problem)
//
// Its own connection to the authority fails inside Python requests:
//
//	requests.exceptions.ConnectionError: HTTPSConnectionPool(host='acme-v02.api.letsencrypt.org', port=443): Max retries exceeded ...
//
// certbot ciktisindan sertifikanin neden alinamadigi; yalniz kapali degerler.
func certbotIssueCause(out string) (code, reason, address string) {
	lower := strings.ToLower(out)
	// This server did not reach the authority: no order was placed.
	if strings.Contains(out, "HTTPSConnectionPool(") || strings.Contains(lower, "max retries exceeded") ||
		strings.Contains(lower, "failed to establish a new connection") {
		return transport.CertificateAuthorityUnreachableErrorCode, "", ""
	}
	// The authority's own problem types, as certbot lists them.
	for _, problem := range certbotProblems(out) {
		switch problem.kind {
		case "dns":
			return transport.CertificateNameUnresolvedErrorCode, "", ""
		case "caa":
			return transport.CertificateAuthorityRefusedErrorCode, transport.CertificateRefusedCAA, ""
		case "rejectedidentifier":
			return transport.CertificateAuthorityRefusedErrorCode, transport.CertificateRefusedRejectedName, ""
		case "ratelimited":
			return transport.CertificateAuthorityRefusedErrorCode, transport.CertificateRefusedRateLimited, ""
		case "connection", "unauthorized", "incorrectresponse", "tls":
			return transport.CertificateChallengeFailedErrorCode, "", certbotProblemAddress(problem.detail)
		}
		if strings.Contains(strings.ToLower(problem.detail), "dns problem:") {
			return transport.CertificateNameUnresolvedErrorCode, "", ""
		}
	}
	// Refusals certbot prints as "An unexpected error occurred" with the
	// authority's message.
	switch {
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
	case strings.Contains(lower, "dns problem:"):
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
