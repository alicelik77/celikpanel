package transport

// Finishing a package installation that was cut off (26 December 2026). The
// screens that name such a state offer the button "Finish"; the Agent alone
// says what is unfinished and does the work. Neither request carries a command
// or a package name.
//
// Yarıda kesilen paket kurulumunu tamamlama. Neyin yarım kaldığını yalnız Agent
// söyler; istekler komut ya da paket adı taşımaz.

// The states of UnfinishedPackagesV1.
const (
	// UnfinishedPackagesNone: the package manager was read and nothing is
	// unfinished.
	UnfinishedPackagesNone = "none"
	// UnfinishedPackagesFound: something is unfinished. Packages may be empty:
	// the run was then cut off between two packages.
	UnfinishedPackagesFound = "unfinished"
	// UnfinishedPackagesBusy: a package manager works right now, so nothing
	// was read. Holder names it when it could be named.
	UnfinishedPackagesBusy = "busy"
	// UnfinishedPackagesUnknown: the state could not be read.
	UnfinishedPackagesUnknown = "unknown"
	// UnfinishedPackagesUnsupported: this server's package manager has no
	// such work built (the button is not offered).
	UnfinishedPackagesUnsupported = "unsupported"
)

// UnfinishedPackagesResponse is a reading; it changes nothing.
type UnfinishedPackagesResponse struct {
	State string `json:"state"`
	// Packages are the unfinished packages in the package manager's order.
	Packages []string `json:"packages"`
	// Reinstall are those of them that have to be installed again.
	Reinstall []string              `json:"reinstall"`
	Holder    *PackageManagerHolder `json:"holder,omitempty"`
}

// FinishPackagesRequest asks to finish what is unfinished; the Agent reads
// what that is.
type FinishPackagesRequest struct {
	ServiceMutationBinding
}

// The outcomes of FinishPackagesV1. Finished and Nothing are the good ends;
// Unknown is neither a success nor a failure.
const (
	FinishPackagesFinished    = "finished"
	FinishPackagesNothing     = "nothing"
	FinishPackagesUnfinished  = "still_unfinished"
	FinishPackagesNeedsMore   = "needs_more"
	FinishPackagesBusy        = "busy"
	FinishPackagesNotStarted  = "not_started"
	FinishPackagesUnknown     = "unknown"
	FinishPackagesUnsupported = "unsupported"
)

// FinishPackagesResponse says how the work ended.
type FinishPackagesResponse struct {
	Outcome string `json:"outcome"`
	// Packages were unfinished when the work began, Remaining still are.
	Packages  []string `json:"packages"`
	Remaining []string `json:"remaining"`
	// Added were not installed before: the unfinished packages depend on them,
	// and the run that was cut off had not reached them.
	Added []string `json:"added,omitempty"`
	// Removes and Changes (needs_more): the packages the package manager would
	// have removed, or the installed ones it would have changed.
	Removes []string `json:"removes,omitempty"`
	Changes []string `json:"changes,omitempty"`
	// Held are the components whose program is kept stopped, because it was
	// never set up: installing the component is what opens it.
	Held []string `json:"held,omitempty"`
	// Reason is one bounded line of the package manager, or why the work did
	// not begin.
	Reason string                `json:"reason,omitempty"`
	Holder *PackageManagerHolder `json:"holder,omitempty"`
}
