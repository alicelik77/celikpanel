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
	var restored *VhostRestoredError
	var refused *SiteKeyPairRefusedError
	if !errors.As(err, &restored) || !errors.As(err, &refused) || refused.Domain != "k.example" {
		t.Fatalf("want a confirmed put-back of a refused pair, got %v", err)
	}
	for _, part := range []string{transport.SiteWebServerKeyPairRefused + ": ", cert, otherKey, "do not load together",
		"Who acts: the server's administrator", "Next: put the key that belongs to the certificate beside it"} {
		if !strings.Contains(err.Error(), part) {
			t.Fatalf("the refusal lacks %q: %v", part, err)
		}
	}
	for _, result := range results {
		if result.Outcome != transport.SiteFileOutcomeFailed || result.Reason != transport.SiteFileReasonKeyPairRefused ||
			result.Restore != transport.SiteFileRestoreConfirmed {
			t.Fatalf("result %+v", result)
		}
	}
	// Apache was never reloaded with the pair: the one reload is the
	// put-back's, of the configuration it ran before.
	if h.reloads != reloads+1 {
		t.Fatalf("reloads %d after %d", h.reloads, reloads)
	}
	if after, _ := os.ReadFile(ApacheSiteVhostPath("k.example")); string(after) != string(before) {
		t.Fatal("the site's file must be put back byte for byte")
	}
	if _, err := os.Lstat(ApacheSiteVhostPath("o.example")); !os.IsNotExist(err) {
		t.Fatal("the batch's other new file must be gone")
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
	if s.keyPairs || s.reloadProof != nil || s.restart != nil {
		t.Fatalf("nginx's server must have none of Apache's parts: keyPairs %v proof %v restart %v", s.keyPairs, s.reloadProof != nil, s.restart != nil)
	}
	ag, err := NewApacheGenerator()
	if err != nil {
		t.Fatal(err)
	}
	a := ag.siteFileServer()
	if !a.keyPairs {
		t.Fatal("Apache's server loads every pair")
	}
	cert, _, otherKey := writeTestKeyPair(t, t.TempDir(), "n.example")
	if err := checkSiteKeyPairs([]ManagedVhostItem{{Domain: "n.example", SSLCert: cert, SSLKey: otherKey}}); err == nil {
		t.Fatal("the check itself refuses the pair")
	}
	if err := checkSiteKeyPairs([]ManagedVhostItem{{Domain: "n.example", SSLCert: cert}}); err != nil {
		t.Fatal("an item without a key is not checked")
	}
}
