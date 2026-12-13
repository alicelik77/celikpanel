package transport

// File access per hosting account (alpha.117): FTP over TLS, SFTP and, with
// the ssh right, a jailed command line. The account is the site's own system
// user, so files uploaded keep the owner PHP-FPM and Node run as. The Agent
// keeps the native configuration (sshd drop-in, vsftpd, PAM, Fail2ban); the
// host is the record of who has access, so it keeps working without the
// Panel (D-022).
//
// Site başına dosya erişimi: FTP/TLS, SFTP ve ssh hakkıyla hapsedilmiş komut
// satırı. Hesap sitenin kendi sistem kullanıcısıdır.

const AgentCapabilityFileAccessV1 = "file_access_v1"

// AgentCapabilityFileAccessViewV1 (13 December 2026, docs/FILE-ACCESS-VIEW.md):
// the Agent closes an account with file access into a root of its own where
// the site's folder carries the domain's name, and moves the accounts that
// had access before (Agent.MoveFileAccessViewsV1).
const AgentCapabilityFileAccessViewV1 = "file_access_view_v1"

// FileAccessSite names one hosting account by its immutable identity.
// Domain is the site's domain name: the name of the site's folder in the
// account's own root. An earlier Panel sends none; the account then stays in
// the layout of earlier releases.
type FileAccessSite struct {
	SubscriptionID int    `json:"subscription_id"`
	DomainID       int    `json:"domain_id"`
	Username       string `json:"username"`
	Domain         string `json:"domain_name,omitempty"`
}

// The account's layout as the Agent reads it from the host
// (FileAccessAccount.Layout).
const (
	// FileAccessLayoutView: its own root, the site's folder under the
	// domain's name, attached (the mount table proves it).
	FileAccessLayoutView = "view"
	// FileAccessLayoutViewDetached: the record says its own root, but the
	// site's folder is not attached there now (the mount is missing, lacks a
	// flag or is another folder).
	FileAccessLayoutViewDetached = "view_detached"
	// FileAccessLayoutNumbered: the layout of earlier releases, the
	// subscription's folder with the site's number.
	FileAccessLayoutNumbered = "numbered"
)

// Why an account keeps the numbered layout (FileAccessAccount.LayoutKept).
const (
	// FileAccessKeptFTPOwner: the FTP configuration (vsftpd.conf or the
	// account's own FTP file) was changed by hand; CelikPanel leaves it.
	FileAccessKeptFTPOwner = "ftp_owner"
	// FileAccessKeptUnitOwner: the unit that attaches the site's folder was
	// changed by hand; CelikPanel leaves it.
	FileAccessKeptUnitOwner = "unit_owner"
	// FileAccessKeptGroupShared: the account's group has other members, so a
	// root readable by that group would not be the account's alone.
	FileAccessKeptGroupShared = "group_shared"
	// FileAccessKeptFailed: the move was tried and put back; the next Panel
	// start tries again.
	FileAccessKeptFailed = "failed"
)

// MoveFileAccessViewsRequest moves every account with access in the numbered
// layout to a root of its own (Agent.MoveFileAccessViewsV1), run by the Panel
// once after its start in its own job (file_access_view). Sites names the
// hosting sites with their domain names; an account with access whose site is
// not listed stays as it is.
type MoveFileAccessViewsRequest struct {
	ServiceMutationBinding
	Sites []FileAccessSite `json:"sites"`
}

// FileAccessViewMove is one account's outcome: moved, already (its own root
// before this call), kept (LayoutKept says why) or failed (put back; Detail
// for the log).
type FileAccessViewMove struct {
	Username string `json:"username"`
	Outcome  string `json:"outcome"`
	Kept     string `json:"kept,omitempty"`
	Detail   string `json:"detail,omitempty"`
}

// Outcomes of FileAccessViewMove.
const (
	FileAccessViewMoved   = "moved"
	FileAccessViewAlready = "already"
	FileAccessViewKept    = "kept"
	FileAccessViewFailed  = "failed"
)

// MoveFileAccessViewsResponse: Pending is true while something is left for a
// later pass (an account that failed, or an old command-line jail that a
// running session still uses); Error is set when nothing was tried (an
// update is being installed, the record could not be read).
type MoveFileAccessViewsResponse struct {
	Moves       []FileAccessViewMove `json:"moves,omitempty"`
	JailsKept   []int                `json:"jails_kept,omitempty"`
	JailsGone   []int                `json:"jails_gone,omitempty"`
	Pending     bool                 `json:"pending,omitempty"`
	UpdateState string               `json:"update_state,omitempty"`
	Error       string               `json:"error,omitempty"`
}

// FileAccessStateRequest reads one account (read only).
type FileAccessStateRequest struct {
	Site FileAccessSite `json:"site"`
}

// ApplyFileAccessRequest brings one account to the requested setting.
// Password is set only when non-empty; it is never logged or returned.
// Reconcile names the subscription's other accounts: they get the no-login
// shell and the site group unless they have the ssh right themselves.
type ApplyFileAccessRequest struct {
	ExpectedBuildCommit string           `json:"expected_build_commit"`
	Site                FileAccessSite   `json:"site"`
	Enabled             bool             `json:"enabled"`
	SSH                 bool             `json:"ssh"`
	Password            string           `json:"password,omitempty"`
	AddKeys             []string         `json:"add_keys,omitempty"`
	RemoveKeys          []string         `json:"remove_keys,omitempty"`
	Reconcile           []FileAccessSite `json:"reconcile,omitempty"`
	// RevokeCredentials (with Enabled false): the password is replaced by
	// "no password" ("*", which a later unlock cannot bring back) and every
	// SSH key is removed. Used after a subscription transfer.
	RevokeCredentials bool `json:"revoke_credentials,omitempty"`
	// ReadOnly (alpha.118, D-044): the subscription's disk is full, so its
	// accounts may read and download but not upload (SFTP internal-sftp -R,
	// FTP write_enable=NO). An SSH account keeps its command line.
	ReadOnly bool `json:"read_only,omitempty"`
}

// SetFileAccessReadOnlyRequest closes or opens new uploads over FTP and SFTP
// for every account of one subscription (alpha.118, D-044).
type SetFileAccessReadOnlyRequest struct {
	ExpectedBuildCommit string `json:"expected_build_commit"`
	SubscriptionID      int    `json:"subscription_id"`
	ReadOnly            bool   `json:"read_only"`
}

// SetFileAccessReadOnlyResponse: Applied when the server matches the request
// (also when the subscription has no account with file access); Kept when
// the owner's own sshd drop-in was left alone; SSHAccounts are accounts with
// a command line, which cannot be made read-only.
type SetFileAccessReadOnlyResponse struct {
	Applied     bool     `json:"applied"`
	Changed     bool     `json:"changed"`
	Kept        bool     `json:"kept,omitempty"`
	SSHAccounts []string `json:"ssh_accounts,omitempty"`
	Warnings    []string `json:"warnings,omitempty"`
	Detail      string   `json:"detail,omitempty"`
	Error       string   `json:"error,omitempty"`
}

// FileAccessPreviewRequest asks what an apply would change (read only).
type FileAccessPreviewRequest struct {
	Change ApplyFileAccessRequest `json:"change"`
}

// FileAccessKey is one public key (never secret).
type FileAccessKey struct {
	Type        string `json:"type"`
	Fingerprint string `json:"fingerprint"`
	Comment     string `json:"comment"`
}

// Configuration file states.
const (
	FileAccessFileAbsent     = "absent"
	FileAccessFileManaged    = "managed"
	FileAccessFileOwner      = "owner"
	FileAccessFileUnreadable = "unreadable"
)

// FTP certificate sources.
const (
	FileAccessCertMailHost   = "mail_host"
	FileAccessCertSelfSigned = "self_signed"
	FileAccessCertNone       = "none"
)

// FileAccessServer is the server side of file access.
type FileAccessServer struct {
	SSHDPresent bool `json:"sshd_present"`
	// SSHDropIn: absent, managed, owner or unreadable.
	SSHDropIn string `json:"ssh_drop_in"`
	SSHPorts  []int  `json:"ssh_ports,omitempty"`
	// PasswordAuthentication is sshd's effective setting for a hosting
	// account: "yes", "no" or "unknown". With "no" only keys work.
	PasswordAuthentication string `json:"password_authentication"`
	FTPInstalled           bool   `json:"ftp_installed"`
	// FTPConfig: absent, managed, owner or unreadable.
	FTPConfig            string `json:"ftp_config"`
	FTPActive            bool   `json:"ftp_active"`
	FTPCertificate       string `json:"ftp_certificate"`
	FTPCertificateName   string `json:"ftp_certificate_name,omitempty"`
	FTPCertificateSHA256 string `json:"ftp_certificate_sha256,omitempty"`
	FTPPassiveMin        int    `json:"ftp_passive_min"`
	FTPPassiveMax        int    `json:"ftp_passive_max"`
	Fail2banInstalled    bool   `json:"fail2ban_installed"`
	Fail2banSSHD         bool   `json:"fail2ban_sshd"`
	Fail2banFTP          bool   `json:"fail2ban_ftp"`
	// SiteUsersWithShell counts hosting accounts (home under the hosting
	// root) whose login shell gives a command line without the ssh right;
	// SiteUsersOutsideGroup counts those not yet in the site group.
	SiteUsersTotal        int `json:"site_users_total"`
	SiteUsersWithShell    int `json:"site_users_with_shell"`
	SiteUsersOutsideGroup int `json:"site_users_outside_group"`
	// alpha.118: the jail's command-line tools this server lacks (read
	// only). JailChecked is false from an Agent that does not report them.
	// JailPackages are the official packages that provide them on this
	// system; JailUnknown names tools with no known package here. While
	// JailMissing is not empty the command line is not turned on for an
	// account that does not have it (FileAccessRefusedJailTools).
	JailChecked   bool     `json:"jail_checked"`
	JailMissing   []string `json:"jail_missing,omitempty"`
	JailPackages  []string `json:"jail_packages,omitempty"`
	JailUnknown   []string `json:"jail_unknown,omitempty"`
	PackageFamily string   `json:"package_family,omitempty"`
}

// FileAccessAccount is one account as the host has it.
type FileAccessAccount struct {
	Username    string `json:"username"`
	Exists      bool   `json:"exists"`
	HomeMatches bool   `json:"home_matches"`
	Enabled     bool   `json:"enabled"`
	SSH         bool   `json:"ssh"`
	ShellUsable bool   `json:"shell_usable"`
	// Password: none, set, locked or empty (the hash is never read out).
	Password    string          `json:"password"`
	InSiteGroup bool            `json:"in_site_group"`
	Keys        []FileAccessKey `json:"keys"`
	// KeysFile: absent, managed, owner or unreadable.
	KeysFile  string `json:"keys_file"`
	ChrootDir string `json:"chroot_dir"`
	// StartDir is the folder the account starts in, as it sees it: "/<domain>"
	// in its own root, "/<domain id>" in the numbered layout. For an account
	// without access it is where access would start.
	StartDir string `json:"start_dir"`
	// Layout (13 December 2026): view, view_detached or numbered, for an
	// account with access; empty from an earlier Agent or without access.
	Layout string `json:"layout,omitempty"`
	// LayoutKept says why an account with access keeps the numbered layout.
	LayoutKept string `json:"layout_kept,omitempty"`
}

// FileAccessStateResponse is the State answer and part of every apply answer.
type FileAccessStateResponse struct {
	Account FileAccessAccount `json:"account"`
	Server  FileAccessServer  `json:"server"`
	Error   string            `json:"error,omitempty"`
}

// One planned host change, for the preview.
type FileAccessChange struct {
	// Kind: file, account, service, jail.
	Kind   string `json:"kind"`
	Target string `json:"target"`
	// Action: create, update, remove, keep, reload, restart, set.
	Action string `json:"action"`
	Detail string `json:"detail,omitempty"`
}

// Why the Agent refused an apply. Each has its own guidance on the page.
const (
	FileAccessRefusedInvalid         = "invalid"
	FileAccessRefusedNoAccount       = "no_account"
	FileAccessRefusedAccountMismatch = "account_mismatch"
	FileAccessRefusedNoSSHD          = "sshd_missing"
	FileAccessRefusedSSHDOwner       = "sshd_owner_config"
	FileAccessRefusedSSHDInclude     = "sshd_include_missing"
	FileAccessRefusedSSHDRejected    = "sshd_rejected"
	FileAccessRefusedChrootUnsafe    = "chroot_unsafe"
	FileAccessRefusedKeysOwner       = "keys_owner_file"
	FileAccessRefusedJail            = "jail_failed"
	FileAccessRefusedAccountChange   = "account_change_failed"
	// alpha.118: the command line would be turned on while the server lacks
	// some of its tools; the server administrator installs them first.
	FileAccessRefusedJailTools = "jail_tools_missing"
	// 13 December 2026: the account's own root or the attachment of the
	// site's folder there could not be made or proved; nothing was opened
	// (docs/FILE-ACCESS-VIEW.md).
	FileAccessRefusedView = "view_failed"
)

// Warnings: the access works, one part did not (FTP, Fail2ban, ...).
const (
	FileAccessWarnFTPNotInstalled = "ftp_not_installed"
	FileAccessWarnFTPOwnerConfig  = "ftp_owner_config"
	FileAccessWarnFTPRejected     = "ftp_rejected"
	FileAccessWarnFTPSelfSigned   = "ftp_self_signed"
	FileAccessWarnFail2banMissing = "fail2ban_missing"
	FileAccessWarnFail2banFailed  = "fail2ban_failed"
	FileAccessWarnFail2banOwner   = "fail2ban_owner_config"
	FileAccessWarnPasswordAuthOff = "ssh_password_auth_off"
	FileAccessWarnJailNoDevices   = "jail_no_devices"
	FileAccessWarnJailMissing     = "jail_programs_missing"
)

// ApplyFileAccessResponse answers both Apply and Preview. Applied is true
// only when the account's access is in place as requested (or, for a
// preview, never). Changes lists what was (or would be) changed.
type ApplyFileAccessResponse struct {
	Applied  bool                    `json:"applied"`
	Changes  []FileAccessChange      `json:"changes"`
	Refusal  string                  `json:"refusal,omitempty"`
	Detail   string                  `json:"detail,omitempty"`
	Warnings []string                `json:"warnings,omitempty"`
	State    FileAccessStateResponse `json:"state"`
}

// InstallJailToolsRequest installs the official packages that provide the
// command line's missing tools (alpha.118). Packages are the ones the
// administrator was shown; the Agent works out the list again and installs
// only when it is the same, so nothing else is ever installed.
//
// Komut satırının eksik araçlarını sağlayan resmi paketleri kurar; Agent
// listeyi yeniden çıkarır ve yalnız gösterilenle aynıysa kurar.
type InstallJailToolsRequest struct {
	ServiceMutationBinding
	Packages []string `json:"packages"`
}

// InstallJailToolsResponse: Installed are the packages installed by this
// call (empty when nothing was missing); StillMissing are tools still
// absent afterwards. ErrorCode is one of the JailTools* codes.
type InstallJailToolsResponse struct {
	Installed    []string `json:"installed,omitempty"`
	StillMissing []string `json:"still_missing,omitempty"`
	Packages     []string `json:"packages,omitempty"`
	ErrorCode    string   `json:"error_code,omitempty"`
	Error        string   `json:"error,omitempty"`
}

const (
	// JailToolsChanged: what is missing is not what the page showed; the
	// page reads the server again and nothing was installed.
	JailToolsChanged = "changed"
	// JailToolsUnsupported: no package is known for a missing tool on this
	// system; the administrator installs it by hand.
	JailToolsUnsupported = "unsupported"
	// JailToolsRefused: the package manager refused or failed; its own
	// words are in Error.
	JailToolsRefused = "install_failed"
	// JailToolsMutation: the operation's lease did not allow the step.
	JailToolsMutation = "mutation_refused"
)
