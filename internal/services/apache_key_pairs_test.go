package services

import (
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/md5"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha1"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/pem"
	"errors"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

// Slice A1b (review 3B, RB1): the pair check refuses a superset of what stops
// Apache, with real keys generated here. The table's rows are the cases
// measured on Debian 13 and Ubuntu 26.04 on 19 December 2026 (see
// site_key_pair.go): "stops" is what stopped Apache on at least one of them,
// "served" what both served.

type testIssuer struct {
	cert *x509.Certificate
	der  []byte
	key  crypto.Signer
}

func testKey(t *testing.T, kind string) crypto.Signer {
	t.Helper()
	var key crypto.Signer
	var err error
	switch kind {
	case "rsa1024":
		key, err = rsa.GenerateKey(rand.Reader, 1024)
	case "rsa2048":
		key, err = rsa.GenerateKey(rand.Reader, 2048)
	case "p224":
		key, err = ecdsa.GenerateKey(elliptic.P224(), rand.Reader)
	case "p256":
		key, err = ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	case "ed25519":
		_, key, err = ed25519.GenerateKey(rand.Reader)
	default:
		t.Fatalf("key kind %s", kind)
	}
	if err != nil {
		t.Fatal(err)
	}
	return key
}

var testSerial int64 = 100

// testCert makes a certificate for key, signed by issuer (nil: self-signed)
// with SHA-256; digest "sha1" or "md5" re-signs it with that digest (RSA
// issuers only), which Go does not make itself.
func testCert(t *testing.T, name string, key crypto.Signer, issuer *testIssuer, ca bool, digest string, notAfter time.Time) *testIssuer {
	t.Helper()
	testSerial++
	template := &x509.Certificate{SerialNumber: big.NewInt(testSerial), Subject: pkix.Name{CommonName: name},
		NotBefore: time.Now().Add(-48 * time.Hour), NotAfter: notAfter, DNSNames: []string{name},
		BasicConstraintsValid: true, IsCA: ca}
	if ca {
		template.KeyUsage = x509.KeyUsageCertSign | x509.KeyUsageCRLSign
		template.DNSNames = nil
	}
	parent, signer := template, key
	if issuer != nil {
		parent, signer = issuer.cert, issuer.key
	}
	der, err := x509.CreateCertificate(rand.Reader, template, parent, key.Public(), signer)
	if err != nil {
		t.Fatal(err)
	}
	if digest != "" {
		der = resignWithWeakDigest(t, der, signer, digest)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	return &testIssuer{cert: cert, der: der, key: key}
}

// resignWithWeakDigest replaces the certificate's signature algorithm (in
// the TBS and outside it) and signs it again with SHA-1 or MD5 (RSA), or
// (fix round 1, review B M2) "ecdsa-sha1" (an ECDSA issuer), "pss-sha1"
// (RSA-PSS with SHA-1, which Go cannot name) or "oiw-sha1" (the old OIW
// sha1WithRSA identifier, which Go cannot name).
func resignWithWeakDigest(t *testing.T, der []byte, signer crypto.Signer, digest string) []byte {
	t.Helper()
	if digest == "ecdsa-sha1" || digest == "pss-sha1" || digest == "oiw-sha1" {
		return resignWithOtherAlgorithm(t, der, signer, digest)
	}
	rsaKey, ok := signer.(*rsa.PrivateKey)
	if !ok {
		t.Fatal("a weak digest is made with an RSA issuer only")
	}
	var outer struct {
		TBS asn1.RawValue
		Alg asn1.RawValue
		Sig asn1.BitString
	}
	if _, err := asn1.Unmarshal(der, &outer); err != nil {
		t.Fatal(err)
	}
	var fields []asn1.RawValue
	if _, err := asn1.Unmarshal(outer.TBS.FullBytes, &fields); err != nil {
		t.Fatal(err)
	}
	oid, hash := asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 1, 5}, crypto.SHA1
	if digest == "md5" {
		oid, hash = asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 1, 4}, crypto.MD5
	}
	alg, err := asn1.Marshal(pkix.AlgorithmIdentifier{Algorithm: oid, Parameters: asn1.NullRawValue})
	if err != nil {
		t.Fatal(err)
	}
	// TBSCertificate: [0] version, serial, signature, ...
	fields[2] = asn1.RawValue{FullBytes: alg}
	tbs, err := asn1.Marshal(fields)
	if err != nil {
		t.Fatal(err)
	}
	var sum []byte
	if hash == crypto.SHA1 {
		value := sha1.Sum(tbs)
		sum = value[:]
	} else {
		value := md5.Sum(tbs)
		sum = value[:]
	}
	signature, err := rsa.SignPKCS1v15(rand.Reader, rsaKey, hash, sum)
	if err != nil {
		t.Fatal(err)
	}
	out, err := asn1.Marshal(struct {
		TBS asn1.RawValue
		Alg asn1.RawValue
		Sig asn1.BitString
	}{asn1.RawValue{FullBytes: tbs}, asn1.RawValue{FullBytes: alg}, asn1.BitString{Bytes: signature, BitLength: len(signature) * 8}})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// resignWithOtherAlgorithm is resignWithWeakDigest for the algorithms of
// fix round 1.
func resignWithOtherAlgorithm(t *testing.T, der []byte, signer crypto.Signer, digest string) []byte {
	t.Helper()
	var outer struct {
		TBS asn1.RawValue
		Alg asn1.RawValue
		Sig asn1.BitString
	}
	if _, err := asn1.Unmarshal(der, &outer); err != nil {
		t.Fatal(err)
	}
	var fields []asn1.RawValue
	if _, err := asn1.Unmarshal(outer.TBS.FullBytes, &fields); err != nil {
		t.Fatal(err)
	}
	var alg []byte
	var err error
	switch digest {
	case "ecdsa-sha1":
		alg, err = asn1.Marshal(struct{ Algorithm asn1.ObjectIdentifier }{asn1.ObjectIdentifier{1, 2, 840, 10045, 4, 1}})
	case "pss-sha1":
		// RSASSA-PSS with every parameter at its default: SHA-1, MGF1 with
		// SHA-1, a 20-byte salt (RFC 4055).
		alg, err = asn1.Marshal(pkix.AlgorithmIdentifier{Algorithm: asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 1, 10},
			Parameters: asn1.RawValue{FullBytes: []byte{0x30, 0x00}}})
	case "oiw-sha1":
		alg, err = asn1.Marshal(pkix.AlgorithmIdentifier{Algorithm: asn1.ObjectIdentifier{1, 3, 14, 3, 2, 29}, Parameters: asn1.NullRawValue})
	}
	if err != nil {
		t.Fatal(err)
	}
	fields[2] = asn1.RawValue{FullBytes: alg}
	tbs, err := asn1.Marshal(fields)
	if err != nil {
		t.Fatal(err)
	}
	value := sha1.Sum(tbs)
	var signature []byte
	switch digest {
	case "ecdsa-sha1":
		key, ok := signer.(*ecdsa.PrivateKey)
		if !ok {
			t.Fatal("ecdsa-sha1 needs an ECDSA issuer")
		}
		signature, err = ecdsa.SignASN1(rand.Reader, key, value[:])
	case "pss-sha1":
		signature, err = rsa.SignPSS(rand.Reader, signer.(*rsa.PrivateKey), crypto.SHA1, value[:], &rsa.PSSOptions{SaltLength: 20})
	default:
		signature, err = rsa.SignPKCS1v15(rand.Reader, signer.(*rsa.PrivateKey), crypto.SHA1, value[:])
	}
	if err != nil {
		t.Fatal(err)
	}
	out, err := asn1.Marshal(struct {
		TBS asn1.RawValue
		Alg asn1.RawValue
		Sig asn1.BitString
	}{asn1.RawValue{FullBytes: tbs}, asn1.RawValue{FullBytes: alg}, asn1.BitString{Bytes: signature, BitLength: len(signature) * 8}})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// selfSignedWithAuthorityKeyID is a self-signed RSA certificate for name,
// signed again with SHA-1, whose authority key identifier names its own key
// id and the serial serial (nil: its own serial).
func selfSignedWithAuthorityKeyID(t *testing.T, name string, key *rsa.PrivateKey, serial *big.Int) *testIssuer {
	t.Helper()
	testSerial++
	if serial == nil {
		serial = big.NewInt(testSerial)
	}
	keyID := []byte{1, 2, 3, 4, 5, 6, 7, 8}
	akid, err := asn1.Marshal(struct {
		KeyID  []byte   `asn1:"optional,tag:0"`
		Serial *big.Int `asn1:"optional,tag:2"`
	}{keyID, serial})
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{SerialNumber: big.NewInt(testSerial), Subject: pkix.Name{CommonName: name}, DNSNames: []string{name},
		NotBefore: time.Now().Add(-48 * time.Hour), NotAfter: time.Now().Add(30 * 24 * time.Hour), SubjectKeyId: keyID,
		ExtraExtensions: []pkix.Extension{{Id: asn1.ObjectIdentifier{2, 5, 29, 35}, Value: akid}}}
	der, err := x509.CreateCertificate(rand.Reader, template, template, key.Public(), key)
	if err != nil {
		t.Fatal(err)
	}
	der = resignWithWeakDigest(t, der, key, "sha1")
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	return &testIssuer{cert: cert, der: der, key: key}
}

func writePEM(t *testing.T, path string, blocks ...*pem.Block) string {
	t.Helper()
	var data []byte
	for _, block := range blocks {
		data = append(data, pem.EncodeToMemory(block)...)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func keyBlock(t *testing.T, key crypto.Signer) *pem.Block {
	t.Helper()
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	return &pem.Block{Type: "PRIVATE KEY", Bytes: der}
}

func certBlock(c *testIssuer) *pem.Block { return &pem.Block{Type: "CERTIFICATE", Bytes: c.der} }

func TestApacheKeyPairCheckRefusesWhatStopsApache(t *testing.T) {
	dir := t.TempDir()
	later := time.Now().Add(30 * 24 * time.Hour)
	root := testCert(t, "root", testKey(t, "rsa2048"), nil, true, "", later)
	inter := testCert(t, "inter", testKey(t, "rsa2048"), root, true, "", later)
	interSHA1 := testCert(t, "inter-sha1", testKey(t, "rsa2048"), root, true, "sha1", later)
	interMD5 := testCert(t, "inter-md5", testKey(t, "rsa2048"), root, true, "md5", later)
	interWeak := testCert(t, "inter-weak", testKey(t, "rsa1024"), root, true, "", later)
	rootSHA1 := testCert(t, "root-sha1", testKey(t, "rsa2048"), nil, true, "sha1", later)
	interPSS := testCert(t, "inter-pss-sha1", testKey(t, "rsa2048"), root, true, "pss-sha1", later)
	interOIW := testCert(t, "inter-oiw-sha1", testKey(t, "rsa2048"), root, true, "oiw-sha1", later)

	type row struct {
		name, keyKind string
		issuer        *testIssuer
		digest        string
		chain         []*pem.Block
		expired       bool
		refused       bool
		cause         string
	}
	garbage := &pem.Block{Type: "CERTIFICATE", Bytes: []byte("not a certificate")}
	crl := &pem.Block{Type: "X509 CRL", Bytes: []byte("not looked at")}
	rows := []row{
		{name: "good-rsa2048", keyKind: "rsa2048", issuer: inter, chain: []*pem.Block{certBlock(inter)}},
		{name: "good-p256", keyKind: "p256", issuer: inter, chain: []*pem.Block{certBlock(inter)}},
		{name: "good-ed25519", keyKind: "ed25519", issuer: inter, chain: []*pem.Block{certBlock(inter)}},
		{name: "good-leaf-only", keyKind: "p256", issuer: inter},
		{name: "leaf-rsa1024 (stops both)", keyKind: "rsa1024", issuer: inter, chain: []*pem.Block{certBlock(inter)}, refused: true, cause: "an RSA key of 1024 bits"},
		{name: "leaf-p224 (never served)", keyKind: "p224", issuer: inter, refused: true, cause: "an elliptic-curve key of 224 bits"},
		{name: "leaf signed with SHA-1 (stops Ubuntu)", keyKind: "p256", issuer: inter, digest: "sha1", refused: true, cause: "signed with SHA1-RSA"},
		{name: "leaf signed with MD5 (stops Ubuntu)", keyKind: "p256", issuer: inter, digest: "md5", refused: true, cause: "signed with MD5-RSA"},
		{name: "chain certificate signed with SHA-1 (stops Ubuntu)", keyKind: "p256", issuer: interSHA1, chain: []*pem.Block{certBlock(interSHA1)}, refused: true, cause: "signed with SHA1-RSA"},
		{name: "chain certificate signed with MD5 (stops Ubuntu)", keyKind: "p256", issuer: interMD5, chain: []*pem.Block{certBlock(interMD5)}, refused: true, cause: "signed with MD5-RSA"},
		{name: "chain certificate with a 1024-bit key (stops both)", keyKind: "p256", issuer: interWeak, chain: []*pem.Block{certBlock(interWeak)}, refused: true, cause: "an RSA key of 1024 bits"},
		{name: "unrelated SHA-1 chain certificate (stops Ubuntu)", keyKind: "p256", issuer: inter, chain: []*pem.Block{certBlock(interSHA1)}, refused: true, cause: "signed with SHA1-RSA"},
		{name: "self-signed SHA-1 root in the chain (served)", keyKind: "p256", issuer: inter, chain: []*pem.Block{certBlock(inter), certBlock(rootSHA1)}},
		{name: "self-signed SHA-1 leaf (served)", keyKind: "rsa2048", digest: "sha1"},
		{name: "self-signed 1024-bit leaf (stops both)", keyKind: "rsa1024", refused: true, cause: "an RSA key of 1024 bits"},
		{name: "a chain block that does not parse (stops both)", keyKind: "p256", issuer: inter, chain: []*pem.Block{certBlock(inter), garbage}, refused: true, cause: "does not parse"},
		{name: "a CRL in the file (served)", keyKind: "p256", issuer: inter, chain: []*pem.Block{certBlock(inter), crl}},
		{name: "an expired certificate (served)", keyKind: "p256", issuer: inter, chain: []*pem.Block{certBlock(inter)}, expired: true},
		// Fix round 1 (review B M2): RSA-PSS with SHA-1, which Go cannot name
		// (measured with OpenSSL 3.5.10 by review B: 64 bits), and the old
		// OIW SHA-1 identifier (Go reads it as SHA1-RSA).
		{name: "chain certificate signed RSA-PSS with SHA-1", keyKind: "p256", issuer: interPSS, chain: []*pem.Block{certBlock(interPSS)}, refused: true, cause: "signed with an algorithm CelikPanel cannot name (algorithm 1.2.840.113549.1.1.10)"},
		{name: "chain certificate signed with the OIW SHA-1 identifier", keyKind: "p256", issuer: interOIW, chain: []*pem.Block{certBlock(interOIW)}, refused: true, cause: "signed with SHA1-RSA"},
	}
	for _, tc := range rows {
		t.Run(tc.name, func(t *testing.T) {
			key := testKey(t, tc.keyKind)
			notAfter := later
			if tc.expired {
				notAfter = time.Now().Add(-24 * time.Hour)
			}
			leaf := testCert(t, "leaf.example", key, tc.issuer, false, tc.digest, notAfter)
			certPath := writePEM(t, filepath.Join(dir, "c.pem"), append([]*pem.Block{certBlock(leaf)}, tc.chain...)...)
			keyPath := writePEM(t, filepath.Join(dir, "k.pem"), keyBlock(t, key))
			check(t, certPath, keyPath, tc.refused, tc.cause)
		})
	}
	// A key that does not belong to the certificate; the key inside the
	// certificate file (no SSLCertificateKeyFile).
	key := testKey(t, "p256")
	leaf := testCert(t, "pair", key, inter, false, "", later)
	certPath := writePEM(t, filepath.Join(dir, "pair.pem"), certBlock(leaf), certBlock(inter))
	other := writePEM(t, filepath.Join(dir, "other.key"), keyBlock(t, testKey(t, "p256")))
	if kind, _, err := checkApacheKeyPair(certPath, other); err == nil || kind != siteKeyPairMismatch {
		t.Fatalf("a key of another certificate: %s %v", kind, err)
	}
	both := writePEM(t, filepath.Join(dir, "both.pem"), certBlock(leaf), keyBlock(t, key))
	if _, _, err := checkApacheKeyPair(both, ""); err != nil {
		t.Fatalf("the key in the certificate's own file loads: %v", err)
	}
	if kind, _, err := checkApacheKeyPair("${APACHE_CERT}", ""); err == nil || kind != siteKeyPairUnchecked {
		t.Fatalf("a path with a variable is not checked and refused: %s %v", kind, err)
	}
}

func check(t *testing.T, certPath, keyPath string, refused bool, cause string) {
	t.Helper()
	kind, _, err := checkApacheKeyPair(certPath, keyPath)
	if !refused {
		if err != nil {
			t.Fatalf("Apache serves this pair; the check must load it: %v", err)
		}
		return
	}
	if err == nil || kind != siteKeyPairWeak || !strings.Contains(err.Error(), cause) {
		t.Fatalf("want a %q refusal, got %s %v", cause, kind, err)
	}
	refusal := &SiteKeyPairRefusedError{Domain: "w.example", Cert: certPath, Key: keyPath, Kind: kind, Cause: err}
	for _, part := range []string{transport.SiteWebServerKeyPairRefused, "is refused by Apache's TLS library", cause,
		"Who acts: whoever set this site's certificate (the one who uploaded it replaces it)",
		"Next: replace it with a certificate whose keys are at least 2048-bit RSA or a 256-bit elliptic curve"} {
		if !strings.Contains(refusal.Error(), part) {
			t.Fatalf("the refusal lacks %q: %v", part, refusal)
		}
	}
}

// The enabled configuration is read as Apache reads it: apache2.conf, its
// Include and IncludeOptional (globs, folders, relative to the server root),
// every virtual host's pairs with its ServerName and file, and server-level
// pairs.
func TestApacheConfiguredPairsAreReadAsApacheReadsThem(t *testing.T) {
	root := t.TempDir()
	write := func(rel, text string) string {
		path := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}
	write("apache2.conf", "ServerRoot /etc/apache2\nInclude ports.conf\nIncludeOptional conf-enabled/*.conf\nIncludeOptional sites-enabled/*.conf\nIncludeOptional extra/\n")
	write("ports.conf", "Listen 80\n<IfModule ssl_module>\n    Listen 443\n</IfModule>\n")
	write("conf-enabled/global.conf", "SSLCertificateFile /srv/global.crt\nSSLCertificateKeyFile /srv/global.key\n")
	available := write("sites-available/a.example.conf", "<VirtualHost *:443>\n    ServerName A.Example\n    SSLCertificateFile \"/srv/a.crt\"\n"+
		"    SSLCertificateKeyFile /srv/a.key\n    IncludeOptional celikpanel-managed.d/a.example/*.conf\n</VirtualHost>\n")
	write("celikpanel-managed.d/a.example/extra.conf", "SSLCertificateFile /srv/a2.crt\n")
	if err := os.MkdirAll(filepath.Join(root, "sites-enabled"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(available, filepath.Join(root, "sites-enabled", "a.example.conf")); err != nil {
		t.Fatal(err)
	}
	write("sites-available/off.example.conf", "<VirtualHost *:443>\nSSLCertificateFile /srv/off.crt\n</VirtualHost>\n")
	write("extra/owner.conf", "<VirtualHost *:8443>\n    ServerName owner.example\n    SSLCertificateFile /srv/owner.crt \\\n\n</VirtualHost>\n# SSLCertificateFile /srv/comment.crt\n")
	pairs, err := apacheConfiguredPairs(root)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]apacheConfiguredPair{}
	for _, pair := range pairs {
		got[pair.Cert] = pair
	}
	if len(pairs) != 4 {
		t.Fatalf("pairs %+v", pairs)
	}
	if p := got["/srv/global.crt"]; p.Site != "" || p.Key != "/srv/global.key" || p.File != filepath.Join(root, "conf-enabled", "global.conf") {
		t.Fatalf("server level: %+v", p)
	}
	if p := got["/srv/a.crt"]; p.Site != "a.example" || p.Key != "/srv/a.key" || p.File != filepath.Join(root, "sites-enabled", "a.example.conf") || p.Resolved != available {
		t.Fatalf("a site's: %+v", p)
	}
	if p := got["/srv/a2.crt"]; p.Site != "a.example" || p.Key != "" {
		t.Fatalf("a second certificate of the host, from its include, with its key in its file: %+v", p)
	}
	if p := got["/srv/owner.crt"]; p.Site != "owner.example" || p.File != filepath.Join(root, "extra", "owner.conf") {
		t.Fatalf("an owner's file through a folder include: %+v", p)
	}
	if _, ok := got["/srv/off.crt"]; ok {
		t.Fatal("a site that is not enabled is not read")
	}
}

// A1b (review 3B, RB3): a batch is refused before any file changes when a
// pair the batch does not write does not load; the broken site's own change
// (HTTPS off, another certificate) and its removal are never refused for it;
// nothing is reloaded for a refusal.
func TestApacheBatchIsRefusedBeforeAnyChangeWhenAnotherSitesPairDoesNotLoad(t *testing.T) {
	h := newApacheHarness(t)
	dir := t.TempDir()
	later := time.Now().Add(30 * 24 * time.Hour)
	weakKey := testKey(t, "rsa1024")
	weakLeaf := testCert(t, "broken.example", weakKey, nil, false, "", later)
	weakCert := writePEM(t, filepath.Join(dir, "broken.crt"), certBlock(weakLeaf))
	weakKeyPath := writePEM(t, filepath.Join(dir, "broken.key"), keyBlock(t, weakKey))
	goodKey := testKey(t, "p256")
	goodLeaf := testCert(t, "broken.example", goodKey, nil, false, "", later)
	goodCert := writePEM(t, filepath.Join(dir, "good.crt"), certBlock(goodLeaf))
	goodKeyPath := writePEM(t, filepath.Join(dir, "good.key"), keyBlock(t, goodKey))

	// The broken site is written while its pair is good, then its
	// certificate files are replaced outside any batch (a renewal or an
	// administrator), as on a server.
	if _, err := h.ag.ApplyManagedVhost(h.tlsItem("broken.example", goodCert, goodKeyPath, transport.SiteFileTriggerCreate)); err != nil {
		t.Fatal(err)
	}
	if _, err := h.ag.ApplyManagedVhost(h.item(apacheTestData("other.example"), transport.SiteFileTriggerCreate)); err != nil {
		t.Fatal(err)
	}
	for from, to := range map[string]string{weakCert: goodCert, weakKeyPath: goodKeyPath} {
		data, _ := os.ReadFile(from)
		if err := os.WriteFile(to, data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	otherBefore, _ := os.ReadFile(ApacheSiteVhostPath("other.example"))
	reloads, validates := h.reloads, h.validates

	changed := apacheTestData("other.example")
	changed.ServerNames = []string{"other.example"}
	results, err := h.ag.ApplyManagedVhosts([]ManagedVhostItem{h.item(changed, transport.SiteFileTriggerChange)})
	var refused *SiteKeyPairRefusedError
	if !errors.As(err, &refused) || !refused.Elsewhere || refused.Domain != "broken.example" {
		t.Fatalf("want a refusal naming the broken site, got %v", err)
	}
	// Fix round 1 (review B R1): what and where is for the administrator; the
	// sentence for whoever saved names no other site, domain or path.
	for _, part := range []string{transport.SiteWebServerKeyPairRefused, "named by " + filepath.Join(apacheDir, "sites-enabled", "broken.example.conf") + " (broken.example)",
		"an RSA key of 1024 bits", "this change was refused before any file changed; Apache keeps serving every site as before",
		"Who acts: the server's administrator, or whoever set the certificate of broken.example",
		"or turn its HTTPS off, or remove that site (saving or removing broken.example is never refused for this)", "then save this change again"} {
		if !strings.Contains(refused.AdministratorDetail(), part) || !strings.Contains(results[0].AdministratorDetail, part) {
			t.Fatalf("the administrator's detail lacks %q: %s", part, refused.AdministratorDetail())
		}
	}
	for _, part := range []string{transport.SiteWebServerKeyPairRefused, "another site's certificate must be corrected first",
		"this change was refused before any file changed", "every site is served as before",
		"Who acts: the server's administrator, who is told which", "Next: save again once it is corrected"} {
		if !strings.Contains(err.Error(), part) || !strings.Contains(results[0].Detail, part) {
			t.Fatalf("the saver's sentence lacks %q: %v", part, err)
		}
	}
	for _, other := range []string{"broken.example", apacheDir, dir, "/", "1024"} {
		if strings.Contains(err.Error(), other) || strings.Contains(results[0].Detail, other) {
			t.Fatalf("the saver's sentence names %q of another site: %v", other, err)
		}
	}
	if results[0].Outcome != transport.SiteFileOutcomeRefused || results[0].Reason != transport.SiteFileReasonKeyPairRefused {
		t.Fatalf("result %+v", results[0])
	}
	if after, _ := os.ReadFile(ApacheSiteVhostPath("other.example")); string(after) != string(otherBefore) {
		t.Fatal("no file may change")
	}
	if h.reloads != reloads || h.validates != validates {
		t.Fatalf("nothing is checked or reloaded for a refusal before any change: reloads %d->%d validates %d->%d", reloads, h.reloads, validates, h.validates)
	}

	// Another site's removal is refused the same way, nothing removed.
	if _, err := h.ag.RemoveSiteVhost("other.example"); !errors.As(err, &refused) || !refused.Removal ||
		!strings.Contains(err.Error(), "the site's removal was refused and its file stays") || strings.Contains(err.Error(), "broken.example") ||
		!strings.Contains(SiteKeyPairAdministratorDetail(err), "(broken.example)") {
		t.Fatalf("removal: %v", err)
	}
	// Readiness answers the administrator: the whole refusal.
	if err := ApacheCheckConfiguredKeyPairsAt(apacheDir); err == nil || !strings.Contains(err.Error(), "(broken.example)") {
		t.Fatalf("readiness's check: %v", err)
	}
	if _, err := os.Stat(ApacheSiteVhostPath("other.example")); err != nil {
		t.Fatal("the site's file must stay")
	}

	// The broken site's own change is never refused for its old pair: HTTPS
	// off is written and reloaded.
	off := h.item(apacheTestData("broken.example"), transport.SiteFileTriggerChange)
	if result, err := h.ag.ApplyManagedVhost(off); err != nil || result.Outcome != transport.SiteFileOutcomeWritten || !result.Reloaded {
		t.Fatalf("turning the broken site's HTTPS off: %+v %v", result, err)
	}
	// And then the other site's change goes through.
	if result, err := h.ag.ApplyManagedVhost(h.item(changed, transport.SiteFileTriggerChange)); err != nil || result.Outcome != transport.SiteFileOutcomeWritten {
		t.Fatalf("after the fix: %+v %v", result, err)
	}
}

func TestApacheRemovingTheBrokenSiteItselfIsNotRefused(t *testing.T) {
	h := newApacheHarness(t)
	dir := t.TempDir()
	cert, _, otherKey := writeTestKeyPair(t, dir, "gone.example")
	if _, err := h.ag.ApplyManagedVhost(h.item(apacheTestData("gone.example"), transport.SiteFileTriggerCreate)); err != nil {
		t.Fatal(err)
	}
	// The owner points the enabled site at a pair that does not match.
	path := ApacheSiteVhostPath("gone.example")
	data, _ := os.ReadFile(path)
	broken := strings.Replace(string(data), "</VirtualHost>", "    SSLCertificateFile "+cert+"\n    SSLCertificateKeyFile "+otherKey+"\n</VirtualHost>", 1)
	if err := os.WriteFile(path, []byte(broken), 0o644); err != nil {
		t.Fatal(err)
	}
	reloads := h.reloads
	if _, err := h.ag.RemoveSiteVhost("gone.example"); err != nil {
		t.Fatalf("removing the site whose own pair is broken: %v", err)
	}
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		t.Fatal("removed")
	}
	if h.reloads != reloads+1 {
		t.Fatalf("one reload, proved: %d -> %d", reloads, h.reloads)
	}
}

// A refusal after the batch's own files were written (its own pair) puts them
// back and reloads nothing: Apache never loaded any of the batch (RB3).
func TestApachePutBackOfABatchNeverReloadedReloadsNothing(t *testing.T) {
	h := newApacheHarness(t)
	refusals := 0
	h.ag.SetApacheCommands(func() error {
		h.validates++
		refusals++
		if refusals == 1 {
			return &ApacheConfigRefusedError{Output: "AH00526: Syntax error on line 3", Cause: errors.New("exit status 1")}
		}
		return nil
	}, func() error { h.reloads++; return nil }, func() string { return transport.SiteFileServiceActiveTrue })
	reloads := h.reloads
	_, err := h.ag.ApplyManagedVhosts([]ManagedVhostItem{h.item(apacheTestData("v.example"), transport.SiteFileTriggerCreate)})
	var restored *VhostRestoredError
	if !errors.As(err, &restored) || restored.Service != transport.SiteFileServiceUnchanged ||
		!strings.Contains(err.Error(), "apache2 was not reloaded: it had loaded none of this change and keeps serving as before") {
		t.Fatalf("%v", err)
	}
	if h.reloads != reloads {
		t.Fatalf("reloads %d -> %d", reloads, h.reloads)
	}
}

// A reload that was not taken (the same master serves its old generation)
// puts the batch back and reloads nothing more; nothing is restarted.
func TestApacheReloadNotTakenPutsBackWithoutAnotherReload(t *testing.T) {
	h := newApacheHarness(t)
	restarts := 0
	h.ag.SetApacheRunningProof(func() func() error {
		return func() error { return &SiteFileReloadNotTakenError{Detail: "the pid file was not written again"} }
	}, func() error { restarts++; return nil })
	reloads := h.reloads
	results, err := h.ag.ApplyManagedVhosts([]ManagedVhostItem{h.item(apacheTestData("n.example"), transport.SiteFileTriggerCreate)})
	var restored *VhostRestoredError
	if !errors.As(err, &restored) || restored.Service != transport.SiteFileServiceUnchanged || restarts != 0 || h.reloads != reloads+1 ||
		results[0].Reason != transport.SiteFileReasonNotRunningAfterReload {
		t.Fatalf("%v restarts %d reloads %d %+v", err, restarts, h.reloads-reloads, results[0])
	}
	if _, err := os.Lstat(ApacheSiteVhostPath("n.example")); !os.IsNotExist(err) {
		t.Fatal("the new file must be put back (gone)")
	}
}

// A removal's reload is proved like a batch's: not shown running puts the
// file back and starts Apache again only through the restart seam.
func TestApacheRemovalReloadIsProved(t *testing.T) {
	h := newApacheHarness(t)
	if _, err := h.ag.ApplyManagedVhost(h.item(apacheTestData("rm.example"), transport.SiteFileTriggerCreate)); err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(ApacheSiteVhostPath("rm.example"))
	proved, restarts := 0, 0
	h.ag.SetApacheRunningProof(func() func() error {
		return func() error { proved++; return errors.New("Apache's master stopped after the reload") }
	}, func() error { restarts++; return nil })
	_, err := h.ag.RemoveSiteVhost("rm.example")
	var restored *VhostRestoredError
	if !errors.As(err, &restored) || restored.Service != transport.SiteFileServiceRestarted || proved != 1 || restarts != 1 {
		t.Fatalf("%v proved %d restarts %d", err, proved, restarts)
	}
	if after, _ := os.ReadFile(ApacheSiteVhostPath("rm.example")); string(after) != string(before) {
		t.Fatal("the removed file is put back byte for byte")
	}
}

// The panel certificate's challenge site on Apache: only that name, checked,
// reloaded once, and nothing reloaded when it is already in place.
func TestApachePanelChallengeSiteIsWrittenCheckedAndReloaded(t *testing.T) {
	h := newApacheHarness(t)
	name := "celikpanel-panel-acme-0123456789abcdef01234567"
	config := RenderApachePanelChallengeSite("panel.example", "/var/lib/celikpanel/acme/panel")
	for _, part := range []string{"<VirtualHost *:80>", "ServerName panel.example", "Alias /.well-known/acme-challenge/ /var/lib/celikpanel/acme/panel/.well-known/acme-challenge/",
		"Require all granted", `RewriteRule "!^/\.well-known/acme-challenge/" - [R=404,L]`} {
		if !strings.Contains(config, part) {
			t.Fatalf("lacks %q:\n%s", part, config)
		}
	}
	reloads := h.reloads
	if err := h.ag.ApplyVhostWithCommandRunner(t.Context(), name, config, noRunner); err != nil {
		t.Fatal(err)
	}
	if target, err := os.Readlink(filepath.Join(apacheDir, "sites-enabled", name+".conf")); err != nil || target != ApacheSiteVhostPath(name) {
		t.Fatalf("enabled: %q %v", target, err)
	}
	if h.reloads != reloads+1 {
		t.Fatalf("one reload: %d", h.reloads-reloads)
	}
	if err := h.ag.ApplyVhostWithCommandRunner(t.Context(), name, config, noRunner); err != nil || h.reloads != reloads+1 {
		t.Fatalf("already in place: no reload (%v, %d)", err, h.reloads-reloads)
	}
	var feature *WebServerFeatureRefusedError
	if err := h.ag.ApplyVhostWithCommandRunner(t.Context(), "a.example", config, noRunner); !errors.As(err, &feature) {
		t.Fatalf("a site's name is not written this way: %v", err)
	}
	// A refused check puts it back and reloads nothing.
	h.refuse = &ApacheConfigRefusedError{Output: "AH00526", Cause: errors.New("exit status 1")}
	other := "celikpanel-panel-acme-ffffffffffffffffffffffff"
	if err := h.ag.ApplyVhostWithCommandRunner(t.Context(), other, config, noRunner); err == nil || h.reloads != reloads+1 {
		t.Fatalf("refused: %v %d", err, h.reloads-reloads)
	}
	if _, err := os.Lstat(ApacheSiteVhostPath(other)); !os.IsNotExist(err) {
		t.Fatal("put back")
	}
	if _, err := os.Lstat(filepath.Join(apacheDir, "sites-enabled", other+".conf")); !os.IsNotExist(err) {
		t.Fatal("its link put back")
	}
}

func noRunner(context.Context, string, ...string) ([]byte, error) {
	return nil, errors.New("the test harness validates and reloads")
}

// Fix round 1 (review B M2): a certificate counts as self-signed only as
// OpenSSL counts it. Both refused cases were measured by review B with
// OpenSSL 3.5.10 (not self-signed there, 63 bits) and accepted by the
// earlier check.
func TestApacheSelfSignedIsCountedAsOpenSSLCountsIt(t *testing.T) {
	dir := t.TempDir()
	later := time.Now().Add(30 * 24 * time.Hour)
	write := func(name string, leaf *testIssuer, key crypto.Signer, chain ...*pem.Block) (string, string) {
		return writePEM(t, filepath.Join(dir, name+".crt"), append([]*pem.Block{certBlock(leaf)}, chain...)...),
			writePEM(t, filepath.Join(dir, name+".key"), keyBlock(t, key))
	}
	// An RSA leaf "CN=same" signed ecdsa-with-SHA1 by an EC CA also named
	// "CN=same": the names match, the signature's key type does not.
	ca := testCert(t, "same", testKey(t, "p256"), nil, true, "", later)
	rsaKey := testKey(t, "rsa2048")
	leaf := testCert(t, "same", rsaKey, ca, false, "ecdsa-sha1", later)
	cert, key := write("same-name", leaf, rsaKey, certBlock(ca))
	check(t, cert, key, true, "signed with ECDSA-SHA1")

	// A self-signed SHA-1 certificate whose authority key id is its own key
	// id but whose authority serial is not its serial.
	own := testKey(t, "rsa2048").(*rsa.PrivateKey)
	mismatch := selfSignedWithAuthorityKeyID(t, "akid.example", own, big.NewInt(999999))
	cert, key = write("akid-serial", mismatch, own)
	check(t, cert, key, true, "signed with SHA1-RSA")

	// Controls: the same with its own serial, and with no authority key id,
	// are self-signed (Apache serves them; measured for the second).
	itself := selfSignedWithAuthorityKeyID(t, "akid-own.example", own, nil)
	cert, key = write("akid-own", itself, own)
	check(t, cert, key, false, "")
	plain := testCert(t, "plain.example", own, nil, false, "sha1", later)
	cert, key = write("plain", plain, own)
	check(t, cert, key, false, "")
	// The key usage is not weighed (OpenSSL 3 does not weigh it; measured on
	// Debian 13 in fix round 1): a self-signed SHA-1 site certificate whose
	// key usage is digitalSignature only is served, so it is accepted.
	testSerial++
	template := &x509.Certificate{SerialNumber: big.NewInt(testSerial), Subject: pkix.Name{CommonName: "ku.example"}, DNSNames: []string{"ku.example"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: later, KeyUsage: x509.KeyUsageDigitalSignature, BasicConstraintsValid: true,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
	der, err := x509.CreateCertificate(rand.Reader, template, template, own.Public(), own)
	if err != nil {
		t.Fatal(err)
	}
	der = resignWithWeakDigest(t, der, own, "sha1")
	parsed, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	cert, key = write("ku", &testIssuer{cert: parsed, der: der, key: own}, own)
	check(t, cert, key, false, "")
}

// Fix round 1 (review B M1): a file whose BEGIN lines are not all valid
// blocks is refused, naming the file; Go's reader would skip the block,
// OpenSSL refuses the whole file (measured by review B with OpenSSL 3.5.10:
// BAD_END_LINE, BAD_BASE64_DECODE).
func TestApacheFileWithABlockThatDoesNotDecodeIsRefused(t *testing.T) {
	dir := t.TempDir()
	later := time.Now().Add(30 * 24 * time.Hour)
	root := testCert(t, "root", testKey(t, "rsa2048"), nil, true, "", later)
	key := testKey(t, "p256")
	leaf := testCert(t, "leaf.example", key, root, false, "", later)
	leafPEM, rootPEM := string(pem.EncodeToMemory(certBlock(leaf))), string(pem.EncodeToMemory(certBlock(root)))
	keyPath := writePEM(t, filepath.Join(dir, "k.pem"), keyBlock(t, key))
	noEnd := "-----BEGIN CERTIFICATE-----\nTm90IGEgY2VydGlmaWNhdGU=\n"
	badBase64 := "-----BEGIN CERTIFICATE-----\n!!!!not base64!!!!\n-----END CERTIFICATE-----\n"
	for name, text := range map[string]string{
		"a block with no END line after the chain":         leafPEM + rootPEM + noEnd,
		"a block that is not base64 after the chain":       leafPEM + rootPEM + badBase64,
		"a block that does not decode between leaf and CA": leafPEM + badBase64 + rootPEM,
	} {
		t.Run(name, func(t *testing.T) {
			certPath := filepath.Join(dir, "c.pem")
			if err := os.WriteFile(certPath, []byte(text), 0o600); err != nil {
				t.Fatal(err)
			}
			kind, _, err := checkApacheKeyPair(certPath, keyPath)
			if err == nil || kind != siteKeyPairUndecodable || !strings.Contains(err.Error(), "the file "+certPath+" has a block that does not decode") {
				t.Fatalf("%s %v", kind, err)
			}
			refusal := &SiteKeyPairRefusedError{Domain: "w.example", Cert: certPath, Key: keyPath, Kind: kind, Cause: err}
			for _, part := range []string{"is refused by Apache's TLS library", "Next: upload the certificate, its chain and its key again, each block copied whole"} {
				if !strings.Contains(refusal.Error(), part) {
					t.Fatalf("the refusal lacks %q: %v", part, refusal)
				}
			}
		})
	}
	// The key file too.
	certPath := writePEM(t, filepath.Join(dir, "good.pem"), certBlock(leaf), certBlock(root))
	brokenKey := filepath.Join(dir, "broken.key")
	keyData, _ := os.ReadFile(keyPath)
	if err := os.WriteFile(brokenKey, append(keyData, []byte(noEnd)...), 0o600); err != nil {
		t.Fatal(err)
	}
	if kind, _, err := checkApacheKeyPair(certPath, brokenKey); kind != siteKeyPairUndecodable || !strings.Contains(err.Error(), brokenKey) {
		t.Fatalf("a key file with a block that does not decode: %s %v", kind, err)
	}
	// Text outside blocks and a CRLF file still load.
	crlf := strings.ReplaceAll("a comment\n"+leafPEM+rootPEM, "\n", "\r\n")
	if err := os.WriteFile(certPath, []byte(crlf), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := checkApacheKeyPair(certPath, keyPath); err != nil {
		t.Fatalf("a good file with text before its blocks: %v", err)
	}
}

// Fix round 1 (review A, M2): a batch's own pair is checked before anything
// is written; Apache's configuration never names it while `apache2ctl -t`
// runs or an outside reload comes. Fails on the earlier code, which wrote
// and enabled the file and checked the pair only after `apache2ctl -t`.
func TestApacheBatchOwnPairIsCheckedBeforeAnyWrite(t *testing.T) {
	h := newApacheHarness(t)
	dir := t.TempDir()
	later := time.Now().Add(30 * 24 * time.Hour)
	weakKey := testKey(t, "rsa1024")
	weak := testCert(t, "weak.example", weakKey, nil, false, "", later)
	cert := writePEM(t, filepath.Join(dir, "weak.crt"), certBlock(weak))
	key := writePEM(t, filepath.Join(dir, "weak.key"), keyBlock(t, weakKey))
	enabledDuringCheck := false
	h.ag.SetApacheCommands(func() error {
		h.validates++
		if _, err := os.Lstat(filepath.Join(apacheDir, "sites-enabled", "weak.example.conf")); err == nil {
			enabledDuringCheck = true
		}
		return nil
	}, func() error { h.reloads++; return nil }, func() string { return transport.SiteFileServiceActiveTrue })
	result, err := h.ag.ApplyManagedVhost(h.tlsItem("weak.example", cert, key, transport.SiteFileTriggerCreate))
	var refused *SiteKeyPairRefusedError
	if !errors.As(err, &refused) || refused.Elsewhere || refused.Kind != siteKeyPairWeak || result.Outcome != transport.SiteFileOutcomeRefused ||
		result.Reason != transport.SiteFileReasonKeyPairRefused || !strings.Contains(result.Detail, "an RSA key of 1024 bits") {
		t.Fatalf("%+v %v", result, err)
	}
	if enabledDuringCheck || h.validates != 0 || h.reloads != 0 {
		t.Fatalf("the pair was on disk during the check (%v), validates %d, reloads %d", enabledDuringCheck, h.validates, h.reloads)
	}
	if _, err := os.Lstat(ApacheSiteVhostPath("weak.example")); !os.IsNotExist(err) {
		t.Fatal("nothing is written")
	}
}

// Fix round 1 (review A, S2): the advice for a site's own broken pair does not
// send its owner into a refused action: an issuance's write is refused while
// the site's HTTPS names the broken pair, turning HTTPS off is not, and after
// it the new certificate is written.
func TestApacheBrokenPairAdviceOrderWorks(t *testing.T) {
	h := newApacheHarness(t)
	dir := t.TempDir()
	later := time.Now().Add(30 * 24 * time.Hour)
	goodKey := testKey(t, "p256")
	good := testCert(t, "s.example", goodKey, nil, false, "", later)
	goodCert := writePEM(t, filepath.Join(dir, "good.crt"), certBlock(good))
	goodKeyPath := writePEM(t, filepath.Join(dir, "good.key"), keyBlock(t, goodKey))
	liveCert := writePEM(t, filepath.Join(dir, "live.crt"), certBlock(good))
	liveKey := writePEM(t, filepath.Join(dir, "live.key"), keyBlock(t, goodKey))
	if _, err := h.ag.ApplyManagedVhost(h.tlsItem("s.example", liveCert, liveKey, transport.SiteFileTriggerCreate)); err != nil {
		t.Fatal(err)
	}
	// The live pair breaks outside any batch (a renewal that the hook refused).
	weakKey := testKey(t, "rsa1024")
	writePEM(t, liveCert, certBlock(testCert(t, "s.example", weakKey, nil, false, "", later)))
	writePEM(t, liveKey, keyBlock(t, weakKey))
	// The site saved again with its HTTPS on the broken pair: refused, with
	// the advice to turn HTTPS off first.
	data := apacheTestData("s.example")
	data.ServerNames = []string{"s.example"}
	data.SSLType, data.SSLCert, data.SSLKey = "letsencrypt", liveCert, liveKey
	changed := h.item(data, transport.SiteFileTriggerChange)
	changed.SSLCert, changed.SSLKey = liveCert, liveKey
	if _, err := h.ag.ApplyManagedVhost(changed); err == nil || !strings.Contains(err.Error(), "turn this site's HTTPS off first and then issue a Let's Encrypt certificate for it") {
		t.Fatalf("%v", err)
	}
	// HTTPS off: written and reloaded.
	if result, err := h.ag.ApplyManagedVhost(h.item(apacheTestData("s.example"), transport.SiteFileTriggerChange)); err != nil || !result.Reloaded {
		t.Fatalf("HTTPS off: %+v %v", result, err)
	}
	// The issued certificate: written.
	if result, err := h.ag.ApplyManagedVhost(h.tlsItem("s.example", goodCert, goodKeyPath, transport.SiteFileTriggerChange)); err != nil || !result.Reloaded {
		t.Fatalf("the new certificate: %+v %v", result, err)
	}
}

// Fix round 1 (review A, M2, last line): the put-back of a batch never
// reloaded says "unchanged" only for an Apache that runs.
func TestApachePutBackSaysUnchangedOnlyWhileApacheRuns(t *testing.T) {
	for _, tc := range []struct {
		active, want string
	}{
		{transport.SiteFileServiceActiveTrue, transport.SiteFileServiceUnchanged},
		{transport.SiteFileServiceActiveFalse, transport.SiteFileServiceStoppedDuringChange},
		{transport.SiteFileServiceActiveUnknown, ""},
	} {
		h := newApacheHarness(t)
		active := transport.SiteFileServiceActiveTrue
		refusals := 0
		item := h.item(apacheTestData("d.example"), transport.SiteFileTriggerCreate)
		// Apache ran before the batch and is down after its put-back (an
		// outside stop or reload in the window).
		h.ag.SetApacheCommands(func() error {
			refusals++
			if refusals == 1 {
				active = tc.active
				return &ApacheConfigRefusedError{Output: "AH00526: Syntax error on line 3", Cause: errors.New("exit status 1")}
			}
			return nil
		}, func() error { h.reloads++; return nil }, func() string { return active })
		results, err := h.ag.ApplyManagedVhosts([]ManagedVhostItem{item})
		var restored *VhostRestoredError
		if tc.want == "" {
			if errors.As(err, &restored) || !strings.Contains(err.Error(), "runs is not known") ||
				results[0].Restore != transport.SiteFileRestoreUnconfirmed {
				t.Fatalf("%s: %v %+v", tc.active, err, results[0])
			}
			continue
		}
		if !errors.As(err, &restored) || restored.Service != tc.want || results[0].Service != tc.want {
			t.Fatalf("%s: %v %+v", tc.active, err, results[0])
		}
		if tc.want == transport.SiteFileServiceStoppedDuringChange &&
			(!strings.Contains(restored.Check, "every site on it is down") || !strings.Contains(restored.Check, "systemctl start apache2")) {
			t.Fatalf("the words for a stopped Apache: %q", restored.Check)
		}
		if h.reloads != 0 {
			t.Fatalf("%s: reloads %d", tc.active, h.reloads)
		}
	}
}

// Fix round 1 (review B, S1): an Ed448 pair, which Apache serves and Go's TLS
// package cannot read, is matched and accepted; one with another Ed448 key is
// refused as a pair that does not match. The pairs are made by the system's
// OpenSSL (the library Apache uses); without the openssl program the test is
// skipped. The other key types Go cannot read stay refused (a stated limit):
// a Brainpool key here.
func TestApacheEd448PairIsMatchedAsApacheLoadsIt(t *testing.T) {
	openssl, err := exec.LookPath("openssl")
	if err != nil {
		t.Skip("no openssl program to make the Ed448 pairs")
	}
	dir := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		if out, err := exec.Command(openssl, args...).CombinedOutput(); err != nil {
			t.Fatalf("openssl %s: %v %s", args[0], err, out)
		}
	}
	path := func(name string) string { return filepath.Join(dir, name) }
	for _, name := range []string{"ca", "leaf", "other", "self"} {
		run("genpkey", "-algorithm", "ED448", "-out", path(name+".key"))
	}
	run("req", "-x509", "-new", "-key", path("self.key"), "-subj", "/CN=self.example", "-days", "2", "-out", path("self.crt"))
	run("req", "-x509", "-new", "-key", path("ca.key"), "-subj", "/CN=Ed448 CA", "-days", "2", "-addext", "basicConstraints=critical,CA:TRUE",
		"-addext", "keyUsage=critical,keyCertSign", "-out", path("ca.crt"))
	run("req", "-new", "-key", path("leaf.key"), "-subj", "/CN=leaf.example", "-out", path("leaf.csr"))
	run("x509", "-req", "-in", path("leaf.csr"), "-CA", path("ca.crt"), "-CAkey", path("ca.key"), "-CAcreateserial", "-days", "2", "-out", path("leaf.crt"))
	chain, _ := os.ReadFile(path("leaf.crt"))
	ca, _ := os.ReadFile(path("ca.crt"))
	if err := os.WriteFile(path("leaf.full"), append(chain, ca...), 0o600); err != nil {
		t.Fatal(err)
	}
	check(t, path("self.crt"), path("self.key"), false, "")
	check(t, path("leaf.full"), path("leaf.key"), false, "")
	// The key in the certificate file (Apache reads it there when no key file
	// is named).
	self, _ := os.ReadFile(path("self.crt"))
	selfKey, _ := os.ReadFile(path("self.key"))
	if err := os.WriteFile(path("both.pem"), append(self, selfKey...), 0o600); err != nil {
		t.Fatal(err)
	}
	check(t, path("both.pem"), "", false, "")
	for _, wrong := range []string{path("other.key"), path("ca.key")} {
		if kind, _, err := checkApacheKeyPair(path("leaf.full"), wrong); err == nil || kind != siteKeyPairMismatch {
			t.Fatalf("another Ed448 key: %s %v", kind, err)
		}
	}
	// An Ed25519 key beside an Ed448 certificate: refused, not matched.
	edKey := writePEM(t, path("ed25519.key"), keyBlock(t, testKey(t, "ed25519")))
	if kind, _, err := checkApacheKeyPair(path("self.crt"), edKey); err == nil || kind != siteKeyPairMismatch {
		t.Fatalf("an Ed25519 key beside an Ed448 certificate: %s %v", kind, err)
	}
	// A Brainpool pair: still refused (Go cannot read it; stated limit).
	run("genpkey", "-algorithm", "EC", "-pkeyopt", "ec_paramgen_curve:brainpoolP256r1", "-out", path("bp.key"))
	run("req", "-x509", "-new", "-key", path("bp.key"), "-subj", "/CN=bp.example", "-days", "2", "-out", path("bp.crt"))
	if _, _, err := checkApacheKeyPair(path("bp.crt"), path("bp.key")); err == nil {
		t.Fatal("a Brainpool pair is refused (a stated limit)")
	}
}
