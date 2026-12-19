package core

import (
	"slices"
	"strings"
)

// FirewallPort is one inbound port a service needs open, with its protocol.
// FirewallPort, bir servisin açık olmasını istediği bir gelen port ve protokolü.
type FirewallPort struct {
	Port  int    // e.g. 443
	Proto string // "tcp" or "udp"
}

// DBToolsBrowserPort is the panel's door for the database web tools
// (internal/panellisten DBToolsPort; a test in cmd/panel keeps them equal).
const DBToolsBrowserPort = 1924

// ManagedRepo is an official upstream package repository a service can offer as
// an alternative to the distro's. A distro freezes one major version of a
// database/runtime per release (Debian bookworm ships exactly one PostgreSQL);
// the vendor's own repo carries every current major at once, so the operator
// picks the version they need instead of whatever the OS happened to ship.
//
// Enabling a repo is opt-in, curated and reversible — the same attack-surface
// discipline as installing a service. Only repos declared here (vendor-official,
// pinned to a signing key) can ever be enabled; the UI can never point the agent
// at an arbitrary URL. The key is pinned per-repo with apt's signed-by= (no
// global apt-key trust), and DisableRepo removes the source + key cleanly.
//
// ManagedRepo, bir servisin dağıtımınkine alternatif olarak sunabileceği resmi
// yukarı-akış paket deposudur. Dağıtım her sürümde bir veritabanı/çalışma
// zamanının tek major'unu dondurur (Debian bookworm tek bir PostgreSQL taşır);
// vendor'ın kendi deposu tüm güncel major'ları aynı anda taşır, böylece operatör
// OS'un getirdiğiyle yetinmek yerine ihtiyacı olan sürümü seçer.
//
// Depo açmak opt-in, seçilmiş ve geri alınabilirdir — servis kurmakla aynı
// saldırı-yüzeyi disiplini. Yalnız burada tanımlı depolar (vendor-resmi, imza
// anahtarına sabitli) açılabilir; UI agent'ı asla keyfi bir URL'ye
// yönlendiremez. Anahtar depo başına apt signed-by= ile sabitlenir (küresel
// apt-key güveni yok) ve DisableRepo kaynağı + anahtarı temizce kaldırır.
type ManagedRepo struct {
	ID          string // stable id used in filenames, e.g. "pgdg" ([a-z0-9-]+)
	Name        string // "PostgreSQL Global Development Group (PGDG)"
	Description string // one line, shown in the install dialog
	// KeyURL is the vendor's ASCII-armoured signing key (https). The agent
	// fetches it and pins the source to it with signed-by= — the armoured file
	// is used directly (apt ≥ 1.4), so no gpg dependency is pulled in, which
	// keeps the minimal-install promise.
	// KeyURL, vendor'ın ASCII-zırhlı imza anahtarıdır (https). Agent onu indirir
	// ve kaynağı signed-by= ile ona sabitler — zırhlı dosya doğrudan kullanılır
	// (apt ≥ 1.4), böylece gpg bağımlılığı çekilmez; minimal kurulum sözü korunur.
	KeyURL string
	// KeyFingerprint is the uppercase hexadecimal fingerprint of the one
	// primary OpenPGP key this repository is allowed to trust. A valid but
	// different key fetched from the same URL must still be rejected.
	//
	// KeyFingerprint, bu deponun guvenmesine izin verilen tek primary OpenPGP
	// anahtarinin buyuk harfli hexadecimal fingerprint'idir. Ayni URL'den gelen
	// gecerli fakat farkli bir anahtar yine de reddedilmelidir.
	KeyFingerprint string
	// SourceTemplate is the apt source line with a {codename} placeholder the
	// agent fills from /etc/os-release (bookworm, noble…). The agent inserts the
	// signed-by= option automatically.
	// SourceTemplate, agent'ın /etc/os-release'ten doldurduğu {codename} yer
	// tutuculu apt kaynak satırıdır. signed-by= seçeneğini agent otomatik ekler.
	SourceTemplate string
	// SourceTemplates optionally selects an exact source template by the
	// trusted ID from /etc/os-release. It is used when one package-manager
	// family has distro-specific repository roots (Netdata has separate
	// Debian and Ubuntu trees). A non-empty map is a strict allowlist: an
	// unknown derivative never falls through to another distro's packages.
	// SourceTemplates, tek paket-yöneticisi ailesinin dağıtıma özgü depo
	// kökleri olduğunda /etc/os-release içindeki güvenilir ID ile tam kaynak
	// şablonunu seçer. Boş olmayan harita katı izin listesidir: bilinmeyen bir
	// türev asla başka dağıtımın paketlerine sessizce düşmez.
	SourceTemplates map[string]string
	// PackagePattern is a regexp matching the versioned packages this repo
	// provides. The repo — not this catalog — is the source of truth for which
	// versions exist today, so the agent discovers them by matching this against
	// apt-cache. It also bounds what a version-pick install may install: the
	// agent refuses any package that does not match, so the UI can never install
	// an arbitrary name. e.g. `^postgresql-[0-9]+$`.
	// PackagePattern, bu deponun sağladığı sürümlü paketleri eşleyen bir
	// regexp'tir. Hangi sürümlerin bugün var olduğunun kaynağı bu katalog değil
	// depodur; agent bunu apt-cache ile eşleyerek keşfeder. Ayrıca sürüm-seçmeli
	// kurulumun neyi kurabileceğini sınırlar: agent eşleşmeyen paketi reddeder,
	// böylece UI asla keyfi ad kuramaz.
	//
	// If the pattern has a capture group, group 1 is the version prefix that
	// VersionCompanions is templated from — e.g. `^(php[0-9]+\.[0-9]+)-fpm$`
	// captures "php8.3" out of "php8.3-fpm".
	// Desende bir yakalama grubu varsa, 1. grup VersionCompanions'ın
	// şablonlandığı sürüm önekidir — örn. `^(php[0-9]+\.[0-9]+)-fpm$`,
	// "php8.3-fpm" içinden "php8.3"ü yakalar.
	PackagePattern string
	// VersionCompanions are installed alongside a picked version, with {v}
	// replaced by the captured prefix. Without them a version pick installs the
	// bare runtime: `php8.3-fpm` alone has no mysqli, mbstring, curl, xml, gd or
	// zip, so neither WordPress nor Laravel survives its first request — the
	// panel would report a successful install of something that cannot serve a
	// site. The distro's `php-fpm` meta-package hides this by depending on a
	// default set; picking an exact version from a vendor repo does not.
	//
	// Companions are best-effort by design: they are filtered to what apt
	// actually offers for that version and anything missing is REPORTED, never
	// skipped silently. A single absent package must not fail the install —
	// Sury ships no `php8.5-opcache`, so a strict install would refuse PHP 8.5
	// entirely over one optional extension.
	//
	// VersionCompanions, seçilen sürümün yanında kurulur; {v} yakalanan önekle
	// değiştirilir. Onlarsız bir sürüm seçimi çıplak runtime kurar: tek başına
	// `php8.3-fpm`in mysqli, mbstring, curl, xml, gd ve zip'i yoktur, yani ne
	// WordPress ne Laravel ilk isteği geçer — panel, site sunamayacak bir şeyin
	// kurulumunu başarılı bildirirdi. Dağıtımın `php-fpm` meta paketi bunu
	// varsayılan bir sete bağımlı olarak gizler; vendor deposundan tam sürüm
	// seçmek gizlemez.
	//
	// Companion'lar tasarım gereği en-iyi-çabadır: apt'ın o sürüm için gerçekten
	// sunduklarına süzülür ve eksik olan RAPORLANIR, asla sessizce atlanmaz.
	// Tek bir eksik paket kurulumu düşürmemeli — Sury `php8.5-opcache`
	// yayınlamıyor; katı bir kurulum, tek bir isteğe bağlı uzantı yüzünden
	// PHP 8.5'i tümüyle reddederdi.
	VersionCompanions []string
	// Required marks a repository WITHOUT which the package does not exist on
	// this package family at all. Sury and PGDG are optional — the distro ships
	// a PHP and a PostgreSQL, the repo only widens the choice. Netdata is the
	// opposite: Debian/Ubuntu package it nowhere, so pressing Install without
	// the repo fails inside apt with "no installation candidate" — a late,
	// unexplained failure of exactly the kind this project keeps deleting.
	// The UI reads this to present the repo as a required step instead of an
	// optional upgrade.
	// Required, BU paket ailesinde onsuz paketin hiç var olmadığı bir depoyu
	// işaretler. Sury ve PGDG isteğe bağlıdır — dağıtım bir PHP ve bir
	// PostgreSQL getirir, depo yalnız seçeneği genişletir. Netdata bunun tersi:
	// Debian/Ubuntu onu hiçbir yerde paketlemez, dolayısıyla depo olmadan Kur'a
	// basmak apt içinde "kurulum adayı yok" ile düşer — bu projenin sürekli
	// sildiği türden geç ve açıklamasız bir arıza. Arayüz bunu okuyup depoyu
	// isteğe bağlı bir yükseltme değil, zorunlu bir adım olarak sunar.
	Required bool
	// MovingPackagePattern matches the distribution's "default version"
	// packages of this component (php-fpm, php-mysql, postgresql): they
	// follow whichever version is the default, so with a vendor repository
	// enabled a plain upgrade could move them to another version. Installed
	// ones are reported on the repository card with the exact package each
	// brings today (alpha.107, D-038 §1/§7); never removed by the panel.
	// MovingPackagePattern: bileşenin "varsayılan sürüm" paketleri; kartta
	// bildirilir, panel kaldırmaz.
	MovingPackagePattern string
	// SharedPackages are the vendor's own shared packages that a version
	// only the vendor ships needs from it (Sury's php-common, PGDG's
	// libpq5). Under the confinement apt would keep the distribution's, so
	// the install of a vendor-only version names them exactly (alpha.107).
	// SharedPackages: üreticiye özgü bir sürümün üreticiden istediği ortak
	// paketler; kurulum bunları adıyla ister.
	SharedPackages []string
	// SharedWhenNeeded (alpha.121, Boston): the vendor's shared packages a
	// vendor-only version takes from the vendor only when the version apt
	// would otherwise keep (the installed one, or the distribution's) does
	// not satisfy the version's dependency: PGDG's postgresql-18 needs
	// postgresql-common (>= 275~), which Debian 13 ships and Ubuntu 24.04
	// does not. Named exactly and confirmed like SharedPackages; never
	// otherwise, so a distribution that satisfies the dependency keeps its own.
	// SharedWhenNeeded: yalnız dağıtımın sürümü bağımlılığı karşılamadığında
	// üreticiden adıyla istenen ortak paketler.
	SharedWhenNeeded []string
	// SystemLibraries are those of the shared packages (each also in
	// SharedPackages or SharedWhenNeeded) that are system libraries other
	// programs on the server use too, not only this component (Beta-1 lab,
	// 17 Dec 2026: Sury's libpcre2-8-0 on Ubuntu 26.04). The confirmation says
	// so, and that the library is updated from the vendor from then on.
	// SystemLibraries: ortak paketlerden, sunucudaki başka programların da
	// kullandığı sistem kitaplıkları; onay bunu ve sonraki güncellemelerin
	// üreticiden geleceğini söyler.
	SystemLibraries []string
	// ReleaseOrigin is the Origin field of the repository's Release file
	// ("deb.sury.org", "apt.postgresql.org"). A repository with one is a
	// vendor lane (alpha.108, D-038 amendment): it is enabled only as one
	// confirmed operation that also confines it and adds this origin to the
	// operating system's automatic updates, so it is never unconfined or
	// unpatched. The Agent checks the downloaded Release against it.
	// ReleaseOrigin, deponun Release dosyasındaki Origin alanıdır; olan depo
	// yalnız sınırlama ve otomatik güncellemeyle birlikte tek onaylı işlemle
	// açılır.
	ReleaseOrigin string
	// NotCheckedCodenames are distribution codenames for which CelikPanel has
	// not yet read the vendor's own index, so it is not known that the
	// repository publishes packages for them. The Agent refuses to render the
	// source there before any key, file or apt run, instead of adding a
	// repository that may not exist; the distribution's own packages stay
	// available. A codename leaves the list once the vendor's index for it has
	// been read: Ubuntu 26.04 "resolute" was listed on 16 Dec 2026 and left on
	// 17 Dec 2026, when the three vendors' indexes for it were read. The list
	// is empty today and stays for a future release that has not been read.
	// NotCheckedCodenames: üreticinin bu kod adı için paket yayımladığı henüz
	// okunmadı; Agent kaynağı hiçbir şey yazmadan reddeder, dağıtımın kendi
	// paketleri kalır. Ubuntu 26.04 "resolute" 16 Ara 2026'da eklendi, üç
	// üreticinin dizini okununca 17 Ara 2026'da çıktı; liste bugün boştur ve
	// henüz okunmamış gelecek bir sürüm için durur.
	NotCheckedCodenames []string
}

// Kind answers "how is this row drawn and operated?" — the single question
// that used to be guessed from `len(SystemNames) == 0`, a flag that marked
// three unrelated things at once (a file install, a kernel-driven engine, a
// tarball tree). See D-010.
//
// Kind, "bu satır nasıl çizilir ve işletilir?" sorusunu yanıtlar — eskiden
// `len(SystemNames) == 0`'dan tahmin edilen ve üç ayrı şeyi (dosya kurulumu,
// çekirdek-sürümlü motor, tarball ağacı) aynı anda işaretleyen bayrağın yerine.
// Bkz. D-010.
type ServiceKind string

const (
	// KindService: a long-running systemd daemon the panel starts/stops.
	// KindService: panelin başlatıp durdurduğu, sürekli koşan systemd daemon'ı.
	KindService ServiceKind = "service"
	// KindRuntime: a versioned interpreter. Several versions coexist and a
	// SITE picks one; the row shows version badges and a version drawer, never
	// a start/stop button (an individual version's daemon, if any, is operated
	// inside the drawer).
	// KindRuntime: sürümlü yorumlayıcı. Birden çok sürüm yan yana yaşar ve
	// SİTE birini seçer; satır sürüm rozetleri ve sürüm çekmecesi gösterir,
	// asla başlat/durdur düğmesi değil.
	KindRuntime ServiceKind = "runtime"
	// KindTool: no daemon of our own to start or stop — either files served by
	// a web server (phpMyAdmin) or a mechanism the panel drives on demand
	// (nftables: we push our own table with `nft -f` and never touch
	// nftables.service). Rendered as install/remove, plus Open when it has a
	// URL. "Running" is meaningless here and is not drawn.
	// KindTool: başlatıp durduracağımız kendi daemon'ı yok — ya web sunucusunun
	// sunduğu dosyalar (phpMyAdmin) ya da panelin talep üzerine sürdüğü bir
	// mekanizma (nftables: kendi tablomuzu `nft -f` ile iteriz). Kur/kaldır
	// olarak çizilir, URL'i varsa Aç. "Çalışıyor" burada anlamsızdır.
	KindTool ServiceKind = "tool"
)

// InstalledByVersion: a runtime with no distribution package in any family is
// installed one version at a time through its own path (Node.js: the
// version list under Components, an official release checked against its
// checksums), never through the generic package install. The Components page
// draws the same rule (a runtime without packages opens its version list).
// InstalledByVersion: hiçbir ailede dağıtım paketi olmayan çalışma ortamı
// sürüm sürüm kendi yolundan kurulur, genel paket kurulumundan asla.
func (s *ManagedService) InstalledByVersion() bool {
	if s == nil || s.Kind != KindRuntime {
		return false
	}
	for _, packages := range s.Packages {
		if len(packages) > 0 {
			return false
		}
	}
	return true
}

// ManagedService represents a service that CelikPanel can manage
type ManagedService struct {
	ID          string      // Unique identifier (e.g., "php-fpm", "nginx")
	Name        string      // Display name
	Description string      // Short description
	Icon        string      // Emoji or icon identifier
	Category    string      // "web", "database", "email", "security", "dns", "cache"
	Kind        ServiceKind // service | runtime | tool — decides how the row is drawn (D-010)
	// Install is how the entry installs: "" from Packages, InstallKindCarried
	// for a program the panel carries (the database tool, §F of
	// docs/DBMANAGER-JOIN-DESIGN.md).
	Install     InstallKind
	SystemNames []string // Systemd service names to check
	// SystemNamePattern additionally matches units whose name carries a version,
	// so the set of units does not have to be enumerated in code. A runtime with
	// a vendor repo can install versions this file has never heard of: Sury
	// serves PHP 5.6 through 8.6, and a hardcoded `php8.4-fpm … php8.0-fpm` list
	// makes php8.5-fpm INVISIBLE — installed, running, serving sites, and absent
	// from the panel. Enumerating versions in code is a list that rots by
	// design; the pattern cannot.
	// SystemNamePattern, adında sürüm taşıyan unit'leri de eşler; böylece unit
	// kümesinin kodda sayılması gerekmez. Vendor deposu olan bir runtime, bu
	// dosyanın hiç duymadığı sürümleri kurabilir: Sury PHP 5.6'dan 8.6'ya
	// sunuyor ve elle yazılmış bir `php8.4-fpm … php8.0-fpm` listesi
	// php8.5-fpm'i GÖRÜNMEZ yapar — kurulu, çalışıyor, site sunuyor ve panelde
	// yok. Sürümleri kodda saymak tasarımı gereği bayatlayan bir listedir;
	// desen bayatlayamaz.
	SystemNamePattern string
	// ConflictGroup: services sharing a group are mutually exclusive — they
	// bind the same role/port (a web server on :80, a DNS server on :53) and
	// cannot run together. Empty means no conflict (coexists with everything).
	// The panel blocks installing a service whose group already has an
	// installed member. Databases/caches have no group: they coexist.
	// ConflictGroup: aynı gruptaki servisler karşılıklı dışlar — aynı rol/portu
	// tutarlar (:80'de web sunucusu, :53'te DNS) ve birlikte koşamazlar. Boş
	// ise çakışma yok (her şeyle yan yana). Panel, grubunda zaten kurulu üye
	// olan bir servisin kurulumunu engeller. Veritabanı/önbelleğin grubu yok.
	ConflictGroup string
	// FirewallPorts: the inbound ports this service must expose to the world.
	// The panel opens exactly these when the service is installed and closes
	// them when it is removed — the firewall follows the installed set, so a
	// server only ever exposes what it actually runs. Empty = local-only
	// service (php-fpm, mariadb, redis…): nothing to open, and that is the
	// safest default.
	// FirewallPorts: bu servisin dünyaya açması gereken gelen portlar. Panel
	// servis kurulunca tam bunları açar, kaldırılınca kapatır — güvenlik
	// duvarı kurulu seti izler; sunucu yalnız gerçekten koşturduğunu açar.
	// Boş = yalnız-yerel servis (php-fpm, mariadb, redis…): açılacak port yok,
	// en güvenli varsayılan.
	FirewallPorts []FirewallPort
	// Packages maps a package-manager family ("apt", "dnf", "pacman") to the
	// distro packages that install this service. The panel installs nothing at
	// setup time (the constitution: what isn't installed is invisible); the
	// admin installs a service on demand and the agent installs exactly these
	// packages — a fixed whitelist, never an arbitrary name. "apt"
	// (Ubuntu/Debian) is first-class and tested; "pacman" (Arch, dev-test
	// target per the D-004 amendment) is filled only where the mapping is
	// certain AND the package works without a distro-specific init step — a
	// missing entry keeps the honest "not supported on this distro yet".
	//
	// Packages, bir paket-yöneticisi ailesini ("apt", "dnf", "pacman") bu
	// servisi kuran dağıtım paketlerine eşler. Panel kurulum anında hiçbir şey
	// kurmaz (anayasa: kurulu olmayan görünmez); yönetici servisi talep
	// üzerine kurar ve agent tam olarak bu paketleri kurar — sabit whitelist,
	// asla keyfi ad değil. "apt" (Ubuntu/Debian) birinci sınıf ve test edilmiş;
	// "pacman" (Arch, D-004 ekiyle geliştirme-test hedefi) yalnız eşlemenin
	// kesin olduğu VE paketin dağıtıma özgü init adımı istemediği yerde dolu —
	// boş girdi, dürüst "bu dağıtımda henüz desteklenmiyor"u korur.
	Packages map[string][]string
	// RemovalPackages, when set for a family, are the packages the server's
	// owner removes so that this service is gone as the inventory sees it
	// (its unit, not only its daemon). Only a family listed here has a
	// command: one that has not been checked is never shown (Bag 1
	// correction round, S3: a plain remove of Apache leaves its init script,
	// a configuration file, so the page would never notice the removal).
	// RemovalPurge makes the apt command a purge: needed where the unit
	// comes from a configuration file (Exim's /etc/init.d/exim4 belongs to
	// exim4-base and stays after a plain remove, so Exim would still read as
	// installed). RemovalDeletes names, per family, the settings directory
	// the command also deletes, as the package manager documents it (a purge
	// deletes the packages' configuration files), so the owner is told before
	// he runs it. OwnerRemovalCommand only writes the command the owner runs
	// himself. The panel runs a removal only as the owner's own confirmed
	// action on the screen, after the screen has shown what is deleted (the
	// Uninstall of Components, and the first setup's offer to remove an Exim
	// the server came with: D-055's amendment of 19 December 2026, which
	// narrows D-022 for that case); never by itself.
	// RemovalPackages: sahibin hizmeti tamamen kaldirmak icin kaldirdigi
	// paketler; panel kaldirmayi yalniz sahibin ekrandaki onayiyla, neyin
	// silinecegini gosterdikten sonra yapar.
	RemovalPackages map[string][]string
	RemovalPurge    bool
	RemovalDeletes  map[string]string
	// LifecycleInstallFamilies, when non-nil, narrows the package ecosystems
	// in which CelikPanel has a complete install/configure/activate/rollback
	// lifecycle for this service. Packages remains the observation map: an
	// existing package can stay visible even when automatic lifecycle mutation
	// is not certified there. A nil map preserves the established rule that
	// every Packages entry has a reviewed generic lifecycle.
	LifecycleInstallFamilies map[string]bool
	// InstallDisabledReason explicitly closes automatic installation even when
	// distro packages exist. A package alone is not a panel integration: until
	// CelikPanel can configure the service for hosted domains, offering Install
	// would produce an installed daemon that the rest of the panel cannot use.
	// Existing installations remain visible and manageable.
	InstallDisabledReason string
	// FamilyInstallBlockReasons closes automatic installation in one package
	// ecosystem with a specific, owner-actionable reason, while Packages keeps
	// observing an installation that already exists there. It is used where
	// the distro package installs but its native layout is one CelikPanel
	// cannot yet configure, so Install would stop halfway (upd1 finding P2).
	// FamilyInstallBlockReasons, otomatik kurulumu bir paket ekosisteminde
	// belirli ve sahibin eyleme dönüştürebileceği bir gerekçeyle kapatır;
	// Packages orada zaten var olan kurulumu gözlemeye devam eder.
	FamilyInstallBlockReasons map[string]string
	// Repo, when set, is the optional vendor repository this service can enable
	// to unlock version choice (see ManagedRepo). nil means the service is only
	// ever installed from the distro — the common, most conservative case.
	// Repo, ayarlıysa, bu servisin sürüm seçimini açmak için etkinleştirebileceği
	// isteğe bağlı vendor deposudur (bkz. ManagedRepo). nil ise servis yalnız
	// dağıtımdan kurulur — yaygın ve en muhafazakâr durum.
	Repo *ManagedRepo
	// Requires: services that must already be installed before this one may be
	// (the inverse of ConflictGroup: "needs" instead of "cannot coexist"). An
	// entry is either a service ID ("mariadb") or a conflict-group name
	// ("web-server" = any installed member satisfies it). Dependent tools like
	// phpMyAdmin only make sense on top of their parent service: the UI hides
	// or disables them until the requirement is met, and the agent enforces it.
	// Requires: bundan önce kurulu olması gereken servisler (ConflictGroup'un
	// tersi: "birlikte olamaz" değil "şuna muhtaç"). Bir girdi ya servis ID'si
	// ("mariadb") ya da çakışma-grubu adıdır ("web-server" = kurulu herhangi
	// bir üye yeter). phpMyAdmin gibi bağımlı araçlar ancak üst servisin
	// üzerinde anlamlıdır: UI, gereksinim karşılanana dek gizler/kapatır;
	// agent da uygular.
	Requires []string
	// HelperUnits: units this service needs running that are NOT the service
	// itself — the bridge daemons that connect it to the rest of the stack.
	// SpamAssassin is the case that forced this field: its own daemon (spamd)
	// only scores a message handed to it; the piece that hands Postfix's mail
	// over is a SEPARATE package with a SEPARATE unit (spamass-milter). Starting
	// only the service's own unit produced the exact lie this project keeps
	// hunting — "installed", "Running", and not one message filtered.
	// The panel enables and starts every helper unit that is present after an
	// install, and stops them on removal.
	//
	// HelperUnits: bu servisin çalışır olmasına ihtiyaç duyduğu ama servisin
	// KENDİSİ olmayan unit'ler — onu yığının geri kalanına bağlayan köprü
	// daemon'ları. Bu alanı zorunlu kılan durum SpamAssassin'dir: kendi
	// daemon'ı (spamd) yalnız kendisine verilen iletiyi puanlar; Postfix'in
	// postasını ona uzatan parça AYRI bir pakette AYRI bir unit'tir
	// (spamass-milter). Yalnız servisin kendi unit'ini başlatmak, bu projenin
	// sürekli avladığı yalanın ta kendisini üretiyordu — "kurulu", "Çalışıyor"
	// ve süzülen tek ileti yok.
	// Panel, kurulumdan sonra mevcut olan her yardımcı unit'i etkinleştirip
	// başlatır, kaldırmada durdurur.
	HelperUnits []string
	// AdminOnly marks a component only the server administrator uses
	// (alpha.119 developer toolchains). It has no offering id: a customer
	// cannot be offered it, a plan or a reseller cannot grant it and the store
	// cannot sell it, and it never appears in a sandbox or the file-access
	// jail. Install and remove stay behind the administrator-only routes.
	// AdminOnly: yalnız sunucu yöneticisinin kullandığı bileşen; sunulamaz,
	// verilemez, satılamaz; jail'e ve kum havuzuna girmez.
	AdminOnly bool
}

// ManagedServiceInstallBlockKind distinguishes missing platform support from
// an available package whose safe CelikPanel lifecycle is not integrated yet.
type ManagedServiceInstallBlockKind string

const (
	ManagedServiceInstallBlockNone         ManagedServiceInstallBlockKind = ""
	ManagedServiceInstallBlockIntegration  ManagedServiceInstallBlockKind = "integration"
	ManagedServiceInstallBlockDistribution ManagedServiceInstallBlockKind = "distribution"
)

// ManagedServiceHostProfile is the small, verified host capability needed for
// lifecycle routing. DistroID and VersionID are audit metadata, not
// authorization inputs.
type ManagedServiceHostProfile struct {
	DistroFamily   string
	PackageFamily  string
	ServiceManager string
	DistroID       string
	VersionID      string
	Architecture   string
}

const (
	rhelPreviewOnlyNginxReason   = "the DNF-ecosystem preview does not offer this component; only Nginx on an explicitly qualified host is being evaluated"
	rhelPreviewNginxTargetReason = "the DNF-ecosystem Nginx preview candidate requires a verified dnf/systemd host on amd64 or arm64"
	// RHELPreviewNginxCertificationPendingReason is deliberately user-facing:
	// a qualified distro is still not an enabled capability until both the
	// cross-route API boundary and SELinux enforcing-mode lifecycle are proven.
	RHELPreviewNginxCertificationPendingReason = "the DNF-ecosystem Nginx preview remains disabled until the central platform-capability firewall (API guard) and SELinux enforcing-mode lifecycle are certified"
)

// IsRHELPreviewNginxCandidate identifies the deliberately narrow first
// capability target. Candidate does not mean supported or installable. Distro
// name and version are metadata; the verified manager/service/architecture
// tuple defines the candidate.
func IsRHELPreviewNginxCandidate(host ManagedServiceHostProfile) bool {
	if host.DistroFamily != "rhel" || host.PackageFamily != "dnf" || host.ServiceManager != "systemd" {
		return false
	}
	return host.Architecture == "amd64" || host.Architecture == "arm64"
}

// ManagedServiceInstallBlock is the single catalogue decision used
// by both the panel and the privileged agent. Empty means automatic install is
// offered. On established, certified families an empty Packages map is a
// portable installer (Node/Roundcube), not a missing distro mapping. Preview
// families remain under their explicit allowlist even for portable installers.
func ManagedServiceInstallBlock(svc *ManagedService, family string) (ManagedServiceInstallBlockKind, string) {
	return ManagedServiceInstallBlockForHost(svc, ManagedServiceHostProfile{PackageFamily: family})
}

// ManagedServiceInstallBlockForHost is the host-capability-aware catalogue
// decision. In particular, dnf alone never enables a DNF-ecosystem capability.
// The first dnf/systemd Nginx target remains explicitly closed while its API
// and SELinux boundaries are still uncertified.
func ManagedServiceInstallBlockForHost(svc *ManagedService, host ManagedServiceHostProfile) (ManagedServiceInstallBlockKind, string) {
	if svc == nil {
		return ManagedServiceInstallBlockIntegration, "unknown managed service"
	}
	if svc.InstallDisabledReason != "" {
		return ManagedServiceInstallBlockIntegration, svc.InstallDisabledReason
	}
	if host.PackageFamily == "dnf" {
		if svc.ID != "nginx" {
			return ManagedServiceInstallBlockDistribution, rhelPreviewOnlyNginxReason
		}
		if !IsRHELPreviewNginxCandidate(host) {
			return ManagedServiceInstallBlockDistribution, rhelPreviewNginxTargetReason
		}
		return ManagedServiceInstallBlockDistribution, RHELPreviewNginxCertificationPendingReason
	}
	if host.PackageFamily == "" {
		return ManagedServiceInstallBlockDistribution, "automatic installation is unavailable until the host platform is verified"
	}
	if reason := svc.FamilyInstallBlockReasons[host.PackageFamily]; reason != "" {
		return ManagedServiceInstallBlockDistribution, reason
	}
	if svc.LifecycleInstallFamilies != nil && !svc.LifecycleInstallFamilies[host.PackageFamily] {
		return ManagedServiceInstallBlockDistribution, "the managed service lifecycle is not supported in this package ecosystem yet"
	}
	if len(svc.Packages) > 0 && len(svc.Packages[host.PackageFamily]) == 0 {
		return ManagedServiceInstallBlockDistribution, "automatic installation is not supported on this Linux distribution yet"
	}
	return ManagedServiceInstallBlockNone, ""
}

// ManagedServiceInstallDisabledReason preserves the shared enforcement API.
func ManagedServiceInstallDisabledReason(svc *ManagedService, family string) string {
	_, reason := ManagedServiceInstallBlock(svc, family)
	return reason
}

// RequirementsMissing returns which of a service's requirements are not met by
// the given installed-service ID set (group entries are satisfied by any
// installed member of that conflict group). Empty means installable.
// RequirementsMissing, bir servisin gereksinimlerinden hangilerinin verilen
// kurulu-servis kümesince karşılanmadığını döndürür (grup girdilerini o
// çakışma grubunun kurulu herhangi bir üyesi karşılar). Boş = kurulabilir.
func RequirementsMissing(svc *ManagedService, installed map[string]bool) []string {
	var missing []string
	for _, req := range svc.Requires {
		if installed[req] {
			continue
		}
		satisfied := false
		for i := range ManagedServices {
			if ManagedServices[i].ConflictGroup == req && installed[ManagedServices[i].ID] {
				satisfied = true
				break
			}
		}
		if !satisfied {
			missing = append(missing, req)
		}
	}
	return missing
}

// UninstallPurgesAllVersions says whether removing the whole component also
// purges every installed versioned package of it: on apt, a component with a
// vendor package pattern (php8.3-fpm, postgresql-17…) has each matching
// installed package and its companions added to the purge. The Agent's
// uninstall and the Panel's removal dialog both ask this one question.
// UninstallPurgesAllVersions: bileşenin bütünüyle kaldırılması, apt'ta
// desene uyan her kurulu sürüm paketini ve yol arkadaşlarını da siler mi?
// Agent'ın kaldırması ve Panel'in kaldırma penceresi aynı soruyu sorar.
func UninstallPurgesAllVersions(svc *ManagedService, family string) bool {
	return svc != nil && family == "apt" && svc.Repo != nil && svc.Repo.PackagePattern != ""
}

// SeatTakenBy returns the NAME of the installed component already occupying
// this component's seat, or "". A seat means "same role, same port": installing
// the second member cannot bind and lands in a failed restart loop.
//
// This exists because the rule was enforced only by the UI. The API happily
// installed the second member: on Boston (Redis running, 6379 held) a panel
// call installed valkey-server, which failed to start five times in a row and
// stayed "enabled but failed" — the exact "installed and dead" outcome the
// seat was invented to prevent. The UI is a courtesy; the agent is the
// enforcement that cannot be skipped, the same rule already true of
// requirements.
//
// SeatTakenBy, bu bileşenin koltuğunu zaten işgal eden kurulu bileşenin ADINI
// döndürür, yoksa "". Koltuk "aynı rol, aynı port" demektir: ikinci üyeyi
// kurmak porta bağlanamaz ve başarısız yeniden başlatma döngüsüne düşer.
//
// Bu, kuralın yalnız arayüzde uygulanıyor olmasından doğdu. API ikinci üyeyi
// seve seve kuruyordu: Boston'da (Redis çalışıyor, 6379 tutulu) bir panel
// çağrısı valkey-server kurdu, art arda beş kez başlatılamadı ve "etkin ama
// başarısız" kaldı — koltuğun icat edilme sebebi olan "kurulu ve ölü"
// sonucunun ta kendisi. Arayüz bir nezakettir; atlatılamayan uygulayıcı
// agent'tır — gereksinimlerde zaten geçerli olan aynı kural.
func SeatTakenBy(svc *ManagedService, installed map[string]bool) string {
	if holder := SeatHolder(svc, installed); holder != nil {
		return holder.Name
	}
	return ""
}

// SeatHolder is the installed component that holds svc's seat, or nil.
// SeatHolder: svc'nin koltugunu tutan kurulu bilesen, yoksa nil.
func SeatHolder(svc *ManagedService, installed map[string]bool) *ManagedService {
	if svc == nil || svc.ConflictGroup == "" {
		return nil
	}
	for i := range ManagedServices {
		other := &ManagedServices[i]
		if other.ID == svc.ID || other.ConflictGroup != svc.ConflictGroup {
			continue
		}
		if installed[other.ID] {
			return other
		}
	}
	return nil
}

// OwnerRemovalCommand is the command the server's owner runs to remove svc
// from this package family, or "" when the catalogue has no checked removal
// packages for it (RemovalPackages; never a fallback to Packages). The panel
// only shows it; it never runs this command (D-022). Package names come from this fixed
// catalogue, never from the host. Every command asks before it removes
// anything (no -y, --noconfirm or --assumeyes).
// OwnerRemovalCommand: sahibin kendi calistirdigi kaldirma komutu; panel
// yalniz gosterir.
func OwnerRemovalCommand(svc *ManagedService, family string) string {
	if svc == nil {
		return ""
	}
	packages := svc.RemovalPackages[family]
	if len(packages) == 0 {
		return ""
	}
	// The packages the button's removal takes along on the owner's
	// confirmation are named too (Exim on apt: bsd-mailx), so that the
	// terminal's way ends where the button's does and the package manager
	// never installs a mail server of its own choosing to keep them (Ubuntu
	// 26.04 would install postfix and ssl-cert to keep bsd-mailx; measured on
	// 2026-12-19). A named package that is not installed is skipped by apt.
	// Düğmenin onayla götürdüğü paketler komutta da adıyla geçer.
	packages = append(append([]string{}, packages...), RemovalConfirmable(svc, family)...)
	switch family {
	case "apt":
		if svc.RemovalPurge {
			return "apt-get purge " + strings.Join(packages, " ")
		}
		return "apt-get remove " + strings.Join(packages, " ")
	case "pacman":
		return "pacman -R " + strings.Join(packages, " ")
	case "dnf":
		return "dnf remove " + strings.Join(packages, " ")
	}
	return ""
}

// EximServiceID is Exim's catalogue id.
const EximServiceID = "exim"

// RemovalConfirmable are the packages outside svc's removal set that its
// removal takes along, and only on the owner's confirmation naming them (the
// ruling on the first setup's removal of Exim, 19 December 2026): for Exim on
// the apt family only, bsd-mailx, which Debian and Ubuntu install with Exim (a
// Recommends of exim4-base) and which needs a mail server on the server
// (Depends: default-mta | mail-transport-agent). Without it in the purge, the
// package manager removes it with Exim on Debian 13 and INSTALLS postfix and
// ssl-cert to keep it on Ubuntu 26.04 (both measured on 2026-12-19). Fixed
// here: never read from the host or a request, no pattern, and no other
// component has such a list. A new slice each call.
// Bir kaldırmanın yalnız sahibin onayıyla birlikte götürdüğü paketler: Exim
// için apt'de yalnız bsd-mailx. Sabit liste; istekten okunmaz.
func RemovalConfirmable(svc *ManagedService, family string) []string {
	if svc == nil || svc.ID != EximServiceID || family != "apt" {
		return nil
	}
	return []string{"bsd-mailx"}
}

// EximAptDaemonPackages are the Debian and Ubuntu packages whose daemon is
// Exim (D-055 slice S2): CelikPanel installs the heavy one; Debian may bring
// the light one. Exim is installed there when one of them is fully installed
// and its program is present (the Agent's chooser, cmd/agent/smtp_server.go);
// the state a plain `apt-get remove` leaves (the packages' configuration
// files, exim4-base's init script and the exim4.service systemd generates
// from it) is not Exim installed.
// Debian/Ubuntu'da daemon'u Exim olan paketler.
var EximAptDaemonPackages = []string{"exim4-daemon-heavy", "exim4-daemon-light"}

// Exim's places on Debian and Ubuntu that its removal names before the owner
// confirms it (D-055 slice S2, fix round 1): the configuration folder the
// removal empties and removes, the queue whose waiting messages are never
// delivered (Debian's purge leaves their files there until the owner
// deletes them; measured on Debian 13, 19 December 2026), and the root
// folder under which a removal first copies the files the owner may have
// added to a component's own folder (cmd/agent/removal_owner_files.go).
// Exim'in kaldırmanın onaydan önce adını verdiği yerleri.
const (
	EximConfigDir        = "/etc/exim4"
	EximQueueDir         = "/var/spool/exim4"
	RemovalKeptFilesRoot = "/var/backups/celikpanel/kept"
)

// EximAptRemovalPackagesFor is what the purge of Exim names on Debian and
// Ubuntu when daemons are its installed daemon packages: exim4-base and
// exim4-config (every daemon package depends on them) and the package exim4
// (what `apt-get install exim4` installs on both; it depends on them), with
// those daemons, in the catalogue's order. The scan does not read whether
// exim4 is installed, so this fallback names it rather than name less than
// the purge may take; the Agent's own reading names only what is installed.
// No daemon known: the catalogue's whole removal set.
// Kurulu daemon paketlerine göre Exim kaldırmasının adını verdiği paketler.
func EximAptRemovalPackagesFor(daemons []string) []string {
	exim := GetManagedServiceByID(EximServiceID)
	if exim == nil {
		return nil
	}
	all := exim.RemovalPackages["apt"]
	if len(daemons) == 0 {
		return append([]string{}, all...)
	}
	var out []string
	for _, name := range all {
		if !slices.Contains(EximAptDaemonPackages, name) || slices.Contains(daemons, name) {
			out = append(out, name)
		}
	}
	return out
}

// MailServerRemovalShownFirst reports whether removing svc on this package
// family is the removal whose facts are read and shown before the owner can
// confirm it: its packages, its configuration folder with the place where his
// added files are kept, and the messages waiting in its queue (Exim on
// Debian and Ubuntu, D-055). The removal preview carries them
// (mail_server_removal); the Components dialog and the first setup keep
// their confirm button closed until they were read and shown.
// Onaydan önce bilgisi okunup gösterilmesi gereken kaldırma: Debian ve
// Ubuntu'da Exim.
func MailServerRemovalShownFirst(svc *ManagedService, family string) bool {
	return svc != nil && svc.ID == EximServiceID && family == "apt"
}

// SetupOffersMailServerRemoval reports whether the first setup offers to
// remove svc, an installed program that holds the SMTP-server seat, so that
// e-mail is set up with the seat's own server (D-055's amendment of 19
// December 2026, the owner's "ilk kurulum sorsun, postfix önerilen olsun"):
// only Exim on Debian and Ubuntu, whose removal facts are shown first and
// whose removal the Agent carries out on this family (its checked removal
// packages and its package evidence). The caller adds that it is installed
// and blocks a choice. The removal itself is Components' Uninstall, run only
// on the owner's confirmation on the screen.
// İlk kurulum, posta koltuğunu tutan Exim'i yalnız Debian/Ubuntu'da,
// sahibin ekrandaki onayıyla kaldırmayı önerir.
func SetupOffersMailServerRemoval(svc *ManagedService, family string) bool {
	if !MailServerRemovalShownFirst(svc, family) || len(svc.RemovalPackages[family]) == 0 || InstalledEvidenceFor(svc, family) != EvidencePackage {
		return false
	}
	seat := GetManagedServiceByID(SMTPServerForSeat(nil))
	return seat != nil && seat.ID != svc.ID && seat.ConflictGroup != "" && seat.ConflictGroup == svc.ConflictGroup
}

// OwnerRemovalDeletes is the settings directory OwnerRemovalCommand also
// deletes on this family, or "" (no command, or nothing documented).
// OwnerRemovalDeletes: kaldirma komutunun ayrica sildigi ayar dizini.
func OwnerRemovalDeletes(svc *ManagedService, family string) string {
	if OwnerRemovalCommand(svc, family) == "" {
		return ""
	}
	return svc.RemovalDeletes[family]
}

// ManagedServices is the list of services CelikPanel manages
var ManagedServices = []ManagedService{
	{
		ID:          "php-fpm",
		Name:        "PHP-FPM",
		Description: "PHP FastCGI Process Manager",
		Icon:        "🐘",
		Category:    "web",
		Kind:        KindRuntime,
		// The unversioned unit covers Arch (a single `php-fpm`); every versioned
		// unit is matched by the pattern instead of being listed, so a version
		// installed from Sury is never invisible to the panel.
		// Sürümsüz unit Arch'ı kapsar (tek bir `php-fpm`); sürümlü unit'ler
		// listelenmek yerine desenle eşlenir, böylece Sury'den kurulan bir
		// sürüm panele asla görünmez kalmaz.
		SystemNames:       []string{"php-fpm"},
		SystemNamePattern: `^php[0-9]+\.[0-9]+-fpm$`,
		Packages:          map[string][]string{"apt": {"php-fpm"}, "pacman": {"php-fpm"}},
		// The distro freezes one PHP; Sury carries every maintained major-minor
		// side by side, which is what makes "the customer needs 8.3 while the
		// server runs 8.4" answerable at all (D-014: the entitlement unit is the
		// version, and a chain with one thing to give is vacuous).
		// Dağıtım tek bir PHP dondurur; Sury bakımdaki tüm major-minor'ları yan
		// yana taşır — "sunucu 8.4 koşarken müşterinin 8.3'e ihtiyacı var"ı
		// cevaplanabilir kılan şey budur (D-014: hak birimi sürümdür ve verecek
		// tek şeyi olan bir zincir boştur).
		Repo: &ManagedRepo{
			ID:             "sury",
			Name:           "Sury PHP (packages.sury.org)",
			Description:    "Debian/Ubuntu PHP repository — every maintained version, side by side.",
			KeyURL:         "https://packages.sury.org/php/apt.gpg",
			KeyFingerprint: "15058500A0235D97F5D10063B188E2B695BD4743",
			// The provider currently publishes the same signed source layout for
			// supported Debian and Ubuntu suites. The map remains a strict allowlist;
			// other apt derivatives never inherit either recipe by accident.
			// Sağlayıcı şu anda desteklenen Debian ve Ubuntu sürümleri için aynı
			// imzalı kaynak düzenini yayımlar. Harita katı izin listesi olarak kalır;
			// diğer apt türevleri yanlışlıkla bu tariflerden birini devralmaz.
			SourceTemplates: map[string]string{
				"debian": "deb https://packages.sury.org/php/ {codename} main",
				"ubuntu": "deb https://packages.sury.org/php/ {codename} main",
			},
			PackagePattern:       `^(php[0-9]+\.[0-9]+)-fpm$`,
			MovingPackagePattern: `^php(-(fpm|cli|cgi|mysql|pgsql|sqlite3|curl|xml|mbstring|gd|zip|intl|bcmath|opcache|readline|soap|ldap|imap|redis|imagick|igbinary|apcu|memcached|dev))?$`,
			SharedPackages:       []string{"php-common"},
			// Beta-1 lab, 17 Dec 2026 (Ubuntu 26.04): Sury's php8.4, 8.3,
			// 8.2, 8.1 and 7.4 builds depend on libpcre2-8-0 (>= 10.47);
			// Ubuntu ships 10.46, Sury 10.49. Only that library was measured,
			// so the list is closed: a version needing another vendor library
			// is refused by the package manager's check, naming it, before
			// anything is installed. Debian 13 and Ubuntu 24.04 satisfy the
			// dependency with their own version, so nothing is named there.
			// Beta-1 laboratuvarı, 17 Ara 2026 (Ubuntu 26.04): Sury'nin PHP
			// sürümleri libpcre2-8-0 (>= 10.47) ister; Ubuntu 10.46 verir.
			// Liste kapalıdır; Debian 13 ve Ubuntu 24.04'te bir şey eklenmez.
			SharedWhenNeeded: []string{"libpcre2-8-0"},
			SystemLibraries:  []string{"libpcre2-8-0"},
			ReleaseOrigin:    "deb.sury.org",
			// Read for Ubuntu 26.04 on 17 Dec 2026: https://packages.sury.org/php/dists/resolute/Release
			// answers Origin deb.sury.org, Codename resolute, component main,
			// amd64 arm64 armhf; its main/binary-amd64 index lists php5.6-fpm and
			// php7.0-fpm to php8.6-fpm, so resolute is not in NotCheckedCodenames.
			// Ubuntu 26.04 için 17 Ara 2026'da okundu: Origin deb.sury.org,
			// Codename resolute, main; dizin php5.6-fpm ile php7.0–8.6-fpm'yi
			// listeler, bu yüzden resolute NotCheckedCodenames'te değildir.
			// A bare php8.x-fpm runs no real site: no database driver, no
			// mbstring, no curl. These are the extensions WordPress, Laravel and
			// WooCommerce need before their first request.
			// Çıplak bir php8.x-fpm gerçek site koşturmaz: veritabanı sürücüsü,
			// mbstring, curl yok. Bunlar WordPress, Laravel ve WooCommerce'in
			// ilk istekten önce ihtiyaç duyduğu uzantılardır.
			VersionCompanions: []string{
				"{v}-cli", "{v}-common", "{v}-opcache",
				"{v}-mysql", "{v}-pgsql", "{v}-sqlite3",
				"{v}-mbstring", "{v}-xml", "{v}-curl",
				"{v}-gd", "{v}-zip", "{v}-intl", "{v}-bcmath",
			},
		},
	},
	{
		// Node.js has been RUNNABLE for a while (runtime_rpc.go installs
		// verified tarballs, app_rpc.go runs per-site units) but was never
		// declared here — so the Services page, which promises to show what
		// this server can run, said nothing about it. This entry is
		// visibility work, not new capability (B3b).
		// Node.js bir süredir ÇALIŞTIRILABİLİR (runtime_rpc.go doğrulanmış
		// tarball kurar, app_rpc.go site başına unit koşturur) ama burada hiç
		// ilan edilmedi — bu sunucunun ne koşturabildiğini göstermeye söz
		// veren Servisler sayfası ondan hiç bahsetmiyordu. Bu kayıt yeni
		// yetenek değil, görünürlük işidir (B3b).
		ID:          "node",
		Name:        "Node.js",
		Description: "JavaScript Runtime",
		Icon:        "🟩",
		Category:    "web",
		Kind:        KindRuntime,
		// No SystemNames and no Packages, and both are the truth: a Node
		// version is a checksum-verified tarball tree under
		// /opt/celikpanel/runtimes/node/<semver>, not a distro package, and
		// it has no daemon of its own — only per-site app units execute it.
		// Discovery therefore goes through Agent.ListServiceInstances, the
		// same contract PHP uses, instead of unit/package probing.
		// SystemNames de Packages de yok ve ikisi de gerçeğin kendisi: bir
		// Node sürümü /opt/celikpanel/runtimes/node/<semver> altında sağlama
		// toplamı doğrulanmış bir tarball ağacıdır, dağıtım paketi değildir;
		// kendine ait daemon'ı da yoktur — onu yalnız site başına app
		// unit'leri çalıştırır. Keşif bu yüzden unit/paket yoklaması yerine
		// PHP'nin de kullandığı sözleşmeden, Agent.ListServiceInstances'tan
		// geçer.
		// Requires makes the until-now unwritten rule declarative: a Node
		// app is reached only through a reverse proxy, so a web server must
		// exist first (any member of the group satisfies it).
		// Requires, bugüne dek hiçbir yerde yazmayan kuralı bildirime çevirir:
		// bir Node uygulamasına yalnız ters vekille ulaşılır, önce bir web
		// sunucusu olmalıdır (grubun herhangi bir üyesi yeter).
	},
	{
		// The distribution's own Python for customers' Python web apps
		// (alpha.119, docs/RUNTIME-APPS.md): python3 and its venv module
		// (apt's python3-venv pulls python3.<minor>-venv; Arch's python
		// carries ensurepip). One version, the system's: Debian 12 3.11,
		// Debian 13 3.13, Ubuntu 22.04 3.10, Ubuntu 24.04 3.12, Arch 3.14.
		// No daemon: each app runs in its own sandboxed unit, so the
		// version drawer only shows the minor (Agent.ListServiceInstances).
		// Installing it offers nothing: Python apps stay closed until the
		// administrator offers component:python:<minor> with its risk
		// summary. Removing it is refused while other software needs
		// python3 (the removal simulation names it).
		//
		// Müşterilerin Python uygulamaları için dağıtımın kendi Python'u.
		// Kurmak hiçbir şeyi sunmaz; yönetici risk özetiyle sunana dek kapalıdır.
		ID:          "python",
		Name:        "Python",
		Description: "Python Runtime (distribution)",
		Icon:        "🐍",
		Category:    "web",
		Kind:        KindRuntime,
		SystemNames: []string{},
		Packages:    map[string][]string{"apt": {"python3", "python3-venv"}, "pacman": {"python"}},
	},
	{
		ID:            "nginx",
		Name:          "Nginx",
		Description:   "Reverse Proxy Server",
		Icon:          "🔄",
		Category:      "web",
		Kind:          KindService,
		SystemNames:   []string{"nginx"},
		Packages:      map[string][]string{"apt": {"nginx"}, "pacman": {"nginx"}},
		FirewallPorts: []FirewallPort{{80, "tcp"}, {443, "tcp"}},
	},
	{
		ID:                    "apache",
		Name:                  "Apache",
		Description:           "Web Server",
		Icon:                  "🪶",
		Category:              "web",
		Kind:                  KindService,
		SystemNames:           []string{"apache2", "httpd"},
		Packages:              map[string][]string{"apt": {"apache2"}, "pacman": {"apache"}},
		InstallDisabledReason: "Apache virtual-host integration is not available in CelikPanel yet; use Nginx.",
		FirewallPorts:         []FirewallPort{{80, "tcp"}, {443, "tcp"}},
	},
	{
		ID:          "postgresql",
		Name:        "PostgreSQL",
		Description: "Database Server",
		Icon:        "🐘",
		Category:    "database",
		Kind:        KindService,
		// "postgresql" is Debian's wrapper unit; the real per-cluster unit is
		// postgresql@<major>-main. The wrapper alone reports the server up, but
		// the pattern also matches the versioned unit so the scan is right even
		// where only the cluster unit exists. Without it, the catalogue-derived
		// ownership test (scan_match.go) would miss postgresql@16-main.
		// "postgresql" Debian'ın sarmalayıcı unit'idir; gerçek küme-başına unit
		// postgresql@<major>-main'dir. Sarmalayıcı tek başına sunucuyu ayakta
		// bildirir ama desen, sürümlü unit'i de eşler; böylece yalnız küme
		// unit'inin var olduğu yerde bile tarama doğrudur. Bu olmadan
		// katalog-türevli sahiplik testi (scan_match.go) postgresql@16-main'i
		// kaçırırdı.
		SystemNames:       []string{"postgresql"},
		SystemNamePattern: `^postgresql@`,
		// Arch requires initdb before first start; the agent performs that
		// initialization inside the explicit Install operation.
		Packages: map[string][]string{"apt": {"postgresql"}, "pacman": {"postgresql"}},
		// The distro ships one PostgreSQL major; PGDG carries every current
		// major, so an admin who needs 17 (or must stay on 16) can pick it.
		// Dağıtım tek bir PostgreSQL major'u getirir; PGDG tüm güncel major'ları
		// taşır, böylece 17'ye ihtiyacı olan (ya da 16'da kalması gereken)
		// yönetici onu seçebilir.
		Repo: &ManagedRepo{
			ID:             "pgdg",
			Name:           "PostgreSQL Global Development Group (PGDG)",
			Description:    "Official PostgreSQL repository — every current major version, kept up to date.",
			KeyURL:         "https://www.postgresql.org/media/keys/ACCC4CF8.asc",
			KeyFingerprint: "B97B0AFCAA1A47F044F244A07FCC7D46ACCC4CF8",
			SourceTemplate: "deb https://apt.postgresql.org/pub/repos/apt {codename}-pgdg main",
			PackagePattern: "^postgresql-[0-9]+$",
			// The distribution's moving packages: they follow whichever
			// major is the default.
			MovingPackagePattern: `^postgresql(-client|-contrib)?$`,
			SharedPackages:       []string{"libpq5"},
			SharedWhenNeeded:     []string{"postgresql-common", "postgresql-client-common"},
			ReleaseOrigin:        "apt.postgresql.org",
			// Read for Ubuntu 26.04 on 17 Dec 2026: https://apt.postgresql.org/pub/repos/apt/dists/resolute-pgdg/Release
			// answers Origin apt.postgresql.org, Codename resolute-pgdg,
			// component main, amd64 arm64 ppc64el; its main/binary-amd64 index
			// lists postgresql-10 to postgresql-19, so resolute is not in
			// NotCheckedCodenames.
			// Ubuntu 26.04 için 17 Ara 2026'da okundu: Origin apt.postgresql.org,
			// Codename resolute-pgdg, main; dizin postgresql-10 ile
			// postgresql-19 arasını listeler, bu yüzden resolute listede değildir.
		},
	},
	{
		ID:          "mariadb",
		Name:        "MariaDB",
		Description: "Database Server",
		Icon:        "🦭",
		Category:    "database",
		Kind:        KindService,
		SystemNames: []string{"mariadb", "mysql"},
		Packages:    map[string][]string{"apt": {"mariadb-server"}, "pacman": {"mariadb"}},
	},
	// Web admin tools for the database servers. Daemonless (no systemd unit —
	// just PHP files served by the web server), and only meaningful on top of
	// their parent: Requires hides/blocks them until the parent, a web server
	// and PHP are installed. Served locally and reverse-proxied by the panel.
	// Veritabanı sunucularının web yönetim araçları. Unit'siz (systemd servisi
	// yok — web sunucusunun sunduğu PHP dosyaları) ve ancak üst servisin
	// üzerinde anlamlı: Requires, üst servis + web sunucusu + PHP kurulana dek
	// gizler/engeller. Yerelde sunulur, panel ters-vekiller.
	{
		ID:          "phpmyadmin",
		Name:        "phpMyAdmin",
		Description: "MariaDB/MySQL web admin tool",
		Icon:        "🐬",
		Category:    "database",
		Kind:        KindTool,
		SystemNames: []string{},
		Packages:    map[string][]string{"apt": {"phpmyadmin"}, "pacman": {"phpmyadmin"}},
		// Slice S4: not installed new; an installed copy stays manageable.
		InstallDisabledReason: PHPDBToolReplacedReason,
		// Slice B1 (30 November 2026): the browser reaches the tools at the
		// panel's own door on port 1924 (cmd/panel dbtool_gate.go), so
		// CelikPanel's firewall lets it in exactly while a tool is installed.
		FirewallPorts: []FirewallPort{{DBToolsBrowserPort, "tcp"}},
	},
	{
		ID:          "phppgadmin",
		Name:        "phpPgAdmin",
		Description: "PostgreSQL web admin tool",
		Icon:        "🐘",
		Category:    "database",
		Kind:        KindTool,
		SystemNames: []string{},
		// pacman absent: phpPgAdmin is AUR-only on Arch; the whitelist only
		// carries official-repo packages.
		// pacman yok: phpPgAdmin Arch'ta yalnız AUR'da; whitelist yalnız resmi
		// depo paketlerini taşır.
		Packages:                  map[string][]string{"apt": {"phppgadmin"}},
		FamilyInstallBlockReasons: map[string]string{"pacman": PHPPgAdminPacmanReason},
		// Slice S4: as phpMyAdmin.
		InstallDisabledReason: PHPDBToolReplacedReason,
		// Slice B1: as phpMyAdmin (one door for both tools).
		FirewallPorts: []FirewallPort{{DBToolsBrowserPort, "tcp"}},
	},
	// Slice S3: the database tool the panel carries (dbmanager_component.go).
	DBManagerComponent,
	{
		ID:          "postfix",
		Name:        "Postfix",
		Description: "SMTP Server",
		Icon:        "📧",
		Category:    "email",
		Kind:        KindService,
		SystemNames: []string{"postfix"},
		// The SMTP seat: port 25 has one owner, like :53 and :80. The group
		// does double duty — mutual exclusion AND role-requirements: anything
		// that needs "an SMTP server" (SpamAssassin) names the ROLE, never
		// this product (operator, 23 Jul: "maybe I'll install a professional
		// mail solution instead"). A future commercial mail component joins
		// this group and satisfies the same dependents (D-012/D-015).
		// SMTP koltuğu: 25 portunun tek sahibi olur, :53 ve :80 gibi. Grup
		// çifte iş görür — karşılıklı dışlama VE rol-gereksinimi: "bir SMTP
		// sunucusu" isteyen her şey (SpamAssassin) ürünü değil ROLÜ adlandırır
		// (operatör, 23 Tem: "belki profesyonel bir posta çözümü kurarım").
		// İleride ticari bir posta bileşeni bu gruba katılır ve aynı
		// bağımlıları tatmin eder (D-012/D-015).
		Packages:      map[string][]string{"apt": {"postfix"}, "pacman": {"postfix"}},
		FirewallPorts: []FirewallPort{{25, "tcp"}, {587, "tcp"}, {465, "tcp"}},
	},
	{
		// The smtp-server seat's SECOND member — the reason the seat is a
		// role and not a product name (operator, 23 Jul: "maybe I'll install
		// a different SMTP server"). Installing Exim while Postfix sits in
		// the seat is refused by the group, and everything that Requires
		// "smtp-server" (rspamd, SpamAssassin) is satisfied by either.
		// smtp-server koltuğunun İKİNCİ üyesi — koltuğun ürün adı değil rol
		// olmasının sebebi (operatör, 23 Tem: "belki başka bir SMTP sunucusu
		// kurarım"). Postfix koltuktayken Exim kurmak grupça reddedilir;
		// "smtp-server" isteyen her şey (rspamd, SpamAssassin) ikisinden
		// biriyle tatmin olur.
		//
		// D-055 slice S2 (19 Dec 2026): on Debian and Ubuntu CelikPanel's
		// Exim is exim4-daemon-heavy, the only flavour with the Dovecot
		// authenticator and content scanning (measured on Debian 13's 4.98.2
		// and Ubuntu 26.04's 4.99.1). Debian's own exim4-daemon-light is
		// recognised as Exim too (EximAptDaemonPackages), and the removal
		// purges whichever of the two is there with exim4-base and
		// exim4-config. Arch keeps its values; nothing new is built for it.
		// The package exim4, which `apt-get install exim4` installs on Debian
		// and Ubuntu and which depends on the three, is Exim's own too and is
		// named first (the fix of 19 December 2026: without it the package
		// manager removed it as a package the removal did not name, and the
		// removal was refused for ever on Ubuntu 26.04).
		// S2: Debian/Ubuntu'da CelikPanel'in Exim'i heavy pakettir; light de
		// Exim sayılır, kaldırma ikisinden hangisi varsa onu da temizler.
		ID:          EximServiceID,
		Name:        "Exim",
		Description: "SMTP Server",
		Icon:        "📮",
		Category:    "email",
		Kind:        KindService,
		SystemNames: []string{"exim4", "exim"}, // Debian unit exim4, Arch exim
		Packages:    map[string][]string{"apt": {"exim4-daemon-heavy"}, "pacman": {"exim"}},
		// exim4-base's init script, a configuration file, stays after a plain
		// remove and systemd then generates an exim4.service from it: only a
		// purge of the daemon with exim4-base and exim4-config removes it. A
		// daemon package that is not installed is skipped by apt.
		RemovalPackages:       map[string][]string{"apt": {"exim4", "exim4-base", "exim4-config", "exim4-daemon-light", "exim4-daemon-heavy"}, "pacman": {"exim"}},
		RemovalPurge:          true,
		RemovalDeletes:        map[string]string{"apt": "/etc/exim4"}, // a purge deletes the packages' configuration files (dpkg); pacman -R keeps changed ones as .pacsave
		InstallDisabledReason: "Exim mailbox, TLS and submission integration is not available in CelikPanel yet; use Postfix.",
		FirewallPorts:         []FirewallPort{{25, "tcp"}, {587, "tcp"}, {465, "tcp"}},
	},
	{
		// The modern spam filter (operator, 23 Jul: "don't offer only
		// SpamAssassin — free alternatives too"). Rspamd also signs DKIM,
		// which SpamAssassin never will.
		// Modern spam süzgeci (operatör, 23 Tem: "sadece SpamAssassin
		// olmasın, ücretsiz alternatifler olsun"). Rspamd DKIM imzalamayı da
		// yapar; SpamAssassin bunu hiç yapmayacak.
		ID:          "rspamd",
		Name:        "Rspamd",
		Description: "Spam Filter & DKIM",
		Icon:        "🧹",
		Category:    "email",
		Kind:        KindService,
		SystemNames: []string{"rspamd"},
		// The spam-filter seat (operator, 24 Jul: "can rspamd and SpamAssassin
		// be installed together, do they work together?"). Two spam filters on
		// one mail server is not a feature: Postfix hands mail to ONE filter
		// chain, so a second would either be dead weight or double-scan with
		// two verdicts. Same reasoning as the SMTP, DNS and IMAP seats.
		// Spam-filtresi koltuğu (operatör, 24 Tem: "rspamd ile SpamAssassin
		// birlikte kurulabiliyor mu, birlikte çalışırlar mı?"). Tek posta
		// sunucusunda iki spam filtresi özellik değildir: Postfix postayı TEK
		// filtre zincirine verir; ikincisi ya ölü yük olur ya iki ayrı kararla
		// çift tarama yapar. SMTP, DNS ve IMAP koltuklarıyla aynı gerekçe.
		Packages: map[string][]string{"apt": {"rspamd"}, "pacman": {"rspamd"}},
	},
	{
		ID:          "dovecot",
		Name:        "Dovecot",
		Description: "IMAP/POP3 Server",
		Icon:        "📬",
		Category:    "email",
		Kind:        KindService,
		SystemNames: []string{"dovecot"},
		// The IMAP seat, like smtp-server: ports 143/993 have one owner, and
		// anything that needs "an IMAP server" (webmail) names the ROLE, not
		// Dovecot. A future Cyrus/Stalwart joins this group and satisfies the
		// same dependents.
		// IMAP koltuğu, smtp-server gibi: 143/993 portlarının tek sahibi olur;
		// "bir IMAP sunucusu" isteyen her şey (webmail) ürünü değil ROLÜ
		// adlandırır. İleride Cyrus/Stalwart bu gruba katılır ve aynı
		// bağımlıları tatmin eder.
		Packages: map[string][]string{"apt": {"dovecot-imapd", "dovecot-pop3d", "dovecot-lmtpd"}, "pacman": {"dovecot", "pigeonhole"}},
		// pacman: pigeonhole is Dovecot's Sieve plugin (Arch's official
		// package; the out-of-office reply runs on it). It is installed with
		// Dovecot so that Dovecot starts with it: a running Dovecot 2.4 knows
		// only the settings of the plugins it started with and refuses a
		// reload that names a newer one ("Unknown section name:
		// sieve_script", alpha.114 lab run 2, E-new-2). On Debian and Ubuntu
		// dovecot-sieve is installed by the reply itself; its package restarts
		// Dovecot.
		// pacman: pigeonhole, Dovecot'un Sieve eki; Dovecot onunla başlasın
		// diye birlikte kurulur (çalışan 2.4 sonradan kurulan ekin ayarını
		// yeniden yüklemede tanımaz).
		// Arch's Dovecot 2.4 package ships one /etc/dovecot/dovecot.conf whose
		// own storage, PAM and TLS settings come after its conf.d include, and
		// no conf.d directory (upd1 finding P2, 30 Sep 2026). Since 2026-10-30
		// the Agent gives that main file the Debian shape when it is absent or
		// exactly the package's file (pacman's recorded digest), and keeps and
		// names an owner-edited file (cmd/agent/dovecot_arch_layout.go, D-031).
		// The 2.4 dialect is the one Debian 13 already uses.
		// Arch'ın Dovecot 2.4 paketi tek dovecot.conf getirir; 30 Eki 2026'dan
		// beri Agent bu ana dosyaya, yoksa ya da paketin dosyasıyla aynıysa,
		// Debian biçimini verir; sahibin değiştirdiği dosyayı korur ve adlandırır.
		FirewallPorts: []FirewallPort{{143, "tcp"}, {993, "tcp"}, {110, "tcp"}, {995, "tcp"}},
	},
	{
		// Webmail (operator, 23 Jul: "webmails too"; 24 Jul: "if it can't be
		// installed on both distros, don't — isn't there a webmail that runs
		// on all Linux?"). The distro package (roundcube on apt, roundcubemail
		// on pacman with a different layout) was exactly the distro-specific
		// trap D-004 forbids. So Roundcube is installed from its OWN official
		// tarball — the Node.js pattern: download, verify a pinned checksum,
		// unpack under /opt/celikpanel/webmail. ONE path on every Linux. That
		// is why Packages is empty: install goes through Agent.InstallRoundcube,
		// not the package manager. Still a tool (a PHP app, no daemon of ours);
		// still gates on SMTP + IMAP + web-server + PHP-FPM: the UI is not
		// useful unless it can both read and submit mail.
		// Webmail (operatör, 23 Tem: "webmailler olsun"; 24 Tem: "her iki
		// sürümde kurulamıyorsa kurma — tüm Linux'ta çalışan webmail yok mu?").
		// Dağıtım paketi (apt'ta roundcube, pacman'da farklı yerleşimli
		// roundcubemail) tam da D-004'ün yasakladığı dağıtıma-özgü tuzaktı. Bu
		// yüzden Roundcube KENDİ resmi tarball'ından kurulur — Node.js deseni:
		// indir, sabitlenmiş checksum'ı doğrula, /opt/celikpanel/webmail altına
		// aç. Her Linux'ta TEK yol. Packages'ın boş olma sebebi bu: kurulum
		// paket yöneticisinden değil Agent.InstallRoundcube'dan geçer. Yine
		// tool (PHP uygulaması, bize ait daemon yok); yine imap-server +
		// web-server + php-fpm kapısından geçer.
		ID:          "roundcube",
		Name:        "Roundcube",
		Description: "Webmail",
		Icon:        "✉️",
		Category:    "email",
		Kind:        KindTool,
	},
	{
		ID:          "spamassassin",
		Name:        "SpamAssassin",
		Description: "Spam Filter",
		Icon:        "🛡️",
		Category:    "email",
		Kind:        KindService,
		// Debian split SpamAssassin in two: `spamassassin` is rules and
		// tools only, the daemon lives in the separate `spamd` package with
		// a `spamd.service` unit. Installing just `spamassassin` LOOKS
		// successful and leaves nothing to run — caught live (Boston,
		// 23 Jul: "Installing…" flipped back to "Not installed" because the
		// scan honestly found no unit). Arch still ships one package with a
		// `spamassassin` unit, hence both names.
		// Debian, SpamAssassin'i ikiye böldü: `spamassassin` yalnız kural ve
		// araçlar; daemon, `spamd.service` unit'iyle ayrı `spamd`
		// paketinde. Yalnız `spamassassin` kurmak BAŞARILI görünür ve ortada
		// koşacak şey bırakmaz — canlıda yakalandı (Boston, 23 Tem:
		// "Installing…" sonra "Not installed"e döndü; tarama dürüstçe unit
		// bulamamıştı). Arch hâlâ tek paket + `spamassassin` unit'i taşır;
		// iki adın sebebi bu.
		SystemNames: []string{"spamd", "spamassassin"},
		// apt only: wiring SpamAssassin into Postfix needs spamass-milter, and
		// that package does not exist in Arch's repos (AUR only, verified live
		// 24 Jul). Offering an install that cannot filter mail would break
		// "installed means working", so on Arch this row says, honestly, that
		// it is not supported yet — Rspamd is the filter that works on both.
		// Yalnız apt: SpamAssassin'i Postfix'e bağlamak spamass-milter ister ve
		// o paket Arch depolarında yok (yalnız AUR, 24 Tem canlı doğrulandı).
		// Postayı süzemeyecek bir kurulum sunmak "kurulunca çalışır"ı bozardı;
		// bu yüzden Arch'ta bu satır dürüstçe "henüz desteklenmiyor" der —
		// ikisinde de çalışan filtre Rspamd'dir.
		Packages:                  map[string][]string{"apt": {"spamassassin", "spamd", "spamass-milter"}},
		FamilyInstallBlockReasons: map[string]string{"pacman": SpamAssassinPacmanReason},
		HelperUnits:               []string{"spamass-milter"},
		// A spam filter without an SMTP server filters nothing — and the
		// requirement names the ROLE, not a product: any member of the
		// smtp-server seat satisfies it (operator, 23 Jul: "maybe I'll
		// install a different SMTP server, maybe a professional mail
		// solution"). Same rule as node's web-server requirement.
		// SMTP sunucusuz spam süzgeci hiçbir şeyi süzmez — ve gereksinim
		// ürünü değil ROLÜ adlandırır: smtp-server koltuğunun herhangi bir
		// üyesi tatmin eder (operatör, 23 Tem: "belki başka bir SMTP
		// sunucusu, belki profesyonel bir posta çözümü kurarım"). Node'un
		// web-server gereksinimiyle aynı kural.
	},
	{
		// Outgoing mail limits (alpha.128, gap G1; owner decision of 7 Nov
		// 2026): postfwd, the Postfix policy daemon, from the distribution's
		// own repository on every supported system (Debian main, Ubuntu
		// universe, Arch extra; docs/OUTGOING-MAIL-LIMITS.md). It counts the
		// recipients each mailbox, domain and hosting account sends per hour
		// and holds a paused mailbox. Postfix asks it from the submission
		// services only, with default action DUNNO, so mail keeps flowing
		// when it stops. Installed only from Components or the Mail settings,
		// never by a panel update; its rule file and unit are native and keep
		// working without the panel.
		// Giden posta sınırları: dağıtımın kendi deposundan postfwd; Postfix
		// yalnız 587/465'te sorar, postfwd durursa posta akmaya devam eder.
		ID:          "postfwd",
		Name:        "Outgoing mail limits (postfwd)",
		Description: "Hourly sending limits for mailboxes",
		Icon:        "📤",
		Category:    "email",
		Kind:        KindService,
		SystemNames: []string{"postfwd"},
		Packages:    map[string][]string{"apt": {"postfwd"}, "pacman": {"postfwd"}},
	},
	{
		ID:            "wireguard",
		Name:          "WireGuard VPN",
		Description:   "Built-in VPN server",
		Icon:          "\U0001F510",
		Category:      "security",
		Kind:          KindService,
		SystemNames:   []string{"wg-quick@wg0"},
		Packages:      map[string][]string{"apt": {"wireguard"}, "pacman": {"wireguard-tools"}},
		FirewallPorts: []FirewallPort{{51820, "udp"}},
	},
	{
		// The ACME client that actually obtains certificates. It was installed
		// silently on first use and appeared in no list, so the panel offered
		// "Enable SSL (Let's Encrypt)" while the thing that talks to Let's
		// Encrypt was invisible — you could not see whether it was there, which
		// version, or remove it. The operator asked the right question (25 Jul):
		// "to choose SSL, an SSL provider has to be installed on the server —
		// how do we provide SSL without installing one?" We do install one; we
		// just never showed it. A component the panel installs belongs in the
		// catalogue, full stop.
		//
		// Kind=tool: certbot has no daemon of ours. Renewal runs from the
		// distro's own systemd timer, and the panel has its own renewal
		// scheduler as well, so there is no unit for us to start or stop.
		//
		// Sertifikaları gerçekten alan ACME istemcisi. İlk kullanımda sessizce
		// kuruluyor ve hiçbir listede görünmüyordu; yani panel "SSL'i etkinleştir
		// (Let's Encrypt)" derken Let's Encrypt ile konuşan şey görünmezdi —
		// orada olup olmadığını, hangi sürüm olduğunu göremez, kaldıramazdınız.
		// Operatör doğru soruyu sordu (25 Tem): "SSL seçebilmek için sunucuya bir
		// SSL sağlayıcı yüklenmesi gerekir; kurmadan nasıl SSL sağlayacağız?"
		// Kuruyoruz; yalnızca hiç göstermiyorduk. Panelin kurduğu bileşen
		// kataloğa aittir, nokta.
		//
		// Kind=tool: certbot'un bize ait daemon'ı yoktur. Yenileme dağıtımın
		// kendi systemd zamanlayıcısından koşar, ayrıca panelin kendi yenileme
		// zamanlayıcısı vardır; başlatıp durduracağımız bir unit yok.
		// alpha.128 lab: Git deployment needs the git client, and nothing in
		// the panel offered it: the deploy said "the administrator installs
		// the distribution's git package", which needed a terminal. git is the
		// official package of every supported system (Debian, Ubuntu main,
		// Arch core). Kind=tool: no service of its own.
		// Git deposu dağıtımı için git istemcisi; her sistemin resmî paketi.
		ID:          "git",
		Name:        "Git",
		Description: "Version control client for Git deployment",
		Icon:        "🌿",
		Category:    "web",
		Kind:        KindTool,
		Packages:    map[string][]string{"apt": {"git"}, "pacman": {"git"}},
	},
	{
		ID:          "certbot",
		Name:        "Let's Encrypt client (certbot)",
		Description: "SSL certificate provider",
		Icon:        "🔐",
		Category:    "security",
		Kind:        KindTool,
		Packages:    map[string][]string{"apt": {"certbot"}, "pacman": {"certbot"}},
	},
	{
		ID:          "fail2ban",
		Name:        "Fail2ban",
		Description: "Intrusion Prevention",
		Icon:        "🚫",
		Category:    "security",
		Kind:        KindService,
		SystemNames: []string{"fail2ban"},
		Packages:    map[string][]string{"apt": {"fail2ban"}, "pacman": {"fail2ban"}},
	},
	// The firewall ENGINE the panel drives. Not a daemon we manage (we push our
	// own nftables table via `nft -f` and never touch nftables.service), so it
	// is daemonless: empty SystemNames → "installed" is a package check. It is
	// a deliberate CHOICE, not a forced default — the panel never auto-installs
	// it. An operator who wants the panel's firewall installs it here; one using
	// ufw/firewalld/a cloud firewall simply never does, and the panel firewall
	// stays off (honest). Turning the firewall on requires this to be present.
	//
	// Panelin kullandığı güvenlik duvarı MOTORU. Yönettiğimiz bir daemon değil
	// (kendi nftables tablomuzu `nft -f` ile iteriz, nftables.service'e hiç
	// dokunmayız), o yüzden daemonless: boş SystemNames → "kurulu" bir paket
	// denetimidir. Bilinçli bir SEÇİMDİR, dayatılan varsayılan değil — panel
	// asla oto-kurmaz. Panelin duvarını isteyen operatör buradan kurar;
	// ufw/firewalld/bulut duvarı kullanan hiç kurmaz, panel duvarı kapalı kalır
	// (dürüst). Güvenlik duvarını açmak bunun var olmasını gerektirir.
	{
		ID:          "nftables",
		Name:        "Firewall engine",
		Description: "nftables — the panel firewall's packet-filtering engine",
		Icon:        "🧱",
		Category:    "security",
		Kind:        KindTool,
		SystemNames: []string{},
		Packages:    map[string][]string{"apt": {"nftables"}, "pacman": {"nftables"}},
	},
	// Antivirus / malware scanner. A daemon plus its signature-updater
	// (freshclam) — both must be present to count as installed. Local scanner:
	// it opens no inbound port, which is exactly the safest shape (D-006). The
	// operator's "first things on a server: firewall, antivirus, spam" — the
	// firewall is a panel feature, spam is SpamAssassin (Email group), and this
	// is the missing third.
	// Antivirüs / kötücül yazılım tarayıcısı. Bir daemon artı imza-güncelleyici
	// (freshclam) — kurulu sayılmak için ikisi de var olmalı. Yerel tarayıcı:
	// hiçbir gelen port açmaz; en güvenli biçim tam da budur (D-006).
	// Operatörün "bir sunucuya ilk kurulacaklar: firewall, antivirüs, spam" —
	// firewall panel özelliği, spam SpamAssassin (E-posta grubu), bu da eksik
	// üçüncü.
	{
		ID:          "clamav",
		Name:        "ClamAV",
		Description: "Antivirus / malware scanner",
		Icon:        "🦠",
		Category:    "security",
		Kind:        KindService,
		SystemNames: []string{"clamav-daemon"},
		HelperUnits: []string{"clamav-freshclam"},
		Packages:    map[string][]string{"apt": {"clamav", "clamav-daemon"}, "pacman": {"clamav"}},
	},
	{
		ID:          "bind",
		Name:        "BIND",
		Description: "DNS Server",
		Icon:        "🌐",
		Category:    "dns",
		Kind:        KindService,
		SystemNames: []string{"bind9", "named"},
		Packages:    map[string][]string{"apt": {"bind9"}, "pacman": {"bind"}},
		LifecycleInstallFamilies: map[string]bool{
			"apt": true, "pacman": true,
		},
		FirewallPorts: []FirewallPort{{53, "tcp"}, {53, "udp"}},
	},
	{
		ID:          "pdns",
		Name:        "PowerDNS",
		Description: "DNS Server",
		Icon:        "⚡",
		Category:    "dns",
		Kind:        KindService,
		SystemNames: []string{"pdns"},
		// Arch's powerdns ships the sqlite3 backend inside the main package —
		// no separate backend package exists there.
		// Arch'ın powerdns'i sqlite3 arka ucunu ana pakette taşır — orada ayrı
		// backend paketi yoktur.
		Packages: map[string][]string{"apt": {"pdns-server", "pdns-backend-sqlite3"}, "pacman": {"powerdns"}},
		// Arch's extra/powerdns (5.1.x, /usr/bin/pdns_server, user and group
		// powerdns, pdns.conf 0644 root:root) has its own adapter since
		// 2026-10-30 (D-028 amendment): identity from pacman's local
		// database, series 5.1 from the official extra repository. On Arch
		// it is set up only by server setup on a server with no DNS software,
		// as the main or the backup DNS server (PowerDNSPacmanReason names
		// what stays closed); the DNS engine workflow is the only door for
		// either family, never the generic Components install.
		// Arch'ın powerdns paketinin 30 Ekim 2026'dan beri kendi bağdaştırıcısı
		// vardır; Arch'ta yalnız kurulum sihirbazıyla ana ya da yedek DNS
		// sunucusu olarak kurulur.
		LifecycleInstallFamilies: map[string]bool{
			"apt": true, "pacman": true,
		},
		FirewallPorts: []FirewallPort{{53, "tcp"}, {53, "udp"}},
	},
	// alpha.117: FTP over TLS for hosting accounts with file access. The
	// Agent replaces the package's configuration right after installing it
	// (TLS required, only accounts given file access, chrooted), so plain
	// FTP is never served. Passive data ports are opened explicitly: TLS
	// hides the PASV reply from connection tracking.
	// alpha.117: dosya erişimi olan hesaplar için TLS'li FTP; düz FTP yok.
	{
		ID:            "vsftpd",
		Name:          "vsftpd",
		Description:   "FTP Server",
		Icon:          "📂",
		Category:      "ftp",
		Kind:          KindService,
		SystemNames:   []string{"vsftpd"},
		Packages:      map[string][]string{"apt": {"vsftpd"}, "pacman": {"vsftpd"}},
		FirewallPorts: vsftpdFirewallPorts(),
	},
	{
		ID:          "redis",
		Name:        "Redis",
		Description: "Cache Server",
		Icon:        "⚡",
		Category:    "cache",
		Kind:        KindService,
		SystemNames: []string{"redis-server", "redis"},
		// pacman absent: Arch replaced Redis with the Valkey fork; silently
		// installing a fork under the name "Redis" would be a product decision
		// disguised as a package alias.
		// pacman yok: Arch, Redis'i Valkey çatalıyla değiştirdi; "Redis" adı
		// altında sessizce çatal kurmak, paket takma adı kılığında bir ürün
		// kararı olurdu.
		Packages:                  map[string][]string{"apt": {"redis-server"}},
		FamilyInstallBlockReasons: map[string]string{"pacman": RedisPacmanReason},
		// Redis and Valkey both listen on 6379 by default: installing the
		// second one leaves it unable to bind, i.e. "installed" and dead. The
		// seat makes that a visible swap instead of a silent collision.
		// Redis ve Valkey varsayılan olarak ikisi de 6379'u dinler: ikincisini
		// kurmak onu porta bağlanamaz hâlde bırakır — yani "kurulu" ve ölü.
		// Koltuk, bunu sessiz bir çakışma yerine görünür bir değiştirmeye
		// çevirir.
	},
	{
		// Valkey is the community fork Redis left behind when it changed its
		// licence; Arch ships it INSTEAD of Redis, Debian ships both. It is the
		// row the Redis comment above was pointing at: the fork gets its own
		// name rather than being installed under someone else's.
		// Valkey, Redis lisansını değiştirince arkasında bıraktığı topluluk
		// çatalıdır; Arch onu Redis YERİNE getirir, Debian ikisini birden.
		// Yukarıdaki Redis yorumunun işaret ettiği satır budur: çatal, bir
		// başkasının adı altında kurulmak yerine kendi adını alır.
		ID:          "valkey",
		Name:        "Valkey",
		Description: "Cache Server",
		Icon:        "🗝️",
		Category:    "cache",
		Kind:        KindService,
		// Two names because the distros disagree: Debian's package is
		// valkey-server with a valkey-server unit, Arch's is valkey with a
		// valkey unit. Listing both lets the scanner claim whichever exists —
		// the same reason SpamAssassin carries "spamd" and "spamassassin".
		// İki ad, çünkü dağıtımlar anlaşamıyor: Debian'ın paketi valkey-server
		// ve unit'i valkey-server, Arch'ınki valkey ve valkey. İkisini birden
		// yazmak, tarayıcının hangisi varsa onu sahiplenmesini sağlar —
		// SpamAssassin'in "spamd" ve "spamassassin" taşımasıyla aynı sebep.
		SystemNames: []string{"valkey-server", "valkey"},
		Packages:    map[string][]string{"apt": {"valkey-server"}, "pacman": {"valkey"}},
		// No firewall ports: a cache is local-only, and that is the safest
		// default. Exposing 6379 to the world is how unauthenticated caches get
		// found and emptied.
		// Güvenlik duvarı portu yok: önbellek yalnız yereldir ve en güvenli
		// varsayılan budur. 6379'u dünyaya açmak, kimlik doğrulamasız
		// önbelleklerin bulunup boşaltılma biçimidir.
	},
	{
		ID:          "memcached",
		Name:        "Memcached",
		Description: "Cache Server",
		Icon:        "💾",
		Category:    "cache",
		Kind:        KindService,
		SystemNames: []string{"memcached"},
		Packages:    map[string][]string{"apt": {"memcached"}, "pacman": {"memcached"}},
	},
	{
		// Deep per-second metrics next to the panel's own Monitoring page
		// (which owns the 48h history either way). No apt entry on purpose:
		// Debian 13 does not carry netdata; the honest path there is
		// Netdata's official vendor repo via the ManagedRepo mechanism —
		// a follow-up, recorded, not faked with a package name that
		// installs nothing. No firewall port either: the packaged default
		// listens on localhost, and that is the right default.
		// Panelin kendi İzleme sayfasının (48 saatlik geçmişin sahibi her
		// hâlükârda orası) yanına saniyelik derin metrikler. apt kaydı
		// bilerek yok: Debian 13 netdata taşımıyor; oradaki dürüst yol,
		// ManagedRepo mekanizmasıyla Netdata'nın resmi deposu — kayıtlı bir
		// devam işi, hiçbir şey kurmayan bir paket adıyla sahtelenmez.
		// Güvenlik duvarı portu da yok: paket varsayılanı localhost dinler
		// ve doğru varsayılan budur.
		ID:          "netdata",
		Name:        "Netdata",
		Description: "Real-time metrics agent",
		Icon:        "📈",
		Category:    "monitoring",
		Kind:        KindService,
		SystemNames: []string{"netdata"},
		// Debian/Ubuntu ship NO netdata package at all — `apt-cache policy
		// netdata` answers "Candidate: (none)" on Debian 13, which is why the
		// operator's install attempt failed (25 Jul: "net data kurulamadı").
		// Arch packages it, Debian does not; the vendor's own repository is
		// the only honest apt source, exactly like Sury for PHP.
		//
		// Debian/Ubuntu netdata paketini HİÇ getirmez — Debian 13'te
		// `apt-cache policy netdata` "Candidate: (none)" der; operatörün
		// kurulum denemesinin düşme sebebi buydu (25 Tem: "net data
		// kurulamadı"). Arch paketler, Debian paketlemez; tek dürüst apt
		// kaynağı, tıpkı PHP'de Sury gibi, üreticinin kendi deposudur.
		Packages: map[string][]string{"apt": {"netdata"}, "pacman": {"netdata"}},
		Repo: &ManagedRepo{
			ID:             "netdata",
			Name:           "Netdata (repository.netdata.cloud)",
			Description:    "Netdata's official repository — the only apt source for Debian/Ubuntu, which do not package it.",
			KeyURL:         "https://repository.netdata.cloud/netdatabot.gpg.key",
			KeyFingerprint: "6E155DC153906B73765A74A99DD4A74CECFA8F4F",
			// A FLAT repository: the distribution is "{codename}/" with a
			// trailing slash and no component list. Writing the usual
			// "… {codename} main" here yields a 404 that apt reports as a
			// missing Release file. Verified live before shipping (25 Jul):
			// .../debian/trixie/Release is 200 and its Packages index carries
			// netdata 2.10.0 — the rule from the Buypass incident is that an
			// external endpoint is checked against the real service first.
			//
			// DÜZ (flat) depo: dağıtım adı sonunda eğik çizgiyle "{codename}/"
			// ve bileşen listesi yok. Buraya alışılmış "… {codename} main"
			// yazmak, apt'ın "Release dosyası yok" diye bildirdiği bir 404
			// üretir. Göndermeden önce canlı doğrulandı (25 Tem):
			// .../debian/trixie/Release 200 ve Packages dizini netdata
			// 2.10.0 taşıyor — Buypass olayından kalan kural, dış ucun önce
			// gerçek servise karşı sınanmasıdır.
			SourceTemplates: map[string]string{
				"debian": "deb https://repository.netdata.cloud/repos/stable/debian/ {codename}/",
				"ubuntu": "deb https://repository.netdata.cloud/repos/stable/ubuntu/ {codename}/",
			},
			Required: true,
			// Read for Ubuntu 26.04 on 17 Dec 2026: https://repository.netdata.cloud/repos/stable/ubuntu/resolute/Release
			// answers Origin Netdata, Codename resolute, amd64 armhf arm64, and
			// its flat Packages index carries netdata 2.13.0, so resolute is not
			// in NotCheckedCodenames.
			// Ubuntu 26.04 için 17 Ara 2026'da okundu: Origin Netdata, Codename
			// resolute; düz Packages dizini netdata 2.13.0 taşır, bu yüzden
			// resolute listede değildir.
			// No PackagePattern: the repo serves one current netdata, not a
			// menu of versions. Version choice is a PHP/PostgreSQL affair.
			// PackagePattern yok: depo sürüm menüsü değil, tek güncel netdata
			// sunar. Sürüm seçimi PHP/PostgreSQL işidir.
		},
	},
	// The server's native cron daemon. Site scheduled jobs are ordinary user
	// crontabs (cmd/agent/cron_rpc.go), so nothing runs them unless this
	// daemon is installed and enabled — a fresh Debian 13 minimal image has
	// neither the package nor the unit (upd1, 1 Oct 2026). Setup installs it
	// for profiles that host sites, ONLY when no cron implementation is
	// present; an existing cron (the owner's, or any other implementation
	// that provides `crontab`) is left untouched. The panel never removes it
	// and never edits its configuration or the owner's crontabs (D-022):
	// removing CelikPanel leaves cron and every job in place.
	//
	// Sunucunun yerel cron daemon'ı. Site zamanlanmış görevleri sıradan
	// kullanıcı crontab'larıdır; bu daemon kurulu ve etkin değilse hiçbiri
	// çalışmaz. Kurulum, site barındıran profillerde onu YALNIZ hiçbir cron
	// yokken kurar; var olan cron'a dokunmaz. Panel onu kaldırmaz,
	// yapılandırmasını ve sahibin crontab'larını değiştirmez (D-022).
	{
		ID:          NativeCronServiceID,
		Name:        "Scheduled tasks (cron)",
		Description: "Native cron daemon that runs scheduled tasks",
		Icon:        "⏰",
		Category:    "system",
		Kind:        KindService,
		SystemNames: []string{"cron", "cronie"},
		Packages:    map[string][]string{"apt": {"cron"}, "pacman": {"cronie"}},
	},
	// Developer tools for the server administrator's own work on this server
	// (alpha.119). Official distribution packages only: the version is the
	// distribution's, which can be older than the newest release (Debian 12
	// ships Go 1.19, Ubuntu 22.04 Go 1.18), and the screen says so. Customers'
	// programs are uploaded already built and run in a sandbox, so a compiler
	// is never part of what a customer receives: these rows are AdminOnly,
	// never offerable and never in the file-access jail (a test in
	// internal/fileaccess pins it). Kind=tool: no daemon, nothing to start or
	// stop.
	//
	// Sunucu yöneticisinin bu sunucudaki kendi işi için geliştirici araçları.
	// Yalnız resmi dağıtım paketleri: sürüm dağıtımın sürümüdür ve en yeniden
	// eski olabilir; ekran bunu açıkça söyler. Müşteri programları derlenmiş
	// yüklenir ve kum havuzunda koşar; derleyici müşterinin aldığı şeyin parçası
	// değildir: bu satırlar yalnız yöneticinindir, sunulamaz, jail'e girmez.
	{
		ID:          "go",
		Name:        "Go",
		Description: "Go compiler and tools from your Linux distribution. The version is the distribution's own and can be older than the newest Go. For the administrator's own work on this server; customers' programs are uploaded already built and run in a sandbox.",
		Icon:        "🐹",
		Category:    DeveloperToolsCategory,
		Kind:        KindTool,
		AdminOnly:   true,
		SystemNames: []string{},
		Packages:    map[string][]string{"apt": {"golang-go"}, "pacman": {"go"}},
	},
	{
		ID:          "rust",
		Name:        "Rust",
		Description: "Rust compiler and Cargo from your Linux distribution. The version is the distribution's own and can be older than the newest Rust. For the administrator's own work on this server; customers' programs are uploaded already built and run in a sandbox.",
		Icon:        "🦀",
		Category:    DeveloperToolsCategory,
		Kind:        KindTool,
		AdminOnly:   true,
		SystemNames: []string{},
		Packages:    map[string][]string{"apt": {"rustc", "cargo"}, "pacman": {"rust"}},
	},
}

// DeveloperToolsCategory is the Components category of the administrator-only
// toolchains. Rows in it carry AdminOnly.
// DeveloperToolsCategory, yalnız yöneticiye ait araç zincirlerinin Bileşenler
// kategorisidir.
const DeveloperToolsCategory = "devtools"

// IsAdminOnlyComponent reports whether a catalogue component is for the
// server administrator alone: it is never offered to a customer, never
// granted in a plan or a reseller's set, and never sold in the store.
// IsAdminOnlyComponent, bir katalog bileşeninin yalnız sunucu yöneticisine ait
// olup olmadığını söyler.
func IsAdminOnlyComponent(id string) bool {
	svc := GetManagedServiceByID(id)
	return svc != nil && svc.AdminOnly
}

// NativeCronServiceID is the catalogue entry for the server's own cron daemon.
// CelikPanel installs and enables it only when no cron implementation is
// present, never reconfigures an existing one and never removes it (D-022).
// NativeCronServiceID, sunucunun kendi cron daemon'ının katalog kalemidir.
// CelikPanel onu yalnız hiçbir cron yokken kurup etkinleştirir; var olanı
// yeniden yapılandırmaz ve asla kaldırmaz (D-022).
const NativeCronServiceID = "cron"

// NativeCronRemovalRefusal is the fixed reason the Agent gives when asked to
// remove native cron. The daemon runs every scheduled job on the server,
// including jobs the owner created outside the panel, so removal is an owner
// decision made with the operating system's package manager.
// NativeCronRemovalRefusal, Agent'ın yerel cron'u kaldırması istendiğinde
// verdiği sabit gerekçedir.
const NativeCronRemovalRefusal = "CelikPanel does not remove the server's cron service: it runs every scheduled job on this server, including jobs created outside the panel. The server owner removes it with the operating system's package manager if that is intended."

// Arch Linux rows closed because the official repositories (core, extra) do
// not carry a working package; CelikPanel installs official distribution
// packages only and never uses the AUR (owner rule: security before freedom).
// Each reason names what is missing, who acts and the way forward (D-024).
// Arch satırları, resmi depolarda çalışan paket olmadığı için kapalıdır;
// CelikPanel AUR kullanmaz. Her gerekçe eksik olanı, kimin ne yapacağını söyler.
const (
	RedisPacmanReason      = "Redis is not offered on Arch Linux: its official repositories ship Valkey instead (extra/valkey, which provides redis), and CelikPanel installs official distribution packages only. The server administrator installs Valkey, the compatible cache in the same seat, from the Components page."
	PHPPgAdminPacmanReason = "phpPgAdmin is not offered on Arch Linux: it is not in the official repositories (only in the AUR, which CelikPanel does not use). The server administrator manages PostgreSQL with psql on the server, or with a desktop client through an SSH tunnel."
	// PHPDBToolReplacedReason (slice S4, 13 December 2026, D-050): the two
	// PHP database tools are no longer installed new; the database tool the
	// panel carries takes their place. A copy already installed stays listed,
	// manageable and removable, and its door on port 1924 keeps working.
	// PHP veritabanı araçları artık yeni kurulmaz; kurulu kopya yönetilir.
	PHPDBToolReplacedReason = "CelikDBManager, which comes with CelikPanel, replaces this tool: it is no longer installed new. A copy already installed stays listed and works as before; the server administrator removes it in Components when it is no longer used."
	// PowerDNSPacmanReason is what stays closed for PowerDNS on Arch Linux
	// after the 2026-10-30 adapter (pdns_arch_setup_only).
	PowerDNSPacmanReason     = "On Arch Linux CelikPanel installs PowerDNS only on a server that has no DNS software yet (as the main or the backup DNS server, the way server setup does), from Arch's official powerdns 5.1 package. Changing an existing DNS server to PowerDNS, reinstalling or reconfiguring PowerDNS is not offered on Arch Linux in this release; the current DNS server keeps answering. The server administrator uses BIND, or a Debian 13 server, for those changes."
	SpamAssassinPacmanReason = "SpamAssassin is not offered on Arch Linux: its Postfix bridge, spamass-milter, is not in the official repositories (only in the AUR, which CelikPanel does not use), so SpamAssassin would filter no mail. The server administrator installs Rspamd, the spam filter in the same seat, from the Components page."
)

// GetManagedServiceByID returns a managed service by its ID
func GetManagedServiceByID(id string) *ManagedService {
	for i := range ManagedServices {
		if ManagedServices[i].ID == id {
			return &ManagedServices[i]
		}
	}
	return nil
}

// GetManagedServicesByCategory returns all managed services in a category
func GetManagedServicesByCategory(category string) []ManagedService {
	var services []ManagedService
	for _, svc := range ManagedServices {
		if svc.Category == category {
			services = append(services, svc)
		}
	}
	return services
}

// vsftpdFirewallPorts: the FTP control port and the passive data range
// 40000-40049 (internal/fileaccess.PassiveMin/PassiveMax; a test there keeps
// the two equal).
func vsftpdFirewallPorts() []FirewallPort {
	ports := []FirewallPort{{21, "tcp"}}
	for port := 40000; port <= 40049; port++ {
		ports = append(ports, FirewallPort{port, "tcp"})
	}
	return ports
}
