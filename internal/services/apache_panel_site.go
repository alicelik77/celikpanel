package services

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// The panel certificate's challenge site on Apache (A1b, decision 10 of the
// plan: the panel certificate). The panel serves HTTPS itself, on its own
// port; only certbot's HTTP-01 check for the panel's name passes through
// the web server on port 80. On an Nginx server that is an nginx server
// block (renderPanelACMEChallengeVhost); on Apache it is this virtual host,
// written as its own file in sites-available with its link, checked
// (apache2ctl -t and every key pair), reloaded and proved like a site's
// batch, and put back exactly on any failure.
//
// Panel sertifikasının doğrulama sitesi Apache'de: yalnız 80. kapıdaki
// HTTP-01 denetimi web sunucusundan geçer.

// RenderApachePanelChallengeSite is the panel name's port-80 virtual host:
// certbot's HTTP-01 check is answered from challengeRoot, everything else
// with 404 (as nginx's form without webmail answers).
func RenderApachePanelChallengeSite(domain, challengeRoot string) string {
	dir := challengeRoot + "/.well-known/acme-challenge"
	return "# Managed by CelikPanel. Kept active for certbot renewals.\n" +
		"<VirtualHost *:80>\n" +
		"    ServerName " + domain + "\n" +
		"    Alias /.well-known/acme-challenge/ " + dir + "/\n" +
		"    <Directory " + dir + ">\n" +
		"        Options None\n" +
		"        AllowOverride None\n" +
		"        Require all granted\n" +
		"        ForceType text/plain\n" +
		"    </Directory>\n" +
		"    RewriteEngine On\n" +
		"    RewriteRule \"!^/\\.well-known/acme-challenge/\" - [R=404,L]\n" +
		"</VirtualHost>\n"
}

var apachePanelSiteNameRE = regexp.MustCompile(`^celikpanel-panel-acme-[0-9a-f]{24}$`)

// ApplyVhostWithCommandRunner writes the panel certificate's challenge site
// name (only such a name: a site's file goes through the batch engine) with
// Apache's check and reload run by run. A file that is already this text and
// enabled changes nothing and reloads nothing. Before the reload every pair
// the configuration names is loaded; the reload is proved (its new
// generation in the protected view). A refusal before the reload puts the
// file back and reloads nothing; a failure after it puts the file back and
// ends as a site batch's does.
func (ag *ApacheGenerator) ApplyVhostWithCommandRunner(ctx context.Context, name, config string, run NginxCommandRunner) error {
	if !apachePanelSiteNameRE.MatchString(name) {
		return &WebServerFeatureRefusedError{Server: apacheServerName, Feature: WebFeaturePanelCertificate,
			Detail: "only the panel certificate's challenge site is written this way"}
	}
	if ctx == nil || run == nil {
		return errors.New("apache mutation command context and runner are required")
	}
	s := ag.siteFileServer()
	validate := func() error {
		if ag.validate != nil || apacheDir != "" {
			return ag.Validate()
		}
		output, err := run(ctx, "apache2ctl", "-t")
		if err != nil {
			return &ApacheConfigRefusedError{Output: strings.TrimSpace(string(output)), Cause: err}
		}
		return nil
	}
	reload := func() error {
		if ag.reload != nil || apacheDir != "" {
			return ag.Reload()
		}
		output, err := run(ctx, "systemctl", "reload", "apache2")
		if err != nil {
			return fmt.Errorf("apache reload failed: %s: %w", strings.TrimSpace(string(output)), err)
		}
		return nil
	}

	apacheMutationMu.Lock()
	defer apacheMutationMu.Unlock()
	available, enabled := apacheVhostPaths(name)
	previous, readErr := os.ReadFile(available)
	existed := readErr == nil
	if readErr != nil && !errors.Is(readErr, os.ErrNotExist) {
		return fmt.Errorf("read %s: %w", available, readErr)
	}
	linkTarget, linkErr := os.Readlink(enabled)
	hadLink := linkErr == nil
	if existed && bytes.Equal(previous, []byte(config)) && hadLink && linkTarget == available {
		return nil
	}
	var previousMode os.FileMode = 0o644
	if info, err := os.Stat(available); err == nil {
		previousMode = info.Mode().Perm()
	}
	restore := func() error {
		var errs []error
		if existed {
			errs = append(errs, atomicWriteSiteFile(available, previous, previousMode, rootFileOwnership()))
		} else if err := os.Remove(available); err != nil && !errors.Is(err, os.ErrNotExist) {
			errs = append(errs, err)
		}
		switch {
		case hadLink:
			errs = append(errs, atomicReplaceSymlink(enabled, linkTarget))
		default:
			if err := os.Remove(enabled); err != nil && !errors.Is(err, os.ErrNotExist) {
				errs = append(errs, err)
			}
		}
		return errors.Join(errs...)
	}
	if err := os.MkdirAll(filepath.Dir(available), 0o755); err != nil {
		return err
	}
	if err := atomicWriteSiteFile(available, []byte(config), 0o644, rootFileOwnership()); err != nil {
		return errors.Join(fmt.Errorf("write %s: %w", available, err), restore())
	}
	if !hadLink || linkTarget != available {
		if err := os.MkdirAll(filepath.Dir(enabled), 0o755); err != nil {
			return errors.Join(err, restore())
		}
		if err := atomicReplaceSymlink(enabled, available); err != nil {
			return errors.Join(fmt.Errorf("enable %s: %w", available, err), restore())
		}
	}
	if err := validate(); err != nil {
		return finishSiteFileUnloaded(s, fmt.Errorf("apache validation of the panel certificate's challenge site failed: %w", err), restore(), "")
	}
	// Fix round 2 (review A): the challenge site is written for the server's
	// administrator (the panel's own certificate), so a refusal names the other
	// site, its file and the cause, as readiness's does.
	if err := ApacheCheckConfiguredKeyPairsAt(apacheBase()); err != nil {
		return finishSiteFileUnloaded(s, err, restore(), "")
	}
	var prove func() error
	if s.reloadProof != nil {
		prove = s.reloadProof()
	}
	if err := reload(); err != nil {
		cause := fmt.Errorf("apache reload of the panel certificate's challenge site failed: %w", err)
		if prove != nil {
			var notTaken *SiteFileReloadNotTakenError
			if proofErr := prove(); errors.As(proofErr, &notTaken) {
				return finishSiteFileUnloaded(s, fmt.Errorf("%w (%v)", cause, proofErr), restore(), "")
			}
		}
		return finishSiteFileRestart(s, cause, restore())
	}
	if prove != nil {
		if err := prove(); err != nil {
			var notTaken *SiteFileReloadNotTakenError
			if errors.As(err, &notTaken) {
				return finishSiteFileUnloaded(s, fmt.Errorf("apache did not take the reload of the panel certificate's challenge site (%v)", err), restore(), "")
			}
			return finishSiteFileRestart(s, fmt.Errorf("apache was not shown running in its protected view after the reload of the panel certificate's challenge site (%v)", err), restore())
		}
	}
	return nil
}
