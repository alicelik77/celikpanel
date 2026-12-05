package licensing

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

// The member service's freeze (PR #361, fifth round) is told to a panel as an explicit refresh
// rejection, invalid_activation, with the licence's binding, generation and token unchanged. This test
// pins what today's panel already does with that answer -- it is a test of existing behaviour; no
// panel code is changed: the panel's screens close ("invalid"), also across a restart, and at its
// next check after the service answers the same token with a receipt again (the freeze lifted) it is
// open again by itself: no key entered, no activation.
func TestARejectedRefreshRecoversByItselfWhenTheServiceAcceptsTheSameToken(t *testing.T) {
	pub, priv, c, e := fixture(t)
	var mu sync.Mutex
	now := c.IssuedAt
	clock := func() time.Time { mu.Lock(); defer mu.Unlock(); return time.Unix(now, 0) }
	file := filepath.Join(t.TempDir(), "license.json")
	m, _ := New(file, pub, c.ServerID)
	m.clock = clock
	if err := m.save(e); err != nil {
		t.Fatal(err)
	}
	frozen := true
	var tokens []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var input map[string]string
		_ = json.NewDecoder(r.Body).Decode(&input)
		mu.Lock()
		tokens = append(tokens, input["activation_token"])
		isFrozen, at := frozen, now
		mu.Unlock()
		if r.URL.Query().Get("action") != "refresh" {
			w.WriteHeader(400)
			return
		}
		if isFrozen {
			w.WriteHeader(400)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": "invalid_activation"})
			return
		}
		_ = json.NewEncoder(w).Encode(fresh(t, c, priv, at))
	}))
	defer server.Close()
	m.endpoint = server.URL
	mu.Lock()
	now = m.refreshAt(c) + 1 // the panel's next check is due
	mu.Unlock()
	if m.CanProvision(context.Background()) || m.Status().State != "invalid" {
		t.Fatalf("a frozen licence still opens the panel: %+v", m.Status())
	}
	restarted, _ := New(file, pub, c.ServerID)
	restarted.clock, restarted.endpoint = clock, server.URL
	if restarted.Status().CanProvision {
		t.Fatal("a restart forgot the rejection")
	}
	mu.Lock()
	frozen, now = false, now+int64(RetryInterval/time.Second)+1
	mu.Unlock()
	if !restarted.CanProvision(context.Background()) || restarted.Status().State != "active" {
		t.Fatalf("the panel did not open again by itself: %+v", restarted.Status())
	}
	mu.Lock()
	defer mu.Unlock()
	for _, token := range tokens {
		if token != e.ActivationToken {
			t.Fatalf("the panel sent another token: %q", tokens)
		}
	}
	if len(tokens) < 2 {
		t.Fatalf("%d checks", len(tokens))
	}
}
