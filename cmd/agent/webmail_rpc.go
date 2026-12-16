package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/transport"
)

// Roundcube is installed from its OWN official tarball, not a distro package
// (operator, 24 Jul: "if it can't be installed on both distros, don't — a
// webmail that runs on all Linux"). This is the Node.js pattern: a pinned
// version, a pinned SHA-256, an HTTPS download from GitHub verified before
// anything is unpacked. ONE path on every Linux — the distro-specific package
// (apt roundcube / pacman roundcubemail, different layouts) is exactly the
// D-004 trap this avoids. Bumping the version is a two-line change here plus a
// live re-hash, the same discipline as Node.
//
// Roundcube dağıtım paketinden değil KENDİ resmi tarball'ından kurulur
// (operatör, 24 Tem: "her iki sürümde kurulamıyorsa kurma — tüm Linux'ta
// çalışan webmail"). Bu Node.js desenidir: sabitlenmiş sürüm, sabitlenmiş
// SHA-256, açılmadan önce doğrulanan HTTPS indirmesi. Her Linux'ta TEK yol —
// dağıtıma özgü paket (apt roundcube / pacman roundcubemail, farklı yerleşim)
// tam da bunun kaçındığı D-004 tuzağıdır. Sürüm yükseltmek burada iki satır +
// canlı yeniden-hash; Node ile aynı disiplin.
// Bag 1 (16 December 2026): this pin is the FLOOR and the FALLBACK of a fresh
// install, not what it always installs. A fresh install takes the newest
// stable release on the pin's line whose signature verifies with Roundcube's
// signing key (roundcube_install_source.go); it installs this pinned release,
// accepted only with this SHA-256, when that newer release cannot be fetched
// or is refused. 1.6.22 (23 November 2026) is the newest 1.6 release on 16
// December 2026: its detached signature verified with the pinned key (Go's
// verifier and gpg), and this digest was computed from the verified archive.
// An installed tree is updated through UpdateRoundcubeV1. Variables only so
// the disposable-VM evidence can install an older release first.
// Bu sabit sürüm yeni kurulumun ALT SINIRI ve YEDEK YOLUDUR: kurulum, imzası
// Roundcube'un anahtarıyla doğrulanan hattın en yeni kararlı yayınını alır;
// o alınamaz ya da reddedilirse bu sürümü yalnız bu SHA-256 ile kurar.
var (
	roundcubeVersion = "1.6.22"
	roundcubeSHA256  = "09bb4c7f0cf24039e28c73f349d5eb99a1297a423c886230fd8d4e32b091b1c2"
)

const roundcubeMaxSize = 100 << 20

// webmailBaseDir is where the verified tarball is unpacked. It lives under
// /var/lib — NOT /opt/celikpanel — because nginx (running as the web user)
// must traverse into it to serve /webmail/, and /opt/celikpanel is the
// panel's own private tree that the web user cannot enter (caught live:
// nginx stat() failed with "permission denied" on the /opt path). /var/lib
// is the standard home for such served, mutable app data. The production
// mutation target is fixed; tests may reassign this package variable.
// webmailBaseDir, doğrulanmış tarball'ın açıldığı yerdir. /opt/celikpanel
// altında DEĞİL /var/lib altında yaşar; çünkü nginx (web kullanıcısı olarak)
// /webmail/'i sunmak için içine girebilmeli ve /opt/celikpanel, web
// kullanıcısının giremediği panelin özel ağacıdır (canlıda yakalandı: nginx
// /opt yolunda stat() "permission denied" verdi). Böyle sunulan, değişebilir
// uygulama verisinin standart evi /var/lib'dir. Üretim mutation hedefi sabittir.
var webmailBaseDir = "/var/lib/celikpanel-webmail"

func roundcubeInstalled() bool {
	installed, err := roundcubeInstallState()
	return err == nil && installed
}

func roundcubeInstallState() (bool, error) {
	return roundcubeInstallStateAt(webmailBaseDir)
}

func roundcubeInstallStateAt(baseDir string) (bool, error) {
	for _, path := range []string{
		filepath.Join(baseDir, "public_html", "index.php"),
		filepath.Join(baseDir, "config", "config.inc.php"),
		filepath.Join(baseDir, "db", "roundcube.sqlite3"),
	} {
		exists, err := secureMailFileExists(path)
		if err != nil {
			return false, fmt.Errorf("inspect Roundcube installation %s: %w", path, err)
		}
		if !exists {
			return false, nil
		}
	}
	return true, nil
}

// The PHP-FPM socket webmail and the database tools are served from is
// chosen in php_tool_binding.go (alpha.104): the bound version is kept; the
// lexically-last-socket detection that silently moved them is gone. Arch's
// unversioned /run/php-fpm/php-fpm.sock is still found there.
// Web postası ve veritabanı araçlarının PHP-FPM soketi php_tool_binding.go'da
// seçilir; bağlı sürüm korunur.

type InstallRoundcubeResponse = transport.InstallRoundcubeResponse

type WebmailMutationRequest = transport.WebmailMutationRequest

func appendRoundcubeInstallError(resp *InstallRoundcubeResponse, err error) {
	if err == nil {
		return
	}
	if resp.Error == "" {
		resp.Error = err.Error()
		return
	}
	resp.Error = fmt.Sprintf("%s; %v", resp.Error, err)
}

// InstallRoundcube downloads, verifies and configures Roundcube. Idempotent:
// an existing install returns success. On any failure the staging tree is
// discarded so a half-install is never served.
// InstallRoundcube, Roundcube'u indirir, doğrular ve yapılandırır.
// Idempotent: mevcut kurulum başarı döner. Herhangi bir hatada hazırlık ağacı
// atılır; yarım kurulum asla sunulmaz.
func (a *Agent) InstallRoundcube(req *WebmailMutationRequest, resp *InstallRoundcubeResponse) error {
	*resp = InstallRoundcubeResponse{}
	if req == nil {
		resp.Error = "missing request"
		return nil
	}
	ctx, finishStep, err := a.requiredServiceMutationStep(
		req.ServiceMutationBinding,
		newServiceMutationStepClaim(serviceMutationStepInstallRoundcube, "roundcube", "", "install"),
	)
	if err != nil {
		*resp = InstallRoundcubeResponse{Error: err.Error()}
		return nil
	}
	defer finishStep()
	a.installRoundcubeWith(ctx, resp)
	return nil
}

// installRoundcubeWith is InstallRoundcube's work under its held mutation
// step (alpha.104 review: the disposable-VM evidence calls it directly).
// installRoundcubeWith, InstallRoundcube'un tutulan adım altındaki işidir.
func (a *Agent) installRoundcubeWith(ctx context.Context, resp *InstallRoundcubeResponse) {
	if err := ensureRoundcubeLifecycleSupported(); err != nil {
		resp.Error = err.Error()
		return
	}
	if err := secureMkdirAll(filepath.Dir(webmailBaseDir), 0o755); err != nil {
		resp.Error = err.Error()
		return
	}
	if err := reconcileRoundcubeArtifacts(webmailBaseDir, ""); err != nil {
		resp.Error = fmt.Sprintf("reconcile Roundcube install artifacts: %v", err)
		return
	}
	installed, err := roundcubeInstallState()
	if err != nil {
		resp.Error = err.Error()
		return
	}
	// PHP-FPM presence is the socket's existence — portable across distros,
	// unlike the /etc/php version read. phpVer may still be "" on Arch and
	// that is fine: it is only used to name Debian's per-version extension
	// packages, while Arch's extension packages are unversioned.
	// PHP-FPM varlığı soketin varlığıdır — /etc/php sürüm okumasının aksine
	// dağıtımlar arası taşınabilir. phpVer Arch'ta yine "" olabilir ve bu
	// sorun değil: yalnız Debian'ın sürüm-başına uzantı paketlerini adlandırmak
	// için kullanılır, Arch'ın uzantı paketleri sürümsüzdür.
	// alpha.104: the PHP version Roundcube's extensions are prepared for is
	// the version webmail is bound to (or will be bound to by
	// ConfigureWebmail), not the newest one: the same choice as
	// ConfigureWebmail makes.
	// Roundcube uzantıları, web postasının bağlı olduğu (ya da bağlanacağı)
	// PHP sürümü için hazırlanır; en yenisi için değil.
	fpmSocket, err := phpToolSocket(phpToolWebmail, phpToolStateFor(phpToolWebmail).Socket)
	if err != nil {
		resp.Error = err.Error()
		return
	}
	phpVer := resolvedSocketVersion(fpmSocket)
	if phpVer == "" && detectPkgFamily() == "apt" {
		phpVer = services.DetectInstalledPHPVersion()
	}
	if err := a.ensureRoundcubePHPDependencies(ctx, phpVer); err != nil {
		resp.Error = fmt.Sprintf("PHP extensions required by Roundcube could not be prepared: %v", err)
		return
	}
	if installed {
		resp.Installed = true
		resp.Version = roundcubeInstalledVersion()
		return
	}

	stage, err := createRoundcubeInstallStage(webmailBaseDir)
	if err != nil {
		resp.Error = err.Error()
		return
	}
	defer func() {
		if _, err := retireRoundcubeTree(stage); err != nil {
			appendRoundcubeInstallError(resp, fmt.Errorf("clean Roundcube staging tree: %w", err))
		}
	}()
	tmp, err := os.CreateTemp(stage, "rc-dl-*")
	if err != nil {
		resp.Error = err.Error()
		return
	}
	tmpClosed := false
	defer func() {
		if !tmpClosed {
			appendRoundcubeInstallError(resp, tmp.Close())
		}
		if err := os.Remove(tmp.Name()); err != nil && !errors.Is(err, os.ErrNotExist) {
			appendRoundcubeInstallError(resp, fmt.Errorf("remove Roundcube download: %w", err))
		}
	}()

	// Bag 1 (16 December 2026): the newest signed release on the pin's line,
	// or the pinned release with its pinned checksum
	// (roundcube_install_source.go). Hattın imzalı en yeni yayını ya da
	// sabitlenmiş özetiyle sabitlenmiş yayın.
	version, err := fetchRoundcubeInstallArchive(ctx, roundcubeInstallSource(), tmp)
	if err != nil {
		resp.Error = err.Error()
		return
	}

	// Extract to a staging dir, then move into place — a half-extracted tree
	// must never look installed (Node pattern).
	// Hazırlık dizinine aç, sonra yerine taşı — yarım açılmış ağaç asla kurulu
	// görünmemeli (Node deseni).
	if err := tmp.Sync(); err != nil {
		resp.Error = fmt.Sprintf("sync verified download: %v", err)
		return
	}
	closeErr := tmp.Close()
	tmpClosed = true
	if closeErr != nil {
		resp.Error = fmt.Sprintf("close verified download: %v", closeErr)
		return
	}
	if out, err := serviceMutationCommand(ctx, "tar", "-xzf", tmp.Name(), "-C", stage, "--strip-components=1").CombinedOutput(); err != nil {
		resp.Error = fmt.Sprintf("extract failed: %v: %s", err, string(out))
		return
	}
	if err := os.Remove(tmp.Name()); err != nil {
		resp.Error = fmt.Sprintf("remove verified Roundcube download: %v", err)
		return
	}
	// The unpacked tree must say it is the release that was verified; the
	// version reported is the tree's own. Açılan ağaç doğrulanan yayın
	// olduğunu söylemeli; bildirilen sürüm ağacın kendi cevabıdır.
	if got := roundcubeTreeVersion(stage); got != version {
		resp.Error = fmt.Sprintf("the unpacked Roundcube says it is %q, not %s; nothing was installed", got, version)
		return
	}
	resp.Version = version

	if err := writeRoundcubeConfig(stage, phpVer); err != nil {
		resp.Error = err.Error()
		return
	}
	// Build the database and apply permissions inside the staging tree. The
	// generated config points at the final database path, while the schema
	// loader below explicitly opens the staging database. The final rename
	// therefore publishes a complete tree in one step.
	// Veritabanını ve izinleri hazırlık ağacında tamamla. Üretilen yapılandırma
	// son veritabanı yolunu gösterirken aşağıdaki şema yükleyici hazırlık
	// veritabanını açıkça kullanır. Böylece son rename yalnızca tam ağacı yayınlar.
	// Load the schema straight from Roundcube's SQL file, once. Its own
	// initdb.sh re-runs the CREATE block a second time and exits non-zero on
	// the resulting "table already exists" even though the 17 tables were
	// created correctly (verified live) — trusting that exit code would fail a
	// good install. A single PDO exec of sqlite.initial.sql is deterministic.
	// The DB lives in a dedicated db/ subdir because SQLite must WRITE a
	// journal next to the file, so the file's directory — not just the file —
	// has to be group-writable.
	// Şemayı Roundcube'un SQL dosyasından doğrudan, bir kez yükle. Kendi
	// initdb.sh'ı CREATE bloğunu ikinci kez koşturup oluşan "table already
	// exists" ile sıfırdan farklı çıkış verir — 17 tablo doğru oluşmuş olsa da
	// (canlıda doğrulandı); o çıkış koduna güvenmek iyi bir kurulumu bozardı.
	// sqlite.initial.sql'in tek PDO exec'i belirlenimcidir. DB, adanmış bir
	// db/ alt dizininde yaşar çünkü SQLite dosyanın yanına journal YAZMALIDIR;
	// yani yalnız dosya değil, dosyanın dizini de grup-yazılabilir olmalı.
	dbDir := filepath.Join(stage, "db")
	if err := secureMkdirAll(dbDir, 0o775); err != nil {
		resp.Error = err.Error()
		return
	}
	initSQL := filepath.Join(stage, "SQL", "sqlite.initial.sql")
	dbPath := filepath.Join(dbDir, "roundcube.sqlite3")
	phpLoad := fmt.Sprintf(
		`$db=new PDO("sqlite:%s"); $db->exec(file_get_contents("%s")); $n=$db->query("SELECT COUNT(*) FROM sqlite_master WHERE type='table'")->fetchColumn(); if($n<10){fwrite(STDERR,"only $n tables");exit(1);}`,
		dbPath, initSQL)
	if out, err := serviceMutationCommand(ctx, "php", "-r", phpLoad).CombinedOutput(); err != nil {
		resp.Error = fmt.Sprintf("db init failed: %v: %s", err, firstLine(string(out)))
		return
	}

	// The FPM pool that serves /webmail/ must READ the tree and WRITE the db
	// dir (sqlite + its journal), temp and logs. The staging tree is given to
	// the web group, exactly those three dirs group-writable — never world;
	// since S4 R1 ConfigureWebmail then gives it to webmail's own account
	// (php_tool_pool.go), whose pool serves it.
	// /webmail/'i sunan FPM havuzu (varsayılan www havuzu) ağacı OKUMALI ve db
	// dizinine (sqlite + journal'ı), temp'e ve logs'a YAZMALIDIR. Ağacı web
	// grubuna ver; tam o üç dizini grup-yazılabilir yap — asla herkese değil.
	grp := webServerGroup()
	if grp == "" {
		resp.Error = "web server group could not be detected"
		return
	}
	if err := applyRoundcubePermissions(ctx, stage, dbPath, grp, runServiceMutationCombinedOutput); err != nil {
		resp.Error = err.Error()
		return
	}
	installed, err = roundcubeInstallStateAt(stage)
	if err != nil {
		resp.Error = err.Error()
		return
	}
	if !installed {
		resp.Error = "Roundcube staging tree is incomplete after installation"
		return
	}
	if err := publishRoundcubeStage(stage, webmailBaseDir); err != nil {
		resp.Error = err.Error()
		return
	}

	// Not on the host before: its proof may try another PHP (alpha.105).
	resp.FirstInstall = true
	resp.Installed = true
}

type webmailCommandRunner func(context.Context, string, ...string) ([]byte, error)

func applyRoundcubePermissions(
	ctx context.Context,
	baseDir string,
	dbPath string,
	groupName string,
	run webmailCommandRunner,
) error {
	if groupName == "" {
		return fmt.Errorf("web server group is required")
	}
	if run == nil {
		return fmt.Errorf("webmail command runner is required")
	}
	group, err := user.LookupGroup(groupName)
	if err != nil {
		return fmt.Errorf("look up web server group %q: %w", groupName, err)
	}
	gid, err := strconv.Atoi(group.Gid)
	if err != nil {
		return fmt.Errorf("parse web server group id %q: %w", group.Gid, err)
	}
	baseDir, err = validateRoundcubeTreePath(baseDir)
	if err != nil {
		return err
	}
	info, err := os.Lstat(baseDir)
	if err != nil {
		return fmt.Errorf("inspect Roundcube tree: %w", err)
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		return fmt.Errorf("Roundcube tree is not a real directory: %s", baseDir)
	}
	out, err := run(ctx, "chown", "-R", "root:"+groupName, "--", baseDir)
	if err != nil {
		return fmt.Errorf("set Roundcube tree ownership: %s", commandFailureDetail("chown", out, err))
	}
	if err := secureSetMailDirectoryMetadata(baseDir, 0o750, 0, gid); err != nil {
		return err
	}
	for _, name := range []string{"db", "temp", "logs"} {
		path := filepath.Join(baseDir, name)
		if err := secureSetMailDirectoryMetadata(path, 0o770, 0, gid); err != nil {
			return fmt.Errorf("secure Roundcube %s directory: %w", name, err)
		}
	}
	if err := secureSetMailFileMetadata(
		filepath.Join(baseDir, "config", "config.inc.php"),
		0o640,
		0,
		gid,
	); err != nil {
		return fmt.Errorf("secure Roundcube configuration: %w", err)
	}
	if err := secureSetMailFileMetadata(dbPath, 0o660, 0, gid); err != nil {
		return fmt.Errorf("secure Roundcube database: %w", err)
	}
	return nil
}

// writeRoundcubeConfig writes a minimal working config: a random des_key, an
// on-disk SQLite store (no database server to provision — the whole point of
// picking SQLite for a per-server webmail), and localhost IMAP/SMTP so it
// talks to the Dovecot/Postfix this panel installs.
// writeRoundcubeConfig, çalışan asgari bir config yazar: rastgele des_key,
// diskte SQLite deposu (kurulacak veritabanı sunucusu yok — sunucu-başı
// webmail için SQLite seçmenin bütün amacı) ve bu panelin kurduğu
// Dovecot/Postfix'e konuşması için localhost IMAP/SMTP.
func writeRoundcubeConfig(root, phpVer string) error {
	key := make([]byte, 18)
	if _, err := rand.Read(key); err != nil {
		return fmt.Errorf("des_key: %v", err)
	}
	// The DB lives in db/ (a group-writable subdir) so SQLite can write its
	// journal beside the file. / DB db/ içinde yaşar (grup-yazılabilir alt
	// dizin) ki SQLite journal'ını dosyanın yanına yazabilsin.
	conf := renderRoundcubeConfig(hex.EncodeToString(key))
	// The staging tree's config path (moved into place with the tree).
	// Hazırlık ağacının config yolu (ağaçla birlikte yerine taşınır).
	return secureWriteConfig(filepath.Join(root, "config", "config.inc.php"), []byte(conf), 0o640)
}

// renderRoundcubeConfig is CelikPanel's form of Roundcube's configuration
// with its des_key (alpha.110: read back to recognise CelikPanel's form).
// alpha.145: mail is sent with encryption (roundcubeSMTPSettings,
// webmail_sending.go); the earlier text is legacyRenderRoundcubeConfig.
func renderRoundcubeConfig(desKey string) string {
	dbPath := filepath.Join(webmailBaseDir, "db", "roundcube.sqlite3")
	return fmt.Sprintf(`<?php
// Managed by CelikPanel. Roundcube installed from the official tarball (D-004:
// one path on every Linux). SQLite store, IMAP and SMTP on this server.
$config = [];
$config['db_dsnw'] = 'sqlite:///%s?mode=0664';
$config['imap_host'] = 'localhost:143';
%s$config['support_url'] = '';
$config['des_key'] = '%s';
$config['product_name'] = 'CelikPanel Webmail';
$config['plugins'] = ['archive', 'zipdownload'];
$config['skin'] = 'elastic';
$config['enable_installer'] = false;
`, dbPath, roundcubeSMTPSettings, desKey)
}

// roundcubeAddressSettings are CelikPanel's lines for webmail on its own
// address (alpha.110): Roundcube treats every request as HTTPS (secure
// cookies even behind a proxy) and its session cookie is never sent with a
// request another site starts. IMAP and SMTP stay on this server.
const roundcubeAddressSettings = `// CelikPanel: webmail on its own address (begin)
$config['use_https'] = true;
$config['session_samesite'] = 'Strict';
// CelikPanel: webmail on its own address (end)
`

var roundcubeDesKeyLine = regexp.MustCompile(`(?m)^\$config\['des_key'\] = '([0-9a-f]{36})';$`)

// setRoundcubeAddressSettings adds (enabled) or removes CelikPanel's lines
// for the address, only when the configuration is exactly CelikPanel's form
// (with or without them): "applied", "unchanged" or "owner_edited". The
// file's mode and owner are kept. alpha.145: CelikPanel's earlier text is
// still its own and is written in the current form at the same time.
func setRoundcubeAddressSettings(enabled bool) (string, error) {
	path := roundcubeConfigPath()
	snapshot, err := snapshotMailFile(path)
	if err != nil {
		return "", err
	}
	if !snapshot.exists {
		return "", fmt.Errorf("%s is missing", path)
	}
	form, managed := parseRoundcubeConfigForm(string(snapshot.content))
	if !managed {
		return "owner_edited", nil
	}
	state := "unchanged"
	if enabled {
		state = "applied"
	}
	if form.current && form.withAddress == enabled {
		return state, nil
	}
	form.withAddress = enabled
	if err := writeRoundcubeConfigKeeping(snapshot, form.render()); err != nil {
		return "", err
	}
	return state, nil
}

// writeRoundcubeConfigKeeping writes next over the configuration a snapshot
// read, with the file's mode and owner kept. alpha.145 (review of PR #357,
// finding 4): the new file gets its final owner and mode BEFORE it is renamed
// into place, in one step, so there is no moment in which PHP-FPM cannot read
// webmail's configuration (a file the Agent creates is group celikpanel).
// secureWriteConfig already gave the new file the replaced file's owner and
// mode before the rename; the owner is now named explicitly from the
// snapshot and the second change of owner after the rename is gone. A failed
// write leaves the previous file as it was.
func writeRoundcubeConfigKeeping(snapshot mailFileSnapshot, next string) error {
	if snapshot.uid < 0 || snapshot.gid < 0 {
		return fmt.Errorf("%s: its owner could not be read", snapshot.path)
	}
	return roundcubeConfigPublish(snapshot.path, []byte(next), snapshot.mode, uint32(snapshot.uid), uint32(snapshot.gid))
}

// roundcubeConfigPublish publishes Roundcube's configuration owned by
// uid:gid (a test seam).
var roundcubeConfigPublish = secureWriteConfigOwnedBy

const roundcubePHPCapabilityProbe = "$missing=[];if(!function_exists('mb_internal_encoding')){$missing[]='mbstring';}if(!class_exists('DOMDocument')){$missing[]='dom';}if(!extension_loaded('intl')){$missing[]='intl';}if(!class_exists('PDO')||!in_array('sqlite',PDO::getAvailableDrivers(),true)){$missing[]='pdo_sqlite';}if(!class_exists('ZipArchive')){$missing[]='zip';}echo count($missing)===0?'ok':'missing:'.implode(',',$missing);"
const pacmanRoundcubePHPConfigFile = "celikpanel-sqlite.ini"
const pacmanRoundcubePHPConfig = "# Managed by CelikPanel for Roundcube.\nextension=intl\nextension=pdo_sqlite\nextension=sqlite3\nextension=zip\n"

var roundcubePHPCapabilities = []string{"mbstring", "dom", "intl", "pdo_sqlite", "zip"}

type roundcubePHPDependencyOps struct {
	probe        func(context.Context) ([]string, error)
	install      func(context.Context, string, []string) (string, error)
	enablePacman func() error
	reload       func(context.Context, string) ([]byte, error)
}

// inspectRoundcubePHPCapabilities asks PHP for the capabilities Roundcube and
// its enabled zipdownload plugin actually use. A package can be installed but
// disabled, so package presence alone is not a readiness check.
func inspectRoundcubePHPCapabilities(ctx context.Context) ([]string, error) {
	return inspectRoundcubePHPCapabilitiesWith(ctx, "php")
}

// inspectRoundcubePHPCapabilitiesWith asks one PHP command (php8.4 for the
// version webmail runs on, alpha.104) rather than whatever "php" points at.
func inspectRoundcubePHPCapabilitiesWith(ctx context.Context, php string) ([]string, error) {
	out, err := serviceMutationCommand(ctx, php, "-r", roundcubePHPCapabilityProbe).Output()
	if err != nil {
		return nil, fmt.Errorf("inspect PHP capabilities: %w", err)
	}
	result := strings.TrimSpace(string(out))
	if result == "ok" {
		return nil, nil
	}
	if !strings.HasPrefix(result, "missing:") {
		return nil, fmt.Errorf("inspect PHP capabilities returned an invalid result")
	}
	payload := strings.TrimPrefix(result, "missing:")
	if payload == "" {
		return nil, fmt.Errorf("inspect PHP capabilities returned an empty result")
	}
	missing := strings.Split(payload, ",")
	known := make(map[string]bool, len(roundcubePHPCapabilities))
	for _, capability := range roundcubePHPCapabilities {
		known[capability] = true
	}
	seen := make(map[string]bool, len(missing))
	for _, capability := range missing {
		if !known[capability] || seen[capability] {
			return nil, fmt.Errorf("inspect PHP capabilities returned an invalid capability")
		}
		seen[capability] = true
	}
	return missing, nil
}

func roundcubePHPExtensionPackages(family, phpVer string, missing []string) ([]string, error) {
	if len(missing) == 0 {
		return nil, nil
	}
	switch family {
	case "apt":
		if phpVer == "" {
			return nil, fmt.Errorf("PHP version could not be detected")
		}
		suffixes := map[string]string{
			"mbstring":   "mbstring",
			"dom":        "xml",
			"intl":       "intl",
			"pdo_sqlite": "sqlite3",
			"zip":        "zip",
		}
		packages := make([]string, 0, len(missing))
		for _, capability := range missing {
			suffix, ok := suffixes[capability]
			if !ok {
				return nil, fmt.Errorf("unsupported PHP capability %q", capability)
			}
			packages = append(packages, fmt.Sprintf("php%s-%s", phpVer, suffix))
		}
		return packages, nil
	case "dnf":
		// RHEL/Fedora PHP streams expose unversioned subpackage names. The
		// enabled stream selects the ABI-compatible build; embedding phpVer in
		// the RPM name would produce Debian-style names that do not exist.
		names := map[string]string{
			"mbstring":   "php-mbstring",
			"dom":        "php-xml",
			"intl":       "php-intl",
			"pdo_sqlite": "php-pdo",
			"zip":        "php-pecl-zip",
		}
		packages := make([]string, 0, len(missing))
		for _, capability := range missing {
			name, ok := names[capability]
			if !ok {
				return nil, fmt.Errorf("unsupported PHP capability %q", capability)
			}
			packages = append(packages, name)
		}
		return packages, nil
	case "pacman":
		packages := make([]string, 0, 1)
		for _, capability := range missing {
			switch capability {
			case "pdo_sqlite":
				packages = append(packages, "php-sqlite")
			case "mbstring", "dom", "intl", "zip":
				// These capabilities ship in Arch's main php package. intl
				// and zip are enabled below; mbstring and DOM are built in.
			default:
				return nil, fmt.Errorf("unsupported PHP capability %q", capability)
			}
		}
		return packages, nil
	default:
		return nil, fmt.Errorf("unsupported package manager for this distro")
	}
}

// pacmanRoundcubePHPConfigWithout drops the extension lines another ini file
// already enables.
func pacmanRoundcubePHPConfigWithout(enabled map[string]bool) string {
	var b strings.Builder
	for _, line := range strings.SplitAfter(pacmanRoundcubePHPConfig, "\n") {
		if module, ok := strings.CutPrefix(strings.TrimSpace(line), "extension="); ok && enabled[module] {
			continue
		}
		b.WriteString(line)
	}
	return b.String()
}

// pacmanPHPEnabledElsewhere reads the uncommented extension= lines of
// php.ini (in etcDir) and of every conf.d ini file except CelikPanel's own.
func pacmanPHPEnabledElsewhere(etcDir, confDir, ownFile string) map[string]bool {
	files := []string{filepath.Join(etcDir, "php.ini")}
	if entries, err := os.ReadDir(confDir); err == nil {
		for _, entry := range entries {
			if entry.Name() != ownFile && strings.HasSuffix(entry.Name(), ".ini") {
				files = append(files, filepath.Join(confDir, entry.Name()))
			}
		}
	}
	enabled := map[string]bool{}
	for _, path := range files {
		data, err := os.ReadFile(path)
		if err != nil || len(data) > 4<<20 {
			continue
		}
		for _, line := range strings.Split(string(data), "\n") {
			value, ok := strings.CutPrefix(strings.TrimSpace(line), "extension")
			if !ok {
				continue
			}
			value = strings.TrimSpace(value)
			if module, ok := strings.CutPrefix(value, "="); ok {
				module = strings.Trim(strings.TrimSpace(module), `"'`)
				module = strings.TrimSuffix(strings.TrimPrefix(module, "php_"), ".so")
				enabled[module] = true
			}
		}
	}
	return enabled
}

func enablePacmanRoundcubePHPExtensions() error {
	for _, dir := range []string{"/etc/php/conf.d", "/etc/php8/conf.d", "/etc/php/php.d"} {
		fi, err := os.Lstat(dir)
		if err != nil || fi.Mode()&os.ModeSymlink != 0 || !fi.IsDir() {
			continue
		}
		// Only the modules no other PHP ini file enables: Arch's php.ini
		// already enables zip, and loading it twice printed "Module zip is
		// already loaded" on every PHP start (Arch VM, 2026-10-30).
		elsewhere := pacmanPHPEnabledElsewhere(filepath.Dir(dir), dir, pacmanRoundcubePHPConfigFile)
		if err := secureWriteConfig(
			// Keep the previous SQLite-only managed filename so an upgrade
			// replaces that drop-in instead of loading SQLite twice.
			filepath.Join(dir, pacmanRoundcubePHPConfigFile),
			[]byte(pacmanRoundcubePHPConfigWithout(elsewhere)),
			0o644,
		); err != nil {
			return fmt.Errorf("enable PHP extensions for Roundcube: %w", err)
		}
		return nil
	}
	return fmt.Errorf("PHP configuration directory could not be found")
}

func ensureRoundcubePHPDependenciesWithOps(
	ctx context.Context,
	family string,
	phpVer string,
	ops roundcubePHPDependencyOps,
) error {
	if ops.probe == nil || ops.install == nil || ops.enablePacman == nil || ops.reload == nil {
		return fmt.Errorf("PHP dependency operations are incomplete")
	}
	missing, err := ops.probe(ctx)
	if err != nil {
		return err
	}
	if len(missing) == 0 {
		return nil
	}
	packages, err := roundcubePHPExtensionPackages(family, phpVer, missing)
	if err != nil {
		return err
	}
	if len(packages) > 0 {
		if _, err := ops.install(ctx, family, packages); err != nil {
			return fmt.Errorf("install PHP extensions for Roundcube: %w", err)
		}
	}
	if family == "pacman" {
		if err := ops.enablePacman(); err != nil {
			return err
		}
	}
	unit := "php-fpm"
	if family == "apt" {
		unit = "php" + phpVer + "-fpm"
	}
	if out, err := ops.reload(ctx, unit); err != nil {
		return fmt.Errorf("PHP-FPM reload failed: %s", commandFailureDetail("systemctl reload", out, err))
	}
	missing, err = ops.probe(ctx)
	if err != nil {
		return err
	}
	if len(missing) > 0 {
		return fmt.Errorf(
			"PHP extensions are installed but Roundcube capabilities are still unavailable: %s",
			strings.Join(missing, ", "),
		)
	}
	return nil
}

func (a *Agent) ensureRoundcubePHPDependencies(ctx context.Context, phpVer string) error {
	return ensureRoundcubePHPDependenciesWithOps(
		ctx,
		detectPkgFamily(),
		phpVer,
		roundcubePHPDependencyOps{
			probe: func(ctx context.Context) ([]string, error) {
				return inspectRoundcubePHPCapabilitiesWith(ctx, phpCLIForVersion(phpVer))
			},
			install:      installPackagesContext,
			enablePacman: enablePacmanRoundcubePHPExtensions,
			reload: func(ctx context.Context, unit string) ([]byte, error) {
				return runServiceMutationCombinedOutput(ctx, "systemctl", "reload", unit)
			},
		},
	)
}

type RemoveRoundcubeResponse = transport.RemoveRoundcubeResponse

type roundcubeRetirementResult struct {
	Removed         bool
	MutationApplied bool
}

// RemoveRoundcube deletes the whole webmail tree — the fixed base dir means
// there is nothing else it could delete. Idempotent.
// RemoveRoundcube tüm webmail ağacını siler — sabit taban dizini, silebileceği
// başka bir şey olmadığı anlamına gelir. Idempotenttir.
func (a *Agent) RemoveRoundcube(req *WebmailMutationRequest, resp *RemoveRoundcubeResponse) error {
	*resp = RemoveRoundcubeResponse{}
	if req == nil {
		resp.Error = "missing request"
		return nil
	}
	_, finishStep, err := a.requiredServiceMutationStep(
		req.ServiceMutationBinding,
		newServiceMutationStepClaim(serviceMutationStepRemoveRoundcube, "roundcube", "", "remove"),
	)
	if err != nil {
		*resp = RemoveRoundcubeResponse{Error: err.Error()}
		return nil
	}
	defer finishStep()
	result, err := retireRoundcubeTree(webmailBaseDir)
	if err == nil {
		removeWebmailLocalServerPending()
	}
	resp.Removed = result.Removed
	resp.MutationApplied = result.MutationApplied
	if err != nil {
		resp.Error = err.Error()
		return nil
	}
	return nil
}

// Serving Roundcube webmail. Unlike the database tools (admin-only, behind a
// panel session), webmail is for END USERS: a customer with only a mailbox —
// no panel account — signs in with their email credentials. So the panel
// fronts it at a PUBLIC /webmail/ path (Roundcube's own login is the auth),
// and the agent serves it only on a root-bound Unix socket. The split from the
// TCP-based db-tools server is deliberate: different audience, different
// access rule, so a change to one can never widen the other.
//
// Roundcube webmail sunumu. Veritabanı araçlarının (yalnız-admin, panel
// oturumu arkasında) aksine webmail SON KULLANICI içindir: yalnız posta
// kutusu olan bir müşteri — panel hesabı olmadan — e-posta bilgileriyle girer.
// Bu yüzden panel onu PUBLIC bir /webmail/ yolunda önler (kimlik doğrulama
// Roundcube'un kendi girişidir) ve agent onu yalnız root'un bağlayabildiği
// Unix socket'te sunar. db-araçlarının TCP sunucusundan ayrı olması
// bilinçlidir: farklı kitle, farklı erişim kuralı; birine yapılan değişiklik
// diğerini asla genişletemez.

const (
	webmailConfPath = "/etc/nginx/conf.d/celikpanel-webmail.conf"
)

var webmailSetConfigMetadata = secureSetMailFileMetadata

func webmailSocketPathForNginx() (string, error) {
	return validateWebmailSocketPath(transport.WebmailSocketPath())
}

func validateWebmailSocketPath(path string) (string, error) {
	if !filepath.IsAbs(path) || filepath.Clean(path) != path ||
		len(path) > 100 || filepath.Ext(path) != ".sock" {
		return "", fmt.Errorf("invalid webmail socket path")
	}
	for _, r := range path {
		if !(r == '/' || r == '-' || r == '_' || r == '.' ||
			(r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') ||
			(r >= '0' && r <= '9')) {
			return "", fmt.Errorf("invalid webmail socket path")
		}
	}
	return path, nil
}

func webmailConfigMetadataIdentity(path string) (int, int) {
	if path == webmailConfPath || (filepath.Dir(path) == "/etc/nginx/conf.d" && strings.HasPrefix(filepath.Base(path), webmailAddressConfPrefix)) {
		return 0, 0
	}
	return -1, -1
}

func removeInactiveWebmailSocket() error {
	return removeInactiveWebmailSocketAt(transport.WebmailSocketPath())
}

func removeInactiveWebmailSocketAt(path string) error {
	path, err := validateWebmailSocketPath(path)
	if err != nil {
		return err
	}
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("inspect inactive webmail socket: %w", err)
	}
	if info.Mode()&os.ModeSocket == 0 {
		return fmt.Errorf("refuse to remove non-socket webmail path")
	}
	if err := os.Remove(path); err != nil {
		return fmt.Errorf("remove inactive webmail socket: %w", err)
	}
	return nil
}

func applyWebmailNginxMutation(
	ctx context.Context,
	path string,
	content []byte,
	present bool,
	run webmailCommandRunner,
) error {
	if run == nil {
		return fmt.Errorf("webmail command runner is required")
	}
	snapshot, err := snapshotMailFile(path)
	if err != nil {
		return fmt.Errorf("snapshot webmail nginx configuration: %w", err)
	}

	rollback := func(cause error, restoreRuntime bool) error {
		var rollbackErrs []error
		// The put-back's test and reload run detached from the caller's
		// cancellation (alpha.147 review): a write cut after nginx reloaded
		// still reloads the file it puts back.
		undoCtx, cancel := detachedUndoContext(ctx)
		defer cancel()
		if err := restoreMailFile(snapshot); err != nil {
			rollbackErrs = append(rollbackErrs, err)
		} else if restoreRuntime {
			if out, err := run(undoCtx, "nginx", "-t"); err != nil {
				rollbackErrs = append(rollbackErrs, fmt.Errorf(
					"validate restored nginx configuration: %s",
					commandFailureDetail("nginx -t", out, err),
				))
			} else if out, err := run(undoCtx, "systemctl", "reload", "nginx"); err != nil {
				rollbackErrs = append(rollbackErrs, fmt.Errorf(
					"reload restored nginx configuration: %s",
					commandFailureDetail("systemctl reload nginx", out, err),
				))
			}
		}
		if len(rollbackErrs) == 0 {
			return cause
		}
		return errors.Join(cause, fmt.Errorf("webmail nginx rollback failed: %w", errors.Join(rollbackErrs...)))
	}

	if present {
		if err := secureWriteConfig(path, content, 0o600); err != nil {
			return rollback(fmt.Errorf("write webmail nginx configuration: %w", err), false)
		}
		// Unit tests and unprivileged development use a private temporary
		// config path and leave its owner unchanged. Production's fixed /etc
		// path is always explicitly reset to root:root.
		uid, gid := webmailConfigMetadataIdentity(path)
		if err := webmailSetConfigMetadata(path, 0o600, uid, gid); err != nil {
			return rollback(fmt.Errorf("secure webmail nginx configuration metadata: %w", err), false)
		}
	} else if snapshot.exists {
		if err := secureRemoveConfig(path); err != nil {
			return rollback(fmt.Errorf("remove webmail nginx configuration: %w", err), false)
		}
	}

	if out, err := run(ctx, "nginx", "-t"); err != nil {
		return rollback(fmt.Errorf(
			"nginx rejected the webmail configuration: %s",
			commandFailureDetail("nginx -t", out, err),
		), false)
	}
	if out, err := run(ctx, "systemctl", "reload", "nginx"); err != nil {
		return rollback(fmt.Errorf(
			"nginx reload failed: %s",
			commandFailureDetail("systemctl reload nginx", out, err),
		), true)
	}
	if !present && path == webmailConfPath {
		if err := removeInactiveWebmailSocket(); err != nil {
			return rollback(err, true)
		}
	}
	return nil
}

// roundcubeRoot is the public entry point inside our own tarball tree. The
// complete tarball's public_html holds index.php with skins/plugins symlinked
// up one level and program/ real; nginx follows the symlinks, so this single
// root serves the whole app.
// roundcubeRoot, kendi tarball ağacımızın içindeki genel giriş noktasıdır.
// Complete tarball'ın public_html'i index.php'yi tutar; skins/plugins bir üst
// düzeye symlink, program/ gerçek dizindir; nginx symlink'leri izler, bu tek
// kök tüm uygulamayı sunar.
func roundcubeRootDir() string { return filepath.Join(webmailBaseDir, "public_html") }

// legacyRenderWebmailNginxConfig is the form alpha.103 and earlier wrote,
// still accepted as CelikPanel's own.
func legacyRenderWebmailNginxConfig(webmailSocket, roundcubeRoot, fpmSocket string) string {
	return fmt.Sprintf(`# Managed by CelikPanel — Roundcube webmail, Unix socket only.
# The panel reverse-proxies /webmail/ here; Roundcube's own login is the auth.
server {
    listen unix:%s;
    server_name _;
    client_max_body_size 25m;

    location /webmail/ {
        alias %s/;
        index index.php;
        try_files $uri $uri/ /webmail/index.php$is_args$args;

        location ~ ^/webmail/(.+\.php)$ {
            alias %s/$1;
            include fastcgi_params;
            fastcgi_param SCRIPT_FILENAME $request_filename;
            fastcgi_pass unix:%s;
        }
    }
}
`, webmailSocket, roundcubeRoot, roundcubeRoot, fpmSocket)
}

// alpha144RenderWebmailNginxConfig is the form alpha.104 to alpha.144 wrote
// (with CelikPanel's PHP check), still accepted as CelikPanel's own: it gave
// out every file of the Roundcube tree as it is and ran every .php in it.
func alpha144RenderWebmailNginxConfig(webmailSocket, roundcubeRoot, fpmSocket string) string {
	return fmt.Sprintf(`# Managed by CelikPanel — Roundcube webmail, Unix socket only.
# The panel reverse-proxies /webmail/ here; Roundcube's own login is the auth.
server {
    listen unix:%s;
    server_name _;
    client_max_body_size 25m;

    location /webmail/ {
        alias %s/;
        index index.php;
        try_files $uri $uri/ /webmail/index.php$is_args$args;

        location ~ ^/webmail/(.+\.php)$ {
            alias %s/$1;
            include fastcgi_params;
            fastcgi_param SCRIPT_FILENAME $request_filename;
            fastcgi_pass unix:%s;
        }
    }
%s}
`, webmailSocket, roundcubeRoot, roundcubeRoot, fpmSocket, phpToolCheckBlock(phpToolWebmail, fpmSocket))
}

// renderWebmailNginxConfig is webmail's local server on its Unix socket.
// alpha.145 (security): nginx makes the socket 0666 under /run, so every
// account of this server can connect to it. Until alpha.144 it gave out every
// file of the Roundcube tree (with the linked plugins and skins folders:
// dot-files, copies, settings) and ran every .php in it. Nothing reaches
// webmail through it but CelikPanel itself: the Panel's readiness check
// (GET /webmail/), and the Agent's proof (CelikPanel's PHP check, GET
// /webmail/ and the style sheet that page names). It now answers exactly
// those: /webmail/ (Roundcube's entry point, the only PHP), style sheets
// under /webmail/skins/ and the PHP check; everything else is not found.
// Webmail's own address (webmail_address.go) is how people use webmail.
func renderWebmailNginxConfig(webmailSocket, roundcubeRoot, fpmSocket string) string {
	return fmt.Sprintf(`# Managed by CelikPanel — Roundcube webmail, Unix socket only.
# It answers only what CelikPanel asks: /webmail/, style sheets under
# /webmail/skins/ and CelikPanel's PHP check; everything else is not found.
server {
    listen unix:%s;
    server_name _;
    client_max_body_size 25m;

    location /webmail/ {
        alias %s/;
        return 404;
    }

    location = /webmail/ {
        alias %s/;
        index index.php;
    }

    # Roundcube's entry point is the only PHP that runs here.
    location = /webmail/index.php {
        alias %s/index.php;
        include fastcgi_params;
        fastcgi_param SCRIPT_FILENAME $request_filename;
        fastcgi_pass unix:%s;
    }

    location ~ ^/webmail/(skins/(?:[\w-][\w.-]*/)+[\w-][\w.-]*\.css)$ {
        alias %s/$1;
    }

    location / {
        return 404;
    }
%s}
`, webmailSocket, roundcubeRoot, roundcubeRoot, roundcubeRoot, fpmSocket, roundcubeRoot, phpToolCheckBlock(phpToolWebmail, fpmSocket))
}

// webmailLocalServerMarker is in every text of the current form: an owner
// who took CelikPanel's text (and added to it) is not named.
const webmailLocalServerMarker = "location = /webmail/index.php {"

type ConfigureWebmailResponse = transport.ConfigureWebmailResponse

// ConfigureWebmail (re)writes the Unix-socket nginx server when Roundcube is
// installed, and removes it when it is not — the mirror of ConfigureDBTools,
// called by the panel after roundcube is installed or uninstalled. Idempotent.
// ConfigureWebmail, Roundcube kuruluyken Unix-socket nginx sunucusunu (yeniden)
// yazar, değilken kaldırır — ConfigureDBTools'un aynası; panel roundcube
// kurulunca/kaldırılınca çağırır. Idempotenttir.
func (a *Agent) ConfigureWebmail(req *WebmailMutationRequest, resp *ConfigureWebmailResponse) error {
	*resp = ConfigureWebmailResponse{}
	if req == nil {
		resp.Error = "missing request"
		return nil
	}
	ctx, finishStep, err := a.requiredServiceMutationStep(
		req.ServiceMutationBinding,
		newServiceMutationStepClaim(serviceMutationStepConfigureWebmail, "roundcube", "", "configure"),
	)
	if err != nil {
		*resp = ConfigureWebmailResponse{Error: err.Error()}
		return nil
	}
	defer finishStep()
	// A read of the side doors waits for the rewrite (S4 R1, fourth fix round).
	sideDoorsMu.Lock()
	defer sideDoorsMu.Unlock()
	a.configureWebmailWith(ctx, resp)
	return nil
}

// configureWebmailWith is ConfigureWebmail's work under its held mutation
// step (alpha.104 review: the disposable-VM evidence calls it directly).
// configureWebmailWith, ConfigureWebmail'in tutulan adım altındaki işidir.
func (a *Agent) configureWebmailWith(ctx context.Context, resp *ConfigureWebmailResponse) {
	if _, err := exec.LookPath("nginx"); err != nil {
		resp.Error = "nginx is not installed"
		return
	}

	// Presence is the entry point's existence — InstallRoundcube renames the
	// tree into place only after a successful build, so a half-install is
	// never served.
	// Varlık, giriş noktasının varlığıdır — InstallRoundcube ağacı yalnız
	// başarılı yapımdan sonra yerine taşır; yarım kurulum asla sunulmaz.
	installed, err := roundcubeInstallState()
	if err != nil {
		resp.Error = err.Error()
		return
	}
	if !installed {
		// alpha.110: webmail's own addresses go with it (their certificates
		// stay with certbot).
		if err := removeAllWebmailAddresses(ctx, runServiceMutationCombinedOutput); err != nil {
			resp.Error = err.Error()
			return
		}
		if err := applyWebmailNginxMutation(
			ctx,
			webmailConfPath,
			nil,
			false,
			runServiceMutationCombinedOutput,
		); err != nil {
			resp.Error = err.Error()
			return
		}
		// alpha.145: CelikPanel's text beside an owner's local server file
		// goes with webmail.
		removeWebmailLocalServerPending()
		// Its own account and pools go with it (S4 R1).
		if err := retireUninstalledPHPTool(ctx, phpToolWebmail); err != nil {
			log.Printf("retire webmail account: %v", err)
		}
		resp.Configured = true
		resp.Present = false
		return
	}
	resp.Present = true

	// Roundcube is PHP: hand .php to the default FPM socket. Detected across
	// distros (Debian /run/php/php<v>-fpm.sock, Arch /run/php-fpm/php-fpm.sock)
	// — never assume the Debian path.
	// Roundcube PHP'dir: .php'yi varsayılan FPM soketine ver. Dağıtımlar arası
	// tespit edilir (Debian /run/php/php<v>-fpm.sock, Arch
	// /run/php-fpm/php-fpm.sock) — Debian yolunu asla varsayma.
	if err := ensurePHPToolCheckScript(); err != nil {
		resp.Error = err.Error()
		return
	}
	// A webmail configuration changed outside CelikPanel is not overwritten.
	if err := refuseOwnerEditedConfig(phpToolWebmailConfPath); err != nil {
		resp.Error = err.Error()
		return
	}
	// alpha.104: webmail stays on the PHP version its configuration names
	// while that version is installed; nothing bound yet → the default PHP.
	// A bound version that is gone leaves the configuration unchanged.
	// Web postası, yapılandırmasının adını verdiği PHP sürümünde kalır.
	webmailState := phpToolStateFor(phpToolWebmail)
	socket, err := phpToolSocket(phpToolWebmail, webmailState.Socket)
	if err != nil {
		resp.Error = err.Error()
		return
	}
	// S4 R1: webmail with nothing bound yet runs under its own account. One
	// that could not get it says so (D-024); when the socket it would be
	// handed to does not exist (that version's stock pool is off), nothing is
	// pointed at it and the answer is a refusal, never a success.
	if own, warning := ownSocketForUnboundTool(ctx, webmailState, socket); warning != "" {
		log.Printf("configure webmail: %s", warning)
		stop, problem := webmailOwnAccountOutcome(socket, warning, pathExists)
		if stop != "" {
			resp.Error = stop
			return
		}
		resp.ToolProblems = append(resp.ToolProblems, problem)
	} else {
		socket = own
	}
	webmailSocket, err := webmailSocketPathForNginx()
	if err != nil {
		resp.Error = err.Error()
		return
	}

	// Path-preserving: the browser path (/webmail/…) and this server's path
	// are identical, so Roundcube's own absolute URLs survive the panel proxy
	// without rewriting — the same trick the db-tools server uses.
	// Yol-koruyan: tarayıcı yolu (/webmail/…) ile bu sunucunun yolu aynıdır;
	// böylece Roundcube'un mutlak URL'leri panel vekilinden yeniden yazım
	// olmadan sağ çıkar — db-araçları sunucusunun kullandığı aynı numara.
	conf := renderWebmailNginxConfig(webmailSocket, roundcubeRootDir(), socket)

	if err := applyWebmailNginxMutation(
		ctx,
		webmailConfPath,
		[]byte(conf),
		true,
		runServiceMutationCombinedOutput,
	); err != nil {
		resp.Error = err.Error()
		return
	}
	// Validate before reload — a broken webmail config must not take the web
	// server (and every customer site) down with it.
	// Yeniden yüklemeden önce doğrula — bozuk bir webmail yapılandırması web
	// sunucusunu (ve tüm müşteri sitelerini) beraberinde düşürmemeli.
	resp.Configured = true
	if version := resolvedSocketVersion(socket); version != "" {
		if err := writePHPToolBinding(phpToolWebmail, version); err != nil {
			log.Printf("record webmail PHP version: %v", err)
		}
	}
	// alpha.110: webmail's own address follows the same PHP-FPM socket.
	if warning := refreshWebmailAddresses(ctx, runServiceMutationCombinedOutput, socket); warning != "" {
		log.Printf("configure webmail: %s", warning)
	}
}

// webmailOwnAccountOutcome: webmail could not be given its own account
// (warning). With the socket it would be handed to missing (that version's
// stock pool is off) the configuration stops with the warning as its
// refusal; otherwise it goes on and the answer carries the problem for the
// screen (S4 R1 fix round, D-024).
func webmailOwnAccountOutcome(socket, warning string, exists func(string) bool) (string, transport.PHPToolProblem) {
	if !exists(socket) {
		return warning, transport.PHPToolProblem{}
	}
	return "", transport.PHPToolProblem{Tool: phpToolWebmail, Version: fpmSocketVersion(socket), Kind: "own_account_failed"}
}
