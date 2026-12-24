package services

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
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

// Fix round 3, decision 3: a site's certificate and key that do not load
// together never reach Apache's reload, and a reload after which Apache is
// not shown running puts the batch back and starts Apache again.

// writeTestKeyPair writes a self-signed certificate and its key; the second
// key is another one (a pair that does not match).
func writeTestKeyPair(t *testing.T, dir, name string) (cert, key, otherKey string) {
	t.Helper()
	write := func(path, kind string, der []byte) {
		if err := os.WriteFile(path, pem.EncodeToMemory(&pem.Block{Type: kind, Bytes: der}), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	newKey := func(path string) *ecdsa.PrivateKey {
		k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		if err != nil {
			t.Fatal(err)
		}
		der, err := x509.MarshalECPrivateKey(k)
		if err != nil {
			t.Fatal(err)
		}
		write(path, "EC PRIVATE KEY", der)
		return k
	}
	key, otherKey, cert = filepath.Join(dir, name+".key"), filepath.Join(dir, name+"-other.key"), filepath.Join(dir, name+".crt")
	k := newKey(key)
	newKey(otherKey)
	template := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: name},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour), DNSNames: []string{name}}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &k.PublicKey, k)
	if err != nil {
		t.Fatal(err)
	}
	write(cert, "CERTIFICATE", der)
	return cert, key, otherKey
}

func (h *apacheHarness) tlsItem(domain, cert, key, trigger string) ManagedVhostItem {
	h.t.Helper()
	data := apacheTestData(domain)
	data.SSLType = "letsencrypt"
	data.SSLCert, data.SSLKey = cert, key
	item := h.item(data, trigger)
	item.SSLCert, item.SSLKey = cert, key
	return item
}

func TestApacheEngineRefusesAKeyPairThatDoesNotLoadBeforeTheReload(t *testing.T) {
	h := newApacheHarness(t)
	cert, key, otherKey := writeTestKeyPair(t, t.TempDir(), "k.example")
	plain := h.item(apacheTestData("k.example"), transport.SiteFileTriggerCreate)
	if _, err := h.ag.ApplyManagedVhost(plain); err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(ApacheSiteVhostPath("k.example"))
	reloads := h.reloads
	other := h.item(apacheTestData("o.example"), transport.SiteFileTriggerCreate)
	results, err := h.ag.ApplyManagedVhosts([]ManagedVhostItem{h.tlsItem("k.example", cert, otherKey, transport.SiteFileTriggerChange), other})
	// Fix round 1 (review A, M2): the batch's own pair is loaded before any
	// file of the batch is written; nothing is written, checked or reloaded.
	var refused *SiteKeyPairRefusedError
	var restored *VhostRestoredError
	if !errors.As(err, &refused) || refused.Domain != "k.example" || errors.As(err, &restored) {
		t.Fatalf("want a refusal before any write, got %v", err)
	}
	for _, part := range []string{transport.SiteWebServerKeyPairRefused + ": ", cert, otherKey, "do not load together",
		"Who acts: the server's administrator", "Next: put the key that belongs to the certificate beside it"} {
		if !strings.Contains(err.Error(), part) {
			t.Fatalf("the refusal lacks %q: %v", part, err)
		}
	}
	for _, result := range results {
		if result.Outcome != transport.SiteFileOutcomeRefused || result.Reason != transport.SiteFileReasonKeyPairRefused {
			t.Fatalf("result %+v", result)
		}
	}
	if h.reloads != reloads {
		t.Fatalf("reloads %d after %d", h.reloads, reloads)
	}
	if after, _ := os.ReadFile(ApacheSiteVhostPath("k.example")); string(after) != string(before) {
		t.Fatal("the site's file must be as it was")
	}
	if _, err := os.Lstat(ApacheSiteVhostPath("o.example")); !os.IsNotExist(err) {
		t.Fatal("the batch's other new file must never be written")
	}
	// The pair that belongs together is written.
	if result, err := h.ag.ApplyManagedVhost(h.tlsItem("k.example", cert, key, transport.SiteFileTriggerChange)); err != nil ||
		result.Outcome != transport.SiteFileOutcomeWritten {
		t.Fatalf("the matching pair: %+v %v", result, err)
	}
}

func TestApacheEngineStartsApacheAgainWhenItIsNotRunningAfterTheReload(t *testing.T) {
	cases := []struct {
		name       string
		restartErr error
	}{
		{name: "started again and shown running"},
		{name: "not shown running after the start", restartErr: errors.New("Apache's master is not running")},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := newApacheHarness(t)
			if _, err := h.ag.ApplyManagedVhost(h.item(apacheTestData("r.example"), transport.SiteFileTriggerCreate)); err != nil {
				t.Fatal(err)
			}
			before, _ := os.ReadFile(ApacheSiteVhostPath("r.example"))
			taken, proved, restarts := 0, 0, 0
			h.ag.SetApacheRunningProof(func() func() error {
				taken++
				return func() error {
					proved++
					return errors.New("Apache's master 812 exited after the reload")
				}
			}, func() error {
				restarts++
				return tc.restartErr
			})
			changed := apacheTestData("r.example")
			changed.ServerNames = []string{"r.example"}
			results, err := h.ag.ApplyManagedVhosts([]ManagedVhostItem{h.item(changed, transport.SiteFileTriggerChange)})
			if err == nil || taken != 1 || proved != 1 || restarts != 1 {
				t.Fatalf("err %v taken %d proved %d restarts %d", err, taken, proved, restarts)
			}
			if !strings.Contains(err.Error(), "was not shown running in its protected view after the reload") ||
				!strings.Contains(err.Error(), "Who acts: the server's administrator") {
				t.Fatalf("words: %v", err)
			}
			var restored *VhostRestoredError
			if tc.restartErr == nil {
				if !errors.As(err, &restored) || restored.Service != transport.SiteFileServiceRestarted ||
					!strings.Contains(err.Error(), "was started again and is shown running in its protected view") ||
					results[0].Restore != transport.SiteFileRestoreConfirmed {
					t.Fatalf("a verified failure: %v %+v", err, results[0])
				}
			} else if errors.As(err, &restored) || !strings.Contains(err.Error(), "is not known") ||
				results[0].Restore == transport.SiteFileRestoreConfirmed {
				t.Fatalf("an unknown result: %v %+v", err, results[0])
			}
			if results[0].Outcome != transport.SiteFileOutcomeFailed || results[0].Reason != transport.SiteFileReasonNotRunningAfterReload {
				t.Fatalf("result %+v", results[0])
			}
			if after, _ := os.ReadFile(ApacheSiteVhostPath("r.example")); string(after) != string(before) {
				t.Fatal("put back byte for byte")
			}
		})
	}
	// Shown running: the write is applied.
	h := newApacheHarness(t)
	h.ag.SetApacheRunningProof(func() func() error { return func() error { return nil } }, func() error { return errors.New("no start") })
	if result, err := h.ag.ApplyManagedVhost(h.item(apacheTestData("s.example"), transport.SiteFileTriggerCreate)); err != nil ||
		result.Outcome != transport.SiteFileOutcomeWritten {
		t.Fatalf("%+v %v", result, err)
	}
}

// Decision 3 (3): nginx's path is unchanged. Its server has neither the pair
// check nor the after-reload proof nor a restart, and a batch naming a pair
// that does not match is still handed to nginx's own test, as before.
func TestNginxPathHasNoneOfApachesAfterReloadParts(t *testing.T) {
	ng := &NginxGenerator{}
	s := ng.siteFileServer()
	if s.checkPairs != nil || s.putBackUnloaded || s.reloadProof != nil || s.restart != nil {
		t.Fatalf("nginx's server must have none of Apache's parts: pairs %v put-back %v proof %v restart %v",
			s.checkPairs != nil, s.putBackUnloaded, s.reloadProof != nil, s.restart != nil)
	}
	ag, err := NewApacheGenerator()
	if err != nil {
		t.Fatal(err)
	}
	a := ag.siteFileServer()
	if a.checkPairs == nil || !a.putBackUnloaded {
		t.Fatal("Apache's server loads every pair and puts back an unloaded batch without a reload")
	}
	cert, _, otherKey := writeTestKeyPair(t, t.TempDir(), "n.example")
	if err := checkSiteKeyPairs([]ManagedVhostItem{{Domain: "n.example", SSLCert: cert, SSLKey: otherKey}}); err == nil {
		t.Fatal("the check itself refuses the pair")
	}
	if err := checkSiteKeyPairs([]ManagedVhostItem{{Domain: "n.example", SSLCert: cert}}); err != nil {
		t.Fatal("an item without a key is not checked")
	}
}

// Fix round 4 (review 3B, S2): the refusal's next action fits its cause.
func TestSiteKeyPairRefusalNamesTheNextActionForItsCause(t *testing.T) {
	dir := t.TempDir()
	cert, key, otherKey := writeTestKeyPair(t, dir, "c.example")
	writeBlock := func(name string, block *pem.Block) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, pem.EncodeToMemory(block), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	legacy := writeBlock("legacy.key", &pem.Block{Type: "EC PRIVATE KEY",
		Headers: map[string]string{"Proc-Type": "4,ENCRYPTED", "DEK-Info": "AES-128-CBC,00112233445566778899AABBCCDDEEFF"},
		Bytes:   []byte("not the key in the clear, sixteen bytes and more")})
	pkcs8 := writeBlock("pkcs8.key", &pem.Block{Type: "ENCRYPTED PRIVATE KEY", Bytes: []byte("an encrypted PKCS#8 body")})
	garbled := writeBlock("garbled.key", &pem.Block{Type: "PRIVATE KEY", Bytes: []byte("no key at all")})
	missing := filepath.Join(dir, "missing.key")
	cases := []struct {
		name, key, kind string
		want            []string
		not             []string
	}{
		{"unreadable", missing, siteKeyPairUnreadable,
			[]string{"Next: " + missing + " could not be read; root must be able to read it"}, []string{"issue the site's certificate again"}},
		{"passphrase, the older form", legacy, siteKeyPairPassphrase,
			[]string{"is protected by a passphrase, and Apache cannot start with it unattended", "without a passphrase", "or issue the site's certificate again"}, nil},
		{"passphrase, PKCS#8", pkcs8, siteKeyPairPassphrase,
			[]string{"is protected by a passphrase, and Apache cannot start with it unattended"}, nil},
		{"mismatch", otherKey, siteKeyPairMismatch,
			[]string{"Next: put the key that belongs to the certificate beside it, or issue the site's certificate again"}, []string{"passphrase"}},
		// Fix round 2: a block that does not parse as a key is outside the
		// allow list, with the words for its form.
		{"a key block that is no key", garbled, siteKeyPairUndecodable,
			[]string{"line 1: the PRIVATE KEY block does not parse as a key CelikPanel accepts", "Next: save the certificate file as CERTIFICATE blocks only"},
			[]string{"belongs to the certificate"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := checkSiteKeyPairs([]ManagedVhostItem{{Domain: "c.example", SSLCert: cert, SSLKey: tc.key}})
			var refused *SiteKeyPairRefusedError
			if !errors.As(err, &refused) || refused.Kind != tc.kind {
				t.Fatalf("want a %s refusal, got %#v (%v)", tc.kind, refused, err)
			}
			for _, part := range append([]string{transport.SiteWebServerKeyPairRefused + ": ", "Who acts: "}, tc.want...) {
				if !strings.Contains(err.Error(), part) {
					t.Fatalf("lacks %q: %v", part, err)
				}
			}
			for _, part := range tc.not {
				if strings.Contains(err.Error(), part) {
					t.Fatalf("must not say %q: %v", part, err)
				}
			}
		})
	}
	if err := checkSiteKeyPairs([]ManagedVhostItem{{Domain: "c.example", SSLCert: cert, SSLKey: key}}); err != nil {
		t.Fatalf("the matching pair loads: %v", err)
	}
}

// Fix round 4 (review 3B, S1): a restart seam that answers "stopped by
// someone else during the change" leaves Apache stopped; the put-back is
// confirmed with its own word and words.
func TestApacheEngineLeavesAnApacheStoppedDuringTheChangeStopped(t *testing.T) {
	h := newApacheHarness(t)
	if _, err := h.ag.ApplyManagedVhost(h.item(apacheTestData("st.example"), transport.SiteFileTriggerCreate)); err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(ApacheSiteVhostPath("st.example"))
	h.ag.SetApacheRunningProof(func() func() error {
		return func() error { return errors.New("Apache's master stopped after the reload") }
	}, func() error { return &SiteFileServerStoppedError{Detail: "systemd says apache2 is inactive"} })
	changed := apacheTestData("st.example")
	changed.ServerNames = []string{"st.example"}
	results, err := h.ag.ApplyManagedVhosts([]ManagedVhostItem{h.item(changed, transport.SiteFileTriggerChange)})
	var restored *VhostRestoredError
	if !errors.As(err, &restored) || restored.Service != transport.SiteFileServiceStoppedDuringChange ||
		results[0].Restore != transport.SiteFileRestoreConfirmed || results[0].Service != transport.SiteFileServiceStoppedDuringChange {
		t.Fatalf("want a confirmed put-back with Apache left stopped: %v %+v", err, results[0])
	}
	for _, part := range []string{"was stopped by someone else during the change (systemd says apache2 is inactive)",
		"stays stopped: CelikPanel did not start it", "Who acts: the server's administrator",
		"Next: start it when it should serve (`systemctl start apache2`", "then save the same change again"} {
		if !strings.Contains(err.Error(), part) {
			t.Fatalf("lacks %q: %v", part, err)
		}
	}
	if after, _ := os.ReadFile(ApacheSiteVhostPath("st.example")); string(after) != string(before) {
		t.Fatal("put back byte for byte")
	}
}
