package services

import (
	"bytes"
	"errors"
	"fmt"
	"sync"

	"github.com/alicelik/celikpanel/internal/transport"
)

// One engine, two web servers (D-055, slice A1a; D-031). The classify,
// write, one validation, one reload and exact put-back of a batch of site
// files, the render header and the kept-file rules are the same for every web
// server CelikPanel writes sites for; only the server's own part differs: its
// paths, its include directories, the syntax of its challenge file and of a
// certificate line, how its whole configuration is checked and reloaded,
// whether it runs, the lock that serializes its tree and the ledger kind of
// its file. siteFileServer is that part. Nginx's is built from the generator
// (its validation, reload and probe seams) and behaves exactly as before the
// engine was shared; Apache's is in apache_generator.go.
//
// Tek motor, iki web sunucusu: sınıflandırma, yazma, tek doğrulama, tek
// yeniden yükleme ve tam geri koyma her web sunucusu için aynıdır; yalnız
// sunucunun kendi parçası (yollar, sözdizimi, doğrulama, kilit, tür) farklıdır.
type siteFileServer struct {
	// name is the web server in error words ("nginx validation failed").
	name string
	// kind is the ledger kind of the site's file (transport.SiteFileKind*).
	kind string
	// paths: the site's file and its enabled link.
	paths func(domain string) (available, enabled string)
	// ownerDir and panelDir are the owner's and the Panel's include
	// directories of a site; panelIncludeLine the line a site's file needs to
	// read the Panel's.
	ownerDir         func(domain string) string
	panelDir         func(domain string) string
	panelIncludeLine func(domain string) string
	// challengePath and challengeText are the Panel's ACME HTTP-01 file of a
	// site in the server's own syntax.
	challengePath func(domain string) string
	challengeText func(domain, challengeRoot string, allowAll bool) string
	// certificateLine is the directive a kept file names its certificate with.
	certificateLine func(cert string) string
	// validate checks the whole configuration; refusedLine says whether an
	// error is the server's own refusal of it, and its line; refusedReason is
	// the result's reason then.
	validate      func() error
	reload        func() error
	active        func() string
	refusedLine   func(error) (string, bool)
	refusedReason string
	// restoredServer is VhostRestoredError.Server ("" for nginx).
	restoredServer string
	// lock serializes every mutation of the server's tree.
	lock *sync.Mutex
	// measureKept and publishForProbe measure a kept file's validation
	// (managed_vhost_probe.go); nil where the server has no probe.
	measureKept     func(item ManagedVhostItem, challenge string) validationProbeResult
	publishForProbe func(item ManagedVhostItem) (string, string)
	// checkPairs (Apache; nginx: nil, its path is unchanged) loads every
	// certificate and key the enabled configuration names (A1b, review 3B
	// RB1/RB3: apache2ctl -t does not load them, and one bad pair stops
	// Apache on any reload). before: the check before any file of the batch
	// changes, which leaves out the files of domains (about to be written);
	// otherwise domains' files are the batch's own, named as such in the
	// refusal.
	checkPairs func(domains []string, before bool) error
	// putBackUnloaded (Apache): the put-back of a batch that was never
	// reloaded reloads nothing (Service unchanged), and a reload that
	// answered an error ends as one not shown running.
	putBackUnloaded bool
	// reloadProof, when set, is taken right before the reload; the function
	// it returns says after the reload whether the server runs as it must.
	// restart starts it again after a put-back and shows it running. nginx:
	// nil (its path is unchanged).
	reloadProof func() func() error
	restart     func() error
	// extraParts: the traffic log, the web server settings files and the
	// probe are rendered for this server (nginx). Without it an item that
	// carries one is refused, never dropped (refuseUnrendered).
	extraParts bool
}

// siteWriteDomains are the domains of a batch's planned or made writes.
func siteWriteDomains(plans []plannedSiteFileWrite) []string {
	domains := make([]string, 0, len(plans))
	for _, plan := range plans {
		domains = append(domains, plan.domain)
	}
	return domains
}

// apacheServerName names Apache in VhostRestoredError.Server.
const apacheServerName = "apache"

// siteFileServer is nginx's part of the engine: exactly the paths, words,
// commands and seams ApplyManagedVhosts used before the engine was shared.
func (ng *NginxGenerator) siteFileServer() siteFileServer {
	return siteFileServer{
		name:             "nginx",
		kind:             transport.SiteFileKindNginxVhost,
		paths:            vhostPaths,
		ownerDir:         OwnerIncludeDir,
		panelDir:         PanelManagedDir,
		panelIncludeLine: PanelManagedIncludeLine,
		challengePath:    ACMEChallengeFilePath,
		challengeText:    RenderACMEChallengeFileFor,
		certificateLine:  func(cert string) string { return "ssl_certificate " + cert + ";" },
		validate:         ng.ValidateNginx,
		reload:           ng.ReloadNginx,
		active:           ng.nginxServiceActive,
		refusedLine: func(err error) (string, bool) {
			var refused *NginxConfigRefusedError
			if errors.As(err, &refused) {
				return refused.FirstLine(), true
			}
			return "", false
		},
		refusedReason:   transport.SiteFileReasonNginxRefused,
		lock:            &nginxMutationMu,
		measureKept:     ng.measureKeptFileValidation,
		publishForProbe: ng.publishChallengeForProbe,
		extraParts:      true,
	}
}

// refuseUnrendered refuses a batch with an item that carries a part this
// server does not render: a site written without its part would be served
// without it (a traffic log not counted, a web setting not applied).
func (s siteFileServer) refuseUnrendered(items []ManagedVhostItem) error {
	if s.extraParts {
		return nil
	}
	for _, item := range items {
		switch {
		case item.TrafficLog != nil:
			return &WebServerFeatureRefusedError{Server: s.name, Feature: WebFeatureTrafficLog}
		case item.SiteParts != nil:
			return &WebServerFeatureRefusedError{Server: s.name, Feature: WebFeatureWebSettings}
		case !item.Probe.empty():
			return &WebServerFeatureRefusedError{Server: s.name, Feature: WebFeatureValidationProbe}
		}
	}
	return nil
}

// describeKeptFile is describeKeptFile with the server's certificate line.
func (s siteFileServer) describeKeptFile(result *transport.SiteFileResult, inspected siteFileInspection, item ManagedVhostItem) {
	if !siteFileKeptState(inspected.state) {
		return
	}
	if item.SSLCert != "" {
		result.CertificateReferenced = fileHasDirective(inspected.content, s.certificateLine(item.SSLCert))
	}
}

// challengeFileState is challengeFileState in the server's own syntax.
func (s siteFileServer) challengeFileState(item ManagedVhostItem) (plannedChallengeFile, string) {
	path := s.challengePath(item.Domain)
	plan := plannedChallengeFile{
		domain: item.Domain, path: path,
		sealed: []byte(SealManagedText(s.challengeText(item.Domain, item.ACMEChallengeRoot, item.ACMEAllowAll))),
	}
	plan.inspected = inspectSiteFile(path, nil, "")
	switch plan.inspected.state {
	case transport.SiteFileAbsent:
		return plan, transport.SiteFileChallengeAbsent
	case transport.SiteFileManagedUnchanged:
		if bytes.Equal(plan.inspected.content, plan.sealed) {
			return plan, transport.SiteFileChallengeUnchanged
		}
		return plan, transport.SiteFileChallengeDiffers
	}
	return plan, transport.SiteFileChallengeKept
}

// Features a web server may not render yet (D-055, A1a): a request that asks
// for one is refused with WebServerFeatureRefusedError naming it.
const (
	WebFeatureProjectType      = "project_type"
	WebFeatureProxy            = "proxy"
	WebFeatureAppInclude       = "application_include"
	WebFeatureRedirects        = "redirects"
	WebFeatureProtectedFolders = "protected_folders"
	WebFeatureWebSettings      = "web_settings"
	WebFeatureDirectives       = "customer_directives"
	WebFeaturePHPLimits        = "php_limits_include"
	WebFeatureMailAutoconfig   = "mail_autoconfig"
	WebFeaturePageCache        = "page_cache"
	WebFeatureTrafficLog       = "traffic_log"
	WebFeatureValidationProbe  = "validation_probe"
	WebFeatureForwardTarget    = "forwarding_target"
	WebFeaturePanelCertificate = "panel_certificate"
)

// WebServerFeatureRefusedError is a request a web server's writer does not
// render: it is refused as a whole, never written without the part. Code is
// transport.SiteWebServerFeatureRefused; Feature names the part.
//
// Web sunucusunun yazmadığı bir parça isteyen istek bütünüyle reddedilir;
// parça atlanarak asla yazılmaz.
type WebServerFeatureRefusedError struct {
	Server  string
	Feature string
	Detail  string
}

func (e *WebServerFeatureRefusedError) Error() string {
	text := fmt.Sprintf("%s: %s does not write %s for a site yet; nothing was written", transport.SiteWebServerFeatureRefused, e.Server, e.Feature)
	if e.Detail != "" {
		text += " (" + e.Detail + ")"
	}
	// D-024: who acts and the next step (review 1, S2). The site stays as
	// it was; the same change can be saved again once it is resolved. Fix
	// round 4 (review 3A, M1): Nginx is not offered beside an installed
	// Apache, which holds the web server's seat.
	text += ". Who acts: the server's administrator. Next: turn this setting off for the site and save again; " +
		"the site goes on serving its last written file meanwhile. Nginx writes this setting, but Nginx cannot be installed while an Apache is installed: " +
		"only after removing Apache (Remove in Components purges the package and keeps your added files aside) and installing Nginx from Components " +
		"would it be written"
	return text
}
