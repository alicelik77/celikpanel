package transport

type DeleteSiteRequest struct {
	ExpectedBuildCommit string `json:"expected_build_commit"`
	SiteID              int    `json:"site_id"`
	SubscriptionID      int    `json:"subscription_id"`
	DomainID            int    `json:"domain_id"`
	Domain              string `json:"domain"`
	Username            string `json:"username"`
	PHPVersion          string `json:"php_version"`
	// SiteHome is retained for rolling RPC compatibility, but the agent
	// derives the authoritative value from Domain (D-053) and rejects a
	// non-empty mismatch.
	SiteHome string `json:"site_home"`
	// CreationID (14 December 2026, D-053): set only when the Panel takes
	// back a creation whose outcome it does not know. The Agent then removes
	// the home and what is keyed by the site's name and account only when the
	// home's root-only mark holds this creation's identity; without it, a
	// home is removed only when its mark holds DomainID.
	CreationID string `json:"creation_id,omitempty"`
	// CheckOnly (14 December 2026, D-053, review S5): the Agent validates
	// the request and proves the home's mark under the deletion's locks, and
	// answers without closing or removing anything: Success when the deletion
	// may go on, NotDeleted when it would refuse. The Panel asks this before
	// it starts a person's deletion, so a refusal changes nothing.
	CheckOnly bool `json:"check_only,omitempty"`
	// WebServer (D-055, A1a, additive) is the web server the site is
	// recorded on (sites.web_server). The Agent writes the site's files with
	// that web server's writer and refuses, with a code, when it is not the
	// one installed. "" is nginx (an older Panel).
	WebServer string `json:"web_server,omitempty"`
}

// Why a person's deletion of a site was refused before anything was closed
// or removed (DeleteSiteResponse.NotDeleted, 14 December 2026, D-053, review
// S5): the folder named after the site exists and is not proved to be any
// site's, so nothing of the site is touched.
const (
	// The folder carries no CelikPanel mark.
	SiteNotDeletedNoMark = SiteHomeKeptNoMark
	// The folder's mark could not be read.
	SiteNotDeletedUnreadable = "unreadable"
	// Review SF6 (14 December 2026): a step of the site still runs (a
	// restore, an update, a scan, a file read), and the deletion does not wait
	// for it; nothing was changed. The deletion is repeated when the step has
	// finished.
	SiteNotDeletedStepRunning = "step_running"
)

// Why a deletion left a site's home (SiteHomeKept.Reason).
const (
	// The folder carries no CelikPanel mark (the owner's own folder).
	SiteHomeKeptNoMark = "no_mark"
	// The folder's mark names another site (a later site of the same name)
	// or another creation.
	SiteHomeKeptOtherSite = "other_site"
)

// SiteNotProved (14 December 2026, D-053, last fix round): the Agent refused
// a step of a site because the folder named after the site is not proved to
// be the site of the request's domain id (its root-only mark). Nothing was
// read or written. The Agent's refusal text starts with this code, followed
// by the reason in brackets (one of the SiteNotProved* reasons below), so
// the Panel classifies it whatever the RPC's answer shape is.
const SiteNotProved = "SITE_NOT_PROVED"

// Why a step of a site was refused (the bracketed reason of SiteNotProved).
const (
	// The request named no domain id (0 or less).
	SiteNotProvedNoIdentity = "no_identity"
	// The name cannot name a site's folder.
	SiteNotProvedName = "name"
	// There is no folder at the site's home.
	SiteNotProvedAbsent = "absent"
	// The folder carries no CelikPanel mark (SiteHomeKeptNoMark).
	SiteNotProvedNoMark = SiteHomeKeptNoMark
	// The folder's mark names another site (SiteHomeKeptOtherSite): an
	// earlier one, or one whose mark this version did not write.
	SiteNotProvedOtherSite = SiteHomeKeptOtherSite
	// The folder's mark names a later site of the same name (a higher
	// domain id than the request's): the request was for an earlier site of
	// that name and is out of date (review minor 7, 14 December 2026).
	SiteNotProvedLaterSite = "later_site"
	// The mark could not be read.
	SiteNotProvedUnreadable = "unreadable"
)

// SiteHomeKept (14 December 2026, D-053): the folder at the site's home is
// not proved this site's, so it, its account and what is keyed by the name
// were left as they are. Folder is a server path, for the administrator only.
type SiteHomeKept struct {
	Reason string `json:"reason"`
	Folder string `json:"folder"`
}

type DeleteSiteResponse struct {
	Success bool   `json:"success"`
	Error   string `json:"error,omitempty"`
	// KeptBackups (alpha.134, additive): the deleted site's backups, which a
	// deletion keeps on purpose: where, how many files, how many bytes. Nil
	// when there are none.
	KeptBackups *KeptBackups `json:"kept_backups,omitempty"`
	// SliceFilesAside (S4 R2a, additive): the site's limits file or drop-in
	// folder the server owner had changed, moved aside under names systemd
	// does not load (the Panel names them in the audit log).
	SliceFilesAside []string `json:"slice_files_aside,omitempty"`
	// HomeKept (14 December 2026): the home was left, and why. Nil when the
	// home was this site's or was already gone.
	HomeKept *SiteHomeKept `json:"home_kept,omitempty"`
	// AccessUnitKept (14 December 2026, review B-M1): the account's file
	// access unit file the server owner had changed, kept; the site's folder
	// was detached and the account's root removed all the same. A server
	// path, for the administrator only.
	AccessUnitKept string `json:"access_unit_kept,omitempty"`
	// NotDeleted (14 December 2026, D-053, review S5): the deletion was
	// refused before anything of the site was closed or removed, and why
	// (SiteNotDeleted*); Folder in HomeKept names the folder for the
	// administrator. Success is false.
	NotDeleted string `json:"not_deleted,omitempty"`
	// Incomplete (14 December 2026, D-053, review S6): why the deletion
	// stopped part way, typed (SiteDeleteIncomplete*); empty for any other
	// incomplete answer, which Error names. Success is false.
	Incomplete string `json:"incomplete,omitempty"`
}

// SiteDeleteIncompleteProcesses: sign-in to the site's account is closed and
// the site no longer answers, but a process of the account could not be
// ended; the account, its files and its access folder are kept, and a second
// deletion goes on from there.
const SiteDeleteIncompleteProcesses = "processes_left"

// KeptBackups describes backup files a deletion left in place.
type KeptBackups struct {
	Path  string `json:"path"`
	Files int    `json:"files"`
	Bytes int64  `json:"bytes"`
	// Unknown: the folder exists but could not be read to the end.
	Unknown bool `json:"unknown,omitempty"`
}
