package transport

import (
	"fmt"
	"strings"
)

const (
	MinMailboxPasswordBytes = 8
	MaxMailboxPasswordBytes = 1024
	MaxMailboxQuotaMB       = 1_048_576
	// MailboxNoLimit is the size of a mailbox without a size limit ("no
	// limit" on the screen, 20 Dec 2026): it can grow until the disk is full.
	// Every QuotaMB below carries it with this meaning.
	MailboxNoLimit = 0
)

// ValidMailboxQuotaMB: a mailbox size in MB, or MailboxNoLimit.
func ValidMailboxQuotaMB(quotaMB int) bool {
	return quotaMB >= MailboxNoLimit && quotaMB <= MaxMailboxQuotaMB
}

// MailAccount and MailForwarding are the full-state mail configuration records
// exchanged by panel and agent. Password is request-scoped and must never be
// logged or persisted outside the account creation flow.
type MailAccount struct {
	Email    string `json:"email"`
	Password string `json:"password,omitempty"`
	QuotaMB  int    `json:"quota_mb"`
	// LeftDomainID (alpha.135, additive; Agent.AddMailAccount only): the
	// mailbox's domain record. When it is set and a mail folder for this
	// address is still there with no account (left by a deletion before
	// alpha.135), that folder is first moved into the mail holding folder
	// (left-<id>-<16 hex>, kept 30 days), so the new mailbox starts empty;
	// the answer names it (HeldName). Zero keeps the folder.
	LeftDomainID int `json:"left_domain_id,omitempty"`
}

// MailForwarding is one forwarded address as the Panel wants it, in the
// Panel's own terms (D-056): where the address's mail goes, and whether a
// mailbox of the same address keeps it too. The Agent's one place for the
// mail server's forwarding map turns it into the program's form
// (cmd/agent/mail_forwarding_map.go).
//
// 20 Dec 2026 (additive): Destinations and KeepInMailbox. A Panel of this
// release fills Destinations (one to MaxForwardDestinations addresses) and
// leaves Destination empty, so an Agent from before refuses the request as a
// whole ("exactly one @") instead of writing only part of it. Destination is
// the one target an earlier Panel sent, and the form the Agent's reading of
// its own map gives ("a,b"); Targets reads either.
//
// Bir yönlendirilen adres, panelin istediği biçimde: postanın gideceği
// adresler ve aynı adresteki posta kutusunun da tutup tutmayacağı.
type MailForwarding struct {
	Source       string   `json:"source"`
	Destination  string   `json:"destination,omitempty"`
	Destinations []string `json:"destinations,omitempty"`
	// KeepInMailbox: the source is a mailbox of this server and its mail
	// stays in it as well as going to the destinations. False: the mail goes
	// only to the destinations (the only behaviour before 20 Dec 2026).
	KeepInMailbox bool `json:"keep_in_mailbox,omitempty"`
}

// MaxForwardDestinations is the most addresses one forwarded address goes to.
const MaxForwardDestinations = 20

// Targets are the forwarding's destinations as given: Destinations, or else
// Destination split at commas and white space. Not canonicalized.
func (f MailForwarding) Targets() []string {
	if len(f.Destinations) > 0 {
		return f.Destinations
	}
	return SplitForwardDestinations(f.Destination)
}

// SplitForwardDestinations splits typed or pasted text into its addresses:
// one per line, or separated by spaces, commas or semicolons. Empty pieces
// are dropped; nothing is canonicalized or deduplicated here.
func SplitForwardDestinations(text string) []string {
	return strings.FieldsFunc(text, func(r rune) bool {
		return r == ',' || r == ';' || r == ' ' || r == '\t' || r == '\n' || r == '\r'
	})
}

type MailConfigSyncRequest struct {
	Accounts    []MailAccount    `json:"accounts"`
	Forwardings []MailForwarding `json:"forwardings"`
	Domains     []string         `json:"domains"`
}

type DeleteMailAccountRequest struct {
	Email string `json:"email"`
	// AccountID (alpha.135, additive): the mailbox's panel record. When it
	// is set, the mailbox's stored mail is moved into the mail holding
	// folder (mailbox-<id>-<16 hex>), kept 30 days; zero leaves it where it is
	// (a compensation of a mailbox just made).
	AccountID int `json:"account_id,omitempty"`
}

// UpdateMailPasswordRequest carries a password only for the lifetime of one
// privileged panel-to-agent mutation. Callers must never log or persist the
// NewPassword field.
type UpdateMailPasswordRequest struct {
	ExpectedBuildCommit string `json:"expected_build_commit"`
	Email               string `json:"email"`
	NewPassword         string `json:"new_password"`
}

// DeleteMailDomainRequest identifies one immutable domain deletion. The
// privileged agent independently validates the canonical domain and binds the
// filesystem mutation to the exact panel build that authorized it.
type DeleteMailDomainRequest struct {
	ExpectedBuildCommit string `json:"expected_build_commit"`
	DomainID            int    `json:"domain_id"`
	Domain              string `json:"domain"`
}

// DeleteMailDomainResponse confirms convergence, not merely that this call
// changed bytes. Applied is therefore true on a safe idempotent retry too.
// Quarantined reports whether a current or previous call preserved a Maildir.
type DeleteMailDomainResponse struct {
	Applied     bool `json:"applied"`
	Quarantined bool `json:"quarantined"`
	// QuarantinePath and QuarantineBytes (alpha.134, additive): where the
	// domain's stored mail was moved aside and its size; QuarantineBytes is
	// -1 when the size could not be read. Empty when nothing was kept.
	QuarantinePath  string `json:"quarantine_path,omitempty"`
	QuarantineBytes int64  `json:"quarantine_bytes,omitempty"`
	// QuarantineName (alpha.135, additive): the holding folder's own name,
	// the identifier the Panel's holding record keeps.
	QuarantineName string `json:"quarantine_name,omitempty"`
}

type UpdateMailForwardingRequest struct {
	Forwardings []MailForwarding `json:"forwardings"`
}

type ImportMailAccountRequest struct {
	Email     string `json:"email"`
	CryptHash string `json:"crypt_hash"`
	QuotaMB   int    `json:"quota_mb"`
}

type UpdateMailQuotaRequest struct {
	Email   string `json:"email"`
	QuotaMB int    `json:"quota_mb"`
}

// MailMutationResponse is deliberately not a bare bool. The panel must not
// report success unless the agent explicitly confirms that the complete
// mutation was published.
type MailMutationResponse struct {
	Applied bool `json:"applied"`
	// HeldName and HeldBytes (alpha.135, additive): the holding folder a
	// deleted mailbox's stored mail was moved into (or, for a mailbox made,
	// the folder an earlier deletion had left at its address), and its size
	// (-1 when it could not be read). Empty when there was nothing to hold.
	HeldName  string `json:"held_name,omitempty"`
	HeldBytes int64  `json:"held_bytes,omitempty"`
}

// ValidateMailboxPassword enforces the shared panel/agent wire boundary. The
// length is measured in bytes because that is what doveadm receives. Line
// protocol delimiters are rejected before the password is written to stdin.
func ValidateMailboxPassword(password string) error {
	if len(password) < MinMailboxPasswordBytes || len(password) > MaxMailboxPasswordBytes {
		return fmt.Errorf("mailbox password must be between %d and %d bytes", MinMailboxPasswordBytes, MaxMailboxPasswordBytes)
	}
	if strings.ContainsAny(password, "\r\n\x00") {
		return fmt.Errorf("mailbox password contains an unsupported control character")
	}
	return nil
}

// CanonicalMailAddress accepts the deliberately conservative address syntax
// supported by CelikPanel's Postfix/Dovecot map files. Display names, quoted
// local parts, comments, whitespace and multiple recipients are not accepted.
func CanonicalMailAddress(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if len(raw) == 0 || len(raw) > 254 || strings.Count(raw, "@") != 1 {
		return "", fmt.Errorf("email address must contain exactly one @")
	}
	parts := strings.SplitN(raw, "@", 2)
	local := parts[0]
	domain := strings.ToLower(parts[1])
	if !validMailLocalPart(local) {
		return "", fmt.Errorf("invalid email local part")
	}
	if !validMailDomain(domain) {
		return "", fmt.Errorf("invalid email domain")
	}
	return strings.ToLower(local) + "@" + domain, nil
}

// CanonicalMailboxForDomain accepts a local part or full address, but the
// resulting mailbox must belong to expectedDomain.
func CanonicalMailboxForDomain(raw, expectedDomain string) (string, error) {
	expectedDomain = strings.ToLower(strings.TrimSpace(expectedDomain))
	if !validMailDomain(expectedDomain) {
		return "", fmt.Errorf("invalid managed domain")
	}
	raw = strings.TrimSpace(raw)
	if !strings.Contains(raw, "@") {
		raw += "@" + expectedDomain
	}
	address, err := CanonicalMailAddress(raw)
	if err != nil {
		return "", err
	}
	if !strings.HasSuffix(address, "@"+expectedDomain) {
		return "", fmt.Errorf("mailbox must belong to %s", expectedDomain)
	}
	return address, nil
}

// CanonicalForwardSource validates either a mailbox or Postfix's @domain
// catch-all key. Catch-all keys are generated by the panel, never accepted
// directly from the domain forwarding endpoint.
func CanonicalForwardSource(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if strings.HasPrefix(raw, "@") {
		domain := strings.ToLower(strings.TrimPrefix(raw, "@"))
		if !validMailDomain(domain) {
			return "", fmt.Errorf("invalid catch-all domain")
		}
		return "@" + domain, nil
	}
	return CanonicalMailAddress(raw)
}

func validMailLocalPart(local string) bool {
	if len(local) == 0 || len(local) > 64 || local[0] == '.' || local[len(local)-1] == '.' || strings.Contains(local, "..") {
		return false
	}
	for _, r := range local {
		alnum := r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9'
		if !alnum && r != '.' && r != '_' && r != '-' && r != '+' {
			return false
		}
	}
	return true
}

func validMailDomain(domain string) bool {
	if len(domain) == 0 || len(domain) > 253 || strings.HasPrefix(domain, ".") || strings.HasSuffix(domain, ".") {
		return false
	}
	for _, label := range strings.Split(domain, ".") {
		if len(label) == 0 || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for _, r := range label {
			if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-') {
				return false
			}
		}
	}
	return true
}

type MailQuotaUsage struct {
	Email     string `json:"email"`
	UsedKB    int64  `json:"used_kb"`
	LimitKB   int64  `json:"limit_kb"`
	Available bool   `json:"available"`
}

type MailQuotaStatusRequest struct {
	Emails []string `json:"emails"`
}

type MailQuotaStatusResponse struct {
	PluginEnabled bool             `json:"plugin_enabled"`
	Usages        []MailQuotaUsage `json:"usages"`
}

type MailSNIEntry struct {
	Names    []string `json:"names"`
	CertPath string   `json:"cert_path"`
	KeyPath  string   `json:"key_path"`
}

// DefaultMailTLSCertificatePath is the fixed agent-owned fallback certificate
// published when no trusted per-domain mail certificate is available.
const DefaultMailTLSCertificatePath = "/etc/ssl/celikpanel/_mail/default-cert.pem"

type SecureMailTLSRequest struct {
	ExpectedBuildCommit string         `json:"expected_build_commit"`
	Myhostname          string         `json:"myhostname"`
	SNI                 []MailSNIEntry `json:"sni"`
}

// ReconcileMailTLSMutationRequest binds the mail TLS reconciliation to the
// durable service mutation that authorized it. SecureMailTLSRequest remains
// the legacy lifecycle contract; new multi-service orchestration must use this
// request so the privileged agent can prove lease ownership for the whole
// step.
type ReconcileMailTLSMutationRequest struct {
	ServiceMutationBinding
	ExpectedBuildCommit string         `json:"expected_build_commit"`
	Myhostname          string         `json:"myhostname"`
	SNI                 []MailSNIEntry `json:"sni"`
}

// SyncMailTLSV2Request carries the complete canonical mail TLS snapshot under
// a fresh direct payload-bound mutation. Package/profile operations must
// terminalize before opening this independent lease.
type SyncMailTLSV2Request struct {
	ServiceMutationBinding
	ExpectedBuildCommit string         `json:"expected_build_commit"`
	Myhostname          string         `json:"myhostname"`
	SNI                 []MailSNIEntry `json:"sni"`
}

type SecureMailTLSResponse struct {
	Configured  bool   `json:"configured"`
	DefaultCert string `json:"default_cert"`
	SNICount    int    `json:"sni_count"`
	// HostCertificate: MailHostCertificateManaged or
	// MailHostCertificateDefault after a verified synchronization; empty
	// when unknown (an older Agent, a lost reply). Additive.
	HostCertificate string `json:"host_certificate,omitempty"`
	Detail          string `json:"detail,omitempty"`
	Error           string `json:"error,omitempty"`
}
