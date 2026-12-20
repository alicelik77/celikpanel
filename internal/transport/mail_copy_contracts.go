package transport

import (
	"fmt"
	"net/netip"
	"strings"
	"unicode/utf8"
)

// Copying mail from another server (20 Dec 2026, the first part of the
// owner's copy tool). The Agent copies the messages of a mailbox at another
// host, read over IMAP on port 993 with TLS, into the mailbox of the same
// address here, through the mail store's own tool. The old server is only
// ever read: no option, field or code path here asks it to change anything.
//
// The old password travels browser -> Panel -> Agent in request bodies only.
// It is a MailCopySecret: its String, GoString and JSON forms never show it,
// so a log line, a %v of a request or an error that prints one shows
// "[hidden]". The Agent keeps it in memory for one run and clears it after.
//
// Başka sunucudan posta kopyalama: eski sunucu yalnız okunur. Eski parola
// yalnız istek gövdelerinde taşınır; hiçbir yerde saklanmaz ve yazdırılmaz.

// MailCopyPort is the only port the copy reads from: IMAP over TLS.
const MailCopyPort = 993

// Limits of what a request may carry.
const (
	MailCopyMaxHostBytes     = 253
	MailCopyMaxUserBytes     = 320
	MailCopyMaxPasswordBytes = 1024
	MailCopyMaxOwnAddresses  = 64
	MailCopyMaxStatusRuns    = 200
	// MailCopyParallel is how many mailboxes the server copies at a time;
	// the others wait for their turn.
	MailCopyParallel = 2
)

// Run states, as the Panel stores and the screen shows them.
const (
	MailCopyWaiting = "waiting"
	MailCopyCopying = "copying"
	MailCopyDone    = "done"
	MailCopyStopped = "stopped"
)

// Failure kinds (D-024): a verified failure, an unmet prerequisite, an
// unknown result. A run the person stopped carries none of them.
const (
	MailCopyVerifiedFailure = "verified_failure"
	MailCopyPrerequisite    = "prerequisite"
	MailCopyUnknown         = "unknown"
)

// Reason codes. The screen turns each into the reason, who acts and the next
// step; the Agent's detail is only a short addition.
const (
	MailCopyCodeHostInvalid       = "HOST_INVALID"              // prerequisite: not a server name
	MailCopyCodeNameNotFound      = "NAME_NOT_FOUND"            // prerequisite: the name does not resolve
	MailCopyCodeAddressRefused    = "ADDRESS_NOT_ALLOWED"       // prerequisite: private, loopback or this server
	MailCopyCodePortClosed        = "PORT_CLOSED"               // prerequisite: nothing answers on 993
	MailCopyCodeCertMismatch      = "CERTIFICATE_MISMATCH"      // prerequisite: the certificate names other servers
	MailCopyCodeCertExpired       = "CERTIFICATE_EXPIRED"       // prerequisite
	MailCopyCodeCertNotTrusted    = "CERTIFICATE_NOT_TRUSTED"   // prerequisite: self-signed or unknown issuer
	MailCopyCodeTLSFailed         = "TLS_FAILED"                // prerequisite: no TLS on 993
	MailCopyCodeNotIMAP           = "NOT_IMAP"                  // prerequisite: the answer is not an IMAP server's
	MailCopyCodeSignInRefused     = "SIGN_IN_REFUSED"           // verified failure: wrong user name or password
	MailCopyCodeSignInUnavailable = "SIGN_IN_UNAVAILABLE"       // unknown: the old server could not check it now
	MailCopyCodeTooSmall          = "MAILBOX_TOO_SMALL"         // prerequisite: raise its size, then start again
	MailCopyCodeStoreUnsupported  = "MAIL_STORE_UNSUPPORTED"    // prerequisite: this server's mail store cannot copy
	MailCopyCodeMailboxUnknown    = "MAILBOX_UNKNOWN"           // prerequisite: the mailbox is not on this server
	MailCopyCodeLayoutUnsupported = "FOLDER_LAYOUT_UNSUPPORTED" // prerequisite: the old server's folder naming
	MailCopyCodeBusy              = "ALREADY_COPYING"           // a run for this mailbox is waiting or copying
	MailCopyCodeInterrupted       = "INTERRUPTED"               // unknown: start it again
	MailCopyCodeTimeLimit         = "TIME_LIMIT"                // unknown: the run reached its upper time
	MailCopyCodeOldServerLost     = "OLD_SERVER_LOST"           // unknown: the old server closed the connection
	MailCopyCodeRefusedCommand    = "COMMAND_REFUSED"           // unknown: the guard refused a command (nothing written)
	MailCopyCodeCopyFailed        = "COPY_FAILED"               // unknown: the copy tool ended with an error
	MailCopyCodeStoppedByPerson   = "STOPPED_BY_PERSON"         // the person pressed Stop
	MailCopyCodeSizeUnreadable    = "MAILBOX_SIZE_UNREADABLE"   // prerequisite: the mailbox's size or limit could not be read here
	MailCopyCodeDiskLow           = "DISK_NEARLY_FULL"          // prerequisite: the copy would fill the server's disk
	MailCopyCodeServerBusy        = "SERVER_BUSY"               // unknown: the Agent was busy with other checks
	// A done run whose old mailbox changed while it was copied, twice: what
	// arrived meanwhile may not be here yet; copying again later copies it.
	MailCopyCodeChangedDuringCopy = "OLD_CHANGED_DURING_COPY"
	// The Panel's own refusal of a Start line: the mailbox was copied
	// before, and copying again (which also deletes here what was deleted at
	// the old server since) was not confirmed. Nothing starts for it.
	MailCopyCodeAgainUnconfirmed = "COPY_AGAIN_NOT_CONFIRMED"
)

// MailCopyClassOf is the D-024 kind of a reason code ("" for a run the person
// stopped).
func MailCopyClassOf(code string) string {
	switch code {
	case MailCopyCodeSignInRefused:
		return MailCopyVerifiedFailure
	case MailCopyCodeHostInvalid, MailCopyCodeNameNotFound, MailCopyCodeAddressRefused, MailCopyCodePortClosed,
		MailCopyCodeCertMismatch, MailCopyCodeCertExpired, MailCopyCodeCertNotTrusted, MailCopyCodeTLSFailed,
		MailCopyCodeNotIMAP, MailCopyCodeTooSmall, MailCopyCodeStoreUnsupported, MailCopyCodeMailboxUnknown,
		MailCopyCodeLayoutUnsupported, MailCopyCodeBusy, MailCopyCodeSizeUnreadable, MailCopyCodeDiskLow,
		MailCopyCodeAgainUnconfirmed:
		return MailCopyPrerequisite
	case MailCopyCodeStoppedByPerson, MailCopyCodeChangedDuringCopy, "":
		return ""
	}
	return MailCopyUnknown
}

// MailCopySecret is a password that is never shown: its text forms are
// "[hidden]". Gob carries its bytes.
type MailCopySecret []byte

func (MailCopySecret) String() string   { return "[hidden]" }
func (MailCopySecret) GoString() string { return "[hidden]" }

// MarshalJSON never writes the password.
func (MailCopySecret) MarshalJSON() ([]byte, error) { return []byte(`"[hidden]"`), nil }

// Clear overwrites the password's bytes.
func (s MailCopySecret) Clear() {
	for i := range s {
		s[i] = 0
	}
}

// MailCopyTarget is one mailbox here and how to sign in at the old server.
// Address is the mailbox here, taken by the Panel from its own record of the
// mailbox (never from request text); for a Check of a mailbox that does not
// exist yet it is the address the person typed, canonical and within the
// domain, with Exists false and QuotaMB the size it will be created with
// (MailboxNoLimit: no size limit).
// OldUser is the user name at the old server ("" = the address).
type MailCopyTarget struct {
	Address  string         `json:"address"`
	Exists   bool           `json:"exists"`
	QuotaMB  int            `json:"quota_mb"`
	OldUser  string         `json:"old_user"`
	Password MailCopySecret `json:"password"`
}

// MailCopyCheckRequest is Agent.CheckMailCopyV1's request: read only, at the
// old server and here.
type MailCopyCheckRequest struct {
	ExpectedBuildCommit string         `json:"expected_build_commit"`
	Host                string         `json:"host"`
	OwnAddresses        []string       `json:"own_addresses"`
	Target              MailCopyTarget `json:"target"`
}

// MailCopyCheckResponse: SignedIn with the counts, or Code with its kind.
// CertNames are the names the old server's certificate holds (for a
// certificate that names other servers). Bytes is the size of every message
// at the old server; NeededBytes what a copy would add here (messages whose
// Message-ID is not here yet, and every message without one); HereRoomBytes
// what may still be copied in: the smaller of the mailbox's room (its limit
// less a margin that keeps new mail accepted, less what it holds; none
// without a limit) and the disk's room (the free space above a floor);
// HereDiskRoomBytes the disk's room alone; Fits when NeededBytes is within
// HereRoomBytes. RoomReason, when it does not fit, says which room is too
// small: MailCopyRoomDisk when the disk cannot take it (whatever the
// mailbox's size), otherwise MailCopyRoomMailbox. Folder names the old folder
// a layout refusal is about.
//
// HereDiskRoomBytes and RoomReason were added on 20 Dec 2026 (absent from an
// Agent of an earlier release: zero and "", which the Panel and the screen
// read as "not known" and "the mailbox's size").
type MailCopyCheckResponse struct {
	SignedIn          bool     `json:"signed_in"`
	Class             string   `json:"class,omitempty"`
	Code              string   `json:"code,omitempty"`
	Detail            string   `json:"detail,omitempty"`
	CertNames         []string `json:"cert_names,omitempty"`
	Folder            string   `json:"folder,omitempty"`
	Folders           int      `json:"folders"`
	Messages          int      `json:"messages"`
	Bytes             int64    `json:"bytes"`
	NeededBytes       int64    `json:"needed_bytes"`
	HereUsedBytes     int64    `json:"here_used_bytes"`
	HereLimitBytes    int64    `json:"here_limit_bytes"`
	HereRoomBytes     int64    `json:"here_room_bytes"`
	HereDiskRoomBytes int64    `json:"here_disk_room_bytes,omitempty"`
	Fits              bool     `json:"fits"`
	RoomReason        string   `json:"room_reason,omitempty"`
}

// Which room a copy does not fit in (MailCopyCheckResponse.RoomReason).
const (
	MailCopyRoomMailbox = "mailbox"
	MailCopyRoomDisk    = "disk"
)

// MailCopyStartRequest is Agent.StartMailCopyV1's request: one mailbox, which
// must exist here. RunID is the Panel's id of the run.
type MailCopyStartRequest struct {
	ExpectedBuildCommit string         `json:"expected_build_commit"`
	RunID               string         `json:"run_id"`
	Host                string         `json:"host"`
	OwnAddresses        []string       `json:"own_addresses"`
	Target              MailCopyTarget `json:"target"`
}

// MailCopyStartResponse: Accepted when the run is queued.
type MailCopyStartResponse struct {
	Accepted bool   `json:"accepted"`
	Class    string `json:"class,omitempty"`
	Code     string `json:"code,omitempty"`
	Detail   string `json:"detail,omitempty"`
}

// MailCopyStatusRequest asks for runs by id (read only).
type MailCopyStatusRequest struct {
	RunIDs []string `json:"run_ids"`
}

// MailCopyRunStatus is one run as the Agent knows it. Known false: the Agent
// has no such run (it was restarted): the run's result is unknown.
//
// BytesRead (20 Dec 2026, optional) is how much the copy guard has read from
// the old server so far: it moves while the mail store reads the messages'
// headers too, when MessagesCopied still stands at 0. Absent (an Agent of an
// earlier release, or a run that has not reached the guard) it is 0 and the
// screen shows no amount read.
type MailCopyRunStatus struct {
	RunID          string   `json:"run_id"`
	Known          bool     `json:"known"`
	State          string   `json:"state"`
	FolderIndex    int      `json:"folder_index"`
	FolderTotal    int      `json:"folder_total"`
	MessagesCopied int      `json:"messages_copied"`
	MessagesTotal  int      `json:"messages_total"`
	BytesRead      int64    `json:"bytes_read,omitempty"`
	Class          string   `json:"class,omitempty"`
	Code           string   `json:"code,omitempty"`
	Detail         string   `json:"detail,omitempty"`
	CertNames      []string `json:"cert_names,omitempty"`
	StartedAt      string   `json:"started_at,omitempty"`
	FinishedAt     string   `json:"finished_at,omitempty"`
}

// MailCopyStatusResponse lists the runs asked for, in the order asked.
type MailCopyStatusResponse struct {
	Runs []MailCopyRunStatus `json:"runs"`
}

// MailCopyStopRequest stops runs that are waiting or copying.
type MailCopyStopRequest struct {
	ExpectedBuildCommit string   `json:"expected_build_commit"`
	RunIDs              []string `json:"run_ids"`
}

// MailCopyStopResponse: how many runs were told to stop.
type MailCopyStopResponse struct {
	Stopped int `json:"stopped"`
}

// CanonicalMailCopyHost checks the old server's name as typed: a DNS name of
// at least two labels (letters, digits, hyphens; no address literal), lower
// case, without a trailing dot. The name is what its certificate is checked
// against.
func CanonicalMailCopyHost(raw string) (string, error) {
	host := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(raw), "."))
	if host == "" || len(host) > MailCopyMaxHostBytes {
		return "", fmt.Errorf("the old server's name is empty or too long")
	}
	if _, err := netip.ParseAddr(strings.Trim(host, "[]")); err == nil {
		return "", fmt.Errorf("type the old server's name as its certificate names it, not an address")
	}
	labels := strings.Split(host, ".")
	if len(labels) < 2 {
		return "", fmt.Errorf("the old server's name needs a domain, for example imap.example.com")
	}
	for _, label := range labels {
		if label == "" || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return "", fmt.Errorf("the old server's name is not a valid server name")
		}
		for _, r := range label {
			if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-') {
				return "", fmt.Errorf("the old server's name is not a valid server name")
			}
		}
	}
	if last := labels[len(labels)-1]; strings.Trim(last, "0123456789") == "" {
		return "", fmt.Errorf("the old server's name is not a valid server name")
	}
	return host, nil
}

// ValidateMailCopyTarget checks a target's user name and password as they
// may be sent to the old server: printable UTF-8 without line breaks, NUL or
// other control characters, within the limits.
func ValidateMailCopyTarget(t MailCopyTarget) error {
	if _, err := CanonicalMailAddress(t.Address); err != nil {
		return fmt.Errorf("mailbox address: %w", err)
	}
	if len(t.OldUser) > MailCopyMaxUserBytes || !mailCopyPrintable(t.OldUser) {
		return fmt.Errorf("the user name at the old server is too long or holds a character that cannot be sent")
	}
	if len(t.Password) == 0 || len(t.Password) > MailCopyMaxPasswordBytes || !mailCopyPrintable(string(t.Password)) {
		return fmt.Errorf("the password at the old server is empty, too long or holds a character that cannot be sent")
	}
	// A mailbox to create may have no size limit (MailboxNoLimit).
	if !t.Exists && !ValidMailboxQuotaMB(t.QuotaMB) {
		return fmt.Errorf("the size of the mailbox to create is outside the allowed range")
	}
	return nil
}

// ValidateMailCopyOwnAddresses: at most MailCopyMaxOwnAddresses, each an
// address.
func ValidateMailCopyOwnAddresses(list []string) error {
	if len(list) > MailCopyMaxOwnAddresses {
		return fmt.Errorf("too many own addresses")
	}
	for _, value := range list {
		if _, err := netip.ParseAddr(value); err != nil {
			return fmt.Errorf("own address is not an address")
		}
	}
	return nil
}

// ValidMailCopyRunID: 16 to 64 characters of [a-z0-9-].
func ValidMailCopyRunID(id string) bool {
	if len(id) < 16 || len(id) > 64 {
		return false
	}
	for _, r := range id {
		if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-') {
			return false
		}
	}
	return true
}

func mailCopyPrintable(value string) bool {
	if !utf8.ValidString(value) {
		return false
	}
	for _, r := range value {
		if r < 0x20 || r == 0x7f || (r >= 0x80 && r < 0xa0) {
			return false
		}
	}
	return true
}
