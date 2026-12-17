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

// FileAccessSite names one hosting account by its immutable identity.
// Domain (13 December 2026, docs/FILE-ACCESS-VIEW.md) is the site's domain
// name: the name of the site's folder in the account's own root and of its
// home. Every action needs it, closing and revoking access too: the Agent
// proves the account by the home the name gives and refuses a request
// without it.
type FileAccessSite struct {
	SubscriptionID int    `json:"subscription_id"`
	DomainID       int    `json:"domain_id"`
	Username       string `json:"username"`
	Domain         string `json:"domain_name,omitempty"`
}

// The state of an account's own root as the Agent reads it from the host
// (FileAccessAccount.Layout).
const (
	// FileAccessLayoutView: the site's folder is attached under the domain's
	// name (the mount table proves it).
	FileAccessLayoutView = "view"
	// FileAccessLayoutViewDetached: the site's folder is not attached there
	// now (the mount is missing, lacks a flag or is another folder).
	FileAccessLayoutViewDetached = "view_detached"
)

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
	Applied      bool     `json:"applied"`
	Changed      bool     `json:"changed"`
	Kept         bool     `json:"kept,omitempty"`
	SSHAccounts  []string `json:"ssh_accounts,omitempty"`
	Warnings     []string `json:"warnings,omitempty"`
	Detail       string   `json:"detail,omitempty"`
	Error        string   `json:"error,omitempty"`
	FTPTakenOver bool     `json:"ftp_taken_over,omitempty"`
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
	// FileAccessFilePackage (16 Dec 2026, beta bag; vsftpd.conf only): the
	// file is not CelikPanel's, but the package manager's record proves it is
	// the installed package's untouched original. It is not the owner's: the
	// next change of file access puts CelikPanel's configuration in place and
	// keeps the original once beside it as <file>.package-original.
	FileAccessFilePackage = "package"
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
	// FTPConfig: absent, managed, owner, package or unreadable.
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
	// StartDir is the folder the account starts in, as it sees it:
	// "/<domain>" in its own root. For an account without access it is where
	// access would start; empty when the site's domain name is not known.
	StartDir string `json:"start_dir"`
	// Layout (13 December 2026): view or view_detached, for an account with
	// access; empty without access.
	Layout string `json:"layout,omitempty"`
	// Closing (14 December 2026): a closing that is not finished on the
	// server, read from the server itself: sign_in when the account has no
	// access but its root is still there, command_line when it has access
	// without the command line but the command line's folders are still in
	// its root. New sign-ins are closed either way.
	Closing string `json:"closing,omitempty"`
	// Unreadable (14 December 2026, review SF4): the server's account list
	// could not be read, so whether the account exists is not known; Exists
	// is false and means nothing then. The state answer's Error says why.
	Unreadable bool `json:"unreadable,omitempty"`
	// LastRefused (lab fix round, 15 December 2026): the reason
	// (FileAccessRefused*) of the account's last change that the server
	// refused while it was being made, until a later change of it goes through
	// or the Agent starts again; empty otherwise.
	LastRefused string `json:"last_refused,omitempty"`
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
	// 13 December 2026 (docs/FILE-ACCESS-VIEW.md): the account's own root
	// could not be made, so nothing was opened and nothing is left behind.
	// view_failed: the root or the attachment of the site's folder there
	// could not be made or proved.
	FileAccessRefusedView = "view_failed"
	// view_group_shared: the account's group has other members, so a root
	// readable by that group would not be the account's alone.
	FileAccessRefusedViewGroupShared = "view_group_shared"
	// view_unit_owner: the unit that attaches the site's folder was changed
	// by hand; CelikPanel keeps it.
	FileAccessRefusedViewUnitOwner = "view_unit_owner"
	// view_name_invalid: the site's domain name was not sent or cannot name
	// a folder.
	FileAccessRefusedViewName = "view_name_invalid"
	// 14 December 2026 (D-053, review MINOR 4): the site's deletion is
	// removing this account; nothing was changed.
	FileAccessRefusedSiteGoing = "site_being_deleted"
	// 14 December 2026 (D-053, review MINOR 11): the site's folder is missing
	// or does not carry CelikPanel's mark of this site (its domain id), so
	// nothing of the account was changed.
	FileAccessRefusedHomeNotProved = "home_not_proved"
	// 14 December 2026 (review SF4): the server's account list could not be
	// read, so it is not known whether the account exists; nothing was
	// changed. An unknown result: trying again is safe.
	FileAccessRefusedAccountUnreadable = "account_unreadable"
)

// An incomplete change (14 December 2026, D-053): every step that closes new
// sign-ins was done, but an open sign-in session of the account (SSH, SFTP or
// FTP) could not be ended, so the account's folder stays attached until it
// ends and nothing of its root was removed. It is not a refusal: something
// was changed. IncompleteClosed says which closing applies.
const (
	FileAccessIncompleteSessionsOpen = "sessions_open"
	// sign_in: access was turned off; new sign-ins are closed.
	FileAccessClosedSignIn = "sign_in"
	// command_line: the command line was turned off; it cannot be started
	// again.
	FileAccessClosedCommandLine = "command_line"
	// credentials: a transfer's revocation; the earlier owner's password and
	// keys are removed.
	FileAccessClosedCredentials = "credentials"
)

// Warnings: the access works, one part did not (FTP, Fail2ban, ...).
const (
	FileAccessWarnFTPNotInstalled = "ftp_not_installed"
	FileAccessWarnFTPOwnerConfig  = "ftp_owner_config"
	FileAccessWarnFTPRejected     = "ftp_rejected"
	FileAccessWarnFTPSelfSigned   = "ftp_self_signed"
	// ftp_firewall_closed (beta lab A.9): the Panel's own warning when a save
	// took the package's vsftpd over but the firewall could not be
	// synchronised, so FTP's ports may stay closed.
	FileAccessWarnFTPFirewallClosed = "ftp_firewall_closed"
	FileAccessWarnFail2banMissing   = "fail2ban_missing"
	FileAccessWarnFail2banFailed    = "fail2ban_failed"
	FileAccessWarnFail2banOwner     = "fail2ban_owner_config"
	FileAccessWarnPasswordAuthOff   = "ssh_password_auth_off"
	FileAccessWarnJailNoDevices     = "jail_no_devices"
	FileAccessWarnJailMissing       = "jail_programs_missing"
	// root_left (14 December 2026): sign-in is closed as the change asked,
	// but the account's access root (or the command line's folders in it)
	// could not be removed yet: something of the account still runs in it or
	// keeps changing it, or it holds more than one walk goes through. A
	// repeated save goes on from where this one stopped.
	FileAccessWarnRootLeft = "root_left"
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
	// Incomplete (with Applied false and no Refusal): the change closed new
	// sign-ins but could not finish (FileAccessIncomplete*); IncompleteClosed
	// is the closing that applies (FileAccessClosed*).
	Incomplete       string `json:"incomplete,omitempty"`
	IncompleteClosed string `json:"incomplete_closed,omitempty"`
	// FTPTakenOver: the change turned the vsftpd package's own configuration
	// into CelikPanel's; the Panel opens FTP's ports (the same field is in
	// SetFileAccessReadOnlyResponse and ApplyFTPLoginResponse).
	FTPTakenOver bool `json:"ftp_taken_over,omitempty"`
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
