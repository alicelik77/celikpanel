package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/alicelik/celikpanel/internal/hostingpath"
	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/transport"
)

// EnsureApacheReady (D-055, slice A1a, decision 3) makes an Apache that
// CelikPanel's own install just put on a Debian 13 or Ubuntu 26.04 server
// ready to serve customers' sites, isolated from each other:
//
//   - the event MPM, and exactly the modules the site template needs
//     (apacheReadyModules);
//   - these off, whatever the package turned on: every php* module (mod_php
//     runs every site's PHP as the server's account and switches the server
//     to prefork), mpm_prefork, mpm_worker, mpm_itk, cgi, cgid, status, info,
//     userdir, include, autoindex, negotiation and every dav* module;
//   - these configurations off: every php*-fpm.conf (it hands every .php to
//     the stock www-data pool), serve-cgi-bin, other-vhosts-access-log; the
//     stock site 000-default;
//   - CelikPanel's own configuration (apacheReadyConfName): ServerTokens
//     Prod, ServerSignature Off, TraceEnable Off, no X-Powered-By, nothing of
//     the sites' folder served unless a site's file grants its own folder, and
//     a first port-80 virtual host that answers a name no site has with 403,
//     so an unknown Host never lands on a customer's site.
//
//   - Apache's protected view (apache_link_view.go, fix round 1): the
//     systemd drop-in that starts Apache in its own mount namespace with the
//     sites' folder mounted nosymfollow, the probe link and the
//     configuration that answers 403 everywhere outside the view.
//
//   - alias.conf off (alias.load stays): the package's /icons/ alias would
//     answer on every site instead of the site's own /icons/ folder.
//
// proxy_http is not turned on (nothing of this slice proxies). Every change
// is planned first, from what is there; then made; then `apache2ctl -t`, a
// restart, and the proof that the master and a worker run in the view. A
// refused validation puts every link and file back exactly as it was and
// leaves Apache as it was; a failed restart or proof puts them back and
// stops Apache (ensureApacheReadyAt). Running it again changes nothing and
// restarts nothing.
//
// The D-022 boundary is enforced here, in the Agent (review 1, M1;
// apache_ready_authority.go), not by who calls the step: the step policy
// lets any "service_install" job of "apache" run it
// (service_mutation_step_policy.go), and such a job also runs when Apache
// was there before (a repair). Readiness changes the server only when
// CelikPanel's install record names the installation that is there and what
// is there is the package's own state, or when CelikPanel's own earlier
// readiness is provably there, and then a repair only puts CelikPanel's own
// missing pieces back (fix round 3; apache_ready_authority.go); anything else
// is a coded refusal before any change. A file of the owner in the places it
// changes (a regular file where Debian keeps links, a different
// apacheReadyConfName) is refused before anything is changed.
//
// CelikPanel'in kendi kurduğu Apache'yi sitelere hazırlar: event MPM, şablonun
// gereken modülleri; PHP modülleri, CGI, durum sayfaları, dizin listesi ve
// benzerleri kapalı; sürüm bilgisi gizli; bilinmeyen ad müşteri sitesine
// düşmez. Önce plan, sonra değişiklik, doğrulama ve yeniden yükleme; hata
// olursa her şey olduğu gibi geri konur. İkinci çalıştırma hiçbir şey
// değiştirmez. Önceden kurulu bir Apache'ye dokunulmaz (D-022); bu sınırı
// ajan kendisi uygular.

type EnsureApacheReadyResponse = transport.EnsureApacheReadyResponse

// apacheReadyRoot is Apache's configuration folder (a test seam).
var apacheReadyRoot = "/etc/apache2"

// apacheReadyRunner runs a command and returns its combined output (a test
// seam: the durable step's supervised runner in the Agent).
type apacheReadyRunner func(ctx context.Context, name string, args ...string) ([]byte, error)

var apacheReadyMu sync.Mutex

// apacheReadyModules are the modules the site template needs (and their
// dependencies Debian's a2enmod would turn on): mpm_event; authz_core
// (Require), alias (the challenge path), dir (DirectoryIndex), mime and
// setenvif (ForceType, and ssl's dependencies), socache_shmcb (ssl's session
// cache), ssl, rewrite (www choice, forced HTTPS, front controller, pages),
// headers (HSTS, Retry-After, no X-Powered-By), http2 (Protocols h2), proxy
// and proxy_fcgi (the hand-off of a .php to the site's own pool socket).
var apacheReadyModules = []string{
	"mpm_event", "authz_core", "alias", "dir", "mime", "setenvif", "socache_shmcb",
	"ssl", "rewrite", "headers", "http2", "proxy", "proxy_fcgi",
}

// apacheReadyOffModules are turned off whatever the package turned on; a
// name ending in "*" is every module starting with it.
var apacheReadyOffModules = []string{
	"php*", "mpm_prefork", "mpm_worker", "mpm_itk", "cgi", "cgid", "status", "info",
	"userdir", "include", "autoindex", "negotiation", "dav*",
}

// apacheReadyOffModuleConfs are modules kept on whose own configuration is
// turned off: Debian's alias.conf maps /icons/ to /usr/share/apache2/icons
// on every site, so a site's own /icons/ folder never answered (review 1,
// S1; measured on Debian 13 and Ubuntu 26.04: GET /icons/apache_pb.png 200
// from the package, a site's /icons/own.txt 404). alias.load stays (the
// challenge path needs Alias).
var apacheReadyOffModuleConfs = []string{"alias"}

// apacheReadyOffConfs are the configurations turned off (conf-enabled).
var apacheReadyOffConfs = []string{"php*-fpm", "serve-cgi-bin", "other-vhosts-access-log"}

// apacheReadyOffSites are the stock sites turned off (sites-enabled).
var apacheReadyOffSites = []string{"000-default"}

// apacheReadyConfName is CelikPanel's own configuration in conf-available,
// enabled by its link in conf-enabled. Its name sorts after Debian's
// security.conf, so its ServerTokens and ServerSignature are the last ones
// read; conf-enabled is read before sites-enabled, so its virtual host is
// the first one on port 80.
const apacheReadyConfName = "zz-celikpanel.conf"

const apacheReadyConf = `# Written by CelikPanel when it installed Apache (D-055). CelikPanel's
# sites need these lines; if you change this file, CelikPanel keeps it and
# its readiness step refuses to change anything until it is CelikPanel's text
# again.
# CelikPanel, Apache'yi kurarken yazdi. Siteler bu satirlara dayanir.
ServerTokens Prod
ServerSignature Off
TraceEnable Off
<IfModule headers_module>
    Header always unset X-Powered-By
    Header unset X-Powered-By
</IfModule>

# Nothing of the sites' folder is served unless a site's own file grants its
# own folder; no site's folder reads .htaccess. Links in the sites' folder
# are refused by the kernel in Apache's protected view
# (zz-celikpanel-view.conf).
<Directory /var/www/celikpanel>
    Options None
    AllowOverride None
    Require all denied
</Directory>

# The first virtual host on port 80: a name no site has is answered here
# with 403, never by a customer's site.
<VirtualHost *:80>
    ServerName celikpanel-default.invalid
    <Location "/">
        Require all denied
    </Location>
</VirtualHost>

# The first virtual host on port 443: a name no site has (or no name) is
# answered here with 403 and CelikPanel's own placeholder certificate, made
# on this server for celikpanel-default.invalid, never with a customer's
# certificate or site. Apache cannot refuse the handshake itself.
<IfModule ssl_module>
<VirtualHost *:443>
    ServerName celikpanel-default.invalid
    SSLEngine on
    SSLCertificateFile /etc/apache2/celikpanel-default-https.crt
    SSLCertificateKeyFile /etc/apache2/celikpanel-default-https.key
    <Location "/">
        Require all denied
    </Location>
</VirtualHost>
</IfModule>
`

// The default HTTPS host's placeholder pair (A1b, item 12): made by
// readiness when both files are absent (ECDSA P-256, self-signed, named
// celikpanel-default.invalid; the key 0600); kept when both are there; one
// without the other is a refusal. The names are apacheReadyConf's.
const (
	apacheDefaultHTTPSCertName = "celikpanel-default-https.crt"
	apacheDefaultHTTPSKeyName  = "celikpanel-default-https.key"
)

// apacheReadyOp is one planned change: a link made, a link removed (its
// target kept for the put-back), or CelikPanel's file written.
type apacheReadyOp struct {
	kind    string // "link", "unlink", "write", "mkdir"
	path    string
	target  string      // the link's target (link and unlink)
	content string      // the file's text (write)
	mode    os.FileMode // the folder's mode (mkdir); a written file's (0644 when 0)
	what    string      // the change in words, for the answer
}

// planApacheReady reads what is there and plans the changes; nothing is
// changed. An owner's file where a link is expected, a missing module or a
// changed CelikPanel file is a refusal.
func planApacheReady(root string) ([]apacheReadyOp, bool, error) {
	var ops []apacheReadyOp
	mpmChanged := false
	isMPM := func(name string) bool { return strings.HasPrefix(name, "mpm_") }

	for _, module := range apacheReadyModules {
		available := filepath.Join(root, "mods-available", module+".load")
		if info, err := os.Stat(available); err != nil || !info.Mode().IsRegular() {
			return nil, false, &apacheReadyRefusal{code: transport.ApacheReadyModuleMissing,
				reason: "Apache's module " + module + " is not available in " + filepath.Join(root, "mods-available") + " (CelikPanel's sites need it)",
				who:    "the server's administrator",
				next: "put the package's own file back (`apt-get install --reinstall -o Dpkg::Options::=--force-confmiss apache2`: a plain reinstall " +
					"does not restore a deleted configuration file), then repair Apache from Components"}
		}
		for _, ext := range []string{".load", ".conf"} {
			if _, err := os.Stat(filepath.Join(root, "mods-available", module+ext)); err != nil {
				continue
			}
			if ext == ".conf" && slices.Contains(apacheReadyOffModuleConfs, module) {
				continue
			}
			enabled := filepath.Join(root, "mods-enabled", module+ext)
			if _, err := os.Lstat(enabled); err == nil {
				continue
			} else if !errors.Is(err, os.ErrNotExist) {
				return nil, false, apacheReadyReadRefusal(enabled, err)
			}
			ops = append(ops, apacheReadyOp{kind: "link", path: enabled, target: "../mods-available/" + module + ext,
				what: "module " + module + " on"})
			if isMPM(module) {
				mpmChanged = true
			}
		}
	}
	offModules, err := apacheReadyOff(root, "mods-enabled", apacheReadyOffModules, []string{".load", ".conf"}, "module")
	if err != nil {
		return nil, false, err
	}
	for _, op := range offModules {
		if isMPM(strings.TrimSuffix(strings.TrimSuffix(filepath.Base(op.path), ".load"), ".conf")) {
			mpmChanged = true
		}
	}
	ops = append(ops, offModules...)
	offModuleConfs, err := apacheReadyOff(root, "mods-enabled", apacheReadyOffModuleConfs, []string{".conf"}, "module configuration")
	if err != nil {
		return nil, false, err
	}
	for index := range offModuleConfs {
		offModuleConfs[index].what += " (" + strings.TrimSuffix(filepath.Base(offModuleConfs[index].path), ".conf") +
			".conf: the package's /icons/ on every site; a site's own /icons/ folder answers)"
	}
	ops = append(ops, offModuleConfs...)
	offConfs, err := apacheReadyOff(root, "conf-enabled", apacheReadyOffConfs, []string{".conf"}, "configuration")
	if err != nil {
		return nil, false, err
	}
	ops = append(ops, offConfs...)
	offSites, err := apacheReadyOff(root, "sites-enabled", apacheReadyOffSites, []string{".conf"}, "site")
	if err != nil {
		return nil, false, err
	}
	ops = append(ops, offSites...)

	confPath := filepath.Join(root, "conf-available", apacheReadyConfName)
	switch data, err := os.ReadFile(confPath); {
	case err == nil && !bytes.Equal(data, []byte(apacheReadyConf)):
		return nil, false, apacheOwnFileChangedRefusal(confPath)
	case errors.Is(err, os.ErrNotExist):
		ops = append(ops, apacheReadyOp{kind: "write", path: confPath, content: apacheReadyConf,
			what: "CelikPanel's configuration " + apacheReadyConfName + " written"})
	case err != nil:
		return nil, false, apacheReadyReadRefusal(confPath, err)
	}
	pairOps, err := planApacheDefaultHTTPSPair(root)
	if err != nil {
		return nil, false, err
	}
	ops = append(ops, pairOps...)
	confLink := filepath.Join(root, "conf-enabled", apacheReadyConfName)
	switch target, err := os.Readlink(confLink); {
	case err == nil && target != "../conf-available/"+apacheReadyConfName:
		return nil, false, apacheOwnerFileRefusal(confLink, "points to "+target+", not to CelikPanel's configuration")
	case err == nil:
	case errors.Is(err, os.ErrNotExist):
		ops = append(ops, apacheReadyOp{kind: "link", path: confLink, target: "../conf-available/" + apacheReadyConfName,
			what: "configuration " + strings.TrimSuffix(apacheReadyConfName, ".conf") + " on"})
	default:
		return nil, false, apacheOwnerFileRefusal(confLink, "is not a link")
	}
	return ops, mpmChanged, nil
}

// planApacheDefaultHTTPSPair plans the default HTTPS host's placeholder pair.
func planApacheDefaultHTTPSPair(root string) ([]apacheReadyOp, error) {
	certPath, keyPath := filepath.Join(root, apacheDefaultHTTPSCertName), filepath.Join(root, apacheDefaultHTTPSKeyName)
	_, certErr := os.Lstat(certPath)
	_, keyErr := os.Lstat(keyPath)
	switch {
	case certErr == nil && keyErr == nil:
		return nil, nil
	case certErr != nil && !errors.Is(certErr, os.ErrNotExist):
		return nil, apacheReadyReadRefusal(certPath, certErr)
	case keyErr != nil && !errors.Is(keyErr, os.ErrNotExist):
		return nil, apacheReadyReadRefusal(keyPath, keyErr)
	case certErr == nil || keyErr == nil:
		present, absent := certPath, keyPath
		if certErr != nil {
			present, absent = keyPath, certPath
		}
		return nil, &apacheReadyRefusal{code: transport.ApacheReadyOwnerFileInPlace,
			reason: present + " is there without " + absent + " (the default HTTPS host's placeholder pair); it was kept as it is",
			who:    "the server's administrator",
			next:   "remove " + present + " (CelikPanel makes a new placeholder pair for names no site has), then repair Apache from Components"}
	}
	certPEM, keyPEM, err := services.NewDefaultHTTPSPlaceholderPair()
	if err != nil {
		return nil, &apacheReadyRefusal{code: transport.ApacheReadyReadFailed,
			reason: "the default HTTPS host's placeholder certificate could not be made (" + err.Error() + ")",
			who:    "the server's administrator",
			next:   "repair Apache from Components again; if it stays so, report this line"}
	}
	return []apacheReadyOp{
		{kind: "write", path: keyPath, content: string(keyPEM), mode: 0o600, what: "the default HTTPS host's placeholder key " + keyPath + " made"},
		{kind: "write", path: certPath, content: string(certPEM), what: "the default HTTPS host's placeholder certificate " + certPath + " made"},
	}, nil
}

// apacheReadyOff plans the removal of the enabled links whose names match.
func apacheReadyOff(root, dir string, names, exts []string, what string) ([]apacheReadyOp, error) {
	entries, err := os.ReadDir(filepath.Join(root, dir))
	if err != nil {
		return nil, apacheReadyReadRefusal(filepath.Join(root, dir), err)
	}
	var ops []apacheReadyOp
	for _, entry := range entries {
		name := entry.Name()
		base := ""
		for _, ext := range exts {
			if strings.HasSuffix(name, ext) {
				base = strings.TrimSuffix(name, ext)
			}
		}
		if base == "" || !apacheReadyNameMatches(base, names) {
			continue
		}
		path := filepath.Join(root, dir, name)
		target, err := os.Readlink(path)
		if err != nil {
			return nil, apacheOwnerFileRefusal(path, "is not a link (where Debian keeps the link a2en* makes)")
		}
		ops = append(ops, apacheReadyOp{kind: "unlink", path: path, target: target, what: what + " " + base + " off"})
	}
	return ops, nil
}

func apacheReadyNameMatches(base string, names []string) bool {
	for _, name := range names {
		prefix, suffix, wildcard := strings.Cut(name, "*")
		if !wildcard {
			if base == name {
				return true
			}
			continue
		}
		// "php*" is every php module; "php*-fpm" is php8.4-fpm and the like.
		if strings.HasPrefix(base, prefix) && strings.HasSuffix(base[len(prefix):], suffix) {
			return true
		}
	}
	return false
}

// apacheOwnFileChangedRefusal: a file CelikPanel writes for Apache is there
// with another text. Deleting it is enough: CelikPanel's other files or its
// install record still show it set this Apache up, so a repair writes its
// text again.
func apacheOwnFileChangedRefusal(path string) error {
	return &apacheReadyRefusal{code: transport.ApacheReadyOwnFileChanged,
		reason: path + " is not CelikPanel's text (changed on the server); it was kept as it is",
		who:    "the server's administrator",
		next: "move any line of yours to a configuration of your own, then delete " + path +
			" (or put CelikPanel's text back) and repair Apache from Components, which writes CelikPanel's text again"}
}

// apacheOwnerFileRefusal: where CelikPanel keeps a link or a folder of its
// own there is something else.
func apacheOwnerFileRefusal(path, what string) error {
	return &apacheReadyRefusal{code: transport.ApacheReadyOwnerFileInPlace,
		reason: path + " " + what + "; it was kept as it is",
		who:    "the server's administrator",
		next:   "move it away if it is yours (CelikPanel makes its own in its place), then repair Apache from Components"}
}

// apacheIsolationBreakers are entries that, while on, let one customer's
// site reach what is another's or the server's: a PHP module (every site's
// PHP as www-data), a global php*-fpm configuration (every site's .php,
// .phtml and .phar to the stock www-data pool, past the site's own pool),
// userdir (any account's public_html), CGI and server-side includes (run as
// www-data), WebDAV (writes as www-data), status and info (every site's
// requests and the whole configuration to any visitor).
var (
	apacheIsolationBreakingModules = []string{"php*", "userdir", "cgi", "cgid", "include", "dav*", "status", "info"}
	apacheIsolationBreakingConfs   = []string{"php*-fpm"}
)

// apacheRepairRefusal (review 2, M2): under CelikPanel's authority a repair
// only puts CelikPanel's own missing pieces back (module links on its list,
// its configurations and their links, the drop-in, the probe, a restart into
// the view). Anything the plan would turn off, unlink or switch was turned on
// after CelikPanel set Apache up; it is refused before any change, each
// entry named with its command.
func apacheRepairRefusal(ops []apacheReadyOp) error {
	var entries, breakers []string
	phpHandler := false
	seen := map[string]bool{}
	for _, op := range ops {
		if op.kind != "unlink" {
			continue
		}
		dir, name := filepath.Base(filepath.Dir(op.path)), filepath.Base(op.path)
		base := strings.TrimSuffix(strings.TrimSuffix(name, ".load"), ".conf")
		entry, breaks := "", false
		switch dir {
		case "mods-enabled":
			switch {
			case strings.HasSuffix(name, ".conf") && slices.Contains(apacheReadyOffModuleConfs, base):
				entry = "module configuration " + name + " (`rm " + op.path + "`; keep " + base + ".load)"
			case strings.HasPrefix(base, "mpm_"):
				entry = "MPM " + base + " (`a2dismod " + base + "` and `a2enmod mpm_event`)"
			default:
				entry = "module " + base + " (`a2dismod " + base + "`)"
			}
			breaks = apacheReadyNameMatches(base, apacheIsolationBreakingModules) && !strings.HasSuffix(entry, ".load)")
		case "conf-enabled":
			entry = "configuration " + base + " (`a2disconf " + base + "`)"
			breaks = apacheReadyNameMatches(base, apacheIsolationBreakingConfs)
		case "sites-enabled":
			entry = "site " + base + " (`a2dissite " + base + "`)"
		default:
			entry = op.path + " (remove it)"
		}
		if seen[entry] {
			continue
		}
		seen[entry] = true
		entries = append(entries, entry)
		if breaks {
			breakers = append(breakers, strings.SplitN(entry, " (", 2)[0])
			if strings.HasPrefix(base, "php") {
				phpHandler = true
			}
		}
	}
	if len(entries) == 0 {
		return nil
	}
	reason := "CelikPanel set this Apache up, and since then these were turned on: " + strings.Join(entries, "; ") +
		"; a repair only puts CelikPanel's own missing pieces back and turns nothing off, so nothing was turned off or restarted"
	if len(breakers) > 0 {
		reason += ". Of them, " + strings.Join(breakers, ", ") + " break the isolation between customers: " +
			"while one of them is on, CelikPanel's sites on Apache are not kept apart"
	}
	next := "turn them off yourself with the commands named here, then repair Apache from Components; " +
		"or keep them, and CelikPanel does not repair this Apache"
	if phpHandler {
		// Measured in fix round 3's real check vi (Debian 13): after the
		// owner's `a2disconf php8.4-fpm`, his own site's index.php was
		// answered as its source text.
		next += ". Before you turn a PHP entry off: a site of your own whose PHP runs through it would then have its .php files " +
			"sent as text (their source, passwords included); give such a site its own PHP handler first, or serve it elsewhere"
	}
	return &apacheReadyRefusal{code: transport.ApacheReadyRepairWouldTurnOff, reason: reason,
		who: "the server's administrator", next: next}
}

// applyApacheReadyOps makes the planned changes; it returns the ones made, so
// a failure part way puts back exactly those.
func applyApacheReadyOps(ops []apacheReadyOp) ([]apacheReadyOp, error) {
	var done []apacheReadyOp
	for _, op := range ops {
		var err error
		switch op.kind {
		case "link":
			err = os.Symlink(op.target, op.path)
		case "unlink":
			err = os.Remove(op.path)
		case "write":
			err = writeApacheReadyFileMode(op.path, op.content, op.mode)
		case "mkdir":
			err = os.Mkdir(op.path, op.mode)
			if err == nil {
				// The umask must not narrow it (the sites' folder is 0711).
				err = os.Chmod(op.path, op.mode)
			}
		}
		if err != nil {
			return done, fmt.Errorf("%s: %w", op.what, err)
		}
		done = append(done, op)
	}
	return done, nil
}

func writeApacheReadyFile(path, content string) error {
	return writeApacheReadyFileMode(path, content, 0)
}

// writeApacheReadyFileMode writes a file of readiness with mode (0644 when 0).
func writeApacheReadyFileMode(path, content string, mode os.FileMode) error {
	if mode == 0 {
		mode = 0o644
	}
	pending := path + ".celikpanel-pending"
	_ = os.Remove(pending)
	file, err := os.OpenFile(pending, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if err != nil {
		return err
	}
	if _, err := file.WriteString(content); err != nil {
		_ = file.Close()
		_ = os.Remove(pending)
		return err
	}
	if err := file.Sync(); err != nil {
		_ = file.Close()
		_ = os.Remove(pending)
		return err
	}
	if err := file.Close(); err != nil {
		_ = os.Remove(pending)
		return err
	}
	if err := os.Rename(pending, path); err != nil {
		_ = os.Remove(pending)
		return err
	}
	return nil
}

// putBackApacheReadyOps undoes the changes made, last first.
func putBackApacheReadyOps(done []apacheReadyOp) error {
	var failures []error
	for i := len(done) - 1; i >= 0; i-- {
		op := done[i]
		var err error
		switch op.kind {
		case "link", "write", "mkdir":
			// A folder made here goes only when empty again.
			err = os.Remove(op.path)
		case "unlink":
			err = os.Symlink(op.target, op.path)
		}
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			failures = append(failures, fmt.Errorf("put back (%s): %w", op.what, err))
		}
	}
	return errors.Join(failures...)
}

// apacheReadyEnv is where the step works (seams for tests).
type apacheReadyEnv struct {
	root          string // Apache's configuration folder
	sitesRoot     string // hostingpath.SitesRoot()
	dropInDir     string // apache2.service's drop-in folder
	hostMountInfo string // the server's own mount table
	// proof is the one read on the master and on one worker.
	proof func(ctx context.Context) error
	// hardlinks reads fs.protected_hardlinks (never sets it).
	hardlinks func() (string, error)
	// prepare makes the hosting folder ready; it runs after both plans, so
	// every refusal that says "nothing was changed" comes before it.
	prepare func() error
	// masterGone says Apache's master is not running (the stop's proof).
	masterGone func() bool
	// inView says Apache's master runs in its protected view now (the one
	// read, without a wait); checkPairs loads every certificate and key the
	// configuration names (A1b, RB3); reloadProof is the proof of a reload's
	// new generation (RB2). nil: not read (component tests of other parts).
	inView      func() bool
	checkPairs  func() error
	reloadProof func() func() error
}

func defaultApacheReadyEnv() apacheReadyEnv {
	sitesRoot := hostingpath.SitesRoot()
	return apacheReadyEnv{
		root:          apacheReadyRoot,
		sitesRoot:     sitesRoot,
		dropInDir:     apacheLinkViewDropInDir,
		hostMountInfo: apacheHostMountInfo,
		proof:         func(ctx context.Context) error { return apacheLinkViewProof(ctx, sitesRoot) },
		hardlinks:     apacheProtectedHardlinks,
		prepare: func() error {
			block, err := prepareHostingRoot()
			if block != nil {
				err = errors.New(hostingRootRefusal(block))
			}
			if err != nil {
				return fmt.Errorf("the hosting folder could not be prepared for Apache's protected view; nothing of Apache was changed: %w. "+
					"Who acts: the server's administrator. Next: correct what this names, then repair Apache from Components", err)
			}
			return nil
		},
		masterGone: func() bool {
			_, err := apacheMasterPID()
			var notRunning *apacheNotRunningError
			return errors.As(err, &notRunning)
		},
		inView:      func() bool { return apacheLinkViewInForce(sitesRoot) == nil },
		checkPairs:  func() error { return services.ApacheCheckConfiguredKeyPairsAt(apacheReadyRoot) },
		reloadProof: apacheReloadProof,
	}
}

// ensureApacheReadyAt is the step in env, with its commands run by run. It
// returns the changes made (none when everything was already in place).
//
// Order: whether readiness may change this Apache at all
// (apacheReadyAuthorityAt) and fs.protected_hardlinks, by reads only; both
// plans, which hold every other refusal before any change (an owner's file,
// a mount under the sites' folder, a unit of another form); under
// CelikPanel's authority, anything the plans would turn off (a refusal);
// then the hosting folder (review 2, S2: it runs after every refusal that
// says "nothing was changed"); then the changes; daemon-reload when the
// drop-in changed; apache2ctl -t; a restart only when something changed (the
// view is made when Apache starts; a reload keeps the old one); then the
// proof. When nothing changed and the proof holds, nothing is run but the
// reads. When nothing changed but the running Apache is outside its view
// (started by hand, or before the drop-in), the step restarts it once: the
// running server is the thing not in place. A failure puts every change back
// exactly; a failure at or after the restart also stops Apache, and says it
// was stopped only when the stop is shown (apacheReadyRestartAndProve).
// Every change, the restart and the reload of systemd included, is in the
// returned list, which reaches the job's result and its audit row. On
// success CelikPanel's install record goes; on a refusal or a failure it
// stays, so the next install job of Apache can finish the work.
func ensureApacheReadyAt(ctx context.Context, env apacheReadyEnv, run apacheReadyRunner) ([]string, error) {
	if run == nil {
		return nil, errors.New("apache readiness command runner is required")
	}
	if env.proof == nil {
		return nil, errors.New("apache readiness proof is required")
	}
	apacheReadyMu.Lock()
	defer apacheReadyMu.Unlock()

	authority, err := apacheReadyAuthorityAt(ctx, env, run)
	if err != nil {
		return nil, err
	}
	if env.hardlinks != nil {
		if err := apacheHardlinksRefusal(env.hardlinks); err != nil {
			return nil, err
		}
	}
	ops, _, err := planApacheReady(env.root)
	if err != nil {
		return nil, err
	}
	viewOps, dropInChanged, err := planApacheLinkView(ctx, env, run)
	if err != nil {
		return nil, err
	}
	ops = append(ops, viewOps...)
	if authority == apacheAuthorityCelikPanel {
		if err := apacheRepairRefusal(ops); err != nil {
			return nil, err
		}
	}
	if env.prepare != nil {
		if err := env.prepare(); err != nil {
			return nil, err
		}
		// The hosting folder's preparation makes the sites' folder; the
		// plan's own folder for it is then not needed.
		if info, err := os.Lstat(env.sitesRoot); err == nil && info.IsDir() {
			ops = slices.DeleteFunc(ops, func(op apacheReadyOp) bool { return op.kind == "mkdir" && op.path == env.sitesRoot })
		}
	}
	finish := func(changes []string) ([]string, error) {
		// Fix round 4 (review 3A, M2): the install step leaves an Apache that
		// was there as found; readiness, under its authority, enables it.
		enabled, err := apacheReadyEnableAtBoot(ctx, run)
		if err != nil {
			return changes, err
		}
		if enabled {
			// Fix round 5 (review 3A round 4, SF3): with the way back.
			changes = append(changes, "Apache enabled at boot (it was disabled; `systemctl disable apache2` undoes it, and a later repair enables it again)")
		}
		if err := forgetApacheInstallRecord(); err != nil {
			return changes, fmt.Errorf("Apache is ready and runs in its protected view, but CelikPanel's install record %s could not be removed (%v). "+
				"Who acts: the server's administrator. Next: remove that file as root; nothing else is needed", apacheInstallRecordPath(), err)
		}
		return changes, nil
	}
	if len(ops) == 0 {
		proofErr := env.proof(ctx)
		if proofErr == nil {
			return finish(nil)
		}
		// Fix round 4 (review 3A, M2, the question asked): a repair of an
		// Apache CelikPanel set up, stopped by its administrator, starts it
		// (the proof cannot hold without a running Apache); the change says
		// so in the job's answer.
		word := apacheReadyUnitWord(ctx, run, "is-active")
		if err := apacheReadyRestartAndProve(ctx, env, run, nil, false); err != nil {
			return nil, fmt.Errorf("nothing needed changing, but %w", err)
		}
		if word == "inactive" || word == "failed" {
			return finish([]string{"Apache was not running (systemd said " + word + "); the repair started it, in its protected view " +
				"(stop it with `systemctl stop apache2` if it should stay stopped; a later repair starts it again)"})
		}
		return finish([]string{"Apache restarted into its protected view (" + proofErr.Error() + ")"})
	}
	done, err := applyApacheReadyOps(ops)
	if err != nil {
		return nil, errors.Join(
			fmt.Errorf("a readiness change could not be made (%w); every link and file this step made was put back and Apache was not restarted. "+
				"Who acts: the server's administrator. Next: check that %s and the sites' folder are writable by root and the disk has room, "+
				"then repair Apache from Components", err, env.root),
			putBackApacheReadyOps(done), apacheReadyDaemonReload(ctx, run, dropInChanged))
	}
	if dropInChanged {
		if output, err := run(ctx, "systemctl", "daemon-reload"); err != nil {
			return nil, errors.Join(
				fmt.Errorf("systemctl daemon-reload failed (%s); every link and file was put back and Apache was not restarted. "+
					"Who acts: the server's administrator. Next: run `systemctl daemon-reload` to see why systemd refuses, correct it, "+
					"then repair Apache from Components: %w", apacheReadyFirstLine(output), err),
				putBackApacheReadyOps(done), apacheReadyDaemonReload(ctx, run, true))
		}
	}
	if output, err := run(ctx, "apache2ctl", "-t"); err != nil {
		return nil, errors.Join(
			fmt.Errorf("apache2ctl -t refused the readiness changes (%s); every link and file was put back and Apache was not restarted. "+
				"Who acts: the server's administrator. Next: run `apache2ctl -t` to see the line Apache names, correct it, then repair Apache from Components: %w",
				apacheReadyFirstLine(output), err),
			putBackApacheReadyOps(done), apacheReadyDaemonReload(ctx, run, dropInChanged))
	}
	// A1b (RB3): apache2ctl -t does not load certificates; a pair that does
	// not load would stop Apache on this restart or reload.
	if env.checkPairs != nil {
		if err := env.checkPairs(); err != nil {
			return nil, errors.Join(
				fmt.Errorf("the readiness changes were put back and Apache was neither restarted nor reloaded, because %w", err),
				putBackApacheReadyOps(done), apacheReadyDaemonReload(ctx, run, dropInChanged))
		}
	}
	// A1b (items 19 and 22): whether Apache ran in its protected view before
	// this step decides what follows a failure (a start into the state put
	// back) and whether a reload suffices.
	inViewBefore := env.inView != nil && env.inView()
	changes := make([]string, 0, len(done)+2)
	for _, op := range done {
		changes = append(changes, op.what)
	}
	if inViewBefore && !dropInChanged && env.reloadProof != nil && apacheReadyLinksOnly(env.root, done) {
		if err := apacheReadyReloadAndProve(ctx, env, run, done); err != nil {
			return nil, err
		}
		changes = append(changes, "Apache reloaded (only enabled links changed), and shown running its new configuration in its protected view")
		return finish(changes)
	}
	if err := apacheReadyRestartAndProveFrom(ctx, env, run, done, dropInChanged, inViewBefore); err != nil {
		return nil, err
	}
	if dropInChanged {
		changes = append(changes, "systemd reloaded (apache2.service's drop-in changed)")
	}
	changes = append(changes, "Apache restarted, and shown running in its protected view")
	return finish(changes)
}

// apacheReadyLinksOnly (A1b, item 22): every change is an enabling link in
// mods-enabled, conf-enabled or sites-enabled, and none is an MPM's (a
// graceful restart cannot change the MPM). Such a repair is loaded by a
// reload; anything else (a written file, a folder, a link removed, the
// view's probe) restarts Apache.
func apacheReadyLinksOnly(root string, done []apacheReadyOp) bool {
	if len(done) == 0 {
		return false
	}
	for _, op := range done {
		if op.kind != "link" {
			return false
		}
		dir := filepath.Dir(op.path)
		switch dir {
		case filepath.Join(root, "mods-enabled"), filepath.Join(root, "conf-enabled"), filepath.Join(root, "sites-enabled"):
		default:
			return false
		}
		if strings.HasPrefix(filepath.Base(op.path), "mpm_") {
			return false
		}
	}
	return true
}

// apacheReadyReloadAndProve (A1b, item 22) reloads Apache for a repair that
// only turned links on, and proves the reload's new generation in the view
// (RB2). On a failure the links are put back: when Apache did not take the
// reload it keeps serving what it served before and nothing more is done;
// otherwise it is started into the state put back (it ran in its view
// before, and its drop-in did not change) and shown in its view, or stopped
// as after a failed restart.
func apacheReadyReloadAndProve(ctx context.Context, env apacheReadyEnv, run apacheReadyRunner, done []apacheReadyOp) error {
	proof := env.reloadProof()
	cause := error(nil)
	if output, err := run(ctx, "systemctl", "reload", "apache2"); err != nil {
		cause = fmt.Errorf("systemctl reload apache2 failed or did not finish (%s): %w", apacheReadyFirstLine(output), err)
		var notTaken *services.SiteFileReloadNotTakenError
		if proofErr := proof(); errors.As(proofErr, &notTaken) {
			cause = fmt.Errorf("%w (%w)", cause, proofErr)
		}
	} else if err := proof(); err != nil {
		cause = fmt.Errorf("Apache was not shown running its new configuration in its protected view after the reload: %w", err)
	}
	if cause == nil {
		return nil
	}
	var notTaken *services.SiteFileReloadNotTakenError
	if errors.As(cause, &notTaken) {
		return errors.Join(fmt.Errorf("%s: %w; every link this step made was put back, and Apache keeps serving as before in its protected view. "+
			"Who acts: the server's administrator. Next: read `journalctl -u apache2` for why the reload was not taken, correct it, then repair Apache from Components",
			transport.ApacheReadyLinkViewNotProven, cause), putBackApacheReadyOps(done))
	}
	return apacheReadyFailAndRestore(ctx, env, run, done, false, true, cause, false)
}

// apacheReadyRestartAndProve is apacheReadyRestartAndProveFrom for an Apache
// that did not run in its view before (a failure stops it).
func apacheReadyRestartAndProve(ctx context.Context, env apacheReadyEnv, run apacheReadyRunner, done []apacheReadyOp, dropInChanged bool) error {
	return apacheReadyRestartAndProveFrom(ctx, env, run, done, dropInChanged, false)
}

// apacheReadyRestartAndProveFrom restarts Apache and proves its view. On a
// failure it puts done back, reloads systemd when the drop-in changed, and
// (A1b, item 19) starts Apache into the state put back when it ran in its
// view before this step and its drop-in did not change (that unit starts it
// in its view), showing it there; otherwise, or when that fails, it stops
// Apache. Review 1, S3: "Apache was stopped" is said only when the stop is
// shown (systemctl stop succeeded, the unit is inactive and the master is
// gone); a restart that failed or timed out is an unknown result
// (transport.ApacheReadyLinkViewUnknown), not a verified failure; a proof
// that failed after a good restart, with the stop shown, is the verified
// failure transport.ApacheReadyLinkViewNotProven.
func apacheReadyRestartAndProveFrom(ctx context.Context, env apacheReadyEnv, run apacheReadyRunner, done []apacheReadyOp, dropInChanged, inViewBefore bool) error {
	if output, err := run(ctx, "systemctl", "restart", "apache2"); err != nil {
		return apacheReadyFailAndRestore(ctx, env, run, done, dropInChanged, inViewBefore,
			fmt.Errorf("systemctl restart apache2 failed or did not finish (%s): %w", apacheReadyFirstLine(output), err), true)
	}
	if err := env.proof(ctx); err != nil {
		return apacheReadyFailAndRestore(ctx, env, run, done, dropInChanged, inViewBefore,
			fmt.Errorf("Apache is not running in its protected view: %w", err), false)
	}
	return nil
}

// apacheReadyFailAndRestore ends a failed restart or reload of readiness:
// done is put back; Apache is started into the state put back when it ran in
// its view before and its drop-in did not change, and shown in its view;
// otherwise (or when that start fails) it is stopped.
func apacheReadyFailAndRestore(ctx context.Context, env apacheReadyEnv, run apacheReadyRunner, done []apacheReadyOp, dropInChanged, inViewBefore bool, cause error, restartFailed bool) error {
	putBack := putBackApacheReadyOps(done)
	reload := apacheReadyDaemonReload(ctx, run, dropInChanged)
	next := "Next: read `journalctl -u apache2` and `systemctl status apache2`; if Apache runs, stop it with `systemctl stop apache2`; " +
		"a server that forbids new mount namespaces (some containers do) cannot run Apache for CelikPanel's sites; " +
		"otherwise remove Apache in Components and install it again"
	restoreNote := ""
	if inViewBefore && !dropInChanged && putBack == nil {
		restored, note := apacheReadyStartPutBack(ctx, env, run)
		if restored {
			return errors.Join(fmt.Errorf("%s: %w; every link and file this step made was put back, and Apache was started again in the state it was in "+
				"before this step and is shown running in its protected view. Who acts: the server's administrator. Next: read `journalctl -u apache2` "+
				"for why the repair did not hold, correct it, then repair Apache from Components", transport.ApacheReadyLinkViewNotProven, cause), reload)
		}
		restoreNote = " (the start into the state put back did not hold: " + note + ")"
	}
	stopped, stopNote := apacheReadyStop(ctx, env, run)
	code := transport.ApacheReadyLinkViewNotProven
	state := "Apache was stopped, is shown stopped, and stays stopped: it never runs without the protection"
	switch {
	case restartFailed && stopped:
		code = transport.ApacheReadyLinkViewUnknown
		state = "what the restart did is not known; Apache was then stopped, is shown stopped, and stays stopped"
	case !stopped:
		code = transport.ApacheReadyLinkViewUnknown
		state = "whether Apache runs, and in which view, is not known: " + stopNote
	}
	return errors.Join(fmt.Errorf("%s: %w; %s%s. "+
		"Every link and file this step made was put back. Who acts: the server's administrator. %s", code, cause, state, restoreNote, next), putBack, reload)
}

// apacheReadyStartPutBack starts Apache into the state put back: its check,
// every pair loaded, a restart, and the proof of its view. It says whether
// Apache is shown running in its view, or why not.
func apacheReadyStartPutBack(ctx context.Context, env apacheReadyEnv, run apacheReadyRunner) (bool, string) {
	if output, err := run(ctx, "apache2ctl", "-t"); err != nil {
		return false, "apache2ctl -t refused the state put back (" + apacheReadyFirstLine(output) + ")"
	}
	if env.checkPairs != nil {
		if err := env.checkPairs(); err != nil {
			return false, err.Error()
		}
	}
	if output, err := run(ctx, "systemctl", "restart", "apache2"); err != nil {
		return false, "systemctl restart apache2 failed (" + apacheReadyFirstLine(output) + ")"
	}
	if err := env.proof(ctx); err != nil {
		return false, err.Error()
	}
	return true, ""
}

// apacheReadyStop stops Apache and says whether the stop is shown.
func apacheReadyStop(ctx context.Context, env apacheReadyEnv, run apacheReadyRunner) (bool, string) {
	if output, err := run(ctx, "systemctl", "stop", "apache2"); err != nil {
		return false, fmt.Sprintf("Apache could not be stopped (%s: %v)", apacheReadyFirstLine(output), err)
	}
	// is-active exits non-zero for an inactive unit; its word decides.
	output, _ := run(ctx, "systemctl", "is-active", "apache2")
	if word := strings.TrimSpace(string(output)); word != "inactive" && word != "failed" {
		return false, "after the stop, systemd says apache2 is " + apacheReadyFirstLine(output)
	}
	if env.masterGone != nil && !env.masterGone() {
		return false, "after the stop, Apache's master is still running"
	}
	return true, ""
}

// apacheReadyEnableAtBoot (fix round 4, review 3A, M2) enables apache2 at
// boot when systemd says it is disabled; enabled is no change. Any other
// word is an answer, not a guess: nothing is changed and the administrator
// is told. Apache runs in its protected view at this point either way.
func apacheReadyEnableAtBoot(ctx context.Context, run apacheReadyRunner) (bool, error) {
	switch word := apacheReadyUnitWord(ctx, run, "is-enabled"); word {
	case "enabled":
		return false, nil
	case "disabled":
		if output, err := run(ctx, "systemctl", "enable", "apache2"); err != nil {
			return false, fmt.Errorf("Apache is ready and runs in its protected view, but it could not be enabled at boot (%s: %v), so it does not start "+
				"after a reboot. Who acts: the server's administrator. Next: run `systemctl enable apache2` to see why systemd refuses, correct it, "+
				"then repair Apache from Components", apacheReadyFirstLine(output), err)
		}
		return true, nil
	default:
		if word == "" {
			word = "no answer"
		}
		return false, fmt.Errorf("Apache is ready and runs in its protected view, but whether it starts at boot is not known: `systemctl is-enabled apache2` "+
			"said %q, and CelikPanel enables it only from \"disabled\"; nothing was changed for its start at boot. Who acts: the server's administrator. "+
			"Next: run `systemctl is-enabled apache2` and `systemctl status apache2`, make it enabled or disabled as you mean it, then repair Apache from Components", word)
	}
}

// apacheReadyDaemonReload reloads systemd after the drop-in was put back.
func apacheReadyDaemonReload(ctx context.Context, run apacheReadyRunner, dropInChanged bool) error {
	if !dropInChanged {
		return nil
	}
	if output, err := run(ctx, "systemctl", "daemon-reload"); err != nil {
		return fmt.Errorf("put back: systemctl daemon-reload failed (%s): %w", apacheReadyFirstLine(output), err)
	}
	return nil
}

func apacheReadyFirstLine(output []byte) string {
	for _, line := range strings.Split(string(output), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			if len(line) > 300 {
				line = line[:300]
			}
			return line
		}
	}
	return "no output"
}

// apacheUnsupportedRefusal is readiness's answer on a system Apache's writer
// does not support (fix round 4, review 3A, M1: Nginx is offered only after
// the Apache is removed).
const apacheUnsupportedRefusal = transport.SiteWebServerNotSupported + ": CelikPanel makes Apache ready on Debian 13 and Ubuntu 26.04 only; nothing was changed. " +
	"Who acts: the server's administrator. Next: CelikPanel serves no websites with Apache on this system, and Apache's row stays closed here; " +
	"an Apache installed here stays yours and serves as you set it up. To let CelikPanel serve sites here, save anything of yours in Apache's folder, " +
	"remove that Apache yourself (Nginx cannot be installed while an Apache is installed), then install Nginx from Components"

// EnsureApacheReady is the durable step (see above).
func (a *Agent) EnsureApacheReady(req *ServiceMutationRequest, resp *EnsureApacheReadyResponse) error {
	*resp = EnsureApacheReadyResponse{}
	if req == nil {
		return fmt.Errorf("apache readiness request is required")
	}
	ctx, finishStep, err := a.requiredServiceMutationStep(
		req.ServiceMutationBinding,
		newServiceMutationStepClaim(serviceMutationStepEnsureApacheReady, webServerApache, "", "ready"),
	)
	if err != nil {
		*resp = EnsureApacheReadyResponse{Error: err.Error()}
		return nil
	}
	defer finishStep()
	if !apacheSystemSupported() {
		resp.Error = apacheUnsupportedRefusal
		return nil
	}
	if _, err := exec.LookPath("apache2ctl"); err != nil || !webServerInstalled(webServerApache) {
		resp.Error = transport.ApacheReadyNotInstalled + ": Apache's package is not installed here (no /usr/sbin/apache2 or no apache2ctl); nothing was changed. " +
			"Who acts: the server's administrator. Next: install Apache from Components; its install makes it ready"
		return nil
	}
	// Fix round 4 (review 3A, S4): the lane's runner, with LC_ALL=C.
	changes, err := ensureApacheReadyAt(ctx, defaultApacheReadyEnv(), apacheHostRunner)
	if err != nil {
		resp.Error = err.Error()
		// Fix round 5 (review 3A round 4, SF2): changes made before a
		// later step failed (the start at boot, the record's removal) still
		// reach the job's answer and its audit row.
		resp.Changed = len(changes) > 0
		resp.Changes = changes
		return nil
	}
	resp.Ready = true
	resp.Changed = len(changes) > 0
	resp.Changes = changes
	return nil
}
