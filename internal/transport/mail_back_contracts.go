package transport

import "regexp"

// Bringing mail back from the nightly copies (23 Dec 2026, design "Mail
// backup", slice 2). One rule: only what is missing comes back. A message of
// the chosen copy is missing when the mailbox has neither its file nor its
// Message-ID now; without a Message-ID the content is compared. Nothing in
// the mailbox is changed, replaced or deleted.
//
// The work is one job in the Agent's memory: MailBackLookV1 starts it and
// compares (one mailbox, or every mailbox of a domain), MailBackMessagesV1
// reads a page of what is missing, MailBackPutV1 brings the chosen messages
// back, MailBackStopV1 ends it. MailBackStatusV1 only reads. When the Agent
// restarts the job is gone and is shown as interrupted; looked at again, only
// what is still missing is left.
//
// Folder names, senders and subjects are the mailbox's own content: data for
// the person who may manage the mailbox, never logged.
//
// Gecelik kopyalardan posta geri getirme: yalnız eksik olan geri gelir;
// kutudaki hiçbir şey değiştirilmez, silinmez.

const (
	MailBackPageMost    = 100
	MailBackMailboxMost = 2000
	MailBackChoiceMost  = 20_000
	MailBackRowMost     = 20_000
)

// The states of a job.
const (
	MailBackWaiting   = "waiting"
	MailBackComparing = "comparing"
	MailBackReady     = "ready"
	MailBackPutting   = "putting"
	MailBackDone      = "done"
	MailBackStopped   = "stopped"
)

// Reasons beside those of the nightly copies (MailNightCode…).
const (
	MailBackCodeGone        = "look_gone"
	MailBackCodeNoCopy      = "no_copy"
	MailBackCodeCopyGone    = "copy_gone"
	MailBackCodeMailboxFull = "mailbox_full"
	MailBackCodeRunning     = "running"
	MailBackCodeBusy        = "server_busy"
	MailBackCodePerson      = "stopped"
	MailBackCodeInterrupted = "interrupted"
	MailBackCodeStoreFailed = "put_failed"
	MailBackCodeUnsupported = "back_unsupported"
)

// MailBackClassOf is the class (D-024) of a reason.
func MailBackClassOf(code string) string {
	switch code {
	case MailBackCodeInterrupted:
		return MailNightClassUnknown
	case MailBackCodeGone, MailBackCodeNoCopy, MailBackCodeCopyGone, MailBackCodeMailboxFull, MailBackCodeRunning, MailBackCodeBusy,
		MailBackCodePerson, MailBackCodeUnsupported:
		return MailNightClassPrerequisite
	}
	return MailNightClassOf(code)
}

var mailBackJobID = regexp.MustCompile(`^[0-9a-f]{32}$`)

// ValidMailBackJobID: a job is named by 128 random bits.
func ValidMailBackJobID(id string) bool { return mailBackJobID.MatchString(id) }

// MailBackMailbox is one living mailbox as the Panel has it.
type MailBackMailbox struct {
	AccountID int    `json:"account_id"`
	Address   string `json:"address"`
}

// MailBackCopiesRequest asks which copies there are to choose from.
type MailBackCopiesRequest struct {
	DomainID  int               `json:"domain_id"`
	Mailboxes []MailBackMailbox `json:"mailboxes"`
}

// MailBackCopy is one choice. For one mailbox it is one copy; for several it
// is a day: the time of the last copy made on it.
type MailBackCopy struct {
	At       string `json:"at"`
	Kind     string `json:"kind,omitempty"`
	Messages int    `json:"messages,omitempty"`
}

type MailBackCopiesResponse struct {
	// Copies, newest first. A copy whose address is not the mailbox's is not
	// among them.
	Copies []MailBackCopy `json:"copies"`
	// Running is the job that is bringing mail back in this domain now.
	Running string `json:"running,omitempty"`
	Code    string `json:"code,omitempty"`
	Class   string `json:"class,omitempty"`
	Detail  string `json:"detail,omitempty"`
}

// MailBackLookRequest compares each mailbox with its newest copy that is not
// newer than Until (RFC 3339).
type MailBackLookRequest struct {
	ExpectedBuildCommit string            `json:"expected_build_commit"`
	JobID               string            `json:"job_id"`
	DomainID            int               `json:"domain_id"`
	Mailboxes           []MailBackMailbox `json:"mailboxes"`
	Until               string            `json:"until"`
}

// MailBackAnswer is the answer of the calls that start or stop something.
type MailBackAnswer struct {
	Accepted bool   `json:"accepted"`
	Chosen   int    `json:"chosen,omitempty"`
	Code     string `json:"code,omitempty"`
	Class    string `json:"class,omitempty"`
	Detail   string `json:"detail,omitempty"`
}

type MailBackStatusRequest struct {
	DomainID int    `json:"domain_id"`
	JobID    string `json:"job_id"`
}

// MailBackFolder is one folder with missing messages; Name "" is the inbox.
type MailBackFolder struct {
	Name    string `json:"name"`
	Missing int    `json:"missing"`
}

// MailBackPart is one mailbox of a job.
type MailBackPart struct {
	AccountID int              `json:"account_id"`
	Address   string           `json:"address"`
	CopyAt    string           `json:"copy_at,omitempty"`
	Missing   int              `json:"missing"`
	Folders   []MailBackFolder `json:"folders,omitempty"`
	Chosen    int              `json:"chosen,omitempty"`
	Restored  int              `json:"restored,omitempty"`
	// Skipped: chosen, but in the mailbox by then, or the same file as
	// another chosen one.
	Skipped     int    `json:"skipped,omitempty"`
	NeededBytes int64  `json:"needed_bytes,omitempty"`
	RoomBytes   int64  `json:"room_bytes,omitempty"`
	Code        string `json:"code,omitempty"`
	Class       string `json:"class,omitempty"`
	Detail      string `json:"detail,omitempty"`
}

type MailBackStatusResponse struct {
	Known bool   `json:"known"`
	State string `json:"state,omitempty"`
	// Done of Total: messages looked at while comparing, brought back while
	// putting.
	Done  int `json:"done,omitempty"`
	Total int `json:"total,omitempty"`
	// Current is the mailbox being worked on.
	Current string `json:"current,omitempty"`
	// More: the list holds the most one job can; what is not in it is found
	// by looking again after these came back.
	More   bool           `json:"more,omitempty"`
	Parts  []MailBackPart `json:"parts,omitempty"`
	Code   string         `json:"code,omitempty"`
	Class  string         `json:"class,omitempty"`
	Detail string         `json:"detail,omitempty"`
}

// MailBackMessagesRequest reads one page of a folder's missing messages, the
// newest first. Part and Folder are places in the status's lists.
type MailBackMessagesRequest struct {
	DomainID int    `json:"domain_id"`
	JobID    string `json:"job_id"`
	Part     int    `json:"part"`
	Folder   int    `json:"folder"`
	From     int    `json:"from"`
	Limit    int    `json:"limit"`
}

// MailBackMessage is who, what and when of one message, never its text.
type MailBackMessage struct {
	Row     int    `json:"row"`
	At      string `json:"at"`
	From    string `json:"from,omitempty"`
	Subject string `json:"subject,omitempty"`
	Bytes   int64  `json:"bytes"`
	// Same: the very same message also lies in an earlier folder of the copy
	// (it was moved while the copy was made); it comes back once. SameAs is
	// that folder's name.
	Same   bool   `json:"same,omitempty"`
	SameAs string `json:"same_as,omitempty"`
}

type MailBackMessagesResponse struct {
	Messages []MailBackMessage `json:"messages"`
	Code     string            `json:"code,omitempty"`
	Class    string            `json:"class,omitempty"`
	Detail   string            `json:"detail,omitempty"`
}

// MailBackChoice is what of one folder is chosen: with All every message but
// Rows, otherwise Rows.
type MailBackChoice struct {
	Part   int   `json:"part"`
	Folder int   `json:"folder"`
	All    bool  `json:"all,omitempty"`
	Rows   []int `json:"rows,omitempty"`
}

type MailBackPutRequest struct {
	ExpectedBuildCommit string           `json:"expected_build_commit"`
	DomainID            int              `json:"domain_id"`
	JobID               string           `json:"job_id"`
	Choices             []MailBackChoice `json:"choices"`
}

type MailBackStopRequest struct {
	ExpectedBuildCommit string `json:"expected_build_commit"`
	DomainID            int    `json:"domain_id"`
	JobID               string `json:"job_id"`
}
