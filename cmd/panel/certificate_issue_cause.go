package main

import (
	"errors"
	"net"
	"strings"

	"github.com/alicelik/celikpanel/internal/transport"
)

// Why a certificate the setup asked for was not issued (Bag 1, 16 Dec 2026).
// The lab's panel certificate stop said "point this name to this server's
// public IP address" whatever happened. The Agent now reads certbot's report
// into closed values (cmd/agent certbotIssueCause) and the step carries one
// of these codes, so the screen names the real cause (D-024): the name does
// not exist in DNS, the domain's CAA lookup or DNSSEC failed (correction
// round, B1), or the authority reached an address and the check failed
// there (the screen compares it with this server's address), the authority
// could not be reached, or it refused (with its own closed reason). Without
// a code the cause is not known, and the step keeps its unknown code.
//
// The code carries the closed reason or the address after a colon, as other
// setup codes do (server_setup_service_conflict:<a>:<b>), so nothing new is
// persisted: a job or saga read back after a lost reply keeps it.
//
// Sertifika neden alinamadi: kapali kodlar; bilinmeyen neden bilinmez kalir.
const (
	certificateNameUnresolvedCode       = "server_setup_certificate_name_unresolved"
	certificateDNSFailedCode            = "server_setup_certificate_dns_failed"
	certificateChallengeFailedCode      = "server_setup_certificate_challenge_failed"
	certificateAuthorityUnreachableCode = "server_setup_certificate_authority_unreachable"
	certificateAuthorityRefusedCode     = "server_setup_certificate_authority_refused"
)

var certificateRefusalReasons = []string{
	transport.CertificateRefusedRateLimited, transport.CertificateRefusedCAA,
	transport.CertificateRefusedRejectedName, transport.CertificateRefusedContact,
}

// The DNS failures the authority names for certain (Bag 1 correction round,
// B1); the code never stands without one of them.
var certificateDNSFailureReasons = []string{transport.CertificateDNSCAALookup, transport.CertificateDNSDNSSEC}

type certificateIssueCauseError struct {
	// Code is one of the setup codes above; Detail the closed refusal reason
	// or the address the authority reached (may be empty).
	Code, Detail string
}

func (e *certificateIssueCauseError) Error() string { return e.failureCode() }

// certificateIssueCauseFromAgent maps the Agent's closed values; anything
// outside them is no cause (nil).
func certificateIssueCauseFromAgent(code, reason, address string) *certificateIssueCauseError {
	switch code {
	case transport.CertificateNameUnresolvedErrorCode:
		return &certificateIssueCauseError{Code: certificateNameUnresolvedCode}
	case transport.CertificateDNSFailedErrorCode:
		if stringIn(reason, certificateDNSFailureReasons...) {
			return &certificateIssueCauseError{Code: certificateDNSFailedCode, Detail: reason}
		}
		return nil
	case transport.CertificateAuthorityUnreachableErrorCode:
		return &certificateIssueCauseError{Code: certificateAuthorityUnreachableCode}
	case transport.CertificateChallengeFailedErrorCode:
		detail := ""
		if ip := net.ParseIP(strings.TrimSpace(address)); ip != nil {
			detail = ip.String()
		}
		return &certificateIssueCauseError{Code: certificateChallengeFailedCode, Detail: detail}
	case transport.CertificateAuthorityRefusedErrorCode:
		detail := ""
		if stringIn(reason, certificateRefusalReasons...) {
			detail = reason
		}
		return &certificateIssueCauseError{Code: certificateAuthorityRefusedCode, Detail: detail}
	}
	return nil
}

func (e certificateIssueCauseError) failureCode() string {
	if e.Detail == "" {
		return e.Code
	}
	return e.Code + ":" + e.Detail
}

// message is the panel's own English sentence for logs and the step's
// details; the screen chooses its translated sentence by the code.
func (e certificateIssueCauseError) message() string {
	switch e.Code {
	case certificateNameUnresolvedCode:
		return "The certificate authority's DNS answer said this name does not exist or has no IP address, so it could not check it. Setup asks again when the plan is reviewed again."
	case certificateDNSFailedCode:
		if e.Detail == transport.CertificateDNSDNSSEC {
			return "The certificate authority could not validate the DNSSEC signatures of this name's domain, so it could not check it."
		}
		return "The certificate authority could not read the CAA records of this name's domain (the lookup failed), so it could not check it."
	case certificateChallengeFailedCode:
		if e.Detail != "" {
			return "The certificate authority reached " + e.Detail + " for this name but could not complete its check over HTTP (port 80) there."
		}
		return "The certificate authority reached an address for this name but could not complete its check over HTTP (port 80) there."
	case certificateAuthorityUnreachableCode:
		return "This server could not reach the certificate authority, so no certificate was requested. Check this server's outgoing internet access (HTTPS) and DNS resolution."
	default:
		return "The certificate authority refused to issue the certificate."
	}
}

// certificateIssueCauseRecorded reads a recorded code back (a job or a
// child after a lost reply). The detail must again be one of the closed
// values.
func certificateIssueCauseRecorded(code string) (certificateIssueCauseError, bool) {
	base, detail, _ := strings.Cut(code, ":")
	switch base {
	case certificateNameUnresolvedCode, certificateAuthorityUnreachableCode:
		if detail == "" {
			return certificateIssueCauseError{Code: base}, true
		}
	case certificateDNSFailedCode:
		if stringIn(detail, certificateDNSFailureReasons...) {
			return certificateIssueCauseError{Code: base, Detail: detail}, true
		}
	case certificateChallengeFailedCode:
		if detail == "" {
			return certificateIssueCauseError{Code: base}, true
		}
		if ip := net.ParseIP(detail); ip != nil && ip.String() == detail {
			return certificateIssueCauseError{Code: base, Detail: detail}, true
		}
	case certificateAuthorityRefusedCode:
		if detail == "" || stringIn(detail, certificateRefusalReasons...) {
			return certificateIssueCauseError{Code: base, Detail: detail}, true
		}
	}
	return certificateIssueCauseError{}, false
}

func certificateIssueCauseFrom(err error) (certificateIssueCauseError, bool) {
	var cause *certificateIssueCauseError
	if errors.As(err, &cause) {
		return *cause, true
	}
	var child *panelCertificateChildTerminalFailure
	if errors.As(err, &child) {
		if child.cause != nil && errors.As(child.cause, &cause) {
			return *cause, true
		}
		return certificateIssueCauseRecorded(child.code)
	}
	var failure *serverSetupChildFailure
	if errors.As(err, &failure) {
		return certificateIssueCauseRecorded(failure.Code)
	}
	return certificateIssueCauseError{}, false
}

// certificateIssueCauseOperationFailure: the code a certificate child's job
// records when its call failed with a known cause.
func certificateIssueCauseOperationFailure(err error) (*serviceOperationFailure, bool) {
	cause, ok := certificateIssueCauseFrom(err)
	if !ok {
		return nil, false
	}
	return operationFailure(cause.failureCode(), cause.message(), err), true
}
