package services

import (
	"bytes"
	"crypto"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strconv"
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
// Fix round 2 (both re-checks of fix round 1) replaced a list of what is
// refused, written to follow OpenSSL's parser, with an allow list (below,
// before apachePEMBlocks). These rules are the Apache check's only (Nginx's
// `nginx -t` loads the pairs itself and its answer is unchanged). An expired
// certificate is not refused here.
//
// Apache yeniden yüklenmeden önce etkin yapılandırmanın andığı her sertifika
// ve anahtar birlikte yüklenir; Apache'nin TLS kitaplığının reddettiği her
// çift, izin listesinin dışındaki her biçim gibi, reddedilir.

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
	// ForAdministrator (fix round 1, review B R1): the refusal goes to the
	// server's administrator only (readiness in Components, the Agent's
	// log), so Error names the other site, its file and the cause. Without
	// it an Elsewhere refusal's Error is the sentence for whoever saved,
	// which names no other site, domain or path; AdministratorDetail holds
	// the rest.
	ForAdministrator bool
}

// The causes of a pair that does not load.
const (
	siteKeyPairUnreadable = "unreadable"
	siteKeyPairPassphrase = "passphrase"
	siteKeyPairMismatch   = "mismatch"
	siteKeyPairOther      = "other"
	// siteKeyPairWeak (A1b, RB1; fix round 2): a certificate of the file has
	// a key kind or a signature outside the allow list; the Cause names which
	// certificate of which file.
	siteKeyPairWeak = "weak"
	// siteKeyPairUnchecked: the configuration names the pair in a form
	// CelikPanel cannot check (a path with a variable).
	siteKeyPairUnchecked = "unchecked"
	// siteKeyPairUndecodable (fix round 1, review B M1; fix round 2): a
	// certificate, chain or key file is not in a form the allow list
	// accepts (a block that does not decode, another block name, a header
	// line, a second key); the Cause names the file and the line.
	siteKeyPairUndecodable = "undecodable"
)

func (e *SiteKeyPairRefusedError) Error() string {
	if e.Elsewhere {
		if e.ForAdministrator {
			return e.elsewhereError()
		}
		return e.elsewhereForTheOneWhoSaved()
	}
	text := transport.SiteWebServerKeyPairRefused + ": the certificate " + e.Cert + " and the key " + e.Key + " of " + e.Domain +
		" do not load together (" + strings.TrimSpace(e.Cause.Error()) + "): Apache would stop on its reload, so it was not reloaded with this change. " +
		"Who acts: the server's administrator, or whoever set this site's certificate. Next: "
	if e.Kind == siteKeyPairWeak || e.Kind == siteKeyPairUndecodable {
		// The cause names the file and the line (kept within the 300
		// characters a result's Detail carries).
		text = transport.SiteWebServerKeyPairRefused + ": the certificate and key of " + e.Domain + " are refused (" +
			strings.TrimSpace(e.Cause.Error()) + "): CelikPanel accepts on Apache only the forms its TLS library is measured to load, so Apache was " +
			"not reloaded with this change and the site keeps what it served. Who acts: whoever set this site's certificate (the one who uploaded " +
			"it replaces it), or the server's administrator. Next: "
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
		return "replace it with a certificate whose keys are RSA of at least 2048 bits, ECDSA on P-256, P-384 or P-521, or Ed25519, and that is " +
			"signed with SHA-256, SHA-384 or SHA-512, every certificate of its chain file included (a Let's Encrypt certificate is), or turn this site's HTTPS off first and then issue a " +
			"Let's Encrypt certificate for it (while its HTTPS still names this certificate, an issuance's own write is refused for it)"
	case siteKeyPairUndecodable:
		return "save the certificate file as CERTIFICATE blocks only (the site's certificate first, then its chain) and the key file as one " +
			"PRIVATE KEY, RSA PRIVATE KEY or EC PRIVATE KEY block without a passphrase, each block copied whole from its -----BEGIN line to its " +
			"-----END line (`openssl x509 -in FILE` and `openssl pkey -in FILE` print these forms), and upload them again, or turn this site's " +
			"HTTPS off first and then issue a Let's Encrypt certificate for it"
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
		". Next, for " + site + ": " + e.nextAction() + "; or turn its HTTPS off, or remove that site (saving or removing " + site +
		" is never refused for this); if " + e.File + " is a file of your own, correct it or turn it off (`a2dissite`); then save this change again"
}

// elsewhereForTheOneWhoSaved is an Elsewhere refusal's sentence for whoever
// saved the change (fix round 1, review B R1): it names no other site, domain
// or path; what and where is in AdministratorDetail, for the server's
// administrator.
func (e *SiteKeyPairRefusedError) elsewhereForTheOneWhoSaved() string {
	what := "this change was refused before any file changed"
	if e.Removal {
		what = "the site's removal was refused and its file stays"
	}
	// Kept within the 300 characters a result's Detail carries.
	return transport.SiteWebServerKeyPairRefused + ": another site's certificate must be corrected first, as Apache would stop on the reload: " +
		what + "; every site is served as before. Who acts: the server's administrator, who is told which. Next: save again once it is corrected"
}

// AdministratorDetail is the whole refusal for the server's administrator:
// for an Elsewhere refusal the other site's name, its file and the cause
// (never shown to whoever saved a change of another site); "" otherwise
// (Error says everything, and it is the saver's own site).
func (e *SiteKeyPairRefusedError) AdministratorDetail() string {
	if !e.Elsewhere {
		return ""
	}
	return e.elsewhereError()
}

// SiteKeyPairAdministratorDetail is AdministratorDetail of a pair refusal in
// err, or "".
func SiteKeyPairAdministratorDetail(err error) string {
	var refused *SiteKeyPairRefusedError
	if errors.As(err, &refused) {
		return refused.AdministratorDetail()
	}
	return ""
}

func (e *SiteKeyPairRefusedError) Unwrap() error { return e.Cause }

// The Apache pair check is an allow list (fix round 2, both re-checks of
// fix round 1): it accepts only forms read and understood here in full, each
// measured to load in Apache's TLS library on Debian 13 and Ubuntu 26.04,
// and refuses every other form with words the file's owner can act on. A
// pair outside the list that Apache would serve is a stated limit, never a
// silent difference. Accepted:
//   - the certificate file: blocks named exactly CERTIFICATE, without header
//     lines, each one certificate, the site's own first, its base64 wrapped
//     at 64 characters a line; lines outside the blocks only when they hold
//     no "-----" and no control character; lines may end in CRLF;
//   - the key file: one block named PRIVATE KEY (PKCS #8), RSA PRIVATE KEY or
//     EC PRIVATE KEY, without header lines (so never an encrypted key), for
//     an EC key optionally after one EC PARAMETERS block; the same rules for
//     a certificate file that holds its key;
//   - every certificate of the file, a self-signed one too: an RSA key of at
//     least 2048 bits, an ECDSA key on P-256, P-384 or P-521, or Ed25519;
//     signed with SHA-256, SHA-384 or SHA-512 with RSA (PKCS #1 v1.5 or PSS),
//     ECDSA with SHA-256, SHA-384 or SHA-512, or Ed25519;
//   - the key is the first certificate's.
// Bütün çift biçimleri bir izin listesine göre denetlenir; listede olmayan
// her biçim nedeni yazılarak reddedilir.

// apachePEMMaxBytes bounds a certificate or key file read for the check.
const apachePEMMaxBytes = 1 << 20

// apachePEMBlock is one block of a file: its name, contents and first line.
type apachePEMBlock struct {
	name string
	der  []byte
	line int
}

// apachePEMBlocks reads path strictly: every line outside a block holds no
// "-----", every block is "-----BEGIN NAME-----", base64 lines with no
// header, blank line or other character, and "-----END NAME-----". It
// returns the blocks, or the refusal naming the file and the line; err is a
// file that could not be read.
func apachePEMBlocks(path string) ([]apachePEMBlock, string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, "", err
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, apachePEMMaxBytes+1))
	if err != nil {
		return nil, "", err
	}
	if len(data) > apachePEMMaxBytes {
		return nil, fmt.Sprintf("the file %s is larger than %d bytes", path, apachePEMMaxBytes), nil
	}
	var blocks []apachePEMBlock
	var current *apachePEMBlock
	var body strings.Builder
	lines := strings.Split(string(data), "\n")
	if lines[len(lines)-1] == "" {
		// The file's last line end.
		lines = lines[:len(lines)-1]
	}
	for index, line := range lines {
		line = strings.TrimSuffix(line, "\r")
		number := index + 1
		at := func(what string) string { return fmt.Sprintf("the file %s, line %d: %s", path, number, what) }
		if current == nil {
			if strings.IndexFunc(line, func(r rune) bool { return r < 0x20 && r != '\t' || r == 0x7f }) >= 0 {
				return nil, at("a line outside the blocks holds a control character"), nil
			}
			if !strings.Contains(line, "-----") {
				continue
			}
			name, begins := strings.CutPrefix(line, "-----BEGIN ")
			name, ends := strings.CutSuffix(name, "-----")
			if !begins || !ends || name == "" {
				return nil, at("a line outside the blocks holds \"-----\" but is not a -----BEGIN line"), nil
			}
			current = &apachePEMBlock{name: name, line: number}
			body.Reset()
			continue
		}
		if line == "-----END "+current.name+"-----" {
			der, err := base64.StdEncoding.DecodeString(body.String())
			if err != nil || len(der) == 0 {
				return nil, at("the block " + current.name + " that begins on line " + strconv.Itoa(current.line) + " is not base64"), nil
			}
			current.der = der
			blocks = append(blocks, *current)
			current = nil
			continue
		}
		switch {
		case strings.Contains(line, ":"):
			return nil, at("a header line inside the block " + current.name + " (CelikPanel accepts blocks without headers)"), nil
		case strings.Contains(line, "-----"):
			return nil, at("the block " + current.name + " that begins on line " + strconv.Itoa(current.line) + " has no matching -----END line"), nil
		case line == "" || strings.Trim(line, "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/=") != "":
			return nil, at("the block " + current.name + " holds a line that is not base64"), nil
		case len(line) > 64 || body.Len()%64 != 0:
			// The form OpenSSL and Go write: 64 characters a line, the last
			// shorter.
			return nil, at("the block " + current.name + " is not wrapped at 64 characters a line"), nil
		}
		body.WriteString(line)
	}
	if current != nil {
		return nil, fmt.Sprintf("the file %s: the block %s that begins on line %d has no -----END line", path, current.name, current.line), nil
	}
	return blocks, "", nil
}

// apacheKeyNames are the key blocks the allow list accepts.
var apacheKeyNames = map[string]bool{"PRIVATE KEY": true, "RSA PRIVATE KEY": true, "EC PRIVATE KEY": true}

// apacheSplitBlocks sorts a file's blocks into certificates and keys;
// withKey says the file may hold the key. It returns the refusal's kind and
// words for a block outside the list.
func apacheSplitBlocks(path string, blocks []apachePEMBlock, withKey bool) (certs, keys []apachePEMBlock, kind, reason string) {
	for index, block := range blocks {
		switch {
		case block.name == "CERTIFICATE":
			certs = append(certs, block)
		case withKey && apacheKeyNames[block.name]:
			keys = append(keys, block)
		case withKey && block.name == "EC PARAMETERS" && index+1 < len(blocks) && apacheKeyNames[blocks[index+1].name]:
			// Only directly before the key; whether the key is an EC key is
			// checked when it is read.
		case withKey && block.name == "ENCRYPTED PRIVATE KEY":
			return nil, nil, siteKeyPairPassphrase, fmt.Sprintf("the file %s, line %d: an encrypted key", path, block.line)
		default:
			return nil, nil, siteKeyPairUndecodable, fmt.Sprintf("the file %s, line %d: a block named %s, which CelikPanel does not accept here "+
				"(only CERTIFICATE blocks, and one PRIVATE KEY, RSA PRIVATE KEY or EC PRIVATE KEY block)", path, block.line, block.name)
		}
	}
	return certs, keys, "", ""
}

// apacheReadKey reads the one key block; params says an EC PARAMETERS block
// stands before it.
func apacheReadKey(path string, block apachePEMBlock, params bool) (crypto.PublicKey, string) {
	var key any
	var err error
	switch block.name {
	case "RSA PRIVATE KEY":
		key, err = x509.ParsePKCS1PrivateKey(block.der)
	case "EC PRIVATE KEY":
		key, err = x509.ParseECPrivateKey(block.der)
	default:
		key, err = x509.ParsePKCS8PrivateKey(block.der)
	}
	where := fmt.Sprintf("the file %s, line %d: the %s block", path, block.line, block.name)
	if err != nil {
		return nil, where + " does not parse as a key CelikPanel accepts (" + strings.TrimSpace(err.Error()) + ")"
	}
	switch k := key.(type) {
	case *rsa.PrivateKey:
		if !params {
			return k.Public(), ""
		}
	case *ecdsa.PrivateKey:
		return k.Public(), ""
	case ed25519.PrivateKey:
		if !params {
			return k.Public(), ""
		}
	default:
		return nil, where + " holds a key of a kind CelikPanel does not accept"
	}
	return nil, where + " follows an EC PARAMETERS block but is not an EC key"
}

// apacheAllowedSignatures are the signature algorithms the allow list
// accepts.
var apacheAllowedSignatures = map[x509.SignatureAlgorithm]bool{
	x509.SHA256WithRSA: true, x509.SHA384WithRSA: true, x509.SHA512WithRSA: true,
	x509.SHA256WithRSAPSS: true, x509.SHA384WithRSAPSS: true, x509.SHA512WithRSAPSS: true,
	x509.ECDSAWithSHA256: true, x509.ECDSAWithSHA384: true, x509.ECDSAWithSHA512: true, x509.PureEd25519: true,
}

// apacheCertificateRefusal applies the key and signature list to one
// certificate of the file (position from 1), or "".
func apacheCertificateRefusal(path string, block apachePEMBlock, position int) (*x509.Certificate, string) {
	which := fmt.Sprintf("the site's own certificate (the file %s, line %d)", path, block.line)
	if position > 1 {
		which = fmt.Sprintf("certificate %d of the file %s (line %d, its chain)", position, path, block.line)
	}
	cert, err := x509.ParseCertificate(block.der)
	if err != nil {
		if strings.Contains(err.Error(), "unsupported elliptic curve") {
			return nil, which + " has an elliptic-curve key on a curve CelikPanel does not accept (only P-256, P-384 and P-521)"
		}
		return nil, which + " does not parse as a certificate (" + strings.TrimSpace(err.Error()) + ")"
	}
	switch k := cert.PublicKey.(type) {
	case *rsa.PublicKey:
		if bits := k.N.BitLen(); bits < apacheMinimumRSABits {
			return nil, fmt.Sprintf("%s has an RSA key of %d bits (CelikPanel accepts RSA keys of %d bits or more)", which, bits, apacheMinimumRSABits)
		}
	case *ecdsa.PublicKey:
		if name := k.Curve.Params().Name; name != "P-256" && name != "P-384" && name != "P-521" {
			return nil, which + " has an elliptic-curve key on " + name + " (CelikPanel accepts only P-256, P-384 and P-521)"
		}
	case ed25519.PublicKey:
	default:
		kind := "a " + cert.PublicKeyAlgorithm.String() + " key, a kind"
		if cert.PublicKeyAlgorithm == x509.UnknownPublicKeyAlgorithm {
			kind = "a key of another kind, which"
		}
		return nil, which + " has " + kind + " CelikPanel does not accept (RSA, ECDSA on P-256, P-384 or P-521, Ed25519)"
	}
	if !apacheAllowedSignatures[cert.SignatureAlgorithm] {
		signed := "signed with " + cert.SignatureAlgorithm.String()
		if cert.SignatureAlgorithm == x509.UnknownSignatureAlgorithm {
			signed = "signed with an algorithm CelikPanel does not accept"
		}
		reason := which + " is " + signed + " (CelikPanel accepts SHA-256, SHA-384 and SHA-512 with RSA or ECDSA, and Ed25519)"
		if position > 1 && bytes.Equal(cert.RawSubject, cert.RawIssuer) {
			reason += "; it is the chain's root, which a chain file does not need: remove that block, from its -----BEGIN line on line " +
				strconv.Itoa(block.line) + " to its -----END line, and save the file again"
		}
		return nil, reason
	}
	return cert, ""
}

// apacheMinimumRSABits is OpenSSL's security level 2 for RSA keys.
const apacheMinimumRSABits = 2048

// checkApacheKeyPair applies the allow list to one pair; a key "" is a
// certificate file that holds its key too, as Apache reads it then.
func checkApacheKeyPair(certPath, keyPath string) (kind, path string, cause error) {
	if strings.Contains(certPath, "${") || strings.Contains(keyPath, "${") {
		return siteKeyPairUnchecked, "", errors.New("its path holds a variable, which CelikPanel does not read")
	}
	read := func(file string) ([]apachePEMBlock, string, string, error) {
		blocks, reason, err := apachePEMBlocks(file)
		if err != nil {
			var pathErr *fs.PathError
			if errors.As(err, &pathErr) {
				return nil, siteKeyPairUnreadable, pathErr.Path, err
			}
			return nil, siteKeyPairUnreadable, file, err
		}
		if reason != "" {
			kind := siteKeyPairUndecodable
			if strings.Contains(reason, "a header line") && apacheHasEncryptionHeader(file) {
				kind = siteKeyPairPassphrase
			}
			return nil, kind, "", errors.New(reason)
		}
		return blocks, "", "", nil
	}
	certBlocks, kind, path, err := read(certPath)
	if err != nil {
		return kind, path, err
	}
	certs, keys, kind, reason := apacheSplitBlocks(certPath, certBlocks, keyPath == "")
	if reason != "" {
		return kind, "", errors.New(reason)
	}
	keyFile, keyBlocks := certPath, certBlocks
	if keyPath != "" {
		keyFile = keyPath
		if keyBlocks, kind, path, err = read(keyPath); err != nil {
			return kind, path, err
		}
		var stray []apachePEMBlock
		if stray, keys, kind, reason = apacheSplitBlocks(keyPath, keyBlocks, true); reason != "" {
			return kind, "", errors.New(reason)
		}
		if len(stray) > 0 {
			return siteKeyPairUndecodable, "", fmt.Errorf("the key file %s, line %d: a CERTIFICATE block (a key file holds only its key)", keyPath, stray[0].line)
		}
	}
	if len(certs) == 0 {
		return siteKeyPairUndecodable, "", fmt.Errorf("the file %s holds no CERTIFICATE block", certPath)
	}
	if len(keys) == 0 {
		return siteKeyPairUndecodable, "", fmt.Errorf("the file %s holds no PRIVATE KEY, RSA PRIVATE KEY or EC PRIVATE KEY block", keyFile)
	}
	if len(keys) != 1 {
		return siteKeyPairUndecodable, "", fmt.Errorf("the file %s holds %d key blocks (CelikPanel accepts exactly one)", keyFile, len(keys))
	}
	var leaf *x509.Certificate
	for index, block := range certs {
		cert, reason := apacheCertificateRefusal(certPath, block, index+1)
		if reason != "" {
			return siteKeyPairWeak, "", errors.New(reason)
		}
		if index == 0 {
			leaf = cert
		}
	}
	params := false
	for index, block := range keyBlocks {
		if block.name == "EC PARAMETERS" && index+1 < len(keyBlocks) && keyBlocks[index+1].line == keys[0].line {
			params = true
		}
	}
	public, reason := apacheReadKey(keyFile, keys[0], params)
	if reason != "" {
		return siteKeyPairUndecodable, "", errors.New(reason)
	}
	if equal, ok := public.(interface{ Equal(crypto.PublicKey) bool }); !ok || !equal.Equal(leaf.PublicKey) {
		return siteKeyPairMismatch, "", errors.New("the key is not the site's certificate's (private key does not match public key)")
	}
	return "", "", nil
}

// apacheHasEncryptionHeader: a key block's header says it is encrypted
// (the older form's Proc-Type: 4,ENCRYPTED).
func apacheHasEncryptionHeader(path string) bool {
	data, err := os.ReadFile(path)
	return err == nil && bytes.Contains(data, []byte("Proc-Type: 4,ENCRYPTED"))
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
