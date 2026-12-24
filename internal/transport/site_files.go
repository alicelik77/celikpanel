package transport

// Site files the Panel writes, and the owner's edits to them (D-031, 10 Oct
// 2026). Every field here is additive on the gob wire: an older Agent leaves
// them empty or nil, an older Panel ignores them. A Panel that receives no
// File/Items answer from an Agent says the file's state is unknown; it never
// reads "no answer" as "unchanged".
//
// Panel'in yazdığı site dosyaları ve sahibin onlarda yaptığı değişiklikler
// (D-031). Buradaki her alan gob hattında eklemelidir: eski bir Agent boş ya
// da nil bırakır, eski bir Panel yok sayar. Yanıt alamayan Panel dosyanın
// durumunu "bilinmiyor" diye söyler; "yanıt yok"u asla "değişmedi" okumaz.

// SiteFileKindNginxVhost is the site's nginx vhost in sites-available. The
// PHP-FPM pool (php_pool) and the application unit (app_unit) are the second
// step of D-031 (2026-10-11) and use the same states under their own kinds.
const (
	SiteFileKindNginxVhost = "nginx_vhost"
	SiteFileKindPHPPool    = "php_pool"
	SiteFileKindAppUnit    = "app_unit"
	// SiteFileKindApacheVhost (D-055, A1a) is the site's Apache file in
	// /etc/apache2/sites-available, under the same states.
	SiteFileKindApacheVhost = "apache_vhost"
)

// SiteWebServerFeatureRefused (D-055, slice A1a) is the code of a site
// request the site's web server's writer does not render: a project type or
// a part (a protected folder, a redirect list, web settings, ...) it cannot
// write yet, or a web server that is not the one installed. The request is
// refused as a whole; nothing is written without the part.
// Sitenin web sunucusunun yazmadığı bir istek bütünüyle reddedilir.
const SiteWebServerFeatureRefused = "WEB_SERVER_FEATURE_REFUSED"

// The codes of a site request whose recorded web server cannot write the
// site on this server (D-055, A1a). Nothing was written.
const (
	// SiteWebServerUnknown: the record names no web server CelikPanel
	// writes sites for.
	SiteWebServerUnknown = "WEB_SERVER_UNKNOWN"
	// SiteWebServerNotInstalled: the recorded web server is not the one
	// installed here.
	SiteWebServerNotInstalled = "WEB_SERVER_NOT_INSTALLED"
	// SiteWebServerNotSupported: CelikPanel does not write that web
	// server's sites on this system (Apache: Debian 13 and Ubuntu 26.04).
	SiteWebServerNotSupported = "WEB_SERVER_NOT_SUPPORTED"
	// SiteWebServerLinkViewNotInForce: Apache is not running in its
	// protected view, where the kernel follows no link in the sites' folder
	// (D-055, A1a fix round 1); a write, which reloads Apache, is refused.
	SiteWebServerLinkViewNotInForce = "WEB_SERVER_LINK_VIEW_NOT_IN_FORCE"
	// SiteWebServerNotRunning: Apache is not running (yet): after a boot it
	// may still be starting. A startup batch waits a bounded time for it.
	SiteWebServerNotRunning = "WEB_SERVER_NOT_RUNNING"
	// SiteWebServerMixedBatch: one batch names sites on two web servers.
	SiteWebServerMixedBatch = "WEB_SERVER_MIXED_BATCH"
	// SiteWebServerKeyPairRefused (fix round 3, decision 3): a site's
	// certificate and key do not load together; Apache was not reloaded
	// with the batch, whose files were put back.
	SiteWebServerKeyPairRefused = "WEB_SERVER_KEY_PAIR_REFUSED"
)

// The codes of Apache's readiness step refusing to set up the protected view
// (D-055, A1a fix round 1). Nothing was changed.
const (
	// ApacheReadySitesRootHasMount: something is mounted under the sites'
	// folder; Apache's view binds the folder alone and would not see it.
	ApacheReadySitesRootHasMount = "APACHE_SITES_ROOT_HAS_MOUNT"
	// ApacheReadyUnitNotMeasured: apache2.service does not start Apache the
	// way the view was measured with (Type=forking on Debian 13 or
	// Type=notify on Ubuntu 26.04, ExecStart=/usr/sbin/apachectl start); the
	// panel does not guess a start command.
	ApacheReadyUnitNotMeasured = "APACHE_UNIT_NOT_THE_MEASURED_FORM"
	// ApacheReadyLinkViewNotProven: Apache did not come up in its protected
	// view; it was stopped and stays stopped.
	ApacheReadyLinkViewNotProven = "APACHE_LINK_VIEW_NOT_PROVEN"
	// ApacheReadyLinkViewUnknown: the restart failed or timed out, or Apache
	// could not be shown stopped: whether Apache runs, and in which view, is
	// not known (an unknown result, not a verified failure; review 1, S3).
	ApacheReadyLinkViewUnknown = "APACHE_LINK_VIEW_UNKNOWN"
	// ApacheReadyNotTakenOver: an Apache that was on the server before
	// CelikPanel's install of it, and that CelikPanel did not set up, is not
	// configured by CelikPanel (D-022; review 1, M1).
	ApacheReadyNotTakenOver = "APACHE_NOT_TAKEN_OVER"
	// ApacheReadyNotThePackagesState: Apache was installed by this job but
	// its configuration is not the package's own (leftovers, an owner's
	// entries); they are named, nothing is turned off (review 1, M1).
	ApacheReadyNotThePackagesState = "APACHE_NOT_THE_PACKAGES_STATE"
	// ApacheReadyHardlinksUnprotected: fs.protected_hardlinks is not 1
	// (read, never set; review 1, S5).
	ApacheReadyHardlinksUnprotected = "APACHE_HARDLINKS_UNPROTECTED"
	// ApacheReadyNotInstalled: readiness was asked where Apache's package
	// is not installed.
	ApacheReadyNotInstalled = "APACHE_NOT_INSTALLED"
	// ApacheReadyUnshareMissing: util-linux's unshare, which starts Apache
	// in its protected view, is not on the server.
	ApacheReadyUnshareMissing = "APACHE_UNSHARE_MISSING"
	// Fix round 3 (review 2, M1 and M3): the install record.
	//
	// ApacheInstallPackageUnfinished: dpkg says apache2 is in an unfinished
	// state (half-installed, unpacked, half-configured, triggers-awaited,
	// triggers-pending) or carries an error flag; the install job refuses
	// before apt, nothing is installed or recorded.
	ApacheInstallPackageUnfinished = "APACHE_PACKAGE_UNFINISHED"
	// ApacheReadyInstallInterrupted: CelikPanel's record says an install job
	// began to install apache2 and did not finish recording it, while the
	// package is there: whether CelikPanel installed this Apache is not known
	// (an unknown result).
	ApacheReadyInstallInterrupted = "APACHE_INSTALL_INTERRUPTED"
	// ApacheReadyInstalledAgain: the package was installed again or upgraded
	// since CelikPanel's install of it, before readiness finished.
	ApacheReadyInstalledAgain = "APACHE_INSTALLED_AGAIN"
	// ApacheReadyOwnFileChanged: a file CelikPanel writes for Apache is not
	// CelikPanel's text (changed on the server); it is kept.
	ApacheReadyOwnFileChanged = "APACHE_OWN_FILE_CHANGED"
	// ApacheReadyOwnerFileInPlace: where CelikPanel keeps a link or a folder
	// of its own there is something else (a regular file, a link elsewhere).
	ApacheReadyOwnerFileInPlace = "APACHE_OWNER_FILE_IN_PLACE"
	// ApacheReadyModuleMissing: a module the site template needs is not
	// available in mods-available.
	ApacheReadyModuleMissing = "APACHE_MODULE_MISSING"
	// ApacheReadyReadFailed: a file or folder readiness reads could not be
	// read, or dpkg could not be asked.
	ApacheReadyReadFailed = "APACHE_READ_FAILED"
	// ApacheReadyRepairWouldTurnOff (review 2, M2): on CelikPanel's own
	// Apache a repair would have to turn off, unlink or switch something that
	// was turned on after CelikPanel set it up; it is refused before any
	// change and each entry is named with its command.
	ApacheReadyRepairWouldTurnOff = "APACHE_REPAIR_WOULD_TURN_OFF"
)

// The classifier's verdict on the file found on disk before an operation.
const (
	// SiteFileAbsent: no file at the path.
	SiteFileAbsent = "absent"
	// SiteFileManagedUnchanged: the first line is the render header and the
	// digest it declares is the digest of the body under it; or a file with
	// no header that is byte for byte what a frozen earlier release's
	// template renders from the same data (AdoptedFrom names that release).
	SiteFileManagedUnchanged = "managed_unchanged"
	// SiteFileOwnerEdited: the header is present, the body under it differs.
	SiteFileOwnerEdited = "owner_edited"
	// SiteFileForeign: no header, and the Panel has a record of having written
	// this file under the header: it was replaced wholesale.
	SiteFileForeign = "foreign"
	// SiteFileUnreadable: a symlink, not a regular file, too large, or the
	// read failed. Never followed, never written.
	SiteFileUnreadable = "unreadable"
	// SiteFileUnknownOrigin: no header, no record, and not byte-equal to any
	// known CelikPanel text: a file from before D-031 that differs from every
	// frozen render (the owner's edit, or a render whose inputs changed).
	SiteFileUnknownOrigin = "unknown_origin"
	// SiteFileStateUnknown is the Panel's word when the Agent did not report
	// a state (an older Agent, or the Agent could not be asked).
	SiteFileStateUnknown = "unknown"
	// SiteFileMissingState is the Panel's stored state after an operation
	// left an absent file absent (the owner removed it).
	SiteFileMissingState = "missing"
	// SiteFileUnwritable is the Panel's word for a file that was read
	// (classified managed and unchanged) but whose replacement was refused
	// (SiteFileReasonWriteRefused: an immutable file, a read-only file
	// system). It is not "unreadable": the file reads fine. The ledger keeps
	// migration 044's state set and stores it as SiteFileUnreadable with the
	// reason write_refused; the domain screen and the domains list answer
	// "unwritable" (set10 scenario g, 2026-10-10).
	SiteFileUnwritable = "unwritable"
)

// What a read-only look at a file found that would refuse its replacement
// (SiteFileResult.Protection). Measured by the Agent without writing: the
// file's and its directory's attribute flags and the file system's mount
// flags. "" means not measured (another platform, or the file is not there).
const (
	SiteFileProtectionNone               = "none"
	SiteFileProtectionImmutable          = "immutable"
	SiteFileProtectionAppendOnly         = "append_only"
	SiteFileProtectionDirectoryImmutable = "directory_immutable"
	SiteFileProtectionReadOnlyFilesystem = "read_only_filesystem"
)

// What the operation did with the file.
const (
	SiteFileOutcomeWritten   = "written"
	SiteFileOutcomeUnchanged = "unchanged"
	SiteFileOutcomeKept      = "kept"
	SiteFileOutcomeMissing   = "missing"
	SiteFileOutcomeRefused   = "refused"
	SiteFileOutcomeFailed    = "failed"
	SiteFileOutcomeRecreated = "recreated"
	SiteFileOutcomeTaken     = "taken"
	SiteFileOutcomeInspected = "inspected"
)

// Why a render runs. Only create and recreate write an absent file; only take
// replaces a file the Panel did not leave unchanged.
const (
	SiteFileTriggerStartup  = "startup"
	SiteFileTriggerChange   = "change"
	SiteFileTriggerCreate   = "create"
	SiteFileTriggerRecreate = "recreate"
	SiteFileTriggerTake     = "take"
)

// Typed reasons for unreadable, refused and failed outcomes.
const (
	SiteFileReasonSymlink      = "symlink"
	SiteFileReasonNotRegular   = "not_regular"
	SiteFileReasonPermission   = "permission"
	SiteFileReasonTooLarge     = "too_large"
	SiteFileReasonReadFailed   = "read_failed"
	SiteFileReasonWriteRefused = "write_refused"
	SiteFileReasonChanged      = "changed_since_shown"
	SiteFileReasonNginxRefused = "nginx_refused"
	// SiteFileReasonApacheRefused: apache2ctl -t refused the configuration
	// with the site's Apache file in it (D-055, A1a).
	SiteFileReasonApacheRefused = "apache_refused"
	// SiteFileReasonKeyPairRefused (fix round 3, decision 3): a certificate
	// and its key named by an Apache batch do not load together, so Apache
	// would stop on its reload; the batch's files were put back and Apache
	// was not reloaded.
	SiteFileReasonKeyPairRefused = "key_pair_refused"
	// SiteFileReasonNotRunningAfterReload (fix round 3, decision 3): after
	// the reload Apache was not shown running in its protected view; the
	// batch's files were put back.
	SiteFileReasonNotRunningAfterReload = "not_running_after_reload"
	SiteFileReasonReloadFailed          = "reload_failed"
	SiteFileReasonRenderFailed          = "render_failed"
	SiteFileReasonNotApplicable         = "not_applicable"
	SiteFileReasonPendingNotSet         = "pending_not_written"
	// SiteFileReasonConfigRefused: the service's own check refused the text
	// (php-fpm -t for a pool; D-031 second step), or the service manager did
	// not take it; the previous file was put back.
	SiteFileReasonConfigRefused = "config_refused"
	// SiteFileReasonStepRefused (R4c6, N3): the check as the site's account
	// was refused before it ran (the server lacks what the site's protection
	// needs); Detail is the step's whole line, the administrator's to correct.
	SiteFileReasonStepRefused = SiteStepRefusedReason
	// SiteFileReasonPerSitePHP (R3-0): the site's PHP runs in a PHP service
	// of its own (services.SitePHPPlaceOf), which this release reads and
	// never writes; the shared form's pool was not written over it.
	SiteFileReasonPerSitePHP = "per_site_php"
	// SiteFileReasonPerSitePHPGone (R3-0 fix round): the site's record names
	// a PHP service of its own, but neither its unit file nor its
	// configuration is on the server any more (SitePHPServiceFiles); the
	// site's PHP does not run, and nothing was written.
	SiteFileReasonPerSitePHPGone = "per_site_php_gone"
	// SiteFileReasonPerSitePHPIdentity (R3a fix round, A-S2): a change of a
	// site whose PHP runs in a service of its own did not prove that the
	// account it names is this site's (no subscription and domain sent, or
	// the account's home is not this site's home, or, second fix round M-2,
	// the site number's unit file names another account or home); nothing
	// was written.
	SiteFileReasonPerSitePHPIdentity = "per_site_php_identity"
	// R3a fix round (L-S2), with a successful outcome (unchanged) of the
	// same PHP version applied again to a site's own PHP service: the
	// owner's changed file was kept and the service runs from it and
	// answers (per_site_php_kept); and the sandbox proof could not confirm
	// the site's limits and protection on it, so the service was left
	// running (per_site_php_limits_unconfirmed). An earlier Panel reads the
	// outcome alone: applied.
	SiteFileReasonPerSitePHPKept              = "per_site_php_kept"
	SiteFileReasonPerSitePHPLimitsUnconfirmed = "per_site_php_limits_unconfirmed"
	// SiteFileReasonPerSitePHPRestarted (R3a third fix round, S3), with a
	// successful outcome (written) of the same PHP version applied again to
	// a site's own PHP service that ran: the socket the web server uses
	// failed its check, so the service was restarted once and answers now.
	// An earlier Panel reads the outcome alone: applied.
	SiteFileReasonPerSitePHPRestarted = "per_site_php_restarted"
	// SiteFileReasonPerSitePHPDropIn (R3a third fix round, S4), with a
	// successful outcome (unchanged) of the same PHP version applied again:
	// as per_site_php_limits_unconfirmed, and the owner's drop-in folder
	// beside the unit (celikphp-<id>.service.d) is among the kept files the
	// detail names. An earlier Panel reads the outcome alone: applied.
	SiteFileReasonPerSitePHPDropIn = "per_site_php_drop_in"
	// SiteFileReasonPerSitePHPVersionLocked, with a refused outcome of a
	// switch, Apply or creation of a site's own PHP service: the version's
	// shared PHP-FPM service is masked on this server (the security
	// emergency's lock, or the server owner's own choice: the Agent cannot
	// tell which; the Panel knows whether it holds a lock of the version);
	// nothing was changed and the site stays on its version. An earlier
	// Panel reads the outcome alone: refused.
	SiteFileReasonPerSitePHPVersionLocked = "per_site_php_version_locked"
)

// The forms of a site's PHP (R3-0, services.SitePHPPlaceOf): a pool of the
// distribution's shared PHP-FPM service of its version, or a PHP service of
// the site's own. On the wire "" is the shared form (every earlier request).
const (
	SitePHPFormShared  = "shared"
	SitePHPFormPerSite = "per_site"
)

// SitePHPServiceFiles (R3-0 fix round, additive) is the Agent's reading, for
// a site whose record names a PHP service of its own, of whether that
// service's two files are still on the server: its unit file and its
// configuration (InspectSiteFileResponse.PHPService, Agent.InspectSitePool
// with SitePHPFormPerSite). The Agent derives both paths from SiteID alone
// and reads only; anything at a path counts as there.
type SitePHPServiceFiles struct {
	SiteID     int
	Unit       string
	UnitFile   bool
	ConfigFile bool
}

// Gone says that neither file is on the server.
func (f SitePHPServiceFiles) Gone() bool { return !f.UnitFile && !f.ConfigFile }

// SitePHPServiceState is one site's own PHP service as systemd reports it
// (R3a part 5; Agent.SitePHPServicesV1, a read): the unit and its ActiveState
// ("active", "failed", "inactive", …) and UnitFileState ("enabled",
// "disabled", …). Read for Problems now and the site's PHP page.
type SitePHPServiceState struct {
	SiteID        int
	Unit          string
	ActiveState   string
	UnitFileState string
	// SocketUnsafe (R3a fix round, A-B1; additive: an Agent without it
	// sends "", read as "not checked") says why a running service's socket
	// folder is not root's with only the service's own socket in it.
	SocketUnsafe string
	// OwnerFiles (R3a fix round, L-S2; additive: an Agent without it sends
	// none) are the service's files that were changed on the server and
	// kept, CelikPanel's own text waiting beside each (<file>.celikpanel-
	// pending): the service runs from the owner's file, and the site's limits
	// in it are the owner's. R3a fourth fix round (minors 4 and 5): also the
	// unit's drop-in files (systemd's DropInPaths; each in a folder whose name
	// ends in ".d") while the running service's limits are not confirmed with
	// them; an earlier build sent the drop-in folder itself (".service.d").
	OwnerFiles []string `json:",omitempty"`
	// ListensEarlier (R3a second fix round, N-B1; additive: an Agent without
	// it sends false) says that the service's configuration still listens at
	// the published socket path, as an earlier build of this release wrote
	// it (a lab server): the service does not start again from it until Apply
	// writes it anew.
	ListensEarlier bool `json:",omitempty"`
	// LimitsUnconfirmed (R3a fifth fix round, SF-b; additive: an earlier
	// Agent sends "") is, while OwnerFiles names the unit's drop-in files,
	// what the sandbox proof could not confirm (bounded): the site's limits
	// are not confirmed, and the drop-ins are present and may be the cause.
	LimitsUnconfirmed string `json:",omitempty"`
}

// SitePHPServicesResponse lists every site's own PHP service on the server
// (each unit file celikphp-<id>.service in /etc/systemd/system); Error says
// why the list could not be read (never an empty list then).
type SitePHPServicesResponse struct {
	Services []SitePHPServiceState
	Error    string
}

// SitePHPServiceStopped says whether a site's own PHP service is not running:
// it failed, or it is inactive, enabled or not. R3a fix round (L-S1): a
// stopped and disabled service of a site whose record says it runs is a
// shown state with its press (Apply), never a silent one; only the security
// emergency's lock, which owns that state and says so, is left out (by the
// Panel, which knows the lock).
func (s SitePHPServiceState) Stopped() bool {
	return s.ActiveState == "failed" || s.ActiveState == "inactive"
}

// Disabled says whether the service does not start at boot.
func (s SitePHPServiceState) Disabled() bool {
	return s.UnitFileState != "enabled"
}

// RemoveSitePHPServiceRequest asks the Agent to remove one site's own PHP
// service the way a site's deletion does (R3a part 5, B): when the site
// stops being a PHP site, or when a switch to PHP that wrote it is undone.
// The Panel sends it only after nginx no longer sends PHP to that service.
type RemoveSitePHPServiceRequest struct {
	ExpectedBuildCommit string
	SiteID              int
	// Username and Home are the site's account and immutable home (alpha.157
	// thirteenth fix round, additive): a unit file at the site's number that
	// runs as another account and does not bind this site's home is another
	// site's and
	// is left as it is; with a unit file there, an empty one is refused and
	// nothing is changed.
	Username string
	Home     string
	// DomainID: the Agent proves Home against it first (Home is the home of
	// the request's site; one not proved for the id is refused).
	DomainID int `json:",omitempty"`
}

// RemoveSitePHPServiceResponse: Removed is true once no file of the service
// is left loaded (nothing there counts as removed); Aside names the files an
// owner had changed, moved aside and kept; Error says why it was not removed.
type RemoveSitePHPServiceResponse struct {
	Removed bool
	Aside   []string
	Error   string
}

// SiteConfigExists: site creation found a vhost file at the site's path that
// CelikPanel did not leave unchanged; it was kept and the site was not
// created. Additive CreateSiteResponse.ErrorCode.
const SiteConfigExists = "site_config_exists"

// SiteFileResult is one site file's classification and what an operation did
// with it. Paths are this server's paths; the Panel shows them to an
// administrator. The body of a file never travels in this struct.
type SiteFileResult struct {
	Kind    string
	Path    string
	State   string
	Outcome string
	Reason  string
	// Detail is one bounded line (for nginx_refused: nginx's own line).
	Detail string
	// AdministratorDetail (A1b fix round 1, review B R1; additive) is for
	// the server's administrator only: a key_pair_refused caused by another
	// site's certificate names that site, its file and the cause here, while
	// Detail, for whoever saved, names no other site, domain or path.
	AdministratorDetail string `json:",omitempty"`
	AdoptedFrom         string
	// RenderSHA256 is the digest of the Panel's text (the body under the
	// header) for this operation's inputs.
	RenderSHA256 string
	// WrittenSHA256 is the body digest the file on disk now declares and
	// carries, when it is the Panel's text after this operation.
	WrittenSHA256 string
	// FileSHA256 is the digest of the whole file on disk after the operation
	// ("" when there is none).
	FileSHA256    string
	PendingPath   string
	PendingSHA256 string
	BackupPath    string
	// IncludeDir is the owner's include directory for the site.
	IncludeDir string
	// Enabled describes sites-enabled/<domain>.conf: "link" (the link to this
	// file), "absent", or "other" (anything else; never touched).
	Enabled string
	// Reloaded is true when this operation reloaded nginx.
	Reloaded bool

	// D-031 step 1b, additive. ManagedDir is the Panel's own include
	// directory of the site (the ACME HTTP-01 location lives there, not in
	// the vhost); ManagedInclude is the exact line a vhost needs to read it.
	ManagedDir     string
	ManagedInclude string
	// ChallengeFile is what happened to the challenge file in ManagedDir
	// (SiteFileChallenge*); "" when the operation did not look at it.
	ChallengeFile string
	// TrafficLog (alpha.118, additive) is what happened to the site's traffic
	// log setting in ManagedDir (SiteFileChallenge* words: written,
	// unchanged, kept, failed); "" when the operation did not look at it.
	TrafficLog string
	// SiteParts (alpha.128, additive) is what happened to each of the site's
	// web server setting files in ManagedDir, by file name (settings.site,
	// directives.site, and the http-level files they need): the challenge
	// words or SitePart*. Nil when the operation carried no web settings.
	SiteParts map[string]string
	// Validation is, for a kept file (owner-edited, foreign, unknown origin),
	// whether a certificate for the site can be validated without changing
	// the file (SiteFileValidation*); "" for any other file.
	Validation string
	// CertificateReferenced: the kept file has the line `ssl_certificate
	// <path>;` for the certificate path of this render.
	CertificateReferenced bool
	// The validation probe (additive; only when the operation asked for it).
	// ValidationName is the first name that did not answer the probe, and
	// ValidationStatus the HTTP status nginx gave for it (0: none); for
	// SiteFileValidationUnknown, ValidationDetail says why the probe could
	// not be made.
	ValidationName   string
	ValidationStatus int
	ValidationDetail string
	// Additive (set11 cell A6, 2026-10-11). ValidationAddress is the address
	// the probe asked: for a name that did not serve the probe, the address
	// that answered; for ready, every address asked (comma-separated); for
	// SiteFileValidationUnknown, the address that did not answer or could not
	// be asked. ValidationUnknownReason is SiteFileValidationUnknown*, ""
	// when the reason is that nginx did not answer (or an older Agent).
	ValidationAddress       string
	ValidationUnknownReason string

	// Additive (set10 scenario g). SystemError is the system's error name for
	// a refused replacement ("EPERM", "EROFS", "EACCES", …): the one the write
	// got, or, on a read, the one a write would get given Protection. "" when
	// none is known. Protection is SiteFileProtection*.
	SystemError string
	Protection  string

	// Restore, additive (2026-10-11), only with Outcome failed: whether the
	// Agent put the previous bytes back and the service took them again
	// (SiteFileRestoreConfirmed; since set12 also when the service's check
	// refused the put-back configuration and the service was deliberately not
	// reloaded, or was not running before: Service says which), or the
	// restore or the reload after it failed (SiteFileRestoreUnconfirmed; the Agent's error
	// then says "rollback incomplete"). "" from an older Agent: the Panel
	// treats it as unconfirmed.
	Restore string

	// Additive (set12 cell RP1, 2026-10-11), only with Outcome failed: what
	// happened to the service after the previous file was put back
	// (SiteFileService*). Before reloading the put-back configuration the
	// service's own check runs on it (php-fpm -t, nginx -t, systemd-analyze
	// verify); when the check refuses it, the service is NOT reloaded and keeps
	// the configuration it loaded before (Service not_reloaded, ServiceReason
	// config_refused_elsewhere, ServiceCheck the check's first line). "" from
	// an older Agent.
	Service       string
	ServiceReason string
	ServiceCheck  string
	// ServiceActive is `systemctl is-active` of the service after the
	// operation: "true", "false" or "unknown" (SiteFileServiceActive*).
	ServiceActive string
	// LimitsWhy (R3a fifth fix round, SF-b; additive: an earlier Agent sends
	// ""), with reason per_site_php_limits_unconfirmed or per_site_php_drop_in:
	// what the sandbox proof of a site's own PHP service could not confirm,
	// bounded; the service runs and was not stopped.
	LimitsWhy string `json:",omitempty"`
}

// What the Agent knows of a failed operation's restore (SiteFileResult.Restore).
const (
	SiteFileRestoreConfirmed   = "confirmed"
	SiteFileRestoreUnconfirmed = "unconfirmed"
)

// What happened to the service after a put-back (SiteFileResult.Service).
const (
	// SiteFileServiceReloaded: the check passed and the service was reloaded
	// with the put-back configuration (for an application unit: restarted
	// with try-restart).
	SiteFileServiceReloaded = "reloaded"
	// SiteFileServiceNotReloaded: the check refused the put-back
	// configuration (ServiceReason config_refused_elsewhere) or could not be
	// run (check_unavailable); the service was not reloaded.
	SiteFileServiceNotReloaded = "not_reloaded"
	// SiteFileServiceNotRunning: the service was not running before the
	// operation; it was neither reloaded nor started.
	SiteFileServiceNotRunning = "not_running"
	// SiteFileServiceReloadFailed: the check passed and the reload failed.
	SiteFileServiceReloadFailed = "reload_failed"
	// SiteFileServiceRestarted (fix round 3, decision 3): Apache did not run
	// in its view after the reload; after the put-back it was started again
	// and shown running in its protected view.
	SiteFileServiceRestarted = "restarted"
	// SiteFileServiceStoppedDuringChange (fix round 4, review 3B, S1): Apache
	// was stopped by someone else during the change (its unit inactive, not
	// failed); after the put-back it was not started and stays stopped.
	SiteFileServiceStoppedDuringChange = "stopped_during_change"
	// SiteFileServiceUnchanged (A1b, review 3B RB3; additive): Apache's
	// check, or its key pair check, refused the batch before any reload; the
	// files were put back and Apache was not reloaded: it never loaded any
	// of the batch and keeps serving what it loaded before.
	SiteFileServiceUnchanged = "unchanged"
)

// Why a service was not reloaded after a put-back (SiteFileResult.ServiceReason).
const (
	SiteFileServiceReasonConfigRefusedElsewhere = "config_refused_elsewhere"
	SiteFileServiceReasonCheckUnavailable       = "check_unavailable"
)

// `systemctl is-active` of a service (SiteFileResult.ServiceActive).
const (
	SiteFileServiceActiveTrue    = "true"
	SiteFileServiceActiveFalse   = "false"
	SiteFileServiceActiveUnknown = "unknown"
)

// What happened to the Panel's challenge file (D-031 step 1b).
const (
	SiteFileChallengeWritten   = "written"
	SiteFileChallengeUnchanged = "unchanged"
	// SiteFileChallengeKept: the file in the Panel's directory is not the
	// Panel's unchanged text; it was kept and not replaced.
	SiteFileChallengeKept = "kept"
	// SiteFileChallengeFailed: it could not be written, or nginx refused the
	// configuration with it and it was put back.
	SiteFileChallengeFailed = "failed"
	// SiteFileChallengeAbsent and SiteFileChallengeDiffers are read-only
	// observations (the domain screen's inspection).
	SiteFileChallengeAbsent  = "absent"
	SiteFileChallengeDiffers = "differs"
)

// Whether a kept file lets a certificate be validated (D-031 step 1b).
const (
	// Measured by a probe (services/managed_vhost_probe.go), never read from
	// the file's text: ready means nginx served the probe under every name.
	SiteFileValidationReady = "ready"
	// SiteFileValidationIncludeMissing: nginx did not serve the probe under
	// one of the site's own names (the file's port-80 block does not read the
	// Panel's directory, or answers otherwise).
	SiteFileValidationIncludeMissing = "include_missing"
	// SiteFileValidationNamesMissing: the site's names were served, but not a
	// validation-only name such as mail.<domain>.
	SiteFileValidationNamesMissing = "names_missing"
	// SiteFileValidationChallengeKept: the challenge file in the Panel's
	// directory was changed outside CelikPanel and was kept.
	SiteFileValidationChallengeKept = "challenge_kept"
	// SiteFileValidationChallengeFailed: the challenge file could not be
	// written, or nginx refused the configuration with it.
	SiteFileValidationChallengeFailed = "challenge_failed"
	// SiteFileValidationUnknown: the probe could not be made (nginx did not
	// answer on port 80, or the probe file could not be written), so whether
	// the file lets the validation run is not known. Never "not ready".
	SiteFileValidationUnknown = "unknown"
	// SiteFileValidationUnknownAddressNotLocal (ValidationUnknownReason): the
	// site's port-80 block listens on an address (ValidationAddress) that is
	// not an address of this server, so the probe cannot be sent to it from
	// this server.
	SiteFileValidationUnknownAddressNotLocal = "address_not_local"
)

// SiteFileBatchItem is one item of a start-up batch.
type SiteFileBatchItem struct {
	DomainID int
	SiteID   int
	File     SiteFileResult
	// Error is this item's own failure (render input refused, challenge root
	// not prepared); the other items went on.
	Error string
}

// SiteFileCounts is the start line's summary.
type SiteFileCounts struct {
	Written    int
	Unchanged  int
	Kept       int
	Foreign    int
	Unknown    int
	Unreadable int
	Missing    int
	Adopted    int
	Failed     int
}

// InspectSiteFileResponse is the read-only answer for the domain screen. Diff
// is a unified diff of the file on disk against the Panel's text, bounded in
// size, with lines that look like credentials hidden.
type InspectSiteFileResponse struct {
	File          SiteFileResult
	Diff          string
	DiffTruncated bool
	Error         string
	// PHPService (R3-0 fix round, additive): for a pool read of a site whose
	// record names its own PHP service, whether that service's files are
	// still on the server.
	PHPService *SitePHPServiceFiles `json:",omitempty"`
}

// The operations of the site's PHP-FPM pool file (D-031 second step,
// 2026-10-11). Inspect reads; every other one classifies the file first and
// writes only what the render rule allows.
const (
	SitePoolOperationInspect  = "inspect"
	SitePoolOperationSave     = "save"
	SitePoolOperationSwitch   = "switch"
	SitePoolOperationTake     = "take"
	SitePoolOperationRecreate = "recreate"
	SitePoolOperationApply    = "apply"
	// SitePoolOperationCreate writes the site's pool where none is (trigger
	// "create"): a site that becomes a PHP site after it was created as
	// another type (static, Node, proxy, forwarding). An existing pool is
	// classified as for every other write; one the owner changed is kept.
	SitePoolOperationCreate = "create"
	// SitePoolOperationSettings (alpha.128) writes the site's own PHP
	// values (SitePoolRequest.PHPSettings) and, when PHPSettings.Processes
	// is set, its process count; every other pool value is kept.
	SitePoolOperationSettings = "settings"
)

// SitePHPSettings (alpha.128, docs/SITE-LIMITS.md) are a site's own PHP
// values, rendered into its pool: the limits as php_admin_value (an
// application cannot raise them), the free choices as php_value/php_flag.
// A zero or empty field is "no value of its own": nothing is rendered and
// the server's php.ini applies. Processes is the pool's pm.max_children
// (0 keeps the pool's).
type SitePHPSettings struct {
	MemoryMB      int    `json:",omitempty"`
	TimeS         int    `json:",omitempty"`
	UploadMB      int    `json:",omitempty"`
	InputVars     int    `json:",omitempty"`
	Processes     int    `json:",omitempty"`
	DisplayErrors string `json:",omitempty"`
	ErrorLevel    string `json:",omitempty"`
	Timezone      string `json:",omitempty"`
	ShortOpenTag  string `json:",omitempty"`
}

// SitePHPLimits are the effective ceilings every render keeps the site's
// values within (0: no ceiling). Known is false when the Panel sent none:
// only the fixed bounds apply (a pool's 200 processes). Inherit* are the
// ceilings below the server's own level (a plan's, a reseller's): a site
// without its own value whose php.ini value is above one gets the ceiling
// written, so a plan's limit holds for every site of the plan.
type SitePHPLimits struct {
	Known            bool `json:",omitempty"`
	MemoryMB         int  `json:",omitempty"`
	TimeS            int  `json:",omitempty"`
	UploadMB         int  `json:",omitempty"`
	InputVars        int  `json:",omitempty"`
	Processes        int  `json:",omitempty"`
	InheritMemoryMB  int  `json:",omitempty"`
	InheritTimeS     int  `json:",omitempty"`
	InheritUploadMB  int  `json:",omitempty"`
	InheritInputVars int  `json:",omitempty"`
}

// SitePHPSettingsSite names one site for SitePHPSettingsRequest.
type SitePHPSettingsSite struct {
	SiteID     int
	Domain     string
	Username   string
	PHPVersion string
	// PHPForm (R3-0, additive): SitePHPFormPerSite reads the site's own PHP
	// service's configuration instead of a pool file; "" is the shared form.
	PHPForm string `json:",omitempty"`
}

// SitePHPSettingsRequest asks the Agent for what the sites' pools and the
// server hold (Agent.SitePHPSettingsV1). It reads only.
type SitePHPSettingsRequest struct {
	ExpectedBuildCommit string
	Sites               []SitePHPSettingsSite
}

// SitePHPServerValues are a PHP version's php.ini values as written ("" when
// the file does not set the key: PHP's built-in default applies).
type SitePHPServerValues struct {
	MemoryLimit       string `json:",omitempty"`
	MaxExecutionTime  string `json:",omitempty"`
	UploadMaxFilesize string `json:",omitempty"`
	PostMaxSize       string `json:",omitempty"`
	MaxInputVars      string `json:",omitempty"`
	DisplayErrors     string `json:",omitempty"`
	ErrorReporting    string `json:",omitempty"`
	Timezone          string `json:",omitempty"`
	ShortOpenTag      string `json:",omitempty"`
}

// SitePHPSettingsState is one site's answer. PoolState is the pool file's
// D-031 state; Own the values CelikPanel's text of the pool carries;
// Processes its pm.max_children. NginxUploadOwner / NginxTimeoutOwner name
// another file of the site (an application's include, the owner's file) that
// sets client_max_body_size / fastcgi_read_timeout: CelikPanel then writes
// neither, and the value there (NginxUploadMB, NginxTimeoutS) applies.
// SettingsFileState is the state of the site's site-settings.conf.
type SitePHPSettingsState struct {
	SiteID            int
	PoolState         string `json:",omitempty"`
	Own               SitePHPSettings
	Processes         int                 `json:",omitempty"`
	Server            SitePHPServerValues `json:",omitempty"`
	NginxUploadOwner  string              `json:",omitempty"`
	NginxUploadMB     int                 `json:",omitempty"`
	NginxTimeoutOwner string              `json:",omitempty"`
	NginxTimeoutS     int                 `json:",omitempty"`
	SettingsFileState string              `json:",omitempty"`
	// MailLineDue: CelikPanel's unchanged text of the pool does not carry the
	// mail() line it should have now (services/site_php_mail.go).
	MailLineDue bool   `json:",omitempty"`
	Error       string `json:",omitempty"`
}

// SitePHPSettingsResponse answers SitePHPSettingsRequest, one entry per site.
type SitePHPSettingsResponse struct {
	Sites []SitePHPSettingsState
	Error string `json:",omitempty"`
}

// SiteSettingsIncludeRequest writes the site's nginx settings file
// (celikpanel-managed.d/<domain>/site-settings.conf, Agent.ApplySiteSettingsIncludeV1):
// client_max_body_size UploadMB m and fastcgi_read_timeout TimeoutS s, each
// only when set and not already set by another file of the site. Both zero
// removes CelikPanel's file.
type SiteSettingsIncludeRequest struct {
	ExpectedBuildCommit string
	Domain              string
	// DomainID: the Agent proves the site's home against it first.
	DomainID int `json:",omitempty"`
	UploadMB int `json:",omitempty"`
	TimeoutS int `json:",omitempty"`
	// WebServer (D-055, A1a, additive) is the web server the site is
	// recorded on (sites.web_server). The Agent writes the site's files with
	// that web server's writer and refuses, with a code, when it is not the
	// one installed. "" is nginx (an older Panel).
	WebServer string `json:",omitempty"`
}

// Outcomes of SiteSettingsIncludeResponse.
const (
	SiteSettingsIncludeWritten   = "written"
	SiteSettingsIncludeRemoved   = "removed"
	SiteSettingsIncludeUnchanged = "unchanged"
	SiteSettingsIncludeKept      = "kept"
	SiteSettingsIncludeRefused   = "refused"
)

// SiteSettingsIncludeResponse: Outcome, the file, which directives another
// file owns, and for a refusal nginx's first line (Detail) and whether the
// previous file is back (Restored).
type SiteSettingsIncludeResponse struct {
	Outcome      string
	Path         string `json:",omitempty"`
	UploadOwner  string `json:",omitempty"`
	TimeoutOwner string `json:",omitempty"`
	Detail       string `json:",omitempty"`
	Restored     bool   `json:",omitempty"`
	Error        string `json:",omitempty"`
	// TookOverFrom (alpha.128): the application's include that gave its
	// upload line up to the site setting (written again without it).
	TookOverFrom string `json:",omitempty"`
}

// SitePoolValues are the process-manager settings CelikPanel renders into a
// site's pool (the pool page's form). The pool's identity (user, group,
// socket, socket owner and mode) is the site's and never the caller's.
type SitePoolValues struct {
	PM                string
	PMMaxChildren     int
	PMStartServers    int
	PMMinSpareServers int
	PMMaxSpareServers int
	PMMaxRequests     int
}

// SitePoolRequest names one hosted site's PHP-FPM pool. Username is the
// site's system user (services.SiteUsername of the domain); the Agent renders
// the identity lines from it and this host's layout.
type SitePoolRequest struct {
	ExpectedBuildCommit string
	SiteID              int
	Username            string
	PHPVersion          string
	Operation           string
	// NewPHPVersion is the target of SitePoolOperationSwitch.
	NewPHPVersion string
	// Values are the pool page's settings (SitePoolOperationSave).
	Values               *SitePoolValues
	RecordedSHA256       string
	ExpectedFileSHA256   string
	ExpectedRenderSHA256 string
	// Uploads (alpha.118, D-044): SitePoolUploadsOff while the subscription's
	// disk is full (the pool carries php_admin_flag[file_uploads] = off),
	// SitePoolUploadsOn under the limit, "" keeps what CelikPanel's current
	// text of the pool says. A string, not a *bool: net/rpc's gob drops a
	// pointer to false, so "uploads on again" arrived as "keep" and the line
	// stayed after the limit was lifted (alpha.118 lab, D4).
	Uploads string `json:",omitempty"`
	// PHPSettings (alpha.128) are the site's own PHP values for
	// SitePoolOperationSettings; other operations keep the pool's.
	PHPSettings SitePHPSettings `json:",omitempty"`
	// PHPLimits (alpha.128) are the ceilings every render keeps the pool
	// within (a lowered plan ceiling takes effect at the next render).
	PHPLimits SitePHPLimits `json:",omitempty"`
	// PHPForm (R3-0, additive) is the form the site's record names
	// (services.SitePHPPlaceOf): SitePHPFormPerSite inspects the site's own
	// PHP service's configuration and refuses every write; "" is the shared
	// form.
	PHPForm string `json:",omitempty"`
	// Slice (R3a, additive) is the site's limits, sent with a request for a
	// site whose PHP runs in a service of its own: a version switch, or the
	// same version chosen again, writes that service's unit in its slice.
	Slice *SiteSlice `json:",omitempty"`
	// OwnServiceEnable and OwnServiceStart (R3a part 5, additive) are sent
	// only by the security emergency's move of a site whose own PHP service
	// its lock stopped and disabled on the version the site leaves: after the
	// switch that service is enabled again (only where the lock disabled it)
	// and started and proven to answer (only where it ran before the lock),
	// on the new version. A failure puts the previous version's files back
	// and leaves the service stopped and disabled, as the lock left it.
	OwnServiceEnable bool `json:",omitempty"`
	OwnServiceStart  bool `json:",omitempty"`
	// SubscriptionID and DomainID (R3a fix round, A-S2; additive) are the
	// site's immutable identity. For a site whose PHP runs in a service of
	// its own the Agent derives the site home from them and proves that the
	// account named by Username lives there before it writes anything; a
	// request without them (an earlier Panel) or whose account lives
	// elsewhere is refused (SiteFileReasonPerSitePHPIdentity), never taken
	// by the name alone. The shared form does not read them.
	SubscriptionID int `json:",omitempty"`
	DomainID       int `json:",omitempty"`
	// Domain is the site's canonical domain name from the Panel's own row of
	// DomainID: the site's home is named after it (<sites>/<domain>). The
	// Agent refuses a name that is not already canonical.
	Domain string `json:",omitempty"`
}

// SitePoolRequest.Uploads values.
const (
	SitePoolUploadsKeep = ""
	SitePoolUploadsOff  = "off"
	SitePoolUploadsOn   = "on"
)

// SitePoolUploadsFor is the Uploads value of a known disk state.
func SitePoolUploadsFor(blocked bool) string {
	if blocked {
		return SitePoolUploadsOff
	}
	return SitePoolUploadsOn
}

// ApplySiteFileResponse is a pool operation's answer. File is nil only when
// Error says why nothing was classified.
type ApplySiteFileResponse struct {
	File  *SiteFileResult
	Error string
}
