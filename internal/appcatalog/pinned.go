package appcatalog

// The pinned releases (raised on 2026-12-16 to the newest stable release of
// each application's major line; a fresh install must not put a release that
// already has a published security fix). To move an application to a new
// release: download the upstream's official archive, compare its SHA-256 with
// the value the upstream publishes (where it publishes one), verify the
// upstream's signature with its published key where it signs the release,
// put the address and the digest here, update Version and the PHP range from
// the release's own requirement file, record above the entry what was checked
// and when, and run the tests. Nothing else changes.
//
// Every entry carries its Turkish texts (TR) beside the English ones: when
// Summary, Archive.Upstream or Risk changes, change TR in the same edit.
//
// Sabitlenmiş sürümler. Yeni sürüme geçmek: resmi arşivi indir, SHA-256'yı
// yayımlanan değerle karşılaştır, adresi ve özeti buraya yaz. Açıklama,
// doğrulama ve risk metinleri değişirse TR alanındaki Türkçeleri de aynı
// anda güncelle.

const mib = int64(1 << 20)

var catalog = []App{
	{
		ID: "wordpress", Kind: KindPHPSite, Name: "WordPress", Version: "latest",
		License: "GPL-2.0-or-later", Homepage: "https://wordpress.org",
		Summary: "Blogs, company sites and shops (WooCommerce).",
		Archive: Archive{
			URL: "https://wordpress.org/latest.tar.gz", Format: FormatTarGz,
			Upstream: "the newest release, checked against the SHA-1 WordPress.org publishes beside it (the installer of earlier releases, kept unchanged)",
		},
		PHPMin: "7.4", Extensions: []string{"mysqli"}, Databases: []string{"mariadb"},
		MinDiskMB: 100, Setup: SetupWordPressLegacy, AdminPath: "/wp-admin/",
		ConfigFile: "wp-config.php",
		Risk:       "Widely used and widely attacked: keep WordPress, its plugins and themes updated.",
		TR: Localized{
			Summary:  "Bloglar, şirket siteleri ve mağazalar (WooCommerce).",
			Upstream: "en yeni sürüm indirilir ve WordPress.org'un yanında yayımladığı SHA-1 değeriyle karşılaştırılır (önceki sürümlerdeki kurulum yolu değişmeden korunur)",
			Risk:     "Çok kullanıldığı için saldırıların da hedefinde: WordPress'i, eklentilerini ve temalarını güncel tutun.",
		},
	},
	{
		// PrestaShop 9.2.1 (Classic edition 9.2.1-6.1), released 2026-11-09
		// (GitHub release 9.2.1; the edition list edition_versions.js gives
		// 2026-11-09T12:26:20Z), the newest stable release of line 9; it carries
		// the security fixes 9.2.0 lacks (GHSA advisories in its release notes).
		// SHA-256 eb9d701e11baa5bf13f7afbd9179ef8653d6a99e50713cbf4ba85b73910c289b,
		// computed on 2026-12-16 from the official download; PrestaShop publishes
		// no checksum and no signature for it. src/Core/Version.php inside says
		// 9.2.1; install/install_version.php keeps PHP 8.1 to 8.5.
		ID: "prestashop", Kind: KindPHPSite, Name: "PrestaShop", Version: "9.2.1",
		License: "OSL-3.0 (core), AFL-3.0 (modules)", Homepage: "https://prestashop.com",
		Summary: "An online shop: catalogue, cart, orders and payments.",
		Archive: Archive{
			URL:      "https://assets.prestashop3.com/dst/edition/corporate/9.2.1-6.1/prestashop_edition_classic_version_9.2.1-6.1.zip",
			SHA256:   "eb9d701e11baa5bf13f7afbd9179ef8653d6a99e50713cbf4ba85b73910c289b",
			Format:   FormatZip,
			Inner:    "prestashop.zip",
			Markers:  []string{"index.php", "install/index_cli.php", "admin/", "app/", "vendor/"},
			Upstream: "PrestaShop publishes no checksum for this archive; the digest was taken from the official download (prestashop.com/versions, Classic edition 9.2.1-6.1) on 2026-12-16",
			// The release zip is 129 MiB; the inner tree is 442 MiB in 53,006 entries.
			MaxDownloadBytes: 200 * mib, MaxExtractedBytes: 900 * mib, MaxEntries: 70_000,
		},
		PHPMin: "8.1", PHPMax: "8.5",
		Extensions: []string{"curl", "dom", "fileinfo", "gd", "iconv", "intl", "json", "mbstring", "openssl", "pdo_mysql", "simplexml", "zip", "zlib"},
		Databases:  []string{"mariadb"}, MinDiskMB: 800, Setup: SetupPrestaShop,
		AdminUser: "the e-mail address shown", ConfigFile: "app/config/parameters.php",
		Nginx: "prestashop", UploadMB: 64,
		Risk: "The Classic edition includes PrestaShop SA modules (PrestaShop Checkout, Account, CloudSync) that connect to PrestaShop's services once enabled. Shops handle personal and payment data: keep PrestaShop and its modules updated.",
		TR: Localized{
			Summary:  "Çevrim içi mağaza: ürün kataloğu, sepet, siparişler ve ödemeler.",
			Upstream: "PrestaShop bu arşiv için sağlama değeri yayımlamıyor; özet 2026-12-16 tarihinde resmi indirmeden (prestashop.com/versions, Classic paketi 9.2.1-6.1) alındı",
			Risk:     "Classic paketinde, etkinleştirildiğinde PrestaShop'un hizmetlerine bağlanan PrestaShop SA modülleri (PrestaShop Checkout, Account, CloudSync) bulunur. Mağazalar kişisel verileri ve ödeme bilgilerini işler: PrestaShop'u ve modüllerini güncel tutun.",
		},
	},
	{
		// Nextcloud 35.0.4, released 2026-12-10, the newest stable release of
		// line 35 (supported until 2027-09 by Nextcloud's maintenance schedule).
		// SHA-256 512ba61a58aa033d42c1fe672637c26c3826b78684e18260f1447a55d3d1d5ec,
		// computed on 2026-12-16 from the official download and equal to
		// nextcloud-35.0.4.tar.bz2.sha256; the release's .asc signature was
		// verified the same day with "Nextcloud Security <security@nextcloud.com>",
		// key 2880 6A87 8AE4 23A2 8372 792E D758 99B9 A724 937A from
		// https://nextcloud.com/nextcloud.asc. lib/versioncheck.php keeps PHP 8.3
		// to 8.5.
		ID: "nextcloud", Kind: KindPHPSite, Name: "Nextcloud", Version: "35.0.4",
		License: "AGPL-3.0-or-later", Homepage: "https://nextcloud.com",
		Summary: "Files, calendars and contacts in your own cloud.",
		Archive: Archive{
			URL:         "https://download.nextcloud.com/server/releases/nextcloud-35.0.4.tar.bz2",
			SHA256:      "512ba61a58aa033d42c1fe672637c26c3826b78684e18260f1447a55d3d1d5ec",
			Format:      FormatTarBz2,
			StripPrefix: "nextcloud",
			Markers:     []string{"occ", "version.php", "index.php", "lib/", "core/"},
			Upstream:    "equal to nextcloud-35.0.4.tar.bz2.sha256 published by Nextcloud; Nextcloud's signature on the release was checked with its published key on 2026-12-16",
			// 238 MiB archive; 764 MiB in 32,031 entries.
			MaxDownloadBytes: 320 * mib, MaxExtractedBytes: 1400 * mib, MaxEntries: 45_000,
		},
		PHPMin: "8.3", PHPMax: "8.5",
		Extensions: []string{"ctype", "curl", "dom", "fileinfo", "filter", "gd", "mbstring", "openssl", "pdo_mysql", "posix", "session", "simplexml", "xmlreader", "xmlwriter", "zip", "zlib"},
		Databases:  []string{"mariadb"}, MinDiskMB: 1100, Setup: SetupNextcloud,
		AdminPath: "/", AdminUser: "admin", DataDir: "nextcloud-data", ConfigFile: "config/config.php",
		Nginx: "nextcloud", UploadMB: 512,
		Risk: "Holds people's files: the data folder is outside the site's public folder. Set up background jobs (cron) and keep Nextcloud updated with its own updater.",
		TR: Localized{
			Summary:  "Dosyalarınız, takvimleriniz ve kişileriniz kendi bulutunuzda.",
			Upstream: "Nextcloud'un yayımladığı nextcloud-35.0.4.tar.bz2.sha256 dosyasındaki değerle aynı; Nextcloud'un sürüm üzerindeki imzası 2026-12-16 tarihinde yayımladığı anahtarla doğrulandı",
			Risk:     "Kullanıcıların dosyalarını barındırır: veri klasörü sitenin herkese açık klasörünün dışında tutulur. Arka plan görevlerini (cron) ayarlayın ve Nextcloud'u kendi güncelleyicisiyle güncel tutun.",
		},
	},
	{
		// Drupal 11.5.0, released 2026-12-10, the newest stable release of
		// line 11 (11.5 has security support until August 2027, Drupal 11 until
		// December 2028, by its release page). SHA-256
		// f2138ac02cbb90ef705990338b465cd6b35f418f974fb8fc9de1b8949c2e6b85,
		// computed on 2026-12-16 from the official download and equal to the
		// SHA-256 on drupal.org/project/drupal/releases/11.5.0; its MD5 equals the
		// one in updates.drupal.org's release history. Drupal publishes no
		// signature. core/lib/Drupal.php keeps PHP 8.3 as the minimum and the
		// MySQL driver keeps MariaDB 10.6; core/composer.json and system.install
		// ask for the same extensions as 11.4.11; install_drupal() and the
		// installer's form keys the setup uses are unchanged.
		ID: "drupal", Kind: KindPHPSite, Name: "Drupal", Version: "11.5.0",
		License: "GPL-2.0-or-later", Homepage: "https://www.drupal.org",
		Summary: "A content management system for structured sites.",
		Archive: Archive{
			URL:         "https://ftp.drupal.org/files/projects/drupal-11.5.0.tar.gz",
			SHA256:      "f2138ac02cbb90ef705990338b465cd6b35f418f974fb8fc9de1b8949c2e6b85",
			Format:      FormatTarGz,
			StripPrefix: "drupal-11.5.0",
			Markers:     []string{"index.php", "autoload.php", "core/includes/install.core.inc", "vendor/"},
			Upstream:    "equal to the SHA-256 drupal.org publishes on the Drupal 11.5.0 release page, checked on 2026-12-16",
			// 23 MiB archive; 96 MiB in 31,804 entries.
			MaxDownloadBytes: 64 * mib, MaxExtractedBytes: 300 * mib, MaxEntries: 45_000,
		},
		PHPMin:     "8.3",
		Extensions: []string{"dom", "gd", "mbstring", "pdo_mysql", "simplexml", "tokenizer", "xml"},
		Databases:  []string{"mariadb"}, MinDiskMB: 250, Setup: SetupDrupal,
		AdminPath: "/user/login", AdminUser: "admin", ConfigFile: "sites/default/settings.php",
		Nginx: "drupal", UploadMB: 32,
		Risk: "Keep Drupal core and its modules updated; Drupal publishes security releases on Wednesdays.",
		TR: Localized{
			Summary:  "Düzenli yapıda içerik barındıran siteler için içerik yönetim sistemi.",
			Upstream: "drupal.org'un Drupal 11.5.0 sürüm sayfasında yayımladığı SHA-256 değeriyle aynı; 2026-12-16 tarihinde karşılaştırıldı",
			Risk:     "Drupal çekirdeğini ve modüllerini güncel tutun; Drupal güvenlik güncellemelerini çarşamba günleri yayımlar.",
		},
	},
	{
		// Joomla 5.4.12, released 2026-12-01, the newest stable release of
		// line 5 (security fixes only, until 12 October 2027, by Joomla's
		// roadmap; 6.x needs PHP 8.3, see docs/APP-CATALOG.md). SHA-256
		// 4879cf58816eeb9a9018cae4eeb1192b427b212354b1dc6f5b41b9dcd759d471,
		// computed on 2026-12-16 from the official download and equal to the
		// digest GitHub records for the release asset; Joomla publishes no
		// signature for it. libraries/src/Version.php inside says 5.4.12 and
		// index.php keeps PHP 8.1 as the minimum; composer.json asks for the same
		// extensions as 5.4.10.
		ID: "joomla", Kind: KindPHPSite, Name: "Joomla", Version: "5.4.12",
		License: "GPL-2.0-or-later", Homepage: "https://www.joomla.org",
		Summary: "A content management system for sites and portals.",
		Archive: Archive{
			URL:      "https://github.com/joomla/joomla-cms/releases/download/5.4.12/Joomla_5.4.12-Stable-Full_Package.tar.gz",
			SHA256:   "4879cf58816eeb9a9018cae4eeb1192b427b212354b1dc6f5b41b9dcd759d471",
			Format:   FormatTarGz,
			Markers:  []string{"index.php", "installation/joomla.php", "libraries/", "administrator/"},
			Upstream: "equal to the SHA-256 digest GitHub records for the Joomla 5.4.12 release asset, checked on 2026-12-16",
			// 27 MiB archive; 85 MiB in 13,672 entries.
			MaxDownloadBytes: 64 * mib, MaxExtractedBytes: 250 * mib, MaxEntries: 25_000,
		},
		PHPMin:     "8.1",
		Extensions: []string{"dom", "gd", "json", "mbstring", "mysqli", "simplexml", "zip", "zlib"},
		Databases:  []string{"mariadb"}, MinDiskMB: 200, Setup: SetupJoomla,
		AdminPath: "/administrator/", AdminUser: "admin", ConfigFile: "configuration.php",
		Nginx: "joomla", UploadMB: 32,
		Risk: "Keep Joomla and its extensions updated; install extensions only from the Joomla Extensions Directory.",
		TR: Localized{
			Summary:  "Siteler ve portallar için içerik yönetim sistemi.",
			Upstream: "GitHub'ın Joomla 5.4.12 sürüm dosyası için kaydettiği SHA-256 özetiyle aynı; 2026-12-16 tarihinde karşılaştırıldı",
			Risk:     "Joomla'yı ve eklentilerini güncel tutun; eklentileri yalnızca Joomla Extensions Directory'den kurun.",
		},
	},
	{
		// MediaWiki 1.43.14, released 2026-12-15, the newest release of the
		// 1.43 long-term support line (supported until December 2027 by
		// mediawiki.org's version lifecycle page; 1.47 is the newer LTS line).
		// SHA-256 5bd2462ab392cd270db54282dd4f2de76ca71e4e5e5e8830345ea3685cd798e7,
		// computed on 2026-12-16 from the official download; Wikimedia publishes
		// no checksum. The release's .sig signature was verified the same day
		// with "Sam Reed <reedy@wikimedia.org>", key 1D98 867E 8298 2C8F E0AB
		// C25F 9B69 B310 9D3B B7B0 from https://www.mediawiki.org/keys/keys.txt.
		// includes/Defines.php inside says 1.43.14; PHP 8.1 stays the minimum and
		// composer.json asks for the same extensions as 1.43.11.
		ID: "mediawiki", Kind: KindPHPSite, Name: "MediaWiki", Version: "1.43.14",
		License: "GPL-2.0-or-later", Homepage: "https://www.mediawiki.org",
		Summary: "The wiki software behind Wikipedia (long-term support release).",
		Archive: Archive{
			URL:         "https://releases.wikimedia.org/mediawiki/1.43/mediawiki-1.43.14.tar.gz",
			SHA256:      "5bd2462ab392cd270db54282dd4f2de76ca71e4e5e5e8830345ea3685cd798e7",
			Format:      FormatTarGz,
			StripPrefix: "mediawiki-1.43.14",
			Markers:     []string{"index.php", "maintenance/install.php", "includes/", "vendor/"},
			Upstream:    "Wikimedia publishes a GPG signature (.sig), no checksum; the signature was checked with Wikimedia's published key and the SHA-256 taken from the official download on 2026-12-16",
			// 105 MiB archive; 402 MiB in 33,277 entries.
			MaxDownloadBytes: 160 * mib, MaxExtractedBytes: 600 * mib, MaxEntries: 45_000,
		},
		PHPMin:     "8.1",
		Extensions: []string{"ctype", "dom", "fileinfo", "iconv", "intl", "json", "mbstring", "mysqli", "xml"},
		Databases:  []string{"mariadb"}, MinDiskMB: 500, Setup: SetupMediaWiki,
		AdminPath: "/index.php?title=Special:UserLogin", AdminUser: "Admin", ConfigFile: "LocalSettings.php",
		Nginx: "mediawiki", UploadMB: 32,
		Risk: "A wiki is open for anyone to edit by default; decide who may edit in LocalSettings.php before announcing it.",
		TR: Localized{
			Summary:  "Wikipedia'nın da kullandığı viki yazılımı (uzun süreli destek sürümü).",
			Upstream: "Wikimedia sağlama değeri değil, GPG imzası (.sig) yayımlıyor; imza 2026-12-16 tarihinde Wikimedia'nın yayımladığı anahtarla doğrulandı ve SHA-256 özeti aynı gün resmi indirmeden alındı",
			Risk:     "Bir viki varsayılan olarak herkesin düzenlemesine açıktır; siteyi duyurmadan önce kimlerin düzenleyebileceğini LocalSettings.php dosyasında belirleyin.",
		},
	},
	{
		// alpha.118 lab: download.phpbb.com answers 403 to the panel's own
		// User-Agent. CelikPanel does not pretend to be another program, so
		// phpBB waits until its download works for the panel.
		//
		// phpBB 3.3.20, released 2026-12-12, the newest stable release of
		// line 3.3. SHA-256
		// 1121db76343d67749aa12091fdcf75089f5b0b99ab85c5968e70bc5d59d2e297,
		// computed on 2026-12-16 from the official download and equal to
		// phpBB-3.3.20.tar.bz2.sha256; phpBB publishes no signature for it.
		// includes/constants.php inside says 3.3.20; composer.json keeps PHP 7.2
		// and the same extensions as 3.3.19.
		Withheld: "phpBB's download server refuses the panel's downloads",
		ID:       "phpbb", Kind: KindPHPSite, Name: "phpBB", Version: "3.3.20",
		License: "GPL-2.0-only", Homepage: "https://www.phpbb.com",
		Summary: "A discussion forum.",
		Archive: Archive{
			URL:         "https://download.phpbb.com/pub/release/3.3/3.3.20/phpBB-3.3.20.tar.bz2",
			SHA256:      "1121db76343d67749aa12091fdcf75089f5b0b99ab85c5968e70bc5d59d2e297",
			Format:      FormatTarBz2,
			StripPrefix: "phpBB3",
			Markers:     []string{"index.php", "install/phpbbcli.php", "includes/", "vendor/"},
			Upstream:    "equal to phpBB-3.3.20.tar.bz2.sha256 published by phpBB, checked on 2026-12-16",
			// 4 MiB archive; 22 MiB in 4,539 entries.
			MaxDownloadBytes: 32 * mib, MaxExtractedBytes: 100 * mib, MaxEntries: 10_000,
		},
		PHPMin:     "7.2",
		Extensions: []string{"dom", "json", "mbstring", "mysqli", "xml"},
		Databases:  []string{"mariadb"}, MinDiskMB: 64, Setup: SetupPhpBB,
		AdminPath: "/adm/", AdminUser: "admin", ConfigFile: "config.php",
		Nginx: "phpbb", UploadMB: 32,
		Risk: "Forums attract spam: turn on registration questions or e-mail activation before opening registration.",
		TR: Localized{
			Summary:  "Tartışma forumu.",
			Upstream: "phpBB'nin yayımladığı phpBB-3.3.20.tar.bz2.sha256 dosyasındaki değerle aynı; 2026-12-16 tarihinde karşılaştırıldı",
			Risk:     "Forumlar spam çeker: üye kaydını açmadan önce kayıt sorularını ya da e-postayla etkinleştirmeyi açın.",
		},
	},
}
