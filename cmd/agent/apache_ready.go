package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"github.com/alicelik/celikpanel/internal/hostingpath"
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
// proxy_http is not turned on (nothing of this slice proxies). Every change
// is planned first, from what is there; then made; then `apache2ctl -t`, a
// restart, and the proof that the master and a worker run in the view. A
// refused validation puts every link and file back exactly as it was and
// leaves Apache as it was; a failed restart or proof puts them back and
// stops Apache (ensureApacheReadyAt). Running it again changes nothing and
// restarts nothing.
//
// The D-022 boundary: this step runs only inside the durable job of
// CelikPanel's own installation of Apache (service_mutation_step_policy.go:
// serviceMutationStepEnsureApacheReady is authorized for a "service_install"
// job of "apache" and nothing else), and the Panel calls it only right after
// that installation (cmd/panel/service_install_handler.go). An Apache that
// was on the server before is never configured by it. A file of the owner in
// the places it changes (a regular file where Debian keeps links, a
// different apacheReadyConfName) is refused before anything is changed.
//
// CelikPanel'in kendi kurduğu Apache'yi sitelere hazırlar: event MPM, şablonun
// gereken modülleri; PHP modülleri, CGI, durum sayfaları, dizin listesi ve
// benzerleri kapalı; sürüm bilgisi gizli; bilinmeyen ad müşteri sitesine
// düşmez. Önce plan, sonra değişiklik, doğrulama ve yeniden yükleme; hata
// olursa her şey olduğu gibi geri konur. İkinci çalıştırma hiçbir şey
// değiştirmez. Önceden kurulu bir Apache'ye dokunulmaz (D-022).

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
`

// apacheReadyOp is one planned change: a link made, a link removed (its
// target kept for the put-back), or CelikPanel's file written.
type apacheReadyOp struct {
	kind    string // "link", "unlink", "write", "mkdir"
	path    string
	target  string      // the link's target (link and unlink)
	content string      // the file's text (write)
	mode    os.FileMode // the folder's mode (mkdir)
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
			return nil, false, fmt.Errorf("Apache's module %s is not available in %s; nothing was changed", module, filepath.Join(root, "mods-available"))
		}
		for _, ext := range []string{".load", ".conf"} {
			if _, err := os.Stat(filepath.Join(root, "mods-available", module+ext)); err != nil {
				continue
			}
			enabled := filepath.Join(root, "mods-enabled", module+ext)
			if _, err := os.Lstat(enabled); err == nil {
				continue
			} else if !errors.Is(err, os.ErrNotExist) {
				return nil, false, fmt.Errorf("read %s: %w", enabled, err)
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
		return nil, false, fmt.Errorf("%s is not CelikPanel's text (changed on the server); it was kept and nothing was changed", confPath)
	case errors.Is(err, os.ErrNotExist):
		ops = append(ops, apacheReadyOp{kind: "write", path: confPath, content: apacheReadyConf,
			what: "CelikPanel's configuration " + apacheReadyConfName + " written"})
	case err != nil:
		return nil, false, fmt.Errorf("read %s: %w", confPath, err)
	}
	confLink := filepath.Join(root, "conf-enabled", apacheReadyConfName)
	switch target, err := os.Readlink(confLink); {
	case err == nil && target != "../conf-available/"+apacheReadyConfName:
		return nil, false, fmt.Errorf("%s points to %s, not to CelikPanel's configuration; it was kept and nothing was changed", confLink, target)
	case err == nil:
	case errors.Is(err, os.ErrNotExist):
		ops = append(ops, apacheReadyOp{kind: "link", path: confLink, target: "../conf-available/" + apacheReadyConfName,
			what: "configuration " + strings.TrimSuffix(apacheReadyConfName, ".conf") + " on"})
	default:
		return nil, false, fmt.Errorf("%s is not a link; it was kept and nothing was changed", confLink)
	}
	return ops, mpmChanged, nil
}

// apacheReadyOff plans the removal of the enabled links whose names match.
func apacheReadyOff(root, dir string, names, exts []string, what string) ([]apacheReadyOp, error) {
	entries, err := os.ReadDir(filepath.Join(root, dir))
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", filepath.Join(root, dir), err)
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
			return nil, fmt.Errorf("%s is not a link (the server owner's file?); it was kept and nothing was changed", path)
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
			err = writeApacheReadyFile(op.path, op.content)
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
	pending := path + ".celikpanel-pending"
	_ = os.Remove(pending)
	file, err := os.OpenFile(pending, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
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
}

func defaultApacheReadyEnv() apacheReadyEnv {
	sitesRoot := hostingpath.SitesRoot()
	return apacheReadyEnv{
		root:          apacheReadyRoot,
		sitesRoot:     sitesRoot,
		dropInDir:     apacheLinkViewDropInDir,
		hostMountInfo: apacheHostMountInfo,
		proof:         func(ctx context.Context) error { return apacheLinkViewProof(ctx, sitesRoot) },
	}
}

// ensureApacheReadyAt is the step in env, with its commands run by run. It
// returns the changes made (none when everything was already in place).
//
// Order: every refusal before any change (an owner's file, a mount under the
// sites' folder, a unit of another form); then the changes; daemon-reload
// when the drop-in changed; apache2ctl -t; a restart only when something
// changed (the view is made when Apache starts; a reload keeps the old one);
// then the proof. When nothing changed and the proof holds, nothing is run
// but the reads. When nothing changed but the running Apache is outside its
// view (started by hand, or before the drop-in), the step restarts it once:
// the running server is the thing not in place. A failure puts every change
// back exactly; a failure at or after the restart also stops Apache, which
// stays stopped: it never runs unprotected.
func ensureApacheReadyAt(ctx context.Context, env apacheReadyEnv, run apacheReadyRunner) ([]string, error) {
	if run == nil {
		return nil, errors.New("apache readiness command runner is required")
	}
	if env.proof == nil {
		return nil, errors.New("apache readiness proof is required")
	}
	apacheReadyMu.Lock()
	defer apacheReadyMu.Unlock()

	ops, _, err := planApacheReady(env.root)
	if err != nil {
		return nil, err
	}
	viewOps, dropInChanged, err := planApacheLinkView(ctx, env, run)
	if err != nil {
		return nil, err
	}
	ops = append(ops, viewOps...)
	if len(ops) == 0 {
		proofErr := env.proof(ctx)
		if proofErr == nil {
			return nil, nil
		}
		if err := apacheReadyRestartAndProve(ctx, env, run, nil, false); err != nil {
			return nil, fmt.Errorf("nothing needed changing, but %v", err)
		}
		return []string{"Apache restarted into its protected view (" + proofErr.Error() + ")"}, nil
	}
	done, err := applyApacheReadyOps(ops)
	if err != nil {
		return nil, errors.Join(err, putBackApacheReadyOps(done), apacheReadyDaemonReload(ctx, run, dropInChanged))
	}
	if dropInChanged {
		if output, err := run(ctx, "systemctl", "daemon-reload"); err != nil {
			return nil, errors.Join(
				fmt.Errorf("systemctl daemon-reload failed (%s); every link and file was put back: %w", apacheReadyFirstLine(output), err),
				putBackApacheReadyOps(done), apacheReadyDaemonReload(ctx, run, true))
		}
	}
	if output, err := run(ctx, "apache2ctl", "-t"); err != nil {
		return nil, errors.Join(
			fmt.Errorf("apache2ctl -t refused the readiness changes (%s); every link and file was put back and Apache was not restarted: %w",
				apacheReadyFirstLine(output), err),
			putBackApacheReadyOps(done), apacheReadyDaemonReload(ctx, run, dropInChanged))
	}
	if err := apacheReadyRestartAndProve(ctx, env, run, done, dropInChanged); err != nil {
		return nil, err
	}
	changes := make([]string, 0, len(done))
	for _, op := range done {
		changes = append(changes, op.what)
	}
	sort.Strings(changes)
	return changes, nil
}

// apacheReadyRestartAndProve restarts Apache and proves its view. On a
// failure it puts done back, reloads systemd when the drop-in changed, and
// stops Apache: a verified failure with its reason.
func apacheReadyRestartAndProve(ctx context.Context, env apacheReadyEnv, run apacheReadyRunner, done []apacheReadyOp, dropInChanged bool) error {
	fail := func(cause error) error {
		putBack := putBackApacheReadyOps(done)
		reload := apacheReadyDaemonReload(ctx, run, dropInChanged)
		var stopErr error
		if output, err := run(ctx, "systemctl", "stop", "apache2"); err != nil {
			stopErr = fmt.Errorf("Apache could not be stopped (%s): %w", apacheReadyFirstLine(output), err)
		}
		return errors.Join(fmt.Errorf("%s: %w; Apache was stopped and stays stopped: it never runs without the protection. "+
			"Every link and file this step made was put back. Who acts: the server's administrator. "+
			"Next: read `journalctl -u apache2`; a server that forbids new mount namespaces (some containers do) cannot run Apache for CelikPanel's sites; "+
			"otherwise install Apache again from Components", transport.ApacheReadyLinkViewNotProven, cause), putBack, reload, stopErr)
	}
	if output, err := run(ctx, "systemctl", "restart", "apache2"); err != nil {
		return fail(fmt.Errorf("systemctl restart apache2 failed (%s): %w", apacheReadyFirstLine(output), err))
	}
	if err := env.proof(ctx); err != nil {
		return fail(fmt.Errorf("Apache is not running in its protected view: %w", err))
	}
	return nil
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
		resp.Error = transport.SiteWebServerNotSupported + ": CelikPanel makes Apache ready on Debian 13 and Ubuntu 26.04 only; nothing was changed"
		return nil
	}
	if _, err := exec.LookPath("apache2ctl"); err != nil || !webServerInstalled(webServerApache) {
		resp.Error = "Apache is not installed; nothing was changed"
		return nil
	}
	if block, err := prepareHostingRoot(); err != nil || block != nil {
		if block != nil {
			err = errors.New(hostingRootRefusal(block))
		}
		resp.Error = "the hosting folder could not be prepared for Apache's protected view; nothing was changed: " + err.Error()
		return nil
	}
	changes, err := ensureApacheReadyAt(ctx, defaultApacheReadyEnv(), func(commandCtx context.Context, name string, args ...string) ([]byte, error) {
		return runServiceMutationCombinedOutput(commandCtx, name, args...)
	})
	if err != nil {
		resp.Error = err.Error()
		return nil
	}
	resp.Ready = true
	resp.Changed = len(changes) > 0
	resp.Changes = changes
	return nil
}
