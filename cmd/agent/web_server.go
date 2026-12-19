package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/transport"
)

// webServerAdapter is what the site orchestrator and its callers need from
// the web server that writes this server's sites (D-055, slice A0): render a
// site's file, apply one site, apply a batch with one validation, one reload
// and an exact put-back, read a site's file against the Panel's text, remove
// a site, write the per-site settings and application includes, and validate
// the whole configuration. Each implementation holds its own mutation lock
// and owns its own paths; the callers never take the lock or name a path.
// Its shape is what the callers use today; Nginx's generator is its only
// implementation. A second web server's adapter adds its case to
// (*Agent).webServer, chosen by the web server that is installed.
//
// Site düzenleyicisinin ve çağıranlarının sitelerin web sunucusundan
// istedikleri. Bugün tek uygulaması Nginx'in üreticisidir.
type webServerAdapter interface {
	// Render is a site's whole file from its validated data.
	Render(data services.VhostData) (string, error)
	// RenderACMENamesBlock is the validation-only block of the site's extra
	// names ("" when it has none).
	RenderACMENamesBlock(data services.VhostData) (string, error)
	// ApplyVhost writes one site's file, validates and reloads; every
	// failure puts the previous file back.
	ApplyVhost(domain, config string) error
	// ApplyVhostWithCommandRunner is ApplyVhost with the commands run by the
	// owning mutation supervisor (the panel certificate's webroot site).
	ApplyVhostWithCommandRunner(ctx context.Context, domain, config string, run services.NginxCommandRunner) error
	// ApplyManagedVhost is ApplyManagedVhosts for one site.
	ApplyManagedVhost(item services.ManagedVhostItem) (transport.SiteFileResult, error)
	// ApplyManagedVhosts classifies every file first (D-031), writes the
	// ones it may, validates once, reloads once and puts every file back
	// exactly when the validation or the reload fails.
	ApplyManagedVhosts(items []services.ManagedVhostItem) ([]transport.SiteFileResult, error)
	// InspectManagedVhost reads a site's file against the Panel's text,
	// writing nothing.
	InspectManagedVhost(item services.ManagedVhostItem) (transport.SiteFileResult, string, bool)
	// RemoveSiteVhost removes a site's file, validates and reloads; a file
	// that is not CelikPanel's unchanged text is kept as the returned copy.
	RemoveSiteVhost(domain string) (string, error)
	// ApplySiteSettingsInclude writes a site's PHP limits include.
	ApplySiteSettingsInclude(request transport.SiteSettingsIncludeRequest) transport.SiteSettingsIncludeResponse
	// PublishAppInclude and RemoveAppInclude: the application catalogue's
	// per-site includes.
	appIncludeWriter
	// Validate checks the whole configuration as it is on disk.
	Validate() error
}

// nginxWebServer is Nginx's generator as the adapter. The generator may be
// nil (an Agent built without one): every call then reaches the generator
// exactly as a direct call did before the seam.
type nginxWebServer struct {
	*services.NginxGenerator
}

var _ webServerAdapter = nginxWebServer{}

// Validate is `nginx -t` (the generator's ValidateNginx).
func (n nginxWebServer) Validate() error {
	return n.ValidateNginx()
}

// webServer is the adapter of the web server that writes this server's
// sites, and whether the Agent has one. Nginx's is the only adapter, so it
// is the answer whether nginx is installed or not: with nginx absent, the
// callers see the generator's own errors exactly as before the seam, and
// with no generator (ok false) their own "not available" answers. A test
// sets webAdapter.
//
// Sitelerin web sunucusunun bağdaştırıcısı; bugün yalnız Nginx'inki.
func (a *Agent) webServer() (webServerAdapter, bool) {
	if a == nil {
		return nginxWebServer{}, false
	}
	if a.webAdapter != nil {
		return a.webAdapter, true
	}
	return nginxWebServer{a.nginxGen}, a.nginxGen != nil
}

// The web servers a site's record can name (sites.web_server).
const (
	webServerNginx  = "nginx"
	webServerApache = "apache"
)

// webServerChoiceError is a request whose recorded web server cannot write
// the site here (D-055, A1a): unknown, not the one installed, or not
// supported on this system. Code is a transport.SiteWebServer* code. Nothing
// was written.
type webServerChoiceError struct {
	Code      string
	WebServer string
	Detail    string
}

func (e *webServerChoiceError) Error() string {
	return fmt.Sprintf("%s: the site is recorded on %q, %s; nothing was written. %s", e.Code, e.WebServer, e.Detail, e.nextStep())
}

// nextStep is D-024's who acts and what next, per code (review 1, S2).
func (e *webServerChoiceError) nextStep() string {
	switch e.Code {
	case transport.SiteWebServerNotInstalled:
		return "Who acts: the server's administrator. Next: install " + e.WebServer +
			" from Components, or keep the site on the web server installed here; then save the same change again."
	case transport.SiteWebServerNotSupported:
		// Fix round 4 (review 3A, M1): Nginx only where it can be there.
		return "Who acts: the server's administrator. Next: CelikPanel writes Apache's sites on Debian 13 and Ubuntu 26.04 only; " +
			"on this system its sites are served with Nginx, which must be installed from Components (Nginx cannot be installed while an Apache is installed: " +
			"remove that Apache first); then save the same change again."
	case transport.SiteWebServerMixedBatch:
		return "Who acts: nobody on the server (the Panel sent one batch for two web servers). " +
			"Next: save each site again on its own; if it stays so, report it."
	}
	return "Who acts: the server's administrator. Next: open the site in CelikPanel and save it again, " +
		"so its record names a web server CelikPanel writes here; if it stays so, report it."
}

// webServerInstalled says whether a web server's program is on this server
// (a test seam): /usr/sbin/apache2 for Apache (Debian and Ubuntu), nginx's
// binary for nginx.
var webServerInstalled = func(id string) bool {
	var paths []string
	switch id {
	case webServerNginx:
		paths = []string{"/usr/sbin/nginx", "/usr/bin/nginx"}
	case webServerApache:
		paths = []string{"/usr/sbin/apache2"}
	}
	for _, path := range paths {
		if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() {
			return true
		}
	}
	return false
}

// installedWebServer is the one answer to "which web server serves sites on
// this server" for what is not one site's request (D-056; A1b): the
// certificate renewal hook's text, the panel certificate's challenge site.
// nginx when its program is installed (as before A1b, whatever else is
// there); otherwise Apache only when it is CelikPanel's own Apache
// (celikPanelApacheHere); otherwise "", exactly as before A1b (the callers
// keep their answers for a server without a web server: an owner's own
// Apache, or apache2-bin left after `apt remove apache2`, is not touched).
// A test seam.
var installedWebServer = func() string {
	if _, err := panelCertLookPath("nginx"); err == nil {
		return webServerNginx
	}
	if webServerInstalled(webServerApache) && apacheSystemSupported() && celikPanelApacheHere() {
		return webServerApache
	}
	return ""
}

// celikPanelApacheHere says whether the Apache here is the one CelikPanel
// installed and readied (fix round 1 of A1b, review A M1 = B M3). A test seam.
var celikPanelApacheHere = func() bool {
	return celikPanelApacheAt(defaultApacheReadyEnv(), apacheHostRunner)
}

// celikPanelApacheAt reads three signals, all of which readiness already
// keeps (apache_ready_authority.go):
//   - dpkg says the apache2 package is installed (dpkgStatusInstalled):
//     `apt remove apache2` leaves apache2-bin's program and the conffiles,
//     with status config-files, which is not;
//   - CelikPanel's own readiness is there: its configuration
//     zz-celikpanel.conf with CelikPanel's exact pinned text and one of its
//     two enabled links (apacheCelikPanelReadinessAt);
//   - the install record agrees: none (readiness finished and removed it),
//     or one that names the installation and a complete readiness (it
//     outlived a finished readiness). A record that is only begun, or a
//     readiness not finished after CelikPanel's install, is not yet
//     CelikPanel's Apache.
//
// An owner's own Apache never carries them: readiness writes CelikPanel's
// configuration and links only on an Apache CelikPanel installed (its
// record) or set up before; on any other Apache it refuses before any change
// (ApacheReadyNotTakenOver) and writes nothing. Only the owner copying
// CelikPanel's exact files and links by hand would make his Apache answer
// as CelikPanel's. Any read that fails answers false.
//
// Yalnız CelikPanel'in kurup hazırladığı Apache "kurulu web sunucusu"dur;
// sahibin kendi Apache'si ya da kaldırmadan kalan apache2-bin değildir.
func celikPanelApacheAt(env apacheReadyEnv, run apacheReadyRunner) bool {
	readiness, err := apacheCelikPanelReadinessAt(env)
	if err != nil || !readiness.there {
		return false
	}
	record, err := readApacheInstallRecord()
	if err != nil {
		return false
	}
	if record.present && (record.identity == "" || !readiness.complete) {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	state, err := apachePackageStateAt(ctx, run)
	return err == nil && state == apachePackageInstalled
}

// apacheSystemSupported says whether Apache's writer supports this system
// (a test seam): Debian 13 and Ubuntu 26.04 only (decision 1 of A1a); Arch
// and every other release answers a coded refusal.
var apacheSystemSupported = func() bool {
	profile, err := detectHostPlatform()
	if err != nil {
		return false
	}
	return (profile.ID == "debian" && profile.Version == "13") ||
		(profile.ID == "ubuntu" && profile.Version == "26.04")
}

// webServerFor is the adapter of the web server the site's record names
// (D-055, A1a): the Panel sends the record with every request that writes,
// removes, inspects or validates a site's files, and nothing decides the
// writer from what happens to be installed. "" is nginx (an older Panel).
// A record that names a web server CelikPanel cannot write for here is a
// coded refusal: an unknown id; Apache on a system its writer does not
// support or where it is not installed. nginx is found exactly as before
// this slice. ok is false when the Agent has no
// generator for nginx (the callers' own "not available" answers, as before).
//
// Sitenin kaydındaki web sunucusunun bağdaştırıcısı; yazıcıyı kurulu olan
// belirlemez, kayıt belirler.
func (a *Agent) webServerFor(id string) (webServerAdapter, bool, error) {
	switch id {
	case "", webServerNginx:
		// Finding nginx is exactly what it was before D-055 (review 1, S8),
		// whatever else is installed: an owner-built nginx outside /usr/sbin
		// and /usr/bin beside an Apache package is still nginx's.
		web, ok := a.webServer()
		return web, ok, nil
	case webServerApache:
		if !apacheSystemSupported() {
			return nil, false, &webServerChoiceError{Code: transport.SiteWebServerNotSupported, WebServer: id,
				Detail: "and CelikPanel writes Apache's sites on Debian 13 and Ubuntu 26.04 only"}
		}
		if !webServerInstalled(webServerApache) {
			return nil, false, &webServerChoiceError{Code: transport.SiteWebServerNotInstalled, WebServer: id,
				Detail: "but Apache is not installed here"}
		}
		if a == nil || a.apacheGen == nil {
			return nil, false, &webServerChoiceError{Code: transport.SiteWebServerNotInstalled, WebServer: id,
				Detail: "but this Agent has no Apache writer"}
		}
		return apacheWebServer{a.apacheGen}, true, nil
	}
	return nil, false, &webServerChoiceError{Code: transport.SiteWebServerUnknown, WebServer: id,
		Detail: "which is not a web server CelikPanel writes sites for"}
}

// isApache says whether an adapter is Apache's.
func isApache(web webServerAdapter) bool {
	_, ok := web.(apacheWebServer)
	return ok
}

// apacheWebServer is Apache's generator as the adapter. What this slice does
// not render for Apache is refused with its code, never written without it.
type apacheWebServer struct {
	*services.ApacheGenerator
}

var _ webServerAdapter = apacheWebServer{}

func apacheFeatureRefusal(feature string) error {
	return &services.WebServerFeatureRefusedError{Server: webServerApache, Feature: feature}
}

// ApplyVhost is the unmanaged write without the mutation supervisor's
// runner; on Apache only the panel certificate's challenge site is written
// unmanaged, and always through ApplyVhostWithCommandRunner.
func (apacheWebServer) ApplyVhost(string, string) error {
	return apacheFeatureRefusal(services.WebFeaturePanelCertificate)
}

// ApplyVhostWithCommandRunner writes the panel certificate's challenge site
// (A1b; the generator refuses any other name).
func (w apacheWebServer) ApplyVhostWithCommandRunner(ctx context.Context, name, config string, run services.NginxCommandRunner) error {
	return w.ApacheGenerator.ApplyVhostWithCommandRunner(ctx, name, config, run)
}

// ApplySiteSettingsInclude: the PHP limits include is not on Apache yet.
func (apacheWebServer) ApplySiteSettingsInclude(transport.SiteSettingsIncludeRequest) transport.SiteSettingsIncludeResponse {
	return transport.SiteSettingsIncludeResponse{Outcome: transport.SiteSettingsIncludeRefused,
		Error: apacheFeatureRefusal(services.WebFeaturePHPLimits).Error()}
}

// PublishAppInclude: an application's include is not on Apache yet.
func (apacheWebServer) PublishAppInclude(string, string, string) error {
	return apacheFeatureRefusal(services.WebFeatureAppInclude)
}

// RemoveAppInclude: nothing of an application is ever written on Apache, so
// there is nothing to remove; it is refused the same way, never pretended.
func (apacheWebServer) RemoveAppInclude(string, string) error {
	return apacheFeatureRefusal(services.WebFeatureAppInclude)
}

// normalizedWebServerID is a record's web server with "" read as nginx (an
// older Panel).
func normalizedWebServerID(id string) string {
	if id == "" {
		return webServerNginx
	}
	return id
}

// apacheRequestRefusal is the part of a site request Apache's writer does not
// render in this slice (D-055, A1a), before anything is rendered; the data's
// own parts are refused by services.ApacheRefusal.
func apacheRequestRefusal(req *ApplyVhostRequest) error {
	switch {
	case req.ProbeValidation:
		return apacheFeatureRefusal(services.WebFeatureValidationProbe)
	case req.WebSettings != nil && strings.TrimSpace(req.WebSettings.Directives) != "":
		return apacheFeatureRefusal(services.WebFeatureDirectives)
	case req.WebSettings != nil && req.WebSettings.Settings.PageCache:
		return apacheFeatureRefusal(services.WebFeaturePageCache)
	case req.WebSettings != nil:
		return apacheFeatureRefusal(services.WebFeatureWebSettings)
	case req.MailAutoconfig != nil:
		return apacheFeatureRefusal(services.WebFeatureMailAutoconfig)
	case len(req.ProtectedDirs) > 0:
		return apacheFeatureRefusal(services.WebFeatureProtectedFolders)
	case len(req.Redirects) > 0:
		return apacheFeatureRefusal(services.WebFeatureRedirects)
	}
	return nil
}
