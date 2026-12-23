package transport

// The nightly copies of mailboxes on the server itself (23 Dec 2026, design
// "Mail backup", slice 1). The Agent makes one copy of one mailbox at a time
// in a root-only folder beside the mailboxes; the Panel decides when, for
// which mailbox and how many are kept.
//
// One copy is made in two calls, so that a mailbox deleted, or deleted and
// made again under the same address, while its copy is being made never
// leaves a mixed copy: MailNightMakeV1 makes it under a hidden name, the
// Panel looks whether the very same account still exists, and
// MailNightFinishV1 gives it its name or throws it away.
//
// Posta kutularının sunucudaki gecelik kopyaları: Ajan her seferinde tek
// kutunun kopyasını yapar; ne zaman ve kaç tane saklanacağını Panel söyler.

const (
	// MailNightKeep: how many nights are kept.
	MailNightKeepDefault = 14
	MailNightKeepMin     = 3
	MailNightKeepMax     = 60
	// MailNightNewestKept: the newest copies of a mailbox the disk floor
	// never takes.
	MailNightNewestKept = 3
	// MailNightPressedKept: how many copies made with the button are kept
	// beside the nights.
	MailNightPressedKept = 3
	// MailNightDiskFloorBytes is the free space below which old copies go and
	// no new one is made (the copy tool's floor).
	MailNightDiskFloorBytes = MailSearchDiskFloorBytes
	// The file system's free file numbers have a floor too: one in
	// MailNightFilesFloorShare must be free, but never more than
	// MailNightFilesFloorMost are asked for. A file system that names no
	// number (btrfs) is not asked.
	MailNightFilesFloorShare = 20
	MailNightFilesFloorMost  = 1_000_000
	// MailNightPressAgainSeconds: a mailbox copied by a press is not copied
	// by another press for so long.
	MailNightPressAgainSeconds = 3600
)

// How a copy was started.
const (
	MailNightKindNight   = "night"
	MailNightKindPressed = "now"
)

// Why no copy was made.
const (
	MailNightCodeInvalid       = "invalid"
	MailNightCodeBusy          = "busy"
	MailNightCodeUnsupported   = "store_unsupported"
	MailNightCodeOtherDisk     = "other_file_system"
	MailNightCodeNoHardLinks   = "no_hard_links"
	MailNightCodeFolderMissing = "folder_missing"
	MailNightCodeUnsafeFolder  = "unsafe_folder"
	MailNightCodeDiskLow       = "disk_low"
	MailNightCodeFilesLow      = "files_low"
	MailNightCodeOtherMailbox  = "other_mailbox"
	MailNightCodeMailboxBusy   = "mailbox_busy"
	MailNightCodeTooMany       = "too_many_messages"
	MailNightCodeTooManyDirs   = "too_many_folders"
	MailNightCodeTimeLimit     = "time_limit"
	MailNightCodeFailed        = "copy_failed"
	MailNightCodeUnanswered    = "unanswered"
)

// The three classes of D-024.
const (
	MailNightClassFailed       = "failed"
	MailNightClassPrerequisite = "prerequisite"
	MailNightClassUnknown      = "unknown"
)

// MailNightClassOf: a verified failure, a missing prerequisite somebody can
// provide, or a result that is not known.
func MailNightClassOf(code string) string {
	switch code {
	case "":
		return ""
	case MailNightCodeUnanswered:
		return MailNightClassUnknown
	case MailNightCodeUnsupported, MailNightCodeOtherDisk, MailNightCodeNoHardLinks, MailNightCodeFolderMissing,
		MailNightCodeUnsafeFolder, MailNightCodeDiskLow, MailNightCodeFilesLow, MailNightCodeOtherMailbox,
		MailNightCodeBusy, MailNightCodeMailboxBusy:
		return MailNightClassPrerequisite
	}
	return MailNightClassFailed
}

// MailNightServerWide: a reason that holds for every mailbox of the server,
// so the pass stops instead of asking for each one.
func MailNightServerWide(code string) bool {
	return code == MailNightCodeUnsupported || code == MailNightCodeNoHardLinks || MailNightDiskShort(code)
}

// MailNightDiskShort: the disk is nearly full, in bytes or in file numbers.
func MailNightDiskShort(code string) bool {
	return code == MailNightCodeDiskLow || code == MailNightCodeFilesLow
}

// MailNightRecovery is a mailbox's recovery address as the Panel holds it.
type MailNightRecovery struct {
	Address     string `json:"address"`
	Lang        string `json:"lang,omitempty"`
	ConfirmedAt string `json:"confirmed_at,omitempty"`
}

// MailNightReply is a mailbox's out-of-office reply as the Panel holds it.
type MailNightReply struct {
	Enabled      bool     `json:"enabled"`
	Subject      string   `json:"subject"`
	Message      string   `json:"message"`
	StartDate    string   `json:"start_date,omitempty"`
	EndDate      string   `json:"end_date,omitempty"`
	IntervalDays int      `json:"interval_days"`
	Addresses    []string `json:"addresses,omitempty"`
}

// MailNightAccount is what the Panel holds about a mailbox and the mailbox
// folder does not: enough to make the mailbox again. It is written into the
// copy (account.json, readable by root only) and nowhere else; it is never
// logged and no answer carries it back.
type MailNightAccount struct {
	Address       string   `json:"address"`
	PasswordHash  string   `json:"password_hash"`
	QuotaMB       int      `json:"quota_mb"`
	CreatedAt     string   `json:"created_at,omitempty"`
	ForwardTo     []string `json:"forward_to,omitempty"`
	KeepInMailbox bool     `json:"keep_in_mailbox,omitempty"`
	// CatchAll: the domain's mail for addresses that do not exist goes to
	// this mailbox.
	CatchAll    bool               `json:"catch_all,omitempty"`
	Recovery    *MailNightRecovery `json:"recovery,omitempty"`
	OutOfOffice *MailNightReply    `json:"out_of_office,omitempty"`
}

// MailNightMakeRequest makes one copy of one mailbox under a hidden name.
type MailNightMakeRequest struct {
	ExpectedBuildCommit string           `json:"expected_build_commit"`
	DomainID            int              `json:"domain_id"`
	AccountID           int              `json:"account_id"`
	Kind                string           `json:"kind"`
	Account             MailNightAccount `json:"account"`
}

// MailNightEvicted: a mailbox that lost old copies to the disk floor.
type MailNightEvicted struct {
	AccountID int `json:"account_id"`
	MailNightHeld
}

// MailNightHeld is what copies one mailbox has.
type MailNightHeld struct {
	Copies   int    `json:"copies"`
	NewestAt string `json:"newest_at,omitempty"`
	OldestAt string `json:"oldest_at,omitempty"`
	// Bytes is the disk only the copies hold (messages the mailbox no longer
	// has, folder lists and small files); -1 when it was not measured.
	Bytes int64 `json:"bytes"`
}

// MailNightMakeResponse: Token names the copy that is ready, or Code says why
// there is none (nothing of a failed copy stays).
type MailNightMakeResponse struct {
	Token    string `json:"token,omitempty"`
	Messages int    `json:"messages"`
	Folders  int    `json:"folders"`
	// LeftOut: links, pipes, folders and files of another account that lay
	// between the messages; they are not copied.
	LeftOut int `json:"left_out,omitempty"`
	// Webmail: "copied", "none" (no webmail, or this mailbox never used it)
	// or "failed" (the copy holds the mail but not the webmail data).
	Webmail string             `json:"webmail,omitempty"`
	Seconds float64            `json:"seconds"`
	Evicted []MailNightEvicted `json:"evicted,omitempty"`
	Code    string             `json:"code,omitempty"`
	Class   string             `json:"class,omitempty"`
	Detail  string             `json:"detail,omitempty"`
}

const (
	MailNightWebmailCopied = "copied"
	MailNightWebmailNone   = "none"
	MailNightWebmailFailed = "failed"
)

// MailNightFinishRequest keeps the copy that is ready (and lets the ones
// beyond Nights go) or, with Keep false, throws it away.
type MailNightFinishRequest struct {
	ExpectedBuildCommit string `json:"expected_build_commit"`
	DomainID            int    `json:"domain_id"`
	AccountID           int    `json:"account_id"`
	Token               string `json:"token"`
	Keep                bool   `json:"keep"`
	Nights              int    `json:"nights"`
}

type MailNightFinishResponse struct {
	Kept bool `json:"kept"`
	MailNightHeld
	Code   string `json:"code,omitempty"`
	Class  string `json:"class,omitempty"`
	Detail string `json:"detail,omitempty"`
}

// MailNightFloorRequest keeps the disk floor without making a copy: below it
// the oldest copies go, never the newest three of a mailbox.
type MailNightFloorRequest struct {
	ExpectedBuildCommit string `json:"expected_build_commit"`
}

// MailNightFloorResponse: Code is empty when the disk has room (again).
type MailNightFloorResponse struct {
	Evicted []MailNightEvicted `json:"evicted,omitempty"`
	Code    string             `json:"code,omitempty"`
	Class   string             `json:"class,omitempty"`
	Detail  string             `json:"detail,omitempty"`
}

// MailNightThinRequest deletes every copy of one mailbox but the newest: the
// administrator's confirmed press while the disk is nearly full, never the
// pass's own decision. Copies that are not of this mailbox stay.
type MailNightThinRequest struct {
	ExpectedBuildCommit string          `json:"expected_build_commit"`
	DomainID            int             `json:"domain_id"`
	Mailbox             MailBackMailbox `json:"mailbox"`
}

type MailNightThinResponse struct {
	Removed int `json:"removed"`
	MailNightHeld
	Code   string `json:"code,omitempty"`
	Class  string `json:"class,omitempty"`
	Detail string `json:"detail,omitempty"`
}
