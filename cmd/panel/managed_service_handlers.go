package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"
	"net/http"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/transport"
)

// ManagedServiceResponse represents a managed service with runtime status
type ManagedServiceResponse struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Icon        string   `json:"icon"`
	Category    string   `json:"category"`
	Versions    []string `json:"versions"` // Detected versions
	// Status is "unknown" until this host has actually been observed, and
	// only then "not_installed", "installed", "active (running)" and friends.
	// Status, bu makine gerçekten gözlenene dek "unknown"dır.
	Status string `json:"status"`
	// IsInstalled is a THREE-state answer and the pointer is the whole point
	// (R-040): true = observed present, false = observed absent, null = this
	// panel has never looked at this host for this service. Those are three
	// different facts and the first two must never speak for the third.
	//
	// Before this, a host that had never been scanned served the whole
	// catalogue as `is_installed: false, status: "not_installed"` — the same
	// bytes as a host inspected and found empty. Proven live on 3 September
	// 2026: at the same moment on the same host, /api/v1/dns/engine reported
	// BIND installed (it probes dpkg on every request) while
	// /api/v1/managed-services reported it absent, because no scan row
	// existed. A restored or freshly installed server read as empty.
	//
	// Why a null and not an added `observed` flag: a client that has not been
	// updated must not be able to read a false claim out of this field.
	// `false` alongside a new flag it ignores would keep it lying; `null`
	// fails that client's own type check, so it refuses the payload and says
	// so instead of drawing an inventory nobody took.
	//
	// IsInstalled ÜÇ durumlu bir yanıttır ve işaretçi tam da bunun içindir
	// (R-040): true = gözlendi ve var, false = gözlendi ve yok, null = bu
	// panel bu makineye bu servis için hiç bakmadı. Üçü ayrı olgudur ve ilk
	// ikisi üçüncünün yerine konuşamaz. Güncellenmemiş bir istemci bu alandan
	// yanlış bir iddia okuyamamalıdır; `null` onun kendi tür denetimine
	// takılır ve istemci, kimsenin yapmadığı bir envanteri çizmek yerine
	// yükü reddedip bunu söyler.
	IsInstalled *bool `json:"is_installed"`
	// InstalledEvidence names WHICH question produced IsInstalled on this
	// host: the systemd unit table, the package database, or the
	// application's own files. The DNS engine surface asks the package
	// database directly, so for a masked or sealed engine the two surfaces
	// can honestly disagree; the payload says which one this is rather than
	// pretending they are the same question. See
	// internal/core/service_install_evidence.go for why they are not merged.
	// InstalledEvidence, IsInstalled'i HANGİ sorunun ürettiğini adlandırır.
	InstalledEvidence core.ServiceInstallEvidence `json:"installed_evidence,omitempty"`
	ConflictWith      string                      `json:"conflict_with,omitempty"` // installed member of the same conflict group
	// RequiresMissing: unmet requirements blocking install (service ids or
	// group names) — the UI disables Install and says what to install first.
	// RequiresMissing: kurulumu engelleyen karşılanmamış gereksinimler (servis
	// id'leri ya da grup adları) — UI Kur'u kapatır ve önce neyin kurulacağını söyler.
	RequiresMissing []string `json:"requires_missing,omitempty"`
	// Provides (alpha.123, D-045): the capability seat this component fills
	// ("web-server"), from the one dependency map, so the install dialog can
	// offer the components that meet a missing seat.
	Provides []string `json:"provides,omitempty"`
	// NeedsMissing (alpha.118): for an INSTALLED tool (phpPgAdmin,
	// phpMyAdmin, Roundcube), the requirements it no longer has on this
	// server, read from the same scan, so it cannot work (owner's Boston
	// screens: PostgreSQL was removed and phpPgAdmin stayed "Installed").
	// The page says so on the tool's row with its two actions: install the
	// requirement again, or remove the tool. Read-only; nothing is changed.
	// A requirement nobody has observed is not claimed missing.
	// NeedsMissing: KURULU bir aracın bu sunucuda artık sahip olmadığı
	// gereksinimler; araç çalışamaz. Satır bunu iki eylemle söyler. Salt okur.
	NeedsMissing []string `json:"needs_missing,omitempty"`
	// NotOffered: this component installs from distro packages and has no
	// package mapping for THIS server's family — deliberately not offered here
	// ("installed means working" cannot be promised; see docs/DISTRO-SUPPORT).
	// The UI shows an honest badge instead of an Install button that would
	// only fail late in the agent. Portable components (empty Packages map —
	// node, roundcube) still need a certified host lifecycle boundary; the
	// RHEL preview therefore keeps them closed too.
	// NotOffered: bu bileşen dağıtım paketinden kurulur ve BU sunucunun ailesi
	// için paket eşlemesi yok — burada bilerek sunulmuyor ("kurulunca çalışır"
	// sözü verilemiyor; bkz. docs/DISTRO-SUPPORT). Arayüz, agent'ta geç
	// patlayacak bir Kur düğmesi yerine dürüst bir rozet gösterir. Taşınabilir
	// bileşenler (boş Packages — node, roundcube) de sertifikalı bir host yaşam
	// döngüsü sınırı ister; RHEL önizlemesinde onlar da kapalıdır.
	NotOffered       bool                                `json:"not_offered,omitempty"`
	NotOfferedKind   core.ManagedServiceInstallBlockKind `json:"not_offered_kind,omitempty"`
	NotOfferedReason string                              `json:"not_offered_reason,omitempty"`
	// Unmanaged (D-055): on an installed program the panel cannot install or
	// manage on this server (Exim from the distribution), what it keeps from
	// being installed. Set only on the Components answer
	// (components_listed.go).
	// Panelin yönetmediği kurulu program; yalnız Bileşenler yanıtında.
	Unmanaged *unmanagedComponentView `json:"unmanaged,omitempty"`
	// DBManager is the database tool's own block, on its entry only (slice
	// S3, dbmanager_card.go): it comes with the panel, the door's state, the
	// Agent's last findings and the firewall note.
	DBManager *dbmComponentBlock `json:"dbmanager,omitempty"`
	// Kind decides how the row is drawn and operated (D-010): "service" has a
	// daemon to start/stop, "runtime" is versioned and picked per site, "tool"
	// has no daemon of ours at all. It replaces the old `daemonless` flag,
	// which was inferred from an empty SystemNames list and therefore marked
	// three unrelated things with one bit.
	// Kind, satırın nasıl çizilip işletileceğini belirler (D-010): "service"
	// başlatılıp durdurulan bir daemon'a sahiptir, "runtime" sürümlüdür ve site
	// başına seçilir, "tool"un bize ait daemon'ı hiç yoktur. Boş SystemNames'ten
	// çıkarılan ve üç ayrı şeyi tek bitle işaretleyen eski `daemonless`
	// bayrağının yerine geçer.
	Kind core.ServiceKind `json:"kind"`
	// Unit: the real systemd unit behind this row, as found by the scan. The
	// UI's start/stop/restart targets THIS, not the id (BIND's id is "bind",
	// its unit is "named").
	// Unit: bu satırın arkasındaki gerçek systemd unit'i, taramanın bulduğu
	// hâliyle. Arayüzün başlat/durdur/yeniden başlatı BUNU hedefler, id'yi
	// değil (BIND'in id'si "bind", unit'i "named").
	Unit string `json:"unit,omitempty"`
	// Instances: the per-copy truth behind a runtime row (B3b) — one entry
	// per installed version, with unit/status/path/size. The version drawer
	// renders these; Versions above is just their version strings.
	// Instances: runtime satırının arkasındaki kopya-başına gerçek (B3b) —
	// kurulu sürüm başına bir kayıt: unit/durum/yol/boyut. Sürüm çekmecesi
	// bunları çizer; yukarıdaki Versions yalnız sürüm dizeleridir.
	Instances []core.ServiceInstance `json:"instances"`
	Packages  []string               `json:"packages,omitempty"` // distro packages (apt) shown before install
	// RemovalFactsFirst (D-055, 19 December 2026): the removal dialog names
	// nothing of this removal and keeps its confirm button closed until the
	// removal preview's facts (mail_server_removal) were read and shown;
	// Packages is the install's package, not what the removal purges
	// (core.MailServerRemovalShownFirst: Exim on Debian and Ubuntu).
	// RemovalFactsFirst: onay, kaldırma bilgisi okunup gösterilmeden açılmaz.
	RemovalFactsFirst bool `json:"removal_facts_first,omitempty"`
	// RepairPackage is emitted only when the scan provides one unambiguous,
	// managed package name accepted by the service's trusted repo pattern.
	// Re-running Install then repairs that exact version instead of silently
	// switching a stopped versioned service back to its distro meta-package.
	// RepairPackage yalniz tarama, servisin guvenilir depo desenine uyan tek ve
	// belirsiz olmayan bir yonetilen paket adi buldugunda yayimlanir. Install'i
	// yeniden calistirmak dagitim meta-paketine sessizce donmek yerine tam bu
	// surumu onarir.
	RepairPackage string `json:"repair_package,omitempty"`
	// RepairAvailable is false when a version-specific apt service cannot be
	// tied to exactly one installed, catalogue-matching package, or when this
	// host family has no certified repair lifecycle. The UI must not turn an
	// observed package into an unsupported mutation.
	// RepairAvailable, surume ozel apt servisi katalogla eslesen tek bir kurulu
	// pakete baglanamiyorsa ya da bu host ailesinin sertifikali onarim yasam
	// dongusu yoksa false olur. UI, gozlenen paketi desteklenmeyen bir
	// mutasyona cevirmemelidir.
	RepairAvailable bool              `json:"repair_available"`
	ConfigFiles     []core.ConfigFile `json:"config_files"` // Detected config files
	// Ports: the inbound ports this component exposes ("443/tcp"), from the
	// catalogue. The firewall already opens exactly these on install; showing
	// them per component answers "what did this open on my server?" without
	// reading the global port strip and guessing which service owns what.
	// Ports: bu bileşenin dışa açtığı gelen portlar ("443/tcp"), katalogdan.
	// Güvenlik duvarı kurulumda zaten tam bunları açar; bileşen başına
	// göstermek, "bu sunucumda neyi açtı?" sorusunu, genel port şeridini okuyup
	// hangisinin kime ait olduğunu tahmin etmeden yanıtlar.
	Ports []string `json:"ports,omitempty"`
	// Installed package version (alpha.97, D-036; additive, see
	// managed_service_package_versions.go). Set only for an observed,
	// installed component that is not a multi-version runtime. PackageVersion
	// is the full version as the package database prints it, only when every
	// installed package of the component agrees; PackageVersionShort is its
	// upstream part for the row; PackageVersionsDiffer says the packages
	// report different versions; PackageVersions lists them for the
	// component's page; PackageVersionKept says the package manager was busy
	// at the last scan and these are the versions read at
	// PackageVersionReadAt.
	// Kurulu paket sürümü: paket veritabanının kendi yanıtı; bilinmeyen boş kalır.
	PackageVersion        string                              `json:"package_version,omitempty"`
	PackageVersionShort   string                              `json:"package_version_short,omitempty"`
	PackageVersionsDiffer bool                                `json:"package_versions_differ,omitempty"`
	PackageVersions       []transport.InstalledPackageVersion `json:"package_versions,omitempty"`
	PackageVersionKept    bool                                `json:"package_version_kept,omitempty"`
	PackageVersionReadAt  string                              `json:"package_version_read_at,omitempty"`
	// PackageVersionKeptLong: the kept reading is more than a day old, so the
	// page adds a short line on what the server administrator checks.
	PackageVersionKeptLong bool `json:"package_version_kept_long,omitempty"`
	// PHPBinding is the PHP version an installed PHP tool (Roundcube,
	// phpMyAdmin, phpPgAdmin) is served from, as the last scan read it
	// (alpha.104). Ready is false when that version's PHP-FPM socket did not
	// exist: the tool is installed but cannot answer. Absent when unknown.
	// PHPBinding, kurulu bir PHP aracının sunulduğu PHP sürümüdür.
	PHPBinding *transport.PHPToolBinding `json:"php_binding,omitempty"`
	// Waiting (alpha.118): installed, not running yet, and it starts by
	// itself once an outside step finishes ("first_signatures": ClamAV
	// before freshclam's first download). Only on an installed, stopped row.
	// Waiting: kurulu, henüz çalışmıyor; dış adım bitince kendiliğinden başlar.
	Waiting string `json:"waiting,omitempty"`
}

// waitingForResponse keeps a waiting reason only while the row is installed
// and not running: a running daemon is ready, whatever the last scan said.
func waitingForResponse(installed bool, status, waiting string) string {
	if !installed || strings.HasPrefix(strings.ToLower(status), "active") {
		return ""
	}
	if waiting != transport.InstallWaitingFirstSignatures {
		return ""
	}
	return waiting
}

// clamAVWaitingForSignatures asks the Agent (read only) whether ClamAV has
// any signatures yet. Best effort: an Agent that cannot say leaves the row
// as it was (stopped), never a guessed "waiting".
func (p *Panel) clamAVWaitingForSignatures(ctx context.Context) string {
	var status transport.MalwareScannerStatusResponse
	if err := p.callAgentContext(ctx, "Agent.MalwareScannerStatusV1", &transport.MalwareScannerStatusRequest{}, &status); err != nil {
		return ""
	}
	if status.State == transport.MalwareScannerNoSignatures {
		return transport.InstallWaitingFirstSignatures
	}
	return ""
}

// Installed answers the only question the panel's own logic may ask of a
// three-state field: is this service KNOWN to be present. Unobserved is not
// "absent" — it is "we have not looked" — and every internal caller that is
// about to install, gate or count must treat it as a fact it does not have.
// Installed, panelin kendi mantığının üç durumlu bir alana sorabileceği tek
// soruyu yanıtlar: bu servisin var olduğu BİLİNİYOR mu? Gözlenmemiş, "yok"
// değildir.
func (r ManagedServiceResponse) Installed() bool {
	return r.IsInstalled != nil && *r.IsInstalled
}

// Observed reports whether this host was ever actually asked about this
// service. / Observed, bu makineye bu servisin gerçekten sorulup
// sorulmadığını bildirir.
func (r ManagedServiceResponse) Observed() bool { return r.IsInstalled != nil }

// managedServicesPayload is what both endpoints return: the cached scan and
// when it ran. A null scanned_at means no scan has ever run.
// managedServicesPayload iki uç noktanın da döndürdüğüdür: önbellekteki
// tarama ve ne zaman koştuğu. scanned_at null ise hiç tarama koşmamıştır.
type managedServicesPayload struct {
	ScannedAt *time.Time `json:"scanned_at"`
	// ScanAgeSeconds is how old that scan is on THIS server's clock at the
	// moment of the answer; null when no scan has run. The page dates the
	// scan by subtracting it from the time it received the answer, so the
	// freshness it shows needs no agreement between the server's clock and
	// the browser's: the server already judges the conditional scan's
	// freshness on its own clock (managedServicesCacheWithin), and this tells
	// the page the same thing. A negative value means the stamp is later than
	// this server's clock (the clock moved back); like the conditional scan,
	// the page does not take it as fresh.
	// ScanAgeSeconds, o taramanın yanıt anında BU sunucunun saatiyle yaşıdır;
	// hiç tarama yoksa null. Sayfa, taramayı yanıtı aldığı andan bunu
	// çıkararak tarihler; gösterdiği tazelik sunucu ile tarayıcı saatlerinin
	// uyuşmasına dayanmaz. Sunucu koşullu taramanın tazeliğine zaten kendi
	// saatiyle karar verir (managedServicesCacheWithin); bu alan sayfaya aynı
	// şeyi söyler. Eksi değer, damganın bu sunucunun saatinden sonra olduğu
	// anlamına gelir (saat geri gitti); koşullu tarama gibi sayfa da onu taze
	// saymaz.
	ScanAgeSeconds *float64                 `json:"scan_age_seconds"`
	Services       []ManagedServiceResponse `json:"services"`
	Profiles       []MailProfileResponse    `json:"profiles"`
	// Bundles are the ready bundles (alpha.94, D-034): shortcuts over the
	// components above, derived from the same scan and mail profiles.
	// Additive; an older page ignores it.
	// Hazır paketler: yukarıdaki bileşenler üzerinde kısayollar.
	Bundles          []BundleResponse `json:"bundles"`
	DNSIdentityReady bool             `json:"dns_identity_ready"`
	// MailHostname is what the mail install screen needs to know before it
	// asks: the name this server carries now, the name the install would use,
	// and where that name came from.
	// MailHostname, posta kurulum ekranının sormadan önce bilmesi gerekendir:
	// bu sunucunun şu an taşıdığı ad, kurulumun kullanacağı ad ve o adın
	// nereden geldiği.
	MailHostname MailHostnameIdentity `json:"mail_hostname"`
	// MailDNSGuidance is additive (2026-10-16): present only when the mail
	// profiles wait for a DNS identity on a secondary DNS server, where the
	// record has to be created on the primary or at the DNS provider.
	// Ikincil DNS sunucusunda posta kaydinin nerede olusturulacagi.
	MailDNSGuidance *mailProfileDNSGuidance `json:"mail_dns_guidance,omitempty"`
	// WebmailCleanup is additive (alpha.95): present only when the Panel's
	// own record shows a Roundcube install or removal that did not finish
	// ("install_failed" or "removal_incomplete"; webmail_cleanup_record.go).
	// The Components row offers the leftovers cleanup only then.
	// Panel'in kaydı bitmeyen bir Roundcube kurulumu ya da kaldırması
	// gösterdiğinde vardır; satır temizliği yalnız o zaman sunar.
	WebmailCleanup string `json:"webmail_cleanup,omitempty"`
	// rowsHost is the host the rows were built from; the D-055 rule reads the
	// same host (componentsAnswer). Not sent.
	// Satırların kurulduğu sunucu profili; gönderilmez.
	rowsHost core.ManagedServiceHostProfile
}

// stampScanAge sets ScanAgeSeconds from ScannedAt on this server's clock at
// `now`, the moment the answer is written; millisecond precision is enough
// for a five-minute window.
// stampScanAge, ScanAgeSeconds'ı yanıtın yazıldığı `now` anında bu
// sunucunun saatiyle ScannedAt'ten hesaplar; beş dakikalık pencere için
// milisaniye yeterlidir.
func (payload *managedServicesPayload) stampScanAge(now time.Time) {
	payload.ScanAgeSeconds = nil
	if payload.ScannedAt == nil {
		return
	}
	age := math.Round(now.Sub(*payload.ScannedAt).Seconds()*1000) / 1000
	payload.ScanAgeSeconds = &age
}

// serviceObservation is everything a scan can DISCOVER about this host: is the
// package there, is the unit up, which versions exist, where are the configs.
// Catalogue facts — name, description, icon, kind, package names — are
// deliberately absent, because they are not properties of the host. They live
// in code and are re-joined on every read.
//
// This split is the fix for a real bug: the cache used to store whole API
// responses, catalogue fields included. Every catalogue edit then stayed
// invisible until someone happened to press Scan — a service renamed in code
// kept its old name on screen, and a newly added one did not appear at all.
// The Kind field shipped empty on both live servers for exactly this reason.
// Caching a fact that lives in code is how code and screen drift apart.
//
// serviceObservation, bir taramanın bu makine hakkında KEŞFEDEBİLECEĞİ her
// şeydir: paket var mı, unit ayakta mı, hangi sürümler var, config'ler nerede.
// Katalog gerçekleri — ad, açıklama, ikon, kind, paket adları — bilerek yoktur;
// çünkü bunlar makinenin özellikleri değildir. Kodda yaşarlar ve her okumada
// yeniden birleştirilirler.
//
// Bu ayrım gerçek bir hatanın düzeltmesidir: önbellek eskiden katalog alanları
// dahil tüm API yanıtlarını saklıyordu. Böylece her katalog düzeltmesi, biri
// Tara'ya basana dek görünmez kalıyordu — kodda adı değişen servis ekranda eski
// adıyla duruyor, yeni eklenen hiç çıkmıyordu. Kind alanının iki canlı sunucuda
// da boş yayınlanmasının sebebi tam buydu. Kodda yaşayan bir gerçeği
// önbelleğe almak, kod ile ekranın birbirinden ayrı düşme biçimidir.
type serviceObservation struct {
	ID          string `json:"id"`
	IsInstalled bool   `json:"is_installed"`
	Status      string `json:"status"`
	// Unit is the systemd unit the scan ACTUALLY found for this service —
	// "named" for BIND, "apache2" for Apache. Start/stop/restart must target
	// this, never the catalogue id: the two are equal for most services
	// (nginx, postfix) and different for exactly the ones that broke live
	// (operator, 24 Jul: BIND installed, stop/restart did nothing — the panel
	// was calling `systemctl stop bind`, a unit that does not exist).
	// Unit, taramanın bu servis için GERÇEKTEN bulduğu systemd unit'idir —
	// BIND'de "named", Apache'de "apache2". Başlat/durdur/yeniden başlat bunu
	// hedeflemeli, asla katalog id'sini: ikisi çoğu serviste aynıdır (nginx,
	// postfix) ve tam da canlıda kırılanlarda farklıdır (operatör, 24 Tem:
	// BIND kurulu, durdur/yeniden başlat hiçbir şey yapmıyordu — panel
	// `systemctl stop bind` çağırıyordu; öyle bir unit yok).
	Unit        string            `json:"unit,omitempty"`
	ConfigFiles []core.ConfigFile `json:"config_files,omitempty"`
	// PHPBinding: see ManagedServiceResponse.PHPBinding (alpha.104).
	PHPBinding *transport.PHPToolBinding `json:"php_binding,omitempty"`
	// Waiting: see ManagedServiceResponse.Waiting (alpha.118).
	Waiting string `json:"waiting,omitempty"`
	// Instances is the per-copy truth for runtimes (B3b), straight from
	// Agent.ListServiceInstances: version, unit, path, managed, per-unit
	// status. The scan no longer parses versions out of unit names.
	// Instances, runtime'lar için kopya-başına gerçektir (B3b), doğrudan
	// Agent.ListServiceInstances'tan gelir: sürüm, unit, yol, yönetilen,
	// unit başına durum. Tarama artık unit adından sürüm ayrıştırmaz.
	Instances []core.ServiceInstance `json:"instances,omitempty"`
	// Versions is kept ONLY so cache rows written before B3b still decode —
	// new scans never write it. When Instances is empty, catalogView falls
	// back to it (minus the dead "default" sentinel) so an upgraded panel
	// keeps showing versions until the next scan.
	// Versions YALNIZ B3b öncesi yazılmış önbellek satırları çözülebilsin diye
	// durur — yeni taramalar onu hiç yazmaz. Instances boşken catalogView ona
	// düşer (ölü "default" sentinel'i hariç); güncellenen panel bir sonraki
	// taramaya dek sürümleri göstermeyi sürdürür.
	Versions []string `json:"versions,omitempty"`
	// InstalledRepoPackages comes from Agent.InstalledRepoPackages. Unlike a
	// unit name, this remains truthful when PostgreSQL/PHP is stopped. It is
	// persisted as observed host state; old cache rows simply decode it as an
	// empty slice and therefore fail closed for version-specific Repair.
	// InstalledRepoPackages, Agent.InstalledRepoPackages'tan gelir; PostgreSQL
	// veya PHP durmuş olsa da unit adından daha doğru kalır. Gözlenen makine
	// durumu olarak saklanır; eski önbellek satırları boş dilime çözülür ve sürüme
	// özel Onarım için güvenli biçimde kapalı kalır.
	InstalledRepoPackages []string `json:"installed_repo_packages,omitempty"`
	// PackageVersions are the component's installed packages and versions
	// from Agent.InstalledPackageVersionsV1 (alpha.97), read at
	// PackageVersionsReadAt; Kept marks versions carried over from an earlier
	// scan because the package manager was busy. A row written before
	// alpha.97 has none of the three and reads as unknown.
	// Paket sürümleri; alpha.97 öncesi satırda yoktur ve bilinmez okunur.
	PackageVersions         []transport.InstalledPackageVersion `json:"package_versions,omitempty"`
	PackageVersionsReadAt   string                              `json:"package_versions_read_at,omitempty"`
	PackageVersionsKept     bool                                `json:"package_versions_kept,omitempty"`
	PackageVersionsKeptLong bool                                `json:"package_versions_kept_long,omitempty"`
}

// scanCacheDoc is the persisted shape. An object (not a bare array) so the
// legacy format is told apart by its first byte.
// scanCacheDoc kalıcılaştırılan biçimdir. Eski biçimden ilk baytıyla ayrılsın
// diye çıplak dizi değil nesnedir.
type scanCacheDoc struct {
	Observations []serviceObservation `json:"observations"`
	WebmailReady *bool                `json:"webmail_ready,omitempty"`
	// WebmailCannotSend (alpha.145): the Agent read webmail's configuration
	// as still sending without encryption (webmail_sending.go).
	WebmailCannotSend bool `json:"webmail_cannot_send,omitempty"`
}

type decodedScanCache struct {
	Observations      []serviceObservation
	WebmailReady      bool
	WebmailProven     bool
	WebmailCannotSend bool
}

// These wire types mirror Agent.InstalledRepoPackages. Only ServiceID crosses
// the privilege boundary; the package pattern remains agent-owned catalogue
// data and can never be supplied by the browser or panel.
// Bu wire tipleri Agent.InstalledRepoPackages'i yansitir. Yetki sinirini yalniz
// ServiceID gecer; paket deseni agent katalogunda kalir ve tarayici ya da panel
// tarafindan verilemez.
type installedRepoPackagesReq = transport.InstalledRepoPackagesRequest

type installedRepoPackagesResp = transport.InstalledRepoPackagesResponse

// decodeScanCache reads both formats. A row written before the split is a
// JSON array of full responses; its observed fields are still in there, so an
// upgraded panel keeps showing the right state instead of blanking the page
// until the operator reruns a scan.
// decodeScanCache iki biçimi de okur. Ayrımdan önce yazılmış satır, tam
// yanıtlardan oluşan bir JSON dizisidir; gözlem alanları hâlâ içindedir, bu
// yüzden güncellenen panel, operatör yeniden tarama koşturana dek sayfayı
// boşaltmak yerine doğru durumu göstermeyi sürdürür.
func decodeScanCache(data string) ([]serviceObservation, error) {
	decoded, err := decodeScanCacheSnapshot(data)
	return decoded.Observations, err
}

func decodeScanCacheSnapshot(data string) (decodedScanCache, error) {
	trimmed := strings.TrimSpace(data)
	if strings.HasPrefix(trimmed, "[") {
		var legacy []ManagedServiceResponse
		if err := json.Unmarshal([]byte(trimmed), &legacy); err != nil {
			return decodedScanCache{}, fmt.Errorf("decode legacy service scan cache: %w", err)
		}
		obs := make([]serviceObservation, 0, len(legacy))
		for _, l := range legacy {
			obs = append(obs, serviceObservation{
				ID:          l.ID,
				IsInstalled: l.Installed(),
				Status:      l.Status,
				Versions:    l.Versions,
				ConfigFiles: l.ConfigFiles,
			})
		}
		return decodedScanCache{Observations: obs}, nil
	}
	var envelope struct {
		Observations      json.RawMessage `json:"observations"`
		WebmailReady      *bool           `json:"webmail_ready"`
		WebmailCannotSend bool            `json:"webmail_cannot_send"`
	}
	if err := json.Unmarshal([]byte(trimmed), &envelope); err != nil {
		return decodedScanCache{}, fmt.Errorf("decode service scan cache: %w", err)
	}
	if len(envelope.Observations) == 0 || string(envelope.Observations) == "null" {
		return decodedScanCache{}, fmt.Errorf("decode service scan cache: observations are missing")
	}
	var observations []serviceObservation
	if err := json.Unmarshal(envelope.Observations, &observations); err != nil {
		return decodedScanCache{}, fmt.Errorf("decode service scan observations: %w", err)
	}
	decoded := decodedScanCache{Observations: observations, WebmailCannotSend: envelope.WebmailCannotSend}
	if envelope.WebmailReady != nil {
		decoded.WebmailReady = *envelope.WebmailReady
		decoded.WebmailProven = true
	}
	return decoded, nil
}

// safeRepairPackage returns observed package identity only when it is
// unambiguous and bounded again by the panel catalogue's trusted package
// regexp. The agent already performs this validation against its own
// catalogue; repeating it here prevents a stale or mismatched agent response
// from becoming an install argument.
// safeRepairPackage, gozlenen paket kimligini yalniz tek anlamliysa ve panel
// katalogunun guvenilir paket regexp'iyle yeniden sinirlanmissa dondurur. Agent
// ayni dogrulamayi kendi katalogunda yapar; burada tekrarlamak eski veya uyumsuz
// agent yanitinin kurulum argumani olmasini engeller.
func safeRepairPackage(managed *core.ManagedService, o serviceObservation, pkgFamily string) string {
	if managed == nil || pkgFamily != "apt" || managed.Repo == nil || managed.Repo.PackagePattern == "" {
		return ""
	}
	re, err := regexp.Compile(managed.Repo.PackagePattern)
	if err != nil {
		return ""
	}
	candidates := map[string]struct{}{}
	for _, raw := range o.InstalledRepoPackages {
		candidate := strings.TrimSpace(raw)
		if candidate != "" && re.FindString(candidate) == candidate {
			candidates[candidate] = struct{}{}
		}
	}
	if len(candidates) != 1 {
		return ""
	}
	for candidate := range candidates {
		return candidate
	}
	return ""
}

// repairSelection makes the fail-closed choice explicit. Established apt and
// pacman lifecycles preserve their current repair behavior. An apt service
// with a versioned repository pattern must reuse exactly one observed package.
// Every other family, including the still-uncertified dnf preview, is blocked.
// repairSelection, guvenli-kapali secimi acik eder. Yerlesik apt ve pacman
// yasam donguleri mevcut onarim davranislarini korur. Surumlu depo deseni olan
// apt servisi tam bir gozlenen kurulu paketi yeniden kullanmalidir. Henuz
// sertifikali olmayan dnf onizlemesi dahil diger her aile kapali kalir.
func repairSelection(managed *core.ManagedService, o serviceObservation, pkgFamily string) (string, bool) {
	if managed == nil {
		return "", false
	}
	switch pkgFamily {
	case "apt":
		if managed.Repo != nil && managed.Repo.PackagePattern != "" {
			pkg := safeRepairPackage(managed, o, pkgFamily)
			return pkg, pkg != ""
		}
		return "", true
	case "pacman":
		return "", true
	default:
		return "", false
	}
}

// catalogView joins observations onto the catalogue and derives what depends
// on both: install-blocking conflicts and unmet requirements. It is the only
// place a ManagedServiceResponse is built, so the cached read and a fresh scan
// cannot answer differently.
// catalogView, gözlemleri kataloğa birleştirir ve ikisine birden bağlı olanı
// türetir: kurulumu engelleyen çakışmalar ve karşılanmamış gereksinimler.
// ManagedServiceResponse'un kurulduğu tek yer burasıdır; böylece önbellekten
// okuma ile taze tarama farklı yanıt veremez.
func catalogView(obs []serviceObservation, pkgFamily string) []ManagedServiceResponse {
	return catalogViewForHost(obs, core.ManagedServiceHostProfile{PackageFamily: pkgFamily})
}

// toolNeedsMissing is RequirementsMissing for an installed tool, kept to
// what the scan has actually observed: a requirement whose own row (or, for
// a seat such as "web-server", any member's row) was never observed is not
// claimed missing, because an unobserved row is unknown, not absent.
// Kurulu bir aracın eksik gereksinimleri; gözlenmemiş satır "yok" sayılmaz.
func toolNeedsMissing(tool *core.ManagedService, byID map[string]serviceObservation, installed map[string]bool) []string {
	var out []string
	for _, requirement := range core.RequirementsMissing(tool, installed) {
		observed := false
		if _, ok := byID[requirement]; ok {
			observed = true
		} else {
			observed = true
			members := 0
			for i := range core.ManagedServices {
				if core.ManagedServices[i].ConflictGroup != requirement {
					continue
				}
				members++
				if _, ok := byID[core.ManagedServices[i].ID]; !ok {
					observed = false
				}
			}
			observed = observed && members > 0
		}
		if observed {
			out = append(out, requirement)
		}
	}
	return out
}

func catalogViewForHost(obs []serviceObservation, host core.ManagedServiceHostProfile) []ManagedServiceResponse {
	pkgFamily := host.PackageFamily
	byID := make(map[string]serviceObservation, len(obs))
	installedSet := map[string]bool{}
	for _, o := range obs {
		byID[o.ID] = o
		if o.IsInstalled {
			installedSet[o.ID] = true
		}
	}

	// Conflict groups: which group already has an installed member, and who.
	// Çakışma grupları: hangi grupta zaten kurulu üye var ve kim.
	groupOwner := map[string]string{}
	for i := range core.ManagedServices {
		m := &core.ManagedServices[i]
		if m.ConflictGroup != "" && installedSet[m.ID] {
			groupOwner[m.ConflictGroup] = m.Name
		}
	}

	response := make([]ManagedServiceResponse, 0, len(core.ManagedServices))
	for _, managed := range core.ManagedServices {
		// `observed` is the difference between "the host answered about this
		// service" and "nobody asked". A scan writes one observation per
		// catalogue entry, so a missing entry means exactly one of two
		// things, and both are honestly "not checked": no scan has ever run
		// on this host, or this service entered the catalogue after the last
		// scan was taken. The zero value of the map lookup used to be read as
		// "absent", which is how R-040 turned silence into a claim.
		// `observed`, "makine bu servis hakkında yanıt verdi" ile "kimse
		// sormadı" arasındaki farktır. Tarama, katalog kalemi başına bir
		// gözlem yazar; kayıt yoksa ya bu makinede hiç tarama koşmamıştır ya
		// da servis son taramadan sonra kataloğa girmiştir — ikisi de dürüstçe
		// "bakılmadı"dır.
		o, observed := byID[managed.ID]
		instances := o.Instances
		if instances == nil {
			instances = []core.ServiceInstance{}
		}
		// Versions is derived, never stored: the managed instances' versions,
		// newest-first as the agent reported them. The "default" sentinel is
		// dead — an installed service with no known versions now says [] and
		// the UI renders the honest "—". (It used to say ["default"], a word
		// that leaked into router state, ?version= queries and even RPC
		// calls, meaning three different things on the way.)
		// Versions türetilir, saklanmaz: yönetilen kopyaların sürümleri,
		// agent'ın bildirdiği gibi en yeni önce. "default" sentinel'i öldü —
		// sürümü bilinmeyen kurulu servis artık [] der ve arayüz dürüst "—"
		// çizer. (Eskiden ["default"] derdi; o kelime yönlendirici durumuna,
		// ?version= sorgularına, hatta RPC çağrılarına sızıyor ve yol boyunca
		// üç ayrı anlama geliyordu.)
		versions := []string{}
		for _, in := range instances {
			if in.Managed && in.Version != "" && !contains(versions, in.Version) {
				versions = append(versions, in.Version)
			}
		}
		if len(versions) == 0 {
			// Pre-B3b cache rows carry Versions instead of Instances; honor
			// them (minus the sentinel) until the next scan replaces them.
			// B3b öncesi önbellek satırları Instances yerine Versions taşır;
			// bir sonraki tarama yenileyene dek (sentinel hariç) onlara uy.
			for _, v := range o.Versions {
				if v != "default" && !contains(versions, v) {
					versions = append(versions, v)
				}
			}
		}
		configFiles := o.ConfigFiles
		if configFiles == nil {
			configFiles = []core.ConfigFile{}
		}
		status := o.Status
		conflictWith := ""
		var requiresMissing, needsMissing []string
		repairPackage, repairAvailable := repairSelection(&managed, o, pkgFamily)

		// Not-installed catalogue services are listed too, so the panel can
		// offer a one-click install. They carry status "not_installed"; the UI
		// shows an Install button instead of start/stop/manage.
		// Kurulu-olmayan katalog servisleri de listelenir ki panel tek-tık
		// kurulum sunabilsin. "not_installed" durumu taşırlar; arayüz
		// başlat/durdur/yönet yerine Kur düğmesi gösterir.
		notOffered := false
		notOfferedKind := core.ManagedServiceInstallBlockNone
		notOfferedReason := ""
		var isInstalled *bool
		switch {
		case !observed:
			// Never looked. Say exactly that, in both fields that carry it:
			// is_installed is null and status is "unknown". Conflicts and
			// unmet requirements are withheld too — both are read off the
			// installed set, and an empty set here means "unknown", not
			// "nothing is installed". Not-offered stays: it is a catalogue
			// and host-family fact that needs no observation.
			// Hiç bakılmadı. Bunu tam olarak söyle: is_installed null,
			// status "unknown". Çakışma ve karşılanmamış gereksinimler de
			// söylenmez — ikisi de kurulu kümeden okunur ve buradaki boş küme
			// "hiçbir şey kurulu değil" değil "bilinmiyor" demektir.
			status = "unknown"
			notOfferedKind, notOfferedReason = core.ManagedServiceInstallBlockForHost(&managed, host)
			notOffered = notOfferedReason != ""
		case !o.IsInstalled:
			installedFalse := false
			isInstalled = &installedFalse
			status = "not_installed"
			// Blocked only if the group's installed member is someone else.
			// Yalnız grubun kurulu üyesi bir başkasıysa engellenir.
			if managed.ConflictGroup != "" {
				if owner, ok := groupOwner[managed.ConflictGroup]; ok && owner != managed.Name {
					conflictWith = owner
				}
			}
			requiresMissing = core.RequirementsMissing(&managed, installedSet)
			// Package-installed component with no mapping for this family →
			// honestly not offered here. This outranks conflicts and
			// requirements: telling someone to install an SMTP server first,
			// for a filter this distro cannot run, would be theatre.
			// Paketle kurulan bileşenin bu aile için eşlemesi yoksa → burada
			// dürüstçe sunulmuyor. Arayüz mevcut bir rakip servis çakışmasını
			// bu rozetten önce gösterir; böylece BIND/Exim için asıl engel
			// kaybolmaz. Gereksinimlerse ancak kurulum sunulduğunda anlamlıdır.
			notOfferedKind, notOfferedReason = core.ManagedServiceInstallBlockForHost(&managed, host)
			notOffered = notOfferedReason != ""
		default:
			installedTrue := true
			isInstalled = &installedTrue
			if managed.Kind == core.KindTool {
				needsMissing = toolNeedsMissing(&managed, byID, installedSet)
			} else {
				// alpha.123 (D-045): an installed service whose required
				// component is gone (Fail2ban without the firewall engine)
				// says so on its row with the install button; roles are left
				// to the install side.
				for _, missing := range toolNeedsMissing(&managed, byID, installedSet) {
					if core.GetManagedServiceByID(missing) != nil {
						needsMissing = append(needsMissing, missing)
					}
				}
			}
		}

		var packageVersion, packageVersionShort string
		var packageVersionsDiffer bool
		var packageVersions []transport.InstalledPackageVersion
		packageVersionReadAt, packageVersionKept, packageVersionKeptLong := "", false, false
		// alpha.120: a runtime that is the distribution's own single version
		// (Python: no vendor repository, no copies the panel installed) says
		// its package version like any other component; the multi-version
		// runtimes keep their per-copy versions (owner's Boston screens: the
		// Python row said "Installed" with no version).
		// Dağıtımın tek sürümlü çalışma ortamı (Python) paket sürümünü söyler.
		distributionRuntime := managed.Kind == core.KindRuntime && managed.Repo == nil && len(versions) == 0
		if isInstalled != nil && *isInstalled && (managed.Kind != core.KindRuntime || distributionRuntime) && len(o.PackageVersions) > 0 {
			packageVersion, packageVersionShort, packageVersionsDiffer = packageVersionView(o.PackageVersions)
			if packageVersion != "" || packageVersionsDiffer {
				packageVersions = o.PackageVersions
				packageVersionReadAt, packageVersionKept = o.PackageVersionsReadAt, o.PackageVersionsKept
				packageVersionKeptLong = o.PackageVersionsKept && o.PackageVersionsKeptLong
			}
		}

		response = append(response, ManagedServiceResponse{
			ID:                managed.ID,
			Unit:              o.Unit,
			Name:              managed.Name,
			Description:       managed.Description,
			Icon:              managed.Icon,
			Category:          managed.Category,
			Versions:          versions,
			Instances:         instances,
			Status:            status,
			IsInstalled:       isInstalled,
			InstalledEvidence: core.InstalledEvidenceFor(&managed, pkgFamily),
			ConflictWith:      conflictWith,
			RequiresMissing:   requiresMissing,
			Provides:          core.RuleFor(managed.ID).Provides,
			NeedsMissing:      needsMissing,
			NotOffered:        notOffered,
			NotOfferedKind:    notOfferedKind,
			NotOfferedReason:  notOfferedReason,
			Ports:             portStrings(managed.FirewallPorts),
			Kind:              managed.Kind,
			Packages:          managed.Packages[pkgFamily],
			RemovalFactsFirst: core.MailServerRemovalShownFirst(&managed, pkgFamily),
			RepairPackage:     repairPackage,
			RepairAvailable:   repairAvailable,
			ConfigFiles:       configFiles,

			PackageVersion:         packageVersion,
			PackageVersionShort:    packageVersionShort,
			PackageVersionsDiffer:  packageVersionsDiffer,
			PackageVersions:        packageVersions,
			PackageVersionKept:     packageVersionKept,
			PackageVersionReadAt:   packageVersionReadAt,
			PackageVersionKeptLong: packageVersionKeptLong,
			PHPBinding:             phpBindingForResponse(isInstalled, o.PHPBinding),
			Waiting:                waitingForResponse(isInstalled != nil && *isInstalled, status, o.Waiting),
		})
	}
	return response
}

// handleManagedServices serves the catalogue joined with the cached
// observation. It never performs the expensive host-wide probe itself; the
// page conditionally refreshes a missing/stale cache through the scan endpoint.
// handleManagedServices kataloğu önbellekteki gözlemle birleştirerek sunar.
// Pahalı sistem geneli taramayı kendisi yapmaz; sayfa eksik/bayat önbelleği
// tarama uç noktası üzerinden koşullu olarak yeniler.
//
// With ?view=records it answers only the component records of that stored
// scan, for a page that needs one component or their number: the DNS proof
// and the mail server's name, which ask the Agent and took 5 to 11 seconds
// on a busy server (measured 24 December 2026), are neither read nor sent.
func (p *Panel) handleManagedServices(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	recordsOnly := r.URL.Query().Get("view") == managedServicesRecordsView
	profileAttempts, proofErr := p.latestMailProfileAttemptProofs(r.Context())
	if proofErr != nil {
		writeServerError(w, proofErr)
		return
	}

	// A fresh installation has no observation row yet, but its installable
	// catalogue is still known. Never render an empty Components page merely
	// because the first scan has not completed.
	host := p.managedServiceHostProfile()
	packageFamily := host.PackageFamily
	dnsIdentityReady := !recordsOnly && p.managedServicesDNSIdentityReady(r.Context())
	payload := managedServicesPayload{
		Services:         catalogViewForHost(nil, host),
		Profiles:         mailProfilesView(nil, false, packageFamily, mailProfileCatalogBlockedReason(mailProfileHostBlockedReason(), dnsIdentityReady), false, false, profileAttempts),
		DNSIdentityReady: dnsIdentityReady,
	}
	if !recordsOnly {
		payload.MailHostname = p.mailHostnameIdentity(r.Context())
		payload.MailDNSGuidance = p.mailProfileDNSGuidanceFor(r.Context(), dnsIdentityReady)
		payload.WebmailCleanup = p.webmailCleanupRecord(r.Context())
	}
	payload.Bundles = bundlesView(payload.Services, false, packageFamily, payload.Profiles, payload.Profiles)

	var data string
	var scannedAt string
	profilesVerified := false
	err := p.db.GetDB().QueryRowContext(r.Context(),
		`SELECT data, scanned_at FROM service_scan_cache WHERE id = 1`).Scan(&data, &scannedAt)
	if err == nil {
		snapshot, decodeErr := decodeScanCacheSnapshot(data)
		if decodeErr != nil {
			log.Printf("cached service state is unverified: %v", decodeErr)
			writeCodedError(w, http.StatusServiceUnavailable, errCodeServiceStateUnverified,
				serviceStateUnverifiedMessage, "/components")
			return
		}
		if t, terr := time.Parse(time.RFC3339, scannedAt); terr == nil {
			payload.ScannedAt = &t
			age := time.Since(t)
			profilesVerified = age >= 0 && age <= 5*time.Minute
		}
		// The catalogue is joined on at read time, so an upgraded panel tells
		// the truth about its own catalogue immediately — no rescan needed to
		// see a renamed service, a new one, or a corrected description.
		// Katalog okuma anında birleştirilir; böylece güncellenen panel kendi
		// kataloğu hakkında anında doğruyu söyler — adı değişen bir servisi,
		// yenisini ya da düzeltilmiş bir açıklamayı görmek için tarama gerekmez.
		payload.Services = catalogViewForHost(snapshot.Observations, host)
		payload.Profiles = withWebmailSending(mailProfilesView(
			payload.Services,
			profilesVerified,
			packageFamily,
			mailProfileCatalogBlockedReason(mailProfileHostBlockedReason(), dnsIdentityReady),
			snapshot.WebmailReady,
			snapshot.WebmailProven,
			profileAttempts,
		), snapshot.WebmailCannotSend)
		payload.Bundles = bundlesView(payload.Services, profilesVerified, packageFamily, payload.Profiles,
			withWebmailSending(mailProfilesView(payload.Services, profilesVerified, packageFamily, "", snapshot.WebmailReady, snapshot.WebmailProven, profileAttempts), snapshot.WebmailCannotSend))
	} else if !errors.Is(err, sql.ErrNoRows) {
		writeServerError(w, fmt.Errorf("read service scan cache: %w", err))
		return
	}

	// The profiles and bundles above also name the rows an answer keeps
	// (leaveOutWhatCannotBeInstalled), so both views carry the same rows.
	p.componentsAnswer(r.Context(), &payload, host)
	payload.stampScanAge(time.Now())
	if recordsOnly {
		json.NewEncoder(w).Encode(managedServiceRecords{
			ScannedAt: payload.ScannedAt, ScanAgeSeconds: payload.ScanAgeSeconds, Services: payload.Services,
		})
		return
	}
	json.NewEncoder(w).Encode(payload)
}

// managedServicesRecordsView is GET /api/v1/managed-services?view=records.
const managedServicesRecordsView = "records"

// managedServiceRecords is that view's answer. It says nothing about DNS,
// the mail profiles or the bundles, instead of saying "not ready".
type managedServiceRecords struct {
	ScannedAt      *time.Time               `json:"scanned_at"`
	ScanAgeSeconds *float64                 `json:"scan_age_seconds"`
	Services       []ManagedServiceResponse `json:"services"`
}

// packageFamily returns the host's package-manager family, asked from the
// agent once and kept. This is one bounded identity/readiness preflight, not a
// service-state inventory; caching prevents repeating its executable and
// systemd verification on every GET. A failed call returns an empty family without
// memoising it. Callers then fail closed for package-backed services instead
// of presenting apt operations on an unknown host.
// packageFamily, makinenin paket-yöneticisi ailesini döndürür; agent'a bir kez
// sorulup saklanır. Bu, servis durumu envanteri değil; sınırlı bir kimlik ve
// hazır-oluş ön kontrolüdür. Önbellek, executable ve systemd doğrulamasının her
// GET'te tekrarlanmasını önler. Başarısız çağrı, belleğe yazmadan boş aile
// döndürür. Böylece bilinmeyen bir makinede apt işlemleri sunulmaz ve anlık
// düşmüş bir agent yanlış yanıtı süreç boyunca dondurmaz.
func (p *Panel) packageFamily() string {
	p.pkgFamilyMu.Lock()
	defer p.pkgFamilyMu.Unlock()
	if p.pkgFamilyVal != "" {
		return p.pkgFamilyVal
	}
	var fam string
	if err := p.callAgent("Agent.PkgFamily", &transport.Empty{}, &fam); err == nil && fam != "" {
		p.pkgFamilyVal = fam
		return fam
	}
	return ""
}

// handleManagedServicesScan runs a fresh scan on user request, caches it and
// returns the same payload shape as the GET.
// handleManagedServicesScan, kullanıcı isteğiyle taze bir tarama koşar,
// önbelleğe alır ve GET ile aynı yükü döndürür.
func (p *Panel) handleManagedServicesScan(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	maxAge, conditional, err := managedServiceScanMaxAge(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Serialize page-triggered and manual scans before taking the wider
	// mutation lease. A second tab waits for the first scan, observes its new
	// timestamp and returns that cache instead of probing the host again.
	p.serviceScanMu.Lock()
	defer p.serviceScanMu.Unlock()
	if conditional {
		cached, fresh, err := p.managedServicesCacheWithin(r.Context(), maxAge)
		if err != nil {
			writeServerError(w, err)
			return
		}
		if fresh {
			p.componentsAnswer(r.Context(), &cached, cached.rowsHost)
			cached.stampScanAge(time.Now())
			json.NewEncoder(w).Encode(cached)
			return
		}
	}

	// The scan only reads, so it no longer holds the mutation lease while it
	// reads (alpha.125): a start, stop or install pressed during a scan is
	// not refused because of it. A change that already holds the host still
	// refuses the scan (D-032 rule 4). The lease's generation is noted here;
	// the reading is stored only if no change began or ended while it was
	// taken, so a reading that raced a change never replaces the record that
	// change writes.
	// Tarama yalnız okur; okurken değişiklik kirasını tutmaz. Okuma sırasında
	// bir değişiklik başlayıp bittiyse okuma saklanmaz.
	generation, held := p.serviceMutationMu.Generation()
	if held {
		writeServiceOperationBusy(w)
		return
	}
	if active, err := p.serverSetupExecutionMutating(r.Context()); err != nil {
		writeServerError(w, err)
		return
	} else if active {
		writeCodedError(w, http.StatusConflict, "server_setup_busy", "Server setup is in progress. Follow its current operation.", "/setup")
		return
	}

	// The installed package versions: a read-only query that takes no lock
	// (alpha.97 review).
	// Sürümler: kilit almayan salt-okur sorgu.
	packageVersions := p.packageVersionsForScan(r.Context())
	observed, err := p.observeManagedServices(r.Context(), packageVersions)
	if err != nil {
		// An Agent that cannot be reached is named by writeServerError
		// (AGENT_UNREACHABLE); every other failure keeps the generic answer.
		writeServerError(w, err)
		return
	}

	// Storing is the one moment the scan takes the lease, with every check a
	// change makes (beginServiceMutation), for as long as one write lasts.
	// Saklama, kirayı yalnız tek yazım süresince alır.
	release, busy := p.beginServiceMutation(w, r)
	if busy {
		return
	}
	if !p.serviceMutationMu.UnchangedSince(generation) {
		release()
		writeServiceOperationBusy(w)
		return
	}
	services, err := p.persistManagedServiceObservations(r.Context(), observed)
	release()
	if err != nil {
		// An Agent that cannot be reached is named by writeServerError
		// (AGENT_UNREACHABLE); every other failure keeps the generic answer.
		// Ulaşılamayan Agent'ı writeServerError adıyla söyler; diğer her hata
		// genel yanıtında kalır.
		writeServerError(w, err)
		return
	}
	webmail, err := p.cachedWebmailSnapshot(r.Context())
	if err != nil {
		writeServerError(w, err)
		return
	}
	webmailReady, webmailProven := webmail.WebmailReady, webmail.WebmailProven
	profileAttempts, err := p.latestMailProfileAttemptProofs(r.Context())
	if err != nil {
		writeServerError(w, err)
		return
	}

	now := time.Now().UTC()
	dnsIdentityReady := p.managedServicesDNSIdentityReady(r.Context())
	payload := managedServicesPayload{
		ScannedAt:        &now,
		Services:         services,
		Profiles:         withWebmailSending(mailProfilesView(services, true, p.packageFamily(), mailProfileCatalogBlockedReason(mailProfileHostBlockedReason(), dnsIdentityReady), webmailReady, webmailProven, profileAttempts), webmail.WebmailCannotSend),
		DNSIdentityReady: dnsIdentityReady,
		MailHostname:     p.mailHostnameIdentity(r.Context()),
		MailDNSGuidance:  p.mailProfileDNSGuidanceFor(r.Context(), dnsIdentityReady),
		WebmailCleanup:   p.webmailCleanupRecord(r.Context()),
	}
	payload.Bundles = bundlesView(payload.Services, true, p.packageFamily(), payload.Profiles,
		withWebmailSending(mailProfilesView(services, true, p.packageFamily(), "", webmailReady, webmailProven, profileAttempts), webmail.WebmailCannotSend))
	p.componentsAnswer(r.Context(), &payload, observed.host)
	payload.stampScanAge(time.Now())
	json.NewEncoder(w).Encode(payload)
}

// serviceStateUnverifiedMessage is the refusal of a stored component record
// that cannot be verified. Under D-032 it says what the panel does, not what
// the owner should press: the Dashboard, the Components page and a
// component's own page answer this code with their own conditional check,
// which writes a new record (2026-10-15). The web says it from the code
// (err.SERVICE_STATE_UNVERIFIED).
// serviceStateUnverifiedMessage, doğrulanamayan kayıtlı bileşen kaydının
// retidir; sahibin neye basacağını değil panelin ne yaptığını söyler.
const serviceStateUnverifiedMessage = "the stored component record could not be verified, so it is not shown and nothing was changed; " +
	"CelikPanel checks the components again by itself while the Dashboard, the Components page or a component's page is open"

// managedServiceScanMaxAge distinguishes automatic conditional refreshes from
// an operator's explicit Rescan. Manual requests omit the parameter and always
// probe the host.
func managedServiceScanMaxAge(r *http.Request) (time.Duration, bool, error) {
	raw := r.URL.Query().Get("max_age_seconds")
	if raw == "" {
		return 0, false, nil
	}
	seconds, err := strconv.Atoi(raw)
	if err != nil || seconds < 1 || seconds > 86400 {
		return 0, false, fmt.Errorf("max_age_seconds must be between 1 and 86400")
	}
	return time.Duration(seconds) * time.Second, true, nil
}

func (p *Panel) managedServicesCacheWithin(ctx context.Context, maxAge time.Duration) (managedServicesPayload, bool, error) {
	var data string
	var scannedAt string
	err := p.db.GetDB().QueryRowContext(ctx,
		`SELECT data, scanned_at FROM service_scan_cache WHERE id = 1`).Scan(&data, &scannedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return managedServicesPayload{}, false, nil
	}
	if err != nil {
		return managedServicesPayload{}, false, err
	}

	scanned, err := time.Parse(time.RFC3339, scannedAt)
	if err != nil {
		return managedServicesPayload{}, false, nil
	}
	age := time.Since(scanned)
	if age < 0 {
		// A future cache timestamp cannot prove freshness. Treat it exactly like
		// a missing/stale observation and force the conditional caller to rescan.
		return managedServicesPayload{}, false, nil
	}
	if age > maxAge {
		return managedServicesPayload{}, false, nil
	}

	snapshot, err := decodeScanCacheSnapshot(data)
	if err != nil {
		return managedServicesPayload{}, false, nil
	}
	host := p.managedServiceHostProfile()
	packageFamily := host.PackageFamily
	services := catalogViewForHost(snapshot.Observations, host)
	dnsIdentityReady := p.managedServicesDNSIdentityReady(ctx)
	profileAttempts, err := p.latestMailProfileAttemptProofs(ctx)
	if err != nil {
		return managedServicesPayload{}, false, err
	}
	profiles := withWebmailSending(mailProfilesView(services, true, packageFamily, mailProfileCatalogBlockedReason(mailProfileHostBlockedReason(), dnsIdentityReady), snapshot.WebmailReady, snapshot.WebmailProven, profileAttempts), snapshot.WebmailCannotSend)
	return managedServicesPayload{
		ScannedAt: &scanned,
		rowsHost:  host,
		Services:  services,
		Profiles:  profiles,
		Bundles: bundlesView(services, true, packageFamily, profiles,
			withWebmailSending(mailProfilesView(services, true, packageFamily, "", snapshot.WebmailReady, snapshot.WebmailProven, profileAttempts), snapshot.WebmailCannotSend)),
		DNSIdentityReady: dnsIdentityReady,
		MailHostname:     p.mailHostnameIdentity(ctx),
		MailDNSGuidance:  p.mailProfileDNSGuidanceFor(ctx, dnsIdentityReady),
		WebmailCleanup:   p.webmailCleanupRecord(ctx),
	}, true, nil
}

// scanManagedServices asks the agent for the real system state, folds it
// into the curated catalogue and persists the result.
// scanManagedServices, agent'tan gerçek sistem durumunu ister, seçili
// kataloğa işler ve sonucu kalıcılaştırır.
func (p *Panel) scanManagedServices(ctx context.Context) ([]ManagedServiceResponse, error) {
	return p.scanManagedServicesWithVersions(ctx, nil)
}

// scanManagedServicesWithVersions is the scan with the installed package
// versions already read (nil: read them here). The page's own scan reads them
// before it takes the Panel's mutation lease (handleManagedServicesScan): the
// read is read-only and takes no lock, so it does not need to hold the lease
// while the package database answers (up to 10 s). Every other caller is the
// fresh scan at the end of an operation that already holds the lease; it
// reads them here, inside that operation, because the operation's own lease
// is what makes its scan the state after its change.
// Sürümler sayfanın kendi taramasında değişiklik kirasından önce okunur;
// işlemlerin sonundaki taze tarama onları kendi kirası içinde okur.
func (p *Panel) scanManagedServicesWithVersions(ctx context.Context, packageVersions map[string]observedPackageVersions) ([]ManagedServiceResponse, error) {
	observed, err := p.observeManagedServices(ctx, packageVersions)
	if err != nil {
		return nil, err
	}
	return p.persistManagedServiceObservations(ctx, observed)
}

// managedServiceObservation is one scan's reading of the host, before it is
// stored.
type managedServiceObservation struct {
	host         core.ManagedServiceHostProfile
	observations []serviceObservation
	webmailReady bool
	// webmailCannotSend (alpha.145): webmail's configuration cannot send.
	webmailCannotSend bool
}

// observeManagedServices reads the host and nothing else: no record is
// written. The page's own scan stores its reading only when no change began
// while it read (handleManagedServicesScan).
// Yalnız makineyi okur, kayıt yazmaz.
func (p *Panel) observeManagedServices(ctx context.Context, packageVersions map[string]observedPackageVersions) (managedServiceObservation, error) {
	var allServices []core.Service
	if err := p.callAgentContext(ctx, "Agent.GetServices", &transport.Empty{}, &allServices); err != nil {
		return managedServiceObservation{}, err
	}
	host := p.managedServiceHostProfile()
	pkgFamily := host.PackageFamily

	// Which catalogue packages are present (installed but maybe not running).
	// Hangi katalog paketleri var (kurulu ama belki çalışmıyor).
	var installedIDs []string
	if err := p.callAgentContext(ctx, "Agent.InstalledServiceIDs", &transport.Empty{}, &installedIDs); err != nil {
		return managedServiceObservation{}, fmt.Errorf("probe installed service ids: %w", err)
	}
	installedSet := map[string]bool{}
	for _, id := range installedIDs {
		installedSet[id] = true
	}
	if packageVersions == nil {
		packageVersions = p.packageVersionsForScan(ctx)
	}
	// This loop observes the host and nothing else. What the catalogue says
	// about each service is added later, on every read, by catalogView.
	// Bu döngü yalnız makineyi gözler, başka bir şey değil. Kataloğun her
	// servis hakkında söyledikleri sonradan, her okumada, catalogView tarafından
	// eklenir.
	observations := make([]serviceObservation, 0, len(core.ManagedServices))
	for _, managed := range core.ManagedServices {
		configFiles := []core.ConfigFile{}
		isInstalled := false
		status := "inactive"
		anyRunning := false
		var installedRepoPackages []string
		if pkgFamily == "apt" && managed.Repo != nil && managed.Repo.PackagePattern != "" {
			var packageResult installedRepoPackagesResp
			request := installedRepoPackagesReq{ServiceID: managed.ID}
			if err := p.callAgentContext(ctx, "Agent.InstalledRepoPackages", &request, &packageResult); err != nil {
				return managedServiceObservation{}, fmt.Errorf("probe installed repository packages for %s: %w", managed.ID, err)
			}
			if packageResult.Error != "" {
				return managedServiceObservation{}, fmt.Errorf("probe installed repository packages for %s: %s", managed.ID, packageResult.Error)
			}
			installedRepoPackages = append([]string(nil), packageResult.Packages...)
		}

		// A versioned runtime matches by pattern as well as by name, so a PHP
		// version this catalogue has never heard of is still observed. Without
		// it, installing php8.5-fpm from Sury produced a unit that is running
		// and serving sites while the panel reported PHP as not installed.
		// Sürümlü bir runtime, ad kadar desenle de eşleşir; böylece bu kataloğun
		// hiç duymadığı bir PHP sürümü yine de gözlenir. Bu olmadan Sury'den
		// kurulan php8.5-fpm, çalışan ve site sunan bir unit üretirken panel
		// PHP'yi kurulu değil diye bildiriyordu.
		managed := managed // loop-var capture for the pointer below
		primaryUnit := ""
		for _, svc := range allServices {
			// core.UnitBelongsTo is the single owner of unit→service matching,
			// shared with the agent scanner (scan_match.go) — one rule, so the
			// scan and the fold can never disagree about who owns a unit.
			// core.UnitBelongsTo, unit→servis eşleştirmesinin tek sahibidir,
			// agent tarayıcısıyla paylaşılır (scan_match.go) — tek kural;
			// böylece tarama ile birleştirme bir unit'in sahibi konusunda
			// asla çelişemez.
			if !core.UnitBelongsTo(svc.Name, &managed) {
				continue
			}
			isInstalled = true
			// Remember the unit that answered, so the row's start/stop targets
			// a unit that exists. A running one wins over a dead one: with
			// bind9.service (alias) and named.service both present, the row
			// must act on whichever systemd actually loaded.
			// Cevap veren unit'i hatırla ki satırın başlat/durduru var olan bir
			// unit'i hedeflesin. Çalışan olan ölüye üstün gelir: bind9.service
			// (takma ad) ve named.service birlikteyken satır, systemd'nin
			// gerçekten yüklediği hangisiyse ona etki etmeli.
			unitReady := managedServiceUnitReady(managed.ID, pkgFamily, svc.Name, svc.Status)
			if primaryUnit == "" || unitReady {
				primaryUnit = svc.Name
			}

			if len(svc.ConfigFiles) > 0 {
				configFiles = append(configFiles, svc.ConfigFiles...)
			}

			// "active (running)" for daemons; oneshot units like
			// wg-quick@wg0 report "active (exited)" — both are up.
			// Daemon'larda "active (running)"; wg-quick@wg0 gibi oneshot
			// unit'ler "active (exited)" bildirir — ikisi de ayaktadır.
			if unitReady {
				anyRunning = true
			}
		}

		if anyRunning {
			status = "active (running)"
		} else if isInstalled {
			status = "inactive (dead)"
		}

		// A present package counts as installed even if no unit is running
		// yet (WireGuard before its first config, a stopped service…).
		// Paket varsa, henüz çalışan unit olmasa da kurulu sayılır.
		if !isInstalled && installedSet[managed.ID] {
			isInstalled = true
			status = "inactive (dead)"
		}

		// A tool has no daemon of ours, so "inactive (dead)" is a lie for it:
		// phpMyAdmin and Roundcube are PHP apps, not stopped services. The UI
		// already masked this via kind, but the API status must be honest too
		// — a status of "installed" is the whole truth (D-010/B3b).
		// Bir tool'un bize ait daemon'ı yoktur; "inactive (dead)" onun için
		// yalandır: phpMyAdmin ve Roundcube PHP uygulamalarıdır, durmuş servis
		// değil. UI bunu zaten kind'le maskeliyordu ama API durumu da dürüst
		// olmalı — "installed" tam gerçektir (D-010/B3b).
		if isInstalled && managed.Kind == core.KindTool {
			status = "installed"
		}

		// Runtimes are the per-copy exception: their truth is the instance
		// list, not unit-name parsing (B3b — extractVersion is gone). A
		// managed instance means installed even when nothing unit-based
		// noticed (a Node tree has no unit and no package, so both probes
		// above are blind to it).
		// Runtime'lar kopya-başına istisnadır: gerçekleri unit adı ayrıştırma
		// değil instance listesidir (B3b — extractVersion gitti). Yönetilen
		// bir kopya, unit tabanlı hiçbir şey fark etmese bile kurulu demektir
		// (Node ağacının unit'i de paketi de yok; yukarıdaki iki yoklama da
		// onu göremez).
		var instances []core.ServiceInstance
		if managed.Kind == core.KindRuntime {
			var ir transport.ServiceInstancesResponse
			req := transport.ServiceInstancesRequest{ID: managed.ID}
			if err := p.callAgentContext(ctx, "Agent.ListServiceInstances", &req, &ir); err != nil {
				return managedServiceObservation{}, fmt.Errorf("probe service instances for %s: %w", managed.ID, err)
			}
			if ir.Error != "" {
				return managedServiceObservation{}, fmt.Errorf("probe service instances for %s: %s", managed.ID, ir.Error)
			}
			instances = ir.Instances

			anyManaged, anyUnit, anyUnitActive := false, false, false
			for _, in := range instances {
				if in.Managed {
					anyManaged = true
				}
				if in.Unit != "" {
					anyUnit = true
					if strings.HasPrefix(strings.ToLower(in.Status), "active") {
						anyUnitActive = true
					}
				}
			}
			if anyManaged {
				isInstalled = true
			}
			// Per-unit status beats the aggregate guess; and an installed
			// runtime with NO unit at all (node) is "installed" — there is
			// no daemon to be alive or dead, so running/stopped would be the
			// same false alarm D-010 removed for tools.
			// Unit başına durum, toplu tahmini yener; hiç unit'i olmayan
			// kurulu runtime (node) ise "installed"dır — yaşayacak ya da
			// ölecek daemon yok; çalışıyor/durdu demek, D-010'un tool'lar
			// için kaldırdığı yanlış alarmın aynısı olurdu.
			if isInstalled {
				switch {
				case anyUnitActive:
					status = "active (running)"
				case anyUnit:
					status = "inactive (dead)"
				default:
					status = "installed"
				}
			}
		}

		observation := serviceObservation{
			ID:                    managed.ID,
			IsInstalled:           isInstalled,
			Status:                status,
			Unit:                  primaryUnit,
			Instances:             instances,
			ConfigFiles:           uniqueConfigFiles(configFiles),
			InstalledRepoPackages: installedRepoPackages,
		}
		if managed.ID == "clamav" && isInstalled && !anyRunning {
			observation.Waiting = p.clamAVWaitingForSignatures(ctx)
		}
		if read, ok := packageVersions[managed.ID]; ok && isInstalled {
			observation.PackageVersions = read.Packages
			observation.PackageVersionsReadAt = read.ReadAt
			observation.PackageVersionsKept = read.Kept
			observation.PackageVersionsKeptLong = read.KeptLong
		}
		observations = append(observations, observation)
	}

	// Which PHP each installed PHP tool runs on, and whether that PHP is
	// there (alpha.104). A failed read leaves the bindings unknown.
	if bindings, err := p.readPHPToolBindings(ctx); err == nil {
		attachPHPToolBindings(observations, bindings)
	} else {
		log.Printf("scan: PHP tool bindings could not be read: %v", err)
	}

	webmailReady, webmailCannotSend := false, false
	if installedSet["roundcube"] {
		webmailReady = p.webmailAvailable(ctx)
		webmailCannotSend = p.webmailCannotSend(ctx)
	}
	return managedServiceObservation{host: host, observations: observations, webmailReady: webmailReady, webmailCannotSend: webmailCannotSend}, nil
}

// webmailCannotSend (alpha.145) asks the Agent, read only, whether webmail's
// own configuration still hands mail to the submission service without
// encryption. An Agent that does not answer says nothing (not "cannot send").
func (p *Panel) webmailCannotSend(ctx context.Context) bool {
	var resp transport.WebmailAddressFormsResponse
	if err := p.callAgentContext(ctx, "Agent.WebmailAddressFormsV1", &transport.WebmailAddressFormsRequest{}, &resp); err != nil {
		return false
	}
	return resp.Sending == "cannot_send"
}

// persistManagedServiceObservations stores one reading as the component
// record and returns its catalogue view.
// Bir okumayı bileşen kaydı olarak saklar.
func (p *Panel) persistManagedServiceObservations(ctx context.Context, observed managedServiceObservation) ([]ManagedServiceResponse, error) {
	observations, webmailReady, host := observed.observations, observed.webmailReady, observed.host
	data, err := json.Marshal(scanCacheDoc{
		Observations:      observations,
		WebmailReady:      &webmailReady,
		WebmailCannotSend: observed.webmailCannotSend,
	})
	if err != nil {
		return nil, err
	}
	_, err = p.db.GetDB().ExecContext(ctx, `
		INSERT INTO service_scan_cache (id, data, scanned_at) VALUES (1, ?, ?)
		ON CONFLICT(id) DO UPDATE SET data = excluded.data, scanned_at = excluded.scanned_at`,
		string(data), time.Now().UTC().Format(time.RFC3339))
	if err != nil {
		return nil, err
	}
	return catalogViewForHost(observations, host), nil
}

func (p *Panel) cachedWebmailReadinessProof(ctx context.Context) (bool, bool, error) {
	snapshot, err := p.cachedWebmailSnapshot(ctx)
	if err != nil {
		return false, false, err
	}
	return snapshot.WebmailReady, snapshot.WebmailProven, nil
}

func (p *Panel) cachedWebmailSnapshot(ctx context.Context) (decodedScanCache, error) {
	var data string
	if err := p.db.GetDB().QueryRowContext(
		ctx,
		`SELECT data FROM service_scan_cache WHERE id = 1`,
	).Scan(&data); err != nil {
		return decodedScanCache{}, fmt.Errorf("read cached webmail readiness proof: %w", err)
	}
	return decodeScanCacheSnapshot(data)
}

// managedServiceUnitReady decides whether one active unit proves that the
// catalogue service is actually ready. Debian and Ubuntu package PostgreSQL
// with an aggregate postgresql.service wrapper plus real per-cluster units
// named postgresql@<major>-<cluster>. The wrapper can remain active (exited)
// while every database cluster is down, so on apt hosts only an active cluster
// unit is proof. Arch and other non-cluster layouts use postgresql.service as
// the real daemon and keep the normal rule.
//
// managedServiceUnitReady, etkin bir unit'in katalog servisini gerçekten hazır
// kanıtlayıp kanıtlamadığına karar verir. Debian ve Ubuntu, PostgreSQL'i toplu
// postgresql.service sarmalayıcısı ve gerçek postgresql@<major>-<cluster>
// unit'leriyle paketler. Tüm veritabanı kümeleri durmuşken sarmalayıcı etkin
// (exited) kalabildiği için apt makinelerde yalnız etkin küme unit'i kanıttır.
// Arch ve diğer kümesiz düzenlerde postgresql.service gerçek daemon'dır ve
// olağan kural geçerlidir.
func managedServiceUnitReady(serviceID, pkgFamily, unit, status string) bool {
	if !strings.HasPrefix(strings.ToLower(status), "active") {
		return false
	}
	if serviceID == "postgresql" && pkgFamily == "apt" {
		return strings.HasPrefix(unit, "postgresql@")
	}
	return true
}

// contains checks if a string slice contains a value
func contains(slice []string, val string) bool {
	for _, item := range slice {
		if item == val {
			return true
		}
	}
	return false
}

// portStrings renders catalogue ports as "443/tcp", matching the wording of
// the firewall strip so the two read as the same fact.
// portStrings, katalog portlarını "443/tcp" olarak çizer; güvenlik duvarı
// şeridiyle aynı dili kullanır ki ikisi aynı gerçek olarak okunsun.
func portStrings(ports []core.FirewallPort) []string {
	if len(ports) == 0 {
		return nil
	}
	out := make([]string, 0, len(ports))
	for _, p := range ports {
		out = append(out, fmt.Sprintf("%d/%s", p.Port, p.Proto))
	}
	return out
}

// configFileResolve resolves a listed path to the file it names. Swapped by
// tests.
// configFileResolve, listelenen bir yolu adlandırdığı dosyaya çözer.
var configFileResolve = filepath.EvalSymlinks

// uniqueConfigFiles lists each configuration file of a component once
// (10 Oct 2026). A component can have more than one unit, and each unit's scan
// returns the component's files: on Debian and Ubuntu PostgreSQL is
// `postgresql.service` (a wrapper) and `postgresql@<version>-<cluster>.service`,
// so postgresql.conf and pg_hba.conf were each listed twice. Files are compared
// by the path they resolve to, so two names for one file are one entry; the
// name that is the file itself is kept, in the place of the first, because a
// path through a symbolic link is one the Agent refuses to write. A path that
// cannot be resolved is compared as it is written.
//
// uniqueConfigFiles, bir bileşenin her yapılandırma dosyasını bir kez listeler.
// Bir bileşenin birden çok birimi olabilir ve her birimin taraması bileşenin
// dosyalarını döndürür; Debian ve Ubuntu'da PostgreSQL dosyaları bu yüzden iki
// kez listeleniyordu. Dosyalar çözüldükleri yola göre karşılaştırılır.
func uniqueConfigFiles(files []core.ConfigFile) []core.ConfigFile {
	if len(files) < 2 {
		return files
	}
	at := map[string]int{}
	unique := make([]core.ConfigFile, 0, len(files))
	for _, file := range files {
		written := filepath.Clean(file.Path)
		resolved := written
		if target, err := configFileResolve(written); err == nil {
			resolved = filepath.Clean(target)
		}
		if index, seen := at[resolved]; seen {
			if filepath.Clean(unique[index].Path) != resolved && written == resolved {
				unique[index] = file
			}
			continue
		}
		at[resolved] = len(unique)
		unique = append(unique, file)
	}
	return unique
}
