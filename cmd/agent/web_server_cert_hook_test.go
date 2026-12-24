package main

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
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

// Slice A1b (review 3B, RB4): the renewal deploy hook per web server.

// The Nginx text is byte for byte the one every Nginx server has had (its
// SHA-256 computed from the text before A1b); Apache's is pinned too, so a
// change of either is a deliberate version transition.
func TestNativeSiteDeployHookTextsArePinnedPerWebServer(t *testing.T) {
	sum := func(text string) string {
		digest := sha256.Sum256([]byte(text))
		return hex.EncodeToString(digest[:])
	}
	if got := sum(nativeSiteDeployHook); got != "10abe11f9f030d6d2922d975f51a61038816cbd6f812fb04e9e13c9d78ac2377" || len(nativeSiteDeployHook) != 2703 {
		t.Fatalf("the Nginx hook text changed: %s (%d bytes)", got, len(nativeSiteDeployHook))
	}
	if got := sum(nativeSiteDeployHookApache); got != apacheDeployHookSHA256 {
		t.Fatalf("the Apache hook's SHA-256 is %s, pinned %s: a changed text is a version transition (web_server_cert_hook.go)", got, apacheDeployHookSHA256)
	}
	if nativeSiteDeployHookFor(webServerApache) != nativeSiteDeployHookApache || nativeSiteDeployHookFor(webServerNginx) != nativeSiteDeployHook ||
		nativeSiteDeployHookFor("") != nativeSiteDeployHook {
		t.Fatal("the hook per web server")
	}
	if !strings.HasPrefix(nativeSiteDeployHookApache, nativeSiteHookVersionLineApache+"\n") {
		t.Fatal("Apache's first line")
	}
	// The lineage filter, the unit reload and the mail and Dovecot parts are
	// the same lines in both texts.
	section := func(text, from, to string) string {
		start := strings.Index(text, from)
		end := strings.Index(text, to)
		if start < 0 || end <= start {
			t.Fatalf("no section %q..%q", from, to)
		}
		return text[start:end]
	}
	for _, part := range [][2]string{
		{"set -u\n", "reload_unit() {"},
		{"reload_unit() {", "\n}\n"},
		{"mail=not_used\n", "dir=" + transport.NativeSiteDeployStatusDir + "\n"},
	} {
		if a, n := section(nativeSiteDeployHookApache, part[0], part[1]), section(nativeSiteDeployHook, part[0], part[1]); a != n {
			t.Fatalf("the section from %q differs:\napache:\n%s\nnginx:\n%s", part[0], a, n)
		}
	}
	for _, forbidden := range []string{"celikpanel-agent", "/usr/local/bin/celikpanel", "celikpanel-panel", "curl", "wget"} {
		if strings.Contains(nativeSiteDeployHookApache, forbidden) {
			t.Fatalf("the hook must need no CelikPanel program or network: %q", forbidden)
		}
	}
}

// Fix round 2 (point 9): the allow list in the pair check; fix round 1
// (review A, S1): the stopped outcome. No release published the earlier
// texts (b5fb249a..., 747d5348...), so there is no transition from them.
const apacheDeployHookSHA256 = "75583b7f4ff4dac34091c71e553924e76845b7a96b28d2229d1912293a0b304a"

// apacheHookForTest is Apache's hook with its fixed paths moved into root.
func apacheHookForTest(t *testing.T, root string, wait string) string {
	t.Helper()
	body := nativeSiteDeployHookApache
	for _, pair := range [][2]string{
		{`live="/etc/letsencrypt/live/$name/"`, `live="` + root + `/live/$name/"`},
		{"pidfile=/run/apache2/apache2.pid\n", "pidfile=" + root + "/apache2.pid\n"},
		{"dir=" + transport.NativeSiteDeployStatusDir + "\n", "dir=" + root + "/status\n"},
		{"sni=" + postfixSNIPath + "\n", "sni=" + root + "/celikpanel_sni\n"},
		{"conf=" + dovecotTLSConf + "\n", "conf=" + root + "/98-celikpanel-tls.conf\n"},
		{`while [ "$i" -lt 15 ]; do`, `while [ "$i" -lt ` + wait + ` ]; do`},
	} {
		if !strings.Contains(body, pair[0]) {
			t.Fatalf("the hook does not have %q", pair[0])
		}
		body = strings.Replace(body, pair[0], pair[1], 1)
	}
	return body
}

// hookTestPair writes a lineage's fullchain.pem and privkey.pem.
func hookTestPair(t *testing.T, dir, kind string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	newKey := func(kind string) crypto.Signer {
		var key crypto.Signer
		var err error
		if kind == "rsa1024" {
			key, err = rsa.GenerateKey(rand.Reader, 1024)
		} else if kind == "rsa2048" {
			key, err = rsa.GenerateKey(rand.Reader, 2048)
		} else {
			key, err = ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		}
		if err != nil {
			t.Fatal(err)
		}
		return key
	}
	cert := func(name string, key crypto.Signer, issuer *x509.Certificate, issuerKey crypto.Signer, ca bool) ([]byte, *x509.Certificate) {
		template := &x509.Certificate{SerialNumber: big.NewInt(time.Now().UnixNano()), Subject: pkix.Name{CommonName: name},
			NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(24 * time.Hour), BasicConstraintsValid: true, IsCA: ca}
		if issuer == nil {
			issuer, issuerKey = template, key
		}
		der, err := x509.CreateCertificate(rand.Reader, template, issuer, key.Public(), issuerKey)
		if err != nil {
			t.Fatal(err)
		}
		parsed, _ := x509.ParseCertificate(der)
		return der, parsed
	}
	block := func(kind string, der []byte) []byte { return pem.EncodeToMemory(&pem.Block{Type: kind, Bytes: der}) }
	keyPEM := func(key crypto.Signer) []byte {
		der, err := x509.MarshalPKCS8PrivateKey(key)
		if err != nil {
			t.Fatal(err)
		}
		return block("PRIVATE KEY", der)
	}
	var chain, privkey []byte
	switch kind {
	case "good", "mismatch":
		key := newKey("p256")
		der, _ := cert("site.example", key, nil, nil, false)
		chain, privkey = block("CERTIFICATE", der), keyPEM(key)
		if kind == "mismatch" {
			privkey = keyPEM(newKey("p256"))
		}
	case "rsa1024":
		key := newKey("rsa1024")
		der, _ := cert("site.example", key, nil, nil, false)
		chain, privkey = block("CERTIFICATE", der), keyPEM(key)
	case "sha1":
		caKey := newKey("rsa2048")
		caDER, ca := cert("issuer.example", caKey, nil, nil, true)
		key := newKey("p256")
		der, _ := cert("site.example", key, ca, caKey, false)
		chain, privkey = append(block("CERTIFICATE", resignSHA1(t, der, caKey.(*rsa.PrivateKey))), block("CERTIFICATE", caDER)...), keyPEM(key)
	// Fix round 2 (point 9): the forms of the Agent's allow list, and some
	// outside it, as the hook reads them.
	case "p384", "ed25519", "pss-sha256", "rsa-pkcs1", "ec-params":
		caKey := newKey("rsa2048")
		caDER, ca := cert("issuer.example", caKey, nil, nil, true)
		var key crypto.Signer
		switch kind {
		case "p384":
			key, _ = ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
		case "ed25519":
			_, key, _ = ed25519.GenerateKey(rand.Reader)
		case "rsa-pkcs1":
			key = newKey("rsa2048")
		default:
			key = newKey("p256")
		}
		template := &x509.Certificate{SerialNumber: big.NewInt(time.Now().UnixNano()), Subject: pkix.Name{CommonName: "site.example"},
			NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(24 * time.Hour)}
		if kind == "pss-sha256" {
			template.SignatureAlgorithm = x509.SHA256WithRSAPSS
		}
		der, err := x509.CreateCertificate(rand.Reader, template, ca, key.Public(), caKey)
		if err != nil {
			t.Fatal(err)
		}
		chain, privkey = append(block("CERTIFICATE", der), block("CERTIFICATE", caDER)...), keyPEM(key)
		switch kind {
		case "rsa-pkcs1":
			privkey = block("RSA PRIVATE KEY", x509.MarshalPKCS1PrivateKey(key.(*rsa.PrivateKey)))
		case "ec-params":
			params, _ := asn1.Marshal(asn1.ObjectIdentifier{1, 2, 840, 10045, 3, 1, 7})
			sec1, _ := x509.MarshalECPrivateKey(key.(*ecdsa.PrivateKey))
			privkey = append(block("EC PARAMETERS", params), block("EC PRIVATE KEY", sec1)...)
		}
	case "x509-block", "header", "two-keys":
		key := newKey("p256")
		der, _ := cert("site.example", key, nil, nil, false)
		chain, privkey = block("CERTIFICATE", der), keyPEM(key)
		switch kind {
		case "x509-block":
			chain = block("X509 CERTIFICATE", der)
		case "header":
			chain = pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Headers: map[string]string{"Comment": "mine"}, Bytes: der})
		default:
			privkey = append(privkey, keyPEM(newKey("p256"))...)
		}
	case "brainpool", "secp256k1", "dsa":
		run := func(args ...string) {
			if out, err := exec.Command("openssl", args...).CombinedOutput(); err != nil {
				t.Skipf("openssl %s: %v %s", args[0], err, out)
			}
		}
		keyPath, certPath := filepath.Join(dir, "privkey.pem"), filepath.Join(dir, "fullchain.pem")
		if kind == "dsa" {
			params := filepath.Join(dir, "dsa.params")
			run("genpkey", "-genparam", "-algorithm", "DSA", "-pkeyopt", "dsa_paramgen_bits:2048", "-out", params)
			run("genpkey", "-paramfile", params, "-out", keyPath)
			if err := os.Remove(params); err != nil {
				t.Fatal(err)
			}
		} else {
			curve := map[string]string{"brainpool": "brainpoolP256r1", "secp256k1": "secp256k1"}[kind]
			run("genpkey", "-algorithm", "EC", "-pkeyopt", "ec_paramgen_curve:"+curve, "-out", keyPath)
		}
		run("req", "-x509", "-new", "-key", keyPath, "-subj", "/CN=site.example", "-days", "2", "-sha256", "-out", certPath)
		return
	default:
		t.Fatalf("kind %s", kind)
	}
	if err := os.WriteFile(filepath.Join(dir, "fullchain.pem"), chain, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "privkey.pem"), privkey, 0o600); err != nil {
		t.Fatal(err)
	}
}

// resignSHA1 signs a certificate's body again with SHA-1 (Go makes no such
// signature itself).
func resignSHA1(t *testing.T, der []byte, key *rsa.PrivateKey) []byte {
	return resignWeakDigest(t, der, key, "sha1")
}

// resignWeakDigest signs a certificate's body again with SHA-1 or MD5.
func resignWeakDigest(t *testing.T, der []byte, key *rsa.PrivateKey, digest string) []byte {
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
	oid, hash := asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 1, 5}, crypto.SHA1
	if digest == "md5" {
		oid, hash = asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 1, 4}, crypto.MD5
	}
	alg, _ := asn1.Marshal(pkix.AlgorithmIdentifier{Algorithm: oid, Parameters: asn1.NullRawValue})
	fields[2] = asn1.RawValue{FullBytes: alg}
	tbs, _ := asn1.Marshal(fields)
	var sum []byte
	if hash == crypto.MD5 {
		value := md5.Sum(tbs) // #nosec G401 -- a weak signature made on purpose
		sum = value[:]
	} else {
		value := sha1.Sum(tbs) // #nosec G401 -- a weak signature made on purpose
		sum = value[:]
	}
	signature, err := rsa.SignPKCS1v15(rand.Reader, key, hash, sum)
	if err != nil {
		t.Fatal(err)
	}
	out, _ := asn1.Marshal(struct {
		TBS asn1.RawValue
		Alg asn1.RawValue
		Sig asn1.BitString
	}{asn1.RawValue{FullBytes: tbs}, asn1.RawValue{FullBytes: alg}, asn1.BitString{Bytes: signature, BitLength: len(signature) * 8}})
	return out
}

// The Apache hook is run by sh as certbot runs it, with the system's openssl
// and stand-ins for apache2ctl and systemctl on a PATH of only the tools it
// uses; its fixed paths are moved into the test.
func TestApacheDeployHookChecksThePairThenReloadsAndRecords(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX sh")
	}
	openssl, err := exec.LookPath("openssl")
	if err != nil {
		t.Skip("no openssl on this machine")
	}
	cases := []struct {
		name, pair         string
		openssl, apachectl bool
		configTest, active string
		reloadWrites       bool
		reloadStops        bool
		want               string
		failed, reloaded   bool
	}{
		{name: "reloaded", pair: "good", openssl: true, apachectl: true, configTest: "0", active: "0", reloadWrites: true, want: "reloaded", reloaded: true},
		{name: "a key of another certificate", pair: "mismatch", openssl: true, apachectl: true, configTest: "0", active: "0", want: "key_pair_refused", failed: true},
		{name: "a 1024-bit key", pair: "rsa1024", openssl: true, apachectl: true, configTest: "0", active: "0", want: "key_pair_refused", failed: true},
		{name: "signed with SHA-1", pair: "sha1", openssl: true, apachectl: true, configTest: "0", active: "0", want: "key_pair_refused", failed: true},
		{name: "allowed: P-384", pair: "p384", openssl: true, apachectl: true, configTest: "0", active: "0", reloadWrites: true, want: "reloaded", reloaded: true},
		{name: "allowed: Ed25519", pair: "ed25519", openssl: true, apachectl: true, configTest: "0", active: "0", reloadWrites: true, want: "reloaded", reloaded: true},
		{name: "allowed: RSA-PSS with SHA-256", pair: "pss-sha256", openssl: true, apachectl: true, configTest: "0", active: "0", reloadWrites: true, want: "reloaded", reloaded: true},
		{name: "allowed: an RSA PRIVATE KEY block", pair: "rsa-pkcs1", openssl: true, apachectl: true, configTest: "0", active: "0", reloadWrites: true, want: "reloaded", reloaded: true},
		{name: "allowed: EC PARAMETERS before the key", pair: "ec-params", openssl: true, apachectl: true, configTest: "0", active: "0", reloadWrites: true, want: "reloaded", reloaded: true},
		{name: "outside the list: an X509 CERTIFICATE block", pair: "x509-block", openssl: true, apachectl: true, configTest: "0", active: "0", want: "key_pair_refused", failed: true},
		{name: "outside the list: a header line", pair: "header", openssl: true, apachectl: true, configTest: "0", active: "0", want: "key_pair_refused", failed: true},
		{name: "outside the list: two keys", pair: "two-keys", openssl: true, apachectl: true, configTest: "0", active: "0", want: "key_pair_refused", failed: true},
		{name: "outside the list: Brainpool", pair: "brainpool", openssl: true, apachectl: true, configTest: "0", active: "0", want: "key_pair_refused", failed: true},
		{name: "outside the list: secp256k1", pair: "secp256k1", openssl: true, apachectl: true, configTest: "0", active: "0", want: "key_pair_refused", failed: true},
		{name: "outside the list: DSA", pair: "dsa", openssl: true, apachectl: true, configTest: "0", active: "0", want: "key_pair_refused", failed: true},
		{name: "configuration test failed", pair: "good", openssl: true, apachectl: true, configTest: "1", active: "0", want: "config_test_failed", failed: true},
		{name: "Apache stopped", pair: "good", openssl: true, apachectl: true, configTest: "0", active: "3", want: "not_running"},
		{name: "the reload not shown taken", pair: "good", openssl: true, apachectl: true, configTest: "0", active: "0", want: "not_shown_running", failed: true, reloaded: true},
		{name: "Apache stopped by the reload", pair: "good", openssl: true, apachectl: true, configTest: "0", active: "0", reloadStops: true, want: "stopped", failed: true, reloaded: true},
		{name: "no openssl", pair: "good", apachectl: true, configTest: "0", active: "0", want: "check_unavailable", failed: true},
		{name: "Apache not installed", pair: "good", openssl: true, want: "not_installed"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			hook := filepath.Join(root, "hook")
			if err := os.WriteFile(hook, []byte(apacheHookForTest(t, root, "2")), 0o755); err != nil {
				t.Fatal(err)
			}
			if out, err := exec.Command("sh", "-n", hook).CombinedOutput(); err != nil {
				t.Fatalf("sh -n: %v %s", err, out)
			}
			hookTestPair(t, filepath.Join(root, "live", testNativeLineage), tc.pair)
			if err := os.WriteFile(filepath.Join(root, "apache2.pid"), []byte("812\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			bin := filepath.Join(root, "bin")
			if err := os.MkdirAll(bin, 0o755); err != nil {
				t.Fatal(err)
			}
			for _, tool := range []string{"awk", "stat", "date", "mkdir", "mv", "rm", "grep", "sleep", "cat"} {
				path, err := exec.LookPath(tool)
				if err != nil {
					t.Skipf("no %s", tool)
				}
				if err := os.Symlink(path, filepath.Join(bin, tool)); err != nil {
					t.Fatal(err)
				}
			}
			if tc.openssl {
				if err := os.Symlink(openssl, filepath.Join(bin, "openssl")); err != nil {
					t.Fatal(err)
				}
			}
			calls := filepath.Join(root, "calls")
			write := func(name, script string) {
				if err := os.WriteFile(filepath.Join(bin, name), []byte("#!/bin/sh\necho \""+name+" $*\" >>"+calls+"\n"+script), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			if tc.apachectl {
				write("apache2ctl", "exit "+tc.configTest+"\n")
			}
			reload := "exit 0\n"
			if tc.reloadWrites {
				reload = "rm -f " + root + "/apache2.pid; echo 990 >" + root + "/apache2.pid; exit 0\n"
			}
			if tc.reloadStops {
				reload = "echo >" + root + "/stopped; exit 0\n"
			}
			write("systemctl", `case "$1" in is-active) [ -f `+root+`/stopped ] && exit 3; exit `+tc.active+` ;; reload) `+reload+` ;; esac
exit 0
`)
			cmd := exec.Command("/bin/sh", hook)
			cmd.Env = []string{"PATH=" + bin, "RENEWED_LINEAGE=" + root + "/live/" + testNativeLineage}
			out, err := cmd.CombinedOutput()
			if tc.failed != (err != nil) {
				t.Fatalf("failed=%v, got %v %s", tc.failed, err, out)
			}
			if tc.failed && !strings.Contains(string(out), "(apache="+tc.want+" mail=not_used dovecot=not_used)") {
				t.Fatalf("certbot's line: %s", out)
			}
			record, err := os.ReadFile(filepath.Join(root, "status", testNativeLineage))
			if err != nil {
				t.Fatal(err)
			}
			lines := strings.Split(strings.TrimSpace(string(record)), "\n")
			if len(lines) != 7 || lines[0] != "format="+transport.NativeSiteDeployFormat || lines[1] != "lineage="+testNativeLineage ||
				lines[3] != "web_server=apache" || lines[4] != "web="+tc.want || lines[5] != "mail=not_used" || lines[6] != "dovecot=not_used" {
				t.Fatalf("record = %q", record)
			}
			got, _ := os.ReadFile(calls)
			if tc.reloaded != strings.Contains(string(got), "systemctl reload apache2") {
				t.Fatalf("reloaded=%v, calls %s", tc.reloaded, got)
			}
			if (tc.want == "key_pair_refused" || tc.want == "check_unavailable") && strings.Contains(string(got), "apache2ctl") {
				t.Fatalf("a refused pair runs nothing of Apache's: %s", got)
			}
			// The record is what the Agent reads.
			saved := nativeSiteStatusDir
			nativeSiteStatusDir = filepath.Join(root, "status")
			deploy, err := readNativeSiteDeployStatus(testNativeLineage)
			nativeSiteStatusDir = saved
			if err != nil || deploy == nil || deploy.WebServer != webServerApache || deploy.Web != tc.want || deploy.Nginx != "" {
				t.Fatalf("deploy = %+v %v", deploy, err)
			}
		})
	}
}

func TestReadNativeSiteDeployStatusReadsApachesRecord(t *testing.T) {
	nativeSiteTestStore(t)
	_ = os.MkdirAll(nativeSiteStatusDir, 0o755)
	write := func(content string) {
		_ = os.WriteFile(filepath.Join(nativeSiteStatusDir, testNativeLineage), []byte(content), 0o644)
	}
	head := "format=celikpanel-site-deploy-v1\nlineage=" + testNativeLineage + "\ncompleted_at=2026-12-19T01:00:00Z\n"
	write(head + "web_server=apache\nweb=key_pair_refused\nmail=not_used\ndovecot=not_used\n")
	if deploy, err := readNativeSiteDeployStatus(testNativeLineage); err != nil || deploy.WebServer != webServerApache || deploy.Web != "key_pair_refused" {
		t.Fatalf("%+v %v", deploy, err)
	}
	write(head + "web_server=apache\nweb=whatever\n")
	if _, err := readNativeSiteDeployStatus(testNativeLineage); err == nil {
		t.Fatal("an unknown outcome is refused")
	}
	write(head + "web_server=caddy\nweb=reloaded\n")
	if _, err := readNativeSiteDeployStatus(testNativeLineage); err == nil {
		t.Fatal("an unknown web server is refused")
	}
	write(head + "nginx=reloaded\n")
	if deploy, err := readNativeSiteDeployStatus(testNativeLineage); err != nil || deploy.Nginx != "reloaded" || deploy.WebServer != "" {
		t.Fatalf("nginx's record as before: %+v %v", deploy, err)
	}
}

// The transition: CelikPanel's text for the other web server is "outdated",
// read as a missing hook naming the transition, and rewritten at the next
// issuance; an owner's file is never written.
func TestNativeSiteDeployHookTransitionBetweenWebServers(t *testing.T) {
	nativeSiteTestStore(t)
	saved := installedWebServer
	t.Cleanup(func() { installedWebServer = saved })
	installedWebServer = func() string { return webServerNginx }
	if state, err := ensureNativeSiteDeployHook(); err != nil || state != "installed" {
		t.Fatalf("%s %v", state, err)
	}
	installedWebServer = func() string { return webServerApache }
	if state := nativeSiteHookState(); state != "outdated" {
		t.Fatalf("nginx's text on an Apache server: %s", state)
	}
	if got, _ := os.ReadFile(nativeSiteHookPath); string(got) != nativeSiteDeployHook {
		t.Fatal("a status read never writes the hook")
	}
	var replaced []string
	publish := nativeSiteHookPublish
	nativeSiteHookPublish = func(content string, old string) error {
		replaced = append(replaced, old)
		return publish(content, old)
	}
	if state, err := ensureNativeSiteDeployHook(); err != nil || state != "installed" || !reflect.DeepEqual(replaced, []string{nativeSiteDeployHook}) {
		t.Fatalf("%s %v %v", state, err, replaced)
	}
	if got, _ := os.ReadFile(nativeSiteHookPath); string(got) != nativeSiteDeployHookApache {
		t.Fatal("Apache's text is written")
	}
	// Back to nginx: the same, the other way.
	installedWebServer = func() string { return webServerNginx }
	if state, err := ensureNativeSiteDeployHook(); err != nil || state != "installed" {
		t.Fatalf("%s %v", state, err)
	}
	// An owner's hook (CelikPanel's text with a line added) stays.
	owner := nativeSiteDeployHook + "# mine\n"
	if err := os.WriteFile(nativeSiteHookPath, []byte(owner), 0o755); err != nil {
		t.Fatal(err)
	}
	installedWebServer = func() string { return webServerApache }
	replaced = nil
	if state, err := ensureNativeSiteDeployHook(); err != nil || state != "changed" || replaced != nil {
		t.Fatalf("%s %v %v", state, err, replaced)
	}
	if got, _ := os.ReadFile(nativeSiteHookPath); string(got) != owner {
		t.Fatal("the owner's hook was overwritten")
	}
	// Fix round 2 (review A, N1, its probe): Apache's hook while
	// installedWebServer answers "" (a CelikPanel Apache whose readiness text
	// is not the pinned one, or no web server found): the wanted text is
	// nginx's only as main's default, so Apache's hook is never rewritten to
	// it; it reads "changed" (kept as it is), as on main.
	if err := os.WriteFile(nativeSiteHookPath, []byte(nativeSiteDeployHookApache), 0o755); err != nil {
		t.Fatal(err)
	}
	installedWebServer = func() string { return "" }
	replaced = nil
	if state, err := ensureNativeSiteDeployHook(); err != nil || state != "changed" || replaced != nil {
		t.Fatalf("an answer of \"\" rewrote the hook: %s %v %v", state, err, replaced)
	}
	if state := nativeSiteHookState(); state != "changed" {
		t.Fatalf("status read: %s", state)
	}
	if got, _ := os.ReadFile(nativeSiteHookPath); string(got) != nativeSiteDeployHookApache {
		t.Fatal("Apache's hook was rewritten while no web server was named")
	}
	// Absent with "": written as on main (nginx's text).
	if err := os.Remove(nativeSiteHookPath); err != nil {
		t.Fatal(err)
	}
	if state, err := ensureNativeSiteDeployHook(); err != nil || state != "installed" || !reflect.DeepEqual(replaced, []string{""}) {
		t.Fatalf("an absent hook with \"\": %s %v %v", state, err, replaced)
	}
}

func TestClassifyNativeSiteRenewalOnApache(t *testing.T) {
	now := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	conf, _ := parseNativeSiteRenewalConf([]byte(testRenewalConf))
	leafPEM, _ := makeCertificatePair(t, "ecdsa", []string{"example.test"})
	certs, _ := parseCertificateBundle(leafPEM)
	leaf := *certs[0]
	leaf.NotBefore = now.Add(-24 * time.Hour)
	leaf.NotAfter = leaf.NotBefore.Add(90 * 24 * time.Hour)
	facts := func() nativeSiteFacts {
		return nativeSiteFacts{Conf: conf, Leaf: &leaf, Hook: "installed", WebServer: webServerApache,
			Scheduler:     transport.SiteRenewalScheduler{Name: "certbot.timer", Enabled: true, Active: true, Known: true},
			ExpectWebroot: "/var/lib/celikpanel-agent/acme-http-01/subscriptions/7/domains/42", ExpectServer: letsEncryptDefaultDirectory}
	}
	for outcome, want := range map[string]string{
		"reloaded": transport.SiteRenewalScheduled, "not_running": transport.SiteRenewalScheduled, "not_installed": transport.SiteRenewalScheduled,
		"config_test_failed": transport.SiteRenewalDeployIncomplete, "reload_failed": transport.SiteRenewalDeployIncomplete,
		"key_pair_refused": transport.SiteRenewalDeployIncomplete, "check_unavailable": transport.SiteRenewalDeployIncomplete,
		"not_shown_running": transport.SiteRenewalDeployIncomplete,
	} {
		f := facts()
		f.Deploy = &transport.SiteRenewalDeploy{CompletedAt: leaf.NotBefore.Add(time.Minute), WebServer: webServerApache, Web: outcome}
		got, detail := classifyNativeSiteRenewal(f, now)
		if got != want || (want == transport.SiteRenewalDeployIncomplete && (!strings.Contains(detail, "Apache") && !strings.Contains(detail, "openssl"))) {
			t.Errorf("%s: %s (%s), want %s", outcome, got, detail, want)
		}
	}
	f := facts()
	f.Hook = "outdated"
	if got, detail := classifyNativeSiteRenewal(f, now); got != transport.SiteRenewalHookMissing ||
		!strings.Contains(detail, "CelikPanel's for another web server, so a renewal does not reload Apache") ||
		!strings.Contains(detail, "CelikPanel writes Apache's at the next certificate issuance on this server") {
		t.Fatalf("%s %s", got, detail)
	}
	f.Hook = "missing"
	if _, detail := classifyNativeSiteRenewal(f, now); !strings.Contains(detail, "reloads Apache after a renewal") {
		t.Fatal(detail)
	}
}

// The one place answers which web server serves sites here. Fix round 1
// (review A M1 = B M3): Apache only when it is CelikPanel's own; an owner's
// own Apache with no nginx, or apache2-bin left behind, answers "" as before
// A1b; with both programs nginx answers, as before A1b.
func TestInstalledWebServerIsAnsweredInOnePlace(t *testing.T) {
	savedLook, savedInstalled, savedSupported, savedOwn := panelCertLookPath, webServerInstalled, apacheSystemSupported, celikPanelApacheHere
	t.Cleanup(func() {
		panelCertLookPath, webServerInstalled, apacheSystemSupported, celikPanelApacheHere = savedLook, savedInstalled, savedSupported, savedOwn
	})
	cases := []struct {
		name                          string
		nginx, apache, supported, own bool
		want                          string
	}{
		{name: "nginx alone", nginx: true, want: webServerNginx},
		{name: "both programs", nginx: true, apache: true, supported: true, own: true, want: webServerNginx},
		{name: "CelikPanel's Apache", apache: true, supported: true, own: true, want: webServerApache},
		{name: "an owner's own Apache, no nginx", apache: true, supported: true, want: ""},
		{name: "apache2-bin left after a removal", apache: true, supported: true, want: ""},
		{name: "Apache on a system its writer does not support", apache: true, own: true, want: ""},
		{name: "none", want: ""},
	}
	for _, tc := range cases {
		panelCertLookPath = func(name string) (string, error) {
			if name == "nginx" && tc.nginx {
				return "/usr/sbin/nginx", nil
			}
			return "", exec.ErrNotFound
		}
		webServerInstalled = func(id string) bool { return id == webServerApache && tc.apache }
		apacheSystemSupported = func() bool { return tc.supported }
		celikPanelApacheHere = func() bool { return tc.own }
		if got := installedWebServer(); got != tc.want {
			t.Errorf("%s: %q, want %q", tc.name, got, tc.want)
		}
	}
}

// The panel certificate on an Apache server: its own port-80 virtual host
// serving the panel's challenge root, never certbot's standalone server
// (Apache holds port 80).
func TestPanelCertificateChallengeOnApacheUsesItsOwnSite(t *testing.T) {
	savedInstalled, savedRun, savedPrepare, savedApply := installedWebServer, panelCertRunMutationCommand, panelCertPrepareChallengeRoot, panelCertApplyVhost
	t.Cleanup(func() {
		installedWebServer, panelCertRunMutationCommand, panelCertPrepareChallengeRoot, panelCertApplyVhost = savedInstalled, savedRun, savedPrepare, savedApply
	})
	installedWebServer = func() string { return webServerApache }
	active := error(nil)
	panelCertRunMutationCommand = func(_ context.Context, _ time.Duration, name string, args ...string) ([]byte, error) {
		if name != "systemctl" || !reflect.DeepEqual(args, []string{"is-active", "--quiet", "apache2"}) {
			t.Fatalf("unexpected %s %v", name, args)
		}
		return nil, active
	}
	const root = "/var/lib/celikpanel-agent/acme-http-01/panel"
	panelCertPrepareChallengeRoot = func() (string, error) { return root, nil }
	var appliedName, appliedConfig string
	panelCertApplyVhost = func(_ context.Context, _ *Agent, name, config string) error {
		appliedName, appliedConfig = name, config
		return nil
	}
	args, err := (&Agent{}).panelCertificateChallengeArgs(context.Background(), "panel.example.test")
	if err != nil || !reflect.DeepEqual(args, []string{"--webroot", "--webroot-path", root}) {
		t.Fatalf("%v %v", args, err)
	}
	if appliedName != panelACMEVhostName("panel.example.test") || !strings.Contains(appliedConfig, "<VirtualHost *:80>") ||
		!strings.Contains(appliedConfig, "ServerName panel.example.test") || !strings.Contains(appliedConfig, root+"/.well-known/acme-challenge") {
		t.Fatalf("%s:\n%s", appliedName, appliedConfig)
	}
	active = errors.New("exit status 3")
	appliedName = ""
	if _, err := (&Agent{}).panelCertificateChallengeArgs(context.Background(), "panel.example.test"); err == nil ||
		!strings.Contains(err.Error(), "start it with `systemctl start apache2` and retry") || appliedName != "" {
		t.Fatalf("an inactive Apache: %v (%s)", err, appliedName)
	}
}

// A1b fix round 1 (review A, S4): nothing changes for a server on Nginx: an
// owner's large hook reads as it did on main (unreadable past nginx's text
// plus 4096 bytes, changed below that).
func TestNginxHookStateKeepsItsOldReadLimit(t *testing.T) {
	nativeSiteTestStore(t)
	if len(nativeSiteDeployHookApache) <= len(nativeSiteDeployHook) {
		t.Fatal("Apache's hook text must be the longer one, so nginx's still reads on Apache")
	}
	if err := os.MkdirAll(filepath.Dir(nativeSiteHookPath), 0o755); err != nil {
		t.Fatal(err)
	}
	limit := len(nativeSiteDeployHook) + 4096
	for size, want := range map[int]string{limit: "changed", limit + 1: "unreadable"} {
		if err := os.WriteFile(nativeSiteHookPath, []byte(strings.Repeat("#", size)), 0o755); err != nil {
			t.Fatal(err)
		}
		if got := nativeSiteHookStateFor(nativeSiteDeployHook); got != want {
			t.Errorf("an owner's hook of %d bytes on Nginx: %s, want %s (as on main)", size, got, want)
		}
	}
}
