package services

import (
	"bytes"
	"crypto"
	"crypto/dsa" //nolint:staticcheck // a stated limit: a DSA certificate is refused
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

// Fix round 2 (both re-checks of fix round 1): the Apache pair check is an
// allow list (site_key_pair.go). These tests pin each allowed form, each
// stated limit with its refusal and its words, review B's F1 and F2 cases,
// Nginx's path (never refused for any of them) and a property: every file the
// check accepts is described by the allow list. With CELIKPANEL_A1B_FORMS_OUT
// set (the lab guest only) the forms are written there for the real-system
// test, and with CELIKPANEL_A1B_LOADER the property's accepted files are
// loaded by the system's TLS library as mod_ssl loads them.

// signedCert is testCert with the issuer's signature algorithm named.
func signedCert(t *testing.T, name string, key crypto.Signer, issuer *testIssuer, ca bool, alg x509.SignatureAlgorithm) *testIssuer {
	t.Helper()
	testSerial++
	later := time.Now().Add(30 * 24 * time.Hour)
	template := &x509.Certificate{SerialNumber: big.NewInt(testSerial), Subject: pkix.Name{CommonName: name},
		NotBefore: time.Now().Add(-48 * time.Hour), NotAfter: later, DNSNames: []string{name},
		BasicConstraintsValid: true, IsCA: ca, SignatureAlgorithm: alg}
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
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	return &testIssuer{cert: cert, der: der, key: key}
}

func pemText(blocks ...*pem.Block) string {
	var out []byte
	for _, block := range blocks {
		out = append(out, pem.EncodeToMemory(block)...)
	}
	return string(out)
}

func writeText(t *testing.T, path, text string) string {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// withSPKI is der with its subject public key info replaced (the signature
// is kept: the check never verifies one, and these are refused for the key).
func withSPKI(t *testing.T, der, spki []byte) []byte {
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
	// [0] version, serial, signature, issuer, validity, subject, spki.
	fields[6] = asn1.RawValue{FullBytes: spki}
	tbs, err := asn1.Marshal(fields)
	if err != nil {
		t.Fatal(err)
	}
	out, err := asn1.Marshal(struct {
		TBS asn1.RawValue
		Alg asn1.RawValue
		Sig asn1.BitString
	}{asn1.RawValue{FullBytes: tbs}, outer.Alg, outer.Sig})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// spki is a subject public key info with the algorithm oid, its parameters
// (nil: none) and the key's bits.
func spki(t *testing.T, oid asn1.ObjectIdentifier, params any, key []byte) []byte {
	t.Helper()
	alg := pkix.AlgorithmIdentifier{Algorithm: oid}
	if params != nil {
		raw, err := asn1.Marshal(params)
		if err != nil {
			t.Fatal(err)
		}
		alg.Parameters = asn1.RawValue{FullBytes: raw}
	}
	out, err := asn1.Marshal(struct {
		Algorithm pkix.AlgorithmIdentifier
		Key       asn1.BitString
	}{alg, asn1.BitString{Bytes: key, BitLength: len(key) * 8}})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// apacheForm is one pair of the allow list's tests: want "" is accepted;
// otherwise the refusal's kind and a part of its cause.
type apacheForm struct {
	name, cert, key string
	kind, cause     string
	// limit: a stated limit (named in the pull request).
	limit bool
}

// apacheAllowedForms writes one pair of every allowed form into dir.
func apacheAllowedForms(t *testing.T, dir string) []apacheForm {
	t.Helper()
	rsaRoot := testCert(t, "A1b allow root", testKey(t, "rsa2048"), nil, true, "", time.Now().Add(30*24*time.Hour))
	ecRoot := signedCert(t, "A1b allow EC root", testKey(t, "p384"), nil, true, x509.ECDSAWithSHA384)
	edRoot := signedCert(t, "A1b allow Ed25519 root", testKey(t, "ed25519"), nil, true, x509.PureEd25519)
	var forms []apacheForm
	add := func(name string, leaf, issuer *testIssuer, keyText string, chain ...*pem.Block) {
		blocks := append([]*pem.Block{certBlock(leaf)}, chain...)
		if issuer != nil && len(chain) == 0 {
			blocks = append(blocks, certBlock(issuer))
		}
		if keyText == "" {
			keyText = pemText(keyBlock(t, leaf.key))
		}
		forms = append(forms, apacheForm{name: name, cert: writeText(t, filepath.Join(dir, name+".crt"), pemText(blocks...)),
			key: writeText(t, filepath.Join(dir, name+".key"), keyText)})
	}
	for _, kind := range []string{"rsa2048", "p256", "p384", "p521", "ed25519"} {
		add("key-"+kind, testCert(t, "leaf.example", testKey(t, kind), rsaRoot, false, "", time.Now().Add(30*24*time.Hour)), rsaRoot, "")
	}
	for _, alg := range []x509.SignatureAlgorithm{x509.SHA256WithRSA, x509.SHA384WithRSA, x509.SHA512WithRSA,
		x509.SHA256WithRSAPSS, x509.SHA384WithRSAPSS, x509.SHA512WithRSAPSS} {
		add("signed-"+alg.String(), signedCert(t, "leaf.example", testKey(t, "p256"), rsaRoot, false, alg), rsaRoot, "")
	}
	for _, alg := range []x509.SignatureAlgorithm{x509.ECDSAWithSHA256, x509.ECDSAWithSHA384, x509.ECDSAWithSHA512} {
		add("signed-"+alg.String(), signedCert(t, "leaf.example", testKey(t, "rsa2048"), ecRoot, false, alg), ecRoot, "")
	}
	add("signed-Ed25519", signedCert(t, "leaf.example", testKey(t, "p256"), edRoot, false, x509.PureEd25519), edRoot, "")
	add("self-signed-sha256", signedCert(t, "leaf.example", testKey(t, "rsa2048"), nil, false, x509.SHA256WithRSA), nil, "")
	add("self-signed-p256", signedCert(t, "leaf.example", testKey(t, "p256"), nil, false, x509.ECDSAWithSHA256), nil, "")
	// The key blocks: PKCS #1, SEC 1, SEC 1 and PKCS #8 after EC PARAMETERS.
	rsaLeaf := testCert(t, "leaf.example", testKey(t, "rsa2048"), rsaRoot, false, "", time.Now().Add(30*24*time.Hour))
	add("key-pkcs1", rsaLeaf, rsaRoot, pemText(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(rsaLeaf.key.(*rsa.PrivateKey))}))
	ecLeaf := testCert(t, "leaf.example", testKey(t, "p256"), rsaRoot, false, "", time.Now().Add(30*24*time.Hour))
	sec1, err := x509.MarshalECPrivateKey(ecLeaf.key.(*ecdsa.PrivateKey))
	if err != nil {
		t.Fatal(err)
	}
	params, err := asn1.Marshal(asn1.ObjectIdentifier{1, 2, 840, 10045, 3, 1, 7})
	if err != nil {
		t.Fatal(err)
	}
	add("key-sec1", ecLeaf, rsaRoot, pemText(&pem.Block{Type: "EC PRIVATE KEY", Bytes: sec1}))
	add("key-sec1-after-params", ecLeaf, rsaRoot, pemText(&pem.Block{Type: "EC PARAMETERS", Bytes: params}, &pem.Block{Type: "EC PRIVATE KEY", Bytes: sec1}))
	add("key-pkcs8-after-params", ecLeaf, rsaRoot, pemText(&pem.Block{Type: "EC PARAMETERS", Bytes: params}, keyBlock(t, ecLeaf.key)))
	// Text outside the blocks (review B measured before, between and after),
	// CRLF line ends.
	leafPEM, rootPEM := pemText(certBlock(ecLeaf)), pemText(certBlock(rsaRoot))
	keyPEM := pemText(keyBlock(t, ecLeaf.key))
	for name, text := range map[string]string{
		"text-before":  "subject=CN = leaf.example\nissuer=CN = A1b allow root\n" + leafPEM + rootPEM,
		"text-between": leafPEM + "Bag Attributes\n    friendlyName: chain\n" + rootPEM,
		"text-after":   leafPEM + rootPEM + "\n# the chain ends here\n",
		"crlf":         strings.ReplaceAll(leafPEM+"between\n"+rootPEM, "\n", "\r\n"),
	} {
		forms = append(forms, apacheForm{name: name, cert: writeText(t, filepath.Join(dir, name+".crt"), text),
			key: writeText(t, filepath.Join(dir, name+".key"), keyPEM)})
	}
	forms = append(forms, apacheForm{name: "key-crlf-text", cert: writeText(t, filepath.Join(dir, "key-crlf-text.crt"), leafPEM+rootPEM),
		key: writeText(t, filepath.Join(dir, "key-crlf-text.key"), strings.ReplaceAll("a note\n"+keyPEM, "\n", "\r\n"))})
	// The key in the certificate's file (no SSLCertificateKeyFile), after the
	// chain and before the certificate.
	forms = append(forms,
		apacheForm{name: "key-in-cert-file-after", cert: writeText(t, filepath.Join(dir, "both-after.pem"), leafPEM+rootPEM+keyPEM)},
		apacheForm{name: "key-in-cert-file-before", cert: writeText(t, filepath.Join(dir, "both-before.pem"), keyPEM+leafPEM+rootPEM)})
	return forms
}

// apacheStatedLimits writes one pair of each stated limit into dir: forms
// outside the allow list, each refused with its words.
func apacheStatedLimits(t *testing.T, dir string) []apacheForm {
	t.Helper()
	later := time.Now().Add(30 * 24 * time.Hour)
	root := testCert(t, "A1b limit root", testKey(t, "rsa2048"), nil, true, "", later)
	var forms []apacheForm
	add := func(name, kind, cause, certText, keyText string) {
		forms = append(forms, apacheForm{name: name, kind: kind, cause: cause, limit: true,
			cert: writeText(t, filepath.Join(dir, name+".crt"), certText), key: writeText(t, filepath.Join(dir, name+".key"), keyText)})
	}
	// A leaf whose key is replaced by one of another kind (its own key file
	// is the original's: the certificate is refused before the key is read).
	replaced := func(name, cause string, info []byte) {
		key := testKey(t, "p256")
		leaf := testCert(t, "leaf.example", key, root, false, "", later)
		add(name, siteKeyPairWeak, cause, pemText(&pem.Block{Type: "CERTIFICATE", Bytes: withSPKI(t, leaf.der, info)}, certBlock(root)), pemText(keyBlock(t, key)))
	}
	point := append([]byte{4}, bytes.Repeat([]byte{1}, 64)...)
	replaced("ed448", "has a key of another kind, which CelikPanel does not accept (RSA, ECDSA on P-256, P-384 or P-521, Ed25519)",
		spki(t, asn1.ObjectIdentifier{1, 3, 101, 113}, nil, bytes.Repeat([]byte{7}, 57)))
	replaced("brainpool", "has an elliptic-curve key on a curve CelikPanel does not accept (only P-256, P-384 and P-521)",
		spki(t, asn1.ObjectIdentifier{1, 2, 840, 10045, 2, 1}, asn1.ObjectIdentifier{1, 3, 36, 3, 3, 2, 8, 1, 1, 7}, point))
	replaced("secp256k1", "has an elliptic-curve key on a curve CelikPanel does not accept (only P-256, P-384 and P-521)",
		spki(t, asn1.ObjectIdentifier{1, 2, 840, 10045, 2, 1}, asn1.ObjectIdentifier{1, 3, 132, 0, 10}, point))
	rsaKey := testKey(t, "rsa2048").(*rsa.PrivateKey)
	replaced("rsa-pss-key", "has a key of another kind, which CelikPanel does not accept",
		spki(t, asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 1, 10}, nil, x509.MarshalPKCS1PublicKey(&rsaKey.PublicKey)))
	var dsaKey dsa.PrivateKey
	if err := dsa.GenerateParameters(&dsaKey.Parameters, rand.Reader, dsa.L1024N160); err != nil {
		t.Fatal(err)
	}
	if err := dsa.GenerateKey(&dsaKey, rand.Reader); err != nil {
		t.Fatal(err)
	}
	dsaY, err := asn1.Marshal(dsaKey.Y)
	if err != nil {
		t.Fatal(err)
	}
	replaced("dsa", "has a DSA key, a kind CelikPanel does not accept",
		spki(t, asn1.ObjectIdentifier{1, 2, 840, 10040, 4, 1}, struct{ P, Q, G *big.Int }{dsaKey.P, dsaKey.Q, dsaKey.G}, dsaY))
	// A SHA-224 signature.
	key := testKey(t, "p256")
	add("sha224", siteKeyPairWeak, "is signed with an algorithm CelikPanel does not accept (CelikPanel accepts SHA-256, SHA-384 and SHA-512 with RSA or ECDSA, and Ed25519)",
		pemText(certBlock(testCert(t, "leaf.example", key, root, false, "sha224", later)), certBlock(root)), pemText(keyBlock(t, key)))
	// Self-signed and signed with SHA-1 or MD5, the root in a chain file too.
	self := testKey(t, "rsa2048")
	add("self-signed-sha1", siteKeyPairWeak, "the site's own certificate (the file "+filepath.Join(dir, "self-signed-sha1.crt")+", line 1) is signed with SHA1-RSA",
		pemText(certBlock(testCert(t, "leaf.example", self, nil, false, "sha1", later))), pemText(keyBlock(t, self)))
	add("self-signed-md5", siteKeyPairWeak, "is signed with MD5-RSA",
		pemText(certBlock(testCert(t, "leaf.example", self, nil, false, "md5", later))), pemText(keyBlock(t, self)))
	rootSHA1 := testCert(t, "A1b limit SHA-1 root", testKey(t, "rsa2048"), nil, true, "sha1", later)
	inter := testCert(t, "A1b limit intermediate", testKey(t, "rsa2048"), rootSHA1, true, "", later)
	leafPEM := pemText(certBlock(testCert(t, "leaf.example", key, inter, false, "", later)), certBlock(inter))
	add("sha1-root-in-chain", siteKeyPairWeak, fmt.Sprintf("certificate 3 of the file %s (line %d, its chain) is signed with SHA1-RSA (CelikPanel accepts "+
		"SHA-256, SHA-384 and SHA-512 with RSA or ECDSA, and Ed25519); it is the chain's root, which a chain file does not need: remove that block, "+
		"from its -----BEGIN line on line %d to its -----END line, and save the file again", filepath.Join(dir, "sha1-root-in-chain.crt"),
		strings.Count(leafPEM, "\n")+1, strings.Count(leafPEM, "\n")+1), leafPEM+pemText(certBlock(rootSHA1)), pemText(keyBlock(t, key)))
	// TRUSTED CERTIFICATE and X509 CERTIFICATE blocks.
	leaf := testCert(t, "leaf.example", key, root, false, "", later)
	for _, name := range []string{"TRUSTED CERTIFICATE", "X509 CERTIFICATE"} {
		file := strings.ToLower(strings.ReplaceAll(name, " ", "-"))
		add(file, siteKeyPairUndecodable, "line 1: a block named "+name+", which CelikPanel does not accept here (only CERTIFICATE blocks, and one PRIVATE KEY, RSA PRIVATE KEY or EC PRIVATE KEY block)",
			pemText(&pem.Block{Type: name, Bytes: leaf.der}, certBlock(root)), pemText(keyBlock(t, key)))
	}
	// An encrypted key: PKCS #8 and the older form.
	certText := pemText(certBlock(leaf), certBlock(root))
	add("encrypted-pkcs8", siteKeyPairPassphrase, "line 1: an encrypted key", certText, pemText(&pem.Block{Type: "ENCRYPTED PRIVATE KEY", Bytes: []byte("an encrypted PKCS#8 body")}))
	add("encrypted-legacy", siteKeyPairPassphrase, "line 2: a header line inside the block EC PRIVATE KEY (CelikPanel accepts blocks without headers)", certText,
		pemText(&pem.Block{Type: "EC PRIVATE KEY", Headers: map[string]string{"Proc-Type": "4,ENCRYPTED", "DEK-Info": "AES-128-CBC,00112233445566778899AABBCCDDEEFF"},
			Bytes: []byte("not the key in the clear, sixteen bytes and more")}))
	// A key file with more than one key (the right one first, which OpenSSL
	// loads).
	add("two-keys", siteKeyPairUndecodable, "holds 2 key blocks (CelikPanel accepts exactly one)", certText, pemText(keyBlock(t, key), keyBlock(t, testKey(t, "p256"))))
	return forms
}

func TestApacheAllowListAcceptsEachAllowedForm(t *testing.T) {
	forms := apacheAllowedForms(t, t.TempDir())
	if len(forms) < 25 {
		t.Fatalf("%d forms", len(forms))
	}
	for _, form := range forms {
		t.Run(form.name, func(t *testing.T) {
			if kind, _, err := checkApacheKeyPair(form.cert, form.key); err != nil {
				t.Fatalf("an allowed form is refused: %s %v", kind, err)
			}
		})
	}
	writeApacheFormsForTheLab(t, forms, nil)
}

// Point 5: one subtest per stated limit, its refusal and its sentence.
func TestApacheStatedLimitsAreRefusedInWords(t *testing.T) {
	limits := apacheStatedLimits(t, t.TempDir())
	names := map[string]bool{}
	for _, form := range limits {
		names[form.name] = true
		t.Run(form.name, func(t *testing.T) {
			checkKind(t, form.cert, form.key, form.kind, form.cause)
		})
	}
	for _, name := range []string{"ed448", "brainpool", "secp256k1", "rsa-pss-key", "dsa", "sha224", "self-signed-sha1", "self-signed-md5",
		"sha1-root-in-chain", "trusted-certificate", "x509-certificate", "encrypted-pkcs8", "encrypted-legacy", "two-keys"} {
		if !names[name] {
			t.Fatalf("the stated limit %s has no test", name)
		}
	}
	writeApacheFormsForTheLab(t, nil, limits)
}

// writeApacheFormsForTheLab copies the forms into CELIKPANEL_A1B_FORMS_OUT
// (the lab guest only) with a manifest the real-system test reads: name,
// "accept" or "refuse", certificate, key.
func writeApacheFormsForTheLab(t *testing.T, accepted, refused []apacheForm) {
	t.Helper()
	out := os.Getenv("CELIKPANEL_A1B_FORMS_OUT")
	if out == "" {
		return
	}
	if err := os.MkdirAll(out, 0o700); err != nil {
		t.Fatal(err)
	}
	manifest, err := os.OpenFile(filepath.Join(out, "forms.tsv"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	defer manifest.Close()
	copyTo := func(name, path string) string {
		if path == "" {
			return ""
		}
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		target := filepath.Join(out, name+filepath.Ext(path))
		if err := os.WriteFile(target, data, 0o600); err != nil {
			t.Fatal(err)
		}
		return target
	}
	for want, forms := range map[string][]apacheForm{"accept": accepted, "refuse": refused} {
		for _, form := range forms {
			fmt.Fprintf(manifest, "%s\t%s\t%s\t%s\n", form.name, want, copyTo(form.name, form.cert), copyTo(form.name+"-key", form.key))
		}
	}
}

// Point 6: Nginx's path is untouched. Every new refusal, given to Nginx's
// engine, is written and handed to `nginx -t` as before (nginx loads pairs
// itself); the same pair on Apache is refused before any write.
func TestNginxIsNeverRefusedForApachesAllowList(t *testing.T) {
	dir := t.TempDir()
	forms := apacheStatedLimits(t, dir)
	cert, key, _ := writeTestKeyPair(t, dir, "x509.example")
	forms = append(forms, apacheForm{name: "x509-only-block", cert: writeText(t, filepath.Join(dir, "x509-only.crt"),
		strings.ReplaceAll(readTestFile(t, cert), "CERTIFICATE", "X509 CERTIFICATE")), key: key})
	for _, form := range forms {
		t.Run(form.name, func(t *testing.T) {
			ng := newManagedVhostHarness(t)
			data := managedTestData("n.example", managedVhostPlatforms[0].socket)
			data.SSLType, data.SSLCert, data.SSLKey = "custom", form.cert, form.key
			item := ng.item(data, transport.SiteFileTriggerCreate)
			item.SSLCert, item.SSLKey = form.cert, form.key
			results := ng.apply(item)
			if results[0].Outcome != transport.SiteFileOutcomeWritten || ng.validates != 1 || ng.reloads != 1 {
				t.Fatalf("nginx: %+v validates %d reloads %d", results[0], ng.validates, ng.reloads)
			}
			ap := newApacheHarness(t)
			result, err := ap.ag.ApplyManagedVhost(ap.tlsItem("n.example", form.cert, form.key, transport.SiteFileTriggerCreate))
			if err == nil || result.Reason != transport.SiteFileReasonKeyPairRefused || ap.reloads != 0 {
				t.Fatalf("apache: %+v %v", result, err)
			}
		})
	}
}

// Review B's F1 and the forms around it: only CERTIFICATE blocks without
// headers; each refusal names the file, the line and the cause.
func TestApacheFileOutsideTheBlockFormsIsRefused(t *testing.T) {
	dir := t.TempDir()
	later := time.Now().Add(30 * 24 * time.Hour)
	root := testCert(t, "root", testKey(t, "rsa2048"), nil, true, "", later)
	key := testKey(t, "p256")
	leaf := testCert(t, "leaf.example", key, root, false, "", later)
	leafPEM, rootPEM := pemText(certBlock(leaf)), pemText(certBlock(root))
	after := strings.Count(leafPEM, "\n") + 1
	keyPath := writeText(t, filepath.Join(dir, "k.pem"), pemText(keyBlock(t, key)))
	weakCA := testCert(t, "weak CA", testKey(t, "rsa1024"), nil, true, "", later)
	x509Block := func(der []byte) string { return pemText(&pem.Block{Type: "X509 CERTIFICATE", Bytes: der}) }
	named := func(line int, name string) string {
		return fmt.Sprintf("line %d: a block named %s, which CelikPanel does not accept here", line, name)
	}
	noEnd := "-----BEGIN CERTIFICATE-----\nTm90IGEgY2VydGlmaWNhdGU=\n"
	badBase64 := "-----BEGIN CERTIFICATE-----\n!!!!not base64!!!!\n-----END CERTIFICATE-----\n"
	var long strings.Builder
	body := strings.Join(strings.Split(strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(leafPEM, "-----BEGIN CERTIFICATE-----\n"), "-----END CERTIFICATE-----\n")), "\n"), "")
	long.WriteString("-----BEGIN CERTIFICATE-----\n")
	for len(body) > 76 {
		long.WriteString(body[:76] + "\n")
		body = body[76:]
	}
	long.WriteString(body + "\n-----END CERTIFICATE-----\n")
	cases := []struct{ name, text, cause string }{
		{"F1: an RSA-1024 CA in an X509 CERTIFICATE block", leafPEM + x509Block(weakCA.der), named(after, "X509 CERTIFICATE")},
		{"F1: an X509 CERTIFICATE block with junk inside", leafPEM + x509Block([]byte("junk, not a certificate")), named(after, "X509 CERTIFICATE")},
		{"F1: an X509 CERTIFICATE block before the leaf", x509Block(root.der) + leafPEM, named(1, "X509 CERTIFICATE")},
		{"F1: a header line in a CERTIFICATE block", strings.Replace(leafPEM, "-----BEGIN CERTIFICATE-----\n", "-----BEGIN CERTIFICATE-----\nFoo: bar\n\n", 1) + rootPEM,
			"line 2: a header line inside the block CERTIFICATE (CelikPanel accepts blocks without headers)"},
		{"a CRL", leafPEM + pemText(&pem.Block{Type: "X509 CRL", Bytes: []byte("a list")}), named(after, "X509 CRL")},
		{"a block with no END line after the chain", leafPEM + rootPEM + noEnd, "has no -----END line"},
		{"an END line of another name", strings.Replace(leafPEM, "-----END CERTIFICATE-----", "-----END X509 CERTIFICATE-----", 1), "has no matching -----END line"},
		{"a block that is not base64 after the chain", leafPEM + rootPEM + badBase64, "holds a line that is not base64"},
		{"a block that is not base64 between leaf and CA", leafPEM + badBase64 + rootPEM, fmt.Sprintf("line %d: the block CERTIFICATE holds a line that is not base64", after+1)},
		{"a blank line inside a block", strings.Replace(leafPEM, "-----BEGIN CERTIFICATE-----\n", "-----BEGIN CERTIFICATE-----\n\n", 1), "line 2: the block CERTIFICATE holds a line that is not base64"},
		{"lines of 76 characters", long.String(), "line 2: the block CERTIFICATE is not wrapped at 64 characters a line"},
		{"a line of dashes outside the blocks", "----- the chain -----\n" + leafPEM, "line 1: a line outside the blocks holds \"-----\" but is not a -----BEGIN line"},
		{"a control character outside the blocks", "a\x00b\n" + leafPEM, "line 1: a line outside the blocks holds a control character"},
		{"an empty file", "", "holds no CERTIFICATE block"},
		{"only text", "no certificate here\n", "holds no CERTIFICATE block"},
		{"a key in the certificate file beside a key file", leafPEM + pemText(keyBlock(t, key)), named(after, "PRIVATE KEY")},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			certPath := writeText(t, filepath.Join(dir, "c.pem"), tc.text)
			checkKind(t, certPath, keyPath, siteKeyPairUndecodable, tc.cause)
			if kind, _, err := checkApacheKeyPair(certPath, keyPath); !strings.Contains(err.Error(), certPath) {
				t.Fatalf("the refusal names the file: %s %v", kind, err)
			}
		})
	}
	// The key file.
	certPath := writeText(t, filepath.Join(dir, "good.pem"), leafPEM+rootPEM)
	keyPEM := pemText(keyBlock(t, key))
	rsaKey := testKey(t, "rsa2048").(*rsa.PrivateKey)
	params, _ := asn1.Marshal(asn1.ObjectIdentifier{1, 2, 840, 10045, 3, 1, 7})
	paramsPEM := pemText(&pem.Block{Type: "EC PARAMETERS", Bytes: params})
	for _, tc := range []struct{ name, text, cause string }{
		{"a block with no END line after the key", keyPEM + noEnd, "has no -----END line"},
		{"a header line in the key block", strings.Replace(keyPEM, "-----BEGIN PRIVATE KEY-----\n", "-----BEGIN PRIVATE KEY-----\nComment: mine\n\n", 1),
			"line 2: a header line inside the block PRIVATE KEY"},
		{"a certificate in the key file", keyPEM + leafPEM, "a CERTIFICATE block (a key file holds only its key)"},
		{"EC PARAMETERS before an RSA key", paramsPEM + pemText(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(rsaKey)}),
			"follows an EC PARAMETERS block but is not an EC key"},
		{"EC PARAMETERS after the key", keyPEM + paramsPEM, named(strings.Count(keyPEM, "\n")+1, "EC PARAMETERS")},
		{"a public key", pemText(&pem.Block{Type: "PUBLIC KEY", Bytes: []byte("a public key")}), named(1, "PUBLIC KEY")},
		{"an empty key file", "", "holds no PRIVATE KEY, RSA PRIVATE KEY or EC PRIVATE KEY block"},
		{"a PRIVATE KEY block that is no key", pemText(&pem.Block{Type: "PRIVATE KEY", Bytes: []byte("no key at all")}), "line 1: the PRIVATE KEY block does not parse as a key CelikPanel accepts"},
		{"an RSA PRIVATE KEY block holding PKCS #8", strings.ReplaceAll(keyPEM, "PRIVATE KEY", "RSA PRIVATE KEY"), "line 1: the RSA PRIVATE KEY block does not parse as a key CelikPanel accepts"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checkKind(t, certPath, writeText(t, filepath.Join(dir, "k2.pem"), tc.text), siteKeyPairUndecodable, tc.cause)
		})
	}
}

// Review B's F2 and the self-signed rule's other cases: one list for every
// certificate, so each is refused for its SHA-1 signature; with SHA-256 the
// same certificates are accepted.
func TestApacheSelfSignedCertificatesMeetTheSameList(t *testing.T) {
	dir := t.TempDir()
	later := time.Now().Add(30 * 24 * time.Hour)
	write := func(name string, leaf *testIssuer, key crypto.Signer, chain ...*pem.Block) (string, string) {
		return writePEM(t, filepath.Join(dir, name+".crt"), append([]*pem.Block{certBlock(leaf)}, chain...)...),
			writePEM(t, filepath.Join(dir, name+".key"), keyBlock(t, key))
	}
	ca := testCert(t, "same", testKey(t, "p256"), nil, true, "", later)
	rsaKey := testKey(t, "rsa2048")
	cert, key := write("same-name", testCert(t, "same", rsaKey, ca, false, "ecdsa-sha1", later), rsaKey, certBlock(ca))
	check(t, cert, key, true, "signed with ECDSA-SHA1")
	own := testKey(t, "rsa2048").(*rsa.PrivateKey)
	// F2: a self-issued SHA-1 certificate whose authority key id names another
	// directory name first, then itself, and its serial.
	name, err := asn1.Marshal(pkix.Name{CommonName: "f2.example"}.ToRDNSequence())
	if err != nil {
		t.Fatal(err)
	}
	other, err := asn1.Marshal(pkix.Name{CommonName: "another"}.ToRDNSequence())
	if err != nil {
		t.Fatal(err)
	}
	dirName := func(der []byte) []byte {
		out, err := asn1.Marshal(asn1.RawValue{Class: asn1.ClassContextSpecific, Tag: 4, IsCompound: true, Bytes: der})
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	testSerial++
	serial := big.NewInt(testSerial)
	akid, err := asn1.Marshal(struct {
		Issuer asn1.RawValue
		Serial asn1.RawValue
	}{asn1.RawValue{Class: asn1.ClassContextSpecific, Tag: 1, IsCompound: true, Bytes: append(dirName(other), dirName(name)...)},
		asn1.RawValue{Class: asn1.ClassContextSpecific, Tag: 2, Bytes: serial.Bytes()}})
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{SerialNumber: serial, Subject: pkix.Name{CommonName: "f2.example"}, DNSNames: []string{"f2.example"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: later, ExtraExtensions: []pkix.Extension{{Id: asn1.ObjectIdentifier{2, 5, 29, 35}, Value: akid}}}
	der, err := x509.CreateCertificate(rand.Reader, template, template, own.Public(), own)
	if err != nil {
		t.Fatal(err)
	}
	f2 := resignWithWeakDigest(t, der, own, "sha1")
	parsed, err := x509.ParseCertificate(f2)
	if err != nil {
		t.Fatal(err)
	}
	testSerial++
	ku := &x509.Certificate{SerialNumber: big.NewInt(testSerial), Subject: pkix.Name{CommonName: "ku.example"}, DNSNames: []string{"ku.example"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: later, KeyUsage: x509.KeyUsageDigitalSignature, BasicConstraintsValid: true}
	kuDER, err := x509.CreateCertificate(rand.Reader, ku, ku, own.Public(), own)
	if err != nil {
		t.Fatal(err)
	}
	kuDER = resignWithWeakDigest(t, kuDER, own, "sha1")
	kuCert, err := x509.ParseCertificate(kuDER)
	if err != nil {
		t.Fatal(err)
	}
	for name, leaf := range map[string]*testIssuer{
		"F2: authority key id naming another directory name first": {cert: parsed, der: f2, key: own},
		"authority serial not its own":                             selfSignedWithAuthorityKeyID(t, "akid.example", own, big.NewInt(999999)),
		"authority key id of its own":                              selfSignedWithAuthorityKeyID(t, "akid-own.example", own, nil),
		"plain":                                                    testCert(t, "plain.example", own, nil, false, "sha1", later),
		"key usage digitalSignature only":                          {cert: kuCert, der: kuDER, key: own},
	} {
		t.Run(name, func(t *testing.T) {
			cert, key := write("self", leaf, own)
			check(t, cert, key, true, "the site's own certificate (the file "+cert+", line 1) is signed with SHA1-RSA")
		})
	}
	cert, key = write("self-sha256", testCert(t, "plain.example", own, nil, false, "", later), own)
	check(t, cert, key, false, "")
}

// Fix round 2, point 8: the panel certificate's challenge site answers the
// server's administrator, so a pair of another site that is refused is named
// with its site, its file and its cause, as readiness names it; nothing is
// reloaded.
func TestApachePanelChallengeSiteRefusalTellsTheAdministrator(t *testing.T) {
	h := newApacheHarness(t)
	dir := t.TempDir()
	weakKey := testKey(t, "rsa1024")
	cert := writePEM(t, filepath.Join(dir, "broken.crt"), certBlock(testCert(t, "broken.example", weakKey, nil, false, "", time.Now().Add(24*time.Hour))))
	key := writePEM(t, filepath.Join(dir, "broken.key"), keyBlock(t, weakKey))
	file := filepath.Join(apacheDir, "sites-enabled", "broken.example.conf")
	writeTestFile(t, file, "<VirtualHost *:443>\n    ServerName broken.example\n    SSLCertificateFile "+cert+"\n    SSLCertificateKeyFile "+key+"\n</VirtualHost>\n", 0o644)
	name := "celikpanel-panel-acme-0123456789abcdef01234567"
	err := h.ag.ApplyVhostWithCommandRunner(t.Context(), name, RenderApachePanelChallengeSite("panel.example", "/var/lib/celikpanel/acme/panel"), noRunner)
	var refused *SiteKeyPairRefusedError
	if !errors.As(err, &refused) || !refused.ForAdministrator {
		t.Fatalf("want the administrator's refusal, got %v", err)
	}
	for _, part := range []string{"named by " + file + " (broken.example)", "has an RSA key of 1024 bits", "Who acts: the server's administrator"} {
		if !strings.Contains(err.Error(), part) {
			t.Fatalf("lacks %q: %v", part, err)
		}
	}
	if h.reloads != 0 {
		t.Fatalf("reloads %d", h.reloads)
	}
	if _, err := os.Lstat(ApacheSiteVhostPath(name)); !os.IsNotExist(err) {
		t.Fatal("the challenge site is put back")
	}
}
