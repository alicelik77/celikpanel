package transport

const (
	AgentCapabilitySystemUpdateV1        = "system_update_v1"
	AgentCapabilitySystemUpdateAbandonV1 = "system_update_abandon_v1"
)

// The base V1 capability is exposed only through Agent.CheckSystemUpdate,
// Agent.StartSystemUpdate, and Agent.SystemUpdateStatus. The independently
// negotiated abandon capability adds Agent.AbandonSystemUpdate. There is
// intentionally no generic download or command RPC.
//
// Security-sensitive integers stay canonical decimal strings so browser
// clients never round them through IEEE-754 numbers.
type SystemUpdateCheckResponse struct {
	Supported           bool   `json:"supported"`
	Available           bool   `json:"available"`
	CurrentVersion      string `json:"current_version"`
	CurrentCommit       string `json:"current_commit"`
	TargetVersion       string `json:"target_version,omitempty"`
	TargetCommit        string `json:"target_commit,omitempty"`
	TargetSequence      string `json:"target_sequence,omitempty"`
	TargetOS            string `json:"target_os,omitempty"`
	TargetArch          string `json:"target_arch,omitempty"`
	TargetArchiveSHA256 string `json:"target_archive_sha256,omitempty"`
	TargetArchiveSize   string `json:"target_archive_size,omitempty"`
	PublishedAt         string `json:"published_at,omitempty"`
	Error               string `json:"error,omitempty"`
	// ErrorReason is the closed cause of a release read that failed
	// (SystemUpdateCheckReason*). Empty: an older Agent, or a failure that is
	// none of them; the Panel then keeps its earlier words.
	ErrorReason string `json:"error_reason,omitempty"`
}

// The closed causes of a failed release read (beta bag, alpha.171
// pre-candidate: an unreachable release server was reported as a signed-update
// trust problem). Only the trust cause is about the server's update trust.
// Sürüm okumasının kapalı nedenleri; yalnız trust_failed güvenle ilgilidir.
const (
	SystemUpdateCheckReasonNameNotResolved = "name_not_resolved"
	SystemUpdateCheckReasonUnreachable     = "unreachable"
	SystemUpdateCheckReasonTLSFailed       = "tls_failed"
	SystemUpdateCheckReasonServerError     = "server_error"
	SystemUpdateCheckReasonTrustFailed     = "trust_failed"
)

// The request intentionally has no URL, path, command, argument, or
// environment field. Every value must match a freshly verified manifest.
type SystemUpdateStartRequest struct {
	RequestID              string `json:"request_id"`
	TargetVersion          string `json:"target_version"`
	TargetCommit           string `json:"target_commit"`
	TargetSequence         string `json:"target_sequence"`
	TargetOS               string `json:"target_os"`
	TargetArch             string `json:"target_arch"`
	TargetArchiveSHA256    string `json:"target_archive_sha256"`
	TargetArchiveSize      string `json:"target_archive_size"`
	ExpectedCurrentVersion string `json:"expected_current_version"`
	ExpectedCurrentCommit  string `json:"expected_current_commit"`
}

type SystemUpdateStartResponse struct {
	Accepted bool   `json:"accepted"`
	Status   string `json:"status,omitempty"`
	Error    string `json:"error,omitempty"`
	// Reason names a refused start's host cause with one of the stable
	// HostMutationReason* codes when the agent knows it (for example
	// package_manager_active), as ServiceMutationResponse.Reason does. Empty
	// for every other refusal and from an agent that predates it. Additive.
	// Reason, reddedilen başlatmanın bilinen ana makine nedenidir; eklemelidir.
	Reason string `json:"reason,omitempty"`
}

// Abandon carries the exact same immutable identity as Start. The agent uses
// it to publish a durable negative receipt before the browser may conclude
// that an authorized start was never accepted.
type SystemUpdateAbandonRequest = SystemUpdateStartRequest

// SystemUpdateAbandonedError is the Error of the agent's durable negative
// receipt (status failed): nothing exists for that request id and a later
// start with it is refused. alpha.150 fourth fix round: the panel reads it to
// tell the browser that an abandon answered with the receipt, not with an
// attempt that ran.
// Olumsuz makbuzun hata metni: bu kimlikle hiçbir şey yok, sonraki başlatma reddedilir.
const SystemUpdateAbandonedError = "system update start was authoritatively abandoned before acceptance"

type SystemUpdateStatusRequest struct {
	RequestID string `json:"request_id"`
}

type SystemUpdateStatusResponse struct {
	Found               bool   `json:"found"`
	RequestID           string `json:"request_id,omitempty"`
	Status              string `json:"status,omitempty"`
	TargetVersion       string `json:"target_version,omitempty"`
	TargetCommit        string `json:"target_commit,omitempty"`
	TargetSequence      string `json:"target_sequence,omitempty"`
	TargetOS            string `json:"target_os,omitempty"`
	TargetArch          string `json:"target_arch,omitempty"`
	TargetArchiveSHA256 string `json:"target_archive_sha256,omitempty"`
	TargetArchiveSize   string `json:"target_archive_size,omitempty"`
	CreatedAt           string `json:"created_at,omitempty"`
	UpdatedAt           string `json:"updated_at,omitempty"`
	Error               string `json:"error,omitempty"`
	// Additive (2026-10-16): where the reviewed updater is, read by the Agent
	// from what the updater already writes (cmd/agent
	// system_update_progress_linux.go). Best effort and never an input to
	// admission, recovery or the status above; empty when it was not read.
	// DownloadedBytes is the size of the archive the installer is writing,
	// DownloadedAt the moment it reached the signed size, and VerifiedAt the
	// moment the installer published this request's release floor, which it
	// does only after the signature, the archive's size and SHA-256 and the
	// extracted files' checksums were verified. Times are RFC 3339 UTC on the
	// server's clock.
	// Eklemeli: guncelleyicinin yazdiklarindan okunan ilerleme; karar girdisi degildir.
	DownloadedBytes string `json:"downloaded_bytes,omitempty"`
	DownloadedAt    string `json:"downloaded_at,omitempty"`
	VerifiedAt      string `json:"verified_at,omitempty"`
	// NothingOpen is additive (26 Dec 2026), for a failed request only: its
	// worker has ended, no release transaction exists on the server and the
	// server's recovery never took the request over, so nothing follows it. It
	// is said only when all three were read; absent means not known. It is
	// guidance for the update page, never an input to admission or recovery.
	// NothingOpen: başarısız isteği sürdürecek hiçbir işlem yok; yalnız okunduğunda söylenir.
	NothingOpen bool `json:"nothing_open,omitempty"`
}
