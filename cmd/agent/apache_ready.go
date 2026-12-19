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
// proxy_http is not turned on (nothing of this slice proxies). Every change
// is planned first, from what is there; then made; then `apache2ctl -t`, and
// a reload (a restart when the MPM changed). A refused validation or a failed
// reload puts every link and file back exactly as it was, and Apache is
// reloaded with the configuration it had. Running it again changes nothing.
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
# own folder; no site's folder reads .htaccess or follows links.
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
	kind   string // "link", "unlink", "write"
	path   string
	target string // the link's target (link and unlink)
	what   string // the change in words, for the answer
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
		ops = append(ops, apacheReadyOp{kind: "write", path: confPath, what: "CelikPanel's configuration " + apacheReadyConfName + " written"})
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
			err = writeApacheReadyConf(op.path)
		}
		if err != nil {
			return done, fmt.Errorf("%s: %w", op.what, err)
		}
		done = append(done, op)
	}
	return done, nil
}

func writeApacheReadyConf(path string) error {
	pending := path + ".celikpanel-pending"
	_ = os.Remove(pending)
	file, err := os.OpenFile(pending, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	if _, err := file.WriteString(apacheReadyConf); err != nil {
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
		case "link", "write":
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

// ensureApacheReadyAt is the step on Apache's configuration folder root,
// with its commands run by run. It returns the changes made (none when
// everything was already in place).
func ensureApacheReadyAt(ctx context.Context, root string, run apacheReadyRunner) ([]string, error) {
	if run == nil {
		return nil, errors.New("apache readiness command runner is required")
	}
	apacheReadyMu.Lock()
	defer apacheReadyMu.Unlock()

	ops, mpmChanged, err := planApacheReady(root)
	if err != nil {
		return nil, err
	}
	if len(ops) == 0 {
		return nil, nil
	}
	done, err := applyApacheReadyOps(ops)
	if err != nil {
		return nil, errors.Join(err, putBackApacheReadyOps(done))
	}
	if output, err := run(ctx, "apache2ctl", "-t"); err != nil {
		return nil, errors.Join(
			fmt.Errorf("apache2ctl -t refused the readiness changes (%s); every link and file was put back and nothing was reloaded: %w",
				apacheReadyFirstLine(output), err),
			putBackApacheReadyOps(done))
	}
	activate := []string{"reload-or-restart", "apache2"}
	if mpmChanged {
		// The MPM is chosen at the start of the server: a reload keeps the
		// old one.
		activate = []string{"restart", "apache2"}
	}
	if output, err := run(ctx, "systemctl", activate...); err != nil {
		putBack := putBackApacheReadyOps(done)
		_, again := run(ctx, "systemctl", activate...)
		if again != nil {
			again = fmt.Errorf("Apache was not started again with its earlier configuration: %w", again)
		}
		return nil, errors.Join(
			fmt.Errorf("systemctl %s failed (%s); every link and file was put back: %w", strings.Join(activate, " "), apacheReadyFirstLine(output), err),
			putBack, again)
	}
	changes := make([]string, 0, len(done))
	for _, op := range done {
		changes = append(changes, op.what)
	}
	sort.Strings(changes)
	return changes, nil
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
	changes, err := ensureApacheReadyAt(ctx, apacheReadyRoot, func(commandCtx context.Context, name string, args ...string) ([]byte, error) {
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
