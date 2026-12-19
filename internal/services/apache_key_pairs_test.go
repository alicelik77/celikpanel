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
// the TBS and outside it) and signs it again with SHA-1 or MD5.
func resignWithWeakDigest(t *testing.T, der []byte, signer crypto.Signer, digest string) []byte {
	t.Helper()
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
	for _, part := range []string{transport.SiteWebServerKeyPairRefused, "named by " + filepath.Join(apacheDir, "sites-enabled", "broken.example.conf") + " (broken.example)",
		"an RSA key of 1024 bits", "this change was refused before any file changed; Apache keeps serving every site as before",
		"Who acts: the server's administrator, or whoever set the certificate of broken.example",
		"or turn its HTTPS off, or remove that site (saving or removing broken.example is never refused for this)", "then save this change again"} {
		if !strings.Contains(err.Error(), part) {
			t.Fatalf("the refusal lacks %q: %v", part, err)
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
		!strings.Contains(err.Error(), "the site's removal was refused and its file is in place") {
		t.Fatalf("removal: %v", err)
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
