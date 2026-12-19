package services

import (
	"crypto/tls"
	"fmt"
	"strings"

	"github.com/alicelik/celikpanel/internal/transport"
)

// Fix round 3, decision 3 (D-055, A1a): apache2ctl -t does not load a
// site's certificate and key (mod_ssl loads them only when the configuration
// is applied), and a pair that does not match stops Apache on its reload:
// measured on Debian 13 on 19 December 2026 through the Agent's own write
// path, the write was recorded as applied while Apache's master exited
// ("AH00020: Configuration Failed, exiting") and every site was refused.
// Before an Apache reload every pair a batch names is loaded together here.
//
// Apache yeniden yüklenmeden önce toplu yazmanın andığı her sertifika ve
// anahtar birlikte yüklenir; uyuşmayan çift Apache'yi durdururdu.

// SiteKeyPairRefusedError is a site's certificate and key that do not load
// together.
type SiteKeyPairRefusedError struct {
	Domain, Cert, Key string
	Cause             error
}

func (e *SiteKeyPairRefusedError) Error() string {
	return transport.SiteWebServerKeyPairRefused + ": the certificate " + e.Cert + " and the key " + e.Key + " of " + e.Domain +
		" do not load together (" + strings.TrimSpace(e.Cause.Error()) + "): Apache would stop on its reload, so it was not reloaded with this change. " +
		"Who acts: the server's administrator, or whoever set this site's certificate. " +
		"Next: put the key that belongs to the certificate beside it, or issue the site's certificate again, then save the change again"
}

func (e *SiteKeyPairRefusedError) Unwrap() error { return e.Cause }

// siteKeyPairLoader loads a pair (a test seam).
var siteKeyPairLoader = func(cert, key string) error {
	_, err := tls.LoadX509KeyPair(cert, key)
	return err
}

// checkSiteKeyPairs loads every certificate and key the batch names, in the
// batch's order; the first that does not load is the refusal.
func checkSiteKeyPairs(items []ManagedVhostItem) error {
	for _, item := range items {
		if item.SSLCert == "" || item.SSLKey == "" {
			continue
		}
		if err := siteKeyPairLoader(item.SSLCert, item.SSLKey); err != nil {
			return &SiteKeyPairRefusedError{Domain: item.Domain, Cert: item.SSLCert, Key: item.SSLKey, Cause: fmt.Errorf("%w", err)}
		}
	}
	return nil
}
