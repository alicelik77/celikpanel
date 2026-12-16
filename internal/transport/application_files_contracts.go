package transport

import "time"

// Application process and one-click installer RPC contracts.
type AppApplyRequest struct {
	SiteID int `json:"site_id"`
	// DomainID: the Agent proves the home WorkDir lies in against it first
	// (cmd/agent/site_step_proof.go).
	DomainID    int    `json:"domain_id"`
	Description string `json:"description"`
	WorkDir     string `json:"work_dir"`
	Command     string `json:"command"`
	Port        int    `json:"port"`
	NodeVersion string `json:"node_version"`
	RunAsUser   string `json:"run_as_user,omitempty"`

	// D-031 second step, additive (an older Panel leaves them empty: the
	// "change" rule). Trigger is SiteFileTrigger*; take, apply and recreate
	// are the site configuration page's choices. RecordedSHA256 is the body
	// digest the Panel's ledger last recorded for the unit; the Expected
	// digests bind "take" to what the owner was shown.
	Trigger              string `json:"trigger,omitempty"`
	RecordedSHA256       string `json:"recorded_sha256,omitempty"`
	ExpectedFileSHA256   string `json:"expected_file_sha256,omitempty"`
	ExpectedRenderSHA256 string `json:"expected_render_sha256,omitempty"`
	// ExpectedBuildCommit binds ApplyAppUnit and InspectAppUnit to the
	// Panel's build, as the pool's RPCs are (2026-10-11).
	ExpectedBuildCommit string `json:"expected_build_commit"`
	// KeepStopped (alpha.117, additive): write the unit but neither enable
	// nor start it. A failed security emergency move puts the application
	// back on its withdrawn version this way, so it never runs there.
	KeepStopped bool `json:"keep_stopped,omitempty"`
	// SandboxMove (alpha.127, additive): the administrator's move of a
	// Node.js site into the site sandbox (docs/SITE-SANDBOX.md §6). Without
	// it a unit an earlier release wrote keeps that release's text; a new
	// site and a unit already in the sandbox get the sandbox either way.
	SandboxMove bool `json:"sandbox_move,omitempty"`
	// NoStart (alpha.127, additive): write the unit and reload systemd, but
	// change nothing about whether the application runs (a stopped
	// application moved by the administrator stays stopped).
	NoStart bool `json:"no_start,omitempty"`
	// Slice (S4 R2a, additive): the site's slice and its limits. A unit
	// that is not running (or SandboxMove's restart) goes into it; a
	// running unit stays where it runs until the site is moved.
	Slice *SiteSlice `json:"slice,omitempty"`
}

type AppApplyResponse struct {
	Unit  string `json:"unit"`
	Error string `json:"error,omitempty"`
	// File is the unit file's classification and what the operation did with
	// it (D-031 second step). Additive: nil from an older Agent.
	File *SiteFileResult `json:"file,omitempty"`
	// Sandbox is what the site sandbox did (alpha.127); nil from an older
	// Agent.
	Sandbox *NodeSandboxResult `json:"sandbox,omitempty"`
}

// NodeSandboxResult says which protection a Node.js site's unit has after
// ApplyAppUnit and what the proof found (alpha.127, docs/SITE-SANDBOX.md).
type NodeSandboxResult struct {
	// Generation is the sandbox generation of the unit now on disk (0: the
	// earlier release's unit, outside the sandbox).
	Generation int    `json:"generation"`
	Level      string `json:"level,omitempty"`
	// Reason names why the unit is not in the sandbox, or why the move was
	// put back: shared_account, app_folder, unit_edited, a proof code, or
	// not_running / not_listening (the application did not answer).
	Reason string `json:"reason,omitempty"`
	Detail string `json:"detail,omitempty"`
	// Port and Holder (R4a fourth fix round, N-M7): a start refused with
	// reason reach_entry because another account holds its port - the port
	// and that account's kind (ReachHolder*); empty otherwise.
	Port   int    `json:"port,omitempty"`
	Holder string `json:"holder,omitempty"`
	// Proof is the sandbox proof of the running unit (nil: not run, the
	// application was not running).
	Proof *SandboxProof `json:"proof,omitempty"`
	// PutBack: the move was proved wrong and the earlier unit was written
	// and started again.
	PutBack bool `json:"put_back,omitempty"`
	// Stopped: a unit in the sandbox failed its proof and was stopped, not
	// published.
	Stopped bool `json:"stopped,omitempty"`
}

type AppControlRequest struct {
	SiteID int    `json:"site_id"`
	Action string `json:"action"`
	// Slice (alpha.149, additive): the site's slice and its limits; a start
	// of a unit that does not run writes it into the slice first.
	Slice *SiteSlice `json:"slice,omitempty"`
	// RunAsUser and Port (R4a fix round, decision D-1; additive): the
	// program's account and port as the records hold them. A start or
	// restart puts the port's reach entry in place first, as the unit's
	// write does (ApplyAppUnit); an entry that cannot be written stops the
	// start with its reason.
	RunAsUser string `json:"run_as_user,omitempty"`
	Port      int    `json:"port,omitempty"`
}

type AppStatusResponse struct {
	Exists   bool   `json:"exists"`
	Active   string `json:"active"`
	PID      int    `json:"pid"`
	MemoryMB int64  `json:"memory_mb"`
	CPUUsec  int64  `json:"cpu_usec"`
	Uptime   string `json:"uptime"`
	// SandboxGeneration is the sandbox generation of the unit file (0: an
	// earlier release's unit outside the sandbox; alpha.127, additive).
	SandboxGeneration int `json:"sandbox_generation"`
	// UnitRead: the unit file was read, so SandboxGeneration is known.
	UnitRead bool `json:"unit_read"`
}

// NodeSiteInstallRequest starts a Node.js site's install step (alpha.127):
// npm ci (or npm install without a lock file), then npm run build when
// Build. It runs as the transient unit celikappinst-<site id> in the site
// sandbox. RequestID makes a repeat (a lost answer) return the first
// answer; a second step while one runs is refused.
type NodeSiteInstallRequest struct {
	ExpectedBuildCommit string `json:"expected_build_commit"`
	RequestID           string `json:"request_id"`
	SiteID              int    `json:"site_id"`
	Domain              string `json:"domain"`
	// DomainID: the Agent proves the site's home against it first.
	DomainID    int    `json:"domain_id"`
	WorkDir     string `json:"work_dir"`
	RunAsUser   string `json:"run_as_user"`
	NodeVersion string `json:"node_version"`
	Build       bool   `json:"build"`
	// Script (alpha.128, additive): run only this package.json script
	// (npm run <script>) in the same sandbox, no install.
	Script string `json:"script,omitempty"`
	// Slice (S4 R2a, additive): the step runs in the site's slice.
	Slice *SiteSlice `json:"slice,omitempty"`
}

// NodeSiteInstallStatusRequest reads a site's install step (read-only).
type NodeSiteInstallStatusRequest struct {
	SiteID int `json:"site_id"`
	// DomainID: with WorkDir, the Agent proves the site's home against it
	// before it reads package.json.
	DomainID int `json:"domain_id,omitempty"`
	// WorkDir (alpha.128, additive): the site's folder, so the answer can
	// list package.json's scripts.
	WorkDir string `json:"work_dir,omitempty"`
}

// NodeSiteInstallResponse is the install step's state: Phase is "" (none ran),
// running, succeeded or failed. Class says what kind of answer a refusal
// is (RuntimeApp* classes: verified, prerequisite, unknown).
type NodeSiteInstallResponse struct {
	RequestID string `json:"request_id,omitempty"`
	Phase     string `json:"phase"`
	Clean     bool   `json:"clean,omitempty"`
	Build     bool   `json:"build,omitempty"`
	// Script (alpha.128, additive): the package script the step ran;
	// Scripts: the scripts package.json offers now (status reads only).
	Script    string   `json:"script,omitempty"`
	Scripts   []string `json:"scripts,omitempty"`
	StartedAt string   `json:"started_at,omitempty"`
	EndedAt   string   `json:"ended_at,omitempty"`
	Lines     []string `json:"lines,omitempty"`
	Class     string   `json:"class,omitempty"`
	Reason    string   `json:"reason,omitempty"`
	Error     string   `json:"error,omitempty"`
}

type AppLogsRequest struct {
	SiteID int `json:"site_id"`
	Lines  int `json:"lines"`
}

type AppLogsResponse struct {
	Lines []string `json:"lines"`
	Error string   `json:"error,omitempty"`
}

type InstallWordPressRequest struct {
	ExpectedBuildCommit string `json:"expected_build_commit"`
	OperationID         string `json:"operation_id"`
	SiteID              int    `json:"site_id"`
	SubscriptionID      int    `json:"subscription_id"`
	DomainID            int    `json:"domain_id"`
	Domain              string `json:"domain"`
	DBName              string `json:"db_name"`
	DBUser              string `json:"db_user"`
	DBPass              string `json:"db_pass"`
	DBHost              string `json:"db_host"`
	Username            string `json:"username"`
}

type InstallWordPressResponse struct {
	Installed        bool   `json:"installed"`
	CompensationSafe bool   `json:"compensation_safe"`
	Detail           string `json:"detail,omitempty"`
	Error            string `json:"error,omitempty"`
	// ErrorKind (additive, 13 Dec 2026) is one of the AppFail* kinds when
	// the Agent knows why nothing was installed: AppFailContent (the public
	// folder holds the site's own files), AppFailUnavailable (it could not be
	// read) or AppFailDownload. Empty for every other failure.
	ErrorKind string `json:"error_kind,omitempty"`
}

// CronNotInstalled is the exact error text every cron RPC returns when the
// server has no cron implementation (no `crontab` command). The text is the
// one earlier Agents already returned from AddCronJob, so a Panel that matches
// it exactly classifies old and new Agents alike; the Panel turns it into the
// typed CRON_NOT_INSTALLED answer and never shows the raw line (D-024).
// CronNotInstalled, sunucuda hiçbir cron uygulaması yokken her cron RPC'sinin
// döndürdüğü tam hata metnidir. Eski Agent'ların AddCronJob'dan döndürdüğü
// metnin aynısıdır; Panel onu tipli CRON_NOT_INSTALLED yanıtına çevirir.
const CronNotInstalled = "cron is not installed on this server"

// SiteFilePathMissing, SiteFileRootMissing and SiteFilePathExists are the
// exact Agent answers of the file-manager RPCs for a path that does not
// exist, a site whose web folder itself is gone, and a name that is already
// taken. The Panel turns them into FILE_NOT_FOUND (404), FILE_ROOT_MISSING
// (404) and FILE_EXISTS (409) with guidance instead of a bare 500 (final
// alpha.113 acceptance run 2, D-024).
// SiteFilePathMissing, SiteFileRootMissing ve SiteFilePathExists, dosya
// yöneticisi RPC'lerinin olmayan yol, kendisi olmayan web klasörü ve zaten
// alınmış ad için verdiği tam Agent yanıtlarıdır.
const (
	SiteFilePathMissing = "site file path does not exist"
	SiteFileRootMissing = "site web folder does not exist"
	SiteFilePathExists  = "site file path already exists"
)

// MailConfigurationBusy and SiteCertificateBusy are the exact Agent answers
// when another mail-configuration or site-certificate change holds the host
// lock. The Panel answers them as HOST_MUTATION_BUSY (another CelikPanel
// change is running; wait and retry) instead of a masked INTERNAL error. The
// texts are the ones earlier Agents already returned.
// MailConfigurationBusy ve SiteCertificateBusy, başka bir posta yapılandırma
// ya da site sertifikası değişikliği kilidi tutarken Agent'ın tam
// yanıtlarıdır; Panel onları HOST_MUTATION_BUSY olarak yanıtlar.
const (
	MailConfigurationBusy = "mail configuration is busy; retry the mailbox password update"
	SiteCertificateBusy   = "another site certificate operation is already running; retry shortly"
)

// The four fixed answers below are the cron RPC refusals that protect the
// owner's crontab (D-022, D-024; 8 Oct 2026). The Panel matches each exactly
// and never shows the raw line. Before them a crontab that could not be read
// was treated as empty: the list said "no tasks" and the next added task
// replaced the whole file.
//
//   - CronStateUnreadable: `crontab -l` failed for a reason other than "this
//     user has no crontab". The state is unknown; nothing is listed or written.
//   - CronVersionRequired: a change arrived without the version of the crontab
//     it was built from. A page that never loaded the list cannot write.
//   - CronStateChanged: the crontab is no longer the one the change was built
//     from. Nothing is written; the screen reloads.
//   - CronJobDuplicate: the same schedule and command already exist.
//
// Aşağıdaki dört sabit yanıt, sahibin crontab'ını koruyan cron RPC retleridir.
// Panel her birini tam metinle eşler ve ham satırı göstermez. Bunlardan önce
// okunamayan crontab boş sayılıyordu: liste "görev yok" diyor, eklenen ilk
// görev bütün dosyanın yerine geçiyordu.
const (
	CronStateUnreadable = "the current crontab could not be read; nothing was changed"
	CronVersionRequired = "the cron request carried no version of the crontab it was built from; nothing was changed"
	CronStateChanged    = "the crontab is not the one the cron request was built from; nothing was changed"
	CronJobDuplicate    = "a cron job with the same schedule and command already exists; nothing was changed"
	// Two lines of the crontab are the same job; which of them a change or a
	// delete means cannot be known.
	// Crontab'ın iki satırı aynı görevdir; bir değişikliğin hangisini
	// kastettiği bilinemez.
	CronJobAmbiguous = "two lines of the crontab are the same cron job; nothing was changed"
	// S4 R1, second fix round: the task is a line not made in CelikPanel;
	// it is not edited or enabled until the administrator keeps it.
	// CelikPanel'de yapılmamış satır, yönetici tutmadan değiştirilmez.
	CronJobOutsidePanel = "the cron job is a line not made in CelikPanel; it is kept or deleted, not changed; nothing was changed"
)

// Cron RPC contracts.
type CronJob struct {
	ID       string `json:"id"`
	Schedule string `json:"schedule"`
	Command  string `json:"command"`
	Enabled  bool   `json:"enabled"`
	Comment  string `json:"comment,omitempty"`
	// OutsidePanel: the line was not made in CelikPanel (S4 R1, 21 Nov 2026):
	// a program of the site or someone on the server added it to the crontab.
	// Additive on the wire.
	OutsidePanel bool `json:"outside_panel,omitempty"`
	// S4 R2b: for a site whose tasks run as timers, the task's unit, its
	// state (SiteTask*), why it does not run (Reason, a sitecron code), when
	// it runs next and its last run.
	Unit      string       `json:"unit,omitempty"`
	TaskState string       `json:"task_state,omitempty"`
	Reason    string       `json:"reason,omitempty"`
	Run       *SiteTaskRun `json:"run,omitempty"`
}

// CronOtherLine is a crontab line not made in CelikPanel that is not a task
// (an @reboot or @daily line, an environment setting). It is removed by its
// ID like a task.
type CronOtherLine struct {
	ID   string `json:"id"`
	Line string `json:"line"`
}

type ListCronJobsRequest struct {
	CronTenant
}

type ListCronJobsResponse struct {
	Jobs []CronJob `json:"jobs"`
	// Version identifies the exact crontab bytes Jobs was read from. Every
	// change carries it back. Additive on the wire.
	// Version, Jobs'un okunduğu crontab baytlarını tanımlar. Her değişiklik
	// onu geri taşır. Tel üzerinde eklemelidir.
	Version string `json:"version,omitempty"`
	// OtherLines and OutsideLines (S4 R1): the lines not made in CelikPanel
	// that are not tasks, and how many lines in all were not made in it.
	OtherLines   []CronOtherLine `json:"other_lines,omitempty"`
	OutsideLines int             `json:"outside_lines,omitempty"`
	// S4 R2b: Timers - the site's tasks run as systemd timers in its own
	// limits (its task file is the source, cron is not used). Source says
	// whose text the task file holds (SiteTasksSource*); NotRun are its lines
	// that do not run; Reappeared (the administrator's only) are the lines of
	// a crontab that came back for the site's account (the server owner's,
	// running outside the site's limits).
	Timers     bool           `json:"timers,omitempty"`
	Source     string         `json:"source,omitempty"`
	NotRun     []SiteTaskLine `json:"not_run,omitempty"`
	Reappeared []string       `json:"reappeared,omitempty"`
	// ReappearedBySite (S4 R2b fix round): the account could have installed
	// that crontab itself (cron's access files let it in at some point since
	// its tasks moved), so the site's own code can have made it; false: only
	// root could have (the server owner's).
	ReappearedBySite bool `json:"reappeared_by_site,omitempty"`
	// LeftUnits (S4 R2b second fix round; the administrator's only): with
	// Source "crontab_again", the site's timer files the server owner
	// removes (the tasks run from the crontab).
	LeftUnits []string `json:"left_units,omitempty"`
	// ViewPending (R4b correction round): the site has tasks whose timers were
	// not made from its task file by this release (a render that failed or has
	// not run yet), so the screen does not say what a task sees under this
	// release; a failed render is named on Problems now.
	ViewPending bool `json:"view_pending,omitempty"`
}

// CronTenant identifies WHOSE crontab an operation targets. It carries the
// durable identities rather than a username because the username is derived and
// NOT injective: SiteUsername maps both "." and "-" to "_" and truncates at 32,
// so "my-shop.com" and "my.shop.com" — which can belong to different tenants —
// produce the same Linux account name. A request that names only a username
// therefore cannot say which tenant it means, and ownership of one domain would
// reach the other's jobs.
//
// The agent re-derives the username from Domain and then requires the account's
// home directory to equal the home derived from SubscriptionID and DomainID.
// That second proof is the injective one: homes come from integer identities and
// cannot collide.
//
// CronTenant, bir işlemin KİMİN crontab'ını hedeflediğini tanımlar. Kullanıcı
// adı yerine kalıcı kimlikleri taşır, çünkü kullanıcı adı türetilmiştir ve TEK
// YÖNLÜ DEĞİLDİR: SiteUsername hem "." hem "-" karakterini "_" yapar ve 32'de
// keser; böylece farklı kiracılara ait olabilen "my-shop.com" ile "my.shop.com"
// aynı Linux hesap adını üretir. Yalnızca kullanıcı adı taşıyan bir istek hangi
// kiracıyı kastettiğini söyleyemez ve bir alan adının sahipliği diğerinin
// görevlerine uzanır.
//
// Agent, kullanıcı adını Domain'den yeniden türetir ve ardından hesabın ev
// dizininin SubscriptionID ile DomainID'den türetilen ev dizinine eşit olmasını
// şart koşar. Çakışmayan kanıt bu ikincisidir: ev dizinleri tam sayı
// kimliklerden gelir.
type CronTenant struct {
	SubscriptionID int    `json:"subscription_id"`
	DomainID       int    `json:"domain_id"`
	Domain         string `json:"domain"`
	// SiteID (S4 R2b) names the site's task file and timers
	// (celikcron-<site id>-<n>); the account is still proved from Domain and
	// the home. 0 from an older Panel: the crontab is used.
	SiteID int `json:"site_id,omitempty"`
	// Site is the site's slice with its limits, put in place before the
	// first timer of the site is written (nil: left to the next limits
	// change).
	Site *SiteSlice `json:"site,omitempty"`
}

type AddCronJobRequest struct {
	CronTenant
	Schedule string `json:"schedule"`
	Command  string `json:"command"`
	Comment  string `json:"comment,omitempty"`
	Version  string `json:"version,omitempty"`
}

type UpdateCronJobRequest struct {
	CronTenant
	ID       string `json:"id"`
	Schedule string `json:"schedule"`
	Command  string `json:"command"`
	Enabled  bool   `json:"enabled"`
	Comment  string `json:"comment,omitempty"`
	Version  string `json:"version,omitempty"`
}

type DeleteCronJobRequest struct {
	CronTenant
	ID      string `json:"id"`
	Version string `json:"version,omitempty"`
}

// KeepCronLineRequest (S4 R1 fix round): the administrator keeps a line not
// made in CelikPanel (ID as the list shows it, of the crontab read at
// Version); it is added to CelikPanel's record and no longer listed.
type KeepCronLineRequest struct {
	CronTenant
	ID      string `json:"id"`
	Version string `json:"version"`
}

// File manager RPC contracts.
type FileInfo struct {
	Name        string    `json:"name"`
	Path        string    `json:"path"`
	IsDir       bool      `json:"is_dir"`
	Size        int64     `json:"size"`
	Permissions string    `json:"permissions"`
	Owner       string    `json:"owner"`
	Group       string    `json:"group"`
	ModTime     time.Time `json:"mod_time"`
}

// The File manager's requests carry the site's canonical domain name
// (Domain), which the Panel reads from its own row of DomainID after the
// request's ownership check: the site's home is named after it. The Agent
// refuses a name that is not already canonical.

type ListFilesRequest struct {
	SubscriptionID int    `json:"subscription_id"`
	DomainID       int    `json:"domain_id"`
	Domain         string `json:"domain"`
	Path           string `json:"path"`
}

type ListFilesResponse struct {
	Path  string     `json:"path"`
	Files []FileInfo `json:"files"`
}

type ReadFileRequest struct {
	SubscriptionID int    `json:"subscription_id"`
	DomainID       int    `json:"domain_id"`
	Domain         string `json:"domain"`
	Path           string `json:"path"`
}

type ReadFileResponse struct {
	Path     string `json:"path"`
	Content  string `json:"content"`
	Size     int64  `json:"size"`
	IsBinary bool   `json:"is_binary"`
}

type WriteFileRequest struct {
	SubscriptionID int    `json:"subscription_id"`
	DomainID       int    `json:"domain_id"`
	Domain         string `json:"domain"`
	Path           string `json:"path"`
	Content        string `json:"content"`
}

type CreateFileRequest struct {
	SubscriptionID int    `json:"subscription_id"`
	DomainID       int    `json:"domain_id"`
	Domain         string `json:"domain"`
	Path           string `json:"path"`
	IsDir          bool   `json:"is_dir"`
}

type DeleteFileRequest struct {
	SubscriptionID int    `json:"subscription_id"`
	DomainID       int    `json:"domain_id"`
	Domain         string `json:"domain"`
	Path           string `json:"path"`
}

type ChmodFileRequest struct {
	SubscriptionID int    `json:"subscription_id"`
	DomainID       int    `json:"domain_id"`
	Domain         string `json:"domain"`
	Path           string `json:"path"`
	Permissions    string `json:"permissions"`
}

type RenameFileRequest struct {
	SubscriptionID int    `json:"subscription_id"`
	DomainID       int    `json:"domain_id"`
	Domain         string `json:"domain"`
	OldPath        string `json:"old_path"`
	NewPath        string `json:"new_path"`
}

type UploadFileRequest struct {
	SubscriptionID int    `json:"subscription_id"`
	DomainID       int    `json:"domain_id"`
	Domain         string `json:"domain"`
	Path           string `json:"path"`
	Name           string `json:"name"`
	Content        string `json:"content"`
}

// Log viewer RPC contracts.
type GetLogsRequest struct {
	// Domain and DomainID name the site whose log is read; the Agent proves
	// the site's home against the id and reads only that site's own log
	// files (cmd/agent/site_step_proof.go).
	Domain   string `json:"domain"`
	DomainID int    `json:"domain_id"`
	LogPath  string `json:"log_path"`
	Lines    int    `json:"lines"`
	Filter   string `json:"filter"`
	// StartTime and EndTime are inclusive RFC3339 bounds with an explicit
	// timezone. The agent recognizes nginx access timestamps, nginx error
	// timestamps (server-local time), and bracketed PHP timestamps.
	StartTime string `json:"start_time"`
	EndTime   string `json:"end_time"`
}

// LogTimeFilterResult makes the limits of timestamp filtering observable to
// callers. Exact is false whenever part of the file was not scanned, matching
// lines were capped, or a line could not be assigned a timestamp using one of
// the documented nginx/PHP formats.
type LogTimeFilterResult struct {
	Applied         bool   `json:"applied"`
	Exact           bool   `json:"exact"`
	StartTime       string `json:"start_time,omitempty"`
	EndTime         string `json:"end_time,omitempty"`
	ParsedLines     int    `json:"parsed_lines"`
	UnparsedLines   int    `json:"unparsed_lines"`
	AssumedTimezone string `json:"assumed_timezone,omitempty"`
	Warning         string `json:"warning,omitempty"`
}

type GetLogsResponse struct {
	Success    bool                 `json:"success"`
	Lines      []string             `json:"lines"`
	Total      int                  `json:"total"`
	Truncated  bool                 `json:"truncated,omitempty"`
	Warning    string               `json:"warning,omitempty"`
	TimeFilter *LogTimeFilterResult `json:"time_filter,omitempty"`
	Error      string               `json:"error,omitempty"`
}

type ClearLogsRequest struct {
	// Domain and DomainID: as GetLogsRequest.
	Domain   string `json:"domain"`
	DomainID int    `json:"domain_id"`
	LogPath  string `json:"log_path"`
}

type ClearLogsResponse struct {
	Success bool   `json:"success"`
	Error   string `json:"error,omitempty"`
}

type DomainLogPathsResponse struct {
	AccessLog string `json:"access_log"`
	ErrorLog  string `json:"error_log"`
	PHPLog    string `json:"php_log"`
}

// AppFilesOwnerRequest (alpha.107, D-038 §6) gives the files of a Node.js
// application that the shared web user owns to the site's own user, or puts
// them back. Move records exactly which paths it changed; Restore puts those
// back and nothing else. WorkDir must lie inside the hosting root.
// AppFilesOwnerRequest: bir uygulamanın web kullanıcısına ait dosyalarını
// sitenin kendi kullanıcısına verir ya da geri koyar.
type AppFilesOwnerRequest struct {
	ServiceMutationBinding
	SiteID int `json:"site_id"`
	// Domain and DomainID: the Agent proves the site's home against them
	// first (a move and its putting back).
	Domain   string `json:"domain"`
	DomainID int    `json:"domain_id"`
	WorkDir  string `json:"work_dir"`
	FromUser string `json:"from_user"`
	ToUser   string `json:"to_user"`
	Restore  bool   `json:"restore,omitempty"`
}

type AppFilesOwnerResponse struct {
	Changed int    `json:"changed"`
	Error   string `json:"error,omitempty"`
}
