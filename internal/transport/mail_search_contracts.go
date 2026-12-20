package transport

// A search index for the text of messages in mailboxes (21 Dec 2026). The
// mail store keeps the index itself, in its own native settings; CelikPanel
// turns it on or off server-wide and indexes the mail that was there before,
// one mailbox at a time. A search in a mailbox that is not indexed yet still
// answers correctly, only slowly.
//
// İleti içinde arama: posta deposunun kendi dizini. Sunucu geneli açılır ya
// da kapanır; var olan posta arka planda kutu kutu dizine eklenir.

// MailSearch states (MailSearchStatus.State).
const (
	// MailSearchUnsupported: this server's mail store cannot keep the index
	// (Code says why); nothing can be turned on.
	MailSearchUnsupported = "unsupported"
	// MailSearchOff: CelikPanel's settings say off, or there are none and the
	// mail store does not search from an index.
	MailSearchOff = "off"
	// MailSearchOn: CelikPanel's settings are in place and unchanged.
	MailSearchOn = "on"
	// MailSearchOutside: the mail store searches from an index by settings
	// CelikPanel did not write (for example a package installed by hand).
	MailSearchOutside = "outside"
	// MailSearchEdited: CelikPanel's settings file was changed on the server;
	// it is kept and never overwritten.
	MailSearchEdited = "edited"
	// MailSearchUnknown: the server's settings could not be read just now.
	MailSearchUnknown = "unknown"
)

// Failure kinds (D-024), the same words the mail copy uses.
const (
	MailSearchVerifiedFailure = "verified_failure"
	MailSearchPrerequisite    = "prerequisite"
	MailSearchUnknownResult   = "unknown"
)

// Reason codes. The screen turns each into the reason, who acts and the next
// step; the Agent's detail is only a short addition.
const (
	MailSearchCodeNoMailStore    = "MAIL_SEARCH_NO_MAIL_STORE"   // prerequisite: no mail store CelikPanel manages
	MailSearchCodeOldMailStore   = "MAIL_SEARCH_OLD_MAIL_STORE"  // prerequisite: the mail store's version cannot (Dovecot 2.3)
	MailSearchCodeNoPackage      = "MAIL_SEARCH_NO_PACKAGE"      // prerequisite: the distribution offers no index package
	MailSearchCodeUpdateFirst    = "MAIL_SEARCH_UPDATE_FIRST"    // prerequisite: the package's version is not the mail store's
	MailSearchCodeEdited         = "MAIL_SEARCH_EDITED"          // prerequisite: the settings file is the administrator's
	MailSearchCodeBusy           = "MAIL_SEARCH_BUSY"            // prerequisite: another change of the mail settings runs
	MailSearchCodeInvalid        = "MAIL_SEARCH_INVALID"         // verified failure: the request was not valid
	MailSearchCodeInstallFailed  = "MAIL_SEARCH_INSTALL_FAILED"  // verified failure: the package manager refused
	MailSearchCodeRefused        = "MAIL_SEARCH_REFUSED"         // verified failure: the mail store refused the settings (put back)
	MailSearchCodeReloadFailed   = "MAIL_SEARCH_RELOAD_FAILED"   // verified failure: the mail store did not reload
	MailSearchCodeReloadUnknown  = "MAIL_SEARCH_RELOAD_UNKNOWN"  // unknown: whether the mail store reloaded is not known
	MailSearchCodeNotOn          = "MAIL_SEARCH_NOT_ON"          // prerequisite: a mailbox was sent for indexing while it is off
	MailSearchCodeDiskLow        = "MAIL_SEARCH_DISK_LOW"        // prerequisite: the disk came near full
	MailSearchCodeMailboxUnknown = "MAIL_SEARCH_MAILBOX_UNKNOWN" // prerequisite: the mail store does not know the mailbox
	MailSearchCodeIndexFailed    = "MAIL_SEARCH_INDEX_FAILED"    // verified failure: the mail store's tool ended with an error
	MailSearchCodeStopped        = "MAIL_SEARCH_STOPPED"         // the administrator pressed Stop
	MailSearchCodeTimeLimit      = "MAIL_SEARCH_TIME_LIMIT"      // unknown: one mailbox reached its upper time
	MailSearchCodeInterrupted    = "MAIL_SEARCH_INTERRUPTED"     // unknown: the run ended without an answer
	MailSearchCodeUnreadable     = "MAIL_SEARCH_UNREADABLE"      // unknown: the server's settings could not be read
)

// MailSearchClassOf is the D-024 kind of a reason code ("" for none or a Stop).
func MailSearchClassOf(code string) string {
	switch code {
	case "", MailSearchCodeStopped:
		return ""
	case MailSearchCodeNoMailStore, MailSearchCodeOldMailStore, MailSearchCodeNoPackage, MailSearchCodeUpdateFirst,
		MailSearchCodeEdited, MailSearchCodeBusy, MailSearchCodeNotOn, MailSearchCodeDiskLow, MailSearchCodeMailboxUnknown:
		return MailSearchPrerequisite
	case MailSearchCodeInvalid, MailSearchCodeInstallFailed, MailSearchCodeRefused, MailSearchCodeReloadFailed,
		MailSearchCodeIndexFailed:
		return MailSearchVerifiedFailure
	}
	return MailSearchUnknownResult
}

// MailSearchStatus is what the server holds now (read only).
type MailSearchStatus struct {
	State string `json:"state"`
	// Code: why it is unsupported, or why the state could not be read.
	Code string `json:"code,omitempty"`
	// Detail is one short line for the administrator (a program's own words
	// or the file kept); never a mailbox's address.
	Detail string `json:"detail,omitempty"`
	// PackageInstalled: the mail store's index package is on the server
	// (it stays when the index is turned off).
	PackageInstalled bool `json:"package_installed"`
	// Store names the mail store and its version, for the administrator.
	Store string `json:"store,omitempty"`
}

// MailSearchPackageRequest installs the index package when it is missing.
type MailSearchPackageRequest struct {
	ExpectedBuildCommit string `json:"expected_build_commit"`
}

// MailSearchApplyRequest writes CelikPanel's settings: on or off.
type MailSearchApplyRequest struct {
	ExpectedBuildCommit string `json:"expected_build_commit"`
	Enabled             bool   `json:"enabled"`
}

// MailSearchApplyResponse answers the package step or the settings step.
type MailSearchApplyResponse struct {
	Applied bool     `json:"applied"`
	Changed bool     `json:"changed"`
	State   string   `json:"state,omitempty"`
	Code    string   `json:"code,omitempty"`
	Class   string   `json:"class,omitempty"`
	Error   string   `json:"error,omitempty"`
	Steps   []string `json:"steps,omitempty"`
}

// MailSearchMailboxRequest indexes one mailbox's existing mail, or with Remove
// deletes its index files (they can be rebuilt; no message is touched).
type MailSearchMailboxRequest struct {
	ExpectedBuildCommit string `json:"expected_build_commit"`
	Address             string `json:"address"`
	Remove              bool   `json:"remove,omitempty"`
}

// MailSearchMailboxResponse is how one mailbox ended. Done: the mailbox is
// indexed (or its index removed). Otherwise Code says why it did not end.
type MailSearchMailboxResponse struct {
	Done   bool   `json:"done"`
	Code   string `json:"code,omitempty"`
	Class  string `json:"class,omitempty"`
	Detail string `json:"detail,omitempty"`
	// Seconds the mail store's tool ran.
	Seconds int64 `json:"seconds,omitempty"`
}

// MailSearchStopRequest stops the mailbox being indexed now, if any.
type MailSearchStopRequest struct {
	ExpectedBuildCommit string `json:"expected_build_commit"`
}

// MailSearchStopResponse says whether a mailbox was being indexed.
type MailSearchStopResponse struct {
	Stopped bool `json:"stopped"`
}

// MailSearchDiskFloorBytes is what the indexing leaves free on the disk that
// keeps the mail: the copy tool's floor (two gibibytes).
const MailSearchDiskFloorBytes = 2 << 30
