package services

import (
	"bytes"
	_ "embed"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
	"text/template"

	"github.com/alicelik/celikpanel/internal/hostingpath"
	"github.com/alicelik/celikpanel/internal/transport"
)

// Apache's site writer (D-055, slice A1a): static and PHP sites, and the
// forwarding-only sites, on Debian 13 and Ubuntu 26.04 (apache2, unit
// apache2, /etc/apache2, apache2ctl, workers www-data, event MPM). It goes
// through the same engine as nginx's (site_file_engine.go): the same render
// header, kept-file rules, one validation, one reload and exact put-back.
// Everything this slice does not render is refused with
// WebServerFeatureRefusedError, never dropped. Apache's catalogue row stays
// closed (core InstallDisabledReason) until all of Apache's work is in main.
//
// Apache'nin site yazıcısı: statik ve PHP siteleri ile yalnız yönlendiren
// siteler. nginx'inkiyle aynı motordan geçer; bu dilimin yazmadığı her şey
// reddedilir, atlanmaz.

//go:embed templates/apache/vhost.conf.tmpl
var apacheVhostTemplate string

// apacheDir is /etc/apache2 in production; tests point it at a folder of
// their own (then nothing is validated or reloaded, as nginx's dev mode).
var apacheDir = ""

// apacheLogDir is where a site's own logs go, in the names nginx's use.
const apacheLogDir = "/var/log/apache2"

func apacheBase() string {
	if apacheDir != "" {
		return apacheDir
	}
	return "/etc/apache2"
}

// apacheMutationMu serializes every mutation of Apache's tree: apache2ctl -t
// checks the whole configuration, so two site writes never interleave.
var apacheMutationMu sync.Mutex

// ApacheGenerator renders and writes Apache's site files.
type ApacheGenerator struct {
	tmpl *template.Template
	// validate, reload and active are test seams; nil runs apache2ctl -t,
	// systemctl reload apache2 and systemctl is-active apache2.
	validate func() error
	reload   func() error
	active   func() string
	// reloadProof and restart are the Agent's (fix round 3, decision 3):
	// taken before a reload, the proof after it that Apache's master runs
	// in its protected view with workers of the new configuration; restart
	// starts Apache again after a put-back and shows it in its view.
	reloadProof func() func() error
	restart     func() error
}

// SetApacheRunningProof sets the proof after a reload and the start after a
// put-back (the Agent's; nil leaves a write applied once the reload
// returned, as component tests of the engine do).
func (ag *ApacheGenerator) SetApacheRunningProof(reloadProof func() func() error, restart func() error) {
	ag.reloadProof, ag.restart = reloadProof, restart
}

// NewApacheGenerator parses Apache's template.
func NewApacheGenerator() (*ApacheGenerator, error) {
	tmpl, err := template.New("apache-vhost").Parse(apacheVhostTemplate)
	if err != nil {
		return nil, fmt.Errorf("failed to parse the Apache template: %v", err)
	}
	return &ApacheGenerator{tmpl: tmpl}, nil
}

// SetApacheCommands replaces validation, reload and the "is it active" check
// (a test seam for the Agent's component tests).
func (ag *ApacheGenerator) SetApacheCommands(validate, reload func() error, active func() string) {
	ag.validate, ag.reload, ag.active = validate, reload, active
}

// ApacheSiteVhostPath is the site file of a domain on Apache.
func ApacheSiteVhostPath(domain string) string {
	available, _ := apacheVhostPaths(domain)
	return available
}

func apacheVhostPaths(domain string) (available, enabled string) {
	base := apacheBase()
	return base + "/sites-available/" + domain + ".conf", base + "/sites-enabled/" + domain + ".conf"
}

// ApacheOwnerIncludeDir is the owner's include directory of a site on Apache:
// /etc/apache2/celikpanel-sites.d/<domain>, named as nginx's is.
func ApacheOwnerIncludeDir(domain string) string {
	return apacheBase() + "/" + ownerIncludeDirName + "/" + domain
}

// ApachePanelManagedDir is the Panel's include directory of a site on Apache:
// /etc/apache2/celikpanel-managed.d/<domain>.
func ApachePanelManagedDir(domain string) string {
	return apacheBase() + "/" + panelManagedDirName + "/" + domain
}

func apachePanelManagedIncludeLine(domain string) string {
	return "IncludeOptional " + ApachePanelManagedDir(domain) + "/*.conf"
}

func apacheChallengeFilePath(domain string) string {
	return ApachePanelManagedDir(domain) + "/" + ACMEChallengeFileName
}

// renderApacheChallengeFile is the ACME HTTP-01 alias of a site: root-owned
// validation content only, never the site's public_html. allowAll has no
// Apache form: address limits are web settings, which Apache refuses here.
func renderApacheChallengeFile(domain, challengeRoot string, _ bool) string {
	dir := challengeRoot + "/.well-known/acme-challenge"
	return "# The ACME HTTP-01 challenge location of " + domain + ", written by CelikPanel.\n" +
		"# This directory is CelikPanel's; put your own additions in " + ApacheOwnerIncludeDir(domain) + "/*.conf.\n" +
		"# Doğrulama konumu; bu dizin CelikPanel'indir, kendi eklemeleriniz " + ApacheOwnerIncludeDir(domain) + " içine.\n" +
		"Alias /.well-known/acme-challenge/ " + dir + "/\n" +
		"<Directory " + dir + ">\n" +
		"    Options None\n" +
		"    AllowOverride None\n" +
		"    Require all granted\n" +
		"    ForceType text/plain\n" +
		"</Directory>\n"
}

// apacheVhostData is what Apache's template reads.
type apacheVhostData struct {
	VhostData
	Aliases    []string
	SiteHome   string
	LogDir     string
	HTTPSBlock bool
	// HTTPS is the same data for the HTTPS virtual host.
	HTTPS *apacheVhostData
	// Page is a CelikPanel page (suspended, maintenance, traffic limit).
	Page           bool
	PageMarker     string
	PageHTML       string
	PageRetryAfter string
}

// apachePages are the three CelikPanel pages, the texts nginx's template
// answers with. They are constants of this file: only a release changes
// them (apacheSafePageText checks every one when a file is rendered). Rendered with every non-ASCII letter as an HTML character
// reference and attributes in single quotes, so the page reads the same
// whatever charset Apache's error response names and needs no escaping in
// the ErrorDocument string.
var apachePages = map[string]struct{ marker, retry, html string }{
	"suspended": {
		"celikpanel-suspended: this subscription is suspended / abonelik askıda", "86400",
		`<!doctype html><html><head><meta charset='utf-8'><meta name='robots' content='noindex'><title>Site suspended</title></head><body style='font-family:sans-serif;max-width:40em;margin:4em auto;padding:0 1em'><h1>This site is suspended</h1><p>Bu site askıya alınmıştır.</p><p>The site owner can contact their hosting provider. / Site sahibi barındırma sağlayıcısıyla görüşebilir.</p></body></html>`,
	},
	"maintenance": {
		"celikpanel-maintenance: a security emergency on this site's runtime / güvenlik acil durumu", "3600",
		`<!doctype html><html><head><meta charset='utf-8'><meta name='robots' content='noindex'><title>Under maintenance</title></head><body style='font-family:sans-serif;max-width:40em;margin:4em auto;padding:0 1em'><h1>This site is temporarily under maintenance</h1><p>Bu site geçici olarak bakımdadır.</p><p>Please try again later. / Lütfen daha sonra yeniden deneyin.</p></body></html>`,
	},
	"traffic": {
		"celikpanel-traffic-limit: the monthly traffic of this site is used up / aylık trafik doldu", "3600",
		`<!doctype html><html><head><meta charset='utf-8'><meta name='robots' content='noindex'><title>Traffic limit reached</title></head><body style='font-family:sans-serif;max-width:40em;margin:4em auto;padding:0 1em'><h1>This site has used its monthly traffic</h1><p>Bu site aylık trafik hakkını doldurdu.</p><p>The site opens again on the 1st of next month, or as soon as its owner raises the limit with the hosting provider. / Site, gelecek ayın 1. günü ya da site sahibi barındırma sağlayıcısından sınırı yükselttiğinde kendiliğinden yeniden açılır.</p></body></html>`,
	},
}

// apacheSafePageText refuses a page text Apache would read as more than
// text (review 1, S7). The HTML goes into an ErrorDocument string, which
// Apache evaluates as an ap_expr string: % starts a variable (%{...}), $ a
// back reference, \ an escape, and " ends the string; a newline ends the
// directive in every one of the three lines. The texts are the constants in
// apachePages, written by CelikPanel's developers and changed only by a new
// release; no site owner, customer or administrator can change them. The
// check keeps a future edit of them from turning a page into an
// expression.
func apacheSafePageText(marker, retry, html string) error {
	if strings.ContainsAny(marker, "\r\n") {
		return fmt.Errorf("the page's marker %q holds a line break", marker)
	}
	for _, r := range retry {
		if r < '0' || r > '9' {
			return fmt.Errorf("the page's Retry-After %q is not a number of seconds", retry)
		}
	}
	if retry == "" {
		return fmt.Errorf("the page has no Retry-After")
	}
	if strings.ContainsAny(html, "%$\\\"\r\n") {
		return fmt.Errorf("the page's text holds %%, $, \\, a double quote or a line break, which an ErrorDocument string would not keep as text")
	}
	return nil
}

// htmlCharacterReferences writes every rune outside printable ASCII as
// &#N;.
func htmlCharacterReferences(text string) string {
	var out strings.Builder
	for _, r := range text {
		if r >= 0x20 && r < 0x7f {
			out.WriteRune(r)
			continue
		}
		fmt.Fprintf(&out, "&#%d;", r)
	}
	return out.String()
}

// ApacheRefusal is the part of a site's data Apache's writer does not render
// in this slice, or nil: Render refuses such data as a whole.
func ApacheRefusal(data VhostData) error {
	refuse := func(feature, detail string) error {
		return &WebServerFeatureRefusedError{Server: apacheServerName, Feature: feature, Detail: detail}
	}
	projectType := data.ProjectType
	if projectType == "" {
		projectType = "php"
	}
	switch projectType {
	case "php", "static", "forwarding":
	case "proxy":
		return refuse(WebFeatureProxy, "")
	default:
		return refuse(WebFeatureProjectType, projectType)
	}
	switch {
	case len(data.ProtectedDirs) > 0:
		return refuse(WebFeatureProtectedFolders, "")
	case len(data.Redirects) > 0:
		return refuse(WebFeatureRedirects, "")
	case data.SiteInclude || data.NodePublicRoot != "" ||
		(strings.TrimSpace(data.IndexFiles) != "" && data.IndexFiles != DefaultIndexFiles(projectType)):
		return refuse(WebFeatureWebSettings, "")
	case data.MailAutoconfig != nil:
		return refuse(WebFeatureMailAutoconfig, "")
	}
	if projectType == "forwarding" && strings.ContainsAny(data.ForwardTo, "%?") {
		// mod_rewrite reads % in a substitution as a back-reference and a
		// ? as the start of a new query string.
		return refuse(WebFeatureForwardTarget, "a target with a query string or percent-encoding")
	}
	return nil
}

// Render is a site's whole Apache file from its validated data.
func (ag *ApacheGenerator) Render(data VhostData) (string, error) {
	prepared, err := ag.prepare(data)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	if err := ag.tmpl.Execute(&buf, prepared); err != nil {
		return "", fmt.Errorf("failed to execute the Apache template: %v", err)
	}
	return buf.String(), nil
}

// RenderACMENamesBlock is the validation-only virtual host of the data's
// ACMEChallengeNames exactly as Render writes it; "" when there are none.
func (ag *ApacheGenerator) RenderACMENamesBlock(data VhostData) (string, error) {
	prepared, err := ag.prepare(data)
	if err != nil {
		return "", err
	}
	if len(prepared.ACMEChallengeNames) == 0 {
		return "", nil
	}
	var buf bytes.Buffer
	if err := ag.tmpl.ExecuteTemplate(&buf, "acme-names-server", prepared); err != nil {
		return "", fmt.Errorf("failed to execute the Apache template: %v", err)
	}
	return strings.TrimSpace(buf.String()), nil
}

func (ag *ApacheGenerator) prepare(data VhostData) (*apacheVhostData, error) {
	if err := ApacheRefusal(data); err != nil {
		return nil, err
	}
	prepared, err := prepareVhostData(data)
	if err != nil {
		return nil, err
	}
	prepared.OwnerIncludeDir = ApacheOwnerIncludeDir(prepared.Domain)
	prepared.PanelManagedDir = ApachePanelManagedDir(prepared.Domain)
	home, err := hostingpath.SiteHome(prepared.Domain)
	if err != nil {
		return nil, err
	}
	out := &apacheVhostData{VhostData: prepared, SiteHome: home, LogDir: apacheLogDir}
	if len(prepared.ServerNames) > 1 {
		out.Aliases = prepared.ServerNames[1:]
	}
	page := ""
	switch {
	case prepared.Suspended:
		page = "suspended"
	case prepared.Maintenance:
		page = "maintenance"
	case prepared.TrafficLimited:
		page = "traffic"
	}
	if page != "" {
		out.Page = true
		out.PageMarker = apachePages[page].marker
		out.PageRetryAfter = apachePages[page].retry
		out.PageHTML = htmlCharacterReferences(apachePages[page].html)
		if err := apacheSafePageText(out.PageMarker, out.PageRetryAfter, out.PageHTML); err != nil {
			return nil, fmt.Errorf("%s page: %w", page, err)
		}
	}
	https := *out
	https.HTTPSBlock = true
	out.HTTPS = &https
	return out, nil
}

// siteFileServer is Apache's part of the shared engine.
func (ag *ApacheGenerator) siteFileServer() siteFileServer {
	return siteFileServer{
		name:             "apache",
		kind:             transport.SiteFileKindApacheVhost,
		paths:            apacheVhostPaths,
		ownerDir:         ApacheOwnerIncludeDir,
		panelDir:         ApachePanelManagedDir,
		panelIncludeLine: apachePanelManagedIncludeLine,
		challengePath:    apacheChallengeFilePath,
		challengeText:    renderApacheChallengeFile,
		certificateLine:  func(cert string) string { return "SSLCertificateFile " + cert },
		validate:         ag.Validate,
		reload:           ag.Reload,
		active:           ag.serviceActive,
		refusedLine: func(err error) (string, bool) {
			var refused *ApacheConfigRefusedError
			if errors.As(err, &refused) {
				return refused.FirstLine(), true
			}
			return "", false
		},
		refusedReason:   transport.SiteFileReasonApacheRefused,
		restoredServer:  apacheServerName,
		lock:            &apacheMutationMu,
		checkPairs:      apacheBatchKeyPairCheck,
		putBackUnloaded: true,
		reloadProof:     ag.reloadProof,
		restart:         ag.restart,
	}
}

// ApplyManagedVhosts writes a batch of Apache site files through the shared
// engine (D-031).
func (ag *ApacheGenerator) ApplyManagedVhosts(items []ManagedVhostItem) ([]transport.SiteFileResult, error) {
	return applyManagedSiteFiles(ag.siteFileServer(), items)
}

// ApplyManagedVhost is ApplyManagedVhosts for one site.
func (ag *ApacheGenerator) ApplyManagedVhost(item ManagedVhostItem) (transport.SiteFileResult, error) {
	results, err := ag.ApplyManagedVhosts([]ManagedVhostItem{item})
	if len(results) != 1 {
		return transport.SiteFileResult{}, err
	}
	return results[0], err
}

// InspectManagedVhost reads a site's Apache file against the Panel's text.
func (ag *ApacheGenerator) InspectManagedVhost(item ManagedVhostItem) (transport.SiteFileResult, string, bool) {
	return inspectManagedSiteFile(ag.siteFileServer(), item)
}

// RemoveSiteVhost removes a deleted site's Apache file and its enabled link,
// validates and reloads; any failure puts both back exactly (bytes, mode,
// owner). A file that is not the Panel's unchanged text is kept as a dated
// copy beside it first. The owner's include directory goes only when empty;
// the Panel's challenge file only when it is its unchanged text, then its
// directory when empty.
//
// A1b (review 3B RB3): before anything is removed every pair the enabled
// configuration names, except this site's own, is loaded (removing a site
// whose own pair is broken is never refused for it); after the removal every
// remaining pair is loaded again before the reload. The reload is proved as
// a batch's is (its new generation in the protected view); a put-back of a
// removal that was never reloaded reloads nothing, and one after a reload
// that was not shown running starts Apache again only when its unit failed.
func (ag *ApacheGenerator) RemoveSiteVhost(domain string) (string, error) {
	s := ag.siteFileServer()
	available, enabled := apacheVhostPaths(domain)
	apacheMutationMu.Lock()
	defer apacheMutationMu.Unlock()
	if err := apacheKeyPairCheck(apacheBase(), nil, apacheSiteFilePairs([]string{domain})); err != nil {
		var refused *SiteKeyPairRefusedError
		if errors.As(err, &refused) {
			refused.Removal = true
		}
		return "", err
	}
	inspected := inspectSiteFile(available, nil, "")
	backup := ""
	if inspected.exists && inspected.state != transport.SiteFileUnreadable &&
		inspected.state != transport.SiteFileManagedUnchanged {
		name, err := writeSiteFileBackup(available, inspected)
		if err != nil {
			return "", fmt.Errorf("keep a copy of the edited vhost before removing it: %w", err)
		}
		backup = name
	}
	linkTarget, linkErr := os.Readlink(enabled)
	hadLink := linkErr == nil
	var removeErrs []error
	if hadLink {
		if err := os.Remove(enabled); err != nil && !os.IsNotExist(err) {
			removeErrs = append(removeErrs, err)
		}
	}
	if inspected.exists {
		if err := os.Remove(available); err != nil && !os.IsNotExist(err) {
			removeErrs = append(removeErrs, err)
		}
	}
	restore := func() error {
		var restoreErrs []error
		if inspected.exists {
			if err := atomicWriteSiteFile(available, inspected.content, inspected.mode, inspected.ownership); err != nil {
				restoreErrs = append(restoreErrs, err)
			}
		}
		if hadLink {
			if err := atomicReplaceSymlink(enabled, linkTarget); err != nil {
				restoreErrs = append(restoreErrs, err)
			}
		}
		return errors.Join(restoreErrs...)
	}
	// Nothing was reloaded: the files go back and Apache is left as it is.
	putBackUnloaded := func(cause error) error {
		return finishSiteFileUnloaded(s, cause, restore(), transport.SiteFileServiceActiveUnknown)
	}
	if err := errors.Join(removeErrs...); err != nil {
		return backup, putBackUnloaded(fmt.Errorf("vhost removal failed: %w", err))
	}
	if err := ag.Validate(); err != nil {
		return backup, putBackUnloaded(fmt.Errorf("apache validation after vhost removal failed: %w", err))
	}
	if err := apacheKeyPairCheck(apacheBase(), nil, nil); err != nil {
		var refused *SiteKeyPairRefusedError
		if errors.As(err, &refused) {
			refused.Removal = true
		}
		return backup, putBackUnloaded(err)
	}
	var proveAfterReload func() error
	if s.reloadProof != nil {
		proveAfterReload = s.reloadProof()
	}
	if err := ag.Reload(); err != nil {
		cause := fmt.Errorf("apache reload after vhost removal failed: %w", err)
		if proveAfterReload != nil {
			var notTaken *SiteFileReloadNotTakenError
			if proofErr := proveAfterReload(); errors.As(proofErr, &notTaken) {
				return backup, putBackUnloaded(fmt.Errorf("%w (%v)", cause, proofErr))
			}
		}
		return backup, finishSiteFileRestart(s, cause, restore())
	}
	if proveAfterReload != nil {
		if err := proveAfterReload(); err != nil {
			var notTaken *SiteFileReloadNotTakenError
			if errors.As(err, &notTaken) {
				return backup, putBackUnloaded(fmt.Errorf("apache did not take the reload of the site's removal (%v); the site's file was put back", err))
			}
			cause := fmt.Errorf("apache was not shown running in its protected view after the reload of the site's removal (%v); the site's file was put back", err)
			return backup, finishSiteFileRestart(s, cause, restore())
		}
	}
	removeStalePending(available)
	challenge := apacheChallengeFilePath(domain)
	if state := inspectSiteFile(challenge, nil, ""); state.state == transport.SiteFileManagedUnchanged {
		_ = os.Remove(challenge)
	}
	for _, directory := range []string{ApachePanelManagedDir(domain), ApacheOwnerIncludeDir(domain)} {
		if info, err := os.Lstat(directory); err == nil && info.IsDir() {
			_ = os.Remove(directory) // fails, and leaves it, when not empty
		}
	}
	return backup, nil
}

// ApacheConfigRefusedError is apache2ctl -t that ran and exited with its own
// status: Apache read the configuration and refused it.
type ApacheConfigRefusedError struct {
	Output string
	Cause  error
}

func (e *ApacheConfigRefusedError) Error() string {
	if e.Output == "" {
		return fmt.Sprintf("apache validation failed: %v", e.Cause)
	}
	return fmt.Sprintf("apache validation failed: %s: %v", e.Output, e.Cause)
}

func (e *ApacheConfigRefusedError) Unwrap() error { return e.Cause }

// FirstLine is the line of Apache's output that names what it refused: its
// first "AH00526"/"Syntax error" line, or its first line.
func (e *ApacheConfigRefusedError) FirstLine() string {
	first := ""
	for _, line := range strings.Split(e.Output, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if strings.Contains(line, "Syntax error") || strings.Contains(line, "AH00526") {
			return line
		}
		if first == "" {
			first = line
		}
	}
	return first
}

// runApacheCommand runs a command through nginx's launcher
// (nginx_command.go): the same deadline and wait for the output to close.
var runApacheCommand = func(name string, args ...string) ([]byte, error) {
	return runNginxCommand(name, args...)
}

// Validate is apache2ctl -t over the whole configuration.
func (ag *ApacheGenerator) Validate() error {
	if ag.validate != nil {
		return ag.validate()
	}
	if apacheDir != "" {
		return nil
	}
	output, err := runApacheCommand("apache2ctl", "-t")
	if err != nil {
		detail := strings.TrimSpace(string(output))
		var exited *exec.ExitError
		if errors.As(err, &exited) && exited.ExitCode() > 0 {
			return &ApacheConfigRefusedError{Output: detail, Cause: err}
		}
		if detail == "" {
			return fmt.Errorf("apache validation failed: %w", err)
		}
		return fmt.Errorf("apache validation failed: %s: %w", detail, err)
	}
	return nil
}

// Reload is systemctl reload apache2 (a graceful restart; a refused
// configuration keeps the old one serving, APACHE-FACTS Q3).
func (ag *ApacheGenerator) Reload() error {
	if ag.reload != nil {
		return ag.reload()
	}
	if apacheDir != "" {
		return nil
	}
	output, err := runApacheCommand("systemctl", "reload", "apache2")
	if err != nil {
		detail := strings.TrimSpace(string(output))
		if detail == "" {
			return fmt.Errorf("apache reload failed: %w", err)
		}
		return fmt.Errorf("apache reload failed: %s: %w", detail, err)
	}
	return nil
}

func (ag *ApacheGenerator) serviceActive() string {
	if ag.active != nil {
		return ag.active()
	}
	if apacheDir != "" {
		return transport.SiteFileServiceActiveUnknown
	}
	return systemdUnitActive("apache2")
}
