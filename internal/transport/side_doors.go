package transport

// Side doors closed at each Panel start (S4 R1, 20 Nov 2026): the database
// tools and webmail under their own accounts, and the distribution's stock
// PHP-FPM pool turned off where it is the package's untouched file and
// nothing uses it. Agent.CloseSideDoorsV1 answers what it found and did; the
// Panel keeps the answer and shows what needs someone in Problems now.
//
// Her Panel başlangıcında kapatılan yan kapılar: araçlar ve web postası kendi
// hesaplarında, dağıtımın varsayılan PHP-FPM havuzu dokunulmamış ve
// kullanılmıyorsa kapalı.

// SideDoorsRequest is Agent.CloseSideDoorsV1's request. ReClose (S4 R1 fix
// round) is the administrator's explicit "close it again" for something the
// server owner undid: "at" (CelikPanel's /etc/at.allow deleted) or
// "stock_pool" (the stock pool of Version put back under its own name). Only
// that one door is decided and changed, as at a first start (second fix
// round); the owner's undo stays recorded until it is closed again. Empty at
// each Panel start: an owner's undo is then never redone.
type SideDoorsRequest struct {
	ServiceMutationBinding
	ReClose string `json:"reclose,omitempty"`
	Version string `json:"version,omitempty"`
	// Slices (S4 R2b fix round): every site's slice with its limits, so the
	// re-render of moved sites' timers at the start can put a missing limits
	// file back before a timer runs (no task runs without the site's limits).
	Slices []SiteSlice `json:"slices,omitempty"`
	// PGAccounts (6 Dec 2026): CelikPanel's own account on the machine's
	// PostgreSQL and the local records' credentials, sent by the Panel only
	// in its second call of the same job, after the step answered that the
	// change is about to run (PostgreSQLLocalAuth.NeedsAccounts; Arch only).
	PGAccounts *PGLocalAccounts `json:"pg_accounts,omitempty"`
}

// ReClose targets.
const (
	SideDoorsReCloseAt        = "at"
	SideDoorsReCloseStockPool = "stock_pool"
	// Slice C2: the database tools' local server keyed again (only that).
	SideDoorsReCloseDBToolsServer = "dbtools_server"
	// 6 Dec 2026: the local sign-in rule of the PostgreSQL cluster CelikPanel
	// made on Arch, changed again (only that).
	SideDoorsReClosePGLocalAuth = "pg_local_auth"
	// The Panel's own hourly try of the same, without anyone pressing: a
	// failure that does not pass by itself is not tried again by it.
	SideDoorsReClosePGLocalAuthAuto = "pg_local_auth_auto"
	// The Panel's own hourly try of the MariaDB first-run step on Arch when
	// the read says it is due (MariaDB did not answer, or a flush or a
	// removal is still owed); only that.
	SideDoorsReCloseMariaDBFirstRunAuto = "mariadb_first_run_auto"
)

// SideDoorsResponse is Agent.CloseSideDoorsV1's answer.
type SideDoorsResponse struct {
	State *SideDoorsState `json:"state,omitempty"`
	Error string          `json:"error,omitempty"`
	// PGLocalAuth (6 Dec 2026, Arch only): what the step did with the local
	// sign-in rule of CelikPanel's PostgreSQL cluster, or (a read) its state
	// now. Not kept by the Panel (the page reads the state when it asks); it
	// is audited, and a read's Retry makes the hourly round try it again.
	PGLocalAuth *PostgreSQLLocalAuth `json:"pg_local_auth,omitempty"`
	// PGLocalAuthChange: the Agent's record of the change it made, so an
	// activity line the Panel missed is written once, later.
	PGLocalAuthChange *PostgreSQLLocalAuth `json:"pg_local_auth_change,omitempty"`
	// MariaDBFirstRun (6 Dec 2026, Arch only): what the step removed of
	// MariaDB's first-run defaults.
	MariaDBFirstRun *MariaDBFirstRunDefaults `json:"mariadb_first_run,omitempty"`
	// MariaDBFirstRunDue (a read, Arch only): the MariaDB first-run step has
	// not finished (MariaDB did not answer, a removal failed, a flush is
	// owed), so the Panel's hourly round runs it again.
	MariaDBFirstRunDue bool `json:"mariadb_first_run_due,omitempty"`
	// AddressBlockOn (a read, 11 Dec 2026): whether the address block is
	// written on this host now (sitesandbox.Caps.AddressBlockEnforced); nil
	// without a unified hierarchy. When it differs from the kept answer the
	// Panel's hourly check runs the address block part again.
	AddressBlockOn *bool `json:"address_block_on,omitempty"`
	// SiteViewOwed (a read, R7, 17 December 2026): the site view step's
	// record holds a unit owed or restarted for its account view (the
	// Agent's repair of a replaced /etc/passwd could not be done in it), so
	// the Panel's hourly check runs the address block part, and with it the
	// site view step, again.
	SiteViewOwed bool `json:"site_view_owed,omitempty"`
}

// SideDoorsReadRequest is Agent.ReadSideDoorsV1's request (S4 R1, second
// fix round): read the states again, change nothing.
type SideDoorsReadRequest struct{}

// SideDoorsState scopes: what an answer covers. Empty: the whole step.
const (
	// The administrator's "close it again": only At, or only the one row of
	// StockPools.
	SideDoorsScopeReClose = "reclose"
	// Agent.ReadSideDoorsV1: Tools whole; a StockPools row or At whose State
	// is empty was not read again (the step's answer stands for it).
	SideDoorsScopeRead = "read"
)

// SideDoorsState is what the step found.
type SideDoorsState struct {
	CheckedAt  string               `json:"checked_at"`
	Scope      string               `json:"scope,omitempty"`
	Tools      []SideDoorsTool      `json:"tools"`
	StockPools []SideDoorsStockPool `json:"stock_pools"`
	// S4 R1 (21 Nov 2026): `at` closed to site accounts, and site crontabs
	// with lines not made in CelikPanel. Absent from an older Agent.
	At           *SideDoorsAt           `json:"at,omitempty"`
	SiteCrontabs []SideDoorsSiteCrontab `json:"site_crontabs,omitempty"`
	// S4 R2b (22 Nov 2026): /etc/cron.allow for the sites whose tasks run as
	// timers, crontabs that came back for them, and lingering.
	Cron   *SideDoorsCron   `json:"cron,omitempty"`
	Linger *SideDoorsLinger `json:"linger,omitempty"`
	// TasksHeld (fix round): moved sites whose timers are held because their
	// limits file is not in place and could not be written.
	TasksHeld []SideDoorsTasksHeld `json:"tasks_held,omitempty"`
	// UserManagers (second fix round): the site accounts' own service
	// managers closed (masked) or still open, and why.
	UserManagers *SideDoorsUserManagers `json:"user_managers,omitempty"`
	// SessionLimits (17 December 2026): the site accounts' sign-in sessions
	// held to their site's limits (user-<uid>.slice drop-ins), and why not
	// where they are not. Absent from an older Agent.
	SessionLimits *SideDoorsSessionLimits `json:"session_limits,omitempty"`
	// DBToolsServer (slice C2, 1 Dec 2026): the database tools' local server
	// answers only the panel's key. Absent from an older Agent.
	DBToolsServer *SideDoorsDBToolsServer `json:"dbtools_server,omitempty"`
	// AddressBlock (10 Dec 2026): the address block (IPAddressDeny=) brought
	// in place to this release's form in the site units written before it
	// (added where the block holds, removed where a named resolver lies
	// inside the refused addresses). Absent from an older Agent and where
	// the host has no unified cgroup hierarchy.
	AddressBlock *SideDoorsAddressBlock `json:"address_block,omitempty"`
	// SiteView (R4b, 16 December 2026): the site units written before R4b
	// brought in place to its view (the one hidden-paths list and the
	// account's filtered /etc/passwd and /etc/group) and each running one
	// restarted once. Absent from an older Agent. It runs with the address
	// block part, also in its hourly scope.
	SiteView *SideDoorsSiteView `json:"site_view,omitempty"`
}

// SideDoorsSiteView is what the site view step did at this check (R4b).
type SideDoorsSiteView struct {
	CheckedAt string `json:"checked_at,omitempty"`
	// Written: units brought to the view now; Already: units in this
	// release's form; Restarted: units that were running and were restarted
	// once now so the view holds for them.
	Written   int      `json:"written"`
	Already   int      `json:"already"`
	Restarted []string `json:"restarted,omitempty"`
	// Pending (R4b correction round): units restarted with the view that a
	// later check must still see running (or that are still starting), and
	// units whose restart is owed while systemd has not read their files
	// again. Nobody acts; they are no Problems now line, but the Panel's
	// hourly check runs again while any is left.
	Pending []string `json:"pending,omitempty"`
	// Units: units not in the view (or not running again), each with its
	// reason code (the AddressBlock* codes, SiteViewStartFailed,
	// SiteViewAccountViewFailed, SiteViewOwnerChanged).
	Units []SideDoorsAddressBlockUnit `json:"units,omitempty"`
	// Run: why the whole step did not run or did not see every unit.
	Run string `json:"run,omitempty"`
	// ReloadFailed: systemd did not read the changed files again.
	ReloadFailed string `json:"reload_failed,omitempty"`
	// MountTable (R4c, 17 December 2026): the roots below which CelikPanel
	// binds sites' folders (the sandbox helper's, the logins' jails', the
	// file-access views') that could not be made mount points of their own in
	// peer groups of their own at this check, or below which earlier binds
	// stay hidden, so what is bound below them can still show by name in other
	// site units' mount tables. Sites run as before. Absent from an older
	// Agent; empty when every root that exists holds.
	MountTable []string `json:"mount_table,omitempty"`
	// ServerAccountFiles (R7 second fix round, 17 December 2026): the Agent's
	// net found a mount on the server's own /etc/passwd, /etc/group or a
	// hidden single file that appeared during its repair of the sites' account
	// files, took it off (PutRight) or could not, and switched that repair
	// off until it starts again. Critical. Absent while the repair is on and
	// from an older Agent.
	ServerAccountFiles *SideDoorsServerAccountFiles `json:"server_account_files,omitempty"`
}

// SideDoorsServerAccountFiles is what the Agent's net found (R7 second fix
// round): when, on which of the server's files, and whether they were put
// right.
type SideDoorsServerAccountFiles struct {
	At       string   `json:"at"`
	Files    []string `json:"files"`
	PutRight bool     `json:"put_right"`
}

// The site view step's own reason codes (R4b); the others are AddressBlock*.
const (
	// A unit that ran was restarted with the view and is not running now (it
	// stays named until it runs). The administrator looks at it.
	SiteViewStartFailed = "start_failed"
	// SiteViewAccountViewRepairFailed (R7 second fix round, L7): the Agent
	// could not bind the unit's own /etc/passwd and /etc/group again after
	// they were replaced, through its restart, for longer than ten minutes;
	// it reads the server's real files. The administrator looks at the
	// Agent's journal.
	SiteViewAccountViewRepairFailed = "account_view_repair_failed"
	// The account's filtered files could not be written; the unit is left as
	// it was (without the view).
	SiteViewAccountViewFailed = "account_view_failed"
	// The server's owner changed the unit (or no CelikPanel header): it is
	// kept as it is, without the view.
	SiteViewOwnerChanged = "owner_changed"
)

// SideDoorsScopeAddressBlock (11 Dec 2026): the Panel's hourly check ran only
// the address block part (SideDoorsReCloseAddressBlockAuto): it replaces
// AddressBlock and adds the sites whose timers it held.
const SideDoorsScopeAddressBlock = "address_block"

// SideDoorsReCloseAddressBlockAuto (11 Dec 2026): the Panel's hourly check of
// the address block part only, when the kept answer still names something or
// the host's condition changed (SideDoorsResponse.AddressBlockOn).
const SideDoorsReCloseAddressBlockAuto = "address_block_auto"

// SideDoorsAddressBlock is what the address block step did at this check.
// Nothing in it is restarted or stopped: a unit started after the line was
// written (or taken out) carries the new text from that start.
type SideDoorsAddressBlock struct {
	// CheckedAt: when this part was decided (the step's or the hourly
	// check's time).
	CheckedAt string `json:"checked_at,omitempty"`
	// Off: a name server of this host lies inside the refused addresses, so
	// the block is not written here and the step takes the line out of
	// CelikPanel's units (the note resolver_in_block names the address).
	Off bool `json:"off,omitempty"`
	// Added: units given the line now; Removed: units the line was taken out
	// of now; Already: units in this release's form; Older: units of an
	// earlier sandbox generation (named by Units).
	Added   int `json:"added"`
	Removed int `json:"removed,omitempty"`
	Already int `json:"already"`
	Older   int `json:"older"`
	// OwnerChanged (where the block holds): units the server's owner changed,
	// or replaced by a link or another kind of file, and scheduled tasks'
	// unit files the owner changed, that do not carry the line as systemd
	// loaded them (fix round 2: systemd's view, every drop-in counted); kept
	// as they are and named (unit file paths).
	OwnerChanged []string `json:"owner_changed,omitempty"`
	// Units: units not brought to this release's form now, each with its
	// reason code (AddressBlock*); each stays as it was. The English detail
	// is in the Agent's journal only. Unit is the unit's name, except for
	// AddressBlockStillCarries, where it is the unit file's path (the server
	// owner edits it).
	Units []SideDoorsAddressBlockUnit `json:"units,omitempty"`
	// Run: why the whole step did not run or did not see every unit (a
	// reason code); "" when it ran.
	Run string `json:"run,omitempty"`
	// ReloadFailed: systemd did not read the changed files again (its words
	// are in the Agent's journal); they take effect at its next reload.
	ReloadFailed string `json:"reload_failed,omitempty"`
}

// SideDoorsAddressBlockUnit is one unit the step did not bring to this
// release's form now, and why.
type SideDoorsAddressBlockUnit struct {
	Unit   string `json:"unit"`
	Reason string `json:"reason"`
}

// The address block step's reason codes (11 Dec 2026). The Panel words each,
// in English and Turkish, with its own actor and action.
const (
	// It waits by itself; nobody acts.
	AddressBlockBusy          = "busy"           // an operation on that program or site held its lock
	AddressBlockInMove        = "in_move"        // a kept record of a move into the site's limits names the unit
	AddressBlockMoveRunning   = "move_running"   // a move into a site's limits was running (the whole step)
	AddressBlockUpdateRunning = "update_running" // the panel's update was running (the whole step)
	AddressBlockUpdateUnknown = "update_unknown" // a record of the panel's update could not be read (the whole step)
	// Fix round 2: systemd could not be asked now whether a unit the step may
	// not write carries the line (never "changed by the owner"); both
	// directions.
	AddressBlockNotReadNow = "not_read_now"
	// A verified failure the administrator looks at (the journal says why).
	AddressBlockWriteFailed       = "write_failed"
	AddressBlockReadFailed        = "read_failed"
	AddressBlockUnexpectedForm    = "unexpected_form"    // CelikPanel's sealed unit, but not in a form the step changes
	AddressBlockFolderUnreadable  = "folder_unreadable"  // the unit folder (the whole step)
	AddressBlockJournalUnreadable = "journal_unreadable" // the record of an earlier move (the whole step)
	// Not CelikPanel's present form.
	AddressBlockOlder    = "older"     // an earlier sandbox generation (both directions since fix round 2)
	AddressBlockNoHeader = "no_header" // no CelikPanel header: an early release or by hand (where the block holds)
	// Fix round 2 (where the block is not written): a unit file the step may
	// not write (changed by the owner, without a header, a task's service the
	// owner changed) still carries the line as systemd loaded it, so its own
	// name lookups stop; the server's owner acts.
	AddressBlockStillCarries = "still_carries"
)

// The database tools' local server's states (slice C2).
const (
	// nginx is not installed: there is no tools' server.
	SideDoorsDBToolsNotInstalled = "not_installed"
	// No tools' file (no tool is served): nothing to close; the key is ready
	// and every file written from now on is keyed.
	SideDoorsDBToolsNoConfig = "no_config"
	// CelikPanel's keyed form, current: only the panel's key is answered.
	SideDoorsDBToolsKeyed = "keyed"
	// Written in the keyed form now (checked, reloaded, the tools answer).
	SideDoorsDBToolsWritten = "written"
	// The tools' file is not exactly one of CelikPanel's own forms, so it is
	// the server owner's: never written and never sent the key, whatever it
	// holds (third fix round, point 1: the one state of an owner's file).
	SideDoorsDBToolsOwnerConfig = "owner_config"
	// The key file is there but not exactly as CelikPanel writes it (Path is
	// the key file): nothing keyed is written.
	SideDoorsDBToolsKeyBad = "key_bad"
	// The key file could not be written (a full or read-only disk; Path is
	// the key file, Detail the cause as the system gave it): nothing keyed is
	// written (third fix round, point 5(a)).
	SideDoorsDBToolsKeyUnwritten = "key_unwritten"
	// nginx refuses its configuration for a reason outside the tools' file:
	// nothing was changed (Detail: nginx's first line, without the key).
	SideDoorsDBToolsNginxOwner = "nginx_owner"
	// Writing, checking, reloading or the tools' answer failed: the previous
	// file was put back (Detail says how far).
	SideDoorsDBToolsFailed = "failed"
	// Read again (hourly): CelikPanel's keyed file and the key file do not
	// agree (the key file is missing or holds another key, or the tools' file
	// is readable by other accounts); Try again writes it again.
	SideDoorsDBToolsOutOfStep = "out_of_step"
)

// SideDoorsDBToolsServer is what the step found and did about the database
// tools' local server. No field ever carries the key.
type SideDoorsDBToolsServer struct {
	State string `json:"state"`
	// Path: the file the line is about (the tools' web server file, or the
	// key file for key_bad).
	Path   string `json:"path,omitempty"`
	Detail string `json:"detail,omitempty"`
	// The keyed form's optional lines (written only where the server's owner
	// set no such value at nginx's http level).
	BodyLimit   bool `json:"body_limit,omitempty"`
	ReadTimeout bool `json:"read_timeout,omitempty"`
}

// `at` states.
const (
	// The at package is not installed: nothing is written.
	SideDoorsAtNotInstalled = "not_installed"
	// /etc/at.allow was written now (or brought up to date: an account made
	// since may use at, as before).
	SideDoorsAtWritten = "written"
	// CelikPanel's /etc/at.allow is there and current.
	SideDoorsAtCurrent = "current"
	// Neither at.allow nor at.deny exists: only root may use at already.
	SideDoorsAtOnlyRoot = "only_root"
	// /etc/at.allow is the owner's: kept as it is (SiteAccounts: the site
	// accounts it lets use at).
	SideDoorsAtOwnerFile = "owner_file"
	// Not written: the accounts come from a directory service (LDAP, SSSD,
	// NIS…), so who may use at today cannot be listed safely.
	SideDoorsAtDirectory = "directory_accounts"
	// Writing failed; nothing changed. Tried again at the next start.
	SideDoorsAtFailed = "failed"
	// S4 R1 fix round: CelikPanel wrote /etc/at.allow and the server owner
	// deleted it. Never written again by itself; the administrator may close
	// it again explicitly (SideDoorsRequest.ReClose).
	SideDoorsAtOwnerRemoved = "owner_removed"
)

// SideDoorsAt is what the step found and did about `at`.
type SideDoorsAt struct {
	State        string   `json:"state"`
	Path         string   `json:"path,omitempty"`
	SiteAccounts []string `json:"site_accounts,omitempty"`
	Detail       string   `json:"detail,omitempty"`
	// Jobs: pending at jobs of site accounts, never removed by CelikPanel.
	Jobs []SideDoorsAtJob `json:"jobs,omitempty"`
}

// SideDoorsAtJob is one pending at job of a site account: number, account
// and time only (S4 R1 fix round: its commands are the site's own text and
// are not copied; the administrator reads them with at -c <number>).
type SideDoorsAtJob struct {
	ID      string `json:"id"`
	Account string `json:"account"`
	When    string `json:"when"`
}

// SideDoorsSiteCrontab is a site account whose crontab has lines not made in
// CelikPanel.
type SideDoorsSiteCrontab struct {
	Account string `json:"account"`
	// Domain is the site's domain name, read from the account's home
	// (<sites>/<domain>); the Panel finds the domain by this unique name.
	Domain  string `json:"domain"`
	Outside int    `json:"outside"`
	// Unreadable (S4 R1 fix round): why this account's crontab could not be
	// read; it holds no baseline for the others.
	Unreadable string `json:"unreadable,omitempty"`
}

// Tool states.
const (
	// The tool runs under its own account (already, or moved now).
	SideDoorsToolOwnAccount = "own_account"
	SideDoorsToolMoved      = "moved"
	// The move failed and was put back; it is tried again when the
	// administrator chooses the tool's PHP version in its Manage window.
	SideDoorsToolFailed = "failed"
	// The owner changed the tool's web server configuration; it is kept.
	SideDoorsToolOwnerConfig = "owner_config"
	// Not tried now (PHP-FPM not running, its PHP version gone); tried at the
	// next start.
	SideDoorsToolWaiting = "waiting"
	// This system runs one unversioned PHP (Arch): the tool stays in the
	// stock pool.
	SideDoorsToolUnsupported = "unsupported"
	// S4 R1 fix round: the tool does not answer as it is configured now,
	// after what the step could do (a move tried again and put back, or the
	// web server's configuration reloaded once).
	SideDoorsToolDown = "down"
)

// SideDoorsTool is one installed tool.
type SideDoorsTool struct {
	Tool    string `json:"tool"`
	Version string `json:"version,omitempty"`
	Account string `json:"account,omitempty"`
	State   string `json:"state"`
	Detail  string `json:"detail,omitempty"`
	// Path: the file the owner changed, when it is not the tool's web server
	// configuration (an owner's own pool that runs as the web server's
	// account). Absent from an older Agent.
	Path string `json:"path,omitempty"`
}

// Stock pool states.
const (
	// Turned off now, or found turned off by CelikPanel before.
	SideDoorsStockTurnedOff = "turned_off"
	SideDoorsStockOff       = "off"
	// Kept: the owner changed it (it is not the package's file).
	SideDoorsStockOwnerChanged = "owner_changed"
	// Kept: a web server configuration hands PHP to it.
	SideDoorsStockInUse = "in_use"
	// Kept: PHP-FPM refuses to start without a pool, and it is the only one.
	SideDoorsStockOnlyPool = "only_pool"
	// Kept: whether it is untouched or used could not be read.
	SideDoorsStockUnknown = "unknown"
	// Turning it off failed; it was put back (Detail says when putting it
	// back failed too).
	SideDoorsStockFailed = "failed"
	// S4 R1 fix round: turning it off failed and putting it back under its
	// own name failed too; the server owner puts it back.
	SideDoorsStockNotPutBack = "not_put_back"
	// S4 R1 fix round: CelikPanel turned it off and the server owner put it
	// back under its own name. Kept on; never turned off again by itself.
	SideDoorsStockOwnerRestored = "owner_restored"
)

// SideDoorsStockPool is one PHP version's stock pool.
type SideDoorsStockPool struct {
	Version string   `json:"version"`
	Path    string   `json:"path"`
	State   string   `json:"state"`
	UsedBy  []string `json:"used_by,omitempty"`
	Detail  string   `json:"detail,omitempty"`
}
