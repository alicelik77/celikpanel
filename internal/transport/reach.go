package transport

// The reach table (R4a, 2 Dec 2026; internal/sitesandbox/reach.go): what a
// site's account may reach on this server itself. Agent.SyncReachV1 writes
// and loads it from the Panel's records, in its own job, once after each
// Panel start (and by the administrator's Try again); Agent.ReadReachV1
// reads its state without changing anything.

// ReachSiteRecord is one site as the Panel's records hold it: the Agent
// derives the site's account from the domain and proves it by its home, as
// for a site's programs, and puts its uid and Ports in the table.
type ReachSiteRecord struct {
	SubscriptionID int    `json:"subscription_id"`
	DomainID       int    `json:"domain_id"`
	Domain         string `json:"domain"`
	// Ports are the site's programs' recorded ports: a Node.js site's port,
	// its service apps' ports (the second one too) and its runtime apps'.
	Ports []int `json:"ports,omitempty"`
	// NoAccountExpected: the records give this domain no system account (a
	// domain kept with DNS only, or one whose deletion has begun). It never
	// takes an account out: an account the Agent finds is in the table as
	// any site's; only an account that does not exist is not named as a site
	// outside the table (17 December 2026). An earlier Agent ignores it.
	NoAccountExpected bool `json:"no_account_expected,omitempty"`
}

// ReachSyncRequest is Agent.SyncReachV1's request. Install puts the table
// on the server when it is not there yet (the step after the Panel's start
// and Try again); without it only a table already installed is brought up
// to date.
type ReachSyncRequest struct {
	ServiceMutationBinding
	Sites []ReachSiteRecord `json:"sites"`
	// DatabasePorts are the database engines' ports on this server from the
	// records (MariaDB, every PostgreSQL cluster).
	DatabasePorts []int `json:"database_ports"`
	Install       bool  `json:"install"`
	// TurnOn is the administrator's one press on an "off" line (review L-S2
	// decision): what is missing is written again, the unit enabled, the
	// table loaded. An explicit press is the owner's will; safe twice.
	TurnOn bool `json:"turn_on,omitempty"`
}

// ReachHeldRequest is Agent.ReachHeldPortsV1's request (nothing changed).
type ReachHeldRequest struct{}

// ReachHeldPorts are the ports a new program must not be given (review
// A-B2 point 3, A-S6): every TCP port a listener of any account holds now,
// and every port the Agent's reach record gives to a site.
type ReachHeldPorts struct {
	Listening []int  `json:"listening"`
	Recorded  []int  `json:"recorded"`
	Error     string `json:"error,omitempty"`
}

// ReachReadRequest is Agent.ReadReachV1's request (nothing is changed).
type ReachReadRequest struct{}

// The reach table's states (ReachState.State).
const (
	// ReachInPlace: CelikPanel's file and the boot unit are in place and the
	// table is loaded.
	ReachInPlace = "in_place"
	// ReachNotInstalled: the step has not put the table on this server yet,
	// or it could not (LoadError says nft's first line).
	ReachNotInstalled = "not_installed"
	// ReachMissing: it was put in place, but the table is not loaded now
	// (someone ran "nft flush ruleset", or the boot unit did not run).
	ReachMissing = "missing"
	// ReachNotLoadable: the file is there, nft refuses it (LoadError).
	ReachNotLoadable = "not_loadable"
	// ReachTurnedOff: the server's owner turned the boot unit off
	// (systemctl disable, or removed its file: OffReason) AND the table is
	// not loaded; CelikPanel does not load the table again by itself.
	ReachTurnedOff = "turned_off"
	// ReachOffLoaded (fix round, review L-B1): the owner turned the boot unit
	// off (OffReason) but the table is still loaded: its limits hold until
	// the server restarts, and CelikPanel keeps adding the entries of new
	// programs to it meanwhile.
	ReachOffLoaded = "off_loaded"
	// ReachUnsupported: this server has no nft program.
	ReachUnsupported = "unsupported"
)

// The owner's ways of turning the table off (ReachState.OffReason).
const (
	ReachOffDisabled    = "disabled"
	ReachOffUnitRemoved = "unit_removed"
	// ReachOffMasked (third fix round, N-M6): the boot unit or the guard's
	// timer is masked (ReachState.Masked); Turn on again does nothing until
	// the owner unmasks them.
	ReachOffMasked = "masked"
)

// The kind of account that holds a port a start asked for
// (NodeSandboxResult.Holder; fourth fix round, N-M7): never another
// customer's name.
const (
	ReachHolderRoot    = "root"
	ReachHolderService = "service"
	ReachHolderSite    = "site"
	ReachHolderAccount = "account"
)

// ReachRefusedStart is the last program start the Agent refused because the
// program's entry could not be written (review L-S7).
type ReachRefusedStart struct {
	Account string `json:"account"`
	UID     int    `json:"uid"`
	Ports   []int  `json:"ports"`
	// Cause: ReachCauseSet, ReachCauseRecord, ReachCauseKeptFile or
	// ReachCausePortHeld.
	Cause  string `json:"cause"`
	Detail string `json:"detail,omitempty"`
	At     string `json:"at"`
	// Stopped: the program was to stay stopped; its unit was written anyway
	// and the entry is still missing (review L-S5).
	Stopped bool `json:"stopped,omitempty"`
	// Records (third fix round, N-M3): the note of the sync's one-port rule
	// (two records named the port; second boundary review M-4), not of a
	// start: it leaves when the rule gives the site its ports again.
	Records bool `json:"records,omitempty"`
}

// Why a program's entry could not be written.
const (
	ReachCauseSet      = "set"       // the loaded table refused the change
	ReachCauseRecord   = "record"    // the Agent's record or file could not be written
	ReachCauseKeptFile = "kept_file" // the owner's version of CelikPanel's file lacks the entry
	ReachCausePortHeld = "port_held" // another account's program listens on the port
)

// ReachOwnerEntry is one site account's entries in the server owner's file
// as they are loaded (owner_allow).
type ReachOwnerEntry struct {
	Account string `json:"account,omitempty"`
	UID     int    `json:"uid"`
	Ports   []int  `json:"ports"`
}

// ReachSeen is what one site's account tried on this server in the last 24
// hours that the loaded table refused (review L-B2, the sets reach_seen and
// guard_seen; their content is the kernel's and a load of the table empties
// them). Ports the site may use now (its own, or allowed in the owner's file
// since) are left out, so the panel's line leaves when the owner allows them.
type ReachSeen struct {
	Account string `json:"account"`
	UID     int    `json:"uid"`
	// Refused: ports on this server its code tried to reach.
	Refused []int `json:"refused,omitempty"`
	// Dropped: ports its program answered on whose handshake was dropped
	// (not recorded as the site's own).
	Dropped []int `json:"dropped,omitempty"`
	// Ports (second boundary review, B-1): every port of Refused and Dropped
	// with what it is, named by the Agent from the panel's records and the
	// listeners it reads - never from anything the site's code chose. An
	// earlier panel ignores the field.
	Ports []ReachSeenPort `json:"ports,omitempty"`
	// Unlisted (fifth fix round, S-5): the account is in seen_uids (it was
	// refused in the last 24 hours) but neither detail set holds a pair of
	// it, because they were full: the ports are not known.
	Unlisted bool `json:"unlisted,omitempty"`
}

// ReachSeenFull (fifth fix round, S-5): a detail set (reach_seen or
// guard_seen) holds 90 % or more of its size, so new refused pairs may not be
// recorded. Account and UID are the site account holding most of it, Count
// how many of the Total entries are that account's; Size is the set's size.
type ReachSeenFull struct {
	Set     string `json:"set"`
	Account string `json:"account"`
	UID     int    `json:"uid"`
	Count   int    `json:"count"`
	Total   int    `json:"total"`
	Size    int    `json:"size"`
}

// ReachSeenPort is one port a site's code was refused (Way "refused") or
// its program's answer on it dropped (Way "dropped"), with Kind:
//   - ReachPortClosed: on the fixed list refused to every site on purpose
//     (sitesandbox.ReachClosedPorts), one the server's owner may open to one
//     site by an exact entry (sitesandbox.ReachOwnerOpenablePorts);
//   - ReachPortClosedNever (round 5c): closed to every site and opened to a
//     site by nothing in the owner's file (sitesandbox.ReachNeverOpenable:
//     the rest of the fixed list and the panel's configured ports); an
//     earlier panel leaves such a line out;
//   - ReachPortSite: another site's record names it, or another site's
//     account listens on it (Holder is that account);
//   - ReachPortService: root or a system account listens on it;
//   - ReachPortAccount: another account (not a site's) listens on it;
//   - ReachPortNothing: no other record names it and no other account
//     listens on it now.
type ReachSeenPort struct {
	Port   int    `json:"port"`
	Way    string `json:"way"`
	Kind   string `json:"kind"`
	Holder string `json:"holder,omitempty"`
}

// The ways and kinds of ReachSeenPort.
const (
	ReachSeenRefused     = "refused"
	ReachSeenDropped     = "dropped"
	ReachPortClosed      = "closed"
	ReachPortClosedNever = "closed_never"
	ReachPortSite        = "site"
	ReachPortService     = "service"
	ReachPortAccount     = "account"
	ReachPortNothing     = "nothing"
)

// ReachState is what the Agent found and did.
type ReachState struct {
	State string `json:"state"`
	// OffReason: how the owner turned it off (ReachTurnedOff, ReachOffLoaded).
	OffReason string `json:"off_reason,omitempty"`
	// Masked (third fix round, N-M6): with OffReason ReachOffMasked, the
	// units masked on this server (the boot unit, the guard's timer); Turn
	// on again changes nothing until they are unmasked.
	Masked []string `json:"masked,omitempty"`
	// GuardOff (third fix round, N-M8): with ReachMissing, the guard's timer
	// is not enabled on this server (systemctl is-enabled's word, such as
	// "disabled" or "masked"), so nothing loads the table again by itself.
	GuardOff string `json:"guard_off,omitempty"`
	// KeptSetsMissing (review A-S1): the owner's version of CelikPanel's file
	// lacks the sets CelikPanel keeps current; nft's first line.
	KeptSetsMissing string `json:"kept_sets_missing,omitempty"`
	// LastRefused: the last program start refused for its entry (L-S7); the
	// latest of Refused.
	LastRefused *ReachRefusedStart `json:"last_refused,omitempty"`
	// Refused (third fix round, N-M3): one note per site account.
	Refused []ReachRefusedStart `json:"refused,omitempty"`
	// LoadError is nft's first line when it refused CelikPanel's file.
	LoadError string `json:"load_error,omitempty"`
	// Loaded (R4a fix round 9, lab D5): with ReachNotInstalled, the table is
	// loaded on this server although the Agent's record does not say it is in
	// place (a step cut between the load and the record, or a record that
	// could not be written; LoadError then says why). An earlier panel
	// ignores the field.
	Loaded bool `json:"loaded,omitempty"`
	// FileKept: the server's owner changed CelikPanel's file; it is kept and
	// used as it is, CelikPanel's text is in PendingPath.
	FileKept    bool   `json:"file_kept,omitempty"`
	FilePath    string `json:"file_path,omitempty"`
	PendingPath string `json:"pending_path,omitempty"`
	// OwnerFile and OwnerError: the server owner's file and nft's first line
	// when it refused it (CelikPanel's table stays loaded without it).
	OwnerFile  string `json:"owner_file,omitempty"`
	OwnerError string `json:"owner_error,omitempty"`
	// Unresolved are the sites whose account could not be read: they are not
	// in the table (not limited) until it can (Problems names them).
	Unresolved []string `json:"unresolved,omitempty"`
	// Unproven (third fix round, N-S2): sites whose account is in the table
	// (limited) but could not be proven to be the site's, so its programs'
	// ports have no entry: those programs answer no one on this server until
	// the proof passes. Detail is the proof's reason, for the administrator.
	// Both lists are kept in the Agent's record between syncs (N-S1).
	Unproven []ReachUnproven `json:"unproven,omitempty"`
	// OwnerAllow and OwnerAny: the owner's entries as loaded.
	OwnerAllow []ReachOwnerEntry `json:"owner_allow,omitempty"`
	OwnerAny   []string          `json:"owner_any,omitempty"`
	// Seen: per site account, what the loaded table refused in the last 24
	// hours (read only; an earlier panel ignores the field).
	Seen []ReachSeen `json:"seen,omitempty"`
	// SeenFull (fifth fix round, S-5): the fuller of the detail sets when one
	// holds 90 % or more of its size.
	SeenFull *ReachSeenFull `json:"seen_full,omitempty"`
	// SynCookiesAlways (second boundary review S-1): net.ipv4.tcp_syncookies
	// is 2 now, so CelikPanel's file is rendered without the socketless drop.
	SynCookiesAlways bool `json:"syncookies_always,omitempty"`
	// RenderStale (M-6): CelikPanel's unchanged file is not what the records
	// and this server's settings render now (a kernel setting the file
	// depends on, or the resolvers, changed since it was written). The Panel
	// asks for a sync; the read itself changes nothing.
	RenderStale bool `json:"render_stale,omitempty"`
	// UnprivilegedStart (S-6): net.ipv4.ip_unprivileged_port_start as read
	// now, when UnprivilegedKnown.
	UnprivilegedStart int  `json:"unprivileged_start"`
	UnprivilegedKnown bool `json:"unprivileged_known,omitempty"`
	// LocalPortStart (fifth fix round, S-2): the first port of
	// net.ipv4.ip_local_port_range as read now, when LocalPortKnown.
	LocalPortStart int  `json:"local_port_start,omitempty"`
	LocalPortKnown bool `json:"local_port_known,omitempty"`
	// Wide (S-5): per site account, the TCP ports it listens on now that are
	// not its own (nor the owner's owner_listen entries for it).
	Wide      []ReachWide `json:"wide,omitempty"`
	CheckedAt string      `json:"checked_at"`
}

// ReachUnproven is one site whose account is limited without its programs'
// ports (third fix round, N-S2).
type ReachUnproven struct {
	Domain  string `json:"domain"`
	Account string `json:"account"`
	Detail  string `json:"detail,omitempty"`
}

// ReachWide is one site account listening on ports that are not its own
// (second boundary review S-5): how many, and the first ten.
type ReachWide struct {
	Account string `json:"account"`
	UID     int    `json:"uid"`
	Count   int    `json:"count"`
	Ports   []int  `json:"ports"`
}

// ReachWideShown is how many of a site account's ports a line names.
const ReachWideShown = 10

// ReachResponse is the answer of Agent.SyncReachV1 and Agent.ReadReachV1.
type ReachResponse struct {
	State *ReachState `json:"state,omitempty"`
	Error string      `json:"error,omitempty"`
}
