package services

import (
	"bytes"
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/rsa"
	"crypto/x509"
	"encoding/asn1"
	"encoding/base64"
	"encoding/pem"
	"fmt"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// Fix round 2, point 10: a small grammar makes certificate and key files
// (block names, header lines, wrapping, text between blocks, orders, key
// encodings, truncations). Every file the check accepts must be described by
// the allow list as written in apacheAllowListDescribes, an independent reading
// with Go's own PEM decoder; a file the grammar made only of allowed parts
// must be accepted; a file with a part outside the list must be refused.
// With CELIKPANEL_A1B_LOADER (the lab guest only: a Python program that loads
// pairs with the system's libssl as mod_ssl does) every accepted pair must
// load in the real library.

// apachePropertyRuns is the number of generated pairs.
const apachePropertyRuns = 3000

type propertyMaterial struct {
	leaves []*testIssuer
	chain  []*testIssuer // allowed chain certificates
	weak   []*testIssuer // chain certificates outside the list
	other  crypto.Signer
}

type propertyBlock struct {
	name string
	der  []byte
	// outside: why this block puts the file outside the allow list ("").
	outside string
}

type propertyCase struct {
	cert, key string // the files' text
	combined  bool   // the key is in the certificate file (no key file)
	outside   []string
	truncated bool
}

func newPropertyMaterial(t *testing.T) propertyMaterial {
	t.Helper()
	later := time.Now().Add(30 * 24 * time.Hour)
	root := testCert(t, "A1b property root", testKey(t, "rsa2048"), nil, true, "", later)
	inter := signedCert(t, "A1b property intermediate", testKey(t, "p384"), root, true, x509.SHA384WithRSA)
	m := propertyMaterial{chain: []*testIssuer{inter, root}, other: testKey(t, "p256")}
	for _, kind := range []string{"rsa2048", "p256", "ed25519"} {
		m.leaves = append(m.leaves, testCert(t, "leaf.example", testKey(t, kind), inter, false, "", later))
	}
	m.weak = []*testIssuer{
		testCert(t, "A1b property weak CA", testKey(t, "rsa1024"), nil, true, "", later),
		testCert(t, "A1b property SHA-1 CA", testKey(t, "rsa2048"), root, true, "sha1", later),
	}
	return m
}

// generate makes one case from r.
func (m propertyMaterial) generate(t *testing.T, r *rand.Rand) propertyCase {
	t.Helper()
	var c propertyCase
	out := func(why string) { c.outside = append(c.outside, why) }
	leaf := m.leaves[r.IntN(len(m.leaves))]
	certs := []propertyBlock{{name: "CERTIFICATE", der: leaf.der}}
	for i := r.IntN(3); i > 0; i-- {
		switch n := r.IntN(10); {
		case n < 7:
			certs = append(certs, propertyBlock{name: "CERTIFICATE", der: m.chain[r.IntN(len(m.chain))].der})
		case n < 9:
			certs = append(certs, propertyBlock{name: "CERTIFICATE", der: m.weak[r.IntN(len(m.weak))].der, outside: "a chain certificate outside the list"})
		default:
			certs = append(certs, propertyBlock{name: "CERTIFICATE", der: []byte("not a certificate at all"), outside: "a block that is no certificate"})
		}
	}
	if len(certs) > 1 && r.IntN(12) == 0 {
		certs[0], certs[1] = certs[1], certs[0]
		out("the site's certificate is not first")
	}
	// The key block: an encoding of the leaf's key.
	signer := leaf.key
	if r.IntN(25) == 0 {
		signer = m.other
		out("the key is another certificate's")
	}
	var keys []propertyBlock
	pkcs8, err := x509.MarshalPKCS8PrivateKey(signer)
	if err != nil {
		t.Fatal(err)
	}
	keyBlock := propertyBlock{name: "PRIVATE KEY", der: pkcs8}
	switch k := signer.(type) {
	case *rsa.PrivateKey:
		if r.IntN(3) == 0 {
			keyBlock = propertyBlock{name: "RSA PRIVATE KEY", der: x509.MarshalPKCS1PrivateKey(k)}
		}
	case *ecdsa.PrivateKey:
		if r.IntN(3) == 0 {
			sec1, err := x509.MarshalECPrivateKey(k)
			if err != nil {
				t.Fatal(err)
			}
			keyBlock = propertyBlock{name: "EC PRIVATE KEY", der: sec1}
		}
	}
	if r.IntN(25) == 0 {
		// A key block under another key name than its encoding's.
		names := map[string]string{"PRIVATE KEY": "RSA PRIVATE KEY", "RSA PRIVATE KEY": "EC PRIVATE KEY", "EC PRIVATE KEY": "PRIVATE KEY"}
		keyBlock.name = names[keyBlock.name]
		out("a key block whose name is not its encoding")
	}
	_, isEC := signer.(*ecdsa.PrivateKey)
	if r.IntN(5) == 0 {
		params, _ := asn1.Marshal(asn1.ObjectIdentifier{1, 2, 840, 10045, 3, 1, 7})
		keys = append(keys, propertyBlock{name: "EC PARAMETERS", der: params})
		if !isEC {
			out("EC PARAMETERS before a key that is not an EC key")
		}
	}
	keys = append(keys, keyBlock)
	if r.IntN(25) == 0 {
		extra, _ := x509.MarshalPKCS8PrivateKey(m.other)
		keys = append(keys, propertyBlock{name: "PRIVATE KEY", der: extra})
		out("a second key")
	}
	if r.IntN(30) == 0 {
		keys = append(keys, propertyBlock{name: "EC PARAMETERS", der: []byte{6, 1, 1}})
		out("EC PARAMETERS after the key")
	}
	// Another block name somewhere.
	if r.IntN(8) == 0 {
		names := []string{"X509 CERTIFICATE", "TRUSTED CERTIFICATE", "X509 CRL", "ENCRYPTED PRIVATE KEY", "PUBLIC KEY", "CERTIFICATE REQUEST"}
		name := names[r.IntN(len(names))]
		block := propertyBlock{name: name, der: leaf.der, outside: "a block named " + name}
		if r.IntN(2) == 0 {
			certs = append(certs[:1], append([]propertyBlock{block}, certs[1:]...)...)
			if r.IntN(2) == 0 {
				certs[0], certs[1] = certs[1], certs[0]
			}
		} else {
			keys = append(keys, block)
		}
	}
	combined := r.IntN(4) == 0
	c.combined = combined
	certFile := certs
	if combined {
		at := r.IntN(len(certFile) + 1)
		certFile = append(append(append([]propertyBlock{}, certFile[:at]...), keys...), certFile[at:]...)
	}
	render := func(blocks []propertyBlock) string {
		var b strings.Builder
		texts := []string{"subject=CN = leaf.example", "Bag Attributes", "    localKeyID: 01 02 03", "# a note", "", "\tindented text"}
		bad := []string{"----- a line of dashes -----", "text with a \x00 in it", "-----BEGIN CERTIFICATE----- trailing"}
		for _, block := range blocks {
			if r.IntN(4) == 0 {
				b.WriteString(texts[r.IntN(len(texts))] + "\n")
			}
			if r.IntN(40) == 0 {
				b.WriteString(bad[r.IntN(len(bad))] + "\n")
				out("text outside the list between blocks")
			}
			if block.outside != "" {
				out(block.outside)
			}
			b.WriteString(m.renderBlock(r, block, out))
		}
		if r.IntN(4) == 0 {
			b.WriteString(texts[r.IntN(len(texts))] + "\n")
		}
		text := b.String()
		if r.IntN(5) == 0 {
			text = strings.ReplaceAll(text, "\n", "\r\n")
		}
		if r.IntN(25) == 0 && len(text) > 0 {
			text = text[:r.IntN(len(text))]
			c.truncated = true
		}
		return text
	}
	c.cert = render(certFile)
	if !combined {
		c.key = render(keys)
	}
	return c
}

// renderBlock writes one block, wrapped at 64 characters, or with a
// mutation outside the list.
func (m propertyMaterial) renderBlock(r *rand.Rand, block propertyBlock, out func(string)) string {
	encoded := base64.StdEncoding.EncodeToString(block.der)
	width := 64
	switch r.IntN(20) {
	case 0:
		width = 76
	case 1:
		width = 48
	case 2:
		width = len(encoded) + 1
	}
	var lines []string
	for rest := encoded; len(rest) > 0; {
		n := min(width, len(rest))
		lines = append(lines, rest[:n])
		rest = rest[n:]
	}
	standard := string(pem.EncodeToMemory(&pem.Block{Type: block.name, Bytes: block.der}))
	text := "-----BEGIN " + block.name + "-----\n" + strings.Join(lines, "\n") + "\n-----END " + block.name + "-----\n"
	if text != standard {
		out("not wrapped at 64 characters")
	}
	switch r.IntN(60) {
	case 0:
		text = strings.Replace(text, "-----\n", "-----\nComment: mine\n\n", 1)
		out("a header line")
	case 1:
		text = strings.Replace(text, "-----\n", "-----\nProc-Type: 4,ENCRYPTED\nDEK-Info: AES-128-CBC,00112233445566778899AABBCCDDEEFF\n\n", 1)
		out("an encryption header")
	case 2:
		text = strings.Replace(text, "\n-----END", " \n-----END", 1)
		out("a space after a base64 line")
	case 3:
		text = strings.Replace(text, "-----\n", "-----\n\n", 1)
		out("a blank line inside the block")
	case 4:
		text = strings.Replace(text, "-----END "+block.name, "-----END OTHER", 1)
		out("an END line of another name")
	}
	return text
}

// apacheAllowListDescribes reads a pair as the allow list's description says,
// independently of the check: "" when it is described.
func apacheAllowListDescribes(certText, keyText string, combined bool) string {
	type found struct {
		name string
		der  []byte
	}
	read := func(text string) ([]found, string) {
		text = strings.ReplaceAll(text, "\r\n", "\n")
		if text != "" && !strings.HasSuffix(text, "\n") {
			text += "\n"
		}
		rest := []byte(text)
		var blocks []found
		for {
			block, after := pem.Decode(rest)
			if block == nil {
				break
			}
			standard := pem.EncodeToMemory(&pem.Block{Type: block.Type, Bytes: block.Bytes})
			at := bytes.Index(rest, standard)
			if len(block.Headers) > 0 || at < 0 || at+len(standard) != len(rest)-len(after) {
				return nil, "a block not in the standard form (headers, wrapping, its END line)"
			}
			if outside := string(rest[:at]); strings.Contains(outside, "-----") || strings.ContainsFunc(outside, func(r rune) bool { return r < 0x20 && r != '\t' && r != '\n' || r == 0x7f }) {
				return nil, "text outside the blocks that the list does not allow"
			}
			blocks = append(blocks, found{block.Type, block.Bytes})
			rest = after
		}
		if strings.Contains(string(rest), "-----") || strings.ContainsFunc(string(rest), func(r rune) bool { return r < 0x20 && r != '\t' && r != '\n' || r == 0x7f }) {
			return nil, "text after the blocks that the list does not allow"
		}
		return blocks, ""
	}
	certBlocks, why := read(certText)
	if why != "" {
		return why
	}
	keyBlocks := certBlocks
	if !combined {
		if keyBlocks, why = read(keyText); why != "" {
			return why
		}
	}
	allowedSignatures := map[string]bool{"SHA256-RSA": true, "SHA384-RSA": true, "SHA512-RSA": true, "SHA256-RSAPSS": true, "SHA384-RSAPSS": true,
		"SHA512-RSAPSS": true, "ECDSA-SHA256": true, "ECDSA-SHA384": true, "ECDSA-SHA512": true, "Ed25519": true}
	var certs []*x509.Certificate
	for _, block := range certBlocks {
		if block.name != "CERTIFICATE" {
			if combined && (block.name == "PRIVATE KEY" || block.name == "RSA PRIVATE KEY" || block.name == "EC PRIVATE KEY" || block.name == "EC PARAMETERS") {
				continue
			}
			return "a block named " + block.name + " in the certificate file"
		}
		cert, err := x509.ParseCertificate(block.der)
		if err != nil {
			return "a CERTIFICATE block that is no certificate"
		}
		switch k := cert.PublicKey.(type) {
		case *rsa.PublicKey:
			if k.N.BitLen() < 2048 {
				return "an RSA key under 2048 bits"
			}
		case *ecdsa.PublicKey:
			if name := k.Curve.Params().Name; name != "P-256" && name != "P-384" && name != "P-521" {
				return "a curve outside the list"
			}
		case ed25519.PublicKey:
		default:
			return "a key kind outside the list"
		}
		if !allowedSignatures[cert.SignatureAlgorithm.String()] {
			return "a signature outside the list"
		}
		certs = append(certs, cert)
	}
	if len(certs) == 0 {
		return "no certificate"
	}
	var key any
	keys := 0
	for i, block := range keyBlocks {
		var err error
		switch block.name {
		case "CERTIFICATE":
			if !combined {
				return "a certificate in the key file"
			}
			continue
		case "PRIVATE KEY":
			key, err = x509.ParsePKCS8PrivateKey(block.der)
		case "RSA PRIVATE KEY":
			key, err = x509.ParsePKCS1PrivateKey(block.der)
		case "EC PRIVATE KEY":
			key, err = x509.ParseECPrivateKey(block.der)
		case "EC PARAMETERS":
			if i+1 >= len(keyBlocks) {
				return "EC PARAMETERS not directly before the key"
			}
			var next any
			switch keyBlocks[i+1].name {
			case "PRIVATE KEY":
				next, _ = x509.ParsePKCS8PrivateKey(keyBlocks[i+1].der)
			case "EC PRIVATE KEY":
				next, _ = x509.ParseECPrivateKey(keyBlocks[i+1].der)
			}
			if _, ok := next.(*ecdsa.PrivateKey); !ok {
				return "EC PARAMETERS not directly before an EC key"
			}
			continue
		default:
			return "a block named " + block.name + " in the key file"
		}
		if err != nil {
			return "a key block that does not parse by its name"
		}
		keys++
	}
	if keys != 1 {
		return strconv.Itoa(keys) + " keys"
	}
	public, ok := key.(interface{ Public() crypto.PublicKey })
	if !ok {
		return "a key kind outside the list"
	}
	if equal, ok := public.Public().(interface{ Equal(crypto.PublicKey) bool }); !ok || !equal.Equal(certs[0].PublicKey) {
		return "the key is not the first certificate's"
	}
	return ""
}

func TestApacheAllowListProperty(t *testing.T) {
	m := newPropertyMaterial(t)
	seed := uint64(time.Now().UnixNano())
	if text := os.Getenv("CELIKPANEL_A1B_PROPERTY_SEED"); text != "" {
		seed, _ = strconv.ParseUint(text, 10, 64)
	}
	r := rand.New(rand.NewPCG(seed, 2026))
	dir := t.TempDir()
	loader := os.Getenv("CELIKPANEL_A1B_LOADER")
	var manifest strings.Builder
	type loaded struct {
		cert, key string
		accepted  bool
	}
	var written []loaded
	accepted, refused, complete := 0, 0, 0
	for i := 0; i < apachePropertyRuns; i++ {
		c := m.generate(t, r)
		certPath := writeText(t, filepath.Join(dir, fmt.Sprintf("%d.crt", i)), c.cert)
		keyPath := ""
		if !c.combined {
			keyPath = writeText(t, filepath.Join(dir, fmt.Sprintf("%d.key", i)), c.key)
		}
		kind, _, err := checkApacheKeyPair(certPath, keyPath)
		switch {
		case err == nil:
			accepted++
			if why := apacheAllowListDescribes(c.cert, c.key, c.combined); why != "" {
				t.Fatalf("seed %d case %d: accepted, but outside the allow list's description (%s)\n%s\n%s", seed, i, why, c.cert, c.key)
			}
			// A truncation can cut away the part outside the list whole (a
			// block after the key), so for a truncated file the independent
			// reading above is the judge.
			if len(c.outside) > 0 && !c.truncated {
				t.Fatalf("seed %d case %d: accepted with a part outside the list (%s)", seed, i, strings.Join(c.outside, "; "))
			}
		default:
			refused++
			if len(c.outside) == 0 && !c.truncated {
				t.Fatalf("seed %d case %d: made only of allowed parts, but refused: %s %v", seed, i, kind, err)
			}
		}
		if len(c.outside) == 0 && !c.truncated {
			complete++
		}
		if loader != "" {
			written = append(written, loaded{certPath, keyPath, err == nil})
			fmt.Fprintf(&manifest, "%s\t%s\n", certPath, keyPath)
		}
	}
	t.Logf("seed %d: %d pairs, %d accepted, %d refused, %d made only of allowed parts", seed, apachePropertyRuns, accepted, refused, complete)
	if accepted < apachePropertyRuns/8 || refused < apachePropertyRuns/10 {
		t.Fatalf("the grammar must make both: %d accepted, %d refused", accepted, refused)
	}
	if loader == "" {
		return
	}
	list := writeText(t, filepath.Join(dir, "manifest.tsv"), manifest.String())
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	out, err := exec.CommandContext(ctx, "python3", loader, list).Output()
	if err != nil {
		t.Fatalf("the loader: %v", err)
	}
	answers := strings.Split(strings.TrimSpace(string(out)), "\n")
	if len(answers) != len(written) {
		t.Fatalf("the loader answered %d of %d", len(answers), len(written))
	}
	loadedAccepted, refusedLoaded := 0, 0
	for i, answer := range answers {
		ok := answer == "ok"
		switch {
		case written[i].accepted && !ok:
			t.Errorf("seed %d case %d: accepted by the check, but the TLS library refuses it: %s\n%s", seed, i, answer, readTestFile(t, written[i].cert))
		case written[i].accepted:
			loadedAccepted++
		case ok:
			refusedLoaded++
		}
	}
	t.Logf("the TLS library loaded all %d accepted pairs; of the %d refused, it would have loaded %d", loadedAccepted, refused, refusedLoaded)
	if report := os.Getenv("CELIKPANEL_A1B_PROPERTY_REPORT"); report != "" {
		line := fmt.Sprintf("property: seed %d, %d pairs: %d accepted by the check, all %d loaded by the system's libssl as mod_ssl loads them = %v; %d refused, of which libssl would load %d\n",
			seed, apachePropertyRuns, accepted, loadedAccepted, loadedAccepted == accepted, refused, refusedLoaded)
		if err := os.WriteFile(report, []byte(line), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}
