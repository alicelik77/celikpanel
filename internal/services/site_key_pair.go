package services

import (
	"crypto/tls"
	"encoding/pem"
	"errors"
	"fmt"
	"io/fs"
	"os"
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
// together. Kind is the cause (fix round 4, review 3B, S2), and the next
// action fits it.
type SiteKeyPairRefusedError struct {
	Domain, Cert, Key string
	Cause             error
	// Kind is one of the siteKeyPair* causes; Path the file that could not
	// be read (siteKeyPairUnreadable).
	Kind, Path string
}

// The causes of a pair that does not load.
const (
	siteKeyPairUnreadable = "unreadable"
	siteKeyPairPassphrase = "passphrase"
	siteKeyPairMismatch   = "mismatch"
	siteKeyPairOther      = "other"
)

func (e *SiteKeyPairRefusedError) Error() string {
	text := transport.SiteWebServerKeyPairRefused + ": the certificate " + e.Cert + " and the key " + e.Key + " of " + e.Domain +
		" do not load together (" + strings.TrimSpace(e.Cause.Error()) + "): Apache would stop on its reload, so it was not reloaded with this change. " +
		"Who acts: the server's administrator, or whoever set this site's certificate. Next: "
	switch e.Kind {
	case siteKeyPairUnreadable:
		return text + e.Path + " could not be read; root must be able to read it (check the file and its folders with `ls -la`), then save the change again"
	case siteKeyPairPassphrase:
		return text + "the key " + e.Key + " is protected by a passphrase, and Apache cannot start with it unattended; put the same key there without " +
			"a passphrase (`openssl pkey -in " + e.Key + " -out " + e.Key + ".new` asks for it once; then move " + e.Key + ".new over " + e.Key + ", keeping it readable by root only), or issue the site's certificate again, then save the change again"
	case siteKeyPairMismatch:
		return text + "put the key that belongs to the certificate beside it, or issue the site's certificate again, then save the change again"
	}
	return text + "the cause is as given above; issue the site's certificate again, then save the change again"
}

func (e *SiteKeyPairRefusedError) Unwrap() error { return e.Cause }

// siteKeyPairKind is the cause of a pair that did not load: a file that
// could not be read (the path), a key with a passphrase, a key that is not
// the certificate's, or anything else.
func siteKeyPairKind(key string, err error) (string, string) {
	var pathErr *fs.PathError
	if errors.As(err, &pathErr) {
		return siteKeyPairUnreadable, pathErr.Path
	}
	if strings.Contains(err.Error(), "private key does not match public key") {
		return siteKeyPairMismatch, ""
	}
	if siteKeyHasPassphrase(key) {
		return siteKeyPairPassphrase, ""
	}
	return siteKeyPairOther, ""
}

// siteKeyHasPassphrase says whether the key file holds a PEM key protected
// by a passphrase: PKCS#8's ENCRYPTED PRIVATE KEY, or the older form's
// Proc-Type header with ENCRYPTED.
func siteKeyHasPassphrase(key string) bool {
	data, err := os.ReadFile(key)
	if err != nil {
		return false
	}
	for {
		var block *pem.Block
		block, data = pem.Decode(data)
		if block == nil {
			return false
		}
		if block.Type == "ENCRYPTED PRIVATE KEY" || strings.Contains(block.Headers["Proc-Type"], "ENCRYPTED") {
			return true
		}
	}
}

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
			kind, path := siteKeyPairKind(item.SSLKey, err)
			return &SiteKeyPairRefusedError{Domain: item.Domain, Cert: item.SSLCert, Key: item.SSLKey, Cause: fmt.Errorf("%w", err), Kind: kind, Path: path}
		}
	}
	return nil
}
