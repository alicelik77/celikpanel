package transport

import "time"

const AgentCapabilityMailHostCertificateV1 = "mail_host_certificate_v1"

// AgentCapabilityMailHostCertificateStageV1 (2 Nov 2026): the Agent issues the
// mail host certificate on a server where Postfix and Dovecot are not yet
// installed. It publishes the certificate in the managed mail host directory
// and answers Staged; the mail profile install then configures mail with it.
// Setup plans that obtain the certificate before installing mail require it.
const AgentCapabilityMailHostCertificateStageV1 = "mail_host_certificate_stage_v1"

type IssueMailHostCertificateRequest struct {
	ServiceMutationBinding
	Domain              string `json:"domain"`
	Email               string `json:"email"`
	ExpectedBuildCommit string `json:"expected_build_commit"`
}

type IssueMailHostCertificateResponse struct {
	Issued    bool      `json:"issued"`
	ExpiresAt time.Time `json:"expires_at"`
	// Staged: the certificate was published while no mail service was
	// installed, so nothing serves it yet; the mail profile install selects
	// it. False when it was applied to the running mail services (additive).
	Staged bool `json:"staged,omitempty"`
	// ErrorCode / ClockSkewSeconds: CertificateClockSkewErrorCode when the
	// issued leaf is not valid yet by this server's clock (additive).
	ErrorCode        string `json:"error_code,omitempty"`
	ClockSkewSeconds int    `json:"clock_skew_seconds,omitempty"`
	// ErrorReason / ChallengeAddress go with the certificate issue causes
	// below (additive, Bag 1).
	ErrorReason      string `json:"error_reason,omitempty"`
	ChallengeAddress string `json:"challenge_address,omitempty"`
	Error            string `json:"error,omitempty"`
}

// CertificateClockSkewErrorCode: a certificate the setup issued is not valid
// yet by this server's clock (the clock is behind the authority's). Shared by
// every certificate the setup issues (Beta-1 third re-run N2/N4).
const CertificateClockSkewErrorCode = "certificate_clock_skew"

// Why certbot could not obtain a certificate, read from its own output (Bag 1,
// 16 Dec 2026). Shared by every certificate the setup issues. Only these
// closed values cross the RPC; certbot's text stays in the Agent's error.
//
//   - NameUnresolved: the authority found no usable DNS answer for the name.
//   - ChallengeFailed: the authority reached an address for the name but
//     did not get the check over HTTP (port 80); ChallengeAddress is that
//     address when certbot printed it.
//   - AuthorityUnreachable: this server could not reach the authority.
//   - AuthorityRefused: the authority refused the order; ErrorReason is one
//     of the CertificateRefused* values.
//
// Anything else carries no code: the cause is not known.
// Sertifika neden alinamadi: certbot ciktisindan okunan kapali degerler.
const (
	CertificateNameUnresolvedErrorCode       = "certificate_name_unresolved"
	CertificateChallengeFailedErrorCode      = "certificate_challenge_failed"
	CertificateAuthorityUnreachableErrorCode = "certificate_authority_unreachable"
	CertificateAuthorityRefusedErrorCode     = "certificate_authority_refused"

	CertificateRefusedRateLimited  = "rate_limited"
	CertificateRefusedCAA          = "caa"
	CertificateRefusedRejectedName = "rejected_name"
	CertificateRefusedContact      = "contact"
)

type MailHostCertificateStatusRequest struct {
	Domain string `json:"domain"`
}

type MailHostCertificateStatusResponse struct {
	Ready        bool      `json:"ready"`
	Domain       string    `json:"domain"`
	ExpiresAt    time.Time `json:"expires_at"`
	RenewalReady bool      `json:"renewal_ready"`
	Error        string    `json:"error,omitempty"`
}
