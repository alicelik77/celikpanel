package transport

// The remote copies of mailboxes: what the Panel asks of the backup engine
// that runs beside the Agent (23 Dec 2026, design "Mail backup", slice 3).
// Nothing here names a program: the engine has one place in the Agent
// (cmd/agent/mail_engine*.go) and one in internal/enginebridge (D-056).
//
// One run works on one mailbox's store and is followed by reading it. The
// engine has no network: it reaches the store only through the local socket
// the Panel opened for that run, which is named by the run's id. The
// passphrase goes with the request and is given to the engine on its standard
// input: never in a process list, an environment, a file or an answer.
//
// Posta kutularının uzak kopyaları: panelin yedek programından istedikleri.

const (
	// MailEngineSocketDir is where the Panel opens a run's socket, below its
	// data folder: <data>/mail-engine/<run id>/place.sock.
	MailEngineSocketDir  = "mail-engine"
	MailEngineSocketName = "place.sock"
	// MailEngineCheckParts: a weekly check reads one part of so many of
	// everything that is stored, so all of it is read twice a year.
	MailEngineCheckParts = 26
)

// What a run does.
const (
	MailEngineCreate = "create" // make the mailbox's store
	MailEngineSend   = "send"   // add the newest nightly copy
	MailEngineKeep   = "keep"   // check the store, then take old copies away
	MailEngineCheck  = "check"  // check the store and read a part of it, or (part 0) none
	MailEngineFetch  = "fetch"  // bring what the mailbox lacks to this server
)

// Reasons.
const (
	MailEngineCodeMissing      = "engine_missing"
	MailEngineCodeUnsupported  = "engine_unsupported"
	MailEngineCodeNoPackage    = "engine_no_package"
	MailEngineCodeInstall      = "engine_install_failed"
	MailEngineCodeBox          = "engine_box"
	MailEngineCodeMemory       = "engine_memory"
	MailEngineCodeFailed       = "engine_failed"
	MailEngineCodeBusy         = "engine_busy"
	MailEngineCodeNoCopy       = "remote_no_local_copy"
	MailEngineCodeCopyChanged  = "remote_copy_changed"
	MailEngineCodeStoreMissing = "remote_store_missing"
	MailEngineCodeStoreOther   = "remote_store_other"
	MailEngineCodePassphrase   = "remote_passphrase"
	MailEngineCodeLocked       = "remote_store_locked"
	MailEngineCodeDamaged      = "remote_store_damaged"
	MailEngineCodeOtherMailbox = "remote_other_mailbox"
	MailEngineCodeNotNewest    = "remote_not_newest"
	MailEngineCodeForeign      = "remote_foreign_copies"
	MailEngineCodeTooLarge     = "remote_store_too_large"
	MailEngineCodeDisk         = "engine_disk_low"
	MailEngineCodeRemoteGone   = "remote_copy_gone"
	MailEngineCodeTimeLimit    = "remote_time_limit"
	MailEngineCodeStopped      = "remote_stopped"
	MailEngineCodeInterrupted  = "remote_interrupted"
)

// MailEngineClassOf: a verified failure, something missing first, or an
// unknown result (D-024).
func MailEngineClassOf(code string) string {
	switch code {
	case "":
		return ""
	case MailEngineCodeInterrupted, MailEngineCodeStopped, MailEngineCodeTimeLimit:
		return MailNightClassUnknown
	case MailEngineCodeMissing, MailEngineCodeUnsupported, MailEngineCodeNoPackage, MailEngineCodeMemory, MailEngineCodeBusy,
		MailEngineCodeNoCopy, MailEngineCodeStoreMissing, MailEngineCodeStoreOther, MailEngineCodePassphrase, MailEngineCodeLocked,
		MailEngineCodeOtherMailbox, MailEngineCodeRemoteGone, MailEngineCodeForeign, MailEngineCodeNotNewest, MailEngineCodeDisk:
		return MailNightClassPrerequisite
	case MailEngineCodeBox, MailEngineCodeFailed, MailEngineCodeInstall, MailEngineCodeCopyChanged, MailEngineCodeDamaged,
		MailEngineCodeTooLarge:
		return MailNightClassFailed
	}
	return MailBackClassOf(code)
}

// MailEngineState says whether the engine can work on this server.
type MailEngineState struct {
	// Name and Package are what the screen calls it.
	Name      string `json:"name"`
	Package   string `json:"package"`
	Installed bool   `json:"installed"`
	Version   string `json:"version,omitempty"`
	// Available: it can be installed from this system's own packages.
	Available bool   `json:"available"`
	Code      string `json:"code,omitempty"`
	Class     string `json:"class,omitempty"`
	Detail    string `json:"detail,omitempty"`
}

type MailEngineInstallRequest struct {
	ExpectedBuildCommit string `json:"expected_build_commit"`
}

// MailEngineRunRequest starts a run and is answered at once.
type MailEngineRunRequest struct {
	ExpectedBuildCommit string `json:"expected_build_commit"`
	RunID               string `json:"run_id"`
	Work                string `json:"work"`
	DomainID            int    `json:"domain_id"`
	// Mailbox is the living mailbox.
	Mailbox MailBackMailbox `json:"mailbox"`
	// StoreNumber names what this server keeps about the store.
	StoreNumber int64 `json:"store_number"`
	// Server is the name under which this server's copies lie in the store;
	// copies of another name are never taken away.
	Server     string `json:"server"`
	Passphrase string `json:"passphrase"`
	// Adopt (send): the store was there before this server knew of it; its
	// newest copy must be this mailbox's.
	Adopt bool `json:"adopt,omitempty"`
	// Newest (keep): the copy sent just now; nothing is taken away when the
	// store's newest copy is another one.
	Newest     string `json:"newest,omitempty"`
	KeepDaily  int    `json:"keep_daily,omitempty"`
	KeepWeekly int    `json:"keep_weekly,omitempty"`
	// Known (keep): the copies this server sent. One the store holds beside
	// them came from somebody else, and nothing is taken away.
	Known []string `json:"known,omitempty"`
	// Part (check): 1 to MailEngineCheckParts, or 0: the store is checked
	// anew from the place, without reading the mail.
	Part int `json:"part,omitempty"`
	// Copy, At, Kind and BackJob (fetch): which copy, and the job of
	// "Bring mail back" it is fetched for.
	Copy    string `json:"copy,omitempty"`
	At      string `json:"at,omitempty"`
	Kind    string `json:"kind,omitempty"`
	BackJob string `json:"back_job,omitempty"`
}

// MailEngineCopy is one copy in the store.
type MailEngineCopy struct {
	ID    string `json:"id"`
	At    string `json:"at"`
	Kind  string `json:"kind,omitempty"`
	Files int    `json:"files,omitempty"`
	Bytes int64  `json:"bytes,omitempty"`
	// Here: it is of a nightly copy this server has, so this server sent it,
	// also when the answer to that was lost.
	Here bool `json:"here,omitempty"`
}

// MailEngineKnownMost bounds the copies of one store this server knows.
const MailEngineKnownMost = 2000

type MailEngineRunState struct {
	Known bool `json:"known"`
	Ended bool `json:"ended"`
	// Done of Total bytes, when the engine says it.
	Done  int64 `json:"done,omitempty"`
	Total int64 `json:"total,omitempty"`
	// Sent is the copy a send added; Listed says Copies is the whole list of
	// this server's copies in the store, newest first.
	Sent    string           `json:"sent,omitempty"`
	SentAt  string           `json:"sent_at,omitempty"`
	Listed  bool             `json:"listed,omitempty"`
	Copies  []MailEngineCopy `json:"copies,omitempty"`
	Removed int              `json:"removed,omitempty"`
	Code    string           `json:"code,omitempty"`
	Class   string           `json:"class,omitempty"`
	Detail  string           `json:"detail,omitempty"`
}

type MailEngineRunRef struct {
	RunID string `json:"run_id"`
}

type MailEngineStopRequest struct {
	ExpectedBuildCommit string `json:"expected_build_commit"`
	RunID               string `json:"run_id"`
}
