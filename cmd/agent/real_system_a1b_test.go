//go:build linux && realsystem

package main

import (
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha1" //nolint:gosec // lab: a SHA-1 signature Apache must refuse
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/hostingpath"
	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/transport"
)

// Real-system evidence for slice A1b (Apache reloads only what will load;
// certificates on an Apache server): run only inside a disposable QEMU guest
// booted from a Debian 13 or Ubuntu 26.04 cloud image whose only route out is
// to its package mirrors, with certbot and a local Pebble test authority
// (never a real CA), build tag realsystem plus CELIKPANEL_REAL_SYSTEM_A1B=1
// and the marker file below. Never run it on an installed server. It drives
// the Agent's own code: its install step and readiness, Agent.ApplyVhost on
// Apache, Agent.IssueLetsEncryptCertificate, the panel certificate's
// challenge, and SiteCertificateRenewalStateV1. Each check is reported in
// CELIKPANEL_A1B_REPORT with RESULT lines; the lab driver
// (deploy/e2e/a1b/run-in-guest.sh) runs certbot's renewal and the hook with
// this binary moved away between the two phases.
//
// A1b gerçek sistem kanıtı; yalnız atılabilir sanal makinede, yerel Pebble.

const a1bMarker = "/etc/celikpanel-a1b-lab"

func a1bGuard(t *testing.T) *os.File {
	t.Helper()
	if os.Getenv("CELIKPANEL_REAL_SYSTEM_A1B") != "1" {
		t.Skip("real-system A1b run only in the disposable lab guest")
	}
	if _, err := os.Stat(a1bMarker); err != nil {
		t.Fatalf("refusing to run outside the disposable lab guest (marker %s missing)", a1bMarker)
	}
	path := os.Getenv("CELIKPANEL_A1B_REPORT")
	if path == "" {
		path = "/var/tmp/a1b-report.txt"
	}
	report, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	return report
}

// a1bIssuer is a certificate with its key.
type a1bIssuer struct {
	cert *x509.Certificate
	der  []byte
	key  crypto.Signer
}

func a1bKey(t *testing.T, kind string) crypto.Signer {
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
	default:
		key, err = ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	}
	if err != nil {
		t.Fatal(err)
	}
	return key
}

// a1bCert signs key's certificate for domain with issuer (nil: itself) with
// SHA-256, or again with digest ("sha1", "md5"; RSA issuers only).
func a1bCert(t *testing.T, domain string, key crypto.Signer, issuer *a1bIssuer, ca bool, digest string) *a1bIssuer {
	t.Helper()
	template := &x509.Certificate{SerialNumber: big.NewInt(time.Now().UnixNano()), Subject: pkix.Name{CommonName: domain},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(24 * time.Hour), BasicConstraintsValid: true, IsCA: ca}
	if ca {
		template.KeyUsage = x509.KeyUsageCertSign
	} else {
		template.DNSNames = []string{domain, "www." + domain}
		template.KeyUsage = x509.KeyUsageDigitalSignature
		template.ExtKeyUsage = []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}
	}
	parent, signer := template, key
	if issuer != nil {
		parent, signer = issuer.cert, issuer.key
	}
	der, err := x509.CreateCertificate(rand.Reader, template, parent, key.Public(), signer)
	if err != nil {
		t.Fatal(err)
	}
	switch digest {
	case "":
	case "ecdsa-sha1", "pss-sha1", "oiw-sha1":
		der = a1bResignOther(t, der, signer, digest)
	default:
		der = resignWeakDigest(t, der, signer.(*rsa.PrivateKey), digest)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	return &a1bIssuer{cert: cert, der: der, key: key}
}

// a1bResignOther signs der again with one of fix round 1's algorithms
// (review B, M2): ecdsa-with-SHA1 (an ECDSA signer), RSA-PSS with SHA-1 and
// its default parameters, the old OIW SHA-1 identifier.
func a1bResignOther(t *testing.T, der []byte, signer crypto.Signer, alg string) []byte {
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
	var algDER []byte
	var err error
	switch alg {
	case "ecdsa-sha1":
		algDER, err = asn1.Marshal(struct{ Algorithm asn1.ObjectIdentifier }{asn1.ObjectIdentifier{1, 2, 840, 10045, 4, 1}})
	case "pss-sha1":
		algDER, err = asn1.Marshal(pkix.AlgorithmIdentifier{Algorithm: asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 1, 10},
			Parameters: asn1.RawValue{FullBytes: []byte{0x30, 0x00}}})
	default:
		algDER, err = asn1.Marshal(pkix.AlgorithmIdentifier{Algorithm: asn1.ObjectIdentifier{1, 3, 14, 3, 2, 29}, Parameters: asn1.NullRawValue})
	}
	if err != nil {
		t.Fatal(err)
	}
	fields[2] = asn1.RawValue{FullBytes: algDER}
	tbs, err := asn1.Marshal(fields)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha1.Sum(tbs) //nolint:gosec // lab
	var signature []byte
	switch alg {
	case "ecdsa-sha1":
		signature, err = ecdsa.SignASN1(rand.Reader, signer.(*ecdsa.PrivateKey), sum[:])
	case "pss-sha1":
		signature, err = rsa.SignPSS(rand.Reader, signer.(*rsa.PrivateKey), crypto.SHA1, sum[:], &rsa.PSSOptions{SaltLength: 20})
	default:
		signature, err = rsa.SignPKCS1v15(rand.Reader, signer.(*rsa.PrivateKey), crypto.SHA1, sum[:])
	}
	if err != nil {
		t.Fatal(err)
	}
	out, err := asn1.Marshal(struct {
		TBS asn1.RawValue
		Alg asn1.RawValue
		Sig asn1.BitString
	}{asn1.RawValue{FullBytes: tbs}, asn1.RawValue{FullBytes: algDER}, asn1.BitString{Bytes: signature, BitLength: len(signature) * 8}})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// a1bAKIDCert is a self-signed RSA certificate for domain, signed with
// SHA-1, whose authority key identifier names its own key id and the serial
// serial (nil: its own serial).
func a1bAKIDCert(t *testing.T, domain string, key *rsa.PrivateKey, serial *big.Int) *a1bIssuer {
	t.Helper()
	own := big.NewInt(time.Now().UnixNano())
	if serial == nil {
		serial = own
	}
	keyID := []byte{1, 2, 3, 4, 5, 6, 7, 8}
	akid, err := asn1.Marshal(struct {
		KeyID  []byte   `asn1:"optional,tag:0"`
		Serial *big.Int `asn1:"optional,tag:2"`
	}{keyID, serial})
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{SerialNumber: own, Subject: pkix.Name{CommonName: domain}, DNSNames: []string{domain, "www." + domain},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(24 * time.Hour), SubjectKeyId: keyID,
		ExtraExtensions: []pkix.Extension{{Id: asn1.ObjectIdentifier{2, 5, 29, 35}, Value: akid}}}
	der, err := x509.CreateCertificate(rand.Reader, template, template, key.Public(), key)
	if err != nil {
		t.Fatal(err)
	}
	der = resignWeakDigest(t, der, key, "sha1")
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	return &a1bIssuer{cert: cert, der: der, key: key}
}

// a1bOpenSSLKinds are the pairs made by the system's OpenSSL (key types Go
// cannot make): self-signed, SHA-256 where a digest applies.
var a1bOpenSSLKinds = map[string][]string{
	"ed448":       {"genpkey", "-algorithm", "ED448"},
	"brainpool":   {"genpkey", "-algorithm", "EC", "-pkeyopt", "ec_paramgen_curve:brainpoolP256r1"},
	"secp256k1":   {"genpkey", "-algorithm", "EC", "-pkeyopt", "ec_paramgen_curve:secp256k1"},
	"rsa-pss-key": {"genpkey", "-algorithm", "RSA-PSS", "-pkeyopt", "rsa_keygen_bits:2048"},
	"dsa2048":     {"genpkey", "-paramfile", "PARAMS"},
}

// a1bOpenSSLPair writes an a1bOpenSSLKinds pair to the paths; no key is
// ever printed (openssl writes to the files, its errors only are read).
func a1bOpenSSLPair(t *testing.T, domain, kind, cert, key string) {
	t.Helper()
	run := func(args ...string) {
		t.Helper()
		if out, err := exec.Command("openssl", args...).CombinedOutput(); err != nil {
			t.Fatalf("openssl %s for %s: %v %s", args[0], kind, err, a1aShort(string(out)))
		}
	}
	args := slices.Clone(a1bOpenSSLKinds[kind])
	if kind == "dsa2048" {
		params := key + ".params"
		run("genpkey", "-genparam", "-algorithm", "DSA", "-pkeyopt", "dsa_paramgen_bits:2048", "-out", params)
		defer os.Remove(params)
		args[2] = params
	}
	run(append(args, "-out", key)...)
	if err := os.Chmod(key, 0o600); err != nil {
		t.Fatal(err)
	}
	req := []string{"req", "-x509", "-new", "-key", key, "-subj", "/CN=" + domain, "-addext", "subjectAltName=DNS:" + domain + ",DNS:www." + domain, "-days", "2", "-out", cert}
	if kind != "ed448" {
		req = append(req, "-sha256")
	}
	run(req...)
}

// a1bPair writes a pair of the kind where the Agent's validation accepts a
// site's certificate, and returns its paths.
func a1bPair(t *testing.T, domain, kind string) (string, string) {
	t.Helper()
	if _, ok := a1bOpenSSLKinds[kind]; ok {
		dir := filepath.Join(legacyCertbotConfigDir, "live", domain)
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		cert, priv := filepath.Join(dir, "fullchain.pem"), filepath.Join(dir, "privkey.pem")
		a1bOpenSSLPair(t, domain, kind, cert, priv)
		return cert, priv
	}
	block := func(c *a1bIssuer) []byte { return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: c.der}) }
	root := a1bCert(t, "A1b lab root", a1bKey(t, "rsa2048"), nil, true, "")
	key := a1bKey(t, "p256")
	var chain []byte
	switch kind {
	case "good":
		chain = append(block(a1bCert(t, domain, key, root, false, "")), block(root)...)
	case "self-sha1":
		key = a1bKey(t, "rsa2048")
		chain = block(a1bCert(t, domain, key, nil, false, "sha1"))
	case "rsa1024":
		key = a1bKey(t, "rsa1024")
		chain = append(block(a1bCert(t, domain, key, root, false, "")), block(root)...)
	case "self1024":
		key = a1bKey(t, "rsa1024")
		chain = block(a1bCert(t, domain, key, nil, false, ""))
	case "p224":
		key = a1bKey(t, "p224")
		chain = append(block(a1bCert(t, domain, key, root, false, "")), block(root)...)
	case "ca1024":
		weak := a1bCert(t, "A1b lab weak CA", a1bKey(t, "rsa1024"), nil, true, "")
		chain = append(block(a1bCert(t, domain, key, weak, false, "")), block(weak)...)
	case "sha1-leaf", "md5-leaf":
		chain = append(block(a1bCert(t, domain, key, root, false, strings.TrimSuffix(kind, "-leaf"))), block(root)...)
	case "sha1-inter", "md5-inter":
		inter := a1bCert(t, "A1b lab intermediate", a1bKey(t, "rsa2048"), root, true, strings.TrimSuffix(kind, "-inter"))
		chain = append(block(a1bCert(t, domain, key, inter, false, "")), block(inter)...)
	case "sha1-unrelated":
		other := a1bCert(t, "A1b lab unrelated", a1bKey(t, "rsa2048"), root, true, "sha1")
		chain = append(append(block(a1bCert(t, domain, key, root, false, "")), block(root)...), block(other)...)
	case "garbage":
		chain = append(block(a1bCert(t, domain, key, root, false, "")), pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: []byte("not a certificate")})...)
	case "mismatch":
		chain = block(a1bCert(t, domain, key, root, false, ""))
		key = a1bKey(t, "p256")
	// Fix round 1 (review B, M1): a block that does not decode.
	case "noend":
		chain = append(append(block(a1bCert(t, domain, key, root, false, "")), block(root)...), []byte("-----BEGIN CERTIFICATE-----\nTm90IGEgY2VydGlmaWNhdGU=\n")...)
	case "badbase64":
		chain = append(append(block(a1bCert(t, domain, key, root, false, "")), block(root)...), []byte(a1bBadBase64)...)
	case "badmiddle":
		chain = append(append(block(a1bCert(t, domain, key, root, false, "")), []byte(a1bBadBase64)...), block(root)...)
	// Fix round 1 (review B, M2): self-signed only as OpenSSL counts it, and
	// algorithms Go cannot name.
	case "same-name-ecdsa-sha1":
		ca := a1bCert(t, domain, a1bKey(t, "p256"), nil, true, "")
		key = a1bKey(t, "rsa2048")
		chain = append(block(a1bCert(t, domain, key, ca, false, "ecdsa-sha1")), block(ca)...)
	case "akid-serial", "akid-own":
		rsaKey := a1bKey(t, "rsa2048").(*rsa.PrivateKey)
		key = rsaKey
		var serial *big.Int
		if kind == "akid-serial" {
			serial = big.NewInt(999999)
		}
		chain = block(a1bAKIDCert(t, domain, rsaKey, serial))
	case "pss-sha1-inter", "oiw-sha1-inter":
		inter := a1bCert(t, "A1b lab intermediate", a1bKey(t, "rsa2048"), root, true, strings.TrimSuffix(kind, "-inter"))
		chain = append(block(a1bCert(t, domain, key, inter, false, "")), block(inter)...)
	default:
		t.Fatalf("kind %s", kind)
	}
	keyDER, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(legacyCertbotConfigDir, "live", domain)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	cert, priv := filepath.Join(dir, "fullchain.pem"), filepath.Join(dir, "privkey.pem")
	a1aWrite(t, cert, string(chain), "", 0o644)
	a1aWrite(t, priv, string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyDER})), "", 0o600)
	return cert, priv
}

const a1bBadBase64 = "-----BEGIN CERTIFICATE-----\n!!!!not base64!!!!\n-----END CERTIFICATE-----\n"

// a1bServedByOpenSSL is the SHA-256 of the certificate 127.0.0.1:443 offers
// for name, read with the system's OpenSSL (it speaks every key type Apache
// serves, Ed448 too), or "".
func a1bServedByOpenSSL(name string) string {
	out, err := exec.Command("sh", "-c", "openssl s_client -connect 127.0.0.1:443 -servername \"$1\" </dev/null 2>/dev/null | "+
		"openssl x509 -outform DER 2>/dev/null | sha256sum", "sh", name).Output()
	if err != nil {
		return ""
	}
	sum, _, _ := strings.Cut(strings.TrimSpace(string(out)), " ")
	if sum == "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855" { // nothing
		return ""
	}
	return sum
}

// a1bFirstCertSum is the SHA-256 of the file's first certificate.
func a1bFirstCertSum(path string) string {
	data, _ := os.ReadFile(path)
	for {
		var block *pem.Block
		block, data = pem.Decode(data)
		if block == nil {
			return ""
		}
		if block.Type == "CERTIFICATE" {
			sum := sha256.Sum256(block.Bytes)
			return hex.EncodeToString(sum[:])
		}
	}
}

// a1bUnguarded measures what the pair does to this system's Apache when
// nothing guards it: a site of its own names it, written straight into
// sites-enabled, and Apache is reloaded as logrotate reloads it. Apache is
// started again when it stopped, and the site is removed.
func a1bUnguarded(t *testing.T, cert, key string) string {
	t.Helper()
	conf := "/etc/apache2/sites-enabled/a1b-unguarded.conf"
	a1aWrite(t, conf, "<VirtualHost *:443>\n    ServerName a1b-unguarded.test\n    SSLEngine on\n    SSLCertificateFile "+cert+
		"\n    SSLCertificateKeyFile "+key+"\n</VirtualHost>\n", "", 0o644)
	defer func() {
		_ = os.Remove(conf)
		if active, _ := a1aCommand("systemctl", "is-active", "apache2"); strings.TrimSpace(active) != "active" {
			_, _ = a1aCommand("systemctl", "start", "apache2")
		} else {
			_, _ = a1aCommand("systemctl", "reload", "apache2")
		}
		for i := 0; i < 50; i++ {
			if code, _, _, err := a1aGet("GET", "http", "a1b-o.test", "/"); err == nil && code == 200 {
				break
			}
			time.Sleep(200 * time.Millisecond)
		}
		time.Sleep(time.Second)
	}()
	if _, err := a1aCommand("systemctl", "reload", "apache2"); err != nil {
		return "the reload itself failed: " + a1aShort(err.Error())
	}
	time.Sleep(3 * time.Second)
	if active, _ := a1aCommand("systemctl", "is-active", "apache2"); strings.TrimSpace(active) != "active" {
		return "STOPS Apache (" + strings.TrimSpace(active) + " 3 s after the reload)"
	}
	want := a1bFirstCertSum(cert)
	if served := a1bServedByOpenSSL("a1b-unguarded.test"); served != "" && served == want {
		return "SERVED by Apache"
	} else if served != "" {
		return "Apache keeps running and offers another certificate for the name (not served)"
	}
	return "Apache keeps running; no handshake completes for the name (not served)"
}

// a1bWatch reads a file every millisecond until stopped and counts the reads
// in which it holds text.
type a1bWatch struct {
	reads, hits atomic.Int64
	stop        chan struct{}
	done        sync.WaitGroup
}

func a1bStartWatch(path, text string) *a1bWatch {
	w := &a1bWatch{stop: make(chan struct{})}
	w.done.Add(1)
	go func() {
		defer w.done.Done()
		for {
			select {
			case <-w.stop:
				return
			default:
			}
			if data, err := os.ReadFile(path); err == nil {
				w.reads.Add(1)
				if strings.Contains(string(data), text) {
					w.hits.Add(1)
				}
			}
			time.Sleep(time.Millisecond)
		}
	}()
	return w
}

func (w *a1bWatch) end() (int64, int64) {
	close(w.stop)
	w.done.Wait()
	return w.reads.Load(), w.hits.Load()
}

// a1bProbe asks host for / over HTTP every interval until stopped and counts
// the answers: 200, refused connections, anything else.
type a1bProbe struct {
	ok, refused, other atomic.Int64
	stop               chan struct{}
	done               sync.WaitGroup
	firstOther         atomic.Value
}

func a1bStartProbe(host string, interval time.Duration) *a1bProbe {
	p := &a1bProbe{stop: make(chan struct{})}
	p.done.Add(1)
	go func() {
		defer p.done.Done()
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-p.stop:
				return
			case <-ticker.C:
			}
			code, _, _, err := a1aRequest("GET", "http", host, "/", nil, 2*time.Second)
			switch {
			case err == nil && code == 200:
				p.ok.Add(1)
			case err != nil && errors.Is(err, syscall.ECONNREFUSED):
				p.refused.Add(1)
			default:
				p.other.Add(1)
				p.firstOther.CompareAndSwap(nil, fmt.Sprintf("%d %v", code, err))
			}
		}
	}()
	return p
}

func (p *a1bProbe) end() string {
	close(p.stop)
	p.done.Wait()
	first, _ := p.firstOther.Load().(string)
	return fmt.Sprintf("%d answered 200, %d refused, %d other %s", p.ok.Load(), p.refused.Load(), p.other.Load(), first)
}

// a1bServed is the leaf certificate 127.0.0.1:443 offers for the name (""
// sends no name), and the HTTP status of / there.
func a1bServed(name string) (string, string, int, error) {
	conn, err := tls.DialWithDialer(&net.Dialer{Timeout: 5 * time.Second}, "tcp", "127.0.0.1:443",
		&tls.Config{InsecureSkipVerify: true, ServerName: name}) // lab: placeholder and test authority
	if err != nil {
		return "", "", 0, err
	}
	state := conn.ConnectionState()
	conn.Close()
	if len(state.PeerCertificates) == 0 {
		return "", "", 0, errors.New("no certificate")
	}
	leaf := state.PeerCertificates[0]
	sum := sha256.Sum256(leaf.Raw)
	host := name
	if host == "" {
		host = "127.0.0.1"
	}
	code, _, _, err := a1aGet("GET", "https", host, "/")
	return hex.EncodeToString(sum[:]), leaf.Subject.CommonName, code, err
}

func a1bPIDStamp() string {
	info, err := os.Stat("/run/apache2/apache2.pid")
	if err != nil {
		return "absent"
	}
	st, _ := info.Sys().(*syscall.Stat_t)
	if st == nil {
		return "unknown"
	}
	return fmt.Sprintf("inode %d mtime %s", st.Ino, info.ModTime().UTC().Format("15:04:05.000"))
}

func TestA1BApacheRealSystem(t *testing.T) {
	report := a1bGuard(t)
	defer report.Close()
	apacheGen, err := newAgentApacheGenerator()
	if err != nil {
		t.Fatal(err)
	}
	r := &a1aRun{t: t, report: report, failed: map[string]bool{}, evident: map[string][]string{},
		agent: &Agent{apacheGen: apacheGen, userManager: services.NewUserManager()}}
	osRelease, _ := os.ReadFile("/etc/os-release")
	version, _ := a1aCommand("apache2", "-v")
	sslVersion, _ := a1aCommand("openssl", "version")
	r.note("system", "%s | %s | %s", a1aFirstLine(string(osRelease), "PRETTY_NAME="), strings.ReplaceAll(strings.TrimSpace(version), "\n", " "), strings.TrimSpace(sslVersion))
	run := func(ctx context.Context, name string, args ...string) ([]byte, error) {
		return exec.CommandContext(ctx, name, args...).CombinedOutput()
	}

	// Apache by the Agent's own install step and readiness.
	install := a1aInstallApache(t, r.agent, "a1b-install")
	if install.Error != "" || !install.Installed {
		t.Fatalf("the Agent's install step: %+v", install)
	}
	changes, err := ensureApacheReadyAt(context.Background(), defaultApacheReadyEnv(), run)
	if err != nil {
		t.Fatalf("readiness: %v", err)
	}
	r.note("setup", "readiness changed %d things, among them: %s", len(changes), strings.Join(slices.DeleteFunc(slices.Clone(changes),
		func(c string) bool { return !strings.Contains(c, "placeholder") && !strings.Contains(c, "restarted") }), "; "))
	if installedWebServer() != webServerApache {
		t.Fatalf("installedWebServer = %q", installedWebServer())
	}

	o := r.makeSite(301, 401, "a1b-o.test", "static")
	x := r.makeSite(302, 402, "a1b-x.test", "static")
	y := r.makeSite(303, 403, "a1b-y.test", "static")
	for _, site := range []*a1aSite{o, x, y} {
		a1aWrite(t, filepath.Join(site.docroot, "index.html"), "SITE:"+site.domain, site.user+":"+site.user, 0o644)
		if _, err := r.apply(site); err != nil {
			t.Fatalf("apply %s: %v", site.domain, err)
		}
	}

	// 1. Each refusal: a refused write, never a stopped server; and what the
	// same pair does to this system's Apache when nothing guards it,
	// measured here (fix round 1, review B S3). Point 2 (fix round 1, review
	// A M2): y's own file is read every millisecond throughout; a refused
	// pair never appears in it.
	kinds := []string{"rsa1024", "self1024", "ca1024", "garbage", "p224", "sha1-leaf", "md5-leaf", "sha1-inter", "md5-inter",
		"sha1-unrelated", "mismatch", "noend", "badbase64", "badmiddle", "same-name-ecdsa-sha1", "akid-serial", "pss-sha1-inter",
		"oiw-sha1-inter", "brainpool", "secp256k1", "rsa-pss-key", "dsa2048",
		// Fix round 2: one allow list for every certificate (self-signed ones
		// too); Ed448 is a stated limit.
		"self-sha1", "akid-own", "ed448"}
	watch := a1bStartWatch(services.ApacheSiteVhostPath(y.domain), "SSLCertificateFile")
	for _, kind := range kinds {
		masterBefore, _ := apacheMasterPID()
		fileBefore := a1aSHA(t, services.ApacheSiteVhostPath(y.domain))
		cert, key := a1bPair(t, y.domain, kind)
		y.req.SSLType, y.req.SSLCert, y.req.SSLKey = "letsencrypt", cert, key
		file, err := r.apply(y)
		masterAfter, masterErr := apacheMasterPID()
		code, _, _, getErr := a1aGet("GET", "http", o.domain, "/")
		switch {
		case err == nil:
			r.fail("1", "%s: the write was not refused (unguarded here: %s)", kind, a1bUnguarded(t, cert, key))
		case file == nil || file.Reason != transport.SiteFileReasonKeyPairRefused || !strings.Contains(err.Error(), "Who acts: "):
			r.fail("1", "%s: refused, but not as the pair's refusal: %v", kind, a1aShort(err.Error()))
		case masterErr != nil || masterAfter != masterBefore || code != 200 || getErr != nil:
			r.fail("1", "%s: Apache was not left serving: master %d -> %d (%v), %s / %d %v", kind, masterBefore, masterAfter, masterErr, o.domain, code, getErr)
		case a1aSHA(t, services.ApacheSiteVhostPath(y.domain)) != fileBefore:
			r.fail("1", "%s: the site's file changed", kind)
		default:
			cause := err.Error()
			if i := strings.Index(cause, transport.SiteWebServerKeyPairRefused); i >= 0 {
				cause = cause[i:]
			}
			if i := strings.Index(cause, " Who acts:"); i > 0 {
				cause = cause[:i]
			}
			r.note("1", "%s: refused before any reload, master %d kept, %s answers 200: %s | the same pair unguarded on this system: %s",
				kind, masterAfter, o.domain, a1aShort(cause), a1bUnguarded(t, cert, key))
		}
	}
	reads, hits := watch.end()
	if reads == 0 || hits != 0 {
		r.fail("1", "point 2: y's file was read %d times during the refusals and named a certificate in %d of them", reads, hits)
	} else {
		r.note("1", "point 2: y's file was read %d times (every millisecond) during the %d refusals; it named a certificate in none", reads, len(kinds))
	}
	for i, kind := range []string{"good"} {
		cert, key := a1bPair(t, y.domain, kind)
		y.req.SSLType, y.req.SSLCert, y.req.SSLKey = "letsencrypt", cert, key
		// The same paths: a changed site file makes the write reload (a name
		// of its own per pair: a refused pair before it leaves the file as it
		// was).
		y.req.ServerNames = []string{y.domain, "www." + y.domain, fmt.Sprintf("p%d.%s", i, y.domain)}
		if _, err := r.apply(y); err != nil {
			r.fail("1", "%s: a pair Apache serves was refused: %v (unguarded here: %s)", kind, a1aShort(err.Error()), a1bUnguarded(t, cert, key))
			continue
		}
		served, want := a1bServedByOpenSSL(y.domain), a1bFirstCertSum(cert)
		if served == "" || served != want {
			r.fail("1", "%s: written but not served: %q, want %s", kind, served, want)
		} else {
			r.note("1", "%s: written and served over HTTPS (read with openssl s_client: %s...)", kind, served[:16])
		}
	}
	y.req.SSLType, y.req.SSLCert, y.req.SSLKey = "none", "", ""
	if _, err := r.apply(y); err != nil {
		t.Fatal(err)
	}

	// f. Fix round 2: the allow list's forms, written by the services test
	// into CELIKPANEL_A1B_FORMS with a manifest. Each allowed form is written
	// by the Agent and served, and served unguarded; each stated limit is
	// refused by the Agent before any reload, Apache's master kept and another
	// site answering, and what it does to this system's Apache unguarded is
	// measured. The key kinds Go cannot make are made here by OpenSSL (the
	// services test's are certificates with another key put in, for the
	// check's words only). y has no HTTPS between two forms, so an unguarded
	// reload never loads a refused pair through y's own file.
	if forms := os.Getenv("CELIKPANEL_A1B_FORMS"); forms == "" {
		r.fail("f", "no forms (CELIKPANEL_A1B_FORMS is not set)")
	} else if manifest, err := os.ReadFile(filepath.Join(forms, "forms.tsv")); err != nil {
		r.fail("f", "the manifest: %v", err)
	} else {
		byOpenSSL := map[string]string{"ed448": "ed448", "brainpool": "brainpool", "secp256k1": "secp256k1", "rsa-pss-key": "rsa-pss-key", "dsa": "dsa2048"}
		dir := filepath.Join(legacyCertbotConfigDir, "live", y.domain)
		for i, line := range strings.Split(strings.TrimSpace(string(manifest)), "\n") {
			fields := strings.Split(line, "\t")
			if len(fields) != 4 {
				r.fail("f", "manifest line %q", line)
				continue
			}
			name, want, certSource, keySource := fields[0], fields[1], fields[2], fields[3]
			if keySource == "" {
				r.note("f", "%s: the key in the certificate's file: loaded by libssl in the forms run only (a site's request names a key file)", name)
				continue
			}
			var cert, key string
			if kind, ok := byOpenSSL[name]; ok {
				cert, key = a1bPair(t, y.domain, kind)
			} else {
				if err := os.MkdirAll(dir, 0o700); err != nil {
					t.Fatal(err)
				}
				cert, key = filepath.Join(dir, "fullchain.pem"), filepath.Join(dir, "privkey.pem")
				for from, to := range map[string]string{certSource: cert, keySource: key} {
					data, err := os.ReadFile(from)
					if err != nil {
						t.Fatal(err)
					}
					a1aWrite(t, to, string(data), "", 0o600)
				}
			}
			unguarded := func() string {
				if strings.HasPrefix(name, "encrypted") {
					return "not measured (Apache would ask for the key's passphrase on its reload)"
				}
				return a1bUnguarded(t, cert, key)
			}
			masterBefore, _ := apacheMasterPID()
			fileBefore := a1aSHA(t, services.ApacheSiteVhostPath(y.domain))
			y.req.SSLType, y.req.SSLCert, y.req.SSLKey = "letsencrypt", cert, key
			y.req.ServerNames = []string{y.domain, "www." + y.domain, fmt.Sprintf("f%d.%s", i, y.domain)}
			file, err := r.apply(y)
			masterAfter, masterErr := apacheMasterPID()
			code, _, _, getErr := a1aGet("GET", "http", o.domain, "/")
			if want == "accept" {
				served, wantSum := a1bServedByOpenSSL(y.domain), a1bFirstCertSum(cert)
				switch {
				case err != nil:
					r.fail("f", "%s: an allowed form was refused: %s (unguarded here: %s)", name, a1aShort(err.Error()), unguarded())
				case served == "" || served != wantSum:
					r.fail("f", "%s: written but not served: %q, want %s", name, served, wantSum)
				default:
					outside := unguarded()
					if !strings.HasPrefix(outside, "SERVED") {
						r.fail("f", "%s: written and served by the Agent's write, but unguarded: %s", name, outside)
					} else {
						r.note("f", "%s: allowed: written by the Agent and served (%s...); unguarded: %s", name, served[:16], outside)
					}
				}
				y.req.SSLType, y.req.SSLCert, y.req.SSLKey = "none", "", ""
				if _, err := r.apply(y); err != nil {
					t.Fatal(err)
				}
				continue
			}
			switch {
			case err == nil:
				r.fail("f", "%s: a stated limit was not refused (unguarded here: %s)", name, unguarded())
				y.req.SSLType, y.req.SSLCert, y.req.SSLKey = "none", "", ""
				if _, err := r.apply(y); err != nil {
					t.Fatal(err)
				}
			case file == nil || file.Reason != transport.SiteFileReasonKeyPairRefused || !strings.Contains(err.Error(), "Who acts: "):
				r.fail("f", "%s: refused, but not as the pair's refusal: %v", name, a1aShort(err.Error()))
			case masterErr != nil || masterAfter != masterBefore || code != 200 || getErr != nil:
				r.fail("f", "%s: Apache was not left serving: master %d -> %d (%v), %s / %d %v", name, masterBefore, masterAfter, masterErr, o.domain, code, getErr)
			case a1aSHA(t, services.ApacheSiteVhostPath(y.domain)) != fileBefore:
				r.fail("f", "%s: the site's file changed", name)
			default:
				cause := err.Error()
				if i := strings.Index(cause, " are refused ("); i >= 0 {
					cause = cause[i+len(" are refused ("):]
				}
				if i := strings.Index(cause, "): CelikPanel accepts"); i > 0 {
					cause = cause[:i]
				}
				r.note("f", "%s: stated limit: refused before any reload, master %d kept, %s answers 200: %s | unguarded on this system: %s",
					name, masterAfter, o.domain, a1aShort(cause), unguarded())
			}
			// A refusal wrote nothing, so y's file still serves no certificate;
			// its request must stop naming the refused files, or every later
			// write of y is refused for them.
			y.req.SSLType, y.req.SSLCert, y.req.SSLKey = "none", "", ""
		}
		y.req.ServerNames = []string{y.domain, "www." + y.domain}
		if _, err := r.apply(y); err != nil {
			t.Fatalf("y after the forms: %v", err)
		}
	}

	// b. Another site's pair broken outside CelikPanel: a batch that does not
	// write it is refused before any file changes, Apache serving throughout.
	cert, key := a1bPair(t, x.domain, "good")
	x.req.SSLType, x.req.SSLCert, x.req.SSLKey = "letsencrypt", cert, key
	if _, err := r.apply(x); err != nil {
		t.Fatalf("x with a good pair: %v", err)
	}
	_, mismatchKey := a1bPair(t, "a1b-elsewhere.test", "good")
	keyData, _ := os.ReadFile(mismatchKey)
	a1aWrite(t, key, string(keyData), "", 0o600)
	digest := a1aApacheTreeDigest()
	masterBefore, _ := apacheMasterPID()
	probe := a1bStartProbe(o.domain, 50*time.Millisecond)
	time.Sleep(500 * time.Millisecond)
	y.req.ServerNames = []string{y.domain, "www." + y.domain, "w2." + y.domain} // a change of y's file
	file, err := r.apply(y)
	time.Sleep(500 * time.Millisecond)
	probed := probe.end()
	masterAfter, _ := apacheMasterPID()
	// Fix round 1 (review B, R1): the one who saved is told nothing about
	// the other site; its name, file and cause are the administrator's.
	if err == nil || file == nil || file.Outcome != transport.SiteFileOutcomeRefused || strings.Contains(err.Error(), x.domain) ||
		strings.Contains(err.Error(), "/etc/") || !strings.Contains(err.Error(), "another site's certificate must be corrected first") ||
		!strings.Contains(err.Error(), "this change was refused before any file changed") || !strings.Contains(file.AdministratorDetail, "("+x.domain+")") ||
		!strings.Contains(file.AdministratorDetail, x.domain+".conf") {
		r.fail("b", "y's change with x's pair broken: %+v %v", file, err)
	} else if a1aApacheTreeDigest() != digest || masterAfter != masterBefore || !strings.Contains(probed, " 0 refused, 0 other") {
		r.fail("b", "no file may change and Apache must serve throughout: digest same %v, master %d -> %d, probes %s", a1aApacheTreeDigest() == digest, masterBefore, masterAfter, probed)
	} else {
		r.note("b", "y's change refused before any change; to the one who saved: %q; to the administrator: %s; /etc/apache2 digest unchanged, master %d kept; 50 ms probes of %s: %s",
			err.Error(), a1aShort(file.AdministratorDetail), masterAfter, o.domain, probed)
	}
	x.req.SSLType, x.req.SSLCert, x.req.SSLKey = "none", "", ""
	if _, err := r.apply(x); err != nil {
		r.fail("b", "turning the broken site's HTTPS off was refused: %v", err)
	} else if _, err := r.apply(y); err != nil {
		r.fail("b", "y's change after the fix: %v", err)
	} else {
		r.note("b", "the broken site's own change (HTTPS off) was written, then y's change went through")
	}

	// u. An unknown name on 443 with an HTTPS site present: the placeholder
	// and 403, never another site's certificate or content.
	cert, key = a1bPair(t, x.domain, "good")
	x.req.SSLType, x.req.SSLCert, x.req.SSLKey = "letsencrypt", cert, key
	if _, err := r.apply(x); err != nil {
		t.Fatal(err)
	}
	xSum, _, _, _ := a1bServed(x.domain)
	for _, name := range []string{"unknown.test", ""} {
		sum, cn, code, err := a1bServed(name)
		host := name
		if host == "" {
			host = "127.0.0.1"
		}
		_, _, body, _ := a1aGet("GET", "https", host, "/")
		if err != nil || cn != "celikpanel-default.invalid" || sum == xSum || code != 403 || strings.Contains(body, "SITE:") {
			r.fail("u", "name %q on 443: %s %s %d %v", name, cn, sum, code, err)
		} else {
			r.note("u", "name %q on 443: certificate %q (not %s's), status 403, no site's content", name, cn, x.domain)
		}
	}

	// g. The generation proof under load: every reload proved by its new
	// generation while 16 clients ask without pause.
	var load sync.WaitGroup
	var loadOK, loadBad atomic.Int64
	stopLoad := make(chan struct{})
	for i := 0; i < 16; i++ {
		load.Add(1)
		go func() {
			defer load.Done()
			for {
				select {
				case <-stopLoad:
					return
				default:
				}
				if code, _, _, err := a1aRequest("GET", "http", o.domain, "/", nil, 5*time.Second); err == nil && code == 200 {
					loadOK.Add(1)
				} else {
					loadBad.Add(1)
				}
			}
		}()
	}
	var proved []string
	for i := 0; i < 12; i++ {
		stamp := a1bPIDStamp()
		if i%2 == 0 {
			y.req.ServerNames = []string{y.domain, "www." + y.domain}
		} else {
			y.req.ServerNames = []string{y.domain}
		}
		started := time.Now()
		file, err := r.apply(y)
		if err != nil || file == nil || !file.Reloaded {
			r.fail("g", "change %d under load: %+v %v", i, file, err)
			continue
		}
		after := a1bPIDStamp()
		if after == stamp {
			r.fail("g", "change %d: the pid file was not written again (%s)", i, after)
		}
		proved = append(proved, time.Since(started).Round(time.Millisecond).String())
	}
	close(stopLoad)
	load.Wait()
	r.note("g", "%d of 12 changes reloaded and proved under load (apply took %s); load: %d answered 200, %d not", len(proved), strings.Join(proved, " "), loadOK.Load(), loadBad.Load())

	// g, its control (fix round 1, review B S3): the pid file written again
	// (a new inode, the same text) with no reload; the workers that run are
	// all of the generation before. The proof must refuse: it would pass if
	// it accepted any worker.
	{
		oldWait := apacheAfterReloadWait
		apacheAfterReloadWait = 3 * time.Second
		time.Sleep(2 * time.Second)
		prove := apacheReloadProof()
		pid, readErr := os.ReadFile(apacheMasterPIDFile)
		tmp := apacheMasterPIDFile + ".a1b"
		if readErr != nil || os.WriteFile(tmp, pid, 0o644) != nil || os.Rename(tmp, apacheMasterPIDFile) != nil {
			r.fail("g", "control: the pid file could not be written again: %v", readErr)
		} else if err := prove(); err == nil {
			r.fail("g", "control: the proof accepted a pid file written again with no new generation (it accepts any worker)")
		} else {
			r.note("g", "control: the pid file written again with no reload: the proof refused within %s: %s", apacheAfterReloadWait, a1aShort(err.Error()))
		}
		apacheAfterReloadWait = oldWait
	}

	// p. Repairs, with 50 ms probes.
	repair := func(name string, env apacheReadyEnv, remove string) {
		if !filepath.IsAbs(remove) {
			remove = filepath.Join("/etc/apache2", remove)
		}
		if err := os.Remove(remove); err != nil {
			t.Fatal(err)
		}
		masterBefore, _ := apacheMasterPID()
		probe := a1bStartProbe(o.domain, 50*time.Millisecond)
		time.Sleep(500 * time.Millisecond)
		started := time.Now()
		changes, err := ensureApacheReadyAt(context.Background(), env, run)
		elapsed := time.Since(started).Round(time.Millisecond)
		time.Sleep(time.Second)
		probed := probe.end()
		masterAfter, _ := apacheMasterPID()
		inView := apacheLinkViewInForce(hostingpath.SitesRoot()) == nil
		active, _ := a1aCommand("systemctl", "is-active", "apache2")
		text := "none"
		if err != nil {
			text = a1aShort(err.Error())
		}
		r.note("p", "%s: %s removed; readiness in %s: changes %v, error %s; master %d -> %d, active %s, in its view %v; probes: %s",
			name, remove, elapsed, changes, text, masterBefore, masterAfter, strings.TrimSpace(active), inView, probed)
		if strings.TrimSpace(active) != "active" || !inView {
			r.fail("p", "%s: Apache is not running in its view afterwards", name)
		}
		switch name {
		case "links only":
			if err != nil || !slices.Contains(changes, "Apache reloaded (only enabled links changed), and shown running its new configuration in its protected view") ||
				masterAfter != masterBefore || !strings.Contains(probed, " 0 refused, 0 other") {
				r.fail("p", "links only: not a reload without a refused request")
			}
		case "a written file":
			if err != nil || !slices.Contains(changes, "Apache restarted, and shown running in its protected view") {
				r.fail("p", "a written file: not a restart")
			}
		default:
			if err == nil || !strings.Contains(err.Error(), "Apache was started again in the state it was in before this step and is shown running in its protected view") {
				r.fail("p", "%s: the failed repair did not end with Apache running in the state put back", name)
			}
			if _, statErr := os.Lstat(remove); statErr == nil {
				r.fail("p", "%s: the repair's change was not put back", name)
			}
		}
	}
	repair("links only", defaultApacheReadyEnv(), "mods-enabled/headers.load")
	repair("a written file", defaultApacheReadyEnv(), "conf-available/"+apacheLinkViewConfName)
	failingReload := defaultApacheReadyEnv()
	realReload := failingReload.reloadProof
	failingReload.reloadProof = func() func() error {
		prove := realReload()
		return func() error {
			if err := prove(); err != nil {
				return err
			}
			return errors.New("lab: the reload's proof is made to fail once")
		}
	}
	// The failed repairs remove something whose absence leaves a
	// configuration Apache starts with (the view configuration's link; the
	// view's probe link), so the state put back is one Apache can run.
	repair("a failed links-only repair (its proof made to fail)", failingReload, "conf-enabled/"+apacheLinkViewConfName)
	failingRestart := defaultApacheReadyEnv()
	realProof, proofs := failingRestart.proof, 0
	failingRestart.proof = func(ctx context.Context) error {
		proofs++
		if proofs == 1 {
			return errors.New("lab: the restart's proof is made to fail once")
		}
		return realProof(ctx)
	}
	repair("a failed restart repair (its first proof made to fail)", failingRestart, filepath.Join(hostingpath.SitesRoot(), apacheLinkViewProbeName))
	if changes, err := ensureApacheReadyAt(context.Background(), defaultApacheReadyEnv(), run); err != nil {
		r.fail("p", "the repair after the failed ones: %v", err)
	} else {
		r.note("p", "the repair after the failed ones: %v", changes)
	}

	// c. A website certificate from the local Pebble authority on Apache: a
	// site and a name without a site (mail.<domain>, validated only).
	server := sitecertEnv(t, "A1B_ACME_SERVER")
	kid, hmac := os.Getenv("A1B_EAB_KID"), os.Getenv("A1B_EAB_HMAC")
	site := r.makeSite(304, sitecertDomainID, sitecertDomain, "static")
	a1aWrite(t, filepath.Join(site.docroot, "index.html"), "SITE:"+site.domain, site.user+":"+site.user, 0o644)
	site.req.SubscriptionID = sitecertSubscription
	site.req.ACMEChallengeNames = []string{"mail." + sitecertDomain}
	if _, err := r.apply(site); err != nil {
		t.Fatalf("site.test on Apache: %v", err)
	}
	var issued IssueLetsEncryptResponse
	if err := r.agent.IssueLetsEncryptCertificate(IssueLetsEncryptRequest{
		Domain: sitecertDomain, Aliases: []string{"www." + sitecertDomain, "mail." + sitecertDomain}, Email: "admin@site.test",
		SubscriptionID: sitecertSubscription, DomainID: sitecertDomainID, AutoRenew: true,
		ACMEServer: server, EABKeyID: kid, EABHMACKey: hmac,
	}, &issued); err != nil || !issued.Success {
		r.fail("c", "issue: %v %s (%s %s)", err, a1aShort(issued.Error), issued.Failure, issued.FailureDetail)
	} else {
		hook, _ := os.ReadFile(nativeSiteHookPath)
		r.note("c", "issued lineage %s until %s; renewal warning %q; hook %s, Apache's text %v", issued.LineageName,
			issued.ExpiresAt.UTC().Format(time.RFC3339), issued.RenewalWarning, nativeSiteHookState(), string(hook) == nativeSiteDeployHookApache)
		if nativeSiteHookState() != "installed" || string(hook) != nativeSiteDeployHookApache {
			r.fail("c", "the hook is not Apache's")
		}
		site.req.SSLType, site.req.SSLCert, site.req.SSLKey = "letsencrypt", issued.CertPath, issued.KeyPath
		if _, err := r.apply(site); err != nil {
			r.fail("c", "site.test with its certificate: %v", err)
		}
		served, cn, code, err := a1bServed(sitecertDomain)
		live, _ := os.ReadFile(issued.CertPath)
		block, _ := pem.Decode(live)
		want := sha256.Sum256(block.Bytes)
		if err != nil || served != hex.EncodeToString(want[:]) || code != 200 {
			r.fail("c", "Apache does not serve the live certificate: %s %s %d %v", served, cn, code, err)
		} else {
			r.note("c", "Apache serves the live certificate %s… for %s (200)", served[:16], cn)
		}
		for name, value := range map[string]string{"lineage": issued.LineageName, "served": served} {
			if err := os.WriteFile("/root/a1b."+name, []byte(value+"\n"), 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}

	// The panel certificate's challenge on Apache: its own port-80 site, the
	// panel's challenge root, certbot's webroot against Pebble.
	args, err := r.agent.panelCertificateChallengeArgs(context.Background(), "panel.test")
	if err != nil {
		r.fail("panel", "challenge args: %v", err)
	} else {
		// The account registered with EAB by the site's issuance is reused:
		// no EAB key on certbot's command line (certbot logs it).
		certbotArgs := append([]string{"certonly", "--non-interactive", "--agree-tos", "--email", "admin@site.test", "--server", server,
			"--cert-name", "a1b-panel-lab", "-d", "panel.test"}, args...)
		out, err := exec.Command("certbot", certbotArgs...).CombinedOutput()
		code, _, _, getErr := a1aGet("GET", "http", "panel.test", "/")
		if err != nil {
			r.fail("panel", "certbot %v: %v %s", args, err, a1aShort(string(out)))
		} else if code != 404 || getErr != nil {
			r.fail("panel", "the panel's challenge site answers %d %v for /", code, getErr)
		} else {
			r.note("panel", "certbot %s against Pebble: issued; the panel name's Apache site %s answers 404 outside the challenge path",
				strings.Join(args, " "), services.ApacheSiteVhostPath(panelACMEVhostName("panel.test")))
		}
	}

	// h. Fix round 2, point 7 (review A, N1): an answer of "" never rewrites
	// the hook. CelikPanel's readiness text is changed by hand, so
	// installedWebServer answers ""; the issuance's hook step leaves Apache's
	// hook byte for byte, and the panel certificate takes main's path; the
	// text is put back.
	{
		conf := filepath.Join("/etc/apache2/conf-available", apacheReadyConfName)
		before, confErr := os.ReadFile(conf)
		hookBefore, hookErr := os.ReadFile(nativeSiteHookPath)
		if confErr != nil || hookErr != nil || string(hookBefore) != nativeSiteDeployHookApache {
			r.fail("h", "no readiness text or no Apache hook to begin with: %v %v %v", confErr, hookErr, string(hookBefore) == nativeSiteDeployHookApache)
		} else {
			a1aWrite(t, conf, string(before)+"# a line of the owner's\n", "", 0o644)
			server := installedWebServer()
			state, ensureErr := ensureNativeSiteDeployHook()
			hookAfter, _ := os.ReadFile(nativeSiteHookPath)
			args, argsErr := r.agent.panelCertificateChallengeArgs(context.Background(), "panel.test")
			a1aWrite(t, conf, string(before), "", 0o644)
			back := installedWebServer()
			if server != "" || ensureErr != nil || state != "changed" || string(hookAfter) != nativeSiteDeployHookApache || back != webServerApache {
				r.fail("h", "installedWebServer %q, the hook step %q %v, Apache's hook kept %v, after the text was put back %q", server, state, ensureErr,
					string(hookAfter) == nativeSiteDeployHookApache, back)
			} else {
				r.note("h", "readiness text changed by hand: installedWebServer %q; the hook step answered %q and left Apache's hook byte for byte; "+
					"the panel certificate's challenge %v %v (main's path); the text put back: installedWebServer %q", server, state, args, argsErr, back)
			}
		}
	}

	for _, check := range []string{"setup", "1", "f", "b", "u", "g", "p", "c", "panel", "h"} {
		state := "PASS"
		if r.failed[check] {
			state = "FAIL"
		}
		fmt.Fprintf(report, "RESULT %s %s\n", check, state)
	}
}

// TestA1BRenewalState runs after certbot renewed the lineage and the hook ran
// with no CelikPanel program on the system: the Agent's renewal state reads
// Apache's record, and Apache serves the renewed certificate.
func TestA1BRenewalState(t *testing.T) {
	report := a1bGuard(t)
	defer report.Close()
	raw, err := os.ReadFile("/root/a1b.lineage")
	if err != nil {
		t.Fatal(err)
	}
	lineage := strings.TrimSpace(string(raw))
	var resp transport.SiteCertificateRenewalStateResponse
	if err := (&Agent{}).SiteCertificateRenewalStateV1(&transport.SiteCertificateRenewalStateRequest{
		Domain: sitecertDomain, DomainID: sitecertDomainID, SubscriptionID: sitecertSubscription, LineageName: lineage,
		ACMEServer: os.Getenv("A1B_ACME_SERVER"),
	}, &resp); err != nil {
		t.Fatal(err)
	}
	state := "PASS"
	served, _, _, servedErr := a1bServed(sitecertDomain)
	if resp.State != transport.SiteRenewalScheduled || resp.Hook != "installed" || resp.LastDeploy == nil ||
		resp.LastDeploy.WebServer != webServerApache || resp.LastDeploy.Web != "reloaded" || servedErr != nil || served != resp.LeafSHA256 {
		state = "FAIL"
	}
	fmt.Fprintf(report, "state: %s (%s), hook %s, last deploy %+v, live %s, served %s %v\n", resp.State, resp.Detail, resp.Hook, resp.LastDeploy,
		resp.LeafSHA256, served, servedErr)
	fmt.Fprintf(report, "RESULT state %s\n", state)
}

// TestA1BOwnersApacheIsNotTheInstalledWebServer (fix round 1, review A M1
// and review B M3): an Apache CelikPanel did not install and make ready is
// not "the installed web server": the owner's own Apache with no Nginx
// (A1B_OWNER_PHASE=owner), and apache2-bin left behind after the owner
// removed apache2 (A1B_OWNER_PHASE=leftover). The panel certificate's path
// answers as on main (certbot's own server, no web server's files), and
// Apache's folder, unit and process are as they were. Run by the lab driver
// before the Agent's own install of Apache.
func TestA1BOwnersApacheIsNotTheInstalledWebServer(t *testing.T) {
	report := a1bGuard(t)
	defer report.Close()
	phase := os.Getenv("A1B_OWNER_PHASE")
	check := "owner-" + phase
	failed := false
	note := func(format string, args ...any) {
		fmt.Fprintf(report, "[%s] %s\n", check, fmt.Sprintf(format, args...))
	}
	status, _ := a1aCommand("dpkg-query", "-W", "-f", "${db:Status-Abbrev} ${Package} ${Version}\\n", "apache2", "apache2-bin")
	_, lookErr := exec.LookPath("apache2")
	_, nginxErr := exec.LookPath("nginx")
	state := func() string {
		active, _ := a1aCommand("systemctl", "is-active", "apache2")
		enabled, _ := a1aCommand("systemctl", "is-enabled", "apache2")
		master, err := apacheMasterPID()
		return fmt.Sprintf("digest %s, active %s, enabled %s, master %d %v", a1aApacheTreeDigest()[:16], strings.TrimSpace(active), strings.TrimSpace(enabled), master, err != nil)
	}
	before := state()
	note("dpkg: %s; apache2 on PATH: %v; nginx on PATH: %v; before: %s", strings.ReplaceAll(strings.TrimSpace(status), "\n", " | "), lookErr == nil, nginxErr == nil, before)
	server := installedWebServer()
	own := celikPanelApacheHere()
	args, argsErr := (&Agent{}).panelCertificateChallengeArgs(context.Background(), "panel.test")
	after := state()
	note("installedWebServer %q, CelikPanel's own Apache %v; the panel certificate's challenge %v %v; after: %s", server, own, args, argsErr, after)
	if server != "" || own || argsErr != nil || !slices.Equal(args, []string{"--standalone"}) {
		failed = true
		note("FAIL: the owner's Apache was taken as the installed web server")
	}
	if after != before {
		failed = true
		note("FAIL: Apache's folder, unit or process changed")
	}
	result := "PASS"
	if failed {
		result = "FAIL"
	}
	fmt.Fprintf(report, "RESULT %s %s\n", check, result)
}
