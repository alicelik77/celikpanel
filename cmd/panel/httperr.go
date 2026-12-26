package main

import (
	"encoding/json"
	"errors"
	"log"
	"net"
	"net/http"
	"strings"
	"syscall"

	"github.com/alicelik/celikpanel/internal/auth"
	"github.com/alicelik/celikpanel/internal/hostcmd"
	"github.com/alicelik/celikpanel/internal/languages"
	"github.com/alicelik/celikpanel/internal/transport"
)

// HTTP handlers must never hand internal error text to the client: those
// strings carry SQL fragments, filesystem paths and agent internals that
// help an attacker and help no one else. The full error goes to the log;
// the client gets a status-appropriate generic message.
//
// HTTP işleyicileri iç hata metnini asla istemciye vermemelidir: bu
// metinler SQL parçaları, dosya sistemi yolları ve agent iç detayları
// taşır; bunlar yalnızca saldırganın işine yarar. Tam hata log'a gider;
// istemci, duruma uygun genel bir mesaj alır.

// The API error contract (B1, Jul 18): every error body is ONE JSON shape.
// `error` is the developer-authored human message (always present); `code`
// is a STABLE machine-readable constant for deliberate refusals — the
// frontend translates it via i18n (`err.<CODE>`) and, when `action` names an
// in-panel path, renders a "go fix it" button. A refusal without a code is
// legacy; new deliberate refusals must ship with one.
//
// API hata sözleşmesi (B1, 18 Tem): her hata gövdesi TEK JSON biçimidir.
// `error` geliştirici yazımı insan-okur mesajdır (her zaman var); `code`
// bilinçli retler için SABİT makine-okur sabittir — ön yüz i18n ile çevirir
// (`err.<CODE>`) ve `action` panel-içi bir yol adlandırıyorsa "düzeltmeye
// git" düğmesi çizer. Kodsuz ret eskidir; yeni bilinçli ret kodla doğar.

type apiErrorBody struct {
	Error  string `json:"error"`
	Code   string `json:"code,omitempty"`
	Action string `json:"action,omitempty"`
	// Reason refines Code. Additive: a screen that does not know a reason
	// falls back to the sentence for the code, which is what every screen did
	// before this existed.
	// Reason, Code'u inceltir. Eklemelidir.
	Reason string `json:"reason,omitempty"`
	// Detail refines Reason with one reviewed machine token (for a pending
	// DNS deletion: what the secondary's inspector reported). Additive.
	// Detail, Reason'ı gözden geçirilmiş tek bir makine belirteciyle inceltir.
	Detail          string `json:"detail,omitempty"`
	PartialSuccess  bool   `json:"partial_success,omitempty"`
	MutationApplied bool   `json:"mutation_applied,omitempty"`
	// Details: the refusal's evidence, one line per item — for
	// RUNTIME_IN_USE the blocking sites ("example.com (ali)"), capped and
	// suffixed with "+N more" by the producer. Optional and additive: old
	// clients ignore it, so it is not a contract break (B3d).
	// Details: retin kanıtı, kalem başına bir satır — RUNTIME_IN_USE'ta
	// engelleyen siteler ("example.com (ali)"); üretici sınırlar ve "+N
	// tane daha" ekler. İsteğe bağlı ve eklemelidir: eski istemci yok
	// sayar, sözleşme kırılmaz (B3d).
	Details []string `json:"details,omitempty"`
	// Vars: named values the screen's localized sentence for Code needs
	// (for HOSTING_ROOT_NOT_TRAVERSABLE: directory, mode, owner, command).
	// Optional and additive.
	// Vars: Code için ekranın yerel cümlesinin ihtiyaç duyduğu adlı değerler.
	Vars map[string]string `json:"vars,omitempty"`
	// Words: Error in every language the panel offers, for a refusal whose
	// sentence is one of the server's own texts (writeCodedWords). A screen
	// without words of its own for Code shows the reader's; an older page
	// reads Error. Additive.
	Words languages.Words `json:"words,omitempty"`
	// Restore: after a service refused CelikPanel's text for a site file,
	// whether putting the previous file back was confirmed ("confirmed") or
	// not ("unconfirmed": the server administrator checks the file). Additive.
	Restore string `json:"restore,omitempty"`
	// Service, after such a put-back (set12 cell RP1): "reloaded",
	// "not_reloaded" (ServiceReason config_refused_elsewhere: the service's
	// check refused the put-back configuration, so it was not reloaded and
	// keeps the configuration it loaded before; check_unavailable),
	// "not_running" (it did not run before; neither reloaded nor started) or
	// "reload_failed". ServiceActive is `systemctl is-active` after the
	// operation: "true", "false" or "unknown". Additive.
	Service       string `json:"service,omitempty"`
	ServiceReason string `json:"service_reason,omitempty"`
	ServiceActive string `json:"service_active,omitempty"`
}

// Stable refusal codes. Renaming one is an API break — don't.
// Sabit ret kodları. Birini yeniden adlandırmak API kırılmasıdır — yapma.
const (
	errCodeInternal                       = "INTERNAL"
	errCodeSubsystemDegraded              = "SUBSYSTEM_DEGRADED"
	errCodeStartupRecoveryFailed          = "STARTUP_RECOVERY_FAILED"
	errCodeStartupRecoveryWaiting         = "STARTUP_RECOVERY_WAITING"
	errCodeStartupRecoveryPackages        = "STARTUP_RECOVERY_PACKAGES"
	errCodeSealedSecretUnreadable         = "SEALED_SECRET_UNREADABLE"
	errCodeMutationsHeld                  = "MUTATIONS_HELD"
	errCodeHostMutationBusy               = transport.HostMutationBusy
	errCodePlatformCapabilityUnavailable  = "PLATFORM_CAPABILITY_UNAVAILABLE"
	errCodePlatformIdentityUnavailable    = "PLATFORM_IDENTITY_UNAVAILABLE"
	errCodeAuthRequired                   = "AUTH_REQUIRED"
	errCodeAuthStatusUnavailable          = "AUTH_STATUS_UNAVAILABLE"
	errCodeLicenseStatusUnavailable       = "LICENSE_STATUS_UNAVAILABLE"
	errCodeLicenseVerificationUnavailable = "LICENSE_VERIFICATION_UNAVAILABLE"
	errCodeAdminOnly                      = "ADMIN_ONLY"
	errCodeUsernameReserved               = "USERNAME_RESERVED"
	errCodeAdditionalUserScope            = "ADDITIONAL_USER_SCOPE"
	errCodeAccountSuspended               = "ACCOUNT_SUSPENDED"
	errCodeDomainDeletionPending          = "DOMAIN_DELETION_PENDING"
	errCodeDNSServerRequired              = "DNS_SERVER_REQUIRED"
	errCodeDNSPeerCatchingUp              = "DNS_PEER_CATCHING_UP"
	errCodeDNSPublicationHeld             = "DNS_PUBLICATION_HELD"
	errCodeDNSSettingsRequired            = "DNS_SETTINGS_REQUIRED"
	errCodeDNSSetupRequired               = "DNS_SETUP_REQUIRED"
	errCodeDNSEngineWorkflowRequired      = "DNS_ENGINE_WORKFLOW_REQUIRED"
	errCodeDNSTopologyUnsupported         = "DNS_TOPOLOGY_UNSUPPORTED"
	errCodeMailAutoresponderRefused       = "MAIL_AUTORESPONDER_REFUSED"
	// alpha.117: file access (FTP over TLS, SFTP, SSH) of a site.
	errCodeFileAccessInvalid              = "FILE_ACCESS_INVALID"
	errCodeFileAccessUnavailable          = "FILE_ACCESS_UNAVAILABLE"
	errCodeFileAccessNotPermitted         = "FILE_ACCESS_NOT_PERMITTED"
	errCodeFileAccessSSHNotPermitted      = "FILE_ACCESS_SSH_NOT_PERMITTED"
	errCodeFileAccessSubscriptionInactive = "FILE_ACCESS_SUBSCRIPTION_INACTIVE"
	errCodeFileAccessAgentUpgrade         = "FILE_ACCESS_AGENT_UPGRADE_REQUIRED"
	errCodeFileAccessRefused              = "FILE_ACCESS_REFUSED"
	errCodeDNSPairIdentityLocked          = "DNS_PAIR_IDENTITY_LOCKED"
	errCodeDNSClusterPeerIsLocal          = "DNS_CLUSTER_PEER_IS_LOCAL"
	errCodeDNSPublicationFailed           = "DNS_PUBLICATION_FAILED"
	errCodeDNSEnginePlanRejected          = "DNS_ENGINE_PLAN_REJECTED"
	errCodeDNSEngineChangeNotCommitted    = "DNS_ENGINE_CHANGE_NOT_COMMITTED"
	errCodeDNSEngineStateUnverified       = "DNS_ENGINE_STATE_UNVERIFIED"
	errCodeDNSEngineMutationsHeld         = "DNS_ENGINE_MUTATIONS_HELD"
	errCodeDNSEngineChangeAppliedRefresh  = "DNS_ENGINE_CHANGE_APPLIED_REFRESH_REQUIRED"
	errCodeDNSEngineFollowUpPending       = "DNS_ENGINE_FOLLOW_UP_PENDING"
	errCodeDNSSECEngineUnsupported        = "DNSSEC_ENGINE_UNSUPPORTED"
	errCodeDNSSECStatusUnavailable        = "DNSSEC_STATUS_UNAVAILABLE"
	errCodeWebServerRequired              = "WEB_SERVER_REQUIRED"
	errCodePHPRequired                    = "PHP_REQUIRED"
	errCodePHPVersionNotInstalled         = "PHP_VERSION_NOT_INSTALLED"
	errCodeSiteWebServerRefused           = "SITE_WEB_SERVER_REFUSED"
	errCodeNoSubscription                 = "NO_SUBSCRIPTION"
	errCodeQuotaDomains                   = "QUOTA_DOMAINS_EXCEEDED"
	errCodeQuotaDisk                      = "QUOTA_DISK_EXCEEDED"
	errCodeEntitlement                    = "ENTITLEMENT_REQUIRED"
	errCodeFirewallNoEngine               = "FIREWALL_ENGINE_MISSING"
	// R-055. This server is running a kernel whose module tree is gone, so it
	// can load no kernel module - and therefore no WireGuard - until it is
	// restarted. The agent proves that structurally; the panel names the one
	// action that fixes it instead of answering with an opaque 500.
	// R-055. Bu sunucu, modul agaci artik diskte olmayan bir cekirdekle
	// calisiyor; yeniden baslatilana kadar hicbir cekirdek modulu yukleyemez.
	errCodeVPNHostRestartRequired = "VPN_HOST_RESTART_REQUIRED"
	// R-058. Peer synchronization was asked of a server that has no VPN server
	// on it, which the agent proves by the absence of the configuration rather
	// than by reading a message. It is a state conflict with an obvious first
	// step, so it says both instead of answering with an opaque 500.
	// R-058. Uzerinde VPN sunucusu olmayan bir sunucudan peer esitlemesi
	// istendi; agent bunu yapilandirmanin yoklugu ile kanitlar. Opak bir 500
	// yerine neyin yanlis oldugu ve once ne yapilacagi soylenir.
	errCodeVPNNotSetUp = "VPN_NOT_SET_UP"
	// The Agent proved the server has no cron implementation (no `crontab`),
	// so no scheduled task can be read or saved. A known host condition with
	// one owner action, never an opaque 500 (upd1, 1 Oct 2026; D-024).
	// Agent sunucuda hiçbir cron uygulaması olmadığını kanıtladı; hiçbir
	// zamanlanmış görev okunamaz ya da kaydedilemez.
	errCodeCronNotInstalled = "CRON_NOT_INSTALLED"
	// The file manager's path does not exist in the site's web folder, the
	// web folder itself is gone, or the new name is already taken: client
	// conditions with a next step, never a bare 500 (final alpha.113
	// acceptance run 2; D-024).
	// Dosya yöneticisinin yolu sitenin web klasöründe yok, web klasörünün
	// kendisi yok ya da yeni ad zaten alınmış.
	errCodeFileNotFound    = "FILE_NOT_FOUND"
	errCodeFileRootMissing = "FILE_ROOT_MISSING"
	errCodeFileExists      = "FILE_EXISTS"
	// A file-manager request that names no usable entry or cannot be read:
	// 400 with a next step, never a 500 (alpha.119).
	// Kullanılabilir bir öğe adlandırmayan ya da okunamayan istek: 400.
	errCodeFileRequestInvalid = "FILE_REQUEST_INVALID"
	// A file larger than the file manager's Upload takes (alpha.159): 413
	// with the limit and the way on (SFTP), never a 500 or a name error.
	// Yükle düğmesinin aldığından büyük dosya: 413, sınır ve SFTP yolu.
	errCodeFileTooLarge = "FILE_TOO_LARGE"
	// Native cron runs every scheduled job on the server, including the
	// owner's own, so the panel never removes it (D-022).
	// Yerel cron, sahibinkiler dahil sunucudaki her görevi çalıştırır; panel
	// onu asla kaldırmaz (D-022).
	errCodeNativeCronRemovalRefused = "NATIVE_CRON_REMOVAL_REFUSED"
	// The owner's current settings are not overwritten from a page that did
	// not read them: the state could not be read, the write did not say which
	// state it was built from, or that state has changed since. See
	// current_settings_errors.go (8 Oct 2026; D-022, D-024).
	// Sahibin geçerli ayarları, onları okumamış bir sayfadan ezilmez.
	errCodeCurrentSettingsUnreadable = "CURRENT_SETTINGS_UNREADABLE"
	errCodeSettingsVersionRequired   = "SETTINGS_VERSION_REQUIRED"
	errCodeSettingsChanged           = "SETTINGS_CHANGED"
	// The same schedule and command already exist in the crontab.
	// Aynı zamanlama ve komut crontab'da zaten var.
	errCodeCronJobDuplicate = "CRON_JOB_DUPLICATE"
	// The DNSBL change needs a rewrite of the owner's
	// smtpd_recipient_restrictions that the Panel will not make; Reason says
	// why. MAIL_POLICY_INVALID: a requested value is outside what the Panel
	// writes; Reason names it.
	// DNSBL değişikliği, sahibin smtpd_recipient_restrictions değerinin Panel'in
	// yapmayacağı bir yeniden yazımını gerektiriyor.
	errCodeMailPolicyRestrictionsUnmanaged = "MAIL_POLICY_RESTRICTIONS_UNMANAGED"
	errCodeMailPolicyInvalid               = "MAIL_POLICY_INVALID"
	// The same task stands on two lines of the crontab; a change cannot say
	// which one it means (9 Oct 2026).
	// Aynı görev crontab'da iki satırda duruyor.
	errCodeCronJobAmbiguous = "CRON_JOB_AMBIGUOUS"
	// S4 R1, second fix round: the task is a line not made in CelikPanel.
	errCodeCronJobOutsidePanel = "CRON_JOB_OUTSIDE_PANEL"
	// The mail policy was written to main.cf, but Postfix could not be
	// reloaded, so it still runs with the previous values. A verified failure
	// after a change: `mutation_applied` is true (9 Oct 2026).
	// Posta politikası main.cf'e yazıldı ancak Postfix yeniden yüklenemedi;
	// önceki değerlerle çalışmayı sürdürüyor.
	errCodeMailPolicyNotReloaded = "MAIL_POLICY_NOT_RELOADED"
	// The mail policy was written to main.cf, but whether Postfix took it
	// could not be established: a command that checks or reloads Postfix could
	// not be run or did not answer. Unknown, not a verified failure and never
	// a success; `mutation_applied` is true (10 Oct 2026).
	// Posta politikası main.cf'e yazıldı, ancak Postfix'in onu alıp almadığı
	// belirlenemedi. Bilinmeyen sonuç; doğrulanmış hata ya da başarı değildir.
	errCodeMailPolicyReloadUnknown = "MAIL_POLICY_RELOAD_UNKNOWN"
	// The mail queue could not be read, so what it holds is unknown. It is
	// never answered as an empty queue (9 Oct 2026).
	// Posta kuyruğu okunamadı; ne tuttuğu bilinmiyor. Asla boş kuyruk diye
	// yanıtlanmaz.
	errCodeMailQueueUnreadable = "MAIL_QUEUE_UNREADABLE"
	// A directory above the hosting base that CelikPanel did not create keeps
	// the web server or the site users from reaching site files; the site was
	// refused before any change (native finding P3; D-022, D-024).
	// CelikPanel'in oluşturmadığı, barındırma kökünün üstündeki bir dizin web
	// sunucusunu ya da site kullanıcılarını site dosyalarından uzak tutuyor;
	// site hiçbir değişiklikten önce reddedildi.
	errCodeHostingRootNotTraversable = "HOSTING_ROOT_NOT_TRAVERSABLE"
	// R-053. A database engine this panel installed is running and reachable
	// and will not take the credential the panel holds for it, because the
	// panel never set one and the packaged engine has none. That is a fact
	// about the host with one action attached, not an internal error.
	// R-053. Panelin kurdugu bir veritabani motoru calisiyor ve ulasilabilir
	// ama panelin tuttugu kimlik bilgisini kabul etmiyor.
	errCodeDatabaseEngineCredentialRefused = "DATABASE_ENGINE_CREDENTIAL_REFUSED"
	// And its neighbour, kept apart so nobody is told to change a password on
	// a server that is simply not running.
	// Ve komsusu; kimse calismayan bir sunucuda parola degistirmeye
	// gonderilmesin diye ayri tutulur.
	errCodeDatabaseEngineUnreachable = "DATABASE_ENGINE_UNREACHABLE"
	// The engine answered and refused the address the connection came from
	// (MariaDB ERROR 1130), also when its client wraps that in ERROR 2002: not
	// "nothing answered" (lab, 1 Dec 2026).
	// Motor yanıt verdi ve bağlantının geldiği adresi reddetti (ERROR 1130).
	errCodeDatabaseEngineHostRefused = "DATABASE_ENGINE_HOST_REFUSED"
	// The three SSH escape-hatch outcomes, told apart so the screen can offer
	// a way forward on the only one that has one.
	// Üç SSH kaçış-yolu sonucu; yalnız birinin bir çıkışı olduğu için ekran
	// onu sunabilsin diye birbirinden ayrılmıştır.
	errCodeFirewallNoSSHService    = "FIREWALL_NO_SSH_SERVICE"
	errCodeFirewallSSHNotListening = "FIREWALL_SSH_NOT_LISTENING"
	errCodeFirewallSSHUnprovable   = "FIREWALL_SSH_DISCOVERY_FAILED"
	// POOL_IDENTITY_FIXED: the caller tried to set who an FPM pool runs as or
	// which socket it answers on. Those are the panel's to decide — they are
	// the boundary between tenants, not a setting — so the attempt is refused
	// by name rather than quietly dropped.
	// POOL_IDENTITY_FIXED: çağıran, bir FPM havuzunun kim olarak koşacağını ya
	// da hangi sokete cevap vereceğini ayarlamaya çalıştı. Buna panel karar
	// verir — bunlar bir ayar değil, kiracılar arasındaki sınırdır — bu yüzden
	// deneme sessizce düşürülmek yerine adıyla reddedilir.
	errCodePoolIdentityFixed = "POOL_IDENTITY_FIXED"
	// RUNTIME_IN_USE: removing ONE version of a runtime while sites run on
	// it. SERVICE_HAS_DEPENDENTS: uninstalling a whole component while
	// things that need it exist (PHP sites, domains for DNS, mailboxes for
	// mail, databases for a DB engine). Both are D-014's rule made code —
	// removal is an event along the whole chain, and the refusal must say
	// WHO blocks, not just "in use"; Details carries the list.
	// RUNTIME_IN_USE: siteler üstünde koşarken bir runtime'ın TEK sürümünü
	// kaldırmak. SERVICE_HAS_DEPENDENTS: ona muhtaç şeyler varken (PHP
	// siteleri, DNS için domain'ler, posta için kutular, motor için
	// veritabanları) bileşeni bütünüyle kaldırmak. İkisi de D-014 kuralının
	// kod hâli — kaldırma zincir boyu bir olaydır ve ret yalnız
	// "kullanımda" değil KİMİN engellediğini söylemelidir; liste Details'ta.
	errCodeRuntimeInUse         = "RUNTIME_IN_USE"
	errCodeServiceHasDependents = "SERVICE_HAS_DEPENDENTS"
	// REMOVAL_WOULD_REMOVE_OTHERS (alpha.104): the package manager's own
	// simulation would remove packages the removal did not name (Details
	// names them); nothing was changed. REMOVAL_TOOLS_BOUND: webmail or a
	// database tool runs on the PHP being removed (Details names them).
	// REMOVAL_SIMULATION_FAILED: what the removal would take could not be
	// read, so nothing was removed. REMOVAL_PLAN_CHANGED: the package
	// manager's answer changed between the check and the removal.
	// Kaldırma, adını söylemediği hiçbir şeyi kaldırmaz; bu kodlar retlerdir.
	errCodeRemovalWouldRemoveOthers = "REMOVAL_WOULD_REMOVE_OTHERS"
	// REMOVAL_WOULD_INSTALL (the fix of 19 December 2026): the package
	// manager would INSTALL the packages Details names, to keep installed
	// ones that need what is removed; a removal never installs anything, so
	// nothing was changed.
	errCodeRemovalWouldInstall     = "REMOVAL_WOULD_INSTALL"
	errCodeRemovalToolsBound       = "REMOVAL_TOOLS_BOUND"
	errCodeRemovalSimulationFailed = "REMOVAL_SIMULATION_FAILED"
	errCodeRemovalPlanChanged      = "REMOVAL_PLAN_CHANGED"
	// REMOVAL_NOT_CONFIRMABLE: the removal's confirmation named a package
	// the Agent never takes along with it; nothing was changed.
	errCodeRemovalNotConfirmable = "REMOVAL_NOT_CONFIRMABLE"
	// REMOVAL_MAIL_STILL_CONNECTED: mail could not be taken off the antivirus
	// first (Details says why). REMOVAL_OWNER_MAIL_FILTER: a filter line of the
	// owner's own in Postfix uses it (Details names it). Nothing was changed.
	errCodeRemovalMailStillConnected = "REMOVAL_MAIL_STILL_CONNECTED"
	errCodeRemovalOwnerMailFilter    = "REMOVAL_OWNER_MAIL_FILTER"
	// REMOVAL_CHECK_UNAVAILABLE: before moving PHP tools for a version
	// removal, the package manager's answer could not be read (busy or no
	// answer), so nothing was moved or removed. REMOVAL_UNKNOWN_AFTER_MOVES:
	// the tools were moved and the removal's answer was lost.
	errCodeRemovalCheckUnavailable  = "REMOVAL_CHECK_UNAVAILABLE"
	errCodeRemovalUnknownAfterMoves = "REMOVAL_UNKNOWN_AFTER_MOVES"
	// Before moving PHP tools: the version is not installed, the removal
	// cannot be checked on this host, or the check gave no answer.
	errCodeRemovalVersionNotInstalled = "REMOVAL_VERSION_NOT_INSTALLED"
	errCodeRemovalCheckUnsupported    = "REMOVAL_CHECK_UNSUPPORTED"
	errCodeRemovalCheckFailed         = "REMOVAL_CHECK_FAILED"
	// FIREWALL_SYNC_FAILED means the requested service mutation and its fresh
	// state scan completed, but the active firewall policy did not follow.
	// FIREWALL_SYNC_FAILED, istenen servis değişikliği ile taze durum taramasının
	// tamamlandığını ancak etkin güvenlik duvarı politikasının bunu izleyemediğini belirtir.
	errCodeFirewallSyncFailed = "FIREWALL_SYNC_FAILED"
	// MAIL_FILTER_SYNC_FAILED means package removal and fresh state verification
	// completed, but Postfix's filter chain could not be recomposed safely.
	// MAIL_FILTER_SYNC_FAILED, paket kaldırma ve taze durum doğrulamasının
	// tamamlandığını ancak Postfix filtre zincirinin güvenle yeniden
	// bestelenemediğini belirtir.
	errCodeMailFilterSyncFailed = "MAIL_FILTER_SYNC_FAILED"
	// SERVICE_UNINSTALL_PARTIAL means the service stop/disable mutation reached
	// the host, but package purge failed. A fresh scan is already available.
	// SERVICE_UNINSTALL_PARTIAL, servis durdurma/devre dışı bırakma
	// değişikliğinin makineye ulaştığını ancak paket kaldırmanın başarısız
	// olduğunu belirtir. Taze tarama zaten kullanılabilir.
	errCodeServiceUninstallPartial = "SERVICE_UNINSTALL_PARTIAL"
	// SERVICE_UNINSTALL_REFUSED means the package manager refused the removal
	// before anything changed, until the owner has run the command the answer
	// carries (package_repair.go; Reason says which state it is).
	errCodeServiceUninstallRefused = "SERVICE_UNINSTALL_REFUSED"
	errCodeWebmailUninstallPartial = "WEBMAIL_UNINSTALL_PARTIAL"
	// SERVICE_STATE_REFRESH_FAILED means the mandatory follow-up probe failed
	// after a service action. The response flags and message say whether the
	// mutation itself was positively confirmed; callers must never infer that
	// from this code or mistake stale cache data for the result of the action.
	// SERVICE_STATE_REFRESH_FAILED, bir servis işleminden sonraki zorunlu takip
	// yoklamasının başarısız olduğunu belirtir. Değişikliğin pozitif olarak
	// doğrulanıp doğrulanmadığını yanıt bayrakları ve mesaj söyler; çağıran bunu
	// hata kodundan çıkarmamalı veya bayat önbelleği işlemin sonucu sanmamalıdır.
	errCodeServiceStateRefreshFailed = "SERVICE_STATE_REFRESH_FAILED"
	// SERVICE_STATE_UNVERIFIED means persisted scan bytes could not be decoded
	// as a verified snapshot; fabricated not-installed rows must not be served.
	// SERVICE_STATE_UNVERIFIED, kalıcı tarama baytlarının doğrulanmış snapshot
	// olarak çözülemediğini belirtir; uydurma kurulu-değil satırları sunulamaz.
	errCodeServiceStateUnverified = "SERVICE_STATE_UNVERIFIED"
	// RUNTIME_VERSION_REQUIRED: a node site must name a panel-installed
	// version — the "system interpreter" escape is closed (B3d): the panel
	// only operates what it installed.
	// RUNTIME_VERSION_REQUIRED: node sitesi panelin kurduğu bir sürümü
	// adlandırmalı — "sistem yorumlayıcısı" kaçağı kapandı (B3d): panel
	// yalnız kendi kurduğunu işletir.
	errCodeRuntimeVersionRequired = "RUNTIME_VERSION_REQUIRED"
	// The config editor refused a path: not a component's discovered config
	// file, or one of the machine's own protected files. Showing the reason is
	// deliberate — an operator editing a legitimate file must learn WHY nothing
	// happened, and the message only names a path they supplied themselves.
	// Yapılandırma editörü bir yolu reddetti: ya bir bileşenin keşfedilmiş ayar
	// dosyası değil ya da makinenin kendi korunan dosyalarından biri. Gerekçeyi
	// göstermek bilinçlidir — meşru bir dosyayı düzenleyen operatör hiçbir şeyin
	// NEDEN olmadığını öğrenmeli ve mesaj yalnız kendi verdiği yolu adlandırır.
	errCodeConfigPathRefused = "CONFIG_PATH_REFUSED"
	// The written config did not pass its own syntax check, so it was rolled
	// back. The checker's message (nginx names the offending line) is the most
	// useful thing the panel can possibly say here — hiding it behind a
	// generic 500 leaves the operator staring at an editor that silently
	// refuses to save.
	// Yazılan yapılandırma kendi sözdizim denetimini geçmedi ve geri alındı.
	// Denetleyicinin mesajı (nginx hatalı satırı adıyla söyler), panelin
	// burada söyleyebileceği en yararlı şeydir — onu genel bir 500'ün arkasına
	// gizlemek, operatörü sessizce kaydetmeyi reddeden bir editöre bakar
	// hâlde bırakır.
	errCodeConfigInvalid = "CONFIG_INVALID"
	// The new configuration file was installed, the service could not reload
	// with it, and the previous file was put back (reason `restored`) or could
	// not be (reason `not_restored`). A verified failure, with the first line
	// the service's side said in `vars.detail` (9 Oct 2026).
	// Yeni yapılandırma dosyası kuruldu, hizmet onunla yeniden yüklenemedi ve
	// önceki dosya geri kondu (`restored`) ya da konamadı (`not_restored`).
	errCodeConfigReloadFailed = "CONFIG_RELOAD_FAILED"
	// AGENT_UNREACHABLE: the Panel could not open the CelikPanel Agent's
	// local socket on this server (the socket is missing or nothing accepts
	// on it), so the request was not carried out. An unmet prerequisite with
	// one owner action, not an internal error (set14 O1, 13 Oct 2026).
	// AGENT_UNREACHABLE: Panel bu sunucudaki CelikPanel Agent'ının yerel
	// soketini açamadı (soket yok ya da kabul eden yok); istek yapılmadı.
	// Tek bir sahip eylemi olan karşılanmamış önkoşuldur, iç hata değil.
	errCodeAgentUnreachable = "AGENT_UNREACHABLE"
	// COMPONENT_INSTALLED_BY_VERSION: the generic package install was asked
	// for a runtime that is installed one version at a time through its own
	// path (Node.js: Components → Node.js → a version). Refused before
	// anything is queued; vars name the component (alpha.140).
	// Sürüm sürüm kendi yolundan kurulan çalışma ortamı için genel paket
	// kurulumu istendi; hiçbir şey kuyruğa girmeden reddedilir.
	errCodeComponentInstalledByVersion = "COMPONENT_INSTALLED_BY_VERSION"
)

type agentRPCPlatformErrorClassification struct {
	Status  int
	Code    string
	Message string
	// Reason refines Code for a screen that has its own words. The panel writes
	// a sentence too, for anything that reads the API directly.
	// Reason, kendi sozleri olan bir ekran icin Code'u inceltir.
	Reason string
	// Detail refines Reason with one reviewed machine token (a kept pool's
	// or unit's state, D-031 second step). Additive.
	Detail string
	// Restore, for a refusal after which CelikPanel put the previous file
	// back: "confirmed" or "unconfirmed" (2026-10-11). Additive.
	Restore string
	// AdminDetails: the Agent's own line, written only for an administrator
	// (writeServerErrorFor). Additive.
	AdminDetails []string
	// Service, ServiceReason, ServiceActive: apiErrorBody's. AdminVars are
	// the sentence's values written only for an administrator (the check's
	// line, which names this server's files). Additive.
	Service       string
	ServiceReason string
	ServiceActive string
	AdminVars     map[string]string
	// AdminMessage replaces Message for an administrator (it names the
	// check's line). Additive.
	AdminMessage string
	// AdminReason replaces Reason for an administrator (the screen's words
	// that name the folder and the next action). Additive.
	AdminReason string
}

type singleErrorUnwrapper interface {
	Unwrap() error
}

type multiErrorUnwrapper interface {
	Unwrap() []error
}

// isPureWrappedError accepts only one linear wrapper chain ending at target.
// Joined/aggregate errors may contain rollback, compensation or partial-state
// failures, so they must retain the generic or caller-specific failure path.
func isPureWrappedError(err, target error) bool {
	if err == nil || target == nil {
		return false
	}
	for err != nil {
		if err == target {
			return true
		}
		if _, joined := err.(multiErrorUnwrapper); joined {
			return false
		}
		wrapped, ok := err.(singleErrorUnwrapper)
		if !ok {
			return false
		}
		err = wrapped.Unwrap()
	}
	return false
}

// classifyAgentRPCPlatformError exposes only the two local, policy-authored
// platform failures when they are the sole cause. Transport, context, remote
// RPC and aggregate/compensation errors deliberately retain INTERNAL or their
// caller-specific partial-state contract.
func classifyAgentRPCPlatformError(err error) (agentRPCPlatformErrorClassification, bool) {
	switch {
	case isPureWrappedError(err, errAgentRPCPlatformCapabilityDenied):
		return agentRPCPlatformErrorClassification{
			Status:  http.StatusConflict,
			Code:    errCodePlatformCapabilityUnavailable,
			Message: "this operation is unavailable on the connected server platform",
		}, true
	case isPureWrappedError(err, errAgentRPCPlatformIdentityUnavailable):
		return agentRPCPlatformErrorClassification{
			Status:  http.StatusBadGateway,
			Code:    errCodePlatformIdentityUnavailable,
			Message: "the connected server platform identity could not be verified",
		}, true
	default:
		return agentRPCPlatformErrorClassification{}, false
	}
}

// hostMutationBusyMessages: the sentence for each of the three, because they
// want different things of the operator. The generic one is kept for a refusal
// that arrives without a reason - an older agent, or a cause nothing named.
//
// hostMutationBusyMessages: uceun her biri icin cumle; cunku operatordan farkli
// seyler isterler.
var hostMutationBusyMessages = map[string]string{
	// The task can be CelikPanel's own previous step finishing, and how long
	// it runs is not known, so the sentence names neither (upd9 F3).
	transport.HostMutationReasonPackageManager: "This server's package manager is busy — " +
		"a package task is still running on this server. " +
		"Wait for it to finish, then try again.",
	transport.HostMutationReasonAgentMutation: "Another CelikPanel change is still running " +
		"on this server. Wait for it to finish, then try again.",
	transport.HostMutationReasonPanelOperation: "Another CelikPanel operation is still running. " +
		"Wait for it to finish, then try again.",
	transport.HostMutationReasonHostLock: "A change that did not finish is still holding this " +
		"server, and it will not clear by waiting. Restarting the server releases the hold; " +
		"if it comes back, this needs looking at.",
}

const hostMutationBusyGenericMessage = "another server change or package-manager task is still running; wait and try again"

// hostMutationBusyReasonForMessage gives a stored busy refusal its typed
// reason back. A failed operation row keeps only the code and the sentence
// above, so the reason is read from that sentence here, next to the map that
// wrote it; the wizard then selects its headline by reason and no longer
// parses English text. The generic sentence and any other text have no reason.
// Kayitli mesgul reddinin tipli nedenini, cumleyi yazan eslemeden geri okur.
func hostMutationBusyReasonForMessage(message string) string {
	for reason, sentence := range hostMutationBusyMessages {
		if message == sentence {
			return reason
		}
	}
	return ""
}

func classifyHostMutationError(err error) (agentRPCPlatformErrorClassification, bool) {
	if !isPureWrappedError(err, errHostMutationBusy) {
		return agentRPCPlatformErrorClassification{}, false
	}
	message := hostMutationBusyGenericMessage
	reason := ""
	var busy *hostMutationBusyError
	if errors.As(err, &busy) {
		reason = busy.reason
		if named, ok := hostMutationBusyMessages[busy.reason]; ok {
			message = named
		}
	}
	return agentRPCPlatformErrorClassification{
		Status:  http.StatusConflict,
		Code:    errCodeHostMutationBusy,
		Message: message,
		Reason:  reason,
	}, true
}

func classifyStableAgentError(err error) (agentRPCPlatformErrorClassification, bool) {
	if classification, ok := classifyHostMutationError(err); ok {
		return classification, true
	}
	if classification, ok := classifySiteFileError(err); ok {
		return classification, true
	}
	if classification, ok := classifySiteNotProved(err); ok {
		return classification, true
	}
	if classification, ok := classifySiteStepRefused(err); ok {
		return classification, true
	}
	return classifyAgentRPCPlatformError(err)
}

// agentUnreachableMessage is the sentence for AGENT_UNREACHABLE: the reason,
// that nothing was changed, who acts, the next action and how work resumes
// (D-024). The screens show their own translation (err.AGENT_UNREACHABLE).
// agentUnreachableMessage, AGENT_UNREACHABLE cümlesidir: neden, hiçbir şeyin
// değişmediği, kimin ne yapacağı ve işin nasıl süreceği (D-024).
const agentUnreachableMessage = "The CelikPanel Agent on this server is not running, " +
	"so this request was not carried out and nothing was changed. " +
	"The server owner checks the Agent on the server with sudo systemctl status celikpanel-agent " +
	"(its log: sudo journalctl -u celikpanel-agent) and starts it with " +
	"sudo systemctl restart celikpanel-agent (only the Agent restarts; websites, mail and DNS keep running). " +
	"Once the Agent is running, try again."

// agentUnreachable reports whether err is the Panel failing to open the
// Agent's local Unix socket at all: the socket file is missing (ENOENT) or
// nothing accepts on it (ECONNREFUSED). Only a failed dial counts, because
// then no request reached the Agent; a connection that broke after the
// request was sent is an unknown result and keeps the generic path.
// agentUnreachable, hatanın Panel'in Agent'ın yerel Unix soketini hiç
// açamaması olup olmadığını bildirir: soket dosyası yok (ENOENT) ya da kabul
// eden yok (ECONNREFUSED). Yalnız başarısız bağlantı kurma sayılır; o zaman
// Agent'a hiçbir istek ulaşmamıştır. İstek gittikten sonra kopan bağlantı
// bilinmeyen sonuçtur ve genel yolda kalır.
func agentUnreachable(err error) bool {
	var opErr *net.OpError
	if err == nil || !errors.As(err, &opErr) || opErr.Op != "dial" || opErr.Net != "unix" {
		return false
	}
	return errors.Is(opErr.Err, syscall.ECONNREFUSED) || errors.Is(opErr.Err, syscall.ENOENT) ||
		errors.Is(opErr.Err, syscall.EACCES) || errors.Is(opErr.Err, syscall.EPERM)
}

// Reasons of AGENT_UNREACHABLE (alpha.124, Frankfurt 2026-11-05). A second
// agent started by hand re-created /run/celikpanel/agent.sock as
// root:root 0660, so the panel's dial was refused (EACCES) for 40 minutes
// while the domain DNS tab said only "an internal error". The two causes need
// different words: the agent may be running fine behind a socket the panel
// may no longer open.
const (
	agentUnreachableReasonSocketDenied = "socket_denied"
	agentUnreachableReasonNotRunning   = "not_running"
)

// agentSocketDeniedMessage: reason, nothing changed, who acts, the one safe
// action, how it resumes (D-024).
const agentSocketDeniedMessage = "The panel is not allowed to open the CelikPanel Agent's connection " +
	"(/run/celikpanel/agent.sock), so this request was not carried out and nothing was changed. " +
	"This happens when the connection's permissions were changed, for example by an agent started by hand " +
	"outside systemd. The server owner runs sudo systemctl restart celikpanel-agent on the server: " +
	"it restarts only the Agent and gives the connection back its normal permissions; websites, mail and DNS keep running. " +
	"Then try again."

// agentUnreachableReason tells a refused socket from a missing agent.
func agentUnreachableReason(err error) string {
	var opErr *net.OpError
	if errors.As(err, &opErr) && (errors.Is(opErr.Err, syscall.EACCES) || errors.Is(opErr.Err, syscall.EPERM)) {
		return agentUnreachableReasonSocketDenied
	}
	return agentUnreachableReasonNotRunning
}

// agentUnreachableAlone is agentUnreachable for the shared error writer: the
// failed dial must be the only cause along the chain. A joined error, such
// as a failure together with its compensation, may carry a change that did
// happen, so "nothing was changed" would be false; it keeps the generic
// path. The one join accepted is the platform-identity sentinel with its
// cause, because that read runs before the RPC it guards.
// agentUnreachableAlone, ortak hata yazıcısı için agentUnreachable'dır:
// başarısız bağlantı kurma zincirdeki tek neden olmalıdır. Birleşik hata
// (örneğin bir hata ve onun telafisi) gerçekleşmiş bir değişiklik taşıyabilir;
// o zaman "hiçbir şey değişmedi" yanlış olur ve genel yolda kalır. Kabul edilen
// tek birleşim, platform kimliği işaretiyle nedenidir; o okuma koruduğu
// çağrıdan önce koşar.
func agentUnreachableAlone(err error) bool {
	for err != nil {
		if _, dial := err.(*net.OpError); dial {
			return agentUnreachable(err)
		}
		switch wrapped := err.(type) {
		case multiErrorUnwrapper:
			var cause error
			for _, part := range wrapped.Unwrap() {
				if part == errAgentRPCPlatformIdentityUnavailable {
					continue
				}
				if cause != nil {
					return false
				}
				cause = part
			}
			err = cause
		case singleErrorUnwrapper:
			err = wrapped.Unwrap()
		default:
			return false
		}
	}
	return false
}

// writeAgentUnreachable logs the cause and answers 503 AGENT_UNREACHABLE.
// writeAgentUnreachable nedeni günlüğe yazar ve 503 AGENT_UNREACHABLE döner.
func writeAgentUnreachable(w http.ResponseWriter, err error) {
	log.Printf("[%d] %v", http.StatusServiceUnavailable, err)
	reason := agentUnreachableReason(err)
	message := agentUnreachableMessage
	if reason == agentUnreachableReasonSocketDenied {
		message = agentSocketDeniedMessage
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusServiceUnavailable)
	_ = json.NewEncoder(w).Encode(apiErrorBody{Error: message, Code: errCodeAgentUnreachable, Reason: reason})
}

// writeCodedError is the single writer of the contract. action, when
// non-empty, is an in-panel path that fixes the refusal (e.g. "/components").
// writeCodedError, sözleşmenin tek yazıcısıdır. action boş değilse reti
// düzelten panel-içi yoldur (örn. "/components").
func writeCodedError(w http.ResponseWriter, status int, code, message, action string) {
	writeCodedErrorDetails(w, status, code, message, action, nil)
}

// These two stand here and not where they are said (site_limits.go and
// domain_handlers.go): those files name settings and audit actions "site.…", as
// the texts name theirs, and a test tells them apart by which files read the texts.
func siteMemoryFitsWords() languages.Words {
	return languages.In("refusal.siteMemory.fits")
}

func childZoneLocalWords() languages.Words {
	return languages.In("refusal.dns.childLocal")
}

// writeCodedWords is writeCodedError with a sentence of the server's texts
// (internal/languages/texts): `error` stays the English one.
func writeCodedWords(w http.ResponseWriter, status int, code string, words languages.Words, action string) {
	writeCodedBody(w, status, apiErrorBody{Error: words["en"], Words: words, Code: code, Action: action})
}

func writeCodedBody(w http.ResponseWriter, status int, body apiErrorBody) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

// writeCodedErrorDetails: the same contract plus the refusal's evidence list.
// writeCodedErrorDetails: aynı sözleşme + retin kanıt listesi.
func writeCodedErrorDetails(w http.ResponseWriter, status int, code, message, action string, details []string) {
	writeCodedBody(w, status, apiErrorBody{Error: message, Code: code, Action: action, Details: details})
}

// writeServiceStateRefreshFailure centralizes the refresh-failure code while
// emitting outcome flags only when the host mutation was positively confirmed.
func writeServiceStateRefreshFailure(w http.ResponseWriter, message string, mutationApplied bool) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadGateway)
	_ = json.NewEncoder(w).Encode(apiErrorBody{
		Error:           message,
		Code:            errCodeServiceStateRefreshFailed,
		PartialSuccess:  mutationApplied,
		MutationApplied: mutationApplied,
	})
}

// writeServiceStateRefreshFailed reports the deliberately asymmetric result
// used by ordinary service operations: the host mutation is complete, but the
// cache still represents the previous verified scan.
func writeServiceStateRefreshFailed(w http.ResponseWriter) {
	writeServiceStateRefreshFailure(
		w,
		"service action completed, but the refreshed service state could not be verified",
		true,
	)
}

// writeRoundcubeStateRefreshFailed does not turn an idempotent already-absent
// result or a lost RPC response into proof that this request changed the host.
func writeRoundcubeStateRefreshFailed(w http.ResponseWriter, mutationApplied bool) {
	writeServiceStateRefreshFailure(
		w,
		"the Roundcube removal outcome and current service state could not be verified",
		mutationApplied,
	)
}

// writeServiceFirewallSyncFailed reports a verified partial success: the
// service state is fresh, while the firewall still needs operator attention.
// writeServiceFirewallSyncFailed, doğrulanmış kısmi başarıyı bildirir: servis
// durumu tazedir ancak güvenlik duvarı hâlâ operatör müdahalesi gerektirir.
func writeServiceFirewallSyncFailed(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadGateway)
	_ = json.NewEncoder(w).Encode(apiErrorBody{
		Error:           "service action completed, but the active firewall policy could not be synchronized",
		Code:            errCodeFirewallSyncFailed,
		Action:          "/components",
		PartialSuccess:  true,
		MutationApplied: true,
	})
}

// writeServiceMailFilterSyncFailed reports verified package state while making
// the unsafe mail-flow follow-up impossible to overlook.
// writeServiceMailFilterSyncFailed, doğrulanmış paket durumunu bildirirken
// güvenli olmayan posta akışı takibini gözden kaçırılamaz hâle getirir.
func writeServiceMailFilterSyncFailed(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadGateway)
	_ = json.NewEncoder(w).Encode(apiErrorBody{
		Error:           "service removal completed, but the Postfix mail-filter chain could not be synchronized",
		Code:            errCodeMailFilterSyncFailed,
		Action:          "/components",
		PartialSuccess:  true,
		MutationApplied: true,
	})
}

// writeServiceUninstallPartial reports a verified host mutation whose package
// purge did not finish. It never exposes package-manager output to the browser.
// writeServiceUninstallPartial, paket kaldırması tamamlanmayan doğrulanmış
// makine değişikliğini bildirir. Paket yöneticisi çıktısını tarayıcıya açmaz.
//
// When dpkg refused it until the owner has run one command, the answer
// carries that reason and command (package_repair.go).
func writeServiceUninstallPartial(w http.ResponseWriter, repair hostcmd.PackageRepair) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadGateway)
	_ = json.NewEncoder(w).Encode(apiErrorBody{
		Error:           "the service was stopped or disabled, but its packages could not be fully removed",
		Code:            errCodeServiceUninstallPartial,
		Reason:          repair.Reason(),
		Vars:            packageRepairVars(repair),
		Action:          "/components",
		PartialSuccess:  true,
		MutationApplied: true,
	})
}

// writeServiceUninstallRefused reports a removal dpkg refused before anything
// on the server changed.
func writeServiceUninstallRefused(w http.ResponseWriter, repair hostcmd.PackageRepair) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusConflict)
	_ = json.NewEncoder(w).Encode(apiErrorBody{
		Error:  "Nothing was removed. " + repair.Sentence(),
		Code:   errCodeServiceUninstallRefused,
		Reason: repair.Reason(),
		Vars:   packageRepairVars(repair),
	})
}

// writeWebmailUninstallPartial reports a fresh scan where Roundcube is no
// longer detected, while serving cleanup or durable lease finalization still
// needs operator attention. An already-absent tree is not an applied mutation.
func writeWebmailUninstallPartial(w http.ResponseWriter, mutationApplied bool) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadGateway)
	_ = json.NewEncoder(w).Encode(apiErrorBody{
		Error:           "Roundcube removal is no longer detected, but webmail cleanup or durable finalization could not be fully verified",
		Code:            errCodeWebmailUninstallPartial,
		Action:          "/components",
		PartialSuccess:  true,
		MutationApplied: mutationApplied,
	})
}

// writeServerError logs the internal cause. Local platform-policy sentinels
// receive stable operator-facing codes; every other error remains a generic
// INTERNAL response.
func writeServerError(w http.ResponseWriter, err error) {
	writeServerErrorAs(w, nil, err)
}

// writeServerErrorFor is writeServerError for a request whose caller may see
// the Agent's own line (an administrator: AdminDetails become details).
func writeServerErrorFor(w http.ResponseWriter, r *http.Request, err error) {
	writeServerErrorAs(w, currentCaller(r), err)
}

func writeServerErrorAs(w http.ResponseWriter, caller *Caller, err error) {
	// A rights change naming an app closed to resellers by its licence is a
	// refusal with its reason, never a server error (alpha.118).
	var licence *serviceAppLicenceClosedError
	if errors.As(err, &licence) {
		writeServiceAppLicenceClosed(w, licence.App)
		return
	}
	// A failed dial of the Agent's socket is an unmet prerequisite with one
	// owner action, whatever the handler was doing: no request reached the
	// Agent. Every handler that reports through here names it (set14b O3:
	// GET /api/v1/firewall answered 500 with the Agent stopped). A connection
	// that broke after a request was sent is not a failed dial and keeps the
	// paths below.
	// Agent soketine bağlanamamak, işleyici ne yapıyor olursa olsun tek sahip
	// eylemli karşılanmamış önkoşuldur: Agent'a hiçbir istek ulaşmamıştır.
	// Buradan bildiren her işleyici bunu adıyla söyler. İstek gittikten sonra
	// kopan bağlantı başarısız bağlantı kurma değildir; aşağıdaki yollarda kalır.
	if agentUnreachableAlone(err) {
		writeAgentUnreachable(w, err)
		return
	}
	// alpha.130 lab: a change sent while systemd still reports the server
	// as starting is refused before it reaches the Agent; it is an unmet
	// prerequisite that clears by itself, never a bare 500 (D-024).
	if hostStillStartingError(err) {
		writeHostStarting(w, err)
		return
	}
	// 25 December 2026: the check of the DNS program ran out of time. What
	// the request did before it is not known here; refusedDNSCheckTimedOut is
	// for a request that did nothing.
	if errors.Is(err, errDNSReadinessTimedOut) {
		writeDNSCheckTimedOut(w, err, "", dnsCheckTimedOutMessage)
		return
	}
	if classification, ok := classifyStableAgentError(err); ok {
		log.Printf("[%d] %v", classification.Status, err)
		body := apiErrorBody{
			Error:   classification.Message,
			Code:    classification.Code,
			Reason:  classification.Reason,
			Detail:  classification.Detail,
			Restore: classification.Restore,
			Service: classification.Service, ServiceReason: classification.ServiceReason,
			ServiceActive: classification.ServiceActive,
		}
		if caller.hasAccountRole(roleAdmin) {
			body.Details = classification.AdminDetails
			if len(classification.AdminVars) > 0 {
				body.Vars = classification.AdminVars
			}
			if classification.AdminMessage != "" {
				body.Error = classification.AdminMessage
			}
			if classification.AdminReason != "" {
				body.Reason = classification.AdminReason
			}
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(classification.Status)
		_ = json.NewEncoder(w).Encode(body)
		return
	}
	if err != nil {
		log.Printf("[500] %v", err)
	}
	writeCodedError(w, http.StatusInternalServerError, errCodeInternal, "internal server error", "")
}

// errCodeHostStarting: systemd still reports the server as starting, so the
// Agent cannot read the host identity and refuses every change before it is
// sent. The same state the startup page shows as PANEL_STARTING, for a
// request that reached a handler.
const errCodeHostStarting = "HOST_STARTING"

const hostStartingMessage = "This server is still starting: its system manager (systemd) does not report it ready yet, " +
	"so CelikPanel did not send this change and nothing was changed. Nobody needs to act now: wait a minute and try again. " +
	"If the server is still starting after 10 minutes, the server owner runs `systemctl is-system-running` and " +
	"`systemctl --failed` on the server and fixes what keeps the boot from finishing."

// hostStartingReasonNoAnswer: the server may be running and only be busy;
// systemd gave no answer in time. The same refusal, with its own words.
const hostStartingReasonNoAnswer = "systemd_no_answer"

const hostNoAnswerMessage = "This server is busy: its system manager (systemd) did not answer in time, " +
	"so CelikPanel did not send this change and nothing was changed. Nobody needs to act now: wait a minute and try again."

// hostStillStartingError: the refusal names systemd still starting (or
// initializing), or says that it gave no answer in time. The message is also read when a handler kept only the text
// of the Agent's refusal.
func hostStillStartingError(err error) bool {
	if err == nil {
		return false
	}
	if startupHostStillStarting(err) || hostSystemdNoAnswer(err) {
		return true
	}
	message := err.Error()
	if !strings.Contains(message, "systemd is not ready") {
		return false
	}
	return strings.Contains(message, `"starting"`) || strings.Contains(message, `"initializing"`) ||
		strings.Contains(message, "state starting") || strings.Contains(message, "state initializing")
}

func writeHostStarting(w http.ResponseWriter, err error) {
	w.Header().Set("Retry-After", "15")
	w.Header().Set("Cache-Control", "no-store")
	if hostSystemdNoAnswer(err) {
		log.Printf("[503] systemd gave no answer: %v", err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		_ = json.NewEncoder(w).Encode(apiErrorBody{Error: hostNoAnswerMessage, Code: errCodeHostStarting, Reason: hostStartingReasonNoAnswer})
		return
	}
	log.Printf("[503] host still starting: %v", err)
	writeCodedError(w, http.StatusServiceUnavailable, errCodeHostStarting, hostStartingMessage, "")
}

// writeUsernameError answers a username ValidateUsername refused: a reserved
// name gets its own code (the page says why in the interface language), any
// other refusal keeps its explicit message.
// writeUsernameError, ValidateUsername'in reddettiği kullanıcı adını yanıtlar:
// ayrılmış ad kendi kodunu alır (sayfa nedenini arayüz dilinde söyler), diğer
// retler açık iletilerini korur.
func writeUsernameError(w http.ResponseWriter, err error) {
	if errors.Is(err, auth.ErrReservedUsername) {
		writeCodedError(w, http.StatusBadRequest, errCodeUsernameReserved, "that username is reserved; choose another", "")
		return
	}
	writeClientError(w, http.StatusBadRequest, err.Error())
}

// writeClientError returns a 4xx with a safe, explicit message. The
// message must be developer-authored, never derived from an internal
// error value.
// writeClientError güvenli, açık bir mesajla bir 4xx döndürür. Mesaj
// geliştirici tarafından yazılmalı, asla bir iç hata değerinden
// türetilmemelidir.
func writeClientError(w http.ResponseWriter, status int, message string) {
	writeCodedError(w, status, "", message, "")
}

// writeAgentError logs untrusted agent detail without returning it to the
// client, then delegates stable local-policy classification to writeServerError.
func writeAgentError(w http.ResponseWriter, err error, agentDetail string) {
	// The Agent's typed refusal of a site it could not prove may come as the
	// answer's error text alone; it is classified as such (site_not_proved.go).
	if err == nil {
		if _, _, ok := siteNotProvedFromText(agentDetail); ok {
			err = errors.New(agentDetail)
		} else if _, ok := siteStepRefusedFromText(agentDetail); ok {
			// R4c6: a refused run-as-site step (site_step_refused.go).
			err = errors.New(agentDetail)
		}
	}
	if agentDetail != "" {
		status := http.StatusInternalServerError
		if agentUnreachableAlone(err) || hostStillStartingError(err) {
			// The log line names the status writeServerError answers.
			// Günlük satırı writeServerError'ın döneceği durumu yazar.
			status = http.StatusServiceUnavailable
		} else if classification, ok := classifyStableAgentError(err); ok {
			status = classification.Status
		}
		log.Printf("[%d][agent] %s", status, boundedAgentDiagnostic(agentDetail))
	}
	writeServerError(w, err)
}

// writeAgentFailureFor answers an Agent's failure of a step a customer or
// reseller may ask for (14 December 2026). A failure with an answer of its
// own (the Agent not reachable, the server still starting, a stable
// refusal such as a site that could not be proved) keeps it. Otherwise the
// answer is the screen's code and sentence, which say who acts; the Agent's
// own line can name this server's paths and programs, so only the
// administrator reads it, as the answer's details.
func writeAgentFailureFor(w http.ResponseWriter, r *http.Request, status int, code, message string, err error, agentLine string) {
	if err == nil {
		if _, _, ok := siteNotProvedFromText(agentLine); ok {
			err = errors.New(agentLine)
		} else if _, ok := siteStepRefusedFromText(agentLine); ok {
			err = errors.New(agentLine)
		}
	}
	if err != nil {
		if _, stable := classifyStableAgentError(err); stable || agentUnreachableAlone(err) || hostStillStartingError(err) {
			writeServerErrorFor(w, r, err)
			return
		}
		if agentLine == "" {
			agentLine = err.Error()
		}
	}
	line := boundedAgentDiagnostic(agentLine)
	log.Printf("[%d][agent] %s: %s", status, code, line)
	body := apiErrorBody{Error: message, Code: code}
	if line != "" && currentCaller(r).hasAccountRole(roleAdmin) {
		body.Details = []string{line}
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

// boundedAgentDiagnostic is for server logs only. Agent strings can contain
// subprocess stderr, paths and terminal control characters; keep enough text
// for diagnosis without allowing one response to forge or flood log lines.
func boundedAgentDiagnostic(detail string) string {
	detail = strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return ' '
		}
		return r
	}, detail)
	detail = strings.TrimSpace(detail)
	const maximum = 512
	runes := []rune(detail)
	if len(runes) > maximum {
		detail = string(runes[:maximum]) + "…"
	}
	return detail
}
