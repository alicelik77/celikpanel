package services

import (
	"bytes"
	"crypto/dsa" //nolint:staticcheck // only read, to refuse a DSA key Apache's TLS library refuses
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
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
//
// Slice A1b (review 3B, RB1 and RB3): before any Apache reload every pair
// that Apache's enabled configuration names is loaded (apache_key_pairs.go),
// not only the batch's, and a pair is refused for a superset of what stops
// Apache. Measured on 19 December 2026 by reloading a virtual host with each
// pair (Debian 13: Apache 2.4.72, OpenSSL 3.5.10; Ubuntu 26.04: Apache
// 2.4.66, OpenSSL 3.5.5; both at OpenSSL's security level 2):
//   - stop Apache on both (AH00020 on the reload, AH00016 on a start): an
//     RSA key under 2048 bits in the certificate ("ee key too small") or in
//     a chain certificate ("ca key too small"), a P-192 key, and a block of
//     the file that does not parse;
//   - stop Apache on Ubuntu 26.04 only ("ca md too weak"): a certificate
//     that is not self-signed and is signed with MD5 or SHA-1, the
//     certificate itself or any certificate of the chain file, even one that
//     did not sign it; Debian 13 serves them;
//   - served on both: a self-signed certificate (the leaf or a root in the
//     chain file) signed with SHA-1, an expired certificate, another kind of
//     block (a CRL) in the file, Ed25519, P-256, RSA 2048 and 4096;
//   - a P-224 key does not stop Apache but is not served (no handshake
//     completed on either system).
// So this check refuses: an RSA or DSA key under 2048 bits, an elliptic
// curve under 256 bits (P-224 too: it never serves; Go cannot even read a
// curve smaller than P-224), a certificate of the file that is not
// self-signed and is signed with MD5 or SHA-1 (on both systems, so a pair
// accepted on Debian does not stop the same site moved to Ubuntu), and a
// certificate block that does not parse. A DSA key is refused by derivation
// (OpenSSL applies the same size rule; not measured). These rules are the
// Apache check's only (Nginx's `nginx -t` loads the pairs itself and its
// answer is unchanged). An expired certificate is not refused here.
//
// Apache yeniden yüklenmeden önce etkin yapılandırmanın andığı her sertifika
// ve anahtar birlikte yüklenir; Apache'nin TLS kitaplığının reddettiği her
// çift (2048 bitten kısa RSA, SHA-1/MD5 imza, okunamayan zincir) reddedilir.

// SiteKeyPairRefusedError is a certificate and key that do not load
// together, or that Apache's TLS library refuses. Kind is the cause (fix
// round 4, review 3B, S2), and the next action fits it.
type SiteKeyPairRefusedError struct {
	Domain, Cert, Key string
	Cause             error
	// Kind is one of the siteKeyPair* causes; Path the file that could not
	// be read (siteKeyPairUnreadable).
	Kind, Path string
	// Elsewhere (A1b, RB3): the pair is named by a file this batch does not
	// write (another site's, or one of the owner's), File; the batch was
	// refused before any file changed. Domain is that file's site name
	// (its ServerName), "" when it has none.
	Elsewhere bool
	File      string
	// Removal: the refusal is of a site's removal (nothing was removed).
	Removal bool
}

// The causes of a pair that does not load.
const (
	siteKeyPairUnreadable = "unreadable"
	siteKeyPairPassphrase = "passphrase"
	siteKeyPairMismatch   = "mismatch"
	siteKeyPairOther      = "other"
	// siteKeyPairWeak (A1b, RB1): the pair loads in Go, but Apache's TLS
	// library refuses it (key size, signature, a chain block that does not
	// parse); the Cause names which certificate of which file.
	siteKeyPairWeak = "weak"
	// siteKeyPairUnchecked: the configuration names the pair in a form
	// CelikPanel cannot check (a path with a variable).
	siteKeyPairUnchecked = "unchecked"
)

func (e *SiteKeyPairRefusedError) Error() string {
	if e.Elsewhere {
		return e.elsewhereError()
	}
	text := transport.SiteWebServerKeyPairRefused + ": the certificate " + e.Cert + " and the key " + e.Key + " of " + e.Domain +
		" do not load together (" + strings.TrimSpace(e.Cause.Error()) + "): Apache would stop on its reload, so it was not reloaded with this change. " +
		"Who acts: the server's administrator, or whoever set this site's certificate. Next: "
	if e.Kind == siteKeyPairWeak {
		text = transport.SiteWebServerKeyPairRefused + ": the certificate " + e.Cert + " of " + e.Domain + " is refused by Apache's TLS library (" +
			strings.TrimSpace(e.Cause.Error()) + "): Apache would stop on its reload, so it was not reloaded with this change and the site keeps " +
			"what it served. Who acts: whoever set this site's certificate (the one who uploaded it replaces it), or the server's administrator. Next: "
	}
	return text + e.nextAction() + ", then save the change again"
}

// nextAction is the action that fits the cause.
func (e *SiteKeyPairRefusedError) nextAction() string {
	switch e.Kind {
	case siteKeyPairUnreadable:
		return e.Path + " could not be read; root must be able to read it (check the file and its folders with `ls -la`)"
	case siteKeyPairPassphrase:
		return "the key " + e.Key + " is protected by a passphrase, and Apache cannot start with it unattended; put the same key there without " +
			"a passphrase (`openssl pkey -in " + e.Key + " -out " + e.Key + ".new` asks for it once; then move " + e.Key + ".new over " + e.Key + ", keeping it readable by root only), or issue the site's certificate again"
	case siteKeyPairMismatch:
		return "put the key that belongs to the certificate beside it, or issue the site's certificate again"
	case siteKeyPairWeak:
		return "replace it with a certificate whose keys are at least 2048-bit RSA or a 256-bit elliptic curve and that is signed with SHA-256 or stronger, " +
			"every certificate of its chain file included (a Let's Encrypt certificate is), or issue a Let's Encrypt certificate for the site"
	case siteKeyPairUnchecked:
		return "write the certificate's and the key's paths out in full in that file (CelikPanel does not read variables there)"
	}
	return "the cause is as given above; issue the site's certificate again"
}

// elsewhereError is the refusal of a batch (or a removal) because a pair
// that the batch does not name does not load (A1b, RB3): every reload of
// Apache would stop it while that pair is enabled, so nothing was changed.
// The site the pair belongs to is never changed or turned off by CelikPanel;
// saving that site with another certificate, without HTTPS, or removing it
// is never refused for this (its own file is not checked before it is
// written, only after, together with everything else).
func (e *SiteKeyPairRefusedError) elsewhereError() string {
	site := e.Domain
	if site == "" {
		site = "a site without a name"
	}
	what := "this change was refused before any file changed"
	if e.Removal {
		what = "the site's removal was refused and its file is in place"
	}
	pair := "the certificate " + e.Cert + " and the key " + e.Key
	if e.Key == "" {
		pair = "the certificate and key in " + e.Cert
	}
	return transport.SiteWebServerKeyPairRefused + ": " + pair + ", named by " + e.File + " (" + site + "), do not load in Apache (" +
		strings.TrimSpace(e.Cause.Error()) + "). Every reload of Apache would stop it while that file is enabled, so " + what +
		"; Apache keeps serving every site as before. Who acts: the server's administrator, or whoever set the certificate of " + site +
		". Next: " + e.nextAction() + " for " + site + ", or turn its HTTPS off, or remove that site (saving or removing " + site +
		" is never refused for this); if " + e.File + " is a file of your own, correct it or turn it off (`a2dissite`); then save this change again"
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

// siteKeyPairLoader loads a pair (a test seam). A key "" is a certificate
// file that holds its key too, as Apache reads it then.
var siteKeyPairLoader = func(cert, key string) error {
	if key == "" {
		key = cert
	}
	_, err := tls.LoadX509KeyPair(cert, key)
	return err
}

// apacheMinimumKeyBits is OpenSSL's security level 2 (112 bits of security):
// RSA and DSA keys of 2048 bits; elliptic curves of 256 bits (level 2
// accepts P-224 when loading, but no handshake with it was measured to
// complete, so a site with it would serve nothing over HTTPS).
const (
	apacheMinimumRSABits   = 2048
	apacheMinimumCurveBits = 256
)

// apacheTLSLibraryRefusal reads every certificate block of a certificate
// file (the leaf, then its chain, as mod_ssl's
// SSL_CTX_use_certificate_chain_file reads them) and says what Apache's TLS
// library would refuse at its security level 2, or "" when nothing. Blocks
// of another type are skipped, as OpenSSL skips them.
func apacheTLSLibraryRefusal(certPath string) string {
	data, err := os.ReadFile(certPath)
	if err != nil {
		return "" // the loader names the unreadable file
	}
	position := 0
	for {
		var block *pem.Block
		block, data = pem.Decode(data)
		if block == nil {
			return ""
		}
		if block.Type != "CERTIFICATE" && block.Type != "TRUSTED CERTIFICATE" {
			continue
		}
		position++
		which := "the site's own certificate"
		if position > 1 {
			which = fmt.Sprintf("certificate %d of the file (its chain)", position)
		}
		cert, err := x509.ParseCertificate(block.Bytes)
		if err != nil {
			return which + " does not parse (" + strings.TrimSpace(err.Error()) + ")"
		}
		name := cert.Subject.CommonName
		if name == "" {
			name = cert.Subject.String()
		}
		if reason := apacheWeakPublicKey(cert.PublicKey); reason != "" {
			return fmt.Sprintf("%s, %q, has %s", which, name, reason)
		}
		if reason := apacheWeakSignature(cert); reason != "" {
			return fmt.Sprintf("%s, %q, is %s", which, name, reason)
		}
	}
}

// apacheWeakPublicKey: a key size under security level 2, or "".
func apacheWeakPublicKey(key any) string {
	switch k := key.(type) {
	case *rsa.PublicKey:
		if bits := k.N.BitLen(); bits < apacheMinimumRSABits {
			return fmt.Sprintf("an RSA key of %d bits (Apache's TLS library refuses RSA keys under %d bits)", bits, apacheMinimumRSABits)
		}
	case *dsa.PublicKey:
		if bits := k.P.BitLen(); bits < apacheMinimumRSABits {
			return fmt.Sprintf("a DSA key of %d bits (Apache's TLS library refuses DSA keys under %d bits)", bits, apacheMinimumRSABits)
		}
	case *ecdsa.PublicKey:
		if bits := k.Curve.Params().BitSize; bits < apacheMinimumCurveBits {
			return fmt.Sprintf("an elliptic-curve key of %d bits (Apache's TLS library does not serve curves under %d bits)", bits, apacheMinimumCurveBits)
		}
	case ed25519.PublicKey:
	}
	return ""
}

// apacheWeakSignature: a certificate signed with MD5 or SHA-1 (or MD2) that
// is not self-signed, or "". OpenSSL does not check a self-signed
// certificate's own signature; it takes a certificate as self-signed when
// its issuer is its subject and its authority key identifier, when it has
// one, is its own key identifier (X509_check_issued of itself).
func apacheWeakSignature(cert *x509.Certificate) string {
	switch cert.SignatureAlgorithm {
	case x509.MD2WithRSA, x509.MD5WithRSA, x509.SHA1WithRSA, x509.DSAWithSHA1, x509.ECDSAWithSHA1:
	default:
		return ""
	}
	if bytes.Equal(cert.RawSubject, cert.RawIssuer) &&
		(len(cert.AuthorityKeyId) == 0 || len(cert.SubjectKeyId) == 0 || bytes.Equal(cert.AuthorityKeyId, cert.SubjectKeyId)) {
		return ""
	}
	return "signed with " + cert.SignatureAlgorithm.String() + " (Apache's TLS library refuses MD5 and SHA-1 signatures)"
}

// checkApacheKeyPair loads one pair and applies the TLS library's rules.
func checkApacheKeyPair(cert, key string) (kind, path string, cause error) {
	if strings.Contains(cert, "${") || strings.Contains(key, "${") {
		return siteKeyPairUnchecked, "", errors.New("its path holds a variable, which CelikPanel does not read")
	}
	if err := siteKeyPairLoader(cert, key); err != nil {
		readKey := key
		if readKey == "" {
			readKey = cert
		}
		kind, path := siteKeyPairKind(readKey, err)
		return kind, path, fmt.Errorf("%w", err)
	}
	if reason := apacheTLSLibraryRefusal(cert); reason != "" {
		return siteKeyPairWeak, "", errors.New(reason)
	}
	return "", "", nil
}

// checkSiteKeyPairs loads every certificate and key the batch names, in the
// batch's order; the first that does not load is the refusal.
func checkSiteKeyPairs(items []ManagedVhostItem) error {
	for _, item := range items {
		if item.SSLCert == "" || item.SSLKey == "" {
			continue
		}
		if kind, path, cause := checkApacheKeyPair(item.SSLCert, item.SSLKey); cause != nil {
			return &SiteKeyPairRefusedError{Domain: item.Domain, Cert: item.SSLCert, Key: item.SSLKey, Cause: cause, Kind: kind, Path: path}
		}
	}
	return nil
}
